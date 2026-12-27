package modern

import (
	"slices"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450EducationHobbiesAndRegProf(t *testing.T) {
	// education.go: SecondaryCompletionChance, ScholarshipDiscount, DegreeAdmissionOdds, NextCareerRung, DefaultCareerIDForSector, OpportunityCategory, PickRoleForProgression, BuildJobSearchBoard, BuildJobSearchBoardCatalog.
	if p := SecondaryCompletionChance(0, 0.8, FamilyClassMiddleClass, 0.05, ChildSchoolPublic, 30); p != 0.98 {
		t.Fatalf("SecondaryCompletionChance(0) = %f want 0.98", p)
	}
	pRich := SecondaryCompletionChance(0.85, 0.95, FamilyClassAffluent, 0.0, ChildSchoolPrivate, 50)
	pPoor := SecondaryCompletionChance(0.55, 0.70, FamilyClassExtremePoverty, 0.30, ChildSchoolPublic, 15)
	if pRich <= pPoor || pPoor < 0.35 || pRich > 0.995 {
		t.Fatalf("SecondaryCompletionChance ordering failed: rich=%f poor=%f", pRich, pPoor)
	}
	if ScholarshipDiscount(InnateAttributes{Intellect: 16}, nil, 60, 40) != 1.0 ||
		ScholarshipDiscount(InnateAttributes{Intellect: 10}, []string{CongProdigy}, 20, 40) != 1.0 ||
		ScholarshipDiscount(InnateAttributes{Intellect: 14}, nil, 40, 40) != 0.50 ||
		ScholarshipDiscount(InnateAttributes{Intellect: 10}, []string{CongSportsTalent}, 40, 40) != 0.50 ||
		ScholarshipDiscount(InnateAttributes{Intellect: 10}, nil, 40, 40) != 0.0 {
		t.Fatal("ScholarshipDiscount tiers mismatch")
	}
	for _, spec := range []DegreeSpec{
		{Tier: DegreeVocational, MinEducation: 20},
		{Tier: DegreeBachelors, MinEducation: 40},
		{Tier: DegreeMasters, MinEducation: 55, RequiresDegree: DegreeBachelors},
		{Tier: DegreeMBA, MinEducation: 60, RequiresDegree: DegreeBachelors},
		{Tier: DegreeProfessional, MinEducation: 65, RequiresDegree: DegreeBachelors},
		{Tier: DegreePhD, MinEducation: 70, RequiresDegree: DegreeMasters},
		{Tier: "other", MinEducation: 30},
	} {
		b, ed, ap, td, _ := DegreeAdmissionOdds(spec, 65, InnateAttributes{Intellect: 13}, []string{CongSportsTalent}, 0, []string{DegreeBachelors})
		if b <= 0 || td != 0 || ap < 0 {
			t.Fatalf("DegreeAdmissionOdds(%s) unexpected: base=%f edu=%f apt=%f tert=%f", spec.Tier, b, ed, ap, td)
		}
	}
	// Prodigy + missing prerequisite branch.
	_, edMiss, apProd, _, _ := DegreeAdmissionOdds(DegreeSpec{Tier: DegreeMasters, MinEducation: 55, RequiresDegree: DegreeBachelors}, 55, InnateAttributes{Intellect: 12}, []string{CongProdigy}, 0.80, nil)
	if edMiss >= 0 || apProd <= 0 {
		t.Fatalf("expected missing-degree penalty and prodigy boost: ed=%f ap=%f", edMiss, apProd)
	}

	// NextCareerRung across every career ladder branch + unknown fallback.
	allLadderRoles := []string{
		"it_support_tech", "junior_developer", "software_engineer", "senior_software_engineer", "staff_engineer",
		"tech_team_lead", "engineering_manager", "director_of_engineering",
		"bank_teller", "junior_analyst", "financial_associate", "senior_quant_analyst", "finance_manager", "finance_director",
		"clinical_nurse", "senior_clinical_nurse", "general_dentist", "medical_resident", "surgical_resident",
		"emergency_physician", "attending_physician", "attending_surgeon", "senior_consultant_physician", "senior_surgeon", "medical_dept_head",
		"paralegal_specialist", "compliance_legal_analyst", "junior_legal_associate", "legal_trainee_clerk",
		"judicial_clerk", "legal_associate", "in_house_counsel", "public_defender", "assistant_prosecutor",
		"senior_prosecutor", "senior_litigation_counsel", "senior_corporate_counsel", "legal_practice_lead",
		"trial_judge", "appellate_judge",
		"research_assistant", "research_associate", "postdoc_researcher", "senior_research_scientist", "principal_investigator",
		"field_technician", "plant_engineer",
		"retail_associate", "marketing_specialist", "store_manager",
		"property_manager", "defense_engineer",
	}
	for _, id := range allLadderRoles {
		step, ok := NextCareerRung(id)
		if !ok || step.NextCareerID == "" || step.NextRung <= 1 {
			t.Fatalf("NextCareerRung(%s) failed: %+v ok=%v", id, step, ok)
		}
	}
	if _, ok := NextCareerRung("unknown_role_xyz"); ok {
		t.Fatal("unknown role must not have a next rung")
	}

	// DefaultCareerIDForSector & OpportunityCategory.
	sectorWant := map[string]string{
		"tech": "junior_developer", "finance": "junior_analyst", "healthcare": "clinical_nurse",
		"legal": "paralegal_specialist", "energy": "field_technician", "real_estate": "property_manager",
		"defense": "junior_defense_analyst", "other": "retail_associate",
	}
	for sec, want := range sectorWant {
		if got := DefaultCareerIDForSector(sec); got != want {
			t.Fatalf("DefaultCareerIDForSector(%s) = %q want %q", sec, got, want)
		}
	}
	if OpportunityCategory("job_offer") != OppCatCareer ||
		OpportunityCategory("uni_scholarship") != OppCatUniversity ||
		OpportunityCategory("micro_venture") != OppCatBusiness ||
		OpportunityCategory("mystery_event") != OppCatLife {
		t.Fatal("OpportunityCategory mismatch")
	}

	// PickRoleForProgression, PickOpportunityRole, BuildJobSearchBoard across negative roll, high rung, lame trait.
	rng := kernel.NewRNG(4530, 1)
	if r := PickRoleForProgression(85, []string{DegreeMBA, DegreePhD, DegreeBachelors}, 6, OppTierDream, -3); r == "" {
		t.Fatal("PickRoleForProgression negative roll returned empty")
	}
	if r := PickRoleForProgression(5, nil, -1, OppTierStretch, 2); r == "" {
		t.Fatal("PickRoleForProgression low edu returned empty")
	}
	if r := PickOpportunityRole(45, []string{DegreeBachelors}, OppTierLikely, 1); r == "" {
		t.Fatal("PickOpportunityRole returned empty")
	}
	boardLame := BuildJobSearchBoard(30, []string{DegreeVocational}, []string{CongLame}, 0, rng)
	if len(boardLame) == 0 || slices.Contains(boardLame, "field_technician") {
		t.Fatalf("BuildJobSearchBoard with CongLame invalid: %v", boardLame)
	}

	// BuildJobSearchBoardCatalog: empty catalog fallback, explicit track empty/non-empty, mobility/cred/tech-synergy/discovery backfill.
	if emptyCat := BuildJobSearchBoardCatalog(JobSearchBoardInput{Edu: 40, RNG: rng}); len(emptyCat) == 0 {
		t.Fatal("empty catalog should fall back to BuildJobSearchBoard")
	}
	careers := []CareerDef{
		{ID: "it_support_tech", TrackID: "tech", SectorID: "tech", Rung: 1, MinEducation: 24, RequiredDegree: DegreeVocational},
		{ID: "junior_developer", TrackID: "tech", SectorID: "tech", Rung: 1, MinEducation: 35, RequiredDegree: DegreeBachelors, Branch: BranchCore},
		{ID: "field_technician", TrackID: "energy", SectorID: "energy", Rung: 1, MinEducation: 25},
		{ID: "bank_teller", TrackID: "finance", SectorID: "finance", Rung: 1, MinEducation: 20},
		{ID: "retail_associate", TrackID: "consumer", SectorID: "consumer", Rung: 1, MinEducation: 15},
		{ID: "paralegal_specialist", TrackID: "law", SectorID: "legal", Rung: 1, MinEducation: 30, RequiredCredTag: "bar_license"},
		{ID: "pro_athlete_rookie", TrackID: "sports", SectorID: "consumer", Rung: 1, MinEducation: 10},
		{ID: "store_manager", TrackID: "consumer", SectorID: "consumer", Rung: 1, MinEducation: 20},
		{ID: "property_manager", TrackID: "real_estate", SectorID: "real_estate", Rung: 1, MinEducation: 25},
		{ID: "marketing_specialist", TrackID: "media", SectorID: "consumer", Rung: 1, MinEducation: 25},
		{ID: "too_high_edu", TrackID: "science", SectorID: "science", Rung: 1, MinEducation: 99},
	}
	techHobbies := &HobbiesComponent{
		CompetitionMedals: 1,
		Hobbies:           []HobbyRecord{{Discipline: HobbyCoding, Domain: HobbyDomainTech, Skill: 70, Active: true}},
	}
	// Explicit track with no matches returns empty slice.
	if noMatch := BuildJobSearchBoardCatalog(JobSearchBoardInput{
		Careers: careers, Edu: 50, TargetTrack: "aviation", RNG: rng,
	}); len(noMatch) != 0 {
		t.Fatalf("explicit unmatched track should return empty, got %v", noMatch)
	}
	// Explicit track match with tech hobby synergy waiving degree.
	techBoard := BuildJobSearchBoardCatalog(JobSearchBoardInput{
		Careers: careers, Edu: 50, Hobbies: techHobbies, TargetTrack: "tech", TargetBranch: BranchCore,
		PrevBoardIDs: []string{"it_support_tech"}, RNG: rng,
	})
	if len(techBoard) < 2 {
		t.Fatalf("tech hobby synergy should unlock it_support_tech and junior_developer: %v", techBoard)
	}
	// Auto board with CongLame (filters field_technician), missing bar_license (filters paralegal), primary+discovery stratification.
	autoBoard := BuildJobSearchBoardCatalog(JobSearchBoardInput{
		Careers: careers, Edu: 50, Congenital: []string{CongLame}, Hobbies: techHobbies,
		ActiveCareer: CareerComponent{CareerDefID: "junior_developer", Rung: 1},
		Earned:       []EarnedDegree{{Tier: DegreeBachelors, MajorID: "cs_ict"}},
		PrevBoardIDs: []string{"bank_teller"}, RNG: rng,
	})
	if len(autoBoard) != 6 || slices.Contains(autoBoard, "field_technician") || slices.Contains(autoBoard, "paralegal_specialist") {
		t.Fatalf("autoBoard unexpected: %v", autoBoard)
	}
	// All candidates blocked -> fallback {"retail_associate", "bank_teller"}.
	if fb := BuildJobSearchBoardCatalog(JobSearchBoardInput{
		Careers: []CareerDef{{ID: "only_blocked", TrackID: "law", Rung: 1, RequiredCredTag: "missing_cred"}},
		Edu:     50,
	}); len(fb) != 2 || fb[0] != "retail_associate" {
		t.Fatalf("all-blocked fallback mismatch: %v", fb)
	}

	// hobbies.go: esports softcap/rate, restorative BW, upkeep, active BW, DIY discount, golf bonus, stress/health modifiers, scholarships, synergies, MeetsHobbyCareerGate.
	if capE := HobbyDisciplineSoftCap(HobbyEsports, HobbyDomainTech, InnateAttributes{Intellect: 15, Physique: 15}, []string{CongSportsTalent}); capE < 60 {
		t.Fatalf("esports softcap too low: %f", capE)
	}
	if rateE := HobbyDisciplineRateMult(HobbyEsports, HobbyDomainTech, InnateAttributes{Intellect: 14, Physique: 14}, nil); rateE <= 1.0 {
		t.Fatalf("esports rate mult should exceed 1.0: %f", rateE)
	}
	if HobbyBaseBandwidth(HobbyWalking, HobbyTierElite) != 10 ||
		HobbyBaseBandwidth(HobbyWalking, HobbyTierCompetitive) != 6 ||
		HobbyBaseBandwidth(HobbyWalking, HobbyTierCasual) <= 0 ||
		HobbyMonthlyUpkeepBps("unknown_hobby_id") != 0 {
		t.Fatal("HobbyBaseBandwidth / UpkeepBps mismatch")
	}
	if ActiveHobbiesBandwidth(nil) != 0 || HobbyDIYMaintenanceDiscount(nil) != 0 || HobbyGolfNetworkingBonus(nil) != 0 {
		t.Fatal("nil hobby helpers should return 0")
	}
	hc := &HobbiesComponent{
		STEMScholarshipFrac: 0.50,
		CompetitionMedals:   3,
		PublishedWorks:      4,
		ProAthletePeakRung:  3,
		ProEsportsPeakRung:  2,
		Hobbies: []HobbyRecord{
			{Discipline: HobbyWalking, Domain: HobbyDomainCivicLifestyle, Tier: HobbyTierCasual, Active: true, BandwidthCost: 10},
			{Discipline: HobbyDIYWoodworking, Domain: HobbyDomainArts, Tier: HobbyTierCasual, Skill: 60, Active: true},
			{Discipline: HobbyGolf, Domain: HobbyDomainSports, Tier: HobbyTierCompetitive, Skill: 50, Active: true},
			{Discipline: HobbyBasketball, Domain: HobbyDomainSports, Tier: HobbyTierElite, PeakTier: HobbyTierElite, Skill: 80, Active: true},
			{Discipline: HobbyCoding, Domain: HobbyDomainTech, Tier: HobbyTierCompetitive, Skill: 95, Active: true},
			{Discipline: HobbyRobotics, Domain: HobbyDomainTech, Tier: HobbyTierCasual, Skill: 95, Active: true},
			{Discipline: HobbyChess, Domain: HobbyDomainTech, Tier: HobbyTierElite, Skill: 95, Active: true},
			{Discipline: HobbyGoBaduk, Domain: HobbyDomainTech, Tier: HobbyTierElite, Skill: 95, Active: true},
			{Discipline: HobbyEsports, Domain: HobbyDomainTech, Tier: HobbyTierElite, Skill: 95, Active: true},
			{Discipline: HobbyCulinary, Domain: HobbyDomainArts, Tier: HobbyTierCasual, Skill: 70, Active: true},
			{Discipline: HobbyFilmmaking, Domain: HobbyDomainArts, Tier: HobbyTierCasual, Skill: 70, Active: true},
			{Discipline: HobbyPhotography, Domain: HobbyDomainArts, Tier: HobbyTierCasual, Skill: 70, Active: true},
			{Discipline: HobbyMusic, Domain: HobbyDomainArts, Tier: HobbyTierElite, Skill: 88, Active: true},
			{Discipline: HobbyWriting, Domain: HobbyDomainArts, Tier: HobbyTierElite, Skill: 88, Active: true},
			{Discipline: HobbyStargazing, Domain: HobbyDomainCivicLifestyle, Tier: HobbyTierCasual, Skill: 60, Active: true},
			{Discipline: HobbyParaAthletics, Domain: HobbyDomainSports, Tier: HobbyTierElite, Skill: 82, Active: true},
		},
	}
	if ActiveHobbiesBandwidth(hc) <= 0 || HobbyDIYMaintenanceDiscount(hc) <= 0.05 || HobbyGolfNetworkingBonus(hc) != 0.06 {
		t.Fatal("active hobby helpers mismatch")
	}
	if att, me, compOff := HobbyPassiveStressContribution(hc, 75); att != 0.10 || me != 0.60 || compOff != 0.5 {
		t.Fatalf("HobbyPassiveStressContribution = (%f,%f,%f)", att, me, compOff)
	}
	if inj, ncd := HobbySportsHealthModifiers(&HobbiesComponent{Hobbies: []HobbyRecord{{Discipline: HobbySauna, Domain: HobbyDomainCivicLifestyle, Active: true}}}); inj != 0 || ncd != -0.22 {
		t.Fatalf("low-injury cardio modifier mismatch: inj=%f ncd=%f", inj, ncd)
	}
	if inj, ncd := HobbySportsHealthModifiers(&HobbiesComponent{Hobbies: []HobbyRecord{{Discipline: HobbyFootball, Domain: HobbyDomainSports, Tier: HobbyTierCasual, Active: true}}}); inj != 0.15 || ncd != -0.30 {
		t.Fatalf("casual sports health modifier mismatch: inj=%f ncd=%f", inj, ncd)
	}
	if HobbyRecordScholarshipFrac(HobbyRecord{Domain: HobbyDomainSports, Discipline: HobbyTennis, Skill: 60}) != 0.50 ||
		HobbyRecordScholarshipFrac(HobbyRecord{Domain: HobbyDomainSports, Discipline: HobbyBasketball, Skill: 70, PeakTier: HobbyTierCompetitive}) != 1.0 ||
		IsCompetitiveHobby("not_a_hobby") {
		t.Fatal("HobbyRecordScholarshipFrac / IsCompetitiveHobby mismatch")
	}
	if ScholarshipDiscountWithHobbies(InnateAttributes{Intellect: 10}, nil, 40, 40, DegreeBachelors, hc) != 1.0 {
		t.Fatal("athletic scholarship should elevate Bachelor discount to 1.0")
	}
	for _, tr := range []string{"tech", "finance", "hospitality", "media", "creative", "law", "science"} {
		if b := HobbyCareerExtraCredBonus(hc, CareerDef{TrackID: tr}); b <= 0 {
			t.Fatalf("expected positive hobby synergy bonus for track %s", tr)
		}
	}
	// MeetsHobbyCareerGate: test BOTH passing AND failing gates across all special hobby career branches!
	specialCareers := []string{
		"pro_athlete_rookie", "pro_athlete_starter", "pro_athlete_allstar", "pro_athlete_legend",
		"youth_coach", "club_head_coach", "national_team_coach",
		"indie_creator", "published_author_musician", "acclaimed_creative_director", "cultural_icon",
		"musician_session_player", "musician_touring_artist", "musician_recording_headliner", "musician_hof_virtuoso",
		"dancer_corps_ballet", "dancer_soloist", "dancer_choreographer_director",
		"idol_trainee", "idol_group_member", "idol_lead_star",
		"symphony_section_musician", "symphony_principal_chair", "symphony_conductor",
		"go_insei_pro", "go_high_dan_pro", "go_title_holder",
		"pro_chess_master", "chess_grandmaster", "world_chess_contender",
		"esports_rookie", "esports_pro_starter", "esports_world_finalist", "esports_hall_of_famer",
		"open_source_maintainer", "bug_bounty_specialist", "indie_tech_fellow",
		"ordinary_job_default",
	}
	for _, cid := range specialCareers {
		age := 24
		if cid == "idol_trainee" {
			age = 18
		}
		okPass, reason := MeetsHobbyCareerGate(cid, age, 70, 14, true, false, 72, hc)
		if !okPass {
			t.Fatalf("MeetsHobbyCareerGate(%s) should pass, failed: %s", cid, reason)
		}
		if cid != "ordinary_job_default" {
			okFail, _ := MeetsHobbyCareerGate(cid, 12, 10, 8, false, true, 0, nil)
			if okFail {
				t.Fatalf("MeetsHobbyCareerGate(%s) should fail for underage/unskilled", cid)
			}
		}
	}
	// Mobility-impaired para-athlete passes with HobbyParaAthletics >= 78, fails without.
	if ok, _ := MeetsHobbyCareerGate("pro_athlete_rookie", 20, 40, 10, false, true, 0, hc); !ok {
		t.Fatal("para-athlete with skill 82 should pass pro_athlete_rookie")
	}
	if ok, _ := MeetsHobbyCareerGate("pro_athlete_rookie", 28, 40, 10, false, false, 0, hc); ok {
		t.Fatal("age 28 should fail pro_athlete_rookie window")
	}
	if ok, _ := MeetsHobbyCareerGate("esports_rookie", 26, 40, 10, false, false, 0, hc); ok {
		t.Fatal("age 26 should fail esports_rookie window")
	}
	if ok, _ := MeetsHobbyCareerGate("esports_rookie", 20, 40, 10, false, false, 0, nil); ok {
		t.Fatal("nil hobbies should fail esports_rookie skill gate")
	}

	// regulated_professions.go: all regional/country fallbacks, residency, clerkship, judicial, GEM, PrimaryMajorForTrack, ProfessionalStep1SubtitleKey.
	if LegalQualificationProfileForCountry("MEX") != LegalProfileCivilLawReferendariat ||
		LegalQualificationProfileForCountry("USA") != LegalProfileNorthAmericaBar ||
		LegalQualificationProfileForCountry("CAN") != LegalProfileCommonwealthSplit ||
		LegalQualificationProfileForCountry("GBR") != LegalProfileCommonwealthSplit ||
		LegalQualificationProfileForCountry("RUS") != LegalProfileCISJuristAdvocate ||
		LegalQualificationProfileForCountry("DEU") != LegalProfileCivilLawReferendariat {
		t.Fatal("LegalQualificationProfileForCountry mismatch")
	}
	if ResidencyDurationMonthsForCountry("RUS", "general") != 24 ||
		ResidencyDurationMonthsForCountry("RUS", "surgery") != 36 ||
		ResidencyDurationMonthsForCountry("USA", "general") != 36 ||
		ResidencyDurationMonthsForCountry("USA", "surgery") != 60 {
		t.Fatal("ResidencyDurationMonthsForCountry mismatch")
	}
	if LegalClerkshipDurationMonthsForCountry("USA") != 0 ||
		LegalClerkshipDurationMonthsForCountry("RUS") != 24 ||
		LegalClerkshipDurationMonthsForCountry("DEU") != 24 ||
		LegalClerkshipDurationMonthsForCountry("FRA") != 18 ||
		LegalClerkshipDurationMonthsForCountry("CAN") != 12 ||
		LegalClerkshipDurationMonthsForCountry("GBR") != 24 {
		t.Fatal("LegalClerkshipDurationMonthsForCountry mismatch")
	}
	if JudicialMinExperienceMonthsForCountry("RUS") != 60 ||
		JudicialMinExperienceMonthsForCountry("DEU") != 24 ||
		JudicialMinExperienceMonthsForCountry("GBR") != 60 ||
		JudicialMinExperienceMonthsForCountry("USA") != 48 {
		t.Fatal("JudicialMinExperienceMonthsForCountry mismatch")
	}
	if JudicialMinAgeForCountry("RUS") != 25 || JudicialMinAgeForCountry("USA") != 28 || JudicialMinAgeForCountry("DEU") != 25 {
		t.Fatal("JudicialMinAgeForCountry mismatch")
	}
	if !IsJudicialRole("trial_judge") || IsJudicialRole("paralegal_specialist") ||
		!IsResidencyRole("surgical_resident") || IsResidencyRole("attending_surgeon") ||
		!IsSurgicalRole("attending_surgeon") || !IsPracticingSurgeonRole("chief_of_surgery") ||
		IsPracticingSurgeonRole("surgical_resident") || !IsLegalClerkshipRole("judicial_clerk") {
		t.Fatal("role predicates mismatch")
	}
	bioDeg := []EarnedDegree{{Tier: DegreeBachelors, MajorID: "natural_sciences"}}
	artDeg := []EarnedDegree{{Tier: DegreeBachelors, MajorID: "humanities_arts"}}
	if !CanEnrollMedicalMasters(bioDeg, nil) || CanEnrollMedicalMasters(artDeg, nil) ||
		!GraduateEntryMedicineEligible(bioDeg, nil) || GraduateEntryMedicineEligible(artDeg, nil) {
		t.Fatal("medical masters / GEM eligibility mismatch")
	}
	if dur := EffectiveDegreeDurationMonths("GBR", DegreeProfessional, "medicine_clinical", bioDeg, nil); dur != 48 {
		t.Fatalf("GEM accelerated duration = %d want 48", dur)
	}
	for tr, want := range map[string]string{
		"medicine": "medicine_clinical", "allied_health": "pharmacy_nursing", "law": "law_jurisprudence",
		"finance": "economics_finance", "tech": "cs_ict", "science": "natural_sciences",
		"energy": "elec_energy_eng", "policy": "public_policy_diplomacy", "education": "education_pedagogy", "unknown": "",
	} {
		if got := PrimaryMajorForTrack(tr); got != want {
			t.Fatalf("PrimaryMajorForTrack(%s) = %q want %q", tr, got, want)
		}
	}
	for _, iso := range []string{"USA", "JPN", "DEU", "RUS", "GBR", "BRA"} {
		if k := ProfessionalStep1SubtitleKey(iso); k == "" {
			t.Fatalf("ProfessionalStep1SubtitleKey(%s) empty", iso)
		}
	}
}
