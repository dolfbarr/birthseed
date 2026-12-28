package accounting

import (
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const (
	statPolicyRate  kernel.StatID = "modern:stat:policy_rate"
	statInflation   kernel.StatID = "modern:stat:inflation"
	statStress      kernel.StatID = "core:stat:stress"
	statCreditScore kernel.StatID = "core:stat:credit_score"
)

// System pays Sovereign Bond yields, executes Inflow-First / Priority-Outflow contract settlement
// with atomic PayWithAutoFX, handles loan resets/amortization/PMI/credit-score seasoning, handles defaults & foreclosure, and verifies ledger conservation.
type System struct{}

func New() *System { return &System{} }

func (*System) Name() string        { return "accounting" }
func (*System) Phase() kernel.Phase { return kernel.PhaseAccounting }

// Subscribe wires currency redenomination rescaling for all KindLoan debt entities.
// ContractStore amounts are already rescaled by kernel WorldState.RedenominateAll prior to event publication.
func (s *System) Subscribe(bus *kernel.EventBus) {
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
}

func (*System) onRedenominate(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.CurrencyRedenominatedPayload)
	if !ok || p.Factor <= 1 {
		return nil
	}
	ws := ctx.State
	for _, loanID := range ws.Entities.ByKind(kernel.KindLoan) {
		ent := ws.Entities.Get(loanID)
		if ent == nil || !ent.Alive {
			continue
		}
		lc, has, err := kernel.GetComponent[modern.LoanComponent](ent, ctx.Components, modern.CompLoan)
		if err != nil || !has || lc.Currency != p.Currency {
			continue
		}
		if lc.OriginalPrincipal > 0 {
			if v, mErr := kernel.MulDiv(lc.OriginalPrincipal, 1, p.Factor); mErr == nil {
				lc.OriginalPrincipal = max(v, 1)
			}
		}
		if lc.RemainingPrincipal > 0 {
			if v, mErr := kernel.MulDiv(lc.RemainingPrincipal, 1, p.Factor); mErr == nil {
				lc.RemainingPrincipal = max(v, 1)
			}
		}
		if lc.CreditLimit > 0 {
			if v, mErr := kernel.MulDiv(lc.CreditLimit, 1, p.Factor); mErr == nil {
				lc.CreditLimit = max(v, 1)
			}
		}
		if lc.ReverseMonthlyDraw > 0 {
			if v, mErr := kernel.MulDiv(lc.ReverseMonthlyDraw, 1, p.Factor); mErr == nil {
				lc.ReverseMonthlyDraw = max(v, 1)
			}
		}
		if lc.ReverseMaxPrincipal > 0 {
			if v, mErr := kernel.MulDiv(lc.ReverseMaxPrincipal, 1, p.Factor); mErr == nil {
				lc.ReverseMaxPrincipal = max(v, 1)
			}
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompLoan, lc); err != nil {
			return err
		}
	}
	for _, itemID := range ws.Entities.ByKind(kernel.KindItem) {
		ent := ws.Entities.Get(itemID)
		if ent == nil || !ent.Alive {
			continue
		}
		bond, has, err := kernel.GetComponent[modern.BondHoldingComponent](ent, ctx.Components, modern.CompBond)
		if err != nil || !has || bond.Currency != p.Currency {
			continue
		}
		if bond.Principal > 0 {
			if v, mErr := kernel.MulDiv(bond.Principal, 1, p.Factor); mErr == nil {
				bond.Principal = max(v, 1)
			}
		}
		if bond.OriginalPrincipal > 0 {
			if v, mErr := kernel.MulDiv(bond.OriginalPrincipal, 1, p.Factor); mErr == nil {
				bond.OriginalPrincipal = max(v, 1)
			}
		}
		if bond.PurchaseCost > 0 {
			if v, mErr := kernel.MulDiv(bond.PurchaseCost, 1, p.Factor); mErr == nil {
				bond.PurchaseCost = max(v, 1)
			}
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompBond, bond); err != nil {
			return err
		}
	}
	if err := redenominateInterestBearingItems(ctx, modern.CompDeposit, p.Currency, p.Factor,
		func(d *modern.DepositComponent) (kernel.ResourceID, *kernel.Amount, *kernel.Amount) {
			return d.Currency, &d.Principal, &d.AccruedInterest
		},
	); err != nil {
		return err
	}
	return redenominateInterestBearingItems(ctx, modern.CompSavings, p.Currency, p.Factor,
		func(sv *modern.SavingsAccountComponent) (kernel.ResourceID, *kernel.Amount, *kernel.Amount) {
			return sv.Currency, &sv.Balance, &sv.AccruedInterest
		},
	)
}

