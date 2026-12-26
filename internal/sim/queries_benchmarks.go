package sim

import (
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// CharacterBenchmarkRow holds one peer/country/global percentile comparison row (v2.3.0 S10).
type CharacterBenchmarkRow struct {
	MetricID     string  `json:"metric_id"`
	Label        string  `json:"label"`
	ValueText    string  `json:"value_text"`
	CohortPct    float64 `json:"cohort_pct"`  // 0..100 percentile among living actors / peer cohort
	CountryPct   float64 `json:"country_pct"` // 0..100 percentile against national median/baseline
	GlobalPct    float64 `json:"global_pct"`  // 0..100 percentile against global baseline
	PeerCount    int     `json:"peer_count"`
	SummaryLabel string  `json:"summary_label"`
}

// CharacterBenchmarksView groups all benchmark percentile comparisons for the active character (v2.3.0 S10).
type CharacterBenchmarksView struct {
	CountryISO3 string                  `json:"country_iso3"`
	AgeYears    int                     `json:"age_years"`
	Rows        []CharacterBenchmarkRow `json:"rows"`
}

// QueryCharacterBenchmarks computes deterministic cohort, country, and global percentiles for the active actor
// across Net Worth, Monthly Income, Health, Education, Bio-Age Longevity, and Social Capital (v2.3.0 S10).
func (e *Engine) QueryCharacterBenchmarks(lang string) CharacterBenchmarksView {
	out := CharacterBenchmarksView{}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return out
	}
	ws := e.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return out
	}
	out.CountryISO3 = cc.ISO3
	out.AgeYears = pc.AgeYears
	resCcy := ws.ReserveCurrency()

	actorNW := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)
	cf := e.QueryCashflow(lang)
	actorIncUSD := modern.ConvertCurrencyFX(ws, cf.TotalGrossInflow, cf.Currency, resCcy)
	actorHP := actor.BaseStats["core:stat:health"]
	actorEdu := actor.BaseStats["core:stat:education"]
	actorSoc := actor.BaseStats["core:stat:social_capital"]
	var hcPtr *modern.HealthComponent
	if hc, okH, _ := kernel.BorrowComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth); okH {
		hcPtr = hc
	}
	bioAge := modern.EffectiveBioAge(pc.AgeYears, pc, hcPtr)
	bioDelta := bioAge - float64(pc.AgeYears)      // negative = biologically younger than chronological age
	longevityEdge := float64(pc.AgeYears) - bioAge // positive = biologically younger than chronological age

	// Collect living peer NPCs in deterministic EntityID order.
	var peerNW, peerHP, peerEdu, peerSoc []float64
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		if pid == actor.ID {
			continue
		}
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		peerNW = append(peerNW, float64(modern.EstimateNetWorthUSD(ws, e.Components, pid)))
		peerHP = append(peerHP, pEnt.BaseStats["core:stat:health"])
		peerEdu = append(peerEdu, pEnt.BaseStats["core:stat:education"])
		peerSoc = append(peerSoc, pEnt.BaseStats["core:stat:social_capital"])
	}

	pctOfSlice := func(val float64, vals []float64, fallback float64) float64 {
		if len(vals) == 0 {
			return kernel.Clamp(fallback, 1, 99)
		}
		below := 0.0
		for _, v := range vals {
			if v < val {
				below += 1.0
			} else if v == val {
				below += 0.5
			}
		}
		return kernel.Clamp((below/float64(len(vals)))*100.0, 1, 99)
	}

	// Country & global baselines using Log-Normal CDF approximation anchored to city median wage / GDP per capita.
	scaledMedLocal := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	medWageUSD := float64(modern.ConvertCurrencyFX(ws, scaledMedLocal, cc.Currency, resCcy))
	if medWageUSD < 50_000 {
		medWageUSD = 250_000
	}
	gini := kernel.Clamp(cc.IncomeGini, 0.22, 0.65)
	sigma := gini * 2.2
	logNormPct := func(val, median, s float64) float64 {
		if val <= 0 {
			return 5.0
		}
		if median <= 0 {
			median = 1.0
		}
		z := math.Log(val/median) / max(s, 0.35)
		return kernel.Clamp(50.0*(1.0+math.Erf(z/math.Sqrt2)), 1.0, 99.9)
	}

	// Country wealth median proxy ~ 18x monthly median wage * age ramp; global median ~ $12,000 USD.
	ageRamp := kernel.Clamp(float64(max(pc.AgeYears-18, 1))/25.0, 0.25, 2.5)
	countryNWMed := medWageUSD * 18.0 * ageRamp
	globalNWMed := 1_200_000.0 * ageRamp // $12K base
	globalIncMed := 120_000.0            // ~$1,200/mo global formal median

	nwCountryPct := logNormPct(float64(actorNW), countryNWMed, max(sigma*1.4, 0.8))
	nwGlobalPct := logNormPct(float64(actorNW), globalNWMed, 1.35)
	incCountryPct := logNormPct(float64(actorIncUSD), medWageUSD, sigma)
	incGlobalPct := logNormPct(float64(actorIncUSD), globalIncMed, 1.1)

	hpCountryPct := kernel.Clamp(50.0+(actorHP-70.0)*1.3, 1, 99)
	eduCountryPct := kernel.Clamp(50.0+(actorEdu-45.0)*1.1, 1, 99)
	socCountryPct := kernel.Clamp(50.0+(actorSoc-35.0)*1.2, 1, 99)
	bioPct := kernel.Clamp(50.0+longevityEdge*8.0, 1, 99)

	peers := len(peerNW)
	lblGlobal := e.RenderCatalogKey(lang, "ui.bench.global_short", nil)
	lblCohort := e.RenderCatalogKey(lang, "ui.bench.cohort_short", nil)
	lblBioAge := e.RenderCatalogKey(lang, "ui.bench.bio_age_short", nil)
	ageUnit := e.RenderCatalogKey(lang, "ui.bench.age_unit_short", nil)
	bioValFmt := "%.1f" + ageUnit + " (%+.1f" + ageUnit + ")"

	countryLabel := cc.ISO3
	if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
		if rendered := strings.TrimSpace(e.RenderTextRef(lang, ctEnt.NameRef)); rendered != "" {
			countryLabel = rendered
		}
	}

	out.Rows = []CharacterBenchmarkRow{
		{
			MetricID:     "net_worth",
			Label:        e.RenderCatalogKey(lang, "ui.bench.net_worth", nil),
			ValueText:    e.FormatDisplayMoney(actorNW, resCcy),
			CohortPct:    pctOfSlice(float64(actorNW), peerNW, nwCountryPct),
			CountryPct:   nwCountryPct,
			GlobalPct:    nwGlobalPct,
			PeerCount:    peers,
			SummaryLabel: fmt.Sprintf("P%.0f %s / P%.0f %s", nwCountryPct, countryLabel, nwGlobalPct, lblGlobal),
		},
		{
			MetricID:     "income",
			Label:        e.RenderCatalogKey(lang, "ui.bench.income", nil),
			ValueText:    e.FormatDisplayMoney(cf.TotalGrossInflow, cf.Currency),
			CohortPct:    incCountryPct,
			CountryPct:   incCountryPct,
			GlobalPct:    incGlobalPct,
			PeerCount:    peers,
			SummaryLabel: fmt.Sprintf("P%.0f %s / P%.0f %s", incCountryPct, countryLabel, incGlobalPct, lblGlobal),
		},
		{
			MetricID:     "health",
			Label:        e.RenderCatalogKey(lang, "ui.bench.health", nil),
			ValueText:    fmt.Sprintf("%.0f/100", actorHP),
			CohortPct:    pctOfSlice(actorHP, peerHP, hpCountryPct),
			CountryPct:   hpCountryPct,
			GlobalPct:    kernel.Clamp(50.0+(actorHP-68.0)*1.3, 1, 99),
			PeerCount:    peers,
			SummaryLabel: fmt.Sprintf("P%.0f %s", pctOfSlice(actorHP, peerHP, hpCountryPct), lblCohort),
		},
		{
			MetricID:     "education",
			Label:        e.RenderCatalogKey(lang, "ui.bench.education", nil),
			ValueText:    fmt.Sprintf("%.0f/100", actorEdu),
			CohortPct:    pctOfSlice(actorEdu, peerEdu, eduCountryPct),
			CountryPct:   eduCountryPct,
			GlobalPct:    kernel.Clamp(50.0+(actorEdu-35.0)*1.1, 1, 99),
			PeerCount:    peers,
			SummaryLabel: fmt.Sprintf("P%.0f %s", pctOfSlice(actorEdu, peerEdu, eduCountryPct), lblCohort),
		},
		{
			MetricID:     "longevity",
			Label:        e.RenderCatalogKey(lang, "ui.bench.longevity", nil),
			ValueText:    fmt.Sprintf(bioValFmt, bioAge, bioDelta),
			CohortPct:    bioPct,
			CountryPct:   bioPct,
			GlobalPct:    kernel.Clamp(bioPct+(cc.LifeExpectancy-73.0)*1.2, 1, 99),
			PeerCount:    peers,
			SummaryLabel: fmt.Sprintf("P%.0f %s", bioPct, lblBioAge),
		},
		{
			MetricID:     "social_capital",
			Label:        e.RenderCatalogKey(lang, "ui.bench.social_capital", nil),
			ValueText:    fmt.Sprintf("%.0f/100", actorSoc),
			CohortPct:    pctOfSlice(actorSoc, peerSoc, socCountryPct),
			CountryPct:   socCountryPct,
			GlobalPct:    socCountryPct,
			PeerCount:    peers,
			SummaryLabel: fmt.Sprintf("P%.0f %s", pctOfSlice(actorSoc, peerSoc, socCountryPct), lblCohort),
		},
	}
	return out
}
