package sim

import (
	"encoding/json"
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

const (
	CmdSetCorporateGovernance = "modern:cmd:set_corporate_governance"
	CmdCorporateBuyback       = "modern:cmd:corporate_buyback"
	CmdSecondaryOffering      = "modern:cmd:secondary_offering"
	CmdLaunchRDProgram        = "modern:cmd:launch_rd_program"
	CmdRepayBusinessDebt      = "modern:cmd:repay_business_debt"
	CmdRefinanceBusinessDebt  = "modern:cmd:refinance_business_debt"
	CmdLaunchProxyFight       = "modern:cmd:launch_proxy_fight"
	CmdTakePrivateLBO         = "modern:cmd:take_private_lbo"
)

func (e *Engine) registerBusinessV140Commands() {
	e.RegisterCommand(CmdSetCorporateGovernance, &setCorporateGovernanceHandler{eng: e})
	e.RegisterCommand(CmdCorporateBuyback, &corporateBuybackHandler{eng: e})
	e.RegisterCommand(CmdSecondaryOffering, &secondaryOfferingHandler{eng: e})
	e.RegisterCommand(CmdLaunchRDProgram, &launchRDProgramHandler{eng: e})
	e.RegisterCommand(CmdRepayBusinessDebt, &repayBusinessDebtHandler{eng: e})
	e.RegisterCommand(CmdRefinanceBusinessDebt, &refinanceBusinessDebtHandler{eng: e})
	e.RegisterCommand(CmdLaunchProxyFight, &launchProxyFightHandler{eng: e})
	e.RegisterCommand(CmdTakePrivateLBO, &takePrivateLBOHandler{eng: e})
}

// --- 1. CmdSetCorporateGovernance ---

type SetCorporateGovernancePayload struct {
	BusinessID        kernel.EntityID `json:"business_id"`
	ExecutiveRole     string          `json:"executive_role,omitempty"`
	DividendPayoutBps int64           `json:"dividend_payout_bps"`
	RDAllocBps        int64           `json:"rd_alloc_bps"`
}

type setCorporateGovernancePlan struct {
	ActorID           kernel.EntityID
	BusinessID        kernel.EntityID
	ExecutiveRole     string
	ExternalCEOSalary kernel.Amount
	DividendPayoutBps int64
	RDAllocBps        int64
}

type setCorporateGovernanceHandler struct{ eng *Engine }

func (h *setCorporateGovernanceHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetCorporateGovernancePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	bizEnt, fc, err := h.eng.ownedBusinessForActor(state, actor.ID, p.BusinessID)
	if err != nil {
		return ActionPlan{}, err
	}
	curRole := modern.EffectiveExecutiveRole(fc)
	if curRole == modern.ExecRoleOusted {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Ousted by board",
			PrereqTextRU: "Отстранён советом директоров",
			Detail:       "board_ousted",
		}
	}
	nextRole := curRole
	if p.ExecutiveRole != "" {
		switch p.ExecutiveRole {
		case modern.ExecRoleFounderCEO, modern.ExecRoleExecChair, modern.ExecRoleNonExecChair:
			nextRole = p.ExecutiveRole
		default:
			return ActionPlan{}, fmt.Errorf("%w: invalid executive_role %q", ErrInvalidCommand, p.ExecutiveRole)
		}
	}
	if p.DividendPayoutBps < 0 || p.DividendPayoutBps > 8000 {
		return ActionPlan{}, fmt.Errorf("%w: dividend_payout_bps must be in [0, 8000]", ErrInvalidCommand)
	}
	if p.RDAllocBps < 0 || p.RDAllocBps > 2500 {
		return ActionPlan{}, fmt.Errorf("%w: rd_alloc_bps must be in [0, 2500]", ErrInvalidCommand)
	}
	var ceoSal kernel.Amount
	if nextRole == modern.ExecRoleExecChair || nextRole == modern.ExecRoleNonExecChair {
		city, cc, _ := h.eng.resolveBusinessGeo(state, fc.CityID)
		if city.MedianFormalWage > 0 {
			scaledW := modern.ScaleLocalReal2026(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[fc.Currency])
			ceoSal, _ = kernel.MulDiv(scaledW, 32, 10)
		}
	}
	return ActionPlan{
		CommandType: CmdSetCorporateGovernance,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.governance", nil),
			Before: fmt.Sprintf("%s / %d%%", curRole, modern.EffectiveDividendPayoutBps(fc)/100),
			After:  fmt.Sprintf("%s / %d%%", nextRole, p.DividendPayoutBps/100),
			Delta:  fmt.Sprintf("R&D %d%%", p.RDAllocBps/100),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setCorporateGovernancePlan{
			ActorID:           actor.ID,
			BusinessID:        bizEnt.ID,
			ExecutiveRole:     nextRole,
			ExternalCEOSalary: ceoSal,
			DividendPayoutBps: p.DividendPayoutBps,
			RDAllocBps:        p.RDAllocBps,
		},
	}, nil
}

func (h *setCorporateGovernanceHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setCorporateGovernancePlan)
	if !ok {
		return fmt.Errorf("%w: invalid governance plan", ErrInvalidCommand)
	}
	ws := ctx.State
	bizEnt := ws.Entities.Get(p.BusinessID)
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF || !bizEnt.Alive {
		return fmt.Errorf("%w: business not active", ErrInvalidCommand)
	}
	fc.ExecutiveRole = p.ExecutiveRole
	fc.ExternalCEOSalary = p.ExternalCEOSalary
	fc.DividendPayoutBps = p.DividendPayoutBps
	fc.DividendPayoutSet = true
	fc.RDAllocBps = p.RDAllocBps
	if err := kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc); err != nil {
		return err
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.biz_governance_updated", map[string]kernel.ParamValue{
		"Firm": kernel.EntityParam(p.BusinessID),
	}), nil)
	return nil
}

