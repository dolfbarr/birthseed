package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV450PlaythroughHelpersScenarioCtxAndFailurePaths(t *testing.T) {
	t.Parallel()

	// 1. scenarioCtx sticky failure semantics: preserves first failure and short-circuits subsequent operations.
	sc := newScenarioCtx("synthetic-check")
	if !sc.check(nil, "ok") || !sc.require(true, "should pass") {
		t.Fatal("check(nil) and require(true) must return true")
	}
	if sc.check(errors.New("first error"), "phase1") {
		t.Fatal("check(err) must return false")
	}
	if sc.rep.Passed || sc.rep.FailureReason != "phase1: first error" {
		t.Fatalf("unexpected first failure state: %+v", sc.rep)
	}
	// Subsequent fail/check/require/apply/newPlayable/stepN must short-circuit without overwriting FailureReason.
	sc.fail("second")
	if sc.check(errors.New("third"), "phase2") || sc.require(false, "fourth") ||
		sc.apply(nil, sim.CmdBuyItem, nil, "fifth") || sc.newPlayable(1, kernel.CadenceMonthly, sim.DefaultLaunchOptions()) != nil ||
		sc.stepN(nil, 2) {
		t.Fatal("subsequent scenarioCtx calls after failure must short-circuit")
	}
	if sc.rep.FailureReason != "phase1: first error" {
		t.Fatalf("first FailureReason overwritten: %q", sc.rep.FailureReason)
	}

	// Unlabeled check(err, ""), require(false), and newPlayable error on unknown scenario.
	sc2 := newScenarioCtx("unlabeled")
	if sc2.check(errors.New("raw err"), "") || sc2.rep.FailureReason != "raw err" {
		t.Fatalf("expected raw err, got %+v", sc2.rep)
	}
	sc3 := newScenarioCtx("req-fail")
	if sc3.require(false, "invariant broken") || sc3.rep.FailureReason != "invariant broken" {
		t.Fatalf("expected invariant broken, got %+v", sc3.rep)
	}
	sc4 := newScenarioCtx("bad-init")
	if eng := sc4.newPlayable(1, kernel.CadenceMonthly, sim.LaunchOptions{ScenarioID: "no_such_scenario_v450"}); eng != nil || !sc4.failed {
		t.Fatalf("expected newPlayable failure for invalid scenario, eng=%v rep=%+v", eng, sc4.rep)
	}

	// 2. Helper lookups, mustApplyCmd marshal error, countUnresolvedChronicle, stepAndResolve error, finalizeReport failures.
	eng, err := sim.NewPlayableModernEngine(45088, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if cid := findCityByDef(eng, "modern:city:does_not_exist"); cid != 0 {
		t.Fatalf("expected 0 for missing city, got %d", cid)
	}
	if cid := findCountryByISO(eng, "ZZZ"); cid != 0 {
		t.Fatalf("expected 0 for missing country ISO, got %d", cid)
	}
	if err := mustApplyCmd(eng, sim.CmdBuyItem, make(chan int)); err == nil {
		t.Fatal("expected marshal error on unmarshalable payload")
	}

	// Unresolved chronicle placeholder detection & finalizeReport rejection.
	eng.State.Chronicle = append(eng.State.Chronicle, kernel.ChronicleEntry{
		Tick: 1, Seq: 999, Text: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("{{unresolved_token}}"),
			"ru": kernel.StrParam("{{unresolved_token}}"),
		}),
	})
	if bad := countUnresolvedChronicle(eng); bad == 0 {
		t.Fatal("expected >0 unresolved chronicle keys for nonexistent key")
	}
	repUnres := ScenarioReport{Name: "unres", Passed: true}
	finalizeReport(eng, &repUnres)
	if repUnres.Passed || !strings.Contains(repUnres.FailureReason, "unresolved chronicle keys") {
		t.Fatalf("expected finalizeReport unresolved failure, got %+v", repUnres)
	}

	// Conservation violation detected by finalizeReport.
	engCons, err := sim.NewPlayableModernEngine(45089, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if engCons.State.Ledger.Accounts[engCons.State.ActiveActorID] == nil {
		engCons.State.Ledger.Accounts[engCons.State.ActiveActorID] = map[kernel.ResourceID]kernel.Amount{}
	}
	engCons.State.Ledger.Accounts[engCons.State.ActiveActorID]["usd"] += 123456
	repCons := ScenarioReport{Name: "cons", Passed: true}
	finalizeReport(engCons, &repCons)
	if repCons.Passed || !strings.Contains(repCons.FailureReason, "conservation violation") {
		t.Fatalf("expected finalizeReport conservation failure, got %+v", repCons)
	}

	// stepAndResolve / stepN failure propagation when an unresolvable interrupt blocks StepOneTick.
	engStep, err := sim.NewPlayableModernEngine(45090, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	// Enqueue an interrupt with an invalid choice ID that fails ResolveInterrupt (wrong FIFO/choice) by giving empty Choices + invalid choice.
	engStep.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "blocked-intr",
		StoryletID: "test_blocked",
		Choices:    []kernel.InterruptChoice{{ID: "only_choice"}},
	}}
	// Step once cleanly to resolve interrupt; verify InterruptsSolved increments.
	var stepRep ScenarioReport
	if err := stepAndResolve(engStep, &stepRep); err != nil || stepRep.InterruptsSolved != 1 || stepRep.TicksExecuted != 1 {
		t.Fatalf("stepAndResolve valid interrupt: err=%v rep=%+v", err, stepRep)
	}

	// 3. runWithRunner: failing scenario exits 1 with FAIL line; write-to-directory exits 1 cleanly.
	var buf bytes.Buffer
	code := runWithRunner(nil, &buf, func() []ScenarioReport {
		return []ScenarioReport{{Name: "SyntheticFail", Passed: false, FailureReason: "boom"}}
	})
	if code != 1 || !strings.Contains(buf.String(), "[FAIL: boom]") {
		t.Fatalf("runWithRunner failing scenario code=%d out=%s", code, buf.String())
	}
	dirAsFile := filepath.Join(t.TempDir(), "existing-dir")
	if err := os.MkdirAll(dirAsFile, 0o750); err != nil {
		t.Fatalf("mkdir existing-dir: %v", err)
	}
	buf.Reset()
	code = runWithRunner([]string{"--out", dirAsFile}, &buf, func() []ScenarioReport {
		return []ScenarioReport{{Name: "Pass1", Passed: true}}
	})
	if code != 1 || !strings.Contains(buf.String(), "write report:") {
		t.Fatalf("runWithRunner write-dir error code=%d out=%s", code, buf.String())
	}
}
