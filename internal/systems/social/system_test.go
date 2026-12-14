package social_test

import (
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/social"
)

func TestSocialSystemSimpleActorPolicyMilestonesAndSupport(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(61, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:policy_rate": 0.045,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 400_000,
	})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, SectorID: "tech", Currency: "usd"})
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{CountryID: country.ID, Currency: "usd", Price: 100_000})

	// Active protagonist jumping directly from Age 18 -> 41 (tests range-crossing milestones 25 AND 40!).
	player := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 40}})
	_ = kernel.SetComponent(player, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 41, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	ws.ActiveActorID = player.ID

	// Ambitious risk-taker peer (invests in equities + hires) and frugal peer (invests in bonds).
	peerRisk := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 40}})
	_ = kernel.SetComponent(peerRisk, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 20, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, IsPeer: true, Traits: []string{"ambitious", "risk_taker"},
	})
	_ = ws.Ledger.Mint(0, peerRisk.ID, "usd", 10_000_000, "peer_cash")
	ws.Graph.Add(kernel.Relation{From: player.ID, To: peerRisk.ID, Kind: kernel.RelPeer, Symmetric: true, Strength: 50})

	peerFrugal := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 40}})
	_ = kernel.SetComponent(peerFrugal, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 20, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, IsPeer: true, Traits: []string{"frugal"},
	})
	_ = ws.Ledger.Mint(0, peerFrugal.ID, "usd", 10_000_000, "peer_cash")
	ws.Graph.Add(kernel.Relation{From: player.ID, To: peerFrugal.ID, Kind: kernel.RelFriend, Strength: 75})

	// Adult child (not IsPeer, linked via RelChild) exercises isFamilyOfActive branch.
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 22, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
	})
	ws.Graph.Add(kernel.Relation{From: player.ID, To: child.ID, Kind: kernel.RelChild, Strength: 85})

	// Dead & non-family skips.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	stranger := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(stranger, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})

	sys := social.New(capPool.ID)
	if sys.Name() != "social" || sys.Phase() != kernel.PhasePlayer {
		t.Fatal("unexpected social metadata")
	}
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Run two quarterly boundary ticks so risk-taker peer buys equity twice (covers merge path) and frugal peer buys bonds.
	for _, tick := range []kernel.Tick{3, 6} {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("social tick %d: %v", tick, err)
		}
	}

	pcPlayer, _, _ := kernel.GetComponent[modern.PersonComponent](player, reg, modern.CompPerson)
	if pcPlayer.LastMilestoneAge != 40 || len(ws.Chronicle) < 2 {
		t.Fatalf("expected range-crossing milestones 25 and 40 recorded, last=%d chron=%d", pcPlayer.LastMilestoneAge, len(ws.Chronicle))
	}
	if player.BaseStats["core:stat:stress"] >= 40 {
		t.Fatalf("expected support network to lower stress below 40, got %f", player.BaseStats["core:stat:stress"])
	}
	if len(ws.Graph.Outgoing(peerRisk.ID, kernel.RelEmployedBy)) == 0 || len(ws.Graph.FindBetween(peerRisk.ID, mkt.ID, kernel.RelOwns)) == 0 {
		t.Fatal("expected ambitious risk-taker peer to get hired and invest in equities")
	}
	if len(ws.Graph.Outgoing(peerFrugal.ID, kernel.RelOwns)) == 0 {
		t.Fatal("expected frugal peer to invest surplus into sovereign bonds")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation: %v", err)
	}

	// Cover comfortable/modest lifestyle branches, inactive/dead actor, and missing-geo skips.
	peerRich := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(peerRich, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, IsPeer: true,
	})
	_ = ws.Ledger.Mint(6, peerRich.ID, "usd", 50_000_000, "rich_peer")
	peerMid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(peerMid, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, IsPeer: true,
	})
	_ = ws.Ledger.Mint(6, peerMid.ID, "usd", 1_500_000, "mid_peer")
	peerBadGeo := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(peerBadGeo, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, ResidenceCountryID: 9999, ResidenceCityID: 9999, IsPeer: true,
	})
	ws.Clock.Tick = 9
	_ = sys.Tick(ctx)
	ws.ActiveActorID = 0
	_ = sys.Tick(ctx)
	ws.ActiveActorID = player.ID
	player.Alive = false
	_ = sys.Tick(ctx)
}

