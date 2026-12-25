package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func TestHouseholdBandwidthBurnoutBankruptcyVisibilityAndAging(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(13, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, MonthlyDepthUSD: 10_000_000,
	})

	// 1. Overloaded actor -> exceeds 100 bandwidth slots -> ChronicBurnout after 3 ticks + max-stress debuff -> recovery.
	alice := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 80, "core:stat:stress": 75, "core:stat:credit_score": 700,
	}})
	ws.ActiveActorID = alice.ID
	ws.Focus = kernel.FocusGrindCareer
	_ = ws.Ledger.Mint(0, alice.ID, "usd", 500_000_000, "wealthy") // $5M > $2M visibility threshold
	_ = kernel.SetComponent(alice, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 18, BirthTick: -216, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, LifestyleTier: modern.LifestyleLuxury,
	})
	_ = kernel.SetComponent(alice, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99, BandwidthCost: 60})
	// Attach 2 unmanaged properties + 1 owned business + 1 upkeep item -> BW well > 100!
	p1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(p1, reg, modern.CompProperty, modern.PropertyComponent{CityID: city.ID, Currency: "usd", PurchasePrice: 30_000_000, CurrentValue: 30_000_000, IsPrimary: true})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: p1.ID, Kind: kernel.RelOwns})
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, Currency: "usd", PlayerOwned: true, HasGM: false})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: biz.ID, Kind: kernel.RelOwns})
	item := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(item, reg, modern.CompItem, modern.ItemComponent{DefID: "car", Currency: "usd", PurchasePrice: 1_000_000, UpkeepMonthly: 20_000})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: item.ID, Kind: kernel.RelOwns})

	// 2. Broke actor with 2 large arrears contracts -> playable 3-year bankruptcy.
	bob := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 70, "core:stat:stress": 30, "core:stat:credit_score": 680,
	}})
	_ = kernel.SetComponent(bob, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 18, BirthTick: -216, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, LifestyleTier: modern.LifestyleFrugal,
	})
	ws.Contracts.Add(kernel.Contract{Kind: "card1", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt, Payer: bob.ID, Payee: hh.ID, Resource: "usd", Amount: 100_000, ArrearsAmount: 1_000_000, Active: true})
	ws.Contracts.Add(kernel.Contract{Kind: "card2", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt, Payer: bob.ID, Payee: hh.ID, Resource: "usd", Amount: 100_000, ArrearsAmount: 1_000_000, Active: true})

	// 3. Elderly actor aging increment without crashing household tick.
	elder := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 50, "core:stat:stress": 10,
	}})
	_ = kernel.SetComponent(elder, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 105, BirthTick: -1260, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, LifestyleTier: modern.LifestyleComfortable,
	})

	bus := kernel.NewEventBus()
	sys := household.New()
	sys.Subscribe(bus)
	if sys.Name() != "household" || sys.Phase() != kernel.PhasePlayer {
		t.Fatal("unexpected household metadata")
	}
	bankruptSeen := false
	bus.Subscribe(modern.EventEntityBankrupt, func(_ *kernel.TickContext, _ kernel.Event) error {
		bankruptSeen = true
		return nil
	})
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	for i := 0; i < 4; i++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("household tick %d: %v", i, err)
		}
		_ = bus.Drain(ctx)
		ws.Clock.Tick++
	}
	pcAlice, _, _ := kernel.GetComponent[modern.PersonComponent](alice, reg, modern.CompPerson)
	if !pcAlice.ChronicBurnout {
		t.Fatalf("expected ChronicBurnout after 3+ overloaded ticks, bw=%d strain=%d", pcAlice.BandwidthUsed, pcAlice.StrainLevel)
	}
	if !bankruptSeen {
		t.Fatal("expected EventEntityBankrupt for insolvent bob")
	}
	if pcElder, okE, _ := kernel.GetComponent[modern.PersonComponent](elder, reg, modern.CompPerson); !okE || pcElder.AgeYears < 105 {
		t.Fatalf("expected elder AgeYears tracked cleanly, got %+v ok=%v", pcElder, okE)
	}

	// Test recovery clears ChronicBurnout once load drops & FocusRecover runs.
	_ = kernel.SetComponent(alice, reg, modern.CompCareer, modern.CareerComponent{})
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{PlayerOwned: true, HasGM: true})
	ws.Focus = kernel.FocusRecover
	alice.BaseStats["core:stat:stress"] = 35
	alice.BaseStats["core:stat:health"] = 90
	_ = sys.Tick(ctx)
	pcAlice, _, _ = kernel.GetComponent[modern.PersonComponent](alice, reg, modern.CompPerson)
	if pcAlice.ChronicBurnout {
		t.Fatal("expected ChronicBurnout to clear on recovery with low stress and bw <= 90")
	}

	// Test capital visibility audit hazard across monthly checks while healthy ($10M+ Tier-3 hazard).
	_ = ws.Ledger.Mint(0, alice.ID, "usd", 500_000_000, "tier3_wealth")
	for m := 1; m <= 600; m++ {
		ws.Clock.Tick = kernel.Tick(10 + m)
		alice.BaseStats["core:stat:health"] = 90
		_ = sys.Tick(ctx)
		_ = bus.Drain(ctx)
		pcAlice, _, _ = kernel.GetComponent[modern.PersonComponent](alice, reg, modern.CompPerson)
		if pcAlice.AuditCount > 0 {
			break
		}
	}
	if pcAlice.AuditCount == 0 {
		t.Fatal("expected at least one capital visibility audit for $10M net worth over 600 monthly checks")
	}

	// Test redenomination rescaling of items (properties are rescaled solely by housing.System).
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: "bad"})
	_ = bus.Drain(ctx)
	itemAfter, _, _ := kernel.GetComponent[modern.ItemComponent](item, reg, modern.CompItem)
	if itemAfter.PurchasePrice != 1_000 {
		t.Fatalf("expected item purchase price rescaled /1000 (1M -> 1k), got %d", itemAfter.PurchasePrice)
	}
}

