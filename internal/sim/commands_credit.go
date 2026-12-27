package sim

import (
	"encoding/json"
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

const (
	CmdRefinanceLoan   = "refinance_loan"
	CmdPrepayLoan      = "prepay_loan"
	CmdDrawCreditLine  = "draw_credit_line"
	CmdRepayCreditLine = "repay_credit_line"
)

func (e *Engine) registerCreditCommands() {
	e.RegisterCommand(CmdRefinanceLoan, &refinanceLoanHandler{eng: e})
	e.RegisterCommand(CmdPrepayLoan, &prepayLoanHandler{eng: e})
	e.RegisterCommand(CmdDrawCreditLine, &drawCreditLineHandler{eng: e})
	e.RegisterCommand(CmdRepayCreditLine, &repayCreditLineHandler{eng: e})
}

// --- 1. RefinanceLoan ---

type RefinanceLoanPayload struct {
	LoanID     kernel.EntityID `json:"loan_id"`
	RateType   string          `json:"rate_type"`   // fixed, variable
	TermMonths int             `json:"term_months"` // 180, 240, 360
}

type refinanceLoanPlan struct {
	ActorID    kernel.EntityID
	LoanID     kernel.EntityID
	ContractID kernel.ContractID
	Currency   kernel.ResourceID
	ResCcy     kernel.ResourceID
	HHPoolID   kernel.EntityID
	DepthUSD   kernel.Amount
	RateType   string
	TermMonths int
	ClosingFee kernel.Amount
	NewRate    float64
	BaseSpread float64
	PMISpread  float64
	NewPayment kernel.Amount
}

type refinanceLoanHandler struct{ eng *Engine }

func (h *refinanceLoanHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RefinanceLoanPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if p.LoanID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.select_loan", Detail: "select an active loan"}
	}
	if len(state.Graph.FindBetween(actor.ID, p.LoanID, kernel.RelOwes)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: loan %d not owed by actor", ErrInvalidCommand, p.LoanID)
	}
	loanEnt := state.Entities.Get(p.LoanID)
	if loanEnt == nil || !loanEnt.Alive || loanEnt.Kind != kernel.KindLoan {
		return ActionPlan{}, fmt.Errorf("%w: loan not active", ErrInvalidCommand)
	}
	lc, ok, _ := kernel.GetComponent[modern.LoanComponent](loanEnt, h.eng.Components, modern.CompLoan)
	if !ok || lc.LoanKind != modern.LoanKindMortgage || lc.RemainingPrincipal <= 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "only active mortgages can be refinanced"}
	}
	cs := actor.BaseStats["core:stat:credit_score"]
	if cs < 620 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "Credit 620+", PrereqTextRU: "Рейтинг 620+",
			Detail: "credit score below 620 refinance minimum",
		}
	}
	lastTouch := loanEnt.CreatedAt
	if lc.LastRefiTick > lastTouch {
		lastTouch = lc.LastRefiTick
	}
	if state.Clock.Tick < lastTouch+12 {
		left := int((lastTouch + 12) - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCooldown, CooldownMonths: left, Detail: "refinance 12m seasoning cooldown",
		}
	}

	var propClass string
	var isPrimary bool
	var propVal kernel.Amount
	hhPool := resCC.HouseholdPoolID
	depth := kernel.Amount(1_000_000_000)
	policyRate := 0.04
	if lc.CollateralEntityID != 0 {
		if propEnt := state.Entities.Get(lc.CollateralEntityID); propEnt != nil && propEnt.Alive {
			if prop, hasP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, h.eng.Components, modern.CompProperty); hasP {
				propClass = prop.PropertyClass
				isPrimary = prop.IsPrimary
				propVal = prop.CurrentValue
				if cEnt := state.Entities.Get(prop.CityID); cEnt != nil {
					if ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, h.eng.Components, modern.CompCity); hasCi {
						if ci.MonthlyDepthUSD > 0 {
							depth = ci.MonthlyDepthUSD
						}
						if ct := state.Entities.Get(ci.CountryID); ct != nil {
							policyRate = ct.BaseStats["modern:stat:policy_rate"]
							if lCC, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ct, h.eng.Components, modern.CompCountry); hasCC && lCC.HouseholdPoolID != 0 {
								hhPool = lCC.HouseholdPoolID
							}
						}
					}
				}
			}
		}
	}
	if propVal <= 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "collateral valuation unavailable"}
	}
	ltv := float64(lc.RemainingPrincipal) / float64(propVal)
	if ltv > 0.8501 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.ltv_85", PrereqTextEN: "LTV <= 85%",
			Detail: "LTV above 85% blocks refinancing",
		}
	}
	rateType := p.RateType
	if rateType != modern.RateTypeVariable {
		rateType = modern.RateTypeFixed
	}
	term := p.TermMonths
	if term != 180 && term != 240 && term != 360 {
		term = lc.TermMonths
		if term != 180 && term != 240 && term != 360 {
			term = 240
		}
	}
	if rateType == modern.RateTypeVariable && term == 0 {
		term = 240
	}

	fee, _ := kernel.MulDiv(lc.RemainingPrincipal, 15, 1000)
	if fee < 500 {
		fee = 500
	}
	if !canAffordWithAutoFX(state, actor.ID, lc.Currency, resCC.Currency, fee) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: fee, RequiredCcy: lc.Currency,
			Detail: "insufficient funds for refinance closing fee",
		}
	}
	spreadAdd, _, _ := macroCreditHooks(state, h.eng.Components, lc.CountryID)
	newRate, baseSpread, pmiSpread := modern.ComputeMortgageAnnualRate(policyRate, cs, propClass, isPrimary, rateType, term, ltv, spreadAdd)
	newPmt := modern.AmortizedMonthlyPayment(lc.RemainingPrincipal, newRate, term)

	var oldPmt kernel.Amount
	if c := state.Contracts.Get(lc.ContractID); c != nil {
		oldPmt = c.Amount
	}

	return ActionPlan{
		CommandType: CmdRefinanceLoan,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.mortgage_rate", nil),
				Before: fmt.Sprintf("%.2f%%", lc.AnnualRate*100),
				After:  fmt.Sprintf("%.2f%%", newRate*100),
				Delta:  fmt.Sprintf("%+.2f%%", (newRate-lc.AnnualRate)*100),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.mortgage", nil),
				Before: h.eng.FormatDisplayMoney(oldPmt, lc.Currency),
				After:  h.eng.FormatDisplayMoney(newPmt, lc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(fee, lc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: refinanceLoanPlan{
			ActorID: actor.ID, LoanID: p.LoanID, ContractID: lc.ContractID,
			Currency: lc.Currency, ResCcy: resCC.Currency, HHPoolID: hhPool, DepthUSD: depth,
			RateType: rateType, TermMonths: term, ClosingFee: fee,
			NewRate: newRate, BaseSpread: baseSpread, PMISpread: pmiSpread, NewPayment: newPmt,
		},
	}, nil
}

func (h *refinanceLoanHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(refinanceLoanPlan)
	if !ok {
		return fmt.Errorf("%w: invalid refinance_loan plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.ClosingFee > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.ResCcy, p.ClosingFee, p.DepthUSD, "loan:refinance_fee"); err != nil {
			return err
		}
	}
	loanEnt := ws.Entities.Get(p.LoanID)
	lc, _, _ := kernel.GetComponent[modern.LoanComponent](loanEnt, ctx.Components, modern.CompLoan)
	lc.RateType = p.RateType
	lc.AnnualRate = p.NewRate
	lc.InitialRate = p.NewRate
	lc.BaseSpread = p.BaseSpread
	lc.PMISpread = p.PMISpread
	lc.TermMonths = p.TermMonths
	lc.RemainingMonths = p.TermMonths
	lc.LastRefiTick = ws.Clock.Tick
	if p.RateType == modern.RateTypeVariable {
		lc.ResetCadenceTicks = 12
		lc.NextResetTick = ws.Clock.Tick + 12
	} else {
		lc.ResetCadenceTicks = 0
		lc.NextResetTick = 0
	}
	if err := kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, lc); err != nil {
		return err
	}
	if c := ws.Contracts.Get(p.ContractID); c != nil && c.Active {
		c.Amount = p.NewPayment
		c.ExpiresAt = ws.Clock.Tick + kernel.Tick(p.TermMonths)
		ws.Contracts.RebuildIndexes()
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.loan_refinanced", map[string]kernel.ParamValue{
		"Rate": kernel.StrParam(fmt.Sprintf("%.2f%%", p.NewRate*100)),
	}), nil)
	return nil
}

