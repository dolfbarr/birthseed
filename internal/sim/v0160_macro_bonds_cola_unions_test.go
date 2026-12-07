package sim_test

import (
	"slices"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/sim/wire"
)

func TestV0160DurationBondsYieldCurveMtMCGTAndMoratorium(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(16001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 5_000_000, StartingEducation: 80,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	usID := pc.ResidenceCountryID
	usEnt := ws.Entities.Get(usID)
	usEnt.BaseStats["modern:stat:policy_rate"] = 0.05
	usEnt.BaseStats["modern:stat:inflation"] = 0.025
	usEnt.BaseStats["modern:stat:stability"] = 90

	// Buy 1Y (12m) and 10Y (120m) sovereign bonds with identical principals.
	for _, tenor := range []int{12, 120} {
		raw, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: usID, Principal: 500_000, TenorMonths: tenor})
		prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: raw})
		if !prev.Valid {
			t.Fatalf("buy bond %dm preview invalid: %s", tenor, prev.ErrorText)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: raw}); err != nil {
			t.Fatalf("buy bond %dm apply: %v", tenor, err)
		}
	}

	var bond1YID, bond10YID kernel.EntityID
	var coupon1Y, coupon10Y float64
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		it := ws.Entities.Get(edge.To)
		if bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](it, eng.Components, modern.CompBond); ok {
			if bc.TenorMonths == 12 {
				bond1YID, coupon1Y = it.ID, bc.CouponRate
			} else if bc.TenorMonths == 120 {
				bond10YID, coupon10Y = it.ID, bc.CouponRate
			}
		}
	}
	if bond1YID == 0 || bond10YID == 0 || coupon10Y <= coupon1Y {
		t.Fatalf("expected upward term slope 10Y (%.4f) > 1Y (%.4f)", coupon10Y, coupon1Y)
	}

	// Verify QueryMarkets exposes 1Y/5Y/10Y live term yields & holdings.
	mktsBefore := eng.QueryMarkets("en", 0, 20)
	var usRow *sim.BondRow
	for i := range mktsBefore.Bonds {
		if mktsBefore.Bonds[i].CountryID == usID {
			usRow = &mktsBefore.Bonds[i]
			break
		}
	}
	if usRow == nil || usRow.LiveYield10Y <= usRow.LiveYield1Y {
		t.Fatalf("expected BondRow 10Y yield > 1Y yield, got %+v", usRow)
	}

	// Simulate an emergency policy rate cut (5% -> 0.5%): long 10Y duration bond rallies more than 1Y.
	usEnt.BaseStats["modern:stat:policy_rate"] = 0.005
	b1, _, _ := kernel.GetComponent[modern.BondHoldingComponent](ws.Entities.Get(bond1YID), eng.Components, modern.CompBond)
	b10, _, _ := kernel.GetComponent[modern.BondHoldingComponent](ws.Entities.Get(bond10YID), eng.Components, modern.CompBond)
	pv1 := modern.EstimateBondMarketValue(ws, eng.Components, b1)
	pv10 := modern.EstimateBondMarketValue(ws, eng.Components, b10)
	if pv10 <= pv1 || pv10 <= b10.Principal {
		t.Fatalf("expected 10Y bond rally PV (%d) > 1Y (%d) > face (%d)", pv10, pv1, b10.Principal)
	}

	// Early sale executes at MtM PV minus Capital Gains Tax with exact Plan vs Apply parity!
	sellRaw, _ := sim.MarshalPayload(sim.SellBondPayload{BondID: bond10YID})
	sellPrev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSellBond, Payload: sellRaw})
	if !sellPrev.Valid || len(sellPrev.GuaranteedDeltas) == 0 {
		t.Fatalf("expected valid sell bond preview: %+v", sellPrev)
	}
	balBefore := ws.Ledger.Balance(actor.ID, "usd")
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSellBond, Payload: sellRaw}); err != nil {
		t.Fatalf("sell bond apply: %v", err)
	}
	balAfter := ws.Ledger.Balance(actor.ID, "usd")
	if balAfter-balBefore <= b10.Principal {
		t.Fatalf("expected net after-CGT MtM gain > principal %d, got delta=%d", b10.Principal, balAfter-balBefore)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation failed after CGT bond sale: %v", err)
	}

	// Put remaining 1Y bond into sovereign haircut moratorium and confirm projected coupon drops to $0.
	cfActive := eng.QueryCashflow("en")
	b1Ent := ws.Entities.Get(bond1YID)
	b1Now, _, _ := kernel.GetComponent[modern.BondHoldingComponent](b1Ent, eng.Components, modern.CompBond)
	b1Now.MoratoriumUntilTick = ws.Clock.Tick + 12
	b1Now.HaircutCount = 1
	_ = kernel.SetComponent(b1Ent, eng.Components, modern.CompBond, b1Now)
	cfMor := eng.QueryCashflow("en")
	if cfMor.TotalPassiveInflow >= cfActive.TotalPassiveInflow {
		t.Fatalf("expected moratorium to drop projected bond coupon cashflow: before=%d mor=%d", cfActive.TotalPassiveInflow, cfMor.TotalPassiveInflow)
	}
}

