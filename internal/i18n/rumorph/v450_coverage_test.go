package rumorph

import "testing"

func TestV450InternalHelperEdgeCases(t *testing.T) {
	if env := captureEnvelope(""); env.allUpper || env.title {
		t.Fatalf("captureEnvelope empty = %+v", env)
	}
	if got := (capEnvelope{title: true}).apply(""); got != "" {
		t.Fatalf("apply empty = %q", got)
	}
	if isAllDigits("") {
		t.Fatal("isAllDigits empty must be false")
	}
	if lastRune("") != 0 {
		t.Fatal("lastRune empty must be 0")
	}
	if trimLastRunes("а", 2) != "" {
		t.Fatal("trimLastRunes over-trim must return empty")
	}
	if isSlavicSurnameEligible("шахин", "") {
		t.Fatal("шахин without culture must not be Slavic-eligible")
	}
	if !isSlavicSurnameEligible("петров", "") {
		t.Fatal("петров without culture must be Slavic-eligible")
	}
	if got, ok := lookupCity("Москва", 99); !ok || got != "Москва" {
		t.Fatalf("lookupCity invalid case = (%q, %v)", got, ok)
	}
	if got, ok := lookupRole("Врач", 99, GenderMasc); !ok || got != "Врач" {
		t.Fatalf("lookupRole invalid case = (%q, %v)", got, ok)
	}
	if p, ok := lookupCountry("", "iso3:CYP"); !ok || p.cases[CaseNom] != "Кипр" {
		t.Fatalf("lookupCountry iso3:CYP = (%+v, %v)", p, ok)
	}
}

func TestV450EngineInflectAgreePrepAndGuessGender(t *testing.T) {
	e := New()

	// AgreePrep edge cases: empty, unknown preposition, forced:na + ш/с/щ cluster, о/об.
	if got := e.AgreePrep("в", "   ", "", ""); got != "в" {
		t.Fatalf("AgreePrep empty inflected = %q, want в", got)
	}
	if got := e.AgreePrep("к", "дому", "", ""); got != "к дому" {
		t.Fatalf("AgreePrep default prep = %q, want 'к дому'", got)
	}
	if got := e.AgreePrep("из", "Шри-Ланки", "forced:na", "Шри-Ланка"); got != "со Шри-Ланки" {
		t.Fatalf("AgreePrep forced:na cluster = %q, want 'со Шри-Ланки'", got)
	}
	if got := e.AgreePrep("о", "Анне", "", "Анна"); got != "об Анне" {
		t.Fatalf("AgreePrep о+vowel = %q, want 'об Анне'", got)
	}

	// GuessEntityGender coverage: empty, person with unisex first + fem surname, generic fem/neut/masc.
	if got := e.GuessEntityGender("   ", ClassGeneric, ""); got != GenderUnknown {
		t.Fatalf("GuessEntityGender empty = %d, want GenderUnknown", got)
	}
	if got := e.GuessEntityGender("Женя Иванова", ClassPersonFull, ""); got != GenderFem {
		t.Fatalf("GuessEntityGender unisex + fem surname = %d, want GenderFem", got)
	}
	if got := e.GuessEntityGender("Окно", ClassGeneric, ""); got != GenderNeut {
		t.Fatalf("GuessEntityGender Окно = %d, want GenderNeut", got)
	}
	if got := e.GuessEntityGender("Книга", ClassGeneric, ""); got != GenderFem {
		t.Fatalf("GuessEntityGender Книга = %d, want GenderFem", got)
	}

	// Inflect with unknown gender inferred as GenderUnknown -> falls back to GenderMasc for numeric/symbol-like or consonant.
	if got := e.Inflect("Дом", CaseGen, GenderUnknown, ClassGeneric, "", "", false); got != "Дома" {
		t.Fatalf("Inflect Дом Gen = %q, want Дома", got)
	}
	// Inflect algorithmic guards directly.
	if got := inflectAlgorithmic("Иван", CaseNom, GenderMasc, ClassPersonFirst, "", true); got != "Иван" {
		t.Fatalf("inflectAlgorithmic CaseNom = %q", got)
	}
	if got := inflectSingleToken("", CaseGen, GenderMasc, ClassGeneric, "", false); got != "" {
		t.Fatalf("inflectSingleToken empty = %q", got)
	}
	if got := inflectSingleToken("я", CaseGen, GenderFem, ClassGeneric, "", false); got != "я" {
		t.Fatalf("inflectSingleToken 1-rune = %q", got)
	}
	// Uninflected vowel-final generic fallback (hits return tok after all rules return false if not caught by isIndeclinable).
	if got := inflectSingleToken("Самоа", CaseGen, GenderNeut, ClassCity, "", false); got != "Самоа" {
		t.Fatalf("Самоа city indeclinable = %q", got)
	}
	if got := inflectSingleToken("Дюма", CaseGen, GenderMasc, ClassPersonLast, "french", true); got != "Дюма" {
		t.Fatalf("French surname indeclinable = %q", got)
	}
}

