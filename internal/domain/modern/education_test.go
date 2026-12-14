package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestSchoolEnrollmentProbabilitiesAndPlans(t *testing.T) {
	t.Parallel()

	// Schooling disparity: Germany high-income vs Nigeria bottom-income with child labour pressure.
	deuTop := modern.PrimaryEnrollChance(0.99, "top", 0.01, modern.ChildSchoolPublic)
	ngaLow := modern.PrimaryEnrollChance(0.68, "bottom", 0.31, modern.ChildSchoolPublic)
	ngaPriv := modern.PrimaryEnrollChance(0.68, "bottom", 0.31, modern.ChildSchoolPrivate)
	if deuTop <= 0.95 || ngaLow >= 0.60 || ngaPriv <= ngaLow+0.20 {
		t.Fatalf("unexpected primary enroll probs: deuTop=%.3f ngaLow=%.3f ngaPriv=%.3f", deuTop, ngaLow, ngaPriv)
	}
	if modern.PrimaryEnrollChance(0, "middle", 0, modern.ChildSchoolTutored) <= 0.90 {
		t.Fatal("expected zero countryRate fallback + tutored boost > 0.90")
	}

	secComp := modern.SecondaryEnrollChance(0.54, "middle", 0.31, modern.ChildSchoolPublic, true)
	secNoPrim := modern.SecondaryEnrollChance(0.54, "middle", 0.31, modern.ChildSchoolPublic, false)
	if secNoPrim >= secComp-0.20 || secNoPrim < 0.15 {
		t.Fatalf("expected missing primary to sharply lower secondary enroll without reaching 0: comp=%.3f noPrim=%.3f", secComp, secNoPrim)
	}
	if modern.SecondaryEnrollChance(0, "top", 0, modern.ChildSchoolPrivate, true) < 0.95 {
		t.Fatal("expected high secondary enroll for top/private fallback")
	}
	if modern.SecondaryEnrollChance(0.88, "bottom", 0.10, modern.ChildSchoolTutored, true) <= 0 {
		t.Fatal("expected positive secondary enroll")
	}

	for _, tr := range []string{modern.TrackSTEM, modern.TrackEconomics, modern.TrackHumanities, modern.TrackTrades, modern.TrackAthletics} {
		if !modern.IsValidSecondaryTrack(tr) {
			t.Fatalf("expected valid track %q", tr)
		}
	}
	if modern.IsValidSecondaryTrack("magic") {
		t.Fatal("expected invalid track rejected")
	}
	for _, pl := range []string{modern.ChildSchoolPublic, modern.ChildSchoolTutored, modern.ChildSchoolPrivate} {
		if !modern.IsValidChildSchoolPlan(pl) {
			t.Fatalf("expected valid child plan %q", pl)
		}
	}
	if modern.IsValidChildSchoolPlan("invalid") {
		t.Fatal("expected invalid child plan rejected")
	}
	if !(modern.ChildSchoolPlanCostMult(modern.ChildSchoolPublic) < modern.ChildSchoolPlanCostMult(modern.ChildSchoolTutored) &&
		modern.ChildSchoolPlanCostMult(modern.ChildSchoolTutored) < modern.ChildSchoolPlanCostMult(modern.ChildSchoolPrivate)) {
		t.Fatal("expected monotonic child school plan cost ordering")
	}
	if !(modern.ChildSchoolPlanEduBonus(modern.ChildSchoolPublic) < modern.ChildSchoolPlanEduBonus(modern.ChildSchoolTutored) &&
		modern.ChildSchoolPlanEduBonus(modern.ChildSchoolTutored) < modern.ChildSchoolPlanEduBonus(modern.ChildSchoolPrivate)) {
		t.Fatal("expected monotonic child school plan edu bonus ordering")
	}
}

