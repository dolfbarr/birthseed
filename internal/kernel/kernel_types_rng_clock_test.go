package kernel_test

import (
	"encoding/json"
	"errors"
	"math"
	"testing"

	"worldline/internal/kernel"
)

func TestSafeAddSubAndMulDiv128(t *testing.T) {
	t.Parallel()

	// SafeAdd / SafeSub boundaries.
	if _, err := kernel.SafeAdd(math.MaxInt64, 1); !errors.Is(err, kernel.ErrAmountOverflow) {
		t.Fatalf("expected overflow on MaxInt64+1, got %v", err)
	}
	if _, err := kernel.SafeAdd(math.MinInt64, -1); !errors.Is(err, kernel.ErrAmountOverflow) {
		t.Fatalf("expected overflow on MinInt64-1, got %v", err)
	}
	if _, err := kernel.SafeSub(math.MinInt64, 1); !errors.Is(err, kernel.ErrAmountOverflow) {
		t.Fatalf("expected overflow on MinInt64-1, got %v", err)
	}
	if _, err := kernel.SafeSub(math.MaxInt64, -1); !errors.Is(err, kernel.ErrAmountOverflow) {
		t.Fatalf("expected overflow on MaxInt64-(-1), got %v", err)
	}
	v, err := kernel.SafeAdd(100, -40)
	if err != nil || v != 60 {
		t.Fatalf("expected 60, got %d (err=%v)", v, err)
	}

	// 128-bit intermediate precision that would overflow int64 if computed naively.
	big := kernel.Amount(5_000_000_000_000_000) // 5e15
	got, err := kernel.MulDiv(big, 1_000_000, 1_000_000)
	if err != nil || got != big {
		t.Fatalf("128-bit MulDiv failed: got %d, err=%v", got, err)
	}

	// Negative sign handling and MinInt64 edge.
	neg, err := kernel.MulDiv(-1000, 3, 2)
	if err != nil || neg != -1500 {
		t.Fatalf("expected -1500, got %d (err=%v)", neg, err)
	}
	posNegDen, err := kernel.MulDiv(-1000, 3, -2)
	if err != nil || posNegDen != 1500 {
		t.Fatalf("expected 1500, got %d (err=%v)", posNegDen, err)
	}
	minRes, err := kernel.MulDiv(math.MinInt64, 1, 1)
	if err != nil || minRes != math.MinInt64 {
		t.Fatalf("expected MinInt64, got %d (err=%v)", minRes, err)
	}
	if _, err := kernel.MulDiv(math.MinInt64, -1, 1); !errors.Is(err, kernel.ErrAmountOverflow) {
		t.Fatalf("expected overflow negating MinInt64, got %v", err)
	}
	if _, err := kernel.MulDiv(math.MaxInt64, 2, 1); !errors.Is(err, kernel.ErrAmountOverflow) {
		t.Fatalf("expected overflow on MaxInt64*2/1, got %v", err)
	}
	if _, err := kernel.MulDiv(10, 5, 0); !errors.Is(err, kernel.ErrDivisionByZero) {
		t.Fatalf("expected ErrDivisionByZero, got %v", err)
	}
	z, err := kernel.MulDiv(0, 999, 10)
	if err != nil || z != 0 {
		t.Fatalf("expected 0, got %d (err=%v)", z, err)
	}
}

func TestFormatMoneyAndCadence(t *testing.T) {
	t.Parallel()

	if got := kernel.FormatMoney(123456789, "$"); got != "$1,234,567.89" {
		t.Fatalf("unexpected formatted money: %s", got)
	}
	if got := kernel.FormatMoney(-505, "€"); got != "-€5.05" {
		t.Fatalf("unexpected formatted negative money: %s", got)
	}
	for _, tc := range []struct {
		in   string
		want kernel.TurnCadence
		str  string
	}{
		{"1m", kernel.CadenceMonthly, "1m"},
		{"quarterly", kernel.CadenceQuarterly, "3m"},
		{"12m", kernel.CadenceYearly, "12m"},
	} {
		got, err := kernel.ParseCadence(tc.in)
		if err != nil || got != tc.want || got.String() != tc.str {
			t.Fatalf("ParseCadence(%q) = %v (%s), err=%v", tc.in, got, got.String(), err)
		}
	}
	if _, err := kernel.ParseCadence("weekly"); err == nil {
		t.Fatal("expected error for invalid cadence")
	}
	if got := kernel.TurnCadence(6).String(); got != "6t" {
		t.Fatalf("expected 6t, got %s", got)
	}
}

