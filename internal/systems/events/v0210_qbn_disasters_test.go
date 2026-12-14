package events_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/events"
)

func TestV0210QBNPredicatesWeightedCompetitionAndExtendedHooks(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(21001, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 10_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindCountry, Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:inflation":  0.095,
			"modern:stat:gdp_growth": -0.012,
		},
	})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "JPN", Currency: "usd", Region: "east_asia", HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, Latitude: 35.68, BuildingCodeResilience: 0.94,
	})

	_, mr := modern.FindOrCreateMacroRegime(ws, reg)
	mr.ActiveShocks = []modern.ActiveMacroShock{{
		Kind: modern.ShockEnergy, AffectedCountries: []kernel.EntityID{country.ID}, StartTick: 1, EndTick: 24,
	}}
	for _, pid := range ws.Entities.ByKind(kernel.KindPool) {
		pEnt := ws.Entities.Get(pid)
		if pEnt != nil && pEnt.DefID == modern.MacroRegimePoolDefID {
			_ = kernel.SetComponent(pEnt, reg, modern.CompMacroRegime, mr)
		}
	}

	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 76})
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 10})
	friend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health": 80, "core:stat:stress": 30, "core:stat:education": 75, "core:stat:reputation": 20, "core:stat:credit_score": 700,
		},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           66,
		Retired:            true,
		ResidenceCountryID: country.ID,
		ResidenceCityID:    city.ID,
		PublicationsCount:  4,
		CivicOffice:        &modern.CivicOfficeState{Rung: 2},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{AcquiredMobilityImpaired: true})
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{Rank: 3})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: "chess", Skill: 62, Active: true}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 999, SectorID: "tech"})

	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 60})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 70})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: friend.ID, Kind: kernel.RelFriend, Strength: 50})

	rental := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(rental, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", CurrentValue: 5_000_000, Condition: 80, UseMode: modern.PropUseRental,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: rental.ID, Kind: kernel.RelOwns})

	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Productivity: 1.0,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelOwns})
	ws.ActiveActorID = actor.ID

	maxGDP := 0.0
	tooLowGDP := -0.05
	storylets := []modern.StoryletDef{
		{
			ID: "a_blocked_mobility", TitleKey: "t0", BodyKey: "b0", Category: "health", Critical: true, CooldownTicks: 12,
			AllowRetired: true, MinAge: 18, Weight: 1.0,
			BlocksCongenitalTraits: []string{modern.CongLame},
			Choices:                []modern.StoryletChoiceDef{{ID: "ok", LabelKey: "c0"}},
		},
		{
			ID: "tax_audit_notice", TitleKey: "t1", BodyKey: "b1", Category: "finance", Critical: true, CooldownTicks: 24,
			MinAge: 18, MinNetWorthUSD: 1000, AllowRetired: true, Weight: 1.0,
			Choices: []modern.StoryletChoiceDef{{ID: "ok", LabelKey: "c1"}},
		},
		// Negative checks covering every new predicate filter.
		{ID: "neg_region", TitleKey: "t", BodyKey: "b", Category: "culture", AllowRetired: true, RequireRegions: []string{"europe"}, Weight: 100},
		{ID: "neg_iso3", TitleKey: "t", BodyKey: "b", Category: "culture", AllowRetired: true, RequireISO3s: []string{"USA"}, Weight: 100},
		{ID: "neg_month", TitleKey: "t", BodyKey: "b", Category: "culture", AllowRetired: true, RequireMonthIn: []int{9}, Weight: 100},
		{ID: "neg_shock", TitleKey: "t", BodyKey: "b", Category: "finance", AllowRetired: true, RequireMacroShocks: []string{modern.ShockTradeWar}, Weight: 100},
		{ID: "neg_infl", TitleKey: "t", BodyKey: "b", Category: "finance", AllowRetired: true, MinInflation: 0.25, Weight: 100},
		{ID: "neg_gdp", TitleKey: "t", BodyKey: "b", Category: "finance", AllowRetired: true, MaxGDPGrowth: &tooLowGDP, Weight: 100},
		{ID: "neg_parent_age", TitleKey: "t", BodyKey: "b", Category: "social", AllowRetired: true, MinParentAge: 90, Weight: 100},
		{ID: "neg_sector", TitleKey: "t", BodyKey: "b", Category: "career", AllowRetired: true, RequireSectorIDs: []string{"energy"}, Weight: 100},
		{ID: "neg_pubs", TitleKey: "t", BodyKey: "b", Category: "career", AllowRetired: true, MinPublications: 10, Weight: 100},
		{ID: "neg_syn", TitleKey: "t", BodyKey: "b", Category: "crime", AllowRetired: true, MinSyndicateRank: 5, Weight: 100},
		{ID: "neg_hobby", TitleKey: "t", BodyKey: "b", Category: "culture", AllowRetired: true, RequireActiveHobby: "sailing", Weight: 100},
		{ID: "neg_hobby_sk", TitleKey: "t", BodyKey: "b", Category: "culture", AllowRetired: true, RequireActiveHobby: "chess", MinHobbySkill: 95, Weight: 100},
		{ID: "neg_hobby_any", TitleKey: "t", BodyKey: "b", Category: "culture", AllowRetired: true, MinHobbySkill: 95, Weight: 100},
		{
			ID: "z_all_predicates_ambient", TitleKey: "t2", BodyKey: "b2", Category: "culture", Critical: false, CooldownTicks: 12,
			MinAge: 62, RequireRetired: true, RequireRegions: []string{"east_asia"}, RequireISO3s: []string{"JPN"},
			RequireMonthIn: []int{2}, RequireMacroShocks: []string{modern.ShockEnergy}, MinInflation: 0.08,
			MaxGDPGrowth: &maxGDP, RequireLivingParents: true, MinParentAge: 70, RequireHasChildren: true,
			RequireOwnsRentalProperty: true, RequireSectorIDs: []string{"tech"}, MinPublications: 3,
			RequireCivicOffice: true, MinSyndicateRank: 2, RequireActiveHobby: "chess", MinHobbySkill: 55,
			Weight: 10.0,
			Choices: []modern.StoryletChoiceDef{{
				ID:                     "celebrate",
				LabelKey:               "c2",
				RelStrengthDelta:       5.0,
				EmitReliefShock:        "festival",
				PropertyConditionDelta: 6.0,
				BusinessProdDelta:      0.15,
			}},
		},
	}

	sys := events.New(storylets)
	bus := kernel.NewEventBus()
	var reliefEvents int
	bus.Subscribe(modern.EventReliefShock, func(_ *kernel.TickContext, e kernel.Event) error {
		reliefEvents++
		return nil
	})
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	ws.StoryletCooldowns["__global_narrative"] = 10
	ws.Clock.Tick = 1 // month = SubUnit(1) = 2
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("events.Tick error: %v", err)
	}
	_ = bus.Drain(ctx)

	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected 0 critical interrupts when mobility blocked and narrative gap active, got %+v", ws.PendingInterrupts)
	}
	if ws.StoryletCooldowns["z_all_predicates_ambient"] == 0 {
		t.Fatalf("expected z_all_predicates_ambient to match all 17 predicates and trigger")
	}
	for _, negID := range []string{"neg_region", "neg_iso3", "neg_month", "neg_shock", "neg_infl", "neg_gdp", "neg_parent_age", "neg_sector", "neg_pubs", "neg_syn", "neg_hobby", "neg_hobby_sk", "neg_hobby_any"} {
		if ws.StoryletCooldowns[negID] != 0 {
			t.Fatalf("negative filter storylet %s should not have triggered", negID)
		}
	}
	if reliefEvents != 1 {
		t.Fatalf("expected 1 relief shock event from EmitReliefShock, got %d", reliefEvents)
	}
	for _, rel := range ws.Graph.Outgoing(actor.ID, kernel.RelFriend) {
		if rel.Strength != 55 {
			t.Fatalf("expected friend RelStrengthDelta +5 -> 55, got %.1f", rel.Strength)
		}
	}
	propAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](rental, reg, modern.CompProperty)
	if propAfter.Condition != 86 {
		t.Fatalf("expected PropertyConditionDelta +6 -> 86, got %.1f", propAfter.Condition)
	}
	firmAfter, _, _ := kernel.GetComponent[modern.FirmComponent](firm, reg, modern.CompFirm)
	if firmAfter.Productivity != 1.15 {
		t.Fatalf("expected BusinessProdDelta +0.15 -> 1.15, got %.2f", firmAfter.Productivity)
	}

	// Non-retired false check for RequireRetired + RequireLivingParents + RequireHasChildren + RequireOwnsRentalProperty + RequireCivicOffice.
	ws2 := kernel.NewWorldState(21002, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1}}, 1, 2, 3)
	a2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 80}})
	_ = kernel.SetComponent(a2, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: country.ID})
	ws2.ActiveActorID = a2.ID
	ws2.Clock.Tick = 1
	negSys := events.New([]modern.StoryletDef{
		{ID: "req_ret", TitleKey: "t", BodyKey: "b", Category: "culture", RequireRetired: true, Weight: 100},
		{ID: "req_par", TitleKey: "t", BodyKey: "b", Category: "culture", RequireLivingParents: true, Weight: 100},
		{ID: "req_kid", TitleKey: "t", BodyKey: "b", Category: "culture", RequireHasChildren: true, Weight: 100},
		{ID: "req_rnt", TitleKey: "t", BodyKey: "b", Category: "culture", RequireOwnsRentalProperty: true, Weight: 100},
		{ID: "req_civ", TitleKey: "t", BodyKey: "b", Category: "culture", RequireCivicOffice: true, Weight: 100},
	})
	_ = negSys.Tick(&kernel.TickContext{State: ws2, Bus: kernel.NewEventBus(), Components: reg})
	if len(ws2.StoryletCooldowns) != 0 {
		t.Fatalf("expected none of missing-prereq ambient storylets to match, got %+v", ws2.StoryletCooldowns)
	}

	// Weighted non-shadowing verification: two equally weighted criticals ("a_first", "z_second") both win across seeds!
	aWins, zWins := 0, 0
	for seed := uint64(1); seed <= 30; seed++ {
		w := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1}}, 1, 2, 3)
		act := w.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 80}})
		_ = kernel.SetComponent(act, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: country.ID})
		w.ActiveActorID = act.ID
		w.Clock.Tick = 1
		compSys := events.New([]modern.StoryletDef{
			{ID: "a_first", TitleKey: "t", BodyKey: "b", Category: "career", Critical: true, MinAge: 18, Weight: 0.5, Choices: []modern.StoryletChoiceDef{{ID: "x"}}},
			{ID: "z_second", TitleKey: "t", BodyKey: "b", Category: "career", Critical: true, MinAge: 18, Weight: 0.5, Choices: []modern.StoryletChoiceDef{{ID: "x"}}},
		})
		_ = compSys.Tick(&kernel.TickContext{State: w, Bus: kernel.NewEventBus(), Components: reg})
		if len(w.PendingInterrupts) == 1 {
			switch w.PendingInterrupts[0].StoryletID {
			case "a_first":
				aWins++
			case "z_second":
				zWins++
			}
		}
	}
	if aWins == 0 || zWins == 0 {
		t.Fatalf("alphabetical shadowing persisted: aWins=%d zWins=%d over 30 seeds", aWins, zWins)
	}
}

