package packs_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/packs"
)

func TestAUD15RulesetPathTraversalAndYAMLAliasBombRejected(t *testing.T) {
	t.Parallel()

	// 1. Ruleset "../escape.yaml" traversal must be rejected with ErrPathEscape.
	root1 := t.TempDir()
	packDir1 := filepath.Join(root1, "evil-ruleset")
	if err := os.MkdirAll(packDir1, 0o755); err != nil {
		t.Fatalf("mkdir packDir1: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root1, "escape.yaml"), []byte("base_epoch_year: 2100\n"), 0o644); err != nil {
		t.Fatalf("write escape.yaml: %v", err)
	}
	manifest1 := "id: evil-ruleset\nversion: 1.0.0\nkind: mod\ndepends_on: [modern-2026]\nruleset: ../escape.yaml\n"
	if err := os.WriteFile(filepath.Join(packDir1, "pack.yaml"), []byte(manifest1), 0o644); err != nil {
		t.Fatalf("write pack.yaml: %v", err)
	}
	_, err := packs.LoadLayered(packs.LoadOptions{PackDirs: []string{root1}})
	if err == nil || !errors.Is(err, packs.ErrPathEscape) {
		t.Fatalf("expected ErrPathEscape for ../ ruleset traversal, got: %v", err)
	}

	// 2. YAML alias bomb (> 256 alias references) must be rejected cleanly without OOM.
	root2 := t.TempDir()
	packDir2 := filepath.Join(root2, "alias-bomb")
	if err := os.MkdirAll(filepath.Join(packDir2, "locale"), 0o755); err != nil {
		t.Fatalf("mkdir packDir2: %v", err)
	}
	manifest2 := "id: alias-bomb\nversion: 1.0.0\nkind: mod\ndepends_on: [modern-2026]\n"
	if err := os.WriteFile(filepath.Join(packDir2, "pack.yaml"), []byte(manifest2), 0o644); err != nil {
		t.Fatalf("write pack.yaml: %v", err)
	}
	var bomb strings.Builder
	bomb.WriteString("strings:\n  a0: &a0\n    text: \"boom\"\n")
	for i := 1; i <= 300; i++ {
		bomb.WriteString("  k")
		bomb.WriteString(strings.Repeat("x", 1))
		bomb.WriteString(string(rune('0'+(i/100)%10)) + string(rune('0'+(i/10)%10)) + string(rune('0'+i%10)))
		bomb.WriteString(": *a0\n")
	}
	if err := os.WriteFile(filepath.Join(packDir2, "locale", "en.yaml"), []byte(bomb.String()), 0o644); err != nil {
		t.Fatalf("write alias bomb yaml: %v", err)
	}
	_, err = packs.LoadLayered(packs.LoadOptions{PackDirs: []string{root2}})
	if err == nil || !strings.Contains(err.Error(), "alias") {
		t.Fatalf("expected YAML alias bomb rejection, got: %v", err)
	}
}
