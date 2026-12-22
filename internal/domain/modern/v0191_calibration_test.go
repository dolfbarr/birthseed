package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
)

func TestV0191EducationAndSchoolGapCalibration(t *testing.T) {
	t.Parallel()

	// Gap-scaled OECD/Eurostat/NCES enrollment keeps bottom-wealth primary >= 95% in low-gap countries
	// while preserving steep poverty stratification in high-gap countries.
	for _, tc := range []struct {
		iso     string
		rate    float64
		childLb float64
	}{
		{"USA", 0.99, 0.01},
		{"DEU", 0.99, 0.01},
		{"JPN", 0.99, 0.01},
		{"SGP", 0.99, 0.01},
	} {
		p := modern.PrimaryEnrollChance(tc.rate, modern.FamilyClassExtremePoverty, tc.childLb, modern.ChildSchoolPublic)
		if p < 0.95 {
			t.Fatalf("%s low-wealth public primary fell below 95%%: %.4f", tc.iso, p)
		}
	}

	ngaExt := modern.PrimaryEnrollChance(0.68, modern.FamilyClassExtremePoverty, 0.31, modern.ChildSchoolPublic)
	ngaWork := modern.PrimaryEnrollChance(0.68, modern.FamilyClassWorkingClass, 0.31, modern.ChildSchoolPublic)
	ngaMid := modern.PrimaryEnrollChance(0.68, modern.FamilyClassMiddleClass, 0.31, modern.ChildSchoolPublic)
	ngaAff := modern.PrimaryEnrollChance(0.68, modern.FamilyClassAffluent, 0.31, modern.ChildSchoolPublic)
	ngaUlt := modern.PrimaryEnrollChance(0.68, modern.FamilyClassUltraWealthy, 0.31, modern.ChildSchoolPublic)
	if !(ngaExt < ngaWork && ngaWork < ngaMid && ngaMid < ngaAff && ngaAff < ngaUlt) {
		t.Fatalf("expected NGA primary wealth gradient: %.3f < %.3f < %.3f < %.3f < %.3f", ngaExt, ngaWork, ngaMid, ngaAff, ngaUlt)
	}
	if ngaExt > 0.45 || ngaAff < 0.85 {
		t.Fatalf("unexpected NGA endpoints: ext=%.3f aff=%.3f", ngaExt, ngaAff)
	}
	if defP := modern.PrimaryEnrollChance(-1, "unknown", 0, modern.ChildSchoolPublic); math.Abs(defP-0.92) > 1e-6 {
		t.Fatalf("expected default primary fallback ~0.92, got %.4f", defP)
	}

	secPrim := modern.SecondaryEnrollChance(0.85, modern.FamilyClassMiddleClass, 0.05, modern.ChildSchoolTutored, true)
	secNoPrim := modern.SecondaryEnrollChance(0.85, modern.FamilyClassMiddleClass, 0.05, modern.ChildSchoolTutored, false)
	if secNoPrim >= secPrim {
		t.Fatalf("expected uncompleted primary to lower secondary enrollment: noPrim=%.3f prim=%.3f", secNoPrim, secPrim)
	}

	// Annual degree dropout covers all 6 degree tiers + focus/work/stress/tier/trait modifiers.
	inn := modern.DefaultInnateAttributes()
	bsBase := modern.AnnualDegreeDropoutHazard(modern.DegreeBachelors, 44, 30, inn, nil, false, modern.UniTier3StandardRegional, false)
	phdBase := modern.AnnualDegreeDropoutHazard(modern.DegreePhD, 66, 35, inn, nil, false, modern.UniTier3StandardRegional, false)
	vocBase := modern.AnnualDegreeDropoutHazard(modern.DegreeVocational, 28, 25, inn, nil, false, modern.UniTier3StandardRegional, false)
	msBase := modern.AnnualDegreeDropoutHazard(modern.DegreeMasters, 56, 25, inn, nil, false, modern.UniTier2NationalFlagship, false)
	mbaBase := modern.AnnualDegreeDropoutHazard(modern.DegreeMBA, 58, 25, inn, nil, false, modern.UniTier1GlobalElite, true)
	profBase := modern.AnnualDegreeDropoutHazard(modern.DegreeProfessional, 60, 25, inn, nil, false, modern.UniTier2NationalFlagship, false)
	otherBase := modern.AnnualDegreeDropoutHazard("custom", 40, 82, modern.InnateAttributes{Intellect: 7, Willpower: 7}, []string{modern.CongSlowLearner}, true, modern.UniTier4OpenUnderresourced, false)
	prodigyLow := modern.AnnualDegreeDropoutHazard(modern.DegreeBachelors, 65, 20, modern.InnateAttributes{Intellect: 16, Willpower: 16}, []string{modern.CongProdigy}, false, modern.UniTier1GlobalElite, true)

	if bs4y := math.Pow(1.0-bsBase, 4); bs4y < 0.58 || bs4y > 0.75 {
		t.Fatalf("BS 4y completion %.3f outside [0.58, 0.75] (ann=%.4f)", bs4y, bsBase)
	}
	if phd4y := math.Pow(1.0-phdBase, 4); phd4y < 0.50 || phd4y > 0.65 {
		t.Fatalf("PhD 4y completion %.3f outside [0.50, 0.65] (ann=%.4f)", phd4y, phdBase)
	}
	if !(prodigyLow < bsBase && mbaBase < vocBase && profBase < otherBase && msBase < otherBase) {
		t.Fatalf("unexpected degree dropout ordering: prodigy=%.3f mba=%.3f prof=%.3f ms=%.3f bs=%.3f voc=%.3f highStressWork=%.3f",
			prodigyLow, mbaBase, profBase, msBase, bsBase, vocBase, otherBase)
	}
}

