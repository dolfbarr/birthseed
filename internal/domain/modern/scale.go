package modern

import (
	"math"

	"birthseed/internal/kernel"
)

// NominalScale returns the currency-epoch-adjusted CPI multiplier (CPIIndex / RedenomFactor),
// safely supporting multiple 1,000:1 currency redenominations without snapping back to 1.0.
func NominalScale(cpiIndex, redenomFactor float64) float64 {
	if redenomFactor <= 0 || math.IsNaN(redenomFactor) || math.IsInf(redenomFactor, 0) {
		redenomFactor = 1.0
	}
	if cpiIndex <= 0 || math.IsNaN(cpiIndex) || math.IsInf(cpiIndex, 0) {
		cpiIndex = 1.0
	}
	scale := cpiIndex / redenomFactor
	if scale <= 1e-12 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return 1.0
	}
	return scale
}

// ScaledNominalAmount converts a 2026-real local-currency baseline amount (such as CityComponent.MedianFormalWage)
// into current nominal minor units using CountryComponent.CPIIndex / WorldState.RedenomFactor[ccy].
func ScaledNominalAmount(base2026 kernel.Amount, cpiIndex, redenomFactor float64) kernel.Amount {
	return ScaleLocalReal2026(base2026, cpiIndex, redenomFactor)
}

// ScaleLocalReal2026 converts a 2026-real local-currency baseline amount into current nominal minor units
// using CountryComponent.CPIIndex / WorldState.RedenomFactor[ccy].
func ScaleLocalReal2026(baseLocal2026 kernel.Amount, cpiIndex, redenomFactor float64) kernel.Amount {
	if baseLocal2026 <= 0 {
		return 0
	}
	scale := NominalScale(cpiIndex, redenomFactor)
	v := math.Round(float64(baseLocal2026) * scale)
	if math.IsNaN(v) || math.IsInf(v, 0) || v > float64(math.MaxInt64/4) {
		return baseLocal2026
	}
	out := kernel.Amount(v)
	if out < 100 {
		return 100
	}
	return out
}

// ReserveAnchorCPIIndex returns the CPIIndex of anchorISO3 (or the country matching ws.ReserveCurrency()
// when anchorISO3 is absent), falling back to 1.0 when unavailable.
func ReserveAnchorCPIIndex(ws *kernel.WorldState, comps *kernel.ComponentRegistry, anchorISO3 string) float64 {
	if ws == nil || comps == nil || ws.Entities == nil {
		return 1.0
	}
	resCcy := ws.ReserveCurrency()
	var fallbackCPI float64
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[CountryComponent](cEnt, comps, CompCountry); ok {
			validCPI := cc.CPIIndex > 0 && !math.IsNaN(cc.CPIIndex) && !math.IsInf(cc.CPIIndex, 0)
			if !validCPI {
				continue
			}
			if anchorISO3 != "" && cc.ISO3 == anchorISO3 {
				return cc.CPIIndex
			}
			if fallbackCPI == 0 && cc.Currency == resCcy {
				fallbackCPI = cc.CPIIndex
			}
		}
	}
	if fallbackCPI > 0 {
		return fallbackCPI
	}
	return 1.0
}

// USCPIIndex returns the active reserve-currency anchor CPIIndex from WorldState (falling back to 1.0).
func USCPIIndex(ws *kernel.WorldState, comps *kernel.ComponentRegistry) float64 {
	anchor := "USA"
	if ws != nil && ws.ReserveCurrency() != kernel.ReserveCurrency {
		anchor = ""
	}
	return ReserveAnchorCPIIndex(ws, comps, anchor)
}

// ScaleUSDReal2026ToLocal converts a 2026-real USD minor-unit baseline amount into current local nominal minor units
// by indexing by US CPI first and multiplying by the post-redenomination spot fxRate (units of local per 1 USD).
// Because ResourceLedger.Redenominate divides FXRates[ccy] by factor automatically, callers must NOT divide fxRate by redenomFactor again.
func ScaleUSDReal2026ToLocal(baseUSD2026 kernel.Amount, usCPIIndex, fxRate float64) kernel.Amount {
	if baseUSD2026 <= 0 {
		return 0
	}
	if usCPIIndex <= 0 || math.IsNaN(usCPIIndex) || math.IsInf(usCPIIndex, 0) {
		usCPIIndex = 1.0
	}
	if fxRate <= 0 || math.IsNaN(fxRate) || math.IsInf(fxRate, 0) {
		fxRate = 1.0
	}
	v := math.Round(float64(baseUSD2026) * usCPIIndex * fxRate)
	if math.IsNaN(v) || math.IsInf(v, 0) || v > float64(math.MaxInt64/4) {
		return USDToLocalRounded(baseUSD2026, fxRate)
	}
	out := kernel.Amount(v)
	if out < 1 {
		return 1
	}
	return out
}
