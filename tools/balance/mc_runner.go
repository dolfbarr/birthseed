package main

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"sync"
	"time"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

type mcTickMetrics struct {
	MaxRung       int
	EverBurnout   bool
	EverBankrupt  bool
	PeakNWUSD     float64
	DeathNWUSD    float64
	LifespanYears float64
	NaNDetected   bool
}

func recordMCTickMetrics(
	eng *sim.Engine,
	actorAfter *kernel.Entity,
	pcAfter modern.PersonComponent,
	m *mcTickMetrics,
) (stress, nwUSD float64, ok bool) {
	ws := eng.State
	carAfter, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actorAfter, eng.Components, modern.CompCareer)
	if hasCar && carAfter.Rung > m.MaxRung {
		m.MaxRung = carAfter.Rung
	}
	if pcAfter.ChronicBurnout {
		m.EverBurnout = true
	}
	if pcAfter.BankruptUntilTick > 0 {
		m.EverBankrupt = true
	}
	stress = actorAfter.BaseStats["core:stat:stress"]
	health := actorAfter.BaseStats["core:stat:health"]
	edu := actorAfter.BaseStats["core:stat:education"]
	if mcIsNaNOrInf(stress) || mcIsNaNOrInf(health) || mcIsNaNOrInf(edu) {
		m.NaNDetected = true
		return stress, 0, false
	}
	nwUSD = float64(eng.NetWorthUSD(actorAfter.ID)) / 100.0
	if nwUSD > m.PeakNWUSD {
		m.PeakNWUSD = nwUSD
	}
	m.DeathNWUSD = nwUSD
	m.LifespanYears = float64(ws.Clock.Tick-pcAfter.BirthTick) / 12.0
	return stress, nwUSD, true
}

// MonteCarloConfig configures multi-seed parallel archetype calibration verification.
type MonteCarloConfig struct {
	Seeds   int
	Workers int
}

// StagePercentiles holds P10/P50/P90 stress and net worth quantiles at a life-stage milestone.
type StagePercentiles struct {
	StressP10 float64
	StressP50 float64
	StressP90 float64
	NWP10USD  float64
	NWP50USD  float64
	NWP90USD  float64
}

// ArchetypeSummary aggregates multi-seed outcomes across one archetype.
type ArchetypeSummary struct {
	Archetype          ArchetypeID
	Seeds              int
	LifespanP10        float64
	LifespanP50        float64
	LifespanP90        float64
	PeakNWP10USD       float64
	PeakNWP50USD       float64
	PeakNWP90USD       float64
	DeathNWP50USD      float64
	BurnoutPct         float64
	BankruptcyPct      float64
	MaxRungP50         float64
	Age18              StagePercentiles
	Age30              StagePercentiles
	Age45              StagePercentiles
	Age65              StagePercentiles
	ConservationErrors int
	NaNOrPanicErrors   int
}

// MonteCarloSummary holds the full 7-archetype calibration benchmark report.
type MonteCarloSummary struct {
	Config             MonteCarloConfig
	Elapsed            time.Duration
	Archetypes         map[ArchetypeID]ArchetypeSummary
	ConservationErrors int
	NaNOrPanicErrors   int
}

type mcJob struct {
	archIdx int
	seedIdx int
	arch    ArchetypeID
	seed    uint64
}

// RunMonteCarlo executes parallel deterministic simulations for all 7 archetypes across cfg.Seeds each.
func RunMonteCarlo(cfg MonteCarloConfig) MonteCarloSummary {
	seeds := cfg.Seeds
	if seeds < 1 {
		seeds = 1
	}
	workers := cfg.Workers
	if workers < 1 {
		workers = 1
	}
	start := time.Now()

	numArch := len(AllArchetypes)
	results := make([][]ArchetypeRunResult, numArch)
	for i := range numArch {
		results[i] = make([]ArchetypeRunResult, seeds)
	}

	jobs := make(chan mcJob, numArch*seeds)
	for aIdx, arch := range AllArchetypes {
		for sIdx := range seeds {
			jobs <- mcJob{
				archIdx: aIdx,
				seedIdx: sIdx,
				arch:    arch,
				seed:    uint64(10_000 + aIdx*1_000 + sIdx + 1),
			}
		}
	}
	close(jobs)

	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for j := range jobs {
				results[j.archIdx][j.seedIdx] = runSingleArchetypeLife(j.arch, j.seed)
			}
		}()
	}
	wg.Wait()

	summary := MonteCarloSummary{
		Config:     MonteCarloConfig{Seeds: seeds, Workers: workers},
		Elapsed:    time.Since(start),
		Archetypes: make(map[ArchetypeID]ArchetypeSummary, numArch),
	}
	for aIdx, arch := range AllArchetypes {
		s := aggregateArchetypeSummary(arch, results[aIdx])
		summary.Archetypes[arch] = s
		summary.ConservationErrors += s.ConservationErrors
		summary.NaNOrPanicErrors += s.NaNOrPanicErrors
	}
	return summary
}

