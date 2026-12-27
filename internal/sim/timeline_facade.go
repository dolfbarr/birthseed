package sim

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

// ErrTimelineArchiveNil is returned when an operation is invoked on a nil or uninitialized TimelineArchive.
var (
	ErrTimelineArchiveNil     = errors.New("sim: timeline archive is nil")
	ErrIronmanForkForbidden   = storage.ErrIronmanForkForbidden
	ErrIronmanRewindForbidden = storage.ErrIronmanRewindForbidden
	ErrHallOfFameNotFound     = storage.ErrHallOfFameNotFound
)

// TimelineMeta describes one node in the persisted Git-like branching timeline tree.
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

// HallOfFameRecord mirrors storage.HallOfFameRecord across the sim boundary so UI/CLI never import internal/storage.
type HallOfFameRecord = storage.HallOfFameRecord

// HallOfFameFilter mirrors storage.HallOfFameFilter across the sim boundary.
type HallOfFameFilter = storage.HallOfFameFilter

// AspirationProfileRecord mirrors storage.AspirationProfileRecord across the sim boundary.
type AspirationProfileRecord = storage.AspirationProfileRecord

// TelemetryPoint records one numeric time-series measurement for branch diffing.
type TelemetryPoint struct {
	Tick     kernel.Tick     `json:"tick"`
	EntityID kernel.EntityID `json:"entity_id"`
	Metric   string          `json:"metric"`
	Value    float64         `json:"value"`
}

// CommandLogMeta attaches optional RPC idempotency key and cached receipt JSON to a persisted command.
type CommandLogMeta = storage.CommandLogMeta

// IdempotencyRecord mirrors storage.IdempotencyRecord across the sim boundary.
type IdempotencyRecord = storage.IdempotencyRecord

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

// TimelineArchive hides SQLite persistence details behind the sim boundary so UI and CLI packages
// never import internal/storage directly.
type TimelineArchive struct {
	store *storage.TimelineStore
}

// OpenTimelineArchive opens or initializes persistent timeline storage inside dataDir.
func OpenTimelineArchive(ctx context.Context, dataDir string) (*TimelineArchive, error) {
	store, err := storage.OpenTimelineStore(ctx, dataDir)
	if err != nil {
		return nil, err
	}
	return &TimelineArchive{store: store}, nil
}

// DBPath returns the filesystem path to timelines.sqlite, or "" when the archive is nil.
func (a *TimelineArchive) DBPath() string {
	if a == nil || a.store == nil {
		return ""
	}
	return a.store.DBPath()
}

// Close flushes queued async keyframes and cleanly closes the underlying store.
func (a *TimelineArchive) Close() error {
	if a == nil || a.store == nil {
		return nil
	}
	return a.store.Close()
}

// FlushAsyncKeyframes blocks until queued background keyframes are committed.
func (a *TimelineArchive) FlushAsyncKeyframes() error {
	if a == nil || a.store == nil {
		return nil
	}
	return a.store.FlushAsyncKeyframes()
}

// GetTimeline fetches persisted metadata for timeline id.
func (a *TimelineArchive) GetTimeline(ctx context.Context, id string) (TimelineMeta, error) {
	if a == nil || a.store == nil {
		return TimelineMeta{}, ErrTimelineArchiveNil
	}
	meta, err := a.store.GetTimeline(ctx, id)
	if err != nil {
		return TimelineMeta{}, err
	}
	return fromStorageTimelineMeta(meta), nil
}

// CreateTimeline registers a new timeline and stores its initial compressed keyframe atomically.
func (a *TimelineArchive) CreateTimeline(ctx context.Context, meta TimelineMeta, initialSnapshot []byte) error {
	if a == nil || a.store == nil {
		return ErrTimelineArchiveNil
	}
	return a.store.CreateTimeline(ctx, toStorageTimelineMeta(meta), initialSnapshot)
}

