package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2190ClinicalMedicineFormulas(t *testing.T) {
	t.Parallel()

	if len(modern.AllSymptomKinds()) != 5 {
		t.Fatalf("expected 5 symptom kinds, got %d", len(modern.AllSymptomKinds()))
	}
	// Acute MI survival scales by healthcare tier & emergency PCI.
	sHop := modern.AcuteMISurvivalProb(modern.HealthRegimeHOP, 62, false)
	sUtfPCI := modern.AcuteMISurvivalProb(modern.HealthRegimeUTF, 62, true)
	if sUtfPCI <= sHop || sUtfPCI > 0.96 || sHop < 0.25 {
		t.Fatalf("unexpected MI survival curve: hop=%.3f utfPCI=%.3f", sHop, sUtfPCI)
	}
	crUn := &modern.CardiacRehabState{EventsCount: 1}
	crTx := &modern.CardiacRehabState{EventsCount: 1, StentPlaced: true, SecondaryMedsActive: true, Active: true}
	if modern.CardiacRecurrenceMult(nil) != 1.0 || modern.CardiacRecurrenceMult(crTx) >= modern.CardiacRecurrenceMult(crUn) {
		t.Fatal("expected stent + secondary meds + rehab to reduce MI recurrence")
	}

	// Endometriosis, PCOS & Sickle Cell.
	if modern.SickleCellBirthPrevalence("sub_saharan_africa", "NGA") <= modern.SickleCellBirthPrevalence("europe", "DEU") {
		t.Fatal("expected higher heritage-calibrated sickle cell prevalence in NGA vs DEU")
	}
	hc := &modern.HealthComponent{
		Chronics: []modern.ChronicCondition{
			{Kind: modern.ChronicEndometriosis, Stage: "uncontrolled"},
			{Kind: modern.ChronicPCOS, Stage: "managed"},
			{Kind: modern.ChronicSickleCell, Stage: "uncontrolled"},
		},
	}
	if modern.EndoPCOSFertilityMult(hc) >= 0.60 || modern.EndoPCOSBandwidthPenalty(hc) < 6 {
		t.Fatal("expected endometriosis/PCOS fertility & bandwidth impact")
	}
	if pCris := modern.SickleCellCrisisMonthlyProb(hc, modern.HealthRegimeHOP); pCris <= 0.03 {
		t.Fatalf("expected elevated sickle cell crisis prob in HOP, got %.4f", pCris)
	}

	// Cancer screening age/sex gating & oncology stages.
	scrF := modern.EligibleCancerScreenings(52, modern.BioSexFemale, true)
	scrM := modern.EligibleCancerScreenings(55, modern.BioSexMale, false)
	if len(scrF) != 4 || len(scrM) != 2 {
		t.Fatalf("unexpected screening sets: F=%v M=%v", scrF, scrM)
	}
	onc1 := &modern.OncologyState{Active: true, Stage: modern.OncologyStage1, MonthsInTreatment: 4}
	onc4 := &modern.OncologyState{Active: true, Stage: modern.OncologyStage4, MonthsInTreatment: 4}
	if modern.OncologyMonthlyMortalityMult(onc4) <= modern.OncologyMonthlyMortalityMult(onc1) {
		t.Fatal("expected Stage 4 mortality mult > Stage 1")
	}
	if modern.OncologyMonthlyRemissionProb(onc1, modern.HealthRegimeUTF) <= modern.OncologyMonthlyRemissionProb(onc4, modern.HealthRegimeHOP) {
		t.Fatal("expected higher remission odds for Stage 1 UTF vs Stage 4 HOP")
	}
	oncRem := &modern.OncologyState{InRemission: true, RemissionMonths: 12, RelapseRisk: 0.01}
	if modern.OncologyRelapseMonthlyProb(oncRem) <= 0 || modern.OncologyRelapseMonthlyProb(&modern.OncologyState{InRemission: true, RemissionMonths: 60}) != 0 {
		t.Fatal("expected positive relapse risk within 5y and 0 after 60m")
	}

	// Organ donation, transplants, palliative care, routine dental/sleep/diet.
	if !modern.CountryOrganOptOut("ESP") || modern.CountryOrganOptOut("USA") {
		t.Fatal("expected ESP opt-out and USA opt-in")
	}
	if modern.EffectiveOrganDonorStatus("", "ESP") != modern.OrganDonorOptOut || modern.EffectiveOrganDonorStatus("", "USA") != modern.OrganDonorUnset {
		t.Fatal("unexpected effective organ donor status")
	}
	of := &modern.OrganFailureState{Organ: modern.OrganKindKidney, OnWaitlist: true, WaitlistMonths: 18}
	if modern.TransplantMatchMonthlyProb(of, true, true) <= modern.TransplantMatchMonthlyProb(of, false, false) {
		t.Fatal("expected opt-out + living kin donor to increase transplant match odds")
	}
	hc.Oncology = onc4
	if !modern.IsTerminalPrognosis(hc, 50, 55) {
		t.Fatal("expected Stage 4 active oncology to qualify for terminal prognosis")
	}
	rhBad := &modern.RoutineHealthHabits{SleepQuality: 40, DietQuality: 35, DentalNeglectMonths: 36}
	rhGood := &modern.RoutineHealthHabits{SleepQuality: 88, DietQuality: 86, DentalNeglectMonths: 6}
	if modern.SleepDietNCDRiskMult(rhBad) <= modern.SleepDietNCDRiskMult(rhGood) {
		t.Fatal("expected poor sleep/diet to raise NCD risk multiplier")
	}
	if modern.DentalEmergencyMonthlyProb(rhBad) <= modern.DentalEmergencyMonthlyProb(rhGood) {
		t.Fatal("expected dental neglect to increase dental emergency hazard")
	}
}