func aggregateArchetypeSummary(arch ArchetypeID, runs []ArchetypeRunResult) ArchetypeSummary {
	n := len(runs)
	out := ArchetypeSummary{Archetype: arch, Seeds: n}
	if n == 0 {
		return out
	}

	lifespans := make([]float64, 0, n)
	peakNW := make([]float64, 0, n)
	deathNW := make([]float64, 0, n)
	rungs := make([]float64, 0, n)
	var a18s, a18w, a30s, a30w, a45s, a45w, a65s, a65w []float64
	burnouts, bankruptcies := 0, 0

	for _, r := range runs {
		lifespans = append(lifespans, r.LifespanYears)
		peakNW = append(peakNW, r.PeakNWUSD)
		deathNW = append(deathNW, r.DeathNWUSD)
		rungs = append(rungs, float64(r.MaxRung))
		if r.EverBurnout {
			burnouts++
		}
		if r.EverBankrupt {
			bankruptcies++
		}
		if r.ConservationFailed {
			out.ConservationErrors++
		}
		if r.NaNDetected {
			out.NaNOrPanicErrors++
		}
		if r.Age18.Recorded {
			a18s = append(a18s, r.Age18.Stress)
			a18w = append(a18w, r.Age18.NWUSD)
		}
		if r.Age30.Recorded {
			a30s = append(a30s, r.Age30.Stress)
			a30w = append(a30w, r.Age30.NWUSD)
		}
		if r.Age45.Recorded {
			a45s = append(a45s, r.Age45.Stress)
			a45w = append(a45w, r.Age45.NWUSD)
		}
		if r.Age65.Recorded {
			a65s = append(a65s, r.Age65.Stress)
			a65w = append(a65w, r.Age65.NWUSD)
		}
	}

	out.LifespanP10, out.LifespanP50, out.LifespanP90 = quantiles105090(lifespans)
	out.PeakNWP10USD, out.PeakNWP50USD, out.PeakNWP90USD = quantiles105090(peakNW)
	_, out.DeathNWP50USD, _ = quantiles105090(deathNW)
	_, out.MaxRungP50, _ = quantiles105090(rungs)
	out.BurnoutPct = 100.0 * float64(burnouts) / float64(n)
	out.BankruptcyPct = 100.0 * float64(bankruptcies) / float64(n)
	out.Age18 = stageQuantiles(a18s, a18w)
	out.Age30 = stageQuantiles(a30s, a30w)
	out.Age45 = stageQuantiles(a45s, a45w)
	out.Age65 = stageQuantiles(a65s, a65w)
	return out
}

func stageQuantiles(stressVals, nwVals []float64) StagePercentiles {
	sp10, sp50, sp90 := quantiles105090(stressVals)
	wp10, wp50, wp90 := quantiles105090(nwVals)
	return StagePercentiles{
		StressP10: sp10, StressP50: sp50, StressP90: sp90,
		NWP10USD: wp10, NWP50USD: wp50, NWP90USD: wp90,
	}
}

func quantiles105090(vals []float64) (p10, p50, p90 float64) {
	if len(vals) == 0 {
		return 0, 0, 0
	}
	sorted := slices.Clone(vals)
	slices.Sort(sorted)
	at := func(q float64) float64 {
		if len(sorted) == 1 {
			return sorted[0]
		}
		idx := int(math.Round(q * float64(len(sorted)-1)))
		if idx < 0 {
			idx = 0
		} else if idx >= len(sorted) {
			idx = len(sorted) - 1
		}
		return sorted[idx]
	}
	return at(0.10), at(0.50), at(0.90)
}

