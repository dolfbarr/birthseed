package main

import (
	"bytes"
	"cmp"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
	"birthseed/internal/systems/business"
	"birthseed/internal/systems/household"
	"birthseed/packs"
)

type cityIncomeMetrics struct {
	City          packs.CityDef
	Country       packs.CountryDef
	CityName      string
	ShortLabel    string
	CurrencySym   string
	BaseFX        float64
	MedianLocal   kernel.Amount
	MedianUSD     float64
	EntryGrossUSD float64
	EntryNetUSD   float64
	MidGrossUSD   float64
	MidNetUSD     float64
	MaxGrossUSD   float64
	MaxNetUSD     float64
	Peak10YGross  float64
	Peak10YNet    float64
	GlobalRemNet  float64
	FrugalUSD     float64
	ModestUSD     float64
	OwnerModest   float64
	ComfortUSD    float64
	LuxuryUSD     float64
}

type businessPoint struct {
	Headcount   int
	SeedUSD     float64
	GMSalaryUSD float64
	RevBaseUSD  float64
	NetBaseUSD  float64
	ExitBaseUSD float64
	RevPeakUSD  float64
	NetPeakUSD  float64
	ExitPeakUSD float64
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}

func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("balance", flag.ContinueOnError)
	fs.SetOutput(out)
	outPath := fs.String("out", "docs/design/BALANCE_CURVES_AND_CEILINGS.md", "output Markdown path for generated balance charts and tables")
	mcFlag := fs.Bool("mc", false, "run parallel 7-archetype Monte Carlo calibration verification")
	apMcFlag := fs.Bool("autopilot-mc", false, "run parallel 5-preset Autopilot Monte Carlo verification")
	calCIFlag := fs.Bool("calibrate-ci", false, "run N-sample empirical population-moment calibration CI gate")
	nFlag := fs.Int("n", 10000, "cohort sample size per check in -calibrate-ci mode")
	seedsFlag := fs.Int("seeds", 200, "seeds per archetype in -mc mode")
	workersFlag := fs.Int("workers", 8, "parallel workers in -mc mode")
	strictFlag := fs.Bool("strict", false, "exit 1 if any Monte Carlo strict calibration invariant fails")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	bundle, err := packs.LoadEmbeddedModern()
	if err != nil {
		_, _ = fmt.Fprintf(out, "load modern pack: %v\n", err)
		return 1
	}

	md := BuildReport(bundle)
	var strictViolations []string
	var stratSum *StratifiedMCSummary
	if *mcFlag {
		mcSum := RunMonteCarlo(MonteCarloConfig{Seeds: *seedsFlag, Workers: *workersFlag})
		md += "\n" + FormatMonteCarloMarkdown(mcSum)
		_, _ = fmt.Fprintf(out, "Monte Carlo (%d seeds x %d archetypes, elapsed %s): conservationErr=%d nanErr=%d\n",
			mcSum.Config.Seeds, len(AllArchetypes), mcSum.Elapsed.Round(1_000_000), mcSum.ConservationErrors, mcSum.NaNOrPanicErrors)
		for _, arch := range AllArchetypes {
			r := mcSum.Archetypes[arch]
			_, _ = fmt.Fprintf(out, "  %-24s life=%.1f/%.1f/%.1f peakNW=%s/%s/%s burnout=%.1f%% bankrupt=%.1f%% maxRung=%.1f\n",
				arch, r.LifespanP10, r.LifespanP50, r.LifespanP90,
				fmtUSD(r.PeakNWP10USD), fmtUSD(r.PeakNWP50USD), fmtUSD(r.PeakNWP90USD),
				r.BurnoutPct, r.BankruptcyPct, r.MaxRungP50)
		}
		if *strictFlag {
			strictViolations = append(strictViolations, EvaluateMonteCarloStrict(mcSum)...)
		}

		ss := RunStratifiedMonteCarlo(MonteCarloConfig{Seeds: *seedsFlag, Workers: *workersFlag})
		stratSum = &ss
		_, _ = fmt.Fprintf(out, "Stratified Non-Core-6 MC (%d seeds x %d tiers, elapsed %s): conservationErr=%d nanErr=%d\n",
			ss.Config.Seeds, len(AllIncomeTiers), ss.Elapsed.Round(1_000_000), ss.ConservationErrors, ss.NaNOrPanicErrors)
		for _, tier := range AllIncomeTiers {
			r := ss.Tiers[tier]
			_, _ = fmt.Fprintf(out, "  %-24s cty=%d life=%.1f/%.1f/%.1f peakNW=%s/%s/%s burnout=%.1f%% bankrupt=%.1f%%\n",
				tier, r.CountriesSampled, r.LifespanP10, r.LifespanP50, r.LifespanP90,
				fmtUSD(r.PeakNWP10USD), fmtUSD(r.PeakNWP50USD), fmtUSD(r.PeakNWP90USD),
				r.BurnoutPct, r.BankruptcyPct)
		}
		for _, reg := range AllMacroRegionsMC {
			r := ss.Regions[reg]
			_, _ = fmt.Fprintf(out, "  region:%-17s cty=%d life=%.1f/%.1f/%.1f peakNW=%s/%s/%s bankrupt=%.1f%%\n",
				reg, r.CountriesSampled, r.LifespanP10, r.LifespanP50, r.LifespanP90,
				fmtUSD(r.PeakNWP10USD), fmtUSD(r.PeakNWP50USD), fmtUSD(r.PeakNWP90USD),
				r.BankruptcyPct)
		}
		hr := ss.HighFXResult
		_, _ = fmt.Fprintf(out, "  high_fx(>10k)            cty=%d life=%.1f/%.1f/%.1f peakNW=%s/%s/%s bankrupt=%.1f%%\n",
			hr.CountriesSampled, hr.LifespanP10, hr.LifespanP50, hr.LifespanP90,
			fmtUSD(hr.PeakNWP10USD), fmtUSD(hr.PeakNWP50USD), fmtUSD(hr.PeakNWP90USD),
			hr.BankruptcyPct)
		if *strictFlag {
			strictViolations = append(strictViolations, EvaluateStratifiedStrict(ss)...)
		}
	}
	if *apMcFlag {
		apSum := RunAutopilotMonteCarlo(MonteCarloConfig{Seeds: *seedsFlag, Workers: *workersFlag})
		md += "\n" + FormatAutopilotMCMarkdown(apSum)
		_, _ = fmt.Fprintf(out, "Autopilot Monte Carlo (%d seeds x %d presets, elapsed %s): conservationErr=%d nanErr=%d\n",
			apSum.Config.Seeds, len(AllAutopilotPresetsMC), apSum.Elapsed.Round(1_000_000), apSum.ConservationErrors, apSum.NaNOrPanicErrors)
		for _, preset := range AllAutopilotPresetsMC {
			r := apSum.Presets[preset]
			_, _ = fmt.Fprintf(out, "  %-20s life=%.1f/%.1f/%.1f peakNW=%s/%s/%s burnout=%.1f%% bankrupt=%.1f%% maxRung=%.1f deg=%.1f%% biz=%.1f%%\n",
				preset, r.LifespanP10, r.LifespanP50, r.LifespanP90,
				fmtUSD(r.PeakNWP10USD), fmtUSD(r.PeakNWP50USD), fmtUSD(r.PeakNWP90USD),
				r.BurnoutPct, r.BankruptcyPct, r.MaxRungP50, r.DegreePct, r.BusinessPct)
		}
		if *strictFlag {
			strictViolations = append(strictViolations, EvaluateAutopilotStrict(apSum)...)
		}
	}
	if *calCIFlag {
		empSum := RunEmpiricalCalibrationCI(bundle, *nFlag, *workersFlag)
		md += "\n" + FormatEmpiricalCIMarkdown(empSum)
		_, _ = fmt.Fprintf(out, "Empirical CI (N=%d x %d moments, elapsed %s):\n",
			empSum.SampleSize, len(empSum.Moments), empSum.Elapsed.Round(1_000_000))
		for _, m := range empSum.Moments {
			status := "PASS"
			if !m.Passed {
				status = "FAIL"
			}
			_, _ = fmt.Fprintf(out, "  %-28s [%-4s] measured=%7.2f%s (%s)\n",
				m.Name, status, m.Measured, m.Unit, m.Detail)
		}
		if *strictFlag {
			strictViolations = append(strictViolations, EvaluateEmpiricalCIStrict(empSum)...)
		}
	}
	if stratSum != nil {
		md += "\n" + FormatStratifiedMCMarkdown(*stratSum)
	}

	dir := filepath.Dir(*outPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			_, _ = fmt.Fprintf(out, "mkdir %s: %v\n", dir, err)
			return 1
		}
	}
	if err := os.WriteFile(*outPath, []byte(md), 0o600); err != nil {
		_, _ = fmt.Fprintf(out, "write %s: %v\n", *outPath, err)
		return 1
	}
	_, _ = fmt.Fprintf(out, "wrote balance report (%d bytes) to %s\n", len(md), *outPath)
	if len(strictViolations) > 0 {
		for _, v := range strictViolations {
			_, _ = fmt.Fprintf(out, "STRICT FAIL: %s\n", v)
		}
		return 1
	}
	return 0
}

