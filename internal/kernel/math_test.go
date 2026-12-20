package kernel

import (
	"math"
	"testing"
)

func TestClampAndClampInt(t *testing.T) {
	t.Parallel()

	floatCases := []struct {
		name      string
		v, lo, hi float64
		want      float64
	}{
		{name: "in_range", v: 42.5, lo: 0, hi: 100, want: 42.5},
		{name: "below_lo", v: -5, lo: 0, hi: 100, want: 0},
		{name: "above_hi", v: 150, lo: 0, hi: 100, want: 100},
		{name: "nan_falls_back_to_lo", v: math.NaN(), lo: 10, hi: 20, want: 10},
		{name: "pos_inf_falls_back_to_lo", v: math.Inf(1), lo: 10, hi: 20, want: 10},
		{name: "neg_inf_falls_back_to_lo", v: math.Inf(-1), lo: 10, hi: 20, want: 10},
	}
	for _, tc := range floatCases {
		if got := Clamp(tc.v, tc.lo, tc.hi); got != tc.want {
			t.Fatalf("%s: Clamp(%v, %v, %v) = %v, want %v", tc.name, tc.v, tc.lo, tc.hi, got, tc.want)
		}
	}

	intCases := []struct {
		v, lo, hi, want int
	}{
		{v: 5, lo: 0, hi: 10, want: 5},
		{v: -3, lo: 0, hi: 10, want: 0},
		{v: 25, lo: 0, hi: 10, want: 10},
	}
	for _, tc := range intCases {
		if got := ClampInt(tc.v, tc.lo, tc.hi); got != tc.want {
			t.Fatalf("ClampInt(%d, %d, %d) = %d, want %d", tc.v, tc.lo, tc.hi, got, tc.want)
		}
	}
}