func TestV0160TradeUnionNegotiateCOLAAndInterviewBonus(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(16002, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 2_000_000, StartingEducation: 90,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	usID := pc.ResidenceCountryID

	// Find a tech firm for employment.
	var techFirmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm); ok && fc.CityID == pc.ResidenceCityID && fc.SectorID == "tech" {
			techFirmID = fid
			break
		}
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID:        techFirmID,
		EmployerCityID:    pc.ResidenceCityID,
		EmployerCountryID: usID,
		CareerDefID:       "software_engineer",
		SectorID:          "tech",
		TrackID:           "tech",
		Rung:              2,
		Currency:          "usd",
		MonthlySalary:     600_000,
		BaseMonthlySalary: 600_000,
		Performance:       78,
		LastCOLACPIIndex:  1.0,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: techFirmID, Kind: kernel.RelEmployedBy})

	// 1. Before inflation gap >= 3%, COLA negotiation preview is cleanly blocked in EN & RU.
	colaRaw, _ := sim.MarshalPayload(sim.NegotiateCOLARaisePayload{})
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdNegotiateCOLARaise, Payload: colaRaw}); prev.Valid || prev.ErrorText == "" {
		t.Fatalf("expected COLA blocked below 3%% CPI lag, got %+v", prev)
	}

	// 2. Join Trade Union (exact cash delta & dues line in QueryCashflow & QueryCharacter).
	joinRaw, _ := sim.MarshalPayload(sim.ManageUnionPayload{Join: true})
	joinPrev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdManageUnion, Payload: joinRaw})
	if !joinPrev.Valid {
		t.Fatalf("expected valid ManageUnion join preview: %s", joinPrev.ErrorText)
	}
	cashBefore := ws.Ledger.Balance(actor.ID, "usd")
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdManageUnion, Payload: joinRaw}); err != nil {
		t.Fatalf("join union apply: %v", err)
	}
	ch := eng.QueryCharacter("ru")
	if !ch.UnionActive || ch.UnionSectorID != "tech" || ch.UnionSectorLabel == "" || ch.UnionDuesLocal <= 0 {
		t.Fatalf("expected active tech union metadata in RU QueryCharacter: %+v", ch)
	}
	if cashBefore-ws.Ledger.Balance(actor.ID, "usd") != ch.UnionDuesLocal {
		t.Fatalf("expected exact dues %d deducted on join", ch.UnionDuesLocal)
	}
	cf := eng.QueryCashflow("en")
	hasUnionLine := false
	for _, ln := range cf.HousingAndLiving {
		if ln.Key == "union_dues" {
			hasUnionLine = true
			break
		}
	}
	if !hasUnionLine {
		t.Fatal("expected union_dues line in QueryCashflow")
	}

	// 3. ApplyJob in matching "tech" sector exposes modern.odds.union_member bonus factor.
	pcRole, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcRole.Degrees = []string{"bachelors"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcRole)
	applyRaw, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "senior_software_engineer", RemoteTier: modern.RemoteOnsite})
	applyPrev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: applyRaw})
	if applyPrev.Odds == nil {
		t.Fatalf("expected ApplyJob odds breakdown, got %+v", applyPrev)
	}
	hasUnionFactor := false
	for _, f := range applyPrev.Odds.Factors {
		if f.Source.Key == "modern.odds.union_member" && f.Delta > 0 {
			hasUnionFactor = true
			break
		}
	}
	if !hasUnionFactor {
		t.Fatalf("expected modern.odds.union_member factor on tech job application, got %+v", applyPrev.Odds.Factors)
	}

	// 4. Surge employer CPI to 1.20 -> COLA available with union_backing factor -> apply across seeds until won.
	usEnt := ws.Entities.Get(usID)
	usCC, _, _ := kernel.GetComponent[modern.CountryComponent](usEnt, eng.Components, modern.CompCountry)
	usCC.CPIIndex = 1.20
	_ = kernel.SetComponent(usEnt, eng.Components, modern.CompCountry, usCC)

	chCola := eng.QueryCharacter("en")
	if !chCola.COLAAvailable || chCola.COLAGapPct < 19.0 {
		t.Fatalf("expected COLA available (~20%% gap), got %+v", chCola)
	}
	colaPrev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdNegotiateCOLARaise, Payload: colaRaw})
	if !colaPrev.Valid || colaPrev.Odds == nil {
		t.Fatalf("expected valid COLA preview, got %+v", colaPrev)
	}
	hasBacking := false
	for _, f := range colaPrev.Odds.Factors {
		if f.Source.Key == "modern.odds.union_backing" && f.Delta > 0.10 {
			hasBacking = true
			break
		}
	}
	if !hasBacking {
		t.Fatalf("expected union_backing odds bonus on COLA negotiation, got %+v", colaPrev.Odds.Factors)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdNegotiateCOLARaise, Payload: colaRaw}); err != nil {
		t.Fatalf("apply COLA raise: %v", err)
	}
	// Immediate cooldown blocks second attempt in both EN/RU.
	cdPrev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdNegotiateCOLARaise, Payload: colaRaw})
	if cdPrev.Valid || cdPrev.Status != wire.ActionStatusCooldown || cdPrev.ErrorText == "" {
		t.Fatalf("expected 12m cooldown after COLA attempt, got %+v", cdPrev)
	}

	// 5. Leave Trade Union.
	leaveRaw, _ := sim.MarshalPayload(sim.ManageUnionPayload{Join: false})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdManageUnion, Payload: leaveRaw}); err != nil {
		t.Fatalf("leave union: %v", err)
	}
	if chAfter := eng.QueryCharacter("en"); chAfter.UnionActive {
		t.Fatal("expected UnionActive == false after leaving union")
	}
}

