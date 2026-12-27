package storage_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

func TestTimelineStoreForkLineageIsolationAndAsyncKeyframes(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()

	store, err := storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "state", "timelines.sqlite")); err != nil {
		t.Fatalf("missing timelines.sqlite: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "worlddata")); err != nil {
		t.Fatalf("missing worlddata partition: %v", err)
	}
	if ver, err := store.SchemaVersion(ctx); err != nil || ver != storage.CurrentSchemaVersion {
		t.Fatalf("unexpected schema version %d (err=%v)", ver, err)
	}
	if store.DBPath() == "" {
		t.Fatal("empty DBPath")
	}

	rootSnap := []byte(`{"root":"v0"}`)
	rootMeta := storage.TimelineMeta{
		ID:          "root",
		Name:        "Main",
		Seed:        42,
		PackSimHash: "hash-v1",
		Packs:       []string{"core"},
	}
	if err := store.CreateTimeline(ctx, rootMeta, rootSnap); err != nil {
		t.Fatalf("CreateTimeline root: %v", err)
	}
	if err := store.CreateTimeline(ctx, storage.TimelineMeta{}, rootSnap); err == nil {
		t.Fatal("expected error for empty timeline id")
	}

	// Root records ticks 1..5 (cmd seq 1..2, chron seq 1..3, telemetry ticks 1..5).
	cause := kernel.NewTextRef("cause.macro", nil)
	if err := store.RecordTurn(ctx, "root", storage.TurnBatch{
		HeadTick:     5,
		HeadSeq:      2,
		HeadChronSeq: 3,
		Commands: []kernel.CommandEnvelope{
			{SeqNo: 1, Tick: 0, Type: "set_focus", Payload: json.RawMessage(`{"focus":"upskill"}`)},
			{SeqNo: 2, Tick: 5, Type: "advance", Payload: json.RawMessage(`{"ticks":5}`)},
		},
		NewChronicle: []kernel.ChronicleEntry{
			{Tick: 1, Seq: 1, Category: "macro", Text: kernel.NewTextRef("c.1", nil)},
			{Tick: 3, Seq: 2, Category: "macro", Text: kernel.NewTextRef("c.2", nil), Cause: &cause},
			{Tick: 5, Seq: 3, Category: "event", Text: kernel.NewTextRef("c.3", nil)},
		},
		Telemetry: []storage.TelemetryPoint{
			{Tick: 1, EntityID: 10, Metric: "nw_usd", Value: 1000},
			{Tick: 5, EntityID: 10, Metric: "nw_usd", Value: 5000},
		},
	}); err != nil {
		t.Fatalf("RecordTurn root pre-fork: %v", err)
	}

	// Fork Child A and Child B at (tick=5, seq=2, chronSeq=3).
	forkSnap := []byte(`{"fork":"tick5"}`)
	childA, err := store.ForkTimeline(ctx, "root", "child-a", "Mortgage Path", 5, 2, 3, forkSnap)
	if err != nil {
		t.Fatalf("ForkTimeline child-a: %v", err)
	}
	if childA.ParentID != "root" || childA.ForkTick != 5 || childA.ForkChronSeq != 3 {
		t.Fatalf("unexpected childA meta: %+v", childA)
	}
	if _, err := store.ForkTimeline(ctx, "root", "child-b", "Startup Path", 5, 2, 3, forkSnap); err != nil {
		t.Fatalf("ForkTimeline child-b: %v", err)
	}

	// Root mutates POST-fork AT THE EXACT SAME TICK 5 (must NEVER leak into child-a!).
	if err := store.RecordTurn(ctx, "root", storage.TurnBatch{
		HeadTick:     6,
		HeadSeq:      3,
		HeadChronSeq: 4,
		Commands: []kernel.CommandEnvelope{
			{SeqNo: 3, Tick: 5, Type: "root_only_cmd", Payload: json.RawMessage(`{}`)},
		},
		NewChronicle: []kernel.ChronicleEntry{
			{Tick: 5, Seq: 4, Category: "event", Text: kernel.NewTextRef("root.postfork.leak", nil)},
		},
		Telemetry: []storage.TelemetryPoint{
			{Tick: 5, EntityID: 10, Metric: "nw_usd", Value: 9999},
			{Tick: 6, EntityID: 10, Metric: "nw_usd", Value: 12000},
		},
	}); err != nil {
		t.Fatalf("RecordTurn root post-fork: %v", err)
	}

	// Child A diverges on its own seq=3, chronSeq=4..5, and overrides tick 5 telemetry.
	if err := store.RecordTurn(ctx, "child-a", storage.TurnBatch{
		HeadTick:     6,
		HeadSeq:      3,
		HeadChronSeq: 5,
		Commands: []kernel.CommandEnvelope{
			{SeqNo: 3, Tick: 5, Type: "child_a_cmd", Payload: json.RawMessage(`{"x":1}`)},
		},
		NewChronicle: []kernel.ChronicleEntry{
			{Tick: 5, Seq: 4, Category: "event", Text: kernel.NewTextRef("childa.c4", nil)},
			{Tick: 6, Seq: 5, Category: "market", Text: kernel.NewTextRef("childa.c5", nil)},
		},
		Telemetry: []storage.TelemetryPoint{
			{Tick: 5, EntityID: 10, Metric: "nw_usd", Value: 4800},
			{Tick: 6, EntityID: 10, Metric: "nw_usd", Value: 6200},
		},
	}); err != nil {
		t.Fatalf("RecordTurn child-a: %v", err)
	}

	// Async keyframe persistence verified across clean Close + Reopen.
	asyncSnap := []byte(`{"child_a":"tick6"}`)
	store.SaveKeyframeAsync("child-a", 6, 3, asyncSnap)
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Idempotent second Close + no-op async save after close.
	store.SaveKeyframeAsync("child-a", 7, 4, asyncSnap)
	if err := store.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}

	// Reopen DB (verifies idempotent migrations and flushed async keyframe).
	store, err = storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer func() { _ = store.Close() }()

	// Verify recursive chronicle isolation (zero leak of root.postfork.leak!).
	chron, err := store.QueryChronicle(ctx, "child-a", 0)
	if err != nil {
		t.Fatalf("QueryChronicle child-a: %v", err)
	}
	if len(chron) != 5 || chron[3].Text.Key != "childa.c4" || chron[4].Text.Key != "childa.c5" {
		t.Fatalf("child-a chronicle lineage corrupted/leaked: %+v", chron)
	}
	limited, err := store.QueryChronicle(ctx, "child-a", 2)
	if err != nil || len(limited) != 2 || limited[0].Seq != 4 {
		t.Fatalf("QueryChronicle limit=2 failed: %+v err=%v", limited, err)
	}

	// Verify command_log lineage isolation and SimPackHash validation.
	cmds, err := store.LoadCommandsAfter(ctx, "child-a", 0, "hash-v1")
	if err != nil {
		t.Fatalf("LoadCommandsAfter: %v", err)
	}
	if len(cmds) != 3 || cmds[2].Type != "child_a_cmd" {
		t.Fatalf("unexpected child-a command lineage: %+v", cmds)
	}
	if _, err := store.LoadCommandsAfter(ctx, "child-a", 0, "wrong-hash"); !errors.Is(err, storage.ErrPackHashMismatch) {
		t.Fatalf("expected ErrPackHashMismatch, got %v", err)
	}

	// Verify telemetry lineage precedence (child-a tick 5 overrides root tick 5).
	pts, err := store.QueryTelemetry(ctx, "child-a", 10, "nw_usd")
	if err != nil {
		t.Fatalf("QueryTelemetry: %v", err)
	}
	if len(pts) != 3 || pts[0].Value != 1000 || pts[1].Value != 4800 || pts[2].Value != 6200 {
		t.Fatalf("unexpected child-a telemetry lineage: %+v", pts)
	}

	// Verify keyframe lookup across async save and ancestor fallback.
	gotSnap, kfTick, kfSeq, err := store.LoadNearestKeyframe(ctx, "child-a", 6)
	if err != nil || kfTick != 6 || kfSeq != 3 || !bytes.Equal(gotSnap, asyncSnap) {
		t.Fatalf("LoadNearestKeyframe(6) mismatch: tick=%d seq=%d snap=%s err=%v", kfTick, kfSeq, string(gotSnap), err)
	}
	gotAnc, ancTick, _, err := store.LoadNearestKeyframe(ctx, "child-a", 2)
	if err != nil || ancTick != 0 || !bytes.Equal(gotAnc, rootSnap) {
		t.Fatalf("LoadNearestKeyframe ancestor fallback failed: tick=%d snap=%s err=%v", ancTick, string(gotAnc), err)
	}

	// Verify FindLCA & ListTimelines & not-found errors.
	lcaID, lcaTick, err := store.FindLCA(ctx, "child-a", "child-b")
	if err != nil || lcaID != "root" || lcaTick != 5 {
		t.Fatalf("FindLCA(child-a, child-b) = (%s, %d), err=%v", lcaID, lcaTick, err)
	}
	list, err := store.ListTimelines(ctx)
	if err != nil || len(list) != 3 {
		t.Fatalf("expected 3 timelines, got %d (err=%v)", len(list), err)
	}
	if _, err := store.GetTimeline(ctx, "ghost"); !errors.Is(err, storage.ErrTimelineNotFound) {
		t.Fatalf("expected ErrTimelineNotFound, got %v", err)
	}
	if _, _, _, err := store.LoadNearestKeyframe(ctx, "ghost", 10); !errors.Is(err, storage.ErrKeyframeNotFound) {
		t.Fatalf("expected ErrKeyframeNotFound, got %v", err)
	}
}

