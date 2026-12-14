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

var countryWelfareTierMap = map[string]string{
	// 21 Strong Nordic / Continental EU & European Microstates
	"DNK": WelfareStrongNordicEU, "SWE": WelfareStrongNordicEU, "NOR": WelfareStrongNordicEU,
	"FIN": WelfareStrongNordicEU, "ISL": WelfareStrongNordicEU, "DEU": WelfareStrongNordicEU,
	"FRA": WelfareStrongNordicEU, "NLD": WelfareStrongNordicEU, "BEL": WelfareStrongNordicEU,
	"LUX": WelfareStrongNordicEU, "AUT": WelfareStrongNordicEU, "CHE": WelfareStrongNordicEU,
	"ESP": WelfareStrongNordicEU, "ITA": WelfareStrongNordicEU, "PRT": WelfareStrongNordicEU,
	"SVN": WelfareStrongNordicEU, "IRL": WelfareStrongNordicEU, "LIE": WelfareStrongNordicEU,
	"MCO": WelfareStrongNordicEU, "SMR": WelfareStrongNordicEU, "AND": WelfareStrongNordicEU,

	// 23 Moderate OECD & Upper-Income Insurance
	"USA": WelfareModerateOECD, "GBR": WelfareModerateOECD, "CAN": WelfareModerateOECD,
	"AUS": WelfareModerateOECD, "NZL": WelfareModerateOECD, "JPN": WelfareModerateOECD,
	"KOR": WelfareModerateOECD, "ISR": WelfareModerateOECD, "CZE": WelfareModerateOECD,
	"POL": WelfareModerateOECD, "EST": WelfareModerateOECD, "LVA": WelfareModerateOECD,
	"LTU": WelfareModerateOECD, "SVK": WelfareModerateOECD, "HUN": WelfareModerateOECD,
	"HRV": WelfareModerateOECD, "GRC": WelfareModerateOECD, "CYP": WelfareModerateOECD,
	"MLT": WelfareModerateOECD, "TWN": WelfareModerateOECD, "URY": WelfareModerateOECD,
	"CHL": WelfareModerateOECD, "CRI": WelfareModerateOECD,

	// 11 Provident City-States & Resource Micro-Monarchies
	"SGP": WelfareProvidentCityState, "HKG": WelfareProvidentCityState, "MAC": WelfareProvidentCityState,
	"ARE": WelfareProvidentCityState, "QAT": WelfareProvidentCityState, "KWT": WelfareProvidentCityState,
	"SAU": WelfareProvidentCityState, "BHR": WelfareProvidentCityState, "OMN": WelfareProvidentCityState,
	"BRN": WelfareProvidentCityState, "BHS": WelfareProvidentCityState,

	// Emerging Contributory (OECD SOCX / ILO WSPR / World Bank ASPIRE)
	"TUR": WelfareEmergingContributory, "RUS": WelfareEmergingContributory, "CHN": WelfareEmergingContributory,
	"IND": WelfareEmergingContributory, "BRA": WelfareEmergingContributory, "MEX": WelfareEmergingContributory,
	"ARG": WelfareEmergingContributory, "COL": WelfareEmergingContributory, "PER": WelfareEmergingContributory,
	"ZAF": WelfareEmergingContributory, "MYS": WelfareEmergingContributory, "THA": WelfareEmergingContributory,
	"IDN": WelfareEmergingContributory, "VNM": WelfareEmergingContributory, "PHL": WelfareEmergingContributory,
	"ROU": WelfareEmergingContributory, "BGR": WelfareEmergingContributory, "SRB": WelfareEmergingContributory,
	"UKR": WelfareEmergingContributory, "BLR": WelfareEmergingContributory, "KAZ": WelfareEmergingContributory,
	"UZB": WelfareEmergingContributory, "GEO": WelfareEmergingContributory, "ARM": WelfareEmergingContributory,
	"AZE": WelfareEmergingContributory, "EGY": WelfareEmergingContributory, "MAR": WelfareEmergingContributory,
	"TUN": WelfareEmergingContributory, "DZA": WelfareEmergingContributory, "JOR": WelfareEmergingContributory,
	"IRN": WelfareEmergingContributory, "PAN": WelfareEmergingContributory, "DOM": WelfareEmergingContributory,
	"ECU": WelfareEmergingContributory, "PRY": WelfareEmergingContributory, "BOL": WelfareEmergingContributory,
	"BWA": WelfareEmergingContributory, "NAM": WelfareEmergingContributory, "MUS": WelfareEmergingContributory,
	"SYC": WelfareEmergingContributory, "ALB": WelfareEmergingContributory, "MKD": WelfareEmergingContributory,
	"BIH": WelfareEmergingContributory, "MNE": WelfareEmergingContributory, "MDA": WelfareEmergingContributory,
	"LKA": WelfareEmergingContributory, "MNG": WelfareEmergingContributory, "JAM": WelfareEmergingContributory,
	"TTO": WelfareEmergingContributory, "BRB": WelfareEmergingContributory, "FJI": WelfareEmergingContributory,
	"CPV": WelfareEmergingContributory, "GAB": WelfareEmergingContributory, "LBN": WelfareEmergingContributory,
	"IRQ": WelfareEmergingContributory, "LBY": WelfareEmergingContributory, "CUB": WelfareEmergingContributory,
	"ATG": WelfareEmergingContributory, "BLZ": WelfareEmergingContributory, "BTN": WelfareEmergingContributory,
	"DMA": WelfareEmergingContributory, "GRD": WelfareEmergingContributory, "GUY": WelfareEmergingContributory,
	"KNA": WelfareEmergingContributory, "LCA": WelfareEmergingContributory, "MDV": WelfareEmergingContributory,
	"PRI": WelfareEmergingContributory, "SUR": WelfareEmergingContributory, "SWZ": WelfareEmergingContributory,
	"TON": WelfareEmergingContributory, "VCT": WelfareEmergingContributory,

	// Minimal / Informal Safety Nets
	"NGA": WelfareMinimalInformal, "KEN": WelfareMinimalInformal, "ETH": WelfareMinimalInformal,
	"GHA": WelfareMinimalInformal, "PAK": WelfareMinimalInformal, "BGD": WelfareMinimalInformal,
	"NPL": WelfareMinimalInformal, "MMR": WelfareMinimalInformal, "KHM": WelfareMinimalInformal,
	"LAO": WelfareMinimalInformal, "AFG": WelfareMinimalInformal, "YEM": WelfareMinimalInformal,
	"SDN": WelfareMinimalInformal, "SYR": WelfareMinimalInformal, "HTI": WelfareMinimalInformal,
	"GTM": WelfareMinimalInformal, "HND": WelfareMinimalInformal, "SLV": WelfareMinimalInformal,
	"NIC": WelfareMinimalInformal, "VEN": WelfareMinimalInformal, "PNG": WelfareMinimalInformal,
	"COD": WelfareMinimalInformal, "TZA": WelfareMinimalInformal, "UGA": WelfareMinimalInformal,
	"MOZ": WelfareMinimalInformal, "MDG": WelfareMinimalInformal, "MWI": WelfareMinimalInformal,
	"MLI": WelfareMinimalInformal, "BFA": WelfareMinimalInformal, "NER": WelfareMinimalInformal,
	"TCD": WelfareMinimalInformal, "SOM": WelfareMinimalInformal, "SSD": WelfareMinimalInformal,
	"ZMB": WelfareMinimalInformal, "ZWE": WelfareMinimalInformal, "CMR": WelfareMinimalInformal,
	"SEN": WelfareMinimalInformal, "CIV": WelfareMinimalInformal, "GIN": WelfareMinimalInformal,
	"RWA": WelfareMinimalInformal, "BDI": WelfareMinimalInformal, "TGO": WelfareMinimalInformal,
	"BEN": WelfareMinimalInformal, "SLE": WelfareMinimalInformal, "LBR": WelfareMinimalInformal,
	"COG": WelfareMinimalInformal, "AGO": WelfareMinimalInformal, "MRT": WelfareMinimalInformal,
	"DJI": WelfareMinimalInformal, "GMB": WelfareMinimalInformal, "LSO": WelfareMinimalInformal,
	"PSE": WelfareMinimalInformal, "SLB": WelfareMinimalInformal, "VUT": WelfareMinimalInformal,
	"WSM": WelfareMinimalInformal, "KGZ": WelfareMinimalInformal, "TJK": WelfareMinimalInformal,
	"TKM": WelfareMinimalInformal, "PRK": WelfareMinimalInformal, "TLS": WelfareMinimalInformal,
}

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
