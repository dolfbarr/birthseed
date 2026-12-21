package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// IncomeTaxBreakdown decomposes monthly income tax withholding without mutating WorldState or Ledger.
// Shared single-source-of-truth between live WithholdIncomeTaxForIncome and v1.6.0 read-only planners.
type IncomeTaxBreakdown struct {
	GrossLocal          kernel.Amount
	HostPITLocal        kernel.Amount
	USResidualLocal     kernel.Amount
	ChurchTaxLocal      kernel.Amount
	NetLocal            kernel.Amount
	EffectiveHostRate   float64
	EffectiveTotalRate  float64
	ExpatRegimeApplied  bool
	TerritorialApplied  bool
	USFEIEApplied       bool
	USFEIECapMonthlyUSD kernel.Amount
	HostTreasuryID      kernel.EntityID
	USTreasuryID        kernel.EntityID
	ChurchPoolID        kernel.EntityID
}

// EstimateIncomeTaxBreakdown computes exact income tax withholding for a live actor against their current tax residency.
// Zero RNG, zero Ledger mutation, zero component mutation.
func EstimateIncomeTaxBreakdown(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	pid kernel.EntityID,
	pc PersonComponent,
	ccy kernel.ResourceID,
	gross kernel.Amount,
	isEarned bool,
	employerCountryID kernel.EntityID,
) IncomeTaxBreakdown {
	out := IncomeTaxBreakdown{GrossLocal: gross, NetLocal: gross}
	if ws == nil || comps == nil || gross <= 0 || pc.TaxResidencyCountryID == 0 {
		return out
	}
	taxCountryEnt := ws.Entities.Get(pc.TaxResidencyCountryID)
	if taxCountryEnt == nil {
		return out
	}
	taxCC, ok, _ := kernel.GetComponent[CountryComponent](taxCountryEnt, comps, CompCountry)
	if !ok {
		return out
	}
	if employerCountryID == 0 {
		if empEnt := ws.Entities.Get(pid); empEnt != nil {
			if car, okC, _ := kernel.GetComponent[CareerComponent](empEnt, comps, CompCareer); okC && car.EmployerID != 0 {
				employerCountryID = car.EmployerCountryID
			}
		}
	}
	cityDefID := ""
	if pc.ResidenceCityID != 0 && pc.ResidenceCountryID == pc.TaxResidencyCountryID {
		if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
			cityDefID = cityEnt.DefID
		}
	}

	expatActive := false
	expatRate := 0.0
	if av := FindActiveVisa(pc.ActiveVisas, taxCC.ISO3, ws.Clock.Tick); av != nil && av.ExpatTaxActiveUntil > ws.Clock.Tick {
		expatActive = true
		expatRate = av.ExpatFlatTaxRate
	}
	isForeignEmployer := employerCountryID != 0 && employerCountryID != pc.TaxResidencyCountryID
	return EstimateIncomeTaxBreakdownForCountry(ws, comps, pc, taxCC, cityDefID, ccy, gross, isEarned, isForeignEmployer, expatActive, expatRate)
}

