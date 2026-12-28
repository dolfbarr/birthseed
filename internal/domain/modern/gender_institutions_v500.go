package modern

import (
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Statutory female education ban levels (ADR-0008 §4.1).
const (
	FemaleEduBanNone          = "none"
	FemaleEduBanSecondaryPlus = "secondary_plus"
)

// Empirical gender-experience regime clusters from 03_country_gender_186_matrix.md.
const (
	GenderClusterC1 = "C1" // Nordic & High-Parity Welfare
	GenderClusterC2 = "C2" // Western OECD & Coordinated Liberal
	GenderClusterC3 = "C3" // Post-Soviet & Eastern European Transition
	GenderClusterC4 = "C4" // High-Income East Asian Meritocratic-Patriarchal
	GenderClusterC5 = "C5" // Latin American, Caribbean & Pacific Dual-Violence
	GenderClusterC6 = "C6" // MENA / Gulf Personal-Status & Guardianship Spectrum
	GenderClusterC7 = "C7" // South & Southeast Asian Patrilocal / Transitional
	GenderClusterC8 = "C8" // Sub-Saharan Dual-Law, Sahelian & Customary Spectrum
)

// GenderInstitutionProfile captures empirical country-level gender laws and institutional norms
// grounded in World Bank WBL (8-indicator composite), OECD SIGI, UNDP GII, and ILOSTAT EAR_* wage gaps.
type GenderInstitutionProfile struct {
	ISO3                     string  `json:"iso3"`
	Cluster                  string  `json:"cluster"`
	WBLScore                 float64 `json:"wbl_score"`                  // [0..100] arithmetic mean of 8 WBL indicators
	WBLMobility              float64 `json:"wbl_mobility"`               // [0..100]
	WBLWorkplace             float64 `json:"wbl_workplace"`              // [0..100]
	WBLPay                   float64 `json:"wbl_pay"`                    // [0..100]
	WBLMarriage              float64 `json:"wbl_marriage"`               // [0..100]
	WBLParenthood            float64 `json:"wbl_parenthood"`             // [0..100]
	WBLEntrepreneurship      float64 `json:"wbl_entrepreneurship"`       // [0..100]
	WBLAssets                float64 `json:"wbl_assets"`                 // [0..100]
	WBLPension               float64 `json:"wbl_pension"`                // [0..100]
	SIGIScore                float64 `json:"sigi_score"`                 // [0..100] higher = stronger discriminatory norms
	GIIScore                 float64 `json:"gii_score"`                  // [0..1] higher = greater gender inequality
	GenderWageGapPct         float64 `json:"gender_wage_gap_pct"`        // [0..60] ILOSTAT/OECD full-time unadjusted %
	FemaleEduBanLevel        string  `json:"female_edu_ban_level"`       // "none" | "secondary_plus"
	MaleGuardianshipRequired bool    `json:"male_guardianship_required"` // statutory male guardianship gate
	PublicDressLaw           bool    `json:"public_dress_law"`           // mandatory public dress/modesty policing
	FaraidActive             bool    `json:"faraid_active"`              // statutory 2:1 male:female Fara'id inheritance
}

type genderClusterSpec struct {
	wblMob, wblWork, wblPay, wblMar float64
	wblPar, wblEnt, wblAss, wblPen  float64
	sigi                            float64
	gii                             float64
	wageGapPct                      float64
}

var genderClusterBaselines = map[string]genderClusterSpec{
	GenderClusterC1: {
		wblMob: 100, wblWork: 100, wblPay: 100, wblMar: 100,
		wblPar: 98, wblEnt: 100, wblAss: 100, wblPen: 98,
		sigi: 12.0, gii: 0.04, wageGapPct: 6.5,
	},
	GenderClusterC2: {
		wblMob: 100, wblWork: 98, wblPay: 94, wblMar: 98,
		wblPar: 84, wblEnt: 98, wblAss: 98, wblPen: 94,
		sigi: 17.5, gii: 0.09, wageGapPct: 13.5,
	},
	GenderClusterC3: {
		wblMob: 96, wblWork: 86, wblPay: 78, wblMar: 94,
		wblPar: 82, wblEnt: 94, wblAss: 96, wblPen: 76,
		sigi: 26.0, gii: 0.16, wageGapPct: 16.0,
	},
	GenderClusterC4: {
		wblMob: 98, wblWork: 88, wblPay: 76, wblMar: 90,
		wblPar: 78, wblEnt: 92, wblAss: 94, wblPen: 84,
		sigi: 28.0, gii: 0.10, wageGapPct: 21.0,
	},
	GenderClusterC5: {
		wblMob: 94, wblWork: 86, wblPay: 80, wblMar: 88,
		wblPar: 72, wblEnt: 88, wblAss: 90, wblPen: 84,
		sigi: 28.5, gii: 0.34, wageGapPct: 15.0,
	},
	GenderClusterC6: {
		wblMob: 54, wblWork: 60, wblPay: 58, wblMar: 38,
		wblPar: 48, wblEnt: 72, wblAss: 42, wblPen: 62,
		sigi: 48.0, gii: 0.36, wageGapPct: 19.0,
	},
	GenderClusterC7: {
		wblMob: 84, wblWork: 74, wblPay: 68, wblMar: 74,
		wblPar: 58, wblEnt: 80, wblAss: 68, wblPen: 72,
		sigi: 41.0, gii: 0.42, wageGapPct: 20.5,
	},
	GenderClusterC8: {
		wblMob: 82, wblWork: 78, wblPay: 70, wblMar: 68,
		wblPar: 54, wblEnt: 80, wblAss: 72, wblPen: 76,
		sigi: 45.0, gii: 0.54, wageGapPct: 21.0,
	},
}

// Complete 186-country mapping to empirical gender regime clusters (03_country_gender_186_matrix.md).
var genderClusterByISO3 = buildISOGroupMap(map[string][]string{
	GenderClusterC1: {
		"DNK", "FIN", "ISL", "NOR", "SWE",
	},
	GenderClusterC2: {
		"AND", "AUS", "AUT", "BEL", "CAN", "CHE", "CYP", "DEU",
		"ESP", "FRA", "GBR", "GRC", "IRL", "ITA", "LIE", "LUX",
		"MCO", "MLT", "NLD", "NZL", "PRT", "SMR", "USA",
	},
	GenderClusterC3: {
		"ALB", "ARM", "AZE", "BGR", "BIH", "BLR", "CZE", "EST",
		"GEO", "HRV", "HUN", "KAZ", "KGZ", "LTU", "LVA", "MDA",
		"MKD", "MNE", "MNG", "POL", "ROU", "RUS", "SRB", "SVK",
		"SVN", "TJK", "TKM", "UKR", "UZB",
	},
	GenderClusterC4: {
		"CHN", "HKG", "JPN", "KOR", "MAC", "PRK", "SGP", "TWN",
	},
	GenderClusterC5: {
		"ARG", "ATG", "BHS", "BLZ", "BOL", "BRA", "BRB", "CHL",
		"COL", "CRI", "CUB", "DMA", "DOM", "ECU", "FJI", "GRD",
		"GTM", "GUY", "HND", "HTI", "JAM", "KNA", "LCA", "MEX",
		"NIC", "PAN", "PER", "PNG", "PRI", "PRY", "SLB", "SLV",
		"SUR", "TON", "TTO", "URY", "VCT", "VEN", "VUT", "WSM",
	},
	GenderClusterC6: {
		"ARE", "BHR", "DZA", "EGY", "IRN", "IRQ", "ISR", "JOR",
		"KWT", "LBN", "LBY", "MAR", "MRT", "OMN", "PSE", "QAT",
		"SAU", "SDN", "SYR", "TUN", "TUR", "YEM",
	},
	GenderClusterC7: {
		"AFG", "BGD", "BRN", "BTN", "IDN", "IND", "KHM", "LAO",
		"LKA", "MDV", "MMR", "MYS", "NPL", "PAK", "PHL", "THA",
		"TLS", "VNM",
	},
	GenderClusterC8: {
		"AGO", "BDI", "BEN", "BFA", "BWA", "CIV", "CMR", "COD",
		"COG", "CPV", "DJI", "ETH", "GAB", "GHA", "GIN", "GMB",
		"KEN", "LBR", "LSO", "MDG", "MLI", "MOZ", "MUS", "MWI",
		"NAM", "NER", "NGA", "RWA", "SEN", "SLE", "SOM", "SSD",
		"SWZ", "SYC", "TCD", "TGO", "TZA", "UGA", "ZAF", "ZMB",
		"ZWE",
	},
})

// Empirical 2026 baseline country overrides grounded in WB WBL 2024, OECD SIGI, UNDP GII, and ILOSTAT EAR_*.
var genderCountryOverrides2026 = map[string]GenderInstitutionProfile{
	"AFG": {
		ISO3: "AFG", Cluster: GenderClusterC7,
		WBLMobility: 10, WBLWorkplace: 5, WBLPay: 15, WBLMarriage: 15,
		WBLParenthood: 10, WBLEntrepreneurship: 25, WBLAssets: 25, WBLPension: 20,
		SIGIScore: 82.0, GIIScore: 0.72, GenderWageGapPct: 45.0,
		FemaleEduBanLevel: FemaleEduBanSecondaryPlus, MaleGuardianshipRequired: true,
		PublicDressLaw: true, FaraidActive: true,
	},
	"IRN": {
		ISO3: "IRN", Cluster: GenderClusterC6,
		WBLMobility: 25, WBLWorkplace: 25, WBLPay: 25, WBLMarriage: 20,
		WBLParenthood: 40, WBLEntrepreneurship: 50, WBLAssets: 20, WBLPension: 25,
		SIGIScore: 64.0, GIIScore: 0.48, GenderWageGapPct: 28.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: true,
		PublicDressLaw: true, FaraidActive: true,
	},
	"SAU": {
		ISO3: "SAU", Cluster: GenderClusterC6,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 100, WBLMarriage: 40,
		WBLParenthood: 40, WBLEntrepreneurship: 100, WBLAssets: 40, WBLPension: 50,
		SIGIScore: 49.0, GIIScore: 0.25, GenderWageGapPct: 18.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: true,
		PublicDressLaw: false, FaraidActive: true,
	},
	"YEM": {
		ISO3: "YEM", Cluster: GenderClusterC6,
		WBLMobility: 25, WBLWorkplace: 25, WBLPay: 25, WBLMarriage: 20,
		WBLParenthood: 20, WBLEntrepreneurship: 50, WBLAssets: 25, WBLPension: 25,
		SIGIScore: 74.0, GIIScore: 0.82, GenderWageGapPct: 38.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: true,
		PublicDressLaw: true, FaraidActive: true,
	},
	"QAT": {
		ISO3: "QAT", Cluster: GenderClusterC6,
		WBLMobility: 25, WBLWorkplace: 25, WBLPay: 25, WBLMarriage: 20,
		WBLParenthood: 20, WBLEntrepreneurship: 50, WBLAssets: 20, WBLPension: 25,
		SIGIScore: 56.0, GIIScore: 0.22, GenderWageGapPct: 17.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: true,
		PublicDressLaw: false, FaraidActive: true,
	},
	"KWT": {
		ISO3: "KWT", Cluster: GenderClusterC6,
		WBLMobility: 50, WBLWorkplace: 25, WBLPay: 25, WBLMarriage: 20,
		WBLParenthood: 20, WBLEntrepreneurship: 50, WBLAssets: 25, WBLPension: 50,
		SIGIScore: 54.0, GIIScore: 0.21, GenderWageGapPct: 16.5,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: true,
		PublicDressLaw: false, FaraidActive: true,
	},
	"OMN": {
		ISO3: "OMN", Cluster: GenderClusterC6,
		WBLMobility: 75, WBLWorkplace: 50, WBLPay: 50, WBLMarriage: 20,
		WBLParenthood: 40, WBLEntrepreneurship: 75, WBLAssets: 35, WBLPension: 25,
		SIGIScore: 50.0, GIIScore: 0.29, GenderWageGapPct: 19.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: true,
		PublicDressLaw: false, FaraidActive: true,
	},
	"ARE": {
		ISO3: "ARE", Cluster: GenderClusterC6,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 100, WBLMarriage: 60,
		WBLParenthood: 60, WBLEntrepreneurship: 100, WBLAssets: 40, WBLPension: 100,
		SIGIScore: 38.0, GIIScore: 0.05, GenderWageGapPct: 14.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: true,
	},
	"EGY": {
		ISO3: "EGY", Cluster: GenderClusterC6,
		WBLMobility: 50, WBLWorkplace: 50, WBLPay: 50, WBLMarriage: 20,
		WBLParenthood: 40, WBLEntrepreneurship: 75, WBLAssets: 40, WBLPension: 75,
		SIGIScore: 55.0, GIIScore: 0.44, GenderWageGapPct: 22.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: true,
	},
	"SDN": {
		ISO3: "SDN", Cluster: GenderClusterC6,
		WBLMobility: 25, WBLWorkplace: 25, WBLPay: 25, WBLMarriage: 20,
		WBLParenthood: 20, WBLEntrepreneurship: 50, WBLAssets: 40, WBLPension: 55,
		SIGIScore: 62.0, GIIScore: 0.56, GenderWageGapPct: 26.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: true,
		PublicDressLaw: false, FaraidActive: true,
	},
	"TUN": {
		ISO3: "TUN", Cluster: GenderClusterC6,
		WBLMobility: 100, WBLWorkplace: 75, WBLPay: 75, WBLMarriage: 60,
		WBLParenthood: 40, WBLEntrepreneurship: 75, WBLAssets: 40, WBLPension: 95,
		SIGIScore: 36.0, GIIScore: 0.26, GenderWageGapPct: 15.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: true,
	},
	"TUR": {
		ISO3: "TUR", Cluster: GenderClusterC6,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 75, WBLMarriage: 80,
		WBLParenthood: 80, WBLEntrepreneurship: 75, WBLAssets: 100, WBLPension: 50,
		SIGIScore: 28.0, GIIScore: 0.26, GenderWageGapPct: 16.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"ISR": {
		ISO3: "ISR", Cluster: GenderClusterC6,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 100, WBLMarriage: 60,
		WBLParenthood: 80, WBLEntrepreneurship: 100, WBLAssets: 100, WBLPension: 50,
		SIGIScore: 21.0, GIIScore: 0.09, GenderWageGapPct: 22.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"PAK": {
		ISO3: "PAK", Cluster: GenderClusterC7,
		WBLMobility: 75, WBLWorkplace: 75, WBLPay: 50, WBLMarriage: 60,
		WBLParenthood: 40, WBLEntrepreneurship: 75, WBLAssets: 40, WBLPension: 55,
		SIGIScore: 61.0, GIIScore: 0.53, GenderWageGapPct: 30.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: true,
	},
	"BGD": {
		ISO3: "BGD", Cluster: GenderClusterC7,
		WBLMobility: 100, WBLWorkplace: 50, WBLPay: 25, WBLMarriage: 60,
		WBLParenthood: 20, WBLEntrepreneurship: 75, WBLAssets: 40, WBLPension: 25,
		SIGIScore: 55.0, GIIScore: 0.50, GenderWageGapPct: 22.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: true,
	},
	"IND": {
		ISO3: "IND", Cluster: GenderClusterC7,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 25, WBLMarriage: 100,
		WBLParenthood: 40, WBLEntrepreneurship: 75, WBLAssets: 80, WBLPension: 75,
		SIGIScore: 42.0, GIIScore: 0.44, GenderWageGapPct: 24.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"IDN": {
		ISO3: "IDN", Cluster: GenderClusterC7,
		WBLMobility: 100, WBLWorkplace: 75, WBLPay: 50, WBLMarriage: 60,
		WBLParenthood: 60, WBLEntrepreneurship: 75, WBLAssets: 60, WBLPension: 85,
		SIGIScore: 43.0, GIIScore: 0.44, GenderWageGapPct: 21.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: true,
	},
	"KOR": {
		ISO3: "KOR", Cluster: GenderClusterC4,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 50, WBLMarriage: 100,
		WBLParenthood: 80, WBLEntrepreneurship: 75, WBLAssets: 100, WBLPension: 75,
		SIGIScore: 24.0, GIIScore: 0.06, GenderWageGapPct: 28.5,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"JPN": {
		ISO3: "JPN", Cluster: GenderClusterC4,
		WBLMobility: 100, WBLWorkplace: 50, WBLPay: 50, WBLMarriage: 80,
		WBLParenthood: 100, WBLEntrepreneurship: 75, WBLAssets: 100, WBLPension: 75,
		SIGIScore: 25.0, GIIScore: 0.08, GenderWageGapPct: 22.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"SGP": {
		ISO3: "SGP", Cluster: GenderClusterC4,
		WBLMobility: 100, WBLWorkplace: 75, WBLPay: 75, WBLMarriage: 100,
		WBLParenthood: 60, WBLEntrepreneurship: 75, WBLAssets: 100, WBLPension: 75,
		SIGIScore: 23.0, GIIScore: 0.04, GenderWageGapPct: 14.3,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"TWN": {
		ISO3: "TWN", Cluster: GenderClusterC4,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 100, WBLMarriage: 100,
		WBLParenthood: 80, WBLEntrepreneurship: 75, WBLAssets: 100, WBLPension: 75,
		SIGIScore: 18.0, GIIScore: 0.04, GenderWageGapPct: 15.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"CHN": {
		ISO3: "CHN", Cluster: GenderClusterC4,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 75, WBLMarriage: 100,
		WBLParenthood: 80, WBLEntrepreneurship: 75, WBLAssets: 100, WBLPension: 25,
		SIGIScore: 31.0, GIIScore: 0.19, GenderWageGapPct: 18.5,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"NOR": {
		ISO3: "NOR", Cluster: GenderClusterC1,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 100, WBLMarriage: 100,
		WBLParenthood: 100, WBLEntrepreneurship: 75, WBLAssets: 100, WBLPension: 100,
		SIGIScore: 11.0, GIIScore: 0.01, GenderWageGapPct: 6.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"ISL": {
		ISO3: "ISL", Cluster: GenderClusterC1,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 100, WBLMarriage: 100,
		WBLParenthood: 100, WBLEntrepreneurship: 100, WBLAssets: 100, WBLPension: 100,
		SIGIScore: 10.0, GIIScore: 0.04, GenderWageGapPct: 5.5,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"SWE": {
		ISO3: "SWE", Cluster: GenderClusterC1,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 100, WBLMarriage: 100,
		WBLParenthood: 100, WBLEntrepreneurship: 100, WBLAssets: 100, WBLPension: 100,
		SIGIScore: 11.5, GIIScore: 0.02, GenderWageGapPct: 7.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"DNK": {
		ISO3: "DNK", Cluster: GenderClusterC1,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 100, WBLMarriage: 100,
		WBLParenthood: 100, WBLEntrepreneurship: 100, WBLAssets: 100, WBLPension: 100,
		SIGIScore: 12.0, GIIScore: 0.01, GenderWageGapPct: 6.2,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"DEU": {
		ISO3: "DEU", Cluster: GenderClusterC2,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 100, WBLMarriage: 100,
		WBLParenthood: 100, WBLEntrepreneurship: 100, WBLAssets: 100, WBLPension: 80,
		SIGIScore: 15.0, GIIScore: 0.07, GenderWageGapPct: 15.5,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"CHE": {
		ISO3: "CHE", Cluster: GenderClusterC2,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 100, WBLMarriage: 100,
		WBLParenthood: 80, WBLEntrepreneurship: 75, WBLAssets: 100, WBLPension: 50,
		SIGIScore: 16.0, GIIScore: 0.02, GenderWageGapPct: 16.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"USA": {
		ISO3: "USA", Cluster: GenderClusterC2,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 75, WBLMarriage: 100,
		WBLParenthood: 80, WBLEntrepreneurship: 100, WBLAssets: 100, WBLPension: 75,
		SIGIScore: 19.0, GIIScore: 0.18, GenderWageGapPct: 16.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"UKR": {
		ISO3: "UKR", Cluster: GenderClusterC3,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 100, WBLMarriage: 100,
		WBLParenthood: 80, WBLEntrepreneurship: 75, WBLAssets: 100, WBLPension: 50,
		SIGIScore: 24.0, GIIScore: 0.19, GenderWageGapPct: 18.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"RUS": {
		ISO3: "RUS", Cluster: GenderClusterC3,
		WBLMobility: 100, WBLWorkplace: 75, WBLPay: 50, WBLMarriage: 80,
		WBLParenthood: 80, WBLEntrepreneurship: 75, WBLAssets: 100, WBLPension: 25,
		SIGIScore: 31.0, GIIScore: 0.20, GenderWageGapPct: 24.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"BRA": {
		ISO3: "BRA", Cluster: GenderClusterC5,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 75, WBLMarriage: 100,
		WBLParenthood: 80, WBLEntrepreneurship: 75, WBLAssets: 100, WBLPension: 50,
		SIGIScore: 25.0, GIIScore: 0.39, GenderWageGapPct: 17.5,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"ZAF": {
		ISO3: "ZAF", Cluster: GenderClusterC8,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 75, WBLMarriage: 80,
		WBLParenthood: 60, WBLEntrepreneurship: 75, WBLAssets: 80, WBLPension: 50,
		SIGIScore: 27.0, GIIScore: 0.40, GenderWageGapPct: 20.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"RWA": {
		ISO3: "RWA", Cluster: GenderClusterC8,
		WBLMobility: 100, WBLWorkplace: 100, WBLPay: 100, WBLMarriage: 100,
		WBLParenthood: 60, WBLEntrepreneurship: 75, WBLAssets: 100, WBLPension: 100,
		SIGIScore: 24.0, GIIScore: 0.39, GenderWageGapPct: 12.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
	"SOM": {
		ISO3: "SOM", Cluster: GenderClusterC8,
		WBLMobility: 50, WBLWorkplace: 50, WBLPay: 50, WBLMarriage: 20,
		WBLParenthood: 20, WBLEntrepreneurship: 75, WBLAssets: 40, WBLPension: 25,
		SIGIScore: 68.0, GIIScore: 0.67, GenderWageGapPct: 32.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: true,
		PublicDressLaw: false, FaraidActive: true,
	},
	"NER": {
		ISO3: "NER", Cluster: GenderClusterC8,
		WBLMobility: 75, WBLWorkplace: 75, WBLPay: 50, WBLMarriage: 40,
		WBLParenthood: 40, WBLEntrepreneurship: 75, WBLAssets: 40, WBLPension: 60,
		SIGIScore: 60.0, GIIScore: 0.61, GenderWageGapPct: 27.0,
		FemaleEduBanLevel: FemaleEduBanNone, MaleGuardianshipRequired: false,
		PublicDressLaw: false, FaraidActive: false,
	},
}

func computeWBLComposite(p *GenderInstitutionProfile) {
	p.WBLMobility = kernel.Clamp(p.WBLMobility, 0, 100)
	p.WBLWorkplace = kernel.Clamp(p.WBLWorkplace, 0, 100)
	p.WBLPay = kernel.Clamp(p.WBLPay, 0, 100)
	p.WBLMarriage = kernel.Clamp(p.WBLMarriage, 0, 100)
	p.WBLParenthood = kernel.Clamp(p.WBLParenthood, 0, 100)
	p.WBLEntrepreneurship = kernel.Clamp(p.WBLEntrepreneurship, 0, 100)
	p.WBLAssets = kernel.Clamp(p.WBLAssets, 0, 100)
	p.WBLPension = kernel.Clamp(p.WBLPension, 0, 100)
	p.WBLScore = kernel.Clamp(
		(p.WBLMobility+p.WBLWorkplace+p.WBLPay+p.WBLMarriage+
			p.WBLParenthood+p.WBLEntrepreneurship+p.WBLAssets+p.WBLPension)/8.0,
		0, 100,
	)
	p.SIGIScore = kernel.Clamp(p.SIGIScore, 0, 100)
	p.GIIScore = kernel.Clamp(p.GIIScore, 0, 1)
	p.GenderWageGapPct = kernel.Clamp(p.GenderWageGapPct, 0, 60)
}

// AllGenderInstitutionISO3s returns all 186 sovereign ISO3 codes mapped in the gender-institution matrix, sorted.
func AllGenderInstitutionISO3s() []string {
	out := make([]string, 0, len(genderClusterByISO3))
	for iso := range genderClusterByISO3 {
		out = append(out, iso)
	}
	slices.Sort(out)
	return out
}

// GenderInstitutionProfileForISO3 returns the empirical GenderInstitutionProfile for iso3 and eraYear
// (defaulting eraYear <= 0 to 2026), covering all 186 countries via cluster baselines, empirical overrides,
// and historical era scaling (1960 / 1980 / 2000 / 2026).
func GenderInstitutionProfileForISO3(iso3 string, eraYear int) GenderInstitutionProfile {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	if eraYear <= 0 {
		eraYear = 2026
	}

	var p GenderInstitutionProfile
	if ov, ok := genderCountryOverrides2026[code]; ok {
		p = ov
	} else {
		cluster, ok := genderClusterByISO3[code]
		if !ok {
			cluster = GenderClusterC2
		}
		spec := genderClusterBaselines[cluster]
		faraid := false
		if trad, okT := ForcedHeirshipForISO(code); okT && trad == HeirshipIslamicFaraid {
			faraid = true
		}
		p = GenderInstitutionProfile{
			ISO3:                code,
			Cluster:             cluster,
			WBLMobility:         spec.wblMob,
			WBLWorkplace:        spec.wblWork,
			WBLPay:              spec.wblPay,
			WBLMarriage:         spec.wblMar,
			WBLParenthood:       spec.wblPar,
			WBLEntrepreneurship: spec.wblEnt,
			WBLAssets:           spec.wblAss,
			WBLPension:          spec.wblPen,
			SIGIScore:           spec.sigi,
			GIIScore:            spec.gii,
			GenderWageGapPct:    spec.wageGapPct,
			FemaleEduBanLevel:   FemaleEduBanNone,
			FaraidActive:        faraid,
		}
	}

	applyHistoricalGenderEra(&p, eraYear)
	computeWBLComposite(&p)
	return p
}

// applyHistoricalGenderEra scales modern 2026 legal/institutional metrics backward smoothly
// across 1960 -> 1980 -> 2000 -> 2026 while preserving major historical regime discontinuities.
func applyHistoricalGenderEra(p *GenderInstitutionProfile, eraYear int) {
	// Historical regime-specific overrides before general era scaling.
	switch p.ISO3 {
	case "AFG":
		switch {
		case eraYear >= 2021:
			// Post-2021 Taliban decrees already encoded in 2026 baseline.
			return
		case eraYear >= 2002:
			p.FemaleEduBanLevel = FemaleEduBanNone
			p.MaleGuardianshipRequired = false
			p.PublicDressLaw = false
			p.WBLMobility, p.WBLWorkplace, p.WBLPay, p.WBLMarriage = 50, 50, 50, 20
			p.WBLParenthood, p.WBLEntrepreneurship, p.WBLAssets, p.WBLPension = 40, 75, 40, 25
			p.SIGIScore = 66.0
			p.GIIScore = 0.65
			p.GenderWageGapPct = 34.0
			return
		case eraYear >= 1996:
			// 1996-2001 Taliban Emirate era.
			p.FemaleEduBanLevel = FemaleEduBanSecondaryPlus
			p.MaleGuardianshipRequired = true
			p.PublicDressLaw = true
			return
		default:
			p.FemaleEduBanLevel = FemaleEduBanNone
			p.MaleGuardianshipRequired = false
			p.PublicDressLaw = false
			p.WBLMobility, p.WBLWorkplace, p.WBLPay, p.WBLMarriage = 45, 40, 40, 25
			p.WBLParenthood, p.WBLEntrepreneurship, p.WBLAssets, p.WBLPension = 30, 50, 35, 25
			p.SIGIScore = 68.0
			p.GIIScore = 0.68
			p.GenderWageGapPct = 36.0
			return
		}
	case "IRN":
		if eraYear < 1979 {
			p.PublicDressLaw = false
			p.MaleGuardianshipRequired = false
			p.WBLMobility, p.WBLWorkplace, p.WBLPay, p.WBLMarriage = 60, 55, 50, 50
			p.WBLParenthood, p.WBLEntrepreneurship, p.WBLAssets, p.WBLPension = 40, 65, 45, 40
			p.SIGIScore = 52.0
			p.GIIScore = 0.50
			p.GenderWageGapPct = 26.0
			return
		}
	case "SAU":
		if eraYear < 2019 {
			// Pre-2019 Vision 2030 reforms (driving ban, strict travel/work guardianship).
			p.PublicDressLaw = true
			p.MaleGuardianshipRequired = true
			p.WBLMobility, p.WBLWorkplace, p.WBLPay, p.WBLMarriage = 25, 25, 25, 20
			p.WBLParenthood, p.WBLEntrepreneurship, p.WBLAssets, p.WBLPension = 20, 50, 40, 50
			p.SIGIScore = 66.0
			p.GIIScore = 0.42
			p.GenderWageGapPct = 26.0
			if eraYear < 2000 {
				p.WBLEntrepreneurship = 25
				p.WBLPension = 25
				p.SIGIScore = 72.0
			}
			return
		}
	}

	if eraYear >= 2026 {
		return
	}
	y := float64(eraYear)
	if y < 1960 {
		y = 1960
	}
	// Piecewise linear WBL progress factor from 1960 -> 1980 -> 2000 -> 2026.
	var wblScale, sigiAdd, giiAdd, gapAdd float64
	switch {
	case y <= 1980:
		t := (y - 1960.0) / 20.0
		wblScale = 0.62 + t*0.14 // 0.62 (1960) -> 0.76 (1980)
		sigiAdd = 22.0 - t*8.0   // +22 -> +14
		giiAdd = 0.24 - t*0.09   // +0.24 -> +0.15
		gapAdd = 14.0 - t*5.0    // +14pp -> +9pp
	case y <= 2000:
		t := (y - 1980.0) / 20.0
		wblScale = 0.76 + t*0.14 // 0.76 (1980) -> 0.90 (2000)
		sigiAdd = 14.0 - t*8.0   // +14 -> +6
		giiAdd = 0.15 - t*0.09   // +0.15 -> +0.06
		gapAdd = 9.0 - t*5.0     // +9pp -> +4pp
	default:
		t := (y - 2000.0) / 26.0
		wblScale = 0.90 + t*0.10 // 0.90 (2000) -> 1.00 (2026)
		sigiAdd = 6.0 * (1.0 - t)
		giiAdd = 0.06 * (1.0 - t)
		gapAdd = 4.0 * (1.0 - t)
	}

	// Switzerland enacted federal women's suffrage in 1971.
	if p.ISO3 == "CHE" && eraYear < 1971 {
		wblScale *= 0.85
		sigiAdd += 6.0
	}

	p.WBLMobility *= wblScale
	p.WBLWorkplace *= wblScale
	p.WBLPay *= wblScale
	p.WBLMarriage *= wblScale
	p.WBLParenthood *= wblScale
	p.WBLEntrepreneurship *= wblScale
	p.WBLAssets *= wblScale
	p.WBLPension *= wblScale
	p.SIGIScore += sigiAdd
	p.GIIScore += giiAdd
	p.GenderWageGapPct += gapAdd
}

// FaraidFamilyPoolShares returns the exact Quranic Fara'id 2:1 male:female per-heir share fractions
// of the statutory 2/3 residual family pool (Conservation invariant: maleHeirs*maleShare + femaleHeirs*femaleShare == 1.0
// whenever maleHeirs+femaleHeirs > 0; maleShare == 2*femaleShare whenever both counts are positive).
func FaraidFamilyPoolShares(maleHeirs, femaleHeirs int) (maleShare, femaleShare float64) {
	if maleHeirs < 0 {
		maleHeirs = 0
	}
	if femaleHeirs < 0 {
		femaleHeirs = 0
	}
	if maleHeirs == 0 && femaleHeirs == 0 {
		return 0, 0
	}
	totalUnits := float64(2*maleHeirs + femaleHeirs)
	if maleHeirs > 0 {
		maleShare = 2.0 / totalUnits
	}
	if femaleHeirs > 0 {
		femaleShare = 1.0 / totalUnits
	}
	return maleShare, femaleShare
}
