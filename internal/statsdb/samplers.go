package statsdb

import (
	"math"

	"worldline/internal/kernel"
)

// WealthTier classifies the sampled household starting wealth stratum in the 3-part mixture.
type WealthTier string

const (
	WealthTierBottom WealthTier = "bottom"
	WealthTierMiddle WealthTier = "middle"
	WealthTierTop    WealthTier = "top"
)

// StartingWealthResult captures both the sampled starting wealth minor units and its stratum.
type StartingWealthResult struct {
	Amount kernel.Amount
	Tier   WealthTier
}

// OddsFactor represents one transparent additive modifier contributing to an action's success odds.
type OddsFactor struct {
	LabelKey string
	Delta    float64
}

// OddsResult holds a transparent probability breakdown clamped cleanly to [MinOdds, MaxOdds].
type OddsResult struct {
	BaseRate  float64
	Factors   []OddsFactor
	FinalOdds float64
}

// SampleStartingWage samples a monthly formal wage in minor units using a separate city-wage
// Log-Normal distribution calibrated to (medianFormalWage, incomeGini), clamped to [0.25x, 8.0x] median.
func SampleStartingWage(rng *kernel.RNG, medianFormalWage kernel.Amount, incomeGini float64) kernel.Amount {
	if medianFormalWage <= 0 {
		return 0
	}
	g := clamp(incomeGini, 0.20, 0.70)
	// For Log-Normal(mu, sigma): Gini = 2*Phi(sigma/sqrt(2)) - 1 => sigma = sqrt(2)*Phi^{-1}((G+1)/2).
	sigma := math.Sqrt2 * invNormalCDF((g+1.0)/2.0)
	sigma = clamp(sigma, 0.25, 1.35)

	z := clamp(rng.NormFloat64(), -3.0, 3.0)
	mult := clamp(math.Exp(sigma*z), 0.25, 8.0)
	scaledBps := int64(math.Round(mult * 10_000.0))
	wage, err := kernel.MulDiv(medianFormalWage, scaledBps, 10_000)
	if err != nil || wage < 100 {
		return maxAmount(medianFormalWage/4, 100)
	}
	return wage
}

// SampleStartingWealth draws Age-18 starting liquid/family wealth from a 3-part mixture:
//   - Bottom tier (zero / minimal starter cushion): probability scales with wealthGini (~25%..45%)
//   - Middle tier (Log-Normal centered on ~0.5x annual median wage): bulk of population
//   - Top Pareto Type-I tail (top ~3%..6%): heavy-tailed inheritance/family capital capped at 120x annual wage
func SampleStartingWealth(rng *kernel.RNG, medianMonthlyWage kernel.Amount, wealthGini float64) StartingWealthResult {
	if medianMonthlyWage <= 0 {
		return StartingWealthResult{Amount: 0, Tier: WealthTierBottom}
	}
	annualWage, err := kernel.MulDiv(medianMonthlyWage, 12, 1)
	if err != nil || annualWage <= 0 {
		annualWage = medianMonthlyWage
	}
	g := clamp(wealthGini, 0.40, 0.95)
	pBottom := clamp(0.15+(g-0.40)*0.55, 0.20, 0.45)
	pTop := clamp(0.02+(g-0.40)*0.07, 0.02, 0.06)

	u := rng.Float64()
	if u < pBottom {
		// Minimal starter cash: 0.02x to 0.20x monthly wage (never negative so day-1 solvency holds).
		fracBps := int64(math.Round((0.02 + rng.Float64()*0.18) * 10_000))
		amt, mErr := kernel.MulDiv(medianMonthlyWage, fracBps, 10_000)
		if mErr != nil || amt < 0 {
			amt = 0
		}
		return StartingWealthResult{Amount: amt, Tier: WealthTierBottom}
	}

	if u >= 1.0-pTop {
		// Pareto Type-I upper tail: x_m = 2.0 * annualWage, alpha in [1.35, 2.20] inversely linked to wealthGini.
		alpha := clamp(2.4-(g-0.40)*1.9, 1.35, 2.20)
		tailU := clamp(rng.Float64(), 1e-6, 0.999999)
		mult := clamp(2.0*math.Pow(tailU, -1.0/alpha), 2.0, 120.0)
		scaledBps := int64(math.Round(mult * 10_000))
		amt, mErr := kernel.MulDiv(annualWage, scaledBps, 10_000)
		if mErr != nil || amt < annualWage {
			amt = annualWage * 2
		}
		return StartingWealthResult{Amount: amt, Tier: WealthTierTop}
	}

	// Middle tier: Log-Normal centered around 0.45x annual wage.
	z := clamp(rng.NormFloat64(), -2.5, 2.5)
	mult := clamp(0.45*math.Exp(0.65*z), 0.05, 3.0)
	scaledBps := int64(math.Round(mult * 10_000))
	amt, mErr := kernel.MulDiv(annualWage, scaledBps, 10_000)
	if mErr != nil || amt < 0 {
		amt = medianMonthlyWage
	}
	return StartingWealthResult{Amount: amt, Tier: WealthTierMiddle}
}

