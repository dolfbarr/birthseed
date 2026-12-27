package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/storage"
	"birthseed/packs"
)

func TestV450BalanceTelemetryAndQuantileEdgeCases(t *testing.T) {
	t.Parallel()

	// 1. ComputeStrategyEntropy empty, empty-ID, zero-sum, and single-strategy branches.
	if rep := ComputeStrategyEntropy(nil); !rep.Degenerate || rep.Strategies != 0 {
		t.Fatalf("empty strategy entropy should be degenerate: %+v", rep)
	}
	if rep := ComputeStrategyEntropy([]StrategyOutcomeSample{
		{StrategyID: "", Score: 10},
		{StrategyID: "zero", Score: -5},
	}); !rep.Degenerate || rep.Strategies != 1 {
		t.Fatalf("zero-sum strategy entropy should be degenerate: %+v", rep)
	}
	if rep := ComputeStrategyEntropy([]StrategyOutcomeSample{{StrategyID: "solo", Score: 100}}); rep.Degenerate || rep.NormalizedEntropy != 1.0 {
		t.Fatalf("single positive strategy should have NormalizedEntropy=1.0 and Degenerate=false: %+v", rep)
	}

	// 2. ComputeCohortFlowAccounting empty & conservation-dirty + bankrupt sample.
	if cf := ComputeCohortFlowAccounting(nil); cf.SampleSize != 0 || !cf.ConservationClean {
		t.Fatalf("empty cohort flow unexpected: %+v", cf)
	}
	cf := ComputeCohortFlowAccounting([]CohortFlowSample{
		{Seed: 1, TotalInflowsUSD: 100_000, TotalOutflowsUSD: 90_000, TerminalNetWorthUSD: 10_000, PeakNetWorthUSD: 25_000, ConservationResidual: 0.05, Bankrupt: true},
		{Seed: 2, TotalInflowsUSD: 200_000, TotalOutflowsUSD: 100_000, TerminalNetWorthUSD: 100_000, PeakNetWorthUSD: 150_000, ConservationResidual: -0.25, Bankrupt: false},
	})
	if cf.ConservationClean || cf.MaxConservationError < 0.24 || cf.BankruptcyRatePct != 50.0 {
		t.Fatalf("unexpected dirty cohort flow summary: %+v", cf)
	}

	// 3. LifeStageForAge all 5 buckets explicitly verified.
	if LifeStageForAge(3) != StageEarlyChildhood ||
		LifeStageForAge(12) != StageYouth ||
		LifeStageForAge(25) != StageEarlyCareer ||
		LifeStageForAge(45) != StageMidlife ||
		LifeStageForAge(70) != StageSenior {
		t.Fatal("LifeStageForAge returned unexpected stage bucket")
	}

	// 4. ComputeShockRecoveryMetrics empty + unknown kind fallback.
	if sm := ComputeShockRecoveryMetrics(nil); sm.TotalShocks != 0 {
		t.Fatalf("expected 0 shocks for empty slice: %+v", sm)
	}
	sm := ComputeShockRecoveryMetrics([]ShockRecoveryEvent{
		{Kind: "", ShockTick: 10, Recovered: true, RecoveryMonths: 6, DrawdownFraction: 0.3},
	})
	if sm.ByKindRecoveryRate["unknown"] != 100.0 || sm.MedianRecoveryMos != 6 {
		t.Fatalf("expected unknown kind fallback 100%% recovery, got %+v", sm)
	}

	// 5. quantileSorted boundary clamping (empty, q<=0, q>=1, exact index, interpolated).
	if quantileSorted(nil, 0.5) != 0 {
		t.Fatal("quantileSorted(nil) must be 0")
	}
	vals := []float64{10, 20, 40}
	if quantileSorted(vals, 0) != 10 || quantileSorted(vals, -0.2) != 10 {
		t.Fatal("quantileSorted(q<=0) must return min")
	}
	if quantileSorted(vals, 1) != 40 || quantileSorted(vals, 1.5) != 40 {
		t.Fatal("quantileSorted(q>=1) must return max")
	}
	if quantileSorted(vals, 0.5) != 20 {
		t.Fatalf("quantileSorted(0.5) = %v, want 20", quantileSorted(vals, 0.5))
	}

	// 6. quantiles105090 single-element slice.
	if p10, p50, p90 := quantiles105090([]float64{77.5}); p10 != 77.5 || p50 != 77.5 || p90 != 77.5 {
		t.Fatalf("quantiles105090(single) = (%v,%v,%v), want all 77.5", p10, p50, p90)
	}
}

