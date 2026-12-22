package config_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"birthseed/internal/config"
)

func TestDefaultPathUsesXDGAndHomeFallback(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	want := filepath.Join(xdg, "birthseed", "config.yaml")
	if got := config.DefaultPath(); got != want {
		t.Fatalf("DefaultPath XDG: got %q, want %q", got, want)
	}
	wantLegacy := filepath.Join(xdg, "worldline", "config.yaml")
	if got := config.LegacyDefaultPath(); got != wantLegacy {
		t.Fatalf("LegacyDefaultPath XDG: got %q, want %q", got, wantLegacy)
	}

	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", home)
	wantHome := filepath.Join(home, ".config", "birthseed", "config.yaml")
	if got := config.DefaultPath(); got != wantHome {
		t.Fatalf("DefaultPath HOME: got %q, want %q", got, wantHome)
	}
}

func TestConfigRoundTripAndAtomicSavePermissions(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "nested", "config.yaml")

	in := config.Config{
		SchemaVersion:           99,
		Language:                "ru",
		DisplayCurrency:         "eur",
		MeasurementUnits:        "imperial",
		ASCIIMode:               false,
		NerdFonts:               true,
		DefaultCadence:          "12m",
		StorytellerPreset:       "intense",
		DefaultBirthRegion:      "europe",
		ProMarketsMode:          true,
		AutoInvestMode:          "tech",
		AutoInvestBasis:         config.AutoInvestBasisCashSurplus,
		AutoInvestPct:           25,
		AutoInvestReserveMonths: 12,
		LogFileMode:             "/tmp/custom-birthseed.log",
		AutopilotDefault:        true,
		AutopilotPreset:         "ambitious",
		AutopilotMilestoneMode:  "minimal",
		PronounPolicy:           "historical",
		ColorMode:               "colorblind_okabe_ito",
		ColorPolarity:           "light",
		MouseEnabled:            false,
	}
	if err := config.Save(cfgPath, in); err != nil {
		t.Fatalf("Save: %v", err)
	}

	info, err := os.Stat(cfgPath)
	if err != nil {
		t.Fatalf("Stat saved config: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("expected 0600 permissions, got %o", perm)
	}

	// Ensure zero leftover temp files in config directory.
	entries, err := os.ReadDir(filepath.Dir(cfgPath))
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.yaml" {
		t.Fatalf("unexpected files left after atomic save: %+v", entries)
	}

	got, status, err := config.Load(cfgPath)
	if err != nil || status != config.LoadOK {
		t.Fatalf("Load: status=%v err=%v", status, err)
	}
	want := in.Normalized()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round-trip mismatch:\n got=%+v\nwant=%+v", got, want)
	}

	// Overwrite cleanly with updated values.
	in.DisplayCurrency = "rub"
	in.MeasurementUnits = "metric"
	in.AutoInvestMode = "bonds"
	if err := config.Save(cfgPath, in); err != nil {
		t.Fatalf("Save overwrite: %v", err)
	}
	got2, status2, err := config.Load(cfgPath)
	if err != nil || status2 != config.LoadOK {
		t.Fatalf("Load overwrite: status=%v err=%v", status2, err)
	}
	if got2.DisplayCurrency != "rub" || got2.MeasurementUnits != "metric" || got2.AutoInvestIndex() != 1 {
		t.Fatalf("unexpected overwritten config: %+v", got2)
	}
}

