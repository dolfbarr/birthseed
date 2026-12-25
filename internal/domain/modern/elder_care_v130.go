package modern

import (
	"cmp"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Clinical geriatric autonomy tiers (Age 65+).
const (
	MobilityIndependent = 0
	MobilityAssisted    = 1
	MobilityHomebound   = 2

	CognitiveSharp      = 0
	CognitiveMild       = 1
	CognitiveMemoryCare = 2
)

// Composite elder care need tiers.
const (
	CareNeedNone     = "none"
	CareNeedLight    = "light_support"
	CareNeedDaily    = "daily_assistance"
	CareNeedFullTime = "full_time_care"
)

// ParentCareInHomeAide is the v1.3.0 middle-tier home-care mode alongside none/hands_on/sibling_split/assisted_facility.
const ParentCareInHomeAide = "in_home_aide"

// Protagonist self elder care modes (Age 65+).
const (
	SelfElderCareIndependent = "independent"
	SelfElderCareInHomeAide  = "in_home_aide"
	SelfElderCareAssisted    = "assisted_living"
	SelfElderCareFamilyHome  = "family_co_residence"
)

// Reciprocal adult-child care offer modes.
const (
	ReciprocalModeCoResidence = "family_co_residence"
	ReciprocalModeCostAide    = "cost_share_aide"
	ReciprocalModeCostFac     = "cost_share_facility"
)

// ElderAutonomyState tracks progressive geriatric mobility & cognitive autonomy on HealthComponent.
type ElderAutonomyState struct {
	MobilityTier      int         `json:"mobility_tier,omitempty"`
	CognitiveTier     int         `json:"cognitive_tier,omitempty"`
	LastAssessedTick  kernel.Tick `json:"last_assessed_tick,omitempty"`
	PhysioActive      bool        `json:"physio_active,omitempty"`
	ActiveCareQuality float64     `json:"active_care_quality,omitempty"`
}

// ParentCarePlan records per-parent caregiving configuration stored in a ParentID-sorted slice on PersonComponent.
type ParentCarePlan struct {
	ParentID        kernel.EntityID `json:"parent_id"`
	Mode            string          `json:"mode"`
	SinceTick       kernel.Tick     `json:"since_tick,omitempty"`
	MonthlyCostHint kernel.Amount   `json:"monthly_cost_hint,omitempty"`
}

// ReciprocalCareOffer captures an adult child's active or pending elder-care offer to an aging protagonist.
type ReciprocalCareOffer struct {
	ChildID       kernel.EntityID `json:"child_id"`
	Mode          string          `json:"mode"`
	CostSharePct  int             `json:"cost_share_pct,omitempty"`
	OfferedAtTick kernel.Tick     `json:"offered_at_tick,omitempty"`
	Accepted      bool            `json:"accepted,omitempty"`
}

// CareNeedTier computes the composite care need string from MobilityTier and CognitiveTier.
func CareNeedTier(ea *ElderAutonomyState) string {
	if ea == nil {
		return CareNeedNone
	}
	mob := kernel.ClampInt(ea.MobilityTier, MobilityIndependent, MobilityHomebound)
	cog := kernel.ClampInt(ea.CognitiveTier, CognitiveSharp, CognitiveMemoryCare)
	switch {
	case mob >= MobilityHomebound && cog >= CognitiveMemoryCare:
		return CareNeedFullTime
	case mob >= MobilityHomebound || cog >= CognitiveMemoryCare || (mob >= MobilityAssisted && cog >= CognitiveMild):
		return CareNeedDaily
	case mob >= MobilityAssisted || cog >= CognitiveMild:
		return CareNeedLight
	default:
		return CareNeedNone
	}
}

// CareNeedRank returns a monotonic integer rank (0..3) for threshold comparisons.
func CareNeedRank(tier string) int {
	switch strings.ToLower(strings.TrimSpace(tier)) {
	case CareNeedLight:
		return 1
	case CareNeedDaily:
		return 2
	case CareNeedFullTime:
		return 3
	default:
		return 0
	}
}

// IsParentElderCareEligible reports whether a living parent qualifies for elder care arrangements:
// already receiving active care, age 65+, any geriatric autonomy care need, or age 60+ with
// acquired mobility impairment.
func IsParentElderCareEligible(ppc PersonComponent, phc HealthComponent, currentMode string) bool {
	if NormalizeParentCareMode(currentMode) != ParentCareNone {
		return true
	}
	if ppc.AgeYears >= 65 {
		return true
	}
	if CareNeedRank(CareNeedTier(phc.ElderAutonomy)) > 0 {
		return true
	}
	if ppc.AgeYears >= 60 && phc.AcquiredMobilityImpaired {
		return true
	}
	return false
}

// NormalizeSelfElderCareMode canonicalizes a protagonist self-care mode.
func NormalizeSelfElderCareMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case SelfElderCareInHomeAide:
		return SelfElderCareInHomeAide
	case SelfElderCareAssisted:
		return SelfElderCareAssisted
	case SelfElderCareFamilyHome:
		return SelfElderCareFamilyHome
	default:
		return SelfElderCareIndependent
	}
}