func TestTimelineStoreMultiGenLCAErrorAndSchemaVersionGuards(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()
	store, err := storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}

	snap := []byte(`{"k":1}`)
	_ = store.CreateTimeline(ctx, storage.TimelineMeta{ID: "r1", Name: "R1", Seed: 1, PackSimHash: "h1", Packs: []string{"core"}}, snap)
	_ = store.CreateTimeline(ctx, storage.TimelineMeta{ID: "r2", Name: "R2", Seed: 2, PackSimHash: "h1", Packs: []string{"core"}}, snap)

	// Duplicate ID rejected.
	if err := store.CreateTimeline(ctx, storage.TimelineMeta{ID: "r1", Name: "Dup"}, snap); err == nil {
		t.Fatal("expected duplicate timeline id error")
	}

	// Multi-generation r1 -> c1 -> g1 and sibling c2.
	_ = store.RecordTurn(ctx, "r1", storage.TurnBatch{HeadTick: 10, HeadSeq: 2, HeadChronSeq: 1})
	if _, err := store.ForkTimeline(ctx, "r1", "c1", "C1", 6, 1, 1, snap); err != nil {
		t.Fatalf("fork c1: %v", err)
	}
	_ = store.RecordTurn(ctx, "c1", storage.TurnBatch{HeadTick: 12, HeadSeq: 3, HeadChronSeq: 2})
	if _, err := store.ForkTimeline(ctx, "c1", "g1", "G1", 9, 2, 2, snap); err != nil {
		t.Fatalf("fork g1: %v", err)
	}
	if _, err := store.ForkTimeline(ctx, "r1", "c2", "C2", 8, 2, 1, snap); err != nil {
		t.Fatalf("fork c2: %v", err)
	}
	lca, tick, err := store.FindLCA(ctx, "g1", "c2")
	if err != nil || lca != "r1" || tick != 6 {
		t.Fatalf("expected LCA(g1,c2)=(r1,6), got (%s,%d) err=%v", lca, tick, err)
	}
	lcaRev, tickRev, err := store.FindLCA(ctx, "c2", "g1")
	if err != nil || lcaRev != "r1" || tickRev != 6 {
		t.Fatalf("expected symmetric LCA(c2,g1)=(r1,6), got (%s,%d) err=%v", lcaRev, tickRev, err)
	}

	// Disjoint roots and unknown IDs.
	if _, _, err := store.FindLCA(ctx, "g1", "r2"); err == nil {
		t.Fatal("expected no common ancestor error between r1 and r2")
	}
	if _, _, err := store.FindLCA(ctx, "ghost", "r2"); err == nil {
		t.Fatal("expected error for unknown idA in FindLCA")
	}
	if _, _, err := store.FindLCA(ctx, "r1", "ghost"); err == nil {
		t.Fatal("expected error for unknown idB in FindLCA")
	}

	// Foreign-key violations roll back cleanly.
	if _, err := store.ForkTimeline(ctx, "ghost", "bad", "Bad", 1, 1, 1, snap); !errors.Is(err, storage.ErrTimelineNotFound) {
		t.Fatalf("expected ErrTimelineNotFound for missing parent, got %v", err)
	}
	if err := store.SaveKeyframeSync(ctx, "ghost", 1, 1, snap); err == nil {
		t.Fatal("expected FK error saving keyframe for ghost timeline")
	}
	if err := store.RecordTurn(ctx, "ghost", storage.TurnBatch{
		Commands: []kernel.CommandEnvelope{{SeqNo: 1, Tick: 1, Type: "x", Payload: json.RawMessage(`{}`)}},
	}); err == nil {
		t.Fatal("expected FK error recording command for ghost timeline")
	}
	if err := store.RecordTurn(ctx, "ghost", storage.TurnBatch{
		NewChronicle: []kernel.ChronicleEntry{{Tick: 1, Seq: 1, Text: kernel.NewTextRef("k", nil)}},
	}); err == nil {
		t.Fatal("expected FK error recording chronicle for ghost timeline")
	}
	if err := store.RecordTurn(ctx, "ghost", storage.TurnBatch{
		Telemetry: []storage.TelemetryPoint{{Tick: 1, EntityID: 1, Metric: "m", Value: 1}},
	}); err == nil {
		t.Fatal("expected FK error recording telemetry for ghost timeline")
	}

	// Sync keyframe replace & canceled context checks.
	if err := store.SaveKeyframeSync(ctx, "r1", 10, 2, []byte(`{"updated":true}`)); err != nil {
		t.Fatalf("SaveKeyframeSync: %v", err)
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := store.ListTimelines(cancelCtx); err == nil {
		t.Fatal("expected canceled context error on ListTimelines")
	}
	if _, err := store.QueryChronicle(cancelCtx, "r1", 0); err == nil {
		t.Fatal("expected canceled context error on QueryChronicle")
	}
	if _, err := store.QueryTelemetry(cancelCtx, "r1", 1, "m"); err == nil {
		t.Fatal("expected canceled context error on QueryTelemetry")
	}
	if _, err := store.SchemaVersion(cancelCtx); err == nil {
		t.Fatal("expected canceled context error on SchemaVersion")
	}
	if _, err := store.LoadCommandsAfter(cancelCtx, "r1", 0, "h1"); err == nil {
		t.Fatal("expected canceled context error on LoadCommandsAfter")
	}
	if _, _, _, err := store.LoadNearestKeyframe(cancelCtx, "r1", 10); err == nil {
		t.Fatal("expected canceled context error on LoadNearestKeyframe")
	}
	if err := store.RecordTurn(cancelCtx, "r1", storage.TurnBatch{HeadTick: 1}); err == nil {
		t.Fatal("expected canceled context error on RecordTurn")
	}
	if err := store.SaveKeyframeSync(cancelCtx, "r1", 11, 3, snap); err == nil {
		t.Fatal("expected canceled context error on SaveKeyframeSync")
	}
	if err := store.CreateTimeline(cancelCtx, storage.TimelineMeta{ID: "cx", Name: "CX"}, snap); err == nil {
		t.Fatal("expected canceled context error on CreateTimeline")
	}

	// Async keyframe worker error (FK violation on ghost timeline) must be captured and returned on Close().
	store.SaveKeyframeAsync("ghost", 1, 1, snap)
	if err := store.Close(); err == nil {
		t.Fatal("expected async keyframe FK error to be surfaced on Close()")
	}

	// Opening a store over a regular file path must fail cleanly.
	badFile := filepath.Join(dir, "not_a_dir")
	_ = os.WriteFile(badFile, []byte("x"), 0o600)
	if _, err := storage.OpenTimelineStore(ctx, badFile); err == nil {
		t.Fatal("expected error opening store over regular file path")
	}

	// Future schema_meta version must fail cleanly on OpenTimelineStore without mutating schema_meta.
	futureDir := t.TempDir()
	fs, err := storage.OpenTimelineStore(ctx, futureDir)
	if err != nil {
		t.Fatalf("OpenTimelineStore futureDir: %v", err)
	}
	futureDBPath := fs.DBPath()
	if err := fs.Close(); err != nil {
		t.Fatalf("Close futureDir: %v", err)
	}
	rawFuture, err := sql.Open("sqlite", futureDBPath)
	if err != nil {
		t.Fatalf("sql.Open future: %v", err)
	}
	futureVer := storage.CurrentSchemaVersion + 1
	if _, err := rawFuture.ExecContext(ctx, `INSERT INTO schema_meta(version, applied_at) VALUES (?, '2099-01-01T00:00:00Z');`, futureVer); err != nil {
		_ = rawFuture.Close()
		t.Fatalf("insert future schema_meta: %v", err)
	}
	_ = rawFuture.Close()
	if _, err := storage.OpenTimelineStore(ctx, futureDir); err == nil || !strings.Contains(err.Error(), "exceeds supported") {
		t.Fatalf("expected exceeds supported error for future schema_meta version %d, got %v", futureVer, err)
	}
	verifyFuture, err := sql.Open("sqlite", futureDBPath)
	if err != nil {
		t.Fatalf("sql.Open verifyFuture: %v", err)
	}
	defer func() { _ = verifyFuture.Close() }()
	var persistedMax int
	if err := verifyFuture.QueryRowContext(ctx, `SELECT MAX(version) FROM schema_meta;`).Scan(&persistedMax); err != nil || persistedMax != futureVer {
		t.Fatalf("expected future schema_meta untouched at %d, got %d (err=%v)", futureVer, persistedMax, err)
	}
}