// ForkTimeline performs an O(1) persistent branch fork from parentID at the given tick/sequence offsets.
func (a *TimelineArchive) ForkTimeline(
	ctx context.Context,
	parentID, childID, childName string,
	forkTick kernel.Tick,
	forkSeq uint64,
	forkChronSeq uint64,
	snapshotAtFork []byte,
) (TimelineMeta, error) {
	if a == nil || a.store == nil {
		return TimelineMeta{}, ErrTimelineArchiveNil
	}
	meta, err := a.store.ForkTimeline(ctx, parentID, childID, childName, forkTick, forkSeq, forkChronSeq, snapshotAtFork)
	if err != nil {
		return TimelineMeta{}, err
	}
	return fromStorageTimelineMeta(meta), nil
}

// RenameTimeline updates the display name of a persisted timeline (UX-P0-10).
func (a *TimelineArchive) RenameTimeline(ctx context.Context, id, name string) (TimelineMeta, error) {
	if a == nil || a.store == nil {
		return TimelineMeta{}, ErrTimelineArchiveNil
	}
	meta, err := a.store.RenameTimeline(ctx, id, name)
	if err != nil {
		return TimelineMeta{}, err
	}
	return fromStorageTimelineMeta(meta), nil
}

// DeleteTimeline safely removes a persisted timeline and its associated data in one transaction (UX-P0-10).
func (a *TimelineArchive) DeleteTimeline(ctx context.Context, id string) error {
	if a == nil || a.store == nil {
		return ErrTimelineArchiveNil
	}
	return a.store.DeleteTimeline(ctx, id)
}

// RecordTurn persists turn commands, newly emitted chronicle entries, telemetry, and head pointers atomically.
func (a *TimelineArchive) RecordTurn(ctx context.Context, timelineID string, batch TurnBatch) error {
	if a == nil || a.store == nil {
		return ErrTimelineArchiveNil
	}
	telemetry := make([]storage.TelemetryPoint, len(batch.Telemetry))
	for i, pt := range batch.Telemetry {
		telemetry[i] = storage.TelemetryPoint{
			Tick:     pt.Tick,
			EntityID: pt.EntityID,
			Metric:   pt.Metric,
			Value:    pt.Value,
		}
	}
	return a.store.RecordTurn(ctx, timelineID, storage.TurnBatch{
		HeadTick:     batch.HeadTick,
		HeadSeq:      batch.HeadSeq,
		HeadChronSeq: batch.HeadChronSeq,
		Commands:     batch.Commands,
		CommandMeta:  batch.CommandMeta,
		NewChronicle: batch.NewChronicle,
		Telemetry:    telemetry,
	})
}

// LookupIdempotencyKey checks whether key was already committed on timelineID.
func (a *TimelineArchive) LookupIdempotencyKey(ctx context.Context, timelineID, key string) (IdempotencyRecord, bool, error) {
	if a == nil || a.store == nil {
		return IdempotencyRecord{}, false, ErrTimelineArchiveNil
	}
	return a.store.LookupIdempotencyKey(ctx, timelineID, key)
}

// QueryTelemetry returns monthly telemetry points along the full recursive lineage for one metric.
func (a *TimelineArchive) QueryTelemetry(ctx context.Context, timelineID string, entityID kernel.EntityID, metric string) ([]TelemetryPoint, error) {
	if a == nil || a.store == nil {
		return nil, ErrTimelineArchiveNil
	}
	raw, err := a.store.QueryTelemetry(ctx, timelineID, entityID, metric)
	if err != nil {
		return nil, err
	}
	out := make([]TelemetryPoint, len(raw))
	for i, pt := range raw {
		out[i] = TelemetryPoint{Tick: pt.Tick, EntityID: pt.EntityID, Metric: pt.Metric, Value: pt.Value}
	}
	return out, nil
}

