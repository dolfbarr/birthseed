package storage

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"birthseed/internal/kernel"
)

// MaxDecompressedSnapshotBytes caps single decompressed snapshot payloads (64 MiB).
const MaxDecompressedSnapshotBytes = 64 << 20

var (
	ErrTimelineNotFound       = errors.New("storage: timeline not found")
	ErrKeyframeNotFound       = errors.New("storage: keyframe not found")
	ErrPackHashMismatch       = errors.New("storage: timeline pack_sim_hash mismatch")
	ErrSnapshotTooLarge       = errors.New("storage: decompressed snapshot exceeds maximum size")
	ErrIronmanForkForbidden   = errors.New("storage: cannot fork an ironman timeline")
	ErrIronmanRewindForbidden = errors.New("storage: cannot rewind an ironman timeline")
)

var sqliteURIPathEscaper = strings.NewReplacer("%", "%25", "?", "%3F", "#", "%23")

func sqliteFileURI(dbPath, query string) string {
	escaped := sqliteURIPathEscaper.Replace(filepath.ToSlash(filepath.Clean(dbPath)))
	return "file:" + escaped + "?" + query
}

// TimelineMeta describes one node in the Git-like branching timeline tree.
type TimelineMeta struct {
	ID                string      `json:"id"`
	Name              string      `json:"name"`
	ParentID          string      `json:"parent_id,omitempty"`
	ForkTick          kernel.Tick `json:"fork_tick"`
	ForkSeq           uint64      `json:"fork_seq"`
	ForkChronSeq      uint64      `json:"fork_chron_seq"`
	Seed              uint64      `json:"seed"`
	PackSimHash       string      `json:"pack_sim_hash"`
	Packs             []string    `json:"packs"`
	HeadTick          kernel.Tick `json:"head_tick"`
	HeadSeq           uint64      `json:"head_seq"`
	HeadChronSeq      uint64      `json:"head_chron_seq"`
	CreatedAt         int64       `json:"created_at"`
	IsIronman         bool        `json:"is_ironman,omitempty"`
	ScenarioID        string      `json:"scenario_id,omitempty"`
	QuickStartPreset  string      `json:"quick_start_preset,omitempty"`
	WorldEpochYear    int         `json:"world_epoch_year,omitempty"`
	LaunchOptionsJSON string      `json:"launch_options_json,omitempty"`
}

// TelemetryPoint records one numeric time-series measurement for branch diffing.
type TelemetryPoint struct {
	Tick     kernel.Tick     `json:"tick"`
	EntityID kernel.EntityID `json:"entity_id"`
	Metric   string          `json:"metric"`
	Value    float64         `json:"value"`
}

// CommandLogMeta attaches optional RPC idempotency key and cached serialized receipt JSON to a logged command.
type CommandLogMeta struct {
	IdempotencyKey string
	ResultJSON     []byte
}

// IdempotencyRecord holds a previously persisted RPC command execution looked up by (timeline_id, idempotency_key).
type IdempotencyRecord struct {
	TimelineID     string
	SeqNo          uint64
	Tick           kernel.Tick
	CmdType        string
	IdempotencyKey string
	ResultJSON     []byte
}

// TurnBatch groups all append-only persistence records for a single turn transaction.
type TurnBatch struct {
	HeadTick     kernel.Tick
	HeadSeq      uint64
	HeadChronSeq uint64
	Commands     []kernel.CommandEnvelope
	CommandMeta  map[uint64]CommandLogMeta
	NewChronicle []kernel.ChronicleEntry
	Telemetry    []TelemetryPoint
}

type asyncKeyframeJob struct {
	timelineID string
	tick       kernel.Tick
	seqNo      uint64
	raw        []byte
	flushAck   chan struct{}
}

// TimelineStore manages branching timelines, keyframes, command logs, chronicle archives,
// and monthly telemetry inside <dataDir>/state/timelines.sqlite.
type TimelineStore struct {
	dataDir   string
	dbPath    string
	writer    *sql.DB
	reader    *sql.DB
	kfCh      chan asyncKeyframeJob
	kfErrMu   sync.Mutex
	kfLastErr error
	wg        sync.WaitGroup
	closed    bool
	closeMu   sync.Mutex

	stmtInsertCmd      *sql.Stmt
	stmtInsertChron    *sql.Stmt
	stmtUpsertTelem    *sql.Stmt
	stmtUpdateHead     *sql.Stmt
	stmtUpsertKeyframe *sql.Stmt
	stmtGetTimeline    *sql.Stmt
	stmtLookupIdem     *sql.Stmt
}

var (
	gzipWriterPool = sync.Pool{
		New: func() any {
			gw, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
			return gw
		},
	}
	gzipReaderPool sync.Pool
)

// OpenTimelineStore partitions dataDir into state/ (Btrfs FS_NOCOW_FL) and worlddata/,
// opens separate writer(1) and read-only reader pools with strict DSN _pragma hygiene,
// runs versioned migrations, and starts the background async keyframe worker.
func OpenTimelineStore(ctx context.Context, dataDir string) (*TimelineStore, error) {
	stateDir := filepath.Join(dataDir, "state")
	worldDataDir := filepath.Join(dataDir, "worlddata")

	if err := os.MkdirAll(stateDir, 0o750); err != nil {
		return nil, fmt.Errorf("create state dir: %w", err)
	}
	if err := os.MkdirAll(worldDataDir, 0o750); err != nil {
		return nil, fmt.Errorf("create worlddata dir: %w", err)
	}
	// Apply Btrfs NOCOW before creating timelines.sqlite.
	dbPath := filepath.Join(stateDir, "timelines.sqlite")
	if _, err := os.Stat(dbPath); errors.Is(err, os.ErrNotExist) {
		applyBtrfsNoCOW(stateDir)
	}

	writerDSN := sqliteFileURI(
		dbPath,
		"_txlock=immediate&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)&_pragma=temp_store(MEMORY)&_pragma=journal_size_limit(67108864)&_pragma=cache_size(-16384)",
	)
	writer, err := sql.Open("sqlite", writerDSN)
	if err != nil {
		return nil, fmt.Errorf("open writer sqlite: %w", err)
	}
	writer.SetMaxOpenConns(1)
	writer.SetMaxIdleConns(1)

	if err := runMigrations(ctx, writer); err != nil {
		_ = writer.Close()
		return nil, err
	}

	readerDSN := sqliteFileURI(
		dbPath,
		"mode=ro&_pragma=query_only(ON)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)&_pragma=temp_store(MEMORY)&_pragma=cache_size(-8192)",
	)
	reader, err := sql.Open("sqlite", readerDSN)
	if err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("open reader sqlite: %w", err)
	}
	reader.SetMaxOpenConns(4)
	reader.SetMaxIdleConns(4)

	s := &TimelineStore{
		dataDir: dataDir,
		dbPath:  dbPath,
		writer:  writer,
		reader:  reader,
		kfCh:    make(chan asyncKeyframeJob, 16),
	}
	if err := s.prepareStatements(ctx); err != nil {
		s.closePreparedStatements()
		_ = reader.Close()
		_ = writer.Close()
		return nil, err
	}
	s.wg.Add(1)
	go s.keyframeWorker(context.WithoutCancel(ctx))
	return s, nil
}

