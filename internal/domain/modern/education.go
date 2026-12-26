package modern

import (
	"cmp"
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// Canonical school enrollment statuses for PersonComponent.SchoolStatus (v0.6).
const (
	SchoolStatusNotYet      = "not_yet"
	SchoolStatusEnrolled    = "enrolled"
	SchoolStatusNotEnrolled = "not_enrolled"
	SchoolStatusNightSchool = "night_school"
	SchoolStatusCompleted   = "completed"
)

// Canonical secondary education focus tracks.
const (
	TrackSTEM       = "stem"
	TrackEconomics  = "economics"
	TrackHumanities = "humanities"
	TrackTrades     = "trades"
	TrackAthletics  = "athletics"
)

// Canonical higher-education / vocational degree tiers (ISCED 2011 aligned, v0.8.0).
const (
	DegreeVocational   = "vocational"   // ISCED 4/5
	DegreeBachelors    = "bachelors"    // ISCED 6
	DegreeMasters      = "masters"      // ISCED 7A
	DegreeMBA          = "mba"          // ISCED 7B
	DegreeProfessional = "professional" // ISCED 7P: Staatsexamen / Специалитет / MD / JD / MBBS
	DegreePhD          = "phd"          // ISCED 8
)

// AllDegreeTiers returns the 6 canonical ISCED 2011 engine degree tiers in ascending academic order.
func AllDegreeTiers() []string {
	return []string{
		DegreeVocational,
		DegreeBachelors,
		DegreeMasters,
		DegreeMBA,
		DegreeProfessional,
		DegreePhD,
	}
}

// Canonical parent-funded child schooling plans.
const (
	ChildSchoolPublic  = "public"
	ChildSchoolTutored = "tutored"
	ChildSchoolPrivate = "private"
)

// Canonical categorized Opportunity pools and campaign tiers.
const (
	OppCatCareer     = "career"
	OppCatUniversity = "university"
	OppCatBusiness   = "business"
	OppCatLife       = "life"

	OppTierLikely  = "likely"
	OppTierStretch = "stretch"
	OppTierDream   = "dream"
)

// DegreeSpec describes duration, tuition, admission floor, and graduation bonuses for one degree tier.
type DegreeSpec struct {
	Tier           string
	DurationMonths int
	TuitionUSD     kernel.Amount // 2026 real USD minor units
	MinEducation   float64
	GradEduBonus   float64
	GradRepBonus   float64
	MonthlyEduGain float64
	BandwidthCost  int
	RequiresDegree string // optional prerequisite degree tier (softly bypassable with high Edu)
}

// DegreeSpecFor returns the canonical baseline specification for all 6 ISCED 2011 degree tiers.
func DegreeSpecFor(tier string) (DegreeSpec, bool) {
	switch tier {
	case DegreeVocational:
		return DegreeSpec{
			Tier:           DegreeVocational,
			DurationMonths: 24,
			TuitionUSD:     400_000, // $4,000
			MinEducation:   24,
			GradEduBonus:   12,
			GradRepBonus:   4,
			MonthlyEduGain: 0.50,
			BandwidthCost:  14,
		}, true
	case DegreeBachelors:
		return DegreeSpec{
			Tier:           DegreeBachelors,
			DurationMonths: 48,
			TuitionUSD:     1_800_000, // $18,000
			MinEducation:   40,
			GradEduBonus:   18,
			GradRepBonus:   8,
			MonthlyEduGain: 0.55,
			BandwidthCost:  18,
		}, true
	case DegreeMasters:
		return DegreeSpec{
			Tier:           DegreeMasters,
			DurationMonths: 24,
			TuitionUSD:     2_000_000, // $20,000
			MinEducation:   54,
			GradEduBonus:   14,
			GradRepBonus:   9,
			MonthlyEduGain: 0.52,
			BandwidthCost:  18,
			RequiresDegree: DegreeBachelors,
		}, true
	case DegreeMBA:
		return DegreeSpec{
			Tier:           DegreeMBA,
			DurationMonths: 24,
			TuitionUSD:     3_400_000, // $34,000
			MinEducation:   56,
			GradEduBonus:   12,
			GradRepBonus:   13,
			MonthlyEduGain: 0.50,
			BandwidthCost:  18,
			RequiresDegree: DegreeBachelors,
		}, true
	case DegreeProfessional:
		return DegreeSpec{
			Tier:           DegreeProfessional,
			DurationMonths: 48,
			TuitionUSD:     3_600_000, // $36,000
			MinEducation:   58,
			GradEduBonus:   22,
			GradRepBonus:   12,
			MonthlyEduGain: 0.58,
			BandwidthCost:  22,
		}, true
	case DegreePhD:
		return DegreeSpec{
			Tier:           DegreePhD,
			DurationMonths: 48,
			TuitionUSD:     1_000_000, // $10,000 net of research stipend
			MinEducation:   64,
			GradEduBonus:   22,
			GradRepBonus:   15,
			MonthlyEduGain: 0.60,
			BandwidthCost:  20,
			RequiresDegree: DegreeMasters,
		}, true
	default:
		return DegreeSpec{}, false
	}
}

// IsValidSecondaryTrack reports whether track is one of the 5 canonical secondary study tracks.
func IsValidSecondaryTrack(track string) bool {
	switch track {
	case TrackSTEM, TrackEconomics, TrackHumanities, TrackTrades, TrackAthletics:
		return true
	default:
		return false
	}
}

// IsValidChildSchoolPlan reports whether plan is public, tutored, or private.
func IsValidChildSchoolPlan(plan string) bool {
	switch plan {
	case ChildSchoolPublic, ChildSchoolTutored, ChildSchoolPrivate:
		return true
	default:
		return false
	}
}

// ChildSchoolPlanCostMult returns the incremental monthly median-wage fraction for a child's schooling plan.
func ChildSchoolPlanCostMult(plan string) float64 {
	switch plan {
	case ChildSchoolTutored:
		return 0.08
	case ChildSchoolPrivate:
		return 0.20
	default:
		return 0.0
	}
}

// ChildSchoolPlanEduBonus returns the monthly extra base education gain for tutored or private schooling.
func ChildSchoolPlanEduBonus(plan string) float64 {
	switch plan {
	case ChildSchoolTutored:
		return 0.08
	case ChildSchoolPrivate:
		return 0.16
	default:
		return 0.0
	}
}

func schoolGapWealthMultiplier(wealthTier string, childLabourRate float64, schoolPlan string) float64 {
	clampedLabour := clampApt(childLabourRate, 0, 0.50)
	wMult := 1.0
	switch wealthTier {
	case FamilyClassUltraWealthy:
		wMult = 0.15
	case FamilyClassAffluent, "top":
		wMult = 0.28
	case FamilyClassMiddleClass, "middle", "custom":
		wMult = 0.75
	case FamilyClassWorkingClass:
		wMult = 1.35 + 0.80*clampedLabour
	case FamilyClassExtremePoverty, "bottom":
		wMult = 1.85 + 1.40*clampedLabour
	}
	switch schoolPlan {
	case ChildSchoolPrivate:
		wMult *= 0.25
	case ChildSchoolTutored:
		wMult *= 0.50
	}
	return wMult
}

// PrimaryEnrollChance computes the clean-room calibrated probability of enrolling in primary school at Age 6
// using non-enrollment gap scaling (1 - (1 - p_country) * wMult) so OECD low-wealth attendance stays >= 95%.
func PrimaryEnrollChance(countryRate float64, wealthTier string, childLabourRate float64, schoolPlan string) float64 {
	if countryRate <= 0 {
		countryRate = 0.92
	}
	gap := clampApt(1.0-countryRate, 0.005, 0.85)
	wMult := schoolGapWealthMultiplier(wealthTier, childLabourRate, schoolPlan)
	return clampApt(1.0-gap*wMult, 0.25, 0.995)
}

// SecondaryEnrollChance computes the clean-room calibrated probability of entering secondary school at Age 12.
func SecondaryEnrollChance(countryRate float64, wealthTier string, childLabourRate float64, schoolPlan string, completedPrimary bool) float64 {
	if countryRate <= 0 {
		countryRate = 0.85
	}
	gap := clampApt(1.0-countryRate, 0.005, 0.85)
	wMult := schoolGapWealthMultiplier(wealthTier, childLabourRate, schoolPlan)
	p := 1.0 - gap*wMult
	if !completedPrimary {
		p *= 0.62
	}
	return clampApt(p, 0.15, 0.99)
}

// SecondaryCompletionChance computes the conditional probability of graduating upper secondary school at Age 18
// using UNESCO/WDI UpperSecCompletionRate (Schema v3 D2), wealth tier, child labor, school plan, and current Education.
func SecondaryCompletionChance(upperSecRate, secondaryEnrollRate float64, wealthTier string, childLabourRate float64, schoolPlan string, edu float64) float64 {
	if upperSecRate <= 0 {
		return 0.98
	}
	denom := max(secondaryEnrollRate, upperSecRate)
	if denom <= 0 {
		denom = 1.0
	}
	condRate := clampApt(upperSecRate/denom, 0.35, 0.995)
	gap := clampApt(1.0-condRate, 0.005, 0.65)
	wMult := schoolGapWealthMultiplier(wealthTier, childLabourRate, schoolPlan)
	eduBonus := clampApt((edu-25.0)*0.004, -0.05, 0.08)
	return clampApt(1.0-gap*wMult+eduBonus, 0.35, 0.995)
}

// ScholarshipDiscount returns the tuition discount fraction (0.0, 0.50, or 1.00) granted for merit or athletic talent.
func ScholarshipDiscount(inn InnateAttributes, cong []string, edu, minEdu float64) float64 {
	n := inn.Normalized()
	if HasTrait(cong, CongProdigy) || (n.Intellect >= 16 && edu >= minEdu+14) {
		return 1.0 // full merit scholarship
	}
	if HasTrait(cong, CongQuick) || HasTrait(cong, CongSportsTalent) || n.Intellect >= 14 || edu >= minEdu+18 {
		return 0.50 // half merit / athletic scholarship
	}
	return 0.0
}

// DegreeAdmissionOdds returns transparent admission odds components for a higher-education tier.
func DegreeAdmissionOdds(
	spec DegreeSpec,
	edu float64,
	inn InnateAttributes,
	cong []string,
	countryTertiary float64,
	hasDegrees []string,
) (baseRate, eduDelta, aptDelta, tertiaryDelta, luckDelta float64) {
	if countryTertiary <= 0 {
		countryTertiary = 0.50
	}
	switch spec.Tier {
	case DegreeVocational:
		baseRate = 0.78
	case DegreeBachelors:
		baseRate = 0.62
	case DegreeMasters:
		baseRate = 0.58
	case DegreeMBA:
		baseRate = 0.52
	case DegreeProfessional:
		baseRate = 0.48
	case DegreePhD:
		baseRate = 0.44
	default:
		baseRate = 0.55
	}
	eduDelta = clampApt((edu-spec.MinEducation)*0.012, -0.35, 0.28)
	if spec.RequiresDegree != "" && !SatisfiesDegree(nil, hasDegrees, spec.RequiresDegree, "", "", false) {
		if spec.Tier == DegreePhD && SatisfiesDegree(nil, hasDegrees, DegreeBachelors, "", "", false) {
			eduDelta -= 0.04
		} else {
			eduDelta -= 0.12
		}
	}
	n := inn.Normalized()
	aptDelta = clampApt(float64(n.Intellect-10)*0.012, -0.10, 0.12)
	if HasTrait(cong, CongProdigy) {
		aptDelta += 0.08
	} else if HasTrait(cong, CongSportsTalent) && spec.Tier == DegreeBachelors {
		aptDelta += 0.06
	}
	tertiaryDelta = clampApt((countryTertiary-0.50)*0.22, -0.10, 0.10)
	luckDelta = LuckOddsBias(inn, cong)
	return baseRate, eduDelta, aptDelta, tertiaryDelta, luckDelta
}

// HasDegree reports whether degrees contains tier.
func HasDegree(degrees []string, tier string) bool {
	return slices.Contains(degrees, tier)
}

// CareerRungStep stores the next rung transition in a multi-rung career ladder so career.System
// can evaluate organic promotions without importing packs.
type CareerRungStep struct {
	NextCareerID  string
	NextRung      int
	NextWageMult  float64
	NextBandwidth int
	MinEducation  float64
	PreferredDeg  string
}

// NextCareerRung returns the promotion target for a canonical modern-2026 career ID (single-branch fallback).
func NextCareerRung(careerDefID string) (CareerRungStep, bool) {
	switch careerDefID {
	// Tech Ladder (dual IC / Management)
	case "it_support_tech":
		return CareerRungStep{NextCareerID: "junior_developer", NextRung: 2, NextWageMult: 1.15, NextBandwidth: 44, MinEducation: 38, PreferredDeg: DegreeBachelors}, true
	case "junior_developer":
		return CareerRungStep{NextCareerID: "software_engineer", NextRung: 3, NextWageMult: 1.48, NextBandwidth: 46, MinEducation: 48, PreferredDeg: DegreeBachelors}, true
	case "software_engineer":
		return CareerRungStep{NextCareerID: "senior_software_engineer", NextRung: 4, NextWageMult: 1.82, NextBandwidth: 48, MinEducation: 58, PreferredDeg: DegreeBachelors}, true
	case "senior_software_engineer":
		return CareerRungStep{NextCareerID: "staff_engineer", NextRung: 5, NextWageMult: 2.15, NextBandwidth: 50, MinEducation: 66, PreferredDeg: DegreeBachelors}, true
	case "staff_engineer":
		return CareerRungStep{NextCareerID: "principal_architect", NextRung: 6, NextWageMult: 2.50, NextBandwidth: 52, MinEducation: 74, PreferredDeg: DegreeMasters}, true
	case "tech_team_lead":
		return CareerRungStep{NextCareerID: "engineering_manager", NextRung: 5, NextWageMult: 2.20, NextBandwidth: 54, MinEducation: 64, PreferredDeg: DegreeBachelors}, true
	case "engineering_manager":
		return CareerRungStep{NextCareerID: "director_of_engineering", NextRung: 6, NextWageMult: 2.55, NextBandwidth: 56, MinEducation: 70, PreferredDeg: DegreeMBA}, true
	case "director_of_engineering":
		return CareerRungStep{NextCareerID: "vp_of_engineering", NextRung: 7, NextWageMult: 2.85, NextBandwidth: 58, MinEducation: 76, PreferredDeg: DegreeMBA}, true

	// Finance Ladder
	case "bank_teller":
		return CareerRungStep{NextCareerID: "junior_analyst", NextRung: 2, NextWageMult: 1.22, NextBandwidth: 48, MinEducation: 40, PreferredDeg: DegreeBachelors}, true
	case "junior_analyst":
		return CareerRungStep{NextCareerID: "financial_associate", NextRung: 3, NextWageMult: 1.58, NextBandwidth: 50, MinEducation: 52, PreferredDeg: DegreeBachelors}, true
	case "financial_associate":
		return CareerRungStep{NextCareerID: "senior_quant_analyst", NextRung: 4, NextWageMult: 1.95, NextBandwidth: 50, MinEducation: 62, PreferredDeg: DegreeMasters}, true
	case "senior_quant_analyst":
		return CareerRungStep{NextCareerID: "principal_strategist", NextRung: 5, NextWageMult: 2.45, NextBandwidth: 52, MinEducation: 72, PreferredDeg: DegreeMasters}, true
	case "finance_manager":
		return CareerRungStep{NextCareerID: "finance_director", NextRung: 5, NextWageMult: 2.28, NextBandwidth: 54, MinEducation: 66, PreferredDeg: DegreeMBA}, true
	case "finance_director":
		return CareerRungStep{NextCareerID: "vp_finance", NextRung: 6, NextWageMult: 2.75, NextBandwidth: 56, MinEducation: 74, PreferredDeg: DegreeMBA}, true

	// Medicine, Surgery & Allied Health
	case "clinical_nurse":
		return CareerRungStep{NextCareerID: "senior_clinical_nurse", NextRung: 2, NextWageMult: 1.38, NextBandwidth: 46, MinEducation: 48, PreferredDeg: DegreeBachelors}, true
	case "senior_clinical_nurse":
		return CareerRungStep{NextCareerID: "nurse_practitioner", NextRung: 3, NextWageMult: 1.94, NextBandwidth: 48, MinEducation: 60, PreferredDeg: DegreeMasters}, true
	case "general_dentist":
		return CareerRungStep{NextCareerID: "dental_surgeon", NextRung: 4, NextWageMult: 2.25, NextBandwidth: 48, MinEducation: 68, PreferredDeg: DegreeProfessional}, true
	case "medical_resident":
		return CareerRungStep{NextCareerID: "attending_physician", NextRung: 3, NextWageMult: 2.65, NextBandwidth: 50, MinEducation: 66, PreferredDeg: DegreeProfessional}, true
	case "surgical_resident":
		return CareerRungStep{NextCareerID: "attending_surgeon", NextRung: 3, NextWageMult: 3.15, NextBandwidth: 56, MinEducation: 70, PreferredDeg: DegreeProfessional}, true
	case "emergency_physician":
		return CareerRungStep{NextCareerID: "senior_consultant_physician", NextRung: 4, NextWageMult: 3.30, NextBandwidth: 50, MinEducation: 74, PreferredDeg: DegreeProfessional}, true
	case "attending_physician":
		return CareerRungStep{NextCareerID: "senior_consultant_physician", NextRung: 4, NextWageMult: 3.30, NextBandwidth: 50, MinEducation: 74, PreferredDeg: DegreeProfessional}, true
	case "attending_surgeon":
		return CareerRungStep{NextCareerID: "senior_surgeon", NextRung: 4, NextWageMult: 3.65, NextBandwidth: 56, MinEducation: 78, PreferredDeg: DegreeProfessional}, true
	case "senior_consultant_physician":
		return CareerRungStep{NextCareerID: "chief_clinical_specialist", NextRung: 5, NextWageMult: 3.70, NextBandwidth: 52, MinEducation: 80, PreferredDeg: DegreeProfessional}, true
	case "senior_surgeon":
		return CareerRungStep{NextCareerID: "chief_of_surgery", NextRung: 5, NextWageMult: 4.10, NextBandwidth: 56, MinEducation: 84, PreferredDeg: DegreeProfessional}, true
	case "medical_dept_head":
		return CareerRungStep{NextCareerID: "chief_medical_officer", NextRung: 5, NextWageMult: 3.85, NextBandwidth: 56, MinEducation: 78, PreferredDeg: DegreeProfessional}, true

	// Law & Jurisprudence
	case "paralegal_specialist":
		return CareerRungStep{NextCareerID: "legal_trainee_clerk", NextRung: 2, NextWageMult: 1.28, NextBandwidth: 50, MinEducation: 54, PreferredDeg: DegreeProfessional}, true
	case "compliance_legal_analyst":
		return CareerRungStep{NextCareerID: "in_house_counsel", NextRung: 3, NextWageMult: 1.68, NextBandwidth: 48, MinEducation: 58, PreferredDeg: DegreeProfessional}, true
	case "junior_legal_associate", "legal_trainee_clerk":
		return CareerRungStep{NextCareerID: "legal_associate", NextRung: 3, NextWageMult: 1.90, NextBandwidth: 52, MinEducation: 60, PreferredDeg: DegreeProfessional}, true
	case "judicial_clerk":
		return CareerRungStep{NextCareerID: "trial_judge", NextRung: 4, NextWageMult: 2.30, NextBandwidth: 50, MinEducation: 72, PreferredDeg: DegreeProfessional}, true
	case "legal_associate":
		return CareerRungStep{NextCareerID: "senior_litigation_counsel", NextRung: 4, NextWageMult: 2.45, NextBandwidth: 52, MinEducation: 68, PreferredDeg: DegreeProfessional}, true
	case "in_house_counsel":
		return CareerRungStep{NextCareerID: "general_counsel_clo", NextRung: 5, NextWageMult: 3.45, NextBandwidth: 54, MinEducation: 78, PreferredDeg: DegreeProfessional}, true
	case "public_defender":
		return CareerRungStep{NextCareerID: "senior_litigation_counsel", NextRung: 4, NextWageMult: 2.45, NextBandwidth: 52, MinEducation: 68, PreferredDeg: DegreeProfessional}, true
	case "assistant_prosecutor":
		return CareerRungStep{NextCareerID: "senior_prosecutor", NextRung: 4, NextWageMult: 2.15, NextBandwidth: 52, MinEducation: 70, PreferredDeg: DegreeProfessional}, true
	case "senior_prosecutor":
		return CareerRungStep{NextCareerID: "attorney_general", NextRung: 5, NextWageMult: 2.65, NextBandwidth: 56, MinEducation: 78, PreferredDeg: DegreeProfessional}, true
	case "senior_litigation_counsel":
		return CareerRungStep{NextCareerID: "principal_counsel", NextRung: 5, NextWageMult: 2.95, NextBandwidth: 52, MinEducation: 76, PreferredDeg: DegreeProfessional}, true
	case "senior_corporate_counsel":
		return CareerRungStep{NextCareerID: "managing_law_partner", NextRung: 5, NextWageMult: 3.60, NextBandwidth: 58, MinEducation: 76, PreferredDeg: DegreeProfessional}, true
	case "legal_practice_lead":
		return CareerRungStep{NextCareerID: "managing_law_partner", NextRung: 5, NextWageMult: 3.60, NextBandwidth: 58, MinEducation: 76, PreferredDeg: DegreeProfessional}, true
	case "trial_judge":
		return CareerRungStep{NextCareerID: "appellate_judge", NextRung: 5, NextWageMult: 2.72, NextBandwidth: 50, MinEducation: 78, PreferredDeg: DegreeProfessional}, true
	case "appellate_judge":
		return CareerRungStep{NextCareerID: "supreme_court_justice", NextRung: 6, NextWageMult: 3.15, NextBandwidth: 52, MinEducation: 84, PreferredDeg: DegreeProfessional}, true

	// Scientist & Research Track
	case "research_assistant":
		return CareerRungStep{NextCareerID: "research_associate", NextRung: 2, NextWageMult: 1.22, NextBandwidth: 45, MinEducation: 54, PreferredDeg: DegreeMasters}, true
	case "research_associate":
		return CareerRungStep{NextCareerID: "postdoc_researcher", NextRung: 3, NextWageMult: 1.45, NextBandwidth: 46, MinEducation: 64, PreferredDeg: DegreePhD}, true
	case "postdoc_researcher":
		return CareerRungStep{NextCareerID: "senior_research_scientist", NextRung: 4, NextWageMult: 2.20, NextBandwidth: 48, MinEducation: 72, PreferredDeg: DegreePhD}, true
	case "senior_research_scientist":
		return CareerRungStep{NextCareerID: "distinguished_fellow", NextRung: 5, NextWageMult: 2.95, NextBandwidth: 48, MinEducation: 82, PreferredDeg: DegreePhD}, true
	case "principal_investigator":
		return CareerRungStep{NextCareerID: "lab_director", NextRung: 5, NextWageMult: 3.05, NextBandwidth: 54, MinEducation: 80, PreferredDeg: DegreePhD}, true

	// Energy & Trades Ladder
	case "field_technician":
		return CareerRungStep{NextCareerID: "plant_engineer", NextRung: 2, NextWageMult: 1.50, NextBandwidth: 46, MinEducation: 46, PreferredDeg: DegreeBachelors}, true
	case "plant_engineer":
		return CareerRungStep{NextCareerID: "senior_grid_engineer", NextRung: 3, NextWageMult: 2.10, NextBandwidth: 48, MinEducation: 64, PreferredDeg: DegreeBachelors}, true

	// Consumer & Operations Ladder
	case "retail_associate":
		return CareerRungStep{NextCareerID: "store_manager", NextRung: 2, NextWageMult: 1.15, NextBandwidth: 46, MinEducation: 32}, true
	case "marketing_specialist":
		return CareerRungStep{NextCareerID: "principal_creative_director", NextRung: 3, NextWageMult: 1.95, NextBandwidth: 48, MinEducation: 58, PreferredDeg: DegreeBachelors}, true
	case "store_manager":
		return CareerRungStep{NextCareerID: "regional_ops_vp", NextRung: 3, NextWageMult: 1.98, NextBandwidth: 52, MinEducation: 58, PreferredDeg: DegreeMBA}, true

	// Real Estate & Defense Ladders
	case "property_manager":
		return CareerRungStep{NextCareerID: "senior_valuation_specialist", NextRung: 3, NextWageMult: 1.75, NextBandwidth: 44, MinEducation: 54, PreferredDeg: DegreeBachelors}, true
	case "defense_engineer":
		return CareerRungStep{NextCareerID: "chief_defense_architect", NextRung: 5, NextWageMult: 2.45, NextBandwidth: 54, MinEducation: 74, PreferredDeg: DegreePhD}, true

	default:
		return CareerRungStep{}, false
	}
}

// PromotionChance computes the annual rung-promotion probability weighted by performance, tenure,
// Charisma/Intellect, employer health, degree match, and LuckBias (baseline Rung 1 entry curve).
func PromotionChance(perf float64, tenureMonths int, inn InnateAttributes, cong []string, firmDistress int, degreeMatch bool) float64 {
	return PromotionChanceForRung(1, perf, tenureMonths, inn, cong, firmDistress, degreeMatch)
}

// PromotionChanceForRung computes smooth sigmoid annual promotion odds with monotonic rung decay (L1 -> L5, v2.19.0 I5).
func PromotionChanceForRung(currentRung int, perf float64, tenureMonths int, inn InnateAttributes, cong []string, firmDistress int, degreeMatch bool) float64 {
	if perf <= 0 || tenureMonths < 6 {
		return 0
	}
	// Smooth performance & tenure sigmoid readiness factor replacing hard perf>=72 / tenure>=24 zero-cliffs.
	perfSig := 1.0 / (1.0 + math.Exp(-0.18*(perf-70.0)))
	tenureSig := 1.0 / (1.0 + math.Exp(-0.22*(float64(tenureMonths)-18.0)))
	readiness := perfSig * tenureSig
	var base float64
	switch {
	case currentRung <= 1:
		base = 0.26
	case currentRung == 2:
		base = 0.17
	case currentRung == 3:
		base = 0.105
	default:
		base = 0.048
	}
	n := inn.Normalized()
	factors := []LogOddsFactor{
		{LabelKey: "perf", LogOddsDelta: 0.055 * clampApt(perf-72, -20, 28)},
		{LabelKey: "tenure", LogOddsDelta: 0.015 * clampApt(float64(tenureMonths-24), -12, 60)},
		{LabelKey: "aptitude", LogOddsDelta: 0.05*float64(n.Charisma-10) + 0.04*float64(n.Intellect-10)},
		{LabelKey: "luck", LogOddsDelta: LuckOddsBias(inn, cong) * 2.5},
	}
	if degreeMatch {
		factors = append(factors, LogOddsFactor{LabelKey: "degree_match", LogOddsDelta: 0.55})
	}
	if firmDistress > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "distress", LogOddsDelta: -0.55 * float64(firmDistress)})
	}
	raw := ComputeLogOddsProb(base, factors, 0.005, 0.90)
	return clampApt(raw*readiness, 0.001, 0.90)
}

