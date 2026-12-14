package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestHousingCreditTierSpecsValuationAndAmortization(t *testing.T) {
	t.Parallel()

	tiers := modern.AllResidentialTiers()
	if len(tiers) != 5 {
		t.Fatalf("expected 5 residential tiers, got %v", tiers)
	}
	var prevRent kernel.Amount
	for _, tier := range tiers {
		p, r, area, capHC := modern.EstimatePropertyMarketQuote(560_000, 1.4, 2.0, modern.PropClassResidential, tier)
		if p <= 0 || r <= prevRent || area <= 0 || capHC <= 0 {
			t.Fatalf("tier %s invalid quote price=%d rent=%d area=%d cap=%d (prev=%d)", tier, p, r, area, capHC, prevRent)
		}
		prevRent = r
	}

	if got := modern.ComputeOvercrowdedSlots(modern.HousingRoommates, "", 2); got != 2 {
		t.Fatalf("expected 2 overcrowded slots in roommates, got %d", got)
	}
	if got := modern.ComputeOvercrowdedSlots(modern.HousingRent, modern.TierFamily, 3); got != 0 {
		t.Fatalf("expected 0 overcrowded slots in family_home, got %d", got)
	}

	if !modern.IsSectorCompatibleWithCRE("tech", modern.PropClassOffice) || modern.IsSectorCompatibleWithCRE("tech", modern.PropClassWarehouse) {
		t.Fatal("unexpected CRE compatibility result for tech sector")
	}

	// Valuation scales proportionally with PropertyIndex, Condition, and Renovation.
	prop := modern.PropertyComponent{
		PurchasePrice:         50_000_000,
		BaselinePropertyIndex: 1.0,
		Condition:             100,
		RenovationLevel:       1,
		RenovationAgeMonths:   0,
	}
	vUp := modern.ComputePropertyCurrentValue(prop, 1.25)
	if vUp <= prop.PurchasePrice {
		t.Fatalf("expected appreciation + reno value > purchase price, got %d", vUp)
	}
	prop.Condition = 40
	prop.RenovationLevel = 0
	if vDamaged := modern.ComputePropertyCurrentValue(prop, 1.0); vDamaged >= prop.PurchasePrice {
		t.Fatalf("expected low condition to reduce value, got %d", vDamaged)
	}

	// Amortization math and PMI trigger.
	aprPrime, _, pmiLowLTV := modern.ComputeMortgageAnnualRate(0.04, 780, modern.PropClassResidential, true, modern.RateTypeFixed, 240, 0.80, 0)
	aprSub, _, pmiHighLTV := modern.ComputeMortgageAnnualRate(0.04, 600, modern.PropClassResidential, true, modern.RateTypeFixed, 360, 0.90, 0)
	if aprSub <= aprPrime || pmiLowLTV != 0 || math.Abs(pmiHighLTV-0.005) > 1e-6 {
		t.Fatalf("unexpected mortgage rates: prime=%.4f(pmi=%.4f) sub=%.4f(pmi=%.4f)", aprPrime, pmiLowLTV, aprSub, pmiHighLTV)
	}
	pmt := modern.AmortizedMonthlyPayment(40_000_000, 0.06, 240)
	if pmt <= 280_000 || pmt >= 300_000 {
		t.Fatalf("expected 400k@6%%/20y monthly pmt ~$2,866, got %d", pmt)
	}

	// Credit line limits and min payment.
	if limZero := modern.ComputeCreditLineLimit(500_000, 500, 500_000); limZero != 0 {
		t.Fatalf("expected credit limit 0 below CS 560, got %d", limZero)
	}
	lim := modern.ComputeCreditLineLimit(500_000, 760, 500_000)
	if lim != 2_000_000 {
		t.Fatalf("expected credit limit $20k (4x income), got %d", lim)
	}
	minPmt := modern.ComputeCreditLineMinPayment(1_000_000, 0.14, 500_000)
	if minPmt <= 30_000 {
		t.Fatalf("expected min payment > 3%% balance, got %d", minPmt)
	}
}

