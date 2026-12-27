package sim_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV400Tier01GamblingComplianceAndTier02ClassroomCrimeSyndicateGuards(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(40101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     28,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 2_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Tier 0.1: Interactive casino gambling disabled in standard posture (ACB R18+ / PEGI 18 compliance).
	gv := eng.QueryGambling("en")
	if gv.Eligible || len(gv.Profiles) != 0 {
		t.Fatalf("expected non-gambling compliance posture (Eligible=false, Profiles=0), got eligible=%v profiles=%d", gv.Eligible, len(gv.Profiles))
	}
	rawGamble, _ := sim.MarshalPayload(sim.GambleSessionPayload{GameProfile: modern.GambleProfileTableLowEdge, StakeUSD: 10_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdGambleSession, Payload: rawGamble}); prev.Valid {
		t.Fatal("expected CmdGambleSession Preview to reject interactive wagering")
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdGambleSession, Payload: rawGamble}); err == nil {
		t.Fatal("expected CmdGambleSession Apply to reject interactive wagering")
	}
	// Self-exclusion toggle stays operational for compulsive-behavior narrative recovery.
	rawExcl, _ := sim.MarshalPayload(sim.ToggleGamblingSelfExclusionPayload{Months: 12})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleGamblingSelfExclusion, Payload: rawExcl}); err != nil {
		t.Fatalf("expected ToggleGamblingSelfExclusion to stay enabled, err=%v", err)
	}

	// Tier 0.2: Classroom mode blocks ALL crime & syndicate Plan() commands with ErrCodeClassroomBlocked.
	eng.SetContentFilter("classroom")
	blockedCmds := []struct {
		cmd     string
		payload any
	}{
		{sim.CmdCommitOffense, sim.CommitOffensePayload{OffenseID: modern.OffensePettyTheft}},
		{sim.CmdSetPrisonRoutine, sim.SetPrisonRoutinePayload{Routine: "study"}},
		{sim.CmdLaunderProceeds, sim.LaunderProceedsPayload{AmountUSD: 100_000, Mode: "offshore"}},
		{sim.CmdExpungeRecord, sim.ExpungeRecordPayload{}},
		{sim.CmdJoinSyndicate, sim.JoinSyndicatePayload{Archetype: "street_crew"}},
		{sim.CmdFoundSyndicateCrew, sim.FoundSyndicateCrewPayload{Archetype: "street_crew"}},
		{sim.CmdPromoteSyndicateRank, sim.PromoteSyndicateRankPayload{}},
		{sim.CmdRecruitCrew, sim.RecruitCrewPayload{}},
		{sim.CmdManageSyndicateRacket, sim.ManageSyndicateRacketPayload{}},
		{sim.CmdBribeOfficial, sim.BribeOfficialPayload{}},
		{sim.CmdSyndicateBuyoutClean, sim.SyndicateBuyoutCleanPayload{}},
		{sim.CmdAcceptWitnessProtection, sim.AcceptWitnessProtectionPayload{}},
	}
	for _, tc := range blockedCmds {
		raw, _ := sim.MarshalPayload(tc.payload)
		prev := eng.Preview("en", kernel.CommandEnvelope{Type: tc.cmd, Payload: raw})
		if prev.Valid {
			t.Fatalf("expected classroom mode to block %s in Plan()", tc.cmd)
		}
		_, applyErr := eng.Apply(kernel.CommandEnvelope{Type: tc.cmd, Payload: raw})
		var blk *sim.ActionBlockedError
		if !errors.As(applyErr, &blk) || blk.Code != sim.ErrCodeClassroomBlocked {
			t.Fatalf("expected %s ActionBlockedError{Code:%q}, got %v", tc.cmd, sim.ErrCodeClassroomBlocked, applyErr)
		}
	}

	// Tier 0.2: Interrupt filters suppress "public_expression_citation" & "harassment" under LeaveOutFrightening.
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_pub_expr", StoryletID: "public_expression_citation", Title: kernel.NewTextRef("modern.chron.saved", nil),
		Choices: []kernel.InterruptChoice{{ID: "ok", Label: kernel.NewTextRef("modern.chron.saved", nil)}},
	})
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_harass", StoryletID: modern.StoryletWorkplaceHarassment, Title: kernel.NewTextRef("modern.chron.saved", nil),
		Choices: []kernel.InterruptChoice{{ID: "ok", Label: kernel.NewTextRef("modern.chron.saved", nil)}},
	})
	eng.SetContentFilter("standard")
	eng.SetLeaveOutFrightening(true)
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick with leaveOutFrightening: %v", err)
	}
	for _, intr := range eng.State.PendingInterrupts {
		if intr.StoryletID == "public_expression_citation" || strings.Contains(intr.StoryletID, "harassment") {
			t.Fatalf("expected leaveOutFrightening to suppress interrupt %q", intr.StoryletID)
		}
	}
}

