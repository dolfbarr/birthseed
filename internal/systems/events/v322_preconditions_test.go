package events

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV322QA23DomainPreconditionTagsAndMaxNetWorth(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(322230, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: cty.ID, MedianFormalWage: 500_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 50_000_000, "seed")

	sib := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: sib.ID, Kind: kernel.RelSibling, Strength: 60})

	child1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child1, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 25})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child1.ID, Kind: kernel.RelChild, Strength: 80})

	child2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child2, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 12})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child2.ID, Kind: kernel.RelChild, Strength: 80})

	// Grandchild reachable via child1 -> RelChild (nested fallback path)
	gc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: child1.ID, To: gc.ID, Kind: kernel.RelChild, Strength: 75})

	// Primary home owned by actor
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, IsPrimary: true, CurrentValue: 30_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	// Creative studio + channel + hobbies + career + politics + neurodivergence
	_ = kernel.SetComponent(actor, reg, modern.CompCreative, modern.CreativeStudioComponent{
		Channel:        &modern.CreatorChannelState{Active: true},
		ActiveProjects: []modern.CreativeProject{{ID: "p1"}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: "writing", Skill: 45}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: cty.ID, TrackID: "media", SectorID: "media",
	})
	pc := modern.PersonComponent{
		AgeYears:           55,
		ResidenceCountryID: cty.ID,
		ResidenceCityID:    city.ID,
		ActiveSideHustle:   modern.SideHustleCreatorChannel,
		CivicOffice:        &modern.CivicOfficeState{Rung: 1, PartyID: "p1"},
		Disability:         &modern.DisabilityProfile{ADHD: true},
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	ec := buildEvalCtx(ctx, actor, pc, 85, 15, 50_000_000)

	for _, tag := range []string{
		"has_living_sibling",
		"has_living_grandchild",
		"has_multiple_children",
		"owns_primary_home",
		"has_political_affiliation",
		"has_undiagnosed_neuro",
		"has_creator_channel",
		"has_creative_studio",
	} {
		if !ec.actorTags[tag] {
			t.Errorf("expected eval tag %q to be set", tag)
		}
	}

	// Direct RelGrandchild path
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: gc.ID, Kind: kernel.RelGrandchild, Strength: 75})
	ecDirect := buildEvalCtx(ctx, actor, pc, 85, 15, 50_000_000)
	if !ecDirect.actorTags["has_living_grandchild"] {
		t.Error("expected has_living_grandchild via direct RelGrandchild edge")
	}

	// max_net_worth_usd gating check: wealthy actor fails low max_net_worth_usd storylet.
	def := modern.StoryletDef{
		ID:             "test_moneylender_cap",
		MaxNetWorthUSD: 1_000_000,
	}
	if matchesStorylet(def, ec) {
		t.Fatal("expected high net-worth actor to fail MaxNetWorthUSD storylet gate")
	}
	defHigh := modern.StoryletDef{
		ID:             "test_moneylender_cap_ok",
		MaxNetWorthUSD: 999_000_000,
	}
	if !matchesStorylet(defHigh, ec) {
		t.Fatal("expected actor below MaxNetWorthUSD to match storylet gate")
	}
}
