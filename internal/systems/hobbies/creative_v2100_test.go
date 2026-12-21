package hobbies

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2100CreativeStudioSystemTickAndSFC(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	res := []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$"},
		{ID: "eur", Symbol: "€"},
	}
	ws := kernel.NewWorldState(21009, kernel.CalendarDef{StartYear: 2026, TicksPerYear: 12}, res, 1, 2, 3)
	ws.Ledger.FXRates["eur"] = 0.92

	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	if err := ws.Ledger.Mint(0, hhPool.ID, "eur", 500_000_000, "init_pool"); err != nil {
		t.Fatalf("Mint: %v", err)
	}

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:            "DEU",
		Currency:        "eur",
		HouseholdPoolID: hhPool.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:education":  80,
			"core:stat:reputation": 45,
			"core:stat:stress":     30,
		},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           29,
		ResidenceCountryID: country.ID,
		ResidenceCityID:    city.ID,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyFilmmaking, Domain: modern.HobbyDomainArts, Skill: 75, Active: true},
		},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCreative, modern.CreativeStudioComponent{
		Channel: &modern.CreatorChannelState{
			Active:      true,
			Niche:       modern.CreatorNicheDocumentary,
			Policy:      modern.CreatorPolicyAggressive,
			Subscribers: 15_000,
			Momentum:    50,
		},
		ActiveProject: &modern.CreativeProject{
			ID:           "work_film_1",
			Medium:       modern.CreativeMediumFilm,
			BudgetUSD:    1_000_000,
			MonthsTotal:  3,
			MonthsDone:   0,
			QualityScore: 20,
		},
	})

	sys := New()
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// Run 8 ticks: aggressive channel triggers burnout streak >= 6, film releases at tick 3, royalties pay & decay ticks 4-8.
	for i := 0; i < 8; i++ {
		ws.Clock.Tick = kernel.Tick(i)
		if err := sys.tickCreativeStudios(ctx); err != nil {
			t.Fatalf("tickCreativeStudios(%d): %v", i, err)
		}
	}

	cs, ok, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, reg, modern.CompCreative)
	if !ok || cs.ActiveProject != nil || len(cs.Catalog) != 1 {
		t.Fatalf("expected film released into catalog: %+v", cs)
	}
	if cs.Channel == nil || cs.Channel.TotalReleases != 8 || cs.Channel.BurnoutStreak < 6 {
		t.Fatalf("expected aggressive channel burnout progression: %+v", cs.Channel)
	}
	if ws.Ledger.Balance(actor.ID, "eur") <= 0 {
		t.Fatal("expected EUR payouts transferred to actor")
	}

	// Switch to casual and paused to cover decay & recovery branches.
	cs.Channel.Policy = modern.CreatorPolicyCasual
	_ = kernel.SetComponent(actor, reg, modern.CompCreative, cs)
	ws.Clock.Tick = 9
	if err := sys.tickCreativeStudios(ctx); err != nil {
		t.Fatalf("tick casual: %v", err)
	}

	cs, _, _ = kernel.GetComponent[modern.CreativeStudioComponent](actor, reg, modern.CompCreative)
	cs.Channel.Policy = modern.CreatorPolicyPaused
	_ = kernel.SetComponent(actor, reg, modern.CompCreative, cs)
	ws.Clock.Tick = 10
	if err := sys.tickCreativeStudios(ctx); err != nil {
		t.Fatalf("tick paused: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}
