package kernel_test

import (
	"testing"

	"worldline/internal/kernel"
)

func TestParseSemVerAndComparisons(t *testing.T) {
	t.Parallel()

	cases := []struct {
		raw  string
		want kernel.SemVer
	}{
		{"0.10.4", kernel.SemVer{Major: 0, Minor: 10, Patch: 4}},
		{"v1.0.0", kernel.SemVer{Major: 1, Minor: 0, Patch: 0}},
		{"V1.10.2-rc1+build.42", kernel.SemVer{Major: 1, Minor: 10, Patch: 2}},
		{" 2.3 ", kernel.SemVer{Major: 2, Minor: 3, Patch: 0}},
	}
	for _, tc := range cases {
		got, err := kernel.ParseSemVer(tc.raw)
		if err != nil {
			t.Fatalf("ParseSemVer(%q) unexpected err: %v", tc.raw, err)
		}
		if got != tc.want {
			t.Fatalf("ParseSemVer(%q) = %+v, want %+v", tc.raw, got, tc.want)
		}
	}

	invalid := []string{"", "v", "1", "1.2.3.4", "+1.0.0", "-1.0.0", "1.x.0", "1..0"}
	for _, raw := range invalid {
		if got, err := kernel.ParseSemVer(raw); err == nil {
			t.Fatalf("ParseSemVer(%q) unexpectedly succeeded: %+v", raw, got)
		}
	}

	// Ensure numeric ordering ("1.10.0" > "1.2.0") and prerelease/-rc/"v"-prefix parity.
	v1_2, _ := kernel.ParseSemVer("1.2.0")
	v1_10, _ := kernel.ParseSemVer("1.10.0")
	if kernel.CompareSemVer(v1_10, v1_2) <= 0 {
		t.Fatalf("expected 1.10.0 > 1.2.0")
	}

	if kernel.SemVerLess("v1.0.0", "0.11.0") {
		t.Fatal("v1.0.0 must NOT be treated as < 0.11.0")
	}
	if kernel.SemVerLess("1.0.0-rc1", "0.16.2") {
		t.Fatal("1.0.0-rc1 must NOT be treated as < 0.16.2")
	}
	if !kernel.SemVerLess("0.10.4", "0.10.5") {
		t.Fatal("expected 0.10.4 < 0.10.5")
	}
	if kernel.SemVerLess("0.10.5", "0.10.5") {
		t.Fatal("expected 0.10.5 == 0.10.5 (not less)")
	}
	if !kernel.SemVerLess("", "0.11.0") || !kernel.SemVerLess("legacy-dev", "0.11.0") {
		t.Fatal("empty/legacy non-semver saves must default to SemVerLess=true for backfill safety")
	}
	if kernel.SemVerLess("1.0.0", "bad") {
		t.Fatal("invalid target must return false")
	}
}
