package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// JobOfferSalaryInput consolidates all multiplicative inputs for unified job-offer salary calculation
// (closing commands_apply_job.go vs job_search.go divergence and emerging-market white-collar collapse).
type JobOfferSalaryInput struct {
	MedianFormalWage kernel.Amount // city 2026 real monthly minor units in employer country currency
	GDPPerCapUSD     float64       // employer country GDP per capita (2026 USD)
	SectorID         string        // canonical sector_id ("tech", "finance", "healthcare", "legal", ...)
	Rung             int           // career ladder rung (1..6)
	WageMult         float64       // CareerDef.WageMult
	SectorBonus      float64       // CityComponent.SectorBonuses[SectorID] (additive bonus, e.g. 0.24 -> 1.24x)
	IsMNC            bool          // multinational enterprise employer
	MNCPremiumMult   float64       // optional explicit MNC premium; if <= 0, auto-derived via MNCSalaryPremiumMult
	COLAMult         float64       // cross-border remote geographic localization multiplier (<= 0 -> 1.0)
	Scale            float64       // NominalScale(CPIIndex, RedenomFactor) (<= 0 -> 1.0)
	TierMult         float64       // UniTierStartingSalaryMult (<= 0 -> 1.0)
	NashMult         float64       // DMP NashWageMult (<= 0 -> 1.0)
	MincerMult       float64       // MincerEarningsMultiplier (<= 0 -> 1.0)
	StudentCapMult   float64       // visa / student part-time wage multiplier in (0, 1] (<= 0 -> 1.0)
}

// TradableWageDispersion computes country-GDP-coupled white-collar / export-sector wage dispersion
// relative to the economy-wide MedianFormalWage. Eliminates emerging-market IT, finance, healthcare,
// and legal salary collapse (e.g. Ukraine / India export hubs) for gdpPerCapUSD <= $15k while tapering
// smoothly to 1.0x at gdpPerCapUSD >= $45k so OECD salaries remain strictly invariant.
func TradableWageDispersion(gdpPerCapUSD float64, sectorID string, rung int) float64 {
	if math.IsNaN(gdpPerCapUSD) || math.IsInf(gdpPerCapUSD, 0) || gdpPerCapUSD <= 0 || gdpPerCapUSD >= 45_000.0 {
		return 1.0
	}
	emFactor := 1.0
	if gdpPerCapUSD > 15_000.0 {
		emFactor = (45_000.0 - gdpPerCapUSD) / 30_000.0
	}

	r := float64(clampInt(rung, 1, 5) - 1) // 0..4
	var maxDisp float64
	switch strings.ToLower(strings.TrimSpace(sectorID)) {
	case "tech", "finance":
		// Emerging export-hub tech/finance dispersion: 2.10x (Rung 1) -> 3.80x (Rung 5+).
		maxDisp = 2.10 + r*0.425
	case "healthcare", "legal", "energy", "defense":
		// Tradable/licensed professional white-collar dispersion: 1.65x (Rung 1) -> 2.65x (Rung 5+).
		maxDisp = 1.65 + r*0.25
	case "real_estate", "science", "media":
		// Semi-tradable skilled dispersion: 1.30x (Rung 1) -> 1.90x (Rung 5+).
		maxDisp = 1.30 + r*0.15
	default:
		// Domestic non-tradable sectors track local MedianFormalWage directly.
		return 1.0
	}
	return 1.0 + (maxDisp-1.0)*emFactor
}

// MNCSalaryPremiumMult returns the empirical multinational corporate wage premium
// (1.25x in high-income OECD economies rising smoothly to 1.55x in emerging markets <= $15k GDP/cap).
func MNCSalaryPremiumMult(isMNC bool, gdpPerCapUSD float64) float64 {
	if !isMNC {
		return 1.0
	}
	if math.IsNaN(gdpPerCapUSD) || math.IsInf(gdpPerCapUSD, 0) || gdpPerCapUSD <= 0 {
		return 1.30
	}
	if gdpPerCapUSD >= 45_000.0 {
		return 1.25
	}
	if gdpPerCapUSD <= 15_000.0 {
		return 1.55
	}
	t := (45_000.0 - gdpPerCapUSD) / 30_000.0
	return 1.25 + 0.30*t
}

// RemoteGeoLocalizationMultV5 computes calibrated v5.0.0 cross-border remote pay localization,
// raising the global remote MNC floor from 0.15 to 0.35 while preserving legacy RemoteGeoLocalizationMult untouched.
func RemoteGeoLocalizationMultV5(resWageUSD, empWageUSD float64, isMNCGlobal bool) float64 {
	if math.IsNaN(empWageUSD) || math.IsInf(empWageUSD, 0) || empWageUSD <= 0 {
		return 0.85
	}
	if math.IsNaN(resWageUSD) || math.IsInf(resWageUSD, 0) || resWageUSD < 0 {
		resWageUSD = 0
	}
	floor := 0.25
	if isMNCGlobal {
		floor = 0.35
	}
	ratio := math.Max(resWageUSD/empWageUSD, 0.001)
	return clampApt(math.Pow(ratio, 0.65), floor, 0.90)
}

func positiveOrOne(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 1.0
	}
	return v
}

// ComputeJobOfferSalary is the single unified job-offer salary evaluator (v5.0.0):
// MedianFormalWage * WageMult * TradableWageDispersion * SectorBonusMult * MNCPremiumMult *
// COLAMult * Scale * TierMult * NashMult * MincerMult * StudentCapMult.
func ComputeJobOfferSalary(in JobOfferSalaryInput) kernel.Amount {
	if in.MedianFormalWage <= 0 {
		return 100
	}

	wageMult := positiveOrOne(in.WageMult)
	dispersion := TradableWageDispersion(in.GDPPerCapUSD, in.SectorID, in.Rung)

	secBonus := in.SectorBonus
	if math.IsNaN(secBonus) || math.IsInf(secBonus, 0) {
		secBonus = 0
	}
	sectorBonusMult := 1.0 + kernel.Clamp(secBonus, -0.50, 1.50)

	mncMult := in.MNCPremiumMult
	if math.IsNaN(mncMult) || math.IsInf(mncMult, 0) || mncMult <= 0 {
		mncMult = MNCSalaryPremiumMult(in.IsMNC, in.GDPPerCapUSD)
	}
	mncMult = kernel.Clamp(mncMult, 1.0, 2.0)

	colaMult := positiveOrOne(in.COLAMult)
	scale := positiveOrOne(in.Scale)
	tierMult := positiveOrOne(in.TierMult)
	nashMult := positiveOrOne(in.NashMult)
	mincerMult := positiveOrOne(in.MincerMult)
	studentCap := positiveOrOne(in.StudentCapMult)
	if studentCap > 1.0 {
		studentCap = 1.0
	}

	raw := float64(in.MedianFormalWage) *
		wageMult *
		dispersion *
		sectorBonusMult *
		mncMult *
		colaMult *
		scale *
		tierMult *
		nashMult *
		mincerMult *
		studentCap

	const maxSafeSalary = float64(math.MaxInt64 / 4)
	if math.IsNaN(raw) || math.IsInf(raw, 0) || raw < 100.0 {
		return 100
	}
	if raw > maxSafeSalary {
		return kernel.Amount(maxSafeSalary)
	}
	return kernel.Amount(math.Round(raw))
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
