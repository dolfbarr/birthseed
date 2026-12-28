package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// computeEquitySlippageBps returns symmetric buy/sell market-impact execution slippage in basis points (0..2500).
// Linear + quadratic impact strictly dominates next-tick permanent order-flow price impact to prevent pump-and-dump cycles (E-P0-2).
func computeEquitySlippageBps(signedFlowUSD, orderFlowUSD, depthUSD kernel.Amount, isBuy bool) int64 {
	if orderFlowUSD <= 0 {
		return 0
	}
	if depthUSD <= 0 {
		depthUSD = 1_000_000_000
	}
	var effFlow float64
	if isBuy {
		effFlow = math.Max(float64(orderFlowUSD), float64(signedFlowUSD+orderFlowUSD))
	} else {
		effFlow = math.Max(float64(orderFlowUSD), float64(-(signedFlowUSD - orderFlowUSD)))
	}
	f := effFlow / float64(depthUSD)
	if f <= 0 {
		return 0
	}
	slipFrac := math.Min(0.10*f+0.05*f*f, 0.25)
	return int64(math.Round(slipFrac * 10_000.0))
}

// syncPublicFirmCapTableOnShareTrade updates a public issuer FirmComponent's CapTable whenever an actor buys or sells
// its listed shares so take-private LBO float pricing reflects real public float (E-P0-3).
func syncPublicFirmCapTableOnShareTrade(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actorID kernel.EntityID,
	marketID kernel.EntityID,
	mc modern.MarketComponent,
) {
	if !mc.IsCompanyListing || mc.IssuerBusinessID == 0 || mc.TotalSharesMillis <= 0 {
		return
	}
	bizEnt := ws.Entities.Get(mc.IssuerBusinessID)
	if bizEnt == nil || !bizEnt.Alive {
		return
	}
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, comps, modern.CompFirm)
	if !okF || fc.PublicMarketID != marketID {
		return
	}
	var actorMillis int64
	for _, relID := range ws.Graph.FindBetween(actorID, marketID, kernel.RelOwns) {
		if rel := ws.Graph.Get(relID); rel != nil {
			m := int64(math.Round(rel.Meta["qty_millis"]))
			if m <= 0 {
				m = int64(math.Round(rel.Meta["qty"])) * 1000
			}
			actorMillis += m
		}
	}
	actorBps := (actorMillis * 10_000) / mc.TotalSharesMillis
	if actorBps < 0 {
		actorBps = 0
	}
	if actorBps > 10_000 {
		actorBps = 10_000
	}
	var otherFixedBps int64
	updated := make([]modern.EquityHolder, 0, len(fc.CapTable)+2)
	foundActor := false
	for _, eh := range fc.CapTable {
		if !eh.Active || eh.Role == modern.EquityRolePublicFloat {
			continue
		}
		if eh.HolderID == actorID {
			foundActor = true
			if actorBps > 0 {
				eh.EquityBps = actorBps
				updated = append(updated, eh)
			}
			continue
		}
		otherFixedBps += eh.EquityBps
		updated = append(updated, eh)
	}
	if !foundActor && actorBps > 0 {
		role := modern.EquityRoleAngel
		if mc.FounderID == actorID {
			role = modern.EquityRoleFounder
		}
		updated = append(updated, modern.EquityHolder{
			HolderID:   actorID,
			Role:       role,
			EquityBps:  actorBps,
			Active:     true,
			HolderKind: modern.HolderKindPerson,
		})
	}
	if actorBps+otherFixedBps > 10_000 {
		actorBps = max(0, 10_000-otherFixedBps)
		for i := range updated {
			if updated[i].HolderID == actorID {
				updated[i].EquityBps = actorBps
			}
		}
	}
	publicFloatBps := 10_000 - actorBps - otherFixedBps
	if publicFloatBps > 0 {
		updated = append(updated, modern.EquityHolder{
			HolderID:  0,
			Role:      modern.EquityRolePublicFloat,
			EquityBps: publicFloatBps,
			Active:    true,
		})
	}
	fc.CapTable = updated
	_ = kernel.SetComponent(bizEnt, comps, modern.CompFirm, fc)
}

// --- 1. BuyAsset (supports whole Qty or fractional Millis where 1000 == 1.000 share) ---

type BuyAssetPayload struct {
	MarketID         kernel.EntityID `json:"market_id"`
	Qty              int64           `json:"qty"`
	Millis           int64           `json:"millis,omitempty"`              // optional fractional share units (1000 = 1 share)
	AutoInvestFeeBps int             `json:"auto_invest_fee_bps,omitempty"` // optional robo-advisor execution fee in bps (0..500)
}

type buyAssetPlan struct {
	ActorID  kernel.EntityID
	MarketID kernel.EntityID
	Millis   int64
	Cost     kernel.Amount
	RoboFee  kernel.Amount
	Currency kernel.ResourceID
	ResCcy   kernel.ResourceID
	DepthUSD kernel.Amount
	FlowUSD  kernel.Amount
}

