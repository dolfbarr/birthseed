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
// calibrated to IMF World Economic Outlook / BIS sovereign debt statistics.
func DefaultSovereignFiscalForISO(iso3 string) (debtToGDP float64, foreignDebtShare float64, isReserveCcy bool) {
	switch iso3 {
	case "USA":
		return 1.24, 0.00, true
	case "DEU":
		return 0.63, 0.00, true
	case "JPN":
		return 2.45, 0.00, true
	case "SGP":
		return 0.95, 0.00, true
	case "TUR":
		return 0.32, 0.58, false
	case "NGA":
		return 0.48, 0.45, false
	case "GBR":
		return 1.04, 0.00, true
	case "FRA":
		return 1.14, 0.00, true
	case "ITA":
		return 1.38, 0.00, true
	case "CHE":
		return 0.39, 0.00, true
	case "CAN":
		return 1.06, 0.00, true
	case "AUS":
		return 0.52, 0.00, true
	case "CHN":
		return 0.88, 0.04, false
	case "IND":
		return 0.82, 0.06, false
	case "BRA":
		return 0.86, 0.14, false
	case "ARG":
		return 0.92, 0.68, false
	case "EGY":
		return 0.90, 0.55, false
	case "ZAF":
		return 0.76, 0.16, false
	case "MEX":
		return 0.56, 0.24, false
	case "KOR":
		return 0.54, 0.05, false
	default:
		return 0.58, 0.32, false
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
	rate := cEnt.BaseStats["modern:stat:policy_rate"]
	stab := cEnt.BaseStats["modern:stat:stability"]
	cpi := cEnt.BaseStats["modern:stat:inflation"]
	liveYield := SovereignBondYield(rate, stab, cpi, NormalizeBondTenor(bond.TenorMonths))
	if comps != nil {
		if cc, ok, _ := kernel.GetComponent[CountryComponent](cEnt, comps, CompCountry); ok && cc.DebtToGDP > 0 && cc.FiscalDeficitPct != 0 {
			var sancDrag float64
			for _, edge := range ws.Graph.Incoming(bond.CountryID, kernel.RelSanctions) {
				sancDrag += edge.Strength * 0.03
			}
			liveYield = SovereignBondYieldV140(rate, stab, cpi, NormalizeBondTenor(bond.TenorMonths), cc.DebtToGDP, cc.ForeignDebtShare, sancDrag, IsReserveCurrencyISO(cc.ISO3), cc.ISO3)
		}
	}
	return ComputeBondMarketValue(bond, liveYield, ws.Clock.Tick)
}
