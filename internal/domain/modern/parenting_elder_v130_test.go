package modern_test

import (
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV130ParentingDomainHelpers(t *testing.T) {
	t.Parallel()

	if len(modern.AllChildFocuses()) != 7 {
		t.Fatalf("expected 7 focuses, got %d", len(modern.AllChildFocuses()))
	}
	for _, f := range modern.AllChildFocuses() {
		if modern.NormalizeChildFocus(f) != f {
			t.Fatalf("NormalizeChildFocus(%q) mismatch", f)
		}
		axes := modern.ChildFocusAxes(f)
		if axes[0] == "" || axes[1] == "" {
			t.Fatalf("empty focus axes for %q: %v", f, axes)
		}
		if modern.ChildFocusEduBonus(f) <= 0 {
			t.Fatalf("expected positive edu bonus for %q", f)
		}
	}
	if modern.NormalizeChildFocus("unknown") != modern.ChildFocusBalanced {
		t.Fatal("expected unknown focus -> balanced")
	}

	if len(modern.AllChildExtras()) != 6 {
		t.Fatalf("expected 6 extras, got %d", len(modern.AllChildExtras()))
	}
	for _, ex := range modern.AllChildExtras() {
		norm, ok := modern.NormalizeChildExtra(ex)
		if !ok || norm != ex {
			t.Fatalf("NormalizeChildExtra(%q) failed", ex)
		}
		axes := modern.ChildExtraAxes(ex)
		if axes[0] == "" || axes[1] == "" {
			t.Fatalf("empty extra axes for %q", ex)
		}
	}
	if _, ok := modern.NormalizeChildExtra("bogus"); ok {
		t.Fatal("expected bogus extra rejected")
	}
	if axes := modern.ChildExtraAxes("unknown"); axes[0] == "" {
		t.Fatal("expected fallback extra axes")
	}
	if c := modern.ChildExtraMonthlyCostLocal(0); c != 100 {
		t.Fatalf("expected floor 100, got %d", c)
	}
	if c := modern.ChildExtraMonthlyCostLocal(400_000); c != 10_000 {
		t.Fatalf("expected 2.5%% of 400000 = 10000, got %d", c)
	}

	for _, mk := range modern.AllParentMentorKinds() {
		norm, ok := modern.NormalizeParentMentorKind(mk)
		if !ok || norm != mk {
			t.Fatalf("NormalizeParentMentorKind(%q) failed", mk)
		}
		axes := modern.ParentMentorAxes(mk)
		if axes[0] == "" || axes[1] == "" {
			t.Fatalf("empty mentor axes for %q", mk)
		}
	}
	if _, ok := modern.NormalizeParentMentorKind("nope"); ok {
		t.Fatal("expected invalid mentor kind rejected")
	}

	if modern.NormalizeCrossroadsChoice("uni_prep") != modern.CrossroadsUniPrep ||
		modern.NormalizeCrossroadsChoice("apprenticeship") != modern.CrossroadsTradeApp ||
		modern.NormalizeCrossroadsChoice("gap_year") != modern.CrossroadsGapYear ||
		modern.NormalizeCrossroadsChoice("workforce_entry") != modern.CrossroadsWorkforce ||
		modern.NormalizeCrossroadsChoice("x") != modern.CrossroadsUndecided {
		t.Fatal("NormalizeCrossroadsChoice mismatch")
	}
	if modern.NormalizeCoFundMode("partial") != modern.CoFundPartial ||
		modern.NormalizeCoFundMode("full") != modern.CoFundFull ||
		modern.NormalizeCoFundMode("") != modern.CoFundNone {
		t.Fatal("NormalizeCoFundMode mismatch")
	}
	if modern.NormalizePetCustodyPolicy("rehome_shelter") != modern.PetCustodyRehome ||
		modern.NormalizePetCustodyPolicy("keep_with_retiree") != modern.PetCustodyStayRetiree ||
		modern.NormalizePetCustodyPolicy("") != modern.PetCustodyTransferHeir {
		t.Fatal("NormalizePetCustodyPolicy mismatch")
	}

	var pc modern.PersonComponent
	dev := modern.EnsureChildDev(&pc)
	if dev.Focus != modern.ChildFocusBalanced || dev.ParentInvolvement != 55 {
		t.Fatalf("unexpected default ChildDev: %+v", dev)
	}
	if !modern.AddChildExtra(dev, modern.ExtraYouthSports) || !modern.AddChildExtra(dev, modern.ExtraMusicArts) {
		t.Fatal("expected adding 2 extras to succeed")
	}
	if modern.AddChildExtra(dev, modern.ExtraDebateModelUN) {
		t.Fatal("expected 3rd extra blocked by MaxChildExtracurriculars")
	}
	if !slices.IsSorted(dev.Extracurriculars) || !modern.HasChildExtra(dev, modern.ExtraMusicArts) {
		t.Fatalf("expected sorted extras containing music_arts, got %v", dev.Extracurriculars)
	}
	if !modern.RemoveChildExtra(dev, modern.ExtraMusicArts) || modern.RemoveChildExtra(dev, modern.ExtraMusicArts) {
		t.Fatal("expected RemoveChildExtra true once then false")
	}
	if modern.HasChildExtra(nil, modern.ExtraYouthSports) || modern.AddChildExtra(nil, modern.ExtraYouthSports) || modern.RemoveChildExtra(nil, modern.ExtraYouthSports) {
		t.Fatal("expected nil-safe extra helpers")
	}

	// Verify PickChildMajor, PickChildSecondaryTrack & SelectAdultChildCareer diverge meaningfully by aptitude + focus.
	stemChild := modern.PersonComponent{
		LatentAptitudes: modern.LatentAptitudes{Analytical: 19, Practical: 18, Verbal: 8, Aesthetic: 6, Kinesthetic: 9, Empathic: 7, Strategic: 11},
		SecondaryTrack:  modern.TrackSTEM,
		ChildDev:        &modern.ChildDevState{Focus: modern.ChildFocusSTEMCraft, Extracurriculars: []string{modern.ExtraRoboticsCoding}},
		Degrees:         []string{modern.DegreeBachelors},
		EarnedDegrees:   []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "computer_science", InstitutionTier: modern.UniTier1GlobalElite}},
		EnrolledUniTier: modern.UniTier1GlobalElite,
	}
	artsChild := modern.PersonComponent{
		LatentAptitudes: modern.LatentAptitudes{Analytical: 7, Practical: 7, Verbal: 18, Aesthetic: 19, Kinesthetic: 9, Empathic: 16, Strategic: 10},
		SecondaryTrack:  modern.TrackHumanities,
		ChildDev:        &modern.ChildDevState{Focus: modern.ChildFocusArtsCulture, Extracurriculars: []string{modern.ExtraMusicArts, modern.ExtraLanguageClub}},
		Degrees:         []string{modern.DegreeBachelors},
		EarnedDegrees:   []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "arts_media"}},
	}
	mStem := modern.PickChildMajor(stemChild, 1301, 10, 216)
	mArts := modern.PickChildMajor(artsChild, 1301, 11, 216)
	if mStem == mArts {
		t.Fatalf("expected distinct majors for STEM vs Arts child, both got %q", mStem)
	}
	if modern.PickChildSecondaryTrack(stemChild, 1301, 10, 144) != modern.TrackSTEM {
		t.Fatalf("expected STEM secondary track for STEM child")
	}
	if modern.PickChildSecondaryTrack(artsChild, 1301, 11, 144) != modern.TrackHumanities {
		t.Fatalf("expected Humanities secondary track for Arts child")
	}
	cStem := modern.SelectAdultChildCareer(stemChild, 80, 1301, 10, 240)
	cArts := modern.SelectAdultChildCareer(artsChild, 75, 1301, 11, 240)
	if cStem.CareerDefID == "retail_associate" || cArts.CareerDefID == "retail_associate" {
		t.Fatalf("expected non-fallback careers, got stem=%+v arts=%+v", cStem, cArts)
	}
	if cStem.TrackID == cArts.TrackID {
		t.Fatalf("expected distinct tracks for STEM vs Arts child, got %+v vs %+v", cStem, cArts)
	}
	// Exercise all focus + secondary track + extracurricular scoring branches deterministically.
	for i, f := range modern.AllChildFocuses() {
		tr := []string{modern.TrackSTEM, modern.TrackEconomics, modern.TrackHumanities, modern.TrackTrades, modern.TrackAthletics}[i%5]
		ex := modern.AllChildExtras()[i%len(modern.AllChildExtras())]
		chPC := modern.PersonComponent{
			SecondaryTrack: tr,
			ChildDev:       &modern.ChildDevState{Focus: f, Extracurriculars: []string{ex}},
		}
		if modern.PickChildMajor(chPC, 1302, kernel.EntityID(50+i), 216) == "" {
			t.Fatalf("empty major for focus %s", f)
		}
		if modern.PickChildSecondaryTrack(chPC, 1302, kernel.EntityID(50+i), 144) == "" {
			t.Fatalf("empty track for focus %s", f)
		}
		if modern.SelectAdultChildCareer(chPC, 55, 1302, kernel.EntityID(50+i), 240).CareerDefID == "" {
			t.Fatalf("empty career for focus %s", f)
		}
	}
	if modern.SelectAdultChildCareer(modern.PersonComponent{}, 10, 1303, 99, 240).CareerDefID == "" {
		t.Fatal("expected fallback career for low-edu child")
	}
}

