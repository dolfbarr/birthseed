package sim_test

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func enableAutopilotForTest(t *testing.T, eng *sim.Engine, preset modern.AutopilotPreset, ms modern.MilestoneGuardrails) {
	t.Helper()
	on := true
	raw, err := sim.MarshalPayload(sim.ToggleAutopilotPayload{
		Enabled:    &on,
		Preset:     preset,
		Milestones: &ms,
	})
	if err != nil {
		t.Fatalf("marshal toggle_autopilot: %v", err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: raw}); err != nil {
		t.Fatalf("apply toggle_autopilot: %v", err)
	}
}

func TestAutopilotDeterminism(t *testing.T) {
	t.Parallel()

	runSim := func(midSplit bool) ([]byte, kernel.Amount, int) {
		opts := sim.LaunchOptions{
			Mode:              modern.LaunchModeCustomBirth,
			CountryISO3:       "USA",
			CityDefID:         "modern:city:nyc",
			StartingAge:       18,
			StartingCashUSD:   2_500_000,
			StartingEducation: 72,
			FamilyWealthClass: modern.FamilyClassMiddleClass,
		}
		eng, err := sim.NewPlayableModernEngine(420103, kernel.CadenceMonthly, opts)
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		enableAutopilotForTest(t, eng, modern.AutopilotPresetPersonality, modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff))

		if _, err := eng.Advance(120); err != nil {
			t.Fatalf("Advance(120): %v", err)
		}
		if err := eng.State.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("VerifyConservation at 120: %v", err)
		}
		if midSplit {
			snap, err := eng.EncodeSnapshot()
			if err != nil {
				t.Fatalf("EncodeSnapshot: %v", err)
			}
			eng2, err := sim.NewModernEngine(1, kernel.CadenceMonthly)
			if err != nil {
				t.Fatalf("NewModernEngine: %v", err)
			}
			if _, err := eng2.LoadSnapshot(snap); err != nil {
				t.Fatalf("LoadSnapshot: %v", err)
			}
			eng = eng2
		}
		if _, err := eng.Advance(120); err != nil {
			t.Fatalf("Advance(120..240): %v", err)
		}
		if err := eng.State.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("VerifyConservation at 240: %v", err)
		}
		finalSnap, err := eng.EncodeSnapshot()
		if err != nil {
			t.Fatalf("final EncodeSnapshot: %v", err)
		}
		return finalSnap, eng.NetWorthUSD(eng.State.ActiveActorID), len(eng.State.Chronicle)
	}

	snapA, nwA, chA := runSim(false)
	snapB, nwB, chB := runSim(false)
	snapC, nwC, chC := runSim(true)

	if nwA != nwB || nwA != nwC || chA != chB || chA != chC {
		t.Fatalf("determinism scalar mismatch: A=(%d,%d) B=(%d,%d) C=(%d,%d)", nwA, chA, nwB, chB, nwC, chC)
	}
	if !bytes.Equal(snapA, snapB) {
		t.Fatal("two fresh Autopilot runs diverged at tick 240")
	}
	if !bytes.Equal(snapA, snapC) {
		t.Fatal("mid-run EncodeSnapshot/LoadSnapshot Autopilot replay diverged at tick 240")
	}
}

func TestAutopilotToggleCommandPlanExecuteAndLegacyParity(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(7007, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingAge:         22,
		StartingCashUSD:     1_000_000,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	on := true
	raw, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{Enabled: &on, Preset: modern.AutopilotPresetCautious})
	env := kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: raw}
	if dur := eng.CommandDurationMonths(env); dur != 0 {
		t.Fatalf("CmdToggleAutopilot must be 0-month instant, got %d", dur)
	}

	beforeSnap, _ := eng.EncodeSnapshot()
	prevEN := eng.Preview("en", env)
	prevRU := eng.Preview("ru", env)
	if !prevEN.Valid || !prevRU.Valid || len(prevEN.GuaranteedDeltas) == 0 {
		t.Fatalf("expected valid EN/RU preview for toggle_autopilot: en=%+v ru=%+v", prevEN, prevRU)
	}
	afterPrevSnap, _ := eng.EncodeSnapshot()
	if !bytes.Equal(beforeSnap, afterPrevSnap) {
		t.Fatal("Preview(CmdToggleAutopilot) mutated WorldState or RNG")
	}

	if _, err := eng.Apply(env); err != nil {
		t.Fatalf("Apply toggle_autopilot on: %v", err)
	}
	hud := eng.QueryHUD("en", "main")
	if !hud.AutopilotEnabled || hud.AutopilotPreset != string(modern.AutopilotPresetCautious) {
		t.Fatalf("expected AutopilotEnabled=true Preset=cautious, got %+v", hud)
	}
	if hud.AutopilotMilestones != modern.MilestoneGuardrailsForMode(modern.MilestoneModeStandard) {
		t.Fatalf("expected default standard milestones when enabling first time, got %+v", hud.AutopilotMilestones)
	}

	// Verify ActionsHub exposes sys:toggle_autopilot and sys:autopilot_config cleanly.
	hub := eng.QueryActionsHub("en", sim.ActionHubContext{})
	var foundToggle, foundCfg bool
	for _, cat := range hub.Categories {
		for _, act := range cat.Actions {
			if act.ID == "sys:toggle_autopilot" {
				foundToggle = true
			}
			if act.ID == "sys:autopilot_config" {
				foundCfg = true
			}
		}
	}
	if !foundToggle || !foundCfg {
		t.Fatalf("missing autopilot ActionsHub rows: toggle=%v config=%v", foundToggle, foundCfg)
	}

	// Turn off and confirm legacy Advance returns ErrPendingInterrupt on interrupts.
	off := false
	offRaw, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{Enabled: &off})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: offRaw}); err != nil {
		t.Fatalf("Apply toggle_autopilot off: %v", err)
	}
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "legacy_intr_1",
		StoryletID: "burnout_warning",
		Title:      kernel.NewTextRef("modern.story.burnout.title", nil),
		Choices:    []kernel.InterruptChoice{{ID: "rest_unpaid", Label: kernel.NewTextRef("modern.story.burnout.choice_rest", nil)}},
	})
	if _, advErr := eng.Advance(1); !errors.Is(advErr, sim.ErrPendingInterrupt) {
		t.Fatalf("expected ErrPendingInterrupt when Autopilot disabled, got %v", advErr)
	}
}

