package modern

import (
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical citizenship acquisition rules replacing hardcoded universal jus soli (v2.15.0 E3).
const (
	CitRuleJusSoli            = "jus_soli"
	CitRuleJusSoliConditional = "jus_soli_conditional"
	CitRuleJusSanguinis       = "jus_sanguinis"
	CitRuleGCCCitizenOnly     = "gcc_citizen_only"
)

// Documented UNHCR 2024-2025 stateless cohorts.
const (
	StatelessRohingya              = "rohingya"
	StatelessCoteDIvoire           = "cote_divoire"
	StatelessThailandHillTribe     = "thailand_hill_tribe"
	StatelessLatviaNonCitizen      = "latvia_noncitizen"
	StatelessEstoniaGreyPassport   = "estonia_grey_passport" //nolint:gosec // UNHCR cohort ID, not a credential
	StatelessKuwaitBidoon          = "kuwait_bidoon"
	StatelessDominicanUndocumented = "dominican_undocumented"
)

// CountryBirthRegProfile combines UNICEF 2024 birth registration rates with national citizenship acquisition law.
type CountryBirthRegProfile struct {
	BirthRegistrationRate float64 // [0.0, 1.0]
	UrbanRuralRatio       float64 // rural rate multiplier (UNICEF ~0.70 where disparities exist)
	CitizenshipRule       string
}

// StatelessCohortDef models a verifiable UNHCR 2024-2025 stateless population and its legal remedies.
type StatelessCohortDef struct {
	ID                      string
	Countries               []string
	SampleProb              float64
	CanRegisterLateDomestic bool // e.g., Thailand 2024 Cabinet naturalization, Latvia/Estonia naturalization exam, CIV amnesty
	EligibleForUNHCRAsylum  bool
	RegFeeUSD               kernel.Amount
}

var statelessCohorts = []StatelessCohortDef{
	{ID: StatelessRohingya, Countries: []string{"BGD", "MMR", "MYS"}, SampleProb: 0.015, CanRegisterLateDomestic: false, EligibleForUNHCRAsylum: true, RegFeeUSD: 0},
	{ID: StatelessCoteDIvoire, Countries: []string{"CIV"}, SampleProb: 0.030, CanRegisterLateDomestic: true, EligibleForUNHCRAsylum: true, RegFeeUSD: 2_500},
	{ID: StatelessThailandHillTribe, Countries: []string{"THA"}, SampleProb: 0.012, CanRegisterLateDomestic: true, EligibleForUNHCRAsylum: true, RegFeeUSD: 3_000},
	{ID: StatelessLatviaNonCitizen, Countries: []string{"LVA"}, SampleProb: 0.085, CanRegisterLateDomestic: true, EligibleForUNHCRAsylum: false, RegFeeUSD: 5_000},
	{ID: StatelessEstoniaGreyPassport, Countries: []string{"EST"}, SampleProb: 0.045, CanRegisterLateDomestic: true, EligibleForUNHCRAsylum: false, RegFeeUSD: 5_000},
	{ID: StatelessKuwaitBidoon, Countries: []string{"KWT"}, SampleProb: 0.025, CanRegisterLateDomestic: false, EligibleForUNHCRAsylum: true, RegFeeUSD: 0},
	{ID: StatelessDominicanUndocumented, Countries: []string{"DOM"}, SampleProb: 0.020, CanRegisterLateDomestic: true, EligibleForUNHCRAsylum: true, RegFeeUSD: 4_000},
}

var jusSoliUnconditional = map[string]bool{
	"USA": true, "CAN": true, "MEX": true, "BRA": true, "ARG": true,
	"CHL": true, "PER": true, "ECU": true, "BOL": true, "PRY": true,
	"URY": true, "VEN": true, "GTM": true, "HND": true, "SLV": true,
	"NIC": true, "CRI": true, "PAN": true, "JAM": true, "TTO": true,
	"BRB": true, "GUY": true, "BLZ": true, "PAK": true, "FJI": true,
	"TZA": true, "TCD": true, "LSO": true,
}

var jusSoliConditional = map[string]bool{
	"GBR": true, "FRA": true, "DEU": true, "AUS": true, "NZL": true,
	"IRL": true, "PRT": true, "ESP": true, "BEL": true, "NLD": true,
	"ZAF": true, "THA": true, "DOM": true, "COL": true, "MYS": true,
}

var gccCitizenOnly = map[string]bool{
	"SAU": true, "ARE": true, "QAT": true, "KWT": true, "OMN": true, "BHR": true,
}

// CountryBirthRegistrationProfile returns UNICEF 2024 empirical birth registration & citizenship acquisition rules.
func CountryBirthRegistrationProfile(iso3, region string, gdpPerCapitaUSD float64) CountryBirthRegProfile {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	rule := CitRuleJusSanguinis
	switch {
	case gccCitizenOnly[u]:
		rule = CitRuleGCCCitizenOnly
	case jusSoliUnconditional[u]:
		rule = CitRuleJusSoli
	case jusSoliConditional[u]:
		rule = CitRuleJusSoliConditional
	}

	// Curated UNICEF 2024 country-level rates (with regional fallback).
	var rate, ratio float64
	switch u {
	case "ETH":
		rate, ratio = 0.03, 0.65
	case "SOM":
		rate, ratio = 0.06, 0.65
	case "TCD":
		rate, ratio = 0.26, 0.68
	case "COD":
		rate, ratio = 0.40, 0.70
	case "NGA":
		rate, ratio = 0.57, 0.70
	case "PAK":
		rate, ratio = 0.42, 0.72
	case "BGD":
		rate, ratio = 0.56, 0.78
	case "IND":
		rate, ratio = 0.89, 0.88
	case "NPL":
		rate, ratio = 0.77, 0.85
	case "KEN":
		rate, ratio = 0.76, 0.78
	case "TZA":
		rate, ratio = 0.26, 0.68
	case "UGA":
		rate, ratio = 0.32, 0.70
	case "GHA":
		rate, ratio = 0.71, 0.78
	case "SEN":
		rate, ratio = 0.79, 0.80
	case "CIV":
		rate, ratio = 0.72, 0.74
	case "ZAF":
		rate, ratio = 0.89, 0.90
	case "IDN":
		rate, ratio = 0.78, 0.86
	case "PHL":
		rate, ratio = 0.92, 0.92
	case "MMR":
		rate, ratio = 0.81, 0.82
	case "THA":
		rate, ratio = 0.98, 0.95
	case "DOM":
		rate, ratio = 0.88, 0.88
	case "BRA":
		rate, ratio = 0.97, 0.94
	case "MEX":
		rate, ratio = 0.95, 0.92
	case "AFG":
		rate, ratio = 0.42, 0.70
	case "YEM":
		rate, ratio = 0.31, 0.68
	default:
		switch strings.ToLower(strings.TrimSpace(region)) {
		case "sub_saharan_africa", "ssa":
			rate, ratio = 0.51, 0.70
		case "south_asia", "central_southern_asia":
			rate, ratio = 0.78, 0.82
		case "east_se_asia", "east_asia_pacific":
			rate, ratio = 0.94, 0.92
		case "latin_america", "latam":
			rate, ratio = 0.95, 0.92
		case "mena":
			rate, ratio = 0.92, 0.88
		default:
			if gdpPerCapitaUSD > 0 && gdpPerCapitaUSD < 3_000 {
				rate, ratio = 0.58, 0.72
			} else if gdpPerCapitaUSD > 0 && gdpPerCapitaUSD < 10_000 {
				rate, ratio = 0.88, 0.88
			} else {
				rate, ratio = 0.995, 0.99
			}
		}
	}
	return CountryBirthRegProfile{
		BirthRegistrationRate: rate,
		UrbanRuralRatio:       ratio,
		CitizenshipRule:       rule,
	}
}

// EffectiveBirthRegistrationProb adjusts country UNICEF 2024 rate by settlement tier (rural 30% gap where applicable).
func EffectiveBirthRegistrationProb(prof CountryBirthRegProfile, settlementTier string) float64 {
	p := prof.BirthRegistrationRate
	if p <= 0 {
		p = 0.99
	}
	switch settlementTier {
	case SettlementRural:
		ratio := prof.UrbanRuralRatio
		if ratio <= 0 {
			ratio = 0.70
		}
		p *= ratio
	case SettlementPeriUrban:
		ratio := prof.UrbanRuralRatio
		if ratio <= 0 {
			ratio = 0.70
		}
		p *= (1.0 + ratio) / 2.0
	}
	return kernel.Clamp(p, 0.01, 0.999)
}

// NewbornCitizenshipOutcome summarizes deterministic citizenship, registration, and statelessness at birth.
type NewbornCitizenshipOutcome struct {
	CitizenshipISO3s  []string
	BirthRegistered   bool
	StatelessCohortID string
}

// ResolveNewbornCitizenship applies national citizenship rules (jus soli vs jus sanguinis vs GCC citizen-only),
// UNICEF 2024 birth registration probabilities, and UNHCR stateless cohort sampling.
func ResolveNewbornCitizenship(
	birthISO3 string,
	region string,
	gdpPerCapitaUSD float64,
	settlementTier string,
	parentACitISO3s []string,
	parentBCitISO3s []string,
	rng *kernel.RNG,
) NewbornCitizenshipOutcome {
	bISO := strings.ToUpper(strings.TrimSpace(birthISO3))
	prof := CountryBirthRegistrationProfile(bISO, region, gdpPerCapitaUSD)

	// 1. Check documented stateless cohort sampling for births in affected countries.
	if rng != nil {
		for _, cohort := range statelessCohorts {
			if slices.Contains(cohort.Countries, bISO) && rng.Float64() < cohort.SampleProb {
				reg := cohort.ID == StatelessLatviaNonCitizen || cohort.ID == StatelessEstoniaGreyPassport
				return NewbornCitizenshipOutcome{
					CitizenshipISO3s:  nil,
					BirthRegistered:   reg,
					StatelessCohortID: cohort.ID,
				}
			}
		}
	}

	// 2. Determine citizenships under country acquisition law.
	seen := make(map[string]bool)
	var cits []string
	addCit := func(iso string) {
		u := strings.ToUpper(strings.TrimSpace(iso))
		if u != "" && !seen[u] {
			seen[u] = true
			cits = append(cits, u)
		}
	}

	hasLocalParent := false
	for _, c := range parentACitISO3s {
		if strings.EqualFold(c, bISO) {
			hasLocalParent = true
		}
	}
	for _, c := range parentBCitISO3s {
		if strings.EqualFold(c, bISO) {
			hasLocalParent = true
		}
	}

	switch prof.CitizenshipRule {
	case CitRuleJusSoli:
		addCit(bISO)
	case CitRuleJusSoliConditional:
		// Conditional jus soli: granted if at least one parent is local or birth country is sole parent origin.
		if hasLocalParent || (len(parentACitISO3s) == 0 && len(parentBCitISO3s) == 0) {
			addCit(bISO)
		}
	case CitRuleGCCCitizenOnly:
		// GCC citizen-only: expat children born in GCC do NOT automatically receive GCC citizenship.
		if hasLocalParent || (len(parentACitISO3s) == 0 && len(parentBCitISO3s) == 0) {
			addCit(bISO)
		}
	default: // CitRuleJusSanguinis
		if hasLocalParent || (len(parentACitISO3s) == 0 && len(parentBCitISO3s) == 0) {
			addCit(bISO)
		}
	}
	// Inherit parents' citizenships by jus sanguinis (respecting dual-citizenship order).
	for _, c := range parentACitISO3s {
		addCit(c)
	}
	for _, c := range parentBCitISO3s {
		addCit(c)
	}
	if len(cits) == 0 && bISO != "" {
		// Prevent accidental statelessness outside documented cohorts when parent records are absent.
		addCit(bISO)
	}

	// 3. Roll UNICEF 2024 birth registration status.
	regProb := EffectiveBirthRegistrationProb(prof, settlementTier)
	registered := rng == nil || rng.Float64() < regProb

	return NewbornCitizenshipOutcome{
		CitizenshipISO3s: cits,
		BirthRegistered:  registered,
	}
}

// LookupStatelessCohort returns the definition for a UNHCR stateless cohort ID.
func LookupStatelessCohort(id string) (StatelessCohortDef, bool) {
	for _, c := range statelessCohorts {
		if c.ID == id {
			return c, true
		}
	}
	return StatelessCohortDef{}, false
}

// BlocksPassportAndForeignTravel reports whether unregistered birth or statelessness blocks passport issuance
// and standard international travel / study abroad (UNHCR asylum pathway remains open).
func BlocksPassportAndForeignTravel(pc PersonComponent) bool {
	if !pc.IsBirthRegistered() {
		return true
	}
	if pc.StatelessCohortID != "" {
		// Latvia non-citizens and Estonia grey passport holders hold alien travel documents,
		// whereas other stateless cohorts lack standard national passports.
		if pc.StatelessCohortID != StatelessLatviaNonCitizen && pc.StatelessCohortID != StatelessEstoniaGreyPassport {
			return true
		}
	}
	return false
}

// BlocksStrictStateExam reports whether an unregistered birth blocks formal university/state exams.
func BlocksStrictStateExam(pc PersonComponent, iso3 string) bool {
	if pc.IsBirthRegistered() {
		return false
	}
	_ = iso3
	return true
}

// BirthRegistrationFeeUSD returns the nominal 2026 USD cents fee for late civil birth registration (or 0 with legal aid).
func BirthRegistrationFeeUSD(iso3, cohortID string, useLegalAid bool) kernel.Amount {
	if useLegalAid {
		return 0
	}
	if c, ok := LookupStatelessCohort(cohortID); ok && c.RegFeeUSD > 0 {
		return c.RegFeeUSD
	}
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "USA", "GBR", "CAN", "AUS", "DEU", "FRA", "JPN", "SGP":
		return 7_500
	default:
		return 2_500
	}
}
