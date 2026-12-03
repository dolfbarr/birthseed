package sim

import (
	"encoding/json"
	"fmt"
	"math"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
	"worldline/internal/systems/business"
)

// v0.1b Business & Real Estate two-phase commands.
const (
	CmdStartBusiness        = "start_business"
	CmdSetBusinessLevers    = "set_business_levers"
	CmdTakeBusinessDebt     = "take_business_debt"
	CmdExitBusiness         = "exit_business"
	CmdTogglePropertyRental = "toggle_property_rental"
)

func (e *Engine) registerBusinessCommands() {
	e.RegisterCommand(CmdStartBusiness, &startBusinessHandler{eng: e})
	e.RegisterCommand(CmdSetBusinessLevers, &setBusinessLeversHandler{eng: e})
	e.RegisterCommand(CmdTakeBusinessDebt, &takeBusinessDebtHandler{eng: e})
	e.RegisterCommand(CmdExitBusiness, &exitBusinessHandler{eng: e})
	e.RegisterCommand(CmdTogglePropertyRental, &togglePropertyRentalHandler{eng: e})
}

// --- 1. StartBusiness ---

type StartBusinessPayload struct {
	CityID      kernel.EntityID `json:"city_id"`
	SectorID    string          `json:"sector_id"`
	SeedCapital kernel.Amount   `json:"seed_capital"`
}

type startBusinessPlan struct {
	ActorID     kernel.EntityID
	CityID      kernel.EntityID
	SectorID    string
	SectorKey   string
	Currency    kernel.ResourceID
	ResCcy      kernel.ResourceID
	SeedCapital kernel.Amount
	DepthUSD    kernel.Amount
}

type startBusinessHandler struct{ eng *Engine }

func (h *startBusinessHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p StartBusinessPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, fmt.Errorf("%w: available from age 18", ErrInvalidCommand)
	}
	sec, ok := h.eng.Bundle.Sectors[p.SectorID]
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown sector %q", ErrInvalidCommand, p.SectorID)
	}
	cityID := p.CityID
	if cityID == 0 {
		cityID = pc.ResidenceCityID
	}
	cityEnt := state.Entities.Get(cityID)
	city, ok, _ := kernel.GetComponent[modern.CityComponent](cityEnt, h.eng.Components, modern.CompCity)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: invalid city %d", ErrInvalidCommand, cityID)
	}
	cEnt := state.Entities.Get(city.CountryID)
	cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: invalid country", ErrInvalidCommand)
	}
	sym := h.eng.currencySymbol(cc.Currency)
	minSeed, _ := kernel.MulDiv(city.MedianFormalWage, 2, 1)
	if p.SeedCapital < minSeed {
		return ActionPlan{}, fmt.Errorf("%w: seed capital must be at least %s", ErrInvalidCommand, FormatHumanMoney(minSeed, sym))
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, resCC.Currency, p.SeedCapital) {
		return ActionPlan{}, fmt.Errorf("%w: insufficient funds for business seed capital (%s required)", ErrInvalidCommand, FormatHumanMoney(p.SeedCapital, sym))
	}
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	secName := h.eng.RenderTextRef("en", kernel.NewTextRef(sec.NameKey, nil))
	return ActionPlan{
		CommandType: CmdStartBusiness,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.business", nil),
			Before: FormatHumanMoney(balBefore, sym),
			After:  fmt.Sprintf("%s (%s left)", secName, FormatHumanMoney(balBefore-p.SeedCapital, sym)),
			Delta:  "-" + FormatHumanMoney(p.SeedCapital, sym),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: startBusinessPlan{
			ActorID:     actor.ID,
			CityID:      cityID,
			SectorID:    p.SectorID,
			SectorKey:   sec.NameKey,
			Currency:    cc.Currency,
			ResCcy:      resCC.Currency,
			SeedCapital: p.SeedCapital,
			DepthUSD:    city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *startBusinessHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(startBusinessPlan)
	if !ok {
		return fmt.Errorf("%w: invalid start_business plan", ErrInvalidCommand)
	}
	ws := ctx.State
	bizEnt := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindBusiness,
		DefID: fmt.Sprintf("modern:business:%s", p.SectorID),
		NameRef: kernel.NewTextRef("modern.business.name", map[string]kernel.ParamValue{
			"Sector": kernel.RefParam(kernel.NewTextRef(p.SectorKey, nil)),
			"City":   kernel.EntityParam(p.CityID),
		}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, bizEnt.ID, p.Currency, p.ResCcy, p.SeedCapital, depth, "business:seed"); err != nil {
		bizEnt.Alive = false
		return err
	}
	if err := kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, modern.FirmComponent{
		CityID:       p.CityID,
		SectorID:     p.SectorID,
		Currency:     p.Currency,
		Headcount:    4,
		PlayerOwned:  true,
		SeedCapital:  p.SeedCapital,
		Productivity: 1.0,
		MarketShare:  0.05,
	}); err != nil {
		return err
	}
	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: bizEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	ws.Graph.Add(kernel.Relation{From: bizEnt.ID, To: p.CityID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.business_started", map[string]kernel.ParamValue{
		"Business": kernel.EntityParam(bizEnt.ID),
	}), nil)
	return nil
}