// LayoffHazard computes the monthly restructuring/layoff probability when an employer is distressed
// or national unemployment spikes (0 when employer is healthy and unemployment < 12%).
func LayoffHazard(unemp float64, firmDistress int, rung int, inn InnateAttributes, cong []string) float64 {
	return LayoffHazardWithRole(unemp, firmDistress, rung, 0.03, inn, cong)
}

// LayoffHazardWithRole weights the monthly restructuring/layoff probability by CareerDef.LayoffRisk.
func LayoffHazardWithRole(unemp float64, firmDistress, rung int, roleLayoffRisk float64, inn InnateAttributes, cong []string) float64 {
	if firmDistress < 2 && unemp < 0.12 {
		return 0
	}
	h := 0.0
	if firmDistress >= 2 {
		h += 0.025 * float64(firmDistress-1)
	}
	if unemp >= 0.12 {
		h += (unemp - 0.11) * 0.20
	}
	roleMult := 1.0
	if roleLayoffRisk > 0 {
		roleMult = clampApt(roleLayoffRisk/0.03, 0.50, 1.50)
	}
	h *= roleMult
	if rung >= 4 {
		h *= 0.80 // senior roles slightly insulated from routine cuts
	}
	h -= LuckOddsBias(inn, cong) * 0.20
	return clampApt(h, 0.0, 0.14)
}

