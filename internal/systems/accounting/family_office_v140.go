package accounting

import (
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// settleFamilyOffices runs quarterly 2% management fees, annual 20% European-waterfall carried interest
// (8% preferred hurdle + High-Water Mark), LP drawdown redemptions post-36m lockup, and AUM-scaled OpEx (v1.4.0).
func (s *System) settleFamilyOffices(ctx *kernel.TickContext) error {
	ws := ctx.State
	capPoolID := modern.FindCapitalMarketsPoolID(ws)
	isQuarter := ws.Clock.Tick > 0 && ws.Clock.IsQuarterBoundary(ws.Clock.Tick)
	isYear := ws.Clock.Tick > 0 && ws.Clock.Tick%12 == 0

	for _, foID := range ws.Entities.ByKind(kernel.KindFamilyOffice) {
		foEnt := ws.Entities.Get(foID)
		if foEnt == nil || !foEnt.Alive {
			continue
		}
		fo, ok, err := kernel.GetComponent[modern.FamilyOfficeComponent](foEnt, ctx.Components, modern.CompFamilyOffice)
		if err != nil || !ok {
			continue
		}
		ownerEnt := ws.Entities.Get(fo.OwnerID)
		if ownerEnt == nil || !ownerEnt.Alive {
			continue
		}
		ownerPC, hasOwnerPC, _ := kernel.GetComponent[modern.PersonComponent](ownerEnt, ctx.Components, modern.CompPerson)
		var cc modern.CountryComponent
		if cEnt := ws.Entities.Get(fo.CountryID); cEnt != nil {
			cc, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
		}

		totalNAV, liquidCash := modern.ComputeFamilyOfficeNAV(ws, ctx.Components, foID, fo.Currency)
		totalCapital := fo.GPCapital + fo.ExternalLPCapital
		if fo.ExternalLPCapital > 0 && totalCapital > 0 && totalNAV > 0 {
			// Re-mark LP pro-rata share of total NAV deterministically.
			if lpShare, mErr := kernel.MulDiv(totalNAV, int64(fo.ExternalLPCapital), int64(totalCapital)); mErr == nil {
				fo.ExternalLPNAV = lpShare
			}
		} else if fo.ExternalLPCapital == 0 {
			fo.ExternalLPNAV = 0
		}

		// Sync OpEx overhead contract (+15 bps/yr of AUM above $25K/mo real USD floor).
		if fo.OpExContractID != 0 && ws.Contracts != nil {
			if oc := ws.Contracts.Get(fo.OpExContractID); oc != nil && oc.Active {
				cpi := cc.CPIIndex
				if cpi <= 0 {
					cpi = 1.0
				}
				baseUSD := kernel.Amount(math.Round(float64(modern.FOBaseMonthlyOpExUS) * cpi))
				baseLocal := modern.ConvertCurrencyFX(ws, baseUSD, kernel.ReserveCurrency, fo.Currency)
				aumMonthly, _ := kernel.MulDiv(totalNAV, 15, 120_000) // 15 bps/yr = 15/120,000 per month
				oc.Amount = maxAmount(baseLocal, baseLocal+aumMonthly)
			}
		}

		// Quarterly 2% management fee (50 bps/quarter on ExternalLPCapital).
		if isQuarter && fo.ExternalLPCapital > 0 {
			mgmtFee := modern.ComputeQuarterlyFOMgmtFee(fo.ExternalLPCapital)
			if mgmtFee > 0 && liquidCash >= mgmtFee {
				if tErr := ws.Ledger.Transfer(ws.Clock.Tick, foID, fo.OwnerID, fo.Currency, mgmtFee, "fo:mgmt_fee", false); tErr == nil {
					liquidCash -= mgmtFee
					if fo.ExternalLPNAV >= mgmtFee {
						fo.ExternalLPNAV -= mgmtFee
					} else {
						fo.ExternalLPNAV = 0
					}
					// Taxed as ordinary income via ComputeIncomeTaxSplit.
					if hasOwnerPC && cc.TreasuryID != 0 && cc.IncomeTaxRate > 0 {
						taxBps := int64(math.Round(kernel.Clamp(cc.IncomeTaxRate, 0, 0.55) * 10_000))
						if taxAmt, kErr := kernel.MulDiv(mgmtFee, taxBps, 10_000); kErr == nil && taxAmt > 0 && ws.Ledger.Balance(fo.OwnerID, fo.Currency) >= taxAmt {
							_ = ws.Ledger.Transfer(ws.Clock.Tick, fo.OwnerID, cc.TreasuryID, fo.Currency, taxAmt, "tax:fo_mgmt_fee", false)
						}
					}
				}
			}
		}

		// Annual 20% European-waterfall carried interest over 8% hurdle & High-Water Mark.
		if isYear && fo.ExternalLPCapital > 0 && fo.LastCarryTick < ws.Clock.Tick {
			if fo.HighWaterMark <= 0 {
				fo.HighWaterMark = fo.ExternalLPCapital
			}
			carry, newHWM := modern.ComputeAnnualFOCarry(fo.ExternalLPNAV, fo.HighWaterMark)
			fo.HighWaterMark = newHWM
			fo.LastCarryTick = ws.Clock.Tick
			if carry > 0 {
				if fo.ExternalLPNAV >= carry {
					fo.ExternalLPNAV -= carry
				} else {
					fo.ExternalLPNAV = 0
				}
				totalDue := carry + fo.AccruedCarry
				payNow := min(liquidCash, totalDue)
				if payNow > 0 {
					if tErr := ws.Ledger.Transfer(ws.Clock.Tick, foID, fo.OwnerID, fo.Currency, payNow, "fo:carried_interest", false); tErr == nil {
						liquidCash -= payNow
						fo.AccruedCarry = totalDue - payNow
						if hasOwnerPC {
							withholdCapitalGainsTax(ctx, ws, fo.OwnerID, ownerPC, fo.CountryID, fo.Currency, payNow, payNow, 24, "tax:fo_carry_cgt")
						}
					} else {
						fo.AccruedCarry = totalDue
					}
				} else {
					fo.AccruedCarry = totalDue
				}
			}
			// LP Redemption check post-36m lockup on >10% drawdown or high ComplianceRisk (>=50).
			if fo.PriorYearLPNAV > 0 && ws.Clock.Tick >= fo.LastFundraiseTick+modern.FOLPLockupTicks {
				drawdown := float64(fo.ExternalLPNAV-fo.PriorYearLPNAV) / float64(fo.PriorYearLPNAV)
				compRisk := ownerPC.ComplianceRisk
				if (drawdown < -0.10 || compRisk >= 50.0) && fo.ExternalLPNAV > 0 && capPoolID != 0 {
					redeemAmt, _ := kernel.MulDiv(fo.ExternalLPNAV, 2500, 10_000)
					if redeemAmt > liquidCash {
						needUSD := modern.ConvertCurrencyFX(ws, redeemAmt-liquidCash, fo.Currency, kernel.ReserveCurrency)
						_, _, _, _ = modern.RaiseEstateLiquidityUSD(ws, ctx.Components, foID, capPoolID, cc.HouseholdPoolID, needUSD, fo.Currency)
						liquidCash = ws.Ledger.Balance(foID, fo.Currency)
					}
					actualRedeem := min(liquidCash, redeemAmt)
					if actualRedeem > 0 {
						if tErr := ws.Ledger.Transfer(ws.Clock.Tick, foID, capPoolID, fo.Currency, actualRedeem, "fo:lp_redemption", false); tErr == nil {
							fo.ExternalLPNAV -= actualRedeem
							if fo.ExternalLPCapital >= actualRedeem {
								fo.ExternalLPCapital -= actualRedeem
							} else {
								fo.ExternalLPCapital = 0
							}
							if fo.HighWaterMark > fo.ExternalLPNAV {
								fo.HighWaterMark = fo.ExternalLPNAV
							}
							if fo.OwnerID == ws.ActiveActorID {
								ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.fo_lp_redemption", map[string]kernel.ParamValue{
									"Amount": kernel.MoneyValParam(actualRedeem, fo.Currency),
								}), nil)
							}
						}
					}
				}
			}
			fo.PriorYearLPNAV = fo.ExternalLPNAV
		}

		if err := kernel.SetComponent(foEnt, ctx.Components, modern.CompFamilyOffice, fo); err != nil {
			return err
		}
	}
	return nil
}