func redenominateInterestBearingItems[T any](
	ctx *kernel.TickContext,
	compID string,
	currency kernel.ResourceID,
	factor int64,
	fields func(*T) (kernel.ResourceID, *kernel.Amount, *kernel.Amount),
) error {
	ws := ctx.State
	for _, itemID := range ws.Entities.ByKind(kernel.KindItem) {
		ent := ws.Entities.Get(itemID)
		if ent == nil || !ent.Alive {
			continue
		}
		comp, has, err := kernel.GetComponent[T](ent, ctx.Components, compID)
		if err != nil || !has {
			continue
		}
		ccy, principal, accrued := fields(&comp)
		if ccy != currency {
			continue
		}
		if *principal > 0 {
			if v, mErr := kernel.MulDiv(*principal, 1, factor); mErr == nil {
				*principal = max(v, 1)
			}
		}
		if *accrued > 0 {
			if v, mErr := kernel.MulDiv(*accrued, 1, factor); mErr == nil {
				*accrued = v
			}
		}
		if err := kernel.SetComponent(ent, ctx.Components, compID, comp); err != nil {
			return err
		}
	}
	return nil
}

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State

	// 1. Sovereign Bond monthly coupons (4th asset class yielding local policy_rate).
	if err := s.settleSovereignBonds(ctx); err != nil {
		return err
	}
	// 1a. Fixed-Term Bank Deposits (3m/12m/36m CDs) monthly interest & auto-maturity redemption.
	if err := s.settleFixedDeposits(ctx); err != nil {
		return err
	}
	// 1a2. v2.18.0 Liquid HYSA / Mobile Micro-Savings monthly interest accrual (blocked while unbanked).
	if err := s.settleSavingsAccounts(ctx); err != nil {
		return err
	}
	// 1a3. v2.18.0 Named Country Child & Disability Benefits + Alaska PFD / Sovereign Dividends (100% SFC).
	if err := s.settleNamedBenefitsAndDividends(ctx); err != nil {
		return err
	}
	// 1a4. v2.18.0 Informal Moneylender collector pressure & stress.
	if err := s.processMoneylenderStress(ctx); err != nil {
		return err
	}
	// 1b. Conservative TrustFundAccount escrow yields (Capped 1.5%-5.5% real-anchored yield).
	if err := s.settleTrustFundYield(ctx); err != nil {
		return err
	}
	// 1c. UHNW Offshore Private-Banking monthly yield backed by CapitalMarketsPoolID.
	if err := s.settleOffshorePrivateBankYield(ctx); err != nil {
		return err
	}
	// 1d. Endowed Private Foundations (conservative 4%-5.5% yield & 5% annual grant legacy).
	if err := s.settlePrivateFoundations(ctx); err != nil {
		return err
	}
	// 1e. Private Markets (Angel exits & VC/PE LP capital calls, J-curve NAV, and DPI distributions).
	if err := s.settleAngelAndLPFunds(ctx); err != nil {
		return err
	}
	// 1f. v1.4.0 Family Office 2/20 management fees, carried interest waterfall & LP redemptions.
	if err := s.settleFamilyOffices(ctx); err != nil {
		return err
	}
	// 1g. v1.4.0 HELOC variable APR & CLTV credit limit synchronization.
	if err := s.syncHELOCLimits(ctx); err != nil {
		return err
	}

	// 2. Scheduled Inflows FIRST (payroll, dividends, IP royalties, transfers) in ascending ContractID order.
	for _, c := range ws.Contracts.ActiveInflows() {
		if c.Amount <= 0 {
			continue
		}
		if payeeEnt := ws.Entities.Get(c.Payee); payeeEnt != nil && !payeeEnt.Alive {
			c.Active = false
			continue
		}
		// Sovereign/firm scheduled inflows settle if payer has balance (firms use overdraft=false; pools allow overdraft).
		payerEnt := ws.Entities.Get(c.Payer)
		allowOD := payerEnt != nil && (payerEnt.Kind == kernel.KindPool || payerEnt.Kind == kernel.KindTreasury || payerEnt.Kind == kernel.KindBank)
		reason := "contract:" + c.Kind
		if c.Kind == "ip_royalty" {
			reason = "ip:royalty"
		}
		if err := ws.Ledger.Transfer(ws.Clock.Tick, c.Payer, c.Payee, c.Resource, c.Amount, reason, allowOD); err != nil {
			// Inflow shortfall is non-fatal (e.g., distressed firm); record missed streak cleanly.
			c.MissedStreak++
		} else {
			c.MissedStreak = 0
		}
	}

	// 2b. Reset variable-rate loans (ARMs every 12m capped +/-2% & +6% life cap; credit lines monthly) + v5.0.0 FX mortgage revaluation & LBN Lollar freeze.
	if err := s.processVariableLoanResets(ctx); err != nil {
		return err
	}
	s.processV500FXMortgageAndLollarRegimes(ctx)

	// Map ContractID -> KindLoan entity deterministically via sorted ByKind iteration.
	loanByContract := make(map[kernel.ContractID]kernel.EntityID)
	for _, loanID := range ws.Entities.ByKind(kernel.KindLoan) {
		ent := ws.Entities.Get(loanID)
		if ent == nil || !ent.Alive {
			continue
		}
		if lc, has, err := kernel.GetComponent[modern.LoanComponent](ent, ctx.Components, modern.CompLoan); err == nil && has && lc.ContractID != 0 {
			loanByContract[lc.ContractID] = loanID
		}
	}

	// 3. Priority Outflows in strict (Priority ASC, CreatedAt ASC, ContractID ASC) order with atomic PayWithAutoFX.
	needRebuild := false
	settledOnTime := make(map[kernel.EntityID]int)
	for _, c := range ws.Contracts.ActiveOutflows() {
		if payerEnt := ws.Entities.Get(c.Payer); payerEnt != nil && !payerEnt.Alive {
			c.Active = false
			c.ArrearsAmount = 0
			needRebuild = true
			continue
		}
		if c.Amount <= 0 {
			continue
		}
		resCcy, depthUSD := modern.ResolvePayerFXContext(ctx.State, ctx.Components, c.Payer, c.Resource)
		// v1.4.0 Standing cross-border/domestic remittance clearing with corridor fees & FX pool conservation.
		if c.Kind == "remittance" {
			if rErr := s.settleRemittanceContract(ctx, c, depthUSD); rErr != nil {
				return rErr
			}
			continue
		}
		loanEntID, hasLoan := loanByContract[c.ID]
		var loanEnt *kernel.Entity
		var lc modern.LoanComponent
		var hasLC bool
		dueAmount := c.Amount
		// v5.0.0: Student loan IDR (10% discretionary income cap) & 10-year PSLF forgiveness.
		if strings.HasPrefix(c.Kind, "student_loan") {
			if pEnt := ws.Entities.Get(c.Payer); pEnt != nil && pEnt.Alive {
				if ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); okP {
					plan := ppc.StudentLoanRepaymentPlan
					if plan == modern.StudentLoanPlanIDR10Pct || plan == modern.StudentLoanPlanPSLF {
						var grossInc kernel.Amount
						qualSector := false
						if pCar, okCar, _ := kernel.BorrowComponent[modern.CareerComponent](pEnt, ctx.Components, modern.CompCareer); okCar && pCar.EmployerID != 0 {
							grossInc = modern.ConvertCurrencyFX(ws, pCar.MonthlySalary, pCar.Currency, c.Resource)
							qualSector = modern.IsPSLFQualifyingSector(pCar.SectorID, pCar.TrackID)
						}
						idrCap := modern.ComputeIDRMonthlyPayment(grossInc, s.payerScaledWage(ctx, c.Payer))
						if idrCap < dueAmount {
							dueAmount = idrCap
						}
						if plan == modern.StudentLoanPlanPSLF && qualSector {
							ppc.PSLFQualifyingMonths++
							if ppc.PSLFQualifyingMonths >= modern.PSLFMonthsRequired {
								c.Active = false
								c.ArrearsAmount = 0
								needRebuild = true
								_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompPerson, ppc)
								if c.Payer == ws.ActiveActorID {
									ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.pslf_forgiven", nil), nil)
								}
								continue
							}
							_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompPerson, ppc)
						}
					}
				}
			}
		}
		if hasLoan {
			loanEnt = ws.Entities.Get(loanEntID)
			if loanEnt != nil && loanEnt.Alive {
				lc, hasLC, _ = kernel.GetComponent[modern.LoanComponent](loanEnt, ctx.Components, modern.CompLoan)
				if hasLC && lc.RemainingPrincipal > 0 {
					maxDue := lc.RemainingPrincipal + modern.MonthlyLoanInterest(lc.RemainingPrincipal, lc.AnnualRate)
					if maxDue > 0 && dueAmount > maxDue {
						dueAmount = maxDue
					}
					if lc.LoanKind == modern.LoanKindMortgage && lc.CoBorrowerID != 0 && lc.CoBorrowerShareBps > 0 && lc.CoBorrowerShareBps < 10_000 {
						if coEnt := ws.Entities.Get(lc.CoBorrowerID); coEnt != nil && coEnt.Alive {
							if coShare, mErr := kernel.MulDiv(dueAmount, lc.CoBorrowerShareBps, 10_000); mErr == nil && coShare > 0 {
								coCcy, coDepth := modern.ResolvePayerFXContext(ctx.State, ctx.Components, lc.CoBorrowerID, c.Resource)
								_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, lc.CoBorrowerID, c.Payer, c.Resource, coCcy, coShare, coDepth, "mortgage:co_borrower_share")
							}
						}
					}
				}
			}
		}

		err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, c.Payer, c.Payee, c.Resource, resCcy, dueAmount, depthUSD, "contract:"+c.Kind)
		if err == nil {
			c.MissedStreak = 0
			if c.ArrearsAmount > 0 {
				if arrErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, c.Payer, c.Payee, c.Resource, resCcy, c.ArrearsAmount, depthUSD, "contract:"+c.Kind+":arrears"); arrErr == nil {
					c.ArrearsAmount = 0
				} else {
					step := c.Amount
					if c.ArrearsAmount < step {
						step = c.ArrearsAmount
					}
					if step > 0 {
						if partErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, c.Payer, c.Payee, c.Resource, resCcy, step, depthUSD, "contract:"+c.Kind+":arrears"); partErr == nil {
							c.ArrearsAmount -= step
						}
					}
				}
			}
			if c.ArrearsAmount == 0 && (c.Kind == "rent" || c.Kind == "mortgage" || c.Kind == "auto_loan" || c.Kind == "credit_line" || c.Kind == "sbloc" || strings.HasPrefix(c.Kind, "student_loan")) {
				settledOnTime[c.Payer]++
			}
			if hasLC && loanEnt != nil {
				interest := modern.MonthlyLoanInterest(lc.RemainingPrincipal, lc.AnnualRate)
				principalPaid := dueAmount - interest
				if principalPaid < 0 {
					principalPaid = 0
				}
				if principalPaid > lc.RemainingPrincipal {
					principalPaid = lc.RemainingPrincipal
				}
				lc.RemainingPrincipal -= principalPaid
				if lc.RemainingMonths > 0 {
					lc.RemainingMonths--
				}
				if lc.LoanKind == modern.LoanKindMortgage && lc.PMISpread > 0 && lc.CollateralEntityID != 0 && lc.RemainingPrincipal > 0 {
					if propEnt := ws.Entities.Get(lc.CollateralEntityID); propEnt != nil && propEnt.Alive {
						if prop, hasProp, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty); hasProp && prop.CurrentValue > 0 {
							if float64(lc.RemainingPrincipal)/float64(prop.CurrentValue) <= 0.8001 {
								oldPMI := lc.PMISpread
								lc.PMISpread = 0
								lc.AnnualRate = kernel.Clamp(lc.AnnualRate-oldPMI, 0.02, 0.48)
								remMo := lc.RemainingMonths
								if remMo < 1 {
									remMo = 1
								}
								c.Amount = modern.AmortizedMonthlyPayment(lc.RemainingPrincipal, lc.AnnualRate, remMo)
							}
						}
					}
				}
				if lc.RemainingPrincipal <= 0 && c.ArrearsAmount == 0 {
					lc.RemainingPrincipal = 0
					lc.RemainingMonths = 0
					c.Active = false
					needRebuild = true
					if lc.LoanKind == modern.LoanKindCreditLine || lc.LoanKind == modern.LoanKindSBLOC {
						c.Amount = 0
					} else {
						loanEnt.Alive = false
						if lc.CollateralEntityID != 0 {
							if propEnt := ws.Entities.Get(lc.CollateralEntityID); propEnt != nil && propEnt.Alive {
								if prop, hasProp, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty); hasProp && prop.LoanEntityID == loanEnt.ID {
									prop.LoanEntityID = 0
									_ = kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, prop)
								}
							}
						}
						ctx.Bus.Emit(kernel.Event{
							Type:     modern.EventContractPaidOff,
							Tick:     ws.Clock.Tick,
							Seq:      ws.NextEventSeq(),
							SourceID: c.Payer,
							Payload: modern.ContractPaidOffPayload{
								ContractID: c.ID,
								PayerID:    c.Payer,
								PayeeID:    c.Payee,
								Kind:       c.Kind,
								Resource:   c.Resource,
							},
						})
						if c.Payer == ws.ActiveActorID {
							ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.loan_paid_off", map[string]kernel.ParamValue{
								"Kind": kernel.RefParam(kernel.NewTextRef("modern.loan_kind."+lc.LoanKind, nil)),
							}), nil)
						}
					}
				} else if lc.LoanKind == modern.LoanKindCreditLine && lc.RemainingPrincipal > 0 {
					// Adjust revolving minimum payment dynamically after principal draw/repay.
					c.Amount = modern.ComputeCreditLineMinPayment(lc.RemainingPrincipal, lc.AnnualRate, s.payerScaledWage(ctx, c.Payer))
				} else if lc.LoanKind == modern.LoanKindSBLOC && lc.RemainingPrincipal > 0 {
					c.Amount = modern.ComputeSBLOCMonthlyPayment(lc.RemainingPrincipal, lc.AnnualRate)
				}
				if err := kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, lc); err != nil {
					return err
				}
				continue
			}

			if c.ExpiresAt > 0 && c.ExpiresAt <= ws.Clock.Tick+1 && c.MissedStreak == 0 && c.ArrearsAmount == 0 &&
				(c.Kind == "mortgage" || strings.HasPrefix(c.Kind, "student_loan")) {
				c.Active = false
				needRebuild = true
				ctx.Bus.Emit(kernel.Event{
					Type:     modern.EventContractPaidOff,
					Tick:     ws.Clock.Tick,
					Seq:      ws.NextEventSeq(),
					SourceID: c.Payer,
					Payload: modern.ContractPaidOffPayload{
						ContractID: c.ID,
						PayerID:    c.Payer,
						PayeeID:    c.Payee,
						Kind:       c.Kind,
						Resource:   c.Resource,
					},
				})
				if c.Payer == ws.ActiveActorID {
					ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.debt_paid_off", map[string]kernel.ParamValue{
						"Kind": kernel.StrParam(c.Kind),
					}), nil)
				}
			}
			continue
		}
		if defErr := s.handleDefault(ctx, c, loanByContract); defErr != nil {
			return defErr
		}
	}
	if needRebuild {
		ws.Contracts.RebuildIndexes()
	}

	// 4. Quarterly credit score seasoning & credit-line utilization updates (strictly Tick > 0 && Tick%3 == 0).
	if ws.Clock.Tick > 0 && ws.Clock.Tick%3 == 0 {
		s.processQuarterlyCreditScore(ctx, settledOnTime)
	}

	// 5. Securities-Backed Credit Line (SBLOC) live collateral mark-to-market & >70% LTV margin call liquidation.
	if err := s.enforceSBLOCMarginCalls(ctx); err != nil {
		return err
	}
	// 6. v1.4.0 Annual CapitalTaxLedger rollover (month 12 loss carryforward & USA ordinary-income offset).
	if err := s.rolloverCapitalTaxLedgers(ctx); err != nil {
		return err
	}
	// 7. v2.14.0 Reverse Mortgage (65+) monthly tax-free equity draw up to 60% LTV cap (SFC-conserved).
	if err := s.tickReverseMortgages(ctx); err != nil {
		return err
	}

	// Engine.StepOneTick verifies conservation unconditionally after draining all systems.
	return nil
}

