package storage

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450OpenTimelineStoreAndPrepareErrorPaths(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	// 1. state dir blocked by a regular file.
	block1 := filepath.Join(dir, "b1")
	if err := os.MkdirAll(block1, 0o750); err != nil {
		t.Fatalf("mkdir b1: %v", err)
	}
	if err := os.WriteFile(filepath.Join(block1, "state"), []byte("x"), 0o600); err != nil {
		t.Fatalf("write state blocker: %v", err)
	}
	if _, err := OpenTimelineStore(ctx, block1); err == nil {
		t.Fatal("OpenTimelineStore with file at state path must fail")
	}

	// 2. worlddata dir blocked by a regular file.
	block2 := filepath.Join(dir, "b2")
	if err := os.MkdirAll(block2, 0o750); err != nil {
		t.Fatalf("mkdir b2: %v", err)
	}
	if err := os.WriteFile(filepath.Join(block2, "worlddata"), []byte("x"), 0o600); err != nil {
		t.Fatalf("write worlddata blocker: %v", err)
	}
	if _, err := OpenTimelineStore(ctx, block2); err == nil {
		t.Fatal("OpenTimelineStore with file at worlddata path must fail")
	}

	// 3. Cancelled context fails migrations / opening cleanly.
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := OpenTimelineStore(cancelCtx, filepath.Join(dir, "cancelled")); err == nil {
		t.Fatal("OpenTimelineStore with cancelled context must fail")
	}

	// 4. prepareStatements failure for each required table when dropped.
	tables := []string{"command_log", "chronicle_archive", "telemetry_monthly", "timelines", "keyframes"}
	for _, dropTbl := range tables {
		subDir := filepath.Join(dir, "drop_"+dropTbl)
		store, err := OpenTimelineStore(ctx, subDir)
		if err != nil {
			t.Fatalf("OpenTimelineStore(%s): %v", dropTbl, err)
		}
		if err := store.Close(); err != nil {
			t.Fatalf("Close(%s): %v", dropTbl, err)
		}
		rawDB, err := sql.Open("sqlite", sqliteFileURI(filepath.Join(subDir, "state", "timelines.sqlite"), "_pragma=foreign_keys(OFF)"))
		if err != nil {
			t.Fatalf("open raw sqlite: %v", err)
		}
		if _, err := rawDB.ExecContext(ctx, "DROP TABLE "+dropTbl+";"); err != nil {
			_ = rawDB.Close()
			t.Fatalf("DROP TABLE %s: %v", dropTbl, err)
		}
		_ = rawDB.Close()

		if _, err := OpenTimelineStore(ctx, subDir); err == nil {
			t.Errorf("OpenTimelineStore after dropping %s must fail in prepareStatements", dropTbl)
		}
	}

	// 5. runMigrations failure on a pre-existing conflicting table schema.
	badMigDir := filepath.Join(dir, "badmig")
	if err := os.MkdirAll(filepath.Join(badMigDir, "state"), 0o750); err != nil {
		t.Fatalf("mkdir badmig: %v", err)
	}
	badDBPath := filepath.Join(badMigDir, "state", "timelines.sqlite")
	rawDB, err := sql.Open("sqlite", sqliteFileURI(badDBPath, ""))
	if err != nil {
		t.Fatalf("open badmig db: %v", err)
	}
	// Version 2 tries to ALTER TABLE timelines ADD COLUMN is_ironman...; pre-seeding version 1 with a broken timelines table triggers migration exec rollback.
	if _, err := rawDB.ExecContext(ctx, `CREATE TABLE schema_meta (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL); INSERT INTO schema_meta VALUES (1, '2026-01-01T00:00:00Z'); CREATE TABLE timelines (id TEXT PRIMARY KEY, is_ironman INTEGER);`); err != nil {
		_ = rawDB.Close()
		t.Fatalf("seed badmig db: %v", err)
	}
	_ = rawDB.Close()
	if _, err := OpenTimelineStore(ctx, badMigDir); err == nil {
		t.Fatal("OpenTimelineStore with conflicting migration v2 column must fail")
	}

	// 6. applyBtrfsNoCOW on missing path (silent no-op).
	applyBtrfsNoCOW(filepath.Join(dir, "nonexistent_nocow_dir"))
}

