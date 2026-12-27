package storage_test

import (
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

func TestRenameAndDeleteTimelineWithGrandparentReparenting(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()
	store, err := storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	// Create root -> mid -> leaf lineage to exercise full reparenting & data migration on DeleteTimeline.
	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID:                "tl-root",
		Name:              "Root Life",
		Seed:              101,
		PackSimHash:       "h1",
		Packs:             []string{"core"},
		LaunchOptionsJSON: `{"mode":"random_birth","seed":101}`,
	}, []byte(`{"tick":0}`)); err != nil {
		t.Fatalf("CreateTimeline root: %v", err)
	}

	if err := store.RecordTurn(ctx, "tl-root", storage.TurnBatch{
		HeadTick:     4,
		HeadSeq:      2,
		HeadChronSeq: 2,
		Commands: []kernel.CommandEnvelope{
			{SeqNo: 1, Tick: 1, Type: "cmd_a", Payload: json.RawMessage(`{}`)},
			{SeqNo: 2, Tick: 4, Type: "cmd_b", Payload: json.RawMessage(`{}`)},
		},
		NewChronicle: []kernel.ChronicleEntry{
			{Tick: 1, Seq: 1, Category: "macro", Text: kernel.NewTextRef("root.1", nil)},
			{Tick: 4, Seq: 2, Category: "event", Text: kernel.NewTextRef("root.2", nil)},
		},
		Telemetry: []storage.TelemetryPoint{
			{Tick: 1, EntityID: 1, Metric: "nw_usd", Value: 100},
			{Tick: 4, EntityID: 1, Metric: "nw_usd", Value: 400},
		},
	}); err != nil {
		t.Fatalf("RecordTurn root: %v", err)
	}

	// Fork mid from root at tick 4.
	midMeta, err := store.ForkTimeline(ctx, "tl-root", "tl-mid", "Middle Branch", 4, 2, 2, []byte(`{"tick":4}`))
	if err != nil {
		t.Fatalf("ForkTimeline mid: %v", err)
	}
	if midMeta.LaunchOptionsJSON != `{"mode":"random_birth","seed":101}` {
		t.Fatalf("mid lost LaunchOptionsJSON: %q", midMeta.LaunchOptionsJSON)
	}

	if err := store.RecordTurn(ctx, "tl-mid", storage.TurnBatch{
		HeadTick:     8,
		HeadSeq:      4,
		HeadChronSeq: 4,
		Commands: []kernel.CommandEnvelope{
			{SeqNo: 3, Tick: 6, Type: "cmd_mid_1", Payload: json.RawMessage(`{}`)},
			{SeqNo: 4, Tick: 8, Type: "cmd_mid_2", Payload: json.RawMessage(`{}`)},
		},
		NewChronicle: []kernel.ChronicleEntry{
			{Tick: 6, Seq: 3, Category: "event", Text: kernel.NewTextRef("mid.1", nil)},
			{Tick: 8, Seq: 4, Category: "event", Text: kernel.NewTextRef("mid.2", nil)},
		},
		Telemetry: []storage.TelemetryPoint{
			{Tick: 6, EntityID: 1, Metric: "nw_usd", Value: 600},
			{Tick: 8, EntityID: 1, Metric: "nw_usd", Value: 800},
		},
	}); err != nil {
		t.Fatalf("RecordTurn mid: %v", err)
	}
	if err := store.SaveKeyframeSync(ctx, "tl-mid", 6, 3, []byte(`{"tick":6}`)); err != nil {
		t.Fatalf("SaveKeyframeSync mid: %v", err)
	}
	if err := store.MarkPanelsSeen(ctx, "tl-mid", 1, []string{"desk", "money"}, 6); err != nil {
		t.Fatalf("MarkPanelsSeen mid: %v", err)
	}

	// Fork leaf from mid at tick 8.
	if _, err := store.ForkTimeline(ctx, "tl-mid", "tl-leaf", "Leaf Branch", 8, 4, 4, []byte(`{"tick":8}`)); err != nil {
		t.Fatalf("ForkTimeline leaf: %v", err)
	}

	// Test RenameTimeline validation errors + success.
	if _, err := store.RenameTimeline(ctx, "   ", "New"); !errors.Is(err, storage.ErrTimelineNotFound) {
		t.Fatalf("RenameTimeline empty id err = %v, want ErrTimelineNotFound", err)
	}
	if _, err := store.RenameTimeline(ctx, "tl-mid", "   "); err == nil {
		t.Fatal("RenameTimeline empty name should fail")
	}
	if _, err := store.RenameTimeline(ctx, "missing-id", "Valid Name"); !errors.Is(err, storage.ErrTimelineNotFound) {
		t.Fatalf("RenameTimeline missing id err = %v, want ErrTimelineNotFound", err)
	}
	renamed, err := store.RenameTimeline(ctx, "tl-mid", "  Renamed Middle  ")
	if err != nil {
		t.Fatalf("RenameTimeline valid: %v", err)
	}
	if renamed.Name != "Renamed Middle" {
		t.Fatalf("renamed.Name = %q, want %q", renamed.Name, "Renamed Middle")
	}

	// Test DeleteTimeline validation errors.
	if err := store.DeleteTimeline(ctx, "   "); !errors.Is(err, storage.ErrTimelineNotFound) {
		t.Fatalf("DeleteTimeline empty id err = %v, want ErrTimelineNotFound", err)
	}
	if err := store.DeleteTimeline(ctx, "missing-id"); !errors.Is(err, storage.ErrTimelineNotFound) {
		t.Fatalf("DeleteTimeline missing id err = %v, want ErrTimelineNotFound", err)
	}

	// Delete middle branch: leaf must be reparented to tl-root and retain mid's commands/chronicle/telemetry/keyframes.
	if err := store.DeleteTimeline(ctx, "tl-mid"); err != nil {
		t.Fatalf("DeleteTimeline tl-mid: %v", err)
	}
	if _, err := store.GetTimeline(ctx, "tl-mid"); !errors.Is(err, storage.ErrTimelineNotFound) {
		t.Fatalf("deleted tl-mid still retrievable: %v", err)
	}
	leafAfter, err := store.GetTimeline(ctx, "tl-leaf")
	if err != nil {
		t.Fatalf("GetTimeline tl-leaf after mid delete: %v", err)
	}
	if leafAfter.ParentID != "tl-root" || leafAfter.ForkTick != 4 || leafAfter.ForkSeq != 2 {
		t.Fatalf("unexpected reparented leaf meta: %+v", leafAfter)
	}
	cmds, err := store.LoadCommandsAfter(ctx, "tl-leaf", 0, "h1")
	if err != nil {
		t.Fatalf("LoadCommandsAfter leaf: %v", err)
	}
	if len(cmds) != 4 {
		t.Fatalf("expected 4 preserved commands on reparented leaf, got %d", len(cmds))
	}
	pts, err := store.QueryTelemetry(ctx, "tl-leaf", 1, "nw_usd")
	if err != nil {
		t.Fatalf("QueryTelemetry leaf: %v", err)
	}
	if len(pts) != 4 {
		t.Fatalf("expected 4 telemetry points on reparented leaf, got %d", len(pts))
	}

	// Now delete root so leaf becomes an independent root timeline (newParent NULL branch).
	if err := store.DeleteTimeline(ctx, "tl-root"); err != nil {
		t.Fatalf("DeleteTimeline tl-root: %v", err)
	}
	leafRoot, err := store.GetTimeline(ctx, "tl-leaf")
	if err != nil {
		t.Fatalf("GetTimeline tl-leaf after root delete: %v", err)
	}
	if leafRoot.ParentID != "" {
		t.Fatalf("expected leaf to become root (ParentID=''), got %q", leafRoot.ParentID)
	}

	// Finally delete leaf (zero-children branch).
	if err := store.DeleteTimeline(ctx, "tl-leaf"); err != nil {
		t.Fatalf("DeleteTimeline tl-leaf: %v", err)
	}
	list, err := store.ListTimelines(ctx)
	if err != nil {
		t.Fatalf("ListTimelines: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("expected 0 remaining timelines, got %d", len(list))
	}
}

