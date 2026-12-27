package business

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func setupV450BusinessWorld(seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, *kernel.EventBus, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	ws.RedenomFactor["usd"] = 1.0

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	treas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 1_000_000_000, "init")
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 1_000_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"modern:stat:policy_rate": 0.05},
	})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:            "USA",
		Currency:        "usd",
		CPIIndex:        1.0,
		IncomeTaxRate:   0.25,
		CapGainsTaxRate: 0.20,
		HouseholdPoolID: hh.ID,
		TreasuryID:      treas.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID:        country.ID,
		MedianFormalWage: 500_000,
	})
	return ws, reg, kernel.NewEventBus(), hh.ID, capPool.ID, treas.ID, country.ID, city.ID
}

func TestV450BusinessSecretsCascadeAndRedenominationFullFields(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, capPoolID, _, _, cityID := setupV450BusinessWorld(4540)
	sys := New(capPoolID)
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Bad payload & nil state guards.
	if err := sys.onTradeSecretStolen(ctx, kernel.Event{Payload: "bad"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := sys.onSecretExposed(ctx, kernel.Event{Payload: "bad"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := sys.onSecretExposed(ctx, kernel.Event{Payload: modern.SecretExposedPayload{Kind: modern.SecretKindBribery}}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	thief := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(thief, reg, modern.CompFirm, modern.FirmComponent{
		CityID: cityID, SectorID: "tech", Currency: "usd", Productivity: 1.0, MarketShare: 0.20, BoardPressure: 10,
	})
	owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	noCompBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	deadBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: false})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: thief.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: noCompBiz.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: deadBiz.ID, Kind: kernel.RelOwns})

	// ProductivityDelta <= 0 defaults to 0.18.
	if err := sys.onTradeSecretStolen(ctx, kernel.Event{Payload: modern.TradeSecretStolenPayload{
		ThiefBusinessID: thief.ID, ProductivityDelta: 0,
	}}); err != nil {
		t.Fatalf("onTradeSecretStolen failed: %v", err)
	}
	fcT, _, _ := kernel.GetComponent[modern.FirmComponent](thief, reg, modern.CompFirm)
	if math.Abs(fcT.Productivity-1.18) > 1e-6 {
		t.Fatalf("expected default +0.18 productivity -> 1.18, got %.4f", fcT.Productivity)
	}

	// Preemptive exposure applies 20 pressure & 0.90 market share retention, skips duplicate RelatedEntityID.
	if err := sys.onSecretExposed(ctx, kernel.Event{Payload: modern.SecretExposedPayload{
		SubjectID:       owner.ID,
		RelatedEntityID: thief.ID,
		Kind:            modern.SecretKindAccountingFraud,
		Preemptive:      true,
	}}); err != nil {
		t.Fatalf("onSecretExposed failed: %v", err)
	}
	fcT2, _, _ := kernel.GetComponent[modern.FirmComponent](thief, reg, modern.CompFirm)
	if math.Abs(fcT2.BoardPressure-30.0) > 1e-6 || math.Abs(fcT2.MarketShare-0.18) > 1e-6 {
		t.Fatalf("expected preemptive BoardPressure=30 MarketShare=0.18, got bp=%.2f ms=%.4f", fcT2.BoardPressure, fcT2.MarketShare)
	}

	// Full onRedenominate across DebtTranches, RDPrograms, ExternalCEOSalary, PayrollArrears, OpExArrears, QuarterNetProfitAcc.
	fullBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(fullBiz, reg, modern.CompFirm, modern.FirmComponent{
		CityID:              cityID,
		SectorID:            "tech",
		Currency:            "usd",
		DebtTranches:        []modern.CorpDebtTranche{{Principal: 100_000, OriginalPrincipal: 200_000}},
		RDPrograms:          []modern.RDProgram{{ID: "rd1", MonthlyBudget: 50_000}},
		ExternalCEOSalary:   40_000,
		PayrollArrears:      30_000,
		OpExArrears:         20_000,
		QuarterNetProfitAcc: 90_000,
	})
	if err := sys.onRedenominate(ctx, kernel.Event{Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10}}); err != nil {
		t.Fatalf("onRedenominate failed: %v", err)
	}
	fcR, _, _ := kernel.GetComponent[modern.FirmComponent](fullBiz, reg, modern.CompFirm)
	if fcR.DebtTranches[0].Principal != 10_000 || fcR.DebtTranches[0].OriginalPrincipal != 20_000 ||
		fcR.RDPrograms[0].MonthlyBudget != 5_000 || fcR.ExternalCEOSalary != 4_000 ||
		fcR.PayrollArrears != 3_000 || fcR.OpExArrears != 2_000 || fcR.QuarterNetProfitAcc != 9_000 {
		t.Fatalf("unexpected redenominated fields: %+v", fcR)
	}
}

