package sim_test

import (
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func TestPoliticsLobbyingCapitalControlsAndElectionsIntegration(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1707, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     25_000_000,
		StartingEducation:   80,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Boost actor reputation and start a business so lobbying odds are high.
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	actor.BaseStats["core:stat:reputation"] = 85
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 3_000_000})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})

	// Reject unknown lobby target.
	rawBad, _ := sim.MarshalPayload(sim.LobbyPolicyPayload{Target: "invalid_target"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLobbyPolicy, Payload: rawBad}); prev.Valid {
		t.Fatal("expected invalid lobby target to fail Plan")
	}

	// Set non-zero capital controls on DEU to exercise ease_controls & relocation surcharge.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	deuEnt := eng.State.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](deuEnt, eng.Components, modern.CompCountry)
	cc.CapitalControlRate = 0.10
	_ = kernel.SetComponent(deuEnt, eng.Components, modern.CompCountry, cc)

	// Run all 3 lobbying targets across ticks to exercise both success and failure branches deterministically.
	for _, target := range []string{sim.LobbyTargetTaxRelief, sim.LobbyTargetEaseControls, sim.LobbyTargetProMarketTilt} {
		raw, _ := sim.MarshalPayload(sim.LobbyPolicyPayload{Target: target, BudgetLocal: 2_500_000})
		prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLobbyPolicy, Payload: raw})
		if !prev.Valid || prev.Odds == nil || prev.Odds.Deterministic || len(prev.Odds.Factors) != 3 {
			t.Fatalf("expected stochastic 3-factor lobby preview for %s, got %+v", target, prev)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdLobbyPolicy, Payload: raw}); err != nil {
			t.Fatalf("lobby %s failed: %v", target, err)
		}
		_, _ = eng.StepOneTick()
	}

	// Verify relocation preview includes capital control surcharge when crossing border out of DEU.
	for _, cityID := range eng.State.Entities.ByKind(kernel.KindCity) {
		if eng.State.Entities.Get(cityID).DefID == "modern:city:nyc" {
			// Ensure positive CapitalControlRate before previewing relocation.
			ccNow, _, _ := kernel.GetComponent[modern.CountryComponent](deuEnt, eng.Components, modern.CompCountry)
			ccNow.CapitalControlRate = 0.08
			_ = kernel.SetComponent(deuEnt, eng.Components, modern.CompCountry, ccNow)
			grantTestWorkVisas(t, eng, "USA")
			rawReloc, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: cityID})
			prevReloc := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawReloc})
			if !prevReloc.Valid || len(prevReloc.GuaranteedDeltas) < 2 {
				t.Fatalf("expected exit_tax/capital-control delta on cross-border relocate, got %+v", prevReloc)
			}
			break
		}
	}

	// Step 50 months to fire full staggered election cycles across all 6 economies, checking EN/RU TextRefs.
	for i := 0; i < 50; i++ {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", i, err)
		}
	}
	w := eng.QueryWorld("ru")
	if len(w.Countries) < 6 || w.Countries[0].CoalitionText == "" || w.Countries[0].NextElectionTick == 0 {
		t.Fatalf("expected populated political fields in WorldView, got %+v", w.Countries[0])
	}
	for _, entry := range eng.State.Chronicle {
		for _, lang := range []string{"en", "ru"} {
			if txt := eng.RenderTextRef(lang, entry.Text); strings.Contains(txt, "{{") {
				t.Fatalf("unresolved politics chronicle TextRef (%s): %q", lang, txt)
			}
		}
	}
}
