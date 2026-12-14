package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestGenGoldenRunToTempDirAndErrorPaths(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	if err := run([]string{"-unknown-flag"}, &buf); err == nil {
		t.Fatal("expected error for unknown flag")
	}

	outDir := t.TempDir()
	buf.Reset()
	if err := run([]string{"-out", outDir, "-commit", "testsha"}, &buf); err != nil {
		t.Fatalf("run(-out %s): %v\noutput:\n%s", outDir, err, buf.String())
	}

	expectedFiles := []string{
		"MANIFEST.json",
		"v1.0.0_fresh_newborn.json.gz",
		"v1.0.0_mid_career_family.json.gz",
		"v1.0.0_uhnw_founder_syndicate_civic.json.gz",
		"v1.0.0_dynasty_3gen_heirlooms.json.gz",
		"v1.0.0_item_v1_upcast.json.gz",
		"v1.0.0_timeline.sqlite",
		"v1.0.0_config.yaml",
	}
	for _, fn := range expectedFiles {
		st, statErr := os.Stat(filepath.Join(outDir, fn))
		if statErr != nil || st.Size() == 0 {
			t.Fatalf("missing or empty generated fixture %s: err=%v", fn, statErr)
		}
	}

	rawManifest, err := os.ReadFile(filepath.Join(outDir, "MANIFEST.json"))
	if err != nil {
		t.Fatalf("read MANIFEST.json: %v", err)
	}
	var manifest goldenManifest
	if err := json.Unmarshal(rawManifest, &manifest); err != nil {
		t.Fatalf("unmarshal MANIFEST.json: %v", err)
	}
	if manifest.GitCommit != "testsha" || len(manifest.Fixtures) != 7 || len(manifest.Snapshots) != 5 {
		t.Fatalf("unexpected manifest summary: commit=%q fixtures=%d snapshots=%d",
			manifest.GitCommit, len(manifest.Fixtures), len(manifest.Snapshots))
	}
}
