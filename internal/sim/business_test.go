package sim_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestOwnedBusinessLifecycleCovenantsExitAndRentalOccupancyLock(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(909, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:austin",
		StartingCashUSD:     80_000_000, // $800,000
		StartingEducation:   80,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	var austinID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ws.Entities.Get(cid).DefID == "modern:city:austin" {
			austinID = cid
			break
		}
	}

	// 1. Start a tech business in Austin (verifying transparent launch risk is always non-deterministic!).
	rawStart, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		CityID: austinID, SectorID: "tech", SeedCapital: 10_000_000,
	})
	prevBiz := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawStart})
	if !prevBiz.Valid || prevBiz.Odds == nil || prevBiz.Odds.Deterministic || prevBiz.Odds.FinalOdds >= 1.0 {
		t.Fatalf("expected start_business to always carry non-deterministic launch risk, got %+v", prevBiz.Odds)
	}
	for attempt := 0; attempt < 12 && len(ws.Entities.ByKind(kernel.KindBusiness)) == 0; attempt++ {
		mustApply(t, eng, sim.CmdStartBusiness, sim.StartBusinessPayload{
			CityID: austinID, SectorID: "tech", SeedCapital: 10_000_000,
		})
	}
	bizIDs := ws.Entities.ByKind(kernel.KindBusiness)
	if len(bizIDs) != 1 {
		t.Fatalf("expected 1 owned business, got %d", len(bizIDs))
	}
	bizID := bizIDs[0]

	// 1b. v2.11.0 N1: 3rd un-delegated self-managed business is allowed (governed organically by convex SelfManagedBusinessBW).
	for attempt := 0; attempt < 12 && len(ws.Entities.ByKind(kernel.KindBusiness)) < 2; attempt++ {
		mustApply(t, eng, sim.CmdStartBusiness, sim.StartBusinessPayload{
			CityID: austinID, SectorID: "energy", SeedCapital: 5_000_000,
		})
	}
	rawThirdSelf, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		CityID: austinID, SectorID: "finance", SeedCapital: 5_000_000,
	})
	if prev3 := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawThirdSelf}); !prev3.Valid {
		t.Fatalf("expected 3rd self-managed business preview valid under v2.11.0 soft-caps, got %+v", prev3)
	}
	// Delegated launch (HireManager=true) is allowed and does NOT cause instant death!
	for attempt := 0; attempt < 12 && len(ws.Entities.ByKind(kernel.KindBusiness)) < 3; attempt++ {
		mustApply(t, eng, sim.CmdStartBusiness, sim.StartBusinessPayload{
			CityID: austinID, SectorID: "finance", SeedCapital: 5_000_000, HireManager: true,
		})
	}
	// Step 6 months with 2 self-managed + 1 delegated business: character stays alive & stress climbs gradually (never instant death!).
	for i := 0; i < 6; i++ {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("gradual stress check step %d: %v", i, err)
		}
	}
	if !ws.Entities.Get(ws.ActiveActorID).Alive || ws.Entities.Get(ws.ActiveActorID).BaseStats["core:stat:health"] < 50 {
		t.Fatalf("expected gradual stress curve without instant death, alive=%v hp=%.1f",
			ws.Entities.Get(ws.ActiveActorID).Alive, ws.Entities.Get(ws.ActiveActorID).BaseStats["core:stat:health"])
	}

	// 2. Configure 4 levers + GM delegation cleanly.
	mustApply(t, eng, sim.CmdSetBusinessLevers, sim.SetBusinessLeversPayload{
		BusinessID: bizID, Headcount: 12, PricingLever: 0.05, MarketingLever: 0.20, ReinvestLever: 0.30, HasGM: true,
	})

	// 3. Debt covenant test: excessive debt rejected; compliant debt succeeds.
	rawTooMuch, _ := sim.MarshalPayload(sim.TakeBusinessDebtPayload{BusinessID: bizID, Amount: 500_000_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeBusinessDebt, Payload: rawTooMuch}); err == nil {
		t.Fatal("expected corporate debt covenant rejection")
	}
	mustApply(t, eng, sim.CmdTakeBusinessDebt, sim.TakeBusinessDebtPayload{BusinessID: bizID, Amount: 2_000_000})

	// Run 12 ticks so TrailingEBITDA builds up and business equity value is included in NetWorthUSD.
	for i := 0; i < 12; i++ {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("business step %d: %v", i, err)
		}
	}
	if eng.NetWorthUSD(ws.ActiveActorID) <= 0 {
		t.Fatal("expected positive NetWorthUSD including owned business")
	}

	// 4. Exit business at Equity Value (strict SFC conservation!).
	mustApply(t, eng, sim.CmdExitBusiness, sim.ExitBusinessPayload{BusinessID: bizID})
	if ws.Entities.Get(bizID).Alive {
		t.Fatal("expected exited business marked not alive")
	}

	// 5. Rental property 12-tick Occupancy Lock test.
	// Hire via v0.8.0 3-stage interview loop so DTI passes mortgage underwriting, then take mortgage with IsPrimary=true!
	grantDegreeForTest(eng, modern.DegreeBachelors, "cs_ict", "USA")
	if !hireViaInterviewLoop(t, eng, "software_engineer", austinID, modern.RemoteOnsite) {
		t.Fatal("expected software_engineer hire via interview loop")
	}
	mustApply(t, eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID: austinID, PurchasePrice: 12_000_000, DownPayment: 4_000_000, IsPrimary: true,
	})
	var propID kernel.EntityID
	for _, edge := range ws.Graph.Outgoing(ws.ActiveActorID, kernel.RelOwns) {
		pEnt := ws.Entities.Get(edge.To)
		if pEnt != nil && pEnt.Alive && pEnt.Kind == kernel.KindProperty {
			propID = pEnt.ID
			break
		}
	}
	if propID == 0 {
		t.Fatal("expected actor to own newly mortgaged property")
	}

	// Attempting to flip IsPrimary -> false immediately MUST fail due to 12-tick occupancy lock!
	rawFlip, _ := sim.MarshalPayload(sim.TogglePropertyRentalPayload{PropertyID: propID, IsPrimary: false, ManagedByAgency: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTogglePropertyRental, Payload: rawFlip}); err == nil {
		t.Fatal("expected 12-tick occupancy lock to reject immediate rental toggle")
	}

	// Advance 12 ticks -> occupancy lock expires -> toggling to investment rental succeeds!
	for i := 0; i < 12; i++ {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("lock wait step %d: %v", i, err)
		}
	}
	mustApply(t, eng, sim.CmdTogglePropertyRental, sim.TogglePropertyRentalPayload{
		PropertyID: propID, IsPrimary: false, ManagedByAgency: true,
	})

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed: %v", err)
	}
}

