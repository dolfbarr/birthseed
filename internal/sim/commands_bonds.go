package sim

import (
	"encoding/json"
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// --- 3. BuyBond / SellBond (Sovereign Bonds yielding local policy_rate) ---

type BuyBondPayload struct {
	CountryID        kernel.EntityID `json:"country_id"`
	Principal        kernel.Amount   `json:"principal"`
	TenorMonths      int             `json:"tenor_months,omitempty"`        // 24, 60 (default), or 120
	InflationLinked  bool            `json:"inflation_linked,omitempty"`    // v2.18.0 H2: TIPS / Linker principal CPI indexing
	AutoInvestFeeBps int             `json:"auto_invest_fee_bps,omitempty"` // optional robo-advisor execution fee in bps (0..500)
}

type buyBondPlan struct {
	ActorID         kernel.EntityID
	CountryID       kernel.EntityID
	TreasuryID      kernel.EntityID
	Currency        kernel.ResourceID
	ResCcy          kernel.ResourceID
	Principal       kernel.Amount
	RoboFee         kernel.Amount
	TenorMonths     int
	YieldRate       float64
	DepthUSD        kernel.Amount
	InflationLinked bool
	BaseCPI         float64
}

type buyBondHandler struct{ eng *Engine }

func (h *buyBondHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p BuyBondPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.Principal <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: bond principal must be > 0", ErrInvalidCommand)
	}
	if p.AutoInvestFeeBps < 0 || p.AutoInvestFeeBps > 500 {
		return ActionPlan{}, fmt.Errorf("%w: auto_invest_fee_bps must be between 0 and 500", ErrInvalidCommand)
	}
	actor, pc, city, resCC, err := h.eng.requireAdultFreeActor(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if !modern.CanAccessFormalBanking(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.formal_bank_required",
			Status: wire.ActionStatusPrereq,
			Detail: "formal bank account required to purchase sovereign bonds",
		}
	}
	// V32-SIM-13: Default country_id: 0 to active residence country (matching open_cd).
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
		return ActionPlan{}, fmt.Errorf("%w: country lacks treasury", ErrInvalidCommand)
	}
	var roboFee kernel.Amount
	if p.AutoInvestFeeBps > 0 {
		if feeAmt, fErr := kernel.MulDiv(p.Principal, int64(p.AutoInvestFeeBps), 10_000); fErr == nil {
			roboFee = max(feeAmt, 1)
		}
	}
	totalDebit := p.Principal + roboFee
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, resCC.Currency, totalDebit) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: totalDebit,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for sovereign bond",
		}
	}
	tenor := modern.NormalizeBondTenor(p.TenorMonths)
	couponRate := modern.LiveSovereignBondYield(state, h.eng.Components, cEnt.ID, tenor)
	if p.InflationLinked {
		// TIPS/Linkers trade at real yield (nominal yield minus target/live inflation, floored at 0.5%).
		infl := cEnt.BaseStats["modern:stat:inflation"]
		if infl <= 0 {
			infl = cc.TargetInflation
		}
		couponRate = clampFloat(couponRate-infl, 0.005, 0.08)
	}
	baseCPI := cc.CPIIndex
	if baseCPI <= 0 {
		baseCPI = 1.0
	}
	return ActionPlan{
		CommandType: CmdBuyBond,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.bond_principal", nil),
			Before: h.eng.FormatDisplayMoney(0, cc.Currency),
			After:  h.eng.FormatDisplayMoney(p.Principal, cc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(p.Principal, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: buyBondPlan{
			ActorID:         actor.ID,
			CountryID:       cEnt.ID,
			TreasuryID:      cc.TreasuryID,
			Currency:        cc.Currency,
			ResCcy:          resCC.Currency,
			Principal:       p.Principal,
			RoboFee:         roboFee,
			TenorMonths:     tenor,
			YieldRate:       couponRate,
			DepthUSD:        city.MonthlyDepthUSD,
			InflationLinked: p.InflationLinked,
			BaseCPI:         baseCPI,
		},
	}, nil
}

func (h *buyBondHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(buyBondPlan)
	if !ok {
		return fmt.Errorf("%w: invalid buy_bond plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.ResCcy, p.Principal, depth, "bond:buy"); err != nil {
		return err
	}
	if p.RoboFee > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, h.eng.CapPoolID, p.Currency, p.ResCcy, p.RoboFee, depth, "bond:auto_invest_fee"); err != nil {
			return err
		}
	}
	tenor := modern.NormalizeBondTenor(p.TenorMonths)
	defID := "modern:bond:sovereign"
	nameKey := "modern.bond.name"
	if p.InflationLinked {
		defID = "modern:bond:tips"
		nameKey = "modern.bond.tips_name"
	}
	bondEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindItem,
		DefID:     defID,
		NameRef:   kernel.NewTextRef(nameKey, map[string]kernel.ParamValue{"Country": kernel.EntityParam(p.CountryID)}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	if err := kernel.SetComponent(bondEnt, ctx.Components, modern.CompBond, modern.BondHoldingComponent{
		CountryID:         p.CountryID,
		Currency:          p.Currency,
		Principal:         p.Principal,
		YieldRate:         p.YieldRate,
		CouponRate:        p.YieldRate,
		TenorMonths:       tenor,
		IssuedTick:        ws.Clock.Tick,
		MaturityTick:      ws.Clock.Tick + kernel.Tick(tenor),
		PurchaseCost:      p.Principal,
		IsInflationLinked: p.InflationLinked,
		IndexBaseCPI:      p.BaseCPI,
		OriginalPrincipal: p.Principal,
	}); err != nil {
		return err
	}
	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: bondEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.bond_bought", map[string]kernel.ParamValue{
		"Country": kernel.EntityParam(p.CountryID),
	}), nil)
	return nil
}

