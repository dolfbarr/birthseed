package career_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/career"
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
	if salYr1 <= 1_025_000 || salYr1 > 1_065_000 {
		t.Fatalf("expected smooth Compa-Ratio Year-1 raise in (1,025,000..1,065,000], got %d", salYr1)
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

	// 2. Distressed firm + high national unemployment triggers interactive career_layoff_notice for ActiveActorID
	// (no more silent layoff!) and immediate layoff for non-active NPCs.
	us.BaseStats["modern:stat:unemployment"] = 0.22
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, SectorID: "tech", Currency: "usd", DistressStreak: 4})
	noticeQueued := false
	for m := 0; m < 60; m++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("layoff tick %d: %v", m, err)
		}
		ws.Clock.Tick++
		pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](sci, reg, modern.CompPerson)
		if pcNow.PendingLayoff != nil && len(ws.PendingInterrupts) > 0 && ws.PendingInterrupts[0].StoryletID == "career_layoff_notice" {
			noticeQueued = true
			break
		}
	}
	if !noticeQueued {
		t.Fatal("expected interactive career_layoff_notice under DistressStreak=4 and 22% unemployment")
	}

	// Non-active NPC gets direct layoff cleanly.
	ws.ActiveActorID = 0
	pcReset, _, _ := kernel.GetComponent[modern.PersonComponent](sci, reg, modern.CompPerson)
	pcReset.PendingLayoff = nil
	_ = kernel.SetComponent(sci, reg, modern.CompPerson, pcReset)
	ws.PendingInterrupts = nil
	npcLaidOff := false
	for m := 0; m < 60; m++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("npc layoff tick %d: %v", m, err)
		}
		ws.Clock.Tick++
		ccNow, _, _ := kernel.GetComponent[modern.CareerComponent](sci, reg, modern.CompCareer)
		if ccNow.EmployerID == 0 {
			npcLaidOff = true
			break
		}
	}
	if !npcLaidOff {
		t.Fatal("expected NPC restructuring layoff under DistressStreak=4 and 22% unemployment")
	}
}

