package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// StrategyOutcomeSample captures one evaluated strategy/archetype outcome share for Shannon entropy analysis (AUD-16).
type StrategyOutcomeSample struct {
	StrategyID string
	Score      float64 // positive score or selection weight (e.g. risk-adjusted wealth or win count)
}

// StrategyEntropyReport measures strategy diversity using Shannon entropy and Herfindahl-Hirschman Index (AUD-16).
// Degenerate meta-collapse (one exploit strategy dominating all runs) drives NormalizedEntropy below 0.55.
type StrategyEntropyReport struct {
	Strategies        int
	ShannonBits       float64
	MaxEntropyBits    float64
	NormalizedEntropy float64 // [0, 1]
	HHI               float64 // [1/K, 1]
	DominantStrategy  string
	MaxShare          float64
	Degenerate        bool
	Shares            map[string]float64
}

// ComputeStrategyEntropy computes Shannon entropy, normalized entropy, and HHI from strategy outcome scores.
func ComputeStrategyEntropy(samples []StrategyOutcomeSample) StrategyEntropyReport {
	rep := StrategyEntropyReport{
		Shares: make(map[string]float64, len(samples)),
	}
	if len(samples) == 0 {
		rep.Degenerate = true
		return rep
	}
	totals := make(map[string]float64, len(samples))
	sum := 0.0
	for _, s := range samples {
		if s.StrategyID == "" {
			continue
		}
		v := math.Max(0, s.Score)
		totals[s.StrategyID] += v
		sum += v
	}
	k := len(totals)
	rep.Strategies = k
	if k == 0 || sum <= 0 {
		rep.Degenerate = true
		return rep
	}
	rep.MaxEntropyBits = math.Log2(float64(k))
	keys := make([]string, 0, k)
	for id := range totals {
		keys = append(keys, id)
	}
	slices.Sort(keys)

	h := 0.0
	hhi := 0.0
	for _, id := range keys {
		p := totals[id] / sum
		rep.Shares[id] = p
		if p > rep.MaxShare {
			rep.MaxShare = p
			rep.DominantStrategy = id
		}
		hhi += p * p
		if p > 0 {
			h -= p * math.Log2(p)
		}
	}
	rep.ShannonBits = h
	rep.HHI = hhi
	if rep.MaxEntropyBits > 0 {
		rep.NormalizedEntropy = h / rep.MaxEntropyBits
	} else {
		rep.NormalizedEntropy = 1.0
	}
	rep.Degenerate = k > 1 && (rep.NormalizedEntropy < 0.55 || rep.MaxShare > 0.70)
	return rep
}

// CohortFlowSample captures one simulated lifecycle's stock-flow accounting summary for AUD-16.
type CohortFlowSample struct {
	Seed                 uint64
	TotalInflowsUSD      float64
	TotalOutflowsUSD     float64
	TerminalNetWorthUSD  float64
	PeakNetWorthUSD      float64
	ConservationResidual float64
	Bankrupt             bool
}

// CohortFlowAccounting aggregates cohort-level Stock-Flow Ratio (SFR), US SCF wealth-percentile ratios,
// bankruptcy incidence, and conservation residuals (AUD-16).
type CohortFlowAccounting struct {
	SampleSize           int
	TotalInflowsUSD      float64
	TotalOutflowsUSD     float64
	MeanSFR              float64 // TerminalNetWorth / max(1, TotalInflows)
	P50WealthUSD         float64
	P90WealthUSD         float64
	P99WealthUSD         float64
	P90ToP50Ratio        float64 // US SCF empirical reference ~8-15x
	P99ToP50Ratio        float64 // US SCF empirical reference ~40-100x
	BankruptcyRatePct    float64
	MaxConservationError float64
	ConservationClean    bool
}

// ComputeCohortFlowAccounting summarizes cohort stock-flow conservation and SCF wealth quantiles.
func ComputeCohortFlowAccounting(samples []CohortFlowSample) CohortFlowAccounting {
	out := CohortFlowAccounting{
		SampleSize:        len(samples),
		ConservationClean: true,
	}
	if len(samples) == 0 {
		return out
	}
	wealths := make([]float64, 0, len(samples))
	sfrSum := 0.0
	bankruptCnt := 0
	for _, s := range samples {
		out.TotalInflowsUSD += s.TotalInflowsUSD
		out.TotalOutflowsUSD += s.TotalOutflowsUSD
		denom := math.Max(1.0, s.TotalInflowsUSD)
		sfrSum += s.TerminalNetWorthUSD / denom
		wealths = append(wealths, math.Max(0, s.PeakNetWorthUSD))
		if s.Bankrupt {
			bankruptCnt++
		}
		absRes := math.Abs(s.ConservationResidual)
		if absRes > out.MaxConservationError {
			out.MaxConservationError = absRes
		}
		if absRes > 1e-6 {
			out.ConservationClean = false
		}
	}
	slices.Sort(wealths)
	out.MeanSFR = sfrSum / float64(len(samples))
	out.P50WealthUSD = quantileSorted(wealths, 0.50)
	out.P90WealthUSD = quantileSorted(wealths, 0.90)
	out.P99WealthUSD = quantileSorted(wealths, 0.99)
	if out.P50WealthUSD > 0 {
		out.P90ToP50Ratio = out.P90WealthUSD / out.P50WealthUSD
		out.P99ToP50Ratio = out.P99WealthUSD / out.P50WealthUSD
	}
	out.BankruptcyRatePct = 100.0 * float64(bankruptCnt) / float64(len(samples))
	return out
}

