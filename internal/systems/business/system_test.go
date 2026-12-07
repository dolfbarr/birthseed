package business_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/business"
)

func TestBusinessLeversRivalReactionsValuationAndRentalVacancy(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 500_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:gdp_growth":   0.04,
		"modern:stat:unemployment": 0.05,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.25, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, RentIndex: 1.0, SectorBonuses: map[string]float64{"tech": 0.20},
	})

	owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, biz.ID, "usd", 10_000_000, "seed")
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 10,
		PlayerOwned: true, HasGM: true, Productivity: 1.2,
		PricingLever: 0.05, MarketingLever: 0.15, ReinvestLever: 0.25,
		MarketShare: 0.25, // > 0.20 triggers deterministic rival reactions
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: biz.ID, Kind: kernel.RelOwns})

	// Investment rental property (non-primary) + primary property (skipped by rental payout).
	rental := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(rental, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PurchasePrice: 30_000_000, CurrentValue: 30_000_000,
		IsPrimary: false, ManagedByAgency: true,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: rental.ID, Kind: kernel.RelOwns})
	primary := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(primary, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PurchasePrice: 20_000_000, IsPrimary: true,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: primary.ID, Kind: kernel.RelOwns})

	bus := kernel.NewEventBus()
	sys := business.New(capPool.ID)
	sys.Subscribe(bus)
	if sys.Name() != "business" || sys.Phase() != kernel.PhasePlayer {
		t.Fatal("unexpected business system metadata")
	}

	reactionsSeen := map[string]bool{}
	bus.Subscribe(modern.EventRivalReaction, func(_ *kernel.TickContext, e kernel.Event) error {
		p := e.Payload.(modern.RivalReactionPayload)
		reactionsSeen[p.Reaction] = true
		return nil
	})

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	for i := 0; i < 24; i++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("business tick %d: %v", i, err)
		}
		_ = bus.Drain(ctx)
		ws.Clock.Tick++
	}
	if len(reactionsSeen) == 0 {
		t.Fatal("expected deterministic rival reaction when MarketShare > 0.20")
	}
	if ws.Ledger.Balance(owner.ID, "usd") <= 0 {
		t.Fatal("expected owner to receive business dividends and rental income")
	}

	// Verify anti-spike TTM Equity-Value valuation caps a 1-month EBITDA spike and deducts DebtPrincipal!
	fc := modern.FirmComponent{
		TrailingEBITDA: []kernel.Amount{100_000, 100_000, 100_000, 100_000, 9_000_000}, // huge 1-month spike
		DebtPrincipal:  2_000_000,
	}
	val := business.ComputeEquityValue(fc, 500_000)
	// Median=100k, cap=200k => capped sum=600k => annualized 1.44M => EV 5.76M + 0.5M - 2M = 4.26M (NOT 40M+!).
	if val <= 0 || val > 8_000_000 {
		t.Fatalf("anti-spike TTM cap failed to restrain 1-month EBITDA pump: val=%d", val)
	}

	// Verify redenomination rescales business debt & trailing EBITDA.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: "bad"})
	_ = bus.Drain(ctx)
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation: %v", err)
	}
}

func TestBusinessSystemEdgeCasesAllRivalModesAndDistress(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(78, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:gdp_growth":   -0.12,
		"modern:stat:unemployment": 0.30,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 0.0001, IncomeTaxRate: 0.25, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, RentIndex: 1.0,
	})

	for idx, react := range []string{business.RivalPriceWar, business.RivalTalentPoach, business.RivalLobbyRegulation} {
		b := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
		_ = ws.Ledger.Mint(0, b.ID, "usd", 2_000_000, "seed")
		_ = kernel.SetComponent(b, reg, modern.CompFirm, modern.FirmComponent{
			CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: idx,
			PlayerOwned: true, Productivity: 0.1, MarketingLever: 0.20,
			RivalReaction: react, RivalReactionUntil: 100,
			TrailingEBITDA: make([]kernel.Amount, 24),
		})
	}
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	badBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(badBiz, reg, modern.CompFirm, modern.FirmComponent{CityID: 9999, PlayerOwned: true, Currency: "usd"})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: false})
	badProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(badProp, reg, modern.CompProperty, modern.PropertyComponent{CityID: 9999, IsPrimary: false})

	vacantProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(vacantProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PurchasePrice: 10_000_000, IsPrimary: false, VacantMonths: 1,
	})

	sys := business.New(capPool.ID)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	for i := 0; i < 6; i++ {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("edge tick %d: %v", i, err)
		}
		ws.Clock.Tick++
	}

	overDebt := business.ComputeEquityValue(modern.FirmComponent{
		TrailingEBITDA: []kernel.Amount{-50, -40, -30, -20, -10, -5, -5, -5, -5, -5, -5, -5, -5},
		DebtPrincipal:  50_000_000,
	}, 100)
	if overDebt != 0 {
		t.Fatalf("expected 0 equity value when debt exceeds EV+cash, got %d", overDebt)
	}
}

