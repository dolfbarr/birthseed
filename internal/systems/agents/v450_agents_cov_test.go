package agents

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func setupV450AgentsWorld(seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, *kernel.EventBus, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	ws.RedenomFactor["usd"] = 1.0

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 1_000_000_000, "init")
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 1_000_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			statGDPGrowth:    0.02,
			statUnemployment: 0.05,
		},
	})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:            "USA",
		Currency:        "usd",
		CPIIndex:        1.0,
		IncomeTaxRate:   0.25,
		HouseholdPoolID: hh.ID,
		TreasuryID:      treasury.ID,
	})

	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID:        country.ID,
		MedianFormalWage: 500_000,
		SectorBonuses:    map[string]float64{"tech": 0.15},
	})

	return ws, reg, kernel.NewEventBus(), hh.ID, capPool.ID, treasury.ID, country.ID, city.ID
}

func TestV450AgentsMalformedEntitiesAndHeadcountFloor(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, capPoolID, _, _, cityID := setupV450AgentsWorld(4501)
	sys := New(capPoolID, []string{"tech"})
	sys.Subscribe(bus)

	// Dead firm, firm without component, firm pointing to missing city, firm pointing to city without component,
	// firm pointing to city with missing country, firm pointing to city with country lacking CompCountry.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})

	fMissingCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(fMissingCity, reg, modern.CompFirm, modern.FirmComponent{CityID: 99999, SectorID: "tech", Currency: "usd", Headcount: 5})

	cityNoComp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	fCityNoComp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(fCityNoComp, reg, modern.CompFirm, modern.FirmComponent{CityID: cityNoComp.ID, SectorID: "tech", Currency: "usd", Headcount: 5})

	cityBadCountry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityBadCountry, reg, modern.CompCity, modern.CityComponent{CountryID: 88888, MedianFormalWage: 400_000})
	fBadCountry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(fBadCountry, reg, modern.CompFirm, modern.FirmComponent{CityID: cityBadCountry.ID, SectorID: "tech", Currency: "usd", Headcount: 5})

	countryNoComp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cityNoCountryComp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityNoCountryComp, reg, modern.CompCity, modern.CityComponent{CountryID: countryNoComp.ID, MedianFormalWage: 400_000})
	fNoCountryComp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(fNoCountryComp, reg, modern.CompFirm, modern.FirmComponent{CityID: cityNoCountryComp.ID, SectorID: "tech", Currency: "usd", Headcount: 5})

	// Dead city should also be skipped during replacement birth.
	deadCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: false})
	_ = kernel.SetComponent(deadCity, reg, modern.CompCity, modern.CityComponent{CountryID: countryNoComp.ID, MedianFormalWage: 400_000})

	// Valid firm with Headcount=0 and 24 existing TrailingEBITDA entries to exercise floor and sliding window.
	validFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	trail := make([]kernel.Amount, 24)
	for i := range trail {
		trail[i] = kernel.Amount(i + 1)
	}
	_ = kernel.SetComponent(validFirm, reg, modern.CompFirm, modern.FirmComponent{
		CityID:         cityID,
		SectorID:       "tech",
		Currency:       "usd",
		Headcount:      0,
		TrailingEBITDA: trail,
	})

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick failed: %v", err)
	}

	gotFC, ok, err := kernel.GetComponent[modern.FirmComponent](validFirm, reg, modern.CompFirm)
	if err != nil || !ok {
		t.Fatalf("expected validFirm component: ok=%v err=%v", ok, err)
	}
	if gotFC.Headcount < 1 {
		t.Fatalf("expected Headcount floored to >=1, got %d", gotFC.Headcount)
	}
	if len(gotFC.TrailingEBITDA) != 24 {
		t.Fatalf("expected 24-element sliding TrailingEBITDA window, got %d", len(gotFC.TrailingEBITDA))
	}
	if gotFC.TrailingEBITDA[0] != 2 {
		t.Fatalf("expected oldest TrailingEBITDA entry shifted to 2, got %d", gotFC.TrailingEBITDA[0])
	}
	if gotFC.MonthlyPayroll <= 0 || gotFC.MonthlyRevenue <= 0 {
		t.Fatalf("expected positive payroll/revenue, got payroll=%d rev=%d", gotFC.MonthlyPayroll, gotFC.MonthlyRevenue)
	}
}

