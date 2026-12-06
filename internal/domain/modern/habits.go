package modern

import (
	"cmp"
	"math"
	"slices"

	"worldline/internal/kernel"
)

// Canonical habit/substance tracks, stages, storylets, and bad-company relation tags (v0.11.1).
const (
	HabitSmoking   = "smoking"
	HabitAlcohol   = "alcohol"
	HabitSubstance = "substance"

	HabitStageNone      = "none"
	HabitStageCasual    = "casual"
	HabitStageDependent = "dependent"
	HabitStageRemission = "in_remission"

	StoryletHabitCravingSmoking   = "habit_craving_smoking"
	StoryletHabitCravingAlcohol   = "habit_craving_alcohol"
	StoryletHabitCravingSubstance = "habit_craving_substance"
	StoryletHabitOverdoseCrisis   = "habit_overdose_crisis"
	StoryletYouthExpulsion        = "youth_school_expulsion"

	RelTagBadInfluence = "bad_influence"
)

// CanonicalHabitKinds defines deterministic iteration order across the 3 tracked habit axes.
var CanonicalHabitKinds = []string{HabitSmoking, HabitAlcohol, HabitSubstance}

// HabitTrackState stores per-track substance/habit exposure, dependence, and cessation history.
type HabitTrackState struct {
	Kind                 string      `json:"kind"`
	Stage                string      `json:"stage"`
	ExposureMonths       int         `json:"exposure_months,omitempty"`
	MonthsSober          int         `json:"months_sober,omitempty"`
	QuitAttempts         int         `json:"quit_attempts,omitempty"`
	WithdrawalLeft       int         `json:"withdrawal_left,omitempty"`
	MedAssistedUntilTick kernel.Tick `json:"med_assisted_until_tick,omitempty"`
	RehabBoostUntilTick  kernel.Tick `json:"rehab_boost_until_tick,omitempty"`
	LastRelapseTick      kernel.Tick `json:"last_relapse_tick,omitempty"`
	LastCravingTick      kernel.Tick `json:"last_craving_tick,omitempty"`
}

// YouthConductState stores school truancy, peer influence, and delinquency counters (v0.11.1 + v0.17.0 hook).
type YouthConductState struct {
	TruancyScore            float64 `json:"truancy_score,omitempty"`
	BadCompanyLevel         int     `json:"bad_company_level,omitempty"`
	DelinquencyCount        int     `json:"delinquency_count,omitempty"`
	DisciplinaryStrikes     int     `json:"disciplinary_strikes,omitempty"`
	ExpulsionInterruptFired bool    `json:"expulsion_interrupt_fired,omitempty"`
}

// RelapseFactorsInput collects empirical risk and protective inputs for ComputeRelapseOdds.
type RelapseFactorsInput struct {
	Willpower          int
	Stress             float64
	EarnedTraits       []string
	CongenitalTraits   []string
	TherapyActive      bool
	RehabBoostActive   bool
	MedAssistedActive  bool
	SupportiveContacts int
	BadCompanyLevel    int
	QuitAttempts       int
}

// HabitKindFromCravingStorylet resolves the habit track key from a craving PendingInterrupt StoryletID.
func HabitKindFromCravingStorylet(storyletID string) (string, bool) {
	switch storyletID {
	case StoryletHabitCravingSmoking:
		return HabitSmoking, true
	case StoryletHabitCravingAlcohol:
		return HabitAlcohol, true
	case StoryletHabitCravingSubstance:
		return HabitSubstance, true
	default:
		return "", false
	}
}

// CravingStoryletForHabit returns the canonical craving interrupt StoryletID for kind.
func CravingStoryletForHabit(kind string) string {
	switch kind {
	case HabitSmoking:
		return StoryletHabitCravingSmoking
	case HabitAlcohol:
		return StoryletHabitCravingAlcohol
	case HabitSubstance:
		return StoryletHabitCravingSubstance
	default:
		return StoryletHabitCravingSmoking
	}
}

// GetHabit returns the named habit track if present on HealthComponent.
func GetHabit(hc *HealthComponent, kind string) (HabitTrackState, bool) {
	if hc == nil {
		return HabitTrackState{}, false
	}
	for _, h := range hc.Habits {
		if h.Kind == kind {
			return h, true
		}
	}
	return HabitTrackState{}, false
}

// UpsertHabit inserts or replaces one habit track while preserving canonical deterministic ordering.
func UpsertHabit(habits []HabitTrackState, next HabitTrackState) []HabitTrackState {
	out := make([]HabitTrackState, 0, len(habits)+1)
	replaced := false
	for _, h := range habits {
		if h.Kind == next.Kind {
			out = append(out, next)
			replaced = true
		} else {
			out = append(out, h)
		}
	}
	if !replaced {
		out = append(out, next)
	}
	habitOrder := func(k string) int {
		switch k {
		case HabitSmoking:
			return 0
		case HabitAlcohol:
			return 1
		case HabitSubstance:
			return 2
		default:
			return 3
		}
	}
	slices.SortFunc(out, func(a, b HabitTrackState) int {
		if oa, ob := habitOrder(a.Kind), habitOrder(b.Kind); oa != ob {
			return cmp.Compare(oa, ob)
		}
		return cmp.Compare(a.Kind, b.Kind)
	})
	return out
}

