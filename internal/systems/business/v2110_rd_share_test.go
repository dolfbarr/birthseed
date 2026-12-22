package business_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/business"
)

func TestV2110RDShareAddWiresIntoMarketShareAndSoftCapGovernanceDrag(t *testing.T) {
	t.Parallel()

	makeWorld := func(withRD bool) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID) {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(202611, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)
		hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
		capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
		ctry := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindCountry, Alive: true,
			BaseStats: map[kernel.StatID]float64{"modern:stat:gdp_growth": 0.025, "modern:stat:unemployment": 0.04},
		})
		_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.25, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
		})
		city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
			CountryID: ctry.ID, MedianFormalWage: 500_000, RentIndex: 1.0, SectorBonuses: map[string]float64{"tech": 0.15},
		})
		owner := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true,
			BaseStats: map[kernel.StatID]float64{"core:stat:education": 80, "core:stat:reputation": 50, "core:stat:stress": 15},
		})
		_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 34, ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID,
		})
		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, CreatedAt: 0})
		_ = ws.Ledger.Mint(0, biz.ID, "usd", 25_000_000, "seed")
		ws.Graph.Add(kernel.Relation{From: owner.ID, To: biz.ID, Kind: kernel.RelOwns})
		fc := modern.FirmComponent{
			CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 10,
			PlayerOwned: true, HasGM: true, Productivity: 1.3, MarketShare: 0.10,
		}
		if withRD {
			fc.RDPrograms = []modern.RDProgram{
				{ID: "rd1", Kind: modern.RDKindAdjacentSKU, StartTick: 0, TargetTicks: 12, ProgressTicks: 12, Completed: true},
				{ID: "rd2", Kind: modern.RDKindAdjacentSKU, StartTick: 0, TargetTicks: 12, ProgressTicks: 12, Completed: true},
				// Add 4 active concurrent R&D programs to exercise >3 DR branch as well.
				{ID: "rd3", Kind: modern.RDKindEfficiency, StartTick: 1, TargetTicks: 12, MonthlyBudget: 10_000},
				{ID: "rd4", Kind: modern.RDKindEfficiency, StartTick: 1, TargetTicks: 12, MonthlyBudget: 10_000},
				{ID: "rd5", Kind: modern.RDKindEfficiency, StartTick: 1, TargetTicks: 12, MonthlyBudget: 10_000},
				{ID: "rd6", Kind: modern.RDKindEfficiency, StartTick: 1, TargetTicks: 12, MonthlyBudget: 10_000},
			}
			// Add 3 cofounders + 6 owned firms to exercise organic governance drag branches.
			for i := 0; i < 3; i++ {
				cof := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
				fc.CapTable = append(fc.CapTable, modern.EquityHolder{HolderID: cof.ID, Role: "cofounder", EquityBps: 1000})
			}
			for i := 0; i < 6; i++ {
				extra := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
				ws.Graph.Add(kernel.Relation{From: owner.ID, To: extra.ID, Kind: kernel.RelOwns})
			}
		}
		_ = kernel.SetComponent(biz, reg, modern.CompFirm, fc)
		sys := business.New(capPool.ID)
		bus := kernel.NewEventBus()
		for tick := kernel.Tick(1); tick <= 6; tick++ {
			ws.Clock.Tick = tick
			ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
			if err := sys.Tick(ctx); err != nil {
				t.Fatalf("business tick %d: %v", tick, err)
			}
		}
		return ws, reg, biz.ID
	}

	wsBase, regBase, bizBase := makeWorld(false)
	wsRD, regRD, bizRD := makeWorld(true)
	fcBase, _, _ := kernel.GetComponent[modern.FirmComponent](wsBase.Entities.Get(bizBase), regBase, modern.CompFirm)
	fcRD, _, _ := kernel.GetComponent[modern.FirmComponent](wsRD.Entities.Get(bizRD), regRD, modern.CompFirm)
	if fcRD.MarketShare <= fcBase.MarketShare+0.01 {
		t.Fatalf("expected completed AdjacentSKU R&D (rdShareAdd) to grow MarketShare: base=%.4f rd=%.4f", fcBase.MarketShare, fcRD.MarketShare)
	}
	if fcRD.BoardPressure <= 0 {
		t.Fatalf("expected >2 cofounders & >5 firms organic board pressure drag > 0, got %.2f", fcRD.BoardPressure)
	}
}
