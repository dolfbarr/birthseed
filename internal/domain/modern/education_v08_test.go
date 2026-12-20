package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV08NationalDegreeProfilesDurationsTuitionAndLocaleKeys(t *testing.T) {
	t.Parallel()

	regions := map[string]string{
		"USA": modern.EduRegionNorthAmerica,
		"CAN": modern.EduRegionNorthAmerica,
		"DEU": modern.EduRegionBolognaEU,
		"FRA": modern.EduRegionBolognaEU,
		"RUS": modern.EduRegionCIS,
		"KAZ": modern.EduRegionCIS,
		"GBR": modern.EduRegionCommonwealth,
		"SGP": modern.EduRegionCommonwealth,
		"NGA": modern.EduRegionCommonwealth,
		"BRA": modern.EduRegionLatinAmerica,
		"CHN": modern.EduRegionEastSEAsia,
		"SAU": modern.EduRegionMENAFrancoLMD,
		"PRI": modern.EduRegionNorthAmerica,
	}
	for iso, want := range regions {
		if got := modern.CountryEducationRegion(iso); got != want {
			t.Errorf("CountryEducationRegion(%s) = %q, want %q", iso, got, want)
		}
	}

	profiles := map[string]string{
		"USA": "usa", "DEU": "deu", "RUS": "rus", "JPN": "jpn",
		"SGP": "sgp", "TUR": "tur", "NGA": "nga",
		"FRA": modern.EduRegionBolognaEU, "KAZ": modern.EduRegionCIS,
		"GBR": modern.EduRegionCommonwealth, "CAN": modern.EduRegionNorthAmerica,
		"BRA": modern.EduRegionLatinAmerica, "KOR": modern.EduRegionEastSEAsia, "MAR": modern.EduRegionMENAFrancoLMD,
	}
	for iso, want := range profiles {
		if got := modern.CountryEducationProfileKey(iso); got != want {
			t.Errorf("CountryEducationProfileKey(%s) = %q, want %q", iso, got, want)
		}
		for _, tier := range modern.AllDegreeTiers() {
			if m := modern.CountryTuitionMultiplier(iso, tier); m <= 0 || m > 2.0 {
				t.Errorf("CountryTuitionMultiplier(%s, %s) out of range: %.2f", iso, tier, m)
			}
			for _, maj := range []string{"cs_ict", "medicine_clinical", "law_jurisprudence"} {
				dur := modern.CountryDegreeDurationMonths(iso, tier, maj)
				if dur < 24 || dur > 72 {
					t.Errorf("CountryDegreeDurationMonths(%s, %s, %s) out of range: %d", iso, tier, maj, dur)
				}
				fk, sk := modern.DegreeLocaleKeys(iso, tier, maj)
				if fk == "" || sk == "" {
					t.Errorf("empty locale keys for %s/%s/%s", iso, tier, maj)
				}
			}
		}
		// Unknown tier fallback.
		if d := modern.CountryDegreeDurationMonths(iso, "unknown_tier", "cs_ict"); d != 24 {
			t.Errorf("unknown tier duration(%s) = %d, want 24", iso, d)
		}
	}

	if modern.CountryDegreeDurationMonths("DEU", modern.DegreeBachelors, "cs_ict") != 36 {
		t.Fatal("expected Bologna 36m Bachelor's in Germany")
	}
	if modern.CountryDegreeDurationMonths("USA", modern.DegreeBachelors, "cs_ict") != 48 {
		t.Fatal("expected 48m Bachelor's in USA")
	}
	if !modern.ProfessionalRequiresBachelors("USA", "medicine_clinical") ||
		!modern.ProfessionalRequiresBachelors("CAN", "law_jurisprudence") ||
		!modern.ProfessionalRequiresBachelors("PRI", "medicine_clinical") ||
		!modern.ProfessionalRequiresBachelors("JPN", "law_jurisprudence") ||
		!modern.ProfessionalRequiresBachelors("KOR", "law_jurisprudence") ||
		!modern.ProfessionalRequiresBachelors("PHL", "law_jurisprudence") ||
		!modern.ProfessionalRequiresBachelors("PHL", "medicine_clinical") ||
		modern.ProfessionalRequiresBachelors("JPN", "medicine_clinical") ||
		modern.ProfessionalRequiresBachelors("KOR", "medicine_clinical") ||
		modern.ProfessionalRequiresBachelors("DEU", "medicine_clinical") ||
		modern.ProfessionalRequiresBachelors("RUS", "law_jurisprudence") {
		t.Fatal("unexpected ProfessionalRequiresBachelors result")
	}
	if !modern.PhDAllowsDirectBachelors("USA") || !modern.PhDAllowsDirectBachelors("SGP") ||
		!modern.PhDAllowsDirectBachelors("CAN") || !modern.PhDAllowsDirectBachelors("PRI") || modern.PhDAllowsDirectBachelors("DEU") {
		t.Fatal("unexpected PhDAllowsDirectBachelors result")
	}
	if !modern.DirectLLBJurisdiction("SGP") || !modern.DirectLLBJurisdiction("TUR") ||
		!modern.DirectLLBJurisdiction("NGA") || !modern.DirectLLBJurisdiction("KEN") ||
		!modern.DirectLLBJurisdiction("HKG") || modern.DirectLLBJurisdiction("USA") ||
		modern.DirectLLBJurisdiction("KOR") || modern.DirectLLBJurisdiction("PHL") {
		t.Fatal("unexpected DirectLLBJurisdiction result")
	}
	familyCounts := map[string]int{}
	for iso := range modern.All186MaxUniTierMap() {
		reg := modern.CountryEducationRegion(iso)
		if reg == modern.EduRegionGlobal {
			t.Fatalf("unexpected fallback EduRegionGlobal for canonical ISO3 %s", iso)
		}
		familyCounts[reg]++
	}
	if familyCounts[modern.EduRegionBolognaEU] == 0 ||
		familyCounts[modern.EduRegionNorthAmerica] == 0 ||
		familyCounts[modern.EduRegionCommonwealth] == 0 ||
		familyCounts[modern.EduRegionCIS] == 0 ||
		familyCounts[modern.EduRegionEastSEAsia] == 0 ||
		familyCounts[modern.EduRegionLatinAmerica] == 0 ||
		familyCounts[modern.EduRegionMENAFrancoLMD] == 0 {
		t.Fatalf("expected all 7 edu families covered in fixture: %+v", familyCounts)
	}
}

