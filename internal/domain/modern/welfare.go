package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical 5-tier 186-country Welfare & Social Safety Net classifications (v0.16.1, Triage A3).
const (
	WelfareStrongNordicEU       = "strong_nordic_eu"
	WelfareModerateOECD         = "moderate_oecd"
	WelfareProvidentCityState   = "provident_city_state"
	WelfareEmergingContributory = "emerging_contributory"
	WelfareMinimalInformal      = "minimal_informal"

	WelfareProgramUnemployment = "unemployment"
	WelfareProgramBasicAid     = "basic_aid"
)

// WelfarePolicy encodes calibrated statutory replacement rates, durations, floors, eviction grace,
// and distress health cushions for one national welfare tier.
type WelfarePolicy struct {
	Tier                 string
	UINRR                float64 // formal unemployment insurance net replacement rate
	UIMaxMonths          int
	UICapMedianMult      float64 // monthly UI benefit cap as multiple of city median formal wage
	SocialAssistFloorPct float64 // means-tested social assistance as fraction of city median formal wage
	ExpatSocialAssistPct float64 // non-citizen/non-PR social assistance floor
	EvictionGraceMonths  int     // missed rent grace limit for primary residential lease
	HealthDecayCushion   float64 // fraction reduction in emergency housing health decay
	FamilyPovertyShield  float64 // child-benefit cushion in [0.05, 0.85]
	RequiresCitizenOrPR  bool    // true for provident city-states restricting formal aid to citizens/PRs
}

// WelfarePolicyFor returns the calibrated welfare parameters for tier, defaulting to emerging_contributory.
func WelfarePolicyFor(tier string) WelfarePolicy {
	switch tier {
	case WelfareStrongNordicEU:
		return WelfarePolicy{
			Tier:                 WelfareStrongNordicEU,
			UINRR:                0.72,
			UIMaxMonths:          18,
			UICapMedianMult:      1.35,
			SocialAssistFloorPct: 0.32,
			ExpatSocialAssistPct: 0.24,
			EvictionGraceMonths:  5,
			HealthDecayCushion:   0.40,
			FamilyPovertyShield:  0.85,
		}
	case WelfareModerateOECD:
		return WelfarePolicy{
			Tier:                 WelfareModerateOECD,
			UINRR:                0.52,
			UIMaxMonths:          9,
			UICapMedianMult:      1.00,
			SocialAssistFloorPct: 0.18,
			ExpatSocialAssistPct: 0.10,
			EvictionGraceMonths:  3,
			HealthDecayCushion:   0.20,
			FamilyPovertyShield:  0.55,
		}
	case WelfareProvidentCityState:
		return WelfarePolicy{
			Tier:                 WelfareProvidentCityState,
			UINRR:                0.20,
			UIMaxMonths:          3,
			UICapMedianMult:      0.75,
			SocialAssistFloorPct: 0.16,
			ExpatSocialAssistPct: 0.00,
			EvictionGraceMonths:  2,
			HealthDecayCushion:   0.25,
			FamilyPovertyShield:  0.45,
			RequiresCitizenOrPR:  true,
		}
	case WelfareMinimalInformal:
		return WelfarePolicy{
			Tier:                 WelfareMinimalInformal,
			UINRR:                0.00,
			UIMaxMonths:          0,
			UICapMedianMult:      0.00,
			SocialAssistFloorPct: 0.02,
			ExpatSocialAssistPct: 0.00,
			EvictionGraceMonths:  1,
			HealthDecayCushion:   0.00,
			FamilyPovertyShield:  0.05,
		}
	default:
		return WelfarePolicy{
			Tier:                 WelfareEmergingContributory,
			UINRR:                0.40,
			UIMaxMonths:          5,
			UICapMedianMult:      0.80,
			SocialAssistFloorPct: 0.08,
			ExpatSocialAssistPct: 0.00,
			EvictionGraceMonths:  2,
			HealthDecayCushion:   0.10,
			FamilyPovertyShield:  0.25,
		}
	}
}