// LifeStageBucketID enumerates the 5 lifecycle pacing stages tracked by AUD-16.
type LifeStageBucketID string

const (
	StageEarlyChildhood LifeStageBucketID = "early_childhood_0_5"
	StageYouth          LifeStageBucketID = "youth_6_17"
	StageEarlyCareer    LifeStageBucketID = "early_career_18_30"
	StageMidlife        LifeStageBucketID = "midlife_31_59"
	StageSenior         LifeStageBucketID = "senior_60_plus"
)

// AllLifeStageBuckets lists the 5 canonical pacing buckets in chronological order.
var AllLifeStageBuckets = []LifeStageBucketID{
	StageEarlyChildhood,
	StageYouth,
	StageEarlyCareer,
	StageMidlife,
	StageSenior,
}

// LifeStageForAge maps chronological age in years to its canonical AUD-16 pacing bucket.
func LifeStageForAge(ageYears int) LifeStageBucketID {
	switch {
	case ageYears < 6:
		return StageEarlyChildhood
	case ageYears < 18:
		return StageYouth
	case ageYears <= 30:
		return StageEarlyCareer
	case ageYears < 60:
		return StageMidlife
	default:
		return StageSenior
	}
}

// StagePacingMetric records narrative density and interactive engagement for one life stage.
type StagePacingMetric struct {
	Stage               LifeStageBucketID
	TicksObserved       int
	NarrativeBeats      int
	InteractiveChoices  int
	Opportunities       int
	MeanGapTicks        float64
	InteractiveSharePct float64
	DroughtFlagged      bool
}

// LifeStagePacingTelemetry aggregates pacing cadence across all 5 lifecycle stages (AUD-16).
type LifeStagePacingTelemetry struct {
	Buckets       map[LifeStageBucketID]StagePacingMetric
	DroughtStages []LifeStageBucketID
}

// StageObservation represents one simulated tick's narrative/opportunity telemetry at ageYears.
type StageObservation struct {
	AgeYears           int
	NarrativeBeats     int
	InteractiveChoices int
	Opportunities      int
}

// ComputeLifeStagePacingTelemetry computes per-stage narrative gap and interactivity metrics.
func ComputeLifeStagePacingTelemetry(obs []StageObservation) LifeStagePacingTelemetry {
	out := LifeStagePacingTelemetry{
		Buckets: make(map[LifeStageBucketID]StagePacingMetric, len(AllLifeStageBuckets)),
	}
	for _, st := range AllLifeStageBuckets {
		out.Buckets[st] = StagePacingMetric{Stage: st}
	}
	for _, o := range obs {
		st := LifeStageForAge(o.AgeYears)
		m := out.Buckets[st]
		m.TicksObserved++
		m.NarrativeBeats += o.NarrativeBeats
		m.InteractiveChoices += o.InteractiveChoices
		m.Opportunities += o.Opportunities
		out.Buckets[st] = m
	}
	for _, st := range AllLifeStageBuckets {
		m := out.Buckets[st]
		if m.TicksObserved > 0 {
			if m.NarrativeBeats > 0 {
				m.MeanGapTicks = float64(m.TicksObserved) / float64(m.NarrativeBeats)
				m.InteractiveSharePct = 100.0 * float64(m.InteractiveChoices) / float64(m.NarrativeBeats)
			} else {
				m.MeanGapTicks = float64(m.TicksObserved)
			}
			if m.TicksObserved >= 24 && m.MeanGapTicks > 18.0 {
				m.DroughtFlagged = true
				out.DroughtStages = append(out.DroughtStages, st)
			}
		}
		out.Buckets[st] = m
	}
	return out
}

