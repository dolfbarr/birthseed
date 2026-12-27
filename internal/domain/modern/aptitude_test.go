package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestInnateAttributesSoftCapAndRates(t *testing.T) {
	t.Parallel()

	def := (modern.InnateAttributes{}).Normalized()
	if def != modern.DefaultInnateAttributes() {
		t.Fatalf("expected zero innate attributes to normalize to 10s, got %+v", def)
	}
	hi := (modern.InnateAttributes{Intellect: 99, Physique: 25, Charisma: 21, Willpower: 30, Luck: 50}).Normalized()
	if hi.Intellect != 20 || hi.Physique != 20 || hi.Charisma != 20 || hi.Willpower != 20 || hi.Luck != 20 {
		t.Fatalf("expected clamp at 20, got %+v", hi)
	}

	lowCap := modern.SoftCapFor(5)
	midCap := modern.SoftCapFor(10)
	highCap := modern.SoftCapFor(16)
	if lowCap != 46.0 || midCap != 62.0 || highCap <= 81.0 || modern.SoftCapFor(0) != 62.0 {
		t.Fatalf("unexpected soft caps: low=%.1f mid=%.1f high=%.1f", lowCap, midCap, highCap)
	}

	// Smooth diminishing returns above SoftCap with 0.08 floor.
	if m := modern.SoftCapGainMultiplier(40, 46); m != 1.0 {
		t.Fatalf("expected 1.0 below soft cap, got %f", m)
	}
	m10 := modern.SoftCapGainMultiplier(56, 46)
	m20 := modern.SoftCapGainMultiplier(66, 46)
	m60 := modern.SoftCapGainMultiplier(106, 46)
	if m10 != 0.5 || m20 >= m10 || m60 != 0.08 {
		t.Fatalf("unexpected diminishing curve: m10=%f m20=%f m60=%f", m10, m20, m60)
	}
	if g := modern.ApplySoftCapGain(56, 1.0, 1.0, 46); g != 0.5 {
		t.Fatalf("expected halved gain at +10 over cap, got %f", g)
	}
	if g := modern.ApplySoftCapGain(56, -2.0, 1.0, 46); g != -2.0 {
		t.Fatalf("expected negative delta passthrough, got %f", g)
	}

	// Verify positive & negative congenital modifiers across all rate helpers.
	gifted := modern.InnateAttributes{Intellect: 17, Physique: 17, Charisma: 17, Willpower: 17, Luck: 17}
	giftedCong := []string{modern.CongProdigy, modern.CongSportsTalent, modern.CongRobust, modern.CongCharming, modern.CongCalm, modern.CongLucky}
	quickCong := []string{modern.CongQuick}
	hard := modern.InnateAttributes{Intellect: 4, Physique: 4, Charisma: 4, Willpower: 4, Luck: 4}
	hardCong := []string{modern.CongSlowLearner, modern.CongFrail, modern.CongLame, modern.CongSociallyAwkward, modern.CongHighStrung, modern.CongUnlucky}

	if modern.EduRateMult(gifted, giftedCong) <= modern.EduRateMult(def, quickCong) || modern.EduRateMult(hard, hardCong) >= 0.85 {
		t.Fatalf("unexpected EduRateMult spread")
	}
	if modern.PhysRateMult(gifted, giftedCong) <= 1.3 || modern.PhysRateMult(hard, hardCong) != 0.60 {
		t.Fatalf("unexpected PhysRateMult spread")
	}
	if modern.SocialRateMult(gifted, giftedCong) <= 1.3 || modern.SocialRateMult(hard, hardCong) != 0.65 {
		t.Fatalf("unexpected SocialRateMult spread")
	}
	if modern.StressGainMult(gifted, giftedCong) >= 0.8 || modern.StressGainMult(hard, hardCong) <= 1.25 {
		t.Fatalf("unexpected StressGainMult spread")
	}
	if modern.StressRecoverMult(gifted, giftedCong) <= 1.25 || modern.StressRecoverMult(hard, hardCong) >= 0.85 {
		t.Fatalf("unexpected StressRecoverMult spread")
	}
	if modern.HealthWearMult(gifted, giftedCong) >= 0.8 || modern.HealthWearMult(hard, hardCong) <= 1.25 {
		t.Fatalf("unexpected HealthWearMult spread")
	}
	if modern.PersonalBandwidthCap(gifted, giftedCong) <= 108 || modern.PersonalBandwidthCap(hard, hardCong) != 86 {
		if modern.PersonalBandwidthCap(modern.InnateAttributes{Willpower: 1}, []string{modern.CongLame}) != 80 {
			t.Fatal("expected lower bandwidth clamp at 80")
		}
		if modern.PersonalBandwidthCap(modern.InnateAttributes{Willpower: 20}, nil) != 115 {
			t.Fatal("expected upper bandwidth clamp at 115")
		}
	}
	if modern.LuckOddsBias(gifted, giftedCong) <= 0.08 || modern.LuckOddsBias(hard, hardCong) >= -0.08 {
		t.Fatalf("unexpected LuckOddsBias spread")
	}
	if modern.CharismaOddsBias(gifted, giftedCong) <= 0.06 || modern.CharismaOddsBias(hard, hardCong) >= -0.06 {
		t.Fatalf("unexpected CharismaOddsBias spread")
	}
	if modern.OverCapOddsPenalty(50, 62) != 0 || modern.OverCapOddsPenalty(80, 62) >= -0.05 || modern.OverCapOddsPenalty(120, 40) != -0.18 {
		t.Fatalf("unexpected OverCapOddsPenalty")
	}
	if modern.OverCapExtraMonths(50, 62) != 0 || modern.OverCapExtraMonths(74, 62) != 1 || modern.OverCapExtraMonths(90, 62) != 2 {
		t.Fatalf("unexpected OverCapExtraMonths")
	}
	if !modern.IsEarlyVisibleCongenital(modern.CongLame) || modern.IsEarlyVisibleCongenital(modern.CongLucky) {
		t.Fatal("unexpected early visibility flags")
	}
}

