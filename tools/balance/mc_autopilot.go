package main

import (
	"bytes"
	"fmt"
	"sync"
	"time"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

// AllAutopilotPresetsMC enumerates all 5 Autopilot temperament presets benchmarked in Monte Carlo.
var AllAutopilotPresetsMC = []modern.AutopilotPreset{
	modern.AutopilotPresetPersonality,
	modern.AutopilotPresetCautious,
	modern.AutopilotPresetAmbitious,
	modern.AutopilotPresetBalanced,
	modern.AutopilotPresetUnderworld,
}

// AutopilotRunResult captures single-seed lifecycle telemetry for an Autopilot preset run.
type AutopilotRunResult struct {
	Preset             modern.AutopilotPreset
	Seed               uint64
	LifespanYears      float64
	PeakNWUSD          float64
	DeathNWUSD         float64
	EverBurnout        bool
	EverBankrupt       bool
	MaxRung            int
	HasDegree          bool
	StartedBusiness    bool
	ConservationFailed bool
	NaNDetected        bool
}

// AutopilotPresetSummary aggregates multi-seed outcomes across one Autopilot preset.
type AutopilotPresetSummary struct {
	Preset             modern.AutopilotPreset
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
	DegreePct          float64
	BusinessPct        float64
	ConservationErrors int
	NaNOrPanicErrors   int
}

// AutopilotMCSummary holds the full 5-preset Autopilot Monte Carlo report.
type AutopilotMCSummary struct {
	Config             MonteCarloConfig
	Elapsed            time.Duration
	Presets            map[modern.AutopilotPreset]AutopilotPresetSummary
	ConservationErrors int
	NaNOrPanicErrors   int
}

type apMCJob struct {
	presetIdx int
	seedIdx   int
	preset    modern.AutopilotPreset
	seed      uint64
}

func runSingleAutopilotLife(preset modern.AutopilotPreset, seed uint64) AutopilotRunResult {
	res := AutopilotRunResult{Preset: preset, Seed: seed}
	opts := sim.DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeRandomBirth
	opts.StartingAge = 0

	eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, opts)
	if err != nil {
		res.NaNDetected = true
		return res
	}
	on := true
	msOff := modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff)
	raw, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{
		Enabled:    &on,
		Preset:     preset,
		Milestones: &msOff,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: raw}); err != nil {
		res.NaNDetected = true
		return res
	}

	ws := eng.State
	const maxTicks = 1260 // up to Age 105
	for tick := 0; tick < maxTicks; tick++ {
		adv, err := eng.Advance(1)
		if err != nil {
			res.NaNDetected = true
			break
		}
		if adv.PausedByMilestone {
			resRaw, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{ResumeAfterPause: true})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: resRaw})
		}

		actorAfter := ws.Entities.Get(ws.ActiveActorID)
		if actorAfter == nil {
			break
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actorAfter, eng.Components, modern.CompPerson)
		carAfter, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actorAfter, eng.Components, modern.CompCareer)
		if hasCar && carAfter.Rung > res.MaxRung {
			res.MaxRung = carAfter.Rung
		}
		if len(pcAfter.EarnedDegrees) > 0 {
			res.HasDegree = true
		}
		if !res.StartedBusiness {
			for _, edge := range ws.Graph.Outgoing(actorAfter.ID, kernel.RelOwns) {
				if ent := ws.Entities.Get(edge.To); ent != nil && ent.Kind == kernel.KindBusiness {
					res.StartedBusiness = true
					break
				}
			}
		}
		if pcAfter.ChronicBurnout {
			res.EverBurnout = true
		}
		if pcAfter.BankruptUntilTick > 0 {
			res.EverBankrupt = true
		}

		stress := actorAfter.BaseStats["core:stat:stress"]
		health := actorAfter.BaseStats["core:stat:health"]
		edu := actorAfter.BaseStats["core:stat:education"]
		if mcIsNaNOrInf(stress) || mcIsNaNOrInf(health) || mcIsNaNOrInf(edu) {
			res.NaNDetected = true
			break
		}

		nwUSD := float64(eng.NetWorthUSD(actorAfter.ID)) / 100.0
		if nwUSD > res.PeakNWUSD {
			res.PeakNWUSD = nwUSD
		}
		res.DeathNWUSD = nwUSD
		res.LifespanYears = float64(ws.Clock.Tick-pcAfter.BirthTick) / 12.0

		if !actorAfter.Alive {
			break
		}
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		res.ConservationFailed = true
	}
	return res
}

