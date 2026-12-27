package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

// MaxRPCFrameBytes caps single incoming HTTP/WS/Stdio JSON-RPC payloads at 4 MiB.
const MaxRPCFrameBytes = 4 << 20

// DoS protection bounds for RPC handlers (AUD-15).
const (
	MaxAdvanceTicksRPC      = 120
	MaxStepBoundaryTicksRPC = 240
	MaxQueryLimitRPC        = 500
	MaxWSClients            = 32
	MaxReplayVerifyCommands = 10_000
	MaxReplayVerifyTicks    = 2_400
	keyframeIntervalTicks   = 12
)

// Config configures a headless Birthseed JSON-RPC 2.0 server.
type Config struct {
	DataDir        string
	PackConfig     sim.PackLoadConfig
	Seed           uint64
	Cadence        kernel.TurnCadence
	AuthToken      string
	AllowedOrigins []string
	AllowRemote    bool
	ListenAddr     string
	DefaultLang    string
	ExplicitLang   bool
	LaunchOptions  *sim.LaunchOptions
	LicensesText   string
	LoadPrefs      func() (wire.SessionPrefsDTO, bool, error)
	SavePrefs      func(wire.SessionPrefsDTO) error
	LoadPresets    func() []wire.CharacterPresetDTO
	SavePresets    func([]wire.CharacterPresetDTO) error
}

// Server hosts a deterministic Birthseed simulation over JSON-RPC 2.0 (Stdio, HTTP, WebSocket).
type Server struct {
	mu               sync.Mutex
	closed           bool
	cfg              Config
	archive          *sim.TimelineArchive
	engine           *sim.Engine
	activeTimelineID string
	activeLaunchOpts sim.LaunchOptions
	headSeq          uint64
	lastKeyframeTick kernel.Tick
	prefs            wire.SessionPrefsDTO
	memPresets       []wire.CharacterPresetDTO
	previewCache     map[string]sim.TimelinePreviewMeta

	subMu  sync.Mutex
	nextID int64
	subs   map[int64]chan wire.RPCNotification

	idleMu         sync.Mutex
	activeWS       int64
	hadWS          bool
	idleGrace      time.Duration
	onIdleExit     func()
	idleTimer      *time.Timer
	wsReadTimeout  time.Duration
	wsWriteTimeout time.Duration
	wsPingInterval time.Duration
}

// New initializes a headless Birthseed server, loading packs and attaching optional SQLite persistence.
func New(ctx context.Context, cfg Config) (*Server, error) {
	if cfg.Seed == 0 {
		cfg.Seed = 20260101
	}
	if cfg.Cadence <= 0 {
		cfg.Cadence = kernel.CadenceQuarterly
	}
	lang := strings.TrimSpace(cfg.DefaultLang)
	if lang == "" {
		lang = "en"
	}
	launchOpts := sim.DefaultLaunchOptions()
	if cfg.LaunchOptions != nil {
		launchOpts = *cfg.LaunchOptions
	}

	eng, err := sim.NewPlayableEngineFromPackConfig(cfg.PackConfig, cfg.Seed, cfg.Cadence, launchOpts)
	if err != nil {
		return nil, fmt.Errorf("server init engine: %w", err)
	}

	var archive *sim.TimelineArchive
	if strings.TrimSpace(cfg.DataDir) != "" {
		archive, err = sim.OpenTimelineArchive(ctx, cfg.DataDir)
		if err != nil {
			return nil, fmt.Errorf("server open timeline archive: %w", err)
		}
	}

	s := &Server{
		cfg:              cfg,
		archive:          archive,
		engine:           eng,
		activeTimelineID: "main",
		activeLaunchOpts: launchOpts,
		headSeq:          0,
		prefs: wire.SessionPrefsDTO{
			Lang:                   lang,
			DisplayCurrency:        eng.DisplayCurrency(),
			Units:                  eng.MeasurementUnits(),
			Theme:                  "auto",
			DefaultCadence:         cfg.Cadence.String(),
			StorytellerPreset:      "balanced",
			DefaultBirthRegion:     "whole_world",
			AutopilotPreset:        "personality_driven",
			AutopilotMilestoneMode: "standard",
			PronounPolicy:          "current",
		},
		subs: make(map[int64]chan wire.RPCNotification),
	}

	s.loadPersistedPrefsLocked()
	s.applyPrefsToEngineLocked(eng)

	if archive != nil {
		existing, listErr := archive.ListTimelines(ctx)
		if listErr == nil && len(existing) > 0 {
			// Select the most advanced matching persisted timeline by (HeadTick, HeadSeq, CreatedAt, ID).
			latest := existing[0]
			for _, m := range existing[1:] {
				if m.HeadTick > latest.HeadTick ||
					(m.HeadTick == latest.HeadTick && m.HeadSeq > latest.HeadSeq) ||
					(m.HeadTick == latest.HeadTick && m.HeadSeq == latest.HeadSeq && m.CreatedAt > latest.CreatedAt) {
					latest = m
				}
			}
			if latest.PackSimHash == eng.Bundle.SimPackHash() {
				if loadErr := s.loadTimelineLocked(ctx, latest.ID); loadErr == nil {
					return s, nil
				}
			}
			s.activeTimelineID = fmt.Sprintf("tl-%d", time.Now().UTC().UnixNano())
		}
		if err := s.persistInitialTimelineLocked(ctx, s.activeTimelineID, "Main", launchOpts); err != nil {
			_ = archive.Close()
			return nil, err
		}
	}

	return s, nil
}

// Engine returns the active engine reference for tests or embedded HTTP/UI wiring.
func (s *Server) Engine() *sim.Engine {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine
}

// Close flushes a final keyframe, marks the server closed, and closes/nils the persistent archive cleanly (QA-41).
func (s *Server) Close() error {
	s.idleMu.Lock()
	if s.idleTimer != nil {
		s.idleTimer.Stop()
		s.idleTimer = nil
	}
	s.idleMu.Unlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if s.archive == nil {
		return nil
	}
	archive := s.archive
	s.archive = nil
	sess := &sim.TimelineSession{
		Archive:          archive,
		ActiveTimelineID: s.activeTimelineID,
		HeadSeq:          s.headSeq,
	}
	return sess.Close(context.Background(), s.engine)
}

// Subscribe registers a channel receiving server-pushed JSON-RPC notifications (e.g. sim.tick_delta).
func (s *Server) Subscribe() (int64, <-chan wire.RPCNotification) {
	s.subMu.Lock()
	defer s.subMu.Unlock()
	s.nextID++
	id := s.nextID
	ch := make(chan wire.RPCNotification, 32)
	s.subs[id] = ch
	return id, ch
}

// Unsubscribe removes a previously registered notification subscriber.
func (s *Server) Unsubscribe(id int64) {
	s.subMu.Lock()
	defer s.subMu.Unlock()
	if ch, ok := s.subs[id]; ok {
		delete(s.subs, id)
		close(ch)
	}
}

func (s *Server) broadcast(n wire.RPCNotification) {
	s.subMu.Lock()
	defer s.subMu.Unlock()
	for _, ch := range s.subs {
		select {
		case ch <- n:
		default:
		}
	}
}

func (s *Server) persistInitialTimelineLocked(ctx context.Context, id, name string, opts sim.LaunchOptions) error {
	if err := sim.PersistInitialTimeline(ctx, s.archive, s.engine, id, name, s.headSeq, opts); err != nil {
		return err
	}
	s.lastKeyframeTick = s.engine.State.Clock.Tick
	s.seedUISeenPanelsLocked(ctx, id)
	return nil
}

func (s *Server) seedUISeenPanelsLocked(ctx context.Context, timelineID string) {
	if s.archive == nil || s.engine == nil || s.engine.State == nil || s.engine.State.ActiveActorID == 0 {
		return
	}
	vis := s.engine.QueryUIVisibility(s.prefs.ContentFilter)
	_ = s.archive.SeedSeenPanels(ctx, timelineID, s.engine.State.ActiveActorID, vis.UnlockedPanels, s.engine.State.Clock.Tick)
}

func (s *Server) queryUIVisibilityLocked(ctx context.Context) wire.UIVisibilityDTO {
	if s.engine == nil || s.engine.State == nil {
		return wire.UIVisibilityDTO{}
	}
	var seen []string
	if s.archive != nil && s.activeTimelineID != "" && s.engine.State.ActiveActorID != 0 {
		s.seedUISeenPanelsLocked(ctx, s.activeTimelineID)
		if got, err := s.archive.GetSeenPanels(ctx, s.activeTimelineID, s.engine.State.ActiveActorID); err == nil {
			seen = got
		}
	}
	return s.engine.QueryUIVisibilityWithSeen(s.prefs.ContentFilter, seen)
}

func (s *Server) loadTimelineLocked(ctx context.Context, timelineID string) error {
	fresh, meta, err := sim.ReplayTimelineFromArchive(ctx, s.archive, s.engine, timelineID, s.cfg.Cadence)
	if err != nil {
		return err
	}
	s.applyPrefsToEngineLocked(fresh)
	s.engine = fresh
	s.activeTimelineID = timelineID
	s.headSeq = meta.HeadSeq
	s.lastKeyframeTick = fresh.State.Clock.Tick
	if restored, ok := fresh.LaunchOptions(); ok {
		s.activeLaunchOpts = restored
	} else {
		opts := sim.DefaultLaunchOptions()
		if meta.IsIronman {
			opts.Ironman = true
		}
		if meta.ScenarioID != "" {
			opts.Mode = sim.LaunchModeScenario
			opts.ScenarioID = meta.ScenarioID
		}
		if meta.QuickStartPreset != "" {
			opts.QuickStartPreset = meta.QuickStartPreset
		}
		s.activeLaunchOpts = opts
	}
	return nil
}

// CurrentTick returns the active simulation engine's current tick under lock.
func (s *Server) CurrentTick() kernel.Tick {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil || s.engine.State == nil {
		return 0
	}
	return s.engine.State.Clock.Tick
}

// CurrentCadence returns the active simulation engine's configured TurnCadence under lock.
func (s *Server) CurrentCadence() kernel.TurnCadence {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil || s.engine.State == nil || s.engine.State.Clock.Cadence <= 0 {
		return kernel.CadenceMonthly
	}
	return s.engine.State.Clock.Cadence
}

// CalendarDef returns the active simulation engine's CalendarDef under lock.
func (s *Server) CalendarDef() kernel.CalendarDef {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil || s.engine.State == nil {
		return kernel.CalendarDef{StartYear: 2026, TicksPerYear: 12, TicksPerQuarter: 3}
	}
	return s.engine.State.Clock.Calendar
}

func (s *Server) localizedErrResp(id json.RawMessage, code int, key string) wire.RPCResponse {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	s.mu.Lock()
	rpcErr := s.rpcErrorKey(code, key, nil)
	s.mu.Unlock()
	return wire.RPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   rpcErr,
	}
}

