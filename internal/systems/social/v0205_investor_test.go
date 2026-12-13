package social_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/social"
)

func TestV0205SocialInvestorSpawningForFoundationAndHNW(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(20503, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd"})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, Population: 8_000_000, MedianFormalWage: 500_000,
	})

	player := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = player.ID
	_ = kernel.SetComponent(player, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 36, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		Foundation: &modern.PrivateFoundationAccount{ID: "f1", Currency: "usd"},
	})
	_ = ws.Ledger.Mint(0, player.ID, "usd", 50_000_000, "hnw_cash")

	sys := social.New(0)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	for tk := kernel.Tick(1); tk <= 60; tk++ {
		ws.Clock.Tick = tk
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d: %v", tk, err)
		}
		if len(ws.Graph.Outgoing(player.ID, kernel.RelInvestor)) > 0 {
			return
		}
	}
	t.Fatal("expected RelInvestor contact to spawn for Foundation / HNW actor without active business")
}
