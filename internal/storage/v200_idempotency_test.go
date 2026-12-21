package storage_test

import (
	"context"
	"encoding/json"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

func TestV200SchemaV4IdempotencyAndChroniclePagination(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store, err := storage.OpenTimelineStore(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	ver, err := store.SchemaVersion(ctx)
	if err != nil {
		t.Fatalf("SchemaVersion: %v", err)
	}
	if ver != storage.CurrentSchemaVersion {
		t.Fatalf("expected schema version %d, got %d", storage.CurrentSchemaVersion, ver)
	}

	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID:          "tl-main",
		Name:        "Main",
		Seed:        42,
		PackSimHash: "hash-1",
		Packs:       []string{"core", "modern-2026"},
	}, []byte(`{"state":"init"}`)); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}

	// Empty key returns false, nil.
	if _, ok, err := store.LookupIdempotencyKey(ctx, "tl-main", "   "); err != nil || ok {
		t.Fatalf("expected empty idempotency lookup miss, got ok=%v err=%v", ok, err)
	}

	receipt := json.RawMessage(`{"applied":true,"new_seq":1}`)
	err = store.RecordTurn(ctx, "tl-main", storage.TurnBatch{
		HeadTick:     1,
		HeadSeq:      1,
		HeadChronSeq: 5,
		Commands: []kernel.CommandEnvelope{
			{TimelineID: "tl-main", SeqNo: 1, Tick: 1, Type: "set_focus", Payload: json.RawMessage(`{"mode":"career"}`)},
		},
		CommandMeta: map[uint64]storage.CommandLogMeta{
			1: {IdempotencyKey: "req-abc-1", ResultJSON: receipt},
		},
		NewChronicle: []kernel.ChronicleEntry{
			{Tick: 1, Seq: 1, ActorID: 10, Category: "life", Text: kernel.NewTextRef("k1", nil)},
			{Tick: 1, Seq: 2, ActorID: 10, Category: "life", Text: kernel.NewTextRef("k2", nil)},
			{Tick: 1, Seq: 3, ActorID: 10, Category: "life", Text: kernel.NewTextRef("k3", nil)},
			{Tick: 1, Seq: 4, ActorID: 20, Category: "other", Text: kernel.NewTextRef("k4", nil)},
			{Tick: 1, Seq: 5, ActorID: 0, Category: "world", Text: kernel.NewTextRef("k5", nil)},
		},
	})
	if err != nil {
		t.Fatalf("RecordTurn: %v", err)
	}

	rec, ok, err := store.LookupIdempotencyKey(ctx, "tl-main", "req-abc-1")
	if err != nil || !ok {
		t.Fatalf("LookupIdempotencyKey failed: ok=%v err=%v", ok, err)
	}
	if rec.SeqNo != 1 || rec.Tick != 1 || rec.CmdType != "set_focus" || string(rec.ResultJSON) != string(receipt) {
		t.Fatalf("unexpected idempotency record: %+v", rec)
	}

	// Duplicate idempotency key on same timeline MUST fail unique partial index.
	err = store.RecordTurn(ctx, "tl-main", storage.TurnBatch{
		HeadTick: 2,
		HeadSeq:  2,
		Commands: []kernel.CommandEnvelope{
			{TimelineID: "tl-main", SeqNo: 2, Tick: 2, Type: "set_focus", Payload: json.RawMessage(`{"mode":"health"}`)},
		},
		CommandMeta: map[uint64]storage.CommandLogMeta{
			2: {IdempotencyKey: "req-abc-1", ResultJSON: receipt},
		},
	})
	if err == nil {
		t.Fatalf("expected duplicate idempotency_key to fail unique index")
	}

	// Cursor pagination for actor 10 (entries 1, 2, 3, and world entry 5).
	actor := kernel.EntityID(10)
	page1, hasMore1, err := store.QueryChroniclePage(ctx, "tl-main", &actor, 0, 2)
	if err != nil {
		t.Fatalf("QueryChroniclePage page1: %v", err)
	}
	if !hasMore1 || len(page1) != 2 || page1[0].Seq != 3 || page1[1].Seq != 5 {
		t.Fatalf("unexpected page1: hasMore=%v seqs=%v", hasMore1, []uint64{page1[0].Seq, page1[1].Seq})
	}
	page2, hasMore2, err := store.QueryChroniclePage(ctx, "tl-main", &actor, page1[0].Seq, 2)
	if err != nil {
		t.Fatalf("QueryChroniclePage page2: %v", err)
	}
	if hasMore2 || len(page2) != 2 || page2[0].Seq != 1 || page2[1].Seq != 2 {
		t.Fatalf("unexpected page2: hasMore=%v len=%d", hasMore2, len(page2))
	}
}