// HandleRawJSON decodes a single JSON-RPC 2.0 request payload and returns its serialized JSON-RPC 2.0 response.
func (s *Server) HandleRawJSON(ctx context.Context, raw []byte) []byte {
	var req wire.RPCRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		resp := s.localizedErrResp(json.RawMessage("null"), wire.CodeParseError, "modern.err.server.parse_error")
		out, _ := json.Marshal(resp)
		return out
	}
	if req.JSONRPC != "" && req.JSONRPC != "2.0" {
		resp := s.localizedErrResp(req.ID, wire.CodeInvalidRequest, "modern.err.server.invalid_request")
		out, _ := json.Marshal(resp)
		return out
	}
	if strings.TrimSpace(req.Method) == "" {
		resp := s.localizedErrResp(req.ID, wire.CodeInvalidRequest, "modern.err.server.invalid_request")
		out, _ := json.Marshal(resp)
		return out
	}
	resp := s.Dispatch(ctx, req)
	out, _ := json.Marshal(resp)
	return out
}

// Dispatch executes one parsed JSON-RPC 2.0 request atomically under the server lock
// (except CPU-heavy replay.verify which runs unlocked after snapshotting immutable pack config).
func (s *Server) Dispatch(ctx context.Context, req wire.RPCRequest) wire.RPCResponse {
	id := req.ID
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	if req.Method == "replay.verify" {
		s.mu.Lock()
		if s.closed {
			rpcErr := s.rpcErrorKey(wire.CodeInternalError, "modern.err.server.server_closed", nil)
			s.mu.Unlock()
			return wire.RPCResponse{JSONRPC: "2.0", ID: id, Error: rpcErr}
		}
		s.mu.Unlock()
		res, rpcErr := s.handleReplayVerify(req.Params)
		if rpcErr != nil {
			return wire.RPCResponse{JSONRPC: "2.0", ID: id, Error: rpcErr}
		}
		return wire.RPCResponse{JSONRPC: "2.0", ID: id, Result: res}
	}
	s.mu.Lock()
	if s.closed {
		rpcErr := s.rpcErrorKey(wire.CodeInternalError, "modern.err.server.server_closed", nil)
		s.mu.Unlock()
		return wire.RPCResponse{JSONRPC: "2.0", ID: id, Error: rpcErr}
	}
	var (
		res    any
		rpcErr *wire.RPCError
		notify *wire.RPCNotification
	)
	res, rpcErr, notify = s.dispatchLocked(ctx, req.Method, req.Params)
	s.mu.Unlock()

	if notify != nil {
		s.broadcast(*notify)
	}
	if rpcErr != nil {
		return wire.RPCResponse{JSONRPC: "2.0", ID: id, Error: rpcErr}
	}
	return wire.RPCResponse{JSONRPC: "2.0", ID: id, Result: res}
}

func (s *Server) dispatchLocked(ctx context.Context, method string, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	switch method {
	case "session.hello":
		return s.handleHelloLocked(), nil, nil
	case "session.get_prefs":
		return s.prefs, nil, nil
	case "session.set_prefs":
		return s.handleSetPrefsLocked(params)
	case "locale.catalog":
		var req struct {
			Lang string `json:"lang"`
		}
		if len(params) > 0 {
			if err := json.Unmarshal(params, &req); err != nil {
				return nil, s.rpcError(wire.CodeInvalidParams, err), nil
			}
		}
		lang := s.effectiveLangLocked(req.Lang)
		return s.engine.LocaleCatalogWithMorphology(lang), nil, nil
	case "commands.catalog":
		return s.engine.WireCommandCatalogLocalized(s.langFromParamsLocked(params)), nil, nil
	case "challenge.weekly":
		spec := sim.WeeklyChallengeForTime(time.Now().UTC(), s.engine.Bundle.SimPackHash())
		return s.engine.SummarizeChallenge(s.langFromParamsLocked(params), spec), nil, nil
	case "challenge.decode":
		var req struct {
			Code string `json:"code"`
			Lang string `json:"lang"`
		}
		if err := json.Unmarshal(params, &req); err != nil || strings.TrimSpace(req.Code) == "" {
			return nil, s.rpcErrorKey(wire.CodeInvalidParams, "modern.err.server.code_required", nil), nil
		}
		lang := s.effectiveLangLocked(req.Lang)
		spec, rpcErr := s.decodeAndValidateChallengeLocked(req.Code, lang)
		if rpcErr != nil {
			return nil, rpcErr, nil
		}
		return s.engine.SummarizeChallenge(lang, spec), nil, nil
	case "challenge.start":
		return s.handleChallengeStartLocked(ctx, params)
	case "query.launch_catalog":
		return s.handleLaunchCatalogLocked(params)
	case "query.name_pool":
		return s.handleNamePoolLocked(params)
	case "query.wildcard_roll":
		return s.handleWildcardRollLocked(params)
	case "presets.list":
		return s.handlePresetsListLocked()
	case "presets.save":
		return s.handlePresetsSaveLocked(params)
	case "presets.delete":
		return s.handlePresetsDeleteLocked(params)
	case "packs.list":
		return s.handlePacksListLocked(params)
	case "packs.validate":
		return s.handlePacksValidateLocked(params)
	case "packs.apply":
		return s.handlePacksApplyLocked(ctx, params)
	case "replay.export":
		return s.handleReplayExportLocked(ctx, params)
	case "meta.licenses":
		return s.handleMetaLicensesLocked()
	case "timeline.list":
		return s.handleTimelineListLocked(ctx)
	case "timeline.create":
		return s.handleTimelineCreateLocked(ctx, params)
	case "timeline.evolved_world":
		return s.handleTimelineEvolvedWorldLocked(ctx, params)
	case "timeline.load":
		return s.handleTimelineLoadLocked(ctx, params)
	case "timeline.fork":
		return s.handleTimelineForkLocked(ctx, params)
	case "timeline.rename":
		return s.handleTimelineRenameLocked(ctx, params)
	case "timeline.delete":
		return s.handleTimelineDeleteLocked(ctx, params)
	case "timeline.diff":
		return s.handleTimelineDiffLocked(ctx, params)
	case "timeline.save":
		return s.handleTimelineSaveLocked(ctx)
	case "timeline.export_snapshot":
		raw, err := s.engine.EncodeSnapshot()
		if err != nil {
			return nil, s.rpcError(wire.CodeInternalError, err), nil
		}
		return map[string]any{"timeline_id": s.activeTimelineID, "snapshot": json.RawMessage(raw)}, nil, nil
	case "sim.preview":
		return s.handleSimPreviewLocked(params)
	case "sim.apply":
		return s.handleSimApplyLocked(ctx, params)
	case "sim.queue_action":
		return s.handleSimQueueActionLocked(ctx, params)
	case "sim.cancel_queued_action":
		return s.handleSimCancelQueuedActionLocked(ctx, params)
	case "query.planned_actions":
		lang := s.langFromParamsLocked(params)
		return map[string]any{
			"planned_actions":  s.engine.QueryPlannedActions(lang),
			"active_processes": s.engine.QueryActiveProcesses(lang),
		}, nil, nil
	case "sim.advance":
		return s.handleSimAdvanceLocked(ctx, params)
	case "sim.step_until_boundary":
		return s.handleSimStepUntilBoundaryLocked(ctx, params)
	case "sim.resync":
		return s.handleSimResyncLocked(ctx, params)
	case "query.overview":
		return s.engine.WireOverview(s.langFromParamsLocked(params), s.activeTimelineID), nil, nil
	case "query.vital_status":
		return s.engine.WireVitalStatus(s.langFromParamsLocked(params)), nil, nil
	case "query.portfolio":
		return s.engine.WirePortfolio(s.langFromParamsLocked(params)), nil, nil
	case "query.markets":
		var req struct {
			Lang   string `json:"lang"`
			Offset int    `json:"offset"`
			Limit  int    `json:"limit"`
		}
		if len(params) > 0 {
			if err := json.Unmarshal(params, &req); err != nil {
				return nil, s.rpcError(wire.CodeInvalidParams, err), nil
			}
		}
		if req.Limit <= 0 {
			req.Limit = 100
		}
		if req.Limit > MaxQueryLimitRPC {
			req.Limit = MaxQueryLimitRPC
		}
		return s.engine.WireMarkets(s.effectiveLangLocked(req.Lang), req.Offset, req.Limit), nil, nil
	case "query.world_map":
		return s.engine.WireWorldCountries(s.langFromParamsLocked(params)), nil, nil
	case "query.social":
		return s.engine.WireSocialContacts(s.langFromParamsLocked(params)), nil, nil
	case "query.ledger":
		return s.engine.WireLedgerBalances(), nil, nil
	case "query.scenarios":
		return s.engine.WireScenarios(s.langFromParamsLocked(params)), nil, nil
	case "query.interrupts":
		return s.engine.WireInterrupts(s.langFromParamsLocked(params)), nil, nil
	case "query.opportunities":
		return s.engine.WireOpportunities(s.langFromParamsLocked(params)), nil, nil
	case "query.chronicle":
		return s.handleQueryChronicleLocked(ctx, params)
	case "query.telemetry":
		return s.handleQueryTelemetryLocked(ctx, params)
	case "query.hall_of_fame":
		return s.handleQueryHallOfFameLocked(ctx, params)
	case "query.typology":
		return s.engine.QueryTypologyWithArchive(ctx, s.archive, s.langFromParamsLocked(params)), nil, nil
	case "query.agency_rhythm":
		v, err := s.engine.WireQueryGenericView(s.langFromParamsLocked(params), "query.agency_rhythm", params)
		if err != nil {
			return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
		}
		return v, nil, nil
	case "query.sanctuary":
		v, err := s.engine.WireQueryGenericView(s.langFromParamsLocked(params), "query.sanctuary", params)
		if err != nil {
			return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
		}
		return v, nil, nil
	case "query.aspiration_pairs":
		lang := s.langFromParamsLocked(params)
		tv := s.engine.QueryTypologyWithArchive(ctx, s.archive, lang)
		return map[string]any{
			"pairs":      s.engine.QueryAspirationPairs(lang),
			"aspiration": tv.Aspiration,
			"lived_axes": tv.Axes,
		}, nil, nil
	case "sim.save_aspiration_profile":
		var req struct {
			Lang    string `json:"lang"`
			Choices []int  `json:"choices"`
		}
		if len(params) > 0 {
			if err := json.Unmarshal(params, &req); err != nil {
				return nil, s.rpcError(wire.CodeInvalidParams, err), nil
			}
		}
		res, err := s.engine.FitAndSaveAspirationProfile(ctx, s.archive, s.effectiveLangLocked(req.Lang), req.Choices)
		if err != nil {
			return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
		}
		return res, nil, nil
	case "query.my_grain":
		var req struct {
			Lang   string `json:"lang"`
			Offset int    `json:"offset"`
			Limit  int    `json:"limit"`
		}
		if len(params) > 0 {
			if err := json.Unmarshal(params, &req); err != nil {
				return nil, s.rpcError(wire.CodeInvalidParams, err), nil
			}
		}
		if req.Limit > MaxQueryLimitRPC {
			req.Limit = MaxQueryLimitRPC
		}
		return s.engine.QueryMyGrain(ctx, s.archive, s.effectiveLangLocked(req.Lang), req.Offset, req.Limit), nil, nil
	case "query.life_album":
		return s.engine.QueryLifeAlbumWithArchive(ctx, s.archive, s.langFromParamsLocked(params)), nil, nil
	case "query.benchmarks":
		return s.engine.WireCharacterBenchmarks(s.langFromParamsLocked(params)), nil, nil
	case "query.workstation_bundle":
		var req struct {
			Lang             string `json:"lang"`
			IncludeCountries *bool  `json:"include_countries"`
			MarketsLimit     *int   `json:"markets_limit"`
		}
		if len(params) > 0 {
			if err := json.Unmarshal(params, &req); err != nil {
				return nil, s.rpcError(wire.CodeInvalidParams, err), nil
			}
		}
		vis := s.queryUIVisibilityLocked(ctx)
		opts := sim.WorkstationBundleOptions{
			IncludeCountries: true,
			MarketsLimit:     60,
			ContentFilter:    s.prefs.ContentFilter,
			SeenPanels:       vis.SeenPanels,
		}
		if req.IncludeCountries != nil {
			opts.IncludeCountries = *req.IncludeCountries
		}
		if req.MarketsLimit != nil && *req.MarketsLimit >= 0 {
			opts.MarketsLimit = min(*req.MarketsLimit, MaxQueryLimitRPC)
		}
		timelines := s.listTimelinesWireLocked(ctx)
		return s.engine.WireWorkstationBundleWithOptions(s.effectiveLangLocked(req.Lang), s.activeTimelineID, timelines, opts), nil, nil
	case "query.ui_visibility":
		return s.queryUIVisibilityLocked(ctx), nil, nil
	case "ui.mark_panels_seen":
		var req struct {
			Panels []string `json:"panels"`
		}
		if len(params) > 0 {
			if err := json.Unmarshal(params, &req); err != nil {
				return nil, s.rpcError(wire.CodeInvalidParams, err), nil
			}
		}
		if s.archive != nil && s.activeTimelineID != "" && s.engine != nil && s.engine.State != nil && s.engine.State.ActiveActorID != 0 {
			s.seedUISeenPanelsLocked(ctx, s.activeTimelineID)
			if err := s.archive.MarkPanelsSeen(ctx, s.activeTimelineID, s.engine.State.ActiveActorID, req.Panels, s.engine.State.Clock.Tick); err != nil {
				return nil, s.rpcError(wire.CodePersistenceFailed, err), nil
			}
		}
		return s.queryUIVisibilityLocked(ctx), nil, nil
	case "query.biography", "export.biography":
		var req wire.ExportBiographyRequestDTO
		if len(params) > 0 {
			if err := json.Unmarshal(params, &req); err != nil {
				return nil, s.rpcError(wire.CodeInvalidParams, err), nil
			}
		}
		req.Lang = s.effectiveLangLocked(req.Lang)
		res, err := s.engine.WireExportBiography(req)
		if err != nil {
			return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
		}
		return res, nil, nil
	default:
		if strings.HasPrefix(method, "query.") {
			res, err := s.engine.WireQueryGenericView(s.langFromParamsLocked(params), method, params)
			if err != nil {
				return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
			}
			return res, nil, nil
		}
		return nil, s.rpcErrorKey(wire.CodeMethodNotFound, "modern.err.server.method_not_found", nil), nil
	}
}

