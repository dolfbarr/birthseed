package storage

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
)

func zeroEstateTaxSet() map[string]bool {
	return map[string]bool{
		// Zero statutory estate/inheritance tax sovereigns (including direct-heir zero-estate jurisdictions).
		"AND": true, "ARE": true, "ARG": true, "ARM": true, "ATG": true, "AUS": true,
		"AUT": true, "AZE": true, "BGD": true, "BGR": true, "BHR": true, "BHS": true,
		"BLR": true, "BLZ": true, "BRB": true, "BRN": true, "BTN": true, "BWA": true,
		"CAN": true, "CHE": true, "CHN": true, "COL": true, "CPV": true, "CRI": true,
		"CYP": true, "CZE": true, "DMA": true, "DOM": true, "DZA": true, "EGY": true,
		"EST": true, "ETH": true, "FJI": true, "GEO": true, "GHA": true, "GRD": true,
		"GUY": true, "HKG": true, "HND": true, "HRV": true, "HUN": true, "IDN": true,
		"IND": true, "IRQ": true, "ISR": true, "JOR": true, "KAZ": true, "KEN": true,
		"KGZ": true, "KHM": true, "KNA": true, "KWT": true, "LAO": true, "LCA": true,
		"LKA": true, "LTU": true, "LUX": true, "LVA": true, "MAC": true, "MAR": true,
		"MCO": true, "MDG": true, "MDV": true, "MEX": true, "MLT": true, "MMR": true,
		"MNG": true, "MOZ": true, "MUS": true, "MYS": true, "NAM": true, "NGA": true, "NIC": true,
		"NOR": true, "NPL": true, "NZL": true, "OMN": true, "PAK": true, "PAN": true,
		"PER": true, "PNG": true, "POL": true, "PRI": true, "PRT": true, "PRY": true,
		"QAT": true, "ROU": true, "RUS": true, "RWA": true, "SAU": true, "SGP": true,
		"SLB": true, "SLV": true, "SMR": true, "SRB": true, "SUR": true, "SVK": true,
		"SVN": true, "SWE": true, "SWZ": true, "SYC": true, "TJK": true, "TKM": true,
		"TLS": true, "TON": true, "TTO": true, "TZA": true, "UGA": true, "UKR": true,
		"URY": true, "UZB": true, "VCT": true, "VNM": true, "VUT": true, "WSM": true,
	}
}

var zeroEstateTaxISO3 = zeroEstateTaxSet()

var zeroPITISO3 = map[string]bool{
	"ARE": true, "ATG": true, "BHR": true, "BHS": true, "BRN": true, "KNA": true,
	"KWT": true, "MCO": true, "OMN": true, "QAT": true, "SAU": true, "VUT": true,
}

var zeroCGTEquityISO3 = map[string]bool{
	"ARE": true, "ATG": true, "BHR": true, "BHS": true, "BRN": true, "BWA": true,
	"CHE": true, "CRI": true, "CYP": true, "CZE": true, "GEO": true, "HKG": true,
	"KNA": true, "KWT": true, "LUX": true, "MAC": true, "MCO": true, "MLT": true,
	"MUS": true, "MYS": true, "NZL": true, "OMN": true, "PAN": true, "PRY": true,
	"QAT": true, "SAU": true, "SGP": true, "SVK": true, "SYC": true, "URY": true,
	"VUT": true,
}

var curatedInheritanceRates = map[string]float64{
	"BEL": 0.22, "BRA": 0.06, "CHL": 0.08, "DEU": 0.15, "DNK": 0.15,
	"ECU": 0.10, "ESP": 0.16, "FIN": 0.14, "FRA": 0.25, "GBR": 0.20,
	"GRC": 0.08, "IRL": 0.20, "IRN": 0.12, "ISL": 0.10, "ITA": 0.04,
	"JPN": 0.25, "KOR": 0.28, "LBN": 0.12, "MDA": 0.05, "MKD": 0.04,
	"MNE": 0.03, "NGA": 0.00, "NLD": 0.12, "PHL": 0.06, "SEN": 0.08,
	"SGP": 0.00, "THA": 0.05, "TUN": 0.05, "TUR": 0.10, "TWN": 0.10,
	"USA": 0.18, "VEN": 0.12, "ZAF": 0.12, "ZWE": 0.05,
}

func resolveInheritanceTaxRate(iso3 string, cgt float64) float64 {
	if zeroEstateTaxISO3[iso3] {
		return 0.0
	}
	if r, ok := curatedInheritanceRates[iso3]; ok {
		return r
	}
	return clampF(cgt*0.25, 0.02, 0.15)
}

func normalizeRegimeType(iso3, cur string) string {
	switch iso3 {
	case "CHN", "VNM", "LAO", "CUB", "PRK":
		return "one_party"
	case "IRN":
		return "theocratic_republic"
	case "MMR", "MLI", "BFA", "NER", "GIN", "GAB":
		return "military_junta"
	default:
		if cur == "" {
			return "presidential_republic"
		}
		return cur
	}
}

