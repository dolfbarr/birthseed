package crime_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/crime"
)

func TestV150CrimeSecretExposedCascade(t *testing.T) {
	ws := kernel.NewWorldState(1507, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	bus := kernel.NewEventBus()

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	official := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: official.ID, Kind: kernel.RelCorruptOfficial, Strength: 60})
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Bribes: []modern.BribeHook{{Role: modern.BribeCivicPolitician, OfficialID: official.ID}},
	})

	sys := crime.New(0)
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 10, Payload: modern.SecretExposedPayload{
		SubjectID: actor.ID, Category: modern.SecretCatCivic, Kind: modern.SecretKindBribery, Severity: 80,
	}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain: %v", err)
	}
	syn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
	if syn.Investigation.WiretapEvidence < 25 || syn.Investigation.PredicateCount != 1 || len(syn.Bribes) != 0 || len(ws.Graph.Outgoing(actor.ID, kernel.RelCorruptOfficial)) != 0 {
		t.Fatalf("unexpected crime cascade state: %+v", syn)
	}
}
