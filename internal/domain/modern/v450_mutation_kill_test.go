package modern

import (
	"math"
	"slices"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450MutationKillsDomainModernExactCalculators(t *testing.T) {
	t.Parallel()

	// 1. Kills agency_rhythm_sanctuary_v2230.go:330 (|| -> && on !Employed && UnemployedMonths>=6 || Employed && CareerTenureMonths>=36).
	whims := []ActiveWhim{{Kind: WhimKindFear, TemplateID: "fear_stagnant_career", ExpiresTick: 100}}
	penUnemp := EvaluateFearRealizationStress(whims, 10, FearRealizationInput{Employed: false, UnemployedMonths: 8})
	if math.Abs(penUnemp-2.5) > 1e-6 {
		t.Fatalf("EvaluateFearRealizationStress(unemployed 8m) = %.2f, want 2.5", penUnemp)
	}
	penStag := EvaluateFearRealizationStress(whims, 10, FearRealizationInput{Employed: true, CareerTenureMonths: 40})
	if math.Abs(penStag-2.5) > 1e-6 {
		t.Fatalf("EvaluateFearRealizationStress(stagnant 40m) = %.2f, want 2.5", penStag)
	}

	// 2. Kills aptitude.go:474 (>= -> > on in.AgeYears >= 12 for EarnedAddicted / EarnedAnxious).
	traits12 := EvaluateEarnedTraits(EarnedTraitInput{AgeYears: 12, ActiveDependentHabits: 1, Stress: 70})
	if !slices.Contains(traits12, EarnedAddicted) || !slices.Contains(traits12, EarnedAnxious) {
		t.Fatalf("EvaluateEarnedTraits(age=12, addicted+stress=70) = %v, want EarnedAddicted & EarnedAnxious", traits12)
	}

	// 3. Kills careers_exams_v2170.go:171 (/ -> * on float64(mc.Price)/commodityBaselineMinor).
	ws := kernel.NewWorldState(1, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "USD"}}, 1, 2, 3)
	comps := kernel.NewComponentRegistry()
	if err := RegisterAll(comps); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	mEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	if err := kernel.SetComponent(mEnt, comps, CompMarket, MarketComponent{
		AssetClass: AssetClassCommodity,
		Price:      11_400, // ratio = 11400 / 9500 = 1.2 -> delta = 0.2 * 0.45 = +0.09 -> mult = 1.09
	}); err != nil {
		t.Fatalf("SetComponent market: %v", err)
	}
	cm := CommodityCycleMultiplier(ws, comps, 0)
	if math.Abs(cm-1.09) > 1e-4 {
		t.Fatalf("CommodityCycleMultiplier(price=11400) = %.6f, want 1.0900", cm)
	}

	// 4. Kills clinical_v2190.go:538 (- -> + on 1.0 - (68.0 - diet)*0.0045 in DietRoutineMonthlyCostMult).
	cheapDiet := DietRoutineMonthlyCostMult(&RoutineHealthHabits{DietQuality: 30})
	// 1.0 - (68 - 30)*0.0045 = 1.0 - 0.171 = 0.829
	if math.Abs(cheapDiet-0.829) > 1e-4 {
		t.Fatalf("DietRoutineMonthlyCostMult(diet=30) = %.6f, want 0.8290", cheapDiet)
	}

	// 5. Kills crime.go:314 (* -> / on -0.06 * float64(inn.Intellect - 10) in ComputeOffenseDetectionOdds).
	detSmart := ComputeOffenseDetectionOdds(OffenseDetectionInput{
		Def:           OffenseDef{BaseArrestOdds: 0.30, Tier: 1},
		Innate:        InnateAttributes{Intellect: 16, Physique: 10, Charisma: 10, Willpower: 10, Luck: 10},
		ClearanceMult: 1.0,
	})
	detBase := ComputeOffenseDetectionOdds(OffenseDetectionInput{
		Def:           OffenseDef{BaseArrestOdds: 0.30, Tier: 1},
		Innate:        InnateAttributes{Intellect: 10, Physique: 10, Charisma: 10, Willpower: 10, Luck: 10},
		ClearanceMult: 1.0,
	})
	// Intellect 16 -> opsec delta = -0.36; if * -> /, delta = -0.06/6 = -0.01 (far smaller drop).
	var opsecDelta float64
	for _, f := range detSmart.Factors {
		if f.LabelKey == "modern.odds.opsec" {
			opsecDelta = f.Delta
		}
	}
	if opsecDelta >= -0.05 || detSmart.FinalOdds >= detBase.FinalOdds {
		t.Fatalf("ComputeOffenseDetectionOdds(INT=16) opsecDelta=%.4f final=%.4f base=%.4f, want significant negative opsecDelta", opsecDelta, detSmart.FinalOdds, detBase.FinalOdds)
	}

	// 6. Kills education.go:215 (+ -> - on 1.35 + 0.80*clampedLabour in schoolGapWealthMultiplier).
	wMult := schoolGapWealthMultiplier(FamilyClassWorkingClass, 0.25, "")
	if math.Abs(wMult-1.55) > 1e-6 {
		t.Fatalf("schoolGapWealthMultiplier(working, 0.25) = %.4f, want 1.55", wMult)
	}

	// 7. Kills governance.go:213 (== -> != on regimeType == "absolute_monarchy" ... in DeriveCountryGovernance).
	govMono := DeriveCountryGovernance("ZZZ", "Asia", "absolute_monarchy", 15000, 0.70)
	if govMono.SentencingTier != SentencingPunitive {
		t.Fatalf("DeriveCountryGovernance(absolute_monarchy) = %q, want %q", govMono.SentencingTier, SentencingPunitive)
	}
	govDem := DeriveCountryGovernance("ZZZ", "Americas", "parliamentary_democracy", 15000, 0.70)
	if govDem.SentencingTier != SentencingStandard {
		t.Fatalf("DeriveCountryGovernance(parliamentary_democracy) = %q, want %q", govDem.SentencingTier, SentencingStandard)
	}

	// 8. Kills health_country.go:302 (* -> / on 1.0 + (76.0 - lifeExp)*0.045 in HealthProfileForISO).
	hp := HealthProfileForISO("ZZZ", "Asia", 15000, 66.0)
	// 1.0 + 10 * 0.045 = 1.45 (if * -> /, 1.0 + 10/0.045 -> clamped to 2.30)
	if math.Abs(hp.IllnessRiskMult-1.45) > 1e-4 {
		t.Fatalf("HealthProfileForISO(ZZZ, lifeExp=66) IllnessRiskMult = %.4f, want 1.45", hp.IllnessRiskMult)
	}

	// 9. Kills housing_credit.go:522 (* -> / on float64(scaledMedianWage)*0.23*colElast in ComputeBaseLivingCost).
	liv := ComputeBaseLivingCost(500_000, 1.0, "modest")
	// 500_000 * 0.23 * 1.0 * LifestyleLivingMult("modest")
	wantLiv := kernel.Amount(math.Round(500_000.0 * 0.23 * LifestyleLivingMult("modest")))
	if liv != wantLiv {
		t.Fatalf("ComputeBaseLivingCost(500000, 1.0, modest) = %d, want %d", liv, wantLiv)
	}

	// 10. Kills languages_v140.go:445 (&& -> || on bcms(isoA) && bcms(isoB)).
	if LanguagesMatch(LangLocalNational+":SRB", LangLocalNational+":POL") {
		t.Fatalf("SRB and POL must not be mutually intelligible via BCMS")
	}
	if !LanguagesMatch(LangLocalNational+":SRB", LangLocalNational+":HRV") {
		t.Fatalf("SRB and HRV must be mutually intelligible via BCMS")
	}

	// 11. Kills lifecycle_v240.go:49 (&& -> || on ageYears >= 6 && ageYears <= 11 in YouthAllowanceAgeBandMult).
	if got := YouthAllowanceAgeBandMult(3); got != 0 {
		t.Fatalf("YouthAllowanceAgeBandMult(3) = %.2f, want 0", got)
	}
	if got := YouthAllowanceAgeBandMult(8); math.Abs(got-0.35) > 1e-6 {
		t.Fatalf("YouthAllowanceAgeBandMult(8) = %.2f, want 0.35", got)
	}
	if got := YouthAllowanceAgeBandMult(13); math.Abs(got-0.75) > 1e-6 {
		t.Fatalf("YouthAllowanceAgeBandMult(13) = %.2f, want 0.75", got)
	}

	// 12. Kills macro_first_principles_v2180.go:519 (- -> + on 1.15 - 0.65*resil in ComputeActuarialInsuranceQuotes).
	qHighResil := ComputeActuarialInsuranceQuotes(
		CityComponent{SeismicAnnualProb: 0.10, BuildingCodeResilience: 0.90},
		CountryComponent{ISO3: "USA", InsurancePenetration: 0.10, HealthcareOOPShare: 0.20},
		35, 0, false, 10_000_000, 500_000, 10.0,
	)
	qLowResil := ComputeActuarialInsuranceQuotes(
		CityComponent{SeismicAnnualProb: 0.10, BuildingCodeResilience: 0.20},
		CountryComponent{ISO3: "USA", InsurancePenetration: 0.10, HealthcareOOPShare: 0.20},
		35, 0, false, 10_000_000, 500_000, 10.0,
	)
	if qHighResil.HomeRenterMonthly >= qLowResil.HomeRenterMonthly {
		t.Fatalf("higher building resilience must reduce HomeRenterMonthly insurance: high=%d low=%d", qHighResil.HomeRenterMonthly, qLowResil.HomeRenterMonthly)
	}

	// 13. Kills mobility_v140.go:721 (/ -> * on float64(stayMonths-reqMonths)/12.0 in ComputeNaturalizationOddsForISO).
	nat := ComputeNaturalizationOddsForISO("USA", 72, 60, 40, LegalStatusClean)
	natLong := ComputeNaturalizationOddsForISO("USA", 96, 60, 40, LegalStatusClean)
	// At 72m vs 60m, extraYrs = 1.0 -> logOdds +0.30; at 96m, extraYrs = 3.0 -> +0.90 (strictly higher).
	// If / -> *, BOTH clamp immediately to +0.90 so nat.FinalOdds == natLong.FinalOdds!
	if nat.FinalOdds >= natLong.FinalOdds {
		t.Fatalf("ComputeNaturalizationOddsForISO(72m)=%.4f must be < (96m)=%.4f", nat.FinalOdds, natLong.FinalOdds)
	}

	// 14. Kills politics_v2200.go:627 (* -> / on 0.25*macroStress / 0.45*boomMarketPull in ComputeVoterBlocs).
	blocs := ComputeVoterBlocs(CountryComponent{GDPPerCapitaUSD: 45000, WealthGini: 0.40}, 0.03, 0.02, 0.04, 0.80)
	var midBloc VoterBloc
	for _, b := range blocs {
		if b.ID == "middle" {
			midBloc = b
		}
	}
	if midBloc.ID == "" || midBloc.EconAxis > 0.60 || midBloc.EconAxis < -0.50 {
		t.Fatalf("ComputeVoterBlocs middle bloc EconAxis = %.4f, out of expected moderate band", midBloc.EconAxis)
	}

	// 15. Kills relationships_v121.go:414 (* -> / on (trust-50)*0.022 / (strain-50)*0.028 / charismaBias*2.5 in DisputeActUltimatum).
	ult := ComputeDisputeResolutionOdds(DisputeActUltimatum, 60, 50, 0.10, nil, false)
	ultHigh := ComputeDisputeResolutionOdds(DisputeActUltimatum, 80, 50, 0.10, nil, false)
	// With *0.022: trust=60 gives +0.22 (FinalOdds ~0.51), trust=80 gives +0.66 (FinalOdds ~0.62).
	// If * -> /, BOTH saturate at max 0.85!
	if ult.FinalOdds >= 0.70 || ult.FinalOdds >= ultHigh.FinalOdds {
		t.Fatalf("DisputeActUltimatum(trust=60)=%.4f vs (trust=80)=%.4f must be unsaturated and strictly increasing", ult.FinalOdds, ultHigh.FinalOdds)
	}

	// 16. Kills relocation_v140.go:50 (/ -> * on distKm/8000.0 in ComputeRelocationCostLocal international).
	// distKm = 4000 -> baseMult = 0.65 + 0.35*(4000/8000) = 0.825 -> cost = 82500.
	// If / -> *, distKm*8000 clamps to 1.5 -> baseMult = 1.175 -> cost = 117500.
	relCost := ComputeRelocationCostLocal(false, 4000, 100_000, 100_000, false, 0, false)
	if relCost != 82_500 {
		t.Fatalf("ComputeRelocationCostLocal(intl, 4000km, 100k) = %d, want 82500", relCost)
	}

	// 17. Kills stress.go:168 (>= -> > on m >= 0 in ComputeChildBurden).
	// Newborn at 0 months MUST contribute non-zero parenting bandwidth and ambient stress.
	bw0, stress0 := ComputeChildBurden([]int{0}, false, false, "")
	if bw0 <= 0 || stress0 <= 0 {
		t.Fatalf("ComputeChildBurden([0]) = (bw=%d, stress=%.2f), want both > 0", bw0, stress0)
	}

	// 18. Kills tuition_tiers.go:911 (|| -> && on sameBloc || sameFam for UniTier2NationalFlagship).
	// USA and CAN share EduRegionNorthAmerica (sameFam=true) but NOT a mobility bloc (sameBloc=false).
	degUSA := []EarnedDegree{{Tier: DegreeBachelors, CountryISO3: "USA", InstitutionTier: UniTier2NationalFlagship}}
	baseDelta := UniTierHiringDelta(degUSA, 2)
	canDelta := UniTierHiringDeltaForWorkISO(degUSA, 2, "CAN")
	if math.Abs((canDelta-baseDelta)-0.02) > 1e-6 {
		t.Fatalf("UniTierHiringDeltaForWorkISO(USA->CAN, Tier2) diff = %.4f, want +0.02", canDelta-baseDelta)
	}

	// 19. Kills identity_family_law.go:123 (|| -> && on exprRestr || u == UnionCriminalizedPrison || u == UnionCriminalizedCapital).
	// Check a country with expression restrictions but without prison/capital criminalization vs unrestricted.
	sRestr := deriveSocialAcceptanceBand("ZZZ", UnionUnrecognizedLegal, true, ParentingProhibited, GenderLGRRestricted, GenderMedBanned)
	sOpen := deriveSocialAcceptanceBand("ZZZ", UnionUnrecognizedLegal, false, ParentingProhibited, GenderLGRRestricted, GenderMedBanned)
	if sRestr >= sOpen {
		t.Fatalf("deriveSocialAcceptanceBand(exprRestr=true)=%d must be < (exprRestr=false)=%d", sRestr, sOpen)
	}

	// 20. Kills bankruptcy.go:203 (<= -> < on garnish <= 0 in ComputeGarnishedBankruptcyAmount) — exact boundary check.
	if g := ComputeGarnishedBankruptcyAmount(55_000, 100_000); g != 0 {
		t.Fatalf("ComputeGarnishedBankruptcyAmount(exact 55%% floor) = %d, want 0", g)
	}
	if g := ComputeGarnishedBankruptcyAmount(100_000, 100_000); g != 9_000 {
		t.Fatalf("ComputeGarnishedBankruptcyAmount(100k, 100k) = %d, want 9000", g)
	}

	// 21. Kills parenting_v130.go:563 (|| -> && on len(pc.Degrees) > 0 || len(pc.EarnedDegrees) > 0).
	pcDeg := PersonComponent{
		Degrees: []string{"bachelors"},
		Innate:  InnateAttributes{Intellect: 16, Physique: 10, Charisma: 10, Willpower: 14, Luck: 10},
	}
	choice := SelectAdultChildCareer(pcDeg, 75, 42, 99, 240)
	if choice.CareerDefID == "" {
		t.Fatalf("SelectAdultChildCareer returned empty CareerDefID")
	}

	// 22. Kills romance.go:824 (/ -> * on math.Round(clampApt(score, 0, 100)*10)/10 in ComputeCompatibility).
	pcA := PersonComponent{BiologicalSex: BioSexMale, GenderIdentity: GenderMan, RomanticOrientation: OrientHetero, Innate: InnateAttributes{Intellect: 12, Charisma: 12, Willpower: 12, Physique: 12, Luck: 12}}
	pcB := PersonComponent{BiologicalSex: BioSexFemale, GenderIdentity: GenderWoman, RomanticOrientation: OrientHetero, Innate: InnateAttributes{Intellect: 12, Charisma: 12, Willpower: 12, Physique: 12, Luck: 12}}
	compat := ComputeCompatibility(CompatibilityInput{
		Seed:     42,
		ActorID:  1,
		TargetID: 2,
		Actor:    pcA,
		Target:   pcB,
	})
	if !compat.Eligible || compat.Score <= 0 || compat.Score > 100 {
		t.Fatalf("ComputeCompatibility returned out-of-range score: %+v", compat)
	}
}
