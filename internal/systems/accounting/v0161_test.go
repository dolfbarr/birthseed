package accounting_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/accounting"
)

func TestV0161EvictionAndForeclosureHousingFallbacks(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(1615, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 50_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "init")

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 500_000, RentIndex: 1.0,
	})

	// 1. Evicted renter with >= 1.5x roommate rent cash (no parent) -> HousingRoommates (not emergency).
	cashRenter := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:credit_score": 680}})
	_ = ws.Ledger.Mint(0, cashRenter.ID, "usd", 1_000_000, "buffer")
	_ = kernel.SetComponent(cashRenter, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 27, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID, HousingMode: modern.HousingRent,
	})
	// Cost > cash triggers eviction while cash remains >= 1.5x roommate rent.
	ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: cashRenter.ID, Payee: hh.ID, Resource: "usd", Amount: 2_000_000, OnDefault: kernel.DefaultGracePeriod, GraceLimit: 1, Active: true,
	})

	// 2. Evicted adult with living local parent (strength >= 45) -> HousingParents.
	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, reg, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: cty.ID, ResidenceCityID: city.ID})
	withParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:credit_score": 680}})
	ws.Graph.Add(kernel.Relation{From: withParent.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 60})
	_ = kernel.SetComponent(withParent, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID, HousingMode: modern.HousingRent,
	})
	ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: withParent.ID, Payee: hh.ID, Resource: "usd", Amount: 200_000, OnDefault: kernel.DefaultGracePeriod, GraceLimit: 1, Active: true,
	})

	// 3. $0-cash foreclosed homeowner with no parents -> HousingEmergency + +0.50 + 0.55 CrisisAdaptation + Chronicle.
	homeowner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:credit_score": 680}})
	ws.ActiveActorID = homeowner.ID
	_ = kernel.SetComponent(homeowner, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID, HousingMode: modern.HousingOwnedPrimary,
	})
	home := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(home, reg, modern.CompProperty, modern.PropertyComponent{CityID: city.ID, Currency: "usd", IsPrimary: true, CurrentValue: 10_000_000})
	ws.Graph.Add(kernel.Relation{From: homeowner.ID, To: home.ID, Kind: kernel.RelOwns})
	ws.Contracts.Add(kernel.Contract{
		Kind: "mortgage", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt,
		Payer: homeowner.ID, Payee: tr.ID, Resource: "usd", Amount: 500_000, CollateralEntityID: home.ID,
		OnDefault: kernel.DefaultGracePeriod, GraceLimit: 1, Active: true,
	})
	ws.Contracts.RebuildIndexes()

	bus := kernel.NewEventBus()
	sys := accounting.New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	for tick := kernel.Tick(1); tick <= 2; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
	}

	pcCash, _, _ := kernel.GetComponent[modern.PersonComponent](cashRenter, reg, modern.CompPerson)
	pcPar, _, _ := kernel.GetComponent[modern.PersonComponent](withParent, reg, modern.CompPerson)
	pcHom, _, _ := kernel.GetComponent[modern.PersonComponent](homeowner, reg, modern.CompPerson)
	if pcCash.HousingMode != modern.HousingRoommates {
		t.Fatalf("expected cash renter evicted to roommates, got %q", pcCash.HousingMode)
	}
	if pcPar.HousingMode != modern.HousingParents {
		t.Fatalf("expected parent-supported renter evicted to parents, got %q", pcPar.HousingMode)
	}
	if pcHom.HousingMode != modern.HousingEmergency || pcHom.CrisisAdaptation < 0.99 {
		t.Fatalf("expected $0-cash homeowner foreclosed to HousingEmergency + CrisisAdaptation=1.0, got mode=%q ca=%.2f", pcHom.HousingMode, pcHom.CrisisAdaptation)
	}
}