var countryWelfareTierMap = buildISOGroupMap(map[string][]string{
	// 21 Strong Nordic / Continental EU & European Microstates
	WelfareStrongNordicEU: {
		"DNK", "SWE", "NOR", "FIN", "ISL", "DEU", "FRA", "NLD", "BEL", "LUX",
		"AUT", "CHE", "ESP", "ITA", "PRT", "SVN", "IRL", "LIE", "MCO", "SMR", "AND",
	},
	// 23 Moderate OECD & Upper-Income Insurance
	WelfareModerateOECD: {
		"USA", "GBR", "CAN", "AUS", "NZL", "JPN", "KOR", "ISR", "CZE", "POL",
		"EST", "LVA", "LTU", "SVK", "HUN", "HRV", "GRC", "CYP", "MLT", "TWN",
		"URY", "CHL", "CRI",
	},
	// 11 Provident City-States & Resource Micro-Monarchies
	WelfareProvidentCityState: {
		"SGP", "HKG", "MAC", "ARE", "QAT", "KWT", "SAU", "BHR", "OMN", "BRN", "BHS",
	},
	// Emerging Contributory (OECD SOCX / ILO WSPR / World Bank ASPIRE)
	WelfareEmergingContributory: {
		"TUR", "RUS", "CHN", "IND", "BRA", "MEX", "ARG", "COL", "PER", "ZAF",
		"MYS", "THA", "IDN", "VNM", "PHL", "ROU", "BGR", "SRB", "UKR", "BLR",
		"KAZ", "UZB", "GEO", "ARM", "AZE", "EGY", "MAR", "TUN", "DZA", "JOR",
		"IRN", "PAN", "DOM", "ECU", "PRY", "BOL", "BWA", "NAM", "MUS", "SYC",
		"ALB", "MKD", "BIH", "MNE", "MDA", "LKA", "MNG", "JAM", "TTO", "BRB",
		"FJI", "CPV", "GAB", "LBN", "IRQ", "LBY", "CUB", "ATG", "BLZ", "BTN",
		"DMA", "GRD", "GUY", "KNA", "LCA", "MDV", "PRI", "SUR", "SWZ", "TON", "VCT",
	},
	// Minimal / Informal Safety Nets
	WelfareMinimalInformal: {
		"NGA", "KEN", "ETH", "GHA", "PAK", "BGD", "NPL", "MMR", "KHM", "LAO",
		"AFG", "YEM", "SDN", "SYR", "HTI", "GTM", "HND", "SLV", "NIC", "VEN",
		"PNG", "COD", "TZA", "UGA", "MOZ", "MDG", "MWI", "MLI", "BFA", "NER",
		"TCD", "SOM", "SSD", "ZMB", "ZWE", "CMR", "SEN", "CIV", "GIN", "RWA",
		"BDI", "TGO", "BEN", "SLE", "LBR", "COG", "AGO", "MRT", "DJI", "GMB",
		"LSO", "PSE", "SLB", "VUT", "WSM", "KGZ", "TJK", "TKM", "PRK", "TLS",
	},
})

// IsValidWelfareTier reports whether tier is one of the 5 canonical welfare tiers.
func IsValidWelfareTier(tier string) bool {
	switch tier {
	case WelfareStrongNordicEU, WelfareModerateOECD, WelfareProvidentCityState, WelfareEmergingContributory, WelfareMinimalInformal:
		return true
	default:
		return false
	}
}

// WelfareTierForISO maps iso3 and GDP per capita to one of the 5 canonical welfare tiers.
func WelfareTierForISO(iso3 string, gdpPerCapitaUSD float64) string {
	key := strings.ToUpper(strings.TrimSpace(iso3))
	if tier, ok := countryWelfareTierMap[key]; ok {
		return tier
	}
	switch {
	case gdpPerCapitaUSD > 0 && gdpPerCapitaUSD < 3200:
		return WelfareMinimalInformal
	case gdpPerCapitaUSD >= 18000:
		return WelfareModerateOECD
	default:
		return WelfareEmergingContributory
	}
}

