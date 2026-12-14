package sim_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
)

type advanceLogPayload struct {
	TicksExecuted int64 `json:"ticks_executed"`
}

// TestTimelineForkReplayEquivalence is the Commit-4 Hard Gate:
// Runs a 12m cadence interrupted mid-turn at tick 4, forks at the interrupt boundary,
// diverges Branch B, and proves replaying Branch B from tick-0 keyframe + command_log
// produces a byte-identical WorldState SnapshotEnvelope.
func TestTimelineForkReplayEquivalence(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store, err := storage.OpenTimelineStore(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	newEng := func() *sim.Engine {
		e, err := sim.NewEngine(sim.EngineConfig{
			Seed:    2026,
			Cadence: kernel.CadenceYearly,
			Systems: []kernel.System{testPulseSystem{interruptAt: 3}},
		})
		if err != nil {
			t.Fatalf("NewEngine: %v", err)
		}
		return e
	}

	eng := newEng()
	initSnap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("init EncodeSnapshot: %v", err)
	}
	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID:          "main",
		Name:        "Main",
		Seed:        2026,
		PackSimHash: eng.Bundle.SimPackHash(),
		Packs:       eng.Bundle.Order,
	}, initSnap); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}

	var seq uint64
	// 1. Advance 12m -> pauses at tick 4 due to PendingInterrupt fired on tick 3.
	adv1, err := eng.Advance(12)
	if err != nil || !adv1.PausedByInterrupt || adv1.TicksExecuted != 4 {
		t.Fatalf("expected mid-cadence interrupt pause at 4 ticks, got %+v err=%v", adv1, err)
	}
	seq++
	advPayload1, _ := json.Marshal(advanceLogPayload{TicksExecuted: adv1.TicksExecuted})
	if err := store.RecordTurn(ctx, "main", storage.TurnBatch{
		HeadTick:     eng.State.Clock.Tick,
		HeadSeq:      seq,
		HeadChronSeq: eng.State.ChronSeqCounter,
		Commands: []kernel.CommandEnvelope{
			{SeqNo: seq, Tick: 0, Type: "advance", Payload: advPayload1},
		},
		NewChronicle: adv1.NewChronicle,
	}); err != nil {
		t.Fatalf("RecordTurn main #1: %v", err)
	}

	// 2. Fork Branch B right while PendingInterrupt is queued at tick 4!
	forkSnap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("fork EncodeSnapshot: %v", err)
	}
	if _, err := store.ForkTimeline(ctx, "main", "branch-b", "Recover Branch",
		eng.State.Clock.Tick, seq, eng.State.ChronSeqCounter, forkSnap); err != nil {
		t.Fatalf("ForkTimeline: %v", err)
	}

	// 3. On Branch B: switch Focus -> resolve interrupt -> advance 8 more ticks.
	focusRaw, _ := sim.MarshalPayload(sim.SetFocusPayload{Focus: kernel.FocusRecover})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetFocus, Payload: focusRaw}); err != nil {
		t.Fatalf("SetFocus: %v", err)
	}
	seqFocus := seq + 1

	resolveRaw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr-1", ChoiceID: "accept"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: resolveRaw}); err != nil {
		t.Fatalf("ResolveInterrupt: %v", err)
	}
	seqResolve := seq + 2

	adv2, err := eng.Advance(8)
	if err != nil || adv2.TicksExecuted != 8 {
		t.Fatalf("Advance(8) on branch-b failed: %+v err=%v", adv2, err)
	}
	seqAdv2 := seq + 3
	advPayload2, _ := json.Marshal(advanceLogPayload{TicksExecuted: adv2.TicksExecuted})

	if err := store.RecordTurn(ctx, "branch-b", storage.TurnBatch{
		HeadTick:     eng.State.Clock.Tick,
		HeadSeq:      seqAdv2,
		HeadChronSeq: eng.State.ChronSeqCounter,
		Commands: []kernel.CommandEnvelope{
			{SeqNo: seqFocus, Tick: 4, Type: sim.CmdSetFocus, Payload: focusRaw},
			{SeqNo: seqResolve, Tick: 4, Type: sim.CmdResolveInterrupt, Payload: resolveRaw},
			{SeqNo: seqAdv2, Tick: 4, Type: "advance", Payload: advPayload2},
		},
		NewChronicle: adv2.NewChronicle,
	}); err != nil {
		t.Fatalf("RecordTurn branch-b: %v", err)
	}
	liveFinal, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("liveFinal EncodeSnapshot: %v", err)
	}

	// 4. Replay Branch B from tick-0 ancestor keyframe + full recursive command_log in a brand-new Engine.
	kfRaw, kfTick, kfSeq, err := store.LoadNearestKeyframe(ctx, "branch-b", 0)
	if err != nil || kfTick != 0 || kfSeq != 0 {
		t.Fatalf("LoadNearestKeyframe(0) failed: tick=%d seq=%d err=%v", kfTick, kfSeq, err)
	}
	replayEng := newEng()
	if _, err := replayEng.LoadSnapshot(kfRaw); err != nil {
		t.Fatalf("replay LoadSnapshot: %v", err)
	}
	cmds, err := store.LoadCommandsAfter(ctx, "branch-b", kfSeq, replayEng.Bundle.SimPackHash())
	if err != nil {
		t.Fatalf("LoadCommandsAfter: %v", err)
	}
	if len(cmds) != 4 {
		t.Fatalf("expected 4 replayed commands along main->branch-b lineage, got %d", len(cmds))
	}
	for _, cmd := range cmds {
		if cmd.Type == "advance" {
			var ap advanceLogPayload
			if err := json.Unmarshal(cmd.Payload, &ap); err != nil {
				t.Fatalf("unmarshal advance payload: %v", err)
			}
			if _, err := replayEng.Advance(ap.TicksExecuted); err != nil {
				t.Fatalf("replay Advance(%d): %v", ap.TicksExecuted, err)
			}
		} else {
			if _, err := replayEng.Apply(cmd); err != nil {
				t.Fatalf("replay Apply(%s): %v", cmd.Type, err)
			}
		}
	}

	replayedFinal, err := replayEng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("replayedFinal EncodeSnapshot: %v", err)
	}
	if !bytes.Equal(liveFinal, replayedFinal) {
		t.Fatalf("Commit-4 Hard Gate FAILED: live branch-b != replayed branch-b:\nlive=%s\nreplay=%s", string(liveFinal), string(replayedFinal))
	}
}
