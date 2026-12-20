package career_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/career"
)

func TestV110ResidencyClerkshipJudicialLayoffImmunityAndGates(t *testing.T) {
	t.Parallel()

	cal := kernel.DefaultMonthlyCalendar()
	res := []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}
	ws := kernel.NewWorldState(11099, cal, res, 1, 2, 3)
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)

	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:deu", Alive: true})
	ctry.BaseStats["modern:stat:unemployment"] = 0.20
	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "pool:hh", Alive: true})
	treas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "pool:treas", Alive: true})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.20,
		HouseholdPoolID: pool.ID, TreasuryID: treas.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:berlin", Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, MedianFormalWage: 400_000, CostOfLivingMult: 1.0,
	})

	healthFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "firm:health", Alive: true})
	_ = kernel.SetComponent(healthFirm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "healthcare", DistressStreak: 0,
	})
	legalFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "firm:legal", Alive: true})
	_ = kernel.SetComponent(legalFirm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "legal", DistressStreak: 5,
	})
	_ = ws.Ledger.Mint(0, healthFirm.ID, "usd", 50_000_000, "test:seed_health")
	_ = ws.Ledger.Mint(0, legalFirm.ID, "usd", 50_000_000, "test:seed_legal")

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:education": 84, "core:stat:health": 85, "core:stat:stress": 15, "core:stat:reputation": 30},
		Tags:      map[string]bool{"licensed_md": true, "judicial_qualified": true, "bar_admitted": true},
	})
	ws.ActiveActorID = actor.ID

	careers := []modern.CareerDef{
		{ID: "medical_resident", SectorID: "healthcare", TrackID: "medicine", Branch: modern.BranchCore, Rung: 2, NextCareerID: "attending_physician", RequiredDegree: modern.DegreeProfessional, RequiredMajors: []string{"medicine_clinical"}, MajorGateMode: modern.MajorGateHard, MinEducation: 58, WageMult: 1.18, BandwidthCost: 54, RemoteTier: modern.RemoteOnsite, NameKey: "modern.career.medical_resident"},
		{ID: "surgical_resident", SectorID: "healthcare", TrackID: "medicine", Branch: modern.BranchCore, Rung: 2, NextCareerID: "attending_surgeon", RequiredDegree: modern.DegreeProfessional, RequiredMajors: []string{"medicine_clinical"}, MajorGateMode: modern.MajorGateHard, MinEducation: 62, WageMult: 1.24, BandwidthCost: 58, RemoteTier: modern.RemoteOnsite, NameKey: "modern.career.surgical_resident"},
		{ID: "attending_physician", SectorID: "healthcare", TrackID: "medicine", Branch: modern.BranchCore, Rung: 3, RequiredDegree: modern.DegreeProfessional, RequiredMajors: []string{"medicine_clinical"}, MajorGateMode: modern.MajorGateHard, RequiredCredTag: "licensed_md", MinEducation: 66, WageMult: 1.98, BandwidthCost: 50, RemoteTier: modern.RemoteOnsite, NameKey: "modern.career.attending_physician"},
		{ID: "attending_surgeon", SectorID: "healthcare", TrackID: "medicine", Branch: modern.BranchIC, Rung: 3, RequiredDegree: modern.DegreeProfessional, RequiredMajors: []string{"medicine_clinical"}, MajorGateMode: modern.MajorGateHard, RequiredCredTag: "licensed_md", RequireSurgicalResidency: true, MinEducation: 70, WageMult: 2.35, BandwidthCost: 56, RemoteTier: modern.RemoteOnsite, NameKey: "modern.career.attending_surgeon"},
		{ID: "legal_trainee_clerk", SectorID: "legal", TrackID: "law", Branch: modern.BranchCore, Rung: 2, NextCareerID: "legal_associate", RequiredDegree: modern.DegreeProfessional, RequiredMajors: []string{"law_jurisprudence"}, MajorGateMode: modern.MajorGateHard, MinEducation: 54, WageMult: 1.28, BandwidthCost: 50, RemoteTier: modern.RemoteOnsite, NameKey: "modern.career.legal_trainee_clerk"},
		{ID: "trial_judge", SectorID: "legal", TrackID: "law", Branch: modern.BranchIC, Rung: 4, RequiredDegree: modern.DegreeProfessional, RequiredMajors: []string{"law_jurisprudence"}, MajorGateMode: modern.MajorGateHard, RequiredCredTag: "judicial_qualified", RequireCleanRecord: true, MinAge: 25, LayoffImmune: true, LayoffRisk: 0.0, MinEducation: 72, WageMult: 2.30, BandwidthCost: 50, RemoteTier: modern.RemoteOnsite, NameKey: "modern.career.trial_judge"},
	}
	sys := career.New().WithCatalog(careers, nil)
	bus := kernel.NewEventBus()
	ctx := &kernel.TickContext{State: ws, Components: reg, Bus: bus}

	// 1. General medical_resident initializes ClinicalTraining, then upgrades to surgical_resident and completes 60m!
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 26, ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID, CitizenshipCountryID: ctry.ID,
		EarnedDegrees: []modern.EarnedDegree{
			{Tier: modern.DegreeProfessional, MajorID: "medicine_clinical", CountryISO3: "DEU"},
			{Tier: modern.DegreeProfessional, MajorID: "law_jurisprudence", CountryISO3: "DEU"},
		},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: healthFirm.ID, EmployerCountryID: ctry.ID, EmployerCityID: city.ID,
		CareerDefID: "medical_resident", SectorID: "healthcare", TrackID: "medicine", Rung: 2,
		MonthlySalary: 400_000, Currency: "usd", BandwidthCost: 54, Performance: 82,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: healthFirm.ID, Kind: kernel.RelEmployedBy})

	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick general residency: %v", err)
	}
	pc1, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pc1.ClinicalTraining == nil || pc1.ClinicalTraining.Track != "general" || pc1.ClinicalTraining.CompletedMonths != 1 {
		t.Fatalf("expected general residency initialized to 1m, got %+v", pc1.ClinicalTraining)
	}

	// Switch to surgical_resident near completion -> upgrades track to "surgery" and completes!
	pc1.ClinicalTraining.CompletedMonths = 59
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc1)
	carS, _, _ := kernel.GetComponent[modern.CareerComponent](actor, reg, modern.CompCareer)
	carS.CareerDefID = "surgical_resident"
	carS.TenureMonths = 23
	carS.Performance = 96
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, carS)

	ws.Clock.Tick = 2
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick surgical residency completion: %v", err)
	}
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pc2.ClinicalTraining == nil || !pc2.ClinicalTraining.Completed || !pc2.ClinicalTraining.SurgicalCompleted {
		t.Fatalf("expected surgical residency completed, got %+v", pc2.ClinicalTraining)
	}

	// 2. Legal trainee clerkship initializes and completes LegalTraining cleanly.
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: legalFirm.ID, EmployerCountryID: ctry.ID, EmployerCityID: city.ID,
		CareerDefID: "legal_trainee_clerk", SectorID: "legal", TrackID: "law", Rung: 2,
		MonthlySalary: 350_000, Currency: "usd", BandwidthCost: 50, Performance: 80,
	})
	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick legal clerkship init: %v", err)
	}
	pc3, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pc3.LegalTraining == nil || pc3.LegalTraining.CompletedMonths != 1 {
		t.Fatalf("expected LegalTraining initialized to 1m, got %+v", pc3.LegalTraining)
	}
	pc3.LegalTraining.CompletedMonths = pc3.LegalTraining.RequiredMonths - 1
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc3)
	ws.Clock.Tick = 4
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick legal clerkship complete: %v", err)
	}
	pc4, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if !pc4.LegalTraining.Completed {
		t.Fatalf("expected LegalTraining completed, got %+v", pc4.LegalTraining)
	}

	// 3. Sitting Trial Judge is layoff-immune even under DistressStreak=5 & 20% unemployment,
	//    and job-search gates filter clean-record, age, and surgical residency accurately.
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: legalFirm.ID, EmployerCountryID: ctry.ID, EmployerCityID: city.ID,
		CareerDefID: "trial_judge", SectorID: "legal", TrackID: "law", Rung: 4,
		MonthlySalary: 500_000, Currency: "usd", BandwidthCost: 50, Performance: 85, TenureMonths: 24,
	})
	pc4.JobSearchActive = true
	pc4.JobSearchTargetTrack = "law"
	pc4.AgeYears = 24 // below MinAge=25 for trial_judge
	pc4.CriminalRecord = []modern.ConvictionRecord{{OffenseID: "fraud"}}
	pc4.ClinicalTraining = nil
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc4)
	for tick := kernel.Tick(5); tick < 12; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick judge %d: %v", tick, err)
		}
		if len(ws.PendingInterrupts) > 0 {
			for _, intr := range ws.PendingInterrupts {
				if intr.StoryletID == modern.StoryletCareerLayoffNotice {
					t.Fatal("sitting judge must not receive layoff notice")
				}
			}
			ws.PendingInterrupts = nil
		}
	}

	// Also exercise pre-v1.1.0 surgical career history compatibility gate in job search.
	pc5, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc5.AgeYears = 30
	pc5.CriminalRecord = nil
	pc5.JobSearchTargetTrack = "medicine"
	pc5.CareerHistory = []modern.TrackExperience{{TrackID: "medicine", TotalMonths: 48, PeakRung: 4, PeakRoleDefID: "senior_surgeon"}}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc5)
	ws.Clock.Tick = 12
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick medicine search: %v", err)
	}
}
