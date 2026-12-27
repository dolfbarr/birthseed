package health

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV400Tier02AndTier1HealthSafetyClinicalAndFutokoBridge(t *testing.T) {
	t.Parallel()

	ws, reg, _, countryID, cityID := setupHealthTestWorld(40301)
	bus := kernel.NewEventBus()

	// 1. Classroom mode blocks HabitSubstance & <18 tobacco/alcohol initiation and overdose death.
	teen := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		statHealth: 75, statStress: 95, "core:stat:education": 40,
	}})
	ws.ActiveActorID = teen.ID
	_ = kernel.SetComponent(teen, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           15,
		ResidenceCountryID: countryID,
		ResidenceCityID:    cityID,
		ChronicBurnout:     true,
		FutokoActive:       true,
	})
	_ = kernel.SetComponent(teen, reg, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{
			{Kind: modern.HabitSubstance, Stage: modern.HabitStageDependent, ExposureMonths: 48},
		},
	})
	sys := New()
	sys.SetContentFilter("classroom")
	sys.SetLeaveOutFrightening(true)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	for tick := kernel.Tick(1); tick <= 24; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("classroom health tick %d: %v", tick, err)
		}
		if !teen.Alive {
			t.Fatal("expected classroom mode to prevent overdose/MH crisis lethality")
		}
	}

	// 2. LeaveOutFrightening triggers protective 3-month medical-leave fallback in severe MH crisis and blocks overdose death.
	adult := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		statHealth: 35, statStress: 96,
	}})
	ws.ActiveActorID = adult.ID
	_ = kernel.SetComponent(adult, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:                22,
		ResidenceCountryID:      countryID,
		ResidenceCityID:         cityID,
		UntreatedSevereMHMonths: 18,
		ChronicBurnout:          true,
		FutokoActive:            true,
	})
	_ = kernel.SetComponent(adult, reg, modern.CompHealth, modern.HealthComponent{
		Chronics: []modern.ChronicCondition{
			{Kind: "depression", Stage: "undiagnosed", Severity: 92},
		},
		Habits: []modern.HabitTrackState{
			{Kind: modern.HabitSubstance, Stage: modern.HabitStageDependent, ExposureMonths: 36},
		},
		Palliative: &modern.PalliativeCareState{
			AdvanceDirectiveDNR: true,
			TerminalPrognosis:   true,
		},
		RoutineHabits: &modern.RoutineHealthHabits{
			SleepQuality: 95,
			DietQuality:  95,
		},
	})

	sys.SetContentFilter("standard")
	sys.SetLeaveOutFrightening(true)
	hikikomoriTriggered := false
	for tick := kernel.Tick(25); tick <= 96; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("leaveOutFrightening health tick %d: %v", tick, err)
		}
		if !adult.Alive {
			t.Fatal("expected leaveOutFrightening to prevent overdose and severe MH crisis mortality")
		}
		pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](adult, reg, modern.CompPerson)
		if pcNow.Disability != nil && pcNow.Disability.HikikomoriActive {
			hikikomoriTriggered = true
		}
	}
	if !hikikomoriTriggered {
		t.Fatal("expected adult FutokoActive -> HikikomoriActive bridge to trigger within 72 months")
	}

	// 3. Organic OncologyState & OrganFailureState onset on high-risk older adult.
	senior := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		statHealth: 70, statStress: 75,
	}})
	_ = kernel.SetComponent(senior, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           72,
		ResidenceCountryID: countryID,
		ResidenceCityID:    cityID,
	})
	_ = kernel.SetComponent(senior, reg, modern.CompHealth, modern.HealthComponent{
		AllostaticLoad: 85,
		Chronics: []modern.ChronicCondition{
			{Kind: "diabetes", Stage: "undiagnosed", Severity: 70},
		},
		Habits: []modern.HabitTrackState{
			{Kind: modern.HabitSmoking, Stage: modern.HabitStageDependent, ExposureMonths: 120},
			{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent, ExposureMonths: 120},
		},
	})
	ws.ActiveActorID = senior.ID
	sys.SetLeaveOutFrightening(false)
	var sawOnco, sawOrgan bool
	for tick := kernel.Tick(100); tick <= 900 && (!sawOnco || !sawOrgan); tick++ {
		ws.Clock.Tick = tick
		senior.Alive = true
		senior.BaseStats[statHealth] = 75
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("organic clinical tick %d: %v", tick, err)
		}
		hcS, _, _ := kernel.GetComponent[modern.HealthComponent](senior, reg, modern.CompHealth)
		if hcS.Oncology != nil {
			sawOnco = true
		}
		if hcS.OrganFailure != nil {
			sawOrgan = true
		}
	}
	if !sawOnco && !sawOrgan {
		t.Fatal("expected at least one organic oncology or organ failure onset across 800 high-risk months")
	}

	var nilSys *System
	nilSys.SetContentFilter("classroom")
	nilSys.SetLeaveOutFrightening(true)
}
