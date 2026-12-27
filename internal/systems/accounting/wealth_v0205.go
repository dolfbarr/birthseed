package accounting

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (s *System) settlePrivateFoundations(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pcPtr, ok, err := kernel.BorrowComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !ok || pcPtr.Foundation == nil || pcPtr.Foundation.EscrowEntityID == 0 {
			continue
		}
		pc := *pcPtr
		f := pc.Foundation
		var cc *modern.CountryComponent
		var hasCC bool
		policyRate := 0.04
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			cc, hasCC, _ = kernel.BorrowComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
			if pr := cEnt.BaseStats[statPolicyRate]; pr > 0 {
				policyRate = pr
			}
		}
		if !hasCC || cc.TreasuryID == 0 {
			continue
		}
		bal := ws.Ledger.Balance(f.EscrowEntityID, f.Currency)
		if bal <= 0 {
			continue
		}
		annualYield := modern.FoundationEndowmentYieldRate(policyRate)
		monthlyBps := int64(math.Round((annualYield / 12.0) * 100_000.0))
		if monthlyBps > 0 {
			if yAmt, mErr := kernel.MulDiv(bal, monthlyBps, 100_000); mErr == nil && yAmt > 0 {
				if trErr := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, f.EscrowEntityID, f.Currency, yAmt, "foundation:yield", true); trErr != nil {
					return trErr
				}
				bal += yAmt
			}
		}

		if ws.Clock.Tick > f.EstablishedTick && (ws.Clock.Tick-f.EstablishedTick)%12 == 0 && cc.HouseholdPoolID != 0 {
			grantAmt, mErr := kernel.MulDiv(bal, modern.FoundationAnnualGrantBps, 10_000)
			if mErr == nil && grantAmt > 0 && grantAmt <= bal {
				if trErr := ws.Ledger.Transfer(ws.Clock.Tick, f.EscrowEntityID, cc.HouseholdPoolID, f.Currency, grantAmt, "foundation:grant", false); trErr != nil {
					return trErr
				}
				f.TotalGrantsPaid += grantAmt
				f.LastGrantTick = ws.Clock.Tick
				repGain := 1.2
				if bal >= modern.FoundationMinCorpusUSD*5 {
					repGain = 2.4
				}
				ent.BaseStats["core:stat:reputation"] = modern.ApplySoftCapGain(ent.BaseStats["core:stat:reputation"], repGain, 1.0, 92.0)
				if ws.Graph != nil {
					for _, kind := range []string{kernel.RelInvestor, kernel.RelClient, kernel.RelMentor, kernel.RelColleague} {
						for _, edge := range ws.Graph.Outgoing(pid, kind) {
							rel := ws.Graph.Get(edge.ID)
							if rel == nil || modern.CircleForRelation(rel) != modern.CircleUseful {
								continue
							}
							rel.Strength = math.Min(100, rel.Strength+2.0)
							if rel.Meta == nil {
								rel.Meta = map[string]float64{}
							}
							rel.Meta[modern.MetaInfluence] = math.Min(0.98, rel.Meta[modern.MetaInfluence]+0.02)
						}
					}
				}
				if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
					return err
				}
				if pid == ws.ActiveActorID {
					ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.foundation_grant_annual", map[string]kernel.ParamValue{
						"Amount": kernel.MoneyValParam(grantAmt, f.Currency),
						"Focus":  kernel.RefParam(kernel.NewTextRef("modern.foundation.focus."+modern.NormalizeFoundationFocus(f.Focus), nil)),
					}), nil)
				}
			}
		}
	}
	return nil
}