func TestCareerV08SeverancePromoForkAndJobSearch(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(7711, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	trUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hhUS.ID, "usd", 50_000_000, "init")

	us := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		DefID:     "modern:country:usa",
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"modern:stat:unemployment": 0.04},
	})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.25,
		TreasuryID: trUS.ID, HouseholdPoolID: hhUS.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:nyc", Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: us.ID, MedianFormalWage: 680_000})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:tech", Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 200_000_000, "firm_cash")
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, SectorID: "tech", Currency: "usd"})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		DefID: "modern:person:hero",
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:education":  85,
			"core:stat:reputation": 60,
			"core:stat:health":     90,
		},
	})
	ws.ActiveActorID = actor.ID

	// 1. Monthly severance / Garden Leave payout transfers SFC funds and counts down to 0.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, CitizenshipCountryID: us.ID, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID,
		Degrees:             []string{modern.DegreeBachelors},
		EarnedDegrees:       []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA"}},
		SeveranceMonthsLeft: 2,
		SeveranceMonthlyAmt: 500_000,
		SeveranceCurrency:   "usd",
		SeverancePayerID:    hhUS.ID,
		Innate:              modern.InnateAttributes{Intellect: 16, Physique: 12, Charisma: 14, Willpower: 14, Luck: 14},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{})

	careers := []modern.CareerDef{
		{ID: "software_engineer", NameKey: "modern.career.software_engineer", SectorID: "tech", TrackID: "tech", Rung: 2, Branch: modern.BranchCore, MinEducation: 52, WageMult: 1.55, BandwidthCost: 42, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"cs_ict"}, MajorGateMode: modern.MajorGateSoft, NextICCareerID: "senior_software_engineer", NextMgmtCareerID: "engineering_manager"},
		{ID: "senior_software_engineer", NameKey: "modern.career.senior_software_engineer", SectorID: "tech", TrackID: "tech", Rung: 3, Branch: modern.BranchIC, MinEducation: 64, WageMult: 2.00, BandwidthCost: 46, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"cs_ict"}, MajorGateMode: modern.MajorGateSoft},
		{ID: "engineering_manager", NameKey: "modern.career.engineering_manager", SectorID: "tech", TrackID: "tech", Rung: 3, Branch: modern.BranchManagement, MinEducation: 64, WageMult: 2.05, BandwidthCost: 48, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"cs_ict"}, MajorGateMode: modern.MajorGateSoft},
	}
	bus := kernel.NewEventBus()
	sys := career.New().WithCatalog(careers, nil)
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("severance tick 1: %v", err)
	}
	if ws.Ledger.Balance(actor.ID, "usd") != 375_000 || ws.Ledger.Balance(trUS.ID, "usd") != 125_000 {
		t.Fatalf("expected 375_000 net severance + 125_000 tax (25%%), got actor=%d treasury=%d",
			ws.Ledger.Balance(actor.ID, "usd"), ws.Ledger.Balance(trUS.ID, "usd"))
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("severance broke SFC conservation: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcAfter.SeveranceMonthsLeft != 1 {
		t.Fatalf("expected SeveranceMonthsLeft=1, got %d", pcAfter.SeveranceMonthsLeft)
	}

	// 2. Active Job Search queues job_interview_screen on invite roll; panel_queued advances to job_interview_panel.
	pcAfter.JobSearchActive = true
	pcAfter.JobSearchTargetTrack = "tech"
	pcAfter.JobSearchTargetBranch = modern.BranchIC
	pcAfter.JobSearchMonthsActive = 1
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcAfter)
	invited := false
	for tick := 1; tick <= 24; tick++ {
		ws.Clock.Tick = kernel.Tick(tick)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("job search tick %d: %v", tick, err)
		}
		if len(ws.PendingInterrupts) > 0 && ws.PendingInterrupts[0].StoryletID == "job_interview_screen" {
			invited = true
			break
		}
	}
	if !invited {
		t.Fatal("expected active job search to generate a job_interview_screen invite within 24 months")
	}

	// Verify panel_queued advances into job_interview_panel interrupt.
	ws.PendingInterrupts = nil
	pcPanel, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcPanel.ActiveInterview = &modern.InterviewState{
		Stage:           "panel_queued",
		CareerDefID:     "senior_software_engineer",
		FirmID:          firm.ID,
		TargetCityID:    city.ID,
		TargetCountryID: us.ID,
		RemoteTier:      modern.RemoteOnsite,
		Currency:        "usd",
		EstSalary:       1_360_000,
		ScheduledTick:   ws.Clock.Tick + 1,
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcPanel)
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("panel tick: %v", err)
	}
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != "job_interview_panel" {
		t.Fatalf("expected job_interview_panel interrupt, got %+v", ws.PendingInterrupts)
	}

	// 3. Promotion fork triggers career_promotion_fork interrupt when NextICCareerID and NextMgmtCareerID are both available.
	ws.PendingInterrupts = nil
	pcFork, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcFork.ActiveInterview = nil
	pcFork.JobSearchActive = false
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcFork)
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "software_engineer", SectorID: "tech", TrackID: "tech", Rung: 2, Branch: modern.BranchCore,
		Currency: "usd", MonthlySalary: 950_000, BaseMonthlySalary: 950_000, BandwidthCost: 42, Performance: 95, TenureMonths: 24,
	})
	forkQueued := false
	for tick := 1; tick <= 60; tick++ {
		ws.Clock.Tick++
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("fork tick %d: %v", tick, err)
		}
		if len(ws.PendingInterrupts) > 0 && ws.PendingInterrupts[0].StoryletID == "career_promotion_fork" {
			forkQueued = true
			break
		}
	}
	if !forkQueued {
		t.Fatal("expected dual-ladder career_promotion_fork interrupt for software_engineer")
	}

	// 4. Firm bankruptcy queues interactive career_layoff_notice for ActiveActorID instead of silent layoff.
	ws.PendingInterrupts = nil
	pcBank, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcBank.PendingPromotionFork = nil
	pcBank.PendingLayoff = nil
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcBank)
	bus.Emit(kernel.Event{
		Type:    modern.EventFirmBankrupt,
		Payload: modern.FirmBankruptPayload{FirmID: firm.ID},
	})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain firm.bankrupt: %v", err)
	}
	pcBankAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcBankAfter.PendingLayoff == nil || !pcBankAfter.PendingLayoff.IsBankruptcy || len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != "career_layoff_notice" {
		t.Fatalf("expected interactive career_layoff_notice on firm bankruptcy, got pending=%+v intrs=%+v", pcBankAfter.PendingLayoff, ws.PendingInterrupts)
	}

	// 5. Additional coverage: screen_queued -> screen, single-step direct catalog promotion, NPC fork (INT vs CHA),
	// strong city contact referral, remote preference branches, and redenominated severance.
	ws.PendingInterrupts = nil
	friend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(friend, reg, modern.CompPerson, modern.PersonComponent{ResidenceCityID: city.ID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: friend.ID, Kind: kernel.RelFriend, Strength: 80})

	pcScr, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcScr.PendingLayoff = nil
	pcScr.ActiveInterview = &modern.InterviewState{
		Stage: "screen_queued", CareerDefID: "software_engineer", FirmID: firm.ID,
		TargetCityID: city.ID, TargetCountryID: us.ID, RemoteTier: modern.RemoteGlobal,
		Currency: "usd", EstSalary: 150_000_000, ScheduledTick: ws.Clock.Tick + 1,
	}
	pcScr.SeveranceMonthsLeft = 1
	pcScr.SeveranceMonthlyAmt = 100_000_000
	pcScr.SeveranceCurrency = "usd"
	pcScr.SeverancePayerID = hhUS.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcScr)
	// Redenominate severance cleanly.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000}})
	_ = bus.Drain(ctx)
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("screen_queued tick: %v", err)
	}
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != "job_interview_screen" {
		t.Fatalf("expected screen_queued to open job_interview_screen, got %+v", ws.PendingInterrupts)
	}

	// Single-step catalog promotion (NextCareerID) + NPC dual-ladder fork choice (Charisma > Intellect -> Management).
	singleCareers := []modern.CareerDef{
		{ID: "junior_dev", NameKey: "modern.career.junior_dev", SectorID: "tech", TrackID: "tech", Rung: 1, Branch: modern.BranchCore, MinEducation: 40, WageMult: 1.0, BandwidthCost: 40, NextCareerID: "software_engineer"},
		{ID: "software_engineer", NameKey: "modern.career.software_engineer", SectorID: "tech", TrackID: "tech", Rung: 2, Branch: modern.BranchCore, MinEducation: 52, WageMult: 1.55, BandwidthCost: 42, RequiredDegree: modern.DegreeBachelors, NextICCareerID: "senior_software_engineer", NextMgmtCareerID: "engineering_manager"},
		{ID: "senior_software_engineer", NameKey: "modern.career.senior_software_engineer", SectorID: "tech", TrackID: "tech", Rung: 3, Branch: modern.BranchIC, MinEducation: 64, WageMult: 2.00, BandwidthCost: 46, RequiredDegree: modern.DegreeBachelors},
		{ID: "engineering_manager", NameKey: "modern.career.engineering_manager", SectorID: "tech", TrackID: "tech", Rung: 3, Branch: modern.BranchManagement, MinEducation: 64, WageMult: 2.05, BandwidthCost: 48, RequiredDegree: modern.DegreeBachelors},
		{ID: "attending_physician", NameKey: "modern.career.attending_physician", SectorID: "healthcare", TrackID: "healthcare", Rung: 3, Branch: modern.BranchCore, MinEducation: 82, WageMult: 2.4, BandwidthCost: 50, RequiredDegree: modern.DegreeProfessional, RequiredMajors: []string{"medicine_clinical"}, MajorGateMode: modern.MajorGateHard, RequiredCredTag: "medical_license"},
		{ID: "field_technician", NameKey: "modern.career.field_technician", SectorID: "energy", TrackID: "energy", Rung: 1, Branch: modern.BranchCore, MinEducation: 25, WageMult: 0.9, BandwidthCost: 45, RemoteTier: modern.RemoteOnsite},
	}
	sys2 := career.New().WithCatalog(singleCareers, nil)
	npc := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:education": 88, "core:stat:reputation": 40, "core:stat:health": 90},
	})
	_ = kernel.SetComponent(npc, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, CitizenshipCountryID: us.ID, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID,
		Degrees:       []string{modern.DegreeBachelors},
		EarnedDegrees: []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA"}},
		Innate:        modern.InnateAttributes{Intellect: 12, Physique: 10, Charisma: 17, Willpower: 14, Luck: 15},
	})
	_ = kernel.SetComponent(npc, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "junior_dev", SectorID: "tech", TrackID: "tech", Rung: 1, Branch: modern.BranchCore,
		Currency: "usd", MonthlySalary: 600_000, BaseMonthlySalary: 600_000, BandwidthCost: 40, Performance: 95, TenureMonths: 23,
	})
	promotedStep1 := false
	promotedStep2 := false
	for tick := 1; tick <= 96; tick++ {
		ws.Clock.Tick++
		if err := sys2.Tick(ctx); err != nil {
			t.Fatalf("sys2 tick %d: %v", tick, err)
		}
		nc, _, _ := kernel.GetComponent[modern.CareerComponent](npc, reg, modern.CompCareer)
		if nc.CareerDefID == "software_engineer" {
			promotedStep1 = true
			nc.Performance = 96
			_ = kernel.SetComponent(npc, reg, modern.CompCareer, nc)
		}
		if nc.CareerDefID == "engineering_manager" {
			promotedStep2 = true
			break
		}
	}
	if !promotedStep1 || !promotedStep2 {
		t.Fatalf("expected NPC single-step -> dual-ladder CHA promotion, got step1=%v step2=%v", promotedStep1, promotedStep2)
	}

	// Test remote preference filtering (domestic/regional/global/onsite) & lame mobility filter in job search.
	for _, pref := range []string{modern.RemoteOnsite, modern.RemoteDomestic, modern.RemoteRegional, modern.RemoteGlobal} {
		ws.PendingInterrupts = nil
		pcRem, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		pcRem.ActiveInterview = nil
		pcRem.PendingLayoff = nil
		pcRem.JobSearchActive = true
		pcRem.JobSearchRemotePref = pref
		pcRem.JobSearchTargetTrack = ""
		pcRem.JobSearchTargetBranch = ""
		pcRem.JobSearchMonthsActive = 10
		pcRem.CongenitalTraits = []string{modern.CongLame}
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcRem)
		_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{})
		for step := 0; step < 8; step++ {
			ws.Clock.Tick++
			_ = sys2.Tick(ctx)
			if len(ws.PendingInterrupts) > 0 {
				break
			}
		}
	}

	// 6. Cover activeCredTags with owned jurisdiction-scoped item + catalog, redenomination of pending layoff/promo/interview,
	// severance fallback to HouseholdPoolID when firm has 0 cash, and employed candidate filtering.
	cat := mockCareerCatalog{
		items: map[string]kernel.ItemDef{
			"med_lic": {ID: "med_lic", JurisdictionScoped: true, GrantedTags: []string{"medical_license"}},
			"bar_lic": {ID: "bar_lic", JurisdictionScoped: true, GrantedTags: []string{"bar_license"}},
		},
		resources: map[kernel.ResourceID]kernel.ResourceDef{
			"usd": {ID: "usd", Symbol: "$"},
		},
	}
	ctx.Catalog = cat
	actor.Tags["certified_coder"] = true
	itemOK := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(itemOK, reg, modern.CompItem, modern.ItemComponent{DefID: "med_lic", JurisdictionISO3: "USA"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: itemOK.ID, Kind: kernel.RelOwns})
	itemWrongISO := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(itemWrongISO, reg, modern.CompItem, modern.ItemComponent{DefID: "bar_lic", JurisdictionISO3: "DEU"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: itemWrongISO.ID, Kind: kernel.RelOwns})

	// Redenomination rescales PendingLayoff, PendingPromotionFork, and ActiveInterview.
	pcRed, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcRed.PendingLayoff = &modern.LayoffContext{Currency: "usd", MonthlySalary: 500_000, SeveranceMonthly: 500_000}
	pcRed.PendingPromotionFork = &modern.PromotionForkContext{Currency: "usd", ICSalary: 1_000_000, MgmtSalary: 1_200_000}
	pcRed.ActiveInterview = &modern.InterviewState{Currency: "usd", EstSalary: 900_000, Stage: "screen", ScheduledTick: ws.Clock.Tick + 99}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcRed)
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000}})
	_ = bus.Drain(ctx)
	pcRedAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcRedAfter.PendingLayoff.SeveranceMonthly >= 10_000 || pcRedAfter.PendingPromotionFork.ICSalary >= 10_000 || pcRedAfter.ActiveInterview.EstSalary >= 10_000 {
		t.Fatalf("expected layoff/promo/interview rescaled by /1000: %+v", pcRedAfter)
	}

	// Severance fallback to HouseholdPoolID when brokeFirm has 0 cash, plus final-month cleanup.
	brokeFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	pcSev2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcSev2.PendingLayoff = nil
	pcSev2.PendingPromotionFork = nil
	pcSev2.ActiveInterview = nil
	pcSev2.JobSearchActive = true
	pcSev2.JobSearchTargetTrack = "nonexistent_track"
	pcSev2.JobSearchTargetBranch = modern.BranchManagement
	pcSev2.JobSearchMonthsActive = 20
	pcSev2.SeveranceMonthsLeft = 1
	pcSev2.SeveranceMonthlyAmt = 200_000
	pcSev2.SeveranceCurrency = "usd"
	pcSev2.SeverancePayerID = brokeFirm.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcSev2)
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "software_engineer", SectorID: "tech", TrackID: "tech", Rung: 2,
		Currency: "usd", MonthlySalary: 800_000, BaseMonthlySalary: 800_000, BandwidthCost: 42, Performance: 65,
	})
	ws.PendingInterrupts = nil
	ws.Clock.Tick++
	if err := sys2.Tick(ctx); err != nil {
		t.Fatalf("fallback severance + employed search tick: %v", err)
	}
	pcSevDone, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcSevDone.SeveranceMonthsLeft != 0 {
		t.Fatalf("expected severance finished after final month, got %d", pcSevDone.SeveranceMonthsLeft)
	}
}

