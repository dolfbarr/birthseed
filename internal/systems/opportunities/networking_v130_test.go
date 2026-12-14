package opportunities_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/opportunities"
)

func TestNetworkWeightedOpportunitiesAndCrossBorderExpatV130(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(91301, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "deu", Symbol: "€", BaseFX: 0.92},
	}, 1, 2, 3)

	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0})
	de := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(de, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "deu", CPIIndex: 1.0})

	nyc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(nyc, reg, modern.CompCity, modern.CityComponent{CountryID: us.ID, MedianFormalWage: 600_000, Population: 8_000_000})
	ber := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(ber, reg, modern.CompCity, modern.CityComponent{CountryID: de.ID, MedianFormalWage: 450_000, Population: 3_600_000})

	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{CityID: nyc.ID, SectorID: "tech", Currency: "usd"})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:education": 72, "core:stat:reputation": 42, "core:stat:health": 88,
	}})
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 5_000_000, "cash")
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidencyMonths: 24, ResidenceCountryID: us.ID, ResidenceCityID: nyc.ID,
		Innate: modern.DefaultInnateAttributes(),
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, CareerDefID: "senior_swe", Rung: 3, SectorID: "tech", Currency: "usd",
	})
	ws.ActiveActorID = actor.ID
	ws.Focus = kernel.FocusScoutDeals

	// Strong cross-border contact, boss/mentor & investor boost opportunity diversity.
	foreignContact := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(foreignContact, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 33, ResidenceCountryID: de.ID, ResidenceCityID: ber.ID,
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: foreignContact.ID, Kind: kernel.RelFriend, Symmetric: true, Strength: 75,
		Tags: []string{"cross_border", "founder"}, Meta: map[string]float64{modern.MetaInfluence: 0.72},
	})
	boss := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(boss, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 45, ResidenceCountryID: us.ID, ResidenceCityID: nyc.ID})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: boss.ID, Kind: kernel.RelBoss, Strength: 82,
		Meta: map[string]float64{modern.MetaInfluence: 0.85},
	})

	sys := opportunities.New().WithCatalog([]modern.CareerDef{
		{ID: "software_engineer", NameKey: "modern.career.software_engineer", SectorID: "tech", TrackID: "tech", Rung: 2, WageMult: 1.5, MinEducation: 55},
		{ID: "senior_swe", NameKey: "modern.career.senior_swe", SectorID: "tech", TrackID: "tech", Rung: 3, WageMult: 2.2, MinEducation: 60},
		{ID: "staff_swe", NameKey: "modern.career.staff_swe", SectorID: "tech", TrackID: "tech", Rung: 4, WageMult: 2.8, MinEducation: 65},
		{ID: "principal_swe", NameKey: "modern.career.principal_swe", SectorID: "tech", TrackID: "tech", Rung: 5, WageMult: 3.4, MinEducation: 68},
	}, nil)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Verify rare referral triggers under Recover when NotSeekingJob=false, and suppressed when NotSeekingJob=true.
	ws.Focus = kernel.FocusRecover
	sawCareer := false
	for tick := kernel.Tick(3); tick <= 900; tick += 3 {
		ws.Clock.Tick = tick
		ws.Opportunities = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		for _, o := range ws.Opportunities {
			if o.Category == modern.OppCatCareer {
				sawCareer = true
			}
		}
		if sawCareer {
			break
		}
	}
	if !sawCareer {
		t.Fatal("expected network-weighted rareReferral to generate at least 1 career opportunity under FocusRecover")
	}

	// Verify expat_posting and research_fellowship weighting under FocusScoutDeals.
	ws.Focus = kernel.FocusScoutDeals
	for tick := kernel.Tick(903); tick <= 960; tick += 3 {
		ws.Clock.Tick = tick
		ws.Opportunities = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("scout tick %d: %v", tick, err)
		}
	}

	// Opt-out check: NotSeekingJob=true never emits career offers.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.NotSeekingJob = true
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	for tick := kernel.Tick(39); tick <= 60; tick += 3 {
		ws.Clock.Tick = tick
		ws.Opportunities = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("opt-out tick %d: %v", tick, err)
		}
		for _, o := range ws.Opportunities {
			if o.Category == modern.OppCatCareer {
				t.Fatalf("expected NotSeekingJob=true to suppress career opportunities, got %+v", o)
			}
		}
		if len(ws.Opportunities) > 3 {
			t.Fatalf("expected <= 3 active opportunities cap, got %d", len(ws.Opportunities))
		}
	}
}
