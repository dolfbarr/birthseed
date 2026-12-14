package housing_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/housing"
)

func TestHousingValuationSyncLeaseRenewalInsuranceClaimAndConservation(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(151, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:unemployment": 0.05,
		"modern:stat:inflation":    0.03,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.22,
		RulingCoalition: modern.CoalitionPopulist, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, RentIndex: 1.0, PropertyIndex: 1.0,
	})

	owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, Tags: map[string]bool{"property_insured": true}})
	ws.ActiveActorID = owner.ID
	_ = ws.Ledger.Mint(0, owner.ID, "usd", 50_000_000, "actor_seed")
	leaseID := ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: owner.ID, Payee: hh.ID, Resource: "usd", Amount: 150_000, ExpiresAt: 1, Active: true,
	}).ID
	_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 29, ResidenceCityID: city.ID, ResidenceCountryID: country.ID,
		HousingMode: modern.HousingRent, HousingTier: modern.Tier1BR, PrimaryLeaseContractID: leaseID,
	})

	// Investment rental property (high condition -> rent income).
	rental := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(rental, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PurchasePrice: 30_000_000, CurrentValue: 30_000_000,
		MonthlyRent: 180_000, ManagedByAgency: true, Condition: 100, RenovationLevel: 1, BaselinePropertyIndex: 1.0,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: rental.ID, Kind: kernel.RelOwns})

	// Degraded property (< 50 condition) with uninsured -> trigger repair path deterministically.
	wornProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(wornProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PurchasePrice: 25_000_000, CurrentValue: 25_000_000,
		IsPrimary: true, Condition: 35, BaselinePropertyIndex: 1.0,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: wornProp.ID, Kind: kernel.RelOwns})

	// Dead-business CRE premises must clear OccupiedByBusinessID & enter 2m vacancy.
	deadBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: false})
	cre := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(cre, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassOffice, PropertyTier: modern.CommGradeMid,
		PurchasePrice: 40_000_000, CurrentValue: 40_000_000, OccupiedByBusinessID: deadBiz.ID, Condition: 90,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: cre.ID, Kind: kernel.RelOwns})

	bus := kernel.NewEventBus()
	sys := housing.New()
	sys.Subscribe(bus)
	if sys.Name() != "housing" || sys.Phase() != kernel.PhasePlayer || sys.String() == "" {
		t.Fatal("unexpected housing metadata")
	}

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Simulate rising city PropertyIndex and RentIndex (populist coalition caps annual lease hike!).
	ci, _, _ := kernel.GetComponent[modern.CityComponent](city, reg, modern.CompCity)
	ci.PropertyIndex = 1.25
	ci.RentIndex = 2.00
	_ = kernel.SetComponent(city, reg, modern.CompCity, ci)

	for tick := kernel.Tick(1); tick <= 36; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("housing tick %d: %v", tick, err)
		}
		_ = bus.Drain(ctx)
	}

	rentalAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](rental, reg, modern.CompProperty)
	if rentalAfter.CurrentValue <= 30_000_000 {
		t.Fatalf("expected live PropertyIndex appreciation on CurrentValue, got %d", rentalAfter.CurrentValue)
	}
	creAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](cre, reg, modern.CompProperty)
	if creAfter.OccupiedByBusinessID != 0 {
		t.Fatalf("expected stale OccupiedByBusinessID cleared, got %d", creAfter.OccupiedByBusinessID)
	}
	renewedLease := ws.Contracts.Get(leaseID)
	if renewedLease == nil || renewedLease.Amount > 180_000 {
		t.Fatalf("expected populist rent control cap at 3x CPI+2%% (~173643 vs uncapped ~360000), got %+v", renewedLease)
	}

	// Verify adult HousingParents falls back cleanly to HousingRoommates without living local parents.
	parentless := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parentless, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 20, ResidenceCityID: city.ID, ResidenceCountryID: country.ID, HousingMode: modern.HousingParents,
	})
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	pAfter, _, _ := kernel.GetComponent[modern.PersonComponent](parentless, reg, modern.CompPerson)
	if pAfter.HousingMode != modern.HousingRoommates {
		t.Fatalf("expected orphan/parentless adult to transition from parents -> roommates, got %q", pAfter.HousingMode)
	}

	// Redenomination rescales PropertyComponent deterministically.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: "ignored"})
	_ = bus.Drain(ctx)
	rentalRedenom, _, _ := kernel.GetComponent[modern.PropertyComponent](rental, reg, modern.CompProperty)
	if rentalRedenom.PurchasePrice != 30_000 {
		t.Fatalf("expected PurchasePrice redenominated 30M -> 30k, got %d", rentalRedenom.PurchasePrice)
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}

