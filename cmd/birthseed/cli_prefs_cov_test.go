package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/config"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func TestPresetAndPrefsWireConfigRoundTrip(t *testing.T) {
	t.Parallel()

	origPreset := config.CharacterBuildPreset{
		ID:                            "preset-1",
		Name:                          "Founder Preset",
		UpdatedAt:                     1700000000,
		Mode:                          "custom_birth",
		CountryISO3:                   "DEU",
		CityDefID:                     "modern:city:berlin",
		BirthEra:                      "modern",
		BirthMonth:                    6,
		StartingAge:                   25,
		QuickStartPreset:              "age25_young_single",
		FamilyWealthClass:             "middle",
		BiologicalSex:                 "female",
		GenderIdentity:                "woman",
		RomanticOrientation:           "bi",
		EthnicityOverride:             "german",
		SecondaryEthnicityOverride:    "polish",
		ReligionOverride:              "secular",
		ReligiosityOverride:           "low",
		FamilyStructure:               "nuclear",
		MultipleBirthMode:             "twin",
		SocialStratumOverride:         "professional",
		TraditionalLivelihoodOverride: "none",
		BirthRegisteredOverride:       "yes",
		StudioMode:                    "advanced",
		CustomGivenEN:                 "Clara",
		CustomGivenRU:                 "Клара",
		CustomPatronymicEN:            "Ivanovna",
		CustomPatronymicRU:            "Ивановна",
		CustomSurname1EN:              "Weber",
		CustomSurname1RU:              "Вебер",
		CustomSurname2EN:              "Klein",
		CustomSurname2RU:              "Кляйн",
		InnateIntellect:               75,
		InnatePhysique:                60,
		InnateCharisma:                70,
		InnateWillpower:               80,
		InnateLuck:                    55,
		StartingCashMinor:             "500000",
		StartingEducation:             65,
		Ironman:                       true,
	}
	wirePreset := presetConfigToWire(origPreset)
	backPreset := presetWireToConfig(wirePreset)
	if backPreset != origPreset {
		t.Fatalf("preset round-trip mismatch:\ngot:  %+v\nwant: %+v", backPreset, origPreset)
	}

	themeCases := []struct {
		mode, polarity, wireTheme string
		backMode, backPolarity    string
	}{
		{"colorblind_okabe_ito", "light", "okabe-ito-light", "colorblind_okabe_ito", "light"},
		{"colorblind_okabe_ito", "dark", "okabe-ito", "colorblind_okabe_ito", "dark"},
		{"high_contrast", "light", "high_contrast_light", "high_contrast", "light"},
		{"high_contrast", "dark", "high_contrast", "high_contrast", "dark"},
		{"default", "dark", "obsidian", "default", "dark"},
		{"default", "light", "light", "default", "light"},
		{"default", "auto", "auto", "default", "auto"},
	}
	for _, tc := range themeCases {
		gotWire := configThemeToWire(tc.mode, tc.polarity)
		if gotWire != tc.wireTheme {
			t.Errorf("configThemeToWire(%q, %q) = %q, want %q", tc.mode, tc.polarity, gotWire, tc.wireTheme)
		}
		m, p := wireThemeToConfig(gotWire)
		if m != tc.backMode || p != tc.backPolarity {
			t.Errorf("wireThemeToConfig(%q) = (%q,%q), want (%q,%q)", gotWire, m, p, tc.backMode, tc.backPolarity)
		}
	}
	if m, p := wireThemeToConfig("unknown"); m != "default" || p != "auto" {
		t.Fatalf("unexpected fallback wireThemeToConfig: %q %q", m, p)
	}

	cfg := config.Default().Normalized()
	cfg.Language = "ru"
	cfg.DisplayCurrency = "EUR"
	cfg.DisplayPriceBasis = "ppp"
	cfg.MeasurementUnits = "imperial"
	cfg.ColorMode = "high_contrast"
	cfg.ColorPolarity = "dark"
	cfg.ContentFilter = "mild"
	cfg.LeaveOutFrighteningScenes = true
	cfg.PauseAndReflect = true
	cfg.HideDecisionCardsAuto = true
	cfg.DefaultPlaySpeed = 3
	cfg.BreakReminderMinutes = 45
	cfg.FontScale = 115
	cfg.TutorialCompleted = true
	cfg.TutorialHintsEnabled = false
	cfg.AudioEnabled = false
	cfg.MasterVolume = 50
	cfg.MusicVolume = 40
	cfg.SFXVolume = 60
	cfg.AutoInvestMode = "balanced"
	cfg.AutoInvestBasis = "surplus"
	cfg.AutoInvestPct = 20
	cfg.AutoInvestReserveMonths = 6
	cfg.DefaultCadence = "monthly"
	cfg.StorytellerPreset = "dramatic"
	cfg.DefaultBirthRegion = "europe"
	cfg.ProMarketsMode = true
	cfg.AutopilotDefault = true
	cfg.AutopilotPreset = "cautious"
	cfg.AutopilotMilestoneMode = "custom"
	cfg.AutopilotMilestones.MarriageOrProposal = true
	cfg.PronounPolicy = "they_them"

	wp := configToWirePrefs(cfg)
	var dst config.Config
	applyWirePrefsToConfig(nil, wp)
	applyWirePrefsToConfig(&dst, wp)
	if dst.Language != "ru" || dst.DisplayCurrency != "eur" || dst.FontScale != 115 ||
		dst.ColorMode != "high_contrast" || !dst.ProMarketsMode || !dst.AutopilotDefault ||
		dst.AutopilotMilestoneMode != "custom" || !dst.AutopilotMilestones.MarriageOrProposal ||
		dst.PronounPolicy != "current" {
		t.Fatalf("applyWirePrefsToConfig lost fields: %+v", dst)
	}
}

func TestReorderFlagsFirstAndRunBatchAndBioAtomic(t *testing.T) {
	t.Parallel()

	reordered := reorderFlagsFirst([]string{"pos1", "--json", "--out", "/tmp/x", "--", "--literal"}, map[string]bool{"out": true})
	want := []string{"--json", "--out", "/tmp/x", "pos1", "--literal"}
	if strings.Join(reordered, "|") != strings.Join(want, "|") {
		t.Fatalf("reorderFlagsFirst got %v, want %v", reordered, want)
	}

	var out bytes.Buffer
	if code := runBatch(100, 2, 6, kernel.CadenceMonthly, &out); code != 0 {
		t.Fatalf("runBatch failed with code %d: %s", code, out.String())
	}
	if !strings.Contains(out.String(), "batch_summary") && !strings.Contains(out.String(), "Batch") && out.Len() == 0 {
		t.Fatalf("unexpected runBatch output: %s", out.String())
	}

	bioPath := filepath.Join(t.TempDir(), "nested", "bio.md")
	if _, err := writeBiographyAtomic(bioPath, "bio.md", []byte("# Test Life\n")); err != nil {
		t.Fatalf("writeBiographyAtomic: %v", err)
	}
	if _, err := writeBiographyAtomic(bioPath, "bio.md", []byte("# Updated\n")); err != nil {
		t.Fatalf("writeBiographyAtomic overwrite: %v", err)
	}

	// Smoke check applyWirePrefsToConfig with empty wire prefs (no-op safety).
	base := config.Default()
	applyWirePrefsToConfig(&base, wire.SessionPrefsDTO{})
	if base.Language == "" {
		t.Fatal("empty wire prefs should not wipe language")
	}
}