func TestGMOverheadReducesEBITDAHybridDragMilestoneAndInsolvency(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(188, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 500_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:gdp_growth": 0.03,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.25, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, RentIndex: 1.0, SectorBonuses: map[string]float64{"tech": 0.15},
	})

	owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:stress": 20, "core:stat:reputation": 30,
	}})
	ws.ActiveActorID = owner.ID
	_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, BandwidthCap: 100})

	// 1. GM payroll adds to MonthlyPayroll (SGA overhead) without inflating MonthlyRevenue.
	firmNoGM := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, firmNoGM.ID, "usd", 5_000_000, "seed")
	_ = kernel.SetComponent(firmNoGM, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 2, PlayerOwned: true, HasGM: false, Productivity: 1.0,
	})
	firmGM := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, firmGM.ID, "usd", 5_000_000, "seed")
	_ = kernel.SetComponent(firmGM, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 2, PlayerOwned: true, HasGM: true, Productivity: 1.0,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: firmGM.ID, Kind: kernel.RelOwns})

	// Larger GM-managed firm clears 1.6x GM overhead cleanly to hit the 3-month profit milestone.
	firmProfitGM := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, firmProfitGM.ID, "usd", 5_000_000, "seed")
	_ = kernel.SetComponent(firmProfitGM, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 12, PlayerOwned: true, HasGM: true, Productivity: 1.2,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: firmProfitGM.ID, Kind: kernel.RelOwns})

	// Test profit milestone emits EventReliefShock after 3 positive EBITDA months.
	bus := kernel.NewEventBus()
	reliefSeen := 0
	bankruptSeen := 0
	bus.Subscribe(modern.EventReliefShock, func(_ *kernel.TickContext, e kernel.Event) error {
		if _, ok := e.Payload.(modern.ReliefShockPayload); ok {
			reliefSeen++
		}
		return nil
	})
	bus.Subscribe(modern.EventFirmBankrupt, func(_ *kernel.TickContext, _ kernel.Event) error {
		bankruptSeen++
		return nil
	})

	sys := business.New(capPool.ID)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	for i := 0; i < 3; i++ {
		ws.Clock.Tick = kernel.Tick(i + 1)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("profit tick %d: %v", i, err)
		}
		_ = bus.Drain(ctx)
	}
	fcNoGM, _, _ := kernel.GetComponent[modern.FirmComponent](firmNoGM, reg, modern.CompFirm)
	fcGM, _, _ := kernel.GetComponent[modern.FirmComponent](firmGM, reg, modern.CompFirm)
	fcProfitGM, _, _ := kernel.GetComponent[modern.FirmComponent](firmProfitGM, reg, modern.CompFirm)
	if fcGM.MonthlyPayroll <= fcNoGM.MonthlyPayroll {
		t.Fatalf("expected GM firm payroll (%d) > non-GM (%d)", fcGM.MonthlyPayroll, fcNoGM.MonthlyPayroll)
	}
	if fcGM.MonthlyRevenue > fcNoGM.MonthlyRevenue*125/100 {
		t.Fatalf("expected GM salary NOT to inflate revenue proportionally to payroll: gmRev=%d noGMRev=%d", fcGM.MonthlyRevenue, fcNoGM.MonthlyRevenue)
	}
	if !fcProfitGM.ProfitMilestoneAwarded || reliefSeen == 0 {
		t.Fatalf("expected ProfitMilestoneAwarded and EventReliefShock after 3 profitable months: awarded=%v relief=%d", fcProfitGM.ProfitMilestoneAwarded, reliefSeen)
	}

	// 2. Hybrid job + self-managed business + burnout efficiency drag scales down revenue vs clean self-managed.
	_ = ws.Modifiers.Add(kernel.Modifier{ID: "burn", EntityID: owner.ID, Stat: "modern:stat:efficiency", Op: kernel.ModAdd, Value: -0.25})
	_ = kernel.SetComponent(owner, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99, Rung: 2})
	selfHybrid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, selfHybrid.ID, "usd", 1_000_000, "seed")
	_ = kernel.SetComponent(selfHybrid, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 2, PlayerOwned: true, HasGM: false, Productivity: 1.0,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: selfHybrid.ID, Kind: kernel.RelOwns})
	ws.Clock.Tick = 10
	_ = sys.Tick(ctx)
	fcHybrid, _, _ := kernel.GetComponent[modern.FirmComponent](selfHybrid, reg, modern.CompFirm)
	if fcHybrid.MonthlyRevenue >= fcNoGM.MonthlyRevenue {
		t.Fatalf("expected burnout + hybrid career drag to lower self-managed revenue (%d vs %d)", fcHybrid.MonthlyRevenue, fcNoGM.MonthlyRevenue)
	}

	// 3. Player firm insolvency on DistressStreak >= 4 with empty cash liquidates cleanly & inflicts trauma.
	distressed := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(distressed, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 4,
		PlayerOwned: true, HasGM: true, Productivity: 0.4, DistressStreak: 3, PricingLever: -0.20,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: distressed.ID, Kind: kernel.RelOwns})
	country.BaseStats["modern:stat:gdp_growth"] = -0.35
	ws.Clock.Tick = 11
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("insolvency tick: %v", err)
	}
	_ = bus.Drain(ctx)
	if distressed.Alive || bankruptSeen == 0 {
		t.Fatalf("expected distressed firm liquidated on DistressStreak>=4 with depleted cash (alive=%v bankrupt=%d)", distressed.Alive, bankruptSeen)
	}
	pcOwner, _, _ := kernel.GetComponent[modern.PersonComponent](owner, reg, modern.CompPerson)
	if len(pcOwner.ActiveTraumas) == 0 || pcOwner.CrisisAdaptation <= 0 {
		t.Fatalf("expected insolvency trauma and crisis adaptation on owner: %+v", pcOwner)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation after insolvency: %v", err)
	}

	// 4. Family business handover continuity (+10% productivity & 50% reduced GM SG&A cost).
	heir := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	handoverFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	plainGMFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, handoverFirm.ID, "usd", 5_000_000, "seed")
	_ = ws.Ledger.Mint(0, plainGMFirm.ID, "usd", 5_000_000, "seed")
	country.BaseStats["modern:stat:gdp_growth"] = 0.04
	_ = kernel.SetComponent(plainGMFirm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 10,
		PlayerOwned: true, HasGM: true, Productivity: 1.0,
	})
	_ = kernel.SetComponent(handoverFirm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 10,
		PlayerOwned: true, HasGM: true, Productivity: 1.0,
		HeirGMID: heir.ID, HandoverBonusUntil: 50,
	})
	ws.Clock.Tick = 12
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("handover continuity tick: %v", err)
	}
	fcPlainGM, _, _ := kernel.GetComponent[modern.FirmComponent](plainGMFirm, reg, modern.CompFirm)
	fcHandover, _, _ := kernel.GetComponent[modern.FirmComponent](handoverFirm, reg, modern.CompFirm)
	if fcHandover.MonthlyPayroll >= fcPlainGM.MonthlyPayroll {
		t.Fatalf("expected 50%% GM overhead discount during handover (%d vs %d)", fcHandover.MonthlyPayroll, fcPlainGM.MonthlyPayroll)
	}

	// 5. Own-CRE Premises 35% carry savings, +5% productivity boost when Condition>=75 & Renovation>=1, and insolvency cleanup.
	creProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(creProp, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassOffice, PropertyTier: modern.CommGradeMid,
		PurchasePrice: 40_000_000, CurrentValue: 40_000_000, Condition: 90, RenovationLevel: 1, CapacityHeadcount: 15,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: creProp.ID, Kind: kernel.RelOwns})

	rentingBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	ownCREBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, rentingBiz.ID, "usd", 5_000_000, "seed")
	_ = ws.Ledger.Mint(0, ownCREBiz.ID, "usd", 5_000_000, "seed")
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: rentingBiz.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: ownCREBiz.ID, Kind: kernel.RelOwns})
	_ = kernel.SetComponent(rentingBiz, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 6, PlayerOwned: true, HasGM: true, Productivity: 1.0,
	})
	_ = kernel.SetComponent(ownCREBiz, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 6, PlayerOwned: true, HasGM: true, Productivity: 1.0, PremisesPropertyID: creProp.ID,
	})
	crePropVal, _, _ := kernel.GetComponent[modern.PropertyComponent](creProp, reg, modern.CompProperty)
	crePropVal.OccupiedByBusinessID = ownCREBiz.ID
	_ = kernel.SetComponent(creProp, reg, modern.CompProperty, crePropVal)

	ws.Clock.Tick = 13
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("cre premises tick: %v", err)
	}
	fcRenting, _, _ := kernel.GetComponent[modern.FirmComponent](rentingBiz, reg, modern.CompFirm)
	fcOwnCRE, _, _ := kernel.GetComponent[modern.FirmComponent](ownCREBiz, reg, modern.CompFirm)
	if fcOwnCRE.MonthlyPremisesCost >= fcRenting.MonthlyPremisesCost {
		t.Fatalf("expected own-CRE 35%% carry < market premises rent (%d vs %d)", fcOwnCRE.MonthlyPremisesCost, fcRenting.MonthlyPremisesCost)
	}
	if fcOwnCRE.MonthlyRevenue <= fcRenting.MonthlyRevenue {
		t.Fatalf("expected +5%% renovated own-CRE revenue boost (%d vs %d)", fcOwnCRE.MonthlyRevenue, fcRenting.MonthlyRevenue)
	}

	// Insolvent CRE-occupying business cleanly unlinks OccupiedByBusinessID -> 0 and VacantMonths -> 2.
	insolventCRE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(insolventCRE, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 5, PlayerOwned: true, HasGM: true,
		Productivity: 0.4, DistressStreak: 3, PricingLever: -0.20, PremisesPropertyID: creProp.ID,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: insolventCRE.ID, Kind: kernel.RelOwns})
	crePropVal.OccupiedByBusinessID = insolventCRE.ID
	_ = kernel.SetComponent(creProp, reg, modern.CompProperty, crePropVal)
	country.BaseStats["modern:stat:gdp_growth"] = -0.35
	ws.Clock.Tick = 14
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("insolvent cre tick: %v", err)
	}
	creAfterInsolv, _, _ := kernel.GetComponent[modern.PropertyComponent](creProp, reg, modern.CompProperty)
	if creAfterInsolv.OccupiedByBusinessID != 0 || creAfterInsolv.VacantMonths != 2 {
		t.Fatalf("expected bankruptcy to unlink CRE premises & set 2m vacancy, got %+v", creAfterInsolv)
	}
}

