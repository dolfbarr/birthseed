package statsdb_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"worldline/internal/kernel"
	"worldline/internal/statsdb"
)

func TestAliasTableChiSquareAnnualBirths(t *testing.T) {
	t.Parallel()

	// Exact annual births for the 6 modern-2026 countries: USA, DEU, JPN, SGP, TUR, NGA.
	weights := []uint64{3_600_000, 700_000, 730_000, 35_000, 960_000, 7_500_000}
	tbl, err := statsdb.NewAliasTable(weights)
	if err != nil {
		t.Fatalf("NewAliasTable: %v", err)
	}
	if tbl.Len() != len(weights) || tbl.TotalWeight() != 13_525_000 {
		t.Fatalf("unexpected table metadata: len=%d total=%d", tbl.Len(), tbl.TotalWeight())
	}

	const draws = 50_000
	counts := make([]int, len(weights))
	rng := kernel.NewRNGFromSeed(2026)
	for i := 0; i < draws; i++ {
		idx := tbl.Sample(rng)
		if idx < 0 || idx >= len(weights) {
			t.Fatalf("sample out of bounds: %d", idx)
		}
		counts[idx]++
	}

	// Pearson chi-square test with df=5 (critical value at alpha=0.001 is 20.515).
	var chiSq float64
	total := float64(tbl.TotalWeight())
	for i, w := range weights {
		expected := float64(draws) * (float64(w) / total)
		diff := float64(counts[i]) - expected
		chiSq += (diff * diff) / expected
	}
	if chiSq > 20.515 {
		t.Fatalf("alias table failed chi-square fit (df=5): chiSq=%f counts=%v", chiSq, counts)
	}

	// Determinism check: identical seed produces identical sequence.
	rngA := kernel.NewRNGFromSeed(77)
	rngB := kernel.NewRNGFromSeed(77)
	for i := 0; i < 100; i++ {
		if tbl.Sample(rngA) != tbl.Sample(rngB) {
			t.Fatalf("alias table non-deterministic at draw %d", i)
		}
	}
}

func TestAliasTableValidationErrors(t *testing.T) {
	t.Parallel()

	if _, err := statsdb.NewAliasTable(nil); !errors.Is(err, statsdb.ErrEmptyWeights) {
		t.Fatalf("expected ErrEmptyWeights, got %v", err)
	}
	if _, err := statsdb.NewAliasTable([]uint64{10, 0, 5}); !errors.Is(err, statsdb.ErrInvalidWeight) {
		t.Fatalf("expected ErrInvalidWeight, got %v", err)
	}
	if _, err := statsdb.NewAliasTable([]uint64{math.MaxUint64, 1}); err == nil {
		t.Fatal("expected sum overflow error")
	}
	if _, err := statsdb.NewAliasTable([]uint64{math.MaxUint64 / 2, 1, 1}); err == nil {
		t.Fatal("expected scaled weight overflow error")
	}
}

func TestSampleStartingWageCalibrationAndBounds(t *testing.T) {
	t.Parallel()

	rng := kernel.NewRNGFromSeed(42)
	const median kernel.Amount = 500_000
	samples := make([]kernel.Amount, 4_000)
	for i := range samples {
		w := statsdb.SampleStartingWage(rng, median, 0.41)
		if w < median/4 || w > median*8 {
			t.Fatalf("wage out of [0.25x, 8x] bounds: %d", w)
		}
		samples[i] = w
	}
	slices.Sort(samples)
	empMedian := samples[len(samples)/2]
	if empMedian < 440_000 || empMedian > 560_000 {
		t.Fatalf("empirical median %d drifted too far from target %d", empMedian, median)
	}
	if got := statsdb.SampleStartingWage(rng, 0, 0.4); got != 0 {
		t.Fatalf("expected 0 wage for non-positive median, got %d", got)
	}
	// Exercise extreme Gini bounds (clamped internally).
	_ = statsdb.SampleStartingWage(rng, 100, 0.05)
	_ = statsdb.SampleStartingWage(rng, 100, 0.99)
}

func TestSampleStartingWealth3PartMixture(t *testing.T) {
	t.Parallel()

	rng := kernel.NewRNGFromSeed(99)
	const monthlyWage kernel.Amount = 400_000
	tierCounts := map[statsdb.WealthTier]int{}
	var maxSeen kernel.Amount
	for i := 0; i < 6_000; i++ {
		res := statsdb.SampleStartingWealth(rng, monthlyWage, 0.85)
		if res.Amount < 0 {
			t.Fatalf("negative starting wealth: %d", res.Amount)
		}
		tierCounts[res.Tier]++
		if res.Amount > maxSeen {
			maxSeen = res.Amount
		}
	}
	if tierCounts[statsdb.WealthTierBottom] < 1_800 || tierCounts[statsdb.WealthTierMiddle] < 2_500 || tierCounts[statsdb.WealthTierTop] < 150 {
		t.Fatalf("3-part mixture proportions distorted: %v", tierCounts)
	}
	if maxSeen < monthlyWage*24 {
		t.Fatalf("expected Pareto tail wealth > 2x annual wage, maxSeen=%d", maxSeen)
	}
	if zero := statsdb.SampleStartingWealth(rng, 0, 0.7); zero.Amount != 0 || zero.Tier != statsdb.WealthTierBottom {
		t.Fatalf("expected zero bottom tier for zero wage, got %+v", zero)
	}
}

func TestComputeOddsTransparencyAndClamping(t *testing.T) {
	t.Parallel()

	res := statsdb.ComputeOdds(0.50, []statsdb.OddsFactor{
		{LabelKey: "edu", Delta: 0.20},
		{LabelKey: "macro", Delta: -0.10},
		{LabelKey: "nan_skip", Delta: math.NaN()},
		{LabelKey: "inf_skip", Delta: math.Inf(1)},
	})
	if math.Abs(res.FinalOdds-0.60) > 1e-9 || len(res.Factors) != 2 {
		t.Fatalf("unexpected odds result: %+v", res)
	}

	hi := statsdb.ComputeOdds(0.90, []statsdb.OddsFactor{{LabelKey: "boost", Delta: 0.50}})
	if hi.FinalOdds != 0.95 {
		t.Fatalf("expected upper clamp 0.95, got %f", hi.FinalOdds)
	}
	lo := statsdb.ComputeOdds(0.10, []statsdb.OddsFactor{{LabelKey: "penalty", Delta: -0.50}})
	if lo.FinalOdds != 0.05 {
		t.Fatalf("expected lower clamp 0.05, got %f", lo.FinalOdds)
	}
}
