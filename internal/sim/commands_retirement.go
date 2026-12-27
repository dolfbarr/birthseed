package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

const (
	// CmdContributeRetirement deposits cash into the residence country's tax-advantaged retirement wrapper.
	CmdContributeRetirement = "contribute_retirement"
	// CmdWithdrawRetirement withdraws funds from a retirement wrapper account with statutory tax/penalty handling.
	CmdWithdrawRetirement = "withdraw_retirement"
)

// ContributeRetirementPayload configures a voluntary tax-advantaged retirement contribution.
type ContributeRetirementPayload struct {
	Amount kernel.Amount `json:"amount"`
}

// WithdrawRetirementPayload configures a withdrawal from a held retirement account (empty CountryISO3 = auto-select).
// Reason may be "housing" or "medical" to claim statutory mandatory-provident (e.g. CPF OA/Medisave) 0% penalty carve-out.
type WithdrawRetirementPayload struct {
	CountryISO3 string        `json:"country_iso3,omitempty"`
	Amount      kernel.Amount `json:"amount"`
	Reason      string        `json:"reason,omitempty"`
}

func (e *Engine) registerRetirementCommands() {
	e.RegisterCommand(CmdContributeRetirement, &contributeRetirementHandler{eng: e})
	e.RegisterCommand(CmdWithdrawRetirement, &withdrawRetirementHandler{eng: e})
}

// reconcilePensionsOnLoad hydrates country & SimLOD pension fields and backfills RetiredAtAge on pre-v0.16.2 saves.
func (e *Engine) reconcilePensionsOnLoad(simVersion string) {
	if e == nil || e.State == nil || e.Components == nil || !kernel.SemVerLess(simVersion, "0.16.2") {
		return
	}
	ws := e.State
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(cid)
		if ent == nil || !ent.Alive {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, e.Components, modern.CompCountry); ok && !modern.HasHydratedPension(cc) {
			modern.HydrateCountryPension(&cc)
			_ = kernel.SetComponent(ent, e.Components, modern.CompCountry, cc)
		}
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPool) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](ent, e.Components, modern.CompSimLOD)
		if !ok || len(comp.Countries) == 0 {
			continue
		}
		changed := false
		for i := range comp.Countries {
			c := &comp.Countries[i]
			if c.StatRetireAge <= 0 || c.WrapperArch == "" {
				modern.HydrateSimLODPension(c)
				changed = true
			}
		}
		if changed {
			_ = kernel.SetComponent(ent, e.Components, modern.CompSimLOD, comp)
		}
	}
	for _, eid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(eid)
		if ent == nil || !ent.Alive {
			continue
		}
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson); ok && pc.Retired && pc.RetiredAtAge == 0 {
			pc.RetiredAtAge = pc.AgeYears
			if pc.PensionClaimAge == 0 {
				pc.PensionClaimAge = pc.AgeYears
			}
			_ = kernel.SetComponent(ent, e.Components, modern.CompPerson, pc)
		}
	}
}

type contributeRetirementPlan struct {
	ActorID      kernel.EntityID
	CountryISO3  string
	WrapperKey   string
	Currency     kernel.ResourceID
	TaxTreatment string
	UnlockAge    int
	PenaltyRate  float64
	CapPoolID    kernel.EntityID
	TreasuryID   kernel.EntityID
	MatchPayerID kernel.EntityID
	MatchAllowOD bool
	MatchReason  string
	Amount       kernel.Amount
	MatchAmt        kernel.Amount
	RebateAmt       kernel.Amount
	NewYTD          kernel.Amount
	NewYTDRebate    kernel.Amount
	ContribAge      int
	Year            int
}

type contributeRetirementHandler struct {
	eng *Engine
}

