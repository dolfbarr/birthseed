package housing_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/housing"
)

func v450HousingBase(t *testing.T, startYear int, iso3, settTier string) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	cal := kernel.CalendarDef{StartYear: startYear, TicksPerYear: 12}
	res := []kernel.ResourceDef{{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0}}
	ws := kernel.NewWorldState(505, cal, res, 1, 2, 3)

	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:household", Alive: true})
	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:treasury", Alive: true})
	ctry := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:inflation":    0.03,
			"modern:stat:gdp_growth":   0.02,
			"modern:stat:unemployment": 0.06,
		},
	})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:            iso3,
		Region:          "asia",
		Currency:        "usd",
		CPIIndex:        1.0,
		IncomeTaxRate:   0.20,
		HouseholdPoolID: hhPool.ID,
		TreasuryID:      treasury.ID,
		RulingCoalition: modern.CoalitionPopulist,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID:          ctry.ID,
		SettlementTier:     settTier,
		MedianFormalWage:   400_000,
		PropertyIndex:      1.0,
		RentIndex:          1.8,
		HousingVacancyRate: 0.06,
		MonthlyDepthUSD:    50_000_000,
	})
	return ws, reg, ctry.ID, city.ID, hhPool.ID, treasury.ID
}

func TestV450HousingStringRedenomAndPersonLeases(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, hhPoolID, _ := v450HousingBase(t, 1990, "CHN", "urban")
	sys := housing.New()
	if sys.String() != "system(housing)" {
		t.Fatalf("unexpected String(): %s", sys.String())
	}

	bus := kernel.NewEventBus()
	sys.Subscribe(bus)

	// Property with all cost bases and active Development to verify complete redenomination rescaling.
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:              cityID,
		Currency:            "usd",
		PurchasePrice:       1_000_000,
		CurrentValue:        1_200_000,
		MonthlyRent:         10_000,
		TaxArrears:          5_000,
		MarketValueBasis:    1_100_000,
		PurchaseStampDuty:   20_000,
		RenovationCostBasis: 50_000,
		Development: &modern.LandDevState{
			Phase:       modern.LandDevPhasePermitting,
			HardBudget:  400_000,
			SpentSoFar:  100_000,
			MonthlyDraw: 20_000,
		},
	})

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	// Bad payload & factor <= 1 no-op; valid factor 10 rescales all fields.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain: %v", err)
	}
	pc, _, _ := kernel.GetComponent[modern.PropertyComponent](prop, reg, modern.CompProperty)
	if pc.PurchasePrice != 100_000 || pc.TaxArrears != 500 || pc.MarketValueBasis != 110_000 || pc.PurchaseStampDuty != 2_000 || pc.RenovationCostBasis != 5_000 {
		t.Fatalf("unexpected redenom property amounts: %+v", pc)
	}
	if pc.Development.HardBudget != 40_000 || pc.Development.SpentSoFar != 10_000 || pc.Development.MonthlyDraw != 2_000 {
		t.Fatalf("unexpected redenom development amounts: %+v", pc.Development)
	}

	// Set tick to year 1999 (1990 + 9*12 = tick 108) for China danwei privatization interrupt.
	ws.Clock.Tick = 108
	// Dead person & person missing CompPerson skipped.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})

	// Active adult actor living with parents (no living local parent) in 1999 urban China:
	// should receive china_1998 privatization interrupt AND auto-exit HousingParents -> HousingRoommates.
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           25,
		ResidenceCountryID: ctryID,
		ResidenceCityID:    cityID,
		HousingMode:        modern.HousingParents,
	})
	ws.ActiveActorID = actor.ID

	// Person who switched out of HousingRent while holding an active rent lease + deposit -> refunds deposit & deactivates contract.
	leaver := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	cLeave := ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Payer: leaver.ID, Payee: hhPoolID, Resource: "usd", Amount: 100_000, Active: true, ArrearsAmount: 50_000,
	})
	_ = kernel.SetComponent(leaver, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:               30,
		ResidenceCountryID:     ctryID,
		ResidenceCityID:        cityID,
		HousingMode:            modern.HousingOwnedPrimary,
		PrimaryLeaseContractID: cLeave.ID,
		LeaseDepositHeld:       200_000,
	})

	// Person in HousingRent whose LeaseSharedSplitApplied was true, now solo, renewing at ExpiresAt with CommuteZone + Nomad + Populist rent cap.
	renewer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	cRenew := ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Payer: renewer.ID, Payee: hhPoolID, Resource: "usd", Amount: 65_000, Active: true, ExpiresAt: 108,
	})
	_ = kernel.SetComponent(renewer, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:                28,
		ResidenceCountryID:      ctryID,
		ResidenceCityID:         cityID,
		HousingMode:             modern.HousingRent,
		HousingTier:             modern.Tier1BR,
		CommuteZone:             "downtown",
		CommuteMode:             "transit",
		NomadBurnoutActive:      true, // short-stay nomad surcharge (+18%)
		PrimaryLeaseContractID:  cRenew.ID,
		LeaseSharedSplitApplied: true,
	})

	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick: %v", err)
	}

	actorPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if !actorPC.PrivatizationOffered {
		t.Fatal("expected China 1998 privatization offer set")
	}
	if actorPC.HousingMode != modern.HousingRoommates {
		t.Fatalf("expected adult without living local parent moved to HousingRoommates, got %s", actorPC.HousingMode)
	}
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "v2180_housing_privatization_china_1998" {
		t.Fatalf("expected china_1998 privatization interrupt, got %+v", ws.PendingInterrupts)
	}

	leaverPC, _, _ := kernel.GetComponent[modern.PersonComponent](leaver, reg, modern.CompPerson)
	if leaverPC.PrimaryLeaseContractID != 0 || leaverPC.LeaseDepositHeld != 0 {
		t.Fatalf("expected exited lease cleared and deposit refunded, got %+v", leaverPC)
	}
	if ws.Ledger.Balance(leaver.ID, "usd") != 200_000 {
		t.Fatalf("expected 200_000 deposit refund, got %d", ws.Ledger.Balance(leaver.ID, "usd"))
	}
	if ws.Contracts.Get(cLeave.ID).Active {
		t.Fatal("expected exited lease contract deactivated")
	}

	renewPC, _, _ := kernel.GetComponent[modern.PersonComponent](renewer, reg, modern.CompPerson)
	if renewPC.LeaseSharedSplitApplied {
		t.Fatal("expected solo renewer LeaseSharedSplitApplied cleared")
	}
	if renewPC.LeaseLockUntilTick != 120 || ws.Contracts.Get(cRenew.ID).ExpiresAt != 120 {
		t.Fatalf("expected renewed lease extended to tick 120, got lock=%d exp=%d", renewPC.LeaseLockUntilTick, ws.Contracts.Get(cRenew.ID).ExpiresAt)
	}
	// Populist rent-control cap should cap renewed rent at ~(1 + 0.03 + 0.02) * restored solo rent (100_000 -> 105_000).
	if got := ws.Contracts.Get(cRenew.ID).Amount; got != 105_000 {
		t.Fatalf("expected populist rent-control capped amount 105_000, got %d", got)
	}
}

