package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlaythroughAllScenariosPassAndWriteMarkdown(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping full 12-scenario playthrough suite in -short mode")
	}
	t.Parallel()

	outFile := filepath.Join(t.TempDir(), "report.md")
	var buf bytes.Buffer
	code := run([]string{"--out", outFile}, &buf)
	if code != 0 {
		t.Fatalf("playthrough exited %d:\n%s", code, buf.String())
	}
	if !strings.Contains(buf.String(), "[PASS]") {
		t.Fatalf("expected PASS lines in output:\n%s", buf.String())
	}
	raw, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read markdown report: %v", err)
	}
	md := string(raw)
	for _, want := range []string{
		"Lagos Bootstrap", "Berlin-NYC Remote", "Istanbul High-Inflation",
		"Fork & Divergence", "Full-Earth v0.2", "Age 0 to 25 Lifecycle",
		"Pensions, Retirement Drawdown", "Bankruptcy, Welfare Recovery",
		"Crime, Syndicate RICO", "Civic Politics & Schema v3",
		"BaseFX > 10,000 Start", "3-Generation Dynasty",
		"Medical & Surgical Pipeline", "Legal & Judicial Pipeline",
		"Latent Predispositions, Class Crossroads",
		"Active Parenting, Elder Care, Pet Custody & Dynasty Saga",
		"v1.6.0 Scenarios, Quick-Starts, Ironman, 3 Planners, Evolved World & Hall of Fame",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("report missing scenario %q", want)
		}
	}

	// Bad flag returns exit code 2.
	if bad := run([]string{"--unknown-flag"}, &buf); bad != 2 {
		t.Fatalf("expected exit 2 on bad flag, got %d", bad)
	}

	// Verify failure formatting in FormatMarkdownReport.
	failMD := FormatMarkdownReport([]ScenarioReport{{
		Name:          "Synthetic Failure",
		Passed:        false,
		FailureReason: "test failure reason",
		Notes:         []string{"diagnostic note"},
	}})
	if !strings.Contains(failMD, "FAIL") || !strings.Contains(failMD, "test failure reason") {
		t.Fatalf("unexpected failure markdown:\n%s", failMD)
	}

	// Verify all 19 scenarios executed and passed in the single run above (no redundant second full run).
	if passCnt := strings.Count(buf.String(), "[PASS]"); passCnt != 19 {
		t.Fatalf("expected 19 [PASS] scenarios, got %d:\n%s", passCnt, buf.String())
	}
	if fr := failReport(&ScenarioReport{Name: "x", Passed: true}, "err"); fr.Passed || fr.FailureReason != "err" {
		t.Fatalf("unexpected failReport: %+v", fr)
	}
	if badOut := run([]string{"--out", "/dev/null/cannot_create/report.md"}, &buf); badOut != 1 {
		t.Fatalf("expected exit 1 on unwritable out path, got %d", badOut)
	}
}
