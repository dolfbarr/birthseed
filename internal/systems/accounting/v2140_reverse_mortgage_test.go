package accounting_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/accounting"
)

func TestV2140TickReverseMortgagesDrawsCapsAndConserves(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(214001, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	lender := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, lender.ID, "usd", 500_000_000, "init")
	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, HouseholdPoolID: lender.ID,
	})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 70, ResidenceCountryID: ctry.ID})
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{
		Currency: "usd", PurchasePrice: 40_000_000, CurrentValue: 50_000_000, IsPrimary: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	loan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(loan, reg, modern.CompLoan, modern.LoanComponent{
		LenderID:            lender.ID,
		Currency:            "usd",
		LoanKind:            modern.LoanKindReverseMortgage,
		IsReverseMortgage:   true,
		CollateralEntityID:  prop.ID,
		RemainingPrincipal:  29_500_000,
		AnnualRate:          0.06,
		ReverseMonthlyDraw:  1_000_000,
		ReverseMaxPrincipal: 30_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: loan.ID, Kind: kernel.RelOwes})

	sys := accounting.New()
	ws.Clock.Tick = 1
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("accounting tick: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
	if got := ws.Ledger.Balance(actor.ID, "usd"); got <= 0 || got > 500_000 {
		t.Fatalf("expected capped reverse mortgage draw in (0, 500_000], got %d", got)
	}
	lcAfter, _, _ := kernel.GetComponent[modern.LoanComponent](loan, reg, modern.CompLoan)
	if lcAfter.RemainingPrincipal > 30_000_000 {
		t.Fatalf("expected reverse mortgage principal capped at 30M, got %d", lcAfter.RemainingPrincipal)
	}

	// Second tick at cap should draw 0 additional cash while preserving conservation.
	balCap := ws.Ledger.Balance(actor.ID, "usd")
	ws.Clock.Tick = 2
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("accounting tick 2: %v", err)
	}
	if ws.Ledger.Balance(actor.ID, "usd") != balCap {
		t.Fatalf("expected zero draw once at LTV cap, before=%d after=%d", balCap, ws.Ledger.Balance(actor.ID, "usd"))
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation tick 2: %v", err)
	}
}
