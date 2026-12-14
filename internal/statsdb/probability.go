package statsdb

import "birthseed/internal/domain/modern"

// LogOddsFactor aliases modern.LogOddsFactor to preserve DAG separation across packages.
type LogOddsFactor = modern.LogOddsFactor

// LogOddsContribution aliases modern.LogOddsContribution.
type LogOddsContribution = modern.LogOddsContribution

// LogOddsResult aliases modern.LogOddsResult.
type LogOddsResult = modern.LogOddsResult

// AnnualToTickHazard converts an annualized probability to a per-tick hazard rate.
func AnnualToTickHazard(pAnnual float64, ticksPerYear int64) float64 {
	return modern.AnnualToTickHazard(pAnnual, ticksPerYear)
}

// ComputeLogOdds evaluates probability and marginal factor contributions in log-odds space.
func ComputeLogOdds(baseRate float64, factors []LogOddsFactor, minP, maxP float64) LogOddsResult {
	return modern.ComputeLogOdds(baseRate, factors, minP, maxP)
}

// ComputeLogOddsProb evaluates clamped probability in log-odds space without allocations.
func ComputeLogOddsProb(baseRate float64, factors []LogOddsFactor, minP, maxP float64) float64 {
	return modern.ComputeLogOddsProb(baseRate, factors, minP, maxP)
}