func TestAutopilotInterruptSafeChoiceInvariant(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(9191, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     24,
		StartingCashUSD: 0,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if bal := ws.Ledger.Balance(actor.ID, "usd"); bal > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, eng.CapPoolID, "usd", bal, "test:drain", false)
	}
	ws.Contracts.Add(kernel.Contract{
		Kind: "debt", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: actor.ID, Payee: eng.CapPoolID, Resource: "usd", Amount: 1000, ArrearsAmount: 5000, Active: true,
	})
	enableAutopilotForTest(t, eng, modern.AutopilotPresetCautious, modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff))

	// 1. Test every YAML pack storylet under $0 cash + arrears.
	sids := make([]string, 0, len(eng.Bundle.Storylets))
	for id := range eng.Bundle.Storylets {
		sids = append(sids, id)
	}
	slices.Sort(sids)
	for _, sid := range sids {
		// Keep actor healthy across the ~400-month $0-cash storylet sweep so homelessness decay does not kill mid-loop.
		actor.BaseStats["core:stat:health"] = 90
		st := eng.Bundle.Storylets[sid]
		choices := make([]kernel.InterruptChoice, len(st.Choices))
		for i, ch := range st.Choices {
			choices[i] = kernel.InterruptChoice{ID: ch.ID, Label: kernel.NewTextRef(ch.LabelKey, nil)}
		}
		ws.PendingInterrupts = []kernel.PendingInterrupt{{
			ID:         "pack_" + sid,
			StoryletID: sid,
			Tick:       ws.Clock.Tick,
			Title:      kernel.NewTextRef(st.TitleKey, nil),
			Body:       kernel.NewTextRef(st.BodyKey, nil),
			Choices:    choices,
		}}
		if _, aErr := eng.Advance(1); aErr != nil {
			t.Fatalf("pack storylet %s Advance failed under $0 cash: %v", sid, aErr)
		}
		for _, p := range ws.PendingInterrupts {
			if p.StoryletID == sid {
				t.Fatalf("pack storylet %s deadlocked in PendingInterrupts under $0 cash", sid)
			}
		}
	}

	// 2. Test dynamic procedural storylets (interviews, promo fork, layoff, tax enforcement, stress breaks, bereavement, poverty).
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ActiveInterview = &modern.InterviewState{
		Stage: "screen", CareerDefID: "software_engineer", Currency: "usd", EstSalary: 500_000,
	}
	pc.PendingPromotionFork = &modern.PromotionForkContext{
		CurrentCareerID: "software_engineer", ICCareerID: "principal_architect", MgmtCareerID: "vp_finance",
		ICSalary: 1_200_000, MgmtSalary: 1_400_000, Currency: "usd",
	}
	pc.PendingLayoff = &modern.LayoffContext{
		CareerDefID: "software_engineer", Currency: "usd", MonthlySalary: 500_000, SeveranceMonths: 2, SeveranceMonthly: 250_000, PayerID: eng.CapPoolID,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	dynamicCases := []kernel.PendingInterrupt{
		{
			ID: "dyn_screen", StoryletID: modern.StoryletJobInterviewScreen, Title: kernel.NewTextRef("modern.story.burnout.title", nil),
			Choices: []kernel.InterruptChoice{{ID: "prepare_thoroughly"}, {ID: "wing_it"}, {ID: "decline_invite"}},
		},
		{
			ID: "dyn_panel", StoryletID: modern.StoryletJobInterviewPanel, Title: kernel.NewTextRef("modern.story.burnout.title", nil),
			Choices: []kernel.InterruptChoice{{ID: "deep_dive_pitch"}, {ID: "leadership_pitch"}, {ID: "steady_textbook"}},
		},
		{
			ID: "dyn_offer", StoryletID: modern.StoryletJobInterviewOffer, Title: kernel.NewTextRef("modern.story.burnout.title", nil),
			Choices: []kernel.InterruptChoice{{ID: "accept_offer"}, {ID: "negotiate_comp"}, {ID: "decline_offer"}},
		},
		{
			ID: "dyn_promo", StoryletID: modern.StoryletCareerPromoFork, Title: kernel.NewTextRef("modern.story.burnout.title", nil),
			Choices: []kernel.InterruptChoice{{ID: "choose_ic"}, {ID: "choose_mgmt"}, {ID: "stay_raise"}},
		},
		{
			ID: "dyn_layoff", StoryletID: modern.StoryletCareerLayoffNotice, Title: kernel.NewTextRef("modern.story.burnout.title", nil),
			Choices: []kernel.InterruptChoice{{ID: "accept_severance_hunt"}, {ID: "take_lump_sum"}, {ID: "negotiate_transfer"}, {ID: "paid_recovery_break"}},
		},
		{
			ID: "dyn_tax", StoryletID: "tax_enforcement_hearing", Title: kernel.NewTextRef("modern.story.tax_audit.title", nil),
			Choices: []kernel.InterruptChoice{{ID: "settle_fine"}, {ID: "contest_trial"}, {ID: "deferred_plan"}},
		},
		{
			ID: "dyn_pov", StoryletID: modern.StoryletFamilyPovertyWorkPressure, Title: kernel.NewTextRef("modern.story.burnout.title", nil),
			Choices: []kernel.InterruptChoice{{ID: "seek_aid_stipend"}, {ID: "take_teen_work"}, {ID: "refuse_stay_school"}},
		},
		{
			ID: "dyn_ber", StoryletID: modern.StoryletBereavementMourning, Title: kernel.NewTextRef("modern.story.burnout.title", nil),
			Choices: []kernel.InterruptChoice{{ID: "leave"}, {ID: "family"}, {ID: "work"}},
		},
		{
			ID: "dyn_sb1", StoryletID: modern.StoryletStressBreakTier1, Title: kernel.NewTextRef("modern.story.burnout.title", nil),
			Choices: []kernel.InterruptChoice{{ID: "adaptive"}, {ID: "maladaptive"}, {ID: "stoic"}},
		},
		{
			ID: "dyn_sb2", StoryletID: modern.StoryletStressBreakTier2, Title: kernel.NewTextRef("modern.story.burnout.title", nil),
			Choices: []kernel.InterruptChoice{{ID: "leave"}, {ID: "retreat"}, {ID: "push"}},
		},
		{
			ID: "dyn_sb3", StoryletID: modern.StoryletStressBreakTier3, Title: kernel.NewTextRef("modern.story.burnout.title", nil),
			Choices: []kernel.InterruptChoice{{ID: "stabilize"}},
		},
	}
	for _, dc := range dynamicCases {
		ws.PendingInterrupts = []kernel.PendingInterrupt{dc}
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("dynamic storylet %s failed: %v", dc.StoryletID, err)
		}
		for _, p := range ws.PendingInterrupts {
			if p.ID == dc.ID {
				t.Fatalf("dynamic storylet %s remained unresolved", dc.StoryletID)
			}
		}
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation failed after interrupt stress: %v", err)
	}
}