type mockCareerCatalog struct {
	items     map[string]kernel.ItemDef
	resources map[kernel.ResourceID]kernel.ResourceDef
}

func (m mockCareerCatalog) ItemDef(id string) (kernel.ItemDef, bool) {
	v, ok := m.items[id]
	return v, ok
}

func (m mockCareerCatalog) ResourceDef(id kernel.ResourceID) (kernel.ResourceDef, bool) {
	v, ok := m.resources[id]
	return v, ok
}

func (mockCareerCatalog) Render(_, key string, _ map[string]kernel.ParamValue, _ func(kernel.EntityID) string) string {
	return key
}

func (mockCareerCatalog) StatDef(id kernel.StatID) (kernel.StatDef, bool) {
	return kernel.StatDef{ID: id}, false
}

func (mockCareerCatalog) SimPackHash() string {
	return "test"
}

func TestCareerSystemHotfixInterruptRedenomStrictFilterAndEmployerSeverance(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.92},
	}, 1, 2, 3)

	trUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	trDE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhDE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hhDE.ID, "eur", 10_000_000, "de_pool_seed")

	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", IncomeTaxRate: 0.20, TreasuryID: trUS.ID, HouseholdPoolID: hhUS.ID,
	})
	de := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(de, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", IncomeTaxRate: 0.40, TreasuryID: trDE.ID, HouseholdPoolID: hhDE.ID,
	})
	cityUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true, NameRef: kernel.NewTextRef("modern.city.us", nil)})
	_ = kernel.SetComponent(cityUS, reg, modern.CompCity, modern.CityComponent{CountryID: us.ID, MedianFormalWage: 400_000})

	brokeFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 85, "core:stat:stress": 15, "core:stat:education": 80, "core:stat:reputation": 30,
	}})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:              28,
		CitizenshipCountryID:  us.ID,
		ResidenceCountryID:    us.ID,
		ResidenceCityID:       cityUS.ID,
		TaxResidencyCountryID: us.ID,
		JobSearchActive:       true,
		JobSearchTargetTrack:  "finance",
		JobSearchMonthsActive: 12,
	})

	bus := kernel.NewEventBus()
	sys := career.New().WithCatalog([]modern.CareerDef{
		{ID: "retail_associate", NameKey: "modern.career.retail_associate", SectorID: "consumer", TrackID: "consumer", Rung: 1, Branch: modern.BranchCore, MinEducation: 10, WageMult: 0.72, BandwidthCost: 40, RemoteTier: modern.RemoteOnsite},
	}, nil)
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{
		State: ws, Bus: bus, Components: reg,
		Catalog: mockCareerCatalog{
			resources: map[kernel.ResourceID]kernel.ResourceDef{
				"usd": {ID: "usd", Symbol: "$"},
				"eur": {ID: "eur", Symbol: "€"},
			},
		},
	}

	// 1. Redenomination scales queued ws.PendingInterrupts Amount & ParamMoney fields.
	ws.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "intr_redenom_1",
		StoryletID: modern.StoryletCareerLayoffNotice,
		Resource:   "usd",
		Amount:     500_000,
		Title:      kernel.NewTextRef("k.title", map[string]kernel.ParamValue{"Amt": kernel.MoneyValParam(500_000, "usd")}),
		Body:       kernel.NewTextRef("k.body", map[string]kernel.ParamValue{"Monthly": kernel.MoneyValParam(500_000, "usd"), "Salary": kernel.MoneyValParam(1_000_000, "usd")}),
		Choices:    []kernel.InterruptChoice{{ID: "c1", Label: kernel.NewTextRef("k.choice", map[string]kernel.ParamValue{"Offer": kernel.MoneyValParam(750_000, "usd")})}},
	}}
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain redenom: %v", err)
	}
	intr := ws.PendingInterrupts[0]
	if intr.Amount != 500 ||
		intr.Title.Params["Amt"].Money.Amount != 500 ||
		intr.Body.Params["Monthly"].Money.Amount != 500 ||
		intr.Body.Params["Salary"].Money.Amount != 1000 ||
		intr.Choices[0].Label.Params["Offer"].Money.Amount != 750 {
		t.Fatalf("expected queued interrupt amounts scaled /1000, got amt=%d title=%+v body=%+v choice=%+v",
			intr.Amount, intr.Title.Params, intr.Body.Params, intr.Choices[0].Label.Params)
	}

	// 2. Strict JobSearchTargetTrack="finance" yields 0 off-track interview interrupts when only consumer jobs exist.
	ws.PendingInterrupts = nil
	for step := 0; step < 12; step++ {
		ws.Clock.Tick++
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("strict search tick %d: %v", step, err)
		}
		if err := bus.Drain(ctx); err != nil {
			t.Fatalf("strict search drain %d: %v", step, err)
		}
		if len(ws.PendingInterrupts) != 0 {
			t.Fatalf("expected 0 off-track interrupts under strict filter 'finance', got %+v", ws.PendingInterrupts)
		}
	}

	// 3. Cross-border employer severance draws from SeveranceEmployerCountryID pool when firm has 0 cash and hhUS has 0 EUR.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.JobSearchActive = false
	pc.SeveranceMonthsLeft = 1
	pc.SeveranceMonthlyAmt = 200_000
	pc.SeveranceCurrency = "eur"
	pc.SeverancePayerID = brokeFirm.ID
	pc.SeveranceEmployerCountryID = de.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("cross-border severance tick: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcAfter.SeveranceMonthsLeft != 0 || pcAfter.SeveranceEmployerCountryID != 0 {
		t.Fatalf("expected severance completed and SeveranceEmployerCountryID cleared, got left=%d empCountry=%d",
			pcAfter.SeveranceMonthsLeft, pcAfter.SeveranceEmployerCountryID)
	}
	if ws.Ledger.Balance(actor.ID, "eur") <= 0 || ws.Ledger.Balance(hhDE.ID, "eur") != 10_000_000-200_000 {
		t.Fatalf("expected actor paid from DE HouseholdPoolID, got actorEUR=%d hhDE=%d",
			ws.Ledger.Balance(actor.ID, "eur"), ws.Ledger.Balance(hhDE.ID, "eur"))
	}
}

