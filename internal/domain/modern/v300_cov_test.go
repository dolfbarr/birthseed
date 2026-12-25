package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestV300UncoveredDomainHelpers(t *testing.T) {
	t.Parallel()

	// 1. InsolvencyCashThreshold across zero-arrears, arrears-with-debt, and arrears-only cases.
	if got := InsolvencyCashThreshold(InsolvencyMetrics{MonthlyDebtServiceLocal: 250_000, TotalArrearsLocal: 500_000}, 600_000); got != 250_000 {
		t.Fatalf("InsolvencyCashThreshold(arrears+debt) = %d, want 250000", got)
	}
	if got := InsolvencyCashThreshold(InsolvencyMetrics{TotalArrearsLocal: 500_000}, 600_000); got != 30_000 {
		t.Fatalf("InsolvencyCashThreshold(arrears only) = %d, want 30000", got)
	}
	if got := InsolvencyCashThreshold(InsolvencyMetrics{MonthlyDebtServiceLocal: 10_000}, 600_000); got != 10_000 {
		t.Fatalf("InsolvencyCashThreshold(small debt no arrears) = %d, want 10000", got)
	}
	if got := InsolvencyCashThreshold(InsolvencyMetrics{}, 0); got != 100 {
		t.Fatalf("InsolvencyCashThreshold(zero) = %d, want 100", got)
	}

	// 2. Board seats, cofounders, and offer negotiation odds.
	reg := kernel.NewComponentRegistry()
	_ = RegisterAll(reg)
	ws := kernel.NewWorldState(20263013, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	cof1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	cof2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	fc := FirmComponent{
		CapTable: []EquityHolder{
			{HolderID: cof1.ID, Role: EquityRoleCofounder, EquityBps: 2000, Active: true, BoardSeat: true},
			{HolderID: cof2.ID, Role: EquityRoleCofounder, EquityBps: 1000, Active: true},
			{HolderID: 999, Role: EquityRoleFounder, EquityBps: 7000, Active: true},
		},
	}
	if !HasBoardSeat(fc) {
		t.Fatal("expected HasBoardSeat=true")
	}
	if HasBoardSeat(FirmComponent{}) {
		t.Fatal("expected HasBoardSeat=false for empty firm")
	}
	if ids := ActiveCofounderIDs(ws, fc); len(ids) != 1 || ids[0] != cof1.ID {
		t.Fatalf("ActiveCofounderIDs got %v, want [%d]", ids, cof1.ID)
	}
	pW, pH, pR := ComputeOfferNegotiationOdds(true, 0.04, 4, 80, 0.5, 0.5)
	if pW <= 0 || pH < 0 || pR < 0 {
		t.Fatalf("invalid negotiation odds: %f %f %f", pW, pH, pR)
	}
	pW2, _, _ := ComputeOfferNegotiationOdds(false, 0.12, 1, -20, -0.5, -0.5)
	if pW2 >= pW {
		t.Fatalf("unemployed high-unemp odds (%f) should be lower than strong odds (%f)", pW2, pW)
	}

	// 3. Civil service tags, commodity cycles, career sector defaults, faculties & research topics.
	for _, iso := range []string{"IND", "CHN", "FRA", "KOR", "JPN", "BRA", "GBR", "USA"} {
		_ = CivilServiceTagForISO(iso)
	}
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, CompCountry, CountryComponent{ISO3: "SAU", Currency: "usd"})
	if mult := CommodityCycleMultiplier(ws, reg, cty.ID); mult <= 0 {
		t.Fatalf("expected positive CommodityCycleMultiplier, got %f", mult)
	}
	if mult := CommodityCycleMultiplier(nil, nil, 0); mult != 1.0 {
		t.Fatalf("nil CommodityCycleMultiplier = %f, want 1.0", mult)
	}

	for _, sec := range []string{"tech", "finance", "healthcare", "law", "manufacturing", "retail", "energy", "media", "logistics", "hospitality", "agriculture", "construction", "unknown"} {
		if id := DefaultCareerIDForSector(sec); id == "" {
			t.Errorf("DefaultCareerIDForSector(%q) returned empty", sec)
		}
	}
	for _, fac := range []string{"computer_science", "engineering", "medicine_health", "law_public_policy", "economics_finance", "business_mgmt", "natural_sciences", "humanities_arts", "education_pedagogy", "trades_vocational", "agriculture_env", "unknown"} {
		_ = AdjacentFaculties(fac)
		if topic := DefaultResearchTopicForFaculty(fac); topic == "" {
			t.Errorf("DefaultResearchTopicForFaculty(%q) returned empty", fac)
		}
	}

	// 4. Habits helpers + pending interrupt check + Physio cost.
	for _, h := range []string{HabitSmoking, HabitAlcohol, HabitSubstance} {
		stID := CravingStoryletForHabit(h)
		if back, ok := HabitKindFromCravingStorylet(stID); !ok || back != h {
			t.Errorf("habit craving roundtrip mismatch for %q: st=%q back=%q ok=%v", h, stID, back, ok)
		}
		for _, stage := range []string{"none", "casual", "regular", "dependent", "severe"} {
			_ = HabitMonthlyCostUSD(h, stage)
			_ = HabitBioAgeMonthlyDelta(HabitTrackState{Kind: h, Stage: stage, ExposureMonths: 24}, 45)
			_, _, _, _ = HabitToleranceStressAndWear(HabitTrackState{Kind: h, Stage: stage, ExposureMonths: 36})
		}
	}
	if CravingStoryletForHabit("unknown") != StoryletHabitCravingSmoking {
		t.Fatal("expected unknown habit to fall back to smoking craving")
	}
	if _, ok := HabitKindFromCravingStorylet("unrelated"); ok {
		t.Fatal("expected unrelated storylet to return false")
	}

	// 4b. Coastal cities, disability presets, SEIR multipliers, COLA/union, HELOC/FO fee math.
	for _, iso := range []string{"USA", "DEU", "JPN", "NGA", "SGP", "GBR", "FRA", "BRA"} {
		_ = CountryIntermarriageRate(iso, "major")
		_ = EffectiveForcedHeirship(iso, true, ReligionID("none"))
	}
	rng := kernel.NewRNG(99, 1)
	for _, preset := range []string{"none", "adhd", "autism", "dyslexia", "hearing", "vision", "mobility", "chronic_fatigue"} {
		_ = BuildDisabilityProfileFromPreset(preset, 25, "USA", rng)
	}
	if ComputeCOLAGap(1.05, 1.00) <= 0 || ComputeCOLAGap(0, 1.00) != 0 {
		t.Fatal("unexpected ComputeCOLAGap")
	}
	if ComputeUnionMonthlyDues(500_000, 300_000) <= 0 || ComputeUnionMonthlyDues(0, 300_000) <= 0 || ComputeUnionMonthlyDues(0, 0) != 500 {
		t.Fatal("unexpected ComputeUnionMonthlyDues")
	}
	// 4c. Youth allowance policies, cashflow horizons, housing carry, civic rungs, ruleset & fog tiers.
	for _, pol := range append(ValidYouthAllowancePolicies(), "invalid") {
		_ = IsValidYouthAllowancePolicy(pol)
		_ = NormalizeYouthAllowancePolicy(pol)
		_ = YouthAllowanceSpendFraction(pol)
		_ = ComputeYouthPocketSpend(10_000, pol)
	}
	_ = ComputeYouthPocketSpend(0, YouthAllowanceSave)
	for _, age := range []int{4, 8, 13, 16, 20} {
		_ = YouthAllowanceAgeBandMult(age)
		for _, cls := range []string{FamilyClassWorkingClass, FamilyClassMiddleClass, FamilyClassAffluent, FamilyClassUltraWealthy, "other"} {
			_ = ComputeYouthAllowanceTarget(400_000, cls, age)
		}
	}
	pts := []JournalPoint{{Tick: 1}, {Tick: 18}, {Tick: 40}, {Tick: 80}}
	for _, h := range []string{HorizonMonth, HorizonYTD, HorizonYear, "2y", Horizon5Y, HorizonBirth, HorizonInheritance, "other"} {
		_ = NormalizeCashflowHorizon(h)
		_ = FilterJournalByHorizon(pts, 84, 0, 20, h)
	}
	_ = FilterJournalByHorizon(nil, 84, 0, 20, HorizonYear)
	for _, gdp := range []float64{1_500, 8_000, 25_000, 65_000} {
		_ = EngelBaseLivingShare(gdp)
		_ = ComputeBaseLivingCostForCountry(400_000, gdp, 1.1, LifestyleComfortable)
	}
	for _, iso := range []string{"USA", "DEU", "GBR", "JPN", "SGP", "NGA", "FRA", "BRA"} {
		_ = CountryAnnualPropertyTaxRate(iso, "europe")
		_ = CivicIsElectoralCountry(iso, true, 2)
		_ = CivicSupportsAppointment(iso, 2)
	}
	for rung := 0; rung <= 6; rung++ {
		_ = CivicRungMinAge(rung)
		_ = CivicSalaryWageMult(rung)
		_ = CivicOfficeBandwidthCost(&CivicOfficeState{Rung: rung}, "USA", "standard")
		_ = DefaultRoleForRung("parliamentary", rung)
		_ = DefaultRoleForRung("presidential", rung)
	}
	for _, mode := range []string{"primary", "rental", "commercial", "vacant", "invalid"} {
		_ = NormalizePropertyUseMode(PropertyComponent{UseMode: mode, IsPrimary: mode == "primary"})
	}
	_, _ = ComputeMonthlyPropertyCarryForCountry(30_000_000, "USA", "north_america", 0.012, PropClassResidential)
	_, _ = ComputeMonthlyPropertyCarryForCountry(30_000_000, "DEU", "europe", 0.008, "commercial")
	_ = AllWrapperKeys()
	_ = DefaultModern2026Ruleset()
	_ = ActiveRuleset(nil)
	_ = GMManagedBusinessBW(1)
	_ = GMManagedBusinessBW(3)
	for _, s := range []float64{10, 40, 75, 95} {
		_ = TypologyFogTier(s, false, false)
	}
	_ = TypologyFogTier(10, true, false)
	_ = TypologyFogTier(10, false, true)
	_ = IsPracticingSurgeonRole("surgeon")
	_ = IsPracticingSurgeonRole("cashier")
	_ = SyndicateTurfBribeCostLocal(400_000, 1.0)
	_ = SyndicateAuditBuyoutCostLocal(400_000, 1.0)
	for _, seir := range []*SEIRState{nil, {Active: false}, {Active: true, I: 0.05}, {Active: true, I: 0.25}} {
		_ = SEIRMorbidityMult(seir)
		_ = SEIRConsumerDemandShock(seir)
		_ = SEIRRemoteWorkBoost(seir)
	}
	_ = ComputeHELOCAnnualRate(0.04, 720, 0.50)
	_ = ComputeHELOCAnnualRate(0.04, 580, 0.75)
	_ = ComputeHELOCMonthlyMinPayment(LoanComponent{RemainingPrincipal: 10_000_000, AnnualRate: 0.07})
	_ = ComputeHELOCMonthlyMinPayment(LoanComponent{})
	_ = ComputeQuarterlyFOMgmtFee(100_000_000)
	_ = ComputeQuarterlyFOMgmtFee(0)
	_, _ = ComputeAnnualFOCarry(150_000_000, 100_000_000)
	_, _ = ComputeAnnualFOCarry(90_000_000, 100_000_000)
	_ = ComputeFOMaxLPFundraiseUSD(50_000_000, 80, false)
	_ = ComputeFOMaxLPFundraiseUSD(50_000_000, 80, true)
	_ = ComputeFamilyOfficeGPEquity(100_000_000, FamilyOfficeComponent{ExternalLPNAV: 60_000_000})
	_ = ComputeFamilyOfficeGPEquity(50_000_000, FamilyOfficeComponent{ExternalLPNAV: 80_000_000})
	_ = IsVenueExpandableArchetype(BizArchetypeConvenienceMiniMart)
	_ = IsVenueExpandableArchetype(BizArchetypeSaaSDigital)
	_ = ArchetypeSupportsSector(BizArchetypeSaaSDigital, "tech")
	_ = ArchetypeSupportsSector(BizArchetypeSaaSDigital, "agriculture")
	for _, hustle := range []string{
		SideHustleIndieAppSideproject, SideHustleFreelanceConsulting, SideHustleCreatorChannel,
		SideHustleAcademicTutoring, SideHustleSkilledHandyman, SideHustleLicensedAdvisory,
		SideHustleGigDelivery, "unknown",
	} {
		_, _, _, _ = IncorporationTargetForHustle(hustle, nil)
		_, _, _, _ = IncorporationTargetForHustle(hustle, []string{"bar_admitted"})
	}
	_ = EffectiveExecutiveRole(FirmComponent{ExecutiveRole: ""})
	_ = EffectiveExecutiveRole(FirmComponent{ExecutiveRole: "chair"})
	_ = EffectiveDividendPayoutBps(FirmComponent{DividendPayoutBps: 0})
	_ = EffectiveDividendPayoutBps(FirmComponent{DividendPayoutBps: 5000})
	_ = EffectiveDividendPayoutBps(FirmComponent{DividendPayoutBps: 99999})
	_ = LocalizedLicenseExamKey("modern:item:bar_exam", "USA")
	_ = LocalizedLicenseExamKey("modern:item:medical_license", "DEU")
	_ = LocalizedLicenseExamKey("modern:item:cpa_license", "JPN")
	_ = LocalizedLicenseExamKey("unknown_exam", "USA")

	ws.EnqueueInterrupt(kernel.PendingInterrupt{ID: "i1", StoryletID: "st_arrest"})
	if !HasPendingInterruptStorylet(ws, "st_arrest") || HasPendingInterruptStorylet(ws, "other") || HasPendingInterruptStorylet(nil, "st_arrest") {
		t.Fatal("HasPendingInterruptStorylet mismatch")
	}
	if c := PhysioMonthlyCostLocal(400_000); c <= 0 {
		t.Fatalf("expected positive PhysioMonthlyCostLocal, got %d", c)
	}
	if c := PhysioMonthlyCostLocal(0); c != 0 {
		t.Fatalf("expected 0 PhysioMonthlyCostLocal for 0 wage, got %d", c)
	}

	// 5. Family Office NAV across cash, equities, bonds, properties.
	ws.Ledger.FXRates["usd"] = 1.0
	fo := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true})
	_ = ws.Ledger.Mint(0, fo.ID, "usd", 5_000_000, "test:fo_cash")
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, reg, CompMarket, MarketComponent{Currency: "usd", Price: 10_000})
	ws.Graph.Add(kernel.Relation{From: fo.ID, To: mkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 100_000}})
	bond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bond, reg, CompBond, BondHoldingComponent{Currency: "usd", Principal: 2_000_000, CouponRate: 0.05, YieldRate: 0.05, MaturityTick: 60})
	ws.Graph.Add(kernel.Relation{From: fo.ID, To: bond.ID, Kind: kernel.RelOwns})
	nav, cash := ComputeFamilyOfficeNAV(ws, reg, fo.ID, "usd")
	if cash != 5_000_000 || nav <= cash {
		t.Fatalf("ComputeFamilyOfficeNAV got nav=%d cash=%d", nav, cash)
	}
}