// --- 2. CmdCorporateBuyback ---

type CorporateBuybackPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
	Amount     kernel.Amount   `json:"amount"`
}

type corporateBuybackPlan struct {
	ActorID             kernel.EntityID
	BusinessID          kernel.EntityID
	MarketID            kernel.EntityID
	Currency            kernel.ResourceID
	BuybackAmount       kernel.Amount
	SharesRetiredMillis int64
	PriceBumpBps        int64
}

type corporateBuybackHandler struct{ eng *Engine }

func (h *corporateBuybackHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CorporateBuybackPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	bizEnt, fc, err := h.eng.ownedBusinessForActor(state, actor.ID, p.BusinessID)
	if err != nil {
		return ActionPlan{}, err
	}
	if fc.PublicMarketID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Requires public listing", PrereqTextRU: "Требуется публичное IPO", Detail: "not_public"}
	}
	if modern.EffectiveExecutiveRole(fc) == modern.ExecRoleOusted {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "board_ousted"}
	}
	if fc.LastBuybackTick > 0 && state.Clock.Tick < fc.LastBuybackTick+3 {
		left := int(fc.LastBuybackTick + 3 - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: left, Detail: "buyback_cooldown"}
	}
	mEnt := state.Entities.Get(fc.PublicMarketID)
	mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, h.eng.Components, modern.CompMarket)
	if !okM || mc.Price <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: public market unavailable", ErrInvalidCommand)
	}
	totShares := mc.TotalSharesMillis
	if totShares <= 0 {
		totShares = 100_000_000
	}
	var insiderMillis int64
	for _, edge := range state.Graph.Incoming(fc.PublicMarketID, kernel.RelOwns) {
		insiderMillis += int64(edge.Meta["qty_millis"])
	}
	publicFloat := totShares - insiderMillis
	if publicFloat <= 1000 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "insufficient_public_float"}
	}
	maxRetire := publicFloat / 10 // max 10% of public float per quarter
	if maxRetire < 1000 {
		maxRetire = min(publicFloat, 1000)
	}
	bizCash := state.Ledger.Balance(bizEnt.ID, fc.Currency)
	reserveOpEx := fc.MonthlyPayroll * 3
	avail := bizCash - reserveOpEx
	if avail <= 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: reserveOpEx + 1000, RequiredCcy: fc.Currency, Detail: "insufficient_business_cash"}
	}
	buyAmt := p.Amount
	if buyAmt <= 0 {
		maxAmt, _ := kernel.MulDiv(mc.Price, maxRetire, 1000)
		buyAmt = min(avail, maxAmt)
	}
	if buyAmt <= 0 || buyAmt > avail {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: buyAmt + reserveOpEx, RequiredCcy: fc.Currency, Detail: "insufficient_business_cash"}
	}
	retired, _ := kernel.MulDiv(buyAmt, 1000, int64(mc.Price))
	retiredMillis := min(int64(retired), maxRetire)
	if retiredMillis <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: buyback amount too small", ErrInvalidCommand)
	}
	actualAmt, _ := kernel.MulDiv(mc.Price, retiredMillis, 1000)
	buyFrac := float64(retiredMillis) / float64(totShares)
	bumpBps := int64(math.Round(math.Min(0.06, 0.35*buyFrac) * 10_000.0))

	return ActionPlan{
		CommandType: CmdCorporateBuyback,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.biz_cash", nil),
			Before: h.eng.FormatDisplayMoney(bizCash, fc.Currency),
			After:  h.eng.FormatDisplayMoney(bizCash-actualAmt, fc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(actualAmt, fc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: corporateBuybackPlan{
			ActorID:             actor.ID,
			BusinessID:          bizEnt.ID,
			MarketID:            fc.PublicMarketID,
			Currency:            fc.Currency,
			BuybackAmount:       actualAmt,
			SharesRetiredMillis: retiredMillis,
			PriceBumpBps:        bumpBps,
		},
	}, nil
}

func (h *corporateBuybackHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(corporateBuybackPlan)
	if !ok {
		return fmt.Errorf("%w: invalid buyback plan", ErrInvalidCommand)
	}
	ws := ctx.State
	bizEnt := ws.Entities.Get(p.BusinessID)
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF || !bizEnt.Alive {
		return fmt.Errorf("%w: business not active", ErrInvalidCommand)
	}
	poolID := h.eng.CapPoolID
	if poolID == 0 {
		poolID = modern.FindCapitalMarketsPoolID(ws)
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, p.BusinessID, poolID, p.Currency, p.BuybackAmount, "business:share_buyback", false); err != nil {
		return err
	}
	mEnt := ws.Entities.Get(p.MarketID)
	mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket)
	if okM {
		if mc.TotalSharesMillis <= 0 {
			mc.TotalSharesMillis = 100_000_000
		}
		mc.TotalSharesMillis = max(int64(1000), mc.TotalSharesMillis-p.SharesRetiredMillis)
		if p.PriceBumpBps > 0 {
			if np, err := kernel.MulDiv(mc.Price, 10_000+p.PriceBumpBps, 10_000); err == nil && np > mc.Price {
				mc.Price = np
			}
		}
		_ = kernel.SetComponent(mEnt, ctx.Components, modern.CompMarket, mc)

		// Mechanically lift insider ownership bps on CapTable.
		var actorMillis int64
		for _, rid := range ws.Graph.FindBetween(p.ActorID, p.MarketID, kernel.RelOwns) {
			if rel := ws.Graph.Get(rid); rel != nil {
				actorMillis += int64(rel.Meta["qty_millis"])
			}
		}
		if actorMillis > 0 && mc.TotalSharesMillis > 0 {
			newFounderBps := min(int64(10_000), (actorMillis*10_000)/mc.TotalSharesMillis)
			modern.NormalizeCapTable(&fc, p.ActorID)
			// V32-SIM-10: Preserve co-founder/angel/VC equity holders so CapTable sum strictly remains <= 10,000 bps.
			var otherFixedBps int64
			for _, eh := range fc.CapTable {
				if !eh.Active || eh.Role == modern.EquityRoleFounder || eh.Role == modern.EquityRolePublicFloat {
					continue
				}
				otherFixedBps += eh.EquityBps
			}
			newFounderBps = min(newFounderBps, max(int64(0), 10_000-otherFixedBps))
			for i := range fc.CapTable {
				switch fc.CapTable[i].Role {
				case modern.EquityRoleFounder:
					fc.CapTable[i].EquityBps = newFounderBps
				case modern.EquityRolePublicFloat:
					fc.CapTable[i].EquityBps = max(int64(0), 10_000-newFounderBps-otherFixedBps)
				}
			}
		}
	}
	fc.LastBuybackTick = ws.Clock.Tick
	fc.BoardPressure = kernel.Clamp(fc.BoardPressure-5.0, 0, 100)
	_ = kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc)
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.biz_share_buyback", map[string]kernel.ParamValue{
		"Firm":   kernel.EntityParam(p.BusinessID),
		"Amount": kernel.MoneyValParam(p.BuybackAmount, p.Currency),
	}), nil)
	return nil
}

