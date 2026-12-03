package social_test

import (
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
