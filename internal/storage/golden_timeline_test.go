package storage_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"birthseed/internal/storage"
)

type goldenTimelineManifest struct {
	PackSimHash         string `json:"pack_sim_hash"`
	SQLiteSchemaVersion int    `json:"sqlite_schema_version"`
	Fixtures            map[string]struct {
		SHA256 string `json:"sha256"`
		Bytes  int64  `json:"bytes"`
	} `json:"fixtures"`
}

func TestGoldenV100TimelineSQLiteMigrationAndPackHashContinuation(t *testing.T) {
	t.Parallel()

	goldenDir := filepath.Join("..", "..", "testdata", "golden", "v1.0.0")
	manifestRaw, err := os.ReadFile(filepath.Join(goldenDir, "MANIFEST.json"))
	if err != nil {
		t.Fatalf("read MANIFEST.json: %v", err)
	}
	var man goldenTimelineManifest
	if err := json.Unmarshal(manifestRaw, &man); err != nil {
		t.Fatalf("parse MANIFEST.json: %v", err)
	}
	if man.SQLiteSchemaVersion != storage.CurrentSchemaVersion {
		t.Fatalf("manifest sqlite_schema_version=%d want=%d", man.SQLiteSchemaVersion, storage.CurrentSchemaVersion)
	}

	dbSrc := filepath.Join(goldenDir, "v1.0.0_timeline.sqlite")
	dbRaw, err := os.ReadFile(dbSrc)
	if err != nil {
		t.Fatalf("read v1.0.0_timeline.sqlite: %v", err)
	}
	sum := sha256.Sum256(dbRaw)
	gotDigest := hex.EncodeToString(sum[:])
	want, ok := man.Fixtures["v1.0.0_timeline.sqlite"]
	if !ok {
		t.Fatal("MANIFEST.json missing v1.0.0_timeline.sqlite")
	}
	if gotDigest != want.SHA256 || int64(len(dbRaw)) != want.Bytes {
		t.Fatalf("v1.0.0_timeline.sqlite digest mismatch: got (%s, %d), want (%s, %d)", gotDigest, len(dbRaw), want.SHA256, want.Bytes)
	}

	// Copy frozen SQLite file into an isolated temp store root.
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
		t.Fatalf("OpenTimelineStore(v1.0.0): %v", err)
	}
	defer func() { _ = store.Close() }()

	if ver, err := store.SchemaVersion(ctx); err != nil || ver != storage.CurrentSchemaVersion {
		t.Fatalf("SchemaVersion=%d err=%v", ver, err)
	}
	timelines, err := store.ListTimelines(ctx)
	if err != nil || len(timelines) != 2 {
		t.Fatalf("ListTimelines=%d err=%v", len(timelines), err)
	}
	forkMeta, err := store.GetTimeline(ctx, "fork-1")
	if err != nil {
		t.Fatalf("GetTimeline fork-1: %v", err)
	}
	lcaID, lcaTick, err := store.FindLCA(ctx, "main", "fork-1")
	if err != nil || lcaID != "main" || lcaTick != forkMeta.ForkTick {
		t.Fatalf("FindLCA=(%s,%d) want=(main,%d) err=%v", lcaID, lcaTick, forkMeta.ForkTick, err)
	}

	chron, err := store.QueryChronicle(ctx, "fork-1", 0)
	if err != nil || len(chron) < 2 {
		t.Fatalf("QueryChronicle fork-1 len=%d err=%v", len(chron), err)
	}
	actorID := chron[len(chron)-1].ActorID
	if actorID == 0 {
		t.Fatalf("expected non-zero actor_id on last fork-1 chronicle row, got %+v", chron[len(chron)-1])
	}
	actorChron, err := store.QueryActorChronicle(ctx, "fork-1", actorID, 0)
	if err != nil || len(actorChron) != len(chron) {
		t.Fatalf("QueryActorChronicle should return actor+world rows (%d vs %d), err=%v", len(actorChron), len(chron), err)
	}
	pts, err := store.QueryTelemetry(ctx, "fork-1", actorID, "nw_usd")
	if err != nil || len(pts) < 2 {
		t.Fatalf("QueryTelemetry len=%d err=%v", len(pts), err)
	}
	if _, _, kfSeq, err := store.LoadNearestKeyframe(ctx, "fork-1", forkMeta.HeadTick); err != nil || kfSeq != forkMeta.HeadSeq {
		t.Fatalf("LoadNearestKeyframe head mismatch: kfSeq=%d headSeq=%d err=%v", kfSeq, forkMeta.HeadSeq, err)
	}

	// Safe Keyframe Continuation: 0 commands after headSeq across a new PackSimHash must SUCCEED.
	cmdsAfterHead, err := store.LoadCommandsAfter(ctx, "fork-1", forkMeta.HeadSeq, "upgraded-v1.1.0-pack-hash")
	if err != nil || len(cmdsAfterHead) != 0 {
		t.Fatalf("expected 0-command continuation across pack hash change to succeed cleanly, got len=%d err=%v", len(cmdsAfterHead), err)
	}

	// Mid-stream replay with pending commands across mismatched PackSimHash MUST fail with ErrPackHashMismatch.
	if _, err := store.LoadCommandsAfter(ctx, "fork-1", 0, "upgraded-v1.1.0-pack-hash"); !errors.Is(err, storage.ErrPackHashMismatch) {
		t.Fatalf("expected ErrPackHashMismatch when replaying commands under wrong pack hash, got %v", err)
	}
	cmdsValid, err := store.LoadCommandsAfter(ctx, "fork-1", 0, man.PackSimHash)
	if err != nil || len(cmdsValid) != 2 {
		t.Fatalf("expected 2 commands under matching pack hash, got %d err=%v", len(cmdsValid), err)
	}
}
