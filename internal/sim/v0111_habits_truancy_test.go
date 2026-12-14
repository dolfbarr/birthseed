package sim_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV0111HabitCommandsInterruptsOddsYouthAndAutopilot(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1111, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     28,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 6_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Seed active habits & bad-influence peer + supportive mentor for full command/interrupt matrix.
	badPeer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: badPeer.ID, Kind: kernel.RelFriend, Strength: 60,
		Tags: []string{modern.RelTagBadInfluence},
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{
			{Kind: modern.HabitSmoking, Stage: modern.HabitStageCasual, ExposureMonths: 8},
			{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent, ExposureMonths: 20},
			{Kind: modern.HabitSubstance, Stage: modern.HabitStageDependent, ExposureMonths: 18},
		},
		YouthConduct: modern.YouthConductState{
			TruancyScore:    45,
			BadCompanyLevel: 1,
		},
	})
	_ = pc

	// 1. Plan-only vs Execute parity & CmdQuitHabit (med_assisted + cold_turkey) + cooldown gate.
	mustApply(t, eng, sim.CmdQuitHabit, sim.QuitHabitPayload{Kind: modern.HabitSmoking, Mode: "med_assisted"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdQuitHabit}); prev.Valid {
		t.Fatal("expected empty habit kind to fail preview")
	}
	rawSmk, _ := sim.MarshalPayload(sim.QuitHabitPayload{Kind: modern.HabitSmoking, Mode: "cold_turkey"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdQuitHabit, Payload: rawSmk}); err == nil {
		t.Fatal("expected quit cooldown to block immediate second quit attempt")
	}
	mustApply(t, eng, sim.CmdQuitHabit, sim.QuitHabitPayload{Kind: modern.HabitAlcohol, Mode: "cold_turkey"})

	// 2. CmdRehabProgram inpatient gate when employed vs outpatient success.
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, CareerDefID: "software_engineer", SectorID: "tech", Rung: 2, Currency: "usd",
	})
	rawInpatient, _ := sim.MarshalPayload(sim.RehabProgramPayload{Kind: modern.HabitSubstance, Mode: "inpatient"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRehabProgram, Payload: rawInpatient}); err == nil {
		t.Fatal("expected employed without protected leave to block inpatient rehab")
	}
	mustApply(t, eng, sim.CmdRehabProgram, sim.RehabProgramPayload{Kind: modern.HabitSubstance, Mode: "outpatient"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRehabProgram, Payload: rawInpatient}); err == nil {
		t.Fatal("expected 12m rehab cooldown to reject second rehab")
	}

	// 3. CmdDistancePeer removes bad_influence edges and drops BadCompanyLevel.
	mustApply(t, eng, sim.CmdDistancePeer, nil)
	hcAfterDist, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	if hcAfterDist.YouthConduct.BadCompanyLevel != 0 || hcAfterDist.YouthConduct.TruancyScore >= 45 {
		t.Fatalf("expected distance_peer to clear bad company and trim truancy, got %+v", hcAfterDist.YouthConduct)
	}
	for _, e := range ws.Graph.Outgoing(actor.ID, kernel.RelFriend) {
		if slices.Contains(e.Tags, modern.RelTagBadInfluence) {
			t.Fatal("expected bad_influence relation removed")
		}
	}

	// 4. Desk HealthSummaryView and Wellness Actions Hub projection.
	deskEN := eng.QueryDesk("en", 10)
	if len(deskEN.Health.Habits) != 3 || !deskEN.Health.InRehab {
		t.Fatalf("expected 3 Habits rows and InRehab=true in DeskView, got %+v", deskEN.Health)
	}
	hubEN := eng.QueryActionsHub("en", sim.ActionHubContext{})
	var quitSeen, rehabSeen, peerSeen bool
	for _, cat := range hubEN.Categories {
		if cat.ID != sim.ActionCatWellness {
			continue
		}
		for _, a := range cat.Actions {
			switch a.ID {
			case "wellness:quit_smoking":
				quitSeen = true
			case "wellness:rehab_outpatient":
				rehabSeen = true
			case "wellness:distance_peer":
				peerSeen = true
			}
		}
	}
	if !quitSeen || !rehabSeen || !peerSeen {
		t.Fatalf("missing v0.11.1 wellness hub entries (quit=%v rehab=%v peer=%v)", quitSeen, rehabSeen, peerSeen)
	}

	// 5. H2 Craving interrupt blocked lean_on_support vs unlocked + EN/RU FormatInterruptChoiceEffects.
	ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "test_craving_alc",
		StoryletID: modern.StoryletHabitCravingAlcohol,
		Tick:       ws.Clock.Tick,
		Title:      kernel.NewTextRef("modern.story.habit_craving_alcohol.title", nil),
		Body:       kernel.NewTextRef("modern.story.habit_craving_alcohol.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "resist_craving", Label: kernel.NewTextRef("modern.story.habit_craving_alcohol.choice_resist", nil)},
			{ID: "lean_on_support", Label: kernel.NewTextRef("modern.story.habit_craving_alcohol.choice_support", nil)},
			{ID: "give_in_lapse", Label: kernel.NewTextRef("modern.story.habit_craving_alcohol.choice_lapse", nil)},
		},
	})
	// Temporarily weaken birth family edges below Strength 60 so actor lacks close support.
	savedStrengths := make(map[kernel.RelationID]float64)
	for _, rk := range []string{kernel.RelParent, kernel.RelSibling, kernel.RelSpouse, kernel.RelChild, kernel.RelFriend, kernel.RelMentor} {
		for _, edge := range ws.Graph.Outgoing(actor.ID, rk) {
			if rel := ws.Graph.Get(edge.ID); rel != nil {
				savedStrengths[edge.ID] = rel.Strength
				rel.Strength = 20
			}
		}
	}
	if !eng.IsInterruptChoiceBlocked(modern.StoryletHabitCravingAlcohol, "lean_on_support") {
		t.Fatal("expected lean_on_support blocked without therapy or supportive contacts")
	}
	if eng.IsInterruptChoiceBlocked(modern.StoryletHabitCravingAlcohol, "resist_craving") {
		t.Fatal("expected Choices[0] resist_craving unblocked")
	}
	// Add TherapyActive -> unlocks lean_on_support, then restore family edge strengths.
	hcAfterDist.TherapyActive = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hcAfterDist)
	if eng.IsInterruptChoiceBlocked(modern.StoryletHabitCravingAlcohol, "lean_on_support") {
		t.Fatal("expected TherapyActive to unlock lean_on_support")
	}
	for id, str := range savedStrengths {
		if rel := ws.Graph.Get(id); rel != nil {
			rel.Strength = str
		}
	}
	for _, lang := range []string{"en", "ru"} {
		for _, chID := range []string{"resist_craving", "lean_on_support", "give_in_lapse"} {
			fx := eng.FormatInterruptChoiceEffects(lang, modern.StoryletHabitCravingAlcohol, chID)
			if fx == "" || (chID != "give_in_lapse" && !strings.Contains(fx, "%")) {
				t.Fatalf("unexpected craving FormatInterruptChoiceEffects(%s, %s) = %q", lang, chID, fx)
			}
			if chID == "give_in_lapse" && (strings.Contains(fx, "Stress -6") || strings.Contains(fx, "Стресс -6")) {
				t.Fatalf("give_in_lapse must not advertise stress relief: %q", fx)
			}
		}
	}
	stressBeforeLapse := actor.BaseStats["core:stat:stress"]
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
		InterruptID: "test_craving_alc",
		ChoiceID:    "give_in_lapse",
	})
	if actor.BaseStats["core:stat:stress"] < stressBeforeLapse {
		t.Fatalf("expected give_in_lapse stress >= %.2f, got %.2f", stressBeforeLapse, actor.BaseStats["core:stat:stress"])
	}
	hcAfterLapse, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	alcNow, _ := modern.GetHabit(&hcAfterLapse, modern.HabitAlcohol)
	if alcNow.Stage == modern.HabitStageRemission {
		t.Fatalf("expected give_in_lapse to revert alcohol out of remission, got %+v", alcNow)
	}

	// 6. Overdose crisis FormatInterruptChoiceEffects + resolve private_detox + SFC check.
	if !eng.CanAffordInterruptChoice(modern.StoryletHabitOverdoseCrisis, "private_detox") {
		t.Fatal("expected wealthy actor to afford overdose private_detox")
	}
	for _, chID := range []string{"emergency_er", "private_detox", "refuse_help"} {
		if eng.FormatInterruptChoiceEffects("en", modern.StoryletHabitOverdoseCrisis, chID) == "" ||
			eng.FormatInterruptChoiceEffects("ru", modern.StoryletHabitOverdoseCrisis, chID) == "" {
			t.Fatalf("missing overdose effects for %s", chID)
		}
	}
	ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "test_od",
		StoryletID: modern.StoryletHabitOverdoseCrisis,
		Tick:       ws.Clock.Tick,
		Choices: []kernel.InterruptChoice{
			{ID: "emergency_er"},
			{ID: "private_detox"},
			{ID: "refuse_help"},
		},
	})
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "test_od", ChoiceID: "private_detox"})

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation failed: %v", err)
	}
}