func (s *Server) effectiveLangLocked(reqLang string) string {
	if strings.TrimSpace(reqLang) != "" {
		return strings.TrimSpace(reqLang)
	}
	if s.prefs.Lang != "" {
		return s.prefs.Lang
	}
	return "en"
}

func (s *Server) langFromParamsLocked(params json.RawMessage) string {
	var p struct {
		Lang string `json:"lang"`
	}
	if len(params) > 0 {
		_ = json.Unmarshal(params, &p)
	}
	return s.effectiveLangLocked(p.Lang)
}

func (s *Server) handleHelloLocked() wire.SessionHelloDTO {
	availCcy := s.engine.AvailableDisplayCurrencies()
	ccyCodes := make([]string, 0, len(availCcy))
	for _, c := range availCcy {
		ccyCodes = append(ccyCodes, c.Code)
	}
	return wire.SessionHelloDTO{
		WireVersion:       wire.WireVersion,
		SimVersion:        sim.SimVersion,
		PackOrder:         s.engine.Bundle.Order,
		PackSimHash:       s.engine.Bundle.SimPackHash(),
		LocaleHash:        s.engine.Bundle.LocaleHash(),
		Languages:         s.engine.AvailableLanguages(),
		DisplayCurrencies: ccyCodes,
		ReserveCurrency:   s.engine.State.ReserveCurrency(),
		ActiveTimelineID:  s.activeTimelineID,
		HeadSeq:           s.headSeq,
		HeadTick:          s.engine.State.Clock.Tick,
		Prefs:             s.prefs,
		Capabilities:      []string{"ws", "http", "stdio", "idempotency", "expected_seq", "push_tick_delta", "mod_packs", "telemetry", "benchmarks", "schema_forms", "launch_catalog", "pack_manager", "replays", "capital_power_tabs"},
	}
}

func (s *Server) handleSetPrefsLocked(params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req wire.SessionPrefsDTO
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, s.rpcError(wire.CodeInvalidParams, err), nil
	}
	if lang := strings.ToLower(strings.TrimSpace(req.Lang)); lang != "" {
		avail := s.engine.AvailableLanguages()
		if slices.Contains(avail, lang) {
			s.prefs.Lang = lang
		} else {
			return nil, s.rpcErrorKey(wire.CodeInvalidInput, "modern.err.server.unsupported_language", nil), nil
		}
	}
	if strings.TrimSpace(req.DisplayCurrency) != "" {
		s.engine.SetDisplayCurrency(req.DisplayCurrency)
		s.prefs.DisplayCurrency = s.engine.DisplayCurrency()
	}
	if strings.TrimSpace(req.DisplayPriceBasis) != "" {
		s.engine.SetDisplayPriceBasis(req.DisplayPriceBasis)
		s.prefs.DisplayPriceBasis = s.engine.DisplayPriceBasis()
	}
	if strings.TrimSpace(req.Units) != "" {
		s.engine.SetMeasurementUnits(req.Units)
		s.prefs.Units = s.engine.MeasurementUnits()
	}
	if strings.TrimSpace(req.Theme) != "" {
		s.prefs.Theme = strings.TrimSpace(req.Theme)
	}
	if cf := strings.ToLower(strings.TrimSpace(req.ContentFilter)); cf != "" {
		s.engine.SetContentFilter(cf)
		s.prefs.ContentFilter = s.engine.ContentFilter()
	}
	if req.LeaveOutFrighteningScenes != nil {
		v := *req.LeaveOutFrighteningScenes
		s.engine.SetLeaveOutFrightening(v)
		s.prefs.LeaveOutFrighteningScenes = &v
	}
	if req.PauseAndReflect != nil {
		v := *req.PauseAndReflect
		s.engine.SetPauseAndReflect(v)
		s.prefs.PauseAndReflect = &v
	}
	if req.HideDecisionCardsAuto != nil {
		v := *req.HideDecisionCardsAuto
		s.prefs.HideDecisionCardsAuto = &v
	}
	if req.DefaultPlaySpeed > 0 {
		s.prefs.DefaultPlaySpeed = req.DefaultPlaySpeed
	}
	if req.BreakReminderMinutes >= 0 && (req.BreakReminderMinutes == 0 || req.BreakReminderMinutes >= 15) {
		s.prefs.BreakReminderMinutes = req.BreakReminderMinutes
	}
	if req.FontScale >= 90 && req.FontScale <= 130 {
		s.prefs.FontScale = req.FontScale
	}
	if req.TutorialCompleted != nil {
		v := *req.TutorialCompleted
		s.prefs.TutorialCompleted = &v
	}
	if req.TutorialHintsEnabled != nil {
		v := *req.TutorialHintsEnabled
		s.prefs.TutorialHintsEnabled = &v
	}
	if req.AudioEnabled != nil {
		v := *req.AudioEnabled
		s.prefs.AudioEnabled = &v
	}
	if req.MasterVolume != nil {
		v := *req.MasterVolume
		s.prefs.MasterVolume = &v
	}
	if req.MusicVolume != nil {
		v := *req.MusicVolume
		s.prefs.MusicVolume = &v
	}
	if req.SFXVolume != nil {
		v := *req.SFXVolume
		s.prefs.SFXVolume = &v
	}
	if mode := strings.ToLower(strings.TrimSpace(req.AutoInvestMode)); mode != "" {
		switch mode {
		case "off", "bonds", "index", "tech", "balanced_50_50":
			s.prefs.AutoInvestMode = mode
		}
	}
	if basis := strings.ToLower(strings.TrimSpace(req.AutoInvestBasis)); basis != "" {
		if basis == "net_income" || basis == "cash_surplus" {
			s.prefs.AutoInvestBasis = basis
		}
	}
	if req.AutoInvestPct >= 5 && req.AutoInvestPct <= 75 {
		s.prefs.AutoInvestPct = req.AutoInvestPct
	}
	if req.AutoInvestReserveMonths >= 3 && req.AutoInvestReserveMonths <= 24 {
		s.prefs.AutoInvestReserveMonths = req.AutoInvestReserveMonths
	}
	if cad := strings.ToLower(strings.TrimSpace(req.DefaultCadence)); cad != "" {
		if parsed, err := kernel.ParseCadenceForCalendar(cad, s.engine.Bundle.Calendar); err == nil {
			s.engine.SetCadence(parsed)
			s.prefs.DefaultCadence = parsed.String()
		}
	}
	if st := strings.ToLower(strings.TrimSpace(req.StorytellerPreset)); st != "" {
		switch st {
		case "calm", "balanced", "intense":
			s.engine.SetStorytellerPreset(st)
			s.prefs.StorytellerPreset = st
		}
	}
	if region := strings.ToLower(strings.TrimSpace(req.DefaultBirthRegion)); region != "" {
		switch region {
		case "whole_world", "europe", "asia", "africa", "americas", "mena", "core_6":
			s.prefs.DefaultBirthRegion = region
		}
	}
	if req.ProMarketsMode != nil {
		v := *req.ProMarketsMode
		s.prefs.ProMarketsMode = &v
	}
	if req.AutopilotDefault != nil {
		v := *req.AutopilotDefault
		s.prefs.AutopilotDefault = &v
	}
	if preset := normalizeServerAutopilotPreset(req.AutopilotPreset); preset != "" {
		s.prefs.AutopilotPreset = preset
	}
	if mm := strings.ToLower(strings.TrimSpace(req.AutopilotMilestoneMode)); mm != "" {
		switch mm {
		case "all", "standard", "minimal", "off", "custom":
			s.prefs.AutopilotMilestoneMode = mm
		}
	}
	if req.AutopilotMilestones != nil {
		v := *req.AutopilotMilestones
		s.prefs.AutopilotMilestones = &v
		if strings.TrimSpace(req.AutopilotMilestoneMode) == "" {
			s.prefs.AutopilotMilestoneMode = "custom"
		}
	}
	if pp := strings.ToLower(strings.TrimSpace(req.PronounPolicy)); pp != "" {
		switch pp {
		case "current", "historical":
			s.engine.SetPronounPolicy(pp)
			s.prefs.PronounPolicy = pp
		}
	}
	_ = s.persistPrefsLocked()
	return s.prefs, nil, nil
}

