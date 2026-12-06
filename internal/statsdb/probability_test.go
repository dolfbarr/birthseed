package statsdb_test

import (
	"math"
	"testing"

	"worldline/internal/statsdb"
)

func TestProbabilityWrappers(t *testing.T) {
	t.Parallel()

	p := statsdb.AnnualToTickHazard(0.24, 12)
	if p <= 0 || p >= 0.24 {
		t.Fatalf("unexpected monthly tick hazard: %v", p)
	}
	res := statsdb.ComputeLogOdds(0.05, []statsdb.LogOddsFactor{
		{LabelKey: "smoke", LogOddsDelta: 0.65},
	}, 0.001, 0.80)
	fast := statsdb.ComputeLogOddsProb(0.05, []statsdb.LogOddsFactor{
		{LabelKey: "smoke", LogOddsDelta: 0.65},
	}, 0.001, 0.80)
	if res.FinalOdds <= 0.05 || len(res.Factors) != 1 || math.Abs(res.BaseRate-0.05) > 1e-9 || math.Abs(fast-res.FinalOdds) > 1e-12 {
		t.Fatalf("unexpected ComputeLogOdds result: %+v fast=%v", res, fast)
	}
}
