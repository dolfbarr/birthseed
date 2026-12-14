package sim_test

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestTechWavesAndBiotechLongevityIntegration(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1808, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     50_000_000, // $500K
		StartingEducation:   82,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Before first tick, QueryTechWaves gracefully handles missing pool.
	rows0, _ := eng.QueryTechWaves("en")
	if len(rows0) != 0 {
		t.Fatalf("expected 0 waves before first tick initializes pool, got %d", len(rows0))
	}

	// Step 1 tick to initialize TechWaves pool.
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick 1: %v", err)
	}
	enWaves, _ := eng.QueryTechWaves("en")
	ruWaves, _ := eng.QueryTechWaves("ru")
	if len(enWaves) != 4 || len(ruWaves) != 4 {
		t.Fatalf("expected 4 tech waves in EN/RU, got %d / %d", len(enWaves), len(ruWaves))
	}
	if enWaves[0].Name == ruWaves[0].Name {
		t.Fatalf("expected distinct EN vs RU localized wave names, got %q", enWaves[0].Name)
	}

	// Before biotech_longevity wave unlocks (2036+ / Tick 120+), CmdBiotechTherapy must be gated by prereq.
	if prePrev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBiotechTherapy}); prePrev.Valid || prePrev.Status != wire.ActionStatusPrereq {
		t.Fatalf("expected biotech therapy gated before biotech_longevity wave unlock, got %+v", prePrev)
	}

	// Verify insufficient funds rejects Plan cleanly once biotech wave has emerged.
	poorEng, err := sim.NewPlayableModernEngine(1809, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     18,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 50_000, // $500
	})
	if err != nil {
		t.Fatalf("poor NewPlayableModernEngine: %v", err)
	}
	// Advance 180 ticks (15 years) on both engines so AI, Clean Energy, and Biotech Longevity waves progress cleanly.
	for i := 0; i < 180; i++ {
		for _, curEng := range []*sim.Engine{eng, poorEng} {
			for len(curEng.State.PendingInterrupts) > 0 {
				intr := curEng.State.PendingInterrupts[0]
				r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
				_, _ = curEng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
			}
			if _, err := curEng.StepOneTick(); err != nil {
				t.Fatalf("StepOneTick %d: %v", i, err)
			}
		}
	}
	if prev := poorEng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBiotechTherapy}); prev.Valid {
		t.Fatal("expected insufficient funds to fail biotech therapy Plan after wave unlock")
	}

	finalWaves, globalLongevity := eng.QueryTechWaves("en")
	if globalLongevity <= 0 {
		t.Fatalf("expected biotech longevity wave to unlock global longevity bonus after 15y, got %.2f (%+v)", globalLongevity, finalWaves)
	}

	// Fund any living-cost drift across 15y before running all 5 sessions (5 x 4y = +20y cap).
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	if actor == nil || !actor.Alive {
		t.Fatalf("expected actor alive after 180 ticks")
	}
	_ = eng.State.Ledger.Transfer(eng.State.Clock.Tick, eng.CapPoolID, actor.ID, kernel.ReserveCurrency, 40_000_000, "test:fund_biotech", true)

	for i := 0; i < 5; i++ {
		prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBiotechTherapy})
		if !prev.Valid || len(prev.GuaranteedDeltas) != 2 {
			t.Fatalf("session %d: expected valid preview with 2 deltas, got %+v", i, prev)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBiotechTherapy}); err != nil {
			t.Fatalf("session %d apply failed: %v", i, err)
		}
	}
	// 6th session must fail Plan due to +20y cap.
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBiotechTherapy}); prev.Valid {
		t.Fatal("expected 6th biotech therapy session to fail at +20y cap")
	}

	// Verify ModifierStack provenance on core:stat:health.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.BioAgeOffsetYears != 20.0 {
		t.Fatalf("expected BioAgeOffsetYears == 20, got %.1f", pc.BioAgeOffsetYears)
	}
	_, breakdown := eng.State.Modifiers.InspectStat([]kernel.EntityID{actor.ID}, "core:stat:health", actor.BaseStats["core:stat:health"], 0, 100, true)
	foundMod := false
	for _, b := range breakdown {
		if b.Source.Key == "modern.mod.biotech_longevity" {
			foundMod = true
			if b.Value != 10.0 {
				t.Fatalf("expected +10 health modifier at +20y bio offset, got %.2f", b.Value)
			}
		}
	}
	if !foundMod {
		t.Fatalf("expected modern.mod.biotech_longevity modifier on actor, got %+v", breakdown)
	}
	for _, entry := range eng.State.Chronicle {
		for _, lang := range []string{"en", "ru"} {
			if txt := eng.RenderTextRef(lang, entry.Text); strings.Contains(txt, "{{") || strings.Contains(txt, "modern.") {
				t.Fatalf("unresolved techwaves chronicle TextRef (%s): %q", lang, txt)
			}
		}
	}
}
