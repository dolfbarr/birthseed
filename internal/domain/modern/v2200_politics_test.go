package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2200PartiesAcrossFiveRegimeFamiliesAndOfficeLadder(t *testing.T) {
	t.Parallel()

	cases := []struct {
		iso       string
		track     string
		semiConst bool
		minCount  int
		maxCount  int
		wantBan   bool
	}{
		{"DEU", modern.CivicTrackCPARM, false, 5, 6, false},
		{"USA", modern.CivicTrackCPRES, false, 4, 5, false},
		{"RUS", modern.CivicTrackMDP, false, 4, 5, false},
		{"CHN", modern.CivicTrackOPB, false, 3, 4, true},
		{"SAU", modern.CivicTrackMJA, false, 3, 4, true},
		{"MAR", modern.CivicTrackMJA, true, 3, 4, false},
	}
	for _, tc := range cases {
		parties := modern.SeedCountryParties(tc.iso, tc.track, tc.semiConst, 22001)
		if len(parties) < tc.minCount || len(parties) > tc.maxCount {
			t.Fatalf("%s (%s): got %d parties, want [%d,%d]", tc.iso, tc.track, len(parties), tc.minCount, tc.maxCount)
		}
		hasBanned := false
		hasRuling := false
		for _, p := range parties {
			if p.ID == "" || p.EconAxis < -1 || p.EconAxis > 1 || p.InstAxis < -1 || p.InstAxis > 1 {
				t.Fatalf("%s invalid party axes/ID: %+v", tc.iso, p)
			}
			if p.Banned {
				hasBanned = true
			}
			if p.IsRuling {
				hasRuling = true
			}
		}
		if hasBanned != tc.wantBan {
			t.Fatalf("%s banned=%v, want %v", tc.iso, hasBanned, tc.wantBan)
		}
		if !hasRuling {
			t.Fatalf("%s expected ruling party", tc.iso)
		}
	}

	// Verify 8 constitutional roles & 6 cabinet portfolios.
	roles := modern.AllConstitutionalRoles()
	if len(roles) != 8 {
		t.Fatalf("expected 8 constitutional roles, got %d", len(roles))
	}
	ports := modern.AllCabinetPortfolios()
	if len(ports) != 6 {
		t.Fatalf("expected 6 cabinet portfolios, got %d", len(ports))
	}
	for _, role := range roles {
		rung := modern.RoleToRung(role, 1)
		if rung < 1 || rung > 5 {
			t.Fatalf("role %s -> invalid rung %d", role, rung)
		}
		if age := modern.CivicRoleMinAge(role, rung); age < 21 || age > 35 {
			t.Fatalf("role %s min age %d out of bounds", role, age)
		}
		if sal := modern.CivicRoleSalaryMult(role, rung); sal <= 0 {
			t.Fatalf("role %s salary mult <= 0", role)
		}
		for _, track := range []string{modern.CivicTrackCPARM, modern.CivicTrackCPRES, modern.CivicTrackMDP, modern.CivicTrackOPB, modern.CivicTrackMJA} {
			tk := modern.CivicTitleKeyForRole(track, true, rung, role, modern.CabinetFinance)
			if tk == "" {
				t.Fatalf("empty title key for %s/%s", track, role)
			}
		}
	}
	for _, p := range ports {
		if !modern.IsValidCabinetPortfolio(p) {
			t.Fatalf("expected valid portfolio %s", p)
		}
		if tk := modern.CivicTitleKeyForRole(modern.CivicTrackCPRES, false, 4, modern.OfficeRoleCabinet, p); tk != "modern.civic.title.cabinet_"+p {
			t.Fatalf("unexpected cabinet title key: %s", tk)
		}
	}
	if !modern.CivicRoleSupportsAppointment(modern.CivicTrackCPRES, modern.OfficeRoleCabinet, 4) {
		t.Fatal("expected Cabinet Minister appointable in CPRES")
	}
	if modern.CivicRoleIsElectoral(modern.CivicTrackCPRES, false, modern.OfficeRoleCabinet, 4) {
		t.Fatal("expected Cabinet Minister non-electoral")
	}
	if !modern.IsHeadOfGovernment(&modern.CivicOfficeState{Rung: 4}, modern.CivicTrackCPRES) {
		t.Fatal("expected legacy R4 President backward-compatible with IsHeadOfGovernment")
	}
	if !modern.IsHeadOfGovernment(&modern.CivicOfficeState{Rung: 5, OfficeRole: modern.OfficeRoleHeadOfGov}, modern.CivicTrackCPARM) {
		t.Fatal("expected R5 HeadOfGov recognized")
	}
	if !modern.IsSeniorStatespersonRole(modern.OfficeRoleGovernor, 3, modern.CivicTrackCPRES) {
		t.Fatal("expected Governor eligible for post-office loop")
	}
	if modern.DefaultRoleForRung(modern.CivicTrackOPB, 3) != modern.OfficeRoleGovernor {
		t.Fatal("expected OPB R3 default role to be governor")
	}
	if modern.DefaultRoleForRung(modern.CivicTrackCPRES, 5) != modern.OfficeRoleHeadOfGov {
		t.Fatal("expected R5 default role to be head_of_gov")
	}
}

