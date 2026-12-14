package events_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/events"
)

func TestV0161TaxAuditNoticeSuppressedWhenCounselRetained(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(1619, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd"})

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 20},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, ResidenceCountryID: cty.ID, TaxRetainerActive: true,
	})

	sys := events.New([]modern.StoryletDef{{
		ID: "tax_audit_notice", TitleKey: "t", BodyKey: "b", Category: "finance", Critical: true,
		MinAge: 18, MaxAge: 90, Weight: 100.0,
		Choices: []modern.StoryletChoiceDef{{ID: "c1", LabelKey: "l1"}, {ID: "c2", LabelKey: "l2"}, {ID: "c3", LabelKey: "l3"}},
	}})
	ws.Clock.Tick = 3
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("events Tick: %v", err)
	}
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected tax_audit_notice suppressed when TaxRetainerActive=true, got %d interrupts", len(ws.PendingInterrupts))
	}
}
