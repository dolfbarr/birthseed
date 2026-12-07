package household_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/household"
)

func TestHouseholdV08DegreeGraduationDeferredLoanAndJobSearchLoad(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(808, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	trUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hhUS.ID, "usd", 50_000_000, "init")

	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:usa", Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: trUS.ID, HouseholdPoolID: hhUS.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:nyc", Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: us.ID, MedianFormalWage: 680_000, RentIndex: 1.2, CostOfLivingMult: 1.1,
	})

	hero := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":     88,
			"core:stat:stress":     15,
			"core:stat:education":  55,
			"core:stat:reputation": 10,
			"core:stat:credit":     700,
		},
	})
	_ = ws.Ledger.Mint(0, hero.ID, "usd", 5_000_000, "hero_cash")
	ws.ActiveActorID = hero.ID

	// 1. Enrolled Bachelor's with optional Minor (+4 BW) + active Job Search (+8 BW unemployed) + Deferred Student Loan graduating next tick.
	_ = kernel.SetComponent(hero, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:               22,
		BirthTick:              -264,
		CitizenshipCountryID:   us.ID,
		ResidenceCountryID:     us.ID,
		ResidenceCityID:        city.ID,
		LifestyleTier:          modern.LifestyleModest,
		SchoolStatus:           modern.SchoolStatusCompleted,
		EnrolledDegree:         modern.DegreeBachelors,
		EnrolledMajor:          "cs_ict",
		EnrolledSpecialization: "ai_ml",
		EnrolledMinorMajor:     "economics_finance",
		EnrolledCountryISO3:    "USA",
		DegreeMonthsLeft:       1,
		JobSearchActive:        true,
		PendingStudentLoans: []modern.DeferredStudentLoan{{
			Principal:  2_000_000,
			Currency:   "usd",
			AnnualRate: 0.055,
			PayeeID:    hhUS.ID,
			TermMonths: 120,
			DegreeTier: modern.DegreeBachelors,
		}},
		Innate: modern.InnateAttributes{Intellect: 14, Physique: 12, Charisma: 11, Willpower: 12, Luck: 10},
	})

	sys := household.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("graduation tick: %v", err)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](hero, reg, modern.CompPerson)
	if pc.EnrolledDegree != "" || pc.EnrolledMajor != "" || pc.EnrolledMinorMajor != "" {
		t.Fatalf("expected enrollment fields cleared after graduation: %+v", pc)
	}
	if len(pc.EarnedDegrees) != 1 || pc.EarnedDegrees[0].MajorID != "cs_ict" || pc.EarnedDegrees[0].MinorMajorID != "economics_finance" || pc.EarnedDegrees[0].CountryISO3 != "USA" {
		t.Fatalf("expected structured EarnedDegree recorded: %+v", pc.EarnedDegrees)
	}
	if !modern.HasDegree(pc.Degrees, modern.DegreeBachelors) {
		t.Fatalf("expected legacy Degrees synced with bachelors: %+v", pc.Degrees)
	}
	if len(pc.PendingStudentLoans) != 0 {
		t.Fatalf("expected pending student loans activated and cleared, got %+v", pc.PendingStudentLoans)
	}
	foundLoan := false
	for _, ct := range ws.Contracts.Items {
		if ct.Active && ct.Kind == "student_loan:bachelors" && ct.Payer == hero.ID && ct.Amount > 0 {
			foundLoan = true
			break
		}
	}
	if !foundLoan {
		t.Fatalf("expected active 120-month student_loan:bachelors contract after graduation, got %+v", ws.Contracts.Items)
	}

	// 2. Employed + JobSearchActive adds +12 BW and higher ambient stress than unemployed (+8 BW).
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(hero, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, BandwidthCost: 40, MonthlySalary: 600_000, Currency: "usd",
	})
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("employed job search tick: %v", err)
	}
	pcEmp, _, _ := kernel.GetComponent[modern.PersonComponent](hero, reg, modern.CompPerson)
	if pcEmp.BandwidthUsed < 57 { // 40 job + 12 search + 5 modest
		t.Fatalf("expected employed JobSearchActive BW >= 57, got %d", pcEmp.BandwidthUsed)
	}
}

