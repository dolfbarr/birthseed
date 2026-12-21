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
}
