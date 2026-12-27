package modern

import (
	"math"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450WorldHelpersFullCoverage(t *testing.T) {
	t.Parallel()

	// SetFallbackFXRates & FallbackFXPerUSD.
	SetFallbackFXRates(nil)
	SetFallbackFXRates(map[kernel.ResourceID]float64{"zzz": 42.5, "bad": math.NaN()})
	if got := FallbackFXPerUSD(" ZZZ "); got != 42.5 {
		t.Fatalf("FallbackFXPerUSD(ZZZ) = %f, want 42.5", got)
	}
	if got := FallbackFXPerUSD(""); got != 0 {
		t.Fatalf("FallbackFXPerUSD empty = %f, want 0", got)
	}

	// ComputeLiquidUSD: nil, empty, single currency (positive, negative, zero fx), multi-currency sorted.
	if ComputeLiquidUSD(nil, 1) != 0 {
		t.Fatal("nil ws ComputeLiquidUSD must be 0")
	}
	comps := kernel.NewComponentRegistry()
	if err := RegisterAll(comps); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(4503, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "E", BaseFX: 0.80},
		{ID: "jpy", Symbol: "Y", BaseFX: 150.0},
	}, 1, 2, 3)

	a := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	if ComputeLiquidUSD(ws, a.ID) != 0 {
		t.Fatal("empty account ComputeLiquidUSD must be 0")
	}
	_ = ws.Ledger.Mint(0, a.ID, "eur", 80_000, "init") // $1000 USD
	if got := ComputeLiquidUSD(ws, a.ID); got != 100_000 {
		t.Fatalf("single-ccy ComputeLiquidUSD = %d, want 100000", got)
	}
	_ = ws.Ledger.Mint(0, a.ID, "jpy", 15_000_000, "init") // $1000 USD
	if got := ComputeLiquidUSD(ws, a.ID); got != 200_000 {
		t.Fatalf("multi-ccy ComputeLiquidUSD = %d, want 200000", got)
	}
	// Negative overdraft in single account.
	b := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Ledger.Accounts[b.ID] = map[kernel.ResourceID]kernel.Amount{"usd": -50_000}
	if ComputeLiquidUSD(ws, b.ID) != 0 {
		t.Fatal("overdraft ComputeLiquidUSD must be 0")
	}

	// EstimateTotalDebtReserve & ComputeLockedTrustFundsUSD & ResolveCountryByISO & HasLivingLocalParent.
	if EstimateTotalDebtReserve(ws, nil, b.ID) != 0 || EstimateTotalDebtReserve(ws, comps, b.ID) != 50_000 {
		t.Fatalf("EstimateTotalDebtReserve mismatch: %d", EstimateTotalDebtReserve(ws, comps, b.ID))
	}
	if ComputeLockedTrustFundsUSD(nil, nil, 0) != 0 || ComputeLockedTrustFundsUSD(ws, comps, 9999) != 0 {
		t.Fatal("ComputeLockedTrustFundsUSD nil/missing guards failed")
	}
	escrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, escrow.ID, "eur", 80_000, "trust")
	_ = kernel.SetComponent(a, comps, CompPerson, PersonComponent{
		TrustFunds: []TrustFundAccount{
			{Status: TrustStatusLocked, EscrowEntityID: escrow.ID, Currency: "eur"},
			{Status: TrustStatusStipulationPending, EscrowEntityID: 0, Currency: "usd"},
		},
	})
	if locked := ComputeLockedTrustFundsUSD(ws, comps, a.ID); locked != 100_000 {
		t.Fatalf("ComputeLockedTrustFundsUSD = %d, want 100000", locked)
	}

	if _, _, ok := ResolveCountryByISO(nil, nil, "USA"); ok {
		t.Fatal("nil ResolveCountryByISO must be false")
	}
	if _, _, ok := ResolveCountryByISO(ws, comps, " "); ok {
		t.Fatal("blank ResolveCountryByISO must be false")
	}

	// WithholdIncomeTaxWithReason & WithholdCapitalDividendTax: expat flat tax, territorial exemption, zero_pit, US CBT residual, church tax.
	usTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	sgTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	deTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	churchPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	usEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	sgEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	deEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(usEnt, comps, CompCountry, CountryComponent{
		ISO3: "USA", Currency: "usd", TreasuryID: usTr.ID, IncomeTaxRate: 0.25, CapGainsTaxRate: 0.20,
	})
	_ = kernel.SetComponent(sgEnt, comps, CompCountry, CountryComponent{
		ISO3: "SGP", Currency: "usd", TreasuryID: sgTr.ID, IncomeTaxRate: 0.10, CapGainsTaxRate: 0.0, TaxRegime: "territorial",
	})
	_ = kernel.SetComponent(deEnt, comps, CompCountry, CountryComponent{
		ISO3: "DEU", Currency: "eur", TreasuryID: deTr.ID, HouseholdPoolID: churchPool.ID, IncomeTaxRate: 0.30, CapGainsTaxRate: 0.25,
	})
	if id, _, ok := ResolveCountryByISO(ws, comps, "USA"); !ok || id != usEnt.ID {
		t.Fatal("ResolveCountryByISO failed for USA")
	}

	taxpayer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = ws.Ledger.Mint(0, taxpayer.ID, "usd", 1_000_000, "init")
	_ = ws.Ledger.Mint(0, taxpayer.ID, "eur", 1_000_000, "init")
	pcUSinSG := PersonComponent{
		CitizenshipCountryID:  usEnt.ID,
		CitizenshipISO3s:      []string{"USA"},
		TaxResidencyCountryID: sgEnt.ID,
	}
	// US citizen in territorial SGP receiving foreign dividend -> 0% SGP + 20% US CBT residual.
	netDiv := WithholdCapitalDividendTax(ws, comps, taxpayer.ID, pcUSinSG, "usd", 100_000, deEnt.ID)
	if netDiv != 80_000 || ws.Ledger.Balance(usTr.ID, "usd") != 20_000 {
		t.Fatalf("US CBT dividend residual failed: net=%d usTr=%d", netDiv, ws.Ledger.Balance(usTr.ID, "usd"))
	}
	// Expat flat tax cap on dividend.
	pcExpat := PersonComponent{
		TaxResidencyCountryID: deEnt.ID,
		ActiveVisas:           []VisaRecord{{CountryISO3: "DEU", Kind: VisaSkilledWork, ExpatTaxActiveUntil: 50, ExpatFlatTaxRate: 0.10}},
	}
	netExpDiv := WithholdCapitalDividendTax(ws, comps, taxpayer.ID, pcExpat, "eur", 100_000, deEnt.ID)
	if netExpDiv != 90_000 {
		t.Fatalf("expat flat cap dividend = %d, want 90000", netExpDiv)
	}
	// Zero gross / nil guards.
	if WithholdCapitalDividendTax(nil, comps, taxpayer.ID, pcExpat, "eur", 100, deEnt.ID) != 100 {
		t.Fatal("nil ws WithholdCapitalDividendTax should return gross")
	}
	if WithholdIncomeTaxWithReason(ws, comps, taxpayer.ID, pcUSinSG, "usd", 200_000, false, deEnt.ID, "") >= 200_000 {
		t.Fatal("expected income tax withholding on unearned income for US citizen abroad")
	}

	// ComputeFirmEquityValueWithMacro outlier winsorization (>=3 ticks, >12 ticks) + negative eq clamp.
	fcLong := FirmComponent{TrailingEBITDA: []kernel.Amount{
		100_000, 100_000, 100_000, 100_000, 100_000, 100_000,
		100_000, 100_000, 100_000, 100_000, 100_000, 100_000, 5_000_000,
	}}
	if ComputeFirmEquityValue(fcLong, 50_000) <= 0 {
		t.Fatal("firm equity should be positive")
	}
	if ComputeFirmEquityValue(FirmComponent{DebtPrincipal: 999_999_999}, 100) != 0 {
		t.Fatal("over-indebted firm equity must clamp to 0")
	}
}

