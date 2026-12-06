package modern

import (
	"math"
	"strings"

	"worldline/internal/kernel"
)

// DigitalNomadPolicy encodes real-world DNV income/savings gates, permit duration,
// statutory cooling-off, and special income tax exemptions (v0.14.2 §5.2).
type DigitalNomadPolicy struct {
	Eligible            bool
	MinMonthlyIncomeUSD kernel.Amount
	MinSavingsUSD       kernel.Amount
	DurationMonths      int
	RenewableLeft       int
	CoolingOffMonths    int
	VisaFeeUSD          kernel.Amount
	TaxExemptDNV        bool
	RequiresSavingsOnly bool
}

var territorialTaxISOs = map[string]bool{
	"ARE": true, "BHR": true, "BHS": true, "BMU": true, "CRI": true,
	"CYM": true, "GEO": true, "HKG": true, "KWT": true, "MCO": true,
	"MYS": true, "OMN": true, "PAN": true, "QAT": true, "SAU": true,
	"SGP": true, "THA": true,
}

var regionalDNVHubs = map[string]bool{
	"BRA": true, "COL": true, "CYP": true, "CZE": true, "GEO": true,
	"GRC": true, "HUN": true, "IDN": true, "ITA": true, "MEX": true,
	"MLT": true, "MYS": true, "TUR": true,
}

// IsTerritorialTaxISO reports whether iso3 taxes only locally sourced income
// (or exempts foreign remote wages / foreign equity gains under territorial rules).
func IsTerritorialTaxISO(iso3 string) bool {
	return territorialTaxISOs[strings.ToUpper(strings.TrimSpace(iso3))]
}

// ICTDurationForISO returns initial term, statutory max cap, and post-cap cooling-off months
// for Intra-Company Transfers (USA L-1A/L-1B, EU ICT Directive 2014/66/EU, or general ICT).
func ICTDurationForISO(iso3 string, isManager bool) (initialMo, maxMo, coolingOffMo int) {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	if u == "USA" {
		if isManager {
			return 36, 84, 12
		}
		return 36, 60, 12
	}
	if members := mobilityBlocMembers[BlocEUEEA]; members != nil && members[u] {
		return 36, 36, 6
	}
	return 36, 60, 6
}

// ComputeICTOdds computes Intra-Company Transfer approval log-odds anchored at p0 = 0.82.
func ComputeICTOdds(perf float64, rung int, rep, charisma, sanctionRisk float64, profitableStreak int) LogOddsResult {
	var factors []LogOddsFactor
	if perf > 68 {
		delta := math.Min(0.80, (perf-68.0)*0.03)
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.ict_perf", LogOddsDelta: delta})
	}
	if rung >= 4 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.ict_manager", LogOddsDelta: 0.35})
	}
	rcDelta := math.Max(-0.15, math.Min(0.25, ((rep-50.0)*0.0025)+((charisma-10.0)*0.025)))
	if math.Abs(rcDelta) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.reputation", LogOddsDelta: rcDelta})
	}
	if profitableStreak >= 6 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.ict_profit", LogOddsDelta: 0.20})
	}
	if sanctionRisk >= 0.50 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.origin_crisis", LogOddsDelta: -1.50})
	}
	return ComputeLogOdds(0.82, factors, 0.15, 0.96)
}

// ComputeExpatSalary computes MNC transfer salary re-benchmarking and 24m monthly expat stipend:
// salary = max(targetRoleSalary, 0.90*oldSalaryFXConverted), stipend = 0.15*targetCityMedianWage.
func ComputeExpatSalary(targetRoleSalary, oldSalaryFXConverted, targetCityMedianWage kernel.Amount) (newSalary, monthlyStipend kernel.Amount) {
	newSalary = targetRoleSalary
	if oldSalaryFXConverted > 0 {
		if floorPay, err := kernel.MulDiv(oldSalaryFXConverted, 90, 100); err == nil && floorPay > newSalary {
			newSalary = floorPay
		}
	}
	if targetCityMedianWage > 0 {
		if st, err := kernel.MulDiv(targetCityMedianWage, 15, 100); err == nil && st > 0 {
			monthlyStipend = st
		}
	}
	return newSalary, monthlyStipend
}

