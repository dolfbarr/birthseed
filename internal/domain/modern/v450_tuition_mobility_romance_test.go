package modern

import (
	"slices"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450TuitionTiersParityOptionsAndQuotes(t *testing.T) {
	t.Parallel()

	// All186MaxUniTierMap & MaxUniTierForISO3 & CountryTuitionProfileFor fallback.
	_ = All186MaxUniTierMap()
	if tier, ok := MaxUniTierForISO3("ZZZ"); ok || tier != UniTier3StandardRegional {
		t.Fatalf("unknown ISO3 tier = (%q, %v)", tier, ok)
	}
	fb := CountryTuitionProfileFor("ZZZ")
	if fb.Regime != TuitionIncomeWaiverTier || fb.MaxUniTier != UniTier3StandardRegional {
		t.Fatalf("unexpected fallback tuition profile: %+v", fb)
	}

	// SameTuitionParity across every bloc group + GCC PR exclusion + GBR/IRL + CHN/HKG/TWN.
	if !SameTuitionParity("", fb, nil, false) {
		t.Fatal("empty studyISO must have parity")
	}
	if !SameTuitionParity("USA", fb, []string{"", "usa"}, false) {
		t.Fatal("citizen must have parity")
	}
	if !SameTuitionParity("DEU", CountryTuitionProfile{Regime: TuitionStatutoryFree}, []string{"JPN"}, true) {
		t.Fatal("PR in non-citizen-stipend regime must have parity")
	}
	if SameTuitionParity("SAU", CountryTuitionProfile{Regime: TuitionCitizenStipend, BlocParityGroup: "gcc"}, []string{"JPN"}, true) {
		t.Fatal("PR in GCC citizen-stipend regime must NOT get parity")
	}
	for _, tc := range []struct {
		target, grp, cit string
		want             bool
	}{
		{"DEU", "eu_eea_ch", "FRA", true},
		{"DEU", "eu_eea_ch", "USA", false},
		{"AUS", "ttmra", "NZL", true},
		{"USA", "us_territory", "PRI", true},
		{"RUS", "eaeu", "KAZ", true},
		{"ARE", "gcc", "SAU", true},
		{"BRA", "mercosur", "ARG", true},
		{"ZAF", "sadc", "BWA", true},
		{"SEN", "cames", "CIV", true},
		{"GBR", "", "IRL", true},
		{"HKG", "", "CHN", true},
		{"JPN", "", "USA", false},
	} {
		got := SameTuitionParity(tc.target, CountryTuitionProfile{BlocParityGroup: tc.grp}, []string{tc.cit}, false)
		if got != tc.want {
			t.Fatalf("SameTuitionParity(%s,%s,%s) = %v, want %v", tc.target, tc.grp, tc.cit, got, tc.want)
		}
	}

	// BuildDomesticUniOptions across all regime & max-tier branches.
	profiles := []CountryTuitionProfile{
		{ISO3: "RUS", Regime: TuitionMeritBudgetSplit, MaxUniTier: UniTier1GlobalElite},
		{ISO3: "UKR", Regime: TuitionMeritBudgetSplit, MaxUniTier: UniTier3StandardRegional},
		{ISO3: "TJK", Regime: TuitionMeritBudgetSplit, MaxUniTier: UniTier4OpenUnderresourced},
		{ISO3: "USA", Regime: TuitionHighFeeNeedAid, MaxUniTier: UniTier1GlobalElite, ElitePrivateAnnualUSD: 60000, EliteNeedAidMaxDiscount: 0.90},
		{ISO3: "PHL", Regime: TuitionHighFeeNeedAid, MaxUniTier: UniTier2NationalFlagship},
		{ISO3: "BRA", TopTierIsPublic: true, BudgetSelectivityDelta: -0.15, ContractAnnualUSD: 4000, MaxUniTier: UniTier2NationalFlagship, HasTier4Fallback: true, DomesticStipendWageFrac: 0.15},
		{ISO3: "IND", TopTierIsPublic: true, BudgetSelectivityDelta: -0.15, ContractAnnualUSD: 4000, MaxUniTier: "", HasTier4Fallback: false},
		{ISO3: "DEU", Regime: TuitionStatutoryFree, MaxUniTier: UniTier1GlobalElite, ElitePrivateAnnualUSD: 12000, EliteNeedAidMaxDiscount: 0.50},
		{ISO3: "NOR", Regime: TuitionStatutoryFree, MaxUniTier: UniTier2NationalFlagship, ElitePrivateAnnualUSD: 9000, HasTier4Fallback: true},
		{ISO3: "FIN", Regime: TuitionStatutoryFree, MaxUniTier: UniTier2NationalFlagship, HasTier4Fallback: false},
		{ISO3: "HRV", Regime: TuitionIncomeWaiverTier, MaxUniTier: UniTier3StandardRegional, HasTier4Fallback: true},
		{ISO3: "HTI", Regime: TuitionIncomeWaiverTier, MaxUniTier: UniTier4OpenUnderresourced},
		{ISO3: "QAT", Regime: TuitionCitizenStipend, MaxUniTier: ""},
	}
	for _, p := range profiles {
		opts := BuildDomesticUniOptions(p, DegreeBachelors)
		if len(opts) < 2 {
			t.Fatalf("BuildDomesticUniOptions(%s) len=%d, want >= 2", p.ISO3, len(opts))
		}
		if _, ok := ValidateDomesticUniOption(p, DegreeBachelors, opts[0].Tier, opts[0].Seat); !ok {
			t.Fatalf("ValidateDomesticUniOption rejected own first option for %s", p.ISO3)
		}
		if _, ok := ValidateDomesticUniOption(p, DegreeBachelors, "bogus", "bogus"); ok {
			t.Fatalf("ValidateDomesticUniOption accepted bogus option for %s", p.ISO3)
		}
	}
	if tier, seat := DefaultDomesticOption("ZZZ", DegreeBachelors); tier == "" || seat == "" {
		t.Fatalf("DefaultDomesticOption empty: %q %q", tier, seat)
	}

	// Household class inference & FAFSA/BAfoeG attribution.
	for _, tc := range []struct {
		nw   kernel.Amount
		want string
	}{
		{100_000, FamilyClassExtremePoverty},
		{500_000, FamilyClassWorkingClass},
		{5_000_000, FamilyClassMiddleClass},
		{50_000_000, FamilyClassAffluent},
		{500_000_000, FamilyClassUltraWealthy},
	} {
		if got := InferClassFromNetWorthUSD(tc.nw); got != tc.want {
			t.Fatalf("InferClassFromNetWorthUSD(%d)=%q want %q", tc.nw, got, tc.want)
		}
	}
	if got := EffectiveHouseholdClass(FamilyClassAffluent, 50_000, 20, false, 2); got != FamilyClassAffluent {
		t.Fatalf("youth living with affluent parents got %q, want %q", got, FamilyClassAffluent)
	}
	if got := EffectiveHouseholdClass(FamilyClassAffluent, 50_000, 20, true, 2); got != FamilyClassExtremePoverty {
		t.Fatalf("married youth got %q, want %q", got, FamilyClassExtremePoverty)
	}

	// EvaluateTuitionQuote across seat types, second degree, international non-bloc (local lang vs English), waivers, vouchers, admin fee exemptions, stipends, PhD, ICL.
	rusProf := CountryTuitionProfile{
		ISO3: "RUS", Regime: TuitionMeritBudgetSplit, MaxUniTier: UniTier1GlobalElite,
		ContractAnnualUSD: 3500, DomesticPublicWageFrac: 0.15, DomesticStipendWageFrac: 0.10,
		AdminFeeWageFrac: 0.01, NonBlocLocalLangAnnualUSD: 4000, NonBlocEnglishAnnualUSD: 6000,
	}
	qRusBudget := EvaluateTuitionQuote(TuitionQuoteInput{
		Profile: rusProf, DegreeTier: DegreeBachelors, DurationMonths: 48,
		UniTier: UniTier3StandardRegional, Seat: SeatPublicBudget, AgeYears: 19,
		ScaledAnnualWageLocal: 1_200_000, FXRate: 1.0, Scale: 1.0,
	})
	if qRusBudget.TuitionTotalLocal != 0 || qRusBudget.MonthlyStipendLocal <= 0 || qRusBudget.WaiverTag != "budget" {
		t.Fatalf("RUS budget quote mismatch: %+v", qRusBudget)
	}
	qRusSecond := EvaluateTuitionQuote(TuitionQuoteInput{
		Profile: rusProf, DegreeTier: DegreeBachelors, DurationMonths: 48,
		UniTier: UniTier2NationalFlagship, Seat: SeatPublicBudget, HasSameOrHigherDegree: true,
		AgeYears: 26, ScaledAnnualWageLocal: 1_200_000, FXRate: 1.0, Scale: 1.0,
	})
	if qRusSecond.TuitionTotalLocal <= 0 || !qRusSecond.SecondDegreePenalty {
		t.Fatalf("RUS second degree should lose free seat: %+v", qRusSecond)
	}
	qRusContract := EvaluateTuitionQuote(TuitionQuoteInput{
		Profile: rusProf, DegreeTier: DegreeBachelors, DurationMonths: 48,
		UniTier: UniTier2NationalFlagship, Seat: SeatContract, FacTuitionMult: 1.3,
		IsInternational: true, SameBlocParity: false, HasLocalLangB2: true,
		ScaledAnnualWageLocal: 1_200_000, FXRate: 1.0, Scale: 1.0,
	})
	if !qRusContract.FacultyDiffApplied || qRusContract.TuitionTotalLocal <= 0 {
		t.Fatalf("RUS intl contract quote mismatch: %+v", qRusContract)
	}

	// USA high-fee need-aid (Pell vocational + bachelor, ElitePrivate classes 0/1/2, voucher & merit blending).
	usaProf := CountryTuitionProfile{
		ISO3: "USA", Regime: TuitionHighFeeNeedAid, MaxUniTier: UniTier1GlobalElite,
		DomesticPublicAnnualUSD: 11000, ElitePrivateAnnualUSD: 60000, EliteNeedAidMaxDiscount: 0.90,
		AdminFeeAnnualUSD: 500, FacultyDiffAppliesPublic: true,
	}
	qPellVoc := EvaluateTuitionQuote(TuitionQuoteInput{
		Profile: usaProf, DegreeTier: DegreeVocational, DurationMonths: 24,
		UniTier: UniTier3StandardRegional, Seat: SeatPublicStandard,
		EffectiveClass: FamilyClassExtremePoverty, FXRate: 1.0, Scale: 1.0,
	})
	qPellWork := EvaluateTuitionQuote(TuitionQuoteInput{
		Profile: usaProf, DegreeTier: DegreeBachelors, DurationMonths: 48,
		UniTier: UniTier4OpenUnderresourced, Seat: SeatPublicStandard,
		EffectiveClass: FamilyClassWorkingClass, VoucherPct: 0.50, FXRate: 1.0, Scale: 1.0,
	})
	qEliteMid := EvaluateTuitionQuote(TuitionQuoteInput{
		Profile: usaProf, DegreeTier: DegreeBachelors, DurationMonths: 48,
		UniTier: UniTier1GlobalElite, Seat: SeatElitePrivate,
		EffectiveClass: FamilyClassMiddleClass, Edu: 80, MinEdu: 65, MeritScholarshipPct: 0.50,
		FXRate: 1.0, Scale: 1.0,
	})
	if qPellVoc.WaiverTag != "pell" || qPellVoc.TuitionTotalLocal != 0 ||
		qPellWork.WaiverTag != "voucher" || qEliteMid.EffectiveDiscountPct <= 0.45 {
		t.Fatalf("USA aid quotes mismatch: voc=%+v work=%+v elite=%+v", qPellVoc, qPellWork, qEliteMid)
	}

	// Waiver tags for ITA/FRA/CHL/ZAF + ICL (GBR) + PhD funded stipend + non-bloc intl wage frac fallbacks.
	for _, tc := range []struct {
		iso, wantTag string
	}{
		{"ITA", "isee"}, {"FRA", "crous"}, {"CHL", "gratuidad"}, {"ZAF", "nsfas"}, {"MEX", "need_aid"},
	} {
		if got := waiverTagForISO3(tc.iso); got != tc.wantTag {
			t.Fatalf("waiverTagForISO3(%s)=%q want %q", tc.iso, got, tc.wantTag)
		}
	}
	fraProf := CountryTuitionProfile{
		ISO3: "FRA", Regime: TuitionIncomeWaiverTier, DomesticPublicAnnualUSD: 300,
		AdminFeeAnnualUSD: 100, FreeWaiverMaxClass: FamilyClassWorkingClass,
		PartialWaiverClass: FamilyClassMiddleClass, PartialWaiverPct: 0.50,
	}
	qFraFree := EvaluateTuitionQuote(TuitionQuoteInput{
		Profile: fraProf, DegreeTier: DegreeBachelors, DurationMonths: 36,
		UniTier: UniTier2NationalFlagship, Seat: SeatPublicStandard, EffectiveClass: FamilyClassWorkingClass,
	})
	qFraPartial := EvaluateTuitionQuote(TuitionQuoteInput{
		Profile: fraProf, DegreeTier: DegreeBachelors, DurationMonths: 36,
		UniTier: UniTier2NationalFlagship, Seat: SeatPublicStandard, EffectiveClass: FamilyClassMiddleClass,
	})
	if qFraFree.AdminTotalLocal != 0 || qFraFree.WaiverTag != "crous" || qFraPartial.IncomeWaiverPct != 0.50 {
		t.Fatalf("FRA waiver mismatch: free=%+v partial=%+v", qFraFree, qFraPartial)
	}
	gbrProf := CountryTuitionProfile{
		ISO3: "GBR", Regime: TuitionICLDeferred, DomesticPublicAnnualUSD: 11500,
		NonBlocEnglishWageFrac: 0.40, NonBlocLocalWageFrac: 0.30,
	}
	qICL := EvaluateTuitionQuote(TuitionQuoteInput{
		Profile: gbrProf, DegreeTier: DegreeBachelors, DurationMonths: 36,
		UniTier: UniTier1GlobalElite, Seat: SeatPublicStandard,
	})
	qPhD := EvaluateTuitionQuote(TuitionQuoteInput{
		Profile: gbrProf, DegreeTier: DegreePhD, DurationMonths: 48,
		UniTier: UniTier1GlobalElite, Seat: SeatPublicStandard,
	})
	qIntlEng := EvaluateTuitionQuote(TuitionQuoteInput{
		Profile: gbrProf, DegreeTier: DegreeBachelors, DurationMonths: 36,
		UniTier: UniTier2NationalFlagship, Seat: SeatPrivateStandard, IsInternational: true,
	})
	if !qICL.ICLEligible || qPhD.TuitionTotalLocal != 0 || qPhD.MonthlyStipendLocal <= 0 || qIntlEng.TuitionTotalLocal <= 0 {
		t.Fatalf("GBR/PhD/Intl quotes mismatch: icl=%+v phd=%+v intl=%+v", qICL, qPhD, qIntlEng)
	}

	// Prestige & career helpers across all 4 tiers + cross-border workISO signaling.
	for _, tier := range []InstitutionTier{UniTier1GlobalElite, UniTier2NationalFlagship, UniTier3StandardRegional, UniTier4OpenUnderresourced, ""} {
		_ = InstitutionQualityFor(tier, CountryTuitionProfile{UniQualityCeiling: 70})
		_ = UniTierEduGainMult(tier)
		_, _ = UniTierGradBonuses(tier)
		degs := []EarnedDegree{{Tier: DegreeBachelors, InstitutionTier: tier, CountryISO3: "DEU"}}
		_ = UniTierHiringDelta(degs, 2)
		_ = UniTierHiringDeltaForWorkISO(degs, 2, "FRA")
		_ = UniTierHiringDeltaForWorkISO(degs, 2, "JPN")
		_ = UniTierStartingSalaryMult(degs, 2, 0)
		_ = UniTierStartingSalaryMult(degs, 2, 30)
		_ = UniTierPromotionDelta(degs)
		_ = UniTierResearchDelta(degs, tier)
	}
	if UniTierHiringDelta(nil, 2) != 0 || UniTierStartingSalaryMult(nil, 2, 10) != 1.0 || UniTierPromotionDelta(nil) != 0 {
		t.Fatal("empty degree prestige helpers should be neutral")
	}
	if HasSameOrHigherEarnedDegree(nil, nil, "unknown") {
		t.Fatal("unknown degree tier should return false")
	}
	if !HasSameOrHigherEarnedDegree([]EarnedDegree{{Tier: DegreeMasters}}, nil, DegreeBachelors) {
		t.Fatal("masters must satisfy bachelor or higher check")
	}
}

func TestV450MobilityV140FullCoverage(t *testing.T) {
	t.Parallel()

	// CountryMobilityProfileForISO across passport tiers, GDP fallbacks, curated top-60, salary floors.
	for _, tc := range []struct {
		iso string
		gdp float64
	}{
		{"USA", 78_000},
		{"DEU", 55_000},
		{"GBR", 48_000},
		{"RUS", 14_000},
		{"AFG", 500},
		{"ZZ1", 30_000},
		{"ZZ2", 12_000},
		{"ZZ3", 5_000},
		{"ZZ4", 1_500},
	} {
		prof := CountryMobilityProfileForISO(tc.iso, tc.gdp)
		if prof.PassportTier < 1 || prof.PassportTier > 4 || prof.SkilledSalaryFloorMult <= 0 {
			t.Fatalf("invalid mobility profile for %s: %+v", tc.iso, prof)
		}
	}
	if !GoldenVisaGrantsInstantPR("MLT") || GoldenVisaGrantsInstantPR("PRT") {
		t.Fatal("GoldenVisaGrantsInstantPR mismatch")
	}

	// EffectiveCitizenships, HasCitizenship, SharesMobilityBloc.
	pc := PersonComponent{CitizenshipISO3s: []string{"usa", "deu", "USA"}}
	cits := EffectiveCitizenships(pc, "CAN")
	if !slices.Equal(cits, []string{"USA", "CAN", "DEU"}) {
		t.Fatalf("EffectiveCitizenships = %v", cits)
	}
	if !HasCitizenship(pc, "CAN", "deu") || HasCitizenship(pc, "CAN", "") || HasCitizenship(pc, "CAN", "JPN") {
		t.Fatal("HasCitizenship mismatch")
	}
	if ok, b := SharesMobilityBloc([]string{"DEU"}, "FRA"); !ok || b != BlocEUEEA {
		t.Fatalf("SharesMobilityBloc DEU->FRA got %v %q", ok, b)
	}
	if ok, _ := SharesMobilityBloc(nil, "FRA"); ok {
		t.Fatal("empty citizenships cannot share bloc")
	}

	// RequiresTouristVisa across blocked, citizen, bloc, Schengen Annex II, Tier 1/2/3/4.
	if _, _, blk := RequiresTouristVisa([]string{"USA"}, "PRK", 1000); !blk {
		t.Fatal("PRK must be blocked")
	}
	if needs, _, blk := RequiresTouristVisa([]string{"UKR"}, "DEU", 55_000); needs || blk {
		t.Fatal("UKR biometric passport must be Schengen visa-exempt in DEU")
	}
	if needs, fee, _ := RequiresTouristVisa([]string{"USA"}, "RUS", 14_000); !needs || fee != 6_000 {
		t.Fatalf("USA->RUS tourist visa got needs=%v fee=%d", needs, fee)
	}
	if needs, fee, _ := RequiresTouristVisa([]string{"TUR"}, "USA", 78_000); !needs || fee != 8_000 {
		t.Fatalf("Tier-2 TUR->USA got needs=%v fee=%d", needs, fee)
	}
	if needs, fee, _ := RequiresTouristVisa([]string{"TUR"}, "CHN", 12_000); !needs || fee != 6_000 {
		t.Fatalf("Tier-2 TUR->strict CHN got needs=%v fee=%d", needs, fee)
	}
	if needs, _, _ := RequiresTouristVisa([]string{"TUR"}, "SRB", 10_000); needs {
		t.Fatal("Tier-2 TUR->non-strict Tier-2 SRB should be visa-free")
	}
	if needs, fee, _ := RequiresTouristVisa([]string{"NGA"}, "USA", 78_000); !needs || fee != 14_000 {
		t.Fatalf("Tier-4 NGA->USA got needs=%v fee=%d", needs, fee)
	}
	if needs, fee, _ := RequiresTouristVisa([]string{"NGA"}, "ZMB", 1_500); !needs || fee != 4_000 {
		t.Fatalf("Tier-4 NGA->Tier-4 ZMB got needs=%v fee=%d", needs, fee)
	}

	// FindActiveVisa ranking across all visa kinds + expiry.
	visas := []VisaRecord{
		{CountryISO3: "DEU", Kind: VisaShortStay, ExpiresAtTick: 100},
		{CountryISO3: "DEU", Kind: VisaStudent, ExpiresAtTick: 100},
		{CountryISO3: "DEU", Kind: VisaWorkingHoliday, ExpiresAtTick: 100},
		{CountryISO3: "DEU", Kind: VisaDigitalNomad, ExpiresAtTick: 100},
		{CountryISO3: "DEU", Kind: VisaPostStudyWork, ExpiresAtTick: 100},
		{CountryISO3: "DEU", Kind: VisaSkilledWork, ExpiresAtTick: 100},
		{CountryISO3: "DEU", Kind: VisaAsylum, ExpiresAtTick: 100},
		{CountryISO3: "DEU", Kind: VisaInvestor, ExpiresAtTick: 100},
		{CountryISO3: "DEU", Kind: VisaSpouseFamily, ExpiresAtTick: 100},
		{CountryISO3: "DEU", Kind: VisaPermanentRes, ExpiresAtTick: 100},
		{CountryISO3: "DEU", Kind: VisaCitizen, ExpiresAtTick: 50}, // expired at tick 60
		{CountryISO3: "DEU", Kind: "custom", ExpiresAtTick: 100},
	}
	if best := FindActiveVisa(visas, "DEU", 60); best == nil || best.Kind != VisaPermanentRes {
		t.Fatalf("FindActiveVisa got %+v, want VisaPermanentRes", best)
	}
	if FindActiveVisa(visas, "", 60) != nil {
		t.Fatal("empty target must return nil")
	}

	// EvaluateEntryAuthorization & CanWorkLocally every branch.
	pcEntry := PersonComponent{
		CitizenshipISO3s: []string{"USA"},
		VisaBanUntil:     map[string]kernel.Tick{"JPN": 200},
		ActiveVisas: []VisaRecord{
			{CountryISO3: "GBR", Kind: VisaPermanentRes, WorkRight: WorkRightFull},
			{CountryISO3: "AUS", Kind: VisaSkilledWork, WorkRight: WorkRightEmployerBound, SponsorFirmID: 10},
			{CountryISO3: "CAN", Kind: VisaDigitalNomad, WorkRight: WorkRightRemoteOnly},
			{CountryISO3: "CHE", Kind: VisaAsylum, PendingAdjudication: true, WorkRight: WorkRightFull},
			{CountryISO3: "MEX", Kind: VisaShortStay, WorkRight: "none"},
		},
	}
	if st, _, _ := EvaluateEntryAuthorization(pcEntry, "USA", "USA", "USA", 0, 10); st != VisaStatusDomestic {
		t.Fatalf("domestic status = %q", st)
	}
	if st, _, _ := EvaluateEntryAuthorization(pcEntry, "USA", "FRA", "USA", 0, 10); st != VisaStatusFreeMove {
		t.Fatalf("citizen status = %q", st)
	}
	if st, _, _ := EvaluateEntryAuthorization(pcEntry, "USA", "USA", "JPN", 0, 10); st != VisaStatusSanctioned {
		t.Fatalf("visa ban status = %q", st)
	}
	if st, _, _ := EvaluateEntryAuthorization(pcEntry, "USA", "USA", "GBR", 0, 10); st != VisaStatusFreeMove {
		t.Fatalf("PR status = %q", st)
	}
	if st, _, _ := EvaluateEntryAuthorization(pcEntry, "USA", "USA", "AUS", 0, 10); st != VisaStatusActiveVisa {
		t.Fatalf("active visa status = %q", st)
	}
	if st, _, _ := EvaluateEntryAuthorization(pcEntry, "USA", "USA", "IRN", 0.90, 10); st != VisaStatusSanctioned {
		t.Fatalf("high sanction risk status = %q", st)
	}
	if st, _, _ := EvaluateEntryAuthorization(pcEntry, "USA", "USA", "BRA", 0.10, 10); st != VisaStatusVisaRequired {
		t.Fatalf("visa required status = %q", st)
	}

	if ok, _ := CanWorkLocally(PersonComponent{IrregularOverstayISO3: "DEU"}, "USA", "DEU", 1, 1, 10); ok {
		t.Fatal("overstay must block work")
	}
	if ok, _ := CanWorkLocally(pcEntry, "USA", "GBR", 1, 0, 10); !ok {
		t.Fatal("PR WorkRightFull must allow work")
	}
	if ok, _ := CanWorkLocally(pcEntry, "USA", "AUS", 10, 0, 10); !ok {
		t.Fatal("matching sponsor firm must allow employer-bound work")
	}
	if ok, _ := CanWorkLocally(pcEntry, "USA", "AUS", 99, 0, 10); ok {
		t.Fatal("non-sponsoring different firm must reject employer-bound work")
	}
	if ok, _ := CanWorkLocally(pcEntry, "USA", "CAN", 1, 1, 10); ok {
		t.Fatal("remote-only visa must block local work")
	}
	if ok, _ := CanWorkLocally(pcEntry, "USA", "CHE", 1, 1, 10); ok {
		t.Fatal("pending asylum must block work")
	}
	if ok, _ := CanWorkLocally(pcEntry, "USA", "MEX", 1, 1, 10); ok {
		t.Fatal("short-stay must block work")
	}
	if ok, _ := CanWorkLocally(pcEntry, "USA", "BRA", 1, 1, 10); ok {
		t.Fatal("missing visa must block work")
	}

	if IsSponsorshipEligibleFirm("retail", 30, true) != 1 || IsSponsorshipEligibleFirm("retail", 10, true) != 0 ||
		IsSponsorshipEligibleFirm("tech", 5, false) != 1 || IsSponsorshipEligibleFirm("retail", 150, false) != 1 ||
		IsSponsorshipEligibleFirm("retail", 50, false) != 0 {
		t.Fatal("IsSponsorshipEligibleFirm mismatch")
	}

	// Visa, PR, Naturalization, Asylum odds.
	o1 := ComputeSkilledWorkVisaOdds(SkilledVisaOddsInput{
		TargetISO3: "USA", PassportTier: 1, QualTier: 3, HostLangFluency: 80, HasLocalDegree: true,
		Rep: 70, PeakRung: 4, PassportBoost: true, HasPostStudyWork: true,
	})
	o2 := ComputeSkilledWorkVisaOdds(SkilledVisaOddsInput{
		TargetISO3: "USA", PassportTier: 4, QualTier: 2, HostLangFluency: 20, EnglishFluency: 80,
		LegalStatus: LegalStatusIndicted, VisaCrimStrict: VisaCrimStrict, SanctionRisk: 0.50,
		CriminalRecord: []ConvictionRecord{{Class: "felony_violent", ConvictedTick: 5}}, NowTick: 10,
	})
	o3 := ComputeSkilledWorkVisaOdds(SkilledVisaOddsInput{
		TargetISO3: "NLD", PassportTier: 2, HostLangFluency: 20, EnglishFluency: 80, SectorID: "tech",
		ComplianceRisk: 60, VisaCrimStrict: VisaCrimStrict,
	})
	if o1.FinalOdds <= o2.FinalOdds || o3.FinalOdds <= 0 {
		t.Fatalf("skilled visa odds unexpected: o1=%f o2=%f o3=%f", o1.FinalOdds, o2.FinalOdds, o3.FinalOdds)
	}
	if ComputeInvestorVisaOdds(LegalStatusIndicted, 0, VisaCrimStrict).FinalOdds >= ComputeInvestorVisaOdds(LegalStatusClean, 0, "").FinalOdds ||
		ComputeInvestorVisaOdds(LegalStatusClean, 40, "").FinalOdds >= ComputeInvestorVisaOdds(LegalStatusClean, 0, "").FinalOdds {
		t.Fatal("investor visa odds monotonicity failed")
	}
	if ComputePermanentResidencyOdds(80, 60, 75, true, LegalStatusClean).FinalOdds <= ComputePermanentResidencyOdds(60, 60, 20, false, LegalStatusIndicted).FinalOdds {
		t.Fatal("PR odds monotonicity failed")
	}
	for _, iso := range []string{"ARE", "CHN", "CHE", "JPN", "CAN"} {
		r := ComputeNaturalizationOddsForISO(iso, 120, 60, 80, LegalStatusClean)
		if r.FinalOdds <= 0 || r.FinalOdds >= 1 {
			t.Fatalf("naturalization odds for %s out of (0,1): %f", iso, r.FinalOdds)
		}
	}
	_ = ComputeNaturalizationOdds(72, 60, 55, LegalStatusIndicted)
	for _, iso := range []string{"JPN", "HUN", "CAN", "BRA"} {
		a := ComputeAsylumRecognitionOddsForDest(iso, 20, 0.85, true, true, 0.90)
		if a.FinalOdds <= 0 || a.FinalOdds >= 1 {
			t.Fatalf("asylum odds for %s invalid: %f", iso, a.FinalOdds)
		}
		if ComputeAsylumAppealOdds(iso, true) <= ComputeAsylumAppealOdds(iso, false) {
			t.Fatalf("legal counsel must improve asylum appeal odds in %s", iso)
		}
	}
	_ = ComputeAsylumRecognitionOdds(25, 0.80, false, 0)

	// Asylum eligibility + Upsert/RemoveVisaRecord + PresenceWindow + RecordRecentMove + USDToLocalRounded.
	el, _, tps, _ := EligibleForAsylumPathwayAtTick("BGD", "", 60, 0.1, PersonComponent{ClimateTPSUntilTick: 50, ClimateTPSOriginISO3: "BGD"}, 20)
	if !el || !tps {
		t.Fatal("Climate TPS should unlock asylum eligibility")
	}
	_, _, _ = EligibleForAsylumPathway("SYR", "", 15, 0.9, PersonComponent{})

	UpsertVisaRecord(nil, VisaRecord{})
	RemoveVisaRecord(nil, "DEU", "")
	UpsertPresenceWindow(nil, "USA")
	RecordRecentMove(nil, 10)
	var mutPC PersonComponent
	UpsertVisaRecord(&mutPC, VisaRecord{CountryISO3: "deu", Kind: VisaStudent})
	UpsertVisaRecord(&mutPC, VisaRecord{CountryISO3: "usa", Kind: VisaSkilledWork})
	UpsertVisaRecord(&mutPC, VisaRecord{CountryISO3: "DEU", Kind: VisaStudent, ExpiresAtTick: 99})
	if len(mutPC.ActiveVisas) != 2 || mutPC.ActiveVisas[0].ExpiresAtTick != 99 {
		t.Fatalf("UpsertVisaRecord failed: %+v", mutPC.ActiveVisas)
	}
	RemoveVisaRecord(&mutPC, "DEU", VisaStudent)
	if len(mutPC.ActiveVisas) != 1 {
		t.Fatalf("RemoveVisaRecord failed: %+v", mutPC.ActiveVisas)
	}
	mutPC.PresenceWindow = make([]string, 14)
	UpsertPresenceWindow(&mutPC, " fra ")
	UpsertPresenceWindow(&mutPC, "DEU")
	if len(mutPC.PresenceWindow) != 12 || mutPC.PresenceWindow[11] != "DEU" {
		t.Fatalf("PresenceWindow ring buffer failed: len=%d last=%q", len(mutPC.PresenceWindow), mutPC.PresenceWindow[len(mutPC.PresenceWindow)-1])
	}
	mutPC.RecentMoveTicks = []kernel.Tick{1, 50}
	RecordRecentMove(&mutPC, 60)
	if !slices.Equal(mutPC.RecentMoveTicks, []kernel.Tick{50, 60}) {
		t.Fatalf("RecordRecentMove pruning failed: %v", mutPC.RecentMoveTicks)
	}
	if USDToLocalRounded(0, 1.0) != 0 || USDToLocalRounded(10, 0) != 100 || USDToLocalRounded(1000, 1.5) != 1500 {
		t.Fatal("USDToLocalRounded mismatch")
	}
}

func TestV450RomanceFullCoverage(t *testing.T) {
	t.Parallel()

	// NormalizeDatingProfile defaults & clamps.
	NormalizeDatingProfile(nil, 25)
	cfg := DatingProfileConfig{PlatformStyle: DatingPlatformMatchmaker, MinAge: 90, MaxAge: 100}
	NormalizeDatingProfile(&cfg, 16)
	if cfg.Intent != DatingIntentMarriage || cfg.MinAge != 80 || cfg.MaxAge != 85 {
		t.Fatalf("NormalizeDatingProfile clamp mismatch: %+v", cfg)
	}
	cfg2 := DatingProfileConfig{}
	NormalizeDatingProfile(&cfg2, 26)
	if cfg2.PlatformStyle != DatingPlatformSerious || cfg2.MinAge != 20 || cfg2.MaxAge != 32 {
		t.Fatalf("NormalizeDatingProfile default mismatch: %+v", cfg2)
	}

	// EnsurePersonIdentity, AreRomanticallyCompatible, PreferredTargetGender.
	if EnsurePersonIdentity(1, 1, nil) {
		t.Fatal("nil pc must return false")
	}
	pcId := PersonComponent{BiologicalSex: BioSexFemale}
	if !EnsurePersonIdentity(7, 1, &pcId) || pcId.GenderIdentity != GenderWoman || EnsurePersonIdentity(7, 1, &pcId) {
		t.Fatalf("EnsurePersonIdentity failed: %+v", pcId)
	}
	if AreRomanticallyCompatible(PersonComponent{RomanticOrientation: OrientAro}, PersonComponent{RomanticOrientation: OrientBi}) {
		t.Fatal("aromantic cannot be romantically compatible")
	}
	if !AreRomanticallyCompatible(
		PersonComponent{RomanticOrientation: OrientHomo, GenderIdentity: GenderWoman},
		PersonComponent{RomanticOrientation: OrientHomo, GenderIdentity: GenderWoman},
	) {
		t.Fatal("same-gender homoromantic pair must be compatible")
	}
	if !AreRomanticallyCompatible(
		PersonComponent{RomanticOrientation: OrientHetero, GenderIdentity: GenderNonBinary},
		PersonComponent{RomanticOrientation: OrientHomo, GenderIdentity: GenderNonBinary},
	) {
		t.Fatal("non-binary compatibility fallback failed")
	}
	rng := kernel.NewRNG(42, 1)
	for _, pc := range []PersonComponent{
		{RomanticOrientation: OrientHomo, GenderIdentity: GenderNonBinary},
		{RomanticOrientation: OrientHomo, GenderIdentity: GenderWoman},
		{RomanticOrientation: OrientBi, GenderIdentity: GenderMan},
		{RomanticOrientation: OrientHetero, GenderIdentity: GenderWoman},
		{RomanticOrientation: OrientHetero, GenderIdentity: GenderMan},
		{RomanticOrientation: OrientHetero, GenderIdentity: GenderNonBinary},
		{BiologicalSex: BioSexFemale},
	} {
		g := PreferredTargetGender(rng, pc)
		if g != GenderWoman && g != GenderMan {
			t.Fatalf("unexpected PreferredTargetGender %q", g)
		}
	}

	// Relation tag, stage, origin, intent, category helpers.
	if HasRelationTag(nil, "a") || RelationStage(nil) != "" || RelationOrigin(nil) != "" || RelationIntent(nil) != "" {
		t.Fatal("nil relation helpers failed")
	}
	rel := &kernel.Relation{Kind: kernel.RelFriend, Tags: []string{"hobby_chess", "intent:long_term"}}
	SetRelationTag(rel, "custom_tag")
	if !HasRelationTag(rel, "custom_tag") || RelationOrigin(rel) != OriginHobby || RelationIntent(rel) != DatingIntentLongTerm {
		t.Fatalf("relation tag/origin/intent failed: %+v", rel)
	}
	RemoveRelationTag(rel, "custom_tag")
	SetRelationStage(rel, StageDating, 55)
	if RelationStage(rel) != StageDating || rel.Meta[MetaStageSince] != 55 {
		t.Fatalf("SetRelationStage failed: %+v", rel)
	}
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelAppMatch, kernel.RelPartner, kernel.RelFling, kernel.RelExPartner, kernel.RelExSpouse, kernel.RelFriend} {
		st := RelationStage(&kernel.Relation{Kind: kind})
		if st == "" {
			t.Fatalf("empty derived stage for %s", kind)
		}
	}
	if ClassifyContactCategory(nil, false) != ContactCatMemorial ||
		ClassifyContactCategory(nil, true) != ContactCatFriends ||
		ClassifyContactCategory(&kernel.Relation{Kind: kernel.RelParent}, true) != ContactCatFamily ||
		ClassifyContactCategory(&kernel.Relation{Kind: kernel.RelSpouse}, true) != ContactCatPartnerDating ||
		ClassifyContactCategory(&kernel.Relation{Kind: kernel.RelBoss}, true) != ContactCatWorkBoss ||
		ClassifyContactCategory(&kernel.Relation{Kind: kernel.RelMentor}, true) != ContactCatUsefulHobby ||
		ClassifyContactCategory(&kernel.Relation{Kind: kernel.RelFriend, Tags: []string{"hobby_run"}}, true) != ContactCatUsefulHobby {
		t.Fatal("ClassifyContactCategory mismatch")
	}

	// HasActiveExclusiveOrMarried & HasSharedHousingPartner.
	comps := kernel.NewComponentRegistry()
	_ = RegisterAll(comps)
	ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	a := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	b := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	c := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(b, comps, CompPerson, PersonComponent{ResidenceCityID: 5})
	_ = kernel.SetComponent(c, comps, CompPerson, PersonComponent{ResidenceCityID: 5})
	ws.Graph.Add(kernel.Relation{From: a.ID, To: b.ID, Kind: kernel.RelSpouse, Tags: []string{StageMarried, "rel_mode:open"}})
	ws.Graph.Add(kernel.Relation{From: a.ID, To: c.ID, Kind: kernel.RelPartner, Tags: []string{StageCohabiting}})
	if ok, pid := HasActiveExclusiveOrMarried(ws, a.ID); !ok || pid != c.ID {
		t.Fatalf("HasActiveExclusiveOrMarried got (%v,%d), want (true,%d)", ok, pid, c.ID)
	}
	if !HasSharedHousingPartner(ws, comps, a.ID, 5) || HasSharedHousingPartner(nil, nil, 0, 0) {
		t.Fatal("HasSharedHousingPartner mismatch")
	}

	// ComputeCompatibility + CompatTierForScore + Odds + RomanticPassiveStressContribution.
	resHigh := ComputeCompatibility(CompatibilityInput{
		Seed: 1, ActorID: 20, TargetID: 10,
		Actor: PersonComponent{
			AgeYears: 28, GenderIdentity: GenderMan, RomanticOrientation: OrientHetero,
			LifestyleTier: LifestyleModest, Traits: []string{"ambitious", "curious"},
			ReligionID: string(ReligionCatholic), Religiosity: string(ReligiosityDevout),
			Typology: [4]int8{40, 20, 30, 40},
		},
		Target: PersonComponent{
			AgeYears: 27, GenderIdentity: GenderWoman, RomanticOrientation: OrientHetero,
			LifestyleTier: LifestyleModest, Traits: []string{"empathetic", "curious"},
			ReligionID: string(ReligionCatholic), Religiosity: string(ReligiosityDevout),
			Typology: [4]int8{40, 50, 30, 40},
		},
		ActorHobbies:  HobbiesComponent{Hobbies: []HobbyRecord{{Active: true, Domain: HobbyDomainArts}, {Active: true, Domain: HobbyDomainSports}}},
		TargetHobbies: HobbiesComponent{Hobbies: []HobbyRecord{{Active: true, Domain: HobbyDomainArts}, {Active: true, Domain: HobbyDomainSports}}},
		ActorIntent:   DatingIntentMarriage, TargetIntent: DatingIntentMarriage,
	})
	resLow := ComputeCompatibility(CompatibilityInput{
		Seed: 1, ActorID: 10, TargetID: 20,
		Actor: PersonComponent{
			AgeYears: 20, GenderIdentity: GenderMan, RomanticOrientation: OrientHetero,
			LifestyleTier: LifestyleFrugal, Traits: []string{"frugal", "ambitious"},
			ReligionID: string(ReligionCatholic), Religiosity: string(ReligiosityDevout),
			Typology: [4]int8{-90, -90, -90, -90},
		},
		Target: PersonComponent{
			AgeYears: 45, GenderIdentity: GenderWoman, RomanticOrientation: OrientHetero,
			LifestyleTier: LifestyleUltra, Traits: []string{"reckless"},
			ReligionID: string(ReligionUnaffiliated), Religiosity: string(ReligiositySecular),
			BankruptUntilTick: 100, Typology: [4]int8{90, 90, 90, 90},
		},
		ActorCareer: CareerComponent{SectorID: "tech"}, TargetCareer: CareerComponent{SectorID: "tech"},
		ActorIntent: DatingIntentCasual, TargetIntent: DatingIntentMarriage, CurrentTick: 10,
	})
	if !resHigh.Eligible || !resLow.Eligible || resHigh.Score <= resLow.Score {
		t.Fatalf("compatibility ordering broken: high=%+v low=%+v", resHigh, resLow)
	}
	for _, sc := range []float64{85, 65, 45, 20} {
		if CompatTierForScore(sc) == "" {
			t.Fatalf("empty tier for score %f", sc)
		}
	}
	if ComputeAskOutOdds(70, 60, 0.05, 10, DatingBioExaggerated, true).FinalOdds <= 0 ||
		ComputeExclusiveOdds(70, 60, 60, 0.05, 10).FinalOdds <= 0 ||
		ComputeProposeOdds(75, 80, 80, 0.05, true).FinalOdds <= 0 ||
		ComputeRekindleOdds(60, 50, 0.05).FinalOdds <= 0 {
		t.Fatal("romance odds helpers failed")
	}
	gCas := ComputeDatingGhostOdds(DatingPlatformCasual, 30, false, DatingBioExaggerated, false)
	gMM := ComputeDatingGhostOdds(DatingPlatformMatchmaker, 80, true, DatingBioAuthentic, true)
	if gCas.FinalOdds <= gMM.FinalOdds {
		t.Fatalf("casual ghost odds (%f) must exceed matchmaker (%f)", gCas.FinalOdds, gMM.FinalOdds)
	}
	for _, st := range []string{StageDating, StageExclusive, StageCohabiting, StageEngaged, StageMarried, StageAcquaintance} {
		_, _ = RomanticPassiveStressContribution(st, 10)
		_, _ = RomanticPassiveStressContribution(st, 50)
	}
}
