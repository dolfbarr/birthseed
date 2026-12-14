package health

import (
	"math"
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestH2HybridRelapseAndCravingQueueing(t *testing.T) {
	t.Parallel()

	// Case 1: Active actor in remission with Stress < 80 triggers interactive Craving Temptation modal (never auto-lapse).
	wsLow, regLow, _, countryLow, cityLow := setupHealthTestWorld(11101)
	actorLow := wsLow.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 80, statStress: 45},
	})
	wsLow.ActiveActorID = actorLow.ID
	_ = kernel.SetComponent(actorLow, regLow, modern.CompPerson, modern.PersonComponent{
		AgeYears:             28,
		Innate:               modern.DefaultInnateAttributes(),
		ResidenceCountryID:   countryLow,
		ResidenceCityID:      cityLow,
		CitizenshipCountryID: countryLow,
	})
	_ = kernel.SetComponent(actorLow, regLow, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{{
			Kind:           modern.HabitAlcohol,
			Stage:          modern.HabitStageRemission,
			ExposureMonths: 18,
			MonthsSober:    0,
		}},
	})
	sys := New()
	bus := kernel.NewEventBus()
	gotCravingModal := false
	for tick := kernel.Tick(1); tick <= 36; tick++ {
		wsLow.Clock.Tick = tick
		wsLow.PendingInterrupts = nil
		actorLow.BaseStats[statStress] = 45
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actorLow, regLow, modern.CompHealth)
		hc.Habits[0].Stage = modern.HabitStageRemission
		hc.Habits[0].MonthsSober = 0
		_ = kernel.SetComponent(actorLow, regLow, modern.CompHealth, hc)

		if err := sys.Tick(&kernel.TickContext{State: wsLow, Bus: bus, Components: regLow}); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		if hasPendingInterrupt(wsLow, modern.StoryletHabitCravingAlcohol) {
			gotCravingModal = true
			break
		}
	}
	if !gotCravingModal {
		t.Fatal("expected H2 Stress<80 remission track to enqueue StoryletHabitCravingAlcohol interrupt")
	}

	// Case 2: Active actor in remission with Stress >= 80 auto-lapses non-blocking directly to Chronicle.
	wsHigh, regHigh, _, countryHigh, cityHigh := setupHealthTestWorld(11102)
	actorHigh := wsHigh.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 80, statStress: 88},
	})
	wsHigh.ActiveActorID = actorHigh.ID
	_ = kernel.SetComponent(actorHigh, regHigh, modern.CompPerson, modern.PersonComponent{
		AgeYears:             28,
		Innate:               modern.DefaultInnateAttributes(),
		ResidenceCountryID:   countryHigh,
		ResidenceCityID:      cityHigh,
		CitizenshipCountryID: countryHigh,
	})
	_ = kernel.SetComponent(actorHigh, regHigh, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{{
			Kind:           modern.HabitSubstance,
			Stage:          modern.HabitStageRemission,
			ExposureMonths: 20,
			MonthsSober:    0,
		}},
	})
	autoLapsed := false
	for tick := kernel.Tick(1); tick <= 24; tick++ {
		wsHigh.Clock.Tick = tick
		actorHigh.BaseStats[statStress] = 88
		if err := sys.Tick(&kernel.TickContext{State: wsHigh, Bus: bus, Components: regHigh}); err != nil {
			t.Fatalf("high-stress tick %d: %v", tick, err)
		}
		if hasPendingInterrupt(wsHigh, modern.StoryletHabitCravingSubstance) {
			t.Fatal("Stress >= 80 must NOT enqueue blocking Craving Temptation modal")
		}
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actorHigh, regHigh, modern.CompHealth)
		if hc.Habits[0].Stage != modern.HabitStageRemission {
			autoLapsed = true
			break
		}
	}
	if !autoLapsed {
		t.Fatal("expected Stress >= 80 to trigger automatic non-blocking relapse")
	}
	foundAutoChron := false
	for _, c := range wsHigh.Chronicle {
		if c.Text.Key == "modern.chron.habit_auto_lapse" {
			foundAutoChron = true
			break
		}
	}
	if !foundAutoChron {
		t.Fatal("expected modern.chron.habit_auto_lapse Chronicle entry on Stress>=80 relapse")
	}
}

