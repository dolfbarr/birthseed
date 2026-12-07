package modern

import (
	"math"
	"slices"
	"strings"

	"worldline/internal/kernel"
)

// ReligionID identifies one of the 12 canonical macro religious/worldview affiliations (RELIGION_BELIEF_SPEC §1.1).
type ReligionID string

const (
	ReligionCatholic       ReligionID = "catholic"
	ReligionProtestant     ReligionID = "protestant"
	ReligionOrthodox       ReligionID = "orthodox"
	ReligionSunniIslam     ReligionID = "sunni_islam"
	ReligionShiaIslam      ReligionID = "shia_islam"
	ReligionHindu          ReligionID = "hindu"
	ReligionBuddhist       ReligionID = "buddhist"
	ReligionJewish         ReligionID = "jewish"
	ReligionSikh           ReligionID = "sikh"
	ReligionShintoFolk     ReligionID = "shinto_folk"
	ReligionIndigenousTrad ReligionID = "indigenous_traditional"
	ReligionUnaffiliated   ReligionID = "unaffiliated"
)

// ReligiosityLevel separates nominal cultural affiliation from active behavioral observance (§1.2).
type ReligiosityLevel string

const (
	ReligiositySecular   ReligiosityLevel = "secular"
	ReligiosityCultural  ReligiosityLevel = "cultural"
	ReligiosityObservant ReligiosityLevel = "observant"
	ReligiosityDevout    ReligiosityLevel = "devout"
)

// Storylet IDs for v0.13.1 identity, law exposure, and worldview crossroads.
const (
	StoryletBeliefWorldviewCrossroads       = "belief_worldview_crossroads"
	StoryletFamilyBeliefConversation        = "family_belief_conversation"
	StoryletRomanceInterfaithMarriage       = "romance_interfaith_marriage"
	StoryletIdentityExpressionCitation      = "identity_expression_citation"
	StoryletIdentityPoliceInvestigationWarn = "identity_police_investigation_warning"
)

// ChurchTaxBase classifies statutory public-law church tax assessment bases (§3.4A).
type ChurchTaxBase uint8

const (
	ChurchTaxNone          ChurchTaxBase = iota
	ChurchTaxOfPIT                       // DEU: 8% or 9% of assessed PIT
	ChurchTaxOfGross                     // AUT, CHE, FIN, SWE, DNK: bps of gross income
	ChurchTaxAllocatedOnly               // ISL: 0% extra surcharge
)

type ReligionWeight struct {
	ID  ReligionID `json:"id"`
	Bps uint16     `json:"bps"` // sums strictly to 10_000
}

type ReligiosityDist struct {
	SecularBps   uint16 `json:"secular_bps"`
	CulturalBps  uint16 `json:"cultural_bps"`
	ObservantBps uint16 `json:"observant_bps"`
	DevoutBps    uint16 `json:"devout_bps"` // sums strictly to 10_000
}

type ChurchTaxRule struct {
	CountryISO3    string        `json:"country_iso3"`
	Base           ChurchTaxBase `json:"base"`
	RateBps        uint16        `json:"rate_bps"`
	AltRateBps     uint16        `json:"alt_rate_bps"`
	AltCitySlugs   []string      `json:"alt_city_slugs,omitempty"`
	TaxedReligions []ReligionID  `json:"taxed_religions"`
	ExitFeeUSD     kernel.Amount `json:"exit_fee_usd"` // real USD minor units (e.g. 3300 = $33)
	LocaleNameKey  string        `json:"locale_name_key"`
}

type CountryReligionProfile struct {
	ISO3               string           `json:"iso3"`
	Affiliations       []ReligionWeight `json:"affiliations"`
	Religiosity        ReligiosityDist  `json:"religiosity"`
	InterfaithRateBps  uint16           `json:"interfaith_rate_bps"`
	YouthSwitchBps     uint16           `json:"youth_switch_bps"`
	PluralPersonalLaw  bool             `json:"plural_personal_law,omitempty"`
	CivilInterfaithBar bool             `json:"civil_interfaith_bar,omitempty"`
	ChurchTax          *ChurchTaxRule   `json:"church_tax,omitempty"`
}

var allReligionsList = []ReligionID{
	ReligionCatholic, ReligionProtestant, ReligionOrthodox,
	ReligionSunniIslam, ReligionShiaIslam, ReligionHindu,
	ReligionBuddhist, ReligionJewish, ReligionSikh,
	ReligionShintoFolk, ReligionIndigenousTrad, ReligionUnaffiliated,
}

// AllCanonicalReligions returns the 12 canonical macro affiliations in deterministic order.
func AllCanonicalReligions() []ReligionID {
	out := make([]ReligionID, len(allReligionsList))
	copy(out, allReligionsList)
	return out
}

func pctToBps(pct int) uint16 {
	if pct <= 0 {
		return 0
	}
	if pct >= 100 {
		return 10_000
	}
	return uint16(pct) * 100
}

func rwPct(pairs ...any) []ReligionWeight {
	out := make([]ReligionWeight, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, ReligionWeight{
			ID:  pairs[i].(ReligionID),
			Bps: pctToBps(pairs[i+1].(int)),
		})
	}
	return out
}

func rwBps(pairs ...any) []ReligionWeight {
	out := make([]ReligionWeight, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		v := pairs[i+1].(int)
		if v < 0 {
			v = 0
		}
		if v > 10_000 {
			v = 10_000
		}
		out = append(out, ReligionWeight{
			ID:  pairs[i].(ReligionID),
			Bps: uint16(v),
		})
	}
	return out
}

type relArchSpec struct {
	dist       ReligiosityDist
	interfaith uint16
	youthSw    uint16
}

var religiosityArchs = map[string]relArchSpec{
	"R1": {dist: ReligiosityDist{5800, 3100, 800, 300}, interfaith: 3200, youthSw: 2800},
	"R2": {dist: ReligiosityDist{3600, 4400, 1400, 600}, interfaith: 2400, youthSw: 2000},
	"R3": {dist: ReligiosityDist{2000, 5400, 1900, 700}, interfaith: 1400, youthSw: 900},
	"R4": {dist: ReligiosityDist{1400, 3800, 3200, 1600}, interfaith: 1500, youthSw: 1200},
	"R5": {dist: ReligiosityDist{500, 2300, 4200, 3000}, interfaith: 800, youthSw: 700},
	"R6": {dist: ReligiosityDist{200, 1200, 3800, 4800}, interfaith: 200, youthSw: 100},
	"R7": {dist: ReligiosityDist{100, 800, 3600, 5500}, interfaith: 600, youthSw: 200},
}

func rpArch(iso3, arch string, aff []ReligionWeight) CountryReligionProfile {
	spec := religiosityArchs[arch]
	return CountryReligionProfile{
		ISO3:               iso3,
		Affiliations:       aff,
		Religiosity:        spec.dist,
		InterfaithRateBps:  spec.interfaith,
		YouthSwitchBps:     spec.youthSw,
		PluralPersonalLaw:  isPluralPersonalISO(iso3),
		CivilInterfaithBar: isCivilInterfaithBarISO(iso3),
		ChurchTax:          churchTaxRules[iso3],
	}
}

func rpCustom(iso3 string, aff []ReligionWeight, sec, cul, obs, dev int, intF, sw int) CountryReligionProfile {
	return CountryReligionProfile{
		ISO3:               iso3,
		Affiliations:       aff,
		Religiosity:        ReligiosityDist{pctToBps(sec), pctToBps(cul), pctToBps(obs), pctToBps(dev)},
		InterfaithRateBps:  pctToBps(intF),
		YouthSwitchBps:     pctToBps(sw),
		PluralPersonalLaw:  isPluralPersonalISO(iso3),
		CivilInterfaithBar: isCivilInterfaithBarISO(iso3),
		ChurchTax:          churchTaxRules[iso3],
	}
}

func isPluralPersonalISO(iso3 string) bool {
	switch iso3 {
	case "SGP", "MYS", "IND", "IDN", "ISR", "LBN", "PHL", "ARE", "BHR", "QAT":
		return true
	default:
		return false
	}
}

func isCivilInterfaithBarISO(iso3 string) bool {
	switch iso3 {
	case "ISR", "LBN", "IDN", "MYS", "SAU", "EGY", "PAK", "IRN":
		return true
	default:
		return false
	}
}

