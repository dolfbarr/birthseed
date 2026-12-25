package sim

import (
	"encoding/json"
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// v0.20.5 Philanthropy, Endowed Private Foundations, Child Trusts, Angel/VC LP & SBLOC commands.
const (
	CmdDonateCharity    = "donate_charity"
	CmdCreateFoundation = "create_foundation"
	CmdCreateChildTrust = "create_child_trust"
	CmdInvestAngel      = "invest_angel"
	CmdCommitLPFund     = "commit_lp_fund"
	CmdDrawSBLOC        = "draw_sbloc"
	CmdRepaySBLOC       = "repay_sbloc"
)

func registerV0205WealthCommands(e *Engine) {
	e.RegisterCommand(CmdDonateCharity, &donateCharityHandler{eng: e})
	e.RegisterCommand(CmdCreateFoundation, &createFoundationHandler{eng: e})
	e.RegisterCommand(CmdCreateChildTrust, &createChildTrustHandler{eng: e})
	e.RegisterCommand(CmdInvestAngel, &investAngelHandler{eng: e})
	e.RegisterCommand(CmdCommitLPFund, &commitLPFundHandler{eng: e})
	e.RegisterCommand(CmdDrawSBLOC, &drawSBLOCHandler{eng: e})
	e.RegisterCommand(CmdRepaySBLOC, &repaySBLOCHandler{eng: e})
}

func hasActiveDebtArrears(ws *kernel.WorldState, actorID kernel.EntityID) bool {
	if ws == nil || ws.Contracts == nil {
		return false
	}
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == actorID && c.ArrearsAmount > 0 {
			return true
		}
	}
	return false
}

func checkPhilanthropyConveyanceGuard(ws *kernel.WorldState, pc modern.PersonComponent, actionLabel string) error {
	if pc.AgeYears < 18 {
		return &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: actionLabel + "_age_18"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	if ws.Clock.Tick < pc.BankruptUntilTick || hasActiveDebtArrears(ws, ws.ActiveActorID) {
		return &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "No arrears/bankruptcy",
			PrereqTextRU: "Без просрочек/банкротства",
			Detail:       "philanthropy_arrears_or_bankruptcy",
		}
	}
	return nil
}

func checkSBLOCCollateralSellGuard(ws *kernel.WorldState, comps *kernel.ComponentRegistry, actorID kernel.EntityID, soldVal kernel.Amount, soldCcy kernel.ResourceID) error {
	if ws == nil || comps == nil || actorID == 0 || soldVal <= 0 {
		return nil
	}
	// E-P0-7: Sum ALL active SBLOC debt across ALL currencies in USD before checking remaining LTV.
	var totalSBLOCDebtUSD kernel.Amount
	for _, lid := range modern.SortedLoanIDsForActor(ws, actorID) {
		lEnt := ws.Entities.Get(lid)
		if lEnt == nil || !lEnt.Alive {
			continue
		}
		lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, comps, modern.CompLoan)
		if !okL || lc.LoanKind != modern.LoanKindSBLOC || lc.RemainingPrincipal <= 0 {
			continue
		}
		totalSBLOCDebtUSD += modern.ConvertCurrencyFX(ws, lc.RemainingPrincipal, lc.Currency, kernel.ReserveCurrency)
	}
	if totalSBLOCDebtUSD <= 0 {
		return nil
	}
	collatUSD, _, _ := modern.ComputeEligibleSBLOCCollateral(ws, comps, actorID, kernel.ReserveCurrency)
	soldUSD := modern.ConvertCurrencyFX(ws, soldVal, soldCcy, kernel.ReserveCurrency)
	remCollatUSD := max(0, collatUSD-soldUSD)
	if modern.ComputeSBLOCLTV(totalSBLOCDebtUSD, remCollatUSD) > modern.SBLOCMaxDrawLTV+0.0001 {
		return &ActionBlockedError{
			Status:    wire.ActionStatusBlocked,
			PrereqKey: "modern.prereq.sbloc_collateral",
			Detail:    "sbloc_collateral_locked",
		}
	}
	return nil
}

// --- 1. DonateCharity ---

// DonateCharityPayload submits a direct charitable contribution eligible for capped PIT deduction.
type DonateCharityPayload struct {
	Amount kernel.Amount `json:"amount"`
	Cause  string        `json:"cause,omitempty"`
}

type donateCharityPlan struct {
	ActorID    kernel.EntityID
	Cause      string
	Currency   kernel.ResourceID
	HHPoolID   kernel.EntityID
	TreasuryID kernel.EntityID
	Amount     kernel.Amount
	AmountUSD  kernel.Amount
	RebateAmt  kernel.Amount
	CurYear    int
	NewYTD     kernel.Amount
}

type donateCharityHandler struct{ eng *Engine }

func (h *donateCharityHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p DonateCharityPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.Amount <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: charitable donation must be positive", ErrInvalidCommand)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if err := checkPhilanthropyConveyanceGuard(state, pc, "charity"); err != nil {
		return ActionPlan{}, err
	}
	minCharityLocal := modern.ConvertCurrencyFX(state, 5_000, kernel.ReserveCurrency, cc.Currency) // $50 USD min
	if minCharityLocal < 100 {
		minCharityLocal = 100
	}
	if p.Amount < minCharityLocal {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: minCharityLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "charity_min_amount",
		}
	}
	cash := state.Ledger.Balance(actor.ID, cc.Currency)
	if cash < p.Amount {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: p.Amount,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for charitable gift",
		}
	}

	cause := modern.NormalizeFoundationFocus(p.Cause)
	curYear := int(state.Clock.Tick / 12)
	ytd := pc.YTDCharitableGivingLocal
	if pc.YTDCharityResetYear != curYear {
		ytd = 0
	}
	effRate, treasID := modern.ComputeEffectiveTaxRateForCharity(state, h.eng.Components, pc)
	annInc := modern.EstimateAnnualTaxableIncomeLocal(state, h.eng.Components, actor.ID, cc.Currency)
	deductible, rebate := modern.ComputeCharitableTaxRebate(p.Amount, ytd, annInc, effRate)
	amtUSD := modern.ConvertCurrencyFX(state, p.Amount, cc.Currency, kernel.ReserveCurrency)

	netCashDelta := rebate - p.Amount
	deltaStr := "+" + h.eng.FormatDisplayMoney(netCashDelta, cc.Currency)
	if netCashDelta < 0 {
		deltaStr = "-" + h.eng.FormatDisplayMoney(-netCashDelta, cc.Currency)
	}
	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(cash, cc.Currency),
			After:  h.eng.FormatDisplayMoney(cash+netCashDelta, cc.Currency),
			Delta:  deltaStr,
		},
		{
			Label:  kernel.NewTextRef("modern.delta.charity_gift", nil),
			Before: h.eng.FormatDisplayMoney(pc.TotalCharityDonatedUSD, kernel.ReserveCurrency),
			After:  h.eng.FormatDisplayMoney(pc.TotalCharityDonatedUSD+amtUSD, kernel.ReserveCurrency),
			Delta:  "+" + h.eng.FormatDisplayMoney(amtUSD, kernel.ReserveCurrency),
		},
	}
	if rebate > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.tax_rebate", nil),
			Before: h.eng.FormatDisplayMoney(0, cc.Currency),
			After:  h.eng.FormatDisplayMoney(rebate, cc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(rebate, cc.Currency),
		})
	}

	return ActionPlan{
		CommandType:      CmdDonateCharity,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: donateCharityPlan{
			ActorID: actor.ID, Cause: cause, Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID,
			TreasuryID: treasID, Amount: p.Amount, AmountUSD: amtUSD, RebateAmt: rebate,
			CurYear: curYear, NewYTD: ytd + deductible,
		},
	}, nil
}