// syncHELOCLimits updates monthly variable APR, CLTV credit limits (freezing above 90% CLTV),
// and minimum monthly payments for all active LoanKindHELOC loans (v1.4.0).
func (s *System) syncHELOCLimits(ctx *kernel.TickContext) error {
	ws := ctx.State
	_, mr, _ := modern.FindMacroRegime(ws, ctx.Components)
	for _, lid := range ws.Entities.ByKind(kernel.KindLoan) {
		lEnt := ws.Entities.Get(lid)
		if lEnt == nil || !lEnt.Alive {
			continue
		}
		lc, ok, err := kernel.GetComponent[modern.LoanComponent](lEnt, ctx.Components, modern.CompLoan)
		if err != nil || !ok || lc.LoanKind != modern.LoanKindHELOC {
			continue
		}
		propEnt := ws.Entities.Get(lc.CollateralEntityID)
		if propEnt == nil || !propEnt.Alive {
			continue
		}
		prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty)
		if !okP {
			continue
		}
		var seniorDebt kernel.Amount
		if prop.LoanEntityID != 0 {
			if sEnt := ws.Entities.Get(prop.LoanEntityID); sEnt != nil && sEnt.Alive {
				if slc, okS, _ := kernel.GetComponent[modern.LoanComponent](sEnt, ctx.Components, modern.CompLoan); okS {
					seniorDebt = slc.RemainingPrincipal
				}
			}
		}
		borrowerCS := 680
		for _, own := range ws.Graph.Incoming(lid, kernel.RelOwes) {
			if bEnt := ws.Entities.Get(own.From); bEnt != nil && bEnt.Alive {
				if cs := bEnt.BaseStats["core:stat:credit_score"]; cs > 0 {
					borrowerCS = int(math.Round(cs))
				}
				break
			}
		}
		polRate := 0.04
		if cEnt := ws.Entities.Get(lc.CountryID); cEnt != nil {
			polRate = cEnt.BaseStats[statPolicyRate]
		}
		lc.AnnualRate = modern.ComputeHELOCAnnualRate(polRate, borrowerCS, mr.CreditSpreadAdd)
		maxLim, _ := modern.ComputeHELOCMaxLimit(prop.CurrentValue, seniorDebt, lc.RemainingPrincipal, prop.IsPrimary, borrowerCS)
		lc.CreditLimit = maxLim
		if lc.ContractID != 0 && ws.Contracts != nil {
			if c := ws.Contracts.Get(lc.ContractID); c != nil && c.Active {
				c.Amount = modern.ComputeHELOCMonthlyMinPayment(lc)
			}
		}
		if err := kernel.SetComponent(lEnt, ctx.Components, modern.CompLoan, lc); err != nil {
			return err
		}
	}
	return nil
}