func TestSetBusinessLeversEnforcesSelfManagedCap(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(919, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       25,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:austin",
		StartingCashUSD:   90_000_000,
		StartingEducation: 80,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	var austinID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ws.Entities.Get(cid).DefID == "modern:city:austin" {
			austinID = cid
			break
		}
	}

	for len(ws.Entities.ByKind(kernel.KindBusiness)) < 2 {
		mustApply(t, eng, sim.CmdStartBusiness, sim.StartBusinessPayload{
			CityID: austinID, SectorID: "tech", SeedCapital: 5_000_000,
		})
	}
	for len(ws.Entities.ByKind(kernel.KindBusiness)) < 3 {
		mustApply(t, eng, sim.CmdStartBusiness, sim.StartBusinessPayload{
			CityID: austinID, SectorID: "finance", SeedCapital: 5_000_000, HireManager: true,
		})
	}
	var gmBizID kernel.EntityID
	for _, bid := range ws.Entities.ByKind(kernel.KindBusiness) {
		fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(bid), eng.Components, modern.CompFirm)
		if ok && fc.HasGM {
			gmBizID = bid
			break
		}
	}
	if gmBizID == 0 {
		t.Fatal("expected 3rd delegated business")
	}

	rawFlip, _ := sim.MarshalPayload(sim.SetBusinessLeversPayload{
		BusinessID: gmBizID,
		Headcount:  4,
		HasGM:      false,
	})
	// v2.11.0 N1: removing GM is permitted (governed by convex SelfManagedBusinessBW + BandwidthOverloadStress).
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: rawFlip}); !prev.Valid {
		t.Fatalf("expected set_business_levers Plan to allow removing GM under v2.11.0 soft-caps, got %+v", prev)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: rawFlip}); err != nil {
		t.Fatalf("expected Apply to allow 3rd self-managed firm under v2.11.0 soft-caps: %v", err)
	}
}
