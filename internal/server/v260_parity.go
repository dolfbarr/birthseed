package server

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func (s *Server) handleLaunchCatalogLocked(params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		Lang  string `json:"lang"`
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, &wire.RPCError{Code: wire.CodeInvalidParams, Message: err.Error()}, nil
		}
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
			return nil, &wire.RPCError{Code: wire.CodeInvalidParams, Message: err.Error()}, nil
		}
	}
	dirs := s.cfg.PackConfig.PackDirs
	if len(req.Dirs) > 0 {
		dirs = req.Dirs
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
			return nil, &wire.RPCError{Code: wire.CodeInvalidParams, Message: err.Error()}, nil
		}
	}
	cfg := s.cfg.PackConfig
	if req.PackDirs != nil {
		cfg.PackDirs = req.PackDirs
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
			return nil, &wire.RPCError{Code: wire.CodeInvalidParams, Message: err.Error()}, nil
		}
	}
	nextCfg := s.cfg.PackConfig
	if req.PackDirs != nil {
		nextCfg.PackDirs = slices.Clone(req.PackDirs)
	}
	if req.PackIDs != nil {
		nextCfg.PackIDs = slices.Clone(req.PackIDs)
	}
	if _, err := sim.LoadBundleFromPackConfig(nextCfg); err != nil {
		return nil, &wire.RPCError{Code: wire.CodeInvalidInput, Message: err.Error()}, nil
	}
	launchOpts := sim.DefaultLaunchOptions()
	eng, err := sim.NewPlayableEngineFromPackConfig(nextCfg, s.cfg.Seed, s.cfg.Cadence, launchOpts)
	if err != nil {
		return nil, &wire.RPCError{Code: wire.CodeInternalError, Message: err.Error()}, nil
	}
	eng.SetDisplayCurrency(s.prefs.DisplayCurrency)
	eng.SetMeasurementUnits(s.prefs.Units)
	eng.SetContentFilter(s.prefs.ContentFilter)

	s.cfg.PackConfig = nextCfg
	s.engine = eng
	s.headSeq = 0
	s.activeLaunchOpts = launchOpts
	s.activeTimelineID = fmt.Sprintf("pack-%d", time.Now().UTC().UnixNano())
	if err := s.persistInitialTimelineLocked(ctx, s.activeTimelineID, "Pack Reload", launchOpts); err != nil {
		return nil, &wire.RPCError{Code: wire.CodePersistenceFailed, Message: err.Error()}, nil
	}
	return s.handleSimResyncLocked(ctx, nil)
}

func (s *Server) handleReplayExportLocked(ctx context.Context, params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		TimelineID string `json:"timeline_id"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, &wire.RPCError{Code: wire.CodeInvalidParams, Message: err.Error()}, nil
		}
	}
	tlID := strings.TrimSpace(req.TimelineID)
	if tlID == "" {
		tlID = s.activeTimelineID
	}
	if s.archive != nil {
		bundle, err := sim.ExportReplayFromTimeline(ctx, s.archive, tlID, s.cfg.PackConfig)
		if err != nil {
			return nil, &wire.RPCError{Code: sim.MapErrorToWireCode(err), Message: err.Error()}, nil
		}
		if tlID == s.activeTimelineID {
			bundle.Launch = s.activeLaunchOpts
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
		return nil, &wire.RPCError{Code: wire.CodeInternalError, Message: err.Error()}, nil
	}
	return map[string]any{
		"timeline_id": tlID,
		"stateless":   true,
		"bundle":      bundle,
	}, nil, nil
}

func (s *Server) handleReplayVerifyLocked(params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		Bundle sim.ReplayBundle `json:"bundle"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, &wire.RPCError{Code: wire.CodeInvalidParams, Message: "invalid replay bundle JSON: " + err.Error()}, nil
	}
	if req.Bundle.FormatVersion == 0 {
		// Support passing raw ReplayBundle directly without outer {"bundle": ...} wrapper.
		var rawBundle sim.ReplayBundle
		if err := json.Unmarshal(params, &rawBundle); err == nil && rawBundle.FormatVersion != 0 {
			req.Bundle = rawBundle
		}
	}
	rep, _ := sim.VerifyReplay(req.Bundle, s.cfg.PackConfig)
	return rep, nil, nil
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