// ComputeProgressivePIT applies a 4-bracket progressive marginal personal income tax schedule anchored
// to local monthly median wage (OECD Taxing Wages / statutory bracket calibration, v2.2.0).
// Flat-tax and zero-PIT regimes preserve exact flat/zero withholding; when medianWageLocal <= 0 and
// taxRegime is unset (synthetic test fixtures), it falls back to flat baseRate.
func ComputeProgressivePIT(gross, medianWageLocal kernel.Amount, baseRate float64, taxRegime string) (kernel.Amount, float64) {
	if gross <= 0 || baseRate <= 0 {
		return 0, 0
	}
	if baseRate > 0.65 {
		baseRate = 0.65
	}
	regime := strings.ToLower(strings.TrimSpace(taxRegime))
	if regime == "zero_pit" {
		return 0, 0
	}
	if regime == "flat_tax" || medianWageLocal <= 0 {
		bps := int64(math.Round(baseRate * 10_000))
		taxAmt, err := kernel.MulDiv(gross, bps, 10_000)
		if err != nil || taxAmt < 0 {
			return 0, 0
		}
		if taxAmt > gross {
			taxAmt = gross
		}
		return taxAmt, float64(taxAmt) / float64(gross)
	}

	b1Cap := medianWageLocal / 2       // 0.0x - 0.5x median
	b2Cap := (medianWageLocal * 3) / 2 // 0.5x - 1.5x median
	b3Cap := medianWageLocal * 4       // 1.5x - 4.0x median
	r1 := math.Min(0.55, baseRate*0.20)
	r2 := math.Min(0.55, baseRate*0.70)
	r3 := math.Min(0.55, baseRate*1.20)
	r4 := math.Min(0.58, baseRate*1.55)

	type bracket struct {
		lo, hi kernel.Amount
		rate   float64
	}
	brackets := [4]bracket{
		{0, b1Cap, r1},
		{b1Cap, b2Cap, r2},
		{b2Cap, b3Cap, r3},
		{b3Cap, gross, r4},
	}
	var totalTax kernel.Amount
	for i, br := range brackets {
		if gross <= br.lo {
			break
		}
		upper := gross
		if i < 3 && br.hi < upper {
			upper = br.hi
		}
		sliceAmt := upper - br.lo
		if sliceAmt <= 0 {
			continue
		}
		bps := int64(math.Round(br.rate * 10_000))
		if bps <= 0 {
			continue
		}
		if part, err := kernel.MulDiv(sliceAmt, bps, 10_000); err == nil && part > 0 {
			totalTax += part
		}
	}
	if totalTax > gross {
		totalTax = gross
	}
	return totalTax, float64(totalTax) / float64(gross)
}

