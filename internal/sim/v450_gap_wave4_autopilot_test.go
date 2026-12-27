package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave4AutopilotAndProactiveSurfaces(t *testing.T) {
	t.Parallel()

	t.Run("autopilot_core_guards_milestones_and_interrupt_fallbacks", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45720, 32, 2_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(pc.ResidenceCountryID), eng.Components, modern.CompCountry)

		// 1. autopilot.go guards: degreeTierRank default, missing actor helpers, legacy Meta["qty"] in buildAutopilotProfile!
		if r := degreeTierRank("unknown_tier"); r != 0 {
			t.Fatalf("expected 0 for unknown degreeTierRank, got %d", r)
		}
		if markets := ws.Entities.ByKind(kernel.KindMarket); len(markets) > 0 {
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: markets[0], Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 5}})
		}
		_, _, _, _, _, okProf := eng.buildAutopilotProfile()
		if !okProf {
			t.Fatal("expected buildAutopilotProfile ok with legacy qty")
		}

		// matchesInterruptMilestone: PendingLayoff + ChildBirthOrAdoption!
		pc.PendingLayoff = &modern.LayoffContext{SeveranceMonths: 3}
		gAll := modern.MilestoneGuardrails{LayoffOrTermination: true, ChildBirthOrAdoption: true}
		if m, k := matchesInterruptMilestone(kernel.PendingInterrupt{StoryletID: "layoff_notice"}, gAll, pc); !m || k != "modern.autopilot.pause.layoff" {
			t.Fatalf("expected layoff milestone match, got m=%v k=%q", m, k)
		}
		pc.PendingLayoff = nil
		if m, k := matchesInterruptMilestone(kernel.PendingInterrupt{StoryletID: modern.StoryletChildSecondaryTrack}, gAll, pc); !m || k != "modern.autopilot.pause.child" {
			t.Fatalf("expected child milestone match, got m=%v k=%q", m, k)
		}

		// Biz count drop -> layoff pause in checkPostTickMilestones!
		apOn := true
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdToggleAutopilot, Payload: mustJSON(ToggleAutopilotPayload{Enabled: &apOn, Preset: modern.AutopilotPresetBalanced, Milestones: &gAll})})
		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:ap_drop", Alive: true})
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})
		preBiz := eng.captureMilestoneSnap()
		biz.Alive = false
		if paused, k := eng.checkPostTickMilestones(preBiz); !paused || k != "modern.autopilot.pause.layoff" {
			t.Fatalf("expected business loss layoff pause, got paused=%v k=%q", paused, k)
		}

		// 2. Unaffordable interrupt pause & fallback in resolveAutopilotInterrupt (autopilot_surfaces.go:54-93)!
		pcClear, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcClear.Autopilot.PausedReasonKey = ""
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcClear)
		ws.PendingInterrupts = []kernel.PendingInterrupt{{
			ID: "intr_unaff_1", StoryletID: "test_expensive_intr", Tick: ws.Clock.Tick,
			Choices: []kernel.InterruptChoice{
				{ID: "choice_cant_pay", Label: kernel.NewTextRef("modern.choice.pay", nil)},
			},
			Amount: 999_999_999_00,
		}}
		_, _ = eng.Advance(1)

		// 3. applyScoredEnvelope failure path + missing actor checks on autopilot helpers!
		cnt := 0
		if applyScoredEnvelope(eng, actor.ID, kernel.CommandEnvelope{Type: "unknown_cmd_xyz"}, kernel.NewTextRef("modern.test", nil), modern.ScoredCandidate{}, &cnt) {
			t.Fatal("expected applyScoredEnvelope false for invalid command")
		}
		origActor := ws.ActiveActorID
		ws.ActiveActorID = 0
		if eng.isAutopilotArmedAlive() {
			t.Fatal("expected isAutopilotArmedAlive false when ActiveActorID=0")
		}
		if p, _ := eng.checkExistingAutopilotPause(); p {
			t.Fatal("expected checkExistingAutopilotPause false when ActiveActorID=0")
		}
		_ = eng.captureMilestoneSnap()
		if p, _ := eng.checkPostTickMilestones(preBiz); p {
			t.Fatal("expected checkPostTickMilestones false when ActiveActorID=0")
		}
		ws.ActiveActorID = origActor
	})

	t.Run("autopilot_proactive_career_health_social_finance_and_biotech", func(t *testing.T) {
		t.Parallel()
		// UHNW actor (>= $1B NW, >= $200M excess liquidity, high stress, chronic burnout, smoking habit, minor child, eligible partner, emergency housing)
		// drives ALL proactive surfaces: biotech, medical leave, quit habit, housing upgrades, CD redeem, emergency exit, civil union/marriage pause, ask_out!
		eng := newV450AutopilotEngine(t, 45721, 36, 1_500_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		actor.BaseStats["core:stat:stress"] = 58
		actor.BaseStats["core:stat:health"] = 50
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		ccEnt.BaseStats["modern:stat:inflation"] = 0.08 // hits highInf = 1.0!
		_ = kernel.SetComponent(ccEnt, eng.Components, modern.CompCountry, cc)

		// Add eligible high-compatibility friend (for ask_out!) and engaged partner (for marriage/propose pause!).
		crush := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ap_crush", Alive: true})
		_ = kernel.SetComponent(crush, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 34, BiologicalSex: modern.BioSexFemale, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: crush.ID, Kind: kernel.RelFriend, Strength: 75, Symmetric: true, Meta: map[string]float64{modern.MetaCompatibility: 80}})

		// Add opportunities of kinds expat_posting, business_trip, uni_scholarship!
		ws.Opportunities = []kernel.Opportunity{
			{ID: "opp_expat", Kind: "expat_posting", ExpiresAt: ws.Clock.Tick + 12},
			{ID: "opp_trip", Kind: "business_trip", ExpiresAt: ws.Clock.Tick + 12},
			{ID: "opp_schol", Kind: "uni_scholarship", ExpiresAt: ws.Clock.Tick + 12},
		}

		// Add smoking habit & medical leave eligibility!
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		hc.Habits = modern.UpsertHabit(hc.Habits, modern.HabitTrackState{Kind: modern.HabitSmoking, Stage: modern.HabitStageDependent, ExposureMonths: 36})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

		// Add minor child + CD deposit + emergency housing!
		kid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ap_kid", Alive: true})
		_ = kernel.SetComponent(kid, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 5, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: kid.ID, Kind: kernel.RelChild})

		cd := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:cd:ap2", Alive: true})
		_ = kernel.SetComponent(cd, eng.Components, modern.CompDeposit, modern.DepositComponent{
			CountryID: pc.ResidenceCountryID, Currency: cc.Currency, Principal: 500_000, MaturityTick: ws.Clock.Tick + 12,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: cd.ID, Kind: kernel.RelOwns})

		apOn := true
		ms := modern.MilestoneGuardrails{MarriageOrProposal: true, ChildBirthOrAdoption: true}
		for _, preset := range []modern.AutopilotPreset{modern.AutopilotPresetAmbitious, modern.AutopilotPresetCautious, modern.AutopilotPresetBalanced} {
			pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			pcCur.Autopilot.PausedReasonKey = ""
			pcCur.HousingMode = modern.HousingEmergency
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdToggleAutopilot, Payload: mustJSON(ToggleAutopilotPayload{Enabled: &apOn, Preset: preset, Milestones: &ms})})
			_, _ = eng.Advance(2)
		}

		// Also test prison routine helper directly when not incarcerated (returns false).
		pcNotInc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		cntPR := 0
		if eng.manageIncarceratedAutopilotRoutine(modern.CharacterProfile{}, actor, pcNotInc, &cntPR) {
			t.Fatal("expected prison routine hook false when not incarcerated")
		}
	})
}
