package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunGeneratesBalanceDocument(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping heavy balance document generation in -short mode")
	}
	dir := t.TempDir()
	outPath := filepath.Join(dir, "nested", "BALANCE.md")

	var buf bytes.Buffer
	code := run([]string{"--out", outPath}, &buf)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (output: %s)", code, buf.String())
	}

	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read generated balance doc: %v", err)
	}
	doc := string(raw)

	required := []string{
		"# Birthseed Balance Curves & Ceilings",
		"xychart-beta",
		"## 1. Career Income Ceilings by City (USD)",
		"## 2. Living Costs vs Net Income by City & Lifestyle",
		"## 3. Business Cashflow & Equity Exit Ceilings",
		"## 4. Education Progression (`0-100`) & Gear Modifier Ceiling",
		"### Hidden RPG Aptitude & Soft-Cap Diminishing-Returns Envelope",
		"## 5. Stress Accumulation, Recovery & Health Wear Curves",
		"## 6. Opportunity & Event Pacing Summary",
		"## 7. Tweakable Balance Knobs Index",
		"## 8. Open-Data Country Calibration Baselines",
		"### Per-Country School Attendance Odds by Household Wealth",
		"Research Lab Director",
		"New York",
		"Berlin",
		"Lagos",
		"All Items Stacked",
	}
	for _, needle := range required {
		if !strings.Contains(doc, needle) {
			t.Errorf("generated balance doc missing %q", needle)
		}
	}
	if strings.Count(doc, "```mermaid") < 7 {
		t.Errorf("expected at least 7 Mermaid xychart-beta graphs, got %d", strings.Count(doc, "```mermaid"))
	}
}

func TestRunInvalidFlagReturnsTwo(t *testing.T) {
	var buf bytes.Buffer
	if code := run([]string{"--unknown-flag"}, &buf); code != 2 {
		t.Fatalf("expected exit code 2 for unknown flag, got %d", code)
	}
}

func TestCurveHelpersBoundsAndMonotonicity(t *testing.T) {
	// Education curve monotonicity & calibrated OECD/Eurostat speeds (never capping at 100 in high school).
	if got := simulateEducation(18, "passive"); got < 24.0 || got > 28.0 {
		t.Fatalf("expected passive age-18 education ~25.9, got %.2f", got)
	}
	if got := simulateEducation(18, "study_all"); got < 45.0 || got > 55.0 {
		t.Fatalf("expected continuous youth study at age 18 around ~49 (never 100), got %.2f", got)
	}
	if got := simulateEducation(30, "study_all"); got != 100.0 {
		t.Fatalf("expected continuous study capped at 100 by age 30, got %.2f", got)
	}
	if got := simulateEducation(12, "study_all"); got >= 35.0 {
		t.Fatalf("expected calibrated youth study NOT to cap prematurely by age 12, got %.2f", got)
	}
	if age := firstAgeReaching("passive", 72); age != "Never" {
		t.Fatalf("expected passive schooling never to reach 72, got %q", age)
	}
	if age := firstAgeReaching("adult_study", 72); !strings.HasPrefix(age, "Age 25") {
		t.Fatalf("expected adult_study to reach 72 at Age 25, got %q", age)
	}
	low25 := simulateEducationWithAptitude(25, 5, []string{"slow_learner"})
	base25 := simulateEducationWithAptitude(25, 10, nil)
	high25 := simulateEducationWithAptitude(25, 16, []string{"quick"})
	if !(low25 < base25 && base25 < high25) {
		t.Fatalf("expected soft-cap aptitude ordering low < base < high at Age 25, got %.1f / %.1f / %.1f", low25, base25, high25)
	}
	if low45 := simulateEducationWithAptitude(45, 5, []string{"slow_learner"}); low45 <= low25 {
		t.Fatalf("expected low aptitude to keep progressing past soft cap without soft-lock, got age25=%.1f age45=%.1f", low25, low45)
	}

	// Stress overload & recovery invariants.
	st, hp := simulateOverload(24, 160)
	if st != 100.0 || hp >= 100.0 || hp <= 50.0 {
		t.Fatalf("expected gradual 24m max overload to cap stress=100 and moderate health wear (50<hp<100), got stress=%.1f health=%.1f", st, hp)
	}
	recFast := simulateRecovery(10, 90, "rest")
	recSlow := simulateRecovery(10, 90, "modest")
	if recFast >= recSlow {
		t.Fatalf("expected Rest recovery (%.1f) faster than Modest (%.1f)", recFast, recSlow)
	}

	// Formatting helpers.
	if got := fmtUSD(2_500_000); got != "$2.50M" {
		t.Fatalf("unexpected M format: %q", got)
	}
	if got := fmtUSD(15_400); got != "$15.4K" {
		t.Fatalf("unexpected K format: %q", got)
	}
	if got := fmtSignedUSD(-450); got != "-$450" {
		t.Fatalf("unexpected signed negative format: %q", got)
	}
}

func TestRunMonteCarloStrictFastAndStrictViolations(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "MC_BALANCE.md")

	var buf bytes.Buffer
	code := run([]string{"--out", outPath, "-mc", "-seeds", "2", "-workers", "2", "-strict"}, &buf)
	if code != 0 {
		t.Fatalf("expected fast 2-seed -mc -strict exit 0, got %d:\n%s", code, buf.String())
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read MC report: %v", err)
	}
	doc := string(raw)
	for _, needle := range []string{
		"## 9. Monte Carlo 8-Archetype Calibration Summary",
		"`grinder`",
		"`balanced`",
		"`hedonist`",
		"`risk_founder`",
		"`frugal_investor`",
		"`disadvantaged_birth`",
		"`adversarial_exploit_bot`",
		"`optimizer_bot`",
	} {
		if !strings.Contains(doc, needle) {
			t.Errorf("MC report missing %q", needle)
		}
	}

	// Verify strict failure detection catches conservation, NaN, exploit, and lifespan breaches.
	bad := MonteCarloSummary{
		ConservationErrors: 1,
		NaNOrPanicErrors:   1,
		Archetypes: map[ArchetypeID]ArchetypeSummary{
			ArchAdversarialExpl: {Seeds: 2, PeakNWP90USD: 250_000_000, LifespanP90: 102},
			ArchBalanced:        {Seeds: 2, LifespanP50: 45},
			ArchGrinder:         {Seeds: 2, BurnoutPct: 5},
			ArchHedonist:        {Seeds: 2, BurnoutPct: 25},
			ArchDisadvantaged:   {Seeds: 2, LifespanP50: 30},
		},
	}
	viols := EvaluateMonteCarloStrict(bad)
	if len(viols) < 6 {
		t.Fatalf("expected >= 6 strict violations on degraded summary, got %v", viols)
	}
}

func TestArchetypeBalancedResolvesCommandInterrupts(t *testing.T) {
	t.Parallel()

	for _, seed := range []uint64{11008, 11009} {
		res := runSingleArchetypeLife(ArchBalanced, seed)
		if res.NaNDetected || res.ConservationFailed {
			t.Errorf("seed %d failed: nan=%v conservation=%v life=%.1fy", seed, res.NaNDetected, res.ConservationFailed, res.LifespanYears)
		}
	}
}
