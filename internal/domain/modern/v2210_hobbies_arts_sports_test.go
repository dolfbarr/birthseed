package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
)

func TestV2210HobbiesSoftCapPastimesAndCreativeGates(t *testing.T) {
	t.Parallel()

	// 1. All 12 new pastimes exist and carry expected restorative vs serious bandwidth & upkeep.
	newDiscs := []string{
		modern.HobbyCalligraphy, modern.HobbyDIYWoodworking, modern.HobbyCamping,
		modern.HobbyStargazing, modern.HobbyBirdwatching, modern.HobbySauna,
		modern.HobbyBowling, modern.HobbyGolf, modern.HobbyTeaCeremony,
		modern.HobbyMangaComics, modern.HobbyWalking, modern.HobbyGoBaduk,
	}
	for _, d := range newDiscs {
		sp, ok := modern.HobbySpecFor(d)
		if !ok {
			t.Fatalf("missing HobbySpec for %q", d)
		}
		if modern.HobbyBaseBandwidth(d, modern.HobbyTierCasual) <= 0 {
			t.Fatalf("expected positive base BW for %q", d)
		}
		if sp.Restorative && modern.HobbyBaseBandwidth(d, modern.HobbyTierCasual) > 2 {
			t.Fatalf("restorative pastime %q must cost 1-2 BW at casual tier, got %d", d, sp.BaseCasualBW)
		}
		_ = modern.HobbyBaseBandwidth(d, modern.HobbyTierCompetitive)
		_ = modern.HobbyBaseBandwidth(d, modern.HobbyTierElite)
		_ = modern.HobbyMonthlyUpkeepBps(d)
	}
	if modern.HobbyMonthlyUpkeepBps("unknown") != 0 {
		t.Fatal("expected 0 upkeep for unknown hobby")
	}

	// Restorative pastimes cost 1-2 BW without inflating serious rank penalty.
	hc := modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyWalking, Domain: modern.HobbyDomainCivicLifestyle, Tier: modern.HobbyTierCasual, Skill: 50, Active: true, BandwidthCost: 1},
			{Discipline: modern.HobbySauna, Domain: modern.HobbyDomainCivicLifestyle, Tier: modern.HobbyTierCasual, Skill: 45, Active: true, BandwidthCost: 1},
			{Discipline: modern.HobbyDIYWoodworking, Domain: modern.HobbyDomainCivicLifestyle, Tier: modern.HobbyTierCasual, Skill: 80, Active: true, BandwidthCost: 6},
			{Discipline: modern.HobbyGolf, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCasual, Skill: 60, Active: true, BandwidthCost: 6},
			{Discipline: modern.HobbyStargazing, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierCasual, Skill: 55, Active: true, BandwidthCost: 2},
			{Discipline: modern.HobbyGoBaduk, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierCasual, Skill: 85, Active: true, BandwidthCost: 6},
		},
		PublishedWorks:    5,
		CompetitionMedals: 2,
	}
	// Serious rank 1 (6) + rank 2 (8) + rank 3 (9) + restorative (1 + 1 + 2) = 27 BW.
	if bw := modern.ActiveHobbiesBandwidth(&hc); bw != 27 {
		t.Fatalf("expected 27 BW for mixed serious+restorative hobbies, got %d", bw)
	}
	if disc := modern.HobbyDIYMaintenanceDiscount(&hc); disc <= 0.10 || disc > 0.15 {
		t.Fatalf("unexpected DIY maintenance discount: %v", disc)
	}
	if modern.HobbyDIYMaintenanceDiscount(nil) != 0 {
		t.Fatal("expected 0 DIY discount for nil")
	}
	if bonus := modern.HobbyGolfNetworkingBonus(&hc); bonus != 0.06 {
		t.Fatalf("expected 0.06 golf networking bonus, got %v", bonus)
	}
	atten, mainEff, _ := modern.HobbyPassiveStressContribution(&hc, 40)
	if atten <= 0 || mainEff <= 0 {
		t.Fatalf("expected positive stress buffer from restorative hobbies: %v %v", atten, mainEff)
	}
	inj, ncd := modern.HobbySportsHealthModifiers(&hc)
	if ncd >= 0 || inj < 0 {
		t.Fatalf("unexpected sports/cardio health modifiers: inj=%v ncd=%v", inj, ncd)
	}
	if b := modern.HobbyCareerExtraCredBonus(&hc, modern.CareerDef{TrackID: "finance"}); b < 0.10 {
		t.Fatalf("expected combined golf+go finance bonus >= 0.10, got %v", b)
	}
	if b := modern.HobbyCareerExtraCredBonus(&hc, modern.CareerDef{TrackID: "science"}); b < 0.04 {
		t.Fatalf("expected stargazing science bonus >= 0.04, got %v", b)
	}

	// 2. Dedicated Performing Arts, Dancer, Idol, Symphony & Pro Go career gates.
	if !modern.IsCreativeProCareer("musician_hof_virtuoso") || !modern.IsDancerCareer("dancer_principal") ||
		modern.IsDancerCareer("dancer_choreographer_director") || !modern.IsIdolCareer("idol_trainee") ||
		!modern.IsSymphonyCareer("symphony_conductor") || !modern.IsGoProCareer("go_title_holder") {
		t.Fatal("career classifier helpers failed")
	}
	if modern.DancerMonthlyPerfDrag(25) != 0 || modern.DancerMonthlyPerfDrag(33) <= 0 || modern.DancerMonthlyPerfDrag(38) <= modern.DancerMonthlyPerfDrag(33) {
		t.Fatal("unexpected dancer monthly perf drag")
	}
	artsHC := modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyMusic, Domain: modern.HobbyDomainArts, Skill: 90, Active: true},
			{Discipline: modern.HobbyGoBaduk, Domain: modern.HobbyDomainTech, Skill: 95, Active: true},
		},
		PublishedWorks:    5,
		CompetitionMedals: 2,
	}
	for _, cid := range []string{
		"musician_session_player", "musician_touring_artist", "musician_recording_headliner", "musician_hof_virtuoso",
		"dancer_corps_ballet", "dancer_soloist", "dancer_choreographer_director",
		"idol_group_member", "idol_lead_star",
		"symphony_section_musician", "symphony_principal_chair", "symphony_conductor",
		"go_insei_pro", "go_high_dan_pro", "go_title_holder",
	} {
		if ok, why := modern.MeetsHobbyCareerGate(cid, 25, 70, 14, true, false, 0, &artsHC); !ok {
			t.Fatalf("expected %q to pass gate, got %q", cid, why)
		}
		if ok, _ := modern.MeetsHobbyCareerGate(cid, 25, 10, 10, false, false, 0, nil); ok {
			t.Fatalf("expected %q to fail gate without hobbies", cid)
		}
	}
	if ok, why := modern.MeetsHobbyCareerGate("idol_trainee", 17, 10, 10, false, false, 0, &artsHC); !ok {
		t.Fatalf("expected idol_trainee to pass at age 17, got %q", why)
	}
}

