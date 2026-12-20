package business_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/business"
)

func TestV150BusinessSecretAndTradeSecretCascade(t *testing.T) {
	ws := kernel.NewWorldState(1506, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	bus := kernel.NewEventBus()

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	thief := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	victim := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(thief, reg, modern.CompFirm, modern.FirmComponent{Productivity: 1.0, MarketShare: 0.25})
	_ = kernel.SetComponent(victim, reg, modern.CompFirm, modern.FirmComponent{Productivity: 1.0, MarketShare: 0.50})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: thief.ID, Kind: kernel.RelOwns})

	sys := business.New(0)
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	bus.Emit(kernel.Event{Type: modern.EventTradeSecretStolen, Tick: 10, Payload: modern.TradeSecretStolenPayload{
		ThiefBusinessID: thief.ID, VictimFirmID: victim.ID, ProductivityDelta: 0.18, ExpiresTick: 22,
	}})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 11, Payload: modern.SecretExposedPayload{
		SubjectID: actor.ID, RelatedEntityID: thief.ID, Category: modern.SecretCatFinancial, Kind: modern.SecretKindAccountingFraud, Severity: 80,
	}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain: %v", err)
	}
	fcT, _, _ := kernel.GetComponent[modern.FirmComponent](thief, reg, modern.CompFirm)
	fcV, _, _ := kernel.GetComponent[modern.FirmComponent](victim, reg, modern.CompFirm)
	if fcT.Productivity <= 1.0 || fcT.BoardPressure < 35 || fcV.MarketShare >= 0.50 {
		t.Fatalf("unexpected business cascade: thief=%+v victim=%+v", fcT, fcV)
	}
}
