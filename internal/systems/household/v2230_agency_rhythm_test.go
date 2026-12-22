package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func TestV2230AgencyRhythmRitualsPassionHomesteadAndSFC(t *testing.T) {
	t.Parallel()

	// setupHouseholdFinancesFixture returns (ws, reg, sys, actor, partner, cityID, householdPoolID).
	ws, reg, _, actor, _, cityID, _ := setupHouseholdFinancesFixture(t, 22301)
	ws.ActiveActorID = actor.ID
	city := ws.Entities.Get(cityID)
	ci, _, _ := kernel.GetComponent[modern.CityComponent](city, reg, modern.CompCity)
	country := ws.Entities.Get(ci.CountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](country, reg, modern.CompCountry)
	if cc.Currency == "" || cc.HouseholdPoolID == 0 {
		t.Fatalf("fixture country unresolved: %+v", cc)
	}
	ci.Latitude = 58.0
	if ci.MedianFormalWage <= 0 {
		ci.MedianFormalWage = 400_000
	}
	if ci.RentIndex <= 0 {
		ci.RentIndex = 1.0
	}
	if ci.CostOfLivingMult <= 0 {
		ci.CostOfLivingMult = 1.0
	}
	_ = kernel.SetComponent(city, reg, modern.CompCity, ci)

	_ = ws.Ledger.Mint(0, cc.HouseholdPoolID, cc.Currency, 50_000_000, "test:seed_pool")
	_ = ws.Ledger.Mint(0, actor.ID, cc.Currency, 5_000_000, "test:seed_actor")

	// Owned rural/suburban property with sanctuary room + decor for homestead & sanctuary tests.
	prop := ws.Entities.Add(kernel.Entity{ID: 810, Kind: kernel.KindProperty, DefID: "prop:home", Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:        city.ID,
		Currency:      cc.Currency,
		PurchasePrice: 20_000_000,
		CurrentValue:  20_000_000,
		IsPrimary:     true,
		PropertyTier:  modern.TierSuburban,
		Condition:     100,
		Rooms:         []modern.RoomUpgrade{{Kind: modern.RoomHomeLibrary, CostUSD: 1_200_000}},
		DecorStyle:    modern.DecorWarmRustic,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns, Strength: 100})

	// Living friend as co-builder.
	friend := ws.Entities.Add(kernel.Entity{ID: 811, Kind: kernel.KindPerson, DefID: "npc:friend", Alive: true})
	_ = kernel.SetComponent(friend, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCityID: city.ID, ResidenceCountryID: country.ID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: friend.ID, Kind: kernel.RelFriend, Strength: 70})

	alloc := [6]uint8{8, 13, 6, 5, 6, 2}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.AgeYears = 32
	pc.HousingMode = modern.HousingOwnedPrimary
	pc.HousingTier = modern.TierSuburban
	pc.LifestyleTier = modern.LifestyleModest
	pc.RoutineAlloc = &alloc
	pc.Rituals = []string{"evening_journaling", "sunday_family_dinner", "coffee_shop_regular", "letter_writing_kin"}
	pc.CustomGoals = []modern.CustomGoal{
		{ID: "g1", Title: "Stay Healthy", MetricKind: modern.GoalMetricHealth, TargetValue: 50, CreatedTick: 0},
		{ID: "g2", Title: "Save Cash", MetricKind: modern.GoalMetricSavingsUSD, TargetValue: 1000, CreatedTick: 0},
		{ID: "g3", Title: "Net Worth", MetricKind: modern.GoalMetricNetWorthUSD, TargetValue: 1000, CreatedTick: 0},
	}
	pc.LifeVows = []modern.ActiveVow{
		{ID: modern.VowZeroDebt, StartedTick: 0, SustainedMonths: 23},
		{ID: modern.VowMinimalist4Items, StartedTick: 0, SustainedMonths: 5},
		{ID: modern.VowLifelongLearner, StartedTick: 0, SustainedMonths: 11},
	}
	pc.PassionProjects = []modern.PassionProject{
		{
			ID: "pp1", Kind: modern.PassionFamilyCookbook, Title: "Family Cookbook", Inscription: "For the next table",
			CoBuilderID: friend.ID, ProgressMonths: 17, TargetMonths: 18, BandwidthCost: 2, StartedTick: 0,
		},
	}
	pc.Homestead = &modern.HomesteadState{
		Kind: modern.HomesteadPermaculture, PropertyID: prop.ID, StartedTick: 0, SoilHealth: 85, TendedThisSeason: true,
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	sys := household.New().WithRituals([]modern.RitualDef{
		{ID: "evening_journaling", BandwidthCost: 1, MonthlyCostUSD: 800, StressAtten: 0.02, EnrichesMemoir: true},
		{ID: "sunday_family_dinner", BandwidthCost: 2, MonthlyCostUSD: 8500, StressAtten: 0.025, SocialDelta: 0.4},
		{ID: "coffee_shop_regular", BandwidthCost: 1, MonthlyCostUSD: 6500, StressAtten: 0.015, SpawnsContact: true},
		{ID: "letter_writing_kin", BandwidthCost: 1, MonthlyCostUSD: 1200, StressAtten: 0.016, EnrichesMemoir: true},
	})
	bus := kernel.NewEventBus()
	sys.Subscribe(bus)

	// Emit EventMoodletTriggered over EventBus
	bus.Emit(kernel.Event{
		Type: modern.EventMoodletTriggered,
		Payload: modern.MoodletTriggeredPayload{
			PersonID: actor.ID, Kind: modern.MoodletCreativeFlow, Valence: 1, StressNudge: -1.5, HealthNudge: 0.1, DurationMonths: 3,
		},
	})
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("bus.Drain moodlet: %v", err)
	}

	// Run 12 ticks (crossing winter, spring, summer, autumn harvest!)
	for i := 0; i < 12; i++ {
		ws.Clock.Tick = kernel.Tick(i)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", i, err)
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("ledger conservation failed at tick %d: %v", i, err)
		}
	}

	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if len(pcAfter.Whims) == 0 {
		t.Fatalf("expected rolling whims/fear generated on active actor")
	}
	if !pcAfter.CustomGoals[0].Completed || !pcAfter.CustomGoals[1].Completed || !pcAfter.CustomGoals[2].Completed {
		t.Fatalf("expected custom goals completed: %+v", pcAfter.CustomGoals)
	}
	if !pcAfter.PassionProjects[0].Completed {
		t.Fatalf("expected passion project completed: %+v", pcAfter.PassionProjects[0])
	}
	if pcAfter.Homestead == nil || pcAfter.Homestead.TotalHarvests == 0 {
		t.Fatalf("expected homestead harvest within 12m cycle, got %+v", pcAfter.Homestead)
	}
	if pcAfter.LifeVows[0].SustainedMonths < 24 || !modern.HasTrait(pcAfter.EarnedTraits, modern.EarnedResilient) {
		t.Fatalf("expected 24-month zero_debt vow milestone to grant resilient trait: %+v / %v", pcAfter.LifeVows[0], pcAfter.EarnedTraits)
	}
	if pcAfter.JournalRitualEntries == 0 {
		t.Fatalf("expected evening_journaling / letter_writing_kin to increment JournalRitualEntries")
	}

	// Test vow breach -> PendingCrossroads + interrupt
	loanEnt := ws.Entities.Add(kernel.Entity{ID: 820, Kind: kernel.KindLoan, DefID: "loan:1", Alive: true})
	_ = kernel.SetComponent(loanEnt, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindCreditLine, Currency: cc.Currency, RemainingPrincipal: 50_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: loanEnt.ID, Kind: kernel.RelOwes, Strength: 100})
	ws.PendingInterrupts = nil
	ws.Clock.Tick = 12
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 12 vow breach: %v", err)
	}
	pcBreach, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if !pcBreach.LifeVows[0].Breached || !pcBreach.LifeVows[0].PendingCrossroads || len(ws.PendingInterrupts) == 0 {
		t.Fatalf("expected zero_debt vow breach crossroads interrupt: %+v intr=%d", pcBreach.LifeVows[0], len(ws.PendingInterrupts))
	}

	// Test Alternative Dwelling living cost + Homestead grocery offset
	pcAlt := pcBreach
	pcAlt.HousingMode = modern.HousingOffGridCabin
	pcAlt.DwellingMeta = &modern.DwellingMeta{SolarOffGrid: true, Condition: 95}
	rentOff, livOff, _ := household.EstimateMonthlyLivingCost(ws, ci, cc, pcAlt, false)
	pcRent := pcBreach
	pcRent.HousingMode = modern.HousingRent
	pcRent.HousingTier = modern.Tier1BR
	pcRent.Homestead = nil
	rentStd, livStd, _ := household.EstimateMonthlyLivingCost(ws, ci, cc, pcRent, false)
	if rentOff >= rentStd || livOff >= livStd {
		t.Fatalf("expected off-grid cabin + homestead to lower rent & living vs 1BR rent: off=(%d,%d) std=(%d,%d)", rentOff, livOff, rentStd, livStd)
	}
}

