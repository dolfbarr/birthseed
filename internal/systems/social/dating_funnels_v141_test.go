package social

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestWHVSocialMultiplierActiveOnlyOnWorkingHoliday(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(141, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "usd"})
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	pcPlain := modern.PersonComponent{ResidenceCountryID: deu.ID}
	if mult := whvSocialMult(ctx, pcPlain); mult != 1.0 {
		t.Fatalf("expected 1.0x without WHV, got %v", mult)
	}
	pcWHV := modern.PersonComponent{
		ResidenceCountryID: deu.ID,
		ActiveVisas: []modern.VisaRecord{{
			CountryISO3: "DEU", CountryID: deu.ID, Kind: modern.VisaWorkingHoliday,
			GrantedAtTick: 0, ExpiresAtTick: 12, WorkRight: modern.WorkRightSeasonal,
		}},
	}
	if mult := whvSocialMult(ctx, pcWHV); mult != 2.2 {
		t.Fatalf("expected 2.2x with active WHV, got %v", mult)
	}
}

func TestV142CrossBorderFriendDecayAndNomadBurnout(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(142, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	usa := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd"})
	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "eur"})
	ber := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(ber, reg, modern.CompCity, modern.CityComponent{CountryID: deu.ID, Population: 3_700_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, ResidenceCountryID: usa.ID,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{})
	ws.ActiveActorID = actor.ID

	localFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90}})
	_ = kernel.SetComponent(localFriend, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 28, ResidenceCountryID: usa.ID})
	abroadFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90}})
	_ = kernel.SetComponent(abroadFriend, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 28, ResidenceCountryID: deu.ID})

	eLocal := ws.Graph.Add(kernel.Relation{From: actor.ID, To: localFriend.ID, Kind: kernel.RelFriend, Symmetric: true, Strength: 70})
	eAbroad := ws.Graph.Add(kernel.Relation{From: actor.ID, To: abroadFriend.ID, Kind: kernel.RelFriend, Symmetric: true, Strength: 70})

	sys := New(0)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("social tick: %v", err)
	}
	if ws.Graph.Get(eAbroad.ID).Strength >= ws.Graph.Get(eLocal.ID).Strength {
		t.Fatalf("expected 2.0x cross-border friend decay: local=%.2f abroad=%.2f",
			ws.Graph.Get(eLocal.ID).Strength, ws.Graph.Get(eAbroad.ID).Strength)
	}

	// NomadBurnoutActive applies -30% local friend formation inside trySpawnOrganicFriend without error.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, ResidenceCountryID: deu.ID, ResidenceCityID: ber.ID, NomadBurnoutActive: true,
	})
	for i := 2; i <= 20; i++ {
		ws.Clock.Tick = kernel.Tick(i)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("nomad organic tick %d: %v", i, err)
		}
	}
}