func TestV450HousingPropertiesLifecycleEmergenciesAndLandDev(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, hhPoolID, _ := v450HousingBase(t, 2026, "USA", "metro")
	sys := housing.New()

	owner := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:stress": 10},
		Tags:      map[string]bool{"property_insured": true},
	})
	_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, ResidenceCountryID: ctryID, ResidenceCityID: cityID, HousingMode: modern.HousingOwnedPrimary,
	})
	_ = kernel.SetComponent(owner, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyDIYWoodworking, Skill: 90, Active: true}},
	})
	ws.ActiveActorID = owner.ID
	_ = ws.Ledger.Transfer(0, hhPoolID, owner.ID, "usd", 50_000_000, "seed:owner", true)

	// Guard properties: dead, missing component, missing city, missing country, zero HouseholdPoolID.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	noCityP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(noCityP, reg, modern.CompProperty, modern.PropertyComponent{CityID: 999999})
	noCompCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	noCompCityP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(noCompCityP, reg, modern.CompProperty, modern.PropertyComponent{CityID: noCompCity.ID})
	noCtryCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(noCtryCity, reg, modern.CompCity, modern.CityComponent{CountryID: 888888})
	noCtryP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(noCtryP, reg, modern.CompProperty, modern.PropertyComponent{CityID: noCtryCity.ID})
	zeroPoolCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(zeroPoolCtry, reg, modern.CompCountry, modern.CountryComponent{ISO3: "ZZZ", Currency: "usd"})
	zeroPoolCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(zeroPoolCity, reg, modern.CompCity, modern.CityComponent{CountryID: zeroPoolCtry.ID})
	zeroPoolP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(zeroPoolP, reg, modern.CompProperty, modern.PropertyComponent{CityID: zeroPoolCity.ID})

	// 1. Commercial property with stale OccupiedByBusinessID + completing level-2 renovation (empty SavedUseMode).
	deadBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: false})
	commProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(commProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:                 cityID,
		Currency:               "usd",
		PropertyClass:          modern.PropClassOffice,
		PurchasePrice:          5_000_000,
		CurrentValue:           5_000_000,
		Condition:              60,
		OccupiedByBusinessID:   deadBiz.ID,
		PendingRenovationLevel: 2,
		RenovationLockUntil:    6,
		VacantMonths:           4,
		TaxArrears:             1_000,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: commProp.ID, Kind: kernel.RelOwns})

	// 2. Eviction timeout property (TenantArrearsMonths == 3 -> hits 4 and clears eviction).
	evictProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(evictProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:               cityID,
		Currency:             "usd",
		PropertyClass:        modern.PropClassResidential,
		UseMode:              modern.PropUseRental,
		PurchasePrice:        2_000_000,
		CurrentValue:         2_000_000,
		Condition:            70,
		TenantEvictionActive: true,
		TenantArrearsMonths:  3,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: evictProp.ID, Kind: kernel.RelOwns})

	// 3. Distressed unrepaired rental (Condition < 45) forces VacantMonths >= 1.
	distressedProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(distressedProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:             cityID,
		Currency:           "usd",
		PropertyClass:      modern.PropClassResidential,
		UseMode:            modern.PropUseRental,
		PurchasePrice:      1_500_000,
		CurrentValue:       1_500_000,
		Condition:          35,
		DistressedPurchase: true,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: distressedProp.ID, Kind: kernel.RelOwns})

	// 4. Short-term rental in peak summer month (month 7) & vacation property without agency.
	strProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(strProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:        cityID,
		Currency:      "usd",
		PropertyClass: modern.PropClassResidential,
		UseMode:       modern.PropUseShortTermRental,
		PurchasePrice: 3_000_000,
		CurrentValue:  3_000_000,
		Condition:     85,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: strProp.ID, Kind: kernel.RelOwns})

	vacProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(vacProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:        cityID,
		Currency:      "usd",
		PropertyClass: modern.PropClassResidential,
		UseMode:       modern.PropUseVacation,
		PurchasePrice: 2_500_000,
		CurrentValue:  2_500_000,
		Condition:     90,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: vacProp.ID, Kind: kernel.RelOwns})

	// 5. Cropland property with MonthlyRent=0 and VacantMonths=1 to exercise agri quote, commodity cycle, and leasing.
	cropProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(cropProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:          cityID,
		Currency:        "usd",
		PropertyClass:   modern.PropClassLandAgri,
		PropertyTier:    modern.LandGradeCropland,
		UseMode:         modern.PropUseRental,
		PurchasePrice:   4_000_000,
		CurrentValue:    4_000_000,
		Condition:       90,
		VacantMonths:    1,
		ManagedByAgency: true,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: cropProp.ID, Kind: kernel.RelOwns})

	// 6. Multifamily property with MonthlyRent=0, Condition < 50, under ShockHousingBust.
	mrPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:macro_regime", Alive: true})
	_ = kernel.SetComponent(mrPool, reg, modern.CompMacroRegime, modern.MacroRegimeComponent{
		ActiveShocks: []modern.ActiveMacroShock{
			{ID: "hb", Kind: modern.ShockHousingBust, Severity: 1.0, StartTick: 0, EndTick: 50, AffectedCountries: []kernel.EntityID{ctryID}},
			{ID: "en", Kind: modern.ShockEnergy, Severity: 1.0, StartTick: 0, EndTick: 50, AffectedCountries: []kernel.EntityID{ctryID}},
		},
	})
	mfProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(mfProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:        cityID,
		Currency:      "usd",
		PropertyClass: modern.PropClassMultifamily,
		UseMode:       modern.PropUseRental,
		TotalUnits:    6,
		PurchasePrice: 8_000_000,
		CurrentValue:  8_000_000,
		Condition:     45,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: mfProp.ID, Kind: kernel.RelOwns})

	// 7. Land development: poor owner causes funding shortfall pause, then completes into commercial office during recession.
	poorOwner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(poorOwner, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	devProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(devProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:        cityID,
		Currency:      "usd",
		PropertyClass: modern.PropClassLandAgri,
		PropertyTier:  modern.LandGradeCropland,
		PurchasePrice: 2_000_000,
		CurrentValue:  2_000_000,
		Development: &modern.LandDevState{
			Phase:        modern.LandDevPhaseConstruction,
			PhaseEndTick: 7,
			TargetClass:  modern.PropClassOffice,
			HardBudget:   1_000_000,
			MonthlyDraw:  50_000,
		},
	})
	ws.Graph.Add(kernel.Relation{From: poorOwner.ID, To: devProp.ID, Kind: kernel.RelOwns})

	// 8. Owner-occupied primary home aged 200 months to trigger Weibull owner-home emergency path over a few ticks.
	primaryHome := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(primaryHome, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:        cityID,
		Currency:      "usd",
		PropertyClass: modern.PropClassResidential,
		UseMode:       modern.PropUsePrimary,
		IsPrimary:     true,
		PurchasePrice: 3_000_000,
		CurrentValue:  3_000_000,
		Condition:     62,
		AcquiredTick:  0,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: primaryHome.ID, Kind: kernel.RelOwns})

	// Tick 6 (month 7 = peak summer, also tick%6==0 for dev overrun check).
	ws.Clock.Tick = 6
	ctx := &kernel.TickContext{State: ws, Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 6: %v", err)
	}

	// Verify commercial renovation completion, stale business cleanup, and arrears repayment.
	cPC, _, _ := kernel.GetComponent[modern.PropertyComponent](commProp, reg, modern.CompProperty)
	if cPC.OccupiedByBusinessID != 0 {
		t.Fatalf("expected stale OccupiedByBusinessID cleared, got %d", cPC.OccupiedByBusinessID)
	}
	if cPC.RenovationLevel != 2 || cPC.Condition < 99.0 || cPC.UseMode != modern.PropUseCommercialRent || cPC.TaxArrears != 0 {
		t.Fatalf("unexpected commercial renovation completion state: %+v", cPC)
	}
	// Verify eviction timeout cleared and condition penalized.
	ePC, _, _ := kernel.GetComponent[modern.PropertyComponent](evictProp, reg, modern.CompProperty)
	if ePC.TenantEvictionActive || ePC.VacantMonths != 2 || ePC.Condition >= 65.0 {
		t.Fatalf("expected eviction 4m timeout cleared with vacant=2 & cond drop, got %+v", ePC)
	}
	// Verify distressed property stayed vacant.
	dPC, _, _ := kernel.GetComponent[modern.PropertyComponent](distressedProp, reg, modern.CompProperty)
	if dPC.VacantMonths < 1 {
		t.Fatalf("expected distressed property VacantMonths >= 1, got %d", dPC.VacantMonths)
	}
	// Verify poor owner funding shortfall extended PhaseEndTick by 1 (7 -> 8).
	devPC, _, _ := kernel.GetComponent[modern.PropertyComponent](devProp, reg, modern.CompProperty)
	if devPC.Development == nil || devPC.Development.PhaseEndTick != 8 {
		t.Fatalf("expected funding shortfall to push PhaseEndTick to 8, got %+v", devPC.Development)
	}
	// Fund poor owner, set recession GDP < 0, and advance to tick 8 to complete commercial development.
	_ = ws.Ledger.Transfer(6, hhPoolID, poorOwner.ID, "usd", 5_000_000, "seed:poor_owner", true)
	ws.Entities.Get(ctryID).BaseStats["modern:stat:gdp_growth"] = -0.02
	// Advance across ticks 7..36 (covers off-peak STR month 2, crop leasing, primary home Weibull emergencies, and dev completion).
	for tick := kernel.Tick(7); tick <= 36; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d: %v", tick, err)
		}
	}
	devDone, _, _ := kernel.GetComponent[modern.PropertyComponent](devProp, reg, modern.CompProperty)
	if devDone.Development != nil || devDone.PropertyClass != modern.PropClassOffice || devDone.UseMode != modern.PropUseCommercialRent {
		t.Fatalf("expected completed commercial office development, got %+v", devDone)
	}
	mfAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](mfProp, reg, modern.CompProperty)
	if mfAfter.OccupiedUnits <= 0 || mfAfter.OccupiedUnits > mfAfter.TotalUnits {
		t.Fatalf("expected valid multifamily occupancy, got %d/%d", mfAfter.OccupiedUnits, mfAfter.TotalUnits)
	}
}