func TestV2190DisabilityNeurodivergenceSignLangAndHikikomori(t *testing.T) {
	t.Parallel()

	if len(modern.AllDisabilityStudioPresets()) < 10 {
		t.Fatal("expected >= 10 studio disability presets")
	}
	if modern.DownSyndromeBirthProb(44) <= modern.DownSyndromeBirthProb(24) {
		t.Fatal("expected maternal-age-calibrated Down Syndrome curve")
	}
	rng := kernel.NewRNG(42, 1)
	dpAuto := modern.BuildDisabilityProfileFromPreset(modern.DisabilityPresetAutism, 30, modern.HealthRegimeUTF, rng)
	ups := modern.ComputeNeurodivergenceUpsides(dpAuto)
	if !dpAuto.Autism || ups.AnalyticalSystemsBonus < 3.0 {
		t.Fatalf("expected positive-capability +3..+4 autism upside, got %+v", ups)
	}
	dpMobility := modern.BuildDisabilityProfileFromPreset(modern.DisabilityPresetCPSpastic, 30, modern.HealthRegimeUTF, rng)
	fRaw := modern.DisabilityEffectiveBandwidthFriction(dpMobility, modern.ItemAggregateEffects{})
	fGear := modern.DisabilityEffectiveBandwidthFriction(dpMobility, modern.ItemAggregateEffects{HasAssistiveMobility: true})
	if fGear >= fRaw {
		t.Fatalf("expected assistive mobility gear to offset BW friction: raw=%d gear=%d", fRaw, fGear)
	}
	if modern.AssistiveDeviceOOPMultiplier(modern.HealthRegimeUTF, false) >= modern.AssistiveDeviceOOPMultiplier(modern.HealthRegimeHOP, false) {
		t.Fatal("expected universal healthcare to subsidize assistive gear more than HOP")
	}
	if !modern.IsSignLanguage(modern.LangASL) || !modern.IsSignLanguage(modern.LangRSL) || modern.PreferredSignLanguageForISO("RUS") != modern.LangRSL {
		t.Fatal("unexpected regional sign language mapping")
	}
	if modern.HikikomoriOnsetHazard("JPN", 26, 14, 80, true, true) <= modern.HikikomoriOnsetHazard("BRA", 26, 14, 80, true, true) {
		t.Fatal("expected elevated KR/JP hikikomori empirical baseline")
	}
	// Mobility-impaired para-athlete gate allows pro pathway via para-sports skill.
	hcPara := &modern.HobbiesComponent{Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyWheelchairBasketball, Domain: modern.HobbyDomainSports, Skill: 82}}}
	if ok, why := modern.MeetsHobbyCareerGate("pro_athlete_rookie", 21, 50, 12, false, true, 0, hcPara); !ok {
		t.Fatalf("expected para-athlete pathway open for mobility-impaired actor, got %s", why)
	}
}