func TestConfigLoadMissingPartialCorruptAndNormalization(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	// 1. Missing file does NOT create file on disk.
	missingPath := filepath.Join(dir, "does_not_exist.yaml")
	cfg, status, err := config.Load(missingPath)
	if err != nil || status != config.LoadMissing {
		t.Fatalf("missing load: status=%v err=%v", status, err)
	}
	if !reflect.DeepEqual(cfg, config.Default()) {
		t.Fatalf("missing load must return Default(), got %+v", cfg)
	}
	if _, statErr := os.Stat(missingPath); !os.IsNotExist(statErr) {
		t.Fatalf("missing load must not auto-create config file")
	}

	// Empty path returns Default + LoadMissing.
	if _, st, e := config.Load(""); e != nil || st != config.LoadMissing {
		t.Fatalf("empty path load: st=%v err=%v", st, e)
	}

	// 2. Partial YAML merges onto Default() and normalizes bogus enums safely.
	partialPath := filepath.Join(dir, "partial.yaml")
	partialRaw := "language: RU\ndisplay_currency: xyz_invalid\nmeasurement_units: cubits\ndefault_cadence: 99m\nstoryteller_preset: chaos\ndefault_birth_region: mars\nauto_invest_mode: 2\nlog_file_mode: OFF\n"
	if err := os.WriteFile(partialPath, []byte(partialRaw), 0o600); err != nil {
		t.Fatalf("write partial: %v", err)
	}
	gotPartial, stPartial, err := config.Load(partialPath)
	if err != nil || stPartial != config.LoadOK {
		t.Fatalf("partial load: st=%v err=%v", stPartial, err)
	}
	if gotPartial.Language != "ru" || gotPartial.DisplayCurrency != "local" || gotPartial.MeasurementUnits != "metric" ||
		gotPartial.DefaultCadence != "3m" || gotPartial.StorytellerPreset != "balanced" ||
		gotPartial.DefaultBirthRegion != "whole_world" || gotPartial.AutoInvestMode != "index" ||
		gotPartial.AutoInvestIndex() != 2 || gotPartial.LogFileMode != "off" {
		t.Fatalf("unexpected normalized partial config: %+v", gotPartial)
	}

	// 3. Corrupt YAML returns Default(), LoadCorrupt, err and leaves disk file untouched.
	corruptPath := filepath.Join(dir, "corrupt.yaml")
	corruptBody := "language: [unclosed\n\t:::invalid"
	if err := os.WriteFile(corruptPath, []byte(corruptBody), 0o600); err != nil {
		t.Fatalf("write corrupt: %v", err)
	}
	gotCorrupt, stCorrupt, err := config.Load(corruptPath)
	if err == nil || stCorrupt != config.LoadCorrupt || !reflect.DeepEqual(gotCorrupt, config.Default()) {
		t.Fatalf("corrupt load: cfg=%+v st=%v err=%v", gotCorrupt, stCorrupt, err)
	}
	afterRaw, err := os.ReadFile(corruptPath)
	if err != nil || string(afterRaw) != corruptBody {
		t.Fatalf("corrupt file was modified on disk: %q", string(afterRaw))
	}

	// 4. Unreadable path (directory) returns LoadCorrupt.
	if _, stDir, errDir := config.Load(dir); errDir == nil || stDir != config.LoadCorrupt {
		t.Fatalf("directory load should return LoadCorrupt, got st=%v err=%v", stDir, errDir)
	}

	// 5. Empty Save path fails cleanly.
	if err := config.Save("   ", config.Default()); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("expected error on empty Save path, got %v", err)
	}
}