func TestStudyAbroadGraduationConvertsStudentVisaToPostStudyWork(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(141, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "eur", Symbol: "€", BaseFX: 0.92},
	}, 1, 2, 3)

	trDE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhDE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hhDE.ID, "eur", 50_000_000, "init")

	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:deu", Alive: true})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", CPIIndex: 1.0, TreasuryID: trDE.ID, HouseholdPoolID: hhDE.ID,
	})
	usa := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:usa", Alive: true})
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "eur", CPIIndex: 1.0})
	berlin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:berlin", Alive: true})
	_ = kernel.SetComponent(berlin, reg, modern.CompCity, modern.CityComponent{
		CountryID: deu.ID, MedianFormalWage: 420_000, RentIndex: 1.0, CostOfLivingMult: 1.0,
	})

	hero := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10, "core:stat:education": 65, "core:stat:reputation": 10},
	})
	ws.ActiveActorID = hero.ID
	_ = kernel.SetComponent(hero, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, BirthTick: -288, CitizenshipCountryID: usa.ID,
		ResidenceCountryID: deu.ID, ResidenceCityID: berlin.ID,
		LifestyleTier: modern.LifestyleModest, EnrolledDegree: modern.DegreeMasters,
		EnrolledMajor: "cs_ict", EnrolledCountryISO3: "DEU", DegreeMonthsLeft: 1,
		LanguageFluencies: map[string]float64{modern.LangEnglish: 100.0, modern.LangGerman: 52.0},
		ActiveVisas: []modern.VisaRecord{{
			CountryISO3: "DEU", CountryID: deu.ID, Kind: modern.VisaStudent,
			GrantedAtTick: 0, ExpiresAtTick: 36, WorkRight: modern.WorkRightPartTime,
		}},
	})

	sys := household.New()
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("grad tick: %v", err)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](hero, reg, modern.CompPerson)
	av := modern.FindActiveVisa(pc.ActiveVisas, "DEU", ws.Clock.Tick)
	if av == nil || av.Kind != modern.VisaPostStudyWork || av.WorkRight != modern.WorkRightFull {
		t.Fatalf("expected VisaStudent converted to VisaPostStudyWork with full rights, got %+v", av)
	}
	if av.ExpiresAtTick-av.GrantedAtTick != 18 {
		t.Fatalf("expected 18m DEU Job-Seeker PSW duration, got %d", av.ExpiresAtTick-av.GrantedAtTick)
	}
	if pc.LanguageFluencies[modern.LangGerman] < 62.0 {
		t.Fatalf("expected +10 host language completion bonus >= 62, got %.1f", pc.LanguageFluencies[modern.LangGerman])
	}
	if hero.BaseStats["core:stat:reputation"] < 20.0 {
		t.Fatalf("expected graduation +4 international reputation boost, got %.1f", hero.BaseStats["core:stat:reputation"])
	}
}

func TestUniversityAnnualAcademicDropoutAndLoanActivation(t *testing.T) {
	t.Parallel()

	droppedSeed := false
	for seed := uint64(1); seed <= 40 && !droppedSeed; seed++ {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)
		hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
		_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "init")

		usa := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
		_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
		})
		nyc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(nyc, reg, modern.CompCity, modern.CityComponent{
			CountryID: usa.ID, MedianFormalWage: 500_000, RentIndex: 1.0, CostOfLivingMult: 1.0,
		})
		student := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true,
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 88, "core:stat:education": 30},
		})
		ws.ActiveActorID = student.ID
		_ = kernel.SetComponent(student, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 19, CitizenshipCountryID: usa.ID, ResidenceCountryID: usa.ID, ResidenceCityID: nyc.ID,
			LifestyleTier: modern.LifestyleModest, EnrolledDegree: modern.DegreeBachelors,
			EnrolledMajor: "cs_ict", EnrolledCountryISO3: "USA", EnrolledUniTier: modern.UniTier4OpenUnderresourced,
			DegreeMonthsLeft: 37,
			Innate:           modern.InnateAttributes{Intellect: 7, Willpower: 7, Charisma: 10, Physique: 10, Luck: 10},
			CongenitalTraits: []string{modern.CongSlowLearner},
			PendingStudentLoans: []modern.DeferredStudentLoan{{
				DegreeTier: modern.DegreeBachelors, Principal: 1_200_000, AnnualRate: 0.05,
				TermMonths: 120, PayeeID: hh.ID, Currency: "usd",
			}},
		})

		sys := household.New()
		ws.Clock.Tick = 1
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
			t.Fatalf("dropout tick: %v", err)
		}
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](student, reg, modern.CompPerson)
		if pc.EnrolledDegree == "" && pc.DegreeMonthsLeft == 0 {
			if modern.HasDegree(pc.Degrees, modern.DegreeBachelors) {
				t.Fatal("dropout must not award degree")
			}
			if len(pc.PendingStudentLoans) != 0 || len(ws.Contracts.ActiveOutflows()) == 0 {
				t.Fatalf("expected dropout to activate pending student loan contract: pending=%v active=%d",
					pc.PendingStudentLoans, len(ws.Contracts.ActiveOutflows()))
			}
			droppedSeed = true
		}
	}
	if !droppedSeed {
		t.Fatal("expected stressed underprepared open-uni student to trigger annual academic dropout across 40 seeds")
	}
}
