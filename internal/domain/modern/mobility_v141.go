package modern

import (
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// StudentWorkPolicy defines country-specific international student term-time work limits,
// business ownership permission, post-study work duration, and student visa fees.
type StudentWorkPolicy struct {
	PartTimeFraction    float64
	AllowBusiness       bool
	CampusOnly          bool
	PostStudyWorkMonths int
	STEMPostStudyMonths int
	PhDWorkFullTime     bool
	VisaFeeUSD          kernel.Amount // USD cents matching CountryMobilityProfile fees
}

var oecdOrDevelopedISO = map[string]bool{
	"USA": true, "GBR": true, "DEU": true, "CAN": true, "AUS": true,
	"FRA": true, "NLD": true, "JPN": true, "KOR": true, "SGP": true,
	"CHE": true, "SWE": true, "NOR": true, "DNK": true, "FIN": true,
	"IRL": true, "NZL": true, "AUT": true, "BEL": true, "ESP": true,
	"ITA": true, "PRT": true, "POL": true, "CZE": true, "ISR": true,
	"TWN": true, "HKG": true, "LUX": true, "ISL": true,
}

// StudentWorkPolicyForISO returns calibrated student visa work caps and Post-Study Work windows for iso3.
func StudentWorkPolicyForISO(iso3, degreeTier string) StudentWorkPolicy {
	upper := strings.ToUpper(strings.TrimSpace(iso3))
	switch upper {
	case "USA":
		return StudentWorkPolicy{
			PartTimeFraction:    0.50,
			AllowBusiness:       false,
			CampusOnly:          true,
			PostStudyWorkMonths: 12,
			STEMPostStudyMonths: 36,
			VisaFeeUSD:          53_500,
		}
	case "GBR":
		frac := 0.50
		if degreeTier == DegreeVocational {
			frac = 0.25
		}
		psw := 24
		if degreeTier == DegreePhD {
			psw = 36
		}
		return StudentWorkPolicy{
			PartTimeFraction:    frac,
			AllowBusiness:       false,
			CampusOnly:          false,
			PostStudyWorkMonths: psw,
			STEMPostStudyMonths: psw,
			VisaFeeUSD:          64_000,
		}
	case "DEU":
		return StudentWorkPolicy{
			PartTimeFraction:    0.55,
			AllowBusiness:       false,
			CampusOnly:          false,
			PostStudyWorkMonths: 18,
			STEMPostStudyMonths: 18,
			VisaFeeUSD:          11_000,
		}
	case "CAN":
		return StudentWorkPolicy{
			PartTimeFraction:    0.60,
			AllowBusiness:       false,
			CampusOnly:          false,
			PostStudyWorkMonths: 36,
			STEMPostStudyMonths: 36,
			VisaFeeUSD:          11_500,
		}
	case "AUS":
		frac := 0.60
		if degreeTier == DegreePhD {
			frac = 1.0
		}
		psw := 24
		switch degreeTier {
		case DegreePhD:
			psw = 36
		case DegreeVocational:
			psw = 18
		}
		return StudentWorkPolicy{
			PartTimeFraction:    frac,
			AllowBusiness:       true,
			CampusOnly:          false,
			PostStudyWorkMonths: psw,
			STEMPostStudyMonths: 36,
			PhDWorkFullTime:     true,
			VisaFeeUSD:          105_000,
		}
	case "FRA", "NLD", "IRL", "SWE", "NZL":
		return StudentWorkPolicy{
			PartTimeFraction:    0.55,
			AllowBusiness:       false,
			CampusOnly:          false,
			PostStudyWorkMonths: 12,
			STEMPostStudyMonths: 24,
			VisaFeeUSD:          15_000,
		}
	case "JPN", "KOR", "SGP", "CHE":
		return StudentWorkPolicy{
			PartTimeFraction:    0.50,
			AllowBusiness:       false,
			CampusOnly:          false,
			PostStudyWorkMonths: 12,
			STEMPostStudyMonths: 18,
			VisaFeeUSD:          16_000,
		}
	default:
		if oecdOrDevelopedISO[upper] {
			return StudentWorkPolicy{
				PartTimeFraction:    0.50,
				AllowBusiness:       false,
				CampusOnly:          false,
				PostStudyWorkMonths: 12,
				STEMPostStudyMonths: 18,
				VisaFeeUSD:          15_000,
			}
		}
		return StudentWorkPolicy{
			PartTimeFraction:    0.50,
			AllowBusiness:       false,
			CampusOnly:          false,
			PostStudyWorkMonths: 6,
			STEMPostStudyMonths: 12,
			VisaFeeUSD:          8_000,
		}
	}
}

// IsSTEMMajor reports whether majorID qualifies for STEM OPT / post-study extensions.
func IsSTEMMajor(majorID string) bool {
	low := strings.ToLower(strings.TrimSpace(majorID))
	switch low {
	case "cs_ict", "elec_energy_eng", "civil_mech_eng", "natural_sciences", "medicine_clinical", "pharmacy_nursing", "agri_biotech_vet":
		return true
	}
	return strings.HasPrefix(low, "cs_") ||
		strings.Contains(low, "_eng") ||
		strings.Contains(low, "science") ||
		strings.Contains(low, "math") ||
		strings.Contains(low, "tech")
}

// PostStudyWorkMonthsFor returns the Post-Study Work permit duration in months upon graduating in iso3.
func PostStudyWorkMonthsFor(iso3, degreeTier, majorID string) int {
	pol := StudentWorkPolicyForISO(iso3, degreeTier)
	if degreeTier == DegreePhD && (strings.EqualFold(iso3, "GBR") || strings.EqualFold(iso3, "AUS") || strings.EqualFold(iso3, "CAN")) {
		return 36
	}
	if IsSTEMMajor(majorID) && pol.STEMPostStudyMonths > pol.PostStudyWorkMonths {
		return pol.STEMPostStudyMonths
	}
	if pol.PostStudyWorkMonths <= 0 {
		return 12
	}
	return pol.PostStudyWorkMonths
}

// IntlTuitionMultForISO returns the international tuition multiplier relative to domestic students.
func IntlTuitionMultForISO(targetISO, citISO string) float64 {
	t := strings.ToUpper(strings.TrimSpace(targetISO))
	c := strings.ToUpper(strings.TrimSpace(citISO))
	if t == "" || t == c {
		return 1.0
	}
	if c != "" {
		if okBloc, _ := SharesMobilityBloc([]string{c}, t); okBloc {
			return 1.0
		}
	}
	switch t {
	case "DEU", "AUT", "ARG", "CZE", "GRC":
		return 1.0
	case "FRA", "ESP", "ITA", "BEL", "PRT":
		return 1.20
	case "NOR", "SWE", "FIN", "DNK":
		return 2.20
	case "CAN", "NLD", "IRL", "JPN", "KOR", "CHE":
		return 2.40
	case "GBR", "AUS", "NZL", "SGP":
		return 2.80
	case "USA":
		return 3.00
	default:
		return 2.00
	}
}

// MeetsStudyAbroadLanguageGate verifies host primary fluency >= 60 (B2) or English >= 70 (B2+) in English-capable hubs.
func MeetsStudyAbroadLanguageGate(fluencies map[string]float64, targetISO string) (bool, string) {
	hostID, hostScore := HostLanguageFluency(fluencies, targetISO)
	if hostScore >= 60.0 {
		return true, hostID
	}
	prof := CountryLanguageProfileForISO(targetISO)
	if prof.EnglishTier == EnglishTierHigh || prof.EnglishTier == EnglishTierModerate {
		if fluencies[LangEnglish] >= 70.0 {
			return true, LangEnglish
		}
	}
	return false, ""
}

// StudentVisaOddsInput parameterizes foreign student visa approval calculation.
type StudentVisaOddsInput struct {
	TargetISO3     string
	PassportTier   int
	FundsRatio     float64 // available cash / (upfront + 12m subsistence), >= 1.0
	Edu            float64
	LegalStatus    string
	ComplianceRisk float64
	SanctionRisk   float64
	HasFullFunding bool
	CriminalRecord []ConvictionRecord
	NowTick        kernel.Tick
}

// ComputeStudentVisaOdds computes F-1 / Student Route visa odds anchored at p0 = 0.72.
func ComputeStudentVisaOdds(in StudentVisaOddsInput) LogOddsResult {
	var factors []LogOddsFactor
	switch in.PassportTier {
	case 1:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.passport_tier", LogOddsDelta: 0.65})
	case 2:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.passport_tier", LogOddsDelta: 0.15})
	case 3:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.passport_tier", LogOddsDelta: -0.25})
	case 4:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.passport_tier", LogOddsDelta: -0.70})
	}
	if in.HasFullFunding || in.FundsRatio >= 1.5 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.student_funds", LogOddsDelta: 0.30})
	}
	if in.Edu >= 75 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.education", LogOddsDelta: 0.25})
	} else if in.Edu < 45 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.education", LogOddsDelta: -0.30})
	}
	if in.LegalStatus != "" && in.LegalStatus != LegalStatusClean {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_strict", LogOddsDelta: -1.40})
	} else if in.ComplianceRisk >= 50 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_strict", LogOddsDelta: -0.45})
	}
	if len(in.CriminalRecord) > 0 {
		visaStrict := CountryLanguageProfileForISO(in.TargetISO3).VisaCriminalStrictness
		if _, recDelta := EvaluateCriminalVisaImpact(in.CriminalRecord, visaStrict, in.NowTick); recDelta < 0 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_record", LogOddsDelta: recDelta})
		}
	}
	if in.SanctionRisk > 0.20 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.origin_crisis", LogOddsDelta: -in.SanctionRisk * 1.1})
	}
	return ComputeLogOdds(0.72, factors, 0.08, 0.96)
}