// rolloverCapitalTaxLedgers rolls unused YTD capital losses into LossCarryforward on month 12
// and applies USA's $3,000 real USD annual ordinary-income offset credit (v1.4.0).
func (s *System) rolloverCapitalTaxLedgers(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws.Clock.Tick <= 0 || ws.Clock.Tick%12 != 0 {
		return nil
	}
	nextYear := ws.Clock.Year(ws.Clock.Tick) + 1
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		pc, ok, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson)
		if !ok || pc.TaxLedger == nil {
			continue
		}
		var cc modern.CountryComponent
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			cc, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
		}
		cpi := cc.CPIIndex
		if cpi <= 0 {
			cpi = 1.0
		}
		capUSD := kernel.Amount(math.Round(float64(modern.USACapLossOrdinaryCapUS) * cpi))
		capLocal := modern.ConvertCurrencyFX(ws, capUSD, kernel.ReserveCurrency, cc.Currency)
		offsetLocal := modern.RolloverTaxLedgerAnnual(pc.TaxLedger, nextYear, cc.ISO3, cc.Currency, capLocal)
		if offsetLocal > 0 && cc.TreasuryID != 0 && cc.IncomeTaxRate > 0 {
			rebateBps := int64(math.Round(kernel.Clamp(cc.IncomeTaxRate, 0.10, 0.45) * 10_000))
			if rebate, mErr := kernel.MulDiv(offsetLocal, rebateBps, 10_000); mErr == nil && rebate > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, pid, cc.Currency, rebate, "tax:caploss_offset", true)
			}
		}
		if err := kernel.SetComponent(pEnt, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
	}
	for _, foID := range ws.Entities.ByKind(kernel.KindFamilyOffice) {
		foEnt := ws.Entities.Get(foID)
		if foEnt == nil || !foEnt.Alive {
			continue
		}
		fo, ok, _ := kernel.GetComponent[modern.FamilyOfficeComponent](foEnt, ctx.Components, modern.CompFamilyOffice)
		if !ok || fo.TaxLedger == nil {
			continue
		}
		modern.RolloverTaxLedgerAnnual(fo.TaxLedger, nextYear, "", fo.Currency, 0)
		if err := kernel.SetComponent(foEnt, ctx.Components, modern.CompFamilyOffice, fo); err != nil {
			return err
		}
	}
	return nil
}

