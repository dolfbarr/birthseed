package markets

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV140IPOFundamentalsSanctionsShockTradeTiltAndFrozenDividendEscrow(t *testing.T) {
	ws := kernel.NewWorldState(1403, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	comps := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(comps); err != nil {
		t.Fatal(err)
	}
	bus := kernel.NewEventBus()

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, kernel.ReserveCurrency, 100_000_000_000, "test:seed")

	usa := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindCountry, Alive: true,
		BaseStats: map[kernel.StatID]float64{statGDPGrowth: 0.03, statInflation: 0.02, statPolicyRate: 0.04},
	})
	_ = kernel.SetComponent(usa, comps, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: kernel.ReserveCurrency})
	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	ws.Graph.Add(kernel.Relation{From: deu.ID, To: usa.ID, Kind: kernel.RelTradePact, Strength: 0.8, Symmetric: true})
	ws.Graph.Add(kernel.Relation{From: deu.ID, To: usa.ID, Kind: kernel.RelTariffs, Strength: 0.2})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, comps, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: usa.ID})

	// 1. Live IPO issuer business + listing.
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, biz.ID, kernel.ReserveCurrency, 50_000_000, "test:biz_cash")
	_ = kernel.SetComponent(biz, comps, modern.CompFirm, modern.FirmComponent{
		SectorID: "tech", Currency: kernel.ReserveCurrency, PlayerOwned: true,
		Trailing4QtrEBITDA: [4]kernel.Amount{200_000_000, 220_000_000, 240_000_000, 260_000_000},
		RDPrograms:         []modern.RDProgram{{ID: "p1", Kind: modern.RDKindBreakthrough, Completed: true, MoatUntilTick: 100}},
	})
	ipoMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(ipoMkt, comps, modern.CompMarket, modern.MarketComponent{
		SectorID: "tech", CountryID: usa.ID, Currency: kernel.ReserveCurrency,
		Price: 5_000, PrevPrice: 5_000, IsCompanyListing: true, IssuerBusinessID: biz.ID,
		Ticker: "TECH", TotalSharesMillis: 100_000_000, Beta: 1.1, Volatility: 0.05,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: ipoMkt.ID, Kind: kernel.RelOwns, CreatedAt: 0, Meta: map[string]float64{"qty_millis": 1000}})

	// 2. Sector market with frozen shareholder -> quarterly dividend must escrow.
	secMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(secMkt, comps, modern.CompMarket, modern.MarketComponent{
		SectorID: "industrial", CountryID: usa.ID, Currency: kernel.ReserveCurrency,
		Price: 10_000, PrevPrice: 10_000, QuarterlyDividend: 200, DividendYieldBase: 0.04, Beta: 1.0, Volatility: 0.04,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: secMkt.ID, Kind: kernel.RelOwns, CreatedAt: 0, Meta: map[string]float64{"qty_millis": 10_000, "frozen_by": float64(deu.ID)}})

	sys := New(capPool.ID)
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Components: comps, Bus: bus}

	// Emit sanctions event and verify non-colliding modifier + immediate valuation shock.
	ws.Clock.Tick = 1
	if err := sys.onSanctions(ctx, kernel.Event{
		Type:    modern.EventSanctionsImposed,
		Payload: modern.SanctionsImposedPayload{FromCountryID: deu.ID, ToCountryID: usa.ID, Severity: 0.60},
	}); err != nil {
		t.Fatalf("onSanctions: %v", err)
	}
	secAfterSanc, _, _ := kernel.GetComponent[modern.MarketComponent](secMkt, comps, modern.CompMarket)
	if secAfterSanc.Price >= 10_000 {
		t.Fatalf("expected sanctions valuation shock below 10000, got %d", secAfterSanc.Price)
	}

	// Step to quarter boundary tick 3.
	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("markets tick 3: %v", err)
	}
	ipoAfter, _, _ := kernel.GetComponent[modern.MarketComponent](ipoMkt, comps, modern.CompMarket)
	if ipoAfter.LastEarningsTick != 3 || ipoAfter.Price <= 5_000 {
		t.Fatalf("expected fundamental-linked upward reprice toward high EBITDA fair value, got price=%d tick=%d", ipoAfter.Price, ipoAfter.LastEarningsTick)
	}
	actorPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, comps, modern.CompPerson)
	if actorPC.FrozenEscrowByCcy[kernel.ReserveCurrency] <= 0 {
		t.Fatal("expected frozen sector dividend escrowed on actor")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed: %v", err)
	}
}