func TestCareerSabbaticalAndMedicalLeave(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(55, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", IncomeTaxRate: 0.20, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: us.ID, MedianFormalWage: 400_000})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 10_000_000, "firm_seed")

	sabEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(sabEnt, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID,
	})
	_ = kernel.SetComponent(sabEnt, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "software_engineer", SectorID: "tech", Rung: 2, Currency: "usd",
		MonthlySalary: 500_000, BaseMonthlySalary: 500_000, Performance: 68,
	})
	_ = kernel.SetComponent(sabEnt, reg, modern.CompHealth, modern.HealthComponent{
		SabbaticalUntilTick: ws.Clock.Tick + 3,
	})

	leaveEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(leaveEnt, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 34, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID,
	})
	_ = kernel.SetComponent(leaveEnt, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "software_engineer", SectorID: "tech", Rung: 2, Currency: "usd",
		MonthlySalary: 500_000, BaseMonthlySalary: 500_000, Performance: 62,
	})
	_ = kernel.SetComponent(leaveEnt, reg, modern.CompHealth, modern.HealthComponent{
		MedicalLeaveUntilTick: ws.Clock.Tick + 3, MedicalLeavePayRatio: 0.70,
	})

	sys := career.New().WithCatalog(nil, nil)
	ctx := &kernel.TickContext{
		State: ws, Bus: kernel.NewEventBus(), Components: reg,
		Catalog: mockCareerCatalog{resources: map[kernel.ResourceID]kernel.ResourceDef{"usd": {ID: "usd", Symbol: "$"}}},
	}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("career tick: %v", err)
	}
	if ws.Ledger.Balance(sabEnt.ID, "usd") != 0 {
		t.Fatalf("expected $0 salary during sabbatical, got %d", ws.Ledger.Balance(sabEnt.ID, "usd"))
	}
	carSab, _, _ := kernel.GetComponent[modern.CareerComponent](sabEnt, reg, modern.CompCareer)
	if carSab.Performance != 68 {
		t.Fatalf("expected frozen Performance=68 on sabbatical, got %v", carSab.Performance)
	}
	// Medical leave: 0.70 * 500_000 = 350_000 gross -> net 280_000 after 20% tax, frozen Performance=62.
	if got := ws.Ledger.Balance(leaveEnt.ID, "usd"); got != 280_000 {
		t.Fatalf("expected 280_000 net pay on 70%% medical leave (20%% tax), got %d", got)
	}
	carLeave, _, _ := kernel.GetComponent[modern.CareerComponent](leaveEnt, reg, modern.CompCareer)
	if carLeave.Performance != 62 || carLeave.TenureMonths != 1 {
		t.Fatalf("expected frozen Perf=62 and Tenure=1 on medical leave, got %+v", carLeave)
	}
}

