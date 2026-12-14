package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func setupHouseholdFinancesFixture(t *testing.T, seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, *household.System, *kernel.Entity, *kernel.Entity, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "init_pool")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, MonthlyDepthUSD: 10_000_000,
	})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 88, "core:stat:stress": 15, "core:stat:credit_score": 710,
	}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, BirthTick: -360, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, LifestyleTier: modern.LifestyleModest,
	})
	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 88, "core:stat:stress": 15, "core:stat:credit_score": 710,
	}})
	_ = kernel.SetComponent(partner, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 29, BirthTick: -348, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, LifestyleTier: modern.LifestyleModest,
	})
	ws.ActiveActorID = actor.ID
	return ws, reg, household.New(), actor, partner, city.ID, hh.ID
}

func TestHouseholdFinanceModesShortfallRevertAndSeparationStress(t *testing.T) {
	t.Parallel()

	ws, reg, sys, actor, partner, _, _ := setupHouseholdFinancesFixture(t, 88121)
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: partner.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 78,
		Tags: []string{modern.StageMarried},
		Meta: map[string]float64{modern.MetaRomance: 75, modern.MetaStrain: 10},
	})

	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99, MonthlySalary: 400_000})
	_ = kernel.SetComponent(partner, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99, MonthlySalary: 800_000})

	// 1. Proportional Split: wealthier partner transfers proportional upkeep contribution -> actor -> HHPool, 100% SFC!
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 500_000, "a_init")
	_ = ws.Ledger.Mint(0, partner.ID, "usd", 5_000_000, "p_init")
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		HouseholdFinanceMode: modern.FinanceModeProportional,
	})
	pBefore := ws.Ledger.Balance(partner.ID, "usd")
	bus := kernel.NewEventBus()
	ws.Clock.Tick = 1
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("proportional tick: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation after proportional split: %v", err)
	}
	if ws.Ledger.Balance(partner.ID, "usd") >= pBefore {
		t.Fatalf("expected partner balance decreased by proportional share + own upkeep, before=%d after=%d", pBefore, ws.Ledger.Balance(partner.ID, "usd"))
	}

	// 2. Joint Pool: actor low cash draws shortfall cleanly from partner's joint balance.
	aBal := ws.Ledger.Balance(actor.ID, "usd")
	if aBal > 1000 {
		_ = ws.Ledger.Transfer(1, actor.ID, partner.ID, "usd", aBal-500, "drain_for_test", false)
	}
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		HouseholdFinanceMode: modern.FinanceModeJointPool,
	})
	ws.Clock.Tick = 2
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("joint_pool tick: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation after joint_pool: %v", err)
	}

	// 3. Partner-Supported: supporter pays upkeep + allowance -> dependent cash increases cleanly;
	// then when supporter is drained dry, shortfall reverts mode -> Separate and opens "finances" dispute!
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		HouseholdFinanceMode:   modern.FinanceModePartnerSupported,
		FinanceSupporterID:     partner.ID,
		DependentAllowanceFrac: 0.12,
	})
	_ = ws.Ledger.Transfer(2, actor.ID, partner.ID, "usd", ws.Ledger.Balance(actor.ID, "usd"), "zero_dep", false)
	ws.Clock.Tick = 3
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("partner_supported tick: %v", err)
	}
	if ws.Ledger.Balance(actor.ID, "usd") <= 0 {
		t.Fatalf("expected dependent allowance transferred to actor, bal=%d", ws.Ledger.Balance(actor.ID, "usd"))
	}

	// Drain supporter completely so support shortfall guardrail triggers.
	_ = ws.Ledger.Transfer(3, partner.ID, 2, "usd", ws.Ledger.Balance(partner.ID, "usd"), "insolvent", false)
	ws.Clock.Tick = 4
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("shortfall revert tick: %v", err)
	}
	socAfter, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
	if socAfter.HouseholdFinanceMode != modern.FinanceModeSeparate || len(socAfter.ActiveDisputes) == 0 {
		t.Fatalf("expected shortfall revert to separate + finances dispute, got mode=%s disputes=%+v", socAfter.HouseholdFinanceMode, socAfter.ActiveDisputes)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation after shortfall revert: %v", err)
	}

	// 4. Actor-as-Supporter branch + StageSeparated +0.80 stress / disabled buffer.
	_ = ws.Ledger.Mint(4, actor.ID, "usd", 5_000_000, "actor_rich")
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		HouseholdFinanceMode:   modern.FinanceModePartnerSupported,
		FinanceSupporterID:     actor.ID,
		DependentAllowanceFrac: 0.10,
	})
	ws.Clock.Tick = 5
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("actor supporter tick: %v", err)
	}

	spRel := ws.Graph.Get(ws.Graph.FindBetween(actor.ID, partner.ID, kernel.RelSpouse)[0])
	modern.SetRelationStage(spRel, modern.StageSeparated, 6)
	stressBeforeSep := actor.BaseStats["core:stat:stress"]
	ws.Clock.Tick = 6
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("separated tick: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation at end: %v", err)
	}
	if actor.BaseStats["core:stat:stress"] <= stressBeforeSep {
		t.Fatalf("expected separated stress pressure when separated from spouse, before=%v after=%v", stressBeforeSep, actor.BaseStats["core:stat:stress"])
	}
}
