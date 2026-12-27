package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDiscoverAndApplyAllOperators(t *testing.T) {
	t.Parallel()

	src := []byte(`package sample

const FixedConst = 1 + 2

func Check(a, b int, ok bool) (int, bool) {
	s := "hello" + "world"
	_ = s
	if a < b && a != 0 {
		return a + b, !ok
	}
	if a >= b || a == 0 {
		return a * b, ok
	}
	return a - b, a / 2 > 0
}
`)

	sites, err := DiscoverMutations("sample.go", "./sample", src, nil)
	if err != nil {
		t.Fatalf("DiscoverMutations: %v", err)
	}
	if len(sites) == 0 {
		t.Fatal("expected mutation sites, got 0")
	}

	seenOps := make(map[OperatorKind]int)
	for _, site := range sites {
		seenOps[site.Operator]++
		mutated, err := ApplyMutation("sample.go", src, site)
		if err != nil {
			t.Fatalf("ApplyMutation(%+v): %v", site, err)
		}
		if bytes.Equal(mutated, src) {
			t.Fatalf("ApplyMutation(%+v) produced unchanged output", site)
		}
		// Ensure every mutated file remains syntactically valid Go.
		if _, err := DiscoverMutations("sample.go", "./sample", mutated, nil); err != nil {
			t.Fatalf("mutated source failed parse for %+v: %v\n%s", site, err, string(mutated))
		}
	}
	for _, want := range []OperatorKind{OpRelational, OpEquality, OpLogical, OpArithmetic, OpNegation} {
		if seenOps[want] == 0 {
			t.Errorf("missing operator class %q in discovered sites (%+v)", want, seenOps)
		}
	}

	// Verify line-range filtering limits discovered sites accurately.
	filtered, err := DiscoverMutations("sample.go", "./sample", src, []LineRange{{Start: 8, End: 9}})
	if err != nil {
		t.Fatalf("DiscoverMutations filtered: %v", err)
	}
	if len(filtered) == 0 {
		t.Fatal("expected sites on lines 8..9")
	}
	for _, s := range filtered {
		if s.Line < 8 || s.Line > 9 {
			t.Fatalf("filtered site out of range: %+v", s)
		}
	}

	// Verify SampleSites bounds count deterministically.
	sampled := SampleSites(sites, 3)
	if len(sampled) != 3 {
		t.Fatalf("SampleSites(..., 3) len = %d, want 3", len(sampled))
	}
	if len(SampleSites(sites, 0)) != len(sites) {
		t.Fatal("SampleSites(..., 0) should return all sites")
	}
	if _, err := ApplyMutation("sample.go", src, MutationSite{NodeIndex: 9999}); err == nil {
		t.Fatal("expected error for out-of-range NodeIndex")
	}
}

func TestParseUnifiedDiff(t *testing.T) {
	t.Parallel()

	diff := `diff --git a/internal/kernel/math.go b/internal/kernel/math.go
--- a/internal/kernel/math.go
+++ b/internal/kernel/math.go
@@ -5,0 +6,3 @@ func Clamp(v, lo, hi float64) float64 {
+line6
+line7
+line8
@@ -12,2 +15,0 @@ func ClampInt(v, lo, hi int) int {
@@ -20 +22 @@ func ClampInt(v, lo, hi int) int {
+line22
diff --git a/internal/kernel/math_test.go b/internal/kernel/math_test.go
--- a/internal/kernel/math_test.go
+++ b/internal/kernel/math_test.go
@@ -1 +1,2 @@
+ignored test file
diff --git a/README.md b/README.md
--- a/README.md
+++ b/README.md
@@ -1 +1 @@
+ignored markdown
diff --git a/deleted.go b/deleted.go
--- a/deleted.go
+++ /dev/null
@@ -1,5 +0,0 @@
`
	parsed := ParseUnifiedDiff(diff)
	if len(parsed) != 1 {
		t.Fatalf("expected 1 non-test .go file, got %+v", parsed)
	}
	ranges := parsed["internal/kernel/math.go"]
	if len(ranges) != 2 {
		t.Fatalf("expected 2 non-empty line ranges, got %+v", ranges)
	}
	if ranges[0] != (LineRange{Start: 6, End: 8}) || ranges[1] != (LineRange{Start: 22, End: 22}) {
		t.Fatalf("unexpected ranges: %+v", ranges)
	}
}

