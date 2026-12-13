package main

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"sync"
	"time"

	"worldline/internal/domain/modern"
	"worldline/internal/sim"
	"worldline/internal/storage"
)

// IncomeTierID identifies one of the 4 World Bank non-Core-6 income stratification tiers.
type IncomeTierID string

const (
	IncomeTierLow         IncomeTierID = "low"
	IncomeTierLowerMiddle IncomeTierID = "lower_middle"
	IncomeTierUpperMiddle IncomeTierID = "upper_middle"
	IncomeTierHigh        IncomeTierID = "high"
)

// AllIncomeTiers lists the 4 World Bank income stratification tiers in ascending income order.
var AllIncomeTiers = []IncomeTierID{
	IncomeTierLow,
	IncomeTierLowerMiddle,
	IncomeTierUpperMiddle,
	IncomeTierHigh,
}

var core6ISO3Set = map[string]bool{
	"USA": true,
	"DEU": true,
	"JPN": true,
	"SGP": true,
	"TUR": true,
	"NGA": true,
}

type stratifiedTarget struct {
	ISO3      string
	CityID    string
	GDPPerCap float64
	Tier      IncomeTierID
}

// StratifiedRunResult captures single-seed lifecycle telemetry for one non-Core-6 country run.
type StratifiedRunResult struct {
	Tier               IncomeTierID
	ISO3               string
	CityID             string
	Seed               uint64
	LifespanYears      float64
	PeakNWUSD          float64
	Burnout            bool
	Bankrupt           bool
	ConservationFailed bool
	NaNDetected        bool
}

// StratifiedTierSummary aggregates outcomes for one World Bank non-Core-6 income stratum.
type StratifiedTierSummary struct {
	Tier               IncomeTierID
	Seeds              int
	CountriesSampled   int
	LifespanP10        float64
	LifespanP50        float64
	LifespanP90        float64
	PeakNWP10USD       float64
	PeakNWP50USD       float64
	PeakNWP90USD       float64
	BurnoutPct         float64
	BankruptcyPct      float64
	ConservationErrors int
	NaNOrPanicErrors   int
}

// StratifiedMCSummary holds the 4-tier non-Core-6 regional income-tier calibration report.
type StratifiedMCSummary struct {
	Config             MonteCarloConfig
	Elapsed            time.Duration
	Tiers              map[IncomeTierID]StratifiedTierSummary
	ConservationErrors int
	NaNOrPanicErrors   int
}

type stratJob struct {
	tierIdx int
	seedIdx int
	target  stratifiedTarget
	seed    uint64
}

func classifyIncomeTierWB(gdpPerCapUSD float64) IncomeTierID {
	switch {
	case gdpPerCapUSD < 1145.0:
		return IncomeTierLow
	case gdpPerCapUSD < 4515.0:
		return IncomeTierLowerMiddle
	case gdpPerCapUSD < 14005.0:
		return IncomeTierUpperMiddle
	default:
		return IncomeTierHigh
	}
}

func buildNonCore6IncomeBuckets() map[IncomeTierID][]stratifiedTarget {
	countries, cities, _, _ := storage.DefaultFullEarthDataset()

	citiesByISO := make(map[string][]storage.WorldCityRecord, len(countries))
	for _, ci := range cities {
		if core6ISO3Set[ci.CountryISO3] {
			continue
		}
		citiesByISO[ci.CountryISO3] = append(citiesByISO[ci.CountryISO3], ci)
	}

	sortedCountries := slices.Clone(countries)
	slices.SortFunc(sortedCountries, func(a, b storage.WorldCountryRecord) int {
		return cmp.Compare(a.ISO3, b.ISO3)
	})

	buckets := make(map[IncomeTierID][]stratifiedTarget, len(AllIncomeTiers))
	for _, tier := range AllIncomeTiers {
		buckets[tier] = nil
	}
	for _, c := range sortedCountries {
		if core6ISO3Set[c.ISO3] {
			continue
		}
		clist := citiesByISO[c.ISO3]
		if len(clist) == 0 {
			continue
		}
		slices.SortFunc(clist, func(a, b storage.WorldCityRecord) int {
			return cmp.Compare(a.ID, b.ID)
		})
		pickedCity := clist[0].ID
		for _, ci := range clist {
			if ci.IsCapital {
				pickedCity = ci.ID
				break
			}
		}
		tier := classifyIncomeTierWB(c.GDPPerCapitaUSD)
		buckets[tier] = append(buckets[tier], stratifiedTarget{
			ISO3:      c.ISO3,
			CityID:    pickedCity,
			GDPPerCap: c.GDPPerCapitaUSD,
			Tier:      tier,
		})
	}
	return buckets
}