// AllSelfElderCareModes returns all 4 canonical self elder care modes.
func AllSelfElderCareModes() []string {
	return []string{
		SelfElderCareIndependent,
		SelfElderCareInHomeAide,
		SelfElderCareAssisted,
		SelfElderCareFamilyHome,
	}
}

// GetParentCareMode returns the effective care mode for parentID, falling back cleanly to
// legacy scalar PersonComponent.ParentCareMode only when ParentCarePlans is empty (pre-v1.3.0 saves).
func GetParentCareMode(pc PersonComponent, parentID kernel.EntityID) string {
	for _, p := range pc.ParentCarePlans {
		if p.ParentID == parentID {
			return NormalizeParentCareMode(p.Mode)
		}
	}
	if len(pc.ParentCarePlans) == 0 && pc.ParentCareMode != "" {
		return NormalizeParentCareMode(pc.ParentCareMode)
	}
	return ParentCareNone
}

// SetParentCarePlan upserts a per-parent care plan while keeping ParentCarePlans strictly sorted by ParentID.
func SetParentCarePlan(pc *PersonComponent, plan ParentCarePlan) {
	plan.Mode = NormalizeParentCareMode(plan.Mode)
	for i := range pc.ParentCarePlans {
		if pc.ParentCarePlans[i].ParentID == plan.ParentID {
			pc.ParentCarePlans[i] = plan
			syncLegacyParentCareMode(pc)
			return
		}
	}
	pc.ParentCarePlans = append(pc.ParentCarePlans, plan)
	slices.SortFunc(pc.ParentCarePlans, func(a, b ParentCarePlan) int {
		return cmp.Compare(a.ParentID, b.ParentID)
	})
	syncLegacyParentCareMode(pc)
}

func syncLegacyParentCareMode(pc *PersonComponent) {
	best := ParentCareNone
	rank := func(m string) int {
		switch NormalizeParentCareMode(m) {
		case ParentCareFacility:
			return 4
		case ParentCareInHomeAide:
			return 3
		case ParentCareSiblingSplit:
			return 2
		case ParentCareHandsOn:
			return 1
		default:
			return 0
		}
	}
	for _, p := range pc.ParentCarePlans {
		if rank(p.Mode) > rank(best) {
			best = NormalizeParentCareMode(p.Mode)
		}
	}
	pc.ParentCareMode = best
}

// ParentCareQuality returns the care quality [0.10..0.95] conferred onto the aging parent.
func ParentCareQuality(mode string) float64 {
	switch NormalizeParentCareMode(mode) {
	case ParentCareHandsOn:
		return 0.70
	case ParentCareSiblingSplit:
		return 0.75
	case ParentCareInHomeAide:
		return 0.85
	case ParentCareFacility:
		return 0.95
	default:
		return 0.10
	}
}

