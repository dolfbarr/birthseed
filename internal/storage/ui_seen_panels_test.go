package storage_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

func TestUISeenPanelsCRUDAndIdempotentSeeding(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store, err := storage.OpenTimelineStore(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	// Nil / empty argument guards.
	var nilStore *storage.TimelineStore
	if got, err := nilStore.GetSeenPanels(ctx, "tl", 1); err != nil || len(got) != 0 {
		t.Fatalf("nil GetSeenPanels: %v %v", got, err)
	}
	if err := nilStore.MarkPanelsSeen(ctx, "tl", 1, []string{"work"}, 1); err != nil {
		t.Fatalf("nil MarkPanelsSeen: %v", err)
	}
	if err := nilStore.SeedSeenPanels(ctx, "tl", 1, []string{"work"}, 1); err != nil {
		t.Fatalf("nil SeedSeenPanels: %v", err)
	}
	if got, err := store.GetSeenPanels(ctx, "", 0); err != nil || len(got) != 0 {
		t.Fatalf("empty GetSeenPanels: %v %v", got, err)
	}
	if err := store.MarkPanelsSeen(ctx, "tl-1", 10, nil, 0); err != nil {
		t.Fatalf("empty MarkPanelsSeen: %v", err)
	}

	// Create parent timeline row so FK constraint on timeline_id is satisfied.
	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID:          "tl-seen",
		Name:        "Seen Panels",
		Seed:        42,
		PackSimHash: "h1",
	}, []byte(`{"v":1}`)); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}

	// Initial seed records panels + internal sentinel (hidden from GetSeenPanels).
	if err := store.SeedSeenPanels(ctx, "tl-seen", 7, []string{"story", " ", "__seeded__", "finance"}, 0); err != nil {
		t.Fatalf("SeedSeenPanels first: %v", err)
	}
	got, err := store.GetSeenPanels(ctx, "tl-seen", 7)
	if err != nil {
		t.Fatalf("GetSeenPanels: %v", err)
	}
	if !slices.Equal(got, []string{"finance", "story"}) {
		t.Fatalf("GetSeenPanels got %v, want [finance story]", got)
	}

	// Re-seeding the same (timeline, actor) MUST be a no-op so newly unlocked panels remain unseen.
	if err := store.SeedSeenPanels(ctx, "tl-seen", 7, []string{"markets", "politics"}, 12); err != nil {
		t.Fatalf("SeedSeenPanels second: %v", err)
	}
	got, err = store.GetSeenPanels(ctx, "tl-seen", 7)
	if err != nil {
		t.Fatalf("GetSeenPanels after reseed: %v", err)
	}
	if !slices.Equal(got, []string{"finance", "story"}) {
		t.Fatalf("re-seed should not add panels; got %v", got)
	}

	// MarkPanelsSeen inserts new keys, ignores blank/sentinel, and is idempotent.
	if err := store.MarkPanelsSeen(ctx, "tl-seen", 7, []string{"markets", "", "__seeded__", "finance"}, 24); err != nil {
		t.Fatalf("MarkPanelsSeen: %v", err)
	}
	got, err = store.GetSeenPanels(ctx, "tl-seen", 7)
	if err != nil {
		t.Fatalf("GetSeenPanels after mark: %v", err)
	}
	if !slices.Equal(got, []string{"finance", "markets", "story"}) {
		t.Fatalf("GetSeenPanels after mark got %v", got)
	}
}

