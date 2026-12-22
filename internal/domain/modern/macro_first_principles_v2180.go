package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// =============================================================================
// 1. Historical Macro & Market Return Regimes (1960 / 1980 / 2000 -> 2026+) [H2]
// =============================================================================

// HistoricalRegimeOverlay describes decade-anchored empirical macro & equity overlays
// for historical birth eras (1960, 1980, 2000) blending smoothly to 0 past 2026.
type HistoricalRegimeOverlay struct {
	GDPAnnualDelta    float64 // additive annual real GDP drift
	CPIAnnualDelta    float64 // additive annual inflation drift
	RateAnnualDelta   float64 // additive policy rate bias
	EquityAnnualDelta float64 // additive annual equity risk-return drift
	VolatilityMult    float64 // multiplicative equity volatility factor (1.0 = neutral)
	RegimeTag         string
}

// HistoricalMacroOverlay returns the decade-anchored historical overlay for calendarYear.
// Only active when startYear < 2026; tapers linearly to neutral over 2026–2028 so post-2026
// timelines blend seamlessly into the stochastic macro engine.
func HistoricalMacroOverlay(calendarYear, startYear int) HistoricalRegimeOverlay {
	if startYear >= 2026 || calendarYear >= 2029 {
		return HistoricalRegimeOverlay{VolatilityMult: 1.0}
	}
	var ov HistoricalRegimeOverlay
	switch {
	case calendarYear < 1970:
		// 1960s Post-war Golden Age expansion
		ov = HistoricalRegimeOverlay{
			GDPAnnualDelta: +0.012, CPIAnnualDelta: -0.004, RateAnnualDelta: -0.005,
			EquityAnnualDelta: +0.018, VolatilityMult: 0.90, RegimeTag: "1960s_expansion",
		}
	case calendarYear >= 1970 && calendarYear <= 1979:
		// 1970s Oil shocks & stagflation
		ov = HistoricalRegimeOverlay{
			GDPAnnualDelta: -0.010, CPIAnnualDelta: +0.055, RateAnnualDelta: +0.025,
			EquityAnnualDelta: -0.022, VolatilityMult: 1.25, RegimeTag: "1970s_stagflation",
		}
	case calendarYear >= 1980 && calendarYear <= 1982:
		// 1980–82 Volcker disinflation shock
		ov = HistoricalRegimeOverlay{
			GDPAnnualDelta: -0.020, CPIAnnualDelta: +0.035, RateAnnualDelta: +0.065,
			EquityAnnualDelta: -0.015, VolatilityMult: 1.35, RegimeTag: "1980_volcker",
		}
	case calendarYear >= 1983 && calendarYear <= 1989:
		// Late 1980s disinflation & expansion
		ov = HistoricalRegimeOverlay{
			GDPAnnualDelta: +0.008, CPIAnnualDelta: +0.005, RateAnnualDelta: +0.015,
			EquityAnnualDelta: +0.030, VolatilityMult: 1.10, RegimeTag: "1980s_disinflation",
		}
	case calendarYear >= 1990 && calendarYear <= 1999:
		// 1990s bull market & EM crises
		ov = HistoricalRegimeOverlay{
			GDPAnnualDelta: +0.006, CPIAnnualDelta: -0.003, RateAnnualDelta: +0.005,
			EquityAnnualDelta: +0.038, VolatilityMult: 1.05, RegimeTag: "1990s_bull_em",
		}
	case calendarYear >= 2000 && calendarYear <= 2002:
		// 2000–02 Dot-com bust
		ov = HistoricalRegimeOverlay{
			GDPAnnualDelta: -0.008, CPIAnnualDelta: -0.002, RateAnnualDelta: -0.010,
			EquityAnnualDelta: -0.085, VolatilityMult: 1.45, RegimeTag: "2000_dotcom",
		}
	case calendarYear >= 2003 && calendarYear <= 2007:
		// Mid-2000s credit expansion
		ov = HistoricalRegimeOverlay{
			GDPAnnualDelta: +0.007, CPIAnnualDelta: +0.002, RateAnnualDelta: 0.0,
			EquityAnnualDelta: +0.025, VolatilityMult: 0.92, RegimeTag: "2003_credit_boom",
		}
	case calendarYear >= 2008 && calendarYear <= 2009:
		// 2008–09 Global Financial Crisis
		ov = HistoricalRegimeOverlay{
			GDPAnnualDelta: -0.032, CPIAnnualDelta: -0.012, RateAnnualDelta: -0.025,
			EquityAnnualDelta: -0.110, VolatilityMult: 1.85, RegimeTag: "2008_gfc",
		}
	case calendarYear >= 2010 && calendarYear <= 2019:
		// 2010s ZIRP / low-inflation secular bull
		ov = HistoricalRegimeOverlay{
			GDPAnnualDelta: +0.002, CPIAnnualDelta: -0.007, RateAnnualDelta: -0.018,
			EquityAnnualDelta: +0.032, VolatilityMult: 0.88, RegimeTag: "2010s_zirp",
		}
	case calendarYear >= 2020 && calendarYear <= 2023:
		// 2020–23 Pandemic & global inflation wave
		ov = HistoricalRegimeOverlay{
			GDPAnnualDelta: -0.004, CPIAnnualDelta: +0.036, RateAnnualDelta: +0.018,
			EquityAnnualDelta: +0.012, VolatilityMult: 1.40, RegimeTag: "2020_inflation_wave",
		}
	default:
		// 2024–2028 smooth taper into stochastic 2026+ regime
		ov = HistoricalRegimeOverlay{
			GDPAnnualDelta: +0.001, CPIAnnualDelta: +0.006, RateAnnualDelta: +0.004,
			EquityAnnualDelta: +0.005, VolatilityMult: 1.05, RegimeTag: "2024_transition",
		}
	}
	if calendarYear >= 2026 {
		// Smooth linear blend to neutral across 2026 (0.67), 2027 (0.33), 2028 (0.0)
		w := clampFloat(float64(2028-calendarYear)/3.0, 0.0, 1.0)
		ov.GDPAnnualDelta *= w
		ov.CPIAnnualDelta *= w
		ov.RateAnnualDelta *= w
		ov.EquityAnnualDelta *= w
		ov.VolatilityMult = 1.0 + (ov.VolatilityMult-1.0)*w
	}
	return ov
}