func TestDegreesScholarshipsPromotionLayoffAndCategories(t *testing.T) {
	t.Parallel()

	for _, tier := range []string{modern.DegreeVocational, modern.DegreeBachelors, modern.DegreeMBA, modern.DegreePhD} {
		spec, ok := modern.DegreeSpecFor(tier)
		if !ok || spec.DurationMonths <= 0 || spec.TuitionUSD <= 0 {
			t.Fatalf("invalid degree spec for %q: ok=%v spec=%+v", tier, ok, spec)
		}
		b, e, a, te, l := modern.DegreeAdmissionOdds(spec, 65, modern.InnateAttributes{Intellect: 14, Luck: 12}, []string{modern.CongProdigy}, 0.72, []string{modern.DegreeBachelors})
		if b <= 0 || e < -0.35 || a <= 0 || te <= 0 || l <= 0 {
			t.Fatalf("unexpected admission odds for %q: base=%.2f edu=%.2f apt=%.2f tert=%.2f luck=%.2f", tier, b, e, a, te, l)
		}
	}
	if _, ok := modern.DegreeSpecFor("unknown"); ok {
		t.Fatal("expected unknown degree tier to return false")
	}
	// Sports talent bachelor boost + missing prerequisite penalty + default tertiary fallback.
	bsSpec, _ := modern.DegreeSpecFor(modern.DegreeBachelors)
	_, _, aptSports, _, _ := modern.DegreeAdmissionOdds(bsSpec, 50, modern.DefaultInnateAttributes(), []string{modern.CongSportsTalent}, 0, nil)
	if aptSports <= 0 {
		t.Fatalf("expected athletic admission boost for bachelors, got %.2f", aptSports)
	}
	phdSpec, _ := modern.DegreeSpecFor(modern.DegreePhD)
	_, eduNoBS, _, _, _ := modern.DegreeAdmissionOdds(phdSpec, 64, modern.DefaultInnateAttributes(), nil, 0.50, nil)
	_, eduWithBS, _, _, _ := modern.DegreeAdmissionOdds(phdSpec, 64, modern.DefaultInnateAttributes(), nil, 0.50, []string{modern.DegreeBachelors})
	if eduNoBS >= eduWithBS {
		t.Fatalf("expected missing bachelors prerequisite to reduce PhD edu delta: noBS=%.2f withBS=%.2f", eduNoBS, eduWithBS)
	}
	_, _, _, _, _ = modern.DegreeAdmissionOdds(modern.DegreeSpec{Tier: "custom"}, 50, modern.DefaultInnateAttributes(), nil, 0.5, nil)

	if modern.ScholarshipDiscount(modern.DefaultInnateAttributes(), []string{modern.CongProdigy}, 40, 42) != 1.0 {
		t.Fatal("expected full scholarship for prodigy")
	}
	if modern.ScholarshipDiscount(modern.DefaultInnateAttributes(), []string{modern.CongSportsTalent}, 40, 42) != 0.50 {
		t.Fatal("expected 50% scholarship for sports_talent")
	}
	if modern.ScholarshipDiscount(modern.DefaultInnateAttributes(), nil, 45, 42) != 0.0 {
		t.Fatal("expected no scholarship for average baseline")
	}
	if !modern.HasDegree([]string{modern.DegreePhD}, modern.DegreePhD) || modern.HasDegree(nil, modern.DegreePhD) {
		t.Fatal("unexpected HasDegree result")
	}

	// Ladder transitions across all tracks including Scientist track.
	for _, cid := range []string{
		"it_support_tech", "junior_developer", "software_engineer", "staff_engineer",
		"bank_teller", "junior_analyst", "financial_associate", "finance_director",
		"research_assistant", "postdoc_researcher", "principal_investigator",
		"field_technician", "plant_engineer",
		"retail_associate", "store_manager",
		"property_manager", "defense_engineer",
	} {
		step, ok := modern.NextCareerRung(cid)
		if !ok || step.NextCareerID == "" || step.NextWageMult <= 0 {
			t.Fatalf("expected valid next rung for %q, got ok=%v step=%+v", cid, ok, step)
		}
	}
	if _, ok := modern.NextCareerRung("lab_director"); ok {
		t.Fatal("expected top rung lab_director to have no next rung")
	}

	if modern.PromotionChance(60, 36, modern.DefaultInnateAttributes(), nil, 0, true) != 0 {
		t.Fatal("expected zero promotion chance when perf < 72")
	}
	pHigh := modern.PromotionChance(88, 36, modern.InnateAttributes{Charisma: 16, Intellect: 15, Luck: 14}, nil, 0, true)
	pDist := modern.PromotionChance(88, 36, modern.DefaultInnateAttributes(), nil, 2, false)
	if pHigh <= pDist || pHigh > 0.90 || pDist < 0.05 {
		t.Fatalf("unexpected promotion chances: high=%.3f distressed=%.3f", pHigh, pDist)
	}

	if modern.LayoffHazard(0.05, 0, 2, modern.DefaultInnateAttributes(), nil) != 0 {
		t.Fatal("expected zero layoff hazard in healthy firm + low unemp")
	}
	lhJunior := modern.LayoffHazard(0.14, 3, 2, modern.DefaultInnateAttributes(), nil)
	lhSenior := modern.LayoffHazard(0.14, 3, 5, modern.DefaultInnateAttributes(), nil)
	if lhJunior <= 0 || lhSenior >= lhJunior {
		t.Fatalf("expected positive layoff hazard with senior cushion: junior=%.3f senior=%.3f", lhJunior, lhSenior)
	}

	if modern.OpportunityCategory("headhunter_pitch") != modern.OppCatCareer ||
		modern.OpportunityCategory("uni_scholarship") != modern.OppCatUniversity ||
		modern.OpportunityCategory("cofounder_pitch") != modern.OppCatBusiness ||
		modern.OpportunityCategory("expat_posting") != modern.OppCatLife {
		t.Fatal("unexpected opportunity category mapping")
	}
}

