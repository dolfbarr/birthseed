package main

import (
	"bytes"
	"context"
	"fmt"
	"go/ast"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestV450MuttestEdgeCasesReportsAndErrorPaths(t *testing.T) {
	t.Parallel()

	// 1. RenderMarkdown truncates survivors beyond 40 and emits footer count.
	survivors := make([]MutantResult, 45)
	for i := range survivors {
		survivors[i] = MutantResult{
			Site: MutationSite{
				File:        fmt.Sprintf("pkg/f%d.go", i),
				Package:     "./pkg",
				Line:        i + 1,
				Operator:    OpRelational,
				Description: "< -> <=",
			},
			Status: StatusSurvived,
		}
	}
	results := append(survivors,
		MutantResult{Site: MutationSite{File: "pkg/a.go", Package: "./pkg"}, Status: StatusTimeout},
		MutantResult{Site: MutationSite{File: "pkg/b.go", Package: "./pkg"}, Status: StatusCompileError},
		MutantResult{Site: MutationSite{File: "pkg/c.go", Package: "./pkg"}, Status: StatusKilled},
	)
	rep := AggregateReport(RunnerConfig{ModeLabel: "pkg", Workers: 2, MaxPerFile: 5}, results)
	if rep.Timeout != 1 || rep.CompileError != 1 || rep.Killed != 1 || rep.Survived != 45 || rep.Total != 48 {
		t.Fatalf("unexpected aggregate counts: %+v", rep)
	}
	md := RenderMarkdown(rep)
	if !strings.Contains(md, "_Showing 40 of 45 surviving mutants._") {
		t.Fatalf("expected survivor truncation footer in markdown:\n%s", md)
	}

	// 2. WriteReports error paths (unwritable dir/file for both md and json).
	tmp := t.TempDir()
	blocker := filepath.Join(tmp, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	dirPath := filepath.Join(tmp, "dir-as-file")
	if err := os.MkdirAll(dirPath, 0o750); err != nil {
		t.Fatalf("mkdir dir-as-file: %v", err)
	}
	if err := WriteReports(rep, filepath.Join(blocker, "sub", "r.md"), ""); err == nil {
		t.Fatal("expected WriteReports mkdir error for mdPath")
	}
	if err := WriteReports(rep, dirPath, ""); err == nil {
		t.Fatal("expected WriteReports write error when mdPath is a directory")
	}
	if err := WriteReports(rep, "", filepath.Join(blocker, "sub", "r.json")); err == nil {
		t.Fatal("expected WriteReports mkdir error for jsonPath")
	}
	if err := WriteReports(rep, "", dirPath); err == nil {
		t.Fatal("expected WriteReports write error when jsonPath is a directory")
	}

	// 3. firstErrorLine edge cases (empty, # comment only, >180 char truncation).
	if got := firstErrorLine("\n  \n# pkg/comment\n"); got != "" {
		t.Fatalf("firstErrorLine(comments/empty) = %q, want empty", got)
	}
	longErr := strings.Repeat("e", 220)
	if got := firstErrorLine("# header\n" + longErr + "\nnext"); len(got) != 180 {
		t.Fatalf("firstErrorLine(long) len = %d, want 180", len(got))
	}

	// 4. ReadSourceFile error on missing path.
	if _, err := ReadSourceFile(filepath.Join(tmp, "does-not-exist.go")); err == nil {
		t.Fatal("expected ReadSourceFile error on missing file")
	}

	// 5. DiffChangedLines error on non-git directory.
	if _, err := DiffChangedLines(context.Background(), tmp, "HEAD"); err == nil {
		t.Fatal("expected DiffChangedLines error on non-git repo")
	}

	// 6. ParseUnifiedDiff edge cases: malformed hunks, overflowing hunk ints, unsorted hunks, same-start tie-breaker.
	weirdDiff := `diff --git a/pkg/foo.go b/pkg/foo.go
+++ b/pkg/foo.go
@@ malformed header
@@ -1 +999999999999999999999999999 @@ overflow start
@@ -1 +5,999999999999999999999999999 @@ overflow count
@@ -1 +30,2 @@ func c()
@@ -1 +10,5 @@ func b()
@@ -1 +10,2 @@ func a()
`
	parsed := ParseUnifiedDiff(weirdDiff)
	gotRanges := parsed["pkg/foo.go"]
	if len(gotRanges) != 3 {
		t.Fatalf("expected 3 ranges, got %+v", gotRanges)
	}
	if gotRanges[0] != (LineRange{Start: 10, End: 11}) ||
		gotRanges[1] != (LineRange{Start: 10, End: 14}) ||
		gotRanges[2] != (LineRange{Start: 30, End: 31}) {
		t.Fatalf("unexpected sorted ranges: %+v", gotRanges)
	}

	// 7. DiscoverMutations / ApplyMutation parse errors and skipped operators (%, -, &, string +).
	if _, err := DiscoverMutations("bad.go", "./bad", []byte("package bad\nfunc ("), nil); err == nil {
		t.Fatal("expected parse error from DiscoverMutations")
	}
	if _, err := ApplyMutation("bad.go", []byte("package bad\nfunc ("), MutationSite{}); err == nil {
		t.Fatal("expected parse error from ApplyMutation")
	}
	unarySrc := []byte(`package sample

func Demo(x int, flags []bool) (int, []bool) {
	y := x % 3
	z := -y
	s := "a" + "b"
	_ = s
	out := []bool{!flags[0]}
	return z, out
}
`)
	uSites, err := DiscoverMutations("sample.go", "./sample", unarySrc, nil)
	if err != nil {
		t.Fatalf("DiscoverMutations(unarySrc): %v", err)
	}
	if len(uSites) != 1 || !uSites[0].isUnaryNot {
		t.Fatalf("expected 1 unary negation site, got %+v", uSites)
	}
	mutUnary, err := ApplyMutation("sample.go", unarySrc, uSites[0])
	if err != nil {
		t.Fatalf("ApplyMutation(slice unary): %v", err)
	}
	if !strings.Contains(string(mutUnary), "(flags[0])") {
		t.Fatalf("expected parenthesized expression after removing !, got:\n%s", string(mutUnary))
	}

	// 8. pkgUsesRapid on missing dir and on a package importing rapid.
	if pkgUsesRapid(tmp, "./missing-pkg") {
		t.Fatal("pkgUsesRapid(missing) must return false")
	}
	rapidPkg := filepath.Join(tmp, "rpkg")
	if err := os.MkdirAll(rapidPkg, 0o750); err != nil {
		t.Fatalf("mkdir rpkg: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(rapidPkg, "subdir"), 0o750); err != nil {
		t.Fatalf("mkdir subdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(rapidPkg, "prop_test.go"), []byte("package rpkg\nimport \"pgregory.net/rapid\"\n"), 0o600); err != nil {
		t.Fatalf("write prop_test.go: %v", err)
	}
	if !pkgUsesRapid(tmp, "./rpkg") {
		t.Fatal("pkgUsesRapid must detect pgregory.net/rapid import")
	}
	if files, err := CollectPackageFiles(tmp, "./rpkg"); err != nil || len(files) != 0 {
		t.Fatalf("CollectPackageFiles(rpkg with subdir + test only) = %v, err=%v", files, err)
	}
}

func TestV450MuttestCLIRunAllDiffDeletedAndCancellation(t *testing.T) {
	t.Parallel()

	tmpMod := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpMod, "go.mod"), []byte("module example.com/mut450\n\ngo 1.24\n"), 0o600); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	// Root-level package file exercises pkgDir == "./." -> "." in DiscoverAllTargetSites diff mode.
	rootSrc := `package mut450

func Positive(x int) bool {
	return x > 0
}
`
	rootTest := `package mut450

import "testing"

func TestPositive(t *testing.T) {
	if !Positive(1) || Positive(0) {
		t.Fatal("bad")
	}
}
`
	if err := os.WriteFile(filepath.Join(tmpMod, "root.go"), []byte(rootSrc), 0o600); err != nil {
		t.Fatalf("write root.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmpMod, "root_test.go"), []byte(rootTest), 0o600); err != nil {
		t.Fatalf("write root_test.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmpMod, "to_delete.go"), []byte("package mut450\nfunc Del(x int) int { return x + 1 }\n"), 0o600); err != nil {
		t.Fatalf("write to_delete.go: %v", err)
	}

	gitCmd := func(args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = tmpMod
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, string(out))
		}
	}
	gitCmd("init")
	gitCmd("config", "user.email", "test@example.com")
	gitCmd("config", "user.name", "Test")
	gitCmd("add", ".")
	gitCmd("commit", "--no-gpg-sign", "-m", "init")

	// Modify root.go AND remove to_delete.go to cover root pkgDir "." and deleted-file skip.
	if err := os.WriteFile(filepath.Join(tmpMod, "root.go"), []byte(strings.Replace(rootSrc, "x > 0", "x >= 1", 1)), 0o600); err != nil {
		t.Fatalf("update root.go: %v", err)
	}
	if err := os.Remove(filepath.Join(tmpMod, "to_delete.go")); err != nil {
		t.Fatalf("remove to_delete.go: %v", err)
	}

	// Default config (GoBin="", Workers=0, Timeout=0) fills defaults cleanly in Run.
	rep, err := Run(context.Background(), RunnerConfig{
		RepoRoot:  tmpMod,
		DiffRef:   "HEAD",
		ModeLabel: "diff:HEAD",
	})
	if err != nil {
		t.Fatalf("Run(diff root): %v", err)
	}
	if rep.Total != 1 || rep.Killed != 1 {
		t.Fatalf("expected 1 killed mutant on root.go, got %+v", rep)
	}

	// Cancelled context marks mutants as StatusTimeout("cancelled").
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	repCancel, err := Run(cancelCtx, RunnerConfig{
		RepoRoot: tmpMod,
		Packages: []string{"."},
		Workers:  1,
		Timeout:  time.Second,
	})
	if err != nil {
		t.Fatalf("Run(cancelled): %v", err)
	}
	if repCancel.Total != 1 || repCancel.Timeout != 1 {
		t.Fatalf("expected 1 timeout mutant under cancelled ctx, got %+v", repCancel)
	}

	// runCLI --all against empty temp repoRoot exercises allFlag branch and Run error return (exit 1).
	var stdout, stderr bytes.Buffer
	if code := runCLI(context.Background(), []string{"--repo-root", tmpMod, "--all"}, &stdout, &stderr); code != 1 {
		t.Fatalf("expected exit 1 for --all on empty repo, got %d (stderr=%s)", code, stderr.String())
	}

	// runCLI report write failure returns exit 1.
	blocker := filepath.Join(tmpMod, "report-blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := runCLI(context.Background(), []string{
		"--repo-root", tmpMod,
		"--pkg", ".",
		"--report-md", filepath.Join(blocker, "sub", "r.md"),
	}, &stdout, &stderr); code != 1 {
		t.Fatalf("expected exit 1 on unwritable report-md, got %d", code)
	}

	// DiscoverAllTargetSites error paths: non-git diff ref, syntax error in diff file, syntax error in pkg file.
	if _, err := DiscoverAllTargetSites(context.Background(), RunnerConfig{RepoRoot: t.TempDir(), DiffRef: "HEAD"}); err == nil {
		t.Fatal("expected DiscoverAllTargetSites error for non-git DiffRef")
	}
	badPkgDir := filepath.Join(tmpMod, "broken")
	if err := os.MkdirAll(badPkgDir, 0o750); err != nil {
		t.Fatalf("mkdir broken: %v", err)
	}
	if err := os.WriteFile(filepath.Join(badPkgDir, "broken.go"), []byte("package broken\nfunc ("), 0o600); err != nil {
		t.Fatalf("write broken.go: %v", err)
	}
	if _, err := DiscoverAllTargetSites(context.Background(), RunnerConfig{RepoRoot: tmpMod, Packages: []string{"./broken"}}); err == nil {
		t.Fatal("expected DiscoverAllTargetSites parse error for broken pkg")
	}
	if err := os.WriteFile(filepath.Join(tmpMod, "root.go"), []byte("package mut450\nfunc broken("), 0o600); err != nil {
		t.Fatalf("corrupt root.go: %v", err)
	}
	if _, err := DiscoverAllTargetSites(context.Background(), RunnerConfig{RepoRoot: tmpMod, DiffRef: "HEAD"}); err == nil {
		t.Fatal("expected DiscoverAllTargetSites parse error for broken diff file")
	}

	// evaluateMutant error paths: bad ApplyMutation site, unwritable tempRoot, and rapid flag injection.
	badRes := evaluateMutant(context.Background(), RunnerConfig{RepoRoot: tmpMod, GoBin: "go", Timeout: time.Second},
		t.TempDir(), 0, 0, MutationSite{File: "root.go", Package: ".", NodeIndex: 999}, []byte(rootSrc))
	if badRes.Status != StatusCompileError {
		t.Fatalf("expected StatusCompileError on invalid NodeIndex, got %+v", badRes)
	}
	mkFailRes := evaluateMutant(context.Background(), RunnerConfig{RepoRoot: tmpMod, GoBin: "go", Timeout: time.Second},
		blocker, 0, 0, MutationSite{File: "root.go", Package: ".", NodeIndex: 0, mutatedTok: 0}, []byte(rootSrc))
	if mkFailRes.Status != StatusCompileError {
		t.Fatalf("expected StatusCompileError when tempRoot is a regular file, got %+v", mkFailRes)
	}
	// Trigger pkgUsesRapid branch inside evaluateMutant using a fake go binary that echoes args.
	rapidMod := t.TempDir()
	if err := os.WriteFile(filepath.Join(rapidMod, "sample.go"), []byte("package s\nfunc F(x int) bool { return x > 0 }\n"), 0o600); err != nil {
		t.Fatalf("write sample.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(rapidMod, "sample_test.go"), []byte("package s\nimport \"pgregory.net/rapid\"\n"), 0o600); err != nil {
		t.Fatalf("write sample_test.go: %v", err)
	}
	rSites, err := DiscoverMutations("sample.go", ".", []byte("package s\nfunc F(x int) bool { return x > 0 }\n"), nil)
	if err != nil || len(rSites) == 0 {
		t.Fatalf("DiscoverMutations(rapid): %v (%d)", err, len(rSites))
	}
	rRes := evaluateMutant(context.Background(), RunnerConfig{RepoRoot: rapidMod, GoBin: "/bin/true", Timeout: time.Second},
		t.TempDir(), 0, 0, rSites[0], []byte("package s\nfunc F(x int) bool { return x > 0 }\n"))
	if rRes.Status != StatusSurvived {
		t.Fatalf("expected StatusSurvived with /bin/true runner, got %+v", rRes)
	}

	// replaceExprInAST edge guards: invalid Value, comment node skip, already-visited pointer.
	if replaceExprInAST(reflect.Value{}, nil, nil, map[uintptr]bool{}) {
		t.Fatal("replaceExprInAST(invalid) must return false")
	}
	cg := &ast.CommentGroup{}
	if replaceExprInAST(reflect.ValueOf(cg), nil, nil, map[uintptr]bool{}) {
		t.Fatal("replaceExprInAST(CommentGroup) must return false")
	}
	id := ast.NewIdent("x")
	visited := map[uintptr]bool{reflect.ValueOf(id).Pointer(): true}
	if replaceExprInAST(reflect.ValueOf(id), nil, nil, visited) {
		t.Fatal("replaceExprInAST(visited) must return false")
	}
}