func (s *System) tickReverseMortgages(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, loanID := range ws.Entities.ByKind(kernel.KindLoan) {
		ent := ws.Entities.Get(loanID)
		if ent == nil || !ent.Alive {
			continue
		}
		lc, has, err := kernel.GetComponent[modern.LoanComponent](ent, ctx.Components, modern.CompLoan)
		if err != nil || !has || (!lc.IsReverseMortgage && lc.LoanKind != modern.LoanKindReverseMortgage) {
			continue
		}
		borrowerID := loanBorrowerID(ws, loanID)
		if borrowerID == 0 {
			continue
		}
		bEnt := ws.Entities.Get(borrowerID)
		if bEnt == nil || !bEnt.Alive {
			continue
		}
		// Verify primary residence collateral is still alive and owned by borrower.
		if lc.CollateralEntityID != 0 {
			pEnt := ws.Entities.Get(lc.CollateralEntityID)
			if pEnt == nil || !pEnt.Alive || len(ws.Graph.FindBetween(borrowerID, lc.CollateralEntityID, kernel.RelOwns)) == 0 {
				continue
			}
		}
		interest := modern.MonthlyLoanInterest(lc.RemainingPrincipal, lc.AnnualRate)
		lc.RemainingPrincipal += interest
		maxPrincipal := lc.ReverseMaxPrincipal
		if maxPrincipal <= 0 {
			maxPrincipal = lc.CreditLimit
		}
		if lc.ReverseMonthlyDraw > 0 && lc.LenderID != 0 && (maxPrincipal <= 0 || lc.RemainingPrincipal < maxPrincipal) {
			draw := lc.ReverseMonthlyDraw
			if maxPrincipal > 0 && lc.RemainingPrincipal+draw > maxPrincipal {
				draw = maxPrincipal - lc.RemainingPrincipal
			}
			if draw > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, lc.LenderID, borrowerID, lc.Currency, draw, "reverse_mortgage:monthly_draw", true); err == nil {
					lc.RemainingPrincipal += draw
				}
			}
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompLoan, lc); err != nil {
			return err
		}
	}
	return nil
}