func TestMigrationV8ToV9AndFutureSchemaRejection(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()
	stateDir := filepath.Join(dir, "state")
	if err := os.MkdirAll(stateDir, 0o750); err != nil {
		t.Fatalf("mkdir state: %v", err)
	}
	dbPath := filepath.Join(stateDir, "timelines.sqlite")

	// Open once to build full schema, then downgrade schema to v8 (drop v9 column/row) to verify v8->v9 upgrade path.
	store, err := storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("initial OpenTimelineStore: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close initial store: %v", err)
	}

	rawDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open raw sqlite: %v", err)
	}
	if _, err := rawDB.ExecContext(ctx, `ALTER TABLE timelines DROP COLUMN launch_options_json;`); err != nil {
		_ = rawDB.Close()
		t.Fatalf("drop v9 column: %v", err)
	}
	if _, err := rawDB.ExecContext(ctx, `DELETE FROM schema_meta WHERE version >= 9;`); err != nil {
		_ = rawDB.Close()
		t.Fatalf("delete v9 meta: %v", err)
	}
	if err := rawDB.Close(); err != nil {
		t.Fatalf("close rawDB: %v", err)
	}

	// Re-open via OpenTimelineStore: must cleanly migrate v8 -> v9.
	upgraded, err := storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineStore v8->v9 upgrade: %v", err)
	}
	ver, err := upgraded.SchemaVersion(ctx)
	if err != nil || ver != storage.CurrentSchemaVersion {
		_ = upgraded.Close()
		t.Fatalf("upgraded version = %d (err=%v), want %d", ver, err, storage.CurrentSchemaVersion)
	}
	if err := upgraded.CreateTimeline(ctx, storage.TimelineMeta{
		ID:                "v9-tl",
		Name:              "Post-Migration",
		Seed:              7,
		PackSimHash:       "h",
		Packs:             []string{"core"},
		LaunchOptionsJSON: `{"scenario_id":"startup"}`,
	}, []byte(`{}`)); err != nil {
		_ = upgraded.Close()
		t.Fatalf("CreateTimeline after v9 upgrade: %v", err)
	}
	gotMeta, err := upgraded.GetTimeline(ctx, "v9-tl")
	if err != nil || gotMeta.LaunchOptionsJSON != `{"scenario_id":"startup"}` {
		_ = upgraded.Close()
		t.Fatalf("GetTimeline launch_options_json = %q (err=%v)", gotMeta.LaunchOptionsJSON, err)
	}
	if err := upgraded.Close(); err != nil {
		t.Fatalf("close upgraded: %v", err)
	}

	// Inject future schema version > CurrentSchemaVersion and ensure OpenTimelineStore fails cleanly.
	rawDB2, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open rawDB2: %v", err)
	}
	if _, err := rawDB2.ExecContext(ctx, `INSERT INTO schema_meta(version, applied_at) VALUES (999, '2099-01-01T00:00:00Z');`); err != nil {
		_ = rawDB2.Close()
		t.Fatalf("insert future schema_meta: %v", err)
	}
	_ = rawDB2.Close()

	if _, err := storage.OpenTimelineStore(ctx, dir); err == nil || !strings.Contains(err.Error(), "exceeds supported") {
		t.Fatalf("expected future schema rejection error, got %v", err)
	}
}

