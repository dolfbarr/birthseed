package policy_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/policy"
)

func TestPolicySystemCreditCrisisAggressiveCut(t *testing.T) {
	t.Parallel()

	setup := func(withCrisis bool) (*kernel.Entity, *kernel.TickContext, *policy.System) {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(3, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)

		c := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
			"modern:stat:inflation":    0.04,
			"modern:stat:policy_rate":  0.08,
			"modern:stat:unemployment": 0.06,
		}})
		_ = kernel.SetComponent(c, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: "USA", TargetInflation: 0.02, NaturalUnemp: 0.04, NeutralRate: 0.03,
		})
		if withCrisis {
			mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
			mr.ActiveShocks = []modern.ActiveMacroShock{{
				Kind:      modern.ShockCreditCrisis,
				Severity:  1.0,
				StartTick: 1,
				EndTick:   20,
			}}
			_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)
		}
		bus := kernel.NewEventBus()
		sys := policy.New()
		ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
		return c, ctx, sys
	}

	cBase, ctxBase, sysBase := setup(false)
	cCrisis, ctxCrisis, sysCrisis := setup(true)

	if err := sysBase.Tick(ctxBase); err != nil {
		t.Fatalf("base tick: %v", err)
	}
	if err := sysCrisis.Tick(ctxCrisis); err != nil {
		t.Fatalf("crisis tick: %v", err)
	}

	baseRate := cBase.BaseStats["modern:stat:policy_rate"]
	crisisRate := cCrisis.BaseStats["modern:stat:policy_rate"]
	if crisisRate >= baseRate {
		t.Fatalf("expected credit_crisis aggressive rate cut below baseline: base=%.4f crisis=%.4f", baseRate, crisisRate)
	}
}
