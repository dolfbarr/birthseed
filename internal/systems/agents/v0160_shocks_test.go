package agents_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/agents"
)

func TestAgentsSystemMacroShockRevenueMultipliers(t *testing.T) {
	t.Parallel()

	runFirm := func(iso3, sectorID, shockKind string) kernel.Amount {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(41, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)

		capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
		hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
		_ = ws.Ledger.Mint(0, capPool.ID, "usd", 100_000_000, "init")
		_ = ws.Ledger.Mint(0, hh.ID, "usd", 100_000_000, "init")

		country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
			"modern:stat:gdp_growth":   0.02,
			"modern:stat:unemployment": 0.05,
		}})
		_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: iso3, Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.25, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
		})
		city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
			CountryID: country.ID, MedianFormalWage: 500_000,
		})

		firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
		_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{
			CityID: city.ID, SectorID: sectorID, Currency: "usd", Headcount: 10, Productivity: 1.0,
		})
		_ = ws.Ledger.Mint(0, firm.ID, "usd", 10_000_000, "cash")

		if shockKind != "" {
			mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
			mr.ActiveShocks = []modern.ActiveMacroShock{{Kind: shockKind, Severity: 1.0, StartTick: 1, EndTick: 12}}
			_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)
		}

		sys := agents.New(capPool.ID, []string{sectorID})
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("agents tick: %v", err)
		}
		fc, _, _ := kernel.GetComponent[modern.FirmComponent](firm, reg, modern.CompFirm)
		return fc.MonthlyRevenue
	}

	engBase := runFirm("USA", "energy", "")
	engBoom := runFirm("USA", "energy", modern.ShockEnergy)
	engImport := runFirm("DEU", "energy", modern.ShockEnergy)
	if engBoom <= engBase {
		t.Fatalf("expected exporter energy firm revenue boost during energy shock: base=%d shock=%d", engBase, engBoom)
	}
	if engImport >= engBoom {
		t.Fatalf("expected exporter energy revenue (%d) > non-exporter (%d)", engBoom, engImport)
	}

	conBase := runFirm("USA", "consumer", "")
	conWar := runFirm("USA", "consumer", modern.ShockTradeWar)
	if conWar >= conBase {
		t.Fatalf("expected consumer revenue drop during trade war: base=%d war=%d", conBase, conWar)
	}

	finBase := runFirm("USA", "finance", "")
	finCrisis := runFirm("USA", "finance", modern.ShockCreditCrisis)
	if finCrisis >= finBase {
		t.Fatalf("expected finance revenue drop during credit crisis: base=%d crisis=%d", finBase, finCrisis)
	}

	defBase := runFirm("USA", "defense", "")
	defWar := runFirm("USA", "defense", modern.ShockTradeWar)
	if defWar <= defBase {
		t.Fatalf("expected defense revenue boost during trade war: base=%d war=%d", defBase, defWar)
	}
}
