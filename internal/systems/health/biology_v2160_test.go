package health_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/health"
)

func TestV2160HealthSystemBiologicalMilestonesUnit(t *testing.T) {
	t.Parallel()
	ws := kernel.NewWorldState(2160405, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	bus := kernel.NewEventBus()

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:hh", Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, kernel.ReserveCurrency, 10_000_000, "init")
	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:deu", Alive: true})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:berlin", Alive: true})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Region: "europe", Currency: kernel.ReserveCurrency,
		GDPPerCapitaUSD: 52_000, LifeExpectancy: 81.5, HouseholdPoolID: hh.ID,
		HealthcareRegime: "universal", HealthcareOOPShare: 0.12, IllnessRiskMult: 1.0,
	})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, CostOfLivingMult: 1.0, SettlementTier: "metro",
	})

	// 1. Female entity with lazy menarche & menopause sampling + POI/early/natural menopause + HRT paid & paused.
	fem := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:fem", Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10},
	})
	ws.ActiveActorID = fem.ID
	ws.Clock.Tick = 200
	_ = kernel.SetComponent(fem, reg, modern.CompPerson, modern.PersonComponent{
		BiologicalSex: modern.BioSexFemale, BirthTick: 0, AgeYears: 16,
		ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID,
	})
	_ = kernel.SetComponent(fem, reg, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{{Kind: modern.HabitSmoking, Stage: modern.HabitStageCasual}},
	})

	// 2. Male entity with lazy voice break sampling.
	male := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:male", Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10},
	})
	_ = kernel.SetComponent(male, reg, modern.CompPerson, modern.PersonComponent{
		BiologicalSex: modern.BioSexMale, BirthTick: 0, AgeYears: 14,
		ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID,
	})
	_ = kernel.SetComponent(male, reg, modern.CompHealth, modern.HealthComponent{})

	sys := health.New()
	ctx := &kernel.TickContext{State: ws, Components: reg, Bus: bus}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("health Tick(1): %v", err)
	}
	fPC, _, _ := kernel.GetComponent[modern.PersonComponent](fem, reg, modern.CompPerson)
	if fPC.MenarcheAgeMonths == 0 || !fPC.MenarcheOccurred || fPC.MenopauseAgeMonths == 0 {
		t.Fatalf("expected lazy female milestones sampled, got menarche=%d(%v) meno=%d", fPC.MenarcheAgeMonths, fPC.MenarcheOccurred, fPC.MenopauseAgeMonths)
	}
	mPC, _, _ := kernel.GetComponent[modern.PersonComponent](male, reg, modern.CompPerson)
	if mPC.VoiceBreakAgeMonths == 0 {
		t.Fatal("expected lazy male VoiceBreakAgeMonths sampled")
	}

	// Trigger menarche transition beat explicitly.
	ws.Clock.Tick = 160
	fPC.BirthTick = 0
	fPC.AgeYears = 13
	fPC.MenarcheAgeMonths = 155
	fPC.MenarcheOccurred = false
	_ = kernel.SetComponent(fem, reg, modern.CompPerson, fPC)
	_ = sys.Tick(ctx)
	fPC, _, _ = kernel.GetComponent[modern.PersonComponent](fem, reg, modern.CompPerson)
	if !fPC.MenarcheOccurred {
		t.Fatal("expected MenarcheOccurred beat")
	}

	// Trigger POI (<40), early (40-44), and natural (>=45) menopause beats + paid HRT + unpaid HRT pause.
	_ = ws.Ledger.Transfer(ws.Clock.Tick, hh.ID, fem.ID, kernel.ReserveCurrency, 100_000, "seed_hrt", true)
	for _, tc := range []struct {
		age  int
		tick kernel.Tick
		meno int
	}{
		{37, 444, 440}, // POI
		{42, 504, 500}, // Early
		{51, 612, 608}, // Natural
	} {
		ws.Clock.Tick = tc.tick
		fPC.BirthTick = 0
		fPC.AgeYears = tc.age
		fPC.MenopauseAgeMonths = tc.meno
		fPC.MenopauseOccurred = false
		fPC.SurgicalMenopause = false
		fPC.HRTActive = true
		_ = kernel.SetComponent(fem, reg, modern.CompPerson, fPC)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("health Tick age=%d: %v", tc.age, err)
		}
		fPC, _, _ = kernel.GetComponent[modern.PersonComponent](fem, reg, modern.CompPerson)
		if !fPC.MenopauseOccurred {
			t.Fatalf("expected MenopauseOccurred at age %d", tc.age)
		}
	}

	// Drain balance to trigger HRT pause on insufficient funds.
	bal := ws.Ledger.Balance(fem.ID, kernel.ReserveCurrency)
	if bal > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, fem.ID, hh.ID, kernel.ReserveCurrency, bal, "drain", true)
	}
	fPC.HRTActive = true
	_ = kernel.SetComponent(fem, reg, modern.CompPerson, fPC)
	_ = sys.Tick(ctx)
	fPC, _, _ = kernel.GetComponent[modern.PersonComponent](fem, reg, modern.CompPerson)
	if fPC.HRTActive {
		t.Fatal("expected HRTActive paused on zero balance")
	}

	// Trigger male voice break transition beat.
	ws.Clock.Tick = 175
	ws.ActiveActorID = male.ID
	mPC.BirthTick = 0
	mPC.AgeYears = 14
	mPC.VoiceBreakAgeMonths = 170
	mPC.VoiceBreakOccurred = false
	_ = kernel.SetComponent(male, reg, modern.CompPerson, mPC)
	_ = sys.Tick(ctx)
	mPC, _, _ = kernel.GetComponent[modern.PersonComponent](male, reg, modern.CompPerson)
	if !mPC.VoiceBreakOccurred {
		t.Fatal("expected male VoiceBreakOccurred beat")
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}
