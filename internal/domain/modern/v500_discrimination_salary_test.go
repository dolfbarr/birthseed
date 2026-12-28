package modern_test

import (
	"math"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV500SeedInitialBankingTierCanonicalStrata(t *testing.T) {
	t.Parallel()

	marginalized := []string{
		modern.StratumINDSC,
		modern.StratumINDST,
		modern.StratumNPLDalit,
		modern.StratumBRAPreta,
		modern.StratumBRAIndigena,
		modern.StratumBRAQuilombola,
		modern.StratumZAFBlackAfrican,
		"muslim_minority",
		"indigenous",
		modern.DiasporaRoma,
		"poor",
		"scheduled_marginalized",
	}

	countFormal := func(stratum string) int {
		rng := kernel.NewRNG(5001, 1)
		n := 0
		for range 1000 {
			if modern.SeedInitialBankingTier(rng, 0.70, 0.25, modern.SettlementUrban, stratum, true) == modern.BankingTierFormalBank {
				n++
			}
		}
		return n
	}

	baseline := countFormal(modern.StratumINDGeneral)
	elite := countFormal("elite")
	if elite <= baseline {
		t.Fatalf("expected elite formal banking count (%d) > baseline (%d)", elite, baseline)
	}
	for _, s := range marginalized {
		got := countFormal(s)
		if got >= baseline {
			t.Fatalf("expected marginalized stratum %q formal banking count (%d) < baseline (%d)", s, got, baseline)
		}
	}
}

func TestV500CivilKindDiscriminationAndTribunalOdds(t *testing.T) {
	t.Parallel()

	if len(modern.AllCivilLawsuitKinds()) != 5 {
		t.Fatalf("legacy AllCivilLawsuitKinds() must preserve 5 kinds for backward compat")
	}
	kindsV5 := modern.AllCivilLawsuitKindsV5()
	if len(kindsV5) != 6 || !slices.Contains(kindsV5, modern.CivilKindDiscrimination) {
		t.Fatalf("expected 6 kinds including %q, got %v", modern.CivilKindDiscrimination, kindsV5)
	}
	if !modern.IsValidCivilLawsuitKind(modern.CivilKindDiscrimination) {
		t.Fatal("expected CivilKindDiscrimination to be valid")
	}

	baseClaim := modern.CivilLawsuitBaseClaimUSD(modern.CivilKindDiscrimination, 60_000, 0)
	if baseClaim != 2_800_000 {
		t.Fatalf("expected $28,000 (2800000 cents) base claim at $60k GDP/cap, got %d", baseClaim)
	}
	lowClaim := modern.CivilLawsuitBaseClaimUSD(modern.CivilKindDiscrimination, 5_000, 0)
	if lowClaim >= baseClaim || lowClaim < 250_000 {
		t.Fatalf("expected GDP-scaled claim below base and >= floor, got %d vs %d", lowClaim, baseClaim)
	}

	pLowEPL := modern.ComputeCivilWinOdds(modern.CivilKindDiscrimination, modern.CivilRolePlaintiff, 0.40, 0, false, false, 0)
	pHighEPL := modern.ComputeCivilWinOdds(modern.CivilKindDiscrimination, modern.CivilRolePlaintiff, 1.80, 2, true, true, 50)
	dOdds := modern.ComputeCivilWinOdds(modern.CivilKindDiscrimination, modern.CivilRoleDefendant, 1.0, 0, false, false, 0)
	if pHighEPL <= pLowEPL || dOdds < 0.20 || dOdds > 0.88 {
		t.Fatalf("unexpected civil win odds: pLow=%.3f pHigh=%.3f def=%.3f", pLowEPL, pHighEPL, dOdds)
	}

	weakTribunal := modern.ComputeDiscriminationClaimWinOdds(20, 30, 0, false, false)
	strongTribunal := modern.ComputeDiscriminationClaimWinOdds(90, 95, 4, true, true)
	if weakTribunal < 0.15 || strongTribunal > 0.90 || strongTribunal <= weakTribunal {
		t.Fatalf("unexpected tribunal win odds: weak=%.3f strong=%.3f", weakTribunal, strongTribunal)
	}
}

func TestV500GenderInstitutions186CoverageAndBenchmarks(t *testing.T) {
	t.Parallel()

	genderISOs := modern.AllGenderInstitutionISO3s()
	heirshipISOs := modern.AllForcedHeirshipISO3s()
	if len(genderISOs) != 186 {
		t.Fatalf("expected 186 mapped countries in gender institution matrix, got %d", len(genderISOs))
	}
	if !slices.Equal(genderISOs, heirshipISOs) {
		t.Fatalf("gender institution 186 ISO3 roster diverges from canonical world roster")
	}

	for _, iso := range genderISOs {
		p := modern.GenderInstitutionProfileForISO3(iso, 2026)
		if p.ISO3 != iso || p.Cluster == "" {
			t.Fatalf("invalid metadata for %s: %+v", iso, p)
		}
		if p.WBLScore < 0 || p.WBLScore > 100 || p.SIGIScore < 0 || p.SIGIScore > 100 ||
			p.GIIScore < 0 || p.GIIScore > 1 || p.GenderWageGapPct < 0 || p.GenderWageGapPct > 60 {
			t.Fatalf("out-of-bounds gender profile for %s: %+v", iso, p)
		}
		mean := (p.WBLMobility + p.WBLWorkplace + p.WBLPay + p.WBLMarriage +
			p.WBLParenthood + p.WBLEntrepreneurship + p.WBLAssets + p.WBLPension) / 8.0
		if math.Abs(p.WBLScore-mean) > 1e-9 {
			t.Fatalf("%s WBLScore %.4f != 8-indicator mean %.4f", iso, p.WBLScore, mean)
		}
	}

	// Country empirical benchmarks & historical era transitions.
	afg2026 := modern.GenderInstitutionProfileForISO3("AFG", 2026)
	afg2010 := modern.GenderInstitutionProfileForISO3("AFG", 2010)
	afg1998 := modern.GenderInstitutionProfileForISO3("AFG", 1998)
	afg1985 := modern.GenderInstitutionProfileForISO3("AFG", 1985)
	if afg2026.FemaleEduBanLevel != modern.FemaleEduBanSecondaryPlus || !afg2026.MaleGuardianshipRequired || !afg2026.PublicDressLaw || !afg2026.FaraidActive {
		t.Fatalf("unexpected AFG 2026 profile: %+v", afg2026)
	}
	if afg2010.FemaleEduBanLevel != modern.FemaleEduBanNone || afg1998.FemaleEduBanLevel != modern.FemaleEduBanSecondaryPlus || afg1985.FemaleEduBanLevel != modern.FemaleEduBanNone {
		t.Fatalf("unexpected AFG historical regime profiles: 2010=%+v 1998=%+v 1985=%+v", afg2010, afg1998, afg1985)
	}

	irn2026 := modern.GenderInstitutionProfileForISO3("IRN", 2026)
	irn1975 := modern.GenderInstitutionProfileForISO3("IRN", 1975)
	if !irn2026.PublicDressLaw || !irn2026.MaleGuardianshipRequired || irn1975.PublicDressLaw {
		t.Fatalf("unexpected IRN regime transition: 2026=%+v 1975=%+v", irn2026, irn1975)
	}

	sau2026 := modern.GenderInstitutionProfileForISO3("SAU", 2026)
	sau2010 := modern.GenderInstitutionProfileForISO3("SAU", 2010)
	sau1990 := modern.GenderInstitutionProfileForISO3("SAU", 1990)
	if sau2026.WBLScore <= sau2010.WBLScore || sau2010.WBLScore <= sau1990.WBLScore || sau2026.PublicDressLaw || !sau2010.PublicDressLaw {
		t.Fatalf("unexpected SAU historical trajectory: 2026=%.1f 2010=%.1f 1990=%.1f", sau2026.WBLScore, sau2010.WBLScore, sau1990.WBLScore)
	}

	kor := modern.GenderInstitutionProfileForISO3("KOR", 2026)
	jpn := modern.GenderInstitutionProfileForISO3("JPN", 2026)
	usa := modern.GenderInstitutionProfileForISO3("USA", 2026)
	nor := modern.GenderInstitutionProfileForISO3("NOR", 2026)
	isl := modern.GenderInstitutionProfileForISO3("ISL", 2026)
	if !(kor.GenderWageGapPct > jpn.GenderWageGapPct && jpn.GenderWageGapPct > usa.GenderWageGapPct && usa.GenderWageGapPct > nor.GenderWageGapPct) {
		t.Fatalf("expected OECD wage gap ordering KOR > JPN > USA > NOR, got %.1f %.1f %.1f %.1f",
			kor.GenderWageGapPct, jpn.GenderWageGapPct, usa.GenderWageGapPct, nor.GenderWageGapPct)
	}
	if isl.WBLScore < 99.0 || nor.WBLScore < 95.0 {
		t.Fatalf("expected Nordic WBL parity near 100: ISL=%.1f NOR=%.1f", isl.WBLScore, nor.WBLScore)
	}

	// Historical era progression for standard sovereigns + CHE pre-1971 suffrage + unknown ISO fallback.
	usa1960 := modern.GenderInstitutionProfileForISO3("USA", 1960)
	usa1980 := modern.GenderInstitutionProfileForISO3("USA", 1980)
	usa2000 := modern.GenderInstitutionProfileForISO3("USA", 2000)
	usaDefault := modern.GenderInstitutionProfileForISO3("USA", 0)
	if !(usa1960.WBLScore < usa1980.WBLScore && usa1980.WBLScore < usa2000.WBLScore && usa2000.WBLScore < usaDefault.WBLScore) {
		t.Fatalf("expected monotonic historical WBL progression in USA: 1960=%.1f 1980=%.1f 2000=%.1f 2026=%.1f",
			usa1960.WBLScore, usa1980.WBLScore, usa2000.WBLScore, usaDefault.WBLScore)
	}
	che1965 := modern.GenderInstitutionProfileForISO3("CHE", 1965)
	che1975 := modern.GenderInstitutionProfileForISO3("CHE", 1975)
	if che1965.WBLScore >= che1975.WBLScore {
		t.Fatalf("expected CHE pre-1971 WBL (%.1f) < post-1971 (%.1f)", che1965.WBLScore, che1975.WBLScore)
	}
	if fallback := modern.GenderInstitutionProfileForISO3("ZZZ", 1950); fallback.WBLScore <= 0 {
		t.Fatalf("expected valid fallback profile for unknown ISO3, got %+v", fallback)
	}
}

func TestV500FaraidFamilyPoolSharesExactAndProperty(t *testing.T) {
	t.Parallel()

	if m, f := modern.FaraidFamilyPoolShares(0, 0); m != 0 || f != 0 {
		t.Fatalf("expected (0,0) for no heirs, got (%v,%v)", m, f)
	}
	if m, f := modern.FaraidFamilyPoolShares(-2, -1); m != 0 || f != 0 {
		t.Fatalf("expected (0,0) for negative counts, got (%v,%v)", m, f)
	}
	if m, f := modern.FaraidFamilyPoolShares(2, 0); math.Abs(m-0.5) > 1e-12 || f != 0 {
		t.Fatalf("expected (0.5, 0) for 2 sons, got (%v,%v)", m, f)
	}
	if m, f := modern.FaraidFamilyPoolShares(0, 3); m != 0 || math.Abs(f-1.0/3.0) > 1e-12 {
		t.Fatalf("expected (0, 1/3) for 3 daughters, got (%v,%v)", m, f)
	}

	rapid.Check(t, func(rt *rapid.T) {
		male := rapid.IntRange(-2, 50).Draw(rt, "maleHeirs")
		female := rapid.IntRange(-2, 50).Draw(rt, "femaleHeirs")
		ms, fs := modern.FaraidFamilyPoolShares(male, female)
		mEff := max(male, 0)
		fEff := max(female, 0)
		if mEff == 0 && fEff == 0 {
			if ms != 0 || fs != 0 {
				rt.Fatalf("expected zero shares for zero heirs, got (%v,%v)", ms, fs)
			}
			return
		}
		total := float64(mEff)*ms + float64(fEff)*fs
		if math.Abs(total-1.0) > 1e-12 {
			rt.Fatalf("Faraid pool conservation violated for M=%d F=%d: total=%.15f", mEff, fEff, total)
		}
		if mEff > 0 && fEff > 0 && math.Abs(ms-2.0*fs) > 1e-12 {
			rt.Fatalf("Faraid 2:1 ratio violated for M=%d F=%d: m=%v f=%v", mEff, fEff, ms, fs)
		}
	})
}

func TestV500StructuralDiscriminationSixAxesAndCounterLevers(t *testing.T) {
	t.Parallel()

	// 1. Statutory hard gates (AFG edu ban, IRN guardianship).
	afgWoman := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "AFG", EraYear: 2026, AgeYears: 20, BiologicalSex: modern.BioSexFemale,
		IsEthnicMajority: true, ReligionMatchesMajority: true,
	})
	if afgWoman.BlockedReasonCode != modern.ErrCodeFemaleEduBanned {
		t.Fatalf("expected %q for AFG female, got %q", modern.ErrCodeFemaleEduBanned, afgWoman.BlockedReasonCode)
	}
	irnWoman := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "IRN", EraYear: 2026, AgeYears: 28, BiologicalSex: modern.BioSexFemale,
		IsEthnicMajority: true, ReligionMatchesMajority: true,
	})
	if irnWoman.BlockedReasonCode != modern.ErrCodeGuardianshipRequired {
		t.Fatalf("expected %q for IRN female, got %q", modern.ErrCodeGuardianshipRequired, irnWoman.BlockedReasonCode)
	}

	// 2. Sexism wage gap + motherhood penalty + orientation law + union damper.
	korMomNoUnion := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "KOR", EraYear: 2026, RuleOfLaw: 82, AgeYears: 34, CareerRung: 4,
		BiologicalSex: modern.BioSexFemale, HasChildUnder6: true,
		IsEthnicMajority: true, ReligionMatchesMajority: true,
	})
	korMomUnion := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "KOR", EraYear: 2026, RuleOfLaw: 82, AgeYears: 34, CareerRung: 4,
		BiologicalSex: modern.BioSexFemale, HasChildUnder6: true, InUnion: true,
		IsEthnicMajority: true, ReligionMatchesMajority: true,
	})
	norWoman := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "NOR", EraYear: 2026, RuleOfLaw: 95, AgeYears: 34, CareerRung: 4,
		BiologicalSex: modern.BioSexFemale, HasChildUnder6: true,
		IsEthnicMajority: true, ReligionMatchesMajority: true,
	})
	if korMomUnion.WageMult <= korMomNoUnion.WageMult {
		t.Fatalf("expected union damper to improve wage mult: union=%.4f vs noUnion=%.4f", korMomUnion.WageMult, korMomNoUnion.WageMult)
	}
	if norWoman.WageMult <= korMomNoUnion.WageMult {
		t.Fatalf("expected NOR wage mult (%.4f) > KOR (%.4f)", norWoman.WageMult, korMomNoUnion.WageMult)
	}

	// Gender/orientation minority in low-acceptance state.
	irnMinority := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "IRN", EraYear: 2026, AgeYears: 30, BiologicalSex: modern.BioSexMale,
		GenderIdentity: modern.GenderNonBinary, RomanticOrientation: modern.OrientHomo,
		IsEthnicMajority: true, ReligionMatchesMajority: true,
	})
	if irnMinority.PolicingStopMult <= 1.0 || irnMinority.HiringLogOdds >= 0 {
		t.Fatalf("expected elevated institutional friction for gender/orientation minority in IRN: %+v", irnMinority)
	}

	// 3. Ageism thresholds: 45+, 50+, 55+, 60+, 70+.
	prime := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "USA", EraYear: 2026, RuleOfLaw: 80, SectorID: "tech", AgeYears: 32,
		BiologicalSex: modern.BioSexMale, IsEthnicMajority: true, ReligionMatchesMajority: true,
	})
	age52 := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "USA", EraYear: 2026, RuleOfLaw: 80, SectorID: "tech", AgeYears: 52,
		BiologicalSex: modern.BioSexMale, IsEthnicMajority: true, ReligionMatchesMajority: true,
	})
	age74 := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "USA", EraYear: 2026, RuleOfLaw: 80, SectorID: "tech", AgeYears: 74,
		BiologicalSex: modern.BioSexMale, IsEthnicMajority: true, ReligionMatchesMajority: true,
	})
	if !(prime.HiringLogOdds > age52.HiringLogOdds && age52.HiringLogOdds > age74.HiringLogOdds) {
		t.Fatalf("expected monotonic ageism hiring decay: 32=%.3f 52=%.3f 74=%.3f", prime.HiringLogOdds, age52.HiringLogOdds, age74.HiringLogOdds)
	}
	if age52.LayoffLogOdds <= prime.LayoffLogOdds || age74.PromotionLogOdds >= age52.PromotionLogOdds ||
		age74.HousingCreditLogOdds >= age52.HousingCreditLogOdds || age74.MedicalRationingLogOdds <= 0 {
		t.Fatalf("expected 50+/55+/60+/70+ ageism channels active: age52=%+v age74=%+v", age52, age74)
	}

	// 4. Racism/Caste/Foreigner + CEFR < C1 accent bias + MNC/Cosmopolitanism attenuation.
	ruralForeignB1 := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "DEU", EraYear: 2026, RuleOfLaw: 85, CityCosmopolitanism: 0.10, FirmIsMNC: false,
		AgeYears: 30, BiologicalSex: modern.BioSexMale, IsEthnicMajority: false,
		SocialStratum: modern.StratumINDSC, IsForeignCitizen: true, LanguageFluencyCEFR: "B1",
		ReligionMatchesMajority: false,
	})
	hubMNCForeignC2 := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "DEU", EraYear: 2026, RuleOfLaw: 85, CityCosmopolitanism: 0.95, FirmIsMNC: true,
		AgeYears: 30, BiologicalSex: modern.BioSexMale, IsEthnicMajority: false,
		SocialStratum: modern.StratumINDSC, IsForeignCitizen: true, LanguageFluencyCEFR: "C2",
		ReligionMatchesMajority: false,
	})
	if hubMNCForeignC2.HiringLogOdds <= ruralForeignB1.HiringLogOdds ||
		hubMNCForeignC2.PolicingStopMult >= ruralForeignB1.PolicingStopMult {
		t.Fatalf("expected MNC + cosmopolitanism + C2 fluency to attenuate bias: ruralB1=%+v hubMNCC2=%+v", ruralForeignB1, hubMNCForeignC2)
	}
	// Verify all CEFR levels parse cleanly (including unspecified fluency on foreign citizen).
	for _, cefr := range []string{"", "A1", "A2", "B1", "B2", "C1", "C2"} {
		_ = modern.EvaluateStructuralBias(modern.BiasContextInput{
			ISO3: "USA", EraYear: 1960, IsForeignCitizen: true, LanguageFluencyCEFR: cefr,
			BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		})
	}

	// 5. Classism on elite rung >= 3 vs rung 2 and affluent network cap.
	poorRung4 := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "USA", EraYear: 2026, IncomeGini: 0.48, CareerRung: 4, AgeYears: 35,
		BiologicalSex: modern.BioSexMale, IsEthnicMajority: true, ReligionMatchesMajority: true,
		ParentWealthTier: modern.FamilyClassExtremePoverty,
	})
	poorRung2 := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "USA", EraYear: 2026, IncomeGini: 0.48, CareerRung: 2, AgeYears: 35,
		BiologicalSex: modern.BioSexMale, IsEthnicMajority: true, ReligionMatchesMajority: true,
		ParentWealthTier: modern.FamilyClassWorkingClass,
	})
	affluentRung4 := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "USA", EraYear: 2026, IncomeGini: 0.48, CareerRung: 4, AgeYears: 35,
		BiologicalSex: modern.BioSexMale, IsEthnicMajority: true, ReligionMatchesMajority: true,
		ParentWealthTier: modern.FamilyClassUltraWealthy,
	})
	if poorRung4.HiringLogOdds >= poorRung2.HiringLogOdds || affluentRung4.HiringLogOdds > modern.MaxMajorityPositiveLogOdds {
		t.Fatalf("unexpected classism elite-gate/cap behavior: poorR4=%.3f poorR2=%.3f affR4=%.3f",
			poorRung4.HiringLogOdds, poorRung2.HiringLogOdds, affluentRung4.HiringLogOdds)
	}

	// 6. Ableism 75%+ mitigation with accommodation under high RuleOfLaw.
	ableNoAcc := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "NOR", EraYear: 2026, RuleOfLaw: 90, AgeYears: 35,
		BiologicalSex: modern.BioSexMale, IsEthnicMajority: true, ReligionMatchesMajority: true,
		DisabilitySeverity: 0.80, HasAccommodation: false,
	})
	ableWithAcc := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "NOR", EraYear: 2026, RuleOfLaw: 90, AgeYears: 35,
		BiologicalSex: modern.BioSexMale, IsEthnicMajority: true, ReligionMatchesMajority: true,
		DisabilitySeverity: 0.80, HasAccommodation: true,
	})
	ableLowRoL := modern.EvaluateStructuralBias(modern.BiasContextInput{
		ISO3: "NOR", EraYear: 2026, RuleOfLaw: 30, AgeYears: 35,
		BiologicalSex: modern.BioSexMale, IsEthnicMajority: true, ReligionMatchesMajority: true,
		DisabilitySeverity: 0.80, HasAccommodation: true,
	})
	ableFactor := func(out modern.BiasFrictionOutput) float64 {
		for _, f := range out.Factors {
			if f.Axis == modern.BiasAxisAbleism {
				return math.Abs(f.Delta)
			}
		}
		return 0
	}
	if raw, mit := ableFactor(ableNoAcc), ableFactor(ableWithAcc); raw <= 0 || mit > raw*0.26 {
		t.Fatalf("expected >=75%% ableism mitigation under high RuleOfLaw: raw=%.4f mit=%.4f", raw, mit)
	}
	if ableFactor(ableLowRoL) <= ableFactor(ableWithAcc) {
		t.Fatalf("expected stronger accommodation mitigation at RoL 90 vs RoL 30")
	}

	// 7. Classroom & LeaveOutFrightening safe framing preserves statistical factors verbatim.
	stdIn := modern.BiasContextInput{
		ISO3: "IND", EraYear: 2026, RuleOfLaw: 60, AgeYears: 52, CareerRung: 3,
		BiologicalSex: modern.BioSexFemale, SocialStratum: modern.StratumINDSC,
		IsEthnicMajority: false, ReligionMatchesMajority: false,
	}
	stdOut := modern.EvaluateStructuralBias(stdIn)
	classIn := stdIn
	classIn.ContentFilter = modern.ContentFilterClassroom
	classOut := modern.EvaluateStructuralBias(classIn)
	safeIn := stdIn
	safeIn.LeaveOutFrightening = true
	safeOut := modern.EvaluateStructuralBias(safeIn)

	if !classOut.SuppressHarassmentScenes || classOut.DocumentaryFramingNote != modern.ClassroomDocumentaryFramingKey {
		t.Fatalf("expected classroom documentary framing & harassment suppression: %+v", classOut)
	}
	if !safeOut.SuppressHarassmentScenes || safeOut.DocumentaryFramingNote != "" {
		t.Fatalf("expected LeaveOutFrightening suppression without classroom note: %+v", safeOut)
	}
	if classOut.HiringLogOdds != stdOut.HiringLogOdds || safeOut.HiringLogOdds != stdOut.HiringLogOdds ||
		len(classOut.Factors) != len(stdOut.Factors) {
		t.Fatalf("content filters must not distort transparent statistical factors")
	}
}

