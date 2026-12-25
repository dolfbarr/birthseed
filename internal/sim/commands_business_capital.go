package sim

import (
	"encoding/json"
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// InjectBusinessCapitalPayload transfers personal cash into an owned business operating cash ledger (P0-2 / Stage 1).
type InjectBusinessCapitalPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
	Amount     kernel.Amount   `json:"amount"`
}

type injectBusinessCapitalPlan struct {
	ActorID    kernel.EntityID
	BusinessID kernel.EntityID
	Amount     kernel.Amount
	BizCcy     kernel.ResourceID
	ResCcy     kernel.ResourceID
	DepthUSD   kernel.Amount
}

type injectBusinessCapitalHandler struct{ eng *Engine }

func (h *injectBusinessCapitalHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p InjectBusinessCapitalPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Code:   ErrCodeIncarcerated,
			Detail: "cannot inject business capital while incarcerated",
		}
	}
	if p.Amount <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: amount must be positive", ErrInvalidCommand)
	}
	if len(state.Graph.FindBetween(actor.ID, p.BusinessID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "business not owned",
		}
	}
	bizEnt := state.Entities.Get(p.BusinessID)
	if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "business inactive",
		}
	}
	fc, ok, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing firm component", ErrInvalidCommand)
	}
	bizCcy := fc.Currency
	if bizCcy == "" {
		bizCcy = resCC.Currency
	}
	if !canAffordWithAutoFX(state, actor.ID, bizCcy, resCC.Currency, p.Amount) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: p.Amount,
			RequiredCcy:   bizCcy,
			Detail:        "insufficient personal cash for capital injection",
		}
	}
	actorBal := state.Ledger.Balance(actor.ID, bizCcy)
	bizBal := state.Ledger.Balance(bizEnt.ID, bizCcy)
	depth := city.MonthlyDepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	return ActionPlan{
		CommandType: CmdInjectBusinessCapital,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(bizCcy))}),
				Before: h.eng.FormatDisplayMoney(actorBal, bizCcy),
				After:  h.eng.FormatDisplayMoney(actorBal-p.Amount, bizCcy),
				Delta:  "-" + h.eng.FormatDisplayMoney(p.Amount, bizCcy),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.business", nil),
				Before: h.eng.FormatDisplayMoney(bizBal, bizCcy),
				After:  h.eng.FormatDisplayMoney(bizBal+p.Amount, bizCcy),
				Delta:  "+" + h.eng.FormatDisplayMoney(p.Amount, bizCcy),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: injectBusinessCapitalPlan{
			ActorID:    actor.ID,
			BusinessID: bizEnt.ID,
			Amount:     p.Amount,
			BizCcy:     bizCcy,
			ResCcy:     resCC.Currency,
			DepthUSD:   depth,
		},
	}, nil
}

func (h *injectBusinessCapitalHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(injectBusinessCapitalPlan)
	if !ok {
		return fmt.Errorf("%w: invalid inject_business_capital plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.BusinessID, p.BizCcy, p.ResCcy, p.Amount, p.DepthUSD, "business:capital_injection"); err != nil {
		return err
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.business_capital_injected", map[string]kernel.ParamValue{
		"Firm":   kernel.EntityParam(p.BusinessID),
		"Amount": {Kind: kernel.ParamMoney, Money: &kernel.MoneyParam{Amount: p.Amount, Resource: p.BizCcy}},
	}), nil)
	return nil
}