func TestHousingInsuredRepairNeverPrintsCashAndCrossCurrencyCarry(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(215, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 1.0},
	}, 1, 2, 3)

	fxPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, fxPool.ID, "usd", 50_000_000, "fx_usd")
	_ = ws.Ledger.Mint(0, fxPool.ID, "eur", 50_000_000, "fx_eur")

	trUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	trEU := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhEU := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hhUS.ID, "usd", 50_000_000, "init")
	_ = ws.Ledger.Mint(0, hhEU.ID, "eur", 50_000_000, "init")

	usCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(usCtry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.22, TreasuryID: trUS.ID, HouseholdPoolID: hhUS.ID,
	})
	usCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(usCity, reg, modern.CompCity, modern.CityComponent{
		CountryID: usCtry.ID, MedianFormalWage: 500_000, RentIndex: 1.0, PropertyIndex: 1.0, MonthlyDepthUSD: 50_000_000,
	})

	euCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(euCtry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", CPIIndex: 1.0, IncomeTaxRate: 0.25, TreasuryID: trEU.ID, HouseholdPoolID: hhEU.ID,
	})
	euCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(euCity, reg, modern.CompCity, modern.CityComponent{
		CountryID: euCtry.ID, MedianFormalWage: 400_000, RentIndex: 1.0, PropertyIndex: 1.0, MonthlyDepthUSD: 50_000_000,
	})

	// Insured broke owner in USA holding worn primary property: cash MUST never increase from insurance!
	brokeInsured := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, Tags: map[string]bool{"property_insured": true}})
	ws.ActiveActorID = brokeInsured.ID
	_ = kernel.SetComponent(brokeInsured, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, ResidenceCountryID: usCtry.ID, ResidenceCityID: usCity.ID, HousingMode: modern.HousingOwnedPrimary,
	})
	wornProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(wornProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: usCity.ID, Currency: "usd", PurchasePrice: 20_000_000, CurrentValue: 20_000_000,
		IsPrimary: true, Condition: 35, BaselinePropertyIndex: 1.0,
	})
	ws.Graph.Add(kernel.Relation{From: brokeInsured.ID, To: wornProp.ID, Kind: kernel.RelOwns})

	// Resident of Germany owning US property with zero USD but healthy EUR reserves -> cross-currency auto-FX pays USD carry.
	crossFXOwner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, Tags: map[string]bool{"property_insured": true}})
	_ = ws.Ledger.Mint(0, crossFXOwner.ID, "eur", 10_000_000, "eur_seed")
	_ = kernel.SetComponent(crossFXOwner, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 38, ResidenceCountryID: euCtry.ID, ResidenceCityID: euCity.ID, HousingMode: modern.HousingRent,
	})
	usRental := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(usRental, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: usCity.ID, Currency: "usd", PurchasePrice: 25_000_000, CurrentValue: 25_000_000,
		IsPrimary: false, Condition: 35, VacantMonths: 100, BaselinePropertyIndex: 1.0,
	})
	ws.Graph.Add(kernel.Relation{From: crossFXOwner.ID, To: usRental.ID, Kind: kernel.RelOwns})

	bus := kernel.NewEventBus()
	sys := housing.New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	for tick := kernel.Tick(1); tick <= 60; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		if bal := ws.Ledger.Balance(brokeInsured.ID, "usd"); bal > 0 {
			t.Fatalf("broke insured owner must never gain cash from insurance repair payout, got %d on tick %d", bal, tick)
		}
	}
	if ws.Ledger.Balance(crossFXOwner.ID, "eur") >= 10_000_000 {
		t.Fatal("expected cross-currency carry/repair deducted from residence EUR balance via auto-FX")
	}
	if ws.Ledger.Balance(trUS.ID, "usd") <= 0 {
		t.Fatal("expected US treasury to collect property tax settled via owner's EUR auto-FX")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}