func (s *TimelineStore) prepareStatements(ctx context.Context) error {
	var err error
	if s.stmtInsertCmd, err = s.writer.PrepareContext(ctx,
		`INSERT INTO command_log(timeline_id, seq_no, tick, cmd_type, payload_json, idempotency_key, result_json) VALUES (?, ?, ?, ?, ?, ?, ?);`,
	); err != nil {
		return fmt.Errorf("prepare insert command: %w", err)
	}
	if s.stmtInsertChron, err = s.writer.PrepareContext(ctx,
		`INSERT INTO chronicle_archive(timeline_id, tick, entry_seq, actor_id, category, world_news, text_json, cause_json)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?);`,
	); err != nil {
		return fmt.Errorf("prepare insert chronicle: %w", err)
	}
	if s.stmtUpsertTelem, err = s.writer.PrepareContext(ctx,
		`INSERT OR REPLACE INTO telemetry_monthly(timeline_id, tick, entity_id, metric, value)
		 VALUES (?, ?, ?, ?, ?);`,
	); err != nil {
		return fmt.Errorf("prepare upsert telemetry: %w", err)
	}
	if s.stmtUpdateHead, err = s.writer.PrepareContext(ctx,
		`UPDATE timelines SET head_tick = ?, head_seq = ?, head_chron_seq = MAX(head_chron_seq, ?) WHERE id = ?;`,
	); err != nil {
		return fmt.Errorf("prepare update head: %w", err)
	}
	if s.stmtUpsertKeyframe, err = s.writer.PrepareContext(ctx,
		`INSERT OR REPLACE INTO keyframes(timeline_id, tick, seq_no, state_gzip) VALUES (?, ?, ?, ?);`,
	); err != nil {
		return fmt.Errorf("prepare upsert keyframe: %w", err)
	}
	if s.stmtGetTimeline, err = s.reader.PrepareContext(ctx,
		`SELECT id, name, parent_id, fork_tick, fork_seq, fork_chron_seq, seed, pack_sim_hash, packs_json, head_tick, head_seq, head_chron_seq, created_at, is_ironman, scenario_id, quick_start_preset, world_epoch_year, launch_options_json
		 FROM timelines WHERE id = ?;`,
	); err != nil {
		return fmt.Errorf("prepare get timeline: %w", err)
	}
	if s.stmtLookupIdem, err = s.reader.PrepareContext(ctx,
		`SELECT seq_no, tick, cmd_type, result_json
		 FROM command_log
		 WHERE timeline_id = ? AND idempotency_key = ?
		 LIMIT 1;`,
	); err != nil {
		return fmt.Errorf("prepare lookup idempotency: %w", err)
	}
	return nil
}

func (s *TimelineStore) closePreparedStatements() {
	for _, st := range []*sql.Stmt{
		s.stmtInsertCmd,
		s.stmtInsertChron,
		s.stmtUpsertTelem,
		s.stmtUpdateHead,
		s.stmtUpsertKeyframe,
		s.stmtGetTimeline,
		s.stmtLookupIdem,
	} {
		if st != nil {
			_ = st.Close()
		}
	}
}

// DBPath returns the path to timelines.sqlite.
func (s *TimelineStore) DBPath() string {
	return s.dbPath
}

