package markets_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/markets"
)

func TestMarketsSystemExDividendRedenominationSanctionsAndRealEstate(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(7, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 10_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:gdp_growth":  0.03,
		"modern:stat:inflation":   0.03,
		"modern:stat:policy_rate": 0.04,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", NeutralRate: 0.03,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, PropertyIndex: 1.0, RentIndex: 1.0,
	})
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{
		SectorID: "tech", CountryID: country.ID, Currency: "usd",
		Price: 500_000, PrevPrice: 500_000, QuarterlyDividend: 5_000,
		History: []kernel.Amount{500_000}, Beta: 1.2, RateSensitivity: 2.0, InflationPassthrough: 0.5,
	})
	holder := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: holder.ID, To: mkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 10}, CreatedAt: 0})

	bus := kernel.NewEventBus()
	sys := markets.New(capPool.ID)
	sys.Subscribe(bus)
	if sys.Name() != "markets" || sys.Phase() != kernel.PhaseMarkets {
		t.Fatal("unexpected markets metadata")
	}

	ws.Clock.Tick = 3 // Quarter boundary
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("markets tick: %v", err)
	}
	if ws.Ledger.Balance(holder.ID, "usd") != 50_000 {
		t.Fatalf("expected $500.00 (50_000) dividend payout, got %d", ws.Ledger.Balance(holder.ID, "usd"))
	}

	// Test EventCurrencyRedenominated and EventSanctionsImposed handlers.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000}})
	bus.Emit(kernel.Event{Type: modern.EventSanctionsImposed, Payload: modern.SanctionsImposedPayload{FromCountryID: country.ID, ToCountryID: country.ID, Severity: 0.5}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("drain events: %v", err)
	}
	mc, _, _ := kernel.GetComponent[modern.MarketComponent](mkt, reg, modern.CompMarket)
	if mc.Price >= 5_000 {
		t.Fatalf("expected market price rescaled by /1000, got %d", mc.Price)
	}
	if len(ws.Modifiers.Items) == 0 {
		t.Fatal("expected sanctions modifier attached")
	}
}

func TestMarketsSystemHistoryCapGuardsAndEdgePayloads(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(11, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.92},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 50_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:gdp_growth":  -0.10,
		"modern:stat:inflation":   0.02,
		"modern:stat:policy_rate": 0.05,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", NeutralRate: 0.03})

	// Market with oversized dividend (> Price/10), plus one with zero dividend (auto-initialized).
	mktCap := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mktCap, reg, modern.CompMarket, modern.MarketComponent{
		SectorID: "energy", CountryID: country.ID, Currency: "usd", Price: 1_000, QuarterlyDividend: 900,
	})
	mktZero := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mktZero, reg, modern.CompMarket, modern.MarketComponent{
		SectorID: "tech", CountryID: country.ID, Currency: "usd", Price: 100, QuarterlyDividend: 0,
	})

	// Holders testing record-date cutoff (CreatedAt >= Tick) and qty <= 0 skip.
	holder := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: holder.ID, To: mktCap.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 0}, CreatedAt: 0})
	ws.Graph.Add(kernel.Relation{From: holder.ID, To: mktCap.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 5}, CreatedAt: 100})

	// Dead/malformed entities exercising defensive guards.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	badMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(badMkt, reg, modern.CompMarket, modern.MarketComponent{CountryID: 9999, Currency: "usd", Price: 500})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	badCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(badCity, reg, modern.CompCity, modern.CityComponent{CountryID: 9999})

	bus := kernel.NewEventBus()
	sys := markets.New(capPool.ID)
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Run 27 ticks to test history cap=24, deltaRate shifts, and zero-dividend refill.
	for i := 1; i <= 27; i++ {
		ws.Clock.Tick = kernel.Tick(i)
		if i == 5 {
			country.BaseStats["modern:stat:policy_rate"] = 0.12
		}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("markets edge tick %d: %v", i, err)
		}
	}
	mc, _, _ := kernel.GetComponent[modern.MarketComponent](mktZero, reg, modern.CompMarket)
	if len(mc.History) != 24 || mc.QuarterlyDividend <= 0 {
		t.Fatalf("expected 24 history entries and positive auto-dividend, got len=%d div=%d", len(mc.History), mc.QuarterlyDividend)
	}

	// Exercise invalid/non-matching event payloads.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "eur", Factor: 1000}})
	bus.Emit(kernel.Event{Type: modern.EventSanctionsImposed, Payload: "bad"})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("drain edge events: %v", err)
	}
}