// BuildReport computes all balance ceilings, curves, Mermaid xychart-beta figures,
// and tuning tables directly from the loaded pack definitions and simulation formulas.
func BuildReport(bundle *packs.LoadedBundle) string {
	var b bytes.Buffer

	metrics := computeCityMetrics(bundle)
	careers := sortedCareersByMinEdu(bundle)
	items := sortedItemsByPrice(bundle)

	b.WriteString("# Birthseed Balance Curves & Ceilings\n\n")
	b.WriteString("Auto-generated from live `packs/modern-2026` YAML definitions and simulation formulas via `make balance` (`tools/balance/main.go`).\n")
	b.WriteString("Edit any parameter in the [Tweakable Balance Knobs Index](#7-tweakable-balance-knobs-index) and rerun `make balance` to refresh all charts and tables.\n\n")
	_, _ = fmt.Fprintf(&b, "- **Pack SimHash**: `%s`\n", bundle.SimPackHash()[:16])
	_, _ = fmt.Fprintf(&b, "- **Scope**: %d countries, %d cities, %d careers, %d sectors, %d faculties, %d durable items, %d storylets\n\n",
		len(bundle.Countries), len(bundle.Cities), len(bundle.Careers), len(bundle.Sectors), len(bundle.Faculties), len(bundle.Items), len(bundle.Storylets))

	writeIncomeSection(&b, bundle, metrics, careers)
	writeLivingCostSection(&b, metrics)
	writeBusinessSection(&b, bundle)
	writeEducationSection(&b, bundle, careers, items)
	writeStressHealthSection(&b)
	writeOpportunityPacingSection(&b)
	writeKnobsIndexSection(&b)
	writeOpenDataCountryBaselinesSection(&b)

	return b.String()
}

func computeCityMetrics(bundle *packs.LoadedBundle) []cityIncomeMetrics {
	minMult, midMult, maxMult := careerMultipliers(bundle)
	ws := &kernel.WorldState{RedenomFactor: map[kernel.ResourceID]float64{}}

	// Reference NYC monthly gross for Global Remote (0.85x geo-COLA).
	nycGrossUSD := 0.0
	if nyc, ok := bundle.Cities["modern:city:nyc"]; ok {
		nycGrossUSD = toUSD(nyc.MedianFormalWage, 1.0) * maxMult
	}

	out := make([]cityIncomeMetrics, 0, len(bundle.Cities))
	for _, city := range bundle.CityList() {
		country, ok := bundle.Countries[city.CountryID]
		if !ok {
			continue
		}
		res := bundle.Resources[country.Currency]
		fx := res.BaseFX
		if fx <= 0 {
			fx = 1.0
		}
		sym := res.Symbol
		if sym == "" {
			sym = string(country.Currency)
		}
		cityName := renderKey(bundle, city.NameKey, city.ID)
		shortLabel := shortCityLabel(cityName)

		medUSD := toUSD(city.MedianFormalWage, fx)
		taxRegime := "progressive_oecd"
		if country.ISO3 == "SGP" {
			taxRegime = "territorial"
		}
		netAfterPIT := func(grossUSD float64) float64 {
			grossLocal := kernel.Amount(math.Round(grossUSD * fx * 100.0))
			taxLocal, _ := modern.ComputeProgressivePIT(grossLocal, city.MedianFormalWage, country.IncomeTaxRate, taxRegime)
			return toUSD(grossLocal-taxLocal, fx)
		}
		// Empirically tapered 10y merit progression: +5% yrs 1-3, +3% yrs 4-7, +2% yrs 8-10 (capped at 1.65x role base).
		merit10Y := math.Min((1.05*1.05*1.05)*(1.03*1.03*1.03*1.03)*(1.02*1.02*1.02), 1.65)

		entryGross := medUSD * minMult
		midGross := medUSD * midMult
		maxGross := medUSD * maxMult
		peak10Y := maxGross * merit10Y

		globalGross := maxGross
		if nycGrossUSD > 0 && country.ISO3 != "USA" {
			geoMult := modern.RemoteGeoLocalizationMult(modern.RemoteGlobal, medUSD, nycGrossUSD)
			globalGross = nycGrossUSD * geoMult
		}

		cc := modern.CountryComponent{
			Currency:        country.Currency,
			CPIIndex:        1.0,
			TaxRegime:       taxRegime,
			MedianWageLocal: city.MedianFormalWage,
			IncomeTaxRate:   country.IncomeTaxRate,
		}
		cityComp := modern.CityComponent{
			MedianFormalWage: city.MedianFormalWage,
			RentIndex:        city.RentIndex,
			CostOfLivingMult: city.CostOfLivingMult,
		}

		frugalUSD := livingCostUSD(ws, cityComp, cc, modern.LifestyleFrugal, false, fx)
		modestUSD := livingCostUSD(ws, cityComp, cc, modern.LifestyleModest, false, fx)
		ownerModestUSD := livingCostUSD(ws, cityComp, cc, modern.LifestyleModest, true, fx)
		comfortUSD := livingCostUSD(ws, cityComp, cc, modern.LifestyleComfortable, false, fx)
		luxuryUSD := livingCostUSD(ws, cityComp, cc, modern.LifestyleLuxury, false, fx)

		out = append(out, cityIncomeMetrics{
			City:          city,
			Country:       country,
			CityName:      cityName,
			ShortLabel:    shortLabel,
			CurrencySym:   sym,
			BaseFX:        fx,
			MedianLocal:   city.MedianFormalWage,
			MedianUSD:     medUSD,
			EntryGrossUSD: entryGross,
			EntryNetUSD:   netAfterPIT(entryGross),
			MidGrossUSD:   midGross,
			MidNetUSD:     netAfterPIT(midGross),
			MaxGrossUSD:   maxGross,
			MaxNetUSD:     netAfterPIT(maxGross),
			Peak10YGross:  peak10Y,
			Peak10YNet:    netAfterPIT(peak10Y),
			GlobalRemNet:  netAfterPIT(globalGross),
			FrugalUSD:     frugalUSD,
			ModestUSD:     modestUSD,
			OwnerModest:   ownerModestUSD,
			ComfortUSD:    comfortUSD,
			LuxuryUSD:     luxuryUSD,
		})
	}

	slices.SortFunc(out, func(a, b cityIncomeMetrics) int {
		return cmp.Compare(b.MedianUSD, a.MedianUSD)
	})
	return out
}

func livingCostUSD(ws *kernel.WorldState, city modern.CityComponent, cc modern.CountryComponent, tier string, ownsPrimary bool, fx float64) float64 {
	pc := modern.PersonComponent{AgeYears: 25, LifestyleTier: tier}
	_, _, totalLocal := household.EstimateMonthlyLivingCost(ws, city, cc, pc, ownsPrimary)
	return toUSD(totalLocal, fx)
}

func careerMultipliers(bundle *packs.LoadedBundle) (minMult, midMult, maxMult float64) {
	minMult = 0.72
	midMult = 1.55
	maxMult = 2.40
	careers := bundle.CareerList()
	if len(careers) == 0 {
		return minMult, midMult, maxMult
	}
	minMult = careers[0].WageMult
	maxMult = careers[0].WageMult
	for _, c := range careers {
		if c.WageMult < minMult {
			minMult = c.WageMult
		}
		if c.WageMult > maxMult {
			maxMult = c.WageMult
		}
		if c.ID == "software_engineer" {
			midMult = c.WageMult
		}
	}
	return minMult, midMult, maxMult
}

