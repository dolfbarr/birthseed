package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestMaxUniTier186PartitionCountsAndQualityBounds(t *testing.T) {
	t.Parallel()

	m := modern.All186MaxUniTierMap()
	if len(m) < 10 {
		t.Fatalf("expected hydrated partitioned countries, got %d", len(m))
	}
	counts := map[modern.InstitutionTier]int{}
	for iso, tier := range m {
		counts[tier]++
		gotTier, ok := modern.MaxUniTierForISO3(iso)
		if !ok || gotTier != tier {
			t.Fatalf("MaxUniTierForISO3(%s) = (%q, %v), want (%q, true)", iso, gotTier, ok, tier)
		}
		p := modern.CountryTuitionProfileFor(iso)
		if p.UniQualityCeiling < 40 || p.UniQualityCeiling > 100 {
			t.Fatalf("%s invalid UniQualityCeiling %d", iso, p.UniQualityCeiling)
		}
		opts := modern.BuildDomesticUniOptions(p, modern.DegreeBachelors)
		if len(opts) < 2 || len(opts) > 4 {
			t.Fatalf("%s BuildDomesticUniOptions len=%d, want 2..4", iso, len(opts))
		}
		defTier, defSeat := modern.DefaultDomesticOption(iso, modern.DegreeBachelors)
		if _, valid := modern.ValidateDomesticUniOption(p, modern.DegreeBachelors, defTier, defSeat); !valid {
			t.Fatalf("%s DefaultDomesticOption (%s, %s) failed validation", iso, defTier, defSeat)
		}
	}
	if counts[modern.UniTier1GlobalElite] == 0 ||
		counts[modern.UniTier2NationalFlagship] == 0 ||
		counts[modern.UniTier3StandardRegional] == 0 ||
		counts[modern.UniTier4OpenUnderresourced] == 0 {
		t.Fatalf("expected all 4 tiers populated in test fixture: %+v", counts)
	}
	if got, ok := modern.MaxUniTierForISO3("ZZZ"); ok || got != modern.UniTier3StandardRegional {
		t.Fatalf("unknown ISO3 fallback = (%q, %v), want (tier_3, false)", got, ok)
	}
}

