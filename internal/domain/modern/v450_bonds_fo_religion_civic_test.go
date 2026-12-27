package modern

import (
	"math"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450BondsFullCoverage(t *testing.T) {
	t.Parallel()

	if NormalizeBondTenor(12) != 12 || NormalizeBondTenor(60) != 60 || NormalizeBondTenor(120) != 120 || NormalizeBondTenor(99) != 60 {
		t.Fatal("NormalizeBondTenor mismatch")
	}
	if BondTermPremium(12) != 0 || BondTermPremium(60) != 0.0035 || BondTermPremium(120) != 0.0075 {
		t.Fatal("BondTermPremium mismatch")
	}
	if SovereignBondYield(-0.05, 80, 0.02, 12) != 0.0025 || SovereignBondYield(0.50, 20, 0.30, 120) != 0.48 {
		t.Fatal("SovereignBondYield clamp mismatch")
	}

	// DefaultSovereignFiscalForISO sweep across reserve, EM, and fallback ISOs.
	for _, iso := range []string{
		"USA", "DEU", "JPN", "SGP", "GBR", "FRA", "ITA", "ESP", "PRT", "GRC",
		"BEL", "AUT", "NLD", "FIN", "IRL", "LUX", "EST", "LTU", "LVA", "SVK",
		"SVN", "HRV", "CYP", "MLT", "CHE", "CAN", "AUS", "NZL", "SWE", "NOR",
		"DNK", "ISL", "POL", "CZE", "HUN", "ROU", "BGR", "KOR", "TWN", "HKG",
		"ISR", "CHN", "IND", "BRA", "MEX", "ARG", "CHL", "COL", "PER", "URY",
		"TUR", "NGA", "ZAF", "EGY", "MAR", "KEN", "GHA", "ETH", "TUN", "SEN",
		"CIV", "IDN", "MYS", "THA", "VNM", "PHL", "PAK", "BGD", "LKA", "SAU",
		"ARE", "QAT", "KWT", "BHR", "OMN", "JOR", "RUS", "UKR", "KAZ", "UZB",
		"AZE", "GEO", "SRB", "VEN", "LBN", "ZMB", "AGO", "ZZZ",
	} {
		d, f, _ := DefaultSovereignFiscalForISO(iso)
		if d < 0 || f < 0 {
			t.Fatalf("negative fiscal baseline for %s: %f %f", iso, d, f)
		}
	}
	if !IsReserveCurrencyISO("USA") || IsReserveCurrencyISO("ARG") {
		t.Fatal("IsReserveCurrencyISO mismatch")
	}

	// SovereignBondYieldV140 reserve JPN vs USA vs non-reserve EM + sanctions + clamps.
	yJPN := SovereignBondYieldV140(0.01, 80, 0.02, 120, 2.45, 0, 0, true, "JPN")
	yUSA := SovereignBondYieldV140(0.01, 80, 0.02, 120, 2.45, 0, 0, true, "USA")
	yEM := SovereignBondYieldV140(0.05, 50, 0.12, 120, 1.10, 0.60, 0.08, false, "ARG")
	yCap := SovereignBondYieldV140(0.50, 10, 0.40, 120, 2.50, 0.90, 0.30, false, "VEN")
	if yJPN >= yUSA || yEM <= yUSA || yCap != 0.55 {
		t.Fatalf("SovereignBondYieldV140 unexpected: jpn=%f usa=%f em=%f cap=%f", yJPN, yUSA, yEM, yCap)
	}

	// SovereignRatingFromSpread every grade.
	for _, tc := range []struct {
		spread  float64
		haircut bool
		want    string
	}{
		{0.001, true, "D"},
		{0.004, false, "AAA"},
		{0.010, false, "AA"},
		{0.020, false, "A"},
		{0.035, false, "BBB"},
		{0.060, false, "BB"},
		{0.100, false, "B"},
		{0.150, false, "CCC"},
	} {
		if got := SovereignRatingFromSpread(tc.spread, tc.haircut); got != tc.want {
			t.Fatalf("SovereignRatingFromSpread(%f,%v)=%q want %q", tc.spread, tc.haircut, got, tc.want)
		}
	}

	// ComputeBondMarketValue: zero principal, exact par, matured, zero yield, upper/lower clamps, moratorium discount.
	if ComputeBondMarketValue(BondHoldingComponent{}, 0.04, 10) != 0 {
		t.Fatal("zero principal bond must return 0")
	}
	if got := ComputeBondMarketValue(BondHoldingComponent{Principal: 100_000, YieldRate: 0.04}, 0.04, 10); got != 100_000 {
		t.Fatalf("par bond value = %d, want 100000", got)
	}
	if got := ComputeBondMarketValue(BondHoldingComponent{Principal: 100_000, CouponRate: 0.05, MaturityTick: 5}, 0.10, 10); got != 100_000 {
		t.Fatalf("matured bond value = %d, want 100000", got)
	}
	if got := ComputeBondMarketValue(BondHoldingComponent{Principal: 100_000, CouponRate: 0.10, TenorMonths: 120}, 0.0, 0); got != 145_000 {
		t.Fatalf("upper-clamped zero-yield bond = %d, want 145000", got)
	}
	if got := ComputeBondMarketValue(BondHoldingComponent{Principal: 100_000, CouponRate: 0.01, TenorMonths: 120, MoratoriumUntilTick: 20}, 0.50, 5); got >= 50_000 {
		t.Fatalf("distressed moratorium bond = %d, want < 50000", got)
	}

	// LiveSovereignBondYield, LiveBondDiscountYield (TIPS vs nominal), EstimateBondMarketValue.
	if LiveSovereignBondYield(nil, nil, 0, 60) <= 0 || EstimateBondMarketValue(nil, nil, BondHoldingComponent{Principal: 1000}) != 1000 {
		t.Fatal("nil ws bond helpers failed")
	}
	comps := kernel.NewComponentRegistry()
	_ = RegisterAll(comps)
	ws := kernel.NewWorldState(4508, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	sanc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:policy_rate": 0.06, "modern:stat:stability": 55, "modern:stat:inflation": 0.04,
	}})
	_ = kernel.SetComponent(cty, comps, CompCountry, CountryComponent{
		ISO3: "TUR", DebtToGDP: 0.80, ForeignDebtShare: 0.50, RuleOfLaw: 40, CorruptionIndex: 40,
		LastGovernanceDriftTick: 1, TargetInflation: 0.05, FiscalDeficitPct: 0.03,
	})
	ws.Graph.Add(kernel.Relation{From: sanc.ID, To: cty.ID, Kind: kernel.RelSanctions, Strength: 1.0})
	liveY := LiveSovereignBondYield(ws, comps, cty.ID, 120)
	tipsY := LiveBondDiscountYield(ws, comps, BondHoldingComponent{CountryID: cty.ID, TenorMonths: 120, IsInflationLinked: true})
	if liveY <= 0.06 || tipsY <= 0 || tipsY > 0.08 {
		t.Fatalf("live/TIPS yield mismatch: live=%f tips=%f", liveY, tipsY)
	}
	if mv := EstimateBondMarketValue(ws, comps, BondHoldingComponent{CountryID: cty.ID, Principal: 100_000, CouponRate: 0.05, TenorMonths: 60}); mv <= 0 {
		t.Fatalf("EstimateBondMarketValue = %d, want > 0", mv)
	}
	if mv := EstimateBondMarketValue(ws, comps, BondHoldingComponent{CountryID: 9999, Principal: 100_000, YieldRate: 0.05}); mv != 100_000 {
		t.Fatalf("missing country bond fallback = %d, want 100000", mv)
	}
}