func TestV2230WhimsGoalsVowsAndLiveaboardCoverage(t *testing.T) {
	t.Parallel()

	ws, reg, _, actor, _, countryID, cityID := setupHouseholdFinancesFixture(t, 22309)
	ws.ActiveActorID = actor.ID
	country := ws.Entities.Get(countryID)
	city := ws.Entities.Get(cityID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](country, reg, modern.CompCountry)
	ci, _, _ := kernel.GetComponent[modern.CityComponent](city, reg, modern.CompCity)
	ci.Latitude = 35.0
	ci.ActiveDisasterKind = "cyclone"
	_ = kernel.SetComponent(city, reg, modern.CompCity, ci)
	_ = ws.Ledger.Mint(0, cc.HouseholdPoolID, cc.Currency, 20_000_000, "test:seed_pool")
	_ = ws.Ledger.Mint(0, actor.ID, cc.Currency, 2_000_000, "test:seed_actor")

	// Add 5 store items to trigger minimalist_4_items breach.
	for i := 0; i < 5; i++ {
		it := ws.Entities.Add(kernel.Entity{ID: kernel.EntityID(900 + i), Kind: kernel.KindItem, DefID: "item:store", Alive: true})
		_ = kernel.SetComponent(it, reg, modern.CompItem, modern.ItemComponent{Surface: string(kernel.SurfaceStore)})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns, Strength: 100})
	}
	// Seed hobbies for whim fulfillment and custom goal hobby_skill.
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: "stargazing", Active: true, Skill: 55},
			{Discipline: modern.HobbyMusic, Active: true, Skill: 72},
			{Discipline: modern.HobbyCulinary, Active: true, Skill: 40},
		},
	})
	actor.BaseStats["core:stat:education"] = 85
	actor.BaseStats["core:stat:reputation"] = 45

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.AgeYears = 30
	pc.HousingMode = modern.HousingLiveaboardSailboat
	pc.DwellingMeta = &modern.DwellingMeta{Condition: 90}
	pc.TripsTaken = 2
	pc.VisitedISO3s = []string{"JPN", "FRA"}
	pc.Rituals = []string{"weekly_farmers_market", "sunday_family_dinner", "letter_writing_kin"}
	pc.LifetimeMetrics = &modern.LifetimeMetrics{BooksRead: 5, FlightsTaken: 1}
	pc.YTDInflowLocal = 1_000_000
	pc.YTDCharitableGivingLocal = 0
	pc.Whims = []modern.ActiveWhim{
		{ID: "w1", Kind: modern.WhimKindWish, TemplateID: "stargaze_night", ExpiresTick: 30},
		{ID: "w2", Kind: modern.WhimKindWish, TemplateID: "learn_a_song", ExpiresTick: 30},
		{ID: "w3", Kind: modern.WhimKindWish, TemplateID: "bake_sourdough", ExpiresTick: 30},
		{ID: "w4", Kind: modern.WhimKindWish, TemplateID: "explore_neighbor_town", ExpiresTick: 30},
	}
	pc.CustomGoals = []modern.CustomGoal{
		{ID: "cg_edu", MetricKind: modern.GoalMetricEducation, TargetValue: 80},
		{ID: "cg_rep", MetricKind: modern.GoalMetricReputation, TargetValue: 40},
		{ID: "cg_ctry", MetricKind: modern.GoalMetricCountriesVisit, TargetValue: 2},
		{ID: "cg_books", MetricKind: modern.GoalMetricBooksRead, TargetValue: 4},
		{ID: "cg_hob", MetricKind: modern.GoalMetricHobbySkill, TargetValue: 60},
		{ID: "cg_whim", MetricKind: modern.GoalMetricWhimsFulfilled, TargetValue: 1},
		{ID: "cg_vow", MetricKind: modern.GoalMetricVowMonthsSust, TargetValue: 0},
		{ID: "cg_unk", MetricKind: "unknown_metric", TargetValue: 10},
	}
	pc.LifeVows = []modern.ActiveVow{
		{ID: modern.VowMinimalist4Items, StartedTick: 0, SustainedMonths: 5},
		{ID: modern.VowZeroFlight, StartedTick: 0, SustainedMonths: 5},
		{ID: modern.VowRadicalGenerous, StartedTick: 0, SustainedMonths: 11},
	}
	// Dead homestead property cleans up Homestead cleanly.
	pc.Homestead = &modern.HomesteadState{Kind: modern.HomesteadApiary, PropertyID: 99999, SoilHealth: 80}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	sys := household.New().WithRituals([]modern.RitualDef{
		{ID: "weekly_farmers_market", BandwidthCost: 1, MonthlyCostUSD: 3000, StressAtten: 0.02, HealthDelta: 0.1},
		{ID: "sunday_family_dinner", BandwidthCost: 2, MonthlyCostUSD: 8500, StressAtten: 0.025, SocialDelta: 0.4},
		{ID: "letter_writing_kin", BandwidthCost: 1, MonthlyCostUSD: 1200, StressAtten: 0.016, EnrichesMemoir: true},
	})
	bus := kernel.NewEventBus()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Edge cases on HandleMoodletTriggered (bad payload, dead/missing entity, duration clamping).
	_ = household.HandleMoodletTriggered(ctx, kernel.Event{Type: modern.EventMoodletTriggered, Payload: "bad"})
	_ = household.HandleMoodletTriggered(ctx, kernel.Event{Type: modern.EventMoodletTriggered, Payload: modern.MoodletTriggeredPayload{PersonID: 99999, Kind: modern.MoodletFreshNest}})
	_ = household.HandleMoodletTriggered(ctx, kernel.Event{Type: modern.EventMoodletTriggered, Payload: modern.MoodletTriggeredPayload{PersonID: actor.ID, Kind: modern.MoodletFreshNest, Valence: 1, DurationMonths: 0}})
	_ = household.HandleMoodletTriggered(ctx, kernel.Event{Type: modern.EventMoodletTriggered, Payload: modern.MoodletTriggeredPayload{PersonID: actor.ID, Kind: modern.MoodletSanctuaryCalm, Valence: 1, DurationMonths: 20}})

	// Tick at month 11 (December) to evaluate radical generosity + minimalist + zero-flight + cyclone wear.
	ws.Clock.Tick = 11
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 11: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcAfter.TotalWhimsFulfilled < 4 {
		t.Fatalf("expected all 4 seeded whims fulfilled, got %d", pcAfter.TotalWhimsFulfilled)
	}
	if pcAfter.Homestead != nil {
		t.Fatalf("expected homestead on nonexistent property to deactivate")
	}
	if pcAfter.DwellingMeta.Condition >= 90 {
		t.Fatalf("expected liveaboard sailboat cyclone wear to reduce condition, got %.2f", pcAfter.DwellingMeta.Condition)
	}
	for i := 0; i < 3; i++ {
		if !pcAfter.LifeVows[i].Breached {
			t.Fatalf("expected vow %s breached, got %+v", pcAfter.LifeVows[i].ID, pcAfter.LifeVows[i])
		}
	}
	for i := 0; i < 7; i++ {
		if !pcAfter.CustomGoals[i].Completed {
			t.Fatalf("expected custom goal %s completed", pcAfter.CustomGoals[i].ID)
		}
	}
}