// Curated intentional homicide per 100k baselines (Eurostat, U.S. FBI UCR/BJS, OECD, national statistical agencies).
var curatedHomicidePer100K = map[string]float64{
	"SGP": 0.12, "JPN": 0.23, "MAC": 0.30, "HKG": 0.40, "IDN": 0.40, "QAT": 0.40,
	"ARE": 0.50, "CHN": 0.50, "CHE": 0.50, "NOR": 0.50, "ITA": 0.50, "BRN": 0.50,
	"KOR": 0.60, "ESP": 0.60, "LUX": 0.60, "POL": 0.70, "NLD": 0.70, "AUT": 0.75,
	"DEU": 0.80, "TWN": 0.80, "SAU": 0.80, "AUS": 0.90, "IRL": 0.90, "PRT": 0.90,
	"GBR": 1.00, "NZL": 1.10, "SWE": 1.10, "JOR": 1.10, "DNK": 1.00, "MYS": 1.20,
	"EGY": 1.30, "FRA": 1.30, "SRB": 1.30, "ROU": 1.30, "MAR": 1.40, "UZB": 1.40,
	"VNM": 1.50, "KGZ": 1.70, "GHA": 1.80, "CAN": 1.90, "TUN": 2.00, "DZA": 1.90,
	"SEN": 2.10, "IRN": 2.20, "BGD": 2.30, "SLV": 2.40, "THA": 2.60, "TUR": 2.60,
	"RWA": 2.60, "IND": 2.80, "ISR": 1.90, "LKA": 3.40, "UKR": 3.80, "PAK": 4.20,
	"ARG": 4.30, "PHL": 4.30, "KEN": 4.90, "KAZ": 2.60, "TZA": 5.40, "MNG": 5.60,
	"USA": 5.80, "MMR": 6.00, "CHL": 6.30, "RUS": 6.80, "YEM": 6.80, "IRQ": 7.50,
	"ETH": 7.60, "PER": 8.60, "URY": 11.2, "COD": 13.5, "DOM": 11.8, "PRI": 15.8,
	"GTM": 16.5, "NGA": 17.5, "BRA": 19.8, "MEX": 25.2, "COL": 25.4, "VEN": 26.8,
	"HND": 31.1, "ZAF": 36.0, "TTO": 39.4, "HTI": 40.9, "JAM": 42.0, "ECU": 44.5,
}

var curatedInformalEmp = map[string]float64{
	"SGP": 0.09, "JPN": 0.08, "USA": 0.10, "DEU": 0.10, "GBR": 0.11, "CAN": 0.12,
	"AUS": 0.11, "CHE": 0.08, "NOR": 0.07, "SWE": 0.08, "DNK": 0.08, "FIN": 0.08,
	"NLD": 0.10, "FRA": 0.11, "AUT": 0.10, "BEL": 0.11, "IRL": 0.12, "NZL": 0.11,
	"KOR": 0.22, "TWN": 0.20, "HKG": 0.11, "ESP": 0.16, "ITA": 0.19, "PRT": 0.16,
	"POL": 0.16, "CZE": 0.14, "HUN": 0.15, "GRC": 0.26, "ROU": 0.25, "RUS": 0.21,
	"TUR": 0.28, "CHN": 0.44, "MYS": 0.26, "THA": 0.51, "BRA": 0.39, "CHL": 0.27,
	"ARG": 0.47, "MEX": 0.55, "COL": 0.57, "PER": 0.71, "IDN": 0.59, "VNM": 0.65,
	"PHL": 0.62, "IND": 0.82, "PAK": 0.84, "BGD": 0.85, "EGY": 0.63, "MAR": 0.67,
	"ZAF": 0.36, "KEN": 0.83, "NGA": 0.88, "ETH": 0.86, "COD": 0.90, "GHA": 0.84,
}

func applyEmpiricalCountryBaselinesV3(c *WorldCountryRecord) {
	gdp := math.Max(c.GDPPerCapitaUSD, 300.0)
	le := c.LifeExpectancy
	logGDP := math.Log10(math.Max(gdp, 400.0))

	// Deprecated country-wide scalar must be 0.0 in Schema v3 (city hazards carry real spatial risk).
	c.SeismicHazard = 0.0

	// Zero statutory PIT/CGT/estate sovereigns and 2026 CGT schedules (when not overridden by Core-6 active pack).
	if c.Tier != "active" {
		if c.ISO3 == "ROU" {
			c.IncomeTaxRate = 0.10
		}
		if zeroPITISO3[c.ISO3] {
			c.IncomeTaxRate = 0.0
			c.CapGainsTaxRate = 0.0
			c.InheritanceTaxRate = 0.0
			c.TaxRegime = "zero_pit"
		} else {
			if zeroCGTEquityISO3[c.ISO3] {
				c.CapGainsTaxRate = 0.0
			} else {
				switch c.ISO3 {
				case "BEL":
					c.CapGainsTaxRate = 0.10
				case "GBR":
					c.CapGainsTaxRate = 0.22
				case "CAN":
					c.CapGainsTaxRate = 0.24
				case "IND":
					c.CapGainsTaxRate = 0.13
				case "ITA":
					c.CapGainsTaxRate = 0.26
				}
			}
			c.InheritanceTaxRate = resolveInheritanceTaxRate(c.ISO3, c.CapGainsTaxRate)
		}
	}

	// Statutory capital-gains holding-period exemption windows (months).
	switch c.ISO3 {
	case "DEU":
		c.PropCGTExemptMonths = 120
	case "RUS":
		c.PropCGTExemptMonths = 60
		c.EqCGTExemptMonths = 60
	case "TUR":
		c.PropCGTExemptMonths = 60
		c.EqCGTExemptMonths = 24
	case "FRA":
		c.PropCGTExemptMonths = 264
	case "AUT":
		c.PropCGTExemptMonths = 24
	case "POL", "HUN":
		c.PropCGTExemptMonths = 60
	case "CZE":
		c.PropCGTExemptMonths = 60
		c.EqCGTExemptMonths = 36
	case "SVK":
		c.EqCGTExemptMonths = 12
	case "LUX":
		c.EqCGTExemptMonths = 6
	case "HRV":
		c.EqCGTExemptMonths = 24
	case "SVN":
		c.EqCGTExemptMonths = 180
	}

	// OECD Education at a Glance / Eurostat / U.S. NCES / World Bank WDI regional+income schooling baselines + UpperSecCompletionRate separation.
	applyEducationBaselinesV3(c, gdp)

	// ILO/UNICEF child labour & ILOSTAT adult informal employment baselines.
	applyLabourBaselinesV3(c, logGDP)

	// Eurostat / FBI UCR & BJS / OECD homicide + victimization + TI CPI + WGI rule of law baselines.
	applyCrimeAndGovBaselinesV3(c, gdp, logGDP)

	// Core macro & wealth defaults if not yet explicitly populated.
	if c.TargetInflation <= 0 {
		c.TargetInflation = clampF(0.02+math.Max(0, c.InitInflation-0.05)*0.18, 0.02, 0.08)
	}
	if c.NaturalUnemp <= 0 {
		c.NaturalUnemp = clampF(c.InitUnemployment, 0.025, 0.14)
	}
	if c.NeutralRate <= 0 {
		c.NeutralRate = clampF(c.TargetInflation+0.015, 0.015, 0.12)
	}
	if c.WealthParetoAlpha <= 0 {
		c.WealthParetoAlpha = clampF(2.15-c.WealthGini*0.80, 1.28, 2.10)
	}
	if c.ExitTaxThresholdUSD <= 0 {
		c.ExitTaxThresholdUSD = deriveDefaultExitTaxUSD(c.ISO3, gdp)
	}

	// Labor protection, financial inclusion, poverty, strikes, housing overburden, insurance.
	gdpNorm := clampF(math.Log10(math.Max(gdp, 500.0)/500.0)/2.1, 0.0, 1.0)
	c.LayoffEPLMult = deriveLayoffEPLMult(c.ISO3, c.Region)
	c.AccountOwnershipRate = clampF(0.28+0.70*gdpNorm-c.InformalEmpRate*0.18, 0.18, 0.995)
	if c.ISO3 == "CHN" || c.ISO3 == "IND" || c.ISO3 == "BRA" {
		c.AccountOwnershipRate = math.Max(c.AccountOwnershipRate, 0.78)
	}
	c.PovertyHeadcountRate = clampF(0.62*(1.0-gdpNorm)*(1.0-gdpNorm)+c.IncomeGini*0.18-0.05, 0.002, 0.72)
	c.StrikeDaysPer1K = deriveStrikeDaysPer1K(c.Region, c.RegimeType)
	c.HousingOverburdenRate = clampF(0.06+c.IncomeGini*0.24+(1.0-gdpNorm)*0.05, 0.04, 0.34)
	c.InsurancePenetration = clampF(0.008+0.095*gdpNorm*gdpNorm, 0.004, 0.13)

	// UN DESA WPP 2024 / OECD Health / Eurostat / U.S. CDC epidemiology & demography curves.
	c.IllnessRiskMult = clampF(1.0+(76.0-le)*0.045, 0.65, 2.30)
	c.CMNNHazardMult = clampF(0.35+(82.0-le)*0.095, 0.25, 3.20)
	c.NCDHazardMult = clampF(0.75+(le-55.0)*0.008, 0.70, 1.25)
	c.TobaccoPrev = deriveTobaccoPrev(c.ISO3, c.Region)
	c.AUDPrev = deriveAUDPrev(c.ISO3, c.Region)
	c.TFR = deriveTFRFromBirths(c.Population, c.AnnualBirths)
	c.CrudeMarriageRate = clampF(3.8+c.TFR*1.1, 2.8, 9.5)
	c.CrudeDivorceRate = clampF(0.6+gdpNorm*1.8-c.TFR*0.18, 0.25, 3.6)
	c.ASFRCurveJSON = buildASFRCurveJSON(c.TFR, gdpNorm)
	c.LifeTableQXJSON = buildLifeTableQXJSON(le)

	if c.TaxRegime == "" {
		c.TaxRegime = defaultTaxRegime(c.ISO3)
	}
	if c.HealthOOP == 0 {
		c.HealthOOP = clampF(0.55-0.38*gdpNorm, 0.06, 0.76)
	}
	if c.EducationFundingMult <= 0 {
		c.EducationFundingMult = 1.0
	}
	if c.SocialAcceptanceBand <= 0 {
		c.SocialAcceptanceBand = 3
	}
}

