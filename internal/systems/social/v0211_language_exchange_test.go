package social_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/social"
)

func TestSocialV0211LanguageExchangeFunnelBoostsHostFluency(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(21104, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "ESP", Currency: "usd", CPIIndex: 1.0,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 400_000, Population: 100_000,
	})

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       90,
			"core:stat:stress":       20,
			"core:stat:education":    70,
			"core:stat:reputation":   20,
			"core:stat:credit_score": 700,
		},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Expats Abroad", AgeYears: 26, BirthTick: -26 * 12,
		CitizenshipCountryID: country.ID, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		LifestyleTier:        modern.LifestyleFrugal,
		ActiveLanguageCourse: modern.LangSpanish,
		LanguageFluencies:    map[string]float64{modern.LangSpanish: 40.0},
		Innate:               modern.InnateAttributes{Charisma: 16, Intellect: 12, Physique: 10, Willpower: 12},
	})

	sys := social.New(capPool.ID)
	bus := kernel.NewEventBus()
	boosted := false
	for tick := kernel.Tick(1); tick <= 60; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
			t.Fatalf("social tick %d failed: %v", tick, err)
		}
		pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if pcNow.LanguageFluencies[modern.LangSpanish] > 40.0 {
			boosted = true
			break
		}
	}
	if !boosted {
		t.Fatal("expected language_exchange funnel to trigger and raise Spanish fluency")
	}
}