// --- 2. SetBusinessLevers (4 Levers + GM Delegation) ---

type SetBusinessLeversPayload struct {
	BusinessID     kernel.EntityID `json:"business_id"`
	Headcount      int             `json:"headcount"`
	PricingLever   float64         `json:"pricing_lever"`   // -0.20..+0.25
	MarketingLever float64         `json:"marketing_lever"` // 0.00..0.30
	ReinvestLever  float64         `json:"reinvest_lever"`  // 0.00..0.50
	HasGM          bool            `json:"has_gm"`
}

type setBusinessLeversHandler struct{ eng *Engine }

func (h *setBusinessLeversHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetBusinessLeversPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if len(state.Graph.FindBetween(actor.ID, p.BusinessID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: business %d not owned", ErrInvalidCommand, p.BusinessID)
	}
	bizEnt := state.Entities.Get(p.BusinessID)
	if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
		return ActionPlan{}, fmt.Errorf("%w: business %d inactive", ErrInvalidCommand, p.BusinessID)
	}
	fc, ok, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing firm component", ErrInvalidCommand)
	}
	if p.Headcount < 1 || p.Headcount > 250 {
		return ActionPlan{}, fmt.Errorf("%w: headcount must be in [1, 250]", ErrInvalidCommand)
	}
	p.PricingLever = clampFloat(p.PricingLever, -0.20, 0.25)
	p.MarketingLever = clampFloat(p.MarketingLever, 0.0, 0.30)
	p.ReinvestLever = clampFloat(p.ReinvestLever, 0.0, 0.50)

	yesNo := func(b bool) string {
		if b {
			return "Yes"
		}
		return "No"
	}
	return ActionPlan{
		CommandType: CmdSetBusinessLevers,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.business", nil),
			Before: fmt.Sprintf("Staff %d, Manager: %s", fc.Headcount, yesNo(fc.HasGM)),
			After:  fmt.Sprintf("Staff %d, Manager: %s", p.Headcount, yesNo(p.HasGM)),
			Delta:  fmt.Sprintf("Price %+.0f%%, Marketing %.0f%%", p.PricingLever*100, p.MarketingLever*100),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: p,
	}, nil
}

func (h *setBusinessLeversHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(SetBusinessLeversPayload)
	if !ok {
		return fmt.Errorf("%w: invalid set_business_levers plan", ErrInvalidCommand)
	}
	ent := ctx.State.Entities.Get(p.BusinessID)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](ent, ctx.Components, modern.CompFirm)
	fc.Headcount = p.Headcount
	fc.PricingLever = p.PricingLever
	fc.MarketingLever = p.MarketingLever
	fc.ReinvestLever = p.ReinvestLever
	fc.HasGM = p.HasGM
	if err := kernel.SetComponent(ent, ctx.Components, modern.CompFirm, fc); err != nil {
		return err
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.business_levers", map[string]kernel.ParamValue{
		"Business": kernel.EntityParam(p.BusinessID),
	}), nil)
	return nil
}

// --- 3. TakeBusinessDebt (with strict Debt Covenant underwriting) ---

type TakeBusinessDebtPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
	Amount     kernel.Amount   `json:"amount"`
}

type takeBusinessDebtPlan struct {
	BusinessID      kernel.EntityID
	Currency        kernel.ResourceID
	Amount          kernel.Amount
	MonthlyInterest kernel.Amount
}

type takeBusinessDebtHandler struct{ eng *Engine }

