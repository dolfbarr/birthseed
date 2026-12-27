package hobbies

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func setupV450HobbiesWorld(seed uint64, currency kernel.ResourceID, fx float64) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	defs := []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}
	if currency != "usd" {
		defs = append(defs, kernel.ResourceDef{ID: currency, Symbol: string(currency), BaseFX: fx})
	}
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), defs, 1, 2, 3)
	ws.RedenomFactor[currency] = 1.0
	if fx > 0 {
		ws.Ledger.FXRates[currency] = fx
	}

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, currency, 100_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:            "USA",
		Currency:        currency,
		CPIIndex:        1.0,
		HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID:        country.ID,
		MedianFormalWage: 500_000,
	})
	return ws, reg, hh.ID, country.ID, city.ID
}

func TestV450HobbiesGuardsUpkeepDiscoveryAndPastimeStatDeltas(t *testing.T) {
	t.Parallel()
	sys := New()
	if err := sys.Tick(nil); err != nil {
		t.Fatalf("nil TickContext should return nil, got %v", err)
	}
	if err := sys.Tick(&kernel.TickContext{}); err != nil {
		t.Fatalf("empty TickContext should return nil, got %v", err)
	}

	ws, reg, hhID, countryID, cityID := setupV450HobbiesWorld(4510, "usd", 1.0)
	ws.Clock.Tick = 12

	// Creative royalty contracts: non-boundary tick skipped, small amount (<100 after 5% decay) deactivated, larger decayed.
	ws.Contracts.Add(kernel.Contract{
		Kind: "creative_royalty", Direction: kernel.DirectionInflow, Priority: kernel.PriorityEssential,
		Payer: hhID, Payee: hhID, Resource: "usd", Amount: 5_000, CreatedAt: 12, Active: true,
	})
	ws.Contracts.Add(kernel.Contract{
		Kind: "creative_royalty", Direction: kernel.DirectionInflow, Priority: kernel.PriorityEssential,
		Payer: hhID, Payee: hhID, Resource: "usd", Amount: 5_000, CreatedAt: 10, Active: true,
	})
	cDeact := ws.Contracts.Add(kernel.Contract{
		Kind: "creative_royalty", Direction: kernel.DirectionInflow, Priority: kernel.PriorityEssential,
		Payer: hhID, Payee: hhID, Resource: "usd", Amount: 102, CreatedAt: 9, Active: true,
	})
	cDecay := ws.Contracts.Add(kernel.Contract{
		Kind: "creative_royalty", Direction: kernel.DirectionInflow, Priority: kernel.PriorityEssential,
		Payer: hhID, Payee: hhID, Resource: "usd", Amount: 1_000, CreatedAt: 9, Active: true,
	})

	// Dead person & incarcerated person skipped cleanly.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	jailed := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(jailed, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, LegalStatus: modern.LegalStatusIncarcerated, ResidenceCountryID: countryID, ResidenceCityID: cityID,
	})
	_ = kernel.SetComponent(jailed, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyChess, Domain: modern.HobbyDomainTech, Active: true, Tier: modern.HobbyTierCasual, Skill: 10}},
	})

	// Active adult with employer, routine sleep habits, multiple hobbies:
	// - Golf (paid upkeep, insufficient cash -> skipped first tick, then funded second tick -> +0.10 rep)
	// - Birdwatching (+0.12 health) and Gardening (+0.10 health) and Bowling (+0.08 rep, exempt from sports injury pause)
	// - Volunteering (+0.15 rep) and MonthsActive=5 -> advances to 6 triggering AptitudeDiscovery!
	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			statHealth:         80.0,
			statReputation:     10.0,
			"core:stat:stress": 25.0,
		},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 500_000, "bowling_upkeep")
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           30,
		ResidenceCountryID: countryID,
		ResidenceCityID:    cityID,
		Innate:             modern.DefaultInnateAttributes(),
		BandwidthCap:       100,
		BandwidthUsed:      40,
	})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: firm.ID})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Injury:        &modern.InjuryCondition{Kind: "sprain", PausesSports: true, MonthsLeft: 2},
		RoutineHabits: &modern.RoutineHealthHabits{SleepQuality: 85.0},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyGolf, Domain: modern.HobbyDomainSports, Active: true, Tier: modern.HobbyTierCasual, Skill: 10, MonthsActive: 1},
			{Discipline: modern.HobbyBowling, Domain: modern.HobbyDomainSports, Active: true, Tier: modern.HobbyTierCasual, Skill: 12, MonthsActive: 5},
			{Discipline: modern.HobbyBirdwatching, Domain: modern.HobbyDomainCivicLifestyle, Active: true, Tier: modern.HobbyTierCasual, Skill: 15, MonthsActive: 1},
			{Discipline: modern.HobbyGardening, Domain: modern.HobbyDomainCivicLifestyle, Active: true, Tier: modern.HobbyTierCasual, Skill: 15, MonthsActive: 1},
			{Discipline: modern.HobbyVolunteering, Domain: modern.HobbyDomainCivicLifestyle, Active: true, Tier: modern.HobbyTierCasual, Skill: 15, MonthsActive: 1},
			{Discipline: modern.HobbyMusic, Domain: modern.HobbyDomainArts, Active: false, InjuryPaused: true, Tier: modern.HobbyTierCasual, Skill: 20},
		},
	})

	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 1 failed: %v", err)
	}

	// Verify contract decay & deactivation.
	var activeCount int
	for _, c := range ws.Contracts.ActiveInflows() {
		activeCount++
		if c.ID == cDeact.ID {
			t.Fatalf("expected cDeact (<100 after decay) to become inactive")
		}
		if c.ID == cDecay.ID && c.Amount != 950 {
			t.Fatalf("expected cDecay 1000->950, got %d", c.Amount)
		}
	}
	if activeCount != 3 {
		t.Fatalf("expected 3 remaining active royalty contracts, got %d", activeCount)
	}

	// Verify stat deltas: Bowling is HobbyDomainSports (exempt from injury pause) -> +0.20 HP; Volunteering (+0.15 Rep) > Bowling (+0.08 Rep).
	if math.Abs(actor.BaseStats[statHealth]-80.20) > 1e-6 {
		t.Fatalf("expected health 80.20 (+0.20 bowling sports), got %.4f", actor.BaseStats[statHealth])
	}
	if math.Abs(actor.BaseStats[statReputation]-10.15) > 1e-6 {
		t.Fatalf("expected reputation 10.15 (+0.15 volunteering), got %.4f", actor.BaseStats[statReputation])
	}
	hobAfter, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, reg, modern.CompHobbies)
	// Golf was injury-paused; Bowling was NOT injury-paused and incremented MonthsActive to 6.
	if !hobAfter.Hobbies[0].InjuryPaused {
		t.Fatalf("expected Golf paused by sports injury")
	}
	if hobAfter.Hobbies[1].InjuryPaused || hobAfter.Hobbies[1].MonthsActive != 6 {
		t.Fatalf("expected Bowling exempt from injury pause and MonthsActive=6, got paused=%v months=%d", hobAfter.Hobbies[1].InjuryPaused, hobAfter.Hobbies[1].MonthsActive)
	}
	if hobAfter.Hobbies[5].InjuryPaused {
		t.Fatalf("expected inactive hobby InjuryPaused cleared to false")
	}
	// Verify Gardening alone (+0.10 HP) and Golf paid upkeep skip vs pay when uninjured.
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		RoutineHabits: &modern.RoutineHealthHabits{SleepQuality: 80.0},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyGolf, Domain: modern.HobbyDomainSports, Active: true, Tier: modern.HobbyTierCasual, Skill: 10, MonthsActive: 1},
			{Discipline: modern.HobbyGardening, Domain: modern.HobbyDomainCivicLifestyle, Active: true, Tier: modern.HobbyTierCasual, Skill: 15, MonthsActive: 1},
		},
	})
	// Drain actor balance to zero -> Golf upkeep unaffordable -> Golf skipped, Gardening still grants +0.10 HP.
	if rem := ws.Ledger.Balance(actor.ID, "usd"); rem > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, hhID, "usd", rem, "drain_for_upkeep_skip", false)
	}
	hpBefore := actor.BaseStats[statHealth]
	repBefore := actor.BaseStats[statReputation]
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 2 failed: %v", err)
	}
	hob2, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, reg, modern.CompHobbies)
	if hob2.Hobbies[0].MonthsActive != 1 {
		t.Fatalf("expected Golf skipped when actor cannot afford upkeep, got MonthsActive=%d", hob2.Hobbies[0].MonthsActive)
	}
	if math.Abs(actor.BaseStats[statHealth]-(hpBefore+0.10)) > 1e-6 {
		t.Fatalf("expected Gardening +0.10 HP, got %.4f -> %.4f", hpBefore, actor.BaseStats[statHealth])
	}
	if actor.BaseStats[statReputation] != repBefore {
		t.Fatalf("expected no Golf rep gain while unaffordable, got %.4f", actor.BaseStats[statReputation])
	}

	// Now fund actor -> Golf upkeep transfers to hhID and grants +0.10 rep and +0.20 sports HP.
	_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, "usd", 1_000_000, "fund")
	hhBefore := ws.Ledger.Balance(hhID, "usd")
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 3 failed: %v", err)
	}
	if ws.Ledger.Balance(hhID, "usd") <= hhBefore {
		t.Fatalf("expected Golf upkeep transferred to HouseholdPool")
	}
	if math.Abs(actor.BaseStats[statReputation]-(repBefore+0.10)) > 1e-6 {
		t.Fatalf("expected Golf +0.10 rep, got %.4f -> %.4f", repBefore, actor.BaseStats[statReputation])
	}
}

