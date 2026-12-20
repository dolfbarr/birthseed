package housing

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV140LandDevelopmentConstructionLoanOverrunAndFrozenRentEscrow(t *testing.T) {
	ws := kernel.NewWorldState(1402, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	comps := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(comps); err != nil {
		t.Fatal(err)
	}
	bus := kernel.NewEventBus()

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, kernel.ReserveCurrency, 10_000_000_000, "test:seed")
	_ = ws.Ledger.Mint(0, hhPool.ID, kernel.ReserveCurrency, 10_000_000_000, "test:seed")

	country := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindCountry, Alive: true,
		BaseStats: map[kernel.StatID]float64{"modern:stat:inflation": 0.09, "modern:stat:gdp_growth": -0.01},
	})
	_ = kernel.SetComponent(country, comps, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, CPIIndex: 1.0,
		TreasuryID: treasury.ID, HouseholdPoolID: hhPool.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, comps, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 400_000, PropertyIndex: 1.0, RentIndex: 1.0, MonthlyDepthUSD: 1_000_000_000,
	})

	owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = owner.ID
	_ = ws.Ledger.Mint(0, owner.ID, kernel.ReserveCurrency, 200_000_000, "test:owner_seed")
	_ = kernel.SetComponent(owner, comps, modern.CompPerson, modern.PersonComponent{
		ResidenceCountryID: country.ID, ResidenceCityID: city.ID, AgeYears: 32, HousingMode: modern.HousingRent,
	})

	// 1. Raw land under development with construction loan.
	land := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	cLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	cCon := ws.Contracts.Add(kernel.Contract{Kind: "construction_loan", Payer: owner.ID, Payee: hhPool.ID, Resource: kernel.ReserveCurrency, Active: true})
	_ = kernel.SetComponent(cLoan, comps, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindConstruction, CountryID: country.ID, Currency: kernel.ReserveCurrency,
		LenderID: hhPool.ID, CollateralEntityID: land.ID, ContractID: cCon.ID,
		CreditLimit: 50_000_000, AnnualRate: 0.08, LienRank: 1,
	})
	_ = kernel.SetComponent(land, comps, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: kernel.ReserveCurrency, PurchasePrice: 20_000_000, CurrentValue: 20_000_000,
		MarketValueBasis: 20_000_000, PropertyClass: modern.PropClassLandAgri, PropertyTier: modern.LandGradeSmallPlot, Condition: 90,
		Development: &modern.LandDevState{
			TargetClass: modern.PropClassMultifamily, TargetTier: modern.MFGrade4Plex,
			Phase: modern.LandDevPhasePermitting, StartTick: 1, PhaseEndTick: 2,
			HardBudget: 24_000_000, MonthlyDraw: 2_000_000, ConstructionLoan: cLoan.ID,
		},
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: land.ID, Kind: kernel.RelOwns})

	// 2. Frozen rental property -> rent must accrue to FrozenEscrowByCcy instead of owner wallet.
	frozenProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(frozenProp, comps, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: kernel.ReserveCurrency, PurchasePrice: 50_000_000, CurrentValue: 50_000_000,
		MonthlyRent: 300_000, PropertyClass: modern.PropClassResidential, PropertyTier: modern.Tier1BR,
		UseMode: modern.PropUseRental, Condition: 90, LeaseMonthsLeft: 12, FrozenByCountryID: country.ID,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: frozenProp.ID, Kind: kernel.RelOwns})

	sys := New()
	ctx := &kernel.TickContext{State: ws, Components: comps, Bus: bus}
	for tick := kernel.Tick(1); tick <= 24; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("housing tick %d: %v", tick, err)
		}
	}

	landAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](land, comps, modern.CompProperty)
	if landAfter.Development != nil || landAfter.PropertyClass != modern.PropClassMultifamily || landAfter.LoanEntityID != cLoan.ID {
		t.Fatalf("expected land developed to multifamily with converted mortgage: %+v", landAfter)
	}
	ownerPC, _, _ := kernel.GetComponent[modern.PersonComponent](owner, comps, modern.CompPerson)
	if ownerPC.FrozenEscrowByCcy[kernel.ReserveCurrency] <= 0 {
		t.Fatal("expected frozen property rent accrued into FrozenEscrowByCcy")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed: %v", err)
	}
}