// SchemaVersion returns the current applied SQLite schema version.
func (s *TimelineStore) SchemaVersion(ctx context.Context) (int, error) {
	var v int
	if err := s.reader.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_meta;`).Scan(&v); err != nil {
		return 0, err
	}
	return v, nil
}

func (s *TimelineStore) keyframeWorker(workerCtx context.Context) {
	defer s.wg.Done()
	for job := range s.kfCh {
		if job.flushAck != nil {
			close(job.flushAck)
			continue
		}
		if err := s.SaveKeyframeSync(workerCtx, job.timelineID, job.tick, job.seqNo, job.raw); err != nil {
			s.kfErrMu.Lock()
			s.kfLastErr = err
			s.kfErrMu.Unlock()
		}
	}
}

// FlushAsyncKeyframes blocks until all queued background keyframes are persisted and returns any async error.
func (s *TimelineStore) FlushAsyncKeyframes() error {
	s.closeMu.Lock()
	if s.closed {
		s.closeMu.Unlock()
		s.wg.Wait()
		s.kfErrMu.Lock()
		defer s.kfErrMu.Unlock()
		return s.kfLastErr
	}
	ack := make(chan struct{})
	s.kfCh <- asyncKeyframeJob{flushAck: ack}
	s.closeMu.Unlock()

	<-ack
	s.kfErrMu.Lock()
	defer s.kfErrMu.Unlock()
	return s.kfLastErr
}

// Close flushes pending async keyframes, closes reader pool, checkpoints WAL (TRUNCATE), and closes writer.
func (s *TimelineStore) Close() error {
	s.closeMu.Lock()
	if s.closed {
		s.closeMu.Unlock()
		return nil
	}
	s.closed = true
	close(s.kfCh)
	s.closeMu.Unlock()

	s.wg.Wait()
	s.closePreparedStatements()
	rErr := s.reader.Close()
	_, cpErr := s.writer.Exec(`PRAGMA wal_checkpoint(TRUNCATE);`)
	wErr := s.writer.Close()

	if err := s.FlushAsyncKeyframes(); err != nil {
		return err
	}
	if rErr != nil {
		return rErr
	}
	if cpErr != nil {
		return cpErr
	}
	return wErr
}

// CreateTimeline registers a new root timeline and persists its initial compressed keyframe atomically.
func (s *TimelineStore) CreateTimeline(ctx context.Context, meta TimelineMeta, initialSnapshot []byte) error {
	if meta.ID == "" {
		return fmt.Errorf("timeline id must not be empty")
	}
	if meta.CreatedAt == 0 {
		meta.CreatedAt = time.Now().UTC().Unix()
	}
	if meta.WorldEpochYear <= 0 {
		meta.WorldEpochYear = 2026
	}
	isIronmanInt := 0
	if meta.IsIronman {
		isIronmanInt = 1
	}
	packsJSON, err := json.Marshal(meta.Packs)
	if err != nil {
		return fmt.Errorf("marshal packs: %w", err)
	}
	gz, err := compressGzip(initialSnapshot)
	if err != nil {
		return err
	}

	tx, err := s.beginImmediate(ctx)
	if err != nil {
		return err
	}
	var parent sql.NullString
	if meta.ParentID != "" {
		parent = sql.NullString{String: meta.ParentID, Valid: true}
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO timelines(id, name, parent_id, fork_tick, fork_seq, fork_chron_seq, seed, pack_sim_hash, packs_json, head_tick, head_seq, head_chron_seq, created_at, is_ironman, scenario_id, quick_start_preset, world_epoch_year, launch_options_json)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);`,
		meta.ID, meta.Name, parent, int64(meta.ForkTick), int64(meta.ForkSeq), int64(meta.ForkChronSeq), int64(meta.Seed), // #nosec G115 -- deterministic SQLite int64 representation
		meta.PackSimHash, string(packsJSON), int64(meta.HeadTick), int64(meta.HeadSeq), int64(meta.HeadChronSeq), meta.CreatedAt, // #nosec G115 -- deterministic SQLite int64 representation
		isIronmanInt, meta.ScenarioID, meta.QuickStartPreset, meta.WorldEpochYear, meta.LaunchOptionsJSON,
	); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("insert timeline %s: %w", meta.ID, err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO keyframes(timeline_id, tick, seq_no, state_gzip) VALUES (?, ?, ?, ?);`,
		meta.ID, int64(meta.HeadTick), int64(meta.HeadSeq), gz, // #nosec G115 -- seq fits int64
	); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("insert initial keyframe %s: %w", meta.ID, err)
	}
	return tx.Commit()
}

// ForkTimeline performs an O(1) timeline fork referencing parentID at (forkTick, forkSeq, forkChronSeq)
// and stores an immediate compressed keyframe without duplicating ancestor rows.
func (s *TimelineStore) ForkTimeline(
	ctx context.Context,
	parentID, childID, childName string,
	forkTick kernel.Tick,
	forkSeq uint64,
	forkChronSeq uint64,
	snapshotAtFork []byte,
) (TimelineMeta, error) {
	parent, err := s.GetTimeline(ctx, parentID)
	if err != nil {
		return TimelineMeta{}, err
	}
	if parent.IsIronman {
		return TimelineMeta{}, fmt.Errorf("%w: timeline %s", ErrIronmanForkForbidden, parentID)
	}
	child := TimelineMeta{
		ID:                childID,
		Name:              childName,
		ParentID:          parent.ID,
		ForkTick:          forkTick,
		ForkSeq:           forkSeq,
		ForkChronSeq:      forkChronSeq,
		Seed:              parent.Seed,
		PackSimHash:       parent.PackSimHash,
		Packs:             slices.Clone(parent.Packs),
		HeadTick:          forkTick,
		HeadSeq:           forkSeq,
		HeadChronSeq:      forkChronSeq,
		CreatedAt:         time.Now().UTC().Unix(),
		ScenarioID:        parent.ScenarioID,
		QuickStartPreset:  parent.QuickStartPreset,
		WorldEpochYear:    parent.WorldEpochYear,
		LaunchOptionsJSON: parent.LaunchOptionsJSON,
	}
	if err := s.CreateTimeline(ctx, child, snapshotAtFork); err != nil {
		return TimelineMeta{}, err
	}
	return child, nil
}

// RenameTimeline updates the display name of an existing persisted timeline atomically (UX-P0-10).
func (s *TimelineStore) RenameTimeline(ctx context.Context, id, name string) (TimelineMeta, error) {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return TimelineMeta{}, fmt.Errorf("%w: empty id", ErrTimelineNotFound)
	}
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return TimelineMeta{}, fmt.Errorf("storage: timeline name must not be empty")
	}
	tx, err := s.beginImmediate(ctx)
	if err != nil {
		return TimelineMeta{}, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE timelines SET name = ? WHERE id = ?;`, trimmedName, trimmedID)
	if err != nil {
		_ = tx.Rollback()
		return TimelineMeta{}, fmt.Errorf("rename timeline %s: %w", trimmedID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		_ = tx.Rollback()
		return TimelineMeta{}, fmt.Errorf("rename timeline %s rows affected: %w", trimmedID, err)
	}
	if affected == 0 {
		_ = tx.Rollback()
		return TimelineMeta{}, fmt.Errorf("%w: %s", ErrTimelineNotFound, trimmedID)
	}
	if err := tx.Commit(); err != nil {
		return TimelineMeta{}, fmt.Errorf("commit rename timeline %s: %w", trimmedID, err)
	}
	return s.GetTimeline(ctx, trimmedID)
}

