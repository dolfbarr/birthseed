package i18n_test

import (
	"slices"
	"testing"

	"worldline/internal/i18n"
)

func TestCLDRPluralCategoriesAndRendering(t *testing.T) {
	t.Parallel()

	ruCases := []struct {
		n    int64
		want i18n.PluralCategory
	}{
		{0, i18n.PluralMany},
		{1, i18n.PluralOne},
		{2, i18n.PluralFew},
		{4, i18n.PluralFew},
		{5, i18n.PluralMany},
		{11, i18n.PluralMany},
		{12, i18n.PluralMany},
		{14, i18n.PluralMany},
		{21, i18n.PluralOne},
		{22, i18n.PluralFew},
		{25, i18n.PluralMany},
		{-2, i18n.PluralFew},
	}
	for _, tc := range ruCases {
		if got := i18n.PluralCategoryFor("ru", tc.n); got != tc.want {
			t.Fatalf("ru plural(%d) = %s, want %s", tc.n, got, tc.want)
		}
	}
	if i18n.PluralCategoryFor("en", 1) != i18n.PluralOne || i18n.PluralCategoryFor("en", 2) != i18n.PluralOther {
		t.Fatal("en plural rules mismatch")
	}
	if len(i18n.RequiredPluralForms("ru")) != 4 || len(i18n.RequiredPluralForms("en")) != 2 {
		t.Fatal("unexpected required plural form counts")
	}

	cat := i18n.NewCatalog()
	cat.Merge("en", map[string]i18n.Entry{
		"months": {Forms: map[i18n.PluralCategory]string{
			i18n.PluralOne:   "{{.Count}} month",
			i18n.PluralOther: "{{.Count}} months",
		}},
		"only_en": {Text: "Hello {{.Name}}"},
		"broken":  {Forms: map[i18n.PluralCategory]string{i18n.PluralOne: "one"}},
	})
	cat.Merge("ru", map[string]i18n.Entry{
		"months": {Forms: map[i18n.PluralCategory]string{
			i18n.PluralOne:   "{{.Count}} месяц",
			i18n.PluralFew:   "{{.Count}} месяца",
			i18n.PluralMany:  "{{.Count}} месяцев",
			i18n.PluralOther: "{{.Count}} месяца",
		}},
	})

	n3 := int64(3)
	if got := cat.Render("ru", "months", map[string]string{"Count": "3"}, &n3); got != "3 месяца" {
		t.Fatalf("expected '3 месяца', got %q", got)
	}
	n5 := int64(5)
	if got := cat.Render("ru", "months", map[string]string{"Count": "5"}, &n5); got != "5 месяцев" {
		t.Fatalf("expected '5 месяцев', got %q", got)
	}
	// Fallback from ru -> en.
	if got := cat.Render("ru", "only_en", map[string]string{"Name": "Alex"}, nil); got != "Hello Alex" {
		t.Fatalf("fallback render failed: %q", got)
	}
	// Missing key & missing plural & unresolved placeholder detection.
	if got := cat.Render("en", "unknown.key", nil, nil); !i18n.HasUnresolvedMarkers(got) {
		t.Fatalf("expected missing marker, got %q", got)
	}
	if got := cat.Render("en", "only_en", nil, nil); !i18n.HasUnresolvedMarkers(got) {
		t.Fatalf("expected unresolved placeholder marker, got %q", got)
	}
	if got := cat.Render("en", "broken", nil, &n5); !i18n.HasUnresolvedMarkers(got) {
		t.Fatalf("expected missing-plural marker, got %q", got)
	}
	if ph := i18n.Placeholders("{{.B}} and {{.A}} and {{.B}}"); !slices.Equal(ph, []string{"A", "B"}) {
		t.Fatalf("unexpected placeholders: %v", ph)
	}
	if !cat.HasKey("ru", "months") || cat.HasKey("de", "months") {
		t.Fatal("HasKey check failed")
	}
	if !slices.Equal(cat.Keys("ru"), []string{"months"}) {
		t.Fatalf("unexpected keys: %v", cat.Keys("ru"))
	}
}