// RunAutopilotMonteCarlo runs parallel full-life Autopilot simulations across all 5 presets.
func RunAutopilotMonteCarlo(cfg MonteCarloConfig) AutopilotMCSummary {
	seeds := cfg.Seeds
	if seeds < 1 {
		seeds = 1
	}
	workers := cfg.Workers
	if workers < 1 {
		workers = 1
	}
	start := time.Now()

	numPresets := len(AllAutopilotPresetsMC)
	results := make([][]AutopilotRunResult, numPresets)
	for i := range numPresets {
		results[i] = make([]AutopilotRunResult, seeds)
	}

	jobs := make(chan apMCJob, numPresets*seeds)
	for pIdx, preset := range AllAutopilotPresetsMC {
		for sIdx := range seeds {
			jobs <- apMCJob{
				presetIdx: pIdx,
				seedIdx:   sIdx,
				preset:    preset,
				seed:      uint64(30_000 + pIdx*1_000 + sIdx + 1),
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
				results[j.presetIdx][j.seedIdx] = runSingleAutopilotLife(j.preset, j.seed)
			}
		}()
	}
	wg.Wait()

	summary := AutopilotMCSummary{
		Config:  MonteCarloConfig{Seeds: seeds, Workers: workers},
		Elapsed: time.Since(start),
		Presets: make(map[modern.AutopilotPreset]AutopilotPresetSummary, numPresets),
	}
	for pIdx, preset := range AllAutopilotPresetsMC {
		s := aggregateAutopilotPresetSummary(preset, results[pIdx])
		summary.Presets[preset] = s
		summary.ConservationErrors += s.ConservationErrors
		summary.NaNOrPanicErrors += s.NaNOrPanicErrors
	}
	return summary
}

func aggregateAutopilotPresetSummary(preset modern.AutopilotPreset, runs []AutopilotRunResult) AutopilotPresetSummary {
	n := len(runs)
	out := AutopilotPresetSummary{Preset: preset, Seeds: n}
	if n == 0 {
		return out
	}
	lifespans := make([]float64, 0, n)
	peakNW := make([]float64, 0, n)
	deathNW := make([]float64, 0, n)
	rungs := make([]float64, 0, n)
	burnouts, bankruptcies, degrees, biz := 0, 0, 0, 0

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
		if r.HasDegree {
			degrees++
		}
		if r.StartedBusiness {
			biz++
		}
		if r.ConservationFailed {
			out.ConservationErrors++
		}
		if r.NaNDetected {
			out.NaNOrPanicErrors++
		}
	}

	out.LifespanP10, out.LifespanP50, out.LifespanP90 = quantiles105090(lifespans)
	out.PeakNWP10USD, out.PeakNWP50USD, out.PeakNWP90USD = quantiles105090(peakNW)
	_, out.DeathNWP50USD, _ = quantiles105090(deathNW)
	_, out.MaxRungP50, _ = quantiles105090(rungs)
	out.BurnoutPct = 100.0 * float64(burnouts) / float64(n)
	out.BankruptcyPct = 100.0 * float64(bankruptcies) / float64(n)
	out.DegreePct = 100.0 * float64(degrees) / float64(n)
	out.BusinessPct = 100.0 * float64(biz) / float64(n)
	return out
}

