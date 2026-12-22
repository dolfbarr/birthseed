package household

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2140TemperamentGiftDiscoveryDreamFulfillmentAndMetrics(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(214003, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, pool.ID, kernel.ReserveCurrency, 100_000_000, "init")
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, CPIIndex: 1.0, HouseholdPoolID: pool.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 500_000,
	})

	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 34, ResidenceCityID: city.ID, ResidenceCountryID: cty.ID,
		Traits: []string{"extroverted", "disciplined"},
	})
	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10, "core:stat:education": 40, "core:stat:reputation": 30},
	})
	ws.ActiveActorID = actor.ID
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 85})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 5, ResidenceCityID: city.ID, ResidenceCountryID: cty.ID,
		ChildhoodGifts: []string{modern.ChildhoodGiftMusicalEar, modern.ChildhoodGiftNumberSense},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{})

	sys := New().WithCatalog([]modern.CareerDef{
		{ID: "car_creative_3", TrackID: "creative", Rung: 3},
		{ID: "car_stem_3", TrackID: "stem", Rung: 3},
		{ID: "car_economics_3", TrackID: "economics", Rung: 3},
		{ID: "car_humanities_3", TrackID: "humanities", Rung: 3},
		{ID: "car_trades_3", TrackID: "trades", Rung: 3},
		{ID: "car_athletics_3", TrackID: "athletics", Rung: 3},
		{ID: "car_medicine_3", TrackID: "medicine", Rung: 3},
		{ID: "car_law_3", TrackID: "law", Rung: 3},
	}, nil)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Run through ages 5..14 to trigger emergent Age-5 temperament, childhood dream, and Fog-of-Discovery gifts.
	for tick := kernel.Tick(1); tick <= 108; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pc.Temperament == nil || !pc.Temperament.Emerged || len(pc.Traits) == 0 {
		t.Fatalf("expected emerged temperament & traits, got temp=%+v traits=%v", pc.Temperament, pc.Traits)
	}
	if pc.ChildhoodDreamTrack == "" {
		t.Fatalf("expected ChildhoodDreamTrack assigned during ages 6..10")
	}
	if pc.LifetimeMetrics == nil || pc.LifetimeMetrics.BooksRead == 0 {
		t.Fatalf("expected LifetimeMetrics populated, got %+v", pc.LifetimeMetrics)
	}

	// Simulate Rung >= 3 career in ChildhoodDreamTrack to verify dream fulfillment anchor.
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: pool.ID, CareerDefID: "car_" + pc.ChildhoodDreamTrack + "_3", TrackID: pc.ChildhoodDreamTrack, Rung: 3,
	})
	ws.Clock.Tick = 120
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("fulfillment tick: %v", err)
	}
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if !pc2.ChildhoodDreamFulfilled {
		t.Fatalf("expected ChildhoodDreamFulfilled=true after reaching Rung 3 in %q", pc.ChildhoodDreamTrack)
	}
}