func (s *Server) listTimelinesWireLocked(ctx context.Context) []wire.TimelineMetaDTO {
	lang := s.effectiveLangLocked("")
	if s.archive == nil {
		prev := s.engine.ExtractActiveTimelinePreview(lang, sim.TimelineMeta{
			ID:        s.activeTimelineID,
			Name:      "Main",
			IsIronman: s.engine.State.IronmanMode,
		})
		return []wire.TimelineMetaDTO{{
			ID:              s.activeTimelineID,
			Name:            "Main",
			Seed:            strconv.FormatUint(s.engine.State.Seed, 10),
			PackSimHash:     s.engine.Bundle.SimPackHash(),
			Packs:           s.engine.Bundle.Order,
			HeadTick:        s.engine.State.Clock.Tick,
			HeadSeq:         s.headSeq,
			IsIronman:       s.engine.State.IronmanMode,
			WorldEpochYear:  s.engine.State.Clock.Calendar.StartYear,
			CharacterName:   prev.CharacterName,
			AgeYears:        prev.AgeYears,
			Year:            prev.Year,
			Month:           prev.Month,
			City:            prev.City,
			Country:         prev.Country,
			Role:            prev.Role,
			NetWorthDisplay: prev.NetWorthDisplay,
			Generation:      prev.Generation,
			SaveKind:        prev.SaveKind,
			UpdatedAt:       prev.UpdatedAt,
		}}
	}
	metas, err := s.archive.ListTimelines(ctx)
	if err != nil {
		return nil
	}
	if s.previewCache == nil {
		s.previewCache = make(map[string]sim.TimelinePreviewMeta)
	}
	out := make([]wire.TimelineMetaDTO, 0, len(metas))
	for _, m := range metas {
		var prev sim.TimelinePreviewMeta
		if m.ID == s.activeTimelineID {
			prev = s.engine.ExtractActiveTimelinePreview(lang, m)
		} else {
			cacheKey := fmt.Sprintf("%s|%d|%d|%s|%s", m.ID, m.HeadTick, m.HeadSeq, lang, s.prefs.DisplayCurrency)
			if cached, ok := s.previewCache[cacheKey]; ok {
				prev = cached
			} else {
				prev = s.engine.ExtractStoredTimelinePreview(ctx, s.archive, lang, m)
				s.previewCache[cacheKey] = prev
			}
		}
		out = append(out, wire.TimelineMetaDTO{
			ID:               m.ID,
			Name:             s.engine.LocalizeTimelineName(lang, m.Name, m.ScenarioID),
			ParentID:         m.ParentID,
			ForkTick:         m.ForkTick,
			ForkSeq:          m.ForkSeq,
			Seed:             strconv.FormatUint(m.Seed, 10),
			PackSimHash:      m.PackSimHash,
			Packs:            m.Packs,
			HeadTick:         m.HeadTick,
			HeadSeq:          m.HeadSeq,
			CreatedAt:        m.CreatedAt,
			IsIronman:        m.IsIronman,
			ScenarioID:       m.ScenarioID,
			QuickStartPreset: m.QuickStartPreset,
			WorldEpochYear:   m.WorldEpochYear,
			CharacterName:    prev.CharacterName,
			AgeYears:         prev.AgeYears,
			Year:             prev.Year,
			Month:            prev.Month,
			City:             prev.City,
			Country:          prev.Country,
			Role:             prev.Role,
			NetWorthDisplay:  prev.NetWorthDisplay,
			Generation:       prev.Generation,
			SaveKind:         prev.SaveKind,
			UpdatedAt:        prev.UpdatedAt,
		})
	}
	return out
}

func (s *Server) handleTimelineListLocked(ctx context.Context) (any, *wire.RPCError, *wire.RPCNotification) {
	return map[string]any{
		"active_timeline_id": s.activeTimelineID,
		"timelines":          s.listTimelinesWireLocked(ctx),
	}, nil, nil
}

func (s *Server) handleTimelineCreateLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req wire.TimelineCreateRequestDTO
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	launchOpts, err := sim.ParseLaunchOptionsDTO(req.Launch)
	if err != nil {
		return nil, s.rpcError(wire.CodeInvalidInput, err), nil
	}
	seed := s.cfg.Seed + uint64(time.Now().UTC().UnixNano()&0xffff) // #nosec G115 -- bounded non-negative bitmask
	if strings.TrimSpace(req.Seed) != "" {
		v, pErr := strconv.ParseUint(strings.TrimSpace(req.Seed), 10, 64)
		if pErr != nil {
			return nil, s.rpcError(wire.CodeInvalidInput, pErr), nil
		}
		seed = v
	}
	cadence := s.cfg.Cadence
	if strings.TrimSpace(req.Cadence) != "" {
		c, cErr := kernel.ParseCadenceForCalendar(req.Cadence, s.engine.Bundle.Calendar)
		if cErr != nil {
			return nil, s.rpcError(wire.CodeInvalidInput, cErr), nil
		}
		cadence = c
	}
	eng, err := sim.NewPlayableEngineFromBundle(s.engine.Bundle, seed, cadence, launchOpts)
	if err != nil {
		return nil, s.rpcError(wire.CodeInternalError, err), nil
	}
	s.applyPrefsToEngineLocked(eng)

	tlID := strings.TrimSpace(req.ID)
	if tlID == "" {
		tlID = fmt.Sprintf("tl-%d", time.Now().UTC().UnixNano())
	}
	tlName := strings.TrimSpace(req.Name)
	if tlName == "" {
		tlName = tlID
	}

	s.engine = eng
	s.activeTimelineID = tlID
	s.activeLaunchOpts = launchOpts
	s.headSeq = 0
	if err := s.persistInitialTimelineLocked(ctx, tlID, tlName, launchOpts); err != nil {
		return nil, s.rpcError(wire.CodePersistenceFailed, err), nil
	}
	return s.handleSimResyncLocked(ctx, nil)
}

func parseFlexibleSeed(raw json.RawMessage) (uint64, bool, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return 0, false, nil
	}
	if strings.HasPrefix(trimmed, `"`) {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return 0, false, err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return 0, false, nil
		}
		v, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return 0, false, err
		}
		return v, true, nil
	}
	var v uint64
	if err := json.Unmarshal(raw, &v); err != nil {
		return 0, false, err
	}
	return v, true, nil
}

func (s *Server) decodeAndValidateChallengeLocked(code, lang string) (sim.ChallengeSpec, *wire.RPCError) {
	spec, err := sim.DecodeChallengeCode(code)
	if err != nil {
		if errors.Is(err, sim.ErrChallengeCodeTooLong) {
			return sim.ChallengeSpec{}, s.rpcErrorKeyLang(wire.CodeInvalidInput, "modern.err.server.challenge_code_too_long", lang, nil)
		}
		return sim.ChallengeSpec{}, s.rpcErrorKeyLang(wire.CodeInvalidInput, "modern.err.server.challenge_code_invalid", lang, nil)
	}
	if err := s.engine.ValidateChallengeSpec(spec); err != nil {
		if errors.Is(err, sim.ErrChallengeUnknownScenario) {
			return sim.ChallengeSpec{}, s.rpcErrorKeyLang(wire.CodeInvalidInput, "modern.err.server.challenge_unknown_scenario", lang, nil)
		}
		if errors.Is(err, sim.ErrChallengePackHashMismatch) {
			return sim.ChallengeSpec{}, s.rpcErrorKeyLang(wire.CodePackHashMismatch, "modern.err.server.challenge_pack_hash_mismatch", lang, nil)
		}
		return sim.ChallengeSpec{}, s.rpcErrorLang(wire.CodeInvalidInput, err, lang)
	}
	return spec, nil
}

func (s *Server) handleTimelineEvolvedWorldLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		ID           string                 `json:"id,omitempty"`
		Name         string                 `json:"name,omitempty"`
		FromTimeline string                 `json:"from_timeline_id,omitempty"`
		FromTick     *kernel.Tick           `json:"from_tick,omitempty"`
		TargetYear   int                    `json:"target_year,omitempty"`
		Seed         json.RawMessage        `json:"seed,omitempty"`
		Launch       *wire.LaunchOptionsDTO `json:"launch,omitempty"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	parsedSeed, hasSeed, seedErr := parseFlexibleSeed(req.Seed)
	if seedErr != nil {
		return nil, s.rpcError(wire.CodeInvalidInput, seedErr), nil
	}
	if fromID := strings.TrimSpace(req.FromTimeline); fromID != "" {
		if s.archive == nil {
			return nil, s.rpcErrorKey(wire.CodePersistenceFailed, "modern.err.server.archive_not_configured", nil), nil
		}
		if req.FromTick != nil {
			raw, _, _, err := s.archive.LoadNearestKeyframe(ctx, fromID, *req.FromTick)
			if err != nil {
				return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
			}
			if _, err := s.engine.LoadSnapshot(raw); err != nil {
				return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
			}
		} else {
			if err := s.loadTimelineLocked(ctx, fromID); err != nil {
				return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
			}
		}
		if req.TargetYear > 0 {
			if err := s.engine.EvolveWorldToYear(req.TargetYear); err != nil {
				return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
			}
		}
	} else if req.TargetYear > 0 {
		// PT-59: When target_year is requested without from_timeline_id, start a clean evolved world
		// (no prior timeline chronicle bleed) and advance headlessly to target_year once.
		seed := s.engine.State.Seed
		if hasSeed && parsedSeed != 0 {
			seed = parsedSeed
		}
		freshEng, err := sim.NewEngineFromBundle(s.engine.Bundle, seed, s.cfg.Cadence)
		if err != nil {
			return nil, s.rpcError(wire.CodeInternalError, err), nil
		}
		freshEng.State.Chronicle = nil
		if err := freshEng.EvolveWorldToYear(req.TargetYear); err != nil {
			return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
		}
		freshEng.State.Chronicle = nil
		s.engine = freshEng
	}

	launchOpts := sim.DefaultLaunchOptions()
	launchOpts.Mode = sim.LaunchModeRandomBirth
	if s.prefs.DefaultBirthRegion != "" {
		launchOpts.BirthRegion = s.prefs.DefaultBirthRegion
	}
	if s.prefs.StorytellerPreset != "" {
		launchOpts.StorytellerPreset = s.prefs.StorytellerPreset
	}
	if req.Launch != nil {
		parsed, err := sim.ParseLaunchOptionsDTO(*req.Launch)
		if err != nil {
			return nil, s.rpcError(wire.CodeInvalidInput, err), nil
		}
		launchOpts = parsed
	}

	if _, err := s.engine.SpawnNewLifeInEvolvedWorld(launchOpts); err != nil {
		return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
	}
	if s.prefs.StorytellerPreset != "" {
		s.engine.SetStorytellerPreset(s.prefs.StorytellerPreset)
	}
	if s.prefs.PronounPolicy != "" {
		s.engine.SetPronounPolicy(s.prefs.PronounPolicy)
	}
	s.applyPrefsToEngineLocked(s.engine)

	tlID := strings.TrimSpace(req.ID)
	if tlID == "" {
		tlID = fmt.Sprintf("ev-%d", time.Now().UTC().UnixNano())
	}
	tlName := strings.TrimSpace(req.Name)
	if tlName == "" {
		yr := s.engine.State.Clock.Calendar.StartYear + int(s.engine.State.Clock.Tick/12)
		tlName = fmt.Sprintf("Evolved World %d", yr)
	}
	s.activeTimelineID = tlID
	s.activeLaunchOpts = launchOpts
	s.headSeq = 0
	if err := s.persistInitialTimelineLocked(ctx, tlID, tlName, launchOpts); err != nil {
		return nil, s.rpcError(wire.CodePersistenceFailed, err), nil
	}
	return s.handleSimResyncLocked(ctx, nil)
}

func (s *Server) handleChallengeStartLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		Code string `json:"code"`
		Name string `json:"name,omitempty"`
		Lang string `json:"lang,omitempty"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	lang := s.effectiveLangLocked(req.Lang)
	var spec sim.ChallengeSpec
	if strings.TrimSpace(req.Code) != "" {
		decoded, rpcErr := s.decodeAndValidateChallengeLocked(req.Code, lang)
		if rpcErr != nil {
			return nil, rpcErr, nil
		}
		spec = decoded
	} else {
		spec = sim.WeeklyChallengeForTime(time.Now().UTC(), s.engine.Bundle.SimPackHash())
	}
	launchOpts := sim.LaunchOptionsForChallenge(spec)
	eng, err := sim.NewPlayableEngineFromBundle(s.engine.Bundle, spec.Seed, s.cfg.Cadence, launchOpts)
	if err != nil {
		return nil, s.rpcError(wire.CodeInternalError, err), nil
	}
	s.applyPrefsToEngineLocked(eng)

	sum := eng.SummarizeChallenge(s.prefs.Lang, spec)
	tlID := fmt.Sprintf("ch-%d", time.Now().UTC().UnixNano())
	tlName := strings.TrimSpace(req.Name)
	if tlName == "" {
		tlName = sum.Title
	}
	s.engine = eng
	s.activeTimelineID = tlID
	s.activeLaunchOpts = launchOpts
	s.headSeq = 0
	if err := s.persistInitialTimelineLocked(ctx, tlID, tlName, launchOpts); err != nil {
		return nil, s.rpcError(wire.CodePersistenceFailed, err), nil
	}
	return s.handleSimResyncLocked(ctx, nil)
}

