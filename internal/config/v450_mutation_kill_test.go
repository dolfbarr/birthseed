package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV450MutationKillsConfigBoundaries(t *testing.T) {
	t.Parallel()

	// 1. Kills config.go:292 (|| -> && in cleanLegacy == "" || cleanLegacy == "." || cleanLegacy == cleanPrimary).
	// When primary is missing and legacy is empty (filepath.Clean("") == "."), LoadWithLegacyFallback must
	// return LoadMissing with nil error instead of attempting Load(".") which returns LoadCorrupt (directory).
	dir := t.TempDir()
	missingPrimary := filepath.Join(dir, "missing_primary.yaml")
	cfg, status, usedLegacy, err := LoadWithLegacyFallback(missingPrimary, "")
	if err != nil || status != LoadMissing || usedLegacy {
		t.Fatalf("LoadWithLegacyFallback(missing, \"\") = (status=%v, usedLegacy=%v, err=%v), want (LoadMissing, false, nil)", status, usedLegacy, err)
	}
	if cfg.SchemaVersion != CurrentSchemaVersion {
		t.Fatalf("default schema version = %d, want %d", cfg.SchemaVersion, CurrentSchemaVersion)
	}

	// 2. Kills config.go:765 (> -> >= on int64(len(raw)) > MaxConfigBytes).
	// A valid YAML file of EXACTLY MaxConfigBytes must load with LoadOK, while MaxConfigBytes+1 fails LoadCorrupt.
	exactPath := filepath.Join(dir, "exact_max.yaml")
	prefix := "schema_version: 2\nlanguage: en\n#"
	padLen := int(MaxConfigBytes) - len(prefix)
	exactData := prefix + strings.Repeat("a", padLen)
	if int64(len(exactData)) != MaxConfigBytes {
		t.Fatalf("exactData len = %d, want %d", len(exactData), MaxConfigBytes)
	}
	if err := os.WriteFile(exactPath, []byte(exactData), 0o600); err != nil {
		t.Fatalf("write exact_max.yaml: %v", err)
	}
	if _, st, err := Load(exactPath); err != nil || st != LoadOK {
		t.Fatalf("Load(exact MaxConfigBytes) = (status=%v, err=%v), want (LoadOK, nil)", st, err)
	}
	overPath := filepath.Join(dir, "over_max.yaml")
	if err := os.WriteFile(overPath, []byte(exactData+"x"), 0o600); err != nil {
		t.Fatalf("write over_max.yaml: %v", err)
	}
	if _, st, err := Load(overPath); err == nil || st != LoadCorrupt {
		t.Fatalf("Load(MaxConfigBytes+1) = (status=%v, err=%v), want (LoadCorrupt, non-nil err)", st, err)
	}

	// 3. Kills config.go:860 (<= -> < on ch <= 'z' in normalizeLanguageTag).
	// Language tags containing 'z' (e.g. "zu", "zh", "uz") must be preserved by normalizeLanguageTag.
	for _, tag := range []string{"zu", "zh", "uz", "az-az"} {
		if got := normalizeLanguageTag(tag); got != tag {
			t.Fatalf("normalizeLanguageTag(%q) = %q, want %q", tag, got, tag)
		}
	}
}