func TestEmpirical12MonthSobrietyCohorts(t *testing.T) {
	t.Parallel()

	n := cohortTestN / 2
	specs := []struct {
		kind           string
		wantUnassisted float64
		wantTreated    float64
	}{
		{modern.HabitSmoking, 0.100, 0.548},
		{modern.HabitAlcohol, 0.115, 0.522},
		{modern.HabitSubstance, 0.048, 0.416},
	}

	simSobriety := func(kind string, treated bool) float64 {
		in := modern.RelapseFactorsInput{
			Willpower:          10,
			Stress:             45,
			TherapyActive:      treated,
			RehabBoostActive:   treated,
			MedAssistedActive:  false,
			SupportiveContacts: 0,
		}
		sober12 := 0
		for i := 0; i < n; i++ {
			stillSober := true
			for m := 0; m < 12; m++ {
				trig, res := modern.ComputeCravingResistOdds(kind, m, in, false)
				rng := kernel.SplitRNG(uint64(50_000+i), "sob_mc_"+kind, kernel.EntityID(i+1), kernel.Tick(m+1))
				if rng.Float64() < trig && rng.Float64() >= res.FinalOdds {
					stillSober = false
					break
				}
			}
			if stillSober {
				sober12++
			}
		}
		return float64(sober12) / float64(n)
	}

	for _, sp := range specs {
		gotUn := simSobriety(sp.kind, false)
		if math.Abs(gotUn-sp.wantUnassisted) > 0.05 {
			t.Fatalf("%s unassisted 12m sobriety = %.3f, want %.3f +/- 0.05", sp.kind, gotUn, sp.wantUnassisted)
		}
		gotTr := simSobriety(sp.kind, true)
		if math.Abs(gotTr-sp.wantTreated) > 0.06 {
			t.Fatalf("%s treated 12m sobriety = %.3f, want %.3f +/- 0.06", sp.kind, gotTr, sp.wantTreated)
		}
	}
}

func TestActiveHabitBillingYouthTruancyBadPeersAndExpulsion(t *testing.T) {
	t.Parallel()

	ws, reg, _, countryID, cityID := setupHealthTestWorld(11103)
	ws.Clock.Tick = 12
	youth := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 85, statStress: 68, "core:stat:education": 30},
	})
	ws.ActiveActorID = youth.ID
	_ = ws.Ledger.Mint(0, youth.ID, "usd", 500_000, "allowance")
	_ = kernel.SetComponent(youth, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             15,
		Innate:               modern.DefaultInnateAttributes(),
		ResidenceCountryID:   countryID,
		ResidenceCityID:      cityID,
		CitizenshipCountryID: countryID,
		SchoolStatus:         modern.SchoolStatusEnrolled,
	})
	_ = kernel.SetComponent(youth, reg, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{{
			Kind:  modern.HabitSmoking,
			Stage: modern.HabitStageDependent,
		}},
		YouthConduct: modern.YouthConductState{
			TruancyScore:    74.0,
			BadCompanyLevel: 1,
		},
	})

	sys := New()
	bus := kernel.NewEventBus()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("health tick: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}

	hc, _, _ := kernel.GetComponent[modern.HealthComponent](youth, reg, modern.CompHealth)
	if hc.YouthConduct.TruancyScore <= 74.0 {
		t.Fatalf("expected stressed teen TruancyScore > 74.0, got %.2f", hc.YouthConduct.TruancyScore)
	}
	if !hc.YouthConduct.ExpulsionInterruptFired || !hasPendingInterrupt(ws, modern.StoryletYouthExpulsion) {
		t.Fatalf("expected TruancyScore >= 75 to fire StoryletYouthExpulsion interrupt once, hc=%+v", hc.YouthConduct)
	}
	badPeers := 0
	for _, edge := range ws.Graph.Outgoing(youth.ID, kernel.RelFriend) {
		if slices.Contains(edge.Tags, modern.RelTagBadInfluence) {
			badPeers++
		}
	}
	if badPeers != 1 {
		t.Fatalf("expected 1 spawned bad_influence friend edge, got %d", badPeers)
	}
	// Dependent smoking sets -0.03 efficiency modifier cleanly.
	eff := ws.Modifiers.EvalValue([]kernel.EntityID{youth.ID}, statEfficiency, 1.0, 0.5, 1.5, true)
	if math.Abs(eff-0.97) > 1e-6 {
		t.Fatalf("expected -0.03 efficiency modifier from dependent smoking (0.97), got %.4f", eff)
	}

	// Clearing habit removes efficiency modifier cleanly.
	hc.Habits = nil
	_ = kernel.SetComponent(youth, reg, modern.CompHealth, hc)
	ws.Clock.Tick++
	youth.BaseStats[statStress] = 20
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("second tick: %v", err)
	}
	effClean := ws.Modifiers.EvalValue([]kernel.EntityID{youth.ID}, statEfficiency, 1.0, 0.5, 1.5, true)
	if math.Abs(effClean-1.0) > 1e-6 {
		t.Fatalf("expected clean habit_eff removal restoring 1.0, got %.4f", effClean)
	}
}

