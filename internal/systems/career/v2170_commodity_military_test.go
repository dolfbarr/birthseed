package career_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/career"
)

func TestV2170CommodityWagesAndMilitaryOfficerBoards(t *testing.T) {
	t.Parallel()

	comps := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(comps)
	ws := kernel.NewWorldState(7718, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	ws.Clock.Tick = 10
	bus := kernel.NewEventBus()

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:usa", Alive: true})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:nyc", Alive: true})
	treas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:treas_usa", Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:hh_usa", Alive: true})
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, DefID: "modern:market:global:commodities", Alive: true})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:mine_usa", Alive: true})
	_ = kernel.SetComponent(cty, comps, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: treas.ID, HouseholdPoolID: hhPool.ID, IncomeTaxRate: 0.0,
	})
	_ = kernel.SetComponent(city, comps, modern.CompCity, modern.CityComponent{CountryID: cty.ID, MedianFormalWage: 500_000})
	_ = kernel.SetComponent(mkt, comps, modern.CompMarket, modern.MarketComponent{
		AssetClass: modern.AssetClassCommodity, Price: 14_250, // +50% boom -> ~1.20x wage uplift
	})
	_ = kernel.SetComponent(firm, comps, modern.CompFirm, modern.FirmComponent{CityID: city.ID, SectorID: "energy", Currency: "usd"})
	_ = ws.Ledger.Mint(ws.Clock.Tick, firm.ID, "usd", 50_000_000, "test:firm_cash")

	// 1. Mining commodity-indexed pay boom.
	miner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:miner", Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 20, "core:stat:education": 55}})
	_ = kernel.SetComponent(miner, comps, modern.CompPerson, modern.PersonComponent{AgeYears: 28, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID})
	_ = kernel.SetComponent(miner, comps, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCountryID: cty.ID, EmployerCityID: city.ID,
		CareerDefID: "mining_engineer", SectorID: "energy", TrackID: "mining", Rung: 2,
		Currency: "usd", MonthlySalary: 1_000_000, BaseMonthlySalary: 1_000_000, Performance: 65,
	})

	// 2. Military aviator tracking service months, GI-Bill (36m), 20-year pension (240m), and Officer Promotion Board.
	officer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:officer", Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 85, "core:stat:stress": 20, "core:stat:education": 80, "core:stat:reputation": 60}})
	ws.ActiveActorID = officer.ID
	_ = kernel.SetComponent(officer, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears: 42, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		MilitaryServiceMonths: 239,
		Degrees:               []string{modern.DegreeMasters},
		Military: &modern.MilitaryCareerState{
			OfficerGrade:           2,
			BoardMonthsUntilReview: 1,
			AviationDutyMonths:     59,
			ObligationMonthsLeft:   1,
		},
	})
	_ = kernel.SetComponent(officer, comps, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCountryID: cty.ID, EmployerCityID: city.ID,
		CareerDefID: "military_aviator", SectorID: "defense", TrackID: "military", Rung: 3,
		Currency: "usd", MonthlySalary: 1_000_000, BaseMonthlySalary: 1_000_000, Performance: 95,
	})
	ws.Graph.Add(kernel.Relation{Kind: kernel.RelEmployedBy, From: officer.ID, To: firm.ID})

	sys := career.New()
	ctx := &kernel.TickContext{State: ws, Components: comps, Bus: bus}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("career tick: %v", err)
	}

	if bal := ws.Ledger.Balance(miner.ID, "usd"); bal <= 1_100_000 {
		t.Fatalf("expected commodity-boom mining wage > 1,100,000, got %d", bal)
	}
	opc, _, _ := kernel.GetComponent[modern.PersonComponent](officer, comps, modern.CompPerson)
	if opc.MilitaryServiceMonths != 240 {
		t.Fatalf("MilitaryServiceMonths=%d, want 240", opc.MilitaryServiceMonths)
	}
	if opc.Military == nil || !opc.Military.GIBillEligible || !opc.Military.PensionVested || !modern.HasMilitaryAviatorATPLCredit(opc.Military) {
		t.Fatalf("expected GI-Bill, 20y pension vested, and 60m ATPL credit, got %+v", opc.Military)
	}
	if opc.Military.ObligationMonthsLeft != 0 {
		t.Fatalf("expected obligation decremented to 0, got %d", opc.Military.ObligationMonthsLeft)
	}

	// 3. Up-or-Out separation after 2 non-selections on low-performance officer.
	sepOff := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:sep_off", Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 20, "core:stat:education": 35, "core:stat:reputation": -10}})
	_ = kernel.SetComponent(sepOff, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears: 38, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		Military: &modern.MilitaryCareerState{
			OfficerGrade:           5,
			BoardMonthsUntilReview: 1,
			BoardNonSelections:     1,
		},
	})
	_ = kernel.SetComponent(sepOff, comps, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCountryID: cty.ID, EmployerCityID: city.ID,
		CareerDefID: "commissioned_officer", SectorID: "defense", TrackID: "military", Rung: 3,
		Currency: "usd", MonthlySalary: 900_000, BaseMonthlySalary: 900_000, Performance: 10,
	})
	ws.Graph.Add(kernel.Relation{Kind: kernel.RelEmployedBy, From: sepOff.ID, To: firm.ID})
	for step := 0; step < 6; step++ {
		ws.Clock.Tick++
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("up-or-out tick %d: %v", step, err)
		}
		sc, _, _ := kernel.GetComponent[modern.CareerComponent](sepOff, comps, modern.CompCareer)
		if sc.EmployerID == 0 {
			spc, _, _ := kernel.GetComponent[modern.PersonComponent](sepOff, comps, modern.CompPerson)
			if spc.SeveranceMonthsLeft != 6 {
				t.Fatalf("expected 6m veteran severance on Up-or-Out, got %d", spc.SeveranceMonthsLeft)
			}
			break
		}
		// Force next board trigger if selected.
		spc, _, _ := kernel.GetComponent[modern.PersonComponent](sepOff, comps, modern.CompPerson)
		spc.Military.OfficerGrade = 5
		spc.Military.BoardMonthsUntilReview = 1
		spc.Military.BoardNonSelections = 1
		_ = kernel.SetComponent(sepOff, comps, modern.CompPerson, spc)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}