func TestHouseholdChildhoodSchoolingComingOfAgeAndLivingCosts(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(19, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cc := modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, HouseholdPoolID: hh.ID}
	_ = kernel.SetComponent(country, reg, modern.CompCountry, cc)
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	ci := modern.CityComponent{CountryID: country.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.1, RentIndex: 1.2, MonthlyDepthUSD: 10_000_000}
	_ = kernel.SetComponent(city, reg, modern.CompCity, ci)

	// Verify EstimateMonthlyLivingCost across age/tier/ownership combinations.
	r0, l0, t0 := household.EstimateMonthlyLivingCost(ws, ci, cc, modern.PersonComponent{AgeYears: 10}, false)
	if r0 != 0 || l0 != 0 || t0 != 0 {
		t.Fatalf("expected zero living cost for minor, got %d/%d/%d", r0, l0, t0)
	}
	_, _, frugal := household.EstimateMonthlyLivingCost(ws, ci, cc, modern.PersonComponent{AgeYears: 25, LifestyleTier: modern.LifestyleFrugal}, false)
	rRent, _, modest := household.EstimateMonthlyLivingCost(ws, ci, cc, modern.PersonComponent{AgeYears: 25, LifestyleTier: modern.LifestyleModest}, false)
	rOwn, _, modestOwn := household.EstimateMonthlyLivingCost(ws, ci, cc, modern.PersonComponent{AgeYears: 25, LifestyleTier: modern.LifestyleModest}, true)
	_, _, comf := household.EstimateMonthlyLivingCost(ws, ci, cc, modern.PersonComponent{AgeYears: 25, LifestyleTier: modern.LifestyleComfortable}, false)
	_, _, lux := household.EstimateMonthlyLivingCost(ws, ci, cc, modern.PersonComponent{AgeYears: 25, LifestyleTier: modern.LifestyleLuxury}, false)
	if frugal >= modest || modest >= comf || comf >= lux || rOwn >= rRent || modestOwn >= modest {
		t.Fatalf("unexpected living cost ordering: frugal=%d modest=%d own=%d comf=%d lux=%d", frugal, modest, modestOwn, comf, lux)
	}

	// Step a newborn from Age 0 through Age 6 (school start) to Age 18 (coming-of-age gift & JournalHistory).
	kid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 95, "core:stat:stress": 5, "core:stat:education": 0,
	}})
	ws.ActiveActorID = kid.ID
	ws.Focus = kernel.FocusUpskill
	_ = kernel.SetComponent(kid, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 0, BirthTick: 0, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, LifestyleTier: modern.LifestyleModest,
	})

	sys := household.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	for tick := 0; tick <= 216; tick++ {
		ws.Clock.Tick = kernel.Tick(tick)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("kid tick %d: %v", tick, err)
		}
	}
	pcKid, _, _ := kernel.GetComponent[modern.PersonComponent](kid, reg, modern.CompPerson)
	if pcKid.AgeYears != 18 || kid.BaseStats["core:stat:education"] < 24 || kid.BaseStats["core:stat:education"] >= 65 ||
		kid.BaseStats["core:stat:stress"] < 10 || ws.Ledger.Balance(kid.ID, "usd") <= 0 || len(pcKid.JournalHistory) < 50 {
		t.Fatalf("unexpected Age-18 graduation state: age=%d edu=%.1f stress=%.1f cash=%d hist=%d",
			pcKid.AgeYears, kid.BaseStats["core:stat:education"], kid.BaseStats["core:stat:stress"], ws.Ledger.Balance(kid.ID, "usd"), len(pcKid.JournalHistory))
	}
}

func TestHouseholdHealthComponentIntegration(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(31, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 79.1, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, RentIndex: 1.0,
	})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})

	workerSab := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 85, "core:stat:stress": 30,
	}})
	_ = ws.Ledger.Mint(0, workerSab.ID, "usd", 5_000_000, "init")
	_ = kernel.SetComponent(workerSab, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, LifestyleTier: modern.LifestyleModest,
		Innate: modern.DefaultInnateAttributes(),
	})
	_ = kernel.SetComponent(workerSab, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, CareerDefID: "software_engineer", MonthlySalary: 500_000, BandwidthCost: 45,
	})
	_ = kernel.SetComponent(workerSab, reg, modern.CompHealth, modern.HealthComponent{
		SabbaticalUntilTick: ws.Clock.Tick + 3,
		TherapyActive:       true,
		Pets:                []modern.PetRecord{{ID: "pet_1", Species: "dog", NameKey: "modern.pet.name.dog.0"}},
		Injury:              &modern.InjuryCondition{Kind: "sprain_minor", Severity: "minor", MonthsLeft: 1, BandwidthPen: 5},
		Chronics:            []modern.ChronicCondition{{Kind: "copd", Stage: "uncontrolled"}},
	})

	sys := household.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick: %v", err)
	}
	pcSab, _, _ := kernel.GetComponent[modern.PersonComponent](workerSab, reg, modern.CompPerson)
	// Sabbatical waives 45 job BW, leaving: 15 admin + 5 modest + 4 therapy + 3 pet + 5 injury = 32 BW.
	if pcSab.BandwidthUsed != 32 {
		t.Fatalf("expected BW 32 with waived job + therapy/pet/injury, got %d", pcSab.BandwidthUsed)
	}
	if pcSab.BandwidthCap != 92 {
		t.Fatalf("expected uncontrolled COPD BWCap 92 (100-8), got %d", pcSab.BandwidthCap)
	}
}

func TestHouseholdSoftCapSchoolingAndChildhoodTalentDiscovery(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 100_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, RentIndex: 1.0,
	})

	// Prodigy child starts with 2 latent congenital traits (prodigy, lucky), unrevealed at birth.
	prodigy := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 95, "core:stat:stress": 5, "core:stat:education": 0,
	}})
	ws.ActiveActorID = prodigy.ID
	_ = kernel.SetComponent(prodigy, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           0,
		BirthTick:          0,
		ResidenceCountryID: country.ID,
		ResidenceCityID:    city.ID,
		LifestyleTier:      modern.LifestyleModest,
		Innate:             modern.InnateAttributes{Intellect: 17, Physique: 10, Charisma: 10, Willpower: 12, Luck: 14},
		CongenitalTraits:   []string{modern.CongProdigy, modern.CongLucky},
		RevealedCongenital: nil,
	})

	// Deliberate learner peer with INT=5 and slow_learner.
	slow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 95, "core:stat:stress": 5, "core:stat:education": 0,
	}})
	_ = kernel.SetComponent(slow, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           0,
		BirthTick:          0,
		ResidenceCountryID: country.ID,
		ResidenceCityID:    city.ID,
		LifestyleTier:      modern.LifestyleModest,
		Innate:             modern.InnateAttributes{Intellect: 5, Physique: 10, Charisma: 10, Willpower: 10, Luck: 10},
		CongenitalTraits:   []string{modern.CongSlowLearner},
	})

	sys := household.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Age 0..4 (ticks 0..59): latent traits must stay hidden (Fog of Birth).
	for tick := 0; tick < 60; tick++ {
		ws.Clock.Tick = kernel.Tick(tick)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
	}
	pcAge4, _, _ := kernel.GetComponent[modern.PersonComponent](prodigy, reg, modern.CompPerson)
	if len(pcAge4.RevealedCongenital) != 0 {
		t.Fatalf("expected latent traits hidden before age 5, got %v", pcAge4.RevealedCongenital)
	}

	// Age 5..14 (ticks 60..168): both latent traits must reveal organically with chronicle entries.
	for tick := 60; tick <= 168; tick++ {
		ws.Clock.Tick = kernel.Tick(tick)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
	}
	pcAge14, _, _ := kernel.GetComponent[modern.PersonComponent](prodigy, reg, modern.CompPerson)
	if len(pcAge14.RevealedCongenital) != 2 {
		t.Fatalf("expected both latent traits revealed by age 14, got %v", pcAge14.RevealedCongenital)
	}
	discovered := 0
	for _, entry := range ctx.NewChronicle {
		if entry.Text.Key == "modern.chron.talent_discovered" {
			discovered++
		}
	}
	if discovered != 2 {
		t.Fatalf("expected 2 talent_discovered chronicle entries, got %d", discovered)
	}

	// Run through Age 18: prodigy must outpace slow_learner substantially in passive schooling.
	for tick := 169; tick <= 216; tick++ {
		ws.Clock.Tick = kernel.Tick(tick)
		_ = sys.Tick(ctx)
	}
	if prodigy.BaseStats["core:stat:education"] <= slow.BaseStats["core:stat:education"]+10 {
		t.Fatalf("expected prodigy education (%.1f) >> slow_learner (%.1f)",
			prodigy.BaseStats["core:stat:education"], slow.BaseStats["core:stat:education"])
	}
}

