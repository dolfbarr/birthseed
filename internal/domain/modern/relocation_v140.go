package modern

import (
	"math"

	"birthseed/internal/kernel"
)

// VisaFamilyReunification identifies a sponsored relative reunification permit (v1.4.0).
const VisaFamilyReunification = "family_reunification"

// ApproxCityDistanceKm computes an approximate great-circle / timezone-latitude distance in km between two cities.
func ApproxCityDistanceKm(lat1 float64, tz1 int, lat2 float64, tz2 int) float64 {
	dLatKm := math.Abs(lat1-lat2) * 111.0
	avgLatRad := ((lat1 + lat2) / 2.0) * math.Pi / 180.0
	dLonDeg := math.Abs(float64(tz1-tz2)) * 15.0
	if dLonDeg > 180.0 {
		dLonDeg = 360.0 - dLonDeg
	}
	dLonKm := dLonDeg * 111.0 * math.Max(0.25, math.Cos(avgLatRad))
	dist := math.Hypot(dLatKm, dLonKm)
	if dist < 150.0 {
		return 150.0
	}
	return dist
}

// ComputeRelocationCostLocal computes distance- and household-scaled moving cost in target currency minor units,
// applying household size multipliers uniformly to BOTH domestic and international relocations (v1.4.0).
func ComputeRelocationCostLocal(
	isDomestic bool,
	distKm float64,
	fromWageInTargetCcy kernel.Amount,
	toWageTargetCcy kernel.Amount,
	hasPartner bool,
	minorChildCount int,
	ownsFurnitureOrCar bool,
) kernel.Amount {
	anchor := toWageTargetCcy
	if fromWageInTargetCcy > anchor {
		anchor = fromWageInTargetCcy
	}
	if anchor <= 0 {
		return 0
	}
	var baseMult float64
	if isDomestic {
		baseMult = 0.28 + 0.22*math.Max(0.0, math.Min(1.2, distKm/2500.0))
	} else {
		baseMult = 0.65 + 0.35*math.Max(0.0, math.Min(1.5, distKm/8000.0))
	}
	hhMult := 1.0
	if hasPartner {
		hhMult += 0.25
	}
	if minorChildCount > 0 {
		hhMult += 0.15 * float64(minorChildCount)
	}
	if ownsFurnitureOrCar {
		hhMult += 0.10
	}
	cost := kernel.Amount(math.Round(float64(anchor) * baseMult * hhMult))
	if cost < 100 {
		return 100
	}
	return cost
}

// IsMidTermSchoolMonth returns true when a move falls during active academic term (outside summer break).
func IsMidTermSchoolMonth(monthOfYear int, targetLatitude float64) bool {
	if targetLatitude < 0 {
		// Southern hemisphere summer break: December–January.
		return monthOfYear != 12 && monthOfYear != 1
	}
	// Northern hemisphere summer break: July–August.
	return monthOfYear != 7 && monthOfYear != 8
}

// ComputeSchoolTransferFee computes registration/uniform/transfer fee in target city currency for one enrolled child.
func ComputeSchoolTransferFee(targetMedianWage kernel.Amount, schoolPlan string) kernel.Amount {
	if targetMedianWage <= 0 {
		return 0
	}
	bps := int64(1000) // 10% public/standard
	if schoolPlan == ChildSchoolPrivate {
		bps = 2500 // 25% private school onboarding
	}
	fee, err := kernel.MulDiv(targetMedianWage, bps, 10_000)
	if err != nil || fee < 0 {
		return 0
	}
	return fee
}
