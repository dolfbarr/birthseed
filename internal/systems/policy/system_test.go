package policy_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/policy"
)

func TestPolicySystemInertialTaylorRuleAndEvents(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(1, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)

	c := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:inflation":    0.20,
		"modern:stat:policy_rate":  0.02,
		"modern:stat:unemployment": 0.04,
	}})
	_ = kernel.SetComponent(c, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", TargetInflation: 0.02, NaturalUnemp: 0.05, NeutralRate: 0.025,
	})

	bus := kernel.NewEventBus()
	events := 0
	bus.Subscribe(modern.EventPolicyRateChanged, func(_ *kernel.TickContext, _ kernel.Event) error {
		events++
		return nil
	})

	sys := policy.New()
	if sys.Name() != "policy" || sys.Phase() != kernel.PhasePolicy {
		t.Fatal("unexpected policy metadata")
	}
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("policy tick: %v", err)
	}
	_ = bus.Drain(ctx)
	if c.BaseStats["modern:stat:policy_rate"] <= 0.05 || events != 1 {
		t.Fatalf("expected hike > 5%% and 1 event, got rate=%f events=%d", c.BaseStats["modern:stat:policy_rate"], events)
	}

	// Verify ZLB clamp at 0.0 during deep deflation.
	c.BaseStats["modern:stat:inflation"] = -0.04
	c.BaseStats["modern:stat:policy_rate"] = 0.0
	c.BaseStats["modern:stat:unemployment"] = 0.30
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("policy ZLB tick: %v", err)
	}
	if c.BaseStats["modern:stat:policy_rate"] != 0.0 {
		t.Fatalf("expected ZLB clamp 0.0, got %f", c.BaseStats["modern:stat:policy_rate"])
	}
}
