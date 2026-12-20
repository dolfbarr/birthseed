package main

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"sync"
	"time"

	"birthseed/internal/domain/modern"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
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

// AllMacroRegionsMC enumerates all 7 Birthseed macro-regions for non-Core-6 geographic stratification.
var AllMacroRegionsMC = []string{
	"north_america",
	"europe",
	"east_asia",
	"south_southeast_asia",
	"mena",
	"sub_saharan_africa",
	"latin_america_oceania",
}

// BaseFXHighThreshold isolates ultra-high-FX (>10,000 per USD) currencies to stress 128-bit SFC math.
const BaseFXHighThreshold = 10_000.0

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

// StratifiedMCSummary holds 4 WB tiers, 7 macro-regions, and BaseFX > 10,000 sovereign calibration reports.
type StratifiedMCSummary struct {
	Config             MonteCarloConfig
	Elapsed            time.Duration
	Tiers              map[IncomeTierID]StratifiedTierSummary
	Regions            map[string]StratifiedTierSummary
	HighFXResult       StratifiedTierSummary
	HighFXCountries    int
	ConservationErrors int
	NaNOrPanicErrors   int
}

type stratJob struct {
	cohort  int // 0=tier, 1=region, 2=highFX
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

func buildStratifiedTargets() (map[IncomeTierID][]stratifiedTarget, map[string][]stratifiedTarget, []stratifiedTarget) {
	_ = sim.EnsureEmbeddedModernHydrated()
	countries, cities, _, _ := storage.DefaultFullEarthDataset()

	citiesByISO := make(map[string][]storage.WorldCityRecord, len(countries))
	for _, ci := range cities {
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
	regBuckets := make(map[string][]stratifiedTarget, len(AllMacroRegionsMC))
	for _, reg := range AllMacroRegionsMC {
		regBuckets[reg] = nil
	}
	var highFXTargets []stratifiedTarget

	for _, c := range sortedCountries {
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
		tgt := stratifiedTarget{
			ISO3:      c.ISO3,
			CityID:    pickedCity,
			GDPPerCap: c.GDPPerCapitaUSD,
			Tier:      tier,
		}
		if c.BaseFX > BaseFXHighThreshold {
			highFXTargets = append(highFXTargets, tgt)
		}
		if core6ISO3Set[c.ISO3] {
			continue
		}
		buckets[tier] = append(buckets[tier], tgt)
		if _, knownReg := regBuckets[c.Region]; knownReg {
			regBuckets[c.Region] = append(regBuckets[c.Region], tgt)
		}
	}
	return buckets, regBuckets, highFXTargets
}

func buildNonCore6IncomeBuckets() map[IncomeTierID][]stratifiedTarget {
	buckets, _, _ := buildStratifiedTargets()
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

// RunStratifiedMonteCarlo executes parallel deterministic simulations across 4 WB income strata,
// all 7 macro-regions, and all sovereign BaseFX > 10,000 currencies from storage.DefaultFullEarthDataset().
func RunStratifiedMonteCarlo(cfg MonteCarloConfig) StratifiedMCSummary {
	tierSeeds := cfg.Seeds
	if tierSeeds < 1 {
		tierSeeds = 1
	}
	if tierSeeds > 20 {
		tierSeeds = 20
	}
	regSeeds := tierSeeds
	if regSeeds <= 2 {
		regSeeds = 1
	} else if regSeeds > 12 {
		regSeeds = 12
	}
	workers := cfg.Workers
	if workers < 1 {
		workers = 1
	}
	start := time.Now()

	buckets, regBuckets, highFXTargets := buildStratifiedTargets()
	numTiers := len(AllIncomeTiers)
	numRegions := len(AllMacroRegionsMC)
	highFXPerCountry := 2
	if cfg.Seeds <= 2 {
		highFXPerCountry = 1
	}
	highFXSeeds := len(highFXTargets) * highFXPerCountry

	results := make([][]StratifiedRunResult, numTiers)
	for i := range numTiers {
		results[i] = make([]StratifiedRunResult, tierSeeds)
	}
	regResults := make([][]StratifiedRunResult, numRegions)
	for i := range numRegions {
		regResults[i] = make([]StratifiedRunResult, regSeeds)
	}
	highFXResults := make([]StratifiedRunResult, highFXSeeds)

	totalJobs := numTiers*tierSeeds + numRegions*regSeeds + highFXSeeds
	jobs := make(chan stratJob, totalJobs)
	for tIdx, tier := range AllIncomeTiers {
		targets := buckets[tier]
		if len(targets) == 0 {
			continue
		}
		for sIdx := range tierSeeds {
			tgt := targets[sIdx%len(targets)]
			jobs <- stratJob{
				cohort:  0,
				tierIdx: tIdx,
				seedIdx: sIdx,
				target:  tgt,
				seed:    uint64(50_000 + tIdx*1_000 + sIdx + 1),
			}
		}
	}
	for rIdx, reg := range AllMacroRegionsMC {
		targets := regBuckets[reg]
		if len(targets) == 0 {
			continue
		}
		for sIdx := range regSeeds {
			tgt := targets[sIdx%len(targets)]
			jobs <- stratJob{
				cohort:  1,
				tierIdx: rIdx,
				seedIdx: sIdx,
				target:  tgt,
				seed:    uint64(60_000 + rIdx*1_000 + sIdx + 1),
			}
		}
	}
	if len(highFXTargets) > 0 {
		for sIdx := range highFXSeeds {
			tgt := highFXTargets[sIdx%len(highFXTargets)]
			jobs <- stratJob{
				cohort:  2,
				tierIdx: 0,
				seedIdx: sIdx,
				target:  tgt,
				seed:    uint64(70_000 + sIdx + 1),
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
				res := runSingleStratifiedLife(j.target, j.seed)
				switch j.cohort {
				case 0:
					results[j.tierIdx][j.seedIdx] = res
				case 1:
					regResults[j.tierIdx][j.seedIdx] = res
				default:
					highFXResults[j.seedIdx] = res
				}
			}
		}()
	}
	wg.Wait()

	summary := StratifiedMCSummary{
		Config:          MonteCarloConfig{Seeds: tierSeeds, Workers: workers},
		Elapsed:         time.Since(start),
		Tiers:           make(map[IncomeTierID]StratifiedTierSummary, numTiers),
		Regions:         make(map[string]StratifiedTierSummary, numRegions),
		HighFXCountries: len(highFXTargets),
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
	for rIdx, reg := range AllMacroRegionsMC {
		if len(regBuckets[reg]) == 0 {
			summary.Regions[reg] = StratifiedTierSummary{Tier: IncomeTierID(reg)}
			continue
		}
		s := aggregateStratifiedTierSummary(IncomeTierID(reg), regResults[rIdx])
		summary.Regions[reg] = s
		summary.ConservationErrors += s.ConservationErrors
		summary.NaNOrPanicErrors += s.NaNOrPanicErrors
	}
	if len(highFXTargets) > 0 {
		hs := aggregateStratifiedTierSummary("high_fx", highFXResults)
		summary.HighFXResult = hs
		summary.ConservationErrors += hs.ConservationErrors
		summary.NaNOrPanicErrors += hs.NaNOrPanicErrors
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
	for _, reg := range AllMacroRegionsMC {
		r, ok := s.Regions[reg]
		if !ok || r.Seeds == 0 {
			failures = append(failures, fmt.Sprintf("missing stratified macro-region %s results", reg))
			continue
		}
		if r.LifespanP90 > 105.5 {
			failures = append(failures, fmt.Sprintf("stratified macro-region %s Lifespan P90 %.1fy exceeds 105.5y mortality ceiling", reg, r.LifespanP90))
		}
		minLife := 52.0
		if reg == "sub_saharan_africa" {
			minLife = 42.0
		}
		if r.Seeds >= 6 {
			if r.LifespanP50 < minLife || r.LifespanP50 > 105.0 {
				failures = append(failures, fmt.Sprintf("stratified macro-region %s Lifespan P50 %.1fy outside [%.0f, 105] window", reg, r.LifespanP50, minLife))
			}
			if r.BankruptcyPct > 35.0 {
				failures = append(failures, fmt.Sprintf("stratified macro-region %s bankruptcy %.1f%% exceeds 35.0%% ceiling", reg, r.BankruptcyPct))
			}
		}
	}
	if s.HighFXResult.Seeds == 0 {
		failures = append(failures, "missing BaseFX > 10,000 sovereign cohort results")
	} else {
		if s.HighFXResult.LifespanP90 > 105.5 {
			failures = append(failures, fmt.Sprintf("BaseFX > 10,000 cohort Lifespan P90 %.1fy exceeds 105.5y mortality ceiling", s.HighFXResult.LifespanP90))
		}
		if s.HighFXResult.Seeds >= 10 {
			if s.HighFXResult.LifespanP50 < 48.0 || s.HighFXResult.LifespanP50 > 105.0 {
				failures = append(failures, fmt.Sprintf("BaseFX > 10,000 cohort Lifespan P50 %.1fy outside [48, 105] window", s.HighFXResult.LifespanP50))
			}
			if s.HighFXResult.BankruptcyPct > 35.0 {
				failures = append(failures, fmt.Sprintf("BaseFX > 10,000 cohort bankruptcy %.1f%% exceeds 35.0%% ceiling", s.HighFXResult.BankruptcyPct))
			}
		}
	}
	return failures
}

// FormatStratifiedMCMarkdown renders Section 12 Stratified Non-Core-6, 7-Region, and High-FX MC telemetry to Markdown.
func FormatStratifiedMCMarkdown(s StratifiedMCSummary) string {
	var b bytes.Buffer
	b.WriteString("## 12. Stratified Non-Core-6 Regional Income-Tier Monte Carlo Summary\n\n")
	_, _ = fmt.Fprintf(&b, "- **Sample Size**: `%d` seeds × `%d` WB income tiers (`%d` lives), 7 macro-regions, and %d `BaseFX > 10,000` nations in `%s` (`workers=%d`)\n",
		s.Config.Seeds, len(AllIncomeTiers), s.Config.Seeds*len(AllIncomeTiers), s.HighFXCountries, s.Elapsed.Round(time.Millisecond), s.Config.Workers)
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
	b.WriteString("\n### 12.1 7-Macro-Region Non-Core-6 Stratification\n\n")
	b.WriteString("| Macro-Region | Countries | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Burnout% | Bankrupt% |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: |\n")
	for _, reg := range AllMacroRegionsMC {
		r := s.Regions[reg]
		_, _ = fmt.Fprintf(&b, "| `%s` | %d | %.1f / %.1f / %.1f | %s / %s / %s | %.1f%% | %.1f%% |\n",
			reg, r.CountriesSampled,
			r.LifespanP10, r.LifespanP50, r.LifespanP90,
			fmtUSD(r.PeakNWP10USD), fmtUSD(r.PeakNWP50USD), fmtUSD(r.PeakNWP90USD),
			r.BurnoutPct, r.BankruptcyPct,
		)
	}
	b.WriteString("\n### 12.2 `BaseFX > 10,000` Sovereign Currency Stress Cohort\n\n")
	b.WriteString("| Cohort | Countries | Seeds | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Burnout% | Bankrupt% |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	hr := s.HighFXResult
	_, _ = fmt.Fprintf(&b, "| `BaseFX > 10,000` (`IDN/VNM/UZB/LBN/IRN/SYR/LAO`) | %d | %d | %.1f / %.1f / %.1f | %s / %s / %s | %.1f%% | %.1f%% |\n\n",
		hr.CountriesSampled, hr.Seeds,
		hr.LifespanP10, hr.LifespanP50, hr.LifespanP90,
		fmtUSD(hr.PeakNWP10USD), fmtUSD(hr.PeakNWP50USD), fmtUSD(hr.PeakNWP90USD),
		hr.BurnoutPct, hr.BankruptcyPct,
	)
	return b.String()
}
