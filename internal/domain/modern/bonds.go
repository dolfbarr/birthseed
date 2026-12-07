package modern

import (
	"math"

	"worldline/internal/kernel"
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
func EstimateBondMarketValue(ws *kernel.WorldState, _ *kernel.ComponentRegistry, bond BondHoldingComponent) kernel.Amount {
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
	return ComputeBondMarketValue(bond, liveYield, ws.Clock.Tick)
}
