package hobbies_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/hobbies"
)

func TestV2110HobbyRankDRAndCollaborativeMultiProjectStudio(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(202611, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: us.ID, MedianFormalWage: 500_000,
	})

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10, "core:stat:reputation": 40},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, CitizenshipCountryID: us.ID, ResidenceCountryID: us.ID, ResidenceCityID: city.ID,
	})
	// 3 concurrent casual hobbies -> rank 1 gains more skill than rank 3 (same domain arts/sports).
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyWriting, Domain: modern.HobbyDomainArts, Tier: modern.HobbyTierCasual, Active: true, Skill: 20},
			{Discipline: modern.HobbyMusic, Domain: modern.HobbyDomainArts, Tier: modern.HobbyTierCasual, Active: true, Skill: 20},
			{Discipline: modern.HobbyDesign, Domain: modern.HobbyDomainArts, Tier: modern.HobbyTierCasual, Active: true, Skill: 20},
		},
	})

	collab := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:education": 92},
	})
	_ = kernel.SetComponent(collab, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: us.ID, ResidenceCityID: city.ID})

	cs := modern.CreativeStudioComponent{}
	cs.SyncActiveProjects([]modern.CreativeProject{
		{ID: "p_collab", Medium: modern.CreativeMediumBookDoc, BudgetUSD: 200_000, MonthsTotal: 2, MonthsDone: 0, QualityScore: 40, CollaboratorID: collab.ID, CollaboratorShareBps: 3000},
		{ID: "p_solo", Medium: modern.CreativeMediumMusicAlbum, BudgetUSD: 300_000, MonthsTotal: 2, MonthsDone: 0, QualityScore: 40},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCreative, cs)

	sys := hobbies.New()
	bus := kernel.NewEventBus()
	for tick := kernel.Tick(1); tick <= 3; tick++ {
		ws.Clock.Tick = tick
		ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("hobbies tick %d: %v", tick, err)
		}
	}

	hobAfter, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, reg, modern.CompHobbies)
	if hobAfter.Hobbies[0].Skill <= hobAfter.Hobbies[2].Skill {
		t.Fatalf("expected rank-1 hobby skill (%.3f) > rank-3 DR hobby skill (%.3f)", hobAfter.Hobbies[0].Skill, hobAfter.Hobbies[2].Skill)
	}
	csAfter, _, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, reg, modern.CompCreative)
	if len(csAfter.ActiveProjects) != 0 || csAfter.ActiveProject != nil || len(csAfter.Catalog) != 2 {
		t.Fatalf("expected both concurrent creative projects completed into catalog, got active=%d catalog=%d", len(csAfter.ActiveProjects), len(csAfter.Catalog))
	}
	if ws.Ledger.Balance(collab.ID, "usd") <= 0 {
		t.Fatalf("expected collaborator to receive launch + royalty share via SFC ledger, got %d", ws.Ledger.Balance(collab.ID, "usd"))
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}