// EffectiveWelfareTier returns the validated welfare tier on cc, falling back to WelfareTierForISO.
func EffectiveWelfareTier(cc CountryComponent) string {
	if IsValidWelfareTier(cc.WelfareTier) {
		return cc.WelfareTier
	}
	return WelfareTierForISO(cc.ISO3, cc.GDPPerCapitaUSD)
}

// IsCitizenOrPermanentResident reports whether pc holds citizenship or active permanent residency in hostISO3.
func IsCitizenOrPermanentResident(pc PersonComponent, hostISO3 string, nowTick kernel.Tick) bool {
	iso := strings.ToUpper(strings.TrimSpace(hostISO3))
	if iso == "" {
		return true
	}
	if len(pc.CitizenshipISO3s) == 0 && len(pc.ActiveVisas) == 0 && pc.CitizenshipCountryID == 0 {
		return true
	}
	if slices.Contains(pc.CitizenshipISO3s, iso) {
		return true
	}
	for _, v := range pc.ActiveVisas {
		if strings.EqualFold(v.CountryISO3, iso) && (v.ExpiresAtTick == 0 || v.ExpiresAtTick > nowTick) {
			if v.Kind == VisaPermanentRes || v.Kind == VisaCitizen {
				return true
			}
		}
	}
	return false
}

// ComputeUIBenefitMonthly calculates the monthly unemployment insurance payout and max months for an unemployed worker.
func ComputeUIBenefitMonthly(policy WelfarePolicy, lastSalaryLocal, scaledMedianWage kernel.Amount, citizenOrPR bool) (monthly kernel.Amount, months int) {
	if policy.UIMaxMonths <= 0 || policy.UINRR <= 0 || lastSalaryLocal <= 0 || scaledMedianWage <= 0 {
		return 0, 0
	}
	if policy.RequiresCitizenOrPR && !citizenOrPR {
		return 0, 0
	}
	raw := kernel.Amount(math.Round(float64(lastSalaryLocal) * policy.UINRR))
	capAmt := kernel.Amount(math.Round(float64(scaledMedianWage) * policy.UICapMedianMult))
	if capAmt > 0 && raw > capAmt {
		raw = capAmt
	}
	if raw < 100 {
		raw = 100
	}
	return raw, policy.UIMaxMonths
}

// ComputeSocialAssistMonthly calculates monthly means-tested social assistance payout based on welfare tier and residency.
func ComputeSocialAssistMonthly(policy WelfarePolicy, scaledMedianWage kernel.Amount, citizenOrPR bool) kernel.Amount {
	if scaledMedianWage <= 0 {
		return 0
	}
	pct := policy.SocialAssistFloorPct
	if !citizenOrPR {
		pct = policy.ExpatSocialAssistPct
	}
	if pct <= 0 {
		return 0
	}
	amt := kernel.Amount(math.Round(float64(scaledMedianWage) * pct))
	if amt < 100 {
		return 100
	}
	return amt
}

// CrisisHazardMultiplier scales negative stochastic event hazards during post-crisis adaptation in [0.35, 1.0].
func CrisisHazardMultiplier(crisisAdaptation float64) float64 {
	ca := clampApt(crisisAdaptation, 0.0, 1.0)
	return clampApt(1.0-0.65*ca, 0.35, 1.0)
}

// CrisisRecoveryMultiplier boosts recovery lead/opportunity weights during post-crisis adaptation in [1.0, 2.20].
func CrisisRecoveryMultiplier(crisisAdaptation float64) float64 {
	ca := clampApt(crisisAdaptation, 0.0, 1.0)
	return 1.0 + 1.20*ca
}

// BumpCrisisAdaptation increments crisis adaptation safely within [0.0, 1.0].
func BumpCrisisAdaptation(cur, delta float64) float64 {
	if delta <= 0 {
		return clampApt(cur, 0.0, 1.0)
	}
	return clampApt(cur+delta, 0.0, 1.0)
}
