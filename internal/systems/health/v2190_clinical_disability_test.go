package health_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/health"
)

func TestV2190ClinicalDisabilityAndSEIRCoverage(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(219055, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:             "JPN",
		Currency:         "usd",
		LifeExpectancy:   84.0,
		HealthcareRegime: modern.HealthRegimeUTF,
		HouseholdPoolID:  hhPool.ID,
		GDPPerCapitaUSD:  40_000,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	seir := modern.SeedCitySEIRWave("seasonal_respiratory", 2.2)
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID:        cty.ID,
		MedianFormalWage: 400_000,
		CostOfLivingMult: 1.0,
		EpidemicSEIR:     &seir,
	})

	p := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health": 65,
			"core:stat:stress": 82,
		},
	})
	kin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: p.ID, To: kin.ID, Kind: kernel.RelSibling, Symmetric: true, Strength: 80})
	ws.ActiveActorID = p.ID
	_ = ws.Ledger.Transfer(0, hhPool.ID, p.ID, "usd", 50_000_000, "test:seed", true)

	_ = kernel.SetComponent(p, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           48,
		BiologicalSex:      modern.BioSexFemale,
		ResidenceCountryID: cty.ID,
		ResidenceCityID:    city.ID,
		FrailtyZ:           1.05,
		Disability: &modern.DisabilityProfile{
			Autism:           true,
			HikikomoriActive: true,
			HikikomoriMonths: 5,
			MobilityGMFCS:    2,
		},
	})
	_ = kernel.SetComponent(p, reg, modern.CompHealth, modern.HealthComponent{
		SocialIsolationMonths: 14,
		Chronics: []modern.ChronicCondition{
			{Kind: "cardiovascular", Stage: "undiagnosed", Severity: 50},
			{Kind: modern.ChronicSickleCell, Stage: "uncontrolled", Severity: 45},
		},
		CardiacRehab: &modern.CardiacRehabState{
			Active:              true,
			MonthsLeft:          2,
			StentPlaced:         true,
			SecondaryMedsActive: true,
			EventsCount:         1,
		},
		Oncology: &modern.OncologyState{
			Active:            true,
			Site:              modern.ScreenMammography,
			Stage:             modern.OncologyStage1,
			MonthsInTreatment: 3,
			RelapseRisk:       0.02,
		},
		OrganFailure: &modern.OrganFailureState{
			Organ:                modern.OrganKindKidney,
			OnDialysis:           true,
			OnWaitlist:           true,
			WaitlistMonths:       24,
			ImmunosuppressActive: true,
		},
		Palliative: &modern.PalliativeCareState{
			TerminalPrognosis: true,
			ElectedHospice:    true,
		},
		RoutineHabits: &modern.RoutineHealthHabits{
			DentalNeglectMonths: 36,
			SleepQuality:        50,
			DietQuality:         55,
		},
		Acute: &modern.AcuteEpisode{
			Kind: "viral_uri", Vector: "cmnn", Severity: "mild", MonthsLeft: 3, TreatedTier: "private", StartedAtTick: 0,
		},
		Injury: &modern.InjuryCondition{
			Kind: "sprain_minor", Severity: "minor", MonthsLeft: 3, EfficiencyPen: -0.10, StartedAtTick: 0,
		},
	})

	sys := health.New()
	bus := kernel.NewEventBus()
	for tick := kernel.Tick(1); tick <= 12; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ctx := &kernel.TickContext{State: ws, Components: reg, Bus: bus}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("health tick %d: %v", tick, err)
		}
		if tick == 4 {
			// Exercise transplanted immunosuppression & oncology remission/surveillance branches.
			hc, _, _ := kernel.GetComponent[modern.HealthComponent](p, reg, modern.CompHealth)
			if hc.OrganFailure != nil {
				hc.OrganFailure.Transplanted = true
				hc.OrganFailure.OnWaitlist = false
				hc.OrganFailure.OnDialysis = false
			}
			if hc.Oncology != nil {
				hc.Oncology.Active = false
				hc.Oncology.InRemission = true
				hc.Oncology.RemissionMonths = 59
			}
			_ = kernel.SetComponent(p, reg, modern.CompHealth, hc)
			pc, _, _ := kernel.GetComponent[modern.PersonComponent](p, reg, modern.CompPerson)
			pc.Disability.AccommodationsGranted = true
			pc.Disability.MaskingBurnout = 30
			_ = kernel.SetComponent(p, reg, modern.CompPerson, pc)
		}
	}

	cAfter, _, _ := kernel.GetComponent[modern.CityComponent](city, reg, modern.CompCity)
	if cAfter.EpidemicSEIR == nil || cAfter.EpidemicSEIR.PeakI <= 0.005 {
		t.Fatalf("expected SEIR epidemic wave to progress on city, got %+v", cAfter.EpidemicSEIR)
	}
	hcAfter, _, _ := kernel.GetComponent[modern.HealthComponent](p, reg, modern.CompHealth)
	if hcAfter.AllostaticLoad <= 0 {
		t.Fatalf("expected positive McEwen allostatic load accumulated, got %.3f", hcAfter.AllostaticLoad)
	}
}

func TestV2190UnpaidClinicalMedicalCollectionsAndPartialCash(t *testing.T) {
	t.Parallel()
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(219099, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:             "USA",
		Currency:         "usd",
		LifeExpectancy:   79.0,
		HealthcareRegime: modern.HealthRegimeHOP,
		HouseholdPoolID:  hhPool.ID,
		GDPPerCapitaUSD:  75_000,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID:        cty.ID,
		MedianFormalWage: 500_000,
		CostOfLivingMult: 1.2,
	})
	p := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health": 60,
			"core:stat:stress": 50,
		},
	})
	ws.ActiveActorID = p.ID
	_ = kernel.SetComponent(p, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           45,
		ResidenceCountryID: cty.ID,
		ResidenceCityID:    city.ID,
	})
	_ = kernel.SetComponent(p, reg, modern.CompHealth, modern.HealthComponent{
		Oncology: &modern.OncologyState{
			Active:            true,
			Site:              modern.ScreenColonoscopy,
			Stage:             modern.OncologyStage2,
			MonthsInTreatment: 1,
		},
		OrganFailure: &modern.OrganFailureState{
			Organ:                modern.OrganKindKidney,
			OnDialysis:           true,
			OnWaitlist:           true,
			ImmunosuppressActive: true,
		},
		Palliative: &modern.PalliativeCareState{
			TerminalPrognosis: true,
			ElectedHospice:    true,
		},
	})
	// Seed minimal cash ($50) so partial payment + unpaid collections accrual + multi-tick arrears stacking all execute.
	_ = ws.Ledger.Transfer(0, hhPool.ID, p.ID, "usd", 5_000, "test:seed", true)

	sys := health.New()
	bus := kernel.NewEventBus()
	for tick := kernel.Tick(1); tick <= 3; tick++ {
		ws.Clock.Tick = tick
		ctx := &kernel.TickContext{State: ws, Components: reg, Bus: bus}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("health tick %d: %v", tick, err)
		}
	}
	var medDebt kernel.Amount
	for _, c := range ws.Contracts.OutflowsForPayer(p.ID) {
		if c.Kind == health.MedicalCollectionsContractKind {
			medDebt += c.ArrearsAmount
		}
	}
	if medDebt <= 0 {
		t.Fatalf("PT-55: expected unpaid clinical bills to accrue into medical_collections contract, got %d", medDebt)
	}
}
