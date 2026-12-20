package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestV140BusinessGovernanceBoardAndWaterfall(t *testing.T) {
	fc := FirmComponent{
		Currency:     kernel.ReserveCurrency,
		FundingStage: FundingStageSeriesB,
		CapTable: []EquityHolder{
			{HolderID: 1, Role: EquityRoleFounder, EquityBps: 4000, VotingMult: 10, Active: true},
			{HolderID: 2, Role: EquityRoleAngel, EquityBps: 2000, InvestedPrincipal: 2_000_000, SeniorityTier: 1, Active: true},
			{HolderID: 3, Role: EquityRoleVC, EquityBps: 4000, InvestedPrincipal: 8_000_000, SeniorityTier: 3, Active: true},
		},
		DebtTranches: []CorpDebtTranche{
			{ID: "t1", Kind: CorpDebtTermLoan, Principal: 500_000},
			{ID: "t2", Kind: CorpDebtSeniorNotes, Principal: 0},
			{ID: "t3", Kind: CorpDebtLBOFacility, Principal: 750_000},
		},
		RDPrograms: []RDProgram{
			{ID: "p1", Kind: RDKindEfficiency, Completed: true},
			{ID: "p2", Kind: RDKindAdjacentSKU, StartTick: 10, Completed: true},
			{ID: "p3", Kind: RDKindBreakthrough, StartTick: 10, Completed: true, MoatUntilTick: 100},
		},
	}

	if got := EffectiveExecutiveRole(fc); got != ExecRoleFounderCEO {
		t.Fatalf("default exec role = %q, want founder_ceo", got)
	}
	if got := EffectiveDividendPayoutBps(fc); got != 5000 {
		t.Fatalf("default private payout = %d, want 5000", got)
	}
	fc.PublicMarketID = 99
	if got := EffectiveDividendPayoutBps(fc); got != 2500 {
		t.Fatalf("default public payout = %d, want 2500", got)
	}

	board := ComputeBoardComposition(fc, 1)
	if board.TotalSeats != 7 || board.FounderVotingBps < 8000 {
		t.Fatalf("dual-class board unexpected: %+v", board)
	}

	totDebt := SyncFirmDebtPrincipal(&fc)
	if totDebt != 1_250_000 || len(fc.DebtTranches) != 2 {
		t.Fatalf("SyncFirmDebtPrincipal = %d len=%d", totDebt, len(fc.DebtTranches))
	}

	opexDisc, revAdd, shareAdd, evAdd, patent := ComputeRDMoatEffects(fc, 50)
	if opexDisc <= 0 || revAdd <= 0.30 || shareAdd <= 0 || evAdd < 2.0 || !patent {
		t.Fatalf("unexpected R&D moat effects: opex=%v rev=%v share=%v ev=%v patent=%v", opexDisc, revAdd, shareAdd, evAdd, patent)
	}

	// Seniority tier 3 ($8M pref) must be paid in full before tier 1 ($2M pref) on a $9M distressed exit.
	founderShare, payouts := ComputeExitWaterfall(fc, 1, 9_000_000, 50)
	if founderShare != 0 {
		t.Fatalf("expected 0 founder share on $9M exit with $10M prefs, got %d", founderShare)
	}
	var tier3Paid, tier1Paid kernel.Amount
	for _, po := range payouts {
		if po.HolderID == 3 {
			tier3Paid = po.Amount
		}
		if po.HolderID == 2 {
			tier1Paid = po.Amount
		}
	}
	if tier3Paid != 8_000_000 || tier1Paid != 1_000_000 {
		t.Fatalf("seniority waterfall failed: tier3=%d tier1=%d", tier3Paid, tier1Paid)
	}
}

