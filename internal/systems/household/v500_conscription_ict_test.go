package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func TestV500ConscriptionReserveICTRecall(t *testing.T) {
	t.Parallel()
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(500301, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "sgd", Symbol: "S$", BaseFX: 1.35},
	}, 1, 2, 3)

	sgp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(sgp, reg, modern.CompCountry, modern.CountryComponent{ISO3: "SGP", Currency: "sgd"})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: sgp.ID, MedianFormalWage: 500_000})

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 10},
	})
	ws.ActiveActorID = actor.ID
	pc := modern.PersonComponent{
		AgeYears:             26,
		BiologicalSex:        modern.BioSexMale,
		CitizenshipCountryID: sgp.ID,
		ResidenceCountryID:   sgp.ID,
		ResidenceCityID:      city.ID,
		Conscription: modern.ConscriptionState{
			Status:      modern.ConscriptionStatusCompleted,
			CountryISO3: "SGP",
		},
	}
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](sgp, reg, modern.CompCountry)
	ci, _, _ := kernel.GetComponent[modern.CityComponent](city, reg, modern.CompCity)

	ws.Clock.Tick = 24
	ctx := &kernel.TickContext{State: ws, Components: reg, Bus: kernel.NewEventBus()}
	household.ProcessConscriptionBirthdayWithSafety(ctx, actor, &pc, ci, cc, true, false)
	if pc.Conscription.ReserveICTCount != 1 {
		t.Fatalf("expected SGP ReserveICTCount == 1, got %d", pc.Conscription.ReserveICTCount)
	}
}
