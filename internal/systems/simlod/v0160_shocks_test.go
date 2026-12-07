package simlod_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/simlod"
)

func TestSimLODGlobalMacroShockPropagation(t *testing.T) {
	t.Parallel()

	run := func(withShocks bool) (importerGDP, exporterGDP, importerCPI float64) {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(55, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
			{ID: "eur", Symbol: "€", BaseFX: 0.92},
			{ID: "nok", Symbol: "kr", BaseFX: 10.5},
		}, 1, 2, 3)
		ws.Clock.Tick = 4

		pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: simlod.PoolDefID, Alive: true})
		_ = kernel.SetComponent(pool, reg, modern.CompSimLOD, modern.SimLODComponent{
			Countries: []modern.SimLODCountry{
				{ISO3: "POL", CurrencyCode: "EUR", BaseFX: 0.92, PotentialGDP: 0.03, GDPGrowth: 0.03, Inflation: 0.03, PolicyRate: 0.04, Unemployment: 0.05, Stability: 80, CPIIndex: 1.0},
				{ISO3: "NOR", CurrencyCode: "NOK", BaseFX: 10.5, PotentialGDP: 0.02, GDPGrowth: 0.02, Inflation: 0.02, PolicyRate: 0.03, Unemployment: 0.04, Stability: 92, CPIIndex: 1.0},
			},
		})
		if withShocks {
			mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
			mr.ActiveShocks = []modern.ActiveMacroShock{
				{Kind: modern.ShockEnergy, Severity: 1.0, StartTick: 1, EndTick: 20},
				{Kind: modern.ShockCreditCrisis, Severity: 1.0, StartTick: 1, EndTick: 20},
				{Kind: modern.ShockTradeWar, Severity: 1.0, StartTick: 1, EndTick: 20},
			}
			_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)
		}

		sys := simlod.New()
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("simlod tick: %v", err)
		}
		comp, _, _ := kernel.GetComponent[modern.SimLODComponent](pool, reg, modern.CompSimLOD)
		return comp.Countries[0].GDPGrowth, comp.Countries[1].GDPGrowth, comp.Countries[0].Inflation
	}

	impGDPBase, expGDPBase, impCPIBase := run(false)
	impGDPShock, expGDPShock, impCPIShock := run(true)
	if impGDPShock >= impGDPBase || impCPIShock <= impCPIBase {
		t.Fatalf("expected global shocks to slow importer GDP (%.5f vs %.5f) & boost CPI (%.5f vs %.5f)", impGDPShock, impGDPBase, impCPIShock, impCPIBase)
	}
	// Norway (energy exporter) avoids non-exporter energy drag, so importer falls relatively more.
	if (impGDPBase - impGDPShock) <= (expGDPBase - expGDPShock) {
		t.Fatalf("expected non-exporter POL to suffer larger shock drag than exporter NOR")
	}
}