func TestOpposingPersonalityTraitsAndTraitStress(t *testing.T) {
	t.Parallel()

	pairs := [][2]string{
		{"ambitious", "content"},
		{"risk_taker", "cautious"},
		{"diligent", "relaxed"},
		{"curious", "practical"},
		{"empathetic", "calculating"},
		{"gregarious", "introverted"},
	}
	for _, p := range pairs {
		if modern.OpposingTrait(p[0]) != p[1] || modern.OpposingTrait(p[1]) != p[0] {
			t.Fatalf("broken opposing pair: %v", p)
		}
	}
	if modern.OpposingTrait("unknown_trait") != "" {
		t.Fatal("expected empty opposite for unknown trait")
	}

	traits := modern.AddPersonalityTrait(nil, "", 0)
	traits = modern.AddPersonalityTrait(traits, "ambitious", 0)
	traits = modern.AddPersonalityTrait(traits, "content", 4) // replaces ambitious
	if modern.HasTrait(traits, "ambitious") || !modern.HasTrait(traits, "content") {
		t.Fatalf("expected content to replace ambitious, got %v", traits)
	}
	traits = modern.AddPersonalityTrait(traits, "curious", 2)
	traits = modern.AddPersonalityTrait(traits, "diligent", 2) // blocked by maxTraits=2
	if len(traits) != 2 {
		t.Fatalf("expected cap at 2 traits, got %v", traits)
	}

	// Trait-aligned stress: affinity relieves (-4), conflict adds (+6), clamped [-8, +12].
	if d := modern.TraitStressDelta([]string{"ambitious", "risk_taker"}, []string{"ambitious", "risk_taker"}, nil); d != -8.0 {
		t.Fatalf("expected -8 affinity relief, got %f", d)
	}
	if d := modern.TraitStressDelta([]string{"ambitious", "risk_taker"}, nil, []string{"ambitious", "risk_taker", "ambitious"}); d != 12.0 {
		t.Fatalf("expected +12 conflict clamp, got %f", d)
	}
	// Stressful choices (base > 0, e.g. intensive exam prep) must stay positive even with max affinity traits.
	if eff := modern.EffectiveChoiceStressDelta(12.0, []string{"diligent", "ambitious"}, []string{"diligent", "ambitious"}, nil); eff < 5.0 {
		t.Fatalf("expected stressful exam cram to remain >= +5 stress with affinity, got %f", eff)
	}
	if eff := modern.EffectiveChoiceStressDelta(4.0, []string{"cautious", "content"}, []string{"cautious", "content"}, nil); eff < 2.0 {
		t.Fatalf("expected balanced exam prep to remain >= +2 stress with affinity, got %f", eff)
	}
	if eff := modern.EffectiveChoiceStressDelta(12.0, []string{"relaxed"}, []string{"diligent"}, []string{"relaxed"}); eff != 18.0 {
		t.Fatalf("expected conflict to raise exam cram stress to +18, got %f", eff)
	}
}