// --- 3. CmdSecondaryOffering ---

type SecondaryOfferingPayload struct {
	BusinessID  kernel.EntityID `json:"business_id"`
	IssuanceBps int64           `json:"issuance_bps"` // 500..2500
}

type secondaryOfferingPlan struct {
	ActorID        kernel.EntityID
	BusinessID     kernel.EntityID
	MarketID       kernel.EntityID
	Currency       kernel.ResourceID
	IssuanceBps    int64
	NewSharesMilli int64
	NetProceeds    kernel.Amount
	NewSharePrice  kernel.Amount
}

type secondaryOfferingHandler struct{ eng *Engine }

func (h *secondaryOfferingHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SecondaryOfferingPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	bizEnt, fc, err := h.eng.ownedBusinessForActor(state, actor.ID, p.BusinessID)
	if err != nil {
		return ActionPlan{}, err
	}
	if fc.PublicMarketID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "not_public"}
	}
	if modern.EffectiveExecutiveRole(fc) == modern.ExecRoleOusted {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "board_ousted"}
	}
	if fc.LastSecondaryTick > 0 && state.Clock.Tick < fc.LastSecondaryTick+12 {
		left := int(fc.LastSecondaryTick + 12 - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: left, Detail: "secondary_cooldown"}
	}
	issBps := p.IssuanceBps
	if issBps == 0 {
		issBps = 1000
	}
	if issBps < 500 || issBps > 2500 {
		return ActionPlan{}, fmt.Errorf("%w: issuance_bps must be in [500, 2500]", ErrInvalidCommand)
	}
	mEnt := state.Entities.Get(fc.PublicMarketID)
	mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, h.eng.Components, modern.CompMarket)
	if !okM || mc.Price <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: public market unavailable", ErrInvalidCommand)
	}
	totShares := mc.TotalSharesMillis
	if totShares <= 0 {
		totShares = 100_000_000
	}
	newShares := (totShares * issBps) / 10_000
	issuePrice, _ := kernel.MulDiv(mc.Price, 9400, 10_000) // 6% underwriting/placement discount
	if issuePrice < 100 {
		issuePrice = 100
	}
	netProceeds, _ := kernel.MulDiv(issuePrice, newShares, 1000)
	bizCash := state.Ledger.Balance(bizEnt.ID, fc.Currency)
	return ActionPlan{
		CommandType: CmdSecondaryOffering,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.biz_cash", nil),
			Before: h.eng.FormatDisplayMoney(bizCash, fc.Currency),
			After:  h.eng.FormatDisplayMoney(bizCash+netProceeds, fc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(netProceeds, fc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: secondaryOfferingPlan{
			ActorID:        actor.ID,
			BusinessID:     bizEnt.ID,
			MarketID:       fc.PublicMarketID,
			Currency:       fc.Currency,
			IssuanceBps:    issBps,
			NewSharesMilli: newShares,
			NetProceeds:    netProceeds,
			NewSharePrice:  issuePrice,
		},
	}, nil
}

func (h *secondaryOfferingHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(secondaryOfferingPlan)
	if !ok {
		return fmt.Errorf("%w: invalid secondary offering plan", ErrInvalidCommand)
	}
	ws := ctx.State
	bizEnt := ws.Entities.Get(p.BusinessID)
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF || !bizEnt.Alive {
		return fmt.Errorf("%w: business not active", ErrInvalidCommand)
	}
	poolID := h.eng.CapPoolID
	if poolID == 0 {
		poolID = modern.FindCapitalMarketsPoolID(ws)
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, poolID, p.BusinessID, p.Currency, p.NetProceeds, "business:secondary_offering", true); err != nil {
		return err
	}
	mEnt := ws.Entities.Get(p.MarketID)
	mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket)
	if okM {
		if mc.TotalSharesMillis <= 0 {
			mc.TotalSharesMillis = 100_000_000
		}
		mc.TotalSharesMillis += p.NewSharesMilli
		mc.Price = p.NewSharePrice
		_ = kernel.SetComponent(mEnt, ctx.Components, modern.CompMarket, mc)
	}
	modern.ApplyDilution(&fc, p.ActorID, modern.EquityHolder{
		Role:              modern.EquityRolePublicFloat,
		RoundStage:        modern.FundingStagePublic,
		EquityBps:         p.IssuanceBps,
		InvestedPrincipal: p.NetProceeds,
		HolderKind:        modern.HolderKindPool,
		Active:            true,
		JoinedAt:          ws.Clock.Tick,
	})
	fc.LastSecondaryTick = ws.Clock.Tick
	_ = kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc)
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.biz_secondary_offering", map[string]kernel.ParamValue{
		"Firm":   kernel.EntityParam(p.BusinessID),
		"Amount": kernel.MoneyValParam(p.NetProceeds, p.Currency),
	}), nil)
	return nil
}