func TestHouseholdPerCountrySchoolEnrollmentDegreesAndChildUni(t *testing.T) {
	t.Parallel()

	// 1. Verify per-country schooling disparity across 120 simulated Age-6 rolls: Germany >> Nigeria low-income.
	runEnrollmentCohort := func(primaryRate, childLab float64, wealthTier, plan string) int {
		enrolled := 0
		for seed := uint64(1); seed <= 120; seed++ {
			reg := kernel.NewComponentRegistry()
			_ = modern.RegisterAll(reg)
			ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
				{ID: "usd", Symbol: "$", BaseFX: 1.0},
			}, 1, 2, 3)
			country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
			_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
				ISO3: "TST", Currency: "usd", CPIIndex: 1.0,
				PrimaryEnrollRate: primaryRate, SecondaryEnrollRate: primaryRate * 0.85,
				TertiaryEnrollRate: 0.60, ChildLabourRate: childLab,
			})
			city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
			_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 200_000})
			kid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 95}})
			ws.ActiveActorID = kid.ID
			_ = kernel.SetComponent(kid, reg, modern.CompPerson, modern.PersonComponent{
				AgeYears: 5, BirthTick: 0, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
				StartingWealthTier: wealthTier, ChildSchoolPlan: plan, SchoolStatus: modern.SchoolStatusNotYet,
			})
			ws.Clock.Tick = 72 // Age 6 birthday crossing
			sys := household.New()
			_ = sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg})
			pc, _, _ := kernel.GetComponent[modern.PersonComponent](kid, reg, modern.CompPerson)
			if pc.PrimaryEnrolled {
				enrolled++
			}
		}
		return enrolled
	}

	deuEnrolled := runEnrollmentCohort(0.99, 0.01, "middle", modern.ChildSchoolPublic)
	ngaLowEnrolled := runEnrollmentCohort(0.68, 0.31, "bottom", modern.ChildSchoolPublic)
	ngaPrivateEnrolled := runEnrollmentCohort(0.68, 0.31, "bottom", modern.ChildSchoolPrivate)
	if deuEnrolled < 110 || ngaLowEnrolled > 85 || ngaLowEnrolled < 20 || ngaPrivateEnrolled <= ngaLowEnrolled+15 {
		t.Fatalf("unexpected schooling enrollment rates out of 120: deu=%d ngaLow=%d ngaPriv=%d",
			deuEnrolled, ngaLowEnrolled, ngaPrivateEnrolled)
	}

	// 2. Verify active degree countdown graduates and child university roll works cleanly.
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(88, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 100_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, HouseholdPoolID: hh.ID,
		PrimaryEnrollRate: 0.99, SecondaryEnrollRate: 0.98, TertiaryEnrollRate: 0.85,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 500_000})

	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 90, "core:stat:stress": 10, "core:stat:education": 50,
	}})
	ws.ActiveActorID = parent.ID
	_ = kernel.SetComponent(parent, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, BirthTick: -480, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		LifestyleTier: modern.LifestyleModest, EnrolledDegree: modern.DegreeVocational, DegreeMonthsLeft: 2,
	})

	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 95, "core:stat:stress": 5, "core:stat:education": 72,
	}})
	_ = kernel.SetComponent(child, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 17, BirthTick: -214, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		PrimaryEnrolled: true, PrimaryCompleted: true, SecondaryEnrolled: true, SchoolStatus: modern.SchoolStatusEnrolled,
		ChildSchoolPlan:  modern.ChildSchoolPrivate,
		Innate:           modern.InnateAttributes{Intellect: 16, Physique: 10, Charisma: 12, Willpower: 12, Luck: 14},
		CongenitalTraits: []string{modern.CongProdigy},
	})
	ws.Graph.Add(kernel.Relation{From: parent.ID, To: child.ID, Kind: kernel.RelChild, Strength: 90})

	sys := household.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	for tick := 1; tick <= 3; tick++ {
		ws.Clock.Tick = kernel.Tick(tick)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
	}
	pAfter, _, _ := kernel.GetComponent[modern.PersonComponent](parent, reg, modern.CompPerson)
	if !modern.HasDegree(pAfter.Degrees, modern.DegreeVocational) || pAfter.EnrolledDegree != "" {
		t.Fatalf("expected parent to graduate Vocational degree, got degrees=%v enrolled=%q", pAfter.Degrees, pAfter.EnrolledDegree)
	}
	cAfter, _, _ := kernel.GetComponent[modern.PersonComponent](child, reg, modern.CompPerson)
	if !cAfter.SecondaryCompleted || cAfter.EnrolledDegree != modern.DegreeBachelors {
		t.Fatalf("expected high-aptitude private-schooled child admitted to university at Age 18, got secComp=%v degree=%q",
			cAfter.SecondaryCompleted, cAfter.EnrolledDegree)
	}
	if len(cAfter.JobBoardDefIDs) != 0 {
		t.Fatalf("expected Age-18 coming-of-age JobBoardDefIDs to start empty until searched, got %v", cAfter.JobBoardDefIDs)
	}

	// Verify WithCatalog refreshes populated/active JobBoardDefIDs upon graduation!
	gradActor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 85, "core:stat:stress": 20, "core:stat:education": 72, "core:stat:reputation": 25,
	}})
	ws.ActiveActorID = gradActor.ID
	_ = kernel.SetComponent(gradActor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 22, BirthTick: -264, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		LifestyleTier: modern.LifestyleModest, SchoolStatus: modern.SchoolStatusCompleted,
		EnrolledDegree: modern.DegreeProfessional, EnrolledMajor: "law_jurisprudence",
		EnrolledCountryISO3: "USA", DegreeMonthsLeft: 1,
		JobSearchActive: true, JobBoardDefIDs: []string{"retail_associate"},
	})
	sysWithCat := household.New().WithCatalog(
		[]modern.CareerDef{
			{ID: "retail_associate", SectorID: "consumer", TrackID: "consumer", Branch: modern.BranchCore, Rung: 1, MinEducation: 15},
			{ID: "junior_legal_associate", SectorID: "legal", TrackID: "law", Branch: modern.BranchCore, Rung: 2, RequiredDegree: modern.DegreeProfessional, RequiredMajors: []string{"law_jurisprudence"}, MajorGateMode: modern.MajorGateHard, MinEducation: 52},
		},
		[]modern.FacultyDef{{ID: "law_jurisprudence", FavoredTracks: []string{"law", "finance"}}},
	)
	ws.Clock.Tick = 10
	if err := sysWithCat.Tick(ctx); err != nil {
		t.Fatalf("graduation refresh tick: %v", err)
	}
	gAfter, _, _ := kernel.GetComponent[modern.PersonComponent](gradActor, reg, modern.CompPerson)
	if len(gAfter.JobBoardDefIDs) == 0 || gAfter.JobBoardDefIDs[0] != "junior_legal_associate" {
		t.Fatalf("expected graduation to refresh JobBoardDefIDs with junior_legal_associate first, got %v", gAfter.JobBoardDefIDs)
	}
}

