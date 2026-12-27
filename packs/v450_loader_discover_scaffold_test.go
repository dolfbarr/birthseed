package packs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"gopkg.in/yaml.v3"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450DiscoverPacksEdgeCases(t *testing.T) {
	dir := t.TempDir()

	// Regular file (not a dir) and missing dir are skipped cleanly.
	regularFile := filepath.Join(dir, "not_a_dir.txt")
	if err := os.WriteFile(regularFile, []byte("x"), 0o600); err != nil {
		t.Fatalf("write regular file: %v", err)
	}

	// Direct valid pack dir (will also be passed twice to hit seenPaths deduplication).
	directDir := filepath.Join(dir, "direct_pack")
	if err := os.MkdirAll(directDir, 0o750); err != nil {
		t.Fatalf("mkdir direct_pack: %v", err)
	}
	if err := os.WriteFile(filepath.Join(directDir, "pack.yaml"), []byte(`manifest_version: 2
id: alpha_direct
name: "Alpha Direct"
version: "1.0.0"
kind: mod
engine_compat: ">=1.0.0 <9.0.0"
depends_on:
  - core
`), 0o600); err != nil {
		t.Fatalf("write direct pack.yaml: %v", err)
	}

	// Parent directory with hidden dir, regular file, bad YAML pack, invalid ID pack, incompatible engine pack, and duplicate ID pack.
	parentDir := filepath.Join(dir, "parent_packs")
	for _, sub := range []string{".hidden", "bad_yaml", "bad_id", "bad_engine", "dup_a", "dup_b"} {
		if err := os.MkdirAll(filepath.Join(parentDir, sub), 0o750); err != nil {
			t.Fatalf("mkdir %s: %v", sub, err)
		}
	}
	_ = os.WriteFile(filepath.Join(parentDir, "stray_file.txt"), []byte("x"), 0o600)
	_ = os.WriteFile(filepath.Join(parentDir, ".hidden", "pack.yaml"), []byte("id: hidden\n"), 0o600)
	_ = os.WriteFile(filepath.Join(parentDir, "bad_yaml", "pack.yaml"), []byte("id: [unterminated\n"), 0o600)
	_ = os.WriteFile(filepath.Join(parentDir, "bad_id", "pack.yaml"), []byte("id: BAD!ID\nname: Bad\n"), 0o600)
	_ = os.WriteFile(filepath.Join(parentDir, "bad_engine", "pack.yaml"), []byte("id: old_mod\nname: Old\nengine_compat: '>=9.0.0'\n"), 0o600)
	_ = os.WriteFile(filepath.Join(parentDir, "dup_a", "pack.yaml"), []byte("id: same_id\nname: Same A\n"), 0o600)
	_ = os.WriteFile(filepath.Join(parentDir, "dup_b", "pack.yaml"), []byte("id: same_id\nname: Same B\n"), 0o600)

	found := DiscoverPacks([]string{" ", filepath.Join(dir, "missing"), regularFile, directDir, directDir, parentDir}, "4.5.0")
	byID := make(map[string][]DiscoveredPack)
	for _, p := range found {
		byID[p.ID] = append(byID[p.ID], p)
	}
	if len(byID["alpha_direct"]) != 1 || !byID["alpha_direct"][0].Valid {
		t.Fatalf("expected exactly 1 valid alpha_direct, got %+v", byID["alpha_direct"])
	}
	if len(byID["bad_yaml"]) != 1 || byID["bad_yaml"][0].Valid {
		t.Fatalf("expected invalid bad_yaml pack, got %+v", byID["bad_yaml"])
	}
	if len(byID["BAD!ID"]) != 1 || byID["BAD!ID"][0].Valid || !strings.Contains(byID["BAD!ID"][0].Error, "invalid pack id") {
		t.Fatalf("expected invalid pack id error, got %+v", byID["BAD!ID"])
	}
	if len(byID["old_mod"]) != 1 || byID["old_mod"][0].Valid || !strings.Contains(byID["old_mod"][0].Error, "incompatible") {
		t.Fatalf("expected engine_compat error, got %+v", byID["old_mod"])
	}
	if len(byID["same_id"]) != 2 || byID["same_id"][0].DiskPath >= byID["same_id"][1].DiskPath {
		t.Fatalf("expected 2 same_id packs sorted by DiskPath, got %+v", byID["same_id"])
	}
	if _, hiddenFound := byID["hidden"]; hiddenFound {
		t.Fatal("hidden dot directory should not be discovered")
	}
}

