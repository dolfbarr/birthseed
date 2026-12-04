package accounting_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/accounting"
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
	lastEntry := ws.Ledger.Recent[len(ws.Ledger.Recent)-1]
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
