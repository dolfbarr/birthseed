package accounting_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/accounting"
)

func TestV0203FixedDepositsMaturityRedenomAndOffshoreYieldConservation(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(2032, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	capP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "modern:pool:capital_markets"})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, capP.ID, "usd", 100_000_000, "cap_init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:policy_rate": 0.04,
		"modern:stat:stability":   90.0,
		"modern:stat:inflation":   0.02,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})

	alice := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = alice.ID
	_ = kernel.SetComponent(alice, reg, modern.CompPerson, modern.PersonComponent{
		ResidenceCountryID:   country.ID,
		OffshoreBalanceUSD:   100_000_000, // $1M offshore -> qualifies (>= $500K)
		OffshoreJurisdiction: "SGP",
	})

	// 1. Open 3m CD maturing at tick 3 and 12m CD to test redenomination.
	cdShort := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(cdShort, reg, modern.CompDeposit, modern.DepositComponent{
		CountryID: country.ID, Currency: "usd", Principal: 12_000_000, AnnualRate: 0.06, TenorMonths: 3, IssuedTick: 0, MaturityTick: 3, EarlyPenaltyBps: 150,
	})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: cdShort.ID, Kind: kernel.RelOwns})

	cdLong := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(cdLong, reg, modern.CompDeposit, modern.DepositComponent{
		CountryID: country.ID, Currency: "usd", Principal: 50_000_000, AccruedInterest: 100_000, AnnualRate: 0.05, TenorMonths: 12, IssuedTick: 0, MaturityTick: 12, EarlyPenaltyBps: 250,
	})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: cdLong.ID, Kind: kernel.RelOwns})

	bus := kernel.NewEventBus()
	sys := accounting.New()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Step 3 months: cdShort matures and returns principal + 3 monthly interest payments; offshore balance compounds & keeps CapPool backed.
	capBefore := ws.Ledger.Balance(capP.ID, "usd")
	for tick := kernel.Tick(1); tick <= 3; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick(%d): %v", tick, err)
		}
	}
	if cdShort.Alive {
		t.Fatal("expected 3m CD deactivated upon maturity at tick 3")
	}
	if len(ws.Graph.Incoming(cdShort.ID, kernel.RelOwns)) != 0 {
		t.Fatal("expected RelOwns removed on matured CD")
	}
	if bal := ws.Ledger.Balance(alice.ID, "usd"); bal < 12_000_000 {
		t.Fatalf("expected matured CD principal + interest credited to Alice, got %d", bal)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](alice, reg, modern.CompPerson)
	yieldAdded := pcAfter.OffshoreBalanceUSD - 100_000_000
	if yieldAdded <= 0 {
		t.Fatalf("expected positive offshore private-banking yield, got delta %d", yieldAdded)
	}
	capAfter := ws.Ledger.Balance(capP.ID, "usd")
	if capAfter-capBefore != yieldAdded {
		t.Fatalf("expected CapPool USD increase (%d) == OffshoreBalanceUSD yield (%d)", capAfter-capBefore, yieldAdded)
	}

	// Test EventCurrencyRedenominated on cdLong.
	longPre, _, _ := kernel.GetComponent[modern.DepositComponent](cdLong, reg, modern.CompDeposit)
	bus.Emit(kernel.Event{
		Type:    modern.EventCurrencyRedenominated,
		Tick:    ws.Clock.Tick,
		Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 100},
	})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain redenom: %v", err)
	}
	longPost, _, _ := kernel.GetComponent[modern.DepositComponent](cdLong, reg, modern.CompDeposit)
	if longPost.Principal != longPre.Principal/100 || longPost.AccruedInterest != longPre.AccruedInterest/100 {
		t.Fatalf("expected CD Principal & AccruedInterest divided by 100 (%+v -> %+v)", longPre, longPost)
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}