type v450StubCatalog struct{}

func (v450StubCatalog) StatDef(kernel.StatID) (kernel.StatDef, bool) { return kernel.StatDef{}, false }

func (v450StubCatalog) ItemDef(string) (kernel.ItemDef, bool) { return kernel.ItemDef{}, false }

func (v450StubCatalog) ResourceDef(kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}

func (v450StubCatalog) SimPackHash() string { return "v450-stub" }

func TestV450BusinessLiquidationArchetypesFranchisorAndMalpractice(t *testing.T) {
	t.Parallel()
	ws, reg, bus, hhID, _, _, countryID, cityID := setupV450BusinessWorld(4541)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(countryID), reg, modern.CompCountry)
	sys := New(0) // CapitalMarketsPoolID=0 exercises HouseholdPoolID fallback
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg, Catalog: v450StubCatalog{}}

	owner := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:stress": 80, "core:stat:reputation": 40, "core:stat:education": 80},
	})
	ws.ActiveActorID = owner.ID
	_ = ws.Ledger.Mint(0, owner.ID, "usd", 5_000_000, "owner_cash")
	ownerPC := modern.PersonComponent{
		AgeYears:          35,
		NotSeekingJob:     true,
		TaxRetainerActive: true,
		Innate:            modern.DefaultInnateAttributes(),
	}
	_ = kernel.SetComponent(owner, reg, modern.CompPerson, ownerPC)

	// 1. Liquidation with PremisesPropertyID, residual cash sweep, and NotSeekingJob restoration (both with & without second biz).
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	biz1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	biz2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, biz1.ID, "usd", 250_000, "biz_cash")
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{OccupiedByBusinessID: biz1.ID, VacantMonths: 0})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: biz1.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: biz2.ID, Kind: kernel.RelOwns})

	fc1 := modern.FirmComponent{CityID: cityID, SectorID: "tech", Currency: "usd", PremisesPropertyID: prop.ID}
	hhBefore := ws.Ledger.Balance(hhID, "usd")
	sys.liquidatePlayerBusiness(ctx, ws, biz1.ID, biz1, &fc1, cc, owner.ID, owner, &ownerPC, true)
	if biz1.Alive || ws.Ledger.Balance(hhID, "usd") != hhBefore+250_000 {
		t.Fatalf("expected biz1 liquidated and 250k swept to hh pool")
	}
	propAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](prop, reg, modern.CompProperty)
	if propAfter.OccupiedByBusinessID != 0 || propAfter.VacantMonths != 2 {
		t.Fatalf("expected premises vacated with VacantMonths=2, got %+v", propAfter)
	}
	// Still owns biz2 so NotSeekingJob remains true.
	if !ownerPC.NotSeekingJob {
		t.Fatalf("expected NotSeekingJob to stay true while biz2 is alive")
	}
	// Liquidate last business -> NotSeekingJob restored to false!
	fc2 := modern.FirmComponent{CityID: cityID, SectorID: "tech", Currency: "usd", HasGM: true}
	sys.liquidatePlayerBusiness(ctx, ws, biz2.ID, biz2, &fc2, cc, owner.ID, owner, &ownerPC, true)
	if ownerPC.NotSeekingJob {
		t.Fatalf("expected NotSeekingJob restored to false when last owned business liquidates")
	}
	// Also cover hasOwnerPC == false branch.
	biz3 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	fc3 := modern.FirmComponent{CityID: cityID, SectorID: "tech", Currency: "usd"}
	sys.liquidatePlayerBusiness(ctx, ws, biz3.ID, biz3, &fc3, cc, owner.ID, owner, nil, false)

	// 2. computeArchetypeRevMult across PrivatePractice (unlicensed fallback), SaaS (non-tech + >15% share drag),
	// AgencyConsultancy (multiple RelClient edges including weak <30 skipped & cap >= 0.30), HospitalityVenue (own premises),
	// TradesContractor (negative GDP + trade_certified), SmallRetailShop (own premises).
	for i := 0; i < 7; i++ {
		cl := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		str := 50.0
		if i == 0 {
			str = 10.0 // <30 skipped
		}
		ws.Graph.Add(kernel.Relation{From: owner.ID, To: cl.ID, Kind: kernel.RelClient, Strength: str})
	}
	ppMult, _ := computeArchetypeRevMult(ctx, ws, modern.FirmComponent{SectorID: "legal", LicenseTag: "bar_license", Productivity: 1.0},
		modern.BizArchetypePrivatePractice, 0.02, 0.0, 1.0, 1.0, 1.0, 1.0, 1.0, false, owner.ID, 80, 40, nil)
	if ppMult <= 0 {
		t.Fatalf("expected positive private practice revMult, got %.4f", ppMult)
	}
	saasMult, _ := computeArchetypeRevMult(ctx, ws, modern.FirmComponent{SectorID: "finance", Productivity: 1.2, MarketShare: 0.35},
		modern.BizArchetypeSaaSDigital, 0.02, 0.0, 1.0, 1.0, 1.0, 1.0, 1.0, false, owner.ID, 80, 40, nil)
	if saasMult <= 0 {
		t.Fatalf("expected positive SaaS revMult, got %.4f", saasMult)
	}
	agMult, _ := computeArchetypeRevMult(ctx, ws, modern.FirmComponent{SectorID: "tech", Productivity: 1.0},
		modern.BizArchetypeAgencyConsultancy, 0.02, 0.0, 1.0, 1.0, 1.0, 1.0, 1.0, false, owner.ID, 80, 40, nil)
	if agMult <= 1.2 {
		t.Fatalf("expected AgencyConsultancy client lift, got %.4f", agMult)
	}
	hospMult, _ := computeArchetypeRevMult(ctx, ws, modern.FirmComponent{Productivity: 1.0},
		modern.BizArchetypeHospitalityVenue, 0.02, 0.0, 1.0, 1.0, 1.0, 1.0, 1.0, true, owner.ID, 80, 40, nil)
	tradeMult, _ := computeArchetypeRevMult(ctx, ws, modern.FirmComponent{Productivity: 1.0},
		modern.BizArchetypeTradesContractor, -0.05, 0.0, 1.0, 1.0, 1.0, 1.0, 1.0, false, owner.ID, 80, 40, []string{"trade_certified"})
	retailMult, _ := computeArchetypeRevMult(ctx, ws, modern.FirmComponent{Productivity: 1.0},
		modern.BizArchetypeSmallRetailShop, 0.02, 0.0, 1.0, 1.0, 1.0, 1.0, 1.0, true, owner.ID, 80, 40, nil)
	if hospMult <= 0 || tradeMult <= 0 || retailMult <= 0 {
		t.Fatalf("unexpected zero archetype mult: hosp=%.2f trade=%.2f retail=%.2f", hospMult, tradeMult, retailMult)
	}

	// 3. applyFranchisorRoyaltyTick inactive guard & unit init <=0 -> 2.
	fcF := modern.FirmComponent{Currency: "usd", FranchiseNetworkActive: false}
	if amt := applyFranchisorRoyaltyTick(ws, biz1.ID, &fcF, hhID, 500_000); amt != 0 {
		t.Fatalf("expected 0 for inactive franchisor")
	}
	fcF.FranchiseNetworkActive = true
	fcF.FranchiseNetworkUnits = 0
	fcF.Productivity = 2.0
	if amt := applyFranchisorRoyaltyTick(ws, biz1.ID, &fcF, hhID, 500_000); amt <= 0 || fcF.FranchiseNetworkUnits < 2 {
		t.Fatalf("expected franchisor units initialized >=2 and positive royalty, got units=%d amt=%d", fcF.FranchiseNetworkUnits, amt)
	}

	// 4. maybeTriggerPracticeMalpractice nil guard + spillover from empty business cash to owner cash!
	maybeTriggerPracticeMalpractice(ctx, ws, biz1.ID, &fcF, modern.CountryComponent{}, 500_000, 1_000_000, owner.ID, nil, nil, false)
	fcMal := modern.FirmComponent{Currency: "usd", LicenseTag: "medical_license"}
	var malHit bool
	ownerCashBefore := ws.Ledger.Balance(owner.ID, "usd")
	for tick := kernel.Tick(1); tick <= 1200; tick++ {
		ws.Clock.Tick = tick
		beforeChron := len(ctx.NewChronicle)
		maybeTriggerPracticeMalpractice(ctx, ws, biz3.ID, &fcMal, cc, 500_000, 1_000_000, owner.ID, owner, &ownerPC, true)
		for _, ch := range ctx.NewChronicle[beforeChron:] {
			if ch.Text.Key == "modern.chron.practice_malpractice_claim" {
				malHit = true
			}
		}
		if malHit {
			break
		}
	}
	if !malHit || ws.Ledger.Balance(owner.ID, "usd") >= ownerCashBefore {
		t.Fatalf("expected malpractice claim spilling over to owner cash: hit=%v before=%d after=%d", malHit, ownerCashBefore, ws.Ledger.Balance(owner.ID, "usd"))
	}
}