func resolveCountryMedianWageInCurrency(ws *kernel.WorldState, cc CountryComponent, targetCcy kernel.ResourceID) kernel.Amount {
	if cc.MedianWageLocal <= 0 {
		return 0
	}
	scaled := ScaledNominalAmount(cc.MedianWageLocal, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	if targetCcy != "" && cc.Currency != "" && targetCcy != cc.Currency {
		return ConvertCurrencyFX(ws, scaled, cc.Currency, targetCcy)
	}
	return scaled
}

// EstimateIncomeTaxBreakdownForCountry evaluates exact income tax withholding for an arbitrary target CountryComponent
// (active or SimLOD stack-projected) with zero mutation.
func EstimateIncomeTaxBreakdownForCountry(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	pc PersonComponent,
	taxCC CountryComponent,
	cityDefID string,
	ccy kernel.ResourceID,
	gross kernel.Amount,
	isEarned bool,
	isForeignEmployer bool,
	expatRegimeActive bool,
	expatFlatRate float64,
) IncomeTaxBreakdown {
	out := IncomeTaxBreakdown{
		GrossLocal:     gross,
		NetLocal:       gross,
		HostTreasuryID: taxCC.TreasuryID,
		ChurchPoolID:   taxCC.HouseholdPoolID,
	}
	if ws == nil || comps == nil || gross <= 0 {
		return out
	}

	rate := taxCC.IncomeTaxRate
	regime := taxCC.TaxRegime
	if expatRegimeActive {
		rate = expatFlatRate
		regime = "flat_tax"
		out.ExpatRegimeApplied = true
	} else if IsTerritorialTaxISO(taxCC.ISO3) && isForeignEmployer {
		rate = 0
		regime = "zero_pit"
		out.TerritorialApplied = true
	}
	if rate < 0 {
		rate = 0
	} else if rate > 0.65 {
		rate = 0.65
	}

	net := gross
	var pitAmt kernel.Amount
	medAnchor := resolveCountryMedianWageInCurrency(ws, taxCC, ccy)
	if rate > 0 {
		taxAmt, effRate := ComputeProgressivePIT(gross, medAnchor, rate, regime)
		if taxAmt > net {
			taxAmt = net
		}
		pitAmt = taxAmt
		out.HostPITLocal = pitAmt
		out.EffectiveHostRate = effRate
		net -= pitAmt
	} else {
		out.EffectiveHostRate = 0
	}

	// Citizenship-Based Taxation (G2 / v2.3.0 F3): resolve any ruleset CBT sovereign (USA in modern-2026, SOL in sci-fi).
	citISO := ""
	if pc.CitizenshipCountryID != 0 {
		if citEnt := ws.Entities.Get(pc.CitizenshipCountryID); citEnt != nil {
			if citCC, okCit, _ := kernel.GetComponent[CountryComponent](citEnt, comps, CompCountry); okCit {
				citISO = citCC.ISO3
			}
		}
	}
	resCcy := ws.ReserveCurrency()
	cbtISO := ""
	var cbtID kernel.EntityID
	var cbtCC CountryComponent
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		cc, okC, _ := kernel.GetComponent[CountryComponent](cEnt, comps, CompCountry)
		if !okC {
			continue
		}
		isCBT := cc.HasCitizenshipTax || (strings.EqualFold(cc.ISO3, "USA") && resCcy == kernel.ReserveCurrency)
		if isCBT && !strings.EqualFold(taxCC.ISO3, cc.ISO3) && HasCitizenship(pc, citISO, cc.ISO3) {
			cbtISO = cc.ISO3
			cbtID = cid
			cbtCC = cc
			break
		}
	}
	if cbtISO != "" {
		out.USTreasuryID = cbtCC.TreasuryID
		usRate := cbtCC.IncomeTaxRate
		if usRate < 0 {
			usRate = 0
		} else if usRate > 0.65 {
			usRate = 0.65
		}
		tpy := ws.Clock.TicksPerYearInt()
		var annualFEIE kernel.Amount
		if cbtCC.FEIEThresholdMinor > 0 {
			annualFEIE = kernel.Amount(math.Round(float64(cbtCC.FEIEThresholdMinor) * max(1.0, cbtCC.CPIIndex)))
		} else {
			annualFEIE = FEIEAnnualCapUSD(cbtCC.CPIIndex)
		}
		monthlyCapUSD := annualFEIE / kernel.Amount(tpy)
		out.USFEIECapMonthlyUSD = monthlyCapUSD
		if usRate > 0 {
			taxableLocal := gross
			if isEarned && (QualifiesForUSFEIE(pc, cbtID) || !strings.EqualFold(taxCC.ISO3, cbtISO)) {
				feieOK := QualifiesForUSFEIE(pc, cbtID)
				if !feieOK && pc.TaxResidencyCountryID != 0 {
					if curEnt := ws.Entities.Get(pc.TaxResidencyCountryID); curEnt != nil {
						if curCC, okCur, _ := kernel.GetComponent[CountryComponent](curEnt, comps, CompCountry); okCur && !strings.EqualFold(curCC.ISO3, taxCC.ISO3) {
							feieOK = true
						}
					}
				}
				if feieOK {
					out.USFEIEApplied = true
					grossUSD := ConvertCurrencyFX(ws, gross, ccy, resCcy)
					if grossUSD <= monthlyCapUSD {
						taxableLocal = 0
					} else {
						excessUSD := grossUSD - monthlyCapUSD
						taxableLocal = ConvertCurrencyFX(ws, excessUSD, resCcy, ccy)
						if taxableLocal > gross {
							taxableLocal = gross
						}
					}
				}
			}
			if taxableLocal > 0 {
				usMedAnchor := resolveCountryMedianWageInCurrency(ws, cbtCC, ccy)
				usTaxLocal, _ := ComputeProgressivePIT(taxableLocal, usMedAnchor, usRate, cbtCC.TaxRegime)
				if usTaxLocal > pitAmt {
					residual := usTaxLocal - pitAmt
					if residual > net {
						residual = net
					}
					if residual > 0 {
						out.USResidualLocal = residual
						net -= residual
					}
				}
			}
		}
	}

	if pc.ReligionID != "" && !pc.ChurchTaxOptOut {
		if chTax := ComputeMonthlyChurchTax(taxCC.ISO3, cityDefID, ReligionID(pc.ReligionID), pc.ChurchTaxOptOut, gross, pitAmt); chTax > 0 && chTax <= net {
			out.ChurchTaxLocal = chTax
			net -= chTax
		}
	}
	out.NetLocal = net
	if gross > 0 {
		out.EffectiveTotalRate = float64(gross-net) / float64(gross)
	}
	return out
}