// QueryTelemetryBatch returns monthly telemetry points for multiple metrics in a single recursive query.
func (a *TimelineArchive) QueryTelemetryBatch(ctx context.Context, timelineID string, entityID kernel.EntityID, metrics []string) (map[string][]TelemetryPoint, error) {
	if a == nil || a.store == nil {
		return nil, ErrTimelineArchiveNil
	}
	raw, err := a.store.QueryTelemetryBatch(ctx, timelineID, entityID, metrics)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]TelemetryPoint, len(raw))
	for k, slice := range raw {
		pts := make([]TelemetryPoint, len(slice))
		for i, pt := range slice {
			pts[i] = TelemetryPoint{Tick: pt.Tick, EntityID: pt.EntityID, Metric: pt.Metric, Value: pt.Value}
		}
		out[k] = pts
	}
	return out, nil
}

// QueryChroniclePage returns cursor-paginated chronicle entries strictly older than beforeSeq.
func (a *TimelineArchive) QueryChroniclePage(
	ctx context.Context,
	timelineID string,
	actorID *kernel.EntityID,
	beforeSeq uint64,
	limit int,
) ([]kernel.ChronicleEntry, bool, error) {
	if a == nil || a.store == nil {
		return nil, false, ErrTimelineArchiveNil
	}
	return a.store.QueryChroniclePage(ctx, timelineID, actorID, beforeSeq, limit)
}

// QueryChroniclePageScoped returns cursor-paginated chronicle entries filtered by scope
// ("personal_feed", "world", or "all").
func (a *TimelineArchive) QueryChroniclePageScoped(
	ctx context.Context,
	timelineID string,
	actorID *kernel.EntityID,
	beforeSeq uint64,
	limit int,
	scope string,
) ([]kernel.ChronicleEntry, bool, error) {
	if a == nil || a.store == nil {
		return nil, false, ErrTimelineArchiveNil
	}
	return a.store.QueryChroniclePageScoped(ctx, timelineID, actorID, beforeSeq, limit, scope)
}

// GetSeenPanels returns sorted UI panel keys previously seen for (timelineID, actorEntityID).
func (a *TimelineArchive) GetSeenPanels(ctx context.Context, timelineID string, actorEntityID kernel.EntityID) ([]string, error) {
	if a == nil || a.store == nil {
		return nil, ErrTimelineArchiveNil
	}
	return a.store.GetSeenPanels(ctx, timelineID, actorEntityID)
}

// MarkPanelsSeen marks UI panel keys as seen for (timelineID, actorEntityID) without affecting replay state.
func (a *TimelineArchive) MarkPanelsSeen(ctx context.Context, timelineID string, actorEntityID kernel.EntityID, panelKeys []string, tick kernel.Tick) error {
	if a == nil || a.store == nil {
		return ErrTimelineArchiveNil
	}
	return a.store.MarkPanelsSeen(ctx, timelineID, actorEntityID, panelKeys, tick)
}

// SeedSeenPanels idempotently seeds initial unlocked UI panel keys for a new timeline or heir actor.
func (a *TimelineArchive) SeedSeenPanels(ctx context.Context, timelineID string, actorEntityID kernel.EntityID, panelKeys []string, tick kernel.Tick) error {
	if a == nil || a.store == nil {
		return ErrTimelineArchiveNil
	}
	return a.store.SeedSeenPanels(ctx, timelineID, actorEntityID, panelKeys, tick)
}

// LoadCommandsAfter loads every command strictly after afterSeq along timelineID's lineage.
func (a *TimelineArchive) LoadCommandsAfter(ctx context.Context, timelineID string, afterSeq uint64, expectedPackSimHash string) ([]kernel.CommandEnvelope, error) {
	if a == nil || a.store == nil {
		return nil, ErrTimelineArchiveNil
	}
	return a.store.LoadCommandsAfter(ctx, timelineID, afterSeq, expectedPackSimHash)
}

// ListTimelines returns all persisted timelines ordered by creation time ascending, then ID.
func (a *TimelineArchive) ListTimelines(ctx context.Context) ([]TimelineMeta, error) {
	if a == nil || a.store == nil {
		return nil, ErrTimelineArchiveNil
	}
	metas, err := a.store.ListTimelines(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]TimelineMeta, len(metas))
	for i, m := range metas {
		out[i] = fromStorageTimelineMeta(m)
	}
	return out, nil
}

