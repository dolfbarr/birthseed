package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

const CurrentSchemaVersion = 9

type migration struct {
	version int
	stmts   []string
}

var migrations = []migration{
	{
		version: 1,
		stmts: []string{
			`CREATE TABLE IF NOT EXISTS schema_meta (
				version INTEGER PRIMARY KEY,
				applied_at TEXT NOT NULL
			);`,
			`CREATE TABLE IF NOT EXISTS timelines (
				id TEXT PRIMARY KEY,
				name TEXT NOT NULL,
				parent_id TEXT REFERENCES timelines(id),
				fork_tick INTEGER NOT NULL DEFAULT 0,
				fork_seq INTEGER NOT NULL DEFAULT 0,
				fork_chron_seq INTEGER NOT NULL DEFAULT 0,
				seed INTEGER NOT NULL,
				pack_sim_hash TEXT NOT NULL,
				packs_json TEXT NOT NULL,
				head_tick INTEGER NOT NULL DEFAULT 0,
				head_seq INTEGER NOT NULL DEFAULT 0,
				head_chron_seq INTEGER NOT NULL DEFAULT 0,
				created_at INTEGER NOT NULL
			);`,
			`CREATE TABLE IF NOT EXISTS keyframes (
				timeline_id TEXT NOT NULL REFERENCES timelines(id),
				tick INTEGER NOT NULL,
				seq_no INTEGER NOT NULL,
				state_gzip BLOB NOT NULL,
				PRIMARY KEY (timeline_id, tick, seq_no)
			);`,
			`CREATE TABLE IF NOT EXISTS command_log (
				timeline_id TEXT NOT NULL REFERENCES timelines(id),
				seq_no INTEGER NOT NULL,
				tick INTEGER NOT NULL,
				cmd_type TEXT NOT NULL,
				payload_json TEXT NOT NULL,
				PRIMARY KEY (timeline_id, seq_no)
			);`,
			`CREATE TABLE IF NOT EXISTS chronicle_archive (
				timeline_id TEXT NOT NULL REFERENCES timelines(id),
				tick INTEGER NOT NULL,
				entry_seq INTEGER NOT NULL,
				category TEXT NOT NULL,
				text_json TEXT NOT NULL,
				cause_json TEXT,
				PRIMARY KEY (timeline_id, tick, entry_seq)
			);`,
			`CREATE TABLE IF NOT EXISTS telemetry_monthly (
				timeline_id TEXT NOT NULL REFERENCES timelines(id),
				tick INTEGER NOT NULL,
				entity_id INTEGER NOT NULL,
				metric TEXT NOT NULL,
				value REAL NOT NULL,
				PRIMARY KEY (timeline_id, tick, entity_id, metric)
			);`,
			`CREATE INDEX IF NOT EXISTS idx_chronicle_tl_seq ON chronicle_archive(timeline_id, entry_seq);`,
			`CREATE INDEX IF NOT EXISTS idx_telemetry_tl_metric ON telemetry_monthly(timeline_id, entity_id, metric, tick);`,
		},
	},
	{
		version: 2,
		stmts: []string{
			`ALTER TABLE chronicle_archive ADD COLUMN actor_id INTEGER NOT NULL DEFAULT 0;`,
			`CREATE INDEX IF NOT EXISTS idx_chronicle_tl_actor_seq ON chronicle_archive(timeline_id, actor_id, entry_seq);`,
		},
	},
	{
		version: 3,
		stmts: []string{
			`ALTER TABLE timelines ADD COLUMN is_ironman INTEGER NOT NULL DEFAULT 0;`,
			`ALTER TABLE timelines ADD COLUMN scenario_id TEXT NOT NULL DEFAULT '';`,
			`ALTER TABLE timelines ADD COLUMN quick_start_preset TEXT NOT NULL DEFAULT '';`,
			`ALTER TABLE timelines ADD COLUMN world_epoch_year INTEGER NOT NULL DEFAULT 2026;`,
			`CREATE TABLE IF NOT EXISTS hall_of_fame (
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
				UNIQUE(timeline_id, actor_entity_id)
			);`,
			`CREATE INDEX IF NOT EXISTS idx_hof_archived ON hall_of_fame(archived_at DESC);`,
			`CREATE INDEX IF NOT EXISTS idx_hof_networth ON hall_of_fame(final_net_worth_usd DESC);`,
			`CREATE INDEX IF NOT EXISTS idx_hof_scenario ON hall_of_fame(scenario_id, scenario_medal, verified_ironman);`,
			`CREATE INDEX IF NOT EXISTS idx_hof_ironman ON hall_of_fame(verified_ironman, final_net_worth_usd DESC);`,
		},
	},
	{
		version: 4,
		stmts: []string{
			`ALTER TABLE command_log ADD COLUMN idempotency_key TEXT;`,
			`ALTER TABLE command_log ADD COLUMN result_json TEXT NOT NULL DEFAULT '';`,
			`CREATE UNIQUE INDEX IF NOT EXISTS idx_command_log_idempotency ON command_log(timeline_id, idempotency_key) WHERE idempotency_key IS NOT NULL AND idempotency_key != '';`,
		},
	},
	{
		version: 5,
		stmts: []string{
			`CREATE INDEX IF NOT EXISTS idx_hof_peak_nw ON hall_of_fame(peak_net_worth_usd DESC, final_net_worth_usd DESC, id ASC);`,
			`CREATE INDEX IF NOT EXISTS idx_hof_age ON hall_of_fame(age_years DESC, archived_at DESC, id ASC);`,
			`CREATE INDEX IF NOT EXISTS idx_hof_gen ON hall_of_fame(dynasty_generation DESC, peak_net_worth_usd DESC, id ASC);`,
			`CREATE INDEX IF NOT EXISTS idx_hof_is_ironman ON hall_of_fame(is_ironman, archived_at DESC);`,
			`ALTER TABLE chronicle_archive ADD COLUMN world_news INTEGER NOT NULL DEFAULT 0;`,
		},
	},
	{
		version: 6,
		stmts: []string{
			`ALTER TABLE hall_of_fame ADD COLUMN children_count INTEGER NOT NULL DEFAULT 0;`,
			`ALTER TABLE hall_of_fame ADD COLUMN countries_lived INTEGER NOT NULL DEFAULT 1;`,
			`ALTER TABLE hall_of_fame ADD COLUMN businesses_founded INTEGER NOT NULL DEFAULT 0;`,
			`ALTER TABLE hall_of_fame ADD COLUMN peak_education REAL NOT NULL DEFAULT 0;`,
			`ALTER TABLE hall_of_fame ADD COLUMN peak_reputation REAL NOT NULL DEFAULT 0;`,
			`ALTER TABLE hall_of_fame ADD COLUMN total_charity_usd INTEGER NOT NULL DEFAULT 0;`,
			`ALTER TABLE hall_of_fame ADD COLUMN total_work_months INTEGER NOT NULL DEFAULT 0;`,
		},
	},
	{
		version: 7,
		stmts: []string{
			`ALTER TABLE hall_of_fame ADD COLUMN axis_horizon INTEGER NOT NULL DEFAULT 0;`,
			`ALTER TABLE hall_of_fame ADD COLUMN axis_venture INTEGER NOT NULL DEFAULT 0;`,
			`ALTER TABLE hall_of_fame ADD COLUMN axis_devotion INTEGER NOT NULL DEFAULT 0;`,
			`ALTER TABLE hall_of_fame ADD COLUMN axis_purpose INTEGER NOT NULL DEFAULT 0;`,
			`ALTER TABLE hall_of_fame ADD COLUMN archetype_id TEXT NOT NULL DEFAULT '';`,
			`CREATE TABLE IF NOT EXISTS player_aspiration_profile (
				id INTEGER PRIMARY KEY CHECK (id = 1),
				axis_horizon INTEGER NOT NULL DEFAULT 0,
				axis_venture INTEGER NOT NULL DEFAULT 0,
				axis_devotion INTEGER NOT NULL DEFAULT 0,
				axis_purpose INTEGER NOT NULL DEFAULT 0,
				archetype_id TEXT NOT NULL DEFAULT '',
				choices_json TEXT NOT NULL DEFAULT '[]',
				updated_at INTEGER NOT NULL DEFAULT 0
			);`,
		},
	},
	{
		version: 8,
		stmts: []string{
			`CREATE TABLE IF NOT EXISTS timeline_ui_seen_panels (
				timeline_id TEXT NOT NULL,
				actor_entity_id INTEGER NOT NULL,
				panel_key TEXT NOT NULL,
				seen_at_tick INTEGER NOT NULL,
				PRIMARY KEY (timeline_id, actor_entity_id, panel_key)
			);`,
			`CREATE INDEX IF NOT EXISTS idx_ui_seen_panels_tl_actor ON timeline_ui_seen_panels(timeline_id, actor_entity_id);`,
		},
	},
	{
		version: 9,
		stmts: []string{
			`ALTER TABLE timelines ADD COLUMN launch_options_json TEXT NOT NULL DEFAULT '';`,
		},
	},
}

func runMigrations(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_meta (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL);`); err != nil {
		return fmt.Errorf("create schema_meta: %w", err)
	}
	var current int
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_meta;`).Scan(&current); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if current > CurrentSchemaVersion {
		return fmt.Errorf("database schema version %d exceeds supported %d", current, CurrentSchemaVersion)
	}

	for _, m := range migrations {
		if m.version <= current {
			continue
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration v%d: %w", m.version, err)
		}
		for _, stmt := range m.stmts {
			if _, err := tx.ExecContext(ctx, stmt); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("exec migration v%d: %w", m.version, err)
			}
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_meta(version, applied_at) VALUES (?, ?);`,
			m.version, time.Now().UTC().Format(time.RFC3339)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration v%d: %w", m.version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration v%d: %w", m.version, err)
		}
	}
	return nil
}
