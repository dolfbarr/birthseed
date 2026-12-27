package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// v2.17.0 G3: Jurisdiction-localized professional license exams, Competitive National Civil-Service Exams,
// Commodity-Indexed Wages & Cropland Revenues, and Foreign Relicensing Adaptation + Host-Language B2 Gate.

const (
	TagCivilServiceCertified = "civil_service_certified"
	CivilServiceCooldownMo   = 12
)

// CivilServiceExamDef describes a country's competitive national civil-service examination.
type CivilServiceExamDef struct {
	ID           string
	LocaleKey    string
	CountryISO3  string
	MinEducation float64
	FeeUSD       kernel.Amount // 2026 real USD minor units
	BaseOdds     float64
	RepBonus     float64
	MinAge       int
	MaxAge       int
}

// LicenseAdaptationState tracks a 3-12m supervised foreign medical/legal adaptation/bridging window.
type LicenseAdaptationState struct {
	ItemDefID   string      `json:"item_def_id"`
	TargetISO3  string      `json:"target_iso3"`
	MonthsLeft  int         `json:"months_left"`
	TotalMonths int         `json:"total_months"`
	StartedTick kernel.Tick `json:"started_tick,omitempty"`
}

// LocalizedLicenseExamKey returns the jurisdiction-specific locale key for medical, legal, or teaching board exams.
func LocalizedLicenseExamKey(itemDefID, iso3 string) string {
	c := strings.ToUpper(strings.TrimSpace(iso3))
	switch itemDefID {
	case "medical_board_license":
		switch c {
		case "USA":
			return "modern.license_exam.usmle"
		case "CAN":
			return "modern.license_exam.mccqe"
		case "GBR":
			return "modern.license_exam.plab"
		case "DEU", "AUT":
			return "modern.license_exam.approbation"
		case "JPN":
			return "modern.license_exam.ishi_kokka"
		case "RUS":
			return "modern.license_exam.rus_med_accred"
		default:
			return "modern.item.medical_board_license"
		}
	case "bar_exam_license":
		switch c {
		case "USA":
			return "modern.license_exam.ube"
		case "DEU":
			return "modern.license_exam.staatsexamen"
		case "GBR":
			return "modern.license_exam.sqe"
		case "JPN":
			return "modern.license_exam.shiho_shiken"
		case "FRA":
			return "modern.license_exam.crfpa"
		case "RUS":
			return "modern.license_exam.rus_advokat"
		default:
			return "modern.item.bar_exam_license"
		}
	case "teaching_license":
		switch c {
		case "USA":
			return "modern.license_exam.praxis"
		case "GBR":
			return "modern.license_exam.qts"
		case "DEU":
			return "modern.license_exam.lehramt"
		case "FRA":
			return "modern.license_exam.capes"
		case "JPN":
			return "modern.license_exam.kyoin_menkyo"
		default:
			return "modern.item.teaching_license"
		}
	default:
		return "modern.item." + itemDefID
	}
}

// CivilServiceExamForISO returns the authentic competitive national civil-service examination for iso3.
func CivilServiceExamForISO(iso3 string) CivilServiceExamDef {
	c := strings.ToUpper(strings.TrimSpace(iso3))
	switch c {
	case "CHN":
		return CivilServiceExamDef{
			ID: "guokao", LocaleKey: "modern.civil_exam.guokao", CountryISO3: c,
			MinEducation: 52, FeeUSD: 5_000, BaseOdds: 0.035, RepBonus: 8, MinAge: 18, MaxAge: 40,
		}
	case "IND":
		return CivilServiceExamDef{
			ID: "upsc", LocaleKey: "modern.civil_exam.upsc", CountryISO3: c,
			MinEducation: 55, FeeUSD: 3_000, BaseOdds: 0.015, RepBonus: 10, MinAge: 21, MaxAge: 37,
		}
	case "KOR":
		return CivilServiceExamDef{
			ID: "kr_grade5", LocaleKey: "modern.civil_exam.kr_grade5", CountryISO3: c,
			MinEducation: 54, FeeUSD: 6_000, BaseOdds: 0.045, RepBonus: 8, MinAge: 20, MaxAge: 45,
		}
	case "FRA":
		return CivilServiceExamDef{
			ID: "insp", LocaleKey: "modern.civil_exam.insp", CountryISO3: c,
			MinEducation: 58, FeeUSD: 12_000, BaseOdds: 0.08, RepBonus: 9, MinAge: 21, MaxAge: 45,
		}
	case "USA":
		return CivilServiceExamDef{
			ID: "us_fso", LocaleKey: "modern.civil_exam.us_fso", CountryISO3: c,
			MinEducation: 52, FeeUSD: 15_000, BaseOdds: 0.14, RepBonus: 7, MinAge: 20, MaxAge: 59,
		}
	case "JPN":
		return CivilServiceExamDef{
			ID: "kokka_komuin", LocaleKey: "modern.civil_exam.kokka_komuin", CountryISO3: c,
			MinEducation: 54, FeeUSD: 8_000, BaseOdds: 0.12, RepBonus: 8, MinAge: 21, MaxAge: 40,
		}
	default:
		return CivilServiceExamDef{
			ID: "national_civil_service", LocaleKey: "modern.civil_exam.generic", CountryISO3: c,
			MinEducation: 48, FeeUSD: 8_000, BaseOdds: 0.18, RepBonus: 6, MinAge: 20, MaxAge: 50,
		}
	}
}