// QueryActorChronicle returns chronologically ordered personal and global chronicle entries
// for actorID along the recursive ancestor lineage.
func (a *TimelineArchive) QueryActorChronicle(ctx context.Context, timelineID string, actorID kernel.EntityID, limit int) ([]kernel.ChronicleEntry, error) {
	if a == nil || a.store == nil {
		return nil, ErrTimelineArchiveNil
	}
	return a.store.QueryActorChronicle(ctx, timelineID, actorID, limit)
}

// FindLCA computes the lowest common ancestor timeline ID and fork tick between idA and idB.
func (a *TimelineArchive) FindLCA(ctx context.Context, idA, idB string) (string, kernel.Tick, error) {
	if a == nil || a.store == nil {
		return "", 0, ErrTimelineArchiveNil
	}
	return a.store.FindLCA(ctx, idA, idB)
}

// SaveKeyframeAsync enqueues rawSnapshot for background compression and keyframe storage.
func (a *TimelineArchive) SaveKeyframeAsync(timelineID string, tick kernel.Tick, seqNo uint64, raw []byte) {
	if a == nil || a.store == nil {
		return
	}
	a.store.SaveKeyframeAsync(timelineID, tick, seqNo, raw)
}

// CompressSnapshot compresses raw snapshot JSON using gzip.BestSpeed.
func CompressSnapshot(raw []byte) ([]byte, error) {
	return storage.CompressGzip(raw)
}

// DecompressSnapshot decompresses a gzip-encoded snapshot payload with size safety bounds.
func DecompressSnapshot(gz []byte) ([]byte, error) {
	return storage.DecompressGzip(gz)
}

// AttachTimelineArchive links archive and active timelineID to the engine for archive-backed history queries.
func (e *Engine) AttachTimelineArchive(archive *TimelineArchive, timelineID string) {
	if e == nil {
		return
	}
	if archive == nil {
		e.AttachTimelineStore(nil, timelineID)
		return
	}
	e.AttachTimelineStore(archive.store, timelineID)
}

// DiffStoredTimelineArchives compares two persisted timelines by replaying from nearest keyframes to common tick or heads.
func (e *Engine) DiffStoredTimelineArchives(
	ctx context.Context,
	archive *TimelineArchive,
	lang, idA, idB string,
	latestHeads bool,
) (TimelineDiffDTO, error) {
	if e == nil {
		return TimelineDiffDTO{}, fmt.Errorf("sim: engine is nil")
	}
	if archive == nil || archive.store == nil {
		return TimelineDiffDTO{}, ErrTimelineArchiveNil
	}
	return e.DiffStoredTimelines(ctx, archive.store, lang, idA, idB, latestHeads)
}

// SaveKeyframeSync writes a compressed keyframe synchronously (used for Ironman commits/exit).
func (a *TimelineArchive) SaveKeyframeSync(ctx context.Context, timelineID string, tick kernel.Tick, seqNo uint64, raw []byte) error {
	if a == nil || a.store == nil {
		return ErrTimelineArchiveNil
	}
	return a.store.SaveKeyframeSync(ctx, timelineID, tick, seqNo, raw)
}

// LoadNearestKeyframe loads the nearest archived snapshot <= targetTick (e.g. for Hall of Fame evolved-world spawning).
func (a *TimelineArchive) LoadNearestKeyframe(ctx context.Context, timelineID string, targetTick kernel.Tick) ([]byte, kernel.Tick, uint64, error) {
	if a == nil || a.store == nil {
		return nil, 0, 0, ErrTimelineArchiveNil
	}
	return a.store.LoadNearestKeyframe(ctx, timelineID, targetTick)
}

// LoadTimelineKeyframeForResume loads a keyframe for interactive play while enforcing Ironman no-rewind rules.
func (a *TimelineArchive) LoadTimelineKeyframeForResume(ctx context.Context, timelineID string, maxTick kernel.Tick) ([]byte, kernel.Tick, uint64, error) {
	if a == nil || a.store == nil {
		return nil, 0, 0, ErrTimelineArchiveNil
	}
	return a.store.LoadTimelineKeyframeForResume(ctx, timelineID, maxTick)
}

