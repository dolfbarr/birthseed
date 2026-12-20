package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
)

func TestAutopilotMonteCarloSmokeAndStrictEvaluation(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping autopilot Monte Carlo smoke in -short mode")
	}
	t.Parallel()

	sum := RunAutopilotMonteCarlo(MonteCarloConfig{Seeds: 2, Workers: 2})
	if sum.ConservationErrors != 0 {
		t.Fatalf("expected 0 conservation errors in autopilot MC, got %d", sum.ConservationErrors)
	}
	if sum.NaNOrPanicErrors != 0 {
		t.Fatalf("expected 0 NaN/panic errors in autopilot MC, got %d", sum.NaNOrPanicErrors)
	}
	for _, preset := range AllAutopilotPresetsMC {
		if r, ok := sum.Presets[preset]; !ok || r.Seeds != 2 {
			t.Fatalf("missing or incomplete summary for preset %s: %+v", preset, r)
		}
	}
	md := FormatAutopilotMCMarkdown(sum)
	if !strings.Contains(md, "Whole-Character Autopilot 5-Preset Monte Carlo Summary") ||
		!strings.Contains(md, "personality_driven") ||
		!strings.Contains(md, "ambitious") ||
		!strings.Contains(md, "underworld") {
		t.Fatalf("unexpected autopilot MC markdown:\n%s", md)
	}

	// Verify CLI wiring for -autopilot-mc flag cleanly.
	outPath := filepath.Join(t.TempDir(), "balance_ap.md")
	var buf bytes.Buffer
	code := run([]string{"-autopilot-mc", "-seeds", "1", "-workers", "2", "-out", outPath}, &buf)
	if code != 0 {
		t.Fatalf("expected -autopilot-mc CLI run exit 0, got %d:\n%s", code, buf.String())
	}
	if !strings.Contains(buf.String(), "Autopilot Monte Carlo") {
		t.Fatalf("expected Autopilot Monte Carlo summary in stdout:\n%s", buf.String())
	}
}

func TestEvaluateAutopilotStrictFailureBranches(t *testing.T) {
	t.Parallel()

	bad := AutopilotMCSummary{
		Config:             MonteCarloConfig{Seeds: 40, Workers: 8},
		ConservationErrors: 1,
		NaNOrPanicErrors:   1,
		Presets: map[modern.AutopilotPreset]AutopilotPresetSummary{
			modern.AutopilotPresetPersonality: {Preset: modern.AutopilotPresetPersonality, Seeds: 40, LifespanP50: 68, BurnoutPct: 80},
			modern.AutopilotPresetCautious:    {Preset: modern.AutopilotPresetCautious, Seeds: 40, LifespanP50: 40, BurnoutPct: 75, MaxRungP50: 2},
			modern.AutopilotPresetAmbitious:   {Preset: modern.AutopilotPresetAmbitious, Seeds: 40, LifespanP50: 40, BusinessPct: 0, MaxRungP50: 2},
			modern.AutopilotPresetBalanced:    {Preset: modern.AutopilotPresetBalanced, Seeds: 40, LifespanP50: 68, BurnoutPct: 90},
			modern.AutopilotPresetUnderworld:  {Preset: modern.AutopilotPresetUnderworld, Seeds: 40, LifespanP50: 35, BurnoutPct: 98, BankruptcyPct: 40},
		},
	}
	fails := EvaluateAutopilotStrict(bad)
	if len(fails) < 11 {
		t.Fatalf("expected >= 11 strict failure reasons including 5-preset burnout/underworld checks, got %v", fails)
	}
}
