package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestV400Tier01GamblingCompliancePosture(t *testing.T) {
	t.Parallel()

	if InteractiveCasinoWageringEnabled {
		t.Fatal("expected InteractiveCasinoWageringEnabled=false for ACB/PEGI compliance")
	}
	if GamblingCompliancePosture == "" {
		t.Fatal("expected non-empty GamblingCompliancePosture")
	}
	profileIDs := []string{GambleProfileTableLowEdge, GambleProfileSlotsStandard, GambleProfileHighRoller}
	for _, pid := range profileIDs {
		p, ok := LookupGamblingProfile(pid)
		if !ok {
			t.Fatalf("missing gambling profile %q", pid)
		}
		if !p.NonInteractiveRiskOnly {
			t.Fatalf("profile %s must set NonInteractiveRiskOnly=true", pid)
		}
		if p.WinOdds != 0 {
			t.Fatalf("profile %s must set WinOdds=0, got %v", pid, p.WinOdds)
		}
		payout, won := ResolveGamblingPayout(pid, 100_000, 0.01)
		if won {
			t.Fatalf("profile %s must never produce an interactive win payout", pid)
		}
		if payout <= 0 || payout >= 100_000 {
			t.Fatalf("expected deterministic negative-EV residual for %s, got %d", pid, payout)
		}
	}
	if payout, won := ResolveGamblingPayout(GambleProfileTableLowEdge, 0, 0.5); payout != 0 || won {
		t.Fatalf("expected zero payout on zero stake, got payout=%d won=%v", payout, won)
	}
}

func TestV400Tier1SleepDietRoutineTradeOffs(t *testing.T) {
	t.Parallel()

	if bw := SleepRoutineBandwidthTradeoff(nil); bw != 0 {
		t.Fatalf("expected 0 sleep BW for nil habits, got %d", bw)
	}
	if bw := DietRoutinePrepBandwidth(nil); bw != 0 {
		t.Fatalf("expected 0 diet BW for nil habits, got %d", bw)
	}
	if mult := DietRoutineMonthlyCostMult(nil); mult != 1.0 {
		t.Fatalf("expected 1.0 diet mult for nil habits, got %v", mult)
	}
	if delta := DietRoutineLivingDeltaLocal(100_000, nil); delta != 0 {
		t.Fatalf("expected 0 diet living delta for nil habits, got %d", delta)
	}

	opt := &RoutineHealthHabits{SleepQuality: 95, DietQuality: 95}
	if bw := SleepRoutineBandwidthTradeoff(opt); bw <= 0 {
		t.Fatalf("expected optimal 95/100 sleep to cost waking BW, got %d", bw)
	}
	if st := SleepRoutineStrictRhythmStress(opt, kernel.FocusGrindCareer, nil); st <= 0 {
		t.Fatalf("expected optimal sleep + GrindCareer strict rhythm conflict stress >0, got %v", st)
	}
	allocGrind := FocusModeToRoutineAlloc(kernel.FocusGrindCareer)
	if st := SleepRoutineStrictRhythmStress(opt, kernel.FocusRecover, &allocGrind); st <= 0 {
		t.Fatalf("expected optimal sleep + heavy work routineAlloc conflict stress >0, got %v", st)
	}
	allocCalm := [6]uint8{8, 6, 6, 4, 10, 6}
	if st := SleepRoutineStrictRhythmStress(opt, kernel.FocusRecover, &allocCalm); st != 0 {
		t.Fatalf("expected balanced routineAlloc sleep conflict stress=0, got %v", st)
	}
	if bw := DietRoutinePrepBandwidth(opt); bw <= 0 {
		t.Fatalf("expected 95/100 healthy diet to require prep BW >0, got %d", bw)
	}
	if mult := DietRoutineMonthlyCostMult(opt); mult <= 1.20 {
		t.Fatalf("expected 95/100 healthy diet cost mult >1.20, got %v", mult)
	}
	if delta := DietRoutineLivingDeltaLocal(200_000, opt); delta <= 0 {
		t.Fatalf("expected positive living cost delta for 95/100 diet, got %d", delta)
	}

	fast := &RoutineHealthHabits{SleepQuality: 45, DietQuality: 30}
	if bw := SleepRoutineBandwidthTradeoff(fast); bw >= 0 {
		t.Fatalf("expected short sleep 45/100 to free waking BW (<0), got %d", bw)
	}
	if bw := DietRoutinePrepBandwidth(fast); bw >= 0 {
		t.Fatalf("expected fast diet 30/100 to save prep BW (<0), got %d", bw)
	}
	if mult := DietRoutineMonthlyCostMult(fast); mult >= 0.90 {
		t.Fatalf("expected fast diet 30/100 cost mult <0.90, got %v", mult)
	}
	if delta := DietRoutineLivingDeltaLocal(200_000, fast); delta >= 0 {
		t.Fatalf("expected negative living cost delta for fast diet, got %d", delta)
	}
}

