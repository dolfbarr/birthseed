package simlod_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/simlod"
)

func TestV0162SimLODHydratesPensionPolicyFields(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(1624, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: simlod.PoolDefID, Alive: true})
	_ = kernel.SetComponent(pool, reg, modern.CompSimLOD, modern.SimLODComponent{
		Countries: []modern.SimLODCountry{
			{ISO3: "USA", NameEN: "United States", CurrencyCode: "USD", BaseFX: 1.0, GDPPerCapitaUSD: 85000},
			{ISO3: "SGP", NameEN: "Singapore", CurrencyCode: "USD", BaseFX: 1.0, GDPPerCapitaUSD: 88000},
		},
	})

	sys := simlod.New()
	ws.Clock.Tick = 1
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("simlod Tick: %v", err)
	}
	comp, _, _ := kernel.GetComponent[modern.SimLODComponent](pool, reg, modern.CompSimLOD)
	if comp.Countries[0].WrapperArch != modern.WrapperVoluntaryTaxDeferred || comp.Countries[0].StatRetireAge != 67 || comp.Countries[0].WrapperAnnualCapUSD != 3_200_000 {
		t.Fatalf("unexpected hydrated USA pension fields: %+v", comp.Countries[0])
	}
	if comp.Countries[1].WrapperArch != modern.WrapperMandatoryProvident || comp.Countries[1].WrapperKey != "modern.ret.sgp_cpf" {
		t.Fatalf("unexpected hydrated SGP pension fields: %+v", comp.Countries[1])
	}
}
