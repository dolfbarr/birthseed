package modern

import (
	"slices"
	"strings"
)

// Deterministic cross-border licensing reciprocity bitflags aligned with
// docs/design/GLOBAL_186_EDU_CONSCRIPTION_SPEC.md §2.3 & §4.
const (
	ReciprocityBlocEU_EEA_CH        uint64 = 1 << 0
	ReciprocityBlocTTMRA            uint64 = 1 << 1
	ReciprocityBlocUSTerritory      uint64 = 1 << 2
	ReciprocityBlocUSCA             uint64 = 1 << 3
	ReciprocityBlocWashingtonAccord uint64 = 1 << 4
	ReciprocityBlocGCC              uint64 = 1 << 5
	ReciprocityBlocASEAN_MRA        uint64 = 1 << 6
	ReciprocityBlocEAEU             uint64 = 1 << 7
	ReciprocityBlocCAMES            uint64 = 1 << 8
	ReciprocityBlocMercosur         uint64 = 1 << 9
	ReciprocityBlocEHEALisbon       uint64 = 1 << 10
)

var (
	blocEU_EEA_CHList = []string{
		"AUT", "BEL", "BGR", "HRV", "CYP", "CZE", "DNK", "EST", "FIN", "FRA",
		"DEU", "GRC", "HUN", "IRL", "ITA", "LVA", "LTU", "LUX", "MLT", "NLD",
		"POL", "PRT", "ROU", "SVK", "SVN", "ESP", "SWE", "NOR", "ISL", "LIE", "CHE",
	}
	blocWashingtonAccordList = []string{
		"AUS", "BGD", "CAN", "CHN", "TWN", "CRI", "HKG", "IND", "IDN", "IRL",
		"JPN", "KOR", "MYS", "MEX", "NZL", "PAK", "PER", "PHL", "RUS", "SGP",
		"ZAF", "LKA", "TUR", "GBR", "USA",
	}
	blocGCCList      = []string{"SAU", "ARE", "QAT", "KWT", "OMN", "BHR"}
	blocASEANMRAList = []string{"BRN", "KHM", "IDN", "LAO", "MYS", "MMR", "PHL", "SGP", "THA", "VNM"}
	blocEAEUList     = []string{"RUS", "BLR", "KAZ", "ARM", "KGZ"}
	blocCAMESList    = []string{
		"BEN", "BFA", "BDI", "CMR", "TCD", "COG", "COD", "CIV", "GAB", "GIN",
		"MDG", "MLI", "NER", "SEN", "TGO",
	}
	blocMercosurList = []string{"ARG", "BRA", "PRY", "URY", "BOL"}
	blocEHEAExtra    = []string{
		"GBR", "UKR", "AZE", "ARM", "KAZ", "GEO", "MDA", "TUR",
		"ALB", "BIH", "MKD", "MNE", "SRB", "AND", "MCO", "SMR",
	}
)

// ReciprocityBlocsMaskForISO returns the deterministic mutual-recognition bitmask for iso3.
func ReciprocityBlocsMaskForISO(iso3 string) uint64 {
	c := strings.ToUpper(strings.TrimSpace(iso3))
	if c == "" {
		return 0
	}
	var mask uint64
	if slices.Contains(blocEU_EEA_CHList, c) {
		mask |= ReciprocityBlocEU_EEA_CH | ReciprocityBlocEHEALisbon
	}
	if c == "AUS" || c == "NZL" {
		mask |= ReciprocityBlocTTMRA
	}
	if c == "USA" || c == "PRI" {
		mask |= ReciprocityBlocUSTerritory
	}
	if c == "USA" || c == "CAN" {
		mask |= ReciprocityBlocUSCA
	}
	if slices.Contains(blocWashingtonAccordList, c) {
		mask |= ReciprocityBlocWashingtonAccord
	}
	if slices.Contains(blocGCCList, c) {
		mask |= ReciprocityBlocGCC
	}
	if slices.Contains(blocASEANMRAList, c) {
		mask |= ReciprocityBlocASEAN_MRA
	}
	if slices.Contains(blocEAEUList, c) {
		mask |= ReciprocityBlocEAEU
	}
	if slices.Contains(blocCAMESList, c) {
		mask |= ReciprocityBlocCAMES
	}
	if slices.Contains(blocMercosurList, c) {
		mask |= ReciprocityBlocMercosur
	}
	if slices.Contains(blocEHEAExtra, c) {
		mask |= ReciprocityBlocEHEALisbon
	}
	return mask
}

