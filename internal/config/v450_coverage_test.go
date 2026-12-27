package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV450ConfigPathForAppFallbacks(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")

	got := configPathForApp("birthseed")
	want := filepath.Join(".", "birthseed", "config.yaml")
	if got != want {
		t.Fatalf("configPathForApp without XDG_CONFIG_HOME or HOME = %q, want %q", got, want)
	}

	gotLegacy := LegacyDefaultPath()
	wantLegacy := filepath.Join(".", "worldline", "config.yaml")
	if gotLegacy != wantLegacy {
		t.Fatalf("LegacyDefaultPath without HOME = %q, want %q", gotLegacy, wantLegacy)
	}
}

func TestV450LoadWithLegacyFallbackEdgeCases(t *testing.T) {
	dir := t.TempDir()
	primary := filepath.Join(dir, "primary.yaml")
	legacy := filepath.Join(dir, "legacy.yaml")

	// Empty legacy or identical path returns LoadMissing without reading legacy.
	cfg, status, usedLegacy, err := LoadWithLegacyFallback(primary, "")
	if err != nil || status != LoadMissing || usedLegacy || cfg.Language != "en" {
		t.Fatalf("empty legacy: got (%+v, %v, %v, %v)", cfg, status, usedLegacy, err)
	}
	cfg, status, usedLegacy, err = LoadWithLegacyFallback(primary, primary)
	if err != nil || status != LoadMissing || usedLegacy || cfg.Language != "en" {
		t.Fatalf("same primary/legacy: got (%+v, %v, %v, %v)", cfg, status, usedLegacy, err)
	}

	// Both missing returns Default(), LoadMissing, false, nil.
	cfg, status, usedLegacy, err = LoadWithLegacyFallback(primary, legacy)
	if err != nil || status != LoadMissing || usedLegacy || cfg.Language != "en" {
		t.Fatalf("both missing: got (%+v, %v, %v, %v)", cfg, status, usedLegacy, err)
	}

	// Legacy exists while primary is missing -> returns legacy with usedLegacy=true.
	legacyCfg := Default()
	legacyCfg.Language = "ru"
	if err := Save(legacy, legacyCfg); err != nil {
		t.Fatalf("Save legacy: %v", err)
	}
	cfg, status, usedLegacy, err = LoadWithLegacyFallback(primary, legacy)
	if err != nil || status != LoadOK || !usedLegacy || cfg.Language != "ru" {
		t.Fatalf("legacy fallback: got (lang=%q, status=%v, usedLegacy=%v, err=%v)", cfg.Language, status, usedLegacy, err)
	}

	// Primary exists -> returns primary with usedLegacy=false.
	primaryCfg := Default()
	primaryCfg.Language = "de"
	if err := Save(primary, primaryCfg); err != nil {
		t.Fatalf("Save primary: %v", err)
	}
	cfg, status, usedLegacy, err = LoadWithLegacyFallback(primary, legacy)
	if err != nil || status != LoadOK || usedLegacy || cfg.Language != "de" {
		t.Fatalf("primary preferred: got (lang=%q, status=%v, usedLegacy=%v, err=%v)", cfg.Language, status, usedLegacy, err)
	}
}