func TestConfigEnumsAndAutoInvestHelpers(t *testing.T) {
	t.Parallel()

	if len(config.DisplayCurrencies()) != 8 {
		t.Fatalf("expected 8 display currencies, got %v", config.DisplayCurrencies())
	}
	if len(config.MeasurementUnitOptions()) != 2 || len(config.CadenceOptions()) != 3 ||
		len(config.StorytellerOptions()) != 3 || len(config.BirthRegionOptions()) != 7 ||
		len(config.AutoInvestOptions()) != 5 || len(config.AutoInvestBasisOptions()) != 2 ||
		len(config.AutoInvestPctOptions()) != 6 || len(config.AutoInvestReserveMonthsOptions()) != 4 ||
		len(config.AutopilotPresetOptions()) != 5 ||
		len(config.AutopilotMilestoneModeOptions()) != 5 || len(config.PronounPolicyOptions()) != 2 ||
		len(config.ColorModeOptions()) != 3 || len(config.ColorPolarityOptions()) != 3 {
		t.Fatal("unexpected option list lengths")
	}
	// Verify Schema v1 migration to v2 populates standard autopilot and auto-invest defaults cleanly.
	v1Dir := t.TempDir()
	v1Path := filepath.Join(v1Dir, "v1.yaml")
	v1YAML := "schema_version: 1\nlanguage: en\n"
	if err := os.WriteFile(v1Path, []byte(v1YAML), 0o600); err != nil {
		t.Fatalf("write v1 config: %v", err)
	}
	v1Got, v1Status, err := config.Load(v1Path)
	if err != nil || v1Status != config.LoadOK {
		t.Fatalf("load v1 config: status=%v err=%v", v1Status, err)
	}
	if v1Got.SchemaVersion != config.CurrentSchemaVersion || v1Got.AutopilotDefault ||
		v1Got.AutopilotPreset != "personality_driven" || v1Got.AutopilotMilestoneMode != "standard" ||
		v1Got.AutopilotMilestones != config.AutopilotMilestonesForMode("standard") ||
		v1Got.AutoInvestBasis != config.AutoInvestBasisNetIncome ||
		v1Got.AutoInvestPct != 15 || v1Got.AutoInvestReserveMonths != 6 {
		t.Fatalf("unexpected v1->v2 migration result: %+v", v1Got)
	}
	// Verify v1.0.0 YAML without auto_invest_basis/pct/reserve decodes with safe defaults.
	v100Path := filepath.Join(v1Dir, "v100.yaml")
	v100YAML := "schema_version: 2\nlanguage: en\nauto_invest_mode: index\n"
	if err := os.WriteFile(v100Path, []byte(v100YAML), 0o600); err != nil {
		t.Fatalf("write v100 config: %v", err)
	}
	v100Got, v100Status, err := config.Load(v100Path)
	if err != nil || v100Status != config.LoadOK {
		t.Fatalf("load v100 config: status=%v err=%v", v100Status, err)
	}
	if v100Got.AutoInvestMode != "index" || v100Got.AutoInvestBasis != config.AutoInvestBasisNetIncome ||
		v100Got.AutoInvestPct != 15 || v100Got.AutoInvestReserveMonths != 6 {
		t.Fatalf("unexpected v100 auto-invest defaults: %+v", v100Got)
	}
	// Custom milestones mode must preserve individual checkboxes without overwriting.
	customCfg := config.Default()
	customCfg.AutopilotMilestoneMode = "custom"
	customCfg.AutopilotMilestones = config.AutopilotMilestones{DeathOrHeirSelection: true, UniversityGraduation: true}
	normCustom := customCfg.Normalized()
	if normCustom.AutopilotMilestoneMode != "custom" || !normCustom.AutopilotMilestones.UniversityGraduation || normCustom.AutopilotMilestones.LayoffOrTermination {
		t.Fatalf("custom milestones lost on normalize: %+v", normCustom.AutopilotMilestones)
	}
	allMs := config.AutopilotMilestonesForMode("all")
	offMs := config.AutopilotMilestonesForMode("off")
	if !allMs.UniversityGraduation || offMs.DeathOrHeirSelection {
		t.Fatal("AutopilotMilestonesForMode mismatch for all/off")
	}
	for idx, want := range []string{"off", "bonds", "index", "tech", "balanced_50_50"} {
		if got := config.AutoInvestModeFromIndex(idx); got != want {
			t.Fatalf("AutoInvestModeFromIndex(%d) = %q, want %q", idx, got, want)
		}
		c := config.Config{AutoInvestMode: want}
		if c.AutoInvestIndex() != idx {
			t.Fatalf("AutoInvestIndex(%q) = %d, want %d", want, c.AutoInvestIndex(), idx)
		}
	}
	if normAI := (config.Config{AutoInvestMode: "balanced", AutoInvestBasis: "invalid", AutoInvestPct: 23, AutoInvestReserveMonths: 10}).Normalized(); normAI.AutoInvestMode != config.AutoInvestModeBalanced ||
		normAI.AutoInvestBasis != config.AutoInvestBasisNetIncome || normAI.AutoInvestPct != 25 || normAI.AutoInvestReserveMonths != 12 {
		t.Fatalf("unexpected auto-invest normalization: %+v", normAI)
	}
	if normZero := (config.Config{AutoInvestPct: -5, AutoInvestReserveMonths: 0}).Normalized(); normZero.AutoInvestPct != 15 || normZero.AutoInvestReserveMonths != 6 {
		t.Fatalf("unexpected zero/negative auto-invest normalization: %+v", normZero)
	}
	if config.AutoInvestModeFromIndex(99) != "off" {
		t.Fatal("out-of-range auto-invest index must default to off")
	}
	cEmpty := config.Config{LogFileMode: "   ", PronounPolicy: "  bogus "}.Normalized()
	if cEmpty.LogFileMode != "default" {
		t.Fatalf("empty LogFileMode must normalize to default, got %q", cEmpty.LogFileMode)
	}
	if cEmpty.PronounPolicy != "current" {
		t.Fatalf("unknown PronounPolicy must normalize to current, got %q", cEmpty.PronounPolicy)
	}
	if hist := (config.Config{PronounPolicy: " HISTORICAL ", ColorMode: "okabe_ito", ColorPolarity: " DARK "}).Normalized(); hist.PronounPolicy != "historical" || hist.ColorMode != "colorblind_okabe_ito" || hist.ColorPolarity != "dark" {
		t.Fatalf("normalized accessibility options mismatch: %+v", hist)
	}
	if def := (config.Config{ColorMode: "bogus", ColorPolarity: "bogus"}).Normalized(); def.ColorMode != "default" || def.ColorPolarity != "auto" {
		t.Fatalf("invalid accessibility options must fallback to defaults: %+v", def)
	}
}

