package opportunities_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/opportunities"
)

func TestV0202CofounderPitchAttachesEligibleContact(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(20203, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	usa := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0})
	nyc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(nyc, reg, modern.CompCity, modern.CityComponent{CountryID: usa.ID, MedianFormalWage: 500_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 80, "core:stat:reputation": 65}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: usa.ID, ResidenceCityID: nyc.ID})
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 10_000_000, "cash")
	ws.ActiveActorID = actor.ID

	// Minor and weak contacts must be skipped; adult strong colleague must be selected deterministically.
	minor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(minor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 16})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: minor.ID, Kind: kernel.RelFriend, Symmetric: true, Strength: 95})

	weak := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(weak, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 29})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: weak.ID, Kind: kernel.RelColleague, Symmetric: true, Strength: 20})

	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(partner, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 31})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelColleague, Symmetric: true, Strength: 82})

	sys := opportunities.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	foundTarget := false
	for q := 1; q <= 40 && !foundTarget; q++ {
		ws.Opportunities = nil
		ws.Clock.Tick = kernel.Tick(q * 3)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("opportunities tick: %v", err)
		}
		for _, o := range ws.Opportunities {
			if o.Kind == "cofounder_pitch" && o.TargetID == partner.ID {
				foundTarget = true
				break
			}
		}
	}
	if !foundTarget {
		t.Fatal("expected cofounder_pitch to attach eligible adult colleague TargetID")
	}
}
