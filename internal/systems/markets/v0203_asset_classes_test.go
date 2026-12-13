package markets_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/markets"
)

func TestV0203GlobalAssetClassesZeroDivsAndFractionalDividends(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(2031, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true, DefID: "modern:pool:capital_markets"})
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 50_000_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:gdp_growth":  0.03,
		"modern:stat:inflation":   0.04,
		"modern:stat:policy_rate": 0.04,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", NeutralRate: 0.03})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID

	// 1. Add Global Index ETF (CountryID=0, paying dividends), Gold, Commodities, Crypto (all 0 dividends).
	etf := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, DefID: "modern:market:global:etf_world", Alive: true})
	_ = kernel.SetComponent(etf, reg, modern.CompMarket, modern.MarketComponent{
		SectorID: "etf_world", AssetClass: modern.AssetClassIndexETF, Currency: "usd",
		Price: 100_000, PrevPrice: 100_000, QuarterlyDividend: 500, Beta: 1.0, Volatility: 0.025, DividendYieldBase: 0.02,
	})
	// Actor holds fractional 0.500 share (qty=0, qty_millis=500): must still receive half dividend!
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: etf.ID, Kind: kernel.RelOwns,
		Meta: map[string]float64{"qty": 0, "qty_millis": 500}, CreatedAt: 0,
	})

	nonDivClasses := []struct {
		def string
		sec string
		ac  string
	}{
		{"modern:market:global:gold", "gold", modern.AssetClassGold},
		{"modern:market:global:commodities", "commodities", modern.AssetClassCommodity},
		{"modern:market:global:crypto_majors", "crypto_majors", modern.AssetClassCrypto},
	}
	nonDivIDs := make([]kernel.EntityID, 0, len(nonDivClasses))
	for _, nd := range nonDivClasses {
		ent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, DefID: nd.def, Alive: true})
		_ = kernel.SetComponent(ent, reg, modern.CompMarket, modern.MarketComponent{
			SectorID: nd.sec, AssetClass: nd.ac, Currency: "usd",
			Price: 100_000, PrevPrice: 100_000, QuarterlyDividend: 200, Beta: 0.5, Volatility: 0.05, DividendYieldBase: 0.03,
		})
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: ent.ID, Kind: kernel.RelOwns,
			Meta: map[string]float64{"qty": 10, "qty_millis": 10_000}, CreatedAt: 0,
		})
		nonDivIDs = append(nonDivIDs, ent.ID)
	}

	bus := kernel.NewEventBus()
	sys := markets.New(capPool.ID)
	sys.Subscribe(bus)

	// Step at quarter boundary (tick=3) and verify fractional dividend paid cleanly ONLY by ETF.
	ws.Clock.Tick = 3
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("markets Tick(3): %v", err)
	}
	actorCash := ws.Ledger.Balance(actor.ID, "usd")
	if actorCash != 250 {
		t.Fatalf("expected fractional 0.500 ETF dividend = 250 cents (and 0 from gold/commodities/crypto), got %d", actorCash)
	}
	for _, mid := range nonDivIDs {
		mc, _, _ := kernel.GetComponent[modern.MarketComponent](ws.Entities.Get(mid), reg, modern.CompMarket)
		if mc.QuarterlyDividend != 0 {
			t.Fatalf("expected non-dividend class %q QuarterlyDividend == 0 after quarter tick, got %d", mc.AssetClass, mc.QuarterlyDividend)
		}
	}

	// Step year boundary (tick=12): non-dividend markets must NOT re-anchor a positive dividend!
	ws.Clock.Tick = 12
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("markets Tick(12): %v", err)
	}
	for _, mid := range nonDivIDs {
		mc, _, _ := kernel.GetComponent[modern.MarketComponent](ws.Entities.Get(mid), reg, modern.CompMarket)
		if mc.QuarterlyDividend != 0 {
			t.Fatalf("expected %q QuarterlyDividend == 0 at year re-anchor, got %d", mc.AssetClass, mc.QuarterlyDividend)
		}
	}
	etfMC, _, _ := kernel.GetComponent[modern.MarketComponent](etf, reg, modern.CompMarket)
	if etfMC.QuarterlyDividend <= 0 {
		t.Fatalf("expected ETF to maintain positive QuarterlyDividend, got %d", etfMC.QuarterlyDividend)
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}
