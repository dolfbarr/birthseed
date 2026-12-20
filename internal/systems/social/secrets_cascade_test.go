package social_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/social"
)

func TestV150SocialSecretExposedCascade(t *testing.T) {
	ws := kernel.NewWorldState(1505, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	bus := kernel.NewEventBus()

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:reputation": 60}})
	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	lover := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	friend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	spEdge := ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 80})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: friend.ID, Kind: kernel.RelFriend, Strength: 75})

	sys := social.New(0)
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 10, Payload: modern.SecretExposedPayload{
		SubjectID: actor.ID, RelatedEntityID: lover.ID, Category: modern.SecretCatPersonal, Kind: modern.SecretKindHiddenAffair, Severity: 80,
	}})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 10, Payload: modern.SecretExposedPayload{
		SubjectID: actor.ID, RelatedEntityID: child.ID, Category: modern.SecretCatPersonal, Kind: modern.SecretKindHiddenPaternity, Severity: 85,
	}})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 10, Payload: modern.SecretExposedPayload{
		SubjectID: actor.ID, Category: modern.SecretCatPersonal, Kind: modern.SecretKindUndisclosedAddiction, Severity: 60, Preemptive: true,
	}})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 10, Payload: modern.SecretExposedPayload{
		SubjectID: actor.ID, Category: modern.SecretCatCriminal, Kind: modern.SecretKindUnsolvedOffense, Severity: 85,
	}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain: %v", err)
	}
	if spEdge.Strength >= 80 || len(ws.Graph.FindBetween(actor.ID, child.ID, kernel.RelChild)) == 0 {
		t.Fatalf("expected spouse drop and child revealed, str=%v", spEdge.Strength)
	}
}
