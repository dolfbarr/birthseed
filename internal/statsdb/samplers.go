package statsdb

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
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
//
// Deprecated: Use modern.ComputeLogOdds for pure log-odds probability composition.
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

// FamilyWealthClass represents the 5-tier socioeconomic birth household class (v0.10.2).
type FamilyWealthClass string

const (
	FamilyWealthExtremePoverty FamilyWealthClass = "extreme_poverty"
	FamilyWealthWorkingClass   FamilyWealthClass = "working_class"
	FamilyWealthMiddleClass    FamilyWealthClass = "middle_class"
	FamilyWealthAffluent       FamilyWealthClass = "affluent"
	FamilyWealthUltraWealthy   FamilyWealthClass = "ultra_wealthy"
)

// IsValidFamilyWealthClass reports whether class is one of the 5 canonical birth family tiers.
func IsValidFamilyWealthClass(class string) bool {
	switch FamilyWealthClass(class) {
	case FamilyWealthExtremePoverty, FamilyWealthWorkingClass, FamilyWealthMiddleClass, FamilyWealthAffluent, FamilyWealthUltraWealthy:
		return true
	default:
		return false
	}
}

// FamilyWealthInput configures closed-form 5-tier global birth household sampling.
type FamilyWealthInput struct {
	ISO3              string
	MedianMonthlyWage kernel.Amount
	AnnualWage        kernel.Amount
	GDPPerCapitaUSD   float64
	WealthGini        float64
	WealthParetoAlpha float64
	ChildLabourRate   float64
}

// FamilyWealthSample holds the deterministic sampled birth household net worth, split, and optional trust fund.
type FamilyWealthSample struct {
	Class            FamilyWealthClass
	CombinedNW       kernel.Amount
	CashShare        float64
	BondShare        float64
	EquityShare      float64
	HomeShare        float64
	LifestyleTier    string
	HasTrustFund     bool
	TrustPrincipal   kernel.Amount
	TrustUnlockAge   int
	TrustStipulation string
}

var paretoAlphaByISO = map[string]float64{
	"USA": 1.50,
	"DEU": 1.48,
	"GBR": 1.52,
	"FRA": 1.62,
	"ITA": 1.72,
	"ESP": 1.74,
	"CHE": 1.45,
	"SWE": 1.38,
	"JPN": 1.95,
	"SGP": 1.52,
	"CHN": 1.54,
	"IND": 1.44,
	"RUS": 1.32,
	"BRA": 1.38,
	"ZAF": 1.30,
	"TUR": 1.46,
	"NGA": 1.42,
}

// DeriveWealthParetoAlpha returns Vermeulen (2018) / WID Pareto tail index or Gini fallback clamped to [1.25, 2.35].
func DeriveWealthParetoAlpha(iso3 string, wealthGini float64) float64 {
	if a, ok := paretoAlphaByISO[strings.ToUpper(strings.TrimSpace(iso3))]; ok {
		return a
	}
	return clamp(2.45-(wealthGini-0.45)*2.15, 1.25, 2.35)
}

func wealthDevIndex(gdpPerCapitaUSD float64) float64 {
	return clamp((math.Log10(math.Max(gdpPerCapitaUSD, 300.0))-2.60)/2.18, 0.0, 1.0)
}

// FamilyWealthClassProbs computes exact closed-form probabilities summing to 1.0 across
// [extreme_poverty, working_class, middle_class, affluent, ultra_wealthy].
func FamilyWealthClassProbs(in FamilyWealthInput) [5]float64 {
	alpha := in.WealthParetoAlpha
	if alpha <= 0 {
		alpha = DeriveWealthParetoAlpha(in.ISO3, in.WealthGini)
	}
	alpha = clamp(alpha, 1.25, 2.35)
	d := wealthDevIndex(in.GDPPerCapitaUSD)
	childLab := clamp(in.ChildLabourRate, 0.0, 0.65)
	gini := clamp(in.WealthGini, 0.35, 0.95)

	pExt := clamp(0.01+0.52*math.Pow(1.0-d, 2.2)+0.38*childLab+math.Max(0, gini-0.78)*0.12, 0.010, 0.620)
	pUltra := clamp((0.005+(2.20-alpha)*0.011)*(0.55+0.45*d), 0.004, 0.016)
	pAff := clamp((0.055+0.055*d)*clamp(1.0+(2.0-alpha)*0.25, 0.85, 1.20), 0.045, 0.125)
	rem := math.Max(0.0, 1.0-pExt-pAff-pUltra)
	sMid := clamp(0.28+0.34*d-math.Max(0, gini-0.70)*0.55, 0.18, 0.65)
	pMid := rem * sMid
	pWork := rem - pMid
	return [5]float64{pExt, pWork, pMid, pAff, pUltra}
}

