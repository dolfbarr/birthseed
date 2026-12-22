package modern_test

import (
	"math"
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
)

func TestV0200PreferredSpecsAndNewTrackHelpers(t *testing.T) {
	t.Parallel()

	// 1. CanonicalCareerTracks & symmetric adjacency across 25 tracks (incl. v2.17.0 mining).
	tracks := modern.CanonicalCareerTracks()
	if len(tracks) != 25 {
		t.Fatalf("expected 25 canonical career tracks, got %d", len(tracks))
	}
	for _, want := range []string{"allied_health", "hospitality", "trades", "media", "public_safety", "military", "agritech", "mining", "esports"} {
		if !slices.Contains(tracks, want) {
			t.Fatalf("missing track %q in CanonicalCareerTracks()", want)
		}
	}
	for _, tr := range tracks {
		for _, adj := range modern.AdjacentTracks(tr) {
			if !slices.Contains(modern.AdjacentTracks(adj), tr) {
				t.Fatalf("asymmetric track adjacency: %s -> %s", tr, adj)
			}
		}
	}

	// 2. PreferredSpecs specialization match behavior.
	cSpec := modern.CareerDef{
		ID:             "executive_chef",
		SectorID:       "consumer",
		TrackID:        "hospitality",
		Rung:           3,
		RequiredDegree: modern.DegreeBachelors,
		RequiredMajors: []string{"hospitality_culinary"},
		PreferredSpecs: []string{"culinary_arts"},
		MajorGateMode:  modern.MajorGateSoft,
	}
	degCulinary := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "hospitality_culinary", SpecializationID: "culinary_arts"}}
	degHotel := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "hospitality_culinary", SpecializationID: "hotel_tourism"}}

	mmMatch := modern.EvaluateCareerMajorMatch(cSpec, degCulinary, nil, "USA", false)
	if !mmMatch.ExactMajor || !mmMatch.SpecMatch || math.Abs(mmMatch.SpecBonusDelta-0.05) > 1e-9 {
		t.Fatalf("expected +0.05 SpecBonusDelta on matching PreferredSpecs, got %+v", mmMatch)
	}
	mmMiss := modern.EvaluateCareerMajorMatch(cSpec, degHotel, nil, "USA", false)
	if !mmMiss.ExactMajor || mmMiss.SpecMatch || mmMiss.SpecBonusDelta != 0 {
		t.Fatalf("expected 0 SpecBonusDelta when SpecializationID mismatches PreferredSpecs, got %+v", mmMiss)
	}

	cAnySpec := cSpec
	cAnySpec.PreferredSpecs = nil
	mmFallback := modern.EvaluateCareerMajorMatch(cAnySpec, degHotel, nil, "USA", false)
	if !mmFallback.SpecMatch || math.Abs(mmFallback.SpecBonusDelta-0.05) > 1e-9 {
		t.Fatalf("expected legacy +0.05 SpecBonusDelta when PreferredSpecs is empty, got %+v", mmFallback)
	}

	// 3. VeteranInterviewBonus universal military/public_safety + trades credential bonus.
	vetTags := map[string]bool{modern.TagVeteranService: true}
	if b := modern.VeteranInterviewBonus(vetTags, "BRA", "military"); math.Abs(b-0.10) > 1e-9 {
		t.Fatalf("expected +0.10 military veteran bonus even in BRA, got %v", b)
	}
	if b := modern.VeteranInterviewBonus(vetTags, "BRA", "public_safety"); math.Abs(b-0.06) > 1e-9 {
		t.Fatalf("expected +0.06 public_safety veteran bonus in BRA, got %v", b)
	}
	tradeDef := modern.CareerDef{ID: "master_tradesperson", SectorID: "real_estate", TrackID: "trades", Rung: 3}
	if cb := modern.CareerCredentialBonus(tradeDef, []string{"trade_certified"}); math.Abs(cb-0.10) > 1e-9 {
		t.Fatalf("expected +0.10 trade_certified bonus on trades track, got %v", cb)
	}
}

