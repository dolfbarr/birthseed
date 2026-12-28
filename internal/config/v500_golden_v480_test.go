package config_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"birthseed/internal/config"
)

// TestGoldenV480ConfigRoundTrip locks the frozen v4.8.0 config.yaml fixture (ADR-0009 entry gate).
func TestGoldenV480ConfigRoundTrip(t *testing.T) {
	t.Parallel()

	goldenDir := filepath.Join("..", "..", "testdata", "golden", "v4.8.0")
	manifestBytes, err := os.ReadFile(filepath.Join(goldenDir, "MANIFEST.json"))
	if err != nil {
		t.Fatalf("read v4.8.0 MANIFEST.json: %v", err)
	}
	var man goldenManifestDigestOnly
	if err := json.Unmarshal(manifestBytes, &man); err != nil {
		t.Fatalf("parse v4.8.0 MANIFEST.json: %v", err)
	}
	if man.ConfigSchemaVersion != config.CurrentSchemaVersion {
		t.Fatalf("manifest config_schema_version=%d want=%d", man.ConfigSchemaVersion, config.CurrentSchemaVersion)
	}

	const fixtureName = "v4.8.0_config.yaml"
	cfgPath := filepath.Join(goldenDir, fixtureName)
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read %s: %v", fixtureName, err)
	}
	want, ok := man.Fixtures[fixtureName]
	if !ok {
		t.Fatalf("MANIFEST.json missing %s", fixtureName)
	}
	sum := sha256.Sum256(raw)
	if hex.EncodeToString(sum[:]) != want.SHA256 || int64(len(raw)) != want.Bytes {
		t.Fatalf("%s digest mismatch", fixtureName)
	}

	gotCfg, st, err := config.Load(cfgPath)
	if err != nil || st != config.LoadOK {
		t.Fatalf("config.Load(%s): status=%v err=%v", fixtureName, st, err)
	}
	rtPath := filepath.Join(t.TempDir(), "rt_v480_config.yaml")
	if err := config.Save(rtPath, gotCfg); err != nil {
		t.Fatalf("config.Save: %v", err)
	}
	rtCfg, rtSt, err := config.Load(rtPath)
	if err != nil || rtSt != config.LoadOK || !reflect.DeepEqual(rtCfg, gotCfg) {
		t.Fatalf("v4.8.0 config round-trip mismatch: st=%v err=%v", rtSt, err)
	}
}