// SelfElderCareQuality returns the care quality [0.15..0.95] for an aging protagonist.
func SelfElderCareQuality(mode string, careNeed string) float64 {
	switch NormalizeSelfElderCareMode(mode) {
	case SelfElderCareFamilyHome:
		return 0.80
	case SelfElderCareInHomeAide:
		return 0.85
	case SelfElderCareAssisted:
		return 0.95
	default:
		if CareNeedRank(careNeed) == 0 {
			return 0.75
		}
		return 0.15
	}
}

// ElderCareHealthWearMult returns the monthly aging health-wear multiplier from care quality & need.
func ElderCareHealthWearMult(quality float64, careNeed string) float64 {
	switch {
	case quality >= 0.90:
		return 0.62
	case quality >= 0.80:
		return 0.70
	case quality >= 0.72:
		return 0.76
	case quality >= 0.65:
		return 0.78
	case CareNeedRank(careNeed) >= CareNeedRank(CareNeedDaily):
		return 1.20
	default:
		return 1.00
	}
}

// ElderCareMortalityMult returns the monthly Gompertz-Makeham mortality hazard multiplier.
func ElderCareMortalityMult(quality float64, careNeed string) float64 {
	switch {
	case quality >= 0.90:
		return 0.74
	case quality >= 0.80:
		return 0.80
	case quality >= 0.72:
		return 0.84
	case quality >= 0.65:
		return 0.86
	case CareNeedRank(careNeed) >= CareNeedRank(CareNeedDaily):
		return 1.18
	default:
		return 1.00
	}
}

// ParentCareBondDelta returns monthly RelParent trust delta based on mode and care need.
func ParentCareBondDelta(mode string, careNeed string) float64 {
	switch NormalizeParentCareMode(mode) {
	case ParentCareHandsOn:
		return 0.55
	case ParentCareInHomeAide:
		return 0.40
	case ParentCareSiblingSplit:
		return 0.35
	case ParentCareFacility:
		return 0.25
	default:
		if CareNeedRank(careNeed) > 0 {
			return -0.35
		}
		return 0
	}
}

// ParentCareBandwidthForNeed returns caregiver monthly BW accounting for full-time memory/mobility care.
func ParentCareBandwidthForNeed(mode string, careNeed string) int {
	m := NormalizeParentCareMode(mode)
	if m == ParentCareHandsOn {
		if careNeed == CareNeedFullTime {
			return 14
		}
		return 10
	}
	return ParentCareBandwidth(m)
}

// ParentCareStressForNeed returns caregiver monthly stress delta accounting for guilt and full-time burden.
func ParentCareStressForNeed(mode string, careNeed string) float64 {
	switch NormalizeParentCareMode(mode) {
	case ParentCareHandsOn:
		if careNeed == CareNeedFullTime {
			return 2.2
		}
		return 1.4
	case ParentCareSiblingSplit:
		return -0.3
	case ParentCareInHomeAide:
		return -0.8
	case ParentCareFacility:
		return -1.3
	default:
		if CareNeedRank(careNeed) > 0 {
			return 0.4
		}
		return 0.0
	}
}

// ParentCareMonthlyCostForNeed computes monthly local-currency care cost accounting for memory care premium.
func ParentCareMonthlyCostForNeed(mode string, ea *ElderAutonomyState, scaledMedianWage kernel.Amount) kernel.Amount {
	if scaledMedianWage <= 0 {
		return 0
	}
	var pct int64
	switch NormalizeParentCareMode(mode) {
	case ParentCareFacility:
		pct = 40
		if ea != nil && ea.CognitiveTier >= CognitiveMemoryCare {
			pct = 48
		}
	case ParentCareInHomeAide:
		pct = 26
	case ParentCareSiblingSplit:
		pct = 16
	default:
		return 0
	}
	amt, err := kernel.MulDiv(scaledMedianWage, pct, 100)
	if err != nil {
		return 0
	}
	return amt
}

