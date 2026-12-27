package storage_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

func TestV212MigrationV3ToV4ToV5AndHoFIndexes(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()
	store, err := storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID:          "root",
		Name:        "MigrationTest",
		Seed:        99,
		PackSimHash: "hash-mig",
		Packs:       []string{"core", "modern-2026"},
	}, []byte(`{"tick":0}`)); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}
	if err := store.RecordTurn(ctx, "root", storage.TurnBatch{
		HeadTick:     12,
		HeadSeq:      1,
		HeadChronSeq: 2,
		NewChronicle: []kernel.ChronicleEntry{
			{Tick: 1, Seq: 1, ActorID: 10, Category: "life", Text: kernel.NewTextRef("personal.ok", nil)},
			{Tick: 2, Seq: 2, ActorID: 0, Category: "macro", WorldNews: true, Text: kernel.NewTextRef("world.ok", nil)},
		},
	}); err != nil {
		t.Fatalf("RecordTurn: %v", err)
	}
	if err := store.UpsertHallOfFame(ctx, storage.HallOfFameRecord{
		ID:                "hof-1",
		TimelineID:        "root",
		ActorEntityID:     10,
		FullNameEN:        "Ada",
		FullNameRU:        "Ада",
		BirthCountryISO3:  "USA",
		BirthCityDefID:    "modern:city:nyc",
		FinalCountryISO3:  "USA",
		FinalCityDefID:    "modern:city:nyc",
		BirthYear:         2026,
		EndYear:           2090,
		AgeYears:          64,
		Outcome:           "retired",
		LaunchMode:        "random_birth",
		Seed:              99,
		DynastyGeneration: 2,
		FinalNetWorthUSD:  5_000_000,
		PeakNetWorthUSD:   8_000_000,
		IsIronman:         true,
		VerifiedIronman:   true,
	}); err != nil {
		t.Fatalf("UpsertHallOfFame: %v", err)
	}
	dbPath := store.DBPath()
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Downgrade to v3 (drop v4 + v5 schema additions) and verify v3 -> v4 -> v5 migration.
	rawDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	for _, stmt := range []string{
		`DROP TABLE IF EXISTS player_aspiration_profile;`,
		`ALTER TABLE hall_of_fame DROP COLUMN axis_horizon;`,
		`ALTER TABLE hall_of_fame DROP COLUMN axis_venture;`,
		`ALTER TABLE hall_of_fame DROP COLUMN axis_devotion;`,
		`ALTER TABLE hall_of_fame DROP COLUMN axis_purpose;`,
		`ALTER TABLE hall_of_fame DROP COLUMN archetype_id;`,
		`ALTER TABLE hall_of_fame DROP COLUMN children_count;`,
		`ALTER TABLE hall_of_fame DROP COLUMN countries_lived;`,
		`ALTER TABLE hall_of_fame DROP COLUMN businesses_founded;`,
		`ALTER TABLE hall_of_fame DROP COLUMN peak_education;`,
		`ALTER TABLE hall_of_fame DROP COLUMN peak_reputation;`,
		`ALTER TABLE hall_of_fame DROP COLUMN total_charity_usd;`,
		`ALTER TABLE hall_of_fame DROP COLUMN total_work_months;`,
		`DROP INDEX IF EXISTS idx_hof_peak_nw;`,
		`DROP INDEX IF EXISTS idx_hof_age;`,
		`DROP INDEX IF EXISTS idx_hof_gen;`,
		`DROP INDEX IF EXISTS idx_hof_is_ironman;`,
		`ALTER TABLE chronicle_archive DROP COLUMN world_news;`,
		`DROP INDEX IF EXISTS idx_command_log_idempotency;`,
		`ALTER TABLE command_log DROP COLUMN idempotency_key;`,
		`ALTER TABLE command_log DROP COLUMN result_json;`,
		`ALTER TABLE timelines DROP COLUMN launch_options_json;`,
		`DELETE FROM schema_meta WHERE version > 3;`,
	} {
		if _, err := rawDB.ExecContext(ctx, stmt); err != nil {
			_ = rawDB.Close()
			t.Fatalf("downgrade v3 stmt %q: %v", stmt, err)
		}
	}
	_ = rawDB.Close()

	reopened, err := storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineStore v3->v5: %v", err)
	}
	defer func() { _ = reopened.Close() }()

	if v, err := reopened.SchemaVersion(ctx); err != nil || v != storage.CurrentSchemaVersion {
		t.Fatalf("expected v=%d, got %d err=%v", storage.CurrentSchemaVersion, v, err)
	}
	entries, err := reopened.QueryActorChronicle(ctx, "root", 10, 0)
	if err != nil || len(entries) != 2 {
		t.Fatalf("expected 2 preserved chronicle rows, got %d err=%v", len(entries), err)
	}
	// Verify v4 idempotency + v5 world_news write round-trip after migration.
	if err := reopened.RecordTurn(ctx, "root", storage.TurnBatch{
		HeadTick:     13,
		HeadSeq:      2,
		HeadChronSeq: 3,
		Commands:     []kernel.CommandEnvelope{{SeqNo: 2, Tick: 13, Type: "test_cmd", Payload: []byte(`{}`)}},
		CommandMeta:  map[uint64]storage.CommandLogMeta{2: {IdempotencyKey: "k-v5", ResultJSON: []byte(`{"ok":true}`)}},
		NewChronicle: []kernel.ChronicleEntry{{Tick: 13, Seq: 3, ActorID: 0, Category: "politics", WorldNews: true, Text: kernel.NewTextRef("world.election", nil)}},
	}); err != nil {
		t.Fatalf("RecordTurn post-migration: %v", err)
	}
	rec, found, err := reopened.LookupIdempotencyKey(ctx, "root", "k-v5")
	if err != nil || !found || rec.SeqNo != 2 {
		t.Fatalf("expected idempotency hit seq=2, got found=%v rec=%+v err=%v", found, rec, err)
	}
	page, _, err := reopened.QueryChroniclePage(ctx, "root", nil, 0, 10)
	if err != nil || len(page) != 3 || !page[2].WorldNews {
		t.Fatalf("expected persisted WorldNews=true on seq 3, got %+v err=%v", page, err)
	}
	hofRows, err := reopened.QueryHallOfFame(ctx, storage.HallOfFameFilter{FilterMode: "ironman", SortBy: "net_worth", Limit: 10})
	if err != nil || len(hofRows) != 1 || hofRows[0].PeakNetWorthUSD != 8_000_000 {
		t.Fatalf("expected HoF row preserved after v3->v5 migration, got %+v err=%v", hofRows, err)
	}
}

