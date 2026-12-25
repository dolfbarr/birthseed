package packs_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	modernDom "birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/packs"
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
	// v2.11.0 N4 Mod Readiness: enforce all embedded YAML pack files <= 512 KiB and deterministic SimPackHash.
	modern2, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("second LoadEmbeddedModern failed: %v", err)
	}
	bMod, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern failed: %v", err)
	}
	if bMod.SimPackHash() != modern2.SimPackHash() || bMod.LocaleHash() != modern2.LocaleHash() {
		t.Fatalf("expected deterministic SimPackHash & LocaleHash across loads: %s vs %s", bMod.SimPackHash(), modern2.SimPackHash())
	}
	const maxPackYAMLBytes = 512 * 1024
	if err := fsWalkYAMLSize(t, packs.EmbeddedFS, maxPackYAMLBytes); err != nil {
		t.Fatalf("pack YAML size limit exceeded: %v", err)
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
	if len(modern.Countries) != 6 || len(modern.Cities) != 8 || len(modern.Sectors) != 8 || len(modern.Faculties) != 19 || len(modern.Resources) != 6 || len(modern.Items) < 75 || len(modern.Careers) != 241 || len(modern.Storylets) < 190 {
		t.Fatalf("unexpected modern-2026 counts: countries=%d cities=%d sectors=%d faculties=%d resources=%d items=%d careers=%d storylets=%d",
			len(modern.Countries), len(modern.Cities), len(modern.Sectors), len(modern.Faculties), len(modern.Resources), len(modern.Items), len(modern.Careers), len(modern.Storylets))
	}
	enrolledDeckCount := 0
	for _, st := range modern.Storylets {
		if st.RequireEnrolledDegree {
			enrolledDeckCount++
		}
	}
	if enrolledDeckCount < 20 {
		t.Fatalf("expected >= 20 require_enrolled_degree storylets, got %d", enrolledDeckCount)
	}
	totalSpecs := 0
	for _, fac := range modern.FacultyList() {
		if len(fac.Specializations) != 3 {
			t.Fatalf("faculty %q expected exactly 3 specializations, got %d", fac.ID, len(fac.Specializations))
		}
		totalSpecs += len(fac.Specializations)
	}
	if totalSpecs != 57 {
		t.Fatalf("expected 57 sub-specializations across 19 faculties, got %d", totalSpecs)
	}
	for _, licID := range []string{
		"drivers_license", "allied_health_license", "architect_license", "clinical_psych_license",
		"teaching_license", "vet_board_license", "atpl_pilot_license", "judicial_exam_license", "notary_license",
	} {
		it, ok := modern.Items[licID]
		if !ok || !it.JurisdictionScoped {
			t.Fatalf("expected jurisdiction-scoped license %q in modern-2026 items", licID)
		}
	}
	if dl := modern.Items["drivers_license"]; dl.RequiredMinAge != 18 || dl.ExamBaseOdds != 0.82 {
		t.Fatalf("expected drivers_license required_min_age=18 and exam_base_odds=0.82, got %+v", dl)
	}
	if car := modern.Items["commuter_car"]; len(car.RequiredCredTags) != 1 || car.RequiredCredTags[0] != "drivers_license" {
		t.Fatalf("expected commuter_car required_cred_tags=[drivers_license], got %+v", car.RequiredCredTags)
	}
	if pilot := modern.Items["atpl_pilot_license"]; pilot.RequiredMinHealth != 65 {
		t.Fatalf("expected atpl_pilot_license RequiredMinHealth=65, got %v", pilot.RequiredMinHealth)
	}
	if _, ok := modern.Careers["compliance_legal_analyst"]; !ok {
		t.Fatal("expected compliance_legal_analyst bridge role in modern-2026 pack")
	}
	if _, ok := modern.Careers["junior_defense_analyst"]; !ok {
		t.Fatal("expected junior_defense_analyst bridge role in modern-2026 pack")
	}
	if cda, ok := modern.Careers["chief_defense_architect"]; !ok || cda.Rung != 4 {
		t.Fatalf("expected chief_defense_architect normalized to rung 4, got %+v", cda)
	}
	if dpd, ok := modern.Careers["defense_program_director"]; !ok || dpd.Rung != 4 {
		t.Fatalf("expected defense_program_director normalized to rung 4, got %+v", dpd)
	}

	retainer, ok := modern.Items["tax_legal_retainer"]
	if !ok {
		t.Fatal("expected tax_legal_retainer item in modern-2026 pack")
	}
	if retainer.Surface != kernel.SurfaceSubscription || retainer.Category != "legal" || retainer.BasePrice != 0 ||
		retainer.UpkeepPerMonth != 32_000 || retainer.Liquidity != 0 ||
		retainer.RequiredMinAge != 18 || retainer.JurisdictionScoped || !slices.Contains(retainer.GrantedTags, "retained_counsel") {
		t.Fatalf("unexpected tax_legal_retainer definition: %+v", retainer)
	}

	pov, ok := modern.Storylets["family_poverty_work_pressure"]
	if !ok {
		t.Fatal("expected family_poverty_work_pressure storylet in modern-2026 pack")
	}
	if !pov.ManualTrigger || !pov.Critical || pov.MinAge != 12 || pov.MaxAge != 17 || pov.CooldownTicks != 24 || len(pov.Choices) != 3 {
		t.Fatalf("unexpected family_poverty_work_pressure definition: %+v", pov)
	}
	var storeCnt, credCnt, subCnt int
	for _, it := range modern.Items {
		switch it.EffectiveSurface() {
		case kernel.SurfaceStore:
			storeCnt++
		case kernel.SurfaceCredential:
			credCnt++
		case kernel.SurfaceSubscription:
			subCnt++
		}
	}
	if storeCnt != 54 || credCnt != 18 || subCnt != 13 {
		t.Fatalf("expected 54 store / 18 credential / 13 subscription items, got %d / %d / %d", storeCnt, credCnt, subCnt)
	}
	if bike := modern.Items["city_bicycle"]; bike.Slot != "micro_mobility" {
		t.Fatalf("expected city_bicycle slot=micro_mobility, got %q", bike.Slot)
	}
	for _, wantDesire := range []string{
		"desire_adopt_pet", "desire_pick_hobby", "desire_try_dating", "desire_move_out",
		"desire_commute_upgrade", "desire_fitness_kick", "desire_creative_spark", "desire_side_venture_itch",
	} {
		if st, okSt := modern.Storylets[wantDesire]; !okSt || !st.OneShot || st.ManualTrigger {
			t.Fatalf("expected active one_shot desire storylet %q, got ok=%v st=%+v", wantDesire, okSt, st)
		}
	}
	for _, ch := range pov.Choices {
		if ch.CostUSD != 0 {
			t.Fatalf("expected zero CostUSD for choice %q on family_poverty_work_pressure, got %d", ch.ID, ch.CostUSD)
		}
	}

	for _, c := range modern.CountryList() {
		if c.GDPPerCapitaUSD <= 0 {
			t.Fatalf("country %s missing positive gdp_per_capita_usd: %v", c.ID, c.GDPPerCapitaUSD)
		}
		if c.WealthParetoAlpha < 1.25 || c.WealthParetoAlpha > 2.35 {
			t.Fatalf("country %s wealth_pareto_alpha %v out of [1.25, 2.35]", c.ID, c.WealthParetoAlpha)
		}
	}
	if len(modernDom.AllPetSpecies()) != 5 || !modernDom.IsValidPetSpecies(modernDom.PetSpeciesHorse) || modernDom.IsValidPetSpecies("unicorn") {
		t.Fatalf("unexpected pet species validation")
	}
	if _, ok := modern.Storylets["hobby_martial_arts_belt_grading"]; !ok {
		t.Fatal("expected hobby_martial_arts_belt_grading storylet in modern-2026 pack")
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

func TestPackcheckCatchesSoftLockingStoryletAndBadCareer(t *testing.T) {
	t.Parallel()

	badQBNFS := fstest.MapFS{
		"p1/pack.yaml":    {Data: []byte("id: p1\nversion: 1\ndepends_on: []\n")},
		"p1/sectors.yaml": {Data: []byte("sectors:\n  - id: tech\n    name_key: s.tech\n    base_price_usd: 1000\n    market_depth_usd: 10000\n")},
		"p1/careers.yaml": {Data: []byte("careers:\n  - id: c1\n    sector_id: ghost\n    name_key: c.name\n    wage_mult: 0\n    bandwidth_cost: 0\n    remote_tier: mars\n")},
		"p1/storylets.yaml": {Data: []byte(
			"storylets:\n  - id: softlock\n    title_key: st.t\n    body_key: st.b\n    category: health\n    critical: true\n    choices:\n      - id: paid_only\n        label_key: st.c1\n        cost_usd: 50000\n",
		)},
		"p1/locale/en.yaml": {Data: []byte("strings:\n  s.tech:\n    text: Tech\n  c.name:\n    text: Role\n  st.t:\n    text: T\n  st.b:\n    text: B\n  st.c1:\n    text: Pay\n")},
		"p1/locale/ru.yaml": {Data: []byte("strings:\n  s.tech:\n    text: Тех\n  c.name:\n    text: Роль\n  st.t:\n    text: З\n  st.b:\n    text: Т\n  st.c1:\n    text: Платить\n")},
	}
	b, err := packs.LoadFromFS(badQBNFS, []string{"p1"})
	if err != nil {
		t.Fatalf("load badQBNFS: %v", err)
	}
	err = packs.Check(b)
	if err == nil {
		t.Fatal("expected packcheck error on soft-locking critical storylet and bad career")
	}
	msg := err.Error()
	for _, want := range []string{"unknown sector", "invalid remote_tier", "soft-lock"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("expected error mentioning %q, got:\n%s", want, msg)
		}
	}

	// Verify storylet predicate, 2-5 choice parity, trait grant, and item cred_tag checks.
	invalidStoryletFS := fstest.MapFS{
		"p1/pack.yaml":    {Data: []byte("id: p1\nversion: 1\ndepends_on: []\n")},
		"p1/sectors.yaml": {Data: []byte("sectors:\n  - id: tech\n    name_key: s.tech\n    base_price_usd: 1000\n    market_depth_usd: 10000\n")},
		"p1/items.yaml":   {Data: []byte("items:\n  - id: car\n    name_key: s.tech\n    category: transport\n    base_price: 1000\n    liquidity: 0.5\n    required_cred_tags: [missing_tag]\n")},
		"p1/storylets.yaml": {Data: []byte(
			"storylets:\n  - id: one_choice\n    title_key: st.t\n    body_key: st.b\n    category: life\n    critical: true\n    require_marital_status: complicated\n    choices:\n      - id: c1\n        label_key: st.c1\n        cost_usd: 0\n        grant_trait: nonexistent_trait\n        trait_grant_chance: 1.5\n  - id: bad_chance\n    title_key: st.t\n    body_key: st.b\n    category: life\n    critical: true\n    choices:\n      - id: c1\n        label_key: st.c1\n        cost_usd: 0\n      - id: c2\n        label_key: st.c1\n        cost_usd: 0\n        trait_grant_chance: 0.2\n",
		)},
		"p1/locale/en.yaml": {Data: []byte("strings:\n  s.tech:\n    text: Tech\n  st.t:\n    text: T\n  st.b:\n    text: B\n  st.c1:\n    text: Opt\n")},
		"p1/locale/ru.yaml": {Data: []byte("strings:\n  s.tech:\n    text: Тех\n  st.t:\n    text: З\n  st.b:\n    text: Т\n  st.c1:\n    text: Вариант\n")},
	}
	b2, err := packs.LoadFromFS(invalidStoryletFS, []string{"p1"})
	if err != nil {
		t.Fatalf("load invalidStoryletFS: %v", err)
	}
	err = packs.Check(b2)
	if err == nil {
		t.Fatal("expected packcheck error for invalid storylet and missing cred_tag")
	}
	msg2 := err.Error()
	for _, want := range []string{"requires cred_tag", "require_marital_status", "2-5 choices", "out of [0,1]", "without grant_trait", "missing en locale key \"modern.trait.nonexistent_trait\""} {
		if !strings.Contains(msg2, want) {
			t.Fatalf("expected error mentioning %q, got:\n%s", want, msg2)
		}
	}
}

func TestNoInternalJargonInPlayerLocaleText(t *testing.T) {
	t.Parallel()

	bundle, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	jargon := []string{"simlod", "(fifo)", "qbn", "alias draw"}
	for _, lang := range []string{"en", "ru"} {
		for k, entry := range bundle.Catalog.Bundles[lang] {
			low := strings.ToLower(entry.Text)
			for _, bad := range jargon {
				if strings.Contains(low, bad) {
					t.Fatalf("internal jargon %q leaked into %s UI text key %q: %q", bad, lang, k, entry.Text)
				}
			}
		}
	}
}

func TestPackcheckEnforcesV0105SurfaceInvariants(t *testing.T) {
	t.Parallel()

	badItemsFS := fstest.MapFS{
		"p1/pack.yaml":  {Data: []byte("id: p1\nversion: 1\ndepends_on: []\n")},
		"p1/stats.yaml": {Data: []byte("stats:\n  - id: core:stat:education\n    default: 20\n  - id: modern:stat:efficiency\n    default: 1\n  - id: core:stat:stress\n    default: 20\n")},
		"p1/items.yaml": {Data: []byte(
			"items:\n" +
				"  - id: bad_store\n    name_key: i.name\n    category: gear\n    surface: store\n    pricing_model: bad_model\n    base_price: 1000\n    liquidity: 0.5\n" +
				"    granted_modifiers:\n      - stat: core:stat:education\n        op: add\n        value: 3\n      - stat: modern:stat:efficiency\n        op: add\n        value: 0.1\n      - stat: core:stat:stress\n        op: add\n        value: -2\n" +
				"  - id: bad_sub\n    name_key: i.name\n    category: health\n    surface: subscription\n    pricing_model: local_ppp\n    base_price: 5000\n    upkeep_per_month: 0\n    liquidity: 0.2\n" +
				"  - id: bad_cred\n    name_key: i.name\n    category: credential\n    surface: credential\n    exam_fee_scope: orbital\n    base_price: 1000\n    upkeep_per_month: 100\n    liquidity: 0.1\n    jurisdiction_scoped: true\n",
		)},
		"p1/sectors.yaml":   {Data: []byte("sectors:\n  - id: tech\n    name_key: i.name\n    base_price_usd: 1000\n    market_depth_usd: 10000\n")},
		"p1/careers.yaml":   {Data: []byte("careers:\n  - id: c1\n    sector_id: tech\n    name_key: i.name\n    wage_mult: 1.0\n    bandwidth_cost: 40\n    remote_tier: onsite\n")},
		"p1/locale/en.yaml": {Data: []byte("strings:\n  i.name:\n    text: Item\n")},
		"p1/locale/ru.yaml": {Data: []byte("strings:\n  i.name:\n    text: Вещь\n")},
	}
	b, err := packs.LoadFromFS(badItemsFS, []string{"p1"})
	if err != nil {
		t.Fatalf("load badItemsFS: %v", err)
	}
	err = packs.Check(b)
	if err == nil {
		t.Fatal("expected packcheck error on v0.10.5 item surface invariants")
	}
	msg := err.Error()
	for _, want := range []string{
		"missing store_aisle",
		"missing slot",
		"forbids positive education modifier",
		"forbids positive efficiency modifier",
		"forbids unconditional negative stress modifier",
		"invalid pricing_model",
		"must have base_price=0, upkeep_per_month>0, liquidity=0",
		"must have zero liquidity and upkeep_per_month",
		"invalid exam_fee_scope",
		"not consumed by any career or item required_cred_tag",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("expected error mentioning %q, got:\n%s", want, msg)
		}
	}
}