var churchTaxRules = map[string]*ChurchTaxRule{
	"DEU": {
		CountryISO3: "DEU", Base: ChurchTaxOfPIT, RateBps: 900, AltRateBps: 800,
		AltCitySlugs:   []string{"munich", "stuttgart"},
		TaxedReligions: []ReligionID{ReligionCatholic, ReligionProtestant, ReligionJewish},
		ExitFeeUSD:     3300, LocaleNameKey: "modern.tax.church.deu",
	},
	"AUT": {
		CountryISO3: "AUT", Base: ChurchTaxOfGross, RateBps: 100, AltRateBps: 100,
		TaxedReligions: []ReligionID{ReligionCatholic, ReligionProtestant},
		ExitFeeUSD:     0, LocaleNameKey: "modern.tax.church.aut",
	},
	"CHE": {
		CountryISO3: "CHE", Base: ChurchTaxOfGross, RateBps: 110, AltRateBps: 0,
		AltCitySlugs:   []string{"geneva", "lausanne"},
		TaxedReligions: []ReligionID{ReligionCatholic, ReligionProtestant},
		ExitFeeUSD:     0, LocaleNameKey: "modern.tax.church.che",
	},
	"FIN": {
		CountryISO3: "FIN", Base: ChurchTaxOfGross, RateBps: 150, AltRateBps: 150,
		TaxedReligions: []ReligionID{ReligionProtestant, ReligionOrthodox},
		ExitFeeUSD:     0, LocaleNameKey: "modern.tax.church.fin",
	},
	"SWE": {
		CountryISO3: "SWE", Base: ChurchTaxOfGross, RateBps: 105, AltRateBps: 105,
		TaxedReligions: []ReligionID{ReligionProtestant},
		ExitFeeUSD:     0, LocaleNameKey: "modern.tax.church.swe",
	},
	"DNK": {
		CountryISO3: "DNK", Base: ChurchTaxOfGross, RateBps: 87, AltRateBps: 87,
		TaxedReligions: []ReligionID{ReligionProtestant},
		ExitFeeUSD:     0, LocaleNameKey: "modern.tax.church.dnk",
	},
	"ISL": {
		CountryISO3: "ISL", Base: ChurchTaxAllocatedOnly, RateBps: 0, AltRateBps: 0,
		TaxedReligions: nil, ExitFeeUSD: 0, LocaleNameKey: "modern.tax.church.isl",
	},
}

const (
	rCat = ReligionCatholic
	rPro = ReligionProtestant
	rOrt = ReligionOrthodox
	rSun = ReligionSunniIslam
	rShi = ReligionShiaIslam
	rHin = ReligionHindu
	rBud = ReligionBuddhist
	rJew = ReligionJewish
	rSik = ReligionSikh
	rShf = ReligionShintoFolk
	rInd = ReligionIndigenousTrad
	rUna = ReligionUnaffiliated
)