func (s *Server) handleTimelineLoadLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		TimelineID string `json:"timeline_id"`
	}
	if err := json.Unmarshal(params, &req); err != nil || strings.TrimSpace(req.TimelineID) == "" {
		return nil, s.rpcErrorKey(wire.CodeInvalidParams, "modern.err.server.timeline_id_required", nil), nil
	}
	if err := s.loadTimelineLocked(ctx, strings.TrimSpace(req.TimelineID)); err != nil {
		return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
	}
	return s.handleSimResyncLocked(ctx, nil)
}

func (s *Server) handleTimelineForkLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	if s.archive == nil {
		return nil, s.rpcErrorKey(wire.CodePersistenceFailed, "modern.err.server.archive_not_configured", nil), nil
	}
	if s.engine.IsIronman() {
		return nil, s.rpcErrorKey(wire.CodeIronmanForbidden, "modern.err.server.ironman_fork_forbidden", nil), nil
	}
	var req wire.TimelineForkRequestDTO
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	parentID := strings.TrimSpace(req.ParentID)
	if parentID == "" {
		parentID = s.activeTimelineID
	} else if parentID != s.activeTimelineID {
		return nil, s.rpcErrorKey(wire.CodeConflict, "modern.err.server.fork_parent_mismatch", nil), nil
	}
	childID := strings.TrimSpace(req.ChildID)
	if childID == "" {
		childID = fmt.Sprintf("fork-%d", time.Now().UTC().UnixNano())
	}
	childName := strings.TrimSpace(req.Name)
	if childName == "" {
		childName = childID
	}
	snap, err := s.engine.EncodeSnapshot()
	if err != nil {
		return nil, s.rpcError(wire.CodeInternalError, err), nil
	}
	meta, err := s.archive.ForkTimeline(
		ctx, parentID, childID, childName,
		s.engine.State.Clock.Tick, s.headSeq, s.engine.State.ChronSeqCounter, snap,
	)
	if err != nil {
		return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
	}
	s.activeTimelineID = childID
	s.engine.AttachTimelineArchive(s.archive, childID)
	return wire.TimelineMetaDTO{
		ID:               meta.ID,
		Name:             meta.Name,
		ParentID:         meta.ParentID,
		ForkTick:         meta.ForkTick,
		ForkSeq:          meta.ForkSeq,
		Seed:             strconv.FormatUint(meta.Seed, 10),
		PackSimHash:      meta.PackSimHash,
		Packs:            meta.Packs,
		HeadTick:         meta.HeadTick,
		HeadSeq:          meta.HeadSeq,
		CreatedAt:        meta.CreatedAt,
		IsIronman:        meta.IsIronman,
		ScenarioID:       meta.ScenarioID,
		QuickStartPreset: meta.QuickStartPreset,
		WorldEpochYear:   meta.WorldEpochYear,
	}, nil, nil
}

func (s *Server) handleTimelineRenameLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	if s.archive == nil {
		return nil, s.rpcErrorKey(wire.CodePersistenceFailed, "modern.err.server.archive_not_configured", nil), nil
	}
	var req struct {
		TimelineID string `json:"timeline_id"`
		Name       string `json:"name"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, s.rpcError(wire.CodeInvalidParams, err), nil
	}
	tlID := strings.TrimSpace(req.TimelineID)
	if tlID == "" {
		return nil, s.rpcErrorKey(wire.CodeInvalidParams, "modern.err.server.timeline_id_required", nil), nil
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, s.rpcErrorKey(wire.CodeInvalidInput, "modern.err.server.timeline_name_required", nil), nil
	}
	if rs := []rune(name); len(rs) > 80 {
		name = string(rs[:80])
	}
	meta, err := s.archive.RenameTimeline(ctx, tlID, name)
	if err != nil {
		return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
	}
	s.previewCache = nil
	return map[string]any{
		"timeline_id": meta.ID,
		"name":        meta.Name,
		"timelines":   s.listTimelinesWireLocked(ctx),
	}, nil, nil
}

func (s *Server) handleTimelineDeleteLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	if s.archive == nil {
		return nil, s.rpcErrorKey(wire.CodePersistenceFailed, "modern.err.server.archive_not_configured", nil), nil
	}
	var req struct {
		TimelineID string `json:"timeline_id"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, s.rpcError(wire.CodeInvalidParams, err), nil
	}
	tlID := strings.TrimSpace(req.TimelineID)
	if tlID == "" {
		return nil, s.rpcErrorKey(wire.CodeInvalidParams, "modern.err.server.timeline_id_required", nil), nil
	}
	if tlID == s.activeTimelineID {
		return nil, s.rpcErrorKey(wire.CodeConflict, "modern.err.server.cannot_delete_active_timeline", nil), nil
	}
	if err := s.archive.DeleteTimeline(ctx, tlID); err != nil {
		return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
	}
	s.previewCache = nil
	return map[string]any{
		"deleted":            true,
		"timeline_id":        tlID,
		"active_timeline_id": s.activeTimelineID,
		"timelines":          s.listTimelinesWireLocked(ctx),
	}, nil, nil
}

func (s *Server) handleTimelineDiffLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	if s.archive == nil {
		return nil, s.rpcErrorKey(wire.CodePersistenceFailed, "modern.err.server.archive_not_configured", nil), nil
	}
	var req struct {
		BranchAID   string `json:"branch_a_id"`
		BranchBID   string `json:"branch_b_id"`
		LatestHeads bool   `json:"latest_heads"`
		Lang        string `json:"lang"`
	}
	if err := json.Unmarshal(params, &req); err != nil || req.BranchAID == "" || req.BranchBID == "" {
		return nil, s.rpcErrorKey(wire.CodeInvalidParams, "modern.err.server.diff_branches_required", nil), nil
	}
	diff, err := s.engine.DiffStoredTimelineArchives(ctx, s.archive, s.effectiveLangLocked(req.Lang), req.BranchAID, req.BranchBID, req.LatestHeads)
	if err != nil {
		return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
	}
	metrics := make([]wire.TimelineMetricDiffDTO, 0, len(diff.ActorMetrics))
	for _, m := range diff.ActorMetrics {
		metrics = append(metrics, wire.TimelineMetricDiffDTO{
			Metric:  m.Key,
			ValueA:  m.ValueARaw,
			ValueB:  m.ValueBRaw,
			DeltaBA: m.DeltaRaw,
		})
	}
	out := wire.TimelineDiffWireDTO{
		BranchAID:  req.BranchAID,
		BranchBID:  req.BranchBID,
		LCABranch:  diff.LCABranchID,
		LCATick:    diff.LCAForkTick,
		CommonTick: diff.CommonTick,
		Metrics:    metrics,
	}
	return out, nil, nil
}

func (s *Server) handleTimelineSaveLocked(ctx context.Context) (any, *wire.RPCError, *wire.RPCNotification) {
	if s.engine == nil || s.engine.State == nil {
		return nil, s.rpcErrorKey(wire.CodeInternalError, "modern.err.server.engine_not_initialized", nil), nil
	}
	snap, err := s.engine.EncodeSnapshot()
	if err != nil {
		return nil, s.rpcError(wire.CodeInternalError, err), nil
	}
	persisted := false
	if s.archive != nil {
		if err := s.archive.SaveKeyframeSync(ctx, s.activeTimelineID, s.engine.State.Clock.Tick, s.headSeq, snap); err != nil {
			return nil, s.rpcError(wire.CodePersistenceFailed, err), nil
		}
		s.lastKeyframeTick = s.engine.State.Clock.Tick
		persisted = true
	}
	return map[string]any{
		"saved":       true,
		"persisted":   persisted,
		"timeline_id": s.activeTimelineID,
		"head_seq":    s.headSeq,
		"tick":        s.engine.State.Clock.Tick,
	}, nil, nil
}

func (s *Server) handleSimPreviewLocked(params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		Lang    string          `json:"lang"`
		Type    string          `json:"type"`
		Payload json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal(params, &req); err != nil || strings.TrimSpace(req.Type) == "" {
		return nil, s.rpcErrorKey(wire.CodeInvalidParams, "modern.err.server.command_type_required", nil), nil
	}
	env := kernel.CommandEnvelope{
		TimelineID: s.activeTimelineID,
		Tick:       s.engine.State.Clock.Tick,
		Type:       strings.TrimSpace(req.Type),
		Payload:    req.Payload,
	}
	return s.engine.Preview(s.effectiveLangLocked(req.Lang), env), nil, nil
}