func TestTextRefTypedUnionPreservesInt64AboveFloat53(t *testing.T) {
	t.Parallel()

	bigInt := int64(9_007_199_254_740_993) // 2^53 + 1 (loses precision in float64)
	ref := kernel.NewTextRef("chronicle.fx_swap", map[string]kernel.ParamValue{
		"label":  kernel.StrParam("USD"),
		"seq":    kernel.IntParam(bigInt),
		"rate":   kernel.FloatParam(1.085),
		"money":  kernel.MoneyValParam(kernel.Amount(bigInt), "usd"),
		"entity": kernel.EntityParam(42),
		"nested": kernel.RefParam(kernel.NewTextRef("region.berlin", nil)),
	})

	raw, err := json.Marshal(ref)
	if err != nil {
		t.Fatalf("marshal TextRef: %v", err)
	}
	var decoded kernel.TextRef
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal TextRef: %v", err)
	}
	if decoded.Params["seq"].Int != bigInt {
		t.Fatalf("int64 precision lost: got %d, want %d", decoded.Params["seq"].Int, bigInt)
	}
	if decoded.Params["money"].Money == nil || int64(decoded.Params["money"].Money.Amount) != bigInt {
		t.Fatalf("money int64 precision lost: %+v", decoded.Params["money"])
	}
	if decoded.Params["nested"].Ref == nil || decoded.Params["nested"].Ref.Key != "region.berlin" {
		t.Fatalf("nested TextRef lost: %+v", decoded.Params["nested"])
	}
}

func TestRNGJSONSerializationAndSplitIsolation(t *testing.T) {
	t.Parallel()

	r1 := kernel.NewRNGFromSeed(42)
	for i := 0; i < 50; i++ {
		_ = r1.Uint64()
		_ = r1.Float64()
		_ = r1.NormFloat64()
		_ = r1.IntN(100)
	}

	raw, err := json.Marshal(r1)
	if err != nil {
		t.Fatalf("marshal rng: %v", err)
	}
	if string(raw) == "{}" {
		t.Fatal("encoding/json serialized RNG as empty object")
	}

	var r2 kernel.RNG
	if err := json.Unmarshal(raw, &r2); err != nil {
		t.Fatalf("unmarshal rng: %v", err)
	}
	for i := 0; i < 100; i++ {
		if a, b := r1.Uint64(), r2.Uint64(); a != b {
			t.Fatalf("RNG diverged at step %d: %d != %d", i, a, b)
		}
	}

	// SplitRNG must be deterministic and isolated across tags/entities/ticks.
	sA1 := kernel.SplitRNG(42, "opp", 7, 12)
	sA2 := kernel.SplitRNG(42, "opp", 7, 12)
	sB := kernel.SplitRNG(42, "opp", 8, 12)
	if sA1.Uint64() != sA2.Uint64() {
		t.Fatal("identical SplitRNG inputs produced different streams")
	}
	if sA1.Uint64() == sB.Uint64() {
		t.Fatal("distinct SplitRNG inputs collided")
	}
}

func TestClockCalendars(t *testing.T) {
	t.Parallel()

	c := kernel.NewClock(kernel.CalendarDef{})
	if c.Year(0) != 2026 || c.SubUnit(0) != 1 || c.Quarter(0) != 1 || !c.IsQuarterBoundary(0) {
		t.Fatalf("unexpected tick 0 clock: %+v", c)
	}
	if c.Format(3) != "2026-04 (Q2)" || c.FormatLang(3, "ru") != "2026-04 (2 кв.)" || !c.IsQuarterBoundary(3) {
		t.Fatalf("unexpected tick 3 format: %s / %s", c.Format(3), c.FormatLang(3, "ru"))
	}
	if c.IsQuarterBoundary(4) {
		t.Fatal("tick 4 should not be quarter boundary")
	}
	if c.Year(-1) != 2025 || c.SubUnit(-1) != 12 || c.Quarter(-1) != 4 {
		t.Fatalf("unexpected negative tick math: year=%d sub=%d q=%d", c.Year(-1), c.SubUnit(-1), c.Quarter(-1))
	}

	custom := kernel.NewClock(kernel.CalendarDef{
		StartYear:       2150,
		TicksPerYear:    10,
		UnitName:        "cycle",
		TicksPerQuarter: 0,
		DefaultCadence:  1,
	})
	if custom.Format(12) != "2151 cycle 3" || custom.Quarter(12) != 1 || !custom.IsQuarterBoundary(12) {
		t.Fatalf("unexpected custom calendar format: %s", custom.Format(12))
	}
}