// LayoffHazardWithRoleAndEPL models BLS JOLTS baseline separations + OECD EPL protection strictness
// (higher LayoffEPLMult = stronger dismissal protection = lower hazard, benchmarked to USA = 0.45)
// plus firm distress and macro unemployment shocks.
func LayoffHazardWithRoleAndEPL(unemp float64, firmDistress, rung int, roleLayoffRisk, layoffEPLStrictness, perf float64, inn InnateAttributes, cong []string) float64 {
	eplStrict := layoffEPLStrictness
	if eplStrict <= 0 {
		eplStrict = 0.45 // US at-will baseline when unset in synthetic fixtures
	}
	eplHazardMult := clampApt(0.45/clampApt(eplStrict, 0.35, 1.80), 0.25, 1.25)

	roleMult := 1.0
	if roleLayoffRisk > 0 {
		roleMult = clampApt(roleLayoffRisk/0.03, 0.50, 1.50)
	}

	annualBase := 0.115 * eplHazardMult * roleMult
	if perf > 0 && perf < 55 {
		annualBase *= 1.50
	} else if perf >= 80 {
		annualBase *= 0.65
	}
	h := AnnualToTickHazard(clampApt(annualBase, 0.005, 0.50), 12)

	if firmDistress >= 2 {
		h += 0.025 * float64(firmDistress-1) * roleMult * clampApt(eplHazardMult, 0.55, 1.15)
	}
	if unemp >= 0.12 {
		h += (unemp - 0.11) * 0.20 * roleMult
	}
	if rung >= 4 {
		h *= 0.80
	}
	h -= LuckOddsBias(inn, cong) * 0.04
	return clampApt(h, 0.0005, 0.14)
}

