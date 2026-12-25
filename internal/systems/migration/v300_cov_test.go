package migration

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestMigrationInterruptHelpersAndCountryLookup(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(20263012, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "EUR", BaseFX: 0.92},
	}, 1, 2, 3)

	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "eur"})

	if got := countryIDForISO(ws, reg, "deu"); got != deu.ID {
		t.Fatalf("countryIDForISO(deu) = %d, want %d", got, deu.ID)
	}
	if got := countryIDForISO(ws, reg, "ZZZ"); got != 0 {
		t.Fatalf("countryIDForISO(ZZZ) = %d, want 0", got)
	}

	// WHV sponsorship interrupt + deduplication.
	enqueueWHVSponsorshipInterrupt(ws, 42)
	enqueueWHVSponsorshipInterrupt(ws, 42)
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != modern.StoryletWHVSponsorshipOffer {
		t.Fatalf("expected 1 deduped WHV interrupt, got %+v", ws.PendingInterrupts)
	}

	// Asylum denied interrupt + deduplication.
	enqueueMigrationInterrupt(ws, modern.StoryletImmigrationAsylumDenied, deu.ID)
	enqueueMigrationInterrupt(ws, modern.StoryletImmigrationAsylumDenied, deu.ID)
	if len(ws.PendingInterrupts) != 2 || len(ws.PendingInterrupts[1].Choices) != 2 {
		t.Fatalf("expected deduped asylum denied interrupt, got %+v", ws.PendingInterrupts)
	}

	// Visa expiry default interrupt + deduplication.
	enqueueMigrationInterrupt(ws, modern.StoryletImmigrationStatusExpiry, deu.ID)
	enqueueMigrationInterrupt(ws, modern.StoryletImmigrationStatusExpiry, deu.ID)
	if len(ws.PendingInterrupts) != 3 || len(ws.PendingInterrupts[2].Choices) != 3 {
		t.Fatalf("expected deduped status expiry interrupt, got %+v", ws.PendingInterrupts)
	}

	// Subscribe registers EventJobLost handler without panic.
	bus := kernel.NewEventBus()
	sys := New()
	sys.Subscribe(bus)
	if sys.Name() != "migration" {
		t.Fatalf("unexpected migration name: %q", sys.Name())
	}
}
