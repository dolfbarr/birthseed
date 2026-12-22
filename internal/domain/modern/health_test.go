package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestHealthComponentRegistrationAndHelpers(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ent := &kernel.Entity{ID: 77, Kind: kernel.KindPerson, Alive: true}
	orig := modern.HealthComponent{
		Acute: &modern.AcuteEpisode{
			Kind: "viral_uri", Vector: "cmnn", Severity: "mild", MonthsLeft: 1, TreatedTier: "public", StartedAtTick: 10,
		},
		Injury: &modern.InjuryCondition{
			Kind: "sprain_minor", Severity: "minor", MonthsLeft: 2, BandwidthPen: 10, EfficiencyPen: -0.10, PausesSports: true, StartedAtTick: 9,
		},
		Chronics: []modern.ChronicCondition{
			{Kind: "hypertension", Stage: "managed", Severity: 0.4, OnsetTick: 4, DiagnosedAtTick: 5},
			{Kind: "copd", Stage: "undiagnosed", Severity: 0.7, OnsetTick: 8},
		},
		Pets: []modern.PetRecord{
			{ID: "pet_12_1", Species: "dog", NameKey: "modern.pet.name.dog.0", AgeMonths: 24, LifespanMonths: 144, Health: 90, AdoptedAtTick: 12},
		},
		TherapyActive:            true,
		TherapyStreakMonths:      3,
		AcquiredMobilityImpaired: false,
	}
	if err := kernel.SetComponent(ent, reg, modern.CompHealth, orig); err != nil {
		t.Fatalf("SetComponent CompHealth: %v", err)
	}
	got, ok, err := kernel.GetComponent[modern.HealthComponent](ent, reg, modern.CompHealth)
	if err != nil || !ok || got.Acute == nil || got.Injury == nil || len(got.Pets) != 1 {
		t.Fatalf("GetComponent CompHealth mismatch: %+v ok=%v err=%v", got, ok, err)
	}

	if modern.HasMobilityLimitation(nil, nil) {
		t.Fatal("unexpected mobility limitation on empty state")
	}
	if !modern.HasMobilityLimitation([]string{modern.CongLame}, nil) {
		t.Fatal("expected congenital lame to trigger mobility limitation")
	}
	if !modern.HasMobilityLimitation(nil, &modern.HealthComponent{AcquiredMobilityImpaired: true}) {
		t.Fatal("expected acquired mobility limitation")
	}

	updated := modern.UpsertChronic(orig.Chronics, modern.ChronicCondition{Kind: "diabetes_t2", Stage: "managed"})
	updated = modern.UpsertChronic(updated, modern.ChronicCondition{Kind: "hypertension", Stage: "uncontrolled"})
	if len(updated) != 3 || updated[0].Kind != "copd" || updated[1].Kind != "diabetes_t2" || updated[2].Stage != "uncontrolled" {
		t.Fatalf("unexpected sorted UpsertChronic output: %+v", updated)
	}
	got.Chronics = updated
	bioDelta := modern.RecomputeChronicBioAge(updated)
	if math.Abs(bioDelta-(4.0+1.0+2.0)) > 1e-9 {
		t.Fatalf("expected chronic bio age 7.0, got %v", bioDelta)
	}
	got.ChronicBioAgeYears = bioDelta
	got.HabitBioAgeYears = 1.5
	pc := modern.PersonComponent{AgeYears: 40, BioAgeOffsetYears: 2.0}
	if eff := modern.EffectiveBioAge(40, pc, &got); math.Abs(eff-46.5) > 1e-9 {
		t.Fatalf("expected EffectiveBioAge 46.5, got %v", eff)
	}
	if effZero := modern.EffectiveBioAge(1, modern.PersonComponent{BioAgeOffsetYears: 5.0}, nil); effZero != 0 {
		t.Fatalf("expected EffectiveBioAge floor 0, got %v", effZero)
	}

	if _, ok := modern.HasChronic(nil, "copd"); ok {
		t.Fatal("expected false on nil HealthComponent")
	}
	if c, ok := modern.HasChronic(&got, "copd"); !ok || c.Stage != "undiagnosed" {
		t.Fatalf("expected copd match, got %+v ok=%v", c, ok)
	}
	if !modern.HasActivePaidPet(&got) {
		t.Fatal("expected active paid pet")
	}
	if modern.HasActivePaidPet(&modern.HealthComponent{Pets: []modern.PetRecord{{ShortfallMonths: 2}}}) {
		t.Fatal("expected lapsed pet not to count as active paid")
	}
}

