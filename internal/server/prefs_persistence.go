package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

const maxPrefsFileBytes = 256 << 10

// CurrentPrefs returns a copy of the server's active persisted session preferences.
func (s *Server) CurrentPrefs() wire.SessionPrefsDTO {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneSessionPrefs(s.prefs)
}

func cloneSessionPrefs(p wire.SessionPrefsDTO) wire.SessionPrefsDTO {
	out := p
	if p.LeaveOutFrighteningScenes != nil {
		v := *p.LeaveOutFrighteningScenes
		out.LeaveOutFrighteningScenes = &v
	}
	if p.PauseAndReflect != nil {
		v := *p.PauseAndReflect
		out.PauseAndReflect = &v
	}
	if p.HideDecisionCardsAuto != nil {
		v := *p.HideDecisionCardsAuto
		out.HideDecisionCardsAuto = &v
	}
	if p.TutorialCompleted != nil {
		v := *p.TutorialCompleted
		out.TutorialCompleted = &v
	}
	if p.TutorialHintsEnabled != nil {
		v := *p.TutorialHintsEnabled
		out.TutorialHintsEnabled = &v
	}
	if p.AudioEnabled != nil {
		v := *p.AudioEnabled
		out.AudioEnabled = &v
	}
	if p.MasterVolume != nil {
		v := *p.MasterVolume
		out.MasterVolume = &v
	}
	if p.MusicVolume != nil {
		v := *p.MusicVolume
		out.MusicVolume = &v
	}
	if p.SFXVolume != nil {
		v := *p.SFXVolume
		out.SFXVolume = &v
	}
	if p.ProMarketsMode != nil {
		v := *p.ProMarketsMode
		out.ProMarketsMode = &v
	}
	if p.AutopilotDefault != nil {
		v := *p.AutopilotDefault
		out.AutopilotDefault = &v
	}
	if p.AutopilotMilestones != nil {
		v := *p.AutopilotMilestones
		out.AutopilotMilestones = &v
	}
	return out
}

func (s *Server) loadPersistedPrefsLocked() {
	var (
		loaded wire.SessionPrefsDTO
		ok     bool
		err    error
	)
	if s.cfg.LoadPrefs != nil {
		loaded, ok, err = s.cfg.LoadPrefs()
	} else if strings.TrimSpace(s.cfg.DataDir) != "" {
		loaded, ok, err = loadPrefsJSON(s.cfg.DataDir)
	}
	if err != nil || !ok {
		return
	}
	s.mergeLoadedPrefsLocked(loaded)
	if s.cfg.ExplicitLang && strings.TrimSpace(s.cfg.DefaultLang) != "" {
		if lang := strings.ToLower(strings.TrimSpace(s.cfg.DefaultLang)); slices.Contains(s.engine.AvailableLanguages(), lang) {
			s.prefs.Lang = lang
		}
	}
}

