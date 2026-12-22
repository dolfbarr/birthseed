package business

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2130CasinoRevModTaxAndAuditSFC(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(21303, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
	ws.Clock.Tick = 24
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Transfer(0, hhPool.ID, biz.ID, "usd", 2_000_000, "test:biz_seed", true)

	fc := modern.FirmComponent{
		Currency:  "usd",
		Archetype: modern.BizArchetypeCasino,
		CasinoCompliance: &modern.CasinoComplianceState{
			LicenseActive:   true,
			ComplianceScore: 60.0,
		},
	}

	// Suspended casino earns zero revenue multiplier.
	fc.CasinoCompliance.SuspendedUntilTick = 30
	if m := applyV2130CasinoRevMod(ws, &fc, modern.BizArchetypeCasino, 1.2); m != 0.0 {
		t.Fatalf("expected 0 revMult while suspended, got %v", m)
	}
	fc.CasinoCompliance.SuspendedUntilTick = 0
	if m := applyV2130CasinoRevMod(ws, &fc, modern.BizArchetypeCasino, 1.2); m <= 0 || m > 1.45 {
		t.Fatalf("unexpected active casino revMult: %v", m)
	}
	if m := applyV2130CasinoRevMod(ws, &fc, modern.BizArchetypeStandard, 1.25); m != 1.25 {
		t.Fatalf("non-casino revMult should be untouched, got %v", m)
	}

	cc := modern.CountryComponent{ISO3: "USA", Currency: "usd", HouseholdPoolID: hhPool.ID, TreasuryID: treasury.ID}
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// Monthly 5% gaming tax paid to Treasury with zero SFC leak.
	taxPaid := tickCasinoComplianceMonthly(ctx, ws, biz.ID, &fc, modern.BizArchetypeCasino, cc, 1_000_000, 400_000, actor.ID)
	if taxPaid != 50_000 {
		t.Fatalf("expected 5%% gaming tax = 50000, got %d", taxPaid)
	}
	if ws.Ledger.Balance(treasury.ID, "usd") != 50_000 {
		t.Fatalf("expected treasury balance 50000, got %d", ws.Ledger.Balance(treasury.ID, "usd"))
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error: %v", err)
	}

	// Trigger deterministic audit over ticks and verify Choices[0] is free/unblocked.
	gotAudit := false
	for tick := kernel.Tick(25); tick < 150 && !gotAudit; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		fc.CasinoCompliance.LastAuditTick = 0
		tickCasinoComplianceMonthly(ctx, ws, biz.ID, &fc, modern.BizArchetypeCasino, cc, 1_000_000, 400_000, actor.ID)
		if len(ws.PendingInterrupts) > 0 && ws.PendingInterrupts[0].StoryletID == modern.StoryletCasinoAudit {
			gotAudit = true
			if len(ws.PendingInterrupts[0].Choices) < 2 || ws.PendingInterrupts[0].Choices[0].ID != "cooperate_remediate" {
				t.Fatalf("expected Choices[0] free/unblocked for casino audit, got %+v", ws.PendingInterrupts[0].Choices)
			}
		}
	}
	if !gotAudit {
		t.Fatal("expected deterministic casino compliance audit interrupt within 125 ticks")
	}
}
