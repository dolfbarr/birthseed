package modern

import (
	"cmp"
	"math"
	"slices"
	"strings"
)

// Canonical English proficiency tiers (CIA World Factbook / Unicode CLDR / Eurostat edat_aes_l21 / OECD) and visa criminal strictness tiers.
const (
	EnglishTierHigh     = "high"
	EnglishTierModerate = "moderate"
	EnglishTierLow      = "low"

	VisaCrimStrict   = "strict"
	VisaCrimModerate = "moderate"
	VisaCrimLenient  = "lenient"
)

// Canonical 22 macro-language identifiers matching GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md §3.1.
const (
	LangEnglish         = "english"
	LangSpanish         = "spanish"
	LangFrench          = "french"
	LangGerman          = "german"
	LangRussian         = "russian"
	LangMandarin        = "mandarin"
	LangArabic          = "arabic"
	LangPortuguese      = "portuguese"
	LangHindiUrdu       = "hindi_urdu"
	LangJapanese        = "japanese"
	LangKorean          = "korean"
	LangTurkish         = "turkish"
	LangItalian         = "italian"
	LangDutch           = "dutch"
	LangPolish          = "polish"
	LangIndonesianMalay = "indonesian_malay"
	LangSwahili         = "swahili"
	LangPersian         = "persian"
	LangVietnamese      = "vietnamese"
	LangThai            = "thai"
	LangNordic          = "nordic"
	LangLocalNational   = "local_national"

	// v2.19.0 I2: Regional sign languages learnable by deaf/HoH characters, families, and interpreters.
	LangASL = "asl"
	LangBSL = "bsl"
	LangRSL = "rsl"
	LangDGS = "dgs"
	LangJSL = "jsl"
	LangKSL = "ksl"
	LangLSF = "lsf"
	LangISL = "isl"
)

// MacroLanguageMeta defines learning difficulty and cognate family for one macro-language group.
type MacroLanguageMeta struct {
	ID            string  `json:"id"`
	FSIDifficulty float64 `json:"fsi_difficulty"`
	FamilyCluster string  `json:"family_cluster"`
}

var macroLanguageRegistry = []MacroLanguageMeta{
	{ID: LangEnglish, FSIDifficulty: 1.0, FamilyCluster: "germanic"},
	{ID: LangSpanish, FSIDifficulty: 1.0, FamilyCluster: "romance"},
	{ID: LangFrench, FSIDifficulty: 1.0, FamilyCluster: "romance"},
	{ID: LangGerman, FSIDifficulty: 1.25, FamilyCluster: "germanic"},
	{ID: LangRussian, FSIDifficulty: 1.5, FamilyCluster: "slavic"},
	{ID: LangMandarin, FSIDifficulty: 2.2, FamilyCluster: "sinitic"},
	{ID: LangArabic, FSIDifficulty: 2.2, FamilyCluster: "semitic"},
	{ID: LangPortuguese, FSIDifficulty: 1.0, FamilyCluster: "romance"},
	{ID: LangHindiUrdu, FSIDifficulty: 1.5, FamilyCluster: "indo_aryan"},
	{ID: LangJapanese, FSIDifficulty: 2.2, FamilyCluster: "japonic"},
	{ID: LangKorean, FSIDifficulty: 2.2, FamilyCluster: "koreanic"},
	{ID: LangTurkish, FSIDifficulty: 1.5, FamilyCluster: "turkic"},
	{ID: LangItalian, FSIDifficulty: 1.0, FamilyCluster: "romance"},
	{ID: LangDutch, FSIDifficulty: 1.0, FamilyCluster: "germanic"},
	{ID: LangPolish, FSIDifficulty: 1.5, FamilyCluster: "slavic"},
	{ID: LangIndonesianMalay, FSIDifficulty: 1.25, FamilyCluster: "austronesian"},
	{ID: LangSwahili, FSIDifficulty: 1.25, FamilyCluster: "bantu"},
	{ID: LangPersian, FSIDifficulty: 1.5, FamilyCluster: "iranian"},
	{ID: LangVietnamese, FSIDifficulty: 1.5, FamilyCluster: "austroasiatic"},
	{ID: LangThai, FSIDifficulty: 1.5, FamilyCluster: "kra_dai"},
	{ID: LangNordic, FSIDifficulty: 1.0, FamilyCluster: "germanic"},
	{ID: LangLocalNational, FSIDifficulty: 1.5, FamilyCluster: "national"},
	{ID: LangASL, FSIDifficulty: 1.25, FamilyCluster: "sign"},
	{ID: LangBSL, FSIDifficulty: 1.25, FamilyCluster: "sign"},
	{ID: LangRSL, FSIDifficulty: 1.25, FamilyCluster: "sign"},
	{ID: LangDGS, FSIDifficulty: 1.25, FamilyCluster: "sign"},
	{ID: LangJSL, FSIDifficulty: 1.25, FamilyCluster: "sign"},
	{ID: LangKSL, FSIDifficulty: 1.25, FamilyCluster: "sign"},
	{ID: LangLSF, FSIDifficulty: 1.25, FamilyCluster: "sign"},
	{ID: LangISL, FSIDifficulty: 1.25, FamilyCluster: "sign"},
}