func TestV450TimelineStoreCRUDFaultsAndDecodeErrors(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store, err := OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	// CreateTimeline error paths: empty ID, duplicate ID.
	if err := store.CreateTimeline(ctx, TimelineMeta{}, []byte("{}")); err == nil {
		t.Fatal("CreateTimeline empty ID must fail")
	}
	rootMeta := TimelineMeta{ID: "root", Name: "Root", Seed: 1, PackSimHash: "h1", Packs: []string{"core"}}
	if err := store.CreateTimeline(ctx, rootMeta, []byte(`{"tick":0}`)); err != nil {
		t.Fatalf("CreateTimeline root: %v", err)
	}
	if err := store.CreateTimeline(ctx, rootMeta, []byte(`{"tick":0}`)); err == nil {
		t.Fatal("CreateTimeline duplicate ID must fail")
	}

	// ForkTimeline error paths: missing parent, duplicate child.
	if _, err := store.ForkTimeline(ctx, "missing_parent", "c1", "C1", 1, 1, 1, []byte("{}")); err == nil {
		t.Fatal("ForkTimeline missing parent must fail")
	}
	if _, err := store.ForkTimeline(ctx, "root", "root", "Dup", 1, 1, 1, []byte("{}")); err == nil {
		t.Fatal("ForkTimeline duplicate child ID must fail")
	}

	// RenameTimeline error paths: empty ID, empty name, missing ID, then valid rename.
	if _, err := store.RenameTimeline(ctx, " ", "New"); !errors.Is(err, ErrTimelineNotFound) {
		t.Fatalf("RenameTimeline empty ID = %v", err)
	}
	if _, err := store.RenameTimeline(ctx, "root", " "); err == nil {
		t.Fatal("RenameTimeline empty name must fail")
	}
	if _, err := store.RenameTimeline(ctx, "missing", "New"); !errors.Is(err, ErrTimelineNotFound) {
		t.Fatalf("RenameTimeline missing ID = %v", err)
	}
	renamed, err := store.RenameTimeline(ctx, "root", "Renamed Root")
	if err != nil || renamed.Name != "Renamed Root" {
		t.Fatalf("RenameTimeline valid = (%+v, %v)", renamed, err)
	}

	// RecordTurn with Cause, Telemetry, Commands + idempotency key, then duplicate chronicle PK error.
	cause := kernel.NewTextRef("cause.key", nil)
	batch := TurnBatch{
		Commands: []kernel.CommandEnvelope{
			{TimelineID: "root", SeqNo: 1, Tick: 1, Type: "advance", Payload: json.RawMessage(`{}`)},
		},
		CommandMeta: map[uint64]CommandLogMeta{
			1: {IdempotencyKey: "idem-1", ResultJSON: json.RawMessage(`{"ok":true}`)},
		},
		NewChronicle: []kernel.ChronicleEntry{
			{Tick: 1, Seq: 1, ActorID: 1, Category: "life", Text: kernel.NewTextRef("k1", nil), Cause: &cause},
		},
		Telemetry: []TelemetryPoint{
			{Tick: 1, EntityID: 1, Metric: "cash", Value: 100.5},
		},
		HeadTick:     1,
		HeadSeq:      1,
		HeadChronSeq: 1,
	}
	if err := store.RecordTurn(ctx, "root", batch); err != nil {
		t.Fatalf("RecordTurn valid: %v", err)
	}
	// Duplicate chronicle entry seq triggers rollback cleanly.
	if err := store.RecordTurn(ctx, "root", TurnBatch{
		NewChronicle: []kernel.ChronicleEntry{
			{Tick: 1, Seq: 1, ActorID: 1, Category: "life", Text: kernel.NewTextRef("k1", nil)},
		},
		HeadTick:     1,
		HeadSeq:      1,
		HeadChronSeq: 1,
	}); err == nil {
		t.Fatal("RecordTurn duplicate chronicle seq must fail")
	}
	// Telemetry FK violation triggers rollback cleanly.
	if err := store.RecordTurn(ctx, "nonexistent_tl", TurnBatch{
		Telemetry: []TelemetryPoint{{Tick: 1, EntityID: 1, Metric: "cash", Value: 1}},
		HeadTick:  1,
	}); err == nil {
		t.Fatal("RecordTurn FK violation on telemetry must fail")
	}

	// Fork a child branch, then delete the parent to exercise DeleteTimeline child-reparenting and migration SQL.
	if _, err := store.ForkTimeline(ctx, "root", "child", "Child", 1, 1, 1, []byte(`{"tick":1}`)); err != nil {
		t.Fatalf("ForkTimeline child: %v", err)
	}
	if _, err := store.ForkTimeline(ctx, "child", "grandchild", "Grandchild", 1, 1, 1, []byte(`{"tick":1}`)); err != nil {
		t.Fatalf("ForkTimeline grandchild: %v", err)
	}
	if err := store.DeleteTimeline(ctx, " "); !errors.Is(err, ErrTimelineNotFound) {
		t.Fatalf("DeleteTimeline blank = %v", err)
	}
	if err := store.DeleteTimeline(ctx, "missing_tl"); !errors.Is(err, ErrTimelineNotFound) {
		t.Fatalf("DeleteTimeline missing = %v", err)
	}
	if err := store.DeleteTimeline(ctx, "child"); err != nil {
		t.Fatalf("DeleteTimeline middle node child: %v", err)
	}
	gc, err := store.GetTimeline(ctx, "grandchild")
	if err != nil || gc.ParentID != "root" {
		t.Fatalf("grandchild should be reparented to root, got (%+v, %v)", gc, err)
	}

	// Hall of Fame & Aspiration & SeenPanels edge cases.
	if err := store.UpsertHallOfFame(ctx, HallOfFameRecord{}); err == nil {
		t.Fatal("UpsertHallOfFame missing keys must fail")
	}
	if err := store.UpsertHallOfFame(ctx, HallOfFameRecord{
		TimelineID: "root", ActorEntityID: 1, FullNameEN: "A", IsIronman: true, VerifiedIronman: true,
		ScenarioID: "s1", ScenarioMedal: "gold", DynastyGeneration: 2, AgeYears: 80, PeakNetWorthUSD: 1000,
	}); err != nil {
		t.Fatalf("UpsertHallOfFame valid: %v", err)
	}
	hof, err := store.QueryHallOfFame(ctx, HallOfFameFilter{Limit: 99999, Offset: -5, SortBy: "medal", FilterMode: "dynasties"})
	if err != nil || len(hof) != 1 {
		t.Fatalf("QueryHallOfFame extreme limit/offset = (%d, %v)", len(hof), err)
	}
	if err := store.SaveAspirationProfile(ctx, AspirationProfileRecord{ArchetypeID: "builder"}); err != nil {
		t.Fatalf("SaveAspirationProfile valid: %v", err)
	}

	// SeenPanels: skip blanks and sentinel; idempotent second SeedSeenPanels.
	if err := store.SeedSeenPanels(ctx, "root", 1, []string{" ", uiSeenPanelsSeedSentinel, "career"}, 1); err != nil {
		t.Fatalf("SeedSeenPanels: %v", err)
	}
	if err := store.SeedSeenPanels(ctx, "root", 1, []string{"finance"}, 2); err != nil {
		t.Fatalf("SeedSeenPanels repeat: %v", err)
	}
	if err := store.MarkPanelsSeen(ctx, "root", 1, []string{" ", uiSeenPanelsSeedSentinel, "health"}, 3); err != nil {
		t.Fatalf("MarkPanelsSeen: %v", err)
	}
	seen, err := store.GetSeenPanels(ctx, "root", 1)
	if err != nil || len(seen) != 2 || seen[0] != "career" || seen[1] != "health" {
		t.Fatalf("GetSeenPanels = (%v, %v)", seen, err)
	}

	// Corrupt text_json, cause_json, and packs_json directly to exercise JSON decode error branches.
	if _, err := store.writer.ExecContext(ctx, `UPDATE chronicle_archive SET cause_json = '{bad' WHERE timeline_id = 'root' AND entry_seq = 1;`); err != nil {
		t.Fatalf("corrupt cause_json: %v", err)
	}
	if _, err := store.QueryChronicle(ctx, "root", 10); err == nil {
		t.Fatal("QueryChronicle with corrupt cause_json must fail")
	}
	actor1 := kernel.EntityID(1)
	if _, _, err := store.QueryChroniclePageScoped(ctx, "root", &actor1, 0, 9999, "personal"); err == nil {
		t.Fatal("QueryChroniclePageScoped with corrupt cause_json must fail")
	}
	if _, err := store.writer.ExecContext(ctx, `UPDATE chronicle_archive SET text_json = '{bad' WHERE timeline_id = 'root' AND entry_seq = 1;`); err != nil {
		t.Fatalf("corrupt text_json: %v", err)
	}
	if _, err := store.QueryChronicle(ctx, "root", 10); err == nil {
		t.Fatal("QueryChronicle with corrupt text_json must fail")
	}
	if _, _, err := store.QueryChroniclePageScoped(ctx, "root", nil, 0, 0, "all"); err == nil {
		t.Fatal("QueryChroniclePageScoped with corrupt text_json must fail")
	}
	if _, err := store.writer.ExecContext(ctx, `UPDATE timelines SET packs_json = '{bad' WHERE id = 'root';`); err != nil {
		t.Fatalf("corrupt packs_json: %v", err)
	}
	if _, err := store.ListTimelines(ctx); err == nil {
		t.Fatal("ListTimelines with corrupt packs_json must fail")
	}

	// InjectCommandLogWriteFault + SaveKeyframeSync error on cancelled ctx.
	if err := InjectCommandLogWriteFault(ctx, dir); err != nil {
		t.Fatalf("InjectCommandLogWriteFault: %v", err)
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if err := store.SaveKeyframeSync(cancelCtx, "root", 2, 2, []byte("{}")); err == nil {
		t.Fatal("SaveKeyframeSync cancelled ctx must fail")
	}
	if _, err := store.QueryTelemetry(cancelCtx, "root", 1, "cash"); err == nil {
		t.Fatal("QueryTelemetry cancelled ctx must fail")
	}
	if _, err := store.QueryTelemetryBatch(cancelCtx, "root", 1, []string{"cash"}); err == nil {
		t.Fatal("QueryTelemetryBatch cancelled ctx must fail")
	}
	if _, err := store.QueryHallOfFame(cancelCtx, HallOfFameFilter{}); err == nil {
		t.Fatal("QueryHallOfFame cancelled ctx must fail")
	}
	if err := store.SaveAspirationProfile(cancelCtx, AspirationProfileRecord{}); err == nil {
		t.Fatal("SaveAspirationProfile cancelled ctx must fail")
	}
	if err := store.UpsertHallOfFame(cancelCtx, HallOfFameRecord{TimelineID: "root", ActorEntityID: 2}); err == nil {
		t.Fatal("UpsertHallOfFame cancelled ctx must fail")
	}
	if _, err := store.GetSeenPanels(cancelCtx, "root", 1); err == nil {
		t.Fatal("GetSeenPanels cancelled ctx must fail")
	}
	if err := store.MarkPanelsSeen(cancelCtx, "root", 1, []string{"x"}, 1); err == nil {
		t.Fatal("MarkPanelsSeen cancelled ctx must fail")
	}
	if err := store.SeedSeenPanels(cancelCtx, "root", 99, []string{"x"}, 1); err == nil {
		t.Fatal("SeedSeenPanels cancelled ctx must fail")
	}
	if _, err := store.LoadCommandsAfter(cancelCtx, "root", 0, ""); err == nil {
		t.Fatal("LoadCommandsAfter cancelled ctx must fail")
	}
	if _, err := store.RenameTimeline(cancelCtx, "root", "x"); err == nil {
		t.Fatal("RenameTimeline cancelled ctx must fail")
	}

	// Close idempotency.
	if err := store.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}

func TestV450GzipAndFullEarthHelpers(t *testing.T) {
	// Invalid gzip (cold + pooled reader).
	if _, err := DecompressGzip([]byte("not-gzip")); err == nil {
		t.Fatal("DecompressGzip invalid header must fail")
	}
	// Valid compress/decompress populates gzipReaderPool, then invalid header exercises pooled Reset error.
	gz, err := CompressGzip([]byte("hello world"))
	if err != nil {
		t.Fatalf("CompressGzip: %v", err)
	}
	if raw, err := DecompressGzip(gz); err != nil || string(raw) != "hello world" {
		t.Fatalf("DecompressGzip roundtrip = (%q, %v)", string(raw), err)
	}
	if _, err := DecompressGzip([]byte("still-not-gzip")); err == nil {
		t.Fatal("DecompressGzip pooled invalid header must fail")
	}
	// Truncated gzip body triggers io.ReadAll error.
	if _, err := DecompressGzip(gz[:len(gz)-4]); err == nil {
		t.Fatal("DecompressGzip truncated stream must fail")
	}
	// Oversized decompressed payload triggers ErrSnapshotTooLarge bomb guard.
	huge := make([]byte, MaxDecompressedSnapshotBytes+64)
	hugeGZ, err := CompressGzip(huge)
	if err != nil {
		t.Fatalf("CompressGzip huge: %v", err)
	}
	if _, err := DecompressGzip(hugeGZ); !errors.Is(err, ErrSnapshotTooLarge) {
		t.Fatalf("DecompressGzip bomb = %v, want ErrSnapshotTooLarge", err)
	}

	// FullEarth registry nil guard + MatchesBirthRegion default branch.
	origFE := fullEarthRegistry.Load()
	t.Cleanup(func() { fullEarthRegistry.Store(origFE) })
	SetFullEarthData(nil)
	if DefaultWorldDataDigest() != "" {
		t.Fatal("DefaultWorldDataDigest after SetFullEarthData(nil) must be empty")
	}
	SetFullEarthData(&FullEarthTableData{
		Countries: []WorldCountryRecord{
			{ISO3: "USA", NameEN: "United States", NameRU: "США", Region: "north_america", CurrencyCode: "usd", CurrencySymbol: "$", BaseFX: 1.0},
		},
		Cities: []WorldCityRecord{
			{ID: "world:city:usa_nyc", CountryISO3: "USA", NameEN: "New York", NameRU: "Нью-Йорк", Population: 8000000},
		},
	})
	if DefaultWorldDataDigest() == "" {
		t.Fatal("DefaultWorldDataDigest after SetFullEarthData non-empty must be non-empty")
	}
	if !MatchesBirthRegion("USA", "north_america", "unknown_region") {
		t.Fatal("MatchesBirthRegion unknown filter must default to true")
	}
}

func minimalValidBundleV3() WorldDataBundleV3 {
	return WorldDataBundleV3{
		Countries: []WorldCountryRecord{
			{ISO3: "BBB", NameEN: "B", NameRU: "Б", Region: "europe", CurrencyCode: "eur", CurrencySymbol: "€", BaseFX: 0.9},
			{ISO3: "AAA", NameEN: "A", NameRU: "А", Region: "europe", CurrencyCode: "usd", CurrencySymbol: "$", BaseFX: 1.0},
		},
		Cities: []WorldCityRecord{
			{ID: "c2", CountryISO3: "BBB", NameEN: "City2", NameRU: "Город2", Population: 1000},
			{ID: "c1", CountryISO3: "AAA", NameEN: "City1", NameRU: "Город1", Population: 2000},
		},
		Historical: []HistoricalSeriesPoint{
			{CountryISO3: "AAA", Year: 2020, GDPPerCapitaUSD: 50000},
			{CountryISO3: "AAA", Year: 2010, GDPPerCapitaUSD: 40000},
		},
		Attributions: []DataAttribution{
			{SourceID: "s2", Name: "S2", License: "CC-BY-4.0"},
			{SourceID: "s1", Name: "S1", License: "CC0-1.0"},
		},
		Refs: WorldDataV3RefTables{
			CountryEthnicities: []CountryEthnicityRow{
				{CountryISO3: "AAA", EthnicityID: "e2", WeightBPS: 4000},
				{CountryISO3: "AAA", EthnicityID: "e1", WeightBPS: 6000},
			},
			CityEthnicities: []CityEthnicityRow{
				{CityID: "c1", EthnicityID: "e2", WeightBPS: 5000},
				{CityID: "c1", EthnicityID: "e1", WeightBPS: 5000},
			},
			CountryReligions: []CountryReligionRow{
				{CountryISO3: "AAA", ReligionID: "r2", WeightBPS: 5000},
				{CountryISO3: "AAA", ReligionID: "r1", WeightBPS: 5000},
			},
			CountryReligionProfiles: []CountryReligionProfileRow{
				{CountryISO3: "BBB"},
				{CountryISO3: "AAA"},
			},
			HeritageReligionConditionals: []HeritageReligionConditionalRow{
				{CountryISO3: "AAA", EthnicityID: "e1", ReligionID: "r2", WeightBPS: 5000},
				{CountryISO3: "AAA", EthnicityID: "e1", ReligionID: "r1", WeightBPS: 5000},
			},
			CountryLanguages: []CountryLanguageRow{
				{CountryISO3: "AAA", LangID: "l2", SpeakerShareBPS: 4000},
				{CountryISO3: "AAA", LangID: "l1", IsOfficial: true, SpeakerShareBPS: 6000},
			},
			CountryEducationTuition: []CountryEducationTuitionRow{
				{CountryISO3: "BBB"},
				{CountryISO3: "AAA"},
			},
			CountryConscription: []CountryConscriptionRow{
				{CountryISO3: "BBB"},
				{CountryISO3: "AAA"},
			},
			CountryMobility: []CountryMobilityRow{
				{CountryISO3: "BBB", PassportTier: 2},
				{CountryISO3: "AAA", PassportTier: 1},
			},
		},
	}
}

func TestV450WorldDataV3WriteVerifyAndQueryErrors(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	// WriteWorldDataSQLiteV3 path errors.
	if err := WriteWorldDataSQLiteV3(ctx, "", minimalValidBundleV3()); err == nil {
		t.Fatal("WriteWorldDataSQLiteV3 empty path must fail")
	}
	blocking := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocking, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	if err := WriteWorldDataSQLiteV3(ctx, filepath.Join(blocking, "w.sqlite"), minimalValidBundleV3()); err == nil {
		t.Fatal("WriteWorldDataSQLiteV3 blocked parent dir must fail")
	}
	// Target path is an existing non-empty directory -> os.Rename error.
	targetDir := filepath.Join(dir, "existing_dir")
	if err := os.MkdirAll(targetDir, 0o750); err != nil {
		t.Fatalf("mkdir targetDir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(targetDir, "keep"), []byte("1"), 0o600); err != nil {
		t.Fatalf("write keep: %v", err)
	}
	if err := WriteWorldDataSQLiteV3(ctx, targetDir, minimalValidBundleV3()); err == nil || !strings.Contains(err.Error(), "rename") {
		t.Fatalf("WriteWorldDataSQLiteV3 rename over dir = %v", err)
	}

	// Duplicate PK errors for countries, cities, and every single V3 ref table!
	dupTests := []struct {
		name   string
		mutate func(*WorldDataBundleV3)
	}{
		{"dup_country", func(b *WorldDataBundleV3) { b.Countries = append(b.Countries, b.Countries[0]) }},
		{"dup_city", func(b *WorldDataBundleV3) { b.Cities = append(b.Cities, b.Cities[0]) }},
		{"dup_country_eth", func(b *WorldDataBundleV3) {
			b.Refs.CountryEthnicities = append(b.Refs.CountryEthnicities, b.Refs.CountryEthnicities[0])
		}},
		{"dup_city_eth", func(b *WorldDataBundleV3) {
			b.Refs.CityEthnicities = append(b.Refs.CityEthnicities, b.Refs.CityEthnicities[0])
		}},
		{"dup_country_rel", func(b *WorldDataBundleV3) {
			b.Refs.CountryReligions = append(b.Refs.CountryReligions, b.Refs.CountryReligions[0])
		}},
		{"dup_rel_prof", func(b *WorldDataBundleV3) {
			b.Refs.CountryReligionProfiles = append(b.Refs.CountryReligionProfiles, b.Refs.CountryReligionProfiles[0])
		}},
		{"dup_her_rel", func(b *WorldDataBundleV3) {
			b.Refs.HeritageReligionConditionals = append(b.Refs.HeritageReligionConditionals, b.Refs.HeritageReligionConditionals[0])
		}},
		{"dup_lang", func(b *WorldDataBundleV3) {
			b.Refs.CountryLanguages = append(b.Refs.CountryLanguages, b.Refs.CountryLanguages[0])
		}},
		{"dup_tuition", func(b *WorldDataBundleV3) {
			b.Refs.CountryEducationTuition = append(b.Refs.CountryEducationTuition, b.Refs.CountryEducationTuition[0])
		}},
		{"dup_conscription", func(b *WorldDataBundleV3) {
			b.Refs.CountryConscription = append(b.Refs.CountryConscription, b.Refs.CountryConscription[0])
		}},
		{"dup_mobility", func(b *WorldDataBundleV3) {
			b.Refs.CountryMobility = append(b.Refs.CountryMobility, b.Refs.CountryMobility[0])
		}},
	}
	for _, tc := range dupTests {
		b := minimalValidBundleV3()
		tc.mutate(&b)
		if err := WriteWorldDataSQLiteV3(ctx, filepath.Join(dir, tc.name+".sqlite"), b); err == nil {
			t.Errorf("WriteWorldDataSQLiteV3(%s) must fail on duplicate PK", tc.name)
		}
	}

	// Write valid bundle (also exercises canonicalizeBundleForDigest multi-row comparators).
	goodPath := filepath.Join(dir, "good.sqlite")
	b := minimalValidBundleV3()
	if err := WriteWorldDataSQLiteV3(ctx, goodPath, b); err != nil {
		t.Fatalf("WriteWorldDataSQLiteV3 valid: %v", err)
	}
	// Equal-key tie-breaker in canonicalizeBundleForDigest.
	_ = canonicalizeBundleForDigest(b)

	// OpenWorldDataStoreVerified error paths: missing file, hash mismatch, wrong version, missing meta table.
	if _, err := OpenWorldDataStoreVerified(ctx, filepath.Join(dir, "nope.sqlite"), ""); err == nil {
		t.Fatal("OpenWorldDataStoreVerified missing file must fail")
	}
	if _, err := OpenWorldDataStoreVerified(ctx, goodPath, strings.Repeat("0", 64)); !errors.Is(err, ErrWorldDataSchema) {
		t.Fatalf("OpenWorldDataStoreVerified hash mismatch = %v", err)
	}
	if os.Geteuid() != 0 {
		noRead := filepath.Join(dir, "noread.sqlite")
		if err := os.WriteFile(noRead, []byte("x"), 0o000); err != nil {
			t.Fatalf("write noread: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(noRead, 0o600) })
		if _, err := OpenWorldDataStoreVerified(ctx, noRead, strings.Repeat("a", 64)); err == nil {
			t.Fatal("OpenWorldDataStoreVerified unreadable file must fail")
		}
	}
	wrongVer := filepath.Join(dir, "wrongver.sqlite")
	if err := WriteWorldDataSQLiteV3(ctx, wrongVer, b); err != nil {
		t.Fatalf("WriteWorldDataSQLiteV3 wrongver: %v", err)
	}
	rawW, err := sql.Open("sqlite", sqliteFileURI(wrongVer, ""))
	if err != nil {
		t.Fatalf("open wrongver: %v", err)
	}
	_, _ = rawW.ExecContext(ctx, `UPDATE worlddata_meta SET version = 99;`)
	_ = rawW.Close()
	if _, err := OpenWorldDataStoreVerified(ctx, wrongVer, ""); !errors.Is(err, ErrWorldDataSchema) {
		t.Fatalf("OpenWorldDataStoreVerified wrong version = %v", err)
	}

	// Verify ReadV3RefTables error propagation when each of the 9 ref tables is dropped.
	refTables := []string{
		"country_ethnicities",
		"city_ethnicities",
		"country_religions",
		"country_religion_profiles",
		"heritage_religion_conditionals",
		"country_languages",
		"country_education_tuition",
		"country_conscription",
		"country_mobility",
	}
	for _, dropTbl := range refTables {
		p := filepath.Join(dir, "drop_ref_"+dropTbl+".sqlite")
		if err := WriteWorldDataSQLiteV3(ctx, p, b); err != nil {
			t.Fatalf("write %s: %v", dropTbl, err)
		}
		raw, err := sql.Open("sqlite", sqliteFileURI(p, ""))
		if err != nil {
			t.Fatalf("open %s: %v", dropTbl, err)
		}
		_, _ = raw.ExecContext(ctx, "DROP TABLE "+dropTbl+";")
		_ = raw.Close()

		wds, err := OpenWorldDataStore(ctx, p)
		if err != nil {
			t.Fatalf("OpenWorldDataStore(%s): %v", dropTbl, err)
		}
		if _, err := wds.ReadV3RefTables(ctx); err == nil {
			t.Errorf("ReadV3RefTables after dropping %s must fail", dropTbl)
		}
		_ = wds.Close()
	}

	// Verify query error paths on closed WorldDataStore + scanWorldCities error path.
	wds, err := OpenWorldDataStore(ctx, goodPath)
	if err != nil {
		t.Fatalf("OpenWorldDataStore good: %v", err)
	}
	refs, err := wds.ReadV3RefTables(ctx)
	if err != nil || len(refs.CountryEthnicities) != 2 {
		t.Fatalf("ReadV3RefTables valid = (%d, %v)", len(refs.CountryEthnicities), err)
	}
	if err := wds.Close(); err != nil {
		t.Fatalf("Close good: %v", err)
	}
	if _, err := wds.ListCountries(ctx); err == nil {
		t.Fatal("ListCountries on closed store must fail")
	}
	if _, err := wds.ListAllHistorical(ctx); err == nil {
		t.Fatal("ListAllHistorical on closed store must fail")
	}
	if _, err := wds.HistoricalSeries(ctx, "AAA"); err == nil {
		t.Fatal("HistoricalSeries on closed store must fail")
	}
	if _, err := wds.Attributions(ctx); err == nil {
		t.Fatal("Attributions on closed store must fail")
	}
	if _, err := wds.ListCities(ctx, 10); err == nil {
		t.Fatal("ListCities on closed store must fail")
	}
	_ = bytes.NewReader(nil)
}

func TestV450StorageTriggerRollbacksAndScanErrors(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	// 1. Trigger-driven rollback coverage on TimelineStore (Hall of Fame, Aspiration, CreateTimeline keyframes,
	// RenameTimeline, RecordTurn head update, DeleteTimeline all 6 stages, SeenPanels, and async keyframe error on Delete/Close).
	store, err := OpenTimelineStore(ctx, filepath.Join(dir, "triggers"))
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	root := TimelineMeta{ID: "root", Name: "Root", Seed: 1, PackSimHash: "h1", Packs: []string{"core"}}
	if err := store.CreateTimeline(ctx, root, []byte(`{}`)); err != nil {
		t.Fatalf("CreateTimeline root: %v", err)
	}
	if err := store.RecordTurn(ctx, "root", TurnBatch{
		Commands: []kernel.CommandEnvelope{
			{TimelineID: "root", SeqNo: 1, Tick: 1, Type: "a", Payload: json.RawMessage(`{}`)},
		},
		NewChronicle: []kernel.ChronicleEntry{
			{Tick: 1, Seq: 1, ActorID: 1, Category: "life", Text: kernel.NewTextRef("k1", nil)},
			{Tick: 2, Seq: 2, ActorID: 1, Category: "life", Text: kernel.NewTextRef("k2", nil)},
			{Tick: 3, Seq: 3, ActorID: 1, Category: "life", Text: kernel.NewTextRef("k3", nil)},
		},
		Telemetry: []TelemetryPoint{
			{Tick: 1, EntityID: 1, Metric: "cash", Value: 10},
		},
		HeadTick:     3,
		HeadSeq:      1,
		HeadChronSeq: 3,
	}); err != nil {
		t.Fatalf("RecordTurn seed: %v", err)
	}
	// Pagination hasMore=true (3 chronicle rows, limit=2).
	page, hasMore, err := store.QueryChroniclePageScoped(ctx, "root", nil, 0, 2, "all")
	if err != nil || !hasMore || len(page) != 2 {
		t.Fatalf("QueryChroniclePageScoped hasMore = (len=%d, hasMore=%v, err=%v)", len(page), hasMore, err)
	}
	if _, err := store.ForkTimeline(ctx, "root", "child", "Child", 3, 1, 3, []byte(`{}`)); err != nil {
		t.Fatalf("ForkTimeline child: %v", err)
	}

	execSQL := func(q string) {
		t.Helper()
		if _, err := store.writer.ExecContext(ctx, q); err != nil {
			t.Fatalf("exec %q: %v", q, err)
		}
	}

	// UpsertHallOfFame trigger rollback.
	execSQL(`CREATE TRIGGER trig_hof BEFORE INSERT ON hall_of_fame BEGIN SELECT RAISE(ABORT, 'hof fault'); END;`)
	if err := store.UpsertHallOfFame(ctx, HallOfFameRecord{TimelineID: "root", ActorEntityID: 1}); err == nil {
		t.Fatal("UpsertHallOfFame trigger must fail")
	}
	execSQL(`DROP TRIGGER trig_hof;`)

	// SaveAspirationProfile trigger rollback.
	execSQL(`CREATE TRIGGER trig_asp BEFORE INSERT ON player_aspiration_profile BEGIN SELECT RAISE(ABORT, 'asp fault'); END;`)
	if err := store.SaveAspirationProfile(ctx, AspirationProfileRecord{ArchetypeID: "a"}); err == nil {
		t.Fatal("SaveAspirationProfile trigger must fail")
	}
	execSQL(`DROP TRIGGER trig_asp;`)

	// CreateTimeline keyframes insert trigger rollback.
	execSQL(`CREATE TRIGGER trig_kf BEFORE INSERT ON keyframes BEGIN SELECT RAISE(ABORT, 'kf fault'); END;`)
	if err := store.CreateTimeline(ctx, TimelineMeta{ID: "kf_fail", Name: "KF"}, []byte(`{}`)); err == nil {
		t.Fatal("CreateTimeline keyframes trigger must fail")
	}
	// DeleteTimeline keyframes migration trigger rollback (line 574).
	if err := store.DeleteTimeline(ctx, "root"); err == nil {
		t.Fatal("DeleteTimeline keyframes migration trigger must fail")
	}
	execSQL(`DROP TRIGGER trig_kf;`)

	// DeleteTimeline command_log, chronicle_archive, telemetry_monthly migration trigger rollbacks.
	for _, tbl := range []string{"command_log", "chronicle_archive", "telemetry_monthly"} {
		execSQL(`CREATE TRIGGER trig_mig BEFORE INSERT ON ` + tbl + ` BEGIN SELECT RAISE(ABORT, 'mig fault'); END;`)
		if err := store.DeleteTimeline(ctx, "root"); err == nil {
			t.Errorf("DeleteTimeline %s migration trigger must fail", tbl)
		}
		execSQL(`DROP TRIGGER trig_mig;`)
	}

	// RenameTimeline, RecordTurn head update, and DeleteTimeline reparent BEFORE UPDATE trigger rollbacks.
	execSQL(`CREATE TRIGGER trig_tl_upd BEFORE UPDATE ON timelines BEGIN SELECT RAISE(ABORT, 'upd fault'); END;`)
	if _, err := store.RenameTimeline(ctx, "root", "Blocked"); err == nil {
		t.Fatal("RenameTimeline update trigger must fail")
	}
	if err := store.RecordTurn(ctx, "root", TurnBatch{HeadTick: 4, HeadSeq: 1, HeadChronSeq: 3}); err == nil {
		t.Fatal("RecordTurn head update trigger must fail")
	}
	if err := store.DeleteTimeline(ctx, "root"); err == nil {
		t.Fatal("DeleteTimeline reparent trigger must fail")
	}
	execSQL(`DROP TRIGGER trig_tl_upd;`)

	// DeleteTimeline delete trigger rollback.
	execSQL(`CREATE TRIGGER trig_tl_del BEFORE DELETE ON timelines BEGIN SELECT RAISE(ABORT, 'del fault'); END;`)
	if err := store.DeleteTimeline(ctx, "child"); err == nil {
		t.Fatal("DeleteTimeline delete trigger must fail")
	}
	execSQL(`DROP TRIGGER trig_tl_del;`)

	// SeenPanels trigger rollbacks (MarkPanelsSeen, SeedSeenPanels sentinel & non-sentinel, and dropped table prepare error).
	execSQL(`CREATE TRIGGER trig_seen_all BEFORE INSERT ON timeline_ui_seen_panels BEGIN SELECT RAISE(ABORT, 'seen fault'); END;`)
	if err := store.MarkPanelsSeen(ctx, "root", 1, []string{"career"}, 1); err == nil {
		t.Fatal("MarkPanelsSeen trigger must fail")
	}
	if err := store.SeedSeenPanels(ctx, "root", 1, []string{"career"}, 1); err == nil {
		t.Fatal("SeedSeenPanels sentinel trigger must fail")
	}
	execSQL(`DROP TRIGGER trig_seen_all;`)
	execSQL(`CREATE TRIGGER trig_seen_panel BEFORE INSERT ON timeline_ui_seen_panels WHEN NEW.panel_key != '__seeded__' BEGIN SELECT RAISE(ABORT, 'panel fault'); END;`)
	if err := store.SeedSeenPanels(ctx, "root", 1, []string{"career"}, 1); err == nil {
		t.Fatal("SeedSeenPanels panel trigger must fail")
	}
	execSQL(`DROP TRIGGER trig_seen_panel;`)

	// Async keyframe error propagated by DeleteTimeline and Close.
	execSQL(`CREATE TRIGGER trig_kf_async BEFORE INSERT ON keyframes BEGIN SELECT RAISE(ABORT, 'async kf fault'); END;`)
	store.SaveKeyframeAsync("root", 99, 99, []byte(`{}`))
	if err := store.DeleteTimeline(ctx, "child"); err == nil {
		t.Fatal("DeleteTimeline must surface prior async keyframe error")
	}
	if err := store.Close(); err == nil {
		t.Fatal("Close must surface prior async keyframe error")
	}

	// 2. Dropped timeline_ui_seen_panels table triggers prepare/count errors in MarkPanelsSeen & SeedSeenPanels.
	store2, err := OpenTimelineStore(ctx, filepath.Join(dir, "drop_seen"))
	if err != nil {
		t.Fatalf("OpenTimelineStore drop_seen: %v", err)
	}
	if _, err := store2.writer.ExecContext(ctx, `DROP TABLE timeline_ui_seen_panels;`); err != nil {
		t.Fatalf("drop timeline_ui_seen_panels: %v", err)
	}
	if err := store2.MarkPanelsSeen(ctx, "root", 1, []string{"career"}, 1); err == nil {
		t.Fatal("MarkPanelsSeen without table must fail")
	}
	if err := store2.SeedSeenPanels(ctx, "root", 1, []string{"career"}, 1); err == nil {
		t.Fatal("SeedSeenPanels without table must fail")
	}
	// Inject type-mismatched values in SQLite columns to trigger rows.Scan error paths cleanly.
	if _, err := store2.writer.ExecContext(ctx, `INSERT INTO timelines(id, name, seed, pack_sim_hash, packs_json, head_tick, head_seq, head_chron_seq, created_at) VALUES ('t1', 'T1', 1, 'h', '[]', 10, 10, 10, 1);`); err != nil {
		t.Fatalf("seed t1: %v", err)
	}
	if _, err := store2.writer.ExecContext(ctx, `INSERT INTO timelines(id, name, parent_id, fork_tick, fork_seq, fork_chron_seq, seed, pack_sim_hash, packs_json, head_tick, head_seq, head_chron_seq, created_at) VALUES ('t2', 'T2', 't1', 'not_int', 0, 0, 1, 'h', '[]', 10, 10, 10, 1);`); err != nil {
		t.Fatalf("seed t2 bad fork_tick: %v", err)
	}
	if err := store2.DeleteTimeline(ctx, "t1"); err == nil {
		t.Fatal("DeleteTimeline with bad child fork_tick scan must fail")
	}
	if _, err := store2.writer.ExecContext(ctx, `INSERT INTO command_log(timeline_id, seq_no, tick, cmd_type, payload_json) VALUES ('t1', 1, 'not_int', 'a', '{}');`); err != nil {
		t.Fatalf("seed bad cmd tick: %v", err)
	}
	if _, err := store2.LoadCommandsAfter(ctx, "t1", 0, ""); err == nil {
		t.Fatal("LoadCommandsAfter with bad tick scan must fail")
	}
	if _, err := store2.writer.ExecContext(ctx, `INSERT INTO chronicle_archive(timeline_id, tick, entry_seq, actor_id, category, world_news, text_json) VALUES ('t1', 'not_int', 1, 1, 'life', 0, '{}');`); err != nil {
		t.Fatalf("seed bad chron tick: %v", err)
	}
	if _, err := store2.QueryChronicle(ctx, "t1", 0); err == nil {
		t.Fatal("QueryChronicle with bad tick scan must fail")
	}
	if _, _, err := store2.QueryChroniclePageScoped(ctx, "t1", nil, 0, 10, "all"); err == nil {
		t.Fatal("QueryChroniclePageScoped with bad tick scan must fail")
	}
	if _, err := store2.writer.ExecContext(ctx, `INSERT INTO telemetry_monthly(timeline_id, tick, entity_id, metric, value) VALUES ('t1', 1, 1, 'cash', 'not_float');`); err != nil {
		t.Fatalf("seed bad telemetry value: %v", err)
	}
	if _, err := store2.QueryTelemetry(ctx, "t1", 1, "cash"); err == nil {
		t.Fatal("QueryTelemetry with bad float scan must fail")
	}
	if _, err := store2.QueryTelemetryBatch(ctx, "t1", 1, []string{"cash"}); err == nil {
		t.Fatal("QueryTelemetryBatch with bad float scan must fail")
	}
	if err := store2.UpsertHallOfFame(ctx, HallOfFameRecord{TimelineID: "t1", ActorEntityID: 1, FullNameEN: "A", LaunchMode: "sandbox"}); err != nil {
		t.Fatalf("seed hof: %v", err)
	}
	if _, err := store2.writer.ExecContext(ctx, `UPDATE hall_of_fame SET actor_entity_id = 'not_int' WHERE timeline_id = 't1';`); err != nil {
		t.Fatalf("corrupt hof actor_entity_id: %v", err)
	}
	if _, err := store2.QueryHallOfFame(ctx, HallOfFameFilter{}); err == nil {
		t.Fatal("QueryHallOfFame with bad int scan must fail")
	}
	_ = store2.Close()

	// 3. WorldDataV3 canonicalize tie-breakers, duplicate historical/attribution, cancelled context, and scan errors across all 13 tables.
	b := minimalValidBundleV3()
	// Add equal-ID/equal-ISO3 pairs so secondary sort keys in canonicalizeBundleForDigest execute.
	b.Cities = append(b.Cities, WorldCityRecord{ID: "c1", CountryISO3: "BBB", NameEN: "Tie", NameRU: "Tie"})
	b.Refs.HeritageReligionConditionals = append(b.Refs.HeritageReligionConditionals,
		HeritageReligionConditionalRow{CountryISO3: "AAA", EthnicityID: "e2", ReligionID: "r1", WeightBPS: 1000})
	_ = canonicalizeBundleForDigest(b)

	// Duplicate historical & attribution errors in WriteWorldDataSQLiteV3.
	bDupHist := minimalValidBundleV3()
	bDupHist.Historical = append(bDupHist.Historical, bDupHist.Historical[0])
	if err := WriteWorldDataSQLiteV3(ctx, filepath.Join(dir, "dup_hist.sqlite"), bDupHist); err == nil {
		t.Fatal("duplicate historical row must fail")
	}
	bDupAttr := minimalValidBundleV3()
	bDupAttr.Attributions = append(bDupAttr.Attributions, bDupAttr.Attributions[0])
	if err := WriteWorldDataSQLiteV3(ctx, filepath.Join(dir, "dup_attr.sqlite"), bDupAttr); err == nil {
		t.Fatal("duplicate attribution row must fail")
	}
	// Cancelled context in WriteWorldDataSQLiteV3.
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if err := WriteWorldDataSQLiteV3(cancelCtx, filepath.Join(dir, "cancel_wd.sqlite"), minimalValidBundleV3()); err == nil {
		t.Fatal("WriteWorldDataSQLiteV3 with cancelled ctx must fail")
	}

	// Scan errors on WorldDataStore tables by inserting text into integer columns on a copy.
	scanDBPath := filepath.Join(dir, "scan_err.sqlite")
	if err := WriteWorldDataSQLiteV3(ctx, scanDBPath, minimalValidBundleV3()); err != nil {
		t.Fatalf("WriteWorldDataSQLiteV3 scan_err: %v", err)
	}
	raw, err := sql.Open("sqlite", sqliteFileURI(scanDBPath, "_pragma=foreign_keys(OFF)&_pragma=ignore_check_constraints(ON)"))
	if err != nil {
		t.Fatalf("open scan_err: %v", err)
	}
	corruptUpdates := []string{
		`UPDATE countries SET population = 'bad' WHERE iso3 = 'AAA';`,
		`UPDATE cities SET population = 'bad' WHERE id = 'c1';`,
		`UPDATE historical_series SET year = 'bad' WHERE country_iso3 = 'AAA' AND year = 2010;`,
		`DROP TABLE data_attributions;`,
		`CREATE TABLE data_attributions (source_id TEXT, name TEXT, license TEXT, url TEXT, citation TEXT);`,
		`INSERT INTO data_attributions VALUES ('s1', NULL, '', '', '');`,
		`UPDATE country_ethnicities SET weight_bps = 'bad' WHERE country_iso3 = 'AAA' AND ethnicity_id = 'e1';`,
		`UPDATE city_ethnicities SET weight_bps = 'bad' WHERE city_id = 'c1' AND ethnicity_id = 'e1';`,
		`UPDATE country_religions SET weight_bps = 'bad' WHERE country_iso3 = 'AAA' AND religion_id = 'r1';`,
		`UPDATE country_religion_profiles SET secular_bps = 'bad' WHERE country_iso3 = 'AAA';`,
		`UPDATE heritage_religion_conditionals SET weight_bps = 'bad' WHERE country_iso3 = 'AAA' AND ethnicity_id = 'e1' AND religion_id = 'r1';`,
		`UPDATE country_languages SET speaker_share_bps = 'bad' WHERE country_iso3 = 'AAA' AND lang_id = 'l1';`,
		`UPDATE country_education_tuition SET blocs_mask = 'bad' WHERE country_iso3 = 'AAA';`,
		`UPDATE country_conscription SET tier = 'bad' WHERE country_iso3 = 'AAA';`,
		`UPDATE country_mobility SET naturalization_years = 'bad' WHERE country_iso3 = 'AAA';`,
	}
	for _, u := range corruptUpdates {
		if _, err := raw.ExecContext(ctx, u); err != nil {
			_ = raw.Close()
			t.Fatalf("corrupt %q: %v", u, err)
		}
	}
	_ = raw.Close()

	wdsBad, err := OpenWorldDataStore(ctx, scanDBPath)
	if err != nil {
		t.Fatalf("OpenWorldDataStore scan_err: %v", err)
	}
	t.Cleanup(func() { _ = wdsBad.Close() })
	if _, err := wdsBad.ListCountries(ctx); err == nil {
		t.Fatal("ListCountries scan error expected")
	}
	if _, err := wdsBad.ListCities(ctx, 0); err == nil {
		t.Fatal("ListCities scan error expected")
	}
	if _, err := wdsBad.HistoricalSeries(ctx, "AAA"); err == nil {
		t.Fatal("HistoricalSeries scan error expected")
	}
	if _, err := wdsBad.ListAllHistorical(ctx); err == nil {
		t.Fatal("ListAllHistorical scan error expected")
	}
	if _, err := wdsBad.Attributions(ctx); err == nil {
		t.Fatal("Attributions scan error expected")
	}
	if _, err := queryCountryEthnicities(ctx, wdsBad.db); err == nil {
		t.Fatal("queryCountryEthnicities scan error expected")
	}
	if _, err := queryCityEthnicities(ctx, wdsBad.db); err == nil {
		t.Fatal("queryCityEthnicities scan error expected")
	}
	if _, err := queryCountryReligions(ctx, wdsBad.db); err == nil {
		t.Fatal("queryCountryReligions scan error expected")
	}
	if _, err := queryCountryReligionProfiles(ctx, wdsBad.db); err == nil {
		t.Fatal("queryCountryReligionProfiles scan error expected")
	}
	if _, err := queryHeritageReligionConditionals(ctx, wdsBad.db); err == nil {
		t.Fatal("queryHeritageReligionConditionals scan error expected")
	}
	if _, err := queryCountryLanguages(ctx, wdsBad.db); err == nil {
		t.Fatal("queryCountryLanguages scan error expected")
	}
	if _, err := queryCountryEducationTuition(ctx, wdsBad.db); err == nil {
		t.Fatal("queryCountryEducationTuition scan error expected")
	}
	if _, err := queryCountryConscription(ctx, wdsBad.db); err == nil {
		t.Fatal("queryCountryConscription scan error expected")
	}
	if _, err := queryCountryMobility(ctx, wdsBad.db); err == nil {
		t.Fatal("queryCountryMobility scan error expected")
	}
}