func (s *Server) mergeLoadedPrefsLocked(loaded wire.SessionPrefsDTO) {
	if lang := strings.ToLower(strings.TrimSpace(loaded.Lang)); lang != "" && slices.Contains(s.engine.AvailableLanguages(), lang) {
		s.prefs.Lang = lang
	}
	if strings.TrimSpace(loaded.DisplayCurrency) != "" {
		s.prefs.DisplayCurrency = strings.ToLower(strings.TrimSpace(loaded.DisplayCurrency))
	}
	if strings.TrimSpace(loaded.DisplayPriceBasis) != "" {
		s.prefs.DisplayPriceBasis = strings.ToLower(strings.TrimSpace(loaded.DisplayPriceBasis))
	}
	if strings.TrimSpace(loaded.Units) != "" {
		s.prefs.Units = strings.ToLower(strings.TrimSpace(loaded.Units))
	}
	if strings.TrimSpace(loaded.Theme) != "" {
		s.prefs.Theme = strings.TrimSpace(loaded.Theme)
	}
	if strings.TrimSpace(loaded.ContentFilter) != "" {
		s.prefs.ContentFilter = strings.ToLower(strings.TrimSpace(loaded.ContentFilter))
	}
	if loaded.LeaveOutFrighteningScenes != nil {
		v := *loaded.LeaveOutFrighteningScenes
		s.prefs.LeaveOutFrighteningScenes = &v
	}
	if loaded.PauseAndReflect != nil {
		v := *loaded.PauseAndReflect
		s.prefs.PauseAndReflect = &v
	}
	if loaded.HideDecisionCardsAuto != nil {
		v := *loaded.HideDecisionCardsAuto
		s.prefs.HideDecisionCardsAuto = &v
	}
	if loaded.DefaultPlaySpeed > 0 {
		s.prefs.DefaultPlaySpeed = loaded.DefaultPlaySpeed
	}
	if loaded.BreakReminderMinutes >= 0 && (loaded.BreakReminderMinutes == 0 || loaded.BreakReminderMinutes >= 15) {
		s.prefs.BreakReminderMinutes = loaded.BreakReminderMinutes
	}
	if loaded.FontScale >= 90 && loaded.FontScale <= 130 {
		s.prefs.FontScale = loaded.FontScale
	}
	if loaded.TutorialCompleted != nil {
		v := *loaded.TutorialCompleted
		s.prefs.TutorialCompleted = &v
	}
	if loaded.TutorialHintsEnabled != nil {
		v := *loaded.TutorialHintsEnabled
		s.prefs.TutorialHintsEnabled = &v
	}
	if loaded.AudioEnabled != nil {
		v := *loaded.AudioEnabled
		s.prefs.AudioEnabled = &v
	}
	if loaded.MasterVolume != nil {
		v := *loaded.MasterVolume
		s.prefs.MasterVolume = &v
	}
	if loaded.MusicVolume != nil {
		v := *loaded.MusicVolume
		s.prefs.MusicVolume = &v
	}
	if loaded.SFXVolume != nil {
		v := *loaded.SFXVolume
		s.prefs.SFXVolume = &v
	}
	if mode := strings.ToLower(strings.TrimSpace(loaded.AutoInvestMode)); mode != "" {
		switch mode {
		case "off", "bonds", "index", "tech", "balanced_50_50":
			s.prefs.AutoInvestMode = mode
		}
	}
	if basis := strings.ToLower(strings.TrimSpace(loaded.AutoInvestBasis)); basis == "net_income" || basis == "cash_surplus" {
		s.prefs.AutoInvestBasis = basis
	}
	if loaded.AutoInvestPct >= 5 && loaded.AutoInvestPct <= 75 {
		s.prefs.AutoInvestPct = loaded.AutoInvestPct
	}
	if loaded.AutoInvestReserveMonths >= 3 && loaded.AutoInvestReserveMonths <= 24 {
		s.prefs.AutoInvestReserveMonths = loaded.AutoInvestReserveMonths
	}
	if cad := strings.ToLower(strings.TrimSpace(loaded.DefaultCadence)); cad != "" {
		if parsed, err := kernel.ParseCadenceForCalendar(cad, s.engine.Bundle.Calendar); err == nil {
			s.prefs.DefaultCadence = parsed.String()
		}
	}
	if st := strings.ToLower(strings.TrimSpace(loaded.StorytellerPreset)); st == "calm" || st == "balanced" || st == "intense" {
		s.prefs.StorytellerPreset = st
	}
	if region := strings.ToLower(strings.TrimSpace(loaded.DefaultBirthRegion)); region != "" {
		switch region {
		case "whole_world", "europe", "asia", "africa", "americas", "mena", "core_6":
			s.prefs.DefaultBirthRegion = region
		}
	}
	if loaded.ProMarketsMode != nil {
		v := *loaded.ProMarketsMode
		s.prefs.ProMarketsMode = &v
	}
	if loaded.AutopilotDefault != nil {
		v := *loaded.AutopilotDefault
		s.prefs.AutopilotDefault = &v
	}
	if preset := normalizeServerAutopilotPreset(loaded.AutopilotPreset); preset != "" {
		s.prefs.AutopilotPreset = preset
	}
	if mm := strings.ToLower(strings.TrimSpace(loaded.AutopilotMilestoneMode)); mm != "" {
		switch mm {
		case "all", "standard", "minimal", "off", "custom":
			s.prefs.AutopilotMilestoneMode = mm
		}
	}
	if loaded.AutopilotMilestones != nil {
		v := *loaded.AutopilotMilestones
		s.prefs.AutopilotMilestones = &v
	}
	if pp := strings.ToLower(strings.TrimSpace(loaded.PronounPolicy)); pp == "current" || pp == "historical" {
		s.prefs.PronounPolicy = pp
	}
}

func normalizeServerAutopilotPreset(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "personality", "personality_driven":
		return "personality_driven"
	case "cautious", "ambitious", "balanced", "underworld":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return ""
	}
}