type buyAssetHandler struct{ eng *Engine }

func (h *buyAssetHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p BuyAssetPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.requireAdultFreeActor(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if !modern.CanAccessFormalBanking(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.formal_bank_required",
			Status: wire.ActionStatusPrereq,
			Detail: "formal bank account required for brokerage equity purchases",
		}
	}
	millis := p.Millis
	if millis <= 0 {
		millis = p.Qty * 1000
	}
	if millis <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: share quantity must be > 0", ErrInvalidCommand)
	}
	if p.AutoInvestFeeBps < 0 || p.AutoInvestFeeBps > 500 {
		return ActionPlan{}, fmt.Errorf("%w: auto_invest_fee_bps must be between 0 and 500", ErrInvalidCommand)
	}
	mEnt := state.Entities.Get(p.MarketID)
	if mEnt == nil || !mEnt.Alive || mEnt.Kind != kernel.KindMarket {
		return ActionPlan{}, fmt.Errorf("%w: unknown market %d", ErrInvalidCommand, p.MarketID)
	}
	mc, ok, _ := kernel.GetComponent[modern.MarketComponent](mEnt, h.eng.Components, modern.CompMarket)
	if !ok || mc.Price <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: invalid market component", ErrInvalidCommand)
	}
	baseCost, err := kernel.MulDiv(mc.Price, millis, 1000)
	if err != nil || baseCost <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: order value below minimum unit", ErrInvalidCommand)
	}
	fx := state.Ledger.FXRates[mc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	flowUSD := kernel.Amount(math.Round(float64(baseCost) / fx))
	depth := mc.MarketDepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	// Symmetric linear+quadratic slippage based on cumulative tick order flow vs market depth (E-P0-2).
	slipBps := 10_000 + computeEquitySlippageBps(mc.TickSignedFlowUSD, flowUSD, depth, true)
	totalCost, err := kernel.MulDiv(baseCost, slipBps, 10_000)
	if err != nil {
		return ActionPlan{}, err
	}
	var roboFee kernel.Amount
	if p.AutoInvestFeeBps > 0 {
		if feeAmt, fErr := kernel.MulDiv(totalCost, int64(p.AutoInvestFeeBps), 10_000); fErr == nil {
			roboFee = max(feeAmt, 1)
		}
	}
	totalDebit := totalCost + roboFee
	if !canAffordWithAutoFX(state, actor.ID, mc.Currency, cc.Currency, totalDebit) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: totalDebit,
			RequiredCcy:   mc.Currency,
			Detail:        "insufficient funds for equity purchase",
		}
	}

	balBefore := state.Ledger.Balance(actor.ID, mc.Currency)
	return ActionPlan{
		CommandType: CmdBuyAsset,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(mc.Currency))}),
				Before: h.eng.FormatDisplayMoney(balBefore, mc.Currency),
				After:  h.eng.FormatDisplayMoney(balBefore-totalDebit, mc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(totalDebit, mc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.shares", nil),
				Before: "0",
				After:  fmt.Sprintf("%.3f", float64(millis)/1000.0),
				Delta:  fmt.Sprintf("+%.3f", float64(millis)/1000.0),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: buyAssetPlan{
			ActorID:  actor.ID,
			MarketID: mEnt.ID,
			Millis:   millis,
			Cost:     totalCost,
			RoboFee:  roboFee,
			Currency: mc.Currency,
			ResCcy:   cc.Currency,
			DepthUSD: city.MonthlyDepthUSD,
			FlowUSD:  flowUSD,
		},
	}, nil
}