// settleRemittanceContract clears a standing "remittance" outflow contract with strict SFC conservation:
// corridor fee -> FXSpreadRevID, FX conversion -> FXPoolID (without double-charging base spread), net -> recipient (v1.4.0).
func (s *System) settleRemittanceContract(ctx *kernel.TickContext, c *kernel.Contract, depthUSD kernel.Amount) error {
	ws := ctx.State
	payerEnt := ws.Entities.Get(c.Payer)
	payeeEnt := ws.Entities.Get(c.Payee)
	if payerEnt == nil || !payerEnt.Alive || payeeEnt == nil || !payeeEnt.Alive {
		c.Active = false
		return nil
	}
	payerPC, okP, _ := kernel.GetComponent[modern.PersonComponent](payerEnt, ctx.Components, modern.CompPerson)
	payeePC, okR, _ := kernel.GetComponent[modern.PersonComponent](payeeEnt, ctx.Components, modern.CompPerson)
	if !okP || !okR {
		return nil
	}
	var fromCC, toCC modern.CountryComponent
	if fEnt := ws.Entities.Get(payerPC.ResidenceCountryID); fEnt != nil {
		fromCC, _, _ = kernel.GetComponent[modern.CountryComponent](fEnt, ctx.Components, modern.CompCountry)
	}
	if tEnt := ws.Entities.Get(payeePC.ResidenceCountryID); tEnt != nil {
		toCC, _, _ = kernel.GetComponent[modern.CountryComponent](tEnt, ctx.Components, modern.CompCountry)
	}
	// Check active bilateral sanctions between sender & receiver countries.
	var maxSanc float64
	for _, rid := range ws.Graph.FindBetween(payerPC.ResidenceCountryID, payeePC.ResidenceCountryID, kernel.RelSanctions) {
		if e := ws.Graph.Edges[rid]; e != nil && e.Strength > maxSanc {
			maxSanc = e.Strength
		}
	}
	sendCcy := c.Resource
	recvCcy := toCC.Currency
	if recvCcy == "" {
		recvCcy = sendCcy
	}
	feeBps, blocked := modern.ComputeRemittanceCorridorFeeBps(
		fromCC.ISO3, toCC.ISO3, sendCcy, recvCcy,
		fromCC.PassportTier, toCC.PassportTier, maxSanc, toCC.CapitalControlRate,
	)
	if blocked {
		c.MissedStreak++
		return nil
	}
	gross := c.Amount
	if gross <= 0 || ws.Ledger.Balance(c.Payer, sendCcy) < gross {
		c.MissedStreak++
		if c.OnDefault == kernel.DefaultCancel && c.MissedStreak >= 2 {
			c.Active = false
		}
		return nil
	}
	// When cross-currency, SwapFX charges DefaultBaseFXSpreadBps (25 bps); deduct that from corridor fee to avoid double-charging.
	corridorExtraBps := feeBps
	if sendCcy != recvCcy && corridorExtraBps > 25 {
		corridorExtraBps -= 25
	}
	fee, _ := kernel.MulDiv(gross, corridorExtraBps, 10_000)
	netSend := gross - fee
	if fee > 0 && ws.Ledger.FXSpreadRevID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, c.Payer, ws.Ledger.FXSpreadRevID, sendCcy, fee, "remittance:corridor_fee", false); err != nil {
			return err
		}
	}
	recvAmt := netSend
	if sendCcy != recvCcy && netSend > 0 {
		converted, swapErr := ws.Ledger.SwapFX(ws.Clock.Tick, c.Payer, sendCcy, recvCcy, netSend, depthUSD)
		if swapErr != nil {
			c.MissedStreak++
			return nil //nolint:nilerr // remittance FX liquidity shortfall accrues missed streak without aborting tick
		}
		recvAmt = converted
	}
	if recvAmt > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, c.Payer, c.Payee, recvCcy, recvAmt, "remittance:transfer", false); err != nil {
			return err
		}
	}
	c.MissedStreak = 0

	// Update standing order totals & relationship remittance metadata / bond lift.
	sentUSD := modern.ConvertCurrencyFX(ws, gross, sendCcy, kernel.ReserveCurrency)
	for i := range payerPC.Remittances {
		if payerPC.Remittances[i].ContractID == c.ID {
			payerPC.Remittances[i].CorridorFeeBps = feeBps
			payerPC.Remittances[i].TotalSentUSD += sentUSD
			break
		}
	}
	_ = kernel.SetComponent(payerEnt, ctx.Components, modern.CompPerson, payerPC)

	var recipWage kernel.Amount = 200_000
	if ciEnt := ws.Entities.Get(payeePC.ResidenceCityID); ciEnt != nil {
		if ci, okC, _ := kernel.GetComponent[modern.CityComponent](ciEnt, ctx.Components, modern.CompCity); okC && ci.MedianFormalWage > 0 {
			recipWage = modern.ScaledNominalAmount(ci.MedianFormalWage, toCC.CPIIndex, ws.RedenomFactor[recvCcy])
		}
	}
	ratio := float64(recvAmt) / math.Max(1.0, 0.30*float64(recipWage))
	bondLift := kernel.Clamp(0.6+1.4*ratio, 0.6, 2.0)
	for _, edge := range ws.Graph.Outgoing(c.Payer, kernel.RelParent) {
		if edge.To == c.Payee {
			edge.Strength = kernel.Clamp(edge.Strength+bondLift, 0, 100)
			if edge.Meta == nil {
				edge.Meta = make(map[string]float64)
			}
			edge.Meta["last_remit_tick"] = float64(ws.Clock.Tick)
			edge.Meta["last_remit_ratio"] = float64(recvAmt) / math.Max(1.0, float64(recipWage))
		}
	}
	for _, kind := range []string{kernel.RelSibling, kernel.RelSpouse, kernel.RelChild, kernel.RelGrandparent} {
		for _, edge := range ws.Graph.Outgoing(c.Payer, kind) {
			if edge.To == c.Payee {
				edge.Strength = kernel.Clamp(edge.Strength+bondLift, 0, 100)
				if edge.Meta == nil {
					edge.Meta = make(map[string]float64)
				}
				edge.Meta["last_remit_tick"] = float64(ws.Clock.Tick)
			}
		}
	}
	return nil
}

