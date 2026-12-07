package legal_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/legal"
)

func TestV0161LegalTotalNetWorthAuditFineAndCrisisAdaptation(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(1614, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	cEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, LobbyInfluence: 0.30,
	})
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{
		Currency: kernel.ReserveCurrency, Price: 1_000_000, // $10,000/share
	})

	// $0 cash but $10M equity position + high prior risk triggers indictment & Total-NW fine, not $15K minimum.
	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:stress": 15, "core:stat:reputation": 30},
	})
	ws.ActiveActorID = actor.ID
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: mkt.ID, Kind: kernel.RelOwns,
		Meta: map[string]float64{"qty": 1000, "qty_millis": 1_000_000}, // $10M equity
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: cEnt.ID, LegalStatus: modern.LegalStatusClean, ComplianceRisk: 64.5,
	})

	sys := legal.New()
	ws.Clock.Tick = 5
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("legal Tick: %v", err)
	}

	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcAfter.LegalStatus != modern.LegalStatusIndicted {
		t.Fatalf("expected indicted from Total-NW risk escalation, got %q risk=%.2f", pcAfter.LegalStatus, pcAfter.ComplianceRisk)
	}
	// 1.5% of $10M = $150k (15_000_000 cents), strictly > $15k min fine (1_500_000 cents).
	if pcAfter.FineOwedUSD <= 1_500_000 {
		t.Fatalf("expected Total-NW scaled fine > $15k min, got %d", pcAfter.FineOwedUSD)
	}
	if pcAfter.CrisisAdaptation < 0.19 {
		t.Fatalf("expected indictment +0.20 CrisisAdaptation bump, got %.2f", pcAfter.CrisisAdaptation)
	}
}