func (*System) settleSovereignBonds(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, itemID := range ws.Entities.ByKind(kernel.KindItem) {
		ent := ws.Entities.Get(itemID)
		if ent == nil || !ent.Alive {
			continue
		}
		bond, ok, err := kernel.GetComponent[modern.BondHoldingComponent](ent, ctx.Components, modern.CompBond)
		if err != nil || !ok || bond.Principal <= 0 {
			continue
		}
		countryEnt := ws.Entities.Get(bond.CountryID)
		if countryEnt == nil {
			continue
		}
		cc, hasCC, err := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
		if err != nil || !hasCC || cc.TreasuryID == 0 {
			continue
		}
		tenor := modern.NormalizeBondTenor(bond.TenorMonths)
		liveYield := modern.LiveSovereignBondYield(ws, ctx.Components, bond.CountryID, tenor)
		bond.YieldRate = liveYield
		// v2.18.0 H2: Inflation-Linked Sovereign Bonds (TIPS / Linkers) index Principal to live CPI (floor OriginalPrincipal).
		if bond.IsInflationLinked && bond.IndexBaseCPI > 0 && cc.CPIIndex > 0 {
			orig := bond.OriginalPrincipal
			if orig <= 0 {
				orig = bond.Principal
				bond.OriginalPrincipal = orig
			}
			ratio := cc.CPIIndex / bond.IndexBaseCPI
			if ratio < 1.0 {
				ratio = 1.0
			}
			indexed := kernel.Amount(math.Round(float64(orig) * ratio))
			if indexed > 0 {
				bond.Principal = indexed
			}
		}
		couponRate := bond.CouponRate
		if couponRate <= 0 {
			couponRate = liveYield
			bond.CouponRate = couponRate
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompBond, bond); err != nil {
			return err
		}

		var ownerID kernel.EntityID
		var ownEdgeID kernel.RelationID
		for _, ownEdge := range ws.Graph.Incoming(itemID, kernel.RelOwns) {
			ownerID = ownEdge.From
			ownEdgeID = ownEdge.ID
			break
		}
		if ownerID == 0 {
			continue
		}

		// Under active coupon moratorium (post-haircut), suspend coupon & maturity redemptions.
		if bond.MoratoriumUntilTick > ws.Clock.Tick {
			continue
		}

		// Monthly fixed coupon = Principal * couponRate / 12 via 128-bit MulDiv.
		monthlyBps := int64(math.Round((couponRate / 12.0) * 100_000.0))
		coupon, mErr := kernel.MulDiv(bond.Principal, monthlyBps, 100_000)
		if mErr == nil && coupon > 0 {
			if bond.FrozenByCountryID != 0 {
				if err := escrowFrozenIncome(ctx, cc.TreasuryID, ownerID, bond.Currency, coupon); err != nil {
					return err
				}
			} else if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, ownerID, bond.Currency, coupon, "bond:coupon", true); err != nil {
				return err
			} else if ownerEnt := ws.Entities.Get(ownerID); ownerEnt != nil && ownerEnt.Alive && ownerEnt.Kind == kernel.KindPerson {
				if opc, okP, _ := kernel.BorrowComponent[modern.PersonComponent](ownerEnt, ctx.Components, modern.CompPerson); okP {
					modern.WithholdIncomeTaxWithReason(ws, ctx.Components, ownerID, *opc, bond.Currency, coupon, false, bond.CountryID, "tax:passive_income")
				}
			}
		}

		// Auto-maturity principal redemption once MaturityTick is reached (held in escrow if frozen).
		if bond.MaturityTick > 0 && ws.Clock.Tick >= bond.MaturityTick && bond.FrozenByCountryID == 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, ownerID, bond.Currency, bond.Principal, "bond:maturity", true); err != nil {
				return err
			}
			maturedPrincipal := bond.Principal
			bond.Principal = 0
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompBond, bond)
			ent.Alive = false
			if ownEdgeID != 0 {
				ws.Graph.Remove(ownEdgeID)
			}
			if ownerID == ws.ActiveActorID {
				ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.bond_matured", map[string]kernel.ParamValue{
					"Country":   kernel.EntityParam(bond.CountryID),
					"Principal": kernel.StrParam(formatBondAmount(ws, bond.Currency, maturedPrincipal)),
				}), nil)
			}
		}
	}
	return nil
}

func formatBondAmount(ws *kernel.WorldState, ccy kernel.ResourceID, amt kernel.Amount) string {
	sym := string(ccy)
	if ws != nil && ws.Ledger != nil {
		if rd, ok := ws.Ledger.Defs[ccy]; ok && rd.Symbol != "" {
			sym = rd.Symbol
		}
	}
	major := amt / 100
	return fmt.Sprintf("%s%d", sym, major)
}

func (*System) settleTrustFundYield(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pc, ok, err := kernel.BorrowComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !ok || len(pc.TrustFunds) == 0 {
			continue
		}
		cEnt := ws.Entities.Get(pc.ResidenceCountryID)
		if cEnt == nil {
			continue
		}
		cc, hasCC, err := kernel.BorrowComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
		if err != nil || !hasCC || cc.TreasuryID == 0 {
			continue
		}
		policyRate := cEnt.BaseStats[statPolicyRate]
		inflation := cEnt.BaseStats[statInflation]
		capRate := inflation + 0.025
		raw := policyRate
		if capRate < raw {
			raw = capRate
		}
		annual := raw * 0.80
		if annual < 0.015 {
			annual = 0.015
		} else if annual > 0.055 {
			annual = 0.055
		}
		monthlyBps := int64(math.Round((annual / 12.0) * 100_000.0))
		if monthlyBps <= 0 {
			continue
		}
		for _, tf := range pc.TrustFunds {
			if tf.EscrowEntityID == 0 || (tf.Status != modern.TrustStatusLocked && tf.Status != modern.TrustStatusStipulationPending) {
				continue
			}
			bal := ws.Ledger.Balance(tf.EscrowEntityID, tf.Currency)
			if bal <= 0 {
				continue
			}
			yield, mErr := kernel.MulDiv(bal, monthlyBps, 100_000)
			if mErr != nil || yield <= 0 {
				continue
			}
			if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, tf.EscrowEntityID, tf.Currency, yield, "trust:yield", true); err != nil {
				return err
			}
		}
	}
	return nil
}