func TestCountryHealthProfilesPaidSickAndOOP(t *testing.T) {
	t.Parallel()

	usa := modern.HealthProfileFor(modern.CountryComponent{ISO3: "USA"})
	deu := modern.HealthProfileFor(modern.CountryComponent{ISO3: "DEU"})
	nga := modern.HealthProfileFor(modern.CountryComponent{ISO3: "NGA"})
	if usa.Regime != modern.HealthRegimeMEP || deu.Regime != modern.HealthRegimeUSI || nga.Regime != modern.HealthRegimeHOP {
		t.Fatalf("unexpected Core-6 regimes: usa=%+v deu=%+v nga=%+v", usa, deu, nga)
	}

	override := modern.HealthProfileFor(modern.CountryComponent{
		ISO3:               "USA",
		HealthcareRegime:   modern.HealthRegimeUTF,
		HealthcareOOPShare: 0.14,
		PaidSickTier:       modern.PaidSickComprehensive,
		Region:             "north_america",
		IllnessRiskMult:    0.80,
		TobaccoPrev:        0.10,
		AUDPrev:            0.05,
	})
	if override.Regime != modern.HealthRegimeUTF || override.PaidSickTier != modern.PaidSickComprehensive || override.OOPShare != 0.14 {
		t.Fatalf("country override not respected: %+v", override)
	}

	fallbackHi := modern.HealthProfileForISO("ZZH", "europe", 35000, 30)
	fallbackMid := modern.HealthProfileForISO("ZZM", "europe", 15000, 74)
	fallbackLo := modern.HealthProfileForISO("ZZL", "sub_saharan_africa", 4000, 61)
	if fallbackHi.Regime != modern.HealthRegimeUTF || fallbackMid.Regime != modern.HealthRegimeMEP || fallbackLo.Regime != modern.HealthRegimeHOP {
		t.Fatalf("unexpected income-band fallbacks: hi=%+v mid=%+v lo=%+v", fallbackHi, fallbackMid, fallbackLo)
	}

	if modern.HealthRegimePricingTier(modern.HealthRegimeUTF) != modern.HealthcareRegimeUniversal ||
		modern.HealthRegimePricingTier(modern.HealthRegimeMEP) != modern.HealthcareRegimeMixedEmployer ||
		modern.HealthRegimePricingTier(modern.HealthRegimeHOP) != modern.HealthcareRegimeOutOfPocket {
		t.Fatal("pricing tier mapping mismatch")
	}

	if modern.PaidSickRatio(modern.PaidSickComprehensive, 1, false, false) != 1.0 ||
		modern.PaidSickRatio(modern.PaidSickComprehensive, 6, false, false) != 0.75 ||
		modern.PaidSickRatio(modern.PaidSickComprehensive, 13, false, false) != 0.0 {
		t.Fatal("comprehensive paid sick curve mismatch")
	}
	if modern.PaidSickRatio(modern.PaidSickModerate, 1, false, false) != 0.70 ||
		modern.PaidSickRatio(modern.PaidSickModerate, 4, false, false) != 0.55 ||
		modern.PaidSickRatio(modern.PaidSickModerate, 7, false, false) != 0.0 {
		t.Fatal("moderate paid sick curve mismatch")
	}
	if modern.PaidSickRatio(modern.PaidSickMinimal, 1, true, false) != 0.50 ||
		modern.PaidSickRatio(modern.PaidSickMinimal, 1, false, false) != 0.0 {
		t.Fatal("minimal paid sick curve mismatch")
	}

	// Uninsured informal US patient faces elevated MEP OOP burden vs insured formal worker.
	oopUninsured := modern.EffectiveMedicalOOPFraction(usa, modern.ItemAggregateEffects{}, false, false)
	oopInsured := modern.EffectiveMedicalOOPFraction(usa, modern.ItemAggregateEffects{MedicalCostDiscount: 0.70}, true, false)
	oopPrivateDE := modern.EffectiveMedicalOOPFraction(deu, modern.ItemAggregateEffects{}, true, true)
	if oopUninsured <= oopInsured || math.Abs(oopPrivateDE-0.45) > 1e-9 {
		t.Fatalf("unexpected OOP fractions: uninsured=%v insured=%v privateDE=%v", oopUninsured, oopInsured, oopPrivateDE)
	}
}