func TestV142MNCRegistryAndPackCheckValidation(t *testing.T) {
	t.Parallel()

	b, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	if err := packs.Check(b); err != nil {
		t.Fatalf("Check: %v", err)
	}
	mncs := b.MNCList()
	if len(mncs) < 30 {
		t.Fatalf("expected >= 30 global MNCs in mncs.yaml, got %d", len(mncs))
	}
	if usMNCs := b.MNCsForISO3("USA"); len(usMNCs) < 10 {
		t.Fatalf("expected >= 10 MNCs operating in USA, got %d", len(usMNCs))
	}
	if nycMNCs := b.MNCsForCity("modern:city:nyc"); len(nycMNCs) < 8 {
		t.Fatalf("expected >= 8 MNCs operating in modern:city:nyc, got %d", len(nycMNCs))
	}

	for _, tc := range []struct {
		legacy string
		want   string
	}{
		{"mnc:solaris_fintech", "mnc:spreekass_fintech"},
		{"mnc:helix_biopharma", "mnc:alpen_biopharma"},
		{"mnc:helvetia_trust", "mnc:limmat_trust"},
		{"mnc:vanguard_aerospace", "mnc:talonridge_aerospace"},
		{"mnc:veritas_foods", "mnc:silva_foods"},
		{"mnc:apex_advisory", "mnc:beaconhall_advisory"},
		{"mnc:nordlink_telecom", "mnc:skandgrid_telecom"},
	} {
		if got := b.CanonicalizeMNCID(tc.legacy); got != tc.want {
			t.Fatalf("CanonicalizeMNCID(%q) = %q, want %q", tc.legacy, got, tc.want)
		}
		if def, ok := b.LookupMNC(tc.legacy); !ok || def.ID != tc.want {
			t.Fatalf("LookupMNC(%q) = (%+v, %v), want %q", tc.legacy, def, ok, tc.want)
		}
	}

	b.MNCs["mnc:broken"] = packs.MNCDef{
		ID:              "",
		LegacyIDs:       []string{"mnc:solaris_fintech", "mnc:stratos_cloudworks", "bad"},
		SectorID:        "nonexistent_sector",
		FootprintCities: []string{"modern:city:atlantis"},
		NameKey:         "missing.mnc.key",
	}
	errCheck := packs.Check(b)
	if errCheck == nil || !strings.Contains(errCheck.Error(), "nonexistent_sector") ||
		!strings.Contains(errCheck.Error(), "modern:city:atlantis") ||
		!strings.Contains(errCheck.Error(), "duplicates legacy_id") ||
		!strings.Contains(errCheck.Error(), "collides with active mnc id") ||
		!strings.Contains(errCheck.Error(), "invalid legacy_id") {
		t.Fatalf("expected packcheck error on invalid MNC fields, got: %v", errCheck)
	}

	oversizedFS := fstest.MapFS{
		"big/pack.yaml": {Data: []byte(strings.Repeat(" ", packs.MaxPackYAMLBytes+32))},
	}
	if _, err := packs.LoadFromFS(oversizedFS, []string{"big"}); err == nil || !strings.Contains(err.Error(), "exceeds max size") {
		t.Fatalf("expected oversized pack yaml rejection, got: %v", err)
	}
}