func TestV450AgentsBankruptcyLiquidatesResidualCashAndCleansEmployment(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, capPoolID, _, countryID, cityID := setupV450AgentsWorld(4502)
	sys := New(capPoolID, []string{"consumer"})
	sys.Subscribe(bus)

	// Force severe negative GDP so revenue < payroll and firm enters final bankruptcy tick.
	countryEnt := ws.Entities.Get(countryID)
	countryEnt.BaseStats[statGDPGrowth] = -0.35

	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	// Seed residual cash smaller than payroll shortfall so avail < payroll triggers distress=6,
	// OR seed enough cash after partial payout? Wait: avail < payroll pays out avail leaving 0.
	// To leave residual cash at bankruptcy, ensure ebitda < 0 while avail > payroll!
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 50_000_000, "seed_reserve")
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{
		CityID:         cityID,
		SectorID:       "consumer",
		Currency:       "usd",
		Headcount:      5,
		DistressStreak: 5,
	})

	worker := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: worker.ID, To: firm.ID, Kind: kernel.RelEmployedBy})

	var bankruptEvents []modern.FirmBankruptPayload
	bus.Subscribe(modern.EventFirmBankrupt, func(_ *kernel.TickContext, ev kernel.Event) error {
		if p, ok := ev.Payload.(modern.FirmBankruptPayload); ok {
			bankruptEvents = append(bankruptEvents, p)
		}
		return nil
	})

	capBefore := ws.Ledger.Balance(capPoolID, "usd")
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick failed: %v", err)
	}
	_ = bus.Drain(ctx)

	if firm.Alive {
		t.Fatalf("expected distressed firm to go bankrupt on 6th distress month")
	}
	if rem := ws.Ledger.Balance(firm.ID, "usd"); rem != 0 {
		t.Fatalf("expected bankrupt firm residual cash liquidated to 0, got %d", rem)
	}
	if len(ws.Graph.Incoming(firm.ID, kernel.RelEmployedBy)) != 0 {
		t.Fatalf("expected RelEmployedBy edges synchronously removed on bankruptcy")
	}
	if len(bankruptEvents) != 1 || bankruptEvents[0].FirmID != firm.ID || bankruptEvents[0].SectorID != "consumer" {
		t.Fatalf("expected EventFirmBankrupt for firm %d, got %+v", firm.ID, bankruptEvents)
	}
	// Residual cash (~49M) transferred to capPool, minus 15M birth seed for replacement firm -> net positive gain.
	capAfter := ws.Ledger.Balance(capPoolID, "usd")
	if capAfter <= capBefore {
		t.Fatalf("expected capPool to receive net residual liquidation (> birth seed): before=%d after=%d", capBefore, capAfter)
	}
	// Verify replacement firm spawned in (cityID, consumer).
	var aliveConsumer int
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fe := ws.Entities.Get(fid)
		if fe == nil || !fe.Alive {
			continue
		}
		fc, ok, _ := kernel.GetComponent[modern.FirmComponent](fe, reg, modern.CompFirm)
		if ok && fc.CityID == cityID && fc.SectorID == "consumer" {
			aliveConsumer++
		}
	}
	if aliveConsumer != 1 {
		t.Fatalf("expected 1 replacement consumer firm spawned, got %d", aliveConsumer)
	}
}

func TestV450AgentsPartialPayrollAndRedenominationGuards(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, capPoolID, _, countryID, cityID := setupV450AgentsWorld(4503)
	sys := New(capPoolID, []string{"consumer"})
	sys.Subscribe(bus)

	// Negative GDP and zero starting cash -> avail == revenue < payroll -> payOut = avail.
	ws.Entities.Get(countryID).BaseStats[statGDPGrowth] = -0.35
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{
		CityID:         cityID,
		SectorID:       "consumer",
		Currency:       "usd",
		Headcount:      6,
		DistressStreak: 1,
	})

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick failed: %v", err)
	}
	fc, ok, _ := kernel.GetComponent[modern.FirmComponent](firm, reg, modern.CompFirm)
	if !ok {
		t.Fatal("missing firm component")
	}
	if fc.DistressStreak != 2 || fc.Headcount != 5 {
		t.Fatalf("expected DistressStreak=2 and layoff Headcount=5, got streak=%d hc=%d", fc.DistressStreak, fc.Headcount)
	}
	if ws.Ledger.Balance(firm.ID, "usd") != 0 {
		t.Fatalf("expected full available balance paid toward payroll, got %d", ws.Ledger.Balance(firm.ID, "usd"))
	}

	// Non-matching redenomination payload and factor <= 1 must be ignored; valid factor scales revenue/payroll/EBITDA.
	if err := sys.onRedenominate(ctx, kernel.Event{Payload: "wrong"}); err != nil {
		t.Fatalf("unexpected error on wrong payload: %v", err)
	}
	if err := sys.onRedenominate(ctx, kernel.Event{Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1}}); err != nil {
		t.Fatalf("unexpected error on factor=1: %v", err)
	}
	revBefore := fc.MonthlyRevenue
	payBefore := fc.MonthlyPayroll
	if err := sys.onRedenominate(ctx, kernel.Event{Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10}}); err != nil {
		t.Fatalf("unexpected error on factor=10: %v", err)
	}
	fcAfter, _, _ := kernel.GetComponent[modern.FirmComponent](firm, reg, modern.CompFirm)
	if fcAfter.MonthlyRevenue != revBefore/10 || fcAfter.MonthlyPayroll != payBefore/10 {
		t.Fatalf("expected 10x redenom scaling: rev %d->%d pay %d->%d", revBefore, fcAfter.MonthlyRevenue, payBefore, fcAfter.MonthlyPayroll)
	}
}

