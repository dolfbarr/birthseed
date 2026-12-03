package modern

import (
	"slices"

	"worldline/internal/kernel"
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

// Canonical higher-education / vocational degree tiers.
const (
	DegreeVocational = "vocational"
	DegreeBachelors  = "bachelors"
	DegreeMBA        = "mba"
	DegreePhD        = "phd"
)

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

// DegreeSpecFor returns the canonical specification for vocational, bachelors, mba, or phd.
func DegreeSpecFor(tier string) (DegreeSpec, bool) {
	switch tier {
	case DegreeVocational:
		return DegreeSpec{
			Tier:           DegreeVocational,
			DurationMonths: 12,
			TuitionUSD:     350_000, // $3,500
			MinEducation:   25,
			GradEduBonus:   12,
			GradRepBonus:   4,
			MonthlyEduGain: 0.50,
			BandwidthCost:  14,
		}, true
	case DegreeBachelors:
		return DegreeSpec{
			Tier:           DegreeBachelors,
			DurationMonths: 36,
			TuitionUSD:     1_800_000, // $18,000
			MinEducation:   42,
			GradEduBonus:   18,
			GradRepBonus:   8,
			MonthlyEduGain: 0.55,
			BandwidthCost:  18,
		}, true
	case DegreeMBA:
		return DegreeSpec{
			Tier:           DegreeMBA,
			DurationMonths: 24,
			TuitionUSD:     3_200_000, // $32,000
			MinEducation:   56,
			GradEduBonus:   14,
			GradRepBonus:   12,
			MonthlyEduGain: 0.50,
			BandwidthCost:  18,
			RequiresDegree: DegreeBachelors,
		}, true
	case DegreePhD:
		return DegreeSpec{
			Tier:           DegreePhD,
			DurationMonths: 48,
			TuitionUSD:     1_200_000, // $12,000 net of research stipend
			MinEducation:   64,
			GradEduBonus:   22,
			GradRepBonus:   14,
			MonthlyEduGain: 0.60,
			BandwidthCost:  20,
			RequiresDegree: DegreeBachelors,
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

// PrimaryEnrollChance computes the UNESCO-calibrated probability of enrolling in primary school at Age 6,
// shifted by household wealth decile, regional child-labour pressure, and parent schooling investment.
func PrimaryEnrollChance(countryRate float64, wealthTier string, childLabourRate float64, schoolPlan string) float64 {
	if countryRate <= 0 {
		countryRate = 0.92
	}
	p := countryRate
	switch wealthTier {
	case "top":
		p += 0.18
	case "middle", "custom":
		p += 0.04
	case "bottom":
		p -= 0.12
		p -= 0.35 * clampApt(childLabourRate, 0, 0.50)
	}
	switch schoolPlan {
	case ChildSchoolPrivate:
		p += 0.25
	case ChildSchoolTutored:
		p += 0.12
	}
	return clampApt(p, 0.25, 0.995)
}

// SecondaryEnrollChance computes the UNESCO-calibrated probability of entering secondary school at Age 12.
func SecondaryEnrollChance(countryRate float64, wealthTier string, childLabourRate float64, schoolPlan string, completedPrimary bool) float64 {
	if countryRate <= 0 {
		countryRate = 0.85
	}
	p := countryRate
	if !completedPrimary {
		p -= 0.30
	}
	switch wealthTier {
	case "top":
		p += 0.16
	case "middle", "custom":
		p += 0.04
	case "bottom":
		p -= 0.14
		p -= 0.35 * clampApt(childLabourRate, 0, 0.50)
	}
	switch schoolPlan {
	case ChildSchoolPrivate:
		p += 0.24
	case ChildSchoolTutored:
		p += 0.12
	}
	return clampApt(p, 0.15, 0.99)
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
	case DegreeMBA:
		baseRate = 0.52
	case DegreePhD:
		baseRate = 0.44
	default:
		baseRate = 0.55
	}
	eduDelta = clampApt((edu-spec.MinEducation)*0.012, -0.35, 0.28)
	if spec.RequiresDegree != "" && !slices.Contains(hasDegrees, spec.RequiresDegree) {
		eduDelta -= 0.12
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

// NextCareerRung returns the promotion target for a canonical modern-2026 career ID.
func NextCareerRung(careerDefID string) (CareerRungStep, bool) {
	switch careerDefID {
	// Tech Ladder (5 rungs)
	case "it_support_tech":
		return CareerRungStep{NextCareerID: "junior_developer", NextRung: 2, NextWageMult: 1.18, NextBandwidth: 44, MinEducation: 38, PreferredDeg: DegreeVocational}, true
	case "junior_developer":
		return CareerRungStep{NextCareerID: "software_engineer", NextRung: 3, NextWageMult: 1.55, NextBandwidth: 46, MinEducation: 48, PreferredDeg: DegreeBachelors}, true
	case "software_engineer":
		return CareerRungStep{NextCareerID: "staff_engineer", NextRung: 4, NextWageMult: 2.00, NextBandwidth: 50, MinEducation: 62, PreferredDeg: DegreeBachelors}, true
	case "staff_engineer":
		return CareerRungStep{NextCareerID: "principal_architect", NextRung: 5, NextWageMult: 2.40, NextBandwidth: 52, MinEducation: 72, PreferredDeg: DegreeBachelors}, true

	// Finance Ladder (5 rungs)
	case "bank_teller":
		return CareerRungStep{NextCareerID: "junior_analyst", NextRung: 2, NextWageMult: 1.25, NextBandwidth: 48, MinEducation: 40, PreferredDeg: DegreeBachelors}, true
	case "junior_analyst":
		return CareerRungStep{NextCareerID: "financial_associate", NextRung: 3, NextWageMult: 1.60, NextBandwidth: 50, MinEducation: 52, PreferredDeg: DegreeBachelors}, true
	case "financial_associate":
		return CareerRungStep{NextCareerID: "finance_director", NextRung: 4, NextWageMult: 1.98, NextBandwidth: 54, MinEducation: 64, PreferredDeg: DegreeMBA}, true
	case "finance_director":
		return CareerRungStep{NextCareerID: "vp_finance", NextRung: 5, NextWageMult: 2.30, NextBandwidth: 56, MinEducation: 70, PreferredDeg: DegreeMBA}, true

	// Scientist Track (4 rungs)
	case "research_assistant":
		return CareerRungStep{NextCareerID: "postdoc_researcher", NextRung: 2, NextWageMult: 1.35, NextBandwidth: 46, MinEducation: 60, PreferredDeg: DegreePhD}, true
	case "postdoc_researcher":
		return CareerRungStep{NextCareerID: "principal_investigator", NextRung: 3, NextWageMult: 1.88, NextBandwidth: 48, MinEducation: 72, PreferredDeg: DegreePhD}, true
	case "principal_investigator":
		return CareerRungStep{NextCareerID: "lab_director", NextRung: 4, NextWageMult: 2.45, NextBandwidth: 52, MinEducation: 80, PreferredDeg: DegreePhD}, true

	// Energy & Trades Ladder (3 rungs)
	case "field_technician":
		return CareerRungStep{NextCareerID: "plant_engineer", NextRung: 2, NextWageMult: 1.48, NextBandwidth: 46, MinEducation: 46, PreferredDeg: DegreeVocational}, true
	case "plant_engineer":
		return CareerRungStep{NextCareerID: "energy_operations_director", NextRung: 3, NextWageMult: 2.05, NextBandwidth: 52, MinEducation: 64, PreferredDeg: DegreeBachelors}, true

	// Consumer & Operations Ladder (3 rungs)
	case "retail_associate":
		return CareerRungStep{NextCareerID: "store_manager", NextRung: 2, NextWageMult: 1.12, NextBandwidth: 46, MinEducation: 32}, true
	case "store_manager":
		return CareerRungStep{NextCareerID: "regional_ops_vp", NextRung: 3, NextWageMult: 1.85, NextBandwidth: 52, MinEducation: 58, PreferredDeg: DegreeMBA}, true

	// Real Estate & Defense Ladders
	case "property_manager":
		return CareerRungStep{NextCareerID: "real_estate_director", NextRung: 4, NextWageMult: 1.82, NextBandwidth: 48, MinEducation: 56, PreferredDeg: DegreeMBA}, true
	case "defense_engineer":
		return CareerRungStep{NextCareerID: "chief_defense_architect", NextRung: 5, NextWageMult: 2.35, NextBandwidth: 54, MinEducation: 74, PreferredDeg: DegreePhD}, true

	default:
		return CareerRungStep{}, false
	}
}

// PromotionChance computes the annual rung-promotion probability weighted by performance, tenure,
// Charisma/Intellect, employer health, degree match, and LuckBias.
func PromotionChance(perf float64, tenureMonths int, inn InnateAttributes, cong []string, firmDistress int, degreeMatch bool) float64 {
	if perf < 72 || tenureMonths < 24 {
		return 0
	}
	n := inn.Normalized()
	p := 0.22 + (perf-72)*0.012 + float64(tenureMonths-24)*0.004
	p += float64(n.Charisma-10)*0.010 + float64(n.Intellect-10)*0.008
	p += LuckOddsBias(inn, cong)
	if degreeMatch {
		p += 0.12
	}
	if firmDistress > 0 {
		p -= float64(firmDistress) * 0.10
	}
	return clampApt(p, 0.05, 0.90)
}

// LayoffHazard computes the monthly restructuring/layoff probability when an employer is distressed
// or national unemployment spikes (0 when employer is healthy and unemployment < 10%).
func LayoffHazard(unemp float64, firmDistress int, rung int, inn InnateAttributes, cong []string) float64 {
	if firmDistress < 2 && unemp < 0.10 {
		return 0
	}
	h := 0.0
	if firmDistress >= 2 {
		h += 0.03 * float64(firmDistress-1)
	}
	if unemp >= 0.10 {
		h += (unemp - 0.09) * 0.25
	}
	if rung >= 4 {
		h *= 0.80 // senior roles slightly insulated from routine cuts
	}
	h -= LuckOddsBias(inn, cong) * 0.20
	return clampApt(h, 0.0, 0.18)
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

// PickOpportunityRole selects a concrete modern-2026 career ID matching the character's education,
// degrees, and opportunity tier ("likely", "stretch", "dream") so job offers always specify an exact role.
func PickOpportunityRole(edu float64, degrees []string, tier string, roll int) string {
	if roll < 0 {
		roll = -roll
	}
	var pool []string
	switch tier {
	case OppTierDream:
		switch {
		case HasDegree(degrees, DegreePhD) || edu >= 68:
			pool = []string{"lab_director", "principal_architect", "vp_finance", "chief_defense_architect"}
		case edu >= 52:
			pool = []string{"staff_engineer", "finance_director", "principal_investigator", "energy_operations_director"}
		default:
			pool = []string{"software_engineer", "financial_associate", "defense_engineer", "regional_ops_vp"}
		}
	case OppTierStretch:
		switch {
		case HasDegree(degrees, DegreePhD) && edu >= 58:
			pool = []string{"principal_investigator", "postdoc_researcher", "staff_engineer", "finance_director"}
		case edu >= 56:
			pool = []string{"staff_engineer", "finance_director", "real_estate_director", "energy_operations_director"}
		case edu >= 40:
			pool = []string{"software_engineer", "financial_associate", "plant_engineer", "defense_engineer"}
		default:
			pool = []string{"junior_developer", "junior_analyst", "property_manager", "research_assistant"}
		}
	default: // OppTierLikely
		switch {
		case edu >= 62:
			pool = []string{"software_engineer", "financial_associate", "plant_engineer", "postdoc_researcher"}
		case edu >= 42:
			pool = []string{"junior_developer", "junior_analyst", "research_assistant", "property_manager"}
		case edu >= 26:
			pool = []string{"it_support_tech", "field_technician", "store_manager", "bank_teller"}
		default:
			pool = []string{"retail_associate", "bank_teller", "it_support_tech", "field_technician"}
		}
	}
	return pool[roll%len(pool)]
}

// BuildJobSearchBoard returns 6 unique discovered job openings (2 Likely, 2 Stretch, 2 Dream)
// tailored to the applicant's education, degrees, and mobility traits for the active Job Search view.
func BuildJobSearchBoard(edu float64, degrees, congenital []string, rng *kernel.RNG) []string {
	lame := HasTrait(congenital, CongLame)
	out := make([]string, 0, 6)
	addFrom := func(tier string, want int) {
		for tries := 0; tries < 10 && want > 0; tries++ {
			id := PickOpportunityRole(edu, degrees, tier, rng.IntN(16)+tries)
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
	return out
}
