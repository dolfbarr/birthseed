package modern_test

import (
	"math"
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV500BuildBiasContextAndDominantReligion(t *testing.T) {
	t.Parallel()
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(5001, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "IND", RuleOfLaw: 62, IncomeGini: 0.44,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, SettlementTier: modern.SettlementMetro, Population: 12_000_000,
	})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 3})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, CreatedAt: 1})

	pc := modern.PersonComponent{
		AgeYears:             34,
		BiologicalSex:        modern.BioSexFemale,
		GenderIdentity:       modern.GenderWoman,
		RomanticOrientation:  modern.OrientHetero,
		CitizenshipCountryID: ctry.ID,
		ResidenceCountryID:   ctry.ID,
		ResidenceCityID:      city.ID,
		SocialStratum:        modern.StratumINDSC,
		ReligionID:           string(modern.ReligionSunniIslam),
		FamilyWealthClass:    modern.FamilyClassWorkingClass,
		UnionActive:          true,
		LanguageFluencies:    map[string]float64{"hi": 50},
		Disability: &modern.DisabilityProfile{
			VisionTier:            modern.VisionTierLowVision,
			MobilityGMFCS:         2,
			Autism:                true,
			AccommodationsGranted: true,
		},
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Injury: &modern.InjuryCondition{Kind: "mobility", EfficiencyPen: 0.40},
	})

	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ctry, reg, modern.CompCountry)
	ci, _, _ := kernel.GetComponent[modern.CityComponent](city, reg, modern.CompCity)
	bIn := modern.BuildBiasContext(ws, reg, actor, pc, ci, cc, "tech", 3, true, modern.ContentFilterClassroom, true)
	if bIn.CityCosmopolitanism != 0.80 || !bIn.HasChildUnder6 || !bIn.HasAccommodation || bIn.ReligionMatchesMajority || bIn.IsEthnicMajority {
		t.Fatalf("unexpected BuildBiasContext output: %+v", bIn)
	}
	if bIn.DisabilitySeverity < 0.45 {
		t.Fatalf("expected disability severity >= 0.45, got %.2f", bIn.DisabilitySeverity)
	}
	out := modern.EvaluateStructuralBias(bIn)
	if !out.SuppressHarassmentScenes || out.DocumentaryFramingNote != modern.ClassroomDocumentaryFramingKey {
		t.Fatalf("expected classroom framing and suppression, got %+v", out)
	}

	// Cover additional settlement tiers, CEFR bands, foreign citizen, and dominant religion branches.
	for _, tier := range []string{modern.SettlementUrban, modern.SettlementPeriUrban, modern.SettlementRural, ""} {
		ciT := modern.CityComponent{SettlementTier: tier, Population: 4_000_000}
		if tier == "" {
			ciT.Population = 600_000
		}
		pcF := modern.PersonComponent{
			AgeYears:          28,
			BiologicalSex:     modern.BioSexMale,
			LanguageFluencies: map[string]float64{"en": 90},
			Disability:        &modern.DisabilityProfile{VisionTier: modern.VisionTierBlind, DownSyndrome: true},
		}
		_ = modern.BuildBiasContext(ws, reg, actor, pcF, ciT, modern.CountryComponent{ISO3: "USA"}, "finance", 2, false, "", false)
	}
	for _, score := range []float64{10, 30, 45, 60, 75, 90} {
		pcL := modern.PersonComponent{LanguageFluencies: map[string]float64{"en": score}}
		_ = modern.BuildBiasContext(ws, reg, nil, pcL, modern.CityComponent{}, modern.CountryComponent{ISO3: "USA"}, "tech", 1, false, "", false)
	}
	for _, iso := range []string{"IND", "CHN", "THA", "ISR", "IRN", "SAU", "RUS", "USA", "FRA"} {
		if modern.CountryDominantReligion(iso) == "" {
			t.Fatalf("empty dominant religion for %s", iso)
		}
	}
}

