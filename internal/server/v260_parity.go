package server

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func validateRequestedPackDirs(configured, requested []string) ([]string, error) {
	if len(requested) == 0 {
		return []string{}, nil
	}
	if len(configured) == 0 {
		return nil, fmt.Errorf("custom pack directories are not allowed by server configuration")
	}
	allowedRoots := make([]string, 0, len(configured))
	for _, root := range configured {
		root = strings.TrimSpace(root)
		if root == "" {
			continue
		}
		absRoot, err := filepath.Abs(root)
		if err != nil {
			continue
		}
		if evalRoot, err := filepath.EvalSymlinks(absRoot); err == nil {
			absRoot = evalRoot
		}
		allowedRoots = append(allowedRoots, filepath.Clean(absRoot))
	}
	if len(allowedRoots) == 0 {
		return nil, fmt.Errorf("no valid configured pack roots available")
	}
	out := make([]string, 0, len(requested))
	for _, rawDir := range requested {
		dir := strings.TrimSpace(rawDir)
		if dir == "" {
			continue
		}
		absDir, err := filepath.Abs(dir)
		if err != nil {
			return nil, fmt.Errorf("invalid pack directory %q", rawDir)
		}
		if evalDir, err := filepath.EvalSymlinks(absDir); err == nil {
			absDir = evalDir
		}
		absDir = filepath.Clean(absDir)
		permitted := false
		for _, root := range allowedRoots {
			rel, rErr := filepath.Rel(root, absDir)
			if rErr == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel) {
				permitted = true
				break
			}
		}
		if !permitted {
			return nil, fmt.Errorf("pack directory %q is outside configured pack roots", rawDir)
		}
		out = append(out, absDir)
	}
	return out, nil
}

func (s *Server) handleLaunchCatalogLocked(params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		Lang  string `json:"lang"`
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	if req.Limit > MaxQueryLimitRPC {
		req.Limit = MaxQueryLimitRPC
	}
	lang := s.effectiveLangLocked(req.Lang)
	return s.engine.WireLaunchCatalog(lang, req.Query, req.Limit), nil, nil
}

func (s *Server) handlePacksListLocked(params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		Dirs []string `json:"dirs"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	dirs := s.cfg.PackConfig.PackDirs
	if len(req.Dirs) > 0 {
		validated, err := validateRequestedPackDirs(s.cfg.PackConfig.PackDirs, req.Dirs)
		if err != nil {
			return nil, s.rpcError(wire.CodeInvalidInput, err), nil
		}
		dirs = validated
	}
	discovered := sim.DiscoverPacks(dirs)
	return map[string]any{
		"active_order":  slices.Clone(s.engine.Bundle.Order),
		"pack_dirs":     slices.Clone(s.cfg.PackConfig.PackDirs),
		"enabled_ids":   slices.Clone(s.cfg.PackConfig.PackIDs),
		"sim_pack_hash": s.engine.Bundle.SimPackHash(),
		"locale_hash":   s.engine.Bundle.LocaleHash(),
		"stateless":     s.archive == nil,
		"packs":         discovered,
	}, nil, nil
}

func (s *Server) handlePacksValidateLocked(params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		PackDirs   []string `json:"pack_dirs"`
		PackIDs    []string `json:"pack_ids"`
		StrictSync bool     `json:"strict_sync"`
		StrictI18n bool     `json:"strict_i18n"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	cfg := s.cfg.PackConfig
	if req.PackDirs != nil {
		validated, err := validateRequestedPackDirs(s.cfg.PackConfig.PackDirs, req.PackDirs)
		if err != nil {
			return nil, s.rpcError(wire.CodeInvalidInput, err), nil
		}
		cfg.PackDirs = validated
	}
	if req.PackIDs != nil {
		cfg.PackIDs = req.PackIDs
	}
	rep, _ := sim.RunPackCheck(cfg, sim.PackCheckOptions{
		StrictSync: req.StrictSync,
		StrictI18n: req.StrictI18n,
	})
	return rep, nil, nil
}

