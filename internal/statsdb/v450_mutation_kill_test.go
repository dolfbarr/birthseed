package statsdb

import (
	"math"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450MutationKillsStatsdbBoundaries(t *testing.T) {
	// Mutates global heritage/names registries; must not run in parallel with readers.

	// 1. Kills alias.go:106 (< -> <= on u < t.prob[col]).
	// Build a 2-element table with weights [0, 1] -> Wait: NewAliasTable requires positive weights,
	// so use weights [1, 1000] where prob[0] = 2 (out of total=1001) and check exact deterministic draw sequence.
	at, err := NewAliasTable([]uint64{1, 3})
	if err != nil {
		t.Fatalf("NewAliasTable: %v", err)
	}
	rng := kernel.NewRNG(777, 1)
	counts := [2]int{}
	for i := 0; i < 4000; i++ {
		counts[at.Sample(rng)]++
	}
	// Exact probability of index 0 is 1/4 = 0.25 (total=4, prob[0]=2, u in {0,1,2,3}).
	// If u < prob[col] mutates to u <= prob[col], col=0 returns 0 for u in {0,1,2} (3/4 instead of 2/4),
	// shifting P(0) from 0.25 to 0.375 (>10 sigma!).
	ratio0 := float64(counts[0]) / 4000.0
	if math.Abs(ratio0-0.25) > 0.04 {
		t.Fatalf("AliasTable([1,3]) empirical P(0) = %.4f, want ~0.2500", ratio0)
	}

	// 2. Kills heritage.go:128,132 (&& -> || in SampleBirthEthnicity city/country check)
	// and heritage.go:147 (|| -> && in SampleNonMixedBirthEthnicity excludeID filter).
	origHer := heritageRegistry.Load()
	t.Cleanup(func() { heritageRegistry.Store(origHer) })
	SetHeritageData(&HeritageTableData{
		Ethnicities: []EthnicitySpec{
			{ID: "eth_a", LabelEN: "A"},
			{ID: "eth_b", LabelEN: "B"},
		},
		CountryWeights: map[string][]EthnicityWeight{
			"TST": {{EthnicityID: "eth_a", WeightBPS: 5000}, {EthnicityID: "eth_b", WeightBPS: 5000}},
		},
		CityOverrides: map[string][]EthnicityWeight{
			"city_empty": {},
		},
	})
	hRNG := kernel.NewRNG(99, 1)
	gotEth := SampleBirthEthnicity("TST", "city_empty", false, hRNG)
	if gotEth != "eth_a" && gotEth != "eth_b" {
		t.Fatalf("SampleBirthEthnicity fallback from empty city override = %q, want eth_a/eth_b", gotEth)
	}
	gotNonMixed := SampleNonMixedBirthEthnicity("TST", "city_empty", "eth_a", hRNG)
	if gotNonMixed != "eth_b" {
		t.Fatalf("SampleNonMixedBirthEthnicity excluding eth_a = %q, want eth_b", gotNonMixed)
	}

	// 3. Kills patronymic.go:23 (remove ! on !unicode.IsUpper(r)) and patronymic.go:47 (&& -> || in patCapEnvelope.apply).
	envMixed := capturePatEnvelope("Ivan")
	if envMixed.allUpper || !envMixed.title {
		t.Fatalf("capturePatEnvelope(\"Ivan\") = %+v, want {allUpper:false, title:true}", envMixed)
	}
	if got := envMixed.apply("иванович"); got != "Иванович" {
		t.Fatalf("title.apply(\"иванович\") = %q, want %q", got, "Иванович")
	}
	envLower := capturePatEnvelope("ivan")
	if got := envLower.apply("иванович"); got != "иванович" {
		t.Fatalf("lower.apply(\"иванович\") = %q, want %q", got, "иванович")
	}

	// 4. Kills samplers.go:171 (/ -> * in invNormalCDF central region).
	// Phi^-1(0.841344746) == 1.0000 (within 1e-4); if / -> *, magnitude explodes!
	z84 := invNormalCDF(0.841344746)
	if math.Abs(z84-1.0) > 1e-3 {
		t.Fatalf("invNormalCDF(0.841344746) = %.6f, want ~1.0000", z84)
	}
	z01 := invNormalCDF(0.01)
	if math.Abs(z01-(-2.326348)) > 1e-3 {
		t.Fatalf("invNormalCDF(0.01) = %.6f, want ~-2.3263", z01)
	}

	// 5. Kills samplers.go:290 (- -> + on rem := 1.0 - pExt - pAff - pUltra in FamilyWealthClassProbs).
	probs := FamilyWealthClassProbs(FamilyWealthInput{
		ISO3: "USA", GDPPerCapitaUSD: 70000, WealthGini: 0.80, ChildLabourRate: 0.0,
	})
	sumP := probs[0] + probs[1] + probs[2] + probs[3] + probs[4]
	if math.Abs(sumP-1.0) > 1e-6 {
		t.Fatalf("FamilyWealthClassProbs sum = %.6f, want 1.0", sumP)
	}

	// 6. Kills samplers.go:360 (* -> / on 0.48*math.Exp(0.55*z) or similar in SampleFamilyWealthForClass)
	// and samplers.go:417 (== -> != on out.Class == FamilyWealthUltraWealthy for TrustUnlockAge distribution).
	inRich := FamilyWealthInput{
		ISO3: "USA", GDPPerCapitaUSD: 70000, WealthGini: 0.80, AnnualWage: 6_000_000,
	}
	wRNG := kernel.NewRNG(12345, 1)
	var workSum float64
	for i := 0; i < 100; i++ {
		s := SampleFamilyWealthForClass(wRNG, FamilyWealthWorkingClass, inRich)
		workSum += float64(s.CombinedNW) / float64(inRich.AnnualWage)
	}
	workAvgMult := workSum / 100.0
	if workAvgMult < 0.25 || workAvgMult > 0.90 {
		t.Fatalf("WorkingClass avg NW/annualWage = %.3f, want in [0.25, 0.90]", workAvgMult)
	}
	var ultraAge25, affAge25, ultraTrusts, affTrusts int
	for i := 0; i < 400; i++ {
		su := SampleFamilyWealthForClass(wRNG, FamilyWealthUltraWealthy, inRich)
		if su.HasTrustFund {
			ultraTrusts++
			if su.TrustUnlockAge == 25 {
				ultraAge25++
			}
		}
		sa := SampleFamilyWealthForClass(wRNG, FamilyWealthAffluent, inRich)
		if sa.HasTrustFund {
			affTrusts++
			if sa.TrustUnlockAge == 25 {
				affAge25++
			}
		}
	}
	// For UltraWealthy, P(unlock=25) = 0.50; for Affluent, P(unlock=25) = 0.30.
	if ultraTrusts < 100 || float64(ultraAge25)/float64(ultraTrusts) < 0.40 {
		t.Fatalf("UltraWealthy TrustUnlockAge==25 share = %d/%d, expected ~50%%", ultraAge25, ultraTrusts)
	}

	// 7. Kills world_tables_registry.go:144,189,247,282,324.
	origNames := namesRegistry.Load()
	t.Cleanup(func() { namesRegistry.Store(origNames) })
	SetNamesData(&NamesTableData{
		CulturePools: map[string]CulturePool{
			"p1": {
				First: []BiName{
					{EN: "M1", RU: "М1", W: []uint64{0, 10, 10, 10}},
					{EN: "F1", RU: "Ж1", W: []uint64{10, 10, 10, 10}},
				},
				Last: []BiName{{EN: "L1", RU: "Ф1", Wt: 0}},
			},
		},
		SubcommunityRoutes: []SubcommunityRoute{
			{ID: "r_low", Priority: 1, ISO3: "USA"},
			{ID: "r_high", Priority: 10, ISO3: "USA"},
		},
	})
	if !HasNamesData() {
		t.Fatalf("HasNamesData() = false after SetNamesData")
	}
	snap := namesRegistry.Load()
	if snap.routes[0].ID != "r_high" {
		t.Fatalf("SubcommunityRoutes sort order: first=%q, want r_high", snap.routes[0].ID)
	}
	if snap.pools["p1"].first[0].w[0] != 1 {
		t.Fatalf("zero first-name era weight must normalize to 1, got %d", snap.pools["p1"].first[0].w[0])
	}
	if !HasHeritageData() {
		t.Fatalf("HasHeritageData() = false while heritage data loaded")
	}
}
