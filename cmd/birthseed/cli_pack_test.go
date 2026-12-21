package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestV240PackInitCLIAllKinds(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	for _, tc := range []struct {
		kind string
		id   string
	}{
		{"mod", "cli-mod-one"},
		{"locale", "cli-loc-fr"},
		{"scenario", "cli-scen-one"},
	} {
		dst := filepath.Join(tmp, tc.id)
		var out bytes.Buffer
		code := runPackCLI([]string{"init", "--id", tc.id, "--kind", tc.kind, "--dir", dst, "--lang", "fr"}, &out)
		if code != 0 {
			t.Fatalf("runPackCLI(init %s) exit %d, want 0\nout:\n%s", tc.kind, code, out.String())
		}
		if _, err := os.Stat(filepath.Join(dst, "pack.yaml")); err != nil {
			t.Fatalf("expected pack.yaml at %s: %v", dst, err)
		}
		if tc.kind == "mod" || tc.kind == "locale" {
			var chkOut bytes.Buffer
			chk := runPackCLI([]string{"check", "--packs", "core,modern-2026," + tc.id, tmp}, &chkOut)
			if chk != 0 {
				t.Fatalf("runPackCLI(check %s) exit %d, want 0\nout:\n%s", tc.id, chk, chkOut.String())
			}
		}
	}
}