func TestV0191CareerEPLLayoffsAndPromotionRungDecay(t *testing.T) {
	t.Parallel()

	inn := modern.DefaultInnateAttributes()
	p1 := modern.PromotionChanceForRung(1, 82, 36, inn, nil, 0, true)
	p2 := modern.PromotionChanceForRung(2, 82, 36, inn, nil, 0, true)
	p3 := modern.PromotionChanceForRung(3, 82, 36, inn, nil, 0, true)
	p4 := modern.PromotionChanceForRung(4, 82, 36, inn, nil, 0, true)
	if !(p1 > p2 && p2 > p3 && p3 > p4 && p4 > 0) {
		t.Fatalf("expected strict monotonic promotion decay L1>L2>L3>L4: %.4f > %.4f > %.4f > %.4f", p1, p2, p3, p4)
	}
	if pLow := modern.PromotionChanceForRung(1, 60, 36, inn, nil, 0, true); pLow >= p1 || pLow > 0.08 {
		t.Fatalf("expected low smooth sigmoid promo chance at perf=60, got %.4f (p1=%.4f)", pLow, p1)
	}

	// BLS JOLTS US healthy baseline (~8%-16%/yr) & OECD EPL inverse strictness hazard ordering (DEU < JPN < GBR < USA).
	usMonth := modern.LayoffHazardWithRoleAndEPL(0.04, 0, 2, 0.03, 0.45, 68, inn, nil)
	usAnnual := 1.0 - math.Pow(1.0-usMonth, 12)
	if usAnnual < 0.08 || usAnnual > 0.16 {
		t.Fatalf("US healthy annual layoff %.3f outside [0.08, 0.16]", usAnnual)
	}
	gbrMonth := modern.LayoffHazardWithRoleAndEPL(0.04, 0, 2, 0.03, 0.75, 68, inn, nil)
	jpnMonth := modern.LayoffHazardWithRoleAndEPL(0.04, 0, 2, 0.03, 1.35, 68, inn, nil)
	deuMonth := modern.LayoffHazardWithRoleAndEPL(0.04, 0, 2, 0.03, 1.45, 68, inn, nil)
	if !(deuMonth < jpnMonth && jpnMonth < gbrMonth && gbrMonth < usMonth) {
		t.Fatalf("expected OECD EPL hazard ordering DEU < JPN < GBR < USA: %.5f < %.5f < %.5f < %.5f",
			deuMonth, jpnMonth, gbrMonth, usMonth)
	}

	lowPerf := modern.LayoffHazardWithRoleAndEPL(0.04, 0, 2, 0.03, 0.0, 40, inn, nil)
	highPerf := modern.LayoffHazardWithRoleAndEPL(0.04, 0, 2, 0.03, 0.45, 88, inn, nil)
	distressedSenior := modern.LayoffHazardWithRoleAndEPL(0.16, 3, 5, 0.045, 0.45, 68, inn, nil)
	if !(highPerf < usMonth && lowPerf > usMonth && distressedSenior > lowPerf) {
		t.Fatalf("unexpected EPL layoff sensitivity: highPerf=%.5f base=%.5f lowPerf=%.5f distressed=%.5f",
			highPerf, usMonth, lowPerf, distressedSenior)
	}
}