// EvaluateMonteCarloStrict validates hard macroeconomic, longevity, conservation, and anti-exploit calibration invariants.
func EvaluateMonteCarloStrict(s MonteCarloSummary) []string {
	var failures []string
	if s.ConservationErrors > 0 {
		failures = append(failures, fmt.Sprintf("SFC conservation failures detected: %d", s.ConservationErrors))
	}
	if s.NaNOrPanicErrors > 0 {
		failures = append(failures, fmt.Sprintf("simulation NaN/Inf/panic failures detected: %d", s.NaNOrPanicErrors))
	}
	adv, hasAdv := s.Archetypes[ArchAdversarialExpl]
	if !hasAdv || adv.Seeds == 0 {
		failures = append(failures, "missing adversarial_exploit_bot results")
	} else {
		if adv.PeakNWP90USD >= 150_000_000 {
			failures = append(failures, fmt.Sprintf("adversarial_exploit_bot PeakNW P90 %s exceeds $150M anti-exploit ceiling", fmtUSD(adv.PeakNWP90USD)))
		}
		if adv.LifespanP90 > 98.0 {
			failures = append(failures, fmt.Sprintf("adversarial_exploit_bot Lifespan P90 %.1fy exceeds 98.0y mortality ceiling", adv.LifespanP90))
		}
	}
	bal, hasBal := s.Archetypes[ArchBalanced]
	if !hasBal || bal.Seeds == 0 {
		failures = append(failures, "missing balanced archetype results")
	} else if bal.LifespanP50 < 55.0 || bal.LifespanP50 > 95.0 {
		failures = append(failures, fmt.Sprintf("balanced Lifespan P50 %.1fy outside realistic [55, 95] window", bal.LifespanP50))
	}
	grinder := s.Archetypes[ArchGrinder]
	hed := s.Archetypes[ArchHedonist]
	if grinder.BurnoutPct < hed.BurnoutPct {
		failures = append(failures, fmt.Sprintf("grinder BurnoutPct (%.1f%%) fell below hedonist (%.1f%%)", grinder.BurnoutPct, hed.BurnoutPct))
	}
	dis := s.Archetypes[ArchDisadvantaged]
	if dis.Seeds == 0 || dis.LifespanP50 < 40.0 {
		failures = append(failures, fmt.Sprintf("disadvantaged_birth Lifespan P50 %.1fy below 40.0y floor", dis.LifespanP50))
	}
	opt, hasOpt := s.Archetypes[ArchOptimizerBot]
	if !hasOpt || opt.Seeds == 0 {
		failures = append(failures, "missing optimizer_bot results")
	} else {
		if opt.PeakNWP90USD >= 500_000_000 {
			failures = append(failures, fmt.Sprintf("optimizer_bot PeakNW P90 %s exceeds $500M anti-exploit ceiling", fmtUSD(opt.PeakNWP90USD)))
		}
		if opt.LifespanP90 > 98.0 {
			failures = append(failures, fmt.Sprintf("optimizer_bot Lifespan P90 %.1fy exceeds 98.0y mortality ceiling", opt.LifespanP90))
		}
	}
	return failures
}

// FormatMonteCarloMarkdown renders the 8-archetype calibration summary and life-stage envelopes to Markdown.
func FormatMonteCarloMarkdown(s MonteCarloSummary) string {
	var b bytes.Buffer
	b.WriteString("## 9. Monte Carlo 8-Archetype Calibration Summary\n\n")
	_, _ = fmt.Fprintf(&b, "- **Sample Size**: `%d` seeds × `%d` archetypes (`%d` total full lives) in `%s` (`workers=%d`)\n",
		s.Config.Seeds, len(AllArchetypes), s.Config.Seeds*len(AllArchetypes), s.Elapsed.Round(time.Millisecond), s.Config.Workers)
	_, _ = fmt.Fprintf(&b, "- **SFC Conservation / NaN Errors**: `%d` / `%d`\n\n", s.ConservationErrors, s.NaNOrPanicErrors)

	b.WriteString("### Archetype Outcome Envelopes (`p10 / p50 / p90`)\n\n")
	b.WriteString("| Archetype | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Death NW p50 | Burnout% | Bankrupt% | Max Rung p50 |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, arch := range AllArchetypes {
		r := s.Archetypes[arch]
		_, _ = fmt.Fprintf(&b, "| `%s` | %.1f / %.1f / %.1f | %s / %s / %s | %s | %.1f%% | %.1f%% | %.1f |\n",
			arch,
			r.LifespanP10, r.LifespanP50, r.LifespanP90,
			fmtUSD(r.PeakNWP10USD), fmtUSD(r.PeakNWP50USD), fmtUSD(r.PeakNWP90USD),
			fmtUSD(r.DeathNWP50USD),
			r.BurnoutPct, r.BankruptcyPct, r.MaxRungP50,
		)
	}
	b.WriteString("\n### Balanced Archetype Life-Stage Calibration (`p10 / p50 / p90`)\n\n")
	b.WriteString("| Milestone | Stress (p10/p50/p90) | Net Worth USD (p10/p50/p90) |\n")
	b.WriteString("| --- | ---: | ---: |\n")
	bal := s.Archetypes[ArchBalanced]
	writeStage := func(lbl string, st StagePercentiles) {
		_, _ = fmt.Fprintf(&b, "| %s | %.1f / %.1f / %.1f | %s / %s / %s |\n",
			lbl, st.StressP10, st.StressP50, st.StressP90,
			fmtUSD(st.NWP10USD), fmtUSD(st.NWP50USD), fmtUSD(st.NWP90USD))
	}
	writeStage("Age 18", bal.Age18)
	writeStage("Age 30", bal.Age30)
	writeStage("Age 45", bal.Age45)
	writeStage("Age 65", bal.Age65)
	b.WriteString("\n")
	return b.String()
}