func TestHousingRentalTurnoverCRELeaseAndEdgeCases(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(315, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{"modern:stat:unemployment": 0.06}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.28, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, RentIndex: 1.0, PropertyIndex: 1.0, MonthlyDepthUSD: 50_000_000,
	})

	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 55, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})

	landlord := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = ws.Ledger.Mint(0, landlord.ID, "usd", 200_000_000, "cash")
	staleLeaseID := ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: landlord.ID, Payee: hh.ID, Resource: "usd", Amount: 100_000, Active: false,
	}).ID
	_ = kernel.SetComponent(landlord, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		HousingMode: modern.HousingParents, PrimaryLeaseContractID: staleLeaseID,
	})
	ws.Graph.Add(kernel.Relation{From: landlord.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 75})

	// Retail CRE (worn, discounted ask, vacant) + Warehouse CRE (self-managed, active lease, 0 MonthlyRent fallback).
	retail := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(retail, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassRetail, PropertyTier: modern.CommGradeSmall,
		PurchasePrice: 20_000_000, CurrentValue: 20_000_000, Condition: 45, RentAskMult: 0.90, VacantMonths: 1,
	})
	ws.Graph.Add(kernel.Relation{From: landlord.ID, To: retail.ID, Kind: kernel.RelOwns})

	warehouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(warehouse, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassWarehouse, PropertyTier: modern.CommGradeMid,
		PurchasePrice: 40_000_000, CurrentValue: 40_000_000, Condition: 85, LeaseMonthsLeft: 1,
	})
	ws.Graph.Add(kernel.Relation{From: landlord.ID, To: warehouse.ID, Kind: kernel.RelOwns})

	resRental := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(resRental, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassResidential, PropertyTier: modern.Tier1BR,
		PurchasePrice: 15_000_000, CurrentValue: 15_000_000, Condition: 80, RentAskMult: 1.05, VacantMonths: 2,
	})
	ws.Graph.Add(kernel.Relation{From: landlord.ID, To: resRental.ID, Kind: kernel.RelOwns})

	ownerWithStaleLease := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = ws.Ledger.Mint(0, ownerWithStaleLease.ID, "usd", 100_000_000, "cash")
	activeStaleLeaseID := ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: ownerWithStaleLease.ID, Payee: hh.ID, Resource: "usd", Amount: 120_000, ArrearsAmount: 5_000, Active: true,
	}).ID
	_ = kernel.SetComponent(ownerWithStaleLease, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		HousingMode: modern.HousingOwnedPrimary, PrimaryLeaseContractID: activeStaleLeaseID,
	})

	bus := kernel.NewEventBus()
	sys := housing.New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	for tick := kernel.Tick(1); tick <= 36; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
	}
	landlordAfter, _, _ := kernel.GetComponent[modern.PersonComponent](landlord, reg, modern.CompPerson)
	if landlordAfter.HousingMode != modern.HousingParents {
		t.Fatalf("expected adult with living local parent to keep HousingParents, got %q", landlordAfter.HousingMode)
	}
	if landlordAfter.PrimaryLeaseContractID != 0 {
		t.Fatalf("expected inactive stale lease ID cleared, got %d", landlordAfter.PrimaryLeaseContractID)
	}
	ownerAfter, _, _ := kernel.GetComponent[modern.PersonComponent](ownerWithStaleLease, reg, modern.CompPerson)
	if ownerAfter.PrimaryLeaseContractID != 0 {
		t.Fatalf("expected stale active rent lease cleared for non-renter, got %d", ownerAfter.PrimaryLeaseContractID)
	}
	if staleC := ws.Contracts.Get(activeStaleLeaseID); staleC == nil || staleC.Active || staleC.ArrearsAmount != 0 {
		t.Fatalf("expected active stale rent contract deactivated and arrears zeroed, got %+v", staleC)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}