// --- 2. PrepayLoan ---

type PrepayLoanPayload struct {
	LoanID kernel.EntityID `json:"loan_id"`
	Amount kernel.Amount   `json:"amount"`
}

type prepayLoanPlan struct {
	ActorID    kernel.EntityID
	LoanID     kernel.EntityID
	ContractID kernel.ContractID
	LenderID   kernel.EntityID
	Currency   kernel.ResourceID
	ResCcy     kernel.ResourceID
	DepthUSD   kernel.Amount
	PayAmount  kernel.Amount
}

type prepayLoanHandler struct{ eng *Engine }

func (h *prepayLoanHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p PrepayLoanPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.Amount <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: prepayment amount must be positive", ErrInvalidCommand)
	}
	actor, _, city, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if p.LoanID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.select_loan", Detail: "select an active loan"}
	}
	if len(state.Graph.FindBetween(actor.ID, p.LoanID, kernel.RelOwes)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: loan %d not owed by actor", ErrInvalidCommand, p.LoanID)
	}
	loanEnt := state.Entities.Get(p.LoanID)
	if loanEnt == nil || !loanEnt.Alive || loanEnt.Kind != kernel.KindLoan {
		return ActionPlan{}, fmt.Errorf("%w: loan not active", ErrInvalidCommand)
	}
	lc, ok, _ := kernel.GetComponent[modern.LoanComponent](loanEnt, h.eng.Components, modern.CompLoan)
	if !ok || lc.RemainingPrincipal <= 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "loan balance already zero"}
	}
	pay := p.Amount
	if pay > lc.RemainingPrincipal {
		pay = lc.RemainingPrincipal
	}
	if !canAffordWithAutoFX(state, actor.ID, lc.Currency, resCC.Currency, pay) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: pay, RequiredCcy: lc.Currency,
			Detail: "insufficient funds for loan prepayment",
		}
	}
	depth := city.MonthlyDepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	lender := lc.LenderID
	if lender == 0 {
		lender = resCC.HouseholdPoolID
	}
	return ActionPlan{
		CommandType: CmdPrepayLoan,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.loan_balance", nil),
			Before: h.eng.FormatDisplayMoney(lc.RemainingPrincipal, lc.Currency),
			After:  h.eng.FormatDisplayMoney(lc.RemainingPrincipal-pay, lc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(pay, lc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: prepayLoanPlan{
			ActorID: actor.ID, LoanID: p.LoanID, ContractID: lc.ContractID, LenderID: lender,
			Currency: lc.Currency, ResCcy: resCC.Currency, DepthUSD: depth, PayAmount: pay,
		},
	}, nil
}

func (h *prepayLoanHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(prepayLoanPlan)
	if !ok {
		return fmt.Errorf("%w: invalid prepay_loan plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.LenderID, p.Currency, p.ResCcy, p.PayAmount, p.DepthUSD, "loan:prepayment"); err != nil {
		return err
	}
	loanEnt := ws.Entities.Get(p.LoanID)
	lc, _, _ := kernel.GetComponent[modern.LoanComponent](loanEnt, ctx.Components, modern.CompLoan)
	lc.RemainingPrincipal -= p.PayAmount
	if lc.RemainingPrincipal <= 0 {
		lc.RemainingPrincipal = 0
		lc.RemainingMonths = 0
		if lc.LoanKind != modern.LoanKindCreditLine && lc.LoanKind != modern.LoanKindSBLOC {
			loanEnt.Alive = false
		}
		if c := ws.Contracts.Get(p.ContractID); c != nil {
			c.Active = false
			c.Amount = 0
			c.ArrearsAmount = 0
			ws.Contracts.RebuildIndexes()
		}
		if lc.CollateralEntityID != 0 && lc.LoanKind == modern.LoanKindMortgage {
			if propEnt := ws.Entities.Get(lc.CollateralEntityID); propEnt != nil && propEnt.Alive {
				if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty); okP && prop.LoanEntityID == loanEnt.ID {
					prop.LoanEntityID = 0
					_ = kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, prop)
				}
			}
		}
		if lc.LoanKind != modern.LoanKindCreditLine && lc.LoanKind != modern.LoanKindSBLOC {
			ctx.Bus.Emit(kernel.Event{
				Type: modern.EventContractPaidOff, Tick: ws.Clock.Tick, Seq: ws.NextEventSeq(), SourceID: p.ActorID,
				Payload: modern.ContractPaidOffPayload{ContractID: p.ContractID, PayerID: p.ActorID, PayeeID: p.LenderID, Kind: lc.LoanKind, Resource: p.Currency},
			})
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.loan_paid_off", map[string]kernel.ParamValue{
				"Kind": kernel.RefParam(kernel.NewTextRef("modern.loan_kind."+lc.LoanKind, nil)),
			}), nil)
		}
	} else if lc.LoanKind == modern.LoanKindMortgage && lc.PMISpread > 0 && lc.CollateralEntityID != 0 {
		if propEnt := ws.Entities.Get(lc.CollateralEntityID); propEnt != nil && propEnt.Alive {
			if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty); okP && prop.CurrentValue > 0 {
				if float64(lc.RemainingPrincipal)/float64(prop.CurrentValue) <= 0.8001 {
					oldPMI := lc.PMISpread
					lc.PMISpread = 0
					lc.AnnualRate = clampFloat(lc.AnnualRate-oldPMI, 0.02, 0.48)
					if c := ws.Contracts.Get(p.ContractID); c != nil && c.Active {
						c.Amount = modern.AmortizedMonthlyPayment(lc.RemainingPrincipal, lc.AnnualRate, max(1, lc.RemainingMonths))
					}
				}
			}
		}
	}
	return kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, lc)
}