// SampleFamilyWealth samples one of 5 family socioeconomic tiers deterministically and populates balance-sheet allocations.
func SampleFamilyWealth(rng *kernel.RNG, in FamilyWealthInput) FamilyWealthSample {
	probs := FamilyWealthClassProbs(in)
	classes := [5]FamilyWealthClass{
		FamilyWealthExtremePoverty,
		FamilyWealthWorkingClass,
		FamilyWealthMiddleClass,
		FamilyWealthAffluent,
		FamilyWealthUltraWealthy,
	}
	u := rng.Float64()
	cum := 0.0
	chosen := FamilyWealthMiddleClass
	for i, p := range probs {
		cum += p
		if u <= cum || i == len(probs)-1 {
			chosen = classes[i]
			break
		}
	}
	return SampleFamilyWealthForClass(rng, chosen, in)
}

// SampleFamilyWealthForClass generates deterministic household wealth, portfolio splits, and trust endowment for a fixed class.
func SampleFamilyWealthForClass(rng *kernel.RNG, class FamilyWealthClass, in FamilyWealthInput) FamilyWealthSample {
	annualWage := in.AnnualWage
	if annualWage <= 0 && in.MedianMonthlyWage > 0 {
		if aw, err := kernel.MulDiv(in.MedianMonthlyWage, 12, 1); err == nil && aw > 0 {
			annualWage = aw
		} else {
			annualWage = in.MedianMonthlyWage
		}
	}
	alpha := in.WealthParetoAlpha
	if alpha <= 0 {
		alpha = DeriveWealthParetoAlpha(in.ISO3, in.WealthGini)
	}
	alpha = clamp(alpha, 1.25, 2.35)
	d := wealthDevIndex(in.GDPPerCapitaUSD)

	out := FamilyWealthSample{Class: class, LifestyleTier: "modest", CashShare: 1.0}
	var mult float64
	switch class {
	case FamilyWealthExtremePoverty:
		mult = clamp(0.02+rng.Float64()*0.13, 0.02, 0.15)
		out.CashShare = 1.0
		out.LifestyleTier = "frugal"
	case FamilyWealthWorkingClass:
		z := clamp(rng.NormFloat64(), -2.5, 2.5)
		mult = clamp(0.48*math.Exp(0.55*z), 0.15, 1.20)
		if mult < 0.40 {
			out.CashShare = 1.0
		} else {
			out.CashShare, out.BondShare = 0.70, 0.30
		}
		if mult < 0.50 {
			out.LifestyleTier = "frugal"
		} else {
			out.LifestyleTier = "modest"
		}
	case FamilyWealthMiddleClass:
		z := clamp(rng.NormFloat64(), -2.5, 2.5)
		mult = clamp(2.40*math.Exp(0.45*z), 1.20, 5.50)
		if mult >= 2.50 {
			out.CashShare, out.BondShare, out.EquityShare, out.HomeShare = 0.35, 0.25, 0.15, 0.25
		} else {
			out.CashShare, out.BondShare, out.EquityShare = 0.40, 0.35, 0.25
		}
		out.LifestyleTier = "modest"
	case FamilyWealthAffluent:
		z := clamp(rng.NormFloat64(), -2.5, 2.5)
		mult = clamp(13.5*math.Exp(0.50*z), 6.0, 35.0)
		out.CashShare, out.BondShare, out.EquityShare, out.HomeShare = 0.22, 0.20, 0.38, 0.20
		out.LifestyleTier = "comfortable"
	case FamilyWealthUltraWealthy:
		tailU := clamp(rng.Float64(), 1e-6, 0.999999)
		mult = clamp(35.0*math.Pow(tailU, -1.0/alpha), 35.0, 450.0)
		out.CashShare, out.BondShare, out.EquityShare, out.HomeShare = 0.15, 0.20, 0.50, 0.15
		out.LifestyleTier = "luxury"
	default:
		out.Class = FamilyWealthMiddleClass
		mult = 2.40
		out.CashShare, out.BondShare, out.EquityShare = 0.40, 0.35, 0.25
	}

	if annualWage > 0 {
		nw, err := kernel.MulDiv(annualWage, int64(math.Round(mult*10_000)), 10_000)
		if err == nil && nw > 0 {
			out.CombinedNW = nw
		} else {
			out.CombinedNW = annualWage
		}
	}

	// Trust Fund carve-out exclusively for top wealth tiers (~1.8% US population incidence).
	var trustProb, minMult, maxMult, carveCap float64
	switch out.Class {
	case FamilyWealthAffluent:
		trustProb = 0.08 * (0.50 + 0.50*d)
		minMult, maxMult, carveCap = 1.0, 4.0, 0.20
	case FamilyWealthUltraWealthy:
		trustProb = 0.65 * (0.70 + 0.30*d)
		minMult, maxMult, carveCap = 5.0, 45.0, 0.25
	default:
	}
	if trustProb > 0 && out.CombinedNW > 0 && rng.Float64() < trustProb {
		out.HasTrustFund = true
		tMult := minMult * math.Pow(maxMult/minMult, rng.Float64())
		rawPrincipal, _ := kernel.MulDiv(annualWage, int64(math.Round(tMult*10_000)), 10_000)
		maxPrincipal, _ := kernel.MulDiv(out.CombinedNW, int64(math.Round(carveCap*10_000)), 10_000)
		if rawPrincipal > maxPrincipal {
			rawPrincipal = maxPrincipal
		}
		if rawPrincipal < 100 {
			rawPrincipal = 0
			out.HasTrustFund = false
		}
		out.TrustPrincipal = rawPrincipal
		uAge := rng.Float64()
		if out.Class == FamilyWealthUltraWealthy {
			switch {
			case uAge < 0.15:
				out.TrustUnlockAge = 18
			case uAge < 0.50:
				out.TrustUnlockAge = 21
			default:
				out.TrustUnlockAge = 25
			}
		} else {
			switch {
			case uAge < 0.30:
				out.TrustUnlockAge = 18
			case uAge < 0.70:
				out.TrustUnlockAge = 21
			default:
				out.TrustUnlockAge = 25
			}
		}
		uStip := rng.Float64()
		switch {
		case uStip < 0.45:
			out.TrustStipulation = "none"
		case uStip < 0.75:
			out.TrustStipulation = "bachelors_degree"
		default:
			out.TrustStipulation = "clean_record"
		}
	}
	return out
}

// InferFamilyWealthClassFromCash aligns custom Sandbox cash launches with coherent parental background tiers.
func InferFamilyWealthClassFromCash(cashLocal, annualWage kernel.Amount) FamilyWealthClass {
	if annualWage <= 0 || cashLocal < 0 {
		return FamilyWealthMiddleClass
	}
	ratio := float64(cashLocal) / float64(annualWage)
	switch {
	case ratio < 0.15:
		return FamilyWealthExtremePoverty
	case ratio < 1.20:
		return FamilyWealthWorkingClass
	case ratio < 6.0:
		return FamilyWealthMiddleClass
	case ratio < 35.0:
		return FamilyWealthAffluent
	default:
		return FamilyWealthUltraWealthy
	}
}

// LegacyWealthTierForClass maps the 5-tier family class onto the legacy 3-tier bottom/middle/top key.
func LegacyWealthTierForClass(class FamilyWealthClass) WealthTier {
	switch class {
	case FamilyWealthExtremePoverty, FamilyWealthWorkingClass:
		return WealthTierBottom
	case FamilyWealthAffluent, FamilyWealthUltraWealthy:
		return WealthTierTop
	default:
		return WealthTierMiddle
	}
}