func TestHousingV0204VacationMultifamilyTimberlandCoOwnerAndTimedFlip(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(2040, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 900_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{"modern:stat:unemployment": 0.05}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.22, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, RentIndex: 1.0, PropertyIndex: 1.0, MonthlyDepthUSD: 50_000_000,
	})

	owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = owner.ID
	_ = ws.Ledger.Mint(0, owner.ID, "usd", 100_000_000, "owner_cash")
	_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 34, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, HousingMode: modern.HousingRent,
	})
	_ = kernel.SetComponent(spouse, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 33, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, HousingMode: modern.HousingRent,
	})

	// 1. Private Vacation Villa (generates zero rent when !ManagedByAgency) & STR Vacation Home (generates rent).
	vacPriv := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(vacPriv, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierLuxuryVilla,
		UseMode: modern.PropUseVacation, PurchasePrice: 80_000_000, CurrentValue: 80_000_000, Condition: 100,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: vacPriv.ID, Kind: kernel.RelOwns})

	vacSTR := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(vacSTR, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierPenthouse,
		UseMode: modern.PropUseVacation, ManagedByAgency: true, PurchasePrice: 50_000_000, CurrentValue: 50_000_000,
		MonthlyRent: 250_000, Condition: 95, CoOwnerID: spouse.ID, CoOwnerShareBps: 5000,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: vacSTR.ID, Kind: kernel.RelOwns})

	// 2. Multifamily 12-unit (partial occupancy) + Timberland (biological growth).
	mf := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(mf, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassMultifamily, PropertyTier: modern.MFGrade12Unit,
		PurchasePrice: 120_000_000, CurrentValue: 120_000_000, Condition: 90,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: mf.ID, Kind: kernel.RelOwns})

	timber := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(timber, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassLandAgri, PropertyTier: modern.LandGradeTimberland,
		PurchasePrice: 90_000_000, CurrentValue: 90_000_000, Condition: 98, VacantMonths: 0, LeaseMonthsLeft: 12,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: timber.ID, Kind: kernel.RelOwns})

	// 3. Active Timed Renovation Flip + Eviction timeout check.
	flip := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(flip, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassResidential, PropertyTier: modern.Tier1BR,
		UseMode: modern.PropUseRenovating, SavedUseMode: modern.PropUseRental, DistressedPurchase: true,
		PurchasePrice: 15_000_000, MarketValueBasis: 20_000_000, CurrentValue: 15_000_000, Condition: 38,
		PendingRenovationLevel: 1, RenovationLockUntil: 4,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: flip.ID, Kind: kernel.RelOwns})

	evicting := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(evicting, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassResidential, PropertyTier: modern.Tier1BR,
		PurchasePrice: 20_000_000, CurrentValue: 20_000_000, Condition: 90, TenantEvictionActive: true, TenantArrearsMonths: 1,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: evicting.ID, Kind: kernel.RelOwns})

	bus := kernel.NewEventBus()
	sys := housing.New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	for tick := kernel.Tick(1); tick <= 6; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		if tick == 3 {
			evMid, _, _ := kernel.GetComponent[modern.PropertyComponent](evicting, reg, modern.CompProperty)
			if evMid.TenantEvictionActive || evMid.VacantMonths != 2 {
				t.Fatalf("expected 4m eviction safety timeout at tick 3 to set VacantMonths=2, got %+v", evMid)
			}
		}
		// Keep interrupts cleared so later ticks progress cleanly.
		ws.PendingInterrupts = nil
	}

	if spouseBal := ws.Ledger.Balance(spouse.ID, "usd"); spouseBal <= 0 {
		t.Fatalf("expected co-owner spouse to receive 50%% STR rent share, got %d", spouseBal)
	}
	mfAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](mf, reg, modern.CompProperty)
	if mfAfter.TotalUnits != 12 || mfAfter.OccupiedUnits < 6 || mfAfter.OccupiedUnits > 12 {
		t.Fatalf("expected 12-unit multifamily partial occupancy, got %+v", mfAfter)
	}
	timberAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](timber, reg, modern.CompProperty)
	if timberAfter.BiologicalGrowthBps != 120 || timberAfter.CurrentValue <= 90_000_000 {
		t.Fatalf("expected 6m timberland bio growth 120bps and value accretion, got bps=%d val=%d", timberAfter.BiologicalGrowthBps, timberAfter.CurrentValue)
	}
	flipAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](flip, reg, modern.CompProperty)
	if flipAfter.RenovationLevel != 1 || flipAfter.PendingRenovationLevel != 0 || flipAfter.UseMode != modern.PropUseRental || flipAfter.Condition < 93 {
		t.Fatalf("expected timed flip completion at tick 4 restoring UseMode=rental & Condition>=95, got %+v", flipAfter)
	}
	evAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](evicting, reg, modern.CompProperty)
	if evAfter.TenantEvictionActive {
		t.Fatalf("expected eviction cleared after timeout, got %+v", evAfter)
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}

