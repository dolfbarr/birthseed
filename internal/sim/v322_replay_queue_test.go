package sim_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"unicode"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func hasCyrillicSim(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Cyrillic) {
			return true
		}
	}
	return false
}

func TestV322QA11PlannedActionQueueCapAndConflictRejection(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(322011, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     26,
		StartingCashUSD: 8_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// 1. Immediate-only command rejected with localized EN/RU copy.
	rawFocus, _ := sim.MarshalPayload(map[string]string{"focus": "upskill"})
	if _, err := eng.QueuePlannedAction("en", kernel.CommandEnvelope{Type: sim.CmdSetFocus, Payload: rawFocus}); err == nil {
		t.Fatal("expected immediate-only command to be rejected by QueuePlannedAction")
	} else {
		msgEN := eng.FormatCommandError("en", err)
		msgRU := eng.FormatCommandError("ru", err)
		if msgEN == "" || strings.Contains(msgEN, "[missing:") || !hasCyrillicSim(msgRU) || strings.Contains(msgRU, "[missing:") {
			t.Fatalf("unlocalized immediate-only error: en=%q ru=%q", msgEN, msgRU)
		}
	}

	// 2. Duplicate exact payload and conflicting same-command/same-tick action rejected.
	rawRent, _ := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: modern.HousingRent, Tier: modern.Tier1BR})
	if _, err := eng.QueuePlannedAction("en", kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: rawRent}); err != nil {
		t.Fatalf("first change_housing queue failed: %v", err)
	}
	if _, err := eng.QueuePlannedAction("en", kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: rawRent}); err == nil {
		t.Fatal("expected exact duplicate queued action to fail")
	} else {
		msgEN := eng.FormatCommandError("en", err)
		msgRU := eng.FormatCommandError("ru", err)
		if msgEN == "" || strings.Contains(msgEN, "[missing:") || !hasCyrillicSim(msgRU) {
			t.Fatalf("unlocalized duplicate error: en=%q ru=%q", msgEN, msgRU)
		}
	}
	rawRoommates, _ := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: modern.HousingRoommates})
	if _, err := eng.QueuePlannedAction("en", kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: rawRoommates}); err == nil {
		t.Fatal("expected conflicting same-command/same-tick queued action to fail")
	}

	// 3. Cancel missing action returns localized error.
	if _, err := eng.CancelPlannedAction("ru", "plan_nonexistent_999"); err == nil {
		t.Fatal("expected error cancelling unknown planned action")
	} else {
		msgRU := eng.FormatCommandError("ru", err)
		if !hasCyrillicSim(msgRU) || strings.Contains(msgRU, "[missing:") {
			t.Fatalf("expected localized RU not-found error, got %q", msgRU)
		}
	}

	// 4. Fill queue to MaxPlannedActions (16) and assert the 17th is rejected cleanly.
	for i := len(eng.State.PlannedActions); i < sim.MaxPlannedActions; i++ {
		eng.State.PlannedActions = append(eng.State.PlannedActions, kernel.PlannedAction{
			ID:            "synthetic_slot_" + string(rune('a'+i)),
			CommandType:   "synthetic_cmd_" + string(rune('a'+i)),
			QueuedAtTick:  eng.State.Clock.Tick,
			ExecuteAtTick: eng.State.Clock.Tick + 2,
			LeadMonths:    2,
		})
	}
	rawLic, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	_, capErr := eng.QueuePlannedAction("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic})
	if capErr == nil {
		t.Fatalf("expected 17th queued action to fail at MaxPlannedActions=%d", sim.MaxPlannedActions)
	}
	msgEN := eng.FormatCommandError("en", capErr)
	msgRU := eng.FormatCommandError("ru", capErr)
	if !strings.Contains(msgEN, "16") || !hasCyrillicSim(msgRU) || strings.Contains(msgRU, "[missing:") {
		t.Fatalf("expected localized queue-full error mentioning 16, got en=%q ru=%q", msgEN, msgRU)
	}
}

