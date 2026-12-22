package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2160EmpiricalBiologicalMilestonesMoments(t *testing.T) {
	t.Parallel()
	const N = 4000
	rng := kernel.NewRNG(21602001, 1)

	// 1. Menarche: HIC metro 2020s (~11.9-12.7y) < LMIC rural 2020s (~13.8-15.0y) < LMIC rural 1960s secular drift.
	var sumHIC, sumLMIC2020, sumLMIC1960 float64
	for i := 0; i < N; i++ {
		sumHIC += float64(modern.SampleMenarcheAgeMonths("USA", "north_america", 75_000, "metro", 2020, modern.FamilyClassAffluent, rng)) / 12.0
		sumLMIC2020 += float64(modern.SampleMenarcheAgeMonths("NGA", "sub_saharan_africa", 2_100, "rural", 2020, modern.FamilyClassWorkingClass, rng)) / 12.0
		sumLMIC1960 += float64(modern.SampleMenarcheAgeMonths("NGA", "sub_saharan_africa", 2_100, "rural", 1960, modern.FamilyClassExtremePoverty, rng)) / 12.0
	}
	meanHIC := sumHIC / N
	meanLMIC := sumLMIC2020 / N
	meanLMIC60 := sumLMIC1960 / N
	if meanHIC < 11.5 || meanHIC > 13.0 {
		t.Fatalf("HIC menarche mean = %.2fy, expected [11.5, 13.0]", meanHIC)
	}
	if meanLMIC < 13.4 || meanLMIC > 15.2 {
		t.Fatalf("LMIC rural 2020s menarche mean = %.2fy, expected [13.4, 15.2]", meanLMIC)
	}
	if meanLMIC60 <= meanLMIC+0.5 || meanLMIC-meanHIC < 1.0 {
		t.Fatalf("expected secular & HIC/LMIC menarche gradients: HIC2020=%.2f LMIC2020=%.2f LMIC1960=%.2f", meanHIC, meanLMIC, meanLMIC60)
	}

	// 2. Male voice breaking mean (~13.0-14.2y).
	var sumVoice float64
	for i := 0; i < N; i++ {
		sumVoice += float64(modern.SampleVoiceBreakAgeMonths("DEU", "europe", 52_000, "urban", 2020, modern.FamilyClassMiddleClass, rng)) / 12.0
	}
	meanVoice := sumVoice / N
	if meanVoice < 12.7 || meanVoice > 14.0 {
		t.Fatalf("male voice break mean = %.2fy, expected [12.7, 14.0]", meanVoice)
	}

	// 3. Menopause InterLACE calibration: HIC non-smoker (~50-51.8y) > LMIC (~46-48.5y), smoking shifts earlier.
	var sumMenoHIC, sumMenoSmoker, sumMenoLMIC float64
	for i := 0; i < N; i++ {
		sumMenoHIC += float64(modern.SampleMenopauseAgeMonths("JPN", "east_asia", 42_000, false, false, rng)) / 12.0
		sumMenoSmoker += float64(modern.SampleMenopauseAgeMonths("JPN", "east_asia", 42_000, true, false, rng)) / 12.0
		sumMenoLMIC += float64(modern.SampleMenopauseAgeMonths("IND", "south_asia", 2_600, false, true, rng)) / 12.0
	}
	mHIC := sumMenoHIC / N
	mSmk := sumMenoSmoker / N
	mLMIC := sumMenoLMIC / N
	if mHIC < 49.5 || mHIC > 52.5 {
		t.Fatalf("HIC menopause mean = %.2fy, expected [49.5, 52.5]", mHIC)
	}
	if mSmk >= mHIC-0.6 {
		t.Fatalf("expected smoker menopause (%.2f) significantly earlier than non-smoker (%.2f)", mSmk, mHIC)
	}
	if mLMIC >= mHIC-1.5 {
		t.Fatalf("expected LMIC underweight menopause (%.2f) significantly earlier than HIC (%.2f)", mLMIC, mHIC)
	}

	// 4. Individualized menopause smoothly gates CanConceive & FecundabilityFactorForPerson (no hard age-49 cliff!).
	partner := modern.PersonComponent{BiologicalSex: modern.BioSexMale, AgeYears: 45}
	latePC := modern.PersonComponent{BiologicalSex: modern.BioSexFemale, AgeYears: 49, MenopauseAgeMonths: 53 * 12}
	if ok, _ := modern.CanConceive(latePC, partner, true, true, 100); !ok || modern.FecundabilityFactorForPerson(latePC) <= 0 {
		t.Fatal("expected female with MenopauseAgeMonths=53y to retain positive fecundability at age 49")
	}
	earlyPC := modern.PersonComponent{BiologicalSex: modern.BioSexFemale, AgeYears: 42, MenopauseAgeMonths: 41 * 12, MenopauseOccurred: true}
	if ok, _ := modern.CanConceive(earlyPC, partner, true, true, 100); ok || modern.FecundabilityFactorForPerson(earlyPC) != 0 {
		t.Fatal("expected post-menopausal female (age 42, menopause 41) to have zero fecundability")
	}
	surgPC := modern.PersonComponent{BiologicalSex: modern.BioSexFemale, AgeYears: 36, MenopauseAgeMonths: 36 * 12, SurgicalMenopause: true, MenopauseOccurred: true}
	if ok, _ := modern.CanConceive(surgPC, partner, true, true, 100); ok {
		t.Fatal("expected surgical menopause to immediately disable conception")
	}
	multNoHRT := modern.EarlyMenopauseNCDMultiplier(surgPC)
	surgPC.HRTActive = true
	multWithHRT := modern.EarlyMenopauseNCDMultiplier(surgPC)
	if multNoHRT <= 1.10 || multWithHRT >= multNoHRT {
		t.Fatalf("expected early surgical menopause NCD mult > 1.10 (got %.3f) and attenuated by HRT (got %.3f)", multNoHRT, multWithHRT)
	}
}

