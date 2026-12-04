package legal_test

import (
	"math"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/legal"
)

func TestRetainerTrialBonusPrisonFloorReentryTraumaAndIndictmentStress(t *testing.T) {
	t.Parallel()

	baseOdds := legal.ComputeTrialAcquittalOdds(1, 25)
	retOdds := legal.ComputeTrialAcquittalOddsWithRetainer(1, 25, true)
	if math.Abs((retOdds-baseOdds)-0.10) > 1e-6 {
		t.Fatalf("expected +0.10 retainer trial bonus (base=%.3f ret=%.3f)", baseOdds, retOdds)
	}

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(1905, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	cEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: kernel.ReserveCurrency})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:stress": 20, "core:stat:reputation": 10},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           30,
		ResidenceCountryID: cEnt.ID,
		ComplianceRisk:     66.5,
		TaxRetainerActive:  true,
		LegalStatus:        modern.LegalStatusClean,
	})

	sys := legal.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Indictment adds +18 stress immediately (with TaxRetainerActive lowering base drift before indictment: 66.5 - 0.85 - 0.35 = 65.3).
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("indictment tick: %v", err)
	}
	afterIndict, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if math.Abs(afterIndict.ComplianceRisk-65.30) > 1e-6 {
		t.Fatalf("expected retainer -0.35 compliance risk drift (66.5 -> 65.3), got %.2f", afterIndict.ComplianceRisk)
	}
	if actor.BaseStats["core:stat:stress"] < 37.9 {
		t.Fatalf("expected +18 indictment stress shock, got %.2f", actor.BaseStats["core:stat:stress"])
	}

	// Prison keeps Stress floored >= 62.0 even if stress starts lower, and release adds 12m reentry trauma.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.LegalStatus = modern.LegalStatusIncarcerated
	pc.IncarceratedUntilTick = 3
	actor.BaseStats["core:stat:stress"] = 40
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	ws.Clock.Tick = 2
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("prison tick: %v", err)
	}
	if actor.BaseStats["core:stat:stress"] < 62.0 {
		t.Fatalf("expected incarceration floor >= 62.0, got %.2f", actor.BaseStats["core:stat:stress"])
	}

	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("release tick: %v", err)
	}
	after, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if len(after.ActiveTraumas) != 1 || after.ActiveTraumas[0].Kind != "incarceration" || after.ActiveTraumas[0].ExpiresTick != 15 {
		t.Fatalf("expected 12m reentry trauma on prison release, got %+v", after.ActiveTraumas)
	}
}
