package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// Heritage language retention plan constants (v1.4.0).
const (
	HeritagePlanNone               = "none"
	HeritagePlanHomeOnly           = "home_only"
	HeritagePlanWeekendSchool      = "weekend_school"
	HeritagePlanBilingualImmersion = "bilingual_immersion"

	SponsorshipStatusQueued   = "queued"
	SponsorshipStatusApproved = "approved"
	SponsorshipStatusArrived  = "arrived"
	SponsorshipStatusDenied   = "denied"
)

// AllHeritageLangPlans returns the ordered list of valid heritage language maintenance plans.
func AllHeritageLangPlans() []string {
	return []string{HeritagePlanNone, HeritagePlanHomeOnly, HeritagePlanWeekendSchool, HeritagePlanBilingualImmersion}
}

// NormalizeHeritageLangPlan coerces unknown plan values to home_only.
func NormalizeHeritageLangPlan(plan string) string {
	switch plan {
	case HeritagePlanNone, HeritagePlanHomeOnly, HeritagePlanWeekendSchool, HeritagePlanBilingualImmersion:
		return plan
	default:
		return HeritagePlanHomeOnly
	}
}

// HeritagePlanMonthlySpec returns monthly cost fraction of city median wage, child BW load, monthly fluency gain, and fluency cap.
func HeritagePlanMonthlySpec(plan string) (wageFrac float64, childBW int, monthlyGain float64, cap float64, eduBonus float64) {
	switch NormalizeHeritageLangPlan(plan) {
	case HeritagePlanNone:
		return 0, 0, -0.50, 10.0, 0
	case HeritagePlanWeekendSchool:
		return 0.03, 2, 0.80, 85.0, 0
	case HeritagePlanBilingualImmersion:
		return 0.09, 3, 1.15, 98.0, 0.08
	default: // home_only
		return 0, 0, 0.55, 65.0, 0
	}
}

// ComputeRemittanceCorridorFeeBps returns empirical total corridor fee in basis points calibrated
// to World Bank Remittance Prices Worldwide (RPW 2025/2026: ~1.8% digital Tier-1, ~3.5% emerging, ~6.5% frontier/SSA).
// Returns blocked=true under Tier-3 comprehensive sanctions embargo (sanctionStrength >= 0.85).
func ComputeRemittanceCorridorFeeBps(
	fromISO, toISO string,
	fromCcy, toCcy kernel.ResourceID,
	fromPassportTier, toPassportTier int,
	sanctionStrength float64,
	targetCapitalControlRate float64,
) (feeBps int64, blocked bool) {
	uFrom := strings.ToUpper(strings.TrimSpace(fromISO))
	uTo := strings.ToUpper(strings.TrimSpace(toISO))
	if uFrom != "" && uFrom == uTo {
		return 0, false
	}
	if sanctionStrength >= 0.85 {
		return 0, true
	}
	var base int64
	switch {
	case fromCcy == toCcy:
		base = 50 // SEPA / same-currency zone
	case fromPassportTier <= 1 && toPassportTier <= 1:
		base = 180 // Tier-1 digital corridor
	case toPassportTier <= 3:
		base = 350 // Tier-2/3 emerging corridor
	default:
		base = 650 // Tier-4 frontier/SSA corridor
	}
	if sanctionStrength >= 0.25 || targetCapitalControlRate > 0.05 {
		base += 350
	}
	return base, false
}

// FamilyReunificationPolicy describes statutory sponsorship gates, wait latency, and filing fees per country & relation kind.
type FamilyReunificationPolicy struct {
	Eligible               bool
	RequireCitizen         bool
	AllowSkilledWork       bool
	MinNetWorthUSD         kernel.Amount
	RequireParentAge65Plus bool
	QueueMonths            int
	FilingFeeUSD           kernel.Amount
	BlockReason            string
}

// FamilyReunificationPolicyForISO returns country-specific sponsorship eligibility and queue latency.
func FamilyReunificationPolicyForISO(iso3 string, relKind string, isMinorChild bool) FamilyReunificationPolicy {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	switch relKind {
	case kernel.RelSpouse, kernel.RelCivilPartner:
		return FamilyReunificationPolicy{
			Eligible:         true,
			AllowSkilledWork: true,
			QueueMonths:      6,
			FilingFeeUSD:     95_000, // $950
		}
	case kernel.RelChild:
		if isMinorChild {
			return FamilyReunificationPolicy{
				Eligible:         true,
				AllowSkilledWork: true,
				QueueMonths:      4,
				FilingFeeUSD:     65_000, // $650
			}
		}
		if u == "DEU" || u == "JPN" || u == "SGP" {
			return FamilyReunificationPolicy{
				Eligible:       true,
				MinNetWorthUSD: 100_000_000, // $1M exceptional wealth path
				QueueMonths:    48,
				FilingFeeUSD:   180_000,
			}
		}
		return FamilyReunificationPolicy{
			Eligible:       true,
			RequireCitizen: u == "USA",
			QueueMonths:    42,
			FilingFeeUSD:   120_000,
		}
	case kernel.RelParent:
		switch u {
		case "USA":
			return FamilyReunificationPolicy{
				Eligible:       true,
				RequireCitizen: true,
				QueueMonths:    15, // IR-5
				FilingFeeUSD:   140_000,
			}
		case "CAN", "AUS", "GBR":
			return FamilyReunificationPolicy{
				Eligible:       true,
				RequireCitizen: true,
				QueueMonths:    24,
				FilingFeeUSD:   160_000,
			}
		case "SGP", "JPN":
			return FamilyReunificationPolicy{
				Eligible:               true,
				MinNetWorthUSD:         50_000_000, // $500k
				RequireParentAge65Plus: true,
				QueueMonths:            18,
				FilingFeeUSD:           150_000,
			}
		default:
			return FamilyReunificationPolicy{
				Eligible:     true,
				QueueMonths:  14,
				FilingFeeUSD: 100_000,
			}
		}
	case kernel.RelSibling:
		if u == "DEU" || u == "JPN" || u == "SGP" {
			return FamilyReunificationPolicy{
				Eligible:    false,
				BlockReason: "reunification_sibling_not_permitted",
			}
		}
		q := 60
		if u == "USA" {
			q = 72 // F4 quota queue
		}
		return FamilyReunificationPolicy{
			Eligible:       true,
			RequireCitizen: true,
			QueueMonths:    q,
			FilingFeeUSD:   150_000,
		}
	default:
		return FamilyReunificationPolicy{
			Eligible:    false,
			BlockReason: "reunification_relation_ineligible",
		}
	}
}

// ComputeFamilyReunificationOdds computes deterministic approval probability at queue adjudication.
func ComputeFamilyReunificationOdds(sponsorHasCriminalRecord bool, sponsorComplianceRisk float64, sanctionStrength float64, incomeRatio float64) float64 {
	p := 0.88
	if incomeRatio >= 2.0 {
		p += 0.05
	} else if incomeRatio < 1.25 {
		p -= 0.15
	}
	if sponsorHasCriminalRecord {
		p -= 0.25
	}
	p -= sponsorComplianceRisk * 0.004
	p -= sanctionStrength * 0.45
	return math.Max(0.10, math.Min(0.97, p))
}
