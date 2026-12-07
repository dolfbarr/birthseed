package business_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/business"
)

func TestBusinessSystemMacroShockRevenueMultipliers(t *testing.T) {
	t.Parallel()

	runBiz := func(iso3, sectorID, shockKind string) kernel.Amount {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(71, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)

		capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
		hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
		_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
		_ = ws.Ledger.Mint(0, capPool.ID, "usd", 500_000_000, "init")

		country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
			"modern:stat:gdp_growth":   0.03,
			"modern:stat:unemployment": 0.05,
		}})
		_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: iso3, Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.25, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
		})
		city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
			CountryID: country.ID, MedianFormalWage: 500_000, RentIndex: 1.0,
		})

		owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
		_ = ws.Ledger.Mint(0, biz.ID, "usd", 10_000_000, "seed")
		_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{
			CityID: city.ID, SectorID: sectorID, Currency: "usd", Headcount: 10,
			PlayerOwned: true, HasGM: true, Productivity: 1.0,
		})
		ws.Graph.Add(kernel.Relation{From: owner.ID, To: biz.ID, Kind: kernel.RelOwns})

		if shockKind != "" {
			mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
			mr.ActiveShocks = []modern.ActiveMacroShock{{Kind: shockKind, Severity: 1.0, StartTick: 1, EndTick: 12}}
			_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)
		}

		sys := business.New(capPool.ID)
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("business tick: %v", err)
		}
		fc, _, _ := kernel.GetComponent[modern.FirmComponent](biz, reg, modern.CompFirm)
		return fc.MonthlyRevenue
	}

	if rBase, rExp := runBiz("USA", "energy", ""), runBiz("USA", "energy", modern.ShockEnergy); rExp <= rBase {
		t.Fatalf("expected exporter energy business revenue boost: base=%d exp=%d", rBase, rExp)
	}
	if rBase, rCredit := runBiz("USA", "finance", ""), runBiz("USA", "finance", modern.ShockCreditCrisis); rCredit >= rBase {
		t.Fatalf("expected finance business credit crisis contraction: base=%d crisis=%d", rBase, rCredit)
	}
	if rBase, rWar := runBiz("USA", "consumer", ""), runBiz("USA", "consumer", modern.ShockTradeWar); rWar >= rBase {
		t.Fatalf("expected consumer trade war squeeze: base=%d war=%d", rBase, rWar)
	}
}
