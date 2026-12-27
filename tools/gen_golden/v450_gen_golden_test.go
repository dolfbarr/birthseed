package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV450GenGoldenErrorGuardHelpersAndErrorPaths(t *testing.T) {
	t.Parallel()

	// 1. errGuard sticky-error semantics: preserves first error, wraps label, short-circuits subsequent calls.
	var g errGuard
	if !g.check(nil, "ok") {
		t.Fatal("check(nil) should return true")
	}
	baseErr := errors.New("boom")
	if g.check(baseErr, "step1") {
		t.Fatal("check(err) should return false")
	}
	if !strings.Contains(g.err.Error(), "step1: boom") {
		t.Fatalf("unexpected wrapped error: %v", g.err)
	}
	// Subsequent check/apply/step/encode must short-circuit without panicking or overwriting first error.
	if g.check(errors.New("second"), "step2") {
		t.Fatal("subsequent check must return false")
	}
	g.apply(nil, sim.CmdBuyItem, nil, "ignored")
	g.step(nil, 1, "ignored")
	if _, err := g.encode(nil); !errors.Is(err, baseErr) {
		t.Fatalf("encode after sticky error = %v, want %v", err, baseErr)
	}
	var gNoLabel errGuard
	gNoLabel.check(baseErr, "")
	if !errors.Is(gNoLabel.err, baseErr) || gNoLabel.err.Error() != "boom" {
		t.Fatalf("unlabeled error = %v, want raw boom", gNoLabel.err)
	}

	// 2. stepResolve edge guards: no-choice interrupt, guard > 16 interrupts, invalid resolve command.
	eng, err := sim.NewModernEngine(45090, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	eng.State.PendingInterrupts = []kernel.PendingInterrupt{{ID: "empty-intr", Choices: nil}}
	if err := stepResolve(eng, 1); err == nil || !strings.Contains(err.Error(), "has no choices") {
		t.Fatalf("expected no-choices error, got %v", err)
	}
	// >16 queued interrupts triggers guard overflow error.
	eng.State.PendingInterrupts = make([]kernel.PendingInterrupt, 17)
	for i := range eng.State.PendingInterrupts {
		eng.State.PendingInterrupts[i] = kernel.PendingInterrupt{
			ID:      "g-" + string(rune('a'+i)),
			Choices: []kernel.InterruptChoice{{ID: "ok"}},
		}
	}
	if err := stepResolve(eng, 1); err == nil || !strings.Contains(err.Error(), "exceeded interrupt resolution guard") {
		t.Fatalf("expected guard overflow error for 17 queued interrupts, got %v", err)
	}

	// 3. mustApply marshal error on unmarshalable payload (chan).
	if err := mustApply(eng, sim.CmdBuyItem, make(chan int)); err == nil {
		t.Fatal("expected marshal error on chan payload")
	}

	// 4. verifyAndBaselineSnapshot errors: corrupt JSON and conservation violation.
	if _, err := verifyAndBaselineSnapshot([]byte("{not-snapshot")); err == nil {
		t.Fatal("expected snapshot load error on corrupt JSON")
	}
	eng2, err := sim.NewPlayableModernEngine(45091, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	rawValid, err := eng2.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	// Break conservation in the encoded snapshot and recompute envelope checksum so LoadSnapshot succeeds and VerifyConservation fails.
	var env kernel.SnapshotEnvelope
	if err := json.Unmarshal(rawValid, &env); err != nil {
		t.Fatalf("unmarshal env: %v", err)
	}
	var decWS kernel.WorldState
	if err := json.Unmarshal(env.StatePayload, &decWS); err != nil {
		t.Fatalf("unmarshal ws: %v", err)
	}
	if decWS.Ledger.Accounts[decWS.ActiveActorID] == nil {
		decWS.Ledger.Accounts[decWS.ActiveActorID] = map[kernel.ResourceID]kernel.Amount{}
	}
	decWS.Ledger.Accounts[decWS.ActiveActorID]["usd"] += 999999
	env.StatePayload, _ = json.Marshal(&decWS)
	env.Checksum = computeEnvelopeChecksum(env)
	brokenSnap, _ := json.Marshal(env)
	if _, err := verifyAndBaselineSnapshot(brokenSnap); err == nil || !strings.Contains(err.Error(), "conservation failed") {
		t.Fatalf("expected conservation failed error, got %v", err)
	}

	// 1b. newPlayable short-circuits on sticky error and surfaces engine init errors.
	if eng := g.newPlayable(1, sim.DefaultLaunchOptions(), "ignored"); eng != nil {
		t.Fatal("newPlayable after sticky error must return nil")
	}
	var gBadOpt errGuard
	if eng := gBadOpt.newPlayable(1, sim.LaunchOptions{ScenarioID: "does_not_exist_v450"}, "bad scenario"); eng != nil || gBadOpt.err == nil {
		t.Fatalf("expected newPlayable error on unknown scenario, eng=%v err=%v", eng, gBadOpt.err)
	}

	// 5. sha256File error on missing file + run() error on unwritable / read-only outDir.
	tmp := t.TempDir()
	root, err := os.OpenRoot(tmp)
	if err != nil {
		t.Fatalf("OpenRoot: %v", err)
	}
	defer func() { _ = root.Close() }()
	if _, _, err := sha256File(root, "does-not-exist.bin"); err == nil {
		t.Fatal("expected sha256File error on missing file")
	}
	blocker := filepath.Join(tmp, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	var out bytes.Buffer
	if err := run([]string{"-out", filepath.Join(blocker, "sub")}, &out); err == nil {
		t.Fatal("expected run() mkdir error when parent is a file")
	}
	roDir := filepath.Join(tmp, "ro-out")
	if err := os.MkdirAll(roDir, 0o500); err != nil {
		t.Fatalf("mkdir ro-out: %v", err)
	}
	defer func() { _ = os.Chmod(roDir, 0o750) }()
	if err := run([]string{"-out", roDir}, &out); err == nil {
		t.Fatal("expected run() write error on read-only output dir")
	}
	noPermDir := filepath.Join(tmp, "noperm-out")
	if err := os.MkdirAll(noPermDir, 0o000); err != nil {
		t.Fatalf("mkdir noperm-out: %v", err)
	}
	defer func() { _ = os.Chmod(noPermDir, 0o750) }()
	if err := run([]string{"-out", noPermDir}, &out); err == nil {
		t.Fatal("expected run() open root error on 0000 output dir")
	}
}