// =============================================================================
// 2. 8×8 Leontief Input-Output Sector Matrix (L = (I - A)^-1, rho(A) <= 0.65) [H5]
// =============================================================================

// CanonicalSectorOrder defines the fixed deterministic 8-sector order for the Leontief I-O matrix.
var CanonicalSectorOrder = [8]string{
	"tech",        // 0
	"energy",      // 1
	"finance",     // 2
	"real_estate", // 3
	"consumer",    // 4
	"defense",     // 5
	"healthcare",  // 6
	"legal",       // 7
}

// DefaultLeontiefA is the empirical 8×8 technical coefficients matrix A (BEA / OECD ICIO aggregated).
// Row i, Col j = intermediate input from sector i required per unit output of sector j.
// Column sums <= 0.48 guarantee spectral radius rho(A) <= 0.48 << 0.65 (Hawkins-Simon productive matrix).
var DefaultLeontiefA = [8][8]float64{
	// tech  engy  fin   re    cons  def   hlth  legl
	{0.14, 0.04, 0.12, 0.04, 0.06, 0.15, 0.08, 0.10}, // tech inputs
	{0.05, 0.16, 0.02, 0.06, 0.09, 0.08, 0.04, 0.02}, // energy inputs
	{0.06, 0.06, 0.14, 0.14, 0.06, 0.05, 0.05, 0.08}, // finance inputs
	{0.04, 0.02, 0.05, 0.08, 0.08, 0.02, 0.05, 0.06}, // real_estate inputs
	{0.03, 0.02, 0.02, 0.03, 0.10, 0.03, 0.05, 0.02}, // consumer inputs
	{0.02, 0.01, 0.00, 0.00, 0.00, 0.10, 0.01, 0.01}, // defense inputs
	{0.01, 0.01, 0.01, 0.01, 0.02, 0.01, 0.08, 0.01}, // healthcare inputs
	{0.04, 0.03, 0.06, 0.05, 0.03, 0.04, 0.04, 0.08}, // legal inputs
}

var precomputedLeontiefInv = MustInvertLeontief(DefaultLeontiefA)

// SectorIndex returns 0..7 for a canonical sector ID or -1 if unknown.
func SectorIndex(sectorID string) int {
	for i, s := range CanonicalSectorOrder {
		if s == sectorID {
			return i
		}
	}
	return -1
}