func TestHouseholdBirthdayEarnedTraitsBurnoutWearAndCalibratedRecovery(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(91, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 100_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 400_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 90, "core:stat:stress": 20, "core:stat:education": 72, "core:stat:reputation": 35,
	}})
	ws.ActiveActorID = actor.ID
	ws.Focus = kernel.FocusRecover
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 6_000_000, "savings")
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, BirthTick: -299, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		LifestyleTier: modern.LifestyleModest, SchoolStatus: modern.SchoolStatusCompleted,
		Degrees: []string{modern.DegreeBachelors},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99, Rung: 2, TenureMonths: 24})
	// Own market shares, bond, business, and rental property to exercise all updateEarnedTraits asset branches.
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{Currency: "usd", Price: 100_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 5}})
	bond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bond, reg, modern.CompBond, modern.BondHoldingComponent{Currency: "usd", Principal: 500_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bond.ID, Kind: kernel.RelOwns})
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{CityID: city.ID, Currency: "usd", CurrentValue: 1_000_000, IsPrimary: false})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})
	friend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: friend.ID, Kind: kernel.RelFriend, Strength: 70})

	sys := household.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Birthday tick (Age 24 -> 25): recomputes earned traits and logs modern.chron.earned_trait.
	ws.Clock.Tick = 1
	_ = sys.Tick(ctx)
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	for _, want := range []string{modern.EarnedScholar, modern.EarnedAthletic, modern.EarnedSociable, modern.EarnedDisciplined, modern.EarnedInvestor} {
		if !modern.HasTrait(pcAfter.EarnedTraits, want) {
			t.Fatalf("expected birthday earned trait %q, got %v", want, pcAfter.EarnedTraits)
		}
	}
	foundTraitChron := false
	for _, c := range ws.Chronicle {
		if c.Text.Key == "modern.chron.earned_trait" {
			foundTraitChron = true
			break
		}
	}
	if !foundTraitChron {
		t.Fatal("expected modern.chron.earned_trait recorded on birthday")
	}

	// Calibrated FocusRecover relief: from Stress 60, single month should NOT plummet by 6+ points.
	actor.BaseStats["core:stat:stress"] = 60
	ws.Clock.Tick = 2
	_ = sys.Tick(ctx)
	if actor.BaseStats["core:stat:stress"] < 55 || actor.BaseStats["core:stat:stress"] >= 60 {
		t.Fatalf("expected gentle calibrated FocusRecover relief (~-2..3/mo from 60), got %.2f", actor.BaseStats["core:stat:stress"])
	}

	// Burnout health-wear escalation: Stress >= 95 and ChronicBurnout erode health significantly (>3 pts/mo).
	ws.Focus = kernel.FocusGrindCareer
	actor.BaseStats["core:stat:stress"] = 98
	actor.BaseStats["core:stat:health"] = 80
	pcAfter.ChronicBurnout = true
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcAfter)
	ws.Clock.Tick = 3
	_ = sys.Tick(ctx)
	if actor.BaseStats["core:stat:health"] > 77 {
		t.Fatalf("expected severe burnout + >=95 stress health erosion (>3 pts), got %.2f", actor.BaseStats["core:stat:health"])
	}
}