func (s *Server) applyPrefsToEngineLocked(eng *sim.Engine) {
	if eng == nil {
		return
	}
	if strings.TrimSpace(s.prefs.DisplayCurrency) != "" {
		eng.SetDisplayCurrency(s.prefs.DisplayCurrency)
		s.prefs.DisplayCurrency = eng.DisplayCurrency()
	}
	if strings.TrimSpace(s.prefs.DisplayPriceBasis) != "" {
		eng.SetDisplayPriceBasis(s.prefs.DisplayPriceBasis)
		s.prefs.DisplayPriceBasis = eng.DisplayPriceBasis()
	}
	if strings.TrimSpace(s.prefs.Units) != "" {
		eng.SetMeasurementUnits(s.prefs.Units)
		s.prefs.Units = eng.MeasurementUnits()
	}
	if strings.TrimSpace(s.prefs.ContentFilter) != "" {
		eng.SetContentFilter(s.prefs.ContentFilter)
		s.prefs.ContentFilter = eng.ContentFilter()
	}
	if s.prefs.LeaveOutFrighteningScenes != nil {
		eng.SetLeaveOutFrightening(*s.prefs.LeaveOutFrighteningScenes)
	}
	if s.prefs.PauseAndReflect != nil {
		eng.SetPauseAndReflect(*s.prefs.PauseAndReflect)
	}
	if cad := strings.ToLower(strings.TrimSpace(s.prefs.DefaultCadence)); cad != "" {
		if parsed, err := kernel.ParseCadenceForCalendar(cad, eng.Bundle.Calendar); err == nil && parsed != eng.State.Clock.Cadence {
			eng.SetCadence(parsed)
		}
	}
	if st := strings.ToLower(strings.TrimSpace(s.prefs.StorytellerPreset)); st == "calm" || st == "balanced" || st == "intense" {
		curST := strings.ToLower(strings.TrimSpace(eng.State.StorytellerPreset))
		if curST == "" {
			curST = "balanced"
		}
		if st != curST {
			eng.SetStorytellerPreset(st)
		}
	}
	if pp := strings.ToLower(strings.TrimSpace(s.prefs.PronounPolicy)); pp == "current" || pp == "historical" {
		// Avoid mutating fresh WorldState JSON from "" -> "current" (preserves deterministic tick-0 replay digests).
		if pp != "current" {
			eng.SetPronounPolicy(pp)
		}
	}
}

func (s *Server) persistPrefsLocked() error {
	snap := cloneSessionPrefs(s.prefs)
	if s.cfg.SavePrefs != nil {
		return s.cfg.SavePrefs(snap)
	}
	if strings.TrimSpace(s.cfg.DataDir) != "" {
		return savePrefsJSON(s.cfg.DataDir, snap)
	}
	return nil
}

func prefsJSONPath(dataDir string) string {
	return filepath.Join(filepath.Clean(strings.TrimSpace(dataDir)), "prefs.json")
}

func loadPrefsJSON(dataDir string) (wire.SessionPrefsDTO, bool, error) {
	p := prefsJSONPath(dataDir)
	f, err := os.Open(p) //nolint:gosec // path is caller-configured dataDir/prefs.json
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return wire.SessionPrefsDTO{}, false, nil
		}
		return wire.SessionPrefsDTO{}, false, fmt.Errorf("open prefs %s: %w", p, err)
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, maxPrefsFileBytes+1))
	if err != nil {
		return wire.SessionPrefsDTO{}, false, fmt.Errorf("read prefs %s: %w", p, err)
	}
	if len(raw) > maxPrefsFileBytes {
		return wire.SessionPrefsDTO{}, false, fmt.Errorf("prefs %s exceeds %d bytes", p, maxPrefsFileBytes)
	}
	var out wire.SessionPrefsDTO
	if err := json.Unmarshal(raw, &out); err != nil {
		return wire.SessionPrefsDTO{}, false, fmt.Errorf("decode prefs %s: %w", p, err)
	}
	return out, true, nil
}

func savePrefsJSON(dataDir string, prefs wire.SessionPrefsDTO) error {
	p := prefsJSONPath(dataDir)
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("mkdir prefs dir %s: %w", dir, err)
	}
	raw, err := json.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return fmt.Errorf("encode prefs: %w", err)
	}
	raw = append(raw, '\n')
	tmp, err := os.CreateTemp(dir, ".prefs-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp prefs: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpPath) }
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("chmod temp prefs: %w", err)
	}
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("write temp prefs: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("sync temp prefs: %w", err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("close temp prefs: %w", err)
	}
	if err := os.Rename(tmpPath, p); err != nil {
		cleanup()
		return fmt.Errorf("rename prefs %s: %w", p, err)
	}
	return nil
}