func (h *donateCharityHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(donateCharityPlan)
	if !ok {
		return fmt.Errorf("%w: invalid donate_charity plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not alive", ErrInvalidCommand)
	}
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okP {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if p.HHPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, p.HHPoolID, p.Currency, p.Amount, "charity:donation", false); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	if p.RebateAmt > 0 && p.TreasuryID != 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, p.TreasuryID, actor.ID, p.Currency, p.RebateAmt, "charity:tax_rebate", true)
	}

	pc.TotalCharityDonatedUSD += p.AmountUSD
	pc.CharityDonationCount++
	pc.YTDCharityResetYear = p.CurYear
	pc.YTDCharitableGivingLocal = p.NewYTD

	// AUD-11: Prevent rapid-fire charity stress/reputation farming; gate relief bonus on 3m cooldown & scale by amount.
	if pc.LastCharityBenefitTick == 0 || ws.Clock.Tick >= pc.LastCharityBenefitTick+3 {
		scale := clampFloat(float64(p.AmountUSD)/100_000.0, 0.15, 1.0)
		actor.BaseStats["core:stat:reputation"] = modern.ApplySoftCapGain(actor.BaseStats["core:stat:reputation"], 1.5*scale, 1.0, 92.0)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2.0*scale, 0, 100)
		pc.LastCharityBenefitTick = ws.Clock.Tick
	}

	earnedNow := false
	if pc.TotalCharityDonatedUSD >= modern.PhilanthropistThresholdUSD && pc.CharityDonationCount >= modern.PhilanthropistMinGifts {
		earnedNow = modern.GrantEarnedTrait(&pc, modern.EarnedPhilanthropist)
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.charity_donated", map[string]kernel.ParamValue{
		"Amount": kernel.MoneyValParam(p.Amount, p.Currency),
		"Rebate": kernel.MoneyValParam(p.RebateAmt, p.Currency),
	}), nil)
	if earnedNow {
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.philanthropist_earned", nil), nil)
	}
	return nil
}

// --- 2. CreateFoundation ---

// CreateFoundationPayload creates or endows an irrevocable Private Family Foundation with 5%/yr grant legacy.
type CreateFoundationPayload struct {
	Amount kernel.Amount `json:"amount"`
	Focus  string        `json:"focus,omitempty"`
}

type createFoundationPlan struct {
	ActorID      kernel.EntityID
	IsNew        bool
	EscrowID     kernel.EntityID
	Focus        string
	Currency     kernel.ResourceID
	EscrowCcy    kernel.ResourceID
	TreasuryID   kernel.EntityID
	Amount       kernel.Amount
	AmountUSD    kernel.Amount
	TransferAmt  kernel.Amount
	RebateAmt    kernel.Amount
	CurYear      int
	NewYTD       kernel.Amount
	PrevCorpus   kernel.Amount
	FounderNameE string
	FounderNameR string
	DepthUSD     kernel.Amount
}

type createFoundationHandler struct{ eng *Engine }