func runSingleStratifiedLife(target stratifiedTarget, seed uint64) StratifiedRunResult {
	opts := sim.DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeCustomBirth
	opts.CountryISO3 = target.ISO3
	opts.CityDefID = target.CityID
	opts.StartingAge = 0

	archRes := runSingleArchetypeLifeWithOpts(ArchBalanced, seed, opts)
	return StratifiedRunResult{
		Tier:               target.Tier,
		ISO3:               target.ISO3,
		CityID:             target.CityID,
		Seed:               seed,
		LifespanYears:      archRes.LifespanYears,
		PeakNWUSD:          archRes.PeakNWUSD,
		Burnout:            archRes.EverBurnout,
		Bankrupt:           archRes.EverBankrupt,
		ConservationFailed: archRes.ConservationFailed,
		NaNDetected:        archRes.NaNDetected,
	}
}

// RunStratifiedMonteCarlo executes parallel deterministic simulations across 4 World Bank income strata
// sampled exclusively from non-Core-6 sovereign countries in storage.DefaultFullEarthDataset().
func RunStratifiedMonteCarlo(cfg MonteCarloConfig) StratifiedMCSummary {
	tierSeeds := cfg.Seeds
	if tierSeeds < 1 {
		tierSeeds = 1
	}
	if tierSeeds > 20 {
		tierSeeds = 20
	}
	workers := cfg.Workers
	if workers < 1 {
		workers = 1
	}
	start := time.Now()

	buckets := buildNonCore6IncomeBuckets()
	numTiers := len(AllIncomeTiers)
	results := make([][]StratifiedRunResult, numTiers)
	for i := range numTiers {
		results[i] = make([]StratifiedRunResult, tierSeeds)
	}

	jobs := make(chan stratJob, numTiers*tierSeeds)
	for tIdx, tier := range AllIncomeTiers {
		targets := buckets[tier]
		if len(targets) == 0 {
			continue
		}
		for sIdx := range tierSeeds {
			tgt := targets[sIdx%len(targets)]
			jobs <- stratJob{
				tierIdx: tIdx,
				seedIdx: sIdx,
				target:  tgt,
				seed:    uint64(50_000 + tIdx*1_000 + sIdx + 1),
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
				results[j.tierIdx][j.seedIdx] = runSingleStratifiedLife(j.target, j.seed)
			}
		}()
	}
	wg.Wait()

	summary := StratifiedMCSummary{
		Config:  MonteCarloConfig{Seeds: tierSeeds, Workers: workers},
		Elapsed: time.Since(start),
		Tiers:   make(map[IncomeTierID]StratifiedTierSummary, numTiers),
	}
	for tIdx, tier := range AllIncomeTiers {
		if len(buckets[tier]) == 0 {
			summary.Tiers[tier] = StratifiedTierSummary{Tier: tier}
			continue
		}
		s := aggregateStratifiedTierSummary(tier, results[tIdx])
		summary.Tiers[tier] = s
		summary.ConservationErrors += s.ConservationErrors
		summary.NaNOrPanicErrors += s.NaNOrPanicErrors
	}
	return summary
}

func aggregateStratifiedTierSummary(tier IncomeTierID, runs []StratifiedRunResult) StratifiedTierSummary {
	n := len(runs)
	out := StratifiedTierSummary{Tier: tier, Seeds: n}
	if n == 0 {
		return out
	}
	lifespans := make([]float64, 0, n)
	peakNW := make([]float64, 0, n)
	seenISO := make(map[string]bool, n)
	burnouts, bankruptcies := 0, 0
	for _, r := range runs {
		lifespans = append(lifespans, r.LifespanYears)
		peakNW = append(peakNW, r.PeakNWUSD)
		if r.ISO3 != "" {
			seenISO[r.ISO3] = true
		}
		if r.Burnout {
			burnouts++
		}
		if r.Bankrupt {
			bankruptcies++
		}
		if r.ConservationFailed {
			out.ConservationErrors++
		}
		if r.NaNDetected {
			out.NaNOrPanicErrors++
		}
	}
	out.CountriesSampled = len(seenISO)
	out.LifespanP10, out.LifespanP50, out.LifespanP90 = quantiles105090(lifespans)
	out.PeakNWP10USD, out.PeakNWP50USD, out.PeakNWP90USD = quantiles105090(peakNW)
	out.BurnoutPct = 100.0 * float64(burnouts) / float64(n)
	out.BankruptcyPct = 100.0 * float64(bankruptcies) / float64(n)
	return out
}