var countryReligionProfiles = map[string]CountryReligionProfile{
	// Core 6 + Top 35 Curated (41)
	"USA": rpCustom("USA", rwPct(rPro, 42, rUna, 30, rCat, 20, rJew, 2, rOrt, 1, rSun, 1, rHin, 1, rBud, 1, rSik, 1, rInd, 1), 30, 32, 24, 14, 26, 24),
	"DEU": rpCustom("DEU", rwBps(rUna, 4770, rCat, 2300, rPro, 2100, rSun, 400, rOrt, 200, rShi, 100, rBud, 100, rJew, 30), 48, 35, 12, 5, 28, 29),
	"JPN": rpCustom("JPN", rwPct(rUna, 58, rBud, 36, rShf, 4, rPro, 1, rCat, 1), 52, 38, 8, 2, 30, 23),
	"SGP": rpCustom("SGP", rwBps(rBud, 3100, rUna, 1960, rSun, 1600, rPro, 1200, rShf, 900, rCat, 700, rHin, 500, rSik, 40), 22, 36, 27, 15, 18, 17),
	"TUR": rpCustom("TUR", rwBps(rSun, 8440, rUna, 800, rShi, 600, rOrt, 100, rJew, 30, rCat, 30), 10, 34, 42, 14, 4, 9),
	"NGA": rpCustom("NGA", rwBps(rSun, 4970, rPro, 3400, rCat, 1200, rShi, 200, rInd, 200, rUna, 30), 1, 7, 34, 58, 5, 2),
	"RUS": rpCustom("RUS", rwBps(rOrt, 7000, rUna, 1700, rSun, 1000, rPro, 100, rBud, 100, rCat, 50, rJew, 30, rInd, 20), 25, 53, 16, 6, 16, 10),
	"IND": rpCustom("IND", rwPct(rHin, 79, rSun, 13, rPro, 2, rSik, 2, rShi, 2, rBud, 1, rCat, 1), 2, 18, 44, 36, 2, 1),
	"CHN": rpCustom("CHN", rwPct(rUna, 52, rShf, 22, rBud, 18, rPro, 5, rSun, 2, rCat, 1), 60, 30, 8, 2, 25, 14),
	"IDN": rpCustom("IDN", rwPct(rSun, 87, rPro, 7, rCat, 3, rHin, 2, rBud, 1), 1, 7, 36, 56, 2, 1),
	"BRA": rpCustom("BRA", rwPct(rCat, 57, rPro, 27, rUna, 10, rInd, 6), 9, 33, 36, 22, 16, 18),
	"PAK": rpCustom("PAK", rwPct(rSun, 85, rShi, 11, rHin, 2, rPro, 1, rCat, 1), 1, 6, 33, 60, 1, 1),
	"BGD": rpCustom("BGD", rwBps(rSun, 8970, rHin, 800, rShi, 100, rBud, 100, rCat, 20, rPro, 10), 1, 9, 38, 52, 1, 1),
	"ETH": rpCustom("ETH", rwPct(rOrt, 44, rSun, 34, rPro, 19, rInd, 2, rCat, 1), 1, 7, 34, 58, 4, 3),
	"COD": rpCustom("COD", rwPct(rCat, 48, rPro, 44, rInd, 5, rSun, 2, rUna, 1), 1, 9, 36, 54, 8, 3),
	"MEX": rpCustom("MEX", rwPct(rCat, 78, rPro, 11, rUna, 10, rInd, 1), 10, 34, 38, 18, 12, 13),
	"PHL": rpCustom("PHL", rwPct(rCat, 79, rPro, 13, rSun, 6, rInd, 1, rUna, 1), 2, 14, 42, 42, 7, 4),
	"VNM": rpCustom("VNM", rwPct(rShf, 45, rUna, 30, rBud, 16, rCat, 7, rPro, 2), 30, 46, 18, 6, 20, 8),
	"EGY": rpCustom("EGY", rwPct(rSun, 90, rOrt, 9, rUna, 1), 1, 9, 38, 52, 1, 1),
	"IRN": rpCustom("IRN", rwPct(rShi, 87, rSun, 10, rUna, 2, rOrt, 1), 16, 34, 32, 18, 2, 6),
	"GBR": rpCustom("GBR", rwPct(rUna, 40, rPro, 34, rCat, 13, rSun, 6, rHin, 2, rOrt, 2, rSik, 1, rJew, 1, rBud, 1), 44, 38, 12, 6, 32, 26),
	"FRA": rpCustom("FRA", rwPct(rUna, 47, rCat, 36, rSun, 9, rPro, 4, rOrt, 1, rJew, 1, rBud, 1, rShi, 1), 50, 34, 11, 5, 30, 28),
	"ITA": rpCustom("ITA", rwPct(rCat, 68, rUna, 22, rSun, 4, rOrt, 3, rPro, 2, rBud, 1), 26, 46, 20, 8, 18, 22),
	"ESP": rpCustom("ESP", rwPct(rCat, 53, rUna, 41, rSun, 3, rPro, 2, rOrt, 1), 42, 38, 14, 6, 26, 35),
	"POL": rpCustom("POL", rwPct(rCat, 84, rUna, 14, rOrt, 1, rPro, 1), 16, 38, 32, 14, 10, 18),
	"UKR": rpCustom("UKR", rwPct(rOrt, 72, rUna, 12, rCat, 11, rPro, 4, rSun, 1), 18, 48, 24, 10, 15, 10),
	"CAN": rpCustom("CAN", rwPct(rUna, 35, rCat, 30, rPro, 22, rSun, 5, rHin, 2, rSik, 2, rOrt, 2, rBud, 1, rJew, 1), 38, 36, 18, 8, 30, 26),
	"AUS": rpCustom("AUS", rwPct(rUna, 42, rCat, 22, rPro, 22, rSun, 3, rHin, 3, rBud, 3, rOrt, 3, rSik, 1, rJew, 1), 44, 35, 14, 7, 32, 27),
	"ZAF": rpCustom("ZAF", rwPct(rPro, 78, rInd, 8, rCat, 7, rUna, 4, rSun, 2, rHin, 1), 6, 22, 42, 30, 12, 6),
	"KEN": rpCustom("KEN", rwPct(rPro, 63, rCat, 21, rSun, 11, rUna, 2, rInd, 1, rOrt, 1, rHin, 1), 2, 10, 38, 50, 7, 3),
	"MYS": rpCustom("MYS", rwBps(rSun, 6350, rBud, 1850, rHin, 600, rPro, 500, rCat, 400, rUna, 200, rShf, 60, rInd, 40), 4, 20, 40, 36, 5, 3),
	"KAZ": rpCustom("KAZ", rwPct(rSun, 76, rOrt, 19, rUna, 3, rCat, 1, rPro, 1), 18, 52, 22, 8, 12, 5),
	"BEL": rpCustom("BEL", rwPct(rUna, 56, rCat, 34, rSun, 6, rPro, 2, rOrt, 1, rJew, 1), 56, 31, 9, 4, 30, 29),
	"CHE": rpCustom("CHE", rwBps(rUna, 3575, rCat, 3100, rPro, 2000, rSun, 600, rOrt, 500, rHin, 100, rBud, 100, rJew, 25), 40, 40, 14, 6, 30, 26),
	"ISR": rpCustom("ISR", rwPct(rJew, 74, rSun, 18, rUna, 4, rShi, 2, rOrt, 1, rCat, 1), 36, 30, 21, 13, 2, 4),
	"ARE": rpCustom("ARE", rwPct(rSun, 65, rShi, 10, rCat, 9, rHin, 7, rPro, 4, rBud, 3, rUna, 2), 5, 20, 42, 33, 6, 2),
	"SAU": rpCustom("SAU", rwPct(rSun, 82, rShi, 12, rCat, 2, rHin, 2, rPro, 1, rBud, 1), 1, 8, 36, 55, 1, 1),
	"QAT": rpCustom("QAT", rwPct(rSun, 60, rHin, 15, rCat, 10, rShi, 7, rPro, 4, rBud, 3, rUna, 1), 4, 18, 42, 36, 5, 2),
	"KOR": rpCustom("KOR", rwPct(rUna, 51, rPro, 20, rBud, 17, rCat, 11, rShf, 1), 52, 24, 16, 8, 28, 37),
	"CZE": rpCustom("CZE", rwPct(rUna, 82, rCat, 14, rPro, 2, rOrt, 1, rBud, 1), 76, 17, 5, 2, 35, 32),
	"LBN": rpCustom("LBN", rwPct(rShi, 36, rSun, 31, rCat, 23, rOrt, 9, rPro, 1), 6, 26, 40, 28, 5, 3),

	// Remaining 145 Countries
	// A. North America (1)
	"PRI": rpArch("PRI", "R4", rwPct(rCat, 56, rPro, 33, rUna, 10, rInd, 1)),

	// B. Europe (36)
	"ALB": rpArch("ALB", "R2", rwPct(rSun, 46, rUna, 28, rCat, 10, rOrt, 10, rShi, 6)),
	"AND": rpArch("AND", "R2", rwPct(rCat, 88, rUna, 9, rSun, 2, rPro, 1)),
	"ARM": rpArch("ARM", "R3", rwPct(rOrt, 95, rUna, 3, rCat, 1, rPro, 1)),
	"AUT": rpArch("AUT", "R2", rwPct(rCat, 50, rUna, 31, rSun, 8, rOrt, 6, rPro, 4, rShi, 1)),
	"AZE": rpArch("AZE", "R2", rwPct(rShi, 65, rSun, 30, rOrt, 3, rUna, 2)),
	"BGR": rpArch("BGR", "R2", rwPct(rOrt, 65, rUna, 22, rSun, 10, rPro, 2, rCat, 1)),
	"BIH": rpArch("BIH", "R3", rwPct(rSun, 51, rOrt, 31, rCat, 15, rUna, 3)),
	"BLR": rpArch("BLR", "R2", rwPct(rOrt, 72, rUna, 16, rCat, 10, rPro, 1, rSun, 1)),
	"CYP": rpArch("CYP", "R3", rwPct(rOrt, 72, rSun, 22, rCat, 3, rUna, 2, rPro, 1)),
	"DNK": rpArch("DNK", "R1", rwPct(rPro, 70, rUna, 23, rSun, 5, rCat, 1, rOrt, 1)),
	"EST": rpArch("EST", "R1", rwPct(rUna, 64, rOrt, 20, rPro, 13, rCat, 1, rSun, 1, rInd, 1)),
	"FIN": rpArch("FIN", "R1", rwPct(rPro, 63, rUna, 33, rOrt, 2, rSun, 2)),
	"GEO": rpArch("GEO", "R3", rwPct(rOrt, 83, rSun, 9, rUna, 4, rShi, 2, rCat, 1, rPro, 1)),
	"GRC": rpArch("GRC", "R3", rwPct(rOrt, 82, rUna, 12, rSun, 4, rCat, 1, rPro, 1)),
	"HRV": rpArch("HRV", "R3", rwPct(rCat, 79, rUna, 14, rOrt, 4, rSun, 2, rPro, 1)),
	"HUN": rpArch("HUN", "R2", rwPct(rCat, 44, rUna, 39, rPro, 16, rOrt, 1)),
	"IRL": rpArch("IRL", "R2", rwPct(rCat, 69, rUna, 19, rPro, 6, rOrt, 3, rSun, 2, rHin, 1)),
	"ISL": rpArch("ISL", "R1", rwPct(rPro, 69, rUna, 25, rCat, 4, rInd, 1, rSun, 1)),
	"LIE": rpArch("LIE", "R2", rwPct(rCat, 70, rUna, 15, rPro, 8, rSun, 6, rOrt, 1)),
	"LTU": rpArch("LTU", "R2", rwPct(rCat, 74, rUna, 20, rOrt, 4, rPro, 1, rSun, 1)),
	"LUX": rpArch("LUX", "R1", rwPct(rCat, 52, rUna, 38, rPro, 4, rSun, 3, rOrt, 3)),
	"LVA": rpArch("LVA", "R2", rwPct(rPro, 36, rCat, 22, rUna, 21, rOrt, 20, rSun, 1)),
	"MCO": rpArch("MCO", "R2", rwPct(rCat, 78, rUna, 15, rPro, 4, rJew, 2, rOrt, 1)),
	"MDA": rpArch("MDA", "R3", rwPct(rOrt, 90, rUna, 6, rPro, 3, rCat, 1)),
	"MKD": rpArch("MKD", "R3", rwPct(rOrt, 61, rSun, 34, rUna, 4, rCat, 1)),
	"MLT": rpArch("MLT", "R4", rwPct(rCat, 83, rUna, 9, rSun, 4, rOrt, 2, rPro, 1, rHin, 1)),
	"MNE": rpArch("MNE", "R3", rwPct(rOrt, 71, rSun, 20, rUna, 5, rCat, 4)),
	"NLD": rpArch("NLD", "R1", rwPct(rUna, 58, rCat, 16, rPro, 14, rSun, 6, rHin, 2, rBud, 1, rOrt, 1, rShi, 1, rJew, 1)),
	"NOR": rpArch("NOR", "R1", rwPct(rPro, 65, rUna, 26, rSun, 4, rCat, 3, rOrt, 1, rBud, 1)),
	"PRT": rpArch("PRT", "R2", rwPct(rCat, 80, rUna, 15, rPro, 3, rOrt, 1, rSun, 1)),
	"ROU": rpArch("ROU", "R3", rwPct(rOrt, 84, rPro, 7, rCat, 5, rUna, 3, rSun, 1)),
	"SMR": rpArch("SMR", "R2", rwPct(rCat, 89, rUna, 9, rPro, 1, rOrt, 1)),
	"SRB": rpArch("SRB", "R3", rwPct(rOrt, 82, rUna, 8, rCat, 4, rSun, 4, rPro, 2)),
	"SVK": rpArch("SVK", "R2", rwPct(rCat, 60, rUna, 30, rPro, 8, rOrt, 2)),
	"SVN": rpArch("SVN", "R2", rwPct(rCat, 66, rUna, 27, rSun, 3, rOrt, 3, rPro, 1)),
	"SWE": rpArch("SWE", "R1", rwPct(rPro, 53, rUna, 35, rSun, 7, rCat, 2, rOrt, 2, rShi, 1)),

	// C. East & Central Asia (9)
	"HKG": rpArch("HKG", "R1", rwPct(rUna, 52, rPro, 14, rShf, 13, rBud, 11, rCat, 5, rSun, 4, rHin, 1)),
	"KGZ": rpArch("KGZ", "R3", rwPct(rSun, 88, rOrt, 8, rUna, 3, rPro, 1)),
	"MAC": rpArch("MAC", "R1", rwPct(rUna, 44, rShf, 24, rBud, 20, rCat, 8, rPro, 2, rSun, 1, rHin, 1)),
	"MNG": rpArch("MNG", "R2", rwPct(rBud, 52, rUna, 41, rSun, 3, rInd, 3, rPro, 1)),
	"PRK": rpArch("PRK", "R1", rwPct(rUna, 71, rShf, 16, rInd, 10, rBud, 2, rPro, 1)),
	"TJK": rpArch("TJK", "R3", rwPct(rSun, 94, rShi, 4, rOrt, 1, rUna, 1)),
	"TKM": rpArch("TKM", "R3", rwPct(rSun, 93, rOrt, 5, rUna, 2)),
	"TWN": rpArch("TWN", "R2", rwPct(rShf, 36, rBud, 29, rUna, 27, rPro, 6, rCat, 2)),
	"UZB": rpArch("UZB", "R3", rwPct(rSun, 92, rOrt, 4, rShi, 2, rUna, 2)),

	// D. South & Southeast Asia (11)
	"AFG": rpArch("AFG", "R6", rwPct(rSun, 85, rShi, 14, rSik, 1)),
	"BRN": rpArch("BRN", "R6", rwPct(rSun, 81, rBud, 7, rCat, 5, rPro, 4, rUna, 2, rInd, 1)),
	"BTN": rpArch("BTN", "R4", rwPct(rBud, 75, rHin, 23, rPro, 1, rInd, 1)),
	"KHM": rpArch("KHM", "R4", rwPct(rBud, 96, rSun, 2, rPro, 1, rInd, 1)),
	"LAO": rpArch("LAO", "R4", rwPct(rBud, 65, rInd, 31, rPro, 2, rCat, 1, rUna, 1)),
	"LKA": rpArch("LKA", "R5", rwPct(rBud, 70, rHin, 13, rSun, 10, rCat, 6, rPro, 1)),
	"MDV": rpArch("MDV", "R6", rwPct(rSun, 98, rHin, 1, rBud, 1)),
	"MMR": rpArch("MMR", "R5", rwPct(rBud, 88, rPro, 5, rSun, 4, rCat, 1, rHin, 1, rInd, 1)),
	"NPL": rpArch("NPL", "R5", rwPct(rHin, 81, rBud, 8, rSun, 5, rInd, 4, rPro, 2)),
	"THA": rpArch("THA", "R4", rwPct(rBud, 93, rSun, 5, rPro, 1, rCat, 1)),
	"TLS": rpArch("TLS", "R5", rwPct(rCat, 97, rPro, 2, rSun, 1)),

	// E. MENA (14)
	"BHR": rpArch("BHR", "R6", rwPct(rShi, 48, rSun, 26, rHin, 10, rCat, 9, rPro, 4, rBud, 2, rUna, 1)),
	"DZA": rpArch("DZA", "R6", rwPct(rSun, 98, rUna, 1, rCat, 1)),
	"IRQ": rpArch("IRQ", "R6", rwPct(rShi, 62, rSun, 35, rCat, 1, rOrt, 1, rInd, 1)),
	"JOR": rpArch("JOR", "R6", rwPct(rSun, 95, rOrt, 3, rCat, 1, rUna, 1)),
	"KWT": rpArch("KWT", "R6", rwPct(rSun, 56, rShi, 20, rCat, 10, rHin, 8, rPro, 4, rBud, 2)),
	"LBY": rpArch("LBY", "R6", rwPct(rSun, 97, rOrt, 2, rCat, 1)),
	"MAR": rpArch("MAR", "R6", rwPct(rSun, 98, rUna, 1, rCat, 1)),
	"MRT": rpArch("MRT", "R6", rwPct(rSun, 100)),
	"OMN": rpArch("OMN", "R6", rwPct(rSun, 80, rShi, 6, rHin, 6, rCat, 4, rPro, 2, rBud, 1, rUna, 1)),
	"PSE": rpArch("PSE", "R6", rwPct(rSun, 97, rOrt, 2, rCat, 1)),
	"SDN": rpArch("SDN", "R6", rwPct(rSun, 92, rPro, 3, rInd, 3, rCat, 2)),
	"SYR": rpArch("SYR", "R6", rwPct(rSun, 74, rShi, 15, rOrt, 7, rCat, 3, rUna, 1)),
	"TUN": rpArch("TUN", "R4", rwPct(rSun, 97, rUna, 2, rCat, 1)),
	"YEM": rpArch("YEM", "R6", rwPct(rSun, 64, rShi, 35, rHin, 1)),

	// F. Latin America, Caribbean & Oceania (38)
	"ARG": rpArch("ARG", "R2", rwPct(rCat, 63, rUna, 20, rPro, 15, rJew, 1, rSun, 1)),
	"ATG": rpArch("ATG", "R4", rwPct(rPro, 76, rUna, 12, rCat, 8, rInd, 4)),
	"BHS": rpArch("BHS", "R4", rwPct(rPro, 78, rCat, 12, rUna, 8, rInd, 2)),
	"BLZ": rpArch("BLZ", "R4", rwPct(rCat, 40, rPro, 38, rUna, 19, rInd, 2, rHin, 1)),
	"BOL": rpArch("BOL", "R4", rwPct(rCat, 70, rPro, 19, rUna, 8, rInd, 3)),
	"BRB": rpArch("BRB", "R4", rwPct(rPro, 71, rUna, 21, rCat, 4, rInd, 3, rSun, 1)),
	"CHL": rpArch("CHL", "R2", rwPct(rCat, 54, rUna, 29, rPro, 16, rInd, 1)),
	"COL": rpArch("COL", "R4", rwPct(rCat, 71, rPro, 18, rUna, 10, rInd, 1)),
	"CRI": rpArch("CRI", "R4", rwPct(rCat, 53, rPro, 25, rUna, 21, rInd, 1)),
	"CUB": rpArch("CUB", "R1", rwPct(rCat, 55, rUna, 25, rInd, 14, rPro, 6)),
	"DMA": rpArch("DMA", "R4", rwPct(rCat, 58, rPro, 32, rUna, 8, rInd, 2)),
	"DOM": rpArch("DOM", "R4", rwPct(rCat, 54, rPro, 28, rUna, 16, rInd, 2)),
	"ECU": rpArch("ECU", "R4", rwPct(rCat, 74, rPro, 15, rUna, 10, rInd, 1)),
	"FJI": rpArch("FJI", "R4", rwPct(rPro, 56, rHin, 28, rCat, 9, rSun, 6, rUna, 1)),
	"GRD": rpArch("GRD", "R4", rwPct(rPro, 52, rCat, 36, rUna, 9, rInd, 3)),
	"GTM": rpArch("GTM", "R5", rwPct(rCat, 45, rPro, 43, rUna, 10, rInd, 2)),
	"GUY": rpArch("GUY", "R4", rwPct(rPro, 54, rHin, 25, rCat, 7, rSun, 7, rUna, 5, rInd, 2)),
	"HND": rpArch("HND", "R5", rwPct(rCat, 44, rPro, 44, rUna, 11, rInd, 1)),
	"HTI": rpArch("HTI", "R5", rwPct(rCat, 55, rPro, 31, rInd, 10, rUna, 4)),
	"JAM": rpArch("JAM", "R4", rwPct(rPro, 69, rUna, 23, rInd, 6, rCat, 2)),
	"KNA": rpArch("KNA", "R4", rwPct(rPro, 78, rUna, 12, rCat, 6, rHin, 2, rInd, 2)),
	"LCA": rpArch("LCA", "R4", rwPct(rCat, 57, rPro, 34, rUna, 7, rInd, 2)),
	"NIC": rpArch("NIC", "R5", rwPct(rCat, 47, rPro, 39, rUna, 13, rInd, 1)),
	"NZL": rpArch("NZL", "R1", rwPct(rUna, 56, rPro, 23, rCat, 11, rHin, 3, rSun, 2, rInd, 2, rBud, 2, rSik, 1)),
	"PAN": rpArch("PAN", "R4", rwPct(rCat, 63, rPro, 26, rUna, 9, rInd, 1, rSun, 1)),
	"PER": rpArch("PER", "R4", rwPct(rCat, 74, rPro, 17, rUna, 8, rInd, 1)),
	"PNG": rpArch("PNG", "R5", rwPct(rPro, 70, rCat, 26, rInd, 3, rUna, 1)),
	"PRY": rpArch("PRY", "R4", rwPct(rCat, 84, rPro, 11, rUna, 4, rInd, 1)),
	"SLB": rpArch("SLB", "R5", rwPct(rPro, 76, rCat, 20, rInd, 3, rUna, 1)),
	"SLV": rpArch("SLV", "R5", rwPct(rCat, 45, rPro, 40, rUna, 14, rInd, 1)),
	"SUR": rpArch("SUR", "R4", rwPct(rPro, 26, rHin, 24, rCat, 23, rSun, 20, rInd, 4, rUna, 3)),
	"TON": rpArch("TON", "R5", rwPct(rPro, 82, rCat, 14, rUna, 2, rInd, 2)),
	"TTO": rpArch("TTO", "R4", rwPct(rPro, 37, rCat, 22, rHin, 18, rUna, 15, rSun, 5, rInd, 3)),
	"URY": rpArch("URY", "R1", rwPct(rUna, 44, rCat, 43, rPro, 11, rInd, 1, rJew, 1)),
	"VCT": rpArch("VCT", "R4", rwPct(rPro, 77, rUna, 11, rCat, 7, rInd, 5)),
	"VEN": rpArch("VEN", "R4", rwPct(rCat, 68, rPro, 22, rUna, 8, rInd, 2)),
	"VUT": rpArch("VUT", "R5", rwPct(rPro, 78, rCat, 13, rInd, 6, rUna, 3)),
	"WSM": rpArch("WSM", "R5", rwPct(rPro, 79, rCat, 19, rUna, 1, rInd, 1)),

	// G. Sub-Saharan Africa (36)
	"AGO": rpArch("AGO", "R7", rwPct(rCat, 54, rPro, 38, rInd, 5, rUna, 2, rSun, 1)),
	"BDI": rpArch("BDI", "R7", rwPct(rCat, 62, rPro, 28, rInd, 6, rSun, 3, rUna, 1)),
	"BEN": rpArch("BEN", "R7", rwPct(rSun, 28, rCat, 26, rPro, 23, rInd, 20, rUna, 3)),
	"BFA": rpArch("BFA", "R7", rwPct(rSun, 63, rCat, 20, rInd, 9, rPro, 7, rUna, 1)),
	"BWA": rpArch("BWA", "R5", rwPct(rPro, 72, rUna, 16, rCat, 7, rInd, 4, rSun, 1)),
	"CIV": rpArch("CIV", "R7", rwPct(rSun, 43, rCat, 19, rPro, 18, rUna, 15, rInd, 5)),
	"CMR": rpArch("CMR", "R7", rwPct(rCat, 38, rPro, 31, rSun, 24, rInd, 5, rUna, 2)),
	"COG": rpArch("COG", "R7", rwPct(rCat, 48, rPro, 41, rInd, 6, rUna, 3, rSun, 2)),
	"CPV": rpArch("CPV", "R4", rwPct(rCat, 77, rUna, 11, rPro, 10, rSun, 2)),
	"DJI": rpArch("DJI", "R6", rwPct(rSun, 94, rCat, 3, rOrt, 2, rPro, 1)),
	"GAB": rpArch("GAB", "R7", rwPct(rCat, 45, rPro, 36, rSun, 11, rInd, 5, rUna, 3)),
	"GHA": rpArch("GHA", "R7", rwPct(rPro, 61, rSun, 20, rCat, 11, rInd, 5, rUna, 3)),
	"GIN": rpArch("GIN", "R6", rwPct(rSun, 88, rCat, 6, rPro, 3, rInd, 3)),
	"GMB": rpArch("GMB", "R6", rwPct(rSun, 96, rCat, 3, rPro, 1)),
	"LBR": rpArch("LBR", "R7", rwPct(rPro, 78, rSun, 12, rCat, 7, rInd, 2, rUna, 1)),
	"LSO": rpArch("LSO", "R5", rwPct(rPro, 49, rCat, 43, rInd, 6, rUna, 2)),
	"MDG": rpArch("MDG", "R7", rwPct(rPro, 43, rCat, 37, rInd, 11, rUna, 6, rSun, 3)),
	"MLI": rpArch("MLI", "R6", rwPct(rSun, 94, rInd, 3, rCat, 2, rPro, 1)),
	"MOZ": rpArch("MOZ", "R7", rwPct(rPro, 33, rCat, 28, rSun, 19, rUna, 14, rInd, 6)),
	"MUS": rpArch("MUS", "R4", rwPct(rHin, 49, rCat, 26, rSun, 17, rPro, 6, rUna, 1, rBud, 1)),
	"MWI": rpArch("MWI", "R7", rwPct(rPro, 63, rCat, 17, rSun, 14, rUna, 3, rInd, 3)),
	"NAM": rpArch("NAM", "R5", rwPct(rPro, 74, rCat, 21, rInd, 3, rUna, 2)),
	"NER": rpArch("NER", "R6", rwPct(rSun, 98, rInd, 1, rPro, 1)),
	"RWA": rpArch("RWA", "R7", rwPct(rPro, 52, rCat, 41, rUna, 4, rSun, 2, rInd, 1)),
	"SEN": rpArch("SEN", "R6", rwPct(rSun, 96, rCat, 3, rInd, 1)),
	"SLE": rpArch("SLE", "R7", rwPct(rSun, 78, rPro, 14, rCat, 7, rInd, 1)),
	"SOM": rpArch("SOM", "R6", rwPct(rSun, 100)),
	"SSD": rpArch("SSD", "R7", rwPct(rCat, 37, rInd, 33, rPro, 24, rSun, 6)),
	"SWZ": rpArch("SWZ", "R5", rwPct(rPro, 82, rInd, 9, rCat, 6, rUna, 2, rSun, 1)),
	"SYC": rpArch("SYC", "R4", rwPct(rCat, 76, rPro, 11, rUna, 6, rHin, 5, rSun, 2)),
	"TCD": rpArch("TCD", "R7", rwPct(rSun, 54, rPro, 22, rCat, 20, rInd, 3, rUna, 1)),
	"TGO": rpArch("TGO", "R7", rwPct(rInd, 28, rPro, 26, rCat, 25, rSun, 18, rUna, 3)),
	"TZA": rpArch("TZA", "R7", rwPct(rPro, 37, rSun, 34, rCat, 25, rInd, 3, rUna, 1)),
	"UGA": rpArch("UGA", "R7", rwPct(rPro, 45, rCat, 39, rSun, 14, rInd, 1, rUna, 1)),
	"ZMB": rpArch("ZMB", "R7", rwPct(rPro, 75, rCat, 20, rInd, 2, rUna, 2, rSun, 1)),
	"ZWE": rpArch("ZWE", "R7", rwPct(rPro, 76, rUna, 10, rCat, 8, rInd, 5, rSun, 1)),
}

