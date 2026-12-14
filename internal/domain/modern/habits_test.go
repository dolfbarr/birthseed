package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
)

func TestHabitRelapseCurveAndCravingCouplingInvariant(t *testing.T) {
	t.Parallel()

	// Month 0 base rates match Spec 3.2 anchors (smoking 0.62, alcohol 0.56, substance 0.70).
	if got := modern.RelapseBaseHazard(modern.HabitSmoking, 0); math.Abs(got-0.62) > 1e-6 {
		t.Fatalf("smoking m0 hazard = %f, want 0.62", got)
	}
	if got := modern.RelapseBaseHazard(modern.HabitAlcohol, 0); math.Abs(got-0.56) > 1e-6 {
		t.Fatalf("alcohol m0 hazard = %f, want 0.56", got)
	}
	if got := modern.RelapseBaseHazard(modern.HabitSubstance, 0); math.Abs(got-0.70) > 1e-6 {
		t.Fatalf("substance m0 hazard = %f, want 0.70", got)
	}
	// Late asymptote decay monotonic across m=0..12.
	for _, kind := range modern.CanonicalHabitKinds {
		prev := 1.0
		for m := 0; m <= 12; m++ {
			cur := modern.RelapseBaseHazard(kind, m)
			if cur >= prev {
				t.Fatalf("%s month %d hazard %f did not strictly decay below %f", kind, m, cur, prev)
			}
			prev = cur
		}
	}

	// Verify cravingTriggerProb * (1 - resistResult.FinalOdds) == ComputeRelapseOdds().FinalOdds across profiles.
	profiles := []modern.RelapseFactorsInput{
		{Willpower: 10, Stress: 45},
		{Willpower: 18, Stress: 20, TherapyActive: true, RehabBoostActive: true, MedAssistedActive: true, SupportiveContacts: 3, EarnedTraits: []string{modern.EarnedDisciplined}},
		{Willpower: 4, Stress: 90, BadCompanyLevel: 2, EarnedTraits: []string{modern.EarnedAnxious}, CongenitalTraits: []string{modern.CongHighStrung}},
	}
	for _, kind := range modern.CanonicalHabitKinds {
		for _, m := range []int{0, 2, 12} {
			for idx, prof := range profiles {
				rel := modern.ComputeRelapseOdds(kind, m, prof)
				trig, res := modern.ComputeCravingResistOdds(kind, m, prof, false)
				prod := trig * (1.0 - res.FinalOdds)
				if math.Abs(prod-rel.FinalOdds) > 1e-9 {
					t.Fatalf("%s m=%d prof=%d: coupling broken: trig(%.6f)*(1-resist(%.6f))=%.9f != relapse(%.9f)",
						kind, m, idx, trig, res.FinalOdds, prod, rel.FinalOdds)
				}
				_, boostRes := modern.ComputeCravingResistOdds(kind, m, prof, true)
				if boostRes.FinalOdds < res.FinalOdds {
					t.Fatalf("expected lean_support to strictly assist or keep ceiling, got %.4f < %.4f", boostRes.FinalOdds, res.FinalOdds)
				}
			}
		}
	}
}

