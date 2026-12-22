package hobbies

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2210PastimesUpkeepLongevityAndReputationTick(t *testing.T) {
	t.Parallel()

	ws, reg, hhPoolID, countryID, cityID := setupHobbiesTestWorld(22102)
	sys := New()

	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			statHealth:     75.0,
			statReputation: 10.0,
		},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, kernel.ReserveCurrency, 500_000, "test:actor_cash")

	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             30,
		ResidenceCountryID:   countryID,
		ResidenceCityID:      cityID,
		CitizenshipCountryID: countryID,
		BandwidthCap:         100,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyWalking, Domain: modern.HobbyDomainCivicLifestyle, Tier: modern.HobbyTierCasual, Skill: 20, Active: true, BandwidthCost: 1},
			{Discipline: modern.HobbySauna, Domain: modern.HobbyDomainCivicLifestyle, Tier: modern.HobbyTierCasual, Skill: 20, Active: true, BandwidthCost: 1},
			{Discipline: modern.HobbyBirdwatching, Domain: modern.HobbyDomainCivicLifestyle, Tier: modern.HobbyTierCasual, Skill: 20, Active: true, BandwidthCost: 2},
			{Discipline: modern.HobbyGolf, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCasual, Skill: 30, Active: true, BandwidthCost: 6},
			{Discipline: modern.HobbyBowling, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCasual, Skill: 25, Active: true, BandwidthCost: 2},
		},
	})

	hhBefore := ws.Ledger.Balance(hhPoolID, kernel.ReserveCurrency)
	ws.Clock.Tick = 1
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("hobbies Tick: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
	if actor.BaseStats[statHealth] <= 75 || actor.BaseStats[statReputation] <= 10 {
		t.Fatalf("expected health & reputation lift from v2210 pastimes: hp=%v rep=%v", actor.BaseStats[statHealth], actor.BaseStats[statReputation])
	}
	if ws.Ledger.Balance(hhPoolID, kernel.ReserveCurrency) <= hhBefore {
		t.Fatal("expected adult club/gear upkeep transferred to household pool via SFC")
	}
}