func (*System) settleFixedDeposits(ctx *kernel.TickContext) error {
	ws := ctx.State
	poolFallback := modern.FindCapitalMarketsPoolID(ws)
	for _, itemID := range ws.Entities.ByKind(kernel.KindItem) {
		ent := ws.Entities.Get(itemID)
		if ent == nil || !ent.Alive {
			continue
		}
		dep, ok, err := kernel.GetComponent[modern.DepositComponent](ent, ctx.Components, modern.CompDeposit)
		if err != nil || !ok || dep.Principal <= 0 {
			continue
		}
		var ownerID kernel.EntityID
		var ownEdgeID kernel.RelationID
		for _, ownEdge := range ws.Graph.Incoming(itemID, kernel.RelOwns) {
			ownerID = ownEdge.From
			ownEdgeID = ownEdge.ID
			break
		}
		if ownerID == 0 {
			continue
		}
		payerID := poolFallback
		if countryEnt := ws.Entities.Get(dep.CountryID); countryEnt != nil {
			if cc, hasCC, cErr := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry); cErr == nil && hasCC && cc.TreasuryID != 0 {
				payerID = cc.TreasuryID
			}
		}
		if payerID == 0 {
			continue
		}

		// Monthly interest payout = Principal * AnnualRate / 12 via 128-bit MulDiv.
		monthlyBps := int64(math.Round((dep.AnnualRate / 12.0) * 100_000.0))
		interest, mErr := kernel.MulDiv(dep.Principal, monthlyBps, 100_000)
		if mErr == nil && interest > 0 {
			if dep.FrozenByCountryID != 0 {
				if err := escrowFrozenIncome(ctx, payerID, ownerID, dep.Currency, interest); err != nil {
					return err
				}
			} else if err := ws.Ledger.Transfer(ws.Clock.Tick, payerID, ownerID, dep.Currency, interest, "cd:interest", true); err != nil {
				return err
			} else if ownerEnt := ws.Entities.Get(ownerID); ownerEnt != nil && ownerEnt.Alive && ownerEnt.Kind == kernel.KindPerson {
				if opc, okP, _ := kernel.BorrowComponent[modern.PersonComponent](ownerEnt, ctx.Components, modern.CompPerson); okP {
					modern.WithholdIncomeTaxWithReason(ws, ctx.Components, ownerID, *opc, dep.Currency, interest, false, dep.CountryID, "tax:passive_income")
				}
			}
			dep.AccruedInterest += interest
		}

		if dep.MaturityTick > 0 && ws.Clock.Tick >= dep.MaturityTick && dep.FrozenByCountryID == 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, payerID, ownerID, dep.Currency, dep.Principal, "cd:maturity", true); err != nil {
				return err
			}
			maturedPrincipal := dep.Principal
			dep.Principal = 0
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompDeposit, dep)
			ent.Alive = false
			if ownEdgeID != 0 {
				ws.Graph.Remove(ownEdgeID)
			}
			if ownerID == ws.ActiveActorID {
				ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.cd_matured", map[string]kernel.ParamValue{
					"Principal": kernel.StrParam(formatBondAmount(ws, dep.Currency, maturedPrincipal)),
				}), nil)
			}
		} else {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompDeposit, dep); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *System) settleOffshorePrivateBankYield(ctx *kernel.TickContext) error {
	ws := ctx.State
	capPoolID := modern.FindCapitalMarketsPoolID(ws)
	if capPoolID == 0 {
		return nil
	}
	resCcy := ws.ReserveCurrency()
	tpyF := ws.Clock.TicksPerYearFloat()
	tpyI := kernel.Tick(ws.Clock.TicksPerYearInt())
	var usdTreasuryID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil {
			continue
		}
		if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); hasCC && cc.TreasuryID != 0 {
			if cc.Currency == resCcy {
				usdTreasuryID = cc.TreasuryID
				break
			}
			if usdTreasuryID == 0 {
				usdTreasuryID = cc.TreasuryID
			}
		}
	}
	if usdTreasuryID == 0 {
		return nil
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pcPtr, ok, err := kernel.BorrowComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !ok || pcPtr.OffshoreBalanceUSD < modern.OffshorePrivateBankMinUSD {
			continue
		}
		pc := *pcPtr
		agg := modern.AggregateActorItemEffects(ws, ctx.Components, ctx.Catalog, pid, nil, nil, &pc, nil)
		// v2.18.0 V2230 §2.5: Anchor offshore yields to host jurisdiction's live sovereign policy/bond yields
		// and draw yield from host sovereign treasury (falling back to non-US pool/treasury if unpromoted).
		annualRate, hostTreasuryID := s.resolveHostOffshoreYieldAndPayer(ctx, pc.OffshoreJurisdiction, agg.WealthYieldBonusBps, usdTreasuryID)
		monthlyBps := int64(math.Round((annualRate / tpyF) * 100_000.0))
		yieldUSD, mErr := kernel.MulDiv(pc.OffshoreBalanceUSD, monthlyBps, 100_000)
		if mErr != nil || yieldUSD <= 0 {
			continue
		}
		if err := ws.Ledger.Transfer(ws.Clock.Tick, hostTreasuryID, capPoolID, resCcy, yieldUSD, "offshore:private_bank_yield", true); err != nil {
			return err
		}
		netYieldUSD := yieldUSD
		if pc.TaxResidencyCountryID != 0 {
			bd := modern.EstimateIncomeTaxBreakdown(ws, ctx.Components, pid, pc, resCcy, yieldUSD, false, 0)
			if bd.HostPITLocal > 0 && bd.HostTreasuryID != 0 && bd.HostPITLocal <= netYieldUSD {
				if tErr := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, bd.HostTreasuryID, resCcy, bd.HostPITLocal, "tax:passive_income", true); tErr == nil {
					netYieldUSD -= bd.HostPITLocal
				}
			}
			if bd.USResidualLocal > 0 && bd.USTreasuryID != 0 && bd.USResidualLocal <= netYieldUSD {
				if tErr := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, bd.USTreasuryID, resCcy, bd.USResidualLocal, "tax:us_ftc_residual", true); tErr == nil {
					netYieldUSD -= bd.USResidualLocal
				}
			}
		}
		pc.OffshoreBalanceUSD += netYieldUSD
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		if pid == ws.ActiveActorID && ws.Clock.Tick > 0 && ws.Clock.Tick%tpyI == 0 {
			ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.offshore_yield", map[string]kernel.ParamValue{
				"Amount": kernel.MoneyValParam(yieldUSD, resCcy),
			}), nil)
		}
	}
	return nil
}

