package modern

import (
	"math"
	"strings"
)

// Canonical criminal sentencing punitiveness tiers (GLOBAL_186_LEGAL_CIVIC_LANG_SPEC §5.3).
const (
	SentencingRehabilitative = "rehabilitative" // 0.65x prison duration
	SentencingStandard       = "standard"       // 1.00x prison duration
	SentencingPunitive       = "punitive"       // 1.60x prison duration
)

// CountryGovernanceProfile captures calibrated corruption, rule of law, police clearance,
// sentencing punitiveness, and visa criminal strictness for one sovereign jurisdiction.
type CountryGovernanceProfile struct {
	ISO3                     string
	CorruptionIndex          float64 // 0..100 (higher = cleaner Transparency CPI proxy)
	RuleOfLaw                float64 // 0..100
	EnforcementClearanceMult float64 // [0.55, 1.45] Eurostat / U.S. BJS / FBI UCR / OECD policing capacity multiplier
	SentencingTier           string  // rehabilitative | standard | punitive
	SentencingMult           float64 // 0.65 | 1.00 | 1.60
	VisaCrimStrict           string  // strict | moderate | lenient
}

type curatedGovAnchor struct {
	corruption float64
	ruleOfLaw  float64
	clearance  float64
	sentTier   string
}

var curatedGovernanceByISO = map[string]curatedGovAnchor{
	"SGP": {85, 92, 1.40, SentencingPunitive},
	"JPN": {73, 89, 1.35, SentencingRehabilitative},
	"DEU": {78, 88, 1.15, SentencingRehabilitative},
	"USA": {69, 82, 1.00, SentencingPunitive},
	"TUR": {34, 42, 0.85, SentencingPunitive},
	"NGA": {25, 34, 0.55, SentencingStandard},
	"GBR": {71, 86, 1.12, SentencingStandard},
	"CAN": {76, 88, 1.10, SentencingRehabilitative},
	"AUS": {75, 87, 1.10, SentencingStandard},
	"NZL": {85, 90, 1.12, SentencingRehabilitative},
	"CHE": {82, 91, 1.20, SentencingRehabilitative},
	"NOR": {84, 92, 1.18, SentencingRehabilitative},
	"SWE": {82, 90, 1.15, SentencingRehabilitative},
	"DNK": {90, 93, 1.20, SentencingRehabilitative},
	"FIN": {87, 92, 1.20, SentencingRehabilitative},
	"NLD": {79, 89, 1.15, SentencingRehabilitative},
	"FRA": {71, 82, 1.08, SentencingRehabilitative},
	"ITA": {56, 68, 0.96, SentencingRehabilitative},
	"ESP": {60, 74, 1.02, SentencingRehabilitative},
	"PRT": {61, 76, 1.00, SentencingRehabilitative},
	"AUT": {71, 85, 1.12, SentencingRehabilitative},
	"BEL": {73, 84, 1.08, SentencingRehabilitative},
	"IRL": {77, 87, 1.10, SentencingRehabilitative},
	"ISL": {72, 88, 1.15, SentencingRehabilitative},
	"KOR": {63, 81, 1.22, SentencingRehabilitative},
	"TWN": {67, 83, 1.18, SentencingStandard},
	"CHN": {42, 52, 1.12, SentencingPunitive},
	"HKG": {75, 82, 1.25, SentencingStandard},
	"MAC": {68, 76, 1.15, SentencingStandard},
	"RUS": {26, 32, 0.92, SentencingPunitive},
	"BLR": {37, 36, 0.95, SentencingPunitive},
	"BRA": {36, 48, 0.78, SentencingPunitive},
	"MEX": {31, 38, 0.68, SentencingStandard},
	"SLV": {31, 40, 0.85, SentencingPunitive},
	"CUB": {42, 46, 0.95, SentencingPunitive},
	"THA": {35, 48, 0.85, SentencingPunitive},
	"RWA": {53, 56, 0.92, SentencingPunitive},
	"SAU": {52, 56, 1.08, SentencingPunitive},
	"ARE": {68, 72, 1.18, SentencingPunitive},
	"QAT": {58, 66, 1.12, SentencingPunitive},
	"KWT": {46, 55, 1.02, SentencingPunitive},
	"OMN": {43, 54, 1.00, SentencingPunitive},
	"BHR": {42, 52, 1.02, SentencingPunitive},
	"IRN": {24, 30, 0.85, SentencingPunitive},
	"EGY": {30, 38, 0.82, SentencingPunitive},
	"PAN": {35, 46, 0.82, SentencingPunitive},
	"VEN": {13, 18, 0.62, SentencingPunitive},
	"NIC": {17, 22, 0.68, SentencingPunitive},
	"MMR": {20, 22, 0.65, SentencingPunitive},
	"AFG": {20, 18, 0.58, SentencingPunitive},
	"TKM": {18, 22, 0.75, SentencingPunitive},
	"PRK": {17, 15, 0.90, SentencingPunitive},
	"IND": {39, 51, 0.82, SentencingStandard},
	"IDN": {34, 46, 0.78, SentencingStandard},
	"PHL": {34, 44, 0.76, SentencingStandard},
	"VNM": {41, 48, 0.88, SentencingStandard},
	"MYS": {50, 62, 0.95, SentencingStandard},
	"ZAF": {41, 54, 0.78, SentencingStandard},
	"ARG": {37, 48, 0.82, SentencingStandard},
	"CHL": {66, 75, 1.00, SentencingStandard},
	"COL": {40, 48, 0.78, SentencingStandard},
	"PER": {33, 42, 0.74, SentencingStandard},
	"POL": {54, 66, 0.98, SentencingStandard},
	"CZE": {57, 75, 1.04, SentencingStandard},
	"HUN": {42, 56, 0.95, SentencingStandard},
	"ROU": {46, 60, 0.90, SentencingStandard},
	"UKR": {36, 44, 0.82, SentencingStandard},
}