func (h *buyAssetHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(buyAssetPlan)
	if !ok {
		return fmt.Errorf("%w: invalid buy_asset plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, h.eng.CapPoolID, p.Currency, p.ResCcy, p.Cost, depth, "market:buy"); err != nil {
		return err
	}
	if p.RoboFee > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, h.eng.CapPoolID, p.Currency, p.ResCcy, p.RoboFee, depth, "market:auto_invest_fee"); err != nil {
			return err
		}
	}
	mEnt := ws.Entities.Get(p.MarketID)
	mc, _, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket)
	mc.TickSignedFlowUSD += p.FlowUSD
	if err := kernel.SetComponent(mEnt, ctx.Components, modern.CompMarket, mc); err != nil {
		return err
	}

	// v1.4.0 Wash-sale check: disallow recent loss within 30d window and shift into new lot's cost basis.
	var washDisallowed kernel.Amount
	if actorEnt := ws.Entities.Get(p.ActorID); actorEnt != nil {
		if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actorEnt, ctx.Components, modern.CompPerson); okP && pc.TaxLedger != nil {
			washDisallowed = modern.ApplyWashSaleOnBuy(pc.TaxLedger, ws.Clock.Tick, p.Currency, p.MarketID, p.Cost)
			if washDisallowed > 0 {
				_ = kernel.SetComponent(actorEnt, ctx.Components, modern.CompPerson, pc)
				ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.wash_sale_applied", map[string]kernel.ParamValue{
					"Market": kernel.EntityParam(p.MarketID),
					"Amount": kernel.MoneyValParam(washDisallowed, p.Currency),
				}), nil)
			}
		}
	}

	existing := ws.Graph.FindBetween(p.ActorID, p.MarketID, kernel.RelOwns)
	if len(existing) > 0 {
		rel := ws.Graph.Get(existing[0])
		if rel.Meta == nil {
			rel.Meta = make(map[string]float64)
		}
		prevMillis := rel.Meta["qty_millis"]
		if prevMillis <= 0 {
			prevMillis = rel.Meta["qty"] * 1000
		}
		prevAcq := rel.Meta["acquired_tick"]
		if prevAcq <= 0 && prevMillis > 0 {
			prevAcq = float64(rel.CreatedAt)
		}
		nextMillis := prevMillis + float64(p.Millis)
		if nextMillis > 0 {
			rel.Meta["acquired_tick"] = (prevAcq*prevMillis + float64(ws.Clock.Tick)*float64(p.Millis)) / nextMillis
		}
		rel.Meta["qty_millis"] = nextMillis
		rel.Meta["qty"] = math.Floor(nextMillis / 1000.0)
		rel.Meta["cost_basis"] += float64(p.Cost + washDisallowed)
		rel.Meta["last_buy_tick"] = float64(ws.Clock.Tick)
	} else {
		ws.Graph.Add(kernel.Relation{
			From: p.ActorID,
			To:   p.MarketID,
			Kind: kernel.RelOwns,
			Meta: map[string]float64{
				"qty_millis":    float64(p.Millis),
				"qty":           math.Floor(float64(p.Millis) / 1000.0),
				"cost_basis":    float64(p.Cost + washDisallowed),
				"acquired_tick": float64(ws.Clock.Tick),
				"last_buy_tick": float64(ws.Clock.Tick),
			},
			CreatedAt: ws.Clock.Tick,
		})
	}
	syncPublicFirmCapTableOnShareTrade(ws, ctx.Components, p.ActorID, p.MarketID, mc)
	ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.equity_trade", map[string]kernel.ParamValue{
		"Market": kernel.EntityParam(p.MarketID),
		"Qty":    kernel.StrParam(fmt.Sprintf("+%.2f", float64(p.Millis)/1000.0)),
	}), nil)
	return nil
}

// --- 2. SellAsset (with Capital Gains Tax withholding to tax-residency Treasury) ---

type SellAssetPayload struct {
	MarketID         kernel.EntityID `json:"market_id"`
	Qty              int64           `json:"qty"`
	Millis           int64           `json:"millis,omitempty"`
	AutoInvestFeeBps int             `json:"auto_invest_fee_bps,omitempty"` // optional robo-advisor execution fee in bps (0..500)
}

type sellAssetPlan struct {
	ActorID            kernel.EntityID
	MarketID           kernel.EntityID
	RelID              kernel.RelationID
	Millis             int64
	PrevMillis         int64
	GrossProceeds      kernel.Amount
	CostBasisPortion   kernel.Amount
	FlowUSD            kernel.Amount
	CapGainsTax        kernel.Amount
	HostCapGainsTax    kernel.Amount
	USCapGainsResidual kernel.Amount
	RoboFee            kernel.Amount
	Currency           kernel.ResourceID
	TreasuryID         kernel.EntityID
	USTreasuryID       kernel.EntityID
}

type sellAssetHandler struct{ eng *Engine }