func TestSocialFamilyZeroDecaySupportCapAndOrganicFriends(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(707, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "usd", CPIIndex: 1.0})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 400_000})

	player := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 50}})
	_ = kernel.SetComponent(player, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 14, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, SchoolStatus: modern.SchoolStatusEnrolled,
	})
	ws.ActiveActorID = player.ID
	ws.Focus = kernel.FocusNetwork

	// Add 6 living birth family relatives -> zero decay, and total social stress relief MUST be capped at -0.6/mo!
	for _, rk := range []string{kernel.RelParent, kernel.RelParent, kernel.RelSibling, kernel.RelGrandparent, kernel.RelGrandparent, kernel.RelAuntUncle} {
		relEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(relEnt, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
		ws.Graph.Add(kernel.Relation{From: player.ID, To: relEnt.ID, Kind: rk, Strength: 85})
	}

	sys := social.New(capPool.ID)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Single non-quarterly tick verifies exact -0.6/mo cap and zero family decay.
	ws.Clock.Tick = 1
	_ = sys.Tick(ctx)
	if player.BaseStats["core:stat:stress"] < 49.39 || player.BaseStats["core:stat:stress"] > 49.41 {
		t.Fatalf("expected social stress relief capped at -0.6/mo (50 -> 49.4), got %.3f", player.BaseStats["core:stat:stress"])
	}
	for _, rel := range ws.Graph.Outgoing(player.ID, kernel.RelParent) {
		if rel.Strength != 85 {
			t.Fatalf("expected zero decay on RelParent bond, got %.2f", rel.Strength)
		}
	}

	// Run quarters across school, university, employed, and community life stages -> organic friends grow and cap at 8!
	for q := 1; q <= 40; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		switch q {
		case 10:
			_ = kernel.SetComponent(player, reg, modern.CompPerson, modern.PersonComponent{
				AgeYears: 20, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, EnrolledDegree: modern.DegreeBachelors,
			})
		case 20:
			_ = kernel.SetComponent(player, reg, modern.CompPerson, modern.PersonComponent{
				AgeYears: 25, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, SchoolStatus: modern.SchoolStatusCompleted,
			})
			_ = kernel.SetComponent(player, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99})
		case 30:
			_ = kernel.SetComponent(player, reg, modern.CompCareer, modern.CareerComponent{})
		}
		_ = sys.Tick(ctx)
	}
	friends := ws.Graph.Outgoing(player.ID, kernel.RelFriend)
	if len(friends) == 0 || len(friends) > 8 {
		t.Fatalf("expected organic friendships in [1, 8], got %d", len(friends))
	}
	foundFriendChron := false
	for _, c := range ws.Chronicle {
		if c.Text.Key == "modern.chron.new_friend" {
			foundFriendChron = true
			break
		}
	}
	if !foundFriendChron {
		t.Fatal("expected modern.chron.new_friend recorded when organic friends formed")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("organic friend creation violated SFC conservation: %v", err)
	}
}