func applyEducationBaselinesV3(c *WorldCountryRecord, gdp float64) {
	logGDP := math.Log10(math.Max(gdp, 400.0))
	switch c.Region {
	case "europe", "north_america":
		c.PrimaryEnrollRate = clampF(0.95+0.02*(logGDP-3.8), 0.94, 0.995)
		c.SecondaryEnrollRate = clampF(0.86+0.08*(logGDP-3.8), 0.84, 0.99)
		c.TertiaryEnrollRate = clampF(0.45+0.26*(logGDP-3.8), 0.38, 0.90)
	case "east_asia":
		c.PrimaryEnrollRate = clampF(0.94+0.03*(logGDP-3.4), 0.93, 0.995)
		c.SecondaryEnrollRate = clampF(0.82+0.12*(logGDP-3.4), 0.78, 0.99)
		c.TertiaryEnrollRate = clampF(0.32+0.34*(logGDP-3.3), 0.25, 0.92)
	case "south_southeast_asia":
		c.PrimaryEnrollRate = clampF(0.88+0.08*(logGDP-3.1), 0.82, 0.995)
		c.SecondaryEnrollRate = clampF(0.58+0.24*(logGDP-3.1), 0.45, 0.99)
		c.TertiaryEnrollRate = clampF(0.16+0.26*(logGDP-3.1), 0.12, 0.90)
	case "mena", "latin_america_oceania":
		c.PrimaryEnrollRate = clampF(0.91+0.05*(logGDP-3.3), 0.86, 0.995)
		c.SecondaryEnrollRate = clampF(0.68+0.18*(logGDP-3.3), 0.56, 0.97)
		c.TertiaryEnrollRate = clampF(0.24+0.26*(logGDP-3.3), 0.16, 0.85)
	default: // sub_saharan_africa
		c.PrimaryEnrollRate = clampF(0.68+0.18*(logGDP-2.7), 0.56, 0.96)
		c.SecondaryEnrollRate = clampF(0.36+0.24*(logGDP-2.7), 0.24, 0.82)
		c.TertiaryEnrollRate = clampF(0.06+0.13*(logGDP-2.7), 0.05, 0.30)
	}
	switch c.ISO3 {
	case "IND":
		c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate = 0.96, 0.79, 0.33
	case "IDN":
		c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate = 0.96, 0.84, 0.42
	case "VNM":
		c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate = 0.98, 0.89, 0.42
	case "EGY":
		c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate = 0.97, 0.86, 0.39
	case "BRA":
		c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate = 0.96, 0.84, 0.56
	case "ZAF":
		c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate = 0.94, 0.78, 0.24
	case "KEN":
		c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate = 0.89, 0.65, 0.14
	case "CHN":
		c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate = 0.99, 0.93, 0.63
	}
	// Upper secondary completion accounts for late-teen attrition below initial secondary entry.
	dropMult := 0.88
	switch c.Region {
	case "europe", "east_asia", "north_america":
		dropMult = 0.93
	case "sub_saharan_africa":
		dropMult = 0.68
	case "latin_america_oceania", "south_southeast_asia":
		dropMult = 0.78
	}
	c.UpperSecCompletionRate = clampF(c.SecondaryEnrollRate*dropMult, 0.14, c.SecondaryEnrollRate)
}