func TestTimelineStoreSchemaV2ActorFilterAndV1Upgrade(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()
	store, err := storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID:          "root",
		Name:        "Dynasty",
		Seed:        7,
		PackSimHash: "h1",
		Packs:       []string{"core"},
	}, []byte(`{}`)); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}
	if err := store.RecordTurn(ctx, "root", storage.TurnBatch{
		HeadTick:     10,
		HeadSeq:      1,
		HeadChronSeq: 3,
		NewChronicle: []kernel.ChronicleEntry{
			{Tick: 1, Seq: 1, ActorID: 10, Category: "life", Text: kernel.NewTextRef("a10.1", nil)},
			{Tick: 2, Seq: 2, ActorID: 20, Category: "life", Text: kernel.NewTextRef("a20.1", nil)},
			{Tick: 3, Seq: 3, ActorID: 10, Category: "career", Text: kernel.NewTextRef("a10.2", nil)},
		},
	}); err != nil {
		t.Fatalf("RecordTurn: %v", err)
	}
	got10, err := store.QueryActorChronicle(ctx, "root", 10, 0)
	if err != nil || len(got10) != 2 || got10[0].ActorID != 10 || got10[1].Text.Key != "a10.2" {
		t.Fatalf("QueryActorChronicle(10) unexpected: %+v err=%v", got10, err)
	}
	got20Lim, err := store.QueryActorChronicle(ctx, "root", 20, 1)
	if err != nil || len(got20Lim) != 1 || got20Lim[0].Text.Key != "a20.1" {
		t.Fatalf("QueryActorChronicle(20, limit=1) unexpected: %+v err=%v", got20Lim, err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close before downgrade: %v", err)
	}

	// Simulate an existing v1 SQLite database (no actor_id column, schema_meta version=1) and upgrade to v2.
	rawDB, err := sql.Open("sqlite", store.DBPath())
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	for _, stmt := range []string{
		`DROP INDEX IF EXISTS idx_chronicle_tl_actor_seq;`,
		`ALTER TABLE chronicle_archive DROP COLUMN actor_id;`,
		`DROP TABLE IF EXISTS hall_of_fame;`,
		`ALTER TABLE timelines DROP COLUMN is_ironman;`,
		`ALTER TABLE timelines DROP COLUMN scenario_id;`,
		`ALTER TABLE timelines DROP COLUMN quick_start_preset;`,
		`ALTER TABLE timelines DROP COLUMN world_epoch_year;`,
		`DROP INDEX IF EXISTS idx_command_log_idempotency;`,
		`ALTER TABLE command_log DROP COLUMN idempotency_key;`,
		`ALTER TABLE command_log DROP COLUMN result_json;`,
		`ALTER TABLE chronicle_archive DROP COLUMN world_news;`,
		`ALTER TABLE timelines DROP COLUMN launch_options_json;`,
		`DELETE FROM schema_meta WHERE version > 1;`,
	} {
		if _, err := rawDB.ExecContext(ctx, stmt); err != nil {
			_ = rawDB.Close()
			t.Fatalf("downgrade stmt %q: %v", stmt, err)
		}
	}
	_ = rawDB.Close()

	upgraded, err := storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineStore v1->v3 upgrade: %v", err)
	}
	defer func() { _ = upgraded.Close() }()

	if ver, err := upgraded.SchemaVersion(ctx); err != nil || ver != storage.CurrentSchemaVersion {
		t.Fatalf("expected upgraded SchemaVersion=%d, got %d (err=%v)", storage.CurrentSchemaVersion, ver, err)
	}
	// Pre-upgrade rows receive default actor_id=0 and remain visible via QueryActorChronicle compatibility filter.
	migratedRows, err := upgraded.QueryActorChronicle(ctx, "root", 99, 0)
	if err != nil || len(migratedRows) != 3 {
		t.Fatalf("expected 3 legacy rows with default actor_id=0 after v1->v2 upgrade, got %d (err=%v)", len(migratedRows), err)
	}
	for _, r := range migratedRows {
		if r.ActorID != 0 {
			t.Fatalf("expected default ActorID=0 on migrated v1 row, got %+v", r)
		}
	}
}

