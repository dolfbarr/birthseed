package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func setupV0205DomainFixture(t *testing.T) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(10205, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.90},
	}, 1, 2, 3)

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:usa", Alive: true})
	treas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, DefID: "modern:treasury:usa", Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:household:usa", Alive: true})
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	_ = capPool
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000_00, "test_seed")
	_ = ws.Ledger.Mint(0, treas.ID, "usd", 500_000_000_00, "test_seed")

	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", IncomeTaxRate: 0.28, CapGainsTaxRate: 0.20,
		TreasuryID: treas.ID, HouseholdPoolID: hh.ID,
	})
	cty.BaseStats["modern:stat:policy_rate"] = 0.04
	cty.BaseStats["modern:stat:inflation"] = 0.02
	cty.BaseStats["modern:stat:stability"] = 80

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:player", Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: cty.ID, TaxResidencyCountryID: cty.ID,
	})
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 50_000_000, "test_actor_cash")
	return ws, reg, actor.ID, cty.ID
}

func TestV0205PermanentEarnedTraitsAndCharityLegacyDistribution(t *testing.T) {
	t.Parallel()
	for _, tr := range []string{modern.EarnedPhilanthropist, modern.EarnedResilient, modern.EarnedResilientSurvivor, "global_operator"} {
		if !modern.IsPermanentEarnedTrait(tr) {
			t.Fatalf("expected permanent earned trait %q", tr)
		}
	}
	if modern.IsPermanentEarnedTrait(modern.EarnedInvestor) {
		t.Fatal("EarnedInvestor should not be treated as immutable milestone trait")
	}

	if got := modern.NormalizeWillPreset("charity_legacy"); got != modern.WillPresetCharityLegacy {
		t.Fatalf("NormalizeWillPreset(charity_legacy) = %q", got)
	}
	if got := modern.ProbateRateBps(modern.WillPresetCharityLegacy); got != 200 {
		t.Fatalf("ProbateRateBps(charity_legacy) = %d, want 200", got)
	}

	charityPool := kernel.EntityID(99)
	spouse := kernel.EntityID(10)
	child1 := kernel.EntityID(11)
	child2 := kernel.EntityID(12)

	// 1. Common Law (no spouse/children): 50% charity + 50% fallback (sorted by RecipientID ASC).
	shNoFam := modern.ComputeEstateDistribution(modern.EstateDistInput{
		NetDistributable: 100_000,
		ISO3:             "USA",
		Tradition:        modern.HeirshipCommonLawFree,
		Will:             modern.WillConfig{Preset: modern.WillPresetCharityLegacy, CharityShareBps: 5000},
		FallbackHeirID:   20,
		CharityPoolID:    charityPool,
	})
	if len(shNoFam) != 2 || shNoFam[0].RecipientID != 20 || shNoFam[0].Amount != 50_000 || shNoFam[1].Role != "charity" || shNoFam[1].Amount != 50_000 {
		t.Fatalf("unexpected no-family charity legacy split: %+v", shNoFam)
	}

	// 2. Napoleonic Civil Law (FRA, 2 children => 67% forced reserve, 33% free pool; 50% charity of free pool).
	shCivil := modern.ComputeEstateDistribution(modern.EstateDistInput{
		NetDistributable: 100_000,
		ISO3:             "FRA",
		Tradition:        modern.HeirshipCivilLawForced,
		Will:             modern.WillConfig{Preset: modern.WillPresetCharityLegacy, CharityShareBps: 5000},
		SpouseID:         spouse,
		Children:         []modern.EstateChildInfo{{ID: child1}, {ID: child2}},
		FallbackHeirID:   spouse,
		CharityPoolID:    charityPool,
	})
	var sum, charityAmt kernel.Amount
	for _, sh := range shCivil {
		sum += sh.Amount
		if sh.Role == "charity" {
			charityAmt += sh.Amount
		}
	}
	if sum != 100_000 {
		t.Fatalf("charity legacy conservation broken: sum=%d", sum)
	}
	if charityAmt != 16_500 {
		t.Fatalf("expected 50%% of 33%% free pool (16,500) after 67%% French forced reserve, got %d", charityAmt)
	}

	// 3. CIS Dependent Reserve + 4. Islamic Faraid.
	shCIS := modern.ComputeEstateDistribution(modern.EstateDistInput{
		NetDistributable: 120_000,
		ISO3:             "RUS",
		Tradition:        modern.HeirshipCISDependentReserve,
		Will:             modern.WillConfig{Preset: modern.WillPresetCharityLegacy, CharityShareBps: 10_000},
		SpouseID:         spouse,
		Children:         []modern.EstateChildInfo{{ID: child1, IsMinor: true}, {ID: child2}},
		CharityPoolID:    charityPool,
	})
	sum = 0
	for _, sh := range shCIS {
		sum += sh.Amount
	}
	if sum != 120_000 {
		t.Fatalf("CIS charity legacy sum = %d, want 120000", sum)
	}
	shIslamic := modern.ComputeEstateDistribution(modern.EstateDistInput{
		NetDistributable: 100_000,
		ISO3:             "SAU",
		Tradition:        modern.HeirshipIslamicFaraid,
		Will:             modern.WillConfig{Preset: modern.WillPresetCharityLegacy, CharityShareBps: 10_000},
		SpouseID:         spouse,
		Children:         []modern.EstateChildInfo{{ID: child1}},
		CharityPoolID:    charityPool,
	})
	charityAmt = 0
	for _, sh := range shIslamic {
		if sh.Role == "charity" {
			charityAmt += sh.Amount
		}
	}
	if charityAmt != 33_000 {
		t.Fatalf("Islamic Wasiyyah charity cap should equal 33%% (33,000), got %d", charityAmt)
	}
}