func TestHabitHelpersCostsBioAgeTraitsAndDeathCauses(t *testing.T) {
	t.Parallel()

	hc := &modern.HealthComponent{}
	hc.Habits = modern.UpsertHabit(hc.Habits, modern.HabitTrackState{Kind: modern.HabitSubstance, Stage: modern.HabitStageDependent, ExposureMonths: 30})
	hc.Habits = modern.UpsertHabit(hc.Habits, modern.HabitTrackState{Kind: modern.HabitSmoking, Stage: modern.HabitStageCasual, ExposureMonths: 6})
	hc.Habits = modern.UpsertHabit(hc.Habits, modern.HabitTrackState{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent, ExposureMonths: 24})

	// Canonical order: smoking -> alcohol -> substance.
	if hc.Habits[0].Kind != modern.HabitSmoking || hc.Habits[1].Kind != modern.HabitAlcohol || hc.Habits[2].Kind != modern.HabitSubstance {
		t.Fatalf("expected canonical habit order, got %+v", hc.Habits)
	}
	if got := modern.CountDependentHabits(hc); got != 2 {
		t.Fatalf("CountDependentHabits = %d, want 2", got)
	}
	if !modern.HasActiveHabitStage(hc, modern.HabitAlcohol, modern.HabitStageDependent) {
		t.Fatal("expected HasActiveHabitStage(alcohol, dependent) == true")
	}
	if mult := modern.HabitMortalityExtRiskMult(hc); mult < 2.5 || mult > 2.6 {
		t.Fatalf("HabitMortalityExtRiskMult = %f, want clamped near 2.60", mult)
	}
	if cost := modern.HabitMonthlyCostUSD(modern.HabitSubstance, modern.HabitStageDependent); cost != 99_000 {
		t.Fatalf("dependent substance cost = %d, want 99000", cost)
	}
	if cause := modern.PickDeathCauseKey(32, 80, 40, false, hc); cause != modern.DeathCauseSubstanceOverdose {
		t.Fatalf("substance dependent death cause = %q, want %q", cause, modern.DeathCauseSubstanceOverdose)
	}
	hcAlc := &modern.HealthComponent{
		Habits: []modern.HabitTrackState{{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent}},
	}
	if cause := modern.PickDeathCauseKey(48, 80, 40, false, hcAlc); cause != modern.DeathCauseLiverFailure {
		t.Fatalf("alcohol dependent death cause = %q, want %q", cause, modern.DeathCauseLiverFailure)
	}
	// PT-017: natural late-life mortality (>= lifeExp-6) without acute overdose must not be mislabeled as substance_overdose.
	if cause := modern.PickDeathCauseKey(79, 81.4, 25, false, hc); cause != modern.DeathCauseOldAge {
		t.Fatalf("elderly dependent death cause = %q, want %q", cause, modern.DeathCauseOldAge)
	}
	if sid := modern.CravingStoryletForHabit(modern.HabitAlcohol); sid != modern.StoryletHabitCravingAlcohol {
		t.Fatalf("CravingStoryletForHabit = %q", sid)
	}
	if k, ok := modern.HabitKindFromCravingStorylet(modern.StoryletHabitCravingSubstance); !ok || k != modern.HabitSubstance {
		t.Fatalf("HabitKindFromCravingStorylet failed: %q %v", k, ok)
	}

	// Tolerance + withdrawal + bio-age checks.
	s0, h0, _, eff0 := modern.HabitToleranceStressAndWear(modern.HabitTrackState{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent, ExposureMonths: 0})
	s24, _, _, _ := modern.HabitToleranceStressAndWear(modern.HabitTrackState{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent, ExposureMonths: 24})
	_ = s24
	if s0 >= 0 || h0 >= 0 || eff0 != 0.20 {
		t.Fatalf("unexpected m0 alcohol dependent wear: s=%f h=%f eff=%f", s0, h0, eff0)
	}
	wS, _, _, _ := modern.HabitToleranceStressAndWear(modern.HabitTrackState{Kind: modern.HabitSubstance, Stage: modern.HabitStageRemission, WithdrawalLeft: 2})
	if wS != 14.0 {
		t.Fatalf("expected +14.0 substance withdrawal stress, got %f", wS)
	}
	if dActive := modern.HabitBioAgeMonthlyDelta(hc.Habits[2], 25); dActive <= 0 {
		t.Fatalf("expected positive bio-age accumulation for dependent substance, got %f", dActive)
	}
	if dSober := modern.HabitBioAgeMonthlyDelta(modern.HabitTrackState{Kind: modern.HabitSmoking, Stage: modern.HabitStageRemission, MonthsSober: 3}, 28); dSober >= 0 {
		t.Fatalf("expected negative bio-age recovery in remission under 30, got %f", dSober)
	}

	// EarnedReckless and EarnedAddicted rules + clearing on recovery/clean employment.
	traits := modern.EvaluateEarnedTraits(modern.EarnedTraitInput{
		AgeYears:              16,
		Education:             40,
		Health:                75,
		Stress:                45,
		TruancyScore:          55,
		BadCompanyLevel:       2,
		DelinquencyCount:      2,
		ActiveDependentHabits: 1,
	})
	for _, want := range []string{modern.EarnedUneducated, modern.EarnedUnhealthy, modern.EarnedAnxious, modern.EarnedAddicted, modern.EarnedReckless} {
		if !modern.HasTrait(traits, want) {
			t.Fatalf("expected %q in evaluated earned traits %v", want, traits)
		}
		if !modern.IsNegativeEarnedTrait(want) {
			t.Fatalf("expected IsNegativeEarnedTrait(%q) == true", want)
		}
	}
	if bias := modern.EarnedTraitOddsBias(traits, "job"); bias >= 0 {
		t.Fatalf("expected negative job odds bias with reckless+addicted, got %f", bias)
	}
	reformed := modern.EvaluateEarnedTraits(modern.EarnedTraitInput{
		AgeYears:              22,
		Education:             65,
		Health:                88,
		Stress:                25,
		Employed:              true,
		TenureMonths:          24,
		CleanEmploymentMonths: 24,
		DelinquencyCount:      2,
	})
	if modern.HasTrait(reformed, modern.EarnedReckless) || modern.HasTrait(reformed, modern.EarnedAddicted) {
		t.Fatalf("expected reform/sobriety to clear reckless & addicted, got %v", reformed)
	}

	// WS2: HabitSubstance must yield stressDelta >= 0 and non-positive health/rep across all stages & exposures.
	for _, stage := range []string{modern.HabitStageCasual, modern.HabitStageDependent, modern.HabitStageRemission} {
		for _, exp := range []int{0, 6, 12, 24, 60} {
			s, h, r, eff := modern.HabitToleranceStressAndWear(modern.HabitTrackState{
				Kind:           modern.HabitSubstance,
				Stage:          stage,
				ExposureMonths: exp,
				WithdrawalLeft: 2,
			})
			if s < 0 || h > 0 || r > 0 || eff < 0 {
				t.Fatalf("WS2 violated on HabitSubstance stage=%s exp=%d: s=%.2f h=%.2f r=%.2f eff=%.2f", stage, exp, s, h, r, eff)
			}
		}
	}
}