func TestV08ISCEDPortabilityMeisterParityConversionAndMajorMatch(t *testing.T) {
	t.Parallel()

	// Empty and legacy fallback.
	if degs := modern.EffectiveEarnedDegrees(nil, nil); degs != nil {
		t.Fatalf("expected nil for empty degrees, got %+v", degs)
	}
	if degs := modern.EffectiveEarnedDegrees(nil, []string{modern.DegreeBachelors}); len(degs) != 1 || degs[0].MajorID != "general" {
		t.Fatalf("unexpected legacy conversion: %+v", degs)
	}

	// Meister parity.
	ausb := []modern.EarnedDegree{{Tier: modern.DegreeVocational, MajorID: "applied_trades", CountryISO3: "DEU"}}
	if modern.HasMeisterParity(ausb, nil, "DEU") {
		t.Fatal("expected HasMeisterParity false without licensed_engineer tag")
	}
	if !modern.HasMeisterParity(ausb, []string{"licensed_engineer"}, "DEU") {
		t.Fatal("expected HasMeisterParity true for German Ausbildung + licensed_engineer")
	}
	if !modern.SatisfiesDegree(ausb, nil, modern.DegreeBachelors, "applied_trades", "DEU", true) {
		t.Fatal("expected Meister parity to satisfy technical Bachelor's")
	}
	if modern.SatisfiesDegree(ausb, nil, modern.DegreeBachelors, "medicine_clinical", "DEU", true) {
		t.Fatal("expected Meister parity NOT to satisfy medicine_clinical")
	}

	// ISCED 2011 tier equivalence across all 6 tiers + Direct LL.B.
	if !modern.SatisfiesDegree(nil, nil, "", "", "USA", false) {
		t.Fatal("empty requirement must be satisfied")
	}
	phdCS := []modern.EarnedDegree{{Tier: modern.DegreePhD, MajorID: "cs_ict", SpecializationID: "ai_ml", CountryISO3: "USA"}}
	for _, tier := range []string{modern.DegreeVocational, modern.DegreeBachelors, modern.DegreeMasters, modern.DegreePhD} {
		if !modern.SatisfiesDegree(phdCS, nil, tier, "cs_ict", "DEU", false) {
			t.Errorf("expected PhD CS to satisfy %s in DEU", tier)
		}
	}
	mbaFin := []modern.EarnedDegree{{Tier: modern.DegreeMBA, MajorID: "economics_finance", CountryISO3: "USA"}}
	if !modern.SatisfiesDegree(mbaFin, nil, modern.DegreeMBA, "economics_finance", "USA", false) {
		t.Fatal("expected MBA to satisfy MBA")
	}
	mdDEU := []modern.EarnedDegree{{Tier: modern.DegreeProfessional, MajorID: "medicine_clinical", CountryISO3: "DEU"}}
	if !modern.SatisfiesDegree(mdDEU, nil, modern.DegreeProfessional, "medicine_clinical", "USA", false) ||
		!modern.SatisfiesDegree(mdDEU, nil, modern.DegreeMasters, "medicine_clinical", "USA", false) {
		t.Fatal("expected Professional MD to satisfy professional and masters tier")
	}
	llbSGP := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "law_jurisprudence", CountryISO3: "SGP"}}
	if !modern.SatisfiesDegree(llbSGP, nil, modern.DegreeProfessional, "law_jurisprudence", "SGP", false) {
		t.Fatal("expected Direct LL.B. in SGP to satisfy professional law")
	}
	if !modern.SatisfiesAnyRequiredMajor(phdCS, nil, modern.DegreeBachelors, nil, "USA", false) ||
		!modern.SatisfiesAnyRequiredMajor(phdCS, nil, modern.DegreeBachelors, []string{"elec_energy_eng", "cs_ict"}, "USA", false) ||
		modern.SatisfiesAnyRequiredMajor(phdCS, nil, modern.DegreeBachelors, []string{"medicine_clinical"}, "USA", false) {
		t.Fatal("unexpected SatisfiesAnyRequiredMajor result")
	}

	// Conversion Master's eligibility.
	if modern.ConversionMastersEligible(llbSGP, nil, "medicine_clinical") {
		t.Fatal("medicine_clinical must never allow Conversion Master's")
	}
	if !modern.ConversionMastersEligible(llbSGP, nil, "cs_ict") {
		t.Fatal("expected Bachelor's holder eligible for CS Conversion Master's")
	}

	// EvaluateCareerMajorMatch: hard blocked, hard exact+spec, soft exact+spec, soft minor, soft unrelated, soft missing, MBA partial, ungated.
	hardRole := CareerDefForTest("attending_physician", modern.DegreeProfessional, []string{"medicine_clinical"}, modern.MajorGateHard)
	if mm := modern.EvaluateCareerMajorMatch(hardRole, phdCS, nil, "USA", false); !mm.HardBlocked {
		t.Fatalf("expected CS PhD hard-blocked for physician: %+v", mm)
	}
	mdSpec := []modern.EarnedDegree{{Tier: modern.DegreeProfessional, MajorID: "medicine_clinical", SpecializationID: "surgery", CountryISO3: "USA"}}
	if mm := modern.EvaluateCareerMajorMatch(hardRole, mdSpec, nil, "USA", false); mm.HardBlocked || !mm.ExactMajor || mm.SpecBonusDelta <= 0 {
		t.Fatalf("expected hard exact+spec match: %+v", mm)
	}

	softRole := CareerDefForTest("software_engineer", modern.DegreeBachelors, []string{"cs_ict"}, modern.MajorGateSoft)
	if mm := modern.EvaluateCareerMajorMatch(softRole, phdCS, nil, "USA", false); !mm.ExactMajor || mm.OddsDelta <= 0.10 || mm.SpecBonusDelta <= 0 {
		t.Fatalf("expected soft exact+spec match: %+v", mm)
	}
	minorCS := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "economics_finance", MinorMajorID: "cs_ict", CountryISO3: "USA"}}
	if mm := modern.EvaluateCareerMajorMatch(softRole, minorCS, nil, "USA", false); !mm.MinorMatch || mm.OddsDelta != 0.07 {
		t.Fatalf("expected soft minor match (+0.07): %+v", mm)
	}
	if mm := modern.EvaluateCareerMajorMatch(softRole, mdSpec, nil, "USA", false); !mm.DegreeOnly || mm.OddsDelta != 0.02 {
		t.Fatalf("expected soft unrelated degree (+0.02): %+v", mm)
	}
	if mm := modern.EvaluateCareerMajorMatch(softRole, nil, nil, "USA", false); mm.OddsDelta >= 0 {
		t.Fatalf("expected negative delta when missing soft degree/major: %+v", mm)
	}

	mbaRole := CareerDefForTest("vp_finance", modern.DegreeMBA, []string{"economics_finance"}, modern.MajorGateSoft)
	msEcon := []modern.EarnedDegree{{Tier: modern.DegreeMasters, MajorID: "economics_finance", CountryISO3: "USA"}}
	if mm := modern.EvaluateCareerMajorMatch(mbaRole, msEcon, nil, "USA", false); !mm.MBAPartial {
		t.Fatalf("expected MBA partial credit for MS Economics: %+v", mm)
	}

	ungatedRole := CareerDefForTest("general_exec", modern.DegreeMBA, nil, "")
	if mm := modern.EvaluateCareerMajorMatch(ungatedRole, mbaFin, nil, "USA", false); mm.OddsDelta <= 0 {
		t.Fatalf("expected degree-only positive delta: %+v", mm)
	}
	if mm := modern.EvaluateCareerMajorMatch(ungatedRole, msEcon, nil, "USA", false); !mm.MBAPartial || mm.OddsDelta <= 0 {
		t.Fatalf("expected ungated MBA partial credit: %+v", mm)
	}
}

