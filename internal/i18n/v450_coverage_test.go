package i18n

import (
	"slices"
	"strings"
	"testing"
)

type stubMorph struct {
	inflectFn func(text string, caseCode, genderCode, classCode uint8, lexemeKey, culture string, animate bool) string
	agreeFn   func(prep, inflected, lexemeKey, nomText string) string
	genderFn  func(text string, classCode uint8, lexemeKey string) uint8
}

func (s stubMorph) Inflect(text string, caseCode, genderCode, classCode uint8, lexemeKey, culture string, animate bool) string {
	if s.inflectFn != nil {
		return s.inflectFn(text, caseCode, genderCode, classCode, lexemeKey, culture, animate)
	}
	return text + ":inf"
}

func (s stubMorph) AgreePrep(prep, inflected, lexemeKey, nomText string) string {
	if s.agreeFn != nil {
		return s.agreeFn(prep, inflected, lexemeKey, nomText)
	}
	return prep + " " + inflected
}

func (s stubMorph) GuessEntityGender(text string, classCode uint8, lexemeKey string) uint8 {
	if s.genderFn != nil {
		return s.genderFn(text, classCode, lexemeKey)
	}
	return uint8(GenderUnknown)
}

func (s stubMorph) GuessFirstNameGender(_ string) uint8 {
	return uint8(GenderUnknown)
}

func TestV450PlaceholdersAndCatalogClone(t *testing.T) {
	if got := Placeholders("plain text without directives"); got != nil {
		t.Fatalf("Placeholders on plain text = %v, want nil", got)
	}
	got := Placeholders("{{.B}} {{prep:в:.A:pre}} {{.B}} {{.Unclosed")
	want := []string{"A", "B"}
	if !slices.Equal(got, want) {
		t.Fatalf("Placeholders = %v, want %v", got, want)
	}

	var nilCat *Catalog
	if nilCat.Clone() != nil {
		t.Fatal("nil Catalog.Clone() must return nil")
	}

	orig := NewCatalog()
	orig.Fallback = "en"
	orig.Morph = stubMorph{}
	orig.Merge("en", map[string]Entry{"k1": {Text: "hello"}})
	orig.Merge("ru", map[string]Entry{"k1": {Text: "привет"}})

	cloned := orig.Clone()
	if cloned == orig || cloned.Fallback != "en" || cloned.Morph == nil {
		t.Fatalf("Clone metadata mismatch: %+v", cloned)
	}
	cloned.Merge("en", map[string]Entry{"k1": {Text: "changed"}, "k2": {Text: "new"}})
	if orig.Bundles["en"]["k1"].Text != "hello" {
		t.Fatalf("mutating clone affected original: %q", orig.Bundles["en"]["k1"].Text)
	}
	if _, exists := orig.Bundles["en"]["k2"]; exists {
		t.Fatal("adding key to clone leaked into original")
	}
}

func TestV450TemplateValidationAndIdentRules(t *testing.T) {
	if isValidIdent("") {
		t.Fatal("empty ident must be invalid")
	}
	if isValidIdent("9abc") {
		t.Fatal("leading-digit ident must be invalid")
	}
	if isValidIdent("bad-ident") {
		t.Fatal("hyphenated ident must be invalid")
	}
	if !isValidIdent("Good_Ident1") {
		t.Fatal("Good_Ident1 must be valid")
	}

	errs := ValidateTemplate("ru", "{{pl:.N:один|два}}")
	if len(errs) != 1 || !strings.Contains(errs[0], "requires >= 3 forms") {
		t.Fatalf("ru 2-form plural validation = %v", errs)
	}
	if errs := ValidateTemplate("en", "{{pl:.N:one|many}}"); len(errs) != 0 {
		t.Fatalf("en 2-form plural should be valid, got %v", errs)
	}
	errs = ValidateTemplate("en", "bad }} tail {{.Unclosed")
	if len(errs) != 2 {
		t.Fatalf("expected 2 delimiter errors, got %v", errs)
	}
}