func (h *createFoundationHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CreateFoundationPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.Amount <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: foundation endowment must be positive", ErrInvalidCommand)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if err := checkPhilanthropyConveyanceGuard(state, pc, "foundation"); err != nil {
		return ActionPlan{}, err
	}
	isNew := pc.Foundation == nil
	minLocal := modern.ConvertCurrencyFX(state, modern.FoundationMinCorpusUSD, kernel.ReserveCurrency, cc.Currency)
	if minLocal < 10_000 {
		minLocal = 10_000
	}
	if isNew && p.Amount < minLocal {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: minLocal,
			RequiredCcy:   cc.Currency,
			PrereqTextEN:  fmt.Sprintf("Min %s", h.eng.FormatDisplayMoney(minLocal, cc.Currency)),
			PrereqTextRU:  fmt.Sprintf("Мин. %s", h.eng.FormatDisplayMoney(minLocal, cc.Currency)),
			Detail:        "foundation_min_corpus",
		}
	}
	if !isNew {
		minTopUp := modern.ConvertCurrencyFX(state, 100_000, kernel.ReserveCurrency, cc.Currency) // $1,000 USD min top-up
		if minTopUp < 100 {
			minTopUp = 100
		}
		if p.Amount < minTopUp {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: minTopUp,
				RequiredCcy:   cc.Currency,
				Detail:        "foundation_min_topup",
			}
		}
	}
	cash := state.Ledger.Balance(actor.ID, cc.Currency)
	if cash < p.Amount {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: p.Amount,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds to endow foundation",
		}
	}

	focus := modern.NormalizeFoundationFocus(p.Focus)
	escrowCcy := cc.Currency
	var escrowID kernel.EntityID
	var prevCorpus kernel.Amount
	transferAmt := p.Amount
	if !isNew {
		escrowID = pc.Foundation.EscrowEntityID
		escrowCcy = pc.Foundation.Currency
		if p.Focus == "" && pc.Foundation.Focus != "" {
			focus = pc.Foundation.Focus
		}
		if escrowID != 0 {
			prevCorpus = state.Ledger.Balance(escrowID, escrowCcy)
		}
		if cc.Currency != escrowCcy {
			transferAmt = modern.ConvertCurrencyFX(state, p.Amount, cc.Currency, escrowCcy)
		}
	}

	curYear := int(state.Clock.Tick / 12)
	ytd := pc.YTDCharitableGivingLocal
	if pc.YTDCharityResetYear != curYear {
		ytd = 0
	}
	effRate, treasID := modern.ComputeEffectiveTaxRateForCharity(state, h.eng.Components, pc)
	annInc := modern.EstimateAnnualTaxableIncomeLocal(state, h.eng.Components, actor.ID, cc.Currency)
	deductible, rebate := modern.ComputeCharitableTaxRebate(p.Amount, ytd, annInc, effRate)

	netCashDelta := rebate - p.Amount
	deltaStr := "+" + h.eng.FormatDisplayMoney(netCashDelta, cc.Currency)
	if netCashDelta < 0 {
		deltaStr = "-" + h.eng.FormatDisplayMoney(-netCashDelta, cc.Currency)
	}
	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(cash, cc.Currency),
			After:  h.eng.FormatDisplayMoney(cash+netCashDelta, cc.Currency),
			Delta:  deltaStr,
		},
		{
			Label:  kernel.NewTextRef("modern.delta.foundation_corpus", nil),
			Before: h.eng.FormatDisplayMoney(prevCorpus, escrowCcy),
			After:  h.eng.FormatDisplayMoney(prevCorpus+transferAmt, escrowCcy),
			Delta:  "+" + h.eng.FormatDisplayMoney(transferAmt, escrowCcy),
		},
	}
	if rebate > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.tax_rebate", nil),
			Before: h.eng.FormatDisplayMoney(0, cc.Currency),
			After:  h.eng.FormatDisplayMoney(rebate, cc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(rebate, cc.Currency),
		})
	}
	depth := city.MonthlyDepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}

	return ActionPlan{
		CommandType:      CmdCreateFoundation,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: createFoundationPlan{
			ActorID:      actor.ID,
			IsNew:        isNew,
			EscrowID:     escrowID,
			Focus:        focus,
			Currency:     cc.Currency,
			EscrowCcy:    escrowCcy,
			TreasuryID:   treasID,
			Amount:       p.Amount,
			AmountUSD:    modern.ConvertCurrencyFX(state, p.Amount, cc.Currency, kernel.ReserveCurrency),
			TransferAmt:  transferAmt,
			RebateAmt:    rebate,
			CurYear:      curYear,
			NewYTD:       ytd + deductible,
			PrevCorpus:   prevCorpus,
			FounderNameE: pc.FullNameEN,
			FounderNameR: pc.FullNameRU,
			DepthUSD:     depth,
		},
	}, nil
}

func (h *createFoundationHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(createFoundationPlan)
	if !ok {
		return fmt.Errorf("%w: invalid create_foundation plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not alive", ErrInvalidCommand)
	}
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okP {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}

	escrowID := p.EscrowID
	if p.IsNew || escrowID == 0 {
		escrow := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPool, DefID: "modern:pool:foundation",
			NameRef: kernel.NewTextRef("modern.pool.foundation", nil), CreatedAt: ws.Clock.Tick, Alive: true,
		})
		escrowID = escrow.ID
		pc.Foundation = &modern.PrivateFoundationAccount{
			ID:              fmt.Sprintf("found_%d_%d", actor.ID, ws.Clock.Tick),
			EscrowEntityID:  escrowID,
			Focus:           p.Focus,
			Currency:        p.EscrowCcy,
			EstablishedTick: ws.Clock.Tick,
			FounderNameEN:   p.FounderNameE,
			FounderNameRU:   p.FounderNameR,
		}
	}
	if p.EscrowCcy == p.Currency {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, escrowID, p.Currency, p.Amount, "foundation:endow", false); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	} else {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, escrowID, p.EscrowCcy, p.Currency, p.TransferAmt, p.DepthUSD, "foundation:endow"); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	if p.RebateAmt > 0 && p.TreasuryID != 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, p.TreasuryID, actor.ID, p.Currency, p.RebateAmt, "charity:tax_rebate", true)
	}

	pc.Foundation.InitialCorpus += p.TransferAmt
	pc.Foundation.Focus = p.Focus
	pc.TotalCharityDonatedUSD += p.AmountUSD
	pc.CharityDonationCount++
	pc.YTDCharityResetYear = p.CurYear
	pc.YTDCharitableGivingLocal = p.NewYTD

	if p.IsNew || pc.Foundation.LastTopUpBonusTick == 0 || ws.Clock.Tick >= pc.Foundation.LastTopUpBonusTick+6 {
		repDelta := 2.0
		if p.IsNew {
			repDelta = 5.0
		}
		actor.BaseStats["core:stat:reputation"] = modern.ApplySoftCapGain(actor.BaseStats["core:stat:reputation"], repDelta, 1.0, 95.0)
		if ws.Graph != nil {
			for _, kind := range []string{kernel.RelInvestor, kernel.RelClient, kernel.RelMentor, kernel.RelColleague} {
				for _, edge := range ws.Graph.Outgoing(actor.ID, kind) {
					rel := ws.Graph.Get(edge.ID)
					if rel == nil || modern.CircleForRelation(rel) != modern.CircleUseful {
						continue
					}
					rel.Strength = math.Min(100, rel.Strength+3.0)
					if rel.Meta == nil {
						rel.Meta = map[string]float64{}
					}
					rel.Meta[modern.MetaInfluence] = math.Min(0.98, rel.Meta[modern.MetaInfluence]+0.03)
				}
			}
		}
		pc.Foundation.LastTopUpBonusTick = ws.Clock.Tick
	}

	earnedNow := modern.GrantEarnedTrait(&pc, modern.EarnedPhilanthropist)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}

	focusRef := kernel.RefParam(kernel.NewTextRef("modern.foundation.focus."+p.Focus, nil))
	if p.IsNew {
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.foundation_established", map[string]kernel.ParamValue{
			"Amount": kernel.MoneyValParam(p.TransferAmt, p.EscrowCcy),
			"Focus":  focusRef,
		}), nil)
	} else {
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.foundation_endowed", map[string]kernel.ParamValue{
			"Amount": kernel.MoneyValParam(p.TransferAmt, p.EscrowCcy),
			"Focus":  focusRef,
		}), nil)
	}
	if earnedNow {
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.philanthropist_earned", nil), nil)
	}
	return nil
}

// --- 3. CreateChildTrust ---

