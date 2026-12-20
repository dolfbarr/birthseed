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
	if expatRegimeActive {
		rate = expatFlatRate
		out.ExpatRegimeApplied = true
	} else if IsTerritorialTaxISO(taxCC.ISO3) && isForeignEmployer {
		rate = 0
		out.TerritorialApplied = true
	}
	if rate < 0 {
		rate = 0
	} else if rate > 0.65 {
		rate = 0.65
	}
	out.EffectiveHostRate = rate

	net := gross
	var pitAmt kernel.Amount
	taxBps := int64(math.Round(rate * 10_000))
	if taxBps > 0 {
		if taxAmt, err := kernel.MulDiv(gross, taxBps, 10_000); err == nil && taxAmt > 0 {
			if taxAmt > net {
				taxAmt = net
			}
			pitAmt = taxAmt
			out.HostPITLocal = pitAmt
			net -= pitAmt
		}
	}

	// US Citizenship-Based Taxation (G2): FEIE on foreign earned wage up to CPI-indexed cap + FTC residual.
	citISO := ""
	if pc.CitizenshipCountryID != 0 {
		if citEnt := ws.Entities.Get(pc.CitizenshipCountryID); citEnt != nil {
			if citCC, okCit, _ := kernel.GetComponent[CountryComponent](citEnt, comps, CompCountry); okCit {
				citISO = citCC.ISO3
			}
		}
	}
	if !strings.EqualFold(taxCC.ISO3, "USA") && HasCitizenship(pc, citISO, "USA") {
		if usID, usCC, hasUS := ResolveCountryByISO(ws, comps, "USA"); hasUS {
			out.USTreasuryID = usCC.TreasuryID
			usRate := usCC.IncomeTaxRate
			if usRate < 0 {
				usRate = 0
			} else if usRate > 0.65 {
				usRate = 0.65
			}
			monthlyCapUSD := FEIEAnnualCapUSD(usCC.CPIIndex) / 12
			out.USFEIECapMonthlyUSD = monthlyCapUSD
			if usRate > 0 {
				taxableLocal := gross
				if isEarned && (QualifiesForUSFEIE(pc, usID) || !strings.EqualFold(taxCC.ISO3, "USA")) {
					// When projecting a foreign residency for a US citizen, check actual FEIE status if comparing current country,
					// or treat a non-US residency projection as FEIE-eligible when evaluating a foreign move.
					feieOK := QualifiesForUSFEIE(pc, usID)
					if !feieOK && pc.TaxResidencyCountryID != 0 {
						if curEnt := ws.Entities.Get(pc.TaxResidencyCountryID); curEnt != nil {
							if curCC, okCur, _ := kernel.GetComponent[CountryComponent](curEnt, comps, CompCountry); okCur && !strings.EqualFold(curCC.ISO3, taxCC.ISO3) {
								feieOK = true
							}
						}
					}
					if feieOK {
						out.USFEIEApplied = true
						grossUSD := ConvertCurrencyFX(ws, gross, ccy, kernel.ReserveCurrency)
						if grossUSD <= monthlyCapUSD {
							taxableLocal = 0
						} else {
							excessUSD := grossUSD - monthlyCapUSD
							taxableLocal = ConvertCurrencyFX(ws, excessUSD, kernel.ReserveCurrency, ccy)
							if taxableLocal > gross {
								taxableLocal = gross
							}
						}
					}
				}
				if taxableLocal > 0 {
					usBps := int64(math.Round(usRate * 10_000))
					if usTaxLocal, err := kernel.MulDiv(taxableLocal, usBps, 10_000); err == nil && usTaxLocal > pitAmt {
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
