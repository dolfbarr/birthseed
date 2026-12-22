package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestSocialCirclesBWPinsAndFocusSynergies(t *testing.T) {
	t.Parallel()

	if BW, vip, cnt := ComputeSocialCirclesBW(SocialProfileComponent{}, 15, false); BW != 0 || vip != 0 || cnt != 0 {
		t.Fatalf("expected 0 BW for minor < 18, got %d/%d/%d", BW, vip, cnt)
	}
	singleBW, vipBW, cnt := ComputeSocialCirclesBW(SocialProfileComponent{}, 24, false)
	if singleBW != 6 || vipBW != 0 || cnt != 0 {
		t.Fatalf("expected 6 BW for default single adult, got %d/%d/%d", singleBW, vipBW, cnt)
	}
	partBW, _, _ := ComputeSocialCirclesBW(SocialProfileComponent{}, 24, true)
	if partBW != 8 {
		t.Fatalf("expected 8 BW for default partnered adult, got %d", partBW)
	}

	// v2.11.0 N1 convex VIP pin BW: 3 + 3 + 3 + 4 = 13 BW across 4 pin_high entries (safety ceiling 16).
	soc := SocialProfileComponent{
		CirclePriorities: map[string]string{
			CircleFamily: PrioHigh, CirclePartner: PrioHigh, CircleFriends: PrioHigh,
			CircleWork: PrioHigh, CircleUseful: PrioHigh,
		},
		ContactPins: map[kernel.EntityID]string{
			10: PinHigh, 11: PinHigh, 12: PinHigh, 13: PinHigh, 14: PinLow,
		},
	}
	hiBW, hiVIP, vipCount := ComputeSocialCirclesBW(soc, 28, true)
	if hiBW != 50 || hiVIP != 13 || vipCount != 4 {
		t.Fatalf("expected 50 BW circles + 13 convex VIP BW across 4 VIPs, got bw=%d vip=%d cnt=%d", hiBW, hiVIP, vipCount)
	}

	if got := EffectiveCircleTier(PrioLow, kernel.FocusNetwork, CircleFriends); got != PrioNorm {
		t.Fatalf("expected FocusNetwork to boost friends Low->Norm, got %s", got)
	}
	if got := EffectiveCircleTier(PrioLow, kernel.FocusGrindCareer, CirclePartner); got != PrioOff {
		t.Fatalf("expected FocusGrindCareer to pressure partner Low->Off, got %s", got)
	}
}

func TestCityHubScoreInstTierAndRajkumarGradient(t *testing.T) {
	t.Parallel()

	nycScore, nycTier := ComputeCityHubScore(CityComponent{
		Population: 8_300_000, MedianFormalWage: 620_000, MonthlyDepthUSD: 9_000_000_000,
		SectorBonuses: map[string]float64{"finance": 0.24, "tech": 0.22},
	}, 1.0, false)
	if nycTier != CityHubGlobal || nycScore < 0.70 {
		t.Fatalf("expected NYC CityHubGlobal Tier 1 (>=0.70), got tier=%d score=%.3f", nycTier, nycScore)
	}

	lagosScore, lagosTier := ComputeCityHubScore(CityComponent{
		Population: 15_000_000, MedianFormalWage: 25_000, MonthlyDepthUSD: 80_000_000,
	}, 1.0, false)
	if lagosTier < CityHubRegional || lagosScore >= 0.70 {
		t.Fatalf("expected low-wage megacity NOT Tier 1/2 hub (Glaeser interaction), got tier=%d score=%.3f", lagosTier, lagosScore)
	}

	minT1, maxT1 := InfluenceRangeForInstTier(InstTierRank(UniTier1GlobalElite))
	minT4, maxT4 := InfluenceRangeForInstTier(InstTierRank(UniTier4OpenUnderresourced))
	if minT1 <= maxT4 || ReachTierKeyForInfluence(maxT1) != "global" || ReachTierKeyForInfluence(minT4) != "local" {
		t.Fatalf("expected Tier 1 (%v..%v) > Tier 4 (%v..%v)", minT1, maxT1, minT4, maxT4)
	}

	// Rajkumar digital weak-tie vs traditional strong-tie weight check.
	weakCol := &kernel.Relation{Kind: kernel.RelColleague, Strength: 60}
	strongBoss := &kernel.Relation{Kind: kernel.RelBoss, Strength: 85}
	if TieStrengthWeight(weakCol, true) <= TieStrengthWeight(strongBoss, true) {
		t.Fatalf("expected weak colleague tie >= strong tie in digital sector")
	}
	if TieStrengthWeight(strongBoss, false) <= TieStrengthWeight(weakCol, false) {
		t.Fatalf("expected strong boss tie > weak tie in non-digital sector")
	}
}