// DeleteTimeline safely removes a persisted timeline and its associated rows in a single SQLite
// transaction after flushing async keyframes and reparenting/migrating any direct child branches (UX-P0-10).
func (s *TimelineStore) DeleteTimeline(ctx context.Context, id string) error {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return fmt.Errorf("%w: empty id", ErrTimelineNotFound)
	}
	if err := s.FlushAsyncKeyframes(); err != nil {
		return fmt.Errorf("flush keyframes before delete %s: %w", trimmedID, err)
	}
	target, err := s.GetTimeline(ctx, trimmedID)
	if err != nil {
		return err
	}

	tx, err := s.beginImmediate(ctx)
	if err != nil {
		return err
	}
	type childFork struct {
		id           string
		forkTick     kernel.Tick
		forkSeq      uint64
		forkChronSeq uint64
	}
	children, err := func() ([]childFork, error) {
		rows, qErr := tx.QueryContext(ctx,
			`SELECT id, fork_tick, fork_seq, fork_chron_seq FROM timelines WHERE parent_id = ?;`,
			trimmedID,
		)
		if qErr != nil {
			return nil, fmt.Errorf("query child timelines of %s: %w", trimmedID, qErr)
		}
		defer func() { _ = rows.Close() }()
		var out []childFork
		for rows.Next() {
			var (
				cid                       string
				fTick, fSeq, fChronSeqVal int64
			)
			if scanErr := rows.Scan(&cid, &fTick, &fSeq, &fChronSeqVal); scanErr != nil {
				return nil, fmt.Errorf("scan child timeline of %s: %w", trimmedID, scanErr)
			}
			out = append(out, childFork{
				id:           cid,
				forkTick:     kernel.Tick(fTick),
				forkSeq:      uint64(fSeq),         // #nosec G115 -- non-negative seq
				forkChronSeq: uint64(fChronSeqVal), // #nosec G115 -- non-negative seq
			})
		}
		if rowsErr := rows.Err(); rowsErr != nil {
			return nil, fmt.Errorf("iterate child timelines of %s: %w", trimmedID, rowsErr)
		}
		return out, nil
	}()
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	var newParent sql.NullString
	if target.ParentID != "" {
		newParent = sql.NullString{String: target.ParentID, Valid: true}
	}
	for _, c := range children {
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO command_log(timeline_id, seq_no, tick, cmd_type, payload_json, idempotency_key, result_json)
			 SELECT ?, seq_no, tick, cmd_type, payload_json, idempotency_key, result_json
			 FROM command_log
			 WHERE timeline_id = ? AND seq_no > ? AND seq_no <= ?;`,
			c.id, trimmedID, int64(target.ForkSeq), int64(c.forkSeq), // #nosec G115 -- non-negative seq
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migrate command_log from %s to child %s: %w", trimmedID, c.id, err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO chronicle_archive(timeline_id, tick, entry_seq, actor_id, category, world_news, text_json, cause_json)
			 SELECT ?, tick, entry_seq, actor_id, category, world_news, text_json, cause_json
			 FROM chronicle_archive
			 WHERE timeline_id = ? AND entry_seq > ? AND entry_seq <= ?;`,
			c.id, trimmedID, int64(target.ForkChronSeq), int64(c.forkChronSeq), // #nosec G115 -- non-negative seq
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migrate chronicle_archive from %s to child %s: %w", trimmedID, c.id, err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO telemetry_monthly(timeline_id, tick, entity_id, metric, value)
			 SELECT ?, tick, entity_id, metric, value
			 FROM telemetry_monthly
			 WHERE timeline_id = ? AND tick <= ?;`,
			c.id, trimmedID, int64(c.forkTick),
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migrate telemetry_monthly from %s to child %s: %w", trimmedID, c.id, err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO keyframes(timeline_id, tick, seq_no, state_gzip)
			 SELECT ?, tick, seq_no, state_gzip
			 FROM keyframes
			 WHERE timeline_id = ? AND tick <= ? AND seq_no <= ?;`,
			c.id, trimmedID, int64(c.forkTick), int64(c.forkSeq), // #nosec G115 -- non-negative seq
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migrate keyframes from %s to child %s: %w", trimmedID, c.id, err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE timelines SET parent_id = ?, fork_tick = ?, fork_seq = ?, fork_chron_seq = ? WHERE id = ?;`,
			newParent, int64(target.ForkTick), int64(target.ForkSeq), int64(target.ForkChronSeq), c.id, // #nosec G115 -- non-negative seq
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("reparent child %s of %s: %w", c.id, trimmedID, err)
		}
	}

	for _, delSQL := range []string{
		`DELETE FROM timeline_ui_seen_panels WHERE timeline_id = ?;`,
		`DELETE FROM telemetry_monthly WHERE timeline_id = ?;`,
		`DELETE FROM chronicle_archive WHERE timeline_id = ?;`,
		`DELETE FROM command_log WHERE timeline_id = ?;`,
		`DELETE FROM keyframes WHERE timeline_id = ?;`,
		`DELETE FROM timelines WHERE id = ?;`,
	} {
		if _, err := tx.ExecContext(ctx, delSQL, trimmedID); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("delete timeline %s (%s): %w", trimmedID, delSQL, err)
		}
	}
	return tx.Commit()
}

// RecordTurn persists commands, newly emitted chronicle entries, telemetry points, and head pointers
// inside a single BEGIN IMMEDIATE transaction per turn.
func (s *TimelineStore) RecordTurn(ctx context.Context, timelineID string, batch TurnBatch) error {
	tx, err := s.beginImmediate(ctx)
	if err != nil {
		return err
	}
	if len(batch.Commands) > 0 {
		cmdStmt := tx.StmtContext(ctx, s.stmtInsertCmd)
		defer func() { _ = cmdStmt.Close() }()
		for _, cmd := range batch.Commands {
			var idemKey sql.NullString
			var resultJSON string
			if meta, ok := batch.CommandMeta[cmd.SeqNo]; ok {
				if strings.TrimSpace(meta.IdempotencyKey) != "" {
					idemKey = sql.NullString{String: strings.TrimSpace(meta.IdempotencyKey), Valid: true}
				}
				if len(meta.ResultJSON) > 0 {
					resultJSON = string(meta.ResultJSON)
				}
			}
			if _, err := cmdStmt.ExecContext(ctx,
				timelineID, int64(cmd.SeqNo), int64(cmd.Tick), cmd.Type, string(cmd.Payload), idemKey, resultJSON, // #nosec G115 -- seq fits int64
			); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("insert command seq %d: %w", cmd.SeqNo, err)
			}
		}
	}
	if len(batch.NewChronicle) > 0 {
		chronStmt := tx.StmtContext(ctx, s.stmtInsertChron)
		defer func() { _ = chronStmt.Close() }()
		for _, entry := range batch.NewChronicle {
			textJSON, mErr := json.Marshal(entry.Text)
			if mErr != nil {
				_ = tx.Rollback()
				return fmt.Errorf("marshal chronicle text: %w", mErr)
			}
			var causeVal sql.NullString
			if entry.Cause != nil {
				cJSON, cErr := json.Marshal(entry.Cause)
				if cErr != nil {
					_ = tx.Rollback()
					return fmt.Errorf("marshal chronicle cause: %w", cErr)
				}
				causeVal = sql.NullString{String: string(cJSON), Valid: true}
			}
			worldNewsInt := 0
			if entry.WorldNews {
				worldNewsInt = 1
			}
			if _, err := chronStmt.ExecContext(ctx,
				timelineID, int64(entry.Tick), int64(entry.Seq), int64(entry.ActorID), entry.Category, worldNewsInt, string(textJSON), causeVal, // #nosec G115 -- seq and actor id fit int64
			); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("insert chronicle seq %d: %w", entry.Seq, err)
			}
		}
	}
	if len(batch.Telemetry) > 0 {
		telemStmt := tx.StmtContext(ctx, s.stmtUpsertTelem)
		defer func() { _ = telemStmt.Close() }()
		for _, pt := range batch.Telemetry {
			if _, err := telemStmt.ExecContext(ctx,
				timelineID, int64(pt.Tick), int64(pt.EntityID), pt.Metric, pt.Value, // #nosec G115 -- entity id fits int64
			); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("insert telemetry %s@%d: %w", pt.Metric, pt.Tick, err)
			}
		}
	}
	headStmt := tx.StmtContext(ctx, s.stmtUpdateHead)
	defer func() { _ = headStmt.Close() }()
	if _, err := headStmt.ExecContext(ctx,
		int64(batch.HeadTick), int64(batch.HeadSeq), int64(batch.HeadChronSeq), timelineID, // #nosec G115 -- seq fits int64
	); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("update timeline head: %w", err)
	}
	return tx.Commit()
}