func TestConfigHardeningAndLegacyFallback(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	// 1. Unknown field rejected under schema <= CurrentSchemaVersion.
	unknownPath := filepath.Join(dir, "unknown.yaml")
	if err := os.WriteFile(unknownPath, []byte("schema_version: 2\nlanguage: en\nunexpected_key: true\n"), 0o600); err != nil {
		t.Fatalf("write unknown field yaml: %v", err)
	}
	if _, st, err := config.Load(unknownPath); err == nil || st != config.LoadCorrupt {
		t.Fatalf("expected LoadCorrupt for unknown YAML field, got st=%v err=%v", st, err)
	}

	// 2. Oversized config (> MaxConfigBytes) rejected.
	bigPath := filepath.Join(dir, "huge.yaml")
	hugeBody := "# " + strings.Repeat("x", config.MaxConfigBytes+64) + "\nlanguage: en\n"
	if err := os.WriteFile(bigPath, []byte(hugeBody), 0o600); err != nil {
		t.Fatalf("write huge yaml: %v", err)
	}
	if _, st, err := config.Load(bigPath); err == nil || st != config.LoadCorrupt || !strings.Contains(err.Error(), "exceeds maximum") {
		t.Fatalf("expected size-capped LoadCorrupt, got st=%v err=%v", st, err)
	}

	// 3. Empty / comment-only YAML succeeds with defaults.
	emptyPath := filepath.Join(dir, "comments.yaml")
	if err := os.WriteFile(emptyPath, []byte("# Comment only\n\n"), 0o600); err != nil {
		t.Fatalf("write empty yaml: %v", err)
	}
	if got, st, err := config.Load(emptyPath); err != nil || st != config.LoadOK || !reflect.DeepEqual(got, config.Default()) {
		t.Fatalf("expected comment-only config to load defaults cleanly, got cfg=%+v st=%v err=%v", got, st, err)
	}

	// 4. Future schema_version > CurrentSchemaVersion allows unknown future keys and returns LoadNewerSchema.
	futurePath := filepath.Join(dir, "future.yaml")
	if err := os.WriteFile(futurePath, []byte("schema_version: 99\nlanguage: ru\nfuture_feature: enabled\n"), 0o600); err != nil {
		t.Fatalf("write future yaml: %v", err)
	}
	futCfg, futSt, futErr := config.Load(futurePath)
	if futErr == nil || futSt != config.LoadNewerSchema || futCfg.Language != "ru" {
		t.Fatalf("expected LoadNewerSchema preserving known values, got cfg=%+v st=%v err=%v", futCfg, futSt, futErr)
	}

	// 5. Legacy read-only fallback when primary missing, and primary takes precedence once present.
	primaryPath := filepath.Join(dir, "birthseed", "config.yaml")
	legacyPath := filepath.Join(dir, "worldline", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(legacyPath), 0o750); err != nil {
		t.Fatalf("mkdir legacy: %v", err)
	}
	legacyBody := "schema_version: 2\nlanguage: ru\nmouse_enabled: false\n"
	if err := os.WriteFile(legacyPath, []byte(legacyBody), 0o600); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	gotLeg, legSt, usedLeg, legErr := config.LoadWithLegacyFallback(primaryPath, legacyPath)
	if legErr != nil || legSt != config.LoadOK || !usedLeg || gotLeg.Language != "ru" || gotLeg.MouseEnabled {
		t.Fatalf("unexpected legacy fallback result: cfg=%+v st=%v used=%v err=%v", gotLeg, legSt, usedLeg, legErr)
	}
	if _, statErr := os.Stat(primaryPath); !os.IsNotExist(statErr) {
		t.Fatalf("legacy fallback must not auto-create primary config")
	}
	rawLeg, _ := os.ReadFile(legacyPath)
	if string(rawLeg) != legacyBody {
		t.Fatalf("legacy config was mutated: %q", string(rawLeg))
	}

	primCfg := config.Default()
	primCfg.Language = "en"
	if err := config.Save(primaryPath, primCfg); err != nil {
		t.Fatalf("Save primary: %v", err)
	}
	gotPrim, primSt, usedPrim, primErr := config.LoadWithLegacyFallback(primaryPath, legacyPath)
	if primErr != nil || primSt != config.LoadOK || usedPrim || gotPrim.Language != "en" {
		t.Fatalf("primary config should win over legacy: cfg=%+v st=%v used=%v err=%v", gotPrim, primSt, usedPrim, primErr)
	}
}

