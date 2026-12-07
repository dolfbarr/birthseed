package household_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/household"
)

func runHouseholdBWTick(t *testing.T, rank int, legalStatus string) int {
	t.Helper()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(17130, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = ws.Ledger.Mint(0, pool.ID, kernel.ReserveCurrency, 50_000_000, "test:seed")
	cEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, HouseholdPoolID: pool.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cEnt.ID, MedianFormalWage: 400_000, CostOfLivingMult: 1.0,
	})
	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 15},
	})
	_ = ws.Ledger.Mint(0, actor.ID, kernel.ReserveCurrency, 20_000_000, "test:actor_cash")
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: cEnt.ID, ResidenceCityID: city.ID,
		LifestyleTier: modern.LifestyleModest, HousingMode: modern.HousingRoommates,
		LegalStatus: legalStatus,
	})
	if rank > 0 {
		_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
			Archetype: modern.SyndicateCartel,
			Rank:      rank,
		})
	}
	sys := household.New()
	ws.Clock.Tick = 1
	if err := sys.Tick(&kernel.TickContext{State: ws, Components: reg}); err != nil {
		t.Fatalf("Tick failed: %v", err)
	}
	got, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	return got.BandwidthUsed
}

func TestSyndicateRankAddsCrimeBandwidthAndClearsInCustody(t *testing.T) {
	t.Parallel()

	baseBW := runHouseholdBWTick(t, modern.SyndRankNone, modern.LegalStatusClean)
	capoBW := runHouseholdBWTick(t, modern.SyndRankCapo, modern.LegalStatusClean)
	if capoBW-baseBW != 26 {
		t.Fatalf("expected Capo CrimeBW +26, got delta=%d (base=%d capo=%d)", capoBW-baseBW, baseBW, capoBW)
	}
	prisonBW := runHouseholdBWTick(t, modern.SyndRankCapo, modern.LegalStatusIncarcerated)
	if prisonBW != baseBW {
		t.Fatalf("expected incarcerated state to zero CrimeBW (%d == base %d)", prisonBW, baseBW)
	}
}