func TestV500SexSplitMortalityAndMMR(t *testing.T) {
	t.Parallel()
	rusM := modern.SexSplitMortalityMultiplier("RUS", modern.BioSexMale, 45)
	rusF := modern.SexSplitMortalityMultiplier("RUS", modern.BioSexFemale, 45)
	if rusM <= rusF || rusM < 1.30 || rusF > 0.70 {
		t.Fatalf("expected strong RUS male/female mortality split, got m=%.3f f=%.3f", rusM, rusF)
	}
	if math.Abs((rusM+rusF)/2.0-1.0) > 1e-6 {
		t.Fatalf("expected sex-balanced midpoint 1.0, got %.4f", (rusM+rusF)/2.0)
	}
	if modern.SexSplitMortalityMultiplier("USA", "", 40) != 1.0 {
		t.Fatal("expected unknown sex to return 1.0")
	}
	// Check other country groups & child age scaling.
	if modern.SexSplitMortalityMultiplier("JPN", modern.BioSexMale, 10) >= modern.SexSplitMortalityMultiplier("JPN", modern.BioSexMale, 50) {
		t.Fatal("expected child sex gap smaller than adult")
	}
	_ = modern.SexSplitMortalityMultiplier("POL", modern.BioSexFemale, 40)
	_ = modern.SexSplitMortalityMultiplier("NGA", modern.BioSexMale, 40)
	_ = modern.SexSplitMortalityMultiplier("RUS", modern.BioSexMale, 85)

	mmrNOR := modern.EvaluateMaternalMortalityTickHazard("NOR", "northern_europe", 80_000, modern.SettlementMetro, modern.PrenatalPrepComprehensive)
	mmrNGA := modern.EvaluateMaternalMortalityTickHazard("NGA", "sub_saharan_africa", 2_000, modern.SettlementRural, modern.PrenatalPrepNone)
	if mmrNGA <= mmrNOR*10 {
		t.Fatalf("expected NGA rural MMR >> NOR metro MMR, got nga=%.6f nor=%.6f", mmrNGA, mmrNOR)
	}
	for _, tc := range []struct {
		iso, reg string
		gdp      float64
	}{
		{"GBR", "western_europe", 48_000},
		{"USA", "north_america", 80_000},
		{"RUS", "eastern_europe", 15_000},
		{"BRA", "latin_america", 10_000},
		{"IND", "south_southeast_asia", 2_700},
		{"PAK", "south_southeast_asia", 1_600},
		{"AFG", "south_southeast_asia", 400},
		{"XXX", "sub_saharan_africa", 1_200},
		{"XXX", "south_southeast_asia", 3_000},
		{"XXX", "latin_america", 9_000},
		{"XXX", "mena_central_asia", 7_000},
		{"XXX", "other", 2_000},
		{"XXX", "other", 40_000},
	} {
		h := modern.EvaluateMaternalMortalityTickHazard(tc.iso, tc.reg, tc.gdp, modern.SettlementUrban, modern.PrenatalPrepStandard)
		if h <= 0 || h > 0.025 {
			t.Fatalf("out-of-bounds MMR hazard for %+v: %.6f", tc, h)
		}
	}
}

func TestV500FaraidTwoToOneAndCousinLegality(t *testing.T) {
	t.Parallel()
	shares := modern.ComputeEstateDistribution(modern.EstateDistInput{
		NetDistributable: 900_000,
		ISO3:             "SAU",
		Tradition:        modern.HeirshipIslamicFaraid,
		Will:             modern.WillConfig{Preset: modern.WillPresetEqualFamily},
		Children: []modern.EstateChildInfo{
			{ID: 10, BioSex: modern.BioSexMale},
			{ID: 20, BioSex: modern.BioSexFemale},
		},
	})
	if len(shares) != 2 {
		t.Fatalf("expected 2 shares, got %+v", shares)
	}
	byID := map[kernel.EntityID]kernel.Amount{}
	for _, s := range shares {
		byID[s.RecipientID] = s.Amount
	}
	if byID[10] != 600_000 || byID[20] != 300_000 {
		t.Fatalf("expected 2:1 Fara'id split (600k / 300k), got %+v", byID)
	}

	g := kernel.NewRelationGraph()
	g.Add(kernel.Relation{From: 1, To: 2, Kind: kernel.RelCousin, Symmetric: true, Strength: 60})
	if !modern.HasForbiddenRomanticEdgeInCountry(g, 1, 2, "USA") {
		t.Fatal("expected RelCousin forbidden in USA")
	}
	if modern.HasForbiddenRomanticEdgeInCountry(g, 1, 2, "GBR") {
		t.Fatal("expected RelCousin legal in GBR")
	}
	if !modern.HasForbiddenRomanticEdgeInCountry(nil, 1, 2, "GBR") {
		t.Fatal("expected nil graph forbidden")
	}
	if modern.IsFirstCousinMarriageLegal("") {
		t.Fatal("expected empty ISO3 false")
	}
}