func TestV2140ConfigOptionHelpersAndNormalization(t *testing.T) {
	t.Parallel()

	if len(config.PlaySpeedOptions()) != 5 || len(config.DisplayPriceBasisOptions()) != 2 ||
		len(config.FontScaleOptions()) != 4 || len(config.BreakReminderOptions()) != 5 ||
		len(config.QuickStartOptions()) != 5 || len(config.ContentFilterOptions()) != 2 ||
		len(config.MemoirVoiceOptions()) < 2 {
		t.Fatalf("unexpected v2.14.0 option helper lengths")
	}

	raw := config.Config{
		DefaultPlaySpeed:          16,
		DisplayPriceBasis:         "REAL_2026",
		FontScale:                 130,
		BreakReminderMinutes:      90,
		LeaveOutFrighteningScenes: true,
		PauseAndReflect:           true,
		HideDecisionCardsAuto:     true,
		TutorialCompleted:         true,
		TutorialHintsEnabled:      false,
		AudioEnabled:              true,
		MasterVolume:              150,
		MusicVolume:               -5,
		SFXVolume:                 65,
		BlockedNames:              []string{"  Alice ", "", "alice", "Bob"},
		SeenStorylets:             []string{"st_1", "st_1", " st_2 "},
	}
	norm := raw.Normalized()
	if norm.DefaultPlaySpeed != 16 || norm.DisplayPriceBasis != "real_2026" || norm.FontScale != 130 {
		t.Fatalf("unexpected normalized v2.14.0 fields: %+v", norm)
	}
	if norm.MasterVolume != 100 || norm.MusicVolume != 55 || norm.SFXVolume != 65 {
		t.Fatalf("expected clamped audio volumes 100/55/65, got %d/%d/%d", norm.MasterVolume, norm.MusicVolume, norm.SFXVolume)
	}
	if len(norm.BlockedNames) != 2 || len(norm.SeenStorylets) != 2 {
		t.Fatalf("expected deduplicated BlockedNames/SeenStorylets, got %v / %v", norm.BlockedNames, norm.SeenStorylets)
	}

	bad := config.Config{DefaultPlaySpeed: 99, DisplayPriceBasis: "bogus", FontScale: 999, BreakReminderMinutes: -10}
	badNorm := bad.Normalized()
	if badNorm.DefaultPlaySpeed != 16 || badNorm.DisplayPriceBasis != "nominal" || badNorm.FontScale != 130 || badNorm.BreakReminderMinutes != 0 {
		t.Fatalf("expected clamped/fallback defaults for invalid values, got %+v", badNorm)
	}
}
