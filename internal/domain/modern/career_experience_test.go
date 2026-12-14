package modern_test

import (
	"slices"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func testModernCareersAndFaculties() ([]modern.CareerDef, []modern.FacultyDef) {
	careers := []modern.CareerDef{
		// Tech
		{ID: "it_support_tech", SectorID: "tech", TrackID: "tech", Branch: modern.BranchCore, GradeKey: "entry", Rung: 1, RequiredDegree: modern.DegreeVocational, RequiredMajors: []string{"cs_ict", "applied_trades"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 24, WageMult: 0.85, BandwidthCost: 42, RemoteTier: modern.RemoteOnsite},
		{ID: "junior_developer", SectorID: "tech", TrackID: "tech", Branch: modern.BranchCore, GradeKey: "junior", Rung: 2, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"cs_ict", "natural_sciences", "elec_energy_eng"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 38, WageMult: 1.15, BandwidthCost: 44, RemoteTier: modern.RemoteDomestic},
		{ID: "software_engineer", SectorID: "tech", TrackID: "tech", Branch: modern.BranchCore, GradeKey: "middle", Rung: 3, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"cs_ict", "natural_sciences", "elec_energy_eng"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 48, WageMult: 1.48, BandwidthCost: 46, RemoteTier: modern.RemoteRegional},
		{ID: "senior_software_engineer", SectorID: "tech", TrackID: "tech", Branch: modern.BranchIC, GradeKey: "senior", Rung: 4, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"cs_ict", "natural_sciences"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 58, WageMult: 1.82, BandwidthCost: 48, RemoteTier: modern.RemoteRegional},
		{ID: "staff_engineer", SectorID: "tech", TrackID: "tech", Branch: modern.BranchIC, GradeKey: "staff", Rung: 5, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"cs_ict", "natural_sciences"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 66, WageMult: 2.15, BandwidthCost: 50, RemoteTier: modern.RemoteGlobal},
		{ID: "engineering_manager", SectorID: "tech", TrackID: "tech", Branch: modern.BranchManagement, GradeKey: "manager", Rung: 5, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"cs_ict", "economics_finance"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 64, WageMult: 2.20, BandwidthCost: 54, RemoteTier: modern.RemoteRegional},
		// Finance
		{ID: "bank_teller", SectorID: "finance", TrackID: "finance", Branch: modern.BranchCore, GradeKey: "entry", Rung: 1, RequiredMajors: []string{"economics_finance"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 22, WageMult: 0.82, BandwidthCost: 42, RemoteTier: modern.RemoteOnsite},
		{ID: "junior_analyst", SectorID: "finance", TrackID: "finance", Branch: modern.BranchCore, GradeKey: "junior", Rung: 2, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"economics_finance", "natural_sciences"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 40, WageMult: 1.22, BandwidthCost: 48, RemoteTier: modern.RemoteDomestic},
		{ID: "financial_associate", SectorID: "finance", TrackID: "finance", Branch: modern.BranchCore, GradeKey: "middle", Rung: 3, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"economics_finance", "natural_sciences", "law_jurisprudence"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 52, WageMult: 1.58, BandwidthCost: 50, RemoteTier: modern.RemoteDomestic},
		{ID: "finance_manager", SectorID: "finance", TrackID: "finance", Branch: modern.BranchManagement, GradeKey: "manager", Rung: 4, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"economics_finance"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 60, WageMult: 1.92, BandwidthCost: 52, RemoteTier: modern.RemoteDomestic},
		// Medicine
		{ID: "clinical_nurse", SectorID: "healthcare", TrackID: "medicine", Branch: modern.BranchCore, GradeKey: "entry", Rung: 1, RequiredDegree: modern.DegreeVocational, RequiredMajors: []string{"medicine_clinical"}, MajorGateMode: modern.MajorGateHard, MinEducation: 32, WageMult: 0.98, BandwidthCost: 46, RemoteTier: modern.RemoteOnsite},
		{ID: "senior_clinical_nurse", SectorID: "healthcare", TrackID: "medicine", Branch: modern.BranchIC, GradeKey: "senior", Rung: 2, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"medicine_clinical"}, MajorGateMode: modern.MajorGateHard, MinEducation: 48, WageMult: 1.38, BandwidthCost: 46, RemoteTier: modern.RemoteOnsite},
		{ID: "medical_resident", SectorID: "healthcare", TrackID: "medicine", Branch: modern.BranchCore, GradeKey: "resident", Rung: 2, RequiredDegree: modern.DegreeProfessional, RequiredMajors: []string{"medicine_clinical"}, MajorGateMode: modern.MajorGateHard, MinEducation: 58, WageMult: 1.18, BandwidthCost: 54, RemoteTier: modern.RemoteOnsite},
		{ID: "attending_physician", SectorID: "healthcare", TrackID: "medicine", Branch: modern.BranchCore, GradeKey: "middle", Rung: 3, RequiredDegree: modern.DegreeProfessional, RequiredMajors: []string{"medicine_clinical"}, MajorGateMode: modern.MajorGateHard, RequiredCredTag: "licensed_md", MinEducation: 66, WageMult: 1.95, BandwidthCost: 50, RemoteTier: modern.RemoteOnsite},
		// Law
		{ID: "paralegal_specialist", SectorID: "legal", TrackID: "law", Branch: modern.BranchCore, GradeKey: "entry", Rung: 1, RequiredDegree: modern.DegreeVocational, RequiredMajors: []string{"law_jurisprudence", "arts_media_journalism"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 32, WageMult: 0.92, BandwidthCost: 44, RemoteTier: modern.RemoteOnsite},
		{ID: "compliance_legal_analyst", SectorID: "legal", TrackID: "law", Branch: modern.BranchCore, GradeKey: "junior", Rung: 2, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"law_jurisprudence", "economics_finance"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 44, WageMult: 1.24, BandwidthCost: 46, RemoteTier: modern.RemoteDomestic},
		{ID: "junior_legal_associate", SectorID: "legal", TrackID: "law", Branch: modern.BranchCore, GradeKey: "junior", Rung: 2, RequiredDegree: modern.DegreeProfessional, RequiredMajors: []string{"law_jurisprudence"}, MajorGateMode: modern.MajorGateHard, MinEducation: 52, WageMult: 1.32, BandwidthCost: 50, RemoteTier: modern.RemoteDomestic},
		{ID: "legal_associate", SectorID: "legal", TrackID: "law", Branch: modern.BranchCore, GradeKey: "middle", Rung: 3, RequiredDegree: modern.DegreeProfessional, RequiredMajors: []string{"law_jurisprudence"}, MajorGateMode: modern.MajorGateHard, RequiredCredTag: "bar_admitted", MinEducation: 60, WageMult: 1.75, BandwidthCost: 52, RemoteTier: modern.RemoteDomestic},
		// Science
		{ID: "research_assistant", SectorID: "tech", TrackID: "science", Branch: modern.BranchCore, GradeKey: "junior", Rung: 1, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"natural_sciences", "cs_ict", "medicine_clinical"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 44, WageMult: 0.95, BandwidthCost: 44, RemoteTier: modern.RemoteOnsite},
		{ID: "postdoc_researcher", SectorID: "tech", TrackID: "science", Branch: modern.BranchCore, GradeKey: "senior", Rung: 3, RequiredDegree: modern.DegreePhD, RequiredMajors: []string{"natural_sciences", "cs_ict", "elec_energy_eng", "medicine_clinical"}, MajorGateMode: modern.MajorGateHard, MinEducation: 64, WageMult: 1.45, BandwidthCost: 46, RemoteTier: modern.RemoteRegional},
		// Defense
		{ID: "junior_defense_analyst", SectorID: "defense", TrackID: "defense", Branch: modern.BranchCore, GradeKey: "junior", Rung: 2, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"elec_energy_eng", "cs_ict", "natural_sciences"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 46, WageMult: 1.28, BandwidthCost: 46, RemoteTier: modern.RemoteDomestic},
		{ID: "defense_engineer", SectorID: "defense", TrackID: "defense", Branch: modern.BranchCore, GradeKey: "middle", Rung: 3, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"elec_energy_eng", "cs_ict", "natural_sciences"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 58, WageMult: 1.70, BandwidthCost: 50, RemoteTier: modern.RemoteDomestic},
		{ID: "chief_defense_architect", SectorID: "defense", TrackID: "defense", Branch: modern.BranchIC, GradeKey: "principal", Rung: 4, RequiredDegree: modern.DegreeMasters, RequiredMajors: []string{"elec_energy_eng", "cs_ict", "natural_sciences"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 74, WageMult: 2.45, BandwidthCost: 54, RemoteTier: modern.RemoteDomestic},
		// Consumer & Real Estate & Energy
		{ID: "retail_associate", SectorID: "consumer", TrackID: "consumer", Branch: modern.BranchCore, GradeKey: "entry", Rung: 1, MinEducation: 15, WageMult: 0.72, BandwidthCost: 42, RemoteTier: modern.RemoteOnsite},
		{ID: "marketing_specialist", SectorID: "consumer", TrackID: "consumer", Branch: modern.BranchIC, GradeKey: "middle", Rung: 2, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"arts_media_journalism", "economics_finance"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 40, WageMult: 1.22, BandwidthCost: 44, RemoteTier: modern.RemoteRegional},
		{ID: "store_manager", SectorID: "consumer", TrackID: "consumer", Branch: modern.BranchManagement, GradeKey: "manager", Rung: 2, RequiredMajors: []string{"economics_finance"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 32, WageMult: 1.15, BandwidthCost: 46, RemoteTier: modern.RemoteOnsite},
		{ID: "property_manager", SectorID: "real_estate", TrackID: "real_estate", Branch: modern.BranchCore, GradeKey: "middle", Rung: 2, RequiredMajors: []string{"economics_finance", "applied_trades"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 35, WageMult: 1.18, BandwidthCost: 40, RemoteTier: modern.RemoteOnsite},
		{ID: "field_technician", SectorID: "energy", TrackID: "energy", Branch: modern.BranchCore, GradeKey: "apprentice", Rung: 1, RequiredDegree: modern.DegreeVocational, RequiredMajors: []string{"applied_trades", "elec_energy_eng"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 28, WageMult: 1.05, BandwidthCost: 45, RemoteTier: modern.RemoteOnsite},
		{ID: "plant_engineer", SectorID: "energy", TrackID: "energy", Branch: modern.BranchCore, GradeKey: "middle", Rung: 2, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"elec_energy_eng", "applied_trades"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 46, WageMult: 1.50, BandwidthCost: 46, RemoteTier: modern.RemoteOnsite},
		{ID: "senior_grid_engineer", SectorID: "energy", TrackID: "energy", Branch: modern.BranchIC, GradeKey: "principal", Rung: 3, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"elec_energy_eng"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 64, WageMult: 2.10, BandwidthCost: 48, RemoteTier: modern.RemoteDomestic},
	}
	faculties := []modern.FacultyDef{
		{ID: "cs_ict", FavoredTracks: []string{"tech", "defense", "science"}},
		{ID: "elec_energy_eng", FavoredTracks: []string{"energy", "defense", "tech"}},
		{ID: "medicine_clinical", FavoredTracks: []string{"medicine", "science"}},
		{ID: "law_jurisprudence", FavoredTracks: []string{"law", "finance"}},
		{ID: "economics_finance", FavoredTracks: []string{"finance", "real_estate", "consumer"}},
		{ID: "natural_sciences", FavoredTracks: []string{"science", "tech", "defense"}},
		{ID: "arts_media_journalism", FavoredTracks: []string{"consumer", "law"}},
		{ID: "applied_trades", FavoredTracks: []string{"energy", "tech", "real_estate"}},
	}
	return careers, faculties
}

func TestRecordCareerHistoryTickAndLongGapDecay(t *testing.T) {
	t.Parallel()

	var hist []modern.TrackExperience
	// Ignored states: unemployed & peer_role.
	hist = modern.RecordCareerHistoryTick(hist, modern.CareerComponent{EmployerID: 0, TrackID: "tech", Rung: 3}, 1, 1)
	hist = modern.RecordCareerHistoryTick(hist, modern.CareerComponent{EmployerID: 10, CareerDefID: "peer_role", TrackID: "tech", Rung: 3}, 1, 1)
	if len(hist) != 0 {
		t.Fatalf("expected unemployed/peer_role ignored, got %+v", hist)
	}

	// Accumulate 18 months in tech R3, then promote to R4 IC.
	car := modern.CareerComponent{
		EmployerID: 10, CareerDefID: "software_engineer", SectorID: "tech", TrackID: "tech",
		Branch: modern.BranchCore, GradeKey: "middle", Rung: 3,
	}
	for tick := kernel.Tick(1); tick <= 18; tick++ {
		car.TenureMonths = int(tick)
		hist = modern.RecordCareerHistoryTick(hist, car, tick, 1)
	}
	car.CareerDefID = "senior_software_engineer"
	car.Rung = 4
	car.Branch = modern.BranchIC
	car.GradeKey = "senior"
	car.TenureMonths = 0
	hist = modern.RecordCareerHistoryTick(hist, car, 18, 0)

	// Add finance track too -> slice must remain lexicographically sorted by TrackID.
	finCar := modern.CareerComponent{
		EmployerID: 11, CareerDefID: "junior_analyst", SectorID: "finance", TrackID: "finance",
		Branch: modern.BranchCore, GradeKey: "junior", Rung: 2, TenureMonths: 6,
	}
	hist = modern.RecordCareerHistoryTick(hist, finCar, 24, 6)
	if len(hist) != 2 || hist[0].TrackID != "finance" || hist[1].TrackID != "tech" {
		t.Fatalf("expected lexicographically sorted tracks [finance, tech], got %+v", hist)
	}
	if hist[1].TotalMonths != 18 || hist[1].PeakRung != 4 || hist[1].PeakBranch != modern.BranchIC || hist[1].PeakRungTick != 18 {
		t.Fatalf("unexpected tech history after promotion: %+v", hist[1])
	}
	if gotTot := modern.TotalCareerMonths(hist); gotTot != 24 {
		t.Fatalf("expected TotalCareerMonths=24, got %d", gotTot)
	}

	// Anti-1m-reentry-reset guard: returning at R2 for 1 month at tick 70 must NOT refresh PeakRungTick (stays 18).
	lowerCar := modern.CareerComponent{
		EmployerID: 12, CareerDefID: "junior_developer", SectorID: "tech", TrackID: "tech",
		Branch: modern.BranchCore, GradeKey: "junior", Rung: 2, TenureMonths: 1,
	}
	hist = modern.RecordCareerHistoryTick(hist, lowerCar, 70, 1)
	if hist[1].PeakRungTick != 18 {
		t.Fatalf("anti-1m-reentry-reset guard violated: PeakRungTick jumped to %d", hist[1].PeakRungTick)
	}
	// After 12 months back in the field at lower rung, PeakRungTick IS restored.
	lowerCar.TenureMonths = 12
	hist = modern.RecordCareerHistoryTick(hist, lowerCar, 81, 11)
	if hist[1].PeakRungTick != 81 {
		t.Fatalf("expected PeakRungTick restored to 81 after 12m re-entry, got %d", hist[1].PeakRungTick)
	}

	// Long-gap skill decay thresholds: <=36m (0), 37..84m (-1 rung, 75%, -0.04), >84m (-2 rungs floor 1, 50%, -0.08).
	entry := modern.TrackExperience{TrackID: "tech", TotalMonths: 60, PeakRung: 4, PeakRungTick: 100, LastWorkedTick: 100}
	dFresh := modern.DecayTrackExperience(entry, modern.CareerComponent{}, 136)
	if dFresh.EffRung != 4 || dFresh.EffMonths != 60 || dFresh.RustDelta != 0 || dFresh.IsStale {
		t.Fatalf("unexpected 36m decay: %+v", dFresh)
	}
	dMid := modern.DecayTrackExperience(entry, modern.CareerComponent{}, 137)
	if dMid.EffRung != 3 || dMid.EffMonths != 45 || dMid.RustDelta != -0.04 || !dMid.IsStale {
		t.Fatalf("unexpected 37m decay: %+v", dMid)
	}
	dLong := modern.DecayTrackExperience(entry, modern.CareerComponent{}, 185)
	if dLong.EffRung != 2 || dLong.EffMonths != 30 || dLong.RustDelta != -0.08 || !dLong.IsStale {
		t.Fatalf("unexpected 85m decay: %+v", dLong)
	}
	// Floor 1 on low PeakRung after >84m gap.
	lowEntry := modern.TrackExperience{TrackID: "tech", TotalMonths: 24, PeakRung: 2, PeakRungTick: 10}
	if dFloor := modern.DecayTrackExperience(lowEntry, modern.CareerComponent{}, 200); dFloor.EffRung != 1 {
		t.Fatalf("expected effRung floor 1, got %+v", dFloor)
	}

	// EffectiveCareerHistory zero-migration save compatibility for v0.8.0/v0.8.1 saves.
	eff := modern.EffectiveCareerHistory(nil, modern.CareerComponent{
		EmployerID: 99, CareerDefID: "software_engineer", SectorID: "tech", TrackID: "tech",
		Branch: modern.BranchCore, Rung: 3, TenureMonths: 24,
	}, 50)
	if len(eff) != 1 || eff[0].PeakRung != 3 || eff[0].TotalMonths != 24 {
		t.Fatalf("expected EffectiveCareerHistory to synthesize active job, got %+v", eff)
	}
}

func TestBuildJobSearchBoardCatalogMatchingAcross20Seeds(t *testing.T) {
	t.Parallel()

	careers, faculties := testModernCareersAndFaculties()
	careerByID := make(map[string]modern.CareerDef, len(careers))
	for _, c := range careers {
		careerByID[c.ID] = c
	}

	// (a) Fresh Law JD (no Bar) gets Legal roles on 100% of boards across 20 seeds.
	lawJD := []modern.EarnedDegree{{Tier: modern.DegreeProfessional, MajorID: "law_jurisprudence", CountryISO3: "USA", GradTick: 0}}
	for seed := uint64(1); seed <= 20; seed++ {
		board := modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
			Careers: careers, Faculties: faculties, Edu: 72,
			Earned: lawJD, Legacy: []string{modern.DegreeProfessional},
			WorkISO3: "USA", CurrentTick: 2, RNG: kernel.NewRNG(seed, 1),
		})
		lawCount := 0
		for _, id := range board {
			if careerByID[id].TrackID == "law" {
				lawCount++
			}
			if id == "legal_associate" {
				t.Fatalf("seed %d: unlicensed JD leaked bar-gated legal_associate", seed)
			}
		}
		if lawCount < 2 {
			t.Fatalf("seed %d: expected >=2 legal roles on fresh Law JD board, got %v", seed, board)
		}
		if board[0] != "junior_legal_associate" {
			t.Fatalf("seed %d: expected junior_legal_associate in top slot, got %v", seed, board)
		}
	}

	// (b) Fresh MD (no licensed_md) gets medical_resident in top slots on 100% of boards.
	medMD := []modern.EarnedDegree{{Tier: modern.DegreeProfessional, MajorID: "medicine_clinical", CountryISO3: "USA", GradTick: 0}}
	for seed := uint64(1); seed <= 20; seed++ {
		board := modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
			Careers: careers, Faculties: faculties, Edu: 76,
			Earned: medMD, Legacy: []string{modern.DegreeProfessional},
			WorkISO3: "USA", CurrentTick: 3, RNG: kernel.NewRNG(seed, 1),
		})
		if board[0] != "medical_resident" {
			t.Fatalf("seed %d: expected medical_resident at slot 0 for fresh MD, got %v", seed, board)
		}
	}

	// (c) Laid-off R4 tech engineer (60m) sees R4-R5 tech roles, R3 adjacent defense, and <= R2 unrelated roles.
	csBA := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA", GradTick: 0}}
	techHist := []modern.TrackExperience{{
		TrackID: "tech", SectorID: "tech", TotalMonths: 60, PeakRung: 4, PeakBranch: modern.BranchIC,
		PeakRoleDefID: "senior_software_engineer", PeakRungTick: 100, LastWorkedTick: 100,
	}}
	for seed := uint64(1); seed <= 20; seed++ {
		board := modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
			Careers: careers, Faculties: faculties, Edu: 70,
			Earned: csBA, Legacy: []string{modern.DegreeBachelors},
			WorkISO3: "USA", History: techHist, CurrentTick: 105, RNG: kernel.NewRNG(seed, 1),
		})
		hasHighTech := false
		for _, id := range board {
			c := careerByID[id]
			if c.TrackID == "tech" && c.Rung >= 4 {
				hasHighTech = true
			}
			if c.TrackID == "finance" && c.Rung > 2 {
				t.Fatalf("seed %d: unrelated finance R%d leaked above R2 ceiling: %v", seed, c.Rung, board)
			}
		}
		if !hasHighTech {
			t.Fatalf("seed %d: expected R4-R5 tech roles on laid-off R4 tech engineer board, got %v", seed, board)
		}
	}
	// Verify adjacent defense R3 unlocks cleanly while unrelated finance R3 stays capped at R2.
	if maxDef := modern.EffectiveMaxRungForRole(careerByID["defense_engineer"], techHist, modern.CareerComponent{}, csBA, []string{modern.DegreeBachelors}, nil, "USA", false, 105); maxDef != 3 {
		t.Fatalf("expected adjacent defense max rung 3 for R4 60m tech engineer, got %d", maxDef)
	}
	if maxFin := modern.EffectiveMaxRungForRole(careerByID["financial_associate"], techHist, modern.CareerComponent{}, csBA, []string{modern.DegreeBachelors}, nil, "USA", false, 105); maxFin != 2 {
		t.Fatalf("expected unrelated finance max rung 2 for R4 60m tech engineer, got %d", maxFin)
	}

	// (d) Licensed Attorney / MD / PhD unlocks R3 immediately with 0m experience.
	boardBar := modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
		Careers: careers, Faculties: faculties, Edu: 72,
		Earned: lawJD, Legacy: []string{modern.DegreeProfessional}, ActiveCredTags: []string{"bar_admitted"},
		WorkISO3: "USA", CurrentTick: 4, RNG: kernel.NewRNG(7, 1),
	})
	if !slices.Contains(boardBar, "legal_associate") {
		t.Fatalf("expected bar_admitted JD to unlock R3 legal_associate immediately, got %v", boardBar)
	}
	boardMD := modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
		Careers: careers, Faculties: faculties, Edu: 78,
		Earned: medMD, Legacy: []string{modern.DegreeProfessional}, ActiveCredTags: []string{"licensed_md"},
		WorkISO3: "USA", CurrentTick: 4, RNG: kernel.NewRNG(7, 1),
	})
	if !slices.Contains(boardMD, "attending_physician") {
		t.Fatalf("expected licensed_md MD to unlock R3 attending_physician immediately, got %v", boardMD)
	}
	sciPhD := []modern.EarnedDegree{{Tier: modern.DegreePhD, MajorID: "natural_sciences", CountryISO3: "USA", GradTick: 0}}
	boardPhD := modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
		Careers: careers, Faculties: faculties, Edu: 80,
		Earned: sciPhD, Legacy: []string{modern.DegreePhD},
		WorkISO3: "USA", CurrentTick: 4, RNG: kernel.NewRNG(7, 1),
	})
	if !slices.Contains(boardPhD, "postdoc_researcher") {
		t.Fatalf("expected PhD to unlock R3 postdoc_researcher immediately, got %v", boardPhD)
	}

	// (e) Explicit targetTrack returns strictly matching unlocked roles (Option A: <= 6, no unrelated padding).
	lawStrict := modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
		Careers: careers, Faculties: faculties, Edu: 72,
		Earned: lawJD, Legacy: []string{modern.DegreeProfessional},
		WorkISO3: "USA", CurrentTick: 2, TargetTrack: "law", RNG: kernel.NewRNG(9, 1),
	})
	if len(lawStrict) != 3 {
		t.Fatalf("expected strictly 3 unlocked law roles for unlicensed JD, got %d: %v", len(lawStrict), lawStrict)
	}
	for _, id := range lawStrict {
		if careerByID[id].TrackID != "law" {
			t.Fatalf("explicit law filter leaked unrelated role %q: %v", id, lawStrict)
		}
	}
}

