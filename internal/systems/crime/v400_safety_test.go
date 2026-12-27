package crime

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV400Tier02CrimeSafetyClassroomAndLeaveOutFrightening(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(40201, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 500_000_000, "cap")
	cc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cc, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:                "USA",
		Currency:            "usd",
		RuleOfLaw:           30.0,
		HomicideRatePer100K: 25.0,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID:        cc.ID,
		MedianFormalWage: 400_000,
	})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 80, "core:stat:stress": 30, "core:stat:reputation": 20,
	}})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             24,
		ResidenceCountryID:   cc.ID,
		ResidenceCityID:      city.ID,
		CitizenshipCountryID: cc.ID,
		IllicitHeat:          95.0,
		RacketActive:         true,
	})

	sys := New(capPool.ID)
	sys.SetContentFilter("classroom")
	sys.SetLeaveOutFrightening(true)
	bus := kernel.NewEventBus()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	for tick := kernel.Tick(1); tick <= 36; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("classroom crime tick %d: %v", tick, err)
		}
		if len(ws.PendingInterrupts) != 0 {
			t.Fatalf("expected zero crime interrupts in classroom mode, got %+v", ws.PendingInterrupts)
		}
	}

	sys.SetContentFilter("standard")
	sys.SetLeaveOutFrightening(true)
	ws.PendingInterrupts = nil
	for tick := kernel.Tick(37); tick <= 72; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("leaveOutFrightening crime tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == "public_expression_citation" || intr.StoryletID == "violent_victimization" {
				t.Fatalf("unexpected frightening crime interrupt %q under leaveOutFrightening", intr.StoryletID)
			}
		}
	}

	var nilSys *System
	nilSys.SetContentFilter("classroom")
	nilSys.SetLeaveOutFrightening(true)
	sys.SetLeaveOutFrightening(false)
}
