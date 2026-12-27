package career_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/career"
)

func TestV400Tier02AndTier1CareerSafetyHarassmentAndGigDeactivation(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(40501, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 100_000_000, "hh")
	cc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cc, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", IncomeTaxRate: 0.22, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
		RuleOfLaw: 55,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cc.ID, MedianFormalWage: 450_000, CostOfLivingMult: 1.0,
	})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 50_000_000, "firm")

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 80, "core:stat:stress": 35, "core:stat:education": 60, "core:stat:reputation": 25,
	}})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             26,
		BiologicalSex:        modern.BioSexFemale,
		CitizenshipCountryID: cc.ID,
		ResidenceCountryID:   cc.ID,
		ResidenceCityID:      city.ID,
		ActiveSideHustle:     modern.SideHustleGigDelivery,
		ActiveSideHustles:    []modern.ActiveSideHustleRecord{{HustleID: modern.SideHustleGigDelivery, MonthsActive: 6}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID:        firm.ID,
		EmployerCountryID: cc.ID,
		Currency:          "usd",
		MonthlySalary:     450_000,
		Performance:       70,
		TenureMonths:      6,
	})

	bus := kernel.NewEventBus()
	sys := career.New()
	sys.SetContentFilter("classroom")
	sys.SetLeaveOutFrightening(true)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	deactivated := false
	for tick := kernel.Tick(1); tick <= 180; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("career tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletWorkplaceHarassment {
				t.Fatal("expected classroom/leaveOutFrightening to suppress workplace harassment interrupt")
			}
		}
		pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if pcNow.ActiveSideHustle == "" && len(pcNow.ActiveSideHustles) == 0 {
			deactivated = true
			break
		}
	}
	if !deactivated {
		t.Fatal("expected gig-platform algorithmic deactivation to fire within 180 ticks")
	}

	sys.SetContentFilter("standard")
	sys.SetLeaveOutFrightening(false)
	var nilSys *career.System
	nilSys.SetContentFilter("classroom")
	nilSys.SetLeaveOutFrightening(true)
}
