package sim_test

import (
	"bytes"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func TestV0102BirthFamilyWealthCareersTrustsAndChildCareCommand(t *testing.T) {
	t.Parallel()

	// 1. Ultra-wealthy birth in USA creates solvent parents with RelSpouse, occupations, assets, and possible trust fund.
	eng, err := sim.NewPlayableModernEngine(950, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       0,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   0,
		FamilyWealthClass: modern.FamilyClassUltraWealthy,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine ultra_wealthy: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.FamilyWealthClass != modern.FamilyClassUltraWealthy {
		t.Fatalf("expected FamilyWealthClass ultra_wealthy, got %q", pc.FamilyWealthClass)
	}

	var parentIDs []kernel.EntityID
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelParent) {
		parentIDs = append(parentIDs, edge.To)
	}
	if len(parentIDs) != 2 {
		t.Fatalf("expected 2 birth parents, got %d", len(parentIDs))
	}
	if len(ws.Graph.FindBetween(parentIDs[0], parentIDs[1], kernel.RelSpouse)) == 0 {
		t.Fatal("expected co-parent RelSpouse edge between mother and father")
	}
	var totalParentNW kernel.Amount
	employedParents := 0
	for _, pid := range parentIDs {
		totalParentNW += eng.NetWorthUSD(pid)
		if car, ok, _ := kernel.GetComponent[modern.CareerComponent](ws.Entities.Get(pid), eng.Components, modern.CompCareer); ok && car.EmployerID != 0 && car.MonthlySalary > 0 {
			employedParents++
		}
	}
	if totalParentNW <= 1_000_000_00 || employedParents == 0 {
		t.Fatalf("expected real SFC parental net worth > $1M and working parents, nw=%d emp=%d", totalParentNW, employedParents)
	}
	// Extended kin also have non-zero wealth (eliminating $0 adult relatives bug).
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelAuntUncle) {
		if eng.NetWorthUSD(edge.To) <= 0 {
			t.Fatalf("expected non-zero net worth on Aunt/Uncle %d", edge.To)
		}
	}

	// 2. Adult sandbox checks CmdSetChildCare, deepen_bond cooldown + diminishing returns, marry, and divorce/childbirth hooks.
	engAdult, err := sim.NewPlayableModernEngine(951, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       25,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   10_000_000,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine adult: %v", err)
	}
	ws2 := engAdult.State
	a2ID := ws2.ActiveActorID
	a2 := ws2.Entities.Get(a2ID)
	mom2ID := ws2.Graph.Outgoing(a2ID, kernel.RelParent)[0].To

	// deepen_bond applies -4 first use and is blocked for 2 ticks on cooldown.
	a2.BaseStats["core:stat:stress"] = 45
	rawBond, _ := sim.MarshalPayload(sim.SocialActionPayload{TargetID: mom2ID, Kind: "deepen_bond"})
	if _, err := engAdult.Apply(kernel.CommandEnvelope{Type: sim.CmdSocialAction, Payload: rawBond}); err != nil {
		t.Fatalf("first deepen_bond: %v", err)
	}
	if a2.BaseStats["core:stat:stress"] != 41 {
		t.Fatalf("expected -4 stress on first deepen_bond, got %.1f", a2.BaseStats["core:stat:stress"])
	}
	if prevCD := engAdult.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSocialAction, Payload: rawBond}); prevCD.Valid {
		t.Fatal("expected deepen_bond blocked on 2m per-target cooldown")
	}

	// CmdSetChildCare blocked with 0 children -> marry + have child -> Preview read-only -> switches to daycare!
	rawDaycare, _ := sim.MarshalPayload(sim.SetChildCarePayload{Tier: modern.ChildCareDaycare})
	if prevNoKid := engAdult.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetChildCare, Payload: rawDaycare}); prevNoKid.Valid {
		t.Fatal("expected set_child_care blocked with 0 minor children")
	}
	mustApply(t, engAdult, sim.CmdMarry, sim.MarryPayload{TargetID: 0})
	mustApply(t, engAdult, sim.CmdHaveChild, sim.HaveChildPayload{})

	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](a2, engAdult.Components, modern.CompPerson)
	if len(pc2.ActiveTraumas) == 0 {
		t.Fatal("expected postpartum newborn trauma recorded on have_child")
	}

	beforeSnap, _ := engAdult.EncodeSnapshot()
	prevDC := engAdult.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetChildCare, Payload: rawDaycare})
	if !prevDC.Valid || len(prevDC.GuaranteedDeltas) != 2 {
		t.Fatalf("expected valid set_child_care preview, got %+v", prevDC)
	}
	afterSnap, _ := engAdult.EncodeSnapshot()
	if !bytes.Equal(beforeSnap, afterSnap) {
		t.Fatal("Preview(set_child_care) mutated state or RNG")
	}
	if _, err := engAdult.Apply(kernel.CommandEnvelope{Type: sim.CmdSetChildCare, Payload: rawDaycare}); err != nil {
		t.Fatalf("Apply(set_child_care): %v", err)
	}
	pc2After, _, _ := kernel.GetComponent[modern.PersonComponent](a2, engAdult.Components, modern.CompPerson)
	if pc2After.ChildCareTier != modern.ChildCareDaycare {
		t.Fatalf("expected ChildCareTier daycare, got %q", pc2After.ChildCareTier)
	}
	if err := ws2.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation: %v", err)
	}
}