func applyLabourBaselinesV3(c *WorldCountryRecord, logGDP float64) {
	switch c.Region {
	case "europe", "north_america":
		c.ChildLabourRate = clampF(0.012-0.005*(logGDP-4.0), 0.003, 0.03)
	case "east_asia":
		c.ChildLabourRate = clampF(0.025-0.012*(logGDP-3.5), 0.004, 0.04)
	case "south_southeast_asia":
		c.ChildLabourRate = clampF(0.045-0.020*(logGDP-3.3), 0.005, 0.09)
	case "mena":
		c.ChildLabourRate = clampF(0.055-0.025*(logGDP-3.4), 0.005, 0.11)
	case "latin_america_oceania":
		c.ChildLabourRate = clampF(0.075-0.030*(logGDP-3.5), 0.008, 0.14)
	default: // sub_saharan_africa
		c.ChildLabourRate = clampF(0.34-0.14*(logGDP-2.7), 0.09, 0.42)
	}
	if v, ok := curatedInformalEmp[c.ISO3]; ok {
		c.InformalEmpRate = v
	} else {
		baseInf := 0.50 - 0.24*(logGDP-3.4)
		switch c.Region {
		case "europe", "north_america":
			baseInf -= 0.14
		case "east_asia":
			baseInf -= 0.08
		case "south_southeast_asia":
			baseInf += 0.10
		case "sub_saharan_africa":
			baseInf += 0.16
		}
		c.InformalEmpRate = clampF(baseInf, 0.07, 0.92)
	}
}

func applyCrimeAndGovBaselinesV3(c *WorldCountryRecord, gdp, logGDP float64) {
	if h, ok := curatedHomicidePer100K[c.ISO3]; ok {
		c.HomicideRatePer100K = h
	} else {
		var regBase float64
		switch c.Region {
		case "east_asia":
			regBase = 1.2
		case "south_southeast_asia":
			regBase = 2.8
		case "europe":
			regBase = 1.4
		case "mena":
			regBase = 2.5
		case "north_america":
			regBase = 6.5
		case "latin_america_oceania":
			regBase = 14.0
		default: // sub_saharan_africa
			regBase = 10.5
		}
		adj := regBase + (c.IncomeGini-0.36)*18.0 - (logGDP-3.5)*1.2
		c.HomicideRatePer100K = clampF(math.Round(adj*10)/10, 0.2, 42.0)
	}
	c.CrimeRatePer100K = c.HomicideRatePer100K

	gdpNorm := clampF(math.Log10(math.Max(gdp, 500.0)/500.0)/2.1, 0.0, 1.0)
	stabNorm := clampF(c.InitStability/100.0, 0.20, 0.96)
	c.ViolentVictimizationRate = clampF(0.004+c.HomicideRatePer100K*0.0022+(1.0-stabNorm)*0.012, 0.003, 0.12)
	c.PropertyVictimizationRate = clampF(0.018+c.IncomeGini*0.08+(1.0-gdpNorm)*0.04, 0.012, 0.24)
	c.CorruptionIndex = math.Round(clampF(18.0+46.0*gdpNorm+22.0*(stabNorm-0.3), 12.0, 92.0)*10) / 10
	c.RuleOfLaw = math.Round(clampF(c.CorruptionIndex+6.0*stabNorm, 12.0, 95.0)*10) / 10
	c.EnforcementClearanceMult = math.Round(clampF(0.55+0.55*gdpNorm+0.25*stabNorm, 0.55, 1.45)*100) / 100
}