func TestV212StorageCorruptionAndOversizedSnapshotGuards(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// 1. Corrupted SQLite file header fails cleanly without panic.
	corruptDir := t.TempDir()
	stateDir := filepath.Join(corruptDir, "state")
	if err := os.MkdirAll(stateDir, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(stateDir, "timelines.sqlite"), []byte("NOT A VALID SQLITE DATABASE HEADER"), 0o600); err != nil {
		t.Fatalf("WriteFile corrupt: %v", err)
	}
	if _, err := storage.OpenTimelineStore(ctx, corruptDir); err == nil {
		t.Fatal("expected error opening corrupted sqlite file")
	}

	// 2. Corrupted gzip keyframe blob returns clean error on LoadNearestKeyframe.
	dir := t.TempDir()
	store, err := storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID:          "tl1",
		Name:        "CorruptKF",
		Seed:        1,
		PackSimHash: "h",
		Packs:       []string{"core"},
	}, []byte(`{"ok":true}`)); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}
	dbPath := store.DBPath()
	_ = store.Close()

	rawDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	if _, err := rawDB.ExecContext(ctx, `UPDATE keyframes SET state_gzip = X'DEADBEEF' WHERE timeline_id = 'tl1';`); err != nil {
		_ = rawDB.Close()
		t.Fatalf("corrupt keyframe: %v", err)
	}
	_ = rawDB.Close()

	reopened, err := storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineStore reopened: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	if _, _, _, err := reopened.LoadNearestKeyframe(ctx, "tl1", 0); err == nil {
		t.Fatal("expected decompression error on corrupted keyframe blob")
	}

	// 3. Oversized decompressed snapshot (> 64 MiB) triggers ErrSnapshotTooLarge.
	big := bytes.Repeat([]byte{'A'}, storage.MaxDecompressedSnapshotBytes+1024)
	gzBig, err := storage.CompressGzip(big)
	if err != nil {
		t.Fatalf("CompressGzip big: %v", err)
	}
	if _, err := storage.DecompressGzip(gzBig); !errors.Is(err, storage.ErrSnapshotTooLarge) {
		t.Fatalf("expected ErrSnapshotTooLarge, got %v", err)
	}

	// 4. InjectCommandLogWriteFault triggers deterministic write error & leaves store clean on close.
	dirFault := t.TempDir()
	faultStore, err := storage.OpenTimelineStore(ctx, dirFault)
	if err != nil {
		t.Fatalf("OpenTimelineStore(fault): %v", err)
	}
	defer func() { _ = faultStore.Close() }()
	if err := faultStore.CreateTimeline(ctx, storage.TimelineMeta{
		ID: "tl-fault", Name: "Fault", Seed: 7, PackSimHash: "h7", Packs: []string{"core"},
	}, []byte(`{"ok":true}`)); err != nil {
		t.Fatalf("CreateTimeline(fault): %v", err)
	}
	if err := storage.InjectCommandLogWriteFault(ctx, dirFault); err != nil {
		t.Fatalf("InjectCommandLogWriteFault: %v", err)
	}
	if err := faultStore.RecordTurn(ctx, "tl-fault", storage.TurnBatch{
		HeadTick: 1,
		HeadSeq:  1,
		Commands: []kernel.CommandEnvelope{{SeqNo: 1, Tick: 1, Type: "advance"}},
	}); err == nil {
		t.Fatal("expected injected command_log write fault")
	}
	actorID := kernel.EntityID(1)
	if page, more, err := faultStore.QueryChroniclePage(ctx, "tl-fault", &actorID, 100, 0); err != nil || len(page) != 0 || more {
		t.Fatalf("QueryChroniclePage empty: len=%d more=%v err=%v", len(page), more, err)
	}
	if page, more, err := faultStore.QueryChroniclePage(ctx, "tl-fault", nil, 0, 999); err != nil || len(page) != 0 || more {
		t.Fatalf("QueryChroniclePage max clamp: len=%d more=%v err=%v", len(page), more, err)
	}
}