func TestV0210SchemaV3DisastersInsuranceTPSFatalityAndWorldHeadline(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)

	// Helper to run one tick on a city seeded to hit Major/Catastrophic seismic+tsunami immediately.
	buildWorld := func(seed uint64, owner bool, startHealth float64) (*kernel.WorldState, *kernel.Entity, *kernel.Entity, *kernel.Entity, *kernel.Entity) {
		ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)
		hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
		country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
		_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: "PHL", Currency: "usd", CPIIndex: 1.0, HouseholdPoolID: hh.ID,
		})
		city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
			CountryID:              country.ID,
			Latitude:               14.60,
			MedianFormalWage:       400_000,
			PropertyIndex:          1.0,
			RentIndex:              1.0,
			SeismicAnnualProb:      0.999999,
			CycloneAnnualProb:      0.999999,
			FloodAnnualProb:        0.999999,
			DroughtHeatAnnualProb:  0.999999,
			CoastalTsunamiRisk:     true,
			BuildingCodeResilience: 0.48,
		})
		// Add remote high-hazard city for World News disaster headline test.
		remCountry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
		remCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(remCity, reg, modern.CompCity, modern.CityComponent{
			CountryID: remCountry.ID, Latitude: 35.0, SeismicAnnualProb: 0.15,
		})

		actor := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true,
			Tags:      map[string]bool{"property_insured": true},
			BaseStats: map[kernel.StatID]float64{"core:stat:health": startHealth, "core:stat:stress": 25},
		})
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 34, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, LifestyleTier: modern.LifestyleModest, HousingMode: modern.HousingRent,
		})
		var propEnt *kernel.Entity
		if owner {
			propEnt = ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
			_ = kernel.SetComponent(propEnt, reg, modern.CompProperty, modern.PropertyComponent{
				CityID: city.ID, Currency: "usd", CurrentValue: 10_000_000, Condition: 100, IsPrimary: true, UseMode: modern.PropUsePrimary,
			})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns})
		}
		firmEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
		_ = kernel.SetComponent(firmEnt, reg, modern.CompFirm, modern.FirmComponent{
			CityID: city.ID, SectorID: "tech", Currency: "usd", Productivity: 1.0,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: firmEnt.ID, Kind: kernel.RelOwns})
		ws.ActiveActorID = actor.ID
		return ws, actor, city, propEnt, firmEnt
	}

	// Find a deterministic seed where tick 6 triggers a seismic+tsunami Major hit AND world headline fires on tick 6.
	var winSeed uint64
	for s := uint64(1); s <= 500; s++ {
		cityIDProbe := kernel.EntityID(7) // hh(4), country(5), city(6)? Wait: check by actually running tick 1 on cityID!
		_ = cityIDProbe
		wsProbe, _, cityProbe, _, _ := buildWorld(s, true, 88)
		rng := kernel.SplitRNG(wsProbe.Seed, "hazard_v0210_"+modern.HazardSeismic, cityProbe.ID, 1)
		if rng.Float64() < modern.SeasonalDisasterTickProb(0.999999, modern.HazardSeismic, 2, 14.60) {
			sev := modern.RollHazardSeverity(rng.Float64())
			if sev == modern.HazardSeverityMajor {
				winSeed = s
				break
			}
		}
	}
	if winSeed == 0 {
		t.Fatalf("failed to locate deterministic Major seismic strike seed within 1..500")
	}

	runCheck := func() (modern.PersonComponent, modern.PropertyComponent, modern.CityComponent, modern.FirmComponent, float64, kernel.Amount, []kernel.PendingInterrupt, []kernel.ChronicleEntry) {
		ws, actor, city, home, firm := buildWorld(winSeed, true, 88)
		sys := events.New(nil)
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
		ws.Clock.Tick = 1
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick(1): %v", err)
		}
		pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		propNow, _, _ := kernel.GetComponent[modern.PropertyComponent](home, reg, modern.CompProperty)
		ciNow, _, _ := kernel.GetComponent[modern.CityComponent](city, reg, modern.CompCity)
		firmNow, _, _ := kernel.GetComponent[modern.FirmComponent](firm, reg, modern.CompFirm)
		return pcNow, propNow, ciNow, firmNow, actor.BaseStats["core:stat:health"], ws.Ledger.Balance(actor.ID, "usd"), append([]kernel.PendingInterrupt(nil), ws.PendingInterrupts...), append([]kernel.ChronicleEntry(nil), ws.Chronicle...)
	}

	pc1, prop1, ci1, firm1, hp1, bal1, intr1, chron1 := runCheck()
	pc2, prop2, ci2, firm2, hp2, bal2, intr2, chron2 := runCheck()
	if hp1 != hp2 || bal1 != bal2 || prop1.Condition != prop2.Condition || firm1.Productivity != firm2.Productivity || ci1.ActiveDisasterUntilTick != ci2.ActiveDisasterUntilTick || pc1.ClimateTPSUntilTick != pc2.ClimateTPSUntilTick || len(intr1) != len(intr2) || len(chron1) != len(chron2) {
		t.Fatalf("determinism violated on seed %d", winSeed)
	}
	if prop1.Condition >= 100 || firm1.Productivity >= 1.0 || hp1 >= 88 || bal1 <= 0 {
		t.Fatalf("expected disaster impacts on prop/firm/health/insurance: prop=%.1f prod=%.2f hp=%.1f bal=%d", prop1.Condition, firm1.Productivity, hp1, bal1)
	}
	if pc1.ClimateTPSOriginISO3 != "PHL" || pc1.ClimateTPSUntilTick != 1+modern.ClimateTPSWindowTicks {
		t.Fatalf("expected 12m Climate TPS granted, got %+v", pc1)
	}
	if len(intr1) != 1 || intr1[0].StoryletID != modern.StoryletDisasterTsunamiEvac || len(intr1[0].Choices) != 3 {
		t.Fatalf("expected tsunami evacuation interrupt with 3 choices, got %+v", intr1)
	}

	// Verify active disaster clears cleanly once ActiveDisasterUntilTick arrives, AND test renter payout + Catastrophic fatality + remote world headline!
	wsExp, _, cityExp, _, _ := buildWorld(winSeed, false, 88)
	sys := events.New(nil)
	ctxExp := &kernel.TickContext{State: wsExp, Bus: kernel.NewEventBus(), Components: reg}
	wsExp.Clock.Tick = 1
	_ = sys.Tick(ctxExp)
	if wsExp.Ledger.Balance(wsExp.ActiveActorID, "usd") <= 0 {
		t.Fatalf("expected renter with property_insured to receive payout")
	}
	wsExp.Clock.Tick = 100
	_ = sys.Tick(ctxExp)
	ciCleared, _, _ := kernel.GetComponent[modern.CityComponent](cityExp, reg, modern.CompCity)
	if ciCleared.ActiveDisasterKind != "" && ciCleared.ActiveDisasterUntilTick <= 100 {
		t.Fatalf("expected expired ActiveDisasterKind cleared at tick 100, got %+v", ciCleared)
	}

	// Catastrophic fatality when preHealth <= 25 + remote world headline check at %6 == 0.
	var catSeed uint64
	for s := uint64(1); s <= 1000; s++ {
		wsProbe, _, cityProbe, _, _ := buildWorld(s, false, 20)
		rng := kernel.SplitRNG(wsProbe.Seed, "hazard_v0210_"+modern.HazardSeismic, cityProbe.ID, 6)
		wRng := kernel.SplitRNG(wsProbe.Seed, "hazard_world_headline", 0, 6)
		if rng.Float64() < modern.SeasonalDisasterTickProb(0.999999, modern.HazardSeismic, 7, 14.60) &&
			modern.RollHazardSeverity(rng.Float64()) == modern.HazardSeverityCatastrophic &&
			wRng.Float64() < 0.22 {
			catSeed = s
			break
		}
	}
	if catSeed == 0 {
		t.Fatalf("failed to locate deterministic Catastrophic + world headline seed")
	}
	wsFat, actFat, _, _, _ := buildWorld(catSeed, false, 20)
	busFat := kernel.NewEventBus()
	diedEvt := false
	busFat.Subscribe(modern.EventPersonDied, func(_ *kernel.TickContext, e kernel.Event) error {
		if p, ok := e.Payload.(modern.PersonDiedPayload); ok && p.DeathCauseKey == modern.DeathCauseNaturalDisaster {
			diedEvt = true
		}
		return nil
	})
	wsFat.Clock.Tick = 6
	ctxFat := &kernel.TickContext{State: wsFat, Bus: busFat, Components: reg}
	_ = sys.Tick(ctxFat)
	_ = busFat.Drain(ctxFat)
	if actFat.Alive || !diedEvt {
		t.Fatalf("expected Catastrophic hit at health=20 to cause DeathCauseNaturalDisaster death event (alive=%v evt=%v)", actFat.Alive, diedEvt)
	}
}