func TestQueryChroniclePageScopedAndWorldDataVerifiedSHA(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store, err := storage.OpenTimelineStore(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID:          "tl-chron",
		Name:        "Chronicle Scope",
		Seed:        99,
		PackSimHash: "h2",
	}, []byte(`{"v":1}`)); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}
	entries := []kernel.ChronicleEntry{
		{Tick: 1, Seq: 1, ActorID: 5, Category: "life", WorldNews: false, Text: kernel.NewTextRef("k1", nil)},
		{Tick: 2, Seq: 2, ActorID: 0, Category: "world", WorldNews: true, Text: kernel.NewTextRef("k2", nil)},
		{Tick: 3, Seq: 3, ActorID: 5, Category: "career", WorldNews: false, Text: kernel.NewTextRef("k3", nil)},
		{Tick: 4, Seq: 4, ActorID: 99, Category: "life", WorldNews: false, Text: kernel.NewTextRef("k4", nil)},
	}
	if err := store.RecordTurn(ctx, "tl-chron", storage.TurnBatch{
		HeadTick:     4,
		HeadSeq:      1,
		HeadChronSeq: 4,
		NewChronicle: entries,
	}); err != nil {
		t.Fatalf("RecordTurn: %v", err)
	}

	actor := kernel.EntityID(5)
	personal, hasMore, err := store.QueryChroniclePageScoped(ctx, "tl-chron", &actor, 0, 1, "personal_feed")
	if err != nil || len(personal) != 1 || !hasMore || personal[0].Seq != 3 {
		t.Fatalf("personal_feed page 1: len=%d hasMore=%v err=%v", len(personal), hasMore, err)
	}
	personal2, hasMore2, err := store.QueryChroniclePageScoped(ctx, "tl-chron", &actor, 3, 10, "personal_feed")
	if err != nil || len(personal2) != 1 || hasMore2 || personal2[0].Seq != 1 {
		t.Fatalf("personal_feed page 2: len=%d hasMore=%v err=%v", len(personal2), hasMore2, err)
	}
	worldOnly, _, err := store.QueryChroniclePageScoped(ctx, "tl-chron", nil, 0, 0, "world")
	if err != nil || len(worldOnly) != 1 || !worldOnly[0].WorldNews {
		t.Fatalf("world scope: len=%d err=%v", len(worldOnly), err)
	}
	allEntries, _, err := store.QueryChroniclePageScoped(ctx, "tl-chron", nil, 0, 999, "all")
	if err != nil || len(allEntries) != 4 {
		t.Fatalf("all scope: len=%d err=%v", len(allEntries), err)
	}

	// OpenWorldDataStoreVerified with exact SHA-256 passes.
	dbPath := filepath.Join(t.TempDir(), "wd.sqlite")
	if err := storage.WriteWorldDataSQLite(ctx, dbPath, []storage.WorldCountryRecord{
		{ISO3: "USA", NameEN: "United States", NameRU: "США", Region: "north_america", CurrencyCode: "usd", CurrencySymbol: "$", BaseFX: 1.0, Population: 335_000_000, AnnualBirths: 3_600_000, GDPPerCapitaUSD: 82_000, LifeExpectancy: 79.1, Tier: "high"},
	}, nil, nil, nil); err != nil {
		t.Fatalf("WriteWorldDataSQLite: %v", err)
	}
	raw, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	sum := sha256.Sum256(raw)
	st, err := storage.OpenWorldDataStoreVerified(ctx, dbPath, hex.EncodeToString(sum[:]))
	if err != nil {
		t.Fatalf("OpenWorldDataStoreVerified valid sha: %v", err)
	}
	_ = st.Close()

	// SaveAspirationProfile & LoadAspirationProfile round-trip (default ChoicesJSON + UpdatedAt).
	if _, found, err := store.LoadAspirationProfile(ctx); err != nil || found {
		t.Fatalf("expected unset aspiration profile, found=%v err=%v", found, err)
	}
	if err := store.SaveAspirationProfile(ctx, storage.AspirationProfileRecord{
		AxisHorizon: 25, AxisVenture: -10, AxisDevotion: 40, AxisPurpose: 15, ArchetypeID: "builder",
	}); err != nil {
		t.Fatalf("SaveAspirationProfile: %v", err)
	}
	gotProf, found, err := store.LoadAspirationProfile(ctx)
	if err != nil || !found || gotProf.ArchetypeID != "builder" || gotProf.ChoicesJSON != "[]" {
		t.Fatalf("LoadAspirationProfile mismatch: %+v found=%v err=%v", gotProf, found, err)
	}

	// LookupIdempotencyKey empty & miss paths.
	if _, ok, err := store.LookupIdempotencyKey(ctx, "tl-chron", "   "); err != nil || ok {
		t.Fatalf("empty idem key: ok=%v err=%v", ok, err)
	}
	if _, ok, err := store.LookupIdempotencyKey(ctx, "tl-chron", "never-used"); err != nil || ok {
		t.Fatalf("missing idem key: ok=%v err=%v", ok, err)
	}

	// Hall of Fame upsert + get + list + LoadTimelineKeyframeForResume.
	if err := store.UpsertHallOfFame(ctx, storage.HallOfFameRecord{
		ID:               "hof-1",
		TimelineID:       "tl-chron",
		ActorEntityID:    5,
		FullNameEN:       "Ada Test",
		FullNameRU:       "Ада Тест",
		BirthCountryISO3: "USA",
		FinalCountryISO3: "USA",
		AgeYears:         82,
		Outcome:          "deceased",
		LaunchMode:       "custom_birth",
		AxisHorizon:      120,
		AxisVenture:      -120,
	}); err != nil {
		t.Fatalf("UpsertHallOfFame: %v", err)
	}
	if rec, err := store.GetHallOfFameEntry(ctx, "hof-1"); err != nil || rec.FullNameEN != "Ada Test" {
		t.Fatalf("GetHallOfFameEntry: %+v err=%v", rec, err)
	}
	if _, _, _, err := store.LoadTimelineKeyframeForResume(ctx, "tl-chron", 10); err != nil {
		t.Fatalf("LoadTimelineKeyframeForResume: %v", err)
	}
	if _, err := store.GetHallOfFameEntry(ctx, "nonexistent-hof"); err == nil {
		t.Fatal("expected ErrHallOfFameNotFound for nonexistent id")
	}
	for _, fm := range []string{"all", "ironman", "scenarios", "dynasties"} {
		for _, sb := range []string{"net_worth", "age", "generation", "recent", "medal"} {
			if _, err := store.QueryHallOfFame(ctx, storage.HallOfFameFilter{FilterMode: fm, SortBy: sb, Limit: 10}); err != nil {
				t.Fatalf("QueryHallOfFame(%s,%s): %v", fm, sb, err)
			}
		}
	}
	// OpenWorldDataStoreVerified missing file error & non-sqlite error.
	if _, err := storage.OpenWorldDataStoreVerified(ctx, filepath.Join(t.TempDir(), "missing.sqlite"), ""); err == nil {
		t.Fatal("expected error for missing worlddata file")
	}
	badFile := filepath.Join(t.TempDir(), "not_a_db.sqlite")
	_ = os.WriteFile(badFile, []byte("not sqlite"), 0o600)
	if _, err := storage.OpenWorldDataStoreVerified(ctx, badFile, ""); err == nil {
		t.Fatal("expected error for corrupt worlddata file")
	}

	// Verify closed-store error handling paths cleanly return non-nil errors.
	closedStore, err := storage.OpenTimelineStore(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineStore closed: %v", err)
	}
	_ = closedStore.Close()
	if _, err := closedStore.GetSeenPanels(ctx, "tl", 1); err == nil {
		t.Error("expected error on closed GetSeenPanels")
	}
	if err := closedStore.MarkPanelsSeen(ctx, "tl", 1, []string{"x"}, 0); err == nil {
		t.Error("expected error on closed MarkPanelsSeen")
	}
	if err := closedStore.SeedSeenPanels(ctx, "tl", 1, []string{"x"}, 0); err == nil {
		t.Error("expected error on closed SeedSeenPanels")
	}
	if err := closedStore.SaveAspirationProfile(ctx, storage.AspirationProfileRecord{ArchetypeID: "x"}); err == nil {
		t.Error("expected error on closed SaveAspirationProfile")
	}
	if _, _, err := closedStore.QueryChroniclePageScoped(ctx, "tl", nil, 0, 10, "all"); err == nil {
		t.Error("expected error on closed QueryChroniclePageScoped")
	}
	if _, _, _, err := closedStore.LoadTimelineKeyframeForResume(ctx, "tl", 0); err == nil {
		t.Error("expected error on closed LoadTimelineKeyframeForResume")
	}

	// Closed WorldDataStore error paths.
	closedWD, err := storage.OpenWorldDataStore(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenWorldDataStore closed: %v", err)
	}
	_ = closedWD.Close()
	if _, err := closedWD.ListCountries(ctx); err == nil {
		t.Error("expected error on closed ListCountries")
	}
	if _, err := closedWD.ListCitiesByCountry(ctx, "USA"); err == nil {
		t.Error("expected error on closed ListCitiesByCountry")
	}
	if _, err := closedWD.HistoricalSeries(ctx, "USA"); err == nil {
		t.Error("expected error on closed HistoricalSeries")
	}
	if _, err := closedWD.Attributions(ctx); err == nil {
		t.Error("expected error on closed Attributions")
	}
	if _, err := closedWD.ReadV3RefTables(ctx); err == nil {
		t.Error("expected error on closed ReadV3RefTables")
	}
	if _, err := closedWD.SchemaDigest(ctx); err == nil {
		t.Error("expected error on closed SchemaDigest")
	}
	if _, err := closedWD.ListAllHistorical(ctx); err == nil {
		t.Error("expected error on closed ListAllHistorical")
	}
}