func (s *System) settleAngelAndLPFunds(ctx *kernel.TickContext) error {
	ws := ctx.State
	capPoolID := modern.FindCapitalMarketsPoolID(ws)
	if capPoolID == 0 {
		return nil
	}
	_, mr, _ := modern.FindMacroRegime(ws, ctx.Components)
	_, globalCreditCrisis := modern.HasActiveShock(mr, modern.ShockCreditCrisis, 0)
	// Precompute trailing 12m sector market returns for Angel & VC/PE LP coupling (v2.18.0 V2230 §2.4).
	sectorRetSum := make(map[string]float64)
	sectorRetCnt := make(map[string]int)
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mEnt := ws.Entities.Get(mid)
		if mEnt == nil || !mEnt.Alive {
			continue
		}
		mc, okM, _ := kernel.BorrowComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket)
		if !okM || len(mc.History) < 2 || mc.Price <= 0 {
			continue
		}
		lookback := len(mc.History) - 12
		if lookback < 0 {
			lookback = 0
		}
		basePx := mc.History[lookback]
		if basePx > 0 {
			r12 := float64(mc.Price-basePx) / float64(basePx)
			sectorRetSum[mc.SectorID] += r12
			sectorRetCnt[mc.SectorID]++
		}
	}
	sectorTrailingReturn := func(sectorID string) float64 {
		if cnt := sectorRetCnt[sectorID]; cnt > 0 {
			return sectorRetSum[sectorID] / float64(cnt)
		}
		if cnt := sectorRetCnt["etf_world"]; cnt > 0 {
			return sectorRetSum["etf_world"] / float64(cnt)
		}
		return 0.0
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pcPtr, ok, err := kernel.BorrowComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !ok || (len(pcPtr.AngelInvestments) == 0 && len(pcPtr.LPFundCommitments) == 0) {
			continue
		}
		pc := *pcPtr
		dirty := false

		for i := range pc.AngelInvestments {
			inv := &pc.AngelInvestments[i]
			if inv.Status != modern.PrivateWealthStatusActive || ws.Clock.Tick < inv.MaturityTick {
				continue
			}
			rng := kernel.SplitRNG(ws.Seed, "angel_exit", pid, kernel.Tick(i)+inv.EntryTick)
			status, mult := modern.RollAngelExitMultipleWithMarket(rng, inv.TechWaveBonus, inv.InvestorEdge, sectorTrailingReturn(inv.SectorID), globalCreditCrisis)
			inv.Status = status
			inv.ExitMultiple = mult
			inv.SettledTick = ws.Clock.Tick
			dirty = true

			if mult > 0 && inv.InvestedLocal > 0 {
				multBps := int64(math.Round(mult * 10_000.0))
				payout, mErr := kernel.MulDiv(inv.InvestedLocal, multBps, 10_000)
				if mErr == nil && payout > 0 {
					if trErr := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, pid, inv.Currency, payout, "angel:exit", true); trErr != nil {
						return trErr
					}
					inv.ExitPayoutLocal = payout
					heldMo := int(ws.Clock.Tick - inv.EntryTick)
					netGain, _ := modern.BookCapitalGainOrLoss(&pc.TaxLedger, ws.Clock.Year(ws.Clock.Tick), ws.Clock.Tick, inv.Currency, 0, payout, inv.InvestedLocal)
					if netGain > 0 {
						withholdCapitalGainsTax(ctx, ws, pid, pc, pc.ResidenceCountryID, inv.Currency, netGain, payout, heldMo, "tax:angel_cgt")
					}
					if mult >= 10.0 {
						ent.BaseStats["core:stat:reputation"] = modern.ApplySoftCapGain(ent.BaseStats["core:stat:reputation"], 4.0, 1.0, 95.0)
					}
					if pid == ws.ActiveActorID {
						dealRef := angelDealTextRef(inv)
						ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.angel_exit_win", map[string]kernel.ParamValue{
							"Deal":   kernel.RefParam(dealRef),
							"Amount": kernel.MoneyValParam(payout, inv.Currency),
							"Mult":   kernel.StrParam(formatMultiple1D(mult)),
						}), nil)
					}
					continue
				}
			}
			if inv.InvestedLocal > 0 {
				modern.BookCapitalGainOrLoss(&pc.TaxLedger, ws.Clock.Year(ws.Clock.Tick), ws.Clock.Tick, inv.Currency, 0, 0, inv.InvestedLocal)
			}
			if pid == ws.ActiveActorID {
				dealRef := angelDealTextRef(inv)
				ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.angel_writeoff", map[string]kernel.ParamValue{
					"Deal": kernel.RefParam(dealRef),
				}), nil)
			}
		}

		resCcy, depthUSD := modern.ResolvePayerFXContext(ctx.State, ctx.Components, pid, kernel.ReserveCurrency)
		for i := range pc.LPFundCommitments {
			lp := &pc.LPFundCommitments[i]
			if lp.Status != modern.PrivateWealthStatusActive {
				continue
			}
			// 1. Staggered 25% capital calls every 12 months.
			if lp.RemainingCalls > 0 && ws.Clock.Tick >= lp.NextCallTick {
				callAmt, mErr := kernel.MulDiv(lp.CommittedLocal, modern.LPInitialCallBps, 10_000)
				if lp.CalledLocal+callAmt > lp.CommittedLocal {
					callAmt = lp.CommittedLocal - lp.CalledLocal
				}
				if mErr == nil && callAmt > 0 {
					if payErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, pid, capPoolID, lp.Currency, resCcy, callAmt, depthUSD, "lp:capital_call"); payErr == nil {
						lp.CalledLocal += callAmt
						lp.CurrentNAVLocal += callAmt
						if pid == ws.ActiveActorID {
							fundRef := lpFundTextRef(lp)
							ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.lp_call_paid", map[string]kernel.ParamValue{
								"Fund":   kernel.RefParam(fundRef),
								"Amount": kernel.MoneyValParam(callAmt, lp.Currency),
							}), nil)
						}
					} else {
						lp.DilutionPenaltyBps += modern.LPCallShortfallDilution
						if pid == ws.ActiveActorID {
							fundRef := lpFundTextRef(lp)
							ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.lp_call_shortfall", map[string]kernel.ParamValue{
								"Fund": kernel.RefParam(fundRef),
							}), nil)
						}
					}
				}
				lp.RemainingCalls--
				lp.NextCallTick = ws.Clock.Tick + 12
				dirty = true
			}

			// 2. Annual NAV marking, years 4+ interim DPI distributions, and final fund liquidation.
			elapsedMo := int(ws.Clock.Tick - lp.EntryTick)
			totalMo := int(lp.MaturityTick - lp.EntryTick)
			if totalMo <= 0 {
				totalMo = 72
			}
			if ws.Clock.Tick >= lp.MaturityTick || (elapsedMo > 0 && elapsedMo%12 == 0) {
				rng := kernel.SplitRNG(ws.Seed, "lp_nav", pid, kernel.Tick(i)+ws.Clock.Tick)
				secKey := "tech"
				if lp.Strategy != modern.LPStrategyVCGrowth {
					secKey = "finance"
				}
				nextNAV, interimDist := modern.ComputeLPAnnualNAVAndDPIWithMarket(rng, lp.Strategy, lp.TechWaveBonus, sectorTrailingReturn(secKey), globalCreditCrisis, elapsedMo, totalMo, lp.CalledLocal, lp.DistributedLocal, lp.DilutionPenaltyBps)
				dirty = true
				if ws.Clock.Tick >= lp.MaturityTick {
					finalPayout := nextNAV + interimDist
					lp.CurrentNAVLocal = 0
					lp.Status = modern.PrivateWealthStatusMatured
					lp.SettledTick = ws.Clock.Tick
					if finalPayout > 0 {
						if trErr := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, pid, lp.Currency, finalPayout, "lp:maturity", true); trErr != nil {
							return trErr
						}
						prevDist := lp.DistributedLocal
						lp.DistributedLocal += finalPayout
						if lp.DistributedLocal < lp.CalledLocal {
							modern.BookCapitalGainOrLoss(&pc.TaxLedger, ws.Clock.Year(ws.Clock.Tick), ws.Clock.Tick, lp.Currency, 0, lp.DistributedLocal, lp.CalledLocal)
						} else if gain := max(0, lp.DistributedLocal-lp.CalledLocal); gain > 0 {
							prevGain := max(0, prevDist-lp.CalledLocal)
							taxable := gain - prevGain
							if taxable > 0 {
								netTaxable, _ := modern.BookCapitalGainOrLoss(&pc.TaxLedger, ws.Clock.Year(ws.Clock.Tick), ws.Clock.Tick, lp.Currency, 0, taxable, 0)
								if netTaxable > 0 {
									withholdCapitalGainsTax(ctx, ws, pid, pc, pc.ResidenceCountryID, lp.Currency, netTaxable, finalPayout, elapsedMo, "tax:lp_cgt")
								}
							}
						}
					}
					if pid == ws.ActiveActorID {
						fundRef := lpFundTextRef(lp)
						ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.lp_matured", map[string]kernel.ParamValue{
							"Fund":   kernel.RefParam(fundRef),
							"Amount": kernel.MoneyValParam(finalPayout, lp.Currency),
						}), nil)
					}
				} else {
					lp.CurrentNAVLocal = nextNAV
					if interimDist > 0 {
						if trErr := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, pid, lp.Currency, interimDist, "lp:distribution", true); trErr != nil {
							return trErr
						}
						prevDist := lp.DistributedLocal
						lp.DistributedLocal += interimDist
						if gain := max(0, lp.DistributedLocal-lp.CalledLocal); gain > 0 {
							prevGain := max(0, prevDist-lp.CalledLocal)
							taxable := gain - prevGain
							if taxable > 0 {
								withholdCapitalGainsTax(ctx, ws, pid, pc, pc.ResidenceCountryID, lp.Currency, taxable, interimDist, elapsedMo, "tax:lp_cgt")
							}
						}
					}
				}
			}
		}

		if dirty {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *System) enforceSBLOCMarginCalls(ctx *kernel.TickContext) error {
	ws := ctx.State
	capPoolID := modern.FindCapitalMarketsPoolID(ws)
	needRebuild := false
	for _, loanID := range ws.Entities.ByKind(kernel.KindLoan) {
		loanEnt := ws.Entities.Get(loanID)
		if loanEnt == nil || !loanEnt.Alive {
			continue
		}
		lc, hasLC, err := kernel.GetComponent[modern.LoanComponent](loanEnt, ctx.Components, modern.CompLoan)
		if err != nil || !hasLC || lc.LoanKind != modern.LoanKindSBLOC {
			continue
		}
		borrowerID := loanBorrowerID(ws, loanID)
		if borrowerID == 0 {
			continue
		}
		eligibleLocal, eqIDs, bondIDs := modern.ComputeEligibleSBLOCCollateral(ws, ctx.Components, borrowerID, lc.Currency)
		lc.CreditLimit = modern.ComputeSBLOCMaxLimit(eligibleLocal)
		if lc.RemainingPrincipal <= 0 {
			if err := kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, lc); err != nil {
				return err
			}
			continue
		}

		// E-P0-7: Aggregate ALL active SBLOC debt across ALL currencies in USD before margin-call LTV check.
		var totalSBLOCDebtUSD kernel.Amount
		for _, otherID := range modern.SortedLoanIDsForActor(ws, borrowerID) {
			if oEnt := ws.Entities.Get(otherID); oEnt != nil && oEnt.Alive {
				if olc, okO, _ := kernel.GetComponent[modern.LoanComponent](oEnt, ctx.Components, modern.CompLoan); okO && olc.LoanKind == modern.LoanKindSBLOC && olc.RemainingPrincipal > 0 {
					totalSBLOCDebtUSD += modern.ConvertCurrencyFX(ws, olc.RemainingPrincipal, olc.Currency, kernel.ReserveCurrency)
				}
			}
		}
		totalSBLOCDebtLocal := modern.ConvertCurrencyFX(ws, totalSBLOCDebtUSD, kernel.ReserveCurrency, lc.Currency)
		if modern.ComputeSBLOCLTV(totalSBLOCDebtLocal, eligibleLocal) <= modern.SBLOCMarginCallLTV {
			if err := kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, lc); err != nil {
				return err
			}
			continue
		}

		// Target sale S satisfies (D_total - S)/(C - S) <= 0.50 => S >= 2*D_total - C (capped at this loan's RemainingPrincipal).
		needLocal := 2*totalSBLOCDebtLocal - eligibleLocal + 100
		if needLocal > lc.RemainingPrincipal || eligibleLocal <= 0 {
			needLocal = lc.RemainingPrincipal
		}
		if needLocal <= 0 {
			needLocal = lc.RemainingPrincipal
		}
		remainingToRaise := needLocal
		var actualRaisedLoanCcy kernel.Amount
		bEnt := ws.Entities.Get(borrowerID)
		bPC, hasBPC, _ := kernel.GetComponent[modern.PersonComponent](bEnt, ctx.Components, modern.CompPerson)

		for _, eqID := range eqIDs {
			if remainingToRaise <= 0 {
				break
			}
			eqEnt := ws.Entities.Get(eqID)
			if eqEnt == nil || !eqEnt.Alive {
				continue
			}
			mc, okM, _ := kernel.GetComponent[modern.MarketComponent](eqEnt, ctx.Components, modern.CompMarket)
			if !okM || mc.Price <= 0 || capPoolID == 0 {
				continue
			}
			for _, edgeID := range slices.Clone(ws.Graph.FindBetween(borrowerID, eqID, kernel.RelOwns)) {
				if remainingToRaise <= 0 {
					break
				}
				edge := ws.Graph.Get(edgeID)
				if edge == nil {
					continue
				}
				millis := int64(math.Round(edge.Meta["qty_millis"]))
				if millis <= 0 {
					millis = int64(math.Round(edge.Meta["qty"])) * 1000
				}
				if millis <= 0 {
					continue
				}
				fullVal, mErr := kernel.MulDiv(mc.Price, millis, 1000)
				if mErr != nil || fullVal <= 0 {
					continue
				}
				fullValLoanCcy := modern.ConvertCurrencyFX(ws, fullVal, mc.Currency, lc.Currency)
				acqTick := edge.Meta["acquired_tick"]
				if acqTick <= 0 {
					acqTick = float64(edge.CreatedAt)
				}
				heldMo := max(int(ws.Clock.Tick)-int(math.Round(acqTick)), 0)
				if fullValLoanCcy <= remainingToRaise {
					if trErr := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, borrowerID, mc.Currency, fullVal, "sbloc:margin_liquidation", true); trErr != nil {
						return trErr
					}
					basis := kernel.Amount(math.Round(edge.Meta["cost_basis"]))
					if hasBPC {
						if fullVal > basis {
							withholdCapitalGainsTax(ctx, ws, borrowerID, bPC, mc.CountryID, mc.Currency, fullVal-basis, fullVal, heldMo, "tax:sbloc_liquidation_cgt")
						}
						modern.BookCapitalGainOrLoss(&bPC.TaxLedger, ws.Clock.Year(ws.Clock.Tick), ws.Clock.Tick, mc.Currency, eqID, fullVal, basis)
						_ = kernel.SetComponent(bEnt, ctx.Components, modern.CompPerson, bPC)
					}
					ws.Graph.Remove(edgeID)
					remainingToRaise -= fullValLoanCcy
					actualRaisedLoanCcy += fullValLoanCcy
				} else {
					sellAmt, sErr := kernel.MulDiv(kernel.Amount(millis), int64(remainingToRaise), int64(max(fullValLoanCcy, 1)))
					sellMillis := int64(sellAmt)
					if sErr != nil || sellMillis <= 0 {
						sellMillis = 1
					} else if sellMillis < millis {
						sellMillis++
					}
					if sellMillis > millis {
						sellMillis = millis
					}
					saleVal, vErr := kernel.MulDiv(mc.Price, sellMillis, 1000)
					basisPortion := kernel.Amount(math.Round(edge.Meta["cost_basis"] * (float64(sellMillis) / float64(millis))))
					if vErr == nil && saleVal > 0 {
						if trErr := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, borrowerID, mc.Currency, saleVal, "sbloc:margin_liquidation", true); trErr != nil {
							return trErr
						}
						if hasBPC {
							if saleVal > basisPortion {
								withholdCapitalGainsTax(ctx, ws, borrowerID, bPC, mc.CountryID, mc.Currency, saleVal-basisPortion, saleVal, heldMo, "tax:sbloc_liquidation_cgt")
							}
							modern.BookCapitalGainOrLoss(&bPC.TaxLedger, ws.Clock.Year(ws.Clock.Tick), ws.Clock.Tick, mc.Currency, eqID, saleVal, basisPortion)
							_ = kernel.SetComponent(bEnt, ctx.Components, modern.CompPerson, bPC)
						}
						actualRaisedLoanCcy += modern.ConvertCurrencyFX(ws, saleVal, mc.Currency, lc.Currency)
					}
					remMillis := millis - sellMillis
					if remMillis <= 0 {
						ws.Graph.Remove(edgeID)
					} else {
						edge.Meta["qty_millis"] = float64(remMillis)
						edge.Meta["cost_basis"] = math.Max(0, edge.Meta["cost_basis"]-float64(basisPortion))
						delete(edge.Meta, "qty")
					}
					remainingToRaise = 0
				}
			}
		}

		for _, bondID := range bondIDs {
			if remainingToRaise <= 0 {
				break
			}
			bondEnt := ws.Entities.Get(bondID)
			if bondEnt == nil || !bondEnt.Alive {
				continue
			}
			bond, okB, _ := kernel.GetComponent[modern.BondHoldingComponent](bondEnt, ctx.Components, modern.CompBond)
			if !okB || bond.Principal <= 0 {
				continue
			}
			payerPool := capPoolID
			if bCty := ws.Entities.Get(bond.CountryID); bCty != nil {
				if bCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](bCty, ctx.Components, modern.CompCountry); okCC && bCC.TreasuryID != 0 {
					payerPool = bCC.TreasuryID
				}
			}
			mktVal := modern.EstimateBondMarketValue(ws, ctx.Components, bond)
			if mktVal > 0 && payerPool != 0 {
				if trErr := ws.Ledger.Transfer(ws.Clock.Tick, payerPool, borrowerID, bond.Currency, mktVal, "sbloc:margin_liquidation", true); trErr != nil {
					return trErr
				}
				raisedLoanCcy := modern.ConvertCurrencyFX(ws, mktVal, bond.Currency, lc.Currency)
				actualRaisedLoanCcy += raisedLoanCcy
				if raisedLoanCcy >= remainingToRaise {
					remainingToRaise = 0
				} else {
					remainingToRaise -= raisedLoanCcy
				}
			}
			bond.Principal = 0
			_ = kernel.SetComponent(bondEnt, ctx.Components, modern.CompBond, bond)
			bondEnt.Alive = false
			for _, edgeID := range slices.Clone(ws.Graph.FindBetween(borrowerID, bondID, kernel.RelOwns)) {
				ws.Graph.Remove(edgeID)
			}
		}

		lenderID := lc.LenderID
		if lenderID == 0 {
			lenderID = capPoolID
		}
		payWant := min(lc.RemainingPrincipal, max(needLocal, actualRaisedLoanCcy))
		if payWant > 0 && lenderID != 0 {
			var paid kernel.Amount
			if bal := ws.Ledger.Balance(borrowerID, lc.Currency); bal >= payWant {
				if trErr := ws.Ledger.Transfer(ws.Clock.Tick, borrowerID, lenderID, lc.Currency, payWant, "sbloc:margin_repay", false); trErr == nil {
					paid = payWant
				}
			} else {
				resCcy, depthUSD := modern.ResolvePayerFXContext(ctx.State, ctx.Components, borrowerID, lc.Currency)
				if fxErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, borrowerID, lenderID, lc.Currency, resCcy, payWant, depthUSD, "sbloc:margin_repay"); fxErr == nil {
					paid = payWant
				} else if bal > 0 {
					partial := min(bal, payWant)
					if trErr := ws.Ledger.Transfer(ws.Clock.Tick, borrowerID, lenderID, lc.Currency, partial, "sbloc:margin_repay", false); trErr == nil {
						paid = partial
					}
				}
			}
			if paid > 0 {
				lc.RemainingPrincipal -= paid
			}
		}

		eligibleAfter, _, _ := modern.ComputeEligibleSBLOCCollateral(ws, ctx.Components, borrowerID, lc.Currency)
		lc.CreditLimit = modern.ComputeSBLOCMaxLimit(eligibleAfter)
		lc.MarginCallCount++
		if c := ws.Contracts.Get(lc.ContractID); c != nil {
			if lc.RemainingPrincipal <= 0 {
				lc.RemainingPrincipal = 0
				c.Active = false
				c.Amount = 0
				c.ArrearsAmount = 0
				needRebuild = true
			} else {
				c.Amount = modern.ComputeSBLOCMonthlyPayment(lc.RemainingPrincipal, lc.AnnualRate)
			}
		}
		if err := kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, lc); err != nil {
			return err
		}
		if bEnt := ws.Entities.Get(borrowerID); bEnt != nil && bEnt.Alive {
			bEnt.BaseStats[statStress] = kernel.Clamp(bEnt.BaseStats[statStress]+8.0, 0, 100)
		}
		if borrowerID == ws.ActiveActorID {
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.sbloc_margin_call", map[string]kernel.ParamValue{
				"Balance": kernel.MoneyValParam(lc.RemainingPrincipal, lc.Currency),
			}), nil)
		}
	}
	if needRebuild && ws.Contracts != nil {
		ws.Contracts.RebuildIndexes()
	}
	return nil
}