// --- 3. DrawCreditLine ---

type DrawCreditLinePayload struct {
	Amount kernel.Amount `json:"amount"`
}

type drawCreditLineHandler struct{ eng *Engine }

func (h *drawCreditLineHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p DrawCreditLinePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.Amount <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: draw amount must be positive", ErrInvalidCommand)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot draw credit while incarcerated"}
	}
	if !modern.CanAccessFormalBanking(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.formal_bank_required",
			Status: wire.ActionStatusPrereq,
			Detail: "formal bank account required for bank credit lines",
		}
	}
	if state.Clock.Tick < pc.BankruptUntilTick {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Post-bankruptcy lock",
			PrereqTextRU: "Ограничение банкротства",
			Detail:       "credit line unavailable during bankruptcy",
		}
	}
	cs := actor.BaseStats["core:stat:credit_score"]
	if cs < 560 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "Credit 560+", PrereqTextRU: "Рейтинг 560+",
			Detail: "credit score below 560 required for credit line",
		}
	}

	spreadAdd, creditCrisis, _ := macroCreditHooks(state, h.eng.Components, pc.ResidenceCountryID)
	_, inclSpread, inclLimitMult := modern.FinancialInclusionCreditAdjustment(cc.AccountOwnershipRate)
	spreadAdd += inclSpread
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	qualInc := h.eng.qualifyingMonthlyIncomeLocal(state, actor, pc, cc)
	limit := modern.ComputeCreditLineLimit(scaledWage, cs, qualInc)
	if inclLimitMult < 1.0 && limit > 0 {
		limit = kernel.Amount(float64(limit)*inclLimitMult + 0.5)
	}
	if creditCrisis && limit > 0 {
		limit = (limit * 50) / 100
	}
	if limit <= 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "Qualifying income", PrereqTextRU: "Подтверждённый доход",
			Detail: "qualifying income too low for revolving credit line",
		}
	}

	existingID, currentDrawn, totalAllCcyDrawnUSD := h.eng.sumRevolvingLoanDrawn(state, actor.ID, modern.LoanKindCreditLine, cc.Currency)
	totalAllCcyDrawnLocal := modern.ConvertCurrencyFX(state, totalAllCcyDrawnUSD, kernel.ReserveCurrency, cc.Currency)
	if totalAllCcyDrawnLocal+p.Amount > limit {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "Credit limit", PrereqTextRU: "Кредитный лимит",
			Detail: "requested draw exceeds available revolving credit limit",
		}
	}
	policyRate := 0.04
	if ct := state.Entities.Get(pc.ResidenceCountryID); ct != nil {
		policyRate = ct.BaseStats["modern:stat:policy_rate"]
	}
	apr, spread := modern.ComputeCreditLineAnnualRate(policyRate, cs, spreadAdd)
	nextBal := currentDrawn + p.Amount
	minPay := modern.ComputeCreditLineMinPayment(nextBal, apr, scaledWage)

	return ActionPlan{
		CommandType: CmdDrawCreditLine,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.credit_line", nil),
				Before: h.eng.FormatDisplayMoney(currentDrawn, cc.Currency),
				After:  h.eng.FormatDisplayMoney(nextBal, cc.Currency),
				Delta:  "+" + h.eng.FormatDisplayMoney(p.Amount, cc.Currency),
			},
			{
				Label:    kernel.NewTextRef("modern.delta.min_payment", nil),
				Before:   h.eng.FormatDisplayMoney(modern.ComputeCreditLineMinPayment(currentDrawn, apr, scaledWage), cc.Currency),
				After:    h.eng.FormatDisplayMoney(minPay, cc.Currency),
				Delta:    fmt.Sprintf("%.1f%% APR", apr*100),
				DeltaRef: textRefPtr("modern.preview.apr_pct", map[string]kernel.ParamValue{"Rate": kernel.StrParam(fmt.Sprintf("%.1f", apr*100))}),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: revolvingCreditDrawSpec{
			ActorID:      actor.ID,
			LoanEntityID: existingID,
			CountryID:    pc.ResidenceCountryID,
			LenderID:     cc.HouseholdPoolID,
			Currency:     cc.Currency,
			Amount:       p.Amount,
			CreditLimit:  limit,
			AnnualRate:   apr,
			BaseSpread:   spread,
			NewMinPay:    minPay,
			TransferTag:  "loan:credit_line_draw",
			DefID:        "modern:loan:credit_line",
			LoanKind:     modern.LoanKindCreditLine,
			LoanNameKey:  "modern.loan_kind.credit_line",
			ContractKind: "credit_line",
			Priority:     kernel.PriorityUnsecuredDebt,
			ChronicleKey: "modern.chron.credit_line_drawn",
		},
	}, nil
}