func TestFreeIncomeWaiverBudgetSplitAndNeedAidQuotes(t *testing.T) {
	t.Parallel()

	// 1. Germany: €0 tuition across all faculties (including Medicine 1.85x), fixed Semesterbeitrag untouched by 1.85x Med.
	deu := modern.CountryTuitionProfileFor("DEU")
	deuCS := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: deu, DegreeTier: modern.DegreeBachelors, DurationMonths: 36,
		UniTier: modern.UniTier1GlobalElite, Seat: modern.SeatPublicFree,
		FacTuitionMult: 1.0, MinorMult: 1.0, EffectiveClass: modern.FamilyClassMiddleClass,
		Edu: 75, MinEdu: 40, ScaledAnnualWageLocal: 5_000_000, FXRate: 0.92, Scale: 1.0, AgeYears: 19,
	})
	deuMed := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: deu, DegreeTier: modern.DegreeProfessional, DurationMonths: 72,
		UniTier: modern.UniTier1GlobalElite, Seat: modern.SeatPublicFree,
		FacTuitionMult: 1.85, MinorMult: 1.0, EffectiveClass: modern.FamilyClassMiddleClass,
		Edu: 75, MinEdu: 58, ScaledAnnualWageLocal: 5_000_000, FXRate: 0.92, Scale: 1.0, AgeYears: 19,
	})
	if deuCS.TuitionTotalLocal != 0 || deuMed.TuitionTotalLocal != 0 {
		t.Fatalf("expected €0 DEU tuition, got CS=%d Med=%d", deuCS.TuitionTotalLocal, deuMed.TuitionTotalLocal)
	}
	if deuCS.FacultyDiffApplied || deuMed.FacultyDiffApplied {
		t.Fatal("expected DEU statutory free public not to apply faculty tuition differential")
	}
	if deuMed.AdminAnnualLocal != deuCS.AdminAnnualLocal || deuCS.AdminAnnualLocal <= 0 {
		t.Fatalf("expected identical fixed DEU admin fee across faculties, got CS=%d Med=%d", deuCS.AdminAnnualLocal, deuMed.AdminAnnualLocal)
	}

	// Second Bachelor's loses free statutory waiver (Zweitstudium).
	deu2nd := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: deu, DegreeTier: modern.DegreeBachelors, DurationMonths: 36,
		UniTier: modern.UniTier1GlobalElite, Seat: modern.SeatPublicFree,
		FacTuitionMult: 1.0, EffectiveClass: modern.FamilyClassExtremePoverty,
		HasSameOrHigherDegree: true, FXRate: 0.92, Scale: 1.0, AgeYears: 24,
	})
	if !deu2nd.SecondDegreePenalty || deu2nd.TuitionTotalLocal <= 0 || deu2nd.MonthlyStipendLocal != 0 {
		t.Fatalf("expected 2nd Bachelor's in DEU to charge fees and 0 stipend, got %+v", deu2nd)
	}

	// 2. Italy ISEE No-Tax Area vs Affluent + France CROUS CVEC exemption.
	ita := modern.CountryTuitionProfileFor("ITA")
	itaPoor := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: ita, DegreeTier: modern.DegreeBachelors, DurationMonths: 36,
		UniTier: modern.UniTier2NationalFlagship, Seat: modern.SeatPublicStandard,
		EffectiveClass: modern.FamilyClassWorkingClass, ScaledAnnualWageLocal: 3_000_000, FXRate: 0.92, Scale: 1.0, AgeYears: 19,
	})
	itaRich := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: ita, DegreeTier: modern.DegreeBachelors, DurationMonths: 36,
		UniTier: modern.UniTier2NationalFlagship, Seat: modern.SeatPublicStandard,
		EffectiveClass: modern.FamilyClassAffluent, ScaledAnnualWageLocal: 3_000_000, FXRate: 0.92, Scale: 1.0, AgeYears: 19,
	})
	if itaPoor.TuitionTotalLocal != 0 || itaPoor.AdminTotalLocal <= 0 || itaPoor.WaiverTag != "isee" || itaRich.TuitionTotalLocal <= 0 {
		t.Fatalf("ITA ISEE failure: poor=%+v rich=%+v", itaPoor, itaRich)
	}

	fra := modern.CountryTuitionProfileFor("FRA")
	fraCROUS := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: fra, DegreeTier: modern.DegreeBachelors, DurationMonths: 36,
		UniTier: modern.UniTier1GlobalElite, Seat: modern.SeatPublicStandard,
		EffectiveClass: modern.FamilyClassExtremePoverty, ScaledAnnualWageLocal: 3_500_000, FXRate: 0.92, Scale: 1.0, AgeYears: 19,
	})
	if fraCROUS.TotalLocal != 0 || fraCROUS.MonthlyStipendLocal <= 0 || fraCROUS.WaiverTag != "crous" {
		t.Fatalf("FRA CROUS failure: %+v", fraCROUS)
	}

	// 3. USA Tier 1 Elite Private Need-Aid vs Anti-Hiding Wealth Attribution.
	usa := modern.CountryTuitionProfileFor("USA")
	effWealthyYouth := modern.EffectiveHouseholdClass(modern.FamilyClassUltraWealthy, 0, 18, false, 2)
	if effWealthyYouth != modern.FamilyClassUltraWealthy {
		t.Fatalf("expected 18yo unmarried wealthy child attributed to ultra_wealthy, got %q", effWealthyYouth)
	}
	effIndependent := modern.EffectiveHouseholdClass(modern.FamilyClassUltraWealthy, 100_000, 26, false, 2)
	if effIndependent != modern.FamilyClassExtremePoverty {
		t.Fatalf("expected 26yo independent adult attributed to own NW class, got %q", effIndependent)
	}
	usaPoorT1 := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: usa, DegreeTier: modern.DegreeBachelors, DurationMonths: 48,
		UniTier: modern.UniTier1GlobalElite, Seat: modern.SeatElitePrivate,
		EffectiveClass: modern.FamilyClassExtremePoverty, Edu: 75, MinEdu: 50,
		ScaledAnnualWageLocal: 6_200_000, FXRate: 1.0, Scale: 1.0, AgeYears: 18,
	})
	usaRichT1 := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: usa, DegreeTier: modern.DegreeBachelors, DurationMonths: 48,
		UniTier: modern.UniTier1GlobalElite, Seat: modern.SeatElitePrivate,
		EffectiveClass: effWealthyYouth, Edu: 75, MinEdu: 50,
		ScaledAnnualWageLocal: 6_200_000, FXRate: 1.0, Scale: 1.0, AgeYears: 18,
	})
	if usaPoorT1.TuitionTotalLocal >= usaRichT1.TuitionTotalLocal/10 {
		t.Fatalf("expected >=90%% need-aid reduction in USA T1 private: poor=%d rich=%d", usaPoorT1.TuitionTotalLocal, usaRichT1.TuitionTotalLocal)
	}

	// 4. RUS Merit Budget vs Contract + stipend anti-exploit caps (72m, Age > 30, Full-Time job).
	rus := modern.CountryTuitionProfileFor("RUS")
	rusBudget := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: rus, DegreeTier: modern.DegreeBachelors, DurationMonths: 48,
		UniTier: modern.UniTier2NationalFlagship, Seat: modern.SeatPublicBudget,
		EffectiveClass: modern.FamilyClassMiddleClass, ScaledAnnualWageLocal: 9_600_000, FXRate: 92.0, Scale: 1.0, AgeYears: 18,
	})
	rusContract := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: rus, DegreeTier: modern.DegreeBachelors, DurationMonths: 48,
		UniTier: modern.UniTier2NationalFlagship, Seat: modern.SeatContract,
		FacTuitionMult: 1.30, EffectiveClass: modern.FamilyClassMiddleClass,
		ScaledAnnualWageLocal: 9_600_000, FXRate: 92.0, Scale: 1.0, AgeYears: 18,
	})
	rusOldOrWorking := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: rus, DegreeTier: modern.DegreeBachelors, DurationMonths: 48,
		UniTier: modern.UniTier2NationalFlagship, Seat: modern.SeatPublicBudget,
		EffectiveClass: modern.FamilyClassMiddleClass, ScaledAnnualWageLocal: 9_600_000, FXRate: 92.0, Scale: 1.0, AgeYears: 32, IsEmployedFullTime: true,
	})
	rusCapped := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: rus, DegreeTier: modern.DegreeBachelors, DurationMonths: 48,
		UniTier: modern.UniTier2NationalFlagship, Seat: modern.SeatPublicBudget,
		EffectiveClass: modern.FamilyClassMiddleClass, ScaledAnnualWageLocal: 9_600_000, FXRate: 92.0, Scale: 1.0, AgeYears: 24, LifetimeStipendMonthsUsed: 72,
	})
	if rusBudget.TotalLocal != 0 || rusBudget.MonthlyStipendLocal <= 0 || rusContract.TuitionTotalLocal <= 0 || !rusContract.FacultyDiffApplied {
		t.Fatalf("RUS budget vs contract failure: budget=%+v contract=%+v", rusBudget, rusContract)
	}
	if rusOldOrWorking.MonthlyStipendLocal != 0 || rusCapped.MonthlyStipendLocal != 0 {
		t.Fatalf("expected stipend blocked at age>30 / full-time / 72m cap: %d %d", rusOldOrWorking.MonthlyStipendLocal, rusCapped.MonthlyStipendLocal)
	}

	// 5. GBR ICL & GCC Citizen Stipend + 100% Voucher $0 Guarantee.
	gbr := modern.CountryTuitionProfileFor("GBR")
	gbrQuote := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: gbr, DegreeTier: modern.DegreeBachelors, DurationMonths: 36,
		UniTier: modern.UniTier1GlobalElite, Seat: modern.SeatPublicStandard,
		ScaledAnnualWageLocal: 3_000_000, FXRate: 0.79, Scale: 1.0, AgeYears: 19,
	})
	if !gbrQuote.ICLEligible || gbrQuote.TotalLocal <= 0 {
		t.Fatalf("expected GBR public eligible for ICL loan, got %+v", gbrQuote)
	}
	usaVoucher := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: usa, DegreeTier: modern.DegreeBachelors, DurationMonths: 48,
		UniTier: modern.UniTier3StandardRegional, Seat: modern.SeatPublicStandard,
		VoucherPct: 1.0, ScaledAnnualWageLocal: 6_200_000, FXRate: 1.0, Scale: 1.0, AgeYears: 19,
	})
	if usaVoucher.TotalLocal != 0 || usaVoucher.WaiverTag != "voucher" {
		t.Fatalf("expected 100%% voucher to zero total tuition + admin fee, got %+v", usaVoucher)
	}
}

