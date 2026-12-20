package packs_test

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/packs"
)

func TestScenarioPackCheckValidationErrors(t *testing.T) {
	t.Parallel()

	base, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	if len(base.ScenarioList()) < 4 {
		t.Fatalf("expected >= 4 embedded scenarios, got %d", len(base.ScenarioList()))
	}

	b := base.Clone()
	b.Scenarios["bad_scenario"] = modern.ScenarioDef{
		ID:         "bad_scenario",
		TitleKey:   "missing.title",
		SummaryKey: "missing.summary",
		Difficulty: "impossible",
		Category:   "mars",
		Start: modern.ScenarioStartSpec{
			CountryISO3:       "ZZZ",
			CitizenshipISO3:   "YYY",
			CityDefID:         "modern:city:atlantis",
			StartingAge:       99,
			StartingCashUSD:   -100,
			QuickStartPreset:  "bad_qs",
			InitialMacroShock: "alien",
			StorytellerPreset: "hyper",
		},
		Objectives: []modern.ScenarioObjectiveDef{
			{ID: "", LabelKey: "missing.obj", Kind: "bad_kind", MedalTier: "diamond"},
			{ID: "dup", LabelKey: "missing.obj", Kind: "bad_kind", MedalTier: "diamond"},
			{ID: "dup", LabelKey: "missing.obj", Kind: "net_worth_usd", MedalTier: "gold"},
		},
		FailRules: []modern.ScenarioFailRuleDef{
			{ID: "", LabelKey: "missing.fail", Kind: "bad_fail"},
			{ID: "f1", LabelKey: "missing.fail", Kind: "bad_fail"},
			{ID: "f1", LabelKey: "missing.fail", Kind: "bankruptcy"},
		},
	}
	b.Scenarios[""] = modern.ScenarioDef{ID: ""}

	err = packs.Check(b)
	if err == nil {
		t.Fatal("expected Check to fail for invalid scenario definitions")
	}
	for _, want := range []string{
		"scenario missing id",
		"invalid difficulty",
		"invalid category",
		"out of [0,80]",
		"starting_cash_usd",
		"invalid quick_start_preset",
		"invalid initial_macro_shock",
		"invalid storyteller_preset",
		"duplicate objective id",
		"must define at least 1 required objective",
		"duplicate fail_rule id",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("expected error containing %q, got:\n%v", want, err)
		}
	}

	// Verify CheckWithWorldData catches invalid scenario ISO3/city references.
	snap := buildValidSyncSnapshotForPackTest(base)
	bSync := base.Clone()
	bSync.Scenarios["bad_geo"] = modern.ScenarioDef{
		ID:         "bad_geo",
		TitleKey:   "modern.scenario.refugee_to_founder.title",
		SummaryKey: "modern.scenario.refugee_to_founder.summary",
		Difficulty: modern.ScenarioDiffStandard,
		Category:   modern.ScenarioCatMigration,
		Start: modern.ScenarioStartSpec{
			CountryISO3:     "USA",
			CitizenshipISO3: "ZZZ",
			CityDefID:       "modern:city:berlin",
		},
		Objectives: []modern.ScenarioObjectiveDef{
			{ID: "o1", LabelKey: "modern.scenario.refugee_to_founder.obj_citizenship", Kind: modern.ScenarioObjNetWorthUSD, Required: true},
		},
	}
	err = packs.CheckWithWorldData(bSync, snap)
	if err == nil || !strings.Contains(err.Error(), "not found in 186-country dataset") || !strings.Contains(err.Error(), "belongs to") {
		t.Fatalf("expected sync country/city mismatch error, got: %v", err)
	}
}