func (h *contributeRetirementHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p ContributeRetirementPayload
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: "retirement contributions require age >= 18",
		}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeIncarcerated,
			Status: wire.ActionStatusBlocked,
			Detail: "action unavailable while incarcerated",
		}
	}
	pol := modern.EffectiveCountryPensionPolicy(cc)
	if pol.WrapperArch != modern.WrapperVoluntaryTaxDeferred && pol.WrapperArch != modern.WrapperMandatoryProvident {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "no tax-advantaged retirement wrapper available in current country",
		}
	}
	if p.Amount <= 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "contribution amount must be positive",
		}
	}

	curYear := int(state.Clock.Tick / 12)
	var prevBal, ytd, ytdRebateBasis kernel.Amount
	for _, acct := range pc.RetirementAccounts {
		if acct.CountryISO3 == cc.ISO3 {
			prevBal = acct.Balance
			if acct.YTDResetYear == curYear {
				ytd = acct.YTDContrib
				ytdRebateBasis = acct.YTDRebateBasis
			}
			break
		}
	}
	capLocal := modern.AnnualWrapperCapLocalWithCPI(state, cc, pol, modern.USCPIIndex(state, h.eng.Components))
	if capLocal > 0 && ytd+p.Amount > capLocal {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "contribution exceeds remaining annual retirement limit",
		}
	}
	cash := state.Ledger.Balance(actor.ID, cc.Currency)
	if cash < p.Amount {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: p.Amount,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient cash for retirement contribution",
		}
	}

	capPoolID := modern.FindCapitalMarketsPoolID(state)
	if capPoolID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: missing capital markets custody pool", ErrInvalidCommand)
	}

	var matchAmt kernel.Amount
	var matchPayerID kernel.EntityID
	var matchOD bool
	matchReason := "retirement:match"
	if pol.WrapperMatchRate > 0 {
		matchBps := int64(math.Round(pol.WrapperMatchRate * 10_000))
		if pol.StateMatch && cc.TreasuryID != 0 {
			if v, mErr := kernel.MulDiv(p.Amount, matchBps, 10_000); mErr == nil && v > 0 {
				matchAmt = v
				matchPayerID = cc.TreasuryID
				matchOD = true
				matchReason = "retirement:state_match"
			}
		} else if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
			if v, mErr := kernel.MulDiv(p.Amount, matchBps, 10_000); mErr == nil && v > 0 {
				matchAmt = v
				if state.Ledger.Balance(car.EmployerID, cc.Currency) >= matchAmt {
					matchPayerID = car.EmployerID
					matchOD = false
				} else {
					matchPayerID = cc.HouseholdPoolID
					matchOD = true
				}
			}
		}
	}

	// QA-01: Cap EET tax rebate to actual positive annual taxable income (employment salary +
	// positive owned-business net income) minus already-rebated YTD contributions so zero-income
	// actors cannot mint risk-free Treasury rebates.
	var rebateAmt kernel.Amount
	var rebateBasisUsed kernel.Amount
	if pol.TaxTreatment == modern.RetirementTaxEET && cc.TreasuryID != 0 && cc.IncomeTaxRate > 0 {
		var annualTaxableLocal kernel.Amount
		if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); hasCar && car.EmployerID != 0 && car.MonthlySalary > 0 {
			salLocal := modern.ConvertCurrencyFX(state, car.MonthlySalary, car.Currency, cc.Currency)
			if salLocal > 0 {
				annualTaxableLocal += salLocal * 12
			}
		}
		for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			bizEnt := state.Entities.Get(edge.To)
			if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
				continue
			}
			if fc, okF, _ := kernel.BorrowComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm); okF && len(fc.TrailingEBITDA) > 0 {
				lastEBITDA := fc.TrailingEBITDA[len(fc.TrailingEBITDA)-1]
				if lastEBITDA > 0 {
					ebitdaLocal := modern.ConvertCurrencyFX(state, lastEBITDA, fc.Currency, cc.Currency)
					if ebitdaLocal > 0 {
						annualTaxableLocal += ebitdaLocal * 12
					}
				}
			}
		}
		remainingHeadroom := max(annualTaxableLocal-ytdRebateBasis, 0)
		rebateBasisUsed = min(p.Amount, remainingHeadroom)
		if rebateBasisUsed > 0 {
			taxRate := clampFloat(cc.IncomeTaxRate, 0, 0.55)
			taxBps := int64(math.Round(taxRate * 10_000))
			if v, rErr := kernel.MulDiv(rebateBasisUsed, taxBps, 10_000); rErr == nil && v > 0 {
				rebateAmt = v
			}
		}
	}

	afterCash := cash - p.Amount + rebateAmt
	netCashDelta := rebateAmt - p.Amount
	netCashDeltaStr := "+" + h.eng.FormatDisplayMoney(netCashDelta, cc.Currency)
	if netCashDelta < 0 {
		netCashDeltaStr = "-" + h.eng.FormatDisplayMoney(-netCashDelta, cc.Currency)
	}
	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(cash, cc.Currency),
			After:  h.eng.FormatDisplayMoney(afterCash, cc.Currency),
			Delta:  netCashDeltaStr,
		},
		{
			Label:  kernel.NewTextRef("modern.delta.retirement_balance", nil),
			Before: h.eng.FormatDisplayMoney(prevBal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(prevBal+p.Amount+matchAmt, cc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(p.Amount+matchAmt, cc.Currency),
		},
	}
	if matchAmt > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.retirement_match", nil),
			Before: h.eng.FormatDisplayMoney(0, cc.Currency),
			After:  h.eng.FormatDisplayMoney(matchAmt, cc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(matchAmt, cc.Currency),
		})
	}
	if rebateAmt > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.tax_rebate", nil),
			Before: h.eng.FormatDisplayMoney(0, cc.Currency),
			After:  h.eng.FormatDisplayMoney(rebateAmt, cc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(rebateAmt, cc.Currency),
		})
	}

	return ActionPlan{
		CommandType:      CmdContributeRetirement,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1, FinalOdds: 1},
		InternalData: contributeRetirementPlan{
			ActorID:      actor.ID,
			CountryISO3:  cc.ISO3,
			WrapperKey:   pol.WrapperKey,
			Currency:     cc.Currency,
			TaxTreatment: pol.TaxTreatment,
			UnlockAge:    pol.UnlockAge,
			PenaltyRate:  pol.EarlyPenaltyRate,
			CapPoolID:    capPoolID,
			TreasuryID:   cc.TreasuryID,
			MatchPayerID: matchPayerID,
			MatchAllowOD: matchOD,
			MatchReason:  matchReason,
			Amount:       p.Amount,
			MatchAmt:        matchAmt,
			RebateAmt:       rebateAmt,
			NewYTD:          ytd + p.Amount,
			NewYTDRebate:    ytdRebateBasis + rebateBasisUsed,
			ContribAge:      pc.AgeYears,
			Year:            curYear,
		},
	}, nil
}