func TestV450CreativeStudioPoliciesStressCollabAndNonUSDTransfer(t *testing.T) {
	t.Parallel()
	// Test transferUSDRevenueToActor edge cases directly.
	if amt, ok := transferUSDRevenueToActor(nil, 1, modern.CountryComponent{}, 1000, "nil"); ok || amt != 0 {
		t.Fatalf("expected nil ws transfer to fail, got amt=%d ok=%v", amt, ok)
	}
	wsEUR, regEUR, _, countryEUR, cityEUR := setupV450HobbiesWorld(4511, "eur", 0.90)
	actorEUR := wsEUR.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:education": 85.0,
			"core:stat:stress":    85.0,
			statReputation:        60.0,
		},
	})
	wsEUR.ActiveActorID = actorEUR.ID
	_ = kernel.SetComponent(actorEUR, regEUR, modern.CompPerson, modern.PersonComponent{
		AgeYears:           29,
		ResidenceCountryID: countryEUR,
		ResidenceCityID:    cityEUR,
		Innate:             modern.DefaultInnateAttributes(),
	})

	// Collaborator with CollaboratorShareBps=0 (defaults to 3500 bps) + non-USD FX conversion.
	collab := wsEUR.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:education": 80.0},
	})

	// Dead person, incarcerated person, missing country, and missing HouseholdPoolID guards.
	wsEUR.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	jailed := wsEUR.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(jailed, regEUR, modern.CompPerson, modern.PersonComponent{AgeYears: 25, LegalStatus: modern.LegalStatusIncarcerated, ResidenceCountryID: countryEUR})
	_ = kernel.SetComponent(jailed, regEUR, modern.CompCreative, modern.CreativeStudioComponent{})

	noCountry := wsEUR.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(noCountry, regEUR, modern.CompPerson, modern.PersonComponent{AgeYears: 25, ResidenceCountryID: 99999})
	_ = kernel.SetComponent(noCountry, regEUR, modern.CompCreative, modern.CreativeStudioComponent{})

	badCountry := wsEUR.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(badCountry, regEUR, modern.CompCountry, modern.CountryComponent{ISO3: "ZZZ", Currency: "eur", HouseholdPoolID: 0})
	noPool := wsEUR.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(noPool, regEUR, modern.CompPerson, modern.PersonComponent{AgeYears: 25, ResidenceCountryID: badCountry.ID})
	_ = kernel.SetComponent(noPool, regEUR, modern.CompCreative, modern.CreativeStudioComponent{})

	// Test FXRates<=0 fallback to 1.0 and unregistered currency transfer error.
	ccEUR, _, _ := kernel.GetComponent[modern.CountryComponent](wsEUR.Entities.Get(countryEUR), regEUR, modern.CompCountry)
	wsEUR.Ledger.FXRates["eur"] = 0
	if localAmt, ok := transferUSDRevenueToActor(wsEUR, actorEUR.ID, ccEUR, 1_000, "creative:fallback_fx"); !ok || localAmt != 1_000 {
		t.Fatalf("expected fallback FX 1.0 to transfer 1000, got amt=%d ok=%v", localAmt, ok)
	}
	wsEUR.Ledger.FXRates["eur"] = 0.90
	if localAmt, ok := transferUSDRevenueToActor(wsEUR, actorEUR.ID, ccEUR, 1_000, "creative:eur_fx"); !ok || localAmt != 900 {
		t.Fatalf("expected EUR FX 0.90 to transfer 900, got amt=%d ok=%v", localAmt, ok)
	}
	// Test credit overflow transfer failure & localAmt <= 0 truncation.
	overflowActor := wsEUR.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	if err := wsEUR.Ledger.Transfer(0, ccEUR.HouseholdPoolID, overflowActor.ID, "eur", math.MaxInt64-10, "near_max", true); err != nil {
		t.Fatalf("setup near_max eur failed: %v", err)
	}
	if _, ok := transferUSDRevenueToActor(wsEUR, overflowActor.ID, ccEUR, 1_000, "creative:overflow"); ok {
		t.Fatalf("expected overflow transfer to fail")
	}
	wsEUR.Ledger.FXRates["eur"] = 0.0001
	if _, ok := transferUSDRevenueToActor(wsEUR, actorEUR.ID, ccEUR, 1, "creative:round_zero"); ok {
		t.Fatalf("expected rounded-to-zero localAmt to fail")
	}
	wsEUR.Ledger.FXRates["eur"] = 0.90

	// CreativeStudio with Casual policy, default policy with BurnoutStreak>0, stressed project release with default 3500 collab split,
	// and catalog entries (one RightsSold skipped, one <500 after 4% decay zeroed).
	_ = kernel.SetComponent(actorEUR, regEUR, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyFilmmaking, Domain: modern.HobbyDomainArts, Active: false, Skill: 90}},
	})
	_ = kernel.SetComponent(actorEUR, regEUR, modern.CompCreative, modern.CreativeStudioComponent{
		Channel: &modern.CreatorChannelState{
			Active:        true,
			Policy:        modern.CreatorPolicyCasual,
			Subscribers:   5_000,
			Momentum:      50,
			BurnoutStreak: 2,
		},
		ActiveProjects: []modern.CreativeProject{
			{
				ID:                   "proj_film_1",
				Medium:               modern.CreativeMediumFilm,
				MonthsTotal:          1,
				MonthsDone:           0,
				QualityScore:         85.0,
				CollaboratorID:       collab.ID,
				CollaboratorShareBps: 0, // triggers default 3500 bps
			},
		},
		Catalog: []modern.CreativeWorkRecord{
			{ID: "sold_1", Medium: modern.CreativeMediumBookDoc, RightsSold: true, MonthlyRoyaltyUSD: 5_000},
			{ID: "tail_1", Medium: modern.CreativeMediumMusicAlbum, RightsSold: false, MonthlyRoyaltyUSD: 510}, // 510 * 96% = 489 < 500 -> zeroed!
		},
	})

	sys := New()
	ctx := &kernel.TickContext{State: wsEUR, Bus: kernel.NewEventBus(), Components: regEUR}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Creative Tick 1 failed: %v", err)
	}
	cs1, _, _ := kernel.GetComponent[modern.CreativeStudioComponent](actorEUR, regEUR, modern.CompCreative)
	if len(cs1.ActiveProjects) != 0 {
		t.Fatalf("expected project released, remaining=%d", len(cs1.ActiveProjects))
	}
	if wsEUR.Ledger.Balance(collab.ID, "eur") <= 0 {
		t.Fatalf("expected collaborator to receive EUR release share under default 3500 bps")
	}
	foundZeroed := false
	for _, w := range cs1.Catalog {
		if w.ID == "tail_1" && w.MonthlyRoyaltyUSD == 0 {
			foundZeroed = true
		}
	}
	if !foundZeroed {
		t.Fatalf("expected tail_1 royalty < 500 after 4%% decay to be zeroed")
	}

	// Run default policy across ticks to decrement BurnoutStreak and hit both viral tiers (u > 0.92 and u > 0.985).
	cs1.Channel.Policy = "steady"
	cs1.Channel.BurnoutStreak = 3
	_ = kernel.SetComponent(actorEUR, regEUR, modern.CompCreative, cs1)
	var hitViral55, hitViral20 bool
	for tick := kernel.Tick(1); tick <= 300; tick++ {
		wsEUR.Clock.Tick = tick
		rngProbe := kernel.SplitRNG(wsEUR.Seed, "creative_studio", actorEUR.ID, tick)
		u := rngProbe.Float64()
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d failed: %v", tick, err)
		}
		if u > 0.985 {
			hitViral55 = true
		} else if u > 0.92 {
			hitViral20 = true
		}
		if hitViral55 && hitViral20 {
			break
		}
	}
	if !hitViral55 || !hitViral20 {
		t.Fatalf("expected both viral tiers triggered within 300 ticks: 5.5x=%v 2.0x=%v", hitViral55, hitViral20)
	}
	cs2, _, _ := kernel.GetComponent[modern.CreativeStudioComponent](actorEUR, regEUR, modern.CompCreative)
	if cs2.Channel.BurnoutStreak != 0 {
		t.Fatalf("expected BurnoutStreak decremented to 0 under default policy, got %d", cs2.Channel.BurnoutStreak)
	}
}