func TestV0111YouthStoryletsExpulsionAndAutopilot(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1112, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     15,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingCashUSD: 250_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	for _, tc := range []struct {
		sid string
		ch  string
	}{
		{"youth_skip_class", "skip_with_peers"},
		{"youth_peer_smoke_drink", "try_with_peers"},
		{"youth_shoplift_dare", "join_dare"},
	} {
		ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
			ID:         "intr_" + tc.sid,
			StoryletID: tc.sid,
			Tick:       ws.Clock.Tick,
			Choices:    []kernel.InterruptChoice{{ID: tc.ch}},
		})
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
			InterruptID: "intr_" + tc.sid,
			ChoiceID:    tc.ch,
		})
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	if hc.YouthConduct.TruancyScore < 20 || hc.YouthConduct.BadCompanyLevel == 0 || hc.YouthConduct.DelinquencyCount != 1 {
		t.Fatalf("expected youth storylets to accumulate conduct counters, got %+v", hc.YouthConduct)
	}

	// Verify Expulsion interrupt FormatInterruptChoiceEffects + resolution to night school.
	for _, chID := range []string{"appeal_night_school", "probation_transfer", "drop_out"} {
		if eng.FormatInterruptChoiceEffects("en", modern.StoryletYouthExpulsion, chID) == "" ||
			eng.FormatInterruptChoiceEffects("ru", modern.StoryletYouthExpulsion, chID) == "" {
			t.Fatalf("missing expulsion FormatInterruptChoiceEffects for %s", chID)
		}
	}
	ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "intr_exp",
		StoryletID: modern.StoryletYouthExpulsion,
		Tick:       ws.Clock.Tick,
		Choices:    []kernel.InterruptChoice{{ID: "appeal_night_school"}, {ID: "probation_transfer"}, {ID: "drop_out"}},
	})
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
		InterruptID: "intr_exp",
		ChoiceID:    "appeal_night_school",
	})
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcAfter.SchoolStatus != modern.SchoolStatusNightSchool {
		t.Fatalf("expected appeal_night_school to transition to night_school, got %q", pcAfter.SchoolStatus)
	}

	// Verify remaining interrupt branches, youth mitigation choices, inpatient rehab with medical leave, and error gates.
	for _, tc := range []struct {
		sid string
		ch  string
	}{
		{"youth_skip_class", "stay_in_class"},
		{"youth_skip_class", "join_afterschool_club"},
		{"youth_peer_smoke_drink", "refuse_calmly"},
		{"youth_peer_smoke_drink", "cut_ties_crowd"},
		{"youth_shoplift_dare", "report_distance"},
	} {
		ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
			ID: "intr_extra_" + tc.sid + "_" + tc.ch, StoryletID: tc.sid, Tick: ws.Clock.Tick,
			Choices: []kernel.InterruptChoice{{ID: tc.ch}},
		})
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
			InterruptID: "intr_extra_" + tc.sid + "_" + tc.ch, ChoiceID: tc.ch,
		})
	}
	ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
		ID: "intr_exp_prob", StoryletID: modern.StoryletYouthExpulsion, Tick: ws.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "probation_transfer"}},
	})
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_exp_prob", ChoiceID: "probation_transfer"})
	ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
		ID: "intr_exp_drop", StoryletID: modern.StoryletYouthExpulsion, Tick: ws.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "drop_out"}},
	})
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_exp_drop", ChoiceID: "drop_out"})
	ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
		ID: "intr_od_er", StoryletID: modern.StoryletHabitOverdoseCrisis, Tick: ws.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "emergency_er"}},
	})
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_od_er", ChoiceID: "emergency_er"})
	ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
		ID: "intr_od_refuse", StoryletID: modern.StoryletHabitOverdoseCrisis, Tick: ws.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "refuse_help"}},
	})
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_od_refuse", ChoiceID: "refuse_help"})

	// Exercise Quit/Rehab/DistancePeer error guards & inpatient rehab mode on fresh actor.
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDistancePeer}); prev.Valid {
		t.Fatal("expected CmdDistancePeer blocked when BadCompanyLevel == 0")
	}
	badMode, _ := sim.MarshalPayload(sim.QuitHabitPayload{Kind: modern.HabitAlcohol, Mode: "bogus"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdQuitHabit, Payload: badMode}); prev.Valid {
		t.Fatal("expected invalid quit mode rejected")
	}
	badRehab, _ := sim.MarshalPayload(sim.RehabProgramPayload{Kind: modern.HabitAlcohol, Mode: "bogus"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRehabProgram, Payload: badRehab}); prev.Valid {
		t.Fatal("expected invalid rehab mode rejected")
	}

	if actor.Alive {
		hc.Habits = modern.UpsertHabit(hc.Habits, modern.HabitTrackState{Kind: modern.HabitAlcohol, Stage: modern.HabitStageRemission, MonthsSober: 2})
		hc.TherapyActive = true
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
		ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
			ID: "intr_crav_res", StoryletID: modern.StoryletHabitCravingAlcohol, Tick: ws.Clock.Tick,
			Choices: []kernel.InterruptChoice{{ID: "resist_craving"}, {ID: "lean_on_support"}, {ID: "give_in_lapse"}},
		})
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_crav_res", ChoiceID: "lean_on_support"})

		// Verify Autopilot resolves craving interrupt & runs proactive habit recovery smoothly.
		enabled := true
		mustApply(t, eng, sim.CmdToggleAutopilot, sim.ToggleAutopilotPayload{
			Enabled: &enabled,
			Preset:  modern.AutopilotPresetCautious,
		})
		ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
			ID:         "intr_auto_crav",
			StoryletID: modern.StoryletHabitCravingSmoking,
			Tick:       ws.Clock.Tick,
			Choices: []kernel.InterruptChoice{
				{ID: "resist_craving"},
				{ID: "lean_on_support"},
				{ID: "give_in_lapse"},
			},
		})
		hc.Habits = modern.UpsertHabit(hc.Habits, modern.HabitTrackState{Kind: modern.HabitSmoking, Stage: modern.HabitStageRemission, MonthsSober: 1})
		hc.Habits = modern.UpsertHabit(hc.Habits, modern.HabitTrackState{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent, ExposureMonths: 15})
		hc.YouthConduct.BadCompanyLevel = 1
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("Autopilot Advance: %v", err)
		}
	}
}