// --- 4. CmdLaunchRDProgram ---

type LaunchRDProgramPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
	Kind       string          `json:"kind"` // rd_efficiency | rd_adjacent_sku | rd_breakthrough_ip
}

type launchRDProgramPlan struct {
	ActorID       kernel.EntityID
	BusinessID    kernel.EntityID
	Currency      kernel.ResourceID
	Kind          string
	TargetTicks   int
	UpfrontCost   kernel.Amount
	MonthlyBudget kernel.Amount
	HHPoolID      kernel.EntityID
}

type launchRDProgramHandler struct{ eng *Engine }

func (h *launchRDProgramHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p LaunchRDProgramPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	bizEnt, fc, err := h.eng.ownedBusinessForActor(state, actor.ID, p.BusinessID)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.EffectiveExecutiveRole(fc) == modern.ExecRoleOusted {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "board_ousted"}
	}
	activeCount := 0
	for _, rdp := range fc.RDPrograms {
		if !rdp.Completed {
			activeCount++
		}
	}
	if activeCount >= modern.MaxActiveRDPrograms {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: fmt.Sprintf("Max %d concurrent R&D tracks", modern.MaxActiveRDPrograms),
			PrereqTextRU: fmt.Sprintf("Макс. %d активных НИОКР-треков", modern.MaxActiveRDPrograms),
			Detail:       "rd_cap_reached",
		}
	}
	var targetTicks int
	var payrollMult int64
	switch p.Kind {
	case modern.RDKindEfficiency:
		targetTicks, payrollMult = 12, 4
	case modern.RDKindAdjacentSKU:
		targetTicks, payrollMult = 18, 6
	case modern.RDKindBreakthrough:
		if fc.Headcount < 20 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Requires Headcount >= 20", PrereqTextRU: "Нужен штат >= 20", Detail: "rd_headcount_low"}
		}
		targetTicks, payrollMult = 24, 12
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown R&D kind %q", ErrInvalidCommand, p.Kind)
	}
	basePay := fc.MonthlyPayroll
	if basePay <= 0 {
		basePay = 100_000
	}
	totalCost := basePay * kernel.Amount(payrollMult)
	upfront := totalCost / 4
	monthly := max(kernel.Amount(100), (totalCost-upfront)/kernel.Amount(targetTicks))
	bizCash := state.Ledger.Balance(bizEnt.ID, fc.Currency)
	if bizCash < upfront {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: upfront, RequiredCcy: fc.Currency, Detail: "insufficient_business_cash"}
	}
	_, cc, _ := h.eng.resolveBusinessGeo(state, fc.CityID)
	return ActionPlan{
		CommandType: CmdLaunchRDProgram,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.biz_cash", nil),
			Before: h.eng.FormatDisplayMoney(bizCash, fc.Currency),
			After:  h.eng.FormatDisplayMoney(bizCash-upfront, fc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(upfront, fc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: launchRDProgramPlan{
			ActorID:       actor.ID,
			BusinessID:    bizEnt.ID,
			Currency:      fc.Currency,
			Kind:          p.Kind,
			TargetTicks:   targetTicks,
			UpfrontCost:   upfront,
			MonthlyBudget: monthly,
			HHPoolID:      cc.HouseholdPoolID,
		},
	}, nil
}

func (h *launchRDProgramHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(launchRDProgramPlan)
	if !ok {
		return fmt.Errorf("%w: invalid launch_rd plan", ErrInvalidCommand)
	}
	ws := ctx.State
	bizEnt := ws.Entities.Get(p.BusinessID)
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF || !bizEnt.Alive {
		return fmt.Errorf("%w: business not active", ErrInvalidCommand)
	}
	if p.UpfrontCost > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.BusinessID, p.HHPoolID, p.Currency, p.UpfrontCost, "business:rd_launch", false); err != nil {
			return err
		}
	}
	if p.Kind == modern.RDKindBreakthrough && fc.RDAllocBps < 800 {
		fc.RDAllocBps = 800
	}
	fc.RDPrograms = append(fc.RDPrograms, modern.RDProgram{
		ID:            fmt.Sprintf("rd_%s_%d_%d", p.Kind, ws.Clock.Tick, len(fc.RDPrograms)+1),
		Kind:          p.Kind,
		StartTick:     ws.Clock.Tick,
		TargetTicks:   p.TargetTicks,
		MonthlyBudget: p.MonthlyBudget,
	})
	_ = kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc)
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.biz_rd_launched", map[string]kernel.ParamValue{
		"Firm": kernel.EntityParam(p.BusinessID),
	}), nil)
	return nil
}

// --- 5. CmdRepayBusinessDebt ---

type RepayBusinessDebtPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
	TrancheID  string          `json:"tranche_id,omitempty"`
	Amount     kernel.Amount   `json:"amount"`
	Source     string          `json:"source,omitempty"` // business_cash | owner_injection
}

