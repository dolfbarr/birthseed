package packs_test

import (
	"fmt"
	"strings"
	"testing"

	"birthseed/internal/i18n"
	"birthseed/packs"
)

func TestRussianMorphologyFullCatalogMatrix(t *testing.T) {
	t.Parallel()

	b, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	if b.Catalog == nil || b.Catalog.Morph == nil {
		t.Fatal("expected loaded Catalog with initialized Morph engine")
	}

	actorGenders := []i18n.Gender{
		i18n.GenderMasc,
		i18n.GenderFem,
		i18n.GenderPlural,
	}
	people := []struct {
		text   string
		gender i18n.Gender
	}{
		{"Алексей Соколов", i18n.GenderMasc},
		{"Анна Соколова", i18n.GenderFem},
		{"Марко Росси", i18n.GenderMasc},
		{"Ханна Вебер", i18n.GenderFem},
	}
	cities := []string{"Берлин", "Москва", "Франкфурт", "Токио", "Пермь", "Сочи"}
	countries := []struct {
		text   string
		gender i18n.Gender
		lexKey string
	}{
		{"Россия", i18n.GenderFem, "iso3:RUS"},
		{"Казахстан", i18n.GenderMasc, "iso3:KAZ"},
		{"Кипр", i18n.GenderMasc, "iso3:CYP"},
		{"США", i18n.GenderPlural, "iso3:USA"},
		{"Перу", i18n.GenderNeut, "iso3:PER"},
		{"Нидерланды", i18n.GenderPlural, "iso3:NLD"},
	}
	roles := []string{
		"Старший инженер-программист",
		"Младший аналитик",
	}
	counts := []int64{0, 1, 2, 4, 5, 11, 14, 21, 22, 25, 61, 62, 65}

	keys := b.Catalog.Keys("ru")
	if len(keys) == 0 {
		t.Fatal("expected non-empty ru locale catalog")
	}

	buildParam := func(ph string, pIdx, cIdx, ctIdx, rIdx int, n int64) i18n.Param {
		switch ph {
		case "Target", "Child", "Name", "Heir", "Partner", "Parent", "Person", "Friend", "Rival", "Candidate":
			p := people[pIdx%len(people)]
			return i18n.Param{
				Text:    p.text,
				Gender:  p.gender,
				Class:   i18n.ClassPersonFull,
				Animate: true,
			}
		case "City", "FromCity", "ToCity", "BirthCity":
			return i18n.Param{
				Text:  cities[cIdx%len(cities)],
				Class: i18n.ClassCity,
			}
		case "Country", "FromCountry", "ToCountry":
			ct := countries[ctIdx%len(countries)]
			return i18n.Param{
				Text:      ct.text,
				Gender:    ct.gender,
				Class:     i18n.ClassCountry,
				LexemeKey: ct.lexKey,
			}
		case "Role", "Title", "ICRole", "MgmtRole", "Job", "Position", "Occupation":
			return i18n.Param{
				Text:  roles[rIdx%len(roles)],
				Class: i18n.ClassRole,
			}
		case "Business", "Firm", "Company", "Org", "Employer", "Syndicate", "Market":
			return i18n.Param{
				Text:  "НордЛинк",
				Class: i18n.ClassOrg,
			}
		case "Age", "Months", "Years", "Peers", "Streak", "Count", "count",
			"Days", "UnlockAge", "Num", "PleaMonths", "TrialMonths", "Odds", "Pct",
			"PayPct", "Rate", "Qty", "Rank", "Tier", "W", "H":
			return i18n.Param{
				Text:   fmt.Sprintf("%d", n),
				IntVal: n,
				HasInt: true,
			}
		default:
			return i18n.Param{Text: "Значение"}
		}
	}

	renderedCount := 0
	for _, key := range keys {
		entry, _, ok := b.Catalog.Lookup("ru", key)
		if !ok {
			continue
		}
		phSet := make(map[string]bool)
		for _, p := range i18n.Placeholders(entry.Text) {
			phSet[p] = true
		}
		for _, f := range entry.Forms {
			for _, p := range i18n.Placeholders(f) {
				phSet[p] = true
			}
		}
		// Render across representative fixture combinations covering all counts, genders, countries, and cities.
		for i, n := range counts {
			ag := actorGenders[i%len(actorGenders)]
			pIdx := i
			cIdx := i
			ctIdx := i
			rIdx := i
			params := make(map[string]i18n.Param, len(phSet))
			for ph := range phSet {
				params[ph] = buildParam(ph, pIdx, cIdx, ctIdx, rIdx, n)
			}
			nCopy := n
			out := b.Catalog.RenderCtx("ru", key, i18n.RenderContext{
				ActorGender: ag,
				Params:      params,
				PluralN:     &nCopy,
			})
			if out == "" {
				t.Fatalf("empty output for key=%q iter=%d", key, i)
			}
			if i18n.HasUnresolvedMarkers(out) {
				t.Fatalf("unresolved marker in key=%q iter=%d: %q", key, i, out)
			}
			if !strings.Contains(entry.Text, "  ") && strings.Contains(out, "  ") {
				t.Fatalf("double space introduced by interpolation in key=%q iter=%d: %q", key, i, out)
			}
			renderedCount++
		}
	}
	if renderedCount < len(keys)*len(counts) {
		t.Fatalf("unexpected render count %d", renderedCount)
	}

	// Targeted golden assertions on migrated high-impact RU templates.
	relocFrankfurt := b.Catalog.RenderCtx("ru", "modern.chron.relocated", i18n.RenderContext{
		ActorGender: i18n.GenderMasc,
		Params: map[string]i18n.Param{
			"City":    {Text: "Франкфурт", Class: i18n.ClassCity},
			"Country": {Text: "Германия", Class: i18n.ClassCountry, LexemeKey: "iso3:DEU"},
		},
	})
	if !strings.Contains(relocFrankfurt, "Переехал во Франкфурт") {
		t.Fatalf("relocated Frankfurt mismatch: %q", relocFrankfurt)
	}

	relocCyprus := b.Catalog.RenderCtx("ru", "modern.chron.relocated", i18n.RenderContext{
		ActorGender: i18n.GenderFem,
		Params: map[string]i18n.Param{
			"City":    {Text: "Кипр", Class: i18n.ClassCountry, LexemeKey: "iso3:CYP"},
			"Country": {Text: "Кипр", Class: i18n.ClassCountry, LexemeKey: "iso3:CYP"},
		},
	})
	if !strings.Contains(relocCyprus, "Переехала на Кипр") {
		t.Fatalf("relocated Cyprus mismatch: %q", relocCyprus)
	}

	death82 := b.Catalog.RenderCtx("ru", "modern.chron.death", i18n.RenderContext{
		Params: map[string]i18n.Param{"Age": {Text: "82", IntVal: 82, HasInt: true}},
	})
	if death82 != "Жизненный путь завершился в возрасте 82 лет." {
		t.Fatalf("death 82 mismatch: %q", death82)
	}
	death81 := b.Catalog.RenderCtx("ru", "modern.chron.death", i18n.RenderContext{
		Params: map[string]i18n.Param{"Age": {Text: "81", IntVal: 81, HasInt: true}},
	})
	if death81 != "Жизненный путь завершился в возрасте 81 года." {
		t.Fatalf("death 81 mismatch: %q", death81)
	}

	capUSA := b.Catalog.RenderCtx("ru", "modern.chron.capital_controls", i18n.RenderContext{
		Params: map[string]i18n.Param{
			"Country": {Text: "США", Gender: i18n.GenderPlural, Class: i18n.ClassCountry, LexemeKey: "iso3:USA"},
			"Rate":    {Text: "10", IntVal: 10, HasInt: true},
		},
	})
	if capUSA != "США усилили валютный контроль до 10%" {
		t.Fatalf("capital_controls USA mismatch: %q", capUSA)
	}
	capPeru := b.Catalog.RenderCtx("ru", "modern.chron.capital_controls", i18n.RenderContext{
		Params: map[string]i18n.Param{
			"Country": {Text: "Перу", Gender: i18n.GenderNeut, Class: i18n.ClassCountry, LexemeKey: "iso3:PER"},
			"Rate":    {Text: "15", IntVal: 15, HasInt: true},
		},
	})
	if capPeru != "Перу усилило валютный контроль до 15%" {
		t.Fatalf("capital_controls Peru mismatch: %q", capPeru)
	}

	layoffSev := b.Catalog.RenderCtx("ru", "modern.chron.layoff_severance", i18n.RenderContext{
		Params: map[string]i18n.Param{
			"Role":   {Text: "Старший инженер-программист", Class: i18n.ClassRole},
			"Months": {Text: "2", IntVal: 2, HasInt: true},
		},
	})
	if !strings.Contains(layoffSev, "Старшего инженера-программиста") || !strings.Contains(layoffSev, "2 месяца") {
		t.Fatalf("layoff_severance role/months declension mismatch: %q", layoffSev)
	}

	marriedFem := b.Catalog.RenderCtx("ru", "modern.chron.married", i18n.RenderContext{
		Params: map[string]i18n.Param{
			"Target": {Text: "Светлана Иванова", Gender: i18n.GenderFem, Class: i18n.ClassPersonFull, Animate: true},
		},
	})
	if marriedFem != "Вы вступили в брак со Светланой Ивановой и создали семью." {
		t.Fatalf("married with Светлана mismatch: %q", marriedFem)
	}

	deportCyp := b.Catalog.RenderCtx("ru", "modern.chron.visa_deported", i18n.RenderContext{
		Params: map[string]i18n.Param{
			"Country": {Text: "Кипр", Gender: i18n.GenderMasc, Class: i18n.ClassCountry, LexemeKey: "iso3:CYP"},
		},
	})
	if !strings.Contains(deportCyp, "депортация с Кипра") {
		t.Fatalf("visa_deported Cyprus mismatch: %q", deportCyp)
	}
}

func TestPackcheckCatchesInvalidRUDslAndOverrides(t *testing.T) {
	t.Parallel()

	b, err := packs.LoadEmbeddedCore()
	if err != nil {
		t.Fatalf("LoadEmbeddedCore: %v", err)
	}
	// Clone bundles shallowly and inject invalid template / morph metadata to verify Check catches all of them.
	b.Catalog.Bundles["en"]["test.bad_dsl"] = i18n.Entry{Text: "Count {{.N}}"}
	b.Catalog.Bundles["ru"]["test.bad_dsl"] = i18n.Entry{
		Text:   "{{pl:N:один|много}}",
		Gender: "invalid_g",
		Prep:   "из",
		Cases:  map[string]string{"foo": "bar"},
	}
	errCheck := packs.Check(b)
	if errCheck == nil {
		t.Fatal("expected packs.Check to fail on invalid RU DSL and morph metadata")
	}
	msg := errCheck.Error()
	for _, want := range []string{"ru template error", "invalid gender", "invalid prep", "invalid case override"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("expected error containing %q, got:\n%s", want, msg)
		}
	}
}