var sentencingTierByISO = map[string]string{
	// 6.1 North America (4)
	"CAN": SentencingRehabilitative, "MEX": SentencingStandard, "PRI": SentencingPunitive, "USA": SentencingPunitive,
	// 6.2 Europe (47)
	"ALB": SentencingStandard, "AND": SentencingRehabilitative, "ARM": SentencingStandard, "AUT": SentencingRehabilitative,
	"AZE": SentencingPunitive, "BEL": SentencingRehabilitative, "BGR": SentencingStandard, "BIH": SentencingStandard,
	"BLR": SentencingPunitive, "CHE": SentencingRehabilitative, "CYP": SentencingRehabilitative, "CZE": SentencingStandard,
	"DEU": SentencingRehabilitative, "DNK": SentencingRehabilitative, "ESP": SentencingRehabilitative, "EST": SentencingStandard,
	"FIN": SentencingRehabilitative, "FRA": SentencingRehabilitative, "GBR": SentencingStandard, "GEO": SentencingPunitive,
	"GRC": SentencingRehabilitative, "HRV": SentencingRehabilitative, "HUN": SentencingStandard, "IRL": SentencingRehabilitative,
	"ISL": SentencingRehabilitative, "ITA": SentencingRehabilitative, "LIE": SentencingRehabilitative, "LTU": SentencingStandard,
	"LUX": SentencingRehabilitative, "LVA": SentencingStandard, "MCO": SentencingRehabilitative, "MDA": SentencingStandard,
	"MKD": SentencingStandard, "MLT": SentencingRehabilitative, "MNE": SentencingStandard, "NLD": SentencingRehabilitative,
	"NOR": SentencingRehabilitative, "POL": SentencingStandard, "PRT": SentencingRehabilitative, "ROU": SentencingStandard,
	"RUS": SentencingPunitive, "SMR": SentencingRehabilitative, "SRB": SentencingStandard, "SVK": SentencingStandard,
	"SVN": SentencingRehabilitative, "SWE": SentencingRehabilitative, "UKR": SentencingStandard,
	// 6.3 East & Central Asia (13)
	"CHN": SentencingPunitive, "HKG": SentencingStandard, "JPN": SentencingRehabilitative, "KAZ": SentencingStandard,
	"KGZ": SentencingStandard, "KOR": SentencingRehabilitative, "MAC": SentencingStandard, "MNG": SentencingStandard,
	"PRK": SentencingPunitive, "TJK": SentencingStandard, "TKM": SentencingPunitive, "TWN": SentencingStandard,
	"UZB": SentencingStandard,
	// 6.4 South & Southeast Asia (19)
	"AFG": SentencingPunitive, "BGD": SentencingStandard, "BRN": SentencingPunitive, "BTN": SentencingStandard,
	"IDN": SentencingStandard, "IND": SentencingStandard, "KHM": SentencingStandard, "LAO": SentencingStandard,
	"LKA": SentencingStandard, "MDV": SentencingPunitive, "MMR": SentencingPunitive, "MYS": SentencingStandard,
	"NPL": SentencingStandard, "PAK": SentencingStandard, "PHL": SentencingStandard, "SGP": SentencingPunitive,
	"THA": SentencingPunitive, "TLS": SentencingStandard, "VNM": SentencingStandard,
	// 6.5 Middle East & North Africa (22)
	"ARE": SentencingPunitive, "BHR": SentencingPunitive, "DZA": SentencingStandard, "EGY": SentencingPunitive,
	"IRN": SentencingPunitive, "IRQ": SentencingStandard, "ISR": SentencingStandard, "JOR": SentencingStandard,
	"KWT": SentencingPunitive, "LBN": SentencingStandard, "LBY": SentencingPunitive, "MAR": SentencingStandard,
	"MRT": SentencingStandard, "OMN": SentencingPunitive, "PSE": SentencingStandard, "QAT": SentencingPunitive,
	"SAU": SentencingPunitive, "SDN": SentencingPunitive, "SYR": SentencingPunitive, "TUN": SentencingStandard,
	"TUR": SentencingPunitive, "YEM": SentencingPunitive,
	// 6.6 Latin America, Caribbean & Oceania (40)
	"ARG": SentencingStandard, "ATG": SentencingPunitive, "AUS": SentencingStandard, "BHS": SentencingPunitive,
	"BLZ": SentencingPunitive, "BOL": SentencingStandard, "BRA": SentencingPunitive, "BRB": SentencingPunitive,
	"CHL": SentencingStandard, "COL": SentencingStandard, "CRI": SentencingStandard, "CUB": SentencingPunitive,
	"DMA": SentencingPunitive, "DOM": SentencingStandard, "ECU": SentencingStandard, "FJI": SentencingStandard,
	"GRD": SentencingPunitive, "GTM": SentencingStandard, "GUY": SentencingStandard, "HND": SentencingStandard,
	"HTI": SentencingStandard, "JAM": SentencingStandard, "KNA": SentencingPunitive, "LCA": SentencingPunitive,
	"NIC": SentencingPunitive, "NZL": SentencingRehabilitative, "PAN": SentencingPunitive, "PER": SentencingStandard,
	"PNG": SentencingStandard, "PRY": SentencingStandard, "SLB": SentencingStandard, "SLV": SentencingPunitive,
	"SUR": SentencingStandard, "TON": SentencingStandard, "TTO": SentencingStandard, "URY": SentencingPunitive,
	"VCT": SentencingPunitive, "VEN": SentencingPunitive, "VUT": SentencingStandard, "WSM": SentencingStandard,
	// 6.7 Sub-Saharan Africa (41)
	"AGO": SentencingStandard, "BDI": SentencingStandard, "BEN": SentencingStandard, "BFA": SentencingStandard,
	"BWA": SentencingStandard, "CIV": SentencingStandard, "CMR": SentencingStandard, "COD": SentencingStandard,
	"COG": SentencingStandard, "CPV": SentencingStandard, "DJI": SentencingStandard, "ETH": SentencingPunitive,
	"GAB": SentencingStandard, "GHA": SentencingStandard, "GIN": SentencingStandard, "GMB": SentencingStandard,
	"KEN": SentencingStandard, "LBR": SentencingStandard, "LSO": SentencingStandard, "MDG": SentencingStandard,
	"MLI": SentencingStandard, "MOZ": SentencingStandard, "MUS": SentencingStandard, "MWI": SentencingStandard,
	"NAM": SentencingStandard, "NER": SentencingStandard, "NGA": SentencingStandard, "RWA": SentencingPunitive,
	"SEN": SentencingStandard, "SLE": SentencingStandard, "SOM": SentencingPunitive, "SSD": SentencingStandard,
	"SWZ": SentencingPunitive, "SYC": SentencingPunitive, "TCD": SentencingStandard, "TGO": SentencingStandard,
	"TZA": SentencingStandard, "UGA": SentencingPunitive, "ZAF": SentencingStandard, "ZMB": SentencingStandard,
	"ZWE": SentencingPunitive,
}