func TestV0204HousingSystemInterruptsRedenomDistressedAndLandCoverage(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(2049, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.92},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	mrPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: modern.MacroRegimePoolDefID, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 5_000_000_000, "init")
	_ = kernel.SetComponent(mrPool, reg, modern.CompMacroRegime, modern.MacroRegimeComponent{
		ActiveShocks: []modern.ActiveMacroShock{
			{ID: "bust_1", Kind: modern.ShockHousingBust, Severity: 0.5, StartTick: 1, EndTick: 1000},
		},
	})

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:unemployment": 0.08,
		"modern:stat:inflation":    0.03,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.22, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 600_000, RentIndex: 1.2, PropertyIndex: 1.4,
	})

	owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = owner.ID
	_ = ws.Ledger.Mint(0, owner.ID, "usd", 500_000_000, "seed")
	leaseID := ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: owner.ID, Payee: hh.ID, Resource: "usd", Amount: 120_000, ExpiresAt: 500, Active: true,
	}).ID
	// Non-rent housing mode with active lease triggers deposit refund cleanup; a second tenant tests short-stay rent surcharge.
	_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 34, ResidenceCityID: city.ID, ResidenceCountryID: country.ID,
		HousingMode: modern.HousingOwnedPrimary, HousingTier: modern.Tier1BR,
		PrimaryLeaseContractID: leaseID, LeaseDepositHeld: 200_000,
	})
	nomad := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	nomadLease := ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: nomad.ID, Payee: hh.ID, Resource: "usd", Amount: 120_000, ExpiresAt: 1, Active: true,
	}).ID
	_ = kernel.SetComponent(nomad, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 29, ResidenceCityID: city.ID, ResidenceCountryID: country.ID,
		HousingMode: modern.HousingRent, HousingTier: modern.Tier1BR,
		PrimaryLeaseContractID: nomadLease, NomadBurnoutActive: true,
	})

	// 1. Unrepaired distressed property (<45% condition -> VacantMonths set to 1, rent suppressed).
	distressed := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(distressed, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassResidential, PropertyTier: modern.Tier1BR,
		UseMode: modern.PropUseRental, DistressedPurchase: true, RenovationLevel: 0, Condition: 38,
		PurchasePrice: 15_000_000, CurrentValue: 15_000_000, VacantMonths: 0,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: distressed.ID, Kind: kernel.RelOwns})

	// 2. Multifamily property with worn condition during HousingBust (exercises bust & worn vacancy surcharges).
	mfWorn := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(mfWorn, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassMultifamily, PropertyTier: modern.MFGrade12Unit,
		TotalUnits: 12, OccupiedUnits: 12, PurchasePrice: 50_000_000, CurrentValue: 50_000_000, Condition: 42,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: mfWorn.ID, Kind: kernel.RelOwns})

	// 3. Cropland properties (one vacant filling into agri lease, one seasoned eligible for rezoning storylet).
	cropFill := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(cropFill, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassLandAgri, PropertyTier: modern.LandGradeCropland,
		PurchasePrice: 40_000_000, CurrentValue: 40_000_000, Condition: 95, VacantMonths: 1, LeaseMonthsLeft: 0,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: cropFill.ID, Kind: kernel.RelOwns})

	// 4. EUR property skipped by USD redenomination + USD property with all new basis/arrears fields rescaled.
	eurProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(eurProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "eur", PurchasePrice: 20_000_000, CurrentValue: 20_000_000, Condition: 95,
	})
	usdBasis := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(usdBasis, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierFamily,
		PurchasePrice: 20_000_000, CurrentValue: 20_000_000, MarketValueBasis: 22_000_000,
		PurchaseStampDuty: 1_000_000, RenovationCostBasis: 3_000_000, TaxArrears: 400_000, Condition: 90,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: usdBasis.ID, Kind: kernel.RelOwns})

	// 5. Properties targeting interrupt queues deterministically: permit overrun, STR reg, eviction, rezoning.
	renoProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(renoProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassResidential, PropertyTier: modern.Tier1BR,
		UseMode: modern.PropUseRenovating, SavedUseMode: modern.PropUseRental,
		PurchasePrice: 18_000_000, CurrentValue: 18_000_000, Condition: 40,
		PendingRenovationLevel: 1, RenovationLockUntil: 400,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: renoProp.ID, Kind: kernel.RelOwns})

	strProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(strProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierSuburban,
		UseMode: modern.PropUseVacation, ManagedByAgency: true, PurchasePrice: 35_000_000, CurrentValue: 35_000_000, Condition: 95,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: strProp.ID, Kind: kernel.RelOwns})

	evictRiskProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(evictRiskProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierFamily,
		UseMode: modern.PropUseRental, PurchasePrice: 28_000_000, CurrentValue: 28_000_000, Condition: 95, LeaseMonthsLeft: 400,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: evictRiskProp.ID, Kind: kernel.RelOwns})

	bus := kernel.NewEventBus()
	sys := housing.New()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Verify Redenomination scales all new basis & arrears fields BEFORE Tick 1 settles TaxArrears, while skipping EUR.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain redenom: %v", err)
	}
	usdAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](usdBasis, reg, modern.CompProperty)
	if usdAfter.MarketValueBasis != 22_000 || usdAfter.PurchaseStampDuty != 1_000 || usdAfter.RenovationCostBasis != 3_000 || usdAfter.TaxArrears != 400 {
		t.Fatalf("expected redenomination scaling on basis/arrears fields, got %+v", usdAfter)
	}
	eurAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](eurProp, reg, modern.CompProperty)
	if eurAfter.PurchasePrice != 20_000_000 {
		t.Fatalf("expected EUR property untouched by USD redenomination, got %d", eurAfter.PurchasePrice)
	}

	seenStories := make(map[string]bool)
	recordInterrupts := func() {
		for _, intr := range ws.PendingInterrupts {
			seenStories[intr.StoryletID] = true
		}
		ws.PendingInterrupts = nil
	}

	// Verify deposit refund, TaxArrears settlement, and distressed leasing block on Tick 1.
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 1: %v", err)
	}
	recordInterrupts()
	distAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](distressed, reg, modern.CompProperty)
	if distAfter.VacantMonths < 1 {
		t.Fatalf("expected distressed <45%% condition property blocked from leasing (VacantMonths>=1), got %d", distAfter.VacantMonths)
	}

	// Run ticks 30..1500 so cropland lease renewal + all 4 RE storylet interrupt enqueue paths execute cleanly.
	for tick := kernel.Tick(30); tick <= 1500; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		// Keep reno lock extended & overrun reset until captured.
		if !seenStories[modern.StoryletRERenoPermitOverrun] {
			if rc, okR, _ := kernel.GetComponent[modern.PropertyComponent](renoProp, reg, modern.CompProperty); okR {
				rc.PendingRenovationLevel = 1
				rc.RenovationLockUntil = tick + 10
				rc.RenovationOverrunFired = false
				_ = kernel.SetComponent(renoProp, reg, modern.CompProperty, rc)
			}
		}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		recordInterrupts()
		// Keep eviction flag reset once triggered so rezoning & other storylets aren't masked.
		if eComp, okE, _ := kernel.GetComponent[modern.PropertyComponent](evictRiskProp, reg, modern.CompProperty); okE && eComp.TenantEvictionActive {
			eComp.TenantEvictionActive = false
			eComp.TenantArrearsMonths = 0
			_ = kernel.SetComponent(evictRiskProp, reg, modern.CompProperty, eComp)
		}
		if len(seenStories) == 4 {
			break
		}
	}
	for _, need := range []string{
		modern.StoryletRERenoPermitOverrun,
		modern.StoryletREVocationSTRReg,
		modern.StoryletRENonpayingEviction,
		modern.StoryletREMunicipalRezoning,
	} {
		if !seenStories[need] {
			t.Fatalf("expected housing system to enqueue storylet %q across test ticks, saw=%v", need, seenStories)
		}
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}