// ComputeOdds computes a deterministic, fully transparent probability breakdown clamped to [0.05, 0.95].
func ComputeOdds(baseRate float64, factors []OddsFactor) OddsResult {
	sum := baseRate
	copied := make([]OddsFactor, 0, len(factors))
	for _, f := range factors {
		if math.IsNaN(f.Delta) || math.IsInf(f.Delta, 0) {
			continue
		}
		sum += f.Delta
		copied = append(copied, f)
	}
	return OddsResult{
		BaseRate:  clamp(baseRate, 0.0, 1.0),
		Factors:   copied,
		FinalOdds: clamp(sum, 0.05, 0.95),
	}
}

// invNormalCDF computes the standard normal quantile Phi^{-1}(p) using Peter Acklam's rational approximation
// (relative error < 1.15e-9 across (0, 1)).
func invNormalCDF(p float64) float64 {
	p = clamp(p, 1e-9, 1.0-1e-9)
	const (
		a1 = -3.969683028665376e+01
		a2 = 2.209460984245205e+02
		a3 = -2.759285104469687e+02
		a4 = 1.383577518672690e+02
		a5 = -3.066479806614716e+01
		a6 = 2.506628277459239e+00

		b1 = -5.447609879822406e+01
		b2 = 1.615858368580409e+02
		b3 = -1.556989798598866e+02
		b4 = 6.680131188771972e+01
		b5 = -1.328068155288572e+01

		c1 = -7.784894002430293e-03
		c2 = -3.223964580411365e-01
		c3 = -2.400758277161838e+00
		c4 = -2.549732539343734e+00
		c5 = 4.374664141464968e+00
		c6 = 2.938163982698783e+00

		d1 = 7.784695709041462e-03
		d2 = 3.224671290700398e-01
		d3 = 2.445134137142996e+00
		d4 = 3.754408661907416e+00

		pLow  = 0.02425
		pHigh = 1.0 - pLow
	)

	if p < pLow {
		q := math.Sqrt(-2.0 * math.Log(p))
		return (((((c1*q+c2)*q+c3)*q+c4)*q+c5)*q + c6) / ((((d1*q+d2)*q+d3)*q+d4)*q + 1.0)
	}
	if p <= pHigh {
		q := p - 0.5
		r := q * q
		return (((((a1*r+a2)*r+a3)*r+a4)*r+a5)*r + a6) * q / (((((b1*r+b2)*r+b3)*r+b4)*r+b5)*r + 1.0)
	}
	q := math.Sqrt(-2.0 * math.Log(1.0-p))
	return -(((((c1*q+c2)*q+c3)*q+c4)*q+c5)*q + c6) / ((((d1*q+d2)*q+d3)*q+d4)*q + 1.0)
}

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxAmount(a, b kernel.Amount) kernel.Amount {
	if a > b {
		return a
	}
	return b
}
