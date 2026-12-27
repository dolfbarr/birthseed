package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestV450BankruptcyFullLiquidationAndGuards(t *testing.T) {
	t.Parallel()

	// Helper guards: IsNonDischargeableContractKind, IsBankruptcyExemptItem, InsolvencyCashThreshold.
	for _, k := range []string{"tax", "child_support", "alimony", "mortgage", "auto_loan", "student_loan_fed"} {
		if !IsNonDischargeableContractKind(k) {
			t.Fatalf("expected %q to be non-dischargeable", k)
		}
	}
	if IsNonDischargeableContractKind("credit_line") {
		t.Fatal("credit_line must be dischargeable")
	}
	if !IsBankruptcyExemptItem(nil, 100, 100) ||
		!IsBankruptcyExemptItem(&kernel.ItemDef{Surface: kernel.SurfaceCredential}, 100, 100) ||
		IsBankruptcyExemptItem(&kernel.ItemDef{PricingModel: kernel.PricingAssetTier}, 100, 100) ||
		!IsBankruptcyExemptItem(&kernel.ItemDef{Slot: "vehicle"}, 100, 200) ||
		IsBankruptcyExemptItem(&kernel.ItemDef{Slot: "vehicle"}, 500, 200) ||
		!IsBankruptcyExemptItem(&kernel.ItemDef{Slot: "computing"}, 100, 200) {
		t.Fatal("IsBankruptcyExemptItem classification mismatch")
	}
	if InsolvencyCashThreshold(InsolvencyMetrics{TotalArrearsLocal: 100, MonthlyDebtServiceLocal: 50_000}, 200_000) != 50_000 ||
		InsolvencyCashThreshold(InsolvencyMetrics{TotalArrearsLocal: 100, MonthlyDebtServiceLocal: 100}, 200_000) != 10_000 ||
		InsolvencyCashThreshold(InsolvencyMetrics{MonthlyDebtServiceLocal: 5_000}, 200_000) != 5_000 ||
		InsolvencyCashThreshold(InsolvencyMetrics{}, 200_000) != 10_000 {
		t.Fatal("InsolvencyCashThreshold mismatch")
	}

	comps := kernel.NewComponentRegistry()
	if err := RegisterAll(comps); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(4506, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "E", BaseFX: 0.90},
	}, 1, 2, 3)

	// Error guards on ExecuteDeepBankruptcy.
	if _, err := ExecuteDeepBankruptcy(nil, nil, nil, nil, 0, 0, true); err == nil {
		t.Fatal("expected error for nil world state")
	}
	if _, err := ExecuteDeepBankruptcy(ws, comps, nil, nil, 9999, 0, true); err == nil {
		t.Fatal("expected error for missing actor")
	}
	noPC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	if _, err := ExecuteDeepBankruptcy(ws, comps, nil, nil, noPC.ID, 0, true); err == nil {
		t.Fatal("expected error for missing PersonComponent")
	}

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	trPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 900_000_000, "init")
	_ = ws.Ledger.Mint(0, hhPool.ID, "usd", 900_000_000, "init")
	_ = ws.Ledger.Mint(0, trPool.ID, "usd", 900_000_000, "init")

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, comps, CompCountry, CountryComponent{
		ISO3: "USA", Currency: "usd", GDPPerCapitaUSD: 75_000, CPIIndex: 1.0,
		TreasuryID: trPool.ID, HouseholdPoolID: hhPool.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, comps, CompCity, CityComponent{CountryID: cty.ID, MedianFormalWage: 400_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	coOwner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, comps, CompPerson, PersonComponent{ResidenceCityID: city.ID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 75})

	// Multi-currency liquid funds to exercise foreign cash sweep.
	_ = ws.Ledger.Mint(0, actor.ID, "eur", 100_000, "init")

	// Savings, CD, Bond, Equity, two vehicles (1st exempt, 2nd liquidated with auto loan), luxury item.
	savEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(savEnt, comps, CompSavings, SavingsAccountComponent{CountryID: cty.ID, Currency: "usd", Balance: 100_000})
	cdEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(cdEnt, comps, CompDeposit, DepositComponent{CountryID: cty.ID, Currency: "usd", Principal: 100_000})
	bondEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bondEnt, comps, CompBond, BondHoldingComponent{CountryID: cty.ID, Currency: "usd", Principal: 100_000, YieldRate: 0.04, CouponRate: 0.04})
	mktEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mktEnt, comps, CompMarket, MarketComponent{Currency: "usd", Price: 10_000})

	veh1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(veh1, comps, CompItem, ItemComponent{DefID: "basic_car", Currency: "usd", PurchasePrice: 300_000, Liquidity: 0.8})
	veh2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(veh2, comps, CompItem, ItemComponent{DefID: "basic_car", Currency: "usd", PurchasePrice: 400_000, Liquidity: 0.8})
	autoC := ws.Contracts.Add(kernel.Contract{Payer: actor.ID, Payee: hhPool.ID, Kind: "auto_loan", Resource: "usd", Amount: 20_000, ArrearsAmount: 10_000, Direction: kernel.DirectionOutflow, Active: true})
	autoLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(autoLoan, comps, CompLoan, LoanComponent{LoanKind: LoanKindAuto, Currency: "usd", RemainingPrincipal: 100_000, CollateralEntityID: veh2.ID, ContractID: autoC.ID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: autoLoan.ID, Kind: kernel.RelOwes})

	// Property with missed mortgage streak + co-owner + occupied business -> liquidated!
	mortC := ws.Contracts.Add(kernel.Contract{Payer: actor.ID, Payee: hhPool.ID, Kind: "mortgage", Resource: "usd", Amount: 50_000, ArrearsAmount: 100_000, MissedStreak: 2, Direction: kernel.DirectionOutflow, Active: true})
	mortLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(mortLoan, comps, CompLoan, LoanComponent{LoanKind: LoanKindMortgage, Currency: "usd", RemainingPrincipal: 400_000, ContractID: mortC.ID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mortLoan.ID, Kind: kernel.RelOwes})
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = ws.Ledger.Mint(0, biz.ID, "usd", 200_000, "biz")
	_ = kernel.SetComponent(biz, comps, CompFirm, FirmComponent{Currency: "usd", PlayerOwned: true, TrailingEBITDA: []kernel.Amount{100_000}, PremisesPropertyID: prop.ID})
	_ = kernel.SetComponent(prop, comps, CompProperty, PropertyComponent{
		Currency: "usd", CurrentValue: 1_000_000, IsPrimary: true, LoanEntityID: mortLoan.ID,
		CoOwnerID: coOwner.ID, CoOwnerShareBps: 2000, OccupiedByBusinessID: biz.ID,
	})

	// Family Office with external LP NAV & OpEx contract.
	foOpEx := ws.Contracts.Add(kernel.Contract{Payer: actor.ID, Payee: hhPool.ID, Kind: "fo_opex", Resource: "usd", Amount: 10_000, Direction: kernel.DirectionOutflow, Active: true})
	foEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true})
	_ = ws.Ledger.Mint(0, foEnt.ID, "usd", 500_000, "fo")
	_ = kernel.SetComponent(foEnt, comps, CompFamilyOffice, FamilyOfficeComponent{
		OwnerID: actor.ID, Currency: "usd", GPCapital: 300_000, ExternalLPNAV: 200_000, OpExContractID: foOpEx.ID,
	})

	// Credit line + SBLOC + rent arrears + unsecured contract.
	clLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(clLoan, comps, CompLoan, LoanComponent{LoanKind: LoanKindCreditLine, Currency: "usd", RemainingPrincipal: 8_000_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: clLoan.ID, Kind: kernel.RelOwes})
	sblocLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(sblocLoan, comps, CompLoan, LoanComponent{LoanKind: LoanKindSBLOC, Currency: "usd", RemainingPrincipal: 9_000_000, LenderID: hhPool.ID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: sblocLoan.ID, Kind: kernel.RelOwes})
	ws.Contracts.Add(kernel.Contract{Payer: actor.ID, Payee: hhPool.ID, Kind: "rent", Resource: "usd", Amount: 80_000, ArrearsAmount: 200_000, MissedStreak: 3, Direction: kernel.DirectionOutflow, Active: true})
	ws.Contracts.Add(kernel.Contract{Payer: actor.ID, Payee: hhPool.ID, Kind: "sbloc", Resource: "usd", Amount: 40_000, ArrearsAmount: 80_000, Direction: kernel.DirectionOutflow, Active: true})
	ws.Contracts.Add(kernel.Contract{Payer: actor.ID, Payee: hhPool.ID, Kind: "credit_line", Resource: "usd", Amount: 50_000, ArrearsAmount: 100_000, Priority: kernel.PriorityUnsecuredDebt, Direction: kernel.DirectionOutflow, Active: true})
	ws.Contracts.RebuildIndexes()

	// Trust escrow within 24m clawback window, offshore balance, excess retirement, angel & LP stakes.
	trustEsc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, trustEsc.ID, "usd", 150_000, "trust")
	pc := PersonComponent{
		AgeYears:           40,
		ResidenceCountryID: cty.ID,
		ResidenceCityID:    city.ID,
		HousingMode:        HousingOwnedPrimary,
		FamilyOfficeID:     foEnt.ID,
		OffshoreBalanceUSD: 250_000,
		DebtDistressStreak: 4,
		TrustFunds:         []TrustFundAccount{{Kind: TrustKindChildTrust, Status: "locked", CreatedTick: 0, EscrowEntityID: trustEsc.ID, Currency: "usd"}},
		RetirementAccounts: []RetirementAccount{{CountryISO3: "USA", Currency: "usd", Balance: 160_000_000}},
		AngelInvestments:   []AngelInvestment{{Status: PrivateWealthStatusActive, InvestedLocal: 200_000, Currency: "usd"}},
		LPFundCommitments:  []LPFundCommitment{{Status: PrivateWealthStatusActive, CalledLocal: 200_000, CurrentNAVLocal: 200_000, Currency: "usd"}},
	}
	_ = kernel.SetComponent(actor, comps, CompPerson, pc)
	_ = kernel.SetComponent(actor, comps, CompCareer, CareerComponent{EmployerID: 88, MonthlySalary: 300_000, Currency: "usd"})

	for _, to := range []kernel.EntityID{savEnt.ID, cdEnt.ID, bondEnt.ID, veh1.ID, veh2.ID, prop.ID, biz.ID, foEnt.ID} {
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: to, Kind: kernel.RelOwns})
	}
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mktEnt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 10}})

	// Check ComputeInsolvencyMetrics before bankruptcy.
	metrics := ComputeInsolvencyMetrics(ws, comps, actor.ID, 400_000, "usd")
	if !metrics.CanFileVoluntary || metrics.TotalDebtPrincipalLocal <= 0 || metrics.TotalArrearsLocal <= 0 {
		t.Fatalf("unexpected insolvency metrics: %+v", metrics)
	}

	cat := v450PricingCatalog{items: map[string]kernel.ItemDef{
		"basic_car": {ID: "basic_car", Slot: "vehicle", BasePrice: 300_000},
	}}
	res, err := ExecuteDeepBankruptcy(ws, comps, cat, kernel.NewEventBus(), actor.ID, 0, true)
	if err != nil {
		t.Fatalf("ExecuteDeepBankruptcy failed: %v", err)
	}
	if res.EquitiesLiquidated != 1 || res.BondsLiquidated != 3 || res.PropertiesLiquidated != 1 ||
		res.BusinessesLiquidated != 2 || res.OffshoreSweptUSD != 250_000 || res.RetirementExcessSweptUSD <= 0 ||
		res.DischargedLocal <= 0 || !res.MovedToParents {
		t.Fatalf("unexpected ExecuteDeepBankruptcy result: %+v", res)
	}
	// Already bankrupt guard.
	if _, err := ExecuteDeepBankruptcy(ws, comps, cat, nil, actor.ID, capPool.ID, false); err == nil {
		t.Fatal("expected already-bankrupt error on second call")
	}
}