func TestClosedStoreAndErrorPathsCoverage(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()
	store, err := storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}

	// Seed a timeline and exercise seen-panels sentinel/whitespace edges & Hall of Fame/AspirationProfile edges.
	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID:          "tl-err",
		Name:        "Edge",
		Seed:        5,
		PackSimHash: "h",
		Packs:       []string{"core"},
	}, []byte(`{"ok":true}`)); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}
	if err := store.SeedSeenPanels(ctx, "tl-err", 42, []string{"", "   ", "__seeded__", "desk", "money"}, 0); err != nil {
		t.Fatalf("SeedSeenPanels: %v", err)
	}
	// Second SeedSeenPanels call is a no-op.
	if err := store.SeedSeenPanels(ctx, "tl-err", 42, []string{"world"}, 1); err != nil {
		t.Fatalf("SeedSeenPanels idempotent: %v", err)
	}
	if err := store.MarkPanelsSeen(ctx, "tl-err", 42, []string{"", " ", "__seeded__", "profile"}, 2); err != nil {
		t.Fatalf("MarkPanelsSeen: %v", err)
	}
	seen, err := store.GetSeenPanels(ctx, "tl-err", 42)
	if err != nil || len(seen) != 3 {
		t.Fatalf("GetSeenPanels = %v (err=%v), want 3 entries", seen, err)
	}
	// Nil/empty guard paths on ui_seen_panels.
	var nilStore *storage.TimelineStore
	if got, err := nilStore.GetSeenPanels(ctx, "tl-err", 42); err != nil || got != nil {
		t.Fatalf("nil GetSeenPanels = (%v, %v)", got, err)
	}
	if err := nilStore.MarkPanelsSeen(ctx, "tl-err", 42, []string{"a"}, 1); err != nil {
		t.Fatalf("nil MarkPanelsSeen = %v", err)
	}
	if err := nilStore.SeedSeenPanels(ctx, "tl-err", 42, []string{"a"}, 1); err != nil {
		t.Fatalf("nil SeedSeenPanels = %v", err)
	}

	// Hall of Fame & AspirationProfile coverage.
	rec := storage.HallOfFameRecord{
		ID:               "hof-1",
		TimelineID:       "tl-err",
		ActorEntityID:    42,
		FullNameEN:       "Ada Vance",
		FullNameRU:       "Ада Вэнс",
		BirthCountryISO3: "USA",
		BirthCityDefID:   "modern:city:nyc",
		FinalCountryISO3: "USA",
		FinalCityDefID:   "modern:city:nyc",
		BirthYear:        2026,
		EndYear:          2099,
		AgeYears:         73,
		Outcome:          "deceased",
		LaunchMode:       "random_birth",
		IsIronman:        true,
		VerifiedIronman:  true,
		Seed:             5,
	}
	if err := store.UpsertHallOfFame(ctx, rec); err != nil {
		t.Fatalf("UpsertHallOfFame: %v", err)
	}
	if _, err := store.GetHallOfFameEntry(ctx, "nonexistent-hof"); !errors.Is(err, storage.ErrHallOfFameNotFound) {
		t.Fatalf("GetHallOfFameEntry missing err = %v, want ErrHallOfFameNotFound", err)
	}
	for _, sortBy := range []string{"net_worth", "age", "generation", "recent", "medal", ""} {
		for _, mode := range []string{"all", "ironman", "scenarios", "dynasties"} {
			if _, err := store.QueryHallOfFame(ctx, storage.HallOfFameFilter{
				FilterMode: mode,
				SortBy:     sortBy,
				Limit:      10,
			}); err != nil {
				t.Fatalf("QueryHallOfFame(%s, %s): %v", mode, sortBy, err)
			}
		}
	}
	if err := store.SaveAspirationProfile(ctx, storage.AspirationProfileRecord{
		AxisHorizon:  2,
		AxisVenture:  -1,
		AxisDevotion: 1,
		AxisPurpose:  3,
		ArchetypeID:  "GSMC",
		ChoicesJSON:  `[{"a":"x"}]`,
	}); err != nil {
		t.Fatalf("SaveAspirationProfile: %v", err)
	}
	if prof, found, err := store.LoadAspirationProfile(ctx); err != nil || !found || prof.ArchetypeID != "GSMC" {
		t.Fatalf("LoadAspirationProfile = (%+v, %v, %v)", prof, found, err)
	}

	// Corrupt a keyframe blob directly to cover decompressGzip error path.
	rawDB, err := sql.Open("sqlite", store.DBPath())
	if err != nil {
		t.Fatalf("open raw sqlite: %v", err)
	}
	if _, err := rawDB.ExecContext(ctx, `UPDATE keyframes SET state_gzip = X'DEADBEEF' WHERE timeline_id = 'tl-err';`); err != nil {
		_ = rawDB.Close()
		t.Fatalf("corrupt keyframe: %v", err)
	}
	_ = rawDB.Close()

	if _, _, _, err := store.LoadNearestKeyframe(ctx, "tl-err", 10); err == nil {
		t.Fatal("expected gzip error on corrupted keyframe")
	}

	// Close store and verify every read/write helper returns clean errors instead of panicking.
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Second Close must be safe.
	_ = store.Close()

	if _, err := store.RenameTimeline(ctx, "tl-err", "AfterClose"); err == nil {
		t.Fatal("expected RenameTimeline error on closed store")
	}
	if err := store.DeleteTimeline(ctx, "tl-err"); err == nil {
		t.Fatal("expected DeleteTimeline error on closed store")
	}
	if _, err := store.ListTimelines(ctx); err == nil {
		t.Fatal("expected ListTimelines error on closed store")
	}
	if _, err := store.LoadCommandsAfter(ctx, "tl-err", 0, "h"); err == nil {
		t.Fatal("expected LoadCommandsAfter error on closed store")
	}
	if _, err := store.GetSeenPanels(ctx, "tl-err", 42); err == nil {
		t.Fatal("expected GetSeenPanels error on closed store")
	}
	if err := store.MarkPanelsSeen(ctx, "tl-err", 42, []string{"x"}, 1); err == nil {
		t.Fatal("expected MarkPanelsSeen error on closed store")
	}
	if err := store.SeedSeenPanels(ctx, "tl-err", 42, []string{"x"}, 1); err == nil {
		t.Fatal("expected SeedSeenPanels error on closed store")
	}
	if err := store.UpsertHallOfFame(ctx, rec); err == nil {
		t.Fatal("expected UpsertHallOfFame error on closed store")
	}
	if _, err := store.QueryHallOfFame(ctx, storage.HallOfFameFilter{}); err == nil {
		t.Fatal("expected QueryHallOfFame error on closed store")
	}
	if _, err := store.GetHallOfFameEntry(ctx, "hof-1"); err == nil {
		t.Fatal("expected GetHallOfFameEntry error on closed store")
	}
	if err := store.SaveAspirationProfile(ctx, storage.AspirationProfileRecord{}); err == nil {
		t.Fatal("expected SaveAspirationProfile error on closed store")
	}
	if _, _, err := store.LoadAspirationProfile(ctx); err == nil {
		t.Fatal("expected LoadAspirationProfile error on closed store")
	}
	if _, err := store.QueryTelemetryBatch(ctx, "tl-err", 1, []string{"nw_usd"}); err == nil {
		t.Fatal("expected QueryTelemetryBatch error on closed store")
	}
	if _, _, err := store.LookupIdempotencyKey(ctx, "tl-err", "k1"); err == nil {
		t.Fatal("expected LookupIdempotencyKey error on closed store")
	}
	if _, _, err := store.QueryChroniclePageScoped(ctx, "tl-err", nil, 0, 10, ""); err == nil {
		t.Fatal("expected QueryChroniclePageScoped error on closed store")
	}

	// OpenTimelineStore on a file-blocked path exercises MkdirAll/open error branch.
	fileBlocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(fileBlocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	if _, err := storage.OpenTimelineStore(ctx, fileBlocker); err == nil {
		t.Fatal("expected OpenTimelineStore error when root is a file")
	}
}