func TestV450BalanceStrictEvaluatorsAggregatorsAndHelpers(t *testing.T) {
	t.Parallel()

	// 1. Empty and error-counting aggregator paths across MC runner, autopilot, and stratified suites.
	if s := aggregateArchetypeSummary(ArchBalanced, nil); s.Seeds != 0 {
		t.Fatalf("expected 0 seeds on empty archetype runs: %+v", s)
	}
	archSum := aggregateArchetypeSummary(ArchBalanced, []ArchetypeRunResult{
		{LifespanYears: 70, PeakNWUSD: 100_000, EverBurnout: true, EverBankrupt: true, ConservationFailed: true, NaNDetected: true},
	})
	if archSum.ConservationErrors != 1 || archSum.NaNOrPanicErrors != 1 || archSum.BurnoutPct != 100 {
		t.Fatalf("unexpected archetype error counts: %+v", archSum)
	}

	if s := aggregateAutopilotPresetSummary(modern.AutopilotPresetBalanced, nil); s.Seeds != 0 {
		t.Fatalf("expected 0 seeds on empty autopilot runs: %+v", s)
	}
	apAgg := aggregateAutopilotPresetSummary(modern.AutopilotPresetAmbitious, []AutopilotRunResult{
		{LifespanYears: 75, PeakNWUSD: 500_000, EverBurnout: true, EverBankrupt: true, HasDegree: true, StartedBusiness: true, ConservationFailed: true, NaNDetected: true},
	})
	if apAgg.ConservationErrors != 1 || apAgg.NaNOrPanicErrors != 1 || apAgg.DegreePct != 100 || apAgg.BusinessPct != 100 {
		t.Fatalf("unexpected autopilot error counts: %+v", apAgg)
	}

	if s := aggregateStratifiedTierSummary(IncomeTierHigh, nil); s.Seeds != 0 {
		t.Fatalf("expected 0 seeds on empty stratified runs: %+v", s)
	}
	stAgg := aggregateStratifiedTierSummary(IncomeTierHigh, []StratifiedRunResult{
		{ISO3: "DEU", LifespanYears: 80, PeakNWUSD: 400_000, Burnout: true, Bankrupt: true, ConservationFailed: true, NaNDetected: true},
	})
	if stAgg.ConservationErrors != 1 || stAgg.NaNOrPanicErrors != 1 || stAgg.CountriesSampled != 1 {
		t.Fatalf("unexpected stratified error counts: %+v", stAgg)
	}

	// 2. EvaluateMonteCarloStrict catches every configured violation (missing archetypes, ceilings, mortality, grinder/hedonist).
	badMC := MonteCarloSummary{
		ConservationErrors: 1,
		NaNOrPanicErrors:   2,
		Archetypes: map[ArchetypeID]ArchetypeSummary{
			ArchAdversarialExpl: {Seeds: 10, PeakNWP90USD: 200_000_000, LifespanP90: 99.5},
			ArchBalanced:        {Seeds: 10, LifespanP50: 40.0},
			ArchGrinder:         {Seeds: 10, BurnoutPct: 10.0},
			ArchHedonist:        {Seeds: 10, BurnoutPct: 50.0},
			ArchDisadvantaged:   {Seeds: 10, LifespanP50: 30.0},
			ArchOptimizerBot:    {Seeds: 10, PeakNWP90USD: 600_000_000, LifespanP90: 99.5},
		},
	}
	mcViol := EvaluateMonteCarloStrict(badMC)
	if len(mcViol) < 8 {
		t.Fatalf("expected >=8 strict MC violations, got %d: %v", len(mcViol), mcViol)
	}
	emptyMCViol := EvaluateMonteCarloStrict(MonteCarloSummary{Archetypes: map[ArchetypeID]ArchetypeSummary{}})
	if len(emptyMCViol) < 4 {
		t.Fatalf("expected missing archetype violations, got %v", emptyMCViol)
	}

	// 3. EvaluateAutopilotStrict catches missing presets, high-seed burnout/bankruptcy/business/identical-distribution violations.
	badAP := AutopilotMCSummary{
		Config:             MonteCarloConfig{Seeds: 25, Workers: 2},
		ConservationErrors: 1,
		NaNOrPanicErrors:   1,
		Presets: map[modern.AutopilotPreset]AutopilotPresetSummary{
			modern.AutopilotPresetBalanced:    {Seeds: 25, LifespanP50: 40, LifespanP90: 108, BurnoutPct: 80},
			modern.AutopilotPresetCautious:    {Seeds: 25, LifespanP50: 75, LifespanP90: 90, BurnoutPct: 60, BusinessPct: 20, MaxRungP50: 4, PeakNWP50USD: 100_000, DegreePct: 50},
			modern.AutopilotPresetAmbitious:   {Seeds: 25, LifespanP50: 75, LifespanP90: 90, BurnoutPct: 50, BusinessPct: 5, MaxRungP50: 3, PeakNWP50USD: 100_000, DegreePct: 50},
			modern.AutopilotPresetPersonality: {Seeds: 25, LifespanP50: 75, LifespanP90: 90, BurnoutPct: 60},
			modern.AutopilotPresetUnderworld:  {Seeds: 25, LifespanP50: 75, LifespanP90: 90, BurnoutPct: 60, BankruptcyPct: 40, MaxRungP50: 4, PeakNWP50USD: 100_000},
		},
	}
	apViol := EvaluateAutopilotStrict(badAP)
	if len(apViol) < 10 {
		t.Fatalf("expected >=10 autopilot strict violations, got %d: %v", len(apViol), apViol)
	}
	// Identical cautious vs ambitious & underworld vs cautious check.
	sameDist := AutopilotPresetSummary{Seeds: 25, LifespanP50: 75, LifespanP90: 90, BurnoutPct: 20, BusinessPct: 15, MaxRungP50: 3, PeakNWP50USD: 250_000, DegreePct: 60}
	identAP := AutopilotMCSummary{
		Config: MonteCarloConfig{Seeds: 25},
		Presets: map[modern.AutopilotPreset]AutopilotPresetSummary{
			modern.AutopilotPresetBalanced:    sameDist,
			modern.AutopilotPresetCautious:    sameDist,
			modern.AutopilotPresetAmbitious:   sameDist,
			modern.AutopilotPresetPersonality: sameDist,
			modern.AutopilotPresetUnderworld:  sameDist,
		},
	}
	identViol := EvaluateAutopilotStrict(identAP)
	joinedIdent := strings.Join(identViol, "\n")
	if !strings.Contains(joinedIdent, "cautious and ambitious presets produced identical distributions") ||
		!strings.Contains(joinedIdent, "underworld and cautious presets produced identical distributions") {
		t.Fatalf("expected identical-distribution violations, got:\n%s", joinedIdent)
	}

	// 4. Helper functions in main.go & empirical_ci.go.
	bundle, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	if cityMedianUSD(bundle, "modern:city:nonexistent") != 0 {
		t.Fatal("cityMedianUSD(nonexistent) must be 0")
	}
	if toUSD(10_000, 0) != 100.0 {
		t.Fatalf("toUSD(10000, 0) = %v, want 100", toUSD(10_000, 0))
	}
	if roundUpAxis(123, 0) != 123 {
		t.Fatalf("roundUpAxis(123, 0) = %d, want 123", roundUpAxis(123, 0))
	}
	if got := firstAgeReachingWithAptitude(1, nil, 999); got != "Never" {
		t.Fatalf("firstAgeReachingWithAptitude(threshold=999) = %q, want Never", got)
	}
	if _, ok := lookupCountryDefByISO(nil, "USA"); ok {
		t.Fatal("lookupCountryDefByISO(nil) must return false")
	}
	if _, ok := lookupCountryDefByISO(bundle, "ZZZ"); ok {
		t.Fatal("lookupCountryDefByISO(ZZZ) must return false")
	}
	wdMap := map[string]storage.WorldCountryRecord{
		"ZZW": {ISO3: "ZZW", PrimaryEnrollRate: 0.77, ChildLabourRate: 0.12, LayoffEPLMult: 1.4},
	}
	if p, cl := lookupSchoolCountry(nil, wdMap, "ZZW"); p != 0.77 || cl != 0.12 {
		t.Fatalf("lookupSchoolCountry(wd fallback) = (%v,%v), want (0.77,0.12)", p, cl)
	}
	if p, cl := lookupSchoolCountry(nil, wdMap, "MISSING"); p != 0.92 || cl != 0.01 {
		t.Fatalf("lookupSchoolCountry(default fallback) = (%v,%v), want (0.92,0.01)", p, cl)
	}
	if got := wdEPL(wdMap, "MISSING", 0.85); got != 0.85 {
		t.Fatalf("wdEPL(missing) = %v, want 0.85", got)
	}

	// 5. CLI run() error paths: mkdir fail, write fail on dir.
	tmp := t.TempDir()
	blocker := filepath.Join(tmp, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	dirPath := filepath.Join(tmp, "dir-out")
	if err := os.MkdirAll(dirPath, 0o750); err != nil {
		t.Fatalf("mkdir dir-out: %v", err)
	}
	var out bytes.Buffer
	if code := run([]string{"-out", filepath.Join(blocker, "sub", "balance.md")}, &out); code != 1 {
		t.Fatalf("expected exit 1 on mkdir failure, got %d (out=%s)", code, out.String())
	}
	out.Reset()
	if code := run([]string{"-out", dirPath}, &out); code != 1 {
		t.Fatalf("expected exit 1 when -out is an existing directory, got %d (out=%s)", code, out.String())
	}
}