func TestV450PensionPoliciesHydrationReturnsAndBreakdown(t *testing.T) {
	t.Parallel()

	// All catalog enumerators & DefaultArchetypePolicy / PensionPolicyForISO fallbacks.
	if len(AllCuratedPensionISOs()) == 0 || len(AllMappedPensionISOs()) < len(AllCuratedPensionISOs()) || len(AllWrapperKeys()) == 0 {
		t.Fatal("pension catalog enumerators empty")
	}
	for _, tc := range []struct {
		iso  string
		gdp  float64
		want string
	}{
		{"USA", 75_000, WrapperVoluntaryTaxDeferred},
		{"PER", 25_000, WrapperMandatoryProvident},
		{"ETH", 1_000, WrapperInformalFamilySupport},
		{"ZZ1", 30_000, WrapperVoluntaryTaxDeferred},
		{"ZZ2", 2_000, WrapperInformalFamilySupport},
		{"ZZ3", 10_000, WrapperPAYGStateOnly},
	} {
		pol := PensionPolicyForISO(tc.iso, tc.gdp)
		if pol.WrapperArch != tc.want {
			t.Fatalf("PensionPolicyForISO(%s,%.0f) arch=%q want %q", tc.iso, tc.gdp, pol.WrapperArch, tc.want)
		}
	}

	// HydrateCountryPension & HydrateSimLODPension & EffectiveCountryPensionPolicy.
	HydrateCountryPension(nil)
	HydrateSimLODPension(nil)
	cc := CountryComponent{ISO3: "DEU", GDPPerCapitaUSD: 55_000}
	HydrateCountryPension(&cc)
	if !HasHydratedPension(cc) || cc.StatRetireAge != 67 {
		t.Fatalf("HydrateCountryPension failed: %+v", cc)
	}
	HydrateCountryPension(&cc) // idempotent
	lc := SimLODCountry{ISO3: "SGP", GDPPerCapitaUSD: 75_000}
	HydrateSimLODPension(&lc)
	if lc.StatRetireAge != 65 || lc.WrapperArch != WrapperMandatoryProvident {
		t.Fatalf("HydrateSimLODPension failed: %+v", lc)
	}
	HydrateSimLODPension(&lc) // idempotent
	effPol := EffectiveCountryPensionPolicy(cc)
	if effPol.StatRetireAge != 67 || effPol.WrapperKey != "modern.ret.deu_riester" {
		t.Fatalf("EffectiveCountryPensionPolicy failed: %+v", effPol)
	}

	// PensionActuarialMultiplier bounds: early floor 0.70, normal 1.0, delayed cap 1.24, zero stat age.
	if PensionActuarialMultiplier(65, 0) != 1.0 || PensionActuarialMultiplier(0, 67) != 1.0 {
		t.Fatal("actuarial zero guards failed")
	}
	if PensionActuarialMultiplier(55, 67) != 0.70 {
		t.Fatalf("early floor = %f, want 0.70", PensionActuarialMultiplier(55, 67))
	}
	if PensionActuarialMultiplier(75, 65) <= 1.20 || PensionActuarialMultiplier(75, 60) != 1.24 {
		t.Fatalf("delayed cap mismatch: 65->%f 60->%f", PensionActuarialMultiplier(75, 65), PensionActuarialMultiplier(75, 60))
	}

	// WorldState setup for FindCapitalMarketsPoolID, AnnualWrapperCapLocalWithCPI, ComputeRetirementMonthlyReturnRate, CountryCityScaledMedianWage, EstimateMonthlyStatePensionBreakdown.
	if FindCapitalMarketsPoolID(nil) != 0 {
		t.Fatal("nil ws FindCapitalMarketsPoolID must be 0")
	}
	comps := kernel.NewComponentRegistry()
	_ = RegisterAll(comps)
	ws := kernel.NewWorldState(4507, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "E", BaseFX: 0.90},
		{ID: "sgd", Symbol: "S$", BaseFX: 1.35},
	}, 1, 2, 3)
	ws.RedenomFactor = map[kernel.ResourceID]float64{"usd": 1.0, "eur": 1.0}

	pFallback := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "other_pool", Alive: true})
	if FindCapitalMarketsPoolID(ws) != pFallback.ID {
		t.Fatal("fallback pool lookup failed")
	}
	pCap := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	if FindCapitalMarketsPoolID(ws) != pCap.ID {
		t.Fatal("canonical capital_markets pool lookup failed")
	}

	deTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	sgTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	deEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:policy_rate": 0.035, "modern:stat:inflation": 0.025,
	}})
	sgEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(deEnt, comps, CompCountry, CountryComponent{
		ISO3: "DEU", Currency: "eur", GDPPerCapitaUSD: 55_000, CPIIndex: 1.05, TargetInflation: 0.02,
		TreasuryID: deTr.ID, WelfareTier: WelfareStrongNordicEU,
	})
	_ = kernel.SetComponent(sgEnt, comps, CompCountry, CountryComponent{
		ISO3: "SGP", Currency: "sgd", GDPPerCapitaUSD: 75_000, CPIIndex: 1.02, TargetInflation: 0.02,
		TreasuryID: sgTr.ID,
	})
	berlin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(berlin, comps, CompCity, CityComponent{CountryID: deEnt.ID, MedianFormalWage: 400_000})

	// AnnualWrapperCapLocal for USD and EUR + zero cap.
	if AnnualWrapperCapLocal(ws, CountryComponent{Currency: "usd", CPIIndex: 1.1}, PensionPolicyForISO("USA", 75_000)) <= 0 ||
		AnnualWrapperCapLocalWithCPI(ws, CountryComponent{Currency: "eur", CPIIndex: 1.1}, PensionPolicyForISO("DEU", 55_000), 1.05) <= 0 ||
		AnnualWrapperCapLocal(ws, CountryComponent{Currency: "usd"}, PensionPolicy{}) != 0 {
		t.Fatal("AnnualWrapperCapLocal mismatch")
	}

	// ComputeRetirementMonthlyReturnRate for DEU (policy+inflation) and SGP (TargetInflation + provident floor).
	rDE := ComputeRetirementMonthlyReturnRate(ws, comps, RetirementAccount{CountryISO3: "DEU", TaxTreatment: RetirementTaxEET})
	rSG := ComputeRetirementMonthlyReturnRate(ws, comps, RetirementAccount{CountryISO3: "SGP", TaxTreatment: RetirementTaxTEE, EarlyPenaltyRate: 0.15})
	if rDE <= 0 || rSG < 0.0025 {
		t.Fatalf("unexpected retirement return rates: DE=%f SG=%f", rDE, rSG)
	}

	// CountryCityScaledMedianWage: city hit (DEU) vs GDP fallback (SGP) vs zero fallback.
	if CountryCityScaledMedianWage(ws, comps, deEnt.ID, CountryComponent{Currency: "eur", CPIIndex: 1.0}) <= 0 ||
		CountryCityScaledMedianWage(ws, comps, sgEnt.ID, CountryComponent{Currency: "sgd", GDPPerCapitaUSD: 75_000}) <= 0 ||
		CountryCityScaledMedianWage(nil, nil, 0, CountryComponent{}) != 0 {
		t.Fatal("CountryCityScaledMedianWage mismatch")
	}

	// EstimateMonthlyStatePensionBreakdown: totalized PAYG (FRA unpromoted + DEU), social floor when unvested in DEU, provident annuity in SGP.
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	pc := PersonComponent{
		AgeYears:           67,
		ResidenceCountryID: deEnt.ID,
		CitizenshipISO3s:   []string{"DEU"},
		PensionContribMonthsByISO: map[string]int{
			"FRA": 120, // unpromoted country fallback + totalization
			"DEU": 24,  // unvested alone (5y=60m), vested via totalization (144m >= 60m)!
			"SGP": 120, // mandatory provident -> skipped from PAYG, paid via annuity below
		},
		PensionAvgRealWageByISO: map[string]kernel.Amount{"FRA": 350_000},
		RetirementAccounts: []RetirementAccount{
			{CountryISO3: "SGP", Currency: "sgd", Balance: 20_000_000, UnlockAge: 55},
		},
	}
	entries, _, provAnn, totalRes := EstimateMonthlyStatePensionBreakdown(ws, comps, actor.ID, pc, 67)
	if len(entries) != 3 || provAnn <= 0 || totalRes <= provAnn {
		t.Fatalf("pension breakdown mismatch: entries=%d prov=%d total=%d", len(entries), provAnn, totalRes)
	}

	// Unvested social floor path (0 contrib months in DEU, low liquid wealth).
	pcFloor := PersonComponent{AgeYears: 68, ResidenceCountryID: deEnt.ID, CitizenshipISO3s: []string{"DEU"}}
	_, floorLocal, _, totalFloor := EstimateMonthlyStatePensionBreakdown(ws, comps, actor.ID, pcFloor, 0)
	if floorLocal <= 0 || totalFloor != floorLocal {
		t.Fatalf("expected positive social old-age floor, got floor=%d total=%d", floorLocal, totalFloor)
	}
}
