package modern

import "math"

// LogOddsFactor represents one empirical log-odds contribution in ComputeLogOdds.
type LogOddsFactor struct {
	LabelKey     string
	LogOddsDelta float64
}

// LogOddsContribution records the exact marginal probability effect of one factor.
type LogOddsContribution struct {
	LabelKey string
	Delta    float64
}

// LogOddsResult stores base probability, clamped final probability, and marginal factor deltas.
type LogOddsResult struct {
	BaseRate  float64
	FinalOdds float64
	Factors   []LogOddsContribution
}

// AnnualToTickHazard converts an annualized hazard pAnnual into an atomic per-tick
// transition probability: 1 - (1 - pAnnual)^(1 / ticksPerYear).
func AnnualToTickHazard(pAnnual float64, ticksPerYear int64) float64 {
	if ticksPerYear <= 0 || math.IsNaN(pAnnual) || pAnnual <= 0 {
		return 0
	}
	if pAnnual >= 1.0 {
		return 1.0
	}
	p := 1.0 - math.Pow(1.0-pAnnual, 1.0/float64(ticksPerYear))
	if p < 0 {
		return 0
	}
	if p > 1 {
		return 1
	}
	return p
}

func sigmoid(x float64) float64 {
	if x >= 40 {
		return 1.0
	}
	if x <= -40 {
		return 0.0
	}
	return 1.0 / (1.0 + math.Exp(-x))
}

func clampLogOddsBounds(minP, maxP float64) (float64, float64) {
	if math.IsNaN(minP) || minP < 0 {
		minP = 0
	}
	if math.IsNaN(maxP) || maxP > 1 {
		maxP = 1
	}
	if maxP < minP {
		maxP = minP
	}
	return minP, maxP
}

// ComputeLogOddsProb evaluates clamped probability in log-odds space without slice allocations.
func ComputeLogOddsProb(baseRate float64, factors []LogOddsFactor, minP, maxP float64) float64 {
	minP, maxP = clampLogOddsBounds(minP, maxP)
	b := clampApt(baseRate, 1e-6, 1.0-1e-6)
	eta := math.Log(b / (1.0 - b))
	for _, f := range factors {
		if math.IsNaN(f.LogOddsDelta) || math.IsInf(f.LogOddsDelta, 0) {
			continue
		}
		eta += f.LogOddsDelta
	}
	return clampApt(sigmoid(eta), minP, maxP)
}

// ComputeLogOdds evaluates probability in log-odds space:
// p = clamp(sigmoid(logit(baseRate) + sum(beta_i)), minP, maxP),
// returning exact marginal probability deltas sigmoid(eta) - sigmoid(eta - beta_i).
func ComputeLogOdds(baseRate float64, factors []LogOddsFactor, minP, maxP float64) LogOddsResult {
	minP, maxP = clampLogOddsBounds(minP, maxP)
	b := clampApt(baseRate, 1e-6, 1.0-1e-6)
	eta0 := math.Log(b / (1.0 - b))

	sumBeta := 0.0
	valid := make([]LogOddsFactor, 0, len(factors))
	for _, f := range factors {
		if math.IsNaN(f.LogOddsDelta) || math.IsInf(f.LogOddsDelta, 0) {
			continue
		}
		sumBeta += f.LogOddsDelta
		valid = append(valid, f)
	}

	eta := eta0 + sumBeta
	pFull := sigmoid(eta)
	contribs := make([]LogOddsContribution, 0, len(valid))
	for _, f := range valid {
		delta := pFull - sigmoid(eta-f.LogOddsDelta)
		contribs = append(contribs, LogOddsContribution{
			LabelKey: f.LabelKey,
			Delta:    delta,
		})
	}
	return LogOddsResult{
		BaseRate:  b,
		FinalOdds: clampApt(pFull, minP, maxP),
		Factors:   contribs,
	}
}