func TestV450RelationshipsV122FullCoverage(t *testing.T) {
	t.Parallel()

	// RelationMode, SetRelationMode, NormalizeContraceptionStance.
	if RelationMode(nil) != RelModeMonogamous {
		t.Fatal("nil RelationMode must default to monogamous")
	}
	SetRelationMode(nil, RelModeOpen)
	rel := &kernel.Relation{}
	SetRelationMode(rel, "")
	if RelationMode(rel) != RelModeMonogamous {
		t.Fatal("empty mode must normalize to monogamous")
	}
	SetRelationMode(rel, RelModePolyPrimary)
	if RelationMode(rel) != RelModePolyPrimary {
		t.Fatalf("RelationMode = %q, want %q", RelationMode(rel), RelModePolyPrimary)
	}
	if NormalizeContraceptionStance(ContraceptionLARC) != ContraceptionLARC || NormalizeContraceptionStance("bad") != ContraceptionNone {
		t.Fatal("NormalizeContraceptionStance mismatch")
	}

	// Graph queries: HasActiveLegalMarriage, FindActiveAffairEdge, CountCommittedPartners, CountActiveFlings, invariants.
	ws := kernel.NewWorldState(4504, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	a := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	b := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	c := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	d := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})

	ws.Graph.Add(kernel.Relation{From: a.ID, To: b.ID, Kind: kernel.RelCivilPartner, Tags: []string{StageCivilUnion}})
	ws.Graph.Add(kernel.Relation{From: a.ID, To: c.ID, Kind: kernel.RelPartner, Tags: []string{StageExclusive, "rel_mode:affair_secret"}})
	ws.Graph.Add(kernel.Relation{From: a.ID, To: d.ID, Kind: kernel.RelFling})

	if ok, sid := HasActiveLegalMarriage(ws, a.ID); !ok || sid != b.ID {
		t.Fatalf("HasActiveLegalMarriage got (%v,%d)", ok, sid)
	}
	if !HasActiveAffairEdge(ws, a.ID) || FindActiveAffairEdge(nil, 0) != nil {
		t.Fatal("HasActiveAffairEdge failed")
	}
	if CountCommittedPartners(ws, a.ID) != 2 || CountActiveFlings(ws, a.ID) != 1 {
		t.Fatalf("counts: committed=%d flings=%d", CountCommittedPartners(ws, a.ID), CountActiveFlings(ws, a.ID))
	}
	if err := ValidateNoBigamyInvariant(ws, a.ID); err != nil {
		t.Fatalf("valid single marriage failed bigamy check: %v", err)
	}
	// Introduce duplicate legal marriage and duplicate edge between (a, b) to test error paths.
	ws.Graph.Add(kernel.Relation{From: a.ID, To: b.ID, Kind: kernel.RelSpouse, Tags: []string{StageMarried}})
	if err := ValidateNoBigamyInvariant(ws, a.ID); err == nil {
		t.Fatal("expected bigamy violation error")
	}
	if err := ValidateSingleRomanticEdgePerPair(ws, a.ID, b.ID); err == nil {
		t.Fatal("expected duplicate romantic edge error")
	}

	if SocialAcceptanceBandForISO("ZZZ") != 3 || !IsCommonLawRecognizedISO("SWE") || IsCommonLawRecognizedISO("USA") {
		t.Fatal("ISO acceptance / common-law helpers failed")
	}

	// CanConceive all rejection & success branches.
	fOK := PersonComponent{AgeYears: 28, BiologicalSex: BioSexFemale}
	mOK := PersonComponent{AgeYears: 30, BiologicalSex: BioSexMale}
	if ok, _ := CanConceive(fOK, mOK, true, true, 10); !ok {
		t.Fatal("fertile pair must be able to conceive")
	}
	for _, tc := range []struct {
		f, m       PersonComponent
		fa, ma     bool
		wantReason string
	}{
		{fOK, mOK, false, true, "not_alive"},
		{PersonComponent{AgeYears: 16, BiologicalSex: BioSexFemale}, mOK, true, true, "underage"},
		{mOK, mOK, true, true, "biological_sex"},
		{PersonComponent{AgeYears: 28, BiologicalSex: BioSexFemale, TransitionState: TransitionMedical}, mOK, true, true, "medical_transition"},
		{PersonComponent{AgeYears: 28, BiologicalSex: BioSexFemale, MenopauseOccurred: true}, mOK, true, true, "menopause"},
		{PersonComponent{AgeYears: 45, BiologicalSex: BioSexFemale, MenopauseAgeMonths: 500}, mOK, true, true, "menopause"},
		{PersonComponent{AgeYears: 50, BiologicalSex: BioSexFemale}, mOK, true, true, "age_limit"},
		{PersonComponent{AgeYears: 28, BiologicalSex: BioSexFemale, PregnancyMonthsLeft: 5}, mOK, true, true, "already_pregnant"},
		{PersonComponent{AgeYears: 28, BiologicalSex: BioSexFemale, PostpartumCooldownUntilTick: 20}, mOK, true, true, "postpartum_cooldown"},
	} {
		if ok, reason := CanConceive(tc.f, tc.m, tc.fa, tc.ma, 10); ok || reason != tc.wantReason {
			t.Fatalf("CanConceive got (%v,%q), want (false,%q)", ok, reason, tc.wantReason)
		}
	}

	// Conception probabilities across age bands, stances, adherence, health/stress.
	for _, age := range []int{17, 25, 32, 37, 42, 46, 50} {
		for _, st := range []string{ContraceptionNone, ContraceptionBarrierPill, ContraceptionLARC} {
			p1 := CasualEncounterConceptionProb(age, st, 40, 85)
			p2 := MonthlyUnplannedConceptionProbWithAdherence(age, st, 40, 85, 4)
			if age < 18 || age >= 49 {
				if p1 != 0 || p2 != 0 {
					t.Fatalf("out-of-range age %d must have 0 prob", age)
				}
			} else if p1 <= 0 || p2 <= 0 {
				t.Fatalf("fertile age %d stance %s must have >0 prob", age, st)
			}
		}
	}
	_ = MonthlyUnplannedConceptionProb(28, ContraceptionBarrierPill, 80, 30)

	if EffectiveEncounterContraception(ContraceptionNone, ContraceptionLARC, true) != ContraceptionLARC ||
		EffectiveEncounterContraception(ContraceptionBarrierPill, ContraceptionNone, true) != ContraceptionNone ||
		EffectiveEncounterContraception(ContraceptionBarrierPill, ContraceptionNone, false) != ContraceptionBarrierPill ||
		EffectiveEncounterContraception(ContraceptionNone, ContraceptionNone, false) != ContraceptionNone {
		t.Fatal("EffectiveEncounterContraception mismatch")
	}
	if SpontaneousTwinProb(28) != 0.014 || SpontaneousTwinProb(38) != 0.021 || SpontaneousTwinProb(45) != 0.012 {
		t.Fatal("SpontaneousTwinProb mismatch")
	}
	for _, ml := range []int{8, 5, 2, 0} {
		bwSingle, _ := PregnancyTrimesterLoad(ml, false)
		bwTwin, _ := PregnancyTrimesterLoad(ml, true)
		if ml > 0 && bwTwin <= bwSingle {
			t.Fatalf("twins BW (%d) must exceed singleton (%d) at monthsLeft=%d", bwTwin, bwSingle, ml)
		}
	}

	// Affair, Stay, Deny, Open/Poly consent, Post-pregnancy proposal odds.
	if ComputeStartAffairOdds(70, 0.05, []string{TraitRiskTaker, TraitCalculating, TraitLoyal, TraitEmpathetic, TraitCautious}, true, true).FinalOdds <= 0 {
		t.Fatal("ComputeStartAffairOdds invalid")
	}
	hSmall := ComputeMonthlyAffairDiscoveryHazard(
		[]string{TraitRiskTaker}, []string{TraitCurious}, []string{TraitHighStrung},
		100_000, true, 90, true, 50, LifestyleModest, true, 75, true, true, 0,
	)
	hBig := ComputeMonthlyAffairDiscoveryHazard(
		[]string{TraitCautious}, nil, nil,
		5_000_000, false, 70, false, 10, LifestyleLuxury, false, 20, false, false, 12,
	)
	_ = ComputeMonthlyAffairDiscoveryHazard(nil, nil, nil, 1_000_000, false, 30, false, 10, LifestyleComfortable, false, 20, false, false, 12)
	if hSmall <= hBig {
		t.Fatalf("high-risk affair hazard (%f) should exceed low-risk (%f)", hSmall, hBig)
	}
	if ComputeAffairStayOdds([]string{TraitLoyal}, true, 65, true).FinalOdds <= 0 ||
		ComputeAffairDenyOdds(14, []string{TraitCalculating}, true, 70).FinalOdds <= 0 ||
		ComputePostPregnancyProposalOdds(70, 60, 0.05, []string{TraitCautious, TraitAmbitious}, 2).FinalOdds <= 0 {
		t.Fatal("affair/post-pregnancy odds failed")
	}
	for band := 1; band <= 5; band++ {
		o := ComputeOpenPolyConsentOdds(RelModePolyPrimary, 75, 50, 0.05, []string{TraitCurious, TraitRiskTaker, TraitGregarious, TraitContent, TraitCautious, TraitLoyal}, OrientBi, band, true)
		if o.FinalOdds <= 0 || o.FinalOdds >= 1 {
			t.Fatalf("ComputeOpenPolyConsentOdds band %d invalid: %f", band, o.FinalOdds)
		}
	}
	_ = ComputeOpenPolyConsentOdds(RelModeOpen, 30, 10, 0, nil, OrientHetero, 5, false)
}