// WHVPartnerGroup lists ~40 bilateral OECD/partner Working Holiday / Youth Mobility countries.
var WHVPartnerGroup = map[string]bool{
	"AUS": true, "NZL": true, "CAN": true, "GBR": true, "IRL": true,
	"DEU": true, "FRA": true, "ESP": true, "ITA": true, "NLD": true,
	"BEL": true, "AUT": true, "SWE": true, "NOR": true, "DNK": true,
	"FIN": true, "PRT": true, "POL": true, "CZE": true, "SVK": true,
	"HUN": true, "EST": true, "LVA": true, "LTU": true, "LUX": true,
	"CHE": true, "ISL": true, "JPN": true, "KOR": true, "TWN": true,
	"SGP": true, "HKG": true, "CHL": true, "ARG": true, "URY": true,
	"MEX": true, "CRI": true, "PER": true, "ISR": true, "AND": true,
	"MCO": true, "SMR": true,
}

var whvAge35Extended = map[string]bool{
	"AUS": true, "CAN": true, "NZL": true, "FRA": true, "IRL": true, "DNK": true,
}

// WHVEligibility summarizes eligibility for Bilateral Working Holiday (12m) or Student Summer Work & Travel (4m).
type WHVEligibility struct {
	Eligible       bool
	IsStudentSWT   bool
	DurationMonths int
	ReasonCode     string
}