func TestEstimateNetWorthUSDSubtractsLoansAndOvercrowdingStress(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatal(err)
	}
	ws := kernel.NewWorldState(150, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, HousingMode: modern.HousingOwnedPrimary})
	if err := ws.Ledger.Mint(0, actor.ID, "usd", 10_000_000, "test_seed"); err != nil {
		t.Fatal(err)
	}

	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{
		Currency: "usd", PurchasePrice: 50_000_000, CurrentValue: 50_000_000, IsPrimary: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	loan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(loan, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindMortgage, Currency: "usd", RemainingPrincipal: 40_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: loan.ID, Kind: kernel.RelOwes})

	if nw := modern.EstimateNetWorthUSD(ws, reg, actor.ID); nw != 20_000_000 {
		t.Fatalf("expected net worth = $100k cash + $500k prop - $400k loan = $200k (20_000_000), got %d", nw)
	}
	if ids := modern.SortedLoanIDsForActor(ws, actor.ID); len(ids) != 1 || ids[0] != loan.ID {
		t.Fatalf("expected SortedLoanIDsForActor=[%d], got %v", loan.ID, ids)
	}

	outBase := modern.OngoingStressLoad(modern.OngoingStressInput{AgeYears: 28, HousingMode: modern.HousingRent, HousingTier: modern.Tier1BR})
	outCrowd := modern.OngoingStressLoad(modern.OngoingStressInput{AgeYears: 28, HousingMode: modern.HousingRoommates, OvercrowdedSlots: 2})
	if outCrowd.EffectiveTarget <= outBase.EffectiveTarget+8.0 {
		t.Fatalf("expected roommate + 2 overcrowded slots stress surge, base=%.1f crowd=%.1f", outBase.EffectiveTarget, outCrowd.EffectiveTarget)
	}
	if famStress := modern.OngoingStressLoad(modern.OngoingStressInput{AgeYears: 32, HousingMode: modern.HousingOwnedPrimary, HousingTier: modern.TierPenthouse}); famStress.EffectiveTarget >= outBase.EffectiveTarget {
		t.Fatalf("expected penthouse to lower stress below 1BR base: penthouse=%.1f base=%.1f", famStress.EffectiveTarget, outBase.EffectiveTarget)
	}
}

func TestHousingAndCommercialPricingHelpersCoverage(t *testing.T) {
	t.Parallel()

	for _, ls := range []string{modern.LifestyleFrugal, modern.LifestyleModest, modern.LifestyleComfortable, modern.LifestyleLuxury, modern.LifestyleUltra} {
		if cost := modern.ComputeBaseLivingCost(400_000, 1.0, ls); cost <= 0 {
			t.Fatalf("expected positive living cost for %s", ls)
		}
	}
	if r := modern.ComputeHousingMonthlyRent(400_000, 1.0, modern.HousingParents, "", false, false); r != 0 {
		t.Fatalf("expected 0 rent for unemployed parents mode, got %d", r)
	}
	if r := modern.ComputeHousingMonthlyRent(400_000, 1.0, modern.HousingParents, "", true, true); r <= 0 {
		t.Fatalf("expected utility share rent for employed low-income parents mode, got %d", r)
	}
	if r := modern.ComputeHousingMonthlyRent(400_000, 1.6, modern.HousingRoommates, "", false, false); r <= 0 {
		t.Fatalf("expected positive roommate rent in tight market, got %d", r)
	}
	if r := modern.ComputeHousingMonthlyRent(400_000, 1.0, modern.HousingOwnedPrimary, modern.TierFamily, false, false); r != 0 {
		t.Fatalf("expected 0 rent for owned_primary, got %d", r)
	}

	for _, cls := range modern.AllCommercialClasses() {
		for _, gr := range modern.AllCommercialGrades() {
			p, rent, area, hc := modern.EstimatePropertyMarketQuote(500_000, 1.2, 1.5, cls, gr)
			if p <= 0 || rent <= 0 || area <= 0 || hc <= 0 {
				t.Fatalf("commercial %s/%s invalid quote: p=%d rent=%d area=%d hc=%d", cls, gr, p, rent, area, hc)
			}
		}
	}
	if prem := modern.ComputeBusinessPremisesRent(400_000, 1.0, 12, "consumer"); prem <= 0 {
		t.Fatal("expected positive business premises rent")
	}
	if tax, ins := modern.ComputeMonthlyPropertyCarry(30_000_000, 0.30, modern.PropClassOffice); tax <= 0 || ins <= 0 {
		t.Fatalf("expected positive property carry tax=%d ins=%d", tax, ins)
	}
	if rep := modern.ComputePropertyRepairCost(30_000_000, 60); rep <= 0 {
		t.Fatal("expected positive repair cost")
	}
	if reno0 := modern.ComputePropertyRenovationCost(30_000_000, 0); reno0 != 2_400_000 {
		t.Fatalf("expected 8%% L0->1 reno cost = 2400000, got %d", reno0)
	}
	if mult := modern.PropertyRenovationRentMult(40, 2, 0); mult <= 0 {
		t.Fatal("expected positive rent mult")
	}
	autoAPR, _ := modern.ComputeAutoLoanAnnualRate(0.04, 700, 0)
	clAPR, _ := modern.ComputeCreditLineAnnualRate(0.04, 700, 0)
	if clAPR <= autoAPR {
		t.Fatalf("expected credit line APR (%.4f) > auto APR (%.4f)", clAPR, autoAPR)
	}
	if intr := modern.MonthlyLoanInterest(10_000_000, 0.06); intr != 50_000 {
		t.Fatalf("expected 100k*6%%/12 = 50000, got %d", intr)
	}
	pComm := modern.PropertyComponent{PropertyClass: modern.PropClassRetail}
	modern.NormalizePropertyDefaults(&pComm, 1.4)
	if pComm.PropertyTier != modern.CommGradeMid || pComm.Condition != 100 || pComm.CapacityHeadcount <= 0 {
		t.Fatalf("unexpected commercial normalization: %+v", pComm)
	}
	if modern.NormalizeHousingMode("bad") != modern.HousingRent {
		t.Fatal("expected invalid housing mode to normalize to rent")
	}
}

