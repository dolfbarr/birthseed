package modern

import (
	"math"
	"slices"
	"strings"

	"worldline/internal/kernel"
)

// CountryTuitionProfile extends higher-education economics for any country with deterministic
// tuition regimes, domestic quality ceilings, need/income waivers, and stipend rules.
type CountryTuitionProfile struct {
	ISO3                     string          `json:"iso3"`
	Regime                   TuitionRegime   `json:"regime"`
	MaxUniTier               InstitutionTier `json:"max_uni_tier"`
	UniQualityCeiling        int             `json:"uni_quality_ceiling"`
	HasTier4Fallback         bool            `json:"has_tier4_fallback,omitempty"`
	TopTierIsPublic          bool            `json:"top_tier_is_public"`
	FacultyDiffAppliesPublic bool            `json:"faculty_diff_public"`

	// Domestic annual base rates in real 2026 USD (0 => statutory free OR wage-frac fallback).
	DomesticPublicAnnualUSD float64 `json:"dom_public_annual_usd"`
	DomesticPublicWageFrac  float64 `json:"dom_public_wage_frac,omitempty"`
	AdminFeeAnnualUSD       float64 `json:"admin_fee_annual_usd"`
	AdminFeeWageFrac        float64 `json:"admin_fee_wage_frac,omitempty"`
	ContractAnnualUSD       float64 `json:"contract_annual_usd,omitempty"`
	ElitePrivateAnnualUSD   float64 `json:"elite_private_annual_usd,omitempty"`

	// Income-tested waiver & need-based aid rules keyed to FamilyWealthClass.
	FreeWaiverMaxClass      string  `json:"free_waiver_max_class,omitempty"`
	PartialWaiverClass      string  `json:"partial_waiver_class,omitempty"`
	PartialWaiverPct        float64 `json:"partial_waiver_pct,omitempty"`
	EliteNeedAidMaxDiscount float64 `json:"elite_need_aid_max_disc,omitempty"`

	// Merit Budget vs Contract and domestic monthly stipend rules.
	BudgetSelectivityDelta   float64 `json:"budget_selectivity_delta,omitempty"`
	ContractSelectivityDelta float64 `json:"contract_selectivity_delta,omitempty"`
	DomesticStipendWageFrac  float64 `json:"dom_stipend_wage_frac,omitempty"`
	StipendLowIncomeOnly     bool    `json:"stipend_low_income_only,omitempty"`

	// Cross-border parity & international tracks (extended in v0.14.1).
	BlocParityGroup           string  `json:"bloc_parity_group,omitempty"`
	NonBlocLocalLangAnnualUSD float64 `json:"non_bloc_local_usd"`
	NonBlocEnglishAnnualUSD   float64 `json:"non_bloc_english_usd"`
	NonBlocLocalWageFrac      float64 `json:"non_bloc_local_wage_frac,omitempty"`
	NonBlocEnglishWageFrac    float64 `json:"non_bloc_english_wage_frac,omitempty"`
	EnglishTrackSelectivity   float64 `json:"english_track_selectivity,omitempty"`
	BlockedAccountMonths      int     `json:"blocked_account_months"`
	ServiceBondMonths         int     `json:"service_bond_months,omitempty"`
	ServiceBondDiscountPct    float64 `json:"service_bond_discount_pct,omitempty"`

	// Income-Contingent Loan (ICL) parameters (GBR Plan 5, AUS HECS-HELP, NZL StudyLink).
	ICLThresholdWageFrac float64 `json:"icl_threshold_wage_frac,omitempty"`
	ICLRepaymentRate     float64 `json:"icl_repayment_rate,omitempty"`
	ICLWriteOffMonths    int     `json:"icl_write_off_months,omitempty"`
	ICLRealInterestRate  float64 `json:"icl_real_interest_rate,omitempty"`
}

// Exhaustive 186-country MaxUniTier partition (16 + 56 + 71 + 43 = 186).
var (
	tier1GlobalEliteISO3 = []string{
		"AUS", "BEL", "CAN", "CHE", "CHN", "DEU", "DNK", "FRA",
		"GBR", "HKG", "JPN", "KOR", "NLD", "SGP", "SWE", "USA",
	}
	tier2NationalFlagshipISO3 = []string{
		"ARE", "ARG", "AUT", "BGR", "BLR", "BRA", "CHL", "COL",
		"CRI", "CYP", "CZE", "EGY", "ESP", "EST", "FIN", "GRC",
		"HRV", "HUN", "IDN", "IND", "IRL", "IRN", "ISL", "ISR",
		"ITA", "JOR", "KAZ", "LBN", "LTU", "LUX", "LVA", "MAC",
		"MEX", "MYS", "NOR", "NZL", "PAK", "PER", "PHL", "POL",
		"PRI", "PRT", "QAT", "ROU", "RUS", "SAU", "SRB", "SVK",
		"SVN", "THA", "TUR", "TWN", "UKR", "URY", "VNM", "ZAF",
	}
	tier3StandardRegionalISO3 = []string{
		"ALB", "AND", "ARM", "ATG", "AZE", "BGD", "BHR", "BHS",
		"BIH", "BLZ", "BOL", "BRB", "BRN", "BTN", "BWA", "CIV",
		"CMR", "CPV", "CUB", "DMA", "DOM", "DZA", "ECU", "FJI",
		"GAB", "GEO", "GHA", "GRD", "GTM", "GUY", "HND", "IRQ",
		"JAM", "KEN", "KGZ", "KHM", "KNA", "KWT", "LCA", "LIE",
		"LKA", "MAR", "MCO", "MDA", "MDV", "MKD", "MLT", "MNE",
		"MNG", "MUS", "NAM", "NGA", "NIC", "NPL", "OMN", "PAN",
		"PRY", "PSE", "RWA", "SEN", "SLV", "SMR", "SUR", "SWZ",
		"SYC", "TKM", "TTO", "TUN", "UZB", "VCT", "VEN",
	}
	tier4OpenUnderresourcedISO3 = []string{
		"AFG", "AGO", "BDI", "BEN", "BFA", "COD", "COG", "DJI",
		"ETH", "GIN", "GMB", "HTI", "LAO", "LBR", "LBY", "LSO",
		"MDG", "MLI", "MMR", "MOZ", "MRT", "MWI", "NER", "PNG",
		"PRK", "SDN", "SLB", "SLE", "SOM", "SSD", "SYR", "TCD",
		"TGO", "TJK", "TLS", "TON", "TZA", "UGA", "VUT", "WSM",
		"YEM", "ZMB", "ZWE",
	}
)

// All186MaxUniTierMap returns the deterministic 186-country domestic quality ceiling partition.
func All186MaxUniTierMap() map[string]InstitutionTier {
	out := make(map[string]InstitutionTier, 186)
	for _, iso := range tier1GlobalEliteISO3 {
		out[iso] = UniTier1GlobalElite
	}
	for _, iso := range tier2NationalFlagshipISO3 {
		out[iso] = UniTier2NationalFlagship
	}
	for _, iso := range tier3StandardRegionalISO3 {
		out[iso] = UniTier3StandardRegional
	}
	for _, iso := range tier4OpenUnderresourcedISO3 {
		out[iso] = UniTier4OpenUnderresourced
	}
	return out
}

// MaxUniTierForISO3 resolves the domestic higher-education quality ceiling for iso3.
func MaxUniTierForISO3(iso3 string) (InstitutionTier, bool) {
	switch {
	case slices.Contains(tier1GlobalEliteISO3, iso3):
		return UniTier1GlobalElite, true
	case slices.Contains(tier2NationalFlagshipISO3, iso3):
		return UniTier2NationalFlagship, true
	case slices.Contains(tier3StandardRegionalISO3, iso3):
		return UniTier3StandardRegional, true
	case slices.Contains(tier4OpenUnderresourcedISO3, iso3):
		return UniTier4OpenUnderresourced, true
	default:
		return UniTier3StandardRegional, false
	}
}

func qualityCeilingForMaxTier(tier InstitutionTier) int {
	switch tier {
	case UniTier1GlobalElite:
		return 98
	case UniTier2NationalFlagship:
		return 86
	case UniTier3StandardRegional:
		return 66
	case UniTier4OpenUnderresourced:
		return 42
	default:
		return 66
	}
}

func hasTier4FallbackISO3(iso3 string, maxTier InstitutionTier) bool {
	if maxTier == UniTier4OpenUnderresourced {
		return true
	}
	switch iso3 {
	case "IND", "BRA", "MEX", "IDN", "PHL", "PAK", "EGY", "ZAF", "VNM", "COL", "PER", "NGA":
		return true
	}
	if maxTier == UniTier3StandardRegional {
		switch iso3 {
		case "AND", "LIE", "MCO", "SMR", "MLT", "BRN", "BHR", "KWT", "OMN", "BHS", "BRB", "SYC", "TTO", "KNA", "ATG":
			return false
		default:
			return true
		}
	}
	return false
}

// CountryTuitionProfileFor returns the curated or regionally anchored tuition profile for iso3 (all 186 nations).
func CountryTuitionProfileFor(iso3 string) CountryTuitionProfile {
	maxTier, _ := MaxUniTierForISO3(iso3)
	ceil := qualityCeilingForMaxTier(maxTier)
	tier4FB := hasTier4FallbackISO3(iso3, maxTier)

	base := CountryTuitionProfile{
		ISO3:              iso3,
		MaxUniTier:        maxTier,
		UniQualityCeiling: ceil,
		HasTier4Fallback:  tier4FB,
		TopTierIsPublic:   true,
	}

	// Curated empirical overrides for 35 flagship nations (GLOBAL_TUITION_AND_UNI_TIERS_SPEC.md §2.2).
	if curated, ok := curatedCountryTuitionProfile(iso3, base); ok {
		return curated
	}
	return derivedRegionalTuitionProfile(iso3, base)
}

