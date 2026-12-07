package modern

import "worldline/internal/kernel"

// ComputeCOLAGap returns trailing uncompensated consumer-price erosion since the last COLA baseline.
func ComputeCOLAGap(currentCPI, lastCOLACPI float64) float64 {
	if currentCPI <= 0 || lastCOLACPI <= 0 {
		return 0
	}
	return currentCPI/lastCOLACPI - 1.0
}

// ComputeAnnualCOLAPassThrough computes partial employer inflation pass-through in [0.35, 0.80]
// (landing at 55%–80% for solvent employers in balanced or tight labor markets).
func ComputeAnnualCOLAPassThrough(unemp, naturalUnemp, perf float64, firmDistress int) float64 {
	tightBonus := 0.0
	if unemp < naturalUnemp {
		tightBonus = 0.12
	}
	perfAdj := 0.06 * ((perf - 50.0) / 50.0)
	distressPen := 0.0
	if firmDistress > 0 {
		distressPen = 0.25
	}
	pt := 0.62 + tightBonus + perfAdj - distressPen
	if pt < 0.35 {
		return 0.35
	}
	if pt > 0.80 {
		return 0.80
	}
	return pt
}

// ComputeUnionMonthlyDues returns monthly union/professional association dues (1.2% of salary or 1.0% of city median wage, min 500 minor units).
func ComputeUnionMonthlyDues(salary, cityScaledMedianWage kernel.Amount) kernel.Amount {
	var dues kernel.Amount
	if salary > 0 {
		dues, _ = kernel.MulDiv(salary, 12, 1000)
	} else if cityScaledMedianWage > 0 {
		dues, _ = kernel.MulDiv(cityScaledMedianWage, 10, 1000)
	}
	if dues < 500 {
		dues = 500
	}
	return dues
}

// UnionLayoffHazardMult returns 0.70 (-30% involuntary layoff risk) when active in the matching career sector.
func UnionLayoffHazardMult(active bool, unionSectorID, careerSectorID string) float64 {
	if active && (unionSectorID == "" || unionSectorID == careerSectorID) {
		return 0.70
	}
	return 1.0
}

// UnionInterviewBonus returns +0.04 interview probability boost when union membership matches the target career sector.
func UnionInterviewBonus(active bool, unionSectorID, careerSectorID string) float64 {
	if active && (unionSectorID == "" || unionSectorID == careerSectorID) {
		return 0.04
	}
	return 0.0
}