func TestV450MultiWordAndHyphenatedTokens(t *testing.T) {
	// 4-token person with Slavic patronymic preserves extra middle token.
	got := inflectAlgorithmic("Иван Петрович фон Иванов", CaseDat, GenderMasc, ClassPersonFull, "east_slavic", true)
	if got != "Ивану Петровичу фон Иванову" {
		t.Fatalf("4-token patronymic Dat = %q", got)
	}
	// 3-token non-patronymic person inflects first and last.
	got = inflectAlgorithmic("Жан Люк Пикар", CaseGen, GenderMasc, ClassPersonFull, "", true)
	if got != "Жана Люк Пикара" {
		t.Fatalf("3-token western person Gen = %q", got)
	}
	// Synthetic city "Центр 3" and hub suffix "Порт".
	if got := inflectAlgorithmic("Гана Центр 3", CasePre, GenderMasc, ClassCity, "", false); got != "Гана Центре 3" {
		t.Fatalf("synthetic Центр 3 Pre = %q", got)
	}
	if got := inflectAlgorithmic("Гана Порт", CasePre, GenderMasc, ClassCity, "", false); got != "Гана Порте" {
		t.Fatalf("synthetic Порт Pre = %q", got)
	}
	// Adjective + 3-word phrase preserves 3rd word.
	if got := inflectAlgorithmic("Великий Новгород Один", CasePre, GenderMasc, ClassCity, "", false); got != "Великом Новгороде Один" {
		t.Fatalf("3-word adj phrase Pre = %q", got)
	}
	// Hyphenated 3-part with particle in middle (parts[0] NOT in invariantHyphenLeft).
	if got := inflectSingleToken("Эш-сюр-Альзетт", CasePre, GenderMasc, ClassCity, "", false); got != "Эш-сюр-Альзетте" {
		t.Fatalf("Эш-сюр-Альзетт Pre = %q", got)
	}
	// Hyphenated 2-part with Latin left.
	if got := inflectSingleToken("IT-директор", CaseIns, GenderMasc, ClassRole, "", true); got != "IT-директором" {
		t.Fatalf("IT-директор Ins = %q", got)
	}
	// Hyphenated with empty segment skips hyphen split and falls through to normal declension.
	if got := inflectSingleToken("Иван-", CaseGen, GenderMasc, ClassGeneric, "", false); got != "Иван-а" {
		t.Fatalf("trailing hyphen = %q, want Иван-а", got)
	}
}