func curatedCountryTuitionProfile(iso3 string, p CountryTuitionProfile) (CountryTuitionProfile, bool) {
	switch iso3 {
	// Continental & Nordic Europe
	case "DEU":
		p.Regime = TuitionStatutoryFree
		p.AdminFeeAnnualUSD = 600 // Semesterbeitrag ~€552/yr
		p.ContractAnnualUSD = 11000
		p.DomesticStipendWageFrac = 0.22 // BAföG low-income
		p.StipendLowIncomeOnly = true
		p.BlocParityGroup = "eu_eea_ch"
		p.NonBlocEnglishAnnualUSD = 1500
		p.EnglishTrackSelectivity = -0.14
		p.BlockedAccountMonths = 12
		return p, true
	case "ITA":
		p.Regime = TuitionIncomeWaiverTier
		p.DomesticPublicAnnualUSD = 2500
		p.AdminFeeAnnualUSD = 170 // DSU tax & stamp ~€156/yr
		p.ElitePrivateAnnualUSD = 15500
		p.FreeWaiverMaxClass = FamilyClassWorkingClass
		p.PartialWaiverClass = FamilyClassMiddleClass
		p.PartialWaiverPct = 0.45
		p.DomesticStipendWageFrac = 0.12
		p.StipendLowIncomeOnly = true
		p.BlocParityGroup = "eu_eea_ch"
		p.NonBlocLocalLangAnnualUSD = 2200
		p.NonBlocEnglishAnnualUSD = 3200
		p.BlockedAccountMonths = 12
		return p, true
	case "FRA":
		p.Regime = TuitionIncomeWaiverTier
		p.DomesticPublicAnnualUSD = 220
		p.AdminFeeAnnualUSD = 115 // CVEC ~€105/yr (0 for CROUS boursiers)
		p.ElitePrivateAnnualUSD = 19000
		p.FreeWaiverMaxClass = FamilyClassWorkingClass
		p.DomesticStipendWageFrac = 0.14
		p.StipendLowIncomeOnly = true
		p.BlocParityGroup = "eu_eea_ch"
		p.NonBlocLocalLangAnnualUSD = 3100
		p.NonBlocEnglishAnnualUSD = 4200
		p.BlockedAccountMonths = 12
		return p, true
	case "ESP":
		p.Regime = TuitionIncomeWaiverTier
		p.DomesticPublicAnnualUSD = 1500
		p.FacultyDiffAppliesPublic = true
		p.AdminFeeAnnualUSD = 120
		p.ElitePrivateAnnualUSD = 14000
		p.FreeWaiverMaxClass = FamilyClassExtremePoverty
		p.PartialWaiverClass = FamilyClassWorkingClass
		p.PartialWaiverPct = 0.70
		p.DomesticStipendWageFrac = 0.10
		p.StipendLowIncomeOnly = true
		p.BlocParityGroup = "eu_eea_ch"
		p.NonBlocLocalLangAnnualUSD = 4200
		p.NonBlocEnglishAnnualUSD = 5800
		p.BlockedAccountMonths = 12
		return p, true
	case "NLD":
		p.Regime = TuitionSubsidizedFee
		p.DomesticPublicAnnualUSD = 2900 // ~€2,694 statutory
		p.AdminFeeAnnualUSD = 100
		p.DomesticStipendWageFrac = 0.10
		p.StipendLowIncomeOnly = false
		p.BlocParityGroup = "eu_eea_ch"
		p.NonBlocLocalLangAnnualUSD = 13500
		p.NonBlocEnglishAnnualUSD = 15500
		p.BlockedAccountMonths = 12
		return p, true
	case "SWE":
		p.Regime = TuitionStatutoryFree
		p.AdminFeeAnnualUSD = 40
		p.DomesticStipendWageFrac = 0.11 // CSN grant
		p.StipendLowIncomeOnly = false
		p.BlocParityGroup = "eu_eea_ch"
		p.NonBlocLocalLangAnnualUSD = 13000
		p.NonBlocEnglishAnnualUSD = 14500
		p.BlockedAccountMonths = 12
		return p, true
	case "NOR":
		p.Regime = TuitionStatutoryFree
		p.AdminFeeAnnualUSD = 140
		p.DomesticStipendWageFrac = 0.08
		p.StipendLowIncomeOnly = false
		p.BlocParityGroup = "eu_eea_ch"
		p.NonBlocLocalLangAnnualUSD = 17000
		p.NonBlocEnglishAnnualUSD = 18500
		p.BlockedAccountMonths = 12
		return p, true
	case "FIN":
		p.Regime = TuitionStatutoryFree
		p.AdminFeeAnnualUSD = 110
		p.DomesticStipendWageFrac = 0.10 // Kela study grant
		p.StipendLowIncomeOnly = false
		p.BlocParityGroup = "eu_eea_ch"
		p.NonBlocLocalLangAnnualUSD = 0
		p.NonBlocEnglishAnnualUSD = 14000
		p.BlockedAccountMonths = 12
		return p, true
	case "DNK":
		p.Regime = TuitionStatutoryFree
		p.AdminFeeAnnualUSD = 0
		p.DomesticStipendWageFrac = 0.18 // SU ~18.5% annual wage
		p.StipendLowIncomeOnly = false
		p.BlocParityGroup = "eu_eea_ch"
		p.NonBlocLocalLangAnnualUSD = 12500
		p.NonBlocEnglishAnnualUSD = 13500
		p.BlockedAccountMonths = 12
		return p, true
	case "AUT":
		p.Regime = TuitionStatutoryFree
		p.AdminFeeAnnualUSD = 55 // ÖH ~€49.40/yr
		p.DomesticStipendWageFrac = 0.12
		p.StipendLowIncomeOnly = true
		p.BlocParityGroup = "eu_eea_ch"
		p.NonBlocLocalLangAnnualUSD = 1600
		p.NonBlocEnglishAnnualUSD = 1600
		p.BlockedAccountMonths = 12
		return p, true
	case "CZE":
		p.Regime = TuitionStatutoryFree
		p.AdminFeeAnnualUSD = 40
		p.ContractAnnualUSD = 3200
		p.DomesticStipendWageFrac = 0.05
		p.StipendLowIncomeOnly = true
		p.BlocParityGroup = "eu_eea_ch"
		p.NonBlocLocalLangAnnualUSD = 0 // Free Czech-taught
		p.NonBlocEnglishAnnualUSD = 8500
		p.BlockedAccountMonths = 12
		return p, true
	case "POL":
		p.Regime = TuitionStatutoryFree
		p.AdminFeeAnnualUSD = 40
		p.ContractAnnualUSD = 2800
		p.BudgetSelectivityDelta = -0.06
		p.ContractSelectivityDelta = 0.06
		p.DomesticStipendWageFrac = 0.08
		p.StipendLowIncomeOnly = true
		p.BlocParityGroup = "eu_eea_ch"
		p.NonBlocLocalLangAnnualUSD = 2200
		p.NonBlocEnglishAnnualUSD = 4500
		p.BlockedAccountMonths = 12
		return p, true
	case "CHE":
		p.Regime = TuitionSubsidizedFee
		p.DomesticPublicAnnualUSD = 1650 // ~CHF 1,460/yr
		p.AdminFeeAnnualUSD = 80
		p.ElitePrivateAnnualUSD = 36000
		p.DomesticStipendWageFrac = 0.10
		p.StipendLowIncomeOnly = true
		p.BlocParityGroup = "eu_eea_ch"
		p.NonBlocLocalLangAnnualUSD = 5000 // CHF 4,380 federal
		p.NonBlocEnglishAnnualUSD = 5000
		p.BlockedAccountMonths = 12
		return p, true

	// Anglosphere & Oceania
	case "GBR":
		p.Regime = TuitionICLDeferred
		p.DomesticPublicAnnualUSD = 12070 // £9,535/yr
		p.AdminFeeAnnualUSD = 0
		p.NonBlocLocalLangAnnualUSD = 34000
		p.NonBlocEnglishAnnualUSD = 34000
		p.BlockedAccountMonths = 12
		p.ICLThresholdWageFrac = 0.67
		p.ICLRepaymentRate = 0.09
		p.ICLWriteOffMonths = 480
		return p, true
	case "USA":
		p.Regime = TuitionHighFeeNeedAid
		p.TopTierIsPublic = false
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicAnnualUSD = 11500
		p.AdminFeeAnnualUSD = 400
		p.ContractAnnualUSD = 38000     // private nonprofit standard
		p.ElitePrivateAnnualUSD = 64000 // Tier 1 private sticker
		p.FreeWaiverMaxClass = FamilyClassExtremePoverty
		p.PartialWaiverClass = FamilyClassWorkingClass
		p.PartialWaiverPct = 0.45
		p.EliteNeedAidMaxDiscount = 0.95
		p.NonBlocLocalLangAnnualUSD = 44000
		p.NonBlocEnglishAnnualUSD = 48000
		p.BlockedAccountMonths = 12
		return p, true
	case "CAN":
		p.Regime = TuitionSubsidizedFee
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicAnnualUSD = 5400 // C$7,360
		p.AdminFeeAnnualUSD = 350
		p.FreeWaiverMaxClass = FamilyClassExtremePoverty
		p.PartialWaiverClass = FamilyClassWorkingClass
		p.PartialWaiverPct = 0.50
		p.NonBlocLocalLangAnnualUSD = 29000
		p.NonBlocEnglishAnnualUSD = 30000
		p.BlockedAccountMonths = 12
		return p, true
	case "AUS":
		p.Regime = TuitionICLDeferred
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicAnnualUSD = 6100 // CSP A$9,314 mid-band
		p.AdminFeeAnnualUSD = 220
		p.BlocParityGroup = "ttmra"
		p.NonBlocLocalLangAnnualUSD = 30000
		p.NonBlocEnglishAnnualUSD = 30000
		p.BlockedAccountMonths = 12
		p.ICLThresholdWageFrac = 0.76
		p.ICLRepaymentRate = 0.15
		p.ICLWriteOffMonths = 0
		return p, true
	case "NZL":
		p.Regime = TuitionICLDeferred
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicAnnualUSD = 5100 // NZ$8,500 avg
		p.AdminFeeAnnualUSD = 200
		p.BlocParityGroup = "ttmra"
		p.NonBlocLocalLangAnnualUSD = 24000
		p.NonBlocEnglishAnnualUSD = 24000
		p.BlockedAccountMonths = 12
		p.ICLThresholdWageFrac = 0.34
		p.ICLRepaymentRate = 0.12
		p.ICLWriteOffMonths = 0
		return p, true

	// Russia / CIS / Turkey / Asia / LatAm / Africa / MENA
	case "RUS":
		p.Regime = TuitionMeritBudgetSplit
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicAnnualUSD = 0
		p.AdminFeeAnnualUSD = 0
		p.ContractAnnualUSD = 2800
		p.BudgetSelectivityDelta = -0.12
		p.ContractSelectivityDelta = 0.08
		p.DomesticStipendWageFrac = 0.04
		p.BlocParityGroup = "eaeu"
		p.NonBlocLocalLangAnnualUSD = 3800
		p.NonBlocEnglishAnnualUSD = 5200
		return p, true
	case "TUR":
		p.Regime = TuitionStatutoryFree
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicAnnualUSD = 0
		p.AdminFeeAnnualUSD = 0
		p.ContractAnnualUSD = 9500
		p.ElitePrivateAnnualUSD = 18000
		p.BudgetSelectivityDelta = -0.12
		p.ContractSelectivityDelta = 0.08
		p.DomesticStipendWageFrac = 0.06
		p.StipendLowIncomeOnly = true
		p.NonBlocLocalLangAnnualUSD = 1800
		p.NonBlocEnglishAnnualUSD = 4500
		return p, true
	case "JPN":
		p.Regime = TuitionIncomeWaiverTier
		p.DomesticPublicAnnualUSD = 3550 // ¥535,800
		p.AdminFeeAnnualUSD = 220
		p.ContractAnnualUSD = 7800
		p.ElitePrivateAnnualUSD = 10500
		p.FreeWaiverMaxClass = FamilyClassExtremePoverty
		p.PartialWaiverClass = FamilyClassWorkingClass
		p.PartialWaiverPct = 0.66
		p.DomesticStipendWageFrac = 0.08
		p.StipendLowIncomeOnly = true
		p.NonBlocLocalLangAnnualUSD = 3800
		p.NonBlocEnglishAnnualUSD = 5500
		return p, true
	case "KOR":
		p.Regime = TuitionIncomeWaiverTier
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicAnnualUSD = 3200 // KRW 4.4M
		p.AdminFeeAnnualUSD = 150
		p.ContractAnnualUSD = 6200
		p.ElitePrivateAnnualUSD = 8800
		p.FreeWaiverMaxClass = FamilyClassWorkingClass
		p.PartialWaiverClass = FamilyClassMiddleClass
		p.PartialWaiverPct = 0.50
		p.NonBlocLocalLangAnnualUSD = 4800
		p.NonBlocEnglishAnnualUSD = 7200
		return p, true
	case "CHN":
		p.Regime = TuitionSubsidizedFee
		p.DomesticPublicAnnualUSD = 780 // RMB 5,500 capped
		p.AdminFeeAnnualUSD = 90
		p.ContractAnnualUSD = 4200
		p.FreeWaiverMaxClass = FamilyClassExtremePoverty
		p.NonBlocLocalLangAnnualUSD = 4200
		p.NonBlocEnglishAnnualUSD = 6000
		return p, true
	case "SGP":
		p.Regime = TuitionSubsidizedFee
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicAnnualUSD = 6400 // S$8,500 citizen subsidized
		p.AdminFeeAnnualUSD = 250
		p.ContractAnnualUSD = 26000
		p.FreeWaiverMaxClass = FamilyClassExtremePoverty
		p.PartialWaiverClass = FamilyClassWorkingClass
		p.PartialWaiverPct = 0.65
		p.ServiceBondMonths = 36
		p.ServiceBondDiscountPct = 0.50
		p.NonBlocLocalLangAnnualUSD = 13300
		p.NonBlocEnglishAnnualUSD = 26000
		return p, true
	case "IND":
		p.Regime = TuitionIncomeWaiverTier
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicAnnualUSD = 1200
		p.AdminFeeAnnualUSD = 60
		p.ContractAnnualUSD = 6500
		p.ElitePrivateAnnualUSD = 12000
		p.FreeWaiverMaxClass = FamilyClassExtremePoverty
		p.PartialWaiverClass = FamilyClassWorkingClass
		p.PartialWaiverPct = 0.66
		p.BudgetSelectivityDelta = -0.15
		p.ContractSelectivityDelta = 0.08
		p.NonBlocLocalLangAnnualUSD = 4000
		p.NonBlocEnglishAnnualUSD = 5500
		return p, true
	case "BRA":
		p.Regime = TuitionStatutoryFree
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicAnnualUSD = 0
		p.AdminFeeAnnualUSD = 0
		p.ContractAnnualUSD = 4500
		p.ElitePrivateAnnualUSD = 8500
		p.BudgetSelectivityDelta = -0.16 // hyper-competitive ENEM/SISU free public
		p.ContractSelectivityDelta = 0.10
		p.FreeWaiverMaxClass = FamilyClassWorkingClass // ProUni
		p.BlocParityGroup = "mercosur"
		p.NonBlocEnglishAnnualUSD = 4500
		return p, true
	case "ARG":
		p.Regime = TuitionStatutoryFree
		p.DomesticPublicAnnualUSD = 0
		p.AdminFeeAnnualUSD = 0
		p.ContractAnnualUSD = 4200
		p.ElitePrivateAnnualUSD = 8200
		p.DomesticStipendWageFrac = 0.06 // Progresar
		p.StipendLowIncomeOnly = true
		p.BlocParityGroup = "mercosur"
		p.NonBlocLocalLangAnnualUSD = 2500
		p.NonBlocEnglishAnnualUSD = 3500
		return p, true
	case "MEX":
		p.Regime = TuitionStatutoryFree
		p.TopTierIsPublic = true
		p.DomesticPublicAnnualUSD = 150
		p.AdminFeeAnnualUSD = 40
		p.ContractAnnualUSD = 8500
		p.ElitePrivateAnnualUSD = 16000
		p.BudgetSelectivityDelta = -0.14
		p.ContractSelectivityDelta = 0.08
		p.NonBlocLocalLangAnnualUSD = 1200
		p.NonBlocEnglishAnnualUSD = 2500
		return p, true
	case "CHL":
		p.Regime = TuitionIncomeWaiverTier
		p.TopTierIsPublic = false
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicAnnualUSD = 5600
		p.AdminFeeAnnualUSD = 180
		p.ElitePrivateAnnualUSD = 8500
		p.FreeWaiverMaxClass = FamilyClassWorkingClass // Gratuidad bottom 60%
		p.NonBlocLocalLangAnnualUSD = 6500
		p.NonBlocEnglishAnnualUSD = 7500
		return p, true
	case "NGA":
		p.Regime = TuitionStatutoryFree
		p.DomesticPublicAnnualUSD = 0
		p.AdminFeeAnnualUSD = 100 // federal sundry charges
		p.ContractAnnualUSD = 1600
		p.BudgetSelectivityDelta = -0.10 // JAMB UTME
		p.ContractSelectivityDelta = 0.08
		p.NonBlocLocalLangAnnualUSD = 1800
		p.NonBlocEnglishAnnualUSD = 2200
		return p, true
	case "ZAF":
		p.Regime = TuitionIncomeWaiverTier
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicAnnualUSD = 3600 // ZAR 65k
		p.AdminFeeAnnualUSD = 150
		p.ContractAnnualUSD = 5500
		p.FreeWaiverMaxClass = FamilyClassWorkingClass // NSFAS <= R350k
		p.PartialWaiverClass = FamilyClassMiddleClass
		p.PartialWaiverPct = 0.35
		p.DomesticStipendWageFrac = 0.10
		p.StipendLowIncomeOnly = true
		p.BlocParityGroup = "sadc"
		p.NonBlocLocalLangAnnualUSD = 6500
		p.NonBlocEnglishAnnualUSD = 7000
		return p, true
	case "EGY":
		p.Regime = TuitionMeritBudgetSplit
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicAnnualUSD = 0
		p.AdminFeeAnnualUSD = 60 // ~EGP 2,800 regular track
		p.ContractAnnualUSD = 1600
		p.ElitePrivateAnnualUSD = 5500
		p.BudgetSelectivityDelta = -0.10
		p.ContractSelectivityDelta = 0.08
		p.NonBlocLocalLangAnnualUSD = 4200
		p.NonBlocEnglishAnnualUSD = 5000
		return p, true
	case "ARE":
		p.Regime = TuitionCitizenStipend
		p.DomesticPublicAnnualUSD = 0
		p.AdminFeeAnnualUSD = 0
		p.ElitePrivateAnnualUSD = 24000
		p.DomesticStipendWageFrac = 0.12
		p.BlocParityGroup = "gcc"
		p.NonBlocLocalLangAnnualUSD = 15000
		p.NonBlocEnglishAnnualUSD = 18000
		return p, true
	case "SAU":
		p.Regime = TuitionCitizenStipend
		p.DomesticPublicAnnualUSD = 0
		p.AdminFeeAnnualUSD = 0
		p.ContractAnnualUSD = 16000
		p.DomesticStipendWageFrac = 0.10 // SAR 850-1000/mo
		p.BlocParityGroup = "gcc"
		p.NonBlocLocalLangAnnualUSD = 12000
		p.NonBlocEnglishAnnualUSD = 14000
		return p, true
	case "QAT":
		p.Regime = TuitionCitizenStipend
		p.DomesticPublicAnnualUSD = 0
		p.AdminFeeAnnualUSD = 0
		p.ElitePrivateAnnualUSD = 48000
		p.DomesticStipendWageFrac = 0.12
		p.BlocParityGroup = "gcc"
		p.NonBlocLocalLangAnnualUSD = 7500
		p.NonBlocEnglishAnnualUSD = 8500
		return p, true
	}
	return CountryTuitionProfile{}, false
}