func TestFlushAsyncKeyframesListTimelinesAndChronicleLimit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store, err := storage.OpenTimelineStore(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID:          "root",
		Name:        "Root",
		Seed:        1,
		PackSimHash: "h1",
		Packs:       []string{"core"},
	}, []byte(`{"t":0}`)); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}
	if _, err := store.ForkTimeline(ctx, "root", "child", "Child", 0, 0, 0, []byte(`{"t":0,"c":1}`)); err != nil {
		t.Fatalf("ForkTimeline: %v", err)
	}

	// FlushAsyncKeyframes must block until SaveKeyframeAsync completes.
	if err := store.RecordTurn(ctx, "root", storage.TurnBatch{
		HeadTick: 60,
		HeadSeq:  10,
	}); err != nil {
		t.Fatalf("RecordTurn advance root: %v", err)
	}
	wantSnap := []byte(`{"t":60,"async":"flushed"}`)
	store.SaveKeyframeAsync("root", 60, 10, wantSnap)
	if err := store.FlushAsyncKeyframes(); err != nil {
		t.Fatalf("FlushAsyncKeyframes: %v", err)
	}
	gotKF, gotTick, gotSeq, err := store.LoadNearestKeyframe(ctx, "root", 60)
	if err != nil || gotTick != 60 || gotSeq != 10 || !bytes.Equal(gotKF, wantSnap) {
		t.Fatalf("expected flushed keyframe at t=60 seq=10, got tick=%d seq=%d len=%d err=%v", gotTick, gotSeq, len(gotKF), err)
	}

	// Single-query ListTimelines returns both root & child cleanly.
	list, err := store.ListTimelines(ctx)
	if err != nil || len(list) != 2 {
		t.Fatalf("unexpected ListTimelines output: %+v err=%v", list, err)
	}
	byID := map[string]storage.TimelineMeta{}
	for _, m := range list {
		byID[m.ID] = m
	}
	if byID["root"].HeadTick != 60 || byID["child"].ParentID != "root" {
		t.Fatalf("unexpected ListTimelines metadata: %+v", byID)
	}

	// SQLite-backed LIMIT on QueryChronicle preserves latest N in ascending Seq order.
	var entries []kernel.ChronicleEntry
	for i := uint64(1); i <= 5; i++ {
		entries = append(entries, kernel.ChronicleEntry{
			Tick:     kernel.Tick(i),
			Seq:      i,
			ActorID:  10,
			Category: "life",
			Text:     kernel.NewTextRef("core.test", nil),
		})
	}
	if err := store.RecordTurn(ctx, "root", storage.TurnBatch{
		HeadTick:     5,
		HeadSeq:      1,
		HeadChronSeq: 5,
		NewChronicle: entries,
	}); err != nil {
		t.Fatalf("RecordTurn: %v", err)
	}
	latest2, err := store.QueryChronicle(ctx, "root", 2)
	if err != nil || len(latest2) != 2 || latest2[0].Seq != 4 || latest2[1].Seq != 5 {
		t.Fatalf("expected latest 2 entries [4, 5], got %+v err=%v", latest2, err)
	}
}