func (s *System) handleDefault(ctx *kernel.TickContext, c *kernel.Contract, loanByContract map[kernel.ContractID]kernel.EntityID) error {
	ws := ctx.State
	c.MissedStreak++
	foreclosed := false

	switch c.OnDefault {
	case kernel.DefaultCancel:
		c.Active = false
		ws.Modifiers.RemoveBySourceTag(fmt.Sprintf("contract:%d", c.ID))
	case kernel.DefaultGracePeriod:
		if nextArr, err := kernel.SafeAdd(c.ArrearsAmount, c.Amount); err == nil {
			c.ArrearsAmount = nextArr
		}
		limit := c.GraceLimit
		if limit <= 0 {
			limit = 3
		}
		if c.MissedStreak >= limit {
			foreclosed = true
			c.Active = false
			payer := ws.Entities.Get(c.Payer)
			switch c.Kind {
			case "rent":
				if payer != nil {
					payer.BaseStats[statCreditScore] = kernel.Clamp(payer.BaseStats[statCreditScore]-35, 300, 850)
					if pc, ok, err := kernel.GetComponent[modern.PersonComponent](payer, ctx.Components, modern.CompPerson); err == nil && ok {
						pc.LeaseDepositHeld = 0
						pc.PrimaryLeaseContractID = 0
						s.assignEvictionFallbackHousing(ctx, ws, payer, &pc, c.Resource)
						_ = kernel.SetComponent(payer, ctx.Components, modern.CompPerson, pc)
					}
				}
			case "auto_loan":
				if payer != nil {
					payer.BaseStats[statCreditScore] = kernel.Clamp(payer.BaseStats[statCreditScore]-65, 300, 850)
				}
				if c.CollateralEntityID != 0 {
					for _, own := range ws.Graph.FindBetween(c.Payer, c.CollateralEntityID, kernel.RelOwns) {
						ws.Graph.Remove(own)
					}
					ws.Graph.Add(kernel.Relation{
						From:      c.Payee,
						To:        c.CollateralEntityID,
						Kind:      kernel.RelOwns,
						CreatedAt: ws.Clock.Tick,
					})
					if vEnt := ws.Entities.Get(c.CollateralEntityID); vEnt != nil {
						vEnt.Alive = false
					}
					ws.Modifiers.RemoveBySourceTag(fmt.Sprintf("item:%d", c.CollateralEntityID))
					if payer != nil && ctx.Catalog != nil {
						modern.RebuildActorItemTags(ws, ctx.Components, ctx.Catalog, payer)
					}
				}
				deactivateLoanEntity(ws, loanByContract[c.ID])
			default: // "mortgage" and other secured property defaults
				if payer != nil {
					payer.BaseStats[statCreditScore] = kernel.Clamp(payer.BaseStats[statCreditScore]-80, 300, 850)
					if pc, ok, err := kernel.GetComponent[modern.PersonComponent](payer, ctx.Components, modern.CompPerson); err == nil && ok {
						pc.MortgageLockUntilTick = ws.Clock.Tick + 36
						if c.CollateralEntityID != 0 {
							if propEnt := ws.Entities.Get(c.CollateralEntityID); propEnt != nil {
								if prop, hasProp, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty); hasProp && prop.IsPrimary {
									s.assignEvictionFallbackHousing(ctx, ws, payer, &pc, c.Resource)
								}
							}
						}
						_ = kernel.SetComponent(payer, ctx.Components, modern.CompPerson, pc)
					}
				}
				// Seize collateral property entity if attached and unlink active business premises / loan link cleanly.
				if c.CollateralEntityID != 0 {
					for _, own := range ws.Graph.FindBetween(c.Payer, c.CollateralEntityID, kernel.RelOwns) {
						ws.Graph.Remove(own)
					}
					ws.Graph.Add(kernel.Relation{
						From:      c.Payee,
						To:        c.CollateralEntityID,
						Kind:      kernel.RelOwns,
						CreatedAt: ws.Clock.Tick,
					})
					if propEnt := ws.Entities.Get(c.CollateralEntityID); propEnt != nil {
						if prop, hasProp, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty); hasProp {
							if prop.OccupiedByBusinessID != 0 {
								if bizEnt := ws.Entities.Get(prop.OccupiedByBusinessID); bizEnt != nil && bizEnt.Alive {
									if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm); hasF && fc.PremisesPropertyID == propEnt.ID {
										fc.PremisesPropertyID = 0
										_ = kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc)
									}
								}
								prop.OccupiedByBusinessID = 0
							}
							prop.IsPrimary = false
							prop.UseMode = modern.NormalizePropertyUseMode(prop)
							prop.LoanEntityID = 0
							prop.CoOwnerID = 0
							prop.CoOwnerShareBps = 0
							prop.JointMortgage = false
							_ = kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, prop)
						}
					}
				}
				deactivateLoanEntity(ws, loanByContract[c.ID])
			}
			if c.ArrearsAmount > 0 {
				installment := c.ArrearsAmount / 24
				if installment < 100 {
					installment = c.ArrearsAmount
				}
				ws.Contracts.Add(kernel.Contract{
					Kind:          "recourse_deficiency",
					Direction:     kernel.DirectionOutflow,
					Priority:      kernel.PriorityUnsecuredDebt,
					Payer:         c.Payer,
					Payee:         c.Payee,
					Resource:      c.Resource,
					Amount:        installment,
					ArrearsAmount: c.ArrearsAmount,
					OnDefault:     kernel.DefaultAccrueArrears,
					Source:        c.Source,
					CreatedAt:     ws.Clock.Tick,
					ExpiresAt:     ws.Clock.Tick + 24,
					Active:        true,
				})
			}
		}
	case kernel.DefaultAccrueArrears:
		if nextArr, err := kernel.SafeAdd(c.ArrearsAmount, c.Amount); err == nil {
			c.ArrearsAmount = nextArr
		}
		if c.Kind == "credit_line" || c.Kind == "sbloc" || c.Kind == "moneylender" {
			if payer := ws.Entities.Get(c.Payer); payer != nil {
				payer.BaseStats[statCreditScore] = kernel.Clamp(payer.BaseStats[statCreditScore]-25, 300, 850)
			}
		}
	}

	ws.Contracts.RebuildIndexes()
	isDebt := c.Kind == "mortgage" || c.Kind == "auto_loan" || c.Kind == "credit_line" || c.Kind == "sbloc" || c.Kind == "moneylender" || strings.HasPrefix(c.Kind, "student_loan")
	if payer := ws.Entities.Get(c.Payer); payer != nil && payer.Alive && payer.Kind == kernel.KindPerson && (foreclosed || isDebt) {
		pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](payer, ctx.Components, modern.CompPerson)
		if foreclosed {
			rawShock := 24.0
			if hasPC {
				rawShock = modern.StressEventShock(rawShock, pc.Innate, pc.CongenitalTraits, pc.CrisisAdaptation)
				pc.ActiveTraumas = modern.UpsertTrauma(pc.ActiveTraumas, modern.StressTrauma{
					ID:            fmt.Sprintf("foreclosure:%d", c.ID),
					Kind:          "foreclosure",
					SourceKey:     "modern.chron.contract_default",
					TargetID:      c.CollateralEntityID,
					InitialLoad:   16.0,
					HalfLifeMo:    4.0,
					StartTick:     ws.Clock.Tick,
					ExpiresTick:   ws.Clock.Tick + 12,
					BWPenalty:     8,
					BWExpiresTick: ws.Clock.Tick + 2,
				}, ws.Clock.Tick)
				adaptDelta := 0.50
				if c.Kind == "rent" {
					adaptDelta = 0.45
				}
				pc.CrisisAdaptation = modern.BumpCrisisAdaptation(pc.CrisisAdaptation, adaptDelta)
				_ = kernel.SetComponent(payer, ctx.Components, modern.CompPerson, pc)
			}
			payer.BaseStats[statStress] = kernel.Clamp(payer.BaseStats[statStress]+rawShock, 0, 100)
		} else if isDebt {
			rawShock := 8.0
			if c.MissedStreak >= 2 {
				rawShock = 12.0
			}
			if hasPC {
				rawShock = modern.StressEventShock(rawShock, pc.Innate, pc.CongenitalTraits, pc.CrisisAdaptation)
			}
			payer.BaseStats[statStress] = kernel.Clamp(payer.BaseStats[statStress]+rawShock, 0, 100)
		}
	}
	if c.Payer == ws.ActiveActorID {
		cause := kernel.NewTextRef("modern.cause.insufficient_funds", nil)
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.contract_default", map[string]kernel.ParamValue{
			"Kind":   kernel.StrParam(c.Kind),
			"Streak": kernel.IntParam(int64(c.MissedStreak)),
		}), &cause)
	}
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventContractDefault,
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextEventSeq(),
		SourceID: c.Payer,
		Payload: modern.ContractDefaultPayload{
			ContractID:   c.ID,
			PayerID:      c.Payer,
			PayeeID:      c.Payee,
			Kind:         c.Kind,
			MissedStreak: c.MissedStreak,
			Foreclosed:   foreclosed,
		},
	})
	return nil
}