// DigitalNomadPolicyForISO returns country-specific DNV thresholds, durations, and tax flags.
func DigitalNomadPolicyForISO(iso3 string, targetMedianWageUSD kernel.Amount) DigitalNomadPolicy {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	switch u {
	case "ESP":
		return DigitalNomadPolicy{Eligible: true, MinMonthlyIncomeUSD: 310_000, DurationMonths: 12, RenewableLeft: 2, VisaFeeUSD: 12_000}
	case "PRT":
		return DigitalNomadPolicy{Eligible: true, MinMonthlyIncomeUSD: 400_000, MinSavingsUSD: 1_200_000, DurationMonths: 24, RenewableLeft: 1, VisaFeeUSD: 15_000}
	case "EST":
		return DigitalNomadPolicy{Eligible: true, MinMonthlyIncomeUSD: 490_000, DurationMonths: 12, RenewableLeft: 0, VisaFeeUSD: 12_000}
	case "HRV":
		return DigitalNomadPolicy{Eligible: true, MinMonthlyIncomeUSD: 395_000, MinSavingsUSD: 4_740_000, DurationMonths: 18, RenewableLeft: 0, CoolingOffMonths: 6, VisaFeeUSD: 11_000, TaxExemptDNV: true}
	case "THA":
		return DigitalNomadPolicy{Eligible: true, MinSavingsUSD: 1_450_000, DurationMonths: 60, RenewableLeft: 0, VisaFeeUSD: 30_000, RequiresSavingsOnly: true}
	case "ARE":
		return DigitalNomadPolicy{Eligible: true, MinMonthlyIncomeUSD: 350_000, DurationMonths: 12, RenewableLeft: 3, VisaFeeUSD: 60_000}
	case "JPN":
		return DigitalNomadPolicy{Eligible: true, MinMonthlyIncomeUSD: 550_000, DurationMonths: 6, RenewableLeft: 0, VisaFeeUSD: 6_000}
	case "KOR":
		return DigitalNomadPolicy{Eligible: true, MinMonthlyIncomeUSD: 550_000, DurationMonths: 12, RenewableLeft: 1, VisaFeeUSD: 10_000}
	}
	if regionalDNVHubs[u] {
		minInc := kernel.Amount(250_000)
		if targetMedianWageUSD > 0 {
			if scaled, err := kernel.MulDiv(targetMedianWageUSD, 250, 100); err == nil {
				minInc = scaled
			}
		}
		if minInc < 150_000 {
			minInc = 150_000
		} else if minInc > 450_000 {
			minInc = 450_000
		}
		return DigitalNomadPolicy{Eligible: true, MinMonthlyIncomeUSD: minInc, DurationMonths: 12, RenewableLeft: 2, VisaFeeUSD: 15_000}
	}
	return DigitalNomadPolicy{}
}

// ComputeDNVVisaOdds computes Digital Nomad Visa approval log-odds anchored at p0 = 0.80.
func ComputeDNVVisaOdds(passportTier int, legalStatus string, complianceRisk, sanctionRisk, incomeRatio float64) LogOddsResult {
	var factors []LogOddsFactor
	switch passportTier {
	case 1:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.passport_tier", LogOddsDelta: 0.45})
	case 3:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.passport_tier", LogOddsDelta: -0.25})
	case 4:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.passport_tier", LogOddsDelta: -0.55})
	}
	if incomeRatio >= 1.5 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.dnv_income", LogOddsDelta: math.Min(0.45, (incomeRatio-1.0)*0.25)})
	}
	if legalStatus != "" && legalStatus != LegalStatusClean {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_strict", LogOddsDelta: -1.30})
	} else if complianceRisk >= 50 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_strict", LogOddsDelta: -0.45})
	}
	if sanctionRisk > 0.25 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.origin_crisis", LogOddsDelta: -sanctionRisk * 1.1})
	}
	return ComputeLogOdds(0.80, factors, 0.15, 0.96)
}