// SaveKeyframeSync compresses rawSnapshot with gzip.BestSpeed and persists it immediately.
func (s *TimelineStore) SaveKeyframeSync(ctx context.Context, timelineID string, tick kernel.Tick, seqNo uint64, rawSnapshot []byte) error {
	gz, err := compressGzip(rawSnapshot)
	if err != nil {
		return err
	}
	tx, err := s.beginImmediate(ctx)
	if err != nil {
		return err
	}
	kfStmt := tx.StmtContext(ctx, s.stmtUpsertKeyframe)
	defer func() { _ = kfStmt.Close() }()
	if _, err := kfStmt.ExecContext(ctx,
		timelineID, int64(tick), int64(seqNo), gz, // #nosec G115 -- seq fits int64
	); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("save keyframe %s@%d: %w", timelineID, tick, err)
	}
	return tx.Commit()
}

// SaveKeyframeAsync enqueues a defensive copy of rawSnapshot for background gzip compression & storage.
func (s *TimelineStore) SaveKeyframeAsync(timelineID string, tick kernel.Tick, seqNo uint64, rawSnapshot []byte) {
	cp := slices.Clone(rawSnapshot)
	s.closeMu.Lock()
	if s.closed {
		s.closeMu.Unlock()
		return
	}
	s.kfCh <- asyncKeyframeJob{timelineID: timelineID, tick: tick, seqNo: seqNo, raw: cp}
	s.closeMu.Unlock()
}

func scanTimelineMeta(scan func(dest ...any) error) (TimelineMeta, error) {
	var (
		m                                                   TimelineMeta
		parent                                              sql.NullString
		forkTick, forkSeq, forkChron, seed, hTick, hSeq, hC int64
		packsJSON                                           string
		isIronmanInt                                        int
	)
	if err := scan(
		&m.ID, &m.Name, &parent, &forkTick, &forkSeq, &forkChron, &seed, &m.PackSimHash, &packsJSON,
		&hTick, &hSeq, &hC, &m.CreatedAt, &isIronmanInt, &m.ScenarioID, &m.QuickStartPreset, &m.WorldEpochYear, &m.LaunchOptionsJSON,
	); err != nil {
		return TimelineMeta{}, err
	}
	if parent.Valid {
		m.ParentID = parent.String
	}
	m.ForkTick = kernel.Tick(forkTick)
	m.ForkSeq = uint64(forkSeq)        // #nosec G115 -- non-negative seq
	m.ForkChronSeq = uint64(forkChron) // #nosec G115 -- non-negative seq
	m.Seed = uint64(seed)              // #nosec G115 -- exact bit pattern
	m.HeadTick = kernel.Tick(hTick)
	m.HeadSeq = uint64(hSeq)    // #nosec G115 -- non-negative seq
	m.HeadChronSeq = uint64(hC) // #nosec G115 -- non-negative seq
	m.IsIronman = isIronmanInt != 0
	if err := json.Unmarshal([]byte(packsJSON), &m.Packs); err != nil {
		return TimelineMeta{}, fmt.Errorf("unmarshal packs_json: %w", err)
	}
	return m, nil
}

// GetTimeline returns metadata for timeline id.
func (s *TimelineStore) GetTimeline(ctx context.Context, id string) (TimelineMeta, error) {
	row := s.stmtGetTimeline.QueryRowContext(ctx, id)
	m, err := scanTimelineMeta(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return TimelineMeta{}, fmt.Errorf("%w: %s", ErrTimelineNotFound, id)
	}
	if err != nil {
		return TimelineMeta{}, err
	}
	return m, nil
}

