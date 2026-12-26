package sim

import (
	"encoding/json"
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// Fixed-term certificate of deposit (CD) two-phase command identifiers.
const (
	CmdOpenCD   = "open_cd"
	CmdRedeemCD = "redeem_cd"
)

// OpenCDPayload opens a new 3m, 12m, or 36m fixed-term deposit in CountryID's banking system.
type OpenCDPayload struct {
	CountryID   kernel.EntityID `json:"country_id,omitempty"`
	Principal   kernel.Amount   `json:"principal"`
	TenorMonths int             `json:"tenor_months,omitempty"` // 3, 12, or 36 (default 12)
}

// RedeemCDPayload redeems an active fixed-term deposit before or at maturity.
type RedeemCDPayload struct {
	DepositID kernel.EntityID `json:"deposit_id"`
}

type openCDPlan struct {
	ActorID     kernel.EntityID
	CountryID   kernel.EntityID
	TreasuryID  kernel.EntityID
	Currency    kernel.ResourceID
	ResCcy      kernel.ResourceID
	Principal   kernel.Amount
	TenorMonths int
	AnnualRate  float64
	DepthUSD    kernel.Amount
}

type redeemCDPlan struct {
	ActorID    kernel.EntityID
	DepositID  kernel.EntityID
	PayerID    kernel.EntityID
	Currency   kernel.ResourceID
	NetPayout  kernel.Amount
	Penalty    kernel.Amount
	RelID      kernel.RelationID
	EarlyBreak bool
}

type openCDHandler struct{ eng *Engine }

func (h *openCDHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p OpenCDPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.Principal <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: fixed deposit principal must be > 0", ErrInvalidCommand)
	}
	tenor := p.TenorMonths
	if tenor == 0 {
		tenor = 12
	}
	switch tenor {
	case 3, 12, 36:
	default:
		return ActionPlan{}, fmt.Errorf("%w: invalid fixed deposit tenor %d (must be 3, 12, or 36)", ErrInvalidCommand, tenor)
	}
	actor, pc, city, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked, MinAge: 18,
			Detail: "age 18+ required to open fixed deposit",
		}
	}
	if !modern.CanAccessFormalBanking(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.formal_bank_required",
			Status: wire.ActionStatusPrereq,
			Detail: "formal bank account required to open fixed deposit CD",
		}
	}
	countryID := p.CountryID
	if countryID == 0 {
		countryID = pc.ResidenceCountryID
	}
	cEnt := state.Entities.Get(countryID)
	if cEnt == nil || cEnt.Kind != kernel.KindCountry {
		return ActionPlan{}, fmt.Errorf("%w: unknown country %d", ErrInvalidCommand, countryID)
	}
	cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry)
	if !ok || cc.TreasuryID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: country lacks banking treasury", ErrInvalidCommand)
	}
	if usdEquiv := modern.ConvertCurrencyFX(state, p.Principal, cc.Currency, kernel.ReserveCurrency); usdEquiv < 10_000 {
		minLocal := modern.ConvertCurrencyFX(state, 10_000, kernel.ReserveCurrency, cc.Currency)
		if minLocal < 100 {
			minLocal = 100
		}
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: minLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "cd_min_principal",
		}
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, resCC.Currency, p.Principal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: p.Principal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for fixed deposit",
		}
	}
	var carPtr *modern.CareerComponent
	if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); hasCar {
		carPtr = &car
	}
	agg := modern.AggregateActorItemEffects(state, h.eng.Components, h.eng.Bundle, actor.ID, &city, &cc, &pc, carPtr)
	policyRate := cEnt.BaseStats["modern:stat:policy_rate"]
	annualRate := modern.ComputeCDAnnualRate(policyRate, tenor, agg.WealthYieldBonusBps)

	return ActionPlan{
		CommandType: CmdOpenCD,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cd", nil),
			Before: h.eng.FormatDisplayMoney(0, cc.Currency),
			After:  h.eng.FormatDisplayMoney(p.Principal, cc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(p.Principal, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: openCDPlan{
			ActorID:     actor.ID,
			CountryID:   countryID,
			TreasuryID:  cc.TreasuryID,
			Currency:    cc.Currency,
			ResCcy:      resCC.Currency,
			Principal:   p.Principal,
			TenorMonths: tenor,
			AnnualRate:  annualRate,
			DepthUSD:    city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *openCDHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(openCDPlan)
	if !ok {
		return fmt.Errorf("%w: invalid open_cd plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.ResCcy, p.Principal, depth, "cd:open"); err != nil {
		return err
	}
	cdEnt := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindItem,
		DefID: "modern:deposit:cd",
		NameRef: kernel.NewTextRef("modern.cd.name", map[string]kernel.ParamValue{
			"Tenor":   kernel.IntParam(int64(p.TenorMonths)),
			"Country": kernel.EntityParam(p.CountryID),
		}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	if err := kernel.SetComponent(cdEnt, ctx.Components, modern.CompDeposit, modern.DepositComponent{
		CountryID:       p.CountryID,
		Currency:        p.Currency,
		Principal:       p.Principal,
		AnnualRate:      p.AnnualRate,
		TenorMonths:     p.TenorMonths,
		IssuedTick:      ws.Clock.Tick,
		MaturityTick:    ws.Clock.Tick + kernel.Tick(p.TenorMonths),
		EarlyPenaltyBps: modern.CDEarlyPenaltyBps(p.TenorMonths),
	}); err != nil {
		return err
	}
	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: cdEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.cd_opened", map[string]kernel.ParamValue{
		"Tenor":     kernel.IntParam(int64(p.TenorMonths)),
		"Principal": kernel.MoneyValParam(p.Principal, p.Currency),
	}), nil)
	return nil
}

type redeemCDHandler struct{ eng *Engine }

func (h *redeemCDHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RedeemCDPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if p.DepositID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.select_cd", Detail: "select a fixed deposit to redeem"}
	}
	rels := state.Graph.FindBetween(actor.ID, p.DepositID, kernel.RelOwns)
	if len(rels) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: fixed deposit %d not owned", ErrInvalidCommand, p.DepositID)
	}
	cdEnt := state.Entities.Get(p.DepositID)
	if cdEnt == nil || !cdEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: fixed deposit not active", ErrInvalidCommand)
	}
	dep, ok, _ := kernel.GetComponent[modern.DepositComponent](cdEnt, h.eng.Components, modern.CompDeposit)
	if !ok || dep.Principal <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: invalid fixed deposit component", ErrInvalidCommand)
	}
	if dep.FrozenByCountryID != 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusBlocked,
			PrereqKey: "modern.prereq.sanctions_deposit_frozen",
			Detail:    "sanctions_asset_frozen",
		}
	}
	payerID := h.eng.CapPoolID
	if cEnt := state.Entities.Get(dep.CountryID); cEnt != nil {
		if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry); hasCC && cc.TreasuryID != 0 {
			payerID = cc.TreasuryID
		}
	}
	if payerID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: missing deposit issuer treasury", ErrInvalidCommand)
	}
	earlyBreak := dep.MaturityTick > 0 && state.Clock.Tick < dep.MaturityTick
	var penalty kernel.Amount
	if earlyBreak && dep.EarlyPenaltyBps > 0 {
		if pen, mErr := kernel.MulDiv(dep.Principal, dep.EarlyPenaltyBps, 10_000); mErr == nil && pen > 0 {
			penalty = min(pen, dep.Principal)
		}
	}
	netPayout := dep.Principal - penalty
	balBefore := state.Ledger.Balance(actor.ID, dep.Currency)
	return ActionPlan{
		CommandType: CmdRedeemCD,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(dep.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, dep.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore+netPayout, dep.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(netPayout, dep.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: redeemCDPlan{
			ActorID:    actor.ID,
			DepositID:  p.DepositID,
			PayerID:    payerID,
			Currency:   dep.Currency,
			NetPayout:  netPayout,
			Penalty:    penalty,
			RelID:      rels[0],
			EarlyBreak: earlyBreak,
		},
	}, nil
}

func (h *redeemCDHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(redeemCDPlan)
	if !ok {
		return fmt.Errorf("%w: invalid redeem_cd plan", ErrInvalidCommand)
	}
	ws := ctx.State
	memo := "cd:maturity"
	if p.EarlyBreak {
		memo = "cd:redeem_early"
	}
	if p.NetPayout > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.PayerID, p.ActorID, p.Currency, p.NetPayout, memo, true); err != nil {
			return err
		}
	}
	ws.Graph.Remove(p.RelID)
	if ent := ws.Entities.Get(p.DepositID); ent != nil {
		if dep, has, _ := kernel.GetComponent[modern.DepositComponent](ent, ctx.Components, modern.CompDeposit); has {
			dep.Principal = 0
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompDeposit, dep)
		}
		ent.Alive = false
	}
	if p.EarlyBreak {
		ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.cd_redeemed_early", map[string]kernel.ParamValue{
			"Principal": kernel.MoneyValParam(p.NetPayout, p.Currency),
		}), nil)
	} else {
		ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.cd_matured", map[string]kernel.ParamValue{
			"Principal": kernel.StrParam(h.eng.FormatDisplayMoney(p.NetPayout, p.Currency)),
		}), nil)
	}
	return nil
}