var (
	sadcTuitionISO3List = []string{
		"AGO", "BWA", "COM", "COD", "SWZ", "LSO", "MDG", "MWI", "MUS", "MOZ",
		"NAM", "SYC", "ZAF", "TZA", "ZMB", "ZWE",
	}
	ltmFreeLatAmList = []string{
		"URY", "ECU", "VEN", "CUB", "CRI", "PAN", "BOL", "PRY", "NIC", "HND",
		"GTM", "SLV", "DOM", "HTI", "SUR", "COL", "PER",
	}
	menaMashreqMaghrebList = []string{
		"MAR", "DZA", "TUN", "MRT", "LBN", "JOR", "IRQ", "SYR", "YEM", "SDN",
		"LBY", "PSE", "AFG",
	}
	eastSEAsiaDerivedList = []string{
		"PHL", "PRK", "MNG", "IDN", "VNM", "THA", "MMR", "KHM", "LAO", "TLS",
	}
	cwDevelopingDerivedList = []string{
		"PAK", "BGD", "NPL", "MYS", "GHA", "KEN", "TZA", "UGA", "RWA", "ZMB",
		"ZWE", "BWA", "NAM", "MWI", "SLE", "LBR", "GMB", "SSD", "SWZ", "LSO",
		"JAM", "BLZ", "GUY", "LCA", "GRD", "ATG", "VCT", "DMA", "KNA", "PNG",
		"FJI", "SLB", "VUT", "WSM", "TON",
	}
	francoAfricanHornDerivedList = []string{
		"CIV", "CMR", "SEN", "MLI", "BFA", "NER", "TCD", "BEN", "TGO", "GIN",
		"COG", "COD", "GAB", "MDG", "BDI", "DJI", "AGO", "MOZ", "CPV", "ETH", "SOM",
	}
)