type repayBusinessDebtPlan struct {
	ActorID    kernel.EntityID
	BusinessID kernel.EntityID
	TrancheID  string
	Amount     kernel.Amount
	Source     string
	Currency   kernel.ResourceID
	ResCcy     kernel.ResourceID
	DepthUSD   kernel.Amount
	LenderID   kernel.EntityID
}

type repayBusinessDebtHandler struct{ eng *Engine }

func (h *repayBusinessDebtHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RepayBusinessDebtPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, city, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	bizEnt, fc, err := h.eng.ownedBusinessForActor(state, actor.ID, p.BusinessID)
	if err != nil {
		return ActionPlan{}, err
	}
	if fc.DebtPrincipal <= 0 && len(fc.DebtTranches) == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "no_business_debt"}
	}
	targetPrincipal := fc.DebtPrincipal
	lenderID := h.eng.CapPoolID
	if lenderID == 0 {
		lenderID = modern.FindCapitalMarketsPoolID(state)
	}
	trancheID := p.TrancheID
	if len(fc.DebtTranches) > 0 {
		found := false
		for _, tr := range fc.DebtTranches {
			if tr.Principal <= 0 {
				continue
			}
			if trancheID == "" || tr.ID == trancheID {
				trancheID = tr.ID
				targetPrincipal = tr.Principal
				if tr.LenderID != 0 {
					lenderID = tr.LenderID
				}
				found = true
				break
			}
		}
		if !found {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "no_business_debt"}
		}
	}
	src := p.Source
	if src == "" {
		src = "business_cash"
	}
	if src != "business_cash" && src != "owner_injection" {
		return ActionPlan{}, fmt.Errorf("%w: unknown source %q", ErrInvalidCommand, src)
	}
	// V32-SIM-12: Support Auto-FX for owner_injection on foreign-currency firms and never emit RequiredMinor: 0.
	payAmt := p.Amount
	var affordable bool
	if src == "owner_injection" {
		avail := maxAffordableInTargetCcy(state, actor.ID, fc.Currency, targetPrincipal, 0)
		if payAmt <= 0 {
			payAmt = min(avail, targetPrincipal)
		}
		if payAmt > targetPrincipal {
			payAmt = targetPrincipal
		}
		affordable = payAmt > 0 && canAffordWithAutoFX(state, actor.ID, fc.Currency, resCC.Currency, payAmt)
	} else {
		avail := state.Ledger.Balance(bizEnt.ID, fc.Currency)
		if payAmt <= 0 {
			payAmt = min(avail, targetPrincipal)
		}
		if payAmt > targetPrincipal {
			payAmt = targetPrincipal
		}
		affordable = payAmt > 0 && avail >= payAmt
	}
	if !affordable {
		reqMinor := payAmt
		if reqMinor <= 0 {
			reqMinor = targetPrincipal
		}
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: reqMinor, RequiredCcy: fc.Currency, Detail: "insufficient_funds"}
	}
	return ActionPlan{
		CommandType: CmdRepayBusinessDebt,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.biz_debt", nil),
			Before: h.eng.FormatDisplayMoney(fc.DebtPrincipal, fc.Currency),
			After:  h.eng.FormatDisplayMoney(fc.DebtPrincipal-payAmt, fc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(payAmt, fc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: repayBusinessDebtPlan{
			ActorID:    actor.ID,
			BusinessID: bizEnt.ID,
			TrancheID:  trancheID,
			Amount:     payAmt,
			Source:     src,
			Currency:   fc.Currency,
			ResCcy:     resCC.Currency,
			DepthUSD:   city.MonthlyDepthUSD,
			LenderID:   lenderID,
		},
	}, nil
}

func (h *repayBusinessDebtHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(repayBusinessDebtPlan)
	if !ok {
		return fmt.Errorf("%w: invalid repay_business_debt plan", ErrInvalidCommand)
	}
	ws := ctx.State
	bizEnt := ws.Entities.Get(p.BusinessID)
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF || !bizEnt.Alive {
		return fmt.Errorf("%w: business not active", ErrInvalidCommand)
	}
	if p.Source == "owner_injection" {
		depth := maxAmountLocal(p.DepthUSD, 1_000_000_000)
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.LenderID, p.Currency, p.ResCcy, p.Amount, depth, "business:debt_repay"); err != nil {
			return err
		}
	} else {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.BusinessID, p.LenderID, p.Currency, p.Amount, "business:debt_repay", false); err != nil {
			return err
		}
	}
	if len(fc.DebtTranches) > 0 {
		for i := range fc.DebtTranches {
			tr := &fc.DebtTranches[i]
			if tr.ID != p.TrancheID {
				continue
			}
			if p.Amount >= tr.Principal {
				tr.Principal = 0
				if tr.ContractID != 0 && ws.Contracts != nil {
					if c := ws.Contracts.Get(tr.ContractID); c != nil {
						c.Active = false
						ws.Contracts.RebuildIndexes()
					}
				}
			} else {
				tr.Principal -= p.Amount
				if tr.ContractID != 0 && ws.Contracts != nil {
					if c := ws.Contracts.Get(tr.ContractID); c != nil {
						c.Amount = modern.MonthlyLoanInterest(tr.Principal, tr.AnnualRate)
					}
				}
			}
			break
		}
		modern.SyncFirmDebtPrincipal(&fc)
	} else {
		fc.DebtPrincipal = max(kernel.Amount(0), fc.DebtPrincipal-p.Amount)
		if fc.DebtPrincipal == 0 && ws.Contracts != nil {
			for _, c := range ws.Contracts.ActiveOutflows() {
				if c.Payer == p.BusinessID && c.Kind == "corp_interest" {
					c.Active = false
				}
			}
			ws.Contracts.RebuildIndexes()
		}
	}
	_ = kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc)
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.biz_debt_repaid", map[string]kernel.ParamValue{
		"Firm":   kernel.EntityParam(p.BusinessID),
		"Amount": kernel.MoneyValParam(p.Amount, p.Currency),
	}), nil)
	return nil
}