func writeIncomeSection(b *bytes.Buffer, bundle *packs.LoadedBundle, metrics []cityIncomeMetrics, careers []modern.CareerDef) {
	b.WriteString("## 1. Career Income Ceilings by City (USD)\n\n")
	b.WriteString("Job salary formula (`internal/sim/commands_modern.go`): `MonthlySalary = MedianFormalWage * WageMult * COLA * (CPI / Redenom)`, with BLS/OECD-calibrated seniority-tapered annual merit raises (`+5%` yrs 1–3, `+3%` yrs 4–7, `+2%` yrs 8+, hard-capped at `1.65x` role starting wage) when `Performance >= 70` (`internal/systems/career/system.go`).\n")
	b.WriteString("Cross-border `Global Remote` roles apply a `0.85x` geo-COLA adjustment and are taxed at the character's tax residency country.\n\n")

	labels := make([]string, 0, len(metrics))
	entryVals := make([]int, 0, len(metrics))
	midVals := make([]int, 0, len(metrics))
	maxVals := make([]int, 0, len(metrics))
	peakVals := make([]int, 0, len(metrics))
	maxY := 1000
	for _, m := range metrics {
		labels = append(labels, fmt.Sprintf("%q", m.ShortLabel))
		entryVals = append(entryVals, int(math.Round(m.EntryGrossUSD)))
		midVals = append(midVals, int(math.Round(m.MidGrossUSD)))
		maxVals = append(maxVals, int(math.Round(m.MaxGrossUSD)))
		p := int(math.Round(m.Peak10YGross))
		peakVals = append(peakVals, p)
		if p > maxY {
			maxY = p
		}
	}
	yCap := roundUpAxis(maxY, 5000)

	b.WriteString("```mermaid\n")
	b.WriteString("xychart-beta\n")
	b.WriteString("    title \"Monthly Gross Career Income by City (USD)\"\n")
	_, _ = fmt.Fprintf(b, "    x-axis [%s]\n", strings.Join(labels, ", "))
	_, _ = fmt.Fprintf(b, "    y-axis \"Monthly Gross USD\" 0 --> %d\n", yCap)
	_, _ = fmt.Fprintf(b, "    bar [%s]\n", joinInts(maxVals))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(peakVals))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(midVals))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(entryVals))
	b.WriteString("```\n\n")
	b.WriteString("*Series*: **Bars** = Max Hiring Salary (`2.40x` Principal Architect); **Top line** = 10-Year Tapered Merit Peak (`2.40x * 1.384 = 3.32x`, role cap `1.65x = 3.96x`); **Middle line** = Mid-Career (`1.55x` Software Engineer); **Bottom line** = Entry (`0.72x` Retail Associate).\n\n")

	b.WriteString("### City Salary & After-Tax Ceiling Table\n\n")
	b.WriteString("| City | Country | Income Tax | Median Wage / mo | Entry Net / mo | Mid Net / mo | Max Hire Net / mo | 10y Peak Gross / yr | 10y Peak Net / yr | NYC Global Remote Net / mo |\n")
	b.WriteString("| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, m := range metrics {
		_, _ = fmt.Fprintf(b, "| %s | %s | %.0f%% | %s | %s | %s | %s | %s | %s | %s |\n",
			m.CityName,
			m.Country.ISO3,
			m.Country.IncomeTaxRate*100,
			fmtUSD(m.MedianUSD),
			fmtUSD(m.EntryNetUSD),
			fmtUSD(m.MidNetUSD),
			fmtUSD(m.MaxNetUSD),
			fmtUSD(m.Peak10YGross*12),
			fmtUSD(m.Peak10YNet*12),
			fmtUSD(m.GlobalRemNet),
		)
	}
	b.WriteString("\n### Career Ladder Specifications (`packs/modern-2026/careers.yaml`)\n\n")
	b.WriteString("| Career | Track | Grade | Degree | Min Edu | Wage Mult | Bandwidth | Remote Tier | NYC Gross / mo | Berlin Gross / mo | Lagos Gross / mo |\n")
	b.WriteString("| --- | --- | --- | --- | ---: | ---: | ---: | --- | ---: | ---: | ---: |\n")
	nycMed := cityMedianUSD(bundle, "modern:city:nyc")
	berMed := cityMedianUSD(bundle, "modern:city:berlin")
	lagMed := cityMedianUSD(bundle, "modern:city:lagos")
	for _, c := range careers {
		name := renderKey(bundle, c.NameKey, c.ID)
		deg := c.RequiredDegree
		if deg == "" {
			deg = "-"
		}
		track := c.TrackID
		if track == "" {
			track = c.SectorID
		}
		grade := renderKey(bundle, c.GradeKey, "")
		if grade == "" {
			switch c.Rung {
			case 1:
				grade = "Entry"
			case 2:
				grade = "Middle"
			case 3:
				grade = "Senior"
			case 4:
				grade = "Lead"
			default:
				grade = "Executive"
			}
		}
		switch c.Branch {
		case modern.BranchIC:
			grade = "IC · " + grade
		case modern.BranchManagement:
			grade = "Mgmt · " + grade
		}
		_, _ = fmt.Fprintf(b, "| %s | `%s` | %s | `%s` | %.0f | %.2fx | %d | `%s` | %s | %s | %s |\n",
			name, track, grade, deg, c.MinEducation, c.WageMult, c.BandwidthCost, c.RemoteTier,
			fmtUSD(nycMed*c.WageMult), fmtUSD(berMed*c.WageMult), fmtUSD(lagMed*c.WageMult))
	}
	b.WriteString("\n")
}

func writeLivingCostSection(b *bytes.Buffer, metrics []cityIncomeMetrics) {
	b.WriteString("## 2. Living Costs vs Net Income by City & Lifestyle\n\n")
	b.WriteString("Computed directly via `household.EstimateMonthlyLivingCost` (`internal/systems/household/system.go`): ")
	b.WriteString("`Rent = 0.34 * clamp(RentIndex, 0.70, 1.85) * HouseTier * MedianWage`, `Living = 0.28 * clamp(CoL, 0.70, 1.85) * FoodTier * MedianWage`. ")
	b.WriteString("Owning a primary home reduces the housing factor by `75%` (`HouseTier *= 0.25`).\n\n")

	labels := make([]string, 0, len(metrics))
	modestVals := make([]int, 0, len(metrics))
	luxuryVals := make([]int, 0, len(metrics))
	midNetVals := make([]int, 0, len(metrics))
	maxY := 1000
	for _, m := range metrics {
		labels = append(labels, fmt.Sprintf("%q", m.ShortLabel))
		mod := int(math.Round(m.ModestUSD))
		lux := int(math.Round(m.LuxuryUSD))
		mid := int(math.Round(m.MidNetUSD))
		modestVals = append(modestVals, mod)
		luxuryVals = append(luxuryVals, lux)
		midNetVals = append(midNetVals, mid)
		if lux > maxY {
			maxY = lux
		}
		if mid > maxY {
			maxY = mid
		}
	}
	yCap := roundUpAxis(maxY, 2000)

	b.WriteString("```mermaid\n")
	b.WriteString("xychart-beta\n")
	b.WriteString("    title \"Monthly Living Expenses vs Mid-Career Net Income (USD)\"\n")
	_, _ = fmt.Fprintf(b, "    x-axis [%s]\n", strings.Join(labels, ", "))
	_, _ = fmt.Fprintf(b, "    y-axis \"USD per Month\" 0 --> %d\n", yCap)
	_, _ = fmt.Fprintf(b, "    bar [%s]\n", joinInts(modestVals))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(luxuryVals))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(midNetVals))
	b.WriteString("```\n\n")
	b.WriteString("*Series*: **Bars** = Modest Monthly Living Cost (renter); **Line 1** = Luxury Monthly Living Cost; **Line 2** = Software Engineer (`1.55x`) After-Tax Net Monthly Income.\n\n")

	b.WriteString("| City | Frugal / mo | Modest / mo | Modest (Owner) / mo | Comfortable / mo | Luxury / mo | Entry Net - Frugal | Mid Net - Modest | Max Net - Luxury |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, m := range metrics {
		_, _ = fmt.Fprintf(b, "| %s | %s | %s | %s | %s | %s | %s | %s | %s |\n",
			m.CityName,
			fmtUSD(m.FrugalUSD),
			fmtUSD(m.ModestUSD),
			fmtUSD(m.OwnerModest),
			fmtUSD(m.ComfortUSD),
			fmtUSD(m.LuxuryUSD),
			fmtSignedUSD(m.EntryNetUSD-m.FrugalUSD),
			fmtSignedUSD(m.MidNetUSD-m.ModestUSD),
			fmtSignedUSD(m.MaxNetUSD-m.LuxuryUSD),
		)
	}
	b.WriteString("\n")
}