func (h *takeBusinessDebtHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p TakeBusinessDebtPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	if p.Amount <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: debt draw must be > 0", ErrInvalidCommand)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if len(state.Graph.FindBetween(actor.ID, p.BusinessID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: business %d not owned", ErrInvalidCommand, p.BusinessID)
	}
	bizEnt := state.Entities.Get(p.BusinessID)
	fc, ok, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
	if !ok || !bizEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: invalid business", ErrInvalidCommand)
	}

	// Debt Covenant: total corporate debt <= max(50% of business cash, 2x annualized EBITDA).
	bizCash := state.Ledger.Balance(p.BusinessID, fc.Currency)
	covenantCap := bizCash / 2
	eqVal := business.ComputeEquityValue(fc, bizCash)
	if eqVal/2 > covenantCap {
		covenantCap = eqVal / 2
	}
	if fc.DebtPrincipal+p.Amount > covenantCap {
		return ActionPlan{}, fmt.Errorf("%w: corporate debt covenant exceeded (new debt %d > cap %d)", ErrInvalidCommand, fc.DebtPrincipal+p.Amount, covenantCap)
	}

	// Monthly interest payment at local policy_rate + 3.5% credit spread.
	rate := 0.08
	if cityEnt := state.Entities.Get(fc.CityID); cityEnt != nil {
		if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, h.eng.Components, modern.CompCity); okCi {
			if cEnt := state.Entities.Get(ci.CountryID); cEnt != nil {
				rate = clampFloat(cEnt.BaseStats["modern:stat:policy_rate"]+0.035, 0.04, 0.45)
			}
		}
	}
	monthlyBps := int64(math.Round((rate / 12.0) * 100_000))
	interest, _ := kernel.MulDiv(p.Amount, monthlyBps, 100_000)
	if interest < 100 {
		interest = 100
	}
	sym := h.eng.currencySymbol(fc.Currency)
	return ActionPlan{
		CommandType: CmdTakeBusinessDebt,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.corp_debt", nil),
			Before: FormatHumanMoney(fc.DebtPrincipal, sym),
			After:  FormatHumanMoney(fc.DebtPrincipal+p.Amount, sym),
			Delta:  "+" + FormatHumanMoney(p.Amount, sym),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: takeBusinessDebtPlan{
			BusinessID:      p.BusinessID,
			Currency:        fc.Currency,
			Amount:          p.Amount,
			MonthlyInterest: interest,
		},
	}, nil
}

func (h *takeBusinessDebtHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(takeBusinessDebtPlan)
	if !ok {
		return fmt.Errorf("%w: invalid take_business_debt plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.Transfer(ws.Clock.Tick, h.eng.CapPoolID, p.BusinessID, p.Currency, p.Amount, "business:debt_draw", true); err != nil {
		return err
	}
	ent := ws.Entities.Get(p.BusinessID)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](ent, ctx.Components, modern.CompFirm)
	fc.DebtPrincipal += p.Amount
	if err := kernel.SetComponent(ent, ctx.Components, modern.CompFirm, fc); err != nil {
		return err
	}
	ws.Contracts.Add(kernel.Contract{
		Kind:      "corp_interest",
		Direction: kernel.DirectionOutflow,
		Priority:  kernel.PrioritySecuredDebt,
		Payer:     p.BusinessID,
		Payee:     h.eng.CapPoolID,
		Resource:  p.Currency,
		Amount:    p.MonthlyInterest,
		OnDefault: kernel.DefaultAccrueArrears,
		CreatedAt: ws.Clock.Tick,
		ExpiresAt: ws.Clock.Tick + 60,
		Active:    true,
	})
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.business_debt", map[string]kernel.ParamValue{
		"Business": kernel.EntityParam(p.BusinessID),
	}), nil)
	return nil
}

// --- 4. ExitBusiness (Anti-Spike TTM Equity-Value Exit through CapitalMarketsPool) ---

type ExitBusinessPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
}

type exitBusinessPlan struct {
	ActorID       kernel.EntityID
	BusinessID    kernel.EntityID
	RelID         kernel.RelationID
	Currency      kernel.ResourceID
	BusinessCash  kernel.Amount
	DebtPrincipal kernel.Amount
	EquityProceed kernel.Amount
	CapGainsTax   kernel.Amount
	TreasuryID    kernel.EntityID
}

type exitBusinessHandler struct{ eng *Engine }

func (h *exitBusinessHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ExitBusinessPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	rels := state.Graph.FindBetween(actor.ID, p.BusinessID, kernel.RelOwns)
	if len(rels) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: business %d not owned", ErrInvalidCommand, p.BusinessID)
	}
	bizEnt := state.Entities.Get(p.BusinessID)
	if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
		return ActionPlan{}, fmt.Errorf("%w: business %d not active", ErrInvalidCommand, p.BusinessID)
	}
	fc, ok, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing firm component", ErrInvalidCommand)
	}
	bizCash := state.Ledger.Balance(p.BusinessID, fc.Currency)
	eqProceed := business.ComputeEquityValue(fc, bizCash)

	var capTax kernel.Amount
	var treasuryID kernel.EntityID
	if taxEnt := state.Entities.Get(pc.TaxResidencyCountryID); taxEnt != nil {
		if taxCC, okTax, _ := kernel.GetComponent[modern.CountryComponent](taxEnt, h.eng.Components, modern.CompCountry); okTax {
			treasuryID = taxCC.TreasuryID
			if eqProceed > fc.SeedCapital && taxCC.CapGainsTaxRate > 0 {
				taxBps := int64(math.Round(taxCC.CapGainsTaxRate * 10_000))
				if t, tErr := kernel.MulDiv(eqProceed-fc.SeedCapital, taxBps, 10_000); tErr == nil && t > 0 {
					capTax = t
				}
			}
		}
	}
	net := eqProceed - capTax
	balBefore := state.Ledger.Balance(actor.ID, fc.Currency)
	sym := h.eng.currencySymbol(fc.Currency)
	return ActionPlan{
		CommandType: CmdExitBusiness,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.equity_exit", nil),
			Before: FormatHumanMoney(balBefore, sym),
			After:  FormatHumanMoney(balBefore+net, sym),
			Delta:  "+" + FormatHumanMoney(net, sym),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: exitBusinessPlan{
			ActorID:       actor.ID,
			BusinessID:    p.BusinessID,
			RelID:         rels[0],
			Currency:      fc.Currency,
			BusinessCash:  bizCash,
			DebtPrincipal: fc.DebtPrincipal,
			EquityProceed: eqProceed,
			CapGainsTax:   capTax,
			TreasuryID:    treasuryID,
		},
	}, nil
}

