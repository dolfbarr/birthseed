package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func TestV2170HouseholdLifecycleSchoolExchangeResearchAdaptationAndMilitary(t *testing.T) {
	t.Parallel()

	comps := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(comps)
	ws := kernel.NewWorldState(7717, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	ws.Clock.Tick = 12
	bus := kernel.NewEventBus()

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:usa", Alive: true})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:nyc", Alive: true})
	treas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:treas_usa", Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:hh_usa", Alive: true})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:def_usa", Alive: true})
	_ = kernel.SetComponent(cty, comps, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: treas.ID, HouseholdPoolID: hhPool.ID,
		PrimaryEnrollRate: 0.99, SecondaryEnrollRate: 0.98, UpperSecCompletionRate: 0.96,
	})
	_ = kernel.SetComponent(city, comps, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, RentIndex: 1.0,
	})
	_ = kernel.SetComponent(firm, comps, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "defense", Currency: "usd",
	})

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:actor", Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health": 88, "core:stat:stress": 30, "core:stat:education": 55, "core:stat:reputation": 25,
		},
	})
	ws.ActiveActorID = actor.ID
	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:spouse", Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 20}})
	_ = kernel.SetComponent(spouse, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
	})
	ws.Graph.Add(kernel.Relation{Kind: kernel.RelSpouse, From: actor.ID, To: spouse.ID, Strength: 85})
	ws.Graph.Add(kernel.Relation{Kind: kernel.RelSpouse, From: spouse.ID, To: actor.ID, Strength: 85})

	// Seed license item under adaptation bridge.
	licEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:item:med_lic", Alive: true})
	_ = kernel.SetComponent(licEnt, comps, modern.CompItem, modern.ItemComponent{
		DefID: "medical_board_license", JurisdictionISO3: "DEU",
	})
	ws.Graph.Add(kernel.Relation{Kind: kernel.RelOwns, From: actor.ID, To: licEnt.ID})

	_ = kernel.SetComponent(actor, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears:             22,
		BirthTick:            0,
		ResidenceCountryID:   cty.ID,
		ResidenceCityID:      city.ID,
		CitizenshipCountryID: cty.ID,
		LifestyleTier:        modern.LifestyleModest,
		ExamRetakeMonthsLeft: 1,
		SemesterExchange: &modern.SemesterExchangeState{
			HostISO3: "FRA", MonthsLeft: 1, TotalMonths: 6, MonthlyStipend: 60_000, Currency: "usd", ProgramKey: "erasmus",
		},
		ResearchRecords: []modern.ResearchRecord{
			{ID: "p1", Title: "ai_grid", Field: "cs_ict", JournalTier: 1, Citations: 2},
		},
		LicenseAdaptations: []modern.LicenseAdaptationState{
			{ItemDefID: "medical_board_license", TargetISO3: "USA", MonthsLeft: 1, TotalMonths: 12},
		},
		Military: &modern.MilitaryCareerState{
			AcademyActive:         true,
			AcademyID:             "usa_service_academy",
			AcademyBranch:         "aviator",
			AcademyCountryISO3:    "USA",
			AcademyMonthsLeft:     1,
			AcademyStipendMonthly: 160_000,
			AcademyCurrency:       "usd",
		},
	})
	_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, "usd", 500_000, "test:seed")

	sys := household.New()
	ctx := &kernel.TickContext{State: ws, Components: comps, Bus: bus}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("household tick: %v", err)
	}

	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, comps, modern.CompPerson)
	if pcAfter.ExamRetakeMonthsLeft != 0 || pcAfter.ExamRetakeCount != 1 || pcAfter.NationalExamScore <= 0 {
		t.Fatalf("expected retake completion & exam score, got left=%d cnt=%d score=%.1f", pcAfter.ExamRetakeMonthsLeft, pcAfter.ExamRetakeCount, pcAfter.NationalExamScore)
	}
	if pcAfter.SemesterExchange != nil {
		t.Fatal("expected semester exchange completed and cleared")
	}
	if pcAfter.ResearchRecords[0].Citations <= 2 {
		t.Fatalf("expected annual citation accrual at tick 12, got %d", pcAfter.ResearchRecords[0].Citations)
	}
	if len(pcAfter.LicenseAdaptations) != 0 {
		t.Fatalf("expected adaptation completed, got %+v", pcAfter.LicenseAdaptations)
	}
	icAfter, _, _ := kernel.GetComponent[modern.ItemComponent](licEnt, comps, modern.CompItem)
	if icAfter.JurisdictionISO3 != "USA" {
		t.Fatalf("expected adapted license jurisdiction USA, got %q", icAfter.JurisdictionISO3)
	}
	if pcAfter.Military == nil || pcAfter.Military.AcademyActive || pcAfter.Military.ObligationMonthsLeft < 60 {
		t.Fatalf("expected academy graduation & officer obligation, got %+v", pcAfter.Military)
	}
	carAfter, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, comps, modern.CompCareer)
	if !hasCar || carAfter.CareerDefID != "military_aviator" {
		t.Fatalf("expected commissioned military_aviator career after aviator academy, got %+v", carAfter)
	}

	// Test 20-year vested military pension payout immediately upon leaving military (age 40, not civilian-retired).
	_ = kernel.SetComponent(actor, comps, modern.CompCareer, modern.CareerComponent{})
	pcAfter.Military.PensionVested = true
	pcAfter.Military.PensionCountryID = cty.ID
	pcAfter.Military.PensionCurrency = "usd"
	pcAfter.Military.PensionBaseMonthlyReal = 1_000_000
	pcAfter.Military.PensionReplacementPct = 0.45
	_ = kernel.SetComponent(actor, comps, modern.CompPerson, pcAfter)
	balBeforePen := ws.Ledger.Balance(actor.ID, "usd")
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("pension tick: %v", err)
	}
	if ws.Ledger.Balance(actor.ID, "usd") <= balBeforePen {
		t.Fatal("expected immediate 20-year defined-benefit military pension payout")
	}

	// Test Line-of-Duty Survivor Gratuity + monthly survivor stipend on active-duty death.
	_ = kernel.SetComponent(actor, comps, modern.CompCareer, carAfter)
	spBalBefore := ws.Ledger.Balance(spouse.ID, "usd")
	household.PayLineOfDutySurvivorGratuity(ctx, actor, pcAfter, modern.CityComponent{MedianFormalWage: 500_000}, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: treas.ID})
	if ws.Ledger.Balance(spouse.ID, "usd") <= spBalBefore {
		t.Fatal("expected SFC survivor gratuity transfer to spouse")
	}
	spPC, _, _ := kernel.GetComponent[modern.PersonComponent](spouse, comps, modern.CompPerson)
	if spPC.SurvivorStipend == nil || spPC.SurvivorStipend.MonthsLeft != 120 {
		t.Fatalf("expected 120m survivor stipend on spouse, got %+v", spPC.SurvivorStipend)
	}

	// Cover MagnetSchool, youth quirks, futoko onset, GI-Bill stipend, SurvivorStipend monthly tick, and part-time degree dropout/thesis defense.
	youth := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:youth", Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 85, "core:stat:stress": 90, "core:stat:education": 35, "core:stat:reputation": 15},
	})
	_ = kernel.SetComponent(youth, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears: 14, BirthTick: ws.Clock.Tick - 14*12, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		SchoolStatus: modern.SchoolStatusEnrolled, SecondaryEnrolled: true, MagnetSchool: modern.MagnetGiftedScience,
	})
	_ = kernel.SetComponent(youth, comps, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyCoding, Active: true, Skill: 25}},
	})
	_ = kernel.SetComponent(youth, comps, modern.CompHealth, modern.HealthComponent{
		Chronics: []modern.ChronicCondition{{Kind: modern.MHKindAnxiety, Stage: "undiagnosed", Severity: 0.6}},
	})

	// Master's thesis defense graduation + GI-Bill stipend + part-time degree dropout credit carryover.
	grad := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:grad", Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 85, "core:stat:stress": 15, "core:stat:education": 80, "core:stat:reputation": 25},
	})
	gpc := modern.PersonComponent{
		AgeYears: 25, BirthTick: ws.Clock.Tick - 25*12, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		CitizenshipCountryID: cty.ID, LifestyleTier: modern.LifestyleModest,
		Military: &modern.MilitaryCareerState{GIBillEligible: true, GIBillMonthsRemaining: 12},
	}
	gpc.SyncEnrolledDegrees([]modern.EnrolledDegree{{
		Tier: modern.DegreeMasters, MonthsLeft: 2, TotalMonths: 24, MajorID: "cs_ict", CountryISO3: "USA",
		StudyMode: modern.StudyModePartTimeEvening, ThesisTopic: "distributed_consensus",
	}})
	_ = kernel.SetComponent(grad, comps, modern.CompPerson, gpc)

	// Switch active actor to youth for quirk sampling + futoko check, then run ticks.
	ws.ActiveActorID = youth.ID
	for i := 0; i < 4; i++ {
		ws.Clock.Tick++
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("extended tick %d: %v", i, err)
		}
	}
	yPC, _, _ := kernel.GetComponent[modern.PersonComponent](youth, comps, modern.CompPerson)
	if len(yPC.PersonalQuirks) == 0 {
		t.Fatal("expected PersonalQuirks sampled for active youth")
	}
	gPCAfter, _, _ := kernel.GetComponent[modern.PersonComponent](grad, comps, modern.CompPerson)
	if len(gPCAfter.ResearchRecords) == 0 || !gPCAfter.ResearchRecords[0].IsThesis {
		t.Fatalf("expected Master's thesis defense recorded in ResearchRecords, got %+v", gPCAfter.ResearchRecords)
	}
	if gPCAfter.Military.GIBillMonthsRemaining >= 12 {
		t.Fatalf("expected GI-Bill housing stipend paid during enrollment, remaining=%d", gPCAfter.Military.GIBillMonthsRemaining)
	}
	spPCAfter, _, _ := kernel.GetComponent[modern.PersonComponent](spouse, comps, modern.CompPerson)
	if spPCAfter.SurvivorStipend == nil || spPCAfter.SurvivorStipend.MonthsLeft >= 120 {
		t.Fatalf("expected SurvivorStipend decremented across ticks, got %+v", spPCAfter.SurvivorStipend)
	}

	// Verify age-12 secondary track assignment and age-18 national exam scoring.
	teen := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:teen", Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 85, "core:stat:stress": 20, "core:stat:education": 55, "core:stat:reputation": 10},
	})
	ws.ActiveActorID = teen.ID
	_ = kernel.SetComponent(teen, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears: 11, BirthTick: ws.Clock.Tick - 12*12, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		CitizenshipCountryID: cty.ID, PrimaryEnrolled: true, SchoolStatus: modern.SchoolStatusEnrolled,
	})
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("age12 tick: %v", err)
	}
	tpc12, _, _ := kernel.GetComponent[modern.PersonComponent](teen, comps, modern.CompPerson)
	if tpc12.SecondaryTrackID == "" {
		t.Fatal("expected country-authentic SecondaryTrackID assigned at age 12")
	}
	tpc12.AgeYears = 17
	tpc12.BirthTick = ws.Clock.Tick - 18*12
	tpc12.SecondaryEnrolled = true
	_ = kernel.SetComponent(teen, comps, modern.CompPerson, tpc12)
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("age18 tick: %v", err)
	}
	tpc18, _, _ := kernel.GetComponent[modern.PersonComponent](teen, comps, modern.CompPerson)
	if tpc18.NationalExamID == "" || tpc18.NationalExamScore <= 0 {
		t.Fatalf("expected national entrance exam recorded at age 18, got id=%q score=%.1f", tpc18.NationalExamID, tpc18.NationalExamScore)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}
