package macro_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/macro"
	"worldline/internal/systems/policy"
)

func TestMacroSystemCycleZLBAndRedenomination(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(42, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "jpy", Symbol: "¥", BaseFX: 150.0},
		{ID: "try", Symbol: "₺", BaseFX: 9980.0},
	}, 1, 2, 3)

	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		macro.StatGDPGrowth: 0.02, macro.StatInflation: 0.025, macro.StatPolicyRate: 0.04, macro.StatUnemployment: 0.04, macro.StatStability: 80,
	}})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", PotentialGDP: 0.024, TargetInflation: 0.02, NaturalUnemp: 0.04, NeutralRate: 0.03, CPIIndex: 1.0,
	})

	jp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		macro.StatGDPGrowth: 0.005, macro.StatInflation: -0.01, macro.StatPolicyRate: 0.0, macro.StatUnemployment: 0.03, macro.StatStability: 90,
	}})
	_ = kernel.SetComponent(jp, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "JPN", Currency: "jpy", PotentialGDP: 0.01, TargetInflation: 0.02, NaturalUnemp: 0.025, NeutralRate: 0.015, CPIIndex: 1e10,
	})
	ws.RedenomFactor["jpy"] = 1e10 // exercises CPIIndex/RedenomFactor float normalization guard

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		macro.StatGDPGrowth: 0.03, macro.StatInflation: 0.44, macro.StatPolicyRate: 0.30, macro.StatUnemployment: 0.10, macro.StatStability: 25,
	}})
	_ = kernel.SetComponent(tr, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "TUR", Currency: "try", PotentialGDP: 0.03, TargetInflation: 0.05, NaturalUnemp: 0.09, NeutralRate: 0.08, CPIIndex: 1.0,
	})
	ws.Graph.Add(kernel.Relation{From: us.ID, To: tr.ID, Kind: kernel.RelSanctions, Strength: 0.8})
	ws.Ledger.FXFlows["try"].DecayedNetFlowUSD = 500_000_000
	_ = ws.Ledger.Mint(0, 10, "try", 1_234_567, "init")

	bus := kernel.NewEventBus()
	redenomFired := false
	bus.Subscribe(modern.EventCurrencyRedenominated, func(_ *kernel.TickContext, e kernel.Event) error {
		p := e.Payload.(modern.CurrencyRedenominatedPayload)
		if p.Currency == "try" && p.Factor == 1000 {
			redenomFired = true
		}
		return nil
	})

	sys := macro.New()
	if sys.Name() != "macro" || sys.Phase() != kernel.PhaseWorldMacro {
		t.Fatal("unexpected macro system metadata")
	}
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	for i := 0; i < 6; i++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("macro tick %d: %v", i, err)
		}
		_ = bus.Drain(ctx)
		ws.Clock.Tick++
	}
	if !redenomFired || ws.CurrencyEpoch["try"] < 1 {
		t.Fatalf("expected TRY redenomination event, fx=%f epoch=%d", ws.Ledger.FXRates["try"], ws.CurrencyEpoch["try"])
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed: %v", err)
	}
}

func TestMacroSystemZLBStabilityAndSharedCurrencySingleFXUpdate(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(777, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.92},
	}, 1, 2, 3)

	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		macro.StatGDPGrowth: 0.024, macro.StatInflation: 0.02, macro.StatPolicyRate: 0.035, macro.StatUnemployment: 0.04, macro.StatStability: 85,
	}})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", PotentialGDP: 0.024, TargetInflation: 0.02, NaturalUnemp: 0.04, NeutralRate: 0.03, CPIIndex: 1.0, GDPPerCapitaUSD: 82000, AnnualBirths: 3600000,
	})

	// Seed Germany starting in mild deflation at ZLB alongside Lithuania sharing EUR.
	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		macro.StatGDPGrowth: -0.01, macro.StatInflation: -0.025, macro.StatPolicyRate: 0.0, macro.StatUnemployment: 0.06, macro.StatStability: 86,
	}})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", PotentialGDP: 0.014, TargetInflation: 0.02, NaturalUnemp: 0.052, NeutralRate: 0.025, CPIIndex: 1.0, GDPPerCapitaUSD: 54000, AnnualBirths: 690000,
	})
	ltu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		macro.StatGDPGrowth: 0.025, macro.StatInflation: 0.025, macro.StatPolicyRate: 0.03, macro.StatUnemployment: 0.06, macro.StatStability: 82,
	}})
	_ = kernel.SetComponent(ltu, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "LTU", Currency: "eur", PotentialGDP: 0.025, TargetInflation: 0.02, NaturalUnemp: 0.06, NeutralRate: 0.03, CPIIndex: 1.0, GDPPerCapitaUSD: 28000, AnnualBirths: 22000,
	})

	polSys := policy.New()
	sys := macro.New()
	bus := kernel.NewEventBus()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	for tick := 0; tick < 600; tick++ {
		if err := polSys.Tick(ctx); err != nil {
			t.Fatalf("policy tick %d: %v", tick, err)
		}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		_ = bus.Drain(ctx)
		ws.Clock.Tick++
	}

	deuCC, _, _ := kernel.GetComponent[modern.CountryComponent](deu, reg, modern.CompCountry)
	if deu.BaseStats[macro.StatInflation] <= -0.02 || deuCC.CPIIndex < 0.50 {
		t.Fatalf("expected DEU to recover from ZLB deflation without collapsing CPIIndex: cpi=%.4f idx=%.4f",
			deu.BaseStats[macro.StatInflation], deuCC.CPIIndex)
	}
	eurFX := ws.Ledger.FXRates["eur"]
	if eurFX < 0.30 || eurFX > 3.0 {
		t.Fatalf("expected EUR FX bounded with shared DEU+LTU currency bloc (no double compounding), got %.4f", eurFX)
	}
}