var rehabilitativeRegionISO = map[string]bool{
	"LUX": true, "GRC": true, "HRV": true, "SVN": true, "MLT": true, "CYP": true,
	"AND": true, "LIE": true, "MCO": true, "SMR": true,
}

// SentencingMultiplierForTier returns the normalized duration multiplier for SentencingTier.
func SentencingMultiplierForTier(tier string) float64 {
	switch tier {
	case SentencingRehabilitative:
		return 0.65
	case SentencingPunitive:
		return 1.60
	default:
		return 1.00
	}
}

// DeriveCountryGovernance deterministically computes CountryGovernanceProfile for any ISO3 country.
func DeriveCountryGovernance(iso, region, regimeType string, gdpPerCapUSD, stability float64) CountryGovernanceProfile {
	u := strings.ToUpper(strings.TrimSpace(iso))
	if u == "" {
		u = "USA"
	}
	langProf := CountryLanguageProfileForISO(u)
	if a, ok := curatedGovernanceByISO[u]; ok {
		return CountryGovernanceProfile{
			ISO3:                     u,
			CorruptionIndex:          a.corruption,
			RuleOfLaw:                a.ruleOfLaw,
			EnforcementClearanceMult: a.clearance,
			SentencingTier:           a.sentTier,
			SentencingMult:           SentencingMultiplierForTier(a.sentTier),
			VisaCrimStrict:           langProf.VisaCriminalStrictness,
		}
	}

	gdpNorm := clampApt(math.Log10(math.Max(gdpPerCapUSD, 600.0)/600.0)/2.1, 0.0, 1.0)
	stabNorm := clampApt(stability, 0.0, 1.0)
	if stabNorm <= 0 {
		stabNorm = 0.55
	}
	cpi := clampApt(18.0+46.0*gdpNorm+22.0*(stabNorm-0.3), 12.0, 92.0)
	rol := clampApt(cpi+6.0*stabNorm, 12.0, 95.0)
	clearance := clampApt(0.55+0.55*gdpNorm+0.25*stabNorm, 0.55, 1.45)

	tier := SentencingStandard
	if explicit, okExplicit := sentencingTierByISO[u]; okExplicit {
		tier = explicit
	} else if rehabilitativeRegionISO[u] || (strings.EqualFold(region, "europe") && cpi >= 55) {
		tier = SentencingRehabilitative
	} else if regimeType == "absolute_monarchy" || regimeType == "federated_monarchy" ||
		regimeType == "state_capitalist" || regimeType == "one_party" || regimeType == "theocratic_republic" ||
		strings.Contains(regimeType, "junta") ||
		stabNorm < 0.35 {
		tier = SentencingPunitive
	}

	return CountryGovernanceProfile{
		ISO3:                     u,
		CorruptionIndex:          math.Round(cpi*10) / 10,
		RuleOfLaw:                math.Round(rol*10) / 10,
		EnforcementClearanceMult: math.Round(clearance*100) / 100,
		SentencingTier:           tier,
		SentencingMult:           SentencingMultiplierForTier(tier),
		VisaCrimStrict:           langProf.VisaCriminalStrictness,
	}
}

