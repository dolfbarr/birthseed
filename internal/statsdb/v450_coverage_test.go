package statsdb

import (
	"math"
	"slices"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450HeritageAndAliasEdgeCases(t *testing.T) {
	// LookupEthnicityDeclension unknown fallback.
	if got := LookupEthnicityDeclension("nonexistent_eth_id"); got != "consonant_foreign" {
		t.Fatalf("LookupEthnicityDeclension unknown = %q, want consonant_foreign", got)
	}

	// All GCC citizen ethnicity mappings.
	gcc := map[string]string{
		"ARE": "emirati_arab",
		"QAT": "qatari_arab",
		"SAU": "saudi_arab",
		"KWT": "kuwaiti_arab",
		"BHR": "bahraini_arab",
		"OMN": "omani_arab",
		"USA": "",
	}
	for iso, want := range gcc {
		if got := gccCitizenEthnicity(iso); got != want {
			t.Errorf("gccCitizenEthnicity(%q) = %q, want %q", iso, got, want)
		}
	}

	rng := kernel.NewRNG(12345, 1)
	// drawWeightAlias edge cases: empty slice, zero/negative weights normalized to 1.
	if got := drawWeightAlias(rng, nil); got != "" {
		t.Fatalf("drawWeightAlias(nil) = %q, want empty", got)
	}
	if got := drawWeightAlias(rng, []EthnicityWeight{{EthnicityID: "a", WeightBPS: 0}, {EthnicityID: "b", WeightBPS: -5}}); got != "a" && got != "b" {
		t.Fatalf("drawWeightAlias non-positive weights = %q", got)
	}

	// SampleBirthEthnicity fallback for unknown country and SampleNonMixedBirthEthnicity fallbacks.
	if got := SampleBirthEthnicity("ZZZ", "", false, rng); got != "anglo_euro_american" {
		t.Fatalf("SampleBirthEthnicity unknown ISO = %q", got)
	}
	if got := SampleNonMixedBirthEthnicity("ZZZ", "", "custom_fallback", rng); got != "custom_fallback" {
		t.Fatalf("SampleNonMixedBirthEthnicity empty with exclude = %q", got)
	}
	if got := SampleNonMixedBirthEthnicity("ZZZ", "", "", rng); got != "anglo_euro_american" {
		t.Fatalf("SampleNonMixedBirthEthnicity empty without exclude = %q", got)
	}
	if got := TopCountryEthnicities("ZZZ", 5); got != nil {
		t.Fatalf("TopCountryEthnicities unknown = %v, want nil", got)
	}

	// Verify TopCountryEthnicities skips mixed_draw and respects limit.
	origHer := heritageRegistry.Load()
	t.Cleanup(func() { heritageRegistry.Store(origHer) })
	SetHeritageData(&HeritageTableData{
		Ethnicities: []EthnicitySpec{
			{ID: "eth_a", LabelEN: "A"},
			{ID: "eth_b", LabelEN: "B"},
		},
		CountryWeights: map[string][]EthnicityWeight{
			"":    {{EthnicityID: "eth_a", WeightBPS: 10000}},
			"TST": {{EthnicityID: "mixed_draw", WeightBPS: 2000}, {EthnicityID: "eth_a", WeightBPS: 5000}, {EthnicityID: "eth_b", WeightBPS: 3000}},
		},
		CityOverrides: map[string][]EthnicityWeight{
			"": {{EthnicityID: "eth_a", WeightBPS: 10000}},
		},
	})
	top := TopCountryEthnicities("TST", 1)
	if len(top) != 1 || top[0].ID != "eth_a" {
		t.Fatalf("TopCountryEthnicities(TST, 1) = %+v", top)
	}
	// Sampling with citizenOnly for QAT.
	if got := SampleBirthEthnicity("QAT", "", true, rng); got != "qatari_arab" {
		t.Fatalf("SampleBirthEthnicity QAT citizenOnly = %q", got)
	}

	// AliasTable edge cases: uniform and large uneven weights + uint64N with n<=1.
	if uint64N(rng, 0) != 0 || uint64N(rng, 1) != 0 {
		t.Fatal("uint64N(0/1) must return 0")
	}
	at, err := NewAliasTable([]uint64{1, 100, 1000, 1})
	if err != nil {
		t.Fatalf("NewAliasTable: %v", err)
	}
	if idx := at.Sample(rng); idx < 0 || idx >= 4 {
		t.Fatalf("AliasTable.Sample out of range: %d", idx)
	}
}

func TestV450NamesPatronymicAndSamplersEdgeCases(t *testing.T) {
	// ExtractSurname edge cases: empty, single token, double particle.
	if ExtractSurname("   ") != "" {
		t.Fatal("ExtractSurname empty must return empty")
	}
	if ExtractSurname("Plato") != "Plato" {
		t.Fatal("ExtractSurname single token mismatch")
	}
	if got := ExtractSurname("Ludwig van der Waals"); got != "van der Waals" {
		t.Fatalf("ExtractSurname multi-particle = %q, want 'van der Waals'", got)
	}

	// CulturePoolCounts unknown pool.
	if f, l := CulturePoolCounts("does_not_exist"); f != 0 || l != 0 {
		t.Fatalf("CulturePoolCounts unknown = (%d, %d)", f, l)
	}

	// ResolveNationalityForSex / ResolveNationalityForGender suffix rules & overrides.
	origNames := namesRegistry.Load()
	t.Cleanup(func() { namesRegistry.Store(origNames) })

	// Test nil registry fallback path cleanly.
	SetNamesData(nil)
	if pools, _, _, _, _ := activeNameTables(); pools["anglo"].first == nil {
		t.Fatal("nil namesRegistry must return fallbackMinimalPool")
	}
	if got := ExportNamesData(); len(got.CulturePools) != 0 {
		t.Fatalf("ExportNamesData on nil registry should be empty, got %d", len(got.CulturePools))
	}
	if r := ResolveOnomasticsRoute("USA", "", "", "", 2000); r.PoolID != "anglo" {
		t.Fatalf("ResolveOnomasticsRoute on nil registry = %+v", r)
	}
	if py, hz, syl := LookupEntryTags("anglo", "Alex"); py != nil || hz != "" || syl != nil {
		t.Fatal("LookupEntryTags on nil registry must return empty")
	}
	if q := QueryNamePool("USA", "", "", "", "male", 2000, "", 10); len(q.GivenNames) != 0 {
		t.Fatal("QueryNamePool on nil registry must return empty")
	}
	if rate := UrbanMatrilinealRateChina(); rate != 0.078 {
		t.Fatalf("UrbanMatrilinealRateChina fallback = %v, want 0.078", rate)
	}
	rng := kernel.NewRNG(7, 1)
	idNil := GenerateIdentityV2160(rng, NameGenRequest{ISO3: "USA", Sex: "female"}, nil)
	if idNil.FirstNameEN == "" {
		t.Fatal("GenerateIdentityV2160 on nil registry must fall back to GenerateIdentityForSex")
	}

	// Hydrate custom table to test all demonym suffixes, irregular patronymics, routes, and ExportNamesData.
	wifeRet := true
	SetNamesData(&NamesTableData{
		CulturePools: map[string]CulturePool{
			"anglo": {
				First: []BiName{{EN: "Alex", RU: "Алекс"}, {EN: "Claire", RU: "Клэр"}},
				Last:  []BiName{{EN: "Brooks", RU: "Брукс"}},
			},
			"east_slavic": {
				Morph:      MorphRussianBelarusian,
				Patronymic: "russian",
				First:      []BiName{{EN: "Ivan", RU: "Иван"}, {EN: "Anna", RU: "Анна"}},
				Last:       []BiName{{EN: "Petrov", RU: "Петров"}},
			},
			"chinese": {
				Order: NameOrderSurnameFirst,
				First: []BiName{
					{EN: "Wei", RU: "Вэй", Py: []string{"wei"}, Hz: "伟"},
					{EN: "Mei", RU: "Мэй", Py: []string{"mei"}, Hz: "美"},
					{EN: "Lin", RU: "Линь", Py: []string{"lin"}, Hz: "林"},
					{EN: "Yan", RU: "Янь", Py: []string{"yan"}, Hz: "燕"},
				},
				Last: []BiName{{EN: "Li", RU: "Ли", Py: []string{"li"}, Hz: "李"}},
			},
			"korean": {
				Order: NameOrderSurnameFirst,
				First: []BiName{
					{EN: "Minho", RU: "Минхо", Syl: []string{"min", "ho"}},
					{EN: "Jiwoo", RU: "Джиу", Syl: []string{"ji", "woo"}},
				},
				Last: []BiName{{EN: "Kim", RU: "Ким", Syl: []string{"kim"}}},
			},
		},
		ISOCultureMap: map[string]string{
			"USA": "anglo",
			"RUS": "east_slavic",
			"CHN": "chinese",
			"KOR": "korean",
		},
		Nationalities: map[string]BiName{
			"T01": {EN: "Islander", RU: "Житель Острова"},
			"T02": {EN: "Eng", RU: "Англичанин"},
			"T03": {EN: "Arm", RU: "Армянин"},
			"T04": {EN: "Eur", RU: "Европеец"},
			"T05": {EN: "Ind", RU: "Индиец"},
			"T06": {EN: "Chi", RU: "Китаец"},
			"T07": {EN: "Ger", RU: "Немец"},
			"T08": {EN: "Other", RU: "Перуанец-Особый"},
		},
		SubcommunityRoutes: []SubcommunityRoute{
			{ID: "r_b", Priority: 10, ISO3: "USA", HeritageID: "h1", ReligionID: "rel1", CityPattern: "nyc", Pool: "anglo", Morph: MorphPolish, Order: NameOrderSurnameFirst, DualSurname: DualSurnameSpanish, Patronymic: "arabic", Honorific: "balinese", WifeRetains: &wifeRet},
			{ID: "r_a", Priority: 10, ISO3: "USA", HeritageID: "h2", Pool: "anglo"},
			{ID: "r_c", Priority: 20, ISO3: "ZZZ", Pool: "anglo"},
		},
		MorphologyRules: []MorphologyRule{
			{System: MorphPolish, InvariantSuffix: []string{"ak"}},
		},
		IrregularPatronymics: []IrregularPatronymic{
			{System: "russian", Father: "Илья", MaleEN: "Ilyich", MaleRU: "Ильич", FemaleEN: "Ilyinichna", FemaleRU: "Ильинична"},
		},
		SinosphereTaboos: []SinosphereTaboo{
			{
				System:           "chinese_bihui",
				BannedGlobalPy:   []string{"si"},
				BannedSurnamePy:  map[string][]string{"li": {"bad"}},
				UrbanMatrilineal: 0.081,
			},
		},
	})

	// Check every demonym feminine & non-binary branch.
	demCases := []struct {
		iso  string
		want string
	}{
		{"T01", "Жительница Острова"},
		{"", "Гражданка"},
		{"T02", "Англичанка"},
		{"T03", "Армянка"},
		{"T04", "Европейка"},
		{"T05", "Индийка"},
		{"T06", "Китайка"},
		{"T07", "Немка"},
		{"T08", "Перуанец-Особый"},
	}
	for _, tc := range demCases {
		if _, gotRU := ResolveNationalityForSex(tc.iso, true); gotRU != tc.want {
			t.Errorf("ResolveNationalityForSex(%q, true) = %q, want %q", tc.iso, gotRU, tc.want)
		}
	}
	if _, gotRU := ResolveNationalityForGender("T01", "nb"); gotRU != "Из Острова" {
		t.Fatalf("ResolveNationalityForGender(T01, nb) = %q", gotRU)
	}
	if _, gotRU := ResolveNationalityForGender("T07", "nb"); gotRU != "Человек (Немец)" {
		t.Fatalf("ResolveNationalityForGender(T07, nb) = %q", gotRU)
	}

	// Irregular patronymic lookup in PatronymicFromFather.
	if got := PatronymicFromFather("Илья", true); got != "Ильинична" {
		t.Fatalf("PatronymicFromFather(Илья, true) = %q", got)
	}
	if got := PatronymicFromFather("Илья", false); got != "Ильич" {
		t.Fatalf("PatronymicFromFather(Илья, false) = %q", got)
	}

	// Direct patronymic.go helper coverage.
	if env := capturePatEnvelope(""); env.allUpper || env.title {
		t.Fatal("capturePatEnvelope empty mismatch")
	}
	if got := (patCapEnvelope{allUpper: true}).apply(""); got != "" {
		t.Fatalf("apply empty = %q", got)
	}
	if got := (patCapEnvelope{allUpper: true}).apply("иванович"); got != "ИВАНОВИЧ" {
		t.Fatalf("apply allUpper = %q", got)
	}
	if lastPatRune("") != 0 || trimLastPatRunes("а", 2) != "" {
		t.Fatal("lastPatRune / trimLastPatRunes empty mismatch")
	}
	if got := russianPatronymicFromFather("", false); got != "" {
		t.Fatalf("russianPatronymicFromFather empty = %q", got)
	}
	if got := russianPatronymicFromFather("Саша", false); got != "Сашевич" {
		t.Fatalf("russianPatronymicFromFather(Саша, false) = %q", got)
	}
	if got := russianPatronymicFromFather("Саша", true); got != "Сашевна" {
		t.Fatalf("russianPatronymicFromFather(Саша, true) = %q", got)
	}
	if got := russianPatronymicFromFather("Фома-Неа", false); got == "" {
		t.Fatal("expected non-empty patronymic for -а")
	}
	if got := russianPatronymicFromFather("Януш", false); got != "Янушевич" {
		t.Fatalf("russianPatronymicFromFather(Януш, false) = %q", got)
	}
	if got := russianPatronymicFromFather("Януш", true); got != "Янушевна" {
		t.Fatalf("russianPatronymicFromFather(Януш, true) = %q", got)
	}

	// inferSlavicDeclensionClass & InflectSurnameEN/RU bidirectional coverage.
	if inferSlavicDeclensionClass("Kowalski", "Ковальский", "anglo") != "slavic_adjectival" {
		t.Fatal("inferSlavicDeclensionClass -ский failed")
	}
	if inferSlavicDeclensionClass("Kowalski", "Other", "anglo") != "slavic_adjectival" {
		t.Fatal("inferSlavicDeclensionClass -ski failed")
	}
	if inferSlavicDeclensionClass("Other", "Петров", "east_slavic") != "slavic_possessive" {
		t.Fatal("inferSlavicDeclensionClass -ов failed")
	}
	if inferSlavicDeclensionClass("Petrov", "Other", "east_slavic") != "slavic_possessive" {
		t.Fatal("inferSlavicDeclensionClass -ov failed")
	}
	if InflectSurnameEN("", "slavic_possessive", true) != "" {
		t.Fatal("empty InflectSurnameEN")
	}
	if InflectSurnameEN("Nowacka", "slavic_adjectival", false) != "Nowacki" ||
		InflectSurnameEN("Kowalska", "slavic_adjectival", false) != "Kowalski" ||
		InflectSurnameEN("Czarna", "slavic_adjectival", false) != "Czarny" ||
		InflectSurnameEN("Nowacki", "slavic_adjectival", true) != "Nowacka" ||
		InflectSurnameEN("Kowalski", "slavic_adjectival", true) != "Kowalska" ||
		InflectSurnameEN("Czarny", "slavic_adjectival", true) != "Czarna" ||
		InflectSurnameEN("Smith", "slavic_possessive", false) != "Smith" {
		t.Fatal("InflectSurnameEN bidirectional mismatch")
	}
	if InflectSurnameRU("", "slavic_possessive", true) != "" ||
		InflectSurnameRU("Черна", "slavic_adjectival", false) != "Черны" ||
		InflectSurnameRU("Черны", "slavic_adjectival", true) != "Черна" ||
		InflectSurnameRU("Смит", "slavic_possessive", false) != "Смит" {
		t.Fatal("InflectSurnameRU bidirectional mismatch")
	}

	// GenerateIdentityForPool & GenerateRelativeIdentityForPool fallback pool & nil female.
	fTrue := true
	idPool := GenerateIdentityForPool(rng, "RUS", "unknown_pool", "unknown_sex", "slavic_possessive")
	if idPool.Culture != "east_slavic" {
		t.Fatalf("GenerateIdentityForPool fallback culture = %q", idPool.Culture)
	}
	idPool2 := GenerateIdentityForPool(rng, "ZZZ", "unknown_pool", "female", "slavic_possessive")
	if idPool2.Culture != "anglo" {
		t.Fatalf("GenerateIdentityForPool ZZZ fallback = %q", idPool2.Culture)
	}
	rel1 := GenerateRelativeIdentityForPool(rng, "RUS", "unknown_pool", "", "", "slavic_possessive", nil)
	if rel1.LastNameEN == "" || rel1.LastNameRU == "" {
		t.Fatalf("GenerateRelativeIdentityForPool blank surname fallback = %+v", rel1)
	}
	rel2 := GenerateRelativeIdentityForPool(rng, "ZZZ", "unknown_pool", "Petrov", "Петров", "slavic_possessive", &fTrue)
	if rel2.LastNameEN != "Petrova" || rel2.LastNameRU != "Петрова" {
		t.Fatalf("GenerateRelativeIdentityForPool inflected = %+v", rel2)
	}
	rel3 := GenerateRelativeIdentity(rng, "RUS", "Petrov", "Петров", &fTrue)
	if rel3.LastNameEN != "Petrova" {
		t.Fatalf("GenerateRelativeIdentity slaviс = %+v", rel3)
	}

	// ExportNamesData non-nil roundtrip + UrbanMatrilinealRateChina hydrated.
	exported := ExportNamesData()
	if len(exported.CulturePools) != 4 || len(exported.MorphologyRules) != 1 || len(exported.IrregularPatronymics) != 1 || len(exported.SinosphereTaboos) != 1 {
		t.Fatalf("ExportNamesData counts mismatch: pools=%d morph=%d pat=%d taboo=%d",
			len(exported.CulturePools), len(exported.MorphologyRules), len(exported.IrregularPatronymics), len(exported.SinosphereTaboos))
	}
	if UrbanMatrilinealRateChina() != 0.081 {
		t.Fatalf("UrbanMatrilinealRateChina hydrated = %v, want 0.081", UrbanMatrilinealRateChina())
	}

	// Samplers edge cases: SampleStartingWealth (<=0 wage, extreme wage), invNormalCDF tails, clamp NaN, maxAmount, InferFamilyWealthClassFromCash, SampleFamilyWealthForClass default/trust.
	if sw := SampleStartingWealth(rng, 0, 0.7); sw.Amount != 0 || sw.Tier != WealthTierBottom {
		t.Fatalf("SampleStartingWealth(0) = %+v", sw)
	}
	_ = SampleStartingWealth(rng, math.MaxInt64/2, 0.9)
	if invNormalCDF(0.001) >= -2.5 || invNormalCDF(0.999) <= 2.5 {
		t.Fatal("invNormalCDF extreme tails out of bounds")
	}
	if clamp(math.NaN(), 1.0, 2.0) != 1.0 {
		t.Fatal("clamp(NaN) must return lo")
	}
	if maxAmount(5, 3) != 5 || maxAmount(2, 9) != 9 {
		t.Fatal("maxAmount mismatch")
	}
	if InferFamilyWealthClassFromCash(100, 0) != FamilyWealthMiddleClass ||
		InferFamilyWealthClassFromCash(5, 100) != FamilyWealthExtremePoverty ||
		InferFamilyWealthClassFromCash(50, 100) != FamilyWealthWorkingClass ||
		InferFamilyWealthClassFromCash(300, 100) != FamilyWealthMiddleClass ||
		InferFamilyWealthClassFromCash(1000, 100) != FamilyWealthAffluent ||
		InferFamilyWealthClassFromCash(5000, 100) != FamilyWealthUltraWealthy {
		t.Fatal("InferFamilyWealthClassFromCash tier boundaries mismatch")
	}
	// SampleFamilyWealthForClass default branch + ultra-tiny wage (trust principal < 100 clears HasTrustFund).
	defSample := SampleFamilyWealthForClass(rng, FamilyWealthClass("unknown"), FamilyWealthInput{MedianMonthlyWage: 1000, GDPPerCapitaUSD: 50000})
	if defSample.Class != FamilyWealthMiddleClass {
		t.Fatalf("default FamilyWealthClass = %q", defSample.Class)
	}
	for i := 0; i < 40; i++ {
		s := SampleFamilyWealthForClass(rng, FamilyWealthUltraWealthy, FamilyWealthInput{AnnualWage: 2, GDPPerCapitaUSD: 80000})
		if s.HasTrustFund && s.TrustPrincipal < 100 {
			t.Fatalf("trust principal < 100 should have cleared HasTrustFund: %+v", s)
		}
	}
}

func TestV450OnomasticsV2160FullBranchCoverage(t *testing.T) {
	origNames := namesRegistry.Load()
	origHer := heritageRegistry.Load()
	t.Cleanup(func() {
		namesRegistry.Store(origNames)
		heritageRegistry.Store(origHer)
	})

	wifeRet := true
	SetNamesData(&NamesTableData{
		CulturePools: map[string]CulturePool{
			"anglo": {
				First: []BiName{{EN: "Alex", RU: "Алекс"}, {EN: "Claire", RU: "Клэр"}},
				Last:  []BiName{{EN: "Brooks", RU: "Брукс"}},
			},
			"chinese": {
				Order: NameOrderSurnameFirst,
				First: []BiName{
					{EN: "Wei", RU: "Вэй", Py: []string{"wei"}, Hz: "伟"},
					{EN: "Mei", RU: "Мэй", Py: []string{"mei"}, Hz: "美"},
				},
				Last: []BiName{{EN: "Li", RU: "Ли", Py: []string{"li"}, Hz: "李"}},
			},
			"korean": {
				Order: NameOrderSurnameFirst,
				First: []BiName{
					{EN: "Minho", RU: "Минхо", Syl: []string{"min", "ho"}},
					{EN: "Jiwoo", RU: "Джиу", Syl: []string{"ji", "woo"}},
				},
				Last: []BiName{{EN: "Kim", RU: "Ким", Syl: []string{"kim"}}},
			},
		},
		ISOCultureMap: map[string]string{"USA": "anglo", "CHN": "chinese", "KOR": "korean"},
		SubcommunityRoutes: []SubcommunityRoute{
			{ID: "r1", Priority: 10, ISO3: "USA", HeritageID: "h1", ReligionID: "rel1", CityPattern: "nyc", Pool: "anglo", Morph: MorphPolish, Order: NameOrderSurnameFirst, DualSurname: DualSurnameSpanish, Patronymic: "arabic", Honorific: "balinese", WifeRetains: &wifeRet},
		},
		SinosphereTaboos: []SinosphereTaboo{
			{System: "chinese_bihui", BannedGlobalPy: []string{"si"}, BannedSurnamePy: map[string][]string{"li": {"bad"}}},
		},
	})
	SetHeritageData(&HeritageTableData{
		Ethnicities: []EthnicitySpec{{ID: "h_fallback", NamingPoolID: "chinese"}},
	})

	// Route resolution: composite match, mismatches, heritage fallback, unknown ISO default.
	rMatch := ResolveOnomasticsRoute("USA", "h1", "rel1", "nyc_manhattan", 2000)
	if rMatch.MorphSystem != MorphPolish || rMatch.NameOrder != NameOrderSurnameFirst || rMatch.DualSurname != DualSurnameSpanish || !rMatch.WifeRetains {
		t.Fatalf("composite route match failed: %+v", rMatch)
	}
	rHer := ResolveOnomasticsRoute("ZZZ", "h_fallback", "", "", 2000)
	if rHer.PoolID != "chinese" {
		t.Fatalf("heritage fallback route = %+v", rHer)
	}
	rMissCity := ResolveOnomasticsRoute("USA", "h1", "rel1", "boston", 2000)
	if rMissCity.MorphSystem != MorphInvariant {
		t.Fatalf("city mismatch should skip composite route: %+v", rMissCity)
	}

	// FormatDisplayName Mononym / PatronymicOnly empty fallbacks.
	if got := FormatDisplayName(NameTokens{Order: NameOrderMononym, Surname1EN: "Solo"}, "en"); got != "Solo" {
		t.Fatalf("Mononym empty given fallback = %q", got)
	}
	if got := FormatDisplayName(NameTokens{Order: NameOrderPatronymicOnly, Surname1EN: "Fallback"}, "en"); got != "Fallback" {
		t.Fatalf("PatronymicOnly empty fallback = %q", got)
	}

	// Dual surnames & ExtractPrimarySurnameToken edge cases.
	if s1, s2 := ComposeSpanishDualSurname("", "Lopez"); s1 != "Lopez" || s2 != "" {
		t.Fatalf("ComposeSpanishDualSurname empty paternal = (%q, %q)", s1, s2)
	}
	if s1, s2 := ComposePortugueseDualSurname("Silva", ""); s1 != "Silva" || s2 != "" {
		t.Fatalf("ComposePortugueseDualSurname empty paternal = (%q, %q)", s1, s2)
	}
	if s1, s2 := ComposePortugueseDualSurname("", "Silva"); s1 != "Silva" || s2 != "" {
		t.Fatalf("ComposePortugueseDualSurname empty maternal = (%q, %q)", s1, s2)
	}
	if got := ExtractPrimarySurnameToken("   ", DualSurnameSpanish); got != "" {
		t.Fatalf("ExtractPrimarySurnameToken empty = %q", got)
	}
	if got := ExtractPrimarySurnameToken("de la Cruz Gomez", DualSurnameSpanish); got != "de la Cruz" {
		t.Fatalf("ExtractPrimarySurnameToken Spanish particles = %q", got)
	}
	if got := ExtractPrimarySurnameToken("Silva dos Santos", DualSurnamePortuguese); got != "dos Santos" {
		t.Fatalf("ExtractPrimarySurnameToken Portuguese particles = %q", got)
	}
	if got := ExtractPrimarySurnameToken("Silva Oliveira", DualSurnamePortuguese); got != "Oliveira" {
		t.Fatalf("ExtractPrimarySurnameToken Portuguese non-particle = %q", got)
	}

	// 11-system surname inflection edge cases (EN & RU).
	enCases := []struct {
		sur, sys string
		fem, mar bool
		want     string
	}{
		{"Nowacka", MorphRussianBelarusian, false, false, "Nowacki"},
		{"Kowalska", MorphRussianBelarusian, false, false, "Kowalski"},
		{"Dostoevskiy", MorphRussianBelarusian, true, false, "Dostoevskaya"},
		{"Smith", MorphBulgarianMacedonian, true, false, "Smith"},
		{"Novakova", MorphCzechSlovak, false, false, "Novak"},
		{"Nový", MorphCzechSlovak, true, false, "Nová"},
		{"Svoboda", MorphCzechSlovak, true, false, "Svobodová"},
		{"Bene", MorphCzechSlovak, true, false, "Benová"},
		{"Smith", MorphPolish, true, false, "Smith"},
		{"Smith", MorphGreek, true, false, "Smith"},
		{"Kazlauskaitė", MorphLithuanian, false, false, "Kazlauskas"},
		{"Smith", MorphLithuanian, true, false, "Smithaitė"},
		{"Smith", MorphLithuanian, true, true, "Smithienė"},
		{"Smith", MorphLatvian, true, false, "Smith"},
	}
	for _, tc := range enCases {
		if got := InflectSurnameBySystemEN(tc.sur, tc.sys, tc.fem, tc.mar, 2000); got != tc.want {
			t.Errorf("InflectSurnameBySystemEN(%q, %q, fem=%v) = %q, want %q", tc.sur, tc.sys, tc.fem, got, tc.want)
		}
	}
	if got := InflectSurnameBySystemRU("Новацкая", MorphRussianBelarusian, false, false, 2000); got != "Новацкий" {
		t.Fatalf("RU -цкая -> -цкий = %q", got)
	}
	if got := InflectSurnameBySystemRU("Чёрны", MorphCzechSlovak, true, false, 2000); got != "Чёрна" {
		t.Fatalf("Czech RU Чёрны = %q", got)
	}
	if got := InflectSurnameBySystemRU("Чёрна", MorphCzechSlovak, false, false, 2000); got != "Чёрны" {
		t.Fatalf("Czech RU Чёрна -> Чёрны = %q", got)
	}
	if got := InflectSurnameBySystemRU("Свобода", MorphCzechSlovak, true, false, 2000); got != "Свободова" {
		t.Fatalf("Czech RU Свобода = %q", got)
	}
	if got := InflectSurnameBySystemRU("Смит", MorphLatvian, true, false, 2000); got != "Смит" {
		t.Fatalf("Latvian RU invariant = %q", got)
	}

	// DerivePatronymic edge cases across systems & empty inputs.
	if en, ru := DerivePatronymic("ukrainian", "", "Иван", false, 2000); en != "" || ru != "Иванович" {
		t.Fatalf("DerivePatronymic ukrainian empty EN = (%q, %q)", en, ru)
	}
	if en, ru := DerivePatronymic("belarusian", "", "Иван", true, 2000); en != "" || ru != "Ивановна" {
		t.Fatalf("DerivePatronymic belarusian empty EN = (%q, %q)", en, ru)
	}
	if en, ru := DerivePatronymic("tamil", "", "Радж", false, 2000); en != "" || ru != "" {
		t.Fatalf("DerivePatronymic tamil empty EN = (%q, %q)", en, ru)
	}
	if en, ru := DerivePatronymic("unknown_sys", "John", "Джон", false, 2000); en != "" || ru != "" {
		t.Fatalf("DerivePatronymic unknown = (%q, %q)", en, ru)
	}
	if en, ru := HonorificFor("balinese", 20, false, 0); en != "I Wayan" || ru != "И Ваян" {
		t.Fatalf("HonorificFor balinese ord=0 = (%q, %q)", en, ru)
	}

	// NameGuard, LookupEntryTags, CheckChineseBihui, CheckKoreanSylGuard, isBlockedText.
	var nilGuard *NameGuard
	nilGuard.RecordPerson("A", "A B", nil, "", nil, true, true)
	g := NewNameGuard()
	g.BlockedSubstrings = []string{"badname"}
	g.RecordPerson("Wei", "Li Wei", []string{"wei"}, "伟", []string{"min"}, true, true)
	if !g.isBlockedText("BadName", "") {
		t.Fatal("isBlockedText must match case-insensitively")
	}
	if py, hz, _ := LookupEntryTags("chinese", "Li"); !slices.Equal(py, []string{"li"}) || hz != "李" {
		t.Fatalf("LookupEntryTags last name = (%v, %q)", py, hz)
	}
	if py, _, _ := LookupEntryTags("missing_pool", "Li"); py != nil {
		t.Fatal("LookupEntryTags missing pool must return nil")
	}
	if py, _, _ := LookupEntryTags("chinese", "Nonexistent"); py != nil {
		t.Fatal("LookupEntryTags missing entry must return nil")
	}
	if !CheckChineseBihui(biName{en: "Plain"}, biName{en: "Li"}, g) {
		t.Fatal("empty py/hz should pass CheckChineseBihui")
	}
	if CheckChineseBihui(biName{py: []string{"li"}}, biName{en: "Li"}, g) {
		t.Fatal("surname stutter must fail CheckChineseBihui")
	}
	if CheckChineseBihui(biName{py: []string{"si"}}, biName{py: []string{"wang"}}, nil) {
		t.Fatal("banned global py must fail CheckChineseBihui")
	}
	if CheckChineseBihui(biName{py: []string{"bad"}}, biName{py: []string{"li"}}, nil) {
		t.Fatal("banned surname py must fail CheckChineseBihui")
	}
	if !CheckChineseBihui(biName{py: []string{"ok"}}, biName{py: []string{"wang"}}, nil) {
		t.Fatal("nil guard non-taboo should pass CheckChineseBihui")
	}
	if CheckChineseBihui(biName{py: []string{"wei"}}, biName{py: []string{"wang"}}, g) {
		t.Fatal("ascendant ForbiddenPy must fail CheckChineseBihui")
	}
	if CheckChineseBihui(biName{py: []string{"ok"}, hz: "伟"}, biName{py: []string{"wang"}}, g) {
		t.Fatal("ascendant ForbiddenHz must fail CheckChineseBihui")
	}
	gSib := NewNameGuard()
	gSib.RecordPerson("X", "X Y", []string{"sib"}, "", nil, false, true)
	if CheckChineseBihui(biName{py: []string{"sib"}}, biName{py: []string{"wang"}}, gSib) {
		t.Fatal("sibling py must fail CheckChineseBihui")
	}

	if CheckKoreanSylGuard(biName{syl: []string{"kim"}}, biName{en: "Kim"}, g) {
		t.Fatal("Korean surname syllable collision must fail")
	}
	if CheckKoreanSylGuard(biName{syl: []string{"min"}}, biName{syl: []string{"park"}}, g) {
		t.Fatal("Korean ascendant ForbiddenSyl must fail")
	}

	// drawSurnameAlias / drawGivenAlias / drawGivenWithGuard fallbacks & PoolOverride.
	rng := kernel.NewRNG(99, 1)
	if s := drawSurnameAlias(rng, culturePool{}); s.en != "Brooks" {
		t.Fatalf("empty pool drawSurnameAlias = %+v", s)
	}
	if s := drawSurnameAlias(rng, culturePool{last: []biName{{en: "Only", ru: "Онли"}}}); s.en != "Only" {
		t.Fatalf("no-alias drawSurnameAlias = %+v", s)
	}
	if f := drawGivenAlias(rng, culturePool{}, false, 9); f.en != "Alex" {
		t.Fatalf("empty pool drawGivenAlias = %+v", f)
	}
	if f := drawGivenAlias(rng, culturePool{first: []biName{{en: "Solo", ru: "Соло"}}}, true, -1); f.en != "Solo" {
		t.Fatalf("1-entry pool drawGivenAlias = %+v", f)
	}
	if f := drawGivenAlias(rng, culturePool{first: []biName{{en: "M", ru: "М"}, {en: "F", ru: "Ж"}}}, true, 0); f.en != "F" {
		t.Fatalf("no-alias female drawGivenAlias = %+v", f)
	}
	if f := drawGivenAlias(rng, culturePool{first: []biName{{en: "M", ru: "М"}, {en: "F", ru: "Ж"}}}, false, 0); f.en != "M" {
		t.Fatalf("no-alias male drawGivenAlias = %+v", f)
	}
	// Trigger drawGivenWithGuard fallback when every entry is blocked.
	gAllBlocked := NewNameGuard()
	gAllBlocked.BlockedSubstrings = []string{"a", "e", "i", "o", "u"}
	_ = drawGivenWithGuard(rng, culturePool{first: []biName{{en: "Alex", ru: "Алекс"}, {en: "Emma", ru: "Эмма"}}}, "anglo", false, 0, biName{}, gAllBlocked)

	idOv := GenerateIdentityV2160(rng, NameGenRequest{ISO3: "USA", PoolOverride: "korean", Sex: "male", BirthYear: 2000}, g)
	if idOv.Culture != "korean" {
		t.Fatalf("PoolOverride korean failed: %+v", idOv)
	}
	q := QueryNamePool("USA", "", "", "", "male", 2000, "", 1)
	if len(q.GivenNames) != 1 || len(q.Surnames) != 1 {
		t.Fatalf("QueryNamePool limit=1 = %+v", q)
	}
}