func (s *System) processVariableLoanResets(ctx *kernel.TickContext) error {
	ws := ctx.State
	_, mr, _ := modern.FindMacroRegime(ws, ctx.Components)
	for _, loanID := range ws.Entities.ByKind(kernel.KindLoan) {
		ent := ws.Entities.Get(loanID)
		if ent == nil || !ent.Alive {
			continue
		}
		lc, has, err := kernel.GetComponent[modern.LoanComponent](ent, ctx.Components, modern.CompLoan)
		if err != nil || !has || lc.RateType != modern.RateTypeVariable || lc.ResetCadenceTicks <= 0 || ws.Clock.Tick < lc.NextResetTick {
			continue
		}
		borrowerID := loanBorrowerID(ws, loanID)
		policyRate := s.borrowerPolicyRate(ctx, borrowerID, lc.Currency)
		switch lc.LoanKind {
		case modern.LoanKindCreditLine:
			lc.AnnualRate = kernel.Clamp(policyRate+lc.BaseSpread+mr.CreditSpreadAdd, 0.06, 0.58)
			lc.NextResetTick = ws.Clock.Tick + kernel.Tick(lc.ResetCadenceTicks)
			if c := ws.Contracts.Get(lc.ContractID); c != nil && c.Active && lc.RemainingPrincipal > 0 {
				c.Amount = modern.ComputeCreditLineMinPayment(lc.RemainingPrincipal, lc.AnnualRate, s.payerScaledWage(ctx, borrowerID))
			}
		case modern.LoanKindSBLOC:
			lc.AnnualRate, _ = modern.ComputeSBLOCAnnualRate(policyRate, mr.CreditSpreadAdd)
			lc.NextResetTick = ws.Clock.Tick + kernel.Tick(lc.ResetCadenceTicks)
			if c := ws.Contracts.Get(lc.ContractID); c != nil && c.Active && lc.RemainingPrincipal > 0 {
				c.Amount = modern.ComputeSBLOCMonthlyPayment(lc.RemainingPrincipal, lc.AnnualRate)
			}
		default:
			target := kernel.Clamp(policyRate+lc.BaseSpread+lc.PMISpread+mr.CreditSpreadAdd, 0.02, 0.48)
			delta := kernel.Clamp(target-lc.AnnualRate, -0.02, 0.02)
			nextRate := lc.AnnualRate + delta
			if lc.InitialRate > 0 && nextRate > lc.InitialRate+0.06 {
				nextRate = lc.InitialRate + 0.06
			}
			lc.AnnualRate = kernel.Clamp(nextRate, 0.02, 0.48)
			lc.NextResetTick = ws.Clock.Tick + kernel.Tick(lc.ResetCadenceTicks)
			if c := ws.Contracts.Get(lc.ContractID); c != nil && c.Active && lc.RemainingPrincipal > 0 {
				remMo := lc.RemainingMonths
				if remMo < 1 {
					remMo = 1
				}
				c.Amount = modern.AmortizedMonthlyPayment(lc.RemainingPrincipal, lc.AnnualRate, remMo)
			}
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompLoan, lc); err != nil {
			return err
		}
	}
	return nil
}

// processV500FXMortgageAndLollarRegimes revalues foreign-currency-denominated mortgages on FX moves
// and enforces Lebanon-style sovereign deposit freezes into FrozenDepositLocal (SFC-conserved).
func (s *System) processV500FXMortgageAndLollarRegimes(ctx *kernel.TickContext) {
	ws := ctx.State
	if ws == nil || ws.Ledger == nil {
		return
	}
	// 1. Annual FX mortgage revaluation for CHF/EUR/USD-denominated loans.
	if ws.Clock.Tick > 0 && ws.Clock.Tick%12 == 0 {
		for _, loanID := range ws.Entities.ByKind(kernel.KindLoan) {
			ent := ws.Entities.Get(loanID)
			if ent == nil || !ent.Alive {
				continue
			}
			lc, has, _ := kernel.GetComponent[modern.LoanComponent](ent, ctx.Components, modern.CompLoan)
			if !has || lc.LoanKind != modern.LoanKindMortgage || lc.FXDenominatedCurrency == "" || lc.FXOriginationRate <= 0 {
				continue
			}
			localFX := ws.Ledger.FXRates[lc.Currency]
			fxDenomRate := ws.Ledger.FXRates[lc.FXDenominatedCurrency]
			if localFX <= 0 || fxDenomRate <= 0 {
				continue
			}
			curCross := localFX / fxDenomRate
			if c := ws.Contracts.Get(lc.ContractID); c != nil && c.Active && c.Amount > 0 {
				revalued, ratio := modern.RevalueFXMortgagePayment(c.Amount, lc.FXOriginationRate, curCross)
				if math.Abs(ratio-1.0) >= 0.03 {
					c.Amount = revalued
					lc.FXOriginationRate = curCross
					_ = kernel.SetComponent(ent, ctx.Components, modern.CompLoan, lc)
					if c.Payer == ws.ActiveActorID {
						ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.fx_mortgage_revalued", map[string]kernel.ParamValue{
							"Currency": kernel.StrParam(strings.ToUpper(string(lc.FXDenominatedCurrency))),
							"Payment":  kernel.MoneyValParam(revalued, lc.Currency),
						}), nil)
					}
				}
			}
		}
	}

	// 2. Lebanon-style sovereign crisis bank deposit freeze (Lollar regime, SFC-conserved via HouseholdPoolID).
	_, mr, okMR := modern.FindMacroRegime(ws, ctx.Components)
	if !okMR {
		return
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		if pid != ws.ActiveActorID {
			continue
		}
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pc, okP, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if !okP || pc.ResidenceCountryID == 0 {
			continue
		}
		cEnt := ws.Entities.Get(pc.ResidenceCountryID)
		if cEnt == nil {
			continue
		}
		cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
		if !okC || cc.ISO3 != "LBN" || cc.HouseholdPoolID == 0 || cc.Currency == "" {
			continue
		}
		_, hasHC := modern.HasActiveShock(mr, modern.ShockSovereignHaircut, pc.ResidenceCountryID)
		_, hasCC := modern.HasActiveShock(mr, modern.ShockCurrencyCrisis, pc.ResidenceCountryID)
		if !hasHC && !hasCC {
			continue
		}
		bal := ws.Ledger.Balance(pid, cc.Currency)
		buffer := s.payerScaledWage(ctx, pid) * 3
		if buffer < 100_000 {
			buffer = 100_000
		}
		if bal > buffer {
			freezeAmt := (bal - buffer) / 2
			if freezeAmt > 0 && ws.Ledger.Transfer(ws.Clock.Tick, pid, cc.HouseholdPoolID, cc.Currency, freezeAmt, "banking:lollar_freeze", false) == nil {
				pc.FrozenDepositLocal += freezeAmt
				pc.FrozenDepositCurrency = cc.Currency
				_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
				ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.lollar_deposit_frozen", map[string]kernel.ParamValue{
					"Amount": kernel.MoneyValParam(freezeAmt, cc.Currency),
				}), nil)
			}
		}
	}
}

