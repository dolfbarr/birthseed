package opportunities_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/opportunities"
)

func TestInformalEmpRateDrivesMicroVentureProbabilityIndependentlyOfChildLabour(t *testing.T) {
	t.Parallel()

	runBatch := func(informal, child float64) int {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)

		country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
		_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: "TEST", Currency: "usd", CPIIndex: 1.0,
			InformalEmpRate: informal,
			ChildLabourRate: child,
		})
		city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
			CountryID: country.ID, MedianFormalWage: 200_000,
		})
		actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 26, ResidencyMonths: 24, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		})
		_ = ws.Ledger.Mint(0, actor.ID, "usd", 50_000_000, "capital")
		ws.ActiveActorID = actor.ID
		ws.Focus = kernel.FocusScoutDeals

		sys := opportunities.New()
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
		micros := 0
		for q := 1; q <= 40; q++ {
			ws.Clock.Tick = kernel.Tick(q * 3)
			ws.Opportunities = nil
			if err := sys.Tick(ctx); err != nil {
				t.Fatalf("quarter %d: %v", q, err)
			}
			for _, o := range ws.Opportunities {
				if o.Kind == "micro_venture" {
					micros++
				}
			}
		}
		return micros
	}

	// Changing ChildLabourRate when InformalEmpRate > 0 must yield identical micro_venture picks.
	a := runBatch(0.75, 0.01)
	b := runBatch(0.75, 0.35)
	if a != b || a == 0 {
		t.Fatalf("expected InformalEmpRate to isolate micro_venture prob from ChildLabourRate: a=%d b=%d", a, b)
	}
	// High informal vs low informal should yield higher/different micro_venture frequency.
	low := runBatch(0.08, 0.01)
	if low >= a {
		t.Fatalf("expected higher InformalEmpRate (0.75 -> %d) to trigger >= micro_venture offers than low (0.08 -> %d)", a, low)
	}
}