func (h *exitBusinessHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(exitBusinessPlan)
	if !ok {
		return fmt.Errorf("%w: invalid exit_business plan", ErrInvalidCommand)
	}
	ws := ctx.State
	// Sweep business cash into CapitalMarketsPool, pay EquityValue from CapitalMarketsPool -> owner, withhold cap gains.
	if p.BusinessCash > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.BusinessID, h.eng.CapPoolID, p.Currency, p.BusinessCash, "business:exit_sweep", false); err != nil {
			return err
		}
	}
	if p.EquityProceed > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, h.eng.CapPoolID, p.ActorID, p.Currency, p.EquityProceed, "business:exit_equity", true); err != nil {
			return err
		}
	}
	if p.CapGainsTax > 0 && p.TreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.CapGainsTax, "tax:business_exit_cgt", false); err != nil {
			return err
		}
	}
	// Cancel any active business interest contracts cleanly.
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == p.BusinessID {
			c.Active = false
		}
	}
	ws.Contracts.RebuildIndexes()
	ws.Graph.Remove(p.RelID)
	if ent := ws.Entities.Get(p.BusinessID); ent != nil {
		ent.Alive = false
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.business_exit", map[string]kernel.ParamValue{
		"Business": kernel.EntityParam(p.BusinessID),
	}), nil)
	return nil
}

// --- 5. TogglePropertyRental (enforces 12-tick Occupancy Lock) ---

type TogglePropertyRentalPayload struct {
	PropertyID      kernel.EntityID `json:"property_id"`
	IsPrimary       bool            `json:"is_primary"`
	ManagedByAgency bool            `json:"managed_by_agency"`
}

type togglePropertyRentalHandler struct{ eng *Engine }

func (h *togglePropertyRentalHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p TogglePropertyRentalPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if len(state.Graph.FindBetween(actor.ID, p.PropertyID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: property %d not owned", ErrInvalidCommand, p.PropertyID)
	}
	propEnt := state.Entities.Get(p.PropertyID)
	prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, h.eng.Components, modern.CompProperty)
	if !ok || !propEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: invalid property", ErrInvalidCommand)
	}
	if p.IsPrimary != prop.IsPrimary && state.Clock.Tick < prop.OccupancyLockUntil {
		return ActionPlan{}, fmt.Errorf("%w: property occupancy locked until tick %d", ErrInvalidCommand, prop.OccupancyLockUntil)
	}
	propMode := func(primary bool) string {
		if primary {
			return "Primary Home"
		}
		return "Rental Property"
	}
	mgmt := "Self Managed"
	if p.ManagedByAgency {
		mgmt = "Agency Managed"
	}
	return ActionPlan{
		CommandType: CmdTogglePropertyRental,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.property", nil),
			Before: propMode(prop.IsPrimary),
			After:  propMode(p.IsPrimary),
			Delta:  mgmt,
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: p,
	}, nil
}

func (h *togglePropertyRentalHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(TogglePropertyRentalPayload)
	if !ok {
		return fmt.Errorf("%w: invalid toggle_property_rental plan", ErrInvalidCommand)
	}
	ent := ctx.State.Entities.Get(p.PropertyID)
	prop, _, _ := kernel.GetComponent[modern.PropertyComponent](ent, ctx.Components, modern.CompProperty)
	if p.IsPrimary != prop.IsPrimary {
		prop.IsPrimary = p.IsPrimary
		prop.OccupancyLockUntil = ctx.State.Clock.Tick + 12
	}
	prop.ManagedByAgency = p.ManagedByAgency
	if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_rental", map[string]kernel.ParamValue{
		"Property": kernel.EntityParam(p.PropertyID),
	}), nil)
	return nil
}