func (*System) processQuarterlyCreditScore(ctx *kernel.TickContext, onTimeByPayer map[kernel.EntityID]int) {
	ws := ctx.State
	oldestAgeByPayer := make(map[kernel.EntityID]kernel.Tick)
	clBalByPayer := make(map[kernel.EntityID]kernel.Amount)
	clLimByPayer := make(map[kernel.EntityID]kernel.Amount)
	for _, loanID := range ws.Entities.ByKind(kernel.KindLoan) {
		ent := ws.Entities.Get(loanID)
		if ent == nil {
			continue
		}
		lc, has, _ := kernel.GetComponent[modern.LoanComponent](ent, ctx.Components, modern.CompLoan)
		if !has {
			continue
		}
		pid := loanBorrowerID(ws, loanID)
		if pid == 0 {
			continue
		}
		age := ws.Clock.Tick - ent.CreatedAt
		if age > oldestAgeByPayer[pid] {
			oldestAgeByPayer[pid] = age
		}
		if ent.Alive && lc.LoanKind == modern.LoanKindCreditLine && lc.CreditLimit > 0 {
			clBalByPayer[pid] += lc.RemainingPrincipal
			clLimByPayer[pid] += lc.CreditLimit
		}
	}

	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		cs, hasCS := ent.BaseStats[statCreditScore]
		if !hasCS {
			continue
		}
		onTime := onTimeByPayer[pid]
		var util float64
		if lim := clLimByPayer[pid]; lim > 0 {
			util = float64(clBalByPayer[pid]) / float64(lim)
		}
		hasDelinq := false
		if pc, okP, _ := kernel.BorrowComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson); okP {
			hasDelinq = pc.DebtDistressStreak > 0 || ws.Clock.Tick < pc.BankruptUntilTick
		}
		// v2.18.0 H5: Continuous FICO target-score reversion when active credit/delinquency exists.
		if onTime > 0 || clLimByPayer[pid] > 0 || hasDelinq {
			cs = modern.ContinuousFICOScoreStep(cs, util, onTime, oldestAgeByPayer[pid], hasDelinq)
		}
		ent.BaseStats[statCreditScore] = kernel.Clamp(cs, 300, 850)
	}
}

func loanBorrowerID(ws *kernel.WorldState, loanID kernel.EntityID) kernel.EntityID {
	for _, edge := range ws.Graph.Incoming(loanID, kernel.RelOwes) {
		if ent := ws.Entities.Get(edge.From); ent != nil && ent.Alive {
			return edge.From
		}
	}
	return 0
}

func deactivateLoanEntity(ws *kernel.WorldState, loanID kernel.EntityID) {
	if loanID == 0 {
		return
	}
	if ent := ws.Entities.Get(loanID); ent != nil {
		ent.Alive = false
	}
}

func (s *System) assignEvictionFallbackHousing(
	ctx *kernel.TickContext,
	ws *kernel.WorldState,
	payer *kernel.Entity,
	pc *modern.PersonComponent,
	fallbackCcy kernel.ResourceID,
) {
	if hasLivingLocalParent(ws, ctx.Components, payer.ID, pc.ResidenceCityID) {
		pc.HousingMode = modern.HousingParents
		return
	}
	scaledWage := s.payerScaledWage(ctx, payer.ID)
	rentIdx := 1.0
	localCcy := fallbackCcy
	if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
		if city, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); okCi && city.RentIndex > 0 {
			rentIdx = city.RentIndex
		}
	}
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC && cc.Currency != "" {
			localCcy = cc.Currency
		}
	}
	roommateRent := modern.ComputeHousingMonthlyRent(scaledWage, rentIdx, modern.HousingRoommates, "", false, false)
	minMoveInCash, _ := kernel.MulDiv(roommateRent, 3, 2)
	if roommateRent == 0 || (localCcy != "" && ws.Ledger.Balance(payer.ID, localCcy) >= minMoveInCash) {
		pc.HousingMode = modern.HousingRoommates
		return
	}
	pc.HousingMode = modern.HousingEmergency
	pc.HousingTier = ""
	pc.EmergencyHousingMonths = 0
	pc.CrisisAdaptation = modern.BumpCrisisAdaptation(pc.CrisisAdaptation, 0.55)
	if payer.ID == ws.ActiveActorID {
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.entered_emergency_housing", nil), nil)
	}
}

func hasLivingLocalParent(ws *kernel.WorldState, reg *kernel.ComponentRegistry, pid, cityID kernel.EntityID) bool {
	return modern.HasLivingLocalParent(ws, reg, pid, cityID, 45)
}

func (*System) borrowerPolicyRate(ctx *kernel.TickContext, borrowerID kernel.EntityID, ccy kernel.ResourceID) float64 {
	ws := ctx.State
	if borrowerID != 0 {
		if pEnt := ws.Entities.Get(borrowerID); pEnt != nil {
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); ok && pc.ResidenceCountryID != 0 {
				if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
					if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); hasCC && cc.Currency == ccy {
						return cEnt.BaseStats[statPolicyRate]
					}
				}
			}
		}
	}
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		if cEnt := ws.Entities.Get(cid); cEnt != nil && cEnt.Alive {
			if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); hasCC && cc.Currency == ccy {
				return cEnt.BaseStats[statPolicyRate]
			}
		}
	}
	return 0.04
}

func (*System) payerScaledWage(ctx *kernel.TickContext, payerID kernel.EntityID) kernel.Amount {
	ws := ctx.State
	ent := ws.Entities.Get(payerID)
	if ent == nil {
		return 0
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
	if !ok {
		return 0
	}
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cityEnt == nil || cEnt == nil {
		return 0
	}
	city, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
	cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	if !okCi || !okCC {
		return 0
	}
	return modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
}