// LeontiefSpectralRadiusUpperBound computes the induced L1 norm (max column sum) upper bound for rho(A).
func LeontiefSpectralRadiusUpperBound(a [8][8]float64) float64 {
	maxCol := 0.0
	for j := range 8 {
		sum := 0.0
		for i := range 8 {
			sum += math.Abs(a[i][j])
		}
		if sum > maxCol {
			maxCol = sum
		}
	}
	return maxCol
}

// MustInvertLeontief computes the Leontief inverse L = (I - A)^-1 via Gauss-Jordan elimination.
// Falls back to identity if singular.
func MustInvertLeontief(a [8][8]float64) [8][8]float64 {
	var aug [8][16]float64
	for i := range 8 {
		for j := range 8 {
			if i == j {
				aug[i][j] = 1.0 - a[i][j]
			} else {
				aug[i][j] = -a[i][j]
			}
		}
		aug[i][8+i] = 1.0
	}
	for col := range 8 {
		pivot := col
		for r := col + 1; r < 8; r++ {
			if math.Abs(aug[r][col]) > math.Abs(aug[pivot][col]) {
				pivot = r
			}
		}
		if math.Abs(aug[pivot][col]) < 1e-12 {
			var id [8][8]float64
			for i := range 8 {
				id[i][i] = 1.0
			}
			return id
		}
		if pivot != col {
			aug[col], aug[pivot] = aug[pivot], aug[col]
		}
		div := aug[col][col]
		for k := col; k < 16; k++ {
			aug[col][k] /= div
		}
		for r := range 8 {
			if r == col {
				continue
			}
			factor := aug[r][col]
			if factor == 0 {
				continue
			}
			for k := col; k < 16; k++ {
				aug[r][k] -= factor * aug[col][k]
			}
		}
	}
	var inv [8][8]float64
	for i := range 8 {
		for j := range 8 {
			inv[i][j] = aug[i][8+j]
		}
	}
	return inv
}

// LeontiefInverse returns the precomputed 8×8 Leontief inverse L = (I - A)^-1.
func LeontiefInverse() [8][8]float64 {
	return precomputedLeontiefInv
}

// PropagateLeontiefSectorShocks multiplies L = (I - A)^-1 by a final-demand/supply shock vector d[8]
// (energy shock, tariffs, TechWave boosts, housing boom/bust) and returns bounded sector output multipliers in [-0.25, +0.25].
func PropagateLeontiefSectorShocks(
	hasEnergy, isEnergyExporter, hasTradeWar, hasCreditCrisis, hasHousingBoom, hasHousingBust bool,
	tariffDrag float64,
	techWaveBoosts [8]float64,
) [8]float64 {
	var d [8]float64
	for i := range 8 {
		d[i] = techWaveBoosts[i]
	}
	if hasEnergy {
		if isEnergyExporter {
			d[1] += 0.045 // energy exporter output boom
		} else {
			d[1] -= 0.040 // imported energy cost shock
		}
		d[4] -= 0.015 // consumer cost squeeze
	}
	if hasTradeWar || tariffDrag > 0 {
		t := tariffDrag
		if hasTradeWar && t < 0.02 {
			t = 0.02
		}
		d[0] -= t * 0.60 // tech supply chain friction
		d[4] -= t * 0.80 // consumer goods
		d[5] += t * 0.45 // defense re-shoring
	}
	if hasCreditCrisis {
		d[2] -= 0.055 // finance contraction
		d[3] -= 0.045 // real_estate freeze
	}
	if hasHousingBoom {
		d[3] += 0.035
	}
	if hasHousingBust {
		d[3] -= 0.045
	}
	var out [8]float64
	for i := range 8 {
		sum := 0.0
		for j := range 8 {
			sum += precomputedLeontiefInv[i][j] * d[j]
		}
		out[i] = clampFloat(sum, -0.20, 0.20)
	}
	return out
}

// =============================================================================
// 3. Mortensen–Pissarides (1994) DMP Labor Matching [H5]
// =============================================================================

// DMPLaborMetrics captures state-derived labor market tightness and matching probabilities.
type DMPLaborMetrics struct {
	Tightness      float64 // theta = V/U in [0.25, 3.00]
	JobFindingRate float64 // f(theta) = kappa * theta^(1-alpha), monthly matching probability [0.06, 0.55]
	VacancyFill    float64 // q(theta) = kappa * theta^(-alpha), monthly vacancy fill probability [0.10, 0.85]
	NashWageMult   float64 // Nash bargaining wage pressure multiplier [0.88, 1.15]
}

