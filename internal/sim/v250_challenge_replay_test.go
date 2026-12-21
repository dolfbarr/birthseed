package sim_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV250ChallengeCodeRoundTripAndWeeklyDeterminism(t *testing.T) {
	w1 := sim.WeeklyChallengeSpec(2026, 51, "deadbeef12345678")
	w1b := sim.WeeklyChallengeSpec(2026, 51, "deadbeef12345678")
	w2 := sim.WeeklyChallengeSpec(2026, 52, "deadbeef12345678")

	if w1 != w1b {
		t.Fatalf("weekly challenge not deterministic: %+v vs %+v", w1, w1b)
	}
	if w1.Seed == w2.Seed {
		t.Fatalf("adjacent ISO weeks produced identical seed %d", w1.Seed)
	}
	if !w1.Ironman || !w2.Ironman {
		t.Fatalf("weekly challenges must enforce Ironman mode: w1=%+v w2=%+v", w1, w2)
	}

	code1 := sim.EncodeChallengeCode(w1)
	if !strings.HasPrefix(code1, "BS25-") {
		t.Fatalf("expected BS25- prefix, got %q", code1)
	}
	dec1, err := sim.DecodeChallengeCode(strings.ToLower(code1))
	if err != nil {
		t.Fatalf("DecodeChallengeCode(lowercase): %v", err)
	}
	if dec1 != w1 {
		t.Fatalf("round-trip mismatch: got %+v want %+v", dec1, w1)
	}

	// Corrupt checksum character -> must fail CRC16 check.
	corrupted := code1[:len(code1)-1]
	if code1[len(code1)-1] == 'A' {
		corrupted += "B"
	} else {
		corrupted += "A"
	}
	if _, err := sim.DecodeChallengeCode(corrupted); err == nil {
		t.Fatalf("expected CRC error for corrupted code %q", corrupted)
	}
	if _, err := sim.DecodeChallengeCode("INVALID-CODE"); err == nil {
		t.Fatal("expected error for invalid prefix")
	}

	// WeeklyChallengeForTime, SummarizeChallenge, and LaunchOptionsForChallenge.
	nowSpec := sim.WeeklyChallengeForTime(time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC), "abcdef1234567890")
	sum := sim.SummarizeChallenge(nowSpec)
	if sum.Code == "" || sum.Seed == "" || sum.Title == "" {
		t.Fatalf("incomplete summary: %+v", sum)
	}
	opts := sim.LaunchOptionsForChallenge(nowSpec)
	if !opts.Ironman {
		t.Fatalf("expected LaunchOptions.Ironman=true, got %+v", opts)
	}
}