func (s *Server) handleSimApplyLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req wire.CommandEnvelopeDTO
	if err := json.Unmarshal(params, &req); err != nil || strings.TrimSpace(req.Type) == "" {
		return nil, s.rpcErrorKey(wire.CodeInvalidParams, "modern.err.server.command_envelope_required", nil), nil
	}
	tlID := s.activeTimelineID
	if strings.TrimSpace(req.TimelineID) != "" && strings.TrimSpace(req.TimelineID) != tlID {
		return nil, s.rpcErrorKey(wire.CodeConflict, "modern.err.server.timeline_mismatch", nil), nil
	}
	// 1. Idempotency deduplication before sequence check.
	if s.archive != nil && strings.TrimSpace(req.IdempotencyKey) != "" {
		rec, found, err := s.archive.LookupIdempotencyKey(ctx, tlID, req.IdempotencyKey)
		if err != nil {
			return nil, s.rpcError(wire.CodePersistenceFailed, err), nil
		}
		if found && len(rec.ResultJSON) > 0 {
			var cached wire.CommandReceiptDTO
			if uErr := json.Unmarshal(rec.ResultJSON, &cached); uErr == nil {
				cached.Deduplicated = true
				return cached, nil, nil
			}
		}
	}
	// 2. Optimistic concurrency check (ExpectedSeq).
	if req.ExpectedSeq != nil && *req.ExpectedSeq != s.headSeq {
		return nil, s.rpcErrorKey(wire.CodeSeqMismatch, "modern.err.server.seq_mismatch", nil), nil
	}

	prevChronSeq := s.engine.State.ChronSeqCounter
	prevActorID := s.engine.State.ActiveActorID
	nextSeq := s.headSeq + 1
	env := kernel.CommandEnvelope{
		TimelineID: tlID,
		SeqNo:      nextSeq,
		Tick:       s.engine.State.Clock.Tick,
		Type:       strings.TrimSpace(req.Type),
		Payload:    req.Payload,
	}
	lang := s.prefs.Lang
	_, err := s.engine.Apply(env)
	if err != nil {
		var blk *sim.ActionBlockedError
		if errors.As(err, &blk) {
			return nil, s.rpcErrorLang(wire.CodeSimBlocked, err, lang), nil
		}
		return nil, s.rpcErrorLang(sim.MapErrorToWireCode(err), err, lang), nil
	}

	newChron := s.engine.StateChronicleSince(prevChronSeq)
	noticeText := s.engine.ConsumeNotice(lang)
	var notice *wire.LocalizedText
	if noticeText != "" {
		notice = &wire.LocalizedText{Key: "notice", Text: noticeText}
	}
	receipt := wire.CommandReceiptDTO{
		TimelineID:  tlID,
		Applied:     true,
		NewSeq:      nextSeq,
		Tick:        s.engine.State.Clock.Tick,
		Date:        s.engine.State.Clock.FormatLang(s.engine.State.Clock.Tick, lang),
		CommandType: env.Type,
		Notice:      notice,
	}
	if intrs := s.engine.WireInterrupts(lang); len(intrs) > 0 {
		head := intrs[0]
		receipt.HeadInterrupt = &head
	}

	if s.archive != nil {
		receiptRaw, _ := json.Marshal(receipt)
		batch := sim.TurnBatch{
			HeadTick:     s.engine.State.Clock.Tick,
			HeadSeq:      nextSeq,
			HeadChronSeq: s.engine.State.ChronSeqCounter,
			Commands:     []kernel.CommandEnvelope{env},
			CommandMeta: map[uint64]sim.CommandLogMeta{
				nextSeq: {
					IdempotencyKey: strings.TrimSpace(req.IdempotencyKey),
					ResultJSON:     receiptRaw,
				},
			},
			NewChronicle: newChron,
			Telemetry:    s.engine.CollectMonthlyTelemetry(),
		}
		if pErr := s.archive.RecordTurn(ctx, tlID, batch); pErr != nil {
			// Roll back in-memory engine state deterministically from durable SQLite so memory never diverges.
			if rbErr := s.loadTimelineLocked(ctx, tlID); rbErr != nil {
				return nil, s.rpcError(wire.CodePersistenceFailed, fmt.Errorf("%w (rollback reload failed: %w)", pErr, rbErr)), nil
			}
			return nil, s.rpcError(wire.CodePersistenceFailed, pErr), nil
		}
		if s.engine.State.MaxChronicle == 0 {
			s.engine.PruneArchivedPersonalChronicle(200)
		}
	}
	s.headSeq = nextSeq
	if s.engine.State.ActiveActorID != 0 && s.engine.State.ActiveActorID != prevActorID {
		s.seedUISeenPanelsLocked(ctx, tlID)
	}
	return receipt, nil, nil
}

func (s *Server) handleSimQueueActionLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		Type    string          `json:"type"`
		Payload json.RawMessage `json:"payload,omitempty"`
		Lang    string          `json:"lang,omitempty"`
	}
	if err := json.Unmarshal(params, &req); err != nil || strings.TrimSpace(req.Type) == "" {
		return nil, s.rpcErrorKey(wire.CodeInvalidParams, "modern.err.server.command_type_required", nil), nil
	}
	lang := s.effectiveLangLocked(req.Lang)
	cmdType := strings.TrimSpace(req.Type)
	dto, err := s.engine.QueuePlannedAction(lang, kernel.CommandEnvelope{
		Type:    cmdType,
		Payload: req.Payload,
	})
	if err != nil {
		return nil, s.rpcErrorLang(sim.MapErrorToWireCode(err), err, lang), nil
	}
	nextSeq := s.headSeq + 1
	if s.archive != nil {
		logPayload, _ := json.Marshal(sim.QueueActionLogPayload{
			Type:    cmdType,
			Payload: req.Payload,
			Lang:    lang,
		})
		env := kernel.CommandEnvelope{
			TimelineID: s.activeTimelineID,
			SeqNo:      nextSeq,
			Tick:       s.engine.State.Clock.Tick,
			Type:       sim.LogCmdQueueAction,
			Payload:    logPayload,
		}
		batch := sim.TurnBatch{
			HeadTick:     s.engine.State.Clock.Tick,
			HeadSeq:      nextSeq,
			HeadChronSeq: s.engine.State.ChronSeqCounter,
			Commands:     []kernel.CommandEnvelope{env},
		}
		if pErr := s.archive.RecordTurn(ctx, s.activeTimelineID, batch); pErr != nil {
			if rbErr := s.loadTimelineLocked(ctx, s.activeTimelineID); rbErr != nil {
				return nil, s.rpcErrorLang(wire.CodePersistenceFailed, fmt.Errorf("%w (rollback reload failed: %w)", pErr, rbErr), lang), nil
			}
			return nil, s.rpcErrorLang(wire.CodePersistenceFailed, pErr, lang), nil
		}
	}
	s.headSeq = nextSeq
	return map[string]any{
		"planned_action":   dto,
		"planned_actions":  s.engine.QueryPlannedActions(lang),
		"active_processes": s.engine.QueryActiveProcesses(lang),
		"head_seq":         s.headSeq,
	}, nil, nil
}

func (s *Server) handleSimCancelQueuedActionLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		ID   string `json:"id"`
		Lang string `json:"lang,omitempty"`
	}
	if err := json.Unmarshal(params, &req); err != nil || strings.TrimSpace(req.ID) == "" {
		return nil, s.rpcErrorKey(wire.CodeInvalidParams, "modern.err.server.planned_action_id_required", nil), nil
	}
	lang := s.effectiveLangLocked(req.Lang)
	targetID := strings.TrimSpace(req.ID)
	ok, err := s.engine.CancelPlannedAction(lang, targetID)
	if err != nil {
		return nil, s.rpcErrorLang(sim.MapErrorToWireCode(err), err, lang), nil
	}
	nextSeq := s.headSeq + 1
	if s.archive != nil {
		logPayload, _ := json.Marshal(sim.CancelQueuedActionLogPayload{
			ID:   targetID,
			Lang: lang,
		})
		env := kernel.CommandEnvelope{
			TimelineID: s.activeTimelineID,
			SeqNo:      nextSeq,
			Tick:       s.engine.State.Clock.Tick,
			Type:       sim.LogCmdCancelQueuedAction,
			Payload:    logPayload,
		}
		batch := sim.TurnBatch{
			HeadTick:     s.engine.State.Clock.Tick,
			HeadSeq:      nextSeq,
			HeadChronSeq: s.engine.State.ChronSeqCounter,
			Commands:     []kernel.CommandEnvelope{env},
		}
		if pErr := s.archive.RecordTurn(ctx, s.activeTimelineID, batch); pErr != nil {
			if rbErr := s.loadTimelineLocked(ctx, s.activeTimelineID); rbErr != nil {
				return nil, s.rpcErrorLang(wire.CodePersistenceFailed, fmt.Errorf("%w (rollback reload failed: %w)", pErr, rbErr), lang), nil
			}
			return nil, s.rpcErrorLang(wire.CodePersistenceFailed, pErr, lang), nil
		}
	}
	s.headSeq = nextSeq
	return map[string]any{
		"cancelled":        ok,
		"id":               targetID,
		"planned_actions":  s.engine.QueryPlannedActions(lang),
		"active_processes": s.engine.QueryActiveProcesses(lang),
		"head_seq":         s.headSeq,
	}, nil, nil
}