func TestEndToEndIsolatedRunAndCLI(t *testing.T) {
	t.Parallel()

	tmpMod := t.TempDir()
	goMod := "module example.com/mutdemo\n\ngo 1.24\n"
	if err := os.WriteFile(filepath.Join(tmpMod, "go.mod"), []byte(goMod), 0o600); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	pkgDir := filepath.Join(tmpMod, "calc")
	if err := os.MkdirAll(pkgDir, 0o750); err != nil {
		t.Fatalf("mkdir calc: %v", err)
	}
	src := `package calc

func IsPositive(x int) bool {
	return x > 0
}

func NegateFlag(b bool) bool {
	return !b
}

func DeadHelper(x int) int {
	return x + 1
}
`
	testSrc := `package calc

import "testing"

func TestCalc(t *testing.T) {
	if IsPositive(0) {
		t.Fatal("0 must not be positive")
	}
	if !IsPositive(1) {
		t.Fatal("1 must be positive")
	}
	if NegateFlag(true) {
		t.Fatal("NegateFlag(true) must be false")
	}
}
`
	calcPath := filepath.Join(pkgDir, "calc.go")
	if err := os.WriteFile(calcPath, []byte(src), 0o600); err != nil {
		t.Fatalf("write calc.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "calc_test.go"), []byte(testSrc), 0o600); err != nil {
		t.Fatalf("write calc_test.go: %v", err)
	}

	// Run CLI with --pkg and verify Markdown + JSON report generation AND workspace immutability.
	mdOut := filepath.Join(tmpMod, "out", "report.md")
	jsonOut := filepath.Join(tmpMod, "out", "report.json")
	var stdout, stderr bytes.Buffer
	code := runCLI(context.Background(), []string{
		"--repo-root", tmpMod,
		"--pkg", "./calc",
		"--workers", "2",
		"--timeout", "15s",
		"--report-md", mdOut,
		"--report-json", jsonOut,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runCLI exited %d: stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}

	// Verify real workspace file was NEVER mutated.
	afterSrc, err := os.ReadFile(calcPath)
	if err != nil {
		t.Fatalf("read calc.go after run: %v", err)
	}
	if string(afterSrc) != src {
		t.Fatal("workspace calc.go was modified during mutation run!")
	}

	rawJSON, err := os.ReadFile(jsonOut)
	if err != nil {
		t.Fatalf("read json report: %v", err)
	}
	var rep RunReport
	if err := json.Unmarshal(rawJSON, &rep); err != nil {
		t.Fatalf("unmarshal json report: %v", err)
	}
	if rep.Total != 3 || rep.Killed != 2 || rep.Survived != 1 {
		t.Fatalf("unexpected report counts: total=%d killed=%d survived=%d (rep=%+v)", rep.Total, rep.Killed, rep.Survived, rep)
	}

	rawMD, err := os.ReadFile(mdOut)
	if err != nil {
		t.Fatalf("read md report: %v", err)
	}
	if !strings.Contains(string(rawMD), "Surviving Mutants") || !strings.Contains(string(rawMD), "calc/calc.go") {
		t.Fatalf("markdown report missing survivor section:\n%s", string(rawMD))
	}

	// Exercise --diff against a git repo in tmpMod.
	gitInit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = tmpMod
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v (%s)", args, err, string(out))
		}
	}
	gitInit("init")
	gitInit("config", "user.email", "test@example.com")
	gitInit("config", "user.name", "Test")
	gitInit("add", "go.mod", "calc/calc.go", "calc/calc_test.go")
	gitInit("commit", "--no-gpg-sign", "-m", "init")

	updatedSrc := strings.Replace(src, "return x + 1", "return x + 2", 1)
	if err := os.WriteFile(calcPath, []byte(updatedSrc), 0o600); err != nil {
		t.Fatalf("update calc.go: %v", err)
	}
	// In --diff mode, --fail-on-survived defaults to true: surviving DeadHelper mutant MUST fail non-zero.
	stdout.Reset()
	stderr.Reset()
	code = runCLI(context.Background(), []string{
		"--repo-root", tmpMod,
		"--diff", "HEAD",
		"--workers", "1",
	}, &stdout, &stderr)
	if code == 0 {
		t.Fatalf("expected --diff with surviving mutant to fail non-zero under zero-surviving-mutants policy (stdout=%s)", stdout.String())
	}
	if !strings.Contains(stdout.String(), "total=1") || !strings.Contains(stderr.String(), "surviving mutant") {
		t.Fatalf("expected 1 diff-scoped survivor failure, got stdout=%q stderr=%q", stdout.String(), stderr.String())
	}

	// Explicit --fail-on-survived=false overrides the diff gate for diagnostic runs.
	stdout.Reset()
	stderr.Reset()
	code = runCLI(context.Background(), []string{
		"--repo-root", tmpMod,
		"--diff", "HEAD",
		"--fail-on-survived=false",
		"--workers", "1",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("runCLI --diff --fail-on-survived=false exited %d: stderr=%s", code, stderr.String())
	}

	// Explicit --fail-on-survived in --pkg mode also fails non-zero when any mutant survives.
	stdout.Reset()
	stderr.Reset()
	code = runCLI(context.Background(), []string{
		"--repo-root", tmpMod,
		"--pkg", "./calc",
		"--fail-on-survived",
		"--workers", "2",
	}, &stdout, &stderr)
	if code == 0 {
		t.Fatalf("expected --pkg --fail-on-survived with surviving mutant to exit non-zero")
	}

	// Adding a test that kills DeadHelper makes --diff (default --fail-on-survived=true) pass cleanly.
	fullTestSrc := testSrc + "\nfunc TestDeadHelper(t *testing.T) { if DeadHelper(3) != 5 { t.Fatal(\"want 5\") } }\n"
	if err := os.WriteFile(filepath.Join(pkgDir, "calc_test.go"), []byte(fullTestSrc), 0o600); err != nil {
		t.Fatalf("update calc_test.go: %v", err)
	}
	stdout.Reset()
	stderr.Reset()
	code = runCLI(context.Background(), []string{
		"--repo-root", tmpMod,
		"--diff", "HEAD",
		"--workers", "1",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected --diff to pass once survivor is killed, exited %d: stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "survived=0") {
		t.Fatalf("expected survived=0 in stdout, got %q", stdout.String())
	}
}

func TestClassifyOutcomeAndCLIErrorPaths(t *testing.T) {
	t.Parallel()

	if st, _ := classifyTestOutcome(context.DeadlineExceeded, context.DeadlineExceeded, ""); st != StatusTimeout {
		t.Fatalf("want StatusTimeout, got %s", st)
	}
	if st, _ := classifyTestOutcome(nil, nil, "PASS"); st != StatusSurvived {
		t.Fatalf("want StatusSurvived, got %s", st)
	}
	if st, _ := classifyTestOutcome(nil, os.ErrInvalid, "FAIL pkg [build failed]\nfoo.go:1: err"); st != StatusCompileError {
		t.Fatalf("want StatusCompileError, got %s", st)
	}
	if st, _ := classifyTestOutcome(nil, os.ErrInvalid, "--- FAIL: TestX"); st != StatusKilled {
		t.Fatalf("want StatusKilled, got %s", st)
	}
	if ComputeMutationScore(0, 0, 0) != 100.0 {
		t.Fatal("empty mutation score should be 100.0")
	}
	if len(CoreBaselinePackages()) == 0 {
		t.Fatal("CoreBaselinePackages must not be empty")
	}

	var out, errBuf bytes.Buffer
	if code := runCLI(context.Background(), nil, &out, &errBuf); code != 2 {
		t.Fatalf("missing mode flag should exit 2, got %d", code)
	}
	if code := runCLI(context.Background(), []string{"--unknown-flag"}, &out, &errBuf); code != 2 {
		t.Fatalf("unknown flag should exit 2, got %d", code)
	}
	if _, err := DiffChangedLines(context.Background(), t.TempDir(), ""); err == nil {
		t.Fatal("empty diff ref should fail")
	}
	if _, err := Run(context.Background(), RunnerConfig{RepoRoot: t.TempDir(), Packages: []string{"./does-not-exist"}, Timeout: time.Second}); err == nil {
		t.Fatal("nonexistent package should fail")
	}
}
