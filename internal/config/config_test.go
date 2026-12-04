package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"worldline/internal/config"
)

func TestDefaultPathUsesXDGAndHomeFallback(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	want := filepath.Join(xdg, "worldline", "config.yaml")
	if got := config.DefaultPath(); got != want {
		t.Fatalf("DefaultPath XDG: got %q, want %q", got, want)
	}

	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", home)
	wantHome := filepath.Join(home, ".config", "worldline", "config.yaml")
	if got := config.DefaultPath(); got != wantHome {
		t.Fatalf("DefaultPath HOME: got %q, want %q", got, wantHome)
	}
}

func TestConfigRoundTripAndAtomicSavePermissions(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "nested", "config.yaml")

	in := config.Config{
		SchemaVersion:      99,
		Language:           "ru",
		DisplayCurrency:    "eur",
		MeasurementUnits:   "imperial",
		ASCIIMode:          false,
		NerdFonts:          true,
		DefaultCadence:     "12m",
		StorytellerPreset:  "intense",
		DefaultBirthRegion: "europe",
		ProMarketsMode:     true,
		AutoInvestMode:     "tech",
		LogFileMode:        "/tmp/custom-worldline.log",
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
	if got != want {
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
	if cfg != config.Default() {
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
	if err == nil || stCorrupt != config.LoadCorrupt || gotCorrupt != config.Default() {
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
		len(config.AutoInvestOptions()) != 4 {
		t.Fatal("unexpected option list lengths")
	}
	for idx, want := range []string{"off", "bonds", "index", "tech"} {
		if got := config.AutoInvestModeFromIndex(idx); got != want {
			t.Fatalf("AutoInvestModeFromIndex(%d) = %q, want %q", idx, got, want)
		}
		c := config.Config{AutoInvestMode: want}
		if c.AutoInvestIndex() != idx {
			t.Fatalf("AutoInvestIndex(%q) = %d, want %d", want, c.AutoInvestIndex(), idx)
		}
	}
	if config.AutoInvestModeFromIndex(99) != "off" {
		t.Fatal("out-of-range auto-invest index must default to off")
	}
	cEmpty := config.Config{LogFileMode: "   "}.Normalized()
	if cEmpty.LogFileMode != "default" {
		t.Fatalf("empty LogFileMode must normalize to default, got %q", cEmpty.LogFileMode)
	}
}