func derivedRegionalTuitionProfile(iso3 string, p CountryTuitionProfile) CountryTuitionProfile {
	switch iso3 {
	case "EST", "GRC", "ISL", "LUX", "SVK", "SVN":
		p.Regime = TuitionStatutoryFree
		p.AdminFeeWageFrac = 0.004
		p.DomesticStipendWageFrac = 0.06
		p.StipendLowIncomeOnly = true
		p.BlocParityGroup = "eu_eea_ch"
		p.NonBlocLocalLangAnnualUSD = 1200
		p.NonBlocEnglishAnnualUSD = 4500
		p.NonBlocLocalWageFrac = 0.03
		p.NonBlocEnglishWageFrac = 0.20
		p.BlockedAccountMonths = 12
		return p
	case "HUN", "ROU", "HRV", "SRB":
		p.Regime = TuitionMeritBudgetSplit
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicWageFrac = 0.18 // paid contract rate
		p.AdminFeeWageFrac = 0.006
		p.BudgetSelectivityDelta = -0.10
		p.ContractSelectivityDelta = 0.08
		p.DomesticStipendWageFrac = 0.04
		p.StipendLowIncomeOnly = true
		if iso3 != "SRB" {
			p.BlocParityGroup = "eu_eea_ch"
		}
		p.NonBlocLocalLangAnnualUSD = 3200
		p.NonBlocEnglishAnnualUSD = 5800
		p.NonBlocLocalWageFrac = 0.22
		p.NonBlocEnglishWageFrac = 0.35
		p.BlockedAccountMonths = 12
		return p
	case "ALB", "AND", "BEL", "BIH", "BGR", "GEO", "IRL", "ISR", "LIE", "LTU", "LVA", "MCO", "MDA", "MKD", "MNE", "PRT", "SMR":
		p.Regime = TuitionIncomeWaiverTier
		p.DomesticPublicWageFrac = 0.065
		p.AdminFeeWageFrac = 0.008
		p.FreeWaiverMaxClass = FamilyClassWorkingClass
		p.PartialWaiverClass = FamilyClassMiddleClass
		p.PartialWaiverPct = 0.45
		p.DomesticStipendWageFrac = 0.05
		p.StipendLowIncomeOnly = true
		if slices.Contains([]string{"BEL", "BGR", "IRL", "LIE", "LTU", "LVA", "PRT"}, iso3) {
			p.BlocParityGroup = "eu_eea_ch"
		}
		p.NonBlocLocalLangAnnualUSD = 3600
		p.NonBlocEnglishAnnualUSD = 6200
		p.NonBlocLocalWageFrac = 0.22
		p.NonBlocEnglishWageFrac = 0.38
		p.BlockedAccountMonths = 12
		return p
	case "PRI":
		p.Regime = TuitionHighFeeNeedAid
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicWageFrac = 0.10
		p.AdminFeeWageFrac = 0.01
		p.ElitePrivateAnnualUSD = 16000
		p.FreeWaiverMaxClass = FamilyClassExtremePoverty
		p.PartialWaiverClass = FamilyClassWorkingClass
		p.PartialWaiverPct = 0.65
		p.EliteNeedAidMaxDiscount = 0.85
		p.BlocParityGroup = "us_territory"
		p.NonBlocLocalLangAnnualUSD = 8500
		p.NonBlocEnglishAnnualUSD = 9500
		p.NonBlocLocalWageFrac = 0.32
		p.NonBlocEnglishWageFrac = 0.35
		return p
	case "BRN", "BTN", "CYP", "LKA", "MDV", "MLT", "MUS", "SYC", "TTO", "BHS", "BRB":
		p.Regime = TuitionStatutoryFree
		p.AdminFeeWageFrac = 0.008
		p.DomesticStipendWageFrac = 0.05
		p.StipendLowIncomeOnly = true
		if iso3 == "CYP" || iso3 == "MLT" {
			p.BlocParityGroup = "eu_eea_ch"
		}
		p.NonBlocLocalLangAnnualUSD = 4500
		p.NonBlocEnglishAnnualUSD = 5500
		p.NonBlocLocalWageFrac = 0.28
		p.NonBlocEnglishWageFrac = 0.34
		return p
	case "BLR", "UKR", "KAZ", "UZB", "KGZ", "TJK", "TKM", "AZE", "ARM":
		p.Regime = TuitionMeritBudgetSplit
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicWageFrac = 0.22 // contract rate
		p.BudgetSelectivityDelta = -0.12
		p.ContractSelectivityDelta = 0.08
		p.DomesticStipendWageFrac = 0.03
		if iso3 == "BLR" || iso3 == "KAZ" || iso3 == "KGZ" || iso3 == "ARM" {
			p.BlocParityGroup = "eaeu"
		}
		p.NonBlocLocalLangAnnualUSD = 2400
		p.NonBlocEnglishAnnualUSD = 3600
		p.NonBlocLocalWageFrac = 0.28
		p.NonBlocEnglishWageFrac = 0.42
		return p
	case "KWT", "OMN", "BHR":
		p.Regime = TuitionCitizenStipend
		p.DomesticStipendWageFrac = 0.12
		p.BlocParityGroup = "gcc"
		p.NonBlocLocalLangAnnualUSD = 8000
		p.NonBlocEnglishAnnualUSD = 9500
		p.NonBlocLocalWageFrac = 0.32
		p.NonBlocEnglishWageFrac = 0.40
		return p
	case "IRN":
		p.Regime = TuitionMeritBudgetSplit
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicWageFrac = 0.22
		p.AdminFeeWageFrac = 0.005
		p.BudgetSelectivityDelta = -0.14
		p.ContractSelectivityDelta = 0.08
		p.NonBlocLocalLangAnnualUSD = 3200
		p.NonBlocEnglishAnnualUSD = 4200
		p.NonBlocLocalWageFrac = 0.35
		p.NonBlocEnglishWageFrac = 0.45
		return p
	case "TWN", "HKG", "MAC":
		p.Regime = TuitionIncomeWaiverTier
		p.FacultyDiffAppliesPublic = true
		p.DomesticPublicWageFrac = 0.11
		p.AdminFeeWageFrac = 0.008
		p.FreeWaiverMaxClass = FamilyClassExtremePoverty
		p.PartialWaiverClass = FamilyClassWorkingClass
		p.PartialWaiverPct = 0.55
		p.NonBlocLocalLangAnnualUSD = 7500
		p.NonBlocEnglishAnnualUSD = 14500
		p.NonBlocLocalWageFrac = 0.32
		p.NonBlocEnglishWageFrac = 0.55
		return p
	}
	switch {
	case slices.Contains(ltmFreeLatAmList, iso3):
		p.Regime = TuitionStatutoryFree
		p.AdminFeeWageFrac = 0.005
		p.DomesticPublicWageFrac = 0.28
		p.BudgetSelectivityDelta = -0.10
		p.ContractSelectivityDelta = 0.08
		p.FreeWaiverMaxClass = FamilyClassWorkingClass
		if iso3 == "URY" || iso3 == "PRY" || iso3 == "BOL" {
			p.BlocParityGroup = "mercosur"
		}
		p.NonBlocLocalLangAnnualUSD = 2800
		p.NonBlocEnglishAnnualUSD = 3800
		p.NonBlocLocalWageFrac = 0.22
		p.NonBlocEnglishWageFrac = 0.35
		return p
	case slices.Contains(menaMashreqMaghrebList, iso3):
		p.Regime = TuitionStatutoryFree
		p.AdminFeeWageFrac = 0.008
		p.DomesticPublicWageFrac = 0.25
		p.BudgetSelectivityDelta = -0.10
		p.ContractSelectivityDelta = 0.08
		p.FreeWaiverMaxClass = FamilyClassWorkingClass
		p.NonBlocLocalLangAnnualUSD = 3200
		p.NonBlocEnglishAnnualUSD = 4500
		p.NonBlocLocalWageFrac = 0.28
		p.NonBlocEnglishWageFrac = 0.40
		return p
	case slices.Contains(eastSEAsiaDerivedList, iso3):
		if iso3 == "PHL" || iso3 == "PRK" {
			p.Regime = TuitionStatutoryFree
			p.AdminFeeWageFrac = 0.006
			p.DomesticPublicWageFrac = 0.26
			p.BudgetSelectivityDelta = -0.10
			p.ContractSelectivityDelta = 0.08
			p.NonBlocLocalLangAnnualUSD = 2600
			p.NonBlocEnglishAnnualUSD = 3600
			p.NonBlocLocalWageFrac = 0.30
			p.NonBlocEnglishWageFrac = 0.45
			return p
		}
		p.Regime = TuitionIncomeWaiverTier
		p.DomesticPublicWageFrac = 0.09
		p.AdminFeeWageFrac = 0.008
		p.FreeWaiverMaxClass = FamilyClassExtremePoverty
		p.PartialWaiverClass = FamilyClassWorkingClass
		p.PartialWaiverPct = 0.65
		p.NonBlocLocalLangAnnualUSD = 2800
		p.NonBlocEnglishAnnualUSD = 4200
		p.NonBlocLocalWageFrac = 0.35
		p.NonBlocEnglishWageFrac = 0.50
		return p
	case slices.Contains(cwDevelopingDerivedList, iso3):
		p.Regime = TuitionIncomeWaiverTier
		p.DomesticPublicWageFrac = 0.08
		p.AdminFeeWageFrac = 0.015
		p.FreeWaiverMaxClass = FamilyClassExtremePoverty
		p.PartialWaiverClass = FamilyClassWorkingClass
		p.PartialWaiverPct = 0.60
		if slices.Contains(sadcTuitionISO3List, iso3) {
			p.BlocParityGroup = "sadc"
		}
		p.NonBlocLocalLangAnnualUSD = 3000
		p.NonBlocEnglishAnnualUSD = 3600
		p.NonBlocLocalWageFrac = 0.45
		p.NonBlocEnglishWageFrac = 0.55
		return p
	case slices.Contains(francoAfricanHornDerivedList, iso3):
		p.Regime = TuitionIncomeWaiverTier
		p.DomesticPublicWageFrac = 0.05
		p.AdminFeeWageFrac = 0.008
		p.FreeWaiverMaxClass = FamilyClassWorkingClass
		p.PartialWaiverClass = FamilyClassMiddleClass
		p.PartialWaiverPct = 0.50
		if slices.Contains(blocCAMESList, iso3) {
			p.BlocParityGroup = "cames"
		} else if iso3 == "AGO" || iso3 == "MOZ" {
			p.BlocParityGroup = "sadc"
		}
		p.NonBlocLocalLangAnnualUSD = 1800
		p.NonBlocEnglishAnnualUSD = 2800
		p.NonBlocLocalWageFrac = 0.30
		p.NonBlocEnglishWageFrac = 0.45
		return p
	default:
		p.Regime = TuitionIncomeWaiverTier
		p.DomesticPublicWageFrac = 0.08
		p.AdminFeeWageFrac = 0.012
		p.FreeWaiverMaxClass = FamilyClassExtremePoverty
		p.PartialWaiverClass = FamilyClassWorkingClass
		p.PartialWaiverPct = 0.55
		p.NonBlocLocalLangAnnualUSD = 2500
		p.NonBlocEnglishAnnualUSD = 3500
		p.NonBlocLocalWageFrac = 0.30
		p.NonBlocEnglishWageFrac = 0.45
		return p
	}
}

