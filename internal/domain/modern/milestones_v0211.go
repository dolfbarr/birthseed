package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// MilestoneBirthdayAges lists chronological life milestones that trigger reflection and celebration beats.
var MilestoneBirthdayAges = [7]int{18, 21, 30, 40, 50, 65, 80}

// NextCrossedBirthdayMilestone returns the highest unrecorded MilestoneBirthdayAges threshold crossed
// when aging from prevAge to curAge (> lastRecorded).
func NextCrossedBirthdayMilestone(prevAge, curAge, lastRecorded int) (int, bool) {
	if curAge <= prevAge {
		return 0, false
	}
	best := 0
	for _, age := range MilestoneBirthdayAges {
		if prevAge < age && curAge >= age && age > lastRecorded {
			best = age
		}
	}
	if best == 0 {
		return 0, false
	}
	return best, true
}

// Wedding ceremony tiers & honeymoon baselines (real 2026 USD minor units).
const (
	WeddingTierCourthouse = "courthouse"
	WeddingTierModest     = "modest"
	WeddingTierLavish     = "lavish"

	HoneymoonBaseUSD kernel.Amount = 450_000
)

// AllWeddingTiers returns canonical wedding ceremony tier identifiers.
func AllWeddingTiers() []string {
	return []string{WeddingTierCourthouse, WeddingTierModest, WeddingTierLavish}
}

// NormalizeWeddingTier canonicalizes a wedding tier string, defaulting to WeddingTierCourthouse.
func NormalizeWeddingTier(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case WeddingTierModest:
		return WeddingTierModest
	case WeddingTierLavish:
		return WeddingTierLavish
	default:
		return WeddingTierCourthouse
	}
}

// WeddingCeremonyUSD returns base 2026 USD minor units for a normalized wedding tier.
func WeddingCeremonyUSD(tier string) kernel.Amount {
	switch NormalizeWeddingTier(tier) {
	case WeddingTierModest:
		return 800_000
	case WeddingTierLavish:
		return 3_500_000
	default:
		return 0
	}
}

// WeddingReliefMultiplier scales the marriage afterglow stress shock based on ceremony tier & honeymoon.
func WeddingReliefMultiplier(tier string, honeymoon bool) float64 {
	mult := 1.0
	switch NormalizeWeddingTier(tier) {
	case WeddingTierModest:
		mult = 1.25
	case WeddingTierLavish:
		mult = 1.50
	}
	if honeymoon {
		mult += 0.20
	}
	return mult
}

// WeddingReputationDelta returns immediate reputation delta from ceremony scale.
func WeddingReputationDelta(tier string) float64 {
	switch NormalizeWeddingTier(tier) {
	case WeddingTierModest:
		return 3.0
	case WeddingTierLavish:
		return 8.0
	default:
		return 0.0
	}
}

// WeddingBondDelta returns immediate spouse bond strength bonus from ceremony scale.
func WeddingBondDelta(tier string) float64 {
	switch NormalizeWeddingTier(tier) {
	case WeddingTierModest:
		return 5.0
	case WeddingTierLavish:
		return 10.0
	default:
		return 0.0
	}
}

// Aging-parent "Sandwich Generation" caregiving modes.
const (
	ParentCareNone         = "none"
	ParentCareHandsOn      = "family_hands_on"
	ParentCareFacility     = "assisted_facility"
	ParentCareSiblingSplit = "sibling_split"
)

// AllParentCareModes returns selectable caregiving modes for living elderly parents.
func AllParentCareModes() []string {
	return []string{ParentCareNone, ParentCareHandsOn, ParentCareSiblingSplit, ParentCareInHomeAide, ParentCareFacility}
}

// NormalizeParentCareMode canonicalizes a parent caregiving mode string.
func NormalizeParentCareMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case ParentCareHandsOn:
		return ParentCareHandsOn
	case ParentCareFacility:
		return ParentCareFacility
	case ParentCareSiblingSplit:
		return ParentCareSiblingSplit
	case ParentCareInHomeAide:
		return ParentCareInHomeAide
	default:
		return ParentCareNone
	}
}

// ParentCareBandwidth returns recurring monthly bandwidth commitment for elderly parent care.
func ParentCareBandwidth(mode string) int {
	switch NormalizeParentCareMode(mode) {
	case ParentCareHandsOn:
		return 8
	case ParentCareFacility:
		return 2
	case ParentCareInHomeAide:
		return 3
	case ParentCareSiblingSplit:
		return 4
	default:
		return 0
	}
}

// ParentCareMonthlyCostLocal returns recurring monthly care cost in local currency minor units
// proportional to the city's CPI/redenom-scaled median wage using exact 128-bit MulDiv.
func ParentCareMonthlyCostLocal(mode string, scaledMedianWage kernel.Amount) kernel.Amount {
	if scaledMedianWage <= 0 {
		return 0
	}
	var pct int64
	switch NormalizeParentCareMode(mode) {
	case ParentCareFacility:
		pct = 38
	case ParentCareInHomeAide:
		pct = 26
	case ParentCareSiblingSplit:
		pct = 18
	default:
		return 0
	}
	amt, err := kernel.MulDiv(scaledMedianWage, pct, 100)
	if err != nil {
		return 0
	}
	return amt
}