func (h *sellAssetHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SellAssetPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	millis := p.Millis
	if millis <= 0 {
		millis = p.Qty * 1000
	}
	if millis <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: sell quantity must be > 0", ErrInvalidCommand)
	}
	if p.AutoInvestFeeBps < 0 || p.AutoInvestFeeBps > 500 {
		return ActionPlan{}, fmt.Errorf("%w: auto_invest_fee_bps must be between 0 and 500", ErrInvalidCommand)
	}
	rels := state.Graph.FindBetween(actor.ID, p.MarketID, kernel.RelOwns)
	if len(rels) == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.holding", Detail: "no holdings in market"}
	}
	rel := state.Graph.Get(rels[0])
	if rel.Meta["frozen_by"] > 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Asset frozen by sanctions",
			PrereqTextRU: "Актив заморожен санкциями",
			Detail:       "sanctions_asset_frozen",
		}
	}
	ownedMillis := int64(math.Round(rel.Meta["qty_millis"]))
	if ownedMillis <= 0 {
		ownedMillis = int64(math.Round(rel.Meta["qty"])) * 1000
	}
	if millis > ownedMillis {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot sell more shares than owned"}
	}
	mEnt := state.Entities.Get(p.MarketID)
	mc, ok, _ := kernel.GetComponent[modern.MarketComponent](mEnt, h.eng.Components, modern.CompMarket)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: invalid market", ErrInvalidCommand)
	}
	if mc.IsCompanyListing && mc.FounderID == actor.ID && state.Clock.Tick < mc.FounderLockupUntil {
		left := int(mc.FounderLockupUntil - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: left,
			PrereqTextEN:   fmt.Sprintf("IPO lockup (%dm left)", left),
			PrereqTextRU:   fmt.Sprintf("IPO локап (%d мес.)", left),
			Detail:         "ipo_lockup",
		}
	}
	baseGross, err := kernel.MulDiv(mc.Price, millis, 1000)
	if err != nil || baseGross <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: proceeds too small", ErrInvalidCommand)
	}
	if err := checkSBLOCCollateralSellGuard(state, h.eng.Components, actor.ID, baseGross, mc.Currency); err != nil {
		return ActionPlan{}, err
	}
	fxSell := state.Ledger.FXRates[mc.Currency]
	if fxSell <= 0 {
		fxSell = 1.0
	}
	flowUSD := kernel.Amount(math.Round(float64(baseGross) / fxSell))
	sellSlipBps := computeEquitySlippageBps(mc.TickSignedFlowUSD, flowUSD, mc.MarketDepthUSD, false)
	gross, err := kernel.MulDiv(baseGross, 10_000-sellSlipBps, 10_000)
	if err != nil || gross <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: proceeds too small", ErrInvalidCommand)
	}

	// Capital gains tax on realized profit honoring tax-residency EqCGTExemptMonths, CapitalTaxLedger loss offsets, & US CBT FTC residual.
	costBasisPortion := kernel.Amount(math.Round(rel.Meta["cost_basis"] * (float64(millis) / float64(ownedMillis))))
	capTax, hostCapTax, treasuryID, usResidual, usTreasuryID := previewEquitySaleCapGainsTax(
		state, h.eng.Components, pc, pc.TaxLedger, mc, rel, gross, costBasisPortion,
	)

	var roboFee kernel.Amount
	if p.AutoInvestFeeBps > 0 && gross > capTax {
		if feeAmt, fErr := kernel.MulDiv(gross, int64(p.AutoInvestFeeBps), 10_000); fErr == nil {
			roboFee = min(max(feeAmt, 1), gross-capTax)
		}
	}
	net := gross - capTax - roboFee
	balBefore := state.Ledger.Balance(actor.ID, mc.Currency)
	return ActionPlan{
		CommandType: CmdSellAsset,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(mc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, mc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore+net, mc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(net, mc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: sellAssetPlan{
			ActorID:            actor.ID,
			MarketID:           p.MarketID,
			RelID:              rels[0],
			Millis:             millis,
			PrevMillis:         ownedMillis,
			GrossProceeds:      gross,
			CostBasisPortion:   costBasisPortion,
			FlowUSD:            flowUSD,
			CapGainsTax:        capTax,
			HostCapGainsTax:    hostCapTax,
			USCapGainsResidual: usResidual,
			RoboFee:            roboFee,
			Currency:           mc.Currency,
			TreasuryID:         treasuryID,
			USTreasuryID:       usTreasuryID,
		},
	}, nil
}

func (h *sellAssetHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sellAssetPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sell_asset plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.Transfer(ws.Clock.Tick, h.eng.CapPoolID, p.ActorID, p.Currency, p.GrossProceeds, "market:sell", true); err != nil {
		return err
	}
	if p.HostCapGainsTax > 0 && p.TreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.HostCapGainsTax, "tax:cap_gains", false); err != nil {
			return err
		}
	}
	if p.USCapGainsResidual > 0 && p.USTreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.USTreasuryID, p.Currency, p.USCapGainsResidual, "tax:us_cbt_cap_gains", false); err != nil {
			return err
		}
	}
	if p.RoboFee > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, h.eng.CapPoolID, p.Currency, p.RoboFee, "market:auto_invest_fee", false); err != nil {
			return err
		}
	}
	// v1.4.0 Book realized capital gain/loss on PersonComponent.TaxLedger.
	if actorEnt := ws.Entities.Get(p.ActorID); actorEnt != nil {
		if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actorEnt, ctx.Components, modern.CompPerson); okP {
			modern.BookCapitalGainOrLoss(&pc.TaxLedger, ws.Clock.Year(ws.Clock.Tick), ws.Clock.Tick, p.Currency, p.MarketID, p.GrossProceeds, p.CostBasisPortion)
			_ = kernel.SetComponent(actorEnt, ctx.Components, modern.CompPerson, pc)
		}
	}
	if mEnt := ws.Entities.Get(p.MarketID); mEnt != nil {
		if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket); okM {
			mc.TickSignedFlowUSD -= p.FlowUSD
			if err := kernel.SetComponent(mEnt, ctx.Components, modern.CompMarket, mc); err != nil {
				return err
			}
		}
	}
	rem := p.PrevMillis - p.Millis
	if rem <= 0 {
		ws.Graph.Remove(p.RelID)
	} else {
		rel := ws.Graph.Get(p.RelID)
		ratio := float64(rem) / float64(p.PrevMillis)
		rel.Meta["qty_millis"] = float64(rem)
		rel.Meta["qty"] = math.Floor(float64(rem) / 1000.0)
		rel.Meta["cost_basis"] *= ratio
	}
	if mEnt := ws.Entities.Get(p.MarketID); mEnt != nil {
		if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket); okM {
			syncPublicFirmCapTableOnShareTrade(ws, ctx.Components, p.ActorID, p.MarketID, mc)
		}
	}
	ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.equity_trade", map[string]kernel.ParamValue{
		"Market": kernel.EntityParam(p.MarketID),
		"Qty":    kernel.StrParam(fmt.Sprintf("-%.2f", float64(p.Millis)/1000.0)),
	}), nil)
	return nil
}