func containsAnyISO(cits []string, group []string) bool {
	for _, c := range cits {
		if slices.Contains(group, c) {
			return true
		}
	}
	return false
}

// SameTuitionParity reports whether a student with citizenships cits (or permanent residence hasPR)
// qualifies for domestic/bloc tuition parity in studyISO / studyProf.
func SameTuitionParity(studyISO string, studyProf CountryTuitionProfile, cits []string, hasPR bool) bool {
	target := strings.ToUpper(strings.TrimSpace(studyISO))
	if target == "" {
		return true
	}
	normCits := make([]string, 0, len(cits))
	for _, c := range cits {
		cu := strings.ToUpper(strings.TrimSpace(c))
		if cu == "" {
			continue
		}
		if cu == target {
			return true
		}
		normCits = append(normCits, cu)
	}
	// GCC citizen-stipend regimes exclude non-citizen permanent residents.
	if hasPR && studyProf.Regime != TuitionCitizenStipend {
		return true
	}
	switch studyProf.BlocParityGroup {
	case "eu_eea_ch":
		return slices.Contains(blocEU_EEA_CHList, target) && containsAnyISO(normCits, blocEU_EEA_CHList)
	case "ttmra":
		return (target == "AUS" || target == "NZL") && (slices.Contains(normCits, "AUS") || slices.Contains(normCits, "NZL"))
	case "us_territory":
		return (target == "USA" || target == "PRI") && (slices.Contains(normCits, "USA") || slices.Contains(normCits, "PRI"))
	case "eaeu":
		return slices.Contains(blocEAEUList, target) && containsAnyISO(normCits, blocEAEUList)
	case "gcc":
		return slices.Contains(blocGCCList, target) && containsAnyISO(normCits, blocGCCList)
	case "mercosur":
		return slices.Contains(blocMercosurList, target) && containsAnyISO(normCits, blocMercosurList)
	case "sadc":
		return slices.Contains(sadcTuitionISO3List, target) && containsAnyISO(normCits, sadcTuitionISO3List)
	case "cames":
		return slices.Contains(blocCAMESList, target) && containsAnyISO(normCits, blocCAMESList)
	default:
		if (target == "GBR" || target == "IRL") && (slices.Contains(normCits, "GBR") || slices.Contains(normCits, "IRL")) {
			return true
		}
		if (target == "CHN" || target == "HKG" || target == "MAC" || target == "TWN") &&
			(slices.Contains(normCits, "CHN") || slices.Contains(normCits, "HKG") || slices.Contains(normCits, "MAC")) {
			return true
		}
		return false
	}
}

// DomesticUniOption represents one selectable institutional tier + seat track pair in [U] Modal Step 3.
type DomesticUniOption struct {
	Tier             InstitutionTier
	Seat             SeatTrack
	SelectivityDelta float64
	MinEduDelta      float64
	StipendEligible  bool
	NeedAidBlend     bool
}

// BuildDomesticUniOptions synthesizes 2 to 4 empirical domestic university tier & seat choices
// strictly bounded by the country's MaxUniTier ceiling.
func BuildDomesticUniOptions(p CountryTuitionProfile, degreeTier string) []DomesticUniOption {
	_ = degreeTier
	maxT := p.MaxUniTier
	if maxT == "" {
		maxT = UniTier3StandardRegional
	}
	pubSeat := SeatPublicStandard
	if p.Regime == TuitionStatutoryFree || p.Regime == TuitionCitizenStipend {
		pubSeat = SeatPublicFree
	}

	var opts []DomesticUniOption

	switch {
	case p.Regime == TuitionMeritBudgetSplit:
		budgetDelta := p.BudgetSelectivityDelta
		if budgetDelta == 0 {
			budgetDelta = -0.12
		}
		contractDelta := p.ContractSelectivityDelta
		if contractDelta == 0 {
			contractDelta = 0.08
		}
		switch maxT {
		case UniTier1GlobalElite, UniTier2NationalFlagship:
			topTier := UniTier2NationalFlagship
			if maxT == UniTier1GlobalElite {
				topTier = UniTier1GlobalElite
			}
			opts = append(opts,
				DomesticUniOption{Tier: topTier, Seat: SeatPublicBudget, SelectivityDelta: budgetDelta, MinEduDelta: 4, StipendEligible: true},
				DomesticUniOption{Tier: topTier, Seat: SeatContract, SelectivityDelta: contractDelta, MinEduDelta: 2},
				DomesticUniOption{Tier: UniTier3StandardRegional, Seat: SeatPublicBudget, SelectivityDelta: 0.0, MinEduDelta: 0, StipendEligible: true},
				DomesticUniOption{Tier: UniTier3StandardRegional, Seat: SeatContract, SelectivityDelta: contractDelta + 0.04, MinEduDelta: -2},
			)
		case UniTier3StandardRegional:
			opts = append(opts,
				DomesticUniOption{Tier: UniTier3StandardRegional, Seat: SeatPublicBudget, SelectivityDelta: budgetDelta, MinEduDelta: 0, StipendEligible: true},
				DomesticUniOption{Tier: UniTier3StandardRegional, Seat: SeatContract, SelectivityDelta: contractDelta, MinEduDelta: -2},
				DomesticUniOption{Tier: UniTier4OpenUnderresourced, Seat: SeatPrivateStandard, SelectivityDelta: 0.12, MinEduDelta: -6},
			)
		default:
			opts = append(opts,
				DomesticUniOption{Tier: UniTier4OpenUnderresourced, Seat: SeatPublicBudget, SelectivityDelta: budgetDelta, MinEduDelta: -4, StipendEligible: true},
				DomesticUniOption{Tier: UniTier4OpenUnderresourced, Seat: SeatContract, SelectivityDelta: contractDelta, MinEduDelta: -6},
			)
		}

	case p.Regime == TuitionHighFeeNeedAid:
		if maxT == UniTier1GlobalElite {
			opts = append(opts,
				DomesticUniOption{Tier: UniTier2NationalFlagship, Seat: SeatPublicStandard, SelectivityDelta: -0.10, MinEduDelta: 4},
				DomesticUniOption{Tier: UniTier3StandardRegional, Seat: SeatPublicStandard, SelectivityDelta: 0.0, MinEduDelta: 0},
				DomesticUniOption{Tier: UniTier1GlobalElite, Seat: SeatElitePrivate, SelectivityDelta: -0.22, MinEduDelta: 10, NeedAidBlend: true},
				DomesticUniOption{Tier: UniTier3StandardRegional, Seat: SeatPrivateStandard, SelectivityDelta: 0.06, MinEduDelta: -2},
			)
		} else {
			opts = append(opts,
				DomesticUniOption{Tier: UniTier2NationalFlagship, Seat: SeatPublicStandard, SelectivityDelta: -0.08, MinEduDelta: 4},
				DomesticUniOption{Tier: UniTier3StandardRegional, Seat: SeatPublicStandard, SelectivityDelta: 0.0, MinEduDelta: 0},
				DomesticUniOption{Tier: UniTier3StandardRegional, Seat: SeatPrivateStandard, SelectivityDelta: 0.08, MinEduDelta: -2},
			)
		}

	case p.TopTierIsPublic && p.BudgetSelectivityDelta <= -0.10 && p.ContractAnnualUSD > 0:
		// Inverted public-elite vs paid private (BRA, TUR, MEX, IND).
		topTier := maxT
		if topTier == "" {
			topTier = UniTier2NationalFlagship
		}
		stipOK := p.DomesticStipendWageFrac > 0
		opts = append(opts,
			DomesticUniOption{Tier: topTier, Seat: pubSeat, SelectivityDelta: p.BudgetSelectivityDelta, MinEduDelta: 6, StipendEligible: stipOK},
			DomesticUniOption{Tier: topTier, Seat: SeatElitePrivate, SelectivityDelta: 0.02, MinEduDelta: 2},
			DomesticUniOption{Tier: UniTier3StandardRegional, Seat: pubSeat, SelectivityDelta: 0.0, MinEduDelta: 0, StipendEligible: stipOK},
		)
		if p.HasTier4Fallback {
			opts = append(opts, DomesticUniOption{Tier: UniTier4OpenUnderresourced, Seat: SeatPrivateStandard, SelectivityDelta: 0.12, MinEduDelta: -6})
		} else {
			opts = append(opts, DomesticUniOption{Tier: UniTier3StandardRegional, Seat: SeatPrivateStandard, SelectivityDelta: 0.08, MinEduDelta: -2})
		}

	default:
		switch maxT {
		case UniTier1GlobalElite:
			t1Delta := -0.22
			if p.ISO3 == "DEU" || p.ISO3 == "FRA" || p.ISO3 == "CHE" || p.ISO3 == "CHN" || p.ISO3 == "SGP" {
				t1Delta = -0.26
			}
			opts = append(opts, DomesticUniOption{Tier: UniTier1GlobalElite, Seat: pubSeat, SelectivityDelta: t1Delta, MinEduDelta: 10, StipendEligible: true})
			if p.ElitePrivateAnnualUSD > 0 {
				opts = append(opts, DomesticUniOption{Tier: UniTier1GlobalElite, Seat: SeatElitePrivate, SelectivityDelta: -0.16, MinEduDelta: 8, NeedAidBlend: p.EliteNeedAidMaxDiscount > 0})
			}
			opts = append(opts,
				DomesticUniOption{Tier: UniTier2NationalFlagship, Seat: pubSeat, SelectivityDelta: -0.10, MinEduDelta: 4, StipendEligible: true},
				DomesticUniOption{Tier: UniTier3StandardRegional, Seat: pubSeat, SelectivityDelta: 0.0, MinEduDelta: 0, StipendEligible: true},
			)
		case UniTier2NationalFlagship:
			opts = append(opts,
				DomesticUniOption{Tier: UniTier2NationalFlagship, Seat: pubSeat, SelectivityDelta: -0.10, MinEduDelta: 4, StipendEligible: true},
			)
			if p.ElitePrivateAnnualUSD > 0 {
				opts = append(opts, DomesticUniOption{Tier: UniTier2NationalFlagship, Seat: SeatElitePrivate, SelectivityDelta: -0.02, MinEduDelta: 2})
			}
			opts = append(opts, DomesticUniOption{Tier: UniTier3StandardRegional, Seat: pubSeat, SelectivityDelta: 0.0, MinEduDelta: 0, StipendEligible: true})
			if p.HasTier4Fallback {
				opts = append(opts, DomesticUniOption{Tier: UniTier4OpenUnderresourced, Seat: SeatPrivateStandard, SelectivityDelta: 0.14, MinEduDelta: -6})
			} else if len(opts) < 3 {
				opts = append(opts, DomesticUniOption{Tier: UniTier3StandardRegional, Seat: SeatPrivateStandard, SelectivityDelta: 0.06, MinEduDelta: -2})
			}
		case UniTier3StandardRegional:
			opts = append(opts,
				DomesticUniOption{Tier: UniTier3StandardRegional, Seat: pubSeat, SelectivityDelta: 0.0, MinEduDelta: 0, StipendEligible: true},
				DomesticUniOption{Tier: UniTier3StandardRegional, Seat: SeatPrivateStandard, SelectivityDelta: 0.06, MinEduDelta: -2},
			)
			if p.HasTier4Fallback {
				opts = append(opts, DomesticUniOption{Tier: UniTier4OpenUnderresourced, Seat: pubSeat, SelectivityDelta: 0.14, MinEduDelta: -6})
			}
		default:
			opts = append(opts,
				DomesticUniOption{Tier: UniTier4OpenUnderresourced, Seat: pubSeat, SelectivityDelta: 0.06, MinEduDelta: -4, StipendEligible: true},
				DomesticUniOption{Tier: UniTier4OpenUnderresourced, Seat: SeatPrivateStandard, SelectivityDelta: 0.14, MinEduDelta: -6},
			)
		}
	}

	return opts
}

