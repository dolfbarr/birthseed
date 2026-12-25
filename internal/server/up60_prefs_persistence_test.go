package server_test

import (
	"context"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim/wire"
)

func TestUP60SettingsPersistAcrossFreshServerInstances(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	ctx := context.Background()

	// 1. Fresh server instance 1: update lang, theme, currency, units, gameplay prefs & autopilot milestones.
	srv1, err := server.New(ctx, server.Config{
		DataDir:     dir,
		Seed:        224060,
		Cadence:     kernel.CadenceQuarterly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("server.New(1): %v", err)
	}
	leaveFright := true
	pauseRef := true
	hideAuto := true
	tutHints := true
	proMkt := true
	apDef := true
	setResp := rpcCall(t, srv1, "session.set_prefs", wire.SessionPrefsDTO{
		Lang:                      "ru",
		Theme:                     "obsidian",
		DisplayCurrency:           "eur",
		DisplayPriceBasis:         "real_2026",
		Units:                     "imperial",
		ContentFilter:             "classroom",
		LeaveOutFrighteningScenes: &leaveFright,
		PauseAndReflect:           &pauseRef,
		HideDecisionCardsAuto:     &hideAuto,
		DefaultPlaySpeed:          4,
		BreakReminderMinutes:      60,
		FontScale:                 115,
		TutorialHintsEnabled:      &tutHints,
		DefaultCadence:            "12m",
		StorytellerPreset:         "intense",
		DefaultBirthRegion:        "europe",
		ProMarketsMode:            &proMkt,
		AutopilotDefault:          &apDef,
		AutopilotPreset:           "ambitious",
		AutopilotMilestones: &wire.AutopilotMilestonesDTO{
			MarriageOrProposal:      false,
			ChildBirthOrAdoption:    true,
			UniversityGraduation:    true,
			LayoffOrTermination:     false,
			ArrestIndictmentAudit:   true,
			InternationalRelocation: false,
			ChronicIllnessOrCrisis:  true,
			DeathOrHeirSelection:    true,
		},
		PronounPolicy: "historical",
	})
	if setResp.Error != nil {
		t.Fatalf("session.set_prefs error: %+v", setResp.Error)
	}
	if err := srv1.Close(); err != nil {
		t.Fatalf("srv1.Close: %v", err)
	}

	// 2. Fresh server instance 2 on the exact same DataDir -> must load ALL saved settings before first request!
	srv2, err := server.New(ctx, server.Config{
		DataDir:     dir,
		Seed:        224060,
		Cadence:     kernel.CadenceQuarterly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("server.New(2): %v", err)
	}
	defer func() { _ = srv2.Close() }()

	helloResp := rpcCall(t, srv2, "session.hello", nil)
	if helloResp.Error != nil {
		t.Fatalf("session.hello(2): %+v", helloResp.Error)
	}
	hello := helloResp.Result.(wire.SessionHelloDTO)
	p := hello.Prefs
	if p.Lang != "ru" || p.Theme != "obsidian" || p.DisplayCurrency != "eur" || p.DisplayPriceBasis != "real_2026" ||
		p.Units != "imperial" || p.ContentFilter != "classroom" || p.DefaultPlaySpeed != 4 || p.BreakReminderMinutes != 60 ||
		p.FontScale != 115 || p.DefaultCadence != "12m" || p.StorytellerPreset != "intense" ||
		p.DefaultBirthRegion != "europe" || p.AutopilotPreset != "ambitious" || p.PronounPolicy != "historical" {
		t.Fatalf("UP-60: persisted prefs mismatch across restart: %+v", p)
	}
	if p.LeaveOutFrighteningScenes == nil || !*p.LeaveOutFrighteningScenes ||
		p.PauseAndReflect == nil || !*p.PauseAndReflect ||
		p.HideDecisionCardsAuto == nil || !*p.HideDecisionCardsAuto ||
		p.TutorialHintsEnabled == nil || !*p.TutorialHintsEnabled ||
		p.ProMarketsMode == nil || !*p.ProMarketsMode ||
		p.AutopilotDefault == nil || !*p.AutopilotDefault {
		t.Fatalf("UP-60: persisted boolean prefs mismatch across restart: %+v", p)
	}
	if p.AutopilotMilestones == nil || p.AutopilotMilestones.MarriageOrProposal || !p.AutopilotMilestones.UniversityGraduation || p.AutopilotMilestones.LayoffOrTermination {
		t.Fatalf("UP-60: persisted autopilot milestones mismatch: %+v", p.AutopilotMilestones)
	}

	// Verify live engine on instance 2 already has persisted engine settings applied!
	eng2 := srv2.Engine()
	if eng2.DisplayCurrency() != "eur" || eng2.MeasurementUnits() != "imperial" ||
		eng2.ContentFilter() != "classroom" || !eng2.LeaveOutFrightening() ||
		!eng2.PauseAndReflect() || eng2.State.Clock.Cadence != kernel.CadenceYearly {
		t.Fatalf("UP-60: live engine did not apply persisted prefs on restart: ccy=%s units=%s cf=%s fright=%v reflect=%v cad=%v",
			eng2.DisplayCurrency(), eng2.MeasurementUnits(), eng2.ContentFilter(),
			eng2.LeaveOutFrightening(), eng2.PauseAndReflect(), eng2.State.Clock.Cadence)
	}

	// 3. UP-12: Verify sim.step_until_boundary returns human-readable localized PausedReason (never raw snake_case).
	eng2.State.PendingInterrupts = nil
	stepResp := rpcCall(t, srv2, "sim.step_until_boundary", map[string]any{"max_ticks": 1})
	if stepResp.Error != nil {
		t.Fatalf("sim.step_until_boundary: %+v", stepResp.Error)
	}
	delta := stepResp.Result.(wire.TickDeltaDTO)
	if delta.PausedReason == "" || strings.Contains(delta.PausedReason, "cap_reached") || strings.Contains(delta.PausedReason, "milestone_age_") || strings.Contains(delta.PausedReason, "vital_guardrail") {
		t.Fatalf("UP-12: expected localized Russian PausedReason, got %q", delta.PausedReason)
	}
}