// ComputeMaxSellableAssetMillis computes the maximum sellable share millis for actorID in marketID,
// clamping against IPO founder share lockup and active SBLOC 50% LTV collateral floors.
func ComputeMaxSellableAssetMillis(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actorID kernel.EntityID,
	marketID kernel.EntityID,
) (maxMillis int64, lockReason string, lockMonths int) {
	if ws == nil || comps == nil || ws.Graph == nil || actorID == 0 || marketID == 0 {
		return 0, "", 0
	}
	rels := ws.Graph.FindBetween(actorID, marketID, kernel.RelOwns)
	if len(rels) == 0 {
		return 0, "", 0
	}
	var ownedMillis int64
	for _, rid := range rels {
		rel := ws.Graph.Get(rid)
		if rel == nil {
			continue
		}
		m := int64(math.Round(rel.Meta["qty_millis"]))
		if m <= 0 {
			m = int64(math.Round(rel.Meta["qty"])) * 1000
		}
		ownedMillis += m
	}
	if ownedMillis <= 0 {
		return 0, "", 0
	}
	mEnt := ws.Entities.Get(marketID)
	if mEnt == nil || !mEnt.Alive || mEnt.Kind != kernel.KindMarket {
		return 0, "", 0
	}
	mc, ok, _ := kernel.GetComponent[modern.MarketComponent](mEnt, comps, modern.CompMarket)
	if !ok || mc.Price <= 0 {
		return 0, "", 0
	}
	if mc.IsCompanyListing && mc.FounderID == actorID && ws.Clock.Tick < mc.FounderLockupUntil {
		return 0, "ipo_lockup", int(mc.FounderLockupUntil - ws.Clock.Tick)
	}
	maxMillis = ownedMillis
	for _, lid := range modern.SortedLoanIDsForActor(ws, actorID) {
		lEnt := ws.Entities.Get(lid)
		if lEnt == nil || !lEnt.Alive {
			continue
		}
		lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, comps, modern.CompLoan)
		if !okL || lc.LoanKind != modern.LoanKindSBLOC || lc.RemainingPrincipal <= 0 {
			continue
		}
		collatLocal, _, _ := modern.ComputeEligibleSBLOCCollateral(ws, comps, actorID, lc.Currency)
		minRequired := kernel.Amount(math.Ceil(float64(lc.RemainingPrincipal) / modern.SBLOCMaxDrawLTV))
		excessLoanCcy := collatLocal - minRequired
		if excessLoanCcy <= 0 {
			return 0, "sbloc_collateral", 0
		}
		excessAssetCcy := modern.ConvertCurrencyFX(ws, excessLoanCcy, lc.Currency, mc.Currency)
		if excessAssetCcy <= 0 {
			return 0, "sbloc_collateral", 0
		}
		allowedMillis, mErr := kernel.MulDiv(excessAssetCcy, 1000, int64(mc.Price))
		if mErr != nil || allowedMillis <= 0 {
			return 0, "sbloc_collateral", 0
		}
		if int64(allowedMillis) < maxMillis {
			maxMillis = int64(allowedMillis)
			lockReason = "sbloc_collateral"
		}
	}
	for steps := 0; steps < 8 && maxMillis > 0; steps++ {
		gross, gErr := kernel.MulDiv(mc.Price, maxMillis, 1000)
		if gErr != nil || gross <= 0 {
			maxMillis = 0
			break
		}
		if err := checkSBLOCCollateralSellGuard(ws, comps, actorID, gross, mc.Currency); err == nil {
			break
		}
		lockReason = "sbloc_collateral"
		maxMillis--
	}
	if maxMillis == 0 && lockReason == "" {
		lockReason = "sbloc_collateral"
	}
	return maxMillis, lockReason, 0
}

// SellAllAssetsPayload liquidates all unlocked equity holdings (optionally restricted to SectorID and Percent) above SBLOC floors.
type SellAllAssetsPayload struct {
	SectorID string `json:"sector_id,omitempty"`
	Percent  int    `json:"percent,omitempty"` // 0 or 100 => 100% (sell all); 1..99 => proportional share of each eligible holding
}