func TestHouseholdWave2RedenomStressContextStipendAndChildUpkeep(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(222, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 500_000_000, "tr_init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "hh_init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cc := modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	}
	_ = kernel.SetComponent(country, reg, modern.CompCountry, cc)
	city1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city1, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, RentIndex: 1.0, MonthlyDepthUSD: 10_000_000,
	})
	city2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city2, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, RentIndex: 1.0, MonthlyDepthUSD: 10_000_000,
	})

	student := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 20, "core:stat:education": 40, "core:stat:reputation": 10},
	})
	ws.ActiveActorID = student.ID
	ws.Focus = kernel.FocusUpskill
	_ = ws.Ledger.Mint(0, student.ID, "usd", 10_000_000, "stu_cash")
	_ = ws.Modifiers.Add(kernel.Modifier{ID: "item:hobby", EntityID: student.ID, Stat: "core:stat:stress", Op: kernel.ModAdd, Value: -2.0})

	escrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, escrow.ID, "usd", 2_000_000, "trust_escrow")

	_ = kernel.SetComponent(student, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:               20,
		BirthTick:              -240,
		ResidenceCountryID:     country.ID,
		ResidenceCityID:        city1.ID,
		LifestyleTier:          modern.LifestyleComfortable,
		ChildCareTier:          modern.ChildCareDaycare,
		ActiveSideHustle:       modern.SideHustleGigDelivery,
		JobSearchActive:        true,
		EnrolledDegree:         modern.DegreeBachelors,
		EnrolledMajor:          "tech",
		EnrolledMinorMajor:     "economics",
		EnrolledCountryISO3:    "USA",
		EnrolledUniTier:        modern.UniTier1GlobalElite,
		EnrolledSeatTrack:      modern.SeatPublicBudget,
		EnrolledStipendMonthly: 80_000,
		DegreeMonthsLeft:       2,
		TherapyBufferUntilTick: 20,
		EarnedTraits:           []string{modern.EarnedResilient},
		PendingStudentLoans: []modern.DeferredStudentLoan{{
			Principal:               1_000_000,
			RepaymentThresholdLocal: 500_000,
			AnnualRate:              0.05,
			PayeeID:                 tr.ID,
			TermMonths:              120,
			Currency:                "usd",
			DegreeTier:              modern.DegreeBachelors,
		}},
		TrustFunds: []modern.TrustFundAccount{{
			ID:               "tf1",
			Kind:             "family",
			EscrowEntityID:   escrow.ID,
			Currency:         "usd",
			InitialPrincipal: 2_000_000,
			UnlockAge:        25,
			Status:           modern.TrustStatusLocked,
		}},
	})

	// Attach agency rental (vacant), self-managed rental, and distressed/rival-targeted/indebted self-managed business.
	agencyProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(agencyProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city1.ID, Currency: "usd", CurrentValue: 10_000_000, ManagedByAgency: true, VacantMonths: 2,
	})
	ws.Graph.Add(kernel.Relation{From: student.ID, To: agencyProp.ID, Kind: kernel.RelOwns})

	selfProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(selfProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city1.ID, Currency: "usd", CurrentValue: 10_000_000, ManagedByAgency: false,
	})
	ws.Graph.Add(kernel.Relation{From: student.ID, To: selfProp.ID, Kind: kernel.RelOwns})

	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city1.ID, Currency: "usd", PlayerOwned: true, HasGM: false, Headcount: 10,
		DistressStreak: 2, RivalReaction: "price_war", RivalReactionUntil: 50, DebtPrincipal: 500_000,
	})
	ws.Graph.Add(kernel.Relation{From: student.ID, To: biz.ID, Kind: kernel.RelOwns})

	// Attach minor child, co-located spouse, Age-65 retiring parent, friend, and teen worker.
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 95, "core:stat:stress": 5}})
	_ = kernel.SetComponent(child, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 3, BirthTick: -36, ResidenceCountryID: country.ID, ResidenceCityID: city1.ID})
	ws.Graph.Add(kernel.Relation{From: student.ID, To: child.ID, Kind: kernel.RelChild})

	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10}})
	_ = kernel.SetComponent(spouse, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 21, BirthTick: -252, ResidenceCountryID: country.ID, ResidenceCityID: city1.ID})
	ws.Graph.Add(kernel.Relation{From: student.ID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 80, Symmetric: true})

	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 75, "core:stat:stress": 15}})
	_ = kernel.SetComponent(parent, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 65, BirthTick: -780, ResidenceCountryID: country.ID, ResidenceCityID: city1.ID})
	ws.Graph.Add(kernel.Relation{From: student.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 75})

	friend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 85, "core:stat:stress": 10}})
	_ = kernel.SetComponent(friend, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 20, BirthTick: -240, ResidenceCountryID: country.ID, ResidenceCityID: city1.ID})
	ws.Graph.Add(kernel.Relation{From: student.ID, To: friend.ID, Kind: kernel.RelFriend, Strength: 70, Symmetric: true})

	teen := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 95, "core:stat:stress": 10, "core:stat:education": 25}})
	_ = kernel.SetComponent(teen, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 15, BirthTick: -180, ResidenceCountryID: country.ID, ResidenceCityID: city1.ID,
		SchoolStatus: modern.SchoolStatusEnrolled, ActiveSideHustle: modern.SideHustleTeenPartTime,
	})

	// Person kept enrolled during redenomination so onRedenominate covers stipend + pending loans + trust principal.
	pRed := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10}})
	_ = kernel.SetComponent(pRed, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:               22,
		ResidenceCountryID:     country.ID,
		ResidenceCityID:        city1.ID,
		EnrolledDegree:         modern.DegreeBachelors,
		EnrolledStipendMonthly: 100_000,
		DegreeMonthsLeft:       10,
		PendingStudentLoans: []modern.DeferredStudentLoan{{
			Principal:               1_000_000,
			RepaymentThresholdLocal: 500_000,
			Currency:                "usd",
			DegreeTier:              modern.DegreeBachelors,
		}},
		TrustFunds: []modern.TrustFundAccount{{
			ID: "tf_red", Currency: "usd", InitialPrincipal: 2_000_000, UnlockAge: 30, Status: modern.TrustStatusLocked,
		}},
	})

	bus := kernel.NewEventBus()
	sys := household.New()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Tick 1: stipend pays, child upkeep deducts, FocusUpskill exercised.
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 1: %v", err)
	}
	pc1, _, _ := kernel.GetComponent[modern.PersonComponent](student, reg, modern.CompPerson)
	if pc1.LifetimeStipendMonthsUsed != 1 || pc1.DegreeMonthsLeft != 1 {
		t.Fatalf("expected stipend paid and DegreeMonthsLeft=1, got used=%d left=%d", pc1.LifetimeStipendMonthsUsed, pc1.DegreeMonthsLeft)
	}

	// Move spouse to city2 (LDR active), switch focus to FocusNetwork, step Tick 2 -> graduates UniTier 1 + retires Age-65 parent!
	spPC, _, _ := kernel.GetComponent[modern.PersonComponent](spouse, reg, modern.CompPerson)
	spPC.ResidenceCityID = city2.ID
	_ = kernel.SetComponent(spouse, reg, modern.CompPerson, spPC)
	ws.Focus = kernel.FocusNetwork
	ws.Clock.Tick = 2
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 2: %v", err)
	}
	_ = bus.Drain(ctx)
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](student, reg, modern.CompPerson)
	if len(pc2.EarnedDegrees) != 1 || pc2.EarnedDegrees[0].InstitutionTier != modern.UniTier1GlobalElite || pc2.EarnedDegrees[0].InstitutionQuality <= 0 {
		t.Fatalf("expected graduated UniTier1GlobalElite degree, got %+v", pc2.EarnedDegrees)
	}
	parentAfter, _, _ := kernel.GetComponent[modern.PersonComponent](parent, reg, modern.CompPerson)
	if !parentAfter.Retired {
		t.Fatal("expected Age-65 RelParent entity to retire via ProcessParentalRetirement")
	}

	// Redenominate /100 and confirm pRed's stipend, pending loan principal/threshold, and trust principal scale down.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 100}})
	_ = bus.Drain(ctx)
	redAfter, _, _ := kernel.GetComponent[modern.PersonComponent](pRed, reg, modern.CompPerson)
	if redAfter.EnrolledStipendMonthly != 1_000 ||
		redAfter.PendingStudentLoans[0].Principal != 10_000 ||
		redAfter.PendingStudentLoans[0].RepaymentThresholdLocal != 5_000 ||
		redAfter.TrustFunds[0].InitialPrincipal != 20_000 {
		t.Fatalf("expected person monetary fields rescaled /100, got stipend=%d loan=%+v trust=%+v",
			redAfter.EnrolledStipendMonthly, redAfter.PendingStudentLoans[0], redAfter.TrustFunds[0])
	}
}

