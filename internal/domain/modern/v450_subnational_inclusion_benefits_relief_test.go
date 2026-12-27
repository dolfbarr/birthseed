package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestV450SubnationalInclusionBenefitsAndRelief(t *testing.T) {
	t.Parallel()

	// subnational_v2150.go
	if ResolveSubnationalCityProfile("modern:city:kochi", "IND", 600_000).AdminRegion != "Kerala" {
		t.Fatal("Kochi subnational override failed")
	}
	for _, pop := range []int64{5_000_000, 800_000, 200_000, 20_000} {
		p := ResolveSubnationalCityProfile("modern:city:custom", "USA", pop)
		if p.SettlementTier == "" || p.LiteracyMult <= 0 {
			t.Fatalf("fallback subnational profile failed for pop %d", pop)
		}
	}
	leAus := SubnationalStructuralLEDelta(CityComponent{SubnationalLEDeltaYears: 1.0}, PersonComponent{
		Heritage: []HeritageShare{{EthnicityID: "aboriginal_australian", WeightBPS: 5000}},
	}, "AUS")
	leTwn := SubnationalStructuralLEDelta(CityComponent{SubnationalLEDeltaYears: 1.0}, PersonComponent{
		Heritage: []HeritageShare{{EthnicityID: "taiwanese_indigenous", WeightBPS: 5000}},
	}, "TWN")
	if leAus >= 0 || leTwn >= 0 {
		t.Fatalf("structural LE delta failed: aus=%f twn=%f", leAus, leTwn)
	}
	rng := kernel.NewRNG(4520, 1)
	for _, tc := range []struct{ iso, reg string }{
		{"IND", "Kerala"},
		{"IND", "Bihar"},
		{"IND", "Delhi"},
		{"NPL", "Bagmati"},
		{"ZAF", "Western Cape"},
		{"ZAF", "Gauteng"},
		{"BRA", "Sao Paulo"},
		{"BRA", "Bahia"},
		{"USA", "NY"},
	} {
		s0 := SampleSocialStratum(tc.iso, tc.reg, nil)
		s1 := SampleSocialStratum(tc.iso, tc.reg, rng)
		if tc.iso == "USA" && (s0 != "" || s1 != "") {
			t.Fatal("USA should have empty social stratum")
		}
		if tc.iso != "USA" && (s0 == "" || s1 == "") {
			t.Fatalf("empty stratum for %s/%s", tc.iso, tc.reg)
		}
	}
	if AffirmativeActionQuotaLogBonus("IND", StratumINDOBC, "public_uni") != 0.22 ||
		AffirmativeActionQuotaLogBonus("IND", StratumINDSC, "civil_service") != 0.32 ||
		AffirmativeActionQuotaLogBonus("IND", StratumINDST, "public_uni") != 0.36 ||
		AffirmativeActionQuotaLogBonus("BRA", StratumBRAPreta, "public_uni") != 0.30 ||
		AffirmativeActionQuotaLogBonus("ZAF", StratumZAFBlackAfrican, "civil_service") != 0.20 ||
		AffirmativeActionQuotaLogBonus("USA", "any", "public_uni") != 0 {
		t.Fatal("AffirmativeActionQuotaLogBonus mismatch")
	}
	for i := 0; i < 40; i++ {
		_ = SampleTraditionalLivelihood("IND", SettlementRural, StratumINDST, []HeritageShare{{EthnicityID: "gond", WeightBPS: 5000}}, rng)
		_ = SampleTraditionalLivelihood("MNG", SettlementUrban, "", nil, rng)
		_ = SampleTraditionalLivelihood("NOR", SettlementRural, "", []HeritageShare{{EthnicityID: "sami", WeightBPS: 5000}}, rng)
	}
	if _, ok := LookupTraditionalLivelihood(LivelihoodJejuHaenyeo); !ok {
		t.Fatal("LookupTraditionalLivelihood failed")
	}
	if _, ok := LookupTraditionalLivelihood("bogus"); ok {
		t.Fatal("bogus livelihood must fail")
	}
	if NormalizeTraditionalLivelihood("haenyeo") != LivelihoodJejuHaenyeo ||
		NormalizeTraditionalLivelihood(LivelihoodSamiReindeer) != LivelihoodSamiReindeer ||
		NormalizeTraditionalLivelihood("") != "" ||
		NormalizeTraditionalLivelihood("unknown") != "" {
		t.Fatal("NormalizeTraditionalLivelihood mismatch")
	}
	dias := MatchingDiasporaNetworks([]HeritageShare{
		{EthnicityID: "ashkenazi_jewish", WeightBPS: 4000},
		{EthnicityID: "roma", WeightBPS: 3000},
		{EthnicityID: "armenian", WeightBPS: 3000},
	})
	if len(dias) != 3 {
		t.Fatalf("MatchingDiasporaNetworks len=%d want 3: %v", len(dias), dias)
	}

	// inclusion_v2180.go
	if EffectiveBankingTier(PersonComponent{}) != BankingTierFormalBank ||
		EffectiveBankingTier(PersonComponent{BankingTier: BankingTierUnbanked}) != BankingTierUnbanked ||
		EffectiveBankingTier(PersonComponent{BankingTier: BankingTierMobileMoney}) != BankingTierMobileMoney {
		t.Fatal("EffectiveBankingTier mismatch")
	}
	if NormalizeBankingTier("mobile") != BankingTierMobileMoney || NormalizeBankingTier("banked") != BankingTierFormalBank ||
		NormalizeBankingTier("unbanked") != BankingTierUnbanked || NormalizeBankingTier("auto") != "" {
		t.Fatal("NormalizeBankingTier mismatch")
	}
	if !CanAccessFormalBanking(PersonComponent{}) || CanAccessFormalBanking(PersonComponent{BankingTier: BankingTierUnbanked}) ||
		!CanAccessMobileWallet(PersonComponent{BankingTier: BankingTierMobileMoney}) || CanAccessMobileWallet(PersonComponent{BankingTier: BankingTierUnbanked}) {
		t.Fatal("banking access helpers failed")
	}
	if RemittanceFeeMultForBankingTier(BankingTierUnbanked) != 1.85 || RemittanceFeeMultForBankingTier(BankingTierMobileMoney) != 0.75 || RemittanceFeeMultForBankingTier(BankingTierFormalBank) != 1.0 {
		t.Fatal("RemittanceFeeMultForBankingTier mismatch")
	}
	for _, tc := range []struct{ iso, reg string }{
		{"KEN", ""},
		{"TZA", ""},
		{"UGA", ""},
		{"GHA", ""},
		{"RWA", ""},
		{"ETH", ""},
		{"SEN", ""},
		{"NGA", ""},
		{"ZAF", ""},
		{"BRA", ""},
		{"IND", ""},
		{"PHL", ""},
		{"CHN", ""},
		{"BGD", ""},
		{"PAK", ""},
		{"IDN", ""},
		{"MEX", ""},
		{"EGY", ""},
		{"ZZZ", "sub_saharan_africa"},
		{"ZZZ", "south_southeast_asia"},
		{"ZZZ", "latin_america"},
		{"ZZZ", "mena_central_asia"},
		{"ZZZ", "europe"},
	} {
		p := CountryFinancialInclusionProfile(tc.iso, tc.reg, 0.50)
		if p.PaymentRailTag == "" || p.MobileMoneyRate <= 0 {
			t.Fatalf("CountryFinancialInclusionProfile(%s,%s) invalid: %+v", tc.iso, tc.reg, p)
		}
	}
	for _, st := range []string{"rural", "peri_urban", "metro"} {
		for _, ss := range []string{"elite", "upper_middle", "poor"} {
			_ = SeedInitialBankingTier(rng, 0, 0.5, st, ss, true)
			_ = SeedInitialBankingTier(rng, 0.4, 0.5, st, ss, false)
		}
	}
	if ComputeHYSAAccrualRate(0.05, true, 0.40) <= 0 || ComputeHYSAAccrualRate(0.001, true, 0.40) != 0 || ComputeHYSAAccrualRate(0.40, false, 0.90) != 0.22 {
		t.Fatal("ComputeHYSAAccrualRate bounds failed")
	}
	if ComputeMoneylenderAPR(0.10, 500, BankingTierUnbanked) <= ComputeMoneylenderAPR(0.02, 750, BankingTierFormalBank) ||
		ComputeMoneylenderMaxPrincipal(0) != 150_000 || ComputeMoneylenderMaxPrincipal(100_000) != 300_000 ||
		ComputeRetailFXSpreadBps(0.10, 0.40) <= ComputeRetailFXSpreadBps(0.02, 0.90) {
		t.Fatal("moneylender/retail FX helpers failed")
	}
	if !IsRetailFXCapitalControlled(CountryComponent{CapitalControlRate: 0.20}, MacroRegimeComponent{}, 1) ||
		!IsRetailFXCapitalControlled(CountryComponent{}, MacroRegimeComponent{ActiveShocks: []ActiveMacroShock{{Kind: ShockCurrencyCrisis}}}, 1) ||
		!IsRetailFXCapitalControlled(CountryComponent{}, MacroRegimeComponent{ActiveShocks: []ActiveMacroShock{{Kind: ShockSovereignHaircut}}}, 1) ||
		IsRetailFXCapitalControlled(CountryComponent{}, MacroRegimeComponent{}, 1) {
		t.Fatal("IsRetailFXCapitalControlled mismatch")
	}

	// benefits_v2180.go
	if ComputeCountryWageGarnishment("USA", GarnishKindBankruptcy, 0, 400_000) != 0 {
		t.Fatal("zero salary garnishment must be 0")
	}
	for _, iso := range []string{"USA", "DEU", "JPN", "RUS", "FRA", "BRA", "KEN"} {
		for _, kind := range []string{GarnishKindBankruptcy, GarnishKindUnsecured, GarnishKindChildSupport} {
			g := ComputeCountryWageGarnishment(iso, kind, 800_000, 400_000)
			if g <= 0 {
				t.Fatalf("expected positive garnishment for %s/%s", iso, kind)
			}
		}
	}
	for _, iso := range []string{"BRA", "PAK", "GBR", "JPN", "KOR", "DEU", "FRA", "RUS", "CAN", "USA", "IND", "SWE", "KEN"} {
		cb := LookupNamedChildBenefit(iso, WelfareStrongNordicEU)
		db := LookupNamedDisabilityBenefit(iso, WelfareModerateOECD)
		_ = ComputeNamedChildBenefitMonthly(cb, 3, 200_000, 400_000, 0.25)
		_ = ComputeNamedChildBenefitMonthly(cb, 8, 450_000, 400_000, 0.25)
		_ = ComputeNamedChildBenefitMonthly(cb, 2, 5_000_000, 400_000, 0.25)
		_ = ComputeNamedDisabilityBenefitMonthly(db, 200_000, 400_000)
		_ = ComputeNamedDisabilityBenefitMonthly(db, 450_000, 400_000)
		_ = ComputeNamedDisabilityBenefitMonthly(db, 5_000_000, 400_000)
	}
	if LookupNamedChildBenefit("ZZZ", WelfareMinimalInformal).ProgramID != "generic_child_allowance" ||
		LookupNamedDisabilityBenefit("ZZZ", WelfareMinimalInformal).ProgramID != "" {
		t.Fatal("minimal informal welfare fallback mismatch")
	}
	if IsEligibleForDisabilityBenefit(nil, nil) ||
		!IsEligibleForDisabilityBenefit([]string{CongLame}, nil) ||
		!IsEligibleForDisabilityBenefit(nil, &HealthComponent{Injury: &InjuryCondition{Severity: "severe"}}) ||
		!IsEligibleForDisabilityBenefit(nil, &HealthComponent{Chronics: []ChronicCondition{{Severity: 0.7}}}) ||
		!IsEligibleForDisabilityBenefit(nil, &HealthComponent{ElderAutonomy: &ElderAutonomyState{MobilityTier: MobilityAssisted}}) {
		t.Fatal("IsEligibleForDisabilityBenefit mismatch")
	}
	if !IsAlaskaPFDResident("modern:city:anchorage", CityComponent{AdminRegion: "Alaska"}, "USA") ||
		IsAlaskaPFDResident("modern:city:anchorage", CityComponent{}, "CAN") {
		t.Fatal("IsAlaskaPFDResident mismatch")
	}
	if ComputeAlaskaPFDAnnualAmount(1.1, 1.0, true, 0.03) <= ComputeAlaskaPFDAnnualAmount(1.0, 1.0, false, 0.0) {
		t.Fatal("Alaska PFD energy shock + CPI should raise amount")
	}
	for _, iso := range []string{"ARE", "QAT", "NOR", "USA"} {
		amt, key := ComputeSovereignCitizenDividendAnnual(iso, true, 400_000, true)
		if iso == "USA" && (amt != 0 || key != "") {
			t.Fatal("USA should have no sovereign citizen dividend")
		}
		if iso != "USA" && (amt <= 0 || key == "") {
			t.Fatalf("expected sovereign dividend for %s", iso)
		}
	}
	if amt, _ := ComputeSovereignCitizenDividendAnnual("NOR", false, 400_000, false); amt != 0 {
		t.Fatal("non-citizen must not receive sovereign dividend")
	}
	for _, k := range []string{"education", "health", "arts", "unknown"} {
		if NormalizeFoundationGrantKind(k) == "" {
			t.Fatalf("empty grant kind for %s", k)
		}
	}

	// stress_relief.go
	pb := PassiveStressBuffer{PartnerAtten: 0.1, SocialAtten: 0.1, HobbyAtten: 0.1, PetAtten: 0.1, MainEffectSum: 2.0}
	if pb.BufferMult() != MinStressorBufferMult || pb.CappedMainEffect() != MaxMonthlyPassiveMainEffect {
		t.Fatal("PassiveStressBuffer caps failed")
	}
	if DiminishingReturnsFactor(0, 0.5, 1.25, 0.15) != 1.0 || DiminishingReturnsFactor(5, 0.5, 0, 0) >= 1.0 {
		t.Fatal("DiminishingReturnsFactor mismatch")
	}
	er := ComputeEffectiveRelief(ReliefEventShock{Channel: "spa", ImmediateDelta: -12, AfterglowPeak: -6}, 2.0, 8.0, 15.0)
	if er.AppliedImmediate < -2.0 || er.AppliedAfterglow >= 0 {
		t.Fatalf("ComputeEffectiveRelief cap failed: %+v", er)
	}
	glows := UpsertAfterglow(nil, ActiveAfterglow{ID: "g1", CurrentOffset: -10, HalfLifeMonths: 0, ExpiresAt: 50})
	glows = UpsertAfterglow(glows, ActiveAfterglow{ID: "g2", CurrentOffset: -12, HalfLifeMonths: 2, ExpiresAt: 10})
	glows = UpsertAfterglow(glows, ActiveAfterglow{ID: "g3", CurrentOffset: -0.2, HalfLifeMonths: 2, ExpiresAt: 50})
	kept, netGlow := DecayAfterglows(glows, 10)
	if len(kept) != 1 || netGlow >= 0 {
		t.Fatalf("DecayAfterglows failed: kept=%+v net=%f", kept, netGlow)
	}
	usage, prev := IncrementReliefUsage(nil, "spa")
	usage, prev2 := IncrementReliefUsage(usage, "spa")
	usage, _ = IncrementReliefUsage(usage, "walk")
	if prev != 0 || prev2 != 1.0 || ChannelLoad(usage, "spa") != 2.0 || ChannelLoad(usage, "missing") != 0 {
		t.Fatal("relief usage tracking failed")
	}
	if DecayReliefUsage(usage, 0) != nil || len(DecayReliefUsage(usage, 0.01)) != 0 || len(DecayReliefUsage(usage, 0.5)) != 2 {
		t.Fatal("DecayReliefUsage failed")
	}
	if EffectiveStressRecoverMult(DefaultInnateAttributes(), nil,
		[]string{EarnedDisciplined, EarnedAthletic, EarnedResilient, EarnedAnxious},
		[]string{CopingJournaling, CopingExerciseOutlet, CopingConfidant, CopingWorkaholicNumbing, CopingSubstanceUse, CopingCynicalDetachment}) <= 0 {
		t.Fatal("EffectiveStressRecoverMult invalid")
	}
	_ = TraitStressAttenuation([]string{EarnedDisciplined, EarnedAthletic, EarnedResilient, EarnedAnxious},
		[]string{CopingJournaling, CopingExerciseOutlet, CopingConfidant, CopingWorkaholicNumbing, CopingCynicalDetachment}, true)
	for _, sh := range []ReliefEventShock{
		ReliefShockMarriage(false), ReliefShockMarriage(true),
		ReliefShockChildBirth(1), ReliefShockChildBirth(3),
		ReliefShockReEmployment(6, false), ReliefShockReEmployment(20, false), ReliefShockReEmployment(-1, false), ReliefShockReEmployment(0, true),
		ReliefShockPromotion(), ReliefShockDegreeGraduated(DegreeBachelors), ReliefShockDegreeGraduated(DegreeMasters), ReliefShockDegreeGraduated(DegreePhD),
		ReliefShockDebtPaidOff("student"), ReliefShockDebtPaidOff("mortgage"),
		ReliefShockBizProfitMilestone(), ReliefShockBizSuccessfulExit(false), ReliefShockBizSuccessfulExit(true),
		ReliefShockTrialAcquittal(), ReliefShockTrustUnlocked(),
	} {
		if sh.ImmediateDelta >= 0 || sh.ID == "" {
			t.Fatalf("invalid relief shock: %+v", sh)
		}
	}
}
