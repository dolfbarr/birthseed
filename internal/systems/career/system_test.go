package career_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/career"
)

func TestCareerSystemPayrollTaxesPromotionBankruptcyLayoffAndRedenomination(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(11, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.92},
	}, 1, 2, 3)

	trUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	trDE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhDE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hhUS.ID, "usd", 100_000_000, "init")
	_ = ws.Ledger.Mint(0, hhDE.ID, "eur", 100_000_000, "init")

	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", IncomeTaxRate: 0.25, TreasuryID: trUS.ID, HouseholdPoolID: hhUS.ID,
	})
	de := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(de, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", IncomeTaxRate: 0.40, TreasuryID: trDE.ID, HouseholdPoolID: hhDE.ID,
	})

	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 10_000_000, "firm_cash")

	alice := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 80, "core:stat:stress": 20, "core:stat:education": 50, "core:stat:reputation": 10,
	}})
	ws.ActiveActorID = alice.ID
	_ = kernel.SetComponent(alice, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             25,
		CitizenshipCountryID: us.ID,
		ResidenceCountryID:   de.ID,
		ResidencyMonths:      4, // crosses >= 6m tax residency threshold in Germany on tick 2
		BankruptUntilTick:    2, // tests 20% garnishment on tick 0..1
	})
	_ = kernel.SetComponent(alice, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID:        firm.ID,
		EmployerCountryID: us.ID,
		Currency:          "usd",
		MonthlySalary:     1_000_000,
		Performance:       68,
		TenureMonths:      10,
	})

	bus := kernel.NewEventBus()
	sys := career.New()
	sys.Subscribe(bus)
	if sys.Name() != "career" || sys.Phase() != kernel.PhasePlayer {
		t.Fatal("unexpected career metadata")
	}

	jobLostSeen := false
	bus.Subscribe(modern.EventJobLost, func(_ *kernel.TickContext, _ kernel.Event) error {
		jobLostSeen = true
		return nil
	})

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Run 5 ticks covering all focus modes, tax residency flip at 6m, and 12m merit promotion!
	focuses := []kernel.FocusMode{
		kernel.FocusGrindCareer,
		kernel.FocusGrindCareer,
		kernel.FocusUpskill,
		kernel.FocusNetwork,
		kernel.FocusScoutDeals,
	}
	for i, f := range focuses {
		ws.Focus = f
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("career tick %d: %v", i, err)
		}
		_ = bus.Drain(ctx)
		ws.Clock.Tick++
	}
	ws.Focus = kernel.FocusRecover
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("recover tick: %v", err)
	}

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](alice, reg, modern.CompPerson)
	if pc.TaxResidencyCountryID != de.ID {
		t.Fatalf("expected 3-rule tax residency flip to Germany (%d), got %d", de.ID, pc.TaxResidencyCountryID)
	}
	cc, _, _ := kernel.GetComponent[modern.CareerComponent](alice, reg, modern.CompCareer)
	if cc.MonthlySalary <= 1_000_000 {
		t.Fatalf("expected +8%% merit raise at 12m tenure, got salary %d", cc.MonthlySalary)
	}
	if ws.Ledger.Balance(trDE.ID, "usd") == 0 {
		t.Fatal("expected German treasury to receive tax withholding after residency switch")
	}

	// Test redenomination rescaling of salary.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: "bad"})
	_ = bus.Drain(ctx)
	cc, _, _ = kernel.GetComponent[modern.CareerComponent](alice, reg, modern.CompCareer)
	if cc.MonthlySalary >= 5_000 {
		t.Fatalf("expected salary rescaled by /1000, got %d", cc.MonthlySalary)
	}

	// Test employer bankruptcy layoff event.
	bus.Emit(kernel.Event{Type: modern.EventFirmBankrupt, Payload: modern.FirmBankruptPayload{FirmID: firm.ID}})
	bus.Emit(kernel.Event{Type: modern.EventFirmBankrupt, Payload: "bad"})
	_ = bus.Drain(ctx)
	if !jobLostSeen {
		t.Fatal("expected EventJobLost on employer bankruptcy")
	}
	cc, _, _ = kernel.GetComponent[modern.CareerComponent](alice, reg, modern.CompCareer)
	if cc.EmployerID != 0 {
		t.Fatalf("expected EmployerID cleared after layoff, got %d", cc.EmployerID)
	}

	// Run one unemployed tick to cover unemployed path & dead/orphan skips.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("unemployed tick: %v", err)
	}

	// Cover fallback to HouseholdPoolID when employer firm has 0 cash, plus ResidenceCountryID tax fallback.
	emptyFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	bob := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(bob, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 25, ResidenceCountryID: us.ID, ResidencyMonths: 1,
	})
	_ = kernel.SetComponent(bob, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: emptyFirm.ID, EmployerCountryID: us.ID, Currency: "usd", MonthlySalary: 200_000,
	})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("fallback payroll tick: %v", err)
	}
	if ws.Ledger.Balance(bob.ID, "usd") <= 0 {
		t.Fatal("expected HouseholdPoolID fallback payroll for empty firm")
	}
}

