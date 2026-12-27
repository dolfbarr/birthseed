package policy_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/policy"
)

func TestV450PolicyGuardsAndUpperClamp(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(42, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)

	// Dead country should be completely skipped.
	deadC := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: false,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:inflation":    0.30,
			"modern:stat:policy_rate":  0.05,
			"modern:stat:unemployment": 0.04,
		},
	})
	_ = kernel.SetComponent(deadC, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "AAA", TargetInflation: 0.02, NaturalUnemp: 0.05, NeutralRate: 0.025,
	})

	// Country missing CompCountry should be skipped.
	noCompC := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:inflation":    0.30,
			"modern:stat:policy_rate":  0.07,
			"modern:stat:unemployment": 0.04,
		},
	})

	// Country starting above upper cap with extreme inflation must clamp cleanly to 0.40 and emit an event.
	highC := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:inflation":    0.45,
			"modern:stat:policy_rate":  0.45,
			"modern:stat:unemployment": 0.02,
		},
	})
	_ = kernel.SetComponent(highC, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "TUR", TargetInflation: 0.02, NaturalUnemp: 0.05, NeutralRate: 0.05,
	})

	// Country with NaN policy rate must sanitize to 0.0.
	nanC := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:inflation":    0.02,
			"modern:stat:policy_rate":  math.NaN(),
			"modern:stat:unemployment": 0.05,
		},
	})
	_ = kernel.SetComponent(nanC, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "NNN", TargetInflation: 0.02, NaturalUnemp: 0.05, NeutralRate: 0.025,
	})

	bus := kernel.NewEventBus()
	var emitted []modern.PolicyRateChangedPayload
	bus.Subscribe(modern.EventPolicyRateChanged, func(_ *kernel.TickContext, ev kernel.Event) error {
		if p, ok := ev.Payload.(modern.PolicyRateChangedPayload); ok {
			emitted = append(emitted, p)
		}
		return nil
	})

	sys := policy.New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick: %v", err)
	}
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain: %v", err)
	}

	if got := deadC.BaseStats["modern:stat:policy_rate"]; got != 0.05 {
		t.Fatalf("dead country rate mutated: got %f, want 0.05", got)
	}
	if got := noCompC.BaseStats["modern:stat:policy_rate"]; got != 0.07 {
		t.Fatalf("country without CompCountry mutated: got %f, want 0.07", got)
	}
	if got := highC.BaseStats["modern:stat:policy_rate"]; got != 0.40 {
		t.Fatalf("expected upper cap 0.40, got %f", got)
	}
	if got := nanC.BaseStats["modern:stat:policy_rate"]; got != 0.0 {
		t.Fatalf("expected NaN rate sanitized to 0.0, got %f", got)
	}
	if len(emitted) != 1 || emitted[0].CountryID != highC.ID || emitted[0].NewRate != 0.40 || emitted[0].OldRate != 0.45 {
		t.Fatalf("expected 1 rate-change event for highC (0.45 -> 0.40), got %+v", emitted)
	}
	if len(ctx.NewChronicle) != 1 {
		t.Fatalf("expected 1 world chronicle entry, got %d", len(ctx.NewChronicle))
	}
}
