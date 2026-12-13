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

func TestScaleUSDReal2026ToLocalAndUSCPIIndex(t *testing.T) {
	t.Parallel()

	if got := modern.ScaleLocalReal2026(45_000_000, 22.0, 1000.0); got != 990_000 {
		t.Fatalf("ScaleLocalReal2026 mismatch: got %d", got)
	}
	if got := modern.ScaleUSDReal2026ToLocal(0, 1.2, 35.0); got != 0 {
		t.Fatalf("expected 0 for 0 USD base, got %d", got)
	}
	// $1000 USD base (100_000 minor) at US CPI 1.25 and FX 40.0 => 5,000,000 local minor units.
	if got := modern.ScaleUSDReal2026ToLocal(100_000, 1.25, 40.0); got != 5_000_000 {
		t.Fatalf("expected 5_000_000, got %d", got)
	}
	// Post-redenom FX 0.0005 on tiny fee rounds accurately down to floor 1 (never inflated to 100).
	if got := modern.ScaleUSDReal2026ToLocal(10_000, 1.2, 0.0005); got != 6 {
		t.Fatalf("expected post-redenom sub-100 amount 6, got %d", got)
	}
	if got := modern.ScaleUSDReal2026ToLocal(100, 1.0, 1e-6); got != 1 {
		t.Fatalf("expected floor 1, got %d", got)
	}

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(1, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
	if got := modern.USCPIIndex(ws, reg); got != 1.0 {
		t.Fatalf("expected default US CPI 1.0 without USA entity, got %f", got)
	}
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.37})
	if got := modern.USCPIIndex(ws, reg); got != 1.37 {
		t.Fatalf("expected USA CPI 1.37, got %f", got)
	}
}