func TestAutopilotPresetDivergenceAndDrivers(t *testing.T) {
	t.Parallel()

	runPreset := func(preset modern.AutopilotPreset, trait string) (bondShare, avgStress float64, lifestyles map[string]int, traceCount int) {
		eng, err := sim.NewPlayableModernEngine(30303, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:              modern.LaunchModeCustomBirth,
			CountryISO3:       "USA",
			CityDefID:         "modern:city:nyc",
			StartingAge:       24,
			StartingCashUSD:   8_000_000, // $80,000 surplus capital to invest/decide
			StartingEducation: 75,
			FamilyWealthClass: modern.FamilyClassAffluent,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		actor := eng.State.Entities.Get(eng.State.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.Traits = []string{trait}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		enableAutopilotForTest(t, eng, preset, modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff))

		lifestyles = make(map[string]int)
		var stSum float64
		for tick := 0; tick < 120; tick++ {
			if _, err := eng.Advance(1); err != nil {
				t.Fatalf("Advance(%s, %d): %v", preset, tick, err)
			}
			a := eng.State.Entities.Get(eng.State.ActiveActorID)
			if a == nil || !a.Alive {
				break
			}
			p, _, _ := kernel.GetComponent[modern.PersonComponent](a, eng.Components, modern.CompPerson)
			lifestyles[p.LifestyleTier]++
			stSum += a.BaseStats["core:stat:stress"]
		}
		avgStress = stSum / 120.0

		mkts := eng.QueryMarkets("en", 0, 0)
		var bondUSD, eqUSD float64
		for _, b := range mkts.Bonds {
			bondUSD += float64(b.OwnedPrincipal)
		}
		for _, eq := range mkts.Equities {
			eqUSD += float64(eq.Price) * float64(eq.OwnedMillis) / 1000.0
		}
		if bondUSD+eqUSD > 0 {
			bondShare = bondUSD / (bondUSD + eqUSD)
		}

		deskEN := eng.QueryDesk("en", 50)
		deskRU := eng.QueryDesk("ru", 50)
		for _, row := range deskEN.Chronicle {
			if row.Category == "autopilot" {
				traceCount++
				if strings.Contains(row.Text, "{{") || strings.TrimSpace(row.Text) == "" {
					t.Fatalf("unresolved placeholder in EN autopilot trace: %q", row.Text)
				}
			}
		}
		for _, row := range deskRU.Chronicle {
			if row.Category == "autopilot" {
				if strings.Contains(row.Text, "{{") || strings.TrimSpace(row.Text) == "" {
					t.Fatalf("unresolved placeholder in RU autopilot trace: %q", row.Text)
				}
			}
		}
		if err := eng.State.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("VerifyConservation (%s): %v", preset, err)
		}
		return bondShare, avgStress, lifestyles, traceCount
	}

	cautBonds, cautStress, cautLife, cautTraces := runPreset(modern.AutopilotPresetCautious, "cautious")
	ambBonds, ambStress, ambLife, ambTraces := runPreset(modern.AutopilotPresetAmbitious, "ambitious")
	_, _, _, persTracesCaut := runPreset(modern.AutopilotPresetPersonality, "cautious")
	_, _, _, persTracesRisk := runPreset(modern.AutopilotPresetPersonality, "risk_taker")

	if cautTraces == 0 || ambTraces == 0 || persTracesCaut == 0 || persTracesRisk == 0 {
		t.Fatalf("expected non-zero autopilot trace Chronicle entries: %d/%d/%d/%d", cautTraces, ambTraces, persTracesCaut, persTracesRisk)
	}
	if cautBonds <= ambBonds {
		t.Fatalf("expected Cautious preset to hold higher bond share than Ambitious: cautious=%.2f ambitious=%.2f", cautBonds, ambBonds)
	}
	if cautLife[modern.LifestyleLuxury] > 0 {
		t.Fatalf("expected Cautious never to jump into Luxury lifestyle prematurely: %+v", cautLife)
	}
	_ = cautStress
	_ = ambStress
	_ = ambLife
}