// CountDependentHabits counts active habit tracks currently at HabitStageDependent.
func CountDependentHabits(hc *HealthComponent) int {
	if hc == nil {
		return 0
	}
	n := 0
	for _, h := range hc.Habits {
		if h.Stage == HabitStageDependent {
			n++
		}
	}
	return n
}

// HasActiveHabitStage reports whether hc holds kind in stage.
func HasActiveHabitStage(hc *HealthComponent, kind, stage string) bool {
	h, ok := GetHabit(hc, kind)
	return ok && h.Stage == stage
}

// RelapseBaseHazard computes exponentially decaying monthly relapse hazard h_inf + (h_0 - h_inf)*exp(-k*m).
func RelapseBaseHazard(kind string, monthsSober int) float64 {
	if monthsSober < 0 {
		monthsSober = 0
	}
	var h0, kappa, hInf float64
	switch kind {
	case HabitAlcohol:
		h0, kappa, hInf = 0.56, 0.38, 0.0110
	case HabitSubstance:
		h0, kappa, hInf = 0.70, 0.34, 0.0140
	default: // smoking
		h0, kappa, hInf = 0.62, 0.45, 0.0085
	}
	return hInf + (h0-hInf)*math.Exp(-kappa*float64(monthsSober))
}

func buildRelapseFactors(in RelapseFactorsInput) []LogOddsFactor {
	factors := make([]LogOddsFactor, 0, 8)
	wil := in.Willpower
	if wil <= 0 {
		wil = 10
	}
	if wilDelta := -0.08 * float64(wil-10); math.Abs(wilDelta) > 1e-6 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.willpower", LogOddsDelta: clampApt(wilDelta, -0.80, 0.72)})
	}
	if HasTrait(in.EarnedTraits, EarnedDisciplined) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.discipline", LogOddsDelta: -0.40})
	}
	if HasTrait(in.CongenitalTraits, CongCalm) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.calm", LogOddsDelta: -0.30})
	}
	if HasTrait(in.EarnedTraits, EarnedAnxious) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.anxious", LogOddsDelta: 0.45})
	}
	if HasTrait(in.CongenitalTraits, CongHighStrung) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.high_strung", LogOddsDelta: 0.35})
	}
	switch {
	case in.Stress < 30:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.low_stress", LogOddsDelta: -0.30})
	case in.Stress >= 85:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.high_stress", LogOddsDelta: 1.25})
	case in.Stress >= 65:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.high_stress", LogOddsDelta: 0.65})
	}
	if in.TherapyActive {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.therapy", LogOddsDelta: -0.60})
	}
	if in.RehabBoostActive {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.rehab_boost", LogOddsDelta: -1.05})
	}
	if in.MedAssistedActive {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.med_assisted", LogOddsDelta: -0.55})
	}
	if in.SupportiveContacts >= 2 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.support_network", LogOddsDelta: -0.30})
	}
	if in.BadCompanyLevel >= 1 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.bad_company", LogOddsDelta: 0.55})
	}
	if in.QuitAttempts > 0 {
		qa := min(in.QuitAttempts, 4)
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.quit_experience", LogOddsDelta: -0.08 * float64(qa)})
	}
	return factors
}

// ComputeRelapseOdds evaluates final monthly relapse probability and marginal driver deltas via ComputeLogOdds.
func ComputeRelapseOdds(kind string, monthsSober int, in RelapseFactorsInput) LogOddsResult {
	base := RelapseBaseHazard(kind, monthsSober)
	return ComputeLogOdds(base, buildRelapseFactors(in), 0.002, 0.85)
}