func TestLivingCostDiscountsAndItemSubscriptionLapse(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cc := modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, HouseholdPoolID: hh.ID, GDPPerCapitaUSD: 80_000,
	}
	_ = kernel.SetComponent(country, reg, modern.CompCountry, cc)
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	cityComp := modern.CityComponent{CountryID: country.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, RentIndex: 1.0}
	_ = kernel.SetComponent(city, reg, modern.CompCity, cityComp)

	minorPC := modern.PersonComponent{AgeYears: 14, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, LifestyleTier: modern.LifestyleModest}
	if r, l, tot := household.EstimateMonthlyLivingCostWithItems(ws, cityComp, cc, minorPC, false, modern.ItemAggregateEffects{FoodLivingDiscount: 0.1}); r != 0 || l != 0 || tot != 0 {
		t.Fatalf("expected 0 living costs for minor, got (%d, %d, %d)", r, l, tot)
	}

	adultPC := modern.PersonComponent{AgeYears: 26, BirthTick: -312, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, LifestyleTier: modern.LifestyleComfortable}
	baseR, baseL, baseTot := household.EstimateMonthlyLivingCost(ws, cityComp, cc, adultPC, true)
	discR, discL, discTot := household.EstimateMonthlyLivingCostWithItems(ws, cityComp, cc, adultPC, true, modern.ItemAggregateEffects{
		FoodLivingDiscount: 0.10,
		UtilLivingDiscount: 0.08,
	})
	if discR >= baseR || discL >= baseL || discTot >= baseTot {
		t.Fatalf("expected discounted owner costs (%d,%d,%d) < base (%d,%d,%d)", discR, discL, discTot, baseR, baseL, baseTot)
	}
	rentR, rentL, rentTot := household.EstimateMonthlyLivingCostWithItems(ws, cityComp, cc, adultPC, false, modern.ItemAggregateEffects{
		FoodLivingDiscount: 0.10,
		UtilLivingDiscount: 0.08,
	})
	if rentR <= 0 || rentL <= 0 || rentTot != rentR+rentL {
		t.Fatalf("unexpected renter discounted living costs (%d,%d,%d)", rentR, rentL, rentTot)
	}

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10}})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, adultPC)

	// Attach one recurring subscription + one physical upkeep item with zero actor cash -> test Month-1 grace, Month-2 auto-lapse, Month-3 recovery!
	subEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "tax_legal_retainer", Alive: true, NameRef: kernel.NewTextRef("modern.item.tax_legal_retainer", nil)})
	_ = kernel.SetComponent(subEnt, reg, modern.CompItem, modern.ItemComponent{
		DefID: "tax_legal_retainer", Surface: string(kernel.SurfaceSubscription), Currency: "usd", UpkeepMonthly: 32_000, SubscriptionActive: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: subEnt.ID, Kind: kernel.RelOwns, Strength: 100})

	gearEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "smartphone_mid", Alive: true})
	_ = kernel.SetComponent(gearEnt, reg, modern.CompItem, modern.ItemComponent{
		DefID: "smartphone_mid", Surface: string(kernel.SurfaceStore), Currency: "usd", UpkeepMonthly: 2_500,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: gearEnt.ID, Kind: kernel.RelOwns, Strength: 100})

	sys := household.New()
	bus := kernel.NewEventBus()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Tick 1: shortfall -> grace for sub & lapsed flag on physical item.
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 1: %v", err)
	}
	subIC1, _, _ := kernel.GetComponent[modern.ItemComponent](subEnt, reg, modern.CompItem)
	gearIC1, _, _ := kernel.GetComponent[modern.ItemComponent](gearEnt, reg, modern.CompItem)
	if !subIC1.UpkeepLapsed || subIC1.MissedUpkeepMonths != 1 || !gearIC1.UpkeepLapsed || !subEnt.Alive {
		t.Fatalf("expected Tick 1 grace state, sub=%+v gear=%+v alive=%v", subIC1, gearIC1, subEnt.Alive)
	}

	// Tick 2: still broke -> subscription auto-lapses & deactivates!
	ws.Clock.Tick = 2
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 2: %v", err)
	}
	if subEnt.Alive {
		t.Fatal("expected subscription deactivated on Tick 2 auto-lapse")
	}

	// Top-up actor cash -> Tick 3 clears gear UpkeepLapsed.
	_ = ws.Ledger.Transfer(2, hh.ID, actor.ID, "usd", 5_000_000, "test:fund", true)
	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 3: %v", err)
	}
	gearIC3, _, _ := kernel.GetComponent[modern.ItemComponent](gearEnt, reg, modern.CompItem)
	if gearIC3.UpkeepLapsed || gearIC3.MissedUpkeepMonths != 0 {
		t.Fatalf("expected physical item recovered after funding, got %+v", gearIC3)
	}

	// Verify v0.12.0 shared cohabiting housing (-35% rent) + active dating profile (+4 BW) + cohabiting partner owning primary home.
	_, _, soloRentTotal := household.EstimateMonthlyLivingCostWithHousehold(ws, cityComp, cc, adultPC, false, false, modern.ItemAggregateEffects{})
	shRent, shLiv, shTot := household.EstimateMonthlyLivingCostWithHousehold(ws, cityComp, cc, adultPC, false, true, modern.ItemAggregateEffects{})
	if shTot >= soloRentTotal || shTot != shRent+shLiv {
		t.Fatalf("expected shared cohabiting housing %d < solo %d", shTot, soloRentTotal)
	}
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		DatingProfile: modern.DatingProfileConfig{Active: true},
	})
	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(partner, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 27, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	pProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(pProp, reg, modern.CompProperty, modern.PropertyComponent{CityID: city.ID, Currency: "usd", IsPrimary: true})
	ws.Graph.Add(kernel.Relation{From: partner.ID, To: pProp.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 75, Tags: []string{modern.StageCohabiting}})
	ws.Clock.Tick = 4
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 4 cohabiting/dating: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcAfter.BandwidthUsed < 19 {
		t.Fatalf("expected active dating profile BW reflected, got %d", pcAfter.BandwidthUsed)
	}
}