func TestV0205SBLOCCollateralExcludesLockedIPOsAndComputesRebate(t *testing.T) {
	t.Parallel()
	ws, reg, actorID, ctyID := setupV0205DomainFixture(t)

	// 1. Unlocked equity: 10 shares @ $500 = $5,000.
	eq := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(eq, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: ctyID, SectorID: "tech", Currency: "usd", Price: 50_000,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: eq.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 10_000}})

	// 2. Founder-locked IPO shares: 100 shares @ $1,000 = $100,000 -> MUST be excluded!
	ipo := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(ipo, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: ctyID, SectorID: "tech", Currency: "usd", Price: 100_000,
		IsCompanyListing: true, FounderID: actorID, FounderLockupUntil: 24,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: ipo.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 100_000}})

	// 3. Sovereign bond: $10,000 principal (non-moratorium) + $20,000 moratorium bond (excluded).
	b1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(b1, reg, modern.CompBond, modern.BondHoldingComponent{
		CountryID: ctyID, Currency: "usd", Principal: 1_000_000, TenorMonths: 120, CouponRate: 0.04, IssuedTick: 0, MaturityTick: 120,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: b1.ID, Kind: kernel.RelOwns})

	bMor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bMor, reg, modern.CompBond, modern.BondHoldingComponent{
		CountryID: ctyID, Currency: "usd", Principal: 2_000_000, MoratoriumUntilTick: 12,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: bMor.ID, Kind: kernel.RelOwns})

	collat, eqIDs, bondIDs := modern.ComputeEligibleSBLOCCollateral(ws, reg, actorID, "usd")
	if len(eqIDs) != 1 || eqIDs[0] != eq.ID {
		t.Fatalf("expected only unlocked equity %d eligible, got %v", eq.ID, eqIDs)
	}
	if len(bondIDs) != 1 || bondIDs[0] != b1.ID {
		t.Fatalf("expected only non-moratorium bond %d eligible, got %v", b1.ID, bondIDs)
	}
	if collat < 1_400_000 || collat > 1_600_000 {
		t.Fatalf("expected ~$15,000 collateral (locked IPO & moratorium bond excluded), got %d", collat)
	}
	if lim := modern.ComputeSBLOCMaxLimit(collat); lim != collat/2 {
		t.Fatalf("SBLOC max limit = %d, want 50%% (%d)", lim, collat/2)
	}

	rate, _ := modern.ComputeSBLOCAnnualRate(0.04, 0.01)
	if rate < 0.064 || rate > 0.066 {
		t.Fatalf("ComputeSBLOCAnnualRate = %.4f, want ~0.065", rate)
	}
	pmt := modern.ComputeSBLOCMonthlyPayment(1_200_000, 0.06)
	if pmt != 6_000 {
		t.Fatalf("expected $60/mo interest-only payment (6000), got %d", pmt)
	}

	// Charitable tax rebate cap: 50% of annual income ($100,000/yr income -> max $50,000 deductible).
	ded, reb := modern.ComputeCharitableTaxRebate(8_000_000, 3_000_000, 10_000_000, 0.30)
	if ded != 2_000_000 || reb != 600_000 {
		t.Fatalf("unexpected charitable tax rebate cap: ded=%d reb=%d (want 2_000_000, 600_000)", ded, reb)
	}
	// $0 annual income -> $0 tax rebate (prevents Treasury cash farming).
	if d0, r0 := modern.ComputeCharitableTaxRebate(1_000_000, 0, 0, 0.30); d0 != 0 || r0 != 0 {
		t.Fatalf("zero-income actor must receive $0 rebate, got d=%d r=%d", d0, r0)
	}
}