// CivilServiceTagForISO returns the country-scoped civil-service pass credential tag.
func CivilServiceTagForISO(iso3 string) string {
	return "civil_service_passed:" + strings.ToUpper(strings.TrimSpace(iso3))
}

// IsCommodityIndexedTrack reports whether wages on trackID/sectorID move dynamically with live commodity cycles.
func IsCommodityIndexedTrack(trackID, sectorID string) bool {
	switch trackID {
	case "agritech", "mining", "energy":
		return true
	}
	return sectorID == "energy"
}

// CommodityCycleMultiplier computes a bounded [0.80, 1.25] (±15-25%) live multiplier from the global
// AssetClassCommodity market price and active ShockEnergy regime.
func CommodityCycleMultiplier(ws *kernel.WorldState, comps *kernel.ComponentRegistry, countryID kernel.EntityID) float64 {
	if ws == nil || comps == nil {
		return 1.0
	}
	const commodityBaselineMinor = 9_500.0
	mult := 1.0
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mEnt := ws.Entities.Get(mid)
		if mEnt == nil || !mEnt.Alive {
			continue
		}
		mc, ok, _ := kernel.BorrowComponent[MarketComponent](mEnt, comps, CompMarket)
		if !ok || mc.AssetClass != AssetClassCommodity || mc.Price <= 0 {
			continue
		}
		ratio := float64(mc.Price) / commodityBaselineMinor
		// Dampen extreme multi-decade drift smoothly around 1.0 into [-0.20, +0.20] cycle band.
		delta := kernel.Clamp((ratio-1.0)*0.45, -0.20, 0.20)
		mult += delta
		break
	}
	if countryID != 0 {
		if _, mr, okMR := FindMacroRegime(ws, comps); okMR {
			if _, hasEnergy := HasActiveShock(mr, ShockEnergy, countryID); hasEnergy {
				mult += 0.12
			}
		}
	}
	return kernel.Clamp(mult, 0.80, 1.25)
}

// ApplyCommodityCycleToAmount scales amt by CommodityCycleMultiplier using 128-bit MulDiv.
func ApplyCommodityCycleToAmount(amt kernel.Amount, mult float64) kernel.Amount {
	if amt <= 0 || math.Abs(mult-1.0) < 1e-6 {
		return amt
	}
	bps := int64(math.Round(kernel.Clamp(mult, 0.80, 1.25) * 10_000.0))
	scaled, err := kernel.MulDiv(amt, bps, 10_000)
	if err != nil || scaled <= 0 {
		return amt
	}
	return scaled
}

// HasHostLanguageB2 reports whether fluencies meet >= B2 (60.0) in any primary language of targetISO3.
func HasHostLanguageB2(fluencies map[string]float64, targetISO3 string) bool {
	prof := CountryLanguageProfileForISO(targetISO3)
	if len(prof.PrimaryLangs) == 0 {
		return true
	}
	for _, lang := range prof.PrimaryLangs {
		if fluencies[lang] >= 60.0 {
			return true
		}
	}
	return false
}

// ForeignRelicensingAdaptationPolicy determines whether foreign recertification of medical/legal itemDefID
// requires host-language B2 fluency and a 3-12m supervised adaptation/bridging window.
func ForeignRelicensingAdaptationPolicy(originISO, workISO, itemDefID string) (requiresB2 bool, adaptationMonths int) {
	rec := EvaluateLicenseReciprocity(originISO, workISO, itemDefID)
	if rec.AutomaticRecognition || rec.SameCountry {
		return false, 0
	}
	id := strings.ToLower(strings.TrimSpace(itemDefID))
	isMedical := id == "medical_board_license"
	isLegal := id == "bar_exam_license" || id == "judicial_exam_license" || id == "notary_license"
	if !isMedical && !isLegal {
		return false, 0
	}
	switch rec.BlocKey {
	case "cross_system":
		if isMedical {
			return true, 12
		}
		return true, 6
	case "same_family":
		if isMedical {
			return true, 6
		}
		return true, 3
	default:
		// Regional MRA / reciprocal bloc with partial exam (e.g. US-CA, TTMRA, GCC, ASEAN, EAEU): short 3m bridge.
		return false, 3
	}
}
