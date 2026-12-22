package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// Environmental, Air-Quality (World Bank WDI CC BY 4.0), Grid Outage, WASH & Historical/Regional War models (v2.15.0 E5).
// Strictly commercial-safe open datasets: World Bank WDI EN.ATM.PM25.MC.M3 & EG.CFT.ACCS.ZS, World Bank Enterprise Surveys,
// JMP/World Bank WASH, NOAA MMI seismic scale. Zero WHO GHO / NC-SA datasets.

// SeismicIntensityTier maps a seismic disaster severity + resilience to a NOAA Modified Mercalli Intensity (MMI) band.
type SeismicIntensityTier struct {
	Code       string // "mmi_v_vi" | "mmi_vii_viii" | "mmi_ix_plus"
	LabelEN    string
	HealthMult float64
}

// ResolveSeismicIntensityTier derives the NOAA MMI intensity tier from hazard severity and local building resilience.
func ResolveSeismicIntensityTier(sev string, resilience float64) SeismicIntensityTier {
	r := clampDisasterResilience(resilience)
	switch sev {
	case HazardSeverityCatastrophic:
		if r >= 0.80 {
			return SeismicIntensityTier{Code: "mmi_vii_viii", LabelEN: "MMI VII-VIII", HealthMult: 0.90}
		}
		return SeismicIntensityTier{Code: "mmi_ix_plus", LabelEN: "MMI IX+", HealthMult: 1.15}
	case HazardSeverityMajor:
		return SeismicIntensityTier{Code: "mmi_vii_viii", LabelEN: "MMI VII-VIII", HealthMult: 1.0}
	default:
		return SeismicIntensityTier{Code: "mmi_v_vi", LabelEN: "MMI V-VI", HealthMult: 0.85}
	}
}

// CityEnvironmentalProfile holds World Bank WDI (CC BY 4.0) PM2.5, clean cooking, power outage, WASH, and wildfire baseline scalars.
type CityEnvironmentalProfile struct {
	WildfireAnnualProb    float64 // dedicated wildfire hazard split from drought_heat
	PM25AnnualUgM3        float64 // World Bank WDI EN.ATM.PM25.MC.M3 (ug/m3)
	CleanCookingAccessPct float64 // World Bank WDI EG.CFT.ACCS.ZS (0..100)
	PowerOutageMonthlyAvg float64 // World Bank Enterprise Surveys avg outages/month
	WASHSafeWaterPct      float64 // 0..100
	WASHSanitationPct     float64 // 0..100
}

