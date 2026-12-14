package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestAutopilotPresetAndMilestoneModes(t *testing.T) {
	t.Parallel()

	presets := modern.AllAutopilotPresets()
	if len(presets) != 5 {
		t.Fatalf("expected 5 autopilot presets, got %d", len(presets))
	}
	if modern.NormalizeAutopilotPreset("UNDERWORLD") != modern.AutopilotPresetUnderworld {
		t.Fatal("NormalizeAutopilotPreset underworld failed")
	}
	if modern.NormalizeAutopilotPreset("CAUTIOUS") != modern.AutopilotPresetCautious {
		t.Fatal("NormalizeAutopilotPreset cautious failed")
	}
	if modern.NormalizeAutopilotPreset("ambitious") != modern.AutopilotPresetAmbitious {
		t.Fatal("NormalizeAutopilotPreset ambitious failed")
	}
	if modern.NormalizeAutopilotPreset("balanced") != modern.AutopilotPresetBalanced {
		t.Fatal("NormalizeAutopilotPreset balanced failed")
	}
	if modern.NormalizeAutopilotPreset("bogus") != modern.AutopilotPresetPersonality {
		t.Fatal("NormalizeAutopilotPreset default failed")
	}

	for _, mode := range []string{modern.MilestoneModeAll, modern.MilestoneModeStandard, modern.MilestoneModeMinimal, modern.MilestoneModeOff} {
		g := modern.MilestoneGuardrailsForMode(mode)
		if got := modern.InferMilestoneMode(g); got != mode {
			t.Fatalf("InferMilestoneMode(%s) = %q", mode, got)
		}
	}
	custom := modern.MilestoneGuardrails{MarriageOrProposal: true, UniversityGraduation: true}
	if got := modern.InferMilestoneMode(custom); got != modern.MilestoneModeCustom {
		t.Fatalf("expected custom milestone mode, got %q", got)
	}
}

func TestBuildCharacterProfileAxesAndLiquidity(t *testing.T) {
	t.Parallel()

	in := modern.CharacterProfileInput{
		Person: modern.PersonComponent{
			AgeYears:         28,
			BandwidthUsed:    70,
			BandwidthCap:     100,
			Traits:           []string{"ambitious", "risk_taker", "diligent", "curious", "calculating", "introverted", "loyal"},
			CongenitalTraits: []string{modern.CongProdigy, modern.CongRobust},
			EarnedTraits:     []string{modern.EarnedScholar, modern.EarnedInvestor},
			Innate:           modern.InnateAttributes{Intellect: 16, Physique: 14, Charisma: 12, Willpower: 15, Luck: 13},
			Autopilot:        modern.AutopilotState{Enabled: true, Preset: modern.AutopilotPresetPersonality},
		},
		Health:                88,
		Stress:                40,
		Education:             72,
		Employed:              true,
		LiquidCashUSD:         600_000, // $6,000
		MonthlyOutflowUSD:     100_000, // $1,000/mo -> 6m runway
		MonthlyDebtServiceUSD: 25_000,
		MonthlyNetIncomeUSD:   125_000,
		MedianWageUSD:         150_000,
		Inflation:             0.08,
		PolicyRate:            0.07,
		Unemployment:          0.10,
		StabilityIndex:        0.40,
	}
	prof := modern.BuildCharacterProfile(in)
	if prof.AxAmb != 1 || prof.AxRisk != 1 || prof.AxDil != 1 || prof.AxCur != 1 || prof.AxEmp != -1 || prof.AxSoc != -1 || !prof.IsLoyal {
		t.Fatalf("unexpected trait axis signs: %+v", prof)
	}
	if math.Abs(prof.RunwayMonths-6.0) > 1e-6 {
		t.Fatalf("expected 6.0m runway, got %.2f", prof.RunwayMonths)
	}
	if prof.ReserveTargetUSD <= 0 || prof.ExcessLiquidityUSD <= 0 {
		t.Fatalf("expected positive reserve target & excess liquidity, got target=%d excess=%d", prof.ReserveTargetUSD, prof.ExcessLiquidityUSD)
	}
	if ov := modern.OverloadPenalty(prof, 40); ov <= 0 {
		t.Fatalf("expected positive overload penalty for 70+40 > %d, got %.4f", prof.BWCapEffective, ov)
	}
	if modern.OverloadPenalty(prof, 10) != 0 {
		t.Fatal("expected zero overload penalty inside cap")
	}
}

