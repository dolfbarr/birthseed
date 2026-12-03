package modern

import (
	"math"

	"worldline/internal/kernel"
)

// NominalScale returns the currency-epoch-adjusted CPI multiplier (CPIIndex / RedenomFactor),
// safely supporting multiple 1,000:1 currency redenominations without snapping back to 1.0.
func NominalScale(cpiIndex, redenomFactor float64) float64 {
	if redenomFactor <= 0 || math.IsNaN(redenomFactor) || math.IsInf(redenomFactor, 0) {
		redenomFactor = 1.0
	}
	if cpiIndex <= 0 || math.IsNaN(cpiIndex) || math.IsInf(cpiIndex, 0) {
		cpiIndex = 1.0
	}
	scale := cpiIndex / redenomFactor
	if scale <= 1e-12 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return 1.0
	}
	return scale
}

// ScaledNominalAmount converts a 2026-real local-currency baseline amount (such as CityComponent.MedianFormalWage)
// into current nominal minor units using CountryComponent.CPIIndex / WorldState.RedenomFactor[ccy].
func ScaledNominalAmount(base2026 kernel.Amount, cpiIndex, redenomFactor float64) kernel.Amount {
	if base2026 <= 0 {
		return 0
	}
	scale := NominalScale(cpiIndex, redenomFactor)
	v := math.Round(float64(base2026) * scale)
	if math.IsNaN(v) || math.IsInf(v, 0) || v > float64(math.MaxInt64/4) {
		return base2026
	}
	out := kernel.Amount(v)
	if out < 100 {
		return 100
	}
	return out
}