func TestExperienceOddsTransferableMgmtAndUnifiedInterviewOdds(t *testing.T) {
	t.Parallel()

	careers, faculties := testModernCareersAndFaculties()
	careerByID := make(map[string]modern.CareerDef, len(careers))
	for _, c := range careers {
		careerByID[c.ID] = c
	}

	// Transferable Management: R5 tech Engineering Manager (60m) unlocks R4 finance_manager.
	mgmtHist := []modern.TrackExperience{{
		TrackID: "tech", SectorID: "tech", TotalMonths: 60, PeakRung: 5,
		PeakBranch: modern.BranchManagement, PeakRungTick: 100, LastWorkedTick: 100,
	}}
	finMgr := careerByID["finance_manager"]
	if maxR := modern.EffectiveMaxRungForRole(finMgr, mgmtHist, modern.CareerComponent{}, nil, nil, nil, "USA", false, 110); maxR != 4 {
		t.Fatalf("expected transferable mgmt max rung 4 for R5 tech manager -> finance_manager, got %d", maxR)
	}
	expMgmt := modern.EvaluateCareerExperienceMatch(finMgr, mgmtHist, modern.CareerComponent{}, nil, nil, nil, "USA", false, 110)
	if !expMgmt.MgmtTransfer || expMgmt.InterviewDelta <= 0 || expMgmt.InviteDelta <= 0 {
		t.Fatalf("expected positive transferable management match, got %+v", expMgmt)
	}

	// Zero-experience penalty on R3 non-licensed role.
	expZero := modern.EvaluateCareerExperienceMatch(careerByID["software_engineer"], nil, modern.CareerComponent{}, nil, nil, nil, "USA", false, 50)
	if expZero.InterviewDelta >= 0 {
		t.Fatalf("expected negative experience delta for zero-exp R3 role, got %+v", expZero)
	}

	// Unified ComputeInterviewOdds emits modern.odds.experience & modern.odds.recent_grad cleanly.
	csBA := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", SpecializationID: "software_eng", CountryISO3: "USA", GradTick: 10}}
	jrDev := careerByID["junior_developer"]
	mm := modern.EvaluateCareerMajorMatch(jrDev, csBA, []string{modern.DegreeBachelors}, "USA", false)
	expGrad := modern.EvaluateCareerExperienceMatch(jrDev, []modern.TrackExperience{{TrackID: "tech", TotalMonths: 24, PeakRung: 2, PeakRungTick: 12}}, modern.CareerComponent{}, csBA, []string{modern.DegreeBachelors}, nil, "USA", false, 15)
	if !expGrad.RecentGradBoost || expGrad.ExperienceOnlyDelta <= 0 {
		t.Fatalf("expected both experience and recent_grad deltas, got %+v", expGrad)
	}
	oddsPreview := modern.ComputeInterviewOdds(modern.InterviewOddsInput{
		Edu: 65, Rep: 20, Unemp: 0.04, Career: jrDev, RemoteTier: modern.RemoteRegional,
		Innate:       modern.InnateAttributes{Intellect: 12, Charisma: 14, Luck: 13},
		EarnedTraits: []string{modern.EarnedScholar}, MajorMatch: mm, ExpMatch: expGrad,
		CredBonus: modern.CareerCredentialBonus(jrDev, []string{"certified_tech"}),
	})
	oddsPanelZero := modern.ComputeInterviewOdds(modern.InterviewOddsInput{
		Edu: 65, Rep: 20, Unemp: 0.04, Career: jrDev, RemoteTier: modern.RemoteRegional,
		Innate:       modern.InnateAttributes{Intellect: 12, Charisma: 14, Luck: 13},
		EarnedTraits: []string{modern.EarnedScholar}, MajorMatch: mm, ExpMatch: expGrad,
		CredBonus: modern.CareerCredentialBonus(jrDev, []string{"certified_tech"}),
	})
	if oddsPreview.FinalOdds != oddsPanelZero.FinalOdds {
		t.Fatalf("preview vs panel base mismatch: %v vs %v", oddsPreview.FinalOdds, oddsPanelZero.FinalOdds)
	}
	seenKeys := map[string]bool{}
	for _, f := range oddsPreview.Factors {
		seenKeys[f.LabelKey] = true
	}
	if !seenKeys["modern.odds.experience"] || !seenKeys["modern.odds.recent_grad"] {
		t.Fatalf("expected experience & recent_grad factors, got %+v", oddsPreview.Factors)
	}

	// PickCareerForOpportunity respects CareerHistory & EarnedDegrees.
	picked := modern.PickCareerForOpportunity(careers, faculties, 72, csBA, []string{modern.DegreeBachelors}, nil, nil, "USA", false,
		[]modern.TrackExperience{{TrackID: "tech", TotalMonths: 48, PeakRung: 4, PeakBranch: modern.BranchIC, PeakRungTick: 50}},
		modern.CareerComponent{}, 52, modern.OppTierStretch, 0, "", "")
	if picked != "staff_engineer" && picked != "senior_software_engineer" && picked != "engineering_manager" {
		t.Fatalf("expected senior/staff tech stretch opportunity for laid-off R4 tech engineer, got %q", picked)
	}

	// Headhunter stretch pitch for employed R4 tech engineer must NOT downgrade to lower rungs.
	headhunterPicked := modern.PickCareerForOpportunity(careers, faculties, 78, csBA, []string{modern.DegreeBachelors}, nil, nil, "USA", false,
		[]modern.TrackExperience{{TrackID: "tech", TotalMonths: 48, PeakRung: 4, PeakBranch: modern.BranchIC, PeakRungTick: 50}},
		modern.CareerComponent{EmployerID: 99, CareerDefID: "senior_software_engineer", TrackID: "tech", Rung: 4}, 52, modern.OppTierStretch, 0, "", "")
	if pickedDef := careerByID[headhunterPicked]; pickedDef.Rung < 5 {
		t.Fatalf("expected R5+ stretch headhunter role for active R4 engineer, got %q (rung %d)", headhunterPicked, pickedDef.Rung)
	}

	// Symmetry check for AdjacentTracks & CanonicalCareerTracks.
	tracks := modern.CanonicalCareerTracks()
	if len(tracks) != 23 {
		t.Fatalf("expected 23 canonical tracks, got %d", len(tracks))
	}
	for _, tr := range tracks {
		for _, adj := range modern.AdjacentTracks(tr) {
			if !slices.Contains(modern.AdjacentTracks(adj), tr) {
				t.Fatalf("asymmetric adjacency: %s -> %s not reciprocated", tr, adj)
			}
		}
	}

	// Peer-reviewed publication synergy (+5% science/education interview odds & relevance score boost).
	sciRole := careerByID["postdoc_researcher"]
	noPubOdds := modern.ComputeInterviewOdds(modern.InterviewOddsInput{
		Edu: 72, Rep: 25, Unemp: 0.04, Career: sciRole, RemoteTier: modern.RemoteRegional,
	})
	withPubOdds := modern.ComputeInterviewOdds(modern.InterviewOddsInput{
		Edu: 72, Rep: 25, Unemp: 0.04, Career: sciRole, RemoteTier: modern.RemoteRegional, PublicationsCount: 2,
	})
	if withPubOdds.FinalOdds <= noPubOdds.FinalOdds {
		t.Fatalf("expected publication synergy to boost science interview odds: noPub=%v withPub=%v", noPubOdds.FinalOdds, withPubOdds.FinalOdds)
	}
	noPubScore := modern.ScoreCareerRelevance(sciRole, faculties, 72, nil, nil, nil, "USA", false, nil, modern.CareerComponent{}, 20)
	withPubScore := modern.ScoreCareerRelevance(sciRole, faculties, 72, nil, nil, nil, "USA", false, nil, modern.CareerComponent{}, 20, 2)
	if withPubScore <= noPubScore {
		t.Fatalf("expected publication synergy to boost ScoreCareerRelevance: noPub=%v withPub=%v", noPubScore, withPubScore)
	}

	// v0.21.4 BLS CPS / Shimer cyclicality calibration & log-odds parity factors.
	neutralRole := modern.CareerDef{ID: "neutral_role", SectorID: "consumer", MinEducation: 40, RemoteTier: modern.RemoteOnsite}
	expOdds := modern.ComputeInterviewOdds(modern.InterviewOddsInput{Edu: 40, Rep: 0, Unemp: 0.04, Career: neutralRole})
	recOdds := modern.ComputeInterviewOdds(modern.InterviewOddsInput{Edu: 40, Rep: 0, Unemp: 0.105, Career: neutralRole})
	if expOdds.FinalOdds < 0.40 || expOdds.FinalOdds > 0.46 {
		t.Fatalf("expected neutral expansion hiring odds in [0.40, 0.46], got %.4f", expOdds.FinalOdds)
	}
	if recOdds.FinalOdds < 0.10 || recOdds.FinalOdds > 0.25 {
		t.Fatalf("expected neutral recession hiring odds in [0.10, 0.25], got %.4f", recOdds.FinalOdds)
	}
	shifted := modern.ComputeInterviewOdds(modern.InterviewOddsInput{
		Edu: 60, Rep: 10, Unemp: 0.04, Career: neutralRole,
		CriminalLogDelta: -0.60, LanguageLogDelta: -0.45, UnionBonus: 0.04,
	})
	if shifted.FinalOdds >= modern.ComputeInterviewOdds(modern.InterviewOddsInput{Edu: 60, Rep: 10, Unemp: 0.04, Career: neutralRole}).FinalOdds {
		t.Fatalf("expected criminal & language log penalties to reduce final odds despite union bonus, got %.4f", shifted.FinalOdds)
	}
}