func TestV450FamilyOfficeTaxLedgerLandDevAndHELOC(t *testing.T) {
	t.Parallel()

	// CapitalTaxLedger: loss, wash-sale disallowance, gain offset, annual rollover (USA $3k ordinary cap + carryforward).
	var tl *CapitalTaxLedger
	netG, lossB := BookCapitalGainOrLoss(&tl, 2026, 5, "usd", 77, 80_000, 100_000)
	if netG != 0 || lossB != 20_000 {
		t.Fatalf("loss booking got (%d,%d), want (0,20000)", netG, lossB)
	}
	if dis := ApplyWashSaleOnBuy(tl, 6, "usd", 77, 15_000); dis != 15_000 {
		t.Fatalf("wash sale disallowed = %d, want 15000", dis)
	}
	if ApplyWashSaleOnBuy(tl, 20, "usd", 77, 15_000) != 0 || ApplyWashSaleOnBuy(nil, 6, "usd", 77, 100) != 0 {
		t.Fatal("expired/nil wash sale must return 0")
	}
	// Add more loss and roll over in USA with ordinary cap.
	BookCapitalGainOrLoss(&tl, 2026, 8, "usd", 88, 100_000, 600_000) // 500k loss (+5k remaining = 505k)
	ord := RolloverTaxLedgerAnnual(tl, 2027, "USA", "usd", 300_000)
	if ord != 300_000 || tl.LossCarryforward["usd"] != 205_000 {
		t.Fatalf("rollover got ord=%d cf=%d, want 300000/205000", ord, tl.LossCarryforward["usd"])
	}
	// Gain in 2027 offsets carryforward cleanly.
	net2, _ := BookCapitalGainOrLoss(&tl, 2027, 15, "usd", 88, 500_000, 200_000)
	if net2 != 95_000 || tl.LossCarryforward["usd"] != 0 {
		t.Fatalf("carryforward offset got net=%d cf=%d, want 95000/0", net2, tl.LossCarryforward["usd"])
	}
	if RolloverTaxLedgerAnnual(nil, 2028, "USA", "usd", 300_000) != 0 {
		t.Fatal("nil rollover must return 0")
	}

	// ComputeFamilyOfficeNAV with cash, market, CD, bond, property, business cap table, and loan subtraction.
	if nav, liq := ComputeFamilyOfficeNAV(nil, nil, 0, "usd"); nav != 0 || liq != 0 {
		t.Fatal("nil FO NAV must be 0")
	}
	comps := kernel.NewComponentRegistry()
	_ = RegisterAll(comps)
	ws := kernel.NewWorldState(4509, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	fo := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true})
	_ = ws.Ledger.Mint(0, fo.ID, "usd", 1_000_000, "init")
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, comps, CompMarket, MarketComponent{Currency: "usd", Price: 10_000})
	cd := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(cd, comps, CompDeposit, DepositComponent{Currency: "usd", Principal: 200_000, AccruedInterest: 10_000})
	bond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bond, comps, CompBond, BondHoldingComponent{Currency: "usd", Principal: 300_000, YieldRate: 0.04})
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, comps, CompProperty, PropertyComponent{Currency: "usd", CurrentValue: 500_000})
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, biz.ID, "usd", 400_000, "biz")
	_ = kernel.SetComponent(biz, comps, CompFirm, FirmComponent{
		Currency: "usd", CapTable: []EquityHolder{{HolderID: fo.ID, EquityBps: 5000, Active: true}},
	})
	loan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(loan, comps, CompLoan, LoanComponent{Currency: "usd", RemainingPrincipal: 150_000})

	ws.Graph.Add(kernel.Relation{From: fo.ID, To: mkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 10_000}})
	ws.Graph.Add(kernel.Relation{From: fo.ID, To: cd.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: fo.ID, To: bond.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: fo.ID, To: prop.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: fo.ID, To: biz.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: fo.ID, To: loan.ID, Kind: kernel.RelOwes})

	nav, liq := ComputeFamilyOfficeNAV(ws, comps, fo.ID, "usd")
	if liq != 1_000_000 || nav != 2_160_000 {
		t.Fatalf("ComputeFamilyOfficeNAV got nav=%d liq=%d, want 2160000/1000000", nav, liq)
	}
	if ComputeFamilyOfficeGPEquity(100_000, FamilyOfficeComponent{ExternalLPNAV: 200_000, AccruedCarry: 10_000}) != 10_000 {
		t.Fatal("GP equity floor + carry mismatch")
	}
	if ComputeFOMaxLPFundraiseUSD(0, 80, false) != 0 ||
		ComputeFOMaxLPFundraiseUSD(10_000_000_000, 80, true) >= ComputeFOMaxLPFundraiseUSD(10_000_000_000, 80, false) {
		t.Fatal("FO max LP fundraise credit crisis dampening failed")
	}
	if ComputeQuarterlyFOMgmtFee(0) != 0 || ComputeQuarterlyFOMgmtFee(10_000_000) != 50_000 {
		t.Fatal("FO quarterly mgmt fee mismatch")
	}
	if c, h := ComputeAnnualFOCarry(1_050_000, 1_000_000); c != 0 || h != 1_000_000 {
		t.Fatalf("below hurdle should yield 0 carry, got %d %d", c, h)
	}
	if c, h := ComputeAnnualFOCarry(1_200_000, 1_000_000); c != 24_000 || h != 1_176_000 {
		t.Fatalf("above hurdle carry got (%d,%d), want (24000,1176000)", c, h)
	}

	// LandDevSpec all valid & invalid landTier/targetClass combinations + rezoning bonus.
	if _, ok := ComputeLandDevSpec(LandGradeSmallPlot, PropClassResidential, "", 0, 0); ok {
		t.Fatal("zero value land must fail")
	}
	for _, tc := range []struct {
		land, cls string
		wantOK    bool
	}{
		{LandGradeSmallPlot, PropClassResidential, true},
		{LandGradeSmallPlot, PropClassMultifamily, true},
		{LandGradeSmallPlot, PropClassRetail, true},
		{LandGradeSmallPlot, PropClassWarehouse, false},
		{LandGradeCropland, PropClassMultifamily, true},
		{LandGradeCropland, PropClassOffice, true},
		{LandGradeTimberland, PropClassWarehouse, true},
		{LandGradeCropland, PropClassRetail, false},
		{"unknown", PropClassResidential, false},
	} {
		sp, ok := ComputeLandDevSpec(tc.land, tc.cls, "", 1_000_000, 2000)
		if ok != tc.wantOK {
			t.Fatalf("ComputeLandDevSpec(%s,%s) ok=%v want %v", tc.land, tc.cls, ok, tc.wantOK)
		}
		if ok && (sp.HardBudgetLocal <= 0 || sp.PermitFeeLocal <= 0 || sp.DevMarginBps > 13200) {
			t.Fatalf("invalid LandDevSpec: %+v", sp)
		}
	}

	// HELOC limit, freeze, rate, and min payment (draw vs repay period).
	if lim, fr := ComputeHELOCMaxLimit(0, 0, 0, true, 750); lim != 0 || !fr {
		t.Fatal("zero value HELOC must freeze")
	}
	if lim, fr := ComputeHELOCMaxLimit(1_000_000, 800_000, 150_000, true, 750); !fr || lim != 150_000 {
		t.Fatalf("CLTV>0.90 must freeze at current balance, got (%d,%v)", lim, fr)
	}
	if lim, fr := ComputeHELOCMaxLimit(1_000_000, 600_000, 0, true, 750); fr || lim != 250_000 {
		t.Fatalf("prime primary HELOC limit got (%d,%v), want (250000,false)", lim, fr)
	}
	if lim, fr := ComputeHELOCMaxLimit(1_000_000, 820_000, 0, false, 700); fr || lim != 0 {
		t.Fatalf("over-encumbered non-primary HELOC got (%d,%v), want (0,false)", lim, fr)
	}
	if ComputeHELOCAnnualRate(0.0, 820, 0) < 0.035 || ComputeHELOCAnnualRate(0.40, 400, 0.10) != 0.36 {
		t.Fatal("HELOC rate clamps failed")
	}
	if ComputeHELOCMonthlyMinPayment(LoanComponent{}) != 0 ||
		ComputeHELOCMonthlyMinPayment(LoanComponent{RemainingPrincipal: 1_000_000, AnnualRate: 0.06, RemainingMonths: 180}) <= 0 ||
		ComputeHELOCMonthlyMinPayment(LoanComponent{RemainingPrincipal: 1_000_000, AnnualRate: 0.06, RemainingMonths: 0}) <= 0 {
		t.Fatal("HELOC monthly min payment failed")
	}
}