// AutoExpatTaxRegimeForArrival selects and auto-applies the optimal legal special expat, non-dom,
// DNV-exempt, or territorial tax regime upon arrival (Decision A1, §5.3 Rule 3).
func AutoExpatTaxRegimeForArrival(iso3, sectorID string, edu float64, visaKind string) (regime string, flatRate float64, durationMo int, foreignPassiveExempt bool) {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	isWorkArrival := visaKind == VisaICT || visaKind == VisaSkilledWork || visaKind == VisaFreeMovement || visaKind == VisaCitizen || visaKind == VisaSpouseFamily
	isDNVOrWork := isWorkArrival || visaKind == VisaDigitalNomad
	switch u {
	case "ESP":
		if isDNVOrWork {
			return TaxRegimeSpecialExpat, 0.24, 72, true
		}
	case "PRT":
		if isDNVOrWork && (sectorID == "tech" || sectorID == "science" || sectorID == "healthcare") && edu >= 60 {
			return TaxRegimeSpecialExpat, 0.20, 120, true
		}
	case "NLD":
		if isWorkArrival {
			return TaxRegimeSpecialExpat, 0.26, 60, false
		}
	case "ITA":
		if isWorkArrival {
			return TaxRegimeSpecialExpat, 0.22, 60, false
		}
	case "HRV":
		if visaKind == VisaDigitalNomad {
			return TaxRegimeExemptDNV, 0.00, 18, true
		}
	}
	if IsTerritorialTaxISO(u) {
		return TaxRegimeTerritorial, 0.00, 0, true
	}
	return TaxRegimeWorldwide, 0, 0, false
}

// FEIEAnnualCapUSD returns the CPI-indexed Foreign Earned Income Exclusion cap ($130,000/yr in 2026 USD cents).
func FEIEAnnualCapUSD(usCPI float64) kernel.Amount {
	if usCPI < 1.0 {
		usCPI = 1.0
	}
	return kernel.Amount(math.Round(13_000_000.0 * usCPI))
}

// QualifiesForUSFEIE reports whether a US citizen satisfies Physical Presence (>= 11/12 ticks abroad)
// or Bona Fide foreign tax residency outside USA.
func QualifiesForUSFEIE(pc PersonComponent, usCountryID kernel.EntityID) bool {
	if usCountryID != 0 && pc.TaxResidencyCountryID != 0 && pc.TaxResidencyCountryID != usCountryID {
		return true
	}
	if len(pc.PresenceWindow) >= 11 {
		nonUS := 0
		for _, iso := range pc.PresenceWindow {
			if !strings.EqualFold(iso, "USA") {
				nonUS++
			}
		}
		if nonUS >= 11 {
			return true
		}
	}
	return false
}

