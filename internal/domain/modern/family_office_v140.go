package modern

import (
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// Family Office, Land Development, HELOC, and Capital Tax Ledger constants (v1.4.0).
const (
	FOTierSFO = "sfo"
	FOTierMFO = "mfo"

	FOStrategyMultiAsset    = "multi_asset"
	FOStrategyGrowthVC      = "growth_vc"
	FOStrategyRealEstateDev = "real_estate_dev"

	FOMinNetWorthUSD    kernel.Amount = 1_000_000_000 // $10,000,000 real 2026 USD
	FOMinGPSeedUSD      kernel.Amount = 200_000_000   // $2,000,000 real 2026 USD
	FOSetupLegalFeeUSD  kernel.Amount = 15_000_000    // $150,000 real 2026 USD
	FOBaseMonthlyOpExUS kernel.Amount = 2_500_000     // $25,000/mo real 2026 USD
	FOMaxLPToGPRatio                  = 5
	FOMaxRaiseCapUSD    kernel.Amount = 25_000_000_000 // $250,000,000 real 2026 USD
	FOFundraiseCooldown kernel.Tick   = 24
	FOMFOTrackMonths    kernel.Tick   = 24
	FOMgmtFeeQtrBps     int64         = 50    // 0.50%/quarter = 2.00%/yr
	FOCarryRateBps      int64         = 2000  // 20% European carry
	FOHurdleAnnualBps   int64         = 10800 // 8% preferred hurdle
	FOLPLockupTicks     kernel.Tick   = 36

	LandDevPhasePermitting   = "permitting"
	LandDevPhaseConstruction = "construction"
	LandDevMaxCLTCPct        = 65

	HELOCMinCreditScore     = 660
	HELOCMaxCLTV            = 0.80
	HELOCPrimaryPrimeCLTV   = 0.85
	HELOCFreezeCLTV         = 0.90
	HELOCBaseSpread         = 0.0225
	HELOCDrawPeriodMonths   = 120
	HELOCRepayPeriodMonths  = 120
	WashSaleWindowTicks     = 1       // 30-day window = 1 monthly tick
	USACapLossOrdinaryCapUS = 300_000 // $3,000 real 2026 USD/yr
)

// EnsureTaxLedger initializes and returns a non-nil CapitalTaxLedger for year.
func EnsureTaxLedger(tl **CapitalTaxLedger, year int) *CapitalTaxLedger {
	if *tl == nil {
		*tl = &CapitalTaxLedger{TaxYear: year}
	}
	if (*tl).TaxYear == 0 {
		(*tl).TaxYear = year
	}
	if (*tl).YTDRealizedGain == nil {
		(*tl).YTDRealizedGain = make(map[kernel.ResourceID]kernel.Amount)
	}
	if (*tl).YTDRealizedLoss == nil {
		(*tl).YTDRealizedLoss = make(map[kernel.ResourceID]kernel.Amount)
	}
	if (*tl).LossCarryforward == nil {
		(*tl).LossCarryforward = make(map[kernel.ResourceID]kernel.Amount)
	}
	if (*tl).WashSaleLocks == nil {
		(*tl).WashSaleLocks = make(map[kernel.EntityID]kernel.Tick)
	}
	if (*tl).WashSaleLossByMkt == nil {
		(*tl).WashSaleLossByMkt = make(map[kernel.EntityID]kernel.Amount)
	}
	return *tl
}

// BookCapitalGainOrLoss updates the actor/FO CapitalTaxLedger for a realized disposal and returns the
// net taxable gain after offsetting against YTD realized losses and prior-year LossCarryforward.
// If gross < costBasis, records the realized loss (and sets a wash-sale lock if marketID != 0) and returns 0.
func BookCapitalGainOrLoss(tl **CapitalTaxLedger, year int, tick kernel.Tick, ccy kernel.ResourceID, marketID kernel.EntityID, gross, costBasis kernel.Amount) (netTaxableGain kernel.Amount, lossBooked kernel.Amount) {
	led := EnsureTaxLedger(tl, year)
	if gross <= costBasis {
		loss := costBasis - gross
		if loss > 0 {
			led.YTDRealizedLoss[ccy] += loss
			if marketID != 0 {
				led.WashSaleLocks[marketID] = tick
				led.WashSaleLossByMkt[marketID] += loss
			}
		}
		return 0, loss
	}
	gain := gross - costBasis
	led.YTDRealizedGain[ccy] += gain

	// Offset sequentially against YTD realized losses first, then prior-year carryforward.
	remaining := gain
	if ytdLoss := led.YTDRealizedLoss[ccy]; ytdLoss > 0 && remaining > 0 {
		used := min(ytdLoss, remaining)
		led.YTDRealizedLoss[ccy] -= used
		remaining -= used
	}
	if cf := led.LossCarryforward[ccy]; cf > 0 && remaining > 0 {
		used := min(cf, remaining)
		led.LossCarryforward[ccy] -= used
		remaining -= used
	}
	return remaining, 0
}

// ApplyWashSaleOnBuy checks whether repurchasing marketID within WashSaleWindowTicks of a loss sale
// triggers wash-sale disallowance. Returns the disallowed loss shifted into the new lot's cost basis.
func ApplyWashSaleOnBuy(tl *CapitalTaxLedger, tick kernel.Tick, ccy kernel.ResourceID, marketID kernel.EntityID, buyCost kernel.Amount) kernel.Amount {
	if tl == nil || marketID == 0 || buyCost <= 0 {
		return 0
	}
	lockTick, ok := tl.WashSaleLocks[marketID]
	if !ok || tick > lockTick+WashSaleWindowTicks {
		return 0
	}
	recentLoss := tl.WashSaleLossByMkt[marketID]
	if recentLoss <= 0 {
		return 0
	}
	ytdAvail := tl.YTDRealizedLoss[ccy]
	if ytdAvail <= 0 {
		return 0
	}
	disallowed := min(buyCost, min(recentLoss, ytdAvail))
	if disallowed <= 0 {
		return 0
	}
	tl.YTDRealizedLoss[ccy] -= disallowed
	tl.WashSaleLossByMkt[marketID] -= disallowed
	if tl.WashSaleLossByMkt[marketID] <= 0 {
		delete(tl.WashSaleLossByMkt, marketID)
	}
	return disallowed
}

// RolloverTaxLedgerAnnual rolls unused YTD realized losses into LossCarryforward at year-end,
// returning any USA-style ordinary-income loss deduction credit (up to $3,000 real USD equiv).
func RolloverTaxLedgerAnnual(tl *CapitalTaxLedger, nextYear int, iso3 string, localCcy kernel.ResourceID, capLocal kernel.Amount) (ordinaryOffsetLocal kernel.Amount) {
	if tl == nil {
		return 0
	}
	ccys := make([]kernel.ResourceID, 0, len(tl.YTDRealizedLoss))
	for ccy := range tl.YTDRealizedLoss {
		ccys = append(ccys, ccy)
	}
	slices.Sort(ccys)
	if tl.LossCarryforward == nil {
		tl.LossCarryforward = make(map[kernel.ResourceID]kernel.Amount)
	}
	for _, ccy := range ccys {
		rem := tl.YTDRealizedLoss[ccy]
		if rem <= 0 {
			continue
		}
		if iso3 == "USA" && ccy == localCcy && capLocal > 0 && ordinaryOffsetLocal == 0 {
			used := min(rem, capLocal)
			ordinaryOffsetLocal = used
			rem -= used
		}
		if rem > 0 {
			tl.LossCarryforward[ccy] += rem
		}
	}
	tl.YTDRealizedGain = make(map[kernel.ResourceID]kernel.Amount)
	tl.YTDRealizedLoss = make(map[kernel.ResourceID]kernel.Amount)
	tl.WashSaleLossByMkt = make(map[kernel.EntityID]kernel.Amount)
	tl.TaxYear = nextYear
	return ordinaryOffsetLocal
}

// ComputeFamilyOfficeNAV computes total net asset value (in FO currency) across cash, markets,
// bonds/CDs, properties, and business stakes held by foEntID minus any loans owed by foEntID.
func ComputeFamilyOfficeNAV(ws *kernel.WorldState, comps *kernel.ComponentRegistry, foEntID kernel.EntityID, foCcy kernel.ResourceID) (totalNAV kernel.Amount, liquidCash kernel.Amount) {
	if ws == nil || foEntID == 0 {
		return 0, 0
	}
	// Multi-currency cash on the Family Office ledger account.
	if acc := ws.Ledger.Accounts[foEntID]; len(acc) > 0 {
		ccys := make([]kernel.ResourceID, 0, len(acc))
		for r := range acc {
			ccys = append(ccys, r)
		}
		slices.Sort(ccys)
		for _, ccy := range ccys {
			bal := ws.Ledger.Balance(foEntID, ccy)
			if bal <= 0 {
				continue
			}
			conv := ConvertCurrencyFX(ws, bal, ccy, foCcy)
			totalNAV += conv
			if ccy == foCcy {
				liquidCash += bal
			}
		}
	}
	// Owned assets via RelOwns.
	for _, edge := range ws.Graph.Outgoing(foEntID, kernel.RelOwns) {
		target := ws.Entities.Get(edge.To)
		if target == nil || !target.Alive {
			continue
		}
		switch target.Kind {
		case kernel.KindMarket:
			qty := int64(edge.Meta["qty_millis"])
			if qty <= 0 {
				continue
			}
			if mc, ok, _ := kernel.GetComponent[MarketComponent](target, comps, CompMarket); ok && mc.Price > 0 {
				if val, err := kernel.MulDiv(mc.Price, qty, 1000); err == nil && val > 0 {
					totalNAV += ConvertCurrencyFX(ws, val, mc.Currency, foCcy)
				}
			}
		case kernel.KindItem:
			if dc, ok, _ := kernel.GetComponent[DepositComponent](target, comps, CompDeposit); ok && dc.Principal > 0 {
				totalNAV += ConvertCurrencyFX(ws, dc.Principal+dc.AccruedInterest, dc.Currency, foCcy)
			} else if bc, ok, _ := kernel.GetComponent[BondHoldingComponent](target, comps, CompBond); ok && bc.Principal > 0 {
				val := EstimateBondMarketValue(ws, comps, bc)
				totalNAV += ConvertCurrencyFX(ws, val, bc.Currency, foCcy)
			}
		case kernel.KindProperty:
			if prop, ok, _ := kernel.GetComponent[PropertyComponent](target, comps, CompProperty); ok && prop.CurrentValue > 0 {
				totalNAV += ConvertCurrencyFX(ws, prop.CurrentValue, prop.Currency, foCcy)
			}
		case kernel.KindBusiness:
			if fc, ok, _ := kernel.GetComponent[FirmComponent](target, comps, CompFirm); ok {
				bizCash := ws.Ledger.Balance(target.ID, fc.Currency)
				ev := ComputeFirmEquityValue(fc, bizCash)
				for _, h := range fc.CapTable {
					if h.Active && h.HolderID == foEntID && h.EquityBps > 0 {
						if share, err := kernel.MulDiv(ev, h.EquityBps, 10_000); err == nil && share > 0 {
							totalNAV += ConvertCurrencyFX(ws, share, fc.Currency, foCcy)
						}
					}
				}
			}
		default:
		}
	}
	// Subtract any loans owed by the Family Office.
	for _, edge := range ws.Graph.Outgoing(foEntID, kernel.RelOwes) {
		lEnt := ws.Entities.Get(edge.To)
		if lEnt == nil || !lEnt.Alive || lEnt.Kind != kernel.KindLoan {
			continue
		}
		if lc, ok, _ := kernel.GetComponent[LoanComponent](lEnt, comps, CompLoan); ok && lc.RemainingPrincipal > 0 {
			totalNAV -= ConvertCurrencyFX(ws, lc.RemainingPrincipal, lc.Currency, foCcy)
		}
	}
	if totalNAV < 0 {
		totalNAV = 0
	}
	return totalNAV, liquidCash
}

// ComputeFamilyOfficeGPEquity returns the owner's GP equity claim inside the Family Office (in FO currency).
func ComputeFamilyOfficeGPEquity(totalNAV kernel.Amount, fo FamilyOfficeComponent) kernel.Amount {
	gpEq := totalNAV - fo.ExternalLPNAV
	if gpEq < 0 {
		gpEq = 0
	}
	return gpEq + fo.AccruedCarry
}

// ComputeFOMaxLPFundraiseUSD computes deterministic external LP fundraising capacity in USD minor units.
func ComputeFOMaxLPFundraiseUSD(gpCapitalUSD kernel.Amount, reputation float64, creditCrisis bool) kernel.Amount {
	if gpCapitalUSD <= 0 {
		return 0
	}
	byGP := gpCapitalUSD * FOMaxLPToGPRatio
	repFactor := math.Max(0.40, math.Min(1.25, 0.50+reputation/100.0))
	macroFactor := 1.0
	if creditCrisis {
		macroFactor = 0.35
	}
	capByRep := kernel.Amount(math.Round(float64(FOMaxRaiseCapUSD) * repFactor * macroFactor))
	if byGP < capByRep {
		return byGP
	}
	return capByRep
}

// ComputeQuarterlyFOMgmtFee computes the 2%/yr (50 bps/quarter) management fee on ExternalLPCapital.
func ComputeQuarterlyFOMgmtFee(externalLPCapital kernel.Amount) kernel.Amount {
	if externalLPCapital <= 0 {
		return 0
	}
	fee, err := kernel.MulDiv(externalLPCapital, FOMgmtFeeQtrBps, 10_000)
	if err != nil || fee < 0 {
		return 0
	}
	return fee
}

// ComputeAnnualFOCarry computes European-waterfall 20% carried interest above an 8% annual hurdle and HWM.
func ComputeAnnualFOCarry(externalLPNAV, highWaterMark kernel.Amount) (carry kernel.Amount, newHWM kernel.Amount) {
	if externalLPNAV <= 0 || highWaterMark <= 0 {
		return 0, highWaterMark
	}
	hurdle, err := kernel.MulDiv(highWaterMark, FOHurdleAnnualBps, 10_000)
	if err != nil || externalLPNAV <= hurdle {
		return 0, highWaterMark
	}
	excess := externalLPNAV - hurdle
	carry, err = kernel.MulDiv(excess, FOCarryRateBps, 10_000)
	if err != nil || carry <= 0 {
		return 0, highWaterMark
	}
	newHWM = externalLPNAV - carry
	if newHWM < highWaterMark {
		newHWM = highWaterMark
	}
	return carry, newHWM
}

// LandDevSpec describes permitting/construction schedule, budget, and completed yield margin for ground-up land development.
type LandDevSpec struct {
	TargetClass       string
	TargetTier        string
	PermitMonths      int
	BuildMonths       int
	HardBudgetLocal   kernel.Amount
	PermitFeeLocal    kernel.Amount
	DevMarginBps      int64 // 11800..13200
	TotalUnits        int
	CapacityHeadcount int
}

// ComputeLandDevSpec validates land grade -> target building class/tier eligibility and returns development economics.
func ComputeLandDevSpec(landTier, targetClass, targetTier string, landCurrentValue kernel.Amount, rezonedBonusBps int64) (LandDevSpec, bool) {
	if landCurrentValue <= 0 {
		return LandDevSpec{}, false
	}
	var buildMult float64
	var permitMo, buildMo, units, capHC int
	var marginBps int64

	switch landTier {
	case LandGradeSmallPlot:
		switch targetClass {
		case PropClassResidential:
			if targetTier == "" {
				targetTier = TierSuburban
			}
			buildMult, permitMo, buildMo, units, capHC, marginBps = 2.4, 3, 12, 1, 0, 12000
		case PropClassMultifamily:
			targetTier = MFGrade4Plex
			buildMult, permitMo, buildMo, units, capHC, marginBps = 3.2, 4, 15, 4, 0, 12600
		case PropClassRetail:
			targetTier = CommGradeSmall
			buildMult, permitMo, buildMo, units, capHC, marginBps = 2.8, 4, 14, 1, 15, 12400
		default:
			return LandDevSpec{}, false
		}
	case LandGradeCropland, LandGradeTimberland:
		switch targetClass {
		case PropClassMultifamily:
			if targetTier == "" {
				targetTier = MFGrade12Unit
			}
			buildMult, permitMo, buildMo, units, capHC, marginBps = 3.6, 5, 20, 12, 0, 12800
		case PropClassOffice:
			if targetTier == "" {
				targetTier = CommGradeMid
			}
			buildMult, permitMo, buildMo, units, capHC, marginBps = 4.0, 6, 24, 1, 60, 13000
		case PropClassWarehouse:
			if targetTier == "" {
				targetTier = CommGradeMid
			}
			buildMult, permitMo, buildMo, units, capHC, marginBps = 3.0, 4, 16, 1, 45, 12500
		default:
			return LandDevSpec{}, false
		}
	default:
		return LandDevSpec{}, false
	}
	if rezonedBonusBps > 0 {
		if permitMo > 2 {
			permitMo--
		}
		marginBps += min(int64(400), rezonedBonusBps/5)
	}
	if marginBps > 13200 {
		marginBps = 13200
	}
	hardBudget := kernel.Amount(math.Round(float64(landCurrentValue) * buildMult))
	if hardBudget < 10_000 {
		hardBudget = 10_000
	}
	permitFee, _ := kernel.MulDiv(hardBudget, 1000, 10_000) // 10% permitting fee
	if permitFee < 100 {
		permitFee = 100
	}
	return LandDevSpec{
		TargetClass:       targetClass,
		TargetTier:        targetTier,
		PermitMonths:      permitMo,
		BuildMonths:       buildMo,
		HardBudgetLocal:   hardBudget,
		PermitFeeLocal:    permitFee,
		DevMarginBps:      marginBps,
		TotalUnits:        units,
		CapacityHeadcount: capHC,
	}, true
}

// ComputeHELOCMaxLimit computes the maximum allowable HELOC balance given property value, senior mortgage debt,
// primary status, and credit score, freezing new draws when CLTV > 0.90.
func ComputeHELOCMaxLimit(propValue, seniorDebt, currentHELOC kernel.Amount, isPrimary bool, creditScore int) (maxLimit kernel.Amount, frozen bool) {
	if propValue <= 0 {
		return 0, true
	}
	cltv := float64(seniorDebt+currentHELOC) / float64(propValue)
	if cltv > HELOCFreezeCLTV {
		return currentHELOC, true
	}
	capRatio := HELOCMaxCLTV
	if isPrimary && creditScore >= 720 {
		capRatio = HELOCPrimaryPrimeCLTV
	}
	maxTotal := kernel.Amount(math.Floor(float64(propValue) * capRatio))
	if maxTotal <= seniorDebt {
		return 0, false
	}
	return maxTotal - seniorDebt, false
}

// ComputeHELOCAnnualRate computes variable HELOC APR from policy rate, credit score, and macro credit spread.
func ComputeHELOCAnnualRate(policyRate float64, creditScore int, macroCreditSpread float64) float64 {
	r := policyRate + HELOCBaseSpread + CreditScoreRateSpread(float64(creditScore)) + macroCreditSpread
	if r < 0.035 {
		return 0.035
	}
	if r > 0.36 {
		return 0.36
	}
	return r
}

// ComputeHELOCMonthlyMinPayment computes interest-only payment during the 120m draw period and amortizing thereafter.
func ComputeHELOCMonthlyMinPayment(lc LoanComponent) kernel.Amount {
	if lc.RemainingPrincipal <= 0 {
		return 0
	}
	if lc.RemainingMonths > HELOCRepayPeriodMonths {
		return MonthlyLoanInterest(lc.RemainingPrincipal, lc.AnnualRate)
	}
	rem := lc.RemainingMonths
	if rem < 1 {
		rem = 1
	}
	return AmortizedMonthlyPayment(lc.RemainingPrincipal, lc.AnnualRate, rem)
}