type revolvingCreditDrawSpec struct {
	ActorID      kernel.EntityID
	LoanEntityID kernel.EntityID
	CountryID    kernel.EntityID
	LenderID     kernel.EntityID
	Currency     kernel.ResourceID
	Amount       kernel.Amount
	CreditLimit  kernel.Amount
	AnnualRate   float64
	BaseSpread   float64
	NewMinPay    kernel.Amount
	TransferTag  string
	DefID        string
	LoanKind     string
	LoanNameKey  string
	ContractKind string
	Priority     kernel.ContractPriority
	ChronicleKey string
}

func executeRevolvingCreditDraw(ctx *kernel.TickContext, req revolvingCreditDrawSpec) error {
	ws := ctx.State
	if req.LenderID != 0 && req.Amount > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, req.LenderID, req.ActorID, req.Currency, req.Amount, req.TransferTag, true); err != nil {
			return err
		}
	}

	var loanEnt *kernel.Entity
	var lc modern.LoanComponent
	if req.LoanEntityID != 0 {
		loanEnt = ws.Entities.Get(req.LoanEntityID)
		if loanEnt != nil && loanEnt.Alive {
			lc, _, _ = kernel.GetComponent[modern.LoanComponent](loanEnt, ctx.Components, modern.CompLoan)
		}
	}
	if loanEnt == nil || !loanEnt.Alive {
		loanEnt = ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindLoan, DefID: req.DefID,
			NameRef: kernel.NewTextRef(req.LoanNameKey, nil), CreatedAt: ws.Clock.Tick, Alive: true,
		})
		ws.Graph.Add(kernel.Relation{From: req.ActorID, To: loanEnt.ID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})
		lc = modern.LoanComponent{
			LoanKind: req.LoanKind, RateType: modern.RateTypeVariable,
			CountryID: req.CountryID, Currency: req.Currency, LenderID: req.LenderID,
			InitialRate: req.AnnualRate,
		}
	}
	lc.RemainingPrincipal += req.Amount
	if lc.RemainingPrincipal > lc.OriginalPrincipal {
		lc.OriginalPrincipal = lc.RemainingPrincipal
	}
	lc.CreditLimit = req.CreditLimit
	lc.AnnualRate = req.AnnualRate
	lc.BaseSpread = req.BaseSpread
	lc.ResetCadenceTicks = 1
	lc.NextResetTick = ws.Clock.Tick + 1

	var contract *kernel.Contract
	if lc.ContractID != 0 {
		contract = ws.Contracts.Get(lc.ContractID)
	}
	if contract == nil {
		contract = ws.Contracts.Add(kernel.Contract{
			Kind: req.ContractKind, Direction: kernel.DirectionOutflow, Priority: req.Priority,
			Payer: req.ActorID, Payee: req.LenderID, Resource: req.Currency, Amount: req.NewMinPay,
			OnDefault: kernel.DefaultAccrueArrears, Source: kernel.NewTextRef(req.LoanNameKey, nil),
			CreatedAt: ws.Clock.Tick, Active: true,
		})
		lc.ContractID = contract.ID
	} else {
		contract.Amount = req.NewMinPay
		contract.Active = true
		ws.Contracts.RebuildIndexes()
	}
	if err := kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, lc); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef(req.ChronicleKey, map[string]kernel.ParamValue{
		"Amount": kernel.MoneyValParam(req.Amount, req.Currency),
	}), nil)
	return nil
}

