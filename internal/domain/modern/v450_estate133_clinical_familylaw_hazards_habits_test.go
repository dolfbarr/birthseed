package modern

import (
	"math"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450Estate133ClinicalFamilyLawHazardsAndHabits(t *testing.T) {
	// estate_v133.go: presets, charity bps, probate rate, tax local, distribution across every tradition & preset, custody, child support, term life.
	if ComputeEstateCharityShareBps(WillConfig{CharityShareBps: 0}) != 5_000 ||
		ComputeEstateCharityShareBps(WillConfig{CharityShareBps: 1_000}) != 2_500 ||
		ComputeEstateCharityShareBps(WillConfig{CharityShareBps: 15_000}) != 10_000 ||
		ComputeEstateCharityShareBps(WillConfig{CharityShareBps: 4_000}) != 4_000 {
		t.Fatal("ComputeEstateCharityShareBps clamping mismatch")
	}
	if ProbateRateBps(WillPresetEqualFamily) != 200 || ProbateRateBps("unknown") != 500 || len(AllForcedHeirshipISO3s()) < 150 {
		t.Fatal("ProbateRateBps / AllForcedHeirshipISO3s mismatch")
	}
	if EffectiveForcedHeirship("ZZZ", false, ReligionUnaffiliated) != HeirshipCivilLawForced {
		t.Fatal("unknown ISO should default to civil_law_forced")
	}
	if ComputeEstateTaxLocal(0, 0.4, "USA", 1.0) != 0 ||
		ComputeEstateTaxLocal(1_000_000, 0.4, "USA", 0) != 0 ||
		ComputeEstateTaxLocal(100_000_000, 0.4, "NLD", 0.9) <= 0 {
		t.Fatal("ComputeEstateTaxLocal mismatch")
	}
	// ComputeEstateDistribution conservation invariant across all presets, traditions, and no-family branches.
	checkConserved := func(name string, in EstateDistInput) {
		t.Helper()
		shares := ComputeEstateDistribution(in)
		var sum kernel.Amount
		for _, s := range shares {
			sum += s.Amount
		}
		if in.NetDistributable > 0 && (in.SpouseID != 0 || len(in.Children) > 0 || in.FallbackHeirID != 0 || in.CharityPoolID != 0) && sum != in.NetDistributable {
			t.Fatalf("%s did not conserve estate: sum=%d want=%d shares=%+v", name, sum, in.NetDistributable, shares)
		}
	}
	if ComputeEstateDistribution(EstateDistInput{NetDistributable: 0}) != nil ||
		ComputeEstateDistribution(EstateDistInput{NetDistributable: 1000}) != nil {
		t.Fatal("zero estate or zero recipients should return nil")
	}
	checkConserved("no_family_charity_only", EstateDistInput{
		NetDistributable: 1_000_000, Will: WillConfig{Preset: WillPresetCharityLegacy, CharityShareBps: 5000}, CharityPoolID: 99,
	})
	checkConserved("no_family_charity_and_fallback", EstateDistInput{
		NetDistributable: 1_000_000, Will: WillConfig{Preset: WillPresetCharityLegacy, CharityShareBps: 5000}, CharityPoolID: 99, FallbackHeirID: 88,
	})
	checkConserved("no_family_fallback", EstateDistInput{
		NetDistributable: 1_000_000, FallbackHeirID: 88,
	})
	kids := []EstateChildInfo{{ID: 10, IsMinor: true}, {ID: 11, IsDependent: false}}
	for _, preset := range []string{WillPresetIntestate, WillPresetEqualFamily, WillPresetPrimaryHeir, WillPresetCharityLegacy} {
		for _, trad := range []string{HeirshipCommonLawFree, HeirshipCivilLawForced, HeirshipCISDependentReserve, HeirshipIslamicFaraid, "unknown_trad"} {
			checkConserved(preset+"_"+trad+"_both", EstateDistInput{
				NetDistributable: 1_000_003, ISO3: "FRA", Tradition: trad,
				Will:     WillConfig{Preset: preset, PrimaryHeirID: 11, CharityShareBps: 6000},
				SpouseID: 5, Children: kids, CharityPoolID: 99,
			})
			checkConserved(preset+"_"+trad+"_spouse_only", EstateDistInput{
				NetDistributable: 500_001, ISO3: "DEU", Tradition: trad,
				Will: WillConfig{Preset: preset, CharityShareBps: 5000}, SpouseID: 5, CharityPoolID: 99,
			})
			checkConserved(preset+"_"+trad+"_kids_only", EstateDistInput{
				NetDistributable: 500_001, ISO3: "DEU", Tradition: trad,
				Will: WillConfig{Preset: preset, CharityShareBps: 5000}, Children: kids, CharityPoolID: 99,
			})
		}
	}
	if ComputeContestedCustodyOdds(100, 50, 80, 20, true, true, true) != 0.12 ||
		ComputeContestedCustodyOdds(200, 100, 85, 20, true, false, true) <= ComputeContestedCustodyOdds(50, 200, 30, 85, false, false, false) {
		t.Fatal("ComputeContestedCustodyOdds bounds/ordering failed")
	}
	if ComputeChildSupportMonthly(500_000, 2, CustodyPrimaryActor) != 0 ||
		ComputeChildSupportMonthly(500_000, 5, CustodyPrimaryOther) != 180_000 ||
		ComputeChildSupportMonthly(500_000, 2, CustodyShared) != 60_000 ||
		ComputeChildSupportMonthly(500_000, 2, "invalid") != 0 {
		t.Fatal("ComputeChildSupportMonthly mismatch")
	}
	if RelationCustody(nil) != CustodyShared ||
		RelationCustody(&kernel.Relation{Tags: []string{TagCustodyPrimaryActor}}) != CustodyPrimaryActor ||
		RelationCustody(&kernel.Relation{Tags: []string{TagCustodyPrimaryOther}}) != CustodyPrimaryOther {
		t.Fatal("RelationCustody mismatch")
	}
	for _, tier := range []string{TermLifeTier2x, TermLifeTier5x, TermLifeTier10x, "invalid"} {
		face := TermLifeFaceAmount(tier, 400_000)
		if tier == "invalid" && face != 0 {
			t.Fatal("invalid tier must yield 0 face")
		}
		if tier != "invalid" && face <= 0 {
			t.Fatalf("valid tier %s yielded 0 face", tier)
		}
	}
	if ComputeTermLifeMonthlyPremium(0, 35, false, false) != 0 ||
		ComputeTermLifeMonthlyPremium(50_000_000, 65, true, true) <= ComputeTermLifeMonthlyPremium(50_000_000, 25, false, false) {
		t.Fatal("ComputeTermLifeMonthlyPremium age/risk monotonicity failed")
	}
	for _, age := range []int{25, 35, 45, 55, 65} {
		if ComputeTermLifeMonthlyPremium(50_000_000, age, false, false) < 100 {
			t.Fatalf("premium floor violated at age %d", age)
		}
	}

	// clinical_v2190.go: Endo/PCOS, SickleCell, cancer screenings, oncology, organ donor/transplant, terminal prognosis, sleep/diet routines, organic oncology/organ failure, DNR.
	hcEndo := &HealthComponent{
		Chronics: []ChronicCondition{
			{Kind: ChronicEndometriosis, Stage: "managed"},
			{Kind: ChronicPCOS, Stage: "uncontrolled"},
			{Kind: ChronicSickleCell, Stage: "managed"},
		},
	}
	if EndoPCOSFertilityMult(nil) != 1.0 || EndoPCOSFertilityMult(hcEndo) >= 1.0 ||
		EndoPCOSBandwidthPenalty(nil) != 0 || EndoPCOSBandwidthPenalty(hcEndo) != 5 {
		t.Fatal("EndoPCOS helpers mismatch")
	}
	hcEndoUn := &HealthComponent{
		Chronics: []ChronicCondition{
			{Kind: ChronicEndometriosis, Stage: "uncontrolled"},
			{Kind: ChronicPCOS, Stage: "managed"},
		},
	}
	if EndoPCOSFertilityMult(hcEndoUn) >= 1.0 || EndoPCOSBandwidthPenalty(hcEndoUn) != 7 {
		t.Fatal("EndoPCOS unmanaged/managed swap mismatch")
	}
	if SickleCellCrisisMonthlyProb(nil, HealthRegimeUTF) != 0 ||
		SickleCellCrisisMonthlyProb(hcEndo, HealthRegimeUTF) <= 0 ||
		SickleCellCrisisMonthlyProb(&HealthComponent{}, HealthRegimeUTF) != 0 {
		t.Fatal("SickleCellCrisisMonthlyProb mismatch")
	}
	if len(EligibleCancerScreenings(55, BioSexFemale, true)) != 4 || len(EligibleCancerScreenings(55, BioSexMale, false)) != 2 {
		t.Fatal("EligibleCancerScreenings mismatch")
	}
	for _, stg := range []string{OncologyStage1, OncologyStage2, OncologyStage3, OncologyStage4, "other"} {
		onc := &OncologyState{Active: true, Stage: stg, MonthsInTreatment: 6}
		if OncologyMonthlyMortalityMult(onc) <= 1.0 || OncologyMonthlyRemissionProb(onc, HealthRegimeUTF) <= 0 {
			t.Fatalf("oncology stage %s helpers invalid", stg)
		}
	}
	if OncologyMonthlyMortalityMult(nil) != 1.0 ||
		OncologyMonthlyRemissionProb(&OncologyState{Active: true, MonthsInTreatment: 1}, HealthRegimeUTF) != 0 ||
		OncologyRelapseMonthlyProb(nil) != 0 ||
		OncologyRelapseMonthlyProb(&OncologyState{InRemission: true, RemissionMonths: 12}) <= 0 {
		t.Fatal("oncology nil/remission helpers mismatch")
	}
	if EffectiveOrganDonorStatus("", "ESP") != OrganDonorOptOut ||
		EffectiveOrganDonorStatus("", "USA") != OrganDonorUnset ||
		EffectiveOrganDonorStatus(OrganDonorOptIn, "USA") != OrganDonorOptIn {
		t.Fatal("EffectiveOrganDonorStatus mismatch")
	}
	if TransplantMatchMonthlyProb(nil, true, true) != 0 ||
		TransplantMatchMonthlyProb(&OrganFailureState{Organ: OrganKindKidney, OnWaitlist: true, WaitlistMonths: 20}, true, true) <= 0.05 {
		t.Fatal("TransplantMatchMonthlyProb mismatch")
	}
	if IsTerminalPrognosis(nil, 10, 80) ||
		!IsTerminalPrognosis(&HealthComponent{Palliative: &PalliativeCareState{TerminalPrognosis: true}}, 80, 40) ||
		!IsTerminalPrognosis(&HealthComponent{Oncology: &OncologyState{Active: true, Stage: OncologyStage4}}, 80, 40) ||
		!IsTerminalPrognosis(&HealthComponent{OrganFailure: &OrganFailureState{}}, 80, 40) ||
		!IsTerminalPrognosis(&HealthComponent{}, 20, 75) {
		t.Fatal("IsTerminalPrognosis mismatch")
	}
	if SleepRoutineBandwidthTradeoff(nil) != 0 || SleepRoutineBandwidthTradeoff(&RoutineHealthHabits{SleepQuality: 95}) <= 0 ||
		SleepRoutineBandwidthTradeoff(&RoutineHealthHabits{SleepQuality: 40}) >= 0 || SleepRoutineBandwidthTradeoff(&RoutineHealthHabits{SleepQuality: 70}) != 0 {
		t.Fatal("SleepRoutineBandwidthTradeoff mismatch")
	}
	allocGrind := FocusModeToRoutineAlloc(kernel.FocusGrindCareer)
	allocRest := [6]uint8{8, 6, 6, 6, 8, 6}
	if SleepRoutineStrictRhythmStress(nil, kernel.FocusGrindCareer, nil) != 0 ||
		SleepRoutineStrictRhythmStress(&RoutineHealthHabits{SleepQuality: 80}, kernel.FocusGrindCareer, nil) != 0 ||
		SleepRoutineStrictRhythmStress(&RoutineHealthHabits{SleepQuality: 92}, kernel.FocusGrindCareer, &allocGrind) != 3.5 ||
		SleepRoutineStrictRhythmStress(&RoutineHealthHabits{SleepQuality: 92}, kernel.FocusGrindCareer, &allocRest) != 0 ||
		SleepRoutineStrictRhythmStress(&RoutineHealthHabits{SleepQuality: 92}, kernel.FocusGrindCareer, nil) != 3.5 ||
		SleepRoutineStrictRhythmStress(&RoutineHealthHabits{SleepQuality: 92}, kernel.FocusRecover, nil) != 0 {
		t.Fatal("SleepRoutineStrictRhythmStress mismatch")
	}
	if DietRoutinePrepBandwidth(nil) != 0 || DietRoutinePrepBandwidth(&RoutineHealthHabits{DietQuality: 95}) <= 0 ||
		DietRoutinePrepBandwidth(&RoutineHealthHabits{DietQuality: 35}) >= 0 || DietRoutinePrepBandwidth(&RoutineHealthHabits{DietQuality: 65}) != 0 {
		t.Fatal("DietRoutinePrepBandwidth mismatch")
	}
	if DietRoutineLivingDeltaLocal(100_000, &RoutineHealthHabits{DietQuality: 95}) <= 0 ||
		DietRoutineLivingDeltaLocal(100_000, &RoutineHealthHabits{DietQuality: 30}) >= 0 ||
		DietRoutineLivingDeltaLocal(100_000, &RoutineHealthHabits{DietQuality: 68}) != 0 ||
		DietRoutineLivingDeltaLocal(20, &RoutineHealthHabits{DietQuality: 95}) != 0 {
		t.Fatal("DietRoutineLivingDeltaLocal mismatch")
	}
	if OrganicOncologyMonthlyHazard(25, true, 60, 1.2) != 0 {
		t.Fatal("age < 30 oncology hazard must be 0")
	}
	for _, age := range []int{35, 50, 68, 80} {
		if OrganicOncologyMonthlyHazard(age, true, 70, 1.25) <= 0 {
			t.Fatalf("age %d oncology hazard must be > 0", age)
		}
	}
	if org, p := OrganicOrganFailureMonthlyHazard(68, &HealthComponent{
		Chronics: []ChronicCondition{{Kind: "hypertension", Stage: "uncontrolled"}, {Kind: "cardiovascular", Stage: "uncontrolled"}},
		Habits:   []HabitTrackState{{Kind: HabitAlcohol, Stage: HabitStageDependent, ExposureMonths: 80}},
	}, 1.2); org == "" || p <= 0 {
		t.Fatalf("OrganicOrganFailureMonthlyHazard = (%q, %f)", org, p)
	}
	if org, _ := OrganicOrganFailureMonthlyHazard(50, &HealthComponent{
		Chronics: []ChronicCondition{{Kind: "diabetes", Stage: "uncontrolled"}},
	}, 1.0); org != OrganKindKidney {
		t.Fatalf("diabetes organ failure = %q want kidney", org)
	}
	if AdvanceDirectiveDNRICUCostMult(&PalliativeCareState{AdvanceDirectiveDNR: true}) != 0.25 ||
		AdvanceDirectiveDNRICUCostMult(nil) != 1.0 {
		t.Fatal("AdvanceDirectiveDNRICUCostMult mismatch")
	}

	// family_law_v2150.go: surname, polygyny, cultural transfer, khula, kafala, matrilineal, foster, orphan kin guardian, estrangement.
	for _, s := range []string{SurnameKeep, SurnameTakePartner, SurnamePartnerTakesSelf, SurnameBothHyphenate, SurnameRevertBirth, SurnameMatrilineal} {
		if NormalizeSurnameChoice(s) != s {
			t.Fatalf("NormalizeSurnameChoice(%s) failed", s)
		}
	}
	if NormalizeSurnameChoice("bogus") != "" {
		t.Fatal("unknown surname choice must return empty")
	}
	if LegalMarriageLimitFor("USA", PersonComponent{BiologicalSex: BioSexMale}) != 1 ||
		LegalMarriageLimitFor("SAU", PersonComponent{BiologicalSex: BioSexFemale}) != 1 ||
		LegalMarriageLimitFor("EGY", PersonComponent{BiologicalSex: BioSexMale, ReligionID: "christian_orthodox"}) != 1 ||
		LegalMarriageLimitFor("SAU", PersonComponent{BiologicalSex: BioSexMale, ReligionID: "islam_sunni"}) != 4 ||
		!RequiresFirstWifeNotice("IDN") || RequiresFirstWifeNotice("USA") {
		t.Fatal("polygyny rules mismatch")
	}
	if PolygynyMaintenanceMinMonthly(0, 1) != 165_000 || PolygynyHouseholdStrainDelta(1) != 0 || PolygynyHouseholdStrainDelta(3) != 7.0 {
		t.Fatal("polygyny maintenance / strain mismatch")
	}
	for _, pair := range [][2]string{{"SAU", "islam_sunni"}, {"ZAF", ""}, {"KEN", ""}, {"CHN", ""}, {"IND", ""}} {
		if _, ok := LookupCulturalMarriageTransfer(pair[0], pair[1]); !ok {
			t.Fatalf("expected cultural marriage transfer for %v", pair)
		}
	}
	if _, ok := LookupCulturalMarriageTransfer("USA", "christian_protestant"); ok {
		t.Fatal("USA christian should not have cultural marriage transfer")
	}
	if !SupportsKhulaDivorce("SAU", "islam_sunni", BioSexFemale) || SupportsKhulaDivorce("SAU", "islam_sunni", BioSexMale) {
		t.Fatal("SupportsKhulaDivorce mismatch")
	}
	if !UsesKafalaInsteadOfAdoption("SAU", "islam_sunni") || UsesKafalaInsteadOfAdoption("ARE", "christian_catholic") || UsesKafalaInsteadOfAdoption("USA", "islam_sunni") {
		t.Fatal("UsesKafalaInsteadOfAdoption mismatch")
	}
	if !IsMatrilinealCommunity([]HeritageShare{{EthnicityID: "minangkabau", WeightBPS: 5000}}, "IDN") ||
		IsMatrilinealCommunity([]HeritageShare{{EthnicityID: "minangkabau", WeightBPS: 1000}}, "IDN") {
		t.Fatal("IsMatrilinealCommunity mismatch")
	}
	if FosterMonthlyStipendLocal(0, 3_000) != 15_000 || FosterMonthlyStipendLocal(100_000, 50_000) != 25_000 {
		t.Fatal("FosterMonthlyStipendLocal mismatch")
	}
	comps := kernel.NewComponentRegistry()
	_ = RegisterAll(comps)
	ws := kernel.NewWorldState(4533, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	minor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	gpEst := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	auntOK := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(minor, comps, CompPerson, PersonComponent{AgeYears: 10})
	_ = kernel.SetComponent(gpEst, comps, CompPerson, PersonComponent{AgeYears: 65})
	_ = kernel.SetComponent(auntOK, comps, CompPerson, PersonComponent{AgeYears: 35})
	ws.Graph.Add(kernel.Relation{From: minor.ID, To: gpEst.ID, Kind: kernel.RelGrandparent, Tags: []string{TagEstranged}})
	ws.Graph.Add(kernel.Relation{From: minor.ID, To: gpEst.ID, Kind: kernel.RelGuardian, Tags: []string{TagEstranged}})
	ws.Graph.Add(kernel.Relation{From: minor.ID, To: auntOK.ID, Kind: kernel.RelAuntUncle})
	if FindOrphanKinGuardian(ws, comps, minor.ID) != auntOK.ID ||
		!IsEstrangedFrom(ws, minor.ID, gpEst.ID) ||
		IsEstrangedFrom(ws, minor.ID, auntOK.ID) ||
		ValidateLegalMarriageLimit(ws, auntOK.ID, "USA", PersonComponent{BiologicalSex: BioSexFemale}) != nil {
		t.Fatal("FindOrphanKinGuardian / IsEstrangedFrom / ValidateLegalMarriageLimit mismatch")
	}
	// Bigamy violation test.
	sp1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	sp2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: auntOK.ID, To: sp1.ID, Kind: kernel.RelSpouse})
	ws.Graph.Add(kernel.Relation{From: auntOK.ID, To: sp2.ID, Kind: kernel.RelSpouse})
	if ValidateLegalMarriageLimit(ws, auntOK.ID, "USA", PersonComponent{BiologicalSex: BioSexFemale}) == nil {
		t.Fatal("2 spouses in USA must fail ValidateLegalMarriageLimit")
	}

	// hazards_v0210.go: seasonal tick prob, RollHazardSeverity, health loss, condition drop, repair ratio, insurance payout, storylet relief presets.
	if SeasonalDisasterTickProb(math.NaN(), HazardFlood, 6, 40) != 0 ||
		SeasonalDisasterTickProb(1.0, HazardCyclone, 9, 25) <= 0 ||
		RollHazardSeverity(-1) != HazardSeverityModerate ||
		RollHazardSeverity(0.75) != HazardSeverityMajor ||
		RollHazardSeverity(0.95) != HazardSeverityCatastrophic {
		t.Fatal("hazard prob / severity mismatch")
	}
	for _, ch := range []string{HazardSeismic, HazardCyclone, HazardFlood, HazardDroughtHeat, HazardWildfire, "other"} {
		for _, sev := range []string{HazardSeverityModerate, HazardSeverityMajor, HazardSeverityCatastrophic} {
			l, _ := ComputeDisasterHealthLoss(ch, sev, 0.2, 80, 70, LifestyleFrugal, false, false)
			lProt, _ := ComputeDisasterHealthLoss(ch, sev, 0.2, 80, 40, LifestyleLuxury, true, true)
			if l < 0 || lProt < 0 {
				t.Fatalf("negative disaster health loss for %s/%s", ch, sev)
			}
			_ = ComputeDisasterConditionDrop(ch, sev, 0.3)
			_ = DisasterRepairCostRatio(ch, sev, 0.3)
		}
	}
	if _, fatal := ComputeDisasterHealthLoss(HazardSeismic, HazardSeverityCatastrophic, 0.0, 20, 50, LifestyleModest, false, false); !fatal {
		t.Fatal("catastrophic hit at preHealth <= 25 must be fatal")
	}
	if ComputeDisasterInsurancePayout(0, true, false, true) != 0 ||
		ComputeDisasterInsurancePayout(100_000, true, true, true) != 0 ||
		ComputeDisasterInsurancePayout(100_000, true, false, true) != 76_000 ||
		ComputeDisasterInsurancePayout(100_000, false, false, true) != 55_000 ||
		ComputeDisasterInsurancePayout(100_000, true, false, false) != 75_000 ||
		ComputeDisasterInsurancePayout(100_000, false, false, false) != 0 {
		t.Fatal("ComputeDisasterInsurancePayout mismatch")
	}
	for _, key := range []string{"festival", "family_warmth", "milestone_joy"} {
		if sh, ok := ReliefShockForStoryletPreset(key); !ok || sh.ImmediateDelta >= 0 {
			t.Fatalf("ReliefShockForStoryletPreset(%s) invalid", key)
		}
	}
	if _, ok := ReliefShockForStoryletPreset("unknown_preset"); ok {
		t.Fatal("unknown relief preset should return false")
	}

	// habits.go: craving resist coupling, tolerance wear, monthly cost, mortality mult, bio-age delta.
	trig, resBase := ComputeCravingResistOdds(HabitAlcohol, 3, RelapseFactorsInput{
		MedAssistedActive: true, SupportiveContacts: 3, BadCompanyLevel: 1, QuitAttempts: 2,
	}, false)
	_, resSupp := ComputeCravingResistOdds(HabitAlcohol, 3, RelapseFactorsInput{}, true)
	if trig <= 0 || resBase.FinalOdds <= 0 || resSupp.FinalOdds <= 0 {
		t.Fatal("ComputeCravingResistOdds invalid")
	}
	for _, kind := range []string{HabitSmoking, HabitAlcohol, HabitSubstance} {
		for _, stage := range []string{HabitStageCasual, HabitStageDependent, HabitStageRemission} {
			s, h, r, e := HabitToleranceStressAndWear(HabitTrackState{Kind: kind, Stage: stage, ExposureMonths: 12, WithdrawalLeft: 2})
			_ = s + h + r + e
			_ = HabitMonthlyCostUSD(kind, stage)
			for _, age := range []int{25, 35, 45, 60} {
				_ = HabitBioAgeMonthlyDelta(HabitTrackState{Kind: kind, Stage: stage, MonthsSober: 6}, age)
			}
		}
	}
	if HabitMortalityExtRiskMult(nil) != 1.0 ||
		HabitMortalityExtRiskMult(&HealthComponent{Habits: []HabitTrackState{
			{Kind: HabitAlcohol, Stage: HabitStageDependent},
			{Kind: HabitSubstance, Stage: HabitStageDependent},
		}}) != 2.60 {
		t.Fatal("HabitMortalityExtRiskMult clamp mismatch")
	}
}