var heritageReligionConditional = map[string][]ReligionWeight{
	"SGP:malay":                   rwPct(rSun, 99, rUna, 1),
	"SGP:chinese_singaporean":     rwPct(rBud, 40, rUna, 26, rPro, 15, rShf, 12, rCat, 7),
	"SGP:tamil_south_indian":      rwPct(rHin, 57, rSun, 23, rCat, 7, rPro, 6, rSik, 5, rUna, 2),
	"MYS:malay":                   rwPct(rSun, 100),
	"MYS:borneo_orang_asli_bumi":  rwPct(rPro, 46, rCat, 28, rSun, 20, rInd, 6),
	"MYS:malaysian_chinese":       rwPct(rBud, 76, rPro, 9, rShf, 7, rUna, 5, rCat, 3),
	"MYS:tamil_south_indian":      rwPct(rHin, 85, rCat, 5, rPro, 4, rSun, 4, rSik, 2),
	"NGA:hausa_fulani":            rwPct(rSun, 95, rShi, 3, rPro, 2),
	"NGA:igbo":                    rwPct(rCat, 66, rPro, 31, rInd, 3),
	"NGA:yoruba":                  rwPct(rSun, 45, rPro, 38, rCat, 14, rInd, 3),
	"NGA:middle_belt_nigerian":    rwPct(rPro, 44, rSun, 32, rCat, 22, rInd, 2),
	"ISR:israeli_jewish":          rwPct(rJew, 97, rUna, 3),
	"ISR:israeli_arab":            rwPct(rSun, 83, rShi, 8, rOrt, 5, rCat, 4),
	"ISR:druze":                   rwPct(rShi, 100),
	"RUS:russian":                 rwPct(rOrt, 78, rUna, 21, rPro, 1),
	"RUS:volga_tatar":             rwPct(rSun, 84, rUna, 14, rOrt, 2),
	"RUS:bashkir":                 rwPct(rSun, 84, rUna, 14, rOrt, 2),
	"RUS:chechen":                 rwPct(rSun, 98, rUna, 2),
	"RUS:avar_dagestani":          rwPct(rSun, 98, rUna, 2),
	"DEU:german":                  rwPct(rUna, 53, rCat, 24, rPro, 22, rOrt, 1),
	"DEU:turkish":                 rwPct(rSun, 70, rShi, 15, rUna, 15),
	"DEU:levantine_arab":          rwPct(rSun, 80, rShi, 10, rUna, 6, rOrt, 4),
	"DEU:balkan_se_euro_diaspora": rwPct(rOrt, 42, rCat, 38, rUna, 20),
	"DEU:polish":                  rwPct(rCat, 78, rUna, 20, rPro, 2),
	"DEU:russian_aussiedler":      rwPct(rOrt, 45, rPro, 25, rUna, 30),
	"ARE:emirati_arab":            rwPct(rSun, 96, rShi, 4),
	"SAU:saudi_arab":              rwPct(rSun, 88, rShi, 12),
	"QAT:qatari_arab":             rwPct(rSun, 90, rShi, 10),
	"KWT:kuwaiti_arab":            rwPct(rSun, 70, rShi, 30),
	"BHR:bahraini_arab":           rwPct(rShi, 68, rSun, 32),
	"OMN:omani_arab":              rwPct(rSun, 95, rShi, 5),
	"BIH:bosniak":                 rwPct(rSun, 98, rUna, 2),
	"BIH:serb":                    rwPct(rOrt, 96, rUna, 4),
	"BIH:croat":                   rwPct(rCat, 96, rUna, 4),
	"LBN:maronite_lebanese":       rwPct(rCat, 98, rUna, 2),
	"LBN:sunni_lebanese":          rwPct(rSun, 98, rUna, 2),
	"LBN:shia_lebanese":           rwPct(rShi, 98, rUna, 2),
	"LBN:druze":                   rwPct(rShi, 100),
	"RUS:chuvash":                 rwPct(rOrt, 82, rUna, 15, rInd, 3),
	"RUS:other_peoples_russia":    rwPct(rOrt, 45, rBud, 20, rSun, 15, rUna, 12, rInd, 8),
	"NGA:ijaw_niger_delta":        rwPct(rPro, 62, rCat, 28, rInd, 9, rUna, 1),
	"EGY:coptic_egyptian":         rwPct(rOrt, 99, rUna, 1),
	"IND:urdu_indian_muslim":      rwPct(rSun, 88, rShi, 12),
	"PHL:moro_filipino":           rwPct(rSun, 98, rInd, 2),
	"CHN:uyghur":                  rwPct(rSun, 98, rUna, 2),
	"CHN:tibetan":                 rwPct(rBud, 98, rUna, 2),
	"CHN:hui":                     rwPct(rSun, 96, rUna, 4),
	"KAZ:kazakh":                  rwPct(rSun, 92, rUna, 8),
	"KAZ:russian":                 rwPct(rOrt, 80, rUna, 18, rPro, 2),
}