func TestWorldDataV3ErrorPathsAndCanonicalDigest(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	if err := storage.WriteWorldDataSQLiteV3(ctx, "", storage.WorldDataBundleV3{}); err == nil {
		t.Fatal("expected error for empty worlddata path")
	}

	// Write a minimal valid V3 SQLite with all 9 ref tables populated in unsorted order to verify
	// canonicalization sorting + ReadV3RefCounts + ReadV3RefTables + closed-DB error branches.
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "worlddata_v3.sqlite")
	countries, cities, hist, attrs := storage.DefaultFullEarthDataset()
	bundle := storage.WorldDataBundleV3{
		Countries:    countries,
		Cities:       cities,
		Historical:   hist,
		Attributions: attrs,
		Refs: storage.WorldDataV3RefTables{
			CountryEthnicities: []storage.CountryEthnicityRow{
				{CountryISO3: "USA", EthnicityID: "eth_b", WeightBPS: 4000},
				{CountryISO3: "USA", EthnicityID: "eth_a", WeightBPS: 6000},
			},
			CityEthnicities: []storage.CityEthnicityRow{
				{CityID: "modern:city:nyc", EthnicityID: "eth_b", WeightBPS: 5000},
				{CityID: "modern:city:nyc", EthnicityID: "eth_a", WeightBPS: 5000},
			},
			CountryReligions: []storage.CountryReligionRow{
				{CountryISO3: "USA", ReligionID: "rel_b", WeightBPS: 3000},
				{CountryISO3: "USA", ReligionID: "rel_a", WeightBPS: 7000},
			},
			CountryReligionProfiles: []storage.CountryReligionProfileRow{
				{CountryISO3: "USA", SecularBps: 3000, CulturalBps: 3000, ObservantBps: 2500, DevoutBps: 1500},
				{CountryISO3: "DEU", SecularBps: 4500, CulturalBps: 3000, ObservantBps: 1500, DevoutBps: 1000},
			},
			HeritageReligionConditionals: []storage.HeritageReligionConditionalRow{
				{CountryISO3: "USA", EthnicityID: "eth_a", ReligionID: "rel_b", WeightBPS: 4000},
				{CountryISO3: "USA", EthnicityID: "eth_a", ReligionID: "rel_a", WeightBPS: 6000},
			},
			CountryLanguages: []storage.CountryLanguageRow{
				{CountryISO3: "USA", LangID: "es", SpeakerShareBPS: 1300},
				{CountryISO3: "USA", LangID: "en", SpeakerShareBPS: 8700, IsOfficial: true},
			},
			CountryEducationTuition: []storage.CountryEducationTuitionRow{
				{CountryISO3: "USA", EduFamily: "anglo", DomPublicAnnualUSD: 10000},
				{CountryISO3: "DEU", EduFamily: "bologna", DomPublicAnnualUSD: 500},
			},
			CountryConscription: []storage.CountryConscriptionRow{
				{CountryISO3: "USA", Tier: 0, MinAge: 18, MaxAge: 26},
				{CountryISO3: "DEU", Tier: 0, MinAge: 18, MaxAge: 26},
			},
			CountryMobility: []storage.CountryMobilityRow{
				{CountryISO3: "USA", PassportTier: 1, NaturalizationYears: 5},
				{CountryISO3: "DEU", PassportTier: 1, NaturalizationYears: 5},
			},
		},
	}
	if err := storage.WriteWorldDataSQLiteV3(ctx, dbPath, bundle); err != nil {
		t.Fatalf("WriteWorldDataSQLiteV3: %v", err)
	}

	ws, err := storage.OpenWorldDataStoreVerified(ctx, dbPath, "")
	if err != nil {
		t.Fatalf("OpenWorldDataStoreVerified: %v", err)
	}
	counts, err := ws.ReadV3RefCounts(ctx)
	if err != nil {
		_ = ws.Close()
		t.Fatalf("ReadV3RefCounts: %v", err)
	}
	if counts["country_ethnicities"] != 2 || counts["country_languages"] != 2 {
		_ = ws.Close()
		t.Fatalf("unexpected ref counts: %+v", counts)
	}
	refs, err := ws.ReadV3RefTables(ctx)
	if err != nil {
		_ = ws.Close()
		t.Fatalf("ReadV3RefTables: %v", err)
	}
	if len(refs.CountryEthnicities) != 2 || refs.CountryEthnicities[0].EthnicityID != "eth_a" {
		_ = ws.Close()
		t.Fatalf("expected sorted CountryEthnicities, got %+v", refs.CountryEthnicities)
	}
	if err := ws.Close(); err != nil {
		t.Fatalf("close worlddata store: %v", err)
	}

	// Closed WorldDataStore error paths.
	if _, err := ws.ReadV3RefCounts(ctx); err == nil {
		t.Fatal("expected ReadV3RefCounts error on closed db")
	}
	if _, err := ws.ReadV3RefTables(ctx); err == nil {
		t.Fatal("expected ReadV3RefTables error on closed db")
	}
	if _, err := ws.ListCountries(ctx); err == nil {
		t.Fatal("expected ListCountries error on closed db")
	}
	if _, err := ws.ListCities(ctx, 10); err == nil {
		t.Fatal("expected ListCities error on closed db")
	}
	if _, err := ws.SearchCities(ctx, "New", 5); err == nil {
		t.Fatal("expected SearchCities error on closed db")
	}
	if _, err := ws.HistoricalSeries(ctx, "USA"); err == nil {
		t.Fatal("expected HistoricalSeries error on closed db")
	}
	if _, err := ws.Attributions(ctx); err == nil {
		t.Fatal("expected Attributions error on closed db")
	}

	// Digest mismatch check on OpenWorldDataStoreVerified.
	if _, err := storage.OpenWorldDataStoreVerified(ctx, dbPath, "0000000000000000000000000000000000000000000000000000000000000000"); err == nil {
		t.Fatal("expected digest mismatch error")
	}
}