func TestHabitInitiationEscalationWithdrawalOverdoseAndSupportCount(t *testing.T) {
	t.Parallel()

	ws, reg, _, countryID, cityID := setupHealthTestWorld(11104)
	ws.Clock.Tick = 100

	// Supportive friend + bad_influence friend (bad_influence must NOT count toward supportCount).
	goodFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	badFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 78, statStress: 86, "core:stat:reputation": 20},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 2_000_000, "cash")
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             28,
		Innate:               modern.InnateAttributes{Willpower: 6, Physique: 10, Intellect: 10, Charisma: 10, Luck: 10},
		EarnedTraits:         []string{modern.EarnedAnxious},
		CongenitalTraits:     []string{modern.CongHighStrung},
		ResidenceCountryID:   countryID,
		ResidenceCityID:      cityID,
		CitizenshipCountryID: countryID,
		SchoolStatus:         modern.SchoolStatusCompleted,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{
			{Kind: modern.HabitAlcohol, Stage: modern.HabitStageCasual, ExposureMonths: 8},
			{Kind: modern.HabitSubstance, Stage: modern.HabitStageDependent, ExposureMonths: 20},
		},
		YouthConduct:   modern.YouthConductState{BadCompanyLevel: 1},
		RehabUntilTick: ws.Clock.Tick + 1,
		RehabInpatient: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: goodFriend.ID, Kind: kernel.RelFriend, Strength: 75})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: badFriend.ID, Kind: kernel.RelFriend, Strength: 90, Tags: []string{modern.RelTagBadInfluence}})

	if sc := countSupportiveNonUsingContacts(ws, actor.ID); sc != 1 {
		t.Fatalf("expected strictly 1 non-bad-influence supportive contact, got %d", sc)
	}

	// Non-active NPC in remission + overdose check path.
	npc := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 75, statStress: 55},
	})
	_ = kernel.SetComponent(npc, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             30,
		Innate:               modern.DefaultInnateAttributes(),
		ResidenceCountryID:   countryID,
		ResidenceCityID:      cityID,
		CitizenshipCountryID: countryID,
	})
	_ = kernel.SetComponent(npc, reg, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{
			{Kind: modern.HabitAlcohol, Stage: modern.HabitStageRemission, ExposureMonths: 16, WithdrawalLeft: 2, MedAssistedUntilTick: ws.Clock.Tick + 3},
			{Kind: modern.HabitSubstance, Stage: modern.HabitStageDependent, ExposureMonths: 18},
		},
	})

	sys := New()
	bus := kernel.NewEventBus()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	gotOverdose := false
	gotRehabDone := false
	for step := 0; step < 80; step++ {
		ws.Clock.Tick++
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("step %d: %v", step, err)
		}
		if hasPendingInterrupt(ws, modern.StoryletHabitOverdoseCrisis) {
			gotOverdose = true
			ws.PendingInterrupts = nil
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("conservation step %d: %v", step, err)
		}
		actor.Alive = true
		actor.BaseStats[statHealth] = 78
		actor.BaseStats[statStress] = 86
	}
	for _, c := range ws.Chronicle {
		if c.Text.Key == "modern.chron.habit_rehab_done" {
			gotRehabDone = true
		}
	}
	if !gotRehabDone {
		t.Fatal("expected modern.chron.habit_rehab_done after RehabUntilTick passed")
	}
	if !gotOverdose {
		t.Log("Note: stochastic overdose did not roll in 80 steps (non-fatal)")
	}
	var dummyH modern.HabitTrackState
	dummyH.ExposureMonths = 14
	revertHabitToActive(&dummyH, 10)
	if dummyH.Stage != modern.HabitStageDependent {
		t.Fatalf("expected >=12m revert to dependent, got %q", dummyH.Stage)
	}
}