// CreateChildTrustPayload funds an escrowed TrustKindChildTrust for a living child unlocking at 18/21/25.
type CreateChildTrustPayload struct {
	ChildID     kernel.EntityID `json:"child_id"`
	Amount      kernel.Amount   `json:"amount"`
	UnlockAge   int             `json:"unlock_age"`
	Stipulation string          `json:"stipulation,omitempty"`
}

type createChildTrustPlan struct {
	ActorID     kernel.EntityID
	ChildID     kernel.EntityID
	ChildName   kernel.TextRef
	Currency    kernel.ResourceID
	Amount      kernel.Amount
	UnlockAge   int
	Stipulation string
	PrevTrust   kernel.Amount
}

type createChildTrustHandler struct{ eng *Engine }

func childTrustCooldownRemaining(state *kernel.WorldState, comps *kernel.ComponentRegistry, actorID kernel.EntityID, pc modern.PersonComponent) int {
	if pc.LastChildTrustTick > 0 {
		if state.Clock.Tick < pc.LastChildTrustTick+modern.ChildTrustCooldownTicks {
			return int((pc.LastChildTrustTick + modern.ChildTrustCooldownTicks) - state.Clock.Tick)
		}
		return 0
	}
	if state.Clock.Tick >= modern.ChildTrustCooldownTicks || state.Graph == nil {
		return 0
	}
	for _, edge := range state.Graph.Outgoing(actorID, kernel.RelChild) {
		chEnt := state.Entities.Get(edge.To)
		if chEnt == nil {
			continue
		}
		chPC, ok, _ := kernel.GetComponent[modern.PersonComponent](chEnt, comps, modern.CompPerson)
		if !ok {
			continue
		}
		for _, tf := range chPC.TrustFunds {
			if tf.Kind == modern.TrustKindChildTrust && tf.GrantorID == actorID && tf.CreatedTick == 0 {
				return int(modern.ChildTrustCooldownTicks - state.Clock.Tick)
			}
		}
	}
	return 0
}

func normalizeChildTrustStipulation(stip string) (string, bool) {
	switch stip {
	case "", modern.TrustStipNone:
		return modern.TrustStipNone, true
	case modern.TrustStipBachelorsDegree, modern.TrustStipCleanRecord:
		return stip, true
	default:
		return "", false
	}
}

func (h *createChildTrustHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CreateChildTrustPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.Amount <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: child trust principal must be positive", ErrInvalidCommand)
	}
	if p.UnlockAge != 18 && p.UnlockAge != 21 && p.UnlockAge != 25 {
		return ActionPlan{}, fmt.Errorf("%w: child trust unlock age must be 18, 21, or 25", ErrInvalidCommand)
	}
	stip, okStip := normalizeChildTrustStipulation(p.Stipulation)
	if !okStip {
		return ActionPlan{}, fmt.Errorf("%w: invalid trust stipulation %q", ErrInvalidCommand, p.Stipulation)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if err := checkPhilanthropyConveyanceGuard(state, pc, "child_trust"); err != nil {
		return ActionPlan{}, err
	}
	if left := childTrustCooldownRemaining(state, h.eng.Components, actor.ID, pc); left > 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCooldown, CooldownMonths: left,
			Detail: "child_trust_cooldown",
		}
	}
	if p.ChildID == 0 || len(state.Graph.FindBetween(actor.ID, p.ChildID, kernel.RelChild)) == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "Living child", PrereqTextRU: "Живой ребёнок",
			Detail: "child_trust_requires_living_child",
		}
	}
	childEnt := state.Entities.Get(p.ChildID)
	if childEnt == nil || !childEnt.Alive {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "child_trust_requires_living_child"}
	}
	childPC, okC, _ := kernel.GetComponent[modern.PersonComponent](childEnt, h.eng.Components, modern.CompPerson)
	if !okC || childPC.AgeYears >= p.UnlockAge {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "child_trust_age_reached"}
	}

	activeCount := 0
	var prevEscrow kernel.Amount
	for _, tf := range childPC.TrustFunds {
		if tf.Kind == modern.TrustKindChildTrust && (tf.Status == modern.TrustStatusLocked || tf.Status == modern.TrustStatusStipulationPending) {
			activeCount++
			if tf.EscrowEntityID != 0 {
				prevEscrow += modern.ConvertCurrencyFX(state, state.Ledger.Balance(tf.EscrowEntityID, tf.Currency), tf.Currency, cc.Currency)
			}
		}
	}
	if activeCount >= modern.ChildTrustMaxPerChild {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "child_trust_max_per_child"}
	}

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	if minAmt := max(scaledWage, 10_000); p.Amount < minAmt {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: minAmt, RequiredCcy: cc.Currency,
			Detail: "child_trust_min_principal",
		}
	}
	cash := state.Ledger.Balance(actor.ID, cc.Currency)
	if cash < p.Amount {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: p.Amount, RequiredCcy: cc.Currency,
			Detail: "insufficient funds for child trust",
		}
	}

	return ActionPlan{
		CommandType: CmdCreateChildTrust,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(cash, cc.Currency),
				After:  h.eng.FormatDisplayMoney(cash-p.Amount, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(p.Amount, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.child_trust", nil),
				Before: h.eng.FormatDisplayMoney(prevEscrow, cc.Currency),
				After:  h.eng.FormatDisplayMoney(prevEscrow+p.Amount, cc.Currency),
				Delta:  "+" + h.eng.FormatDisplayMoney(p.Amount, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: createChildTrustPlan{
			ActorID: actor.ID, ChildID: childEnt.ID, ChildName: childEnt.NameRef,
			Currency: cc.Currency, Amount: p.Amount, UnlockAge: p.UnlockAge, Stipulation: stip, PrevTrust: prevEscrow,
		},
	}, nil
}

func (h *createChildTrustHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(createChildTrustPlan)
	if !ok {
		return fmt.Errorf("%w: invalid create_child_trust plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	childEnt := ws.Entities.Get(p.ChildID)
	if actor == nil || !actor.Alive || childEnt == nil || !childEnt.Alive {
		return fmt.Errorf("%w: actor or child not alive", ErrInvalidCommand)
	}
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	childPC, okC, _ := kernel.GetComponent[modern.PersonComponent](childEnt, ctx.Components, modern.CompPerson)
	if !okP || !okC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}

	escrow := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPool, DefID: "modern:pool:trust", CreatedAt: ws.Clock.Tick, Alive: true,
	})
	if err := ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, escrow.ID, p.Currency, p.Amount, "trust:create_child_trust", false); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	childPC.TrustFunds = append(childPC.TrustFunds, modern.TrustFundAccount{
		ID:               fmt.Sprintf("ct_%d_%d_%d", actor.ID, childEnt.ID, ws.Clock.Tick),
		Kind:             modern.TrustKindChildTrust,
		EscrowEntityID:   escrow.ID,
		GrantorID:        actor.ID,
		Currency:         p.Currency,
		InitialPrincipal: p.Amount,
		UnlockAge:        p.UnlockAge,
		Stipulation:      p.Stipulation,
		Status:           modern.TrustStatusLocked,
		CreatedTick:      ws.Clock.Tick,
	})
	pc.LastChildTrustTick = ws.Clock.Tick

	if err := kernel.SetComponent(childEnt, ctx.Components, modern.CompPerson, childPC); err != nil {
		return err
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.child_trust_created", map[string]kernel.ParamValue{
		"Amount": kernel.MoneyValParam(p.Amount, p.Currency),
		"Child":  kernel.RefParam(p.ChildName),
		"Age":    kernel.IntParam(int64(p.UnlockAge)),
	}), nil)
	return nil
}

