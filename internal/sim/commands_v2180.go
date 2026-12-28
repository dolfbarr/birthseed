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

// Canonical v2.18.0 Wave I two-phase command names.
const (
	CmdOpenMobileWallet      = "open_mobile_wallet"
	CmdOpenBankAccount       = "open_bank_account"
	CmdDepositSavings        = "deposit_savings"
	CmdWithdrawSavings       = "withdraw_savings"
	CmdSwapRetailFX          = "swap_retail_fx"
	CmdBorrowMoneylender     = "borrow_moneylender"
	CmdDirectFoundationGrant = "direct_foundation_grant"
	CmdStartSelfBuild        = "start_self_build"
	CmdAdvanceSelfBuildStage = "advance_self_build_stage"
	CmdEnterShelter          = "enter_shelter"
	CmdSetCommuteMode        = "set_commute_mode"
	CmdCoOwnProperty         = "co_own_property"
)

func (e *Engine) registerV2180Commands() {
	e.registerCommandBindings([]commandBinding{
		{CmdOpenMobileWallet, &openMobileWalletHandler{eng: e}},
		{CmdOpenBankAccount, &openBankAccountHandler{eng: e}},
		{CmdDepositSavings, &depositSavingsHandler{eng: e}},
		{CmdWithdrawSavings, &withdrawSavingsHandler{eng: e}},
		{CmdSwapRetailFX, &swapRetailFXHandler{eng: e}},
		{CmdBorrowMoneylender, &borrowMoneylenderHandler{eng: e}},
		{CmdDirectFoundationGrant, &directFoundationGrantHandler{eng: e}},
		{CmdStartSelfBuild, &startSelfBuildHandler{eng: e}},
		{CmdAdvanceSelfBuildStage, &advanceSelfBuildStageHandler{eng: e}},
		{CmdEnterShelter, &enterShelterHandler{eng: e}},
		{CmdSetCommuteMode, &setCommuteModeHandler{eng: e}},
		{CmdCoOwnProperty, &coOwnPropertyHandler{eng: e}},
	})
}

// =============================================================================
// 1. open_mobile_wallet (H1: unbanked -> mobile_money)
// =============================================================================

type OpenMobileWalletPayload struct{}

type openMobileWalletPlan struct {
	ActorID  kernel.EntityID
	RailTag  string
	FeeLocal kernel.Amount
	Currency kernel.ResourceID
	HHPoolID kernel.EntityID
	DepthUSD kernel.Amount
}

type openMobileWalletHandler struct{ eng *Engine }

func (h *openMobileWalletHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if len(payload) > 0 {
		var p OpenMobileWalletPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	if pc.AgeYears < 16 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 16, Detail: "age 16+ required to open mobile wallet"}
	}
	tier := modern.EffectiveBankingTier(pc)
	if tier != modern.BankingTierUnbanked {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "already has mobile wallet or formal bank access"}
	}
	rail := cc.PaymentRailTag
	if rail == "" {
		rail = modern.CountryFinancialInclusionProfile(cc.ISO3, cc.Region, cc.AccountOwnershipRate).PaymentRailTag
	}
	return ActionPlan{
		CommandType: CmdOpenMobileWallet,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.banking_tier", nil),
			Before: modern.BankingTierUnbanked,
			After:  modern.BankingTierMobileMoney,
			Delta:  "mobile_money",
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: openMobileWalletPlan{
			ActorID:  actor.ID,
			RailTag:  rail,
			FeeLocal: 0,
			Currency: cc.Currency,
			HHPoolID: cc.HouseholdPoolID,
			DepthUSD: city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *openMobileWalletHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(openMobileWalletPlan)
	if !ok {
		return fmt.Errorf("%w: invalid open_mobile_wallet plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not found", ErrInvalidCommand)
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okPC {
		return fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	pc.BankingTier = modern.BankingTierMobileMoney
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.mobile_wallet_opened", map[string]kernel.ParamValue{
		"Rail": kernel.StrParam(strings.ToUpper(p.RailTag)),
	}), nil)
	return nil
}

// =============================================================================
// 2. open_bank_account (H1: requires BirthRegistered == true -> formal_bank)
// =============================================================================

type OpenBankAccountPayload struct{}

type openBankAccountPlan struct {
	ActorID  kernel.EntityID
	PrevTier string
}

type openBankAccountHandler struct{ eng *Engine }

func (h *openBankAccountHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if len(payload) > 0 {
		var p OpenBankAccountPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "age 18+ required for formal bank account"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot open bank account while incarcerated"}
	}
	tier := modern.EffectiveBankingTier(pc)
	if tier == modern.BankingTierFormalBank {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "already holds formal bank account"}
	}
	if !pc.IsBirthRegistered() {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.birth_registration_required_for_bank",
			Status: wire.ActionStatusPrereq,
			Detail: "formal birth registration / legal ID required to open bank account",
		}
	}
	return ActionPlan{
		CommandType: CmdOpenBankAccount,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.banking_tier", nil),
			Before: tier,
			After:  modern.BankingTierFormalBank,
			Delta:  "formal_bank",
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: openBankAccountPlan{
			ActorID:  actor.ID,
			PrevTier: tier,
		},
	}, nil
}