func TestHouseholdParentalLeaveExpirationBWAndStress(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(79, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, HouseholdPoolID: hh.ID, GDPPerCapitaUSD: 80_000,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, RentIndex: 1.0})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 35}})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 5_000_000, "cash")
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, BirthTick: -360, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		LifestyleTier: modern.LifestyleModest, ParentalLeaveUntilTick: 3, ParentalLeavePayRatio: 0.80,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: 99, EmployerCityID: city.ID, EmployerCountryID: country.ID,
		RemoteTier: modern.RemoteOnsite, Rung: 2, BandwidthCost: 22, MonthlySalary: 500_000,
	})

	sys := household.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Tick 1: active parental leave waives job BW (22).
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 1: %v", err)
	}
	pc1, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pc1.ParentalLeaveUntilTick != 3 {
		t.Fatalf("expected active parental leave until tick 3, got %d", pc1.ParentalLeaveUntilTick)
	}

	// Tick 3: ParentalLeaveUntilTick expired -> reset & chronicle logged & full job BW restored (+22 job BW).
	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 3: %v", err)
	}
	pc3, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pc3.ParentalLeaveUntilTick != 0 || pc3.ParentalLeavePayRatio != 0 {
		t.Fatalf("expected parental leave cleared on tick 3, got %+v", pc3)
	}
	if pc3.BandwidthUsed < pc1.BandwidthUsed+20 {
		t.Fatalf("expected job BW (+22) resumed after parental leave ended: leave=%d resumed=%d", pc1.BandwidthUsed, pc3.BandwidthUsed)
	}
	foundEndChron := false
	for _, c := range ws.Chronicle {
		if c.Text.Key == "modern.chron.parental_leave_ended" {
			foundEndChron = true
		}
	}
	if !foundEndChron {
		t.Fatal("expected modern.chron.parental_leave_ended logged on leave expiration")
	}

	// Verify +18% short-stay nomad rent surcharge & +6 BW / +1.0 stress on NomadBurnoutActive.
	baseRent, _, _ := household.EstimateMonthlyLivingCost(ws, modern.CityComponent{RentIndex: 1.0, CostOfLivingMult: 1.0, MedianFormalWage: 500_000}, modern.CountryComponent{Currency: "usd", CPIIndex: 1.0}, modern.PersonComponent{AgeYears: 28}, false)
	nomadPC := modern.PersonComponent{
		AgeYears:           28,
		ResidenceCountryID: country.ID,
		ActiveVisas:        []modern.VisaRecord{{CountryID: country.ID, CountryISO3: "USA", Kind: modern.VisaDigitalNomad, GrantedAtTick: 1, ExpiresAtTick: 24}},
	}
	nomadRent, _, _ := household.EstimateMonthlyLivingCost(ws, modern.CityComponent{RentIndex: 1.0, CostOfLivingMult: 1.0, MedianFormalWage: 500_000}, modern.CountryComponent{Currency: "usd", CPIIndex: 1.0}, nomadPC, false)
	if nomadRent <= baseRent {
		t.Fatalf("expected +18%% short-stay nomad rent > base %d, got %d", baseRent, nomadRent)
	}
	pcBurn := pc3
	bwBefore := pcBurn.BandwidthUsed
	stressBefore := actor.BaseStats["core:stat:stress"]
	pcBurn.NomadBurnoutActive = true
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcBurn)
	ws.Clock.Tick = 4
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("nomad burnout tick: %v", err)
	}
	pcBurnAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcBurnAfter.BandwidthUsed != bwBefore+6 {
		t.Fatalf("expected NomadBurnout +6 BW (%d -> %d), got %d", bwBefore, bwBefore+6, pcBurnAfter.BandwidthUsed)
	}
	if actor.BaseStats["core:stat:stress"] <= stressBefore {
		t.Fatalf("expected stress increase on NomadBurnoutActive: before=%.2f after=%.2f", stressBefore, actor.BaseStats["core:stat:stress"])
	}
}

func TestHouseholdDecoupledLivingLeaseDedupCREBandwidthOvercrowdingAndAge18Housing(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(218, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, HouseholdPoolID: hh.ID, GDPPerCapitaUSD: 80_000,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, RentIndex: 1.0,
	})

	// 1. Active lease avoids double rent deduction in household upkeep (only livingLocal deducted).
	tenant := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 20}})
	_ = ws.Ledger.Mint(0, tenant.ID, "usd", 5_000_000, "tenant_cash")
	leaseID := ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: tenant.ID, Payee: hh.ID, Resource: "usd", Amount: 180_000, Active: true,
	}).ID
	tenantPC := modern.PersonComponent{
		AgeYears: 27, BirthTick: -324, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		LifestyleTier: modern.LifestyleModest, HousingMode: modern.HousingRent, HousingTier: modern.Tier1BR,
		PrimaryLeaseContractID: leaseID, LeaseDepositHeld: 270_000,
	}
	_ = kernel.SetComponent(tenant, reg, modern.CompPerson, tenantPC)

	// 2. Luxury lifestyle + studio apartment still only pays studio rent (decoupled housing & consumption!).
	rentStudioLux, livingLux, _ := household.EstimateMonthlyLivingCost(ws, modern.CityComponent{MedianFormalWage: 500_000, RentIndex: 1.0, CostOfLivingMult: 1.0}, modern.CountryComponent{Currency: "usd", CPIIndex: 1.0}, modern.PersonComponent{
		AgeYears: 27, LifestyleTier: modern.LifestyleLuxury, HousingMode: modern.HousingRent, HousingTier: modern.TierStudio,
	}, false)
	rentStudioFrugal, livingFrugal, _ := household.EstimateMonthlyLivingCost(ws, modern.CityComponent{MedianFormalWage: 500_000, RentIndex: 1.0, CostOfLivingMult: 1.0}, modern.CountryComponent{Currency: "usd", CPIIndex: 1.0}, modern.PersonComponent{
		AgeYears: 27, LifestyleTier: modern.LifestyleFrugal, HousingMode: modern.HousingRent, HousingTier: modern.TierStudio,
	}, false)
	if rentStudioLux != rentStudioFrugal || livingLux <= livingFrugal {
		t.Fatalf("expected studio rent identical regardless of lifestyle (%d vs %d) while living differs (%d vs %d)", rentStudioLux, rentStudioFrugal, livingLux, livingFrugal)
	}

	// 3. Unmanaged CRE costs 15 BW vs 0 when occupied by business; primary owner pays 0 rent & gets utility discount cleanly.
	creOwner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10}})
	_ = ws.Ledger.Mint(0, creOwner.ID, "usd", 5_000_000, "cash")
	_ = kernel.SetComponent(creOwner, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 34, BirthTick: -408, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		HousingMode: modern.HousingOwnedPrimary, HousingTier: modern.TierStudio,
	})
	cre := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(cre, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassOffice, PropertyTier: modern.CommGradeSmall, PurchasePrice: 20_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: creOwner.ID, To: cre.ID, Kind: kernel.RelOwns})
	// Add 2 minor children to a studio dweller -> triggers overcrowding stress delta vs solo!
	for i := 0; i < 2; i++ {
		ch := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(ch, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 6, BirthTick: -72, ResidenceCityID: city.ID, ResidenceCountryID: country.ID})
		ws.Graph.Add(kernel.Relation{From: creOwner.ID, To: ch.ID, Kind: kernel.RelParent, Strength: 90})
	}

	// 4. Child crossing Age 17 -> 18 initializes HousingMode to HousingParents when living local parent exists.
	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 45, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	teen := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10}})
	_ = kernel.SetComponent(teen, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 17, BirthTick: -216, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	ws.Graph.Add(kernel.Relation{From: teen.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 85})

	bus := kernel.NewEventBus()
	sys := household.New()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("household tick: %v", err)
	}

	_, expectLiving, _ := household.EstimateMonthlyLivingCostWithHousehold(ws, modern.CityComponent{MedianFormalWage: 500_000, CostOfLivingMult: 1.0, RentIndex: 1.0}, modern.CountryComponent{Currency: "usd", CPIIndex: 1.0, GDPPerCapitaUSD: 80_000}, tenantPC, false, false, modern.ItemAggregateEffects{})
	spent := 5_000_000 - ws.Ledger.Balance(tenant.ID, "usd")
	if spent != expectLiving {
		t.Fatalf("expected active rent contract to prevent double-charging rent in household upkeep: spent=%d living=%d", spent, expectLiving)
	}
	creOwnerAfter, _, _ := kernel.GetComponent[modern.PersonComponent](creOwner, reg, modern.CompPerson)
	if creOwnerAfter.BandwidthUsed < 15 {
		t.Fatalf("expected unmanaged CRE property to consume 15 BW, got %d", creOwnerAfter.BandwidthUsed)
	}
	teenAfter, _, _ := kernel.GetComponent[modern.PersonComponent](teen, reg, modern.CompPerson)
	if teenAfter.AgeYears != 18 || teenAfter.HousingMode != modern.HousingParents {
		t.Fatalf("expected Age 18 transition with local parent to set HousingParents, got %+v", teenAfter)
	}

	// LeaseDepositHeld redenomination via EventCurrencyRedenominated.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000}})
	_ = bus.Drain(ctx)
	tenantRedenom, _, _ := kernel.GetComponent[modern.PersonComponent](tenant, reg, modern.CompPerson)
	if tenantRedenom.LeaseDepositHeld != 270 {
		t.Fatalf("expected LeaseDepositHeld redenominated 270k -> 270, got %d", tenantRedenom.LeaseDepositHeld)
	}
}