func TestV450HousingWeibullEmergenciesOverrunsAndCommercialLeases(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, hhPoolID, _ := v450HousingBase(t, 2026, "USA", "metro")
	sys := housing.New()

	// Owner with DIY woodworking hobby and property insurance.
	owner := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:stress": 10},
		Tags:      map[string]bool{"property_insured": true},
	})
	_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 45, ResidenceCountryID: ctryID, ResidenceCityID: cityID, HousingMode: modern.HousingOwnedPrimary,
	})
	_ = kernel.SetComponent(owner, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyDIYWoodworking, Skill: 90, Active: true}},
	})
	ws.ActiveActorID = owner.ID
	_ = ws.Ledger.Transfer(0, hhPoolID, owner.ID, "usd", 200_000_000, "seed:owner", true)

	// Shared housing renewal: spouse living in same city triggers sharedRenew split at lease expiry.
	renter := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	cShared := ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Payer: renter.ID, Payee: hhPoolID, Resource: "usd", Amount: 200_000, Active: true, ExpiresAt: 360,
	})
	_ = kernel.SetComponent(renter, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: ctryID, ResidenceCityID: cityID, HousingMode: modern.HousingRent,
		HousingTier: modern.Tier1BR, PrimaryLeaseContractID: cShared.ID,
	})
	_ = kernel.SetComponent(spouse, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: ctryID, ResidenceCityID: cityID, HousingMode: modern.HousingRent,
	})
	ws.Graph.Add(kernel.Relation{From: renter.ID, To: spouse.ID, Kind: kernel.RelSpouse})

	// High-inflation + ShockEnergy environment for construction overruns & commercial turnover.
	ws.Entities.Get(ctryID).BaseStats["modern:stat:inflation"] = 0.09
	ws.Entities.Get(ctryID).BaseStats["modern:stat:unemployment"] = 0.14
	mrPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:macro_regime", Alive: true})
	_ = kernel.SetComponent(mrPool, reg, modern.CompMacroRegime, modern.MacroRegimeComponent{
		ActiveShocks: []modern.ActiveMacroShock{
			{ID: "en", Kind: modern.ShockEnergy, Severity: 1.0, StartTick: 0, EndTick: 600, AffectedCountries: []kernel.EntityID{ctryID}},
		},
	})

	// 1. Live business occupying commercial property with Headcount > CapacityHeadcount (triggers stale premises clearing).
	overcrowdedBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	staleCommProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(overcrowdedBiz, reg, modern.CompFirm, modern.FirmComponent{
		PremisesPropertyID: staleCommProp.ID, Headcount: 50,
	})
	_ = kernel.SetComponent(staleCommProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:               cityID,
		Currency:             "usd",
		PropertyClass:        modern.PropClassOffice,
		PurchasePrice:        4_000_000,
		CurrentValue:         4_000_000,
		Condition:            80,
		CapacityHeadcount:    10,
		OccupiedByBusinessID: overcrowdedBiz.ID,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: staleCommProp.ID, Kind: kernel.RelOwns})

	// 2. Primary & rental properties completing renovation with empty SavedUseMode.
	primReno := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(primReno, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: cityID, Currency: "usd", PropertyClass: modern.PropClassResidential, IsPrimary: true,
		PurchasePrice: 2_000_000, CurrentValue: 2_000_000, Condition: 70, PendingRenovationLevel: 1, RenovationLockUntil: 360,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: primReno.ID, Kind: kernel.RelOwns})

	rentReno := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(rentReno, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: cityID, Currency: "usd", PropertyClass: modern.PropClassResidential, IsPrimary: false,
		PurchasePrice: 2_000_000, CurrentValue: 2_000_000, Condition: 70, PendingRenovationLevel: 1, RenovationLockUntil: 360,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: rentReno.ID, Kind: kernel.RelOwns})

	// 3. Long-running construction project to guarantee hitting 20% half-year overrun check.
	overrunProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(overrunProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: cityID, Currency: "usd", PropertyClass: modern.PropClassLandAgri, PropertyTier: modern.LandGradeCropland,
		PurchasePrice: 3_000_000, CurrentValue: 3_000_000,
		Development: &modern.LandDevState{
			Phase: modern.LandDevPhaseConstruction, PhaseEndTick: 600, TargetClass: modern.PropClassOffice,
			HardBudget: 2_000_000, MonthlyDraw: 10_000,
		},
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: overrunProp.ID, Kind: kernel.RelOwns})

	// 4. Aged low-value primary home (Condition 58, AcquiredTick 0) & aged rental (Condition 40) to trigger both Weibull emergency paths.
	agedPrimary := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(agedPrimary, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: cityID, Currency: "usd", PropertyClass: modern.PropClassResidential, UseMode: modern.PropUsePrimary, IsPrimary: true,
		PurchasePrice: 500_000, CurrentValue: 500_000, Condition: 62, AcquiredTick: 0,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: agedPrimary.ID, Kind: kernel.RelOwns})

	agedRental := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(agedRental, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: cityID, Currency: "usd", PropertyClass: modern.PropClassResidential, UseMode: modern.PropUseRental,
		PurchasePrice: 1_500_000, CurrentValue: 1_500_000, Condition: 40, AcquiredTick: 0, LeaseMonthsLeft: 12,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: agedRental.ID, Kind: kernel.RelOwns})

	// 5. Commercial office rental & agri land with high RentAskMult to exercise fill failure, commercial lease assignment, and turnover.
	officeRent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(officeRent, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: cityID, Currency: "usd", PropertyClass: modern.PropClassOffice, UseMode: modern.PropUseCommercialRent,
		PurchasePrice: 4_000_000, CurrentValue: 4_000_000, Condition: 80, RentAskMult: 1.15, VacantMonths: 1,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: officeRent.ID, Kind: kernel.RelOwns})

	landRent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(landRent, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: cityID, Currency: "usd", PropertyClass: modern.PropClassLandAgri, PropertyTier: modern.LandGradeTimberland, UseMode: modern.PropUseRental,
		PurchasePrice: 4_000_000, CurrentValue: 4_000_000, Condition: 90, LeaseMonthsLeft: 0,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: landRent.ID, Kind: kernel.RelOwns})

	// 6. Property owned by person without CompPerson to exercise payerFXContext fallback.
	bareOwner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = ws.Ledger.Transfer(0, hhPoolID, bareOwner.ID, "usd", 5_000_000, "seed:bare", true)
	bareProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(bareProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: cityID, Currency: "usd", PropertyClass: modern.PropClassResidential, UseMode: modern.PropUsePrimary, IsPrimary: true,
		PurchasePrice: 1_000_000, CurrentValue: 1_000_000, Condition: 80,
	})
	ws.Graph.Add(kernel.Relation{From: bareOwner.ID, To: bareProp.ID, Kind: kernel.RelOwns})

	ctx := &kernel.TickContext{State: ws, Components: reg}
	sawRepairChronicle := false
	for tick := kernel.Tick(360); tick <= 460; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ctx.NewChronicle = nil
		// Keep agedPrimary >= 58 so isOwnerHome remains true across ticks.
		if ap, ok, _ := kernel.GetComponent[modern.PropertyComponent](agedPrimary, reg, modern.CompProperty); ok && ap.Condition < 58 {
			ap.Condition = 62
			_ = kernel.SetComponent(agedPrimary, reg, modern.CompProperty, ap)
		}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d: %v", tick, err)
		}
		for _, ch := range ctx.NewChronicle {
			if ch.Text.Key == "modern.chron.property_repair" {
				sawRepairChronicle = true
			}
		}
	}

	if !sawRepairChronicle {
		t.Fatal("expected Weibull emergency repair chronicle over 100 ticks on aged properties")
	}
	sc, _, _ := kernel.GetComponent[modern.PropertyComponent](staleCommProp, reg, modern.CompProperty)
	if sc.OccupiedByBusinessID != 0 {
		t.Fatalf("expected overcrowded business cleared from commercial premises, got %d", sc.OccupiedByBusinessID)
	}
	pr, _, _ := kernel.GetComponent[modern.PropertyComponent](primReno, reg, modern.CompProperty)
	if pr.UseMode != modern.PropUsePrimary || !pr.IsPrimary {
		t.Fatalf("expected primary renovation default restore to PropUsePrimary, got %+v", pr)
	}
	rr, _, _ := kernel.GetComponent[modern.PropertyComponent](rentReno, reg, modern.CompProperty)
	if rr.UseMode != modern.PropUseRental || rr.IsPrimary {
		t.Fatalf("expected rental renovation default restore to PropUseRental, got %+v", rr)
	}
	ov, _, _ := kernel.GetComponent[modern.PropertyComponent](overrunProp, reg, modern.CompProperty)
	if ov.Development == nil || ov.Development.OverrunCount == 0 {
		t.Fatalf("expected at least one construction overrun under high inflation + energy shock, got %+v", ov.Development)
	}
	rPC, _, _ := kernel.GetComponent[modern.PersonComponent](renter, reg, modern.CompPerson)
	if !rPC.LeaseSharedSplitApplied {
		t.Fatal("expected LeaseSharedSplitApplied set on shared-partner lease renewal")
	}
}
