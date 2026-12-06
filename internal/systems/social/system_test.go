package social_test

import (
	"slices"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/social"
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