// ComputeCapitalGainsTaxSplit calculates host capital-gains tax (honoring foreign passive shields on
// Beckham/IFICI/HRV/Territorial regimes) plus US Citizenship-Based FTC residual (no FEIE on cap gains).
func ComputeCapitalGainsTaxSplit(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	pc PersonComponent,
	assetCountryID kernel.EntityID,
	gain kernel.Amount,
) (hostTax kernel.Amount, hostTreasuryID kernel.EntityID, usResidual kernel.Amount, usTreasuryID kernel.EntityID) {
	if ws == nil || comps == nil || gain <= 0 {
		return 0, 0, 0, 0
	}
	var taxCC CountryComponent
	var hasTax bool
	if pc.TaxResidencyCountryID != 0 {
		if tEnt := ws.Entities.Get(pc.TaxResidencyCountryID); tEnt != nil {
			taxCC, hasTax, _ = kernel.GetComponent[CountryComponent](tEnt, comps, CompCountry)
		}
	}

	if hasTax && taxCC.TreasuryID != 0 {
		hostTreasuryID = taxCC.TreasuryID
		foreignAsset := assetCountryID != 0 && pc.TaxResidencyCountryID != 0 && assetCountryID != pc.TaxResidencyCountryID
		exemptForeign := false
		if foreignAsset {
			if IsTerritorialTaxISO(taxCC.ISO3) {
				exemptForeign = true
			} else if av := FindActiveVisa(pc.ActiveVisas, taxCC.ISO3, ws.Clock.Tick); av != nil && av.ExpatTaxActiveUntil > ws.Clock.Tick {
				switch taxCC.ISO3 {
				case "ESP", "PRT", "HRV":
					exemptForeign = true
				}
			}
		}
		if !exemptForeign && taxCC.CapGainsTaxRate > 0 {
			rate := clampApt(taxCC.CapGainsTaxRate, 0, 0.55)
			taxBps := int64(math.Round(rate * 10_000))
			if tAmt, err := kernel.MulDiv(gain, taxBps, 10_000); err == nil && tAmt > 0 {
				hostTax = tAmt
			}
		}
	}

	citISO := ""
	if pc.CitizenshipCountryID != 0 {
		if citEnt := ws.Entities.Get(pc.CitizenshipCountryID); citEnt != nil {
			if citCC, okCit, _ := kernel.GetComponent[CountryComponent](citEnt, comps, CompCountry); okCit {
				citISO = citCC.ISO3
			}
		}
	}
	if (!hasTax || !strings.EqualFold(taxCC.ISO3, "USA")) && HasCitizenship(pc, citISO, "USA") {
		if _, usCC, hasUS := ResolveCountryByISO(ws, comps, "USA"); hasUS && usCC.TreasuryID != 0 && usCC.CapGainsTaxRate > 0 {
			usTreasuryID = usCC.TreasuryID
			usBps := int64(math.Round(clampApt(usCC.CapGainsTaxRate, 0, 0.55) * 10_000))
			if usTotalTax, err := kernel.MulDiv(gain, usBps, 10_000); err == nil && usTotalTax > hostTax {
				usResidual = usTotalTax - hostTax
			}
		}
	}
	return hostTax, hostTreasuryID, usResidual, usTreasuryID
}

// TimezoneDesyncPenalty returns ambient stress, performance cap, annual promo log-odds drag,
// and monthly burnout/layoff friction for cross-border remote timezone mismatch (§5.4).
func TimezoneDesyncPenalty(tzDiff int) (stressDelta, perfCap, promoLogDelta, layoffFrictionProb float64) {
	if tzDiff < 0 {
		tzDiff = -tzDiff
	}
	switch {
	case tzDiff <= 4:
		return 0, 100, 0, 0
	case tzDiff <= 6:
		return 1.0, 100, -0.05, 0
	case tzDiff <= 9:
		return 2.2, 75, -0.15, 0
	default:
		return 3.5, 75, -0.25, 0.025
	}
}

// CountMovesInWindow counts RecentMoveTicks falling within [now-window, now].
func CountMovesInWindow(ticks []kernel.Tick, now, window kernel.Tick) int {
	cutoff := kernel.Tick(0)
	if now > window {
		cutoff = now - window
	}
	cnt := 0
	for _, t := range ticks {
		if t >= cutoff && t <= now {
			cnt++
		}
	}
	return cnt
}

// IsShortStayNomadRent reports whether the actor incurs the +18% furnished short-stay
// nomad rent surcharge under §5.4 (DNV, ShortStay permit, or active NomadBurnout).
func IsShortStayNomadRent(pc PersonComponent, tick kernel.Tick) bool {
	if pc.NomadBurnoutActive {
		return true
	}
	if pc.ResidenceCountryID != 0 {
		for _, v := range pc.ActiveVisas {
			if v.CountryID == pc.ResidenceCountryID && (v.ExpiresAtTick == 0 || tick <= v.ExpiresAtTick || (v.GraceUntilTick > 0 && tick <= v.GraceUntilTick)) {
				if v.Kind == VisaDigitalNomad || v.Kind == VisaShortStay {
					return true
				}
			}
		}
	}
	return false
}