func TestV0111HabitsEdgeBranchesAndInpatientRehab(t *testing.T) {
	t.Parallel()

	// 1. Child (<12) blocked gates & broke cash checks.
	engLow, err := sim.NewPlayableModernEngine(1113, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     10,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 0,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	rawDist, _ := sim.MarshalPayload(nil)
	if prev := engLow.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDistancePeer, Payload: rawDist}); prev.Valid {
		t.Fatal("expected age<12 blocked from CmdDistancePeer")
	}
	rawReh, _ := sim.MarshalPayload(sim.RehabProgramPayload{Kind: modern.HabitAlcohol, Mode: "outpatient"})
	if prev := engLow.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRehabProgram, Payload: rawReh}); prev.Valid {
		t.Fatal("expected age<14 blocked from CmdRehabProgram")
	}

	// 2. Unemployed adult with cash enters inpatient rehab + tests cash short-circuit & negative craving factors.
	engIn, err := sim.NewPlayableModernEngine(1114, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     26,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 100,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine inpatient: %v", err)
	}
	wsIn := engIn.State
	actorIn := wsIn.Entities.Get(wsIn.ActiveActorID)
	pcIn, _, _ := kernel.GetComponent[modern.PersonComponent](actorIn, engIn.Components, modern.CompPerson)
	pcIn.Innate = modern.InnateAttributes{Willpower: 4, Physique: 10, Intellect: 10, Charisma: 10, Luck: 10}
	pcIn.EarnedTraits = []string{modern.EarnedAnxious}
	_ = kernel.SetComponent(actorIn, engIn.Components, modern.CompPerson, pcIn)
	_ = kernel.SetComponent(actorIn, engIn.Components, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{
			{Kind: modern.HabitSmoking, Stage: modern.HabitStageDependent, ExposureMonths: 14},
			{Kind: modern.HabitSubstance, Stage: modern.HabitStageRemission, MonthsSober: 0, ExposureMonths: 16},
		},
		YouthConduct: modern.YouthConductState{BadCompanyLevel: 2},
	})
	// Too poor for med_assisted or inpatient rehab.
	rawMed, _ := sim.MarshalPayload(sim.QuitHabitPayload{Kind: modern.HabitSmoking, Mode: "med_assisted"})
	if prev := engIn.Preview("en", kernel.CommandEnvelope{Type: sim.CmdQuitHabit, Payload: rawMed}); prev.Valid {
		t.Fatal("expected low-cash actor blocked from med_assisted quit")
	}
	rawInp, _ := sim.MarshalPayload(sim.RehabProgramPayload{Kind: modern.HabitSmoking, Mode: "inpatient"})
	if prev := engIn.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRehabProgram, Payload: rawInp}); prev.Valid {
		t.Fatal("expected low-cash actor blocked from inpatient rehab")
	}
	// FormatInterruptChoiceEffects with negative craving factors (Stress >= 85, WIL 4, Anxious, BadCompany 2).
	actorIn.BaseStats["core:stat:stress"] = 88
	if fxNeg := engIn.FormatInterruptChoiceEffects("en", modern.StoryletHabitCravingSubstance, "resist_craving"); !strings.Contains(fxNeg, "Resist Odds:") {
		t.Fatalf("unexpected negative-factor craving formatting: %q", fxNeg)
	}
	// Resolve resist_craving under high relapse hazard (stress=88, WIL=4) -> exercises fail-resist relapse branch.
	wsIn.PendingInterrupts = append(wsIn.PendingInterrupts, kernel.PendingInterrupt{
		ID: "intr_crav_fail", StoryletID: modern.StoryletHabitCravingSubstance, Tick: wsIn.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "resist_craving"}, {ID: "lean_on_support"}, {ID: "give_in_lapse"}},
	})
	mustApply(t, engIn, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_crav_fail", ChoiceID: "resist_craving"})

	// Fund actor -> enroll in inpatient rehab cleanly while unemployed & inspect DeskView.
	_ = wsIn.Ledger.Mint(wsIn.Clock.Tick, actorIn.ID, "usd", 5_000_000, "grant")
	mustApply(t, engIn, sim.CmdRehabProgram, sim.RehabProgramPayload{Kind: modern.HabitSmoking, Mode: "inpatient"})
	hcIn, _, _ := kernel.GetComponent[modern.HealthComponent](actorIn, engIn.Components, modern.CompHealth)
	if !hcIn.RehabInpatient || hcIn.RehabUntilTick <= wsIn.Clock.Tick {
		t.Fatalf("expected active inpatient rehab, got %+v", hcIn)
	}

	// Verify incarcerated guards.
	pcIn2, _, _ := kernel.GetComponent[modern.PersonComponent](actorIn, engIn.Components, modern.CompPerson)
	pcIn2.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actorIn, engIn.Components, modern.CompPerson, pcIn2)
	if prev := engIn.Preview("en", kernel.CommandEnvelope{Type: sim.CmdQuitHabit, Payload: rawMed}); prev.Valid {
		t.Fatal("expected incarcerated blocked from CmdQuitHabit")
	}
	if prev := engIn.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRehabProgram, Payload: rawInp}); prev.Valid {
		t.Fatal("expected incarcerated blocked from CmdRehabProgram")
	}

	// 3. Cover craving give_in_lapse, overdose crisis (ER, private_detox, refuse_help fatal & survival), and RU interrupt labels.
	engOD, err := sim.NewPlayableModernEngine(1115, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     24,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 2_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine OD: %v", err)
	}
	wsOD := engOD.State
	actorOD := wsOD.Entities.Get(wsOD.ActiveActorID)
	_ = kernel.SetComponent(actorOD, engOD.Components, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{
			{Kind: modern.HabitAlcohol, Stage: modern.HabitStageRemission, MonthsSober: 1, ExposureMonths: 14},
			{Kind: modern.HabitSubstance, Stage: modern.HabitStageDependent, ExposureMonths: 14},
		},
	})
	_ = engOD.FormatInterruptChoiceEffects("ru", modern.StoryletHabitCravingAlcohol, "give_in_lapse")
	_ = engOD.FormatInterruptChoiceEffects("en", modern.StoryletHabitCravingAlcohol, "give_in_lapse")
	_ = engOD.FormatInterruptChoiceEffects("ru", modern.StoryletHabitCravingAlcohol, "resist_craving")
	_ = engOD.FormatInterruptChoiceEffects("ru", modern.StoryletHabitCravingAlcohol, "lean_on_support")
	_ = engOD.FormatInterruptChoiceEffects("ru", modern.StoryletHabitOverdoseCrisis, "emergency_er")
	_ = engOD.FormatInterruptChoiceEffects("ru", modern.StoryletHabitOverdoseCrisis, "private_detox")
	_ = engOD.FormatInterruptChoiceEffects("ru", modern.StoryletHabitOverdoseCrisis, "refuse_help")
	_ = engOD.FormatInterruptChoiceEffects("ru", modern.StoryletYouthExpulsion, "appeal_night_school")
	_ = engOD.FormatInterruptChoiceEffects("ru", modern.StoryletYouthExpulsion, "probation_transfer")
	_ = engOD.FormatInterruptChoiceEffects("ru", modern.StoryletYouthExpulsion, "drop_out")

	wsOD.PendingInterrupts = append(wsOD.PendingInterrupts, kernel.PendingInterrupt{
		ID: "intr_lapse_alc", StoryletID: modern.StoryletHabitCravingAlcohol, Tick: wsOD.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "resist_craving"}, {ID: "lean_on_support"}, {ID: "give_in_lapse"}},
	})
	mustApply(t, engOD, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_lapse_alc", ChoiceID: "give_in_lapse"})
	hcOD, _, _ := kernel.GetComponent[modern.HealthComponent](actorOD, engOD.Components, modern.CompHealth)
	if alc, _ := modern.GetHabit(&hcOD, modern.HabitAlcohol); alc.Stage != modern.HabitStageDependent {
		t.Fatalf("expected give_in_lapse to revert alcohol to dependent, got %+v", alc)
	}

	wsOD.PendingInterrupts = append(wsOD.PendingInterrupts, kernel.PendingInterrupt{
		ID: "intr_od_er", StoryletID: modern.StoryletHabitOverdoseCrisis, Tick: wsOD.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "emergency_er"}, {ID: "private_detox"}, {ID: "refuse_help"}},
	})
	mustApply(t, engOD, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_od_er", ChoiceID: "emergency_er"})

	wsOD.PendingInterrupts = append(wsOD.PendingInterrupts, kernel.PendingInterrupt{
		ID: "intr_od_detox", StoryletID: modern.StoryletHabitOverdoseCrisis, Tick: wsOD.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "emergency_er"}, {ID: "private_detox"}, {ID: "refuse_help"}},
	})
	mustApply(t, engOD, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_od_detox", ChoiceID: "private_detox"})

	// Exercise refuse_help across ticks until lethal 35% OD branch triggers.
	odDead := false
	for tick := 1; tick <= 25 && actorOD.Alive; tick++ {
		wsOD.Clock.Tick = kernel.Tick(tick)
		wsOD.PendingInterrupts = append(wsOD.PendingInterrupts, kernel.PendingInterrupt{
			ID: fmt.Sprintf("intr_od_ref_%d", tick), StoryletID: modern.StoryletHabitOverdoseCrisis, Tick: wsOD.Clock.Tick,
			Choices: []kernel.InterruptChoice{{ID: "emergency_er"}, {ID: "private_detox"}, {ID: "refuse_help"}},
		})
		mustApply(t, engOD, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: fmt.Sprintf("intr_od_ref_%d", tick), ChoiceID: "refuse_help"})
		if !actorOD.Alive {
			odDead = true
			break
		}
	}
	if !odDead {
		t.Fatal("expected refuse_help on repeated overdose crisis to trigger lethal outcome")
	}

	// 4. Cover validation/cooldown/prereq error branches for QuitHabit, RehabProgram, DistancePeer.
	rawBadQuit, _ := sim.MarshalPayload(sim.QuitHabitPayload{Kind: "bad", Mode: "cold_turkey"})
	if prev := engIn.Preview("en", kernel.CommandEnvelope{Type: sim.CmdQuitHabit, Payload: rawBadQuit}); prev.Valid {
		t.Fatal("expected invalid habit kind rejected")
	}
	rawBadQuitMode, _ := sim.MarshalPayload(sim.QuitHabitPayload{Kind: modern.HabitSmoking, Mode: "magic"})
	if prev := engIn.Preview("en", kernel.CommandEnvelope{Type: sim.CmdQuitHabit, Payload: rawBadQuitMode}); prev.Valid {
		t.Fatal("expected invalid quit mode rejected")
	}
	rawBadReh, _ := sim.MarshalPayload(sim.RehabProgramPayload{Kind: "bad", Mode: "outpatient"})
	if prev := engIn.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRehabProgram, Payload: rawBadReh}); prev.Valid {
		t.Fatal("expected invalid rehab kind rejected")
	}
	rawBadRehMode, _ := sim.MarshalPayload(sim.RehabProgramPayload{Kind: modern.HabitSmoking, Mode: "spa"})
	if prev := engIn.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRehabProgram, Payload: rawBadRehMode}); prev.Valid {
		t.Fatal("expected invalid rehab mode rejected")
	}
	// Restore LegalStatusClean to cover DistancePeer no-bad-peers -> success -> 3m cooldown, plus YouthExpulsion choices.
	pcIn2.LegalStatus = modern.LegalStatusClean
	_ = kernel.SetComponent(actorIn, engIn.Components, modern.CompPerson, pcIn2)
	hcClean, _, _ := kernel.GetComponent[modern.HealthComponent](actorIn, engIn.Components, modern.CompHealth)
	hcClean.YouthConduct.BadCompanyLevel = 0
	_ = kernel.SetComponent(actorIn, engIn.Components, modern.CompHealth, hcClean)
	if prev := engIn.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDistancePeer}); prev.Valid {
		t.Fatal("expected CmdDistancePeer blocked when BadCompanyLevel == 0")
	}
	hcClean.YouthConduct.BadCompanyLevel = 1
	_ = kernel.SetComponent(actorIn, engIn.Components, modern.CompHealth, hcClean)
	mustApply(t, engIn, sim.CmdDistancePeer, nil)
	if prev := engIn.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDistancePeer}); prev.Valid {
		t.Fatal("expected CmdDistancePeer blocked on 3m cooldown")
	}

	// WS2: youth_peer_smoke_drink try_with_peers must carry zero negative stress relief and zero positive reputation.
	for _, st := range engIn.Bundle.Storylets {
		if st.ID != "youth_peer_smoke_drink" {
			continue
		}
		for _, ch := range st.Choices {
			if ch.ID == "try_with_peers" {
				if ch.StressDelta < 0 || ch.ReputationDelta > 0 {
					t.Fatalf("youth_peer_smoke_drink try_with_peers must not reward stress/rep: %+v", ch)
				}
			}
		}
	}
}
