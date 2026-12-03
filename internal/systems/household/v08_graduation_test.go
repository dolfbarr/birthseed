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
