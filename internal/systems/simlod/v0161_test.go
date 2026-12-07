package simlod_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/simlod"
)

func TestV0161SimLODHydratesWelfareTier(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(1620, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: simlod.PoolDefID, Alive: true})
	_ = kernel.SetComponent(pool, reg, modern.CompSimLOD, modern.SimLODComponent{
		Countries: []modern.SimLODCountry{
			{ISO3: "SWE", NameEN: "Sweden", CurrencyCode: "USD", BaseFX: 1.0, GDPPerCapitaUSD: 56000},
			{ISO3: "SGP", NameEN: "Singapore", CurrencyCode: "USD", BaseFX: 1.0, GDPPerCapitaUSD: 84000},
		},
	})

	sys := simlod.New()
	ws.Clock.Tick = 1
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("simlod Tick: %v", err)
	}
	comp, _, _ := kernel.GetComponent[modern.SimLODComponent](pool, reg, modern.CompSimLOD)
	if comp.Countries[0].WelfareTier != modern.WelfareStrongNordicEU || comp.Countries[1].WelfareTier != modern.WelfareProvidentCityState {
		t.Fatalf("unexpected hydrated WelfareTiers: SWE=%q SGP=%q", comp.Countries[0].WelfareTier, comp.Countries[1].WelfareTier)
	}
}