func (s *Server) handleSimAdvanceLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req wire.AdvanceRequestDTO
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	tlID := s.activeTimelineID
	if strings.TrimSpace(req.TimelineID) != "" && strings.TrimSpace(req.TimelineID) != tlID {
		return nil, s.rpcErrorKey(wire.CodeConflict, "modern.err.server.timeline_mismatch", nil), nil
	}
	if s.archive != nil && strings.TrimSpace(req.IdempotencyKey) != "" {
		rec, found, err := s.archive.LookupIdempotencyKey(ctx, tlID, req.IdempotencyKey)
		if err != nil {
			return nil, s.rpcError(wire.CodePersistenceFailed, err), nil
		}
		if found && len(rec.ResultJSON) > 0 {
			var cached wire.TickDeltaDTO
			if uErr := json.Unmarshal(rec.ResultJSON, &cached); uErr == nil {
				return cached, nil, nil
			}
		}
	}
	if req.ExpectedSeq != nil && *req.ExpectedSeq != s.headSeq {
		return nil, s.rpcErrorKey(wire.CodeSeqMismatch, "modern.err.server.seq_mismatch", nil), nil
	}

	ticks := req.Ticks
	if ticks <= 0 && strings.TrimSpace(req.Cadence) != "" {
		cad, cErr := kernel.ParseCadenceForCalendar(req.Cadence, s.engine.Bundle.Calendar)
		if cErr != nil {
			return nil, s.rpcError(wire.CodeInvalidInput, cErr), nil
		}
		ticks = int64(cad)
	}
	if ticks <= 0 {
		ticks = int64(s.engine.State.Clock.Cadence)
	}
	if ticks <= 0 {
		ticks = 1
	}
	if ticks > MaxAdvanceTicksRPC {
		ticks = MaxAdvanceTicksRPC
	}

	fromSeq := s.headSeq
	adv, err := s.engine.Advance(ticks)
	if err != nil {
		return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
	}
	var autoEnvs []kernel.CommandEnvelope
	if adv.TicksExecuted > 0 && s.prefs.AutoInvestMode != "" && s.prefs.AutoInvestMode != "off" {
		autoEnvs = s.engine.RunMonthlyAutoInvestEnvelopes(s.prefs.Lang, sim.AutoInvestConfig{
			Mode:          s.prefs.AutoInvestMode,
			Basis:         s.prefs.AutoInvestBasis,
			Pct:           s.prefs.AutoInvestPct,
			ReserveMonths: s.prefs.AutoInvestReserveMonths,
		})
	}

	lang := s.prefs.Lang
	nextSeq := s.headSeq + 1
	finalSeq := nextSeq + uint64(len(autoEnvs))
	hud := s.engine.QueryHUD(lang, tlID)
	chronTexts := make([]wire.LocalizedText, 0, len(adv.NewChronicle))
	for _, c := range adv.NewChronicle {
		chronTexts = append(chronTexts, wire.LocalizedText{
			Key:  c.Text.Key,
			Text: s.engine.RenderTextRef(lang, c.Text),
		})
	}
	cashLocal := s.engine.WireMoney(hud.CashLocal, hud.CashCurrency)
	delta := wire.TickDeltaDTO{
		WireVersion:         wire.WireVersion,
		TimelineID:          tlID,
		ActiveActorID:       wire.NewEntityIDStr(s.engine.State.ActiveActorID),
		FromSeq:             fromSeq,
		ToSeq:               finalSeq,
		Tick:                s.engine.State.Clock.Tick,
		Date:                s.engine.State.Clock.FormatLang(s.engine.State.Clock.Tick, lang),
		TicksExecuted:       adv.TicksExecuted,
		PausedByInterrupt:   adv.PausedByInterrupt,
		PausedByMilestone:   adv.PausedByMilestone,
		PausedReason:        adv.PausedReason,
		AutopilotPausedNote: s.engine.RenderAutopilotPausedNote(lang, adv.AutopilotPausedReasonKey),
		PendingInterrupts:   len(s.engine.State.PendingInterrupts),
		OpportunitiesCount:  len(s.engine.State.Opportunities),
		NewChronicle:        chronTexts,
		NewChronicleEntries: s.engine.WireChronicleEntries(lang, adv.NewChronicle),
		NetWorthUSD:         s.engine.WireMoney(hud.NetWorthUSD, s.engine.State.ReserveCurrency()),
		CashLocal:           &cashLocal,
		AgeYears:            hud.AgeYears,
		Alive:               hud.Alive,
		Health:              hud.Health,
		Stress:              hud.Stress,
	}
	if intrs := s.engine.WireInterrupts(lang); len(intrs) > 0 {
		head := intrs[0]
		delta.HeadInterrupt = &head
	}

	if s.archive != nil {
		deltaRaw, _ := json.Marshal(delta)
		advPayload, _ := json.Marshal(map[string]any{"ticks": adv.TicksExecuted})
		cmds := make([]kernel.CommandEnvelope, 0, 1+len(autoEnvs))
		cmds = append(cmds, kernel.CommandEnvelope{
			TimelineID: tlID,
			SeqNo:      nextSeq,
			Tick:       s.engine.State.Clock.Tick,
			Type:       "advance",
			Payload:    advPayload,
		})
		for i, ae := range autoEnvs {
			ae.TimelineID = tlID
			ae.SeqNo = nextSeq + 1 + uint64(i)
			ae.Tick = s.engine.State.Clock.Tick
			cmds = append(cmds, ae)
		}
		batch := sim.TurnBatch{
			HeadTick:     s.engine.State.Clock.Tick,
			HeadSeq:      finalSeq,
			HeadChronSeq: s.engine.State.ChronSeqCounter,
			Commands:     cmds,
			CommandMeta: map[uint64]sim.CommandLogMeta{
				nextSeq: {
					IdempotencyKey: strings.TrimSpace(req.IdempotencyKey),
					ResultJSON:     deltaRaw,
				},
			},
			NewChronicle: adv.NewChronicle,
			Telemetry:    s.engine.CollectMonthlyTelemetry(),
		}
		if pErr := s.archive.RecordTurn(ctx, tlID, batch); pErr != nil {
			if rbErr := s.loadTimelineLocked(ctx, tlID); rbErr != nil {
				return nil, s.rpcError(wire.CodePersistenceFailed, fmt.Errorf("%w (rollback reload failed: %w)", pErr, rbErr)), nil
			}
			return nil, s.rpcError(wire.CodePersistenceFailed, pErr), nil
		}
		if s.engine.State.MaxChronicle == 0 {
			s.engine.PruneArchivedPersonalChronicle(200)
		}
		if s.engine.State.Clock.Tick-s.lastKeyframeTick >= keyframeIntervalTicks {
			if snap, sErr := s.engine.EncodeSnapshot(); sErr == nil {
				s.archive.SaveKeyframeAsync(tlID, s.engine.State.Clock.Tick, finalSeq, snap)
				s.lastKeyframeTick = s.engine.State.Clock.Tick
			}
		}
	}
	s.headSeq = finalSeq
	notif := &wire.RPCNotification{
		JSONRPC: "2.0",
		Method:  "sim.tick_delta",
		Params:  delta,
	}
	return delta, nil, notif
}

