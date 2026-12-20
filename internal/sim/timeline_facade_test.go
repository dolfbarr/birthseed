package sim

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestTimelineArchiveNilAndCompressionRoundTrip(t *testing.T) {
	t.Parallel()

	var nilArchive *TimelineArchive
	if nilArchive.DBPath() != "" {
		t.Fatalf("expected empty DBPath on nil archive")
	}
	if err := nilArchive.Close(); err != nil {
		t.Fatalf("expected nil error closing nil archive: %v", err)
	}
	if err := nilArchive.FlushAsyncKeyframes(); err != nil {
		t.Fatalf("expected nil error flushing nil archive: %v", err)
	}
	ctx := context.Background()
	if _, err := nilArchive.GetTimeline(ctx, "main"); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("expected ErrTimelineArchiveNil from GetTimeline, got %v", err)
	}
	if err := nilArchive.CreateTimeline(ctx, TimelineMeta{ID: "main"}, nil); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("expected ErrTimelineArchiveNil from CreateTimeline, got %v", err)
	}
	if _, err := nilArchive.ForkTimeline(ctx, "main", "fork", "fork", 1, 0, 0, nil); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("expected ErrTimelineArchiveNil from ForkTimeline, got %v", err)
	}
	if err := nilArchive.RecordTurn(ctx, "main", TurnBatch{}); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("expected ErrTimelineArchiveNil from RecordTurn, got %v", err)
	}
	if _, err := nilArchive.ListTimelines(ctx); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("expected ErrTimelineArchiveNil from ListTimelines, got %v", err)
	}
	if _, err := nilArchive.QueryActorChronicle(ctx, "main", 1, 10); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("expected ErrTimelineArchiveNil from QueryActorChronicle, got %v", err)
	}
	if _, _, err := nilArchive.FindLCA(ctx, "main", "fork"); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("expected ErrTimelineArchiveNil from FindLCA, got %v", err)
	}
	nilArchive.SaveKeyframeAsync("main", 1, 1, []byte("{}"))

	var nilEng *Engine
	nilEng.AttachTimelineArchive(nil, "main")
	if _, err := nilEng.DiffStoredTimelineArchives(ctx, nilArchive, "en", "a", "b", false); err == nil {
		t.Fatal("expected error calling DiffStoredTimelineArchives on nil engine")
	}

	raw := []byte(`{"tick":42,"branch":"main"}`)
	gz, err := CompressSnapshot(raw)
	if err != nil {
		t.Fatalf("CompressSnapshot: %v", err)
	}
	decoded, err := DecompressSnapshot(gz)
	if err != nil {
		t.Fatalf("DecompressSnapshot: %v", err)
	}
	if !bytes.Equal(raw, decoded) {
		t.Fatalf("DecompressSnapshot mismatch: got %q want %q", decoded, raw)
	}
}