type sellAllAssetLeg struct {
	MarketID           kernel.EntityID
	RelID              kernel.RelationID
	Millis             int64
	PrevMillis         int64
	GrossProceeds      kernel.Amount
	CostBasisPortion   kernel.Amount
	FlowUSD            kernel.Amount
	HostCapGainsTax    kernel.Amount
	USCapGainsResidual kernel.Amount
	Currency           kernel.ResourceID
	TreasuryID         kernel.EntityID
	USTreasuryID       kernel.EntityID
}

type sellAllAssetsPlan struct {
	ActorID kernel.EntityID
	Legs    []sellAllAssetLeg
}

type sellAllAssetsHandler struct{ eng *Engine }

func (h *sellAllAssetsHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SellAllAssetsPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	if p.Percent < 0 || p.Percent > 100 {
		return ActionPlan{}, fmt.Errorf("%w: percent must be between 0 and 100", ErrInvalidCommand)
	}
	pct := p.Percent
	if pct == 0 {
		pct = 100
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}

	type sblocHeadroom struct {
		loanID    kernel.EntityID
		currency  kernel.ResourceID
		principal kernel.Amount
		remExcess kernel.Amount
	}
	var sblocs []sblocHeadroom
	for _, lid := range modern.SortedLoanIDsForActor(state, actor.ID) {
		lEnt := state.Entities.Get(lid)
		if lEnt == nil || !lEnt.Alive {
			continue
		}
		lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan)
		if !okL || lc.LoanKind != modern.LoanKindSBLOC || lc.RemainingPrincipal <= 0 {
			continue
		}
		collatLocal, _, _ := modern.ComputeEligibleSBLOCCollateral(state, h.eng.Components, actor.ID, lc.Currency)
		minRequired := kernel.Amount(math.Ceil(float64(lc.RemainingPrincipal) / modern.SBLOCMaxDrawLTV))
		sblocs = append(sblocs, sblocHeadroom{
			loanID:    lid,
			currency:  lc.Currency,
			principal: lc.RemainingPrincipal,
			remExcess: max(0, collatLocal-minRequired),
		})
	}

	var legs []sellAllAssetLeg
	netByCcy := make(map[kernel.ResourceID]kernel.Amount)
	grossByCcy := make(map[kernel.ResourceID]kernel.Amount)
	taxByCcy := make(map[kernel.ResourceID]kernel.Amount)
	var ipoLockCount, sblocLockCount int
	var maxIPOLeft int

	for _, mid := range state.Entities.ByKind(kernel.KindMarket) {
		mEnt := state.Entities.Get(mid)
		if mEnt == nil || !mEnt.Alive {
			continue
		}
		mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, h.eng.Components, modern.CompMarket)
		if !okM || mc.Price <= 0 {
			continue
		}
		if p.SectorID != "" && mc.SectorID != p.SectorID {
			continue
		}
		rels := state.Graph.FindBetween(actor.ID, mid, kernel.RelOwns)
		if len(rels) == 0 {
			continue
		}
		rel := state.Graph.Get(rels[0])
		if rel == nil || rel.Meta["frozen_by"] > 0 {
			continue
		}
		ownedMillis := int64(math.Round(rel.Meta["qty_millis"]))
		if ownedMillis <= 0 {
			ownedMillis = int64(math.Round(rel.Meta["qty"])) * 1000
		}
		if ownedMillis <= 0 {
			continue
		}
		if mc.IsCompanyListing && mc.FounderID == actor.ID && state.Clock.Tick < mc.FounderLockupUntil {
			ipoLockCount++
			if rem := int(mc.FounderLockupUntil - state.Clock.Tick); rem > maxIPOLeft {
				maxIPOLeft = rem
			}
			continue
		}

		sellMillis := ownedMillis
		if pct < 100 {
			sellMillis = (ownedMillis * int64(pct)) / 100
			if sellMillis < 1 {
				sellMillis = 1
			}
			if sellMillis > ownedMillis {
				sellMillis = ownedMillis
			}
		}
		for _, sb := range sblocs {
			if sb.remExcess <= 0 {
				sellMillis = 0
				sblocLockCount++
				break
			}
			availAssetCcy := modern.ConvertCurrencyFX(state, sb.remExcess, sb.currency, mc.Currency)
			allowedMillis, mErr := kernel.MulDiv(availAssetCcy, 1000, int64(mc.Price))
			if mErr != nil || allowedMillis <= 0 {
				sellMillis = 0
				sblocLockCount++
				break
			}
			if int64(allowedMillis) < sellMillis {
				sellMillis = int64(allowedMillis)
				sblocLockCount++
			}
		}
		if sellMillis <= 0 {
			continue
		}
		baseGross, gErr := kernel.MulDiv(mc.Price, sellMillis, 1000)
		if gErr != nil || baseGross <= 0 {
			continue
		}
		for i := range sblocs {
			deduct := modern.ConvertCurrencyFX(state, baseGross, mc.Currency, sblocs[i].currency)
			sblocs[i].remExcess = max(0, sblocs[i].remExcess-deduct)
		}
		fxSell := state.Ledger.FXRates[mc.Currency]
		if fxSell <= 0 {
			fxSell = 1.0
		}
		flowUSD := kernel.Amount(math.Round(float64(baseGross) / fxSell))
		sellSlipBps := computeEquitySlippageBps(mc.TickSignedFlowUSD, flowUSD, mc.MarketDepthUSD, false)
		gross, gErr2 := kernel.MulDiv(baseGross, 10_000-sellSlipBps, 10_000)
		if gErr2 != nil || gross <= 0 {
			continue
		}

		var hostCapTax, usResidual kernel.Amount
		var treasuryID, usTreasuryID kernel.EntityID
		prevCostBasis := kernel.Amount(math.Round(rel.Meta["cost_basis"]))
		var costBasisPortion kernel.Amount
		if prevCostBasis > 0 {
			if cbp, cbErr := kernel.MulDiv(prevCostBasis, sellMillis, ownedMillis); cbErr == nil {
				costBasisPortion = cbp
			} else {
				costBasisPortion = kernel.Amount(math.Round(rel.Meta["cost_basis"] * (float64(sellMillis) / float64(ownedMillis))))
			}
		}
		legs = append(legs, sellAllAssetLeg{
			MarketID:           mid,
			RelID:              rels[0],
			Millis:             sellMillis,
			PrevMillis:         ownedMillis,
			GrossProceeds:      gross,
			CostBasisPortion:   costBasisPortion,
			FlowUSD:            flowUSD,
			HostCapGainsTax:    hostCapTax,
			USCapGainsResidual: usResidual,
			Currency:           mc.Currency,
			TreasuryID:         treasuryID,
			USTreasuryID:       usTreasuryID,
		})
	}

	// V32-SIM-14: Align capital-gains loss netting in sell_all_assets with sell_asset:
	// seed per-currency loss offsets from pc.TaxLedger plus losing legs in the same batch before taxing winners.
	availLossByCcy := make(map[kernel.ResourceID]kernel.Amount)
	if pc.TaxLedger != nil {
		for ccy, v := range pc.TaxLedger.YTDRealizedLoss {
			availLossByCcy[ccy] += v
		}
		for ccy, v := range pc.TaxLedger.LossCarryforward {
			availLossByCcy[ccy] += v
		}
	}
	for _, leg := range legs {
		if leg.GrossProceeds < leg.CostBasisPortion {
			availLossByCcy[leg.Currency] += leg.CostBasisPortion - leg.GrossProceeds
		}
	}
	for i := range legs {
		leg := &legs[i]
		var capTax kernel.Amount
		if leg.GrossProceeds > leg.CostBasisPortion {
			gain := leg.GrossProceeds - leg.CostBasisPortion
			if lossOff := availLossByCcy[leg.Currency]; lossOff > 0 {
				if lossOff >= gain {
					availLossByCcy[leg.Currency] -= gain
					gain = 0
				} else {
					gain -= lossOff
					availLossByCcy[leg.Currency] = 0
				}
			}
			if gain > 0 {
				mEnt := state.Entities.Get(leg.MarketID)
				mc, _, _ := kernel.GetComponent[modern.MarketComponent](mEnt, h.eng.Components, modern.CompMarket)
				rel := state.Graph.Get(leg.RelID)
				var acqTick float64
				if rel != nil {
					acqTick = rel.Meta["acquired_tick"]
					if acqTick <= 0 {
						acqTick = float64(rel.CreatedAt)
					}
				}
				heldMonths := max(int(state.Clock.Tick)-int(math.Round(acqTick)), 0)
				hostCapTax, treasuryID, usResidual, usTreasuryID := modern.ComputeCapitalGainsTaxSplitWithHolding(state, h.eng.Components, pc, mc.CountryID, gain, heldMonths, false)
				capTax = hostCapTax + usResidual
				if capTax > leg.GrossProceeds {
					capTax = leg.GrossProceeds
					hostCapTax = min(hostCapTax, capTax)
					usResidual = capTax - hostCapTax
				}
				leg.HostCapGainsTax = hostCapTax
				leg.USCapGainsResidual = usResidual
				leg.TreasuryID = treasuryID
				leg.USTreasuryID = usTreasuryID
			}
		}
		net := leg.GrossProceeds - capTax
		netByCcy[leg.Currency] += net
		grossByCcy[leg.Currency] += leg.GrossProceeds
		taxByCcy[leg.Currency] += capTax
	}

	if len(legs) == 0 {
		if ipoLockCount > 0 && sblocLockCount == 0 {
			return ActionPlan{}, &ActionBlockedError{
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: maxIPOLeft,
				PrereqTextEN:   fmt.Sprintf("IPO lockup (%dm left)", maxIPOLeft),
				PrereqTextRU:   fmt.Sprintf("IPO локап (%d мес.)", maxIPOLeft),
				Detail:         "ipo_lockup",
			}
		}
		if sblocLockCount > 0 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "SBLOC collateral",
				PrereqTextRU: "Залог портфеля",
				Detail:       "sbloc_collateral_locked",
			}
		}
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Holding",
			PrereqTextRU: "Актив",
			Detail:       "no holdings in market",
		}
	}

	ccys := make([]kernel.ResourceID, 0, len(netByCcy))
	for ccy := range netByCcy {
		ccys = append(ccys, ccy)
	}
	slices.Sort(ccys)
	deltas := make([]PlanDelta, 0, len(ccys)*2)
	for _, ccy := range ccys {
		balBefore := state.Ledger.Balance(actor.ID, ccy)
		net := netByCcy[ccy]
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(ccy))}),
			Before: h.eng.FormatDisplayMoney(balBefore, ccy),
			After:  h.eng.FormatDisplayMoney(balBefore+net, ccy),
			Delta:  "+" + h.eng.FormatDisplayMoney(net, ccy),
		})
		if tax := taxByCcy[ccy]; tax > 0 {
			deltas = append(deltas, PlanDelta{
				Label:  kernel.NewTextRef("modern.delta.cap_gains_tax", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(ccy))}),
				Before: h.eng.FormatDisplayMoney(grossByCcy[ccy], ccy),
				After:  h.eng.FormatDisplayMoney(net, ccy),
				Delta:  "-" + h.eng.FormatDisplayMoney(tax, ccy),
			})
		}
	}
	return ActionPlan{
		CommandType:      CmdSellAllAssets,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData:     sellAllAssetsPlan{ActorID: actor.ID, Legs: legs},
	}, nil
}

