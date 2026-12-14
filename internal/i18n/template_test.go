package i18n_test

import (
	"slices"
	"strings"
	"testing"

	"birthseed/internal/i18n"
	"birthseed/internal/i18n/rumorph"
)

func TestExtendedTemplateDSLAndPlaceholders(t *testing.T) {
	t.Parallel()

	cat := i18n.NewCatalog()
	cat.Morph = rumorph.New()

	cat.Merge("en", map[string]i18n.Entry{
		"city.berlin": {Text: "Berlin"},
		"country.usa": {Text: "United States"},
		"move":        {Text: "Moved to {{.City}} ({{.Country}})."},
		"grad":        {Text: "{{g:He|She|They}} graduated at age {{.Age}} ({{.Months}} {{pl:Months:month|months}})."},
		"cap_ctrl":    {Text: "{{.Country}} tightened capital controls to {{.Rate}}%"},
		"school":      {Text: "{{.Child}} started school in {{.City}}."},
		"direct_case": {Text: "From {{.City:gen}} to {{.City:pre}} ({{.Months}} {{pl:Months:month|months}})"},
	})
	cat.Merge("ru", map[string]i18n.Entry{
		"city.berlin":    {Text: "Берлин"},
		"city.frankfurt": {Text: "Франкфурт"},
		"country.usa":    {Text: "США", Gender: "pl", Cases: map[string]string{"gen": "США", "dat": "США", "acc": "США", "ins": "США", "pre": "США"}},
		"country.cyprus": {Text: "Кипр", Gender: "masc", Prep: "на", Cases: map[string]string{"pre": "Кипре"}},
		"move":           {Text: "Переезд {{prep:в:.City:acc}} ({{.Country}})."},
		"grad":           {Text: "{{g:Выпускник|Выпускница|Выпускник(ца)}} — {{g:окончил|окончила|окончили}} вуз в {{.Age}} {{pl:Age:год|года|лет}} ({{.Months}} {{pl:Months:месяц|месяца|месяцев}})."},
		"cap_ctrl":       {Text: "{{.Country}} {{g:Country:усилил|усилила|усилило|усилили}} валютный контроль до {{.Rate}}%"},
		"school":         {Text: "{{.Child}} {{g:Child:поступил|поступила|поступили}} в школу {{prep:в:.City:pre}}."},
		"direct_case":    {Text: "Из {{.City:gen}} {{prep:в:.City:pre}} ({{.Months}} {{pl:Months:месяц|месяца|месяцев}})"},
	})

	// Placeholders extraction & parity: parameterless {{g:...}} is excluded; param-bound directives included.
	phEN := i18n.Placeholders(cat.Bundles["en"]["grad"].Text)
	phRU := i18n.Placeholders(cat.Bundles["ru"]["grad"].Text)
	if !slices.Equal(phEN, []string{"Age", "Months"}) || !slices.Equal(phEN, phRU) {
		t.Fatalf("placeholder mismatch EN=%v RU=%v", phEN, phRU)
	}
	if !slices.Equal(i18n.Placeholders("{{prep:в:.City:acc}} {{Country:pre}}"), []string{"City", "Country"}) {
		t.Fatalf("unexpected prep/case placeholders: %v", i18n.Placeholders("{{prep:в:.City:acc}} {{Country:pre}}"))
	}

	// RenderCtx: female graduation, nb graduation, preposition во Франкфурт, 4-gender Country agreement.
	outGradFem := cat.RenderCtx("ru", "grad", i18n.RenderContext{
		ActorGender: i18n.GenderFem,
		Params: map[string]i18n.Param{
			"Age":    {Text: "21", IntVal: 21, HasInt: true},
			"Months": {Text: "3", IntVal: 3, HasInt: true},
		},
	})
	if !strings.Contains(outGradFem, "окончила") || !strings.Contains(outGradFem, "21 год") || !strings.Contains(outGradFem, "3 месяца") {
		t.Fatalf("unexpected female RU grad render: %q", outGradFem)
	}
	outGradNB := cat.RenderCtx("ru", "grad", i18n.RenderContext{
		ActorGender: i18n.GenderPlural,
		Params: map[string]i18n.Param{
			"Age":    {Text: "25", HasInt: false},
			"Months": {Text: "5", HasInt: false},
		},
	})
	if !strings.Contains(outGradNB, "окончили") || !strings.Contains(outGradNB, "25 лет") || !strings.Contains(outGradNB, "5 месяцев") {
		t.Fatalf("unexpected NB RU grad render: %q", outGradNB)
	}
	outGradEN := cat.RenderCtx("en", "grad", i18n.RenderContext{
		ActorGender: i18n.GenderFem,
		Params: map[string]i18n.Param{
			"Age":    {Text: "21", IntVal: 21, HasInt: true},
			"Months": {Text: "1", IntVal: 1, HasInt: true},
		},
	})
	if !strings.Contains(outGradEN, "She graduated") || !strings.Contains(outGradEN, "1 month") {
		t.Fatalf("unexpected EN grad render: %q", outGradEN)
	}
	if got := cat.RenderCtx("en", "direct_case", i18n.RenderContext{
		Params: map[string]i18n.Param{
			"City":   {Text: "Berlin", Class: i18n.ClassCity},
			"Months": {Text: "2", IntVal: 2, HasInt: true},
		},
	}); got != "From Berlin to Berlin (2 months)" {
		t.Fatalf("unexpected EN pass-through: %q", got)
	}

	outMove := cat.RenderCtx("ru", "move", i18n.RenderContext{
		Params: map[string]i18n.Param{
			"City":    {Text: "Франкфурт", Class: i18n.ClassCity, LexemeKey: "city.frankfurt"},
			"Country": {Text: "Германия", Class: i18n.ClassCountry, Gender: i18n.GenderFem},
		},
	})
	if outMove != "Переезд во Франкфурт (Германия)." {
		t.Fatalf("unexpected move render: %q", outMove)
	}

	// Parameter-bound gender guessing fallback (Child with GenderUnknown -> guessed Fem vs Masc).
	schoolGirl := cat.RenderCtx("ru", "school", i18n.RenderContext{
		Params: map[string]i18n.Param{
			"Child": {Text: "Алина Соколова", Class: i18n.ClassPersonFull},
			"City":  {Text: "Берлин", Class: i18n.ClassCity},
		},
	})
	if schoolGirl != "Алина Соколова поступила в школу в Берлине." {
		t.Fatalf("unexpected school girl render: %q", schoolGirl)
	}

	for _, tc := range []struct {
		name string
		g    i18n.Gender
		want string
	}{
		{"Сингапур", i18n.GenderMasc, "Сингапур усилил"},
		{"Германия", i18n.GenderFem, "Германия усилила"},
		{"Марокко", i18n.GenderNeut, "Марокко усилило"},
		{"США", i18n.GenderPlural, "США усилили"},
	} {
		got := cat.RenderCtx("ru", "cap_ctrl", i18n.RenderContext{
			Params: map[string]i18n.Param{
				"Country": {Text: tc.name, Class: i18n.ClassCountry, Gender: tc.g},
				"Rate":    {Text: "15"},
			},
		})
		if !strings.HasPrefix(got, tc.want) {
			t.Fatalf("cap_ctrl(%s) = %q, want prefix %q", tc.name, got, tc.want)
		}
	}

	// Custom YAML Prep & Cases override + UPPERCASE preservation + GuessGender via YAML entry.
	if got := cat.AgreePreposition("ru", "в", "Кипре", "country.cyprus", "Кипр"); got != "на Кипре" {
		t.Fatalf("expected 'на Кипре', got %q", got)
	}
	if got := cat.AgreePreposition("ru", "из", "Кипра", "country.cyprus", "Кипр"); got != "с Кипра" {
		t.Fatalf("expected 'с Кипра', got %q", got)
	}
	if got := cat.InflectText("ru", "КИПР", i18n.CasePre, i18n.GenderUnknown, i18n.ClassCountry, "country.cyprus", "", false); got != "КИПРЕ" {
		t.Fatalf("expected UPPERCASE YAML override КИПРЕ, got %q", got)
	}
	if cat.GuessGender("ru", "США", i18n.ClassCountry, "country.usa") != i18n.GenderPlural {
		t.Fatal("expected YAML GenderPlural for country.usa")
	}
	if cat.GuessGender("en", "Berlin", i18n.ClassCity, "city.berlin") != i18n.GenderUnknown {
		t.Fatal("expected GenderUnknown for non-ru GuessGender")
	}

	// AgreePreposition for EN & empty input.
	if got := cat.AgreePreposition("en", "in", "Berlin", "", "Berlin"); got != "in Berlin" {
		t.Fatalf("unexpected EN prep: %q", got)
	}
	if got := cat.AgreePreposition("ru", "в", "", "", ""); got != "в" {
		t.Fatalf("unexpected empty prep: %q", got)
	}

	// FormatAgeRU & PluralizeRU checks.
	if i18n.FormatAgeRU(-5, false) != "лет" || i18n.FormatAgeRU(21, false) != "год" ||
		i18n.FormatAgeRU(22, false) != "года" || i18n.FormatAgeRU(21, true) != "года" ||
		i18n.FormatAgeRU(22, true) != "лет" || i18n.FormatAgeRU(85, true) != "лет" {
		t.Fatal("FormatAgeRU failed")
	}

	// ParseCase / CaseTag across ALL cases + ParseGender across ALL inputs.
	for _, tc := range []struct {
		tag string
		c   i18n.Case
		out string
	}{
		{"nom", i18n.CaseNom, "nom"},
		{"gen", i18n.CaseGen, "gen"},
		{"dat", i18n.CaseDat, "dat"},
		{"acc", i18n.CaseAcc, "acc"},
		{"ins", i18n.CaseIns, "ins"},
		{"pre", i18n.CasePre, "pre"},
		{"loc", i18n.CasePre, "pre"},
	} {
		parsed, ok := i18n.ParseCase(tc.tag)
		if !ok || parsed != tc.c || i18n.CaseTag(parsed) != tc.out {
			t.Fatalf("ParseCase/CaseTag(%q) = (%v,%v,%q)", tc.tag, parsed, ok, i18n.CaseTag(parsed))
		}
	}
	if _, ok := i18n.ParseCase("bad"); ok {
		t.Fatal("expected invalid case")
	}
	if i18n.ParseGender("masc") != i18n.GenderMasc || i18n.ParseGender("fem") != i18n.GenderFem ||
		i18n.ParseGender("neut") != i18n.GenderNeut || i18n.ParseGender("non_binary") != i18n.GenderPlural ||
		i18n.ParseGender("other") != i18n.GenderUnknown {
		t.Fatal("ParseGender mismatch")
	}

	// Missing parameter / invalid token fallback preserves markers cleanly.
	cat.Merge("ru", map[string]i18n.Entry{
		"missing_p": {Text: "{{.City}} {{prep:в:.City:pre}} {{g:City:а|б|в}} {{pl:Age:г|г|л}} {{invalid_dir:foo:bar:baz:qux}}"},
	})
	missingOut := cat.RenderCtx("ru", "missing_p", i18n.RenderContext{})
	if !i18n.HasUnresolvedMarkers(missingOut) {
		t.Fatalf("expected unresolved markers when params omitted: %q", missingOut)
	}

	// ValidateTemplate checks.
	if errs := i18n.ValidateTemplate("ru", "{{prep:в:.City:acc}} {{g:а|б|в}} {{g:Country:а|б|в|г}} {{pl:Age:год|года|лет}}"); len(errs) != 0 {
		t.Fatalf("unexpected validation errors on valid template: %v", errs)
	}
	for _, bad := range []string{"{{}}", "{{unclosed", "stray}}", "{{.1bad}}", "{{.City:badcase}}", "{{prep:до:.City:acc}}", "{{prep:в:.1x:acc}}", "{{prep:в:.City:bad}}", "{{prep:в}}", "{{g:noop}}", "{{g:а|б}}", "{{g:P:а|б}}", "{{pl:Age}}", "{{pl:1x:а|б|в}}", "{{pl:Age:one}}"} {
		if errs := i18n.ValidateTemplate("ru", bad); len(errs) == 0 {
			t.Fatalf("expected validation error for invalid template %q", bad)
		}
	}
	if errs := i18n.ValidateTemplate("en", "{{pl:Count:a}}"); len(errs) == 0 {
		t.Fatal("expected EN plural < 2 error")
	}
}