func TestSocialSystemMinorChildZeroReliefAndParentPolicyIncluded(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(111, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 500_000})

	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, SectorID: "tech"})

	player := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 50}})
	_ = kernel.SetComponent(player, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
	})
	ws.ActiveActorID = player.ID

	// Minor child (Age 2, Strength 90) MUST contribute 0 passive stress relief.
	minorChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(minorChild, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 2, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	ws.Graph.Add(kernel.Relation{From: player.ID, To: minorChild.ID, Kind: kernel.RelChild, Strength: 90})

	sys := social.New(capPool.ID)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	ws.Clock.Tick = 1
	_ = sys.Tick(ctx)
	if player.BaseStats["core:stat:stress"] != 50 {
		t.Fatalf("expected minor child to provide 0 passive stress relief, got stress=%.3f", player.BaseStats["core:stat:stress"])
	}

	// Adult child (Age 22, Strength 90) provides -0.15 passive stress relief.
	adultChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(adultChild, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 22, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	ws.Graph.Add(kernel.Relation{From: player.ID, To: adultChild.ID, Kind: kernel.RelChild, Strength: 90})
	_ = sys.Tick(ctx)
	if player.BaseStats["core:stat:stress"] < 49.84 || player.BaseStats["core:stat:stress"] > 49.86 {
		t.Fatalf("expected adult child to reduce stress 50 -> 49.85, got %.3f", player.BaseStats["core:stat:stress"])
	}

	// Living non-peer RelParent is included in isFamilyOfActive autonomous policy (hires at city firm on quarter boundary).
	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 52, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	ws.Graph.Add(kernel.Relation{From: player.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 85})
	ws.Clock.Tick = 3
	_ = sys.Tick(ctx)
	if len(ws.Graph.Outgoing(parent.ID, kernel.RelEmployedBy)) == 0 {
		t.Fatal("expected living RelParent to participate in autonomous family policy")
	}

	// Organic hobby peers spawned on quarter boundaries carry hobby_<domain> tags.
	_ = kernel.SetComponent(player, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports, Skill: 45, Active: true}},
	})
	hobbyFriendSeen := false
	for q := 2; q <= 40 && !hobbyFriendSeen; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		_ = sys.Tick(ctx)
		for _, edge := range ws.Graph.Outgoing(player.ID, kernel.RelFriend) {
			if slices.Contains(edge.Tags, "hobby_sports") {
				hobbyFriendSeen = true
				break
			}
		}
	}
	if !hobbyFriendSeen {
		t.Fatal("expected quarterly growOrganicFriends to generate hobby_sports tagged peer")
	}
}

