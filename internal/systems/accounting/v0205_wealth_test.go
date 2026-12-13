package accounting_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/accounting"
)

func setupV0205AccountingWorld(t *testing.T) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(20501, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	macroPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:macro_regime", Alive: true})
	_ = kernel.SetComponent(macroPool, reg, modern.CompMacroRegime, modern.MacroRegimeComponent{CreditSpreadAdd: 0.005})

	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 900_000_000_00, "init")
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 900_000_000_00, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 900_000_000_00, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:policy_rate": 0.05,
		"modern:stat:inflation":   0.02,
		"modern:stat:stability":   80,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CapGainsTaxRate: 0.20, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, MonthlyDepthUSD: 100_000_000,
	})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:credit_score": 740,
		"core:stat:reputation":   20,
		"core:stat:stress":       15,
	}})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 38, ResidenceCountryID: country.ID, TaxResidencyCountryID: country.ID, ResidenceCityID: city.ID,
	})
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 50_000_000, "actor_cash")

	return ws, reg, actor.ID, country.ID, tr.ID, hh.ID, capPool.ID
}

func TestV0205AccountingFoundationsAngelLPsAndSBLOCMarginCalls(t *testing.T) {
	t.Parallel()
	ws, reg, actorID, ctyID, trID, hhID, _ := setupV0205AccountingWorld(t)

	// 1. Setup Endowed Foundation + CircleUseful contact.
	escrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Transfer(0, actorID, escrow.ID, "usd", 20_000_000, "foundation:endow", false)
	contact := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: contact.ID, Kind: kernel.RelInvestor, Strength: 60,
		Meta: map[string]float64{modern.MetaInfluence: 0.60},
	})

	ent := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](ent, reg, modern.CompPerson)
	pc.Foundation = &modern.PrivateFoundationAccount{
		ID: "f_1", EscrowEntityID: escrow.ID, Focus: modern.FoundationFocusEducation,
		Currency: "usd", InitialCorpus: 20_000_000, EstablishedTick: 0,
	}
	pc.AngelInvestments = []modern.AngelInvestment{
		{
			ID: "a_win", DealNameEN: "DeepTech", DealNameRU: "ДипТех", SectorID: "tech",
			Currency: "usd", InvestedLocal: 2_000_000, EntryTick: 0, MaturityTick: 12,
			TechWaveBonus: 0.20, InvestorEdge: 0.30, Status: modern.PrivateWealthStatusActive,
		},
	}
	pc.LPFundCommitments = []modern.LPFundCommitment{
		{
			ID: "lp_1", FundNameEN: "Frontier VC", FundNameRU: "Фронтир ВК", Strategy: modern.LPStrategyVCGrowth,
			SectorID: "tech", Currency: "usd", CommittedLocal: 8_000_000, CalledLocal: 2_000_000,
			CurrentNAVLocal: 2_000_000, EntryTick: 0, MaturityTick: 60, NextCallTick: 12, RemainingCalls: 3,
			TechWaveBonus: 0.15, Status: modern.PrivateWealthStatusActive,
		},
		{
			ID: "lp_short", FundNameEN: "Buyout II", FundNameRU: "Выкуп II", Strategy: modern.LPStrategyPEBuyout,
			SectorID: "finance", Currency: "usd", CommittedLocal: 8_000_000, CalledLocal: 2_000_000,
			CurrentNAVLocal: 2_000_000, EntryTick: 0, MaturityTick: 72, NextCallTick: 12, RemainingCalls: 3,
			Status: modern.PrivateWealthStatusActive,
		},
	}
	_ = kernel.SetComponent(ent, reg, modern.CompPerson, pc)

	sys := accounting.New()
	bus := kernel.NewEventBus()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	hhBefore := ws.Ledger.Balance(hhID, "usd")
	// Advance 12 monthly ticks (hits year-1 Foundation grant, Angel maturity, and LP capital call).
	for tk := kernel.Tick(1); tk <= 12; tk++ {
		ws.Clock.Tick = tk
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d: %v", tk, err)
		}
	}

	pc12, _, _ := kernel.GetComponent[modern.PersonComponent](ent, reg, modern.CompPerson)
	if pc12.Foundation.TotalGrantsPaid <= 0 {
		t.Fatalf("expected 5%% Foundation grant paid at tick 12, got %d", pc12.Foundation.TotalGrantsPaid)
	}
	if ws.Ledger.Balance(hhID, "usd") <= hhBefore {
		t.Fatal("expected Foundation grant credited into HouseholdPool")
	}
	if pc12.AngelInvestments[0].Status == modern.PrivateWealthStatusActive {
		t.Fatal("expected Angel investment settled at MaturityTick 12")
	}
	if pc12.LPFundCommitments[0].CalledLocal != 4_000_000 {
		t.Fatalf("expected second 25%% LP call paid cleanly: got CalledLocal=%d", pc12.LPFundCommitments[0].CalledLocal)
	}

	// Test LP capital call shortfall dilution on cash exhaustion + full maturity at tick 60.
	actorBal := ws.Ledger.Balance(actorID, "usd")
	if actorBal > 10_000 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actorID, trID, "usd", actorBal-5_000, "drain_for_shortfall_test", false)
	}
	for tk := kernel.Tick(13); tk <= 60; tk++ {
		ws.Clock.Tick = tk
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d: %v", tk, err)
		}
	}
	pc60, _, _ := kernel.GetComponent[modern.PersonComponent](ent, reg, modern.CompPerson)
	if pc60.LPFundCommitments[0].Status != modern.PrivateWealthStatusMatured {
		t.Fatalf("expected Frontier VC matured by tick 60, got %q", pc60.LPFundCommitments[0].Status)
	}
	if pc60.LPFundCommitments[1].DilutionPenaltyBps <= 0 {
		t.Fatal("expected shortfall dilution penalty when actor lacked cash at annual LP capital call")
	}
	if _ = trID; false {
		_ = ctyID
	}
}