func (h *contributeRetirementHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(contributeRetirementPlan)
	if !ok {
		return fmt.Errorf("%w: invalid contribute retirement plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not alive", ErrInvalidCommand)
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if err != nil || !ok {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, p.CapPoolID, p.Currency, p.Amount, "retirement:contrib", false); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.MatchAmt > 0 && p.MatchPayerID != 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, p.MatchPayerID, p.CapPoolID, p.Currency, p.MatchAmt, p.MatchReason, p.MatchAllowOD)
	}
	if p.RebateAmt > 0 && p.TreasuryID != 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, p.TreasuryID, actor.ID, p.Currency, p.RebateAmt, "retirement:tax_rebate", true)
	}

	idx := -1
	for i := range pc.RetirementAccounts {
		if pc.RetirementAccounts[i].CountryISO3 == p.CountryISO3 {
			idx = i
			break
		}
	}
	if idx < 0 {
		pc.RetirementAccounts = append(pc.RetirementAccounts, modern.RetirementAccount{
			CountryISO3:      p.CountryISO3,
			WrapperKey:       p.WrapperKey,
			Currency:         p.Currency,
			TaxTreatment:     p.TaxTreatment,
			UnlockAge:        p.UnlockAge,
			EarlyPenaltyRate: p.PenaltyRate,
			YTDResetYear:     p.Year,
		})
		idx = len(pc.RetirementAccounts) - 1
	}
	acct := &pc.RetirementAccounts[idx]
	acct.Balance += p.Amount + p.MatchAmt
	acct.CostBasis += p.Amount
	acct.YTDContrib = p.NewYTD
	acct.YTDResetYear = p.Year
	acct.YTDRebateBasis = p.NewYTDRebate
	acct.LastContribTick = ws.Clock.Tick
	acct.LastContribAge = p.ContribAge
	if p.RebateAmt > 0 {
		acct.LastContribRebate += p.RebateAmt
	}
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc); err != nil {
		return err
	}

	ctx.RecordChronicle("economy", kernel.NewTextRef("modern.chron.retirement_contrib", map[string]kernel.ParamValue{
		"Amount":  kernel.MoneyValParam(p.Amount, p.Currency),
		"Wrapper": kernel.RefParam(kernel.NewTextRef(p.WrapperKey, nil)),
		"Match":   kernel.MoneyValParam(p.MatchAmt, p.Currency),
	}), nil)
	return nil
}