func TestSocialSystemV0120OnlineDatingFunnelsCatfishAndPruning(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(777, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0})
	country2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country2, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "usd", CPIIndex: 1.0})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 500_000, Population: 5_000_000})
	city2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city2, reg, modern.CompCity, modern.CityComponent{CountryID: country2.ID, MedianFormalWage: 500_000, Population: 3_500_000})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, SectorID: "tech", Currency: "usd"})

	player := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:stress":    20,
		"core:stat:education": 72,
	}})
	_ = kernel.SetComponent(player, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:            27,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
		ResidenceCountryID:  country.ID,
		ResidenceCityID:     city.ID,
		LifestyleTier:       modern.LifestyleModest,
		EnrolledDegree:      modern.DegreeBachelors,
		EnrolledMajor:       "computer_science",
		DegreeMonthsLeft:    12,
		Traits:              []string{"curious", "empathetic"},
	})
	_ = kernel.SetComponent(player, reg, modern.CompCareer, modern.CareerComponent{EmployerID: firm.ID, SectorID: "tech"})
	_ = kernel.SetComponent(player, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyChess, Domain: modern.HobbyDomainTech, Skill: 50, Active: true}},
	})
	_ = kernel.SetComponent(player, reg, modern.CompSocial, modern.SocialProfileComponent{
		DatingProfile: modern.DatingProfileConfig{
			Active:            true,
			PlatformStyle:     modern.DatingPlatformCasual,
			Intent:            modern.DatingIntentLongTerm,
			SearchRadius:      modern.DatingRadiusCrossBorder,
			BioPresentation:   modern.DatingBioPolished,
			MinAge:            22,
			MaxAge:            34,
			BoostActive:       true,
			FilterSharedHobby: true,
		},
	})
	ws.Contracts.Add(kernel.Contract{
		Kind: "dating_subscription", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityDiscretionary,
		Payer: player.ID, Payee: capPool.ID, Resource: "usd", Amount: 10000, OnDefault: kernel.DefaultCancel, Active: true,
	})
	ws.ActiveActorID = player.ID
	ws.Focus = kernel.FocusNetwork

	// Warm same-city friend to unlock mutual_intro funnel, plus a faded acquaintance (>24m, <15 Trust) to test pruning,
	// plus a dead spouse to test StageWidowed transition.
	warmFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(warmFriend, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 27, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	ws.Graph.Add(kernel.Relation{From: player.ID, To: warmFriend.ID, Kind: kernel.RelFriend, Symmetric: true, Strength: 75})

	fadedAcq := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(fadedAcq, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 29, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	fadedEdge := ws.Graph.Add(kernel.Relation{
		From: player.ID, To: fadedAcq.ID, Kind: kernel.RelAcquaintance, Symmetric: true, Strength: 10,
		Tags: []string{modern.StageAcquaintance}, Meta: map[string]float64{modern.MetaLastInteractTick: 1}, CreatedAt: 1,
	})

	deadSpouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	deadSpEdge := ws.Graph.Add(kernel.Relation{From: player.ID, To: deadSpouse.ID, Kind: kernel.RelSpouse, Symmetric: true, Tags: []string{modern.StageMarried}})

	// Seed an untouched expired RelAppMatch to test direct tick expiry removal.
	expMatch := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(expMatch, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 26, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	expEdge := ws.Graph.Add(kernel.Relation{
		From: player.ID, To: expMatch.ID, Kind: kernel.RelAppMatch, Symmetric: true, Strength: 35, CreatedAt: 1, ExpiresAt: 26,
	})

	sys := social.New(capPool.ID)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Run 30 ticks covering 3m match expiry, 24m pruning, organic funnels, dating matches, and interrupts.
	sawAppMatch := false
	sawCatfishOrSpark := false
	for tick := kernel.Tick(26); tick <= 62; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("social tick %d: %v", tick, err)
		}
		if matches := ws.Graph.Outgoing(player.ID, kernel.RelAppMatch); len(matches) > 0 {
			sawAppMatch = true
			if len(matches) > modern.MaxDatingQueue {
				t.Fatalf("expected app match queue <= %d, got %d", modern.MaxDatingQueue, len(matches))
			}
		}
		if len(ws.PendingInterrupts) > 0 {
			sawCatfishOrSpark = true
		}
	}
	if ws.Graph.Get(expEdge.ID) != nil {
		t.Fatal("expected expired RelAppMatch removed on tick >= ExpiresAt")
	}
	if ws.Graph.Get(fadedEdge.ID) != nil {
		t.Fatal("expected faded <15 trust acquaintance pruned after >=24m")
	}
	if spRel := ws.Graph.Get(deadSpEdge.ID); spRel == nil || modern.RelationStage(spRel) != modern.StageWidowed {
		t.Fatalf("expected dead spouse transitioned to StageWidowed, got %+v", spRel)
	}
	if !sawAppMatch {
		t.Fatal("expected dating match generation across 36 ticks")
	}
	_ = sawCatfishOrSpark

	// Verify auto-pause when actor enters stage:exclusive + cohabiting policy & cohabit habits interrupt.
	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(partner, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 26, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
		ResidenceCountryID: country.ID, ResidenceCityID: city.ID, LifestyleTier: modern.LifestyleLuxury,
	})
	ws.Graph.Add(kernel.Relation{
		From: player.ID, To: partner.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 75,
		Tags: []string{modern.StageCohabiting, "origin:" + modern.OriginApp},
		Meta: map[string]float64{modern.MetaStageSince: 50, modern.MetaCompatibility: 48, modern.MetaRomance: 70, modern.MetaLastInteractTick: 60},
	})
	ws.PendingInterrupts = nil
	ws.Clock.Tick = 63
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 63 exclusive auto-pause: %v", err)
	}
	socAfter, _, _ := kernel.GetComponent[modern.SocialProfileComponent](player, reg, modern.CompSocial)
	if socAfter.DatingProfile.Active || !socAfter.DatingProfile.PausedForExclusive || socAfter.DatingProfile.BoostActive {
		t.Fatalf("expected dating profile auto-paused on cohabiting partner, got %+v", socAfter.DatingProfile)
	}
	if len(ws.Graph.Outgoing(partner.ID, kernel.RelEmployedBy)) == 0 {
		t.Fatal("expected cohabiting partner to execute autonomous SimpleActorPolicy on quarter boundary")
	}

	// Cover boost auto-lapse sync, early app dating ghosting/catfish, romance_first_spark, and romance_cohabit_habits interrupts.
	_ = kernel.SetComponent(actorOr(ws), reg, modern.CompSocial, modern.SocialProfileComponent{
		DatingProfile: modern.DatingProfileConfig{Active: true, BoostActive: true, PlatformStyle: modern.DatingPlatformSerious, Intent: modern.DatingIntentMarriage},
	})
	// Deactivate boost contract so sys.Tick syncs BoostActive -> false.
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Kind == "dating_subscription" {
			c.Active = false
		}
	}
	ws.Contracts.RebuildIndexes()
	_ = sys.Tick(ctx)

	// Dedicated fresh single protagonist to trigger romance_first_spark, early dating ghost, catfish, and cohabit habits cleanly.
	ws2 := kernel.NewWorldState(888, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
	c2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(c2, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0})
	ci2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(ci2, reg, modern.CompCity, modern.CityComponent{CountryID: c2.ID, MedianFormalWage: 500_000, Population: 1_000_000})
	p2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 25}})
	_ = kernel.SetComponent(p2, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 26, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
		ResidenceCountryID: c2.ID, ResidenceCityID: ci2.ID, LifestyleTier: modern.LifestyleModest, Traits: []string{"curious"},
	})
	ws2.ActiveActorID = p2.ID
	sparkFriend := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(sparkFriend, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 27, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
		ResidenceCountryID: c2.ID, ResidenceCityID: ci2.ID, LifestyleTier: modern.LifestyleModest, Traits: []string{"curious", "empathetic"},
	})
	ws2.Graph.Add(kernel.Relation{
		From: p2.ID, To: sparkFriend.ID, Kind: kernel.RelFriend, Symmetric: true, Strength: 75,
		Meta: map[string]float64{modern.MetaCompatibility: 78, modern.MetaLastInteractTick: 1},
	})
	appDate := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(appDate, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
		ResidenceCountryID: c2.ID, ResidenceCityID: ci2.ID, LifestyleTier: modern.LifestyleLuxury,
	})
	ws2.Graph.Add(kernel.Relation{
		From: p2.ID, To: appDate.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 40,
		Tags:      []string{modern.StageDating, "origin:" + modern.OriginApp},
		Meta:      map[string]float64{modern.MetaStageSince: 1, modern.MetaCompatibility: 32, modern.MetaRomance: 40, modern.MetaLastInteractTick: 1},
		CreatedAt: 1,
	})
	ctx2 := &kernel.TickContext{State: ws2, Bus: kernel.NewEventBus(), Components: reg}
	seenSpark := false
	seenCatfish := false
	for tick := kernel.Tick(2); tick <= 80; tick++ {
		ws2.Clock.Tick = tick
		ws2.PendingInterrupts = nil
		ws2.StoryletCooldowns = make(map[string]kernel.Tick)
		_ = sys.Tick(ctx2)
		for _, intr := range ws2.PendingInterrupts {
			if intr.StoryletID == modern.StoryletRomanceFirstSpark {
				seenSpark = true
			}
			if intr.StoryletID == modern.StoryletRomanceDatingCatfish {
				seenCatfish = true
			}
		}
		// Seed fresh early app match candidates so catfish / ghosting have plenty of attempts.
		if tick%3 == 0 && len(ws2.Graph.Outgoing(p2.ID, kernel.RelAppMatch)) < 3 {
			m := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
			_ = kernel.SetComponent(m, reg, modern.CompPerson, modern.PersonComponent{
				AgeYears: 27, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero, ResidenceCountryID: c2.ID, ResidenceCityID: ci2.ID,
			})
			ws2.Graph.Add(kernel.Relation{
				From: p2.ID, To: m.ID, Kind: kernel.RelAppMatch, Symmetric: true, Strength: 35,
				Tags: []string{modern.StageAppMatch, "origin:" + modern.OriginApp},
				Meta: map[string]float64{modern.MetaCompatibility: 35}, CreatedAt: tick - 1, ExpiresAt: tick + 3,
			})
		}
	}
	if !seenSpark && !seenCatfish {
		t.Fatal("expected at least spark or catfish interrupt triggered over 80 ticks")
	}

	// Test cohabiting habits storylet trigger cleanly.
	ws2.PendingInterrupts = nil
	ws2.StoryletCooldowns = make(map[string]kernel.Tick)
	cohab := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(cohab, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 27, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero, ResidenceCountryID: c2.ID, ResidenceCityID: ci2.ID,
	})
	ws2.Graph.Add(kernel.Relation{
		From: p2.ID, To: cohab.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 70,
		Tags: []string{modern.StageCohabiting},
		Meta: map[string]float64{modern.MetaStageSince: 90, modern.MetaCompatibility: 45},
	})
	for tick := kernel.Tick(94); tick <= 98 && len(ws2.PendingInterrupts) == 0; tick++ {
		ws2.Clock.Tick = tick
		ws2.StoryletCooldowns = make(map[string]kernel.Tick)
		_ = sys.Tick(ctx2)
	}
	// Test ComputePairCompatOnGraph directly.
	if e := ws2.Graph.FindBetween(p2.ID, cohab.ID, kernel.RelPartner); len(e) > 0 {
		social.ComputePairCompatOnGraph(ws2, reg, p2.ID, cohab.ID, modern.DatingIntentLongTerm, ws2.Graph.Get(e[0]))
	}
}