func TestScoreCandidateHardExclusionsSoftmaxAndDrivers(t *testing.T) {
	t.Parallel()

	cautProf := modern.BuildCharacterProfile(modern.CharacterProfileInput{
		Person: modern.PersonComponent{
			AgeYears:       30,
			BandwidthCap:   100,
			ComplianceRisk: 50,
			Traits:         []string{"cautious", "empathetic"},
			Autopilot:      modern.AutopilotState{Enabled: true, Preset: modern.AutopilotPresetCautious},
		},
		Health:            42,
		Stress:            78,
		LiquidCashUSD:     200_000,
		MonthlyOutflowUSD: 100_000,
		StabilityIndex:    0.40,
	})

	riskyCand := modern.DecisionCandidate{
		ID:             "risky_illegal",
		IsRiskyCapital: true,
		Outcome: modern.OutcomeVector{
			LegalHazard:     true,
			MortalityHazard: 0.05,
			HealthDelta:     -20,
			RiskExposure:    3.0,
		},
	}
	if !modern.IsHardExcludedCandidate(cautProf, riskyCand) {
		t.Fatal("expected cautious profile to hard-exclude legal/mortality hazard candidate")
	}

	ambInsolvent := modern.BuildCharacterProfile(modern.CharacterProfileInput{
		Person: modern.PersonComponent{
			AgeYears:         30,
			UnemployedMonths: 8,
			Traits:           []string{"risk_taker", "calculating"},
			Autopilot:        modern.AutopilotState{Enabled: true, Preset: modern.AutopilotPresetAmbitious},
		},
		Health:            80,
		Stress:            40,
		LiquidCashUSD:     10_000,
		MonthlyOutflowUSD: 100_000,
	})
	if modern.IsHardExcludedCandidate(ambInsolvent, riskyCand) {
		t.Fatal("expected calculating risk-taker in severe insolvency not to hard-exclude desperate option")
	}

	restCand := modern.DecisionCandidate{
		ID:                "rest",
		IsLegalCompliance: true,
		Outcome: modern.OutcomeVector{
			HealthDelta:    12,
			StressDelta:    -20,
			AffinityTraits: []string{"cautious"},
		},
	}
	pushCand := modern.DecisionCandidate{
		ID:             "push",
		IsRiskyCapital: true,
		Outcome: modern.OutcomeVector{
			NetWorthDeltaUSD:   300_000,
			MonthlyIncomeDelta: 20_000,
			StressDelta:        14,
			RiskExposure:       2.5,
			CashCostUSD:        150_000,
			ConflictTraits:     []string{"cautious"},
		},
	}
	sRest := modern.ScoreCandidate(cautProf, restCand)
	sPush := modern.ScoreCandidate(cautProf, pushCand)
	if sRest.Score <= sPush.Score {
		t.Fatalf("expected cautious stressed profile to score rest (%.2f) above push (%.2f)", sRest.Score, sPush.Score)
	}

	d1, d2 := modern.TopTwoDrivers(sRest.Drivers)
	if d1.Key == "" || d2.Key == "" || d1.Key == d2.Key {
		t.Fatalf("expected 2 distinct top drivers, got %q and %q", d1.Key, d2.Key)
	}

	// Verify order independence & determinism of SelectSoftmax.
	rngA := kernel.SplitRNG(777, "autopilot:test", 1, 12)
	rngB := kernel.SplitRNG(777, "autopilot:test", 1, 12)
	pickA, okA := modern.SelectSoftmax(rngA, []modern.ScoredCandidate{sRest, sPush}, cautProf.Tau)
	pickB, okB := modern.SelectSoftmax(rngB, []modern.ScoredCandidate{sPush, sRest}, cautProf.Tau)
	if !okA || !okB || pickA.Candidate.ID != pickB.Candidate.ID {
		t.Fatalf("SelectSoftmax not deterministic across input orderings: %v vs %v", pickA.Candidate.ID, pickB.Candidate.ID)
	}

	// Margin pruning removes dominated candidates (< uMax - 6*tau).
	veryWeak := sPush
	veryWeak.Candidate.ID = "aaaa_dominated"
	veryWeak.Score = sRest.Score - 50.0
	rngC := kernel.SplitRNG(777, "autopilot:prune", 1, 12)
	for i := 0; i < 20; i++ {
		picked, ok := modern.SelectSoftmax(rngC, []modern.ScoredCandidate{veryWeak, sRest}, 0.25)
		if !ok || picked.Candidate.ID != sRest.Candidate.ID {
			t.Fatalf("dominated candidate should never be selected, got %q", picked.Candidate.ID)
		}
	}

	// Empty contributors fall back cleanly to distinct balanced_baseline & situational_fit.
	f1, f2 := modern.TopTwoDrivers(nil)
	if f1.Key != "modern.autopilot.driver.balanced_baseline" || f2.Key != "modern.autopilot.driver.situational_fit" {
		t.Fatalf("unexpected fallback drivers: %+v, %+v", f1, f2)
	}
}
