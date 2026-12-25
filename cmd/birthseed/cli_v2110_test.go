package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"birthseed/internal/tui"
)

func TestV2110CommaSeparatedPackDirAndWorkshopEnvOverlays(t *testing.T) {
	dirA := t.TempDir()
	dirB := t.TempDir()
	writeMinimalOverlayPack(t, dirA, "workshop-a", "Workshop A")
	writeMinimalOverlayPack(t, dirB, "workshop-b", "Workshop B")

	// 1. Comma-separated --pack-dir loads both ordered overlays cleanly.
	var out bytes.Buffer
	code := run([]string{
		"--no-config", "--data-dir", "off", "--log-file", "off",
		"--headless-sim", "2", "--pack-dir", dirA + "," + dirB,
	}, &out, func(_ *tui.Model) error { return nil })
	if code != 0 {
		t.Fatalf("comma-separated --pack-dir failed: code=%d out=%s", code, out.String())
	}

	// 2. BIRTHSEED_WORKSHOP_DIRS env hook forwards ordered overlay directories.
	t.Setenv("BIRTHSEED_WORKSHOP_DIRS", dirA+","+dirB)
	out.Reset()
	code = run([]string{
		"--no-config", "--data-dir", "off", "--log-file", "off",
		"--headless-sim", "2",
	}, &out, func(_ *tui.Model) error { return nil })
	if code != 0 {
		t.Fatalf("BIRTHSEED_WORKSHOP_DIRS failed: code=%d out=%s", code, out.String())
	}
}

func writeMinimalOverlayPack(t *testing.T, rootDir, id, name string) {
	t.Helper()
	pDir := filepath.Join(rootDir, id)
	if err := os.MkdirAll(filepath.Join(pDir, "locale"), 0o755); err != nil {
		t.Fatalf("mkdir pack dir: %v", err)
	}
	manifest := "id: " + id + "\nname: " + name + "\nversion: 1.0.0\nengine_compat: \">=2.0.0\"\nkind: mod\ndepends_on: [modern-2026]\n"
	if err := os.WriteFile(filepath.Join(pDir, "pack.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatalf("write pack.yaml: %v", err)
	}
}
