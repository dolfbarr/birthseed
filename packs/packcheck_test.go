package packs_test

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"worldline/internal/kernel"
	"worldline/packs"
)

func TestEmbeddedCorePackPassesPackcheck(t *testing.T) {
	t.Parallel()

	b, err := packs.LoadEmbeddedCore()
	if err != nil {
		t.Fatalf("LoadEmbeddedCore failed: %v", err)
	}
	if b.SimPackHash() == "" || b.LocaleHash() == "" {
		t.Fatal("expected non-empty SimPackHash and LocaleHash")
	}
	if _, ok := b.StatDef("core:stat:health"); !ok {
		t.Fatal("expected core:stat:health")
	}
	if _, ok := b.ResourceDef("usd"); !ok {
		t.Fatal("expected usd resource")
	}

	modern, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern failed: %v", err)
	}
	if len(modern.Countries) != 6 || len(modern.Cities) != 8 || len(modern.Sectors) != 6 || len(modern.Resources) != 6 {
		t.Fatalf("unexpected modern-2026 counts: countries=%d cities=%d sectors=%d resources=%d",
			len(modern.Countries), len(modern.Cities), len(modern.Sectors), len(modern.Resources))
	}
}

func TestSimPackHashIsInvariantToLocaleEdits(t *testing.T) {
	t.Parallel()

	makeFS := func(ruDesk string) fstest.MapFS {
		return fstest.MapFS{
			"p1/pack.yaml":      {Data: []byte("id: p1\nversion: 1\ndepends_on: []\n")},
			"p1/stats.yaml":     {Data: []byte("stats:\n  - id: s1\n    default: 50\n    min: 0\n    max: 100\n    has_bounds: true\n")},
			"p1/resources.yaml": {Data: []byte("resources:\n  - id: usd\n    name: USD\n    symbol: '$'\n    kind: currency\n    base_fx: 1.0\n")},
			"p1/locale/en.yaml": {Data: []byte("strings:\n  tab.desk.short:\n    text: Desk\n")},
			"p1/locale/ru.yaml": {Data: []byte("strings:\n  tab.desk.short:\n    text: " + ruDesk + "\n")},
		}
	}

	b1, err := packs.LoadFromFS(makeFS("Пульт"), []string{"p1"})
	if err != nil {
		t.Fatalf("load b1: %v", err)
	}
	b2, err := packs.LoadFromFS(makeFS("Стол"), []string{"p1"})
	if err != nil {
		t.Fatalf("load b2: %v", err)
	}
	if b1.SimPackHash() != b2.SimPackHash() {
		t.Fatal("SimPackHash changed on locale-only edit (must stay invariant)")
	}
	if b1.LocaleHash() == b2.LocaleHash() {
		t.Fatal("LocaleHash did not change after locale edit")
	}
}

func TestPackLoaderRejectsUnknownFieldsCyclesAndLintsViolations(t *testing.T) {
	t.Parallel()

	// Strict KnownFields(true) rejection.
	badFieldFS := fstest.MapFS{
		"p1/pack.yaml": {Data: []byte("id: p1\nversion: 1\nunknown_field: 123\n")},
	}
	if _, err := packs.LoadFromFS(badFieldFS, []string{"p1"}); err == nil {
		t.Fatal("expected KnownFields(true) error on unknown YAML key")
	}

	// Cycle detection.
	cycleFS := fstest.MapFS{
		"a/pack.yaml": {Data: []byte("id: a\nversion: 1\ndepends_on: [b]\n")},
		"b/pack.yaml": {Data: []byte("id: b\nversion: 1\ndepends_on: [a]\n")},
	}
	if _, err := packs.LoadFromFS(cycleFS, []string{"a", "b"}); !errors.Is(err, packs.ErrPackCycle) {
		t.Fatalf("expected ErrPackCycle, got %v", err)
	}

	// Missing dependency.
	missingDepFS := fstest.MapFS{
		"a/pack.yaml": {Data: []byte("id: a\nversion: 1\ndepends_on: [ghost]\n")},
	}
	if _, err := packs.LoadFromFS(missingDepFS, []string{"a"}); err == nil {
		t.Fatal("expected error for missing dependency")
	}

	// Packcheck catching width overflow, missing RU plural form, placeholder mismatch, and bad item/stat bounds.
	lintFailFS := fstest.MapFS{
		"p1/pack.yaml": {Data: []byte("id: p1\nversion: 1\ndepends_on: []\n")},
		"p1/stats.yaml": {Data: []byte(
			"stats:\n  - id: bad_stat\n    default: 200\n    min: 0\n    max: 100\n    has_bounds: true\n",
		)},
		"p1/resources.yaml": {Data: []byte(
			"resources:\n  - id: bad_ccy\n    name: Bad\n    symbol: ''\n    kind: currency\n    base_fx: 0\n",
		)},
		"p1/items.yaml": {Data: []byte(
			"items:\n  - id: i1\n    name_key: missing.name\n    base_price: -5\n    liquidity: 2.0\n    granted_modifiers:\n      - stat: ghost_stat\n        op: add\n        value: 1\n",
		)},
		"p1/locale/en.yaml": {Data: []byte(
			"strings:\n  tab.desk.short:\n    text: VeryLongTabLabel\n  hud.cash:\n    text: TooLongHUD\n  greet:\n    text: 'Hi {{.Name}}'\n  cnt:\n    forms:\n      one: '{{.N}} item'\n      other: '{{.N}} items'\n  only_en:\n    text: x\n",
		)},
		"p1/locale/ru.yaml": {Data: []byte(
			"strings:\n  tab.desk.short:\n    text: ОченьДлиннаяВкладка\n  hud.cash:\n    text: Кэш\n  greet:\n    text: 'Привет {{.Other}}'\n  cnt:\n    forms:\n      one: '{{.N}} штука'\n      other: '{{.N}} штук'\n",
		)},
	}
	b, err := packs.LoadFromFS(lintFailFS, []string{"p1"})
	if err != nil {
		t.Fatalf("load lintFailFS: %v", err)
	}
	if _, ok := b.ItemDef("i1"); !ok {
		t.Fatal("expected item i1 loaded")
	}
	err = packs.Check(b)
	if err == nil {
		t.Fatal("expected packcheck to report multiple violations")
	}
	msg := err.Error()
	for _, wantSubstr := range []string{
		"out of bounds",
		"base_fx must be > 0",
		"missing symbol",
		"negative price",
		"liquidity",
		"unknown stat",
		"exceeds tab.*.short budget",
		"exceeds hud.* budget",
		"placeholders mismatch",
		"missing required CLDR plural form",
		"present in en but missing in ru",
	} {
		if !strings.Contains(msg, wantSubstr) {
			t.Fatalf("expected packcheck error to mention %q, got:\n%s", wantSubstr, msg)
		}
	}

	if err := packs.Check(nil); err == nil {
		t.Fatal("expected error for nil bundle")
	}

	// Verify WorldCatalog interface satisfaction.
	var _ kernel.WorldCatalog = b
}