func TestUniTierCareerSalaryDecayPromotionAndResearchHelpers(t *testing.T) {
	t.Parallel()

	t1 := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA", InstitutionTier: modern.UniTier1GlobalElite}}
	t4 := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "ZMB", InstitutionTier: modern.UniTier4OpenUnderresourced}}
	leg := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "DEU"}} // empty tier => Tier 3

	if got := modern.HighestEarnedUniTier(leg); got != modern.UniTier3StandardRegional {
		t.Fatalf("legacy empty uni tier = %q, want tier_3", got)
	}
	if modern.UniTierEduGainMult(modern.UniTier1GlobalElite) != 1.25 || modern.UniTierEduGainMult(modern.UniTier4OpenUnderresourced) != 0.75 {
		t.Fatal("unexpected UniTierEduGainMult")
	}
	if m1, r1 := modern.UniTierGradBonuses(modern.UniTier1GlobalElite); m1 != 1.20 || r1 != 6 {
		t.Fatalf("unexpected T1 grad bonuses: %v, %v", m1, r1)
	}
	if m4, r4 := modern.UniTierGradBonuses(modern.UniTier4OpenUnderresourced); m4 != 0.80 || r4 != -2 {
		t.Fatalf("unexpected T4 grad bonuses: %v, %v", m4, r4)
	}
	if modern.UniTierHiringDelta(t1, 2) != 0.12 || modern.UniTierHiringDelta(t4, 1) != -0.02 {
		t.Fatal("unexpected UniTierHiringDelta")
	}
	if modern.UniTierPromotionDelta(t1) != 0.06 || modern.UniTierPromotionDelta(t4) != 0.0 {
		t.Fatal("unexpected UniTierPromotionDelta")
	}
	if modern.UniTierResearchDelta(t1, "") != 0.10 || modern.UniTierResearchDelta(nil, modern.UniTier4OpenUnderresourced) != -0.06 {
		t.Fatal("unexpected UniTierResearchDelta")
	}

	// Salary multiplier starts at 1.12x (T1) / 0.94x (T4) at 0m, halves to 1.06x / 0.97x at 30m, hits 1.00x at >=60m or Rung >=4.
	if s0 := modern.UniTierStartingSalaryMult(t1, 1, 0); math.Abs(s0-1.12) > 1e-9 {
		t.Fatalf("T1 salary mult 0m = %v, want 1.12", s0)
	}
	if s30 := modern.UniTierStartingSalaryMult(t1, 2, 30); math.Abs(s30-1.06) > 1e-9 {
		t.Fatalf("T1 salary mult 30m = %v, want 1.06", s30)
	}
	if s60 := modern.UniTierStartingSalaryMult(t1, 2, 60); math.Abs(s60-1.00) > 1e-9 {
		t.Fatalf("T1 salary mult 60m = %v, want 1.00", s60)
	}
	if sR4 := modern.UniTierStartingSalaryMult(t1, 4, 0); math.Abs(sR4-1.00) > 1e-9 {
		t.Fatalf("T1 salary mult Rung 4 = %v, want 1.00", sR4)
	}
	if s4 := modern.UniTierStartingSalaryMult(t4, 1, 0); math.Abs(s4-0.94) > 1e-9 {
		t.Fatalf("T4 salary mult 0m = %v, want 0.94", s4)
	}
	if !modern.HasSameOrHigherEarnedDegree(t1, nil, modern.DegreeBachelors) || modern.HasSameOrHigherEarnedDegree(t1, nil, modern.DegreeMasters) {
		t.Fatal("unexpected HasSameOrHigherEarnedDegree behavior")
	}
	if q := modern.InstitutionQualityFor(modern.UniTier1GlobalElite, modern.CountryTuitionProfileFor("NGA")); q > 66 {
		t.Fatalf("expected NGA ceiling 66 to clamp quality, got %d", q)
	}
	_ = kernel.Amount(0)
}