// WHVEligibilityFor checks bilateral 18-30/35 Working Holiday OR Student 18-29 Summer Work & Travel eligibility.
// monthInYear is 1-based calendar month (1..12).
func WHVEligibilityFor(citISO, targetISO string, ageYears int, enrolledDegree string, monthInYear int, used []string) WHVEligibility {
	c := strings.ToUpper(strings.TrimSpace(citISO))
	t := strings.ToUpper(strings.TrimSpace(targetISO))
	if t == "" || c == t {
		return WHVEligibility{ReasonCode: "whv_same_country"}
	}
	if okBloc, _ := SharesMobilityBloc([]string{c}, t); okBloc {
		return WHVEligibility{ReasonCode: "whv_free_move_held"}
	}
	if ageYears < 18 {
		return WHVEligibility{ReasonCode: "whv_age_under_18"}
	}
	if slices.Contains(used, t) {
		return WHVEligibility{ReasonCode: "whv_already_used"}
	}

	// 1. Enrolled University Student Summer Work & Travel (USA J-1 SWT / Euro 4m seasonal).
	if enrolledDegree != "" && ageYears >= 18 && ageYears <= 29 {
		if (t == "USA" || WHVPartnerGroup[t]) && monthInYear >= 4 && monthInYear <= 8 {
			return WHVEligibility{Eligible: true, IsStudentSWT: true, DurationMonths: 4, ReasonCode: "ok_swt"}
		}
	}

	// 2. Bilateral Reciprocal WHV (18-30 default, 18-35 for extended partner pair).
	if !WHVPartnerGroup[c] || !WHVPartnerGroup[t] {
		return WHVEligibility{ReasonCode: "whv_no_bilateral_treaty"}
	}
	maxAge := 30
	if whvAge35Extended[c] || whvAge35Extended[t] {
		maxAge = 35
	}
	if ageYears > maxAge {
		return WHVEligibility{ReasonCode: "whv_age_exceeded"}
	}
	return WHVEligibility{Eligible: true, IsStudentSWT: false, DurationMonths: 12, ReasonCode: "ok_whv"}
}

// CanWorkOnSeasonalWHV enforces seasonal / entry-tier Rung 1-2 work restrictions on Working Holiday permits.
func CanWorkOnSeasonalWHV(sectorID, trackID string, rung int) bool {
	if rung > 2 {
		return false
	}
	switch sectorID {
	case "consumer", "real_estate", "tech":
		return true
	}
	switch trackID {
	case "transport", "education", "sports", "coaching", "creative", "hospitality", "agritech":
		return true
	}
	return false
}