// AnnualDegreeDropoutHazard computes NCES/CGS-calibrated annual university attrition odds in log-odds space.
func AnnualDegreeDropoutHazard(tier string, edu, stress float64, inn InnateAttributes, cong []string, fullTimeEmployed bool, uniTier InstitutionTier, studyFocused bool) float64 {
	var base float64
	switch tier {
	case DegreeBachelors:
		base = 0.098
	case DegreePhD:
		base = 0.125
	case DegreeVocational:
		base = 0.145
	case DegreeMasters:
		base = 0.095
	case DegreeMBA:
		base = 0.070
	case DegreeProfessional:
		base = 0.045
	default:
		base = 0.10
	}
	minEdu := 40.0
	if spec, ok := DegreeSpecFor(tier); ok {
		minEdu = spec.MinEducation
	}
	n := inn.Normalized()
	factors := []LogOddsFactor{
		{LabelKey: "intellect", LogOddsDelta: -0.08 * float64(n.Intellect-10)},
		{LabelKey: "willpower", LogOddsDelta: -0.09 * float64(n.Willpower-10)},
		{LabelKey: "edu_margin", LogOddsDelta: -0.025 * clampApt(edu-minEdu, -20, 25)},
	}
	if stress >= 65 {
		factors = append(factors, LogOddsFactor{LabelKey: "stress", LogOddsDelta: 0.035 * (stress - 65)})
	}
	if fullTimeEmployed {
		factors = append(factors, LogOddsFactor{LabelKey: "full_time_work", LogOddsDelta: 0.45})
	}
	if studyFocused {
		factors = append(factors, LogOddsFactor{LabelKey: "study_focus", LogOddsDelta: -0.50})
	}
	switch uniTier {
	case UniTier1GlobalElite:
		factors = append(factors, LogOddsFactor{LabelKey: "uni_tier_1", LogOddsDelta: -0.45})
	case UniTier2NationalFlagship:
		factors = append(factors, LogOddsFactor{LabelKey: "uni_tier_2", LogOddsDelta: -0.18})
	case UniTier4OpenUnderresourced:
		factors = append(factors, LogOddsFactor{LabelKey: "uni_tier_4", LogOddsDelta: 0.35})
	case UniTier3StandardRegional:
		// Regional standard tier is the reference baseline (0 log-odds offset).
	default:
		// Empty or custom institution tier uses baseline odds.
	}
	if HasTrait(cong, CongProdigy) {
		factors = append(factors, LogOddsFactor{LabelKey: "prodigy", LogOddsDelta: -0.45})
	}
	if HasTrait(cong, CongSlowLearner) {
		factors = append(factors, LogOddsFactor{LabelKey: "slow_learner", LogOddsDelta: 0.35})
	}
	return ComputeLogOddsProb(base, factors, 0.01, 0.55)
}