func TestV322QA03VerifyReplayMultiStepOpportunitiesInterruptsAndFork(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dataDir := t.TempDir()
	archive, err := sim.OpenTimelineArchive(ctx, dataDir)
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = archive.Close() }()

	customOpts := sim.LaunchOptions{
		Mode:             modern.LaunchModeCustomBirth,
		CountryISO3:      "DEU",
		CityDefID:        "world:city:deu_munich",
		QuickStartPreset: "age25_early_career",
		StartingCashUSD:  4_500_000,
	}
	eng, err := sim.NewPlayableEngineFromPackConfig(sim.PackLoadConfig{}, 322003, kernel.CadenceMonthly, customOpts)
	if err != nil {
		t.Fatalf("NewPlayableEngineFromPackConfig: %v", err)
	}
	if err := sim.PersistInitialTimeline(ctx, archive, eng, "root", "Munich Custom", 0, customOpts); err != nil {
		t.Fatalf("PersistInitialTimeline: %v", err)
	}

	var headSeq uint64
	stepAndRecord := func(tlID string, steps int) {
		t.Helper()
		for i := 0; i < steps; i++ {
			var turnCmds []kernel.CommandEnvelope
			for len(eng.State.PendingInterrupts) > 0 {
				intr := eng.State.PendingInterrupts[0]
				p, _ := json.Marshal(map[string]string{
					"interrupt_id": intr.ID,
					"choice_id":    intr.Choices[0].ID,
				})
				headSeq++
				c := kernel.CommandEnvelope{
					TimelineID: tlID,
					SeqNo:      headSeq,
					Tick:       eng.State.Clock.Tick,
					Type:       sim.CmdResolveInterrupt,
					Payload:    p,
				}
				if _, err := eng.Apply(c); err != nil {
					t.Fatalf("resolve_interrupt at tick %d: %v", eng.State.Clock.Tick, err)
				}
				turnCmds = append(turnCmds, c)
			}
			adv, err := eng.Advance(1)
			if err != nil {
				t.Fatalf("Advance(1) at tick %d: %v", eng.State.Clock.Tick, err)
			}
			headSeq++
			advPayload, _ := json.Marshal(map[string]any{"ticks": adv.TicksExecuted})
			turnCmds = append(turnCmds, kernel.CommandEnvelope{
				TimelineID: tlID,
				SeqNo:      headSeq,
				Tick:       eng.State.Clock.Tick,
				Type:       "advance",
				Payload:    advPayload,
			})
			if err := archive.RecordTurn(ctx, tlID, sim.TurnBatch{
				HeadTick:     eng.State.Clock.Tick,
				HeadSeq:      headSeq,
				HeadChronSeq: eng.State.ChronSeqCounter,
				Commands:     turnCmds,
			}); err != nil {
				t.Fatalf("RecordTurn(%s): %v", tlID, err)
			}
		}
	}

	// Pre-fork command on root at tick 0 + advance 5 ticks (will encounter opportunities/interrupts).
	focusPayload, _ := json.Marshal(map[string]string{"focus": "upskill"})
	headSeq++
	preForkCmd := kernel.CommandEnvelope{
		TimelineID: "root",
		SeqNo:      headSeq,
		Tick:       eng.State.Clock.Tick,
		Type:       sim.CmdSetFocus,
		Payload:    focusPayload,
	}
	if _, err := eng.Apply(preForkCmd); err != nil {
		t.Fatalf("Apply pre-fork set_focus: %v", err)
	}
	if err := archive.RecordTurn(ctx, "root", sim.TurnBatch{
		HeadTick:     eng.State.Clock.Tick,
		HeadSeq:      headSeq,
		HeadChronSeq: eng.State.ChronSeqCounter,
		Commands:     []kernel.CommandEnvelope{preForkCmd},
	}); err != nil {
		t.Fatalf("RecordTurn pre-fork cmd: %v", err)
	}

	stepAndRecord("root", 5)

	// Fork child branch at tick 5.
	forkSnap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot fork: %v", err)
	}
	if _, err := archive.ForkTimeline(ctx, "root", "child", "Munich Fork", eng.State.Clock.Tick, headSeq, eng.State.ChronSeqCounter, forkSnap); err != nil {
		t.Fatalf("ForkTimeline: %v", err)
	}

	// Queue a planned action on child and advance 6 more ticks so planned action drains + opportunities occur.
	rawRent, _ := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: modern.HousingRent, Tier: modern.Tier1BR})
	if _, err := eng.QueuePlannedAction("en", kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: rawRent}); err != nil {
		t.Fatalf("QueuePlannedAction on child: %v", err)
	}
	qPayload, _ := json.Marshal(sim.QueueActionLogPayload{Type: sim.CmdChangeHousing, Payload: rawRent, Lang: "en"})
	headSeq++
	if err := archive.RecordTurn(ctx, "child", sim.TurnBatch{
		HeadTick:     eng.State.Clock.Tick,
		HeadSeq:      headSeq,
		HeadChronSeq: eng.State.ChronSeqCounter,
		Commands: []kernel.CommandEnvelope{{
			TimelineID: "child",
			SeqNo:      headSeq,
			Tick:       eng.State.Clock.Tick,
			Type:       sim.LogCmdQueueAction,
			Payload:    qPayload,
		}},
	}); err != nil {
		t.Fatalf("RecordTurn queue action: %v", err)
	}

	stepAndRecord("child", 6)

	// Export forked child and verify: must include pre-fork command, custom LaunchOptions, and verify bit-exactly!
	exported, err := sim.ExportReplayFromTimeline(ctx, archive, "child", sim.PackLoadConfig{})
	if err != nil {
		t.Fatalf("ExportReplayFromTimeline(child): %v", err)
	}
	if exported.Launch.CountryISO3 != "DEU" || exported.Launch.CityDefID != "world:city:deu_munich" || exported.Launch.StartingCashUSD != 4_500_000 {
		t.Fatalf("custom LaunchOptions not restored in exported replay: %+v", exported.Launch)
	}
	hasPreFork := false
	hasQueued := false
	for _, c := range exported.Commands {
		if c.Envelope.Type == sim.CmdSetFocus && c.Tick == 0 {
			hasPreFork = true
		}
		if c.Envelope.Type == sim.LogCmdQueueAction {
			hasQueued = true
		}
	}
	if !hasPreFork || !hasQueued {
		t.Fatalf("expected both pre-fork ancestor command (%v) and post-fork queued command (%v) in replay: %+v", hasPreFork, hasQueued, exported.Commands)
	}

	rep, err := sim.VerifyReplay(exported, sim.PackLoadConfig{})
	if err != nil || !rep.Verified {
		t.Fatalf("VerifyReplay(forked custom-birth run) failed: err=%v rep=%+v", err, rep)
	}

	// Verify DiffStoredTimelineArchives handles queued actions and engineFromSnapshot cleanly.
	diffDTO, err := eng.DiffStoredTimelineArchives(ctx, archive, "en", "root", "child", true)
	if err != nil {
		t.Fatalf("DiffStoredTimelineArchives(root, child): %v", err)
	}
	if diffDTO.LCABranchID != "root" {
		t.Fatalf("expected LCA=root, got %+v", diffDTO)
	}
}