// SelfElderCareMonthlyCostLocal returns monthly local cost for protagonist self elder care.
func SelfElderCareMonthlyCostLocal(mode string, ea *ElderAutonomyState, scaledMedianWage kernel.Amount) kernel.Amount {
	if scaledMedianWage <= 0 {
		return 0
	}
	var pct int64
	switch NormalizeSelfElderCareMode(mode) {
	case SelfElderCareAssisted:
		pct = 40
		if ea != nil && ea.CognitiveTier >= CognitiveMemoryCare {
			pct = 48
		}
	case SelfElderCareInHomeAide:
		pct = 26
	default:
		return 0
	}
	amt, err := kernel.MulDiv(scaledMedianWage, pct, 100)
	if err != nil {
		return 0
	}
	return amt
}

// PhysioMonthlyCostLocal returns recurring monthly physical/cognitive rehabilitation cost (8% median wage).
func PhysioMonthlyCostLocal(scaledMedianWage kernel.Amount) kernel.Amount {
	if scaledMedianWage <= 0 {
		return 0
	}
	amt, err := kernel.MulDiv(scaledMedianWage, 8, 100)
	if err != nil {
		return 0
	}
	return amt
}

// ElderBandwidthPenaltyPct returns the multiplicative max-BW reduction (0.0..0.25) from mobility decline.
func ElderBandwidthPenaltyPct(ea *ElderAutonomyState) float64 {
	if ea == nil {
		return 0
	}
	switch {
	case ea.MobilityTier >= MobilityHomebound:
		return 0.25
	case ea.MobilityTier >= MobilityAssisted:
		return 0.10
	default:
		return 0
	}
}

// RollElderAutonomyAnnual evaluates annual birthday mobility & cognitive progression/stabilization
// for ages 65+ using isolated SplitRNG("health.elder_autonomy"). Returns true if any tier changed.
func RollElderAutonomyAnnual(
	ea *ElderAutonomyState,
	ageYears int,
	health float64,
	hasUncontrolledChronic bool,
	hasFitnessHobby bool,
	hasBiotechLongevity bool,
	seed uint64,
	entID kernel.EntityID,
	tick kernel.Tick,
) (changed bool, worsened bool) {
	if ea == nil || ageYears < 65 {
		return false, false
	}
	rng := kernel.SplitRNG(seed, "health.elder_autonomy", entID, tick)

	var baseMob, baseCog float64
	switch {
	case ageYears >= 85:
		baseMob, baseCog = 0.085, 0.075
	case ageYears >= 75:
		baseMob, baseCog = 0.035, 0.028
	default:
		baseMob, baseCog = 0.012, 0.008
	}

	mult := 1.0
	if health < 55 {
		mult *= 1.60
	}
	if hasUncontrolledChronic {
		mult *= 1.45
	}
	if ea.PhysioActive || hasFitnessHobby {
		mult *= 0.65
	}
	if ea.ActiveCareQuality >= 0.70 {
		mult *= 0.60
	}
	if hasBiotechLongevity {
		mult *= 0.75
	}

	oldMob, oldCog := ea.MobilityTier, ea.CognitiveTier
	if ea.MobilityTier < MobilityHomebound && rng.Float64() < kernel.Clamp(baseMob*mult, 0.001, 0.50) {
		ea.MobilityTier++
	} else if ea.MobilityTier == MobilityAssisted && ea.PhysioActive && health >= 70 && rng.Float64() < 0.08 {
		ea.MobilityTier--
	}

	if ea.CognitiveTier < CognitiveMemoryCare && rng.Float64() < kernel.Clamp(baseCog*mult, 0.001, 0.50) {
		ea.CognitiveTier++
	} else if ea.CognitiveTier == CognitiveMild && ea.PhysioActive && health >= 70 && rng.Float64() < 0.08 {
		ea.CognitiveTier--
	}

	ea.LastAssessedTick = tick
	changed = ea.MobilityTier != oldMob || ea.CognitiveTier != oldCog
	worsened = ea.MobilityTier > oldMob || ea.CognitiveTier > oldCog
	return changed, worsened
}
