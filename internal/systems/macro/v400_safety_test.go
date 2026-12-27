package macro_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/macro"
)

func TestV400Tier02MacroSafetyGatesKineticWars(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(40401, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	c1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		macro.StatGDPGrowth: 0.01, macro.StatInflation: 0.04, macro.StatPolicyRate: 0.05, macro.StatUnemployment: 0.08, macro.StatStability: 18,
	}})
	_ = kernel.SetComponent(c1, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "UKR", Currency: "usd", PotentialGDP: 0.02, TargetInflation: 0.03, NaturalUnemp: 0.06, NeutralRate: 0.04, CPIIndex: 1.0,
		SanctionRisk: 0.9, ActiveWarKind: "war_ukr_rus_2022", ActiveWarUntilTick: 999,
	})
	c2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		macro.StatGDPGrowth: 0.01, macro.StatInflation: 0.04, macro.StatPolicyRate: 0.05, macro.StatUnemployment: 0.08, macro.StatStability: 22,
	}})
	_ = kernel.SetComponent(c2, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "RUS", Currency: "usd", PotentialGDP: 0.02, TargetInflation: 0.03, NaturalUnemp: 0.06, NeutralRate: 0.04, CPIIndex: 1.0,
		SanctionRisk: 0.9,
	})
	ws.Graph.Add(kernel.Relation{From: c1.ID, To: c2.ID, Kind: kernel.RelHistoricalScar, Strength: -0.95})

	bus := kernel.NewEventBus()
	sys := macro.New()
	sys.SetContentFilter("classroom")
	sys.SetLeaveOutFrightening(true)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	for tick := kernel.Tick(3); tick <= 36; tick += 3 {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("macro tick %d: %v", tick, err)
		}
		cc1, _, _ := kernel.GetComponent[modern.CountryComponent](c1, reg, modern.CompCountry)
		cc2, _, _ := kernel.GetComponent[modern.CountryComponent](c2, reg, modern.CompCountry)
		if cc1.ActiveWarKind != "" || cc2.ActiveWarKind != "" {
			t.Fatalf("expected classroom/leaveOutFrightening to suppress ActiveWarKind, got c1=%q c2=%q", cc1.ActiveWarKind, cc2.ActiveWarKind)
		}
	}

	sys.SetContentFilter("standard")
	sys.SetLeaveOutFrightening(false)
	var nilSys *macro.System
	nilSys.SetContentFilter("classroom")
	nilSys.SetLeaveOutFrightening(true)
}
