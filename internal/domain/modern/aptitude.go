package modern

import (
	"math"
	"slices"
)

// Canonical congenital talents, physical conditions, and fortune archetypes (v0.5).
const (
	CongSportsTalent    = "sports_talent"
	CongProdigy         = "prodigy"
	CongQuick           = "quick"
	CongRobust          = "robust"
	CongCharming        = "charming"
	CongCalm            = "calm"
	CongLucky           = "lucky"
	CongFrail           = "frail"
	CongLame            = "lame"
	CongSlowLearner     = "slow_learner"
	CongSociallyAwkward = "socially_awkward"
	CongHighStrung      = "high_strung"
	CongUnlucky         = "unlucky"
)

// InnateAttributes stores the 5 hidden birth-seeded RPG core attributes (1..20 scale, mean 10).
// Zero values normalize cleanly to 10 for backward compatibility with pre-v0.5 saves and test fixtures.
type InnateAttributes struct {
	Intellect int `json:"intellect,omitempty"` // INT: education/research soft cap & learning speed
	Physique  int `json:"physique,omitempty"`  // PHY: physical/athletic ceiling & health wear resilience
	Charisma  int `json:"charisma,omitempty"`  // CHA: reputation/social soft cap & negotiation/marriage odds
	Willpower int `json:"willpower,omitempty"` // WIL: personal bandwidth cap & stress resistance/recovery
	Luck      int `json:"luck,omitempty"`      // LCK: flat chance bias & windfall vs setback weight
}

// DefaultInnateAttributes returns a balanced neutral (10/10/10/10/10) attribute profile.
func DefaultInnateAttributes() InnateAttributes {
	return InnateAttributes{Intellect: 10, Physique: 10, Charisma: 10, Willpower: 10, Luck: 10}
}

// Normalized returns a copy with unset (<= 0) fields defaulted to 10 and all fields clamped to [1, 20].
func (a InnateAttributes) Normalized() InnateAttributes {
	norm := func(v int) int {
		if v <= 0 {
			return 10
		}
		if v > 20 {
			return 20
		}
		return v
	}
	return InnateAttributes{
		Intellect: norm(a.Intellect),
		Physique:  norm(a.Physique),
		Charisma:  norm(a.Charisma),
		Willpower: norm(a.Willpower),
		Luck:      norm(a.Luck),
	}
}

// SoftCapFor maps a 1..20 hidden RPG attribute to its personal trainable skill soft cap in [35, 94].
// Examples: attr=5 -> 46, attr=10 -> 62, attr=16 -> 81.2, attr=20 -> 94.
func SoftCapFor(attr int) float64 {
	if attr <= 0 {
		attr = 10
	}
	return clampApt(30.0+3.2*float64(attr), 35.0, 94.0)
}

// SoftCapGainMultiplier returns the smooth diminishing-returns factor applied when training
// a skill above its personal SoftCap: 1.0 up to SoftCap, decaying via 1 / (1 + ((S-Cap)/10)^1.6)
// down to a 0.08 floor so reaching 100 is slower for low-aptitude characters but never soft-locked.
func SoftCapGainMultiplier(current, softCap float64) float64 {
	if current <= softCap {
		return 1.0
	}
	over := (current - softCap) / 10.0
	mult := 1.0 / (1.0 + math.Pow(over, 1.6))
	return clampApt(mult, 0.08, 1.0)
}

// ApplySoftCapGain computes the effective positive stat gain given baseDelta, birth rateMult, and softCap.
func ApplySoftCapGain(current, baseDelta, rateMult, softCap float64) float64 {
	if baseDelta <= 0 {
		return baseDelta
	}
	return baseDelta * rateMult * SoftCapGainMultiplier(current, softCap)
}

