package career_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/career"
)

func TestV0170CriminalCollateralCareerFilteringAndGEDOffset(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(17030, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 100_000_000, "hh")
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{"modern:stat:unemployment": 0.04}})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.22, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: us.ID, MedianFormalWage: 500_000, Population: 3_000_000})

	for _, sec := range []string{"defense", "finance", "retail"} {
		f := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
		_ = kernel.SetComponent(f, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, SectorID: sec, Currency: "usd", Headcount: 20})
	}

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		Tags: map[string]bool{"prison_ged": true},
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health": 90, "core:stat:stress": 15, "core:stat:education": 80, "core:stat:reputation": 20,
		},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 29, ResidenceCountryID: us.ID, ResidenceCityID: city.ID,
		JobSearchActive: true,
		CriminalRecord: []modern.ConvictionRecord{
			{ID: "c1", OffenseID: modern.OffenseBurglary, Class: modern.OffenseClassFelProperty, CountryISO3: "USA", ConvictedTick: 1, CompletedTick: 24, SentenceMonths: 18},
		},
	})
	ws.ActiveActorID = actor.ID
	ws.Focus = kernel.FocusGrindCareer

	sys := career.New().WithCatalog([]modern.CareerDef{
		{ID: "junior_defense_analyst", NameKey: "modern.career.junior_defense_analyst", SectorID: "defense", TrackID: "defense", Rung: 1, WageMult: 1.4, MinEducation: 40, BandwidthCost: 30},
		{ID: "investment_associate", NameKey: "modern.career.investment_associate", SectorID: "finance", TrackID: "finance", Rung: 2, WageMult: 2.0, MinEducation: 45, BandwidthCost: 35},
		{ID: "retail_associate", NameKey: "modern.career.retail_associate", SectorID: "retail", TrackID: "retail", Rung: 1, WageMult: 0.9, MinEducation: 20, BandwidthCost: 25},
	}, nil)

	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	gotRetail := false
	for tick := kernel.Tick(1); tick <= 12; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("career tick %d: %v", tick, err)
		}
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if pc.ActiveInterview != nil {
			if pc.ActiveInterview.CareerDefID != "retail_associate" {
				t.Fatalf("expected felony collateral to block defense/finance R2+ and pick retail_associate, got %s", pc.ActiveInterview.CareerDefID)
			}
			gotRetail = true
			break
		}
	}
	if !gotRetail {
		t.Fatal("expected felon with prison_ged to receive retail_associate interview invite within 12 ticks")
	}
}
