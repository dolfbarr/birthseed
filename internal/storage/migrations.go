package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

const CurrentSchemaVersion = 2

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
