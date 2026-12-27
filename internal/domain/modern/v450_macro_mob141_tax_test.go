package modern

import (
	"math"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450MacroFirstPrinciplesV2180FullCoverage(t *testing.T) {
	t.Parallel()

	// HistoricalMacroOverlay across every historical era + 2026..2028 taper + post-2026 startYear.
	if ov := HistoricalMacroOverlay(2026, 2026); ov.VolatilityMult != 1.0 || ov.RegimeTag != "" {
		t.Fatalf("2026 startYear must be neutral: %+v", ov)
	}
	for _, yr := range []int{1965, 1974, 1981, 1986, 1995, 2001, 2005, 2008, 2015, 2021, 2025, 2026, 2027, 2028} {
		ov := HistoricalMacroOverlay(yr, 1960)
		if ov.RegimeTag == "" || ov.VolatilityMult <= 0 {
			t.Fatalf("HistoricalMacroOverlay(%d) invalid: %+v", yr, ov)
		}
	}

	// Leontief I-O matrix: SectorIndex, spectral radius, singular fallback, inverse, shock propagation.
	if SectorIndex("tech") != 0 || SectorIndex("unknown") != -1 {
		t.Fatal("SectorIndex mismatch")
	}
	if rho := LeontiefSpectralRadiusUpperBound(DefaultLeontiefA); rho <= 0 || rho >= 0.65 {
		t.Fatalf("Leontief spectral radius upper bound = %f, want in (0, 0.65)", rho)
	}
	// Singular matrix (I - I = 0) triggers identity fallback.
	var identityA [8][8]float64
	for i := range 8 {
		identityA[i][i] = 1.0
	}
	fb := MustInvertLeontief(identityA)
	if fb[0][0] != 1.0 || fb[0][1] != 0.0 {
		t.Fatal("singular Leontief fallback did not return identity")
	}
	inv := LeontiefInverse()
	if inv[0][0] <= 1.0 {
		t.Fatalf("Leontief diagonal must exceed 1.0, got %f", inv[0][0])
	}
	shExp := PropagateLeontiefSectorShocks(true, true, true, true, true, false, 0.01, [8]float64{0.03})
	shImp := PropagateLeontiefSectorShocks(true, false, false, false, false, true, 0, [8]float64{})
	if shExp[1] <= shImp[1] || shExp[3] <= shImp[3] {
		t.Fatalf("Leontief propagation direction wrong: exp=%v imp=%v", shExp, shImp)
	}

	// DMP labor, Poterba user cost, Tobin's q starts, vacancy, distressed discount, Weibull failure.
	dmp := ComputeDMPLaborMetrics(0.0, 0.0, 0.02, 1.2)
	if dmp.Tightness < 0.25 || dmp.JobFindingRate < 0.06 || dmp.VacancyFill < 0.10 || dmp.NashWageMult < 0.88 {
		t.Fatalf("ComputeDMPLaborMetrics invalid: %+v", dmp)
	}
	if u := ComputePoterbaUserCost(0.02, 0.01, 0.015, 0.02, 0.03); u < 0.025 || u > 0.16 {
		t.Fatalf("Poterba user cost out of bounds: %f", u)
	}
	if ComputeTobinsQNewStarts(0, 0, 0.06, 1_000_000) <= 0 {
		t.Fatal("ComputeTobinsQNewStarts zero-index fallback failed")
	}
	if v := UpdateCityHousingVacancy(0, 0.08, 0.05, -0.02, 500, 1_000_000); v < 0.015 || v > 0.22 {
		t.Fatalf("UpdateCityHousingVacancy out of bounds: %f", v)
	}
	if DistressedDiscountedPriceForCondition(0, 38) != 0 || DistressedDiscountedPriceForCondition(1_000_000, 38) <= 0 {
		t.Fatal("DistressedDiscountedPriceForCondition failed")
	}
	if WeibullPropertyFailureProb(99, 10, 1.0) != 0.001 || WeibullPropertyFailureProb(40, 120, 0) <= 0.001 {
		t.Fatal("WeibullPropertyFailureProb mismatch")
	}

	// Continuous FICO, smooth spread, WACC DCF, NIT BasicAid, Actuarial Insurance, Engel, OECD scale, smooth child upkeep, country multipliers.
	sUp := ContinuousFICOScoreStep(0, 0.15, 2, 30, false)
	sDn := ContinuousFICOScoreStep(750, 0.90, 0, 2, true)
	if sUp <= 660 || sDn >= 750 {
		t.Fatalf("ContinuousFICOScoreStep direction wrong: up=%f dn=%f", sUp, sDn)
	}
	if SmoothCreditScoreRateSpread(800) >= SmoothCreditScoreRateSpread(500) {
		t.Fatal("SmoothCreditScoreRateSpread monotonicity failed")
	}
	if ComputeWACCDCFMultipleBps(FirmComponent{}, 0.20, 0.0, -0.02, 0.08) < 22_000 {
		t.Fatal("WACC DCF floor failed")
	}
	if ComputeNITBasicAidMonthly(0, 100, 100, 100) != 0 ||
		ComputeNITBasicAidMonthly(100_000, 0, 0, 200_000) != 100_000 ||
		ComputeNITBasicAidMonthly(100_000, 50_000, 300_000, 200_000) >= 100_000 ||
		ComputeNITBasicAidMonthly(100_000, 200_000, 0, 200_000) != 0 {
		t.Fatal("ComputeNITBasicAidMonthly taper failed")
	}
	q1 := ComputeActuarialInsuranceQuotes(CityComponent{SeismicAnnualProb: 0.05, BuildingCodeResilience: 0.8}, CountryComponent{GDPPerCapitaUSD: 50_000}, 20, 1, true, 0, 400_000, 0)
	q2 := ComputeActuarialInsuranceQuotes(CityComponent{FloodAnnualProb: 0.10, BuildingCodeResilience: 0.3}, CountryComponent{InsurancePenetration: 0.09, HealthcareOOPShare: 0.40}, 78, 2, false, 10_000_000, 400_000, 18)
	if q1.HomeRenterMonthly <= 0 || q1.HealthMonthly <= 0 || q1.AutoMonthly <= 0 || q2.AutoMonthly <= 0 {
		t.Fatalf("ComputeActuarialInsuranceQuotes invalid: q1=%+v q2=%+v", q1, q2)
	}
	w := EngelWeightsForIncomeRatio(0.4)
	if math.Abs(w.Food+w.Energy+w.Transport+w.Services-1.0) > 1e-9 {
		t.Fatalf("Engel weights do not sum to 1: %+v", w)
	}
	if ComputeEngelCostMultiplier(w, true, true, true, true) <= 1.0 ||
		ComputeEngelCostMultiplier(w, true, false, false, false) <= ComputeEngelCostMultiplier(w, true, false, true, false) {
		t.Fatal("ComputeEngelCostMultiplier mismatch")
	}
	if OECDEquivalenceScale(-1, -1, -1) != 1.0 || math.Abs(OECDEquivalenceScale(1, 2, 1)-2.6) > 1e-9 {
		t.Fatal("OECDEquivalenceScale mismatch")
	}
	for _, tier := range []string{LifestyleFrugal, LifestyleModest, LifestyleComfortable, LifestyleLuxury, LifestyleUltra} {
		if SmoothChildUpkeepFraction(18, tier, 0) <= 0 {
			t.Fatalf("SmoothChildUpkeepFraction failed for %s", tier)
		}
	}
	if DeriveHousingOverburdenRentPressure(0) != 1.0 || DeriveHousingOverburdenRentPressure(0.35) <= 1.0 ||
		DerivePovertyRiskMultiplier(0) != 1.0 || DerivePovertyRiskMultiplier(0.40) <= 1.0 ||
		DeriveStrikeHazardMonthly(50, true) <= DeriveStrikeHazardMonthly(50, false) {
		t.Fatal("country empirical multipliers failed")
	}
	m0, d0 := DeriveMarriageDivorceRateMults(0, 0)
	m1, d1 := DeriveMarriageDivorceRateMults(7.0, 2.5)
	if m0 != 1.0 || d0 != 1.0 || m1 <= 1.0 || d1 <= 1.0 {
		t.Fatalf("DeriveMarriageDivorceRateMults mismatch: (%f,%f) (%f,%f)", m0, d0, m1, d1)
	}
}

func TestV450MobilityV141AndTaxProjectionFullCoverage(t *testing.T) {
	t.Parallel()

	// mobility_v141.go
	for _, tc := range []struct{ iso, tier string }{
		{"USA", DegreeBachelors},
		{"GBR", DegreeVocational},
		{"GBR", DegreePhD},
		{"DEU", DegreeMasters},
		{"CAN", DegreeBachelors},
		{"AUS", DegreePhD},
		{"AUS", DegreeVocational},
		{"FRA", DegreeMasters},
		{"JPN", DegreeBachelors},
		{"POL", DegreeBachelors},
		{"BRA", DegreeBachelors},
	} {
		p := StudentWorkPolicyForISO(tc.iso, tc.tier)
		if p.PartTimeFraction <= 0 || PostStudyWorkMonthsFor(tc.iso, tc.tier, "cs_ict") <= 0 || PostStudyWorkMonthsFor(tc.iso, tc.tier, "history") <= 0 {
			t.Fatalf("StudentWorkPolicyForISO(%s,%s) failed: %+v", tc.iso, tc.tier, p)
		}
	}
	if !IsSTEMMajor("cs_ict") || !IsSTEMMajor("bio_science") || IsSTEMMajor("history") {
		t.Fatal("IsSTEMMajor mismatch")
	}
	for _, iso := range []string{"DEU", "FRA", "NOR", "CAN", "GBR", "USA", "BRA"} {
		if IntlTuitionMultForISO(iso, "JPN") < 1.0 {
			t.Fatalf("IntlTuitionMultForISO(%s) < 1", iso)
		}
	}
	if IntlTuitionMultForISO("DEU", "FRA") != 1.0 || IntlTuitionMultForISO("USA", "USA") != 1.0 {
		t.Fatal("same-country/bloc tuition mult must be 1.0")
	}
	if ok, lang := MeetsStudyAbroadLanguageGate(map[string]float64{LangGerman: 65}, "DEU"); !ok || lang != LangGerman {
		t.Fatalf("host B2 language gate failed: %v %q", ok, lang)
	}
	if ok, lang := MeetsStudyAbroadLanguageGate(map[string]float64{LangEnglish: 75}, "NLD"); !ok || lang != LangEnglish {
		t.Fatalf("English hub B2+ language gate failed: %v %q", ok, lang)
	}
	if ok, _ := MeetsStudyAbroadLanguageGate(map[string]float64{}, "JPN"); ok {
		t.Fatal("empty fluencies must fail study abroad language gate")
	}

	for pt := 1; pt <= 4; pt++ {
		res := ComputeStudentVisaOdds(StudentVisaOddsInput{
			TargetISO3: "USA", PassportTier: pt, FundsRatio: 2.0, Edu: 80,
			LegalStatus: LegalStatusIndicted, SanctionRisk: 0.40,
			CriminalRecord: []ConvictionRecord{{Class: "felony_property", ConvictedTick: 5}}, NowTick: 10,
		})
		if res.FinalOdds <= 0 || res.FinalOdds >= 1 {
			t.Fatalf("ComputeStudentVisaOdds tier %d invalid: %f", pt, res.FinalOdds)
		}
	}
	_ = ComputeStudentVisaOdds(StudentVisaOddsInput{TargetISO3: "USA", PassportTier: 2, Edu: 30, ComplianceRisk: 60})

	// WHVEligibilityFor every rejection & approval path.
	if WHVEligibilityFor("USA", "USA", 22, "", 6, nil).ReasonCode != "whv_same_country" ||
		WHVEligibilityFor("DEU", "FRA", 22, "", 6, nil).ReasonCode != "whv_free_move_held" ||
		WHVEligibilityFor("CAN", "AUS", 17, "", 6, nil).ReasonCode != "whv_age_under_18" ||
		WHVEligibilityFor("CAN", "AUS", 22, "", 6, []string{"AUS"}).ReasonCode != "whv_already_used" ||
		!WHVEligibilityFor("BRA", "USA", 22, DegreeBachelors, 6, nil).IsStudentSWT ||
		WHVEligibilityFor("NGA", "AUS", 25, "", 10, nil).ReasonCode != "whv_no_bilateral_treaty" ||
		WHVEligibilityFor("CAN", "AUS", 36, "", 10, nil).ReasonCode != "whv_age_exceeded" ||
		!WHVEligibilityFor("CAN", "AUS", 33, "", 10, nil).Eligible {
		t.Fatal("WHVEligibilityFor cases mismatch")
	}
	if !CanWorkOnSeasonalWHV("consumer", "", 1) || !CanWorkOnSeasonalWHV("other", "hospitality", 2) || CanWorkOnSeasonalWHV("finance", "finance", 3) {
		t.Fatal("CanWorkOnSeasonalWHV mismatch")
	}

	// CheckVisaJobRestrictions across citizen, bloc, no-visa, student campus-only / rung>2 / AUS PhD, WHV seasonal & 6m cap.
	pcStuUS := PersonComponent{ActiveVisas: []VisaRecord{{CountryISO3: "USA", Kind: VisaStudent}}}
	if ok, _, _, code := CheckVisaJobRestrictions(pcStuUS, "JPN", "USA", "finance", "finance", 3, 1, 10); ok || code != "student_visa_rung_limit" {
		t.Fatalf("student rung>2 got (%v,%q)", ok, code)
	}
	if ok, _, _, code := CheckVisaJobRestrictions(pcStuUS, "JPN", "USA", "finance", "finance", 1, 1, 10); ok || code != "student_visa_campus_only" {
		t.Fatalf("US student off-campus got (%v,%q)", ok, code)
	}
	if ok, sm, _, _ := CheckVisaJobRestrictions(pcStuUS, "JPN", "USA", "science", "science", 2, 1, 10); !ok || sm != 0.50 {
		t.Fatalf("US student on-campus got (%v,%f)", ok, sm)
	}
	pcPhDAUS := PersonComponent{EnrolledDegree: DegreePhD, ActiveVisas: []VisaRecord{{CountryISO3: "AUS", Kind: VisaStudent}}}
	if ok, sm, _, _ := CheckVisaJobRestrictions(pcPhDAUS, "JPN", "AUS", "finance", "finance", 2, 1, 10); !ok || sm != 1.0 {
		t.Fatalf("AUS PhD student full-time got (%v,%f)", ok, sm)
	}
	pcWHV := PersonComponent{
		ActiveVisas:              []VisaRecord{{CountryISO3: "AUS", Kind: VisaWorkingHoliday}},
		WHVCurrentEmployerID:     7,
		WHVCurrentEmployerMonths: 6,
	}
	if ok, _, _, code := CheckVisaJobRestrictions(pcWHV, "CAN", "AUS", "finance", "finance", 2, 1, 10); ok || code != "whv_seasonal_role_limit" {
		t.Fatalf("WHV non-seasonal got (%v,%q)", ok, code)
	}
	if ok, _, _, code := CheckVisaJobRestrictions(pcWHV, "CAN", "AUS", "consumer", "hospitality", 1, 7, 10); ok || code != "whv_employer_6m_cap" {
		t.Fatalf("WHV 6m cap got (%v,%q)", ok, code)
	}
	if ok, _, _, _ := CheckVisaJobRestrictions(pcWHV, "CAN", "AUS", "consumer", "hospitality", 1, 8, 10); !ok {
		t.Fatal("WHV eligible employer should pass")
	}

	if ComputeWHVVisaOdds(1, LegalStatusClean, 0, 0).FinalOdds <= ComputeWHVVisaOdds(4, LegalStatusIndicted, 60, 0.50).FinalOdds {
		t.Fatal("ComputeWHVVisaOdds ordering failed")
	}
	if ComputeSpouseVisaOdds(85, 36, 12, false, LegalStatusClean, 0, 0).FinalOdds <= ComputeSpouseVisaOdds(50, 6, 1, true, LegalStatusIndicted, 60, 0.50).FinalOdds {
		t.Fatal("ComputeSpouseVisaOdds ordering failed")
	}
	if FamilyFinancialMultiplier(true) != 1.35 || FamilyFinancialMultiplier(false) != 1.0 {
		t.Fatal("FamilyFinancialMultiplier mismatch")
	}

	// tax_projection.go: progressive PIT, zero_pit, flat_tax, expat, territorial, US FEIE & CBT residual, CGT holding exemption + US CBT.
	if tax, _ := ComputeProgressivePIT(1_000_000, 300_000, 0.30, "zero_pit"); tax != 0 {
		t.Fatal("zero_pit must yield 0 tax")
	}
	if taxFlat, _ := ComputeProgressivePIT(1_000_000, 300_000, 0.30, "flat_tax"); taxFlat != 300_000 {
		t.Fatalf("flat_tax = %d want 300000", taxFlat)
	}
	taxProgLow, rLow := ComputeProgressivePIT(100_000, 300_000, 0.30, "progressive")
	taxProgHigh, rHigh := ComputeProgressivePIT(2_000_000, 300_000, 0.30, "progressive")
	if taxProgLow <= 0 || taxProgHigh <= taxProgLow || rHigh <= rLow {
		t.Fatalf("progressive PIT monotonicity failed: low=%d/%f high=%d/%f", taxProgLow, rLow, taxProgHigh, rHigh)
	}

	comps := kernel.NewComponentRegistry()
	_ = RegisterAll(comps)
	ws := kernel.NewWorldState(4517, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "E", BaseFX: 0.90},
	}, 1, 2, 3)
	usEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(usEnt, comps, CompCountry, CountryComponent{
		ISO3: "USA", Currency: "usd", IncomeTaxRate: 0.32, CapGainsTaxRate: 0.20,
		MedianWageLocal: 500_000, CPIIndex: 1.0, HasCitizenshipTax: true, FEIEThresholdMinor: 12_600_000,
	})
	sgEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	sgCC := CountryComponent{
		ISO3: "SGP", Currency: "usd", IncomeTaxRate: 0.15, CapGainsTaxRate: 0.0, TaxRegime: "territorial",
		MedianWageLocal: 500_000, CPIIndex: 1.0, PropCGTExemptMonths: 36, EqCGTExemptMonths: 12,
	}
	_ = kernel.SetComponent(sgEnt, comps, CompCountry, sgCC)
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, comps, CompCareer, CareerComponent{EmployerID: 55, EmployerCountryID: usEnt.ID})
	pc := PersonComponent{
		CitizenshipCountryID:  usEnt.ID,
		CitizenshipISO3s:      []string{"USA"},
		TaxResidencyCountryID: sgEnt.ID,
		PresenceWindow:        []string{"SGP", "SGP", "SGP", "SGP", "SGP", "SGP", "SGP", "SGP", "SGP", "SGP", "SGP", "SGP"},
	}
	// Earned income above monthly FEIE cap ($10.5k) -> FEIE applied + US residual on excess.
	bd := EstimateIncomeTaxBreakdown(ws, comps, actor.ID, pc, "usd", 3_000_000, true, 0)
	if !bd.TerritorialApplied || !bd.USFEIEApplied || bd.USResidualLocal <= 0 {
		t.Fatalf("EstimateIncomeTaxBreakdown US citizen in SGP mismatch: %+v", bd)
	}
	// CGT breakdown: property holding exemption + US CBT residual.
	cgtProp := EstimateCapitalGainsTaxBreakdown(ws, comps, pc, CountryComponent{ISO3: "DEU", CapGainsTaxRate: 0.25, PropCGTExemptMonths: 120}, 1_000_000, 130, true, false)
	if !cgtProp.HostExempt || cgtProp.HostTaxLocal != 0 || cgtProp.USResidualLocal != 200_000 {
		t.Fatalf("CGT property exemption + US CBT mismatch: %+v", cgtProp)
	}
	cgtEq := EstimateCapitalGainsTaxBreakdown(ws, comps, pc, CountryComponent{ISO3: "DEU", CapGainsTaxRate: 0.25, EqCGTExemptMonths: 12}, 1_000_000, 24, false, false)
	if !cgtEq.HostExempt || cgtEq.USResidualLocal != 200_000 {
		t.Fatalf("CGT equity exemption mismatch: %+v", cgtEq)
	}
	cgtExpat := EstimateCapitalGainsTaxBreakdown(ws, comps, PersonComponent{}, CountryComponent{ISO3: "GBR", CapGainsTaxRate: 0.20}, 1_000_000, 1, false, true)
	if !cgtExpat.HostExempt || cgtExpat.TotalTaxLocal != 0 {
		t.Fatalf("CGT expat exempt mismatch: %+v", cgtExpat)
	}
}