// ResolveCityEnvironmentalProfile derives empirical World Bank WDI environmental, grid, WASH, and wildfire indicators.
func ResolveCityEnvironmentalProfile(iso3, region, settlementTier string, droughtHeatProb, gdpPerCapitaUSD float64) CityEnvironmentalProfile {
	u := strings.ToUpper(strings.TrimSpace(iso3))

	// 1. Wildfire annual probability split from drought_heat with regional wildfire-prone multipliers.
	wf := droughtHeatProb * 0.45
	switch u {
	case "AUS", "USA", "CAN", "GRC", "PRT", "ESP", "ITA", "TUR", "BRA", "CHL", "IDN", "RUS", "ZAF":
		wf = math.Max(wf, droughtHeatProb*0.85)
		if wf < 0.03 {
			wf = 0.045
		}
	}
	wf = kernel.Clamp(wf, 0.002, 0.22)

	// 2. World Bank WDI PM2.5 (EN.ATM.PM25.MC.M3, ug/m3) & Clean Cooking Access (EG.CFT.ACCS.ZS, %).
	pm25 := 14.0
	cleanCook := 98.0
	outages := 0.3
	waterPct := 98.0
	sanitPct := 96.0

	switch u {
	case "IND":
		pm25, cleanCook, outages, waterPct, sanitPct = 58.0, 71.0, 4.5, 92.0, 78.0
	case "PAK":
		pm25, cleanCook, outages, waterPct, sanitPct = 62.0, 51.0, 9.5, 89.0, 70.0
	case "BGD":
		pm25, cleanCook, outages, waterPct, sanitPct = 64.0, 28.0, 6.2, 97.0, 59.0
	case "NPL":
		pm25, cleanCook, outages, waterPct, sanitPct = 46.0, 39.0, 4.0, 91.0, 80.0
	case "CHN":
		pm25, cleanCook, outages, waterPct, sanitPct = 32.0, 85.0, 0.5, 94.0, 92.0
	case "EGY":
		pm25, cleanCook, outages, waterPct, sanitPct = 67.0, 99.0, 2.2, 99.0, 97.0
	case "SAU", "ARE", "QAT", "KWT":
		pm25, cleanCook, outages, waterPct, sanitPct = 48.0, 100.0, 0.2, 100.0, 99.0
	case "NGA":
		pm25, cleanCook, outages, waterPct, sanitPct = 54.0, 18.0, 16.0, 77.0, 45.0
	case "ZAF":
		pm25, cleanCook, outages, waterPct, sanitPct = 24.0, 89.0, 11.5, 94.0, 78.0
	case "KEN":
		pm25, cleanCook, outages, waterPct, sanitPct = 22.0, 25.0, 5.2, 63.0, 37.0
	case "ETH":
		pm25, cleanCook, outages, waterPct, sanitPct = 33.0, 9.0, 7.5, 52.0, 18.0
	case "GHA":
		pm25, cleanCook, outages, waterPct, sanitPct = 36.0, 31.0, 6.0, 87.0, 29.0
	case "IDN":
		pm25, cleanCook, outages, waterPct, sanitPct = 26.0, 88.0, 1.8, 92.0, 86.0
	case "THA":
		pm25, cleanCook, outages, waterPct, sanitPct = 27.0, 85.0, 0.8, 99.0, 98.0
	case "VNM":
		pm25, cleanCook, outages, waterPct, sanitPct = 28.0, 67.0, 1.2, 97.0, 89.0
	case "KOR":
		pm25, cleanCook, outages, waterPct, sanitPct = 21.0, 100.0, 0.1, 100.0, 100.0
	case "MNG":
		pm25, cleanCook, outages, waterPct, sanitPct = 41.0, 54.0, 1.8, 86.0, 68.0
	case "POL":
		pm25, cleanCook, outages, waterPct, sanitPct = 19.0, 100.0, 0.3, 99.0, 99.0
	case "MEX":
		pm25, cleanCook, outages, waterPct, sanitPct = 20.0, 86.0, 1.4, 96.0, 92.0
	case "BRA":
		pm25, cleanCook, outages, waterPct, sanitPct = 13.0, 96.0, 1.6, 97.0, 90.0
	case "PER", "BOL":
		pm25, cleanCook, outages, waterPct, sanitPct = 25.0, 84.0, 1.9, 91.0, 79.0
	case "UKR":
		pm25, cleanCook, outages, waterPct, sanitPct = 18.0, 95.0, 8.5, 94.0, 96.0
	case "LBN", "IRQ", "YEM", "SYR":
		pm25, cleanCook, outages, waterPct, sanitPct = 42.0, 92.0, 18.0, 82.0, 78.0
	case "USA", "CAN", "AUS", "NZL", "NOR", "SWE", "FIN", "ISL", "GBR", "DEU", "FRA", "JPN", "CHE":
		pm25, cleanCook, outages, waterPct, sanitPct = 8.0, 100.0, 0.15, 100.0, 99.5
	default:
		switch strings.ToLower(strings.TrimSpace(region)) {
		case "sub_saharan_africa", "ssa":
			pm25, cleanCook, outages, waterPct, sanitPct = 38.0, 22.0, 8.0, 65.0, 35.0
		case "south_asia", "central_southern_asia":
			pm25, cleanCook, outages, waterPct, sanitPct = 52.0, 55.0, 5.5, 90.0, 72.0
		case "mena":
			pm25, cleanCook, outages, waterPct, sanitPct = 44.0, 96.0, 3.0, 94.0, 90.0
		case "latin_america", "latam":
			pm25, cleanCook, outages, waterPct, sanitPct = 17.0, 90.0, 2.0, 95.0, 87.0
		default:
			if gdpPerCapitaUSD > 0 && gdpPerCapitaUSD < 4_000 {
				pm25, cleanCook, outages, waterPct, sanitPct = 36.0, 35.0, 6.5, 74.0, 50.0
			} else if gdpPerCapitaUSD > 0 && gdpPerCapitaUSD < 15_000 {
				pm25, cleanCook, outages, waterPct, sanitPct = 22.0, 88.0, 1.8, 94.0, 88.0
			}
		}
	}

	// Rural vs metro structural adjustments for indoor solid-fuel smoke and WASH infrastructure.
	switch settlementTier {
	case SettlementRural:
		cleanCook = kernel.Clamp(cleanCook*0.72, 5.0, 100.0)
		waterPct = kernel.Clamp(waterPct*0.84, 25.0, 100.0)
		sanitPct = kernel.Clamp(sanitPct*0.78, 15.0, 100.0)
		outages *= 1.4
	case SettlementPeriUrban:
		cleanCook = kernel.Clamp(cleanCook*0.88, 10.0, 100.0)
		waterPct = kernel.Clamp(waterPct*0.93, 35.0, 100.0)
		sanitPct = kernel.Clamp(sanitPct*0.90, 20.0, 100.0)
		outages *= 1.15
	case SettlementMetro:
		pm25 *= 1.15
	}

	return CityEnvironmentalProfile{
		WildfireAnnualProb:    wf,
		PM25AnnualUgM3:        math.Round(pm25*10) / 10,
		CleanCookingAccessPct: math.Round(cleanCook*10) / 10,
		PowerOutageMonthlyAvg: math.Round(outages*10) / 10,
		WASHSafeWaterPct:      math.Round(waterPct*10) / 10,
		WASHSanitationPct:     math.Round(sanitPct*10) / 10,
	}
}