func (h *openBankAccountHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(openBankAccountPlan)
	if !ok {
		return fmt.Errorf("%w: invalid open_bank_account plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not found", ErrInvalidCommand)
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okPC {
		return fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	pc.BankingTier = modern.BankingTierFormalBank
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.bank_account_opened", nil), nil)
	return nil
}

// =============================================================================
// 3. deposit_savings / withdraw_savings (H2: Liquid HYSA & Mobile Micro-Savings)
// =============================================================================

type DepositSavingsPayload struct {
	AmountLocal kernel.Amount `json:"amount_local"`
}

type depositSavingsPlan struct {
	ActorID       kernel.EntityID
	CountryID     kernel.EntityID
	TreasuryID    kernel.EntityID
	Currency      kernel.ResourceID
	AmountLocal   kernel.Amount
	DepthUSD      kernel.Amount
	IsMobileMicro bool
	AnnualRate    float64
	Spread        float64
	ExistingID    kernel.EntityID
	PrevBalance   kernel.Amount
}

type depositSavingsHandler struct{ eng *Engine }

func (h *depositSavingsHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p DepositSavingsPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.AmountLocal <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: deposit amount must be > 0", ErrInvalidCommand)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	if pc.AgeYears < 16 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 16, Detail: "age 16+ required for savings account"}
	}
	tier := modern.EffectiveBankingTier(pc)
	if tier == modern.BankingTierUnbanked {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.unbanked_blocked",
			Status: wire.ActionStatusPrereq,
			Detail: "unbanked characters must open a mobile wallet or bank account before depositing savings",
		}
	}
	isMicro := tier == modern.BankingTierMobileMoney
	var existingID kernel.EntityID
	var prevBal kernel.Amount
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		it := state.Entities.Get(edge.To)
		if it == nil || !it.Alive || it.Kind != kernel.KindItem {
			continue
		}
		if sav, okS, _ := kernel.BorrowComponent[modern.SavingsAccountComponent](it, h.eng.Components, modern.CompSavings); okS && sav.CountryID == pc.ResidenceCountryID && sav.Currency == cc.Currency {
			existingID = it.ID
			prevBal = sav.Balance
			break
		}
	}
	if isMicro {
		afterUSD := modern.ConvertCurrencyFX(state, prevBal+p.AmountLocal, cc.Currency, kernel.ReserveCurrency)
		if afterUSD > modern.MobileMicroSavingsCapUSD {
			return ActionPlan{}, &ActionBlockedError{
				Code:   "modern.err.mobile_micro_savings_cap",
				Status: wire.ActionStatusBlocked,
				Detail: "mobile-money micro-savings capped at $2,500 USD equivalent; open a formal bank account for unlimited HYSA",
			}
		}
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, p.AmountLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: p.AmountLocal, RequiredCcy: cc.Currency,
			Detail: "insufficient cash for savings deposit",
		}
	}
	cEnt := state.Entities.Get(pc.ResidenceCountryID)
	policyRate := 0.03
	if cEnt != nil {
		policyRate = cEnt.BaseStats["modern:stat:policy_rate"]
	}
	annualRate := modern.ComputeHYSAAccrualRate(policyRate, isMicro, cc.AccountOwnershipRate)
	spread := modern.ComputeHYSASpread(isMicro, cc.AccountOwnershipRate)
	return ActionPlan{
		CommandType: CmdDepositSavings,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.hysa_balance", nil),
			Before: h.eng.FormatDisplayMoney(prevBal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(prevBal+p.AmountLocal, cc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(p.AmountLocal, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: depositSavingsPlan{
			ActorID:       actor.ID,
			CountryID:     pc.ResidenceCountryID,
			TreasuryID:    cc.TreasuryID,
			Currency:      cc.Currency,
			AmountLocal:   p.AmountLocal,
			DepthUSD:      city.MonthlyDepthUSD,
			IsMobileMicro: isMicro,
			AnnualRate:    annualRate,
			Spread:        spread,
			ExistingID:    existingID,
			PrevBalance:   prevBal,
		},
	}, nil
}

func (h *depositSavingsHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(depositSavingsPlan)
	if !ok {
		return fmt.Errorf("%w: invalid deposit_savings plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.AmountLocal, depth, "savings:deposit"); err != nil {
		return err
	}
	if p.ExistingID != 0 {
		if ent := ws.Entities.Get(p.ExistingID); ent != nil && ent.Alive {
			if sav, okS, _ := kernel.GetComponent[modern.SavingsAccountComponent](ent, ctx.Components, modern.CompSavings); okS {
				sav.Balance += p.AmountLocal
				sav.AnnualRate = p.AnnualRate
				sav.Spread = p.Spread
				sav.IsMobileMicro = p.IsMobileMicro
				if err := kernel.SetComponent(ent, ctx.Components, modern.CompSavings, sav); err != nil {
					return err
				}
				ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.savings_deposited", map[string]kernel.ParamValue{
					"Amount": kernel.MoneyValParam(p.AmountLocal, p.Currency),
				}), nil)
				return nil
			}
		}
	}
	defID := "modern:savings:hysa"
	nameKey := "modern.savings.hysa_name"
	if p.IsMobileMicro {
		defID = "modern:savings:mobile_micro"
		nameKey = "modern.savings.mobile_micro_name"
	}
	savEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindItem,
		DefID:     defID,
		NameRef:   kernel.NewTextRef(nameKey, map[string]kernel.ParamValue{"Country": kernel.EntityParam(p.CountryID)}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	if err := kernel.SetComponent(savEnt, ctx.Components, modern.CompSavings, modern.SavingsAccountComponent{
		CountryID:     p.CountryID,
		Currency:      p.Currency,
		Balance:       p.AmountLocal,
		AnnualRate:    p.AnnualRate,
		Spread:        p.Spread,
		IsMobileMicro: p.IsMobileMicro,
		OpenedTick:    ws.Clock.Tick,
	}); err != nil {
		return err
	}
	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: savEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.savings_deposited", map[string]kernel.ParamValue{
		"Amount": kernel.MoneyValParam(p.AmountLocal, p.Currency),
	}), nil)
	return nil
}

type WithdrawSavingsPayload struct {
	SavingsEntityID kernel.EntityID `json:"savings_entity_id,omitempty"`
	AmountLocal     kernel.Amount   `json:"amount_local"`
}

type withdrawSavingsPlan struct {
	ActorID         kernel.EntityID
	SavingsEntityID kernel.EntityID
	TreasuryID      kernel.EntityID
	Currency        kernel.ResourceID
	AmountLocal     kernel.Amount
	PrevBalance     kernel.Amount
}

type withdrawSavingsHandler struct{ eng *Engine }

