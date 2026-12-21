package accounting_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/accounting"
)

func TestAccountingSystemBondsInflowsDefaultsAndForeclosure(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(1, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 50_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:policy_rate": 0.06,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MonthlyDepthUSD: 10_000_000,
	})

	alice := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:credit_score": 700}})
	_ = kernel.SetComponent(alice, reg, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: country.ID, ResidenceCityID: city.ID})

	// Bond pays 6% / 12 = 0.5% per month -> 5,000 on 1,000,000 principal.
	bond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bond, reg, modern.CompBond, modern.BondHoldingComponent{CountryID: country.ID, Currency: "usd", Principal: 1_000_000})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: bond.ID, Kind: kernel.RelOwns})

	// Inflow pays BEFORE outflow.
	ws.Contracts.Add(kernel.Contract{Kind: "payroll", Direction: kernel.DirectionInflow, Payer: hh.ID, Payee: alice.ID, Resource: "usd", Amount: 200_000, Active: true})
	cRent := ws.Contracts.Add(kernel.Contract{Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential, Payer: alice.ID, Payee: hh.ID, Resource: "usd", Amount: 150_000, OnDefault: kernel.DefaultAccrueArrears, Active: true})

	// Broke person exercising Cancel, GracePeriod foreclosure, and AccrueArrears.
	bob := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:credit_score": 680}})
	_ = kernel.SetComponent(bob, reg, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	ws.Graph.Add(kernel.Relation{From: bob.ID, To: prop.ID, Kind: kernel.RelOwns})

	cCan := ws.Contracts.Add(kernel.Contract{Kind: "sub", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityDiscretionary, Payer: bob.ID, Payee: tr.ID, Resource: "usd", Amount: 10_000, OnDefault: kernel.DefaultCancel, Active: true})
	cMort := ws.Contracts.Add(kernel.Contract{Kind: "mortgage", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt, Payer: bob.ID, Payee: tr.ID, Resource: "usd", Amount: 100_000, CollateralEntityID: prop.ID, OnDefault: kernel.DefaultGracePeriod, GraceLimit: 2, Active: true})
	cArr := ws.Contracts.Add(kernel.Contract{Kind: "tax", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityTax, Payer: bob.ID, Payee: tr.ID, Resource: "usd", Amount: 25_000, OnDefault: kernel.DefaultAccrueArrears, Active: true})

	bus := kernel.NewEventBus()
	sys := accounting.New()
	if sys.Name() != "accounting" || sys.Phase() != kernel.PhaseAccounting {
		t.Fatal("unexpected accounting metadata")
	}
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	for i := 0; i < 2; i++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("accounting tick %d: %v", i, err)
		}
		_ = bus.Drain(ctx)
		ws.Clock.Tick++
	}
	if ws.Contracts.Get(cRent.ID).MissedStreak != 0 {
		t.Fatal("alice solvent rent should not default")
	}
	if ws.Ledger.Balance(alice.ID, "usd") < 100_000 {
		t.Fatalf("expected alice bond coupons + net salary > 100_000, got %d", ws.Ledger.Balance(alice.ID, "usd"))
	}
	if ws.Contracts.Get(cCan.ID).Active {
		t.Fatal("expected DefaultCancel deactivated")
	}
	if ws.Contracts.Get(cMort.ID).Active || bob.BaseStats["core:stat:credit_score"] != 600 {
		t.Fatalf("expected foreclosure and credit hit (600), got active=%v cs=%f", ws.Contracts.Get(cMort.ID).Active, bob.BaseStats["core:stat:credit_score"])
	}
	if ws.Contracts.Get(cArr.ID).ArrearsAmount != 50_000 {
		t.Fatalf("expected 50_000 accrued arrears, got %d", ws.Contracts.Get(cArr.ID).ArrearsAmount)
	}
	if len(ws.Graph.FindBetween(tr.ID, prop.ID, kernel.RelOwns)) != 1 {
		t.Fatal("expected lender to own seized collateral")
	}
}

