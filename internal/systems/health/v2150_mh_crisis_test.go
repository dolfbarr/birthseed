package health_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/health"
)

func TestV2150SafeMHCrisisClassroomHospitalizationAndWarnings(t *testing.T) {
	t.Parallel()

	ws := kernel.NewWorldState(2150, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 0, 0, 0)
	comps := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(comps)

	cEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cEnt, comps, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: kernel.ReserveCurrency, LifeExpectancy: 79})
	cityEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityEnt, comps, modern.CompCity, modern.CityComponent{CountryID: cEnt.ID, PM25AnnualUgM3: 45, CleanCookingAccessPct: 50, WASHSafeWaterPct: 70, WASHSanitationPct: 60})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 65, "core:stat:stress": 95},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears:                28,
		ResidenceCountryID:      cEnt.ID,
		ResidenceCityID:         cityEnt.ID,
		MHCrisisWarnings:        2,
		UntreatedSevereMHMonths: 5,
	})
	_ = kernel.SetComponent(actor, comps, modern.CompHealth, modern.HealthComponent{
		SocialIsolationMonths: 8,
		Chronics:              []modern.ChronicCondition{{Kind: modern.MHKindDepression, Stage: "undiagnosed", Severity: 0.7}},
	})

	sys := health.New()
	sys.SetContentFilter("classroom")
	ws.Clock.Tick = 12
	ctx := &kernel.TickContext{State: ws, Components: comps, Bus: kernel.NewEventBus()}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("health tick: %v", err)
	}
	if !actor.Alive {
		t.Fatalf("classroom mode must never trigger MH crisis mortality")
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, comps, modern.CompHealth)
	if hc.MedicalLeaveUntilTick <= ws.Clock.Tick {
		t.Fatalf("expected classroom mode protective medical leave hospitalization")
	}
}