func TestV500SalaryCalibrationRealismAndRemoteFloor(t *testing.T) {
	t.Parallel()

	// Ukraine (GDP $5,400) IT mid/senior dev eliminates EUR 80/mo collapse.
	ukrDisp := modern.TradableWageDispersion(5_400, "tech", 3)
	if ukrDisp < 2.50 || ukrDisp > 3.80 {
		t.Fatalf("expected Ukraine tech rung-3 dispersion in [2.50, 3.80], got %.3f", ukrDisp)
	}
	// MedianFormalWage ~$450/mo = 45,000 cents (in USD equivalent) * 1.8 * 2.95 * 1.20 * 1.55 = ~$4,445/mo.
	ukrDevMNC := modern.ComputeJobOfferSalary(modern.JobOfferSalaryInput{
		MedianFormalWage: 45_000,
		GDPPerCapUSD:     5_400,
		SectorID:         "tech",
		Rung:             3,
		WageMult:         1.80,
		SectorBonus:      0.20,
		IsMNC:            true,
	})
	if ukrDevMNC < 250_000 || ukrDevMNC > 600_000 {
		t.Fatalf("expected realistic Ukraine MNC IT salary in $2,500-$6,000/mo, got %d cents", ukrDevMNC)
	}

	// India Bengaluru (GDP $2,850, median ~₹16,002 = 1,600,217 paise, tech bonus +0.24) MNC SDE.
	indDev := modern.ComputeJobOfferSalary(modern.JobOfferSalaryInput{
		MedianFormalWage: 1_600_217,
		GDPPerCapUSD:     2_850,
		SectorID:         "tech",
		Rung:             3,
		WageMult:         1.80,
		SectorBonus:      0.24,
		IsMNC:            true,
	})
	// ~₹160k/mo (~$1,900/mo = ₹19.2 LPA)
	if indDev < 12_000_000 || indDev > 25_000_000 {
		t.Fatalf("expected realistic Bengaluru MNC SDE salary, got %d paise", indDev)
	}

	// OECD invariance: USA ($82,000) and Norway ($89,000) must stay at 1.0x dispersion across all sectors/rungs.
	for _, gdp := range []float64{45_000, 82_000, 89_000} {
		for _, sec := range []string{"tech", "finance", "healthcare", "legal", "real_estate", "consumer"} {
			for rung := 1; rung <= 6; rung++ {
				if d := modern.TradableWageDispersion(gdp, sec, rung); d != 1.0 {
					t.Fatalf("OECD invariance violated: gdp=%.0f sec=%s rung=%d got %.4f", gdp, sec, rung, d)
				}
			}
		}
	}

	// Mid-income taper (e.g. Poland $24k) strictly between 1.0 and emerging max.
	polDisp := modern.TradableWageDispersion(24_000, "tech", 3)
	if !(polDisp > 1.0 && polDisp < ukrDisp) {
		t.Fatalf("expected smooth mid-income taper: 1.0 < %.3f < %.3f", polDisp, ukrDisp)
	}
	if d := modern.TradableWageDispersion(5_400, "consumer", 3); d != 1.0 {
		t.Fatalf("expected non-tradable consumer dispersion == 1.0, got %.3f", d)
	}
	if d := modern.TradableWageDispersion(5_400, "healthcare", 3); d <= 1.5 {
		t.Fatalf("expected emerging healthcare dispersion > 1.5, got %.3f", d)
	}
	if d := modern.TradableWageDispersion(5_400, "real_estate", 3); d <= 1.2 {
		t.Fatalf("expected emerging real_estate dispersion > 1.2, got %.3f", d)
	}

	// MNC premium scaling.
	if m := modern.MNCSalaryPremiumMult(false, 5_000); m != 1.0 {
		t.Fatalf("non-MNC premium must be 1.0, got %.3f", m)
	}
	if m := modern.MNCSalaryPremiumMult(true, 0); m != 1.30 {
		t.Fatalf("unknown GDP MNC premium must default to 1.30, got %.3f", m)
	}
	if !(modern.MNCSalaryPremiumMult(true, 5_000) > modern.MNCSalaryPremiumMult(true, 30_000) &&
		modern.MNCSalaryPremiumMult(true, 30_000) > modern.MNCSalaryPremiumMult(true, 80_000)) {
		t.Fatal("expected MNC premium to taper smoothly with GDP/cap")
	}

	// RemoteGeoLocalizationMultV5 raises MNC global remote floor to 0.35 while legacy stays at 0.15.
	if legacy := modern.RemoteGeoLocalizationMult(modern.RemoteGlobal, 200, 10_000); math.Abs(legacy-0.15) > 1e-9 {
		t.Fatalf("legacy RemoteGeoLocalizationMult must remain untouched at 0.15 floor, got %.4f", legacy)
	}
	if v5MNC := modern.RemoteGeoLocalizationMultV5(200, 10_000, true); math.Abs(v5MNC-0.35) > 1e-9 {
		t.Fatalf("expected v5 global MNC remote floor 0.35, got %.4f", v5MNC)
	}
	if v5Non := modern.RemoteGeoLocalizationMultV5(200, 10_000, false); math.Abs(v5Non-0.25) > 1e-9 {
		t.Fatalf("expected v5 non-MNC remote floor 0.25, got %.4f", v5Non)
	}
	if v5ZeroEmp := modern.RemoteGeoLocalizationMultV5(500, 0, true); v5ZeroEmp != 0.85 {
		t.Fatalf("expected 0.85 fallback on non-positive empWageUSD, got %.4f", v5ZeroEmp)
	}
	if v5NegRes := modern.RemoteGeoLocalizationMultV5(-100, 10_000, true); v5NegRes != 0.35 {
		t.Fatalf("expected floor 0.35 on negative resWageUSD, got %.4f", v5NegRes)
	}

	// Edge cases for ComputeJobOfferSalary: zero wage, NaN/Inf, student cap > 1, overflow guard.
	if s := modern.ComputeJobOfferSalary(modern.JobOfferSalaryInput{MedianFormalWage: 0}); s != 100 {
		t.Fatalf("expected floor 100 for zero wage, got %d", s)
	}
	if s := modern.ComputeJobOfferSalary(modern.JobOfferSalaryInput{
		MedianFormalWage: 100_000,
		SectorBonus:      math.NaN(),
		WageMult:         math.NaN(),
		StudentCapMult:   2.5,
	}); s != 100_000 {
		t.Fatalf("expected NaN/over-cap safe fallback to 100000, got %d", s)
	}
	if s := modern.ComputeJobOfferSalary(modern.JobOfferSalaryInput{
		MedianFormalWage: math.MaxInt64 / 2,
		WageMult:         10.0,
		Scale:            10.0,
	}); s <= 0 {
		t.Fatalf("expected overflow-capped positive salary, got %d", s)
	}
}

