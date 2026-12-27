package modern

import (
	"slices"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450CareerExperienceFullCoverage(t *testing.T) {
	t.Parallel()

	tracks := CanonicalCareerTracks()
	if len(tracks) != 25 {
		t.Fatalf("CanonicalCareerTracks len=%d, want 25", len(tracks))
	}
	for _, tr := range tracks {
		if len(AdjacentTracks(tr)) == 0 {
			t.Fatalf("AdjacentTracks(%q) empty", tr)
		}
	}
	if AdjacentTracks("bogus") != nil {
		t.Fatal("bogus track should have nil adjacent tracks")
	}

	// CareerCredentialBonus across every certification branch.
	allTags := []string{
		"certified_tech", "leadership", "finance_certified", "cpa_certified",
		"pmp_certified", "trade_certified", "board_specialist", "executive_polish", "licensed_engineer",
	}
	for _, cd := range []CareerDef{
		{ID: "swe", SectorID: "tech", Rung: 3},
		{ID: "mgr", SectorID: "finance", Branch: BranchManagement, Rung: 4},
		{ID: "field_technician", SectorID: "energy", TrackID: "trades", Rung: 2},
		{ID: "surgeon", SectorID: "healthcare", Rung: 4},
		{ID: "partner", SectorID: "legal", Rung: 4},
	} {
		if CareerCredentialBonus(cd, allTags) <= 0 {
			t.Fatalf("expected positive CareerCredentialBonus for %s", cd.ID)
		}
	}

	// ActiveCredTags: nil actor, revoked/suspended tags, owned items with reciprocity check.
	if ActiveCredTags(nil, nil, nil, nil, "USA") != nil {
		t.Fatal("nil actor ActiveCredTags must be nil")
	}
	comps := kernel.NewComponentRegistry()
	_ = RegisterAll(comps)
	ws := kernel.NewWorldState(4516, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	ws.Clock.Tick = 20
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, Tags: map[string]bool{
		"keep_tag": true, "revoked_tag": true, "susp_tag": true,
	}})
	_ = kernel.SetComponent(actor, comps, CompPerson, PersonComponent{
		RevokedCredTags:    map[string]bool{"revoked_tag": true},
		SuspendedCredUntil: map[string]kernel.Tick{"susp_tag": 50},
	})
	itOK := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(itOK, comps, CompItem, ItemComponent{DefID: "cfa", JurisdictionISO3: "USA"})
	itForeign := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(itForeign, comps, CompItem, ItemComponent{DefID: "bar_exam_license", JurisdictionISO3: "JPN"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: itOK.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: itForeign.ID, Kind: kernel.RelOwns})
	cat := v450PricingCatalog{items: map[string]kernel.ItemDef{
		"cfa":              {ID: "cfa", GrantedTags: []string{"finance_certified", "revoked_tag"}},
		"bar_exam_license": {ID: "bar_exam_license", JurisdictionScoped: true, GrantedTags: []string{"bar_admitted"}},
	}}
	gotTags := ActiveCredTags(ws, comps, cat, actor, "USA")
	if !slices.Contains(gotTags, "keep_tag") || !slices.Contains(gotTags, "finance_certified") ||
		slices.Contains(gotTags, "revoked_tag") || slices.Contains(gotTags, "susp_tag") || slices.Contains(gotTags, "bar_admitted") {
		t.Fatalf("ActiveCredTags mismatch: %v", gotTags)
	}

	// RecordCareerHistoryTick, EffectiveCareerHistory, TotalCareerMonths, DecayTrackExperience.
	var hist []TrackExperience
	hist = RecordCareerHistoryTick(hist, CareerComponent{EmployerID: 0}, 10, 1)                           // ignored
	hist = RecordCareerHistoryTick(hist, CareerComponent{EmployerID: 1, CareerDefID: "peer_role"}, 10, 1) // ignored
	hist = RecordCareerHistoryTick(hist, CareerComponent{EmployerID: 1, SectorID: "tech", Rung: 0, CareerDefID: "jr"}, 10, 6)
	hist = RecordCareerHistoryTick(hist, CareerComponent{EmployerID: 1, SectorID: "tech", Rung: 4, Branch: BranchManagement, CareerDefID: "mgr", GradeKey: "L4"}, 20, 18)
	hist = RecordCareerHistoryTick(hist, CareerComponent{EmployerID: 1, SectorID: "tech", Rung: 4, Branch: BranchManagement, CareerDefID: "mgr"}, 25, 6)
	hist = RecordCareerHistoryTick(hist, CareerComponent{EmployerID: 1, SectorID: "tech", Rung: 2, TenureMonths: 14}, 30, 12)
	if TotalCareerMonths(hist) != 42 {
		t.Fatalf("TotalCareerMonths = %d, want 42", TotalCareerMonths(hist))
	}
	eff := EffectiveCareerHistory(hist, CareerComponent{EmployerID: 2, SectorID: "finance", Rung: 5, Branch: BranchManagement, TenureMonths: 36}, 35)
	if len(eff) != 2 {
		t.Fatalf("EffectiveCareerHistory len=%d want 2", len(eff))
	}
	// DecayTrackExperience: fresh (0 gap), medium (48m -> -1 rung), long (100m -> -2 rungs).
	dMed := DecayTrackExperience(TrackExperience{TrackID: "tech", PeakRung: 4, TotalMonths: 40, PeakRungTick: 10}, CareerComponent{}, 60)
	dLong := DecayTrackExperience(TrackExperience{TrackID: "tech", PeakRung: 4, TotalMonths: 40, LastWorkedTick: 10}, CareerComponent{}, 120)
	if dMed.EffRung != 3 || !dMed.IsStale || dLong.EffRung != 2 || dLong.EffMonths != 20 {
		t.Fatalf("DecayTrackExperience mismatch: med=%+v long=%+v", dMed, dLong)
	}

	// EffectiveMaxRungForRole + isLicensedOrPhDDirectEntryRung + EvaluateCareerExperienceMatch + ScoreCareerRelevance + PickCareerForOpportunity.
	degs := []EarnedDegree{
		{Tier: DegreePhD, MajorID: "natural_sciences", CountryISO3: "USA", GradTick: 90},
		{Tier: DegreeMasters, MajorID: "education_pedagogy", CountryISO3: "USA", GradTick: 80},
	}
	r3Lic := CareerDef{ID: "doctor", SectorID: "healthcare", TrackID: "medicine", Rung: 3, RequiredCredTag: "licensed_md"}
	r4Lic := CareerDef{ID: "principal", SectorID: "education", TrackID: "education", Rung: 4, RequiredCredTag: "teaching_licensed", RequiredDegree: DegreeMasters}
	r4PhD := CareerDef{ID: "professor", SectorID: "science", TrackID: "science", Rung: 4, RequiredDegree: DegreePhD, RequiredMajors: []string{"natural_sciences"}}
	r5PhD := CareerDef{ID: "dean", SectorID: "science", TrackID: "science", Rung: 5, RequiredDegree: DegreePhD, RequiredMajors: []string{"natural_sciences"}}
	rMgmt := CareerDef{ID: "vp_ops", SectorID: "consumer", TrackID: "consumer", Branch: BranchManagement, Rung: 4}
	rAdj := CareerDef{ID: "energy_eng", SectorID: "energy", TrackID: "energy", Rung: 3}
	rUnrel := CareerDef{ID: "mid_role", SectorID: "media", TrackID: "media", Rung: 4}

	eduHist := []TrackExperience{
		{TrackID: "education", PeakRung: 3, TotalMonths: 36, PeakRungTick: 95},
		{TrackID: "tech", PeakRung: 5, PeakBranch: BranchManagement, TotalMonths: 60, PeakRungTick: 95},
	}
	if EffectiveMaxRungForRole(r3Lic, nil, CareerComponent{}, degs, nil, []string{"licensed_md"}, "USA", false, 100) < 3 ||
		EffectiveMaxRungForRole(r4Lic, eduHist, CareerComponent{}, degs, nil, []string{"teaching_licensed"}, "USA", false, 100) < 4 ||
		EffectiveMaxRungForRole(r4PhD, nil, CareerComponent{}, degs, nil, nil, "USA", false, 100) < 4 ||
		EffectiveMaxRungForRole(r5PhD, eduHist, CareerComponent{}, degs, nil, nil, "USA", false, 100) < 5 {
		t.Fatal("licensed/PhD direct entry rung unlocks failed")
	}
	mSame := EvaluateCareerExperienceMatch(r4Lic, eduHist, CareerComponent{}, degs, nil, []string{"teaching_licensed"}, "USA", false, 100)
	mMgmt := EvaluateCareerExperienceMatch(rMgmt, eduHist, CareerComponent{}, degs, nil, nil, "USA", false, 100)
	mAdj := EvaluateCareerExperienceMatch(rAdj, eduHist, CareerComponent{}, degs, nil, nil, "USA", false, 100)
	mZero := EvaluateCareerExperienceMatch(rUnrel, nil, CareerComponent{}, nil, nil, nil, "USA", false, 100)
	if !mSame.TrackMatch || !mMgmt.MgmtTransfer || !mAdj.AdjacentMatch || mZero.InterviewDelta >= 0 {
		t.Fatalf("EvaluateCareerExperienceMatch failed: same=%+v mgmt=%+v adj=%+v zero=%+v", mSame, mMgmt, mAdj, mZero)
	}

	// RemoteGeoLocalizationMult + ComputeInterviewOdds + ComputeOfferNegotiationOdds.
	if RemoteGeoLocalizationMult(RemoteOnsite, 100, 1000) != 1.0 ||
		RemoteGeoLocalizationMult(RemoteGlobal, 100, 0) != 0.85 ||
		RemoteGeoLocalizationMult(RemoteGlobal, 50, 1000) != 0.15 {
		t.Fatal("RemoteGeoLocalizationMult mismatch")
	}
	ivRes := ComputeInterviewOdds(InterviewOddsInput{
		Edu: 85, Rep: 70, Unemp: 0.08, Career: r4PhD, RemoteTier: RemoteGlobal,
		CrossBorderNoWorkAuth: true, ChronicBurnout: true, Innate: InnateAttributes{Intellect: 16, Charisma: 15, Luck: 14},
		MajorMatch: CareerMajorMatch{OddsDelta: 0.08, MinorMatch: true, SpecBonusDelta: 0.04},
		ExpMatch:   mSame, CredBonus: 0.10, PublicationsCount: 3, UniTierHiringDelta: 0.10, VeteranHiringBonus: 0.05,
		PrepBonus: 0.10, PitchDelta: 0.05, CriminalLogDelta: -0.2, LanguageLogDelta: -0.3, UnionBonus: 0.04,
		UnemployedMonths: 6, AgeYears: 55,
	})
	if ivRes.FinalOdds <= 0.03 || ivRes.FinalOdds >= 0.95 || len(ivRes.Factors) == 0 {
		t.Fatalf("ComputeInterviewOdds unexpected: %+v", ivRes)
	}
	pW, pH, pR := ComputeOfferNegotiationOdds(true, 0.04, 4, 70, 0.1, 0.1)
	if pW <= 0 || pH < 0 || pR <= 0 {
		t.Fatalf("ComputeOfferNegotiationOdds invalid: %f %f %f", pW, pH, pR)
	}
	_, _, _ = ComputeOfferNegotiationOdds(false, 0.12, 1, 20, -0.05, -0.05)

	// ScoreCareerRelevance + PickCareerForOpportunity.
	facs := []FacultyDef{{ID: "natural_sciences", FavoredTracks: []string{"science", "tech"}}}
	if ScoreCareerRelevance(r4PhD, facs, 85, degs, nil, []string{"certified_tech"}, "USA", false, eduHist, CareerComponent{}, 100, 4) <= 0 {
		t.Fatal("ScoreCareerRelevance should be positive")
	}
	careers := []CareerDef{
		{ID: "jr_dev", SectorID: "tech", TrackID: "tech", Rung: 2, MinEducation: 40, WageMult: 1.2},
		{ID: "sr_dev", SectorID: "tech", TrackID: "tech", Rung: 3, MinEducation: 55, WageMult: 1.8},
		{ID: "staff_dev", SectorID: "tech", TrackID: "tech", Rung: 4, MinEducation: 65, WageMult: 2.5},
		{ID: "field_technician", SectorID: "trades", TrackID: "trades", Rung: 2, MinEducation: 30, WageMult: 1.0},
	}
	pick := PickCareerForOpportunity(careers, facs, 75, degs, nil, nil, []string{CongLame}, "USA", false, eduHist,
		CareerComponent{EmployerID: 9, CareerDefID: "sr_dev", SectorID: "tech", Rung: 3}, 100, OppTierStretch, -3, "", "")
	if pick != "staff_dev" {
		t.Fatalf("PickCareerForOpportunity = %q, want staff_dev", pick)
	}
	if PickCareerForOpportunity(nil, nil, 70, nil, nil, nil, nil, "USA", false, eduHist, CareerComponent{}, 100, OppTierLikely, 0, "", "") == "" {
		t.Fatal("empty careers fallback should pick role")
	}

	// Side hustles & RSU grants/vesting.
	if len(AllSideHustleIDs()) != 10 || len(AllAdultSideHustleIDs()) != 9 {
		t.Fatal("side hustle catalog count mismatch")
	}
	for _, id := range AllSideHustleIDs() {
		sp, ok := LookupSideHustle(id)
		if !ok || ComputeSideHustleMonthlyGross(sp, 500_000, 80) <= 0 {
			t.Fatalf("side hustle %s failed", id)
		}
	}
	if ComputeSideHustleMonthlyGross(SideHustleSpec{}, 500_000, 80) != 0 {
		t.Fatal("zero side hustle spec must return 0")
	}
	if IsEquityEligibleRole(CareerDef{Rung: 2, TrackID: "tech"}) || IsEquityEligibleRole(CareerDef{Rung: 4, TrackID: "policy"}) ||
		IsEquityEligibleRole(CareerDef{Rung: 3, TrackID: "medicine"}) || !IsEquityEligibleRole(CareerDef{Rung: 5, TrackID: "medicine"}) {
		t.Fatal("IsEquityEligibleRole mismatch")
	}
	for _, rung := range []int{3, 4, 5, 6, 7} {
		if ComputeRSUGrantMillis(CareerDef{Rung: rung, TrackID: "tech"}, 1_000_000, 10_000) <= 0 {
			t.Fatalf("ComputeRSUGrantMillis failed for rung %d", rung)
		}
	}
	sched := kernel.VestingSchedule{Active: true, TotalUnits: 40_000, CliffTick: 12, EndTick: 48}
	if ComputeRSUVestedUnitsForTick(sched, 10) != 0 || ComputeRSUVestedUnitsForTick(sched, 12) != 10_000 ||
		ComputeRSUVestedUnitsForTick(sched, 30) != 25_000 || ComputeRSUVestedUnitsForTick(sched, 60) != 40_000 {
		t.Fatal("ComputeRSUVestedUnitsForTick mismatch")
	}
}