func TestPackcheckCatchesV104GraphSpecSlotAndStoryletErrors(t *testing.T) {
	t.Parallel()

	badFS := fstest.MapFS{
		"p1/pack.yaml":    {Data: []byte("id: p1\nversion: 1\ndepends_on: []\n")},
		"p1/sectors.yaml": {Data: []byte("sectors:\n  - id: tech\n    name_key: s.tech\n    base_price_usd: 1000\n    market_depth_usd: 10000\n")},
		"p1/faculties.yaml": {Data: []byte(
			"faculties:\n  - id: cs_ict\n    isced_f_code: '061'\n    pack_tier: core\n    name_key: f.name\n    short_key: f.short\n    duration_mult: 1.0\n    tuition_mult: 1.0\n    allowed_tiers: [bachelors]\n    specializations:\n      - id: orphan_spec\n        name_key: sp.name\n        bonus_tag: ''\n        odds_bonus: 0\n",
		)},
		"p1/careers.yaml": {Data: []byte(
			"careers:\n" +
				"  - id: c1\n    sector_id: tech\n    track_id: tech\n    branch: core\n    rung: 1\n    next_ic_career_id: c2_mgmt\n    next_mgmt_career_id: c2_ic\n    required_majors: [cs_ict]\n    name_key: c.name\n    wage_mult: 1.0\n    bandwidth_cost: 40\n    remote_tier: onsite\n" +
				"  - id: c2_mgmt\n    sector_id: tech\n    track_id: tech\n    branch: management\n    rung: 2\n    name_key: c.name\n    wage_mult: 1.2\n    bandwidth_cost: 42\n    remote_tier: onsite\n" +
				"  - id: c2_ic\n    sector_id: tech\n    track_id: science\n    branch: ic\n    rung: 1\n    name_key: c.name\n    wage_mult: 1.2\n    bandwidth_cost: 42\n    remote_tier: onsite\n",
		)},
		"p1/items.yaml": {Data: []byte(
			"items:\n" +
				"  - id: i1\n    name_key: c.name\n    category: gear\n    surface: store\n    store_aisle: hobby_fitness\n    slot: same_slot\n    pricing_model: global_hardware\n    base_price: 1000\n    liquidity: 0.5\n    effects:\n      hobby_speed_bonus: 0.10\n      hobby_domains: [sports]\n" +
				"  - id: i2\n    name_key: c.name\n    category: gear\n    surface: store\n    store_aisle: hobby_fitness\n    slot: same_slot\n    pricing_model: global_hardware\n    base_price: 1500\n    liquidity: 0.5\n    effects:\n      hobby_speed_bonus: 0.12\n      hobby_domains: [martial_arts]\n",
		)},
		"p1/storylets.yaml": {Data: []byte(
			"storylets:\n  - id: st1\n    title_key: c.name\n    body_key: c.name\n    category: life\n    target_role: ghost_role\n    require_partner_stage: situationship\n    required_owned_items: [ghost_item]\n    choices:\n      - id: ok\n        label_key: c.name\n",
		)},
		"p1/locale/en.yaml": {Data: []byte(
			"strings:\n  s.tech:\n    text: Tech\n  f.name:\n    text: Computing\n  f.short:\n    text: CS\n  sp.name:\n    text: Spec\n  c.name:\n    text: Role\n  modern.career_track.tech:\n    text: Tech\n  modern.career_track.science:\n    text: Science\n",
		)},
		"p1/locale/ru.yaml": {Data: []byte(
			"strings:\n  s.tech:\n    text: Тех\n  f.name:\n    text: Информатика\n  f.short:\n    text: ИТ\n  sp.name:\n    text: Спец\n  c.name:\n    text: Роль\n  modern.career_track.tech:\n    text: Технологии\n  modern.career_track.science:\n    text: Наука\n",
		)},
	}
	b, err := packs.LoadFromFS(badFS, []string{"p1"})
	if err != nil {
		t.Fatalf("LoadFromFS badFS: %v", err)
	}
	err = packs.Check(b)
	if err == nil {
		t.Fatal("expected packcheck error for career fork, orphaned spec, slot collision, and storylet refs")
	}
	msg := err.Error()
	for _, want := range []string{
		"targets non-ic branch",
		"targets non-management branch",
		"crosses track",
		"does not increase rung",
		"missing bonus_tag or positive odds_bonus",
		"is orphaned",
		"conflicting hobby_domains",
		"unknown target_role",
		"unknown required_owned_items",
		"invalid require_partner_stage",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("expected error mentioning %q, got:\n%s", want, msg)
		}
	}
}