// EffectiveCountryGovernance guarantees zero-value-safe governance defaults for legacy snapshots.
func EffectiveCountryGovernance(cc CountryComponent) CountryGovernanceProfile {
	if cc.CorruptionIndex > 0 && cc.EnforcementClearanceMult > 0 && cc.SentencingTier != "" {
		visa := cc.VisaCriminalStrictness
		if visa == "" {
			visa = CountryLanguageProfileForISO(cc.ISO3).VisaCriminalStrictness
		}
		return CountryGovernanceProfile{
			ISO3:                     cc.ISO3,
			CorruptionIndex:          cc.CorruptionIndex,
			RuleOfLaw:                cc.RuleOfLaw,
			EnforcementClearanceMult: cc.EnforcementClearanceMult,
			SentencingTier:           cc.SentencingTier,
			SentencingMult:           SentencingMultiplierForTier(cc.SentencingTier),
			VisaCrimStrict:           visa,
		}
	}
	stabProxy := clampApt(0.75-cc.SanctionRisk*0.50, 0.25, 0.90)
	return DeriveCountryGovernance(cc.ISO3, cc.Region, cc.RegimeType, cc.GDPPerCapitaUSD, stabProxy)
}

// HydrateCountryGovernance populates missing v0.17.0 governance fields on CountryComponent safely.
func HydrateCountryGovernance(cc *CountryComponent) {
	if cc == nil {
		return
	}
	stabProxy := clampApt(0.75-cc.SanctionRisk*0.50, 0.25, 0.90)
	gov := DeriveCountryGovernance(cc.ISO3, cc.Region, cc.RegimeType, cc.GDPPerCapitaUSD, stabProxy)
	if cc.CorruptionIndex <= 0 {
		cc.CorruptionIndex = gov.CorruptionIndex
	}
	if cc.RuleOfLaw <= 0 {
		cc.RuleOfLaw = gov.RuleOfLaw
	}
	if cc.EnforcementClearanceMult <= 0 {
		cc.EnforcementClearanceMult = gov.EnforcementClearanceMult
	}
	if cc.SentencingTier == "" {
		cc.SentencingTier = gov.SentencingTier
	}
}