func TestV450BusinessEquityFullCoverage(t *testing.T) {
	t.Parallel()

	// EffectiveExecutiveRole, EffectiveDividendPayoutBps, SyncFirmDebtPrincipal.
	if EffectiveExecutiveRole(FirmComponent{}) != ExecRoleFounderCEO || EffectiveExecutiveRole(FirmComponent{ExecutiveRole: ExecRoleOusted}) != ExecRoleOusted {
		t.Fatal("EffectiveExecutiveRole mismatch")
	}
	if EffectiveDividendPayoutBps(FirmComponent{}) != 5000 ||
		EffectiveDividendPayoutBps(FirmComponent{FundingStage: FundingStagePublic}) != 2500 ||
		EffectiveDividendPayoutBps(FirmComponent{DividendPayoutSet: true, DividendPayoutBps: -10}) != 0 ||
		EffectiveDividendPayoutBps(FirmComponent{DividendPayoutSet: true, DividendPayoutBps: 9999}) != 8000 {
		t.Fatal("EffectiveDividendPayoutBps mismatch")
	}
	if SyncFirmDebtPrincipal(nil) != 0 {
		t.Fatal("nil SyncFirmDebtPrincipal must be 0")
	}
	fcDebt := FirmComponent{DebtPrincipal: -5}
	if SyncFirmDebtPrincipal(&fcDebt) != 0 {
		t.Fatal("negative debt must clamp to 0")
	}
	fcDebt.DebtTranches = []CorpDebtTranche{{Principal: 100_000}, {Principal: 0}, {Principal: 250_000}}
	if SyncFirmDebtPrincipal(&fcDebt) != 350_000 || len(fcDebt.DebtTranches) != 2 {
		t.Fatalf("SyncFirmDebtPrincipal failed: %+v", fcDebt)
	}

	// ComputeBoardComposition, ComputeRDMoatEffects, NormalizeCapTable, ReassignCapTableFounder, ApplyDilution.
	fcBoard := FirmComponent{
		FundingStage: FundingStagePublic,
		CapTable: []EquityHolder{
			{HolderID: 1, Role: EquityRoleFounder, EquityBps: 1500, VotingMult: 10, Active: true},
			{HolderID: 2, Role: EquityRoleVC, EquityBps: 8500, BoardSeat: true, Active: true},
		},
		RDPrograms: []RDProgram{
			{Kind: RDKindEfficiency, Completed: true},
			{Kind: RDKindAdjacentSKU, Completed: true, StartTick: 0},
			{Kind: RDKindBreakthrough, Completed: true, MoatUntilTick: 200},
		},
	}
	bc := ComputeBoardComposition(fcBoard, 1)
	if bc.TotalSeats != 7 || bc.IndependentSeats != 2 || bc.FounderVotingBps <= 5000 || !HasBoardSeat(fcBoard) {
		t.Fatalf("ComputeBoardComposition failed: %+v", bc)
	}
	opDisc, revAdd, shareAdd, evAdd, patent := ComputeRDMoatEffects(fcBoard, 90)
	if opDisc <= 0 || revAdd <= 0 || shareAdd <= 0 || evAdd <= 0 || !patent {
		t.Fatalf("ComputeRDMoatEffects failed: %f %f %f %f %v", opDisc, revAdd, shareAdd, evAdd, patent)
	}

	// NormalizeCapTable legacy investor upgrade + ReassignCapTableFounder + HasActiveLockup + ActiveCofounderIDs + VestedEquityBps.
	NormalizeCapTable(nil, 1)
	legacyFC := FirmComponent{InvestorID: 9, InvestorEquityBps: 2000, InvestorPrincipal: 500_000, InvestorLockUntil: 50}
	NormalizeCapTable(&legacyFC, 1)
	if len(legacyFC.CapTable) != 2 || FounderEquityBps(legacyFC, 1) != 8000 {
		t.Fatalf("legacy NormalizeCapTable failed: %+v", legacyFC.CapTable)
	}
	ReassignCapTableFounder(&legacyFC, 2)
	if legacyFC.CapTable[0].HolderID != 2 {
		t.Fatal("ReassignCapTableFounder failed")
	}
	if locked, rem := HasActiveLockup(legacyFC, 30); !locked || rem != 20 {
		t.Fatalf("HasActiveLockup got (%v,%d), want (true,20)", locked, rem)
	}
	ApplyDilution(&legacyFC, 2, EquityHolder{
		HolderID: 3, Role: EquityRoleCofounder, EquityBps: 1000,
		VestStartTick: 10, VestCliffMonths: 12, VestTotalMonths: 48,
	})
	if VestedEquityBps(legacyFC.CapTable[2], 15) != 0 || VestedEquityBps(legacyFC.CapTable[2], 34) != 500 || VestedEquityBps(legacyFC.CapTable[2], 100) != 1000 {
		t.Fatal("VestedEquityBps cliff/linear/full vesting mismatch")
	}
	if ids := ActiveCofounderIDs(nil, legacyFC); !slices.Equal(ids, []kernel.EntityID{3}) {
		t.Fatalf("ActiveCofounderIDs = %v, want [3]", ids)
	}

	// ComputeExitWaterfall with seniority tiers, liquidation pref, shortfall pro-rata, and vested cofounder split.
	wfFC := FirmComponent{
		CapTable: []EquityHolder{
			{HolderID: 1, Role: EquityRoleFounder, EquityBps: 5000, Active: true},
			{HolderID: 2, Role: EquityRoleCofounder, EquityBps: 1000, VestStartTick: 0, VestCliffMonths: 12, VestTotalMonths: 48, Active: true},
			{HolderID: 3, Role: EquityRoleAngel, EquityBps: 2000, InvestedPrincipal: 300_000, LiqPrefMultBps: 15_000, SeniorityTier: 1, Active: true},
			{HolderID: 4, Role: EquityRoleVC, EquityBps: 2000, InvestedPrincipal: 500_000, LiqPrefMultBps: 10_000, SeniorityTier: 2, Active: true},
		},
	}
	if fShare, _ := ComputeExitWaterfall(wfFC, 1, 0, 24); fShare != 0 {
		t.Fatal("zero exit proceeds must yield 0")
	}
	fShort, pShort := ComputeExitWaterfall(wfFC, 1, 400_000, 24)
	if fShort != 0 || len(pShort) != 1 || pShort[0].Amount != 400_000 {
		t.Fatalf("senior liquidation waterfall failed: f=%d payouts=%+v", fShort, pShort)
	}
	fRich, pRich := ComputeExitWaterfall(wfFC, 1, 5_000_000, 24)
	if fRich <= 0 || len(pRich) != 3 {
		t.Fatalf("rich exit waterfall failed: f=%d payouts=%+v", fRich, pRich)
	}
	if ComputeOwnerFirmEquityValue(FirmComponent{PublicMarketID: 9}, 1_000_000, 1, 10) != 0 {
		t.Fatal("public firm owner equity value must be 0")
	}

	// NextFundingRoundSpec across Bootstrapped -> Seed -> Series A -> Series B -> max stage + error gates.
	if _, reason := NextFundingRoundSpec(FirmComponent{FundingStage: FundingStagePublic}, 1e8, 500_000, 50); reason != "funding_max_stage" {
		t.Fatalf("public stage reason=%q", reason)
	}
	if _, reason := NextFundingRoundSpec(FirmComponent{DistressStreak: 1}, 1e8, 500_000, 50); reason != "funding_prereqs_unmet" {
		t.Fatalf("distress reason=%q", reason)
	}
	if _, reason := NextFundingRoundSpec(FirmComponent{LastRoundTick: 45}, 1e8, 500_000, 50); reason != "funding_cooldown" {
		t.Fatalf("cooldown reason=%q", reason)
	}
	spSeed, rSeed := NextFundingRoundSpec(FirmComponent{
		FundingStage: FundingStageBootstrapped, MonthlyRevenue: 500_000, TrailingEBITDA: []kernel.Amount{100, 100, 100},
	}, 50_000_000, 500_000, 50)
	spA, rA := NextFundingRoundSpec(FirmComponent{
		FundingStage: FundingStageSeed, PositiveEBITDAStreak: 4, TrailingEBITDA: []kernel.Amount{1, 1, 1, 1, 1, 1},
	}, 100_000_000, 500_000, 50)
	spB, rB := NextFundingRoundSpec(FirmComponent{
		FundingStage: FundingStageSeriesA, PositiveEBITDAStreak: 8,
	}, 200_000_000, 500_000, 50)
	if rSeed != "" || spSeed.Stage != FundingStageSeed || rA != "" || spA.Stage != FundingStageSeriesA || rB != "" || spB.Stage != FundingStageSeriesB {
		t.Fatalf("funding specs failed: seed=(%+v,%q) A=(%+v,%q) B=(%+v,%q)", spSeed, rSeed, spA, rA, spB, rB)
	}
	if _, reason := NextFundingRoundSpec(FirmComponent{FundingStage: FundingStageSeriesB}, 5e8, 500_000, 50); reason != "funding_max_stage" {
		t.Fatalf("Series B next round reason=%q", reason)
	}

	// ComputeAcquisitionQuote, CheckIPOEligibility, GenerateCompanyTicker.
	q := ComputeAcquisitionQuote(FirmComponent{MonthlyPayroll: 200_000, Headcount: 10}, 1_000_000, 400_000, 80)
	if q.TotalPrice <= 1_000_000 || q.DebtAmount <= 0 || q.CashRequired <= 0 {
		t.Fatalf("ComputeAcquisitionQuote invalid: %+v", q)
	}
	if ok, r := CheckIPOEligibility(FirmComponent{PublicMarketID: 1}, IPOMinValuationUSD); ok || r != "ipo_already_public" {
		t.Fatalf("already public IPO check failed: %v %q", ok, r)
	}
	if ok, r := CheckIPOEligibility(FirmComponent{PositiveEBITDAStreak: 10}, IPOMinValuationUSD); ok || r != "ipo_prereqs_unmet" {
		t.Fatalf("insufficient EBITDA IPO check failed: %v %q", ok, r)
	}
	if ok, r := CheckIPOEligibility(FirmComponent{PositiveEBITDAStreak: 24}, IPOMinValuationUSD); !ok || r != "" {
		t.Fatalf("eligible IPO check failed: %v %q", ok, r)
	}
	for _, sec := range []string{"tech", "finance", "healthcare", "energy", "consumer", "real_estate", "defense", "legal", "other"} {
		if tk := GenerateCompanyTicker(sec, 105); len(tk) != 5 {
			t.Fatalf("GenerateCompanyTicker(%s) = %q", sec, tk)
		}
	}
}