// DefaultCareerIDForSector returns a canonical Rung 1-2 pack CareerDef ID for NPCs/peers employed in sectorID.
func DefaultCareerIDForSector(sectorID string) string {
	switch sectorID {
	case "tech":
		return "junior_developer"
	case "finance":
		return "junior_analyst"
	case "healthcare":
		return "clinical_nurse"
	case "legal":
		return "paralegal_specialist"
	case "energy":
		return "field_technician"
	case "real_estate":
		return "property_manager"
	case "defense":
		return "junior_defense_analyst"
	default:
		return "retail_associate"
	}
}

// OpportunityCategory maps an opportunity kind into one of the 4 categorized pools
// (career, university, business, life).
func OpportunityCategory(kind string) string {
	switch kind {
	case "job_offer", "headhunter_pitch", "research_fellowship":
		return OppCatCareer
	case "skill_grant", "uni_scholarship", "lab_exchange":
		return OppCatUniversity
	case "micro_venture", "cofounder_pitch", "franchise_buyout", "discount_property":
		return OppCatBusiness
	default:
		return OppCatLife
	}
}

type careerProgressionSpec struct {
	id             string
	rung           int
	minEdu         float64
	requiredDegree string
}

// canonicalCareerSpecs mirrors packs/modern-2026/careers.yaml progression metadata for fallback lookups.
var canonicalCareerSpecs = []careerProgressionSpec{
	// Rung 1 (Entry)
	{id: "retail_associate", rung: 1, minEdu: 15},
	{id: "bank_teller", rung: 1, minEdu: 22},
	{id: "it_support_tech", rung: 1, minEdu: 24, requiredDegree: DegreeVocational},
	{id: "field_technician", rung: 1, minEdu: 28, requiredDegree: DegreeVocational},
	{id: "paralegal_specialist", rung: 1, minEdu: 32, requiredDegree: DegreeVocational},
	{id: "research_assistant", rung: 1, minEdu: 44, requiredDegree: DegreeBachelors},
	// Rung 2 (Junior)
	{id: "store_manager", rung: 2, minEdu: 32},
	{id: "property_manager", rung: 2, minEdu: 35},
	{id: "junior_developer", rung: 2, minEdu: 38, requiredDegree: DegreeBachelors},
	{id: "marketing_specialist", rung: 2, minEdu: 40, requiredDegree: DegreeBachelors},
	{id: "junior_analyst", rung: 2, minEdu: 40, requiredDegree: DegreeBachelors},
	{id: "plant_engineer", rung: 2, minEdu: 46, requiredDegree: DegreeBachelors},
	// Rung 3 (Mid)
	{id: "software_engineer", rung: 3, minEdu: 48, requiredDegree: DegreeBachelors},
	{id: "financial_associate", rung: 3, minEdu: 52, requiredDegree: DegreeBachelors},
	{id: "senior_valuation_specialist", rung: 3, minEdu: 54, requiredDegree: DegreeBachelors},
	{id: "defense_engineer", rung: 3, minEdu: 58, requiredDegree: DegreeBachelors},
	{id: "principal_creative_director", rung: 3, minEdu: 58, requiredDegree: DegreeBachelors},
	{id: "regional_ops_vp", rung: 3, minEdu: 58, requiredDegree: DegreeMBA},
	{id: "senior_grid_engineer", rung: 3, minEdu: 64, requiredDegree: DegreeBachelors},
	{id: "energy_operations_director", rung: 3, minEdu: 64, requiredDegree: DegreeBachelors},
	// Rung 4 (Senior / Lead / Manager / Director)
	{id: "real_estate_director", rung: 4, minEdu: 56, requiredDegree: DegreeMBA},
	{id: "tech_team_lead", rung: 4, minEdu: 56, requiredDegree: DegreeBachelors},
	{id: "senior_software_engineer", rung: 4, minEdu: 58, requiredDegree: DegreeBachelors},
	{id: "finance_manager", rung: 4, minEdu: 60, requiredDegree: DegreeBachelors},
	{id: "senior_quant_analyst", rung: 4, minEdu: 62, requiredDegree: DegreeMasters},
	// Rung 5 (Staff / Manager / Director / Principal)
	{id: "staff_engineer", rung: 5, minEdu: 66, requiredDegree: DegreeBachelors},
	{id: "engineering_manager", rung: 5, minEdu: 64, requiredDegree: DegreeBachelors},
	{id: "finance_director", rung: 5, minEdu: 66, requiredDegree: DegreeMBA},
	{id: "principal_strategist", rung: 5, minEdu: 72, requiredDegree: DegreeMasters},
	{id: "defense_program_director", rung: 5, minEdu: 70, requiredDegree: DegreeMBA},
	{id: "chief_defense_architect", rung: 5, minEdu: 74, requiredDegree: DegreePhD},
	// Rung 6-7 (Principal / Director / VP)
	{id: "director_of_engineering", rung: 6, minEdu: 70, requiredDegree: DegreeMBA},
	{id: "principal_architect", rung: 6, minEdu: 74, requiredDegree: DegreeMasters},
	{id: "vp_finance", rung: 6, minEdu: 74, requiredDegree: DegreeMBA},
	{id: "vp_of_engineering", rung: 7, minEdu: 76, requiredDegree: DegreeMBA},
}