func TestCareerMilitaryServicePause(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(56, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "KOR", Currency: "usd", IncomeTaxRate: 0.20, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: cty.ID, MedianFormalWage: 400_000})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 10_000_000, "firm_seed")

	ent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(ent, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 21, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: cty.ID,
		Conscription: modern.ConscriptionState{
			Status: modern.ConscriptionStatusActive, CountryISO3: "KOR", MonthsLeft: 6, JobPausedForService: true,
		},
	})
	_ = kernel.SetComponent(ent, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: cty.ID,
		CareerDefID: "software_engineer", SectorID: "tech", Rung: 2, Currency: "usd",
		MonthlySalary: 500_000, BaseMonthlySalary: 500_000, Performance: 71, TenureMonths: 9,
		ExpatStipendMonthly: 100_000, ExpatStipendMonthsLeft: 3,
	})
	ws.Graph.Add(kernel.Relation{From: ent.ID, To: firm.ID, Kind: kernel.RelEmployedBy})

	sys := career.New().WithCatalog(nil, nil)
	ctx := &kernel.TickContext{
		State: ws, Bus: kernel.NewEventBus(), Components: reg,
		Catalog: mockCareerCatalog{resources: map[kernel.ResourceID]kernel.ResourceDef{"usd": {ID: "usd", Symbol: "$"}}},
	}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("career tick: %v", err)
	}
	if ws.Ledger.Balance(ent.ID, "usd") != 0 {
		t.Fatalf("expected $0 civilian salary/expat stipend while conscripted, got %d", ws.Ledger.Balance(ent.ID, "usd"))
	}
	carAfter, _, _ := kernel.GetComponent[modern.CareerComponent](ent, reg, modern.CompCareer)
	if carAfter.EmployerID != firm.ID || carAfter.Performance != 71 || carAfter.TenureMonths != 9 || carAfter.Rung != 2 {
		t.Fatalf("expected employer/performance/tenure/rung frozen on military pause, got %+v", carAfter)
	}
}