// --- 4. InvestAngel ---

// InvestAngelPayload deploys an illiquid angel startup check into a deterministic quarterly offer.
type InvestAngelPayload struct {
	OfferSlot int           `json:"offer_slot"`
	TicketUSD kernel.Amount `json:"ticket_usd,omitempty"`
}

type investAngelPlan struct {
	ActorID       kernel.EntityID
	Offer         modern.AngelDealOffer
	Currency      kernel.ResourceID
	CapPoolID     kernel.EntityID
	InvestedLocal kernel.Amount
	InvestedUSD   kernel.Amount
	MaturityTick  kernel.Tick
}

type investAngelHandler struct{ eng *Engine }

func (h *investAngelHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p InvestAngelPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "angel_age_18"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated || state.Clock.Tick < pc.BankruptUntilTick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "private_markets_restricted"}
	}
	_, hasAngel, _, _ := modern.ComputeInvestorEdge(state, actor.ID)
	nwUSD := modern.EstimateNetWorthUSD(state, h.eng.Components, actor.ID)
	if nwUSD < modern.ActiveRuleset(h.eng.Bundle).EffectiveAngelMinNetWorth() && !hasAngel {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "$250K+ NW or Investor",
			PrereqTextRU: "Капитал $250K+ / инвестор",
			Detail:       "angel_accredited_required",
		}
	}
	activeCount, _ := modern.SortedActiveAngelAndLPCounts(pc)
	if activeCount >= modern.MaxActiveAngelInvestments {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "angel_max_positions"}
	}
	offers := modern.GenerateDeterministicAngelOffers(state, h.eng.Components, actor.ID, state.Clock.Tick)
	if p.OfferSlot < 0 || p.OfferSlot >= len(offers) {
		return ActionPlan{}, fmt.Errorf("%w: invalid angel offer slot %d", ErrInvalidCommand, p.OfferSlot)
	}
	offer := offers[p.OfferSlot]
	ticketUSD := p.TicketUSD
	if ticketUSD <= 0 {
		ticketUSD = offer.MinTicketUSD
	}
	if ticketUSD < offer.MinTicketUSD {
		ticketUSD = offer.MinTicketUSD
	}
	if ticketUSD > offer.MaxTicketUSD {
		ticketUSD = offer.MaxTicketUSD
	}
	invLocal := modern.ConvertCurrencyFX(state, ticketUSD, kernel.ReserveCurrency, cc.Currency)
	if invLocal <= 0 {
		invLocal = 100_000
	}
	cash := state.Ledger.Balance(actor.ID, cc.Currency)
	if cash < invLocal {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: invLocal, RequiredCcy: cc.Currency,
			Detail: "insufficient cash for angel ticket",
		}
	}
	capPoolID := modern.FindCapitalMarketsPoolID(state)
	if capPoolID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: missing capital markets pool", ErrInvalidCommand)
	}

	return ActionPlan{
		CommandType: CmdInvestAngel,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(cash, cc.Currency),
				After:  h.eng.FormatDisplayMoney(cash-invLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(invLocal, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.angel_invest", nil),
				Before: fmt.Sprintf("%d", activeCount),
				After:  fmt.Sprintf("%d", activeCount+1),
				Delta:  "+" + h.eng.FormatDisplayMoney(invLocal, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 0.45, FinalOdds: clampFloat(0.45+offer.TechWaveBonus*0.35+offer.InvestorEdge*0.25, 0.35, 0.72)},
		InternalData: investAngelPlan{
			ActorID: actor.ID, Offer: offer, Currency: cc.Currency, CapPoolID: capPoolID,
			InvestedLocal: invLocal, InvestedUSD: ticketUSD,
			MaturityTick: state.Clock.Tick + kernel.Tick(offer.MaturityMonths),
		},
	}, nil
}

func (h *investAngelHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(investAngelPlan)
	if !ok {
		return fmt.Errorf("%w: invalid invest_angel plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not alive", ErrInvalidCommand)
	}
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okP {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, p.CapPoolID, p.Currency, p.InvestedLocal, "angel:invest", false); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	pc.AngelInvestments = append(pc.AngelInvestments, modern.AngelInvestment{
		ID:            fmt.Sprintf("angel_%d_%d_%d", actor.ID, ws.Clock.Tick, len(pc.AngelInvestments)+1),
		DealNameKey:   p.Offer.DealNameKey,
		DealNameEN:    p.Offer.DealNameEN,
		DealNameRU:    p.Offer.DealNameRU,
		SectorID:      p.Offer.SectorID,
		Currency:      p.Currency,
		InvestedLocal: p.InvestedLocal,
		InvestedUSD:   p.InvestedUSD,
		EntryTick:     ws.Clock.Tick,
		MaturityTick:  p.MaturityTick,
		TechWaveBonus: p.Offer.TechWaveBonus,
		InvestorEdge:  p.Offer.InvestorEdge,
		Status:        modern.PrivateWealthStatusActive,
	})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	dealRef := kernel.NewTextRef(p.Offer.DealNameKey, nil)
	if p.Offer.DealNameKey == "" {
		dealRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(p.Offer.DealNameEN),
			"ru": kernel.StrParam(p.Offer.DealNameRU),
		})
	}
	ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.angel_invested", map[string]kernel.ParamValue{
		"Amount": kernel.MoneyValParam(p.InvestedLocal, p.Currency),
		"Deal":   kernel.RefParam(dealRef),
	}), nil)
	return nil
}