func TestV450AdjectivalFirstSecondThirdDeclensions(t *testing.T) {
	// Plural adjectives: soft (-ие) and hard (-ые), animate and inanimate across all cases.
	pluralCases := []struct {
		word string
		cs   uint8
		anim bool
		want string
	}{
		{"синие", CaseGen, false, "синих"},
		{"красные", CaseGen, false, "красных"},
		{"синие", CaseDat, false, "синим"},
		{"красные", CaseDat, false, "красным"},
		{"синие", CaseAcc, true, "синих"},
		{"красные", CaseAcc, true, "красных"},
		{"красные", CaseAcc, false, "красные"},
		{"синие", CaseIns, false, "синими"},
		{"красные", CaseIns, false, "красными"},
		{"синие", CasePre, false, "синих"},
		{"красные", CasePre, false, "красных"},
	}
	for _, tc := range pluralCases {
		got, ok := inflectAdjectivalWord(tc.word, []rune(tc.word), tc.cs, GenderPlural, tc.anim)
		if !ok || got != tc.want {
			t.Errorf("plural adj (%q, case=%d, anim=%v) = (%q, %v), want %q", tc.word, tc.cs, tc.anim, got, ok, tc.want)
		}
	}
	if _, ok := inflectAdjectivalWord("дома", []rune("дома"), CaseGen, GenderPlural, false); ok {
		t.Fatal("non-adjectival plural must return false")
	}

	// Feminine soft (-яя) and sibilant (-шая) adjectives.
	if got, ok := inflectAdjectivalWord("синяя", []rune("синяя"), CaseAcc, GenderFem, false); !ok || got != "синюю" {
		t.Fatalf("синяя Acc = (%q, %v)", got, ok)
	}
	if got, ok := inflectAdjectivalWord("старшая", []rune("старшая"), CaseGen, GenderFem, true); !ok || got != "старшей" {
		t.Fatalf("старшая Gen = (%q, %v)", got, ok)
	}

	// Masculine soft (-ний) adjective across Gen, Dat, Acc (anim/inanim), Ins, Pre, plus Дубай guard.
	mascAdj := []struct {
		word string
		cs   uint8
		anim bool
		want string
	}{
		{"средний", CaseGen, true, "среднего"},
		{"средний", CaseDat, true, "среднему"},
		{"средний", CaseAcc, true, "среднего"},
		{"средний", CaseAcc, false, "средний"},
		{"средний", CaseIns, true, "средним"},
		{"средний", CasePre, true, "среднем"},
	}
	for _, tc := range mascAdj {
		got, ok := inflectAdjectivalWord(tc.word, []rune(tc.word), tc.cs, GenderMasc, tc.anim)
		if !ok || got != tc.want {
			t.Errorf("masc soft adj (%q, case=%d, anim=%v) = (%q, %v), want %q", tc.word, tc.cs, tc.anim, got, ok, tc.want)
		}
	}
	if _, ok := inflectAdjectivalWord("дубай", []rune("дубай"), CaseGen, GenderMasc, false); ok {
		t.Fatal("дубай must not decline as adjective")
	}

	// Female Slavic surname -ина with non-Slavic culture skipped.
	if _, ok := inflectSlavicSurname("шахина", []rune("шахина"), CaseGen, GenderFem, "turkish"); ok {
		t.Fatal("turkish шахина must not use Slavic surname rule")
	}

	// Non-ич patronymic returns false.
	if _, ok := inflectPatronymic("иван", []rune("иван"), CaseGen, GenderMasc); ok {
		t.Fatal("non-ич masc patronymic must return false")
	}

	// First declension: -ия, -ья, -ея/-оя/-айя, -я across all 5 cases.
	firstCases := []struct {
		word string
		cs   uint8
		want string
	}{
		{"мария", CaseGen, "марии"},
		{"мария", CaseAcc, "марию"},
		{"мария", CaseIns, "марией"},
		{"дарья", CaseGen, "дарьи"},
		{"дарья", CaseDat, "дарье"},
		{"дарья", CaseAcc, "дарью"},
		{"дарья", CaseIns, "дарьей"},
		{"корея", CaseGen, "кореи"},
		{"корея", CaseDat, "корее"},
		{"корея", CaseAcc, "корею"},
		{"корея", CaseIns, "кореей"},
		{"земля", CaseGen, "земли"},
		{"земля", CaseDat, "земле"},
		{"земля", CaseAcc, "землю"},
		{"земля", CaseIns, "землей"},
		{"книга", CaseGen, "книги"},
		{"даша", CaseIns, "дашей"},
	}
	for _, tc := range firstCases {
		got, ok := inflectFirstDeclension(tc.word, []rune(tc.word), tc.cs)
		if !ok || got != tc.want {
			t.Errorf("1st decl (%q, case=%d) = (%q, %v), want %q", tc.word, tc.cs, got, ok, tc.want)
		}
	}
	if _, ok := inflectFirstDeclension("мария", []rune("мария"), CaseNom); ok {
		t.Fatal("1st decl CaseNom should return false")
	}

	// Second & third declension: -ий, -й, -ь (fem & masc), consonant + fleeting stems + stressed sibilants.
	secondCases := []struct {
		word   string
		cs     uint8
		gender uint8
		anim   bool
		want   string
	}{
		{"дмитрий", CaseAcc, GenderMasc, true, "дмитрия"},
		{"санаторий", CaseAcc, GenderMasc, false, "санаторий"},
		{"дубай", CaseAcc, GenderMasc, false, "дубай"},
		{"тверь", CaseAcc, GenderFem, false, "тверь"},
		{"тверь", CaseIns, GenderFem, false, "тверью"},
		{"игорь", CaseAcc, GenderMasc, true, "игоря"},
		{"рубль", CaseAcc, GenderMasc, false, "рубль"},
		{"посол", CaseGen, GenderMasc, true, "посла"},
		{"новичок", CaseGen, GenderMasc, true, "новичка"},
		{"отец", CaseIns, GenderMasc, true, "отцом"},
		{"владелец", CaseGen, GenderMasc, true, "владельца"},
		{"боец", CaseGen, GenderMasc, true, "бойца"},
		{"немец", CaseGen, GenderMasc, true, "немца"},
		{"врач", CaseIns, GenderMasc, true, "врачом"},
		{"товарищ", CaseIns, GenderMasc, true, "товарищем"},
	}
	for _, tc := range secondCases {
		got, ok := inflectSecondThirdDeclension(tc.word, []rune(tc.word), tc.cs, tc.gender, tc.anim)
		if !ok || got != tc.want {
			t.Errorf("2nd/3rd decl (%q, case=%d) = (%q, %v), want %q", tc.word, tc.cs, got, ok, tc.want)
		}
	}
	if _, ok := inflectSecondThirdDeclension("окно", []rune("окно"), CaseGen, GenderNeut, false); ok {
		t.Fatal("vowel-final word should return false in 2nd/3rd declension")
	}
}

