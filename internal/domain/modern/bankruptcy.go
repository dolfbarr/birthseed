package modern

import (
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

const bankruptcyTermTicks = 36

// InsolvencyMetrics captures FX-normalized household debt, arrears, and voluntary/involuntary bankruptcy eligibility.
type InsolvencyMetrics struct {
	LiquidUSD               kernel.Amount
	LiquidLocal             kernel.Amount
	MonthlyIncomeLocal      kernel.Amount
	MonthlyUpkeepLocal      kernel.Amount
	TotalDebtPrincipalLocal kernel.Amount
	TotalArrearsLocal       kernel.Amount
	MonthlyDebtServiceLocal kernel.Amount
	ArrearsContractCount    int
	BalanceSheetInsolvent   bool
	CanFileVoluntary        bool
	MeetsInvoluntary        bool
}

// BankruptcyResult summarizes deterministic outcomes produced by ExecuteDeepBankruptcy.
type BankruptcyResult struct {
	EquitiesLiquidated       int
	BondsLiquidated          int
	PropertiesLiquidated     int
	ItemsLiquidated          int
	BusinessesLiquidated     int
	OffshoreSweptUSD         kernel.Amount
	RetirementExcessSweptUSD kernel.Amount
	KeptPrimaryHome          bool
	MovedToEmergency         bool
	MovedToParents           bool
	DischargedLocal          kernel.Amount
	SweptToCreditors         kernel.Amount
	UntilTick                kernel.Tick
}

// IsNonDischargeableContractKind identifies statutory obligations that survive bankruptcy discharge
// (taxes, child support, alimony, student loans, and actively serviced secured mortgages/auto loans).
func IsNonDischargeableContractKind(kind string) bool {
	if kind == "tax" || kind == "child_support" || kind == "alimony" || kind == "mortgage" || kind == "auto_loan" {
		return true
	}
	return strings.HasPrefix(kind, "student_loan")
}

// IsBankruptcyExemptItem reports whether an owned durable/plan/credential is protected under bankruptcy exemptions.
func IsBankruptcyExemptItem(def *kernel.ItemDef, resaleLocal, scaledMedianWage kernel.Amount) bool {
	if def == nil {
		return true
	}
	if def.EffectiveSurface() == kernel.SurfaceCredential || def.EffectiveSurface() == kernel.SurfaceSubscription {
		return true
	}
	if def.PricingModel == kernel.PricingAssetTier || def.Slot == "personal_luxury" {
		return false
	}
	if def.Slot == "vehicle" {
		return scaledMedianWage > 0 && resaleLocal <= scaledMedianWage*3/2
	}
	return true
}

// InsolvencyCashThreshold returns the liquid-cash floor below which an indebted household
// is cash-insolvent (closes E-P0-5 $0.01 immunity without penalizing paycheck-to-paycheck solvency).
func InsolvencyCashThreshold(m InsolvencyMetrics, scaledMedianWage kernel.Amount) kernel.Amount {
	tokenFloor := max(scaledMedianWage/20, 100)
	if m.TotalArrearsLocal > 0 {
		if m.MonthlyDebtServiceLocal > tokenFloor {
			return m.MonthlyDebtServiceLocal
		}
		return tokenFloor
	}
	if m.MonthlyDebtServiceLocal > 0 {
		return min(m.MonthlyDebtServiceLocal, tokenFloor)
	}
	return tokenFloor
}

// ComputeInsolvencyMetrics aggregates FX-normalized debt principal, arrears, and debt service for actorID.
func ComputeInsolvencyMetrics(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actorID kernel.EntityID,
	scaledMedianWage kernel.Amount,
	localCcy kernel.ResourceID,
) InsolvencyMetrics {
	var m InsolvencyMetrics
	if ws == nil || comps == nil || actorID == 0 {
		return m
	}
	ent := ws.Entities.Get(actorID)
	if ent == nil || !ent.Alive {
		return m
	}
	pc, hasPC, _ := kernel.BorrowComponent[PersonComponent](ent, comps, CompPerson)
	m.LiquidUSD = ComputeLiquidUSD(ws, actorID)
	m.LiquidLocal = ConvertCurrencyFX(ws, m.LiquidUSD, kernel.ReserveCurrency, localCcy)
	if scaledMedianWage > 0 {
		m.MonthlyUpkeepLocal = (scaledMedianWage * 30) / 100
	}

	var monthlyInc kernel.Amount
	if cc, hasCar, _ := kernel.BorrowComponent[CareerComponent](ent, comps, CompCareer); hasCar && cc.EmployerID != 0 && cc.MonthlySalary > 0 {
		monthlyInc += ConvertCurrencyFX(ws, cc.MonthlySalary, cc.Currency, localCcy)
	}
	if hasPC && pc.WelfareMonthsLeft > 0 && pc.WelfareMonthlyLocal > 0 {
		monthlyInc += ConvertCurrencyFX(ws, pc.WelfareMonthlyLocal, pc.WelfareCurrency, localCcy)
	}
	if hasPC && pc.Retired {
		_, _, _, penMonthly := EstimateMonthlyStatePensionBreakdown(ws, comps, actorID, *pc, pc.PensionClaimAge)
		if penMonthly > 0 {
			resCcy := localCcy
			if resEnt := ws.Entities.Get(pc.ResidenceCountryID); resEnt != nil {
				if resCC, okR, _ := kernel.BorrowComponent[CountryComponent](resEnt, comps, CompCountry); okR && resCC.Currency != "" {
					resCcy = resCC.Currency
				}
			}
			monthlyInc += ConvertCurrencyFX(ws, penMonthly, resCcy, localCcy)
		}
	}
	if ws.Contracts != nil {
		for _, c := range ws.Contracts.InflowsForPayee(actorID) {
			if c.Payee == actorID && c.Amount > 0 {
				monthlyInc += ConvertCurrencyFX(ws, c.Amount, c.Resource, localCcy)
			}
		}
		for _, c := range ws.Contracts.OutflowsForPayer(actorID) {
			if c.Payer != actorID {
				continue
			}
			if c.ArrearsAmount > 0 {
				m.ArrearsContractCount++
				m.TotalArrearsLocal += ConvertCurrencyFX(ws, c.ArrearsAmount, c.Resource, localCcy)
			}
			if c.Kind == "mortgage" || c.Kind == "auto_loan" || c.Kind == "credit_line" ||
				c.Kind == "sbloc" || c.Kind == "moneylender" || c.Kind == "recourse_deficiency" || strings.HasPrefix(c.Kind, "student_loan") {
				m.MonthlyDebtServiceLocal += ConvertCurrencyFX(ws, c.Amount, c.Resource, localCcy)
			} else if c.Kind == "rent" || c.Kind == "living" || c.Kind == "property_tax" || c.Kind == "child_support" || c.Kind == "alimony" {
				m.MonthlyUpkeepLocal += ConvertCurrencyFX(ws, c.Amount, c.Resource, localCcy)
			}
		}
	}
	for _, lid := range SortedLoanIDsForActor(ws, actorID) {
		lEnt := ws.Entities.Get(lid)
		if lEnt == nil || !lEnt.Alive {
			continue
		}
		if lc, okL, _ := kernel.GetComponent[LoanComponent](lEnt, comps, CompLoan); okL && lc.RemainingPrincipal > 0 {
			m.TotalDebtPrincipalLocal += ConvertCurrencyFX(ws, lc.RemainingPrincipal, lc.Currency, localCcy)
		}
	}
	m.MonthlyIncomeLocal = monthlyInc

	incomeBase := monthlyInc
	if incomeBase < scaledMedianWage {
		incomeBase = scaledMedianWage
	}
	if incomeBase <= 0 {
		incomeBase = 100_000
	}
	if m.TotalDebtPrincipalLocal > incomeBase*12 || m.TotalArrearsLocal >= incomeBase*2 {
		m.CanFileVoluntary = true
	}
	distressStreak := 0
	if hasPC {
		distressStreak = pc.DebtDistressStreak
	}
	cashThreshold := InsolvencyCashThreshold(m, scaledMedianWage)
	if (m.TotalDebtPrincipalLocal > 0 || m.TotalArrearsLocal > 0) && m.LiquidLocal < cashThreshold {
		netWorthLocal := ConvertCurrencyFX(ws, EstimateNetWorthUSD(ws, comps, actorID), kernel.ReserveCurrency, localCcy) - m.TotalArrearsLocal
		m.BalanceSheetInsolvent = netWorthLocal <= 0
		if (m.TotalArrearsLocal >= scaledMedianWage*3 && (m.BalanceSheetInsolvent || m.TotalArrearsLocal >= scaledMedianWage*6)) ||
			(m.ArrearsContractCount >= 2 && m.TotalArrearsLocal >= scaledMedianWage && (m.BalanceSheetInsolvent || distressStreak >= 3)) ||
			(distressStreak >= 3 && m.BalanceSheetInsolvent && (m.TotalArrearsLocal > 0 || m.MonthlyDebtServiceLocal > 0)) ||
			(distressStreak >= 6 && m.TotalArrearsLocal >= scaledMedianWage) {
			m.MeetsInvoluntary = true
		}
	}
	return m
}

// ComputeGarnishedBankruptcyAmount returns 20% of monthly net salary strictly above a 0.55x median-wage exempt subsistence floor.
func ComputeGarnishedBankruptcyAmount(netSalary, scaledMedianWage kernel.Amount) kernel.Amount {
	if netSalary <= 0 {
		return 0
	}
	exemptFloor, err := kernel.MulDiv(scaledMedianWage, 55, 100)
	if err != nil || exemptFloor < 0 {
		exemptFloor = 0
	}
	if netSalary <= exemptFloor {
		return 0
	}
	garnish, gErr := kernel.MulDiv(netSalary-exemptFloor, 20, 100)
	if gErr != nil || garnish <= 0 {
		return 0
	}
	return garnish
}

// ExecuteDeepBankruptcy performs full SFC-conserved asset liquidation, homestead/necessity exemptions,
// unsecured & credit-line discharge, creditor sweep, credit score reset, trauma/CrisisAdaptation bump, and housing fallback.
func ExecuteDeepBankruptcy(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	cat kernel.WorldCatalog,
	bus *kernel.EventBus,
	actorID kernel.EntityID,
	capPoolID kernel.EntityID,
	voluntary bool,
) (BankruptcyResult, error) {
	var res BankruptcyResult
	if ws == nil || comps == nil || actorID == 0 {
		return res, fmt.Errorf("deep bankruptcy: invalid world state")
	}
	actor := ws.Entities.Get(actorID)
	if actor == nil || !actor.Alive {
		return res, fmt.Errorf("deep bankruptcy: actor %d missing", actorID)
	}
	pc, okPC, _ := kernel.GetComponent[PersonComponent](actor, comps, CompPerson)
	if !okPC {
		return res, fmt.Errorf("deep bankruptcy: actor %d missing PersonComponent", actorID)
	}
	if pc.BankruptUntilTick > ws.Clock.Tick {
		return res, fmt.Errorf("deep bankruptcy: actor %d already bankrupt", actorID)
	}

	var resCC CountryComponent
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		resCC, _, _ = kernel.GetComponent[CountryComponent](cEnt, comps, CompCountry)
	}
	localCcy := resCC.Currency
	if localCcy == "" {
		localCcy = ws.ReserveCurrency()
	}
	hhPoolID := resCC.HouseholdPoolID
	if capPoolID == 0 {
		for _, pid := range ws.Entities.ByKind(kernel.KindPool) {
			if pEnt := ws.Entities.Get(pid); pEnt != nil && IsCanonicalPoolDefID(pEnt.DefID, "capital_markets") {
				capPoolID = pid
				break
			}
		}
	}
	if capPoolID == 0 {
		capPoolID = hhPoolID
	}

	var medianWage kernel.Amount = 300_000
	if ciEnt := ws.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
		if ci, okC, _ := kernel.GetComponent[CityComponent](ciEnt, comps, CompCity); okC && ci.MedianFormalWage > 0 {
			medianWage = ScaledNominalAmount(ci.MedianFormalWage, resCC.CPIIndex, ws.RedenomFactor[localCcy])
		}
	}

	loansByCollateral := make(map[kernel.EntityID][]kernel.EntityID)
	for _, lid := range SortedLoanIDsForActor(ws, actorID) {
		if lEnt := ws.Entities.Get(lid); lEnt != nil && lEnt.Alive {
			if lc, okL, _ := kernel.GetComponent[LoanComponent](lEnt, comps, CompLoan); okL && lc.CollateralEntityID != 0 {
				loansByCollateral[lc.CollateralEntityID] = append(loansByCollateral[lc.CollateralEntityID], lid)
			}
		}
	}

	// 1. Liquidate equities, duration sovereign bonds, non-exempt durables, and non-exempt / underwater properties.
	edges := ws.Graph.Outgoing(actorID, kernel.RelOwns)
	exemptVehicleKept := false
	hasSurrenderedPrimaryHome := false
	hasRetainedPrimaryHome := false

	for _, edge := range edges {
		target := ws.Entities.Get(edge.To)
		if target == nil || !target.Alive {
			continue
		}
		switch target.Kind {
		case kernel.KindMarket:
			mc, okM, _ := kernel.GetComponent[MarketComponent](target, comps, CompMarket)
			if !okM || capPoolID == 0 {
				continue
			}
			millis := int64(edge.Meta["qty_millis"])
			if millis <= 0 {
				millis = int64(edge.Meta["qty"]) * 1000
			}
			if millis > 0 && mc.Price > 0 {
				if val, err := kernel.MulDiv(mc.Price, millis, 1000); err == nil && val > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, actorID, mc.Currency, val, "bankruptcy:market_sell", true)
				}
			}
			ws.Graph.Remove(edge.ID)
			res.EquitiesLiquidated++

		case kernel.KindItem:
			if sav, okS, _ := kernel.GetComponent[SavingsAccountComponent](target, comps, CompSavings); okS && sav.Balance > 0 {
				payerPool := capPoolID
				if sCty := ws.Entities.Get(sav.CountryID); sCty != nil {
					if sCC, okSC, _ := kernel.GetComponent[CountryComponent](sCty, comps, CompCountry); okSC && sCC.TreasuryID != 0 {
						payerPool = sCC.TreasuryID
					}
				}
				if payerPool != 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, payerPool, actorID, sav.Currency, sav.Balance, "bankruptcy:savings_liquidate", true)
				}
				ws.Graph.Remove(edge.ID)
				target.Alive = false
				res.BondsLiquidated++
				continue
			}
			if dep, okD, _ := kernel.GetComponent[DepositComponent](target, comps, CompDeposit); okD && dep.Principal > 0 {
				payerPool := capPoolID
				if dCty := ws.Entities.Get(dep.CountryID); dCty != nil {
					if dCC, okDC, _ := kernel.GetComponent[CountryComponent](dCty, comps, CompCountry); okDC && dCC.TreasuryID != 0 {
						payerPool = dCC.TreasuryID
					}
				}
				payout := dep.Principal
				if payout > 0 && payerPool != 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, payerPool, actorID, dep.Currency, payout, "bankruptcy:cd_redeem", true)
				}
				ws.Graph.Remove(edge.ID)
				target.Alive = false
				res.BondsLiquidated++
				continue
			}
			if bond, okB, _ := kernel.GetComponent[BondHoldingComponent](target, comps, CompBond); okB && bond.Principal > 0 {
				mktVal := EstimateBondMarketValue(ws, comps, bond)
				payerPool := capPoolID
				if bCty := ws.Entities.Get(bond.CountryID); bCty != nil {
					if bCC, okBC, _ := kernel.GetComponent[CountryComponent](bCty, comps, CompCountry); okBC && bCC.TreasuryID != 0 {
						payerPool = bCC.TreasuryID
					}
				}
				if mktVal > 0 && payerPool != 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, payerPool, actorID, bond.Currency, mktVal, "bankruptcy:bond_sell", true)
				}
				ws.Graph.Remove(edge.ID)
				target.Alive = false
				res.BondsLiquidated++
				continue
			}
			ic, okI, _ := kernel.GetComponent[ItemComponent](target, comps, CompItem)
			if !okI {
				continue
			}
			var def *kernel.ItemDef
			if cat != nil {
				if d, okD := cat.ItemDef(ic.DefID); okD {
					def = &d
				}
			}
			resale := EstimateItemResaleValue(ic, ws.Clock.Tick)
			resaleLocal := ConvertCurrencyFX(ws, resale, ic.Currency, localCcy)
			exempt := IsBankruptcyExemptItem(def, resaleLocal, medianWage)
			if exempt && def != nil && def.Slot == "vehicle" {
				if exemptVehicleKept {
					exempt = false
				} else {
					exemptVehicleKept = true
				}
			}
			if exempt || resale <= 0 {
				continue
			}
			var payoff kernel.Amount
			for _, loanID := range loansByCollateral[target.ID] {
				if lEnt := ws.Entities.Get(loanID); lEnt != nil && lEnt.Alive {
					if lc, okL, _ := kernel.GetComponent[LoanComponent](lEnt, comps, CompLoan); okL {
						payoff += lc.RemainingPrincipal
						if lc.ContractID != 0 && ws.Contracts != nil {
							if mc := ws.Contracts.Get(lc.ContractID); mc != nil {
								payoff += mc.ArrearsAmount
								mc.Active = false
								mc.ArrearsAmount = 0
							}
						}
						lEnt.Alive = false
					}
				}
			}
			if net := resale - payoff; net > 0 && hhPoolID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, hhPoolID, actorID, ic.Currency, net, "bankruptcy:item_sale", true)
			}
			ws.Graph.Remove(edge.ID)
			target.Alive = false
			ws.Modifiers.RemoveBySourceTag(fmt.Sprintf("item:%d", target.ID))
			res.ItemsLiquidated++

		case kernel.KindProperty:
			prop, okP, _ := kernel.GetComponent[PropertyComponent](target, comps, CompProperty)
			if !okP {
				continue
			}
			// E-P0-6: Collect ALL unique liens attached to this property (senior mortgage, HELOC, reverse mortgage, construction loan).
			seenLiens := make(map[kernel.EntityID]struct{})
			propLiens := make([]kernel.EntityID, 0, 3)
			addLien := func(lid kernel.EntityID) {
				if lid == 0 {
					return
				}
				if _, dup := seenLiens[lid]; dup {
					return
				}
				seenLiens[lid] = struct{}{}
				propLiens = append(propLiens, lid)
			}
			addLien(prop.LoanEntityID)
			addLien(prop.HELOCLoanID)
			for _, lid := range loansByCollateral[target.ID] {
				addLien(lid)
			}

			var payoff kernel.Amount
			var missedStreak int
			var mortArrears kernel.Amount
			for _, lid := range propLiens {
				if lEnt := ws.Entities.Get(lid); lEnt != nil && lEnt.Alive {
					if lc, okL, _ := kernel.GetComponent[LoanComponent](lEnt, comps, CompLoan); okL {
						payoff += lc.RemainingPrincipal
						if lc.ContractID != 0 && ws.Contracts != nil {
							if mc := ws.Contracts.Get(lc.ContractID); mc != nil {
								mortArrears += mc.ArrearsAmount
								payoff += mc.ArrearsAmount
								if mc.MissedStreak > missedStreak {
									missedStreak = mc.MissedStreak
								}
							}
						}
					}
				}
			}
			homesteadFloor := ConvertCurrencyFX(ws, medianWage*24, localCcy, prop.Currency)
			netEquity := prop.CurrentValue - payoff
			if netEquity < 0 {
				netEquity = 0
			}
			if prop.IsPrimary && missedStreak == 0 && mortArrears == 0 && prop.CurrentValue >= payoff && netEquity <= homesteadFloor {
				hasRetainedPrimaryHome = true
				continue
			}

			// Liquidate or cleanly surrender property + unlink attached CRE / all liens without deficiency trap.
			if prop.OccupiedByBusinessID != 0 {
				if bizEnt := ws.Entities.Get(prop.OccupiedByBusinessID); bizEnt != nil && bizEnt.Alive {
					if fc, okF, _ := kernel.GetComponent[FirmComponent](bizEnt, comps, CompFirm); okF && fc.PremisesPropertyID == target.ID {
						fc.PremisesPropertyID = 0
						_ = kernel.SetComponent(bizEnt, comps, CompFirm, fc)
					}
				}
			}
			for _, lid := range propLiens {
				if lEnt := ws.Entities.Get(lid); lEnt != nil && lEnt.Alive {
					if lc, okL, _ := kernel.GetComponent[LoanComponent](lEnt, comps, CompLoan); okL {
						if lc.ContractID != 0 && ws.Contracts != nil {
							if mc := ws.Contracts.Get(lc.ContractID); mc != nil {
								mc.Active = false
								mc.ArrearsAmount = 0
							}
						}
						lc.RemainingPrincipal = 0
						lc.CoBorrowerID = 0
						lc.CoBorrowerShareBps = 0
						_ = kernel.SetComponent(lEnt, comps, CompLoan, lc)
					}
					lEnt.Alive = false
				}
			}
			if netEquity > 0 && hhPoolID != 0 {
				debtorEquity := netEquity
				if prop.CoOwnerID != 0 && prop.CoOwnerShareBps > 0 && prop.CoOwnerShareBps < 10_000 {
					if coEnt := ws.Entities.Get(prop.CoOwnerID); coEnt != nil && coEnt.Alive {
						if coShare, mErr := kernel.MulDiv(netEquity, prop.CoOwnerShareBps, 10_000); mErr == nil && coShare > 0 {
							_ = ws.Ledger.Transfer(ws.Clock.Tick, hhPoolID, prop.CoOwnerID, prop.Currency, coShare, "bankruptcy:co_owner_equity", true)
							debtorEquity -= coShare
						}
					}
				}
				if debtorEquity > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, hhPoolID, actorID, prop.Currency, debtorEquity, "bankruptcy:property_equity", true)
				}
			}
			if prop.IsPrimary {
				hasSurrenderedPrimaryHome = true
			}
			ws.Graph.Remove(edge.ID)
			target.Alive = false
			res.PropertiesLiquidated++
		case kernel.KindBusiness:
			// v1.4.0: Distressed trustee buyout at 70% owner equity value for private businesses.
			fc, okF, _ := kernel.GetComponent[FirmComponent](target, comps, CompFirm)
			if !okF || fc.PublicMarketID != 0 || fc.FundingStage == FundingStagePublic || capPoolID == 0 {
				continue
			}
			bizCash := ws.Ledger.Balance(target.ID, fc.Currency)
			ownerEq := ComputeOwnerFirmEquityValue(fc, bizCash, actorID, ws.Clock.Tick)
			if ownerEq > 0 {
				if buyout, mErr := kernel.MulDiv(ownerEq, 7000, 10_000); mErr == nil && buyout > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, actorID, fc.Currency, buyout, "bankruptcy:business_liquidation", true)
				}
			}
			fc.PlayerOwned = false
			_ = kernel.SetComponent(target, comps, CompFirm, fc)
			ws.Graph.Remove(edge.ID)
			res.BusinessesLiquidated++
		case kernel.KindFamilyOffice:
			// v1.4.0: Return external LP NAV to CapitalMarketsPoolID and sweep residual GP equity to debtor estate.
			fo, okFO, _ := kernel.GetComponent[FamilyOfficeComponent](target, comps, CompFamilyOffice)
			if !okFO {
				continue
			}
			if fo.OpExContractID != 0 && ws.Contracts != nil {
				if oc := ws.Contracts.Get(fo.OpExContractID); oc != nil {
					oc.Active = false
					oc.ArrearsAmount = 0
				}
			}
			// Liquidate FO assets into FO cash first.
			_, _, _, _ = RaiseEstateLiquidityUSD(ws, comps, target.ID, capPoolID, hhPoolID, 1_000_000_000_000, fo.Currency)
			foCash := ws.Ledger.Balance(target.ID, fo.Currency)
			if fo.ExternalLPNAV > 0 && capPoolID != 0 {
				lpRet := min(foCash, fo.ExternalLPNAV)
				if lpRet > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, target.ID, capPoolID, fo.Currency, lpRet, "bankruptcy:fo_lp_return", true)
					foCash -= lpRet
				}
			}
			if foCash > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, target.ID, actorID, fo.Currency, foCash, "bankruptcy:fo_gp_sweep", true)
			}
			ws.Graph.Remove(edge.ID)
			target.Alive = false
			if pc.FamilyOfficeID == target.ID {
				pc.FamilyOfficeID = 0
			}
			res.BusinessesLiquidated++
		default:
		}
	}

	// 1b. v1.4.0 Additional bankruptcy estate sweeps: offshore balances, 24m child-trust clawback,
	// retirement exemption cap excess, and 65% secondary liquidation of Angel & LP private wealth.
	if capPoolID != 0 {
		availOffshore := pc.OffshoreBalanceUSD - pc.FrozenOffshoreUSD
		if availOffshore > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, actorID, kernel.ReserveCurrency, availOffshore, "bankruptcy:offshore_repatriation", true); err == nil {
				pc.OffshoreBalanceUSD -= availOffshore
				res.OffshoreSweptUSD = availOffshore
			}
		}
		// 24-month fraudulent-conveyance clawback on locked TrustKindChildTrust accounts.
		for i := range pc.TrustFunds {
			tf := &pc.TrustFunds[i]
			if tf.Kind != TrustKindChildTrust || tf.Status != "locked" || tf.EscrowEntityID == 0 {
				continue
			}
			if ws.Clock.Tick-tf.CreatedTick > BankruptcyTrustClawbackTick {
				continue
			}
			bal := ws.Ledger.Balance(tf.EscrowEntityID, tf.Currency)
			if bal > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, tf.EscrowEntityID, actorID, tf.Currency, bal, "bankruptcy:trust_clawback", true); err == nil {
					tf.Status = "disbursed"
					tf.DisbursedTick = ws.Clock.Tick
				}
			}
		}
		// Statutory retirement exemption cap: protect up to RetirementExemptionUSDForISO, sweep excess.
		cpiScale := resCC.CPIIndex
		if cpiScale <= 0 {
			cpiScale = 1.0
		}
		exemptCapUSD := kernel.Amount(float64(RetirementExemptionUSDForISO(resCC.ISO3, resCC.GDPPerCapitaUSD)) * cpiScale)
		totalRetUSD := EstimateTotalRetirementBalanceUSD(ws, pc)
		if totalRetUSD > exemptCapUSD {
			excessUSD := totalRetUSD - exemptCapUSD
			for i := range pc.RetirementAccounts {
				if excessUSD <= 0 {
					break
				}
				acc := &pc.RetirementAccounts[i]
				if acc.Balance <= 0 {
					continue
				}
				accUSD := ConvertCurrencyFX(ws, acc.Balance, acc.Currency, kernel.ReserveCurrency)
				takeUSD := min(accUSD, excessUSD)
				takeLocal := ConvertCurrencyFX(ws, takeUSD, kernel.ReserveCurrency, acc.Currency)
				if takeLocal > acc.Balance {
					takeLocal = acc.Balance
				}
				if takeLocal > 0 {
					if err := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, actorID, acc.Currency, takeLocal, "bankruptcy:retirement_excess", true); err == nil {
						acc.Balance -= takeLocal
						excessUSD -= takeUSD
						res.RetirementExcessSweptUSD += takeUSD
					}
				}
			}
		}
		// Angel & LP secondary trustee liquidation at 65% NAV.
		for i := range pc.AngelInvestments {
			a := &pc.AngelInvestments[i]
			if a.Status != PrivateWealthStatusActive || a.InvestedLocal <= 0 {
				continue
			}
			if val, mErr := kernel.MulDiv(a.InvestedLocal, 6500, 10_000); mErr == nil && val > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, actorID, a.Currency, val, "bankruptcy:angel_liquidation", true); err == nil {
					a.Status = PrivateWealthStatusExited
					res.ItemsLiquidated++
				}
			}
		}
		for i := range pc.LPFundCommitments {
			lp := &pc.LPFundCommitments[i]
			if lp.Status != PrivateWealthStatusActive {
				continue
			}
			nav := lp.CurrentNAVLocal
			if nav <= 0 {
				nav = lp.CalledLocal
			}
			if val, mErr := kernel.MulDiv(nav, 6500, 10_000); mErr == nil && val > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, actorID, lp.Currency, val, "bankruptcy:lp_liquidation", true); err == nil {
					lp.Status = PrivateWealthStatusExited
					res.ItemsLiquidated++
				}
			}
		}
	}
	if res.ItemsLiquidated > 0 && cat != nil {
		RebuildActorItemTags(ws, comps, cat, actor)
	}

	// 2. Discharge unsecured debt, credit lines, recourse deficiencies, and defaulted rent arrears.
	var dischargedLocal kernel.Amount
	if ws.Contracts != nil {
		contractIDs := make([]kernel.ContractID, 0, len(ws.Contracts.Items))
		for cid := range ws.Contracts.Items {
			contractIDs = append(contractIDs, cid)
		}
		slices.Sort(contractIDs)
		for _, cid := range contractIDs {
			c := ws.Contracts.Items[cid]
			if c == nil || (!c.Active && c.ArrearsAmount <= 0) {
				continue
			}
			if c.Payer != actorID || c.Direction != kernel.DirectionOutflow {
				continue
			}
			if c.Kind == "rent" {
				if c.ArrearsAmount > 0 {
					dischargedLocal += ConvertCurrencyFX(ws, c.ArrearsAmount, c.Resource, localCcy)
					c.ArrearsAmount = 0
				}
				if c.MissedStreak >= 2 {
					c.Active = false
					pc.PrimaryLeaseContractID = 0
					pc.LeaseDepositHeld = 0
					hasSurrenderedPrimaryHome = true
				}
				continue
			}
			isCreditLineOrDef := c.Kind == "credit_line" || c.Kind == "sbloc" || c.Kind == "recourse_deficiency"
			isUnsecuredDischargeable := c.Priority >= kernel.PriorityUnsecuredDebt && !IsNonDischargeableContractKind(c.Kind)
			if !isCreditLineOrDef && !isUnsecuredDischargeable {
				continue
			}
			if c.Kind == "sbloc" {
				if c.ArrearsAmount > 0 {
					dischargedLocal += ConvertCurrencyFX(ws, c.ArrearsAmount, c.Resource, localCcy)
				}
				c.Active = false
				c.ArrearsAmount = 0
				continue
			}
			if c.ArrearsAmount > 0 {
				dischargedLocal += ConvertCurrencyFX(ws, c.ArrearsAmount, c.Resource, localCcy)
			}
			c.Active = false
			c.ArrearsAmount = 0
		}
	}
	for _, lid := range SortedLoanIDsForActor(ws, actorID) {
		lEnt := ws.Entities.Get(lid)
		if lEnt == nil || !lEnt.Alive {
			continue
		}
		if lc, okL, _ := kernel.GetComponent[LoanComponent](lEnt, comps, CompLoan); okL && (lc.LoanKind == LoanKindCreditLine || lc.LoanKind == LoanKindSBLOC) {
			if lc.LoanKind == LoanKindSBLOC && lc.RemainingPrincipal > 0 {
				lender := lc.LenderID
				if lender == 0 {
					lender = hhPoolID
				}
				rem := lc.RemainingPrincipal
				unpaid := rem
				if lender != 0 {
					if payErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actorID, lender, lc.Currency, localCcy, rem, 10_000_000_000, "bankruptcy:sbloc_payoff"); payErr == nil {
						unpaid = 0
					} else if bal := ws.Ledger.Balance(actorID, lc.Currency); bal > 0 {
						paidPartial := min(bal, rem)
						if trErr := ws.Ledger.Transfer(ws.Clock.Tick, actorID, lender, lc.Currency, paidPartial, "bankruptcy:sbloc_payoff", false); trErr == nil {
							unpaid = rem - paidPartial
						}
					}
				}
				if unpaid > 0 {
					dischargedLocal += ConvertCurrencyFX(ws, unpaid, lc.Currency, localCcy)
				}
			} else {
				dischargedLocal += ConvertCurrencyFX(ws, lc.RemainingPrincipal, lc.Currency, localCcy)
			}
			lc.RemainingPrincipal = 0
			_ = kernel.SetComponent(lEnt, comps, CompLoan, lc)
			lEnt.Alive = false
		}
	}
	if ws.Contracts != nil {
		ws.Contracts.RebuildIndexes()
	}
	res.DischargedLocal = dischargedLocal

	// 3. Creditor sweep keeping 0.50x median wage survival cash floor in local currency,
	// then sweeping remaining excess from non-local FX accounts up to dischargedLocal.
	if hhPoolID != 0 && dischargedLocal > 0 {
		exemptCash, _ := kernel.MulDiv(medianWage, 50, 100)
		bal := ws.Ledger.Balance(actorID, localCcy)
		if excess := bal - exemptCash; excess > 0 {
			sweep := excess
			if sweep > dischargedLocal {
				sweep = dischargedLocal
			}
			if sweep > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, actorID, hhPoolID, localCcy, sweep, "bankruptcy:liquidation", false)
				res.SweptToCreditors = sweep
			}
		}
		if remainingLocal := dischargedLocal - res.SweptToCreditors; remainingLocal > 0 && len(ws.Ledger.FXRates) > 0 {
			ccys := make([]kernel.ResourceID, 0, len(ws.Ledger.FXRates))
			for ccy := range ws.Ledger.FXRates {
				if ccy != localCcy {
					ccys = append(ccys, ccy)
				}
			}
			slices.Sort(ccys)
			for _, ccy := range ccys {
				if remainingLocal <= 0 {
					break
				}
				fBal := ws.Ledger.Balance(actorID, ccy)
				if fBal <= 0 {
					continue
				}
				maxForeign := ConvertCurrencyFX(ws, remainingLocal, localCcy, ccy)
				if maxForeign <= 0 {
					continue
				}
				sweepForeign := fBal
				if sweepForeign > maxForeign {
					sweepForeign = maxForeign
				}
				if sweepForeign <= 0 {
					continue
				}
				_ = ws.Ledger.Transfer(ws.Clock.Tick, actorID, hhPoolID, ccy, sweepForeign, "bankruptcy:liquidation", false)
				sweptEq := ConvertCurrencyFX(ws, sweepForeign, ccy, localCcy)
				if sweptEq <= 0 {
					sweptEq = 1
				}
				if sweptEq > remainingLocal {
					sweptEq = remainingLocal
				}
				res.SweptToCreditors += sweptEq
				remainingLocal -= sweptEq
			}
		}
	}

	// 4. Update credit score, bankruptcy locks, housing fallback, stress/trauma, and CrisisAdaptation.
	res.KeptPrimaryHome = hasRetainedPrimaryHome
	if actor.BaseStats == nil {
		actor.BaseStats = make(map[kernel.StatID]float64)
	}
	actor.BaseStats["core:stat:credit_score"] = 350

	untilTick := ws.Clock.Tick + bankruptcyTermTicks
	res.UntilTick = untilTick
	pc.BankruptUntilTick = untilTick
	pc.MortgageLockUntilTick = untilTick
	pc.BankruptcyCount++
	pc.DebtDistressStreak = 0

	if hasSurrenderedPrimaryHome || (pc.HousingMode == HousingOwnedPrimary && !hasRetainedPrimaryHome) {
		if HasLivingLocalParent(ws, comps, actorID, pc.ResidenceCityID, 45) {
			pc.HousingMode = HousingParents
			res.MovedToParents = true
		} else {
			pc.HousingMode = HousingEmergency
			pc.EmergencyHousingMonths = 0
			res.MovedToEmergency = true
		}
	}

	shock := StressEventShockWithEarned(20.0, pc.Innate, pc.CongenitalTraits, pc.EarnedTraits, pc.CrisisAdaptation)
	actor.BaseStats["core:stat:stress"] = clampApt(actor.BaseStats["core:stat:stress"]+shock, 0, 100)
	pc.ActiveTraumas = UpsertTrauma(pc.ActiveTraumas, StressTrauma{
		ID:            fmt.Sprintf("bankruptcy:%d", ws.Clock.Tick),
		Kind:          "bankruptcy",
		SourceKey:     "modern.chron.bankruptcy_filed",
		InitialLoad:   14.0,
		HalfLifeMo:    4.0,
		StartTick:     ws.Clock.Tick,
		ExpiresTick:   ws.Clock.Tick + 12,
		BWPenalty:     6,
		BWExpiresTick: ws.Clock.Tick + 3,
	}, ws.Clock.Tick)
	pc.CrisisAdaptation = BumpCrisisAdaptation(pc.CrisisAdaptation, 0.60)
	if res.MovedToEmergency {
		pc.CrisisAdaptation = BumpCrisisAdaptation(pc.CrisisAdaptation, 0.55)
	}

	if err := kernel.SetComponent(actor, comps, CompPerson, pc); err != nil {
		return res, err
	}
	if bus != nil {
		bus.Emit(kernel.Event{
			Type:     EventEntityBankrupt,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: actorID,
			Payload:  EntityBankruptPayload{PersonID: actorID, UntilTick: untilTick},
		})
	}
	_ = voluntary
	return res, nil
}