func (s *Server) handleSimStepUntilBoundaryLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		MaxTicks int64 `json:"max_ticks"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	if req.MaxTicks <= 0 {
		req.MaxTicks = 24
	}
	if req.MaxTicks > MaxStepBoundaryTicksRPC {
		req.MaxTicks = MaxStepBoundaryTicksRPC
	}
	tlID := s.activeTimelineID
	fromSeq := s.headSeq
	adv, err := s.engine.StepUntilBoundary(req.MaxTicks)
	if err != nil {
		return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
	}
	var autoEnvs []kernel.CommandEnvelope
	if adv.TicksExecuted > 0 && s.prefs.AutoInvestMode != "" && s.prefs.AutoInvestMode != "off" {
		autoEnvs = s.engine.RunMonthlyAutoInvestEnvelopes(s.prefs.Lang, sim.AutoInvestConfig{
			Mode:          s.prefs.AutoInvestMode,
			Basis:         s.prefs.AutoInvestBasis,
			Pct:           s.prefs.AutoInvestPct,
			ReserveMonths: s.prefs.AutoInvestReserveMonths,
		})
	}
	lang := s.prefs.Lang
	nextSeq := s.headSeq
	finalSeq := s.headSeq
	if adv.TicksExecuted > 0 {
		nextSeq = s.headSeq + 1
		finalSeq = nextSeq + uint64(len(autoEnvs))
	}
	hud := s.engine.QueryHUD(lang, tlID)
	chronTexts := make([]wire.LocalizedText, 0, len(adv.NewChronicle))
	for _, c := range adv.NewChronicle {
		chronTexts = append(chronTexts, wire.LocalizedText{
			Key:  c.Text.Key,
			Text: s.engine.RenderTextRef(lang, c.Text),
		})
	}
	cashLocal := s.engine.WireMoney(hud.CashLocal, hud.CashCurrency)
	pausedReason := formatBoundaryPausedReason(lang, adv.PausedReason, adv.TicksExecuted)
	delta := wire.TickDeltaDTO{
		WireVersion:         wire.WireVersion,
		TimelineID:          tlID,
		ActiveActorID:       wire.NewEntityIDStr(s.engine.State.ActiveActorID),
		FromSeq:             fromSeq,
		ToSeq:               finalSeq,
		Tick:                s.engine.State.Clock.Tick,
		Date:                s.engine.State.Clock.FormatLang(s.engine.State.Clock.Tick, lang),
		TicksExecuted:       adv.TicksExecuted,
		PausedByInterrupt:   adv.PausedByInterrupt,
		PausedByMilestone:   adv.PausedByMilestone,
		PausedReason:        pausedReason,
		PendingInterrupts:   len(s.engine.State.PendingInterrupts),
		OpportunitiesCount:  len(s.engine.State.Opportunities),
		NewChronicle:        chronTexts,
		NewChronicleEntries: s.engine.WireChronicleEntries(lang, adv.NewChronicle),
		NetWorthUSD:         s.engine.WireMoney(hud.NetWorthUSD, s.engine.State.ReserveCurrency()),
		CashLocal:           &cashLocal,
		AgeYears:            hud.AgeYears,
		Alive:               hud.Alive,
		Health:              hud.Health,
		Stress:              hud.Stress,
	}
	if intrs := s.engine.WireInterrupts(lang); len(intrs) > 0 {
		head := intrs[0]
		delta.HeadInterrupt = &head
	}
	if s.archive != nil && adv.TicksExecuted > 0 {
		deltaRaw, _ := json.Marshal(delta)
		advPayload, _ := json.Marshal(map[string]any{"ticks": adv.TicksExecuted})
		cmds := make([]kernel.CommandEnvelope, 0, 1+len(autoEnvs))
		cmds = append(cmds, kernel.CommandEnvelope{
			TimelineID: tlID,
			SeqNo:      nextSeq,
			Tick:       s.engine.State.Clock.Tick,
			Type:       "advance",
			Payload:    advPayload,
		})
		for i, ae := range autoEnvs {
			ae.TimelineID = tlID
			ae.SeqNo = nextSeq + 1 + uint64(i)
			ae.Tick = s.engine.State.Clock.Tick
			cmds = append(cmds, ae)
		}
		batch := sim.TurnBatch{
			HeadTick:     s.engine.State.Clock.Tick,
			HeadSeq:      finalSeq,
			HeadChronSeq: s.engine.State.ChronSeqCounter,
			Commands:     cmds,
			CommandMeta:  map[uint64]sim.CommandLogMeta{nextSeq: {ResultJSON: deltaRaw}},
			NewChronicle: adv.NewChronicle,
			Telemetry:    s.engine.CollectMonthlyTelemetry(),
		}
		if pErr := s.archive.RecordTurn(ctx, tlID, batch); pErr != nil {
			if rbErr := s.loadTimelineLocked(ctx, tlID); rbErr != nil {
				return nil, s.rpcError(wire.CodePersistenceFailed, fmt.Errorf("%w (rollback reload failed: %w)", pErr, rbErr)), nil
			}
			return nil, s.rpcError(wire.CodePersistenceFailed, pErr), nil
		}
		if s.engine.State.MaxChronicle == 0 {
			s.engine.PruneArchivedPersonalChronicle(200)
		}
		if s.engine.State.Clock.Tick-s.lastKeyframeTick >= keyframeIntervalTicks {
			if snap, sErr := s.engine.EncodeSnapshot(); sErr == nil {
				s.archive.SaveKeyframeAsync(tlID, s.engine.State.Clock.Tick, finalSeq, snap)
				s.lastKeyframeTick = s.engine.State.Clock.Tick
			}
		}
	}
	if adv.TicksExecuted > 0 {
		s.headSeq = finalSeq
	}
	notif := &wire.RPCNotification{
		JSONRPC: "2.0",
		Method:  "sim.tick_delta",
		Params:  delta,
	}
	return delta, nil, notif
}

func formatBoundaryPausedReason(lang, raw string, ticksExecuted int64) string {
	ru := strings.EqualFold(strings.TrimSpace(lang), "ru")
	if strings.HasPrefix(raw, "milestone_age_") {
		ageStr := strings.TrimPrefix(raw, "milestone_age_")
		if ru {
			return fmt.Sprintf("Веха: исполнилось %s лет", ageStr)
		}
		return fmt.Sprintf("Milestone: turned age %s", ageStr)
	}
	switch raw {
	case "vital_guardrail":
		if ru {
			return "Критическое состояние здоровья или стресса"
		}
		return "Critical health or stress alert"
	case "death":
		if ru {
			return "Конец главы жизни"
		}
		return "End of life chapter"
	case "cap_reached":
		if ru {
			return fmt.Sprintf("За следующие %d мес. важных событий не произошло", ticksExecuted)
		}
		return fmt.Sprintf("No major events over the next %d months", ticksExecuted)
	case "interrupt":
		if ru {
			return "Требуется решение"
		}
		return "Decision required"
	default:
		return raw
	}
}

func (s *Server) handleSimResyncLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	lang := s.langFromParamsLocked(params)
	timelines := s.listTimelinesWireLocked(ctx)
	vis := s.queryUIVisibilityLocked(ctx)
	wb := s.engine.WireWorkstationBundleWithOptions(lang, s.activeTimelineID, timelines, sim.WorkstationBundleOptions{
		IncludeCountries: true,
		MarketsLimit:     60,
		ContentFilter:    s.prefs.ContentFilter,
		SeenPanels:       vis.SeenPanels,
	})
	return wire.ResyncBundleDTO{
		WireVersion: wire.WireVersion,
		TimelineID:  s.activeTimelineID,
		HeadSeq:     s.headSeq,
		HeadTick:    s.engine.State.Clock.Tick,
		Date:        s.engine.State.Clock.FormatLang(s.engine.State.Clock.Tick, lang),
		PackSimHash: s.engine.Bundle.SimPackHash(),
		LocaleHash:  s.engine.Bundle.LocaleHash(),
		Workstation: &wb,
	}, nil, nil
}

func (s *Server) handleQueryChronicleLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		Lang             string `json:"lang"`
		BeforeSeq        uint64 `json:"before_seq"`
		Limit            int    `json:"limit"`
		ActorOnly        bool   `json:"actor_only"`
		Scope            string `json:"scope"`
		IncludeWorldNews bool   `json:"include_world_news"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	if req.Limit <= 0 {
		req.Limit = 50
	}
	if req.Limit > MaxQueryLimitRPC {
		req.Limit = MaxQueryLimitRPC
	}
	scope := "personal_feed"
	switch strings.ToLower(strings.TrimSpace(req.Scope)) {
	case "world":
		scope = "world"
	case "all", "everything":
		scope = "all"
	default:
		if req.IncludeWorldNews {
			scope = "all"
		}
	}
	lang := s.effectiveLangLocked(req.Lang)
	if s.archive != nil {
		var actorPtr *kernel.EntityID
		if req.ActorOnly {
			aid := s.engine.State.ActiveActorID
			actorPtr = &aid
		}
		entries, hasMore, err := s.archive.QueryChroniclePageScoped(ctx, s.activeTimelineID, actorPtr, req.BeforeSeq, req.Limit, scope)
		if err == nil && (len(entries) > 0 || req.BeforeSeq > 0) {
			if scope == "personal_feed" {
				cleaned := make([]kernel.ChronicleEntry, 0, len(entries))
				for _, c := range entries {
					if !kernel.IsWorldNewsEntry(c) {
						cleaned = append(cleaned, c)
					}
				}
				entries = cleaned
			}
			dtoEntries := s.engine.WireChronicleEntries(lang, entries)
			var nextBefore uint64
			if hasMore && len(entries) > 0 {
				nextBefore = entries[0].Seq
			}
			return wire.ChroniclePageDTO{
				Entries:    dtoEntries,
				HasMore:    hasMore,
				NextBefore: nextBefore,
			}, nil, nil
		}
	}
	all := s.engine.State.Chronicle
	filtered := make([]kernel.ChronicleEntry, 0, len(all))
	for _, c := range all {
		if req.BeforeSeq > 0 && c.Seq >= req.BeforeSeq {
			continue
		}
		if scope == "personal_feed" && kernel.IsWorldNewsEntry(c) {
			continue
		}
		if scope == "world" && !kernel.IsWorldNewsEntry(c) {
			continue
		}
		if req.ActorOnly && c.ActorID != 0 && c.ActorID != s.engine.State.ActiveActorID {
			continue
		}
		filtered = append(filtered, c)
	}
	hasMore := false
	if len(filtered) > req.Limit {
		hasMore = true
		filtered = filtered[len(filtered)-req.Limit:]
	}
	var nextBefore uint64
	if hasMore && len(filtered) > 0 {
		nextBefore = filtered[0].Seq
	}
	return wire.ChroniclePageDTO{
		Entries:     s.engine.WireChronicleEntries(lang, filtered),
		HasMore:     hasMore,
		NextBefore:  nextBefore,
		TotalStored: len(all),
	}, nil, nil
}

func (s *Server) handleQueryTelemetryLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		TimelineID string           `json:"timeline_id"`
		EntityID   wire.EntityIDStr `json:"entity_id"`
		Metrics    []string         `json:"metrics"`
		FromTick   kernel.Tick      `json:"from_tick"`
		ToTick     kernel.Tick      `json:"to_tick"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	tlID := strings.TrimSpace(req.TimelineID)
	if tlID == "" {
		tlID = s.activeTimelineID
	}
	entityID := s.engine.State.ActiveActorID
	if strings.TrimSpace(string(req.EntityID)) != "" {
		if parsed, err := req.EntityID.ParseEntityID(); err == nil && parsed != 0 {
			entityID = parsed
		}
	}
	metrics := req.Metrics
	if len(metrics) == 0 {
		metrics = []string{
			"net_worth_usd", "cash_usd", "debt_usd",
			"income_usd", "expenses_usd", "passive_income_usd",
			"health", "stress", "education", "reputation",
			"social_capital", "bandwidth_used",
		}
	}
	out := wire.TelemetrySeriesDTO{
		TimelineID: tlID,
		EntityID:   wire.NewEntityIDStr(entityID),
		Series:     make(map[string][]wire.TelemetryPointDTO, len(metrics)),
	}
	if s.archive != nil {
		raw, err := s.archive.QueryTelemetryBatch(ctx, tlID, entityID, metrics)
		if err == nil {
			for m, pts := range raw {
				dtoPts := make([]wire.TelemetryPointDTO, 0, len(pts))
				for _, pt := range pts {
					if req.FromTick > 0 && pt.Tick < req.FromTick {
						continue
					}
					if req.ToTick > 0 && pt.Tick > req.ToTick {
						continue
					}
					dtoPts = append(dtoPts, wire.TelemetryPointDTO{Tick: pt.Tick, Value: pt.Value})
				}
				out.Series[m] = dtoPts
			}
			return out, nil, nil
		}
	}
	// Fallback when no SQLite archive is attached: return live telemetry point at current tick.
	live := s.engine.CollectMonthlyTelemetry()
	want := make(map[string]bool, len(metrics))
	for _, m := range metrics {
		want[m] = true
	}
	for _, pt := range live {
		if want[pt.Metric] {
			out.Series[pt.Metric] = append(out.Series[pt.Metric], wire.TelemetryPointDTO{
				Tick:  pt.Tick,
				Value: pt.Value,
			})
		}
	}
	return out, nil, nil
}

func (s *Server) handleQueryHallOfFameLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		Lang       string `json:"lang"`
		FilterMode string `json:"filter_mode"`
		SortBy     string `json:"sort_by"`
		Limit      int    `json:"limit"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	if s.archive == nil {
		return []wire.HallOfFameRowDTO{}, nil, nil
	}
	if req.Limit > MaxQueryLimitRPC {
		req.Limit = MaxQueryLimitRPC
	}
	recs, err := s.archive.QueryHallOfFame(ctx, sim.HallOfFameFilter{
		FilterMode: req.FilterMode,
		SortBy:     req.SortBy,
		Limit:      req.Limit,
	})
	if err != nil {
		return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
	}
	lang := s.effectiveLangLocked(req.Lang)
	resCcy := s.engine.State.ReserveCurrency()
	out := make([]wire.HallOfFameRowDTO, 0, len(recs))
	for _, r := range recs {
		var hl []string
		if strings.TrimSpace(r.ChronicleHighlightsJSON) != "" {
			_ = json.Unmarshal([]byte(r.ChronicleHighlightsJSON), &hl)
		}
		name := r.FullNameEN
		if lang == "ru" && strings.TrimSpace(r.FullNameRU) != "" {
			name = r.FullNameRU
		}
		out = append(out, wire.HallOfFameRowDTO{
			ID:                r.ID,
			TimelineID:        r.TimelineID,
			FullName:          name,
			BirthCountryISO3:  r.BirthCountryISO3,
			FinalCountryISO3:  r.FinalCountryISO3,
			BirthYear:         r.BirthYear,
			EndYear:           r.EndYear,
			AgeYears:          r.AgeYears,
			Outcome:           r.Outcome,
			ScenarioID:        r.ScenarioID,
			ScenarioMedal:     r.ScenarioMedal,
			IsIronman:         r.IsIronman,
			VerifiedIronman:   r.VerifiedIronman,
			DynastyGeneration: r.DynastyGeneration,
			FinalNetWorth:     s.engine.WireMoney(r.FinalNetWorthUSD, resCcy),
			PeakNetWorth:      s.engine.WireMoney(r.PeakNetWorthUSD, resCcy),
			ChildrenCount:     r.ChildrenCount,
			CountriesLived:    r.CountriesLived,
			BusinessesFounded: r.BusinessesFounded,
			PeakEducation:     r.PeakEducation,
			PeakReputation:    r.PeakReputation,
			TotalWorkMonths:   r.TotalWorkMonths,
			AxisHorizon:       r.AxisHorizon,
			AxisVenture:       r.AxisVenture,
			AxisDevotion:      r.AxisDevotion,
			AxisPurpose:       r.AxisPurpose,
			ArchetypeID:       r.ArchetypeID,
			Highlights:        hl,
		})
	}
	return out, nil, nil
}

func rpcErrResp(id json.RawMessage, code int, msg string) wire.RPCResponse {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	return wire.RPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &wire.RPCError{Code: code, Message: msg},
	}
}