// HydrateSimLODGovernance populates v0.17.0 governance fields on SimLODCountry safely.
func HydrateSimLODGovernance(c *SimLODCountry) {
	if c == nil {
		return
	}
	if c.CorruptionIndex > 0 && c.RuleOfLaw > 0 && c.EnforcementClearanceMult > 0 && c.SentencingTier != "" {
		return
	}
	stabNorm := c.Stability
	if stabNorm > 1.0 {
		stabNorm /= 100.0
	}
	gov := DeriveCountryGovernance(c.ISO3, c.Region, c.RegimeType, c.GDPPerCapitaUSD, stabNorm)
	if c.CorruptionIndex <= 0 {
		c.CorruptionIndex = gov.CorruptionIndex
	}
	if c.RuleOfLaw <= 0 {
		c.RuleOfLaw = gov.RuleOfLaw
	}
	if c.EnforcementClearanceMult <= 0 {
		c.EnforcementClearanceMult = gov.EnforcementClearanceMult
	}
	if c.SentencingTier == "" {
		c.SentencingTier = gov.SentencingTier
	}
}

// BriberyEfficacyMult computes normalized bribery leverage from CorruptionIndex [0..100].
func BriberyEfficacyMult(corruptionIndex float64) float64 {
	return clampApt(1.45-0.011*corruptionIndex, 0.30, 1.40)
}

// BribeDetectionRisk computes baseline annual detection risk of an official bribe from RuleOfLaw [0..100].
func BribeDetectionRisk(ruleOfLaw float64) float64 {
	return clampApt(0.03+0.0025*ruleOfLaw, 0.04, 0.28)
}

// ProsecutionQualityMult computes prosecution/forensic multiplier from RuleOfLaw [0..100].
func ProsecutionQualityMult(ruleOfLaw float64) float64 {
	return clampApt(0.60+0.0060*ruleOfLaw, 0.65, 1.25)
}

// WiretapGrowthMult computes surveillance accumulation multiplier from RuleOfLaw [0..100].
func WiretapGrowthMult(ruleOfLaw float64) float64 {
	return clampApt(0.55+0.0075*ruleOfLaw, 0.60, 1.30)
}
