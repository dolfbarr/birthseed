package packs_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"birthseed/packs"
)

func TestV200StarterExamplePacksLoadAndValidate(t *testing.T) {
	t.Parallel()

	baseModern, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}

	// 1. Gameplay mod starter layered on modern-2026.
	modDir := filepath.Join("..", "examples", "packs", "mod-starter")
	modBundle, err := packs.LoadLayered(packs.LoadOptions{
		PackDirs:      []string{modDir},
		EngineVersion: "2.0.0",
	})
	if err != nil {
		t.Fatalf("LoadLayered(mod-starter): %v", err)
	}
	if err := packs.Check(modBundle); err != nil {
		t.Fatalf("Check(mod-starter): %v", err)
	}
	if _, ok := modBundle.ItemDef("mod:item:ergonomic_desk"); !ok {
		t.Fatalf("expected mod:item:ergonomic_desk in merged bundle")
	}
	if modBundle.SimPackHash() == baseModern.SimPackHash() {
		t.Fatalf("expected gameplay mod to change SimPackHash")
	}

	// 2. Pure locale starter pack MUST preserve SimPackHash bit-for-bit while changing LocaleHash.
	locDir := filepath.Join("..", "examples", "packs", "locale-de-starter")
	locBundle, err := packs.LoadLayered(packs.LoadOptions{
		PackDirs:      []string{locDir},
		EngineVersion: "2.0.0",
	})
	if err != nil {
		t.Fatalf("LoadLayered(locale-de-starter): %v", err)
	}
	if err := packs.Check(locBundle); err != nil {
		t.Fatalf("Check(locale-de-starter): %v", err)
	}
	if locBundle.SimPackHash() != baseModern.SimPackHash() {
		t.Fatalf("locale pack mutated SimPackHash: got %s want %s", locBundle.SimPackHash(), baseModern.SimPackHash())
	}
	if locBundle.LocaleHash() == baseModern.LocaleHash() {
		t.Fatalf("expected locale pack to update LocaleHash")
	}
	if !slices.Contains(locBundle.Languages(), "de") {
		t.Fatalf("expected 'de' in bundle languages, got %v", locBundle.Languages())
	}

	// 3. Standalone Sci-Fi scenario pack depending only on core (Tier 1 universal packcheck).
	sciDir := filepath.Join("..", "examples", "packs", "scifi-sol-starter")
	sciBundle, err := packs.LoadLayered(packs.LoadOptions{
		PackDirs:      []string{sciDir},
		EngineVersion: "2.0.0",
	})
	if err != nil {
		t.Fatalf("LoadLayered(scifi-sol-starter): %v", err)
	}
	if err := packs.Check(sciBundle); err != nil {
		t.Fatalf("Check(scifi-sol-starter): %v", err)
	}
	if sciBundle.HasPack("modern-2026") {
		t.Fatalf("standalone scenario must not pull in modern-2026")
	}
	if sciBundle.EffectiveReserveCurrency() != "credits" {
		t.Fatalf("expected credits reserve currency, got %s", sciBundle.EffectiveReserveCurrency())
	}
	if sciBundle.EffectiveReserveAnchorISO3() != "SOL" {
		t.Fatalf("expected SOL reserve anchor, got %s", sciBundle.EffectiveReserveAnchorISO3())
	}
	if !sciBundle.DisableDefaultEarth || sciBundle.Ruleset() == nil {
		t.Fatalf("expected DisableDefaultEarth=true and non-nil Ruleset")
	}
	cloned := sciBundle.Clone()
	if cloned.EffectiveReserveCurrency() != "credits" || cloned.Ruleset() == nil {
		t.Fatalf("Clone lost ruleset or reserve currency")
	}
}

