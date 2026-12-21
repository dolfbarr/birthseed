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
	if man.SQLiteSchemaVersion > storage.CurrentSchemaVersion || man.SQLiteSchemaVersion != 2 {
		t.Fatalf("manifest sqlite_schema_version=%d current=%d", man.SQLiteSchemaVersion, storage.CurrentSchemaVersion)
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

	// Verify v2 -> v3 defaults on pre-existing golden timelines.
	if forkMeta.IsIronman || forkMeta.ScenarioID != "" || forkMeta.QuickStartPreset != "" || forkMeta.WorldEpochYear != 2026 {
		t.Fatalf("unexpected v2->v3 migrated timeline metadata: %+v", forkMeta)
	}

	// Verify Ironman fork & rewind guards + Hall of Fame CRUD on migrated v3 DB.
	ironMeta := storage.TimelineMeta{
		ID:               "iron-1",
		Name:             "Ironman Run",
		Seed:             77,
		PackSimHash:      man.PackSimHash,
		Packs:            []string{"core", "modern-2026"},
		HeadTick:         24,
		HeadSeq:          10,
		IsIronman:        true,
		ScenarioID:       "refugee_to_founder",
		QuickStartPreset: "age25_early_career",
		WorldEpochYear:   2070,
	}
	if err := store.CreateTimeline(ctx, ironMeta, []byte(`{"v":3}`)); err != nil {
		t.Fatalf("CreateTimeline(iron-1): %v", err)
	}
	if _, err := store.ForkTimeline(ctx, "iron-1", "iron-fork", "Bad", 24, 10, 0, []byte(`{}`)); !errors.Is(err, storage.ErrIronmanForkForbidden) {
		t.Fatalf("expected ErrIronmanForkForbidden, got %v", err)
	}
	if _, _, _, err := store.LoadTimelineKeyframeForResume(ctx, "iron-1", 12); !errors.Is(err, storage.ErrIronmanRewindForbidden) {
		t.Fatalf("expected ErrIronmanRewindForbidden, got %v", err)
	}
	if _, _, _, err := store.LoadTimelineKeyframeForResume(ctx, "iron-1", 24); err != nil {
		t.Fatalf("expected head resume allowed on iron-1, got %v", err)
	}

	hofRec := storage.HallOfFameRecord{
		TimelineID:        "iron-1",
		ActorEntityID:     101,
		FullNameEN:        "Tariq Al-Mansoor",
		FullNameRU:        "Тарик Аль-Мансур",
		BirthCountryISO3:  "SYR",
		BirthCityDefID:    "modern:city:berlin",
		FinalCountryISO3:  "DEU",
		FinalCityDefID:    "modern:city:berlin",
		BirthYear:         2001,
		EndYear:           2041,
		AgeYears:          40,
		Outcome:           "scenario_won",
		LaunchMode:        "scenario",
		ScenarioID:        "refugee_to_founder",
		ScenarioMedal:     "gold",
		IsIronman:         true,
		VerifiedIronman:   true,
		Seed:              77,
		DynastyGeneration: 2,
		FinalNetWorthUSD:  150_000_000,
		PeakNetWorthUSD:   180_000_000,
		WorldSnapshotTick: 24,
	}
	if err := store.UpsertHallOfFame(ctx, hofRec); err != nil {
		t.Fatalf("UpsertHallOfFame: %v", err)
	}
	// Idempotent upsert preserving best medal / peak NW.
	hofRec.ScenarioMedal = "bronze"
	hofRec.PeakNetWorthUSD = 90_000_000
	if err := store.UpsertHallOfFame(ctx, hofRec); err != nil {
		t.Fatalf("UpsertHallOfFame update: %v", err)
	}
	for _, fm := range []string{"all", "ironman", "scenarios", "dynasties"} {
		for _, sb := range []string{"recent", "net_worth", "age", "generation", "medal"} {
			rows, err := store.QueryHallOfFame(ctx, storage.HallOfFameFilter{FilterMode: fm, SortBy: sb})
			if err != nil || len(rows) != 1 {
				t.Fatalf("QueryHallOfFame(%s,%s): len=%d err=%v", fm, sb, len(rows), err)
			}
			if rows[0].ScenarioMedal != "gold" || rows[0].PeakNetWorthUSD != 180_000_000 || !rows[0].VerifiedIronman {
				t.Fatalf("HallOfFame upsert did not retain best medal/peakNW: %+v", rows[0])
			}
		}
	}
	gotHOF, err := store.GetHallOfFameEntry(ctx, "hof_iron-1_101")
	if err != nil || gotHOF.FullNameEN != "Tariq Al-Mansoor" {
		t.Fatalf("GetHallOfFameEntry: got=%+v err=%v", gotHOF, err)
	}
	if _, err := store.GetHallOfFameEntry(ctx, "missing"); !errors.Is(err, storage.ErrHallOfFameNotFound) {
		t.Fatalf("expected ErrHallOfFameNotFound, got %v", err)
	}
}

func TestGoldenV200TimelineSQLiteMigration(t *testing.T) {
	t.Parallel()

	goldenDir := filepath.Join("..", "..", "testdata", "golden", "v2.0.0")
	manifestRaw, err := os.ReadFile(filepath.Join(goldenDir, "MANIFEST.json"))
	if err != nil {
		t.Fatalf("read v2.0.0 MANIFEST.json: %v", err)
	}
	var man goldenTimelineManifest
	if err := json.Unmarshal(manifestRaw, &man); err != nil {
		t.Fatalf("parse v2.0.0 MANIFEST.json: %v", err)
	}
	if man.SQLiteSchemaVersion > storage.CurrentSchemaVersion {
		t.Fatalf("manifest sqlite_schema_version=%d > current=%d", man.SQLiteSchemaVersion, storage.CurrentSchemaVersion)
	}

	dbRaw, err := os.ReadFile(filepath.Join(goldenDir, "v2.0.0_timeline.sqlite"))
	if err != nil {
		t.Fatalf("read v2.0.0_timeline.sqlite: %v", err)
	}
	sum := sha256.Sum256(dbRaw)
	gotDigest := hex.EncodeToString(sum[:])
	want, ok := man.Fixtures["v2.0.0_timeline.sqlite"]
	if !ok {
		t.Fatal("v2.0.0 MANIFEST.json missing v2.0.0_timeline.sqlite")
	}
	if gotDigest != want.SHA256 || int64(len(dbRaw)) != want.Bytes {
		t.Fatalf("v2.0.0_timeline.sqlite digest mismatch: got (%s, %d), want (%s, %d)", gotDigest, len(dbRaw), want.SHA256, want.Bytes)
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
		t.Fatalf("OpenTimelineStore(v2.0.0): %v", err)
	}
	defer func() { _ = store.Close() }()

	if ver, err := store.SchemaVersion(ctx); err != nil || ver != storage.CurrentSchemaVersion {
		t.Fatalf("SchemaVersion=%d err=%v", ver, err)
	}
	timelines, err := store.ListTimelines(ctx)
	if err != nil || len(timelines) != 2 {
		t.Fatalf("ListTimelines=%d err=%v", len(timelines), err)
	}
	chron, err := store.QueryChronicle(ctx, "fork-1", 0)
	if err != nil || len(chron) < 2 {
		t.Fatalf("QueryChronicle fork-1 len=%d err=%v", len(chron), err)
	}
}
