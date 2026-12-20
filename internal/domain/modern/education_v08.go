package modern

import (
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// National education region profiles for SimLOD fallbacks (v0.8.0 ISCED 2011).
const (
	EduRegionBolognaEU     = "bologna_eu"
	EduRegionCIS           = "cis"
	EduRegionCommonwealth  = "commonwealth"
	EduRegionNorthAmerica  = "north_america"
	EduRegionEastSEAsia    = "east_se_asia"
	EduRegionLatinAmerica  = "latin_american"
	EduRegionMENAFrancoLMD = "mena_francophone_lmd"
	EduRegionGlobal        = "global" // fallback for unknown/custom ISO3 only
)

// Layoff labor-protection tiers (v0.8.0 §4.5).
const (
	ProtectionHigh     = "high"
	ProtectionModerate = "moderate"
	ProtectionAtWill   = "at_will"
)

// Dynamic v0.8.0 interactive career interrupt Storylet IDs.
const (
	StoryletJobInterviewScreen = "job_interview_screen"
	StoryletJobInterviewPanel  = "job_interview_panel"
	StoryletJobInterviewOffer  = "job_interview_offer"
	StoryletCareerPromoFork    = "career_promotion_fork"
	StoryletCareerLayoffNotice = "career_layoff_notice"
)

// CountryEducationRegion maps all 186 canonical ISO3 codes to their higher-education family.
func CountryEducationRegion(iso3 string) string {
	switch iso3 {
	case "USA", "CAN", "PRI":
		return EduRegionNorthAmerica
	case "AUT", "CZE", "DEU", "DNK", "EST", "FIN", "GRC", "ISL", "LUX", "NOR", "POL", "SVK", "SVN", "SWE", "TUR",
		"ALB", "AND", "BEL", "BIH", "BGR", "CHE", "FRA", "GEO", "HRV", "HUN", "ISR", "ITA", "LIE", "LTU", "LVA",
		"MCO", "MDA", "MKD", "MNE", "NLD", "PRT", "ROU", "SMR", "SRB", "ESP":
		return EduRegionBolognaEU
	case "RUS", "BLR", "UKR", "KAZ", "UZB", "KGZ", "TJK", "TKM", "AZE", "ARM":
		return EduRegionCIS
	case "GBR", "AUS", "NZL", "IRL", "MLT", "CYP", "SGP", "BRN", "BTN", "MDV", "MUS", "BHS", "BRB", "TTO", "SYC", "LKA",
		"IND", "PAK", "BGD", "NPL", "MYS", "NGA", "GHA", "KEN", "TZA", "UGA", "RWA", "ZAF", "ZMB", "ZWE", "BWA", "NAM",
		"MWI", "SLE", "LBR", "GMB", "SSD", "SWZ", "LSO", "JAM", "BLZ", "GUY", "LCA", "GRD", "ATG", "VCT", "DMA", "KNA",
		"PNG", "FJI", "SLB", "VUT", "WSM", "TON":
		return EduRegionCommonwealth
	case "JPN", "KOR", "CHN", "TWN", "HKG", "MAC", "PRK", "MNG", "IDN", "VNM", "THA", "PHL", "MMR", "KHM", "LAO", "TLS":
		return EduRegionEastSEAsia
	case "ARG", "BRA", "MEX", "URY", "ECU", "VEN", "CUB", "CRI", "PAN", "BOL", "PRY", "NIC", "HND", "GTM", "SLV", "DOM",
		"HTI", "SUR", "CHL", "COL", "PER":
		return EduRegionLatinAmerica
	case "SAU", "ARE", "QAT", "KWT", "OMN", "BHR",
		"MAR", "DZA", "TUN", "MRT", "CIV", "CMR", "SEN", "MLI", "BFA", "NER", "TCD", "BEN", "TGO", "GIN", "COG", "COD",
		"GAB", "MDG", "BDI", "DJI",
		"EGY", "IRN", "JOR", "LBN", "IRQ", "LBY", "SYR", "YEM", "SDN", "PSE", "AFG",
		"AGO", "MOZ", "CPV", "ETH", "SOM":
		return EduRegionMENAFrancoLMD
	default:
		return EduRegionGlobal
	}
}

// CountryEducationProfileKey returns the localization profile key for an ISO3 country.
func CountryEducationProfileKey(iso3 string) string {
	switch iso3 {
	case "USA":
		return "usa"
	case "DEU":
		return "deu"
	case "RUS":
		return "rus"
	case "JPN":
		return "jpn"
	case "SGP":
		return "sgp"
	case "TUR":
		return "tur"
	case "NGA":
		return "nga"
	default:
		return CountryEducationRegion(iso3)
	}
}

// CountryTuitionMultiplier returns the authentic country tuition subsidy multiplier for a degree tier.
func CountryTuitionMultiplier(iso3, tier string) float64 {
	isMBA := tier == DegreeMBA
	switch iso3 {
	case "USA":
		return 1.35
	case "DEU":
		if isMBA {
			return 0.80
		}
		return 0.12
	case "RUS":
		if isMBA {
			return 0.70
		}
		return 0.25
	case "JPN":
		return 0.55
	case "SGP":
		return 0.50
	case "TUR":
		if isMBA {
			return 0.50
		}
		return 0.15
	case "NGA":
		return 0.20
	}
	switch CountryEducationRegion(iso3) {
	case EduRegionBolognaEU:
		if isMBA {
			return 0.75
		}
		return 0.22
	case EduRegionCIS:
		if isMBA {
			return 0.70
		}
		return 0.28
	case EduRegionCommonwealth:
		return 0.65
	case EduRegionNorthAmerica:
		return 1.15
	case EduRegionEastSEAsia:
		if isMBA {
			return 0.75
		}
		return 0.35
	case EduRegionLatinAmerica:
		if isMBA {
			return 0.65
		}
		return 0.20
	case EduRegionMENAFrancoLMD:
		if isMBA {
			return 0.55
		}
		return 0.18
	default:
		return 0.45
	}
}

// CountryDegreeDurationMonths returns the authentic study duration in months for a country, tier, and faculty.
func CountryDegreeDurationMonths(iso3, tier, majorID string) int {
	switch tier {
	case DegreeVocational:
		switch iso3 {
		case "DEU", "SGP", "AUT", "CHE":
			return 30
		default:
			return 24
		}
	case DegreeBachelors:
		switch iso3 {
		case "TUR", "GEO", "SGP", "NGA", "LBR":
			return 48
		case "MAR", "DZA", "TUN", "MRT", "CIV", "CMR", "SEN", "MLI", "BFA", "NER",
			"TCD", "BEN", "TGO", "GIN", "COG", "COD", "GAB", "MDG", "BDI", "DJI", "CPV":
			return 36
		}
		switch CountryEducationRegion(iso3) {
		case EduRegionBolognaEU, EduRegionCommonwealth:
			return 36
		default:
			return 48
		}
	case DegreeMasters, DegreeMBA:
		return 24
	case DegreeProfessional:
		switch iso3 {
		case "USA", "CAN", "PRI":
			if majorID == "law_jurisprudence" {
				return 36
			}
			return 48
		case "DEU":
			if majorID == "medicine_clinical" {
				return 72
			}
			return 60
		case "RUS":
			if majorID == "medicine_clinical" {
				return 72
			}
			return 60
		case "JPN", "KOR":
			if majorID == "law_jurisprudence" {
				return 36
			}
			if majorID == "medicine_clinical" {
				return 72
			}
			return 60
		case "PHL":
			return 48
		case "SGP":
			if majorID == "law_jurisprudence" {
				return 48
			}
			return 60
		case "TUR":
			if majorID == "law_jurisprudence" {
				return 48
			}
			if majorID == "medicine_clinical" {
				return 72
			}
			return 60
		case "NGA":
			if majorID == "medicine_clinical" {
				return 72
			}
			return 60
		default:
			switch CountryEducationRegion(iso3) {
			case EduRegionNorthAmerica:
				if majorID == "law_jurisprudence" {
					return 36
				}
				return 48
			case EduRegionCommonwealth:
				if majorID == "law_jurisprudence" {
					return 48
				}
				return 60
			default:
				if majorID == "medicine_clinical" {
					return 72
				}
				return 60
			}
		}
	case DegreePhD:
		if iso3 == "JPN" || iso3 == "GBR" || iso3 == "AUS" || iso3 == "NZL" || iso3 == "SGP" || CountryEducationRegion(iso3) == EduRegionCIS {
			return 36
		}
		return 48
	default:
		return 24
	}
}

// ProfessionalRequiresBachelors reports whether enrolling in a professional degree requires a prior Bachelor's.
func ProfessionalRequiresBachelors(iso3, majorID string) bool {
	switch iso3 {
	case "USA", "CAN", "PRI":
		return true
	case "JPN", "KOR":
		return majorID == "law_jurisprudence"
	case "PHL":
		return majorID == "law_jurisprudence" || majorID == "medicine_clinical"
	case "DEU", "RUS", "SGP", "TUR", "NGA":
		return false
	default:
		return CountryEducationRegion(iso3) == EduRegionNorthAmerica
	}
}

// PhDAllowsDirectBachelors reports whether a country permits PhD admission directly from a Bachelor's degree.
func PhDAllowsDirectBachelors(iso3 string) bool {
	if iso3 == "USA" || iso3 == "SGP" {
		return true
	}
	return CountryEducationRegion(iso3) == EduRegionNorthAmerica
}

// DirectLLBJurisdiction reports whether a Bachelor's in law_jurisprudence satisfies entry legal practice.
func DirectLLBJurisdiction(iso3 string) bool {
	if CountryEducationRegion(iso3) == EduRegionCommonwealth {
		return true
	}
	switch iso3 {
	case "TUR", "ISR", "CHN", "TWN", "HKG", "MAC", "VNM", "THA", "IDN":
		return true
	default:
		return false
	}
}

// DegreeLocaleKeys returns the full and compact (<=18 cell) i18n keys for a national degree label.
func DegreeLocaleKeys(iso3, tier, majorID string) (fullKey, shortKey string) {
	prof := CountryEducationProfileKey(iso3)
	suffix := tier
	if tier == DegreeProfessional {
		switch prof {
		case "usa", "north_america":
			if majorID == "law_jurisprudence" {
				suffix = "prof_law"
			} else {
				suffix = "prof_med"
			}
		case "jpn", "sgp", "tur", "nga", "commonwealth", EduRegionEastSEAsia, EduRegionLatinAmerica, EduRegionMENAFrancoLMD:
			if majorID == "law_jurisprudence" {
				suffix = "prof_law"
			} else {
				suffix = "prof_med"
			}
		default:
			suffix = "professional"
		}
	}
	return "modern.natdeg." + prof + "." + suffix, "modern.natdeg." + prof + "." + suffix + ".short"
}

// EffectiveEarnedDegrees returns structured EarnedDegrees, falling back to legacy Degrees for older saves/tests.
func EffectiveEarnedDegrees(earned []EarnedDegree, legacy []string) []EarnedDegree {
	if len(earned) > 0 {
		return earned
	}
	if len(legacy) == 0 {
		return nil
	}
	out := make([]EarnedDegree, 0, len(legacy))
	for _, tier := range legacy {
		out = append(out, EarnedDegree{
			Tier:    tier,
			MajorID: "general",
		})
	}
	return out
}

// HasMeisterParity reports whether an actor holds a German Ausbildung (vocational in applied_trades)
// plus the licensed_engineer (Meister) credential, granting DQR 6 / ISCED 6 technical parity.
func HasMeisterParity(earned []EarnedDegree, actorTags []string, residenceISO3 string) bool {
	if !slices.Contains(actorTags, "licensed_engineer") {
		return false
	}
	for _, d := range earned {
		if d.Tier == DegreeVocational && (d.CountryISO3 == "DEU" || residenceISO3 == "DEU") &&
			(d.MajorID == "applied_trades" || d.MajorID == "elec_energy_eng" || d.MajorID == "civil_mech_eng") {
			return true
		}
	}
	return false
}

// SatisfiesDegree evaluates ISCED 2011 tier equivalence with optional faculty constraint and Meister parity.
func SatisfiesDegree(earned []EarnedDegree, legacy []string, requiredTier, requiredMajor, workISO3 string, hasMeister bool) bool {
	if requiredTier == "" {
		return true
	}
	degs := EffectiveEarnedDegrees(earned, legacy)
	matchesMajor := func(d EarnedDegree) bool {
		if requiredMajor == "" {
			return true
		}
		return d.MajorID == requiredMajor
	}

	for _, d := range degs {
		switch requiredTier {
		case DegreeVocational:
			if matchesMajor(d) && slices.Contains([]string{DegreeVocational, DegreeBachelors, DegreeMasters, DegreeMBA, DegreeProfessional, DegreePhD}, d.Tier) {
				return true
			}
		case DegreeBachelors:
			if matchesMajor(d) && slices.Contains([]string{DegreeBachelors, DegreeMasters, DegreeMBA, DegreeProfessional, DegreePhD}, d.Tier) {
				return true
			}
		case DegreeMasters:
			if d.Tier == DegreeMasters || d.Tier == DegreePhD {
				if matchesMajor(d) {
					return true
				}
			}
			if d.Tier == DegreeProfessional && matchesMajor(d) {
				return true
			}
		case DegreeMBA:
			if d.Tier == DegreeMBA && matchesMajor(d) {
				return true
			}
		case DegreeProfessional:
			if d.Tier == DegreeProfessional && matchesMajor(d) {
				return true
			}
			// Direct-LL.B. rule: Bachelor's in law_jurisprudence satisfies professional legal entry in direct-LL.B. jurisdictions.
			if d.Tier == DegreeBachelors && d.MajorID == "law_jurisprudence" &&
				(requiredMajor == "" || requiredMajor == "law_jurisprudence") &&
				(DirectLLBJurisdiction(d.CountryISO3) || DirectLLBJurisdiction(workISO3)) {
				return true
			}
			// Civil-law / Bologna / CIS / LatAm / MENA Master's in law_jurisprudence satisfies professional legal entry.
			if d.Tier == DegreeMasters && d.MajorID == "law_jurisprudence" &&
				(requiredMajor == "" || requiredMajor == "law_jurisprudence") &&
				!ProfessionalRequiresBachelors(workISO3, "law_jurisprudence") {
				return true
			}
		case DegreePhD:
			if d.Tier == DegreePhD && matchesMajor(d) {
				return true
			}
		}
	}

	if requiredTier == DegreeBachelors && hasMeister &&
		(requiredMajor == "" || requiredMajor == "applied_trades" || requiredMajor == "elec_energy_eng" || requiredMajor == "civil_mech_eng") {
		return true
	}
	return false
}

// SatisfiesAnyRequiredMajor reports whether earned degrees satisfy the required tier and at least one major in reqMajors.
func SatisfiesAnyRequiredMajor(earned []EarnedDegree, legacy []string, requiredTier string, reqMajors []string, workISO3 string, hasMeister bool) bool {
	if len(reqMajors) == 0 {
		return SatisfiesDegree(earned, legacy, requiredTier, "", workISO3, hasMeister)
	}
	for _, m := range reqMajors {
		if SatisfiesDegree(earned, legacy, requiredTier, m, workISO3, hasMeister) {
			return true
		}
	}
	return false
}

// ConversionMastersEligible reports whether an actor holding a qualifying Bachelor's+ degree can enroll
// in a 24-month Master's in targetMajor (medicine_clinical requires a biomedical/health-sciences background).
func ConversionMastersEligible(earned []EarnedDegree, legacy []string, targetMajor string) bool {
	if targetMajor == "medicine_clinical" {
		return CanEnrollMedicalMasters(earned, legacy)
	}
	return SatisfiesDegree(earned, legacy, DegreeBachelors, "", "", false)
}

// CareerMajorMatch evaluates faculty, specialization, minor, and MBA partial credit for a role.
type CareerMajorMatch struct {
	HardBlocked    bool
	ExactMajor     bool
	MinorMatch     bool
	SpecMatch      bool
	DegreeOnly     bool
	MBAPartial     bool
	OddsDelta      float64
	InviteDelta    float64
	SpecBonusDelta float64
}

// EvaluateCareerMajorMatch computes degree/major/minor/specialization fit for a career role.
func EvaluateCareerMajorMatch(
	cdef CareerDef,
	earned []EarnedDegree,
	legacy []string,
	workISO3 string,
	hasMeister bool,
) CareerMajorMatch {
	return EvaluateCareerMajorMatchWithFaculties(cdef, earned, legacy, workISO3, hasMeister, nil)
}

func lookupSpecializationOddsBonus(faculties []FacultyDef, majorID, specID string, preferredSpecs []string) (matched bool, bonus float64) {
	if specID == "" {
		return false, 0
	}
	specMatch := len(preferredSpecs) == 0 || slices.Contains(preferredSpecs, specID)
	var defOdds float64
	var bonusTag string
	for _, f := range faculties {
		if majorID != "" && f.ID != majorID {
			continue
		}
		for _, sp := range f.Specializations {
			if sp.ID == specID {
				defOdds = sp.OddsBonus
				bonusTag = sp.BonusTag
				break
			}
		}
		if defOdds > 0 || bonusTag != "" {
			break
		}
	}
	if !specMatch && bonusTag != "" && len(preferredSpecs) > 0 && slices.Contains(preferredSpecs, bonusTag) {
		specMatch = true
	}
	if !specMatch {
		return false, 0
	}
	if defOdds <= 0 {
		defOdds = 0.05
	}
	return true, defOdds
}

// EvaluateCareerMajorMatchWithFaculties computes degree/major/minor/specialization fit using SpecializationDef.BonusTag and OddsBonus.
func EvaluateCareerMajorMatchWithFaculties(
	cdef CareerDef,
	earned []EarnedDegree,
	legacy []string,
	workISO3 string,
	hasMeister bool,
	faculties []FacultyDef,
) CareerMajorMatch {
	res := CareerMajorMatch{}
	degs := EffectiveEarnedDegrees(earned, legacy)

	hasExactMajor := false
	hasMinorMatch := false
	hasSpecMatch := false
	bestSpecBonus := 0.0
	hasMBAPartial := false

	for _, d := range degs {
		if len(cdef.RequiredMajors) > 0 && slices.Contains(cdef.RequiredMajors, d.MajorID) {
			hasExactMajor = true
			if matched, bonus := lookupSpecializationOddsBonus(faculties, d.MajorID, d.SpecializationID, cdef.PreferredSpecs); matched {
				hasSpecMatch = true
				if bonus > bestSpecBonus {
					bestSpecBonus = bonus
				}
			}
		}
		if len(cdef.RequiredMajors) > 0 && d.MinorMajorID != "" && slices.Contains(cdef.RequiredMajors, d.MinorMajorID) {
			hasMinorMatch = true
		}
		if cdef.RequiredDegree == DegreeMBA && d.Tier == DegreeMasters &&
			(d.MajorID == "economics_finance" || d.MajorID == "business_management") {
			hasMBAPartial = true
		}
	}

	res.ExactMajor = hasExactMajor
	res.MinorMatch = !hasExactMajor && hasMinorMatch
	res.SpecMatch = hasSpecMatch
	res.MBAPartial = hasMBAPartial

	// Hard-gated regulated roles (Medicine, Law, Science Rung 2+): require exact faculty (minor never bypasses).
	if cdef.MajorGateMode == MajorGateHard && len(cdef.RequiredMajors) > 0 {
		if !SatisfiesAnyRequiredMajor(earned, legacy, cdef.RequiredDegree, cdef.RequiredMajors, workISO3, hasMeister) {
			res.HardBlocked = true
			return res
		}
		res.OddsDelta = 0.12
		res.InviteDelta = 0.14
		if hasSpecMatch {
			res.SpecBonusDelta = bestSpecBonus
		}
		return res
	}

	// Soft-gated roles: exact faculty +14%, minor +7%, unrelated degree +4%, missing soft faculty/degree -12%.
	if len(cdef.RequiredMajors) > 0 && cdef.MajorGateMode == MajorGateSoft {
		degOK := cdef.RequiredDegree == "" || SatisfiesDegree(earned, legacy, cdef.RequiredDegree, "", workISO3, hasMeister)
		switch {
		case hasExactMajor && degOK:
			res.OddsDelta = 0.14
			res.InviteDelta = 0.14
			if hasSpecMatch {
				res.SpecBonusDelta = bestSpecBonus
			}
		case hasMinorMatch && degOK:
			res.OddsDelta = 0.07
			res.InviteDelta = 0.07
		case degOK && len(degs) > 0:
			res.DegreeOnly = true
			res.OddsDelta = 0.02
			res.InviteDelta = 0.04
		default:
			res.OddsDelta = -0.10
			res.InviteDelta = -0.12
		}
		if hasMBAPartial && !SatisfiesDegree(earned, legacy, DegreeMBA, "", workISO3, false) {
			res.OddsDelta += 0.06
		}
		return res
	}

	// Ungated or degree-only roles.
	if cdef.RequiredDegree != "" && SatisfiesDegree(earned, legacy, cdef.RequiredDegree, "", workISO3, hasMeister) {
		res.OddsDelta = 0.08
		res.InviteDelta = 0.08
	} else if hasMBAPartial {
		res.OddsDelta = 0.06
		res.InviteDelta = 0.06
	}
	return res
}

// CountryProtectionTier returns the statutory layoff/severance protection tier for a country.
func CountryProtectionTier(iso3 string) string {
	switch iso3 {
	case "DEU", "JPN":
		return ProtectionHigh
	case "RUS", "TUR", "SGP":
		return ProtectionModerate
	case "USA", "NGA":
		return ProtectionAtWill
	}
	switch CountryEducationRegion(iso3) {
	case EduRegionBolognaEU:
		return ProtectionHigh
	case EduRegionCIS, EduRegionEastSEAsia:
		return ProtectionModerate
	default:
		return ProtectionAtWill
	}
}

// BankruptcyBenefitPct returns the statutory monthly wage replacement percentage during employer bankruptcy.
func BankruptcyBenefitPct(iso3 string) int64 {
	switch CountryProtectionTier(iso3) {
	case ProtectionHigh:
		return 60
	case ProtectionModerate:
		return 45
	default:
		return 35
	}
}

// ComputeLayoffPackage returns (months, monthlyAmount) of Garden Leave / Severance or unemployment benefit.
func ComputeLayoffPackage(iso3 string, tenureMonths int, monthlySalary kernel.Amount, isBankruptcy bool) (int, kernel.Amount) {
	if monthlySalary <= 0 {
		return 0, 0
	}
	tier := CountryProtectionTier(iso3)
	if isBankruptcy {
		pct := BankruptcyBenefitPct(iso3)
		amt, err := kernel.MulDiv(monthlySalary, pct, 100)
		if err != nil || amt < 1 {
			amt = 1
		}
		return 3, amt
	}

	var months int
	switch tier {
	case ProtectionHigh:
		months = 2 + tenureMonths/18
		if months < 2 {
			months = 2
		}
		if months > 6 {
			months = 6
		}
	case ProtectionModerate:
		months = 2 + tenureMonths/24
		if months < 2 {
			months = 2
		}
		if months > 4 {
			months = 4
		}
	default:
		months = 1 + tenureMonths/24
		if months < 1 {
			months = 1
		}
		if months > 3 {
			months = 3
		}
	}
	return months, monthlySalary
}

// ComputeMonthlyLoanPayment calculates the fixed monthly payment (amortization) for principal over termMonths at annualRate.
func ComputeMonthlyLoanPayment(principal kernel.Amount, annualRate float64, termMonths int) kernel.Amount {
	if principal <= 0 || termMonths <= 0 {
		return 0
	}
	r := annualRate / 12.0
	if r <= 0.0001 {
		pmt := principal / kernel.Amount(termMonths)
		if pmt < 100 {
			return 100
		}
		return pmt
	}
	pow := math.Pow(1+r, float64(termMonths))
	pmtFloat := float64(principal) * (r * pow) / (pow - 1.0)
	pmt := kernel.Amount(math.Round(pmtFloat))
	if pmt < 100 {
		pmt = 100
	}
	return pmt
}

// JobSearchInviteChance computes the monthly recruiter interview invite probability (§4.3, v0.8.2 experience-weighted).
func JobSearchInviteChance(
	employed bool,
	focus kernel.FocusMode,
	unemp float64,
	edu float64,
	minEdu float64,
	majorInviteDelta float64,
	specBonus float64,
	expInviteDelta float64,
	reputation float64,
	hasNetworkContact bool,
	remoteTier string,
	burnout bool,
	monthsActive int,
	luckBias float64,
) float64 {
	p := 0.28
	if !employed {
		p += 0.07
	}
	if focus == kernel.FocusGrindCareer || focus == kernel.FocusNetwork {
		p += 0.10
	}
	p += clampApt(-(unemp-0.05)*1.8, -0.18, 0.08)
	p += clampApt((edu-minEdu)*0.008, -0.15, 0.16)
	p += majorInviteDelta + specBonus + expInviteDelta
	p += clampApt(reputation*0.0025, -0.10, 0.12)
	if hasNetworkContact {
		p += 0.06
	}
	switch remoteTier {
	case RemoteDomestic:
		p -= 0.04
	case RemoteRegional:
		p -= 0.10
	case RemoteGlobal:
		p -= 0.16
	}
	if burnout {
		p -= 0.12
	}
	pity := float64(monthsActive) * 0.05
	if pity > 0.25 {
		pity = 0.25
	}
	p += pity
	p += luckBias * 0.50
	return clampApt(p, 0.08, 0.85)
}