func TestAccountingSystemEdgeCases(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(2, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 10_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:policy_rate": -0.02, // negative rate clamped to 0
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "JPN", Currency: "usd", TreasuryID: tr.ID,
	})

	// Dead bond, zero-principal bond, bond with missing country, negative-rate bond.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: false})
	bZero := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bZero, reg, modern.CompBond, modern.BondHoldingComponent{CountryID: country.ID, Currency: "usd", Principal: 0})
	bMissing := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bMissing, reg, modern.CompBond, modern.BondHoldingComponent{CountryID: 9999, Currency: "usd", Principal: 1000})
	bNegRate := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bNegRate, reg, modern.CompBond, modern.BondHoldingComponent{CountryID: country.ID, Currency: "usd", Principal: 100_000})

	// Distressed firm failing inflow + non-person outflow fallback + zero-amount contracts + credit score floor 300 + small arrears.
	brokeFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:credit_score": 320}})
	alice := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	cInflowFail := ws.Contracts.Add(kernel.Contract{Kind: "payroll", Direction: kernel.DirectionInflow, Payer: brokeFirm.ID, Payee: alice.ID, Resource: "usd", Amount: 50_000, Active: true})
	ws.Contracts.Add(kernel.Contract{Kind: "zero_in", Direction: kernel.DirectionInflow, Payer: tr.ID, Payee: alice.ID, Resource: "usd", Amount: 0, Active: true})
	ws.Contracts.Add(kernel.Contract{Kind: "zero_out", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential, Payer: alice.ID, Payee: tr.ID, Resource: "usd", Amount: 0, Active: true})
	cSmallMort := ws.Contracts.Add(kernel.Contract{Kind: "mini_loan", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt, Payer: brokeFirm.ID, Payee: tr.ID, Resource: "usd", Amount: 50, OnDefault: kernel.DefaultGracePeriod, GraceLimit: 0, Active: true})

	bus := kernel.NewEventBus()
	sys := accounting.New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	for i := 0; i < 3; i++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("edge tick %d: %v", i, err)
		}
		_ = bus.Drain(ctx)
		ws.Clock.Tick++
	}
	if ws.Contracts.Get(cInflowFail.ID).MissedStreak != 3 {
		t.Fatalf("expected inflow missed streak 3, got %d", ws.Contracts.Get(cInflowFail.ID).MissedStreak)
	}
	if ws.Contracts.Get(cSmallMort.ID).Active {
		t.Fatal("expected default GraceLimit=3 foreclosure on mini_loan")
	}
	if brokeFirm.BaseStats["core:stat:credit_score"] != 300 {
		t.Fatalf("expected credit score clamped to 300, got %f", brokeFirm.BaseStats["core:stat:credit_score"])
	}
}

func TestAccountingSystemIPRoyaltyReasonAndDeadPayeeDeactivation(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(9, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 10_000_000, "init")
	inventor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	cRoy := ws.Contracts.Add(kernel.Contract{
		Kind: "ip_royalty", Direction: kernel.DirectionInflow, Priority: kernel.PriorityEssential,
		Payer: hh.ID, Payee: inventor.ID, Resource: "usd", Amount: 75_000, Active: true,
	})

	sys := accounting.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("ip_royalty tick 0: %v", err)
	}
	if ws.Ledger.Balance(inventor.ID, "usd") != 75_000 {
		t.Fatalf("expected 75_000 royalty paid, got %d", ws.Ledger.Balance(inventor.ID, "usd"))
	}
	recent := ws.Ledger.RecentEntries()
	lastEntry := recent[len(recent)-1]
	if lastEntry.Category != "ip:royalty" {
		t.Fatalf("expected ledger transfer category 'ip:royalty', got %q", lastEntry.Category)
	}

	// Dead payee deactivates ip_royalty contract without transferring further funds.
	inventor.Alive = false
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("ip_royalty tick 1: %v", err)
	}
	if ws.Contracts.Get(cRoy.ID).Active || ws.Ledger.Balance(inventor.ID, "usd") != 75_000 {
		t.Fatalf("expected ip_royalty deactivated for dead payee, active=%v bal=%d", ws.Contracts.Get(cRoy.ID).Active, ws.Ledger.Balance(inventor.ID, "usd"))
	}
}