func TestV0204GlobalPropertyClassesForeignPolicyCoOwnerAndValuation(t *testing.T) {
	t.Parallel()

	pTiers := modern.AllResidentialPurchaseTiers()
	if len(pTiers) != 7 {
		t.Fatalf("expected 7 residential purchase tiers, got %d (%v)", len(pTiers), pTiers)
	}
	if len(modern.AllPropertyClasses()) != 6 {
		t.Fatalf("expected 6 property classes, got %v", modern.AllPropertyClasses())
	}
	var prevVilla kernel.Amount
	for _, tier := range pTiers {
		p, r, area, hc := modern.EstimatePropertyMarketQuote(560_000, 1.3, 1.8, modern.PropClassResidential, tier)
		if p <= prevVilla || r <= 0 || area <= 0 || hc <= 0 {
			t.Fatalf("purchase tier %s monotonic quote failed: p=%d prev=%d r=%d", tier, p, prevVilla, r)
		}
		prevVilla = p
	}

	for _, mf := range modern.AllMultifamilyGrades() {
		ms := modern.LookupMultifamilySpec(mf)
		p, r, area, hc := modern.EstimatePropertyMarketQuote(560_000, 1.3, 1.8, modern.PropClassMultifamily, mf)
		if p <= 0 || r <= 0 || area <= 0 || hc <= 0 || ms.Units < 4 {
			t.Fatalf("multifamily %s invalid: ms=%+v p=%d r=%d", mf, ms, p, r)
		}
	}
	for _, lg := range modern.AllLandAgriGrades() {
		ls := modern.LookupLandAgriSpec(lg)
		p, r, area, hc := modern.EstimatePropertyMarketQuote(560_000, 1.3, 1.8, modern.PropClassLandAgri, lg)
		if p <= 0 || r <= 0 || area <= 0 || hc <= 0 || ls.LeaseMonths < 24 {
			t.Fatalf("land/agri %s invalid: ls=%+v p=%d r=%d", lg, ls, p, r)
		}
	}

	// Foreign Real Estate Policies (domestic vs SGP ABSD vs US FTA exemption vs CAN/GBR/ARE).
	domPol := modern.LookupForeignRealEstatePolicy([]string{"GBR"}, false, false, "GBR")
	if domPol.IsForeign || domPol.StampDutyBps != 0 || domPol.MaxLTVPct != 80 {
		t.Fatalf("unexpected domestic policy: %+v", domPol)
	}
	sgpNonFTA := modern.LookupForeignRealEstatePolicy([]string{"BRA"}, false, false, "SGP")
	if !sgpNonFTA.IsForeign || sgpNonFTA.StampDutyBps != 6000 || sgpNonFTA.MaxLTVPct != 65 || sgpNonFTA.FTAExempt {
		t.Fatalf("expected 60%% SGP ABSD for non-FTA citizen, got %+v", sgpNonFTA)
	}
	sgpUSA := modern.LookupForeignRealEstatePolicy([]string{"USA"}, false, false, "SGP")
	if sgpUSA.StampDutyBps != 0 || !sgpUSA.FTAExempt {
		t.Fatalf("expected 0%% SGP ABSD via USA FTA exemption, got %+v", sgpUSA)
	}
	canPol := modern.LookupForeignRealEstatePolicy([]string{"USA"}, false, false, "CAN")
	gbrPol := modern.LookupForeignRealEstatePolicy([]string{"USA"}, false, false, "GBR")
	arePol := modern.LookupForeignRealEstatePolicy([]string{"USA"}, false, false, "ARE")
	defPol := modern.LookupForeignRealEstatePolicy([]string{"USA"}, false, false, "MEX")
	if canPol.StampDutyBps != 2000 || gbrPol.StampDutyBps != 500 || arePol.StampDutyBps != 400 || defPol.StampDutyBps != 300 {
		t.Fatalf("unexpected foreign stamp duty schedule: CAN=%+v GBR=%+v ARE=%+v MEX=%+v", canPol, gbrPol, arePol, defPol)
	}

	// Valuation: distressed fixer drag, rezoning bonus, biological timber accretion.
	distressedPrice := modern.DistressedDiscountedPrice(40_000_000)
	if distressedPrice != 30_000_000 {
		t.Fatalf("expected 75%% distressed price 30M, got %d", distressedPrice)
	}
	fixer := modern.PropertyComponent{
		PropertyClass:         modern.PropClassResidential,
		PropertyTier:          modern.Tier1BR,
		PurchasePrice:         30_000_000,
		MarketValueBasis:      40_000_000,
		BaselinePropertyIndex: 1.0,
		Condition:             40,
		DistressedPurchase:    true,
	}
	vUnrepaired := modern.ComputePropertyCurrentValueWithCPI(fixer, 1.0, 1.0)
	fixer.RenovationLevel = 1
	fixer.Condition = 95
	vRenovated := modern.ComputePropertyCurrentValueWithCPI(fixer, 1.0, 1.0)
	fixer.RezonedBonusBps = 2500
	fixer.BiologicalGrowthBps = 1200
	vRezonedBio := modern.ComputePropertyCurrentValueWithCPI(fixer, 1.0, 1.0)
	if vRenovated <= vUnrepaired || vRezonedBio <= vRenovated {
		t.Fatalf("expected valuation progression unrepaired(%d) < renovated(%d) < rezoned+bio(%d)", vUnrepaired, vRenovated, vRezonedBio)
	}

	if d := modern.ComputeRenovationDurationMonths(0, 1, false); d != 3 {
		t.Fatalf("expected 3m std renovation, got %d", d)
	}
	if d := modern.ComputeRenovationDurationMonths(0, 1, true); d != 4 {
		t.Fatalf("expected 4m distressed renovation, got %d", d)
	}
	if d := modern.ComputeRenovationDurationMonths(0, 2, true); d != 6 {
		t.Fatalf("expected 6m full L2 renovation, got %d", d)
	}

	// Carry differentiation + Co-ownership net worth split across owner & spouse.
	agriTax, _ := modern.ComputeMonthlyPropertyCarry(50_000_000, 0.25, modern.PropClassLandAgri)
	mfTax, _ := modern.ComputeMonthlyPropertyCarry(50_000_000, 0.28, modern.PropClassMultifamily)
	if agriTax >= mfTax {
		t.Fatalf("expected lower agri property tax (%d) than multifamily (%d)", agriTax, mfTax)
	}

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(204, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
	a1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	a2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	pEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(pEnt, reg, modern.CompProperty, modern.PropertyComponent{
		Currency: "usd", PurchasePrice: 40_000_000, CurrentValue: 40_000_000, CoOwnerID: a2.ID, CoOwnerShareBps: 5000,
	})
	ws.Graph.Add(kernel.Relation{From: a1.ID, To: pEnt.ID, Kind: kernel.RelOwns})
	lEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(lEnt, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindMortgage, Currency: "usd", RemainingPrincipal: 20_000_000,
		CoBorrowerID: a2.ID, CoBorrowerShareBps: 5000,
	})
	ws.Graph.Add(kernel.Relation{From: a1.ID, To: lEnt.ID, Kind: kernel.RelOwes})

	nw1 := modern.EstimateNetWorthUSD(ws, reg, a1.ID)
	nw2 := modern.EstimateNetWorthUSD(ws, reg, a2.ID)
	if nw1 != 10_000_000 || nw2 != 10_000_000 {
		t.Fatalf("expected 50/50 joint net worth split 10M/10M, got a1=%d a2=%d", nw1, nw2)
	}

	// Normalization & UseMode sync.
	mfProp := modern.PropertyComponent{PropertyClass: modern.PropClassMultifamily}
	modern.NormalizePropertyDefaults(&mfProp, 1.2)
	if mfProp.PropertyTier != modern.MFGrade4Plex || mfProp.TotalUnits != 4 || mfProp.OccupiedUnits != 4 || mfProp.UseMode != modern.PropUseRental {
		t.Fatalf("unexpected multifamily normalization: %+v", mfProp)
	}
	landProp := modern.PropertyComponent{PropertyClass: modern.PropClassLandAgri}
	modern.NormalizePropertyDefaults(&landProp, 1.0)
	if landProp.PropertyTier != modern.LandGradeSmallPlot || landProp.CapacityHeadcount != 4 {
		t.Fatalf("unexpected land normalization: %+v", landProp)
	}
}