func writeBusinessSection(b *bytes.Buffer, bundle *packs.LoadedBundle) {
	b.WriteString("## 3. Business Cashflow & Equity Exit Ceilings (`4x TTM EBITDA`)\n\n")
	b.WriteString("Simulated from exact `internal/systems/business/system.go` formulas: `Payroll = Headcount * MedianWage + (1.6 * MedianWage if GM)`, ")
	b.WriteString("`RevMult = clamp((1.15 + 2*GDP + SectorBonus) * Productivity * PriceMult * MktBoost - 0.0005*Headcount, 0.40, 3.20)`, ")
	b.WriteString("corporate tax `= 0.60 * Country.IncomeTaxRate`, and anti-spike `EquityValue = 4 * CappedTTM_EBITDA + Cash - Debt` (`business.ComputeEquityValue`).\n")
	b.WriteString("Hard limits: Headcount `1..250`, Productivity `0.50..2.50`, max `2` self-managed businesses (`!HasGM`), unlimited GM-managed businesses, launch success odds clamped `[25%, 92%]`.\n\n")

	headcounts := []int{4, 10, 25, 50, 100, 250}
	nycPts := computeBusinessCurve(bundle, "modern:city:nyc", "tech", headcounts)
	berPts := computeBusinessCurve(bundle, "modern:city:berlin", "tech", headcounts)
	lagPts := computeBusinessCurve(bundle, "modern:city:lagos", "energy", headcounts)

	hcLabels := make([]string, 0, len(headcounts))
	nycNetK := make([]int, 0, len(headcounts))
	berNetK := make([]int, 0, len(headcounts))
	lagNetK := make([]int, 0, len(headcounts))
	nycExitM := make([]float64, 0, len(headcounts))
	berExitM := make([]float64, 0, len(headcounts))
	maxNetK := 50
	maxExitM := 5.0

	for i, hc := range headcounts {
		hcLabels = append(hcLabels, fmt.Sprintf("\"%d emp\"", hc))
		nn := int(math.Round(nycPts[i].NetPeakUSD / 1000.0))
		bn := int(math.Round(berPts[i].NetPeakUSD / 1000.0))
		ln := int(math.Round(lagPts[i].NetPeakUSD / 1000.0))
		nycNetK = append(nycNetK, nn)
		berNetK = append(berNetK, bn)
		lagNetK = append(lagNetK, ln)
		if nn > maxNetK {
			maxNetK = nn
		}
		ne := math.Round((nycPts[i].ExitPeakUSD/1_000_000.0)*10) / 10
		be := math.Round((berPts[i].ExitPeakUSD/1_000_000.0)*10) / 10
		nycExitM = append(nycExitM, ne)
		berExitM = append(berExitM, be)
		if ne > maxExitM {
			maxExitM = ne
		}
	}

	b.WriteString("```mermaid\n")
	b.WriteString("xychart-beta\n")
	b.WriteString("    title \"Mature Business Monthly Owner Dividend Ceiling (USD Thousands, Prod=2.5, GM Hired)\"\n")
	_, _ = fmt.Fprintf(b, "    x-axis [%s]\n", strings.Join(hcLabels, ", "))
	_, _ = fmt.Fprintf(b, "    y-axis \"Monthly Dividend ($K USD)\" 0 --> %d\n", roundUpAxis(maxNetK, 500))
	_, _ = fmt.Fprintf(b, "    bar [%s]\n", joinInts(nycNetK))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(berNetK))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(lagNetK))
	b.WriteString("```\n\n")
	b.WriteString("*Series*: **Bars** = NYC Tech; **Upper Line** = Berlin Tech; **Lower Line** = Lagos Energy (all at max `Productivity=2.5`, `Reinvest=0%` harvest mode, `HasGM=true`).\n\n")

	b.WriteString("```mermaid\n")
	b.WriteString("xychart-beta\n")
	b.WriteString("    title \"Mature Business Exit Valuation Ceiling (4x TTM EBITDA, $M USD)\"\n")
	_, _ = fmt.Fprintf(b, "    x-axis [%s]\n", strings.Join(hcLabels, ", "))
	_, _ = fmt.Fprintf(b, "    y-axis \"Exit Value ($M USD)\" 0 --> %d\n", roundUpAxis(int(math.Ceil(maxExitM)), 25))
	_, _ = fmt.Fprintf(b, "    bar [%s]\n", joinFloats1(nycExitM))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinFloats1(berExitM))
	b.WriteString("```\n\n")
	b.WriteString("*Series*: **Bars** = NYC Tech Exit (`$M USD`); **Line** = Berlin Tech Exit (`$M USD`).\n\n")

	b.WriteString("### Business Scaling Table (GM Hired, 0% Reinvest Harvest, Neutral Pricing/Marketing)\n\n")
	b.WriteString("| Benchmark | Seed Floor (`2x`) | GM Pay / mo | Headcount | Base Net / mo (`P=1.0`) | Base Exit (`4x`) | Peak Net / mo (`P=2.5`) | Peak Exit (`4x`) |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	writeBusinessRows(b, "NYC Tech", nycPts)
	writeBusinessRows(b, "Berlin Tech", berPts)
	writeBusinessRows(b, "Lagos Energy", lagPts)
	b.WriteString("\n")
}

func computeBusinessCurve(bundle *packs.LoadedBundle, cityID, sectorID string, headcounts []int) []businessPoint {
	city, ok := bundle.Cities[cityID]
	if !ok {
		return nil
	}
	country := bundle.Countries[city.CountryID]
	fx := bundle.Resources[country.Currency].BaseFX
	if fx <= 0 {
		fx = 1.0
	}
	secBonus := city.SectorBonuses[sectorID]
	gdp := country.InitGDP
	corpTaxRate := country.IncomeTaxRate * 0.60

	seedUSD := toUSD(city.MedianFormalWage*2, fx)
	gmUSD := toUSD(city.MedianFormalWage, fx) * 1.6

	pts := make([]businessPoint, 0, len(headcounts))
	for _, hc := range headcounts {
		revBase, netBase, exitBase := evalBusinessMonthly(city.MedianFormalWage, fx, gdp, secBonus, corpTaxRate, hc, 1.0)
		revPeak, netPeak, exitPeak := evalBusinessMonthly(city.MedianFormalWage, fx, gdp, secBonus, corpTaxRate, hc, 2.5)
		pts = append(pts, businessPoint{
			Headcount:   hc,
			SeedUSD:     seedUSD,
			GMSalaryUSD: gmUSD,
			RevBaseUSD:  revBase,
			NetBaseUSD:  netBase,
			ExitBaseUSD: exitBase,
			RevPeakUSD:  revPeak,
			NetPeakUSD:  netPeak,
			ExitPeakUSD: exitPeak,
		})
	}
	return pts
}

func evalBusinessMonthly(medianWage kernel.Amount, fx, gdp, secBonus, corpTaxRate float64, hc int, prod float64) (revUSD, netDivUSD, exitUSD float64) {
	revPayroll, _ := kernel.MulDiv(medianWage, int64(hc), 1)
	revMult := clampFloat((1.15+gdp*2.0+secBonus)*prod-float64(hc)*0.0005, 0.40, 3.20)
	revBps := int64(math.Round(revMult * 10_000))
	rev, _ := kernel.MulDiv(revPayroll, revBps, 10_000)

	gmPay, _ := kernel.MulDiv(medianWage, 16, 10)
	totalPayroll := revPayroll + gmPay
	ebitda := rev - totalPayroll
	if ebitda < 0 {
		ebitda = 0
	}
	taxAmt, _ := kernel.MulDiv(ebitda, int64(math.Round(corpTaxRate*10_000)), 10_000)
	div := ebitda - taxAmt

	fc := modern.FirmComponent{
		TrailingEBITDA: make([]kernel.Amount, 12),
	}
	for i := range fc.TrailingEBITDA {
		fc.TrailingEBITDA[i] = ebitda
	}
	eq := business.ComputeEquityValue(fc, 0)
	return toUSD(rev, fx), toUSD(div, fx), toUSD(eq, fx)
}

