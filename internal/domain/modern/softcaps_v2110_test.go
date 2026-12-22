package modern_test

import (
	"encoding/json"
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2110SoftCapFormulasAndCeilings(t *testing.T) {
	t.Parallel()

	if !modern.ExceedsPhysicalBWCeiling(160, 100, 20) {
		t.Fatal("expected 160+20 > 100+75 to breach physical BW ceiling")
	}
	if modern.ExceedsPhysicalBWCeiling(100, 100, 75) || modern.ExceedsPhysicalBWCeiling(100, 0, 50) || modern.ExceedsPhysicalBWCeiling(180, 100, -10) {
		t.Fatal("expected boundary/non-positive physical BW checks to pass")
	}
	if modern.HobbyRankBandwidth(6, 1) != 6 || modern.HobbyRankBandwidth(6, 2) != 8 || modern.HobbyRankBandwidth(6, 3) != 9 || modern.HobbyRankBandwidth(0, 1) != 6 {
		t.Fatalf("unexpected HobbyRankBandwidth values: %d %d %d", modern.HobbyRankBandwidth(6, 1), modern.HobbyRankBandwidth(6, 2), modern.HobbyRankBandwidth(6, 3))
	}
	if modern.HobbyRankSkillDR(1) != 1.0 || math.Abs(modern.HobbyRankSkillDR(2)-1.0/1.35) > 1e-9 || math.Abs(modern.HobbyRankSkillDR(3)-1.0/1.70) > 1e-9 {
		t.Fatalf("unexpected HobbyRankSkillDR values")
	}
	if modern.SideHustleEarningsDR(1) != 1.0 || math.Abs(modern.SideHustleEarningsDR(2)-0.80) > 1e-9 {
		t.Fatalf("unexpected SideHustleEarningsDR")
	}
	if modern.EnrolledDegreeVelocityDR(1) != 1.0 || math.Abs(modern.EnrolledDegreeVelocityDR(2)-0.80) > 1e-9 {
		t.Fatalf("unexpected EnrolledDegreeVelocityDR")
	}
	if modern.LanguageCourseInterferenceDR(1) != 1.0 || math.Abs(modern.LanguageCourseInterferenceDR(2)-0.80) > 1e-9 || math.Abs(modern.LanguageCourseInterferenceDR(3)-0.64) > 1e-9 {
		t.Fatalf("unexpected LanguageCourseInterferenceDR")
	}
	if modern.LanguageCoursesBandwidth(0) != 0 || modern.LanguageCoursesBandwidth(1) != 6 || modern.LanguageCoursesBandwidth(3) != 12 {
		t.Fatalf("unexpected LanguageCoursesBandwidth")
	}
	if modern.CreativeProjectQualityDR(1) != 1.0 || math.Abs(modern.CreativeProjectQualityDR(2)-0.92) > 1e-9 || modern.CreativeProjectQualityDR(20) != 0.40 {
		t.Fatalf("unexpected CreativeProjectQualityDR")
	}
	if modern.VIPPinConvexBandwidth(0) != 0 || modern.VIPPinConvexBandwidth(3) != 9 || modern.VIPPinConvexBandwidth(4) != 13 || modern.VIPPinConvexBandwidth(5) != 18 {
		t.Fatalf("unexpected VIPPinConvexBandwidth")
	}
	if modern.DatingQueueExcessBW(3) != 0 || modern.DatingQueueExcessBW(5) != 4 {
		t.Fatalf("unexpected DatingQueueExcessBW")
	}
	if modern.PinnedOpportunitiesExcessBW(2) != 0 || modern.PinnedOpportunitiesExcessBW(5) != 6 {
		t.Fatalf("unexpected PinnedOpportunitiesExcessBW")
	}
	if modern.AngelLPOversightBW(2, 2) != 0 || modern.AngelLPOversightBW(4, 3) != 3 {
		t.Fatalf("unexpected AngelLPOversightBW")
	}
	if modern.CivilCasesExcessBW(2) != 0 || modern.CivilCasesExcessBW(4) != 8 {
		t.Fatalf("unexpected CivilCasesExcessBW")
	}
	if modern.CovertOpsExposureHeatMult(1) != 1.0 || math.Abs(modern.CovertOpsExposureHeatMult(3)-1.5625) > 1e-9 {
		t.Fatalf("unexpected CovertOpsExposureHeatMult")
	}
	if modern.SyndicateQuadraticWiretapRisk(12, 2) != 0 || modern.SyndicateQuadraticWiretapRisk(16, 4) <= 0 || modern.SyndicateQuadraticWiretapRisk(40, 15) != 25.0 {
		t.Fatalf("unexpected SyndicateQuadraticWiretapRisk")
	}
	// Convex pets BW (>2 pets adds surcharge while preserving <=2 exact parity)
	hc3 := &modern.HealthComponent{Pets: []modern.PetRecord{
		{Species: modern.PetSpeciesDog}, {Species: modern.PetSpeciesCat}, {Species: modern.PetSpeciesDog},
	}}
	if bw3 := modern.TotalPetsBandwidth(hc3); bw3 <= 8 {
		t.Fatalf("expected convex pet BW > 8 for 3 pets, got %d", bw3)
	}
}

func TestV2110ScalarToSliceMigrationsAndAutopilotDomains(t *testing.T) {
	t.Parallel()

	// 1. Legacy JSON save promotes all 3 PersonComponent scalars cleanly and omits empty slices.
	legacyPC := modern.PersonComponent{
		ActiveSideHustle:     modern.SideHustleGigDelivery,
		SideHustleMonths:     4,
		TeenWorkRemitShare:   0.25,
		EnrolledDegree:       modern.DegreeBachelors,
		DegreeMonthsLeft:     18,
		EnrolledMajor:        "cs_ict",
		ActiveLanguageCourse: modern.LangSpanish,
	}
	raw, err := json.Marshal(legacyPC)
	if err != nil {
		t.Fatalf("marshal legacyPC: %v", err)
	}
	var loaded modern.PersonComponent
	if err := json.Unmarshal(raw, &loaded); err != nil {
		t.Fatalf("unmarshal legacyPC: %v", err)
	}
	if sh := loaded.EffectiveSideHustles(); len(sh) != 1 || sh[0].HustleID != modern.SideHustleGigDelivery || !loaded.HasActiveSideHustle(modern.SideHustleGigDelivery) || loaded.HasActiveSideHustle("") {
		t.Fatalf("unexpected promoted side hustles: %+v", sh)
	}
	if degs := loaded.EffectiveEnrolledDegrees(); len(degs) != 1 || degs[0].Tier != modern.DegreeBachelors || degs[0].MonthsLeft != 18 || !loaded.HasAnyEnrolledDegree() {
		t.Fatalf("unexpected promoted enrolled degrees: %+v", degs)
	}
	if langs := loaded.EffectiveLanguageCourses(); len(langs) != 1 || langs[0] != modern.LangSpanish || !loaded.HasActiveLanguageCourse(modern.LangSpanish) || loaded.HasActiveLanguageCourse("") {
		t.Fatalf("unexpected promoted language courses: %+v", langs)
	}

	// Sync multi-entry slices and verify index-0 mirror + nil safety + clear.
	loaded.SyncSideHustles([]modern.ActiveSideHustleRecord{
		{HustleID: ""},
		{HustleID: modern.SideHustleGigDelivery, MonthsActive: 5},
		{HustleID: modern.SideHustleGigDelivery, MonthsActive: 9},
		{HustleID: modern.SideHustleAcademicTutoring, MonthsActive: 1},
	})
	if len(loaded.ActiveSideHustles) != 2 || loaded.ActiveSideHustle != modern.SideHustleGigDelivery || loaded.SideHustleMonths != 5 {
		t.Fatalf("unexpected synced side hustles: %+v", loaded.ActiveSideHustles)
	}
	loaded.SyncEnrolledDegrees([]modern.EnrolledDegree{
		{Tier: modern.DegreeBachelors, MonthsLeft: 12, MajorID: "cs_ict"},
		{Tier: modern.DegreeMasters, MonthsLeft: 24, MajorID: "economics_finance"},
	})
	loaded.DegreeMonthsLeft = 2
	if degs := loaded.EffectiveEnrolledDegrees(); len(degs) != 2 || degs[0].MonthsLeft != 2 {
		t.Fatalf("expected legacy DegreeMonthsLeft override reflected on index 0: %+v", degs)
	}
	loaded.SyncLanguageCourses([]string{" ", modern.LangSpanish, modern.LangSpanish, modern.LangFrench})
	if len(loaded.ActiveLanguageCourses) != 2 || loaded.ActiveLanguageCourse != modern.LangSpanish {
		t.Fatalf("unexpected synced language courses: %+v", loaded.ActiveLanguageCourses)
	}
	loaded.SyncSideHustles(nil)
	loaded.SyncEnrolledDegrees(nil)
	loaded.SyncLanguageCourses(nil)
	if loaded.ActiveSideHustle != "" || loaded.EnrolledDegree != "" || loaded.ActiveLanguageCourse != "" || len(loaded.EffectiveSideHustles()) != 0 || len(loaded.EffectiveEnrolledDegrees()) != 0 || len(loaded.EffectiveLanguageCourses()) != 0 {
		t.Fatalf("expected clean reset after Sync(nil)")
	}
	var nilPC *modern.PersonComponent
	nilPC.SyncSideHustles(nil)
	nilPC.SyncEnrolledDegrees(nil)
	nilPC.SyncLanguageCourses(nil)

	// 2. CreativeStudioComponent ActiveProject <-> ActiveProjects promotion & sync.
	csLegacy := modern.CreativeStudioComponent{
		ActiveProject: &modern.CreativeProject{ID: "p1", Medium: modern.CreativeMediumFilm, MonthsTotal: 9},
	}
	if projs := csLegacy.EffectiveActiveProjects(); len(projs) != 1 || projs[0].ID != "p1" {
		t.Fatalf("unexpected promoted creative projects: %+v", projs)
	}
	csLegacy.SyncActiveProjects([]modern.CreativeProject{
		{ID: "p1", Medium: modern.CreativeMediumFilm},
		{ID: "p2", Medium: modern.CreativeMediumBookDoc},
	})
	if len(csLegacy.ActiveProjects) != 2 || csLegacy.ActiveProject == nil || csLegacy.ActiveProject.ID != "p1" || modern.ActiveCreativeBandwidth(csLegacy) != 20 {
		t.Fatalf("unexpected multi-project studio state: %+v bw=%d", csLegacy, modern.ActiveCreativeBandwidth(csLegacy))
	}
	csLegacy.SyncActiveProjects(nil)
	if csLegacy.ActiveProject != nil || len(csLegacy.EffectiveActiveProjects()) != 0 {
		t.Fatal("expected clean creative project reset")
	}
	var nilCS *modern.CreativeStudioComponent
	nilCS.SyncActiveProjects(nil)

	// 3. Per-domain Autopilot toggles default enabled when nil/omitted, disable cleanly when BoolPtr(false).
	apDefault := modern.AutopilotState{}
	if !apDefault.IsDomainCareerEnabled() || !apDefault.IsDomainFinanceEnabled() || !apDefault.IsDomainRomanceEnabled() || !apDefault.IsDomainSocialEnabled() || !apDefault.IsDomainHealthEnabled() {
		t.Fatal("expected all autopilot domains enabled by default")
	}
	apOff := modern.AutopilotState{
		DomainCareer:  modern.BoolPtr(false),
		DomainFinance: modern.BoolPtr(false),
		DomainRomance: modern.BoolPtr(false),
		DomainSocial:  modern.BoolPtr(false),
		DomainHealth:  modern.BoolPtr(false),
	}
	if apOff.IsDomainCareerEnabled() || apOff.IsDomainFinanceEnabled() || apOff.IsDomainRomanceEnabled() || apOff.IsDomainSocialEnabled() || apOff.IsDomainHealthEnabled() {
		t.Fatal("expected all autopilot domains disabled when BoolPtr(false)")
	}

	// 4. LiveSovereignBondYield V140 parity & nil fallbacks.
	if yNil := modern.LiveSovereignBondYield(nil, nil, 0, 60); yNil <= 0 {
		t.Fatalf("expected positive fallback yield for nil worldstate, got %v", yNil)
	}
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(7, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", BaseFX: 1.0}}, 1, 2, 3)
	cEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindCountry, Alive: true,
		BaseStats: map[kernel.StatID]float64{"modern:stat:policy_rate": 0.08, "modern:stat:stability": 55, "modern:stat:inflation": 0.12},
	})
	_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "ARG", Currency: "usd", DebtToGDP: 0.95, ForeignDebtShare: 0.65, FiscalDeficitPct: 0.05,
	})
	other := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	ws.Graph.Add(kernel.Relation{From: other.ID, To: cEnt.ID, Kind: kernel.RelSanctions, Strength: 1.0})
	yLive := modern.LiveSovereignBondYield(ws, reg, cEnt.ID, 60)
	yBase := modern.SovereignBondYield(0.08, 55, 0.12, 60)
	if yLive <= yBase+0.02 {
		t.Fatalf("expected LiveSovereignBondYield (%.4f) to include V140 fiscal+sanctions spread over base (%.4f)", yLive, yBase)
	}
	if yNoComps := modern.LiveSovereignBondYield(ws, nil, cEnt.ID, 60); math.Abs(yNoComps-yBase) > 1e-9 {
		t.Fatalf("expected fallback to base yield without comps, got %.4f vs %.4f", yNoComps, yBase)
	}
}
