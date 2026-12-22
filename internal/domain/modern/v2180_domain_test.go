package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2180FinancialInclusionAndMoneylenderMath(t *testing.T) {
	t.Parallel()

	// Legacy empty BankingTier defaults safely to formal_bank.
	var legacyPC modern.PersonComponent
	if got := modern.EffectiveBankingTier(legacyPC); got != modern.BankingTierFormalBank {
		t.Fatalf("expected legacy empty BankingTier -> formal_bank, got %q", got)
	}
	if !modern.CanAccessFormalBanking(legacyPC) || !modern.CanAccessMobileWallet(legacyPC) {
		t.Fatal("expected legacy person to have formal banking & mobile wallet access")
	}

	unbanked := modern.PersonComponent{BankingTier: modern.BankingTierUnbanked}
	if modern.CanAccessFormalBanking(unbanked) || modern.CanAccessMobileWallet(unbanked) {
		t.Fatal("expected unbanked person blocked from formal & mobile rails")
	}
	mobile := modern.PersonComponent{BankingTier: modern.BankingTierMobileMoney}
	if modern.CanAccessFormalBanking(mobile) || !modern.CanAccessMobileWallet(mobile) {
		t.Fatal("expected mobile_money to allow mobile rail but block formal banking")
	}

	for _, tc := range []struct {
		in, want string
	}{
		{"unbanked", modern.BankingTierUnbanked},
		{"mobile", modern.BankingTierMobileMoney},
		{"formal", modern.BankingTierFormalBank},
		{"auto", ""},
	} {
		if got := modern.NormalizeBankingTier(tc.in); got != tc.want {
			t.Fatalf("NormalizeBankingTier(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	if modern.RemittanceFeeMultForBankingTier(modern.BankingTierUnbanked) <= 1.5 ||
		modern.RemittanceFeeMultForBankingTier(modern.BankingTierMobileMoney) >= 1.0 {
		t.Fatal("unexpected remittance fee multipliers across banking tiers")
	}

	for _, iso := range []string{"KEN", "BRA", "IND", "PHL", "SEN", "CHN", "USA", "NGA", "PAK", "MEX", "EGY", "ZZZ"} {
		prof := modern.CountryFinancialInclusionProfile(iso, "sub_saharan_africa", 0.45)
		if prof.MobileMoneyRate <= 0 || prof.PaymentRailTag == "" {
			t.Fatalf("invalid inclusion profile for %s: %+v", iso, prof)
		}
	}
	if p := modern.CountryFinancialInclusionProfile("KEN", "", 0.80); p.PaymentRailTag != modern.RailMPesa {
		t.Fatalf("expected KEN mpesa, got %+v", p)
	}
	if p := modern.CountryFinancialInclusionProfile("BRA", "", 0.85); p.PaymentRailTag != modern.RailPIX {
		t.Fatalf("expected BRA pix, got %+v", p)
	}
	if p := modern.CountryFinancialInclusionProfile("IND", "", 0.78); p.PaymentRailTag != modern.RailUPI {
		t.Fatalf("expected IND upi, got %+v", p)
	}

	// Unregistered birth never seeds formal_bank.
	rng := kernel.NewRNG(2180, 1)
	for i := range 20 {
		tier := modern.SeedInitialBankingTier(rng, 0.98, 0.50, "metro", "upper", false)
		if tier == modern.BankingTierFormalBank {
			t.Fatalf("iter %d: unregistered birth should not seed formal_bank", i)
		}
	}

	// HYSA yield tracks max(0, PolicyRate - spread).
	if r := modern.ComputeHYSAAccrualRate(0.05, false, 0.90); r <= 0.035 || r >= 0.05 {
		t.Fatalf("unexpected formal HYSA rate: %.4f", r)
	}
	if r := modern.ComputeHYSAAccrualRate(0.002, true, 0.40); r != 0 {
		t.Fatalf("expected 0 HYSA rate when policy < spread, got %.4f", r)
	}

	// Moneylender APR bounded in [24%, 120%] and max principal = 3x median wage.
	apr := modern.ComputeMoneylenderAPR(0.10, 480, modern.BankingTierUnbanked)
	if apr < 0.24 || apr > 1.20 {
		t.Fatalf("moneylender APR out of [0.24, 1.20]: %.3f", apr)
	}
	if maxP := modern.ComputeMoneylenderMaxPrincipal(300_000); maxP != 900_000 {
		t.Fatalf("expected max moneylender principal 900_000, got %d", maxP)
	}

	// Retail FX spread & capital controls.
	if bps := modern.ComputeRetailFXSpreadBps(0.15, 0.50); bps < 120 || bps > 380 {
		t.Fatalf("retail FX spread bps out of range: %d", bps)
	}
	cc := modern.CountryComponent{CapitalControlRate: 0.20}
	if !modern.IsRetailFXCapitalControlled(cc, modern.MacroRegimeComponent{}, 1) {
		t.Fatal("expected capital controls >= 0.15 to block retail FX")
	}
	mr := modern.MacroRegimeComponent{ActiveShocks: []modern.ActiveMacroShock{{Kind: modern.ShockCurrencyCrisis, AffectedCountries: []kernel.EntityID{7}}}}
	if !modern.IsRetailFXCapitalControlled(modern.CountryComponent{}, mr, 7) {
		t.Fatal("expected ShockCurrencyCrisis to block retail FX")
	}
}

func TestV2180GarnishmentNamedBenefitsAndDividends(t *testing.T) {
	t.Parallel()

	med := kernel.Amount(500_000)
	highNet := kernel.Amount(1_000_000)

	// Country garnishment caps: DEU subsistence floor > RUS; RUS support up to 70%.
	usBank := modern.ComputeCountryWageGarnishment("USA", modern.GarnishKindBankruptcy, highNet, med)
	usSupp := modern.ComputeCountryWageGarnishment("USA", modern.GarnishKindChildSupport, highNet, med)
	deBank := modern.ComputeCountryWageGarnishment("DEU", modern.GarnishKindBankruptcy, highNet, med)
	jpBank := modern.ComputeCountryWageGarnishment("JPN", modern.GarnishKindBankruptcy, highNet, med)
	ruSupp := modern.ComputeCountryWageGarnishment("RUS", modern.GarnishKindChildSupport, highNet, med)
	if usSupp <= usBank || ruSupp <= deBank || jpBank <= 0 {
		t.Fatalf("unexpected country garnishment ordering: usB=%d usS=%d deB=%d jpB=%d ruS=%d", usBank, usSupp, deBank, jpBank, ruSupp)
	}

	// Named country child benefits across all 11 target countries + fallback.
	for _, iso := range []string{"BRA", "PAK", "GBR", "JPN", "KOR", "DEU", "FRA", "RUS", "CAN", "USA", "IND", "SWE"} {
		spec := modern.LookupNamedChildBenefit(iso, modern.WelfareStrongNordicEU)
		if spec.ProgramID == "" || spec.NameKey == "" {
			t.Fatalf("missing child benefit spec for %s", iso)
		}
		amt := modern.ComputeNamedChildBenefitMonthly(spec, 2, 200_000, med, 0.35)
		if amt <= 0 {
			t.Fatalf("expected positive child benefit for %s, got %d", iso, amt)
		}
	}

	// Named country disability benefits including PAK PBM / Special Persons Stipend.
	for _, iso := range []string{"BRA", "PAK", "GBR", "JPN", "KOR", "USA", "IND", "DEU", "FRA"} {
		spec := modern.LookupNamedDisabilityBenefit(iso, modern.WelfareModerateOECD)
		if spec.ProgramID == "" || spec.NameKey == "" {
			t.Fatalf("missing disability benefit spec for %s", iso)
		}
		amt := modern.ComputeNamedDisabilityBenefitMonthly(spec, 100_000, med)
		if amt <= 0 {
			t.Fatalf("expected positive disability benefit for %s, got %d", iso, amt)
		}
	}

	hc := &modern.HealthComponent{Chronics: []modern.ChronicCondition{{Kind: "copd", Stage: "uncontrolled", Severity: 0.7}}}
	if !modern.IsEligibleForDisabilityBenefit(nil, hc) {
		t.Fatal("expected uncontrolled chronic condition eligible for disability benefit")
	}
	if modern.IsEligibleForDisabilityBenefit(nil, &modern.HealthComponent{}) {
		t.Fatal("expected healthy person ineligible for disability benefit")
	}

	// Alaska PFD & sovereign dividends.
	if !modern.IsAlaskaPFDResident("world:city:usa_anchorage", modern.CityComponent{AdminRegion: "Alaska"}, "USA") {
		t.Fatal("expected Anchorage/Alaska detected for PFD")
	}
	if pfd := modern.ComputeAlaskaPFDAnnualAmount(1.10, 1.0, true, 0.02); pfd <= 160_000 {
		t.Fatalf("expected energy-boosted CPI-scaled Alaska PFD > $1600, got %d", pfd)
	}
	for _, iso := range []string{"NOR", "ARE", "QAT"} {
		amt, key := modern.ComputeSovereignCitizenDividendAnnual(iso, true, med, true)
		if amt <= 0 || key == "" {
			t.Fatalf("expected sovereign dividend for %s, got %d %q", iso, amt, key)
		}
	}
	if modern.NormalizeFoundationGrantKind("clinic") != modern.FoundationGrantClinic {
		t.Fatal("expected clinic foundation grant kind")
	}
}

func TestV2180FirstPrinciplesMacroLeontiefDMPPoterbaAndHousing(t *testing.T) {
	t.Parallel()

	// Historical regimes: 1970s stagflation high CPI, 2008 GFC negative equity drift, 2029 neutral.
	ov70 := modern.HistoricalMacroOverlay(1975, 1960)
	ov08 := modern.HistoricalMacroOverlay(2008, 1980)
	ov29 := modern.HistoricalMacroOverlay(2029, 1980)
	if ov70.CPIAnnualDelta <= 0.03 || ov08.EquityAnnualDelta >= -0.05 || ov08.VolatilityMult <= 1.5 {
		t.Fatalf("unexpected historical regime overlays: 70s=%+v 08=%+v", ov70, ov08)
	}
	if ov29.GDPAnnualDelta != 0 || ov29.EquityAnnualDelta != 0 || ov29.VolatilityMult != 1.0 {
		t.Fatalf("expected neutral overlay past 2028, got %+v", ov29)
	}

	// Leontief 8x8 matrix: spectral radius bound <= 0.65 and L*(I-A) == I.
	rho := modern.LeontiefSpectralRadiusUpperBound(modern.DefaultLeontiefA)
	if rho > 0.65 {
		t.Fatalf("Leontief spectral radius upper bound %.3f > 0.65", rho)
	}
	inv := modern.LeontiefInverse()
	for i := range 8 {
		for j := range 8 {
			sum := 0.0
			for k := range 8 {
				ia := -modern.DefaultLeontiefA[i][k]
				if i == k {
					ia += 1.0
				}
				sum += ia * inv[k][j]
			}
			want := 0.0
			if i == j {
				want = 1.0
			}
			if math.Abs(sum-want) > 1e-9 {
				t.Fatalf("(I-A)*L[%d][%d] = %v, want %v", i, j, sum, want)
			}
		}
	}
	shocks := modern.PropagateLeontiefSectorShocks(true, false, true, true, false, true, 0.03, [8]float64{0.02})
	if shocks[2] >= 0 || shocks[3] >= 0 {
		t.Fatalf("expected finance & real_estate negative under credit+housing bust, got %+v", shocks)
	}

	// DMP labor matching: lower unemployment -> tighter market -> higher f(theta) & Nash wage mult.
	tight := modern.ComputeDMPLaborMetrics(0.03, 0.05, 0.03, 1.0)
	slack := modern.ComputeDMPLaborMetrics(0.14, 0.05, -0.02, 1.0)
	if tight.Tightness <= slack.Tightness || tight.JobFindingRate <= slack.JobFindingRate || tight.NashWageMult <= slack.NashWageMult {
		t.Fatalf("DMP monotonicity failed: tight=%+v slack=%+v", tight, slack)
	}

	// Poterba user cost >= 0.025, Tobin's q, vacancy, distressed discount, Weibull hazard.
	if u := modern.ComputePoterbaUserCost(-0.05, 0.01, 0.01, 0.01, 0.05); u < 0.025 {
		t.Fatalf("Poterba user cost violated floor 0.025: %.4f", u)
	}
	starts := modern.ComputeTobinsQNewStarts(1.5, 1.0, 0.04, 2_000_000)
	if starts <= 0 {
		t.Fatalf("expected positive Tobin's-q starts, got %d", starts)
	}
	vac := modern.UpdateCityHousingVacancy(0.06, 0.12, 0.05, -0.01, starts*2, 2_000_000)
	if vac <= 0.06 {
		t.Fatalf("expected rising vacancy under high unemployment & supply, got %.4f", vac)
	}
	if modern.DistressedDiscountedPriceForCondition(10_000_000, 15.0) >= modern.DistressedDiscountedPriceForCondition(10_000_000, 75.0) {
		t.Fatal("expected lower condition property to have steeper distressed discount")
	}
	if modern.WeibullPropertyFailureProb(30, 120, 1.0) <= modern.WeibullPropertyFailureProb(85, 120, 1.0) {
		t.Fatal("expected Weibull failure hazard to increase monotonically with wear")
	}

	// Smooth FICO, WACC DCF, NIT BasicAid taper, Actuarial insurance, Engel baskets, OECD scale.
	if modern.SmoothCreditScoreRateSpread(550) <= modern.SmoothCreditScoreRateSpread(780) {
		t.Fatal("expected higher credit spread at lower FICO")
	}
	fc := modern.FirmComponent{Archetype: modern.BizArchetypeStandard}
	highRateMult := modern.ComputeWACCDCFMultipleBps(fc, 0.12, 0.02, 0.01, 0.04)
	lowRateMult := modern.ComputeWACCDCFMultipleBps(fc, 0.01, 0.02, 0.04, 0.005)
	if highRateMult >= lowRateMult {
		t.Fatalf("expected lower WACC DCF multiple at higher rates: high=%d low=%d", highRateMult, lowRateMult)
	}
	aidLow := modern.ComputeNITBasicAidMonthly(100_000, 100_000, 50_000, 500_000)
	aidMid := modern.ComputeNITBasicAidMonthly(100_000, 300_000, 50_000, 500_000)
	aidHigh := modern.ComputeNITBasicAidMonthly(100_000, 450_000, 50_000, 500_000)
	if aidLow <= aidMid || aidMid <= aidHigh || aidHigh != 0 {
		t.Fatalf("expected smooth NIT BasicAid taper: low=%d mid=%d high=%d", aidLow, aidMid, aidHigh)
	}

	quotes := modern.ComputeActuarialInsuranceQuotes(
		modern.CityComponent{SeismicAnnualProb: 0.08, FloodAnnualProb: 0.10, BuildingCodeResilience: 0.45},
		modern.CountryComponent{InsurancePenetration: 0.03, HealthcareOOPShare: 0.35, GDPPerCapitaUSD: 25_000},
		22, 1, false, 30_000_000, 400_000, 0,
	)
	if quotes.HomeRenterMonthly <= 0 || quotes.HealthMonthly <= 0 || quotes.AutoMonthly <= 0 {
		t.Fatalf("expected positive actuarial insurance quotes: %+v", quotes)
	}

	wPoor := modern.EngelWeightsForIncomeRatio(0.35)
	wRich := modern.EngelWeightsForIncomeRatio(4.00)
	if wPoor.Food <= wRich.Food || math.Abs(wPoor.Food+wPoor.Energy+wPoor.Transport+wPoor.Services-1.0) > 1e-6 {
		t.Fatalf("Engel basket weights invalid: poor=%+v rich=%+v", wPoor, wRich)
	}
	if mult := modern.ComputeEngelCostMultiplier(wPoor, true, true, false, true); mult <= 1.05 {
		t.Fatalf("expected Engel shock multiplier > 1.05, got %.3f", mult)
	}
	if sc := modern.OECDEquivalenceScale(1, 1, 1); math.Abs(sc-2.3) > 1e-9 {
		t.Fatalf("expected OECD scale 2.3, got %.3f", sc)
	}

	// Self-Build, Privatization, Shelter, Commute, Market-coupled Angel/LP & Host Offshore Yield.
	if tv := modern.ComputeSelfBuildTargetValue(300_000, "rural", 1.0); tv <= 0 || modern.ComputeSelfBuildStageCost(tv, 2) <= 0 {
		t.Fatal("invalid self-build valuation")
	}
	if modern.HistoricalPrivatizationKind("RUS", 1993, 1960, "metro") != "ussr_1991" {
		t.Fatal("expected 1991 USSR privatization eligible")
	}
	if modern.HistoricalPrivatizationKind("CHN", 1999, 1980, "urban") != "china_1998" {
		t.Fatal("expected 1998 China danwei privatization eligible")
	}
	hRough, fRough, _ := modern.ShelterStageModifiers(modern.ShelterRoughSleeping)
	hTrans, fTrans, _ := modern.ShelterStageModifiers(modern.ShelterTransitional)
	if hTrans >= hRough || fTrans >= fRough {
		t.Fatal("expected transitional housing milder than rough sleeping")
	}
	cStrike := modern.ComputeCommuteEffects(modern.CommuteTransit, modern.ZoneSuburb, true)
	cRemote := modern.ComputeCommuteEffects(modern.CommuteRemote, modern.ZoneDowntown, false)
	if cStrike.StressDelta <= cRemote.StressDelta {
		t.Fatal("expected transit strike suburb commute more stressful than remote")
	}
	if em := modern.PickOwnerHomeEmergency(kernel.NewRNG(42, 1)); em.Kind == "" || em.CostFracVal <= 0 {
		t.Fatalf("invalid owner home emergency: %+v", em)
	}
	if r := modern.OffshorePrivateBankYieldRateFromHost(0.05, 0.055, 50); r <= 0.04 || r > 0.095 {
		t.Fatalf("unexpected host-anchored offshore yield: %.4f", r)
	}
	_, _ = modern.RollAngelExitMultipleWithMarket(kernel.NewRNG(9, 1), 0.1, 0.1, 0.20, false)
	_, _ = modern.ComputeLPAnnualNAVAndDPIWithMarket(kernel.NewRNG(9, 1), modern.LPStrategyVCGrowth, 0.1, -0.20, true, 54, 72, 10_000_000, 0, 0)
	if modern.DeriveHousingOverburdenRentPressure(0.30) <= 1.0 || modern.DerivePovertyRiskMultiplier(0.40) <= 1.0 || modern.DeriveStrikeHazardMonthly(120, true) <= 0 {
		t.Fatal("unexpected dormant column multiplier outputs")
	}
	mM, dM := modern.DeriveMarriageDivorceRateMults(8.0, 2.5)
	if mM <= 1.0 || dM <= 1.0 {
		t.Fatalf("expected elevated marriage/divorce mults, got %.2f / %.2f", mM, dM)
	}
	// Cover remaining historical decades, regions, garnish kinds, commute modes, self-build bounds, and foundation grants.
	for _, yr := range []int{1965, 1975, 1981, 1986, 1995, 2001, 2005, 2008, 2015, 2021, 2025, 2027} {
		ov := modern.HistoricalMacroOverlay(yr, 1960)
		if ov.VolatilityMult <= 0 {
			t.Fatalf("invalid volMult for year %d", yr)
		}
	}
	for _, reg := range []string{"sub_saharan_africa", "south_southeast_asia", "latin_america", "mena_central_asia", "europe"} {
		_ = modern.CountryFinancialInclusionProfile("XXX", reg, 0.55)
	}
	for _, iso := range []string{"USA", "DEU", "JPN", "RUS", "FRA", "BRA", "XXX"} {
		_ = modern.ComputeCountryWageGarnishment(iso, modern.GarnishKindBankruptcy, 900_000, 400_000)
		_ = modern.ComputeCountryWageGarnishment(iso, modern.GarnishKindUnsecured, 900_000, 400_000)
		_ = modern.ComputeCountryWageGarnishment(iso, modern.GarnishKindChildSupport, 900_000, 400_000)
	}
	for _, mode := range []string{modern.CommuteWalk, modern.CommuteTransit, modern.CommuteCar, modern.CommuteRemote, "unknown"} {
		_ = modern.ComputeCommuteEffects(mode, modern.ZoneDowntown, false)
		_ = modern.ComputeCommuteEffects(mode, modern.ZoneSuburb, true)
	}
	_ = modern.SelfBuildStageInfo(0)
	_ = modern.SelfBuildStageInfo(99)
	for _, tier := range []string{"rural", "peri_urban", "urban", "metro", ""} {
		_ = modern.ComputeSelfBuildTargetValue(250_000, tier, 1.0)
	}
	for _, g := range []string{"scholarship", "clinic", "civic", "other"} {
		_ = modern.NormalizeFoundationGrantKind(g)
	}
	for _, ls := range []string{modern.LifestyleFrugal, modern.LifestyleModest, modern.LifestyleComfortable, modern.LifestyleLuxury, modern.LifestyleUltra} {
		_ = modern.SmoothChildUpkeepFraction(96, ls, 1.1)
	}
	for _, sh := range []string{modern.ShelterRoughSleeping, modern.ShelterPublic, modern.ShelterTransitional} {
		_, _, _ = modern.ShelterStageModifiers(sh)
	}
	_ = modern.ContinuousFICOScoreStep(600, 0.85, 1, 12, true)
	_ = modern.ContinuousFICOScoreStep(846, 0.05, 3, 36, false)
	_ = modern.SectorIndex("unknown")
	_ = modern.AssetClassAnnualERP(modern.AssetClassBalancedFund)
	_ = modern.AssetClassAnnualERP(modern.AssetClassTargetDate)
	_ = modern.AssetClassAnnualERP(modern.AssetClassREIT)
	_ = modern.AssetClassAnnualERP(modern.AssetClassCompanyStock)
}
