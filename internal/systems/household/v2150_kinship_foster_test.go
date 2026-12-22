package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func TestV2150EstrangedParentFosterStipendOrphanKinshipAndInLawCare(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(21509, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hhPool.ID, kernel.ReserveCurrency, 50_000_000, "init")
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, CPIIndex: 1.0, HouseholdPoolID: hhPool.ID, GDPPerCapitaUSD: 70_000,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, MonthlyDepthUSD: 1_000_000_000,
	})

	// 1. Orphaned minor protagonist with living adult grandparent -> routed to kinship guardian.
	minor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10}})
	ws.ActiveActorID = minor.ID
	_ = kernel.SetComponent(minor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 10, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID, CitizenshipCountryID: cty.ID, LifestyleTier: modern.LifestyleModest, BandwidthCap: 100,
	})
	gp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(gp, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 68, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID})
	ws.Graph.Add(kernel.Relation{From: minor.ID, To: gp.ID, Kind: kernel.RelGrandparent, Strength: 80})

	sys := household.New()
	ws.Clock.Tick = 1
	ctx := &kernel.TickContext{State: ws, Components: reg, Bus: kernel.NewEventBus()}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("household tick minor orphan: %v", err)
	}
	if len(ws.Graph.Incoming(minor.ID, kernel.RelGuardian)) == 0 {
		t.Fatalf("expected orphaned minor routed to living grandparent kinship guardian")
	}

	// 1b. Orphaned minor with NO living adult kin -> enters institutional foster care.
	noKinMinor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10}})
	ws.ActiveActorID = noKinMinor.ID
	_ = kernel.SetComponent(noKinMinor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 11, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID, CitizenshipCountryID: cty.ID, LifestyleTier: modern.LifestyleModest, BandwidthCap: 100,
	})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("household tick no-kin orphan: %v", err)
	}
	nkPC, _, _ := kernel.GetComponent[modern.PersonComponent](noKinMinor, reg, modern.CompPerson)
	if !nkPC.IsFosterChild {
		t.Fatalf("expected orphaned minor without adult kin to enter institutional foster care")
	}

	// 2. Foster child aging out at 18 -> enqueues StoryletFosterAgingOut.
	fosterTeen := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10}})
	ws.ActiveActorID = fosterTeen.ID
	_ = kernel.SetComponent(fosterTeen, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 18, IsFosterChild: true, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID, CitizenshipCountryID: cty.ID, LifestyleTier: modern.LifestyleModest, BandwidthCap: 100,
	})
	ws.Clock.Tick = 2
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("household tick foster aging out: %v", err)
	}
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != modern.StoryletFosterAgingOut {
		t.Fatalf("expected foster aging-out interrupt, got %+v", ws.PendingInterrupts)
	}
	ws.PendingInterrupts = nil

	// 3. Adult actor with estranged parent, active foster ward (receives stipend), and aging in-law (>=70 -> triggers InLawElderCare).
	adult := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 85, "core:stat:stress": 20}})
	ws.ActiveActorID = adult.ID
	estParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(estParent, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 72, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID})
	ws.Graph.Add(kernel.Relation{From: adult.ID, To: estParent.ID, Kind: kernel.RelParent, Strength: 10, Tags: []string{modern.TagEstranged}})

	fosterWard := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(fosterWard, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 8, IsFosterChild: true, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID})
	ws.Graph.Add(kernel.Relation{From: adult.ID, To: fosterWard.ID, Kind: kernel.RelGuardian, Strength: 75, Tags: []string{modern.TagFosterWard}})

	inLaw := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(inLaw, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 76, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID})
	ws.Graph.Add(kernel.Relation{From: adult.ID, To: inLaw.ID, Kind: kernel.RelInLaw, Strength: 65})

	_ = kernel.SetComponent(adult, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             34,
		ResidenceCountryID:   cty.ID,
		ResidenceCityID:      city.ID,
		CitizenshipCountryID: cty.ID,
		LifestyleTier:        modern.LifestyleModest,
		BandwidthCap:         100,
		ParentCarePlans:      []modern.ParentCarePlan{{ParentID: estParent.ID, Mode: modern.ParentCareHandsOn}},
	})
	balBefore := ws.Ledger.Balance(adult.ID, kernel.ReserveCurrency)
	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("household tick adult foster & in-law: %v", err)
	}
	if ws.Ledger.Balance(adult.ID, kernel.ReserveCurrency) <= balBefore {
		t.Fatalf("expected state foster stipend credited to adult foster parent")
	}
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != modern.StoryletInLawElderCare {
		t.Fatalf("expected InLawElderCare interrupt, got %+v", ws.PendingInterrupts)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}
