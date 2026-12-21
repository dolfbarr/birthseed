package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/packs"
)

func TestEmpiricalCalibrationCIPassesAndDetectsFailures(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping 2000-seed empirical calibration CI in -short mode")
	}
	t.Parallel()

	bundle, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	sum := RunEmpiricalCalibrationCI(bundle, 2000, 4)
	if len(sum.Moments) != 15 {
		t.Fatalf("expected 15 empirical calibration moments, got %d", len(sum.Moments))
	}
	if len(sortedMomentNames(sum)) != 15 {
		t.Fatal("unexpected sorted moment names length")
	}
	if viols := EvaluateEmpiricalCIStrict(sum); len(viols) > 0 {
		t.Fatalf("expected 0 empirical calibration violations, got %v", viols)
	}

	md := FormatEmpiricalCIMarkdown(sum)
	for _, needle := range []string{
		"## 11. Empirical Population-Moment Calibration Gate",
		"`startup_survival_1y`",
		"`us_healthy_annual_layoffs`",
		"`oecd_epl_layoff_ordering`",
		"`bachelors_4y_completion`",
		"`phd_4y_completion`",
		"`core6_wpp_lifespan`",
		"`us_rental_vacancy_rate`",
		"`irs_tiered_audit_rates`",
		"`us_job_finding_cyclicality`",
		"`equity_over_bond_erp`",
		"`urban_entry_frugal_solvency`",
		"PASS",
	} {
		if !strings.Contains(md, needle) {
			t.Errorf("empirical CI markdown missing %q", needle)
		}
	}

	bad := EmpiricalCISummary{
		SampleSize: 100,
		Moments: []EmpiricalMomentResult{
			{Name: "broken_moment", Source: "TEST", Measured: 12.0, TargetMin: 20.0, TargetMax: 30.0, Unit: "%", Passed: false, Detail: "too low"},
		},
	}
	if viols := EvaluateEmpiricalCIStrict(bad); len(viols) < 2 {
		t.Fatalf("expected >= 2 strict failures on truncated failing summary, got %v", viols)
	}
	if !strings.Contains(FormatEmpiricalCIMarkdown(bad), "FAIL") {
		t.Fatal("expected FAIL badge in markdown for failing moment")
	}

	dir := t.TempDir()
	outPath := filepath.Join(dir, "EMP_CAL.md")
	var buf bytes.Buffer
	code := run([]string{"--out", outPath, "-calibrate-ci", "-n", "2000", "-workers", "4", "-strict"}, &buf)
	if code != 0 {
		t.Fatalf("expected CLI -calibrate-ci -strict exit 0, got %d:\n%s", code, buf.String())
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read CLI output: %v", err)
	}
	if !strings.Contains(string(raw), "## 11. Empirical Population-Moment Calibration Gate") {
		t.Fatal("CLI report missing section 11")
	}
}