// LicenseReciprocityResult models cross-border recognition, fee multiplier, exam odds delta,
// and v2.17.0 G3 host-language B2 + supervised adaptation bridging policy.
type LicenseReciprocityResult struct {
	SameCountry          bool
	AutomaticRecognition bool
	FeeMult              float64
	OddsDelta            float64
	BlocKey              string
	LabelKey             string
	RequiresHostB2       bool
	AdaptationMonths     int
}

func licenseClassForReciprocity(itemIDOrTag string) string {
	switch strings.ToLower(strings.TrimSpace(itemIDOrTag)) {
	case "medical_board_license", "licensed_md",
		"allied_health_license", "allied_health_licensed",
		"vet_board_license", "vet_licensed",
		"architect_license", "licensed_architect":
		return "eu_annex_v"
	case "pe_engineering_license", "licensed_engineer":
		return "engineering"
	case "bar_exam_license", "bar_admitted",
		"judicial_exam_license", "judicial_qualified",
		"notary_license", "notary_licensed":
		return "law_bar"
	case "teaching_license", "teaching_licensed",
		"clinical_psych_license", "clinical_psych_licensed":
		return "teaching_psych"
	case "atpl_pilot_license", "atpl_pilot":
		return "pilot"
	case "drivers_license":
		return "drivers"
	default:
		return ""
	}
}

func resReciprocity(auto bool, fee, delta float64, bloc string) LicenseReciprocityResult {
	return LicenseReciprocityResult{
		AutomaticRecognition: auto,
		FeeMult:              fee,
		OddsDelta:            delta,
		BlocKey:              bloc,
		LabelKey:             "modern.reciprocity." + bloc,
	}
}