func writeBusinessRows(b *bytes.Buffer, label string, pts []businessPoint) {
	for _, p := range pts {
		_, _ = fmt.Fprintf(b, "| %s | %s | %s | %d | %s | %s | %s | %s |\n",
			label,
			fmtUSD(p.SeedUSD),
			fmtUSD(p.GMSalaryUSD),
			p.Headcount,
			fmtUSD(p.NetBaseUSD),
			fmtUSD(p.ExitBaseUSD),
			fmtUSD(p.NetPeakUSD),
			fmtUSD(p.ExitPeakUSD),
		)
	}
}

func writeEducationSection(b *bytes.Buffer, bundle *packs.LoadedBundle, careers []modern.CareerDef, items []kernel.ItemDef) {
	b.WriteString("## 4. Education Progression (`0-100`) & Gear Modifier Ceiling\n\n")
	b.WriteString("Deterministic monthly Education gains from birth (`Age 0`, `Edu = 0`, OECD/Eurostat/NCES calibrated):\n")
	b.WriteString("- **Schooling** (`internal/systems/household/system.go`): `+0.18 / month` for ages `6..17` (`+2.16 / yr` = `25.9` by Age 18 passively).\n")
	b.WriteString("- **Focus: Work Hard** (`age < 18`): `+0.10 / month` extra (`+0.28 / mo` total with school).\n")
	b.WriteString("- **Focus: Study & Learn**: `+0.16 / month` youth (`+0.34 / mo` with school = `~49` by Age 18, never 100 in high school), `+0.55 / month` adult (`+6.6 / yr`).\n\n")

	ages := []int{0, 6, 8, 10, 12, 14, 16, 18, 20, 22, 25, 30}
	ageLabels := make([]string, 0, len(ages))
	passive := make([]int, 0, len(ages))
	youthHard := make([]int, 0, len(ages))
	studyAll := make([]int, 0, len(ages))
	adultStudy := make([]int, 0, len(ages))

	for _, age := range ages {
		ageLabels = append(ageLabels, fmt.Sprintf("\"Age %d\"", age))
		passive = append(passive, int(math.Round(simulateEducation(age, "passive"))))
		youthHard = append(youthHard, int(math.Round(simulateEducation(age, "youth_hard"))))
		studyAll = append(studyAll, int(math.Round(simulateEducation(age, "study_all"))))
		adultStudy = append(adultStudy, int(math.Round(simulateEducation(age, "adult_study"))))
	}

	b.WriteString("```mermaid\n")
	b.WriteString("xychart-beta\n")
	b.WriteString("    title \"Base Education Stat Trajectory from Birth (Age 0 to 30, Cap 100)\"\n")
	_, _ = fmt.Fprintf(b, "    x-axis [%s]\n", strings.Join(ageLabels, ", "))
	b.WriteString("    y-axis \"Education Stat (0-100)\" 0 --> 100\n")
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(studyAll))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(youthHard))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(adultStudy))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(passive))
	b.WriteString("```\n\n")
	_, _ = fmt.Fprintf(b, "*Series (top to bottom)*: **Line 1** = Study & Learn from Age 6 (`%s` for 100); **Line 2** = Youth Work Hard from Age 6 (`%.0f` by Age 18); **Line 3** = Passive Schooling until 18, then Adult Study & Learn (`%s` for Principal `72`, `%s` for 100); **Line 4** = Passive Schooling only (`%.0f` flat from Age 18).\n\n",
		firstAgeReaching("study_all", 100),
		simulateEducation(18, "youth_hard"),
		firstAgeReaching("adult_study", 72),
		firstAgeReaching("adult_study", 100),
		simulateEducation(18, "passive"),
	)

	b.WriteString("### Education Milestones & Career Unlocks\n\n")
	b.WriteString("| Track | Age 12 | Age 16 | Age 18 | Age 20 | Age 22 | Unlocks SWE (`48`) | Unlocks Principal (`72`) | Hits `100` Cap |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |\n")
	tracks := []struct {
		Label string
		Mode  string
	}{
		{"Passive Schooling Only", "passive"},
		{"Passive -> Adult Study (18+)", "adult_study"},
		{"Youth Work Hard (6-17)", "youth_hard"},
		{"Study & Learn Continuous (6+)", "study_all"},
	}
	for _, t := range tracks {
		_, _ = fmt.Fprintf(b, "| %s | %.1f | %.1f | %.1f | %.1f | %.1f | %s | %s | %s |\n",
			t.Label,
			simulateEducation(12, t.Mode),
			simulateEducation(16, t.Mode),
			simulateEducation(18, t.Mode),
			simulateEducation(20, t.Mode),
			simulateEducation(22, t.Mode),
			firstAgeReaching(t.Mode, 48),
			firstAgeReaching(t.Mode, 72),
			firstAgeReaching(t.Mode, 100),
		)
	}

	b.WriteString("\n### Hidden RPG Aptitude & Soft-Cap Diminishing-Returns Envelope (`Age 6` to `Age 45`)\n\n")
	b.WriteString("Every character rolls 5 hidden birth attributes (`INT/PHY/CHA/WIL/LCK`, mean `10`, range `1..20`) plus `0..2` congenital traits (`internal/domain/modern/aptitude.go`, `internal/statsdb/aptitude.go`).\n")
	b.WriteString("Above personal `SoftCap = clamp(30 + 3.2*Attr, 35, 94)`, monthly gains smoothly decay via `1 / (1 + ((S - SoftCap) / 10)^1.6)` down to a `0.08` floor — preserving natural variance without ever soft-locking `100`.\n\n")

	capAges := []int{6, 10, 14, 18, 22, 26, 30, 35, 40, 45}
	capLabels := make([]string, 0, len(capAges))
	highCurve := make([]int, 0, len(capAges))
	baseCurve := make([]int, 0, len(capAges))
	lowCurve := make([]int, 0, len(capAges))
	for _, age := range capAges {
		capLabels = append(capLabels, fmt.Sprintf("\"Age %d\"", age))
		highCurve = append(highCurve, int(math.Round(simulateEducationWithAptitude(age, 16, []string{modern.CongQuick}))))
		baseCurve = append(baseCurve, int(math.Round(simulateEducationWithAptitude(age, 10, nil))))
		lowCurve = append(lowCurve, int(math.Round(simulateEducationWithAptitude(age, 5, []string{modern.CongSlowLearner}))))
	}
	b.WriteString("```mermaid\n")
	b.WriteString("xychart-beta\n")
	b.WriteString("    title \"Soft-Cap Education Envelope Under Continuous Study (INT=5 vs INT=10 vs INT=16)\"\n")
	_, _ = fmt.Fprintf(b, "    x-axis [%s]\n", strings.Join(capLabels, ", "))
	b.WriteString("    y-axis \"Education Stat (0-100)\" 0 --> 100\n")
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(highCurve))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(baseCurve))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(lowCurve))
	b.WriteString("```\n\n")
	b.WriteString("*Series (top to bottom)*: **Line 1** = `INT=16 + Quick Learner` (`SoftCap 81.2`, `1.29x` speed); **Line 2** = `INT=10` Baseline (`SoftCap 62.0`, `1.00x`); **Line 3** = `INT=5 + Deliberate Learner` (`SoftCap 46.0`, `0.68x` speed — slower above `46`, never soft-locked).\n\n")

	b.WriteString("| Aptitude Profile | Edu SoftCap | Learning Mult | Age 18 | Age 25 | Age 35 | Age 45 | Unlocks Principal (`72`) |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |\n")
	aptProfiles := []struct {
		Label string
		Int   int
		Cong  []string
	}{
		{"INT=5 + Deliberate Learner", 5, []string{modern.CongSlowLearner}},
		{"INT=10 Baseline", 10, nil},
		{"INT=16 + Quick Learner", 16, []string{modern.CongQuick}},
	}
	for _, ap := range aptProfiles {
		inn := modern.InnateAttributes{Intellect: ap.Int, Physique: 10, Charisma: 10, Willpower: 10, Luck: 10}
		_, _ = fmt.Fprintf(b, "| %s | %.1f | %.2fx | %.1f | %.1f | %.1f | %.1f | %s |\n",
			ap.Label,
			modern.SoftCapFor(ap.Int),
			modern.EduRateMult(inn, ap.Cong),
			simulateEducationWithAptitude(18, ap.Int, ap.Cong),
			simulateEducationWithAptitude(25, ap.Int, ap.Cong),
			simulateEducationWithAptitude(35, ap.Int, ap.Cong),
			simulateEducationWithAptitude(45, ap.Int, ap.Cong),
			firstAgeReachingWithAptitude(ap.Int, ap.Cong, 72),
		)
	}

	b.WriteString("\n### Durable Item, Credential & Plan Matrix (`packs/modern-2026/items.yaml`)\n\n")
	b.WriteString("| Item | Surface | Pricing | Price (USD) | Monthly Upkeep | Functional Effects & Stat Modifiers |\n")
	b.WriteString("| --- | --- | --- | ---: | ---: | --- |\n")
	var totalPrice, totalUpkeep float64
	eduSum, repSum, healthSum, stressSum := 0.0, 0.0, 0.0, 0.0
	for _, it := range items {
		priceUSD := float64(it.BasePrice) / 100.0
		upkeepUSD := float64(it.UpkeepPerMonth) / 100.0
		totalPrice += priceUSD
		totalUpkeep += upkeepUSD
		modParts := make([]string, 0, len(it.GrantedModifiers)+6)
		for _, m := range it.GrantedModifiers {
			switch m.Stat {
			case "core:stat:education":
				eduSum += m.Value
				modParts = append(modParts, fmt.Sprintf("%+.0f Edu", m.Value))
			case "core:stat:reputation":
				repSum += m.Value
				modParts = append(modParts, fmt.Sprintf("%+.0f Rep", m.Value))
			case "core:stat:health":
				healthSum += m.Value
				modParts = append(modParts, fmt.Sprintf("%+.0f Health", m.Value))
			case "core:stat:stress":
				stressSum += m.Value
				modParts = append(modParts, fmt.Sprintf("%+.0f Stress", m.Value))
			default:
				modParts = append(modParts, fmt.Sprintf("%+.1f %s", m.Value, m.Stat))
			}
		}
		if it.Effects.StudyRateBonus > 0 {
			modParts = append(modParts, fmt.Sprintf("+%.0f%% Study", it.Effects.StudyRateBonus*100))
		}
		if it.Effects.WorkPerfMonthly > 0 {
			modParts = append(modParts, fmt.Sprintf("+%.2f/mo Perf", it.Effects.WorkPerfMonthly))
		}
		if it.Effects.FreelanceYieldBonus > 0 {
			modParts = append(modParts, fmt.Sprintf("+%.0f%% Freelance", it.Effects.FreelanceYieldBonus*100))
		}
		if it.Effects.CommuteBWSave > 0 {
			modParts = append(modParts, fmt.Sprintf("-%d BW Commute", it.Effects.CommuteBWSave))
		}
		if it.Effects.RemoteBWSave > 0 {
			modParts = append(modParts, fmt.Sprintf("-%d BW Remote", it.Effects.RemoteBWSave))
		}
		if it.Effects.UtilLivingDiscount > 0 {
			modParts = append(modParts, fmt.Sprintf("-%.0f%% Util", it.Effects.UtilLivingDiscount*100))
		}
		if it.Effects.MedicalCostDiscount > 0 {
			modParts = append(modParts, fmt.Sprintf("-%.0f%% MedCost", it.Effects.MedicalCostDiscount*100))
		}
		if it.Effects.AmbientStressOffset < 0 {
			modParts = append(modParts, fmt.Sprintf("%.1f AmbientStress", it.Effects.AmbientStressOffset))
		}
		if len(modParts) == 0 && len(it.GrantedTags) > 0 {
			modParts = append(modParts, "Tags: "+strings.Join(it.GrantedTags, ", "))
		}
		pm := string(it.PricingModel)
		if pm == "" {
			pm = "global_hardware"
		}
		_, _ = fmt.Fprintf(b, "| %s | `%s` | `%s` | %s | %s | %s |\n",
			renderKey(bundle, it.NameKey, it.ID), it.EffectiveSurface(), pm, fmtUSD(priceUSD), fmtUSD(upkeepUSD), strings.Join(modParts, ", "))
	}
	_, _ = fmt.Fprintf(b, "| **All Items Stacked** | **Total (%d)** | — | **%s** | **%s** | **%+.0f Edu, %+.0f Rep, %+.0f Health, %+.0f Stress** |\n\n",
		len(items), fmtUSD(totalPrice), fmtUSD(totalUpkeep), eduSum, repSum, healthSum, stressSum)
	_ = careers
}