func TestV450WealthV0205FullCoverage(t *testing.T) {
	t.Parallel()

	if FoundationEndowmentYieldRate(math.NaN()) != FoundationYieldFloor || FoundationEndowmentYieldRate(0.10) != FoundationYieldCap {
		t.Fatal("FoundationEndowmentYieldRate edge cases failed")
	}
	if ComputeFoundationCorpusUSD(nil, PersonComponent{}) != 0 || ComputePrivateWealthPortfolioUSD(nil, PersonComponent{}) != 0 {
		t.Fatal("nil ws wealth helpers must return 0")
	}

	comps := kernel.NewComponentRegistry()
	_ = RegisterAll(comps)
	ws := kernel.NewWorldState(4505, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	ws.Clock.Tick = 10

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, comps, CompCountry, CountryComponent{ISO3: "USA", Currency: "usd", TreasuryID: tr.ID, IncomeTaxRate: 0.35})
	esc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, esc.ID, "usd", 15_000_000, "init")

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, comps, CompCareer, CareerComponent{EmployerID: 99, MonthlySalary: 1_000_000, Currency: "usd"})
	ws.Contracts.Add(kernel.Contract{Payee: actor.ID, Amount: 200_000, Resource: "usd", Direction: kernel.DirectionInflow, Active: true})
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, comps, CompProperty, PropertyComponent{Currency: "usd", MonthlyRent: 300_000, IsPrimary: false})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	// SBLOC collateral: unlocked equity + founder-locked IPO equity (excluded) + active bond + moratorium bond (excluded).
	mOpen := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mOpen, comps, CompMarket, MarketComponent{Currency: "usd", Price: 10_000})
	mLocked := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mLocked, comps, CompMarket, MarketComponent{Currency: "usd", Price: 10_000, IsCompanyListing: true, FounderID: actor.ID, FounderLockupUntil: 50})
	bOpen := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bOpen, comps, CompBond, BondHoldingComponent{Currency: "usd", Principal: 500_000, YieldRate: 0.04, CouponRate: 0.04})
	bMora := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bMora, comps, CompBond, BondHoldingComponent{Currency: "usd", Principal: 500_000, MoratoriumUntilTick: 50})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mOpen.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 100}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mLocked.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 100}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bOpen.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bMora.ID, Kind: kernel.RelOwns})

	coll, eqIDs, bondIDs := ComputeEligibleSBLOCCollateral(ws, comps, actor.ID, "usd")
	if len(eqIDs) != 1 || len(bondIDs) != 1 || coll <= 1_000_000 {
		t.Fatalf("ComputeEligibleSBLOCCollateral got coll=%d eq=%v bonds=%v", coll, eqIDs, bondIDs)
	}

	pc := PersonComponent{
		TaxResidencyCountryID: cty.ID,
		Foundation:            &PrivateFoundationAccount{EscrowEntityID: esc.ID, Currency: "usd"},
		ActiveVisas:           []VisaRecord{{CountryISO3: "USA", Kind: VisaSkilledWork, ExpatTaxActiveUntil: 50, ExpatFlatTaxRate: 0.20}},
		AngelInvestments:      []AngelInvestment{{Status: PrivateWealthStatusActive, InvestedLocal: 500_000, Currency: "usd"}},
		LPFundCommitments:     []LPFundCommitment{{Status: PrivateWealthStatusActive, CalledLocal: 400_000, CurrentNAVLocal: 0, Currency: "usd"}},
	}
	if ComputeFoundationCorpusUSD(ws, pc) != 15_000_000 || ComputePrivateWealthPortfolioUSD(ws, pc) != 900_000 {
		t.Fatal("foundation corpus or private wealth portfolio mismatch")
	}
	rate, trID := ComputeEffectiveTaxRateForCharity(ws, comps, pc)
	if rate != 0.20 || trID != tr.ID {
		t.Fatalf("charity effective rate got (%f,%d), want (0.20,%d)", rate, trID, tr.ID)
	}
	annInc := EstimateAnnualTaxableIncomeLocal(ws, comps, actor.ID, "usd")
	if annInc != 18_000_000 {
		t.Fatalf("EstimateAnnualTaxableIncomeLocal = %d, want 18000000", annInc)
	}
	ded, reb := ComputeCharitableTaxRebate(10_000_000, 1_000_000, annInc, rate)
	if ded != 8_000_000 || reb != 1_600_000 {
		t.Fatalf("ComputeCharitableTaxRebate got (%d,%d), want (8000000,1600000)", ded, reb)
	}
	if d, r := ComputeCharitableTaxRebate(0, 0, annInc, rate); d != 0 || r != 0 {
		t.Fatal("zero donation must yield 0 rebate")
	}

	// Investor edge + offers + angel/LP exit/NAV distributions (including downside & credit crisis).
	inv := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: inv.ID, Kind: kernel.RelInvestor, Strength: 80, Tags: []string{"tier:vc"}, Meta: map[string]float64{MetaInfluence: 0.8}})
	edge, hasA, hasVC, cnt := ComputeInvestorEdge(ws, actor.ID)
	if edge <= 0 || !hasA || !hasVC || cnt != 1 {
		t.Fatalf("ComputeInvestorEdge got %f %v %v %d", edge, hasA, hasVC, cnt)
	}
	if GenerateDeterministicAngelOffers(nil, comps, actor.ID, 10) != nil || GenerateDeterministicLPOffers(nil, comps, actor.ID, 10) != nil {
		t.Fatal("nil ws offers must be nil")
	}
	if len(GenerateDeterministicAngelOffers(ws, comps, actor.ID, 10)) != 3 || len(GenerateDeterministicLPOffers(ws, comps, actor.ID, 10)) != 2 {
		t.Fatal("offer counts mismatch")
	}

	// Sweep many RNG draws across Angel & LP to cover all payoff buckets (write-off, modest, strong, unicorn Pareto, J-curve, downside VC/PE, interim DPI, credit crisis).
	rng := kernel.NewRNG(9001, 1)
	if st, m := RollAngelExitMultiple(nil, 0, 0); st != PrivateWealthStatusExited || m != 1.5 {
		t.Fatal("nil rng angel exit fallback mismatch")
	}
	for i := 0; i < 200; i++ {
		_, _ = RollAngelExitMultipleWithMarket(rng, 0.1, 0.2, 0.15, i%2 == 0)
	}
	if nav, dpi := ComputeLPAnnualNAVAndDPI(rng, LPStrategyVCGrowth, 0, 12, 72, 0, 0, 0); nav != 0 || dpi != 0 {
		t.Fatal("zero calledLocal LP must return 0,0")
	}
	for _, strat := range []string{LPStrategyVCGrowth, LPStrategyPEBuyout} {
		for _, el := range []int{12, 36, 54, 72} {
			for i := 0; i < 30; i++ {
				_, _ = ComputeLPAnnualNAVAndDPIWithMarket(rng, strat, 0.1, 0.1, i%2 == 0, el, 72, 10_000_000, 1_000_000, 1500)
			}
		}
	}
}