// escrowFrozenIncome routes frozen bond/CD/rent income into CapitalMarketsPoolID and records it on PersonComponent.FrozenEscrowByCcy.
func escrowFrozenIncome(ctx *kernel.TickContext, payerID, ownerID kernel.EntityID, ccy kernel.ResourceID, amt kernel.Amount) error {
	if amt <= 0 || ownerID == 0 || payerID == 0 {
		return nil
	}
	ws := ctx.State
	capPoolID := modern.FindCapitalMarketsPoolID(ws)
	if capPoolID == 0 {
		capPoolID = payerID
	}
	if capPoolID != payerID {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, payerID, capPoolID, ccy, amt, "sanctions:escrow_accrual", true); err != nil {
			return err
		}
	}
	if oEnt := ws.Entities.Get(ownerID); oEnt != nil && oEnt.Alive {
		if opc, ok, _ := kernel.GetComponent[modern.PersonComponent](oEnt, ctx.Components, modern.CompPerson); ok {
			if opc.FrozenEscrowByCcy == nil {
				opc.FrozenEscrowByCcy = make(map[kernel.ResourceID]kernel.Amount)
			}
			opc.FrozenEscrowByCcy[ccy] += amt
			_ = kernel.SetComponent(oEnt, ctx.Components, modern.CompPerson, opc)
		}
	}
	return nil
}

func init() {
	_ = slices.Sort[[]int]
}
