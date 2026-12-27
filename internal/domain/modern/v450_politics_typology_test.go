package modern

import (
	"math"
	"slices"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450PoliticsRolesPortfoliosAndTitles(t *testing.T) {
	t.Parallel()

	portfolios := AllCabinetPortfolios()
	if len(portfolios) != 6 {
		t.Fatalf("AllCabinetPortfolios len = %d, want 6", len(portfolios))
	}
	for _, p := range portfolios {
		if !IsValidCabinetPortfolio(p) {
			t.Fatalf("expected portfolio %q to be valid", p)
		}
	}
	if IsValidCabinetPortfolio("invalid_ministry") {
		t.Fatal("expected invalid_ministry to be rejected")
	}

	roles := AllConstitutionalRoles()
	if len(roles) != 8 {
		t.Fatalf("AllConstitutionalRoles len = %d, want 8", len(roles))
	}

	wantRungs := map[string]int{
		OfficeRoleCouncilor:   1,
		OfficeRoleMayor:       2,
		OfficeRoleGovernor:    3,
		OfficeRoleLegislator:  3,
		OfficeRoleSpeakerLead: 3,
		OfficeRoleCabinet:     4,
		OfficeRoleVP:          4,
		OfficeRoleHeadOfGov:   5,
		"unknown_role":        2,
	}
	for role, want := range wantRungs {
		if got := RoleToRung(role, 2); got != want {
			t.Fatalf("RoleToRung(%q, 2) = %d, want %d", role, got, want)
		}
	}

	if got := DefaultRoleForRung(CivicTrackOPB, 3); got != OfficeRoleGovernor {
		t.Fatalf("DefaultRoleForRung(OPB,3) = %q, want %q", got, OfficeRoleGovernor)
	}
	if got := DefaultRoleForRung(CivicTrackCPARM, 3); got != OfficeRoleLegislator {
		t.Fatalf("DefaultRoleForRung(CPARM,3) = %q, want %q", got, OfficeRoleLegislator)
	}
	if got := DefaultRoleForRung(CivicTrackMDP, 4); got != OfficeRoleCabinet {
		t.Fatalf("DefaultRoleForRung(MDP,4) = %q, want %q", got, OfficeRoleCabinet)
	}
	if got := DefaultRoleForRung(CivicTrackCPRES, 4); got != OfficeRoleHeadOfGov {
		t.Fatalf("DefaultRoleForRung(CPRES,4) = %q, want %q", got, OfficeRoleHeadOfGov)
	}
	if got := DefaultRoleForRung(CivicTrackCPRES, 5); got != OfficeRoleHeadOfGov {
		t.Fatalf("DefaultRoleForRung(CPRES,5) = %q, want %q", got, OfficeRoleHeadOfGov)
	}
	if got := DefaultRoleForRung(CivicTrackCPRES, 1); got != OfficeRoleCouncilor {
		t.Fatalf("DefaultRoleForRung(CPRES,1) = %q, want %q", got, OfficeRoleCouncilor)
	}
	if got := DefaultRoleForRung(CivicTrackCPRES, 2); got != OfficeRoleMayor {
		t.Fatalf("DefaultRoleForRung(CPRES,2) = %q, want %q", got, OfficeRoleMayor)
	}
	if got := DefaultRoleForRung(CivicTrackCPRES, 9); got != "" {
		t.Fatalf("DefaultRoleForRung(CPRES,9) = %q, want empty", got)
	}

	if IsHeadOfGovernment(nil, CivicTrackCPRES) {
		t.Fatal("nil CivicOfficeState must not be head of government")
	}
	if IsHeadOfGovernment(&CivicOfficeState{Rung: 3}, CivicTrackCPRES) {
		t.Fatal("rung 3 must not be head of government")
	}
	if !IsHeadOfGovernment(&CivicOfficeState{Rung: 4, OfficeRole: OfficeRoleHeadOfGov}, CivicTrackOPB) {
		t.Fatal("explicit OfficeRoleHeadOfGov must be head of government")
	}
	if !IsHeadOfGovernment(&CivicOfficeState{Rung: 4}, CivicTrackCPARM) {
		t.Fatal("legacy rung 4 with empty role in CPARM must be head of government")
	}
	if IsHeadOfGovernment(&CivicOfficeState{Rung: 4, OfficeRole: OfficeRoleCabinet}, CivicTrackCPARM) {
		t.Fatal("cabinet role at rung 4 must not be head of government")
	}

	if !IsSeniorStatespersonRole("", 5, CivicTrackCPRES) {
		t.Fatal("rung 5 must be senior statesperson")
	}
	if !IsSeniorStatespersonRole(OfficeRoleGovernor, 3, CivicTrackCPRES) {
		t.Fatal("governor must be senior statesperson")
	}
	if !IsSeniorStatespersonRole("", 4, CivicTrackOPB) {
		t.Fatal("legacy rung 4 OPB must be senior statesperson")
	}
	if IsSeniorStatespersonRole(OfficeRoleCouncilor, 1, CivicTrackCPRES) {
		t.Fatal("councilor must not be senior statesperson")
	}

	wantAges := map[string]int{
		OfficeRoleCouncilor:   21,
		OfficeRoleMayor:       25,
		OfficeRoleLegislator:  25,
		OfficeRoleGovernor:    28,
		OfficeRoleSpeakerLead: 28,
		OfficeRoleCabinet:     30,
		OfficeRoleVP:          32,
		OfficeRoleHeadOfGov:   35,
	}
	for role, want := range wantAges {
		if got := CivicRoleMinAge(role, 1); got != want {
			t.Fatalf("CivicRoleMinAge(%q) = %d, want %d", role, got, want)
		}
	}
	if got := CivicRoleMinAge("legacy", 5); got != 35 {
		t.Fatalf("CivicRoleMinAge(legacy,5) = %d, want 35", got)
	}
	if got := CivicRoleMinAge("legacy", 2); got != CivicRungMinAge(2) {
		t.Fatalf("CivicRoleMinAge(legacy,2) = %d, want %d", got, CivicRungMinAge(2))
	}

	for _, role := range roles {
		if mult := CivicRoleSalaryMult(role, 1); mult <= 0 {
			t.Fatalf("CivicRoleSalaryMult(%q) = %f, want > 0", role, mult)
		}
	}
	if got := CivicRoleSalaryMult("legacy", 5); got != 5.40 {
		t.Fatalf("CivicRoleSalaryMult(legacy,5) = %f, want 5.40", got)
	}
	if got := CivicRoleSalaryMult("legacy", 2); got != CivicSalaryWageMult(2) {
		t.Fatalf("CivicRoleSalaryMult(legacy,2) = %f, want %f", got, CivicSalaryWageMult(2))
	}

	titleCases := []struct {
		track, role, portfolio string
		rung                   int
		want                   string
	}{
		{CivicTrackCPRES, OfficeRoleCouncilor, "", 1, CivicTitleKey(CivicTrackCPRES, false, 1)},
		{CivicTrackCPRES, OfficeRoleMayor, "", 2, CivicTitleKey(CivicTrackCPRES, false, 2)},
		{CivicTrackOPB, OfficeRoleGovernor, "", 3, "modern.civic.title.provincial_governor"},
		{CivicTrackCPRES, OfficeRoleGovernor, "", 3, "modern.civic.title.governor"},
		{CivicTrackCPRES, OfficeRoleLegislator, "", 3, "modern.civic.title.senator"},
		{CivicTrackMDP, OfficeRoleLegislator, "", 3, "modern.civic.title.regional_deputy"},
		{CivicTrackCPARM, OfficeRoleLegislator, "", 3, "modern.civic.title.mp"},
		{CivicTrackCPARM, OfficeRoleSpeakerLead, "", 3, "modern.civic.title.speaker_leader"},
		{CivicTrackCPARM, OfficeRoleCabinet, CabinetFinance, 4, "modern.civic.title.cabinet_finance"},
		{CivicTrackCPARM, OfficeRoleCabinet, "unknown", 4, "modern.civic.title.cabinet_minister"},
		{CivicTrackCPRES, OfficeRoleVP, "", 4, "modern.civic.title.vice_president"},
		{CivicTrackCPARM, OfficeRoleVP, "", 4, "modern.civic.title.deputy_pm"},
		{CivicTrackCPRES, OfficeRoleHeadOfGov, "", 5, "modern.civic.title.president"},
		{CivicTrackCPARM, OfficeRoleHeadOfGov, "", 5, "modern.civic.title.prime_minister"},
		{CivicTrackOPB, OfficeRoleHeadOfGov, "", 5, "modern.civic.title.head_of_government"},
		{CivicTrackCPRES, "", "", 5, "modern.civic.title.president"},
		{CivicTrackCPARM, "", "", 5, "modern.civic.title.prime_minister"},
		{CivicTrackCPARM, "", "", 2, CivicTitleKey(CivicTrackCPARM, false, 2)},
	}
	for _, tc := range titleCases {
		if got := CivicTitleKeyForRole(tc.track, false, tc.rung, tc.role, tc.portfolio); got != tc.want {
			t.Fatalf("CivicTitleKeyForRole(%q,%q,%q,%d) = %q, want %q", tc.track, tc.role, tc.portfolio, tc.rung, got, tc.want)
		}
	}

	if CivicRoleIsElectoral(CivicTrackCPRES, false, OfficeRoleCabinet, 4) {
		t.Fatal("cabinet must never be electoral")
	}
	if CivicRoleIsElectoral(CivicTrackCPARM, false, OfficeRoleVP, 4) {
		t.Fatal("parliamentary Deputy PM must not be direct ballot electoral")
	}
	if !CivicRoleIsElectoral(CivicTrackCPRES, false, OfficeRoleVP, 4) {
		t.Fatal("presidential VP must be electoral")
	}
	if !CivicRoleIsElectoral(CivicTrackMJA, true, OfficeRoleLegislator, 3) {
		t.Fatal("semi-constitutional MJA legislator must be electoral")
	}
	if CivicRoleIsElectoral(CivicTrackOPB, false, OfficeRoleMayor, 2) {
		t.Fatal("OPB mayor must not be electoral")
	}

	if !CivicRoleSupportsAppointment(CivicTrackCPRES, OfficeRoleCabinet, 4) {
		t.Fatal("cabinet must support appointment in all tracks")
	}
	if !CivicRoleSupportsAppointment(CivicTrackCPARM, OfficeRoleVP, 4) {
		t.Fatal("parliamentary VP must support appointment")
	}
	if !CivicRoleSupportsAppointment(CivicTrackMJA, OfficeRoleGovernor, 3) {
		t.Fatal("MJA governor must support appointment")
	}
	if CivicRoleSupportsAppointment(CivicTrackCPRES, OfficeRoleMayor, 2) {
		t.Fatal("CPRES mayor must not support appointment")
	}
}

func TestV450PoliticsPartiesSpatialElectionsAndMWCC(t *testing.T) {
	t.Parallel()

	// SeedCountryParties across all 5 regime families + empty ISO fallback.
	for _, tc := range []struct {
		iso, track string
		semiConst  bool
		wantCount  int
	}{
		{"", CivicTrackCPRES, false, 4},
		{"RUS", CivicTrackMDP, false, 4},
		{"CHN", CivicTrackOPB, false, 3},
		{"JOR", CivicTrackMJA, true, 3},
		{"SAU", CivicTrackMJA, false, 3},
		{"DEU", CivicTrackCPARM, false, 5},
	} {
		ps := SeedCountryParties(tc.iso, tc.track, tc.semiConst, 42)
		if len(ps) != tc.wantCount {
			t.Fatalf("SeedCountryParties(%q,%q,%v) len=%d, want %d", tc.iso, tc.track, tc.semiConst, len(ps), tc.wantCount)
		}
		sumSeats := 0
		for _, p := range ps {
			sumSeats += p.SeatShareBps
		}
		if sumSeats != 10000 {
			t.Fatalf("SeedCountryParties(%q,%q) seat sum=%d, want 10000", tc.iso, tc.track, sumSeats)
		}
	}

	// Empty / all-banned spatial election returns zeroed result safely.
	emptyRes := RunSpatialElection(nil, CountryComponent{ISO3: "DEU"}, []PartyState{{ID: "b", Banned: true}}, 0.02, 0.02, 0.05, 70)
	if len(emptyRes.VoteSharesBps) != 0 || emptyRes.CanonicalTag != CoalitionCentrist {
		t.Fatalf("unexpected all-banned election result: %+v", emptyRes)
	}

	// Spatial elections across CPARM (DEU 5%, ESP 3%, SWE 4%) and CPRES (Cube Law) with player-founded party.
	rng := kernel.NewRNG(99, 1)
	for _, cc := range []CountryComponent{
		{ISO3: "DEU", CivicTrack: CivicTrackCPARM, GDPPerCapitaUSD: 0, IncomeGini: 0, LifeExpectancy: 0, RecentScandalCount: 2},
		{ISO3: "ESP", CivicTrack: CivicTrackCPARM, GDPPerCapitaUSD: 35000, IncomeGini: 0.34, LifeExpectancy: 83},
		{ISO3: "USA", CivicTrack: CivicTrackCPRES, GDPPerCapitaUSD: 78000, IncomeGini: 0.41, LifeExpectancy: 77, LobbyInfluence: 0.3},
	} {
		parties := SeedCountryParties(cc.ISO3, cc.CivicTrack, false, 123)
		parties = append(parties, PartyState{
			ID: "player_party", EconAxis: 0.0, InstAxis: 0.5, ApprovalPct: 42,
			Tier: PartyTierPlayer, FoundedByActor: true, CandidateIDs: []kernel.EntityID{1, 2, 3},
		})
		res := RunSpatialElection(rng, cc, parties, 0.02, 0.03, 0.05, 68)
		vSum, sSum := 0, 0
		for _, v := range res.VoteSharesBps {
			vSum += v
		}
		for _, s := range res.SeatSharesBps {
			sSum += s
		}
		if vSum != 10000 || sSum != 10000 {
			t.Fatalf("%s election conservation broken: votes=%d seats=%d", cc.ISO3, vSum, sSum)
		}
		if len(res.CoalitionIDs) == 0 || res.LeadPartyID == "" {
			t.Fatalf("%s failed to form coalition: %+v", cc.ISO3, res)
		}
	}

	// D'Hondt edge cases: empty, threshold excludes all -> fallback, remainder distribution.
	if got := AllocateSeatsDHondt(nil, 100, 400); len(got) != 0 {
		t.Fatalf("expected empty D'Hondt result, got %v", got)
	}
	dhFallback := AllocateSeatsDHondt([]int{300, 300, 300}, 3, 5000)
	if dhFallback[0]+dhFallback[1]+dhFallback[2] != 10000 {
		t.Fatalf("D'Hondt fallback seat sum = %d, want 10000 (got %v)", dhFallback[0]+dhFallback[1]+dhFallback[2], dhFallback)
	}

	// CubeLaw default exponent & normalizeToBps zero-weight edge case.
	cl := AllocateSeatsCubeLaw([]float64{0.6, 0.4}, 0)
	if cl[0]+cl[1] != 10000 || cl[0] <= 6000 {
		t.Fatalf("CubeLaw should amplify majority: got %v", cl)
	}
	if z := normalizeToBps([]float64{0, 0}); z[0] != 10000 || z[1] != 0 {
		t.Fatalf("normalizeToBps all-zero got %v, want [10000 0]", z)
	}
	if empty := normalizeToBps(nil); len(empty) != 0 {
		t.Fatalf("normalizeToBps nil got %v", empty)
	}

	// FormMWCCCoalition: empty, outright majority, exact 5000/5000 tie fallback, single party <=5000 fallback.
	if ids, lead, d := FormMWCCCoalition(nil); ids != nil || lead != "" || d != 0 {
		t.Fatalf("empty MWCC got %v %q %f", ids, lead, d)
	}
	if ids, lead, d := FormMWCCCoalition([]PartyState{{ID: "maj", SeatShareBps: 5200}}); !slices.Equal(ids, []string{"maj"}) || lead != "maj" || d != 0 {
		t.Fatalf("majority MWCC got %v %q %f", ids, lead, d)
	}
	tieIDs, tieLead, tieDiam := FormMWCCCoalition([]PartyState{
		{ID: "a", EconAxis: -0.5, InstAxis: 0.2, SeatShareBps: 5000},
		{ID: "b", EconAxis: 0.5, InstAxis: 0.2, SeatShareBps: 5000},
	})
	if len(tieIDs) != 2 || tieLead != "a" || math.Abs(tieDiam-1.0) > 1e-6 {
		t.Fatalf("50/50 tie MWCC got ids=%v lead=%q diam=%f", tieIDs, tieLead, tieDiam)
	}
	singleIDs, singleLead, _ := FormMWCCCoalition([]PartyState{{ID: "solo", SeatShareBps: 4000}})
	if !slices.Equal(singleIDs, []string{"solo"}) || singleLead != "solo" {
		t.Fatalf("single minority MWCC got ids=%v lead=%q", singleIDs, singleLead)
	}
	if d := CoalitionIdeologicalDiameter([]PartyState{{ID: "one"}}); d != 0 {
		t.Fatalf("single party diameter = %f, want 0", d)
	}

	// MonthlyNoConfidenceHazard branches.
	if h := MonthlyNoConfidenceHazard(0, 60); h != 0 {
		t.Fatalf("zero diameter stable hazard = %f, want 0", h)
	}
	if h := MonthlyNoConfidenceHazard(0, 25); h != 0.004 {
		t.Fatalf("zero diameter unstable hazard = %f, want 0.004", h)
	}
	if h := MonthlyNoConfidenceHazard(1.2, 40); h <= 0.004 || h > 0.06 {
		t.Fatalf("positive diameter hazard = %f out of expected range", h)
	}

	// CanonicalCoalitionFromParties all 4 canonical outputs + empty fallback.
	if tag := CanonicalCoalitionFromParties(nil, nil); tag != CoalitionCentrist {
		t.Fatalf("empty canonical tag = %q, want centrist", tag)
	}
	if tag := CanonicalCoalitionFromParties([]PartyState{{ID: "s", SeatShareBps: 6000, EconAxis: -0.4, InstAxis: -0.4}}, []string{"s"}); tag != CoalitionStateCap {
		t.Fatalf("got %q, want %q", tag, CoalitionStateCap)
	}
	if tag := CanonicalCoalitionFromParties([]PartyState{{ID: "p", SeatShareBps: 6000, EconAxis: 0.0, InstAxis: -0.4}}, []string{"p"}); tag != CoalitionPopulist {
		t.Fatalf("got %q, want %q", tag, CoalitionPopulist)
	}
	if tag := CanonicalCoalitionFromParties([]PartyState{{ID: "p2", SeatShareBps: 6000, EconAxis: -0.5, InstAxis: 0.1}}, []string{"p2"}); tag != CoalitionPopulist {
		t.Fatalf("got %q, want %q", tag, CoalitionPopulist)
	}
	if tag := CanonicalCoalitionFromParties([]PartyState{{ID: "m", SeatShareBps: 6000, EconAxis: 0.5, InstAxis: 0.5}}, []string{"m"}); tag != CoalitionProMarket {
		t.Fatalf("got %q, want %q", tag, CoalitionProMarket)
	}
}

func TestV450PoliticsGovernanceBudgetOddsInterruptsAndPolicies(t *testing.T) {
	t.Parallel()

	if r, c := UpdateEndogenousGovernance(nil, 50); r != 0 || c != 0 {
		t.Fatalf("nil governance update = %f,%f", r, c)
	}
	cc := CountryComponent{
		ISO3: "USA", Region: "north_america", RegimeType: "democracy",
		GDPPerCapitaUSD: 75000, DebtToGDP: 1.45, RecentScandalCount: 2,
		RuleOfLaw: 80, CorruptionIndex: 75,
		Parties: []PartyState{{ID: "r", SeatShareBps: 5500, InstAxis: 0.6, IsRuling: true}},
	}
	_, _ = UpdateEndogenousGovernance(&cc, 0) // stability <= 0 fallback branch
	if cc.RecentScandalCount != 1 {
		t.Fatalf("expected RecentScandalCount to decrement to 1, got %d", cc.RecentScandalCount)
	}

	if d := GovernanceTaxLeakageDrag(0, 0); d != 0 {
		t.Fatalf("zero governance tax drag = %f, want 0", d)
	}
	if d := GovernanceTaxLeakageDrag(85, 85); d >= 0 {
		t.Fatalf("clean governance should yield negative drag (compliance dividend), got %f", d)
	}
	if d := GovernanceTaxLeakageDrag(30, 30); d <= 0 || d > 0.015 {
		t.Fatalf("weak governance tax drag = %f out of range", d)
	}
	if sp := SovereignGovernanceSpread(0, 0); sp != 0 {
		t.Fatalf("zero sovereign spread = %f, want 0", sp)
	}
	if sp := SovereignGovernanceSpread(80, 80); sp != 0 {
		t.Fatalf("high RoL sovereign spread = %f, want 0", sp)
	}
	if sp := SovereignGovernanceSpread(30, 30); sp <= 0 || sp > 0.018 {
		t.Fatalf("weak RoL sovereign spread = %f out of range", sp)
	}
	if fm := BusinessPermittingFrictionMult(0, 0); fm != 1.0 {
		t.Fatalf("zero friction mult = %f, want 1.0", fm)
	}
	if fm := BusinessPermittingFrictionMult(90, 90); fm <= 1.0 || fm > 1.03 {
		t.Fatalf("high RoL friction mult = %f out of range", fm)
	}

	budget := DefaultNationalBudget(CountryComponent{IncomeTaxRate: -0.05})
	if budget.TaxRatePct != 0 {
		t.Fatalf("negative income tax should clamp to 0, got %f", budget.TaxRatePct)
	}
	bal := ComputeNationalBudgetFiscalBalance(budget, CountryComponent{IncomeTaxRate: 0})
	if bal < -0.09 || bal > 0.06 {
		t.Fatalf("fiscal balance %f out of clamp bounds", bal)
	}

	oddsMajor := ComputePrimaryContestOdds(16, 75, 65, true, NominationMajor, 3)
	oddsMinor := ComputePrimaryContestOdds(16, 75, 65, true, NominationMinor, 1)
	if oddsMinor.FinalOdds <= oddsMajor.FinalOdds {
		t.Fatalf("expected minor path with 1 rival (%f) > major path with 3 rivals (%f)", oddsMinor.FinalOdds, oddsMajor.FinalOdds)
	}

	imp := BuildConstitutionalImpeachmentInterrupt(10, 0.55, "modern.civic.title.president")
	if imp.StoryletID != StoryletConstitutionalImpeachment || len(imp.Choices) != 3 {
		t.Fatalf("unexpected impeachment interrupt: %+v", imp)
	}
	rec := BuildVoterRecallInterrupt(11, 0.62, "modern.civic.title.mayor")
	if rec.StoryletID != StoryletVoterRecall || len(rec.Choices) != 2 {
		t.Fatalf("unexpected recall interrupt: %+v", rec)
	}
	vnc := BuildVoteOfNoConfidenceInterrupt(12, 0.45, 0.88)
	if vnc.StoryletID != StoryletVoteOfNoConfidence || len(vnc.Choices) != 3 {
		t.Fatalf("unexpected no-confidence interrupt: %+v", vnc)
	}

	// ApplyCivicPolicyEffects across all 16 policy branches + nil guard.
	ApplyCivicPolicyEffects(nil, 0, nil, nil, nil, nil, CivicPolicyTaxCut, 4)
	ws := kernel.NewWorldState(7, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
	cEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{"modern:stat:stability": 60}})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:reputation": 50}})
	pc := &PersonComponent{ResidenceCountryID: cEnt.ID, CivicOffice: &CivicOfficeState{ApprovalRating: 50, Rung: 4}}
	country := &CountryComponent{
		ISO3: "USA", Region: "north_america", GDPPerCapitaUSD: 70000, LifeExpectancy: 78,
		IncomeTaxRate: 0.25, CapitalControlRate: 0.10, RuleOfLaw: 65, CorruptionIndex: 65,
		SanctionRisk: 0.20, LayoffEPLMult: 1.0,
	}
	city := &CityComponent{CostOfLivingMult: 1.0, RentIndex: 1.0, PropertyIndex: 1.0, BuildingCodeResilience: 0.50}

	allPolicies := []string{
		CivicPolicyLocalPolicing, CivicPolicyLocalCostRelief, CivicPolicyRegionalZoning,
		CivicPolicyRegionalInfra, CivicPolicyDisasterPrep, CivicPolicyTaxCut, CivicPolicyTaxHike,
		CivicPolicyEaseControls, CivicPolicyEduFunding, CivicPolicyHealthSubsidy,
		CivicPolicyAntiCorruption, CivicPolicyJudicialReform, CivicPolicyDefenseAct,
		CivicPolicyForeignTradeAct, CivicPolicyLaborReform, CivicPolicyCivicInfraBill,
	}
	for _, pol := range allPolicies {
		ApplyCivicPolicyEffects(ws, 0, actor, pc, country, city, pol, 4)
	}
	if city.LocalPolicingBonusUntil != ws.Clock.Tick+12 {
		t.Fatalf("LocalPolicingBonusUntil = %d, want %d", city.LocalPolicingBonusUntil, ws.Clock.Tick+12)
	}
	if country.EducationFundingMult <= 1.0 {
		t.Fatalf("EducationFundingMult = %f, want > 1.0", country.EducationFundingMult)
	}
	if country.HealthcareOOPShare <= 0 {
		t.Fatalf("HealthcareOOPShare = %f, want > 0", country.HealthcareOOPShare)
	}
	if country.RuleOfLaw <= 65 || country.CorruptionIndex <= 65 {
		t.Fatalf("expected governance lift, got RoL=%f CPI=%f", country.RuleOfLaw, country.CorruptionIndex)
	}
	if cEnt.BaseStats["modern:stat:stability"] != 62.5 {
		t.Fatalf("DefenseAct stability = %f, want 62.5", cEnt.BaseStats["modern:stat:stability"])
	}
	if country.LayoffEPLMult <= 1.0 {
		t.Fatalf("LaborReform LayoffEPLMult = %f, want > 1.0", country.LayoffEPLMult)
	}
	if pc.CivicOffice.ApprovalRating <= 50 || actor.BaseStats["core:stat:reputation"] <= 50 {
		t.Fatalf("expected approval and reputation boosts")
	}
}