// EduRateMult returns the character's learning speed multiplier in [0.65, 1.45].
func EduRateMult(a InnateAttributes, congenital []string) float64 {
	n := a.Normalized()
	m := 1.0 + float64(n.Intellect-10)*0.035
	if HasTrait(congenital, CongProdigy) {
		m += 0.15
	} else if HasTrait(congenital, CongQuick) {
		m += 0.08
	}
	if HasTrait(congenital, CongSlowLearner) {
		m -= 0.15
	}
	return clampApt(m, 0.65, 1.45)
}

// PhysRateMult returns the character's physical/athletic development speed multiplier in [0.60, 1.45].
func PhysRateMult(a InnateAttributes, congenital []string) float64 {
	n := a.Normalized()
	m := 1.0 + float64(n.Physique-10)*0.035
	if HasTrait(congenital, CongSportsTalent) {
		m += 0.20
	}
	if HasTrait(congenital, CongFrail) {
		m -= 0.15
	}
	if HasTrait(congenital, CongLame) {
		m -= 0.25
	}
	return clampApt(m, 0.60, 1.45)
}

// SocialRateMult returns the character's reputation/relationship velocity multiplier in [0.65, 1.45].
func SocialRateMult(a InnateAttributes, congenital []string) float64 {
	n := a.Normalized()
	m := 1.0 + float64(n.Charisma-10)*0.035
	if HasTrait(congenital, CongCharming) {
		m += 0.18
	}
	if HasTrait(congenital, CongSociallyAwkward) {
		m -= 0.18
	}
	return clampApt(m, 0.65, 1.45)
}

// StressGainMult scales monthly stress build-up during overload in [0.70, 1.35].
func StressGainMult(a InnateAttributes, congenital []string) float64 {
	n := a.Normalized()
	m := 1.0 - float64(n.Willpower-10)*0.025
	if HasTrait(congenital, CongCalm) {
		m -= 0.15
	}
	if HasTrait(congenital, CongHighStrung) {
		m += 0.18
	}
	return clampApt(m, 0.70, 1.35)
}

// StressRecoverMult scales monthly stress recovery speed in [0.75, 1.35].
func StressRecoverMult(a InnateAttributes, congenital []string) float64 {
	n := a.Normalized()
	m := 1.0 + float64(n.Willpower-10)*0.025
	if HasTrait(congenital, CongCalm) {
		m += 0.15
	}
	if HasTrait(congenital, CongHighStrung) {
		m -= 0.12
	}
	return clampApt(m, 0.75, 1.35)
}

// HealthWearMult scales stress/aging health erosion in [0.75, 1.35].
func HealthWearMult(a InnateAttributes, congenital []string) float64 {
	n := a.Normalized()
	m := 1.0 - float64(n.Physique-10)*0.02
	if HasTrait(congenital, CongRobust) {
		m -= 0.18
	}
	if HasTrait(congenital, CongFrail) {
		m += 0.18
	}
	if HasTrait(congenital, CongLame) {
		m += 0.10
	}
	return clampApt(m, 0.75, 1.35)
}

// PersonalBandwidthCap computes the character's safe monthly workload ceiling (centered at 100 for WIL=10).
func PersonalBandwidthCap(a InnateAttributes, congenital []string) int {
	n := a.Normalized()
	capVal := 100 + int(math.Round(float64(n.Willpower-10)*1.5))
	if HasTrait(congenital, CongLame) {
		capVal -= 5
	}
	if capVal < 80 {
		return 80
	}
	if capVal > 115 {
		return 115
	}
	return capVal
}

// LuckOddsBias returns the flat probability shift in [-0.12, +0.12] applied to stochastic rolls.
func LuckOddsBias(a InnateAttributes, congenital []string) float64 {
	n := a.Normalized()
	bias := float64(n.Luck-10) * 0.008
	if HasTrait(congenital, CongLucky) {
		bias += 0.05
	}
	if HasTrait(congenital, CongUnlucky) {
		bias -= 0.05
	}
	return clampApt(bias, -0.12, 0.12)
}

