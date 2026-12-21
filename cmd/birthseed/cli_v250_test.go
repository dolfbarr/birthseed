package main

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV250ChallengeAndReplayCLI(t *testing.T) {
	// 1. birthseed challenge --week 2026-W51 --json
	var buf bytes.Buffer
	if code := runChallengeCLI([]string{"--week", "2026-W51", "--json"}, &buf); code != 0 {
		t.Fatalf("runChallengeCLI --week failed (%d): %s", code, buf.String())
	}
	var sum sim.WeeklyChallengeSummary
	if err := json.Unmarshal(buf.Bytes(), &sum); err != nil || !strings.HasPrefix(sum.Code, "BS25-") {
		t.Fatalf("invalid challenge JSON: %s (%v)", buf.String(), err)
	}

	// 2. birthseed challenge --code <BS25-...> (human text)
	buf.Reset()
	if code := runChallengeCLI([]string{"--code", sum.Code}, &buf); code != 0 {
		t.Fatalf("runChallengeCLI --code failed (%d): %s", code, buf.String())
	}
	if !strings.Contains(buf.String(), sum.Code) {
		t.Fatalf("expected code in text output: %s", buf.String())
	}

	// 3. Invalid --week and invalid --code return exit code 2.
	buf.Reset()
	if code := runChallengeCLI([]string{"--week", "bad-week"}, &buf); code != 2 {
		t.Fatalf("expected exit 2 for bad --week, got %d", code)
	}
	buf.Reset()
	if code := runChallengeCLI([]string{"--code", "BS25-INVALID"}, &buf); code != 2 {
		t.Fatalf("expected exit 2 for bad --code, got %d", code)
	}

	// 4. birthseed export-replay + birthseed verify-replay --json end-to-end.
	ctx := context.Background()
	dataDir := t.TempDir()
	archive, err := sim.OpenTimelineArchive(ctx, dataDir)
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	opts := sim.DefaultLaunchOptions()
	opts.Ironman = true
	eng, err := sim.NewPlayableEngineFromPackConfig(sim.PackLoadConfig{}, 900250, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableEngineFromPackConfig: %v", err)
	}
	if err := sim.PersistInitialTimeline(ctx, archive, eng, "cli-tl", "CLI Replay", 0, opts); err != nil {
		t.Fatalf("PersistInitialTimeline: %v", err)
	}
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}
	if err := archive.RecordTurn(ctx, "cli-tl", sim.TurnBatch{
		HeadTick:     eng.State.Clock.Tick,
		HeadSeq:      1,
		HeadChronSeq: eng.State.ChronSeqCounter,
	}); err != nil {
		t.Fatalf("RecordTurn: %v", err)
	}
	_ = archive.Close()

	replayPath := filepath.Join(t.TempDir(), "cli_replay.json")
	buf.Reset()
	if code := runExportReplayCLI([]string{"--data-dir", dataDir, "--out", replayPath}, &buf); code != 0 {
		t.Fatalf("runExportReplayCLI failed (%d): %s", code, buf.String())
	}
	if !strings.Contains(buf.String(), "Exported replay") {
		t.Fatalf("unexpected export output: %s", buf.String())
	}

	buf.Reset()
	if code := runVerifyReplayCLI([]string{"--json", replayPath}, &buf); code != 0 {
		t.Fatalf("runVerifyReplayCLI --json failed (%d): %s", code, buf.String())
	}
	var rep sim.ReplayVerifyReport
	if err := json.Unmarshal(buf.Bytes(), &rep); err != nil || !rep.Verified {
		t.Fatalf("expected verified report, got %s (%v)", buf.String(), err)
	}

	// Missing arg returns exit 2.
	buf.Reset()
	if code := runVerifyReplayCLI(nil, &buf); code != 2 {
		t.Fatalf("expected exit 2 when verify-replay missing path, got %d", code)
	}
}