func (h *drawCreditLineHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(revolvingCreditDrawSpec)
	if !ok {
		return fmt.Errorf("%w: invalid draw_credit_line plan", ErrInvalidCommand)
	}
	return executeRevolvingCreditDraw(ctx, p)
}

// --- 4. RepayCreditLine ---

type RepayCreditLinePayload struct {
	LoanID kernel.EntityID `json:"loan_id,omitempty"` // optional: defaults to active local credit line
	Amount kernel.Amount   `json:"amount"`
}

type loanRepaymentPlan struct {
	ActorID    kernel.EntityID
	LoanID     kernel.EntityID
	ContractID kernel.ContractID
	LenderID   kernel.EntityID
	Currency   kernel.ResourceID
	ResCcy     kernel.ResourceID
	DepthUSD   kernel.Amount
	PayAmount  kernel.Amount
	ScaledWage kernel.Amount
}

type loanRepaymentSpec struct {
	CommandType     string
	LoanKind        string
	DeltaLabelKey   string
	EmptyDetail     string
	NeedCashDetail  string
	FallbackCapPool bool
	ComputeScaled   bool
}

func (e *Engine) planLoanRepayment(
	state *kernel.WorldState,
	loanID kernel.EntityID,
	amount kernel.Amount,
	spec loanRepaymentSpec,
) (ActionPlan, error) {
	if amount <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: repayment amount must be positive", ErrInvalidCommand)
	}
	actor, _, city, resCC, err := e.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var targetEnt *kernel.Entity
	var lc modern.LoanComponent
	for _, lid := range modern.SortedLoanIDsForActor(state, actor.ID) {
		if loanID != 0 && lid != loanID {
			continue
		}
		if lEnt := state.Entities.Get(lid); lEnt != nil && lEnt.Alive {
			if c, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, e.Components, modern.CompLoan); okL && c.LoanKind == spec.LoanKind && c.RemainingPrincipal > 0 {
				targetEnt = lEnt
				lc = c
				break
			}
		}
	}
	if targetEnt == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: spec.EmptyDetail}
	}
	pay := min(amount, lc.RemainingPrincipal)
	if !canAffordWithAutoFX(state, actor.ID, lc.Currency, resCC.Currency, pay) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: pay, RequiredCcy: lc.Currency,
			Detail: spec.NeedCashDetail,
		}
	}
	depth := city.MonthlyDepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	var scaledWage kernel.Amount
	if spec.ComputeScaled {
		scaledWage = modern.ScaledNominalAmount(city.MedianFormalWage, resCC.CPIIndex, state.RedenomFactor[resCC.Currency])
	}
	lender := lc.LenderID
	if lender == 0 {
		if spec.FallbackCapPool {
			lender = modern.FindCapitalMarketsPoolID(state)
		}
		if lender == 0 {
			lender = resCC.HouseholdPoolID
		}
	}
	return ActionPlan{
		CommandType: spec.CommandType,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef(spec.DeltaLabelKey, nil),
			Before: e.FormatDisplayMoney(lc.RemainingPrincipal, lc.Currency),
			After:  e.FormatDisplayMoney(lc.RemainingPrincipal-pay, lc.Currency),
			Delta:  "-" + e.FormatDisplayMoney(pay, lc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: loanRepaymentPlan{
			ActorID: actor.ID, LoanID: targetEnt.ID, ContractID: lc.ContractID, LenderID: lender,
			Currency: lc.Currency, ResCcy: resCC.Currency, DepthUSD: depth, PayAmount: pay, ScaledWage: scaledWage,
		},
	}, nil
}