func TestV0205FoundationNetWorthExclusionAndAngelLPDeterminism(t *testing.T) {
	t.Parallel()
	ws, reg, actorID, _ := setupV0205DomainFixture(t)
	ent := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](ent, reg, modern.CompPerson)

	baseNW := modern.EstimateNetWorthUSD(ws, reg, actorID)

	escrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Transfer(0, actorID, escrow.ID, "usd", 10_000_000, "foundation:endow", false)
	pc.Foundation = &modern.PrivateFoundationAccount{
		ID: "f1", EscrowEntityID: escrow.ID, Focus: modern.NormalizeFoundationFocus("climate"),
		Currency: "usd", InitialCorpus: 10_000_000, EstablishedTick: 0,
	}
	_ = kernel.SetComponent(ent, reg, modern.CompPerson, pc)

	// Foundation corpus is excluded from personal Net Worth, exposed via ComputeFoundationCorpusUSD.
	afterFoundationNW := modern.EstimateNetWorthUSD(ws, reg, actorID)
	if afterFoundationNW != baseNW-10_000_000 {
		t.Fatalf("Foundation escrow must be excluded from personal NetWorthUSD: before=%d after=%d", baseNW, afterFoundationNW)
	}
	if corpus := modern.ComputeFoundationCorpusUSD(ws, pc); corpus != 10_000_000 {
		t.Fatalf("ComputeFoundationCorpusUSD = %d, want 10_000_000", corpus)
	}

	// Angel + LP offers and J-curve determinism.
	offers1 := modern.GenerateDeterministicAngelOffers(ws, reg, actorID, 12)
	offers2 := modern.GenerateDeterministicAngelOffers(ws, reg, actorID, 12)
	if len(offers1) != 3 || offers1[0].DealNameEN != offers2[0].DealNameEN {
		t.Fatalf("Angel offers not deterministic: %+v vs %+v", offers1, offers2)
	}
	lp1 := modern.GenerateDeterministicLPOffers(ws, reg, actorID, 12)
	if len(lp1) != 2 {
		t.Fatalf("expected 2 LP offers, got %d", len(lp1))
	}

	rngA := kernel.SplitRNG(ws.Seed, "angel_test", 1, 1)
	rngB := kernel.SplitRNG(ws.Seed, "angel_test", 1, 1)
	stA, mA := modern.RollAngelExitMultiple(rngA, 0.25, 0.30)
	stB, mB := modern.RollAngelExitMultiple(rngB, 0.25, 0.30)
	if stA != stB || mA != mB {
		t.Fatalf("RollAngelExitMultiple non-deterministic: %s/%v vs %s/%v", stA, mA, stB, mB)
	}

	nav, dist := modern.ComputeLPAnnualNAVAndDPI(kernel.SplitRNG(ws.Seed, "lp_nav", 1, 60), modern.LPStrategyVCGrowth, 0.20, 60, 84, 10_000_000, 0, 0)
	if nav <= 0 || dist <= 0 {
		t.Fatalf("expected positive mature NAV (%d) and year-5 DPI distribution (%d)", nav, dist)
	}

	// Active Angel/LP count toward personal NetWorthUSD.
	pc.AngelInvestments = []modern.AngelInvestment{{
		ID: "a1", SectorID: "tech", Currency: "usd", InvestedLocal: 2_500_000, Status: modern.PrivateWealthStatusActive,
	}}
	pc.LPFundCommitments = []modern.LPFundCommitment{{
		ID: "l1", Strategy: modern.LPStrategyVCGrowth, Currency: "usd", CalledLocal: 5_000_000, CurrentNAVLocal: 6_000_000, Status: modern.PrivateWealthStatusActive,
	}}
	_ = kernel.SetComponent(ent, reg, modern.CompPerson, pc)
	nwWithPriv := modern.EstimateNetWorthUSD(ws, reg, actorID)
	if nwWithPriv != afterFoundationNW+8_500_000 {
		t.Fatalf("expected NetWorthUSD to include Angel+LP NAV (+8_500_000), got %d (base %d)", nwWithPriv, afterFoundationNW)
	}
}