func TestTimelineStoreURIEscapingAndDecompressGzipCap(t *testing.T) {
	t.Parallel()

	// 1. SQLite URI special characters (?, #, %) in directory name must not hijack writer DSN (?mode=ro).
	trickyDir := filepath.Join(t.TempDir(), "save?mode=ro#frag%25dir")
	ctx := context.Background()
	store, err := storage.OpenTimelineStore(ctx, trickyDir)
	if err != nil {
		t.Fatalf("OpenTimelineStore tricky URI dir: %v", err)
	}
	defer func() { _ = store.Close() }()

	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID:          "root",
		Name:        "Root",
		Seed:        7,
		PackSimHash: "h1",
		Packs:       []string{"core"},
	}, []byte(`{"tick":0}`)); err != nil {
		t.Fatalf("CreateTimeline inside tricky URI dir failed: %v", err)
	}

	// 2. Gzip stream expanding beyond MaxDecompressedSnapshotBytes must fail cleanly.
	var gzBuf bytes.Buffer
	gw, err := gzip.NewWriterLevel(&gzBuf, gzip.BestSpeed)
	if err != nil {
		t.Fatalf("gzip writer: %v", err)
	}
	zeroChunk := make([]byte, 1<<20)
	for i := 0; i <= storage.MaxDecompressedSnapshotBytes/(1<<20); i++ {
		if _, err := gw.Write(zeroChunk); err != nil {
			t.Fatalf("gzip write chunk %d: %v", i, err)
		}
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	if _, err := storage.DecompressGzip(gzBuf.Bytes()); !errors.Is(err, storage.ErrSnapshotTooLarge) {
		t.Fatalf("expected ErrSnapshotTooLarge on oversized gzip payload, got %v", err)
	}
}