func (h *withdrawSavingsHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p WithdrawSavingsPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var targetID kernel.EntityID
	var targetSav modern.SavingsAccountComponent
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if p.SavingsEntityID != 0 && edge.To != p.SavingsEntityID {
			continue
		}
		it := state.Entities.Get(edge.To)
		if it == nil || !it.Alive || it.Kind != kernel.KindItem {
			continue
		}
		if sav, okS, _ := kernel.GetComponent[modern.SavingsAccountComponent](it, h.eng.Components, modern.CompSavings); okS && sav.Balance > 0 {
			targetID = it.ID
			targetSav = sav
			break
		}
	}
	if targetID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.active_savings", Detail: "no active savings account found"}
	}
	if targetSav.FrozenByCountryID != 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "savings account frozen under sanctions"}
	}
	amt := p.AmountLocal
	if amt <= 0 || amt > targetSav.Balance {
		amt = targetSav.Balance
	}
	var treasuryID kernel.EntityID
	if cEnt := state.Entities.Get(targetSav.CountryID); cEnt != nil {
		if cc, okCC, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry); okCC {
			treasuryID = cc.TreasuryID
		}
	}
	if treasuryID == 0 {
		treasuryID = modern.FindCapitalMarketsPoolID(state)
	}
	return ActionPlan{
		CommandType: CmdWithdrawSavings,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.hysa_balance", nil),
			Before: h.eng.FormatDisplayMoney(targetSav.Balance, targetSav.Currency),
			After:  h.eng.FormatDisplayMoney(targetSav.Balance-amt, targetSav.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(amt, targetSav.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: withdrawSavingsPlan{
			ActorID:         actor.ID,
			SavingsEntityID: targetID,
			TreasuryID:      treasuryID,
			Currency:        targetSav.Currency,
			AmountLocal:     amt,
			PrevBalance:     targetSav.Balance,
		},
	}, nil
}

func (h *withdrawSavingsHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(withdrawSavingsPlan)
	if !ok {
		return fmt.Errorf("%w: invalid withdraw_savings plan", ErrInvalidCommand)
	}
	ws := ctx.State
	ent := ws.Entities.Get(p.SavingsEntityID)
	if ent == nil || !ent.Alive {
		return fmt.Errorf("%w: savings account missing", ErrInvalidCommand)
	}
	sav, okS, _ := kernel.GetComponent[modern.SavingsAccountComponent](ent, ctx.Components, modern.CompSavings)
	if !okS || sav.Balance < p.AmountLocal {
		return fmt.Errorf("%w: insufficient savings balance", ErrInvalidCommand)
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, p.TreasuryID, p.ActorID, p.Currency, p.AmountLocal, "savings:withdraw", true); err != nil {
		return err
	}
	sav.Balance -= p.AmountLocal
	if err := kernel.SetComponent(ent, ctx.Components, modern.CompSavings, sav); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.savings_withdrawn", map[string]kernel.ParamValue{
		"Amount": kernel.MoneyValParam(p.AmountLocal, p.Currency),
	}), nil)
	return nil
}

// =============================================================================
// 4. swap_retail_fx (H2: USD/EUR Retail Dollarization at Bank Spreads)
// =============================================================================

type SwapRetailFXPayload struct {
	TargetCurrency string        `json:"target_currency"` // "usd" or "eur"
	Direction      string        `json:"direction"`       // "buy" or "sell"
	AmountLocal    kernel.Amount `json:"amount_local"`    // amount in local currency (buy) or target currency (sell)
}

type swapRetailFXPlan struct {
	ActorID    kernel.EntityID
	CapPoolID  kernel.EntityID
	LocalCcy   kernel.ResourceID
	TargetCcy  kernel.ResourceID
	Direction  string
	SpendCcy   kernel.ResourceID
	SpendAmt   kernel.Amount
	ReceiveCcy kernel.ResourceID
	ReceiveAmt kernel.Amount
	SpreadBps  int64
}

type swapRetailFXHandler struct{ eng *Engine }

func (h *swapRetailFXHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SwapRetailFXPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	targetCcy := kernel.ResourceID(strings.ToLower(strings.TrimSpace(p.TargetCurrency)))
	if !modern.IsSupportedRetailFXCurrency(targetCcy) {
		return ActionPlan{}, fmt.Errorf("%w: retail FX supports usd, eur, chf, gbp, jpy, sgd, or cny", ErrInvalidCommand)
	}
	dir := strings.ToLower(strings.TrimSpace(p.Direction))
	if dir != "buy" && dir != "sell" {
		return ActionPlan{}, fmt.Errorf("%w: direction must be buy or sell", ErrInvalidCommand)
	}
	if p.AmountLocal <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: amount must be > 0", ErrInvalidCommand)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "age 18+ required for retail FX"}
	}
	if targetCcy == cc.Currency {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqKey:    "modern.prereq.fx_different_currency",
			PrereqParams: map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))},
			Detail:       "target currency matches residence currency",
		}
	}
	if _, okDef := state.Ledger.Defs[targetCcy]; !okDef {
		return ActionPlan{}, fmt.Errorf("%w: currency %q not active in ledger", ErrInvalidCommand, targetCcy)
	}
	cEnt := state.Entities.Get(pc.ResidenceCountryID)
	infl := 0.03
	if cEnt != nil {
		infl = cEnt.BaseStats["modern:stat:inflation"]
	}
	_, mr, _ := modern.FindMacroRegime(state, h.eng.Components)
	if dir == "buy" && modern.IsRetailFXCapitalControlled(cc, mr, pc.ResidenceCountryID) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.capital_controls_active",
			Status: wire.ActionStatusBlocked,
			Detail: "capital controls or currency crisis restrict retail foreign-currency purchases",
		}
	}
	spreadBps := modern.ComputeRetailFXSpreadBps(infl, cc.AccountOwnershipRate)
	capPoolID := h.eng.CapPoolID
	if capPoolID == 0 {
		capPoolID = modern.FindCapitalMarketsPoolID(state)
	}
	if capPoolID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: capital markets pool unavailable", ErrInvalidCommand)
	}

	var spendCcy, recvCcy kernel.ResourceID
	var spendAmt, recvAmt kernel.Amount
	if dir == "buy" {
		spendCcy = cc.Currency
		spendAmt = p.AmountLocal
		if state.Ledger.Balance(actor.ID, spendCcy) < spendAmt {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: spendAmt, RequiredCcy: spendCcy, Detail: "insufficient local cash for retail FX buy"}
		}
		rawTarget := modern.ConvertCurrencyFX(state, spendAmt, spendCcy, targetCcy)
		recvAmt, _ = kernel.MulDiv(rawTarget, 10_000-spreadBps, 10_000)
		recvCcy = targetCcy
		if recvAmt <= 0 {
			return ActionPlan{}, fmt.Errorf("%w: retail FX conversion too small", ErrInvalidCommand)
		}
		curHold := state.Ledger.Balance(actor.ID, targetCcy)
		afterUSD := modern.ConvertCurrencyFX(state, curHold+recvAmt, targetCcy, kernel.ReserveCurrency)
		if afterUSD > modern.RetailFXMaxHoldUSD {
			return ActionPlan{}, &ActionBlockedError{
				Code:   "modern.err.retail_fx_cap",
				Status: wire.ActionStatusBlocked,
				Detail: "retail FX holding cap ($25,000 USD equivalent) exceeded",
			}
		}
	} else {
		spendCcy = targetCcy
		spendAmt = p.AmountLocal
		if state.Ledger.Balance(actor.ID, spendCcy) < spendAmt {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: spendAmt, RequiredCcy: spendCcy, Detail: "insufficient foreign currency cash to sell"}
		}
		rawLocal := modern.ConvertCurrencyFX(state, spendAmt, spendCcy, cc.Currency)
		recvAmt, _ = kernel.MulDiv(rawLocal, 10_000-spreadBps, 10_000)
		recvCcy = cc.Currency
		if recvAmt <= 0 {
			return ActionPlan{}, fmt.Errorf("%w: retail FX sale too small", ErrInvalidCommand)
		}
	}
	return ActionPlan{
		CommandType: CmdSwapRetailFX,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.retail_fx", nil),
			Before: h.eng.FormatDisplayMoney(state.Ledger.Balance(actor.ID, recvCcy), recvCcy),
			After:  h.eng.FormatDisplayMoney(state.Ledger.Balance(actor.ID, recvCcy)+recvAmt, recvCcy),
			Delta:  "+" + h.eng.FormatDisplayMoney(recvAmt, recvCcy),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: swapRetailFXPlan{
			ActorID:    actor.ID,
			CapPoolID:  capPoolID,
			LocalCcy:   cc.Currency,
			TargetCcy:  targetCcy,
			Direction:  dir,
			SpendCcy:   spendCcy,
			SpendAmt:   spendAmt,
			ReceiveCcy: recvCcy,
			ReceiveAmt: recvAmt,
			SpreadBps:  spreadBps,
		},
	}, nil
}