// DefaultDomesticOption picks the accessible baseline domestic public option when a payload omits tier/seat.
func DefaultDomesticOption(iso3, degreeTier string) (InstitutionTier, SeatTrack) {
	opts := BuildDomesticUniOptions(CountryTuitionProfileFor(iso3), degreeTier)
	for _, o := range opts {
		if o.Tier == UniTier3StandardRegional && (o.Seat == SeatPublicFree || o.Seat == SeatPublicStandard || o.Seat == SeatPublicBudget) {
			return o.Tier, o.Seat
		}
	}
	for _, o := range opts {
		if o.Seat == SeatPublicFree || o.Seat == SeatPublicStandard || o.Seat == SeatPublicBudget {
			return o.Tier, o.Seat
		}
	}
	if len(opts) > 0 {
		return opts[0].Tier, opts[0].Seat
	}
	return UniTier3StandardRegional, SeatPublicStandard
}

// ValidateDomesticUniOption confirms that (tier, seat) is valid for the country's quality ceiling and regime.
func ValidateDomesticUniOption(p CountryTuitionProfile, degreeTier string, tier InstitutionTier, seat SeatTrack) (DomesticUniOption, bool) {
	for _, o := range BuildDomesticUniOptions(p, degreeTier) {
		if o.Tier == tier && o.Seat == seat {
			return o, true
		}
	}
	return DomesticUniOption{}, false
}

func familyClassRank(class string) int {
	switch class {
	case FamilyClassExtremePoverty:
		return 0
	case FamilyClassWorkingClass:
		return 1
	case FamilyClassMiddleClass:
		return 2
	case FamilyClassAffluent:
		return 3
	case FamilyClassUltraWealthy:
		return 4
	default:
		return 2
	}
}

// InferClassFromNetWorthUSD maps USD net worth in minor units to the 5-tier class ladder.
func InferClassFromNetWorthUSD(nwUSD kernel.Amount) string {
	switch {
	case nwUSD < 200_000:
		return FamilyClassExtremePoverty
	case nwUSD < 1_500_000:
		return FamilyClassWorkingClass
	case nwUSD < 15_000_000:
		return FamilyClassMiddleClass
	case nwUSD < 100_000_000:
		return FamilyClassAffluent
	default:
		return FamilyClassUltraWealthy
	}
}

// EffectiveHouseholdClass enforces FAFSA/ISEE/BAföG parental-income attribution for unmarried youths <=24
// with living parents, preventing wealthy 18-year-olds from claiming extreme-poverty waivers.
func EffectiveHouseholdClass(familyClass string, actorNWUSD kernel.Amount, ageYears int, married bool, livingParents int) string {
	actorClass := InferClassFromNetWorthUSD(actorNWUSD)
	if ageYears <= 24 && !married && livingParents > 0 && familyClass != "" {
		if familyClassRank(familyClass) > familyClassRank(actorClass) {
			return familyClass
		}
	}
	return actorClass
}

// TuitionQuoteInput captures pure read-only inputs for EvaluateTuitionQuote.
type TuitionQuoteInput struct {
	Profile                   CountryTuitionProfile
	DegreeTier                string
	DurationMonths            int
	UniTier                   InstitutionTier
	Seat                      SeatTrack
	FacTuitionMult            float64
	MinorMult                 float64
	EffectiveClass            string
	Edu                       float64
	MinEdu                    float64
	MeritScholarshipPct       float64
	VoucherPct                float64
	HasSameOrHigherDegree     bool
	ScaledAnnualWageLocal     kernel.Amount
	FXRate                    float64
	Scale                     float64 // CPIIndex / RedenomFactor
	AgeYears                  int
	LifetimeStipendMonthsUsed int
	IsEmployedFullTime        bool
	IsInternational           bool
	SameBlocParity            bool
	HasLocalLangB2            bool
}

// TuitionQuote is the deterministic local-currency tuition, admin fee, waiver, and stipend projection.
type TuitionQuote struct {
	TuitionAnnualLocal   kernel.Amount
	AdminAnnualLocal     kernel.Amount
	TuitionTotalLocal    kernel.Amount
	AdminTotalLocal      kernel.Amount
	TotalLocal           kernel.Amount
	MonthlyStipendLocal  kernel.Amount
	IncomeWaiverPct      float64
	EffectiveDiscountPct float64
	FacultyDiffApplied   bool
	SecondDegreePenalty  bool
	ICLEligible          bool
	WaiverTag            string // "", "free", "isee", "crous", "gratuidad", "nsfas", "pell", "need_aid", "budget", "stipend", "voucher", "merit"
}