type withdrawRetirementPlan struct {
	ActorID      kernel.EntityID
	AccountIndex int
	CountryISO3  string
	WrapperKey   string
	Currency     kernel.ResourceID
	CapPoolID    kernel.EntityID
	TreasuryID   kernel.EntityID
	Amount       kernel.Amount
	PenaltyAmt   kernel.Amount
	TaxAmt       kernel.Amount
	NetPayout    kernel.Amount
	RemoveZero   bool
}

type withdrawRetirementHandler struct {
	eng *Engine
}

func (h *withdrawRetirementHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p WithdrawRetirementPayload
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeIncarcerated,
			Status: wire.ActionStatusBlocked,
			Detail: "action unavailable while incarcerated",
		}
	}

	idx := -1
	if p.CountryISO3 != "" {
		for i, acct := range pc.RetirementAccounts {
			if strings.EqualFold(acct.CountryISO3, p.CountryISO3) && acct.Balance > 0 {
				idx = i
				break
			}
		}
	} else {
		for i, acct := range pc.RetirementAccounts {
			if acct.CountryISO3 == cc.ISO3 && acct.Balance > 0 {
				idx = i
				break
			}
		}
		if idx < 0 {
			for i, acct := range pc.RetirementAccounts {
				if acct.Balance > 0 {
					idx = i
					break
				}
			}
		}
	}
	if idx < 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "no positive retirement account balance to withdraw",
		}
	}
	acct := pc.RetirementAccounts[idx]
	if p.Amount <= 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "withdrawal amount must be positive",
		}
	}
	if p.Amount > acct.Balance {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "withdrawal exceeds retirement account balance",
		}
	}

	capPoolID := modern.FindCapitalMarketsPoolID(state)
	if capPoolID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: missing capital markets custody pool", ErrInvalidCommand)
	}
	acctCC := cc
	if _, resolvedCC, okR := modern.ResolveCountryByISO(state, h.eng.Components, acct.CountryISO3); okR {
		acctCC = resolvedCC
	}
	treasuryID := acctCC.TreasuryID
	if treasuryID == 0 {
		treasuryID = cc.TreasuryID
	}

	// QA-01: Block same-tick EET contribute+withdraw arbitrage at or above unlock age.
	if acct.TaxTreatment == modern.RetirementTaxEET &&
		acct.LastContribRebate > 0 &&
		acct.LastContribTick == state.Clock.Tick &&
		acct.LastContribAge == pc.AgeYears &&
		pc.AgeYears >= acct.UnlockAge {
		return ActionPlan{}, &ActionBlockedError{
			Code:           ErrorCode("modern.err.v322_retirement_same_tick_lock"),
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: 1,
		}
	}

	var penaltyAmt, taxAmt kernel.Amount
	acctPol := modern.PensionPolicyForISO(acct.CountryISO3, acctCC.GDPPerCapitaUSD)
	reasonNorm := strings.ToLower(strings.TrimSpace(p.Reason))
	providentCarveOut := false
	if acctPol.WrapperArch == modern.WrapperMandatoryProvident && (reasonNorm == "housing" || reasonNorm == "medical") {
		switch reasonNorm {
		case "housing":
			hasQualifyingHousing := pc.SelfBuild != nil && pc.SelfBuild.Stage < modern.SelfBuildStageCount
			if !hasQualifyingHousing {
				for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
					pEnt := state.Entities.Get(edge.To)
					if pEnt == nil || !pEnt.Alive || pEnt.Kind != kernel.KindProperty {
						continue
					}
					if prop, okP, _ := kernel.BorrowComponent[modern.PropertyComponent](pEnt, h.eng.Components, modern.CompProperty); okP &&
						(prop.IsPrimary || !modern.IsCommercialPropertyClass(prop.PropertyClass)) {
						hasQualifyingHousing = true
						break
					}
				}
			}
			if !hasQualifyingHousing {
				for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwes) {
					lEnt := state.Entities.Get(edge.To)
					if lEnt == nil || !lEnt.Alive || lEnt.Kind != kernel.KindLoan {
						continue
					}
					if lc, okL, _ := kernel.BorrowComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan); okL &&
						lc.RemainingPrincipal > 0 && lc.LoanKind == modern.LoanKindMortgage {
						hasQualifyingHousing = true
						break
					}
				}
			}
			if !hasQualifyingHousing {
				return ActionPlan{}, &ActionBlockedError{
					Code:   ErrorCode("modern.err.v322_cpf_housing_prereq"),
					Status: wire.ActionStatusPrereq,
				}
			}
			providentCarveOut = true
		case "medical":
			hasQualifyingMedical := actor.BaseStats["core:stat:health"] < 75.0
			if !hasQualifyingMedical {
				if hc, okH, _ := kernel.BorrowComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth); okH {
					if hc.MedicalLeaveUntilTick > state.Clock.Tick || len(hc.ActiveSymptoms) > 0 || len(hc.Chronics) > 0 || (hc.Oncology != nil && hc.Oncology.Active) {
						hasQualifyingMedical = true
					}
				}
			}
			if !hasQualifyingMedical {
				return ActionPlan{}, &ActionBlockedError{
					Code:   ErrorCode("modern.err.v322_cpf_medical_prereq"),
					Status: wire.ActionStatusPrereq,
				}
			}
			providentCarveOut = true
		}
	}
	if pc.AgeYears < acct.UnlockAge && acct.EarlyPenaltyRate > 0 && !providentCarveOut {
		penBps := int64(math.Round(acct.EarlyPenaltyRate * 10_000))
		if v, pErr := kernel.MulDiv(p.Amount, penBps, 10_000); pErr == nil && v > 0 {
			penaltyAmt = v
		}
	}
	if acct.TaxTreatment == modern.RetirementTaxEET && acctCC.IncomeTaxRate > 0 {
		rate := clampFloat(acctCC.IncomeTaxRate, 0, 0.55)
		recentUnlockContrib := acct.LastContribRebate > 0 &&
			acct.LastContribAge >= acct.UnlockAge &&
			state.Clock.Tick >= acct.LastContribTick &&
			state.Clock.Tick-acct.LastContribTick < 12
		if pc.AgeYears >= acct.UnlockAge && !recentUnlockContrib {
			rate *= 0.65
		}
		taxBps := int64(math.Round(rate * 10_000))
		if v, tErr := kernel.MulDiv(p.Amount, taxBps, 10_000); tErr == nil && v > 0 {
			taxAmt = v
		}
	}
	if penaltyAmt+taxAmt > p.Amount {
		taxAmt = max(p.Amount-penaltyAmt, 0)
	}
	netPayout := p.Amount - penaltyAmt - taxAmt

	cash := state.Ledger.Balance(actor.ID, acct.Currency)
	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(acct.Currency))}),
			Before: h.eng.FormatDisplayMoney(cash, acct.Currency),
			After:  h.eng.FormatDisplayMoney(cash+netPayout, acct.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(netPayout, acct.Currency),
		},
		{
			Label:  kernel.NewTextRef("modern.delta.retirement_balance", nil),
			Before: h.eng.FormatDisplayMoney(acct.Balance, acct.Currency),
			After:  h.eng.FormatDisplayMoney(acct.Balance-p.Amount, acct.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(p.Amount, acct.Currency),
		},
	}
	if penaltyAmt > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.early_penalty", nil),
			Before: h.eng.FormatDisplayMoney(0, acct.Currency),
			After:  h.eng.FormatDisplayMoney(penaltyAmt, acct.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(penaltyAmt, acct.Currency),
		})
	}
	if taxAmt > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.withdraw_tax", nil),
			Before: h.eng.FormatDisplayMoney(0, acct.Currency),
			After:  h.eng.FormatDisplayMoney(taxAmt, acct.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(taxAmt, acct.Currency),
		})
	}

	return ActionPlan{
		CommandType:      CmdWithdrawRetirement,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1, FinalOdds: 1},
		InternalData: withdrawRetirementPlan{
			ActorID:      actor.ID,
			AccountIndex: idx,
			CountryISO3:  acct.CountryISO3,
			WrapperKey:   acct.WrapperKey,
			Currency:     acct.Currency,
			CapPoolID:    capPoolID,
			TreasuryID:   treasuryID,
			Amount:       p.Amount,
			PenaltyAmt:   penaltyAmt,
			TaxAmt:       taxAmt,
			NetPayout:    netPayout,
			RemoveZero:   acct.Balance == p.Amount && acct.CountryISO3 != cc.ISO3,
		},
	}, nil
}

