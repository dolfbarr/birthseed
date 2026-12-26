package modern

import (
	"math"

	"birthseed/internal/kernel"
)

// NormalizeBondTenor maps arbitrary tenor inputs onto canonical 1Y (12m), 5Y (60m), or 10Y (120m) maturities.
func NormalizeBondTenor(tenor int) int {
	switch tenor {
	case 12, 60, 120:
		return tenor
	default:
		return 60
	}
}

// BondTermPremium returns annual maturity term spread for 1Y / 5Y / 10Y sovereign bonds.
func BondTermPremium(tenorMonths int) float64 {
	switch NormalizeBondTenor(tenorMonths) {
	case 12:
		return 0.0
	case 120:
		return 0.0075
	default:
		return 0.0035
	}
}

// SovereignBondYield computes annualized primary-issue or live secondary market yield combining
// central bank policy rate, maturity term premium, and sovereign credit/inflation risk spread.
func SovereignBondYield(policyRate, stability, inflation float64, tenorMonths int) float64 {
	termPrem := BondTermPremium(tenorMonths)
	stabSpread := 0.0
	if stability < 70.0 {
		stabSpread = (70.0 - stability) * 0.0018
	}
	infSpread := 0.0
	if inflation > 0.08 {
		infSpread = (inflation - 0.08) * 0.15
	}
	y := policyRate + termPrem + stabSpread + infSpread
	if y < 0.0025 {
		return 0.0025
	}
	if y > 0.48 {
		return 0.48
	}
	return y
}

