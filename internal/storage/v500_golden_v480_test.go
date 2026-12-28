package storage_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"birthseed/internal/storage"
)

// TestGoldenV480TimelineSQLiteCompatibility locks the frozen v4.8.0 SQLite v9 timeline fixture
// (ADR-0009 entry gate) so all v5.0.0+ schema migrations preserve timelines, LCA, and chronicles.
func TestGoldenV480TimelineSQLiteCompatibility(t *testing.T) {
	t.Parallel()

	goldenDir := filepath.Join("..", "..", "testdata", "golden", "v4.8.0")
	rawManifest, err := os.ReadFile(filepath.Join(goldenDir, "MANIFEST.json"))
	if err != nil {
		t.Fatalf("read v4.8.0 MANIFEST.json: %v", err)
	}
	var man goldenTimelineManifest
	if err := json.Unmarshal(rawManifest, &man); err != nil {
		t.Fatalf("unmarshal v4.8.0 MANIFEST.json: %v", err)
	}
	if man.SQLiteSchemaVersion != 9 || man.SQLiteSchemaVersion > storage.CurrentSchemaVersion {
		t.Fatalf("v4.8.0 sqlite_schema_version=%d current=%d", man.SQLiteSchemaVersion, storage.CurrentSchemaVersion)
	}

	const fixtureName = "v4.8.0_timeline.sqlite"
	dbRaw, err := os.ReadFile(filepath.Join(goldenDir, fixtureName))
	if err != nil {
		t.Fatalf("read %s: %v", fixtureName, err)
	}
	want, ok := man.Fixtures[fixtureName]
	if !ok {
		t.Fatalf("MANIFEST.json missing %s", fixtureName)
	}
	sum := sha256.Sum256(dbRaw)
	if hex.EncodeToString(sum[:]) != want.SHA256 || int64(len(dbRaw)) != want.Bytes {
		t.Fatalf("%s checksum mismatch", fixtureName)
	}

	rootDir := t.TempDir()
	stateDir := filepath.Join(rootDir, "state")
	if err := os.MkdirAll(stateDir, 0o750); err != nil {
		t.Fatalf("mkdir state: %v", err)
	}
	if err := os.WriteFile(filepath.Join(stateDir, "timelines.sqlite"), dbRaw, 0o600); err != nil {
		t.Fatalf("copy timelines.sqlite: %v", err)
	}

	ctx := context.Background()
	store, err := storage.OpenTimelineStore(ctx, rootDir)
	if err != nil {
		t.Fatalf("OpenTimelineStore(v4.8.0): %v", err)
	}
	defer func() { _ = store.Close() }()

	if ver, vErr := store.SchemaVersion(ctx); vErr != nil || ver != storage.CurrentSchemaVersion {
		t.Fatalf("SchemaVersion=%d err=%v", ver, vErr)
	}
	timelines, err := store.ListTimelines(ctx)
	if err != nil || len(timelines) != 2 {
		t.Fatalf("ListTimelines len=%d err=%v", len(timelines), err)
	}
	forkMeta, err := store.GetTimeline(ctx, "fork-1")
	if err != nil {
		t.Fatalf("GetTimeline fork-1: %v", err)
	}
	if lcaID, lcaTick, lErr := store.FindLCA(ctx, "main", "fork-1"); lErr != nil || lcaID != "main" || lcaTick != forkMeta.ForkTick {
		t.Fatalf("FindLCA=(%s,%d) want=(main,%d) err=%v", lcaID, lcaTick, forkMeta.ForkTick, lErr)
	}
	chron, err := store.QueryChronicle(ctx, "fork-1", 0)
	if err != nil || len(chron) < 2 {
		t.Fatalf("QueryChronicle fork-1 len=%d err=%v", len(chron), err)
	}
}