func TestV500ConscriptionHukouLaborRegimesFXAndMobility(t *testing.T) {
	t.Parallel()
	// Fertility preservation age curve & cryo age
	if modern.FertilityPreservationCostMult(28, "ISR") >= modern.FertilityPreservationCostMult(40, "USA") {
		t.Fatal("expected 40yo USA cryo cost > 28yo ISR")
	}
	_ = modern.FertilityPreservationCostMult(33, "DEU")
	_ = modern.FertilityPreservationCostMult(37, "GBR")
	if got := modern.EffectiveEggAgeForIVF(modern.PersonComponent{AgeYears: 41, FertilityPreserved: true, FertilityCryoAge: 29}, false); got != 29 {
		t.Fatalf("expected cryo egg age 29, got %d", got)
	}
	if got := modern.EffectiveEggAgeForIVF(modern.PersonComponent{AgeYears: 41}, true); got != 25 {
		t.Fatalf("expected donor egg age 25, got %d", got)
	}
	if got := modern.EffectiveEggAgeForIVF(modern.PersonComponent{AgeYears: 36}, false); got != 36 {
		t.Fatalf("expected own egg age 36, got %d", got)
	}

	// Reserve ICT & Wartime exit ban
	for _, iso := range []string{"SGP", "ISR", "CHE", "KOR", "FIN"} {
		ok, maxAge, cad := modern.HasReserveICTRecallPolicy(iso)
		if !ok || maxAge < 30 || cad <= 0 {
			t.Fatalf("expected reserve ICT for %s, got ok=%v maxAge=%d cad=%d", iso, ok, maxAge, cad)
		}
	}
	if ok, _, _ := modern.HasReserveICTRecallPolicy("USA"); ok {
		t.Fatal("USA should not have reserve ICT")
	}
	if blk, code := modern.IsBlockedByWartimeExitBan("UKR", 2024, modern.PersonComponent{AgeYears: 30, BiologicalSex: modern.BioSexMale}, 1); !blk || code != "modern.err.wartime_exit_ban" {
		t.Fatalf("expected UKR male exit ban, got %v %q", blk, code)
	}
	if blk, _ := modern.IsBlockedByWartimeExitBan("UKR", 2024, modern.PersonComponent{AgeYears: 30, BiologicalSex: modern.BioSexMale}, 3); blk {
		t.Fatal("expected 3+ minor children exemption from UKR exit ban")
	}
	if blk, _ := modern.IsBlockedByWartimeExitBan("UKR", 2024, modern.PersonComponent{AgeYears: 30, BiologicalSex: modern.BioSexFemale}, 0); blk {
		t.Fatal("female should not be blocked by UKR male exit ban")
	}
	if blk, _ := modern.IsBlockedByWartimeExitBan("CHE", 2024, modern.PersonComponent{AgeYears: 30, BiologicalSex: modern.BioSexMale}, 0); blk {
		t.Fatal("peacetime CHE should not block exit")
	}

	// Hukou points & surcharges
	if !modern.IsHukouRuralStratum("CHN", modern.StratumCHNHukouRural) {
		t.Fatal("expected CHN hukou_rural true")
	}
	if modern.HukouPointsRequired(modern.SettlementMetro) <= modern.HukouPointsRequired(modern.SettlementUrban) ||
		modern.HukouPointsRequired(modern.SettlementUrban) <= modern.HukouPointsRequired(modern.SettlementRural) {
		t.Fatal("expected monotonic hukou points threshold")
	}
	pts := modern.ComputeHukouPoints(modern.PersonComponent{
		EarnedDegrees: []modern.EarnedDegree{{Tier: modern.DegreePhD}, {Tier: modern.DegreeMasters}, {Tier: modern.DegreeBachelors}, {Tier: modern.DegreeVocational}},
		HukouPoints:   5,
	}, 85, 24, true)
	if pts < 100 {
		t.Fatalf("expected high hukou points >= 100, got %d", pts)
	}
	if modern.HukouNonLocalSchoolSurchargeMult("CHN", modern.StratumCHNHukouRural, modern.SettlementMetro) != 3.5 ||
		modern.HukouNonLocalSchoolSurchargeMult("CHN", modern.StratumCHNHukouRural, modern.SettlementUrban) != 2.2 ||
		modern.HukouNonLocalSchoolSurchargeMult("CHN", modern.StratumCHNHukouRural, modern.SettlementRural) != 1.0 ||
		modern.HukouNonLocalSchoolSurchargeMult("USA", modern.StratumCHNHukouRural, modern.SettlementMetro) != 1.0 {
		t.Fatal("unexpected hukou surcharge mult")
	}
	if modern.HukouPensionAccrualMult("CHN", modern.StratumCHNHukouRural) != 0.35 || modern.HukouPensionAccrualMult("USA", "") != 1.0 {
		t.Fatal("unexpected hukou pension mult")
	}

	// WorkFTE, COBRA/ACA, IDR/PSLF
	if modern.EffectiveWorkFTEBps(modern.PersonComponent{}) != 10_000 ||
		modern.EffectiveWorkFTEBps(modern.PersonComponent{WorkFTEBps: 3_000}) != 5_000 ||
		modern.EffectiveWorkFTEBps(modern.PersonComponent{WorkFTEBps: 6_000}) != 6_000 {
		t.Fatal("unexpected EffectiveWorkFTEBps")
	}
	if modern.WorkFTEPromotionLogDelta(5_000) >= modern.WorkFTEPromotionLogDelta(6_000) ||
		modern.WorkFTEPromotionLogDelta(6_000) >= modern.WorkFTEPromotionLogDelta(8_000) ||
		modern.WorkFTEPromotionLogDelta(10_000) != 0 {
		t.Fatal("unexpected WorkFTEPromotionLogDelta ordering")
	}
	if modern.WorkFTEBandwidthMult(5_000) != 0.5 || modern.WorkFTEBandwidthMult(10_000) != 1.0 {
		t.Fatal("unexpected WorkFTEBandwidthMult")
	}
	if modern.COBRAMonthlyPremiumLocal(500_000) <= modern.ACAMarketplaceMonthlyLocal(500_000, 300_000) {
		t.Fatal("expected COBRA > ACA")
	}
	_ = modern.COBRAMonthlyPremiumLocal(0)
	_ = modern.ACAMarketplaceMonthlyLocal(0, 0)
	_ = modern.ACAMarketplaceMonthlyLocal(500_000, 900_000)
	if modern.ComputeIDRMonthlyPayment(100_000, 500_000) != 0 || modern.ComputeIDRMonthlyPayment(600_000, 500_000) <= 0 || modern.ComputeIDRMonthlyPayment(0, 500_000) != 0 {
		t.Fatal("unexpected IDR payment")
	}
	if !modern.IsPSLFQualifyingSector("healthcare", "medicine") || !modern.IsPSLFQualifyingSector("defense", "policy") || modern.IsPSLFQualifyingSector("finance", "finance") {
		t.Fatal("unexpected PSLF sector classification")
	}

	// 7 National Regimes & Retail FX + FX Mortgage Revaluation
	for _, iso := range []string{"SGP", "KOR", "CHN", "LBN", "HRV", "ZAF", "IND"} {
		if len(modern.CountryNationalRegimeFlags(iso)) != 1 {
			t.Fatalf("expected 1 national regime flag for %s", iso)
		}
	}
	if len(modern.CountryNationalRegimeFlags("NOR")) != 0 {
		t.Fatal("expected 0 flags for NOR")
	}
	if ok, _ := modern.EvaluateHDBBTOEligibility("SGP", 28, false); ok {
		t.Fatal("unmarried 28yo should be blocked from HDB BTO")
	}
	if ok, _ := modern.EvaluateHDBBTOEligibility("SGP", 35, false); !ok {
		t.Fatal("unmarried 35yo should qualify for HDB BTO")
	}
	if ok, _ := modern.EvaluateHDBBTOEligibility("SGP", 26, true); !ok {
		t.Fatal("married 26yo should qualify for HDB BTO")
	}
	if ok, _ := modern.EvaluateHDBBTOEligibility("USA", 40, true); ok {
		t.Fatal("non-SGP should not qualify for HDB BTO")
	}
	if modern.LollarHaircutPayout(1_000_000) != 150_000 || modern.LollarHaircutPayout(0) != 0 {
		t.Fatal("unexpected Lollar payout")
	}
	if modern.JeonseDepositAmount(50_000_000) != 25_000_000 || modern.JeonseDepositAmount(0) != 0 {
		t.Fatal("unexpected Jeonse deposit")
	}
	if modern.EskomLoadSheddingEfficiencyMult("ZAF", false) >= 1.0 || modern.EskomLoadSheddingEfficiencyMult("ZAF", true) != 1.0 || modern.EskomLoadSheddingEfficiencyMult("USA", false) != 1.0 {
		t.Fatal("unexpected Eskom efficiency mult")
	}
	for _, ccy := range []kernel.ResourceID{"usd", "eur", "chf", "gbp", "jpy", "sgd", "cny"} {
		if !modern.IsSupportedRetailFXCurrency(ccy) {
			t.Fatalf("expected %s supported", ccy)
		}
	}
	if modern.IsSupportedRetailFXCurrency("btc") || !slices.Contains(modern.SupportedRetailFXCurrencies, "chf") {
		t.Fatal("unexpected retail FX currency list")
	}
	rev, ratio := modern.RevalueFXMortgagePayment(100_000, 1.0, 1.50)
	if rev != 150_000 || math.Abs(ratio-1.50) > 1e-6 {
		t.Fatalf("expected 150k revalued FX payment, got %d (%.2f)", rev, ratio)
	}
	if r0, rat0 := modern.RevalueFXMortgagePayment(0, 1.0, 1.5); r0 != 0 || rat0 != 1.0 {
		t.Fatal("expected zero payment unchanged")
	}

	// Trailing-spouse EAD & Hague child consent
	if ok, _ := modern.CanTrailingSpouseWork("USA", modern.VisaSkilledWork, false); ok {
		t.Fatal("USA H-4 without EAD must be blocked")
	}
	if ok, _ := modern.CanTrailingSpouseWork("USA", modern.VisaSkilledWork, true); !ok {
		t.Fatal("USA H-4 with EAD must be allowed")
	}
	if ok, _ := modern.CanTrailingSpouseWork("DEU", modern.VisaICT, false); !ok {
		t.Fatal("ICT spouse should auto-authorize")
	}
	if ok, _ := modern.CanTrailingSpouseWork("DEU", modern.VisaSkilledWork, false); !ok {
		t.Fatal("DEU skilled work spouse should auto-authorize")
	}
	if ok, _ := modern.CanTrailingSpouseWork("JPN", modern.VisaStudent, false); ok {
		t.Fatal("JPN student dependent without EAD should be blocked")
	}
	if ok, _ := modern.CanTrailingSpouseWork("DEU", modern.VisaStudent, false); !ok {
		t.Fatal("DEU student spouse allowed")
	}
	if ok, _ := modern.CanTrailingSpouseWork("USA", modern.VisaDigitalNomad, false); ok {
		t.Fatal("DNV dependent without EAD blocked")
	}
	if !modern.RequiresHagueChildConsent("USA", "DEU", true, true, false) {
		t.Fatal("expected Hague consent required for USA->DEU with non-accompanying co-parent")
	}
	if modern.RequiresHagueChildConsent("USA", "DEU", true, true, true) ||
		modern.RequiresHagueChildConsent("USA", "USA", true, true, false) {
		t.Fatal("unexpected Hague consent requirement")
	}
}