// DefaultSovereignFiscalForISO returns empirical 2026 baseline (DebtToGDP, ForeignDebtShare, isReserveCcy)
// calibrated to World Bank WDI / OECD General Government Gross Debt (CC BY 4.0) statistics across global sovereigns.
func DefaultSovereignFiscalForISO(iso3 string) (debtToGDP float64, foreignDebtShare float64, isReserveCcy bool) {
	switch iso3 {
	// Reserve-currency / G10 / Eurozone / OECD
	case "USA":
		return 1.24, 0.00, true
	case "DEU":
		return 0.63, 0.00, true
	case "JPN":
		return 2.45, 0.00, true
	case "SGP":
		return 0.95, 0.00, true
	case "GBR":
		return 1.04, 0.00, true
	case "FRA":
		return 1.14, 0.00, true
	case "ITA":
		return 1.38, 0.00, true
	case "ESP":
		return 1.05, 0.00, true
	case "PRT":
		return 0.96, 0.00, true
	case "GRC":
		return 1.54, 0.00, true
	case "BEL":
		return 1.06, 0.00, true
	case "AUT":
		return 0.78, 0.00, true
	case "NLD":
		return 0.46, 0.00, true
	case "FIN":
		return 0.80, 0.00, true
	case "IRL":
		return 0.42, 0.00, true
	case "LUX":
		return 0.27, 0.00, true
	case "EST":
		return 0.23, 0.00, true
	case "LTU":
		return 0.40, 0.00, true
	case "LVA":
		return 0.46, 0.00, true
	case "SVK":
		return 0.59, 0.00, true
	case "SVN":
		return 0.68, 0.00, true
	case "HRV":
		return 0.60, 0.00, true
	case "CYP":
		return 0.72, 0.00, true
	case "MLT":
		return 0.52, 0.00, true
	case "CHE":
		return 0.39, 0.00, true
	case "CAN":
		return 1.06, 0.00, true
	case "AUS":
		return 0.52, 0.00, true
	case "NZL":
		return 0.47, 0.05, false
	case "SWE":
		return 0.33, 0.04, false
	case "NOR":
		return 0.43, 0.00, false
	case "DNK":
		return 0.30, 0.02, false
	case "ISL":
		return 0.62, 0.14, false
	case "POL":
		return 0.55, 0.22, false
	case "CZE":
		return 0.44, 0.09, false
	case "HUN":
		return 0.74, 0.28, false
	case "ROU":
		return 0.53, 0.46, false
	case "BGR":
		return 0.25, 0.55, false
	case "KOR":
		return 0.54, 0.05, false
	case "TWN":
		return 0.28, 0.02, false
	case "HKG":
		return 0.09, 0.05, false
	case "ISR":
		return 0.67, 0.14, false
	// Major Emerging & Developing Markets (WDI / OECD / BIS calibration)
	case "CHN":
		return 0.88, 0.04, false
	case "IND":
		return 0.82, 0.06, false
	case "BRA":
		return 0.86, 0.14, false
	case "MEX":
		return 0.56, 0.24, false
	case "ARG":
		return 0.92, 0.68, false
	case "CHL":
		return 0.41, 0.34, false
	case "COL":
		return 0.58, 0.36, false
	case "PER":
		return 0.34, 0.44, false
	case "URY":
		return 0.64, 0.46, false
	case "TUR":
		return 0.32, 0.58, false
	case "NGA":
		return 0.48, 0.45, false
	case "ZAF":
		return 0.76, 0.16, false
	case "EGY":
		return 0.90, 0.55, false
	case "MAR":
		return 0.70, 0.25, false
	case "KEN":
		return 0.71, 0.52, false
	case "GHA":
		return 0.84, 0.58, false
	case "ETH":
		return 0.38, 0.54, false
	case "TUN":
		return 0.83, 0.62, false
	case "SEN":
		return 0.79, 0.66, false
	case "CIV":
		return 0.58, 0.62, false
	case "IDN":
		return 0.40, 0.28, false
	case "MYS":
		return 0.66, 0.08, false
	case "THA":
		return 0.64, 0.04, false
	case "VNM":
		return 0.35, 0.28, false
	case "PHL":
		return 0.61, 0.31, false
	case "PAK":
		return 0.74, 0.38, false
	case "BGD":
		return 0.40, 0.36, false
	case "LKA":
		return 1.12, 0.52, false
	case "SAU":
		return 0.29, 0.38, false
	case "ARE":
		return 0.31, 0.42, false
	case "QAT":
		return 0.41, 0.50, false
	case "KWT":
		return 0.04, 0.15, false
	case "BHR":
		return 1.26, 0.62, false
	case "OMN":
		return 0.36, 0.64, false
	case "JOR":
		return 0.91, 0.48, false
	case "RUS":
		return 0.21, 0.12, false
	case "UKR":
		return 0.94, 0.68, false
	case "KAZ":
		return 0.24, 0.26, false
	case "UZB":
		return 0.35, 0.78, false
	case "AZE":
		return 0.22, 0.45, false
	case "GEO":
		return 0.39, 0.72, false
	case "SRB":
		return 0.51, 0.68, false
	case "VEN":
		return 1.65, 0.85, false
	case "LBN":
		return 1.80, 0.70, false
	case "ZMB":
		return 1.18, 0.65, false
	case "AGO":
		return 0.68, 0.74, false
	default:
		return 0.56, 0.34, false
	}
}

// IsReserveCurrencyISO returns true for reserve-currency issuers with domestic-currency debt resilience.
func IsReserveCurrencyISO(iso3 string) bool {
	_, _, res := DefaultSovereignFiscalForISO(iso3)
	return res
}