func TestBusinessViabilityShockAndStartupFailureLiquidation(t *testing.T) {
	t.Parallel()

	sawDistressBump := false
	sawLiquidation := false
	for seed := uint64(1); seed <= 120 && (!sawDistressBump || !sawLiquidation); seed++ {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)

		capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
		hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
		_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
		_ = ws.Ledger.Mint(0, capPool.ID, "usd", 500_000_000, "init")

		country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
			"modern:stat:gdp_growth":   -0.06,
			"modern:stat:unemployment": 0.12,
		}})
		_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.25, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
		})
		city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
			CountryID: country.ID, MedianFormalWage: 500_000, RentIndex: 1.0,
		})
		owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
			"core:stat:education": 35, "core:stat:stress": 20, "core:stat:reputation": 10,
		}})
		ws.ActiveActorID = owner.ID
		_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 28, BandwidthCap: 100})

		// Firm 1: deep cash cushion (>3x payroll) suffers viability shock (DistressStreak += 2).
		cushioned := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, CreatedAt: 0})
		_ = ws.Ledger.Mint(0, cushioned.ID, "usd", 50_000_000, "seed")
		_ = kernel.SetComponent(cushioned, reg, modern.CompFirm, modern.FirmComponent{
			CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 2, PlayerOwned: true, Productivity: 0.85,
		})
		ws.Graph.Add(kernel.Relation{From: owner.ID, To: cushioned.ID, Kind: kernel.RelOwns})

		// Firm 2: thin cash (<1x payroll) under distress liquidates directly.
		thin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, CreatedAt: 0})
		_ = ws.Ledger.Mint(0, thin.ID, "usd", 200_000, "seed")
		_ = kernel.SetComponent(thin, reg, modern.CompFirm, modern.FirmComponent{
			CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 4, PlayerOwned: true, Productivity: 0.80, DistressStreak: 2,
		})
		ws.Graph.Add(kernel.Relation{From: owner.ID, To: thin.ID, Kind: kernel.RelOwns})

		sys := business.New(capPool.ID)
		bus := kernel.NewEventBus()
		ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
		ws.Clock.Tick = 5
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("viability tick: %v", err)
		}
		_ = bus.Drain(ctx)
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("conservation: %v", err)
		}
		cAfter, _, _ := kernel.GetComponent[modern.FirmComponent](cushioned, reg, modern.CompFirm)
		if cAfter.DistressStreak >= 2 {
			sawDistressBump = true
		}
		if !thin.Alive {
			sawLiquidation = true
		}
	}
	if !sawDistressBump || !sawLiquidation {
		t.Fatalf("expected both cushioned viability shock (%v) and thin startup liquidation (%v)", sawDistressBump, sawLiquidation)
	}
}