func TestV450ReligionAndCivicFullCoverage(t *testing.T) {
	t.Parallel()

	// Religion helpers.
	if len(AllCanonicalReligions()) != 12 {
		t.Fatal("expected 12 canonical religions")
	}
	_ = AllReligionProfileISO3s()
	_ = AllHeritageReligionConditionals()
	rng := kernel.NewRNG(4510, 1)
	if drawReligionWeight(rng, nil) != ReligionUnaffiliated {
		t.Fatal("empty weights must return unaffiliated")
	}
	if drawReligionWeight(rng, []ReligionWeight{{ID: ReligionHindu, Bps: 0}}) != ReligionHindu {
		t.Fatal("zero-sum weights should return first entry")
	}
	if conditionalReligiosity(rng, ReligionCatholic, 0.5, ReligiosityDist{}) != ReligiosityCultural {
		t.Fatal("zero-sum religiosity dist should return cultural")
	}
	for i := 0; i < 40; i++ {
		_, _, _, _ = SampleParentPairReligions(rng, "USA", "", "")
		_, _ = InheritChildReligion(rng, ReligionCatholic, ReligionJewish, ReligiosityDevout, ReligiositySecular)
		_, _ = InheritChildReligion(rng, ReligionCatholic, ReligionJewish, ReligiositySecular, ReligiositySecular)
		_, _ = InheritChildReligion(rng, ReligionCatholic, ReligionJewish, ReligiosityCultural, ReligiosityCultural)
		_, _ = InheritChildReligion(rng, ReligionUnaffiliated, ReligionUnaffiliated, ReligiosityDevout, ReligiosityDevout)
	}
	if stepReligiosityLevel(ReligiositySecular, -1) != ReligiositySecular || stepReligiosityLevel(ReligiosityDevout, 1) != ReligiosityDevout {
		t.Fatal("stepReligiosityLevel clamp failed")
	}
	if EvaluateBeliefCompatibility("", ReligionCatholic, ReligiosityDevout, ReligiosityDevout) != 0 ||
		EvaluateBeliefCompatibility(ReligionCatholic, ReligionCatholic, ReligiosityDevout, ReligiosityDevout) != 12 ||
		EvaluateBeliefCompatibility(ReligionCatholic, ReligionCatholic, ReligiosityDevout, ReligiositySecular) != 6 ||
		EvaluateBeliefCompatibility(ReligionCatholic, ReligionCatholic, ReligiosityCultural, ReligiositySecular) != 2 ||
		EvaluateBeliefCompatibility(ReligionCatholic, ReligionJewish, ReligiosityCultural, ReligiositySecular) != 0 ||
		EvaluateBeliefCompatibility(ReligionCatholic, ReligionJewish, ReligiosityDevout, ReligiosityDevout) != -18 ||
		EvaluateBeliefCompatibility(ReligionCatholic, ReligionJewish, ReligiosityObservant, ReligiosityObservant) != -12 ||
		EvaluateBeliefCompatibility(ReligionCatholic, ReligionJewish, ReligiosityObservant, ReligiosityCultural) != -4 {
		t.Fatal("EvaluateBeliefCompatibility matrix mismatch")
	}
	if bw, _, _ := CongregationStressBuffer(ReligionUnaffiliated, ReligiosityDevout); bw != 0 {
		t.Fatal("unaffiliated must have 0 congregation BW")
	}
	if bw, _, _ := CongregationStressBuffer(ReligionCatholic, ReligiosityObservant); bw != 3 {
		t.Fatal("observant must have 3 congregation BW")
	}
	if bw, _, _ := CongregationStressBuffer(ReligionCatholic, ReligiosityDevout); bw != 3 {
		t.Fatal("devout must have 3 congregation BW")
	}
	if HabitAbstinenceLogOdds(HabitAlcohol, ReligionSunniIslam, ReligiosityDevout) >= 0 ||
		HabitAbstinenceLogOdds(HabitSmoking, ReligionSikh, ReligiosityObservant) >= 0 ||
		HabitAbstinenceLogOdds(HabitSubstance, ReligionHindu, ReligiosityCultural) >= 0 ||
		HabitAbstinenceLogOdds("unknown", ReligionHindu, ReligiosityDevout) != 0 ||
		HabitAbstinenceLogOdds(HabitAlcohol, "", ReligiosityDevout) != 0 {
		t.Fatal("HabitAbstinenceLogOdds mismatch")
	}
	if EffectiveForcedHeirshipForPerson("ARE", "x", true, ReligionCatholic) != "common_law_free" ||
		EffectiveForcedHeirshipForPerson("ARE", "x", false, ReligionSunniIslam) != "islamic_faraid" ||
		EffectiveForcedHeirshipForPerson("SGP", "x", false, ReligionSunniIslam) != "islamic_faraid" ||
		EffectiveForcedHeirshipForPerson("SGP", "x", false, ReligionBuddhist) != "common_law_free" ||
		EffectiveForcedHeirshipForPerson("IDN", "x", false, ReligionSunniIslam) != "islamic_faraid" ||
		EffectiveForcedHeirshipForPerson("IDN", "x", false, ReligionCatholic) != "civil_law_forced" ||
		EffectiveForcedHeirshipForPerson("USA", "base", false, ReligionCatholic) != "base" {
		t.Fatal("EffectiveForcedHeirshipForPerson mismatch")
	}
	if !HasPersonalStatusDivorceException("PHL", ReligionSunniIslam) || HasPersonalStatusDivorceException("PHL", ReligionCatholic) {
		t.Fatal("HasPersonalStatusDivorceException mismatch")
	}
	if EnsurePersonReligion(1, 1, nil, "USA", "") {
		t.Fatal("nil pc must return false")
	}
	var rPC PersonComponent
	if !EnsurePersonReligion(1, 1, &rPC, "ZZZ", "") || EnsurePersonReligion(1, 1, &rPC, "ZZZ", "") {
		t.Fatal("EnsurePersonReligion idempotency failed")
	}
	if ComputeMonthlyChurchTax("DEU", "", ReligionCatholic, true, 100_000, 20_000) != 0 {
		t.Fatal("opt-out church tax must be 0")
	}

	// Civic helpers across all 5 regime tracks, rungs, bandwidth, election/appointment/bill/scandal odds, interrupts.
	if len(AllCivicProfileISO3s()) != 186 {
		t.Fatalf("AllCivicProfileISO3s len=%d, want 186", len(AllCivicProfileISO3s()))
	}
	if CivicProfileForISO("").ISO3 != "USA" || CivicProfileForISO("ZZZ").CivicTrack != CivicTrackCPARM {
		t.Fatal("CivicProfileForISO fallback failed")
	}
	cc := CountryComponent{ISO3: "JOR", AntiCorruptionUntilTick: 20}
	HydrateCountryCivic(nil)
	HydrateCountryCivic(&cc)
	if cc.CivicTrack != CivicTrackMJA || !cc.SemiConstMonarchy || cc.NextElectionTick <= 0 || cc.EducationFundingMult != 1.0 {
		t.Fatalf("HydrateCountryCivic failed: %+v", cc)
	}
	lc := SimLODCountry{ISO3: "CHN"}
	HydrateSimLODCivic(nil)
	HydrateSimLODCivic(&lc)
	if lc.CivicTrack != CivicTrackOPB || lc.ElectionCycleTicks <= 0 {
		t.Fatalf("HydrateSimLODCivic failed: %+v", lc)
	}
	if CivicTaskforceRacketMult(cc, 10) != 0.80 || CivicTaskforceRacketMult(cc, 30) != 1.0 || CivicEffectiveRuleOfLaw(cc, 10) <= 0 {
		t.Fatal("taskforce helpers failed")
	}
	if !CivicIsElectoralCountry(CivicTrackMJA, true, 2) || CivicIsElectoralCountry(CivicTrackOPB, false, 2) ||
		!CivicSupportsAppointment(CivicTrackOPB, 3) || CivicSupportsAppointment(CivicTrackCPRES, 3) {
		t.Fatal("electoral/appointment track helpers failed")
	}
	for r := 0; r <= 5; r++ {
		_ = CivicRungMinAge(r)
		_ = CivicSalaryWageMult(r)
		for _, tr := range []string{CivicTrackCPRES, CivicTrackOPB, CivicTrackMDP, CivicTrackMJA, CivicTrackCPARM} {
			if CivicTitleKey(tr, false, r) == "" || CivicTitleKey(tr, true, r) == "" {
				t.Fatalf("empty CivicTitleKey for %s rung %d", tr, r)
			}
			_ = CivicOfficeBandwidthCost(&CivicOfficeState{Rung: r, CampaignActive: true}, tr, LegalStatusClean)
		}
	}
	if CivicOfficeBandwidthCost(nil, CivicTrackCPRES, LegalStatusClean) != 0 ||
		CivicOfficeBandwidthCost(&CivicOfficeState{Rung: 3}, CivicTrackCPRES, LegalStatusIncarcerated) != 0 {
		t.Fatal("incarcerated/nil civic BW must be 0")
	}

	// Odds & interrupt builders.
	if ComputeCivicElectionOdds(CivicElectionInput{
		TargetRung: 4, Charisma: 16, Reputation: 80, WarChestLocal: 2_000_000, MedianWageLocal: 400_000,
		CampaignBoostLogOdds: 0.4, IsIncumbent: true, CountryIncumbentBonus: 0.35, GDPGrowth: 0.03,
		HasPolicyDegree: true, EndorsementClout: 0.3, IllicitFundsTaken: 1, ScandalHeat: 20, ApprovalRating: 65,
	}).FinalOdds <= 0 {
		t.Fatal("election odds incumbent invalid")
	}
	if ComputeCivicElectionOdds(CivicElectionInput{
		TargetRung: 2, IsIncumbent: false, Inflation: 0.10, Unemployment: 0.12, OppositionChallenger: true,
	}).FinalOdds <= 0 {
		t.Fatal("election odds challenger invalid")
	}
	if ComputeCivicAppointmentOdds(CivicAppointmentInput{
		TargetRung: 4, CurrentRung: 3, Education: 85, HasPolicyOrLawDegree: true, Intellect: 16, Charisma: 14,
		Reputation: 75, Stability: 70, GDPGrowth: 0.03, CampaignBoostLogOdds: 0.3, EndorsementClout: 0.2, ScandalHeat: 15,
	}).FinalOdds <= 0 ||
		ComputeCivicAppointmentOdds(CivicAppointmentInput{TargetRung: 2, HasAnyDegree: true}).FinalOdds <= 0 {
		t.Fatal("appointment odds invalid")
	}
	if ComputeCivicBillOdds(CivicBillInput{Charisma: 15, ApprovalRating: 70, Reputation: 80, HasPolicyDegree: true, EndorsementClout: 0.3}).FinalOdds <= 0 {
		t.Fatal("bill odds invalid")
	}
	if ComputeScandalDefenseOdds(CivicScandalDefenseInput{
		LegalDefenseTier: 2, Charisma: 15, Reputation: 75, ScandalHeat: 40, ComplianceRisk: 70,
		IllicitFundsUsed: 1, RuleOfLaw: 80, HasCivicBribe: true,
	}).FinalOdds <= 0 {
		t.Fatal("scandal defense odds invalid")
	}
	if BuildPoliticalScandalInterrupt(10, CivicTrackOPB, 0.5, "$10k").StoryletID != StoryletPoliticalScandal {
		t.Fatal("BuildPoliticalScandalInterrupt mismatch")
	}
	if math.IsNaN(ComputeCivicElectionOdds(CivicElectionInput{TargetRung: 5}).FinalOdds) {
		t.Fatal("NaN election odds")
	}
}
