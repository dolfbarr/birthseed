package birthseed_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestVerifyWorkflowCoversAllGoPackages prevents red CI coverage-merge failures when new
// Go packages are added without registering them in .github/workflows/verify.yml shards.
func TestVerifyWorkflowCoversAllGoPackages(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(filepath.Join(".github", "workflows", "verify.yml"))
	if err != nil {
		t.Fatalf("read verify.yml: %v", err)
	}
	text := string(raw)

	// Extract every package pattern (".", "./foo", "./foo/...") passed to go test shards in verify.yml.
	patRe := regexp.MustCompile(`(?m)^\s+(\.(?:/[A-Za-z0-9_./-]+)?)\s*$`)
	var patterns []string
	for _, m := range patRe.FindAllStringSubmatch(text, -1) {
		p := strings.TrimSpace(m[1])
		if p == "." || strings.HasPrefix(p, "./") {
			patterns = append(patterns, p)
		}
	}
	if len(patterns) == 0 {
		t.Fatalf("found zero Go package patterns in .github/workflows/verify.yml")
	}

	// Discover every non-ignored directory containing *.go files.
	pkgDirs := make(map[string]bool)
	err = filepath.WalkDir(".", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == ".worktrees" || name == "testdata" || name == "examples" || name == "dist" || name == "site" || name == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), ".go") {
			dir := filepath.ToSlash(filepath.Dir(p))
			if dir == "." {
				pkgDirs["."] = true
			} else {
				pkgDirs["./"+dir] = true
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk repo: %v", err)
	}

	var missing []string
	for pkg := range pkgDirs {
		matched := false
		for _, pat := range patterns {
			if pat == pkg {
				matched = true
				break
			}
			if prefix, ok := strings.CutSuffix(pat, "/..."); ok {
				if pkg == prefix || strings.HasPrefix(pkg, prefix+"/") {
					matched = true
					break
				}
			}
		}
		if !matched {
			missing = append(missing, pkg)
		}
	}
	slices.Sort(missing)
	if len(missing) > 0 {
		t.Fatalf("Go packages missing from .github/workflows/verify.yml coverage shards: %v", missing)
	}

	// Verify paired -run / -skip regex symmetry for split shards (sim and balance).
	runSkipPairs := []struct {
		pkg  string
		run  string
		skip string
	}{
		{pkg: "./internal/sim"},
		{pkg: "./tools/balance"},
	}
	runRe := regexp.MustCompile(`(?m)^\s+` + regexp.QuoteMeta(`./internal/sim`) + `\s*\n\s+-run\s+"([^"]+)"`)
	skipRe := regexp.MustCompile(`(?m)^\s+` + regexp.QuoteMeta(`./internal/sim`) + `\s*\n\s+-skip\s+"([^"]+)"`)
	balRunRe := regexp.MustCompile(`(?m)^\s+` + regexp.QuoteMeta(`./tools/balance`) + `\s*\n\s+-run\s+"([^"]+)"`)
	balSkipRe := regexp.MustCompile(`(?m)^\s+` + regexp.QuoteMeta(`./tools/balance`) + `\s*\n\s+-skip\s+"([^"]+)"`)
	if rm, sm := runRe.FindStringSubmatch(text), skipRe.FindStringSubmatch(text); len(rm) < 2 || len(sm) < 2 || rm[1] != sm[1] {
		t.Fatalf("./internal/sim shard -run/-skip regex asymmetry: run=%v skip=%v", rm, sm)
	} else if _, err := regexp.Compile(rm[1]); err != nil {
		t.Fatalf("invalid ./internal/sim shard regex %q: %v", rm[1], err)
	}
	if rm, sm := balRunRe.FindStringSubmatch(text), balSkipRe.FindStringSubmatch(text); len(rm) < 2 || len(sm) < 2 || rm[1] != sm[1] {
		t.Fatalf("./tools/balance shard -run/-skip regex asymmetry: run=%v skip=%v", rm, sm)
	} else if _, err := regexp.Compile(rm[1]); err != nil {
		t.Fatalf("invalid ./tools/balance shard regex %q: %v", rm[1], err)
	}
	_ = runSkipPairs

	// Verify every uploaded covshard-* artifact matches coverage-gate.needs count.
	shardUploads := regexp.MustCompile(`name:\s+covshard-([a-z0-9-]+)`).FindAllStringSubmatch(text, -1)
	needsMatch := regexp.MustCompile(`coverage-gate:[\s\S]*?needs:\s*\[([^\]]+)\]`).FindStringSubmatch(text)
	if len(needsMatch) < 2 {
		t.Fatal("could not parse coverage-gate.needs in verify.yml")
	}
	needSet := make(map[string]bool)
	for _, n := range strings.Split(needsMatch[1], ",") {
		needSet[strings.TrimSpace(n)] = true
	}
	for _, u := range shardUploads {
		wantJob := "test-" + u[1]
		if !needSet[wantJob] {
			t.Errorf("coverage shard uploader %q (covshard-%s) missing from coverage-gate.needs", wantJob, u[1])
		}
	}
}
