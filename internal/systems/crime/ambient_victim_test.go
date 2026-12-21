package crime_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/crime"
)

func TestAmbientCrimeVictimizationPropertyAndViolent(t *testing.T) {
	t.Parallel()

	runCase := func(t *testing.T, propRate, violentRate float64) (chronCount int, cashAfter kernel.Amount, hpAfter, stAfter float64) {
		t.Helper()
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(11, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)
		hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		cEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
		_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, modern.CountryComponent{
			ISO3:                      "USA",
			Currency:                  "usd",
			HouseholdPoolID:           hh.ID,
			PropertyVictimizationRate: propRate,
			ViolentVictimizationRate:  violentRate,
		})
		cityEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(cityEnt, reg, modern.CompCity, modern.CityComponent{
			CountryID:        cEnt.ID,
			MedianFormalWage: 400_000,
		})
		actor := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			Alive: true,
			BaseStats: map[kernel.StatID]float64{
				"core:stat:health": 90,
				"core:stat:stress": 20,
			},
		})
		ws.ActiveActorID = actor.ID
		ws.StoryletCooldowns = map[string]kernel.Tick{}
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears:           25,
			ResidenceCountryID: cEnt.ID,
			ResidenceCityID:    cityEnt.ID,
			LegalStatus:        modern.LegalStatusClean,
			LifestyleTier:      modern.LifestyleLuxury,
		})
		_ = ws.Ledger.Mint(0, actor.ID, "usd", 500_000, "init")

		sys := crime.New(0)
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
		for range 120 {
			if err := sys.Tick(ctx); err != nil {
				t.Fatalf("crime tick: %v", err)
			}
			ws.Clock.Tick++
		}
		return len(ws.Chronicle), ws.Ledger.Balance(actor.ID, "usd"), actor.BaseStats["core:stat:health"], actor.BaseStats["core:stat:stress"]
	}

	cProp, cashProp, _, stProp := runCase(t, 0.9999, 0)
	if cProp == 0 || cashProp >= 500_000 || stProp <= 20 {
		t.Fatalf("expected property theft event with cash loss & stress bump, got chron=%d cash=%d stress=%.1f", cProp, cashProp, stProp)
	}
	cViol, _, hpViol, stViol := runCase(t, 0, 0.9999)
	if cViol == 0 || hpViol >= 90 || stViol <= 20 {
		t.Fatalf("expected violent victimization event with health drop & stress bump, got chron=%d hp=%.1f stress=%.1f", cViol, hpViol, stViol)
	}
}