// EvaluateLicenseReciprocity deterministically evaluates cross-border portability and recertification cost/odds
// for a jurisdiction-scoped license issued in originISO when practicing in workISO.
func EvaluateLicenseReciprocity(originISO, workISO, itemIDOrTag string) LicenseReciprocityResult {
	orig := strings.ToUpper(strings.TrimSpace(originISO))
	work := strings.ToUpper(strings.TrimSpace(workISO))
	if orig == "" || work == "" || orig == work {
		r := resReciprocity(true, 0.0, 0.0, "same_country")
		r.SameCountry = true
		return r
	}
	cls := licenseClassForReciprocity(itemIDOrTag)
	if cls == "" {
		return resReciprocity(true, 0.0, 0.0, "same_country")
	}

	shared := ReciprocityBlocsMaskForISO(orig) & ReciprocityBlocsMaskForISO(work)

	switch {
	case shared&ReciprocityBlocEU_EEA_CH != 0:
		switch cls {
		case "eu_annex_v", "pilot", "drivers":
			return resReciprocity(true, 0.0, 0.0, "eu_eea_ch")
		case "engineering", "teaching_psych":
			return resReciprocity(false, 0.15, 0.15, "eu_eea_ch")
		default: // law_bar
			return resReciprocity(false, 0.20, 0.10, "eu_eea_ch")
		}

	case shared&ReciprocityBlocTTMRA != 0:
		if cls == "law_bar" {
			return resReciprocity(false, 0.05, 0.25, "ttmra")
		}
		return resReciprocity(true, 0.0, 0.0, "ttmra")

	case shared&ReciprocityBlocUSTerritory != 0:
		if cls == "law_bar" {
			return resReciprocity(false, 0.15, 0.15, "us_territory")
		}
		return resReciprocity(true, 0.0, 0.0, "us_territory")

	case shared&ReciprocityBlocUSCA != 0:
		switch cls {
		case "drivers":
			return resReciprocity(true, 0.0, 0.0, "us_ca")
		case "eu_annex_v":
			return resReciprocity(false, 0.15, 0.15, "us_ca")
		case "engineering", "pilot":
			return resReciprocity(false, 0.10, 0.20, "us_ca")
		case "law_bar":
			return resReciprocity(false, 0.25, 0.05, "us_ca")
		default: // teaching_psych
			return resReciprocity(false, 0.20, 0.10, "us_ca")
		}

	case shared&ReciprocityBlocWashingtonAccord != 0 && cls == "engineering":
		return resReciprocity(false, 0.10, 0.20, "washington_accord")

	case shared&ReciprocityBlocGCC != 0:
		switch cls {
		case "eu_annex_v", "engineering":
			return resReciprocity(false, 0.10, 0.18, "gcc")
		case "law_bar":
			return resReciprocity(false, 0.25, 0.05, "gcc")
		case "teaching_psych":
			return resReciprocity(false, 0.15, 0.12, "gcc")
		default: // pilot, drivers
			return resReciprocity(false, 0.10, 0.15, "gcc")
		}

	case shared&ReciprocityBlocASEAN_MRA != 0:
		switch cls {
		case "eu_annex_v":
			return resReciprocity(false, 0.15, 0.12, "asean_mra")
		case "engineering", "pilot", "drivers":
			return resReciprocity(false, 0.15, 0.15, "asean_mra")
		case "law_bar":
			return resReciprocity(false, 0.35, 0.0, "asean_mra")
		default:
			return resReciprocity(false, 0.25, 0.05, "asean_mra")
		}

	case shared&ReciprocityBlocEAEU != 0:
		switch cls {
		case "eu_annex_v", "teaching_psych":
			return resReciprocity(false, 0.15, 0.15, "eaeu")
		case "engineering":
			return resReciprocity(false, 0.10, 0.18, "eaeu")
		case "law_bar":
			return resReciprocity(false, 0.25, 0.05, "eaeu")
		default: // pilot, drivers
			return resReciprocity(false, 0.10, 0.15, "eaeu")
		}

	case shared&ReciprocityBlocCAMES != 0:
		switch cls {
		case "eu_annex_v", "engineering", "teaching_psych":
			return resReciprocity(false, 0.10, 0.15, "cames")
		case "law_bar":
			return resReciprocity(false, 0.20, 0.10, "cames")
		default: // pilot, drivers
			return resReciprocity(false, 0.15, 0.15, "cames")
		}

	case shared&ReciprocityBlocMercosur != 0:
		switch cls {
		case "eu_annex_v", "engineering", "teaching_psych":
			return resReciprocity(false, 0.15, 0.15, "mercosur")
		case "law_bar":
			return resReciprocity(false, 0.25, 0.05, "mercosur")
		default: // pilot, drivers
			return resReciprocity(false, 0.15, 0.12, "mercosur")
		}
	}

	origFam := CountryEducationRegion(orig)
	workFam := CountryEducationRegion(work)
	isMedBoard := strings.EqualFold(strings.TrimSpace(itemIDOrTag), "medical_board_license")
	if (origFam != EduRegionGlobal && origFam == workFam) || (shared&ReciprocityBlocEHEALisbon != 0) {
		switch cls {
		case "eu_annex_v":
			r := resReciprocity(false, 0.25, 0.05, "same_family")
			if isMedBoard {
				r.RequiresHostB2 = true
				r.AdaptationMonths = 6
			}
			return r
		case "engineering", "teaching_psych":
			return resReciprocity(false, 0.25, 0.05, "same_family")
		case "law_bar":
			r := resReciprocity(false, 0.35, 0.0, "same_family")
			r.RequiresHostB2 = true
			r.AdaptationMonths = 3
			return r
		case "pilot":
			return resReciprocity(false, 0.15, 0.15, "same_family")
		default: // drivers
			return resReciprocity(false, 0.25, 0.10, "same_family")
		}
	}

	switch cls {
	case "eu_annex_v":
		r := resReciprocity(false, 0.50, -0.10, "cross_system")
		if isMedBoard {
			r.RequiresHostB2 = true
			r.AdaptationMonths = 12
		}
		return r
	case "engineering":
		return resReciprocity(false, 0.40, -0.05, "cross_system")
	case "law_bar":
		r := resReciprocity(false, 0.50, -0.12, "cross_system")
		r.RequiresHostB2 = true
		r.AdaptationMonths = 6
		return r
	case "teaching_psych":
		return resReciprocity(false, 0.45, -0.08, "cross_system")
	case "pilot":
		return resReciprocity(false, 0.15, 0.12, "cross_system")
	default: // drivers
		return resReciprocity(false, 0.35, 0.0, "cross_system")
	}
}
