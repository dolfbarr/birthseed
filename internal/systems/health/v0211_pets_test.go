package health

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestHealthV0211FiveSpeciesPetUpkeepAndHorseHealthBonus(t *testing.T) {
	t.Parallel()

	ws, reg, _, countryID, cityID := setupHealthTestWorld(21103)
	sys := New()

	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			statHealth:     76.0,
			statStress:     20.0,
			statEfficiency: 1.0,
		},
	})
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 500_000, "seed")
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, ResidenceCountryID: countryID, ResidenceCityID: cityID, CitizenshipCountryID: countryID,
		Innate: modern.InnateAttributes{Physique: 12, Intellect: 12, Charisma: 12, Willpower: 12},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Pets: []modern.PetRecord{
			{ID: "p_bird", Species: modern.PetSpeciesBird, NameKey: "modern.pet.name.bird.0", AgeMonths: 12, LifespanMonths: 120, Health: 90},
			{ID: "p_horse", Species: modern.PetSpeciesHorse, NameKey: "modern.pet.name.horse.0", AgeMonths: 48, LifespanMonths: 240, Health: 90},
		},
	})

	ws.Clock.Tick = 1
	balBefore := ws.Ledger.Balance(actor.ID, "usd")
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("health pet tick failed: %v", err)
	}
	balAfter := ws.Ledger.Balance(actor.ID, "usd")
	expectedCost := modern.PetSpeciesSpec(modern.PetSpeciesBird).UpkeepUSD + modern.PetSpeciesSpec(modern.PetSpeciesHorse).UpkeepUSD
	if balBefore-balAfter != expectedCost {
		t.Fatalf("expected bird+horse upkeep=%d, got %d", expectedCost, balBefore-balAfter)
	}
	if actor.BaseStats[statHealth] <= 76.0 {
		t.Fatalf("expected healthy paid horse to grant +0.25/mo HP boost, got %.2f", actor.BaseStats[statHealth])
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation check failed: %v", err)
	}
}
