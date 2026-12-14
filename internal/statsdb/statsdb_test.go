package statsdb_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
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

func TestSampleFamilyWealth5TierAndTrustIncidence(t *testing.T) {
	t.Parallel()

	if math.Abs(statsdb.DeriveWealthParetoAlpha("USA", 0.85)-1.50) > 1e-9 ||
		math.Abs(statsdb.DeriveWealthParetoAlpha("jpn", 0.65)-1.95) > 1e-9 {
		t.Fatal("expected exact Vermeulen Pareto alpha anchors for USA/JPN")
	}
	if got := statsdb.DeriveWealthParetoAlpha("XXX", 0.70); got < 1.25 || got > 2.35 {
		t.Fatalf("fallback Pareto alpha out of range: %v", got)
	}

	usIn := statsdb.FamilyWealthInput{ISO3: "USA", MedianMonthlyWage: 680_000, GDPPerCapitaUSD: 82_000, WealthGini: 0.85, ChildLabourRate: 0.005}
	ngIn := statsdb.FamilyWealthInput{ISO3: "NGA", MedianMonthlyWage: 45_000, GDPPerCapitaUSD: 2_100, WealthGini: 0.82, ChildLabourRate: 0.310}
	cdIn := statsdb.FamilyWealthInput{ISO3: "COD", MedianMonthlyWage: 18_000, GDPPerCapitaUSD: 740, WealthGini: 0.76, ChildLabourRate: 0.317}

	for name, in := range map[string]statsdb.FamilyWealthInput{"USA": usIn, "NGA": ngIn, "COD": cdIn} {
		probs := statsdb.FamilyWealthClassProbs(in)
		sum := probs[0] + probs[1] + probs[2] + probs[3] + probs[4]
		if math.Abs(sum-1.0) > 1e-9 {
			t.Fatalf("%s probabilities did not sum to 1.0: %.12f (%v)", name, sum, probs)
		}
	}
	usP := statsdb.FamilyWealthClassProbs(usIn)
	ngP := statsdb.FamilyWealthClassProbs(ngIn)
	cdP := statsdb.FamilyWealthClassProbs(cdIn)
	if usP[0] >= ngP[0] || ngP[0] >= cdP[0] {
		t.Fatalf("expected extreme_poverty ordering USA < NGA < COD, got %.3f, %.3f, %.3f", usP[0], ngP[0], cdP[0])
	}

	rng1 := kernel.NewRNGFromSeed(202610)
	rng2 := kernel.NewRNGFromSeed(202610)
	trustCount := 0
	const trials = 4000
	for i := 0; i < trials; i++ {
		s1 := statsdb.SampleFamilyWealth(rng1, usIn)
		s2 := statsdb.SampleFamilyWealth(rng2, usIn)
		if s1 != s2 {
			t.Fatalf("non-deterministic sample at trial %d", i)
		}
		if s1.CombinedNW <= 0 {
			t.Fatalf("expected positive household net worth, got %+v", s1)
		}
		if s1.HasTrustFund {
			trustCount++
			if s1.TrustPrincipal <= 0 || s1.TrustPrincipal > s1.CombinedNW/4+1 {
				t.Fatalf("invalid trust principal carve-out: %+v", s1)
			}
		}
	}
	trustRate := float64(trustCount) / float64(trials)
	if trustRate < 0.008 || trustRate > 0.035 {
		t.Fatalf("expected realistic US trust incidence ~1.8%%, got %.3f%% (%d/%d)", trustRate*100, trustCount, trials)
	}

	if !statsdb.IsValidFamilyWealthClass("ultra_wealthy") || statsdb.IsValidFamilyWealthClass("bogus") {
		t.Fatal("unexpected IsValidFamilyWealthClass behavior")
	}
	if got := statsdb.InferFamilyWealthClassFromCash(50_000_000, 1_000_000); got != statsdb.FamilyWealthUltraWealthy {
		t.Fatalf("expected 50x annual wage to infer ultra_wealthy, got %q", got)
	}
	if statsdb.LegacyWealthTierForClass(statsdb.FamilyWealthExtremePoverty) != statsdb.WealthTierBottom ||
		statsdb.LegacyWealthTierForClass(statsdb.FamilyWealthAffluent) != statsdb.WealthTierTop ||
		statsdb.LegacyWealthTierForClass(statsdb.FamilyWealthMiddleClass) != statsdb.WealthTierMiddle {
		t.Fatal("unexpected LegacyWealthTierForClass mapping")
	}
}