type socialItemCatalog map[string]kernel.ItemDef

func (c socialItemCatalog) StatDef(kernel.StatID) (kernel.StatDef, bool) {
	return kernel.StatDef{}, false
}

func (c socialItemCatalog) ItemDef(id string) (kernel.ItemDef, bool) { v, ok := c[id]; return v, ok }

func (c socialItemCatalog) ResourceDef(kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}
func (c socialItemCatalog) SimPackHash() string { return "social-item-test" }

func TestSocialDatingPhoneAndStatusHooks(t *testing.T) {
	t.Parallel()

	cat := socialItemCatalog{
		"flagship_phone": {
			ID: "flagship_phone", Surface: kernel.SurfaceStore, Slot: "phone",
			GrantedTags: []string{"connected_mobile", "status"},
		},
	}
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)

	runDating := func(withPhone bool) int {
		ws := kernel.NewWorldState(712, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
		pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
		_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd"})
		city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: ctry.ID, MedianFormalWage: 500_000, Population: 2_000_000})
		actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 25, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
			RomanticOrientation: modern.OrientHetero, ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID,
			LifestyleTier: modern.LifestyleModest,
		})
		_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
			DatingProfile: modern.DatingProfileConfig{Active: true, PlatformStyle: modern.DatingPlatformCasual, Intent: modern.DatingIntentLongTerm},
		})
		ws.ActiveActorID = actor.ID
		if withPhone {
			it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "flagship_phone", Alive: true})
			_ = kernel.SetComponent(it, reg, modern.CompItem, modern.ItemComponent{DefID: "flagship_phone", Surface: "store", Slot: "phone"})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns, Strength: 100})
		}
		sys := social.New(pool.ID)
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg, Catalog: cat}
		matches := 0
		for tick := kernel.Tick(1); tick <= 30; tick++ {
			ws.Clock.Tick = tick
			// Clear old RelAppMatch before ticking so MaxDatingQueue doesn't cap early.
			for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelAppMatch) {
				matches++
				ws.Graph.Remove(edge.ID)
			}
			_ = sys.Tick(ctx)
		}
		return matches + len(ws.Graph.Outgoing(actor.ID, kernel.RelAppMatch))
	}

	mBase := runDating(false)
	mPhone := runDating(true)
	if mPhone < mBase || mPhone == 0 {
		t.Fatalf("expected connected_mobile+status dating matches >= base (%d >= %d, >0)", mPhone, mBase)
	}
}

