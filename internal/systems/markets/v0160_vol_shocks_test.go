package markets_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/markets"
)

func TestMarketsSystemTwoFactorVolShocksDividendsAndHousingCycles(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(29, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 50_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:gdp_growth":  0.02,
		"modern:stat:inflation":   0.02,
		"modern:stat:policy_rate": 0.03,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", NeutralRate: 0.03, PrevPolicyRate: 0.03,
	})

	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, PropertyIndex: 1.0, RentIndex: 1.0,
	})

	mktEnergy := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mktEnergy, reg, modern.CompMarket, modern.MarketComponent{
		SectorID: "energy", CountryID: country.ID, Currency: "usd", Price: 100_000, QuarterlyDividend: 2_000,
		Beta: 0.8, Volatility: 0.04, DividendYieldBase: 0.04,
	})
	mktFin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mktFin, reg, modern.CompMarket, modern.MarketComponent{
		SectorID: "finance", CountryID: country.ID, Currency: "usd", Price: 100_000, QuarterlyDividend: 2_000,
		Beta: 1.1, Volatility: 0.032, DividendYieldBase: 0.032,
	})
	mktDef := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mktDef, reg, modern.CompMarket, modern.MarketComponent{
		SectorID: "defense", CountryID: country.ID, Currency: "usd", Price: 100_000, QuarterlyDividend: 2_000,
		Beta: 0.6,
	})
	mktCon := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mktCon, reg, modern.CompMarket, modern.MarketComponent{
		SectorID: "consumer", CountryID: country.ID, Currency: "usd", Price: 100_000, QuarterlyDividend: 2_000,
		Beta: 0.7,
	})

	mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
	mr.ActiveShocks = []modern.ActiveMacroShock{
		{Kind: modern.ShockEnergy, Severity: 1.0, StartTick: 1, EndTick: 30},
		{Kind: modern.ShockCreditCrisis, Severity: 1.0, StartTick: 1, EndTick: 30},
		{Kind: modern.ShockTradeWar, Severity: 1.0, StartTick: 1, EndTick: 30},
		{Kind: modern.ShockHousingBoom, Severity: 1.0, StartTick: 1, EndTick: 10, AffectedCountries: []kernel.EntityID{country.ID}},
	}
	_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)

	bus := kernel.NewEventBus()
	sys := markets.New(capPool.ID)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Annual tick=12 during credit_crisis triggers -40% dividend cut + housing boom appreciation.
	ws.Clock.Tick = 12
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("boom tick: %v", err)
	}
	cityAfterBoom, _, _ := kernel.GetComponent[modern.CityComponent](city, reg, modern.CompCity)
	if cityAfterBoom.PropertyIndex <= 1.0 {
		t.Fatalf("expected PropertyIndex appreciation during housing boom, got %.4f", cityAfterBoom.PropertyIndex)
	}
	finAfter, _, _ := kernel.GetComponent[modern.MarketComponent](mktFin, reg, modern.CompMarket)
	// Expected annual div on Finance (3.2%/4 * 0.60 * Price ~ 480 << 2000).
	if finAfter.QuarterlyDividend >= 1_000 {
		t.Fatalf("expected 40%% crisis dividend cut, got %d", finAfter.QuarterlyDividend)
	}

	// Flip housing boom -> housing bust and confirm PropertyIndex correction.
	mr.ActiveShocks[3] = modern.ActiveMacroShock{Kind: modern.ShockHousingBust, Severity: 1.0, StartTick: 12, EndTick: 30, AffectedCountries: []kernel.EntityID{country.ID}}
	_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)
	ws.Clock.Tick = 13
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("bust tick: %v", err)
	}
	cityAfterBust, _, _ := kernel.GetComponent[modern.CityComponent](city, reg, modern.CompCity)
	if cityAfterBust.PropertyIndex >= cityAfterBoom.PropertyIndex {
		t.Fatalf("expected PropertyIndex decline during housing bust: boom=%.4f bust=%.4f", cityAfterBoom.PropertyIndex, cityAfterBust.PropertyIndex)
	}
}