// EvaluateAutopilotStrict validates SFC conservation, numeric stability, longevity, and preset divergence.
func EvaluateAutopilotStrict(s AutopilotMCSummary) []string {
	var failures []string
	if s.ConservationErrors > 0 {
		failures = append(failures, fmt.Sprintf("autopilot SFC conservation failures detected: %d", s.ConservationErrors))
	}
	if s.NaNOrPanicErrors > 0 {
		failures = append(failures, fmt.Sprintf("autopilot NaN/Inf/panic failures detected: %d", s.NaNOrPanicErrors))
	}
	for _, preset := range AllAutopilotPresetsMC {
		r, ok := s.Presets[preset]
		if !ok || r.Seeds == 0 {
			failures = append(failures, fmt.Sprintf("missing autopilot preset %s results", preset))
			continue
		}
		minP50 := 55.0
		if preset == modern.AutopilotPresetUnderworld {
			minP50 = 45.0
		}
		if r.LifespanP50 < minP50 || r.LifespanP50 > 105.0 {
			failures = append(failures, fmt.Sprintf("autopilot preset %s Lifespan P50 %.1fy outside [%.0f, 105] window", preset, r.LifespanP50, minP50))
		}
		if r.LifespanP90 > 105.5 {
			failures = append(failures, fmt.Sprintf("autopilot preset %s Lifespan P90 %.1fy exceeds 105.5y mortality ceiling", preset, r.LifespanP90))
		}
	}
	caut := s.Presets[modern.AutopilotPresetCautious]
	amb := s.Presets[modern.AutopilotPresetAmbitious]
	pers := s.Presets[modern.AutopilotPresetPersonality]
	bal := s.Presets[modern.AutopilotPresetBalanced]
	under := s.Presets[modern.AutopilotPresetUnderworld]
	if s.Config.Seeds >= 20 {
		if pers.Seeds > 0 && pers.BurnoutPct > 50.0 {
			failures = append(failures, fmt.Sprintf("autopilot personality burnout (%.1f%%) exceeds 50.0%% ceiling", pers.BurnoutPct))
		}
		if caut.Seeds > 0 && caut.BurnoutPct > 55.0 {
			failures = append(failures, fmt.Sprintf("autopilot cautious burnout (%.1f%%) exceeds 55.0%% ceiling", caut.BurnoutPct))
		}
		if bal.Seeds > 0 && bal.BurnoutPct > 75.0 {
			failures = append(failures, fmt.Sprintf("autopilot balanced burnout (%.1f%%) exceeds 75.0%% ceiling", bal.BurnoutPct))
		}
		if amb.Seeds > 0 && amb.BusinessPct < 10.0 {
			failures = append(failures, fmt.Sprintf("autopilot ambitious business launch rate (%.1f%%) fell below 10.0%% floor", amb.BusinessPct))
		}
		if under.Seeds > 0 {
			if under.BurnoutPct > 95.0 {
				failures = append(failures, fmt.Sprintf("autopilot underworld burnout (%.1f%%) exceeds 95.0%% ceiling", under.BurnoutPct))
			}
			if under.BankruptcyPct > 35.0 {
				failures = append(failures, fmt.Sprintf("autopilot underworld bankruptcy (%.1f%%) exceeds 35.0%% ceiling", under.BankruptcyPct))
			}
			if caut.Seeds > 0 && under.BurnoutPct <= caut.BurnoutPct {
				failures = append(failures, fmt.Sprintf("autopilot underworld burnout (%.1f%%) expected > cautious (%.1f%%)", under.BurnoutPct, caut.BurnoutPct))
			}
			if caut.Seeds > 0 &&
				under.MaxRungP50 == caut.MaxRungP50 &&
				under.PeakNWP50USD == caut.PeakNWP50USD &&
				under.BurnoutPct == caut.BurnoutPct &&
				under.LifespanP50 == caut.LifespanP50 {
				failures = append(failures, "autopilot underworld and cautious presets produced identical distributions")
			}
		}
	}
	if caut.Seeds > 0 && amb.Seeds > 0 {
		if caut.BurnoutPct >= amb.BurnoutPct {
			failures = append(failures, fmt.Sprintf("autopilot cautious burnout (%.1f%%) expected < ambitious (%.1f%%)", caut.BurnoutPct, amb.BurnoutPct))
		}
		if caut.BusinessPct > amb.BusinessPct {
			failures = append(failures, fmt.Sprintf("autopilot cautious business rate (%.1f%%) exceeded ambitious (%.1f%%)", caut.BusinessPct, amb.BusinessPct))
		}
		if caut.MaxRungP50 > amb.MaxRungP50 {
			failures = append(failures, fmt.Sprintf("autopilot cautious max rung (%.1f) exceeded ambitious (%.1f)", caut.MaxRungP50, amb.MaxRungP50))
		}
		if caut.MaxRungP50 == amb.MaxRungP50 &&
			caut.PeakNWP50USD == amb.PeakNWP50USD &&
			caut.BurnoutPct == amb.BurnoutPct &&
			caut.DegreePct == amb.DegreePct &&
			caut.BusinessPct == amb.BusinessPct {
			failures = append(failures, "autopilot cautious and ambitious presets produced identical distributions")
		}
	}
	return failures
}

// FormatAutopilotMCMarkdown renders the 5-preset Autopilot Monte Carlo summary to Markdown.
func FormatAutopilotMCMarkdown(s AutopilotMCSummary) string {
	var b bytes.Buffer
	b.WriteString("## 10. Whole-Character Autopilot 5-Preset Monte Carlo Summary\n\n")
	_, _ = fmt.Fprintf(&b, "- **Sample Size**: `%d` seeds × `%d` presets (`%d` total full lives) in `%s` (`workers=%d`)\n",
		s.Config.Seeds, len(AllAutopilotPresetsMC), s.Config.Seeds*len(AllAutopilotPresetsMC), s.Elapsed.Round(time.Millisecond), s.Config.Workers)
	_, _ = fmt.Fprintf(&b, "- **SFC Conservation / NaN Errors**: `%d` / `%d`\n\n", s.ConservationErrors, s.NaNOrPanicErrors)

	b.WriteString("| Preset | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Burnout% | Bankrupt% | Max Rung p50 | Degree% | Biz% |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, preset := range AllAutopilotPresetsMC {
		r := s.Presets[preset]
		_, _ = fmt.Fprintf(&b, "| `%s` | %.1f / %.1f / %.1f | %s / %s / %s | %.1f%% | %.1f%% | %.1f | %.1f%% | %.1f%% |\n",
			preset,
			r.LifespanP10, r.LifespanP50, r.LifespanP90,
			fmtUSD(r.PeakNWP10USD), fmtUSD(r.PeakNWP50USD), fmtUSD(r.PeakNWP90USD),
			r.BurnoutPct, r.BankruptcyPct, r.MaxRungP50, r.DegreePct, r.BusinessPct,
		)
	}
	b.WriteString("\n")
	return b.String()
}