func (h *swapRetailFXHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(swapRetailFXPlan)
	if !ok {
		return fmt.Errorf("%w: invalid swap_retail_fx plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.CapPoolID, p.SpendCcy, p.SpendAmt, "fx:retail_out", false); err != nil {
		return err
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, p.CapPoolID, p.ActorID, p.ReceiveCcy, p.ReceiveAmt, "fx:retail_in", true); err != nil {
		return err
	}
	if actor := ws.Entities.Get(p.ActorID); actor != nil && actor.Alive {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC {
			if pc.RetailFXBalances == nil {
				pc.RetailFXBalances = make(map[kernel.ResourceID]kernel.Amount)
			}
			pc.RetailFXBalances[p.TargetCcy] = ws.Ledger.Balance(p.ActorID, p.TargetCcy)
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.retail_fx_swapped", map[string]kernel.ParamValue{
		"Spent":    kernel.MoneyValParam(p.SpendAmt, p.SpendCcy),
		"Received": kernel.MoneyValParam(p.ReceiveAmt, p.ReceiveCcy),
	}), nil)
	return nil
}

// =============================================================================
// 5. borrow_moneylender (H3: 24%-120% APR Informal Moneylender)
// =============================================================================

type BorrowMoneylenderPayload struct {
	AmountLocal kernel.Amount `json:"amount_local"`
	TermMonths  int           `json:"term_months,omitempty"` // 6..24, default 12
}

type borrowMoneylenderPlan struct {
	ActorID    kernel.EntityID
	CountryID  kernel.EntityID
	HHPoolID   kernel.EntityID
	Currency   kernel.ResourceID
	Principal  kernel.Amount
	AnnualRate float64
	TermMonths int
	MonthlyPay kernel.Amount
}

type borrowMoneylenderHandler struct{ eng *Engine }

func (h *borrowMoneylenderHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p BorrowMoneylenderPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.AmountLocal <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: loan amount must be > 0", ErrInvalidCommand)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "age 18+ required"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	if state.Clock.Tick < pc.BankruptUntilTick {
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusBlocked,
			PrereqKey: "modern.prereq.post_bankruptcy_lock",
			Detail:    "moneylender unavailable during bankruptcy",
		}
	}
	cs := actor.BaseStats["core:stat:credit_score"]
	if cs > 0 && cs < 350 {
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusPrereq,
			PrereqKey: "modern.prereq.credit_score_350",
			Detail:    "credit score too low for moneylender",
		}
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	maxPrin := modern.ComputeMoneylenderMaxPrincipal(scaledWage)
	var activeMoneylenderCount int
	var existingMoneylenderLocal kernel.Amount
	for _, lid := range modern.SortedLoanIDsForActor(state, actor.ID) {
		lEnt := state.Entities.Get(lid)
		if lEnt == nil || !lEnt.Alive {
			continue
		}
		lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan)
		if !okL || lc.LoanKind != modern.LoanKindMoneylender || lc.RemainingPrincipal <= 0 {
			continue
		}
		activeMoneylenderCount++
		existingMoneylenderLocal += modern.ConvertCurrencyFX(state, lc.RemainingPrincipal, lc.Currency, cc.Currency)
		if lc.ContractID != 0 && state.Contracts != nil {
			if mc := state.Contracts.Get(lc.ContractID); mc != nil && (mc.ArrearsAmount > 0 || mc.MissedStreak > 0) {
				return ActionPlan{}, &ActionBlockedError{
					Status:    wire.ActionStatusBlocked,
					PrereqKey: "modern.prereq.moneylender_arrears",
					Detail:    "cannot borrow while in moneylender arrears",
				}
			}
		}
	}
	if activeMoneylenderCount >= 1 {
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusBlocked,
			PrereqKey: "modern.prereq.moneylender_max_one",
			Detail:    "active moneylender loan limit reached",
		}
	}
	if p.AmountLocal+existingMoneylenderLocal > maxPrin {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "amount exceeds informal moneylender ceiling (3x monthly median wage)",
		}
	}
	term := p.TermMonths
	if term <= 0 {
		term = 12
	}
	if term < 6 {
		term = 6
	}
	if term > 24 {
		term = 24
	}
	cEnt := state.Entities.Get(pc.ResidenceCountryID)
	infl := 0.03
	if cEnt != nil {
		infl = cEnt.BaseStats["modern:stat:inflation"]
	}
	apr := modern.ComputeMoneylenderAPR(infl, cs, modern.EffectiveBankingTier(pc))
	monthlyPay := modern.AmortizedMonthlyPayment(p.AmountLocal, apr, term)
	qualInc := h.eng.qualifyingMonthlyIncomeLocal(state, actor, pc, cc)
	dtiBase := max(qualInc, scaledWage)
	ins := modern.ComputeInsolvencyMetrics(state, h.eng.Components, actor.ID, scaledWage, cc.Currency)
	if dtiBase > 0 && ins.MonthlyDebtServiceLocal+monthlyPay > (dtiBase*85)/100 {
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusPrereq,
			PrereqKey: "modern.prereq.dti_cap_85",
			Detail:    "debt-to-income ratio too high for moneylender",
		}
	}
	return ActionPlan{
		CommandType: CmdBorrowMoneylender,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.moneylender_loan", nil),
			Before: h.eng.FormatDisplayMoney(0, cc.Currency),
			After:  h.eng.FormatDisplayMoney(p.AmountLocal, cc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(p.AmountLocal, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: borrowMoneylenderPlan{
			ActorID:    actor.ID,
			CountryID:  pc.ResidenceCountryID,
			HHPoolID:   cc.HouseholdPoolID,
			Currency:   cc.Currency,
			Principal:  p.AmountLocal,
			AnnualRate: apr,
			TermMonths: term,
			MonthlyPay: monthlyPay,
		},
	}, nil
}

func (h *borrowMoneylenderHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(borrowMoneylenderPlan)
	if !ok {
		return fmt.Errorf("%w: invalid borrow_moneylender plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Currency, p.Principal, "loan:moneylender_disburse", true); err != nil {
		return err
	}
	contract := ws.Contracts.Add(kernel.Contract{
		Kind:      "moneylender",
		Direction: kernel.DirectionOutflow,
		Payer:     p.ActorID,
		Payee:     p.HHPoolID,
		Resource:  p.Currency,
		Amount:    p.MonthlyPay,
		Priority:  kernel.PriorityUnsecuredDebt,
		OnDefault: kernel.DefaultAccrueArrears,
		Source:    kernel.NewTextRef("modern.loan.moneylender_name", nil),
		Active:    true,
		CreatedAt: ws.Clock.Tick,
		ExpiresAt: ws.Clock.Tick + kernel.Tick(p.TermMonths),
	})
	loanEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindLoan,
		DefID:     "modern:loan:moneylender",
		NameRef:   kernel.NewTextRef("modern.loan.moneylender_name", nil),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	if err := kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind:           modern.LoanKindMoneylender,
		RateType:           modern.RateTypeFixed,
		CountryID:          p.CountryID,
		Currency:           p.Currency,
		LenderID:           p.HHPoolID,
		ContractID:         contract.ID,
		OriginalPrincipal:  p.Principal,
		RemainingPrincipal: p.Principal,
		AnnualRate:         p.AnnualRate,
		BaseSpread:         p.AnnualRate,
		InitialRate:        p.AnnualRate,
		TermMonths:         p.TermMonths,
		RemainingMonths:    p.TermMonths,
	}); err != nil {
		return err
	}
	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: loanEnt.ID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.moneylender_borrowed", map[string]kernel.ParamValue{
		"Amount": kernel.MoneyValParam(p.Principal, p.Currency),
		"APR":    kernel.IntParam(int64(math.Round(p.AnnualRate * 100))),
	}), nil)
	return nil
}