// IsSignLanguage returns true when langID is one of the regional sign languages (ASL/BSL/RSL/DGS/JSL/KSL/LSF/ISL).
func IsSignLanguage(langID string) bool {
	switch BaseMacroLanguageID(langID) {
	case LangASL, LangBSL, LangRSL, LangDGS, LangJSL, LangKSL, LangLSF, LangISL:
		return true
	default:
		return false
	}
}

// PreferredSignLanguageForISO maps a country ISO3 to its primary regional sign language.
func PreferredSignLanguageForISO(iso3 string) string {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "GBR", "AUS", "NZL":
		return LangBSL
	case "RUS", "BLR", "KAZ", "UKR":
		return LangRSL
	case "DEU", "AUT", "CHE":
		return LangDGS
	case "JPN":
		return LangJSL
	case "KOR":
		return LangKSL
	case "FRA", "BEL":
		return LangLSF
	case "IND", "PAK", "BGD":
		return LangISL
	default:
		return LangASL
	}
}

// MacroLanguageMetaFor returns FSI difficulty and family cluster metadata for any macro-language or local_national:<ISO3>.
func MacroLanguageMetaFor(langID string) MacroLanguageMeta {
	base := BaseMacroLanguageID(langID)
	for _, m := range macroLanguageRegistry {
		if m.ID == base {
			return m
		}
	}
	return MacroLanguageMeta{ID: LangLocalNational, FSIDifficulty: 1.5, FamilyCluster: "national"}
}

// BaseMacroLanguageID strips any ":ISO3" parameterization from a language ID.
func BaseMacroLanguageID(langID string) string {
	norm := strings.TrimSpace(langID)
	if idx := strings.IndexByte(norm, ':'); idx > 0 {
		return norm[:idx]
	}
	return norm
}

// AllGlobalMacroLanguages returns the deterministic list of 21 non-parameterized global macro-language IDs.
func AllGlobalMacroLanguages() []string {
	out := make([]string, 0, len(macroLanguageRegistry)-1)
	for _, m := range macroLanguageRegistry {
		if m.ID != LangLocalNational {
			out = append(out, m.ID)
		}
	}
	return out
}

// CountryLanguageProfile stores deterministic national language(s), English proficiency tier, and visa criminal strictness.
type CountryLanguageProfile struct {
	PrimaryLangs           []string
	EnglishTier            string
	VisaCriminalStrictness string
}

type rawCountryLangSpec struct {
	langs []string
	en    string
	visa  string
}