func TestCareerSeniorityRaiseDecayAndRoleCeiling(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(19, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	trUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hhUS.ID, "usd", 500_000_000, "init")
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", IncomeTaxRate: 0.25, TreasuryID: trUS.ID, HouseholdPoolID: hhUS.ID,
	})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 500_000_000, "firm_cash")

	emp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 90, "core:stat:stress": 10, "core:stat:education": 50,
	}})
	ws.ActiveActorID = emp.ID
	ws.Focus = kernel.FocusGrindCareer
	_ = kernel.SetComponent(emp, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 25, CitizenshipCountryID: us.ID, ResidenceCountryID: us.ID, TaxResidencyCountryID: us.ID, ResidencyMonths: 12,
	})
	const baseSal = kernel.Amount(1_000_000)
	_ = kernel.SetComponent(emp, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCountryID: us.ID, Currency: "usd",
		MonthlySalary: baseSal, BaseMonthlySalary: baseSal, Performance: 80, TenureMonths: 0,
	})

	sys := career.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Simulate 25 years (300 months) of high performance; salary must taper (+5%/+3%/+2%) and NEVER exceed 1.65x base!
	var salYr1, salYr5, salYr25 kernel.Amount
	for m := 1; m <= 300; m++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", m, err)
		}
		cc, _, _ := kernel.GetComponent[modern.CareerComponent](emp, reg, modern.CompCareer)
		if m == 12 {
			salYr1 = cc.MonthlySalary
		}
		if m == 60 {
			salYr5 = cc.MonthlySalary
		}
		if m == 300 {
			salYr25 = cc.MonthlySalary
		}
		ws.Clock.Tick++
	}
	if salYr1 != 1_050_000 {
		t.Fatalf("expected +5%% Year-1 raise to 1,050,000, got %d", salYr1)
	}
	if salYr5 <= salYr1 {
		t.Fatalf("expected continued raises by Year 5, got yr1=%d yr5=%d", salYr1, salYr5)
	}
	if salYr25 != 1_650_000 {
		t.Fatalf("expected BLS 1.65x role ceiling 1,650,000 by Year 25, got %d", salYr25)
	}
}