// --- 5. CommitLPFund ---

// CommitLPFundPayload subscribes to an institutional VC/PE LP fund with 25% initial capital call & 6-8y horizon.
type CommitLPFundPayload struct {
	OfferSlot     int           `json:"offer_slot"`
	CommitmentUSD kernel.Amount `json:"commitment_usd,omitempty"`
}

type commitLPFundPlan struct {
	ActorID        kernel.EntityID
	Offer          modern.LPFundOffer
	Currency       kernel.ResourceID
	CapPoolID      kernel.EntityID
	CommittedLocal kernel.Amount
	InitialCall    kernel.Amount
	MaturityTick   kernel.Tick
}

type commitLPFundHandler struct{ eng *Engine }

func (h *commitLPFundHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CommitLPFundPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "lp_age_18"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated || state.Clock.Tick < pc.BankruptUntilTick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "private_markets_restricted"}
	}
	_, _, hasVC, _ := modern.ComputeInvestorEdge(state, actor.ID)
	nwUSD := modern.EstimateNetWorthUSD(state, h.eng.Components, actor.ID)
	if nwUSD < modern.ActiveRuleset(h.eng.Bundle).EffectiveLPMinNetWorth() && !hasVC {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "$1M+ NW or VC Contact",
			PrereqTextRU: "Капитал $1M+ / VC",
			Detail:       "lp_qualified_required",
		}
	}
	_, activeLP := modern.SortedActiveAngelAndLPCounts(pc)
	if activeLP >= modern.MaxActiveLPCommitments {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "lp_max_positions"}
	}
	offers := modern.GenerateDeterministicLPOffers(state, h.eng.Components, actor.ID, state.Clock.Tick)
	if p.OfferSlot < 0 || p.OfferSlot >= len(offers) {
		return ActionPlan{}, fmt.Errorf("%w: invalid LP fund slot %d", ErrInvalidCommand, p.OfferSlot)
	}
	offer := offers[p.OfferSlot]
	commitUSD := p.CommitmentUSD
	if commitUSD <= 0 {
		commitUSD = offer.MinCommitUSD
	}
	if commitUSD < offer.MinCommitUSD {
		commitUSD = offer.MinCommitUSD
	}
	if commitUSD > offer.MaxCommitUSD {
		commitUSD = offer.MaxCommitUSD
	}
	commitLocal := modern.ConvertCurrencyFX(state, commitUSD, kernel.ReserveCurrency, cc.Currency)
	if commitLocal < 100_000 {
		commitLocal = 100_000
	}
	initialCall, _ := kernel.MulDiv(commitLocal, modern.LPInitialCallBps, 10_000)
	if initialCall <= 0 {
		initialCall = commitLocal / 4
	}
	cash := state.Ledger.Balance(actor.ID, cc.Currency)
	if cash < initialCall {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: initialCall, RequiredCcy: cc.Currency,
			Detail: "insufficient cash for initial LP capital call",
		}
	}
	capPoolID := modern.FindCapitalMarketsPoolID(state)
	if capPoolID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: missing capital markets pool", ErrInvalidCommand)
	}

	return ActionPlan{
		CommandType: CmdCommitLPFund,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(cash, cc.Currency),
				After:  h.eng.FormatDisplayMoney(cash-initialCall, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(initialCall, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.lp_commit", nil),
				Before: h.eng.FormatDisplayMoney(0, cc.Currency),
				After:  h.eng.FormatDisplayMoney(initialCall, cc.Currency),
				Delta:  "+" + h.eng.FormatDisplayMoney(initialCall, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: commitLPFundPlan{
			ActorID: actor.ID, Offer: offer, Currency: cc.Currency, CapPoolID: capPoolID,
			CommittedLocal: commitLocal, InitialCall: initialCall,
			MaturityTick: state.Clock.Tick + kernel.Tick(offer.LockupMonths),
		},
	}, nil
}

func (h *commitLPFundHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(commitLPFundPlan)
	if !ok {
		return fmt.Errorf("%w: invalid commit_lp_fund plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not alive", ErrInvalidCommand)
	}
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okP {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, p.CapPoolID, p.Currency, p.InitialCall, "lp:capital_call", false); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	pc.LPFundCommitments = append(pc.LPFundCommitments, modern.LPFundCommitment{
		ID:              fmt.Sprintf("lp_%d_%d_%d", actor.ID, ws.Clock.Tick, len(pc.LPFundCommitments)+1),
		FundNameKey:     p.Offer.FundNameKey,
		FundNameEN:      p.Offer.FundNameEN,
		FundNameRU:      p.Offer.FundNameRU,
		Strategy:        p.Offer.Strategy,
		SectorID:        p.Offer.SectorID,
		Currency:        p.Currency,
		CommittedLocal:  p.CommittedLocal,
		CalledLocal:     p.InitialCall,
		CurrentNAVLocal: p.InitialCall,
		EntryTick:       ws.Clock.Tick,
		MaturityTick:    p.MaturityTick,
		NextCallTick:    ws.Clock.Tick + 12,
		RemainingCalls:  3,
		TechWaveBonus:   p.Offer.TechWaveBonus,
		InvestorEdge:    p.Offer.InvestorEdge,
		Status:          modern.PrivateWealthStatusActive,
	})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	fundRef := kernel.NewTextRef(p.Offer.FundNameKey, nil)
	if p.Offer.FundNameKey == "" {
		fundRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(p.Offer.FundNameEN),
			"ru": kernel.StrParam(p.Offer.FundNameRU),
		})
	}
	ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.lp_committed", map[string]kernel.ParamValue{
		"Commitment": kernel.MoneyValParam(p.CommittedLocal, p.Currency),
		"Called":     kernel.MoneyValParam(p.InitialCall, p.Currency),
		"Fund":       kernel.RefParam(fundRef),
	}), nil)
	return nil
}

// --- 6. DrawSBLOC ---

// DrawSBLOCPayload draws revolving portfolio-backed credit up to 50% eligible LTV.
type DrawSBLOCPayload struct {
	Amount kernel.Amount `json:"amount"`
}