func TestV0101EducationAndCareerEntryHotfix(t *testing.T) {
	t.Parallel()

	eduCareers := []modern.CareerDef{
		{ID: "retail_associate", SectorID: "consumer", TrackID: "consumer", Branch: modern.BranchCore, GradeKey: "entry", Rung: 1, MinEducation: 15, WageMult: 0.72, BandwidthCost: 42, RemoteTier: modern.RemoteOnsite},
		{ID: "junior_educator", SectorID: "consumer", TrackID: "education", Branch: modern.BranchCore, GradeKey: "entry", Rung: 1, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"education_pedagogy", "humanities_languages", "natural_sciences"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 36, WageMult: 0.90, BandwidthCost: 42, RemoteTier: modern.RemoteOnsite},
		{ID: "school_teacher", SectorID: "consumer", TrackID: "education", Branch: modern.BranchCore, GradeKey: "middle", Rung: 2, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"education_pedagogy"}, MajorGateMode: modern.MajorGateHard, RequiredCredTag: "teaching_licensed", MinEducation: 46, WageMult: 1.18, BandwidthCost: 44, RemoteTier: modern.RemoteOnsite},
		{ID: "senior_educator", SectorID: "consumer", TrackID: "education", Branch: modern.BranchIC, GradeKey: "senior", Rung: 3, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"education_pedagogy"}, MajorGateMode: modern.MajorGateHard, RequiredCredTag: "teaching_licensed", MinEducation: 56, WageMult: 1.48, BandwidthCost: 45, RemoteTier: modern.RemoteDomestic},
		{ID: "university_lecturer", SectorID: "consumer", TrackID: "education", Branch: modern.BranchIC, GradeKey: "senior", Rung: 3, RequiredDegree: modern.DegreeMasters, RequiredMajors: []string{"education_pedagogy", "humanities_languages", "natural_sciences"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 60, WageMult: 1.56, BandwidthCost: 46, RemoteTier: modern.RemoteDomestic},
		{ID: "school_principal", SectorID: "consumer", TrackID: "education", Branch: modern.BranchManagement, GradeKey: "director", Rung: 4, RequiredDegree: modern.DegreeMasters, RequiredMajors: []string{"education_pedagogy", "business_management"}, MajorGateMode: modern.MajorGateHard, RequiredCredTag: "teaching_licensed", MinEducation: 66, WageMult: 1.88, BandwidthCost: 50, RemoteTier: modern.RemoteOnsite},
		{ID: "university_professor", SectorID: "consumer", TrackID: "education", Branch: modern.BranchIC, GradeKey: "principal", Rung: 4, RequiredDegree: modern.DegreePhD, RequiredMajors: []string{"education_pedagogy", "natural_sciences", "humanities_languages"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 72, WageMult: 2.02, BandwidthCost: 48, RemoteTier: modern.RemoteDomestic},
		{ID: "university_dean", SectorID: "consumer", TrackID: "education", Branch: modern.BranchManagement, GradeKey: "chief", Rung: 5, RequiredDegree: modern.DegreePhD, RequiredMajors: []string{"education_pedagogy", "natural_sciences", "humanities_languages"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 78, WageMult: 2.38, BandwidthCost: 52, RemoteTier: modern.RemoteDomestic},
	}
	byID := make(map[string]modern.CareerDef, len(eduCareers))
	for _, c := range eduCareers {
		byID[c.ID] = c
	}
	faculties := []modern.FacultyDef{
		{ID: "education_pedagogy", FavoredTracks: []string{"education"}},
	}

	phdEarned := []modern.EarnedDegree{
		{Tier: modern.DegreeBachelors, MajorID: "education_pedagogy", CountryISO3: "USA", GradTick: 24},
		{Tier: modern.DegreeMasters, MajorID: "education_pedagogy", CountryISO3: "USA", GradTick: 48},
		{Tier: modern.DegreePhD, MajorID: "education_pedagogy", CountryISO3: "USA", GradTick: 84},
	}
	phdLegacy := []string{modern.DegreeBachelors, modern.DegreeMasters, modern.DegreePhD}
	eduHistR1 := []modern.TrackExperience{{TrackID: "education", TotalMonths: 6, PeakRung: 1, PeakBranch: modern.BranchCore, PeakRungTick: 90}}

	// 1. PhD in education directly unlocks R3 university_lecturer and R4 university_professor with 0 experience,
	// while R5 university_dean unlocks once any education track experience is recorded.
	if got := modern.EffectiveMaxRungForRole(byID["university_lecturer"], nil, modern.CareerComponent{}, phdEarned, phdLegacy, nil, "USA", false, 90); got < 3 {
		t.Fatalf("expected PhD in pedagogy to unlock R3 university_lecturer, got maxRung=%d", got)
	}
	if got := modern.EffectiveMaxRungForRole(byID["university_professor"], nil, modern.CareerComponent{}, phdEarned, phdLegacy, nil, "USA", false, 90); got < 4 {
		t.Fatalf("expected PhD in pedagogy to unlock R4 university_professor, got maxRung=%d", got)
	}
	if got := modern.EffectiveMaxRungForRole(byID["university_dean"], nil, modern.CareerComponent{}, phdEarned, phdLegacy, nil, "USA", false, 90); got >= 5 {
		t.Fatalf("expected R5 university_dean locked without track/adjacent experience, got maxRung=%d", got)
	}
	if got := modern.EffectiveMaxRungForRole(byID["university_dean"], eduHistR1, modern.CareerComponent{}, phdEarned, phdLegacy, nil, "USA", false, 90); got < 5 {
		t.Fatalf("expected PhD + R1 education experience to unlock R5 university_dean, got maxRung=%d", got)
	}

	// 2. Active teaching_licensed grants R3 senior_educator with Bachelor's and R4 school_principal with Master's + track entry.
	baEarned := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "education_pedagogy", CountryISO3: "USA", GradTick: 24}}
	baLegacy := []string{modern.DegreeBachelors}
	if got := modern.EffectiveMaxRungForRole(byID["senior_educator"], nil, modern.CareerComponent{}, baEarned, baLegacy, []string{"teaching_licensed"}, "USA", false, 40); got < 3 {
		t.Fatalf("expected licensed Bachelor in pedagogy to unlock R3 senior_educator, got %d", got)
	}
	if got := modern.EffectiveMaxRungForRole(byID["school_principal"], nil, modern.CareerComponent{}, baEarned, baLegacy, []string{"teaching_licensed"}, "USA", false, 40); got >= 4 {
		t.Fatalf("expected R4 school_principal locked without Master's / >=24m experience, got %d", got)
	}
	maEarned := append(slices.Clone(baEarned), modern.EarnedDegree{Tier: modern.DegreeMasters, MajorID: "education_pedagogy", CountryISO3: "USA", GradTick: 48})
	maLegacy := []string{modern.DegreeBachelors, modern.DegreeMasters}
	if got := modern.EffectiveMaxRungForRole(byID["school_principal"], eduHistR1, modern.CareerComponent{}, maEarned, maLegacy, []string{"teaching_licensed"}, "USA", false, 90); got < 4 {
		t.Fatalf("expected licensed Master's + R1 exp to unlock R4 school_principal, got %d", got)
	}

	// 3. BuildJobSearchBoardCatalog returns strictly matching track roles and empty slice when filtered track has 0 unlocked roles.
	emptyBoard := modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
		Careers:     eduCareers,
		Faculties:   faculties,
		Edu:         95,
		Earned:      phdEarned,
		Legacy:      phdLegacy,
		WorkISO3:    "USA",
		CurrentTick: 90,
		TargetTrack: "finance",
	})
	if len(emptyBoard) != 0 {
		t.Fatalf("expected empty job search board for strict unmatched track 'finance', got %v", emptyBoard)
	}

	eduBoard := modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
		Careers:     eduCareers,
		Faculties:   faculties,
		Edu:         95,
		Earned:      phdEarned,
		Legacy:      phdLegacy,
		WorkISO3:    "USA",
		CurrentTick: 90,
		TargetTrack: "education",
	})
	if len(eduBoard) == 0 {
		t.Fatal("expected unlocked education roles on board for PhD holder")
	}
	for _, id := range eduBoard {
		if byID[id].TrackID != "education" {
			t.Fatalf("off-track role %q leaked into strict education board: %v", id, eduBoard)
		}
	}
	if !slices.Contains(eduBoard, "university_lecturer") || !slices.Contains(eduBoard, "university_professor") {
		t.Fatalf("expected university_lecturer & university_professor on strict education board, got %v", eduBoard)
	}

	// 4. PickCareerForOpportunity respects targetTrack strictly and returns "" when filtered track has no unlocked match.
	if none := modern.PickCareerForOpportunity(eduCareers, faculties, 95, phdEarned, phdLegacy, nil, nil, "USA", false, nil, modern.CareerComponent{}, 90, modern.OppTierLikely, 0, "finance", ""); none != "" {
		t.Fatalf("expected empty opportunity ID for strict unmatched track 'finance', got %q", none)
	}
	oppEdu := modern.PickCareerForOpportunity(eduCareers, faculties, 95, phdEarned, phdLegacy, nil, nil, "USA", false, nil, modern.CareerComponent{}, 90, modern.OppTierLikely, 0, "education", "")
	if oppEdu == "" || byID[oppEdu].TrackID != "education" {
		t.Fatalf("expected strict education opportunity, got %q", oppEdu)
	}

	// 5. BankruptcyBenefitPct covers high/moderate/at-will protection tiers cleanly.
	if got := modern.BankruptcyBenefitPct("DEU"); got != 60 {
		t.Fatalf("expected DEU bankruptcy pct 60, got %d", got)
	}
	if got := modern.BankruptcyBenefitPct("SGP"); got != 45 {
		t.Fatalf("expected SGP bankruptcy pct 45, got %d", got)
	}
	if got := modern.BankruptcyBenefitPct("USA"); got != 35 {
		t.Fatalf("expected USA bankruptcy pct 35, got %d", got)
	}
}