func TestV0192Global186TuitionParityAndIntlAntiExploit(t *testing.T) {
	t.Parallel()

	// 1. Every one of the 186 partitioned countries has non-zero NonBlocEnglishAnnualUSD.
	for iso := range modern.All186MaxUniTierMap() {
		tp := modern.CountryTuitionProfileFor(iso)
		if tp.NonBlocEnglishAnnualUSD <= 0 {
			t.Fatalf("%s missing NonBlocEnglishAnnualUSD (got %.0f)", iso, tp.NonBlocEnglishAnnualUSD)
		}
	}

	// 2. Nordics anti-exploit: USA non-bloc student in NOR pays >0 and gets 0 stipend,
	// whereas DEU EU/EEA student in NOR pays 0 tuition.
	nor := modern.CountryTuitionProfileFor("NOR")
	if modern.SameTuitionParity("NOR", nor, []string{"USA"}, false) {
		t.Fatal("expected USA citizen NOT to have bloc parity in NOR")
	}
	if !modern.SameTuitionParity("NOR", nor, []string{"DEU"}, false) {
		t.Fatal("expected DEU EU/EEA citizen to have bloc parity in NOR")
	}
	usaInNor := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: nor, DegreeTier: modern.DegreeBachelors, DurationMonths: 36,
		UniTier: modern.UniTier2NationalFlagship, Seat: modern.SeatPublicFree,
		EffectiveClass: modern.FamilyClassExtremePoverty,
		FXRate:         10.5, Scale: 1.0, AgeYears: 20, IsInternational: true, SameBlocParity: false, HasLocalLangB2: false,
	})
	if usaInNor.TuitionTotalLocal <= 0 || usaInNor.MonthlyStipendLocal != 0 {
		t.Fatalf("expected USA non-bloc in NOR to pay tuition and receive 0 stipend, got %+v", usaInNor)
	}
	deuInNor := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: nor, DegreeTier: modern.DegreeBachelors, DurationMonths: 36,
		UniTier: modern.UniTier2NationalFlagship, Seat: modern.SeatPublicFree,
		EffectiveClass: modern.FamilyClassMiddleClass,
		FXRate:         10.5, Scale: 1.0, AgeYears: 20, IsInternational: true, SameBlocParity: true, HasLocalLangB2: false,
	})
	if deuInNor.TuitionTotalLocal != 0 {
		t.Fatalf("expected DEU bloc student in NOR to pay 0 tuition, got %+v", deuInNor)
	}

	// 3. FIN local-language B2 free vs English paid; PhD stays $0 globally.
	fin := modern.CountryTuitionProfileFor("FIN")
	finLocal := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: fin, DegreeTier: modern.DegreeBachelors, DurationMonths: 36,
		UniTier: modern.UniTier2NationalFlagship, Seat: modern.SeatPublicFree,
		FXRate: 0.92, Scale: 1.0, AgeYears: 20, IsInternational: true, SameBlocParity: false, HasLocalLangB2: true,
	})
	finEng := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: fin, DegreeTier: modern.DegreeBachelors, DurationMonths: 36,
		UniTier: modern.UniTier2NationalFlagship, Seat: modern.SeatPublicFree,
		FXRate: 0.92, Scale: 1.0, AgeYears: 20, IsInternational: true, SameBlocParity: false, HasLocalLangB2: false,
	})
	finPhD := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: fin, DegreeTier: modern.DegreePhD, DurationMonths: 48,
		UniTier: modern.UniTier2NationalFlagship, Seat: modern.SeatPublicFree,
		FXRate: 0.92, Scale: 1.0, AgeYears: 25, IsInternational: true, SameBlocParity: false, HasLocalLangB2: false,
	})
	if finLocal.TuitionTotalLocal != 0 || finEng.TuitionTotalLocal <= 0 || finPhD.TuitionTotalLocal != 0 {
		t.Fatalf("unexpected FIN intl quotes: local=%d eng=%d phd=%d", finLocal.TuitionTotalLocal, finEng.TuitionTotalLocal, finPhD.TuitionTotalLocal)
	}

	// 4. GCC citizen-only exclusion for non-citizen PRs; GBR ICL blocked for non-bloc internationals.
	sau := modern.CountryTuitionProfileFor("SAU")
	if modern.SameTuitionParity("SAU", sau, []string{"IND"}, true) {
		t.Fatal("expected GCC citizen-stipend regime NOT to grant domestic parity to non-citizen PR")
	}
	gbr := modern.CountryTuitionProfileFor("GBR")
	gbrIntl := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
		Profile: gbr, DegreeTier: modern.DegreeBachelors, DurationMonths: 36,
		UniTier: modern.UniTier1GlobalElite, Seat: modern.SeatPublicStandard,
		FXRate: 0.79, Scale: 1.0, AgeYears: 19, IsInternational: true, SameBlocParity: false,
	})
	if gbrIntl.ICLEligible {
		t.Fatal("expected GBR non-bloc international student NOT ICL eligible")
	}

	// 5. Cross-border UniTierHiringDeltaForWorkISO signals.
	t4ZMB := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "ZMB", InstitutionTier: modern.UniTier4OpenUnderresourced}}
	if d := modern.UniTierHiringDeltaForWorkISO(t4ZMB, 2, "USA"); math.Abs(d-(-0.10)) > 1e-9 {
		t.Fatalf("expected ZMB T4 -> USA delta -0.10, got %.4f", d)
	}
	t1USA := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA", InstitutionTier: modern.UniTier1GlobalElite}}
	if d := modern.UniTierHiringDeltaForWorkISO(t1USA, 2, "DEU"); math.Abs(d-0.12) > 1e-9 {
		t.Fatalf("expected USA T1 -> DEU zero discount (+0.12), got %.4f", d)
	}
}