// UpsertHallOfFame inserts or updates a permanent Hall of Fame record in timelines.sqlite.
func (a *TimelineArchive) UpsertHallOfFame(ctx context.Context, rec HallOfFameRecord) error {
	if a == nil || a.store == nil {
		return ErrTimelineArchiveNil
	}
	return a.store.UpsertHallOfFame(ctx, rec)
}

// QueryHallOfFame returns filtered, sorted Hall of Fame past-life entries.
func (a *TimelineArchive) QueryHallOfFame(ctx context.Context, filter HallOfFameFilter) ([]HallOfFameRecord, error) {
	if a == nil || a.store == nil {
		return nil, ErrTimelineArchiveNil
	}
	return a.store.QueryHallOfFame(ctx, filter)
}

// GetHallOfFameEntry loads one Hall of Fame entry by ID.
func (a *TimelineArchive) GetHallOfFameEntry(ctx context.Context, id string) (HallOfFameRecord, error) {
	if a == nil || a.store == nil {
		return HallOfFameRecord{}, ErrTimelineArchiveNil
	}
	return a.store.GetHallOfFameEntry(ctx, id)
}

// SaveAspirationProfile persists the player's local Bradley-Terry aspiration profile.
func (a *TimelineArchive) SaveAspirationProfile(ctx context.Context, rec AspirationProfileRecord) error {
	if a == nil || a.store == nil {
		return ErrTimelineArchiveNil
	}
	return a.store.SaveAspirationProfile(ctx, rec)
}

// LoadAspirationProfile reads the player's local Bradley-Terry aspiration profile.
func (a *TimelineArchive) LoadAspirationProfile(ctx context.Context) (AspirationProfileRecord, bool, error) {
	if a == nil || a.store == nil {
		return AspirationProfileRecord{}, false, ErrTimelineArchiveNil
	}
	return a.store.LoadAspirationProfile(ctx)
}

func toStorageTimelineMeta(m TimelineMeta) storage.TimelineMeta {
	return storage.TimelineMeta{
		ID:                m.ID,
		Name:              m.Name,
		ParentID:          m.ParentID,
		ForkTick:          m.ForkTick,
		ForkSeq:           m.ForkSeq,
		ForkChronSeq:      m.ForkChronSeq,
		Seed:              m.Seed,
		PackSimHash:       m.PackSimHash,
		Packs:             slices.Clone(m.Packs),
		HeadTick:          m.HeadTick,
		HeadSeq:           m.HeadSeq,
		HeadChronSeq:      m.HeadChronSeq,
		CreatedAt:         m.CreatedAt,
		IsIronman:         m.IsIronman,
		ScenarioID:        m.ScenarioID,
		QuickStartPreset:  m.QuickStartPreset,
		WorldEpochYear:    m.WorldEpochYear,
		LaunchOptionsJSON: m.LaunchOptionsJSON,
	}
}

func fromStorageTimelineMeta(m storage.TimelineMeta) TimelineMeta {
	return TimelineMeta{
		ID:                m.ID,
		Name:              m.Name,
		ParentID:          m.ParentID,
		ForkTick:          m.ForkTick,
		ForkSeq:           m.ForkSeq,
		ForkChronSeq:      m.ForkChronSeq,
		Seed:              m.Seed,
		PackSimHash:       m.PackSimHash,
		Packs:             slices.Clone(m.Packs),
		HeadTick:          m.HeadTick,
		HeadSeq:           m.HeadSeq,
		HeadChronSeq:      m.HeadChronSeq,
		CreatedAt:         m.CreatedAt,
		IsIronman:         m.IsIronman,
		ScenarioID:        m.ScenarioID,
		QuickStartPreset:  m.QuickStartPreset,
		WorldEpochYear:    m.WorldEpochYear,
		LaunchOptionsJSON: m.LaunchOptionsJSON,
	}
}