func simulateEducation(targetAge int, mode string) float64 {
	edu := 0.0
	for month := 0; month < targetAge*12; month++ {
		age := month / 12
		if age >= 6 && age < 18 {
			edu += 0.18
		}
		switch mode {
		case "youth_hard":
			if age >= 6 && age < 18 {
				edu += 0.10
			}
		case "study_all":
			if age >= 6 && age < 18 {
				edu += 0.16
			} else if age >= 18 {
				edu += 0.55
			}
		case "adult_study":
			if age >= 18 {
				edu += 0.55
			}
		}
		if edu > 100 {
			edu = 100
		}
	}
	return edu
}

func firstAgeReaching(mode string, threshold float64) string {
	edu := 0.0
	for month := 0; month <= 60*12; month++ {
		if edu >= threshold {
			yr := month / 12
			mo := month % 12
			if mo == 0 {
				return fmt.Sprintf("Age %d", yr)
			}
			return fmt.Sprintf("Age %dy %dm", yr, mo)
		}
		age := month / 12
		if age >= 6 && age < 18 {
			edu += 0.18
		}
		switch mode {
		case "youth_hard":
			if age >= 6 && age < 18 {
				edu += 0.10
			}
		case "study_all":
			if age >= 6 && age < 18 {
				edu += 0.16
			} else if age >= 18 {
				edu += 0.55
			}
		case "adult_study":
			if age >= 18 {
				edu += 0.55
			}
		}
		if edu > 100 {
			edu = 100
		}
	}
	return "Never"
}

func simulateEducationWithAptitude(targetAge, intellect int, congenital []string) float64 {
	inn := modern.InnateAttributes{Intellect: intellect, Physique: 10, Charisma: 10, Willpower: 10, Luck: 10}
	mult := modern.EduRateMult(inn, congenital)
	softCap := modern.SoftCapFor(intellect)
	edu := 0.0
	for month := 0; month < targetAge*12; month++ {
		age := month / 12
		if age >= 6 && age < 18 {
			edu += modern.ApplySoftCapGain(edu, 0.18, mult, softCap)
			edu += modern.ApplySoftCapGain(edu, 0.16, mult, softCap)
		} else if age >= 18 {
			edu += modern.ApplySoftCapGain(edu, 0.55, mult, softCap)
		}
		if edu > 100 {
			edu = 100
		}
	}
	return edu
}

func firstAgeReachingWithAptitude(intellect int, congenital []string, threshold float64) string {
	inn := modern.InnateAttributes{Intellect: intellect, Physique: 10, Charisma: 10, Willpower: 10, Luck: 10}
	mult := modern.EduRateMult(inn, congenital)
	softCap := modern.SoftCapFor(intellect)
	edu := 0.0
	for month := 0; month <= 80*12; month++ {
		if edu >= threshold {
			yr := month / 12
			mo := month % 12
			if mo == 0 {
				return fmt.Sprintf("Age %d", yr)
			}
			return fmt.Sprintf("Age %dy %dm", yr, mo)
		}
		age := month / 12
		if age >= 6 && age < 18 {
			edu += modern.ApplySoftCapGain(edu, 0.18, mult, softCap)
			edu += modern.ApplySoftCapGain(edu, 0.16, mult, softCap)
		} else if age >= 18 {
			edu += modern.ApplySoftCapGain(edu, 0.55, mult, softCap)
		}
		if edu > 100 {
			edu = 100
		}
	}
	return "Never"
}