func TestSideHustlesAndRSUVestingHelpers(t *testing.T) {
	t.Parallel()

	for _, id := range []string{
		modern.SideHustleTeenPartTime,
		modern.SideHustleGigDelivery,
		modern.SideHustleFreelanceConsulting,
		modern.SideHustleDigitalMicroshop,
	} {
		spec, ok := modern.LookupSideHustle(id)
		if !ok || spec.BWCost != 14 {
			t.Fatalf("expected valid 14-BW spec for %q, got ok=%v spec=%+v", id, ok, spec)
		}
	}
	if _, ok := modern.LookupSideHustle("unknown"); ok {
		t.Fatal("expected unknown side hustle lookup to fail")
	}

	wage := kernel.Amount(600_000)
	teenSpec, _ := modern.LookupSideHustle(modern.SideHustleTeenPartTime)
	if got := modern.ComputeSideHustleMonthlyGross(teenSpec, wage, 20); got != 108_000 {
		t.Fatalf("expected teen part-time 0.18x gross 108000, got %d", got)
	}
	if got := modern.ComputeSideHustleMonthlyGross(teenSpec, 0, 20); got != 0 {
		t.Fatalf("expected 0 gross on non-positive wage, got %d", got)
	}
	freeSpec, _ := modern.LookupSideHustle(modern.SideHustleFreelanceConsulting)
	baseFree := modern.ComputeSideHustleMonthlyGross(freeSpec, wage, 55)
	highEduFree := modern.ComputeSideHustleMonthlyGross(freeSpec, wage, 95)
	if baseFree != 300_000 || highEduFree <= baseFree {
		t.Fatalf("expected consulting base 300000 and edu scaling > base, got base=%d high=%d", baseFree, highEduFree)
	}

	// Equity eligibility and RSU grant / vesting checks.
	if modern.IsEquityEligibleRole(modern.CareerDef{SectorID: "tech", TrackID: "tech", Rung: 2}) {
		t.Fatal("expected R2 tech role ineligible for RSU grant")
	}
	if modern.IsEquityEligibleRole(modern.CareerDef{SectorID: "legal", TrackID: "policy", Rung: 5}) ||
		modern.IsEquityEligibleRole(modern.CareerDef{SectorID: "consumer", TrackID: "education", Rung: 5}) ||
		modern.IsEquityEligibleRole(modern.CareerDef{SectorID: "defense", TrackID: "military", Rung: 4}) ||
		modern.IsEquityEligibleRole(modern.CareerDef{SectorID: "defense", TrackID: "public_safety", Rung: 4}) ||
		modern.IsEquityEligibleRole(modern.CareerDef{ID: "esports_hall_of_famer", SectorID: "consumer", TrackID: "esports", Rung: 4}) ||
		modern.IsEquityEligibleRole(modern.CareerDef{ID: "open_source_maintainer", SectorID: "tech", TrackID: "tech", Rung: 3}) ||
		modern.IsEquityEligibleRole(modern.CareerDef{SectorID: "healthcare", TrackID: "medicine", Rung: 4}) {
		t.Fatal("expected policy, education, military, public_safety, special-hobby, and R4 medicine roles ineligible for RSU grants")
	}
	if !modern.IsEquityEligibleRole(modern.CareerDef{SectorID: "healthcare", TrackID: "medicine", Rung: 5}) ||
		!modern.IsEquityEligibleRole(modern.CareerDef{SectorID: "consumer", TrackID: "hospitality", Rung: 4}) {
		t.Fatal("expected R5+ medicine and R4 hospitality roles eligible for RSU grants")
	}

	r3Grant := modern.ComputeRSUGrantMillis(modern.CareerDef{SectorID: "tech", Rung: 3}, 1_000_000, 10_000)
	r7Grant := modern.ComputeRSUGrantMillis(modern.CareerDef{SectorID: "tech", Rung: 7}, 2_000_000, 10_000)
	if r3Grant != 720_000 || r7Grant <= r3Grant {
		t.Fatalf("expected R3 grant 720000 millis and R7 > R3, got r3=%d r7=%d", r3Grant, r7Grant)
	}
	if zero := modern.ComputeRSUGrantMillis(modern.CareerDef{SectorID: "tech", Rung: 3}, 1_000_000, 0); zero != 0 {
		t.Fatalf("expected 0 grant when market price <= 0, got %d", zero)
	}

	sched := kernel.VestingSchedule{
		ID:         1,
		Grantor:    10,
		Recipient:  2,
		TotalUnits: 100_000, // 100 shares in milli-shares
		CliffTick:  12,
		EndTick:    48,
		Active:     true,
	}
	if got := modern.ComputeRSUVestedUnitsForTick(sched, 11); got != 0 {
		t.Fatalf("expected 0 vested before cliff, got %d", got)
	}
	cliffAmt := modern.ComputeRSUVestedUnitsForTick(sched, 12)
	if cliffAmt != 25_000 {
		t.Fatalf("expected exact 25%% cliff (25000 millis) at tick 12, got %d", cliffAmt)
	}
	sched.VestedUnits += cliffAmt
	midAmt := modern.ComputeRSUVestedUnitsForTick(sched, 30)
	if midAmt != 37_500 {
		t.Fatalf("expected linear half of remaining 75%% (37500 millis) at tick 30, got %d", midAmt)
	}
	sched.VestedUnits += midAmt
	finalAmt := modern.ComputeRSUVestedUnitsForTick(sched, 48)
	if finalAmt != 37_500 || sched.VestedUnits+finalAmt != 100_000 {
		t.Fatalf("expected remaining 37500 millis at EndTick 48, got %d", finalAmt)
	}
}