// ComputeDMPLaborMetrics computes Mortensen–Pissarides (1994) matching metrics from unemployment,
// natural unemployment, GDP growth, and prior tightness (alpha = 0.50 Cobb-Douglas matching elasticity).
func ComputeDMPLaborMetrics(unemp, naturalUnemp, gdpGrowth, prevTightness float64) DMPLaborMetrics {
	if naturalUnemp <= 0.01 {
		naturalUnemp = 0.05
	}
	if unemp <= 0.01 {
		unemp = 0.01
	}
	// Beveridge curve equilibrium target tightness: theta* = (u_nat / u)^1.35 * (1 + 4*gdpGrowth)
	targetTheta := math.Pow(naturalUnemp/unemp, 1.35) * (1.0 + clampFloat(gdpGrowth*4.0, -0.25, 0.25))
	targetTheta = clampFloat(targetTheta, 0.25, 3.00)
	theta := targetTheta
	if prevTightness > 0 {
		theta = clampFloat(0.70*prevTightness+0.30*targetTheta, 0.25, 3.00)
	}
	const alpha = 0.50
	const kappa = 0.22
	fTheta := clampFloat(kappa*math.Pow(theta, 1.0-alpha), 0.06, 0.55)
	qTheta := clampFloat(kappa*math.Pow(theta, -alpha)*1.8, 0.10, 0.85)
	// Nash bargaining wage curve: higher tightness shifts surplus toward workers.
	nashMult := clampFloat(1.0+0.07*math.Log(theta), 0.88, 1.15)
	return DMPLaborMetrics{
		Tightness:      theta,
		JobFindingRate: fTheta,
		VacancyFill:    qTheta,
		NashWageMult:   nashMult,
	}
}

// =============================================================================
// 4. Poterba (1984) User-Cost Housing, Vacancy, Distressed Discount & Weibull Wear [H5]
// =============================================================================

// ComputePoterbaUserCost returns Poterba (1984) annual owner user cost of housing u_t >= 0.025:
// u_t = max(0.025, realRate + propTaxRate + maintRate + riskPremium - expectedAppreciation).
func ComputePoterbaUserCost(realRate, propTaxRate, maintRate, riskPremium, expectedApprec float64) float64 {
	u := realRate + propTaxRate + maintRate + riskPremium - expectedApprec
	return clampFloat(u, 0.025, 0.16)
}

// ComputeTobinsQNewStarts computes monthly housing pipeline starts from Price/Cost ratio (Tobin's q)
// and vacancy slack. Returns new units queued into the 18-month construction pipeline.
func ComputeTobinsQNewStarts(propertyIndex, cpiIndex, vacancyRate float64, cityPop int64) int64 {
	if cpiIndex <= 0 {
		cpiIndex = 1.0
	}
	if propertyIndex <= 0 {
		propertyIndex = 1.0
	}
	tobinsQ := propertyIndex / cpiIndex
	vacAdj := clampFloat(1.0-(vacancyRate-0.06)*6.0, 0.25, 1.60)
	// Baseline natural replacement ~0.12% of population per year -> 0.0001/mo.
	baseMonthly := math.Max(10.0, float64(cityPop)*0.0001)
	starts := baseMonthly * clampFloat(tobinsQ, 0.40, 2.20) * vacAdj
	return int64(math.Round(starts))
}

// UpdateCityHousingVacancy updates endogenous per-city HousingVacancyRate from unemployment,
// population growth, and completed 18-month Tobin's-q construction units (V2230 §2.6 / H5).
func UpdateCityHousingVacancy(prevVacancy, unemp, naturalUnemp, gdpGrowth float64, completedUnits, cityPop int64) float64 {
	if prevVacancy <= 0 {
		prevVacancy = 0.06
	}
	supplyRatio := 0.0
	if cityPop > 0 && completedUnits > 0 {
		supplyRatio = float64(completedUnits) / math.Max(1.0, float64(cityPop)*0.0001)
	}
	// Excess supply raises vacancy; tightening labor / positive GDP lowers vacancy.
	unempGap := unemp - naturalUnemp
	delta := (supplyRatio-1.0)*0.004 + unempGap*0.08 - gdpGrowth*0.06
	// Mean revert gently toward natural structural vacancy ~6.0%.
	next := prevVacancy + 0.08*(0.06-prevVacancy) + delta
	return clampFloat(next, 0.015, 0.22)
}

