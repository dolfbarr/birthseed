package modern_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestStorytellerConfigLiquidAndNetWorthAndForeignCity(t *testing.T) {
	t.Parallel()

	calm := modern.StorytellerConfigFor(modern.PresetCalm)
	bal := modern.StorytellerConfigFor("")
	intense := modern.StorytellerConfigFor(modern.PresetIntense)
	if calm.NarrativeGapTicks <= bal.NarrativeGapTicks || intense.NarrativeGapTicks >= bal.NarrativeGapTicks {
		t.Fatalf("unexpected narrative gap ordering: calm=%d bal=%d intense=%d", calm.NarrativeGapTicks, bal.NarrativeGapTicks, intense.NarrativeGapTicks)
	}
	if calm.OppNormalSpawnChance >= bal.OppNormalSpawnChance || intense.OppNormalSpawnChance <= bal.OppNormalSpawnChance {
		t.Fatalf("unexpected opp spawn chance ordering: calm=%v bal=%v intense=%v", calm.OppNormalSpawnChance, bal.OppNormalSpawnChance, intense.OppNormalSpawnChance)
	}

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(7, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.90},
	}, 1, 2, 3)

	usa := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd"})
	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "eur"})
	nyc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(nyc, reg, modern.CompCity, modern.CityComponent{CountryID: usa.ID})
	berlin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(berlin, reg, modern.CompCity, modern.CityComponent{CountryID: deu.ID})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           30,
		ResidenceCountryID: usa.ID,
		ResidenceCityID:    nyc.ID,
		OffshoreBalanceUSD: 500_000,
	})
	_ = ws.Ledger.Mint(0, actor.ID, "eur", 900_000, "init") // $10,000 USD at 0.90

	if liq := modern.ComputeLiquidUSD(ws, actor.ID); liq != 1_000_000 {
		t.Fatalf("expected liquid USD 1_000_000, got %d", liq)
	}

	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:       nyc.ID,
		Currency:     "usd",
		CurrentValue: 25_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	if nw := modern.EstimateNetWorthUSD(ws, reg, actor.ID); nw != 26_500_000 {
		t.Fatalf("expected composite net worth 26_500_000, got %d", nw)
	}

	fCity, fCountry, ok := modern.PickForeignExpatCity(ws, reg, usa.ID, ws.RNG)
	if !ok || fCity != berlin.ID || fCountry != deu.ID {
		t.Fatalf("expected foreign city berlin (%d, %d), got (%d, %d, ok=%v)", berlin.ID, deu.ID, fCity, fCountry, ok)
	}

	berlin.Alive = false
	if _, _, ok := modern.PickForeignExpatCity(ws, reg, usa.ID, ws.RNG); ok {
		t.Fatal("expected ok=false when no living foreign cities exist")
	}
}