func TestGompertzParamsMortalityParityWearAndDeathCause(t *testing.T) {
	t.Parallel()

	core6 := []struct {
		iso string
		le  float64
	}{
		{"USA", 79.1},
		{"DEU", 81.4},
		{"JPN", 84.8},
		{"SGP", 84.1},
		{"TUR", 78.2},
		{"NGA", 55.4},
	}
	for _, tc := range core6 {
		cc := modern.CountryComponent{ISO3: tc.iso, LifeExpectancy: tc.le}
		prof := modern.HealthProfileFor(cc)
		lambda, alpha := modern.SolveGompertzParams(tc.le, prof.IllnessRiskMult)
		if lambda <= 0 || alpha <= 0 {
			t.Fatalf("%s SolveGompertzParams returned invalid lambda=%v alpha=%v", tc.iso, lambda, alpha)
		}

		// Verify raw hazard is active from Age 0 (zero <50 artificial shield) and climbs with age.
		entYouth := &kernel.Entity{ID: 1, Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 80}}
		entMid := &kernel.Entity{ID: 2, Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 80}}
		entOld := &kernel.Entity{ID: 3, Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 40}}

		q10 := modern.ComputeMonthlyMortalityHazard(cc, entYouth, modern.PersonComponent{AgeYears: 10}, nil, 1.0, 12)
		q35 := modern.ComputeMonthlyMortalityHazard(cc, entMid, modern.PersonComponent{AgeYears: 35}, nil, 1.0, 12)
		q80 := modern.ComputeMonthlyMortalityHazard(cc, entOld, modern.PersonComponent{AgeYears: 80}, &modern.HealthComponent{
			Chronics: []modern.ChronicCondition{{Kind: "cardiovascular", Stage: "uncontrolled"}},
			Acute:    &modern.AcuteEpisode{Severity: "severe", TreatedTier: "none"},
		}, 1.0, 12)
		if q10 <= 0 || q35 <= q10 || q80 <= q35 {
			t.Fatalf("%s expected positive monotonic mortality hazard Age 10 -> 35 -> 80, got q10=%v q35=%v q80=%v", tc.iso, q10, q35, q80)
		}
	}

	if wYoung := modern.MonthlyAgingHealthWear(20, modern.InnateAttributes{}, nil); wYoung != 0 {
		t.Fatalf("expected zero wear below age 25, got %v", wYoung)
	}
	w44 := modern.MonthlyAgingHealthWear(44, modern.InnateAttributes{}, nil)
	w70 := modern.MonthlyAgingHealthWear(70, modern.InnateAttributes{Physique: 15}, nil)
	if w44 <= 0 || w70 <= w44 {
		t.Fatalf("expected smooth positive Strehler-Mildvan wear rising 44->70, got w44=%v w70=%v", w44, w70)
	}

	if c := modern.PickDeathCauseKey(40, 80, 30, false, &modern.HealthComponent{Injury: &modern.InjuryCondition{Severity: "severe"}}); c != modern.DeathCauseInjuryTrauma {
		t.Fatalf("expected injury_trauma, got %s", c)
	}
	if c := modern.PickDeathCauseKey(40, 80, 30, false, &modern.HealthComponent{Acute: &modern.AcuteEpisode{Kind: "pneumonia", Vector: "cmnn", Severity: "severe"}}); c != modern.DeathCauseInfectiousDisease {
		t.Fatalf("expected infectious_disease, got %s", c)
	}
	if c := modern.PickDeathCauseKey(50, 80, 30, false, &modern.HealthComponent{Chronics: []modern.ChronicCondition{{Kind: "cardiovascular"}}}); c != modern.DeathCauseCardiovascular {
		t.Fatalf("expected cardiovascular, got %s", c)
	}
	if c := modern.PickDeathCauseKey(55, 80, 92, true, nil); c != modern.DeathCauseChronicBurnout {
		t.Fatalf("expected chronic_burnout, got %s", c)
	}
	if c := modern.PickDeathCauseKey(82, 82, 20, false, nil); c != modern.DeathCauseOldAge {
		t.Fatalf("expected old_age, got %s", c)
	}
}

func TestAggregateActorItemInjuryRiskLogOdds(t *testing.T) {
	t.Parallel()

	ws, reg, actorID, cc, city := newPricingWorld()

	cat := pricingCatalog{
		"city_bicycle": {ID: "city_bicycle", Slot: "commute", BasePrice: 60_000, Effects: kernel.ItemFunctionalEffects{InjuryRiskLogOdds: 0.25}},
		"commuter_car": {ID: "commuter_car", Slot: "commute_car", BasePrice: 1_500_000, Effects: kernel.ItemFunctionalEffects{InjuryRiskLogOdds: -0.35}},
	}
	for _, id := range []string{"city_bicycle", "commuter_car"} {
		it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
		_ = kernel.SetComponent(it, reg, modern.CompItem, modern.ItemComponent{DefID: id, Currency: "usd"})
		ws.Graph.Add(kernel.Relation{From: actorID, To: it.ID, Kind: kernel.RelOwns, Strength: 100})
	}
	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	agg := modern.AggregateActorItemEffects(ws, reg, cat, actorID, city, cc, &pc, nil)
	if math.Abs(agg.InjuryRiskLogOdds-(-0.10)) > 1e-9 {
		t.Fatalf("expected combined InjuryRiskLogOdds -0.10, got %v", agg.InjuryRiskLogOdds)
	}
	feeFull := modern.ComputeHealthServiceCostLocal(ws, reg, city, cc, 10_000, 1.0)
	feeOOP := modern.ComputeHealthServiceCostLocal(ws, reg, city, cc, 10_000, 0.25)
	if feeFull <= feeOOP || feeOOP <= 0 || modern.ComputeHealthServiceCostLocal(ws, reg, city, cc, 0, 1.0) != 0 {
		t.Fatalf("unexpected service costs: full=%d oop=%d", feeFull, feeOOP)
	}
}