// DistressedDiscountedPriceForCondition replaces the flat 75% distressed discount with a smooth
// condition-derived valuation haircut: at condition=38 it equals 75.0%, decreasing for worse shells
// and increasing smoothly for better-condition fixer-uppers, clamped to [0.58, 0.92].
func DistressedDiscountedPriceForCondition(marketPrice kernel.Amount, condition float64) kernel.Amount {
	if marketPrice <= 0 {
		return 0
	}
	cond := clampFloat(condition, 10.0, 95.0)
	mult := clampFloat(0.9856-0.38*(1.0-cond/100.0), 0.58, 0.92)
	return kernel.Amount(math.Round(float64(marketPrice) * mult))
}

// WeibullPropertyFailureProb replaces the discontinuous Condition < 50 step cliff with a smooth
// Weibull wear-out monthly hazard curve h(d) = base * (d / scale)^(k-1), where wear d = 100 - condition.
func WeibullPropertyFailureProb(condition float64, ageMonths int, crisisMult float64) float64 {
	wear := clampFloat(100.0-condition, 0.0, 100.0)
	if wear <= 2.0 {
		return 0.001
	}
	if crisisMult <= 0 {
		crisisMult = 1.0
	}
	// Shape k = 2.6 (increasing wear-out hazard), scale = 55.0 condition loss.
	ageFactor := 1.0 + clampFloat(float64(ageMonths)/360.0, 0.0, 0.50)
	h := 0.0025 * math.Pow(wear/45.0, 2.2) * ageFactor * crisisMult
	return clampFloat(h, 0.001, 0.14)
}

// =============================================================================
// 5. Smooth Finance (FICO, WACC DCF, NIT Welfare, Actuarial Insurance) & Cost Baskets [H5]
// =============================================================================

// ContinuousFICOScoreStep replaces step-bucket credit score changes with smooth mean reversion toward
// a state-derived target score driven by utilization, on-time payments, and credit history length.
func ContinuousFICOScoreStep(currentScore float64, utilization float64, onTimeLoans int, oldestLoanTicks kernel.Tick, hasDelinquency bool) float64 {
	if currentScore <= 0 {
		currentScore = 660
	}
	util := clampFloat(utilization, 0.0, 1.50)
	// Empirical FICO target: 775 base - 140*util^1.25 + tenure bonus (up to +65 by 24m) + active payment bonus
	tenureBonus := clampFloat(float64(oldestLoanTicks)/24.0, 0.0, 1.0) * 65.0
	payBonus := clampFloat(float64(onTimeLoans)*8.0, 0.0, 24.0)
	target := 775.0 - 140.0*math.Pow(util, 1.25) + tenureBonus + payBonus
	if hasDelinquency {
		target -= 120.0
	}
	target = clampFloat(target, 320.0, 850.0)
	// Smooth quarterly reversion toward target (faster upward step near prime ceiling when spotless).
	step := 0.22 * (target - currentScore)
	if onTimeLoans > 0 && !hasDelinquency && util <= 0.30 && target > currentScore && step < float64(onTimeLoans)*2.0 {
		step = math.Min(target-currentScore, float64(onTimeLoans)*2.0)
	}
	next := currentScore + step
	return clampFloat(next, 300.0, 850.0)
}

// SmoothCreditScoreRateSpread replaces 4 discrete FICO brackets with a continuous logistic/power risk spread.
func SmoothCreditScoreRateSpread(creditScore float64) float64 {
	score := clampFloat(creditScore, 300.0, 850.0)
	// At 780+: ~0.00%; at 700: ~0.65%; at 640: ~1.85%; at 560: ~4.0%; at 450: ~7.5%.
	norm := clampFloat((790.0-score)/340.0, 0.0, 1.45)
	return clampFloat(0.055*math.Pow(norm, 1.65), 0.0, 0.095)
}