func pinCore6CountryOverrides(c *WorldCountryRecord) {
	c.Tier = "active"
	switch c.ISO3 {
	case "USA":
		c.CurrencyCode, c.CurrencySymbol, c.BaseFX = "USD", "$", 1.0
		c.PotentialGDP, c.TargetInflation, c.NaturalUnemp, c.NeutralRate = 0.024, 0.02, 0.042, 0.032
		c.InitGDPGrowth, c.InitInflation, c.InitPolicyRate, c.InitUnemployment, c.InitStability = 0.026, 0.028, 0.045, 0.041, 82
		c.IncomeTaxRate, c.CapGainsTaxRate, c.InheritanceTaxRate, c.ExitTaxThresholdUSD = 0.28, 0.20, 0.18, 200_000_000
		c.LifeExpectancy, c.IncomeGini, c.WealthGini, c.AnnualBirths, c.TZOffset = 79.1, 0.41, 0.85, 3_673_000, -5
		c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate, c.ChildLabourRate = 0.99, 0.97, 0.78, 0.01
		c.GDPPerCapitaUSD, c.WealthParetoAlpha, c.Region, c.IllnessRiskMult = 82000, 1.50, "north_america", 0.92
		c.UpperSecCompletionRate = 0.92
	case "DEU":
		c.CurrencyCode, c.CurrencySymbol, c.BaseFX = "EUR", "€", 0.92
		c.PotentialGDP, c.TargetInflation, c.NaturalUnemp, c.NeutralRate = 0.014, 0.02, 0.052, 0.025
		c.InitGDPGrowth, c.InitInflation, c.InitPolicyRate, c.InitUnemployment, c.InitStability = 0.012, 0.024, 0.030, 0.058, 86
		c.IncomeTaxRate, c.CapGainsTaxRate, c.InheritanceTaxRate, c.ExitTaxThresholdUSD = 0.36, 0.26, 0.15, 100_000_000
		c.LifeExpectancy, c.IncomeGini, c.WealthGini, c.AnnualBirths, c.TZOffset = 81.4, 0.31, 0.77, 690_000, 1
		c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate, c.ChildLabourRate = 0.99, 0.98, 0.72, 0.01
		c.GDPPerCapitaUSD, c.WealthParetoAlpha, c.Region, c.IllnessRiskMult = 54000, 1.48, "europe", 0.78
		c.UpperSecCompletionRate = 0.94
	case "JPN":
		c.CurrencyCode, c.CurrencySymbol, c.BaseFX = "JPY", "¥", 150.0
		c.PotentialGDP, c.TargetInflation, c.NaturalUnemp, c.NeutralRate = 0.010, 0.02, 0.026, 0.015
		c.InitGDPGrowth, c.InitInflation, c.InitPolicyRate, c.InitUnemployment, c.InitStability = 0.009, 0.021, 0.005, 0.025, 90
		c.IncomeTaxRate, c.CapGainsTaxRate, c.InheritanceTaxRate, c.ExitTaxThresholdUSD = 0.30, 0.20, 0.25, 66_000_000
		c.LifeExpectancy, c.IncomeGini, c.WealthGini, c.AnnualBirths, c.TZOffset = 84.8, 0.33, 0.65, 746_000, 9
		c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate, c.ChildLabourRate = 0.995, 0.99, 0.65, 0.01
		c.GDPPerCapitaUSD, c.WealthParetoAlpha, c.Region, c.IllnessRiskMult = 35500, 1.95, "east_asia", 0.68
		c.UpperSecCompletionRate = 0.96
	case "SGP":
		c.CurrencyCode, c.CurrencySymbol, c.BaseFX = "SGD", "S$", 1.34
		c.PotentialGDP, c.TargetInflation, c.NaturalUnemp, c.NeutralRate = 0.030, 0.02, 0.022, 0.028
		c.InitGDPGrowth, c.InitInflation, c.InitPolicyRate, c.InitUnemployment, c.InitStability = 0.031, 0.026, 0.032, 0.021, 93
		c.IncomeTaxRate, c.CapGainsTaxRate, c.InheritanceTaxRate, c.ExitTaxThresholdUSD = 0.14, 0.00, 0.00, 0
		c.LifeExpectancy, c.IncomeGini, c.WealthGini, c.AnnualBirths, c.TZOffset = 84.1, 0.39, 0.78, 34_000, 8
		c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate, c.ChildLabourRate = 0.995, 0.99, 0.88, 0.01
		c.GDPPerCapitaUSD, c.WealthParetoAlpha, c.Region, c.IllnessRiskMult = 88000, 1.52, "south_southeast_asia", 0.70
		c.UpperSecCompletionRate = 0.97
	case "TUR":
		c.CurrencyCode, c.CurrencySymbol, c.BaseFX = "TRY", "₺", 35.0
		c.PotentialGDP, c.TargetInflation, c.NaturalUnemp, c.NeutralRate = 0.036, 0.05, 0.095, 0.08
		c.InitGDPGrowth, c.InitInflation, c.InitPolicyRate, c.InitUnemployment, c.InitStability = 0.034, 0.34, 0.36, 0.092, 58
		c.IncomeTaxRate, c.CapGainsTaxRate, c.InheritanceTaxRate, c.ExitTaxThresholdUSD = 0.24, 0.15, 0.10, 0
		c.LifeExpectancy, c.IncomeGini, c.WealthGini, c.AnnualBirths, c.TZOffset = 78.2, 0.42, 0.81, 1_046_000, 3
		c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate, c.ChildLabourRate = 0.95, 0.88, 0.56, 0.05
		c.GDPPerCapitaUSD, c.WealthParetoAlpha, c.Region, c.IllnessRiskMult = 13200, 1.46, "mena", 0.98
		c.UpperSecCompletionRate = 0.76
	case "NGA":
		c.CurrencyCode, c.CurrencySymbol, c.BaseFX = "NGN", "₦", 1550.0
		c.PotentialGDP, c.TargetInflation, c.NaturalUnemp, c.NeutralRate = 0.042, 0.08, 0.12, 0.11
		c.InitGDPGrowth, c.InitInflation, c.InitPolicyRate, c.InitUnemployment, c.InitStability = 0.035, 0.24, 0.24, 0.13, 48
		c.IncomeTaxRate, c.CapGainsTaxRate, c.InheritanceTaxRate, c.ExitTaxThresholdUSD = 0.19, 0.10, 0.00, 0
		c.LifeExpectancy, c.IncomeGini, c.WealthGini, c.AnnualBirths, c.TZOffset = 55.4, 0.38, 0.86, 7_712_000, 1
		c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate, c.ChildLabourRate = 0.68, 0.54, 0.14, 0.31
		c.GDPPerCapitaUSD, c.WealthParetoAlpha, c.Region, c.IllnessRiskMult = 2100, 1.42, "sub_saharan_africa", 1.85
		c.UpperSecCompletionRate = 0.39
	}
}