// EvaluateTuitionQuote computes domestic tuition + separated admin fees + income waivers + monthly stipends.
func EvaluateTuitionQuote(in TuitionQuoteInput) TuitionQuote {
	p := in.Profile
	durMo := in.DurationMonths
	if durMo < 12 {
		durMo = 24
	}
	years := float64(durMo) / 12.0
	fx := in.FXRate
	if fx <= 0 {
		fx = 1.0
	}
	scale := in.Scale
	if scale <= 0 {
		scale = 1.0
	}
	facMult := in.FacTuitionMult
	if facMult <= 0 {
		facMult = 1.0
	}
	minorMult := in.MinorMult
	if minorMult <= 0 {
		minorMult = 1.0
	}
	annualWageLocal := float64(in.ScaledAnnualWageLocal)
	if annualWageLocal <= 0 {
		annualWageLocal = 3_600_000 * fx * scale
	}

	isPhD := in.DegreeTier == DegreePhD
	isBudgetSeat := in.Seat == SeatPublicBudget
	isPublicFreeSeat := in.Seat == SeatPublicFree
	isPublicStdSeat := in.Seat == SeatPublicStandard
	isContractOrPrivate := in.Seat == SeatContract || in.Seat == SeatPrivateStandard || in.Seat == SeatElitePrivate

	secondDegree := in.HasSameOrHigherDegree && !isPhD

	const usdToMinor = 100.0

	// 1. Resolve local annual base tuition in minor units before waivers and multipliers.
	var baseAnnualLocal float64
	switch in.Seat {
	case SeatPublicFree, SeatPublicBudget:
		if secondDegree {
			// Zweitstudium / второе высшее loses free/budget subsidy.
			if p.ContractAnnualUSD > 0 {
				baseAnnualLocal = p.ContractAnnualUSD * usdToMinor * fx * scale
			} else if p.DomesticPublicWageFrac > 0 {
				baseAnnualLocal = annualWageLocal * p.DomesticPublicWageFrac
			} else {
				baseAnnualLocal = 3200 * usdToMinor * fx * scale
			}
		} else {
			baseAnnualLocal = 0
		}
	case SeatPublicStandard:
		switch {
		case p.DomesticPublicAnnualUSD > 0:
			baseAnnualLocal = p.DomesticPublicAnnualUSD * usdToMinor * fx * scale
		case p.DomesticPublicWageFrac > 0 && p.Regime != TuitionMeritBudgetSplit:
			baseAnnualLocal = annualWageLocal * p.DomesticPublicWageFrac
		}
		if secondDegree && baseAnnualLocal == 0 {
			baseAnnualLocal = 2400 * usdToMinor * fx * scale
		}
	case SeatContract:
		if p.ContractAnnualUSD > 0 {
			baseAnnualLocal = p.ContractAnnualUSD * usdToMinor * fx * scale
		} else if p.DomesticPublicWageFrac > 0 {
			baseAnnualLocal = annualWageLocal * p.DomesticPublicWageFrac
		} else {
			baseAnnualLocal = annualWageLocal * 0.24
		}
	case SeatPrivateStandard:
		switch {
		case p.ContractAnnualUSD > 0:
			baseAnnualLocal = p.ContractAnnualUSD * usdToMinor * fx * scale
		case p.DomesticPublicAnnualUSD > 0:
			baseAnnualLocal = p.DomesticPublicAnnualUSD * 1.9 * usdToMinor * fx * scale
		default:
			baseAnnualLocal = annualWageLocal * 0.35
		}
	case SeatElitePrivate:
		switch {
		case p.ElitePrivateAnnualUSD > 0:
			baseAnnualLocal = p.ElitePrivateAnnualUSD * usdToMinor * fx * scale
		case p.ContractAnnualUSD > 0:
			baseAnnualLocal = p.ContractAnnualUSD * 1.8 * usdToMinor * fx * scale
		default:
			baseAnnualLocal = annualWageLocal * 0.55
		}
	}

	// Vocational programs cost less (~45%) than 4-year university tuition where fee-bearing.
	if in.DegreeTier == DegreeVocational && baseAnnualLocal > 0 {
		baseAnnualLocal *= 0.45
	}
	// Tier-3 public is ~80% of Tier-2 flagship fee in fee-bearing systems; Tier-4 is ~65%.
	if baseAnnualLocal > 0 && (isPublicStdSeat || isContractOrPrivate) {
		switch in.UniTier {
		case UniTier1GlobalElite:
			// Full baseline tier rate.
		case UniTier4OpenUnderresourced:
			baseAnnualLocal *= 0.65
		case UniTier3StandardRegional:
			if isPublicStdSeat {
				baseAnnualLocal *= 0.78
			}
		case UniTier2NationalFlagship:
			if in.Seat == SeatContract && p.Regime == TuitionMeritBudgetSplit {
				baseAnnualLocal *= 1.45
			}
		}
	}

	// Funded public PhDs waive domestic tuition completely.
	if isPhD && (isPublicFreeSeat || isBudgetSeat || isPublicStdSeat) && !in.HasSameOrHigherDegree {
		baseAnnualLocal = 0
	}

	// Non-bloc international students pay host foreign rates (preventing Nordics/EU free-riding while preserving funded PhDs & DEU/FIN/CZE local-lang rules).
	nonBlocIntl := in.IsInternational && !in.SameBlocParity
	if nonBlocIntl && !(isPhD && !secondDegree && !isContractOrPrivate) {
		var intlAnnual float64
		switch {
		case in.HasLocalLangB2 && p.NonBlocLocalLangAnnualUSD > 0:
			intlAnnual = p.NonBlocLocalLangAnnualUSD * usdToMinor * fx * scale
		case in.HasLocalLangB2 && p.NonBlocLocalWageFrac > 0:
			intlAnnual = annualWageLocal * p.NonBlocLocalWageFrac
		case in.HasLocalLangB2:
			if p.NonBlocEnglishAnnualUSD == 0 && p.NonBlocEnglishWageFrac == 0 {
				intlAnnual = baseAnnualLocal
			} else {
				intlAnnual = 0
			}
		case p.NonBlocEnglishAnnualUSD > 0:
			intlAnnual = p.NonBlocEnglishAnnualUSD * usdToMinor * fx * scale
		case p.NonBlocEnglishWageFrac > 0:
			intlAnnual = annualWageLocal * p.NonBlocEnglishWageFrac
		default:
			intlAnnual = math.Max(baseAnnualLocal, annualWageLocal*0.25)
		}
		if isContractOrPrivate {
			if intlAnnual > baseAnnualLocal {
				baseAnnualLocal = intlAnnual
			}
		} else {
			baseAnnualLocal = intlAnnual
		}
	}

	// Faculty tuition multiplier applies ONLY when tuition > 0 AND (public diff applies OR non-public seat).
	effFacMult := 1.0
	facApplied := false
	if baseAnnualLocal > 0 && (p.FacultyDiffAppliesPublic || isContractOrPrivate) {
		effFacMult = facMult
		if effFacMult > 1.01 || effFacMult < 0.99 {
			facApplied = true
		}
	}

	// 2. Income-tested waivers and need-based institutional aid.
	effClass := in.EffectiveClass
	if effClass == "" {
		effClass = FamilyClassMiddleClass
	}
	clsRank := familyClassRank(effClass)

	var incomeWaiver float64
	var waiverTag string

	if !secondDegree && !nonBlocIntl && baseAnnualLocal > 0 {
		switch {
		case in.Seat == SeatElitePrivate && p.EliteNeedAidMaxDiscount > 0:
			if clsRank == 0 {
				incomeWaiver = p.EliteNeedAidMaxDiscount
				waiverTag = "need_aid"
			} else if clsRank == 1 {
				incomeWaiver = math.Min(0.80, p.EliteNeedAidMaxDiscount)
				waiverTag = "need_aid"
			} else if clsRank == 2 && in.Edu >= in.MinEdu+8 {
				incomeWaiver = 0.45
				waiverTag = "need_aid"
			}
		case p.Regime == TuitionHighFeeNeedAid && isPublicStdSeat:
			// Pell Grant coverage on US public tracks.
			switch clsRank {
			case 0:
				if in.DegreeTier == DegreeVocational {
					incomeWaiver = 1.0
				} else {
					incomeWaiver = 0.75
				}
				waiverTag = "pell"
			case 1:
				if in.DegreeTier == DegreeVocational {
					incomeWaiver = 0.65
				} else {
					incomeWaiver = 0.45
				}
				waiverTag = "pell"
			}
		case isPublicStdSeat || isPublicFreeSeat || isBudgetSeat || (p.ISO3 == "BRA" && p.FreeWaiverMaxClass != "" && clsRank <= familyClassRank(p.FreeWaiverMaxClass)):
			if p.FreeWaiverMaxClass != "" && clsRank <= familyClassRank(p.FreeWaiverMaxClass) {
				incomeWaiver = 1.0
				waiverTag = waiverTagForISO3(p.ISO3)
			} else if p.PartialWaiverClass != "" && clsRank <= familyClassRank(p.PartialWaiverClass) && p.PartialWaiverPct > 0 {
				incomeWaiver = p.PartialWaiverPct
				waiverTag = waiverTagForISO3(p.ISO3)
			}
		}
	}

	meritDisc := math.Max(in.MeritScholarshipPct, in.VoucherPct)
	if meritDisc > 1.0 {
		meritDisc = 1.0
	}
	totalDisc := incomeWaiver
	if meritDisc > 0 {
		hi := math.Max(incomeWaiver, meritDisc)
		lo := math.Min(incomeWaiver, meritDisc)
		totalDisc = math.Min(1.0, hi+0.25*lo)
		if meritDisc >= incomeWaiver {
			if in.VoucherPct >= meritDisc && in.VoucherPct > 0 {
				waiverTag = "voucher"
			} else {
				waiverTag = "merit"
			}
		}
	}

	// 3. Separated Fixed Admin Fee (Semesterbeitrag / DSU / CVEC / ÖH).
	// Never scaled by faculty or minor multiplier!
	var adminAnnualLocal float64
	switch {
	case p.AdminFeeAnnualUSD > 0:
		adminAnnualLocal = p.AdminFeeAnnualUSD * usdToMinor * fx * scale
	case p.AdminFeeWageFrac > 0:
		adminAnnualLocal = annualWageLocal * p.AdminFeeWageFrac
	}
	if in.Seat == SeatContract || in.Seat == SeatPrivateStandard || in.Seat == SeatElitePrivate {
		// Private/contract sticker already includes institutional fees.
		if p.AdminFeeAnnualUSD == 0 {
			adminAnnualLocal = 0
		}
	}
	fullGrantExempt := meritDisc >= 1.0 || (p.ISO3 == "FRA" && incomeWaiver >= 1.0) || (isPhD && !isContractOrPrivate && !secondDegree)
	if fullGrantExempt {
		adminAnnualLocal = 0
	}

	tuitionAnnualAmt := kernel.Amount(math.Round(math.Max(0, baseAnnualLocal*effFacMult*minorMult*(1.0-totalDisc))))
	adminAnnualAmt := kernel.Amount(math.Round(math.Max(0, adminAnnualLocal)))
	tuitionTotalAmt := kernel.Amount(math.Round(float64(tuitionAnnualAmt) * years))
	adminTotalAmt := kernel.Amount(math.Round(float64(adminAnnualAmt) * years))
	totalAmt := tuitionTotalAmt + adminTotalAmt

	// 4. Domestic Monthly State Stipend (DNK SU, DEU BAföG, GCC, RUS Budget, etc.).
	var stipendMonthly kernel.Amount
	if !secondDegree && !nonBlocIntl && p.DomesticStipendWageFrac > 0 && !isContractOrPrivate &&
		!in.IsEmployedFullTime && in.LifetimeStipendMonthsUsed < 72 && (isPhD || in.AgeYears <= 30) {
		stipEligible := true
		if p.StipendLowIncomeOnly && clsRank > familyClassRank(FamilyClassWorkingClass) {
			stipEligible = false
		}
		if p.Regime == TuitionCitizenStipend || isBudgetSeat || isPublicFreeSeat || isPublicStdSeat {
			if stipEligible {
				sFrac := p.DomesticStipendWageFrac
				if isBudgetSeat && in.UniTier == UniTier3StandardRegional {
					sFrac *= 0.65
				}
				stipendMonthly = kernel.Amount(math.Round(annualWageLocal / 12.0 * sFrac))
			}
		}
	}
	// Salaried public doctoral research stipends.
	if isPhD && !secondDegree && !isContractOrPrivate && !in.IsEmployedFullTime && in.LifetimeStipendMonthsUsed < 72 && stipendMonthly == 0 {
		if in.UniTier == UniTier1GlobalElite || in.UniTier == UniTier2NationalFlagship {
			stipendMonthly = kernel.Amount(math.Round(annualWageLocal / 12.0 * 0.42))
		}
	}

	iclOK := p.Regime == TuitionICLDeferred && !isContractOrPrivate && totalAmt > 0 && !nonBlocIntl

	if waiverTag == "" && tuitionTotalAmt == 0 {
		switch {
		case isBudgetSeat:
			waiverTag = "budget"
		case p.Regime == TuitionCitizenStipend:
			waiverTag = "stipend"
		case isPublicFreeSeat:
			waiverTag = "free"
		}
	}

	return TuitionQuote{
		TuitionAnnualLocal:   tuitionAnnualAmt,
		AdminAnnualLocal:     adminAnnualAmt,
		TuitionTotalLocal:    tuitionTotalAmt,
		AdminTotalLocal:      adminTotalAmt,
		TotalLocal:           totalAmt,
		MonthlyStipendLocal:  stipendMonthly,
		IncomeWaiverPct:      incomeWaiver,
		EffectiveDiscountPct: totalDisc,
		FacultyDiffApplied:   facApplied,
		SecondDegreePenalty:  secondDegree,
		ICLEligible:          iclOK,
		WaiverTag:            waiverTag,
	}
}