type drawSBLOCPlan struct {
	ActorID      kernel.EntityID
	LoanEntityID kernel.EntityID
	CountryID    kernel.EntityID
	Currency     kernel.ResourceID
	LenderID     kernel.EntityID
	Amount       kernel.Amount
	CreditLimit  kernel.Amount
	CollatLocal  kernel.Amount
	AnnualRate   float64
	BaseSpread   float64
	PrevBalance  kernel.Amount
	NewMinPay    kernel.Amount
}

type drawSBLOCHandler struct{ eng *Engine }

func (h *drawSBLOCHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p DrawSBLOCPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.Amount <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: draw amount must be positive", ErrInvalidCommand)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot draw credit while incarcerated"}
	}
	if state.Clock.Tick < pc.BankruptUntilTick {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Post-bankruptcy lock",
			PrereqTextRU: "Ограничение банкротства",
			Detail:       "credit line unavailable during bankruptcy",
		}
	}

	collatLocal, _, _ := modern.ComputeEligibleSBLOCCollateral(state, h.eng.Components, actor.ID, cc.Currency)
	minCollatLocal := modern.ConvertCurrencyFX(state, modern.SBLOCMinCollateralUSD, kernel.ReserveCurrency, cc.Currency)
	if collatLocal < minCollatLocal {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusPrereq,
			RequiredMinor: minCollatLocal,
			RequiredCcy:   cc.Currency,
			PrereqTextEN:  fmt.Sprintf("%s unlocked securities", h.eng.FormatDisplayMoney(minCollatLocal, cc.Currency)),
			PrereqTextRU:  fmt.Sprintf("Активы %s без локапа", h.eng.FormatDisplayMoney(minCollatLocal, cc.Currency)),
			Detail:        "sbloc_min_collateral_unmet",
		}
	}
	limit := modern.ComputeSBLOCMaxLimit(collatLocal)
	var existingID kernel.EntityID
	var currentDrawn kernel.Amount
	var totalAllCcyDrawnUSD kernel.Amount
	for _, lid := range modern.SortedLoanIDsForActor(state, actor.ID) {
		if lEnt := state.Entities.Get(lid); lEnt != nil && lEnt.Alive {
			if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan); okL && lc.LoanKind == modern.LoanKindSBLOC {
				if lc.RemainingPrincipal > 0 {
					totalAllCcyDrawnUSD += modern.ConvertCurrencyFX(state, lc.RemainingPrincipal, lc.Currency, kernel.ReserveCurrency)
				}
				if lc.Currency == cc.Currency && existingID == 0 {
					existingID = lid
					currentDrawn = lc.RemainingPrincipal
				}
			}
		}
	}
	totalAllCcyDrawnLocal := modern.ConvertCurrencyFX(state, totalAllCcyDrawnUSD, kernel.ReserveCurrency, cc.Currency)
	if totalAllCcyDrawnLocal+p.Amount > limit {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "Max 50% LTV", PrereqTextRU: "Лимит залога 50%",
			Detail: "sbloc_ltv_50_exceeded",
		}
	}

	spreadAdd, _, _ := macroCreditHooks(state, h.eng.Components, pc.ResidenceCountryID)
	policyRate := 0.04
	if ct := state.Entities.Get(pc.ResidenceCountryID); ct != nil {
		policyRate = ct.BaseStats["modern:stat:policy_rate"]
	}
	apr, spread := modern.ComputeSBLOCAnnualRate(policyRate, spreadAdd)
	nextBal := currentDrawn + p.Amount
	minPay := modern.ComputeSBLOCMonthlyPayment(nextBal, apr)
	prevLTV := modern.ComputeSBLOCLTV(currentDrawn, collatLocal) * 100.0
	nextLTV := modern.ComputeSBLOCLTV(nextBal, collatLocal) * 100.0
	lenderID := modern.FindCapitalMarketsPoolID(state)
	if lenderID == 0 {
		lenderID = cc.HouseholdPoolID
	}

	return ActionPlan{
		CommandType: CmdDrawSBLOC,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.sbloc_balance", nil),
				Before: h.eng.FormatDisplayMoney(currentDrawn, cc.Currency),
				After:  h.eng.FormatDisplayMoney(nextBal, cc.Currency),
				Delta:  "+" + h.eng.FormatDisplayMoney(p.Amount, cc.Currency),
			},
			{
				Label:    kernel.NewTextRef("modern.delta.sbloc_ltv", nil),
				Before:   fmt.Sprintf("%.1f%%", prevLTV),
				After:    fmt.Sprintf("%.1f%%", nextLTV),
				Delta:    fmt.Sprintf("%.2f%% APR", apr*100),
				DeltaRef: textRefPtr("modern.preview.apr_pct", map[string]kernel.ParamValue{"Rate": kernel.StrParam(fmt.Sprintf("%.2f", apr*100))}),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: drawSBLOCPlan{
			ActorID: actor.ID, LoanEntityID: existingID, CountryID: pc.ResidenceCountryID,
			Currency: cc.Currency, LenderID: lenderID, Amount: p.Amount, CreditLimit: limit,
			CollatLocal: collatLocal, AnnualRate: apr, BaseSpread: spread, PrevBalance: currentDrawn, NewMinPay: minPay,
		},
	}, nil
}