func (s *Server) handlePacksApplyLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		PackDirs []string `json:"pack_dirs"`
		PackIDs  []string `json:"pack_ids"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	nextCfg := s.cfg.PackConfig
	if req.PackDirs != nil {
		validated, err := validateRequestedPackDirs(s.cfg.PackConfig.PackDirs, req.PackDirs)
		if err != nil {
			return nil, s.rpcError(wire.CodeInvalidInput, err), nil
		}
		nextCfg.PackDirs = validated
	}
	if req.PackIDs != nil {
		nextCfg.PackIDs = slices.Clone(req.PackIDs)
	}
	if _, err := sim.LoadBundleFromPackConfig(nextCfg); err != nil {
		return nil, s.rpcError(wire.CodeInvalidInput, err), nil
	}
	launchOpts := sim.DefaultLaunchOptions()
	eng, err := sim.NewPlayableEngineFromPackConfig(nextCfg, s.cfg.Seed, s.cfg.Cadence, launchOpts)
	if err != nil {
		return nil, s.rpcError(wire.CodeInternalError, err), nil
	}
	s.applyPrefsToEngineLocked(eng)

	s.cfg.PackConfig = nextCfg
	s.engine = eng
	s.headSeq = 0
	s.lastKeyframeTick = eng.State.Clock.Tick
	s.activeLaunchOpts = launchOpts
	s.activeTimelineID = fmt.Sprintf("pack-%d", time.Now().UTC().UnixNano())
	if err := s.persistInitialTimelineLocked(ctx, s.activeTimelineID, "Pack Reload", launchOpts); err != nil {
		return nil, s.rpcError(wire.CodePersistenceFailed, err), nil
	}
	return s.handleSimResyncLocked(ctx, nil)
}

func (s *Server) handleReplayExportLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		TimelineID string `json:"timeline_id"`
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
	if s.archive != nil {
		bundle, err := sim.ExportReplayFromTimeline(ctx, s.archive, tlID, s.cfg.PackConfig)
		if err != nil {
			return nil, s.rpcError(sim.MapErrorToWireCode(err), err), nil
		}
		if tlID == s.activeTimelineID {
			if meta, mErr := s.archive.GetTimeline(ctx, tlID); mErr == nil && strings.TrimSpace(meta.LaunchOptionsJSON) == "" {
				bundle.Launch = s.activeLaunchOpts
			}
		}
		return map[string]any{
			"timeline_id": tlID,
			"bundle":      bundle,
		}, nil, nil
	}
	// Stateless mode (e.g. js/wasm demo or --data-dir=off): export deterministic digest snapshot of current engine.
	launch := s.activeLaunchOpts
	if s.engine.IsIronman() {
		launch.Ironman = true
	}
	bundle, err := sim.BuildReplayBundle(s.engine, s.engine.State.Seed, s.engine.State.Clock.Cadence, launch, "", nil)
	if err != nil {
		return nil, s.rpcError(wire.CodeInternalError, err), nil
	}
	return map[string]any{
		"timeline_id": tlID,
		"stateless":   true,
		"bundle":      bundle,
	}, nil, nil
}

func (s *Server) handleReplayVerify(params json.RawMessage) (any, *wire.RPCError) {
	var req struct {
		Bundle sim.ReplayBundle `json:"bundle"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		s.mu.Lock()
		rpcErr := s.rpcError(wire.CodeInvalidParams, err)
		s.mu.Unlock()
		return nil, rpcErr
	}
	if req.Bundle.FormatVersion == 0 {
		// Support passing raw ReplayBundle directly without outer {"bundle": ...} wrapper.
		var rawBundle sim.ReplayBundle
		if err := json.Unmarshal(params, &rawBundle); err == nil && rawBundle.FormatVersion != 0 {
			req.Bundle = rawBundle
		}
	}
	if len(req.Bundle.Commands) > MaxReplayVerifyCommands {
		s.mu.Lock()
		rpcErr := s.rpcErrorKey(wire.CodeInvalidInput, "modern.err.server.replay_command_cap", nil)
		s.mu.Unlock()
		return nil, rpcErr
	}
	if req.Bundle.TargetTick < 0 || int64(req.Bundle.TargetTick) > MaxReplayVerifyTicks {
		s.mu.Lock()
		rpcErr := s.rpcErrorKey(wire.CodeInvalidInput, "modern.err.server.replay_tick_cap", nil)
		s.mu.Unlock()
		return nil, rpcErr
	}
	var (
		totalTicks int64
		prevTick   int64
	)
	for _, cmd := range req.Bundle.Commands {
		cmdTick := int64(cmd.Tick)
		if cmdTick < 0 || cmdTick > MaxReplayVerifyTicks || cmd.TicksAdvance > MaxReplayVerifyTicks {
			s.mu.Lock()
			rpcErr := s.rpcErrorKey(wire.CodeInvalidInput, "modern.err.server.replay_tick_cap", nil)
			s.mu.Unlock()
			return nil, rpcErr
		}
		if cmdTick > prevTick {
			totalTicks += cmdTick - prevTick
			prevTick = cmdTick
		}
		if cmd.TicksAdvance > 0 {
			totalTicks += cmd.TicksAdvance
			prevTick += cmd.TicksAdvance
		} else if cmd.Envelope.Type == "advance" && len(cmd.Envelope.Payload) > 0 {
			var ap struct {
				Ticks int64 `json:"ticks"`
			}
			if json.Unmarshal(cmd.Envelope.Payload, &ap) == nil && ap.Ticks > 0 {
				totalTicks += ap.Ticks
				prevTick += ap.Ticks
			}
		}
		if totalTicks > MaxReplayVerifyTicks || prevTick > MaxReplayVerifyTicks {
			s.mu.Lock()
			rpcErr := s.rpcErrorKey(wire.CodeInvalidInput, "modern.err.server.replay_tick_cap", nil)
			s.mu.Unlock()
			return nil, rpcErr
		}
	}
	if int64(req.Bundle.TargetTick) > prevTick {
		totalTicks += int64(req.Bundle.TargetTick) - prevTick
		if totalTicks > MaxReplayVerifyTicks {
			s.mu.Lock()
			rpcErr := s.rpcErrorKey(wire.CodeInvalidInput, "modern.err.server.replay_tick_cap", nil)
			s.mu.Unlock()
			return nil, rpcErr
		}
	}

	// Snapshot immutable pack config under lock, then execute CPU-heavy replay verification unlocked (QA-32).
	s.mu.Lock()
	packCfg := s.cfg.PackConfig
	packCfg.PackDirs = slices.Clone(packCfg.PackDirs)
	packCfg.PackIDs = slices.Clone(packCfg.PackIDs)
	s.mu.Unlock()

	rep, _ := sim.VerifyReplay(req.Bundle, packCfg)
	return rep, nil
}

func (s *Server) handleMetaLicensesLocked() (any, *wire.RPCError, *wire.RPCNotification) {
	txt := strings.TrimSpace(s.cfg.LicensesText)
	if txt == "" {
		txt = "Birthseed " + sim.SimVersion + " — Source-Available License (LICENSE / EULA.txt) & Clean-Room Open-Data Attributions (THIRD_PARTY_NOTICES.md). Run `birthseed --licenses` for the complete manifest."
	}
	return map[string]any{
		"sim_version": sim.SimVersion,
		"text":        txt,
	}, nil, nil
}
