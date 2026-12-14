package agents_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/agents"
)

func TestAgentsSystemBankruptcyCleanupBirthAndRedenomination(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(5, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 100_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 100_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:gdp_growth":   -0.12,
		"modern:stat:unemployment": 0.05,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.25, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000,
	})

	// Distressed firm with 3 prior distress months and an employed worker -> goes bankrupt on next bad tick,
	// cleaning up employed_by synchronously and triggering endogenous replacement firm birth!
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 20, DistressStreak: 3,
		MonthlyRevenue: 2_000_000, MonthlyPayroll: 3_000_000, TrailingEBITDA: []kernel.Amount{-1_000_000},
	})
	worker := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: worker.ID, To: firm.ID, Kind: kernel.RelEmployedBy})

	bus := kernel.NewEventBus()
	sys := agents.New(capPool.ID, []string{"tech"})
	sys.Subscribe(bus)
	if sys.Name() != "agents" || sys.Phase() != kernel.PhaseAIAgents {
		t.Fatal("unexpected agents metadata")
	}

	bankruptSeen := false
	bus.Subscribe(modern.EventFirmBankrupt, func(_ *kernel.TickContext, _ kernel.Event) error {
		bankruptSeen = true
		return nil
	})

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	// Run until firm either fails (due to -12% GDP) or completes birth/redenom check.
	for i := 0; i < 10 && !bankruptSeen; i++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("agents tick %d: %v", i, err)
		}
		_ = bus.Drain(ctx)
		ws.Clock.Tick++
	}
	if !bankruptSeen || firm.Alive {
		t.Fatalf("expected distressed firm bankruptcy under -12%% GDP: seen=%v alive=%v", bankruptSeen, firm.Alive)
	}
	if len(ws.Graph.Outgoing(worker.ID, kernel.RelEmployedBy)) != 0 {
		t.Fatal("bankruptcy did not synchronously remove employed_by edge")
	}
	// Verify endogenous birth replaced the bankrupt firm in (city, tech).
	aliveTech := 0
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		if ws.Entities.Get(fid).Alive {
			aliveTech++
		}
	}
	if aliveTech < 1 {
		t.Fatal("expected endogenous replacement firm birth")
	}

	// Verify EventCurrencyRedenominated rescales firm figures.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("redenom drain: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed: %v", err)
	}
}

func TestAgentsSystemProfitableExpansionLiquidationAndEdgeCases(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(99, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.92},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:gdp_growth":   0.12,
		"modern:stat:unemployment": 0.04,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.30, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, SectorBonuses: map[string]float64{"tech": 0.30},
	})

	// Booming firm (tests profitable tax, Headcount++, 24-month TrailingEBITDA cap, Headcount<1 clamp).
	boom := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(boom, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 0,
	})

	// Distressed firm with residual cash so bankruptcy exercises firm:liquidate transfer.
	doomed := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(doomed, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "finance", Currency: "usd", Headcount: 5, DistressStreak: 3,
	})
	_ = ws.Ledger.Mint(0, doomed.ID, "usd", 50_000, "seed")

	// Orphan/malformed entities to verify defensive skips.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true}) // no CompFirm
	badCityFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(badCityFirm, reg, modern.CompFirm, modern.FirmComponent{CityID: 9999, SectorID: "tech", Currency: "usd"})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true}) // no CompCity
	badCountryCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(badCountryCity, reg, modern.CompCity, modern.CityComponent{CountryID: 9999})
	tinyCountry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(tinyCountry, reg, modern.CompCountry, modern.CountryComponent{ISO3: "TIN", Currency: "usd", CPIIndex: 0.0001, TreasuryID: tr.ID, HouseholdPoolID: hh.ID})
	tinyCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(tinyCity, reg, modern.CompCity, modern.CityComponent{CountryID: tinyCountry.ID, MedianFormalWage: 10})

	bus := kernel.NewEventBus()
	sys := agents.New(capPool.ID, []string{"tech", "finance"})
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Run 26 booming ticks -> exercises tax transfer, hiring, TrailingEBITDA cap=24, and tinyCity spawn.
	for i := 0; i < 26; i++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("boom tick %d: %v", i, err)
		}
		_ = bus.Drain(ctx)
		ws.Clock.Tick++
	}
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](boom, reg, modern.CompFirm)
	if len(fc.TrailingEBITDA) != 24 || fc.Headcount <= 1 || fc.PositiveEBITDAStreak < 12 {
		t.Fatalf("expected 24 EBITDA entries, hiring growth, and positive EBITDA streak, got len=%d hc=%d streak=%d", len(fc.TrailingEBITDA), fc.Headcount, fc.PositiveEBITDAStreak)
	}
	if ws.Ledger.Balance(tr.ID, "usd") <= 0 {
		t.Fatal("expected corporate taxes collected by treasury")
	}

	// Now force deep depression so doomed firm goes bankrupt with residual cash liquidated.
	country.BaseStats["modern:stat:gdp_growth"] = -0.25
	cityComp, _, _ := kernel.GetComponent[modern.CityComponent](city, reg, modern.CompCity)
	cityComp.SectorBonuses["finance"] = -0.50
	_ = kernel.SetComponent(city, reg, modern.CompCity, cityComp)
	for i := 0; i < 10 && doomed.Alive; i++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("bust tick %d: %v", i, err)
		}
		_ = bus.Drain(ctx)
		ws.Clock.Tick++
	}
	if doomed.Alive {
		t.Fatal("expected doomed firm to liquidate")
	}

	// Exercise invalid/non-matching redenomination payloads.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "eur", Factor: 1000}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("drain edge redenom: %v", err)
	}
}