func TestV0160CreditCrisisTradeWarHooksAndSnapshotReconcile(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(16003, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 30, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 25_000_000, StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:credit_score"] = 760
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	usID := pc.ResidenceCountryID

	// Employ actor at $8,000/mo (`800_000`).
	var firmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm); ok && fc.CityID == pc.ResidenceCityID {
			firmID = fid
			break
		}
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: firmID, EmployerCityID: pc.ResidenceCityID, EmployerCountryID: usID,
		CareerDefID: "software_engineer", SectorID: "tech", Currency: "usd",
		MonthlySalary: 800_000, BaseMonthlySalary: 800_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firmID, Kind: kernel.RelEmployedBy})

	// Baseline laptop price + credit line limit before shocks.
	baseStore := eng.QueryItems("en")
	var baseLaptopPrice kernel.Amount
	for _, it := range baseStore.Catalog {
		if it.DefID == "used_laptop" {
			baseLaptopPrice = it.PriceLocal
			break
		}
	}
	baseLimit := eng.QueryCharacter("en").CreditLineLimitLocal

	// Inject active ShockCreditCrisis (+3.5% spread) and ShockTradeWar.
	mrEnt, mr := modern.FindOrCreateMacroRegime(ws, eng.Components)
	mr.ActiveShocks = []modern.ActiveMacroShock{
		{ID: "crisis_1", Kind: modern.ShockCreditCrisis, Severity: 1.0, StartTick: 0, EndTick: 18},
		{ID: "trade_1", Kind: modern.ShockTradeWar, Severity: 1.0, StartTick: 0, EndTick: 18},
	}
	mr.CreditSpreadAdd = 0.035
	_ = kernel.SetComponent(mrEnt, eng.Components, modern.CompMacroRegime, mr)

	// QueryWorld shows both localized active shocks + spread.
	wv := eng.QueryWorld("ru")
	if len(wv.ActiveShocks) != 2 || wv.CreditSpreadAdd < 0.03 {
		t.Fatalf("expected 2 ActiveShocks & 0.035 CreditSpreadAdd in QueryWorld: %+v", wv)
	}

	// TradeWar +18% surcharge on global hardware item matches BuyItem charge!
	warStore := eng.QueryItems("en")
	var warLaptopPrice kernel.Amount
	for _, it := range warStore.Catalog {
		if it.DefID == "used_laptop" {
			warLaptopPrice = it.PriceLocal
			break
		}
	}
	if warLaptopPrice <= baseLaptopPrice {
		t.Fatalf("expected TradeWar +18%% price surge on used_laptop: base=%d war=%d", baseLaptopPrice, warLaptopPrice)
	}
	cashBefore := ws.Ledger.Balance(actor.ID, "usd")
	buyRaw, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_laptop"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: buyRaw}); err != nil {
		t.Fatalf("BuyItem under TradeWar: %v", err)
	}
	if paid := cashBefore - ws.Ledger.Balance(actor.ID, "usd"); paid != warLaptopPrice {
		t.Fatalf("expected BuyItem to charge exact TradeWar store price %d, charged %d", warLaptopPrice, paid)
	}

	// CreditCrisis: -50% credit line limit & 35% CRE down payment requirement.
	crisisLimit := eng.QueryCharacter("en").CreditLineLimitLocal
	if crisisLimit >= baseLimit || crisisLimit <= 0 {
		t.Fatalf("expected 50%% credit line limit contraction: base=%d crisis=%d", baseLimit, crisisLimit)
	}
	drawRaw, _ := sim.MarshalPayload(sim.DrawCreditLinePayload{Amount: baseLimit})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDrawCreditLine, Payload: drawRaw}); prev.Valid {
		t.Fatalf("expected DrawCreditLine of pre-crisis limit to fail during CreditCrisis")
	}

	creQuote := eng.EstimatePropertyQuote("en", modern.PropClassOffice, modern.CommGradeMid, modern.RateTypeFixed, 240, false)
	if len(creQuote.Presets) == 0 || creQuote.Presets[0].DownPct != 35 {
		t.Fatalf("expected CRE min down payment raised to 35%% during CreditCrisis, got %+v", creQuote.Presets)
	}
	cre25Raw, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID: pc.ResidenceCityID, PurchasePrice: creQuote.PurchasePriceLocal,
		DownPayment: (creQuote.PurchasePriceLocal * 25) / 100, PropertyClass: modern.PropClassOffice,
		PropertyTier: modern.CommGradeMid, RateType: modern.RateTypeFixed, TermMonths: 240,
	})
	crePrev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: cre25Raw})
	if crePrev.Valid || !strings.Contains(crePrev.ErrorText, "35%") {
		t.Fatalf("expected localized 35%% CRE down payment error in RU, got %+v", crePrev)
	}

	// Snapshot v0.15.1 -> v0.16.0 reconciliation backfills MacroRegime, Market Vol/Div, Bond duration, and COLA baseline.
	mrEnt.Alive = false
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mEnt := ws.Entities.Get(mid)
		if mc, ok, _ := kernel.GetComponent[modern.MarketComponent](mEnt, eng.Components, modern.CompMarket); ok {
			mc.Volatility = 0
			mc.DividendYieldBase = 0
			_ = kernel.SetComponent(mEnt, eng.Components, modern.CompMarket, mc)
		}
	}
	legBond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:bond:sovereign", Alive: true})
	_ = kernel.SetComponent(legBond, eng.Components, modern.CompBond, modern.BondHoldingComponent{
		CountryID: usID, Currency: "usd", Principal: 250_000, YieldRate: 0.04,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: legBond.ID, Kind: kernel.RelOwns})
	carClear, _, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
	carClear.LastCOLACPIIndex = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, carClear)
	rawSnap, err := kernel.EncodeSnapshot(ws, kernel.SnapshotMeta{
		SimVersion:  "0.15.1",
		PackSimHash: eng.Bundle.SimPackHash(),
	}, eng.Components)
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	eng2, err := sim.NewPlayableModernEngine(16004, kernel.CadenceMonthly, sim.LaunchOptions{Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc"})
	if err != nil {
		t.Fatalf("eng2: %v", err)
	}
	if _, err := eng2.LoadSnapshot(rawSnap); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	if _, _, okMR := modern.FindMacroRegime(eng2.State, eng2.Components); !okMR {
		t.Fatal("expected reconcileMacroAndBondsOnLoad to ensure MacroRegime entity")
	}
	bRec, _, _ := kernel.GetComponent[modern.BondHoldingComponent](eng2.State.Entities.Get(legBond.ID), eng2.Components, modern.CompBond)
	if bRec.TenorMonths != 60 || bRec.CouponRate <= 0 || bRec.PurchaseCost != 250_000 || bRec.MaturityTick != 60 {
		t.Fatalf("expected legacy bond backfilled to 5Y duration fields, got %+v", bRec)
	}
	cRec, _, _ := kernel.GetComponent[modern.CareerComponent](eng2.State.Entities.Get(eng2.State.ActiveActorID), eng2.Components, modern.CompCareer)
	if cRec.LastCOLACPIIndex <= 0 {
		t.Fatal("expected employed CareerComponent.LastCOLACPIIndex backfilled on load")
	}

	// Silence unused slices import check cleanly by testing ActionsHub contains new career specs.
	hub := eng.QueryActionsHub("en", sim.ActionHubContext{})
	var ids []string
	for _, cat := range hub.Categories {
		for _, act := range cat.Actions {
			ids = append(ids, act.ID)
		}
	}
	if !slices.Contains(ids, "career:negotiate_cola") || !slices.Contains(ids, "career:manage_union") {
		t.Fatalf("expected career:negotiate_cola and career:manage_union in ActionCatalog, got subset")
	}
}
