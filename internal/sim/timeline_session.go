package sim

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

// InjectTimelineCommandLogWriteFault installs a SQLite command_log insert fault in dataDir for rollback testing.
func InjectTimelineCommandLogWriteFault(ctx context.Context, dataDir string) error {
	return storage.InjectCommandLogWriteFault(ctx, dataDir)
}

// TimelineSession encapsulates shared SQLite-backed timeline persistence, deterministic replay
// rollback, periodic async keyframes, and personal chronicle RAM pruning for both Server and TUI.
type TimelineSession struct {
	Archive          *TimelineArchive
	ActiveTimelineID string
	HeadSeq          uint64
	LastKeyframeTick kernel.Tick
}

// ReplayTimelineFromArchive reconstructs a deterministic Engine at timelineID's durable head
// from its nearest SQLite keyframe plus subsequent command_log entries.
func ReplayTimelineFromArchive(
	ctx context.Context,
	archive *TimelineArchive,
	bundle *Engine,
	timelineID string,
	cadence kernel.TurnCadence,
) (*Engine, TimelineMeta, error) {
	if archive == nil {
		return nil, TimelineMeta{}, fmt.Errorf("timeline archive not configured")
	}
	if bundle == nil || bundle.Bundle == nil {
		return nil, TimelineMeta{}, fmt.Errorf("engine bundle not initialized")
	}
	meta, err := archive.GetTimeline(ctx, timelineID)
	if err != nil {
		return nil, TimelineMeta{}, err
	}
	raw, kfTick, kfSeq, err := archive.LoadNearestKeyframe(ctx, timelineID, meta.HeadTick)
	if err != nil {
		return nil, TimelineMeta{}, err
	}
	fresh, err := NewEngineFromBundle(bundle.Bundle, meta.Seed, cadence)
	if err != nil {
		return nil, TimelineMeta{}, err
	}
	if _, err := fresh.LoadSnapshot(raw); err != nil {
		return nil, TimelineMeta{}, err
	}
	cmds, err := archive.LoadCommandsAfter(ctx, timelineID, kfSeq, fresh.Bundle.SimPackHash())
	if err != nil {
		return nil, TimelineMeta{}, err
	}
	cmdIdx := 0
	for fresh.State.Clock.Tick < meta.HeadTick {
		for cmdIdx < len(cmds) && cmds[cmdIdx].Tick <= fresh.State.Clock.Tick {
			if cmds[cmdIdx].Tick >= kfTick && cmds[cmdIdx].Type != "advance" {
				if err := fresh.ApplyLoggedCommand(cmds[cmdIdx]); err != nil {
					return nil, TimelineMeta{}, fmt.Errorf("replay seq %d: %w", cmds[cmdIdx].SeqNo, err)
				}
			}
			cmdIdx++
		}
		if len(fresh.State.PendingInterrupts) > 0 {
			break
		}
		if _, err := fresh.StepOneTick(); err != nil {
			return nil, TimelineMeta{}, fmt.Errorf("replay step tick %d: %w", fresh.State.Clock.Tick, err)
		}
	}
	for cmdIdx < len(cmds) && cmds[cmdIdx].Tick == meta.HeadTick {
		if cmds[cmdIdx].Type != "advance" {
			if err := fresh.ApplyLoggedCommand(cmds[cmdIdx]); err != nil {
				return nil, TimelineMeta{}, fmt.Errorf("replay tail seq %d: %w", cmds[cmdIdx].SeqNo, err)
			}
		}
		cmdIdx++
	}
	if strings.TrimSpace(meta.LaunchOptionsJSON) != "" {
		var restored LaunchOptions
		if uErr := json.Unmarshal([]byte(meta.LaunchOptionsJSON), &restored); uErr == nil {
			fresh.SetLaunchOptions(restored)
		}
	}
	fresh.AttachTimelineArchive(archive, timelineID)
	return fresh, meta, nil
}