// CapitalGainsTaxBreakdown summarizes projected capital gains tax split without mutating state.
type CapitalGainsTaxBreakdown struct {
	GainLocal       kernel.Amount
	HostTaxLocal    kernel.Amount
	USResidualLocal kernel.Amount
	TotalTaxLocal   kernel.Amount
	EffectiveRate   float64
	HostExempt      bool
}

// EstimateCapitalGainsTaxBreakdown projects capital gains tax for a given country using the exact same
// holding-period exemption and US CBT residual logic as ComputeCapitalGainsTaxSplitWithHolding.
func EstimateCapitalGainsTaxBreakdown(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	pc PersonComponent,
	taxCC CountryComponent,
	gain kernel.Amount,
	heldMonths int,
	isProperty bool,
	assumeExpatForeignExempt bool,
) CapitalGainsTaxBreakdown {
	out := CapitalGainsTaxBreakdown{GainLocal: gain}
	if ws == nil || comps == nil || gain <= 0 {
		return out
	}
	hostRate := taxCC.CapGainsTaxRate
	if assumeExpatForeignExempt {
		hostRate = 0
		out.HostExempt = true
	} else if IsZeroPITISO(taxCC.ISO3) && hostRate == 0 {
		out.HostExempt = true
	} else {
		// Honor holding-period exemptions matching ComputeCapitalGainsTaxSplitWithHolding.
		if isProperty && taxCC.PropCGTExemptMonths > 0 && heldMonths >= taxCC.PropCGTExemptMonths {
			hostRate = 0
			out.HostExempt = true
		} else if !isProperty && taxCC.EqCGTExemptMonths > 0 && heldMonths >= taxCC.EqCGTExemptMonths {
			hostRate = 0
			out.HostExempt = true
		}
	}
	if hostRate < 0 {
		hostRate = 0
	} else if hostRate > 0.55 {
		hostRate = 0.55
	}
	if hostRate > 0 {
		bps := int64(math.Round(hostRate * 10_000))
		if amt, err := kernel.MulDiv(gain, bps, 10_000); err == nil && amt > 0 {
			out.HostTaxLocal = amt
		}
	}

	// US Citizenship-Based Taxation: capital gains are NOT excluded by FEIE.
	citISO := ""
	if pc.CitizenshipCountryID != 0 {
		if citEnt := ws.Entities.Get(pc.CitizenshipCountryID); citEnt != nil {
			if citCC, okCit, _ := kernel.GetComponent[CountryComponent](citEnt, comps, CompCountry); okCit {
				citISO = citCC.ISO3
			}
		}
	}
	if !strings.EqualFold(taxCC.ISO3, "USA") && HasCitizenship(pc, citISO, "USA") {
		if _, usCC, hasUS := ResolveCountryByISO(ws, comps, "USA"); hasUS && usCC.CapGainsTaxRate > 0 {
			usBps := int64(math.Round(clampApt(usCC.CapGainsTaxRate, 0, 0.55) * 10_000))
			if usTax, err := kernel.MulDiv(gain, usBps, 10_000); err == nil && usTax > out.HostTaxLocal {
				out.USResidualLocal = usTax - out.HostTaxLocal
			}
		}
	}
	out.TotalTaxLocal = out.HostTaxLocal + out.USResidualLocal
	if out.TotalTaxLocal > gain {
		out.TotalTaxLocal = gain
	}
	out.EffectiveRate = float64(out.TotalTaxLocal) / float64(gain)
	return out
}
