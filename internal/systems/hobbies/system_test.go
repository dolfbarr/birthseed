package hobbies

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func setupHobbiesTestWorld(seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 79.1, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000,
	})
	return ws, reg, hh.ID, country.ID, city.ID
}

func TestHobbiesSystemProgressionInjuryRoboticsAndRoyaltyDecay(t *testing.T) {
	t.Parallel()

	ws, reg, hhID, countryID, cityID := setupHobbiesTestWorld(112)
	sys := New()
	if sys.Name() != "hobbies" || sys.Phase() != kernel.PhasePlayer {
		t.Fatal("unexpected hobbies system metadata")
	}

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{statHealth: 86},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 100_000, "cash")
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 19, ResidenceCountryID: countryID, ResidenceCityID: cityID,
		Innate: modern.InnateAttributes{Intellect: 15, Physique: 16, Charisma: 12, Willpower: 12, Luck: 10},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCompetitive, Skill: 64.5, Active: true, BandwidthCost: 12, PeakTier: modern.HobbyTierCompetitive},
			{Discipline: modern.HobbyRobotics, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierCasual, Skill: 10.0, Active: true, BandwidthCost: 6, PeakTier: modern.HobbyTierCasual},
			{Discipline: modern.HobbyChess, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierCasual, Skill: 40.0, Active: false, InjuryPaused: true},
		},
	})

	// Add a quarterly-decaying creative_royalty contract.
	cRoy := ws.Contracts.Add(kernel.Contract{
		Kind: "creative_royalty", Direction: kernel.DirectionInflow, Priority: kernel.PriorityEssential,
		Payer: hhID, Payee: actor.ID, Resource: "usd", Amount: 200_000, CreatedAt: 0, ExpiresAt: 24, Active: true,
	})
	cTiny := ws.Contracts.Add(kernel.Contract{
		Kind: "creative_royalty", Direction: kernel.DirectionInflow, Priority: kernel.PriorityEssential,
		Payer: hhID, Payee: actor.ID, Resource: "usd", Amount: 102, CreatedAt: 0, ExpiresAt: 24, Active: true,
	})

	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Tick 3: advances basketball & robotics (pays $150 robotics upkeep SFC) and decays royalties by 5%.
	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("hobbies tick 3: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation: %v", err)
	}
	hob3, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, reg, modern.CompHobbies)
	if hob3.Hobbies[0].Skill <= 64.5 || hob3.Hobbies[0].ScholarshipFrac != 1.0 {
		t.Fatalf("expected basketball to cross 65 -> 1.0 scholarship, got %+v", hob3.Hobbies[0])
	}
	if hob3.Hobbies[2].InjuryPaused {
		t.Fatal("expected archived chess InjuryPaused cleared")
	}
	if hob3.Hobbies[1].Skill <= 10.0 {
		t.Fatalf("expected robotics skill growth, got %+v", hob3.Hobbies[1])
	}
	if actor.BaseStats[statHealth] <= 86.0 {
		t.Fatalf("expected active sports +0.20 HP nudge, got %.2f", actor.BaseStats[statHealth])
	}
	if gotRoy := ws.Contracts.Get(cRoy.ID); gotRoy.Amount != 190_000 {
		t.Fatalf("expected 5%% quarterly creative_royalty decay to 190000, got %d", gotRoy.Amount)
	}
	if gotTiny := ws.Contracts.Get(cTiny.ID); gotTiny.Active {
		t.Fatal("expected creative_royalty < 100 deactivated after decay")
	}

	// Pause sports via PausesSports injury & drain cash to pause robotics cleanly.
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Injury: &modern.InjuryCondition{Kind: "fracture", Severity: "moderate", MonthsLeft: 2, PausesSports: true},
	})
	bal := ws.Ledger.Balance(actor.ID, "usd")
	_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, hhID, "usd", bal, "drain", false)
	ws.Clock.Tick = 4
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("hobbies tick 4: %v", err)
	}
	hob4, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, reg, modern.CompHobbies)
	if !hob4.Hobbies[0].InjuryPaused || hob4.Hobbies[0].MonthsActive != 1 {
		t.Fatalf("expected basketball paused on injury at tick 4, got %+v", hob4.Hobbies[0])
	}
	if hob4.Hobbies[1].MonthsActive != 1 {
		t.Fatalf("expected robotics paused when broke at tick 4, got %+v", hob4.Hobbies[1])
	}
	if len(ctx.NewChronicle) == 0 || ctx.NewChronicle[len(ctx.NewChronicle)-1].Text.Key != "modern.chron.hobby_robotics_paused" {
		t.Fatalf("expected hobby_robotics_paused chronicle, got %+v", ctx.NewChronicle)
	}
}