// ComputeCravingResistOdds couples H2 interactive craving trigger rate with conditional resistance success
// such that cravingTriggerProb * (1 - resistResult.FinalOdds) == ComputeRelapseOdds().FinalOdds when leanSupport is false.
func ComputeCravingResistOdds(kind string, monthsSober int, in RelapseFactorsInput, leanSupport bool) (cravingTriggerProb float64, resistResult LogOddsResult) {
	rel := ComputeRelapseOdds(kind, monthsSober, in)
	cravingTriggerProb = clampApt(rel.FinalOdds/0.55, 0.04, 0.95)
	pFail := clampApt(rel.FinalOdds/cravingTriggerProb, 0.05, 0.95)
	baseResist := 1.0 - pFail

	contribs := make([]LogOddsContribution, 0, len(rel.Factors)+1)
	for _, f := range rel.Factors {
		contribs = append(contribs, LogOddsContribution{
			LabelKey: f.LabelKey,
			Delta:    -f.Delta,
		})
	}
	finalResist := baseResist
	if leanSupport {
		boosted := ComputeLogOdds(baseResist, []LogOddsFactor{{
			LabelKey:     "modern.factor.support_network",
			LogOddsDelta: 0.65,
		}}, 0.05, 0.98)
		finalResist = boosted.FinalOdds
		if len(boosted.Factors) > 0 {
			contribs = append(contribs, boosted.Factors[0])
		}
	}
	return cravingTriggerProb, LogOddsResult{
		BaseRate:  baseResist,
		FinalOdds: finalResist,
		Factors:   contribs,
	}
}

// HabitToleranceStressAndWear computes monthly tolerance-adjusted stress relief/withdrawal,
// somatic health wear, reputation drag, and career efficiency penalty for one track.
func HabitToleranceStressAndWear(h HabitTrackState) (stressDelta, healthDelta, repDelta, effPenalty float64) {
	t := clampApt(float64(h.ExposureMonths)/24.0, 0, 1)
	switch h.Kind {
	case HabitSmoking:
		switch h.Stage {
		case HabitStageCasual:
			return -2.0 + 1.2*t, -0.35, 0, 0
		case HabitStageDependent:
			return -3.5 + 2.7*t, -0.75, 0, 0.03
		case HabitStageRemission:
			if h.WithdrawalLeft > 0 {
				return 4.0, 0, 0, 0
			}
		}
	case HabitAlcohol:
		switch h.Stage {
		case HabitStageCasual:
			return -3.5 + 2.5*t, -0.60, 0, 0.08
		case HabitStageDependent:
			return -5.0 + 4.0*t, -1.25, -1.0, 0.20
		case HabitStageRemission:
			if h.WithdrawalLeft > 0 {
				return 8.0, 0, 0, 0
			}
		}
	case HabitSubstance:
		switch h.Stage {
		case HabitStageCasual:
			return -5.0 + 7.0*t, -1.20, -0.5, 0.15
		case HabitStageDependent:
			return -7.0 + 9.0*t, -2.40, -2.0, 0.35
		case HabitStageRemission:
			if h.WithdrawalLeft > 0 {
				return 14.0, 0, 0, 0
			}
		}
	}
	return 0, 0, 0, 0
}

// HabitMonthlyCostUSD returns the base US monthly minor-unit expenditure for an active habit stage.
func HabitMonthlyCostUSD(kind, stage string) kernel.Amount {
	switch kind {
	case HabitSmoking:
		if stage == HabitStageDependent {
			return 24_500
		}
		if stage == HabitStageCasual {
			return 11_000
		}
	case HabitAlcohol:
		if stage == HabitStageDependent {
			return 49_500
		}
		if stage == HabitStageCasual {
			return 22_500
		}
	case HabitSubstance:
		if stage == HabitStageDependent {
			return 99_000
		}
		if stage == HabitStageCasual {
			return 36_000
		}
	}
	return 0
}

// HabitMortalityExtRiskMult computes the Makeham external mortality multiplier from dependent addictions.
func HabitMortalityExtRiskMult(hc *HealthComponent) float64 {
	if hc == nil {
		return 1.0
	}
	mult := 1.0
	if HasActiveHabitStage(hc, HabitAlcohol, HabitStageDependent) {
		mult *= 1.45
	}
	if HasActiveHabitStage(hc, HabitSubstance, HabitStageDependent) {
		mult *= 2.20
	}
	return clampApt(mult, 1.0, 2.60)
}

// HabitBioAgeMonthlyDelta returns monthly biological-age accumulation (active) or remission recovery.
func HabitBioAgeMonthlyDelta(h HabitTrackState, ageYears int) float64 {
	switch h.Stage {
	case HabitStageCasual:
		switch h.Kind {
		case HabitSmoking:
			return 0.10 / 12.0
		case HabitAlcohol:
			return 0.15 / 12.0
		case HabitSubstance:
			return 0.25 / 12.0
		}
	case HabitStageDependent:
		switch h.Kind {
		case HabitSmoking:
			return 0.28 / 12.0
		case HabitAlcohol:
			return 0.40 / 12.0
		case HabitSubstance:
			return 0.65 / 12.0
		}
	case HabitStageRemission:
		if h.MonthsSober <= 0 {
			return 0
		}
		switch {
		case ageYears <= 30:
			return -0.10 / 12.0
		case ageYears <= 40:
			return -0.075 / 12.0
		case ageYears <= 50:
			return -0.05 / 12.0
		default:
			return -0.02 / 12.0
		}
	}
	return 0
}