// SovereignBondYieldV140 computes annualized sovereign yield incorporating policy rate, tenor,
// stability, inflation, Debt/GDP fiscal risk, foreign-currency debt exposure, and sanctions drag.
func SovereignBondYieldV140(policyRate, stability, inflation float64, tenorMonths int, debtToGDP, foreignDebtShare, sanctionDrag float64, isReserveCcy bool, iso3 string) float64 {
	base := SovereignBondYield(policyRate, stability, inflation, tenorMonths)
	fiscalSpread := 0.0
	if isReserveCcy {
		if debtToGDP > 1.20 {
			excess := debtToGDP - 1.20
			damp := 1.0
			if iso3 == "JPN" {
				damp = 0.35
			}
			fiscalSpread = 0.015 * damp * math.Pow(excess, 1.4)
		}
	} else {
		if debtToGDP > 0.55 {
			excess := debtToGDP - 0.55
			fiscalSpread = 0.045 * (1.0 + math.Max(0, foreignDebtShare)) * math.Pow(excess, 1.6)
		}
	}
	sancSpread := math.Max(0, sanctionDrag) * 1.25
	y := base + fiscalSpread + sancSpread
	if y < 0.0025 {
		return 0.0025
	}
	if y > 0.55 {
		return 0.55
	}
	return y
}

// SovereignRatingFromSpread maps total sovereign credit risk spread (yield - riskFreePolicy) to a standard letter rating.
func SovereignRatingFromSpread(riskSpread float64, inHaircut bool) string {
	if inHaircut {
		return "D"
	}
	switch {
	case riskSpread <= 0.006:
		return "AAA"
	case riskSpread <= 0.014:
		return "AA"
	case riskSpread <= 0.025:
		return "A"
	case riskSpread <= 0.042:
		return "BBB"
	case riskSpread <= 0.070:
		return "BB"
	case riskSpread <= 0.115:
		return "B"
	default:
		return "CCC"
	}
}

// ComputeBondMarketValue computes exact discrete fixed-coupon bond present value clamped to [0.25*F, 1.45*F],
// applying an extra 25% distress discount during an active coupon moratorium and guaranteeing exact par parity
// when market yield matches coupon at non-moratorium settlement.
func ComputeBondMarketValue(bond BondHoldingComponent, currentMarketYield float64, nowTick kernel.Tick) kernel.Amount {
	if bond.Principal <= 0 {
		return 0
	}
	c := bond.CouponRate
	if c <= 0 {
		c = bond.YieldRate
	}
	if c < 0 {
		c = 0
	}
	if nowTick >= bond.MoratoriumUntilTick && math.Abs(c-currentMarketYield) <= 1e-9 {
		return bond.Principal
	}
	n := 60
	if bond.MaturityTick > 0 {
		if bond.MaturityTick <= nowTick {
			n = 0
		} else {
			n = int(bond.MaturityTick - nowTick)
		}
	} else if bond.TenorMonths > 0 {
		n = bond.TenorMonths
	}

	face := float64(bond.Principal)
	pv := face
	if n > 0 {
		coupon := face * (c / 12.0)
		r := math.Max(0.0, currentMarketYield) / 12.0
		if r <= 1e-9 {
			pv = coupon*float64(n) + face
		} else {
			disc := math.Pow(1.0+r, -float64(n))
			pv = coupon*((1.0-disc)/r) + face*disc
		}
	}
	lo := 0.25 * face
	hi := 1.45 * face
	if pv < lo {
		pv = lo
	} else if pv > hi {
		pv = hi
	}
	if bond.MoratoriumUntilTick > nowTick {
		pv *= 0.75
	}
	out := kernel.Amount(math.Round(pv))
	if out < 1 {
		return 1
	}
	return out
}