func TestProAthleteSenescencePromoGatesAndContractEnd(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(112, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", IncomeTaxRate: 0.20, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: us.ID, MedianFormalWage: 400_000})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 50_000_000, "firm_seed")

	// 1. Active All-Star Pro Athlete at Age 26 gets Rep boost & ProAthletePeakRung updated; then promo blocked without Skill >= 96 / Rep >= 70.
	star := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:education": 40, "core:stat:reputation": 20, "core:stat:health": 92,
	}})
	ws.ActiveActorID = star.ID
	_ = kernel.SetComponent(star, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 26, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID,
		Innate: modern.InnateAttributes{Physique: 12, Charisma: 12, Intellect: 10, Willpower: 12, Luck: 10},
	})
	_ = kernel.SetComponent(star, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports, Skill: 86, PeakTier: modern.HobbyTierElite}},
	})
	_ = kernel.SetComponent(star, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "pro_athlete_starter", TrackID: "sports", SectorID: "consumer", Rung: 2, Currency: "usd",
		MonthlySalary: 1_040_000, BaseMonthlySalary: 1_040_000, TenureMonths: 23, Performance: 85,
	})
	_ = kernel.SetComponent(star, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "pro_athlete_allstar", TrackID: "sports", SectorID: "consumer", Rung: 3, Currency: "usd",
		MonthlySalary: 1_800_000, BaseMonthlySalary: 1_800_000, TenureMonths: 23, Performance: 85,
	})
	ws.Graph.Add(kernel.Relation{From: star.ID, To: firm.ID, Kind: kernel.RelEmployedBy})

	catalogDefs := []modern.CareerDef{
		{ID: "pro_athlete_starter", NameKey: "modern.career.pro_athlete_starter", TrackID: "sports", SectorID: "consumer", Rung: 2, NextCareerID: "pro_athlete_allstar", MinEducation: 15, WageMult: 2.60},
		{ID: "pro_athlete_allstar", NameKey: "modern.career.pro_athlete_allstar", TrackID: "sports", SectorID: "consumer", Rung: 3, NextCareerID: "pro_athlete_legend", MinEducation: 15, WageMult: 4.50},
		{ID: "pro_athlete_legend", NameKey: "modern.career.pro_athlete_legend", TrackID: "sports", SectorID: "consumer", Rung: 4, MinEducation: 15, WageMult: 7.00},
		{ID: "acclaimed_creative_director", NameKey: "modern.career.acclaimed_creative_director", TrackID: "creative", SectorID: "consumer", Rung: 3, NextCareerID: "cultural_icon", MinEducation: 38, WageMult: 2.45},
		{ID: "cultural_icon", NameKey: "modern.career.cultural_icon", TrackID: "creative", SectorID: "consumer", Rung: 4, MinEducation: 42, WageMult: 3.40},
	}
	sys := career.New().WithCatalog(catalogDefs, nil)
	ctx := &kernel.TickContext{
		State: ws, Bus: kernel.NewEventBus(), Components: reg,
		Catalog: mockCareerCatalog{resources: map[kernel.ResourceID]kernel.ResourceDef{"usd": {ID: "usd", Symbol: "$"}}},
	}
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 1 star: %v", err)
	}
	hobStar, _, _ := kernel.GetComponent[modern.HobbiesComponent](star, reg, modern.CompHobbies)
	if hobStar.ProAthletePeakRung != 3 {
		t.Fatalf("expected ProAthletePeakRung=3, got %d", hobStar.ProAthletePeakRung)
	}
	if star.BaseStats["core:stat:reputation"] <= 20 {
		t.Fatalf("expected pro_athlete_allstar reputation gain, got %.2f", star.BaseStats["core:stat:reputation"])
	}
	// Verify aging senescence at Age 35 drops performance and terminates pro contract when Perf < 25.
	pcStar, _, _ := kernel.GetComponent[modern.PersonComponent](star, reg, modern.CompPerson)
	pcStar.AgeYears = 35
	_ = kernel.SetComponent(star, reg, modern.CompPerson, pcStar)
	carStar, _, _ := kernel.GetComponent[modern.CareerComponent](star, reg, modern.CompCareer)
	carStar.CareerDefID = "pro_athlete_legend"
	carStar.Rung = 4
	carStar.Performance = 25.2 // after 9/12=0.75 drag -> 24.45 < 25 -> contract cut!
	_ = kernel.SetComponent(star, reg, modern.CompCareer, carStar)
	ws.Clock.Tick = 2
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 2 aging cut: %v", err)
	}
	carAfter, _, _ := kernel.GetComponent[modern.CareerComponent](star, reg, modern.CompCareer)
	if carAfter.EmployerID != 0 {
		t.Fatalf("expected pro athlete aging senescence contract cut at Perf < 25, got employer=%d perf=%.2f", carAfter.EmployerID, carAfter.Performance)
	}

	// 2. Also exercise cultural_icon & pro_athlete_allstar promotion gate rejections cleanly.
	cr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:education": 60, "core:stat:reputation": 20, "core:stat:health": 90,
	}})
	_ = kernel.SetComponent(cr, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 28, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID})
	_ = kernel.SetComponent(cr, reg, modern.CompHobbies, modern.HobbiesComponent{PublishedWorks: 1})
	_ = kernel.SetComponent(cr, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "acclaimed_creative_director", TrackID: "creative", SectorID: "consumer", Rung: 3, Currency: "usd",
		MonthlySalary: 800_000, BaseMonthlySalary: 800_000, TenureMonths: 23, Performance: 90,
	})
	rook := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:education": 40, "core:stat:reputation": 20, "core:stat:health": 90,
	}})
	_ = kernel.SetComponent(rook, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 23, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID,
		Innate: modern.InnateAttributes{Physique: 10},
	})
	_ = kernel.SetComponent(rook, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "pro_athlete_starter", TrackID: "sports", SectorID: "consumer", Rung: 2, Currency: "usd",
		MonthlySalary: 1_040_000, BaseMonthlySalary: 1_040_000, TenureMonths: 23, Performance: 90,
	})
	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 3 promo gates: %v", err)
	}
	carCr, _, _ := kernel.GetComponent[modern.CareerComponent](cr, reg, modern.CompCareer)
	carRook, _, _ := kernel.GetComponent[modern.CareerComponent](rook, reg, modern.CompCareer)
	if carCr.CareerDefID != "acclaimed_creative_director" || carRook.CareerDefID != "pro_athlete_starter" {
		t.Fatalf("expected promo gates to block under-qualified promotions: cr=%q rook=%q", carCr.CareerDefID, carRook.CareerDefID)
	}

	// 3. Verify Age 31 pro athlete gets +0.25 Grind gain minus 4/12 drag, and qualified promo gates succeed cleanly.
	young31 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:education": 60, "core:stat:reputation": 75, "core:stat:health": 90,
	}})
	ws.ActiveActorID = young31.ID
	ws.Focus = kernel.FocusGrindCareer
	_ = kernel.SetComponent(young31, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 31, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID,
		Innate: modern.InnateAttributes{Physique: 16, Charisma: 12, Intellect: 12, Willpower: 12, Luck: 12},
	})
	_ = kernel.SetComponent(young31, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports, Skill: 97, PeakTier: modern.HobbyTierElite}},
	})
	_ = kernel.SetComponent(young31, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "pro_athlete_allstar", TrackID: "sports", SectorID: "consumer", Rung: 3, Currency: "usd",
		MonthlySalary: 1_800_000, BaseMonthlySalary: 1_800_000, TenureMonths: 23, Performance: 90,
	})
	ws.Clock.Tick = 4
	_ = sys.Tick(ctx)
	cY31, _, _ := kernel.GetComponent[modern.CareerComponent](young31, reg, modern.CompCareer)
	if cY31.Performance >= 90.0 {
		t.Fatalf("expected Age 31 pro athlete net decline under Grind focus (+0.25 - 0.333), got %.3f", cY31.Performance)
	}

	// 4. Verify qualified cultural_icon & pro_athlete_legend promotions succeed cleanly.
	star.Alive = false
	cr.BaseStats["core:stat:reputation"] = 72
	_ = kernel.SetComponent(cr, reg, modern.CompHobbies, modern.HobbiesComponent{PublishedWorks: 5})
	cCr2, _, _ := kernel.GetComponent[modern.CareerComponent](cr, reg, modern.CompCareer)
	cCr2.TenureMonths = 47
	cCr2.Performance = 95
	_ = kernel.SetComponent(cr, reg, modern.CompCareer, cCr2)
	for tick := 5; tick <= 65; tick += 12 {
		ws.Clock.Tick = kernel.Tick(tick)
		_ = sys.Tick(ctx)
		if cCheck, _, _ := kernel.GetComponent[modern.CareerComponent](cr, reg, modern.CompCareer); cCheck.CareerDefID == "cultural_icon" {
			break
		}
		if cCur, _, _ := kernel.GetComponent[modern.CareerComponent](cr, reg, modern.CompCareer); cCur.EmployerID != 0 {
			cCur.TenureMonths = 23
			cCur.Performance = 95
			_ = kernel.SetComponent(cr, reg, modern.CompCareer, cCur)
		}
	}
	if cFin, _, _ := kernel.GetComponent[modern.CareerComponent](cr, reg, modern.CompCareer); cFin.CareerDefID != "cultural_icon" {
		t.Fatalf("expected qualified creative director to promote to cultural_icon, got %q", cFin.CareerDefID)
	}
}