// CheckVisaJobRestrictions evaluates work-hour, campus-only, seasonal sector, and 6m single-employer caps
// for active temporary permits (VisaStudent, VisaWorkingHoliday). Returns (allowed, salaryMult, bwMult, blockDetail).
func CheckVisaJobRestrictions(
	pc PersonComponent,
	primaryCitISO string,
	targetISO string,
	sectorID string,
	trackID string,
	rung int,
	firmID kernel.EntityID,
	curTick kernel.Tick,
) (bool, float64, float64, string) {
	t := strings.ToUpper(strings.TrimSpace(targetISO))
	if HasCitizenship(pc, primaryCitISO, t) {
		return true, 1.0, 1.0, ""
	}
	if okBloc, _ := SharesMobilityBloc(EffectiveCitizenships(pc, primaryCitISO), t); okBloc {
		return true, 1.0, 1.0, ""
	}
	av := FindActiveVisa(pc.ActiveVisas, t, curTick)
	if av == nil {
		return true, 1.0, 1.0, ""
	}
	switch av.Kind {
	case VisaStudent:
		if rung > 2 {
			return false, 0, 0, "student_visa_rung_limit"
		}
		pol := StudentWorkPolicyForISO(t, pc.EnrolledDegree)
		if pol.CampusOnly {
			onCampus := trackID == "science" || trackID == "education" || (sectorID == "consumer" && rung <= 1)
			if !onCampus {
				return false, 0, 0, "student_visa_campus_only"
			}
		}
		frac := pol.PartTimeFraction
		if frac <= 0 || frac > 1.0 {
			frac = 0.50
		}
		if pc.EnrolledDegree == DegreePhD && pol.PhDWorkFullTime {
			frac = 1.0
		}
		return true, frac, frac, ""

	case VisaWorkingHoliday:
		if !CanWorkOnSeasonalWHV(sectorID, trackID, rung) {
			return false, 0, 0, "whv_seasonal_role_limit"
		}
		if firmID != 0 && pc.WHVCurrentEmployerID == firmID && pc.WHVCurrentEmployerMonths >= 6 {
			return false, 0, 0, "whv_employer_6m_cap"
		}
		return true, 1.0, 1.0, ""
	}
	return true, 1.0, 1.0, ""
}

// ComputeWHVVisaOdds computes approval odds for Working Holiday / SWT visas (high approval p0=0.84).
func ComputeWHVVisaOdds(passportTier int, legalStatus string, complianceRisk, sanctionRisk float64) LogOddsResult {
	var factors []LogOddsFactor
	switch passportTier {
	case 1:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.passport_tier", LogOddsDelta: 0.40})
	case 3:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.passport_tier", LogOddsDelta: -0.25})
	case 4:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.passport_tier", LogOddsDelta: -0.60})
	}
	if legalStatus != "" && legalStatus != LegalStatusClean {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_strict", LogOddsDelta: -1.40})
	} else if complianceRisk >= 50 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_strict", LogOddsDelta: -0.45})
	}
	if sanctionRisk > 0.25 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.origin_crisis", LogOddsDelta: -sanctionRisk * 1.1})
	}
	return ComputeLogOdds(0.84, factors, 0.12, 0.96)
}

// ComputeSpouseVisaOdds computes Spousal / Fiancé Visa approval odds anchored at p0 = 0.88
// with explicit sham-marriage consular scrutiny (-1.2 log-odds) when engaged or married < 3 months.
func ComputeSpouseVisaOdds(
	strength float64,
	relMonths int,
	marriedMonths int,
	isEngaged bool,
	legalStatus string,
	complianceRisk float64,
	sanctionRisk float64,
) LogOddsResult {
	var factors []LogOddsFactor
	if strength >= 80 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.rel_history", LogOddsDelta: 0.35})
	}
	if relMonths >= 24 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.residency_tenure", LogOddsDelta: 0.30})
	}
	if isEngaged || marriedMonths < 3 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.sham_marriage_risk", LogOddsDelta: -1.20})
	}
	if legalStatus != "" && legalStatus != LegalStatusClean {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_strict", LogOddsDelta: -1.30})
	} else if complianceRisk >= 50 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_strict", LogOddsDelta: -0.50})
	}
	if sanctionRisk > 0.25 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.origin_crisis", LogOddsDelta: -sanctionRisk})
	}
	return ComputeLogOdds(0.88, factors, 0.10, 0.97)
}

// FamilyFinancialMultiplier returns the G3 accompanying-family threshold multiplier (1.35x vs 1.0x).
func FamilyFinancialMultiplier(accompanyFamily bool) float64 {
	if accompanyFamily {
		return 1.35
	}
	return 1.0
}
