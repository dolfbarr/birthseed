package politics_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/politics"
)

func TestV150PoliticsSecretExposedCascade(t *testing.T) {
	ws := kernel.NewWorldState(1503, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	bus := kernel.NewEventBus()

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", CivicTrack: modern.CivicTrackCPRES, LobbyInfluence: 40})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		ResidenceCountryID: cty.ID,
		CivicOffice:        &modern.CivicOfficeState{Rung: 2, CampaignActive: true, ApprovalRating: 70, ScandalHeat: 15},
	})
	rival := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(rival, reg, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: cty.ID})
	ws.ActiveActorID = actor.ID

	sys := politics.New()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 10, Payload: modern.SecretExposedPayload{
		SecretID: "s1", SubjectID: actor.ID, Category: modern.SecretCatCivic, Kind: modern.SecretKindBribery, Severity: 80,
	}})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 10, Payload: modern.SecretExposedPayload{
		SecretID: "s2", SubjectID: rival.ID, Category: modern.SecretCatCivic, Kind: modern.SecretKindKompromat, Severity: 70, Preemptive: true,
	}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain: %v", err)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pc.CivicOffice.ScandalHeat < 55 || len(ws.PendingInterrupts) == 0 {
		t.Fatalf("expected scandal heat >= 55 and interrupt, got heat=%v intr=%d", pc.CivicOffice.ScandalHeat, len(ws.PendingInterrupts))
	}
}