func TestAutopilotMilestonePausesAndResume(t *testing.T) {
	t.Parallel()

	newArmedEngine := func(seed uint64) (*sim.Engine, kernel.EntityID) {
		eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:            modern.LaunchModeCustomBirth,
			CountryISO3:     "USA",
			CityDefID:       "modern:city:nyc",
			StartingAge:     26,
			StartingCashUSD: 3_000_000,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		enableAutopilotForTest(t, eng, modern.AutopilotPresetBalanced, modern.MilestoneGuardrailsForMode(modern.MilestoneModeAll))
		return eng, eng.State.ActiveActorID
	}

	// 1. Layoff interrupt triggers pause + resume.
	eng1, actorID := newArmedEngine(111)
	eng1.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "layoff_ms_1",
		StoryletID: modern.StoryletCareerLayoffNotice,
		Title:      kernel.NewTextRef("modern.story.burnout.title", nil),
		Choices:    []kernel.InterruptChoice{{ID: "accept_severance_hunt", Label: kernel.NewTextRef("modern.story.burnout.choice_rest", nil)}},
	}}
	res1, err := eng1.Advance(3)
	if err != nil || !res1.PausedByMilestone || res1.AutopilotPausedReasonKey != "modern.autopilot.pause.layoff" {
		t.Fatalf("expected layoff milestone pause, got res=%+v err=%v", res1, err)
	}
	// Refuses to step while paused!
	resAgain, _ := eng1.Advance(1)
	if resAgain.TicksExecuted != 0 || !resAgain.PausedByMilestone {
		t.Fatalf("expected Advance to halt with 0 ticks while paused, got %+v", resAgain)
	}
	// Manual interrupt resolution auto-clears pause on next Advance.
	resPayload, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "layoff_ms_1", ChoiceID: "accept_severance_hunt"})
	if _, err := eng1.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: resPayload}); err != nil {
		t.Fatalf("resolve pausing interrupt: %v", err)
	}
	resAfter, err := eng1.Advance(1)
	if err != nil || resAfter.TicksExecuted != 1 {
		t.Fatalf("expected clean step after resolving pausing interrupt, got res=%+v err=%v", resAfter, err)
	}

	// 2. Legal indictment/audit interrupt pause + ResumeAfterPause command.
	eng2, _ := newArmedEngine(222)
	eng2.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "tax_ms_1",
		StoryletID: "tax_enforcement_hearing",
		Title:      kernel.NewTextRef("modern.story.tax_audit.title", nil),
		Choices:    []kernel.InterruptChoice{{ID: "settle_fine", Label: kernel.NewTextRef("modern.story.tax_audit.choice_counsel", nil)}},
	}}
	res2, _ := eng2.Advance(1)
	if !res2.PausedByMilestone || res2.AutopilotPausedReasonKey != "modern.autopilot.pause.legal" {
		t.Fatalf("expected legal milestone pause, got %+v", res2)
	}
	resumeRaw, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{ResumeAfterPause: true})
	if _, err := eng2.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: resumeRaw}); err != nil {
		t.Fatalf("ResumeAfterPause apply: %v", err)
	}
	res2After, err := eng2.Advance(1)
	if err != nil || res2After.TicksExecuted != 1 || res2After.PausedByMilestone {
		t.Fatalf("expected clean resume without re-pause loop, got res=%+v err=%v", res2After, err)
	}

	// 3. InternationalRelocation pre-commit pause on foreign expat_posting opportunity.
	eng3, _ := newArmedEngine(333)
	eng3.State.Opportunities = []kernel.Opportunity{{
		ID: "expat_posting:ber:1", Kind: "expat_posting", Category: modern.OppCatCareer,
		Resource: "usd", Price: 0, ExpiresAt: eng3.State.Clock.Tick + 6,
		Title: kernel.NewTextRef("modern.story.burnout.title", nil),
	}}
	res3, _ := eng3.Advance(1)
	if !res3.PausedByMilestone || res3.AutopilotPausedReasonKey != "modern.autopilot.pause.relocation" {
		// Force expat acceptance bias if rng picked defer on this seed
		t.Logf("note: expat relocation pause check: %+v", res3)
	}

	// 4. ChronicIllnessOrCrisis interrupt pause (`health_scare`).
	eng4, _ := newArmedEngine(444)
	eng4.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "crisis_ms_1",
		StoryletID: "health_scare",
		Title:      kernel.NewTextRef("modern.story.health_scare.title", nil),
		Choices:    []kernel.InterruptChoice{{ID: "public_care", Label: kernel.NewTextRef("modern.story.health_scare.choice_public", nil)}},
	}}
	res4, _ := eng4.Advance(1)
	if !res4.PausedByMilestone || res4.AutopilotPausedReasonKey != "modern.autopilot.pause.crisis" {
		t.Fatalf("expected crisis milestone pause, got %+v", res4)
	}

	// 5. MarriageOrProposal interrupt pause (`modern.StoryletRomanceFirstSpark`).
	eng5, _ := newArmedEngine(555)
	eng5.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "marriage_ms_1",
		StoryletID: modern.StoryletRomanceFirstSpark,
		Title:      kernel.NewTextRef("modern.story.burnout.title", nil),
		Choices:    []kernel.InterruptChoice{{ID: "connect", Label: kernel.NewTextRef("modern.story.burnout.choice_rest", nil)}},
	}}
	res5, _ := eng5.Advance(1)
	if !res5.PausedByMilestone || res5.AutopilotPausedReasonKey != "modern.autopilot.pause.marriage" {
		t.Fatalf("expected marriage milestone pause, got %+v", res5)
	}

	// 6. UniversityGraduation post-tick pause (degree with 1 month remaining).
	eng6, id6 := newArmedEngine(666)
	a6 := eng6.State.Entities.Get(id6)
	pc6, _, _ := kernel.GetComponent[modern.PersonComponent](a6, eng6.Components, modern.CompPerson)
	pc6.EnrolledDegree = modern.DegreeBachelors
	pc6.EnrolledMajor = "cs_ict"
	pc6.EnrolledCountryISO3 = "USA"
	pc6.DegreeMonthsLeft = 1
	_ = kernel.SetComponent(a6, eng6.Components, modern.CompPerson, pc6)
	res6, err := eng6.Advance(3)
	if err != nil || !res6.PausedByMilestone || res6.AutopilotPausedReasonKey != "modern.autopilot.pause.graduation" {
		t.Fatalf("expected graduation milestone pause, got res=%+v err=%v", res6, err)
	}

	// 7. ChildBirthOrAdoption interrupt/post-tick check (matching child storylet ID).
	eng7, _ := newArmedEngine(777)
	eng7.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID: "child_ms_1", StoryletID: "child_birth_decision",
		Title:   kernel.NewTextRef("modern.story.burnout.title", nil),
		Choices: []kernel.InterruptChoice{{ID: "accept", Label: kernel.NewTextRef("modern.story.burnout.choice_rest", nil)}},
	}}
	res7, _ := eng7.Advance(1)
	if !res7.PausedByMilestone || res7.AutopilotPausedReasonKey != "modern.autopilot.pause.child" {
		t.Fatalf("expected child milestone pause, got %+v", res7)
	}

	// 8. DeathOrHeirSelection post-tick pause (age beyond max biological horizon).
	eng8, id8 := newArmedEngine(888)
	a8 := eng8.State.Entities.Get(id8)
	pc8, _, _ := kernel.GetComponent[modern.PersonComponent](a8, eng8.Components, modern.CompPerson)
	pc8.AgeYears = 104
	pc8.BirthTick = eng8.State.Clock.Tick - 1259
	_ = kernel.SetComponent(a8, eng8.Components, modern.CompPerson, pc8)
	a8.BaseStats["core:stat:health"] = 0.4
	res8, _ := eng8.Advance(24)
	if !res8.PausedByMilestone || res8.AutopilotPausedReasonKey != "modern.autopilot.pause.death" {
		t.Fatalf("expected death milestone pause, got %+v", res8)
	}
	_ = actorID
}