func (h *withdrawRetirementHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(withdrawRetirementPlan)
	if !ok {
		return fmt.Errorf("%w: invalid withdraw retirement plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not alive", ErrInvalidCommand)
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if err != nil || !ok {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if p.AccountIndex < 0 || p.AccountIndex >= len(pc.RetirementAccounts) {
		return fmt.Errorf("%w: missing retirement account", ErrInvalidCommand)
	}
	acct := &pc.RetirementAccounts[p.AccountIndex]
	if acct.Balance < p.Amount {
		return fmt.Errorf("%w: insufficient retirement balance", ErrInvalidCommand)
	}

	if err := ws.Ledger.Transfer(ws.Clock.Tick, p.CapPoolID, actor.ID, p.Currency, p.Amount, "retirement:withdraw", true); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.PenaltyAmt > 0 && p.TreasuryID != 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, p.TreasuryID, p.Currency, p.PenaltyAmt, "retirement:early_penalty", false)
	}
	if p.TaxAmt > 0 && p.TreasuryID != 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, p.TreasuryID, p.Currency, p.TaxAmt, "retirement:withdraw_tax", false)
	}

	oldBal := acct.Balance
	acct.Balance -= p.Amount
	if acct.CostBasis > 0 && oldBal > 0 {
		if basisDec, bErr := kernel.MulDiv(acct.CostBasis, int64(p.Amount), int64(oldBal)); bErr == nil {
			acct.CostBasis = max(acct.CostBasis-basisDec, 0)
		}
	}
	if p.RemoveZero && acct.Balance <= 0 {
		pc.RetirementAccounts = append(pc.RetirementAccounts[:p.AccountIndex], pc.RetirementAccounts[p.AccountIndex+1:]...)
	}
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc); err != nil {
		return err
	}

	ctx.RecordChronicle("economy", kernel.NewTextRef("modern.chron.retirement_withdraw", map[string]kernel.ParamValue{
		"Net":     kernel.MoneyValParam(p.NetPayout, p.Currency),
		"Tax":     kernel.MoneyValParam(p.TaxAmt, p.Currency),
		"Penalty": kernel.MoneyValParam(p.PenaltyAmt, p.Currency),
		"Wrapper": kernel.RefParam(kernel.NewTextRef(p.WrapperKey, nil)),
	}), nil)
	return nil
}