func TestV450TypologyFullCoverage(t *testing.T) {
	t.Parallel()

	all := AllArchetypes()
	if len(all) != 16 {
		t.Fatalf("AllArchetypes len=%d, want 16", len(all))
	}
	for i, a := range all {
		if got := ArchetypeByCode(a.Code); got.Code != a.Code {
			t.Fatalf("ArchetypeByCode(%q) = %q", a.Code, got.Code)
		}
		// Check vector -> code/index bijection for all 16 quadrants.
		var vec [4]int8
		if i&8 != 0 {
			vec[0] = 20
		} else {
			vec[0] = -20
		}
		if i&4 != 0 {
			vec[1] = 20
		} else {
			vec[1] = -20
		}
		if i&2 != 0 {
			vec[2] = 20
		} else {
			vec[2] = -20
		}
		if i&1 != 0 {
			vec[3] = 20
		} else {
			vec[3] = -20
		}
		if ArchetypeIndex(vec) != i || ArchetypeCode(vec) != a.Code || ArchetypeFor(vec).Code != a.Code {
			t.Fatalf("quadrant %d mismatch: idx=%d code=%q want=%q", i, ArchetypeIndex(vec), ArchetypeCode(vec), a.Code)
		}
	}
	if got := ArchetypeByCode("ZZZZ"); got.Code != "RSKM" {
		t.Fatalf("unknown ArchetypeByCode = %q, want RSKM", got.Code)
	}
	if clampTypologyInt8(-150) != -100 || clampTypologyInt8(150) != 100 {
		t.Fatal("clampTypologyInt8 failed bounds")
	}
	if clampTypologyPrior(-99) != -35 || clampTypologyPrior(99) != 35 {
		t.Fatal("clampTypologyPrior failed bounds")
	}
	if TypologyAgeAlpha(8) != 0 || TypologyAgeAlpha(60) != 0.85 {
		t.Fatal("TypologyAgeAlpha clamp failed")
	}

	// ComputeTemperamentPrior with temperament, heritage, dual citizenship, emigrated, and all trait buckets.
	priorPC := PersonComponent{
		Innate:              InnateAttributes{Intellect: 18, Physique: 15, Charisma: 14, Willpower: 16, Luck: 17},
		LatentAptitudes:     LatentAptitudes{Verbal: 16, Aesthetic: 14, Strategic: 15, Kinesthetic: 12, Practical: 6, Analytical: 17, Empathic: 14},
		Heritage:            []HeritageShare{{EthnicityID: "us", WeightBPS: 5000}, {EthnicityID: "jp", WeightBPS: 5000}},
		CitizenshipISO3s:    []string{"USA", "JPN"},
		EmigratedUnderAge12: true,
		Temperament:         &ChildhoodTemperament{Surgency: 80, NegativeAffectivity: 30, EffortfulControl: 75},
		Traits: []string{
			"curious", "traditional", "ambitious", "frugal", "diligent",
			"empathetic", "creative", "calculating", "reckless",
		},
	}
	p := ComputeTemperamentPrior(priorPC)
	for i, val := range p {
		if val < -35 || val > 35 {
			t.Fatalf("prior[%d]=%f out of [-35,35]", i, val)
		}
	}

	// EnsurePersonTypology: nil, zero-sentinel, and idempotency.
	if EnsurePersonTypology(nil) {
		t.Fatal("EnsurePersonTypology(nil) should return false")
	}
	neutral := PersonComponent{Innate: InnateAttributes{Intellect: 10, Physique: 10, Charisma: 10, Willpower: 10, Luck: 10}}
	if !EnsurePersonTypology(&neutral) {
		t.Fatal("first EnsurePersonTypology should mutate")
	}
	if EnsurePersonTypology(&neutral) {
		t.Fatal("second EnsurePersonTypology must be idempotent no-op")
	}

	// InheritChildTypology: both, A-only, B-only, neither.
	pa := PersonComponent{Typology: [4]int8{80, -40, 60, -20}}
	pb := PersonComponent{Typology: [4]int8{-80, 40, -60, 20}}
	cBoth := InheritChildTypology(&pa, &pb, PersonComponent{})
	cA := InheritChildTypology(&pa, nil, PersonComponent{})
	cB := InheritChildTypology(nil, &pb, PersonComponent{})
	cNone := InheritChildTypology(nil, nil, PersonComponent{})
	if cBoth == ([4]int8{}) || cA[0] <= cB[0] || cNone == ([4]int8{}) {
		t.Fatalf("unexpected InheritChildTypology outputs: both=%v A=%v B=%v none=%v", cBoth, cA, cB, cNone)
	}

	// ComputeLiveTypology guards + full telemetry coverage (both rooted/steadfast/kinship/material AND global/bold/ambition/civic).
	if got := ComputeLiveTypology(nil, nil, 0); got != ([4]int8{1, 0, 0, 0}) {
		t.Fatalf("nil ComputeLiveTypology = %v", got)
	}
	comps := kernel.NewComponentRegistry()
	if err := RegisterAll(comps); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(450, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
	if got := ComputeLiveTypology(ws, comps, 9999); got != ([4]int8{1, 0, 0, 0}) {
		t.Fatalf("missing entity ComputeLiveTypology = %v", got)
	}
	noCompEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	if got := ComputeLiveTypology(ws, comps, noCompEnt.ID); got != ([4]int8{1, 0, 0, 0}) {
		t.Fatalf("no-person-comp ComputeLiveTypology = %v", got)
	}

	cityA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	bondEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	depEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	luxEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(prop, comps, CompProperty, PropertyComponent{CityID: cityA.ID, CurrentValue: 100_000_000, Currency: "usd"})
	_ = kernel.SetComponent(bondEnt, comps, CompBond, BondHoldingComponent{Principal: 5_000_000, Currency: "usd"})
	_ = kernel.SetComponent(depEnt, comps, CompDeposit, DepositComponent{Principal: 5_000_000, Currency: "usd"})
	_ = kernel.SetComponent(luxEnt, comps, CompItem, ItemComponent{Slot: "yacht", PurchasePrice: 50_000_000, Currency: "usd"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mkt.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bondEnt.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: depEnt.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: luxEnt.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 85})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 90})

	_ = ws.Ledger.Mint(0, actor.ID, "usd", 20_000_000, "init")

	richPC := PersonComponent{
		AgeYears:            42,
		BirthCityID:         cityA.ID,
		ResidenceCityID:     cityA.ID,
		SettledMonthsInCity: 180,
		HeritageLangIDs:     []string{"en"},
		SemesterExchange:    &SemesterExchangeState{HostISO3: "DEU"},
		EarnedDegrees:       []EarnedDegree{{Tier: "bachelor", StudyAbroad: true}},
		RecentMoveTicks:     []kernel.Tick{12},
		CountryStayMonths:   map[string]int{"USA": 200, "DEU": 24},
		ParentCarePlans:     []ParentCarePlan{{Mode: ParentCareHandsOn}},
		ParentCareMode:      ParentCareHandsOn,
		LPFundCommitments:   []LPFundCommitment{{ID: "lp1"}},
		ActiveSideHustles:   []ActiveSideHustleRecord{{}},
		SideHustleMonths:    12,
		UnderworldRep:       25,
		RetirementAccounts:  []RetirementAccount{{CountryISO3: "USA", WrapperKey: "401k"}},
		UnionActive:         true,
		LifestyleTier:       LifestyleUltra,
		CareerHistory:       []TrackExperience{{PeakRung: 4, TotalMonths: 60}},
		CivicOffice:         &CivicOfficeState{Rung: 2},
		SportsProfile:       &SportsCareerState{Active: true, ChampionshipTitles: 2},
		IdolCareer:          &IdolCareerState{Active: true},
		Symphony:            &SymphonyCareerState{Active: true},
		BandwidthUsed:       90,
		ChildDev:            &ChildDevState{},
		Remittances:         []RemittanceOrder{{ID: "rem1"}},
		TrustFunds:          []TrustFundAccount{{Kind: TrustKindChildTrust}},
		FoundationChairRole: true,
		ChildhoodActivity:   "arts",
		RetirementPursuit:   "mentoring",
		FamilyOfficeID:      77,
		OffshoreBalanceUSD:  10_000_000,
	}
	_ = kernel.SetComponent(actor, comps, CompPerson, richPC)
	_ = kernel.SetComponent(actor, comps, CompCareer, CareerComponent{Rung: 5, TenureMonths: 84})
	_ = kernel.SetComponent(actor, comps, CompCreative, CreativeStudioComponent{
		Catalog: []CreativeWorkRecord{{ID: "w1", AwardTier: "gold"}},
	})
	_ = kernel.SetComponent(actor, comps, CompHobbies, HobbiesComponent{
		Hobbies: []HobbyRecord{{Active: true, Domain: HobbyDomainArts, Discipline: HobbyVolunteering}},
	})
	live := ComputeLiveTypology(ws, comps, actor.ID)
	if live == ([4]int8{}) {
		t.Fatal("ComputeLiveTypology returned zero vector")
	}

	// Test LifestyleComfortable and LifestyleLuxury + LifestyleFrugal branches.
	for _, tier := range []string{LifestyleFrugal, LifestyleComfortable, LifestyleLuxury} {
		richPC.LifestyleTier = tier
		_ = kernel.SetComponent(actor, comps, CompPerson, richPC)
		_ = ComputeLiveTypology(ws, comps, actor.ID)
	}

	// ApplyAnnualNPCTypologyDrift across branches and bounds.
	ApplyAnnualNPCTypologyDrift(nil, nil, nil, CareerComponent{}, false)
	driftPC := PersonComponent{
		AgeYears: 35, BirthCityID: cityA.ID, ResidenceCityID: cityA.ID,
		Traits: []string{"frugal", "empathetic"}, LifestyleTier: LifestyleModest,
		Typology: [4]int8{-99, -99, -99, 99},
	}
	ApplyAnnualNPCTypologyDrift(ws, actor, &driftPC, CareerComponent{Rung: 4, TenureMonths: 100}, true)
	if driftPC.Typology[AxisHorizon] != -100 || driftPC.Typology[AxisVenture] != -100 || driftPC.Typology[AxisPurpose] != 100 {
		t.Fatalf("unexpected clamped drift: %v", driftPC.Typology)
	}
	farCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	soloEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	driftPC2 := PersonComponent{
		AgeYears: 30, BirthCityID: cityA.ID, ResidenceCityID: farCity.ID,
		Traits: []string{"ambitious"}, LifestyleTier: LifestyleLuxury,
		Typology: [4]int8{99, 99, 99, -99},
	}
	ApplyAnnualNPCTypologyDrift(ws, soloEnt, &driftPC2, CareerComponent{Rung: 4, TenureMonths: 12}, true)
	if driftPC2.Typology[AxisHorizon] != 100 || driftPC2.Typology[AxisDevotion] != 100 || driftPC2.Typology[AxisPurpose] != -100 {
		t.Fatalf("unexpected upper-clamped drift: %v", driftPC2.Typology)
	}

	// TypologyCompatibilityDelta across all 4 venture ranges and extreme alignment bounds.
	if got := TypologyCompatibilityDelta([4]int8{100, 0, 100, 100}, [4]int8{100, 30, 100, 100}); got != 12.0 {
		t.Fatalf("max compatibility = %f, want 12.0", got)
	}
	if got := TypologyCompatibilityDelta([4]int8{-100, -100, -100, -100}, [4]int8{100, 100, 100, 100}); got != -12.0 {
		t.Fatalf("min compatibility = %f, want -12.0", got)
	}
	dBridge := TypologyCompatibilityDelta([4]int8{0, 0, 0, 0}, [4]int8{0, 60, 0, 0})
	dSame := TypologyCompatibilityDelta([4]int8{0, 0, 0, 0}, [4]int8{0, 5, 0, 0})
	if dSame <= dBridge {
		t.Fatalf("expected small venture diff (%f) > bridge diff (%f)", dSame, dBridge)
	}

	// ComputeNPCDecisionModulators bounds & monotonicity.
	modRoot := ComputeNPCDecisionModulators([4]int8{-100, -100, -100, -100})
	modGlob := ComputeNPCDecisionModulators([4]int8{100, 100, 100, 100})
	if math.Abs(modRoot.DomesticRelocSplit-0.92) > 1e-9 || math.Abs(modGlob.DomesticRelocSplit-0.35) > 1e-9 {
		t.Fatalf("unexpected DomesticRelocSplit: root=%f glob=%f", modRoot.DomesticRelocSplit, modGlob.DomesticRelocSplit)
	}
	if math.Abs(modRoot.RelocHazardMult-0.60) > 1e-9 || math.Abs(modGlob.RelocHazardMult-1.55) > 1e-9 {
		t.Fatalf("unexpected RelocHazardMult: root=%f glob=%f", modRoot.RelocHazardMult, modGlob.RelocHazardMult)
	}
	if math.Abs(modRoot.VentureInviteMult-0.55) > 1e-9 || math.Abs(modGlob.VentureInviteMult-1.65) > 1e-9 {
		t.Fatalf("unexpected VentureInviteMult: root=%f glob=%f", modRoot.VentureInviteMult, modGlob.VentureInviteMult)
	}
	if math.Abs(modRoot.CoResidenceBias-0.30) > 1e-9 || math.Abs(modGlob.CoResidenceBias-(-0.25)) > 1e-9 {
		t.Fatalf("unexpected CoResidenceBias: root=%f glob=%f", modRoot.CoResidenceBias, modGlob.CoResidenceBias)
	}
	if math.Abs(modRoot.PurposeCivicBias-0.0) > 1e-9 || math.Abs(modGlob.PurposeCivicBias-1.0) > 1e-9 {
		t.Fatalf("unexpected PurposeCivicBias: root=%f glob=%f", modRoot.PurposeCivicBias, modGlob.PurposeCivicBias)
	}

	// TypologyFogTier, DominantAxisIndex, GenerationalContrastAxis.
	if TypologyFogTier(0, true, false) != 3 || TypologyFogTier(72, false, false) != 3 ||
		TypologyFogTier(55, false, false) != 2 || TypologyFogTier(42, false, true) != 2 ||
		TypologyFogTier(30, false, false) != 1 || TypologyFogTier(10, false, true) != 1 ||
		TypologyFogTier(10, false, false) != 0 {
		t.Fatal("TypologyFogTier tier mapping mismatch")
	}
	if got := DominantAxisIndex([4]int8{10, -85, 40, -20}); got != AxisVenture {
		t.Fatalf("DominantAxisIndex = %d, want %d", got, AxisVenture)
	}
	if got := GenerationalContrastAxis([4]int8{-50, 20, -60, 10}, [4]int8{50, 20, 40, 10}); got != AxisHorizon {
		t.Fatalf("GenerationalContrastAxis = %d, want %d", got, AxisHorizon)
	}
	if got := GenerationalContrastAxis([4]int8{10, 20, 30, 40}, [4]int8{20, 30, 40, 50}); got != -1 {
		t.Fatalf("GenerationalContrastAxis no contrast = %d, want -1", got)
	}
}