// ParentCareStressDelta returns monthly stress pressure or relief offset for caregiving arrangements.
func ParentCareStressDelta(mode string) float64 {
	switch NormalizeParentCareMode(mode) {
	case ParentCareHandsOn:
		return 1.5
	case ParentCareFacility:
		return -1.5
	case ParentCareInHomeAide:
		return -0.8
	case ParentCareSiblingSplit:
		return -0.5
	default:
		return 0.0
	}
}

// Funeral rites & contested estate baselines (real 2026 USD minor units).
const (
	FuneralReligiousBaseUSD    kernel.Amount = 450_000
	FuneralCelebrationBaseUSD  kernel.Amount = 180_000
	EstateLitigationFeeBaseUSD kernel.Amount = 350_000
)

// ComputeEstateLitigationWinOdds computes probate dispute victory probability from formal will presence
// and active retained legal defense tier (0..2), bounded cleanly in [0.20, 0.90].
func ComputeEstateLitigationWinOdds(hasFormalWill bool, legalDefTier int) float64 {
	tier := legalDefTier
	if tier < 0 {
		tier = 0
	} else if tier > 2 {
		tier = 2
	}
	odds := 0.42
	if hasFormalWill {
		odds += 0.25
	}
	odds += 0.10 * float64(tier)
	return clampApt(odds, 0.20, 0.90)
}

// Destination tourism styles, companion multipliers, and Gap Year baselines.
const (
	TripStyleBudget   = "budget"
	TripStyleStandard = "standard"
	TripStyleLuxury   = "luxury"

	TripCompSolo    = "solo"
	TripCompPartner = "partner"
	TripCompFamily  = "family"

	VacationDomBaseUSD kernel.Amount = 65_000
	VacationAbrBaseUSD kernel.Amount = 220_000

	GapYearWHVBaseUSD    kernel.Amount = 120_000
	GapYearNomadBaseUSD  kernel.Amount = 220_000
	GapYearDurationTicks kernel.Tick   = 12
)

// NormalizeTripStyle canonicalizes a vacation trip style, defaulting to TripStyleStandard.
func NormalizeTripStyle(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case TripStyleBudget:
		return TripStyleBudget
	case TripStyleLuxury:
		return TripStyleLuxury
	default:
		return TripStyleStandard
	}
}

// NormalizeTripCompanions canonicalizes a travel companion tier, defaulting to TripCompSolo.
func NormalizeTripCompanions(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case TripCompPartner:
		return TripCompPartner
	case TripCompFamily:
		return TripCompFamily
	default:
		return TripCompSolo
	}
}

// ComputeDestinationTripUSD computes real 2026 USD minor-unit trip cost using exact MulDiv scaling
// while keeping domestic/abroad standard solo baseline equal to 65,000 / 220,000 and 75% vacation-home discount.
func ComputeDestinationTripUSD(isDomestic bool, style, companions string, hasVacHome bool) kernel.Amount {
	base := VacationAbrBaseUSD
	if isDomestic {
		base = VacationDomBaseUSD
	}
	var stylePct int64 = 100
	switch NormalizeTripStyle(style) {
	case TripStyleBudget:
		stylePct = 65
	case TripStyleLuxury:
		stylePct = 220
	}
	var compPct int64 = 100
	switch NormalizeTripCompanions(companions) {
	case TripCompPartner:
		compPct = 165
	case TripCompFamily:
		compPct = 215
	}
	amt, err := kernel.MulDiv(base, stylePct*compPct, 10_000)
	if err != nil {
		return base
	}
	if hasVacHome {
		discounted, dErr := kernel.MulDiv(amt, 25, 100)
		if dErr == nil {
			amt = discounted
		}
	}
	if amt < 100 && base > 0 {
		return 100
	}
	return amt
}

// TripReliefShock returns calibrated immediate stress delta and decaying afterglow for a vacation style.
func TripReliefShock(style string, hasVacHome bool) ReliefEventShock {
	imm := -16.0
	peak := -9.0
	halfLife := 2.0
	maxMo := 4
	switch NormalizeTripStyle(style) {
	case TripStyleBudget:
		imm = -12.0
		peak = -7.0
	case TripStyleLuxury:
		imm = -22.0
		peak = -12.0
		halfLife = 2.5
		maxMo = 5
	}
	if hasVacHome {
		imm -= 3.0
	}
	return ReliefEventShock{
		ID:             "health:vacation",
		Channel:        "vacation",
		ImmediateDelta: imm,
		AfterglowPeak:  peak,
		HalfLifeMonths: halfLife,
		MaxMonths:      maxMo,
		Source:         kernel.NewTextRef("modern.delta.vacation", nil),
	}
}

// SanitizeFloatDelta guards optional float deltas from NaN/Inf.
func SanitizeFloatDelta(v, fallback float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	return v
}