func TestV250ReplayBuildExportAndVerifyExactDeterminism(t *testing.T) {
	ctx := context.Background()
	spec := sim.WeeklyChallengeSpec(2026, 51, "testpack")
	code := sim.EncodeChallengeCode(spec)
	opts := sim.LaunchOptionsForChallenge(spec)

	eng, err := sim.NewPlayableEngineFromPackConfig(sim.PackLoadConfig{}, spec.Seed, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableEngineFromPackConfig: %v", err)
	}
	var records []sim.ReplayCommandRecord
	var seq uint64
	focusPayload, _ := json.Marshal(map[string]string{"focus": "upskill"})
	cmdFocus := kernel.CommandEnvelope{
		SeqNo:   1,
		Type:    "set_focus",
		Tick:    eng.State.Clock.Tick,
		Payload: focusPayload,
	}
	if _, err := eng.Apply(cmdFocus); err != nil {
		t.Fatalf("Apply set_focus: %v", err)
	}
	seq++
	records = append(records, sim.ReplayCommandRecord{Seq: seq, Tick: cmdFocus.Tick, Envelope: cmdFocus})

	for step := 0; step < 6; step++ {
		if len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			p, _ := json.Marshal(map[string]string{
				"interrupt_id": intr.ID,
				"choice_id":    intr.Choices[0].ID,
			})
			seq++
			c := kernel.CommandEnvelope{
				SeqNo:   seq,
				Type:    "resolve_interrupt",
				Tick:    eng.State.Clock.Tick,
				Payload: p,
			}
			if _, err := eng.Apply(c); err != nil {
				t.Fatalf("resolve_interrupt: %v", err)
			}
			records = append(records, sim.ReplayCommandRecord{Seq: seq, Tick: c.Tick, Envelope: c})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", step, err)
		}
	}

	bundle, err := sim.BuildReplayBundle(eng, spec.Seed, kernel.CadenceMonthly, opts, code, records)
	if err != nil {
		t.Fatalf("BuildReplayBundle: %v", err)
	}

	outPath := filepath.Join(t.TempDir(), "weekly_replay.json")
	if err := sim.WriteReplayFile(outPath, bundle); err != nil {
		t.Fatalf("WriteReplayFile: %v", err)
	}
	loaded, err := sim.ReadReplayFile(outPath)
	if err != nil {
		t.Fatalf("ReadReplayFile: %v", err)
	}

	rep, err := sim.VerifyReplay(loaded, sim.PackLoadConfig{})
	if err != nil {
		t.Fatalf("VerifyReplay failed: %v (report=%+v)", err, rep)
	}
	if !rep.Verified || rep.Actual.StateSHA256 != rep.Expected.StateSHA256 {
		t.Fatalf("expected verified exact SHA match: %+v", rep)
	}

	// Tampered digest must fail with ErrReplayMismatch.
	tampered := loaded
	tampered.ExpectedDigest.StateSHA256 = "0000000000000000000000000000000000000000000000000000000000000000"
	badRep, badErr := sim.VerifyReplay(tampered, sim.PackLoadConfig{})
	if !errors.Is(badErr, sim.ErrReplayMismatch) || badRep.Verified {
		t.Fatalf("expected ErrReplayMismatch on tampered digest, got err=%v rep=%+v", badErr, badRep)
	}

	// ExportReplayFromTimeline round-trip via SQLite TimelineArchive.
	dataDir := t.TempDir()
	archive, err := sim.OpenTimelineArchive(ctx, dataDir)
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = archive.Close() }()

	freshOpts := sim.DefaultLaunchOptions()
	freshOpts.Ironman = true
	freshEng, err := sim.NewPlayableEngineFromPackConfig(sim.PackLoadConfig{}, 777001, kernel.CadenceMonthly, freshOpts)
	if err != nil {
		t.Fatalf("NewPlayableEngineFromPackConfig archive: %v", err)
	}
	if err := sim.PersistInitialTimeline(ctx, archive, freshEng, "tl-v250", "Replay Test", 0, freshOpts); err != nil {
		t.Fatalf("PersistInitialTimeline: %v", err)
	}
	var headSeq uint64
	for i := 0; i < 3; i++ {
		var turnCmds []kernel.CommandEnvelope
		if len(freshEng.State.PendingInterrupts) > 0 {
			intr := freshEng.State.PendingInterrupts[0]
			p, _ := json.Marshal(map[string]string{"interrupt_id": intr.ID, "choice_id": intr.Choices[0].ID})
			headSeq++
			c := kernel.CommandEnvelope{SeqNo: headSeq, Type: "resolve_interrupt", Tick: freshEng.State.Clock.Tick, Payload: p}
			if _, err := freshEng.Apply(c); err != nil {
				t.Fatalf("archive resolve_interrupt: %v", err)
			}
			turnCmds = append(turnCmds, c)
		}
		if _, err := freshEng.StepOneTick(); err != nil {
			t.Fatalf("archive StepOneTick: %v", err)
		}
		headSeq++
		if err := archive.RecordTurn(ctx, "tl-v250", sim.TurnBatch{
			HeadTick:     freshEng.State.Clock.Tick,
			HeadSeq:      headSeq,
			HeadChronSeq: freshEng.State.ChronSeqCounter,
			Commands:     turnCmds,
		}); err != nil {
			t.Fatalf("RecordTurn: %v", err)
		}
	}

	exported, err := sim.ExportReplayFromTimeline(ctx, archive, "tl-v250", sim.PackLoadConfig{})
	if err != nil {
		t.Fatalf("ExportReplayFromTimeline: %v", err)
	}
	expRep, err := sim.VerifyReplay(exported, sim.PackLoadConfig{})
	if err != nil || !expRep.Verified {
		t.Fatalf("VerifyReplay(exported) failed: err=%v rep=%+v", err, expRep)
	}
}
