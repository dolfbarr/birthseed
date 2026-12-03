package modern_test

import (
	"math"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestScaledNominalAmountAcrossRedenomination(t *testing.T) {
	t.Parallel()

	// Pre-redenomination baseline: CPI 1.0, Redenom 1.0 -> exact baseline.
	if got := modern.ScaledNominalAmount(45_000_000, 1.0, 1.0); got != 45_000_000 {
		t.Fatalf("expected 45,000,000, got %d", got)
	}
	// Post-1000:1 Lagos redenomination (CPI 22.0, Redenom 1000.0): 45M * 0.022 = 990,000 (₦9,900/mo, matching living costs).
	if got := modern.ScaledNominalAmount(45_000_000, 22.0, 1000.0); got != 990_000 {
		t.Fatalf("expected post-redenom wage 990,000, got %d", got)
	}
	// Double redenomination (1,000,000:1) must NOT snap back to 1.0!
	if got := modern.ScaledNominalAmount(45_000_000, 500.0, 1_000_000.0); got != 22_500 {
		t.Fatalf("expected double-redenom wage 22,500, got %d", got)
	}
	// Guards against zero, negative, NaN, Inf, and tiny floor.
	if got := modern.ScaledNominalAmount(0, 1.0, 1.0); got != 0 {
		t.Fatalf("expected 0 for non-positive base, got %d", got)
	}
	if got := modern.ScaledNominalAmount(500, 1.0, 1_000_000.0); got != 100 {
		t.Fatalf("expected floor 100, got %d", got)
	}
	if got := modern.NominalScale(math.NaN(), 0); got != 1.0 {
		t.Fatalf("expected NaN/0 scale fallback 1.0, got %f", got)
	}
	if got := modern.ScaledNominalAmount(kernel.Amount(500_000), 1e300, 1.0); got != 500_000 {
		t.Fatalf("expected overflow guard fallback to base, got %d", got)
	}
	if got := modern.NominalScale(1.0, 1e15); got != 1.0 {
		t.Fatalf("expected tiny underflow scale fallback 1.0, got %f", got)
	}
}