func TestV0205AccountingSBLOCVariableResetPayoffAndMarginCallLiquidation(t *testing.T) {
	t.Parallel()
	ws, reg, actorID, ctyID, trID, _, _ := setupV0205AccountingWorld(t)

	// Unlocked equity ($10,000), founder-locked IPO ($50,000 -> IMMUNE from margin liquidation!), and sovereign bond ($10,000).
	eq := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(eq, reg, modern.CompMarket, modern.MarketComponent{CountryID: ctyID, SectorID: "tech", Currency: "usd", Price: 100_000})
	ws.Graph.Add(kernel.Relation{From: actorID, To: eq.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 10_000}})

	ipo := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(ipo, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: ctyID, SectorID: "tech", Currency: "usd", Price: 500_000,
		IsCompanyListing: true, FounderID: actorID, FounderLockupUntil: 36,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: ipo.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 10_000}})

	bond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bond, reg, modern.CompBond, modern.BondHoldingComponent{
		CountryID: ctyID, Currency: "usd", Principal: 1_000_000, TenorMonths: 120, CouponRate: 0.04, IssuedTick: 0, MaturityTick: 120,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: bond.ID, Kind: kernel.RelOwns})

	// Total eligible collateral = $20,000 (2_000_000). Open SBLOC with $15,500 balance (>70% LTV margin call threshold!).
	loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	con := ws.Contracts.Add(kernel.Contract{
		Kind: "sbloc", Payer: actorID, Payee: trID, Resource: "usd",
		Amount: 70_000, Priority: kernel.PrioritySecuredDebt, OnDefault: kernel.DefaultAccrueArrears, Active: true,
	})
	_ = kernel.SetComponent(loanEnt, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindSBLOC, RateType: modern.RateTypeVariable,
		CountryID: ctyID, Currency: "usd", LenderID: trID, ContractID: con.ID,
		OriginalPrincipal: 1_550_000, RemainingPrincipal: 1_550_000, CreditLimit: 1_000_000,
		AnnualRate: 0.065, BaseSpread: 0.015, ResetCadenceTicks: 1, NextResetTick: 1,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: loanEnt.ID, Kind: kernel.RelOwes})

	sys := accounting.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick margin call: %v", err)
	}

	lcAfter, _, _ := kernel.GetComponent[modern.LoanComponent](loanEnt, reg, modern.CompLoan)
	if lcAfter.MarginCallCount != 1 {
		t.Fatalf("expected MarginCallCount == 1, got %d", lcAfter.MarginCallCount)
	}
	collatAfter, _, _ := modern.ComputeEligibleSBLOCCollateral(ws, reg, actorID, "usd")
	if ltv := modern.ComputeSBLOCLTV(lcAfter.RemainingPrincipal, collatAfter); ltv > 0.505 {
		t.Fatalf("expected post-margin-call LTV <= 0.50, got %.4f (principal=%d, collat=%d)", ltv, lcAfter.RemainingPrincipal, collatAfter)
	}
	if len(ws.Graph.FindBetween(actorID, ipo.ID, kernel.RelOwns)) == 0 {
		t.Fatal("founder-locked IPO equity must NEVER be liquidated during SBLOC margin call")
	}

	// Second scenario: Partial equity liquidation + SBLOC default arrears/credit score hit.
	ws2, reg2, actor2, cty2, tr2, _, _ := setupV0205AccountingWorld(t)
	eq2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(eq2, reg2, modern.CompMarket, modern.MarketComponent{CountryID: cty2, SectorID: "tech", Currency: "usd", Price: 100_000})
	ws2.Graph.Add(kernel.Relation{From: actor2, To: eq2.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 30_000}}) // $30,000

	loan2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	con2 := ws2.Contracts.Add(kernel.Contract{
		Kind: "sbloc", Payer: actor2, Payee: tr2, Resource: "usd",
		Amount: 100_000, Priority: kernel.PrioritySecuredDebt, OnDefault: kernel.DefaultAccrueArrears, Active: true,
	})
	_ = kernel.SetComponent(loan2, reg2, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindSBLOC, RateType: modern.RateTypeVariable,
		CountryID: cty2, Currency: "usd", LenderID: tr2, ContractID: con2.ID,
		OriginalPrincipal: 2_200_000, RemainingPrincipal: 2_200_000, CreditLimit: 1_500_000,
		AnnualRate: 0.065, BaseSpread: 0.015, ResetCadenceTicks: 1, NextResetTick: 1,
	})
	ws2.Graph.Add(kernel.Relation{From: actor2, To: loan2.ID, Kind: kernel.RelOwes})

	sys2 := accounting.New()
	ctx2 := &kernel.TickContext{State: ws2, Bus: kernel.NewEventBus(), Components: reg2}
	ws2.Clock.Tick = 1
	if err := sys2.Tick(ctx2); err != nil {
		t.Fatalf("Tick partial margin call: %v", err)
	}
	lc2After, _, _ := kernel.GetComponent[modern.LoanComponent](loan2, reg2, modern.CompLoan)
	col2After, _, _ := modern.ComputeEligibleSBLOCCollateral(ws2, reg2, actor2, "usd")
	if ltv := modern.ComputeSBLOCLTV(lc2After.RemainingPrincipal, col2After); ltv > 0.505 || col2After <= 0 {
		t.Fatalf("expected partial margin call leaving positive equity and LTV <= 0.50: ltv=%.4f col=%d rem=%d", ltv, col2After, lc2After.RemainingPrincipal)
	}

	// Drain cash on actor2 to exercise SBLOC missed-payment credit score penalty.
	bal2 := ws2.Ledger.Balance(actor2, "usd")
	if bal2 > 0 {
		_ = ws2.Ledger.Transfer(2, actor2, tr2, "usd", bal2, "drain", false)
	}
	ws2.Clock.Tick = 2
	if err := sys2.Tick(ctx2); err != nil {
		t.Fatalf("Tick SBLOC default: %v", err)
	}
	a2Ent := ws2.Entities.Get(actor2)
	if a2Ent.BaseStats["core:stat:credit_score"] >= 740 {
		t.Fatalf("expected credit score penalty on SBLOC missed payment, got %.1f", a2Ent.BaseStats["core:stat:credit_score"])
	}
}