func TestCareerParentalLeavePayrollAndThirdTrimesterOnsitePenalty(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(57, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", IncomeTaxRate: 0.20, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: us.ID, MedianFormalWage: 400_000})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 10_000_000, "firm_seed")

	pregEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pregEnt, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 31, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID,
		PregnancyMonthsLeft: 2,
	})
	_ = kernel.SetComponent(pregEnt, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "software_engineer", SectorID: "tech", Rung: 2, RemoteTier: modern.RemoteOnsite,
		Currency: "usd", MonthlySalary: 500_000, BaseMonthlySalary: 500_000, Performance: 65,
	})

	parEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parEnt, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 31, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID,
		ParentalLeaveUntilTick: ws.Clock.Tick + 4, ParentalLeavePayRatio: 0.80,
	})
	_ = kernel.SetComponent(parEnt, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "software_engineer", SectorID: "tech", Rung: 2, RemoteTier: modern.RemoteOnsite,
		Currency: "usd", MonthlySalary: 500_000, BaseMonthlySalary: 500_000, Performance: 71,
	})

	sys := career.New().WithCatalog(nil, nil)
	ctx := &kernel.TickContext{
		State: ws, Bus: kernel.NewEventBus(), Components: reg,
		Catalog: mockCareerCatalog{resources: map[kernel.ResourceID]kernel.ResourceDef{"usd": {ID: "usd", Symbol: "$"}}},
	}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("career tick: %v", err)
	}
	// Onsite T3: 0.95 * 500_000 = 475_000 gross -> net 380_000 after 20% tax.
	if got := ws.Ledger.Balance(pregEnt.ID, "usd"); got != 380_000 {
		t.Fatalf("expected 380_000 net pay for onsite third-trimester (-5%% effMult), got %d", got)
	}
	// Parental leave: 0.80 * 500_000 = 400_000 gross -> net 320_000 after 20% tax, frozen Perf=71.
	if got := ws.Ledger.Balance(parEnt.ID, "usd"); got != 320_000 {
		t.Fatalf("expected 320_000 net pay on 80%% parental leave, got %d", got)
	}
	carPar, _, _ := kernel.GetComponent[modern.CareerComponent](parEnt, reg, modern.CompCareer)
	if carPar.Performance != 71 || carPar.TenureMonths != 1 {
		t.Fatalf("expected frozen Perf=71 & Tenure=1 on parental leave, got %+v", carPar)
	}

	// Verify MNC CumulativeMNCMonths, ExpatStipendMonthly payout, and cross-border TZ desync stress & Perf cap.
	mncFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(mncFirm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", MNCGroupID: "mnc:stratos_cloudworks",
	})
	_ = ws.Ledger.Mint(0, mncFirm.ID, "usd", 10_000_000, "mnc_seed")

	jpTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	jpHH := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	jp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(jp, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "JPN", Currency: "usd", IncomeTaxRate: 0.25, TreasuryID: jpTr.ID, HouseholdPoolID: jpHH.ID, TZOffset: 9,
	})
	tok := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(tok, reg, modern.CompCity, modern.CityComponent{CountryID: jp.ID})

	// Update us.TZOffset to -5 -> |(-5) - 9| = 14h (> 9h desync -> 75 perf cap + +3.5 stress).
	usCC, _, _ := kernel.GetComponent[modern.CountryComponent](us, reg, modern.CompCountry)
	usCC.TZOffset = -5
	_ = kernel.SetComponent(us, reg, modern.CompCountry, usCC)

	nomad := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 10}})
	_ = kernel.SetComponent(nomad, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: jp.ID, ResidenceCityID: tok.ID, TaxResidencyCountryID: us.ID,
		EarnedTraits: []string{"global_operator"},
	})
	_ = kernel.SetComponent(nomad, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: mncFirm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "software_engineer", SectorID: "tech", Branch: "mgmt", Rung: 4, RemoteTier: modern.RemoteGlobal,
		Currency: "usd", MonthlySalary: 500_000, BaseMonthlySalary: 500_000, Performance: 92,
		ExpatStipendMonthly: 50_000, ExpatStipendMonthsLeft: 2,
	})
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("v0.14.2 career tick: %v", err)
	}
	nomCar, _, _ := kernel.GetComponent[modern.CareerComponent](nomad, reg, modern.CompCareer)
	if nomCar.CumulativeMNCMonths != 1 || nomCar.ExpatStipendMonthsLeft != 1 || nomCar.Performance > 75 {
		t.Fatalf("expected CumMNC=1 StipendLeft=1 Perf<=75, got %+v", nomCar)
	}
	if nomad.BaseStats["core:stat:stress"] < 13.4 {
		t.Fatalf("expected +3.5 TZ desync stress, got %.2f", nomad.BaseStats["core:stat:stress"])
	}
	if ws.Ledger.Balance(nomad.ID, "usd") != 450_000 { // 500k - 20% tax = 400k + 50k stipend = 450k
		t.Fatalf("expected 450_000 net salary + stipend, got %d", ws.Ledger.Balance(nomad.ID, "usd"))
	}
}

func TestCareerEPLLayoffOrderingAndRungDecayPromotion(t *testing.T) {
	t.Parallel()

	countCountryLayoffs := func(epl float64) int {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(404, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)
		tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
		hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
		cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{"modern:stat:unemployment": 0.04}})
		_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: "TST", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.20, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
			LayoffEPLMult: epl,
		})
		city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: cty.ID, MedianFormalWage: 400_000})
		firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
		_ = ws.Ledger.Mint(0, firm.ID, "usd", 500_000_000, "firm")
		_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, SectorID: "tech", Currency: "usd"})

		npcs := make([]*kernel.Entity, 0, 25)
		for range 25 {
			npc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 20, "core:stat:education": 60}})
			_ = kernel.SetComponent(npc, reg, modern.CompPerson, modern.PersonComponent{
				AgeYears: 30, CitizenshipCountryID: cty.ID, ResidenceCountryID: cty.ID, TaxResidencyCountryID: cty.ID,
				IsPeer: true, Innate: modern.DefaultInnateAttributes(),
			})
			_ = kernel.SetComponent(npc, reg, modern.CompCareer, modern.CareerComponent{
				EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: cty.ID,
				CareerDefID: "junior_developer", SectorID: "tech", Rung: 2, Currency: "usd",
				MonthlySalary: 400_000, BaseMonthlySalary: 400_000, Performance: 68, TenureMonths: 12,
			})
			npcs = append(npcs, npc)
		}
		sys := career.New()
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
		lost := 0
		for m := 1; m <= 60; m++ {
			ws.Clock.Tick = kernel.Tick(m)
			if err := sys.Tick(ctx); err != nil {
				t.Fatalf("career tick %d: %v", m, err)
			}
			for _, npc := range npcs {
				cNow, _, _ := kernel.GetComponent[modern.CareerComponent](npc, reg, modern.CompCareer)
				if cNow.EmployerID == 0 {
					lost++
					_ = kernel.SetComponent(npc, reg, modern.CompCareer, modern.CareerComponent{
						EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: cty.ID,
						CareerDefID: "junior_developer", SectorID: "tech", Rung: 2, Currency: "usd",
						MonthlySalary: 400_000, BaseMonthlySalary: 400_000, Performance: 68, TenureMonths: 12,
					})
				}
			}
		}
		return lost
	}

	deuLost := countCountryLayoffs(1.45)
	usaLost := countCountryLayoffs(0.45)
	if deuLost >= usaLost || usaLost < 5 {
		t.Fatalf("expected strict OECD EPL layoff protection DEU < USA over 1500 person-months: deu=%d usa=%d", deuLost, usaLost)
	}

	pL1 := modern.PromotionChanceForRung(1, 84, 36, modern.DefaultInnateAttributes(), nil, 0, true)
	pL4 := modern.PromotionChanceForRung(4, 84, 36, modern.DefaultInnateAttributes(), nil, 0, true)
	if pL4 >= pL1 {
		t.Fatalf("expected rung decay promotion L4 < L1: pL1=%.4f pL4=%.4f", pL1, pL4)
	}
}