func withholdCapitalGainsTax(
	ctx *kernel.TickContext,
	ws *kernel.WorldState,
	pid kernel.EntityID,
	pc modern.PersonComponent,
	assetCountryID kernel.EntityID,
	ccy kernel.ResourceID,
	gain kernel.Amount,
	maxPayout kernel.Amount,
	heldMonths int,
	reason string,
) {
	hostTax, hostTreas, usTax, usTreas := modern.ComputeCapitalGainsTaxSplitWithHolding(ws, ctx.Components, pc, assetCountryID, gain, heldMonths, false)
	remaining := maxPayout
	if hostTax > 0 && hostTreas != 0 {
		tAmt := min(hostTax, remaining)
		if tAmt > 0 && ws.Ledger.Transfer(ws.Clock.Tick, pid, hostTreas, ccy, tAmt, reason, false) == nil {
			remaining -= tAmt
		}
	}
	if usTax > 0 && usTreas != 0 && remaining > 0 {
		uAmt := min(usTax, remaining)
		if uAmt > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, pid, usTreas, ccy, uAmt, reason+"_us", false)
		}
	}
}

func formatMultiple1D(m float64) string {
	return fmt.Sprintf("%.1fx", m)
}

func angelDealTextRef(inv *modern.AngelInvestment) kernel.TextRef {
	if inv.DealNameKey != "" {
		return kernel.NewTextRef(inv.DealNameKey, nil)
	}
	return kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
		"en": kernel.StrParam(inv.DealNameEN),
		"ru": kernel.StrParam(inv.DealNameRU),
	})
}

func lpFundTextRef(lp *modern.LPFundCommitment) kernel.TextRef {
	if lp.FundNameKey != "" {
		return kernel.NewTextRef(lp.FundNameKey, nil)
	}
	return kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
		"en": kernel.StrParam(lp.FundNameEN),
		"ru": kernel.StrParam(lp.FundNameRU),
	})
}
