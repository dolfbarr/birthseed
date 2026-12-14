package hobbies

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestHobbiesV0211CivicLifestyleMartialArtsSailingPhotography(t *testing.T) {
	t.Parallel()

	ws, reg, _, countryID, cityID := setupHobbiesTestWorld(21102)
	sys := New()

	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			statHealth:     70.0,
			statReputation: 15.0,
		},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, ResidenceCountryID: countryID, ResidenceCityID: cityID, CitizenshipCountryID: countryID,
		Innate: modern.InnateAttributes{Physique: 13, Intellect: 12, Charisma: 12, Willpower: 12},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyMartialArts, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCasual, Skill: 20, Active: true},
			{Discipline: modern.HobbyHikingOutdoors, Domain: modern.HobbyDomainCivicLifestyle, Tier: modern.HobbyTierCasual, Skill: 15, Active: true},
			{Discipline: modern.HobbyVolunteering, Domain: modern.HobbyDomainCivicLifestyle, Tier: modern.HobbyTierCasual, Skill: 10, Active: true},
			{Discipline: modern.HobbyGardening, Domain: modern.HobbyDomainCivicLifestyle, Tier: modern.HobbyTierCasual, Skill: 10, Active: true},
			{Discipline: modern.HobbyPhotography, Domain: modern.HobbyDomainArts, Tier: modern.HobbyTierCasual, Skill: 10, Active: true},
			{Discipline: modern.HobbySailing, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCompetitive, Skill: 30, Active: true},
		},
	})

	ws.Clock.Tick = 1
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("hobbies tick failed: %v", err)
	}
	if actor.BaseStats[statHealth] <= 70.0 {
		t.Fatalf("expected sports/martial_arts/hiking active hobby health gain, got %.2f", actor.BaseStats[statHealth])
	}
	if actor.BaseStats[statReputation] <= 15.0 {
		t.Fatalf("expected volunteering reputation gain, got %.2f", actor.BaseStats[statReputation])
	}
	hobAfter, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, reg, modern.CompHobbies)
	for _, r := range hobAfter.Hobbies {
		if r.Skill <= 10.0 && (r.Discipline == modern.HobbyVolunteering || r.Discipline == modern.HobbyGardening || r.Discipline == modern.HobbyPhotography) {
			t.Fatalf("expected new hobby %s to gain skill, got %.2f", r.Discipline, r.Skill)
		}
	}

	// Sports injury pauses sports/martial_arts while hiking_outdoors still grants +0.15 HP.
	hpBeforeInj := actor.BaseStats[statHealth]
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Injury: &modern.InjuryCondition{Kind: "fracture", Severity: "moderate", MonthsLeft: 2, PausesSports: true},
	})
	ws.Clock.Tick = 2
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("hobbies injured tick failed: %v", err)
	}
	hobInj, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, reg, modern.CompHobbies)
	if !hobInj.Hobbies[0].InjuryPaused || hobInj.Hobbies[1].InjuryPaused {
		t.Fatalf("expected martial_arts paused and hiking_outdoors unpaused, got %+v", hobInj.Hobbies[:2])
	}
	if actor.BaseStats[statHealth] <= hpBeforeInj {
		t.Fatalf("expected hiking_outdoors civic health delta during sports injury, before=%.2f after=%.2f", hpBeforeInj, actor.BaseStats[statHealth])
	}
}