var cityReligionConditional = map[string][]ReligionWeight{
	"world:city:nga_kano":          rwPct(rSun, 95, rShi, 3, rPro, 2),
	"world:city:nga_enugu":         rwPct(rCat, 66, rPro, 31, rInd, 3),
	"world:city:nga_ibadan":        rwPct(rSun, 52, rPro, 34, rCat, 12, rInd, 2),
	"world:city:nga_abuja":         rwPct(rSun, 50, rPro, 35, rCat, 13, rInd, 2),
	"modern:city:lagos":            rwPct(rSun, 45, rPro, 38, rCat, 14, rInd, 3),
	"world:city:rus_kazan":         rwPct(rSun, 52, rOrt, 38, rUna, 10),
	"modern:city:berlin":           rwPct(rUna, 66, rPro, 14, rCat, 10, rSun, 7, rOrt, 3),
	"modern:city:frankfurt":        rwPct(rUna, 42, rCat, 24, rPro, 18, rSun, 11, rOrt, 5),
	"world:city:deu_munich":        rwPct(rCat, 40, rUna, 36, rPro, 14, rSun, 6, rOrt, 4),
	"world:city:deu_stuttgart":     rwPct(rUna, 42, rCat, 26, rPro, 22, rSun, 6, rOrt, 4),
	"world:city:deu_cologne":       rwPct(rCat, 34, rUna, 40, rPro, 14, rSun, 9, rOrt, 3),
	"world:city:idn_bali_denpasar": rwPct(rHin, 87, rSun, 10, rPro, 2, rCat, 1),
}

