package modern

import (
	"math"
	"slices"

	"birthseed/internal/kernel"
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

// Canonical dynamic earned personal traits (v0.7): positive & negative traits
// earned or lost organically based on sustained character development, health, and habits.
const (
	EarnedScholar           = "scholar"
	EarnedAthletic          = "athletic"
	EarnedSociable          = "sociable"
	EarnedDisciplined       = "disciplined"
	EarnedInvestor          = "investor"
	EarnedResilientSurvivor = "resilient_survivor"
	EarnedPhilanthropist    = "philanthropist"

	EarnedLazy       = "lazy"
	EarnedUneducated = "uneducated"
	EarnedUnhealthy  = "unhealthy"
	EarnedAnxious    = "anxious"
	EarnedReclusive  = "reclusive"
	EarnedReckless   = "reckless"
	EarnedAddicted   = "addicted"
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

// StressGainMultWithEarned scales monthly stress gain including EarnedResilientSurvivor resilience (-10%).
func StressGainMultWithEarned(a InnateAttributes, congenital, earned []string) float64 {
	m := StressGainMult(a, congenital)
	if HasTrait(earned, EarnedResilientSurvivor) {
		m *= 0.90
	}
	return clampApt(m, 0.63, 1.35)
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

// GrantEarnedTrait appends trait if not already present and reports whether it was newly added.
func GrantEarnedTrait(pc *PersonComponent, trait string) bool {
	if pc == nil || trait == "" || HasTrait(pc.EarnedTraits, trait) {
		return false
	}
	pc.EarnedTraits = append(pc.EarnedTraits, trait)
	return true
}

// IsPermanentEarnedTrait reports whether trait is a permanent achievement/milestone earned trait
// preserved across annual birthday earned-trait recalculation.
func IsPermanentEarnedTrait(trait string) bool {
	switch trait {
	case EarnedPhilanthropist, EarnedResilient, EarnedResilientSurvivor, "global_operator":
		return true
	default:
		return false
	}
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

// EarnedTraitInput supplies deterministic annual character metrics used to evaluate
// dynamic earned personal traits (both positive and negative).
type EarnedTraitInput struct {
	AgeYears              int
	Education             float64
	Health                float64
	Stress                float64
	Reputation            float64
	DegreesCount          int
	CareerRung            int
	TenureMonths          int
	Employed              bool
	ChronicBurnout        bool
	LivingFriends         int
	HasInvestments        bool
	NetWorthUSD           kernel.Amount
	Focus                 kernel.FocusMode
	SchoolStatus          string
	TruancyScore          float64
	BadCompanyLevel       int
	DelinquencyCount      int
	ActiveDependentHabits int
	CleanEmploymentMonths int
	EnrolledUniversity    bool
}

// IsNegativeEarnedTrait reports whether trait is one of the 7 negative developmental traits.
func IsNegativeEarnedTrait(trait string) bool {
	switch trait {
	case EarnedLazy, EarnedUneducated, EarnedUnhealthy, EarnedAnxious, EarnedReclusive, EarnedReckless, EarnedAddicted:
		return true
	default:
		return false
	}
}

// EvaluateEarnedTraits deterministically computes the character's active dynamic earned traits
// (mutually exclusive per behavioral axis, ordered canonically for bit-exact serialization).
func EvaluateEarnedTraits(in EarnedTraitInput) []string {
	var out []string
	// 1. Intellect / Education axis (Age 12+).
	if in.AgeYears >= 12 {
		if in.Education >= 65 || in.DegreesCount >= 1 {
			out = append(out, EarnedScholar)
		} else if (in.AgeYears >= 16 && in.Education < 25 && in.DegreesCount == 0) ||
			(in.AgeYears >= 14 && in.SchoolStatus == SchoolStatusNotEnrolled && in.Education < 20) ||
			(in.TruancyScore >= 50 && in.Education < 55) {
			out = append(out, EarnedUneducated)
		}
	}
	// 2. Physical / Wellness axis (Age 10+).
	if in.AgeYears >= 10 {
		if in.Health >= 85 && in.Stress <= 35 && !in.ChronicBurnout && in.ActiveDependentHabits == 0 {
			out = append(out, EarnedAthletic)
		} else if in.Health <= 48 || in.ActiveDependentHabits >= 1 {
			out = append(out, EarnedUnhealthy)
		}
	}
	// 3. Social axis (Age 10+).
	if in.AgeYears >= 10 {
		if in.Reputation >= 28 || in.LivingFriends >= 5 {
			out = append(out, EarnedSociable)
		} else if in.AgeYears >= 16 && in.Reputation <= -5 && in.LivingFriends <= 1 {
			out = append(out, EarnedReclusive)
		}
	}
	// 4. Work Ethic / Discipline axis (Age 18+ or severe truancy).
	if in.AgeYears >= 18 {
		if (in.Employed && (in.CareerRung >= 2 || in.TenureMonths >= 24)) || in.DegreesCount >= 2 {
			out = append(out, EarnedDisciplined)
		} else if (in.AgeYears >= 22 && !in.Employed && in.DegreesCount == 0 && !in.HasInvestments && in.Focus == kernel.FocusRecover) ||
			(in.TruancyScore >= 60 && !in.Employed && in.DegreesCount == 0) {
			out = append(out, EarnedLazy)
		}
	} else if in.AgeYears >= 12 && in.TruancyScore >= 60 {
		out = append(out, EarnedLazy)
	}
	// 5. Psychological Stress / Anxiety axis (Age 12+).
	if in.AgeYears >= 12 && (in.ChronicBurnout || in.Stress >= 68 || in.ActiveDependentHabits >= 1) {
		out = append(out, EarnedAnxious)
	}
	// 6. Financial / Investing axis (Age 18+).
	if in.AgeYears >= 18 && in.HasInvestments && in.NetWorthUSD >= 2_500_000 {
		out = append(out, EarnedInvestor)
	}
	// 7. Substance Dependence & Youth Recklessness axes (Age 12+, v0.11.1).
	if in.AgeYears >= 12 && in.ActiveDependentHabits >= 1 {
		out = append(out, EarnedAddicted)
	}
	if in.AgeYears >= 12 && (in.DelinquencyCount >= 2 || (in.BadCompanyLevel >= 2 && in.TruancyScore >= 40)) &&
		!in.EnrolledUniversity && in.CleanEmploymentMonths < 24 {
		out = append(out, EarnedReckless)
	}
	return out
}

// EarnedTraitOddsBias returns the transparent odds modifier from dynamic earned traits
// (+4% per relevant positive trait, -5% per relevant negative trait) for "job", "education", or "business".
func EarnedTraitOddsBias(earned []string, domain string) float64 {
	if len(earned) == 0 {
		return 0
	}
	bias := 0.0
	switch domain {
	case "job":
		if HasTrait(earned, EarnedScholar) {
			bias += 0.04
		}
		if HasTrait(earned, EarnedDisciplined) {
			bias += 0.04
		}
		if HasTrait(earned, EarnedSociable) {
			bias += 0.04
		}
		if HasTrait(earned, EarnedLazy) {
			bias -= 0.05
		}
		if HasTrait(earned, EarnedUneducated) {
			bias -= 0.05
		}
		if HasTrait(earned, EarnedAnxious) {
			bias -= 0.05
		}
		if HasTrait(earned, EarnedReckless) {
			bias -= 0.04
		}
		if HasTrait(earned, EarnedAddicted) {
			bias -= 0.06
		}
		return clampApt(bias, -0.18, 0.10)
	case "education":
		if HasTrait(earned, EarnedScholar) {
			bias += 0.04
		}
		if HasTrait(earned, EarnedDisciplined) {
			bias += 0.04
		}
		if HasTrait(earned, EarnedLazy) {
			bias -= 0.05
		}
		if HasTrait(earned, EarnedUneducated) {
			bias -= 0.05
		}
		if HasTrait(earned, EarnedAnxious) {
			bias -= 0.05
		}
		if HasTrait(earned, EarnedReckless) {
			bias -= 0.04
		}
		return clampApt(bias, -0.15, 0.08)
	case "business":
		if HasTrait(earned, EarnedInvestor) {
			bias += 0.04
		}
		if HasTrait(earned, EarnedDisciplined) {
			bias += 0.04
		}
		if HasTrait(earned, EarnedSociable) {
			bias += 0.04
		}
		if HasTrait(earned, EarnedLazy) {
			bias -= 0.05
		}
		if HasTrait(earned, EarnedAnxious) {
			bias -= 0.05
		}
		if HasTrait(earned, EarnedReclusive) {
			bias -= 0.05
		}
		if HasTrait(earned, EarnedAddicted) {
			bias -= 0.06
		}
		return clampApt(bias, -0.18, 0.10)
	default:
		return 0
	}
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

// BirthAptitudeResult holds the deterministic birth roll for hidden RPG attributes and congenital traits.
type BirthAptitudeResult struct {
	Innate             InnateAttributes
	CongenitalTraits   []string
	RevealedCongenital []string
}

// SampleBirthAptitude draws a zero-mean balanced 5-attribute RPG profile (mean 10, SD ~2.8, birth clamp [3, 18])
// plus 0..2 mutually exclusive congenital talents/conditions/fortunes, split into early-visible vs latent traits.
func SampleBirthAptitude(rng *kernel.RNG) BirthAptitudeResult {
	draw := func() int {
		v := int(math.Round(10.0 + rng.NormFloat64()*2.8))
		return clampIntApt(v, 3, 18)
	}
	a := InnateAttributes{
		Intellect: draw(),
		Physique:  draw(),
		Charisma:  draw(),
		Willpower: draw(),
		Luck:      draw(),
	}

	var cong []string
	add := func(tr string) {
		if len(cong) < 2 && !HasTrait(cong, tr) {
			cong = append(cong, tr)
		}
	}

	// Independent axis rolls calibrated so most characters have 0-2 distinct innate sparks or flaws.
	if r := rng.Float64(); r < 0.04 {
		add(CongProdigy)
		a.Intellect = clampIntApt(a.Intellect+4, 1, 20)
	} else if r < 0.14 {
		add(CongQuick)
		a.Intellect = clampIntApt(a.Intellect+2, 1, 20)
	} else if r > 0.91 {
		add(CongSlowLearner)
		a.Intellect = clampIntApt(a.Intellect-3, 1, 20)
	}

	if r := rng.Float64(); r < 0.09 {
		add(CongSportsTalent)
		a.Physique = clampIntApt(a.Physique+3, 1, 20)
	} else if r < 0.17 {
		add(CongRobust)
		a.Physique = clampIntApt(a.Physique+2, 1, 20)
	} else if r > 0.96 {
		add(CongLame)
		a.Physique = clampIntApt(a.Physique-3, 1, 20)
	} else if r > 0.89 {
		add(CongFrail)
		a.Physique = clampIntApt(a.Physique-2, 1, 20)
	}

	if r := rng.Float64(); r < 0.10 {
		add(CongCharming)
		a.Charisma = clampIntApt(a.Charisma+3, 1, 20)
	} else if r > 0.91 {
		add(CongSociallyAwkward)
		a.Charisma = clampIntApt(a.Charisma-3, 1, 20)
	}

	if r := rng.Float64(); r < 0.08 {
		add(CongCalm)
		a.Willpower = clampIntApt(a.Willpower+3, 1, 20)
	} else if r > 0.92 {
		add(CongHighStrung)
		a.Willpower = clampIntApt(a.Willpower-3, 1, 20)
	}

	if r := rng.Float64(); r < 0.08 {
		add(CongLucky)
		a.Luck = clampIntApt(a.Luck+4, 1, 20)
	} else if r > 0.92 {
		add(CongUnlucky)
		a.Luck = clampIntApt(a.Luck-4, 1, 20)
	}

	return BirthAptitudeResult{
		Innate:             a.Normalized(),
		CongenitalTraits:   cong,
		RevealedCongenital: filterEarlyVisible(cong),
	}
}

// InheritBirthAptitude blends two parents' hidden RPG attributes with 25% regression to the mean
// (preventing unbounded dynastic stat runaway over 10+ generations) and hereditary trait transmission.
func InheritBirthAptitude(
	rng *kernel.RNG,
	pA, pB InnateAttributes,
	pACong, pBCong []string,
) BirthAptitudeResult {
	aNorm := pA.Normalized()
	bNorm := pB.Normalized()
	blend := func(x, y int) int {
		mid := 0.5 * float64(x+y)
		val := 0.75*mid + 0.25*10.0 + rng.NormFloat64()*2.2
		return clampIntApt(int(math.Round(val)), 1, 20)
	}
	child := InnateAttributes{
		Intellect: blend(aNorm.Intellect, bNorm.Intellect),
		Physique:  blend(aNorm.Physique, bNorm.Physique),
		Charisma:  blend(aNorm.Charisma, bNorm.Charisma),
		Willpower: blend(aNorm.Willpower, bNorm.Willpower),
		Luck:      blend(aNorm.Luck, bNorm.Luck),
	}

	// Hereditary congenital traits carry 35% transmission chance (65% if both parents carry it);
	// non-hereditary fortune/spark rolls remain independent.
	hereditary := []string{
		CongProdigy, CongQuick, CongSlowLearner,
		CongSportsTalent, CongRobust, CongFrail,
		CongCharming, CongCalm, CongHighStrung,
	}
	var cong []string
	for _, tr := range hereditary {
		if len(cong) >= 2 {
			break
		}
		inA := HasTrait(pACong, tr)
		inB := HasTrait(pBCong, tr)
		if !inA && !inB {
			continue
		}
		prob := 0.35
		if inA && inB {
			prob = 0.65
		}
		if rng.Float64() < prob {
			cong = append(cong, tr)
		}
	}
	// Fresh independent fortune spark if child still has room.
	if len(cong) < 2 {
		if r := rng.Float64(); r < 0.07 {
			cong = append(cong, CongLucky)
		} else if r > 0.93 {
			cong = append(cong, CongUnlucky)
		}
	}

	return BirthAptitudeResult{
		Innate:             child,
		CongenitalTraits:   cong,
		RevealedCongenital: filterEarlyVisible(cong),
	}
}

func filterEarlyVisible(cong []string) []string {
	var vis []string
	for _, tr := range cong {
		if IsEarlyVisibleCongenital(tr) {
			vis = append(vis, tr)
		}
	}
	return vis
}

func clampIntApt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