func TestV2210IdolSymphonyProLeaguesOlympicsBoardAndFandom(t *testing.T) {
	t.Parallel()

	// Idol math
	ic := &modern.IdolCareerState{Active: true, Stage: modern.IdolStageTrainee, AgencyTier: modern.IdolAgencyBig, VocalSkill: 65, DanceSkill: 70, TraineeMonths: 8, TraineeDebtUSD: 500_000}
	if modern.ActiveIdolBandwidth(ic) != modern.IdolTraineeBWCost || modern.ActiveIdolBandwidth(nil) != 0 {
		t.Fatal("unexpected ActiveIdolBandwidth")
	}
	if o := modern.ComputeIdolAuditionOdds(16, 15, 60, modern.IdolAgencyBig); o < 0.12 || o > 0.90 {
		t.Fatalf("unexpected idol audition odds: %v", o)
	}
	if d := modern.ComputeIdolDebutOdds(ic, 14); d < 0.15 || d > 0.92 {
		t.Fatalf("unexpected idol debut odds: %v", d)
	}
	ic.Stage = modern.IdolStageGroupActive
	ic.FanclubSize = 50_000
	if modern.ActiveIdolBandwidth(ic) != modern.IdolActiveBWCost {
		t.Fatal("unexpected active idol BW")
	}
	gross, artist, debt, fans := modern.ComputeIdolComebackRevenueUSD(ic, 60, 0.90)
	if gross <= 0 || artist <= 0 || debt <= 0 || fans <= 0 {
		t.Fatalf("unexpected idol comeback return: gross=%d artist=%d debt=%d fans=%d", gross, artist, debt, fans)
	}

	// Symphony math
	sym := &modern.SymphonyCareerState{Active: true, ChairRank: modern.SymphonyChairSection}
	if modern.ActiveSymphonyBandwidth(sym) != modern.SymphonyActiveBWCost || modern.ActiveSymphonyBandwidth(nil) != 0 {
		t.Fatal("unexpected ActiveSymphonyBandwidth")
	}
	if modern.SymphonyNextChair("") != modern.SymphonyChairSection ||
		modern.SymphonyNextChair(modern.SymphonyChairSection) != modern.SymphonyChairPrincipal ||
		modern.SymphonyNextChair(modern.SymphonyChairPrincipal) != modern.SymphonyChairConcertmaster ||
		modern.SymphonyNextChair(modern.SymphonyChairConcertmaster) != modern.SymphonyChairSoloist ||
		modern.SymphonyNextChair(modern.SymphonyChairSoloist) != modern.SymphonyChairConductor {
		t.Fatal("unexpected symphony chair progression")
	}
	if modern.SymphonyMonthlyStipendFor(modern.SymphonyChairConductor, modern.SymphonyTierWorld) <= modern.SymphonyMonthlyStipendFor(modern.SymphonyChairSection, modern.SymphonyTierRegional) {
		t.Fatal("expected conductor world philharmonic stipend > regional section")
	}
	if o := modern.ComputeSymphonyAuditionOdds(80, true, 16, modern.SymphonyChairPrincipal); o < 0.10 || o > 0.90 {
		t.Fatalf("unexpected symphony audition odds: %v", o)
	}

	// Pro Team Leagues & 5 Martial Arts
	leagues := modern.CanonicalProTeamLeagues()
	if len(leagues) != 9 {
		t.Fatalf("expected 9 pro team leagues, got %d", len(leagues))
	}
	for _, lg := range leagues {
		if _, ok := modern.LookupProTeamLeague(lg.ID); !ok {
			t.Fatalf("LookupProTeamLeague(%q) failed", lg.ID)
		}
	}
	for _, ma := range []string{modern.SportDisciplineJudo, modern.SportDisciplineKarate, modern.SportDisciplineTaekwondo, modern.SportDisciplineKendo, modern.SportDisciplineSambo} {
		if !modern.IsMartialArtDiscipline(ma) {
			t.Fatalf("expected IsMartialArtDiscipline(%q) true", ma)
		}
		if mult := modern.MartialArtRegionalPrestigeMult(ma, "JPN"); mult < 1.0 {
			t.Fatalf("unexpected martial art prestige mult: %v", mult)
		}
	}
	if modern.MartialArtRegionalPrestigeMult(modern.SportDisciplineSambo, "RUS") <= 1.0 ||
		modern.MartialArtRegionalPrestigeMult(modern.SportDisciplineTaekwondo, "KOR") <= 1.0 {
		t.Fatal("expected regional martial arts prestige boost")
	}
	if modern.BeltDanLabelKey(0) != "modern.sports.belt.kyu" || modern.BeltDanLabelKey(1) != "modern.sports.belt.dan_1" || modern.BeltDanLabelKey(10) != "modern.sports.belt.dan_10" {
		t.Fatal("unexpected belt/dan label keys")
	}

	// Olympics & Figure Skating early peak
	if !modern.IsOlympicDiscipline(modern.SportDisciplineSwimming) || !modern.IsOlympicDiscipline(modern.SportDisciplineFigureSkating) {
		t.Fatal("expected swimming & figure_skating Olympic eligible")
	}
	for _, iso := range []string{"USA", "KOR", "RUS", "CHN", "FRA", "JPN", "BRA"} {
		rew := modern.ComputeOlympicMedalReward(iso, "gold", 0)
		if rew.OneTimeBonusUSD <= 0 || rew.PensionPointsAdd != 90 {
			t.Fatalf("unexpected Olympic gold reward for %s: %+v", iso, rew)
		}
		if iso != "USA" && rew.MonthlyStipendUSD <= 0 {
			t.Fatalf("expected lifetime monthly Olympic stipend for %s", iso)
		}
		_ = modern.ComputeOlympicMedalReward(iso, "silver", 0)
		_ = modern.ComputeOlympicMedalReward(iso, "bronze", 0)
	}
	if peak19 := modern.ComputeAthleticPeakFactorForDiscipline(modern.SportDisciplineFigureSkating, 19, 15, 0); peak19 <= modern.ComputeAthleticPeakFactorForDiscipline(modern.SportDisciplineFigureSkating, 30, 15, 0) {
		t.Fatal("expected figure skating peak at age 19 > age 30")
	}

	// Board Games & Local Fandom
	if modern.ChessTitleForElo(2720) != "Super-GM" || modern.ChessTitleForElo(2510) != "GM" ||
		modern.ChessTitleForElo(2410) != "IM" || modern.ChessTitleForElo(2310) != "FM" ||
		modern.ChessTitleForElo(2210) != "CM" || modern.ChessTitleForElo(1900) != "" {
		t.Fatal("unexpected ChessTitleForElo mapping")
	}
	if modern.GoRankForDan(9, true) != "9-dan" || modern.GoRankForDan(0, true) != "insei" || modern.GoRankForDan(0, false) != "kyu" {
		t.Fatal("unexpected GoRankForDan mapping")
	}
	if d := modern.ComputeEloDelta(1800, 2200, 1.0); d <= 0 {
		t.Fatalf("expected positive Elo delta for upset win, got %d", d)
	}
	for _, tier := range []string{modern.BoardTierLocal, modern.BoardTierNational, modern.BoardTierInternational, modern.BoardTierTitleMatch} {
		if _, ok := modern.LookupBoardTournamentSpec(tier); !ok {
			t.Fatalf("missing board tier %q", tier)
		}
	}
	if modern.DefaultLocalClubID("modern:city:tokyo", modern.ClubSportBaseball) != "bbc_tokyo" ||
		modern.SeasonTicketMonthlyUSD(modern.ClubSportFootball) <= 0 {
		t.Fatal("unexpected fandom helper values")
	}
}