type hhErgonomicCatalog map[string]kernel.ItemDef

func (c hhErgonomicCatalog) StatDef(kernel.StatID) (kernel.StatDef, bool) {
	return kernel.StatDef{}, false
}

func (c hhErgonomicCatalog) ItemDef(id string) (kernel.ItemDef, bool) { v, ok := c[id]; return v, ok }

func (c hhErgonomicCatalog) ResourceDef(kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}
func (c hhErgonomicCatalog) SimPackHash() string { return "hh-ergonomic-test" }

func TestHouseholdErgonomicSetupReducesOverloadStress(t *testing.T) {
	t.Parallel()

	cat := hhErgonomicCatalog{
		"ergonomic_desk": {
			ID: "ergonomic_desk", Surface: kernel.SurfaceStore, Slot: "furniture",
			GrantedTags: []string{"ergonomic_setup"},
		},
	}

	runOverload := func(withDesk bool) float64 {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(511, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)
		hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		_ = ws.Ledger.Mint(0, hh.ID, "usd", 100_000_000, "init")
		ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
		_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, HouseholdPoolID: hh.ID})
		city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: ctry.ID, MedianFormalWage: 500_000, RentIndex: 1.0})
		firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
		actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 20, "core:stat:health": 90}})
		_ = ws.Ledger.Mint(0, actor.ID, "usd", 10_000_000, "cash")
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 27, ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID,
			BandwidthCap: 100, HousingMode: modern.HousingRent, HousingTier: modern.Tier1BR, LifestyleTier: modern.LifestyleModest,
		})
		_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
			EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: ctry.ID, BandwidthCost: 75,
		})
		ws.ActiveActorID = actor.ID
		ws.Focus = kernel.FocusGrindCareer // pushes BandwidthUsed well above 100 BWCap
		if withDesk {
			it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "ergonomic_desk", Alive: true})
			_ = kernel.SetComponent(it, reg, modern.CompItem, modern.ItemComponent{DefID: "ergonomic_desk", Surface: "store", Slot: "furniture"})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns, Strength: 100})
		}
		sys := household.New()
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg, Catalog: cat}
		ws.Clock.Tick = 1
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick: %v", err)
		}
		return actor.BaseStats["core:stat:stress"]
	}

	sBase := runOverload(false)
	sDesk := runOverload(true)
	if sDesk >= sBase {
		t.Fatalf("expected ergonomic_desk OverloadRelief to reduce overload stress (%v < %v)", sDesk, sBase)
	}
}

func TestHouseholdV0212BirthParentsDoNotDoublePayChildUpkeep(t *testing.T) {
	t.Parallel()

	runScenario := func(actorIsChild bool) (spent kernel.Amount, bwUsed int) {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(21277, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)
		hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
		ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
		_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, HouseholdPoolID: hh.ID})
		city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: ctry.ID, MedianFormalWage: 500_000, RentIndex: 1.0, MonthlyDepthUSD: 10_000_000})

		startCash := kernel.Amount(20_000_000)
		mother := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 15, "core:stat:health": 90}})
		_ = ws.Ledger.Transfer(0, hh.ID, mother.ID, "usd", startCash, "seed", true)
		_ = kernel.SetComponent(mother, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 32, BirthTick: -384, ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID,
			BandwidthCap: 100, HousingMode: modern.HousingRent, HousingTier: modern.Tier1BR, LifestyleTier: modern.LifestyleModest,
		})

		child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 5, "core:stat:health": 95}})
		_ = kernel.SetComponent(child, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 4, BirthTick: -48, ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID, BandwidthCap: 100,
		})
		ws.Graph.Add(kernel.Relation{From: mother.ID, To: child.ID, Kind: kernel.RelChild, Strength: 90})
		ws.Graph.Add(kernel.Relation{From: child.ID, To: mother.ID, Kind: kernel.RelParent, Strength: 90})

		ws.Focus = kernel.FocusRecover
		if actorIsChild {
			ws.ActiveActorID = child.ID
		} else {
			ws.ActiveActorID = mother.ID
		}

		sys := household.New()
		ws.Clock.Tick = 1
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
			t.Fatalf("tick: %v", err)
		}
		mpc, _, _ := kernel.GetComponent[modern.PersonComponent](mother, reg, modern.CompPerson)
		return startCash - ws.Ledger.Balance(mother.ID, "usd"), mpc.BandwidthUsed
	}

	parentAsNPCSpent, parentAsNPCBW := runScenario(true)
	parentAsActiveSpent, parentAsActiveBW := runScenario(false)
	// Non-active parent has only base domestic+lifestyle+circle BW (20) and zero child upkeep.
	// Active parent adds FocusRecover (+5) plus child care BW (> 0) and child upkeep spend (> base).
	if parentAsActiveBW <= parentAsNPCBW+5 {
		t.Fatalf("expected active parent BW (%d) to exceed non-active BW+focus (%d+5) due to childcare BW", parentAsActiveBW, parentAsNPCBW)
	}
	if parentAsActiveSpent <= parentAsNPCSpent {
		t.Fatalf("expected active parent spend (%d) > non-active parent base-only spend (%d) due to child upkeep", parentAsActiveSpent, parentAsNPCSpent)
	}
}
