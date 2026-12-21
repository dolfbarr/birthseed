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

type goldenManifestDigestOnly struct {
	ConfigSchemaVersion int `json:"config_schema_version"`
	Fixtures            map[string]struct {
		SHA256 string `json:"sha256"`
		Bytes  int64  `json:"bytes"`
	} `json:"fixtures"`
}

func TestGoldenV100ConfigRoundTripAndFutureSchemaGuard(t *testing.T) {
	t.Parallel()

	goldenDir := filepath.Join("..", "..", "testdata", "golden", "v1.0.0")
	manifestBytes, err := os.ReadFile(filepath.Join(goldenDir, "MANIFEST.json"))
	if err != nil {
		t.Fatalf("read MANIFEST.json: %v", err)
	}
	var man goldenManifestDigestOnly
	if err := json.Unmarshal(manifestBytes, &man); err != nil {
		t.Fatalf("parse MANIFEST.json: %v", err)
	}
	if man.ConfigSchemaVersion != config.CurrentSchemaVersion {
		t.Fatalf("manifest config_schema_version=%d want=%d", man.ConfigSchemaVersion, config.CurrentSchemaVersion)
	}

	cfgPath := filepath.Join(goldenDir, "v1.0.0_config.yaml")
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read v1.0.0_config.yaml: %v", err)
	}
	sum := sha256.Sum256(raw)
	gotDigest := hex.EncodeToString(sum[:])
	want, ok := man.Fixtures["v1.0.0_config.yaml"]
	if !ok {
		t.Fatal("MANIFEST.json missing v1.0.0_config.yaml entry")
	}
	if gotDigest != want.SHA256 || int64(len(raw)) != want.Bytes {
		t.Fatalf("v1.0.0_config.yaml digest mismatch: got (%s, %d), want (%s, %d)", gotDigest, len(raw), want.SHA256, want.Bytes)
	}

	gotCfg, st, err := config.Load(cfgPath)
	if err != nil || st != config.LoadOK {
		t.Fatalf("config.Load(v1.0.0_config.yaml): status=%v err=%v", st, err)
	}
	if gotCfg.Language != "ru" || gotCfg.DisplayCurrency != "eur" ||
		gotCfg.AutoInvestMode != "index" || gotCfg.AutopilotMilestoneMode != "custom" ||
		gotCfg.PronounPolicy != "historical" || !gotCfg.NerdFonts || !gotCfg.ProMarketsMode {
		t.Fatalf("unexpected golden config values: %+v", gotCfg)
	}
	if gotCfg.AutopilotMilestones.UniversityGraduation || !gotCfg.AutopilotMilestones.DeathOrHeirSelection {
		t.Fatalf("unexpected custom milestones in golden config: %+v", gotCfg.AutopilotMilestones)
	}

	// Round-trip save -> load in TempDir must preserve exact equality.
	rtPath := filepath.Join(t.TempDir(), "rt_config.yaml")
	if err := config.Save(rtPath, gotCfg); err != nil {
		t.Fatalf("config.Save: %v", err)
	}
	rtCfg, rtSt, err := config.Load(rtPath)
	if err != nil || rtSt != config.LoadOK || !reflect.DeepEqual(rtCfg, gotCfg) {
		t.Fatalf("round-trip mismatch: st=%v err=%v got=%+v want=%+v", rtSt, err, rtCfg, gotCfg)
	}

	// Future schema_version > CurrentSchemaVersion must return LoadNewerSchema and leave disk file untouched.
	futurePath := filepath.Join(t.TempDir(), "future.yaml")
	futureBody := "schema_version: 99\nlanguage: ru\nauto_invest_mode: index\n"
	if err := os.WriteFile(futurePath, []byte(futureBody), 0o600); err != nil {
		t.Fatalf("write future config: %v", err)
	}
	futCfg, futSt, futErr := config.Load(futurePath)
	if futErr == nil || futSt != config.LoadNewerSchema {
		t.Fatalf("expected LoadNewerSchema with error, got st=%v err=%v", futSt, futErr)
	}
	if futCfg.Language != "ru" || futCfg.AutoInvestMode != "index" {
		t.Fatalf("expected known fields preserved on future-schema load, got %+v", futCfg)
	}
	afterFutureRaw, err := os.ReadFile(futurePath)
	if err != nil || string(afterFutureRaw) != futureBody {
		t.Fatalf("future config file was mutated on disk: %q", string(afterFutureRaw))
	}
}
