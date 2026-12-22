package macro_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/macro"
)

func TestV2150HistoricalScarsDecayAndRegionalWars(t *testing.T) {
	t.Parallel()

	cal := kernel.DefaultMonthlyCalendar()
	cal.StartYear = 2024
	ws := kernel.NewWorldState(2150, cal, []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
		{ID: "modern:ccy:uah", Symbol: "₴", BaseFX: 40.0},
	}, 0, 0, 0)
	comps := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(comps)

	cUSA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{"modern:stat:stability": 80, "modern:stat:inflation": 0.03}})
	cUKR := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{"modern:stat:stability": 55, "modern:stat:inflation": 0.06}})
	_ = kernel.SetComponent(cUSA, comps, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: kernel.ReserveCurrency})
	_ = kernel.SetComponent(cUKR, comps, modern.CompCountry, modern.CountryComponent{ISO3: "UKR", Currency: "modern:ccy:uah"})

	scar := ws.Graph.Add(kernel.Relation{From: cUSA.ID, To: cUKR.ID, Kind: kernel.RelHistoricalScar, Symmetric: true, Strength: -0.40})
	ws.Graph.Add(kernel.Relation{From: cUSA.ID, To: cUKR.ID, Kind: kernel.RelTradePact, Symmetric: true, Strength: 0.55})

	// Advance to quarter boundary (tick 3).
	ws.Clock.Tick = 3
	sys := macro.New()
	ctx := &kernel.TickContext{State: ws, Components: comps, Bus: kernel.NewEventBus()}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("macro tick: %v", err)
	}
	if ws.Graph.Get(scar.ID).Strength <= -0.40 {
		t.Fatalf("expected negative scar to heal slightly under trade pact, got %v", ws.Graph.Get(scar.ID).Strength)
	}
	ukrCC, _, _ := kernel.GetComponent[modern.CountryComponent](cUKR, comps, modern.CompCountry)
	if ukrCC.ActiveWarKind != "rus_ukr_war" {
		t.Fatalf("expected UKR active historical war rus_ukr_war in 2024, got %q", ukrCC.ActiveWarKind)
	}
}