func TestCareerSoftCapStudyAndNetworkingDiminishingReturns(t *testing.T) {
	t.Parallel()

	runFocus := func(inn modern.InnateAttributes, cong []string, focus kernel.FocusMode, startStat float64, stat kernel.StatID, months int) float64 {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(23, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)
		us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
		_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd"})
		p := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
			"core:stat:health": 90, "core:stat:stress": 10, stat: startStat,
		}})
		ws.ActiveActorID = p.ID
		ws.Focus = focus
		_ = kernel.SetComponent(p, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 24, ResidenceCountryID: us.ID, Innate: inn, CongenitalTraits: cong,
		})
		_ = kernel.SetComponent(p, reg, modern.CompCareer, modern.CareerComponent{})
		sys := career.New()
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
		for m := 0; m < months; m++ {
			if err := sys.Tick(ctx); err != nil {
				t.Fatalf("tick %d: %v", m, err)
			}
			ws.Clock.Tick++
		}
		return p.BaseStats[stat]
	}

	lowEdu := runFocus(modern.InnateAttributes{Intellect: 5}, []string{modern.CongSlowLearner}, kernel.FocusUpskill, 50, "core:stat:education", 24)
	highEdu := runFocus(modern.InnateAttributes{Intellect: 17}, []string{modern.CongProdigy}, kernel.FocusUpskill, 50, "core:stat:education", 24)
	if lowEdu <= 50 || lowEdu >= highEdu-10 {
		t.Fatalf("expected low INT to still progress past SoftCap 46 (>50) yet trail high INT by >10 pts, got low=%.2f high=%.2f", lowEdu, highEdu)
	}

	lowRep := runFocus(modern.InnateAttributes{Charisma: 5}, []string{modern.CongSociallyAwkward}, kernel.FocusNetwork, 50, "core:stat:reputation", 24)
	highRep := runFocus(modern.InnateAttributes{Charisma: 17}, []string{modern.CongCharming}, kernel.FocusNetwork, 50, "core:stat:reputation", 24)
	if lowRep <= 50 || lowRep >= highRep-8 {
		t.Fatalf("expected low CHA to progress slowly past SoftCap 46 yet trail high CHA by >8 pts, got low=%.2f high=%.2f", lowRep, highRep)
	}
}

func TestCareerMultiRungPromotionAndLayoffHazard(t *testing.T) {
	t.Parallel()

	// 1. Multi-rung Scientist Track promotion: research_assistant -> postdoc_researcher -> principal_investigator.
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(61, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{"modern:stat:unemployment": 0.04}})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.25, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: us.ID, MedianFormalWage: 600_000})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 500_000_000, "firm")
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, SectorID: "tech", Currency: "usd", DistressStreak: 0})

	sci := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 90, "core:stat:stress": 10, "core:stat:education": 85,
	}})
	ws.ActiveActorID = sci.ID
	ws.Focus = kernel.FocusGrindCareer
	_ = kernel.SetComponent(sci, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, CitizenshipCountryID: us.ID, ResidenceCountryID: us.ID, TaxResidencyCountryID: us.ID,
		ResidencyMonths: 24, Degrees: []string{modern.DegreeBachelors, modern.DegreePhD},
		Innate: modern.InnateAttributes{Intellect: 17, Physique: 10, Charisma: 15, Willpower: 14, Luck: 15},
	})
	_ = kernel.SetComponent(sci, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "research_assistant", SectorID: "tech", TrackID: "science", Rung: 1,
		Currency: "usd", MonthlySalary: 570_000, BaseMonthlySalary: 570_000, BandwidthCost: 44, Performance: 85,
	})

	sys := career.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	for m := 1; m <= 96; m++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("promo tick %d: %v", m, err)
		}
		ws.Clock.Tick++
	}
	ccAfter, _, _ := kernel.GetComponent[modern.CareerComponent](sci, reg, modern.CompCareer)
	if ccAfter.Rung < 2 || ccAfter.CareerDefID == "research_assistant" {
		t.Fatalf("expected Scientist rung promotion over 8 years with PhD, got def=%q rung=%d sal=%d",
			ccAfter.CareerDefID, ccAfter.Rung, ccAfter.MonthlySalary)
	}

	// 2. Distressed firm + high national unemployment triggers restructuring layoff cleanly.
	us.BaseStats["modern:stat:unemployment"] = 0.22
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, SectorID: "tech", Currency: "usd", DistressStreak: 4})
	laidOff := false
	for m := 0; m < 60; m++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("layoff tick %d: %v", m, err)
		}
		ws.Clock.Tick++
		ccNow, _, _ := kernel.GetComponent[modern.CareerComponent](sci, reg, modern.CompCareer)
		if ccNow.EmployerID == 0 {
			laidOff = true
			break
		}
	}
	if !laidOff {
		t.Fatal("expected restructuring layoff under DistressStreak=4 and 22% unemployment")
	}
}
