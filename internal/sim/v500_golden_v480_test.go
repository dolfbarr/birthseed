package sim_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"birthseed/internal/kernel"
)

// TestGoldenV480CompatibilityGate8Points locks the frozen v4.8.0 golden save corpus
// (ADR-0009 entry gate) across all 8 compatibility points before any v5.0.0 WorldState mutations.
func TestGoldenV480CompatibilityGate8Points(t *testing.T) {
	t.Parallel()

	goldenDir := filepath.Join("..", "..", "testdata", "golden", "v4.8.0")
	mBytes, err := os.ReadFile(filepath.Join(goldenDir, "MANIFEST.json"))
	if err != nil {
		t.Fatalf("read v4.8.0 MANIFEST.json: %v", err)
	}
	var man goldenTestManifest
	if err := json.Unmarshal(mBytes, &man); err != nil {
		t.Fatalf("parse v4.8.0 MANIFEST.json: %v", err)
	}
	if man.SimVersion != "4.8.0" {
		t.Fatalf("expected v4.8.0 golden sim_version=4.8.0, got %q", man.SimVersion)
	}
	if man.SnapshotFormatVer != kernel.SnapshotFormatVersion {
		t.Fatalf("expected snapshot_format_version=%d, got %d", kernel.SnapshotFormatVersion, man.SnapshotFormatVer)
	}

	runGoldenCompatibilityGate8Points(t, goldenDir, "v4.8.0")
}