// ComputeWACCDCFMultipleBps replaces the flat 4.0x private firm exit multiple with a live Gordon-growth
// WACC DCF multiple: EV/EBITDA = (1 - taxRate) * (1 - capexRate) / max(0.06, WACC - g), clamped to [2.2x, 12.0x].
func ComputeWACCDCFMultipleBps(fc FirmComponent, policyRate, cpi, gdpGrowth, creditSpread float64) int64 {
	baseBps := ArchetypeExitMultipleBps(fc)
	// Risk-free nominal proxy + ERP (5.5%) + small-firm illiquidity premium (3.5%) + credit spread
	rf := clampFloat(policyRate, 0.005, 0.20)
	wacc := rf + 0.055 + 0.035 + clampFloat(creditSpread, 0.0, 0.08)
	// Sustainable nominal long-run growth g = gdpGrowth + 0.5*cpi, capped strictly below wacc - 0.06
	g := clampFloat(gdpGrowth+0.5*cpi, -0.02, wacc-0.065)
	denom := math.Max(0.065, wacc-g)
	// Baseline WACC-g at 2026 neutral macro (rf=0.04, cpi=0.025, gdp=0.02, spread=0.01) is exactly 0.1075.
	macroFactor := clampFloat(0.1075/denom, 0.55, 1.65)
	multBps := int64(math.Round(float64(baseBps) * macroFactor))
	if multBps < 22_000 {
		multBps = 22_000 // 2.2x floor
	}
	if multBps > 120_000 {
		multBps = 120_000 // 12.0x ceiling
	}
	return multBps
}

// ComputeNITBasicAidMonthly implements a smooth Negative-Income-Tax withdrawal taper for BasicAid,
// eliminating the >100% phase-out cliff at 0.85x median wage (H5).
// Benefit tapers smoothly to 0 across [0, 0.85x] wage and [1.0x, 2.5x] liquid savings.
func ComputeNITBasicAidMonthly(baseBenefit, monthlyIncome, liquidBalance, scaledMedianWage kernel.Amount) kernel.Amount {
	if baseBenefit <= 0 || scaledMedianWage <= 0 {
		return 0
	}
	incRatio := float64(monthlyIncome) / float64(scaledMedianWage)
	// Smooth marginal withdrawal taper reaching 0 cleanly at 0.85x median wage (no >100% cliff!).
	incTaper := clampFloat(1.0-incRatio/0.85, 0.0, 1.0)
	// Smooth asset test taper between 1.0x and 2.5x median wage.
	balRatio := float64(liquidBalance) / float64(scaledMedianWage)
	assetTaper := 1.0
	if balRatio > 1.0 {
		assetTaper = clampFloat((2.5-balRatio)/1.5, 0.0, 1.0)
	}
	amt := kernel.Amount(math.Round(float64(baseBenefit) * incTaper * assetTaper))
	if amt < 0 {
		return 0
	}
	return amt
}

// ActuarialInsuranceQuotes holds state-derived monthly insurance premiums (v2.18.0 H5).
type ActuarialInsuranceQuotes struct {
	HomeRenterMonthly kernel.Amount
	HealthMonthly     kernel.Amount
	AutoMonthly       kernel.Amount
}

