package sim

import (
	"encoding/json"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV500CommandsInternalGuardsAndFallbacks(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(500905, kernel.CadenceMonthly, LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 28,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Cover invalid plan_kind on manage_health_coverage and default unknown scheme on apply_public_housing_queue.
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: CmdManageHealthCoverage, Payload: json.RawMessage(`{"plan_kind":"bogus"}`)}); prev.Valid {
		t.Fatal("expected invalid health plan rejected")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: CmdApplyPublicHousingQueue, Payload: json.RawMessage(`{"scheme":"bogus_scheme"}`)}); prev.Valid {
		t.Fatal("expected unknown public housing scheme rejected")
	}

	handlers := []struct {
		name string
		h    CommandHandler
		plan ActionPlan
	}{
		{CmdFileDiscriminationClaim, &fileDiscriminationClaimHandler{eng: eng}, ActionPlan{InternalData: fileDiscriminationClaimPlan{ActorID: 999_999}}},
		{CmdUndergroundStudy, &undergroundStudyHandler{eng: eng}, ActionPlan{InternalData: undergroundStudyPlan{ActorID: 999_999}}},
		{CmdSetWorkSchedule, &setWorkScheduleHandler{eng: eng}, ActionPlan{InternalData: setWorkSchedulePlan{ActorID: 999_999}}},
		{CmdManageHealthCoverage, &manageHealthCoverageHandler{eng: eng}, ActionPlan{InternalData: manageHealthCoveragePlan{ActorID: 999_999}}},
		{CmdSetStudentLoanPlan, &setStudentLoanPlanHandler{eng: eng}, ActionPlan{InternalData: setStudentLoanPlanInternal{ActorID: 999_999}}},
		{CmdApplyHukouPoints, &applyHukouPointsHandler{eng: eng}, ActionPlan{InternalData: applyHukouPointsPlan{ActorID: 999_999}}},
		{CmdApplyPublicHousingQueue, &applyPublicHousingQueueHandler{eng: eng}, ActionPlan{InternalData: applyPublicHousingQueuePlan{ActorID: 999_999}}},
		{CmdWithdrawFrozenDeposit, &withdrawFrozenDepositHandler{eng: eng}, ActionPlan{InternalData: withdrawFrozenDepositPlan{ActorID: 999_999}}},
		{CmdRequestSpouseEAD, &requestSpouseEADHandler{eng: eng}, ActionPlan{InternalData: requestSpouseEADPlan{ActorID: 999_999}}},
		{CmdRequestHagueConsent, &requestHagueConsentHandler{eng: eng}, ActionPlan{InternalData: requestHagueConsentPlan{ActorID: 999_999}}},
	}

	ctx := &kernel.TickContext{State: eng.State, Components: eng.Components}
	// 1. Invalid InternalData type guard on all 10 Execute handlers.
	for _, tc := range handlers {
		if err := tc.h.Execute(ctx, ActionPlan{InternalData: "wrong_type"}); err == nil {
			t.Fatalf("%s.Execute: expected invalid plan error", tc.name)
		}
		// 2. Unavailable/missing actor guard on all 10 Execute handlers.
		if err := tc.h.Execute(ctx, tc.plan); err == nil {
			t.Fatalf("%s.Execute: expected actor unavailable error", tc.name)
		}
	}

	// 3. Active actor missing guard on all 10 Plan handlers.
	eng.State.ActiveActorID = 999_999
	for _, tc := range handlers {
		if _, err := tc.h.Plan(eng.State, json.RawMessage(`{}`)); err == nil {
			t.Fatalf("%s.Plan: expected activeActorContext error for missing actor", tc.name)
		}
	}
}
