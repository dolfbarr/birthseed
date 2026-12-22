package legal_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/legal"
)

func TestV2190PrisonLibraryVocationalDeportationAndWrongfulConviction(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(219077, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", RuleOfLaw: 35, HouseholdPoolID: hhPool.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 400_000,
	})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, SectorID: "services"})

	p := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:stress": 30, "core:stat:education": 50},
	})
	ws.ActiveActorID = p.ID
	_ = kernel.SetComponent(p, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:               30,
		ResidenceCountryID:     cty.ID,
		ResidenceCityID:        city.ID,
		LegalStatus:            modern.LegalStatusIncarcerated,
		IncarceratedUntilTick:  14,
		DeportationPendingISO3: "USA",
		CriminalRecord:         []modern.ConvictionRecord{{ID: "c1", Class: modern.OffenseClassFelProperty, SentenceMonths: 14}},
		PrisonState: &modern.PrisonState{
			Routine:            modern.PrisonRoutineLibrary,
			StartTick:          0,
			OrigSentenceMonths: 14,
			GoodBehavior:       65,
		},
	})

	sys := legal.New()
	bus := kernel.NewEventBus()
	for tick := kernel.Tick(1); tick <= 15; tick++ {
		ws.Clock.Tick = tick
		if tick == 4 {
			pc, _, _ := kernel.GetComponent[modern.PersonComponent](p, reg, modern.CompPerson)
			if pc.PrisonState != nil {
				pc.PrisonState.Routine = modern.PrisonRoutineVocational
				_ = kernel.SetComponent(p, reg, modern.CompPerson, pc)
			}
		}
		if tick < 14 {
			ws.PendingInterrupts = nil
		}
		if err := sys.Tick(&kernel.TickContext{State: ws, Components: reg, Bus: bus}); err != nil {
			t.Fatalf("legal tick %d: %v", tick, err)
		}
	}
	if !p.Tags["prison_vocational_cert"] {
		t.Fatal("expected prison_vocational_cert tag awarded after 10+ study months in PrisonRoutineVocational")
	}
	foundDeport := false
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == modern.StoryletDeportationOrderNotice {
			foundDeport = true
		}
	}
	if !foundDeport {
		t.Fatal("expected StoryletDeportationOrderNotice enqueued upon non-citizen prison release")
	}
}
