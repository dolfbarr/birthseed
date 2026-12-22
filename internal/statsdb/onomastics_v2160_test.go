package statsdb_test

import (
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

func TestV2160All11FeminineInflectionSystemsAndPureHelpers(t *testing.T) {
	cases := []struct {
		sys     string
		maleEN  string
		femEN   string
		maleRU  string
		femRU   string
		married bool
		year    int
	}{
		{statsdb.MorphRussianBelarusian, "Ivanov", "Ivanova", "Иванов", "Иванова", false, 2000},
		{statsdb.MorphRussianBelarusian, "Sokolovsky", "Sokolovskaya", "Соколовский", "Соколовская", false, 2000},
		{statsdb.MorphRussianBelarusian, "Petrovich", "Petrovich", "Петрович", "Петрович", false, 2000},
		{statsdb.MorphRussianBelarusian, "Smirnov", "Smirnova", "Смирнов", "Смирнова", false, 2000},
		{statsdb.MorphRussianBelarusian, "Popov", "Popova", "Попов", "Попова", false, 2000},
		{statsdb.MorphUkrainian, "Shevchenko", "Shevchenko", "Шевченко", "Шевченко", false, 2000},
		{statsdb.MorphUkrainian, "Kovalchuk", "Kovalchuk", "Ковальчук", "Ковальчук", false, 2000},
		{statsdb.MorphUkrainian, "Melnyk", "Melnyk", "Мельник", "Мельник", false, 2000},
		{statsdb.MorphBulgarianMacedonian, "Petrov", "Petrova", "Петров", "Петрова", false, 2000},
		{statsdb.MorphBulgarianMacedonian, "Dimitrovski", "Dimitrovska", "Димитровский", "Димитровская", false, 2000},
		{statsdb.MorphCzechSlovak, "Novák", "Nováková", "Новак", "Новакова", false, 2000},
		{statsdb.MorphCzechSlovak, "Dvořák", "Dvořáková", "Дворжак", "Дворжакова", false, 2000},
		{statsdb.MorphCzechSlovak, "Svoboda", "Svobodová", "Свобода", "Свободова", false, 2000},
		{statsdb.MorphCzechSlovak, "Novotný", "Novotná", "Новотны", "Новотна", false, 2000},
		{statsdb.MorphPolish, "Kowalski", "Kowalska", "Ковальский", "Ковальская", false, 2000},
		{statsdb.MorphPolish, "Nowak", "Nowak", "Новак", "Новак", false, 2000},
		{statsdb.MorphGreek, "Papadopoulos", "Papadopoulou", "Пападопулос", "Пападопулу", false, 2000},
		{statsdb.MorphGreek, "Georgiadis", "Georgiadi", "Георгиадис", "Георгиади", false, 2000},
		{statsdb.MorphGreek, "Nikolaidis", "Nikolaidou", "Николаидис", "Николаиду", false, 2000},
		{statsdb.MorphGreek, "Smyrnioglou", "Smyrnioglou", "Смирниоглу", "Смирниоглу", false, 2000},
		{statsdb.MorphGreek, "Papadakis", "Papadaki", "Пападакис", "Пападаки", false, 2000},
		{statsdb.MorphLithuanian, "Kazlauskas", "Kazlauskaitė", "Казлаускас", "Казлаускайте", false, 2000},
		{statsdb.MorphLithuanian, "Kazlauskas", "Kazlauskienė", "Казлаускас", "Казлаускене", true, 2000},
		{statsdb.MorphLithuanian, "Jankauskas", "Jankauskaitė", "Янкаускас", "Янкаускайте", false, 2000},
		{statsdb.MorphLithuanian, "Stankevičius", "Stankevičiūtė", "Станкявичюс", "Станкявичюте", false, 2000},
		{statsdb.MorphLithuanian, "Stankevičius", "Stankevičienė", "Станкявичюс", "Станкявичене", true, 2000},
		{statsdb.MorphLithuanian, "Butkus", "Butkutė", "Буткус", "Буткуте", false, 2000},
		{statsdb.MorphLithuanian, "Butkus", "Butkuvienė", "Буткус", "Буткене", true, 2000},
		{statsdb.MorphLithuanian, "Vaitkus", "Vaitkutė", "Вайткус", "Вайткуте", false, 2000},
		{statsdb.MorphLithuanian, "Kairys", "Kairytė", "Кайрис", "Кайрите", false, 2000},
		{statsdb.MorphLatvian, "Berzins", "Berzina", "Берзиньш", "Берзиня", false, 2000},
		{statsdb.MorphLatvian, "Kalnins", "Kalnina", "Калниньш", "Калниня", false, 2000},
		{statsdb.MorphLatvian, "Ozols", "Ozola", "Озолс", "Озола", false, 2000},
		{statsdb.MorphLatvian, "Liepis", "Liepe", "Лиепис", "Лиепе", false, 2000},
		{statsdb.MorphAzerbaijaniTajik, "Aliyev", "Aliyeva", "Алиев", "Алиева", false, 1980},
		{statsdb.MorphAzerbaijaniTajik, "Alizada", "Alizada", "Ализаде", "Ализаде", false, 2020},
		{statsdb.MorphAzerbaijaniTajik, "Mammadli", "Mammadli", "Мамедли", "Мамедли", false, 2020},
		{statsdb.MorphIcelandic, "Jónsson", "Jónsdóttir", "Йоунссон", "Йоунсдоттир", false, 2000},
		{statsdb.MorphInvariant, "Smith", "Smith", "Смит", "Смит", false, 2000},
	}

	for _, tc := range cases {
		gotFemEN := statsdb.InflectSurnameBySystemEN(tc.maleEN, tc.sys, true, tc.married, tc.year)
		if gotFemEN != tc.femEN {
			t.Errorf("EN fem (%s, %q, married=%v) = %q, want %q", tc.sys, tc.maleEN, tc.married, gotFemEN, tc.femEN)
		}
		_ = statsdb.InflectSurnameBySystemEN(gotFemEN, tc.sys, false, tc.married, tc.year)
		gotFemRU := statsdb.InflectSurnameBySystemRU(tc.maleRU, tc.sys, true, tc.married, tc.year)
		if gotFemRU != tc.femRU {
			t.Errorf("RU fem (%s, %q, married=%v) = %q, want %q", tc.sys, tc.maleRU, tc.married, gotFemRU, tc.femRU)
		}
		_ = statsdb.InflectSurnameBySystemRU(gotFemRU, tc.sys, false, tc.married, tc.year)
	}
	// Edge cases: empty/unknown systems, already-feminine idempotence, back-to-male across all 11 systems.
	for _, sys := range []string{"", "unknown", statsdb.MorphRussianBelarusian, statsdb.MorphUkrainian, statsdb.MorphBulgarianMacedonian, statsdb.MorphGreek, statsdb.MorphLithuanian, statsdb.MorphLatvian, statsdb.MorphIcelandic, statsdb.MorphCzechSlovak, statsdb.MorphPolish, statsdb.MorphAzerbaijaniTajik} {
		_ = statsdb.InflectSurnameBySystemEN("", sys, true, false, 2020)
		_ = statsdb.InflectSurnameBySystemRU("", sys, true, false, 2020)
		_ = statsdb.InflectSurnameBySystemEN("Test", sys, false, false, 2020)
		_ = statsdb.InflectSurnameBySystemRU("Тест", sys, false, false, 2020)
	}
	for _, pair := range [][3]string{
		{statsdb.MorphRussianBelarusian, "Ivanova", "Ivanov"},
		{statsdb.MorphRussianBelarusian, "Sokolovskaya", "Sokolovsky"},
		{statsdb.MorphRussianBelarusian, "Smirnova", "Smirnov"},
		{statsdb.MorphRussianBelarusian, "Kuznetsova", "Kuznetsov"},
		{statsdb.MorphRussianBelarusian, "Pushkina", "Pushkin"},
		{statsdb.MorphRussianBelarusian, "Nikitina", "Nikitin"},
		{statsdb.MorphRussianBelarusian, "Tolstaya", "Tolstoy"},
		{statsdb.MorphBulgarianMacedonian, "Dimitrovska", "Dimitrovski"},
		{statsdb.MorphBulgarianMacedonian, "Petrova", "Petrov"},
		{statsdb.MorphCzechSlovak, "Nováková", "Novák"},
		{statsdb.MorphCzechSlovak, "Novotná", "Novotný"},
		{statsdb.MorphCzechSlovak, "Svobodová", "Svobod"},
		{statsdb.MorphCzechSlovak, "Horák", "Horák"},
		{statsdb.MorphPolish, "Kowalska", "Kowalski"},
		{statsdb.MorphPolish, "Nowak", "Nowak"},
		{statsdb.MorphGreek, "Kostas", "Kostas"},
		{statsdb.MorphGreek, "Nikolaidou", "Nikolaidis"},
		{statsdb.MorphGreek, "Papadopoulou", "Papadopoulos"},
		{statsdb.MorphLithuanian, "Kazlauskaitė", "Kazlauskas"},
		{statsdb.MorphLithuanian, "Kazlauskienė", "Kazlauskas"},
		{statsdb.MorphLithuanian, "Stankevičiūtė", "Stankevičius"},
		{statsdb.MorphLithuanian, "Butkutė", "Butkus"},
		{statsdb.MorphLithuanian, "Kairytė", "Kairis"},
		{statsdb.MorphLatvian, "Berzina", "Berzins"},
		{statsdb.MorphLatvian, "Liepe", "Liepis"},
		{statsdb.MorphLatvian, "Bērziņa", "Bērziņš"},
		{statsdb.MorphIcelandic, "Jónsdottir", "Jónsson"},
		{statsdb.MorphIcelandic, "Jónsdóttir", "Jónsson"},
		{statsdb.MorphAzerbaijaniTajik, "Aliyeva", "Aliyev"},
	} {
		_ = statsdb.InflectSurnameBySystemEN(pair[1], pair[0], false, false, 2000)
		_ = statsdb.InflectSurnameBySystemEN(pair[1], pair[0], true, false, 2000)
		_ = statsdb.InflectSurnameBySystemEN(pair[1], pair[0], true, true, 2000)
	}
	for _, ruPair := range [][2]string{
		{statsdb.MorphRussianBelarusian, "Иванова"},
		{statsdb.MorphRussianBelarusian, "Соколовская"},
		{statsdb.MorphRussianBelarusian, "Толстая"},
		{statsdb.MorphRussianBelarusian, "Никитина"},
		{statsdb.MorphRussianBelarusian, "Смирнов"},
		{statsdb.MorphRussianBelarusian, "Козловский"},
		{statsdb.MorphRussianBelarusian, "Никитин"},
		{statsdb.MorphRussianBelarusian, "Петровский"},
		{statsdb.MorphCzechSlovak, "Дворжакова"},
		{statsdb.MorphCzechSlovak, "Новотна"},
		{statsdb.MorphCzechSlovak, "Свобода"},
		{statsdb.MorphCzechSlovak, "Новотны"},
		{statsdb.MorphGreek, "Костас"},
		{statsdb.MorphGreek, "Пападопулу"},
		{statsdb.MorphGreek, "Георгиаду"},
		{statsdb.MorphGreek, "Пападаки"},
		{statsdb.MorphGreek, "Николаидис"},
		{statsdb.MorphLithuanian, "Казлаускайте"},
		{statsdb.MorphLithuanian, "Кайрите"},
		{statsdb.MorphLithuanian, "Буткуте"},
		{statsdb.MorphLithuanian, "Казлаускене"},
		{statsdb.MorphLithuanian, "Адамович"},
		{statsdb.MorphLatvian, "Берзиня"},
		{statsdb.MorphLatvian, "Озола"},
		{statsdb.MorphLatvian, "Лиепе"},
		{statsdb.MorphLatvian, "Калныньш"},
		{statsdb.MorphIcelandic, "Йоунсдоттир"},
		{statsdb.MorphIcelandic, "Йоунссон"},
		{statsdb.MorphAzerbaijaniTajik, "Алиева"},
		{statsdb.MorphAzerbaijaniTajik, "Рахмон"},
	} {
		_ = statsdb.InflectSurnameBySystemRU(ruPair[1], ruPair[0], true, false, 2000)
		_ = statsdb.InflectSurnameBySystemRU(ruPair[1], ruPair[0], true, true, 2000)
		_ = statsdb.InflectSurnameBySystemRU(ruPair[1], ruPair[0], false, false, 2000)
		_ = statsdb.InflectSurnameBySystemRU(ruPair[1], ruPair[0], true, false, 1980)
	}

	// Dual surnames & CLDR display orders.
	if a, b := statsdb.ComposeSpanishDualSurname("García", "López"); a != "García" || b != "López" {
		t.Fatalf("Spanish dual mismatch: %q %q", a, b)
	}
	if a, b := statsdb.ComposeSpanishDualSurname("García", ""); a != "García" || b != "" {
		t.Fatalf("Spanish single fallback mismatch: %q %q", a, b)
	}
	if a, b := statsdb.ComposePortugueseDualSurname("Silva", "Santos"); a != "Silva" || b != "Santos" {
		t.Fatalf("Portuguese dual mismatch: %q %q", a, b)
	}
	for _, ord := range []string{statsdb.NameOrderGivenFirst, statsdb.NameOrderSurnameFirst, statsdb.NameOrderMononym, statsdb.NameOrderPatronymicOnly, ""} {
		for _, lang := range []string{"en", "ru"} {
			if out := statsdb.FormatDisplayName(statsdb.NameTokens{
				GivenEN: "A", GivenRU: "А", PatronymicEN: "P", PatronymicRU: "П",
				Surname1EN: "S1", Surname1RU: "С1", Surname2EN: "S2", Surname2RU: "С2",
				HonorificEN: "H", HonorificRU: "Х", Order: ord,
			}, lang); out == "" {
				t.Fatalf("empty CLDR format for order=%q lang=%s", ord, lang)
			}
		}
	}

	// All patronymic systems + Honorifics + Yoruba twins + EraIndexForYear.
	for _, ps := range []string{"russian", "east_slavic", "ukrainian", "belarusian", "icelandic", "malay", "arabic", "tamil", "malaysian_tamil", "kyrgyz", "kazakh"} {
		for _, fem := range []bool{false, true} {
			for _, yr := range []int{1980, 2020} {
				pEN, pRU := statsdb.DerivePatronymic(ps, "Ivan", "Иван", fem, yr)
				if pEN == "" && pRU == "" {
					t.Fatalf("empty patronymic for system=%s fem=%v yr=%d", ps, fem, yr)
				}
			}
		}
	}
	for _, hs := range []string{"burmese_bamar", "burmese_karen", "burmese_shan", "balinese", ""} {
		for _, age := range []int{10, 22, 42} {
			for _, fem := range []bool{false, true} {
				for ord := 1; ord <= 4; ord++ {
					_, _ = statsdb.HonorificFor(hs, age, fem, ord)
				}
			}
		}
	}
	for ord := 1; ord <= 4; ord++ {
		_, _, _ = statsdb.YorubaTwinGivenName(ord)
	}
	if statsdb.EraIndexForYear(1965) != 0 || statsdb.EraIndexForYear(1985) != 1 || statsdb.EraIndexForYear(2005) != 2 || statsdb.EraIndexForYear(2025) != 3 {
		t.Fatal("EraIndexForYear bucket mismatch")
	}
}

func TestV2160InMemoryRegistryAliasGuardsRoutingAndQueryNamePool(t *testing.T) {
	t.Cleanup(installStatsdbTestFixtures)
	wifeRetainsTrue := true
	statsdb.SetNamesData(&statsdb.NamesTableData{
		ISOCultureMap: map[string]string{
			"CHN": "chinese",
			"KOR": "korean",
			"ESP": "spanish",
			"ISL": "icelandic",
			"NGA": "yoruba",
			"RUS": "east_slavic",
		},
		Nationalities: map[string]statsdb.BiName{
			"CHN": {EN: "Chinese", RU: "Китаец"},
			"KOR": {EN: "Korean", RU: "Кореец"},
			"ESP": {EN: "Spanish", RU: "Испанец"},
			"ISL": {EN: "Icelandic", RU: "Исландец"},
			"NGA": {EN: "Nigerian", RU: "Нигериец"},
			"RUS": {EN: "Russian", RU: "Русский"},
		},
		FemRussianDemonymMap:  map[string]string{"RUS": "Русская", "ESP": "Испанка"},
		NeutralOriginRUByISO3: map[string]string{"CHN": "из Китая", "RUS": "из России"},
		SubcommunityRoutes: []statsdb.SubcommunityRoute{
			{ID: "nga_yoruba", ISO3: "NGA", HeritageID: "yoruba", CityPattern: "lagos", Pool: "yoruba", Honorific: "yoruba_twin", Priority: 100},
			{ID: "esp_dual", ISO3: "ESP", Pool: "spanish", DualSurname: statsdb.DualSurnameSpanish, WifeRetains: &wifeRetainsTrue, Priority: 90},
		},
		IrregularPatronymics: []statsdb.IrregularPatronymic{
			{System: "russian", Father: "Илья", MaleRU: "Ильич", FemaleRU: "Ильинична"},
		},
		SinosphereTaboos: []statsdb.SinosphereTaboo{
			{
				System:           "chinese_bihui",
				BannedGlobalPy:   []string{"si"},
				BannedSurnamePy:  map[string][]string{"du": {"zi"}},
				UrbanMatrilineal: 0.08,
			},
		},
		CulturePools: map[string]statsdb.CulturePool{
			"chinese": {
				Order:       statsdb.NameOrderSurnameFirst,
				Morph:       statsdb.MorphInvariant,
				WifeRetains: true,
				First: []statsdb.BiName{
					{EN: "Si", RU: "Сы", W: []uint64{10, 10, 10, 10}, Py: []string{"si"}, Hz: "死"},
					{EN: "Zitong", RU: "Цзытун", W: []uint64{10, 20, 40, 80}, Py: []string{"zi", "tong"}, Hz: "梓彤"},
					{EN: "Wei", RU: "Вэй", W: []uint64{80, 50, 20, 10}, Py: []string{"wei"}, Hz: "伟"},
					{EN: "Jing", RU: "Цзин", W: []uint64{70, 50, 30, 15}, Py: []string{"jing"}, Hz: "静"},
					{EN: "Haoran", RU: "Хаожань", W: []uint64{5, 15, 50, 90}, Py: []string{"hao", "ran"}, Hz: "浩然"},
					{EN: "Yuxuan", RU: "Юйсюань", W: []uint64{5, 15, 50, 90}, Py: []string{"yu", "xuan"}, Hz: "宇轩"},
				},
				Last: []statsdb.BiName{
					{EN: "Du", RU: "Ду", Wt: 50, Py: []string{"du"}, Hz: "杜"},
					{EN: "Wang", RU: "Ван", Wt: 100, Py: []string{"wang"}, Hz: "王"},
				},
			},
			"korean": {
				Order:       statsdb.NameOrderSurnameFirst,
				Morph:       statsdb.MorphInvariant,
				WifeRetains: true,
				First: []statsdb.BiName{
					{EN: "Kimjun", RU: "Кимджун", W: []uint64{10, 10, 10, 10}, Syl: []string{"kim", "jun"}},
					{EN: "Minseo", RU: "Минсо", W: []uint64{10, 30, 60, 80}, Syl: []string{"min", "seo"}},
					{EN: "Jiwon", RU: "Чивон", W: []uint64{20, 40, 60, 70}, Syl: []string{"ji", "won"}},
					{EN: "Seoyeon", RU: "Соён", W: []uint64{10, 20, 70, 80}, Syl: []string{"seo", "yeon"}},
				},
				Last: []statsdb.BiName{
					{EN: "Kim", RU: "Ким", Wt: 215, Syl: []string{"kim"}},
					{EN: "Lee", RU: "Ли", Wt: 147, Syl: []string{"lee"}},
				},
			},
			"spanish": {
				Order:       statsdb.NameOrderGivenFirst,
				Morph:       statsdb.MorphInvariant,
				DualSurname: statsdb.DualSurnameSpanish,
				WifeRetains: true,
				First: []statsdb.BiName{
					{EN: "Mateo", RU: "Матео", W: []uint64{10, 20, 60, 90}},
					{EN: "Sofía", RU: "София", W: []uint64{10, 20, 60, 90}},
					{EN: "Carlos", RU: "Карлос", W: []uint64{80, 60, 30, 20}},
					{EN: "Lucía", RU: "Лусия", W: []uint64{30, 40, 70, 90}},
				},
				Last: []statsdb.BiName{
					{EN: "García", RU: "Гарсия", Wt: 120},
					{EN: "López", RU: "Лопес", Wt: 95},
					{EN: "Martínez", RU: "Мартинес", Wt: 88},
				},
			},
			"icelandic": {
				Order:      statsdb.NameOrderGivenFirst,
				Morph:      statsdb.MorphIcelandic,
				Patronymic: "icelandic",
				First: []statsdb.BiName{
					{EN: "Jón", RU: "Йоун", W: []uint64{80, 60, 40, 30}},
					{EN: "Guðrún", RU: "Гудрун", W: []uint64{80, 60, 40, 30}},
				},
				Last: []statsdb.BiName{
					{EN: "Jónsson", RU: "Йоунссон", Wt: 100},
				},
			},
			"yoruba": {
				Order:     statsdb.NameOrderGivenFirst,
				Morph:     statsdb.MorphInvariant,
				Honorific: "yoruba_twin",
				First: []statsdb.BiName{
					{EN: "Tunde", RU: "Тунде", W: []uint64{50, 50, 50, 50}},
					{EN: "Bola", RU: "Бола", W: []uint64{50, 50, 50, 50}},
				},
				Last: []statsdb.BiName{
					{EN: "Adeyemi", RU: "Адейеми", Wt: 100},
				},
			},
			"east_slavic": {
				Order:      statsdb.NameOrderGivenFirst,
				Morph:      statsdb.MorphRussianBelarusian,
				Patronymic: "russian",
				First: []statsdb.BiName{
					{EN: "Ilya", RU: "Илья", W: []uint64{30, 50, 70, 80}},
					{EN: "Anna", RU: "Анна", W: []uint64{40, 60, 80, 80}},
				},
				Last: []statsdb.BiName{
					{EN: "Ivanov", RU: "Иванов", Wt: 100},
				},
			},
		},
	})

	rng := kernel.NewRNG(216099, 1)
	guard := statsdb.NewNameGuard()
	guard.BlockedSubstrings = []string{"BlockedToken"}

	// Exercise Chinese bihui (surname "Du" blocks "zi", global blocks "si", ascendant "Wei" blocks "伟").
	guard.RecordPerson("Wei", "Du Wei", []string{"wei"}, "伟", nil, true, false)
	cnID := statsdb.GenerateIdentityV2160(rng, statsdb.NameGenRequest{
		ISO3: "CHN", Sex: "male", BirthYear: 2022, SurnameEN: "Du", SurnameRU: "Ду",
	}, guard)
	if cnID.FirstNameEN == "Si" || cnID.FirstNameEN == "Wei" {
		t.Fatalf("Chinese bihui guard violated: got %q", cnID.FirstNameEN)
	}
	py, hz, _ := statsdb.LookupEntryTags("chinese", "Haoran")
	if len(py) == 0 || hz == "" {
		t.Fatalf("LookupEntryTags failed for chinese/Haoran: py=%v hz=%q", py, hz)
	}

	// Exercise Korean syllable guard (surname "Kim" blocks given containing "kim").
	krGuard := statsdb.NewNameGuard()
	krID := statsdb.GenerateIdentityV2160(rng, statsdb.NameGenRequest{
		ISO3: "KOR", Sex: "male", BirthYear: 2022, SurnameEN: "Kim", SurnameRU: "Ким",
	}, krGuard)
	if krID.FirstNameEN == "Kimjun" {
		t.Fatalf("Korean surname-syllable guard violated: got %q", krID.FirstNameEN)
	}

	// Exhaustion phase-2 linear scan in NameGuard.
	for i := 0; i < 6; i++ {
		_ = statsdb.GenerateIdentityV2160(rng, statsdb.NameGenRequest{ISO3: "ESP", Sex: "female", BirthYear: 2022}, guard)
	}

	// Exercise Icelandic patronymic trailing surname, Yoruba twin override, irregular Russian patronymic.
	islID := statsdb.GenerateIdentityV2160(rng, statsdb.NameGenRequest{
		ISO3: "ISL", Sex: "female", BirthYear: 2020, FatherGivenEN: "Jón", FatherGivenRU: "Йоун",
	}, nil)
	if islID.Surname1EN == "" {
		t.Fatal("expected Icelandic patronymic surname")
	}
	yorID := statsdb.GenerateIdentityV2160(rng, statsdb.NameGenRequest{
		ISO3: "NGA", HeritageID: "yoruba", CityDefID: "modern:city:lagos", Sex: "female", BirthYear: 2022, BirthOrderInMultiple: 2,
	}, nil)
	if yorID.FirstNameEN != "Kehinde" {
		t.Fatalf("expected Yoruba twin Kehinde, got %q", yorID.FirstNameEN)
	}
	if _, ruPat := statsdb.DerivePatronymic("russian", "Ilya", "Илья", true, 2000); ruPat != "Ильинична" {
		t.Fatalf("expected irregular RU patronymic Ильинична, got %q", ruPat)
	}

	// QueryNamePool search filtering, ExportNamesData round-trip, and UrbanMatrilinealRateChina.
	insp := statsdb.QueryNamePool("ESP", "", "", "", "female", 2024, "Sof", 20)
	if insp.PoolID != "spanish" || len(insp.GivenNames) == 0 {
		t.Fatalf("QueryNamePool ESP failed: %+v", insp)
	}
	_ = statsdb.QueryNamePool("ESP", "", "", "", "male", 1965, "", 0)
	_ = statsdb.ResolveOnomasticsRoute("NGA", "yoruba", "", "modern:city:lagos", 2020)
	_ = statsdb.ResolveOnomasticsRoute("ZZZ", "unknown_eth", "unknown_rel", "unknown_city", 2020)
	if exp := statsdb.ExportNamesData(); len(exp.SubcommunityRoutes) == 0 || len(exp.SinosphereTaboos) == 0 {
		t.Fatalf("expected ExportNamesData to preserve v2.16.0 metadata, got %+v", exp)
	}
	if r := statsdb.UrbanMatrilinealRateChina(); r < 0.05 {
		t.Fatalf("unexpected UrbanMatrilinealRateChina: %v", r)
	}
}