func writeStressHealthSection(b *bytes.Buffer) {
	b.WriteString("## 5. Stress Accumulation, Recovery & Health Wear Curves\n\n")
	b.WriteString("Calibrated v0.10.2 formulas from `internal/domain/modern/stress.go` and `internal/systems/household/stress_strain.go` (`BandwidthCap = 100`):\n")
	b.WriteString("- **Convex Overload (`BW > Cap`)**: `Stress += min(14.5, 1.4 + 0.11*e + 0.0018*e^2) * (1 - 0.5*CrisisAdaptation)` (`e = min(BW-Cap, 75)`). Three-tier Stress Breaks trigger at `55 / 78 / 95` with persistent Coping Traits.\n")
	b.WriteString("- **OU Recovery (`BW <= Cap`)**: `Rest & Recharge` relieves up to `<= 4.5 / mo` toward ambient floor (`>= 4.0`, `<= 28.0`) and heals `+0.5 Health / mo` iff `Stress < 70`; passive protective buffers attenuate up to `35%`.\n")
	b.WriteString("- **Cardiovascular Health Wear**: `-0.6 / mo` at `Stress >= 70`, `-1.8 / mo` at `>= 85`, `-2.6 / mo` (`-3.6` with Chronic Burnout) at `>= 95` (plus `-25%` efficiency debuff).\n\n")

	months := []int{0, 2, 4, 6, 8, 10, 12, 16, 20, 24}
	mLabels := make([]string, 0, len(months))
	s110, s130, s160, h160 := make([]int, 0, len(months)), make([]int, 0, len(months)), make([]int, 0, len(months)), make([]int, 0, len(months))
	recRest, recMod, recLux := make([]int, 0, len(months)), make([]int, 0, len(months)), make([]int, 0, len(months))

	for _, mo := range months {
		mLabels = append(mLabels, fmt.Sprintf("\"M%d\"", mo))
		st1, _ := simulateOverload(mo, 110)
		st2, _ := simulateOverload(mo, 130)
		st3, he3 := simulateOverload(mo, 160)
		s110 = append(s110, int(math.Round(st1)))
		s130 = append(s130, int(math.Round(st2)))
		s160 = append(s160, int(math.Round(st3)))
		h160 = append(h160, int(math.Round(he3)))

		recRest = append(recRest, int(math.Round(simulateRecovery(mo, 90, "rest"))))
		recMod = append(recMod, int(math.Round(simulateRecovery(mo, 90, "modest"))))
		recLux = append(recLux, int(math.Round(simulateRecovery(mo, 90, "luxury"))))
	}

	b.WriteString("```mermaid\n")
	b.WriteString("xychart-beta\n")
	b.WriteString("    title \"Overload Stress Escalation & Health Erosion (Starting Stress=0, Health=100)\"\n")
	_, _ = fmt.Fprintf(b, "    x-axis [%s]\n", strings.Join(mLabels, ", "))
	b.WriteString("    y-axis \"Stat Level (0-100)\" 0 --> 100\n")
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(s160))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(s130))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(s110))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(h160))
	b.WriteString("```\n\n")
	_, _ = fmt.Fprintf(b, "*Series*: **Line 1** = Stress at `BW=160` (`+8.7/mo` cap); **Line 2** = Stress at `BW=130` (`+5.1/mo`); **Line 3** = Stress at `BW=110` (`+2.7/mo`); **Line 4** = Health under continuous `BW=160` overload (still `%d` after 2 full years — burnout unfolds over years, never instant death).\n\n", h160[len(h160)-1])

	b.WriteString("```mermaid\n")
	b.WriteString("xychart-beta\n")
	b.WriteString("    title \"Stress Recovery Trajectories from Severe Burnout (Starting Stress=90, BW<=100)\"\n")
	_, _ = fmt.Fprintf(b, "    x-axis [%s]\n", strings.Join(mLabels, ", "))
	b.WriteString("    y-axis \"Stress (0-100)\" 0 --> 100\n")
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(recMod))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(recLux))
	_, _ = fmt.Fprintf(b, "    line [%s]\n", joinInts(recRest))
	b.WriteString("```\n\n")
	_, _ = fmt.Fprintf(b, "*Series (top to bottom)*: **Line 1** = Balanced Modest (`Stress < 40` in %dm); **Line 2** = Balanced Luxury (`Stress < 40` in %dm); **Line 3** = Rest & Recharge (`Stress < 40` in %dm, `0` in %dm).\n\n",
		monthsToRecoverBelow(90, 40, "modest"),
		monthsToRecoverBelow(90, 40, "luxury"),
		monthsToRecoverBelow(90, 40, "rest"),
		monthsToRecoverBelow(90, 0.01, "rest"),
	)
}

func simulateOverload(months, bw int) (stress, health float64) {
	stress = 0
	health = 100
	delta := modern.BandwidthOverloadStress(bw, 100, modern.InnateAttributes{}, nil, 0)
	for range months {
		stress = clampFloat(stress+delta, 0, 100)
		switch {
		case stress >= 95:
			health = clampFloat(health-2.6, 0, 100)
		case stress >= 85:
			health = clampFloat(health-1.8, 0, 100)
		case stress >= 70:
			health = clampFloat(health-0.6, 0, 100)
		}
	}
	return stress, health
}

func simulateRecovery(months int, startStress float64, mode string) float64 {
	stress := startStress
	for range months {
		switch mode {
		case "rest":
			floor := 10.0
			if stress > floor {
				stress = math.Max(floor, stress-math.Min(4.5, 1.8+0.025*(stress-floor)))
			}
		case "luxury":
			target := 8.5
			if stress > target {
				stress = math.Max(target, stress-(0.55+0.025*(stress-target)+0.25))
			}
		default:
			target := 12.0
			if stress > target {
				stress = math.Max(target, stress-(0.55+0.025*(stress-target)))
			}
		}
		stress = clampFloat(stress, 0, 100)
	}
	return stress
}

func monthsToRecoverBelow(startStress, target float64, mode string) int {
	for m := 0; m <= 120; m++ {
		if simulateRecovery(m, startStress, mode) < target {
			return m
		}
	}
	return 120
}

func writeOpportunityPacingSection(b *bytes.Buffer) {
	b.WriteString("## 6. Opportunity & Event Pacing Summary\n\n")
	b.WriteString("Calibrated in `internal/systems/opportunities/system.go` so Opportunities surface as meaningful decisions rather than constant noise:\n\n")
	b.WriteString("| Regime | Spawn Chance / Quarter | Expected / Year | Active Queue Cap | Expiry |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: |\n")
	b.WriteString("| Adult — Normal Focus | `35%` | `~1.4 / yr` (~1 every 8-9 months) | `< 2` (max 3 total) | `4 months` |\n")
	b.WriteString("| Adult — Explore Opportunities (`FocusScoutDeals`) | `75%` (+`20%` 2nd lead) | `~3.0–3.8 / yr` | `3` | `4 months` |\n")
	b.WriteString("| Youth (`Age 10–17`, free Learning Grants) | `30%` | `~1.2 / yr` | `1` | `4 months` |\n")
	b.WriteString("| Initial Adult Start (`Tick 0`) | `100%` (1 lead) | bootstrap | `3` | `4 months` |\n\n")
}

func writeKnobsIndexSection(b *bytes.Buffer) {
	b.WriteString("## 7. Tweakable Balance Knobs Index\n\n")
	b.WriteString("Edit any file below and run `make balance` to regenerate all charts and tables:\n\n")
	b.WriteString("| System | File | Knobs / Constants | Current Values |\n")
	b.WriteString("| --- | --- | --- | --- |\n")
	b.WriteString("| City Wages & CoL | `packs/modern-2026/geography.yaml` | `median_formal_wage`, `cost_of_living_mult`, `rent_index`, `income_tax_rate`, `sector_bonuses` | NYC `$6,800` / Berlin `€4,100` / Lagos `₦450k` |\n")
	b.WriteString("| Career Ladder | `packs/modern-2026/careers.yaml` | `min_education`, `wage_mult`, `bandwidth_cost`, `branch`, `grade_key`, `required_majors`, `major_gate_mode` | `15..82` Edu, `0.72x..7.00x` Wage, 175 roles across 8 sectors & 23 tracks |\n")
	b.WriteString("| Durable Items & Credentials | `packs/modern-2026/items.yaml` | `base_price`, `upkeep_per_month`, `granted_modifiers`, `exam_base_odds`, `jurisdiction_scoped` | 20 store items across 5 aisles + 16 gated credentials + 7 subscriptions |\n")
	b.WriteString("| Merit Raises & Focus | `internal/systems/career/system.go` | Tapered raises `+5%`/`+3%`/`+2%` (`1.65x` role cap), `FocusUpskill` `+0.35/+0.75`, `FocusNetwork` `+0.60` | BLS/OECD calibrated |\n")
	b.WriteString("| Living Costs & Stress | `internal/systems/household/system.go` | `0.34` rent / `0.28` food base, lifestyle tiers, `1.5 + 0.12*overload`, recovery rates, schooling `+0.30/mo` | `Frugal 0.72x..Luxury 2.50x`, `BWCap 100` |\n")
	b.WriteString("| Business Scaling | `internal/systems/business/system.go` | `revMult` `[0.40, 3.20]`, GM `1.6x`, `headcount <= 250`, `Productivity [0.5, 2.5]`, `4x TTM EBITDA` | Corp tax `0.60 * income_tax` |\n")
	b.WriteString("| Launch Risk & Cap | `internal/sim/commands_business.go` | `minSeed = 2x` wage, self-managed cap `2`, launch odds `[0.25, 0.92]`, `35%` sunk loss | Never 100% deterministic |\n")
	b.WriteString("| Opportunity Pacing | `internal/systems/opportunities/system.go` | `normalSpawnChance`, `scoutSpawnChance`, `scoutSecondChance`, `youthSpawnChance`, `defaultExpiryTicks` | `0.35 / 0.75 / 0.20 / 0.30 / 4m` |\n")
	b.WriteString("| Hidden RPG & Soft Caps | `internal/domain/modern/aptitude.go`, `internal/statsdb/aptitude.go` | `SoftCapFor`, `SoftCapGainMultiplier`, `EduRateMult`, `LuckOddsBias`, `PersonalBandwidthCap`, `TraitStressDelta` | `INT/PHY/CHA/WIL/LCK 1..20`, SoftCap `35..94`, floor `0.08` |\n")
	b.WriteString("| Education, Faculties & Ladders | `internal/domain/modern/education_v08.go`, `packs/modern-2026/faculties.yaml`, `packs/modern-2026/careers.yaml` | `NationalDegreeSystemFor`, `SatisfiesDegree`, `EvaluateCareerMajorMatch`, `ComputeLayoffPackage`, 175-role dual IC/Mgmt ladders | ISCED 2011 6 degree tiers, 19 faculties (57 specs), 3-stage interview loop & Garden Leave |\n")
}