func TestTuitionParityClassInferenceAndUniTierSignals(t *testing.T) {
	t.Parallel()

	// 1. SameTuitionParity across every bloc and fallback paths.
	if !modern.SameTuitionParity("", modern.CountryTuitionProfileFor("USA"), nil, false) {
		t.Fatal("expected empty studyISO to return true")
	}
	for _, tc := range []struct {
		studyISO string
		cits     []string
		hasPR    bool
		want     bool
	}{
		{"AUS", []string{"NZL"}, false, true},
		{"PRI", []string{"USA"}, false, true},
		{"RUS", []string{"KAZ"}, false, true},
		{"SAU", []string{"ARE"}, false, true},
		{"ARG", []string{"BRA"}, false, true},
		{"ZAF", []string{"BWA"}, false, true},
		{"SEN", []string{"CIV"}, false, true},
		{"GBR", []string{"IRL"}, false, true},
		{"HKG", []string{"CHN"}, false, true},
		{"DEU", []string{"", "USA"}, true, true},
		{"JPN", []string{"BRA"}, false, false},
	} {
		p := modern.CountryTuitionProfileFor(tc.studyISO)
		if got := modern.SameTuitionParity(tc.studyISO, p, tc.cits, tc.hasPR); got != tc.want {
			t.Fatalf("SameTuitionParity(%s, %v, pr=%v) = %v, want %v", tc.studyISO, tc.cits, tc.hasPR, got, tc.want)
		}
	}

	// 2. InferClassFromNetWorthUSD across all 5 tiers.
	if c := modern.InferClassFromNetWorthUSD(50_000); c != modern.FamilyClassExtremePoverty {
		t.Fatalf("expected extreme poverty, got %s", c)
	}
	if c := modern.InferClassFromNetWorthUSD(500_000); c != modern.FamilyClassWorkingClass {
		t.Fatalf("expected working class, got %s", c)
	}
	if c := modern.InferClassFromNetWorthUSD(5_000_000); c != modern.FamilyClassMiddleClass {
		t.Fatalf("expected middle class, got %s", c)
	}
	if c := modern.InferClassFromNetWorthUSD(50_000_000); c != modern.FamilyClassAffluent {
		t.Fatalf("expected affluent, got %s", c)
	}
	if c := modern.InferClassFromNetWorthUSD(150_000_000); c != modern.FamilyClassUltraWealthy {
		t.Fatalf("expected ultra wealthy, got %s", c)
	}

	// 3. InstitutionQualityFor, EduGainMult, GradBonuses, HiringDelta, StartingSalaryMult, PromotionDelta, ResearchDelta across all 4 tiers.
	usP := modern.CountryTuitionProfileFor("USA")
	for _, tier := range []modern.InstitutionTier{
		modern.UniTier1GlobalElite,
		modern.UniTier2NationalFlagship,
		modern.UniTier3StandardRegional,
		modern.UniTier4OpenUnderresourced,
		modern.InstitutionTier("custom_unknown"),
	} {
		_ = modern.InstitutionQualityFor(tier, usP)
		if m := modern.UniTierEduGainMult(tier); m <= 0 {
			t.Fatalf("invalid EduGainMult for %s: %v", tier, m)
		}
		eduM, _ := modern.UniTierGradBonuses(tier)
		if eduM <= 0 {
			t.Fatalf("invalid GradBonuses eduM for %s: %v", tier, eduM)
		}
		degs := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "FRA", InstitutionTier: tier}}
		_ = modern.UniTierHiringDelta(degs, 2)
		_ = modern.UniTierHiringDeltaForWorkISO(degs, 2, "DEU")
		_ = modern.UniTierHiringDeltaForWorkISO(degs, 2, "USA")
		_ = modern.UniTierStartingSalaryMult(degs, 2, 12)
		_ = modern.UniTierPromotionDelta(degs)
		_ = modern.UniTierResearchDelta(degs, tier)
	}
	if d := modern.UniTierHiringDelta(nil, 2); d != 0 {
		t.Fatalf("empty earned hiring delta = %v", d)
	}
	if s := modern.UniTierStartingSalaryMult(nil, 2, 0); s != 1.0 {
		t.Fatalf("empty earned salary mult = %v", s)
	}
	if modern.HasSameOrHigherEarnedDegree(nil, nil, "unknown_tier") {
		t.Fatal("unknown degree tier should return false")
	}
	if !modern.HasSameOrHigherEarnedDegree([]modern.EarnedDegree{{Tier: modern.DegreePhD}}, nil, modern.DegreeMasters) {
		t.Fatal("expected PhD to satisfy Masters rank check")
	}
}
