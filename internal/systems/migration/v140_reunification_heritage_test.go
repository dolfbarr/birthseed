package migration

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV140FamilyReunificationArrivalAndChildHeritageLanguagePlans(t *testing.T) {
	ws := kernel.NewWorldState(1404, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.92},
	}, 1, 2, 3)
	comps := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(comps); err != nil {
		t.Fatal(err)
	}
	bus := kernel.NewEventBus()

	hhUSA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	usa := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(usa, comps, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, CPIIndex: 1.0, HouseholdPoolID: hhUSA.ID, PrimaryLangs: []string{"en"},
	})
	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(deu, comps, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", CPIIndex: 1.0, PrimaryLangs: []string{"de"},
	})
	nyc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(nyc, comps, modern.CompCity, modern.CityComponent{CountryID: usa.ID, MedianFormalWage: 500_000, MonthlyDepthUSD: 10_000_000_000})
	ber := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(ber, comps, modern.CompCity, modern.CityComponent{CountryID: deu.ID, MedianFormalWage: 400_000})

	sponsor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = sponsor.ID
	_ = ws.Ledger.Mint(0, sponsor.ID, kernel.ReserveCurrency, 10_000_000, "test:seed")

	// Sponsored abroad minor child (triggers <12 heritage seeding on arrival) + denied abroad relative.
	relChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(relChild, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears: 9, CitizenshipCountryID: deu.ID, ResidenceCountryID: deu.ID, ResidenceCityID: ber.ID,
		LanguageFluencies: map[string]float64{"de": 98.0},
	})
	_ = kernel.SetComponent(relChild, comps, modern.CompCareer, modern.CareerComponent{
		EmployerID: 999, EmployerCountryID: deu.ID, RemoteTier: "onsite", MonthlySalary: 100_000,
	})
	ws.Graph.Add(kernel.Relation{From: sponsor.ID, To: relChild.ID, Kind: kernel.RelChild, Strength: 90})
	ws.Graph.Add(kernel.Relation{From: relChild.ID, To: sponsor.ID, Kind: kernel.RelParent, Strength: 90})

	// Second child with HeritagePlanNone to verify critical-period <12 attrition bypasses >=95 immunity.
	attritChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(attritChild, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears: 8, CitizenshipCountryID: usa.ID, ResidenceCountryID: usa.ID, ResidenceCityID: nyc.ID,
		HeritageLangIDs: []string{"de"}, HeritageLangPlan: modern.HeritagePlanNone, EmigratedUnderAge12: true,
		LanguageFluencies: map[string]float64{"en": 95.0, "de": 98.0},
	})
	ws.Graph.Add(kernel.Relation{From: attritChild.ID, To: sponsor.ID, Kind: kernel.RelParent, Strength: 85})

	// Third child on WeekendSchool plan (charges parent monthly fee).
	schoolChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(schoolChild, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears: 10, CitizenshipCountryID: usa.ID, ResidenceCountryID: usa.ID, ResidenceCityID: nyc.ID,
		HeritageLangIDs: []string{"de"}, HeritageLangPlan: modern.HeritagePlanWeekendSchool,
		LanguageFluencies: map[string]float64{"en": 95.0, "de": 30.0},
	})
	ws.Graph.Add(kernel.Relation{From: schoolChild.ID, To: sponsor.ID, Kind: kernel.RelParent, Strength: 85})

	remC := ws.Contracts.Add(kernel.Contract{Kind: "remittance", Payer: sponsor.ID, Payee: relChild.ID, Resource: kernel.ReserveCurrency, Amount: 50_000, Active: true})
	_ = kernel.SetComponent(sponsor, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears: 38, CitizenshipCountryID: usa.ID, ResidenceCountryID: usa.ID, ResidenceCityID: nyc.ID,
		Remittances: []modern.RemittanceOrder{{ID: "r1", RecipientID: relChild.ID, ContractID: remC.ID, Active: true}},
		SponsoredRelatives: []modern.SponsorshipRecord{{
			RelativeID: relChild.ID, TargetCountryID: usa.ID, TargetISO3: "USA",
			RelationKind: kernel.RelChild, FiledTick: 1, ApproveTick: 3, Status: modern.SponsorshipStatusQueued,
		}},
	})

	sys := New()
	ctx := &kernel.TickContext{State: ws, Components: comps, Bus: bus}
	for tick := kernel.Tick(1); tick <= 6; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("migration tick %d: %v", tick, err)
		}
	}

	acAfter, _, _ := kernel.GetComponent[modern.PersonComponent](attritChild, comps, modern.CompPerson)
	if acAfter.LanguageFluencies["de"] >= 98.0 {
		t.Fatalf("expected <12 HeritagePlanNone attrition below 98, got %v", acAfter.LanguageFluencies["de"])
	}
	scAfter, _, _ := kernel.GetComponent[modern.PersonComponent](schoolChild, comps, modern.CompPerson)
	if scAfter.LanguageFluencies["de"] <= 30.0 {
		t.Fatalf("expected weekend_school fluency gain above 30, got %v", scAfter.LanguageFluencies["de"])
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed: %v", err)
	}
}