func TestAccountingSystemAutoRepaysAccruedArrearsFullAndIncremental(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(13, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 10_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", TreasuryID: tr.ID})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MonthlyDepthUSD: 10_000_000})

	payer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(payer, reg, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: country.ID, ResidenceCityID: city.ID})

	cLoan := ws.Contracts.Add(kernel.Contract{
		Kind: "student_loan", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: payer.ID, Payee: tr.ID, Resource: "usd", Amount: 100_000, OnDefault: kernel.DefaultAccrueArrears, Active: true,
	})

	sys := accounting.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// 1. Three missed months accrue 300_000 arrears.
	for i := 0; i < 3; i++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("default tick %d: %v", i, err)
		}
		ws.Clock.Tick++
	}
	if got := ws.Contracts.Get(cLoan.ID).ArrearsAmount; got != 300_000 {
		t.Fatalf("expected 300_000 accrued arrears, got %d", got)
	}

	// 2. Partial recovery: payer has 220_000 (enough for 100_000 regular + 100_000 incremental arrears step, not full 300_000).
	_ = ws.Ledger.Transfer(ws.Clock.Tick, tr.ID, payer.ID, "usd", 220_000, "salary", true)
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("incremental arrears tick: %v", err)
	}
	ws.Clock.Tick++
	if got := ws.Contracts.Get(cLoan.ID).ArrearsAmount; got != 200_000 {
		t.Fatalf("expected incremental arrears paydown to 200_000, got %d", got)
	}
	if ws.Contracts.Get(cLoan.ID).MissedStreak != 0 {
		t.Fatalf("expected MissedStreak reset to 0")
	}

	// 3. Full recovery: payer earns 500_000 -> regular 100_000 + remaining 200_000 arrears paid in full!
	_ = ws.Ledger.Transfer(ws.Clock.Tick, tr.ID, payer.ID, "usd", 500_000, "salary", true)
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("full arrears tick: %v", err)
	}
	if got := ws.Contracts.Get(cLoan.ID).ArrearsAmount; got != 0 {
		t.Fatalf("expected ArrearsAmount cleared to 0, got %d", got)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestAccountingDebtPayoffTrustYieldAndForeclosureStress(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(29, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 50_000_000, "init")
	escrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, escrow.ID, "usd", 10_000_000, "trust_endow")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:policy_rate": 0.04,
		"modern:stat:inflation":   0.02,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", TreasuryID: tr.ID})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MonthlyDepthUSD: 10_000_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:stress":       15,
		"core:stat:credit_score": 720,
	}})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 1_000_000, "cash")
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 20, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		TrustFunds: []modern.TrustFundAccount{{
			ID: "t0", Kind: modern.TrustKindFamilyEndowment, EscrowEntityID: escrow.ID,
			Currency: "usd", InitialPrincipal: 10_000_000, UnlockAge: 25, Status: modern.TrustStatusLocked,
		}},
	})

	ws.Clock.Tick = 10
	cLoan := ws.Contracts.Add(kernel.Contract{
		Kind: "student_loan:bachelors", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: actor.ID, Payee: tr.ID, Resource: "usd", Amount: 50_000, OnDefault: kernel.DefaultAccrueArrears,
		ExpiresAt: 11, Active: true,
	})

	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	poor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:stress": 10, "core:stat:credit_score": 680,
	}})
	_ = kernel.SetComponent(poor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
	})
	ws.Contracts.Add(kernel.Contract{
		Kind: "mortgage", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt,
		Payer: poor.ID, Payee: tr.ID, Resource: "usd", Amount: 200_000, CollateralEntityID: prop.ID,
		OnDefault: kernel.DefaultGracePeriod, GraceLimit: 2, Active: true,
	})

	bus := kernel.NewEventBus()
	paidOffSeen := false
	bus.Subscribe(modern.EventContractPaidOff, func(_ *kernel.TickContext, e kernel.Event) error {
		if p, ok := e.Payload.(modern.ContractPaidOffPayload); ok && p.ContractID == cLoan.ID {
			paidOffSeen = true
		}
		return nil
	})

	sys := accounting.New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 10: %v", err)
	}
	_ = bus.Drain(ctx)
	if !paidOffSeen || ws.Contracts.Get(cLoan.ID).Active {
		t.Fatalf("expected EventContractPaidOff and inactive contract on final installment (paid=%v active=%v)", paidOffSeen, ws.Contracts.Get(cLoan.ID).Active)
	}
	if ws.Ledger.Balance(escrow.ID, "usd") <= 10_000_000 {
		t.Fatalf("expected trust escrow to receive fiduciary yield, bal=%d", ws.Ledger.Balance(escrow.ID, "usd"))
	}
	if poor.BaseStats["core:stat:stress"] <= 10 {
		t.Fatalf("expected mortgage arrears +8 stress on missed tick 1, got %.2f", poor.BaseStats["core:stat:stress"])
	}

	// Second missed mortgage triggers foreclosure (+24 stress + trauma + CrisisAdaptation).
	ws.Clock.Tick = 11
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 11: %v", err)
	}
	pcPoor, _, _ := kernel.GetComponent[modern.PersonComponent](poor, reg, modern.CompPerson)
	if poor.BaseStats["core:stat:stress"] < 35 || len(pcPoor.ActiveTraumas) == 0 || pcPoor.CrisisAdaptation <= 0 {
		t.Fatalf("expected foreclosure stress shock, trauma & CrisisAdaptation: stress=%.2f pc=%+v", poor.BaseStats["core:stat:stress"], pcPoor)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestAccountingLoansARMResetPMIDropCreditScoreAndDifferentiatedDefaults(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(153, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	ws.RedenomFactor["usd"] = 1.0

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:policy_rate": 0.04,
		"modern:stat:inflation":   0.02,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, MonthlyDepthUSD: 50_000_000,
	})

	// 1. Prime ARM + PMI borrower: pays on time -> principal amortizes, LTV <= 80% drops PMI, ARM resets capped at +/-2%, credit score rises.
	prime := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:credit_score": 710,
		"core:stat:stress":       10,
	}})
	ws.ActiveActorID = prime.ID
	_ = ws.Ledger.Mint(0, prime.ID, "usd", 50_000_000, "prime_cash")
	_ = kernel.SetComponent(prime, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, HousingMode: modern.HousingOwnedPrimary,
	})
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PurchasePrice: 10_000_000, CurrentValue: 10_000_000, IsPrimary: true,
	})
	ws.Graph.Add(kernel.Relation{From: prime.ID, To: prop.ID, Kind: kernel.RelOwns})

	armPmt := modern.AmortizedMonthlyPayment(8_050_000, 0.065, 24)
	mortContractID := ws.Contracts.Add(kernel.Contract{
		Kind: "mortgage", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt,
		Payer: prime.ID, Payee: tr.ID, Resource: "usd", Amount: armPmt, CollateralEntityID: prop.ID,
		OnDefault: kernel.DefaultGracePeriod, GraceLimit: 3, Active: true,
	}).ID
	armLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(armLoan, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindMortgage, Currency: "usd", LenderID: tr.ID, CollateralEntityID: prop.ID,
		ContractID: mortContractID, OriginalPrincipal: 8_050_000, RemainingPrincipal: 8_050_000,
		RateType: modern.RateTypeVariable, AnnualRate: 0.065, InitialRate: 0.065, BaseSpread: 0.02, PMISpread: 0.005,
		TermMonths: 24, RemainingMonths: 24, ResetCadenceTicks: 12, NextResetTick: 12,
	})
	ws.Graph.Add(kernel.Relation{From: prime.ID, To: armLoan.ID, Kind: kernel.RelOwes})
	pComp, _, _ := kernel.GetComponent[modern.PersonComponent](prime, reg, modern.CompPerson)
	// Also attach property LoanEntityID and a high-utilization credit line on a second borrower to test utilization penalty & arrears penalty.
	propVal, _, _ := kernel.GetComponent[modern.PropertyComponent](prop, reg, modern.CompProperty)
	propVal.LoanEntityID = armLoan.ID
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, propVal)
	_ = kernel.SetComponent(prime, reg, modern.CompPerson, pComp)

	// 2. Differentiated default actor: rent (-35 CS, no MortgageLockUntilTick) vs auto_loan (-65 CS + vehicle repo, no lock) vs credit_line (-25 CS arrears).
	renter := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:credit_score": 680}})
	rentLeaseID := ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: renter.ID, Payee: hh.ID, Resource: "usd", Amount: 200_000, OnDefault: kernel.DefaultGracePeriod, GraceLimit: 2, Active: true,
	}).ID
	_ = kernel.SetComponent(renter, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 25, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		HousingMode: modern.HousingRent, LeaseDepositHeld: 300_000, PrimaryLeaseContractID: rentLeaseID,
	})

	driver := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, Tags: map[string]bool{"vehicle": true}, BaseStats: map[kernel.StatID]float64{"core:stat:credit_score": 680}})
	car := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(car, reg, modern.CompItem, modern.ItemComponent{DefID: "commuter_car", Currency: "usd", PurchasePrice: 1_600_000})
	ws.Graph.Add(kernel.Relation{From: driver.ID, To: car.ID, Kind: kernel.RelOwns})
	_ = ws.Modifiers.Add(kernel.Modifier{ID: "car_mod", EntityID: driver.ID, Stat: "core:stat:stress", Op: kernel.ModAdd, Value: -4, SourceTag: "item:5"})
	autoCID := ws.Contracts.Add(kernel.Contract{
		Kind: "auto_loan", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt,
		Payer: driver.ID, Payee: tr.ID, Resource: "usd", Amount: 50_000, CollateralEntityID: car.ID,
		OnDefault: kernel.DefaultGracePeriod, GraceLimit: 2, Active: true,
	}).ID
	autoLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(autoLoan, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindAuto, Currency: "usd", LenderID: tr.ID, CollateralEntityID: car.ID,
		ContractID: autoCID, OriginalPrincipal: 1_200_000, RemainingPrincipal: 1_200_000,
		RateType: modern.RateTypeFixed, AnnualRate: 0.08, InitialRate: 0.08, TermMonths: 36, RemainingMonths: 36,
	})
	ws.Graph.Add(kernel.Relation{From: driver.ID, To: autoLoan.ID, Kind: kernel.RelOwes})

	clBroke := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:credit_score": 680}})
	clCID := ws.Contracts.Add(kernel.Contract{
		Kind: "credit_line", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: clBroke.ID, Payee: hh.ID, Resource: "usd", Amount: 25_000, OnDefault: kernel.DefaultAccrueArrears, Active: true,
	}).ID
	clLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(clLoan, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindCreditLine, Currency: "usd", LenderID: hh.ID,
		ContractID: clCID, OriginalPrincipal: 900_000, RemainingPrincipal: 900_000, CreditLimit: 1_000_000,
		RateType: modern.RateTypeVariable, AnnualRate: 0.14, InitialRate: 0.14, BaseSpread: 0.10, ResetCadenceTicks: 1, NextResetTick: 1,
	})
	ws.Graph.Add(kernel.Relation{From: clBroke.ID, To: clLoan.ID, Kind: kernel.RelOwes})

	bus := kernel.NewEventBus()
	sys := accounting.New()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Spike policy_rate at tick 11 so ARM reset at tick 12 tests +/-2% single-reset cap!
	for tick := kernel.Tick(1); tick <= 12; tick++ {
		if tick == 11 {
			country.BaseStats["modern:stat:policy_rate"] = 0.20
		}
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		_ = bus.Drain(ctx)
	}

	armAfter, _, _ := kernel.GetComponent[modern.LoanComponent](armLoan, reg, modern.CompLoan)
	if armAfter.RemainingPrincipal >= 8_050_000 {
		t.Fatalf("expected prime ARM principal amortized below 8,050,000, got %d", armAfter.RemainingPrincipal)
	}
	if armAfter.PMISpread != 0 {
		t.Fatalf("expected PMI dropped automatically once LTV <= 80%%, got %.4f", armAfter.PMISpread)
	}
	if armAfter.AnnualRate > 0.086 {
		t.Fatalf("expected ARM reset capped by +2%% per reset, got %.4f", armAfter.AnnualRate)
	}
	if prime.BaseStats["core:stat:credit_score"] <= 710 {
		t.Fatalf("expected quarterly credit score seasoning > 710, got %.1f", prime.BaseStats["core:stat:credit_score"])
	}

	renterPC, _, _ := kernel.GetComponent[modern.PersonComponent](renter, reg, modern.CompPerson)
	if renter.BaseStats["core:stat:credit_score"] != 645 || renterPC.MortgageLockUntilTick != 0 || renterPC.HousingMode != modern.HousingEmergency || renterPC.LeaseDepositHeld != 0 {
		t.Fatalf("unexpected eviction penalty: cs=%.1f pc=%+v", renter.BaseStats["core:stat:credit_score"], renterPC)
	}
	if driver.BaseStats["core:stat:credit_score"] != 615 || car.Alive || autoLoan.Alive {
		t.Fatalf("expected auto repo -65 CS, dead car & inactive loan: cs=%.1f carAlive=%v loanAlive=%v", driver.BaseStats["core:stat:credit_score"], car.Alive, autoLoan.Alive)
	}
	if clBroke.BaseStats["core:stat:credit_score"] >= 655 {
		t.Fatalf("expected credit line arrears & high utilization credit hit (<655), got %.1f", clBroke.BaseStats["core:stat:credit_score"])
	}

	// Verify WorldState.RedenominateAll + EventCurrencyRedenominated rescales both Contracts AND KindLoan once cleanly (no double scaling).
	ws.Ledger.FXRates["usd"] = 1.0
	amtBefore := ws.Contracts.Get(mortContractID).Amount
	prinBefore := armAfter.RemainingPrincipal
	if err := ws.RedenominateAll("usd", 1000); err != nil {
		t.Fatalf("RedenominateAll: %v", err)
	}
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: "ignored"})
	_ = bus.Drain(ctx)
	amtAfter := ws.Contracts.Get(mortContractID).Amount
	armRedenom, _, _ := kernel.GetComponent[modern.LoanComponent](armLoan, reg, modern.CompLoan)
	if amtAfter < amtBefore/1100 || amtAfter > amtBefore/900 {
		t.Fatalf("expected contract scaled once by ~1000x (%d -> %d)", amtBefore, amtAfter)
	}
	if armRedenom.RemainingPrincipal < prinBefore/1100 || armRedenom.RemainingPrincipal > prinBefore/900 {
		t.Fatalf("expected KindLoan RemainingPrincipal scaled once by ~1000x (%d -> %d)", prinBefore, armRedenom.RemainingPrincipal)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestAccountingPayoffCreditLineReuseCreditCapAndMortgagePremisesUnlink(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(154, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 100_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 100_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{"modern:stat:policy_rate": 0.05}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 500_000})

	// 1. Fixed mortgage paying off completely on tick 3 + reusable credit line paying down to 0 + 850 credit score seasoning.
	payer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:credit_score": 848}})
	ws.ActiveActorID = payer.ID
	_ = ws.Ledger.Mint(0, payer.ID, "usd", 20_000_000, "cash")
	_ = kernel.SetComponent(payer, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 36, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, HousingMode: modern.HousingOwnedPrimary,
	})
	home := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	mortCID := ws.Contracts.Add(kernel.Contract{
		Kind: "mortgage", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt,
		Payer: payer.ID, Payee: tr.ID, Resource: "usd", Amount: 200_000, CollateralEntityID: home.ID, Active: true,
	}).ID
	mortLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, CreatedAt: 0, Alive: true})
	_ = kernel.SetComponent(mortLoan, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindMortgage, RateType: modern.RateTypeFixed, Currency: "usd", LenderID: tr.ID,
		CollateralEntityID: home.ID, ContractID: mortCID, OriginalPrincipal: 200_000, RemainingPrincipal: 180_000,
		AnnualRate: 0.04, TermMonths: 1, RemainingMonths: 1,
	})
	_ = kernel.SetComponent(home, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PurchasePrice: 10_000_000, CurrentValue: 10_000_000, IsPrimary: true, LoanEntityID: mortLoan.ID,
	})
	ws.Graph.Add(kernel.Relation{From: payer.ID, To: home.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: payer.ID, To: mortLoan.ID, Kind: kernel.RelOwes})

	clCID := ws.Contracts.Add(kernel.Contract{
		Kind: "credit_line", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: payer.ID, Payee: hh.ID, Resource: "usd", Amount: 30_000, Active: true,
	}).ID
	clLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, CreatedAt: 0, Alive: true})
	_ = kernel.SetComponent(clLoan, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindCreditLine, RateType: modern.RateTypeVariable, Currency: "usd", LenderID: hh.ID,
		ContractID: clCID, OriginalPrincipal: 2_000, RemainingPrincipal: 2_000, CreditLimit: 1_000_000,
		AnnualRate: 0.14, BaseSpread: 0.10, ResetCadenceTicks: 1, NextResetTick: 24,
	})
	ws.Graph.Add(kernel.Relation{From: payer.ID, To: clLoan.ID, Kind: kernel.RelOwes})

	// 2. Mortgage default on CRE premises + primary home with local parent downgrades HousingMode & unlinks firm.
	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 62, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	defaulter := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:credit_score": 660}})
	_ = kernel.SetComponent(defaulter, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 31, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, HousingMode: modern.HousingOwnedPrimary,
	})
	ws.Graph.Add(kernel.Relation{From: defaulter.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 75})
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	cre := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	creLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, PremisesPropertyID: cre.ID})
	_ = kernel.SetComponent(cre, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", IsPrimary: true, OccupiedByBusinessID: biz.ID, LoanEntityID: creLoan.ID,
	})
	ws.Graph.Add(kernel.Relation{From: defaulter.ID, To: cre.ID, Kind: kernel.RelOwns})
	defCID := ws.Contracts.Add(kernel.Contract{
		Kind: "mortgage", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt,
		Payer: defaulter.ID, Payee: tr.ID, Resource: "usd", Amount: 250_000, CollateralEntityID: cre.ID,
		OnDefault: kernel.DefaultGracePeriod, GraceLimit: 1, Active: true,
	}).ID
	_ = kernel.SetComponent(creLoan, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindMortgage, RateType: modern.RateTypeFixed, Currency: "usd", LenderID: tr.ID,
		CollateralEntityID: cre.ID, ContractID: defCID, OriginalPrincipal: 5_000_000, RemainingPrincipal: 5_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: defaulter.ID, To: creLoan.ID, Kind: kernel.RelOwes})

	bus := kernel.NewEventBus()
	sys := accounting.New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	ws.Clock.Tick = 24
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 24: %v", err)
	}
	homeAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](home, reg, modern.CompProperty)
	if mortLoan.Alive || homeAfter.LoanEntityID != 0 {
		t.Fatalf("expected paid-off mortgage dead and Property LoanEntityID cleared, got alive=%v loanID=%d", mortLoan.Alive, homeAfter.LoanEntityID)
	}
	if !clLoan.Alive || ws.Contracts.Get(clCID).Active {
		t.Fatalf("expected paid credit line contract closed while Loan entity stays alive reusable, got loanAlive=%v cActive=%v", clLoan.Alive, ws.Contracts.Get(clCID).Active)
	}
	if payer.BaseStats["core:stat:credit_score"] != 850 {
		t.Fatalf("expected 24m credit age + on-time payments to reach 850 cap, got %.1f", payer.BaseStats["core:stat:credit_score"])
	}
	defPC, _, _ := kernel.GetComponent[modern.PersonComponent](defaulter, reg, modern.CompPerson)
	bizAfter, _, _ := kernel.GetComponent[modern.FirmComponent](biz, reg, modern.CompFirm)
	if defPC.HousingMode != modern.HousingParents || bizAfter.PremisesPropertyID != 0 || creLoan.Alive {
		t.Fatalf("expected mortgage foreclosure to fallback parents & unlink CRE firm: pc=%+v biz=%+v loanAlive=%v", defPC, bizAfter, creLoan.Alive)
	}
}
