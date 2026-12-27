package storage_test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"birthseed/internal/storage"
)

func TestV2220MigrationV6ToV7AndAspirationProfile(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()

	// 1. Seed a genuine v6 schema database (without v7 typology columns or player_aspiration_profile).
	st, err := storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineStore initial: %v", err)
	}
	dbPath := st.DBPath()
	if err := st.Close(); err != nil {
		t.Fatalf("close initial: %v", err)
	}

	rawDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	// Roll schema back to v6 state by recreating v6 hall_of_fame without v7 columns and dropping v7 table.
	v6DowngradeStmts := []string{
		`DROP TABLE IF EXISTS player_aspiration_profile;`,
		`DROP TABLE IF EXISTS hall_of_fame;`,
		`CREATE TABLE hall_of_fame (
			id TEXT PRIMARY KEY,
			timeline_id TEXT NOT NULL,
			actor_entity_id INTEGER NOT NULL,
			full_name_en TEXT NOT NULL,
			full_name_ru TEXT NOT NULL,
			birth_country_iso3 TEXT NOT NULL,
			birth_city_def_id TEXT NOT NULL,
			final_country_iso3 TEXT NOT NULL,
			final_city_def_id TEXT NOT NULL,
			birth_year INTEGER NOT NULL,
			end_year INTEGER NOT NULL,
			age_years INTEGER NOT NULL,
			outcome TEXT NOT NULL,
			death_cause_key TEXT NOT NULL DEFAULT '',
			launch_mode TEXT NOT NULL,
			quick_start_preset TEXT NOT NULL DEFAULT '',
			scenario_id TEXT NOT NULL DEFAULT '',
			scenario_medal TEXT NOT NULL DEFAULT '',
			is_ironman INTEGER NOT NULL DEFAULT 0,
			verified_ironman INTEGER NOT NULL DEFAULT 0,
			seed INTEGER NOT NULL,
			dynasty_generation INTEGER NOT NULL DEFAULT 1,
			final_net_worth_usd INTEGER NOT NULL DEFAULT 0,
			peak_net_worth_usd INTEGER NOT NULL DEFAULT 0,
			peak_career_def_id TEXT NOT NULL DEFAULT '',
			peak_civic_rung INTEGER NOT NULL DEFAULT 0,
			bucket_completed INTEGER NOT NULL DEFAULT 0,
			bucket_total INTEGER NOT NULL DEFAULT 0,
			chronicle_highlights_json TEXT NOT NULL DEFAULT '[]',
			world_snapshot_tick INTEGER NOT NULL DEFAULT 0,
			archived_at INTEGER NOT NULL,
			children_count INTEGER NOT NULL DEFAULT 0,
			countries_lived INTEGER NOT NULL DEFAULT 1,
			businesses_founded INTEGER NOT NULL DEFAULT 0,
			peak_education REAL NOT NULL DEFAULT 0,
			peak_reputation REAL NOT NULL DEFAULT 0,
			total_charity_usd INTEGER NOT NULL DEFAULT 0,
			total_work_months INTEGER NOT NULL DEFAULT 0,
			UNIQUE(timeline_id, actor_entity_id)
		);`,
		`INSERT INTO hall_of_fame (
			id, timeline_id, actor_entity_id, full_name_en, full_name_ru,
			birth_country_iso3, birth_city_def_id, final_country_iso3, final_city_def_id,
			birth_year, end_year, age_years, outcome, launch_mode, seed, archived_at
		) VALUES ('hof_legacy_v6', 'tl_v6', 7, 'Legacy V6', 'Наследие V6', 'USA', 'nyc', 'USA', 'nyc', 2026, 2096, 70, 'deceased', 'random_birth', 42, 1700000000);`,
		`ALTER TABLE timelines DROP COLUMN launch_options_json;`,
		`DELETE FROM schema_meta WHERE version >= 7;`,
	}
	for _, stmt := range v6DowngradeStmts {
		if _, err := rawDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("exec v6 setup %q: %v", stmt, err)
		}
	}
	_ = rawDB.Close()

	// 2. Re-open with TimelineStore -> must automatically migrate v6 -> v7 cleanly without data loss.
	st2, err := storage.OpenTimelineStore(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineStore v6->v7 upgrade: %v", err)
	}
	defer func() { _ = st2.Close() }()

	legacy, err := st2.GetHallOfFameEntry(ctx, "hof_legacy_v6")
	if err != nil {
		t.Fatalf("GetHallOfFameEntry legacy v6: %v", err)
	}
	if legacy.FullNameEN != "Legacy V6" || legacy.ArchetypeID != "" {
		t.Fatalf("unexpected upgraded v6 record: %+v", legacy)
	}

	// 3. Upsert v7 Hall of Fame record with typology axes + archetype.
	rec := storage.HallOfFameRecord{
		ID: "hof_v7_1", TimelineID: "tl_v7", ActorEntityID: 11,
		FullNameEN: "Elena Horizon", FullNameRU: "Елена Горизонт",
		BirthCountryISO3: "DEU", FinalCountryISO3: "JPN",
		BirthYear: 2026, EndYear: 2108, AgeYears: 82, Outcome: "deceased",
		LaunchMode: "random_birth", DynastyGeneration: 2,
		FinalNetWorthUSD: 420_000_00, PeakNetWorthUSD: 610_000_00,
		AxisHorizon: 74, AxisVenture: 48, AxisDevotion: 62, AxisPurpose: 81,
		ArchetypeID: "GBAC", ArchivedAt: 1700000100,
	}
	if err := st2.UpsertHallOfFame(ctx, rec); err != nil {
		t.Fatalf("UpsertHallOfFame v7: %v", err)
	}
	got, err := st2.GetHallOfFameEntry(ctx, "hof_v7_1")
	if err != nil {
		t.Fatalf("GetHallOfFameEntry v7: %v", err)
	}
	if got.ArchetypeID != "GBAC" || got.AxisHorizon != 74 || got.AxisVenture != 48 || got.AxisDevotion != 62 || got.AxisPurpose != 81 {
		t.Fatalf("v7 typology columns mismatch: %+v", got)
	}

	// 4. Aspiration profile round-trip (unset -> saved -> updated).
	if _, ok, err := st2.LoadAspirationProfile(ctx); err != nil || ok {
		t.Fatalf("expected unset aspiration profile initially, ok=%v err=%v", ok, err)
	}
	asp := storage.AspirationProfileRecord{
		AxisHorizon: 65, AxisVenture: -20, AxisDevotion: -45, AxisPurpose: 72,
		ArchetypeID: "GSKC", ChoicesJSON: "[1,-1,-1,1,0,1,-1,-1,1,-1]",
	}
	if err := st2.SaveAspirationProfile(ctx, asp); err != nil {
		t.Fatalf("SaveAspirationProfile: %v", err)
	}
	gotAsp, ok, err := st2.LoadAspirationProfile(ctx)
	if err != nil || !ok {
		t.Fatalf("LoadAspirationProfile: ok=%v err=%v", ok, err)
	}
	if gotAsp.ArchetypeID != "GSKC" || gotAsp.AxisHorizon != 65 || gotAsp.AxisPurpose != 72 {
		t.Fatalf("aspiration profile mismatch: %+v", gotAsp)
	}

	// 5. Pagination check (Offset/Limit) for large Hall of Fame archives.
	for i := 0; i < 6; i++ {
		_ = st2.UpsertHallOfFame(ctx, storage.HallOfFameRecord{
			ID: fmt.Sprintf("hof_page_%d", i), TimelineID: fmt.Sprintf("tl_p_%d", i), ActorEntityID: 20,
			FullNameEN: fmt.Sprintf("P %d", i), FullNameRU: fmt.Sprintf("П %d", i),
			BirthCountryISO3: "USA", FinalCountryISO3: "USA",
			BirthYear: 2026, EndYear: 2090, AgeYears: 64, Outcome: "retired",
			LaunchMode: "random_birth", ArchetypeID: "RSKM", ArchivedAt: int64(1700001000 + i),
		})
	}
	page, err := st2.QueryHallOfFame(ctx, storage.HallOfFameFilter{Limit: 3, Offset: 2})
	if err != nil || len(page) != 3 {
		t.Fatalf("paginated QueryHallOfFame: len=%d err=%v", len(page), err)
	}
}