func eligibleRolesFor(edu float64, degrees []string, currentRung int, tier string) []string {
	if currentRung < 0 {
		currentRung = 0
	}
	var maxRung int
	var eduSlack float64
	switch tier {
	case OppTierDream:
		if currentRung == 0 {
			maxRung = 2
		} else if currentRung >= 5 {
			maxRung = 7
		} else {
			maxRung = currentRung + 1
		}
		eduSlack = 20
	case OppTierStretch:
		if currentRung == 0 {
			maxRung = 2
		} else {
			maxRung = currentRung + 1
			if maxRung > 6 {
				maxRung = 6
			}
		}
		eduSlack = 12
	default: // OppTierLikely
		if currentRung <= 1 {
			maxRung = 1
		} else {
			maxRung = currentRung
			if maxRung > 5 {
				maxRung = 5
			}
		}
		eduSlack = 4
	}

	var strict []careerProgressionSpec
	var degreeOnly []careerProgressionSpec
	for _, spec := range canonicalCareerSpecs {
		if spec.rung > maxRung {
			continue
		}
		if spec.requiredDegree != "" && !SatisfiesDegree(nil, degrees, spec.requiredDegree, "", "", false) {
			continue
		}
		degreeOnly = append(degreeOnly, spec)
		if spec.minEdu <= edu+eduSlack {
			strict = append(strict, spec)
		}
	}

	chosen := strict
	if len(chosen) == 0 {
		chosen = degreeOnly
	}
	if len(chosen) == 0 {
		return []string{"retail_associate", "bank_teller"}
	}

	// For Stretch & Dream tiers, prefer the top rung(s) available within the capped pool.
	if tier == OppTierDream || tier == OppTierStretch {
		topRung := 1
		for _, s := range chosen {
			if s.rung > topRung {
				topRung = s.rung
			}
		}
		var top []string
		for _, s := range chosen {
			if s.rung == topRung || (tier == OppTierStretch && s.rung >= topRung-1) {
				top = append(top, s.id)
			}
		}
		if len(top) > 0 {
			return top
		}
	}

	// For Likely tier, prefer roles matching the character's education band without over-promoting.
	var best []string
	for _, s := range chosen {
		if maxRung == 1 || s.rung >= maxRung-1 {
			best = append(best, s.id)
		}
	}
	if len(best) > 0 {
		return best
	}
	out := make([]string, 0, len(chosen))
	for _, s := range chosen {
		out = append(out, s.id)
	}
	return out
}

