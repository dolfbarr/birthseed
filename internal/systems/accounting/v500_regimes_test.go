package accounting_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/accounting"
)

func TestV500StudentLoanIDRPSLFAndFXMortgageAndLollarFreeze(t *testing.T) {
	t.Parallel()
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(500201, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "chf", Symbol: "CHF", BaseFX: 0.80},
		{ID: "lbp", Symbol: "LBP", BaseFX: 90000.0},
	}, 1, 2, 3)
	ws.Ledger.FXRates["usd"] = 1.0
	ws.Ledger.FXRates["chf"] = 0.80 // CHF strengthened vs USD
	ws.Ledger.FXRates["lbp"] = 90000.0

	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	treas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "LBN", Currency: "lbp", CPIIndex: 1.0, HouseholdPoolID: hhPool.ID, TreasuryID: treas.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, MedianFormalWage: 200_000, MonthlyDepthUSD: 100_000_000,
	})
	macroPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:macro_regime", Alive: true})
	_ = kernel.SetComponent(macroPool, reg, modern.CompMacroRegime, modern.MacroRegimeComponent{
		ActiveShocks: []modern.ActiveMacroShock{{Kind: modern.ShockSovereignHaircut, StartTick: 0, EndTick: 24, AffectedCountries: []kernel.EntityID{ctry.ID}}},
	})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:                 30,
		ResidenceCountryID:       ctry.ID,
		ResidenceCityID:          city.ID,
		StudentLoanRepaymentPlan: modern.StudentLoanPlanPSLF,
		PSLFQualifyingMonths:     modern.PSLFMonthsRequired - 1,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: 99, SectorID: "healthcare", TrackID: "medicine", MonthlySalary: 400_000, Currency: "lbp",
	})

	// Seed actor cash via hhPool (SFC-conserved) so Lollar freeze triggers.
	_ = ws.Ledger.Transfer(0, hhPool.ID, actor.ID, "lbp", 2_000_000, "test:seed", true)
	_ = ws.Ledger.Transfer(0, hhPool.ID, actor.ID, "usd", 500_000, "test:seed_usd", true)

	// Add active student loan (119/120 PSLF -> forgiven on next tick) and CHF FX mortgage (tick 12 revalues).
	stuC := ws.Contracts.Add(kernel.Contract{
		Kind: "student_loan:bachelors", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: actor.ID, Payee: hhPool.ID, Resource: "lbp", Amount: 50_000, Active: true,
	})
	mortC := ws.Contracts.Add(kernel.Contract{
		Kind: "mortgage", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt,
		Payer: actor.ID, Payee: hhPool.ID, Resource: "usd", Amount: 100_000, Active: true,
	})
	loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(loanEnt, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindMortgage, RateType: modern.RateTypeFixed, CountryID: ctry.ID,
		Currency: "usd", LenderID: hhPool.ID, ContractID: mortC.ID,
		OriginalPrincipal: 20_000_000, RemainingPrincipal: 18_000_000, AnnualRate: 0.05, TermMonths: 240, RemainingMonths: 220,
		FXDenominatedCurrency: "chf", FXOriginationRate: 1.0, // current cross usd/chf = 1.0/0.80 = 1.25 -> +25% payment
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: loanEnt.ID, Kind: kernel.RelOwns})

	ws.Clock.Tick = 12
	sys := accounting.New()
	ctx := &kernel.TickContext{State: ws, Components: reg, Bus: kernel.NewEventBus()}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("accounting.Tick: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
	if stuC.Active {
		t.Fatal("expected student loan forgiven at 120 qualifying PSLF months")
	}
	if mortC.Amount <= 100_000 {
		t.Fatalf("expected FX-denominated CHF mortgage revalued upward, got %d", mortC.Amount)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcAfter.FrozenDepositLocal <= 0 {
		t.Fatalf("expected LBN Lollar deposit freeze > 0, got %d", pcAfter.FrozenDepositLocal)
	}
}