func TestV450BundleHelpersManifestAndScaffoldEdgeCases(t *testing.T) {
	// Nil bundle helper safety.
	var nilB *LoadedBundle
	if nilB.EffectiveReserveCurrency() != "usd" || nilB.EffectiveReserveAnchorISO3() != "USA" ||
		nilB.Ruleset() != nil || nilB.HasPack("core") || nilB.Languages() != nil ||
		nilB.CanonicalizeMNCID("x") != "x" || nilB.CanonicalizeMNCNameKey("k") != "k" ||
		nilB.Clone() != nil || nilB.ShallowClone() != nil {
		t.Fatal("nil LoadedBundle helper invariants violated")
	}
	if _, ok := nilB.LookupMNC("x"); ok {
		t.Fatal("nil LookupMNC must return false")
	}

	b := &LoadedBundle{
		RulesetDef: &modern.WorldRuleset{ReserveCurrency: "eur", ReserveAnchorISO3: "DEU"},
		MNCs: map[string]MNCDef{
			"mnc:new": {ID: "mnc:new", NameKey: "modern.mnc.new", LegacyIDs: []string{"", "mnc:old"}},
		},
	}
	b.populateListCaches()
	if b.EffectiveReserveCurrency() != "eur" || b.EffectiveReserveAnchorISO3() != "DEU" {
		t.Fatalf("RulesetDef fallbacks = (%q, %q)", b.EffectiveReserveCurrency(), b.EffectiveReserveAnchorISO3())
	}
	b.ReserveAnchorISO3 = "GBR"
	if b.EffectiveReserveAnchorISO3() != "GBR" {
		t.Fatalf("explicit ReserveAnchorISO3 = %q", b.EffectiveReserveAnchorISO3())
	}
	if b.CanonicalizeMNCID("mnc:old") != "mnc:new" || b.CanonicalizeMNCID("unknown") != "unknown" {
		t.Fatal("CanonicalizeMNCID mismatch")
	}
	if b.CanonicalizeMNCNameKey("modern.mnc.old") != "modern.mnc.new" || b.CanonicalizeMNCNameKey("other") != "other" {
		t.Fatal("CanonicalizeMNCNameKey mismatch")
	}
	if def, ok := b.LookupMNC("mnc:old"); !ok || def.ID != "mnc:new" {
		t.Fatalf("LookupMNC legacy alias = (%+v, %v)", def, ok)
	}

	// Manifest UnmarshalYAML and helper edge cases.
	var v PackVersion
	if err := yaml.Unmarshal([]byte("[1, 2]"), &v); err == nil {
		t.Fatal("non-scalar PackVersion must fail")
	}
	if err := yaml.Unmarshal([]byte(`""`), &v); err != nil || v != "1.0.0" {
		t.Fatalf("empty PackVersion = (%q, %v)", v, err)
	}
	if err := yaml.Unmarshal([]byte("-1"), &v); err == nil {
		t.Fatal("negative int PackVersion must fail")
	}
	if err := yaml.Unmarshal([]byte(`"not-semver"`), &v); err == nil {
		t.Fatal("invalid semver PackVersion must fail")
	}
	var dep PackDependency
	if err := yaml.Unmarshal([]byte("[1, 2]"), &dep); err == nil {
		t.Fatal("sequence PackDependency must fail")
	}
	if err := yaml.Unmarshal([]byte("id: [bad]"), &dep); err == nil {
		t.Fatal("invalid mapping PackDependency must fail")
	}
	if (PackManifest{}).EffectiveVersion() != "1.0.0" {
		t.Fatal("empty EffectiveVersion must return 1.0.0")
	}
	if (PackManifest{Kind: PackKindLocale}).AllowsOverride("items") {
		t.Fatal("locale pack must never allow gameplay overrides")
	}

	// ScaffoldPack validation & creation + LoadFromDir roundtrip.
	dir := t.TempDir()
	if _, err := ScaffoldPack(PackScaffoldOptions{ID: "BAD!ID"}); err == nil {
		t.Fatal("invalid scaffold ID must fail")
	}
	if _, err := ScaffoldPack(PackScaffoldOptions{ID: "core"}); err == nil {
		t.Fatal("reserved scaffold ID must fail")
	}
	if _, err := ScaffoldPack(PackScaffoldOptions{ID: "my_mod", Kind: "bogus"}); err == nil {
		t.Fatal("invalid scaffold kind must fail")
	}
	if _, err := ScaffoldPack(PackScaffoldOptions{ID: "my_loc", Kind: "locale", Lang: "bad_lang!"}); err == nil {
		t.Fatal("invalid scaffold BCP-47 lang must fail")
	}
	nonEmptyDir := filepath.Join(dir, "nonempty")
	_ = os.MkdirAll(nonEmptyDir, 0o750)
	_ = os.WriteFile(filepath.Join(nonEmptyDir, "keep"), []byte("1"), 0o600)
	if _, err := ScaffoldPack(PackScaffoldOptions{ID: "my_mod", TargetDir: nonEmptyDir}); err == nil {
		t.Fatal("non-empty scaffold target without Force must fail")
	}
	// Default kind="" -> mod, default lang="" for locale -> de.
	locDir := filepath.Join(dir, "loc_default")
	resLoc, err := ScaffoldPack(PackScaffoldOptions{ID: "my_loc", Kind: "locale", TargetDir: locDir})
	if err != nil || resLoc.Kind != "locale" {
		t.Fatalf("ScaffoldPack locale default = (%+v, %v)", resLoc, err)
	}
	scnDir := filepath.Join(dir, "scn_pack")
	if _, err := ScaffoldPack(PackScaffoldOptions{ID: "my_scn", Kind: "scenario", TargetDir: scnDir}); err != nil {
		t.Fatalf("ScaffoldPack scenario: %v", err)
	}
	modDir := filepath.Join(dir, "mod_default")
	if _, err := ScaffoldPack(PackScaffoldOptions{ID: "my_mod", TargetDir: modDir}); err != nil {
		t.Fatalf("ScaffoldPack default mod: %v", err)
	}
	// LoadFromDir on scaffolded mod (self-contained check without core dependency using a minimal standalone dir).
	standaloneDir := filepath.Join(dir, "standalone")
	_ = os.MkdirAll(filepath.Join(standaloneDir, "mini"), 0o750)
	_ = os.WriteFile(filepath.Join(standaloneDir, "mini", "pack.yaml"), []byte("id: mini\nname: Mini\nversion: 1\n"), 0o600)
	loadedDir, err := LoadFromDir(standaloneDir, []string{"mini"})
	if err != nil || !loadedDir.HasPack("mini") {
		t.Fatalf("LoadFromDir mini = (%v, %v)", loadedDir, err)
	}

	// world_tables.go nil dst / nil src guards.
	mergeWorldEarthPackData(nil, nil)
	mergeReligionTableData(nil, nil)
	mergeTuitionTableData(nil, nil)
	mergeHeritagePackData(nil, nil)
}