func TestV2160MondenTwinningSpreadMZCorrelationAndPointBuy(t *testing.T) {
	t.Parallel()
	const N = 20_000
	rng := kernel.NewRNG(21603001, 2)

	// 1. Monden (2021) SSA (NGA) vs East Asia (JPN) twinning spread at maternal age 30.
	var ngaDZ, jpnDZ, ngaMZ, jpnMZ int
	for i := 0; i < N; i++ {
		c1, z1 := modern.SampleMultipleDelivery("NGA", "sub_saharan_africa", 30, false, rng)
		if c1 == 2 && z1 == modern.ZygosityDZ {
			ngaDZ++
		} else if c1 == 2 && z1 == modern.ZygosityMZ {
			ngaMZ++
		}
		c2, z2 := modern.SampleMultipleDelivery("JPN", "east_asia", 30, false, rng)
		if c2 == 2 && z2 == modern.ZygosityDZ {
			jpnDZ++
		} else if c2 == 2 && z2 == modern.ZygosityMZ {
			jpnMZ++
		}
	}
	ngaDZRate := float64(ngaDZ) / N * 1000.0
	jpnDZRate := float64(jpnDZ) / N * 1000.0
	if ngaDZRate < 14.0 || jpnDZRate > 9.0 || ngaDZRate < jpnDZRate*2.2 {
		t.Fatalf("expected Monden 2021 SSA vs East Asia DZ spread: NGA=%.2f/1k, JPN=%.2f/1k", ngaDZRate, jpnDZRate)
	}
	ngaMZRate := float64(ngaMZ) / N * 1000.0
	jpnMZRate := float64(jpnMZ) / N * 1000.0
	if math.Abs(ngaMZRate-jpnMZRate) > 3.5 || ngaMZRate < 2.0 || ngaMZRate > 6.5 {
		t.Fatalf("expected constant global MZ rate ~4/1k: NGA=%.2f/1k, JPN=%.2f/1k", ngaMZRate, jpnMZRate)
	}

	// 2. MZ correlation r ≈ 0.85 across 2,000 twin pairs.
	var sx, sy, sxx, syy, sxy float64
	const pairs = 2000
	for i := 0; i < pairs; i++ {
		base := modern.InnateAttributes{
			Intellect: 4 + rng.IntN(13),
			Physique:  10, Charisma: 10, Willpower: 10, Luck: 10,
		}
		twin := modern.CorrelatedMZInnate(base, rng)
		x, y := float64(base.Intellect), float64(twin.Intellect)
		sx += x
		sy += y
		sxx += x * x
		syy += y * y
		sxy += x * y
	}
	cov := sxy/pairs - (sx/pairs)*(sy/pairs)
	vx := sxx/pairs - (sx/pairs)*(sx/pairs)
	vy := syy/pairs - (sy/pairs)*(sy/pairs)
	r := cov / math.Sqrt(vx*vy)
	if r < 0.72 || r > 0.96 {
		t.Fatalf("expected MZ innate Pearson r ≈ 0.85 ([0.72..0.96]), got %.3f", r)
	}

	// 3. Point-Buy validation (5..16, sum <= 55).
	if !modern.ValidatePointBuyAttributes(modern.InnateAttributes{Intellect: 15, Physique: 10, Charisma: 10, Willpower: 10, Luck: 10}) {
		t.Fatal("expected 55-point balanced allocation to pass Point-Buy validation")
	}
	if modern.ValidatePointBuyAttributes(modern.InnateAttributes{Intellect: 16, Physique: 12, Charisma: 10, Willpower: 10, Luck: 10}) {
		t.Fatal("expected 58-point allocation to fail Point-Buy validation")
	}
	if modern.ValidatePointBuyAttributes(modern.InnateAttributes{Intellect: 18, Physique: 9, Charisma: 9, Willpower: 9, Luck: 9}) {
		t.Fatal("expected stat=18 (>16) to fail Point-Buy validation")
	}

	// 4. Exercise edge/helper branches in biology_v2160.go and multiples_v2160.go.
	_ = modern.SampleMenarcheAgeMonths("IND", "south_asia", 2_500, "urban", 2020, modern.FamilyClassWorkingClass, nil)
	_ = modern.SampleVoiceBreakAgeMonths("IND", "south_asia", 2_500, "rural", 1960, modern.FamilyClassExtremePoverty, nil)
	_ = modern.SampleVoiceBreakAgeMonths("NGA", "sub_saharan_africa", 2_100, "rural", 1960, modern.FamilyClassExtremePoverty, rng)
	_ = modern.SampleMenopauseAgeMonths("NGA", "sub_saharan_africa", 2_100, true, true, nil)
	_ = modern.SampleMenopauseAgeMonths("BRA", "latin_america", 9_000, false, false, rng)
	_ = modern.SampleMenopauseAgeMonths("POL", "europe", 20_000, false, false, rng)
	for _, age := range []int{25, 32, 37, 42, 47, 52, 60} {
		_ = modern.AnnualSurgicalMenopauseProb(age, "USA", 75_000)
		_ = modern.AnnualSurgicalMenopauseProb(age, "IND", 2_600)
		_ = modern.AnnualSurgicalMenopauseProb(age, "BRA", 10_000)
	}
	for _, pc := range []modern.PersonComponent{
		{BiologicalSex: modern.BioSexMale, AgeYears: 30},
		{BiologicalSex: modern.BioSexFemale, AgeYears: 25, MenopauseAgeMonths: 600},
		{BiologicalSex: modern.BioSexFemale, AgeYears: 38, MenopauseAgeMonths: 600},
		{BiologicalSex: modern.BioSexFemale, AgeYears: 45, MenopauseAgeMonths: 600},
		{BiologicalSex: modern.BioSexFemale, AgeYears: 52, MenopauseAgeMonths: 600},
		{BiologicalSex: modern.BioSexFemale, AgeYears: 39, MenopauseAgeMonths: 460, MenopauseOccurred: true},
		{BiologicalSex: modern.BioSexFemale, AgeYears: 43, MenopauseAgeMonths: 504, MenopauseOccurred: true},
		{BiologicalSex: modern.BioSexFemale, AgeYears: 51, MenopauseAgeMonths: 606, MenopauseOccurred: true},
	} {
		_ = modern.EffectiveMenopauseAgeMonths(pc)
		_ = modern.EarlyMenopauseNCDMultiplier(pc)
		_ = modern.MonthlyTTCConceptionProbForPerson(pc, 90, 15)
		_ = modern.MonthlyTTCConceptionProbForPerson(pc, 40, 85)
		_ = modern.MonthlyUnplannedConceptionProbForPerson(pc, modern.ContraceptionNone, 90, 15)
		_ = modern.MonthlyUnplannedConceptionProbForPerson(pc, modern.ContraceptionBarrierPill, 90, 15)
		_ = modern.MonthlyUnplannedConceptionProbForPerson(pc, modern.ContraceptionLARC, 40, 85)
	}
	for _, mAge := range []int{0, 18, 22, 27, 32, 37, 42} {
		_, _, _ = modern.MultipleBirthRates("USA", "north_america", mAge, false)
		_, _, _ = modern.MultipleBirthRates("BRA", "latin_america", mAge, true)
	}
	_, _ = modern.SampleMultipleDelivery("USA", "north_america", 35, true, nil)
	_, _ = modern.SampleMultipleDelivery("USA", "north_america", 35, true, rng)
	_ = modern.CorrelatedMZLatent(modern.LatentAptitudes{Analytical: 14, Verbal: 12, Aesthetic: 10, Kinesthetic: 9, Empathic: 13, Strategic: 11, Practical: 10}, rng)
	_ = modern.CorrelatedMZLatent(modern.LatentAptitudes{Analytical: 10}, nil)
	_ = modern.CorrelatedMZInnate(modern.InnateAttributes{Intellect: 10}, nil)
	for _, m := range []string{"", "single", "mz_twin", "dz_twin", "triplet", "invalid"} {
		_ = modern.NormalizeMultipleBirthMode(m)
	}
	for _, f := range []string{"", "two_parents", "single_parent", "orphan_kin", "orphan_foster", "invalid"} {
		_ = modern.NormalizeFamilyStructure(f)
	}
}
