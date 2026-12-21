package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func TestV240ChildhoodAndRetirementPursuitsProgression(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(240800, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, pool.ID, kernel.ReserveCurrency, 50_000_000, "init")
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, CPIIndex: 1.0, HouseholdPoolID: pool.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0,
	})
	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health": 70, "core:stat:stress": 45,
			"core:stat:education": 30, "core:stat:reputation": 50, "core:stat:credit_score": 680,
		},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Transfer(0, pool.ID, actor.ID, kernel.ReserveCurrency, 20_000_000, "seed", true)

	sys := household.New()
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// Exercise all 5 childhood activities (ages 6-17).
	for i, act := range []string{modern.ChildActSports, modern.ChildActOlympiad, modern.ChildActArts, modern.ChildActCoding, modern.ChildActVolunteer} {
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 12, ResidenceCityID: city.ID, ResidenceCountryID: cty.ID,
			HousingMode: modern.HousingParents, LifestyleTier: modern.LifestyleModest,
			ChildhoodActivity: act, BandwidthCap: 100,
		})
		ws.Clock.Tick = kernel.Tick(i + 1)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick childhood %s: %v", act, err)
		}
	}

	// Exercise all 5 active retirement pursuits (age 68, retired).
	for i, pur := range []string{modern.RetPursuitBoard, modern.RetPursuitMentoring, modern.RetPursuitVolunteer, modern.RetPursuitMemoir, modern.RetPursuitWellness} {
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 68, Retired: true, ResidenceCityID: city.ID, ResidenceCountryID: cty.ID,
			HousingMode: modern.HousingRent, LifestyleTier: modern.LifestyleModest,
			RetirementPursuit: pur, BandwidthCap: 100,
		})
		ws.Clock.Tick = kernel.Tick(20 + i)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick retirement %s: %v", pur, err)
		}
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}