func pinCore8CityOverrides(ci *WorldCityRecord) {
	ci.SectorBonusesJSON = "{}"
	ci.Tier = "cohort"
	switch ci.ID {
	case "modern:city:nyc":
		ci.Tier = "active"
		ci.Population, ci.CostOfLivingMult, ci.MedianFormalWage = 8_400_000, 1.55, 680_000
		ci.PropertyIndex, ci.RentIndex, ci.MonthlyDepthUSD = 1.65, 1.60, 50_000_000_000
		ci.Latitude, ci.Longitude = 40.7128, -74.0060
		ci.SectorBonusesJSON = `{"finance":0.2,"tech":0.15}`
	case "modern:city:austin":
		ci.Tier = "active"
		ci.Population, ci.CostOfLivingMult, ci.MedianFormalWage = 1_000_000, 1.05, 560_000
		ci.PropertyIndex, ci.RentIndex, ci.MonthlyDepthUSD = 1.05, 1.05, 12_000_000_000
		ci.Latitude, ci.Longitude = 30.2672, -97.7431
		ci.SectorBonusesJSON = `{"energy":0.12,"tech":0.22}`
	case "modern:city:berlin":
		ci.Tier = "active"
		ci.Population, ci.CostOfLivingMult, ci.MedianFormalWage = 3_700_000, 1.05, 410_000
		ci.PropertyIndex, ci.RentIndex, ci.MonthlyDepthUSD = 1.10, 1.05, 15_000_000_000
		ci.Latitude, ci.Longitude = 52.5200, 13.4050
		ci.SectorBonusesJSON = `{"consumer":0.08,"tech":0.18}`
	case "modern:city:frankfurt":
		ci.Tier = "active"
		ci.Population, ci.CostOfLivingMult, ci.MedianFormalWage = 770_000, 1.18, 490_000
		ci.PropertyIndex, ci.RentIndex, ci.MonthlyDepthUSD = 1.22, 1.18, 25_000_000_000
		ci.Latitude, ci.Longitude = 50.1109, 8.6821
		ci.SectorBonusesJSON = `{"defense":0.08,"finance":0.24}`
	case "modern:city:tokyo":
		ci.Tier = "active"
		ci.Population, ci.CostOfLivingMult, ci.MedianFormalWage = 14_000_000, 1.10, 38_000_000
		ci.PropertyIndex, ci.RentIndex, ci.MonthlyDepthUSD = 1.15, 1.05, 35_000_000_000
		ci.Latitude, ci.Longitude = 35.6762, 139.6503
		ci.SectorBonusesJSON = `{"consumer":0.15,"tech":0.16}`
	case "modern:city:singapore":
		ci.Tier = "active"
		ci.Population, ci.CostOfLivingMult, ci.MedianFormalWage = 5_900_000, 1.45, 620_000
		ci.PropertyIndex, ci.RentIndex, ci.MonthlyDepthUSD = 1.55, 1.50, 30_000_000_000
		ci.Latitude, ci.Longitude = 1.3521, 103.8198
		ci.SectorBonusesJSON = `{"finance":0.22,"tech":0.14}`
	case "modern:city:istanbul":
		ci.Tier = "active"
		ci.Population, ci.CostOfLivingMult, ci.MedianFormalWage = 15_600_000, 0.62, 3_200_000
		ci.PropertyIndex, ci.RentIndex, ci.MonthlyDepthUSD = 0.70, 0.65, 6_000_000_000
		ci.Latitude, ci.Longitude = 41.0082, 28.9784
		ci.SectorBonusesJSON = `{"consumer":0.12,"energy":0.1}`
	case "modern:city:lagos":
		ci.Tier = "active"
		ci.Population, ci.CostOfLivingMult, ci.MedianFormalWage = 15_900_000, 0.45, 45_000_000
		ci.PropertyIndex, ci.RentIndex, ci.MonthlyDepthUSD = 0.55, 0.50, 2_500_000_000
		ci.Latitude, ci.Longitude = 6.5244, 3.3792
		ci.SectorBonusesJSON = `{"energy":0.18,"finance":0.1}`
	case "world:city:usa_san_francisco":
		ci.Latitude, ci.Longitude = 37.7749, -122.4194
	case "world:city:usa_chicago":
		ci.Latitude, ci.Longitude = 41.8781, -87.6298
	case "world:city:usa_seattle":
		ci.Latitude, ci.Longitude = 47.6062, -122.3321
	case "world:city:usa_miami":
		ci.Latitude, ci.Longitude = 25.7617, -80.1918
	}
	if ci.ID == "world:city:nga_kano" {
		ci.UnionTierOverride = "CC"
	}
}

