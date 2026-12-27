package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV322_CLI_PackInitFlagsAfterPositionalAndPathSanitize(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "my-mod")
	var out bytes.Buffer
	code := run([]string{"pack", "init", "my-mod", "--kind", "mod", "--dir", dst}, &out, nil)
	if code != 0 {
		t.Fatalf("pack init with flags after positional exited %d, want 0:\n%s", code, out.String())
	}
	if !strings.Contains(out.String(), "pack init OK:") {
		t.Fatalf("expected pack init OK output, got:\n%s", out.String())
	}
	if _, err := os.Stat(filepath.Join(dst, "pack.yaml")); err != nil {
		t.Fatalf("expected pack.yaml created at %s: %v", dst, err)
	}

	// Path traversal in --dir must fail with exit code 2.
	out.Reset()
	code = run([]string{"pack", "init", "bad-mod", "--dir", "../escape-mod"}, &out, nil)
	if code != 2 {
		t.Fatalf("pack init path traversal exited %d, want 2:\n%s", code, out.String())
	}
}

func TestV322_CLI_ExportAndVerifyReplayFlagsPathSanitizeAndShortHash(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	archive, err := sim.OpenTimelineArchive(ctx, dataDir)
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	opts := sim.DefaultLaunchOptions()
	opts.Ironman = true
	eng, err := sim.NewPlayableEngineFromPackConfig(sim.PackLoadConfig{}, 32299, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableEngineFromPackConfig: %v", err)
	}
	if err := sim.PersistInitialTimeline(ctx, archive, eng, "tl-cli-1", "CLI Replay", 0, opts); err != nil {
		t.Fatalf("PersistInitialTimeline: %v", err)
	}
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}
	if err := archive.RecordTurn(ctx, "tl-cli-1", sim.TurnBatch{
		HeadTick:     eng.State.Clock.Tick,
		HeadSeq:      1,
		HeadChronSeq: eng.State.ChronSeqCounter,
	}); err != nil {
		t.Fatalf("RecordTurn: %v", err)
	}
	_ = archive.Close()

	// 1. export-replay with traversal --out or --data-dir rejected with exit 2.
	var out bytes.Buffer
	if code := run([]string{"export-replay", "--data-dir", dataDir, "--out", "../escape.json"}, &out, nil); code != 2 {
		t.Fatalf("export-replay traversal --out exited %d, want 2:\n%s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"export-replay", "--data-dir", "../escape-dir", "--out", filepath.Join(t.TempDir(), "r.json")}, &out, nil); code != 2 {
		t.Fatalf("export-replay traversal --data-dir exited %d, want 2:\n%s", code, out.String())
	}

	// 2. export-replay valid run.
	replayPath := filepath.Join(t.TempDir(), "replay.json")
	out.Reset()
	if code := run([]string{"export-replay", "--data-dir", dataDir, "--out", replayPath}, &out, nil); code != 0 {
		t.Fatalf("export-replay exited %d, want 0:\n%s", code, out.String())
	}

	// 3. verify-replay with --json AFTER positional <replay.json> (reorderFlagsFirst).
	out.Reset()
	if code := run([]string{"verify-replay", replayPath, "--json"}, &out, nil); code != 0 {
		t.Fatalf("verify-replay <file> --json exited %d, want 0:\n%s", code, out.String())
	}
	var parsed map[string]any
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("expected valid JSON from verify-replay <file> --json, got err=%v output:\n%s", err, out.String())
	}
	if v, _ := parsed["verified"].(bool); !v {
		t.Fatalf("expected verified=true, got %+v", parsed)
	}

	// 4. verify-replay path traversal rejected with exit 2.
	out.Reset()
	if code := run([]string{"verify-replay", "../escape.json"}, &out, nil); code != 2 {
		t.Fatalf("verify-replay traversal exited %d, want 2:\n%s", code, out.String())
	}

	// 5. Short StateSHA256 in replay file must never panic on verify-replay.
	bundle, err := sim.ReadReplayFile(replayPath)
	if err != nil {
		t.Fatalf("ReadReplayFile: %v", err)
	}
	bundle.ExpectedDigest.StateSHA256 = "abc"
	shortReplay := filepath.Join(t.TempDir(), "short-hash.json")
	if err := sim.WriteReplayFile(shortReplay, bundle); err != nil {
		t.Fatalf("WriteReplayFile: %v", err)
	}
	out.Reset()
	code := run([]string{"verify-replay", shortReplay}, &out, nil)
	if code != 1 {
		t.Fatalf("verify-replay with mismatched short hash exited %d, want 1:\n%s", code, out.String())
	}
}

func TestV322_CLI_ExplicitLangAndNegativeNumericFlagsExit2(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"invalid_lang_fr", []string{"--no-config", "--lang", "fr", "--headless-sim", "1"}},
		{"invalid_lang_empty", []string{"--no-config", "--lang", "", "--headless-sim", "1"}},
		{"negative_headless_sim", []string{"--no-config", "--headless-sim", "-1"}},
		{"negative_sim_batch", []string{"--no-config", "--sim-batch", "-2"}},
		{"negative_ticks", []string{"--no-config", "--sim-batch", "1", "--ticks", "-10"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			code := run(tc.args, &out, nil)
			if code != 2 {
				t.Fatalf("run(%v) = %d, want 2; output:\n%s", tc.args, code, out.String())
			}
			if !strings.Contains(out.String(), "error:") {
				t.Fatalf("expected error message for %v, got:\n%s", tc.args, out.String())
			}
		})
	}
}