// --- 6. CmdRefinanceBusinessDebt ---

type RefinanceBusinessDebtPayload struct {
	BusinessID    kernel.EntityID `json:"business_id"`
	TrancheID     string          `json:"tranche_id,omitempty"`
	NewTermMonths int             `json:"new_term_months"`
}

type refinanceBusinessDebtPlan struct {
	ActorID       kernel.EntityID
	BusinessID    kernel.EntityID
	TrancheID     string
	NewTermMonths int
	NewAnnualRate float64
	FeeAmount     kernel.Amount
	Currency      kernel.ResourceID
	LenderID      kernel.EntityID
}

type refinanceBusinessDebtHandler struct{ eng *Engine }

func (h *refinanceBusinessDebtHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RefinanceBusinessDebtPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	bizEnt, fc, err := h.eng.ownedBusinessForActor(state, actor.ID, p.BusinessID)
	if err != nil {
		return ActionPlan{}, err
	}
	if fc.LastDebtRefiTick > 0 && state.Clock.Tick < fc.LastDebtRefiTick+12 {
		left := int(fc.LastDebtRefiTick + 12 - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: left, Detail: "debt_refi_cooldown"}
	}
	if len(fc.DebtTranches) == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "no_business_debt"}
	}
	var target *modern.CorpDebtTranche
	for i := range fc.DebtTranches {
		if fc.DebtTranches[i].Principal > 0 && (p.TrancheID == "" || fc.DebtTranches[i].ID == p.TrancheID) {
			target = &fc.DebtTranches[i]
			break
		}
	}
	if target == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "no_business_debt"}
	}
	term := p.NewTermMonths
	if term < 24 || term > 120 {
		term = 60
	}
	fee, _ := kernel.MulDiv(target.Principal, 125, 10_000) // 125 bps refi fee
	bizCash := state.Ledger.Balance(bizEnt.ID, fc.Currency)
	if bizCash < fee {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: fee, RequiredCcy: fc.Currency, Detail: "insufficient_business_cash"}
	}
	polRate := 0.04
	city, _, _ := h.eng.resolveBusinessGeo(state, fc.CityID)
	if city.CountryID != 0 {
		if cEnt := state.Entities.Get(city.CountryID); cEnt != nil {
			polRate = cEnt.BaseStats["modern:stat:policy_rate"]
		}
	}
	_, mr, _ := modern.FindMacroRegime(state, h.eng.Components)
	newRate := kernel.Clamp(polRate+0.0325+mr.CreditSpreadAdd, 0.04, 0.45)
	lenderID := target.LenderID
	if lenderID == 0 {
		lenderID = h.eng.CapPoolID
	}
	return ActionPlan{
		CommandType: CmdRefinanceBusinessDebt,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.biz_cash", nil),
			Before: h.eng.FormatDisplayMoney(bizCash, fc.Currency),
			After:  h.eng.FormatDisplayMoney(bizCash-fee, fc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(fee, fc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: refinanceBusinessDebtPlan{
			ActorID:       actor.ID,
			BusinessID:    bizEnt.ID,
			TrancheID:     target.ID,
			NewTermMonths: term,
			NewAnnualRate: newRate,
			FeeAmount:     fee,
			Currency:      fc.Currency,
			LenderID:      lenderID,
		},
	}, nil
}

func (h *refinanceBusinessDebtHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(refinanceBusinessDebtPlan)
	if !ok {
		return fmt.Errorf("%w: invalid refi plan", ErrInvalidCommand)
	}
	ws := ctx.State
	bizEnt := ws.Entities.Get(p.BusinessID)
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF || !bizEnt.Alive {
		return fmt.Errorf("%w: business not active", ErrInvalidCommand)
	}
	if p.FeeAmount > 0 && p.LenderID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.BusinessID, p.LenderID, p.Currency, p.FeeAmount, "business:debt_refi_fee", false); err != nil {
			return err
		}
	}
	for i := range fc.DebtTranches {
		tr := &fc.DebtTranches[i]
		if tr.ID != p.TrancheID {
			continue
		}
		tr.AnnualRate = p.NewAnnualRate
		tr.MaturityTick = ws.Clock.Tick + kernel.Tick(p.NewTermMonths)
		if tr.ContractID != 0 && ws.Contracts != nil {
			if c := ws.Contracts.Get(tr.ContractID); c != nil {
				c.Active = true
				c.ExpiresAt = tr.MaturityTick
				c.Amount = modern.MonthlyLoanInterest(tr.Principal, p.NewAnnualRate)
			}
		}
		break
	}
	fc.LastDebtRefiTick = ws.Clock.Tick
	_ = kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc)
	return nil
}

// --- 7. CmdLaunchProxyFight (v2.4.0 G4) ---

type LaunchProxyFightPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
}

type launchProxyFightPlan struct {
	ActorID    kernel.EntityID
	BusinessID kernel.EntityID
	PoolID     kernel.EntityID
	Currency   kernel.ResourceID
	FeeLocal   kernel.Amount
	WinOdds    float64
}

type launchProxyFightHandler struct{ eng *Engine }

