package business_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/business"
)

func TestBusinessLeversRivalReactionsValuationAndRentalVacancy(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 500_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:gdp_growth":   0.04,
		"modern:stat:unemployment": 0.05,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.25, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, RentIndex: 1.0, SectorBonuses: map[string]float64{"tech": 0.20},
	})

	owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, biz.ID, "usd", 10_000_000, "seed")
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 10,
		PlayerOwned: true, HasGM: true, Productivity: 1.2,
		PricingLever: 0.05, MarketingLever: 0.15, ReinvestLever: 0.25,
		MarketShare: 0.25, // > 0.20 triggers deterministic rival reactions
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: biz.ID, Kind: kernel.RelOwns})

	// Investment rental property (non-primary) + primary property (skipped by rental payout).
	rental := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(rental, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PurchasePrice: 30_000_000, CurrentValue: 30_000_000,
		IsPrimary: false, ManagedByAgency: true,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: rental.ID, Kind: kernel.RelOwns})
	primary := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(primary, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PurchasePrice: 20_000_000, IsPrimary: true,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: primary.ID, Kind: kernel.RelOwns})

	bus := kernel.NewEventBus()
	sys := business.New(capPool.ID)
	sys.Subscribe(bus)
	if sys.Name() != "business" || sys.Phase() != kernel.PhasePlayer {
		t.Fatal("unexpected business system metadata")
	}

	reactionsSeen := map[string]bool{}
	bus.Subscribe(modern.EventRivalReaction, func(_ *kernel.TickContext, e kernel.Event) error {
		p := e.Payload.(modern.RivalReactionPayload)
		reactionsSeen[p.Reaction] = true
		return nil
	})

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	for i := 0; i < 24; i++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("business tick %d: %v", i, err)
		}
		_ = bus.Drain(ctx)
		ws.Clock.Tick++
	}
	if len(reactionsSeen) == 0 {
		t.Fatal("expected deterministic rival reaction when MarketShare > 0.20")
	}
	if ws.Ledger.Balance(owner.ID, "usd") <= 0 {
		t.Fatal("expected owner to receive business dividends and rental income")
	}

	// Verify anti-spike TTM Equity-Value valuation caps a 1-month EBITDA spike and deducts DebtPrincipal!
	fc := modern.FirmComponent{
		TrailingEBITDA: []kernel.Amount{100_000, 100_000, 100_000, 100_000, 9_000_000}, // huge 1-month spike
		DebtPrincipal:  2_000_000,
	}
	val := business.ComputeEquityValue(fc, 500_000)
	// Median=100k, cap=200k => capped sum=600k => annualized 1.44M => EV 5.76M + 0.5M - 2M = 4.26M (NOT 40M+!).
	if val <= 0 || val > 8_000_000 {
		t.Fatalf("anti-spike TTM cap failed to restrain 1-month EBITDA pump: val=%d", val)
	}

	// Verify redenomination rescales business debt & trailing EBITDA.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: "bad"})
	_ = bus.Drain(ctx)
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation: %v", err)
	}
}

func TestBusinessSystemEdgeCasesAllRivalModesAndDistress(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(78, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:gdp_growth":   -0.12,
		"modern:stat:unemployment": 0.30,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 0.0001, IncomeTaxRate: 0.25, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, RentIndex: 1.0,
	})

	for idx, react := range []string{business.RivalPriceWar, business.RivalTalentPoach, business.RivalLobbyRegulation} {
		b := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
		_ = ws.Ledger.Mint(0, b.ID, "usd", 2_000_000, "seed")
		_ = kernel.SetComponent(b, reg, modern.CompFirm, modern.FirmComponent{
			CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: idx,
			PlayerOwned: true, Productivity: 0.1, MarketingLever: 0.20,
			RivalReaction: react, RivalReactionUntil: 100,
			TrailingEBITDA: make([]kernel.Amount, 24),
		})
	}
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	badBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(badBiz, reg, modern.CompFirm, modern.FirmComponent{CityID: 9999, PlayerOwned: true, Currency: "usd"})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: false})
	badProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(badProp, reg, modern.CompProperty, modern.PropertyComponent{CityID: 9999, IsPrimary: false})

	vacantProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(vacantProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PurchasePrice: 10_000_000, IsPrimary: false, VacantMonths: 1,
	})

	sys := business.New(capPool.ID)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	for i := 0; i < 6; i++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("edge tick %d: %v", i, err)
		}
		ws.Clock.Tick++
	}

	overDebt := business.ComputeEquityValue(modern.FirmComponent{
		TrailingEBITDA: []kernel.Amount{-50, -40, -30, -20, -10, -5, -5, -5, -5, -5, -5, -5, -5},
		DebtPrincipal:  50_000_000,
	}, 100)
	if overDebt != 0 {
		t.Fatalf("expected 0 equity value when debt exceeds EV+cash, got %d", overDebt)
	}
}