func TestV450AgentsOverflowAndTransferErrorPaths(t *testing.T) {
	t.Parallel()
	// 1. Overflow in payroll and revenue MulDiv falls back safely; transfer credit overflow returns error.
	ws, reg, bus, _, capPoolID, _, countryID, cityID := setupV450AgentsWorld(4504)
	sys := New(capPoolID, []string{"tech"})
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	_ = kernel.SetComponent(ws.Entities.Get(cityID), reg, modern.CompCity, modern.CityComponent{
		CountryID:        countryID,
		MedianFormalWage: math.MaxInt64 / 4,
	})
	overflowFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	hhID := ws.Entities.ByKind(kernel.KindPool)[0]
	if err := ws.Ledger.Transfer(0, hhID, overflowFirm.ID, "usd", math.MaxInt64-10, "near_max", true); err != nil {
		t.Fatalf("setup near_max transfer failed: %v", err)
	}
	_ = kernel.SetComponent(overflowFirm, reg, modern.CompFirm, modern.FirmComponent{
		CityID:    cityID,
		SectorID:  "tech",
		Currency:  "usd",
		Headcount: 10,
	})
	if err := sys.Tick(ctx); err == nil {
		t.Fatalf("expected Tick to return error on ledger credit overflow transfer")
	}

	// 2. Also exercise payroll & tax transfer error propagation and spawnReplacementFirm debit overflow.
	ws2, reg2, bus2, _, capPool2, _, country2, _ := setupV450AgentsWorld(4505)
	drainSink1 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	drainSink2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	drainSink3 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	if err := ws2.Ledger.Transfer(0, capPool2, drainSink1.ID, "usd", math.MaxInt64/2, "drain1", true); err != nil {
		t.Fatalf("drain1 failed: %v", err)
	}
	if err := ws2.Ledger.Transfer(0, capPool2, drainSink2.ID, "usd", math.MaxInt64/2, "drain2", true); err != nil {
		t.Fatalf("drain2 failed: %v", err)
	}
	if err := ws2.Ledger.Transfer(0, capPool2, drainSink3.ID, "usd", 1_000_000_000, "drain3", true); err != nil {
		t.Fatalf("drain3 failed: %v", err)
	}
	_ = kernel.SetComponent(ws2.Entities.Get(country2), reg2, modern.CompCountry, modern.CountryComponent{
		ISO3:            "USA",
		Currency:        "usd",
		CPIIndex:        1.0,
		HouseholdPoolID: capPool2,
	})
	sys2 := New(capPool2, []string{"tech"})
	ctx2 := &kernel.TickContext{State: ws2, Bus: bus2, Components: reg2}
	if err := sys2.Tick(ctx2); err == nil {
		t.Fatalf("expected Tick to propagate spawnReplacementFirm debit overflow error")
	}

	// 3. Exercise firm:payroll credit overflow on HouseholdPoolID and firm:tax credit overflow on TreasuryID.
	ws3, reg3, bus3, hh3, capPool3, treas3, _, city3 := setupV450AgentsWorld(4506)
	sys3 := New(capPool3, []string{"tech"})
	ctx3 := &kernel.TickContext{State: ws3, Bus: bus3, Components: reg3}
	fTax := ws3.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(fTax, reg3, modern.CompFirm, modern.FirmComponent{
		CityID: city3, SectorID: "tech", Currency: "usd", Headcount: 5,
	})
	// Push treasury near MaxInt64 so firm:tax transfer overflows SafeAdd.
	_ = ws3.Ledger.Transfer(0, capPool3, treas3, "usd", math.MaxInt64-10, "treas_max", true)
	if err := sys3.Tick(ctx3); err == nil {
		t.Fatalf("expected Tick to return error on treasury tax credit overflow")
	}
	// Reset treasury and push hh3 near MaxInt64 after revenue debit -> payroll credit overflows.
	_ = ws3.Ledger.Transfer(0, treas3, capPool3, "usd", math.MaxInt64-10, "treas_reset", true)
	_ = ws3.Ledger.Transfer(0, capPool3, hh3, "usd", math.MaxInt64-1_000_000_005, "hh_max", true)
	// Make firm lose money slightly? No, if revenue < payroll, hh3 increases by (payroll - revenue) > 0? Wait:
	// revenue debits hh3, then payroll credits hh3. If firm has reserve cash and revenue < payroll, hh3 net increases and overflows!
	ws3.Entities.Get(ws3.Entities.ByKind(kernel.KindCountry)[0]).BaseStats[statGDPGrowth] = -0.35
	_ = ws3.Ledger.Mint(0, fTax.ID, "usd", 50_000_000, "reserve")
	_ = ws3.Ledger.Transfer(0, capPool3, hh3, "usd", math.MaxInt64-ws3.Ledger.Balance(hh3, "usd")-1, "hh_exact_max", true)
	if err := sys3.Tick(ctx3); err == nil {
		t.Fatalf("expected Tick to return error on payroll credit overflow")
	}
}