func TestCareerProgressionRungCapAndDegreeGating(t *testing.T) {
	t.Parallel()

	// Unemployed (currentRung == 0) with NO degrees must NEVER receive L3+ or degree-gated roles.
	degreeGated := map[string]bool{
		"postdoc_researcher":     true,
		"principal_investigator": true,
		"lab_director":           true,
		"finance_director":       true,
		"vp_finance":             true,
		"senior_plant_engineer":  true,
		"defense_director":       true,
		"regional_director":      true,
	}
	for _, tier := range []string{modern.OppTierLikely, modern.OppTierStretch, modern.OppTierDream} {
		for salt := 0; salt < 20; salt++ {
			role := modern.PickRoleForProgression(85, nil, 0, tier, salt)
			if degreeGated[role] {
				t.Fatalf("unqualified candidate (rung 0, no degrees) offered degree-gated role %q for tier %s", role, tier)
			}
		}
	}
	if role := modern.PickOpportunityRole(40, nil, modern.OppTierLikely, 3); role == "" || degreeGated[role] {
		t.Fatalf("unexpected PickOpportunityRole output: %q", role)
	}

	// BuildJobSearchBoard with currentRung == 0 & no degrees must contain 0 degree-gated or L3+ roles, and exclude field_technician when lame.
	rng := kernel.NewRNG(77, 1)
	boardNoDeg := modern.BuildJobSearchBoard(80, nil, []string{modern.CongLame}, 0, rng)
	if len(boardNoDeg) == 0 {
		t.Fatal("expected non-empty job search board for rung 0")
	}
	for _, id := range boardNoDeg {
		if id == "field_technician" {
			t.Fatal("expected field_technician excluded for lame character")
		}
		if degreeGated[id] {
			t.Fatalf("expected degree-gated role %q excluded from rung-0 no-degree board: %v", id, boardNoDeg)
		}
	}

	// Senior character (currentRung == 3) with PhD + MBA + Bachelors can unlock senior/director vacancies.
	boardPhD := modern.BuildJobSearchBoard(90, []string{modern.DegreeBachelors, modern.DegreeMBA, modern.DegreePhD}, nil, 3, kernel.NewRNG(88, 2))
	if len(boardPhD) < 3 {
		t.Fatalf("expected rich senior job search board, got %v", boardPhD)
	}
	// Verify PickRoleForProgression Dream tier for senior PhD returns valid role.
	if seniorRole := modern.PickRoleForProgression(90, []string{modern.DegreeBachelors, modern.DegreePhD}, 3, modern.OppTierDream, 1); seniorRole == "" {
		t.Fatal("expected senior PhD dream role")
	}
}

func TestFamilyClass5TierEnrollmentWeights(t *testing.T) {
	t.Parallel()

	pExt := modern.PrimaryEnrollChance(0.72, modern.FamilyClassExtremePoverty, 0.30, modern.ChildSchoolPublic)
	pWork := modern.PrimaryEnrollChance(0.72, modern.FamilyClassWorkingClass, 0.30, modern.ChildSchoolPublic)
	pMid := modern.PrimaryEnrollChance(0.72, modern.FamilyClassMiddleClass, 0.30, modern.ChildSchoolPublic)
	pAff := modern.PrimaryEnrollChance(0.72, modern.FamilyClassAffluent, 0.30, modern.ChildSchoolPublic)
	pUltra := modern.PrimaryEnrollChance(0.72, modern.FamilyClassUltraWealthy, 0.30, modern.ChildSchoolPublic)
	if !(pExt < pWork && pWork < pMid && pMid < pAff && pAff < pUltra) {
		t.Fatalf("expected strict 5-tier PrimaryEnrollChance monotonicity: %.3f < %.3f < %.3f < %.3f < %.3f", pExt, pWork, pMid, pAff, pUltra)
	}

	sExt := modern.SecondaryEnrollChance(0.80, modern.FamilyClassExtremePoverty, 0.30, modern.ChildSchoolPublic, true)
	sWork := modern.SecondaryEnrollChance(0.80, modern.FamilyClassWorkingClass, 0.30, modern.ChildSchoolPublic, true)
	sUltra := modern.SecondaryEnrollChance(0.80, modern.FamilyClassUltraWealthy, 0.30, modern.ChildSchoolPublic, true)
	if !(sExt < sWork && sWork < sUltra) {
		t.Fatalf("expected strict 5-tier SecondaryEnrollChance ordering: %.3f < %.3f < %.3f", sExt, sWork, sUltra)
	}
}
