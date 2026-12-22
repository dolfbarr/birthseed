package modern

import (
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// Granular mental health chronic track identifiers and treatment parameters (v0.21.3).
const (
	MHKindChronicBurnout = "chronic_burnout"
	MHKindDepression     = "depression"
	MHKindAnxiety        = "anxiety"
	MHKindPTSDGrief      = "ptsd_grief"
	MHKindLegacy         = "mental_health"

	PsychMedMonthlyUSD kernel.Amount = 7_500 // $75/mo base cost (OOP-scaled)
)

var allGranularMHKinds = []string{
	MHKindChronicBurnout,
	MHKindDepression,
	MHKindAnxiety,
	MHKindPTSDGrief,
}

// AllGranularMentalHealthKinds returns the 4 granular mental health conditions in deterministic order.
func AllGranularMentalHealthKinds() []string {
	return slices.Clone(allGranularMHKinds)
}

// IsMentalHealthKind reports whether kind is any granular mental health track or the legacy "mental_health" key.
func IsMentalHealthKind(kind string) bool {
	return kind == MHKindLegacy || slices.Contains(allGranularMHKinds, kind)
}

// HasAnyMentalHealthCondition reports whether hc carries at least one active mental health condition.
func HasAnyMentalHealthCondition(hc *HealthComponent) bool {
	if hc == nil {
		return false
	}
	for _, c := range hc.Chronics {
		if IsMentalHealthKind(c.Kind) {
			return true
		}
	}
	return false
}

var activeMentalHealthOrder = [5]string{
	MHKindChronicBurnout,
	MHKindDepression,
	MHKindAnxiety,
	MHKindPTSDGrief,
	MHKindLegacy,
}

// ActiveMentalHealthConditions returns active mental health conditions sorted in canonical deterministic order.
func ActiveMentalHealthConditions(hc *HealthComponent) []ChronicCondition {
	if hc == nil || len(hc.Chronics) == 0 {
		return nil
	}
	var out []ChronicCondition
	for _, k := range activeMentalHealthOrder {
		if c, ok := HasChronic(hc, k); ok {
			if out == nil {
				out = make([]ChronicCondition, 0, 4)
			}
			out = append(out, c)
		}
	}
	return out
}

// MentalHealthAmbientStressOffset returns bounded cumulative ongoing stress load from active mental health tracks.
func MentalHealthAmbientStressOffset(hc *HealthComponent) float64 {
	if hc == nil {
		return 0
	}
	total := 0.0
	for _, c := range hc.Chronics {
		if !IsMentalHealthKind(c.Kind) {
			continue
		}
		if c.Stage == "managed" {
			total += 3.0
		} else {
			total += 7.5
		}
	}
	if total > 9.0 {
		return 9.0
	}
	return total
}

// MentalHealthBandwidthPenalty returns cognitive bandwidth friction (anxiety impairs attention/focus).
func MentalHealthBandwidthPenalty(hc *HealthComponent) int {
	if hc == nil {
		return 0
	}
	pen := 0
	if anx, ok := HasChronic(hc, MHKindAnxiety); ok {
		if anx.Stage == "managed" {
			pen += 1
		} else {
			pen += 3
		}
	}
	if dep, ok := HasChronic(hc, MHKindDepression); ok && dep.Stage != "managed" {
		pen += 1
	}
	if pen > 4 {
		return 4
	}
	return pen
}

// MentalHealthTreatmentHintKey returns the canonical locale key explaining therapy vs medication effectiveness.
func MentalHealthTreatmentHintKey(kind string) string {
	switch kind {
	case MHKindChronicBurnout:
		return "modern.health.mh_hint.chronic_burnout"
	case MHKindDepression:
		return "modern.health.mh_hint.depression"
	case MHKindAnxiety:
		return "modern.health.mh_hint.anxiety"
	case MHKindPTSDGrief:
		return "modern.health.mh_hint.ptsd_grief"
	default:
		return "modern.health.mh_hint.mental_health"
	}
}

// MentalHealthMonthlyRemissionOdds computes per-month step improvement probability
// (undiagnosed/uncontrolled -> managed -> remitted) distinguishing psychotherapy vs medication paths.
func MentalHealthMonthlyRemissionOdds(
	kind, stage string,
	therapyActive bool,
	therapyStreak int,
	medActive bool,
	medStreak int,
	closeContacts int,
	onRecoveryFocus bool,
	stress float64,
	isolationMonths int,
) float64 {
	// Untreated baseline: gradual natural stabilization if stress is controlled and social ties exist.
	odds := 0.02
	if stage == "managed" {
		odds = 0.03
	}

	if therapyActive && therapyStreak >= 3 {
		switch kind {
		case MHKindPTSDGrief, MHKindChronicBurnout:
			odds += 0.14
		case MHKindAnxiety, MHKindDepression, MHKindLegacy:
			odds += 0.11
		}
	} else if therapyActive {
		odds += 0.04
	}

	if medActive && medStreak >= 2 {
		switch kind {
		case MHKindDepression, MHKindAnxiety:
			odds += 0.12
		case MHKindPTSDGrief, MHKindLegacy:
			odds += 0.09
		case MHKindChronicBurnout:
			odds += 0.05 // Burnout responds primarily to rest + counseling rather than SSRIs alone
		}
	}

	if closeContacts >= 2 {
		odds += 0.03
	}
	if onRecoveryFocus {
		odds += 0.04
	}
	// v2.19.0 I5: Smooth Weibull/logistic stress & isolation damping instead of hard stress>=78 / isolation>=6 steps.
	stressPenalty := 0.08 / (1.0 + math.Exp(-0.14*(stress-72.0)))
	isoPenalty := 0.055 / (1.0 + math.Exp(-0.45*(float64(isolationMonths)-5.0)))
	odds -= stressPenalty + isoPenalty
	return clampApt(odds, 0.01, 0.34)
}
