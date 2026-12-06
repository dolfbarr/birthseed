package modern_test

import (
	"math"
	"testing"

	"worldline/internal/domain/modern"
)

func TestAnnualToTickHazardAndComputeLogOdds(t *testing.T) {
	t.Parallel()

	if got := modern.AnnualToTickHazard(0, 12); got != 0 {
		t.Fatalf("expected 0 hazard for pAnnual=0, got %v", got)
	}
	if got := modern.AnnualToTickHazard(0.5, 0); got != 0 {
		t.Fatalf("expected 0 hazard for ticksPerYear=0, got %v", got)
	}
	if got := modern.AnnualToTickHazard(math.NaN(), 12); got != 0 {
		t.Fatalf("expected 0 hazard for NaN pAnnual, got %v", got)
	}
	if got := modern.AnnualToTickHazard(1.2, 12); got != 1.0 {
		t.Fatalf("expected 1.0 hazard for pAnnual>=1, got %v", got)
	}

	pTick := modern.AnnualToTickHazard(0.12, 12)
	compounded := 1.0 - math.Pow(1.0-pTick, 12)
	if math.Abs(compounded-0.12) > 1e-9 {
		t.Fatalf("compounded monthly hazard mismatch: got %v want 0.12", compounded)
	}

	res := modern.ComputeLogOdds(0.10, []modern.LogOddsFactor{
		{LabelKey: "health.factor.age", LogOddsDelta: 0.70},
		{LabelKey: "health.factor.exercise", LogOddsDelta: -0.30},
		{LabelKey: "ignored.nan", LogOddsDelta: math.NaN()},
		{LabelKey: "ignored.inf", LogOddsDelta: math.Inf(1)},
	}, 0.01, 0.90)
	probFast := modern.ComputeLogOddsProb(0.10, []modern.LogOddsFactor{
		{LabelKey: "health.factor.age", LogOddsDelta: 0.70},
		{LabelKey: "health.factor.exercise", LogOddsDelta: -0.30},
		{LabelKey: "ignored.nan", LogOddsDelta: math.NaN()},
		{LabelKey: "ignored.inf", LogOddsDelta: math.Inf(1)},
	}, 0.01, 0.90)
	if math.Abs(probFast-res.FinalOdds) > 1e-12 {
		t.Fatalf("ComputeLogOddsProb mismatch: fast=%v full=%v", probFast, res.FinalOdds)
	}
	if res.FinalOdds <= 0.10 || res.FinalOdds >= 0.90 {
		t.Fatalf("unexpected FinalOdds: %+v", res)
	}
	if len(res.Factors) != 2 {
		t.Fatalf("expected 2 valid factor contributions, got %+v", res.Factors)
	}
	if res.Factors[0].Delta <= 0 || res.Factors[1].Delta >= 0 {
		t.Fatalf("unexpected signed marginal factor deltas: %+v", res.Factors)
	}

	// Verify extreme bounds clamping & min/max correction.
	clampedHi := modern.ComputeLogOdds(0.90, []modern.LogOddsFactor{{LabelKey: "hi", LogOddsDelta: 50}}, -1, 0.85)
	if math.Abs(clampedHi.FinalOdds-0.85) > 1e-9 {
		t.Fatalf("expected clamped upper bound 0.85, got %v", clampedHi.FinalOdds)
	}
	clampedLo := modern.ComputeLogOdds(0.10, []modern.LogOddsFactor{{LabelKey: "lo", LogOddsDelta: -50}}, 0.05, 0.02)
	if math.Abs(clampedLo.FinalOdds-0.05) > 1e-9 {
		t.Fatalf("expected min/max swap clamp 0.05, got %v", clampedLo.FinalOdds)
	}
}