func TestV2200SpatialVotingDHondtCubeLawMWCCAndGovernance(t *testing.T) {
	t.Parallel()

	// 1. 7 voter blocs sum to 1.0 and shift endogenously with macro stress.
	cc := modern.CountryComponent{ISO3: "DEU", CivicTrack: modern.CivicTrackCPARM, GDPPerCapitaUSD: 52000, IncomeGini: 0.31, LifeExpectancy: 81, RuleOfLaw: 88, CorruptionIndex: 78, DebtToGDP: 0.65}
	blocsGood := modern.ComputeVoterBlocs(cc, 0.04, 0.02, 0.035, 85)
	blocsBad := modern.ComputeVoterBlocs(cc, -0.03, 0.18, 0.14, 35)
	if len(blocsGood) != 7 || len(blocsBad) != 7 {
		t.Fatalf("expected 7 voter blocs, got %d / %d", len(blocsGood), len(blocsBad))
	}
	var wSum float64
	for _, b := range blocsGood {
		wSum += b.Weight
	}
	if math.Abs(wSum-1.0) > 1e-6 {
		t.Fatalf("voter bloc weights sum = %.6f, want 1.0", wSum)
	}
	if blocsBad[0].InstAxis >= blocsGood[0].InstAxis {
		t.Fatalf("expected stagflation crisis to pull Working bloc InstAxis negative: bad=%.2f good=%.2f", blocsBad[0].InstAxis, blocsGood[0].InstAxis)
	}

	// 2. Exact D'Hondt PR threshold & sum == 10,000 bps.
	dh := modern.AllocateSeatsDHondt([]int{3600, 3000, 2000, 1100, 300}, 100, 400)
	if dh[4] != 0 {
		t.Fatalf("expected 3%% party below 4%% PR threshold to get 0 seats, got %d", dh[4])
	}
	sumDH := 0
	for _, s := range dh {
		sumDH += s
	}
	if sumDH != 10000 {
		t.Fatalf("D'Hondt seat bps sum = %d, want 10000", sumDH)
	}

	// 3. Empirical Cube Law v^2.6 amplifies plurality winner and sums to 10,000 bps.
	cl := modern.AllocateSeatsCubeLaw([]float64{0.55, 0.45}, 2.6)
	if cl[0] <= 5500 || cl[0]+cl[1] != 10000 {
		t.Fatalf("unexpected Cube Law amplification: %+v", cl)
	}

	// 4. Laver-Sergenti MWCC minimizes D(C) and quadratic no-confidence hazard grows with D(C)^2.
	parties := []modern.PartyState{
		{ID: "left", EconAxis: -0.7, InstAxis: 0.5, SeatShareBps: 2600},
		{ID: "center_l", EconAxis: -0.2, InstAxis: 0.6, SeatShareBps: 2700},
		{ID: "center_r", EconAxis: 0.25, InstAxis: 0.65, SeatShareBps: 2600},
		{ID: "far_right", EconAxis: 0.8, InstAxis: -0.6, SeatShareBps: 2100},
	}
	coal, lead, diam := modern.FormMWCCCoalition(parties)
	if len(coal) != 2 || lead == "" || diam <= 0 || diam > 0.6 {
		t.Fatalf("expected tight center MWCC, got coal=%v lead=%s diam=%.3f", coal, lead, diam)
	}
	hLow := modern.MonthlyNoConfidenceHazard(0.25, 75)
	hHigh := modern.MonthlyNoConfidenceHazard(1.20, 75)
	if hHigh <= hLow*4.0 {
		t.Fatalf("expected quadratic D(C)^2 hazard scaling: low=%.4f high=%.4f", hLow, hHigh)
	}

	// 5. Spatial election end-to-end for CPARM and CPRES.
	rng := kernel.SplitRNG(22002, "spatial_test", 1, 1)
	deuParties := modern.SeedCountryParties("DEU", modern.CivicTrackCPARM, false, 22002)
	resCPARM := modern.RunSpatialElection(rng, cc, deuParties, 0.03, 0.02, 0.04, 82)
	if resCPARM.LeadPartyID == "" || len(resCPARM.CoalitionIDs) == 0 {
		t.Fatalf("expected valid CPARM spatial election result: %+v", resCPARM)
	}
	ccUS := modern.CountryComponent{ISO3: "USA", CivicTrack: modern.CivicTrackCPRES, GDPPerCapitaUSD: 78000, IncomeGini: 0.41, LifeExpectancy: 78}
	usParties := modern.SeedCountryParties("USA", modern.CivicTrackCPRES, false, 22003)
	resCPRES := modern.RunSpatialElection(rng, ccUS, usParties, 0.03, 0.025, 0.04, 78)
	if resCPRES.LeadPartyID == "" {
		t.Fatalf("expected valid CPRES spatial election result: %+v", resCPRES)
	}

	// 6. Endogenous RuleOfLaw & CorruptionIndex + governance macro/bond/firm couplings.
	ccGov := modern.CountryComponent{
		ISO3: "TUR", Region: "mena", GDPPerCapitaUSD: 14000, RuleOfLaw: 45, CorruptionIndex: 40,
		DebtToGDP: 1.15, RecentScandalCount: 3,
		Parties: []modern.PartyState{{ID: "auth", InstAxis: -0.7, SeatShareBps: 7000, InCoalition: true, IsRuling: true}},
	}
	dRoL, dCPI := modern.UpdateEndogenousGovernance(&ccGov, 45)
	if dRoL >= 0 || dCPI >= 0 {
		t.Fatalf("expected illiberal coalition + scandals + high debt to erode RoL/CPI, got dRoL=%.2f dCPI=%.2f", dRoL, dCPI)
	}
	if modern.GovernanceTaxLeakageDrag(25, 30) <= modern.GovernanceTaxLeakageDrag(85, 90) {
		t.Fatal("expected high corruption to increase fiscal tax leakage drag")
	}
	if modern.SovereignGovernanceSpread(30, 28) <= 0 || modern.SovereignGovernanceSpread(82, 75) != 0 {
		t.Fatal("expected governance sovereign spread strictly positive for low RoL and 0 for high RoL")
	}
	if modern.BusinessPermittingFrictionMult(85, 85) <= modern.BusinessPermittingFrictionMult(25, 25) {
		t.Fatal("expected cleaner governance to improve business permitting multiplier")
	}

	// 7. National budget, primary odds & constitutional interrupt builders.
	bud := modern.DefaultNationalBudget(cc)
	bal := modern.ComputeNationalBudgetFiscalBalance(bud, cc)
	if math.IsNaN(bal) || bal < -0.10 || bal > 0.10 {
		t.Fatalf("unexpected fiscal balance %.4f", bal)
	}
	primMajor := modern.ComputePrimaryContestOdds(13, 72, 60, true, modern.NominationMajor, 2)
	primMinor := modern.ComputePrimaryContestOdds(13, 72, 60, true, modern.NominationMinor, 2)
	if primMinor.FinalOdds <= primMajor.FinalOdds {
		t.Fatalf("expected minor party primary barrier lower than major: minor=%.2f major=%.2f", primMinor.FinalOdds, primMajor.FinalOdds)
	}
	if intr := modern.BuildConstitutionalImpeachmentInterrupt(10, 0.55, "modern.civic.title.president"); len(intr.Choices) != 3 {
		t.Fatalf("expected 3 choices on impeachment interrupt, got %d", len(intr.Choices))
	}
	if intr := modern.BuildVoterRecallInterrupt(10, 0.45, "modern.civic.title.mayor"); len(intr.Choices) != 2 {
		t.Fatalf("expected 2 choices on recall interrupt, got %d", len(intr.Choices))
	}
	if intr := modern.BuildVoteOfNoConfidenceInterrupt(10, 0.50, 0.85); len(intr.Choices) != 3 {
		t.Fatalf("expected 3 choices on no-confidence interrupt, got %d", len(intr.Choices))
	}
}