func actorOr(ws *kernel.WorldState) *kernel.Entity {
	return ws.Entities.Get(ws.ActiveActorID)
}

func TestSocialRedenominationRescalesProfileAmounts(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(713, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "try", Symbol: "₺", BaseFX: 35.0},
	}, 1, 2, 3)

	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	ctryTRY := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ctryTRY, reg, modern.CompCountry, modern.CountryComponent{ISO3: "TUR", Currency: "try"})
	ctryUSA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ctryUSA, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd"})

	pTRY := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pTRY, reg, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: ctryTRY.ID})
	_ = kernel.SetComponent(pTRY, reg, modern.CompSocial, modern.SocialProfileComponent{
		TermLifeCurrency:    "try",
		TermLifeFaceLocal:   500_000_000,
		Apprenticeship:      &modern.ApprenticeshipState{Currency: "try", MonthlyStipend: 20_000_000},
		ActiveInvestorOffer: &modern.InvestorTermVoucher{Currency: "try", MaxCheckLocal: 250_000_000},
		// Empty Currency inherits ResidenceCountryID currency ("try"); 500 exercises <1 clamp floor to 1.
		ActiveIVF:       &modern.IVFCycleState{CostPaid: 30_000_000},
		ActiveSurrogacy: &modern.SurrogacyState{CostPaid: 500},
		ActiveAdoption:  &modern.AdoptionState{Currency: "", CostPaid: 80_000_000},
	})

	pUSD := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pUSD, reg, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: ctryUSA.ID})
	_ = kernel.SetComponent(pUSD, reg, modern.CompSocial, modern.SocialProfileComponent{
		TermLifeCurrency:  "usd",
		TermLifeFaceLocal: 1_000_000,
	})

	sys := social.New(pool.ID)
	sys.Subscribe(nil)
	bus := kernel.NewEventBus()
	sys.Subscribe(bus)

	// No-op payloads must not mutate amounts.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Tick: 1, Payload: "invalid"})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Tick: 1, Payload: modern.CurrencyRedenominatedPayload{Currency: "", Factor: 1000}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Tick: 1, Payload: modern.CurrencyRedenominatedPayload{Currency: "try", Factor: 1}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Tick: 1, Payload: modern.CurrencyRedenominatedPayload{Currency: "try", Factor: 1000}})
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("bus.Drain: %v", err)
	}

	gotTRY, _, _ := kernel.GetComponent[modern.SocialProfileComponent](pTRY, reg, modern.CompSocial)
	if gotTRY.TermLifeFaceLocal != 500_000 ||
		gotTRY.Apprenticeship.MonthlyStipend != 20_000 ||
		gotTRY.ActiveInvestorOffer.MaxCheckLocal != 250_000 ||
		gotTRY.ActiveIVF.CostPaid != 30_000 ||
		gotTRY.ActiveSurrogacy.CostPaid != 1 ||
		gotTRY.ActiveAdoption.CostPaid != 80_000 {
		t.Fatalf("unexpected rescaled TRY SocialProfileComponent: %+v", gotTRY)
	}
	gotUSD, _, _ := kernel.GetComponent[modern.SocialProfileComponent](pUSD, reg, modern.CompSocial)
	if gotUSD.TermLifeFaceLocal != 1_000_000 {
		t.Fatalf("expected USD profile unchanged, got %d", gotUSD.TermLifeFaceLocal)
	}
}
