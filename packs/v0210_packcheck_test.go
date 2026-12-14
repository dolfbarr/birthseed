package packs_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"birthseed/packs"
)

func TestV0210LoaderDuplicateStoryletAndQBNPackcheck(t *testing.T) {
	t.Parallel()

	// 1. Duplicate storylet ID in storylets.yaml must fail load cleanly.
	dupFS := fstest.MapFS{
		"p1/pack.yaml":     &fstest.MapFile{Data: []byte("id: p1\nversion: 1\ndepends_on: []\n")},
		"p1/calendar.yaml": &fstest.MapFile{Data: []byte("ticks_per_year: 12\nstart_year: 2026\ndefault_cadence: 1\n")},
		"p1/storylets.yaml": &fstest.MapFile{Data: []byte(`
storylets:
  - id: "dup_story"
    title_key: "t"
    body_key: "b"
    category: "life"
    choices:
      - id: "a"
        label_key: "c"
  - id: "dup_story"
    title_key: "t"
    body_key: "b"
    category: "life"
    choices:
      - id: "a"
        label_key: "c"
`)},
	}
	if _, err := packs.LoadFromFS(dupFS, []string{"p1"}); err == nil || !strings.Contains(err.Error(), "duplicate storylet id") {
		t.Fatalf("expected duplicate storylet id error, got %v", err)
	}

	// 2. Packcheck rejects invalid QBN predicates and invalid emit_relief_shock presets.
	badFS := fstest.MapFS{
		"p1/pack.yaml":      &fstest.MapFile{Data: []byte("id: p1\nversion: 1\ndepends_on: []\n")},
		"p1/calendar.yaml":  &fstest.MapFile{Data: []byte("ticks_per_year: 12\nstart_year: 2026\ndefault_cadence: 1\n")},
		"p1/stats.yaml":     &fstest.MapFile{Data: []byte("stats:\n  - id: s1\n    default: 50\n    min: 0\n    max: 100\n    has_bounds: true\n")},
		"p1/resources.yaml": &fstest.MapFile{Data: []byte("resources:\n  - id: usd\n    name: USD\n    symbol: '$'\n    kind: currency\n    base_fx: 1.0\n")},
		"p1/locale/en.yaml": &fstest.MapFile{Data: []byte("strings:\n  t:\n    text: Title\n  b:\n    text: Body\n  c:\n    text: Choice\n")},
		"p1/locale/ru.yaml": &fstest.MapFile{Data: []byte("strings:\n  t:\n    text: Заголовок\n  b:\n    text: Текст\n  c:\n    text: Выбор\n")},
		"p1/storylets.yaml": &fstest.MapFile{Data: []byte(`
storylets:
  - id: "bad_qbn"
    title_key: "t"
    body_key: "b"
    category: "culture"
    require_regions: ["latin_america"]
    require_month_in: [13]
    require_macro_shocks: ["unknown_shock"]
    require_sector_ids: ["missing_sector"]
    require_housing_modes: ["moon_base"]
    require_active_hobby: "unknown_hobby"
    min_hobby_skill: 120
    min_syndicate_rank: 9
    min_parent_age: -1
    choices:
      - id: "c1"
        label_key: "c"
        emit_relief_shock: "no_such_preset"
`)},
	}
	b, err := packs.LoadFromFS(badFS, []string{"p1"})
	if err != nil {
		t.Fatalf("LoadFromFS badFS: %v", err)
	}
	err = packs.Check(b)
	if err == nil {
		t.Fatal("expected packcheck error for invalid QBN predicates")
	}
	msg := err.Error()
	for _, want := range []string{
		"invalid require_region",
		"invalid require_month_in",
		"invalid require_macro_shock",
		"unknown require_sector_id",
		"invalid require_housing_mode",
		"unknown require_active_hobby",
		"invalid min_hobby_skill",
		"invalid min_syndicate_rank",
		"negative min_parent_age",
		"unknown emit_relief_shock",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("expected %q in packcheck errors, got:\n%s", want, msg)
		}
	}
}