func TestV200ModSDKSecurityOverridesTombstonesAndLimits(t *testing.T) {
	t.Parallel()

	// 1. Symlink escape outside pack root rejected by os.OpenRoot jail.
	outsideDir := t.TempDir()
	secretFile := filepath.Join(outsideDir, "secret.yaml")
	if err := os.WriteFile(secretFile, []byte("strings:\n  a:\n    text: 'escaped'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	jailDir := t.TempDir()
	writeFile(t, filepath.Join(jailDir, "pack.yaml"), "id: escape-mod\nmanifest_version: 2\nversion: '1.0.0'\nkind: locale\ndepends_on: [core]\n")
	if err := os.MkdirAll(filepath.Join(jailDir, "locale"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secretFile, filepath.Join(jailDir, "locale", "en.yaml")); err != nil {
		t.Fatal(err)
	}
	if _, err := packs.LoadLayered(packs.LoadOptions{PackDirs: []string{jailDir}}); err == nil {
		t.Fatalf("expected symlink escape outside pack root to fail")
	}

	// 2. Shadowing embedded pack forbidden unless AllowBuiltinOverride=true.
	shadowDir := t.TempDir()
	writeFile(t, filepath.Join(shadowDir, "pack.yaml"), "id: modern-2026\nmanifest_version: 2\nversion: '1.0.0'\nkind: scenario\ndepends_on: [core]\n")
	if _, err := packs.LoadLayered(packs.LoadOptions{PackDirs: []string{shadowDir}}); !errors.Is(err, packs.ErrBuiltinOverrideForbidden) {
		t.Fatalf("expected ErrBuiltinOverrideForbidden, got %v", err)
	}

	// 3. Locale pack shipping gameplay file is rejected.
	badLocDir := t.TempDir()
	writeFile(t, filepath.Join(badLocDir, "pack.yaml"), "id: bad-locale\nmanifest_version: 2\nversion: '1.0.0'\nkind: locale\ndepends_on: [core]\n")
	writeFile(t, filepath.Join(badLocDir, "items.yaml"), "items: []\n")
	if _, err := packs.LoadLayered(packs.LoadOptions{PackDirs: []string{badLocDir}}); !errors.Is(err, packs.ErrLocalePackGameplayFile) {
		t.Fatalf("expected ErrLocalePackGameplayFile, got %v", err)
	}

	// 4. EngineCompat & DependsOn SemVer constraint enforcement.
	compatDir := t.TempDir()
	writeFile(t, filepath.Join(compatDir, "pack.yaml"), "id: future-mod\nmanifest_version: 2\nversion: '1.0.0'\nkind: mod\nengine_compat: '>=9.0.0'\ndepends_on:\n  - id: modern-2026\n    version: '>=1.0.0'\n")
	if _, err := packs.LoadLayered(packs.LoadOptions{PackDirs: []string{compatDir}, EngineVersion: "2.0.0"}); err == nil || !strings.Contains(err.Error(), "requires engine") {
		t.Fatalf("expected engine_compat rejection, got %v", err)
	}
	depMismatchDir := t.TempDir()
	writeFile(t, filepath.Join(depMismatchDir, "pack.yaml"), "id: dep-mismatch\nmanifest_version: 2\nversion: '1.0.0'\nkind: mod\ndepends_on:\n  - id: modern-2026\n    version: '>=5.0.0'\n")
	if _, err := packs.LoadLayered(packs.LoadOptions{PackDirs: []string{depMismatchDir}, EngineVersion: "2.0.0"}); err == nil || !strings.Contains(err.Error(), "requires modern-2026") {
		t.Fatalf("expected depends_on version rejection, got %v", err)
	}

	// 5. Tombstone removal + merge_policy enforcement + multi-pack container directory scan.
	multiRoot := t.TempDir()
	writeFile(t, filepath.Join(multiRoot, "tomb-mod", "pack.yaml"), "id: tomb-mod\nmanifest_version: 2\nversion: '1.0.0'\nkind: mod\ndepends_on: [modern-2026]\ntombstones:\n  scenarios: ['modern:scenario:immigrant_founder']\n")
	tombBundle, err := packs.LoadLayered(packs.LoadOptions{PackDirs: []string{multiRoot}, PackIDs: []string{"tomb-mod"}})
	if err != nil {
		t.Fatalf("LoadLayered(tomb-mod): %v", err)
	}
	if _, stillThere := tombBundle.Scenarios["modern:scenario:immigrant_founder"]; stillThere {
		t.Fatalf("expected tombstoned scenario to be removed")
	}

	// 6. merge_policy denying override of items.
	denyDir := t.TempDir()
	writeFile(t, filepath.Join(denyDir, "pack.yaml"), "id: deny-mod\nmanifest_version: 2\nversion: '1.0.0'\nkind: mod\ndepends_on: [modern-2026]\nmerge_policy:\n  allow_override: [sectors]\n")
	writeFile(t, filepath.Join(denyDir, "items.yaml"), "items:\n  - id: 'used_laptop'\n    name_key: 'modern.item.used_laptop'\n    category: gear\n    base_price: 50000\n")
	if _, err := packs.LoadLayered(packs.LoadOptions{PackDirs: []string{denyDir}}); err == nil || !strings.Contains(err.Error(), "merge_policy") {
		t.Fatalf("expected merge_policy denial, got %v", err)
	}

	// 7. CJK width budget check on locale overlay + CheckDiagnostics JSON payload.
	cjkDir := t.TempDir()
	writeFile(t, filepath.Join(cjkDir, "pack.yaml"), "id: ja-wide\nmanifest_version: 2\nversion: '1.0.0'\nkind: locale\nlanguages: [ja]\ndepends_on: [modern-2026]\n")
	writeFile(t, filepath.Join(cjkDir, "locale", "ja.yaml"), "strings:\n  hud.cash:\n    text: '所持現金残高'\n") // 6 full-width chars = 12 cells > MaxHUDLabelCells (8)
	cjkBundle, err := packs.LoadLayered(packs.LoadOptions{PackDirs: []string{cjkDir}})
	if err != nil {
		t.Fatalf("LoadLayered(ja-wide): %v", err)
	}
	diags := packs.CheckDiagnostics(cjkBundle, packs.CheckOptions{})
	if len(diags) == 0 || !strings.Contains(diags[0].Message, "exceeds hud.* budget") {
		t.Fatalf("expected CJK width budget violation diagnostic, got %+v", diags)
	}

	// 8. Reserve currency FX != 1.0 failure in Tier 1 check.
	badResDir := t.TempDir()
	writeFile(t, filepath.Join(badResDir, "pack.yaml"), "id: bad-res\nmanifest_version: 2\nversion: '1.0.0'\nkind: scenario\ndepends_on: [core]\nreserve_currency: credits\n")
	writeFile(t, filepath.Join(badResDir, "resources.yaml"), "resources:\n  - id: credits\n    name: Credits\n    symbol: '¤'\n    kind: currency\n    base_fx: 2.0\n")
	badResBundle, err := packs.LoadLayered(packs.LoadOptions{PackDirs: []string{badResDir}})
	if err != nil {
		t.Fatalf("LoadLayered(bad-res): %v", err)
	}
	if err := packs.Check(badResBundle); err == nil || !strings.Contains(err.Error(), "base_fx=1.0") {
		t.Fatalf("expected reserve_currency base_fx=1.0 error, got %v", err)
	}

	// 9. All 6 PackLoadLimits security quotas enforcement.
	// 9a. MaxPacks.
	if _, err := packs.LoadLayered(packs.LoadOptions{
		PackDirs: []string{filepath.Join("..", "examples", "packs", "mod-starter")},
		Limits:   packs.PackLoadLimits{MaxPacks: 2},
	}); err == nil || !strings.Contains(err.Error(), "exceeds limit") {
		t.Fatalf("expected MaxPacks limit error, got %v", err)
	}

	// 9b. MaxDependencyDepth.
	depRoot := t.TempDir()
	p1 := filepath.Join(depRoot, "dep-p1")
	p2 := filepath.Join(depRoot, "dep-p2")
	writeFile(t, filepath.Join(p1, "pack.yaml"), "id: dep-p1\nmanifest_version: 2\nversion: '1.0.0'\nkind: mod\ndepends_on: [modern-2026]\n")
	writeFile(t, filepath.Join(p2, "pack.yaml"), "id: dep-p2\nmanifest_version: 2\nversion: '1.0.0'\nkind: mod\ndepends_on: [dep-p1]\n")
	if _, err := packs.LoadLayered(packs.LoadOptions{
		PackDirs: []string{p1, p2},
		PackIDs:  []string{"dep-p2"},
		Limits:   packs.PackLoadLimits{MaxDependencyDepth: 1},
	}); err == nil || !strings.Contains(err.Error(), "dependency depth") {
		t.Fatalf("expected MaxDependencyDepth limit error, got %v", err)
	}

	// 9c. MaxSingleFileBytes.
	bigFileDir := t.TempDir()
	writeFile(t, filepath.Join(bigFileDir, "pack.yaml"), "id: big-file\nmanifest_version: 2\nversion: '1.0.0'\nkind: mod\ndepends_on: [modern-2026]\n")
	writeFile(t, filepath.Join(bigFileDir, "items.yaml"), "items:\n  - id: big:item:a\n    name_key: 'a'\n    category: gear\n    base_price: 100\n# "+strings.Repeat("x", 256)+"\n")
	if _, err := packs.LoadLayered(packs.LoadOptions{
		PackDirs: []string{bigFileDir},
		Limits:   packs.PackLoadLimits{MaxSingleFileBytes: 128},
	}); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("expected MaxSingleFileBytes limit error, got %v", err)
	}

	// 9d. MaxTotalBundleBytes (each file <= MaxSingleFileBytes, combined > MaxTotalBundleBytes).
	totalDir := t.TempDir()
	writeFile(t, filepath.Join(totalDir, "pack.yaml"), "id: total-cap\nmanifest_version: 2\nversion: '1.0.0'\nkind: mod\ndepends_on: [modern-2026]\n")
	writeFile(t, filepath.Join(totalDir, "items.yaml"), "items:\n  - id: tot:item:a\n    name_key: 'tot.a'\n    category: gear\n    base_price: 100\n")
	writeFile(t, filepath.Join(totalDir, "locale", "en.yaml"), "strings:\n  tot.a:\n    text: '"+strings.Repeat("a", 120)+"'\n")
	if _, err := packs.LoadLayered(packs.LoadOptions{
		PackDirs: []string{totalDir},
		Limits:   packs.PackLoadLimits{MaxSingleFileBytes: 4096, MaxTotalBundleBytes: 180},
	}); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("expected MaxTotalBundleBytes limit error, got %v", err)
	}

	// 9e. MaxWorldDataBytes + path traversal escape rejection.
	wdDir := t.TempDir()
	writeFile(t, filepath.Join(wdDir, "pack.yaml"), "id: wd-big\nmanifest_version: 2\nversion: '1.0.0'\nkind: mod\ndepends_on: [modern-2026]\nworlddata:\n  sqlite_path: world.sqlite\n")
	writeFile(t, filepath.Join(wdDir, "world.sqlite"), strings.Repeat("Z", 128))
	if _, err := packs.LoadLayered(packs.LoadOptions{
		PackDirs: []string{wdDir},
		Limits:   packs.PackLoadLimits{MaxWorldDataBytes: 64},
	}); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("expected MaxWorldDataBytes limit error, got %v", err)
	}
	wdEscDir := t.TempDir()
	writeFile(t, filepath.Join(wdEscDir, "pack.yaml"), "id: wd-esc\nmanifest_version: 2\nversion: '1.0.0'\nkind: mod\ndepends_on: [modern-2026]\nworlddata:\n  sqlite_path: ../escape.sqlite\n")
	if _, err := packs.LoadLayered(packs.LoadOptions{PackDirs: []string{wdEscDir}}); err == nil {
		t.Fatal("expected worlddata ../ path traversal rejection")
	}

	// 9f. MaxEntriesPerCollection.
	entriesDir := t.TempDir()
	writeFile(t, filepath.Join(entriesDir, "pack.yaml"), "id: many-entries\nmanifest_version: 2\nversion: '1.0.0'\nkind: scenario\ndepends_on: [core]\n")
	writeFile(t, filepath.Join(entriesDir, "items.yaml"), "items:\n  - id: me:1\n    name_key: 'a'\n    category: gear\n    base_price: 100\n  - id: me:2\n    name_key: 'b'\n    category: gear\n    base_price: 100\n  - id: me:3\n    name_key: 'c'\n    category: gear\n    base_price: 100\n")
	if _, err := packs.LoadLayered(packs.LoadOptions{
		PackDirs: []string{entriesDir},
		Limits:   packs.PackLoadLimits{MaxEntriesPerCollection: 2},
	}); err == nil || !strings.Contains(err.Error(), "exceed cap") {
		t.Fatalf("expected MaxEntriesPerCollection limit error, got %v", err)
	}
}

func writeFile(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