// =============================================================================
// 6. direct_foundation_grant (H3 / V2230 §3: Active Private Foundation Grantmaking)
// =============================================================================

type DirectFoundationGrantPayload struct {
	Kind        string        `json:"kind"` // scholarship | clinic | civic
	AmountLocal kernel.Amount `json:"amount_local"`
}

type directFoundationGrantPlan struct {
	ActorID        kernel.EntityID
	CityID         kernel.EntityID
	EscrowEntityID kernel.EntityID
	HHPoolID       kernel.EntityID
	Currency       kernel.ResourceID
	Kind           string
	Amount         kernel.Amount
	DepthUSD       kernel.Amount
}

type directFoundationGrantHandler struct{ eng *Engine }

func (h *directFoundationGrantHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p DirectFoundationGrantPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.Foundation == nil || pc.Foundation.EscrowEntityID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "requires an active Private Foundation"}
	}
	if pc.Foundation.LastDirectedGrantTick > 0 && state.Clock.Tick < pc.Foundation.LastDirectedGrantTick+3 {
		left := int(pc.Foundation.LastDirectedGrantTick + 3 - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: left,
			Detail:         "foundation_grant_cooldown",
		}
	}
	kind := modern.NormalizeFoundationGrantKind(p.Kind)
	corpus := state.Ledger.Balance(pc.Foundation.EscrowEntityID, pc.Foundation.Currency)
	amt := p.AmountLocal
	if amt <= 0 {
		amt, _ = kernel.MulDiv(corpus, 500, 10_000) // default 5% grant
	}
	minGrant := modern.ConvertCurrencyFX(state, 100_000, kernel.ReserveCurrency, pc.Foundation.Currency) // $1,000 USD min
	if minGrant < 100 {
		minGrant = 100
	}
	if amt < minGrant || amt > corpus/2 {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: minGrant,
			RequiredCcy:   pc.Foundation.Currency,
			Detail:        "directed grant must be >= $1,000 equivalent and <= 50% of foundation corpus",
		}
	}
	return ActionPlan{
		CommandType: CmdDirectFoundationGrant,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.foundation_grant", nil),
			Before: h.eng.FormatDisplayMoney(corpus, pc.Foundation.Currency),
			After:  h.eng.FormatDisplayMoney(corpus-amt, pc.Foundation.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(amt, pc.Foundation.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: directFoundationGrantPlan{
			ActorID:        actor.ID,
			CityID:         pc.ResidenceCityID,
			EscrowEntityID: pc.Foundation.EscrowEntityID,
			HHPoolID:       cc.HouseholdPoolID,
			Currency:       pc.Foundation.Currency,
			Kind:           kind,
			Amount:         amt,
			DepthUSD:       city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *directFoundationGrantHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(directFoundationGrantPlan)
	if !ok {
		return fmt.Errorf("%w: invalid direct_foundation_grant plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.Transfer(ws.Clock.Tick, p.EscrowEntityID, p.HHPoolID, p.Currency, p.Amount, "foundation:directed_grant", false); err != nil {
		return err
	}
	actor := ws.Entities.Get(p.ActorID)
	if actor != nil && actor.Alive {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC && pc.Foundation != nil {
			pc.Foundation.TotalGrantsPaid += p.Amount
			pc.Foundation.GrantsDirectedCount++
			pc.Foundation.LastDirectedGrantTick = ws.Clock.Tick
			pc.Foundation.ChairPersonID = p.ActorID
			pc.FoundationChairRole = true
			pc.Foundation.GrantHistory = append(pc.Foundation.GrantHistory, modern.FoundationGrantRecord{
				Tick:       ws.Clock.Tick,
				CityID:     p.CityID,
				Kind:       p.Kind,
				Amount:     p.Amount,
				Currency:   p.Currency,
				DirectorID: p.ActorID,
			})
			if len(pc.Foundation.GrantHistory) > 24 {
				pc.Foundation.GrantHistory = pc.Foundation.GrantHistory[len(pc.Foundation.GrantHistory)-24:]
			}
			// Pin a lasting MemoryAnchor for the endowed civic/scholarship/clinic grant.
			modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
				ID:       fmt.Sprintf("foundation_grant_%d", ws.Clock.Tick),
				Kind:     modern.AnchorKindCivic,
				Tick:     ws.Clock.Tick,
				AgeYears: pc.AgeYears,
				CityID:   p.CityID,
				Tag:      "foundation_grant:" + p.Kind,
				Weight:   8,
			})
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			actor.BaseStats["core:stat:reputation"] = modern.ApplySoftCapGain(actor.BaseStats["core:stat:reputation"], 3.0, 1.0, 96.0)
		}
	}
	// Apply tangible city lift from the endowed grant.
	if cityEnt := ws.Entities.Get(p.CityID); cityEnt != nil && cityEnt.Alive {
		if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); okCi {
			switch p.Kind {
			case modern.FoundationGrantScholarship:
				ci.LocalEduBonus = kernel.Clamp(ci.LocalEduBonus+0.03, 0, 0.25)
			case modern.FoundationGrantClinic:
				ci.SubnationalLEDeltaYears = kernel.Clamp(ci.SubnationalLEDeltaYears+0.20, -10.0, 5.0)
			default: // civic
				ci.LocalPolicingBonusUntil = ws.Clock.Tick + 24
			}
			_ = kernel.SetComponent(cityEnt, ctx.Components, modern.CompCity, ci)
		}
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.foundation_grant_directed", map[string]kernel.ParamValue{
		"Amount": kernel.MoneyValParam(p.Amount, p.Currency),
		"City":   kernel.EntityParam(p.CityID),
	}), nil)
	return nil
}