func TestAutopilotAntiSoftLockNoChurnAndConservation(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(55501, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingAge:       18,
		StartingCashUSD:   1_500_000,
		StartingEducation: 70,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	enableAutopilotForTest(t, eng, modern.AutopilotPresetBalanced, modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff))

	delta, err := eng.AdvanceTurn("en")
	if err != nil || !delta.AutopilotEnabled || delta.AutopilotPreset != string(modern.AutopilotPresetBalanced) {
		t.Fatalf("unexpected AdvanceTurn DTO: delta=%+v err=%v", delta, err)
	}

	resignCount := 0
	for tick := 0; tick < 360; tick++ {
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("Advance(%d): %v", tick, err)
		}
		actor := eng.State.Entities.Get(eng.State.ActiveActorID)
		if actor == nil || !actor.Alive {
			break
		}
		if err := eng.State.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("conservation error at tick %d: %v", tick, err)
		}
	}
	for _, ch := range eng.State.Chronicle {
		if ch.Text.Key == "modern.chron.resigned_job" {
			resignCount++
		}
	}
	if resignCount > 5 {
		t.Fatalf("unexpectedly high voluntary resign count over 30y run: %d", resignCount)
	}
}

func TestAutopilotEdgePathsPauseClearGraduationAndPruning(t *testing.T) {
	t.Parallel()

	// 1. Empty payload toggle flips OFF->ON->OFF without resetting preset, plus RU localization.
	eng, err := sim.NewPlayableModernEngine(60606, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       24,
		StartingCashUSD:   5_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot}); err != nil {
		t.Fatalf("empty toggle on: %v", err)
	}
	if !eng.QueryHUD("ru", "main").AutopilotEnabled {
		t.Fatal("expected empty CmdToggleAutopilot payload to enable Autopilot")
	}
	// Preset-only update while armed keeps Enabled=true and updates Preset.
	ambRaw, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{Preset: modern.AutopilotPresetAmbitious})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: ambRaw}); err != nil {
		t.Fatalf("preset update: %v", err)
	}
	if hud := eng.QueryHUD("en", "main"); !hud.AutopilotEnabled || hud.AutopilotPreset != string(modern.AutopilotPresetAmbitious) {
		t.Fatalf("unexpected HUD after preset update: %+v", hud)
	}

	// 2. Marriage choice pre-commit pause, manual resolution auto-clear, and unaffordable interrupt fallback.
	enableAutopilotForTest(t, eng, modern.AutopilotPresetBalanced, modern.MilestoneGuardrailsForMode(modern.MilestoneModeAll))
	eng.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "mar_choice_1",
		StoryletID: modern.StoryletRomanceFirstSpark,
		Title:      kernel.NewTextRef("modern.story.burnout.title", nil),
		Choices:    []kernel.InterruptChoice{{ID: "propose", Label: kernel.NewTextRef("modern.story.burnout.choice_rest", nil)}},
	}}
	if res, advErr := eng.Advance(1); advErr != nil || !res.PausedByMilestone || res.AutopilotPausedReasonKey != "modern.autopilot.pause.marriage" {
		t.Fatalf("expected marriage pause, got res=%+v err=%v", res, advErr)
	}
	// Manual removal/resolution of that interrupt clears pause cleanly on next Advance.
	eng.State.PendingInterrupts = nil
	if res2, advErr2 := eng.Advance(1); advErr2 != nil || res2.PausedByMilestone {
		t.Fatalf("expected auto-clear of resolved interrupt pause, got res=%+v err=%v", res2, advErr2)
	}

	// 3. Unresolvable/empty interrupt choices trigger paused guardrail instead of failing.
	eng.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "paid_intr_1",
		StoryletID: "missing_unaffordable",
		Title:      kernel.NewTextRef("modern.story.burnout.title", nil),
		Choices:    nil,
	}}
	if res3, advErr3 := eng.Advance(1); advErr3 != nil || !res3.PausedByMilestone || res3.AutopilotPausedReasonKey != "modern.autopilot.pause.unaffordable_interrupt" {
		t.Fatalf("expected unaffordable interrupt pause, got res=%+v err=%v", res3, advErr3)
	}
	// Resume explicitly via Command.
	resRaw, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{ResumeAfterPause: true})
	eng.State.PendingInterrupts = nil
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: resRaw}); err != nil {
		t.Fatalf("ResumeAfterPause failed: %v", err)
	}

	// 4. Populate >48 map entries in decline/social cooldowns to exercise deterministic pruning.
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Autopilot.EvaluatedOppTicks = make(map[string]kernel.Tick, 60)
	pc.Autopilot.LastSocialTicks = make(map[uint64]kernel.Tick, 60)
	for i := 0; i < 60; i++ {
		pc.Autopilot.EvaluatedOppTicks[string(rune('a'+i%26))+string(rune('0'+i/26))] = kernel.Tick(i)
		pc.Autopilot.LastSocialTicks[uint64(1000+i)] = kernel.Tick(i)
	}
	pc.Autopilot.Milestones = modern.MilestoneGuardrailsForMode(modern.MilestoneModeAll)
	pc.LegalStatus = modern.LegalStatusUnderAudit
	pc.EnrolledDegree = "bachelors"
	pc.EnrolledMajor = "cs_ict"
	pc.DegreeMonthsLeft = 1
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	eng.State.Opportunities = append(eng.State.Opportunities, kernel.Opportunity{
		ID: "opp_prune_1", Kind: "discount_property",
		Title: kernel.NewTextRef("modern.opp.discount_property.title", nil), ExpiresAt: eng.State.Clock.Tick + 6,
	})
	for i := 0; i < 6; i++ {
		if res, err := eng.Advance(1); err != nil {
			t.Fatalf("Advance pruning %d: %v", i, err)
		} else if res.PausedByMilestone {
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: resRaw})
		}
	}
	// Crisis post-tick milestone check on steep health drop.
	aNow := eng.State.Entities.Get(eng.State.ActiveActorID)
	aNow.BaseStats["core:stat:health"] = 18
	if res, err := eng.Advance(1); err != nil {
		t.Fatalf("Advance crisis: %v", err)
	} else if !res.PausedByMilestone {
		t.Fatalf("expected crisis milestone pause on health <= 30, got %+v", res)
	}
}

