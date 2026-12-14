package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func TestHouseholdV0213BucketListProgressAndGranularMentalHealthLoad(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(21355, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, HouseholdPoolID: hh.ID})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: ctry.ID, MedianFormalWage: 500_000, RentIndex: 1.0, MonthlyDepthUSD: 10_000_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:stress": 35, "core:stat:health": 90, "core:stat:reputation": 10,
	}})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Transfer(0, hh.ID, actor.ID, "usd", 10_000_000, "cash", true)

	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{IsPrimary: true, CityID: city.ID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, BirthTick: -360, ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID,
		BandwidthCap: 100, HousingMode: modern.HousingOwnedPrimary, LifestyleTier: modern.LifestyleModest,
		VisitedISO3s: []string{"USA", "JPN", "DEU", "FRA", "ITA"},
		BucketList: []modern.BucketGoalRecord{
			{GoalID: "own_primary_home", SelectedTick: 0},
			{GoalID: "visit_5_countries", SelectedTick: 0},
			{GoalID: "master_second_language", SelectedTick: 0},
		},
		B2AchievedLangs: []string{"de"},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Chronics: []modern.ChronicCondition{{Kind: modern.MHKindAnxiety, Stage: "undiagnosed", Severity: 0.5, OnsetTick: 1}},
	})

	sys := household.New()
	ws.Clock.Tick = 1
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("tick 1 failed: %v", err)
	}

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	comp, tot := modern.CountBucketProgress(pc.BucketList)
	if comp != 3 || tot != 3 {
		t.Fatalf("expected all 3 bucket goals completed on tick 1, got %d/%d", comp, tot)
	}

	sawGoal, sawAll := false, false
	for _, ch := range ws.Chronicle {
		if ch.Text.Key == "modern.chron.bucket_goal_completed" {
			sawGoal = true
		}
		if ch.Text.Key == "modern.chron.bucket_list_all_completed" {
			sawAll = true
		}
	}
	if !sawGoal || !sawAll {
		t.Fatalf("expected bucket goal and all-completed chronicles, got goal=%v all=%v", sawGoal, sawAll)
	}

	// Verify uncontrolled anxiety adds +3 cognitive BW penalty on top of base BW.
	ws.Focus = kernel.FocusRecover
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Chronics: []modern.ChronicCondition{{Kind: modern.MHKindAnxiety, Stage: "undiagnosed"}},
	})
	ws.Clock.Tick = 2
	_ = sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg})
	pcWithAnx, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)

	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{})
	ws.Clock.Tick = 3
	_ = sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg})
	pcClear, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcWithAnx.BandwidthUsed-pcClear.BandwidthUsed != 3 {
		t.Fatalf("expected uncontrolled anxiety to add +3 BW penalty, got %d vs %d", pcWithAnx.BandwidthUsed, pcClear.BandwidthUsed)
	}
}
