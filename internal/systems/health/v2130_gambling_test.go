package health

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2130TickGamblingMonthlyCompulsionRecoveryAndSFC(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(21302, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
	ws.Clock.Tick = 10
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statStress: 30, statHealth: 85},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Transfer(0, hhPool.ID, actor.ID, "usd", 500_000, "test:seed", true)

	city := &modern.CityComponent{CostOfLivingMult: 1.0, MedianFormalWage: 400_000}
	cc := &modern.CountryComponent{ISO3: "USA", Currency: "usd", HouseholdPoolID: hhPool.ID, CPIIndex: 1.0}
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// 1. Untreated active compulsion resets monthly counters, adds stress, and can enqueue compulsion interrupt.
	hc := &modern.HealthComponent{
		Gambling: &modern.GamblingState{
			MonthlySessions:   4,
			MonthlyNetLossUSD: 50_000,
			LastSessionTick:   9,
			CompulsionRisk:    82.0,
			CompulsionActive:  true,
		},
	}
	if !tickGamblingMonthly(ctx, actor, hc, city, cc, true, true) {
		t.Fatal("expected tickGamblingMonthly to report change")
	}
	if hc.Gambling.MonthlySessions != 0 || hc.Gambling.MonthlyNetLossUSD != 0 {
		t.Fatalf("expected monthly counters reset, got %+v", hc.Gambling)
	}
	if actor.BaseStats[statStress] <= 30 {
		t.Fatalf("expected untreated gambling compulsion to increase stress, got %v", actor.BaseStats[statStress])
	}

	// 2. Therapy + self-exclusion accelerates recovery and clears CompulsionActive cleanly with SFC conservation.
	hc.Gambling.InTherapy = true
	hc.Gambling.SelfExcludedUntilTick = 24
	hc.Gambling.CompulsionRisk = 20.0
	balBefore := ws.Ledger.Balance(actor.ID, "usd")
	tickGamblingMonthly(ctx, actor, hc, city, cc, true, true)
	if ws.Ledger.Balance(actor.ID, "usd") >= balBefore {
		t.Fatal("expected gambling therapy SFC fee charged")
	}
	if hc.Gambling.CompulsionActive {
		t.Fatalf("expected compulsion recovered when risk dropped <= 15, got risk=%v", hc.Gambling.CompulsionRisk)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error: %v", err)
	}

	// 3. Mild non-active compulsion decays cleanly.
	hc.Gambling.CompulsionRisk = 10.0
	tickGamblingMonthly(ctx, actor, hc, city, cc, true, true)
	if hc.Gambling.CompulsionRisk >= 10.0 {
		t.Fatalf("expected compulsion risk decay, got %v", hc.Gambling.CompulsionRisk)
	}
}