// RespiratoryNCDRiskMult computes the multiplicative respiratory NCD hazard factor from ambient PM2.5 haze
// and indoor solid-fuel smoke (World Bank WDI), mitigated by water_air_filtration / clean cookstove upgrades.
func RespiratoryNCDRiskMult(city CityComponent, hasAirWaterFilter bool, lifestyle string) float64 {
	mult := 1.0
	if city.PM25AnnualUgM3 > 15.0 {
		// Excess above 15 ug/m3 scales respiratory hazard smoothly up to +0.55.
		mult += kernel.Clamp((city.PM25AnnualUgM3-15.0)/90.0, 0, 0.55)
	}
	if city.CleanCookingAccessPct > 0 && city.CleanCookingAccessPct < 90.0 && (lifestyle == LifestyleFrugal || lifestyle == LifestyleModest || lifestyle == "") {
		solidShare := (100.0 - city.CleanCookingAccessPct) / 100.0
		mult += solidShare * 0.35
	}
	if hasAirWaterFilter || lifestyle == LifestyleLuxury || lifestyle == LifestyleUltra {
		mult = 1.0 + (mult-1.0)*0.30
	}
	return kernel.Clamp(mult, 1.0, 1.85)
}

// WASHWaterborneCMNNMult computes waterborne CMNN hazard multiplier from city WASH piped water & sanitation access,
// mitigated by water_air_filtration / household plumbing upgrades.
func WASHWaterborneCMNNMult(city CityComponent, hasAirWaterFilter bool, lifestyle string) float64 {
	if city.WASHSafeWaterPct <= 0 && city.WASHSanitationPct <= 0 {
		return 1.0
	}
	waterDeficit := kernel.Clamp((100.0-city.WASHSafeWaterPct)/100.0, 0, 0.85)
	sanitDeficit := kernel.Clamp((100.0-city.WASHSanitationPct)/100.0, 0, 0.85)
	mult := 1.0 + waterDeficit*0.45 + sanitDeficit*0.30
	if hasAirWaterFilter || lifestyle == LifestyleComfortable || lifestyle == LifestyleLuxury || lifestyle == LifestyleUltra {
		mult = 1.0 + (mult-1.0)*0.25
	}
	return kernel.Clamp(mult, 1.0, 1.75)
}

// PowerOutageProductivityPenalty computes monthly remote-work / SME revenue drag from rolling blackouts,
// fully mitigated when the actor owns solar_backup.
func PowerOutageProductivityPenalty(city CityComponent, hasSolarBackup bool) float64 {
	if hasSolarBackup || city.PowerOutageMonthlyAvg < 2.0 {
		return 0
	}
	return kernel.Clamp((city.PowerOutageMonthlyAvg-1.5)*0.008, 0, 0.14)
}

// HistoricalWarDef models a non-graphic regional or historical kinetic war shock (1960-2026).
type HistoricalWarDef struct {
	ID             string
	StartYear      int
	EndYear        int
	PrimaryISOs    []string
	RivalISO3      string
	InflationBump  float64 // annual CPI shock
	CurrencyShock  float64 // FX depreciation factor
	DraftSurgeMult float64
	TriggersAsylum bool
}