func TestV322QA32AndQA33VerifyReplayTickCapsAndAllSixTamperVectors(t *testing.T) {
	t.Parallel()

	opts := sim.DefaultLaunchOptions()
	opts.Ironman = true
	eng, err := sim.NewPlayableEngineFromPackConfig(sim.PackLoadConfig{}, 322033, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableEngineFromPackConfig: %v", err)
	}
	var records []sim.ReplayCommandRecord
	var seq uint64
	for step := 0; step < 3; step++ {
		if len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			p, _ := json.Marshal(map[string]string{"interrupt_id": intr.ID, "choice_id": intr.Choices[0].ID})
			seq++
			c := kernel.CommandEnvelope{SeqNo: seq, Type: sim.CmdResolveInterrupt, Tick: eng.State.Clock.Tick, Payload: p}
			if _, err := eng.Apply(c); err != nil {
				t.Fatalf("resolve_interrupt: %v", err)
			}
			records = append(records, sim.ReplayCommandRecord{Seq: seq, Tick: c.Tick, Envelope: c})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick: %v", err)
		}
	}
	validBundle, err := sim.BuildReplayBundle(eng, 322033, kernel.CadenceMonthly, opts, "", records)
	if err != nil {
		t.Fatalf("BuildReplayBundle: %v", err)
	}
	if rep, err := sim.VerifyReplay(validBundle, sim.PackLoadConfig{}); err != nil || !rep.Verified {
		t.Fatalf("baseline valid bundle must verify: err=%v rep=%+v", err, rep)
	}

	// QA-32: MaxReplayVerifyTicks bounds in VerifyReplay directly.
	overTarget := validBundle
	overTarget.TargetTick = sim.MaxReplayVerifyTicks + 1
	if rep, err := sim.VerifyReplay(overTarget, sim.PackLoadConfig{}); !errors.Is(err, sim.ErrReplayMismatch) || rep.Verified {
		t.Fatalf("expected TargetTick > MaxReplayVerifyTicks to fail, got err=%v rep=%+v", err, rep)
	}

	overCmdTick := validBundle
	overCmdTick.Commands = []sim.ReplayCommandRecord{{Seq: 1, Tick: sim.MaxReplayVerifyTicks + 5}}
	if rep, err := sim.VerifyReplay(overCmdTick, sim.PackLoadConfig{}); !errors.Is(err, sim.ErrReplayMismatch) || rep.Verified {
		t.Fatalf("expected cmd.Tick > MaxReplayVerifyTicks to fail, got err=%v rep=%+v", err, rep)
	}

	overCumulative := validBundle
	overCumulative.Commands = []sim.ReplayCommandRecord{
		{Seq: 1, Tick: 0, TicksAdvance: 1300},
		{Seq: 2, Tick: 1300, TicksAdvance: 1300},
	}
	if rep, err := sim.VerifyReplay(overCumulative, sim.PackLoadConfig{}); !errors.Is(err, sim.ErrReplayMismatch) || rep.Verified {
		t.Fatalf("expected cumulative ticks > MaxReplayVerifyTicks to fail, got err=%v rep=%+v", err, rep)
	}

	// QA-33 Vector 1: Empty SimPackHash MUST fail.
	emptyHash := validBundle
	emptyHash.SimPackHash = ""
	if rep, err := sim.VerifyReplay(emptyHash, sim.PackLoadConfig{}); !errors.Is(err, sim.ErrReplayMismatch) || rep.Verified {
		t.Fatalf("QA-33 #1: empty SimPackHash must fail, got err=%v rep=%+v", err, rep)
	}

	// QA-33 Vector 2: Tampered ExpectedDigest.FinalAge MUST fail.
	badAge := validBundle
	badAge.ExpectedDigest.FinalAge++
	if rep, err := sim.VerifyReplay(badAge, sim.PackLoadConfig{}); !errors.Is(err, sim.ErrReplayMismatch) || rep.Verified {
		t.Fatalf("QA-33 #2: tampered FinalAge must fail, got err=%v rep=%+v", err, rep)
	}

	// QA-33 Vector 3: Tampered ExpectedDigest.Alive MUST fail.
	badAlive := validBundle
	badAlive.ExpectedDigest.Alive = !badAlive.ExpectedDigest.Alive
	if rep, err := sim.VerifyReplay(badAlive, sim.PackLoadConfig{}); !errors.Is(err, sim.ErrReplayMismatch) || rep.Verified {
		t.Fatalf("QA-33 #3: tampered Alive must fail, got err=%v rep=%+v", err, rep)
	}

	// QA-33 Vector 4: Tampered ExpectedDigest.ScenarioID MUST fail.
	badScen := validBundle
	badScen.ExpectedDigest.ScenarioID = "tampered_scenario_id"
	if rep, err := sim.VerifyReplay(badScen, sim.PackLoadConfig{}); !errors.Is(err, sim.ErrReplayMismatch) || rep.Verified {
		t.Fatalf("QA-33 #4: tampered ScenarioID must fail, got err=%v rep=%+v", err, rep)
	}

	// QA-33 Vector 5: +1 TargetTick mismatch MUST fail (exact Clock.Tick == TargetTick).
	plusOneTarget := validBundle
	plusOneTarget.TargetTick = validBundle.TargetTick + 1
	if rep, err := sim.VerifyReplay(plusOneTarget, sim.PackLoadConfig{}); !errors.Is(err, sim.ErrReplayMismatch) || rep.Verified {
		t.Fatalf("QA-33 #5: +1 TargetTick mismatch must fail, got err=%v rep=%+v", err, rep)
	}

	// QA-33 Vector 6a: Negative TicksAdvance MUST fail.
	negAdvance := validBundle
	negAdvance.Commands = append([]sim.ReplayCommandRecord(nil), validBundle.Commands...)
	negAdvance.Commands = append(negAdvance.Commands, sim.ReplayCommandRecord{Seq: 99, Tick: validBundle.TargetTick, TicksAdvance: -5})
	if rep, err := sim.VerifyReplay(negAdvance, sim.PackLoadConfig{}); !errors.Is(err, sim.ErrReplayMismatch) || rep.Verified {
		t.Fatalf("QA-33 #6a: negative TicksAdvance must fail, got err=%v rep=%+v", err, rep)
	}

	// QA-33 Vector 6b: Non-monotonic command ticks MUST fail.
	nonMono := validBundle
	nonMono.Commands = []sim.ReplayCommandRecord{
		{Seq: 1, Tick: 2},
		{Seq: 2, Tick: 1},
	}
	if rep, err := sim.VerifyReplay(nonMono, sim.PackLoadConfig{}); !errors.Is(err, sim.ErrReplayMismatch) || rep.Verified {
		t.Fatalf("QA-33 #6b: non-monotonic command ticks must fail, got err=%v rep=%+v", err, rep)
	}
}
