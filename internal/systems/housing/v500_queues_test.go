package housing_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/housing"
)

func TestV500PublicHousingQueueAndPresaleDelivery(t *testing.T) {
	t.Parallel()
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(500401, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "sgd", Symbol: "S$", BaseFX: 1.35},
	}, 1, 2, 3)

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:                 30,
		PublicHousingQueueScheme: modern.PublicHousingSGPBTO,
		PublicHousingQueueTicks:  23,
		PresaleEscrowLocal:       5_000_000,
		PresaleDeliveryTick:      10,
	})
	ws.Clock.Tick = 10
	sys := housing.New()
	ctx := &kernel.TickContext{State: ws, Components: reg, Bus: kernel.NewEventBus()}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("housing.Tick: %v", err)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pc.PublicHousingQueueTicks != 24 || pc.PresaleDeliveryTick != 0 || pc.PresaleEscrowLocal != 0 {
		t.Fatalf("unexpected v5.0.0 housing queue/presale state: %+v", pc)
	}
}