// PersistInitialTimeline encodes eng's initial snapshot, inserts the timeline row into archive,
// and attaches archive to eng.
func PersistInitialTimeline(
	ctx context.Context,
	archive *TimelineArchive,
	eng *Engine,
	id, name string,
	headSeq uint64,
	opts LaunchOptions,
) error {
	if archive == nil || eng == nil || eng.State == nil {
		return nil
	}
	if eng.State.IronmanMode {
		opts.Ironman = true
	}
	if opts.StorytellerPreset == "" && eng.State.StorytellerPreset != "" {
		opts.StorytellerPreset = eng.State.StorytellerPreset
	}
	launchJSON, err := json.Marshal(opts)
	if err != nil {
		return fmt.Errorf("marshal launch options: %w", err)
	}
	snap, err := eng.EncodeSnapshot()
	if err != nil {
		return fmt.Errorf("encode initial snapshot: %w", err)
	}
	meta := TimelineMeta{
		ID:                id,
		Name:              name,
		Seed:              eng.State.Seed,
		PackSimHash:       eng.Bundle.SimPackHash(),
		Packs:             eng.Bundle.Order,
		HeadTick:          eng.State.Clock.Tick,
		HeadSeq:           headSeq,
		HeadChronSeq:      eng.State.ChronSeqCounter,
		CreatedAt:         time.Now().UTC().Unix(),
		IsIronman:         eng.State.IronmanMode,
		ScenarioID:        opts.ScenarioID,
		QuickStartPreset:  opts.QuickStartPreset,
		WorldEpochYear:    eng.State.Clock.Calendar.StartYear,
		LaunchOptionsJSON: string(launchJSON),
	}
	if err := archive.CreateTimeline(ctx, meta, snap); err != nil {
		return err
	}
	eng.SetLaunchOptions(opts)
	eng.AttachTimelineArchive(archive, id)
	return nil
}

// CommitTurn persists batch into archive, prunes archived personal chronicle entries from RAM,
// and triggers an asynchronous keyframe every keyframeEveryTicks ticks when > 0.
func (ts *TimelineSession) CommitTurn(
	ctx context.Context,
	eng *Engine,
	batch TurnBatch,
	keyframeEveryTicks kernel.Tick,
) error {
	if ts == nil || ts.Archive == nil || eng == nil || eng.State == nil {
		return nil
	}
	if err := ts.Archive.RecordTurn(ctx, ts.ActiveTimelineID, batch); err != nil {
		return err
	}
	ts.HeadSeq = batch.HeadSeq
	if eng.State.MaxChronicle == 0 {
		eng.PruneArchivedPersonalChronicle(200)
	}
	if keyframeEveryTicks > 0 && eng.State.Clock.Tick-ts.LastKeyframeTick >= keyframeEveryTicks {
		if snap, err := eng.EncodeSnapshot(); err == nil {
			ts.LastKeyframeTick = eng.State.Clock.Tick
			ts.Archive.SaveKeyframeAsync(ts.ActiveTimelineID, eng.State.Clock.Tick, batch.HeadSeq, snap)
		}
	}
	return nil
}

// Close flushes a final synchronous keyframe and closes the underlying archive, joining any errors.
func (ts *TimelineSession) Close(ctx context.Context, eng *Engine) error {
	if ts == nil || ts.Archive == nil {
		return nil
	}
	var kfErr error
	if eng != nil && eng.State != nil && ts.ActiveTimelineID != "" {
		if snap, err := eng.EncodeSnapshot(); err != nil {
			kfErr = fmt.Errorf("encode final keyframe: %w", err)
		} else {
			kfErr = ts.Archive.SaveKeyframeSync(ctx, ts.ActiveTimelineID, eng.State.Clock.Tick, ts.HeadSeq, snap)
		}
	}
	closeErr := ts.Archive.Close()
	return errors.Join(kfErr, closeErr)
}
