package household_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func TestTieredAuditHazardsAndRetainerBackgroundSettlement(t *testing.T) {
	t.Parallel()

	if got := household.AnnualAuditHazardForNetWorth(50_000_000); got != 0 {
		t.Fatalf("expected 0 hazard under $1M, got %v", got)
	}
	if got := household.AnnualAuditHazardForNetWorth(200_000_000); math.Abs(got-0.009) > 1e-6 {
		t.Fatalf("expected 0.009 hazard at $2M, got %v", got)
	}
	if got := household.AnnualAuditHazardForNetWorth(700_000_000); math.Abs(got-0.039) > 1e-6 {
		t.Fatalf("expected 0.039 hazard at $7M, got %v", got)
	}
	if got := household.AnnualAuditHazardForNetWorth(1_200_000_000); math.Abs(got-0.066) > 1e-6 {
		t.Fatalf("expected 0.066 hazard at $12M, got %v", got)
	}
	if monthly := household.MonthlyAuditHazardForNetWorth(1_200_000_000); monthly <= 0 || monthly >= 0.01 {
		t.Fatalf("expected realistic converted monthly audit prob, got %v", monthly)
	}

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(404, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cc := modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr.ID}
	_ = kernel.SetComponent(country, reg, modern.CompCountry, cc)

	// Non-active wealthy parent ($12M) MUST NEVER trigger audit or consume RNG.
	npc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = ws.Ledger.Mint(0, npc.ID, "usd", 1_200_000_000, "parent_wealth")
	npcPC := modern.PersonComponent{AgeYears: 50, ResidenceCountryID: country.ID}
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	for tick := kernel.Tick(1); tick <= 60; tick++ {
		ws.Clock.Tick = tick
		household.CheckCapitalVisibilityV0102(ctx, npc, &npcPC, cc)
	}
	if npcPC.AuditCount != 0 {
		t.Fatalf("expected 0 audits for non-active NPC parent, got %d", npcPC.AuditCount)
	}

	// Active actor with TaxRetainerActive resolves audit cleanly in background ($3,250 fee, -10 ComplianceRisk, +1 Stress, 0 modals).
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 20}})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 1_500_000_000, "seed")
	pc := modern.PersonComponent{
		AgeYears:           35,
		ResidenceCountryID: country.ID,
		ComplianceRisk:     25.0,
		TaxRetainerActive:  true,
	}
	for tick := kernel.Tick(1); tick <= 500 && pc.AuditCount == 0; tick++ {
		ws.Clock.Tick = tick
		household.CheckCapitalVisibilityV0102(ctx, actor, &pc, cc)
	}
	if pc.AuditCount == 0 || pc.ComplianceRisk >= 25.0 || len(ws.PendingInterrupts) != 0 || ws.Ledger.Balance(tr.ID, "usd") != 325_000 {
		t.Fatalf("expected retained audit settlement ($3,250 fee, reduced risk, 0 interrupts), count=%d risk=%.1f tr=%d intr=%d",
			pc.AuditCount, pc.ComplianceRisk, ws.Ledger.Balance(tr.ID, "usd"), len(ws.PendingInterrupts))
	}
}