// CountryReligionProfileFor returns the exact 186-country affiliation and religiosity profile.
func CountryReligionProfileFor(iso3 string) (CountryReligionProfile, bool) {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	p, ok := countryReligionProfiles[code]
	return p, ok
}

// AllReligionProfileISO3s returns all 186 ISO3 codes covered by countryReligionProfiles in sorted order.
func AllReligionProfileISO3s() []string {
	out := make([]string, 0, len(countryReligionProfiles))
	for k := range countryReligionProfiles {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// HeritageReligionConditionalRow represents one heritage-conditioned religion table entry.
type HeritageReligionConditionalRow struct {
	ISO3        string
	EthnicityID string
	Weights     []ReligionWeight
}

// AllHeritageReligionConditionals returns all heritage_religion_conditionals sorted by (ISO3, EthnicityID).
func AllHeritageReligionConditionals() []HeritageReligionConditionalRow {
	out := make([]HeritageReligionConditionalRow, 0, len(heritageReligionConditional))
	for k, w := range heritageReligionConditional {
		iso, eth, ok := strings.Cut(k, ":")
		if !ok {
			continue
		}
		out = append(out, HeritageReligionConditionalRow{
			ISO3:        iso,
			EthnicityID: eth,
			Weights:     slices.Clone(w),
		})
	}
	slices.SortFunc(out, func(a, b HeritageReligionConditionalRow) int {
		if c := strings.Compare(a.ISO3, b.ISO3); c != 0 {
			return c
		}
		return strings.Compare(a.EthnicityID, b.EthnicityID)
	})
	return out
}

func drawReligionWeight(rng *kernel.RNG, weights []ReligionWeight) ReligionID {
	if len(weights) == 0 {
		return ReligionUnaffiliated
	}
	total := 0
	for _, w := range weights {
		total += int(w.Bps)
	}
	if total <= 0 {
		return weights[0].ID
	}
	pick := rng.IntN(total)
	cum := 0
	for _, w := range weights {
		cum += int(w.Bps)
		if pick < cum {
			return w.ID
		}
	}
	return weights[len(weights)-1].ID
}

func conditionalReligiosity(rng *kernel.RNG, rel ReligionID, unafShare float64, dist ReligiosityDist) ReligiosityLevel {
	sec := float64(dist.SecularBps) / 10000.0
	cul := float64(dist.CulturalBps) / 10000.0
	obs := float64(dist.ObservantBps) / 10000.0
	dev := float64(dist.DevoutBps) / 10000.0

	qSec := 0.82
	if unafShare > 0.001 {
		qSec = math.Min(0.82, sec/unafShare)
	}
	if rel == ReligionUnaffiliated {
		if rng.Float64() < qSec {
			return ReligiositySecular
		}
		return ReligiosityCultural
	}
	rSec := math.Max(0, sec-unafShare*qSec)
	rCul := math.Max(0, cul-unafShare*(1.0-qSec))
	sum := rSec + rCul + obs + dev
	if sum <= 0 {
		return ReligiosityCultural
	}
	roll := rng.Float64() * sum
	if roll < rSec {
		return ReligiositySecular
	}
	if roll < rSec+rCul {
		return ReligiosityCultural
	}
	if roll < rSec+rCul+obs {
		return ReligiosityObservant
	}
	return ReligiosityDevout
}

// SampleBirthReligion executes conditional two-step sampling guaranteeing unaffiliated never rolls observant/devout.
func SampleBirthReligion(rng *kernel.RNG, iso3, cityDefID, heritageID string) (ReligionID, ReligiosityLevel) {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	prof, ok := CountryReligionProfileFor(code)
	if !ok {
		return ReligionUnaffiliated, ReligiositySecular
	}
	aff := prof.Affiliations
	if heritageID != "" {
		if hWeights, okH := heritageReligionConditional[code+":"+heritageID]; okH && len(hWeights) > 0 {
			aff = hWeights
		} else if cityDefID != "" {
			if cWeights, okC := cityReligionConditional[cityDefID]; okC && len(cWeights) > 0 {
				aff = cWeights
			}
		}
	} else if cityDefID != "" {
		if cWeights, okC := cityReligionConditional[cityDefID]; okC && len(cWeights) > 0 {
			aff = cWeights
		}
	}

	rel := drawReligionWeight(rng, aff)
	unafShare := 0.0
	for _, w := range aff {
		if w.ID == ReligionUnaffiliated {
			unafShare += float64(w.Bps) / 10000.0
		}
	}
	relDist := prof.Religiosity
	if code == "ISR" && heritageID == "israeli_jewish" {
		relDist = ReligiosityDist{SecularBps: 4500, CulturalBps: 3300, ObservantBps: 1200, DevoutBps: 1000}
	}
	lvl := conditionalReligiosity(rng, rel, unafShare, relDist)
	if rel == ReligionUnaffiliated && (lvl == ReligiosityObservant || lvl == ReligiosityDevout) {
		lvl = ReligiosityCultural
	}
	return rel, lvl
}

func stepReligiosityLevel(lvl ReligiosityLevel, delta int) ReligiosityLevel {
	order := []ReligiosityLevel{ReligiositySecular, ReligiosityCultural, ReligiosityObservant, ReligiosityDevout}
	idx := 0
	for i, v := range order {
		if v == lvl {
			idx = i
			break
		}
	}
	idx += delta
	if idx < 0 {
		idx = 0
	}
	if idx >= len(order) {
		idx = len(order) - 1
	}
	return order[idx]
}

// SampleParentPairReligions generates correlated parent faith and observance pairs (§3.1A).
func SampleParentPairReligions(rng *kernel.RNG, iso3, cityDefID, motherHeritageID string) (r1, r2 ReligionID, o1, o2 ReligiosityLevel) {
	r1, o1 = SampleBirthReligion(rng, iso3, cityDefID, motherHeritageID)
	prof, ok := CountryReligionProfileFor(iso3)
	interfaithBase := 0.08
	if ok {
		interfaithBase = float64(prof.InterfaithRateBps) / 10000.0
	}
	mObs := 1.0
	switch o1 {
	case ReligiosityDevout:
		mObs = 0.35
	case ReligiosityObservant:
		mObs = 0.65
	case ReligiosityCultural:
		mObs = 1.20
	case ReligiositySecular:
		mObs = 1.50
	}
	pInter := clampApt(interfaithBase*mObs, 0.005, 0.65)
	if rng.Float64() >= pInter {
		r2 = r1
		roll := rng.Float64()
		switch {
		case roll < 0.60:
			o2 = o1
		case roll < 0.85:
			step := 1
			if rng.IntN(2) == 0 {
				step = -1
			}
			o2 = stepReligiosityLevel(o1, step)
		default:
			_, o2 = SampleBirthReligion(rng, iso3, cityDefID, motherHeritageID)
		}
	} else {
		for attempt := 0; attempt < 4; attempt++ {
			candR, candO := SampleBirthReligion(rng, iso3, cityDefID, "")
			if candR != r1 || attempt == 3 {
				r2, o2 = candR, candO
				break
			}
		}
	}
	if r1 == ReligionUnaffiliated && (o1 == ReligiosityObservant || o1 == ReligiosityDevout) {
		o1 = ReligiosityCultural
	}
	if r2 == ReligionUnaffiliated && (o2 == ReligiosityObservant || o2 == ReligiosityDevout) {
		o2 = ReligiosityCultural
	}
	return r1, r2, o1, o2
}

// InheritChildReligion deterministically derives childhood ReligionID & Religiosity from two parents.
func InheritChildReligion(rng *kernel.RNG, r1, r2 ReligionID, o1, o2 ReligiosityLevel) (ReligionID, ReligiosityLevel) {
	levelOrd := func(l ReligiosityLevel) int {
		switch l {
		case ReligiositySecular:
			return 0
		case ReligiosityCultural:
			return 1
		case ReligiosityObservant:
			return 2
		case ReligiosityDevout:
			return 3
		default:
			return 0
		}
	}
	avgLvl := []ReligiosityLevel{ReligiositySecular, ReligiosityCultural, ReligiosityObservant, ReligiosityDevout}[(levelOrd(o1)+levelOrd(o2)+1)/2]
	var childRel ReligionID
	if r1 == r2 {
		childRel = r1
	} else if levelOrd(o1) != levelOrd(o2) {
		domRel := r1
		if levelOrd(o2) > levelOrd(o1) {
			domRel = r2
		}
		if o1 == ReligiosityDevout || o2 == ReligiosityDevout || rng.Float64() < 0.75 {
			childRel = domRel
		} else {
			childRel = ReligionUnaffiliated
			avgLvl = ReligiositySecular
		}
	} else {
		if o1 == ReligiositySecular && o2 == ReligiositySecular {
			childRel = ReligionUnaffiliated
		} else if rng.IntN(2) == 0 {
			childRel = r1
		} else {
			childRel = r2
		}
	}
	if childRel == ReligionUnaffiliated && (avgLvl == ReligiosityObservant || avgLvl == ReligiosityDevout) {
		avgLvl = ReligiosityCultural
	}
	return childRel, avgLvl
}

// EvaluateBeliefCompatibility implements Factor 7 ([-18, +12]) in ComputeCompatibility (§3.2).
// Unset fields (legacy pre-v0.13.1 fixtures) return 0 so prior baselines stay intact.
func EvaluateBeliefCompatibility(aRel, bRel ReligionID, aObs, bObs ReligiosityLevel) int {
	if aRel == "" || bRel == "" {
		return 0
	}
	high := func(l ReligiosityLevel) bool {
		return l == ReligiosityObservant || l == ReligiosityDevout
	}
	if aRel == bRel {
		if high(aObs) && high(bObs) {
			return 12
		}
		if high(aObs) || high(bObs) {
			return 6
		}
		return 2
	}
	if !high(aObs) && !high(bObs) {
		return 0
	}
	if (aObs == ReligiosityDevout && bRel == ReligionUnaffiliated && bObs == ReligiositySecular) ||
		(bObs == ReligiosityDevout && aRel == ReligionUnaffiliated && aObs == ReligiositySecular) {
		return -16
	}
	if aObs == ReligiosityDevout && bObs == ReligiosityDevout {
		return -18
	}
	if high(aObs) && high(bObs) || (aObs == ReligiosityDevout || bObs == ReligiosityDevout) {
		return -12
	}
	return -4
}

// CongregationStressBuffer returns BW cost, monthly main drain, and stress attenuation within locked caps (§3.3A).
func CongregationStressBuffer(rel ReligionID, obs ReligiosityLevel) (bwCost int, mainDrain float64, bufferAtten float64) {
	if rel == "" || rel == ReligionUnaffiliated {
		return 0, 0, 0
	}
	switch obs {
	case ReligiosityObservant:
		return 3, 0.15, 0.05
	case ReligiosityDevout:
		return 3, 0.22, 0.08
	default:
		return 0, 0, 0
	}
}

// HabitAbstinenceLogOdds returns WHO-calibrated initiation log-odds deltas for smoking/alcohol/substance (§3.3B).
func HabitAbstinenceLogOdds(habitKind string, rel ReligionID, obs ReligiosityLevel) float64 {
	if rel == "" || obs == "" {
		return 0
	}
	idx := 0
	switch obs {
	case ReligiositySecular:
		return 0
	case ReligiosityCultural:
		idx = 1
	case ReligiosityObservant:
		idx = 2
	case ReligiosityDevout:
		idx = 3
	}
	if idx == 0 {
		return 0
	}
	type triad [4]float64
	alc := map[ReligionID]triad{
		ReligionSunniIslam:     {0, -0.45, -1.35, -2.40},
		ReligionShiaIslam:      {0, -0.45, -1.35, -2.40},
		ReligionSikh:           {0, -0.35, -1.35, -2.40},
		ReligionHindu:          {0, -0.25, -0.90, -1.50},
		ReligionBuddhist:       {0, -0.25, -0.90, -1.50},
		ReligionProtestant:     {0, -0.10, -0.55, -1.15},
		ReligionCatholic:       {0, 0, -0.35, -0.65},
		ReligionOrthodox:       {0, 0, -0.35, -0.65},
		ReligionJewish:         {0, 0, -0.35, -0.65},
		ReligionShintoFolk:     {0, 0, -0.15, -0.30},
		ReligionIndigenousTrad: {0, 0, -0.15, -0.30},
		ReligionUnaffiliated:   {0, 0, -0.15, -0.30},
	}
	smk := map[ReligionID]triad{
		ReligionSunniIslam:     {0, 0, -0.25, -0.50},
		ReligionShiaIslam:      {0, 0, -0.25, -0.50},
		ReligionSikh:           {0, -0.60, -1.80, -2.60},
		ReligionHindu:          {0, 0, -0.25, -0.50},
		ReligionBuddhist:       {0, 0, -0.25, -0.50},
		ReligionProtestant:     {0, 0, -0.30, -0.55},
		ReligionCatholic:       {0, 0, -0.25, -0.45},
		ReligionOrthodox:       {0, 0, -0.25, -0.45},
		ReligionJewish:         {0, 0, -0.25, -0.45},
		ReligionShintoFolk:     {0, 0, -0.15, -0.30},
		ReligionIndigenousTrad: {0, 0, -0.15, -0.30},
		ReligionUnaffiliated:   {0, 0, -0.15, -0.30},
	}
	sub := map[ReligionID]triad{
		ReligionSunniIslam:     {0, -0.20, -0.65, -1.10},
		ReligionShiaIslam:      {0, -0.20, -0.65, -1.10},
		ReligionSikh:           {0, -0.25, -0.70, -1.20},
		ReligionHindu:          {0, -0.15, -0.55, -1.00},
		ReligionBuddhist:       {0, -0.15, -0.55, -1.00},
		ReligionProtestant:     {0, -0.10, -0.55, -1.00},
		ReligionCatholic:       {0, -0.10, -0.55, -1.00},
		ReligionOrthodox:       {0, -0.10, -0.55, -1.00},
		ReligionJewish:         {0, -0.10, -0.55, -1.00},
		ReligionShintoFolk:     {0, 0, -0.35, -0.65},
		ReligionIndigenousTrad: {0, 0, -0.35, -0.65},
		ReligionUnaffiliated:   {0, 0, -0.35, -0.65},
	}
	switch habitKind {
	case HabitAlcohol:
		return alc[rel][idx]
	case HabitSmoking:
		return smk[rel][idx]
	case HabitSubstance:
		return sub[rel][idx]
	default:
		return 0
	}
}

// ComputeMonthlyChurchTax computes statutory church tax (100% 128-bit MulDiv, 0 if optOut or unset) (§3.4A).
func ComputeMonthlyChurchTax(iso3, cityDefID string, rel ReligionID, optOut bool, grossLocal, pitLocal kernel.Amount) kernel.Amount {
	if optOut || rel == "" || rel == ReligionUnaffiliated {
		return 0
	}
	code := strings.ToUpper(strings.TrimSpace(iso3))
	rule := churchTaxRules[code]
	if rule == nil || rule.Base == ChurchTaxNone || rule.Base == ChurchTaxAllocatedOnly {
		return 0
	}
	if !slices.Contains(rule.TaxedReligions, rel) {
		return 0
	}
	rateBps := rule.RateBps
	cityLower := strings.ToLower(strings.TrimSpace(cityDefID))
	for _, slug := range rule.AltCitySlugs {
		if strings.Contains(cityLower, slug) {
			rateBps = rule.AltRateBps
			break
		}
	}
	if rateBps == 0 {
		return 0
	}
	baseAmt := grossLocal
	if rule.Base == ChurchTaxOfPIT {
		baseAmt = pitLocal
	}
	if baseAmt <= 0 {
		return 0
	}
	tax, err := kernel.MulDiv(baseAmt, int64(rateBps), 10_000)
	if err != nil || tax <= 0 {
		return 0
	}
	return tax
}

// EffectiveForcedHeirshipForPerson applies pluralist personal-status & Gulf opt-out rules (§3.4C).
func EffectiveForcedHeirshipForPerson(iso3, baseHeirship string, civilWillOptOut bool, rel ReligionID) string {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	isMuslim := rel == ReligionSunniIslam || rel == ReligionShiaIslam
	switch code {
	case "ARE", "BHR", "QAT":
		if civilWillOptOut && !isMuslim {
			return "common_law_free"
		}
		if isMuslim {
			return "islamic_faraid"
		}
	case "SGP", "MYS", "IND":
		if isMuslim {
			return "islamic_faraid"
		}
		return "common_law_free"
	case "IDN":
		if isMuslim {
			return "islamic_faraid"
		}
		return "civil_law_forced"
	}
	return baseHeirship
}

// HasPersonalStatusDivorceException returns true for Muslim personal-law divorce access in PHL (PD 1083).
func HasPersonalStatusDivorceException(iso3 string, rel ReligionID) bool {
	return strings.ToUpper(strings.TrimSpace(iso3)) == "PHL" && (rel == ReligionSunniIslam || rel == ReligionShiaIslam)
}

// EnsurePersonReligion deterministically backfills ReligionID & Religiosity on legacy snapshots without mutating initialized actors.
func EnsurePersonReligion(seed uint64, pid kernel.EntityID, pc *PersonComponent, iso3, cityDefID string) bool {
	if pc == nil {
		return false
	}
	if pc.ReligionID != "" && pc.Religiosity != "" {
		return false
	}
	rng := kernel.SplitRNG(seed, "legacy_religion", pid, 0)
	r, l := SampleBirthReligion(rng, iso3, cityDefID, PrimaryEthnicity(pc.Heritage))
	if pc.ReligionID == "" {
		pc.ReligionID = string(r)
	}
	if pc.UpbringingReligionID == "" {
		pc.UpbringingReligionID = pc.ReligionID
	}
	if pc.Religiosity == "" {
		pc.Religiosity = string(l)
	}
	if pc.ReligionID == string(ReligionUnaffiliated) &&
		(pc.Religiosity == string(ReligiosityObservant) || pc.Religiosity == string(ReligiosityDevout)) {
		pc.Religiosity = string(ReligiosityCultural)
	}
	return true
}