func TestDynamicEarnedTraitsEvaluationAndOddsBias(t *testing.T) {
	t.Parallel()

	// All 5 positive earned traits.
	pos := modern.EvaluateEarnedTraits(modern.EarnedTraitInput{
		AgeYears:       30,
		Education:      78,
		Health:         90,
		Stress:         20,
		Reputation:     40,
		DegreesCount:   2,
		CareerRung:     3,
		TenureMonths:   36,
		Employed:       true,
		LivingFriends:  6,
		HasInvestments: true,
		NetWorthUSD:    5_000_000,
		Focus:          kernel.FocusGrindCareer,
		SchoolStatus:   modern.SchoolStatusCompleted,
	})
	for _, want := range []string{modern.EarnedScholar, modern.EarnedAthletic, modern.EarnedSociable, modern.EarnedDisciplined, modern.EarnedInvestor} {
		if !modern.HasTrait(pos, want) {
			t.Fatalf("expected positive earned trait %q in %v", want, pos)
		}
		if modern.IsNegativeEarnedTrait(want) {
			t.Fatalf("expected %q to be positive", want)
		}
	}

	// All 5 negative earned traits.
	neg := modern.EvaluateEarnedTraits(modern.EarnedTraitInput{
		AgeYears:       26,
		Education:      15,
		Health:         40,
		Stress:         75,
		Reputation:     -10,
		DegreesCount:   0,
		Employed:       false,
		ChronicBurnout: true,
		LivingFriends:  1,
		HasInvestments: false,
		NetWorthUSD:    100_000,
		Focus:          kernel.FocusRecover,
		SchoolStatus:   modern.SchoolStatusNotEnrolled,
	})
	for _, want := range []string{modern.EarnedUneducated, modern.EarnedUnhealthy, modern.EarnedReclusive, modern.EarnedLazy, modern.EarnedAnxious} {
		if !modern.HasTrait(neg, want) {
			t.Fatalf("expected negative earned trait %q in %v", want, neg)
		}
		if !modern.IsNegativeEarnedTrait(want) {
			t.Fatalf("expected %q to be negative", want)
		}
	}

	// Transparent odds bias across job, education, business, and empty/unknown domains.
	if modern.EarnedTraitOddsBias(nil, "job") != 0 || modern.EarnedTraitOddsBias(pos, "unknown") != 0 {
		t.Fatal("expected zero bias for empty traits or unknown domain")
	}
	for _, dom := range []string{"job", "education", "business"} {
		if pb := modern.EarnedTraitOddsBias(pos, dom); pb <= 0 {
			t.Fatalf("expected positive earned odds bias for %s, got %.3f", dom, pb)
		}
		if nb := modern.EarnedTraitOddsBias(neg, dom); nb >= 0 {
			t.Fatalf("expected negative earned odds bias for %s, got %.3f", dom, nb)
		}
	}
}

