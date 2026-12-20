package markets_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/markets"
)

func TestV150MarketsSecretExposedCrash(t *testing.T) {
	ws := kernel.NewWorldState(1504, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	bus := kernel.NewEventBus()

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: kernel.ReserveCurrency})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	ipo := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	sec := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(ipo, reg, modern.CompMarket, modern.MarketComponent{CountryID: cty.ID, Currency: kernel.ReserveCurrency, Price: 100_000, IsCompanyListing: true, IssuerBusinessID: biz.ID})
	_ = kernel.SetComponent(sec, reg, modern.CompMarket, modern.MarketComponent{CountryID: cty.ID, Currency: kernel.ReserveCurrency, Price: 50_000})
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{PublicMarketID: ipo.ID, Currency: kernel.ReserveCurrency})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

	sys := markets.New(capPool.ID)
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// IPO stock crash via subject owning IPO business.
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 10, Payload: modern.SecretExposedPayload{
		SecretID: "s1", SubjectID: actor.ID, Category: modern.SecretCatFinancial, Kind: modern.SecretKindAccountingFraud, Severity: 80,
	}})
	// Preemptive direct market crash.
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 11, Payload: modern.SecretExposedPayload{
		SecretID: "s2", SubjectID: 0, RelatedEntityID: ipo.ID, Category: modern.SecretCatFinancial, Kind: modern.SecretKindInsiderTrading, Severity: 60, Preemptive: true,
	}})
	// Non-IPO local sector dip.
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 12, Payload: modern.SecretExposedPayload{
		SecretID: "s3", SubjectID: 999, Category: modern.SecretCatFinancial, Kind: modern.SecretKindAccountingFraud, Severity: 70, CountryISO3: "USA",
	}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain: %v", err)
	}
	mcIPO, _, _ := kernel.GetComponent[modern.MarketComponent](ipo, reg, modern.CompMarket)
	if mcIPO.Price >= 100_000 {
		t.Fatalf("expected IPO price crash, got %d", mcIPO.Price)
	}
	mcSec, _, _ := kernel.GetComponent[modern.MarketComponent](sec, reg, modern.CompMarket)
	if mcSec.Price >= 50_000 {
		t.Fatalf("expected sector dip, got %d", mcSec.Price)
	}
}