func applyCityHazardsV3(ci *WorldCityRecord, rec WorldCountryRecord) {
	// High seismic tectonic-plate exposure mapped to specific seismic jurisdictions/metros.
	seismic := 0.002
	switch rec.ISO3 {
	case "JPN", "PHL", "IDN", "CHL", "PER", "NPL", "HTI", "TWN", "TUR", "NZL", "ECU", "GTM", "SLV":
		seismic = 0.048
	case "IRN", "GRC", "ITA", "MEX", "AFG", "PAK", "KGZ", "TJK", "ARM", "GEO", "MMR", "PNG", "SLB", "VUT":
		seismic = 0.032
	case "COL", "NIC", "CRI", "DZA", "MAR", "CHN", "IND", "UZB", "KAZ", "AZE", "ROU":
		seismic = 0.015
	case "KOR", "VNM", "THA", "MYS":
		seismic = 0.004
	case "BRA", "SGP", "NGA":
		seismic = 0.002
	}
	// Sub-national city tectonic coordinates override.
	switch ci.ID {
	case "modern:city:nyc", "world:city:usa_chicago", "modern:city:austin":
		seismic = 0.002
	case "world:city:usa_miami":
		seismic = 0.001
	case "world:city:usa_san_francisco", "world:city:usa_seattle":
		seismic = 0.042
	case "modern:city:tokyo", "world:city:jpn_yokohama", "modern:city:istanbul", "world:city:idn_jakarta":
		seismic = 0.065
	case "world:city:tur_izmir":
		seismic = 0.055
	case "world:city:tur_ankara":
		seismic = 0.022
	case "world:city:ind_new_delhi":
		seismic = 0.024
	case "world:city:ind_bengaluru", "world:city:ind_hyderabad":
		seismic = 0.004
	case "world:city:chn_chengdu":
		seismic = 0.034
	case "world:city:chn_beijing", "world:city:chn_shanghai":
		seismic = 0.008
	}
	ci.SeismicAnnualProb = clampF(math.Round(seismic*10000)/10000, 0.0, 1.0)

	// Cyclone strike probability (Cat 1+ wind/surge in NOAA IBTrACS latitude belt [6°, 34°]).
	absLat := math.Abs(ci.Latitude)
	cyclone := 0.001
	if absLat >= 6.0 && absLat <= 36.0 {
		switch rec.Region {
		case "east_asia", "south_southeast_asia", "latin_america_oceania":
			if rec.ISO3 == "PHL" || rec.ISO3 == "TWN" || rec.ISO3 == "JPN" || rec.ISO3 == "BGD" ||
				rec.ISO3 == "FJI" || rec.ISO3 == "VUT" || rec.ISO3 == "HTI" || rec.ISO3 == "CUB" ||
				rec.ISO3 == "DOM" || rec.ISO3 == "JAM" || rec.ISO3 == "BHS" {
				cyclone = 0.085
			} else if rec.ISO3 != "BRA" && rec.ISO3 != "PER" && rec.ISO3 != "CHL" && rec.ISO3 != "BOL" {
				cyclone = 0.038
			}
		case "north_america":
			if ci.ID == "world:city:usa_miami" || rec.ISO3 == "PRI" || rec.ISO3 == "MEX" {
				cyclone = 0.095
			} else if ci.ID == "modern:city:nyc" {
				cyclone = 0.015
			} else if ci.ID == "modern:city:austin" {
				cyclone = 0.018
			}
		case "sub_saharan_africa":
			if rec.ISO3 == "MDG" || rec.ISO3 == "MOZ" || rec.ISO3 == "MUS" {
				cyclone = 0.072
			}
		}
	}
	if absLat < 4.5 || ci.ID == "modern:city:singapore" {
		cyclone = 0.001 // equatorial Coriolis absence
	}
	ci.CycloneAnnualProb = clampF(math.Round(cyclone*10000)/10000, 0.0, 1.0)

	// Urban fluvial/pluvial/coastal flood probability (WRI Aqueduct Aqueduct baseline).
	flood := 0.022
	switch rec.ISO3 {
	case "BGD", "VNM", "NLD", "IDN", "THA", "PHL", "KHM", "MMR", "MDV", "SUR", "GUY":
		flood = 0.075
	case "IND", "PAK", "CHN", "JPN", "NGA", "COD", "MOZ", "BRA", "COL":
		flood = 0.045
	case "SAU", "ARE", "QAT", "KWT", "OMN", "DZA", "LBY":
		flood = 0.012
	}
	if ci.ID == "world:city:usa_miami" || ci.ID == "modern:city:lagos" || ci.ID == "world:city:bgd_dhaka" || ci.ID == "world:city:idn_jakarta" {
		flood = 0.092
	}
	ci.FloodAnnualProb = clampF(math.Round(flood*10000)/10000, 0.0, 1.0)

	// Severe heatwave / drought rationing probability.
	drought := 0.020
	if absLat <= 38.0 {
		drought = 0.045
	}
	switch rec.Region {
	case "mena":
		drought = 0.115
	case "sub_saharan_africa":
		drought = 0.078
	case "south_southeast_asia":
		drought = 0.068
	}
	switch ci.ID {
	case "modern:city:austin", "world:city:usa_miami", "world:city:esp_madrid", "world:city:tur_ankara", "world:city:tur_adana":
		drought = 0.085
	case "world:city:deu_berlin", "modern:city:berlin", "modern:city:frankfurt", "world:city:gbr_london":
		drought = 0.025
	}
	ci.DroughtHeatAnnualProb = clampF(math.Round(drought*10000)/10000, 0.0, 1.0)

	// NOAA NCEI coastal tsunami flag.
	tsunamiISOs := map[string]bool{
		"JPN": true, "IDN": true, "PHL": true, "CHL": true, "PER": true, "NZL": true,
		"TWN": true, "GRC": true, "LKA": true, "PNG": true, "SLB": true, "VUT": true,
		"WSM": true, "TON": true, "FJI": true, "ECU": true,
	}
	ci.CoastalTsunamiRisk = tsunamiISOs[rec.ISO3] && (ci.IsCapital ||
		strings.Contains(ci.ID, "tokyo") || strings.Contains(ci.ID, "osaka") || strings.Contains(ci.ID, "yokohama") ||
		strings.Contains(ci.ID, "jakarta") || strings.Contains(ci.ID, "manila") || strings.Contains(ci.ID, "lima") ||
		strings.Contains(ci.ID, "athens") || strings.Contains(ci.ID, "izmir") || strings.Contains(ci.ID, "san_francisco"))
	if ci.ID == "world:city:usa_san_francisco" || ci.ID == "world:city:usa_seattle" || ci.ID == "world:city:tur_izmir" || ci.ID == "world:city:ind_chennai" {
		ci.CoastalTsunamiRisk = true
	}

	// Building code resilience [0.25, 0.95].
	resil := clampF(0.30+0.16*math.Log10(math.Max(rec.GDPPerCapitaUSD, 500.0)/500.0), 0.30, 0.92)
	switch rec.ISO3 {
	case "JPN":
		resil = 0.92
	case "SGP", "CHE", "NOR":
		resil = 0.91
	case "DEU", "SWE", "FIN", "DNK":
		resil = 0.86
	case "CHL":
		resil = 0.85
	case "USA", "CAN", "AUS", "GBR", "FRA", "KOR":
		resil = 0.82
	case "TUR":
		resil = 0.56
	case "NGA":
		resil = 0.38
	case "HTI":
		resil = 0.26
	}
	ci.BuildingCodeResilience = clampF(math.Round(resil*100)/100, 0.25, 0.95)
}

func deriveDefaultExitTaxUSD(iso3 string, _ float64) int64 {
	switch iso3 {
	case "USA":
		return 200_000_000
	case "DEU", "NLD", "NOR", "DNK", "SWE", "AUT":
		return 100_000_000
	case "FRA":
		return 87_000_000
	case "JPN":
		return 66_000_000
	case "ESP":
		return 435_000_000
	case "CAN", "AUS", "ZAF":
		return 25_000_000
	default:
		return 0
	}
}

func deriveLayoffEPLMult(iso3, region string) float64 {
	switch iso3 {
	case "USA", "SGP", "HKG":
		return 0.45
	case "GBR", "CAN", "AUS", "NZL", "CHE":
		return 0.75
	case "DEU", "FRA", "ITA", "ESP", "NLD", "BEL", "AUT", "SWE", "NOR":
		return 1.45
	case "JPN", "KOR":
		return 1.35
	case "BRA", "ARG", "IND":
		return 1.25
	default:
		if region == "europe" {
			return 1.35
		}
		return 0.95
	}
}