func TestV450NormalizedEnumAndBoundaryCoverage(t *testing.T) {
	cases := []struct {
		name  string
		in    func(Config) Config
		check func(t *testing.T, got Config)
	}{
		{
			name: "memoir voice aliases and defaults",
			in: func(c Config) Config {
				c.MemoirVoice = " 1P "
				return c
			},
			check: func(t *testing.T, got Config) {
				if got.MemoirVoice != "first_person" {
					t.Fatalf("MemoirVoice = %q, want first_person", got.MemoirVoice)
				}
			},
		},
		{
			name: "memoir voice second person",
			in: func(c Config) Config {
				c.MemoirVoice = "2p"
				return c
			},
			check: func(t *testing.T, got Config) {
				if got.MemoirVoice != "second_person" {
					t.Fatalf("MemoirVoice = %q, want second_person", got.MemoirVoice)
				}
			},
		},
		{
			name: "quick start valid and classroom filter",
			in: func(c Config) Config {
				c.DefaultQuickStart = " AGE25_EARLY_CAREER "
				c.ContentFilter = " CLASSROOM "
				c.DisplayPriceBasis = "real2026"
				c.BreakReminderMinutes = 80
				return c
			},
			check: func(t *testing.T, got Config) {
				if got.DefaultQuickStart != "age25_early_career" {
					t.Fatalf("DefaultQuickStart = %q, want age25_early_career", got.DefaultQuickStart)
				}
				if got.ContentFilter != "classroom" {
					t.Fatalf("ContentFilter = %q, want classroom", got.ContentFilter)
				}
				if got.DisplayPriceBasis != "real_2026" {
					t.Fatalf("DisplayPriceBasis = %q, want real_2026", got.DisplayPriceBasis)
				}
				if got.BreakReminderMinutes != 90 {
					t.Fatalf("BreakReminderMinutes = %d, want 90", got.BreakReminderMinutes)
				}
			},
		},
		{
			name: "ppp price basis and negative break reminder",
			in: func(c Config) Config {
				c.DisplayPriceBasis = "int$"
				c.BreakReminderMinutes = -15
				c.DefaultQuickStart = "invalid_preset"
				return c
			},
			check: func(t *testing.T, got Config) {
				if got.DisplayPriceBasis != "ppp_2026" {
					t.Fatalf("DisplayPriceBasis = %q, want ppp_2026", got.DisplayPriceBasis)
				}
				if got.BreakReminderMinutes != 0 {
					t.Fatalf("BreakReminderMinutes = %d, want 0", got.BreakReminderMinutes)
				}
				if got.DefaultQuickStart != "" {
					t.Fatalf("DefaultQuickStart = %q, want empty", got.DefaultQuickStart)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.in(Default()).Normalized()
			tc.check(t, got)
		})
	}
}

func TestV450CharacterPresetsLifecycleAndNormalization(t *testing.T) {
	// Nil receiver guards must not panic.
	var nilCfg *Config
	nilCfg.UpsertCharacterPreset(CharacterBuildPreset{ID: "x", Name: "X"})
	if nilCfg.DeleteCharacterPreset("x") {
		t.Fatal("nil DeleteCharacterPreset returned true")
	}

	cfg := Default()
	// Empty ID and empty Name -> no-op.
	cfg.UpsertCharacterPreset(CharacterBuildPreset{ID: "  ", Name: "  "})
	if len(cfg.CharacterPresets) != 0 {
		t.Fatalf("empty preset should be ignored, got %d", len(cfg.CharacterPresets))
	}

	// Empty ID derived from Name; empty Name derived from ID.
	cfg.UpsertCharacterPreset(CharacterBuildPreset{Name: "  Tokyo Founder  ", BirthMonth: 13})
	if len(cfg.CharacterPresets) != 1 {
		t.Fatalf("expected 1 preset, got %d", len(cfg.CharacterPresets))
	}
	if cfg.CharacterPresets[0].ID != "tokyo_founder" || cfg.CharacterPresets[0].Name != "Tokyo Founder" || cfg.CharacterPresets[0].BirthMonth != 0 {
		t.Fatalf("derived preset mismatch: %+v", cfg.CharacterPresets[0])
	}

	cfg.UpsertCharacterPreset(CharacterBuildPreset{ID: "berlin_id", BirthMonth: -2})
	if len(cfg.CharacterPresets) != 2 || cfg.CharacterPresets[0].Name != "berlin_id" || cfg.CharacterPresets[0].BirthMonth != 0 {
		t.Fatalf("id-only preset mismatch: %+v", cfg.CharacterPresets)
	}

	// Replace existing preset case-insensitively.
	longName := strings.Repeat("Ж", 60)
	cfg.UpsertCharacterPreset(CharacterBuildPreset{ID: "BERLIN_ID", Name: longName, BirthMonth: 7})
	if len(cfg.CharacterPresets) != 2 {
		t.Fatalf("replace should preserve count=2, got %d", len(cfg.CharacterPresets))
	}
	if len([]rune(cfg.CharacterPresets[0].Name)) != 48 || cfg.CharacterPresets[0].BirthMonth != 7 {
		t.Fatalf("replaced preset truncation/month mismatch: len=%d month=%d", len([]rune(cfg.CharacterPresets[0].Name)), cfg.CharacterPresets[0].BirthMonth)
	}

	// DeleteCharacterPreset edge cases.
	if cfg.DeleteCharacterPreset("   ") {
		t.Fatal("blank delete should return false")
	}
	if cfg.DeleteCharacterPreset("nonexistent") {
		t.Fatal("nonexistent delete should return false")
	}
	if !cfg.DeleteCharacterPreset("tokyo_founder") {
		t.Fatal("expected tokyo_founder delete to return true")
	}
	if len(cfg.CharacterPresets) != 1 {
		t.Fatalf("expected 1 remaining preset, got %d", len(cfg.CharacterPresets))
	}

	// normalizeCharacterPresets edge cases: all blank -> nil; duplicates and >MaxCharacterPresets cap.
	if got := normalizeCharacterPresets([]CharacterBuildPreset{{ID: " ", Name: " "}}); got != nil {
		t.Fatalf("all-blank presets should normalize to nil, got %+v", got)
	}
	many := make([]CharacterBuildPreset, 0, MaxCharacterPresets+4)
	many = append(many,
		CharacterBuildPreset{ID: "a", Name: "First"},
		CharacterBuildPreset{ID: "A", Name: "Dup"},
		CharacterBuildPreset{ID: " ", Name: " "},
		CharacterBuildPreset{ID: "b", Name: ""},
	)
	for i := 0; i < MaxCharacterPresets+2; i++ {
		many = append(many, CharacterBuildPreset{
			ID:   "p" + string(rune('a'+i)),
			Name: "Preset",
		})
	}
	norm := normalizeCharacterPresets(many)
	if len(norm) != MaxCharacterPresets {
		t.Fatalf("normalized preset len = %d, want MaxCharacterPresets (%d)", len(norm), MaxCharacterPresets)
	}
	if norm[0].Name != "First" || norm[1].Name != "b" {
		t.Fatalf("unexpected dedup/fallback order: %+v", norm[:2])
	}
}

func TestV450NormalizeStringCapEdgeCases(t *testing.T) {
	if got := normalizeStringCap([]string{" ", "\t"}, 5); got != nil {
		t.Fatalf("all-whitespace strings should return nil, got %v", got)
	}
	got := normalizeStringCap([]string{" Alpha ", "alpha", "Beta", "", "Gamma", "Delta"}, 2)
	if len(got) != 2 || got[0] != "Alpha" || got[1] != "Beta" {
		t.Fatalf("normalizeStringCap = %v, want [Alpha Beta]", got)
	}
}

func TestV450NormalizeLanguageTagValidation(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{"en", "en"},
		{" PT-BR ", "pt-br"},
		{"es-419", "es-419"},
		{"a", ""},
		{"abcdefghijklm", ""},
		{"en-us-extra", ""},
		{"e-us", ""},
		{"en-abcde", ""},
		{"e1", ""},
		{"en-u!", ""},
	}
	for _, tc := range tests {
		if got := normalizeLanguageTag(tc.raw); got != tc.want {
			t.Errorf("normalizeLanguageTag(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestV450LoadAndSaveErrorPaths(t *testing.T) {
	dir := t.TempDir()

	// Empty path -> LoadMissing.
	cfg, status, err := Load("   ")
	if err != nil || status != LoadMissing || cfg.Language != "en" {
		t.Fatalf("Load blank path: got (%v, %v, %v)", cfg.Language, status, err)
	}

	// Directory path -> LoadCorrupt.
	_, status, err = Load(dir)
	if err == nil || status != LoadCorrupt || !strings.Contains(err.Error(), "directory") {
		t.Fatalf("Load directory: got (status=%v, err=%v)", status, err)
	}

	// Empty YAML file -> LoadOK with Default().
	emptyPath := filepath.Join(dir, "empty.yaml")
	if err := os.WriteFile(emptyPath, nil, 0o600); err != nil {
		t.Fatalf("write empty yaml: %v", err)
	}
	cfg, status, err = Load(emptyPath)
	if err != nil || status != LoadOK || cfg.Language != "en" {
		t.Fatalf("Load empty yaml: got (lang=%q, status=%v, err=%v)", cfg.Language, status, err)
	}

	// Oversized file -> LoadCorrupt.
	bigPath := filepath.Join(dir, "big.yaml")
	if err := os.WriteFile(bigPath, make([]byte, MaxConfigBytes+1), 0o600); err != nil {
		t.Fatalf("write big yaml: %v", err)
	}
	_, status, err = Load(bigPath)
	if err == nil || status != LoadCorrupt || !strings.Contains(err.Error(), "exceeds maximum") {
		t.Fatalf("Load oversized: got (status=%v, err=%v)", status, err)
	}

	// Unreadable file -> LoadCorrupt (skip if running as root).
	if os.Geteuid() != 0 {
		noPermPath := filepath.Join(dir, "noperm.yaml")
		if err := os.WriteFile(noPermPath, []byte("language: ru\n"), 0o000); err != nil {
			t.Fatalf("write noperm: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(noPermPath, 0o600) })
		_, status, err = Load(noPermPath)
		if err == nil || status != LoadCorrupt {
			t.Fatalf("Load unreadable: got (status=%v, err=%v)", status, err)
		}
	}

	// Save empty path -> error.
	if err := Save("  ", Default()); err == nil || !strings.Contains(err.Error(), "empty path") {
		t.Fatalf("Save empty path: got %v", err)
	}

	// Save where parent directory is a regular file -> MkdirAll error.
	blockingFile := filepath.Join(dir, "notadir")
	if err := os.WriteFile(blockingFile, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocking file: %v", err)
	}
	if err := Save(filepath.Join(blockingFile, "config.yaml"), Default()); err == nil {
		t.Fatal("Save under regular file should fail")
	}

	// Save into read-only directory -> CreateTemp error.
	if os.Geteuid() != 0 {
		roDir := filepath.Join(dir, "ro")
		if err := os.Mkdir(roDir, 0o500); err != nil {
			t.Fatalf("mkdir ro: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(roDir, 0o700) })
		if err := Save(filepath.Join(roDir, "config.yaml"), Default()); err == nil {
			t.Fatal("Save into read-only directory should fail")
		}
	}

	// Save over an existing non-empty directory -> Rename error and temp file cleaned up.
	targetDir := filepath.Join(dir, "target_is_dir")
	if err := os.Mkdir(targetDir, 0o750); err != nil {
		t.Fatalf("mkdir target_is_dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(targetDir, "keep"), []byte("1"), 0o600); err != nil {
		t.Fatalf("write keep: %v", err)
	}
	if err := Save(targetDir, Default()); err == nil || !strings.Contains(err.Error(), "rename") {
		t.Fatalf("Save over directory: got %v", err)
	}
}
