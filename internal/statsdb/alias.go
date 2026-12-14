package statsdb

import (
	"errors"
	"fmt"
	"math/bits"

	"birthseed/internal/kernel"
)

var (
	ErrEmptyWeights  = errors.New("statsdb: alias table weights must not be empty")
	ErrInvalidWeight = errors.New("statsdb: alias table weights must be strictly positive")
)

// AliasTable implements an exact uint64 integer-scaled Vose Alias sampler (zero floating-point drift)
// for O(1) deterministic categorical draws such as annual_births country weighting.
type AliasTable struct {
	n     uint64
	total uint64
	prob  []uint64 // scaled thresholds in [0, total]
	alias []int
}

// NewAliasTable builds a deterministic exact integer Vose Alias table over positive integer weights.
func NewAliasTable(weights []uint64) (*AliasTable, error) {
	if len(weights) == 0 {
		return nil, ErrEmptyWeights
	}
	n := uint64(len(weights))
	var total uint64
	for i, w := range weights {
		if w == 0 {
			return nil, fmt.Errorf("%w at index %d", ErrInvalidWeight, i)
		}
		sum, carry := bits.Add64(total, w, 0)
		if carry != 0 {
			return nil, fmt.Errorf("statsdb: weight sum overflow at index %d", i)
		}
		total = sum
	}

	// Scale each weight by n so the average bucket mass equals total (using 128-bit check).
	scaled := make([]uint64, len(weights))
	small := make([]int, 0, len(weights))
	large := make([]int, 0, len(weights))
	for i, w := range weights {
		hi, lo := bits.Mul64(w, n)
		if hi != 0 {
			return nil, fmt.Errorf("statsdb: scaled weight overflow at index %d", i)
		}
		scaled[i] = lo
		if lo < total {
			small = append(small, i)
		} else {
			large = append(large, i)
		}
	}

	prob := make([]uint64, len(weights))
	alias := make([]int, len(weights))
	for len(small) > 0 && len(large) > 0 {
		s := small[len(small)-1]
		small = small[:len(small)-1]
		l := large[len(large)-1]
		large = large[:len(large)-1]

		prob[s] = scaled[s]
		alias[s] = l

		// scaled[l] = scaled[l] + scaled[s] - total
		scaled[l] = scaled[l] - (total - scaled[s])
		if scaled[l] < total {
			small = append(small, l)
		} else {
			large = append(large, l)
		}
	}
	for _, l := range large {
		prob[l] = total
		alias[l] = l
	}
	for _, s := range small {
		prob[s] = total
		alias[s] = s
	}

	return &AliasTable{
		n:     n,
		total: total,
		prob:  prob,
		alias: alias,
	}, nil
}

// Len returns the number of categories in the table.
func (t *AliasTable) Len() int { return len(t.prob) }

// TotalWeight returns the exact sum of input weights.
func (t *AliasTable) TotalWeight() uint64 { return t.total }

// Sample draws a category index in [0, Len()-1] in O(1) using exact unbiased uint64 comparison against total.
func (t *AliasTable) Sample(rng *kernel.RNG) int {
	col := uint64N(rng, t.n)
	u := uint64N(rng, t.total)
	if u < t.prob[col] {
		return int(col) // #nosec G115 -- col < len(t.prob) fits in int
	}
	return t.alias[col]
}

// uint64N implements Daniel Lemire's exact unbiased uniform draw in [0, n) using 128-bit multiplication.
func uint64N(rng *kernel.RNG, n uint64) uint64 {
	if n <= 1 {
		return 0
	}
	hi, lo := bits.Mul64(rng.Uint64(), n)
	if lo < n {
		thresh := -n % n
		for lo < thresh {
			hi, lo = bits.Mul64(rng.Uint64(), n)
		}
	}
	return hi
}