func deriveStrikeDaysPer1K(region, regime string) float64 {
	if regime == "one_party" || regime == "absolute_monarchy" || regime == "military_junta" {
		return 0.5
	}
	switch region {
	case "europe":
		return 28.0
	case "latin_america_oceania":
		return 24.0
	case "north_america":
		return 14.0
	case "south_southeast_asia":
		return 12.0
	default:
		return 8.0
	}
}

func deriveTobaccoPrev(iso3, region string) float64 {
	switch iso3 {
	case "USA":
		return 0.14
	case "DEU":
		return 0.24
	case "JPN":
		return 0.18
	case "SGP":
		return 0.10
	case "TUR":
		return 0.31
	case "NGA":
		return 0.04
	case "IDN", "CHN":
		return 0.28
	case "SRB", "GRC", "BGR":
		return 0.35
	}
	switch region {
	case "europe":
		return 0.24
	case "east_asia", "south_southeast_asia":
		return 0.21
	case "sub_saharan_africa":
		return 0.08
	default:
		return 0.17
	}
}

func deriveAUDPrev(iso3, region string) float64 {
	switch iso3 {
	case "USA":
		return 0.09
	case "DEU":
		return 0.08
	case "JPN":
		return 0.05
	case "SGP":
		return 0.02
	case "TUR":
		return 0.02
	case "NGA":
		return 0.02
	case "RUS", "BLR":
		return 0.12
	}
	switch region {
	case "mena":
		return 0.01
	case "europe", "north_america":
		return 0.075
	default:
		return 0.04
	}
}

func deriveTFRFromBirths(pop, births int64) float64 {
	if pop <= 0 {
		return 2.0
	}
	cbr := float64(births) / float64(pop) * 1000.0
	// Empirical UN WPP 2024 CBR-to-TFR translation
	tfr := cbr / 9.2
	if cbr < 12.0 {
		tfr = cbr / 7.4
	}
	return math.Round(clampF(tfr, 0.70, 6.20)*100) / 100
}

func buildASFRCurveJSON(tfr, gdpNorm float64) string {
	// 7 standard 5-year UN WPP age-specific fertility weights (15-19..45-49) scaled to sum*5 ≈ TFR.
	rawWeights := [7]float64{0.05, 0.20, 0.30, 0.26, 0.14, 0.04, 0.01}
	if gdpNorm > 0.65 {
		rawWeights = [7]float64{0.02, 0.12, 0.28, 0.34, 0.18, 0.05, 0.01}
	} else if gdpNorm < 0.25 {
		rawWeights = [7]float64{0.12, 0.26, 0.26, 0.19, 0.11, 0.05, 0.01}
	}
	curve := make([]float64, 7)
	for i, w := range rawWeights {
		curve[i] = math.Round((tfr/5.0)*w*10000) / 10000
	}
	b, _ := json.Marshal(curve)
	return string(b)
}

func buildLifeTableQXJSON(le float64) string {
	// 19 UN WPP standard abridged nqx bands (0, 1-4, 5-9, ..., 85+) calibrated monotonically to LE.
	ageStart := [19]float64{0, 1, 5, 10, 15, 20, 25, 30, 35, 40, 45, 50, 55, 60, 65, 70, 75, 80, 85}
	baseScale := math.Exp((76.0 - le) * 0.055)
	var qx [19]float64
	prevAdult := 0.0
	for i, a := range ageStart {
		var val float64
		switch {
		case a == 0:
			val = 0.008 * baseScale
		case a == 1:
			val = 0.002 * baseScale
		case a < 15:
			val = 0.0012 * baseScale
		default:
			val = 0.0022 * baseScale * math.Exp(0.082*(a-20.0))
		}
		if a >= 15 && val < prevAdult {
			val = prevAdult
		}
		rounded := math.Round(clampF(val, 0.0005, 0.99)*100000) / 100000
		qx[i] = rounded
		if a >= 15 {
			prevAdult = rounded
		}
	}
	b, _ := json.Marshal(qx)
	return string(b)
}

func defaultTaxRegime(iso3 string) string {
	switch iso3 {
	case "USA":
		return "citizenship_based"
	case "ARE", "SAU", "QAT", "KWT", "BHR", "OMN", "BHS", "BRN", "MCO", "VUT", "KNA", "ATG":
		return "zero_pit"
	case "SGP", "HKG", "MAC", "MYS", "PAN", "CRI", "PRY", "GEO", "GTM", "HND", "SLV", "NIC",
		"BLZ", "URY", "DOM", "SYC", "LBN", "THA", "MLT", "CYP":
		return "territorial"
	case "BGR", "ROU", "HUN", "EST", "UKR", "BIH", "MKD", "MDA", "ARM", "UZB", "KGZ", "TJK",
		"TKM", "BOL", "AND", "KAZ", "SRB", "MNE":
		return "flat_tax"
	case "DEU", "GBR", "FRA", "JPN", "CAN", "AUS", "NZL", "KOR", "CHE", "NLD", "SWE", "NOR",
		"DNK", "FIN", "ISL", "AUT", "BEL", "LUX", "IRL", "ESP", "ITA", "PRT", "GRC", "POL",
		"CZE", "SVK", "SVN", "HRV", "LVA", "LTU", "ISR", "TWN", "CHL", "COL", "MEX", "TUR",
		"LIE", "SMR", "PRI":
		return "progressive_oecd"
	default:
		return "progressive_developing"
	}
}

func sortCitiesCanonical(cities []WorldCityRecord) {
	slices.SortFunc(cities, func(a, b WorldCityRecord) int {
		if c := cmp.Compare(b.Population, a.Population); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
}

func sortAttributionsCanonical(attrs []DataAttribution) {
	slices.SortFunc(attrs, func(a, b DataAttribution) int {
		return cmp.Compare(a.SourceID, b.SourceID)
	})
}

// CanonicalSectorBonusesJSON formats sorted sector bonuses JSON without map-order nondeterminism.
func CanonicalSectorBonusesJSON(bonuses map[string]float64) string {
	if len(bonuses) == 0 {
		return "{}"
	}
	keys := make([]string, 0, len(bonuses))
	for k := range bonuses {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		_, _ = fmt.Fprintf(&b, "%q:%g", k, bonuses[k])
	}
	b.WriteByte('}')
	return b.String()
}
