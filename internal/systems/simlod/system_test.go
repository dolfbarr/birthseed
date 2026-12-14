package simlod_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/simlod"
)

func TestSimLODCohortEvolutionDeterminismAndMirroring(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	cal := kernel.CalendarDef{StartYear: 2026, TicksPerYear: 12}
	res := []kernel.ResourceDef{
		{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0},
		{ID: "eur", Name: "EUR", Symbol: "€", Kind: "currency", BaseFX: 0.92},
	}

	buildState := func() (*kernel.WorldState, kernel.EntityID) {
		ws := kernel.NewWorldState(42, cal, res, 1, 2, 3)
		ws.Entities.Add(kernel.Entity{ID: 1, Kind: kernel.KindPool, Alive: true})
		ws.Entities.Add(kernel.Entity{ID: 2, Kind: kernel.KindPool, Alive: true})
		ws.Entities.Add(kernel.Entity{ID: 3, Kind: kernel.KindPool, Alive: true})

		// Active promoted country DEU + city Berlin.
		deu := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindCountry, DefID: "modern:country:deu", Alive: true,
			BaseStats: map[kernel.StatID]float64{
				"modern:stat:gdp_growth":   0.021,
				"modern:stat:inflation":    0.031,
				"modern:stat:policy_rate":  0.041,
				"modern:stat:unemployment": 0.055,
				"modern:stat:stability":    82,
			},
		})
		_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: "DEU", Currency: "eur", CPIIndex: 1.07,
		})
		berlin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:berlin", Alive: true})
		_ = kernel.SetComponent(berlin, reg, modern.CompCity, modern.CityComponent{
			CountryID: deu.ID, PropertyIndex: 1.33, RentIndex: 1.22, MedianFormalWage: 450_000,
		})

		pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: simlod.PoolDefID, Alive: true})
		_ = kernel.SetComponent(pool, reg, modern.CompSimLOD, modern.SimLODComponent{
			Countries: []modern.SimLODCountry{
				{
					ISO3: "DEU", NameEN: "Germany", CurrencyCode: "EUR", BaseFX: 0.92, FXRate: 0.92,
					GDPPerCapitaUSD: 54000, PotentialGDP: 0.015, Promoted: true, EntityID: deu.ID,
				},
				{
					ISO3: "SRB", NameEN: "Serbia", CurrencyCode: "RSD", BaseFX: 108.0, FXRate: 108.0,
					GDPPerCapitaUSD: 13200, PotentialGDP: 0.035, GDPGrowth: 0.035, Inflation: 0.042,
					PolicyRate: 0.055, Unemployment: 0.088, Stability: 70, CPIIndex: 1.0,
				},
				{
					ISO3: "USA", NameEN: "United States", CurrencyCode: "USD", BaseFX: 1.0, FXRate: 1.0,
					GDPPerCapitaUSD: 82000, PotentialGDP: 0.022, GDPGrowth: 0.022, Inflation: 0.028,
					PolicyRate: 0.045, Unemployment: 0.041, Stability: 82, CPIIndex: 0, // tests zero CPI init fallback
				},
			},
			Cities: []modern.SimLODCity{
				{ID: "modern:city:berlin", CountryISO3: "DEU", PropertyIndex: 1.0, RentIndex: 1.0, Promoted: true, EntityID: berlin.ID},
				{ID: "world:city:belgrade", CountryISO3: "SRB", PropertyIndex: 0.74, RentIndex: 0.68},
				{ID: "world:city:orphan", CountryISO3: "ZZZ", PropertyIndex: 1.0, RentIndex: 1.0},
			},
		})
		return ws, pool.ID
	}

	ws1, poolID1 := buildState()
	ws2, poolID2 := buildState()
	sys := simlod.New()
	if sys.Name() != "modern:simlod" || sys.Phase() != kernel.PhaseWorldMacro {
		t.Fatalf("unexpected system metadata: %s %v", sys.Name(), sys.Phase())
	}

	// No-op when no SimLOD pool entity exists.
	emptyWS := kernel.NewWorldState(1, cal, res, 1, 2, 3)
	if err := sys.Tick(&kernel.TickContext{State: emptyWS, Components: reg}); err != nil {
		t.Fatalf("empty Tick: %v", err)
	}

	for tick := kernel.Tick(0); tick < 36; tick++ {
		ws1.Clock.Tick = tick
		ws2.Clock.Tick = tick
		if err := sys.Tick(&kernel.TickContext{State: ws1, Components: reg}); err != nil {
			t.Fatalf("ws1 tick %d: %v", tick, err)
		}
		if err := sys.Tick(&kernel.TickContext{State: ws2, Components: reg}); err != nil {
			t.Fatalf("ws2 tick %d: %v", tick, err)
		}
	}

	c1, _, _ := kernel.GetComponent[modern.SimLODComponent](ws1.Entities.Get(poolID1), reg, modern.CompSimLOD)
	c2, _, _ := kernel.GetComponent[modern.SimLODComponent](ws2.Entities.Get(poolID2), reg, modern.CompSimLOD)

	// Promoted DEU & Berlin must mirror active SFC entity stats exactly.
	if c1.Countries[0].Inflation != 0.031 || c1.Countries[0].CPIIndex != 1.07 || c1.Cities[0].PropertyIndex != 1.33 {
		t.Fatalf("expected DEU/Berlin mirroring, got country=%+v city=%+v", c1.Countries[0], c1.Cities[0])
	}
	// Cohort SRB must evolve deterministically with identical results across ws1 and ws2.
	if c1.Countries[1].CPIIndex <= 1.0 || c1.Countries[1].CPIIndex != c2.Countries[1].CPIIndex {
		t.Fatalf("expected deterministic SRB cohort drift: ws1=%+v ws2=%+v", c1.Countries[1], c2.Countries[1])
	}
	if c1.Cities[1].PropertyIndex <= 0.74 || c1.Cities[1].PropertyIndex != c2.Cities[1].PropertyIndex {
		t.Fatalf("expected deterministic Belgrade property drift: ws1=%+v ws2=%+v", c1.Cities[1], c2.Cities[1])
	}
}