// CharismaOddsBias returns the interview/negotiation odds adjustment in [-0.08, +0.10].
func CharismaOddsBias(a InnateAttributes, congenital []string) float64 {
	n := a.Normalized()
	bias := float64(n.Charisma-10) * 0.006
	if HasTrait(congenital, CongCharming) {
		bias += 0.04
	}
	if HasTrait(congenital, CongSociallyAwkward) {
		bias -= 0.04
	}
	return clampApt(bias, -0.08, 0.10)
}

// OverCapOddsPenalty computes the transparent odds friction when attempting a decision whose
// required threshold exceeds the character's personal soft cap (clamped to [-0.18, 0.0]).
func OverCapOddsPenalty(req, softCap float64) float64 {
	if req <= softCap {
		return 0
	}
	return clampApt(-(req-softCap)*0.005, -0.18, 0.0)
}

// OverCapExtraMonths returns extra Decision Queue preparation months (0..2) when pushing above soft cap.
func OverCapExtraMonths(req, softCap float64) int {
	diff := req - softCap
	switch {
	case diff >= 22:
		return 2
	case diff >= 10:
		return 1
	default:
		return 0
	}
}

// IsEarlyVisibleCongenital reports whether a congenital condition is visible from early childhood (Ages 0-3)
// rather than revealed organically via Ages 3-14 childhood discovery events.
func IsEarlyVisibleCongenital(trait string) bool {
	switch trait {
	case CongLame, CongFrail, CongRobust:
		return true
	default:
		return false
	}
}

// OpposingTrait returns the mutually exclusive personality trait on the same axis, or "" if none.
func OpposingTrait(trait string) string {
	switch trait {
	case "ambitious":
		return "content"
	case "content":
		return "ambitious"
	case "risk_taker":
		return "cautious"
	case "cautious":
		return "risk_taker"
	case "diligent":
		return "relaxed"
	case "relaxed":
		return "diligent"
	case "curious":
		return "practical"
	case "practical":
		return "curious"
	case "empathetic":
		return "calculating"
	case "calculating":
		return "empathetic"
	case "gregarious":
		return "introverted"
	case "introverted":
		return "gregarious"
	default:
		return ""
	}
}

// HasTrait reports whether target is present in traits.
func HasTrait(traits []string, target string) bool {
	return slices.Contains(traits, target)
}

// AddPersonalityTrait appends trait to a copy of traits while enforcing opposing-axis mutual exclusion
// and an upper cap (maxTraits, default 4).
func AddPersonalityTrait(traits []string, trait string, maxTraits int) []string {
	if trait == "" {
		return slices.Clone(traits)
	}
	if maxTraits <= 0 {
		maxTraits = 4
	}
	opp := OpposingTrait(trait)
	out := make([]string, 0, len(traits)+1)
	for _, existing := range traits {
		if existing == trait || (opp != "" && existing == opp) {
			continue
		}
		out = append(out, existing)
	}
	if len(out) >= maxTraits {
		return out
	}
	return append(out, trait)
}

// TraitStressDelta computes the net trait-aligned stress shift (-4 per affinity match, +6 per conflict match,
// clamped to [-8, +12]).
func TraitStressDelta(actorTraits, affinity, conflict []string) float64 {
	delta := 0.0
	for _, a := range affinity {
		if HasTrait(actorTraits, a) {
			delta -= 4.0
		}
	}
	for _, c := range conflict {
		if HasTrait(actorTraits, c) {
			delta += 6.0
		}
	}
	return clampApt(delta, -8.0, 12.0)
}

// EffectiveChoiceStressDelta applies trait affinity/conflict stress adjustments to a storylet choice's
// base stress delta while guaranteeing that inherently stressful choices (baseDelta > 0, e.g. exam cramming)
// remain positive rather than inverting into stress relief.
func EffectiveChoiceStressDelta(baseDelta float64, actorTraits, affinity, conflict []string) float64 {
	net := baseDelta + TraitStressDelta(actorTraits, affinity, conflict)
	if baseDelta > 0 {
		minStress := math.Max(1.0, math.Ceil(baseDelta*0.40))
		if net < minStress {
			return minStress
		}
	}
	return net
}

func clampApt(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
