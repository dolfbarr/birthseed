package events_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/events"
)

func TestV2150StoryletPredicatesEnvHazeOutageAndCohortCheckin(t *testing.T) {
	t.Parallel()

	ws := kernel.NewWorldState(2150, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 0, 0, 0)
	comps := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(comps)

	cEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cEnt, comps, modern.CompCountry, modern.CountryComponent{ISO3: "IND", Currency: kernel.ReserveCurrency})
	cityEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityEnt, comps, modern.CompCity, modern.CityComponent{
		CountryID:             cEnt.ID,
		PM25AnnualUgM3:        58.0,
		PowerOutageMonthlyAvg: 12.0,
		WildfireAnnualProb:    0.05,
	})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 20, "core:stat:education": 50},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears:                18,
		ResidenceCountryID:      cEnt.ID,
		ResidenceCityID:         cityEnt.ID,
		CitizenshipCountryID:    cEnt.ID,
		ReligionID:              "hinduism",
		TraditionalLivelihoodID: modern.LivelihoodAdivasiForest,
		Heritage:                []modern.HeritageShare{{EthnicityID: "roma", WeightBPS: 5000}},
	})

	stClassroomBlocked := modern.StoryletDef{
		ID:                  "test_classroom_blocked",
		TitleKey:            "modern.story.personal_trauma_crisis.title",
		BodyKey:             "modern.story.personal_trauma_crisis.body",
		Category:            "health",
		Critical:            true,
		SuppressInClassroom: true,
		Weight:              10.0,
		Choices:             []modern.StoryletChoiceDef{{ID: "c1", LabelKey: "modern.story.personal_trauma_crisis.c1", GrantChronicKind: modern.MHKindPTSDGrief}},
	}
	sys := events.New([]modern.StoryletDef{stClassroomBlocked})
	sys.SetContentFilter("classroom")
	ws.Clock.Tick = 3
	ctx := &kernel.TickContext{State: ws, Components: comps, Bus: kernel.NewEventBus()}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("events tick: %v", err)
	}
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected SuppressInClassroom storylet blocked in classroom mode")
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, comps, modern.CompPerson)
	if len(pc.CohortPeerCheckinAgesSeen) != 1 || pc.CohortPeerCheckinAgesSeen[0] != 18 {
		t.Fatalf("expected Age 18 offline cohort peer check-in recorded, got %v", pc.CohortPeerCheckinAgesSeen)
	}

	// Exercise all v2.15.0 predicates (RequireExpat, RequireReligions, RequireHeritageIDs, RequireDiasporaNetwork,
	// RequireStateless, RequireUnregisteredBirth, RequireReturningDay, RequireTraditionalLivelihood, RequireBilateralFriction)
	// plus GrantChronicKind & PM2.5/power outage ticks with and without mitigation items.
	cHost := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cHost, comps, modern.CompCountry, modern.CountryComponent{ISO3: "PAK", Currency: kernel.ReserveCurrency})
	ws.Graph.Add(kernel.Relation{From: cEnt.ID, To: cHost.ID, Kind: kernel.RelHistoricalScar, Symmetric: true, Strength: -0.75})
	pc.ResidenceCountryID = cHost.ID
	pc.StatelessCohortID = modern.StatelessRohingya
	pc.SetBirthRegistered(false)
	_ = kernel.SetComponent(actor, comps, modern.CompPerson, pc)

	stAmbient := modern.StoryletDef{
		ID:                           "v215_test_all_preds",
		TitleKey:                     "modern.story.personal_trauma_crisis.title",
		BodyKey:                      "modern.story.personal_trauma_crisis.body",
		Category:                     "social",
		Critical:                     false,
		Weight:                       100.0,
		RequireExpat:                 true,
		RequireReligions:             []string{"hinduism"},
		RequireHeritageIDs:           []string{"roma"},
		RequireDiasporaNetwork:       modern.DiasporaRoma,
		RequireStateless:             true,
		RequireUnregisteredBirth:     true,
		RequireReturningDay:          true,
		RequireTraditionalLivelihood: true,
		RequireBilateralFriction:     true,
		Choices:                      []modern.StoryletChoiceDef{{ID: "c1", LabelKey: "modern.story.personal_trauma_crisis.c1", GrantChronicKind: modern.MHKindPTSDGrief}},
	}
	stFailExpat := modern.StoryletDef{ID: "fail_rel", RequireReligions: []string{"judaism"}, Weight: 1.0, Choices: []modern.StoryletChoiceDef{{ID: "c1"}}}
	stFailHer := modern.StoryletDef{ID: "fail_her", RequireHeritageIDs: []string{"sami"}, Weight: 1.0, Choices: []modern.StoryletChoiceDef{{ID: "c1"}}}
	stFailDia := modern.StoryletDef{ID: "fail_dia", RequireDiasporaNetwork: modern.DiasporaKurdish, Weight: 1.0, Choices: []modern.StoryletChoiceDef{{ID: "c1"}}}

	sys2 := events.New([]modern.StoryletDef{stAmbient, stFailExpat, stFailHer, stFailDia})
	sys2.SetContentFilter("standard")
	for tick := kernel.Tick(6); tick <= 36; tick += 3 {
		ws.Clock.Tick = tick
		if err := sys2.Tick(ctx); err != nil {
			t.Fatalf("events tick %d: %v", tick, err)
		}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, comps, modern.CompHealth)
	if _, hasPTSD := modern.HasChronic(&hc, modern.MHKindPTSDGrief); !hasPTSD {
		t.Fatalf("expected GrantChronicKind to grant ptsd_grief")
	}

	// Add solar_backup + water_air_filtration items and run more ticks to cover mitigated env paths.
	for _, defID := range []string{"solar_backup", "water_air_filtration"} {
		it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: defID, Alive: true})
		_ = kernel.SetComponent(it, comps, modern.CompItem, modern.ItemComponent{DefID: defID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns})
	}
	for tick := kernel.Tick(39); tick <= 60; tick += 3 {
		ws.Clock.Tick = tick
		_ = sys2.Tick(ctx)
	}
}