// JobSearchBoardInput encapsulates all read-only inputs for building the scored & stratified Job Search Board.
type JobSearchBoardInput struct {
	Careers           []CareerDef
	Faculties         []FacultyDef
	Edu               float64
	Earned            []EarnedDegree
	Legacy            []string
	ActiveCredTags    []string
	Congenital        []string
	WorkISO3          string
	HasMeister        bool
	History           []TrackExperience
	ActiveCareer      CareerComponent
	CurrentTick       kernel.Tick
	TargetTrack       string
	TargetBranch      string
	PublicationsCount int
	Hobbies           *HobbiesComponent
	AgeYears          int
	Reputation        float64
	Charisma          int
	MobilityImpaired  bool
	CoachMonths       int
	PrevBoardIDs      []string
	RNG               *kernel.RNG
}

// BuildJobSearchBoardCatalog builds up to 6 pack-driven job openings strictly respecting ISCED 2011 degrees,
// hard faculty gates, active jurisdiction credentials, experience ceilings, mobility conditions,
// strict explicit track filtering, and stratified 4-Primary / 2-Discovery Auto matching.
func BuildJobSearchBoardCatalog(in JobSearchBoardInput) []string {
	if len(in.Careers) == 0 {
		return BuildJobSearchBoard(in.Edu, in.Legacy, in.Congenital, in.ActiveCareer.Rung, in.RNG)
	}
	sorted := slices.Clone(in.Careers)
	slices.SortFunc(sorted, func(a, b CareerDef) int {
		return cmp.Compare(a.ID, b.ID)
	})
	effHist := EffectiveCareerHistory(in.History, in.ActiveCareer, in.CurrentTick)
	lame := HasTrait(in.Congenital, CongLame)
	mobImpaired := lame || in.MobilityImpaired
	hasBach := SatisfiesDegree(in.Earned, in.Legacy, DegreeBachelors, "", in.WorkISO3, in.HasMeister)
	coachMonths := in.CoachMonths
	if coachMonths == 0 {
		coachMonths = CoachingMonthsFromHistory(effHist)
	}
	age := in.AgeYears
	if age <= 0 {
		age = 22
	}
	cha := in.Charisma
	if cha <= 0 {
		cha = 10
	}
	hasTechSynergy := HasTechHobbySynergy(in.Hobbies)

	type scoredCandidate struct {
		def        CareerDef
		baseScore  float64
		boardScore float64
	}
	var matching []scoredCandidate
	var fallback []scoredCandidate
	for _, c := range sorted {
		if IsSpecialHobbyCareer(c.ID) {
			if okGate, _ := MeetsHobbyCareerGate(c.ID, age, in.Reputation, cha, hasBach, mobImpaired, coachMonths, in.Hobbies); !okGate {
				continue
			}
		}
		maxRung := EffectiveMaxRungForRole(
			c, effHist, in.ActiveCareer, in.Earned, in.Legacy,
			in.ActiveCredTags, in.WorkISO3, in.HasMeister, in.CurrentTick,
		)
		if c.Rung > maxRung {
			continue
		}
		if mobImpaired && c.ID == "field_technician" {
			continue
		}
		reqDeg := c.RequiredDegree
		if hasTechSynergy && (c.ID == "it_support_tech" || c.ID == "junior_developer") {
			reqDeg = ""
		}
		if reqDeg != "" && !SatisfiesDegree(in.Earned, in.Legacy, reqDeg, "", in.WorkISO3, in.HasMeister) {
			continue
		}
		mm := EvaluateCareerMajorMatch(c, in.Earned, in.Legacy, in.WorkISO3, in.HasMeister)
		if mm.HardBlocked {
			continue
		}
		if c.RequiredCredTag != "" && !slices.Contains(in.ActiveCredTags, c.RequiredCredTag) {
			continue
		}
		if c.MinEducation > in.Edu+22 {
			continue
		}
		base := ScoreCareerRelevance(
			c, in.Faculties, in.Edu, in.Earned, in.Legacy,
			in.ActiveCredTags, in.WorkISO3, in.HasMeister, effHist, in.ActiveCareer, in.CurrentTick, in.PublicationsCount,
		)
		jitter := 0.0
		if in.RNG != nil {
			jitter = in.RNG.Float64() * 22.0
		}
		stalePenalty := 0.0
		if len(in.PrevBoardIDs) > 0 && slices.Contains(in.PrevBoardIDs, c.ID) {
			stalePenalty = 18.0
		}
		sc := scoredCandidate{def: c, baseScore: base, boardScore: base + jitter - stalePenalty}
		fallback = append(fallback, sc)
		if in.TargetTrack != "" && careerTrackOf(c) != in.TargetTrack {
			continue
		}
		if in.TargetBranch != "" && c.Branch != "" && c.Branch != BranchCore && c.Branch != in.TargetBranch {
			continue
		}
		matching = append(matching, sc)
	}

	sortDesc := func(items []scoredCandidate) {
		slices.SortFunc(items, func(a, b scoredCandidate) int {
			if n := cmp.Compare(b.boardScore, a.boardScore); n != 0 {
				return n
			}
			if n := cmp.Compare(b.def.Rung, a.def.Rung); n != 0 {
				return n
			}
			return cmp.Compare(a.def.ID, b.def.ID)
		})
	}

	// Explicit Track Filter: strictly return matching unlocked roles (<= 6),
	// never silently falling back to unrelated tracks when a specific track is selected.
	if in.TargetTrack != "" {
		if len(matching) == 0 {
			return []string{}
		}
		sortDesc(matching)
		limit := min(len(matching), 6)
		out := make([]string, 0, limit)
		for i := 0; i < limit; i++ {
			out = append(out, matching[i].def.ID)
		}
		return out
	}

	pool := matching
	if len(pool) == 0 {
		pool = fallback
	}
	if len(pool) == 0 {
		return []string{"retail_associate", "bank_teller"}
	}
	sortDesc(pool)

	var primary []scoredCandidate
	var discovery []scoredCandidate
	for _, sc := range pool {
		if sc.baseScore >= 45.0 {
			primary = append(primary, sc)
		} else {
			discovery = append(discovery, sc)
		}
	}

	out := make([]string, 0, 6)
	dominantTrack := ""
	if len(primary) > 0 {
		dominantTrack = careerTrackOf(primary[0].def)
	}

	// Slots 1-4: Primary Fit (matching career track, exact academic major, or active regulated license).
	for i := 0; i < len(primary) && len(out) < 4; i++ {
		if !slices.Contains(out, primary[i].def.ID) {
			out = append(out, primary[i].def.ID)
		}
	}

	// Slots 5-6: Adjacent / Discovery (preferring distinct tracks outside dominant primary track).
	discAdded := 0
	usedDiscTracks := make(map[string]bool)
	for _, sc := range discovery {
		if discAdded >= 2 || len(out) >= 6 {
			break
		}
		tr := careerTrackOf(sc.def)
		if (dominantTrack != "" && tr == dominantTrack) || usedDiscTracks[tr] {
			continue
		}
		if !slices.Contains(out, sc.def.ID) {
			out = append(out, sc.def.ID)
			usedDiscTracks[tr] = true
			discAdded++
		}
	}
	for _, sc := range discovery {
		if discAdded >= 2 || len(out) >= 6 {
			break
		}
		if !slices.Contains(out, sc.def.ID) {
			out = append(out, sc.def.ID)
			discAdded++
		}
	}

	// Clean backfill up to 6 unique openings from remaining primary then discovery candidates.
	for _, sc := range primary {
		if len(out) >= 6 {
			break
		}
		if !slices.Contains(out, sc.def.ID) {
			out = append(out, sc.def.ID)
		}
	}
	for _, sc := range discovery {
		if len(out) >= 6 {
			break
		}
		if !slices.Contains(out, sc.def.ID) {
			out = append(out, sc.def.ID)
		}
	}
	return out
}