func writeOpenDataCountryBaselinesSection(b *bytes.Buffer) {
	b.WriteString("\n## 8. Open-Data Country Calibration Baselines (`worlddata.sqlite` v3)\n\n")
	b.WriteString("Calibrated offline from OECD Education / Eurostat / U.S. NCES (enrollment), ILOSTAT (child labour & informal employment), UN WPP 2024 / OECD Health / U.S. CDC (morbidity/life expectancy), USGS/NOAA/WRI (multi-hazard), and Eurostat / U.S. BJS & FBI UCR (intentional homicide) via `make ingest` (`tools/ingest`):\n\n")
	b.WriteString("| Country | ISO3 | Primary School | Secondary School | Tertiary | Child Labour | Informal Emp | Health Risk | Homicide / 100k |\n")
	b.WriteString("| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	_ = sim.EnsureEmbeddedModernHydrated()
	countries, _, _, _ := storage.DefaultFullEarthDataset()
	coreOrder := map[string]int{"USA": 1, "DEU": 2, "JPN": 3, "SGP": 4, "TUR": 5, "NGA": 6}
	var core []storage.WorldCountryRecord
	for _, c := range countries {
		if _, ok := coreOrder[c.ISO3]; ok {
			core = append(core, c)
		}
	}
	slices.SortFunc(core, func(a, b storage.WorldCountryRecord) int {
		return cmp.Compare(coreOrder[a.ISO3], coreOrder[b.ISO3])
	})
	for _, c := range core {
		_, _ = fmt.Fprintf(b, "| %s | %s | %.1f%% | %.1f%% | %.1f%% | %.1f%% | %.1f%% | %.2fx | %.2f |\n",
			c.NameEN, c.ISO3,
			c.PrimaryEnrollRate*100, c.SecondaryEnrollRate*100, c.TertiaryEnrollRate*100,
			c.ChildLabourRate*100, c.InformalEmpRate*100, c.IllnessRiskMult, c.HomicideRatePer100K)
	}
	b.WriteString("\n### Per-Country School Attendance Odds by Household Wealth (`PrimaryEnrollChance` / `SecondaryEnrollChance`)\n\n")
	b.WriteString("| Country | Primary (Low-Income) | Primary (Middle) | Primary (Affluent) | Secondary (Low-Income) | Secondary (Middle) | Secondary (Private Plan) |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, c := range core {
		_, _ = fmt.Fprintf(b, "| %s | %.1f%% | %.1f%% | %.1f%% | %.1f%% | %.1f%% | %.1f%% |\n",
			c.NameEN,
			modern.PrimaryEnrollChance(c.PrimaryEnrollRate, "bottom", c.ChildLabourRate, modern.ChildSchoolPublic)*100,
			modern.PrimaryEnrollChance(c.PrimaryEnrollRate, "middle", c.ChildLabourRate, modern.ChildSchoolPublic)*100,
			modern.PrimaryEnrollChance(c.PrimaryEnrollRate, "top", c.ChildLabourRate, modern.ChildSchoolPublic)*100,
			modern.SecondaryEnrollChance(c.SecondaryEnrollRate, "bottom", c.ChildLabourRate, modern.ChildSchoolPublic, true)*100,
			modern.SecondaryEnrollChance(c.SecondaryEnrollRate, "middle", c.ChildLabourRate, modern.ChildSchoolPublic, true)*100,
			modern.SecondaryEnrollChance(c.SecondaryEnrollRate, "bottom", c.ChildLabourRate, modern.ChildSchoolPrivate, true)*100,
		)
	}
}

func sortedCareersByMinEdu(bundle *packs.LoadedBundle) []modern.CareerDef {
	out := bundle.CareerList()
	slices.SortFunc(out, func(a, b modern.CareerDef) int {
		if c := cmp.Compare(a.MinEducation, b.MinEducation); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return out
}

func sortedItemsByPrice(bundle *packs.LoadedBundle) []kernel.ItemDef {
	out := make([]kernel.ItemDef, 0, len(bundle.Items))
	for _, it := range bundle.Items {
		out = append(out, it)
	}
	slices.SortFunc(out, func(a, b kernel.ItemDef) int {
		if c := cmp.Compare(a.BasePrice, b.BasePrice); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return out
}

func cityMedianUSD(bundle *packs.LoadedBundle, cityID string) float64 {
	city, ok := bundle.Cities[cityID]
	if !ok {
		return 0
	}
	country := bundle.Countries[city.CountryID]
	fx := bundle.Resources[country.Currency].BaseFX
	if fx <= 0 {
		fx = 1.0
	}
	return toUSD(city.MedianFormalWage, fx)
}

func toUSD(localMinor kernel.Amount, baseFX float64) float64 {
	if baseFX <= 0 {
		baseFX = 1.0
	}
	return (float64(localMinor) / 100.0) / baseFX
}

func renderKey(bundle *packs.LoadedBundle, key, fallback string) string {
	if bundle.Catalog != nil {
		txt := bundle.Catalog.Render("en", key, nil, nil)
		if txt != "" && !strings.HasPrefix(txt, "[missing:") && txt != key {
			return txt
		}
	}
	return fallback
}

func shortCityLabel(name string) string {
	switch name {
	case "New York", "New York City":
		return "NYC"
	case "Singapore":
		return "SG"
	case "Frankfurt":
		return "FRA"
	case "Istanbul":
		return "IST"
	default:
		return name
	}
}

func fmtUSD(v float64) string {
	abs := math.Abs(v)
	sign := ""
	if v < 0 {
		sign = "-"
	}
	switch {
	case abs >= 1_000_000:
		return fmt.Sprintf("%s$%.2fM", sign, abs/1_000_000)
	case abs >= 10_000:
		return fmt.Sprintf("%s$%.1fK", sign, abs/1_000)
	default:
		return fmt.Sprintf("%s$%s", sign, formatCommaInt(int64(math.Round(abs))))
	}
}

func fmtSignedUSD(v float64) string {
	if v >= 0 {
		return "+" + fmtUSD(v)
	}
	return fmtUSD(v)
}

func formatCommaInt(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var out strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
	}
	for i := rem; i < len(s); i += 3 {
		if out.Len() > 0 {
			out.WriteByte(',')
		}
		out.WriteString(s[i : i+3])
	}
	return out.String()
}

func roundUpAxis(val, step int) int {
	if step <= 0 {
		return val
	}
	return ((val + step - 1) / step) * step
}

func joinInts(vals []int) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = fmt.Sprintf("%d", v)
	}
	return strings.Join(parts, ", ")
}

func joinFloats1(vals []float64) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = fmt.Sprintf("%.1f", v)
	}
	return strings.Join(parts, ", ")
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