type SellBondPayload struct {
	BondID kernel.EntityID `json:"bond_id"`
}

type sellBondPlan struct {
	ActorID            kernel.EntityID
	BondID             kernel.EntityID
	CountryID          kernel.EntityID
	TreasuryID         kernel.EntityID
	Currency           kernel.ResourceID
	Principal          kernel.Amount
	GrossProceeds      kernel.Amount
	HostCapGainsTax    kernel.Amount
	USCapGainsResidual kernel.Amount
	TaxTreasuryID      kernel.EntityID
	USTreasuryID       kernel.EntityID
	RelID              kernel.RelationID
}

type sellBondHandler struct{ eng *Engine }

func (h *sellBondHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SellBondPayload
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
	if p.BondID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.select_bond", Detail: "select a sovereign bond to sell"}
	}
	rels := state.Graph.FindBetween(actor.ID, p.BondID, kernel.RelOwns)
	if len(rels) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: bond %d not owned", ErrInvalidCommand, p.BondID)
	}
	bondEnt := state.Entities.Get(p.BondID)
	if bondEnt == nil || !bondEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: bond not active", ErrInvalidCommand)
	}
	bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](bondEnt, h.eng.Components, modern.CompBond)
	if !ok || bc.Principal <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: invalid bond component", ErrInvalidCommand)
	}
	if bc.FrozenByCountryID != 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Bond frozen by sanctions", PrereqTextRU: "Облигация заморожена санкциями", Detail: "sanctions_asset_frozen"}
	}
	cEnt := state.Entities.Get(bc.CountryID)
	cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry)
	if !ok || cc.TreasuryID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: missing issuer treasury", ErrInvalidCommand)
	}
	// V32-SIM-09: Discount inflation-linked TIPS at live real yield rather than nominal sovereign yield.
	liveYield := modern.LiveBondDiscountYield(state, h.eng.Components, bc)
	gross := modern.ComputeBondMarketValue(bc, liveYield, state.Clock.Tick)
	if gross <= 0 {
		gross = bc.Principal
	}
	if bc.MoratoriumUntilTick <= state.Clock.Tick {
		if err := checkSBLOCCollateralSellGuard(state, h.eng.Components, actor.ID, gross, bc.Currency); err != nil {
			return ActionPlan{}, err
		}
	}
	costBasis := bc.PurchaseCost
	if costBasis <= 0 {
		costBasis = bc.Principal
	}
	var capTax, hostCapTax, usResidual kernel.Amount
	var taxTreasuryID, usTreasuryID kernel.EntityID
	if gross > costBasis {
		gain := gross - costBasis
		hostCapTax, taxTreasuryID, usResidual, usTreasuryID = modern.ComputeCapitalGainsTaxSplit(state, h.eng.Components, pc, bc.CountryID, gain)
		capTax = hostCapTax + usResidual
		if capTax > gross {
			capTax = gross
			hostCapTax = min(hostCapTax, capTax)
			usResidual = capTax - hostCapTax
		}
	}
	net := gross - capTax
	balBefore := state.Ledger.Balance(actor.ID, bc.Currency)
	return ActionPlan{
		CommandType: CmdSellBond,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(bc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, bc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore+net, bc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(net, bc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: sellBondPlan{
			ActorID:            actor.ID,
			BondID:             p.BondID,
			CountryID:          bc.CountryID,
			TreasuryID:         cc.TreasuryID,
			Currency:           bc.Currency,
			Principal:          gross,
			GrossProceeds:      gross,
			HostCapGainsTax:    hostCapTax,
			USCapGainsResidual: usResidual,
			TaxTreasuryID:      taxTreasuryID,
			USTreasuryID:       usTreasuryID,
			RelID:              rels[0],
		},
	}, nil
}

func (h *sellBondHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sellBondPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sell_bond plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.Transfer(ws.Clock.Tick, p.TreasuryID, p.ActorID, p.Currency, p.GrossProceeds, "bond:redeem", true); err != nil {
		return err
	}
	if p.HostCapGainsTax > 0 && p.TaxTreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.TaxTreasuryID, p.Currency, p.HostCapGainsTax, "tax:cap_gains", false); err != nil {
			return err
		}
	}
	if p.USCapGainsResidual > 0 && p.USTreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.USTreasuryID, p.Currency, p.USCapGainsResidual, "tax:us_cbt_cap_gains", false); err != nil {
			return err
		}
	}
	ws.Graph.Remove(p.RelID)
	if ent := ws.Entities.Get(p.BondID); ent != nil {
		ent.Alive = false
	}
	h.revokeInvestorVisaOnBondSale(ctx, p)
	ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.bond_sold", map[string]kernel.ParamValue{
		"Country": kernel.EntityParam(p.CountryID),
	}), nil)
	return nil
}