func TestV0205CharityTaxRatesSBLOCLTVIncomeAndBankruptcyPayoff(t *testing.T) {
	t.Parallel()
	ws, reg, actorID, ctyID := setupV0205DomainFixture(t)
	ent := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](ent, reg, modern.CompPerson)
	pc.Foundation = &modern.PrivateFoundationAccount{
		Focus: modern.NormalizeFoundationFocus("health"),
	}
	_ = kernel.SetComponent(ent, reg, modern.CompPerson, pc)

	rate, trID := modern.ComputeEffectiveTaxRateForCharity(ws, reg, pc)
	if rate <= 0 || trID == 0 {
		t.Fatalf("expected positive tax rate & treasury ID, got rate=%v trID=%d", rate, trID)
	}
	// Career salary boosts EstimateAnnualTaxableIncomeLocal.
	_ = kernel.SetComponent(ent, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: 1, Currency: "usd", MonthlySalary: 1_000_000,
	})
	if ann := modern.EstimateAnnualTaxableIncomeLocal(ws, reg, actorID, "usd"); ann != 12_000_000 {
		t.Fatalf("EstimateAnnualTaxableIncomeLocal = %d, want 12_000_000", ann)
	}
	if yr := modern.FoundationEndowmentYieldRate(0.05); yr < modern.FoundationYieldFloor || yr > modern.FoundationYieldCap {
		t.Fatalf("FoundationEndowmentYieldRate out of [0.04, 0.055]: %v", yr)
	}
	if b := modern.ComputeEstateCharityShareBps(modern.WillConfig{}); b != 5_000 {
		t.Fatalf("default CharityShareBps = %d, want 5000", b)
	}
	if b := modern.ComputeEstateCharityShareBps(modern.WillConfig{CharityShareBps: 100}); b != 2_500 {
		t.Fatalf("clamped min CharityShareBps = %d, want 2500", b)
	}
	if ltv := modern.ComputeSBLOCLTV(700_000, 1_000_000); ltv != 0.70 {
		t.Fatalf("ComputeSBLOCLTV = %v, want 0.70", ltv)
	}
	aCnt, lpCnt := modern.SortedActiveAngelAndLPCounts(modern.PersonComponent{
		AngelInvestments:  []modern.AngelInvestment{{Status: modern.PrivateWealthStatusActive}},
		LPFundCommitments: []modern.LPFundCommitment{{Status: modern.PrivateWealthStatusActive}},
	})
	if aCnt != 1 || lpCnt != 1 {
		t.Fatalf("SortedActiveAngelAndLPCounts = %d, %d", aCnt, lpCnt)
	}
	// Early LP J-curve NAV test.
	eNAV, eDist := modern.ComputeLPAnnualNAVAndDPI(kernel.SplitRNG(ws.Seed, "lp_e", 1, 12), modern.LPStrategyPEBuyout, 0.10, 12, 84, 10_000_000, 0, 1_500)
	if eNAV <= 0 || eDist != 0 {
		t.Fatalf("year-1 LP should have positive NAV and 0 interim dist: nav=%d dist=%d", eNAV, eDist)
	}
	// Investor contact edge test.
	invEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: invEnt.ID, Kind: kernel.RelInvestor, Strength: 80,
		Tags: []string{"tier:vc"}, Meta: map[string]float64{modern.MetaInfluence: 0.85},
	})
	edgeBonus, hasA, hasVC, cnt := modern.ComputeInvestorEdge(ws, actorID)
	if !hasA || !hasVC || cnt != 1 || edgeBonus <= 0 {
		t.Fatalf("unexpected InvestorEdge: bonus=%v angel=%v vc=%v cnt=%d", edgeBonus, hasA, hasVC, cnt)
	}

	// SBLOC bankruptcy settlement: add equity + active SBLOC, execute personal bankruptcy, verify SBLOC closed.
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: ctyID, MedianFormalWage: 500_000})
	pc.ResidenceCityID = city.ID
	_ = kernel.SetComponent(ent, reg, modern.CompPerson, pc)

	eq := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(eq, reg, modern.CompMarket, modern.MarketComponent{CountryID: ctyID, Currency: "usd", Price: 100_000})
	ws.Graph.Add(kernel.Relation{From: actorID, To: eq.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 100_000}})

	loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	lenderID := trID
	con := ws.Contracts.Add(kernel.Contract{
		Kind: "sbloc", Payer: actorID, Payee: lenderID, Resource: "usd",
		Amount: 20_000, Priority: kernel.PrioritySecuredDebt, Active: true,
	})
	_ = kernel.SetComponent(loanEnt, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindSBLOC, RateType: modern.RateTypeVariable,
		CountryID: ctyID, Currency: "usd", LenderID: lenderID, ContractID: con.ID,
		OriginalPrincipal: 4_000_000, RemainingPrincipal: 4_000_000, CreditLimit: 5_000_000, AnnualRate: 0.06,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: loanEnt.ID, Kind: kernel.RelOwes})

	insol := modern.ComputeInsolvencyMetrics(ws, reg, actorID, 500_000, "usd")
	if insol.MonthlyDebtServiceLocal != 20_000 {
		t.Fatalf("expected SBLOC monthly debt service 20000 in ComputeInsolvencyMetrics, got %d", insol.MonthlyDebtServiceLocal)
	}
	res, bErr := modern.ExecuteDeepBankruptcy(ws, reg, nil, kernel.NewEventBus(), actorID, 0, true)
	if bErr != nil || res.EquitiesLiquidated == 0 || loanEnt.Alive {
		t.Fatalf("expected equity liquidation & SBLOC closure on bankruptcy: err=%v res=%+v loanAlive=%v", bErr, res, loanEnt.Alive)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation after SBLOC bankruptcy: %v", err)
	}
}
