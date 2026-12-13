package rumorph_test

import (
	"slices"
	"testing"

	"worldline/internal/i18n/rumorph"
)

func TestInflectPersonsSurnamesToponymsAndRoles(t *testing.T) {
	t.Parallel()

	m := rumorph.New()

	// 1. Male & female Slavic full names across ALL 6 cases + patronymics + foreign/Ukrainian invariables.
	personCases := []struct {
		text    string
		c       uint8
		gender  uint8
		culture string
		want    string
	}{
		{"Алексей Соколов", rumorph.CaseNom, rumorph.GenderMasc, "east_slavic", "Алексей Соколов"},
		{"Алексей Соколов", rumorph.CaseGen, rumorph.GenderMasc, "east_slavic", "Алексея Соколова"},
		{"Алексей Соколов", rumorph.CaseDat, rumorph.GenderMasc, "east_slavic", "Алексею Соколову"},
		{"Алексей Соколов", rumorph.CaseAcc, rumorph.GenderMasc, "east_slavic", "Алексея Соколова"},
		{"Алексей Соколов", rumorph.CaseIns, rumorph.GenderMasc, "east_slavic", "Алексеем Соколовым"},
		{"Алексей Соколов", rumorph.CasePre, rumorph.GenderMasc, "east_slavic", "Алексее Соколове"},

		{"Анна Соколова", rumorph.CaseGen, rumorph.GenderFem, "east_slavic", "Анны Соколовой"},
		{"Анна Соколова", rumorph.CaseDat, rumorph.GenderFem, "east_slavic", "Анне Соколовой"},
		{"Анна Соколова", rumorph.CaseAcc, rumorph.GenderFem, "east_slavic", "Анну Соколову"},
		{"Анна Соколова", rumorph.CaseIns, rumorph.GenderFem, "east_slavic", "Анной Соколовой"},
		{"Анна Соколова", rumorph.CasePre, rumorph.GenderFem, "east_slavic", "Анне Соколовой"},

		{"Лука Ковальский", rumorph.CaseGen, rumorph.GenderMasc, "balkan_slavic", "Луки Ковальского"},
		{"Лука Ковальский", rumorph.CaseDat, rumorph.GenderMasc, "balkan_slavic", "Луке Ковальскому"},
		{"Лука Ковальский", rumorph.CaseAcc, rumorph.GenderMasc, "balkan_slavic", "Луку Ковальского"},
		{"Лука Ковальский", rumorph.CaseIns, rumorph.GenderMasc, "balkan_slavic", "Лукой Ковальским"},
		{"Лука Ковальский", rumorph.CasePre, rumorph.GenderMasc, "balkan_slavic", "Луке Ковальском"},

		{"Клара Ковальская", rumorph.CaseGen, rumorph.GenderFem, "balkan_slavic", "Клары Ковальской"},
		{"Клара Ковальская", rumorph.CaseDat, rumorph.GenderFem, "balkan_slavic", "Кларе Ковальской"},
		{"Клара Ковальская", rumorph.CaseAcc, rumorph.GenderFem, "balkan_slavic", "Клару Ковальскую"},
		{"Клара Ковальская", rumorph.CaseIns, rumorph.GenderFem, "balkan_slavic", "Кларой Ковальской"},

		{"Дмитрий Сергеевич Орлов", rumorph.CaseGen, rumorph.GenderMasc, "east_slavic", "Дмитрия Сергеевича Орлова"},
		{"Дмитрий Сергеевич Орлов", rumorph.CaseDat, rumorph.GenderMasc, "east_slavic", "Дмитрию Сергеевичу Орлову"},
		{"Дмитрий Сергеевич Орлов", rumorph.CaseAcc, rumorph.GenderMasc, "east_slavic", "Дмитрия Сергеевича Орлова"},
		{"Дмитрий Сергеевич Орлов", rumorph.CaseIns, rumorph.GenderMasc, "east_slavic", "Дмитрием Сергеевичем Орловым"},
		{"Дмитрий Сергеевич Орлов", rumorph.CasePre, rumorph.GenderMasc, "east_slavic", "Дмитрии Сергеевиче Орлове"},

		{"Анна Ивановна Смирнова", rumorph.CaseGen, rumorph.GenderFem, "east_slavic", "Анны Ивановны Смирновой"},
		{"Анна Ивановна Смирнова", rumorph.CaseAcc, rumorph.GenderFem, "east_slavic", "Анну Ивановну Смирнову"},
		{"Дарья Ницца", rumorph.CaseGen, rumorph.GenderFem, "east_slavic", "Дарьи Ниццы"},
		{"Дарья Ницца", rumorph.CaseIns, rumorph.GenderFem, "east_slavic", "Дарьей Ниццей"},
		{"Ольга Шмидт", rumorph.CaseGen, rumorph.GenderFem, "germanic", "Ольги Шмидт"},
		{"Катя Прага", rumorph.CaseGen, rumorph.GenderFem, "west_slavic", "Кати Праги"},
		{"Клэр Дюма", rumorph.CaseGen, rumorph.GenderFem, "french", "Клэр Дюма"},
		{"Жан Дюма", rumorph.CaseGen, rumorph.GenderMasc, "french", "Жана Дюма"},
		{"Вэй Лин Тан", rumorph.CaseGen, rumorph.GenderMasc, "southeast_asian", "Вэя Лин Тана"},
		{"Игорь Черных", rumorph.CaseIns, rumorph.GenderMasc, "east_slavic", "Игорем Черных"},
		{"Элиф Йылмаз", rumorph.CaseIns, rumorph.GenderFem, "turkish", "Элиф Йылмаз"},
		{"Милица Петрович", rumorph.CaseIns, rumorph.GenderFem, "balkan_slavic", "Милицей Петрович"},
		{"Светлана Шевченко", rumorph.CaseIns, rumorph.GenderFem, "east_slavic", "Светланой Шевченко"},
		{"Любовь Васильева", rumorph.CaseIns, rumorph.GenderFem, "east_slavic", "Любовью Васильевой"},
		{"Илья Фёдоров", rumorph.CaseIns, rumorph.GenderMasc, "east_slavic", "Ильёй Фёдоровым"},
	}
	for _, tc := range personCases {
		got := m.Inflect(tc.text, tc.c, tc.gender, rumorph.ClassPersonFull, "", tc.culture, true)
		if got != tc.want {
			t.Errorf("Inflect(%q, case=%d, g=%d, cul=%s) = %q, want %q", tc.text, tc.c, tc.gender, tc.culture, got, tc.want)
		}
	}

	// 2. Cities across ALL declension types & cases + prepositions.
	cityCases := []struct {
		text string
		c    uint8
		prep string
		want string
	}{
		{"Берлин", rumorph.CaseGen, "из", "из Берлина"},
		{"Берлин", rumorph.CaseDat, "", "Берлину"},
		{"Берлин", rumorph.CaseAcc, "в", "в Берлин"},
		{"Берлин", rumorph.CaseIns, "", "Берлином"},
		{"Берлин", rumorph.CasePre, "в", "в Берлине"},
		{"Франкфурт", rumorph.CaseAcc, "в", "во Франкфурт"},
		{"Франкфурт", rumorph.CasePre, "в", "во Франкфурте"},
		{"Москва", rumorph.CaseAcc, "в", "в Москву"},
		{"Москва", rumorph.CaseGen, "из", "из Москвы"},
		{"Токио", rumorph.CasePre, "в", "в Токио"},
		{"Нью-Йорк", rumorph.CasePre, "в", "в Нью-Йорке"},
		{"Львов", rumorph.CasePre, "в", "во Львове"},
		{"Львов", rumorph.CaseIns, "с", "со Львовом"},
		{"Киев", rumorph.CaseIns, "", "Киевом"},
		{"Казань", rumorph.CasePre, "в", "в Казани"},
		{"Казань", rumorph.CaseIns, "", "Казанью"},
		{"Афины", rumorph.CaseGen, "из", "из Афин"},
		{"Афины", rumorph.CasePre, "в", "в Афинах"},
		{"Остин", rumorph.CasePre, "о", "об Остине"},
		{"Брюссель", rumorph.CaseGen, "", "Брюсселя"},
		{"Брюссель", rumorph.CaseDat, "", "Брюсселю"},
		{"Брюссель", rumorph.CaseAcc, "", "Брюссель"},
		{"Брюссель", rumorph.CaseIns, "", "Брюсселем"},
		{"Брюссель", rumorph.CasePre, "в", "в Брюсселе"},
		{"Дубай", rumorph.CaseGen, "", "Дубая"},
		{"Дубай", rumorph.CaseDat, "", "Дубаю"},
		{"Дубай", rumorph.CaseIns, "", "Дубаем"},
		{"Дубай", rumorph.CasePre, "в", "в Дубае"},
		{"Либерец", rumorph.CaseGen, "", "Либерца"},
		{"Либерец", rumorph.CasePre, "в", "в Либерце"},
		{"Великий Новгород", rumorph.CaseGen, "из", "из Великого Новгорода"},
		{"Великий Новгород", rumorph.CasePre, "в", "в Великом Новгороде"},
		{"Албания Центр 3", rumorph.CasePre, "в", "в Албания Центре 3"},
		{"Гана Порт", rumorph.CasePre, "в", "в Гана Порте"},
	}
	for _, tc := range cityCases {
		inf := m.Inflect(tc.text, tc.c, rumorph.GenderUnknown, rumorph.ClassCity, "", "", false)
		got := inf
		if tc.prep != "" {
			got = m.AgreePrep(tc.prep, inf, "", tc.text)
		}
		if got != tc.want {
			t.Errorf("city(%q, case=%d, prep=%q) = %q, want %q", tc.text, tc.c, tc.prep, got, tc.want)
		}
	}

	// 3. Countries, plural noun phrases & prepositions.
	countryCases := []struct {
		text string
		iso3 string
		c    uint8
		prep string
		want string
	}{
		{"Германия", "DEU", rumorph.CasePre, "в", "в Германии"},
		{"Франция", "FRA", rumorph.CasePre, "в", "во Франции"},
		{"Кипр", "CYP", rumorph.CasePre, "в", "на Кипре"},
		{"Кипр", "CYP", rumorph.CaseGen, "из", "с Кипра"},
		{"Шри-Ланка", "LKA", rumorph.CaseGen, "из", "со Шри-Ланки"},
		{"Филиппины", "PHL", rumorph.CasePre, "в", "на Филиппинах"},
		{"США", "USA", rumorph.CaseIns, "с", "со США"},
		{"США", "USA", rumorph.CasePre, "в", "в США"},
		{"Южная Корея", "KOR", rumorph.CasePre, "в", "в Южной Корее"},
		{"Марокко", "MAR", rumorph.CasePre, "в", "в Марокко"},
		{"Австрия", "AUT", rumorph.CasePre, "о", "об Австрии"},
		{"Маврикий", "MUS", rumorph.CasePre, "в", "на Маврикии"},
		{"Маврикий", "MUS", rumorph.CaseGen, "из", "с Маврикия"},
		{"Маврикий", "MUS", rumorph.CaseDat, "", "Маврикию"},
		{"Маврикий", "MUS", rumorph.CaseIns, "", "Маврикием"},
		{"Индия", "IND", rumorph.CaseAcc, "", "Индию"},
		{"Индия", "IND", rumorph.CaseIns, "", "Индией"},
		{"Индия", "IND", rumorph.CasePre, "в", "в Индии"},
	}
	for _, tc := range countryCases {
		inf := m.Inflect(tc.text, tc.c, rumorph.GenderUnknown, rumorph.ClassCountry, "iso3:"+tc.iso3, "", false)
		got := inf
		if tc.prep != "" {
			got = m.AgreePrep(tc.prep, inf, "iso3:"+tc.iso3, tc.text)
		}
		if got != tc.want {
			t.Errorf("country(%q/%s, case=%d, prep=%q) = %q, want %q", tc.text, tc.iso3, tc.c, tc.prep, got, tc.want)
		}
	}

	// Plural adjectives/nouns ("Соединённые Штаты" / "Северные земли" / "Синяя река" / "Древний город").
	for _, c := range []uint8{rumorph.CaseGen, rumorph.CaseDat, rumorph.CaseAcc, rumorph.CaseIns, rumorph.CasePre} {
		_ = m.Inflect("Новые рынки", c, rumorph.GenderPlural, rumorph.ClassGeneric, "", "", false)
		_ = m.Inflect("Синие горы", c, rumorph.GenderPlural, rumorph.ClassGeneric, "", "", true)
		_ = m.Inflect("Древний город", c, rumorph.GenderMasc, rumorph.ClassGeneric, "", "", false)
		_ = m.Inflect("Синяя река", c, rumorph.GenderFem, rumorph.ClassGeneric, "", "", false)
	}

	// 4. Multi-word roles, parentheses & irregular single first names.
	roleCases := []struct {
		text string
		c    uint8
		want string
	}{
		{"Ведущий системный архитектор", rumorph.CaseIns, "Ведущим системным архитектором"},
		{"Управляющий недвижимостью", rumorph.CaseGen, "Управляющего недвижимостью"},
		{"Вице-президент по финансам", rumorph.CaseIns, "Вице-президентом по финансам"},
		{"Инженер-программист", rumorph.CaseGen, "Инженера-программиста"},
		{"Старший инженер-программист", rumorph.CaseGen, "Старшего инженера-программиста"},
		{"Старший инженер-программист", rumorph.CaseDat, "Старшему инженеру-программисту"},
		{"Старший инженер-программист", rumorph.CasePre, "Старшем инженере-программисте"},
		{"Младший аналитик", rumorph.CaseGen, "Младшего аналитика"},
		{"Старший инженер по данным", rumorph.CaseIns, "Старшим инженером по данным"},
		{"Старший разработчик (R4)", rumorph.CaseIns, "Старшим разработчиком (R4)"},
		{"Директор по развитию", rumorph.CaseDat, "Директору по развитию"},
		{"Салтыков-Щедрин", rumorph.CaseGen, "Салтыкова-Щедрина"},
	}
	for _, tc := range roleCases {
		cl := rumorph.ClassRole
		if tc.text == "Салтыков-Щедрин" {
			cl = rumorph.ClassPersonLast
		}
		if got := m.Inflect(tc.text, tc.c, rumorph.GenderMasc, cl, "", "", true); got != tc.want {
			t.Errorf("role/compound(%q, case=%d) = %q, want %q", tc.text, tc.c, got, tc.want)
		}
	}
	if got := m.Inflect("Старшая", rumorph.CaseGen, rumorph.GenderFem, rumorph.ClassGeneric, "", "", false); got != "Старшей" {
		t.Errorf("fem Старшая Gen = %q, want %q", got, "Старшей")
	}
	if got := m.Inflect("Старшая", rumorph.CaseAcc, rumorph.GenderFem, rumorph.ClassGeneric, "", "", false); got != "Старшую" {
		t.Errorf("fem Старшая Acc = %q, want %q", got, "Старшую")
	}
	for _, c := range []uint8{rumorph.CaseGen, rumorph.CaseDat, rumorph.CaseAcc, rumorph.CaseIns, rumorph.CasePre} {
		if got := m.Inflect("Павел", c, rumorph.GenderMasc, rumorph.ClassPersonFirst, "", "", true); got == "" {
			t.Fatal("empty Павел")
		}
	}
	// Acronyms, digits, Latin, and soft vowel-stem cases.
	for _, inv := range []string{"", "MBA", "123", "DevOps", "Токио", "Кингстон"} {
		_ = m.Inflect(inv, rumorph.CaseGen, rumorph.GenderMasc, rumorph.ClassGeneric, "", "", false)
	}

	// 5. Patronymic generator & Gender guessing.
	patCases := []struct {
		father string
		fem    bool
		want   string
	}{
		{"Иван", false, "Иванович"},
		{"Иван", true, "Ивановна"},
		{"Алексей", false, "Алексеевич"},
		{"Дмитрий", true, "Дмитриевна"},
		{"Василий", false, "Васильевич"},
		{"Василий", true, "Васильевна"},
		{"Евгений", false, "Евгеньевич"},
		{"Евгений", true, "Евгеньевна"},
		{"Юрий", false, "Юрьевич"},
		{"Юрий", true, "Юрьевна"},
		{"Виталий", false, "Витальевич"},
		{"Виталий", true, "Витальевна"},
		{"Аркадий", true, "Аркадиевна"},
		{"Игорь", false, "Игоревич"},
		{"Никола", true, "Николовна"},
		{"Фома", false, "Фомич"},
		{"Лев", false, "Львович"},
		{"Илья", false, "Ильич"},
		{"Илья", true, "Ильинична"},
		{"Никита", true, "Никитична"},
		{"Пётр", false, "Петрович"},
		{"John", false, ""},
		{"", false, ""},
	}
	for _, tc := range patCases {
		if got := rumorph.PatronymicFromFather(tc.father, tc.fem); got != tc.want {
			t.Errorf("PatronymicFromFather(%q, %v) = %q, want %q", tc.father, tc.fem, got, tc.want)
		}
	}

	if m.GuessFirstNameGender("") != rumorph.GenderUnknown ||
		m.GuessFirstNameGender("Илья") != rumorph.GenderMasc ||
		m.GuessFirstNameGender("Анна") != rumorph.GenderFem ||
		m.GuessFirstNameGender("Клэр") != rumorph.GenderFem ||
		m.GuessFirstNameGender("Иван") != rumorph.GenderMasc {
		t.Fatal("GuessFirstNameGender mismatch")
	}
	if m.GuessEntityGender("", rumorph.ClassGeneric, "") != rumorph.GenderUnknown ||
		m.GuessEntityGender("США", rumorph.ClassCountry, "iso3:USA") != rumorph.GenderPlural ||
		m.GuessEntityGender("Марокко", rumorph.ClassCountry, "") != rumorph.GenderNeut ||
		m.GuessEntityGender("Германия", rumorph.ClassCountry, "") != rumorph.GenderFem ||
		m.GuessEntityGender("Афины", rumorph.ClassCity, "") != rumorph.GenderPlural ||
		m.GuessEntityGender("Казань", rumorph.ClassCity, "") != rumorph.GenderFem ||
		m.GuessEntityGender("Москва", rumorph.ClassCity, "") != rumorph.GenderFem ||
		m.GuessEntityGender("Берлин", rumorph.ClassCity, "") != rumorph.GenderMasc ||
		m.GuessEntityGender("Саша Соколова", rumorph.ClassPersonFull, "") != rumorph.GenderFem ||
		m.GuessEntityGender("Окно", rumorph.ClassGeneric, "") != rumorph.GenderNeut ||
		m.GuessEntityGender("Книга", rumorph.ClassGeneric, "") != rumorph.GenderFem ||
		m.GuessEntityGender("Дом", rumorph.ClassGeneric, "") != rumorph.GenderMasc {
		t.Fatal("GuessEntityGender mismatch")
	}
	if !slices.Equal([]string{m.AgreePrep("по", "городу", "", "")}, []string{"по городу"}) {
		t.Fatal("AgreePrep default branch mismatch")
	}

	// 6. v0.19.2: Feminine -ая toponyms (Сурабая/Прая), 3-token female name, indecl Бангладеш, islands, hyphenated cities, foreign name genders.
	if got := m.AgreePrep("в", m.Inflect("Сурабая", rumorph.CasePre, rumorph.GenderFem, rumorph.ClassCity, "", "", false), "", "Сурабая"); got != "в Сурабае" {
		t.Errorf("Сурабая Pre = %q, want в Сурабае", got)
	}
	if got := m.AgreePrep("в", m.Inflect("Прая", rumorph.CasePre, rumorph.GenderFem, rumorph.ClassCity, "", "", false), "", "Прая"); got != "в Прае" {
		t.Errorf("Прая Pre = %q, want в Прае", got)
	}
	if got := m.Inflect("Эмма Де Врис", rumorph.CaseGen, rumorph.GenderFem, rumorph.ClassPersonFull, "", "dutch_flemish", true); got != "Эммы Де Врис" {
		t.Errorf("3-token female name Gen = %q, want Эммы Де Врис", got)
	}
	if got := m.AgreePrep("в", m.Inflect("Бангладеш", rumorph.CasePre, rumorph.GenderUnknown, rumorph.ClassCountry, "iso3:BGD", "", false), "iso3:BGD", "Бангладеш"); got != "в Бангладеш" {
		t.Errorf("Бангладеш Pre = %q, want в Бангладеш", got)
	}
	for _, tc := range []struct{ text, iso, want string }{
		{"Фиджи", "FJI", "на Фиджи"},
		{"Тринидад и Тобаго", "TTO", "на Тринидаде и Тобаго"},
		{"Антигуа и Барбуда", "ATG", "на Антигуа и Барбуде"},
		{"Сент-Китс и Невис", "KNA", "на Сент-Китсе и Невисе"},
		{"Тонга", "TON", "на Тонга"},
	} {
		inf := m.Inflect(tc.text, rumorph.CasePre, rumorph.GenderUnknown, rumorph.ClassCountry, "iso3:"+tc.iso, "", false)
		if got := m.AgreePrep("в", inf, "iso3:"+tc.iso, tc.text); got != tc.want {
			t.Errorf("island %s/%s = %q, want %q", tc.iso, tc.text, got, tc.want)
		}
	}
	for _, tc := range []struct{ text, want string }{
		{"Бахр-Дар", "в Бахр-Даре"},
		{"Беэр-Шева", "в Беэр-Шеве"},
		{"Ша-Тин", "в Ша-Тине"},
		{"Дыре-Дауа", "в Дыре-Дауа"},
		{"Ювяскюля", "в Ювяскюля"},
	} {
		inf := m.Inflect(tc.text, rumorph.CasePre, rumorph.GenderUnknown, rumorph.ClassCity, "", "", false)
		if got := m.AgreePrep("в", inf, "", tc.text); got != tc.want {
			t.Errorf("city %s = %q, want %q", tc.text, got, tc.want)
		}
	}
	if m.GuessFirstNameGender("Айгуль") != rumorph.GenderFem || m.GuessFirstNameGender("Муса") != rumorph.GenderMasc {
		t.Fatalf("unexpected v0.19.2 gender guess: Айгуль=%d Муса=%d", m.GuessFirstNameGender("Айгуль"), m.GuessFirstNameGender("Муса"))
	}

	// 7. v0.19.5: Roles (2-adj, female, participle+Ins, slash, abbrev, hyphen, fleeting, врачом),
	// cities (Лиепая, Познань, Лодзь, Джинджа, Тахуа, 3-part hyphenated, multi-word space),
	// culture-scoped Turkish surnames, and female/male name gender disambiguation.
	v0195Roles := []struct {
		text string
		c    uint8
		want string
	}{
		{"Ведущий штатный инженер", rumorph.CaseGen, "Ведущего штатного инженера"},
		{"Младший научный сотрудник", rumorph.CaseIns, "Младшим научным сотрудником"},
		{"Главный ветеринарный врач", rumorph.CaseIns, "Главным ветеринарным врачом"},
		{"Медицинская сестра / Медбрат", rumorph.CaseGen, "Медицинской сестры / Медбрата"},
		{"Старшая медсестра / Медбрат", rumorph.CaseIns, "Старшей медсестрой / Медбратом"},
		{"Культовая фигура эпохи", rumorph.CaseIns, "Культовой фигурой эпохи"},
		{"Управляющий магазином", rumorph.CaseIns, "Управляющим магазином"},
		{"Заведующий отделением", rumorph.CaseGen, "Заведующего отделением"},
		{"Управляющий партнёр юрфирмы", rumorph.CaseGen, "Управляющего партнёра юрфирмы"},
		{"Младший фин. аналитик", rumorph.CaseGen, "Младшего фин. аналитика"},
		{"Бренд- и медиа-стратег", rumorph.CaseIns, "Бренд- и медиа-стратегом"},
		{"Главный бренд-директор (Спец.)", rumorph.CaseGen, "Главного бренд-директора (Спец.)"},
		{"Премьер-министр", rumorph.CaseGen, "Премьер-министра"},
		{"Врач-стоматолог хирург", rumorph.CaseIns, "Врачом-стоматологом хирургом"},
		{"Посол / Директор по госполитике", rumorph.CaseGen, "Посла / Директора по госполитике"},
		{"Ведущий врач-хирург / Консультант", rumorph.CaseIns, "Ведущим врачом-хирургом / Консультантом"},
		{"Звезда лиги (Матч звёзд)", rumorph.CaseGen, "Звезды лиги (Матч звёзд)"},
	}
	for _, tc := range v0195Roles {
		if got := m.Inflect(tc.text, tc.c, rumorph.GenderMasc, rumorph.ClassRole, "", "", true); got != tc.want {
			t.Errorf("v0195 role(%q, case=%d) = %q, want %q", tc.text, tc.c, got, tc.want)
		}
	}

	v0195Cities := []struct {
		text string
		c    uint8
		prep string
		want string
	}{
		{"Лиепая", rumorph.CasePre, "в", "в Лиепае"},
		{"Лиепая", rumorph.CaseGen, "из", "из Лиепаи"},
		{"Познань", rumorph.CasePre, "в", "в Познани"},
		{"Познань", rumorph.CaseIns, "", "Познанью"},
		{"Лодзь", rumorph.CasePre, "в", "в Лодзи"},
		{"Джинджа", rumorph.CasePre, "в", "в Джиндже"},
		{"Джинджа", rumorph.CaseGen, "из", "из Джинджи"},
		{"Тахуа", rumorph.CasePre, "в", "в Тахуа"},
		{"Ростов-на-Дону", rumorph.CasePre, "в", "в Ростове-на-Дону"},
		{"Франкфурт-на-Майне", rumorph.CasePre, "в", "во Франкфурте-на-Майне"},
		{"Бандар-Сери-Бегаван", rumorph.CasePre, "в", "в Бандар-Сери-Бегаване"},
		{"Санта Крус", rumorph.CasePre, "в", "в Санта Крусе"},
		{"Стара-Загора", rumorph.CasePre, "в", "в Стара-Загоре"},
		{"Париж", rumorph.CaseIns, "", "Парижем"},
	}
	for _, tc := range v0195Cities {
		inf := m.Inflect(tc.text, tc.c, rumorph.GenderUnknown, rumorph.ClassCity, "", "", false)
		got := inf
		if tc.prep != "" {
			got = m.AgreePrep(tc.prep, inf, "", tc.text)
		}
		if got != tc.want {
			t.Errorf("v0195 city(%q, case=%d, prep=%q) = %q, want %q", tc.text, tc.c, tc.prep, got, tc.want)
		}
	}

	// Fleeting stems & stressed sibilant Ins -ом vs non-Slavic Turkish surnames.
	if got := m.Inflect("Владелец", rumorph.CaseGen, rumorph.GenderMasc, rumorph.ClassGeneric, "", "", true); got != "Владельца" {
		t.Errorf("Владелец Gen = %q, want Владельца", got)
	}
	if got := m.Inflect("Боец", rumorph.CaseIns, rumorph.GenderMasc, rumorph.ClassGeneric, "", "", true); got != "Бойцом" {
		t.Errorf("Боец Ins = %q, want Бойцом", got)
	}
	if got := m.Inflect("Мехмет Шахин", rumorph.CaseIns, rumorph.GenderMasc, rumorph.ClassPersonFull, "", "turkish", true); got != "Мехметом Шахином" {
		t.Errorf("Turkish Ins = %q, want Мехметом Шахином", got)
	}
	if got := m.Inflect("TON", rumorph.CaseNom, rumorph.GenderNeut, rumorph.ClassCountry, "iso3:TON", "", false); got != "TON" {
		t.Errorf("unexpected TON output: %q", got)
	}
	for _, fn := range []string{"Эмили", "Эбигейл", "Камиль", "Зури", "Нив", "Дефне"} {
		if g := m.GuessFirstNameGender(fn); g != rumorph.GenderFem {
			t.Errorf("GuessFirstNameGender(%q) = %d, want Fem", fn, g)
		}
	}
	for _, mn := range []string{"Ноа", "Сора", "Хамза", "Мин", "Дарра"} {
		if g := m.GuessFirstNameGender(mn); g != rumorph.GenderMasc {
			t.Errorf("GuessFirstNameGender(%q) = %d, want Masc", mn, g)
		}
	}
}