func TestTaxVisibilityUnretainedAuditItemRetainerAndCooldown(t *testing.T) {
	t.Parallel()

	if got := household.MonthlyAuditHazardForNetWorth(50_000_000); got != 0.0 {
		t.Fatalf("expected 0 monthly hazard below $1M, got %v", got)
	}

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(505, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cc := modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr.ID}
	_ = kernel.SetComponent(country, reg, modern.CompCountry, cc)

	bus := kernel.NewEventBus()
	auditEvents := 0
	var lastAudit modern.TaxAuditPayload
	bus.Subscribe(modern.EventTaxAudit, func(_ *kernel.TickContext, e kernel.Event) error {
		if p, ok := e.Payload.(modern.TaxAuditPayload); ok {
			auditEvents++
			lastAudit = p
		}
		return nil
	})
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Early return: low net worth (< $1M) never audits.
	poor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 20}})
	ws.ActiveActorID = poor.ID
	poorPC := modern.PersonComponent{AgeYears: 30, ResidenceCountryID: country.ID}
	ws.Clock.Tick = 1
	household.CheckCapitalVisibilityV0102(ctx, poor, &poorPC, cc)
	if poorPC.AuditCount != 0 {
		t.Fatalf("expected 0 audits under $1M net worth, got %d", poorPC.AuditCount)
	}

	// Unretained wealthy actor ($15M): pays 0.25% audit fee ($37,500 = 3_750_000), gains stress, sets 24t cooldown, emits EventTaxAudit.
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 20}})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 1_500_000_000, "seed")
	pc := modern.PersonComponent{AgeYears: 35, ResidenceCountryID: country.ID, ComplianceRisk: 10.0}
	for tick := kernel.Tick(1); tick <= 500 && pc.AuditCount == 0; tick++ {
		ws.Clock.Tick = tick
		household.CheckCapitalVisibilityV0102(ctx, actor, &pc, cc)
		_ = bus.Drain(ctx)
	}
	if pc.AuditCount != 1 || ws.Ledger.Balance(tr.ID, "usd") != 3_750_000 || actor.BaseStats["core:stat:stress"] <= 20.0 ||
		auditEvents != 1 || lastAudit.PenaltyAmt != 3_750_000 || ws.StoryletCooldowns["tax_audit_notice"] != ws.Clock.Tick+24 {
		t.Fatalf("expected unretained 0.25%% audit settlement: count=%d tr=%d stress=%.2f events=%d penalty=%d cd=%d",
			pc.AuditCount, ws.Ledger.Balance(tr.ID, "usd"), actor.BaseStats["core:stat:stress"], auditEvents, lastAudit.PenaltyAmt, ws.StoryletCooldowns["tax_audit_notice"])
	}
	if len(ws.Chronicle) == 0 {
		t.Fatal("expected chronicle entry recorded for unretained tax audit")
	}

	// Cooldown blocks repeat audit on the very next tick.
	ws.Clock.Tick++
	household.CheckCapitalVisibilityV0102(ctx, actor, &pc, cc)
	if pc.AuditCount != 1 {
		t.Fatalf("expected cooldown to prevent immediate repeat audit, got count=%d", pc.AuditCount)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation after unretained audit: %v", err)
	}

	// Item-based retainer path (actorHasTaxRetainerItem): non-item + other item + tax_legal_retainer settles for $3,250 cleanly.
	ws2 := kernel.NewWorldState(606, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	tr2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	c2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cc2 := modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr2.ID}
	_ = kernel.SetComponent(c2, reg, modern.CompCountry, cc2)

	actor2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 20}})
	ws2.ActiveActorID = actor2.ID
	_ = ws2.Ledger.Mint(0, actor2.ID, "usd", 1_500_000_000, "seed")
	biz := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	car := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(car, reg, modern.CompItem, modern.ItemComponent{DefID: "commuter_car"})
	retItem := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(retItem, reg, modern.CompItem, modern.ItemComponent{DefID: "tax_legal_retainer"})
	ws2.Graph.Add(kernel.Relation{From: actor2.ID, To: biz.ID, Kind: kernel.RelOwns})
	ws2.Graph.Add(kernel.Relation{From: actor2.ID, To: car.ID, Kind: kernel.RelOwns})
	ws2.Graph.Add(kernel.Relation{From: actor2.ID, To: retItem.ID, Kind: kernel.RelOwns})

	pc2 := modern.PersonComponent{AgeYears: 35, ResidenceCountryID: c2.ID, ComplianceRisk: 25.0}
	ctx2 := &kernel.TickContext{State: ws2, Bus: kernel.NewEventBus(), Components: reg}
	for tick := kernel.Tick(1); tick <= 500 && pc2.AuditCount == 0; tick++ {
		ws2.Clock.Tick = tick
		household.CheckCapitalVisibilityV0102(ctx2, actor2, &pc2, cc2)
	}
	if pc2.AuditCount != 1 || ws2.Ledger.Balance(tr2.ID, "usd") != 325_000 || pc2.ComplianceRisk >= 25.0 || len(ws2.PendingInterrupts) != 0 {
		t.Fatalf("expected item-retainer settlement ($3,250, reduced risk, 0 interrupts): count=%d tr=%d risk=%.2f intr=%d",
			pc2.AuditCount, ws2.Ledger.Balance(tr2.ID, "usd"), pc2.ComplianceRisk, len(ws2.PendingInterrupts))
	}
	if err := ws2.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation after item retainer audit: %v", err)
	}
}