func TestV0191BusinessSurvivalAndRentalVacancy(t *testing.T) {
	t.Parallel()

	inn := modern.DefaultInnateAttributes()
	// Verify BLS BED 1y & 5y startup survival curves (neutral consumer baseline).
	surv1y := 1.0
	for m := 0; m < 12; m++ {
		h := modern.MonthlyBusinessFailureHazard(m, "consumer", 0.02, false, 1.0, 50, inn, nil, 0, false, 2.5)
		surv1y *= (1.0 - h)
	}
	surv5y := surv1y
	for m := 12; m < 60; m++ {
		h := modern.MonthlyBusinessFailureHazard(m, "consumer", 0.02, false, 1.0, 50, inn, nil, 0, false, 2.5)
		surv5y *= (1.0 - h)
	}
	if surv1y < 0.72 || surv1y > 0.85 {
		t.Fatalf("startup 1y survival %.3f outside [0.72, 0.85]", surv1y)
	}
	if surv5y < 0.42 || surv5y > 0.56 {
		t.Fatalf("startup 5y survival %.3f outside [0.42, 0.56]", surv5y)
	}

	hMatureSafe := modern.MonthlyBusinessFailureHazard(72, "healthcare", 0.04, true, 1.4, 75, modern.InnateAttributes{Intellect: 15}, []string{modern.CongProdigy}, 0, false, 10.0)
	hRiskyCrisis := modern.MonthlyBusinessFailureHazard(6, "tech", -0.05, false, 0.75, 35, inn, nil, 3, true, 0.5)
	hLegal := modern.MonthlyBusinessFailureHazard(20, "legal", 0.02, false, 1.0, 60, inn, nil, 0, false, 3.0)
	hEnergy := modern.MonthlyBusinessFailureHazard(30, "energy", 0.02, false, 1.0, 60, inn, nil, 0, false, 3.0)
	hDefense := modern.MonthlyBusinessFailureHazard(40, "defense", 0.02, false, 1.0, 60, inn, nil, 0, false, 3.0)
	if !(hMatureSafe < hLegal && hLegal < hRiskyCrisis && hEnergy < hRiskyCrisis && hDefense < hRiskyCrisis) {
		t.Fatalf("unexpected sector/runway failure ordering: safe=%.5f legal=%.5f energy=%.5f def=%.5f crisis=%.5f",
			hMatureSafe, hLegal, hEnergy, hDefense, hRiskyCrisis)
	}

	vacBase := modern.ComputeLeaseTurnoverProb(0.04, 1.0, 90, modern.PropClassResidential, false, false)
	vacCheap := modern.ComputeLeaseTurnoverProb(0.04, 0.85, 90, modern.PropClassResidential, false, false)
	vacBadRetailBust := modern.ComputeLeaseTurnoverProb(0.10, 1.10, 40, modern.PropClassRetail, true, false)
	vacWarehouseWar := modern.ComputeLeaseTurnoverProb(0.04, 1.0, 80, modern.PropClassWarehouse, false, true)
	if !(vacCheap < vacBase && vacBase < vacWarehouseWar && vacWarehouseWar < vacBadRetailBust) {
		t.Fatalf("unexpected lease turnover ordering: cheap=%.3f base=%.3f wh=%.3f bust=%.3f",
			vacCheap, vacBase, vacWarehouseWar, vacBadRetailBust)
	}
}