// ComputeActuarialInsuranceQuotes prices Home/Renter, Health, and Auto insurance from live
// 4-channel disaster probabilities, BuildingCodeResilience, age/chronic load, driver-age/vehicle risk,
// and country InsurancePenetration (ready for empirical road_mortality_per100k in v2.25.0).
func ComputeActuarialInsuranceQuotes(
	city CityComponent,
	cc CountryComponent,
	ageYears int,
	chronicCount int,
	hasMobilityImpairment bool,
	propertyValueLocal kernel.Amount,
	scaledMedianWage kernel.Amount,
	roadMortalityPer100K float64, // optional empirical hook (0 -> derives from GDP/income proxy)
) ActuarialInsuranceQuotes {
	// Insurance market depth factor: low penetration -> thinner pooling -> higher loading (up to +25%).
	pen := cc.InsurancePenetration
	if pen <= 0 {
		pen = 0.04
	}
	loading := clampFloat(1.28-pen*2.2, 1.05, 1.35)

	// 1. Home/Renter: sum of 4 disaster probabilities tempered by BuildingCodeResilience.
	disasterProb := city.SeismicAnnualProb + city.CycloneAnnualProb + city.FloodAnnualProb + city.DroughtHeatAnnualProb + city.WildfireAnnualProb
	resil := clampFloat(city.BuildingCodeResilience, 0.15, 0.95)
	annualHomeRate := clampFloat((0.0028+disasterProb*0.035*(1.15-0.65*resil))*loading, 0.0020, 0.025)
	insurableBase := propertyValueLocal
	if insurableBase <= 0 {
		insurableBase = scaledMedianWage * 18 // renter contents baseline
	}
	homeMonthly := kernel.Amount(math.Round(float64(insurableBase) * annualHomeRate / 12.0))

	// 2. Health: Gompertz age curve + chronic load + country OOP/illness risk.
	ageFactor := 0.65 + math.Pow(clampFloat(float64(ageYears-18)/55.0, 0.0, 1.3), 1.8)*1.95
	chronicFactor := 1.0 + float64(chronicCount)*0.22
	if hasMobilityImpairment {
		chronicFactor += 0.15
	}
	oop := cc.HealthcareOOPShare
	if oop <= 0 {
		oop = 0.25
	}
	healthMonthly := kernel.Amount(math.Round(float64(scaledMedianWage) * 0.045 * ageFactor * chronicFactor * (0.60 + 0.80*oop) * loading))

	// 3. Auto: U-shaped driver-age risk (young <25 & senior >72 pay higher) + road mortality proxy.
	driverRisk := 1.0
	if ageYears < 25 {
		driverRisk = 1.65 - float64(max(0, ageYears-16))*0.06
	} else if ageYears > 72 {
		driverRisk = 1.0 + float64(ageYears-72)*0.035
	}
	roadRisk := 1.0
	if roadMortalityPer100K > 0 {
		roadRisk = clampFloat(roadMortalityPer100K/10.0, 0.40, 2.50)
	} else if cc.GDPPerCapitaUSD > 0 {
		// Empirical inverse relation until v2.25.0 ingests exact WHO road_mortality_per100k.
		roadRisk = clampFloat(1.35-math.Log10(math.Max(500, cc.GDPPerCapitaUSD)/500.0)*0.30, 0.55, 1.65)
	}
	autoMonthly := kernel.Amount(math.Round(float64(scaledMedianWage) * 0.028 * driverRisk * roadRisk * loading))

	return ActuarialInsuranceQuotes{
		HomeRenterMonthly: homeMonthly,
		HealthMonthly:     healthMonthly,
		AutoMonthly:       autoMonthly,
	}
}

// =============================================================================
// 6. Engel's Law 4-Bucket Cost Baskets & OECD Equivalence Scale [H5]
// =============================================================================

// EngelBasketWeights represents income-tiered household spending shares summing to 1.0.
type EngelBasketWeights struct {
	Food      float64
	Energy    float64
	Transport float64
	Services  float64
}

// EngelWeightsForIncomeRatio computes Engel's Law 4-bucket weights from income / medianWage.
// Low-income households spend ~44% on food & ~16% on energy; affluent households shift toward services.
func EngelWeightsForIncomeRatio(incomeToMedian float64) EngelBasketWeights {
	r := clampFloat(incomeToMedian, 0.20, 6.0)
	// Log-linear Engel curve for food share: 0.44 at r=0.3 -> 0.24 at r=1.0 -> 0.12 at r=4.0.
	food := clampFloat(0.24-0.11*math.Log(r), 0.10, 0.46)
	energy := clampFloat(0.11-0.03*math.Log(r), 0.05, 0.18)
	transport := clampFloat(0.14+0.01*math.Log(r), 0.10, 0.18)
	services := clampFloat(1.0-food-energy-transport, 0.22, 0.72)
	// Renormalize to exact 1.0
	sum := food + energy + transport + services
	return EngelBasketWeights{
		Food:      food / sum,
		Energy:    energy / sum,
		Transport: transport / sum,
		Services:  services / sum,
	}
}

// ComputeEngelCostMultiplier returns the effective living-cost shock multiplier from the 4-bucket Engel basket.
func ComputeEngelCostMultiplier(w EngelBasketWeights, hasEnergyShock, hasTradeWar, hasGridResilient bool, transitStrikeActive bool) float64 {
	foodMult := 1.0
	energyMult := 1.0
	transportMult := 1.0
	servicesMult := 1.0
	if hasEnergyShock {
		if hasGridResilient {
			energyMult += 0.12
		} else {
			energyMult += 0.42
		}
		foodMult += 0.08
		transportMult += 0.14
	}
	if hasTradeWar {
		foodMult += 0.04
		servicesMult += 0.03
	}
	if transitStrikeActive {
		transportMult += 0.22
	}
	return w.Food*foodMult + w.Energy*energyMult + w.Transport*transportMult + w.Services*servicesMult
}