// PickRoleForProgression selects a concrete modern-2026 career ID strictly respecting
// current career ladder rung progression, earned degrees, education, and opportunity tier.
func PickRoleForProgression(edu float64, degrees []string, currentRung int, tier string, roll int) string {
	if roll < 0 {
		roll = -roll
	}
	pool := eligibleRolesFor(edu, degrees, currentRung, tier)
	return pool[roll%len(pool)]
}

// PickOpportunityRole selects a concrete entry/junior modern-2026 career ID matching education,
// degrees, and opportunity tier for characters starting at rung 0.
func PickOpportunityRole(edu float64, degrees []string, tier string, roll int) string {
	return PickRoleForProgression(edu, degrees, 0, tier, roll)
}

// BuildJobSearchBoard returns up to 6 unique discovered job openings (Likely, Stretch, Dream)
// strictly tailored to the applicant's current career rung, education, degrees, and mobility traits.
func BuildJobSearchBoard(edu float64, degrees, congenital []string, currentRung int, rng *kernel.RNG) []string {
	lame := HasTrait(congenital, CongLame)
	out := make([]string, 0, 6)
	addFrom := func(tier string, want int) {
		pool := eligibleRolesFor(edu, degrees, currentRung, tier)
		if len(pool) == 0 {
			return
		}
		start := rng.IntN(len(pool))
		for step := 0; step < len(pool) && want > 0; step++ {
			id := pool[(start+step)%len(pool)]
			if lame && id == "field_technician" {
				continue
			}
			if !slices.Contains(out, id) {
				out = append(out, id)
				want--
			}
		}
	}
	addFrom(OppTierLikely, 3)
	addFrom(OppTierStretch, 2)
	addFrom(OppTierDream, 1)
	// Backfill remaining slots cleanly from any eligible role up to max(currentRung+1, 2) without repeating.
	if len(out) < 6 {
		addFrom(OppTierStretch, 6-len(out))
	}
	if len(out) < 6 {
		addFrom(OppTierLikely, 6-len(out))
	}
	return out
}