func TestV230QueryTelemetryBatchLineageAndHallOfFameV6(t *testing.T) {
	ctx := context.Background()
	st, err := storage.OpenTimelineStore(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	defer func() { _ = st.Close() }()

	if err := st.CreateTimeline(ctx, storage.TimelineMeta{
		ID: "root", Name: "Root", Seed: 1, PackSimHash: "h1", Packs: []string{"core"},
	}, []byte(`{"tick":0}`)); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}
	if err := st.RecordTurn(ctx, "root", storage.TurnBatch{
		HeadTick: 2, HeadSeq: 1,
		Telemetry: []storage.TelemetryPoint{
			{Tick: 1, EntityID: 10, Metric: "net_worth_usd", Value: 100},
			{Tick: 1, EntityID: 10, Metric: "health", Value: 90},
			{Tick: 2, EntityID: 10, Metric: "net_worth_usd", Value: 200},
			{Tick: 2, EntityID: 10, Metric: "health", Value: 88},
		},
	}); err != nil {
		t.Fatalf("RecordTurn root: %v", err)
	}
	if _, err := st.ForkTimeline(ctx, "root", "child", "Child", 1, 1, 0, []byte(`{"tick":1}`)); err != nil {
		t.Fatalf("ForkTimeline: %v", err)
	}
	if err := st.RecordTurn(ctx, "child", storage.TurnBatch{
		HeadTick: 2, HeadSeq: 2,
		Telemetry: []storage.TelemetryPoint{
			{Tick: 2, EntityID: 10, Metric: "net_worth_usd", Value: 500},
			{Tick: 2, EntityID: 10, Metric: "health", Value: 95},
		},
	}); err != nil {
		t.Fatalf("RecordTurn child: %v", err)
	}

	empty, err := st.QueryTelemetryBatch(ctx, "child", 10, nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("expected empty map for empty metrics, got %v err=%v", empty, err)
	}
	batch, err := st.QueryTelemetryBatch(ctx, "child", 10, []string{"net_worth_usd", "health", "net_worth_usd", " "})
	if err != nil {
		t.Fatalf("QueryTelemetryBatch: %v", err)
	}
	if len(batch["net_worth_usd"]) != 2 || batch["net_worth_usd"][1].Value != 500 {
		t.Fatalf("unexpected child lineage net_worth_usd: %+v", batch["net_worth_usd"])
	}
	if len(batch["health"]) != 2 || batch["health"][1].Value != 95 {
		t.Fatalf("unexpected child lineage health: %+v", batch["health"])
	}

	rec := storage.HallOfFameRecord{
		ID: "hof-v6", TimelineID: "child", ActorEntityID: 10,
		FullNameEN: "Ada Test", FullNameRU: "Ада Тест",
		BirthCountryISO3: "USA", FinalCountryISO3: "DEU",
		BirthYear: 2026, EndYear: 2100, AgeYears: 74, Outcome: "retired",
		LaunchMode: "random_birth", DynastyGeneration: 2,
		FinalNetWorthUSD: 1_000_000_00, PeakNetWorthUSD: 2_000_000_00,
		ChildrenCount: 3, CountriesLived: 4, BusinessesFounded: 2,
		PeakEducation: 92.5, PeakReputation: 84.0, TotalCharityUSD: 50_000_00, TotalWorkMonths: 360,
	}
	if err := st.UpsertHallOfFame(ctx, rec); err != nil {
		t.Fatalf("UpsertHallOfFame: %v", err)
	}
	got, err := st.GetHallOfFameEntry(ctx, "hof-v6")
	if err != nil {
		t.Fatalf("GetHallOfFameEntry: %v", err)
	}
	if got.ChildrenCount != 3 || got.CountriesLived != 4 || got.BusinessesFounded != 2 || got.TotalWorkMonths != 360 {
		t.Fatalf("v6 HoF fields mismatch: %+v", got)
	}
}