func TestEsportsSenescencePromoGatesAndMilitaryVeteran(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(20099, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "pool")
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", IncomeTaxRate: 0.20, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: us.ID, MedianFormalWage: 400_000})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 50_000_000, "firm_seed")

	catalogDefs := []modern.CareerDef{
		{ID: "esports_pro_starter", NameKey: "modern.career.esports_pro_starter", TrackID: "esports", SectorID: "consumer", Rung: 2, NextCareerID: "esports_world_finalist", MinEducation: 18, WageMult: 1.95},
		{ID: "esports_world_finalist", NameKey: "modern.career.esports_world_finalist", TrackID: "esports", SectorID: "consumer", Rung: 3, NextCareerID: "esports_hall_of_famer", MinEducation: 20, WageMult: 3.40},
		{ID: "esports_hall_of_famer", NameKey: "modern.career.esports_hall_of_famer", TrackID: "esports", SectorID: "consumer", Rung: 4, MinEducation: 22, WageMult: 5.20},
		{ID: "enlisted_specialist", NameKey: "modern.career.enlisted_specialist", TrackID: "military", SectorID: "defense", Rung: 1, MinEducation: 20, WageMult: 0.86},
	}
	sys := career.New().WithCatalog(catalogDefs, nil)
	ctx := &kernel.TickContext{
		State: ws, Bus: kernel.NewEventBus(), Components: reg,
		Catalog: mockCareerCatalog{resources: map[kernel.ResourceID]kernel.ResourceDef{"usd": {ID: "usd", Symbol: "$"}}},
	}

	// 1. Esports R3 Rep gain, ProEsportsPeakRung update, FocusGrind throttling at Age 24 vs 27, & blocked promo gates.
	star := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:education": 40, "core:stat:reputation": 20, "core:stat:health": 92,
	}})
	ws.ActiveActorID = star.ID
	ws.Focus = kernel.FocusGrindCareer
	_ = kernel.SetComponent(star, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID,
		Innate: modern.InnateAttributes{Intellect: 12, Charisma: 12, Physique: 12, Willpower: 12, Luck: 12},
	})
	_ = kernel.SetComponent(star, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyEsports, Domain: modern.HobbyDomainTech, Skill: 80, PeakTier: modern.HobbyTierElite}},
	})
	_ = kernel.SetComponent(star, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "esports_world_finalist", TrackID: "esports", SectorID: "consumer", Rung: 3, Currency: "usd",
		MonthlySalary: 1_200_000, BaseMonthlySalary: 1_200_000, TenureMonths: 23, Performance: 85,
	})
	ws.Graph.Add(kernel.Relation{From: star.ID, To: firm.ID, Kind: kernel.RelEmployedBy})

	rookie := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:education": 40, "core:stat:reputation": 10, "core:stat:health": 90,
	}})
	_ = kernel.SetComponent(rookie, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID,
	})
	_ = kernel.SetComponent(rookie, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "esports_pro_starter", TrackID: "esports", SectorID: "consumer", Rung: 2, Currency: "usd",
		MonthlySalary: 780_000, BaseMonthlySalary: 780_000, TenureMonths: 23, Performance: 90,
	})

	// Military veteran grant at 12m tenure.
	mil := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:education": 40, "core:stat:reputation": 10, "core:stat:health": 90,
	}})
	_ = kernel.SetComponent(mil, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 22, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID,
	})
	_ = kernel.SetComponent(mil, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "enlisted_specialist", TrackID: "military", SectorID: "defense", Rung: 1, Currency: "usd",
		MonthlySalary: 344_000, BaseMonthlySalary: 344_000, TenureMonths: 11, Performance: 75,
	})

	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 1 esports/mil: %v", err)
	}
	if !mil.Tags[modern.TagVeteranService] {
		t.Fatal("expected TagVeteranService granted after 12m military tenure")
	}
	hobStar, _, _ := kernel.GetComponent[modern.HobbiesComponent](star, reg, modern.CompHobbies)
	if hobStar.ProEsportsPeakRung != 3 {
		t.Fatalf("expected ProEsportsPeakRung=3, got %d", hobStar.ProEsportsPeakRung)
	}
	carStar, _, _ := kernel.GetComponent[modern.CareerComponent](star, reg, modern.CompCareer)
	carRookie, _, _ := kernel.GetComponent[modern.CareerComponent](rookie, reg, modern.CompCareer)
	if carStar.CareerDefID != "esports_world_finalist" || carRookie.CareerDefID != "esports_pro_starter" {
		t.Fatalf("expected under-qualified esports promotions blocked, got star=%q rookie=%q", carStar.CareerDefID, carRookie.CareerDefID)
	}

	// 2. Age 27 FocusGrind perfAdd=0 + Age 29 senescence cut & R4 peak rep boost check.
	pcStar, _, _ := kernel.GetComponent[modern.PersonComponent](star, reg, modern.CompPerson)
	pcStar.AgeYears = 27
	_ = kernel.SetComponent(star, reg, modern.CompPerson, pcStar)
	ws.Clock.Tick = 2
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 2 age 27: %v", err)
	}
	// Smooth bio-age/performance roster-cut hazard replaces hard age cliffs; advancing age/ticks cuts organically.
	pcStar.AgeYears = 36
	_ = kernel.SetComponent(star, reg, modern.CompPerson, pcStar)
	carStar, _, _ = kernel.GetComponent[modern.CareerComponent](star, reg, modern.CompCareer)
	carStar.Rung = 4
	_ = kernel.SetComponent(star, reg, modern.CompCareer, carStar)
	for tk := kernel.Tick(3); tk <= 36; tk++ {
		ws.Clock.Tick = tk
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d age 36 cut: %v", tk, err)
		}
		carCheck, _, _ := kernel.GetComponent[modern.CareerComponent](star, reg, modern.CompCareer)
		if carCheck.EmployerID == 0 {
			break
		}
	}
	carAfter, _, _ := kernel.GetComponent[modern.CareerComponent](star, reg, modern.CompCareer)
	if carAfter.EmployerID != 0 {
		t.Fatalf("expected late-career esports aging cut to clear EmployerID, got %d", carAfter.EmployerID)
	}
}
