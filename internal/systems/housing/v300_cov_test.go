package housing

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestHousingRedenominateAndLeaseLifecyclePaths(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(20263010, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "rub", Symbol: "RUB", BaseFX: 1.0},
	}, 1, 2, 3)
	bus := kernel.NewEventBus()
	sys := New()
	sys.Subscribe(bus)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{"modern:stat:inflation": 0.04}})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:            "RUS",
		Currency:        "rub",
		CPIIndex:        1.0,
		HouseholdPoolID: hh.ID,
		RulingCoalition: modern.CoalitionPopulist,
	})
	ws.Ledger.FXRates["rub"] = 1.0
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID:        cty.ID,
		MedianFormalWage: 200_000,
		RentIndex:        1.2,
		PropertyIndex:    1.1,
		SettlementTier:   "major",
	})

	// 1. Property with Development + all monetary fields scaled on redenomination.
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:              city.ID,
		Currency:            "rub",
		PurchasePrice:       10_000_000,
		CurrentValue:        12_000_000,
		MonthlyRent:         150_000,
		TaxArrears:          50_000,
		MarketValueBasis:    11_000_000,
		PurchaseStampDuty:   300_000,
		RenovationCostBasis: 400_000,
		Development: &modern.LandDevState{
			HardBudget:  5_000_000,
			SpentSoFar:  2_000_000,
			MonthlyDraw: 500_000,
		},
	})

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	// Ignore invalid payload / factor <= 1 safely.
	_ = sys.onRedenominate(ctx, kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "rub", Factor: 1}})
	bus.Emit(kernel.Event{
		Type:    modern.EventCurrencyRedenominated,
		Tick:    ws.Clock.Tick,
		Payload: modern.CurrencyRedenominatedPayload{Currency: "rub", Factor: 1000},
	})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("drain redenomination: %v", err)
	}
	gotProp, _, _ := kernel.GetComponent[modern.PropertyComponent](prop, reg, modern.CompProperty)
	if gotProp.PurchasePrice != 10_000 || gotProp.Development.HardBudget != 5_000 || gotProp.Development.SpentSoFar != 2_000 || gotProp.Development.MonthlyDraw != 500 {
		t.Fatalf("redenomination did not scale property development: %+v dev=%+v", gotProp, gotProp.Development)
	}

	// 2. Adult in HousingParents with no living parent auto-exits to HousingRoommates;
	// 1991 USSR privatization interrupt fires when StartYear < 2000.
	ws.Clock.Calendar.StartYear = 1970
	ws.Clock.Tick = 252 // year 1991
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           21,
		ResidenceCountryID: cty.ID,
		ResidenceCityID:    city.ID,
		HousingMode:        modern.HousingParents,
	})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick privatization + parents exit: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcAfter.HousingMode != modern.HousingRoommates || !pcAfter.PrivatizationOffered {
		t.Fatalf("expected HousingRoommates & PrivatizationOffered, got %+v", pcAfter)
	}

	// 3. Active lease: dynamic spousal rent split -> unsplitting -> annual renewal with populist rent cap -> deposit refund on mode change.
	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(spouse, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 22, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
	})
	spRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 80})

	lease := ws.Contracts.Add(kernel.Contract{
		Kind:      "rent",
		Direction: kernel.DirectionOutflow,
		Payer:     actor.ID,
		Payee:     hh.ID,
		Resource:  "rub",
		Amount:    100_000,
		Active:    true,
		ExpiresAt: ws.Clock.Tick + 2,
	})
	ws.Contracts.RebuildIndexes()
	pcAfter.HousingMode = modern.HousingRent
	pcAfter.PrimaryLeaseContractID = lease.ID
	pcAfter.LeaseDepositHeld = 200_000
	pcAfter.CommuteZone = modern.ZoneSuburb
	pcAfter.CommuteMode = modern.CommuteTransit
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcAfter)

	// Tick 1: spousal split applied (-35%).
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick lease split: %v", err)
	}
	if lease.Amount != 65_000 {
		t.Fatalf("expected spousal split 65_000, got %d", lease.Amount)
	}

	// Remove spouse -> unsplits rent back up.
	ws.Graph.Remove(spRel.ID)
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick lease unsplit: %v", err)
	}
	if lease.Amount <= 65_000 {
		t.Fatalf("expected unsplitted rent > 65_000, got %d", lease.Amount)
	}

	// Advance to lease expiry -> triggers annual renewal + populist coalition rent-control cap.
	ws.Clock.Tick = lease.ExpiresAt
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick lease renewal: %v", err)
	}
	if lease.ExpiresAt <= ws.Clock.Tick {
		t.Fatalf("expected lease renewal to extend ExpiresAt, got %d", lease.ExpiresAt)
	}

	// Switch off HousingRent -> cancels lease and refunds LeaseDepositHeld.
	pcMode, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcMode.HousingMode = modern.HousingOwnedPrimary
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcMode)
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick lease refund: %v", err)
	}
	if lease.Active || ws.Ledger.Balance(actor.ID, "rub") < 200_000 {
		t.Fatalf("expected lease canceled and deposit refunded, active=%v bal=%d", lease.Active, ws.Ledger.Balance(actor.ID, "rub"))
	}
}