func (h *drawSBLOCHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(drawSBLOCPlan)
	if !ok {
		return fmt.Errorf("%w: invalid draw_sbloc plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.LenderID != 0 && p.Amount > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.LenderID, p.ActorID, p.Currency, p.Amount, "sbloc:draw", true); err != nil {
			return err
		}
	}

	var loanEnt *kernel.Entity
	var lc modern.LoanComponent
	if p.LoanEntityID != 0 {
		loanEnt = ws.Entities.Get(p.LoanEntityID)
		if loanEnt != nil && loanEnt.Alive {
			lc, _, _ = kernel.GetComponent[modern.LoanComponent](loanEnt, ctx.Components, modern.CompLoan)
		}
	}
	if loanEnt == nil || !loanEnt.Alive {
		loanEnt = ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindLoan, DefID: "modern:loan:sbloc",
			NameRef: kernel.NewTextRef("modern.loan_kind.sbloc", nil), CreatedAt: ws.Clock.Tick, Alive: true,
		})
		ws.Graph.Add(kernel.Relation{From: p.ActorID, To: loanEnt.ID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})
		lc = modern.LoanComponent{
			LoanKind: modern.LoanKindSBLOC, RateType: modern.RateTypeVariable,
			CountryID: p.CountryID, Currency: p.Currency, LenderID: p.LenderID,
			InitialRate: p.AnnualRate,
		}
	}
	lc.RemainingPrincipal += p.Amount
	if lc.RemainingPrincipal > lc.OriginalPrincipal {
		lc.OriginalPrincipal = lc.RemainingPrincipal
	}
	lc.CreditLimit = p.CreditLimit
	lc.AnnualRate = p.AnnualRate
	lc.BaseSpread = p.BaseSpread
	lc.ResetCadenceTicks = 1
	lc.NextResetTick = ws.Clock.Tick + 1

	var contract *kernel.Contract
	if lc.ContractID != 0 {
		contract = ws.Contracts.Get(lc.ContractID)
	}
	if contract == nil {
		contract = ws.Contracts.Add(kernel.Contract{
			Kind: "sbloc", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt,
			Payer: p.ActorID, Payee: p.LenderID, Resource: p.Currency, Amount: p.NewMinPay,
			OnDefault: kernel.DefaultAccrueArrears, Source: kernel.NewTextRef("modern.loan_kind.sbloc", nil),
			CreatedAt: ws.Clock.Tick, Active: true,
		})
		lc.ContractID = contract.ID
	} else {
		contract.Amount = p.NewMinPay
		contract.Active = true
		ws.Contracts.RebuildIndexes()
	}
	if err := kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, lc); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.sbloc_drawn", map[string]kernel.ParamValue{
		"Amount": kernel.MoneyValParam(p.Amount, p.Currency),
	}), nil)
	return nil
}

// --- 7. RepaySBLOC ---

// RepaySBLOCPayload repays outstanding principal on an active Securities-Backed Credit Line.
type RepaySBLOCPayload struct {
	LoanID kernel.EntityID `json:"loan_id,omitempty"`
	Amount kernel.Amount   `json:"amount"`
}

type repaySBLOCPlan struct {
	ActorID    kernel.EntityID
	LoanID     kernel.EntityID
	ContractID kernel.ContractID
	LenderID   kernel.EntityID
	Currency   kernel.ResourceID
	ResCcy     kernel.ResourceID
	DepthUSD   kernel.Amount
	PayAmount  kernel.Amount
}

type repaySBLOCHandler struct{ eng *Engine }

func (h *repaySBLOCHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RepaySBLOCPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.Amount <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: repayment amount must be positive", ErrInvalidCommand)
	}
	actor, _, city, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var targetEnt *kernel.Entity
	var lc modern.LoanComponent
	for _, lid := range modern.SortedLoanIDsForActor(state, actor.ID) {
		if p.LoanID != 0 && lid != p.LoanID {
			continue
		}
		if lEnt := state.Entities.Get(lid); lEnt != nil && lEnt.Alive {
			if c, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan); okL && c.LoanKind == modern.LoanKindSBLOC && c.RemainingPrincipal > 0 {
				targetEnt = lEnt
				lc = c
				break
			}
		}
	}
	if targetEnt == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "no active sbloc balance to repay"}
	}
	pay := min(p.Amount, lc.RemainingPrincipal)
	if !canAffordWithAutoFX(state, actor.ID, lc.Currency, resCC.Currency, pay) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: pay, RequiredCcy: lc.Currency,
			Detail: "insufficient funds to repay sbloc",
		}
	}
	depth := city.MonthlyDepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	lender := lc.LenderID
	if lender == 0 {
		lender = modern.FindCapitalMarketsPoolID(state)
		if lender == 0 {
			lender = resCC.HouseholdPoolID
		}
	}
	return ActionPlan{
		CommandType: CmdRepaySBLOC,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.sbloc_balance", nil),
			Before: h.eng.FormatDisplayMoney(lc.RemainingPrincipal, lc.Currency),
			After:  h.eng.FormatDisplayMoney(lc.RemainingPrincipal-pay, lc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(pay, lc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: repaySBLOCPlan{
			ActorID: actor.ID, LoanID: targetEnt.ID, ContractID: lc.ContractID, LenderID: lender,
			Currency: lc.Currency, ResCcy: resCC.Currency, DepthUSD: depth, PayAmount: pay,
		},
	}, nil
}

func (h *repaySBLOCHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(repaySBLOCPlan)
	if !ok {
		return fmt.Errorf("%w: invalid repay_sbloc plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.LenderID, p.Currency, p.ResCcy, p.PayAmount, p.DepthUSD, "sbloc:repay"); err != nil {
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
		c.Amount = modern.ComputeSBLOCMonthlyPayment(lc.RemainingPrincipal, lc.AnnualRate)
		c.Active = true
		ws.Contracts.RebuildIndexes()
	}
	if err := kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, lc); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.sbloc_repaid", map[string]kernel.ParamValue{
		"Amount": kernel.MoneyValParam(p.PayAmount, p.Currency),
	}), nil)
	return nil
}

// reconcileV0205WealthOnLoad normalizes CharityShareBps and syncs SBLOC collateral limits on legacy saves.
func (e *Engine) reconcileV0205WealthOnLoad() {
	if e == nil || e.State == nil || e.Components == nil {
		return
	}
	ws := e.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil {
			continue
		}
		if soc, okS, _ := kernel.GetComponent[modern.SocialProfileComponent](pEnt, e.Components, modern.CompSocial); okS {
			if modern.NormalizeWillPreset(soc.Will.Preset) == modern.WillPresetCharityLegacy && soc.Will.CharityShareBps <= 0 {
				soc.Will.CharityShareBps = 5_000
				_ = kernel.SetComponent(pEnt, e.Components, modern.CompSocial, soc)
			}
		}
	}
	for _, lid := range ws.Entities.ByKind(kernel.KindLoan) {
		lEnt := ws.Entities.Get(lid)
		if lEnt == nil || !lEnt.Alive {
			continue
		}
		if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, e.Components, modern.CompLoan); okL && lc.LoanKind == modern.LoanKindSBLOC {
			var borrowerID kernel.EntityID
			for _, edge := range ws.Graph.Incoming(lid, kernel.RelOwes) {
				if pEnt := ws.Entities.Get(edge.From); pEnt != nil && pEnt.Alive {
					borrowerID = edge.From
					break
				}
			}
			if borrowerID != 0 {
				collat, _, _ := modern.ComputeEligibleSBLOCCollateral(ws, e.Components, borrowerID, lc.Currency)
				lc.CreditLimit = modern.ComputeSBLOCMaxLimit(collat)
				_ = kernel.SetComponent(lEnt, e.Components, modern.CompLoan, lc)
			}
		}
	}
}