func TestV400Tier1ClinicalOrganicOnsetAndDNR(t *testing.T) {
	t.Parallel()

	if h := OrganicOncologyMonthlyHazard(25, true, 80, 1.5); h != 0 {
		t.Fatalf("expected 0 oncology hazard under age 30, got %v", h)
	}
	hYoung := OrganicOncologyMonthlyHazard(38, false, 15, 1.0)
	hOldSmoker := OrganicOncologyMonthlyHazard(72, true, 75, 1.3)
	if hYoung <= 0 || hOldSmoker <= hYoung {
		t.Fatalf("expected oncology hazard age+smoking gradient, got young=%v oldSmoker=%v", hYoung, hOldSmoker)
	}

	hcDiab := &HealthComponent{
		Chronics: []ChronicCondition{{Kind: "diabetes", Stage: "undiagnosed", Severity: 0.6}},
	}
	organ, hOrg := OrganicOrganFailureMonthlyHazard(66, hcDiab, 1.2)
	if organ != OrganKindKidney || hOrg <= 0 {
		t.Fatalf("expected kidney failure hazard for unmanaged diabetes, got organ=%q h=%v", organ, hOrg)
	}
	hcAlc := &HealthComponent{
		Habits: []HabitTrackState{{Kind: HabitAlcohol, Stage: HabitStageDependent, ExposureMonths: 84}},
	}
	organAlc, hAlc := OrganicOrganFailureMonthlyHazard(54, hcAlc, 1.0)
	if organAlc != OrganKindLiver || hAlc <= 0 {
		t.Fatalf("expected liver failure hazard for dependent alcohol, got organ=%q h=%v", organAlc, hAlc)
	}
	hcCardio := &HealthComponent{
		Chronics: []ChronicCondition{{Kind: "cardiovascular", Stage: "undiagnosed", Severity: 0.6}},
	}
	organHeart, hHeart := OrganicOrganFailureMonthlyHazard(62, hcCardio, 1.0)
	if organHeart != OrganKindHeart || hHeart <= 0 {
		t.Fatalf("expected heart failure hazard for unmanaged cardiovascular, got organ=%q h=%v", organHeart, hHeart)
	}

	if AdvanceDirectiveDNRICUCostMult(nil) != 1.0 {
		t.Fatal("expected 1.0 ICU cost mult without DNR")
	}
	dnr := &PalliativeCareState{AdvanceDirectiveDNR: true, TerminalPrognosis: true}
	if AdvanceDirectiveDNRICUCostMult(dnr) != 0.25 {
		t.Fatalf("expected 0.25 ICU cost mult with DNR, got %v", AdvanceDirectiveDNRICUCostMult(dnr))
	}
	if AdvanceDirectiveDNRStressRelief(dnr) != -2.0 {
		t.Fatalf("expected -2.0 DNR stress relief, got %v", AdvanceDirectiveDNRStressRelief(dnr))
	}
	if AdvanceDirectiveDNRStressRelief(nil) != 0 {
		t.Fatal("expected 0 DNR stress relief when nil")
	}
}