var countryLanguageSpecs = map[string]rawCountryLangSpec{
	// North America (4)
	"CAN": {[]string{LangEnglish, LangFrench}, EnglishTierHigh, VisaCrimStrict},
	"MEX": {[]string{LangSpanish}, EnglishTierLow, VisaCrimModerate},
	"PRI": {[]string{LangSpanish, LangEnglish}, EnglishTierModerate, VisaCrimStrict},
	"USA": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimStrict},

	// Europe (47)
	"ALB": {[]string{LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"AND": {[]string{LangLocalNational, LangSpanish}, EnglishTierModerate, VisaCrimModerate},
	"ARM": {[]string{LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"AUT": {[]string{LangGerman}, EnglishTierHigh, VisaCrimModerate},
	"AZE": {[]string{LangTurkish}, EnglishTierLow, VisaCrimLenient},
	"BEL": {[]string{LangDutch, LangFrench}, EnglishTierHigh, VisaCrimModerate},
	"BGR": {[]string{LangLocalNational}, EnglishTierModerate, VisaCrimModerate},
	"BIH": {[]string{LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"BLR": {[]string{LangRussian, LangLocalNational}, EnglishTierModerate, VisaCrimModerate},
	"CHE": {[]string{LangGerman, LangFrench}, EnglishTierHigh, VisaCrimStrict},
	"CYP": {[]string{LangLocalNational, LangTurkish}, EnglishTierHigh, VisaCrimModerate},
	"CZE": {[]string{LangLocalNational}, EnglishTierHigh, VisaCrimModerate},
	"DEU": {[]string{LangGerman}, EnglishTierHigh, VisaCrimModerate},
	"DNK": {[]string{LangNordic}, EnglishTierHigh, VisaCrimModerate},
	"ESP": {[]string{LangSpanish}, EnglishTierModerate, VisaCrimModerate},
	"EST": {[]string{LangLocalNational}, EnglishTierHigh, VisaCrimModerate},
	"FIN": {[]string{LangLocalNational, LangNordic}, EnglishTierHigh, VisaCrimModerate},
	"FRA": {[]string{LangFrench}, EnglishTierModerate, VisaCrimModerate},
	"GBR": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimStrict},
	"GEO": {[]string{LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"GRC": {[]string{LangLocalNational}, EnglishTierHigh, VisaCrimModerate},
	"HRV": {[]string{LangLocalNational}, EnglishTierHigh, VisaCrimModerate},
	"HUN": {[]string{LangLocalNational}, EnglishTierHigh, VisaCrimModerate},
	"IRL": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimModerate},
	"ISL": {[]string{LangNordic}, EnglishTierHigh, VisaCrimModerate},
	"ITA": {[]string{LangItalian}, EnglishTierModerate, VisaCrimModerate},
	"LIE": {[]string{LangGerman}, EnglishTierModerate, VisaCrimModerate},
	"LTU": {[]string{LangLocalNational}, EnglishTierHigh, VisaCrimModerate},
	"LUX": {[]string{LangFrench, LangGerman}, EnglishTierHigh, VisaCrimModerate},
	"LVA": {[]string{LangLocalNational}, EnglishTierHigh, VisaCrimModerate},
	"MCO": {[]string{LangFrench}, EnglishTierModerate, VisaCrimModerate},
	"MDA": {[]string{LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"MKD": {[]string{LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"MLT": {[]string{LangLocalNational, LangEnglish}, EnglishTierHigh, VisaCrimModerate},
	"MNE": {[]string{LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"NLD": {[]string{LangDutch}, EnglishTierHigh, VisaCrimModerate},
	"NOR": {[]string{LangNordic}, EnglishTierHigh, VisaCrimModerate},
	"POL": {[]string{LangPolish}, EnglishTierHigh, VisaCrimModerate},
	"PRT": {[]string{LangPortuguese}, EnglishTierHigh, VisaCrimModerate},
	"ROU": {[]string{LangLocalNational}, EnglishTierHigh, VisaCrimModerate},
	"RUS": {[]string{LangRussian}, EnglishTierModerate, VisaCrimModerate},
	"SMR": {[]string{LangItalian}, EnglishTierModerate, VisaCrimModerate},
	"SRB": {[]string{LangLocalNational}, EnglishTierHigh, VisaCrimLenient},
	"SVK": {[]string{LangLocalNational}, EnglishTierHigh, VisaCrimModerate},
	"SVN": {[]string{LangLocalNational}, EnglishTierHigh, VisaCrimModerate},
	"SWE": {[]string{LangNordic}, EnglishTierHigh, VisaCrimModerate},
	"UKR": {[]string{LangLocalNational}, EnglishTierModerate, VisaCrimModerate},

	// East & Central Asia (13)
	"CHN": {[]string{LangMandarin}, EnglishTierLow, VisaCrimStrict},
	"HKG": {[]string{LangMandarin, LangEnglish}, EnglishTierHigh, VisaCrimModerate},
	"JPN": {[]string{LangJapanese}, EnglishTierLow, VisaCrimStrict},
	"KAZ": {[]string{LangLocalNational, LangRussian}, EnglishTierLow, VisaCrimModerate},
	"KGZ": {[]string{LangLocalNational, LangRussian}, EnglishTierLow, VisaCrimLenient},
	"KOR": {[]string{LangKorean}, EnglishTierModerate, VisaCrimStrict},
	"MAC": {[]string{LangMandarin, LangPortuguese}, EnglishTierModerate, VisaCrimModerate},
	"MNG": {[]string{LangLocalNational}, EnglishTierLow, VisaCrimLenient},
	"PRK": {[]string{LangKorean}, EnglishTierLow, VisaCrimStrict},
	"TJK": {[]string{LangPersian}, EnglishTierLow, VisaCrimLenient},
	"TKM": {[]string{LangLocalNational}, EnglishTierLow, VisaCrimStrict},
	"TWN": {[]string{LangMandarin}, EnglishTierModerate, VisaCrimStrict},
	"UZB": {[]string{LangLocalNational}, EnglishTierLow, VisaCrimLenient},

	// South & Southeast Asia (19)
	"AFG": {[]string{LangPersian, LangLocalNational}, EnglishTierLow, VisaCrimLenient},
	"BGD": {[]string{LangLocalNational}, EnglishTierLow, VisaCrimLenient},
	"BRN": {[]string{LangIndonesianMalay, LangEnglish}, EnglishTierModerate, VisaCrimStrict},
	"BTN": {[]string{LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"IDN": {[]string{LangIndonesianMalay}, EnglishTierModerate, VisaCrimModerate},
	"IND": {[]string{LangHindiUrdu, LangEnglish}, EnglishTierModerate, VisaCrimModerate},
	"KHM": {[]string{LangLocalNational}, EnglishTierLow, VisaCrimLenient},
	"LAO": {[]string{LangLocalNational}, EnglishTierLow, VisaCrimLenient},
	"LKA": {[]string{LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"MDV": {[]string{LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"MMR": {[]string{LangLocalNational}, EnglishTierLow, VisaCrimLenient},
	"MYS": {[]string{LangIndonesianMalay, LangEnglish}, EnglishTierHigh, VisaCrimModerate},
	"NPL": {[]string{LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"PAK": {[]string{LangHindiUrdu, LangEnglish}, EnglishTierModerate, VisaCrimLenient},
	"PHL": {[]string{LangLocalNational, LangEnglish}, EnglishTierHigh, VisaCrimModerate},
	"SGP": {[]string{LangEnglish, LangMandarin}, EnglishTierHigh, VisaCrimStrict},
	"THA": {[]string{LangThai}, EnglishTierLow, VisaCrimModerate},
	"TLS": {[]string{LangPortuguese, LangLocalNational}, EnglishTierLow, VisaCrimLenient},
	"VNM": {[]string{LangVietnamese}, EnglishTierModerate, VisaCrimModerate},

	// Middle East & North Africa (22)
	"ARE": {[]string{LangArabic}, EnglishTierModerate, VisaCrimStrict},
	"BHR": {[]string{LangArabic}, EnglishTierModerate, VisaCrimStrict},
	"DZA": {[]string{LangArabic, LangFrench}, EnglishTierLow, VisaCrimLenient},
	"EGY": {[]string{LangArabic}, EnglishTierLow, VisaCrimLenient},
	"IRN": {[]string{LangPersian}, EnglishTierLow, VisaCrimLenient},
	"IRQ": {[]string{LangArabic}, EnglishTierLow, VisaCrimLenient},
	"ISR": {[]string{LangLocalNational}, EnglishTierHigh, VisaCrimStrict},
	"JOR": {[]string{LangArabic}, EnglishTierLow, VisaCrimLenient},
	"KWT": {[]string{LangArabic}, EnglishTierModerate, VisaCrimStrict},
	"LBN": {[]string{LangArabic, LangFrench}, EnglishTierModerate, VisaCrimLenient},
	"LBY": {[]string{LangArabic}, EnglishTierLow, VisaCrimLenient},
	"MAR": {[]string{LangArabic, LangFrench}, EnglishTierLow, VisaCrimLenient},
	"MRT": {[]string{LangArabic, LangFrench}, EnglishTierLow, VisaCrimLenient},
	"OMN": {[]string{LangArabic}, EnglishTierLow, VisaCrimStrict},
	"PSE": {[]string{LangArabic}, EnglishTierLow, VisaCrimLenient},
	"QAT": {[]string{LangArabic}, EnglishTierModerate, VisaCrimStrict},
	"SAU": {[]string{LangArabic}, EnglishTierLow, VisaCrimStrict},
	"SDN": {[]string{LangArabic}, EnglishTierLow, VisaCrimLenient},
	"SYR": {[]string{LangArabic}, EnglishTierLow, VisaCrimLenient},
	"TUN": {[]string{LangArabic, LangFrench}, EnglishTierLow, VisaCrimLenient},
	"TUR": {[]string{LangTurkish}, EnglishTierLow, VisaCrimModerate},
	"YEM": {[]string{LangArabic}, EnglishTierLow, VisaCrimLenient},

	// Latin America, Caribbean & Oceania (40)
	"ARG": {[]string{LangSpanish}, EnglishTierHigh, VisaCrimModerate},
	"ATG": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimLenient},
	"AUS": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimStrict},
	"BHS": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimLenient},
	"BLZ": {[]string{LangEnglish, LangSpanish}, EnglishTierHigh, VisaCrimLenient},
	"BOL": {[]string{LangSpanish}, EnglishTierLow, VisaCrimLenient},
	"BRA": {[]string{LangPortuguese}, EnglishTierLow, VisaCrimModerate},
	"BRB": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimLenient},
	"CHL": {[]string{LangSpanish}, EnglishTierModerate, VisaCrimModerate},
	"COL": {[]string{LangSpanish}, EnglishTierLow, VisaCrimModerate},
	"CRI": {[]string{LangSpanish}, EnglishTierModerate, VisaCrimModerate},
	"CUB": {[]string{LangSpanish}, EnglishTierModerate, VisaCrimLenient},
	"DMA": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimLenient},
	"DOM": {[]string{LangSpanish}, EnglishTierModerate, VisaCrimLenient},
	"ECU": {[]string{LangSpanish}, EnglishTierLow, VisaCrimLenient},
	"FJI": {[]string{LangEnglish, LangHindiUrdu}, EnglishTierHigh, VisaCrimLenient},
	"GRD": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimLenient},
	"GTM": {[]string{LangSpanish}, EnglishTierLow, VisaCrimLenient},
	"GUY": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimLenient},
	"HND": {[]string{LangSpanish}, EnglishTierLow, VisaCrimLenient},
	"HTI": {[]string{LangFrench}, EnglishTierLow, VisaCrimLenient},
	"JAM": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimLenient},
	"KNA": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimLenient},
	"LCA": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimLenient},
	"NIC": {[]string{LangSpanish}, EnglishTierLow, VisaCrimLenient},
	"NZL": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimStrict},
	"PAN": {[]string{LangSpanish}, EnglishTierModerate, VisaCrimModerate},
	"PER": {[]string{LangSpanish}, EnglishTierModerate, VisaCrimLenient},
	"PNG": {[]string{LangEnglish, LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"PRY": {[]string{LangSpanish}, EnglishTierLow, VisaCrimLenient},
	"SLB": {[]string{LangEnglish, LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"SLV": {[]string{LangSpanish}, EnglishTierLow, VisaCrimLenient},
	"SUR": {[]string{LangDutch}, EnglishTierModerate, VisaCrimLenient},
	"TON": {[]string{LangEnglish, LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"TTO": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimLenient},
	"URY": {[]string{LangSpanish}, EnglishTierModerate, VisaCrimModerate},
	"VCT": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimLenient},
	"VEN": {[]string{LangSpanish}, EnglishTierLow, VisaCrimLenient},
	"VUT": {[]string{LangEnglish, LangFrench}, EnglishTierModerate, VisaCrimLenient},
	"WSM": {[]string{LangEnglish, LangLocalNational}, EnglishTierModerate, VisaCrimLenient},

	// Sub-Saharan Africa (41)
	"AGO": {[]string{LangPortuguese}, EnglishTierLow, VisaCrimLenient},
	"BDI": {[]string{LangFrench, LangLocalNational}, EnglishTierLow, VisaCrimLenient},
	"BEN": {[]string{LangFrench}, EnglishTierLow, VisaCrimLenient},
	"BFA": {[]string{LangFrench}, EnglishTierLow, VisaCrimLenient},
	"BWA": {[]string{LangEnglish, LangLocalNational}, EnglishTierHigh, VisaCrimModerate},
	"CIV": {[]string{LangFrench}, EnglishTierLow, VisaCrimLenient},
	"CMR": {[]string{LangFrench, LangEnglish}, EnglishTierModerate, VisaCrimLenient},
	"COD": {[]string{LangFrench, LangSwahili}, EnglishTierLow, VisaCrimLenient},
	"COG": {[]string{LangFrench}, EnglishTierLow, VisaCrimLenient},
	"CPV": {[]string{LangPortuguese}, EnglishTierLow, VisaCrimLenient},
	"DJI": {[]string{LangArabic, LangFrench}, EnglishTierLow, VisaCrimLenient},
	"ETH": {[]string{LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"GAB": {[]string{LangFrench}, EnglishTierLow, VisaCrimLenient},
	"GHA": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimLenient},
	"GIN": {[]string{LangFrench}, EnglishTierLow, VisaCrimLenient},
	"GMB": {[]string{LangEnglish}, EnglishTierModerate, VisaCrimLenient},
	"KEN": {[]string{LangSwahili, LangEnglish}, EnglishTierHigh, VisaCrimLenient},
	"LBR": {[]string{LangEnglish}, EnglishTierModerate, VisaCrimLenient},
	"LSO": {[]string{LangLocalNational, LangEnglish}, EnglishTierModerate, VisaCrimLenient},
	"MDG": {[]string{LangLocalNational, LangFrench}, EnglishTierLow, VisaCrimLenient},
	"MLI": {[]string{LangFrench}, EnglishTierLow, VisaCrimLenient},
	"MOZ": {[]string{LangPortuguese}, EnglishTierLow, VisaCrimLenient},
	"MUS": {[]string{LangEnglish, LangFrench}, EnglishTierHigh, VisaCrimModerate},
	"MWI": {[]string{LangEnglish, LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
	"NAM": {[]string{LangEnglish}, EnglishTierModerate, VisaCrimModerate},
	"NER": {[]string{LangFrench}, EnglishTierLow, VisaCrimLenient},
	"NGA": {[]string{LangEnglish}, EnglishTierHigh, VisaCrimLenient},
	"RWA": {[]string{LangSwahili, LangEnglish}, EnglishTierModerate, VisaCrimLenient},
	"SEN": {[]string{LangFrench}, EnglishTierLow, VisaCrimLenient},
	"SLE": {[]string{LangEnglish}, EnglishTierModerate, VisaCrimLenient},
	"SOM": {[]string{LangLocalNational, LangArabic}, EnglishTierLow, VisaCrimLenient},
	"SSD": {[]string{LangEnglish}, EnglishTierLow, VisaCrimLenient},
	"SWZ": {[]string{LangLocalNational, LangEnglish}, EnglishTierModerate, VisaCrimLenient},
	"SYC": {[]string{LangFrench, LangEnglish}, EnglishTierHigh, VisaCrimModerate},
	"TCD": {[]string{LangFrench, LangArabic}, EnglishTierLow, VisaCrimLenient},
	"TGO": {[]string{LangFrench}, EnglishTierLow, VisaCrimLenient},
	"TZA": {[]string{LangSwahili, LangEnglish}, EnglishTierModerate, VisaCrimLenient},
	"UGA": {[]string{LangEnglish, LangSwahili}, EnglishTierModerate, VisaCrimLenient},
	"ZAF": {[]string{LangEnglish, LangLocalNational}, EnglishTierHigh, VisaCrimModerate},
	"ZMB": {[]string{LangEnglish}, EnglishTierModerate, VisaCrimLenient},
	"ZWE": {[]string{LangEnglish, LangLocalNational}, EnglishTierModerate, VisaCrimLenient},
}

// AllLanguageProfileISO3s returns all 186 ISO3 country codes sorted lexicographically.
func AllLanguageProfileISO3s() []string {
	out := make([]string, 0, len(countryLanguageSpecs))
	for k := range countryLanguageSpecs {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

var (
	countryLanguageCache   map[string]CountryLanguageProfile
	defaultLanguageProfile = CountryLanguageProfile{
		PrimaryLangs:           []string{LangEnglish},
		EnglishTier:            EnglishTierModerate,
		VisaCriminalStrictness: VisaCrimModerate,
	}
)

func init() {
	countryLanguageCache = make(map[string]CountryLanguageProfile, len(countryLanguageSpecs))
	for iso, raw := range countryLanguageSpecs {
		langs := make([]string, 0, len(raw.langs))
		for _, l := range raw.langs {
			if l == LangLocalNational {
				langs = append(langs, LangLocalNational+":"+iso)
			} else {
				langs = append(langs, l)
			}
		}
		countryLanguageCache[iso] = CountryLanguageProfile{
			PrimaryLangs:           langs,
			EnglishTier:            raw.en,
			VisaCriminalStrictness: raw.visa,
		}
	}
}

// CountryLanguageProfileForISO returns deterministic national languages, English tier, and visa criminal strictness.
func CountryLanguageProfileForISO(iso3 string) CountryLanguageProfile {
	if prof, ok := countryLanguageCache[iso3]; ok {
		return prof
	}
	upper := strings.ToUpper(strings.TrimSpace(iso3))
	if prof, ok := countryLanguageCache[upper]; ok {
		return prof
	}
	return defaultLanguageProfile
}

// LanguagesMatch checks whether two canonical language IDs are identical or mutually intelligible.
func LanguagesMatch(a, b string) bool {
	if a == b {
		return true
	}
	isThaiLao := func(s string) bool {
		return s == LangThai || s == LangLocalNational+":LAO" || s == LangLocalNational+":THA"
	}
	if isThaiLao(a) && isThaiLao(b) {
		return true
	}
	if !strings.HasPrefix(a, LangLocalNational+":") || !strings.HasPrefix(b, LangLocalNational+":") {
		return false
	}
	isoA := strings.TrimPrefix(a, LangLocalNational+":")
	isoB := strings.TrimPrefix(b, LangLocalNational+":")
	if (isoA == "ROU" || isoA == "MDA") && (isoB == "ROU" || isoB == "MDA") {
		return true
	}
	bcms := func(c string) bool { return c == "SRB" || c == "HRV" || c == "BIH" || c == "MNE" }
	return bcms(isoA) && bcms(isoB)
}

// TargetAge18EnglishBaseline returns expected age-18 English fluency [0..100] from country English tier, INT, and schooling.
func TargetAge18EnglishBaseline(iso3 string, innateINT int, schoolPlan string) float64 {
	prof := CountryLanguageProfileForISO(iso3)
	if slices.Contains(prof.PrimaryLangs, LangEnglish) {
		return 100.0
	}
	var base float64
	switch prof.EnglishTier {
	case EnglishTierHigh:
		base = 68.0
	case EnglishTierModerate:
		base = 45.0
	default:
		base = 20.0
	}
	intShift := clampApt(float64(innateINT-10), -10.0, 10.0)
	var schoolBonus float64
	switch schoolPlan {
	case "private":
		schoolBonus = 12.0
	case "tutored":
		schoolBonus = 6.0
	}
	return clampApt(base+intShift+schoolBonus, 0.0, 94.0)
}

// SeedInitialLanguages initializes birth primary languages at 100.0 and secondary-school English fluency by age.
func SeedInitialLanguages(iso3 string, ageYears int, innateINT int, schoolPlan string) map[string]float64 {
	prof := CountryLanguageProfileForISO(iso3)
	out := make(map[string]float64, len(prof.PrimaryLangs)+1)
	for _, l := range prof.PrimaryLangs {
		out[l] = 100.0
	}
	if _, hasEN := out[LangEnglish]; !hasEN && ageYears >= 6 {
		target := TargetAge18EnglishBaseline(iso3, innateINT, schoolPlan)
		if ageYears < 18 {
			frac := float64(ageYears-6) / 12.0
			target *= frac
		}
		if target > 0 {
			out[LangEnglish] = math.Round(target*10) / 10
		}
	}
	return out
}

// HostLanguageFluency returns the actor's best fluency ID and score among a country's primary languages.
func HostLanguageFluency(fluencies map[string]float64, targetISO3 string) (string, float64) {
	prof := CountryLanguageProfileForISO(targetISO3)
	if len(prof.PrimaryLangs) == 0 {
		return LangEnglish, 0
	}
	bestID := prof.PrimaryLangs[0]
	bestScore := -1.0
	keys := make([]string, 0, len(fluencies))
	for k := range fluencies {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	for _, targetLang := range prof.PrimaryLangs {
		for _, k := range keys {
			if LanguagesMatch(targetLang, k) && fluencies[k] > bestScore {
				bestScore = fluencies[k]
				bestID = targetLang
			}
		}
	}
	if bestScore < 0 {
		return bestID, 0
	}
	return bestID, bestScore
}

// CEFRBand maps numeric [0..100] fluency onto European CEFR proficiency bands A1..C2,
// returning "" for unlearned (<= 0) languages so UI views can display "—".
func CEFRBand(score float64) string {
	switch {
	case score <= 0:
		return ""
	case score >= 95:
		return "C2"
	case score >= 80:
		return "C1"
	case score >= 60:
		return "B2"
	case score >= 40:
		return "B1"
	case score >= 20:
		return "A2"
	default:
		return "A1"
	}
}

// LanguageCourseMonthlyGain returns monthly CEFR-scale progress from an active course (capped externally at 85 / C1).
func LanguageCourseMonthlyGain(langID string, fluencies map[string]float64, innateINT int) float64 {
	meta := MacroLanguageMetaFor(langID)
	diff := meta.FSIDifficulty
	if diff <= 0 {
		diff = 1.0
	}
	intMult := clampApt(1.0+float64(innateINT-10)*0.04, 0.70, 1.45)
	familyMult := 1.0
	if meta.FamilyCluster != "" && meta.FamilyCluster != "national" {
		keys := make([]string, 0, len(fluencies))
		for k := range fluencies {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			if k == langID || fluencies[k] < 60.0 {
				continue
			}
			if MacroLanguageMetaFor(k).FamilyCluster == meta.FamilyCluster {
				familyMult = 1.0 / 0.65 // 35% shorter learning time
				break
			}
		}
	}
	return clampApt((5.5/diff)*intMult*familyMult, 0.8, 14.0)
}

// ImmersionMonthlyGain returns monthly residence or onsite work/study immersion fluency gain.
func ImmersionMonthlyGain(langID string, workingOrStudyingOnsite bool) float64 {
	diff := MacroLanguageMetaFor(langID).FSIDifficulty
	if diff <= 0 {
		diff = 1.0
	}
	rate := 2.5
	if workingOrStudyingOnsite {
		rate = 4.0
	}
	return rate / diff
}

// ForeignJobLanguageLogDelta returns computeInterviewOdds log-odds impact from host language proficiency.
func ForeignJobLanguageLogDelta(fluencies map[string]float64, targetISO3, sectorID string) float64 {
	_, score := HostLanguageFluency(fluencies, targetISO3)
	if score >= 60.0 {
		return 0
	}
	prof := CountryLanguageProfileForISO(targetISO3)
	enScore := fluencies[LangEnglish]
	if (sectorID == "tech" || sectorID == "finance") && prof.EnglishTier == EnglishTierHigh && enScore >= 75.0 {
		return -0.25
	}
	if sectorID == "legal" || sectorID == "healthcare" {
		return -1.45
	}
	return -0.95
}

// SocialLanguageFriendMult returns friend formation multiplier based on host-language survival fluency (A2 >= 40).
func SocialLanguageFriendMult(fluencies map[string]float64, hostISO3 string) float64 {
	if hostISO3 == "" {
		return 1.0
	}
	_, score := HostLanguageFluency(fluencies, hostISO3)
	if score < 40.0 {
		return 0.85
	}
	return 1.0
}

// LearnableLanguagesForTarget returns host primary languages first, followed deterministically by all global macro-languages.
func LearnableLanguagesForTarget(targetISO3 string) []string {
	var out []string
	seen := make(map[string]bool, 24)
	if targetISO3 != "" {
		for _, l := range CountryLanguageProfileForISO(targetISO3).PrimaryLangs {
			if !seen[l] {
				seen[l] = true
				out = append(out, l)
			}
		}
	}
	for _, g := range AllGlobalMacroLanguages() {
		if !seen[g] {
			seen[g] = true
			out = append(out, g)
		}
	}
	return out
}

// HasB2Achieved reports whether langID previously crossed B2 (60+) fluency.
func HasB2Achieved(pc PersonComponent, langID string) bool {
	return slices.Contains(pc.B2AchievedLangs, langID)
}

// RecordB2Achieved marks langID in pc.B2AchievedLangs deterministically if fluency >= 60.
func RecordB2Achieved(pc *PersonComponent, langID string, score float64) {
	if pc == nil || score < 60.0 || HasB2Achieved(*pc, langID) {
		return
	}
	pc.B2AchievedLangs = append(pc.B2AchievedLangs, langID)
	slices.SortFunc(pc.B2AchievedLangs, cmp.Compare[string])
}