var historicalWars1960To2026 = []HistoricalWarDef{
	{ID: "vietnam_war", StartYear: 1965, EndYear: 1975, PrimaryISOs: []string{"VNM", "KHM", "LAO"}, RivalISO3: "USA", InflationBump: 0.06, CurrencyShock: 0.15, DraftSurgeMult: 1.8, TriggersAsylum: true},
	{ID: "six_day_yom_kippur", StartYear: 1967, EndYear: 1974, PrimaryISOs: []string{"ISR", "EGY", "SYR", "JOR"}, RivalISO3: "ISR", InflationBump: 0.07, CurrencyShock: 0.12, DraftSurgeMult: 1.7, TriggersAsylum: true},
	{ID: "indo_pak_1971", StartYear: 1971, EndYear: 1972, PrimaryISOs: []string{"BGD", "PAK", "IND"}, RivalISO3: "PAK", InflationBump: 0.06, CurrencyShock: 0.14, DraftSurgeMult: 1.5, TriggersAsylum: true},
	{ID: "lebanon_civil_war", StartYear: 1975, EndYear: 1990, PrimaryISOs: []string{"LBN"}, RivalISO3: "SYR", InflationBump: 0.12, CurrencyShock: 0.25, DraftSurgeMult: 1.4, TriggersAsylum: true},
	{ID: "iran_iraq_war", StartYear: 1980, EndYear: 1988, PrimaryISOs: []string{"IRN", "IRQ"}, RivalISO3: "IRQ", InflationBump: 0.10, CurrencyShock: 0.20, DraftSurgeMult: 2.0, TriggersAsylum: true},
	{ID: "afghan_conflict", StartYear: 1979, EndYear: 2021, PrimaryISOs: []string{"AFG"}, RivalISO3: "RUS", InflationBump: 0.09, CurrencyShock: 0.20, DraftSurgeMult: 1.6, TriggersAsylum: true},
	{ID: "gulf_war_1991", StartYear: 1990, EndYear: 1991, PrimaryISOs: []string{"KWT", "IRQ"}, RivalISO3: "IRQ", InflationBump: 0.08, CurrencyShock: 0.18, DraftSurgeMult: 1.6, TriggersAsylum: true},
	{ID: "yugoslav_wars", StartYear: 1991, EndYear: 1999, PrimaryISOs: []string{"BIH", "HRV", "SRB", "XKX"}, RivalISO3: "SRB", InflationBump: 0.14, CurrencyShock: 0.30, DraftSurgeMult: 1.8, TriggersAsylum: true},
	{ID: "syria_yemen_conflicts", StartYear: 2011, EndYear: 2025, PrimaryISOs: []string{"SYR", "YEM", "LBY"}, RivalISO3: "SYR", InflationBump: 0.14, CurrencyShock: 0.28, DraftSurgeMult: 1.7, TriggersAsylum: true},
	{ID: "karabakh_conflict", StartYear: 2020, EndYear: 2023, PrimaryISOs: []string{"ARM", "AZE"}, RivalISO3: "AZE", InflationBump: 0.04, CurrencyShock: 0.10, DraftSurgeMult: 1.5, TriggersAsylum: true},
	{ID: "rus_ukr_war", StartYear: 2022, EndYear: 2026, PrimaryISOs: []string{"UKR", "RUS"}, RivalISO3: "RUS", InflationBump: 0.08, CurrencyShock: 0.18, DraftSurgeMult: 1.8, TriggersAsylum: true},
	{ID: "sudan_conflict_2023", StartYear: 2023, EndYear: 2026, PrimaryISOs: []string{"SDN"}, RivalISO3: "SDN", InflationBump: 0.16, CurrencyShock: 0.30, DraftSurgeMult: 1.5, TriggersAsylum: true},
	{ID: "levant_2023_2026", StartYear: 2023, EndYear: 2026, PrimaryISOs: []string{"PSE", "ISR", "LBN"}, RivalISO3: "ISR", InflationBump: 0.06, CurrencyShock: 0.12, DraftSurgeMult: 1.6, TriggersAsylum: true},
}

// ActiveHistoricalWarFor returns the active non-graphic historical/regional war affecting iso3 in calendarYear, if any.
func ActiveHistoricalWarFor(iso3 string, calendarYear int) (HistoricalWarDef, bool) {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	for _, w := range historicalWars1960To2026 {
		if calendarYear >= w.StartYear && calendarYear <= w.EndYear {
			for _, p := range w.PrimaryISOs {
				if p == u {
					return w, true
				}
			}
		}
	}
	return HistoricalWarDef{}, false
}

// SafeMHCrisisMortalityEligible checks the strict multi-gate guardrails for the involuntary severe mental-health
// crisis mortality tail: prolonged untreated depression + stress >= 90 + prolonged isolation + >= 2 prior warnings.
// Always returns false in classroom mode.
func SafeMHCrisisMortalityEligible(
	contentFilter string,
	ageYears int,
	stress float64,
	hc HealthComponent,
	pc PersonComponent,
) bool {
	if strings.EqualFold(strings.TrimSpace(contentFilter), "classroom") {
		return false
	}
	if ageYears < 18 || stress < 90.0 {
		return false
	}
	if hc.TherapyActive || hc.PsychMedActive {
		return false
	}
	dep, hasDep := HasChronic(&hc, MHKindDepression)
	if !hasDep || dep.Stage == "managed" {
		return false
	}
	if hc.SocialIsolationMonths < 6 {
		return false
	}
	if pc.MHCrisisWarnings < 2 || pc.UntreatedSevereMHMonths < 6 {
		return false
	}
	return true
}