func TestV400Tier1QA29InfantBaselineSleepDietTradeOffsAndWireMeta(t *testing.T) {
	t.Parallel()

	// 1. QA-29: Age 0-5 infant/toddler has zero "Childhood & School Load" vs Age 8 school-age child.
	engInfant, err := sim.NewPlayableModernEngine(40102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		StartingAge: 2,
		CountryISO3: "USA",
		CityDefID:   "modern:city:nyc",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine infant: %v", err)
	}
	if _, err := engInfant.StepOneTick(); err != nil {
		t.Fatalf("infant StepOneTick: %v", err)
	}
	vitInfant := engInfant.QueryVitalStatus("en")
	for _, d := range vitInfant.BWDrivers {
		if strings.Contains(strings.ToLower(d.Label), "school") {
			t.Fatalf("QA-29 regression: infant age 2 should not show school/youth base load, got driver %+v", d)
		}
	}

	engChild, err := sim.NewPlayableModernEngine(40103, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		StartingAge: 8,
		CountryISO3: "USA",
		CityDefID:   "modern:city:nyc",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine child: %v", err)
	}
	if _, err := engChild.StepOneTick(); err != nil {
		t.Fatalf("child StepOneTick: %v", err)
	}
	vitChild := engChild.QueryVitalStatus("en")
	if vitChild.BandwidthUsed <= 0 {
		t.Fatalf("expected Age 8 school-age child to have positive BandwidthUsed, got %d", vitChild.BandwidthUsed)
	}

	// 2. Sleep & Diet Routine Trade-Offs (95/100 optimal vs baseline) in Preview, Cashflow, Vitals & Wire Meta.
	engAdult, err := sim.NewPlayableModernEngine(40104, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     26,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 3_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine adult: %v", err)
	}
	if _, err := engAdult.StepOneTick(); err != nil {
		t.Fatalf("adult baseline tick: %v", err)
	}
	cfBase := engAdult.QueryCashflow("en")
	vitBase := engAdult.QueryVitalStatus("en")

	rawOpt, _ := sim.MarshalPayload(sim.UpdateRoutineHabitsPayload{SleepQuality: 95, DietQuality: 95})
	prevOpt := engAdult.Preview("en", kernel.CommandEnvelope{Type: sim.CmdUpdateRoutineHabits, Payload: rawOpt})
	if !prevOpt.Valid {
		t.Fatalf("expected UpdateRoutineHabits(95,95) valid, got %q", prevOpt.ErrorText)
	}
	var sawSleepBW, sawDietCost bool
	for _, gd := range prevOpt.GuaranteedDeltas {
		if gd.Label.Key == "modern.delta.v400_sleep_routine_bw" {
			sawSleepBW = true
		}
		if gd.Label.Key == "modern.delta.v400_diet_routine_cost" {
			sawDietCost = true
		}
	}
	if !sawSleepBW || !sawDietCost {
		t.Fatalf("expected sleep BW and diet cost preview deltas, got %+v", prevOpt.GuaranteedDeltas)
	}
	if _, err := engAdult.Apply(kernel.CommandEnvelope{Type: sim.CmdUpdateRoutineHabits, Payload: rawOpt}); err != nil {
		t.Fatalf("apply UpdateRoutineHabits(95,95): %v", err)
	}
	if _, err := engAdult.StepOneTick(); err != nil {
		t.Fatalf("adult opt routine tick: %v", err)
	}
	cfOpt := engAdult.QueryCashflow("en")
	vitOpt := engAdult.QueryVitalStatus("en")
	if cfOpt.TotalOutflow <= cfBase.TotalOutflow {
		t.Fatalf("expected 95/100 whole-food diet to raise monthly expenses: base=%d opt=%d", cfBase.TotalOutflow, cfOpt.TotalOutflow)
	}
	if vitOpt.BandwidthUsed <= vitBase.BandwidthUsed {
		t.Fatalf("expected 95/100 sleep+diet routine to increase waking/prep BW load: base=%d opt=%d", vitBase.BandwidthUsed, vitOpt.BandwidthUsed)
	}

	resp, err := engAdult.WireQueryGenericView("en", "query.identity", json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("HandleWireQuery(query.identity): %v", err)
	}
	if resp.Meta["sleep_waking_bw_delta"] == nil || resp.Meta["diet_prep_bw_delta"] == nil || resp.Meta["diet_food_cost_mult"] == nil || resp.Meta["sleep_rhythm_strict"] != true {
		t.Fatalf("expected routine trade-off meta keys in query.identity, got %+v", resp.Meta)
	}
}