// OECDEquivalenceScale computes the OECD-modified household equivalence scale:
// 1.0 (first adult) + 0.5 * extraAdults + 0.3 * childrenUnder14 + 0.5 * children14Plus.
func OECDEquivalenceScale(extraAdults, childrenUnder14, children14Plus int) float64 {
	if extraAdults < 0 {
		extraAdults = 0
	}
	if childrenUnder14 < 0 {
		childrenUnder14 = 0
	}
	if children14Plus < 0 {
		children14Plus = 0
	}
	return 1.0 + 0.5*float64(extraAdults) + 0.3*float64(childrenUnder14) + 0.5*float64(children14Plus)
}

// SmoothChildUpkeepFraction replaces coarse 4-step age bands in stress.go with a smooth continuous
// age curve (infant care peak ~0.23 -> school trough ~0.155 -> teen peak ~0.215) modulated by lifestyle & CoL.
func SmoothChildUpkeepFraction(ageMonths int, lifestyleTier string, colMult float64) float64 {
	years := clampFloat(float64(ageMonths)/12.0, 0.0, 18.0)
	// Smooth quadratic U-curve anchored at infant 6m = 0.220, trough age 9 = 0.155, teen 17y = 0.213.
	base := 0.155 + (0.065/72.25)*(years-9.0)*(years-9.0)
	// Lifestyle elasticity (~0.40 pass-through so modest/frugal vs luxury scales smoothly without breaking balance).
	lifeMult := 1.0
	switch strings.ToLower(strings.TrimSpace(lifestyleTier)) {
	case LifestyleFrugal:
		lifeMult = 0.85
	case LifestyleModest:
		lifeMult = 1.00
	case LifestyleComfortable:
		lifeMult = 1.15
	case LifestyleLuxury:
		lifeMult = 1.32
	case LifestyleUltra:
		lifeMult = 1.50
	}
	if colMult <= 0 {
		colMult = 1.0
	}
	colFactor := clampFloat(0.70+0.30*colMult, 0.75, 1.45)
	return clampFloat(base*lifeMult*colFactor, 0.10, 0.42)
}

// DeriveHousingOverburdenRentPressure wires CountryComponent.HousingOverburdenRate (Eurostat/OECD)
// into local renter stress and displacement pressure.
func DeriveHousingOverburdenRentPressure(overburdenRate float64) float64 {
	if overburdenRate <= 0 {
		return 1.0
	}
	// Baseline ~0.12 -> 1.0x; high overburden (0.30+) -> up to 1.25x stress sensitivity.
	return clampFloat(0.90+overburdenRate*1.15, 0.90, 1.35)
}

// DerivePovertyRiskMultiplier wires CountryComponent.PovertyHeadcountRate (World Bank) into
// informal safety-net vulnerability and child/household distress risk.
func DerivePovertyRiskMultiplier(povertyHeadcountRate float64) float64 {
	if povertyHeadcountRate <= 0 {
		return 1.0
	}
	return clampFloat(0.92+povertyHeadcountRate*0.65, 0.92, 1.45)
}

// DeriveStrikeHazardMonthly wires CountryComponent.StrikeDaysPer1K (ILO) into monthly union/transit strike probability.
func DeriveStrikeHazardMonthly(strikeDaysPer1K float64, unionActive bool) float64 {
	base := clampFloat(strikeDaysPer1K/2500.0, 0.001, 0.045)
	if unionActive {
		base *= 1.65
	}
	return clampFloat(base, 0.001, 0.065)
}

// DeriveMarriageDivorceRateMults wires CountryComponent.CrudeMarriageRate & CrudeDivorceRate (UN)
// into bilateral NPC & player marriage/divorce propensities.
func DeriveMarriageDivorceRateMults(crudeMarriage, crudeDivorce float64) (marriageMult, divorceMult float64) {
	if crudeMarriage <= 0 {
		marriageMult = 1.0
	} else {
		// Global median ~5.5 per 1,000
		marriageMult = clampFloat(crudeMarriage/5.5, 0.60, 1.55)
	}
	if crudeDivorce <= 0 {
		divorceMult = 1.0
	} else {
		// Global median ~1.6 per 1,000
		divorceMult = clampFloat(crudeDivorce/1.6, 0.45, 1.75)
	}
	return marriageMult, divorceMult
}