func TestV140SovereignYieldTaxLedgerFOHELOCAndMobility(t *testing.T) {
	dUSA, fxUSA, resUSA := DefaultSovereignFiscalForISO("USA")
	if dUSA < 1.0 || fxUSA != 0 || !resUSA {
		t.Fatalf("unexpected USA fiscal baseline: %v %v %v", dUSA, fxUSA, resUSA)
	}
	yEM := SovereignBondYieldV140(0.08, 55, 0.14, 60, 0.95, 0.55, 0.03, false, "TUR")
	yBase := SovereignBondYield(0.08, 55, 0.14, 60)
	if yEM <= yBase {
		t.Fatalf("expected Debt/GDP + sanctions spread to lift yield: v140=%v base=%v", yEM, yBase)
	}
	if r := SovereignRatingFromSpread(0.003, false); r != "AAA" {
		t.Fatalf("rating = %q, want AAA", r)
	}
	if r := SovereignRatingFromSpread(0.05, true); r != "D" {
		t.Fatalf("haircut rating = %q, want D", r)
	}

	// CapitalTaxLedger + Wash Sale + Rollover.
	var tl *CapitalTaxLedger
	netG, loss := BookCapitalGainOrLoss(&tl, 2026, 10, kernel.ReserveCurrency, 42, 80_000, 100_000)
	if netG != 0 || loss != 20_000 {
		t.Fatalf("expected 20000 loss booked, got netG=%d loss=%d", netG, loss)
	}
	disallowed := ApplyWashSaleOnBuy(tl, 11, kernel.ReserveCurrency, 42, 15_000)
	if disallowed != 15_000 {
		t.Fatalf("expected 15000 wash-sale disallowance, got %d", disallowed)
	}
	netG2, _ := BookCapitalGainOrLoss(&tl, 2026, 15, kernel.ReserveCurrency, 99, 10_000, 0)
	if netG2 != 5_000 {
		t.Fatalf("expected remaining 5000 YTD loss to offset 10000 gain to 5000, got %d", netG2)
	}
	BookCapitalGainOrLoss(&tl, 2026, 18, kernel.ReserveCurrency, 99, 10_000, 500_000)
	ordOffset := RolloverTaxLedgerAnnual(tl, 2027, "USA", kernel.ReserveCurrency, 300_000)
	if ordOffset != 300_000 || tl.LossCarryforward[kernel.ReserveCurrency] != 190_000 {
		t.Fatalf("rollover unexpected: ordOffset=%d cf=%d", ordOffset, tl.LossCarryforward[kernel.ReserveCurrency])
	}

	// Family Office 2/20 math.
	if fee := ComputeQuarterlyFOMgmtFee(100_000_000); fee != 500_000 {
		t.Fatalf("quarterly 50bps mgmt fee = %d, want 500000", fee)
	}
	carry, newHWM := ComputeAnnualFOCarry(120_000_000, 100_000_000)
	// Hurdle = 108M, excess = 12M, 20% carry = 2.4M, newHWM = 117.6M.
	if carry != 2_400_000 || newHWM != 117_600_000 {
		t.Fatalf("annual carry unexpected: carry=%d hwm=%d", carry, newHWM)
	}
	if maxR := ComputeFOMaxLPFundraiseUSD(200_000_000, 80, false); maxR <= 0 {
		t.Fatalf("expected positive FO LP raise cap")
	}

	// Land Dev & HELOC.
	spec, ok := ComputeLandDevSpec(LandGradeSmallPlot, PropClassMultifamily, "", 20_000_000, 2000)
	if !ok || spec.TotalUnits != 4 || spec.HardBudgetLocal <= 0 {
		t.Fatalf("land dev spec unexpected: ok=%v %+v", ok, spec)
	}
	lim, frozen := ComputeHELOCMaxLimit(100_000_000, 50_000_000, 0, true, 750)
	if frozen || lim != 35_000_000 {
		t.Fatalf("HELOC max limit = %d frozen=%v, want 35000000", lim, frozen)
	}
	if _, frz := ComputeHELOCMaxLimit(100_000_000, 80_000_000, 15_000_000, true, 750); !frz {
		t.Fatalf("expected HELOC freeze above 90%% CLTV")
	}

	// Remittances, Reunification, Heritage & Relocation.
	feeDom, blkDom := ComputeRemittanceCorridorFeeBps("USA", "USA", kernel.ReserveCurrency, kernel.ReserveCurrency, 1, 1, 0, 0)
	if feeDom != 0 || blkDom {
		t.Fatalf("domestic remittance should be 0 bps")
	}
	if _, blk := ComputeRemittanceCorridorFeeBps("USA", "NGA", kernel.ReserveCurrency, "ngn", 1, 4, 0.90, 0); !blk {
		t.Fatalf("expected Tier-3 embargo block")
	}
	polParent := FamilyReunificationPolicyForISO("USA", kernel.RelParent, false)
	if !polParent.Eligible || !polParent.RequireCitizen || polParent.QueueMonths != 15 {
		t.Fatalf("USA parent policy unexpected: %+v", polParent)
	}
	if odds := ComputeFamilyReunificationOdds(false, 0, 0, 2.5); odds < 0.85 {
		t.Fatalf("unexpected reunification odds %v", odds)
	}
	if w, _, _, capS, edu := HeritagePlanMonthlySpec(HeritagePlanBilingualImmersion); w <= 0 || capS < 95 || edu <= 0 {
		t.Fatalf("bilingual immersion spec unexpected")
	}
	cDom := ComputeRelocationCostLocal(true, 1000, 500_000, 500_000, true, 2, true)
	cSingle := ComputeRelocationCostLocal(true, 1000, 500_000, 500_000, false, 0, false)
	if cDom <= cSingle {
		t.Fatalf("domestic family move should cost more than single: %d vs %d", cDom, cSingle)
	}
	if IsMidTermSchoolMonth(7, 40.0) || !IsMidTermSchoolMonth(3, 40.0) || IsMidTermSchoolMonth(1, -33.0) {
		t.Fatalf("mid-term hemisphere logic unexpected")
	}
	if fee := ComputeSchoolTransferFee(500_000, ChildSchoolPrivate); fee != 125_000 {
		t.Fatalf("private school transfer fee = %d, want 125000", fee)
	}

	// Unified Estate/Gift Tax (single exemption, living gift tracking).
	tax1, used1 := ComputeUnifiedEstateOrGiftTaxUSD(50_000_000, 0.40, "USA", 0, true, 1.0)
	if tax1 != 0 || used1 <= 0 {
		t.Fatalf("living gift under USA exemption should consume lifetime credit: tax=%d used=%d", tax1, used1)
	}
	tax2, _ := ComputeUnifiedEstateOrGiftTaxUSD(2_000_000_000, 0.40, "USA", used1, false, 1.0)
	if tax2 <= 0 {
		t.Fatalf("expected positive estate tax above USA exemption, got %d", tax2)
	}
	if capRet := RetirementExemptionUSDForISO("USA", 80_000); capRet != USARetirementExemptionUSD {
		t.Fatalf("USA retirement cap = %d", capRet)
	}
	if capRetOther := RetirementExemptionUSDForISO("NGA", 2_000); capRetOther <= 0 {
		t.Fatalf("NGA retirement cap = %d", capRetOther)
	}
	if d := ApproxCityDistanceKm(40.7, -5, 34.0, -8); d < 3000 {
		t.Fatalf("expected NYC-LA distance >= 3000km, got %v", d)
	}
	// Cover remaining LandDevSpec, HELOC, Remittance, and Reunification policy branches.
	for _, tc := range [][2]string{
		{LandGradeSmallPlot, PropClassResidential},
		{LandGradeSmallPlot, PropClassRetail},
		{LandGradeCropland, PropClassMultifamily},
		{LandGradeCropland, PropClassOffice},
		{LandGradeTimberland, PropClassWarehouse},
	} {
		if _, ok := ComputeLandDevSpec(tc[0], tc[1], "", 20_000_000, 0); !ok {
			t.Fatalf("expected valid land dev spec for %v", tc)
		}
	}
	if _, ok := ComputeLandDevSpec(LandGradeSmallPlot, "invalid", "", 20_000_000, 0); ok {
		t.Fatal("expected invalid target class rejected")
	}
	if ComputeHELOCAnnualRate(0.04, 700, 0.01) <= 0.04 {
		t.Fatal("expected HELOC APR > policy rate")
	}
	if ComputeHELOCMonthlyMinPayment(LoanComponent{RemainingPrincipal: 10_000_000, AnnualRate: 0.07, RemainingMonths: 180}) <= 0 {
		t.Fatal("expected draw-period interest-only payment > 0")
	}
	if ComputeHELOCMonthlyMinPayment(LoanComponent{RemainingPrincipal: 10_000_000, AnnualRate: 0.07, RemainingMonths: 60}) <= 0 {
		t.Fatal("expected repay-period amortized payment > 0")
	}
	for _, p := range AllHeritageLangPlans() {
		_, _, _, _, _ = HeritagePlanMonthlySpec(p)
	}
	_ = FamilyReunificationPolicyForISO("USA", kernel.RelSpouse, false)
	_ = FamilyReunificationPolicyForISO("USA", kernel.RelChild, true)
	_ = FamilyReunificationPolicyForISO("DEU", kernel.RelChild, false)
	_ = FamilyReunificationPolicyForISO("CAN", kernel.RelParent, false)
	_ = FamilyReunificationPolicyForISO("SGP", kernel.RelParent, false)
	_ = FamilyReunificationPolicyForISO("DEU", kernel.RelParent, false)
	_ = FamilyReunificationPolicyForISO("DEU", kernel.RelSibling, false)
	_ = FamilyReunificationPolicyForISO("USA", kernel.RelSibling, false)
	_ = FamilyReunificationPolicyForISO("USA", "unknown", false)
	_, _ = ComputeRemittanceCorridorFeeBps("USA", "DEU", "eur", "eur", 1, 1, 0, 0)
	_, _ = ComputeRemittanceCorridorFeeBps("USA", "TUR", kernel.ReserveCurrency, "try", 1, 2, 0.30, 0.10)
	_, _ = ComputeRemittanceCorridorFeeBps("USA", "NGA", kernel.ReserveCurrency, "ngn", 1, 4, 0, 0)
}

