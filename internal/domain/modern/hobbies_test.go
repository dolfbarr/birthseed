package modern_test

import (
	"math"
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV0112HobbiesDomainFormulasCapsAndSerialization(t *testing.T) {
	t.Parallel()

	// 1. Registry round-trip for CompHobbies.
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ent := &kernel.Entity{ID: 77, Kind: kernel.KindPerson, Alive: true}
	orig := modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyCoding, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierElite, Skill: 72, Active: true, BandwidthCost: 18, PeakTier: modern.HobbyTierElite},
			{Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCompetitive, Skill: 66, Active: true, BandwidthCost: 12, PeakTier: modern.HobbyTierCompetitive},
		},
		PublishedWorks:      3,
		CompetitionMedals:   2,
		STEMScholarshipFrac: 0.5,
		ProAthletePeakRung:  3,
	}
	if err := kernel.SetComponent(ent, reg, modern.CompHobbies, orig); err != nil {
		t.Fatalf("SetComponent CompHobbies: %v", err)
	}
	got, ok, err := kernel.GetComponent[modern.HobbiesComponent](ent, reg, modern.CompHobbies)
	if err != nil || !ok || len(got.Hobbies) != 2 || got.PublishedWorks != 3 || got.ProAthletePeakRung != 3 {
		t.Fatalf("unexpected CompHobbies round-trip: ok=%v err=%v got=%+v", ok, err, got)
	}

	// 2. Specs, canonical disciplines, bandwidths, skill gains, aptitude soft caps (35 incl. 4 Para-Sports + 12 v2.21.0).
	if all := modern.AllHobbyDisciplines(); len(all) != 35 {
		t.Fatalf("expected 35 canonical hobbies, got %d", len(all))
	}
	if sp, ok := modern.HobbySpecFor(modern.HobbyGardening); !ok || sp.Domain != modern.HobbyDomainCivicLifestyle {
		t.Fatalf("unexpected gardening spec: %+v ok=%v", sp, ok)
	}
	if sp, ok := modern.HobbySpecFor(modern.HobbyChess); !ok || sp.Domain != modern.HobbyDomainTech {
		t.Fatalf("unexpected chess spec: %+v ok=%v", sp, ok)
	}
	if _, ok := modern.HobbySpecFor("unknown"); ok {
		t.Fatal("expected unknown hobby spec false")
	}
	if modern.HobbyTierBandwidth(modern.HobbyTierCasual) != 6 ||
		modern.HobbyTierBandwidth(modern.HobbyTierCompetitive) != 12 ||
		modern.HobbyTierBandwidth(modern.HobbyTierElite) != 18 ||
		modern.HobbyTierBandwidth("other") != 6 {
		t.Fatal("unexpected tier bandwidths")
	}
	if modern.HobbyTierMonthlySkillGain(modern.HobbyTierCasual) != 0.65 ||
		modern.HobbyTierMonthlySkillGain(modern.HobbyTierCompetitive) != 1.00 ||
		modern.HobbyTierMonthlySkillGain(modern.HobbyTierElite) != 1.35 {
		t.Fatal("unexpected tier skill gains")
	}
	if modern.HobbyTierRank(modern.HobbyTierCasual) != 1 || modern.HobbyTierRank(modern.HobbyTierCompetitive) != 2 ||
		modern.HobbyTierRank(modern.HobbyTierElite) != 3 || modern.HobbyTierRank("none") != 0 {
		t.Fatal("unexpected tier ranks")
	}

	talented := modern.InnateAttributes{Intellect: 16, Physique: 16, Charisma: 12, Willpower: 12, Luck: 10}
	if scSp := modern.HobbySkillSoftCap(modern.HobbyDomainSports, talented, []string{modern.CongSportsTalent}); scSp <= modern.SoftCapFor(16) {
		t.Fatalf("expected +6 CongSportsTalent soft-cap boost, got %.1f", scSp)
	}
	if scArt := modern.HobbySkillSoftCap(modern.HobbyDomainArts, talented, nil); scArt != modern.SoftCapFor(14) {
		t.Fatalf("expected arts soft cap on avg(INT,CHA)=14, got %.1f", scArt)
	}
	if scTech := modern.HobbySkillSoftCap(modern.HobbyDomainTech, talented, nil); scTech != modern.SoftCapFor(16) {
		t.Fatalf("expected tech soft cap on INT=16, got %.1f", scTech)
	}
	if scCivic := modern.HobbySkillSoftCap(modern.HobbyDomainCivicLifestyle, talented, nil); scCivic != modern.SoftCapFor(14) {
		t.Fatalf("expected civic_lifestyle soft cap on avg(CHA,PHYS)=14, got %.1f", scCivic)
	}
	if modern.HobbySkillSoftCap("other", talented, nil) != modern.SoftCapFor(10) {
		t.Fatal("expected fallback soft cap")
	}
	if modern.HobbySkillRateMult(modern.HobbyDomainSports, talented, []string{modern.CongSportsTalent}) <= 1.0 ||
		modern.HobbySkillRateMult(modern.HobbyDomainArts, talented, nil) <= 1.0 ||
		modern.HobbySkillRateMult(modern.HobbyDomainTech, talented, nil) <= 1.0 ||
		modern.HobbySkillRateMult(modern.HobbyDomainCivicLifestyle, talented, nil) <= 1.0 ||
		modern.HobbySkillRateMult("other", talented, nil) != 1.0 {
		t.Fatal("unexpected hobby skill rate multipliers")
	}

	// 3. Active bandwidth (v2.11.0 rank-indexed: 18 + round(12*1.25)=15 -> 33) & stress buffer caps.
	if bw := modern.ActiveHobbiesBandwidth(&orig); bw != 33 {
		t.Fatalf("expected active hobbies bandwidth 18+15=33, got %d", bw)
	}
	if modern.ActiveHobbiesBandwidth(nil) != 0 {
		t.Fatal("expected nil ActiveHobbiesBandwidth == 0")
	}
	atten, mainEff, compOff := modern.HobbyPassiveStressContribution(&orig, 75)
	if atten != 0.10 || math.Abs(mainEff-0.55) > 1e-9 || compOff != 0.5 {
		t.Fatalf("unexpected HobbyPassiveStressContribution: atten=%.2f main=%.2f comp=%.2f", atten, mainEff, compOff)
	}
	if a2, m2, c2 := modern.HobbyPassiveStressContribution(&modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyMusic, Domain: modern.HobbyDomainArts, Tier: modern.HobbyTierCasual, Active: true},
			{Discipline: modern.HobbyFootball, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCasual, Active: false, InjuryPaused: true},
		},
	}, 30); a2 != 0.05 || math.Abs(m2-0.25) > 1e-9 || c2 != 0 {
		t.Fatalf("unexpected arts casual buffer: atten=%.2f main=%.2f comp=%.2f", a2, m2, c2)
	}
	if a0, m0, c0 := modern.HobbyPassiveStressContribution(nil, 80); a0 != 0 || m0 != 0 || c0 != 0 {
		t.Fatal("expected zero buffer contribution for nil HobbiesComponent")
	}

	// 4. Sports health log-odds & injury pause.
	inj1, ncd1 := modern.HobbySportsHealthModifiers(&modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyTennis, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCasual, Active: true}},
	})
	inj3, ncd3 := modern.HobbySportsHealthModifiers(&modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyTennis, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierElite, Active: true}},
	})
	if inj1 != 0.15 || ncd1 != -0.30 || inj3 != 0.65 || ncd3 != -0.65 {
		t.Fatalf("unexpected sports health log-odds: casual=(%.2f,%.2f) elite=(%.2f,%.2f)", inj1, ncd1, inj3, ncd3)
	}
	if i0, n0 := modern.HobbySportsHealthModifiers(nil); i0 != 0 || n0 != 0 {
		t.Fatal("expected zero sports health log-odds for nil")
	}

	// 5. Athletic & STEM scholarships (NCAA headcount vs equivalency selectivity).
	baseIn := modern.InnateAttributes{Intellect: 10, Physique: 14, Charisma: 10, Willpower: 10, Luck: 10}
	if d := modern.ScholarshipDiscountWithHobbies(baseIn, nil, 45, 42, modern.DegreeBachelors, &orig); d != 1.0 {
		t.Fatalf("expected basketball Skill 66 competitive to grant 100%% Bachelor scholarship, got %.2f", d)
	}
	equiv50 := modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbySwimming, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCompetitive, Skill: 62}},
	}
	if d := modern.ScholarshipDiscountWithHobbies(baseIn, nil, 45, 42, modern.DegreeBachelors, &equiv50); d != 0.50 {
		t.Fatalf("expected swimming Skill 62 to grant 50%% equivalency scholarship, got %.2f", d)
	}
	if d := modern.ScholarshipDiscountWithHobbies(baseIn, nil, 45, 42, modern.DegreeMasters, &orig); d != 0.0 {
		t.Fatalf("expected athletic scholarship NOT applied to Masters degree, got %.2f", d)
	}

	// 6. Synergies, Pro Athlete senescence, and career classifiers.
	if !modern.HasTechHobbySynergy(&orig) {
		t.Fatal("expected coding Skill 72 + 2 medals to unlock tech hobby synergy")
	}
	chessComp := modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyChess, Domain: modern.HobbyDomainTech, Skill: 80, PeakTier: modern.HobbyTierElite}},
	}
	if !modern.HasChessMasterSynergy(&chessComp) {
		t.Fatal("expected chess Skill 80 to unlock chess master synergy")
	}
	if modern.HobbyMaxSkillInDomain(&orig, modern.HobbyDomainTech) != 72 || modern.HobbySkill(nil, modern.HobbyChess) != 0 {
		t.Fatal("unexpected HobbyMaxSkillInDomain/HobbySkill")
	}
	if !modern.HasHobbyPeakTier(&orig, modern.HobbyDomainSports, modern.HobbyTierCompetitive) ||
		modern.HasHobbyPeakTier(nil, modern.HobbyDomainSports, modern.HobbyTierCasual) {
		t.Fatal("unexpected HasHobbyPeakTier result")
	}
	if modern.ProAthleteMonthlyPerfDrag(28) != 0 ||
		math.Abs(modern.ProAthleteMonthlyPerfDrag(31)-4.0/12.0) > 1e-9 ||
		math.Abs(modern.ProAthleteMonthlyPerfDrag(35)-9.0/12.0) > 1e-9 {
		t.Fatal("unexpected ProAthleteMonthlyPerfDrag values")
	}
	if !modern.IsProAthleteCareer("pro_athlete_legend") || !modern.IsCoachingCareer("national_team_coach") ||
		!modern.IsCreativeProCareer("cultural_icon") || !modern.IsChessProCareer("world_chess_contender") ||
		!modern.IsSpecialHobbyCareer("indie_creator") || modern.IsSpecialHobbyCareer("software_engineer") {
		t.Fatal("expected career pathway classifiers to return accurate results")
	}
	if ok, _ := modern.MeetsHobbyCareerGate("software_engineer", 22, 0, 10, false, false, 0, nil); !ok {
		t.Fatal("non-special role should pass gate")
	}
	if ok, _ := modern.MeetsHobbyCareerGate("pro_athlete_rookie", 19, 10, 10, false, true, 0, &orig); ok {
		t.Fatal("mobility impairment must block pro_athlete_rookie")
	}
	if ok, _ := modern.MeetsHobbyCareerGate("youth_coach", 36, 10, 10, false, true, 0, &orig); !ok {
		t.Fatal("former pro athlete with AcquiredMobilityImpaired should unlock youth_coach")
	}
	if ok, _ := modern.MeetsHobbyCareerGate("national_team_coach", 40, 60, 13, false, false, 72, &orig); !ok {
		t.Fatal("qualified veteran coach should unlock national_team_coach")
	}
	if ok, _ := modern.MeetsHobbyCareerGate("cultural_icon", 30, 70, 12, false, false, 0, &modern.HobbiesComponent{
		Hobbies:        []modern.HobbyRecord{{Discipline: modern.HobbyWriting, Domain: modern.HobbyDomainArts, Skill: 75}},
		PublishedWorks: 4,
	}); !ok {
		t.Fatal("qualified writer with 4 works and Rep 70 should unlock cultural_icon")
	}
	if ok, _ := modern.MeetsHobbyCareerGate("pro_chess_master", 20, 10, 10, false, false, 0, &chessComp); !ok {
		t.Fatal("chess Skill 80 should unlock pro_chess_master")
	}
	if modern.CoachingMonthsFromHistory([]modern.TrackExperience{{TrackID: "coaching", TotalMonths: 60}}) != 60 {
		t.Fatal("expected 60 coaching months from history")
	}
	for _, blockedCase := range []struct {
		id  string
		age int
		hob *modern.HobbiesComponent
	}{
		{"pro_athlete_rookie", 15, &orig},
		{"pro_athlete_rookie", 28, &orig},
		{"pro_athlete_rookie", 20, nil},
		{"pro_athlete_allstar", 38, &orig},
		{"youth_coach", 24, nil},
		{"club_head_coach", 25, nil},
		{"national_team_coach", 35, &orig},
		{"indie_creator", 20, nil},
		{"published_author_musician", 25, nil},
		{"acclaimed_creative_director", 25, nil},
		{"cultural_icon", 25, nil},
		{"pro_chess_master", 20, nil},
		{"chess_grandmaster", 20, nil},
		{"world_chess_contender", 20, nil},
	} {
		if ok, _ := modern.MeetsHobbyCareerGate(blockedCase.id, blockedCase.age, 10, 10, false, false, 0, blockedCase.hob); ok {
			t.Fatalf("expected gate reject for %s (age=%d)", blockedCase.id, blockedCase.age)
		}
	}
	board := modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
		Careers: []modern.CareerDef{
			{ID: "pro_athlete_rookie", TrackID: "sports", SectorID: "consumer", Rung: 1, MinEducation: 15, WageMult: 1.4},
			{ID: "junior_developer", TrackID: "tech", SectorID: "tech", Rung: 1, RequiredDegree: modern.DegreeVocational, MinEducation: 35, WageMult: 1.1},
		},
		Edu:     45,
		Hobbies: &orig,
	})
	if len(board) != 1 || board[0] != "junior_developer" {
		t.Fatalf("expected board with tech hobby synergy waiver on junior_developer only, got %v", board)
	}

	upserted := modern.UpsertHobby(nil, modern.HobbyRecord{Discipline: modern.HobbyWriting, Domain: modern.HobbyDomainArts, Skill: 10})
	upserted = modern.UpsertHobby(upserted, modern.HobbyRecord{Discipline: modern.HobbyCoding, Domain: modern.HobbyDomainTech, Skill: 20})
	upserted = modern.UpsertHobby(upserted, modern.HobbyRecord{Discipline: modern.HobbyWriting, Domain: modern.HobbyDomainArts, Skill: 45})
	if len(upserted) != 2 || upserted[0].Discipline != modern.HobbyCoding || upserted[1].Skill != 45 {
		t.Fatalf("unexpected UpsertHobby sorted state: %+v", upserted)
	}
	if slices.Contains(modern.AdjacentTracks("sports"), "policy") {
		t.Fatal("sports should not be adjacent to policy")
	}
}
