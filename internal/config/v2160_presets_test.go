package config

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestV2160CharacterBuildPresetsSaveLoadAndCap(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	cfg := Default()
	for i := 0; i < 30; i++ {
		cfg.UpsertCharacterPreset(CharacterBuildPreset{
			ID:                fmt.Sprintf("preset_%02d", i),
			Name:              fmt.Sprintf("Studio Build %02d", i),
			CountryISO3:       "JPN",
			CityDefID:         "modern:city:tokyo",
			BirthMonth:        (i % 12) + 1,
			MultipleBirthMode: "mz_twin",
			StudioMode:        "custom",
			InnateIntellect:   14,
			InnatePhysique:    10,
			InnateCharisma:    11,
			InnateWillpower:   10,
			InnateLuck:        10,
		})
	}
	if len(cfg.CharacterPresets) != MaxCharacterPresets {
		t.Fatalf("expected presets capped at %d, got %d", MaxCharacterPresets, len(cfg.CharacterPresets))
	}
	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save config with presets: %v", err)
	}
	loaded, status, err := Load(path)
	if err != nil || status != LoadOK {
		t.Fatalf("Load config: status=%v err=%v", status, err)
	}
	if len(loaded.CharacterPresets) != MaxCharacterPresets {
		t.Fatalf("expected %d loaded presets, got %d", MaxCharacterPresets, len(loaded.CharacterPresets))
	}
	if !loaded.DeleteCharacterPreset(loaded.CharacterPresets[0].ID) {
		t.Fatal("expected DeleteCharacterPreset to return true")
	}
	if len(loaded.CharacterPresets) != MaxCharacterPresets-1 {
		t.Fatalf("expected %d presets after delete, got %d", MaxCharacterPresets-1, len(loaded.CharacterPresets))
	}
}