// EvaluateStratifiedStrict validates SFC conservation, numerical safety, and longevity/wealth
// calibration across all 4 non-Core-6 World Bank income strata.
func EvaluateStratifiedStrict(s StratifiedMCSummary) []string {
	var failures []string
	if s.ConservationErrors > 0 {
		failures = append(failures, fmt.Sprintf("stratified SFC conservation failures detected: %d", s.ConservationErrors))
	}
	if s.NaNOrPanicErrors > 0 {
		failures = append(failures, fmt.Sprintf("stratified NaN/Inf/panic failures detected: %d", s.NaNOrPanicErrors))
	}
	minLifeByTier := map[IncomeTierID]float64{
		IncomeTierLow:         40.0,
		IncomeTierLowerMiddle: 50.0,
		IncomeTierUpperMiddle: 55.0,
		IncomeTierHigh:        55.0,
	}
	for _, tier := range AllIncomeTiers {
		r, ok := s.Tiers[tier]
		if !ok || r.Seeds == 0 {
			failures = append(failures, fmt.Sprintf("missing stratified income tier %s results", tier))
			continue
		}
		minLife := minLifeByTier[tier]
		if r.LifespanP50 < minLife || r.LifespanP50 > 105.0 {
			failures = append(failures, fmt.Sprintf("stratified tier %s Lifespan P50 %.1fy outside [%.0f, 105] window", tier, r.LifespanP50, minLife))
		}
		if r.LifespanP90 > 105.5 {
			failures = append(failures, fmt.Sprintf("stratified tier %s Lifespan P90 %.1fy exceeds 105.5y mortality ceiling", tier, r.LifespanP90))
		}
	}
	low := s.Tiers[IncomeTierLow]
	high := s.Tiers[IncomeTierHigh]
	if s.Config.Seeds >= 10 && low.Seeds > 0 && high.Seeds > 0 && high.PeakNWP50USD <= low.PeakNWP50USD {
		failures = append(failures, fmt.Sprintf("stratified high-income PeakNW P50 (%s) failed to exceed low-income (%s)",
			fmtUSD(high.PeakNWP50USD), fmtUSD(low.PeakNWP50USD)))
	}
	return failures
}

// FormatStratifiedMCMarkdown renders Section 12 Stratified Non-Core-6 MC telemetry to Markdown.
func FormatStratifiedMCMarkdown(s StratifiedMCSummary) string {
	var b bytes.Buffer
	b.WriteString("## 12. Stratified Non-Core-6 Regional Income-Tier Monte Carlo Summary\n\n")
	_, _ = fmt.Fprintf(&b, "- **Sample Size**: `%d` seeds × `%d` WB income tiers (`%d` total non-Core-6 lives) in `%s` (`workers=%d`)\n",
		s.Config.Seeds, len(AllIncomeTiers), s.Config.Seeds*len(AllIncomeTiers), s.Elapsed.Round(time.Millisecond), s.Config.Workers)
	_, _ = fmt.Fprintf(&b, "- **SFC Conservation / NaN Errors**: `%d` / `%d`\n\n", s.ConservationErrors, s.NaNOrPanicErrors)

	b.WriteString("| Income Stratum (Non-Core-6) | Countries | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Burnout% | Bankrupt% |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: |\n")
	for _, tier := range AllIncomeTiers {
		r := s.Tiers[tier]
		_, _ = fmt.Fprintf(&b, "| `%s` | %d | %.1f / %.1f / %.1f | %s / %s / %s | %.1f%% | %.1f%% |\n",
			tier, r.CountriesSampled,
			r.LifespanP10, r.LifespanP50, r.LifespanP90,
			fmtUSD(r.PeakNWP10USD), fmtUSD(r.PeakNWP50USD), fmtUSD(r.PeakNWP90USD),
			r.BurnoutPct, r.BankruptcyPct,
		)
	}
	b.WriteString("\n")
	return b.String()
}