func executeLoanRepayment(
	ctx *kernel.TickContext,
	p loanRepaymentPlan,
	transferTag string,
	nextMinPay func(lc modern.LoanComponent, scaledWage kernel.Amount) kernel.Amount,
	chronicleKey string,
) error {
	ws := ctx.State
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.LenderID, p.Currency, p.ResCcy, p.PayAmount, p.DepthUSD, transferTag); err != nil {
		return err
	}
	loanEnt := ws.Entities.Get(p.LoanID)
	lc, _, _ := kernel.GetComponent[modern.LoanComponent](loanEnt, ctx.Components, modern.CompLoan)
	lc.RemainingPrincipal -= p.PayAmount
	if lc.RemainingPrincipal <= 0 {
		lc.RemainingPrincipal = 0
		if c := ws.Contracts.Get(p.ContractID); c != nil {
			c.Active = false
			c.Amount = 0
			c.ArrearsAmount = 0
			ws.Contracts.RebuildIndexes()
		}
	} else if c := ws.Contracts.Get(p.ContractID); c != nil {
		c.Amount = nextMinPay(lc, p.ScaledWage)
		c.Active = true
		ws.Contracts.RebuildIndexes()
	}
	if err := kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, lc); err != nil {
		return err
	}
	if chronicleKey != "" {
		ctx.RecordChronicle("finance", kernel.NewTextRef(chronicleKey, map[string]kernel.ParamValue{
			"Amount": kernel.MoneyValParam(p.PayAmount, p.Currency),
		}), nil)
	}
	return nil
}