func (h *launchProxyFightHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p LaunchProxyFightPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	bizEnt, fc, err := h.eng.ownedBusinessForActor(state, actor.ID, p.BusinessID)
	if err != nil {
		return ActionPlan{}, err
	}
	if fc.PublicMarketID == 0 && len(fc.CapTable) <= 1 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Code:   "modern.err.cmd.no_external_board",
			Detail: "no_external_board",
		}
	}
	if modern.EffectiveExecutiveRole(fc) != modern.ExecRoleOusted && fc.BoardPressure < 45 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Code:   "modern.err.cmd.board_control_intact",
			Detail: "board_control_intact",
		}
	}
	if state.Clock.Tick < fc.ProxyFightCooldownUntil {
		left := int(fc.ProxyFightCooldownUntil - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: left,
			Code:           "modern.err.cmd.proxy_fight_cooldown",
			Detail:         "proxy_fight_cooldown",
		}
	}
	_, cc, _ := h.eng.resolveBusinessGeo(state, fc.CityID)
	val := fc.LastValuation
	if fc.PublicMarketID != 0 {
		if mEnt := state.Entities.Get(fc.PublicMarketID); mEnt != nil {
			if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, h.eng.Components, modern.CompMarket); okM && mc.Price > 0 && mc.TotalSharesMillis > 0 {
				if mcap, errM := kernel.MulDiv(mc.Price, mc.TotalSharesMillis, 1000); errM == nil && mcap > 0 {
					val = mcap
				}
			}
		}
	}
	if val <= 0 {
		val = max(fc.MonthlyRevenue*18, state.Ledger.Balance(bizEnt.ID, fc.Currency))
	}
	terms := modern.ComputeProxyFightTerms(fc, actor.ID, actor.BaseStats["core:stat:reputation"], val)
	if !canAffordWithAutoFX(state, actor.ID, fc.Currency, fc.Currency, terms.AdvisoryFeeLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: terms.AdvisoryFeeLocal,
			RequiredCcy:   fc.Currency,
			Detail:        "insufficient_funds",
		}
	}
	poolID := h.eng.CapPoolID
	if poolID == 0 {
		poolID = cc.HouseholdPoolID
	}
	return ActionPlan{
		CommandType: CmdLaunchProxyFight,
		GuaranteedDeltas: []PlanDelta{{
			Label: kernel.NewTextRef("modern.delta.proxy_fight_fee", nil),
			Delta: "-" + h.eng.FormatDisplayMoney(terms.AdvisoryFeeLocal, fc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: terms.WinOdds, FinalOdds: terms.WinOdds},
		InternalData: launchProxyFightPlan{
			ActorID:    actor.ID,
			BusinessID: bizEnt.ID,
			PoolID:     poolID,
			Currency:   fc.Currency,
			FeeLocal:   terms.AdvisoryFeeLocal,
			WinOdds:    terms.WinOdds,
		},
	}, nil
}

func (h *launchProxyFightHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	pl, ok := plan.InternalData.(launchProxyFightPlan)
	if !ok {
		return ErrInvalidCommand
	}
	ws := ctx.State
	bizEnt := ws.Entities.Get(pl.BusinessID)
	if bizEnt == nil || !bizEnt.Alive {
		return ErrInvalidCommand
	}
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
	if !okF {
		return ErrInvalidCommand
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, pl.ActorID, pl.PoolID, pl.Currency, pl.Currency, pl.FeeLocal, 1_000_000_000, "corp:proxy_fight"); err != nil {
		return err
	}
	fc.ProxyFightCooldownUntil = ws.Clock.Tick + 12
	won := ws.RNG.Float64() < pl.WinOdds
	if won {
		fc.ExecutiveRole = modern.ExecRoleFounderCEO
		fc.BoardPressure = math.Max(0, fc.BoardPressure-55)
		ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.proxy_fight_won", map[string]kernel.ParamValue{
			"Firm": kernel.EntityParam(pl.BusinessID),
		}), nil)
	} else {
		fc.BoardPressure = math.Min(100, fc.BoardPressure+15)
		ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.proxy_fight_lost", map[string]kernel.ParamValue{
			"Firm": kernel.EntityParam(pl.BusinessID),
		}), nil)
	}
	return kernel.SetComponent(bizEnt, h.eng.Components, modern.CompFirm, fc)
}

// --- 8. CmdTakePrivateLBO (v2.4.0 G4) ---

type TakePrivateLBOPayload struct {
	BusinessID  kernel.EntityID `json:"business_id"`
	LeveragePct int             `json:"leverage_pct,omitempty"` // 0..60
}

type takePrivateLBOPlan struct {
	ActorID       kernel.EntityID
	BusinessID    kernel.EntityID
	PoolID        kernel.EntityID
	Currency      kernel.ResourceID
	CashEquity    kernel.Amount
	DebtPrincipal kernel.Amount
	AnnualRate    float64
}

type takePrivateLBOHandler struct{ eng *Engine }