// ListTimelines returns all timelines sorted by created_at ASC, id ASC.
func (s *TimelineStore) ListTimelines(ctx context.Context) ([]TimelineMeta, error) {
	rows, err := s.reader.QueryContext(ctx,
		`SELECT id, name, parent_id, fork_tick, fork_seq, fork_chron_seq, seed, pack_sim_hash, packs_json, head_tick, head_seq, head_chron_seq, created_at, is_ironman, scenario_id, quick_start_preset, world_epoch_year, launch_options_json
		 FROM timelines ORDER BY created_at ASC, id ASC;`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []TimelineMeta
	for rows.Next() {
		m, err := scanTimelineMeta(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// LoadNearestKeyframe finds the latest keyframe <= maxTick along the timeline's recursive lineage.
func (s *TimelineStore) LoadNearestKeyframe(ctx context.Context, timelineID string, maxTick kernel.Tick) (raw []byte, tick kernel.Tick, seqNo uint64, err error) {
	var (
		tVal, sVal int64
		gz         []byte
	)
	const query = `
WITH RECURSIVE lineage(id, max_tick, max_seq, depth) AS (
	SELECT id, head_tick, head_seq, 0 FROM timelines WHERE id = ?
	UNION ALL
	SELECT p.id, c.fork_tick, c.fork_seq, l.depth + 1
	FROM timelines c
	JOIN lineage l ON c.id = l.id
	JOIN timelines p ON p.id = c.parent_id
)
SELECT k.tick, k.seq_no, k.state_gzip
FROM keyframes k
JOIN lineage l ON k.timeline_id = l.id
WHERE k.tick <= l.max_tick AND k.seq_no <= l.max_seq AND k.tick <= ?
ORDER BY k.tick DESC, k.seq_no DESC, l.depth ASC
LIMIT 1;`

	err = s.reader.QueryRowContext(ctx, query, timelineID, int64(maxTick)).Scan(&tVal, &sVal, &gz)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, 0, 0, fmt.Errorf("%w: %s <= %d", ErrKeyframeNotFound, timelineID, maxTick)
	}
	if err != nil {
		return nil, 0, 0, err
	}
	raw, err = decompressGzip(gz)
	if err != nil {
		return nil, 0, 0, err
	}
	return raw, kernel.Tick(tVal), uint64(sVal), nil // #nosec G115 -- non-negative seq
}

// LoadCommandsAfter returns every command strictly after afterSeq along the full recursive lineage.
// When zero commands remain after afterSeq (e.g., keyframe-aligned continuation across pack upgrades),
// LoadCommandsAfter succeeds even if PackSimHash changed; otherwise a mismatched hash returns ErrPackHashMismatch.
func (s *TimelineStore) LoadCommandsAfter(ctx context.Context, timelineID string, afterSeq uint64, expectedPackSimHash string) ([]kernel.CommandEnvelope, error) {
	meta, err := s.GetTimeline(ctx, timelineID)
	if err != nil {
		return nil, err
	}

	const query = `
WITH RECURSIVE lineage(id, min_seq, max_seq) AS (
	SELECT id, fork_seq, head_seq FROM timelines WHERE id = ?
	UNION ALL
	SELECT p.id, p.fork_seq, c.fork_seq
	FROM timelines c
	JOIN lineage l ON c.id = l.id
	JOIN timelines p ON p.id = c.parent_id
)
SELECT cl.seq_no, cl.tick, cl.cmd_type, cl.payload_json
FROM command_log cl
JOIN lineage l ON cl.timeline_id = l.id
WHERE cl.seq_no > l.min_seq AND cl.seq_no <= l.max_seq AND cl.seq_no > ?
ORDER BY cl.seq_no ASC;`

	rows, err := s.reader.QueryContext(ctx, query, timelineID, int64(afterSeq)) // #nosec G115 -- seq fits int64
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var cmds []kernel.CommandEnvelope
	for rows.Next() {
		var (
			seqVal, tickVal int64
			cmdType         string
			payload         string
		)
		if err := rows.Scan(&seqVal, &tickVal, &cmdType, &payload); err != nil {
			return nil, err
		}
		cmds = append(cmds, kernel.CommandEnvelope{
			TimelineID: timelineID,
			SeqNo:      uint64(seqVal), // #nosec G115 -- non-negative seq
			Tick:       kernel.Tick(tickVal),
			Type:       cmdType,
			Payload:    json.RawMessage(payload),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(cmds) > 0 && expectedPackSimHash != "" && meta.PackSimHash != expectedPackSimHash {
		return nil, fmt.Errorf("%w: timeline=%s current=%s", ErrPackHashMismatch, meta.PackSimHash, expectedPackSimHash)
	}
	return cmds, nil
}

// QueryChronicle returns exact non-leaking chronicle history along the full recursive lineage
// using (min_chron_seq, max_chron_seq) intervals so post-fork parent mutations at fork_tick never leak into children.
// If limit > 0, returns the latest limit entries in ascending chronological order.
func (s *TimelineStore) QueryChronicle(ctx context.Context, timelineID string, limit int) ([]kernel.ChronicleEntry, error) {
	return s.queryChronicle(ctx, timelineID, nil, limit)
}

// QueryActorChronicle returns exact non-leaking personal/filtered chronicle history for actorID
// along the full recursive lineage in chronological order. If limit > 0, returns the most recent limit entries.
func (s *TimelineStore) QueryActorChronicle(ctx context.Context, timelineID string, actorID kernel.EntityID, limit int) ([]kernel.ChronicleEntry, error) {
	return s.queryChronicle(ctx, timelineID, &actorID, limit)
}

func (s *TimelineStore) queryChronicle(ctx context.Context, timelineID string, actorID *kernel.EntityID, limit int) ([]kernel.ChronicleEntry, error) {
	actorClause := ""
	args := []any{timelineID}
	if actorID != nil {
		actorClause = "\n  AND ca.actor_id IN (?, 0)"
		args = append(args, int64(*actorID)) // #nosec G115 -- entity id fits int64
	}
	orderClause := "ORDER BY ca.entry_seq ASC;"
	if limit > 0 {
		orderClause = "ORDER BY ca.entry_seq DESC LIMIT ?;"
		args = append(args, limit)
	}
	query := `
WITH RECURSIVE lineage(id, min_cseq, max_cseq) AS (
	SELECT id, fork_chron_seq, head_chron_seq FROM timelines WHERE id = ?
	UNION ALL
	SELECT p.id, p.fork_chron_seq, c.fork_chron_seq
	FROM timelines c
	JOIN lineage l ON c.id = l.id
	JOIN timelines p ON p.id = c.parent_id
)
SELECT ca.tick, ca.entry_seq, ca.actor_id, ca.category, ca.world_news, ca.text_json, ca.cause_json
FROM chronicle_archive ca
JOIN lineage l ON ca.timeline_id = l.id
WHERE ca.entry_seq > l.min_cseq AND ca.entry_seq <= l.max_cseq` + actorClause + `
` + orderClause

	rows, err := s.reader.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []kernel.ChronicleEntry
	for rows.Next() {
		var (
			tickVal, seqVal, actorVal int64
			worldNewsInt              int
			category                  string
			textJSON                  string
			causeJSON                 sql.NullString
		)
		if err := rows.Scan(&tickVal, &seqVal, &actorVal, &category, &worldNewsInt, &textJSON, &causeJSON); err != nil {
			return nil, err
		}
		var textRef kernel.TextRef
		if err := json.Unmarshal([]byte(textJSON), &textRef); err != nil {
			return nil, fmt.Errorf("decode chronicle text: %w", err)
		}
		var causePtr *kernel.TextRef
		if causeJSON.Valid && causeJSON.String != "" {
			var cRef kernel.TextRef
			if err := json.Unmarshal([]byte(causeJSON.String), &cRef); err != nil {
				return nil, fmt.Errorf("decode chronicle cause: %w", err)
			}
			causePtr = &cRef
		}
		out = append(out, kernel.ChronicleEntry{
			Tick:      kernel.Tick(tickVal),
			Seq:       uint64(seqVal),            // #nosec G115 -- non-negative sequence
			ActorID:   kernel.EntityID(actorVal), // #nosec G115 -- non-negative entity id
			Category:  category,
			WorldNews: worldNewsInt != 0,
			Text:      textRef,
			Cause:     causePtr,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if limit > 0 {
		slices.Reverse(out)
	}
	return out, nil
}

// LookupIdempotencyKey checks whether key was already committed on timelineID and returns its cached receipt.
func (s *TimelineStore) LookupIdempotencyKey(ctx context.Context, timelineID, key string) (IdempotencyRecord, bool, error) {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return IdempotencyRecord{}, false, nil
	}
	var (
		seqVal, tickVal int64
		cmdType         string
		resultJSON      string
	)
	err := s.stmtLookupIdem.QueryRowContext(ctx, timelineID, trimmed).Scan(&seqVal, &tickVal, &cmdType, &resultJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return IdempotencyRecord{}, false, nil
	}
	if err != nil {
		return IdempotencyRecord{}, false, err
	}
	return IdempotencyRecord{
		TimelineID:     timelineID,
		SeqNo:          uint64(seqVal), // #nosec G115 -- non-negative seq
		Tick:           kernel.Tick(tickVal),
		CmdType:        cmdType,
		IdempotencyKey: trimmed,
		ResultJSON:     []byte(resultJSON),
	}, true, nil
}

// QueryChroniclePage returns up to limit chronicle entries strictly older than beforeSeq (or newest when beforeSeq == 0)
// in ascending chronological order, plus hasMore=true when additional older rows exist.
func (s *TimelineStore) QueryChroniclePage(
	ctx context.Context,
	timelineID string,
	actorID *kernel.EntityID,
	beforeSeq uint64,
	limit int,
) ([]kernel.ChronicleEntry, bool, error) {
	return s.QueryChroniclePageScoped(ctx, timelineID, actorID, beforeSeq, limit, "all")
}

// QueryChroniclePageScoped returns cursor-paginated chronicle entries filtered by scope:
// "personal_feed" (world_news = 0), "world" (world_news = 1), or "all" (unfiltered).
func (s *TimelineStore) QueryChroniclePageScoped(
	ctx context.Context,
	timelineID string,
	actorID *kernel.EntityID,
	beforeSeq uint64,
	limit int,
	scope string,
) ([]kernel.ChronicleEntry, bool, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	clauses := ""
	args := []any{timelineID}
	switch strings.ToLower(strings.TrimSpace(scope)) {
	case "personal_feed", "personal":
		clauses += "\n  AND ca.world_news = 0"
	case "world":
		clauses += "\n  AND ca.world_news = 1"
	}
	if actorID != nil {
		clauses += "\n  AND ca.actor_id IN (?, 0)"
		args = append(args, int64(*actorID)) // #nosec G115 -- entity id fits int64
	}
	if beforeSeq > 0 {
		clauses += "\n  AND ca.entry_seq < ?"
		args = append(args, int64(beforeSeq)) // #nosec G115 -- seq fits int64
	}
	args = append(args, limit+1)
	query := `
WITH RECURSIVE lineage(id, min_cseq, max_cseq) AS (
	SELECT id, fork_chron_seq, head_chron_seq FROM timelines WHERE id = ?
	UNION ALL
	SELECT p.id, p.fork_chron_seq, c.fork_chron_seq
	FROM timelines c
	JOIN lineage l ON c.id = l.id
	JOIN timelines p ON p.id = c.parent_id
)
SELECT ca.tick, ca.entry_seq, ca.actor_id, ca.category, ca.world_news, ca.text_json, ca.cause_json
FROM chronicle_archive ca
JOIN lineage l ON ca.timeline_id = l.id
WHERE ca.entry_seq > l.min_cseq AND ca.entry_seq <= l.max_cseq` + clauses + `
ORDER BY ca.entry_seq DESC LIMIT ?;`

	rows, err := s.reader.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = rows.Close() }()

	var out []kernel.ChronicleEntry
	for rows.Next() {
		var (
			tickVal, seqVal, actorVal int64
			worldNewsInt              int
			category                  string
			textJSON                  string
			causeJSON                 sql.NullString
		)
		if err := rows.Scan(&tickVal, &seqVal, &actorVal, &category, &worldNewsInt, &textJSON, &causeJSON); err != nil {
			return nil, false, err
		}
		var textRef kernel.TextRef
		if err := json.Unmarshal([]byte(textJSON), &textRef); err != nil {
			return nil, false, fmt.Errorf("decode chronicle text: %w", err)
		}
		var causePtr *kernel.TextRef
		if causeJSON.Valid && causeJSON.String != "" {
			var cRef kernel.TextRef
			if err := json.Unmarshal([]byte(causeJSON.String), &cRef); err != nil {
				return nil, false, fmt.Errorf("decode chronicle cause: %w", err)
			}
			causePtr = &cRef
		}
		out = append(out, kernel.ChronicleEntry{
			Tick:      kernel.Tick(tickVal),
			Seq:       uint64(seqVal),            // #nosec G115 -- non-negative seq
			ActorID:   kernel.EntityID(actorVal), // #nosec G115 -- non-negative entity id
			Category:  category,
			WorldNews: worldNewsInt != 0,
			Text:      textRef,
			Cause:     causePtr,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	hasMore := false
	if len(out) > limit {
		hasMore = true
		out = out[:limit]
	}
	slices.Reverse(out)
	return out, hasMore, nil
}

// QueryTelemetry returns monthly telemetry points along the full recursive lineage in ascending tick order.
func (s *TimelineStore) QueryTelemetry(ctx context.Context, timelineID string, entityID kernel.EntityID, metric string) ([]TelemetryPoint, error) {
	const query = `
WITH RECURSIVE lineage(id, max_tick, depth) AS (
	SELECT id, head_tick, 0 FROM timelines WHERE id = ?
	UNION ALL
	SELECT p.id, c.fork_tick, l.depth + 1
	FROM timelines c
	JOIN lineage l ON c.id = l.id
	JOIN timelines p ON p.id = c.parent_id
),
ranked AS (
	SELECT tm.tick, tm.entity_id, tm.metric, tm.value,
	       ROW_NUMBER() OVER (PARTITION BY tm.tick ORDER BY l.depth ASC) AS rn
	FROM telemetry_monthly tm
	JOIN lineage l ON tm.timeline_id = l.id
	WHERE tm.tick <= l.max_tick AND tm.entity_id = ? AND tm.metric = ?
)
SELECT tick, entity_id, metric, value
FROM ranked
WHERE rn = 1
ORDER BY tick ASC;`

	rows, err := s.reader.QueryContext(ctx, query, timelineID, int64(entityID), metric) // #nosec G115 -- entity id fits int64
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var pts []TelemetryPoint
	for rows.Next() {
		var (
			tVal, eVal int64
			met        string
			val        float64
		)
		if err := rows.Scan(&tVal, &eVal, &met, &val); err != nil {
			return nil, err
		}
		pts = append(pts, TelemetryPoint{
			Tick:     kernel.Tick(tVal),
			EntityID: kernel.EntityID(eVal), // #nosec G115 -- non-negative entity id
			Metric:   met,
			Value:    val,
		})
	}
	return pts, rows.Err()
}

// QueryTelemetryBatch returns monthly telemetry points for multiple metrics along the full recursive lineage
// in a single SQLite query, keyed by metric name in ascending tick order (v2.3.0 S1).
func (s *TimelineStore) QueryTelemetryBatch(ctx context.Context, timelineID string, entityID kernel.EntityID, metrics []string) (map[string][]TelemetryPoint, error) {
	out := make(map[string][]TelemetryPoint)
	if len(metrics) == 0 {
		return out, nil
	}
	placeholders := make([]string, len(metrics))
	args := make([]any, 0, 2+len(metrics))
	args = append(args, timelineID, int64(entityID)) // #nosec G115 -- entity id fits int64
	for i, m := range metrics {
		placeholders[i] = "?"
		args = append(args, m)
	}
	// #nosec G202 -- placeholders strictly contains static "?" parameter tokens
	query := `
WITH RECURSIVE lineage(id, max_tick, depth) AS (
	SELECT id, head_tick, 0 FROM timelines WHERE id = ?
	UNION ALL
	SELECT p.id, c.fork_tick, l.depth + 1
	FROM timelines c
	JOIN lineage l ON c.id = l.id
	JOIN timelines p ON p.id = c.parent_id
),
ranked AS (
	SELECT tm.tick, tm.entity_id, tm.metric, tm.value,
	       ROW_NUMBER() OVER (PARTITION BY tm.metric, tm.tick ORDER BY l.depth ASC) AS rn
	FROM telemetry_monthly tm
	JOIN lineage l ON tm.timeline_id = l.id
	WHERE tm.tick <= l.max_tick AND tm.entity_id = ? AND tm.metric IN (` + strings.Join(placeholders, ",") + `)
)
SELECT tick, entity_id, metric, value
FROM ranked
WHERE rn = 1
ORDER BY metric ASC, tick ASC;`

	rows, err := s.reader.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			tVal, eVal int64
			met        string
			val        float64
		)
		if err := rows.Scan(&tVal, &eVal, &met, &val); err != nil {
			return nil, err
		}
		out[met] = append(out[met], TelemetryPoint{
			Tick:     kernel.Tick(tVal),
			EntityID: kernel.EntityID(eVal), // #nosec G115 -- non-negative entity id
			Metric:   met,
			Value:    val,
		})
	}
	return out, rows.Err()
}

// FindLCA computes the Lowest Common Ancestor timeline ID and branch fork tick between idA and idB.
func (s *TimelineStore) FindLCA(ctx context.Context, idA, idB string) (ancestorID string, forkTick kernel.Tick, err error) {
	ancA := make(map[string]kernel.Tick)
	cur := idA
	curLimit := kernel.Tick(1<<62 - 1)
	for cur != "" {
		m, gErr := s.GetTimeline(ctx, cur)
		if gErr != nil {
			return "", 0, gErr
		}
		if m.HeadTick < curLimit {
			curLimit = m.HeadTick
		}
		ancA[m.ID] = curLimit
		if m.ParentID == "" {
			break
		}
		if m.ForkTick < curLimit {
			curLimit = m.ForkTick
		}
		cur = m.ParentID
	}

	cur = idB
	curLimitB := kernel.Tick(1<<62 - 1)
	for cur != "" {
		m, gErr := s.GetTimeline(ctx, cur)
		if gErr != nil {
			return "", 0, gErr
		}
		if m.HeadTick < curLimitB {
			curLimitB = m.HeadTick
		}
		if limitA, ok := ancA[m.ID]; ok {
			common := limitA
			if curLimitB < common {
				common = curLimitB
			}
			return m.ID, common, nil
		}
		if m.ParentID == "" {
			break
		}
		if m.ForkTick < curLimitB {
			curLimitB = m.ForkTick
		}
		cur = m.ParentID
	}
	return "", 0, fmt.Errorf("no common ancestor between %s and %s", idA, idB)
}

func (s *TimelineStore) beginImmediate(ctx context.Context) (*sql.Tx, error) {
	tx, err := s.writer.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	// Ensure write lock acquisition upfront by executing a no-op write-intent pragma/check is avoided
	// because modernc.org/sqlite serializes via SetMaxOpenConns(1) + busy_timeout=5000.
	return tx, nil
}

// CompressGzip compresses raw bytes with gzip.BestSpeed.
func CompressGzip(raw []byte) ([]byte, error) {
	return compressGzip(raw)
}

// DecompressGzip decompresses gzip-encoded bytes.
func DecompressGzip(gz []byte) ([]byte, error) {
	return decompressGzip(gz)
}

// InjectCommandLogWriteFault installs a SQLite BEFORE INSERT trigger on command_log inside dataDir
// so integration tests can verify deterministic rollback when durable turn persistence fails.
func InjectCommandLogWriteFault(ctx context.Context, dataDir string) error {
	dbPath := filepath.Join(dataDir, "state", "timelines.sqlite")
	db, err := sql.Open("sqlite", sqliteFileURI(dbPath, "_pragma=busy_timeout(5000)"))
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	_, err = db.ExecContext(ctx, `CREATE TRIGGER IF NOT EXISTS fail_cmd_insert BEFORE INSERT ON command_log BEGIN SELECT RAISE(ABORT, 'injected disk fault'); END;`)
	return err
}

func compressGzip(raw []byte) ([]byte, error) {
	var buf bytes.Buffer
	gw := gzipWriterPool.Get().(*gzip.Writer)
	gw.Reset(&buf)
	defer func() {
		gw.Reset(io.Discard)
		gzipWriterPool.Put(gw)
	}()
	if _, err := gw.Write(raw); err != nil {
		_ = gw.Close()
		return nil, fmt.Errorf("gzip write: %w", err)
	}
	if err := gw.Close(); err != nil {
		return nil, fmt.Errorf("gzip close: %w", err)
	}
	return buf.Bytes(), nil
}

func decompressGzip(gz []byte) ([]byte, error) {
	r := bytes.NewReader(gz)
	var gr *gzip.Reader
	if pooled := gzipReaderPool.Get(); pooled != nil {
		gr = pooled.(*gzip.Reader)
		if err := gr.Reset(r); err != nil {
			return nil, fmt.Errorf("init gzip reader: %w", err)
		}
	} else {
		var err error
		gr, err = gzip.NewReader(r)
		if err != nil {
			return nil, fmt.Errorf("init gzip reader: %w", err)
		}
	}
	defer func() {
		if err := gr.Close(); err == nil {
			gzipReaderPool.Put(gr)
		}
	}()
	out, err := io.ReadAll(io.LimitReader(gr, MaxDecompressedSnapshotBytes+1))
	if err != nil {
		return nil, fmt.Errorf("gzip read: %w", err)
	}
	if int64(len(out)) > MaxDecompressedSnapshotBytes {
		return nil, fmt.Errorf("%w: exceeds %d bytes", ErrSnapshotTooLarge, MaxDecompressedSnapshotBytes)
	}
	return out, nil
}