func TestV0200ProHobbiesEsportsCulinaryFilmmakingAndTechProGates(t *testing.T) {
	t.Parallel()

	for _, disc := range []string{modern.HobbyEsports, modern.HobbyFilmmaking, modern.HobbyCulinary} {
		if _, ok := modern.HobbySpecFor(disc); !ok {
			t.Fatalf("missing HobbySpecFor(%q)", disc)
		}
	}

	inn := modern.InnateAttributes{Intellect: 16, Physique: 14, Charisma: 12}
	if gotCap := modern.HobbyDisciplineSoftCap(modern.HobbyEsports, modern.HobbyDomainTech, inn, []string{modern.CongSportsTalent}); gotCap <= modern.SoftCapFor(15) {
		t.Fatalf("expected esports CongSportsTalent soft-cap boost above SoftCapFor(15)=%v, got %v", modern.SoftCapFor(15), gotCap)
	}
	if gotRate := modern.HobbyDisciplineRateMult(modern.HobbyEsports, modern.HobbyDomainTech, inn, nil); gotRate <= 1.0 {
		t.Fatalf("expected positive esports rate multiplier, got %v", gotRate)
	}
	if modern.EsportsMonthlyPerfDrag(23) != 0 || modern.EsportsMonthlyPerfDrag(24) <= 0 || modern.EsportsMonthlyPerfDrag(27) <= modern.EsportsMonthlyPerfDrag(24) {
		t.Fatal("unexpected EsportsMonthlyPerfDrag age curve")
	}

	hc := &modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyEsports, Domain: modern.HobbyDomainTech, Skill: 88, Tier: modern.HobbyTierElite, PeakTier: modern.HobbyTierElite},
			{Discipline: modern.HobbyCoding, Domain: modern.HobbyDomainTech, Skill: 91, Tier: modern.HobbyTierElite, PeakTier: modern.HobbyTierElite},
			{Discipline: modern.HobbyCulinary, Domain: modern.HobbyDomainArts, Skill: 66, Tier: modern.HobbyTierCompetitive},
			{Discipline: modern.HobbyFilmmaking, Domain: modern.HobbyDomainArts, Skill: 66, Tier: modern.HobbyTierCompetitive},
		},
		CompetitionMedals: 2,
		PublishedWorks:    1,
	}
	if !modern.HasCulinaryHobbySynergy(hc) || !modern.HasFilmmakingHobbySynergy(hc) {
		t.Fatal("expected culinary and filmmaking synergies when skill >= 65")
	}
	if b := modern.HobbyCareerExtraCredBonus(hc, modern.CareerDef{TrackID: "hospitality"}); math.Abs(b-0.10) > 1e-9 {
		t.Fatalf("expected +0.10 hospitality culinary bonus, got %v", b)
	}
	if b := modern.HobbyCareerExtraCredBonus(hc, modern.CareerDef{TrackID: "media"}); math.Abs(b-0.08) > 1e-9 {
		t.Fatalf("expected +0.08 media filmmaking bonus, got %v", b)
	}

	if ok, _ := modern.MeetsHobbyCareerGate("esports_rookie", 16, 10, 10, false, false, 0, hc); !ok {
		t.Fatal("expected esports_rookie unlocked at age 16 with esports skill 88")
	}
	if ok, _ := modern.MeetsHobbyCareerGate("esports_rookie", 25, 10, 10, false, false, 0, hc); ok {
		t.Fatal("expected esports_rookie window closed at age 25")
	}
	if ok, _ := modern.MeetsHobbyCareerGate("esports_world_finalist", 29, 60, 10, false, false, 0, hc); ok {
		t.Fatal("expected esports_world_finalist blocked at age 29")
	}
	if ok, _ := modern.MeetsHobbyCareerGate("indie_tech_fellow", 22, 50, 10, false, false, 0, hc); ok {
		t.Fatal("expected indie_tech_fellow blocked below v2.2.0 gate (coding 91 < 94, 2 medals < 3, rep 50 < 60)")
	}
	hc.Hobbies = []modern.HobbyRecord{{Discipline: modern.HobbyCoding, Skill: 95}}
	hc.CompetitionMedals = 3
	if ok, _ := modern.MeetsHobbyCareerGate("indie_tech_fellow", 22, 62, 10, false, false, 0, hc); !ok {
		t.Fatal("expected indie_tech_fellow unlocked with coding 95, 3 medals, rep 62")
	}
}
