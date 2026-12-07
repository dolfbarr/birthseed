package modern

import "math"

// MonthlyBusinessFailureHazard computes BLS BED Weibull-declining startup and small-business
// monthly failure hazard calibrated in log-odds space and converted via AnnualToTickHazard.
func MonthlyBusinessFailureHazard(
	ageMonths int,
	sectorID string,
	gdpGrowth float64,
	hasGM bool,
	productivity, ownerEdu float64,
	inn InnateAttributes,
	cong []string,
	distressStreak int,
	hasCreditShock bool,
	cashRunwayMonths float64,
) float64 {
	var annualBase float64
	switch {
	case ageMonths < 12:
		annualBase = 0.215
	case ageMonths < 24:
		annualBase = 0.135
	case ageMonths < 36:
		annualBase = 0.105
	case ageMonths < 48:
		annualBase = 0.095
	case ageMonths < 60:
		annualBase = 0.085
	default:
		annualBase = 0.045
	}

	n := inn.Normalized()
	factors := make([]LogOddsFactor, 0, 10)
	switch sectorID {
	case "tech":
		factors = append(factors, LogOddsFactor{LabelKey: "sector_tech", LogOddsDelta: 0.18})
	case "consumer":
		factors = append(factors, LogOddsFactor{LabelKey: "sector_consumer", LogOddsDelta: 0.10})
	case "healthcare":
		factors = append(factors, LogOddsFactor{LabelKey: "sector_healthcare", LogOddsDelta: -0.25})
	case "legal":
		factors = append(factors, LogOddsFactor{LabelKey: "sector_legal", LogOddsDelta: -0.20})
	case "energy":
		factors = append(factors, LogOddsFactor{LabelKey: "sector_energy", LogOddsDelta: -0.10})
	case "defense":
		factors = append(factors, LogOddsFactor{LabelKey: "sector_defense", LogOddsDelta: -0.25})
	}

	factors = append(factors,
		LogOddsFactor{LabelKey: "macro_gdp", LogOddsDelta: clampApt(-6.0*(gdpGrowth-0.02), -0.45, 0.90)},
		LogOddsFactor{LabelKey: "productivity", LogOddsDelta: clampApt(-1.20*(productivity-1.0), -0.80, 0.80)},
		LogOddsFactor{LabelKey: "owner_cap", LogOddsDelta: -0.015*clampApt(ownerEdu-50, -25, 35) - 0.05*float64(n.Intellect-10)},
	)
	if hasCreditShock {
		factors = append(factors, LogOddsFactor{LabelKey: "credit_shock", LogOddsDelta: 0.65})
	}
	if cashRunwayMonths >= 6.0 {
		factors = append(factors, LogOddsFactor{LabelKey: "runway_high", LogOddsDelta: -0.45})
	} else if cashRunwayMonths < 1.5 {
		factors = append(factors, LogOddsFactor{LabelKey: "runway_low", LogOddsDelta: 0.55})
	}
	if hasGM {
		factors = append(factors, LogOddsFactor{LabelKey: "has_gm", LogOddsDelta: -0.15})
	}
	if HasTrait(cong, CongProdigy) {
		factors = append(factors, LogOddsFactor{LabelKey: "prodigy", LogOddsDelta: -0.25})
	}
	if distressStreak >= 1 {
		factors = append(factors, LogOddsFactor{LabelKey: "distress", LogOddsDelta: 0.45 * float64(distressStreak)})
	}

	pAnnual := ComputeLogOddsProb(annualBase, factors, 0.01, 0.75)
	return AnnualToTickHazard(pAnnual, 12)
}

// ComputeLeaseTurnoverProb computes US Census HVS calibrated lease-expiration turnover hazard
// targeting ~6.6%-7.6% steady-state rental vacancy under healthy US baseline conditions.
func ComputeLeaseTurnoverProb(unemp, rentAskMult, condition float64, propClass string, hasHousingBust, hasTradeWar bool) float64 {
	vacProb := 0.23 + clampApt(unemp, 0, 0.35)*1.20 + math.Max(0, rentAskMult-1.0)*0.80
	if rentAskMult < 1.0 {
		vacProb = math.Max(0.10, vacProb-(1.0-rentAskMult)*0.40)
	}
	if condition < 50.0 {
		vacProb *= 1.45
	}
	if propClass == PropClassRetail {
		vacProb *= 1.25
	}
	if hasHousingBust {
		vacProb += 0.14
	}
	if hasTradeWar && propClass == PropClassWarehouse {
		vacProb += 0.12
	}
	return clampApt(vacProb, 0.08, 0.85)
}