// =============================================================================
// 7. start_self_build / advance_self_build_stage (H4: 4-Stage Mortgage-Free Self-Build)
// =============================================================================

type StartSelfBuildPayload struct{}

type startSelfBuildPlan struct {
	ActorID     kernel.EntityID
	CityID      kernel.EntityID
	HHPoolID    kernel.EntityID
	Currency    kernel.ResourceID
	TargetValue kernel.Amount
	Stage1Cost  kernel.Amount
	DepthUSD    kernel.Amount
}

type startSelfBuildHandler struct{ eng *Engine }

func (h *startSelfBuildHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if len(payload) > 0 {
		var p StartSelfBuildPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "age 18+ required to start self-build"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if pc.SelfBuild != nil && pc.SelfBuild.Stage < modern.SelfBuildStageCount {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "self-build project already in progress"}
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	targetVal := modern.ComputeSelfBuildTargetValue(scaledWage, city.SettlementTier, city.PropertyIndex)
	stage1Cost := modern.ComputeSelfBuildStageCost(targetVal, 1)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, stage1Cost) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: stage1Cost, RequiredCcy: cc.Currency,
			Detail: "insufficient cash for self-build Stage 1 (Land/Plot)",
		}
	}
	return ActionPlan{
		CommandType: CmdStartSelfBuild,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.self_build_stage", nil),
			Before: "0/4",
			After:  "1/4",
			Delta:  "-" + h.eng.FormatDisplayMoney(stage1Cost, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: startSelfBuildPlan{
			ActorID:     actor.ID,
			CityID:      pc.ResidenceCityID,
			HHPoolID:    cc.HouseholdPoolID,
			Currency:    cc.Currency,
			TargetValue: targetVal,
			Stage1Cost:  stage1Cost,
			DepthUSD:    city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *startSelfBuildHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(startSelfBuildPlan)
	if !ok {
		return fmt.Errorf("%w: invalid start_self_build plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.Stage1Cost, depth, "housing:self_build_stage1"); err != nil {
		return err
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okPC {
		return fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	pc.SelfBuild = &modern.SelfBuildProject{
		CityID:        p.CityID,
		Currency:      p.Currency,
		Stage:         1,
		TotalSpent:    p.Stage1Cost,
		TargetValue:   p.TargetValue,
		StartedTick:   ws.Clock.Tick,
		LastStageTick: ws.Clock.Tick,
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("housing", kernel.NewTextRef("modern.chron.self_build_started", map[string]kernel.ParamValue{
		"Amount": kernel.MoneyValParam(p.Stage1Cost, p.Currency),
		"City":   kernel.EntityParam(p.CityID),
	}), nil)
	return nil
}

type AdvanceSelfBuildStagePayload struct{}

type advanceSelfBuildPlan struct {
	ActorID   kernel.EntityID
	CityID    kernel.EntityID
	HHPoolID  kernel.EntityID
	Currency  kernel.ResourceID
	NextStage int
	StageCost kernel.Amount
	DepthUSD  kernel.Amount
	PropIdx   float64
	CPIIndex  float64
}

type advanceSelfBuildStageHandler struct{ eng *Engine }

func (h *advanceSelfBuildStageHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if len(payload) > 0 {
		var p AdvanceSelfBuildStagePayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.SelfBuild == nil || pc.SelfBuild.Stage >= modern.SelfBuildStageCount {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "no in-progress self-build project to advance"}
	}
	nextStage := pc.SelfBuild.Stage + 1
	cost := modern.ComputeSelfBuildStageCost(pc.SelfBuild.TargetValue, nextStage)
	if !canAffordWithAutoFX(state, actor.ID, pc.SelfBuild.Currency, cc.Currency, cost) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: cost, RequiredCcy: pc.SelfBuild.Currency,
			Detail: "insufficient cash for next self-build stage",
		}
	}
	return ActionPlan{
		CommandType: CmdAdvanceSelfBuildStage,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.self_build_stage", nil),
			Before: fmt.Sprintf("%d/4", pc.SelfBuild.Stage),
			After:  fmt.Sprintf("%d/4", nextStage),
			Delta:  "-" + h.eng.FormatDisplayMoney(cost, pc.SelfBuild.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: advanceSelfBuildPlan{
			ActorID:   actor.ID,
			CityID:    pc.SelfBuild.CityID,
			HHPoolID:  cc.HouseholdPoolID,
			Currency:  pc.SelfBuild.Currency,
			NextStage: nextStage,
			StageCost: cost,
			DepthUSD:  city.MonthlyDepthUSD,
			PropIdx:   city.PropertyIndex,
			CPIIndex:  cc.CPIIndex,
		},
	}, nil
}

func (h *advanceSelfBuildStageHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(advanceSelfBuildPlan)
	if !ok {
		return fmt.Errorf("%w: invalid advance_self_build_stage plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.StageCost, depth, fmt.Sprintf("housing:self_build_stage%d", p.NextStage)); err != nil {
		return err
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okPC || pc.SelfBuild == nil {
		return fmt.Errorf("%w: self-build project missing", ErrInvalidCommand)
	}
	pc.SelfBuild.Stage = p.NextStage
	pc.SelfBuild.TotalSpent += p.StageCost
	pc.SelfBuild.LastStageTick = ws.Clock.Tick
	spec := modern.SelfBuildStageInfo(p.NextStage)
	tier := modern.TierStudio
	if p.NextStage >= 4 {
		tier = modern.TierFamily
	} else if p.NextStage == 3 {
		tier = modern.Tier1BR
	}
	if spec.Livability {
		if pc.SelfBuild.PropertyID == 0 {
			propEnt := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindProperty,
				DefID:     "modern:property:self_build",
				NameRef:   kernel.NewTextRef("modern.property.self_build_name", map[string]kernel.ParamValue{"City": kernel.EntityParam(p.CityID)}),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			if err := kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, modern.PropertyComponent{
				CityID:                p.CityID,
				Currency:              p.Currency,
				PurchasePrice:         pc.SelfBuild.TotalSpent,
				CurrentValue:          pc.SelfBuild.TotalSpent,
				IsPrimary:             true,
				UseMode:               modern.PropUsePrimary,
				PropertyClass:         modern.PropClassResidential,
				PropertyTier:          tier,
				BaselinePropertyIndex: p.PropIdx,
				BaselineCPIIndex:      p.CPIIndex,
				Condition:             spec.Condition,
				AcquiredTick:          ws.Clock.Tick,
			}); err != nil {
				return err
			}
			ws.Graph.Add(kernel.Relation{From: p.ActorID, To: propEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
			pc.SelfBuild.PropertyID = propEnt.ID
			pc.HousingMode = modern.HousingOwnedPrimary
			pc.HousingTier = tier
			pc.ShelterStage = ""
		} else if propEnt := ws.Entities.Get(pc.SelfBuild.PropertyID); propEnt != nil && propEnt.Alive {
			if prop, okProp, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty); okProp {
				prop.PurchasePrice = pc.SelfBuild.TotalSpent
				prop.CurrentValue = pc.SelfBuild.TotalSpent
				if p.NextStage >= 4 {
					prop.CurrentValue = pc.SelfBuild.TargetValue
				}
				prop.PropertyTier = tier
				prop.Condition = spec.Condition
				_ = kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, prop)
				if pc.HousingMode == modern.HousingOwnedPrimary {
					pc.HousingTier = tier
				}
			}
		}
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("housing", kernel.NewTextRef("modern.chron.self_build_advanced", map[string]kernel.ParamValue{
		"Stage":  kernel.IntParam(int64(p.NextStage)),
		"Amount": kernel.MoneyValParam(p.StageCost, p.Currency),
	}), nil)
	return nil
}

// =============================================================================
// 8. enter_shelter (H4: Homelessness Shelter Tiers)
// =============================================================================

type EnterShelterPayload struct {
	TargetStage string `json:"target_stage"` // public_shelter | transitional_housing
}

type enterShelterPlan struct {
	ActorID     kernel.EntityID
	PrevStage   string
	TargetStage string
}

type enterShelterHandler struct{ eng *Engine }

func (h *enterShelterHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p EnterShelterPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.HousingMode != modern.HousingEmergency {
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusBlocked,
			PrereqKey: "modern.prereq.shelter_emergency_only",
			Detail:    "only available during housing emergency",
		}
	}
	cur := modern.NormalizeShelterStage(pc.ShelterStage)
	target := modern.NormalizeShelterStage(p.TargetStage)
	if target == cur {
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusBlocked,
			PrereqKey: "modern.prereq.shelter_different_tier",
			Detail:    "already in requested shelter tier",
		}
	}
	if target == modern.ShelterTransitional && cur == modern.ShelterRoughSleeping && pc.EmergencyHousingMonths < 2 {
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusPrereq,
			PrereqKey: "modern.prereq.shelter_transitional_intake",
			Detail:    "enter public shelter or complete caseworker intake before transitional housing",
		}
	}
	return ActionPlan{
		CommandType: CmdEnterShelter,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.shelter_stage", nil),
			Before: cur,
			After:  target,
			Delta:  target,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: enterShelterPlan{
			ActorID:     actor.ID,
			PrevStage:   cur,
			TargetStage: target,
		},
	}, nil
}

func (h *enterShelterHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(enterShelterPlan)
	if !ok {
		return fmt.Errorf("%w: invalid enter_shelter plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okPC {
		return fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	pc.ShelterStage = p.TargetStage
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("housing", kernel.NewTextRef("modern.chron.shelter_stage_changed", map[string]kernel.ParamValue{
		"Stage": kernel.RefParam(kernel.NewTextRef("modern.shelter."+p.TargetStage, nil)),
	}), nil)
	return nil
}

// =============================================================================
// 9. set_commute_mode (H4: walk/transit/car/remote + downtown/suburb)
// =============================================================================

type SetCommuteModePayload struct {
	Mode string `json:"mode"`           // walk | transit | car | remote
	Zone string `json:"zone,omitempty"` // downtown | suburb
}

type setCommuteModePlan struct {
	ActorID kernel.EntityID
	Mode    string
	Zone    string
}

type setCommuteModeHandler struct{ eng *Engine }

func (h *setCommuteModeHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetCommuteModePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	mode := modern.NormalizeCommuteMode(p.Mode)
	zone := pc.CommuteZone
	if strings.TrimSpace(p.Zone) != "" {
		zone = modern.NormalizeCommuteZone(p.Zone)
	}
	if zone == "" {
		zone = modern.ZoneDowntown
	}
	if mode == modern.CommuteRemote {
		if car, okCar, _ := kernel.BorrowComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); okCar && car.EmployerID != 0 && car.RemoteTier == modern.RemoteOnsite {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "current job is onsite and does not permit remote commuting"}
		}
	}
	return ActionPlan{
		CommandType: CmdSetCommuteMode,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.commute_mode", nil),
			Before: modern.NormalizeCommuteMode(pc.CommuteMode),
			After:  mode,
			Delta:  mode + "/" + zone,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setCommuteModePlan{
			ActorID: actor.ID,
			Mode:    mode,
			Zone:    zone,
		},
	}, nil
}

func (h *setCommuteModeHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setCommuteModePlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_commute_mode plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okPC {
		return fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	pc.CommuteMode = p.Mode
	pc.CommuteZone = p.Zone
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("housing", kernel.NewTextRef("modern.chron.commute_updated", map[string]kernel.ParamValue{
		"Mode": kernel.RefParam(kernel.NewTextRef("modern.commute."+p.Mode, nil)),
	}), nil)
	return nil
}

// =============================================================================
// 10. co_own_property (H4 / V2230 §3: Kin/Friend Co-Ownership via CoOwnerID/ShareBps)
// =============================================================================

type CoOwnPropertyPayload struct {
	PropertyID kernel.EntityID `json:"property_id"`
	CoOwnerID  kernel.EntityID `json:"co_owner_id"`
	ShareBps   int64           `json:"share_bps"` // 1000..5000 (10%-50%)
}

type coOwnPropertyPlan struct {
	ActorID     kernel.EntityID
	PropertyID  kernel.EntityID
	CoOwnerID   kernel.EntityID
	ShareBps    int64
	BuyInAmount kernel.Amount
	Currency    kernel.ResourceID
	HHPoolID    kernel.EntityID
}

type coOwnPropertyHandler struct{ eng *Engine }

func (h *coOwnPropertyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CoOwnPropertyPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.ShareBps < 1_000 || p.ShareBps > 5_000 {
		return ActionPlan{}, fmt.Errorf("%w: co-owner share must be between 1000 and 5000 bps (10%%-50%%)", ErrInvalidCommand)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	propEnt := state.Entities.Get(p.PropertyID)
	if propEnt == nil || !propEnt.Alive || propEnt.Kind != kernel.KindProperty {
		return ActionPlan{}, fmt.Errorf("%w: unknown property %d", ErrInvalidCommand, p.PropertyID)
	}
	owned := false
	for _, e := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if e.To == p.PropertyID {
			owned = true
			break
		}
	}
	if !owned {
		return ActionPlan{}, fmt.Errorf("%w: actor does not own property %d", ErrInvalidCommand, p.PropertyID)
	}
	prop, okProp, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, h.eng.Components, modern.CompProperty)
	if !okProp {
		return ActionPlan{}, fmt.Errorf("%w: property component missing", ErrInvalidCommand)
	}
	if prop.CoOwnerID != 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "property already has a co-owner"}
	}
	coEnt := state.Entities.Get(p.CoOwnerID)
	if coEnt == nil || !coEnt.Alive || coEnt.Kind != kernel.KindPerson || coEnt.ID == actor.ID {
		return ActionPlan{}, fmt.Errorf("%w: invalid co-owner %d", ErrInvalidCommand, p.CoOwnerID)
	}
	// Verify kin, friend, spouse, or roommate relationship with positive trust.
	eligibleRel := false
	for _, kind := range []string{kernel.RelFriend, kernel.RelSibling, kernel.RelParent, kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelRoommate, kernel.RelChild} {
		for _, edge := range state.Graph.Outgoing(actor.ID, kind) {
			if edge.OtherEnd(actor.ID) == p.CoOwnerID && edge.Strength >= 35 {
				eligibleRel = true
				break
			}
		}
		if eligibleRel {
			break
		}
	}
	if !eligibleRel {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "co-owner must be a trusted kin, friend, partner, or roommate (trust 35+)"}
	}
	equity := prop.CurrentValue
	seenLiens := make(map[kernel.EntityID]struct{})
	deductLien := func(lid kernel.EntityID) {
		if lid == 0 {
			return
		}
		if _, dup := seenLiens[lid]; dup {
			return
		}
		seenLiens[lid] = struct{}{}
		if lEnt := state.Entities.Get(lid); lEnt != nil && lEnt.Alive {
			if lc, okL, _ := kernel.BorrowComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan); okL && lc.RemainingPrincipal > 0 {
				lienInPropCcy := modern.ConvertCurrencyFX(state, lc.RemainingPrincipal, lc.Currency, prop.Currency)
				equity = max(0, equity-lienInPropCcy)
			}
		}
	}
	deductLien(prop.LoanEntityID)
	deductLien(prop.HELOCLoanID)
	for _, lid := range modern.SortedLoanIDsForActor(state, actor.ID) {
		if lEnt := state.Entities.Get(lid); lEnt != nil && lEnt.Alive {
			if lc, okL, _ := kernel.BorrowComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan); okL && lc.CollateralEntityID == p.PropertyID {
				deductLien(lid)
			}
		}
	}
	buyIn, _ := kernel.MulDiv(equity, p.ShareBps, 10_000)
	if buyIn > 0 && state.Ledger.Balance(p.CoOwnerID, prop.Currency) < buyIn {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: buyIn,
			RequiredCcy:   prop.Currency,
			PrereqKey:     "modern.prereq.co_owner_cash",
			Detail:        "co_owner_insufficient_funds",
		}
	}
	return ActionPlan{
		CommandType: CmdCoOwnProperty,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.property_co_owner", nil),
			Before: "0%",
			After:  fmt.Sprintf("%d%%", p.ShareBps/100),
			Delta:  "+" + h.eng.FormatDisplayMoney(buyIn, prop.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: coOwnPropertyPlan{
			ActorID:     actor.ID,
			PropertyID:  p.PropertyID,
			CoOwnerID:   p.CoOwnerID,
			ShareBps:    p.ShareBps,
			BuyInAmount: buyIn,
			Currency:    prop.Currency,
			HHPoolID:    cc.HouseholdPoolID,
		},
	}, nil
}

func (h *coOwnPropertyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(coOwnPropertyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid co_own_property plan", ErrInvalidCommand)
	}
	ws := ctx.State
	propEnt := ws.Entities.Get(p.PropertyID)
	prop, okProp, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty)
	if !okProp {
		return fmt.Errorf("%w: property missing", ErrInvalidCommand)
	}
	if p.BuyInAmount > 0 {
		// E-P0-10: Co-owner buy-in must come strictly from the co-owner's own funded ledger balance (no HHPool overdraft).
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.CoOwnerID, p.ActorID, p.Currency, p.BuyInAmount, "property:co_owner_buyin", false); err != nil {
			return err
		}
	}
	prop.CoOwnerID = p.CoOwnerID
	prop.CoOwnerShareBps = p.ShareBps
	if err := kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, prop); err != nil {
		return err
	}
	ctx.RecordChronicle("housing", kernel.NewTextRef("modern.chron.property_co_owned", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(p.CoOwnerID),
		"Share":  kernel.IntParam(p.ShareBps / 100),
	}), nil)
	return nil
}