func TestV140UnifiedEstateLiquidationAndBankruptcyAllClasses(t *testing.T) {
	ws := kernel.NewWorldState(1409, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	comps := kernel.NewComponentRegistry()
	if err := RegisterAll(comps); err != nil {
		t.Fatal(err)
	}
	bus := kernel.NewEventBus()

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, kernel.ReserveCurrency, 100_000_000_000, "test:seed")
	_ = ws.Ledger.Mint(0, hhPool.ID, kernel.ReserveCurrency, 100_000_000_000, "test:seed")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, comps, CompCountry, CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, CPIIndex: 1.0,
		TreasuryID: treasury.ID, HouseholdPoolID: hhPool.ID, GDPPerCapitaUSD: 80_000,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, comps, CompCity, CityComponent{CountryID: country.ID, MedianFormalWage: 400_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, kernel.ReserveCurrency, 50_000, "test:cash")

	// Attach all asset classes: CD, Bond, Equity, Collectible, Non-primary Property (+mortgage/HELOC), Primary Property, Private Business, Family Office, Offshore, Trust, Retirement, Angel, LP.
	cd := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(cd, comps, CompDeposit, DepositComponent{CountryID: country.ID, Currency: kernel.ReserveCurrency, Principal: 500_000, AccruedInterest: 10_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: cd.ID, Kind: kernel.RelOwns})

	bond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bond, comps, CompBond, BondHoldingComponent{CountryID: country.ID, Currency: kernel.ReserveCurrency, Principal: 600_000, YieldRate: 0.04, CouponRate: 0.04})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bond.ID, Kind: kernel.RelOwns})

	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, comps, CompMarket, MarketComponent{CountryID: country.ID, Currency: kernel.ReserveCurrency, Price: 10_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 100_000, "cost_basis": 800_000}})

	item := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(item, comps, CompItem, ItemComponent{DefID: "art_piece", Currency: kernel.ReserveCurrency, PurchasePrice: 400_000, Liquidity: 0.7})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: item.ID, Kind: kernel.RelOwns})

	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, comps, CompProperty, PropertyComponent{CityID: city.ID, Currency: kernel.ReserveCurrency, CurrentValue: 3_000_000, IsPrimary: false})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, biz.ID, kernel.ReserveCurrency, 2_000_000, "test:biz")
	_ = kernel.SetComponent(biz, comps, CompFirm, FirmComponent{CityID: city.ID, Currency: kernel.ReserveCurrency, PlayerOwned: true, TrailingEBITDA: []kernel.Amount{200_000, 200_000, 200_000}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

	fo := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true})
	_ = ws.Ledger.Mint(0, fo.ID, kernel.ReserveCurrency, 5_000_000, "test:fo")
	_ = kernel.SetComponent(fo, comps, CompFamilyOffice, FamilyOfficeComponent{OwnerID: actor.ID, CountryID: country.ID, Currency: kernel.ReserveCurrency, GPCapital: 3_000_000, ExternalLPCapital: 2_000_000, ExternalLPNAV: 2_000_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: fo.ID, Kind: kernel.RelOwns})

	escrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, escrow.ID, kernel.ReserveCurrency, 1_000_000, "test:trust")

	_ = kernel.SetComponent(actor, comps, CompPerson, PersonComponent{
		ResidenceCountryID: country.ID, ResidenceCityID: city.ID, AgeYears: 45, FamilyOfficeID: fo.ID,
		OffshoreBalanceUSD: 2_000_000,
		TrustFunds:         []TrustFundAccount{{ID: "t1", Kind: TrustKindChildTrust, EscrowEntityID: escrow.ID, Currency: kernel.ReserveCurrency, Status: "locked", CreatedTick: 0}},
		RetirementAccounts: []RetirementAccount{{CountryISO3: "USA", Currency: kernel.ReserveCurrency, Balance: 200_000_000}},
		AngelInvestments:   []AngelInvestment{{ID: "a1", Currency: kernel.ReserveCurrency, InvestedLocal: 1_000_000, Status: PrivateWealthStatusActive}},
		LPFundCommitments:  []LPFundCommitment{{ID: "l1", Currency: kernel.ReserveCurrency, CalledLocal: 1_000_000, CurrentNAVLocal: 1_200_000, Status: PrivateWealthStatusActive}},
	})

	val := ComputeUnifiedEstateValuationUSD(ws, comps, actor.ID)
	if val.GrossEstateUSD <= 200_000_000 || val.FamilyOfficeGPUSD <= 0 || val.PrivateBizUSD <= 0 {
		t.Fatalf("unexpected unified estate valuation: %+v", val)
	}
	nw := EstimateNetWorthUSD(ws, comps, actor.ID)
	if nw <= 0 {
		t.Fatalf("expected positive NetWorthUSD, got %d", nw)
	}

	// Liquidate part of estate via RaiseEstateLiquidityUSD and verify conservation.
	raised, cnt, _, _ := RaiseEstateLiquidityUSD(ws, comps, actor.ID, capPool.ID, hhPool.ID, 50_000_000, kernel.ReserveCurrency)
	if raised <= 0 || cnt == 0 {
		t.Fatalf("expected estate liquidation raised > 0, got raised=%d cnt=%d", raised, cnt)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("estate liquidation conservation failed: %v", err)
	}

	// Re-attach fresh business + FO + offshore + trust + retirement excess + angel/LP for ExecuteDeepBankruptcy test.
	biz2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, biz2.ID, kernel.ReserveCurrency, 3_000_000, "test:biz2")
	_ = kernel.SetComponent(biz2, comps, CompFirm, FirmComponent{CityID: city.ID, Currency: kernel.ReserveCurrency, PlayerOwned: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz2.ID, Kind: kernel.RelOwns})

	fo2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true})
	_ = ws.Ledger.Mint(0, fo2.ID, kernel.ReserveCurrency, 4_000_000, "test:fo2")
	_ = kernel.SetComponent(fo2, comps, CompFamilyOffice, FamilyOfficeComponent{OwnerID: actor.ID, CountryID: country.ID, Currency: kernel.ReserveCurrency, GPCapital: 2_000_000, ExternalLPNAV: 2_000_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: fo2.ID, Kind: kernel.RelOwns})

	escrow2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, escrow2.ID, kernel.ReserveCurrency, 500_000, "test:trust2")
	pcNow, _, _ := kernel.GetComponent[PersonComponent](actor, comps, CompPerson)
	pcNow.OffshoreBalanceUSD = 1_000_000
	pcNow.FamilyOfficeID = fo2.ID
	pcNow.TrustFunds = []TrustFundAccount{{ID: "t2", Kind: TrustKindChildTrust, EscrowEntityID: escrow2.ID, Currency: kernel.ReserveCurrency, Status: "locked", CreatedTick: 0}}
	pcNow.AngelInvestments = []AngelInvestment{{ID: "a2", Currency: kernel.ReserveCurrency, InvestedLocal: 500_000, Status: PrivateWealthStatusActive}}
	pcNow.LPFundCommitments = []LPFundCommitment{{ID: "l2", Currency: kernel.ReserveCurrency, CalledLocal: 500_000, CurrentNAVLocal: 600_000, Status: PrivateWealthStatusActive}}
	_ = kernel.SetComponent(actor, comps, CompPerson, pcNow)
	ws.Contracts.Add(kernel.Contract{Kind: "personal_loan", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt, Payer: actor.ID, Payee: hhPool.ID, Resource: kernel.ReserveCurrency, Amount: 1_000_000, ArrearsAmount: 90_000_000, Active: true})

	bkRes, err := ExecuteDeepBankruptcy(ws, comps, nil, bus, actor.ID, capPool.ID, true)
	if err != nil {
		t.Fatalf("ExecuteDeepBankruptcy: %v", err)
	}
	if bkRes.BusinessesLiquidated < 2 || bkRes.OffshoreSweptUSD != 1_000_000 || bkRes.RetirementExcessSweptUSD <= 0 {
		t.Fatalf("expected all 5 v1.4.0 bankruptcy sweeps active: %+v", bkRes)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("bankruptcy conservation failed: %v", err)
	}
}