// LiveSovereignBondYield computes the unified V140 sovereign bond yield for countryID in ws,
// ensuring primary issuance coupons, monthly settlement, and secondary MTM quotes match identically.
func LiveSovereignBondYield(ws *kernel.WorldState, comps *kernel.ComponentRegistry, countryID kernel.EntityID, tenorMonths int) float64 {
	if ws == nil {
		return SovereignBondYield(0, 70, 0, tenorMonths)
	}
	cEnt := ws.Entities.Get(countryID)
	if cEnt == nil {
		return SovereignBondYield(0, 70, 0, tenorMonths)
	}
	rate := cEnt.BaseStats["modern:stat:policy_rate"]
	stab := cEnt.BaseStats["modern:stat:stability"]
	cpi := cEnt.BaseStats["modern:stat:inflation"]
	tenor := NormalizeBondTenor(tenorMonths)
	if comps != nil {
		if cc, ok, _ := kernel.GetComponent[CountryComponent](cEnt, comps, CompCountry); ok {
			var sancDrag float64
			if ws.Graph != nil {
				for _, edge := range ws.Graph.Incoming(countryID, kernel.RelSanctions) {
					sancDrag += edge.Strength * 0.03
				}
			}
			y := SovereignBondYieldV140(rate, stab, cpi, tenor, cc.DebtToGDP, cc.ForeignDebtShare, sancDrag, IsReserveCurrencyISO(cc.ISO3), cc.ISO3)
			if cc.LastGovernanceDriftTick > 0 {
				y += SovereignGovernanceSpread(cc.RuleOfLaw, cc.CorruptionIndex)
			}
			if y > 0.55 {
				y = 0.55
			}
			return y
		}
	}
	return SovereignBondYield(rate, stab, cpi, tenor)
}

// LiveBondDiscountYield returns the appropriate live market discount yield for a bond:
// real yield (nominal minus inflation, clamped to [0.5%, 8%]) for inflation-linked TIPS,
// and nominal sovereign yield for fixed-rate bonds (V32-SIM-09).
func LiveBondDiscountYield(ws *kernel.WorldState, comps *kernel.ComponentRegistry, bond BondHoldingComponent) float64 {
	liveNominal := LiveSovereignBondYield(ws, comps, bond.CountryID, bond.TenorMonths)
	if !bond.IsInflationLinked {
		return liveNominal
	}
	infl := 0.0
	if ws != nil {
		if cEnt := ws.Entities.Get(bond.CountryID); cEnt != nil {
			infl = cEnt.BaseStats["modern:stat:inflation"]
			if infl <= 0 && comps != nil {
				if cc, ok, _ := kernel.GetComponent[CountryComponent](cEnt, comps, CompCountry); ok {
					infl = cc.TargetInflation
				}
			}
		}
	}
	return kernel.Clamp(liveNominal-infl, 0.005, 0.08)
}

// EstimateBondMarketValue computes live mark-to-market secondary value for a Sovereign Bond entity in ws.
func EstimateBondMarketValue(ws *kernel.WorldState, comps *kernel.ComponentRegistry, bond BondHoldingComponent) kernel.Amount {
	if bond.Principal <= 0 {
		return 0
	}
	if ws == nil {
		return bond.Principal
	}
	cEnt := ws.Entities.Get(bond.CountryID)
	if cEnt == nil {
		return ComputeBondMarketValue(bond, bond.YieldRate, ws.Clock.Tick)
	}
	if !bond.IsInflationLinked {
		rate := cEnt.BaseStats["modern:stat:policy_rate"]
		stab := cEnt.BaseStats["modern:stat:stability"]
		cpi := cEnt.BaseStats["modern:stat:inflation"]
		tenor := NormalizeBondTenor(bond.TenorMonths)
		baseYield := SovereignBondYield(rate, stab, cpi, tenor)
		if comps != nil {
			if cc, ok, _ := kernel.GetComponent[CountryComponent](cEnt, comps, CompCountry); ok {
				hasSanctions := ws.Graph != nil && len(ws.Graph.Incoming(bond.CountryID, kernel.RelSanctions)) > 0
				// Preserve exact pre-v1.4.0 golden snapshot valuation on unticked legacy bonds whose YieldRate
				// was stamped by legacy SovereignBondYield before FiscalDeficitPct existed.
				if cc.FiscalDeficitPct == 0 && !hasSanctions && math.Abs(bond.YieldRate-baseYield) <= 1e-6 {
					return ComputeBondMarketValue(bond, baseYield, ws.Clock.Tick)
				}
			}
		}
	}
	liveYield := LiveBondDiscountYield(ws, comps, bond)
	return ComputeBondMarketValue(bond, liveYield, ws.Clock.Tick)
}