type repayCreditLineHandler struct{ eng *Engine }

func (h *repayCreditLineHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RepayCreditLinePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	return h.eng.planLoanRepayment(state, p.LoanID, p.Amount, loanRepaymentSpec{
		CommandType:    CmdRepayCreditLine,
		LoanKind:       modern.LoanKindCreditLine,
		DeltaLabelKey:  "modern.delta.credit_line",
		EmptyDetail:    "no active credit line balance to repay",
		NeedCashDetail: "insufficient funds to repay credit line",
		ComputeScaled:  true,
	})
}

func (h *repayCreditLineHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(loanRepaymentPlan)
	if !ok {
		return fmt.Errorf("%w: invalid repay_credit_line plan", ErrInvalidCommand)
	}
	return executeLoanRepayment(ctx, p, "loan:credit_line_repay", func(lc modern.LoanComponent, scaledWage kernel.Amount) kernel.Amount {
		return modern.ComputeCreditLineMinPayment(lc.RemainingPrincipal, lc.AnnualRate, scaledWage)
	}, "")
}

func (e *Engine) sumRevolvingLoanDrawn(
	state *kernel.WorldState,
	actorID kernel.EntityID,
	loanKind string,
	localCcy kernel.ResourceID,
) (existingID kernel.EntityID, currentDrawn, totalAllCcyDrawnUSD kernel.Amount) {
	for _, lid := range modern.SortedLoanIDsForActor(state, actorID) {
		if lEnt := state.Entities.Get(lid); lEnt != nil && lEnt.Alive {
			if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, e.Components, modern.CompLoan); okL && lc.LoanKind == loanKind {
				if lc.RemainingPrincipal > 0 {
					totalAllCcyDrawnUSD += modern.ConvertCurrencyFX(state, lc.RemainingPrincipal, lc.Currency, kernel.ReserveCurrency)
				}
				if lc.Currency == localCcy && existingID == 0 {
					existingID = lid
					currentDrawn = lc.RemainingPrincipal
				}
			}
		}
	}
	return existingID, currentDrawn, totalAllCcyDrawnUSD
}

func (e *Engine) qualifyingMonthlyIncomeLocal(ws *kernel.WorldState, actor *kernel.Entity, pc modern.PersonComponent, cc modern.CountryComponent) kernel.Amount {
	var total kernel.Amount
	if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); ok && car.EmployerID != 0 {
		netInc, _ := e.monthlyIncomeAndTaxLocal(ws, pc, car, cc)
		total += netInc
	}
	total += e.monthlyPassiveIncomeLocal(ws, actor, cc)
	if total < 0 {
		total = 0
	}
	return total
}

func (e *Engine) activeMonthlyDebtLocal(ws *kernel.WorldState, actorID kernel.EntityID, targetCcy kernel.ResourceID) kernel.Amount {
	var sum kernel.Amount
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == actorID && (c.Priority == kernel.PrioritySecuredDebt || c.Priority == kernel.PriorityUnsecuredDebt) {
			sum += modern.ConvertCurrencyFX(ws, c.Amount, c.Resource, targetCcy)
		}
	}
	return sum
}