func TestTimelineArchiveLifecycleForkRecordAndDiff(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dataDir := t.TempDir()
	archive, err := OpenTimelineArchive(ctx, dataDir)
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() {
		if cErr := archive.Close(); cErr != nil {
			t.Errorf("archive Close: %v", cErr)
		}
	}()

	if !filepath.IsAbs(archive.DBPath()) {
		t.Fatalf("expected non-empty DBPath, got %q", archive.DBPath())
	}

	if _, err := OpenTimelineArchive(ctx, "/dev/null/invalid-birthseed-path"); err == nil {
		t.Fatal("expected error opening archive under invalid path")
	}

	engA, err := NewPlayableModernEngine(7711, kernel.CadenceQuarterly, LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CityDefID:         "modern:city:nyc",
		CountryISO3:       "USA",
		StartingAge:       20,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if _, err := engA.DiffStoredTimelineArchives(ctx, nil, "en", "main", "fork-1", false); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("expected ErrTimelineArchiveNil from DiffStoredTimelineArchives, got %v", err)
	}

	rootSnap, err := engA.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot root: %v", err)
	}
	err = archive.CreateTimeline(ctx, TimelineMeta{
		ID:          "main",
		Name:        "main",
		Seed:        engA.State.Seed,
		PackSimHash: engA.Bundle.SimPackHash(),
		Packs:       engA.Bundle.Order,
		HeadTick:    engA.State.Clock.Tick,
	}, rootSnap)
	if err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}
	gotRoot, err := archive.GetTimeline(ctx, "main")
	if err != nil || gotRoot.ID != "main" {
		t.Fatalf("GetTimeline: got %+v err=%v", gotRoot, err)
	}
	if _, err := archive.GetTimeline(ctx, "missing"); err == nil {
		t.Fatal("expected error fetching missing timeline")
	}

	engA.AttachTimelineArchive(archive, "main")
	engA.AttachTimelineArchive(nil, "main")
	engA.AttachTimelineArchive(archive, "main")

	forkTick := engA.State.Clock.Tick
	forkMeta, err := archive.ForkTimeline(ctx, "main", "fork-1", "fork-1", forkTick, 0, engA.State.ChronSeqCounter, rootSnap)
	if err != nil {
		t.Fatalf("ForkTimeline: %v", err)
	}
	if forkMeta.ParentID != "main" || forkMeta.ForkTick != forkTick {
		t.Fatalf("unexpected fork meta: %+v", forkMeta)
	}

	engB := engA
	_ = engB
	if err := archive.RecordTurn(ctx, "main", TurnBatch{
		HeadTick:     forkTick + 3,
		HeadSeq:      1,
		HeadChronSeq: engA.State.ChronSeqCounter,
		Telemetry: []TelemetryPoint{{
			Tick:     forkTick + 3,
			EntityID: engA.State.ActiveActorID,
			Metric:   "net_worth_usd",
			Value:    1234.5,
		}},
	}); err != nil {
		t.Fatalf("RecordTurn main: %v", err)
	}
	if err := archive.RecordTurn(ctx, "fork-1", TurnBatch{
		HeadTick:     forkTick + 6,
		HeadSeq:      1,
		HeadChronSeq: engA.State.ChronSeqCounter,
		Telemetry: []TelemetryPoint{{
			Tick:     forkTick + 6,
			EntityID: engA.State.ActiveActorID,
			Metric:   "net_worth_usd",
			Value:    2345.0,
		}},
	}); err != nil {
		t.Fatalf("RecordTurn fork-1: %v", err)
	}

	archive.SaveKeyframeAsync("main", forkTick+3, 1, rootSnap)
	if err := archive.FlushAsyncKeyframes(); err != nil {
		t.Fatalf("FlushAsyncKeyframes: %v", err)
	}

	listed, err := archive.ListTimelines(ctx)
	if err != nil || len(listed) != 2 {
		t.Fatalf("ListTimelines: got %d (%v), err=%v", len(listed), listed, err)
	}
	lcaID, lcaTick, err := archive.FindLCA(ctx, "main", "fork-1")
	if err != nil || lcaID != "main" || lcaTick != forkTick {
		t.Fatalf("FindLCA: id=%q tick=%d err=%v (want main@%d)", lcaID, lcaTick, err, forkTick)
	}
	chron, err := archive.QueryActorChronicle(ctx, "fork-1", engA.State.ActiveActorID, 5)
	if err != nil {
		t.Fatalf("QueryActorChronicle: %v", err)
	}
	_ = chron

	diff, err := engA.DiffStoredTimelineArchives(ctx, archive, "en", "main", "fork-1", false)
	if err != nil {
		t.Fatalf("DiffStoredTimelineArchives: %v", err)
	}
	if diff.BranchAID != "main" || diff.BranchBID != "fork-1" || diff.LCABranchID != "main" {
		t.Fatalf("unexpected stored diff result: %+v", diff)
	}
}
