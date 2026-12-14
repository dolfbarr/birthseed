package markets_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/markets"
)

func TestV0202CompanyIPOQuarterlyEarningsReporting(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(777, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 10_000_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:gdp_growth":  0.03,
		"modern:stat:inflation":   0.02,
		"modern:stat:policy_rate": 0.04,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", NeutralRate: 0.03})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID

	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{
		IsCompanyListing:  true,
		IssuerBusinessID:  55,
		Ticker:            "TCH55",
		FounderID:         actor.ID,
		SectorID:          "tech",
		CountryID:         country.ID,
		Currency:          "usd",
		Price:             10_000,
		PrevPrice:         10_000,
		QuarterlyDividend: 50,
		Beta:              1.2,
		Volatility:        0.08,
		DividendYieldBase: 0.02,
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: mkt.ID, Kind: kernel.RelOwns,
		Meta: map[string]float64{"qty": 100, "qty_millis": 100_000}, CreatedAt: 0,
	})

	bus := kernel.NewEventBus()
	sys := markets.New(capPool.ID)
	sys.Subscribe(bus)
	ws.Clock.Tick = 3 // quarter boundary
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("markets tick: %v", err)
	}
	mc, _, _ := kernel.GetComponent[modern.MarketComponent](mkt, reg, modern.CompMarket)
	if mc.LastEarningsTick != 3 {
		t.Fatalf("expected LastEarningsTick == 3, got %d", mc.LastEarningsTick)
	}
	if len(ctx.NewChronicle) == 0 || ctx.NewChronicle[0].Text.Key != "modern.chron.ipo_quarterly_earnings" {
		t.Fatalf("expected quarterly IPO earnings chronicle entry, got %+v", ctx.NewChronicle)
	}
	if ws.Ledger.Balance(actor.ID, "usd") != 5000 {
		t.Fatalf("expected $50.00 (5000) dividend payout for 100 shares, got %d", ws.Ledger.Balance(actor.ID, "usd"))
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation err: %v", err)
	}
}

func TestV0214CompanyIPOQuarterlyEarningsDriftBounded(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(777, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 100_000_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:gdp_growth":  0.06,
		"modern:stat:inflation":   0.02,
		"modern:stat:policy_rate": 0.04,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", NeutralRate: 0.03})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID

	const initPrice kernel.Amount = 10_000
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{
		IsCompanyListing:  true,
		IssuerBusinessID:  56,
		Ticker:            "DRF56",
		FounderID:         actor.ID,
		SectorID:          "tech",
		CountryID:         country.ID,
		Currency:          "usd",
		Price:             initPrice,
		PrevPrice:         initPrice,
		QuarterlyDividend: 50,
		Beta:              1.2,
		Volatility:        0.08,
		DividendYieldBase: 0.02,
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: mkt.ID, Kind: kernel.RelOwns,
		Meta: map[string]float64{"qty": 100, "qty_millis": 100_000}, CreatedAt: 0,
	})

	bus := kernel.NewEventBus()
	sys := markets.New(capPool.ID)
	sys.Subscribe(bus)
	for tick := kernel.Tick(1); tick <= 108; tick++ {
		ws.Clock.Tick = tick
		ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("markets tick %d: %v", tick, err)
		}
	}
	mc, _, _ := kernel.GetComponent[modern.MarketComponent](mkt, reg, modern.CompMarket)
	if mc.LastEarningsTick != 108 {
		t.Fatalf("expected LastEarningsTick == 108, got %d", mc.LastEarningsTick)
	}
	if mc.Price < initPrice/10 || mc.Price > initPrice*10 {
		t.Fatalf("IPO price drifted outside [0.1x, 10x] over 36 quarters: got %d (init %d)", mc.Price, initPrice)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation err: %v", err)
	}
}
