package modern

import (
	"math"
	"slices"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450HousingCreditCatalogPoliciesAndQuotes(t *testing.T) {
	t.Parallel()

	if len(AllResidentialTiers()) != 5 || len(AllResidentialPurchaseTiers()) != 7 {
		t.Fatal("unexpected residential tier catalog lengths")
	}
	if len(AllPropertyClasses()) != 6 || len(AllCommercialClasses()) != 3 ||
		len(AllCommercialGrades()) != 3 || len(AllMultifamilyGrades()) != 3 || len(AllLandAgriGrades()) != 3 {
		t.Fatal("unexpected property class/grade catalog lengths")
	}
	if LookupResidentialTier("nonexistent").Tier != Tier1BR {
		t.Fatal("unknown residential tier should default to apartment_1br")
	}

	if LookupMultifamilySpec(MFGrade12Unit).Units != 12 || LookupMultifamilySpec(MFGrade40Unit).Units != 40 || LookupMultifamilySpec("default").Units != 4 {
		t.Fatal("LookupMultifamilySpec mismatch")
	}
	if LookupLandAgriSpec(LandGradeCropland).LeaseMonths != 36 || LookupLandAgriSpec(LandGradeTimberland).MonthlyBioGrowthBps != 20 || LookupLandAgriSpec("default").LeaseMonths != 24 {
		t.Fatal("LookupLandAgriSpec mismatch")
	}

	// Foreign real estate policies across all ISO3 schedules + PR/bloc/citizen exemptions + SGP FTA.
	if p := LookupForeignRealEstatePolicy([]string{"USA"}, false, true, "SGP"); p.IsForeign || p.MaxLTVPct != 80 {
		t.Fatalf("PR must be exempt: %+v", p)
	}
	if p := LookupForeignRealEstatePolicy([]string{"DEU"}, true, false, "FRA"); p.IsForeign || p.MaxLTVPct != 80 {
		t.Fatalf("shared bloc must be exempt: %+v", p)
	}
	if p := LookupForeignRealEstatePolicy([]string{"SGP"}, false, false, "SGP"); p.IsForeign {
		t.Fatalf("citizen must be exempt: %+v", p)
	}
	if p := LookupForeignRealEstatePolicy([]string{"USA"}, false, false, "SGP"); !p.FTAExempt || p.StampDutyBps != 0 {
		t.Fatalf("US citizen in SGP must be FTA exempt: %+v", p)
	}
	wantDuty := map[string]int64{
		"SGP": 6000, "CAN": 2000, "HKG": 1500, "NZL": 1000, "AUS": 800,
		"THA": 600, "GBR": 500, "ARE": 400, "BRA": 300,
	}
	for iso, duty := range wantDuty {
		p := LookupForeignRealEstatePolicy([]string{"JPN"}, false, false, iso)
		if !p.IsForeign || p.StampDutyBps != duty {
			t.Fatalf("LookupForeignRealEstatePolicy(%s) duty=%d, want %d", iso, p.StampDutyBps, duty)
		}
	}

	// NormalizePropertyUseMode every branch.
	useCases := []struct {
		prop PropertyComponent
		want string
	}{
		{PropertyComponent{PendingRenovationLevel: 1, UseMode: PropUseRenovating}, PropUseRenovating},
		{PropertyComponent{PropertyClass: PropClassResidential, UseMode: PropUsePrimary}, PropUsePrimary},
		{PropertyComponent{PropertyClass: PropClassResidential, UseMode: PropUseVacation}, PropUseVacation},
		{PropertyComponent{PropertyClass: PropClassResidential, UseMode: PropUseShortTermRental}, PropUseShortTermRental},
		{PropertyComponent{PropertyClass: PropClassRetail, UseMode: PropUseCommercialSelf, OccupiedByBusinessID: 9}, PropUseCommercialSelf},
		{PropertyComponent{PropertyClass: PropClassOffice, UseMode: PropUseCommercialRent}, PropUseCommercialRent},
		{PropertyComponent{PropertyClass: PropClassWarehouse, UseMode: PropUseRental}, PropUseCommercialRent},
		{PropertyComponent{PropertyClass: PropClassResidential, UseMode: PropUseRental}, PropUseRental},
		{PropertyComponent{PropertyClass: PropClassOffice, OccupiedByBusinessID: 9}, PropUseCommercialSelf},
		{PropertyComponent{PropertyClass: PropClassOffice}, PropUseCommercialRent},
		{PropertyComponent{PropertyClass: PropClassMultifamily}, PropUseRental},
		{PropertyComponent{PropertyClass: PropClassResidential, IsPrimary: true}, PropUsePrimary},
		{PropertyComponent{PropertyClass: PropClassResidential}, PropUseRental},
	}
	for _, tc := range useCases {
		if got := NormalizePropertyUseMode(tc.prop); got != tc.want {
			t.Fatalf("NormalizePropertyUseMode(%+v) = %q, want %q", tc.prop, got, tc.want)
		}
	}

	if PropertyOwnerShareBps(PropertyComponent{CoOwnerID: 2, CoOwnerShareBps: 3000}) != 7000 ||
		PropertyOwnerShareBps(PropertyComponent{}) != 10_000 {
		t.Fatal("PropertyOwnerShareBps mismatch")
	}
	if LoanPrimaryBorrowerShareBps(LoanComponent{CoBorrowerID: 2, CoBorrowerShareBps: 4000}) != 6000 ||
		LoanPrimaryBorrowerShareBps(LoanComponent{}) != 10_000 {
		t.Fatal("LoanPrimaryBorrowerShareBps mismatch")
	}
	if ComputeRenovationDurationMonths(0, 2, false) != 6 || ComputeRenovationDurationMonths(0, 1, true) != 4 || ComputeRenovationDurationMonths(0, 1, false) != 3 {
		t.Fatal("ComputeRenovationDurationMonths mismatch")
	}
	if DistressedDiscountedPrice(10_000_000) >= 10_000_000 {
		t.Fatal("DistressedDiscountedPrice should discount below market price")
	}
	if NormalizeHousingMode(HousingCamperVan) != HousingCamperVan || NormalizeHousingMode("unknown") != HousingRent {
		t.Fatal("NormalizeHousingMode mismatch")
	}

	// Commercial specs & CRE compatibility.
	for _, cls := range AllCommercialClasses() {
		for _, gr := range AllCommercialGrades() {
			cs := LookupCommercialSpec(cls, gr)
			if cs.FloorAreaSqm < 40 || cs.CapacityHeadcount < 8 || cs.PriceMultVs1BR <= 0 {
				t.Fatalf("invalid commercial spec %s/%s: %+v", cls, gr, cs)
			}
		}
	}
	if !IsSectorCompatibleWithCRE("consumer", PropClassRetail) || !IsSectorCompatibleWithCRE("tech", PropClassOffice) ||
		!IsSectorCompatibleWithCRE("energy", PropClassWarehouse) || IsSectorCompatibleWithCRE("tech", "unknown") {
		t.Fatal("IsSectorCompatibleWithCRE mismatch")
	}
	for _, tc := range []struct {
		sec, arch, cls string
		want           bool
	}{
		{"healthcare", BizArchetypePrivatePractice, PropClassOffice, true},
		{"consumer", BizArchetypeHospitalityVenue, PropClassRetail, true},
		{"energy", BizArchetypeTradesContractor, PropClassWarehouse, true},
		{"tech", BizArchetypeSaaSDigital, PropClassOffice, true},
		{"consumer", BizArchetypeFranchiseUnit, PropClassRetail, true},
		{"finance", "unknown_arch", PropClassOffice, true},
	} {
		if got := IsBusinessCompatibleWithCRE(tc.sec, tc.arch, tc.cls); got != tc.want {
			t.Fatalf("IsBusinessCompatibleWithCRE(%q,%q,%q)=%v want %v", tc.sec, tc.arch, tc.cls, got, tc.want)
		}
	}

	// Rates, living costs, rent, overcrowding, and quotes.
	for _, tenor := range []int{3, 12, 36, 99} {
		if ComputeCDAnnualRate(0.04, tenor, 50) <= 0 || CDEarlyPenaltyBps(tenor) <= 0 {
			t.Fatalf("invalid CD params for tenor %d", tenor)
		}
	}
	for _, j := range []string{"CHE", "SGP", "CYM", "OTHER"} {
		if OffshorePrivateBankYieldRate(j, 50) <= 0 {
			t.Fatalf("invalid offshore yield for %s", j)
		}
	}
	if OffshorePrivateBankYieldRateFromHost(0, 0, 0) != 0.032 {
		t.Fatal("OffshorePrivateBankYieldRateFromHost zero fallback mismatch")
	}
	if OffshorePrivateBankYieldRateFromHost(0.05, 0.04, 100) <= 0.04 {
		t.Fatal("OffshorePrivateBankYieldRateFromHost should exceed 0.04")
	}
	if EngelBaseLivingShare(0) != 0.23 || EngelBaseLivingShare(80_000) >= EngelBaseLivingShare(2_000) {
		t.Fatal("EngelBaseLivingShare monotonicity failed")
	}
	if ComputeBaseLivingCostForCountry(0, 1.0, 50_000, LifestyleModest) != 0 ||
		ComputeBaseLivingCost(0, 1.0, LifestyleModest) != 0 ||
		ComputeBase1BRRent(0, 1.0) != 0 {
		t.Fatal("zero median wage must yield zero living/rent costs")
	}
	for _, tier := range []string{LifestyleFrugal, LifestyleModest, LifestyleComfortable, LifestyleLuxury, LifestyleUltra} {
		if ComputeBaseLivingCostForCountry(500_000, 1.2, 60_000, tier) <= 0 || ComputeBaseLivingCost(500_000, 1.2, tier) <= 0 {
			t.Fatalf("expected positive living cost for tier %s", tier)
		}
	}

	if ComputeHousingMonthlyRent(500_000, 1.5, HousingOwnedPrimary, Tier1BR, true, false) != 0 {
		t.Fatal("owned primary rent must be 0")
	}
	if ComputeHousingMonthlyRent(500_000, 1.5, HousingParents, Tier1BR, true, true) <= 0 ||
		ComputeHousingMonthlyRent(500_000, 1.5, HousingParents, Tier1BR, false, true) != 0 {
		t.Fatal("HousingParents low-income employed rent rule mismatch")
	}
	if ComputeHousingMonthlyRent(500_000, 1.5, HousingRoommates, Tier1BR, true, false) <= ComputeHousingMonthlyRent(500_000, 1.0, HousingRoommates, Tier1BR, true, false) {
		t.Fatal("high-rent-index roommate share should exceed baseline")
	}
	if ComputeHousingMonthlyRent(500_000, 1.0, HousingCamperVan, Tier1BR, true, false) <= 0 {
		t.Fatal("alternative dwelling rent must be positive")
	}

	if ComputeOvercrowdedSlots(HousingRent, Tier1BR, 0) != 0 ||
		ComputeOvercrowdedSlots(HousingRoommates, Tier1BR, 2) != 2 ||
		ComputeOvercrowdedSlots(HousingOffGridCabin, Tier1BR, 3) != 2 ||
		ComputeOvercrowdedSlots(HousingIntentionalCohousing, Tier1BR, 3) != 1 ||
		ComputeOvercrowdedSlots(HousingRent, TierFamily, 2) != 0 {
		t.Fatal("ComputeOvercrowdedSlots mismatch")
	}

	for _, tc := range []struct{ cls, tier string }{
		{PropClassResidential, TierSuburban},
		{PropClassRetail, CommGradePrime},
		{PropClassMultifamily, MFGrade12Unit},
		{PropClassLandAgri, LandGradeTimberland},
	} {
		pr, rent, sqm, capHC := EstimatePropertyMarketQuote(500_000, 1.2, 1.3, tc.cls, tc.tier)
		if pr <= 0 || rent <= 0 || sqm <= 0 || capHC <= 0 {
			t.Fatalf("EstimatePropertyMarketQuote(%s,%s) invalid: %d %d %d %d", tc.cls, tc.tier, pr, rent, sqm, capHC)
		}
	}
}

func TestV450HousingValuationCarryLoansAndSBLOC(t *testing.T) {
	t.Parallel()

	// ComputePropertyCurrentValueWithCPI edge cases.
	if got := ComputePropertyCurrentValueWithCPI(PropertyComponent{CurrentValue: 555}, 1.0, 1.0); got != 555 {
		t.Fatalf("zero basis should return CurrentValue 555, got %d", got)
	}
	pFull := PropertyComponent{
		PurchasePrice: 10_000_000, BaselinePropertyIndex: 1.0, BaselineCPIIndex: 1.0,
		Condition: 80, RenovationLevel: 2, RenovationAgeMonths: 60,
		DistressedPurchase: false, RezonedBonusBps: 1000, BiologicalGrowthBps: 500,
	}
	val1 := ComputePropertyCurrentValueWithCPI(pFull, 1.2, 1.1)
	pDist := pFull
	pDist.RenovationLevel = 0
	pDist.DistressedPurchase = true
	valDist := ComputePropertyCurrentValueWithCPI(pDist, 1.2, 1.1)
	if valDist >= val1 {
		t.Fatalf("distressed unrehabilitated property (%d) should be worth less than renovated (%d)", valDist, val1)
	}
	// Invalid CPI fallback & level 1 renovation.
	pL1 := pFull
	pL1.RenovationLevel = 1
	pL1.BaselinePropertyIndex = 0
	pL1.Condition = 0
	if ComputePropertyCurrentValueWithCPI(pL1, 0, math.NaN()) <= 0 {
		t.Fatal("invalid CPI/index fallback should stay positive")
	}

	if PropertyRenovationRentMult(0, 1, 30) <= 1.0 || PropertyRenovationRentMult(30, 2, 0) <= 0 {
		t.Fatal("PropertyRenovationRentMult mismatch")
	}
	if ComputePropertyRepairCost(0, 50) != 0 || ComputePropertyRepairCost(10_000_000, 100) != 0 || ComputePropertyRepairCost(1000, 99) != 100 {
		t.Fatal("ComputePropertyRepairCost mismatch")
	}
	if ComputePropertyRenovationCost(0, 0) != 0 || ComputePropertyRenovationCost(10_000_000, 2) != 0 ||
		ComputePropertyRenovationCost(10_000_000, 0) != 800_000 || ComputePropertyRenovationCost(10_000_000, 1) != 1_500_000 {
		t.Fatal("ComputePropertyRenovationCost mismatch")
	}

	// CountryAnnualPropertyTaxRate all ISO3 & regions + carry functions.
	for _, tc := range []struct {
		iso, reg string
		want     float64
	}{
		{"USA", "", 0.0110},
		{"CAN", "", 0.0095},
		{"GBR", "", 0.0055},
		{"DEU", "", 0.0020},
		{"CHE", "", 0.0015},
		{"FRA", "", 0.0035},
		{"IND", "", 0.0025},
		{"ZZZ", "north_america", 0.0095},
		{"ZZZ", "europe", 0.0030},
		{"ZZZ", "mena", 0.0015},
		{"ZZZ", "latin_america", 0.0025},
		{"ZZZ", "oceania", 0.0045},
	} {
		if got := CountryAnnualPropertyTaxRate(tc.iso, tc.reg); got != tc.want {
			t.Fatalf("CountryAnnualPropertyTaxRate(%q,%q)=%f want %f", tc.iso, tc.reg, got, tc.want)
		}
	}
	if pt, ic := ComputeMonthlyPropertyCarryForCountry(0, "USA", "", 0.3, PropClassResidential); pt != 0 || ic != 0 {
		t.Fatal("zero value carry must be 0")
	}
	if pt, ic := ComputeMonthlyPropertyCarryForCountry(10_000_000, "", "", 0.3, PropClassRetail); pt <= 0 || ic <= 0 {
		t.Fatal("empty iso+region carry fallback must be positive")
	}
	for _, cls := range []string{PropClassLandAgri, PropClassMultifamily, PropClassRetail, PropClassResidential} {
		pt, ic := ComputeMonthlyPropertyCarryForCountry(10_000_000, "USA", "north_america", 0.30, cls)
		pt2, ic2 := ComputeMonthlyPropertyCarry(10_000_000, 0.30, cls)
		if pt <= 0 || ic <= 0 || pt2 <= 0 || ic2 <= 0 {
			t.Fatalf("carry for %s must be positive", cls)
		}
	}
	if pt, ic := ComputeMonthlyPropertyCarry(0, 0.2, PropClassResidential); pt != 0 || ic != 0 {
		t.Fatal("zero value legacy carry must be 0")
	}

	if ComputeBusinessPremisesRent(0, 1.0, 5, "tech") != 0 {
		t.Fatal("zero wage premises rent must be 0")
	}
	rCons := ComputeBusinessPremisesRent(500_000, 1.0, 0, "consumer")
	rEner := ComputeBusinessPremisesRent(500_000, 1.0, 1, "energy")
	if rCons <= rEner {
		t.Fatalf("consumer rent (%d) should exceed energy rent (%d)", rCons, rEner)
	}

	// Financial inclusion adjustment.
	if d, s, l := FinancialInclusionCreditAdjustment(0.90); d != 0 || s != 0 || l != 1.0 {
		t.Fatalf("high inclusion should be neutral: %d %f %f", d, s, l)
	}
	if d, s, l := FinancialInclusionCreditAdjustment(0.20); d <= 0 || s <= 0 || l >= 1.0 {
		t.Fatalf("underbanked inclusion should tighten credit: %d %f %f", d, s, l)
	}

	// Mortgage, Auto, CreditLine, SBLOC, Amortization, LoanInterest.
	rFix15, _, pmi1 := ComputeMortgageAnnualRate(0.04, 720, PropClassResidential, true, RateTypeFixed, 180, 0.90, 0.005)
	rFix30, _, pmi2 := ComputeMortgageAnnualRate(0.04, 720, PropClassResidential, false, RateTypeFixed, 360, 0.70, 0.005)
	rVarCom, _, _ := ComputeMortgageAnnualRate(0.04, 720, PropClassOffice, false, RateTypeVariable, 240, 0.70, 0.005)
	rMF, _, _ := ComputeMortgageAnnualRate(0.04, 720, PropClassMultifamily, false, RateTypeFixed, 240, 0.70, 0.005)
	if pmi1 != 0.005 || pmi2 != 0 || rFix15 <= 0 || rFix30 <= 0 || rVarCom <= 0 || rMF <= 0 {
		t.Fatal("ComputeMortgageAnnualRate mismatch")
	}
	if ar, _ := ComputeAutoLoanAnnualRate(0.04, 700, 0.01); ar <= 0.05 {
		t.Fatal("ComputeAutoLoanAnnualRate too low")
	}
	if cr, _ := ComputeCreditLineAnnualRate(0.04, 700, 0.01); cr <= 0.12 {
		t.Fatal("ComputeCreditLineAnnualRate too low")
	}
	if sr, _ := ComputeSBLOCAnnualRate(0.04, 0.01); sr <= 0.05 {
		t.Fatal("ComputeSBLOCAnnualRate too low")
	}
	if ComputeSBLOCMonthlyPayment(0, 0.05) != 0 || ComputeSBLOCMonthlyPayment(10, 0.01) != 1 {
		t.Fatal("ComputeSBLOCMonthlyPayment edge cases failed")
	}
	if ComputeSBLOCMaxLimit(0) != 0 || ComputeSBLOCMaxLimit(2_000_000) != 1_000_000 {
		t.Fatal("ComputeSBLOCMaxLimit mismatch")
	}
	if ComputeSBLOCLTV(0, 100) != 0 || ComputeSBLOCLTV(100, 0) != 1.0 || math.Abs(ComputeSBLOCLTV(50, 100)-0.5) > 1e-9 {
		t.Fatal("ComputeSBLOCLTV mismatch")
	}
	if ComputeCreditLineLimit(500_000, 500, 500_000) != 0 ||
		ComputeCreditLineLimit(500_000, 780, 1_000_000) <= ComputeCreditLineLimit(500_000, 650, 1_000_000) ||
		ComputeCreditLineLimit(500_000, 720, 1_000_000) <= ComputeCreditLineLimit(500_000, 600, 1_000_000) {
		t.Fatal("ComputeCreditLineLimit tier scaling failed")
	}
	if ComputeCreditLineMinPayment(0, 0.15, 500_000) != 0 ||
		ComputeCreditLineMinPayment(500, 0.15, 500_000) <= 0 ||
		ComputeCreditLineMinPayment(10_000, 0.15, 16_000) <= 0 {
		t.Fatal("ComputeCreditLineMinPayment edge cases failed")
	}
	if AmortizedMonthlyPayment(0, 0.05, 120) != 0 || AmortizedMonthlyPayment(1200, 0.0, 12) != 100 || AmortizedMonthlyPayment(1_000_000, 0.06, 360) <= 0 {
		t.Fatal("AmortizedMonthlyPayment edge cases failed")
	}
	if MonthlyLoanInterest(0, 0.05) != 0 || MonthlyLoanInterest(1_200_000, 0.12) != 12_000 {
		t.Fatal("MonthlyLoanInterest mismatch")
	}

	// NormalizePropertyDefaults across all 4 property classes + nil guard + distressed basis + occupied cap.
	NormalizePropertyDefaults(nil, 1.0)
	for _, p := range []*PropertyComponent{
		{PropertyClass: PropClassRetail, PurchasePrice: 750_000, DistressedPurchase: true},
		{PropertyClass: PropClassMultifamily, PurchasePrice: 1_000_000, TotalUnits: 4, OccupiedUnits: 10},
		{PropertyClass: PropClassLandAgri, PurchasePrice: 500_000},
		{PropertyClass: PropClassResidential, PurchasePrice: 500_000},
	} {
		NormalizePropertyDefaults(p, 0)
		if p.PropertyTier == "" || p.BaselinePropertyIndex != 1.0 || p.Condition != 100.0 || p.CapacityHeadcount <= 0 {
			t.Fatalf("NormalizePropertyDefaults incomplete: %+v", p)
		}
	}

	// ComputeMortgageUnderwritingOdds with all stress factors.
	oddsGood := ComputeMortgageUnderwritingOdds(760, 0.25, 0.75, false)
	oddsBad := ComputeMortgageUnderwritingOdds(580, 0.48, 0.95, true)
	if oddsGood.FinalOdds <= oddsBad.FinalOdds {
		t.Fatalf("good underwriting (%f) must beat bad underwriting (%f)", oddsGood.FinalOdds, oddsBad.FinalOdds)
	}

	// SortedLoanIDsForActor.
	if SortedLoanIDsForActor(nil, 1) != nil {
		t.Fatal("nil ws should return nil loan IDs")
	}
	ws := kernel.NewWorldState(1, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	a := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	l1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	l2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	ws.Graph.Add(kernel.Relation{From: a.ID, To: l2.ID, Kind: kernel.RelOwes})
	ws.Graph.Add(kernel.Relation{From: a.ID, To: l1.ID, Kind: kernel.RelOwes})
	ids := SortedLoanIDsForActor(ws, a.ID)
	if !slices.Equal(ids, []kernel.EntityID{l1.ID, l2.ID}) {
		t.Fatalf("SortedLoanIDsForActor = %v, want [%d %d]", ids, l1.ID, l2.ID)
	}
}

func TestV450StressFullCoverage(t *testing.T) {
	t.Parallel()

	// StressTrauma.CurrentLoad, EffectiveTraumaLoad, UpsertTrauma.
	tr1 := StressTrauma{ID: "t2", InitialLoad: 25, HalfLifeMo: 0, StartTick: 10, ExpiresTick: 30, BWPenalty: 12, BWExpiresTick: 15}
	if tr1.CurrentLoad(5) != 25 { // dt < 0 clamped to 0
		t.Fatalf("CurrentLoad before start = %f, want 25", tr1.CurrentLoad(5))
	}
	if tr1.CurrentLoad(30) != 0 {
		t.Fatal("expired trauma must return 0")
	}
	trTiny := StressTrauma{ID: "tiny", InitialLoad: 0.4, HalfLifeMo: 3, StartTick: 0, ExpiresTick: 10}
	if trTiny.CurrentLoad(0) != 0 {
		t.Fatal("sub-0.5 trauma load should truncate to 0")
	}
	amb, bwPen := EffectiveTraumaLoad([]StressTrauma{tr1, {ID: "t3", InitialLoad: 30, HalfLifeMo: 6, StartTick: 10, ExpiresTick: 30, BWPenalty: 15, BWExpiresTick: 15}}, 12)
	if amb <= 0 || amb >= 42.0 || bwPen != 20 {
		t.Fatalf("EffectiveTraumaLoad got amb=%f bw=%d", amb, bwPen)
	}
	upserted := UpsertTrauma([]StressTrauma{
		{ID: "old_exp", InitialLoad: 10, ExpiresTick: 5},
		{ID: "t2", InitialLoad: 5, ExpiresTick: 20},
		{ID: "a_keep", InitialLoad: 10, ExpiresTick: 20},
	}, tr1, 10)
	if len(upserted) != 2 || upserted[0].ID != "a_keep" || upserted[1].ID != "t2" {
		t.Fatalf("UpsertTrauma = %+v", upserted)
	}

	// Shock, overload, business BW, children burden & upkeep.
	inn := DefaultInnateAttributes()
	if StressEventShock(-5, inn, nil, 0) != -5 {
		t.Fatal("non-positive shock should pass through unchanged")
	}
	sBase := StressEventShockWithEarned(20, inn, nil, nil, 0.1)
	sSurv := StressEventShockWithEarned(20, inn, nil, []string{EarnedResilientSurvivor}, 0.1)
	if math.Abs(sSurv-sBase*0.90) > 1e-6 {
		t.Fatalf("survivor resilience mismatch: base=%f surv=%f", sBase, sSurv)
	}
	if BandwidthOverloadStress(80, 100, inn, nil, 0) != 0 || BandwidthOverloadStress(200, 100, inn, nil, 0) <= 0 {
		t.Fatal("BandwidthOverloadStress bounds failed")
	}
	if SelfManagedBusinessBW(0, 0) <= 0 || SelfManagedBusinessBW(500, 2) <= SelfManagedBusinessBW(10, 1) || GMManagedBusinessBW(0) != 8 {
		t.Fatal("Business BW helpers failed")
	}

	bwKids, stKids := ComputeChildBurden([]int{-1, 2, 18, 50, 100, 180, 250}, true, true, ChildCareDaycare)
	if bwKids <= 0 || bwKids > 40 || stKids <= 0 || stKids > 36 {
		t.Fatalf("ComputeChildBurden daycare got bw=%d st=%f", bwKids, stKids)
	}
	bwNanny, _ := ComputeChildBurden([]int{2, 24}, false, false, ChildCareNanny)
	bwNone, _ := ComputeChildBurden([]int{2, 24}, false, false, "")
	if bwNanny >= bwNone {
		t.Fatalf("nanny BW (%d) should be less than unassisted (%d)", bwNanny, bwNone)
	}
	if ComputeChildUpkeepMonthly(0, []int{12}, "USA", "") != 0 || ComputeChildUpkeepMonthly(500_000, []int{250}, "USA", "") != 0 {
		t.Fatal("invalid upkeep inputs should return 0")
	}
	uDE := ComputeChildUpkeepMonthly(500_000, []int{12, 36, 96, 150, 180}, "DEU", ChildCareDaycare)
	uUS := ComputeChildUpkeepMonthly(500_000, []int{12, 36}, "USA", ChildCareNanny)
	uOther := ComputeChildUpkeepMonthly(500_000, []int{12}, "BRA", ChildCareDaycare)
	if uDE <= 0 || uUS <= 0 || uOther <= 0 {
		t.Fatalf("expected positive child upkeep: DE=%d US=%d BRA=%d", uDE, uUS, uOther)
	}

	// OngoingStressLoadWithBreakdown across childhood, incarcerated, retired, employed+biz+degree+unemployed+conscription+routineAlloc.
	if bd := OngoingStressLoadWithBreakdown(OngoingStressInput{AgeYears: 3}); bd.Output.WorkLifeAmbient != 4.0 {
		t.Fatalf("toddler ambient=%f want 4", bd.Output.WorkLifeAmbient)
	}
	if bd := OngoingStressLoadWithBreakdown(OngoingStressInput{AgeYears: 10, SchoolStatus: SchoolStatusEnrolled, Focus: kernel.FocusGrindCareer, ActiveSideHustle: true, SocialSupportContacts: 2}); bd.Output.WorkLifeAmbient != 20.0 {
		t.Fatalf("primary school ambient=%f want 20", bd.Output.WorkLifeAmbient)
	}
	if bd := OngoingStressLoadWithBreakdown(OngoingStressInput{AgeYears: 15, SchoolStatus: SchoolStatusNotEnrolled}); bd.Output.WorkLifeAmbient != 6.0 {
		t.Fatalf("out-of-school minor ambient=%f want 6", bd.Output.WorkLifeAmbient)
	}

	// Incarcerated floor vs higher trauma floor + emergency housing.
	bdInc := OngoingStressLoadWithBreakdown(OngoingStressInput{
		AgeYears: 30, LegalStatus: LegalStatusIncarcerated, EmergencyHousing: true, ShelterStage: ShelterRoughSleeping,
		Retired: true, LiquidRunwayMonths: 150,
	})
	if bdInc.Output.NonSuppressibleFloor <= 62.0 {
		t.Fatalf("incarcerated + emergency floor = %f, want > 62", bdInc.Output.NonSuppressibleFloor)
	}

	// Complex adult workload exercising businesses, cofounder relief, GM firms, concurrent switch, degree, lifestyle, housing, overcrowding, routineAlloc, arrears, indicted, conscription, LDR.
	alloc := [6]uint8{30, 20, 15, 15, 10, 10}
	bdFull := OngoingStressLoadWithBreakdown(OngoingStressInput{
		AgeYears:                   34,
		Employed:                   true,
		CareerRung:                 6,
		CareerBranch:               BranchManagement,
		SelfManagedBizCount:        2,
		SelfManagedHeadcounts:      []int{25, 10},
		SelfManagedCofounderRelief: []float64{0.45, 0.50},
		GMManagedBizCount:          8,
		BizDistressCount:           1,
		BizRivalReactionCount:      1,
		BizDebtCount:               1,
		ActiveSideHustle:           true,
		EnrolledDegree:             "mba",
		HasMinor:                   true,
		JobSearchActive:            true,
		SelfRentalCount:            1,
		VacantRentalCount:          1,
		AgencyRentalCount:          1,
		LifestyleTier:              LifestyleFrugal,
		HousingMode:                HousingRoommates,
		OvercrowdedSlots:           2,
		RoutineAlloc:               &alloc,
		UpkeepShortfall:            true,
		HasArrears:                 true,
		LegalStatus:                LegalStatusIndicted,
		Conscripted:                true,
		ConscriptionHarshness:      1.2,
		LDRActive:                  true,
		MinorChildAgesMonths:       []int{24},
		ActiveTraumas:              []StressTrauma{{ID: "t1", InitialLoad: 15, HalfLifeMo: 6, StartTick: 0, ExpiresTick: 24}},
		Tick:                       2,
	})
	if bdFull.Output.EffectiveTarget <= 50 || bdFull.Output.BusinessBW <= 0 || bdFull.Output.ConcurrentSwitchBW <= 0 {
		t.Fatalf("unexpected full adult stress breakdown: %+v", bdFull.Output)
	}

	// Cover remaining rung, GM-only distress, unemployed stigma tiers, housing/lifestyle variants, focus modes, conscription modes.
	for _, in := range []OngoingStressInput{
		{AgeYears: 28, Employed: true, CareerRung: 5, GMManagedBizCount: 3, BizDistressCount: 1, BizRivalReactionCount: 1, LifestyleTier: LifestyleComfortable, HousingMode: HousingParents, Focus: kernel.FocusUpskill, Conscripted: true, ConscriptionWeekend: true},
		{AgeYears: 28, Employed: true, CareerRung: 4, GMManagedBizCount: 1, LifestyleTier: LifestyleLuxury, HousingMode: HousingRent, HousingTier: TierFamily, Focus: kernel.FocusNetwork, Conscripted: true, ConscriptionCivilian: true},
		{AgeYears: 28, Employed: true, CareerRung: 3, LifestyleTier: LifestyleUltra, HousingMode: HousingOwnedPrimary, HousingTier: TierPenthouse, Focus: kernel.FocusScoutDeals, Conscripted: true},
		{AgeYears: 28, Employed: true, CareerRung: 1, SelfManagedBizCount: 1, HousingMode: HousingCamperVan, HousingTier: TierStudio, OvercrowdedSlots: 1, Focus: kernel.FocusRecover},
		{AgeYears: 68, Retired: true, LiquidRunwayMonths: 24, Focus: kernel.FocusGrindCareer},
		{AgeYears: 30, UnemployedMonths: 14, LiquidRunwayMonths: 18, JobSearchActive: true},
		{AgeYears: 30, UnemployedMonths: 7},
		{AgeYears: 30, UnemployedMonths: 4},
		{AgeYears: 30, UnemployedMonths: 1},
	} {
		out := OngoingStressLoad(in)
		rf := ComputeRecoveryFloor(out)
		if rf < out.NonSuppressibleFloor || rf > out.EffectiveTarget {
			t.Fatalf("ComputeRecoveryFloor %f violated [%f, %f]", rf, out.NonSuppressibleFloor, out.EffectiveTarget)
		}
	}

	// ComputeStressHealthWear & ComputeEmergencyHousingHealthWear all bands.
	if ComputeStressHealthWear(20, 98, true, 1.0) != 0 || ComputeStressHealthWear(80, 50, false, 1.0) != 0 {
		t.Fatal("stress health wear zero guards failed")
	}
	w95 := ComputeStressHealthWear(80, 96, true, 1.0)
	w85 := ComputeStressHealthWear(80, 86, true, 1.0)
	wBO := ComputeStressHealthWear(80, 60, true, 1.0)
	w70 := ComputeStressHealthWear(80, 72, false, 1.0)
	if !(w95 < w85 && w85 < wBO && wBO < w70 && w70 < 0) {
		t.Fatalf("stress wear ordering broken: %f %f %f %f", w95, w85, wBO, w70)
	}
	if ComputeEmergencyHousingHealthWear(12, ShelterRoughSleeping, WelfareMinimalInformal) != 0 {
		t.Fatal("emergency housing floor 12 failed")
	}
	if ComputeEmergencyHousingHealthWear(20, "", WelfareMinimalInformal) >= 0 {
		t.Fatal("expected negative health wear at 20 HP")
	}

	// BereavementShockParams every relation kind.
	for _, tc := range []struct {
		rel        string
		tAge, aAge int
		str        float64
		wantPos    bool
	}{
		{kernel.RelChild, 10, 40, 20, true},
		{kernel.RelChild, 25, 55, 80, true},
		{kernel.RelSpouse, 40, 40, 20, true},
		{kernel.RelParent, 50, 14, 70, true},
		{kernel.RelParent, 80, 50, 70, true},
		{kernel.RelSibling, 40, 40, 60, true},
		{kernel.RelGrandparent, 80, 20, 60, true},
		{kernel.RelFriend, 30, 30, 40, false},
		{kernel.RelFriend, 30, 30, 75, true},
		{kernel.RelAuntUncle, 60, 30, 50, true},
		{kernel.RelCousin, 30, 30, 50, true},
		{"unknown_rel", 30, 30, 80, false},
	} {
		acute, tr := BereavementShockParams(tc.rel, tc.tAge, tc.aAge, tc.str, 100, 9)
		if tc.wantPos && (acute <= 0 || tr.InitialLoad <= 0) {
			t.Fatalf("expected positive bereavement for %s, got %f %+v", tc.rel, acute, tr)
		}
		if !tc.wantPos && (acute != 0 || tr.ID != "") {
			t.Fatalf("expected zero bereavement for %s, got %f %+v", tc.rel, acute, tr)
		}
	}
}
