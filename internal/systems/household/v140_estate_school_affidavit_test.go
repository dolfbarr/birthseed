package household

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV140SchoolTransitionAffidavitAndUnifiedParentEstate(t *testing.T) {
	ws := kernel.NewWorldState(1405, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	comps := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(comps); err != nil {
		t.Fatal(err)
	}
	bus := kernel.NewEventBus()

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, kernel.ReserveCurrency, 100_000_000_000, "test:seed")
	_ = ws.Ledger.Mint(0, hhPool.ID, kernel.ReserveCurrency, 100_000_000_000, "test:seed")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, comps, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, CPIIndex: 1.0,
		InheritanceTaxRate: 0.40, TreasuryID: treasury.ID, HouseholdPoolID: hhPool.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, comps, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 400_000, MonthlyDepthUSD: 1_000_000_000,
	})

	// 1. Actor sponsoring a low-cash arrived relative (Affidavit of Support) + child with SchoolTransitionMonths & BilingualImmersion.
	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10, "core:stat:education": 50},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, kernel.ReserveCurrency, 5_000_000, "test:actor_cash")

	sponsoredRel := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 10},
	})
	_ = kernel.SetComponent(sponsoredRel, comps, modern.CompPerson, modern.PersonComponent{
		ResidenceCountryID: country.ID, ResidenceCityID: city.ID, AgeYears: 68,
	})

	child := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 95, "core:stat:stress": 5, "core:stat:education": 20},
	})
	_ = kernel.SetComponent(child, comps, modern.CompPerson, modern.PersonComponent{
		ResidenceCountryID: country.ID, ResidenceCityID: city.ID, AgeYears: 9,
		SchoolStatus: modern.SchoolStatusEnrolled, ChildSchoolPlan: modern.ChildSchoolPublic,
		SchoolTransitionMonths: 2, HeritageLangIDs: []string{"de"}, HeritageLangPlan: modern.HeritagePlanBilingualImmersion,
	})

	_ = kernel.SetComponent(actor, comps, modern.CompPerson, modern.PersonComponent{
		ResidenceCountryID: country.ID, ResidenceCityID: city.ID, AgeYears: 34,
		HousingMode: modern.HousingRent, LifestyleTier: modern.LifestyleModest,
		SponsoredRelatives: []modern.SponsorshipRecord{{
			RelativeID: sponsoredRel.ID, TargetCountryID: country.ID, TargetISO3: "USA",
			Status: modern.SponsorshipStatusArrived, SponsorshipUntilTick: 60,
		}},
	})

	sys := New()
	ctx := &kernel.TickContext{State: ws, Components: comps, Bus: bus}
	ws.Clock.Tick = 5
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("household tick: %v", err)
	}
	cAfter, _, _ := kernel.GetComponent[modern.PersonComponent](child, comps, modern.CompPerson)
	if cAfter.SchoolTransitionMonths != 1 {
		t.Fatalf("expected SchoolTransitionMonths decremented to 1, got %d", cAfter.SchoolTransitionMonths)
	}
	if ws.Ledger.Balance(sponsoredRel.ID, kernel.ReserveCurrency) <= 0 {
		t.Fatal("expected Affidavit of Support transfer to low-cash sponsored relative")
	}

	// 2. Unified NPC parent estate settlement with equity holding + loan payoff + inheritance tax.
	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	_ = ws.Ledger.Mint(0, parent.ID, kernel.ReserveCurrency, 100_000, "test:parent_cash")
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, comps, modern.CompMarket, modern.MarketComponent{CountryID: country.ID, Currency: kernel.ReserveCurrency, Price: 100_000})
	ws.Graph.Add(kernel.Relation{From: parent.ID, To: mkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 20_000_000}})
	loan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(loan, comps, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindAuto, Currency: kernel.ReserveCurrency, LenderID: hhPool.ID, RemainingPrincipal: 500_000,
	})
	ws.Graph.Add(kernel.Relation{From: parent.ID, To: loan.ID, Kind: kernel.RelOwes})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 80})
	ws.Graph.Add(kernel.Relation{From: parent.ID, To: actor.ID, Kind: kernel.RelChild, Strength: 80})
	_ = kernel.SetComponent(parent, comps, modern.CompPerson, modern.PersonComponent{
		ResidenceCountryID: country.ID, TaxResidencyCountryID: country.ID, AgeYears: 75,
	})
	actorPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, comps, modern.CompPerson)
	handleLastSurvivingParentEstate(ctx, actor, &actorPC, parent.ID)
	if ws.Ledger.Balance(treasury.ID, kernel.ReserveCurrency) <= 0 {
		t.Fatal("expected estate tax collected on multi-asset NPC parent estate above exemption")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed: %v", err)
	}
}