func TestNetworkingOddsAntiBriberyAndContactCount(t *testing.T) {
	t.Parallel()

	rng := kernel.NewRNG(13001, 42)
	if CanGiveGiftToRelation(&kernel.Relation{Kind: kernel.RelProfessor}) ||
		CanGiveGiftToRelation(&kernel.Relation{Kind: kernel.RelBoss}) ||
		CanGiveGiftToRelation(&kernel.Relation{Kind: kernel.RelClient, Tags: []string{"role:civic_official"}}) {
		t.Fatal("expected anti-bribery block on gift_support to authority figures")
	}
	if !CanGiveGiftToRelation(&kernel.Relation{Kind: kernel.RelFriend}) {
		t.Fatal("expected gift_support allowed for friends")
	}

	if CoauthorTaper(1) != 1.0 || CoauthorTaper(2) != 0.5 || CoauthorTaper(4) != 0.25 {
		t.Fatal("unexpected coauthor taper curve")
	}
	if ApprenticeshipDurationMonths("DEU") != 36 || ApprenticeshipDurationMonths("USA") != 24 {
		t.Fatal("expected 36m DEU dual apprenticeship and 24m USA")
	}

	lo := ComputeRecommendationIssueOdds(80, 2.0, 1.0, 0.1, false)
	hi := ComputeInvestorPitchOdds(80, 0.1, 40, true, true, true, false)
	intro := ComputeWarmIntroOdds(78, 2.5, 45, 0.1, 0.8)
	if lo.FinalOdds <= 0.5 || hi.FinalOdds <= 0.5 || intro.FinalOdds <= 0.5 {
		t.Fatalf("expected positive issuance/pitch/intro odds, got %v %v %v", lo.FinalOdds, hi.FinalOdds, intro.FinalOdds)
	}
	_ = rng.Float64()

	ws := kernel.NewWorldState(13002, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	a := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	p := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	t1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: a.ID, To: p.ID, Kind: kernel.RelParent, Strength: 90})
	ws.Graph.Add(kernel.Relation{
		From: a.ID, To: t1.ID, Kind: kernel.RelProfessor, Strength: 82,
		Meta: map[string]float64{MetaInfluence: 0.90},
	})
	if CountNonFamilyLivingContacts(ws, a.ID) != 1 {
		t.Fatalf("expected 1 non-family living contact, got %d", CountNonFamilyLivingContacts(ws, a.ID))
	}
	if sc := ComputeDomainNetworkScore(ws, a.ID, "research", "science", 0); sc <= 0 || sc > 1 {
		t.Fatalf("expected bounded positive research network score, got %v", sc)
	}

	// Cover additional CircleForRelation, EffectiveCircleTier, InfluenceRange, CityHub, DomainScore, and negative odds branches.
	for _, tc := range []struct {
		rel  *kernel.Relation
		want string
	}{
		{nil, CircleFriends},
		{&kernel.Relation{Kind: kernel.RelParent}, CircleFamily},
		{&kernel.Relation{Kind: kernel.RelSpouse}, CirclePartner},
		{&kernel.Relation{Kind: kernel.RelProfessor}, CircleWork},
		{&kernel.Relation{Kind: kernel.RelInvestor}, CircleUseful},
		{&kernel.Relation{Kind: kernel.RelRival}, ""},
		{&kernel.Relation{Kind: kernel.RelFriend, Tags: []string{"origin:" + OriginHobby}}, CircleUseful},
		{&kernel.Relation{Kind: kernel.RelFriend, Tags: []string{"hobby_chess"}}, CircleUseful},
	} {
		if got := CircleForRelation(tc.rel); got != tc.want {
			t.Fatalf("CircleForRelation(%v) = %q, want %q", tc.rel, got, tc.want)
		}
	}
	if EffectiveCircleTier(PrioHigh, kernel.FocusRecover, CircleFamily) != PrioHigh ||
		EffectiveCircleTier(PrioLow, kernel.FocusScoutDeals, CircleUseful) != PrioNorm ||
		EffectiveCircleTier(PrioLow, kernel.FocusUpskill, CircleWork) != PrioNorm ||
		EffectiveCircleTier(PrioOff, kernel.FocusGrindCareer, CirclePartner) != PrioOff {
		t.Fatal("unexpected EffectiveCircleTier focus synergy")
	}
	_, capTier := ComputeCityHubScore(CityComponent{Population: 1_500_000, MedianFormalWage: 280_000, MonthlyDepthUSD: 900_000_000}, 1.0, true)
	_, locTier := ComputeCityHubScore(CityComponent{Population: 40_000, MedianFormalWage: 8_000, MonthlyDepthUSD: 10_000_000}, 1.0, false)
	if capTier > CityHubMajorMetro || locTier != CityHubLocal {
		t.Fatalf("expected capTier<=2 (%d) and locTier==4 (%d)", capTier, locTier)
	}
	for tier := 1; tier <= 4; tier++ {
		if a0, b0 := InfluenceRangeForCityTier(tier); a0 <= 0 || b0 <= a0 {
			t.Fatalf("invalid city tier %d influence range %v..%v", tier, a0, b0)
		}
	}
	if ReachTierKeyForInfluence(0.65) != "national" || ReachTierKeyForInfluence(0.45) != "regional" {
		t.Fatal("unexpected ReachTierKeyForInfluence tier mapping")
	}
	inv := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	cli := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	col := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: a.ID, To: inv.ID, Kind: kernel.RelInvestor, Strength: 75, Meta: map[string]float64{MetaInfluence: 0.85}})
	ws.Graph.Add(kernel.Relation{From: a.ID, To: cli.ID, Kind: kernel.RelClient, Strength: 75, Tags: []string{"role:civic_official"}, Meta: map[string]float64{MetaInfluence: 0.70}})
	ws.Graph.Add(kernel.Relation{From: a.ID, To: col.ID, Kind: kernel.RelColleague, Strength: 65, Meta: map[string]float64{MetaInfluence: 0.65}})
	if ComputeDomainNetworkScore(ws, a.ID, "career", "tech", 10) <= 0 ||
		ComputeDomainNetworkScore(ws, a.ID, "business", "tech", 10) <= 0 ||
		ComputeDomainNetworkScore(ws, a.ID, "civic", "policy", 10) <= 0 ||
		ComputeDomainNetworkScore(ws, a.ID, "unknown", "", 0) != 0 {
		t.Fatal("unexpected ComputeDomainNetworkScore across domains")
	}
	scand := ComputeRecommendationIssueOdds(65, -1, 0, 0, true)
	burnPitch := ComputeInvestorPitchOdds(65, 0, 10, false, false, false, true)
	if scand.FinalOdds >= lo.FinalOdds || burnPitch.FinalOdds >= hi.FinalOdds {
		t.Fatal("expected scandal and burnout drags to lower odds")
	}
}
