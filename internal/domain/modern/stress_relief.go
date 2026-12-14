package modern

import (
	"cmp"
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// Stress relief saturation bounds and per-tick anti-exploit caps (v0.10.2).
const (
	MaxMonthlyRepeatableRelief  = 10.0
	MaxMonthlyTotalRelief       = 22.0
	MaxStackedAfterglow         = -16.0
	MaxItemStressModifier       = -5.0
	MaxMonthlyPassiveMainEffect = 1.00
	MinStressorBufferMult       = 0.65
)

// PassiveStressBuffer aggregates ongoing monthly stress-attenuating protective structures.
type PassiveStressBuffer struct {
	PartnerAtten      float64
	SocialAtten       float64
	HobbyAtten        float64
	PetAtten          float64
	HousingAtten      float64
	TherapyAtten      float64
	TraitAtten        float64
	CongregationAtten float64
	MainEffectSum     float64
}

// BufferMult returns the bounded incoming stressor multiplier in [MinStressorBufferMult, 1.00].
func (b PassiveStressBuffer) BufferMult() float64 {
	total := b.PartnerAtten + b.SocialAtten + b.HobbyAtten + b.PetAtten + b.HousingAtten + b.TherapyAtten + b.TraitAtten + b.CongregationAtten
	return clampApt(1.0-total, MinStressorBufferMult, 1.0)
}

// CappedMainEffect returns passive monthly relief clamped to [0, MaxMonthlyPassiveMainEffect].
func (b PassiveStressBuffer) CappedMainEffect() float64 {
	return clampApt(b.MainEffectSum, 0.0, MaxMonthlyPassiveMainEffect)
}

// DiminishingReturnsFactor computes hedonic habituation scaling for repeatable channel load u >= 0.
func DiminishingReturnsFactor(load, alpha, gamma, floor float64) float64 {
	if load <= 0 || alpha <= 0 {
		return 1.0
	}
	if gamma <= 0 {
		gamma = 1.25
	}
	if floor <= 0 {
		floor = 0.15
	}
	f := 1.0 / (1.0 + alpha*math.Pow(load, gamma))
	return clampApt(f, floor, 1.0)
}

// EffectiveReliefResult captures pure Plan/Execute-parity relief outputs.
type EffectiveReliefResult struct {
	AppliedImmediate float64
	AppliedAfterglow float64
	DRFactor         float64
}

// ComputeEffectiveRelief evaluates immediate and decaying afterglow relief against habituation and monthly caps.
func ComputeEffectiveRelief(shock ReliefEventShock, channelLoad, monthlyRepeatableUsed, monthlyTotalUsed float64) EffectiveReliefResult {
	dr := 1.0
	isRepeatable := shock.Channel != ""
	if isRepeatable {
		alpha := shock.DRAlpha
		if alpha <= 0 {
			alpha = 0.45
		}
		dr = DiminishingReturnsFactor(channelLoad, alpha, shock.DRGamma, shock.DRFloor)
	}
	rawImm := math.Abs(shock.ImmediateDelta) * dr
	remGlobal := math.Max(0, MaxMonthlyTotalRelief-monthlyTotalUsed)
	if isRepeatable {
		remRep := math.Max(0, MaxMonthlyRepeatableRelief-monthlyRepeatableUsed)
		if remRep < remGlobal {
			remGlobal = remRep
		}
	}
	appliedImm := math.Min(rawImm, remGlobal)
	appliedGlow := -math.Abs(shock.AfterglowPeak) * dr
	return EffectiveReliefResult{
		AppliedImmediate: -appliedImm,
		AppliedAfterglow: appliedGlow,
		DRFactor:         dr,
	}
}

// DecayAfterglows advances all active afterglows by 1 tick, prunes expired/tiny entries,
// and returns the remaining canonically sorted slice plus capped net modifier offset in [MaxStackedAfterglow, 0].
func DecayAfterglows(glows []ActiveAfterglow, now kernel.Tick) ([]ActiveAfterglow, float64) {
	kept := make([]ActiveAfterglow, 0, len(glows))
	sum := 0.0
	for _, g := range glows {
		if g.ExpiresAt > 0 && now >= g.ExpiresAt {
			continue
		}
		hl := g.HalfLifeMonths
		if hl <= 0 {
			hl = 2.0
		}
		nextVal := g.CurrentOffset * math.Pow(0.5, 1.0/hl)
		if nextVal > -0.25 {
			continue
		}
		g.CurrentOffset = nextVal
		kept = append(kept, g)
		sum += nextVal
	}
	slices.SortFunc(kept, func(a, b ActiveAfterglow) int { return cmp.Compare(a.ID, b.ID) })
	return kept, math.Max(MaxStackedAfterglow, sum)
}

// UpsertAfterglow inserts or replaces an afterglow entry by ID, preserving canonical sort order.
func UpsertAfterglow(glows []ActiveAfterglow, g ActiveAfterglow) []ActiveAfterglow {
	out := make([]ActiveAfterglow, 0, len(glows)+1)
	for _, existing := range glows {
		if existing.ID != g.ID {
			out = append(out, existing)
		}
	}
	if g.ID != "" && g.CurrentOffset < -0.01 {
		out = append(out, g)
	}
	slices.SortFunc(out, func(a, b ActiveAfterglow) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

// DecayReliefUsage multiplies repeatable channel loads by decayFactor monthly and prunes negligible entries.
func DecayReliefUsage(usage []ReliefChannelUsage, decayFactor float64) []ReliefChannelUsage {
	if decayFactor <= 0 {
		return nil
	}
	out := make([]ReliefChannelUsage, 0, len(usage))
	for _, u := range usage {
		next := u.Load * decayFactor
		if next < 0.05 {
			continue
		}
		out = append(out, ReliefChannelUsage{Channel: u.Channel, Load: next})
	}
	slices.SortFunc(out, func(a, b ReliefChannelUsage) int { return cmp.Compare(a.Channel, b.Channel) })
	return out
}

// ChannelLoad returns the stored habituation load for channel (or 0 if absent).
func ChannelLoad(usage []ReliefChannelUsage, channel string) float64 {
	for _, u := range usage {
		if u.Channel == channel {
			return u.Load
		}
	}
	return 0
}

// IncrementReliefUsage increments channel's habituation load by 1.0 and returns both the updated slice and prior load.
func IncrementReliefUsage(usage []ReliefChannelUsage, channel string) ([]ReliefChannelUsage, float64) {
	if channel == "" {
		return usage, 0
	}
	prev := 0.0
	found := false
	out := make([]ReliefChannelUsage, 0, len(usage)+1)
	for _, u := range usage {
		if u.Channel == channel {
			prev = u.Load
			found = true
			out = append(out, ReliefChannelUsage{Channel: channel, Load: u.Load + 1.0})
		} else {
			out = append(out, u)
		}
	}
	if !found {
		out = append(out, ReliefChannelUsage{Channel: channel, Load: 1.0})
	}
	slices.SortFunc(out, func(a, b ReliefChannelUsage) int { return cmp.Compare(a.Channel, b.Channel) })
	return out, prev
}

// EffectiveStressRecoverMult combines innate Willpower/congenital resilience with earned and coping traits in [0.65, 1.50].
func EffectiveStressRecoverMult(a InnateAttributes, congenital, earned, coping []string) float64 {
	m := StressRecoverMult(a, congenital)
	if HasTrait(earned, EarnedDisciplined) {
		m += 0.06
	}
	if HasTrait(earned, EarnedAthletic) {
		m += 0.08
	}
	if HasTrait(earned, EarnedResilient) {
		m += 0.10
	}
	if HasTrait(earned, EarnedAnxious) {
		m -= 0.12
	}
	for _, c := range coping {
		switch c {
		case CopingJournaling:
			m += 0.08
		case CopingExerciseOutlet:
			m += 0.10
		case CopingConfidant:
			m += 0.06
		case CopingWorkaholicNumbing:
			m -= 0.10
		case CopingSubstanceUse:
			m -= 0.08
		case CopingCynicalDetachment:
			m += 0.04
		}
	}
	return clampApt(m, 0.65, 1.50)
}

// TraitStressAttenuation sums net positive/negative incoming-stressor buffer attenuation from earned and coping traits.
func TraitStressAttenuation(earned, coping []string, hasConfidant bool) float64 {
	var att float64
	if HasTrait(earned, EarnedDisciplined) {
		att += 0.04
	}
	if HasTrait(earned, EarnedAthletic) {
		att += 0.04
	}
	if HasTrait(earned, EarnedResilient) {
		att += 0.07
	}
	if HasTrait(earned, EarnedAnxious) {
		att -= 0.08
	}
	for _, c := range coping {
		switch c {
		case CopingJournaling:
			att += 0.03
		case CopingExerciseOutlet:
			att += 0.04
		case CopingConfidant:
			if hasConfidant {
				att += 0.06
			}
		case CopingWorkaholicNumbing:
			att += 0.05
		case CopingCynicalDetachment:
			att += 0.04
		}
	}
	return clampApt(att, -0.15, 0.25)
}

// ReliefShockMarriage returns the honeymoon stress relief shock (0.5x on recent remarriage).
func ReliefShockMarriage(remarriage bool) ReliefEventShock {
	mult := 1.0
	if remarriage {
		mult = 0.5
	}
	return ReliefEventShock{
		ID:             "rel:marriage",
		ImmediateDelta: -6.0 * mult,
		AfterglowPeak:  -8.0 * mult,
		HalfLifeMonths: 12.0,
		MaxMonths:      24,
		Source:         kernel.NewTextRef("modern.relief.marriage", nil),
	}
}

// ReliefShockChildBirth returns dual-valence childbirth joy relief (0.5x for 3rd+ child).
func ReliefShockChildBirth(childOrdinal int) ReliefEventShock {
	mult := 1.0
	if childOrdinal >= 3 {
		mult = 0.5
	}
	return ReliefEventShock{
		ID:             "rel:child_birth",
		ImmediateDelta: -8.0 * mult,
		AfterglowPeak:  -10.0 * mult,
		HalfLifeMonths: 6.0,
		MaxMonths:      12,
		Source:         kernel.NewTextRef("modern.relief.child_birth", nil),
	}
}

// ReliefShockReEmployment scales job-landing relief with prior unemployment duration (or modest lift on switch).
func ReliefShockReEmployment(unempMonths int, wasEmployed bool) ReliefEventShock {
	if wasEmployed {
		return ReliefEventShock{
			ID:             "career:job_switch",
			ImmediateDelta: -2.0,
			AfterglowPeak:  -3.0,
			HalfLifeMonths: 1.5,
			MaxMonths:      3,
			Source:         kernel.NewTextRef("modern.relief.job_switch", nil),
		}
	}
	m := unempMonths
	if m > 12 {
		m = 12
	} else if m < 0 {
		m = 0
	}
	imm := -(4.0 + float64(m)*0.75)
	return ReliefEventShock{
		ID:             "career:reemployed",
		ImmediateDelta: imm,
		AfterglowPeak:  -6.0,
		HalfLifeMonths: 3.0,
		MaxMonths:      6,
		Source:         kernel.NewTextRef("modern.relief.reemployed", nil),
	}
}

// ReliefShockPromotion returns the milestone relief shock upon career promotion.
func ReliefShockPromotion() ReliefEventShock {
	return ReliefEventShock{
		ID:             "career:promotion",
		ImmediateDelta: -5.0,
		AfterglowPeak:  -6.0,
		HalfLifeMonths: 6.0,
		MaxMonths:      12,
		Source:         kernel.NewTextRef("modern.relief.promotion", nil),
	}
}

// ReliefShockDegreeGraduated returns scaled stress relief upon completing a degree tier.
func ReliefShockDegreeGraduated(tier string) ReliefEventShock {
	imm := -6.0
	switch tier {
	case DegreeMasters, DegreeMBA, DegreeProfessional:
		imm = -8.0
	case DegreePhD:
		imm = -10.0
	}
	return ReliefEventShock{
		ID:             "edu:graduated:" + tier,
		ImmediateDelta: imm,
		AfterglowPeak:  -6.0,
		HalfLifeMonths: 4.0,
		MaxMonths:      8,
		Source:         kernel.NewTextRef("modern.relief.graduated", nil),
	}
}

// ReliefShockDebtPaidOff returns relief for paying off a student loan or residential mortgage cleanly.
func ReliefShockDebtPaidOff(kind string) ReliefEventShock {
	imm, glow, hl, horizon := -8.0, -5.0, 4.0, 8
	if kind == "mortgage" {
		imm, glow, hl, horizon = -12.0, -8.0, 6.0, 12
	}
	return ReliefEventShock{
		ID:             "fin:debt_paid_off:" + kind,
		ImmediateDelta: imm,
		AfterglowPeak:  glow,
		HalfLifeMonths: hl,
		MaxMonths:      horizon,
		Source:         kernel.NewTextRef("modern.relief.debt_paid_off", nil),
	}
}

// ReliefShockBizProfitMilestone returns one-time founder survival relief after 3 profitable months.
func ReliefShockBizProfitMilestone() ReliefEventShock {
	return ReliefEventShock{
		ID:             "biz:profit_milestone",
		ImmediateDelta: -6.0,
		AfterglowPeak:  -6.0,
		HalfLifeMonths: 4.0,
		MaxMonths:      8,
		Source:         kernel.NewTextRef("modern.relief.biz_profit_milestone", nil),
	}
}

// ReliefShockBizSuccessfulExit returns entrepreneurial exit relief when proceeds >= 1.5x seed.
func ReliefShockBizSuccessfulExit(highMultiple bool) ReliefEventShock {
	imm := -10.0
	if highMultiple {
		imm = -14.0
	}
	return ReliefEventShock{
		ID:             "biz:successful_exit",
		ImmediateDelta: imm,
		AfterglowPeak:  -8.0,
		HalfLifeMonths: 6.0,
		MaxMonths:      12,
		Source:         kernel.NewTextRef("modern.relief.business_exit", nil),
	}
}

// ReliefShockTrialAcquittal returns stress relief upon winning a contested tax/legal trial.
func ReliefShockTrialAcquittal() ReliefEventShock {
	return ReliefEventShock{
		ID:             "legal:acquittal",
		ImmediateDelta: -8.0,
		AfterglowPeak:  -4.0,
		HalfLifeMonths: 3.0,
		MaxMonths:      6,
		Source:         kernel.NewTextRef("modern.relief.trial_acquitted", nil),
	}
}

// ReliefShockTrustUnlocked returns milestone relief when a vested TrustFundAccount disburses.
func ReliefShockTrustUnlocked() ReliefEventShock {
	return ReliefEventShock{
		ID:             "trust:unlocked",
		ImmediateDelta: -4.0,
		AfterglowPeak:  -4.0,
		HalfLifeMonths: 2.0,
		MaxMonths:      4,
		Source:         kernel.NewTextRef("modern.relief.trust_unlocked", nil),
	}
}