func CareerDefForTest(id, reqDeg string, reqMajors []string, gateMode string) modern.CareerDef {
	return modern.CareerDef{
		ID:             id,
		RequiredDegree: reqDeg,
		RequiredMajors: reqMajors,
		MajorGateMode:  gateMode,
	}
}

func TestV08LayoffPackagesLoanAmortizationInviteOddsAndBoardCatalog(t *testing.T) {
	t.Parallel()

	// Protection tiers & layoff packages across normal + bankruptcy + clamping.
	if modern.CountryProtectionTier("DEU") != modern.ProtectionHigh ||
		modern.CountryProtectionTier("FRA") != modern.ProtectionHigh ||
		modern.CountryProtectionTier("RUS") != modern.ProtectionModerate ||
		modern.CountryProtectionTier("KAZ") != modern.ProtectionModerate ||
		modern.CountryProtectionTier("USA") != modern.ProtectionAtWill ||
		modern.CountryProtectionTier("BRA") != modern.ProtectionAtWill {
		t.Fatal("unexpected CountryProtectionTier classification")
	}
	if mo, amt := modern.ComputeLayoffPackage("DEU", 12, 0, false); mo != 0 || amt != 0 {
		t.Fatalf("expected 0/0 on zero salary, got %d/%d", mo, amt)
	}
	if mo, amt := modern.ComputeLayoffPackage("DEU", 120, 500_000, false); mo != 6 || amt != 500_000 {
		t.Fatalf("expected DEU cap 6m @ 500k, got %d/%d", mo, amt)
	}
	if mo, amt := modern.ComputeLayoffPackage("RUS", 120, 500_000, false); mo != 4 || amt != 500_000 {
		t.Fatalf("expected RUS cap 4m @ 500k, got %d/%d", mo, amt)
	}
	if mo, amt := modern.ComputeLayoffPackage("USA", 120, 500_000, false); mo != 3 || amt != 500_000 {
		t.Fatalf("expected USA cap 3m @ 500k, got %d/%d", mo, amt)
	}
	if mo, amt := modern.ComputeLayoffPackage("DEU", 24, 500_000, true); mo != 3 || amt != 300_000 {
		t.Fatalf("expected DEU bankruptcy 3m @ 60%% (300k), got %d/%d", mo, amt)
	}
	if mo, amt := modern.ComputeLayoffPackage("RUS", 24, 500_000, true); mo != 3 || amt != 225_000 {
		t.Fatalf("expected RUS bankruptcy 3m @ 45%% (225k), got %d/%d", mo, amt)
	}
	if mo, amt := modern.ComputeLayoffPackage("USA", 24, 500_000, true); mo != 3 || amt != 175_000 {
		t.Fatalf("expected USA bankruptcy 3m @ 35%% (175k), got %d/%d", mo, amt)
	}

	// Deferred student loan monthly amortization.
	if p := modern.ComputeMonthlyLoanPayment(0, 0.05, 120); p != 0 {
		t.Fatalf("expected 0 for zero principal, got %d", p)
	}
	if p := modern.ComputeMonthlyLoanPayment(120_000, 0.0, 120); p != 1_000 {
		t.Fatalf("expected 1000/mo at 0%% APR, got %d", p)
	}
	if p := modern.ComputeMonthlyLoanPayment(500, 0.0, 120); p != 100 {
		t.Fatalf("expected 100 floor on tiny principal, got %d", p)
	}
	if p := modern.ComputeMonthlyLoanPayment(2_000_000, 0.055, 120); p < 20_000 || p > 25_000 {
		t.Fatalf("expected ~$217/mo on $20k 5.5%% 10y loan, got %d", p)
	}

	// JobSearchInviteChance across remote tiers, focus, burnout, pity, and experience delta.
	pBase := modern.JobSearchInviteChance(false, kernel.FocusGrindCareer, 0.04, 75, 50, 0.14, 0.05, 0.10, 40, true, modern.RemoteOnsite, false, 6, 0.04)
	pHard := modern.JobSearchInviteChance(true, kernel.FocusRecover, 0.15, 40, 70, -0.12, 0, -0.06, -20, false, modern.RemoteGlobal, true, 0, -0.04)
	pDom := modern.JobSearchInviteChance(true, kernel.FocusUpskill, 0.05, 60, 60, 0, 0, 0, 0, false, modern.RemoteDomestic, false, 1, 0)
	pReg := modern.JobSearchInviteChance(true, kernel.FocusUpskill, 0.05, 60, 60, 0, 0, 0, 0, false, modern.RemoteRegional, false, 1, 0)
	if !(pBase > pDom && pDom > pReg && pReg > pHard) || pBase > 0.85 || pHard < 0.08 {
		t.Fatalf("unexpected invite chance ordering: base=%.3f dom=%.3f reg=%.3f hard=%.3f", pBase, pDom, pReg, pHard)
	}

	// BuildJobSearchBoardCatalog filtering.
	catalog := []modern.CareerDef{
		{ID: "retail_associate", TrackID: "services", Rung: 1, Branch: modern.BranchCore, MinEducation: 15},
		{ID: "software_engineer", TrackID: "tech", Rung: 2, Branch: modern.BranchCore, MinEducation: 52, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"cs_ict"}, MajorGateMode: modern.MajorGateSoft},
		{ID: "senior_software_engineer", TrackID: "tech", Rung: 3, Branch: modern.BranchIC, MinEducation: 64, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"cs_ict"}, MajorGateMode: modern.MajorGateSoft},
		{ID: "engineering_manager", TrackID: "tech", Rung: 3, Branch: modern.BranchManagement, MinEducation: 64, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"cs_ict"}, MajorGateMode: modern.MajorGateSoft},
		{ID: "attending_physician", TrackID: "healthcare", Rung: 3, Branch: modern.BranchCore, MinEducation: 82, RequiredDegree: modern.DegreeProfessional, RequiredMajors: []string{"medicine_clinical"}, MajorGateMode: modern.MajorGateHard, RequiredCredTag: "medical_license"},
	}
	csDeg := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA"}}
	rng := kernel.NewRNG(42, 1)
	board := modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
		Careers:      catalog,
		Edu:          68,
		Earned:       csDeg,
		Legacy:       []string{modern.DegreeBachelors},
		WorkISO3:     "USA",
		History:      []modern.TrackExperience{{TrackID: "tech", PeakRung: 2, TotalMonths: 18}},
		TargetTrack:  "tech",
		TargetBranch: modern.BranchIC,
		RNG:          rng,
	})
	if len(board) == 0 {
		t.Fatalf("expected non-empty job search board for CS bachelor's, got %+v", board)
	}
	for _, id := range board {
		if id == "attending_physician" {
			t.Fatal("hard-gated physician role leaked into CS bachelor's board")
		}
	}
}