func (h *sellAllAssetsHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sellAllAssetsPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sell_all_assets plan", ErrInvalidCommand)
	}
	ws := ctx.State
	// Process losing legs before winning legs so TaxLedger books intra-batch losses prior to gains (V32-SIM-14).
	orderedLegs := slices.Clone(p.Legs)
	slices.SortStableFunc(orderedLegs, func(a, b sellAllAssetLeg) int {
		aLoss := a.GrossProceeds < a.CostBasisPortion
		bLoss := b.GrossProceeds < b.CostBasisPortion
		if aLoss == bLoss {
			return 0
		}
		if aLoss {
			return -1
		}
		return 1
	})
	for _, leg := range orderedLegs {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, h.eng.CapPoolID, p.ActorID, leg.Currency, leg.GrossProceeds, "market:sell_all", true); err != nil {
			return err
		}
		if leg.HostCapGainsTax > 0 && leg.TreasuryID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, leg.TreasuryID, leg.Currency, leg.HostCapGainsTax, "tax:cap_gains", false); err != nil {
				return err
			}
		}
		if leg.USCapGainsResidual > 0 && leg.USTreasuryID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, leg.USTreasuryID, leg.Currency, leg.USCapGainsResidual, "tax:us_cbt_cap_gains", false); err != nil {
				return err
			}
		}
		if actorEnt := ws.Entities.Get(p.ActorID); actorEnt != nil {
			if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actorEnt, ctx.Components, modern.CompPerson); okP {
				modern.BookCapitalGainOrLoss(&pc.TaxLedger, ws.Clock.Year(ws.Clock.Tick), ws.Clock.Tick, leg.Currency, leg.MarketID, leg.GrossProceeds, leg.CostBasisPortion)
				_ = kernel.SetComponent(actorEnt, ctx.Components, modern.CompPerson, pc)
			}
		}
		if mEnt := ws.Entities.Get(leg.MarketID); mEnt != nil {
			if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket); okM {
				mc.TickSignedFlowUSD -= leg.FlowUSD
				if err := kernel.SetComponent(mEnt, ctx.Components, modern.CompMarket, mc); err != nil {
					return err
				}
			}
		}
		rem := leg.PrevMillis - leg.Millis
		if rem <= 0 {
			ws.Graph.Remove(leg.RelID)
		} else if rel := ws.Graph.Get(leg.RelID); rel != nil {
			rel.Meta["qty_millis"] = float64(rem)
			rel.Meta["qty"] = math.Floor(float64(rem) / 1000.0)
			rel.Meta["cost_basis"] = math.Max(0, rel.Meta["cost_basis"]-float64(leg.CostBasisPortion))
		}
		if mEnt := ws.Entities.Get(leg.MarketID); mEnt != nil {
			if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket); okM {
				syncPublicFirmCapTableOnShareTrade(ws, ctx.Components, p.ActorID, leg.MarketID, mc)
			}
		}
		ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.equity_trade", map[string]kernel.ParamValue{
			"Market": kernel.EntityParam(leg.MarketID),
			"Qty":    kernel.StrParam(fmt.Sprintf("-%.2f", float64(leg.Millis)/1000.0)),
		}), nil)
	}
	return nil
}