func TestV450PatronymicAndRolePhraseBranches(t *testing.T) {
	patCases := []struct {
		father string
		female bool
		want   string
	}{
		{"Георгий", false, "Георгиевич"},
		{"Георгий", true, "Георгиевна"},
		{"Валерий", false, "Валерьевич"},
		{"Валерий", true, "Валерьевна"},
		{"Виталий", false, "Витальевич"},
		{"Арсений", false, "Арсеньевич"},
		{"Саша", false, "Сашевич"},
		{"Саша", true, "Сашевна"},
		{"Януш", false, "Янушевич"},
		{"Януш", true, "Янушевна"},
		{"John", false, ""},
		{"", false, ""},
	}
	for _, tc := range patCases {
		if got := PatronymicFromFather(tc.father, tc.female); got != tc.want {
			t.Errorf("PatronymicFromFather(%q, %v) = %q, want %q", tc.father, tc.female, got, tc.want)
		}
	}

	if inferRoleClauseGender(nil) != GenderMasc {
		t.Fatal("empty role clause gender must default to masc")
	}
	if looksInstrumentalNoun("дом") {
		t.Fatal("short noun must not look instrumental")
	}
	if !isAppositiveRoleNoun("хирург") || isAppositiveRoleNoun("клерк") {
		t.Fatal("isAppositiveRoleNoun mismatch")
	}
	if got := inflectRolePhrase("Инженер", CaseNom); got != "Инженер" {
		t.Fatalf("inflectRolePhrase CaseNom = %q", got)
	}
	if got := inflectRolePhrase("Инженер / Врач", CaseIns); got != "Инженером / Врачом" {
		t.Fatalf("inflectRolePhrase slash = %q", got)
	}
	if got := inflectRoleClause("Врач (R4)", CaseIns); got != "Врачом (R4)" {
		t.Fatalf("inflectRoleClause lookup+paren = %q", got)
	}
	if got := inflectRoleClause("   ", CaseIns); got != "   " {
		t.Fatalf("inflectRoleClause empty = %q", got)
	}
	if got := inflectRoleClause("Бренд- и медиа-менеджер", CaseIns); got != "Бренд- и медиа-менеджером" {
		t.Fatalf("inflectRoleClause suspended hyphen = %q", got)
	}
	if got := inflectRoleClause("Инженер QA", CaseIns); got != "Инженером QA" {
		t.Fatalf("inflectRoleClause latin freeze = %q", got)
	}
	if got := inflectRoleClause("Врач-терапевт хирург", CaseIns); got != "Врачом-терапевтом хирургом" {
		t.Fatalf("inflectRoleClause appositive role = %q", got)
	}
	if got := inflectRoleClause("Заведующий кафедрой", CaseIns); got != "Заведующим кафедрой" {
		t.Fatalf("inflectRoleClause participle + instrumental = %q", got)
	}
}
