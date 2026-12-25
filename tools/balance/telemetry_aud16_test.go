package main

import (
	"math"
	"strings"
	"testing"
)

func TestAUD16StrategyEntropyReport(t *testing.T) {
	t.Parallel()

	balanced := ComputeStrategyEntropy([]StrategyOutcomeSample{
		{StrategyID: "steady_climber", Score: 120},
		{StrategyID: "grinder", Score: 115},
		{StrategyID: "risk_founder", Score: 130},
		{StrategyID: "global_expat", Score: 125},
		{StrategyID: "passive_index", Score: 110},
	})
	if balanced.Degenerate {
		t.Fatalf("expected balanced strategies to be non-degenerate: %+v", balanced)
	}
	if balanced.NormalizedEntropy < 0.95 {
		t.Fatalf("expected high normalized entropy >= 0.95, got %.3f", balanced.NormalizedEntropy)
	}

	collapsed := ComputeStrategyEntropy([]StrategyOutcomeSample{
		{StrategyID: "exploit_loop", Score: 950},
		{StrategyID: "steady_climber", Score: 25},
		{StrategyID: "passive_index", Score: 25},
	})
	if !collapsed.Degenerate || collapsed.DominantStrategy != "exploit_loop" {
		t.Fatalf("expected dominant exploit loop to be flagged degenerate: %+v", collapsed)
	}
}

func TestAUD16CohortFlowAccountingAndSCFQuantiles(t *testing.T) {
	t.Parallel()

	samples := make([]CohortFlowSample, 0, 100)
	for i := 1; i <= 100; i++ {
		wealth := float64(i) * 10_000
		if i >= 90 {
			wealth *= 8
		}
		if i == 100 {
			wealth *= 5
		}
		samples = append(samples, CohortFlowSample{
			Seed:                 uint64(i),
			TotalInflowsUSD:      1_000_000,
			TotalOutflowsUSD:     750_000,
			TerminalNetWorthUSD:  250_000,
			PeakNetWorthUSD:      wealth,
			ConservationResidual: 0,
			Bankrupt:             i <= 4,
		})
	}
	rep := ComputeCohortFlowAccounting(samples)
	if !rep.ConservationClean {
		t.Fatalf("expected clean conservation, maxErr=%v", rep.MaxConservationError)
	}
	if math.Abs(rep.BankruptcyRatePct-4.0) > 1e-6 {
		t.Fatalf("expected 4%% bankruptcy rate, got %.2f%%", rep.BankruptcyRatePct)
	}
	if rep.P90ToP50Ratio < 5.0 || rep.P99ToP50Ratio <= rep.P90ToP50Ratio {
		t.Fatalf("unexpected SCF ratios: p90/p50=%.2f p99/p50=%.2f", rep.P90ToP50Ratio, rep.P99ToP50Ratio)
	}
}

func TestAUD16LifeStagePacingAndShockRecovery(t *testing.T) {
	t.Parallel()

	var obs []StageObservation
	// Healthy youth & early career pacing (~1 beat every 6 ticks), drought in midlife (0 beats in 48 ticks).
	for i := 0; i < 48; i++ {
		beats := 0
		inter := 0
		if i%6 == 0 {
			beats = 1
			inter = 1
		}
		obs = append(obs, StageObservation{AgeYears: 10, NarrativeBeats: beats, InteractiveChoices: inter, Opportunities: 1})
		obs = append(obs, StageObservation{AgeYears: 24, NarrativeBeats: beats, InteractiveChoices: inter, Opportunities: 2})
		obs = append(obs, StageObservation{AgeYears: 42, NarrativeBeats: 0, InteractiveChoices: 0, Opportunities: 0})
	}
	pacing := ComputeLifeStagePacingTelemetry(obs)
	if pacing.Buckets[StageYouth].DroughtFlagged || pacing.Buckets[StageEarlyCareer].DroughtFlagged {
		t.Fatalf("expected healthy youth/early-career stages not to flag drought: %+v", pacing.Buckets)
	}
	if !pacing.Buckets[StageMidlife].DroughtFlagged {
		t.Fatalf("expected zero-beat midlife stage to flag drought: %+v", pacing.Buckets[StageMidlife])
	}

	shocks := ComputeShockRecoveryMetrics([]ShockRecoveryEvent{
		{Kind: "layoff", ShockTick: 100, Recovered: true, RecoveryMonths: 8, DrawdownFraction: 0.18},
		{Kind: "layoff", ShockTick: 140, Recovered: true, RecoveryMonths: 14, DrawdownFraction: 0.25},
		{Kind: "medical_crisis", ShockTick: 200, Recovered: false, RecoveryMonths: 0, DrawdownFraction: 0.45},
		{Kind: "market_crash", ShockTick: 240, Recovered: true, RecoveryMonths: 18, DrawdownFraction: 0.32},
	})
	if shocks.TotalShocks != 4 || shocks.RecoveredCount != 3 || math.Abs(shocks.RecoveryRatePct-75.0) > 1e-6 {
		t.Fatalf("unexpected shock recovery counts: %+v", shocks)
	}
	if shocks.MedianRecoveryMos != 14.0 {
		t.Fatalf("expected median recovery 14.0m, got %.2f", shocks.MedianRecoveryMos)
	}

	md := FormatAUD16TelemetryMarkdown(
		ComputeStrategyEntropy([]StrategyOutcomeSample{{StrategyID: "a", Score: 1}, {StrategyID: "b", Score: 1}}),
		ComputeCohortFlowAccounting([]CohortFlowSample{{Seed: 1, TotalInflowsUSD: 100, TerminalNetWorthUSD: 20, PeakNetWorthUSD: 50}}),
		pacing,
		shocks,
	)
	if !strings.Contains(md, "AUD-16 Industry Balance") || !strings.Contains(md, "Strategy Entropy") {
		t.Fatalf("unexpected markdown output:\n%s", md)
	}
}
