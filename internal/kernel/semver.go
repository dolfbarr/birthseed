package kernel

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
)

// SemVer represents a parsed Major.Minor.Patch numeric semantic version.
type SemVer struct {
	Major int
	Minor int
	Patch int
}

// ParseSemVer parses a numeric Major.Minor[.Patch] version string, accepting an optional "v"/"V"
// prefix and stripping "-prerelease" and "+build" suffixes.
func ParseSemVer(raw string) (SemVer, error) {
	s := strings.TrimSpace(raw)
	if len(s) > 0 && (s[0] == 'v' || s[0] == 'V') {
		s = s[1:]
	}
	if s == "" {
		return SemVer{}, fmt.Errorf("empty semver string")
	}
	if before, _, ok := strings.Cut(s, "+"); ok {
		s = before
	}
	if before, _, ok := strings.Cut(s, "-"); ok {
		s = before
	}
	parts := strings.Split(s, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return SemVer{}, fmt.Errorf("invalid semver %q: expected 2 or 3 dot-separated segments", raw)
	}
	var vals [3]int
	for i, part := range parts {
		if part == "" || !isASCIIDigits(part) {
			return SemVer{}, fmt.Errorf("invalid semver %q: non-numeric segment %q", raw, part)
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			return SemVer{}, fmt.Errorf("invalid semver %q: %w", raw, err)
		}
		vals[i] = n
	}
	return SemVer{Major: vals[0], Minor: vals[1], Patch: vals[2]}, nil
}

func isASCIIDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// CompareSemVer compares two SemVer values numerically, returning -1, 0, or +1.
func CompareSemVer(a, b SemVer) int {
	return cmp.Or(
		cmp.Compare(a.Major, b.Major),
		cmp.Compare(a.Minor, b.Minor),
		cmp.Compare(a.Patch, b.Patch),
	)
}

// SemVerLess reports whether simVersion is strictly older than target.
// Empty or unparseable simVersion strings are treated as legacy pre-SemVer saves (returning true).
func SemVerLess(simVersion, target string) bool {
	tgt, err := ParseSemVer(target)
	if err != nil {
		return false
	}
	cur, err := ParseSemVer(simVersion)
	if err != nil {
		return true
	}
	return CompareSemVer(cur, tgt) < 0
}