func TestV130ElderCareDomainHelpers(t *testing.T) {
	t.Parallel()

	if modern.CareNeedTier(nil) != modern.CareNeedNone || modern.CareNeedRank(modern.CareNeedNone) != 0 {
		t.Fatal("expected nil autonomy -> CareNeedNone")
	}
	if modern.CareNeedTier(&modern.ElderAutonomyState{MobilityTier: modern.MobilityAssisted}) != modern.CareNeedLight {
		t.Fatal("expected MobilityAssisted -> light")
	}
	if modern.CareNeedTier(&modern.ElderAutonomyState{MobilityTier: modern.MobilityAssisted, CognitiveTier: modern.CognitiveMild}) != modern.CareNeedDaily {
		t.Fatal("expected Assisted+Mild -> daily")
	}
	if modern.CareNeedTier(&modern.ElderAutonomyState{MobilityTier: modern.MobilityHomebound, CognitiveTier: modern.CognitiveMemoryCare}) != modern.CareNeedFullTime {
		t.Fatal("expected Homebound+MemoryCare -> full_time")
	}
	if modern.CareNeedRank(modern.CareNeedFullTime) <= modern.CareNeedRank(modern.CareNeedDaily) {
		t.Fatal("expected monotonic CareNeedRank")
	}

	if !slices.Contains(modern.AllParentCareModes(), modern.ParentCareInHomeAide) {
		t.Fatal("expected in_home_aide in AllParentCareModes")
	}
	if modern.NormalizeParentCareMode("in_home_aide") != modern.ParentCareInHomeAide {
		t.Fatal("expected in_home_aide normalized")
	}
	if modern.ParentCareBandwidth(modern.ParentCareInHomeAide) != 3 {
		t.Fatal("expected 3 BW for in_home_aide")
	}
	if modern.ParentCareMonthlyCostLocal(modern.ParentCareInHomeAide, 100_000) != 26_000 {
		t.Fatal("expected 26% cost for in_home_aide")
	}
	if modern.ParentCareStressDelta(modern.ParentCareInHomeAide) != -0.8 {
		t.Fatal("expected -0.8 stress for in_home_aide")
	}

	// Sorted ParentCarePlans + legacy fallback.
	pc := modern.PersonComponent{ParentCareMode: modern.ParentCareHandsOn}
	if modern.GetParentCareMode(pc, 99) != modern.ParentCareHandsOn {
		t.Fatal("expected fallback to legacy ParentCareMode")
	}
	modern.SetParentCarePlan(&pc, modern.ParentCarePlan{ParentID: 50, Mode: modern.ParentCareInHomeAide})
	modern.SetParentCarePlan(&pc, modern.ParentCarePlan{ParentID: 20, Mode: modern.ParentCareFacility})
	modern.SetParentCarePlan(&pc, modern.ParentCarePlan{ParentID: 50, Mode: modern.ParentCareSiblingSplit})
	if len(pc.ParentCarePlans) != 2 || pc.ParentCarePlans[0].ParentID != 20 || pc.ParentCarePlans[1].ParentID != 50 {
		t.Fatalf("expected ParentID-sorted plans, got %+v", pc.ParentCarePlans)
	}
	if modern.GetParentCareMode(pc, 50) != modern.ParentCareSiblingSplit || pc.ParentCareMode != modern.ParentCareFacility {
		t.Fatalf("unexpected plan lookup or summary sync: %+v / %q", pc.ParentCarePlans, pc.ParentCareMode)
	}

	// Self care & multipliers.
	for _, sm := range modern.AllSelfElderCareModes() {
		if modern.NormalizeSelfElderCareMode(sm) != sm {
			t.Fatalf("NormalizeSelfElderCareMode(%q) failed", sm)
		}
		_ = modern.SelfElderCareQuality(sm, modern.CareNeedDaily)
		_ = modern.SelfElderCareMonthlyCostLocal(sm, &modern.ElderAutonomyState{CognitiveTier: modern.CognitiveMemoryCare}, 500_000)
	}
	if modern.PhysioMonthlyCostLocal(500_000) != 40_000 {
		t.Fatal("expected 8% physio cost")
	}
	if modern.ElderCareMortalityMult(0.95, modern.CareNeedFullTime) >= modern.ElderCareMortalityMult(0.10, modern.CareNeedFullTime) {
		t.Fatal("expected facility care to lower mortality hazard relative to none")
	}
	if modern.ElderCareHealthWearMult(0.95, modern.CareNeedFullTime) >= modern.ElderCareHealthWearMult(0.10, modern.CareNeedFullTime) {
		t.Fatal("expected facility care to lower health wear relative to none")
	}
	if modern.ParentCareBondDelta(modern.ParentCareHandsOn, modern.CareNeedDaily) <= 0 ||
		modern.ParentCareBondDelta(modern.ParentCareNone, modern.CareNeedDaily) >= 0 {
		t.Fatal("expected positive hands-on bond delta and negative neglect delta")
	}
	if modern.ParentCareBandwidthForNeed(modern.ParentCareHandsOn, modern.CareNeedFullTime) != 14 {
		t.Fatal("expected 14 BW for full-time hands-on care")
	}
	if modern.ParentCareStressForNeed(modern.ParentCareHandsOn, modern.CareNeedFullTime) != 2.2 {
		t.Fatal("expected 2.2 stress for full-time hands-on care")
	}
	if modern.ParentCareMonthlyCostForNeed(modern.ParentCareFacility, &modern.ElderAutonomyState{CognitiveTier: modern.CognitiveMemoryCare}, 100_000) != 48_000 {
		t.Fatal("expected 48% memory care facility cost")
	}
	if modern.ElderBandwidthPenaltyPct(&modern.ElderAutonomyState{MobilityTier: modern.MobilityHomebound}) != 0.25 {
		t.Fatal("expected 25% BW penalty when homebound")
	}
	if !modern.HasMobilityLimitation(nil, &modern.HealthComponent{ElderAutonomy: &modern.ElderAutonomyState{MobilityTier: modern.MobilityHomebound}}) {
		t.Fatal("expected homebound elder autonomy to register as mobility limitation")
	}

	// Deterministic annual autonomy progression over 25 years for age 70..95.
	ea := &modern.ElderAutonomyState{}
	for y := 0; y < 25; y++ {
		modern.RollElderAutonomyAnnual(ea, 70+y, 48, true, false, false, 1309, 77, kernel.Tick((y+1)*12))
	}
	if ea.LastAssessedTick != 300 {
		t.Fatalf("expected LastAssessedTick=300, got %d", ea.LastAssessedTick)
	}
	// Exercise recovery/stabilization & all quality/mode switch branches.
	eaRec := &modern.ElderAutonomyState{MobilityTier: modern.MobilityAssisted, CognitiveTier: modern.CognitiveMild, PhysioActive: true, ActiveCareQuality: 0.85}
	for y := 0; y < 10; y++ {
		modern.RollElderAutonomyAnnual(eaRec, 68, 82, false, true, true, 1310, kernel.EntityID(80+y), kernel.Tick(12*(y+1)))
	}
	for _, m := range modern.AllParentCareModes() {
		_ = modern.ParentCareQuality(m)
		_ = modern.ParentCareBondDelta(m, modern.CareNeedDaily)
		_ = modern.ParentCareBandwidthForNeed(m, modern.CareNeedDaily)
		_ = modern.ParentCareStressForNeed(m, modern.CareNeedDaily)
		_ = modern.ParentCareMonthlyCostForNeed(m, ea, 200_000)
	}
	for _, q := range []float64{0.95, 0.85, 0.75, 0.70, 0.10} {
		_ = modern.ElderCareHealthWearMult(q, modern.CareNeedDaily)
		_ = modern.ElderCareMortalityMult(q, modern.CareNeedDaily)
	}
	if modern.ElderBandwidthPenaltyPct(nil) != 0 || modern.ElderBandwidthPenaltyPct(&modern.ElderAutonomyState{MobilityTier: modern.MobilityAssisted}) != 0.10 {
		t.Fatal("unexpected ElderBandwidthPenaltyPct")
	}
}