func TestV2190JusticeMigrationAndFirstPrinciples(t *testing.T) {
	t.Parallel()

	// Day-fines, upper-wealth guard, wrongful conviction, deportation, institutions.
	if !modern.UsesIncomeIndexedDayFines("FIN") || modern.UsesIncomeIndexedDayFines("USA") {
		t.Fatal("expected FIN day-fines and USA flat fines")
	}
	df := modern.ComputeDayFineLocal("FIN", 1_200_000, 30, 50_000)
	if df != 600_000 {
		t.Fatalf("expected income-indexed day-fine 600000, got %d", df)
	}
	if !modern.IsBlockedByUpperWealthGuard(modern.OffenseStreetRobbery, 2_000_000_000) || modern.IsBlockedByUpperWealthGuard(modern.OffenseStreetRobbery, 100_000) {
		t.Fatal("unexpected upper-wealth street crime guard")
	}
	if modern.WrongfulConvictionMonthlyHazard(25, true, true) <= modern.WrongfulConvictionMonthlyHazard(90, false, false) {
		t.Fatal("expected wrongful conviction hazard inversely scaled by RuleOfLaw")
	}
	if dep, ban := modern.ShouldTriggerCriminalDeportation(modern.PersonComponent{}, "IND", "USA", modern.OffenseClassFelViolent, 24); !dep || ban != 10 {
		t.Fatalf("expected non-citizen violent felony deportation + 10y ban, got dep=%v ban=%d", dep, ban)
	}
	insts := modern.SeedCityInstitutions("us_nyc", "USA", 1.1, 0.25, 82)
	instsNext := modern.TickCityInstitutions(insts, 1.4, 0.15, 88)
	if len(instsNext) != 3 || instsNext[0].Quality <= insts[0].Quality {
		t.Fatal("expected 3 local institutions drifting upward with higher edu funding")
	}

	// US EB-2/EB-3 backlog vs EB-1 bypass, guest-worker, regularization, PRK defection.
	if modern.USEmploymentPRWaitYears("IND", "eb2", false, false, false) <= modern.USEmploymentPRWaitYears("IND", "eb1", true, false, false) {
		t.Fatal("expected IND EB-2 wait >> EB-1 bypass")
	}
	if !modern.GuestWorkerProfileForISO("ARE").IsKafala || !modern.GuestWorkerProfileForISO("CAN").Eligible {
		t.Fatal("unexpected guest-worker profiles")
	}
	if ok, path, _ := modern.RegularizationEligibility(40, false, true, "ESP"); !ok || path != "long_term_amnesty" {
		t.Fatalf("expected ESP 36m+ arraigo regularization, got ok=%v path=%s", ok, path)
	}
	if modern.PRKDefectionSuccessOdds(2, 14, 14, 12, true) <= modern.PRKDefectionSuccessOdds(0, 8, 8, 8, false) {
		t.Fatal("expected higher stage-2 PRK defection odds with broker funds")
	}

	// First-principles: Vaupel Frailty, SEIR conservation, Mincer, Phillips COLA, Cognitive Learning, Granovetter, SIR, NPC Autonomy.
	rng := kernel.NewRNG(99, 1)
	z := modern.SampleGammaFrailty(rng)
	if z < 0.40 || z > 2.25 {
		t.Fatalf("Vaupel frailty Z out of bounds: %.3f", z)
	}
	seir := modern.SeedCitySEIRWave("respiratory_flu", 2.1)
	for i := 0; i < 12; i++ {
		seir = modern.StepCitySEIRMonthlyRK2(seir)
		sum := seir.S + seir.E + seir.I + seir.R
		if math.Abs(sum-1.0) > 1e-6 || seir.S < 0 || seir.E < 0 || seir.I < 0 || seir.R < 0 {
			t.Fatalf("SEIR conservation violated at month %d: %+v (sum=%.8f)", i, seir, sum)
		}
	}
	if seir.PeakI <= 0.01 {
		t.Fatalf("expected SEIR epidemic wave peak > 1%%, got %.4f", seir.PeakI)
	}
	if modern.MincerEarningsMultiplier(18, 0) <= modern.MincerEarningsMultiplier(1, 0) || modern.MincerEarningsMultiplier(18, 0.25) >= modern.MincerEarningsMultiplier(18, 0) {
		t.Fatal("expected concave Mincer curve with TechWave obsolescence drag")
	}
	if modern.PhillipsCurveCOLAPassThrough(0.03, 0.05, 80, true, false) <= modern.PhillipsCurveCOLAPassThrough(0.08, 0.05, 80, false, false) {
		t.Fatal("expected Phillips COLA higher in tight unionized market")
	}
	if modern.CognitiveLearningEfficiency(95, 140, 100, 50) >= 0.65 || modern.CognitiveLearningEfficiency(35, 80, 100, 80) <= 0.90 {
		t.Fatal("expected cognitive learning efficiency to penalize 95-stress/140%-BW exploit")
	}
	if modern.GranovetterJobReferralLift(45, false) != modern.GranovetterWeakTieReferralLift {
		t.Fatal("expected 2.2x Granovetter cross-firm weak-tie lift")
	}
	if modern.ComputeActuarialTermLifePremium(10_000_000, 0.002, true, false) <= modern.ComputeActuarialTermLifePremium(10_000_000, 0.0002, false, false) {
		t.Fatal("expected actuarial term-life premium to scale with live mortality hazard")
	}
	if modern.NPCMarriageHazard(29, 80) <= modern.NPCMarriageHazard(65, 80) || modern.NPCBirthHazard(28, 0, true) <= modern.NPCBirthHazard(42, 2, true) {
		t.Fatal("expected demographic NPC autonomy curves")
	}
	if modern.ParetoDisasterConditionDrop(4.0, 40, 0.40) <= modern.ParetoDisasterConditionDrop(1.2, 95, 0.85) {
		t.Fatal("expected continuous Pareto disaster damage coupled to property condition")
	}

	// Additional branch coverage for v2.19.0 helpers.
	for _, preset := range modern.AllDisabilityStudioPresets() {
		_ = modern.NormalizeDisabilityPreset(preset)
		_ = modern.BuildDisabilityProfileFromPreset(preset, 32, modern.HealthRegimeMEP, rng)
	}
	_ = modern.NormalizeDisabilityPreset("unknown_preset")
	_ = modern.BuildDisabilityProfileFromPreset(modern.DisabilityPresetRandom, 38, modern.HealthRegimeHOP, rng)
	for _, dp := range []*modern.DisabilityProfile{
		nil,
		{VisionTier: modern.VisionTierBlind, HearingTier: modern.HearingTierDeaf, MobilityGMFCS: 4, Autism: true, ADHD: true, Dyslexia: true, MaskingBurnout: 60},
		{VisionTier: modern.VisionTierLowVision, HearingTier: modern.HearingTierHardOfHearing, AccommodationsGranted: true},
	} {
		_ = dp.HasAnyCondition()
		_ = modern.ComputeNeurodivergenceUpsides(dp)
		_ = modern.DisabilityEffectiveBandwidthFriction(dp, modern.ItemAggregateEffects{})
		_ = modern.DisabilityEffectiveBandwidthFriction(dp, modern.ItemAggregateEffects{HasAssistiveMobility: true, HasAssistiveVision: true, HasAssistiveHearing: true, HasAssistiveAAC: true})
	}
	for _, plan := range []string{modern.SpecialNeedsEarlyIntervention, modern.SpecialNeedsIEPAdvocacy, modern.SpecialNeedsRespiteCare, modern.SpecialNeedsGuardianshipTrust, ""} {
		_ = modern.SpecialNeedsCareMonthlyUSD(plan)
	}
	for _, iso := range []string{"GBR", "RUS", "DEU", "JPN", "KOR", "FRA", "IND", "USA"} {
		_ = modern.PreferredSignLanguageForISO(iso)
		_ = modern.GuestWorkerProfileForISO(iso)
	}
	for _, sec := range []string{"defense", "healthcare", "education", "hospitality", "construction", "tech"} {
		_ = modern.WorkplaceHarassmentVariantForSector(sec, sec)
	}
	_ = modern.IsAssistiveItemDef(kernel.ItemDef{GrantedTags: []string{modern.TagAssistiveAAC}})
	_ = modern.IsAssistiveItemDef(kernel.ItemDef{GrantedTags: []string{"other"}})
	_ = modern.SEIRMorbidityMult(&seir)
	_ = modern.SEIRConsumerDemandShock(&seir)
	_ = modern.SEIRRemoteWorkBoost(&seir)
	_ = modern.StepAllostaticLoad(30, 85, 50, 2, true)
	_ = modern.StepAllostaticLoad(50, 30, 80, 0, false)
	_ = modern.AllostaticMortalityMult(45)
	_ = modern.ComputeMonthlyRecoveryHazard("severe", "private", 80, 62, 30, 2)
	_ = modern.ComputeMonthlyRecoveryHazard("moderate", "public", 50, 40, 10, 1)
	_ = modern.SmoothWeibullMHRemissionHazard(true, true, 50, 20, 6)
	_ = modern.SmoothCompaRatioMeritRaise(82, 1.10)
	_ = modern.AthleticRosterCutHazard(true, 30, 50, 55)
	_ = modern.AthleticRosterCutHazard(false, 36, 40, 60)
	_ = modern.DunbarSilenceDecay(12, 0.25)
	_ = modern.DunbarSilenceDecay(0, 0.25)
	_, _ = modern.StepSecretSIR(80, 4, 70, rng)
	_ = modern.NPCPromotionHazard(34, 2, 14)
	_ = modern.ComputeIrregularCrossingOdds(65, 13, 14)
	_, _, _ = modern.RegularizationEligibility(30, true, true, "USA")
	_, _, _ = modern.RegularizationEligibility(10, false, false, "USA")
	_, _ = modern.ShouldTriggerCriminalDeportation(modern.PersonComponent{}, "IND", "USA", modern.OffenseClassFelProperty, 12)
	_, _ = modern.ShouldTriggerCriminalDeportation(modern.PersonComponent{}, "IND", "USA", modern.OffenseClassMisdemeanor, 14)
	_ = modern.DeportationHardshipAppealOdds(60, true, 75)
	_ = modern.ExonerationAppealOdds(60, true, 24)
	_ = modern.StatutoryExonerationCompUSD(12, 55_000)
	_, _ = modern.FindCityInstitution(modern.CityComponent{Institutions: insts}, "hospital")
	_, _ = modern.FindCityInstitution(modern.CityComponent{Institutions: insts}, "missing")
	_ = modern.EffectiveFrailtyZ(modern.PersonComponent{FrailtyZ: 0})
	_ = modern.EffectiveFrailtyZ(modern.PersonComponent{FrailtyZ: 1.4})
	_ = modern.HasMobilityLimitationForPerson(modern.PersonComponent{Disability: &modern.DisabilityProfile{MobilityGMFCS: 3}}, nil)
	_ = modern.HasMobilityLimitationForPerson(modern.PersonComponent{}, &modern.HealthComponent{AcquiredMobilityImpaired: true})
	var nilRH *modern.RoutineHealthHabits
	_ = nilRH.EffectiveSleepQuality()
	_ = nilRH.EffectiveDietQuality()
	for _, reg := range []string{modern.HealthRegimeUTF, modern.HealthRegimeMEP, modern.HealthRegimeHOP} {
		_ = modern.HealthcareTierScore(reg)
		_ = modern.CountryEarlyDiagnosisProb(reg)
		_ = modern.AssistiveDeviceOOPMultiplier(reg, true)
		_ = modern.AssistiveDeviceOOPMultiplier(reg, false)
	}
	for _, tc := range [][2]string{{"sub_saharan_africa", "KEN"}, {"mena", "IND"}, {"europe", "USA"}, {"sub_saharan_africa", "ZZZ"}, {"mena", "ZZZ"}, {"europe", "ZZZ"}} {
		_ = modern.SickleCellBirthPrevalence(tc[0], tc[1])
	}
	for _, st := range []string{modern.OncologyStage1, modern.OncologyStage2, modern.OncologyStage3, modern.OncologyStage4, "other"} {
		o := &modern.OncologyState{Active: true, Stage: st, MonthsInTreatment: 4}
		_ = modern.OncologyMonthlyMortalityMult(o)
		_ = modern.OncologyMonthlyRemissionProb(o, modern.HealthRegimeUTF)
	}
	_ = modern.IsTerminalPrognosis(&modern.HealthComponent{Palliative: &modern.PalliativeCareState{TerminalPrognosis: true}}, 80, 40)
	_ = modern.IsTerminalPrognosis(&modern.HealthComponent{OrganFailure: &modern.OrganFailureState{}}, 80, 40)
	_ = modern.IsTerminalPrognosis(&modern.HealthComponent{}, 18, 75)
	_ = modern.IsTerminalPrognosis(nil, 10, 80)
	_ = modern.GranovetterJobReferralLift(45, true)
	_ = modern.GranovetterJobReferralLift(80, false)
	_ = modern.GranovetterJobReferralLift(10, false)
	_ = modern.NPCMarriageHazard(15, 50)
	_ = modern.NPCBirthHazard(15, 0, true)
	_ = modern.NPCPromotionHazard(18, 5, 10)
	_ = modern.ComputeDayFineLocal("USA", 500_000, 30, 50_000)
	_ = modern.ComputeDayFineLocal("FIN", 10_000, 1, 50_000)
	_ = modern.StatutoryExonerationCompUSD(0, 20_000)
	_ = modern.USEmploymentPRWaitYears("CHN", "eb3", false, false, false)
	_ = modern.USEmploymentPRWaitYears("CHN", "eb2", false, false, false)
	_ = modern.USEmploymentPRWaitYears("IND", "eb3", false, false, false)
	_ = modern.USEmploymentPRWaitYears("FRA", "eb2", false, false, true)
	_ = modern.PRKDefectionSuccessOdds(1, 10, 10, 10, false)
	_ = modern.ComputeActuarialTermLifePremium(0, 0.001, false, false)
	_ = modern.ComputeActuarialTermLifePremium(10_000, 0.00001, true, true)
	_ = modern.SampleGammaFrailty(nil)
	_ = modern.SampleParetoDisasterIntensity(0.5, nil)
	_ = modern.SampleParetoDisasterIntensity(2.4, rng)
	_ = modern.StepCitySEIRMonthlyRK2(modern.SEIRState{Active: false})
	_ = modern.StepCitySEIRMonthlyRK2(modern.SEIRState{Active: true})
	_ = modern.SeedCitySEIRWave("flu", 0.5)
	_ = modern.SEIRMorbidityMult(nil)
	_ = modern.SEIRConsumerDemandShock(nil)
	_ = modern.SEIRRemoteWorkBoost(nil)
	_ = modern.CognitiveLearningEfficiency(50, 80, 0, 0)
	_ = modern.PhillipsCurveCOLAPassThrough(0.05, 0, 70, false, true)
	_ = modern.SmoothCompaRatioMeritRaise(70, 0)
	_ = modern.EndoPCOSFertilityMult(nil)
	_ = modern.EndoPCOSBandwidthPenalty(nil)
	_ = modern.SickleCellCrisisMonthlyProb(nil, modern.HealthRegimeUTF)
	_ = modern.SickleCellCrisisMonthlyProb(&modern.HealthComponent{}, modern.HealthRegimeUTF)
	_ = modern.TransplantMatchMonthlyProb(nil, false, false)
	_ = modern.DentalEmergencyMonthlyProb(nil)
	_ = modern.DownSyndromeBirthProb(10)
	_ = modern.DownSyndromeBirthProb(55)
	_ = modern.BuildDisabilityProfileFromPreset(modern.DisabilityPresetRandom, 30, modern.HealthRegimeUTF, nil)
	_ = modern.HikikomoriOnsetHazard("USA", 15, 2, 50, false, false)
	_ = modern.HikikomoriOnsetHazard("USA", 25, 10, 50, false, false)
}