func (h *takePrivateLBOHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p TakePrivateLBOPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	bizEnt, fc, err := h.eng.ownedBusinessForActor(state, actor.ID, p.BusinessID)
	if err != nil {
		return ActionPlan{}, err
	}
	if fc.PublicMarketID == 0 || fc.FundingStage != modern.FundingStagePublic {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Code:   "modern.err.cmd.not_public_company",
			Detail: "not_public_company",
		}
	}
	city, cc, _ := h.eng.resolveBusinessGeo(state, fc.CityID)
	policyRate := 0.04
	if cEnt := state.Entities.Get(city.CountryID); cEnt != nil && cEnt.BaseStats["modern:stat:policy_rate"] > 0 {
		policyRate = cEnt.BaseStats["modern:stat:policy_rate"]
	}
	val := fc.LastValuation
	if mEnt := state.Entities.Get(fc.PublicMarketID); mEnt != nil {
		if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, h.eng.Components, modern.CompMarket); okM && mc.Price > 0 && mc.TotalSharesMillis > 0 {
			if mcap, errM := kernel.MulDiv(mc.Price, mc.TotalSharesMillis, 1000); errM == nil && mcap > 0 {
				val = mcap
			}
		}
	}
	if val <= 0 {
		val = max(fc.MonthlyRevenue*18, state.Ledger.Balance(bizEnt.ID, fc.Currency))
	}
	quote := modern.ComputeTakePrivateLBOQuote(fc, actor.ID, val, p.LeveragePct, policyRate)
	if quote.FloatBps <= 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Code:   "modern.err.cmd.no_public_float",
			Detail: "no_public_float",
		}
	}
	if !canAffordWithAutoFX(state, actor.ID, fc.Currency, fc.Currency, quote.CashEquity) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: quote.CashEquity,
			RequiredCcy:   fc.Currency,
			Detail:        "insufficient_funds",
		}
	}
	poolID := h.eng.CapPoolID
	if poolID == 0 {
		poolID = cc.HouseholdPoolID
	}
	return ActionPlan{
		CommandType: CmdTakePrivateLBO,
		GuaranteedDeltas: []PlanDelta{{
			Label: kernel.NewTextRef("modern.delta.take_private_equity", nil),
			Delta: "-" + h.eng.FormatDisplayMoney(quote.CashEquity, fc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: takePrivateLBOPlan{
			ActorID:       actor.ID,
			BusinessID:    bizEnt.ID,
			PoolID:        poolID,
			Currency:      fc.Currency,
			CashEquity:    quote.CashEquity,
			DebtPrincipal: quote.DebtPrincipal,
			AnnualRate:    quote.AnnualDebtRate,
		},
	}, nil
}

func (h *takePrivateLBOHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	pl, ok := plan.InternalData.(takePrivateLBOPlan)
	if !ok {
		return ErrInvalidCommand
	}
	ws := ctx.State
	bizEnt := ws.Entities.Get(pl.BusinessID)
	if bizEnt == nil || !bizEnt.Alive {
		return ErrInvalidCommand
	}
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
	if !okF {
		return ErrInvalidCommand
	}
	if pl.CashEquity > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, pl.ActorID, pl.PoolID, pl.Currency, pl.Currency, pl.CashEquity, 1_000_000_000, "corp:take_private_lbo"); err != nil {
			return err
		}
	}
	if pl.DebtPrincipal > 0 {
		monthlyBps := int64(math.Round((pl.AnnualRate / 12.0) * 100_000))
		monthlyInterest, _ := kernel.MulDiv(pl.DebtPrincipal, monthlyBps, 100_000)
		if monthlyInterest < 100 {
			monthlyInterest = 100
		}
		var contractID kernel.ContractID
		if pl.PoolID != 0 {
			cid := ws.Contracts.Add(kernel.Contract{
				Kind:      "corp_interest",
				Direction: kernel.DirectionOutflow,
				Priority:  kernel.PrioritySecuredDebt,
				Payer:     pl.BusinessID,
				Payee:     pl.PoolID,
				Resource:  pl.Currency,
				Amount:    monthlyInterest,
				OnDefault: kernel.DefaultAccrueArrears,
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: ws.Clock.Tick + 60,
				Active:    true,
			})
			contractID = cid.ID
		}
		fc.DebtTranches = append(fc.DebtTranches, modern.CorpDebtTranche{
			ID:                fmt.Sprintf("lbo_%d_%d", pl.BusinessID, ws.Clock.Tick),
			Kind:              modern.CorpDebtLBOFacility,
			Principal:         pl.DebtPrincipal,
			OriginalPrincipal: pl.DebtPrincipal,
			AnnualRate:        pl.AnnualRate,
			ContractID:        contractID,
			LenderID:          pl.PoolID,
			MaturityTick:      ws.Clock.Tick + 60,
			IssuedTick:        ws.Clock.Tick,
		})
		modern.SyncFirmDebtPrincipal(&fc)
	}
	var retiredBps int64
	kept := make([]modern.EquityHolder, 0, len(fc.CapTable))
	for _, eh := range fc.CapTable {
		if eh.Active && eh.Role == modern.EquityRolePublicFloat {
			retiredBps += eh.EquityBps
			continue
		}
		kept = append(kept, eh)
	}
	if retiredBps > 0 {
		added := false
		for i := range kept {
			if kept[i].Active && kept[i].HolderID == pl.ActorID {
				kept[i].EquityBps += retiredBps
				added = true
				break
			}
		}
		if !added {
			kept = append(kept, modern.EquityHolder{
				HolderID:   pl.ActorID,
				Role:       modern.EquityRoleFounder,
				EquityBps:  retiredBps,
				Active:     true,
				BoardSeat:  true,
				HolderKind: modern.HolderKindPerson,
			})
		}
	}
	fc.CapTable = kept
	modern.NormalizeCapTable(&fc, pl.ActorID)
	if fc.PublicMarketID != 0 {
		if mEnt := ws.Entities.Get(fc.PublicMarketID); mEnt != nil {
			mEnt.Alive = false
		}
		fc.PublicMarketID = 0
	}
	fc.FundingStage = modern.FundingStageBootstrapped
	fc.ExecutiveRole = modern.ExecRoleFounderCEO
	fc.BoardPressure = 0
	fc.LastTakePrivateTick = ws.Clock.Tick
	fc.PositiveEBITDAStreak = 0
	if err := kernel.SetComponent(bizEnt, h.eng.Components, modern.CompFirm, fc); err != nil {
		return err
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.take_private_lbo", map[string]kernel.ParamValue{
		"Firm": kernel.EntityParam(pl.BusinessID),
	}), nil)
	return nil
}