func TestV450BusinessDividendsPublicEscrowDebtDistressHospitalityCasino(t *testing.T) {
	t.Parallel()
	ws, reg, bus, hhID, _, treasID, countryID, cityID := setupV450BusinessWorld(4542)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(countryID), reg, modern.CompCountry)
	countryEnt := ws.Entities.Get(countryID)
	sys := New(0) // fallback to HouseholdPoolID
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = owner.ID
	_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: countryID, ResidenceCityID: cityID})
	cof1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	foEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	deadCof := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})

	// 1. distributeBusinessDividend with unsorted multi-holder CapTable (cofounder + FO + dead + outside investor pool).
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, biz.ID, "usd", 2_000_000, "biz_div_cash")
	fcDiv := modern.FirmComponent{
		Currency: "usd",
		CapTable: []modern.EquityHolder{
			{HolderID: owner.ID, Role: modern.EquityRoleFounder, HolderKind: modern.HolderKindPerson, EquityBps: 4000, Active: true},
			{HolderID: foEnt.ID, Role: modern.EquityRoleAngel, HolderKind: modern.HolderKindFamilyOffice, EquityBps: 2000, Active: true},
			{HolderID: cof1.ID, Role: modern.EquityRoleCofounder, HolderKind: modern.HolderKindPerson, EquityBps: 2000, Active: true},
			{HolderID: deadCof.ID, Role: modern.EquityRoleCofounder, HolderKind: modern.HolderKindPerson, EquityBps: 1000, Active: true},
			{HolderID: hhID, Role: modern.EquityRoleVC, HolderKind: "institutional", EquityBps: 1000, Active: true},
		},
	}
	sys.distributeBusinessDividend(ws, biz.ID, &fcDiv, cc, owner.ID, 0) // <=0 guard
	sys.distributeBusinessDividend(ws, biz.ID, &fcDiv, cc, owner.ID, 1_000_000)
	if ws.Ledger.Balance(foEnt.ID, "usd") != 200_000 || ws.Ledger.Balance(cof1.ID, "usd") != 200_000 {
		t.Fatalf("expected FO=200k and cofounder=200k dividends, got fo=%d cof=%d", ws.Ledger.Balance(foEnt.ID, "usd"), ws.Ledger.Balance(cof1.ID, "usd"))
	}

	// 2. distributePublicCompanyDividend guards + frozen_by escrow + TotalSharesMillis<=0 default + dividend tax.
	pubBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	fcPub := modern.FirmComponent{Currency: "usd", PublicMarketID: mkt.ID}
	// Guards: totalDiv<=0, avail<=0, missing CompMarket.
	sys.distributePublicCompanyDividend(ctx, ws, pubBiz.ID, &fcPub, cc, 0)
	sys.distributePublicCompanyDividend(ctx, ws, pubBiz.ID, &fcPub, cc, 100_000)
	_ = ws.Ledger.Mint(0, pubBiz.ID, "usd", 500_000, "pub_cash")
	sys.distributePublicCompanyDividend(ctx, ws, pubBiz.ID, &fcPub, cc, 600_000) // no CompMarket yet

	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{TotalSharesMillis: 0}) // defaults to 100_000_000
	frozenHolder := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(frozenHolder, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 45})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: mkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 0}})
	ws.Graph.Add(kernel.Relation{From: frozenHolder.ID, To: mkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 25_000_000, "frozen_by": 1}})
	ws.Graph.Add(kernel.Relation{From: cof1.ID, To: mkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 25_000_000}})
	treasBefore := ws.Ledger.Balance(treasID, "usd")
	sys.distributePublicCompanyDividend(ctx, ws, pubBiz.ID, &fcPub, cc, 1_000_000) // clamped to avail 500k
	fpcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](frozenHolder, reg, modern.CompPerson)
	if fpcAfter.FrozenEscrowByCcy["usd"] != 125_000 {
		t.Fatalf("expected 125k frozen escrow dividend, got %d", fpcAfter.FrozenEscrowByCcy["usd"])
	}
	if ws.Ledger.Balance(treasID, "usd") <= treasBefore {
		t.Fatalf("expected public dividend tax paid to treasury")
	}

	// 3. settleMaturedDebtTranches corporate debt distress (annEBITDA <= 0).
	ws.Clock.Tick = 50
	debtBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	fcDebt := modern.FirmComponent{
		Currency:      "usd",
		DebtPrincipal: 500_000,
		DebtTranches:  []modern.CorpDebtTranche{{Principal: 500_000, MaturityTick: 50, LenderID: 0}},
	}
	beforeChron := len(ctx.NewChronicle)
	sys.settleMaturedDebtTranches(ctx, ws, debtBiz.ID, &fcDebt, cc, countryEnt, -10_000, owner.ID)
	if fcDebt.DistressStreak != 2 || fcDebt.BoardPressure != 20.0 || fcDebt.DebtTranches[0].MaturityTick != 62 {
		t.Fatalf("expected corporate debt distress penalties, got streak=%d bp=%.1f mat=%d", fcDebt.DistressStreak, fcDebt.BoardPressure, fcDebt.DebtTranches[0].MaturityTick)
	}
	foundDistress := false
	for _, ch := range ctx.NewChronicle[beforeChron:] {
		if ch.Text.Key == "modern.chron.biz_debt_distress" {
			foundDistress = true
		}
	}
	if !foundDistress {
		t.Fatalf("expected modern.chron.biz_debt_distress chronicle")
	}

	// 4. resolveBirthISO3 error/nil guards + Hospitality underfunded hygiene & star decay + Casino nil init, underpaid gaming tax, high pricing, syndicate front!
	if resolveBirthISO3(nil, reg, modern.PersonComponent{}) != "" {
		t.Fatalf("expected empty birth ISO3 for nil ws")
	}
	if resolveBirthISO3(ws, reg, modern.PersonComponent{BirthCityID: 99999}) != "" {
		t.Fatalf("expected empty birth ISO3 for missing city")
	}
	emptyCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	if resolveBirthISO3(ws, reg, modern.PersonComponent{BirthCityID: emptyCity.ID}) != "" {
		t.Fatalf("expected empty birth ISO3 for city without CompCity")
	}
	badCountryCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(badCountryCity, reg, modern.CompCity, modern.CityComponent{CountryID: 99999})
	if resolveBirthISO3(ws, reg, modern.PersonComponent{BirthCityID: badCountryCity.ID}) != "" {
		t.Fatalf("expected empty birth ISO3 for missing country")
	}
	emptyCountry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	emptyCountryCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(emptyCountryCity, reg, modern.CompCity, modern.CityComponent{CountryID: emptyCountry.ID})
	if resolveBirthISO3(ws, reg, modern.PersonComponent{BirthCityID: emptyCountryCity.ID}) != "" {
		t.Fatalf("expected empty birth ISO3 for country without CompCountry")
	}

	hospBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true}) // 0 cash -> underfunded hygiene
	fcHosp := modern.FirmComponent{
		Currency: "usd",
		HospitalityOps: &modern.HospitalityOpsState{
			VenueCount:        0, // normalized to 1
			HygieneBudgetTier: modern.HygieneBudgetStrict,
			HygieneScore:      48.0, // <50 triggers StarRating--
			StarRating:        2,
		},
	}
	tickHospitalityOpsMonthly(ctx, ws, hospBiz.ID, &fcHosp, modern.BizArchetypeHospitalityVenue, cc, 500_000, owner.ID)
	if fcHosp.HospitalityOps.StarRating != 1 {
		t.Fatalf("expected StarRating decayed 2->1 on hygiene < 50, got %d", fcHosp.HospitalityOps.StarRating)
	}

	casBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true}) // 0 cash -> pay < taxAmt -> compliance -5
	fcCas := modern.FirmComponent{
		Currency:         "usd",
		PricingLever:     0.25,
		IsSyndicateFront: true,
		CasinoCompliance: nil, // triggers nil init to 80
	}
	tickCasinoComplianceMonthly(ctx, ws, casBiz.ID, &fcCas, modern.BizArchetypeCasino, cc, 1_000_000, 500_000, owner.ID)
	if fcCas.CasinoCompliance == nil || fcCas.CasinoCompliance.ComplianceScore >= 75.0 {
		t.Fatalf("expected casino compliance initialized and penalized for unpaid tax/pricing/syndicate front, got %+v", fcCas.CasinoCompliance)
	}

	// 5. Full Tick covering OpExArrears settlement, RivalLobbyRegulation compliance fee, and malformed business skips.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true}) // no CompFirm
	badCityBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(badCityBiz, reg, modern.CompFirm, modern.FirmComponent{CityID: 99999, Currency: "usd"})

	opexBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, opexBiz.ID, "usd", 5_000_000, "opex_seed")
	_ = kernel.SetComponent(opexBiz, reg, modern.CompFirm, modern.FirmComponent{
		CityID:        cityID,
		SectorID:      "tech",
		Currency:      "usd",
		PlayerOwned:   true,
		Headcount:     4,
		Productivity:  2.0,
		OpExArrears:   100_000,
		RivalReaction: RivalLobbyRegulation,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: opexBiz.ID, Kind: kernel.RelOwns})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick failed: %v", err)
	}
	fcOpexAfter, _, _ := kernel.GetComponent[modern.FirmComponent](opexBiz, reg, modern.CompFirm)
	if fcOpexAfter.OpExArrears != 0 {
		t.Fatalf("expected OpExArrears settled to 0, got %d", fcOpexAfter.OpExArrears)
	}
}