func TestPropertyV500StructuralDiscriminationInvariants(t *testing.T) {
	t.Parallel()

	isos := modern.AllGenderInstitutionISO3s()
	validAxes := []string{
		modern.BiasAxisSexism,
		modern.BiasAxisAgeism,
		modern.BiasAxisRacismCasteForeigner,
		modern.BiasAxisClassism,
		modern.BiasAxisAbleism,
		modern.BiasAxisReligion,
	}

	rapid.Check(t, func(rt *rapid.T) {
		innateBefore := modern.InnateAttributes{
			Intellect: rapid.IntRange(1, 20).Draw(rt, "int"),
			Physique:  rapid.IntRange(1, 20).Draw(rt, "phy"),
			Charisma:  rapid.IntRange(1, 20).Draw(rt, "cha"),
			Willpower: rapid.IntRange(1, 20).Draw(rt, "wil"),
			Luck:      rapid.IntRange(1, 20).Draw(rt, "lck"),
		}
		innateCopy := innateBefore

		in := modern.BiasContextInput{
			ISO3:                    rapid.SampledFrom(isos).Draw(rt, "iso3"),
			CityCosmopolitanism:     rapid.Float64Range(-0.2, 1.2).Draw(rt, "cosmo"),
			EraYear:                 rapid.IntRange(1950, 2030).Draw(rt, "era"),
			RuleOfLaw:               rapid.Float64Range(-10, 110).Draw(rt, "rol"),
			IncomeGini:              rapid.Float64Range(0.15, 0.75).Draw(rt, "gini"),
			SectorID:                rapid.SampledFrom([]string{"tech", "finance", "healthcare", "legal", "consumer", "energy"}).Draw(rt, "sector"),
			CareerRung:              rapid.IntRange(1, 6).Draw(rt, "rung"),
			FirmIsMNC:               rapid.Bool().Draw(rt, "mnc"),
			AgeYears:                rapid.IntRange(18, 85).Draw(rt, "age"),
			BiologicalSex:           rapid.SampledFrom([]string{modern.BioSexMale, modern.BioSexFemale}).Draw(rt, "sex"),
			GenderIdentity:          rapid.SampledFrom([]string{"", modern.GenderMan, modern.GenderWoman, modern.GenderNonBinary}).Draw(rt, "gid"),
			RomanticOrientation:     rapid.SampledFrom([]string{modern.OrientHetero, modern.OrientHomo, modern.OrientBi, modern.OrientAro}).Draw(rt, "orient"),
			IsEthnicMajority:        rapid.Bool().Draw(rt, "ethMaj"),
			SocialStratum:           rapid.SampledFrom([]string{"", modern.StratumINDGeneral, modern.StratumINDSC, modern.StratumNPLDalit, modern.StratumBRAPreta, modern.DiasporaRoma}).Draw(rt, "stratum"),
			IsForeignCitizen:        rapid.Bool().Draw(rt, "foreign"),
			LanguageFluencyCEFR:     rapid.SampledFrom([]string{"", "A1", "A2", "B1", "B2", "C1", "C2"}).Draw(rt, "cefr"),
			ReligionMatchesMajority: rapid.Bool().Draw(rt, "relMaj"),
			ParentWealthTier:        rapid.SampledFrom([]string{"", modern.FamilyClassExtremePoverty, modern.FamilyClassWorkingClass, modern.FamilyClassMiddleClass, modern.FamilyClassAffluent, modern.FamilyClassUltraWealthy}).Draw(rt, "wealth"),
			DisabilitySeverity:      rapid.Float64Range(0.0, 1.0).Draw(rt, "disab"),
			HasAccommodation:        rapid.Bool().Draw(rt, "acc"),
			InUnion:                 rapid.Bool().Draw(rt, "union"),
			HasChildUnder6:          rapid.Bool().Draw(rt, "childU6"),
			ContentFilter:           rapid.SampledFrom([]string{"", modern.ContentFilterStandard, modern.ContentFilterClassroom}).Draw(rt, "filter"),
			LeaveOutFrightening:     rapid.Bool().Draw(rt, "safe"),
		}

		out := modern.EvaluateStructuralBias(in)

		// Invariant 1: Zero innate stat mutation.
		if innateCopy != innateBefore {
			rt.Fatal("innate attributes mutated")
		}
		// Invariant 2: Strict finite bounded envelopes & positive majority cap <= +0.15.
		checkBound := func(name string, v, lo, hi float64) {
			if math.IsNaN(v) || math.IsInf(v, 0) || v < lo-1e-12 || v > hi+1e-12 {
				rt.Fatalf("%s = %v out of [%v, %v]", name, v, lo, hi)
			}
		}
		checkBound("HiringLogOdds", out.HiringLogOdds, -1.80, modern.MaxMajorityPositiveLogOdds)
		checkBound("PromotionLogOdds", out.PromotionLogOdds, -1.60, modern.MaxMajorityPositiveLogOdds)
		checkBound("LayoffLogOdds", out.LayoffLogOdds, -modern.MaxMajorityPositiveLogOdds, 1.20)
		checkBound("HousingCreditLogOdds", out.HousingCreditLogOdds, -1.50, modern.MaxMajorityPositiveLogOdds)
		checkBound("WageMult", out.WageMult, 0.55, 1.05)
		checkBound("PolicingStopMult", out.PolicingStopMult, 0.88, 2.50)
		checkBound("MedicalRationingLogOdds", out.MedicalRationingLogOdds, -modern.MaxMajorityPositiveLogOdds, 1.00)
		checkBound("EndogamyLogOdds", out.EndogamyLogOdds, -1.50, modern.MaxMajorityPositiveLogOdds)

		// Invariant 3: Transparent provenance factors have valid axes and finite deltas.
		for _, f := range out.Factors {
			if f.Key == "" || !slices.Contains(validAxes, f.Axis) || math.IsNaN(f.Delta) || math.IsInf(f.Delta, 0) {
				rt.Fatalf("invalid OddsFactor: %+v", f)
			}
		}

		// Invariant 4: Accommodation never worsens ableism hiring odds.
		if in.DisabilitySeverity > 0.01 && !in.HasAccommodation {
			withAcc := in
			withAcc.HasAccommodation = true
			outAcc := modern.EvaluateStructuralBias(withAcc)
			if outAcc.HiringLogOdds < out.HiringLogOdds-1e-12 {
				rt.Fatalf("accommodation worsened hiring log-odds: %v -> %v", out.HiringLogOdds, outAcc.HiringLogOdds)
			}
		}

		// Invariant 5: Union membership never worsens layoff vulnerability or wage multiplier.
		if !in.InUnion {
			withUnion := in
			withUnion.InUnion = true
			outUnion := modern.EvaluateStructuralBias(withUnion)
			if outUnion.LayoffLogOdds > out.LayoffLogOdds+1e-12 || outUnion.WageMult < out.WageMult-1e-12 {
				rt.Fatalf("union membership worsened layoff/wage: layoff %v->%v wage %v->%v",
					out.LayoffLogOdds, outUnion.LayoffLogOdds, out.WageMult, outUnion.WageMult)
			}
		}
	})
}