func TestV450InflectTextAgreePrepGuessGenderAndRenderCtx(t *testing.T) {
	cat := NewCatalog()
	cat.Merge("ru", map[string]Entry{
		"lex.city": {
			Text:   "Москва",
			Gender: "f",
			Prep:   "в",
			Cases:  map[string]string{"pre": "Москве"},
		},
		"lex.island": {
			Text:   "Кипр",
			Gender: "m",
			Prep:   "на",
		},
		"tpl.prep":       {Text: "{{prep:в:.Place:pre}}"},
		"tpl.gender_p":   {Text: "{{g:.Target:он|она|оно|они}}"},
		"tpl.plural_txt": {Text: "{{pl:.N:год|года|лет}}"},
		"tpl.bad_dir":    {Text: "{{bad:dir}} and {{.Unclosed"},
		"tpl.pl_missing": {Forms: map[PluralCategory]string{PluralOne: "one only"}},
		"tpl.pl_count":   {Forms: map[PluralCategory]string{PluralOne: "{{.Count}} item", PluralOther: "{{.Count}} items"}},
	})
	cat.Merge("en", map[string]Entry{
		"tpl.prep":       {Text: "{{prep:в:.Place:pre}}"},
		"tpl.pl_missing": {Forms: map[PluralCategory]string{PluralOne: "one only"}},
		"tpl.pl_count":   {Forms: map[PluralCategory]string{PluralOne: "{{.Count}} item", PluralOther: "{{.Count}} items"}},
	})

	// InflectText: empty or non-ru returns verbatim; Morph==nil returns text verbatim.
	if got := cat.InflectText("ru", "", CaseGen, GenderUnknown, ClassGeneric, "", "", false); got != "" {
		t.Fatalf("empty InflectText = %q", got)
	}
	if got := cat.InflectText("en", "Moscow", CaseGen, GenderUnknown, ClassGeneric, "lex.city", "", false); got != "Moscow" {
		t.Fatalf("en InflectText = %q", got)
	}
	if got := cat.InflectText("ru", "МОСКВА", CaseNom, GenderUnknown, ClassCity, "lex.city", "", false); got != "МОСКВА" {
		t.Fatalf("CaseNom uppercase InflectText = %q, want МОСКВА", got)
	}
	if got := cat.InflectText("ru", "МОСКВА", CasePre, GenderUnknown, ClassCity, "lex.city", "", false); got != "МОСКВЕ" {
		t.Fatalf("CasePre uppercase override = %q, want МОСКВЕ", got)
	}
	// Morph == nil fallback for non-overridden case.
	if got := cat.InflectText("ru", "Кипр", CaseGen, GenderUnknown, ClassCountry, "lex.island", "", false); got != "Кипр" {
		t.Fatalf("Morph==nil InflectText = %q, want Кипр", got)
	}
	// AgreePreposition with Morph==nil.
	if got := cat.AgreePreposition("ru", "из", "Кипра", "lex.island", "Кипр"); got != "из Кипра" {
		t.Fatalf("Morph==nil AgreePreposition = %q, want %q", got, "из Кипра")
	}
	// GuessGender with Morph==nil.
	if got := cat.GuessGender("en", "Москва", ClassCity, "lex.city"); got != GenderUnknown {
		t.Fatalf("en GuessGender = %v, want GenderUnknown", got)
	}
	if got := cat.GuessGender("ru", "Неизвестное", ClassGeneric, ""); got != GenderUnknown {
		t.Fatalf("Morph==nil GuessGender = %v, want GenderUnknown", got)
	}

	// Attach mock MorphEngine and verify delegation & gender propagation.
	var seenGender uint8
	cat.Morph = stubMorph{
		inflectFn: func(text string, caseCode, genderCode, _ uint8, _, _ string, _ bool) string {
			seenGender = genderCode
			return text + "_" + CaseTag(Case(caseCode))
		},
		agreeFn: func(prep, inflected, lexemeKey, _ string) string {
			if lexemeKey == "forced:na" {
				return "с " + inflected
			}
			return prep + " " + inflected
		},
		genderFn: func(text string, _ uint8, _ string) uint8 {
			if text == "Окно" {
				return uint8(GenderNeut)
			}
			return uint8(GenderUnknown)
		},
	}

	if got := cat.InflectText("ru", "Москва", CaseGen, GenderUnknown, ClassCity, "lex.city", "", false); got != "Москва_gen" || seenGender != uint8(GenderFem) {
		t.Fatalf("Morph InflectText = %q (gender=%d), want Москва_gen (gender=%d)", got, seenGender, GenderFem)
	}
	if got := cat.AgreePreposition("ru", "из", "Кипра", "lex.island", "Кипр"); got != "с Кипра" {
		t.Fatalf("AgreePreposition forced:na = %q, want %q", got, "с Кипра")
	}
	if got := cat.GuessGender("ru", "Окно", ClassGeneric, ""); got != GenderNeut {
		t.Fatalf("GuessGender via Morph = %v, want GenderNeut", got)
	}

	// RenderCtx edge cases.
	if got := cat.RenderCtx("en", "tpl.pl_count", RenderContext{
		Params: map[string]Param{"Count": {Text: "2", IntVal: 2, HasInt: true}},
	}); got != "2 items" {
		t.Fatalf("RenderCtx auto-plural from Count = %q, want '2 items'", got)
	}
	if got := cat.RenderCtx("en", "tpl.pl_missing", RenderContext{
		Params: map[string]Param{"Count": {Text: "5", IntVal: 5, HasInt: true}},
	}); got != "[missing-plural:tpl.pl_missing:other]" {
		t.Fatalf("RenderCtx missing plural = %q", got)
	}
	if got := cat.RenderCtx("ru", "tpl.bad_dir", RenderContext{}); got != "{{bad:dir}} and {{.Unclosed" {
		t.Fatalf("RenderCtx bad/unclosed directive = %q", got)
	}
	if got := cat.RenderCtx("en", "tpl.prep", RenderContext{
		Params: map[string]Param{"Place": {Text: "London"}},
	}); got != "в London" {
		t.Fatalf("RenderCtx non-ru dirPrep = %q, want 'в London'", got)
	}
	if got := cat.RenderCtx("ru", "tpl.prep", RenderContext{}); got != "{{prep:в:.Place:pre}}" {
		t.Fatalf("RenderCtx missing prep param = %q", got)
	}
	if got := cat.RenderCtx("ru", "tpl.gender_p", RenderContext{}); got != "{{g:.Target:он|она|оно|они}}" {
		t.Fatalf("RenderCtx missing gender param = %q", got)
	}
	if got := cat.RenderCtx("ru", "tpl.gender_p", RenderContext{
		Params: map[string]Param{"Target": {Text: "Окно"}},
	}); got != "оно" {
		t.Fatalf("RenderCtx inferred neut gender = %q, want оно", got)
	}
	if got := cat.RenderCtx("ru", "tpl.plural_txt", RenderContext{}); got != "{{pl:.N:год|года|лет}}" {
		t.Fatalf("RenderCtx missing plural param = %q", got)
	}
	if got := cat.RenderCtx("ru", "tpl.plural_txt", RenderContext{
		Params: map[string]Param{"N": {Text: "3"}},
	}); got != "года" {
		t.Fatalf("RenderCtx string-parsed plural = %q, want года", got)
	}
	if got := cat.evalDirective("ru", "{{x}}", "x", RenderContext{}); got != "{{x}}" {
		t.Fatalf("evalDirective missing param = %q", got)
	}
}