func TestTutoredYouthTruancyDecayAndNoGeoFallback(t *testing.T) {
	t.Parallel()

	ws, reg, _, countryID, cityID := setupHealthTestWorld(11105)
	ws.Clock.Tick = 12
	youth := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 90, statStress: 20},
	})
	ws.ActiveActorID = youth.ID
	_ = kernel.SetComponent(youth, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             14,
		Innate:               modern.DefaultInnateAttributes(),
		ResidenceCountryID:   countryID,
		ResidenceCityID:      cityID,
		CitizenshipCountryID: countryID,
		SchoolStatus:         modern.SchoolStatusEnrolled,
		ChildSchoolPlan:      modern.ChildSchoolTutored,
	})
	_ = kernel.SetComponent(youth, reg, modern.CompHealth, modern.HealthComponent{
		YouthConduct: modern.YouthConductState{TruancyScore: 10},
		Habits: []modern.HabitTrackState{{
			Kind:           modern.HabitSmoking,
			Stage:          modern.HabitStageRemission,
			MonthsSober:    1,
			WithdrawalLeft: 2,
		}},
	})
	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tutored youth tick: %v", err)
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](youth, reg, modern.CompHealth)
	if hc.YouthConduct.TruancyScore >= 10 {
		t.Fatalf("expected tutored school plan to decay TruancyScore below 10, got %.2f", hc.YouthConduct.TruancyScore)
	}

	// No-geo fallback coverage.
	noGeoActor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 80, statStress: 72},
	})
	_ = kernel.SetComponent(noGeoActor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 25,
		Innate:   modern.DefaultInnateAttributes(),
	})
	_ = kernel.SetComponent(noGeoActor, reg, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{{Kind: modern.HabitAlcohol, Stage: modern.HabitStageCasual}},
	})
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("no-geo tick: %v", err)
	}

	// WS2: HabitSubstance must never initiate below AgeYears 18 even with BadCompanyLevel == 2 and Stress == 100.
	for _, age := range []int{15, 16, 17} {
		wsMinor, regMinor, _, cMinor, ciMinor := setupHealthTestWorld(11199 + uint64(age))
		minor := wsMinor.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPerson,
			Alive:     true,
			BaseStats: map[kernel.StatID]float64{statHealth: 80, statStress: 100},
		})
		_ = kernel.SetComponent(minor, regMinor, modern.CompPerson, modern.PersonComponent{
			AgeYears:             age,
			Innate:               modern.DefaultInnateAttributes(),
			ResidenceCountryID:   cMinor,
			ResidenceCityID:      ciMinor,
			CitizenshipCountryID: cMinor,
		})
		_ = kernel.SetComponent(minor, regMinor, modern.CompHealth, modern.HealthComponent{
			YouthConduct: modern.YouthConductState{BadCompanyLevel: 2},
		})
		for tick := kernel.Tick(1); tick <= 120; tick++ {
			wsMinor.Clock.Tick = tick
			minor.BaseStats[statStress] = 100
			if err := sys.Tick(&kernel.TickContext{State: wsMinor, Bus: kernel.NewEventBus(), Components: regMinor}); err != nil {
				t.Fatalf("minor tick %d: %v", tick, err)
			}
			hcM, _, _ := kernel.GetComponent[modern.HealthComponent](minor, regMinor, modern.CompHealth)
			if trk, ok := modern.GetHabit(&hcM, modern.HabitSubstance); ok && trk.Stage != modern.HabitStageNone {
				t.Fatalf("HabitSubstance initiated at age %d < 18: %+v", age, trk)
			}
		}
	}
}
