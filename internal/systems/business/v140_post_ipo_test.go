package business

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV140PostIPODividendsRDMoatsDebtMaturityAndBoardOuster(t *testing.T) {
	ws := kernel.NewWorldState(1401, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	comps := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(comps); err != nil {
		t.Fatal(err)
	}
	bus := kernel.NewEventBus()

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, kernel.ReserveCurrency, 100_000_000_000, "test:seed")
	_ = ws.Ledger.Mint(0, hhPool.ID, kernel.ReserveCurrency, 100_000_000_000, "test:seed")

	country := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindCountry, Alive: true,
		BaseStats: map[kernel.StatID]float64{"modern:stat:gdp_growth": 0.03, "modern:stat:policy_rate": 0.04},
	})
	_ = kernel.SetComponent(country, comps, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, CPIIndex: 1.0,
		IncomeTaxRate: 0.25, CapGainsTaxRate: 0.20, TreasuryID: treasury.ID, HouseholdPoolID: hhPool.ID,
	})
	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	ws.Graph.Add(kernel.Relation{From: partner.ID, To: country.ID, Kind: kernel.RelTradePact, Strength: 0.7, Symmetric: true})
	ws.Graph.Add(kernel.Relation{From: partner.ID, To: country.ID, Kind: kernel.RelTariffs, Strength: 0.2})

	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, comps, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 400_000, SectorBonuses: map[string]float64{"tech": 0.10},
	})

	owner := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:education": 85, "core:stat:reputation": 70},
	})
	ws.ActiveActorID = owner.ID
	_ = kernel.SetComponent(owner, comps, modern.CompPerson, modern.PersonComponent{
		ResidenceCountryID: country.ID, ResidenceCityID: city.ID, AgeYears: 35,
	})
	frozenHolder := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(frozenHolder, comps, modern.CompPerson, modern.PersonComponent{
		ResidenceCountryID: partner.ID, AgeYears: 40,
	})

	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, comps, modern.CompMarket, modern.MarketComponent{
		SectorID: "tech", CountryID: country.ID, Currency: kernel.ReserveCurrency,
		Price: 10_000, IsCompanyListing: true, TotalSharesMillis: 100_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: mkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 30_000_000}})
	ws.Graph.Add(kernel.Relation{From: frozenHolder.ID, To: mkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 10_000_000, "frozen_by": float64(country.ID)}})

	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, biz.ID, kernel.ReserveCurrency, 500_000_000, "test:biz_seed")
	c1 := ws.Contracts.Add(kernel.Contract{Kind: "corp_interest", Payer: biz.ID, Payee: capPool.ID, Resource: kernel.ReserveCurrency, Amount: 50_000, Active: true})
	c2 := ws.Contracts.Add(kernel.Contract{Kind: "corp_interest", Payer: biz.ID, Payee: capPool.ID, Resource: kernel.ReserveCurrency, Amount: 50_000, Active: true})
	_ = kernel.SetComponent(biz, comps, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: kernel.ReserveCurrency,
		Headcount: 130, PlayerOwned: true, Productivity: 1.5, MarketShare: 0.25,
		PublicMarketID: mkt.ID, FundingStage: modern.FundingStagePublic,
		ExecutiveRole: modern.ExecRoleExecChair, ExternalCEOSalary: 1_200_000,
		DividendPayoutBps: 3000, DividendPayoutSet: true, RDAllocBps: 1200,
		IntegrationDragUntilTick: 20, BoardPressure: 90,
		CapTable: []modern.EquityHolder{
			{HolderID: owner.ID, Role: modern.EquityRoleFounder, EquityBps: 3000, Active: true},
			{HolderID: capPool.ID, Role: modern.EquityRolePublicFloat, EquityBps: 7000, Active: true},
		},
		RDPrograms: []modern.RDProgram{
			{ID: "r1", Kind: modern.RDKindEfficiency, StartTick: 1, TargetTicks: 1, MonthlyBudget: 100_000},
			{ID: "r2", Kind: modern.RDKindBreakthrough, StartTick: 1, TargetTicks: 1, MonthlyBudget: 100_000},
		},
		DebtTranches: []modern.CorpDebtTranche{
			{ID: "t_payoff", Kind: modern.CorpDebtTermLoan, Principal: 5_000_000, AnnualRate: 0.06, ContractID: c1.ID, LenderID: capPool.ID, MaturityTick: 3},
			{ID: "t_roll", Kind: modern.CorpDebtSeniorNotes, Principal: 800_000_000, AnnualRate: 0.06, ContractID: c2.ID, LenderID: capPool.ID, MaturityTick: 6},
		},
		DebtPrincipal: 805_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: biz.ID, Kind: kernel.RelOwns})

	sys := New(capPool.ID)
	ctx := &kernel.TickContext{State: ws, Components: comps, Bus: bus}
	for tick := kernel.Tick(1); tick <= 6; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("business tick %d: %v", tick, err)
		}
	}

	fcAfter, _, _ := kernel.GetComponent[modern.FirmComponent](biz, comps, modern.CompFirm)
	if !fcAfter.RDPrograms[0].Completed || !fcAfter.RDPrograms[1].Completed {
		t.Fatalf("expected R&D programs completed: %+v", fcAfter.RDPrograms)
	}
	if fcAfter.ExecutiveRole != modern.ExecRoleOusted {
		t.Fatalf("expected founder ousted at BoardPressure >= 85 with 30%% voting, got %q", fcAfter.ExecutiveRole)
	}
	if ws.Ledger.Balance(owner.ID, kernel.ReserveCurrency) <= 0 {
		t.Fatal("expected public company quarterly dividend paid to owner")
	}
	fhPC, _, _ := kernel.GetComponent[modern.PersonComponent](frozenHolder, comps, modern.CompPerson)
	if fhPC.FrozenEscrowByCcy[kernel.ReserveCurrency] <= 0 {
		t.Fatal("expected frozen shareholder public dividend accrued in escrow")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed: %v", err)
	}
}