func TestSampleBirthAptitudeDistributionAndDeterminism(t *testing.T) {
	t.Parallel()

	r1 := kernel.NewRNG(4242, 1)
	r2 := kernel.NewRNG(4242, 1)
	p1 := modern.SampleBirthAptitude(r1)
	p2 := modern.SampleBirthAptitude(r2)
	if p1.Innate != p2.Innate || len(p1.CongenitalTraits) != len(p2.CongenitalTraits) {
		t.Fatalf("non-deterministic birth aptitude roll: %+v vs %+v", p1, p2)
	}

	rng := kernel.NewRNG(9001, 1)
	const n = 2000
	var sumInt, sumPhy, sumCha, sumWil, sumLck float64
	seenCong := make(map[string]int)
	for range n {
		res := modern.SampleBirthAptitude(rng)
		a := res.Innate
		if a.Intellect < 1 || a.Intellect > 20 || a.Physique < 1 || a.Physique > 20 ||
			a.Charisma < 1 || a.Charisma > 20 || a.Willpower < 1 || a.Willpower > 20 || a.Luck < 1 || a.Luck > 20 {
			t.Fatalf("birth attribute out of [1,20]: %+v", a)
		}
		if len(res.CongenitalTraits) > 2 {
			t.Fatalf("expected at most 2 congenital traits, got %v", res.CongenitalTraits)
		}
		for _, tr := range res.CongenitalTraits {
			seenCong[tr]++
		}
		for _, vis := range res.RevealedCongenital {
			if !modern.IsEarlyVisibleCongenital(vis) {
				t.Fatalf("latent trait %q leaked into early visible slice", vis)
			}
		}
		sumInt += float64(a.Intellect)
		sumPhy += float64(a.Physique)
		sumCha += float64(a.Charisma)
		sumWil += float64(a.Willpower)
		sumLck += float64(a.Luck)
	}
	for name, mean := range map[string]float64{
		"INT": sumInt / n, "PHY": sumPhy / n, "CHA": sumCha / n, "WIL": sumWil / n, "LCK": sumLck / n,
	} {
		if mean < 9.2 || mean > 10.8 {
			t.Errorf("expected zero-mean birth attribute %s near 10.0, got %.2f", name, mean)
		}
	}
	for _, want := range []string{modern.CongSportsTalent, modern.CongLame, modern.CongCharming, modern.CongLucky, modern.CongUnlucky, modern.CongProdigy} {
		if seenCong[want] == 0 {
			t.Errorf("expected congenital trait %q to appear in %d draws", want, n)
		}
	}
}

func TestInheritBirthAptitudeMeanReversionAndHereditaryTraits(t *testing.T) {
	t.Parallel()

	rng := kernel.NewRNG(5150, 1)
	highParent := modern.InnateAttributes{Intellect: 19, Physique: 18, Charisma: 17, Willpower: 16, Luck: 18}
	parentCong := []string{modern.CongProdigy, modern.CongSportsTalent}

	var sumInt float64
	inheritedProdigy := 0
	const trials = 500
	for range trials {
		ch := modern.InheritBirthAptitude(rng, highParent, highParent, parentCong, parentCong)
		sumInt += float64(ch.Innate.Intellect)
		if modern.HasTrait(ch.CongenitalTraits, modern.CongProdigy) {
			inheritedProdigy++
		}
	}
	meanInt := sumInt / trials
	// 0.75*19 + 0.25*10 = 16.75 -> strictly regresses below 19 while staying well above 10!
	if meanInt < 15.5 || meanInt > 18.0 {
		t.Fatalf("expected mean-reverting inherited INT near 16.75, got %.2f", meanInt)
	}
	if inheritedProdigy < 240 || inheritedProdigy > 410 {
		t.Fatalf("expected ~65%% dual-parent Prodigy inheritance (325/500), got %d", inheritedProdigy)
	}
}
