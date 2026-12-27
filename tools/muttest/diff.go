package main

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var hunkHeaderRe = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@`)

// DiffChangedLines executes `git diff -U0 --no-color <ref>` in repoRoot and returns
// a map of repo-relative slash file paths -> changed 1-based line ranges in the working tree.
func DiffChangedLines(ctx context.Context, repoRoot, gitRef string) (map[string][]LineRange, error) {
	if strings.TrimSpace(gitRef) == "" {
		return nil, fmt.Errorf("git diff ref must not be empty")
	}
	cmd := exec.CommandContext(ctx, "git", "diff", "-U0", "--no-color", gitRef) // #nosec G204 -- gitRef is validated CLI ref
	cmd.Dir = repoRoot
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git diff %s: %w (%s)", gitRef, err, strings.TrimSpace(string(out)))
	}
	return ParseUnifiedDiff(string(out)), nil
}

// ParseUnifiedDiff extracts added/modified line ranges per non-test .go file from `git diff -U0` output.
func ParseUnifiedDiff(diffText string) map[string][]LineRange {
	result := make(map[string][]LineRange)
	var currentFile string

	for _, line := range strings.Split(diffText, "\n") {
		if strings.HasPrefix(line, "+++ b/") {
			path := filepath.ToSlash(strings.TrimPrefix(line, "+++ b/"))
			if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
				currentFile = path
			} else {
				currentFile = ""
			}
			continue
		}
		if strings.HasPrefix(line, "+++ /dev/null") {
			currentFile = ""
			continue
		}
		if currentFile == "" || !strings.HasPrefix(line, "@@ ") {
			continue
		}
		m := hunkHeaderRe.FindStringSubmatch(line)
		if len(m) < 2 {
			continue
		}
		start, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		count := 1
		if len(m) >= 3 && m[2] != "" {
			c, cErr := strconv.Atoi(m[2])
			if cErr != nil {
				continue
			}
			count = c
		}
		if count <= 0 {
			// Pure deletion hunk; nothing to mutate in the new file.
			continue
		}
		result[currentFile] = append(result[currentFile], LineRange{
			Start: start,
			End:   start + count - 1,
		})
	}

	for f, ranges := range result {
		slices.SortFunc(ranges, func(a, b LineRange) int {
			if a.Start != b.Start {
				return a.Start - b.Start
			}
			return a.End - b.End
		})
		result[f] = ranges
	}
	return result
}