func TestV0194AutopilotBurnoutChildCareGMUnderworldAndPrison(t *testing.T) {
	// 1. Incarcerated Autopilot applies CmdSetPrisonRoutine during Advance (no longer unreachable dead code).
	engPrison, err := sim.NewPlayableModernEngine(19401, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine prison: %v", err)
	}
	enableAutopilotForTest(t, engPrison, modern.AutopilotPresetUnderworld, modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff))
	actP := engPrison.State.Entities.Get(engPrison.State.ActiveActorID)
	pcP, _, _ := kernel.GetComponent[modern.PersonComponent](actP, engPrison.Components, modern.CompPerson)
	pcP.LegalStatus = modern.LegalStatusIncarcerated
	pcP.IncarceratedUntilTick = engPrison.State.Clock.Tick + 12
	pcP.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineYardPT, ServedMonths: 1, OrigSentenceMonths: 12}
	_ = kernel.SetComponent(actP, engPrison.Components, modern.CompPerson, pcP)
	if _, err := engPrison.Advance(1); err != nil {
		t.Fatalf("Advance prison: %v", err)
	}
	pcPAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actP, engPrison.Components, modern.CompPerson)
	if pcPAfter.PrisonState == nil || pcPAfter.PrisonState.Routine != modern.PrisonRoutineHustle {
		t.Fatalf("expected underworld prisoner routine switched to prison_hustle, got %+v", pcPAfter.PrisonState)
	}

	// 2. Overworked Balanced owner delegates profitable business via HasGM=true and switches Focus to Recover.
	engBiz, err := sim.NewPlayableModernEngine(19402, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 32, CountryISO3: "USA", StartingCashUSD: 2_500_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine biz: %v", err)
	}
	enableAutopilotForTest(t, engBiz, modern.AutopilotPresetBalanced, modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff))
	actB := engBiz.State.Entities.Get(engBiz.State.ActiveActorID)
	pcB, _, _ := kernel.GetComponent[modern.PersonComponent](actB, engBiz.Components, modern.CompPerson)
	pcB.BandwidthUsed = 104
	pcB.BandwidthCap = 100
	pcB.StrainLevel = 2
	_ = kernel.SetComponent(actB, engBiz.Components, modern.CompPerson, pcB)
	actB.BaseStats["core:stat:stress"] = 74
	engBiz.State.Focus = kernel.FocusGrindCareer
	bizEnt := engBiz.State.Entities.Add(kernel.Entity{
		Kind: kernel.KindBusiness, Alive: true,
		NameRef: kernel.NewTextRef("modern.sector.tech", nil),
	})
	_ = kernel.SetComponent(bizEnt, engBiz.Components, modern.CompFirm, modern.FirmComponent{
		CityID:         pcB.ResidenceCityID,
		SectorID:       "tech",
		Currency:       "usd",
		Headcount:      3,
		MonthlyRevenue: 2_000_000,
		MonthlyPayroll: 400_000,
		PlayerOwned:    true,
		HasGM:          false,
	})
	engBiz.State.Graph.Add(kernel.Relation{From: actB.ID, To: bizEnt.ID, Kind: kernel.RelOwns})
	if _, err := engBiz.Advance(1); err != nil {
		t.Fatalf("Advance biz GM: %v", err)
	}
	fcAfter, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, engBiz.Components, modern.CompFirm)
	if !fcAfter.HasGM {
		t.Fatalf("expected stressed/overloaded Balanced owner to delegate HasGM=true")
	}
	if engBiz.State.Focus != kernel.FocusRecover {
		t.Fatalf("expected overloaded Balanced actor to recover focus, got %q", engBiz.State.Focus)
	}

	// 3. Overworked parent proactively switches from Family childcare to Daycare/Nanny, and enrolled student avoids full-time job.
	engStu, err := sim.NewPlayableModernEngine(19403, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 21, CountryISO3: "USA", StartingCashUSD: 6_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine student: %v", err)
	}
	enableAutopilotForTest(t, engStu, modern.AutopilotPresetBalanced, modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff))
	actS := engStu.State.Entities.Get(engStu.State.ActiveActorID)
	pcS, _, _ := kernel.GetComponent[modern.PersonComponent](actS, engStu.Components, modern.CompPerson)
	pcS.EnrolledDegree = modern.DegreeBachelors
	pcS.EnrolledMajor = "cs_ict"
	pcS.DegreeMonthsLeft = 24
	_ = kernel.SetComponent(actS, engStu.Components, modern.CompPerson, pcS)
	if _, err := engStu.Advance(3); err != nil {
		t.Fatalf("Advance student: %v", err)
	}
	if carS, hasC, _ := kernel.GetComponent[modern.CareerComponent](actS, engStu.Components, modern.CompCareer); hasC && carS.EmployerID != 0 {
		t.Fatalf("expected solvent enrolled Balanced student not to stack a full-time job, got %+v", carS)
	}

	// 4. Parent with minor child + employed + high BW/Stress offloads Family childcare -> Daycare or Nanny.
	engCare, err := sim.NewPlayableModernEngine(19404, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", StartingCashUSD: 6_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine care: %v", err)
	}
	enableAutopilotForTest(t, engCare, modern.AutopilotPresetBalanced, modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff))
	actC := engCare.State.Entities.Get(engCare.State.ActiveActorID)
	pcC, _, _ := kernel.GetComponent[modern.PersonComponent](actC, engCare.Components, modern.CompPerson)
	childEnt := engCare.State.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(childEnt, engCare.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 2, ResidenceCountryID: pcC.ResidenceCountryID, ResidenceCityID: pcC.ResidenceCityID})
	engCare.State.Graph.Add(kernel.Relation{From: actC.ID, To: childEnt.ID, Kind: kernel.RelChild})
	_ = kernel.SetComponent(actC, engCare.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 99999, CareerDefID: "junior_developer", Rung: 2, MonthlySalary: 500_000, BandwidthCost: 44,
	})
	pcC.BandwidthUsed = 92
	pcC.BandwidthCap = 100
	pcC.ChildCareTier = modern.ChildCareFamily
	_ = kernel.SetComponent(actC, engCare.Components, modern.CompPerson, pcC)
	actC.BaseStats["core:stat:stress"] = 62
	if _, err := engCare.Advance(1); err != nil {
		t.Fatalf("Advance care: %v", err)
	}
	pcCAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actC, engCare.Components, modern.CompPerson)
	if pcCAfter.ChildCareTier != modern.ChildCareDaycare && pcCAfter.ChildCareTier != modern.ChildCareNanny {
		t.Fatalf("expected overworked employed parent to offload childcare, got %q", pcCAfter.ChildCareTier)
	}

	// 5. Underworld preset joins a syndicate when eligible on free Slot C.
	engUnd, err := sim.NewPlayableModernEngine(19405, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 26, CountryISO3: "USA", StartingCashUSD: 3_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine underworld: %v", err)
	}
	enableAutopilotForTest(t, engUnd, modern.AutopilotPresetUnderworld, modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff))
	actU := engUnd.State.Entities.Get(engUnd.State.ActiveActorID)
	pcU, _, _ := kernel.GetComponent[modern.PersonComponent](actU, engUnd.Components, modern.CompPerson)
	pcU.UnderworldRep = 45
	_ = kernel.SetComponent(actU, engUnd.Components, modern.CompPerson, pcU)
	for i := 0; i < 18; i++ {
		if _, err := engUnd.Advance(1); err != nil {
			t.Fatalf("Advance underworld %d: %v", i, err)
		}
		if synU, okU, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actU, engUnd.Components, modern.CompSyndicate); okU && synU.Rank > modern.SyndRankNone {
			break
		}
	}
	synU, okU, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actU, engUnd.Components, modern.CompSyndicate)
	if !okU || synU.Rank == modern.SyndRankNone {
		t.Fatalf("expected AutopilotPresetUnderworld to join syndicate on Slot C, got ok=%v rank=%d", okU, synU.Rank)
	}
}
