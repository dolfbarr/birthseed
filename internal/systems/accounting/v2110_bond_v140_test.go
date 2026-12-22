package accounting_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/accounting"
)

func TestV2110SettleSovereignBondsUsesV140YieldParity(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(202611, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 500_000_000, "init")
	ctry := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindCountry, Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:policy_rate": 0.06,
			"modern:stat:stability":   58.0,
			"modern:stat:inflation":   0.10,
		},
	})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "ARG", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
		DebtToGDP: 1.05, ForeignDebtShare: 0.65, FiscalDeficitPct: 0.06,
	})
	sanctioner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	ws.Graph.Add(kernel.Relation{From: sanctioner.ID, To: ctry.ID, Kind: kernel.RelSanctions, Strength: 1.0})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: ctry.ID})
	bondEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:bond:sovereign", Alive: true})
	wantYield := modern.LiveSovereignBondYield(ws, reg, ctry.ID, 60)
	_ = kernel.SetComponent(bondEnt, reg, modern.CompBond, modern.BondHoldingComponent{
		CountryID: ctry.ID, Currency: "usd", Principal: 10_000_000, TenorMonths: 60,
		YieldRate: wantYield, CouponRate: wantYield, MaturityTick: 60,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bondEnt.ID, Kind: kernel.RelOwns})

	sys := accounting.New()
	ws.Clock.Tick = 1
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("accounting tick: %v", err)
	}
	bcAfter, _, _ := kernel.GetComponent[modern.BondHoldingComponent](bondEnt, reg, modern.CompBond)
	if math.Abs(bcAfter.YieldRate-wantYield) > 1e-9 {
		t.Fatalf("expected settleSovereignBonds YieldRate=%.6f (V140), got %.6f", wantYield, bcAfter.YieldRate)
	}
	if mv := modern.EstimateBondMarketValue(ws, reg, bcAfter); mv != bcAfter.Principal {
		t.Fatalf("expected exact par MTM parity at live V140 yield: mv=%d principal=%d", mv, bcAfter.Principal)
	}
}