func TestV400Tier1FearRealizationAndProbabilityRepairs(t *testing.T) {
	t.Parallel()

	whims := []ActiveWhim{
		{Kind: WhimKindFear, TemplateID: "fear_stagnant_career", ExpiresTick: 100},
		{Kind: WhimKindFear, TemplateID: "fear_outliving_friends", ExpiresTick: 100},
		{Kind: WhimKindFear, TemplateID: "fear_unfulfilled_craft", ExpiresTick: 100},
		{Kind: WhimKindFear, TemplateID: "fear_losing_roots", ExpiresTick: 100},
		{Kind: WhimKindFear, TemplateID: "fear_financial_cliff", ExpiresTick: 100},
		{Kind: WhimKindFear, TemplateID: "fear_financial_cliff", Confronted: true, ExpiresTick: 100},
	}
	stressNone := EvaluateFearRealizationStress(whims, 10, FearRealizationInput{
		Employed: true, CareerTenureMonths: 12, HasLivingContacts: true, HasActiveCraftOrHobby: true,
		AbroadMonths: 0, HasHeritageRitual: true, LiquidRunwayMonths: 6.0,
	})
	if stressNone != 0 {
		t.Fatalf("expected 0 fear realization stress when unrealized, got %v", stressNone)
	}
	stressAll := EvaluateFearRealizationStress(whims, 10, FearRealizationInput{
		Employed: false, UnemployedMonths: 8, SocialIsolationMonths: 10, HasLivingContacts: false,
		HasActiveCraftOrHobby: false, AbroadMonths: 30, HasHeritageRitual: false, UpkeepShortfall: true,
		LiquidRunwayMonths: 0.5,
	})
	if stressAll != 5.0 {
		t.Fatalf("expected capped 5.0 fear realization stress, got %v", stressAll)
	}

	wcHigh := WrongfulConvictionConditionalProb(20, true, true)
	wcLow := WrongfulConvictionConditionalProb(92, false, false)
	if wcHigh <= wcLow || wcLow < 0.015 || wcHigh > 0.18 {
		t.Fatalf("unexpected wrongful conviction bounds: low=%v high=%v", wcLow, wcHigh)
	}
	depUSA := OverstayDeportationMonthlyHazard("USA", 10, false)
	depJPN := OverstayDeportationMonthlyHazard("JPN", 10, false)
	depFlagged := OverstayDeportationMonthlyHazard("USA", 100, true)
	if depJPN <= depUSA*4.0 || depFlagged <= depUSA*10.0 {
		t.Fatalf("unexpected deportation tiers: usa=%v jpn=%v flagged=%v", depUSA, depJPN, depFlagged)
	}
	if ex := ExonerationAppealOdds(80, true, 36); ex <= 0.02 || ex >= 0.85 {
		t.Fatalf("unexpected exoneration appeal odds: %v", ex)
	}

	jpnAcq := ComputeCriminalTrialOddsForISO("JPN", 1, "moderate", 0, 50, 10, false)
	usaAcq := ComputeCriminalTrialOddsForISO("USA", 1, "moderate", 0, 50, 10, false)
	if jpnAcq.FinalOdds >= 0.03 || usaAcq.FinalOdds <= jpnAcq.FinalOdds*5.0 {
		t.Fatalf("expected JPN acquittal far lower than USA: jpn=%v usa=%v", jpnAcq.FinalOdds, usaAcq.FinalOdds)
	}

	if upsc := CivilServiceExamForISO("IND"); upsc.BaseOdds > 0.02 {
		t.Fatalf("expected UPSC BaseOdds <= 0.02, got %v", upsc.BaseOdds)
	}
	if gk := CivilServiceExamForISO("CHN"); gk.BaseOdds > 0.04 {
		t.Fatalf("expected Guokao BaseOdds <= 0.04, got %v", gk.BaseOdds)
	}

	natARE := ComputeNaturalizationOddsForISO("ARE", 120, 60, 90, "")
	natUSA := ComputeNaturalizationOddsForISO("USA", 60, 60, 90, "")
	if natARE.FinalOdds >= 0.05 || natUSA.FinalOdds <= 0.50 {
		t.Fatalf("expected ARE naturalization near-zero and USA high: are=%v usa=%v", natARE.FinalOdds, natUSA.FinalOdds)
	}
	asyJPN := ComputeAsylumRecognitionOddsForDest("JPN", 25, 0.8, true, false, 0.2)
	asyDEU := ComputeAsylumRecognitionOddsForDest("DEU", 25, 0.8, true, false, 0.2)
	if asyJPN.FinalOdds >= 0.15 || asyDEU.FinalOdds <= asyJPN.FinalOdds*3.0 {
		t.Fatalf("expected JPN asylum recognition far lower than DEU: jpn=%v deu=%v", asyJPN.FinalOdds, asyDEU.FinalOdds)
	}
	if ComputeAsylumAppealOdds("USA", true) <= ComputeAsylumAppealOdds("USA", false) {
		t.Fatal("expected legal counsel to raise asylum appeal odds")
	}

	intFresh := ComputeInterviewOdds(InterviewOddsInput{
		Edu: 75, Rep: 40, Unemp: 0.04, Career: CareerDef{ID: "software_engineer", MinEducation: 55, Rung: 2},
		AgeYears: 32, UnemployedMonths: 1, Innate: DefaultInnateAttributes(),
	})
	intScarred := ComputeInterviewOdds(InterviewOddsInput{
		Edu: 75, Rep: 40, Unemp: 0.04, Career: CareerDef{ID: "software_engineer", MinEducation: 55, Rung: 2},
		AgeYears: 58, UnemployedMonths: 18, Innate: DefaultInnateAttributes(),
	})
	if intScarred.FinalOdds >= intFresh.FinalOdds {
		t.Fatalf("expected unemployment duration + age 58 to reduce interview odds: fresh=%v scarred=%v", intFresh.FinalOdds, intScarred.FinalOdds)
	}

	hBadInst := MonthlyBusinessFailureHazardWithContext(12, "retail", 0.01, false, 1.0, 60, DefaultInnateAttributes(), nil, 0, false, 6, 30, 0.55, 0)
	hSerial := MonthlyBusinessFailureHazardWithContext(12, "retail", 0.01, false, 1.0, 60, DefaultInnateAttributes(), nil, 0, false, 6, 80, 0.10, 2)
	if hSerial >= hBadInst {
		t.Fatalf("expected serial founder in strong institutions to have lower failure hazard: serial=%v badInst=%v", hSerial, hBadInst)
	}

	cLowW := MonthlyUnplannedConceptionProbWithAdherence(26, ContraceptionBarrierPill, 90, 20, 4)
	cHighW := MonthlyUnplannedConceptionProbWithAdherence(26, ContraceptionBarrierPill, 90, 20, 18)
	if cHighW >= cLowW || cLowW <= 0 {
		t.Fatalf("expected higher willpower adherence to lower oral pill failure: highW=%v lowW=%v", cHighW, cLowW)
	}

	mPrime := ComputeMortgageUnderwritingOdds(760, 0.28, 0.80, false)
	mSub := ComputeMortgageUnderwritingOdds(580, 0.48, 0.95, true)
	if mSub.FinalOdds >= mPrime.FinalOdds {
		t.Fatalf("expected subprime+crisis mortgage odds < prime: sub=%v prime=%v", mSub.FinalOdds, mPrime.FinalOdds)
	}
	rng := kernel.SplitRNG(40009, "angel_pareto", 1, 1)
	maxMult := 0.0
	for i := 0; i < 4000; i++ {
		_, mult := RollAngelExitMultiple(rng, 0.10, 0.05)
		if mult > maxMult {
			maxMult = mult
		}
	}
	if maxMult <= 25.0 || maxMult > 250.0 {
		t.Fatalf("expected Pareto angel exit tail >25x and <=250x, got maxMult=%v", maxMult)
	}
	if mag := MagnetAdmissionOdds(MagnetGiftedScience, 88, 85, DefaultInnateAttributes(), nil, ""); mag <= 0.05 || mag >= 0.95 {
		t.Fatalf("expected bounded log-odds magnet admission prob, got %v", mag)
	}
}