func TestPropertyV500SalaryCalibrationInvariants(t *testing.T) {
	t.Parallel()

	sectors := []string{"tech", "finance", "healthcare", "legal", "energy", "defense", "real_estate", "science", "media", "consumer"}

	rapid.Check(t, func(rt *rapid.T) {
		gdp1 := rapid.Float64Range(500, 120_000).Draw(rt, "gdp1")
		gdp2 := gdp1 + rapid.Float64Range(0, 60_000).Draw(rt, "deltaGDP")
		sec := rapid.SampledFrom(sectors).Draw(rt, "sector")
		rung1 := rapid.IntRange(1, 6).Draw(rt, "rung1")
		rung2 := rapid.IntRange(rung1, 6).Draw(rt, "rung2")

		d1 := modern.TradableWageDispersion(gdp1, sec, rung1)
		d2 := modern.TradableWageDispersion(gdp2, sec, rung1)
		dR2 := modern.TradableWageDispersion(gdp1, sec, rung2)

		if math.IsNaN(d1) || d1 < 1.0 || d1 > 3.80+1e-9 {
			rt.Fatalf("TradableWageDispersion out of [1.0, 3.80]: %v", d1)
		}
		if d2 > d1+1e-12 {
			rt.Fatalf("dispersion not monotonically non-increasing in GDP: gdp1=%.0f(%.3f) gdp2=%.0f(%.3f)", gdp1, d1, gdp2, d2)
		}
		if dR2 < d1-1e-12 {
			rt.Fatalf("dispersion not monotonically non-decreasing in rung: r1=%d(%.3f) r2=%d(%.3f)", rung1, d1, rung2, dR2)
		}
		if gdp1 >= 45_000 && d1 != 1.0 {
			rt.Fatalf("OECD invariance broken at gdp=%.0f: %v", gdp1, d1)
		}

		// Salary monotonicity and positivity.
		med1 := kernel.Amount(rapid.Int64Range(100, 5_000_000).Draw(rt, "med1"))
		med2 := med1 + kernel.Amount(rapid.Int64Range(0, 5_000_000).Draw(rt, "deltaMed"))
		in1 := modern.JobOfferSalaryInput{
			MedianFormalWage: med1,
			GDPPerCapUSD:     gdp1,
			SectorID:         sec,
			Rung:             rung1,
			WageMult:         rapid.Float64Range(0.5, 4.0).Draw(rt, "wm"),
			SectorBonus:      rapid.Float64Range(-0.2, 0.6).Draw(rt, "sb"),
			IsMNC:            rapid.Bool().Draw(rt, "mnc"),
			COLAMult:         rapid.Float64Range(0.35, 1.0).Draw(rt, "cola"),
			Scale:            rapid.Float64Range(0.5, 3.0).Draw(rt, "scale"),
			TierMult:         rapid.Float64Range(0.9, 1.4).Draw(rt, "tier"),
			NashMult:         rapid.Float64Range(0.85, 1.25).Draw(rt, "nash"),
			MincerMult:       rapid.Float64Range(0.8, 1.6).Draw(rt, "mincer"),
			StudentCapMult:   rapid.Float64Range(0.3, 1.0).Draw(rt, "stud"),
		}
		in2 := in1
		in2.MedianFormalWage = med2

		s1 := modern.ComputeJobOfferSalary(in1)
		s2 := modern.ComputeJobOfferSalary(in2)
		if s1 < 100 || s2 < s1 {
			rt.Fatalf("salary floor/monotonicity violated: s1=%d s2=%d", s1, s2)
		}

		// RemoteGeoLocalizationMultV5 bounds & monotonicity.
		res1 := rapid.Float64Range(0, 20_000).Draw(rt, "res1")
		res2 := res1 + rapid.Float64Range(0, 10_000).Draw(rt, "deltaRes")
		emp := rapid.Float64Range(500, 25_000).Draw(rt, "emp")
		isMNC := rapid.Bool().Draw(rt, "isMNCGlobal")
		r1 := modern.RemoteGeoLocalizationMultV5(res1, emp, isMNC)
		r2 := modern.RemoteGeoLocalizationMultV5(res2, emp, isMNC)
		minFloor := 0.25
		if isMNC {
			minFloor = 0.35
		}
		if r1 < minFloor-1e-12 || r1 > 0.90+1e-12 || r2 < r1-1e-12 {
			rt.Fatalf("RemoteGeoLocalizationMultV5 invalid: r1=%.4f r2=%.4f floor=%.2f", r1, r2, minFloor)
		}
	})
}