// ShockRecoveryEvent captures one observed macroeconomic, career, or health shock and its recovery outcome.
type ShockRecoveryEvent struct {
	Kind              string // "layoff" | "medical_crisis" | "sovereign_haircut" | "market_crash"
	ShockTick         int
	Recovered         bool
	RecoveryMonths    int     // months until >= 85% of pre-shock baseline restored
	DrawdownFraction  float64 // [0, 1] peak drawdown depth
	PreShockNetWorth  float64
	TroughNetWorth    float64
	RecoveredNetWorth float64
}

// ShockRecoveryMetrics summarizes resilience and recovery speed across shock episodes (AUD-16).
type ShockRecoveryMetrics struct {
	TotalShocks        int
	RecoveredCount     int
	RecoveryRatePct    float64
	MedianRecoveryMos  float64
	P90RecoveryMos     float64
	MeanDrawdownPct    float64
	ByKindRecoveryRate map[string]float64
}

// ComputeShockRecoveryMetrics computes recovery rate, median/p90 recovery latency, and mean drawdown depth.
func ComputeShockRecoveryMetrics(events []ShockRecoveryEvent) ShockRecoveryMetrics {
	out := ShockRecoveryMetrics{
		TotalShocks:        len(events),
		ByKindRecoveryRate: make(map[string]float64),
	}
	if len(events) == 0 {
		return out
	}
	var recMonths []float64
	ddSum := 0.0
	kindTotal := make(map[string]int)
	kindRec := make(map[string]int)
	for _, ev := range events {
		kind := ev.Kind
		if kind == "" {
			kind = "unknown"
		}
		kindTotal[kind]++
		ddSum += math.Max(0, math.Min(1.0, ev.DrawdownFraction))
		if ev.Recovered {
			out.RecoveredCount++
			kindRec[kind]++
			recMonths = append(recMonths, float64(max(0, ev.RecoveryMonths)))
		}
	}
	out.RecoveryRatePct = 100.0 * float64(out.RecoveredCount) / float64(len(events))
	out.MeanDrawdownPct = 100.0 * (ddSum / float64(len(events)))
	if len(recMonths) > 0 {
		slices.Sort(recMonths)
		out.MedianRecoveryMos = quantileSorted(recMonths, 0.50)
		out.P90RecoveryMos = quantileSorted(recMonths, 0.90)
	}
	for k, tot := range kindTotal {
		out.ByKindRecoveryRate[k] = 100.0 * float64(kindRec[k]) / float64(tot)
	}
	return out
}

func quantileSorted(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if q <= 0 {
		return sorted[0]
	}
	if q >= 1 {
		return sorted[len(sorted)-1]
	}
	pos := q * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	frac := pos - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}

// FormatAUD16TelemetryMarkdown renders all four AUD-16 telemetry suites into a compact Markdown report.
func FormatAUD16TelemetryMarkdown(
	ent StrategyEntropyReport,
	flow CohortFlowAccounting,
	pacing LifeStagePacingTelemetry,
	shocks ShockRecoveryMetrics,
) string {
	var b strings.Builder
	b.WriteString("## AUD-16 Industry Balance & Playability Telemetry\n\n")
	fmt.Fprintf(&b, "- **Strategy Entropy:** H=%.3f / %.3f bits (norm=%.3f, HHI=%.3f, max_share=%.1f%% [%s], degenerate=%v)\n",
		ent.ShannonBits, ent.MaxEntropyBits, ent.NormalizedEntropy, ent.HHI, ent.MaxShare*100, ent.DominantStrategy, ent.Degenerate)
	fmt.Fprintf(&b, "- **Cohort Stock-Flow Accounting (N=%d):** mean SFR=%.3f, P50=$%.0f, P90/P50=%.2fx, P99/P50=%.2fx, bankruptcy=%.1f%%, conservation_clean=%v\n",
		flow.SampleSize, flow.MeanSFR, flow.P50WealthUSD, flow.P90ToP50Ratio, flow.P99ToP50Ratio, flow.BankruptcyRatePct, flow.ConservationClean)
	fmt.Fprintf(&b, "- **Shock Recovery (N=%d):** recovered=%.1f%%, median=%.1fm, p90=%.1fm, mean_drawdown=%.1f%%\n",
		shocks.TotalShocks, shocks.RecoveryRatePct, shocks.MedianRecoveryMos, shocks.P90RecoveryMos, shocks.MeanDrawdownPct)
	b.WriteString("- **Life-Stage Pacing:**\n")
	for _, st := range AllLifeStageBuckets {
		m := pacing.Buckets[st]
		fmt.Fprintf(&b, "  - `%s`: ticks=%d beats=%d interactive=%.1f%% gap=%.1fm drought=%v\n",
			st, m.TicksObserved, m.NarrativeBeats, m.InteractiveSharePct, m.MeanGapTicks, m.DroughtFlagged)
	}
	return b.String()
}
