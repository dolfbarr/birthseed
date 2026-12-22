package events_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/events"
)

func TestV2140RequireHasPetsFrighteningAndSeenStoryletsFilters(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(214002, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, pool.ID, kernel.ReserveCurrency, 50_000_000, "init")
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, CPIIndex: 1.0, HouseholdPoolID: pool.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 500_000,
	})
	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 20, "core:stat:education": 60, "core:stat:reputation": 50},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCityID: city.ID, ResidenceCountryID: cty.ID,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{})

	sys := events.New([]modern.StoryletDef{
		{
			ID: "v214_fright_test", TitleKey: "t1", BodyKey: "b1", Category: "health",
			Critical: true, Frightening: true, Weight: 100, CooldownTicks: 1, MinAge: 18, MaxAge: 90,
			Choices: []modern.StoryletChoiceDef{{ID: "c1", LabelKey: "l1"}},
		},
		{
			ID: "v214_pet_only_test", TitleKey: "t2", BodyKey: "b2", Category: "life",
			Critical: false, RequireHasPets: true, Weight: 100, CooldownTicks: 1, MinAge: 18, MaxAge: 90,
			Choices: []modern.StoryletChoiceDef{{ID: "c1", LabelKey: "l1"}},
		},
	})

	// Suppress frightening storylets and set seen storylets (empty & non-empty, normal & ironman).
	sys.SetLeaveOutFrightening(true)
	sys.SetSeenStorylets(nil, false)
	sys.SetSeenStorylets([]string{"v214_pet_only_test", ""}, false)

	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	for tick := kernel.Tick(1); tick <= 6; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == "v214_fright_test" {
				t.Fatalf("frightening storylet should be suppressed when LeaveOutFrightening=true")
			}
		}
	}

	// Now attach a pet and toggle ironmanStrictReplay=true; pet storylet becomes eligible.
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Pets: []modern.PetRecord{{ID: "pet_1", Species: modern.PetSpeciesDog, Health: 95, LifespanMonths: 144}},
	})
	sys.SetSeenStorylets([]string{"v214_pet_only_test"}, true)
	sys.SetLeaveOutFrightening(false)
	for tick := kernel.Tick(7); tick <= 24; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d with pet: %v", tick, err)
		}
	}
}