func TestV450SelectGenderPluralMatchCaseAndGroupedInts(t *testing.T) {
	if got := selectGenderForm(nil, GenderMasc); got != "" {
		t.Fatalf("selectGenderForm(nil) = %q, want empty", got)
	}
	f4 := []string{"m", "f", "n", "p"}
	if selectGenderForm(f4, GenderFem) != "f" || selectGenderForm(f4, GenderNeut) != "n" || selectGenderForm(f4, GenderPlural) != "p" || selectGenderForm(f4, Gender(99)) != "m" {
		t.Fatal("selectGenderForm 4-form dispatch mismatch")
	}
	f3 := []string{"m", "f", "p"}
	if selectGenderForm(f3, GenderFem) != "f" || selectGenderForm(f3, GenderPlural) != "p" || selectGenderForm(f3, Gender(99)) != "m" {
		t.Fatal("selectGenderForm 3-form dispatch mismatch")
	}
	if got := selectGenderForm([]string{"only"}, GenderFem); got != "only" {
		t.Fatalf("selectGenderForm 1-form fem fallback = %q", got)
	}

	if got := selectPluralForm("ru", nil, PluralOne); got != "" {
		t.Fatalf("selectPluralForm(nil) = %q", got)
	}
	if got := selectPluralForm("en", []string{"one"}, PluralOther); got != "one" {
		t.Fatalf("selectPluralForm en 1-form other = %q", got)
	}
	if got := selectPluralForm("ru", []string{"one", "few", "many", "other"}, PluralOther); got != "other" {
		t.Fatalf("selectPluralForm ru 4-form other = %q", got)
	}
	if got := selectPluralForm("ru", []string{"one", "few", "many"}, PluralOther); got != "many" {
		t.Fatalf("selectPluralForm ru 3-form other = %q", got)
	}
	if got := selectPluralForm("ru", []string{"one", "few"}, PluralMany); got != "few" {
		t.Fatalf("selectPluralForm ru 2-form many fallback = %q", got)
	}

	if got := matchOuterCase("", "abc"); got != "abc" {
		t.Fatalf("matchOuterCase empty = %q", got)
	}
	if got := matchOuterCase("123", "abc"); got != "abc" {
		t.Fatalf("matchOuterCase digits = %q", got)
	}
	if got := matchOuterCase("HELLO", "привет"); got != "ПРИВЕТ" {
		t.Fatalf("matchOuterCase upper = %q, want ПРИВЕТ", got)
	}
	if got := matchOuterCase("Hello", "привет"); got != "привет" {
		t.Fatalf("matchOuterCase mixed = %q, want привет", got)
	}

	if got := formatIntGrouped(-42, false); got != "-42" {
		t.Fatalf("formatIntGrouped(-42) = %q", got)
	}
	if got := formatIntGrouped(-1234567, true); got != "-1 234 567" {
		t.Fatalf("formatIntGrouped(-1234567, true) = %q", got)
	}
	if got := formatIntGrouped(100000, false); got != "100,000" {
		t.Fatalf("formatIntGrouped(100000, false) = %q", got)
	}
}
