package opportunities_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/opportunities"
)

func TestOpportunitiesGenerationExpiryAndLowWealthBootstrap(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(21, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "ngn", Symbol: "₦", BaseFX: 1500},
	}, 1, 2, 3)

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "NGA", Currency: "ngn", CPIIndex: 1.0})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 25_000_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 25, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	ws.ActiveActorID = actor.ID
	ws.Focus = kernel.FocusScoutDeals

	sys := opportunities.New()
	if sys.Name() != "opportunities" || sys.Phase() != kernel.PhasePlayer {
		t.Fatal("unexpected opportunities metadata")
	}
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Tick 0: low-wealth unemployed actor must receive a micro_venture opportunity with affordable cost.
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 0: %v", err)
	}
	if len(ws.Opportunities) != 2 {
		t.Fatalf("expected 2 opportunities under FocusScoutDeals, got %d", len(ws.Opportunities))
	}
	if ws.Opportunities[0].Kind != "micro_venture" || ws.Opportunities[0].Price != 0 {
		t.Fatalf("expected sweat-equity micro_venture for 0-cash bootstrap, got %+v", ws.Opportunities[0])
	}

	// Non-quarter tick should neither spawn nor prematurely expire.
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 1: %v", err)
	}
	if len(ws.Opportunities) != 2 {
		t.Fatalf("expected 2 opportunities still active at tick 1, got %d", len(ws.Opportunities))
	}

	// Advance across multiple quarters with wealthy employed actor to exercise all opportunity types and expiry.
	_ = ws.Ledger.Mint(1, actor.ID, "ngn", 900_000_000, "rich")
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 55})
	ws.Focus = kernel.FocusGrindCareer
	kinds := map[string]bool{}
	for q := 1; q <= 15; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("quarter %d: %v", q, err)
		}
		for _, o := range ws.Opportunities {
			kinds[o.Kind] = true
		}
		ws.Opportunities = nil // clear to ensure fresh draws every quarter
	}
	for _, want := range []string{"job_offer", "skill_grant", "cultural_exchange", "community_project", "discount_property"} {
		if !kinds[want] {
			t.Fatalf("expected opportunity kind %q to be generated across 15 quarters, saw %v", want, kinds)
		}
	}

	// Cover age-gated youth paths: age < 10 gets none; age 10-17 gets free skill_grant.
	ws.Opportunities = nil
	ws.Clock.Tick = 54
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 5, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	_ = sys.Tick(ctx)
	if len(ws.Opportunities) != 0 {
		t.Fatalf("expected 0 opportunities for age 5 child, got %d", len(ws.Opportunities))
	}
	ws.Clock.Tick = 57
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 14, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	_ = sys.Tick(ctx)
	if len(ws.Opportunities) != 1 || ws.Opportunities[0].Kind != "skill_grant" || ws.Opportunities[0].Price != 0 {
		t.Fatalf("expected 1 free skill_grant for age 14 teen, got %+v", ws.Opportunities)
	}

	// Cover inactive/dead/missing-geo guard branches.
	ws.Clock.Tick = 60
	ws.ActiveActorID = 0
	_ = sys.Tick(ctx)
	ws.ActiveActorID = actor.ID
	actor.Alive = false
	_ = sys.Tick(ctx)
	actor.Alive = true
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: 9999, ResidenceCityID: 9999})
	_ = sys.Tick(ctx)
}