func TestV450LoadLayeredTombstonesOverridesAndSecurityGuards(t *testing.T) {
	dir := t.TempDir()

	// LoadFromFS missing id and duplicate id errors.
	if _, err := LoadFromFS(fstest.MapFS{"p1/pack.yaml": {Data: []byte("name: NoID\n")}}, []string{"p1"}); err == nil {
		t.Fatal("LoadFromFS missing id must fail")
	}
	dupFS := fstest.MapFS{
		"p1/pack.yaml": {Data: []byte("id: dup\nname: One\n")},
		"p2/pack.yaml": {Data: []byte("id: dup\nname: Two\n")},
	}
	if _, err := LoadFromFS(dupFS, []string{"p1", "p2"}); err == nil {
		t.Fatal("LoadFromFS duplicate id must fail")
	}

	// LoadLayered error paths: nonexistent pack-dir, non-regular pack.yaml dir, manifest byte budget,
	// dependency depth, max packs, builtin override forbidden, duplicate disk pack ID, bad engine_compat, bad dep version.
	if _, err := LoadLayered(LoadOptions{PackDirs: []string{" ", filepath.Join(dir, "missing_dir")}}); err == nil {
		t.Fatal("LoadLayered missing dir must fail")
	}
	badSub := filepath.Join(dir, "nonreg")
	_ = os.MkdirAll(filepath.Join(badSub, "p1", "pack.yaml"), 0o750)
	if _, err := LoadLayered(LoadOptions{PackDirs: []string{badSub}}); err == nil {
		t.Fatal("LoadLayered directory named pack.yaml must fail")
	}
	// Builtin override without AllowBuiltinOverride.
	shadowCore := filepath.Join(dir, "shadow_core")
	_ = os.MkdirAll(shadowCore, 0o750)
	_ = os.WriteFile(filepath.Join(shadowCore, "pack.yaml"), []byte("id: core\nname: Shadow\n"), 0o600)
	if _, err := LoadLayered(LoadOptions{PackDirs: []string{shadowCore}}); err == nil {
		t.Fatal("LoadLayered shadowing core without AllowBuiltinOverride must fail")
	}
	// Duplicate disk pack ID across two pack dirs.
	dupA := filepath.Join(dir, "dup_dir_a")
	dupB := filepath.Join(dir, "dup_dir_b")
	_ = os.MkdirAll(dupA, 0o750)
	_ = os.MkdirAll(dupB, 0o750)
	_ = os.WriteFile(filepath.Join(dupA, "pack.yaml"), []byte("id: same_mod\nname: A\n"), 0o600)
	_ = os.WriteFile(filepath.Join(dupB, "pack.yaml"), []byte("id: same_mod\nname: B\n"), 0o600)
	if _, err := LoadLayered(LoadOptions{PackDirs: []string{dupA, dupB}}); err == nil {
		t.Fatal("LoadLayered duplicate disk pack id must fail")
	}
	// MaxTotalBundleBytes exceeded on manifest, MaxPacks exceeded, MaxDependencyDepth exceeded.
	if _, err := LoadLayered(LoadOptions{PackDirs: []string{dupA}, Limits: PackLoadLimits{MaxTotalBundleBytes: 4}}); err == nil {
		t.Fatal("LoadLayered exceeding MaxTotalBundleBytes must fail")
	}
	if _, err := LoadLayered(LoadOptions{PackIDs: []string{"modern-2026"}, Limits: PackLoadLimits{MaxPacks: 1}}); err == nil {
		t.Fatal("LoadLayered exceeding MaxPacks must fail")
	}
	if _, err := LoadLayered(LoadOptions{PackIDs: []string{"modern-2026"}, Limits: PackLoadLimits{MaxDependencyDepth: 0}}); err != nil {
		// Depth 0 is normalized to default 8; use a real chain or explicit depth=1 with 3-hop chain below.
		t.Fatalf("unexpected error: %v", err)
	}
	// 3-pack chain exceeding MaxDependencyDepth=1.
	chainDir := filepath.Join(dir, "chain")
	_ = os.MkdirAll(filepath.Join(chainDir, "c1"), 0o750)
	_ = os.MkdirAll(filepath.Join(chainDir, "c2"), 0o750)
	_ = os.WriteFile(filepath.Join(chainDir, "c1", "pack.yaml"), []byte("id: c1\nname: C1\ndepends_on:\n  - modern-2026\n"), 0o600)
	_ = os.WriteFile(filepath.Join(chainDir, "c2", "pack.yaml"), []byte("id: c2\nname: C2\ndepends_on:\n  - c1\n"), 0o600)
	if _, err := LoadLayered(LoadOptions{PackDirs: []string{chainDir}, PackIDs: []string{"c2"}, Limits: PackLoadLimits{MaxDependencyDepth: 1}}); err == nil {
		t.Fatal("LoadLayered exceeding MaxDependencyDepth must fail")
	}

	// Disk pack with valid worlddata sqlite_path (computes SHA256), plus path escape, missing file, and size limit.
	wdDir := filepath.Join(dir, "wd_pack")
	_ = os.MkdirAll(wdDir, 0o750)
	_ = os.WriteFile(filepath.Join(wdDir, "custom.sqlite"), []byte("sqlite-stub-bytes"), 0o600)
	_ = os.WriteFile(filepath.Join(wdDir, "pack.yaml"), []byte(`manifest_version: 2
id: wd_ok
name: "WD OK"
kind: scenario
depends_on: [core]
worlddata:
  sqlite_path: custom.sqlite
ruleset: ruleset.yaml
`), 0o600)
	_ = os.WriteFile(filepath.Join(wdDir, "ruleset.yaml"), []byte("id: wd_ok\nbase_epoch_year: 2050\n"), 0o600)
	bWD, err := LoadLayered(LoadOptions{PackDirs: []string{wdDir}, PackIDs: []string{"wd_ok"}})
	if err != nil || bWD.WorldDataSQLiteSHA256 == "" || bWD.WorldDataSQLitePath == "" {
		t.Fatalf("LoadLayered valid worlddata = (sha=%q path=%q err=%v)", bWD.WorldDataSQLiteSHA256, bWD.WorldDataSQLitePath, err)
	}
	if _, err := LoadLayered(LoadOptions{PackDirs: []string{wdDir}, PackIDs: []string{"wd_ok"}, Limits: PackLoadLimits{MaxWorldDataBytes: 4}}); err == nil {
		t.Fatal("LoadLayered exceeding MaxWorldDataBytes must fail")
	}
	// WorldData path escape & missing file.
	wdEsc := filepath.Join(dir, "wd_esc")
	_ = os.MkdirAll(wdEsc, 0o750)
	_ = os.WriteFile(filepath.Join(wdEsc, "pack.yaml"), []byte("id: wd_esc\nname: Esc\nkind: scenario\ndepends_on: [core]\nworlddata:\n  sqlite_path: ../escape.sqlite\n"), 0o600)
	if _, err := LoadLayered(LoadOptions{PackDirs: []string{wdEsc}, PackIDs: []string{"wd_esc"}}); err == nil {
		t.Fatal("worlddata path escape must fail")
	}
	_ = os.WriteFile(filepath.Join(wdEsc, "pack.yaml"), []byte("id: wd_esc\nname: Miss\nkind: scenario\ndepends_on: [core]\nworlddata:\n  sqlite_path: missing.sqlite\n"), 0o600)
	if _, err := LoadLayered(LoadOptions{PackDirs: []string{wdEsc}, PackIDs: []string{"wd_esc"}}); err == nil {
		t.Fatal("missing worlddata file must fail")
	}

	// applyTombstones across ALL 11 collections!
	tb := &LoadedBundle{
		Stats:     map[kernel.StatID]kernel.StatDef{"s1": {}},
		Resources: map[kernel.ResourceID]kernel.ResourceDef{"r1": {}},
		Items:     map[string]kernel.ItemDef{"i1": {}},
		Countries: map[string]CountryDef{"c1": {}},
		Cities:    map[string]CityDef{"ci1": {}},
		Sectors:   map[string]SectorDef{"sec1": {}},
		Faculties: map[string]modern.FacultyDef{"f1": {}},
		Careers:   map[string]modern.CareerDef{"car1": {}},
		Storylets: map[string]modern.StoryletDef{"st1": {}},
		MNCs:      map[string]MNCDef{"m1": {}},
		Scenarios: map[string]modern.ScenarioDef{"sc1": {}},
	}
	applyTombstones(tb, &PackTombstones{
		Stats:     []string{"s1"},
		Resources: []string{"r1"},
		Items:     []string{"i1"},
		Countries: []string{"c1"},
		Cities:    []string{"ci1"},
		Sectors:   []string{"sec1"},
		Faculties: []string{"f1"},
		Careers:   []string{"car1"},
		Storylets: []string{"st1"},
		MNCs:      []string{"m1"},
		Scenarios: []string{"sc1"},
	})
	if len(tb.Stats)+len(tb.Resources)+len(tb.Items)+len(tb.Countries)+len(tb.Cities)+
		len(tb.Sectors)+len(tb.Faculties)+len(tb.Careers)+len(tb.Storylets)+len(tb.MNCs)+len(tb.Scenarios) != 0 {
		t.Fatal("applyTombstones failed to clear all 11 collections")
	}

	// mergePackGameplayYAMLs duplicate IDs & disallowed override checks across all collections!
	baseBundle := &LoadedBundle{
		Stats:       map[kernel.StatID]kernel.StatDef{"s1": {ID: "s1"}},
		Resources:   map[kernel.ResourceID]kernel.ResourceDef{"r1": {ID: "r1"}},
		Items:       map[string]kernel.ItemDef{"i1": {ID: "i1"}},
		Countries:   map[string]CountryDef{"c1": {ID: "c1"}},
		Cities:      map[string]CityDef{"ci1": {ID: "ci1"}},
		Sectors:     map[string]SectorDef{"sec1": {ID: "sec1"}},
		Faculties:   map[string]modern.FacultyDef{"f1": {ID: "f1"}},
		Careers:     map[string]modern.CareerDef{"car1": {ID: "car1"}},
		Storylets:   map[string]modern.StoryletDef{"st1": {ID: "st1"}},
		MNCs:        map[string]MNCDef{"m1": {ID: "m1"}},
		Scenarios:   map[string]modern.ScenarioDef{"sc1": {ID: "sc1"}},
		Rituals:     map[string]modern.RitualDef{"rit1": {ID: "rit1"}},
		Collections: map[string]modern.CollectionDef{"col1": {ID: "col1"}},
	}
	noOverride := PackManifest{
		ID:          "mod_x",
		Kind:        PackKindMod,
		MergePolicy: &PackMergePolicy{AllowOverride: []string{"none"}},
	}
	yamlErrorCases := []struct {
		file string
		body string
	}{
		{"stats.yaml", "stats:\n  - id: s2\n  - id: s2\n"},
		{"stats.yaml", "stats:\n  - id: s1\n"},
		{"resources.yaml", "resources:\n  - id: r2\n  - id: r2\n"},
		{"resources.yaml", "resources:\n  - id: r1\n"},
		{"items.yaml", "items:\n  - id: i2\n  - id: i2\n"},
		{"items.yaml", "items:\n  - id: i1\n"},
		{"geography.yaml", "countries:\n  - id: c2\n  - id: c2\n"},
		{"geography.yaml", "countries:\n  - id: c1\n"},
		{"geography.yaml", "cities:\n  - id: ci2\n  - id: ci2\n"},
		{"geography.yaml", "cities:\n  - id: ci1\n"},
		{"sectors.yaml", "sectors:\n  - id: sec2\n  - id: sec2\n"},
		{"sectors.yaml", "sectors:\n  - id: sec1\n"},
		{"faculties.yaml", "faculties:\n  - id: f2\n  - id: f2\n"},
		{"faculties.yaml", "faculties:\n  - id: f1\n"},
		{"careers.yaml", "careers:\n  - id: car2\n  - id: car2\n"},
		{"careers.yaml", "careers:\n  - id: car1\n"},
		{"storylets.yaml", "storylets:\n  - id: st2\n  - id: st2\n"},
		{"storylets.yaml", "storylets:\n  - id: st1\n"},
		{"mncs.yaml", "mncs:\n  - id: m2\n  - id: m2\n"},
		{"mncs.yaml", "mncs:\n  - id: m1\n"},
		{"scenarios.yaml", "scenarios:\n  - id: sc2\n  - id: sc2\n"},
		{"scenarios.yaml", "scenarios:\n  - id: sc1\n"},
		{"rituals.yaml", "rituals:\n  - id: rit2\n  - id: rit2\n"},
		{"rituals.yaml", "rituals:\n  - id: rit1\n"},
		{"collections.yaml", "collections:\n  - id: col2\n  - id: col2\n"},
		{"collections.yaml", "collections:\n  - id: col1\n"},
		{"world_earth.yaml", "unknown_field: 1\n"},
		{"religions.yaml", "unknown_field: 1\n"},
		{"tuition_tiers.yaml", "unknown_field: 1\n"},
		{"heritage.yaml", "unknown_field: 1\n"},
		{"names.yaml", "unknown_field: 1\n"},
	}
	for _, tc := range yamlErrorCases {
		mfs := fstest.MapFS{tc.file: {Data: []byte(tc.body)}}
		var tot int64
		biMap := map[string]BilateralDef{}
		var biOrd []string
		if err := mergePackGameplayYAMLs(baseBundle.Clone(), "mod_x", noOverride, mfs, ".", DefaultPackLoadLimits(), &tot, biMap, &biOrd); err == nil {
			t.Errorf("mergePackGameplayYAMLs(%s) expected error for %q", tc.file, tc.body)
		}
	}

	// sanitizePackRelativePath & validateYAMLAliasBudget & decodeStrictYAMLWithLimit guards.
	if _, err := sanitizePackRelativePath(""); err == nil {
		t.Fatal("empty relative path must fail")
	}
	if _, err := sanitizePackRelativePath(`a\b`); err == nil {
		t.Fatal("backslash relative path must fail")
	}
	if _, err := sanitizePackRelativePath("../secret"); err == nil {
		t.Fatal("traversal relative path must fail")
	}
	if err := validateYAMLAliasBudget(nil); err != nil {
		t.Fatalf("validateYAMLAliasBudget(nil) = %v", err)
	}
	// Deeply nested YAML (> maxYAMLDepth=64).
	deep := strings.Repeat("[", 70) + "1" + strings.Repeat("]", 70)
	var deepNode yaml.Node
	if err := yaml.Unmarshal([]byte(deep), &deepNode); err != nil {
		t.Fatalf("unmarshal deep yaml: %v", err)
	}
	if err := validateYAMLAliasBudget(&deepNode); err == nil {
		t.Fatal("deeply nested YAML must exceed depth budget")
	}
	// Alias bomb (> maxYAMLAliases=256).
	var bomb strings.Builder
	bomb.WriteString("a: &a 1\nb:\n")
	for i := 0; i < maxYAMLAliases+5; i++ {
		bomb.WriteString("  - *a\n")
	}
	var bombNode yaml.Node
	if err := yaml.Unmarshal([]byte(bomb.String()), &bombNode); err != nil {
		t.Fatalf("unmarshal alias bomb: %v", err)
	}
	if err := validateYAMLAliasBudget(&bombNode); err == nil {
		t.Fatal("alias bomb YAML must exceed alias budget")
	}
	// Oversized file in decodeStrictYAMLWithLimit.
	bigFS := fstest.MapFS{"big.yaml": {Data: []byte("id: big\nname: verylongname\n")}}
	var dummy PackManifest
	if err := decodeStrictYAMLWithLimit(bigFS, "big.yaml", &dummy, 5, nil); err == nil {
		t.Fatal("oversized file must fail decodeStrictYAMLWithLimit")
	}
	// loadFromSources bad id / bad engine_compat / bad dep version.
	if _, err := loadFromSources(map[string]PackSource{"": {}}, "", DefaultPackLoadLimits()); err == nil {
		t.Fatal("empty source id must fail")
	}
	if _, err := loadFromSources(map[string]PackSource{"BAD!": {}}, "", DefaultPackLoadLimits()); err == nil {
		t.Fatal("invalid source id must fail")
	}
	if _, err := loadFromSources(map[string]PackSource{"a": {ID: "a", Manifest: PackManifest{ID: "a", EngineCompat: "invalid!"}}}, "4.5.0", DefaultPackLoadLimits()); err == nil {
		t.Fatal("invalid engine_compat must fail")
	}
	if _, err := loadFromSources(map[string]PackSource{
		"a": {ID: "a", Manifest: PackManifest{ID: "a", Version: "1.0.0"}, FS: fstest.MapFS{}},
		"b": {ID: "b", Manifest: PackManifest{ID: "b", DependsOn: []PackDependency{{ID: "a", Version: "invalid!"}}}, FS: fstest.MapFS{}},
	}, "", DefaultPackLoadLimits()); err == nil {
		t.Fatal("invalid dep version constraint must fail")
	}
}
