package accounting_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/accounting"
)

func TestAccountingSystemFixedCouponMoratoriumAutoMaturityRedenomAndVariableSpread(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(19, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 100_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:policy_rate": 0.02, // Current policy lower than bond fixed 6% CouponRate!
		"modern:stat:stability":   90.0,
		"modern:stat:inflation":   0.02,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MonthlyDepthUSD: 10_000_000, MedianFormalWage: 400_000,
	})

	alice := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:credit_score": 720}})
	ws.ActiveActorID = alice.ID
	_ = kernel.SetComponent(alice, reg, modern.CompPerson, modern.PersonComponent{
		ResidenceCountryID: country.ID,
		ResidenceCityID:    city.ID,
	})

	// 1. Bond with fixed 6% CouponRate maturing at Tick 2.
	bondFixed := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bondFixed, reg, modern.CompBond, modern.BondHoldingComponent{
		CountryID:    country.ID,
		Currency:     "usd",
		Principal:    1_000_000,
		CouponRate:   0.06,
		YieldRate:    0.06,
		TenorMonths:  24,
		IssuedTick:   0,
		MaturityTick: 2,
		PurchaseCost: 1_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: bondFixed.ID, Kind: kernel.RelOwns})

	// 2. Bond under moratorium until Tick 5: no coupon and no premature maturity.
	bondMor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bondMor, reg, modern.CompBond, modern.BondHoldingComponent{
		CountryID:           country.ID,
		Currency:            "usd",
		Principal:           500_000,
		CouponRate:          0.12,
		YieldRate:           0.12,
		TenorMonths:         24,
		IssuedTick:          0,
		MaturityTick:        2,
		MoratoriumUntilTick: 5,
		PurchaseCost:        500_000,
	})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: bondMor.ID, Kind: kernel.RelOwns})

	// 3. MacroRegime with CreditSpreadAdd = 0.035 + variable mortgage & credit line resetting at Tick 1.
	mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
	mr.CreditSpreadAdd = 0.035
	_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)

	cMort := ws.Contracts.Add(kernel.Contract{
		Kind: "mortgage", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt,
		Payer: alice.ID, Payee: tr.ID, Resource: "usd", Amount: 50_000, Active: true,
	})
	mortEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(mortEnt, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindMortgage, ContractID: cMort.ID, CountryID: country.ID, Currency: "usd",
		RateType: modern.RateTypeVariable, AnnualRate: 0.04, InitialRate: 0.04, BaseSpread: 0.015,
		RemainingMonths: 120, RemainingPrincipal: 5_000_000, ResetCadenceTicks: 6, NextResetTick: 1,
	})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: mortEnt.ID, Kind: kernel.RelOwns})

	cLine := ws.Contracts.Add(kernel.Contract{
		Kind: "credit_line", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: alice.ID, Payee: tr.ID, Resource: "usd", Amount: 5_000, Active: true,
	})
	lineEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(lineEnt, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindCreditLine, ContractID: cLine.ID, CountryID: country.ID, Currency: "usd",
		RateType: modern.RateTypeVariable, AnnualRate: 0.08, InitialRate: 0.08, BaseSpread: 0.06,
		RemainingMonths: 12, RemainingPrincipal: 200_000, ResetCadenceTicks: 3, NextResetTick: 1,
	})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: lineEnt.ID, Kind: kernel.RelOwns})

	_ = ws.Ledger.Mint(0, alice.ID, "usd", 500_000, "alice_cash")

	bus := kernel.NewEventBus()
	sys := accounting.New()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Tick 0: bondFixed pays 6%/12 = 5,000 fixed coupon (not 2%/12!), bondMor pays 0.
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 0: %v", err)
	}
	bFixedAfter0, _, _ := kernel.GetComponent[modern.BondHoldingComponent](bondFixed, reg, modern.CompBond)
	if math.Abs(bFixedAfter0.CouponRate-0.06) > 1e-9 || bFixedAfter0.YieldRate >= 0.06 {
		t.Fatalf("expected fixed 6%% coupon preserved while YieldRate tracks lower live yield, got coupon=%.4f yield=%.4f", bFixedAfter0.CouponRate, bFixedAfter0.YieldRate)
	}

	// Tick 1: Variable loan resets incorporate mr.CreditSpreadAdd (+0.035).
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 1: %v", err)
	}
	mortAfter, _, _ := kernel.GetComponent[modern.LoanComponent](mortEnt, reg, modern.CompLoan)
	lineAfter, _, _ := kernel.GetComponent[modern.LoanComponent](lineEnt, reg, modern.CompLoan)
	if mortAfter.AnnualRate <= 0.04 {
		t.Fatalf("expected variable mortgage rate step-up with CreditSpreadAdd, got %.4f", mortAfter.AnnualRate)
	}
	if math.Abs(lineAfter.AnnualRate-(0.02+0.06+0.035)) > 1e-6 {
		t.Fatalf("expected credit line reset to 11.5%% (2%%+6%%+3.5%%), got %.4f", lineAfter.AnnualRate)
	}

	// Tick 2: bondFixed reaches MaturityTick -> redeems principal, Alive=false, RelOwns removed.
	ws.Clock.Tick = 2
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 2 maturity: %v", err)
	}
	if bondFixed.Alive || len(ws.Graph.FindBetween(alice.ID, bondFixed.ID, kernel.RelOwns)) != 0 {
		t.Fatal("expected matured bond to close Alive=false and remove ownership edge")
	}
	if !bondMor.Alive {
		t.Fatal("expected moratorium bond NOT to mature while MoratoriumUntilTick=5 > Tick=2")
	}

	// Redenomination rescales BondHoldingComponent.Principal and PurchaseCost cleanly with zero leak.
	bus.Emit(kernel.Event{
		Type:    modern.EventCurrencyRedenominated,
		Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000},
	})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("redenom drain: %v", err)
	}
	bMorRedenom, _, _ := kernel.GetComponent[modern.BondHoldingComponent](bondMor, reg, modern.CompBond)
	if bMorRedenom.Principal != 500 || bMorRedenom.PurchaseCost != 500 {
		t.Fatalf("expected bond redenom /1000 to 500/500, got %d/%d", bMorRedenom.Principal, bMorRedenom.PurchaseCost)
	}
}