func waiverTagForISO3(iso3 string) string {
	switch iso3 {
	case "ITA":
		return "isee"
	case "FRA":
		return "crous"
	case "CHL":
		return "gratuidad"
	case "ZAF":
		return "nsfas"
	default:
		return "need_aid"
	}
}

// --- Institutional Prestige & Career/Research Differentiation Helpers ---

// NormalizeInstitutionTier returns a valid InstitutionTier, defaulting legacy empty values to Tier 3.
func NormalizeInstitutionTier(tier InstitutionTier) InstitutionTier {
	switch tier {
	case UniTier1GlobalElite, UniTier2NationalFlagship, UniTier3StandardRegional, UniTier4OpenUnderresourced:
		return tier
	default:
		return UniTier3StandardRegional
	}
}

func institutionTierRank(tier InstitutionTier) int {
	switch NormalizeInstitutionTier(tier) {
	case UniTier1GlobalElite:
		return 4
	case UniTier2NationalFlagship:
		return 3
	case UniTier3StandardRegional:
		return 2
	case UniTier4OpenUnderresourced:
		return 1
	default:
		return 2
	}
}

// InstitutionQualityFor resolves the deterministic 0..100 institution quality band score.
func InstitutionQualityFor(tier InstitutionTier, p CountryTuitionProfile) int {
	var q int
	switch NormalizeInstitutionTier(tier) {
	case UniTier1GlobalElite:
		q = 96
	case UniTier2NationalFlagship:
		q = 82
	case UniTier3StandardRegional:
		q = 60
	case UniTier4OpenUnderresourced:
		q = 38
	default:
		q = 60
	}
	if p.UniQualityCeiling > 0 && q > p.UniQualityCeiling {
		q = p.UniQualityCeiling
	}
	return q
}

// HighestEarnedUniTier returns the highest InstitutionTier across earned degrees ("" if none earned).
func HighestEarnedUniTier(earned []EarnedDegree) InstitutionTier {
	if len(earned) == 0 {
		return ""
	}
	best := NormalizeInstitutionTier(earned[0].InstitutionTier)
	bestRank := institutionTierRank(best)
	for _, d := range earned[1:] {
		norm := NormalizeInstitutionTier(d.InstitutionTier)
		if r := institutionTierRank(norm); r > bestRank {
			best = norm
			bestRank = r
		}
	}
	return best
}

// UniTierEduGainMult scales monthly degree Education gain by institutional quality (subject to soft-cap).
func UniTierEduGainMult(tier InstitutionTier) float64 {
	switch NormalizeInstitutionTier(tier) {
	case UniTier1GlobalElite:
		return 1.25
	case UniTier2NationalFlagship:
		return 1.12
	case UniTier3StandardRegional:
		return 1.00
	case UniTier4OpenUnderresourced:
		return 0.75
	default:
		return 1.00
	}
}

// UniTierGradBonuses returns the graduation Education multiplier and additive Reputation delta.
func UniTierGradBonuses(tier InstitutionTier) (eduMult float64, repDelta float64) {
	switch NormalizeInstitutionTier(tier) {
	case UniTier1GlobalElite:
		return 1.20, 6.0
	case UniTier2NationalFlagship:
		return 1.10, 3.0
	case UniTier3StandardRegional:
		return 1.00, 0.0
	case UniTier4OpenUnderresourced:
		return 0.80, -2.0
	default:
		return 1.00, 0.0
	}
}

// UniTierHiringDelta returns interview & hiring odds shift based on highest earned university tier.
func UniTierHiringDelta(earned []EarnedDegree, rung int) float64 {
	best := HighestEarnedUniTier(earned)
	if best == "" {
		return 0.0
	}
	switch best {
	case UniTier1GlobalElite:
		if rung == 2 || rung == 3 {
			return 0.12
		}
		return 0.10
	case UniTier2NationalFlagship:
		return 0.05
	case UniTier3StandardRegional:
		return 0.0
	case UniTier4OpenUnderresourced:
		return -0.02
	default:
		return 0.0
	}
}

// UniTierHiringDeltaForWorkISO adds cross-border employer signaling for workISO3 per §3.3.
func UniTierHiringDeltaForWorkISO(earned []EarnedDegree, rung int, workISO3 string) float64 {
	base := UniTierHiringDelta(earned, rung)
	if workISO3 == "" || len(earned) == 0 {
		return base
	}
	work := strings.ToUpper(strings.TrimSpace(workISO3))
	bestTier := UniTier4OpenUnderresourced
	bestRank := -1
	bestISO := ""
	hasHostPostgrad := false
	for _, d := range earned {
		dISO := strings.ToUpper(strings.TrimSpace(d.CountryISO3))
		if dISO == work && (d.Tier == DegreeMasters || d.Tier == DegreeMBA || d.Tier == DegreeProfessional || d.Tier == DegreePhD) {
			hasHostPostgrad = true
		}
		t := NormalizeInstitutionTier(d.InstitutionTier)
		r := institutionTierRank(t)
		if r > bestRank || (r == bestRank && dISO == work) {
			bestRank = r
			bestTier = t
			bestISO = dISO
		}
	}
	if bestRank < 0 || bestISO == "" || bestISO == work || hasHostPostgrad {
		return base
	}
	sameBloc, _ := SharesMobilityBloc([]string{bestISO}, work)
	sameFam := CountryEducationRegion(bestISO) != EduRegionGlobal && CountryEducationRegion(bestISO) == CountryEducationRegion(work)
	switch bestTier {
	case UniTier1GlobalElite:
		return base
	case UniTier2NationalFlagship:
		if sameBloc || sameFam {
			return base + 0.02
		}
		return base - 0.02
	case UniTier3StandardRegional:
		if sameBloc || sameFam {
			return base
		}
		return base - 0.04
	case UniTier4OpenUnderresourced:
		if sameBloc || sameFam {
			return base - 0.04
		}
		return base - 0.08
	default:
		return base
	}
}

// UniTierStartingSalaryMult returns early-career salary multiplier (Rung 1-3) decaying linearly to 1.00 at 60m TrackMonths.
func UniTierStartingSalaryMult(earned []EarnedDegree, rung, trackMonths int) float64 {
	best := HighestEarnedUniTier(earned)
	if best == "" || rung < 1 || rung > 3 || trackMonths >= 60 {
		return 1.0
	}
	var base float64
	switch best {
	case UniTier1GlobalElite:
		base = 1.12
	case UniTier2NationalFlagship:
		base = 1.05
	case UniTier3StandardRegional:
		base = 1.00
	case UniTier4OpenUnderresourced:
		base = 0.94
	default:
		base = 1.00
	}
	if trackMonths <= 0 {
		return base
	}
	decay := 1.0 - float64(trackMonths)/60.0
	return 1.0 + (base-1.0)*decay
}

// UniTierPromotionDelta returns the annual promotion probability shift for university pedigree.
func UniTierPromotionDelta(earned []EarnedDegree) float64 {
	switch HighestEarnedUniTier(earned) {
	case UniTier1GlobalElite:
		return 0.06
	case UniTier2NationalFlagship:
		return 0.03
	case UniTier3StandardRegional, UniTier4OpenUnderresourced:
		return 0.0
	default:
		return 0.0
	}
}

// UniTierResearchDelta returns academic paper / spinout / PhD admission probability shift.
func UniTierResearchDelta(earned []EarnedDegree, enrolledTier InstitutionTier) float64 {
	best := HighestEarnedUniTier(earned)
	if enrolledTier != "" {
		normEnr := NormalizeInstitutionTier(enrolledTier)
		if best == "" || institutionTierRank(normEnr) > institutionTierRank(best) {
			best = normEnr
		}
	}
	switch best {
	case UniTier1GlobalElite:
		return 0.10
	case UniTier2NationalFlagship:
		return 0.05
	case UniTier3StandardRegional:
		return 0.0
	case UniTier4OpenUnderresourced:
		return -0.06
	default:
		return 0.0
	}
}

func iscedDegreeRank(tier string) int {
	switch tier {
	case DegreeVocational:
		return 1
	case DegreeBachelors:
		return 2
	case DegreeMasters, DegreeMBA, DegreeProfessional:
		return 3
	case DegreePhD:
		return 4
	default:
		return 0
	}
}

// HasSameOrHigherEarnedDegree enforces the first-degree statutory free tuition rule per ISCED level.
func HasSameOrHigherEarnedDegree(earned []EarnedDegree, legacy []string, degreeTier string) bool {
	reqRank := iscedDegreeRank(degreeTier)
	if reqRank == 0 {
		return false
	}
	for _, d := range EffectiveEarnedDegrees(earned, legacy) {
		if iscedDegreeRank(d.Tier) >= reqRank {
			return true
		}
	}
	return false
}
