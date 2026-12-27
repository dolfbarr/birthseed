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

// Canonical v2.13.0 Garage, Motorsport & Regulated Gambling two-phase commands (Wave D: C1-C3).
const (
	CmdTradeInVehicle              = "trade_in_vehicle"
	CmdTuneVehicle                 = "tune_vehicle"
	CmdMaintainVehicle             = "maintain_vehicle"
	CmdEnterCircuitRace            = "enter_circuit_race"
	CmdEnterStreetRace             = "enter_street_race"
	CmdGambleSession               = "gamble_session"
	CmdToggleGamblingSelfExclusion = "toggle_gambling_self_exclusion"
)

func (e *Engine) registerV2130Commands() {
	e.RegisterCommand(CmdTradeInVehicle, &tradeInVehicleHandler{eng: e})
	e.RegisterCommand(CmdTuneVehicle, &tuneVehicleHandler{eng: e})
	e.RegisterCommand(CmdMaintainVehicle, &maintainVehicleHandler{eng: e})
	e.RegisterCommand(CmdEnterCircuitRace, &enterCircuitRaceHandler{eng: e})
	e.RegisterCommand(CmdEnterStreetRace, &enterStreetRaceHandler{eng: e})
	e.RegisterCommand(CmdGambleSession, &gambleSessionHandler{eng: e})
	e.RegisterCommand(CmdToggleGamblingSelfExclusion, &toggleGamblingSelfExclusionHandler{eng: e})
}

// readGarageReadOnly returns a deterministic, non-mutating view of actor's garage reconciled
// with owned vehicle KindItems (safe for pure read-only Plan() and QueryGarage()).
func (e *Engine) readGarageReadOnly(state *kernel.WorldState, actor *kernel.Entity) modern.GarageComponent {
	if state == nil || actor == nil {
		return modern.GarageComponent{}
	}
	gc, _, _ := kernel.GetComponent[modern.GarageComponent](actor, e.Components, modern.CompGarage)
	gcCopy := gc
	gcCopy.Vehicles = append([]modern.VehicleRecord(nil), gc.Vehicles...)

	type ownedVeh struct {
		entID kernel.EntityID
		ic    modern.ItemComponent
		def   kernel.ItemDef
		kind  string
	}
	var owned []ownedVeh
	ownedSet := make(map[kernel.EntityID]bool)
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		itEnt := state.Entities.Get(edge.To)
		if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
			continue
		}
		ic, okIC, _ := kernel.GetComponent[modern.ItemComponent](itEnt, e.Components, modern.CompItem)
		if !okIC {
			continue
		}
		var def kernel.ItemDef
		if e.Bundle != nil {
			if d, okD := e.Bundle.ItemDef(ic.DefID); okD {
				def = d
			}
		}
		if def.ID == "" {
			def = kernel.ItemDef{
				ID:                   ic.DefID,
				Surface:              kernel.ItemSurface(ic.Surface),
				Slot:                 ic.Slot,
				AppreciationPerMonth: ic.AppreciationPerMonth,
			}
		}
		kind, isVeh := modern.VehicleKindForItemDef(def)
		if !isVeh {
			continue
		}
		ownedSet[itEnt.ID] = true
		owned = append(owned, ownedVeh{entID: itEnt.ID, ic: ic, def: def, kind: kind})
	}
	slices.SortFunc(owned, func(a, b ownedVeh) int {
		if a.entID < b.entID {
			return -1
		}
		if a.entID > b.entID {
			return 1
		}
		return 0
	})

	kept := make([]modern.VehicleRecord, 0, len(gcCopy.Vehicles))
	existingByItem := make(map[kernel.EntityID]bool, len(gcCopy.Vehicles))
	for _, v := range gcCopy.Vehicles {
		if v.ItemEntityID != 0 && !ownedSet[v.ItemEntityID] {
			continue
		}
		if v.ItemEntityID != 0 {
			existingByItem[v.ItemEntityID] = true
		}
		kept = append(kept, v)
	}
	gcCopy.Vehicles = kept

	resCcy := state.ReserveCurrency()
	for _, ov := range owned {
		if existingByItem[ov.entID] || len(gcCopy.Vehicles) >= modern.MaxGarageVehicles {
			continue
		}
		gcCopy.NextSeq++
		baseUSD := ov.ic.PurchasePrice
		if baseUSD <= 0 {
			baseUSD = ov.def.BasePrice
		}
		if ov.ic.Currency != "" && ov.ic.Currency != resCcy {
			baseUSD = modern.ConvertCurrencyFX(state, baseUSD, ov.ic.Currency, resCcy)
		}
		if baseUSD < 100_000 {
			baseUSD = 100_000
		}
		gcCopy.Vehicles = append(gcCopy.Vehicles, modern.VehicleRecord{
			ID:           fmt.Sprintf("veh_%d", gcCopy.NextSeq),
			ItemEntityID: ov.entID,
			ItemID:       ov.ic.DefID,
			Kind:         ov.kind,
			Condition:    100.0,
			TuningTier:   0,
			PurchaseTick: ov.ic.AcquiredTick,
			BaseValueUSD: baseUSD,
		})
		existingByItem[ov.entID] = true
	}
	return gcCopy
}

func hasRacedAtTick(gc modern.GarageComponent, tick kernel.Tick) bool {
	if gc.LastRaceTick != tick {
		return false
	}
	if gc.CareerCircuitWins > 0 || gc.CareerStreetWins > 0 {
		return true
	}
	for _, v := range gc.Vehicles {
		if v.RacesEntered > 0 {
			return true
		}
	}
	return false
}

// --- 1. TradeInVehicle (65% condition-adjusted credit toward replacement car/motorbike) ---

type TradeInVehiclePayload struct {
	TradeInVehicleID string `json:"trade_in_vehicle_id"`
	TargetItemDefID  string `json:"target_item_def_id"`
}

type tradeInVehiclePlan struct {
	ActorID            kernel.EntityID
	TradeInVehicleID   string
	TradeInItemEntID   kernel.EntityID
	TradeInRelID       kernel.RelationID
	TradeInNameRef     kernel.TextRef
	TradeInCreditLocal kernel.Amount
	LoanEntityID       kernel.EntityID
	LoanContractID     kernel.ContractID
	LenderID           kernel.EntityID
	LoanPayoff         kernel.Amount
	TargetDef          kernel.ItemDef
	TargetKind         string
	TargetPriceLocal   kernel.Amount
	TargetUpkeepLocal  kernel.Amount
	NetCashOutLocal    kernel.Amount
	Currency           kernel.ResourceID
	CountryISO3        string
	HouseholdPool      kernel.EntityID
	DepthUSD           kernel.Amount
}

type tradeInVehicleHandler struct{ eng *Engine }

func (h *tradeInVehicleHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p TradeInVehiclePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.TradeInVehicleID == "" || p.TargetItemDefID == "" {
		return ActionPlan{}, fmt.Errorf("%w: trade_in_vehicle_id and target_item_def_id are required", ErrInvalidCommand)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot trade in vehicle while incarcerated"}
	}
	gc := h.eng.readGarageReadOnly(state, actor)
	_, veh, okV := modern.FindGarageVehicle(gc, p.TradeInVehicleID)
	if !okV {
		return ActionPlan{}, fmt.Errorf("%w: vehicle %q not found in garage", ErrInvalidCommand, p.TradeInVehicleID)
	}
	targetDef, okDef := h.eng.Bundle.ItemDef(p.TargetItemDefID)
	if !okDef {
		return ActionPlan{}, fmt.Errorf("%w: unknown target vehicle %q", ErrInvalidCommand, p.TargetItemDefID)
	}
	targetKind, isVeh := modern.VehicleKindForItemDef(targetDef)
	if !isVeh {
		return ActionPlan{}, fmt.Errorf("%w: target item %q is not a vehicle", ErrInvalidCommand, p.TargetItemDefID)
	}
	if veh.ItemID == targetDef.ID {
		return ActionPlan{}, fmt.Errorf("%w: replacement vehicle must differ from traded vehicle", ErrInvalidCommand)
	}

	// Check heirloom & ownership relation on traded-in item entity.
	var relID kernel.RelationID
	tradeNameRef := kernel.NewTextRef("modern.item."+veh.ItemID, nil)
	if veh.ItemEntityID != 0 {
		rels := state.Graph.FindBetween(actor.ID, veh.ItemEntityID, kernel.RelOwns)
		if len(rels) == 0 {
			return ActionPlan{}, fmt.Errorf("%w: vehicle item %d not owned", ErrInvalidCommand, veh.ItemEntityID)
		}
		relID = rels[0]
		if itEnt := state.Entities.Get(veh.ItemEntityID); itEnt != nil && itEnt.Alive {
			tradeNameRef = itEnt.NameRef
			if ic, okIC, _ := kernel.GetComponent[modern.ItemComponent](itEnt, h.eng.Components, modern.CompItem); okIC && ic.IsHeirloom {
				return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "item_is_protected_heirloom"}
			}
		}
	}

	// Verify driving age & license eligibility for target vehicle (allow trading even if garage is at 24/24 cap).
	elig := h.eng.evaluateItemEligibility(state, actor, pc, cc, targetDef)
	if !elig.Eligible && !elig.AlreadyOwned {
		if elig.MinAge > 0 || elig.MaxAge > 0 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: elig.MinAge, MaxAge: elig.MaxAge, Detail: elig.RawErr}
		}
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: elig.RawErr}
	}
	if elig.AlreadyOwned {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: elig.RawErr}
	}

	// Compute 65% condition-adjusted trade-in credit & any attached auto loan payoff.
	resCcy := state.ReserveCurrency()
	creditUSD := modern.EstimateVehicleTradeInValueUSD(veh, state.Clock.Tick)
	creditLocal := modern.ConvertCurrencyFX(state, creditUSD, resCcy, cc.Currency)

	var loanEntID kernel.EntityID
	var loanCID kernel.ContractID
	var lenderID kernel.EntityID
	var loanPayoff kernel.Amount
	if veh.ItemEntityID != 0 {
		for _, lid := range modern.SortedLoanIDsForActor(state, actor.ID) {
			if lEnt := state.Entities.Get(lid); lEnt != nil && lEnt.Alive {
				if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan); okL && lc.CollateralEntityID == veh.ItemEntityID {
					loanEntID = lid
					loanCID = lc.ContractID
					lenderID = lc.LenderID
					loanPayoff = modern.ConvertCurrencyFX(state, lc.RemainingPrincipal, lc.Currency, cc.Currency)
					if lc.ContractID != 0 {
						if mc := state.Contracts.Get(lc.ContractID); mc != nil && mc.ArrearsAmount > 0 {
							loanPayoff += modern.ConvertCurrencyFX(state, mc.ArrearsAmount, lc.Currency, cc.Currency)
						}
					}
					break
				}
			}
		}
	}
	if lenderID == 0 {
		lenderID = cc.HouseholdPoolID
	}

	var carPtr *modern.CareerComponent
	if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); okC && car.EmployerID != 0 {
		carPtr = &car
	}
	nwUSD := modern.EstimateNetWorthUSD(state, h.eng.Components, actor.ID)
	_, _, tradeWar := macroCreditHooks(state, h.eng.Components, city.CountryID)
	priceLocal, upkeepLocal := modern.ComputeItemPricingWithShock(state, h.eng.Components, &city, &cc, carPtr, targetDef, nwUSD, tradeWar)

	netCashOut := priceLocal + loanPayoff - creditLocal
	if netCashOut > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, netCashOut) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: netCashOut,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds after 65% vehicle trade-in credit",
		}
	}

	targetNameRef := kernel.NewTextRef(targetDef.NameKey, nil)
	targetName := h.eng.RenderTextRef("en", targetNameRef)
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	deltaStr := "-" + h.eng.FormatDisplayMoney(netCashOut, cc.Currency)
	if netCashOut < 0 {
		deltaStr = "+" + h.eng.FormatDisplayMoney(-netCashOut, cc.Currency)
	}
	return ActionPlan{
		CommandType: CmdTradeInVehicle,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:    kernel.NewTextRef("modern.delta.garage_trade_in", nil),
				Before:   h.eng.RenderTextRef("en", tradeNameRef),
				After:    targetName,
				AfterRef: &targetNameRef,
				Delta:    "+" + h.eng.FormatDisplayMoney(creditLocal, cc.Currency) + " (65%)",
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
				After:  h.eng.FormatDisplayMoney(balBefore-netCashOut, cc.Currency),
				Delta:  deltaStr,
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: tradeInVehiclePlan{
			ActorID:            actor.ID,
			TradeInVehicleID:   veh.ID,
			TradeInItemEntID:   veh.ItemEntityID,
			TradeInRelID:       relID,
			TradeInNameRef:     tradeNameRef,
			TradeInCreditLocal: creditLocal,
			LoanEntityID:       loanEntID,
			LoanContractID:     loanCID,
			LenderID:           lenderID,
			LoanPayoff:         loanPayoff,
			TargetDef:          targetDef,
			TargetKind:         targetKind,
			TargetPriceLocal:   priceLocal,
			TargetUpkeepLocal:  upkeepLocal,
			NetCashOutLocal:    netCashOut,
			Currency:           cc.Currency,
			CountryISO3:        cc.ISO3,
			HouseholdPool:      cc.HouseholdPoolID,
			DepthUSD:           city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *tradeInVehicleHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(tradeInVehiclePlan)
	if !ok {
		return fmt.Errorf("%w: invalid trade_in_vehicle plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}

	// 1. SFC transfers: HouseholdPool -> Actor (65% trade-in credit), Actor -> Lender (loan payoff), Actor -> HouseholdPool (new vehicle price).
	if p.TradeInCreditLocal > 0 && p.HouseholdPool != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HouseholdPool, p.ActorID, p.Currency, p.TradeInCreditLocal, "garage:trade_in_credit", true); err != nil {
			return err
		}
	}
	if p.LoanPayoff > 0 && p.LenderID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.LenderID, p.Currency, p.Currency, p.LoanPayoff, depth, "loan:auto_tradein_payoff"); err != nil {
			return err
		}
	}
	if p.TargetPriceLocal > 0 && p.HouseholdPool != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HouseholdPool, p.Currency, p.Currency, p.TargetPriceLocal, depth, "garage:trade_in_buy"); err != nil {
			return err
		}
	}

	// 2. Retire old loan and traded-in KindItem cleanly.
	if p.LoanEntityID != 0 {
		if lEnt := ws.Entities.Get(p.LoanEntityID); lEnt != nil {
			lEnt.Alive = false
		}
	}
	if p.LoanContractID != 0 {
		if c := ws.Contracts.Get(p.LoanContractID); c != nil {
			c.Active = false
			c.ArrearsAmount = 0
			ws.Contracts.RebuildIndexes()
		}
	}
	if p.TradeInItemEntID != 0 {
		ws.Modifiers.RemoveBySourceTag(fmt.Sprintf("item:%d", p.TradeInItemEntID))
		if p.TradeInRelID != 0 {
			ws.Graph.Remove(p.TradeInRelID)
		}
		if oldEnt := ws.Entities.Get(p.TradeInItemEntID); oldEnt != nil {
			oldEnt.Alive = false
		}
	}

	// 3. Create replacement vehicle KindItem + modifiers + sync CompGarage.
	itemEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindItem,
		DefID:     p.TargetDef.ID,
		NameRef:   kernel.NewTextRef(p.TargetDef.NameKey, nil),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	if err := kernel.SetComponent(itemEnt, ctx.Components, modern.CompItem, modern.ItemComponent{
		DefID:                p.TargetDef.ID,
		Surface:              string(kernel.SurfaceStore),
		Slot:                 p.TargetDef.Slot,
		Currency:             p.Currency,
		PurchasePrice:        p.TargetPriceLocal,
		UpkeepMonthly:        p.TargetUpkeepLocal,
		Liquidity:            p.TargetDef.Liquidity,
		DepreciationPerMonth: p.TargetDef.DepreciationPerMonth,
		AppreciationPerMonth: p.TargetDef.AppreciationPerMonth,
		AcquiredTick:         ws.Clock.Tick,
		JurisdictionISO3:     p.CountryISO3,
	}); err != nil {
		return err
	}
	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: itemEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})

	tag := fmt.Sprintf("item:%d", itemEnt.ID)
	for i, m := range p.TargetDef.GrantedModifiers {
		_ = ws.Modifiers.Add(kernel.Modifier{
			ID:        fmt.Sprintf("%s:%d", tag, i),
			EntityID:  p.ActorID,
			Stat:      m.Stat,
			Op:        m.Op,
			Value:     m.Value,
			Source:    kernel.NewTextRef(p.TargetDef.NameKey, nil),
			SourceTag: tag,
		})
	}
	modern.RebuildActorItemTags(ws, ctx.Components, h.eng.Bundle, actor)
	modern.SyncGarageFromItems(ws, ctx.Components, h.eng.Bundle, actor)

	ctx.RecordChronicle("item", kernel.NewTextRef("modern.chron.garage_trade_in", map[string]kernel.ParamValue{
		"Old":    kernel.RefParam(p.TradeInNameRef),
		"New":    kernel.RefParam(kernel.NewTextRef(p.TargetDef.NameKey, nil)),
		"Credit": kernel.MoneyValParam(p.TradeInCreditLocal, p.Currency),
	}), nil)
	return nil
}

// --- 2. TuneVehicle (aftermarket tuning tiers 0..3) ---

type TuneVehiclePayload struct {
	VehicleID string `json:"vehicle_id"`
}

type tuneVehiclePlan struct {
	ActorID       kernel.EntityID
	VehicleID     string
	VehicleName   kernel.TextRef
	FromTier      int
	ToTier        int
	CostLocal     kernel.Amount
	Currency      kernel.ResourceID
	HouseholdPool kernel.EntityID
	DepthUSD      kernel.Amount
}

type tuneVehicleHandler struct{ eng *Engine }

func (h *tuneVehicleHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p TuneVehiclePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot tune vehicle while incarcerated"}
	}
	gc := h.eng.readGarageReadOnly(state, actor)
	_, veh, okV := modern.FindGarageVehicle(gc, p.VehicleID)
	if !okV {
		return ActionPlan{}, fmt.Errorf("%w: vehicle %q not found in garage", ErrInvalidCommand, p.VehicleID)
	}
	if veh.TuningTier >= modern.MaxVehicleTuningTier {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "vehicle is already at maximum tuning tier 3"}
	}
	nextTier := veh.TuningTier + 1
	costUSD := modern.VehicleTuneCostUSD(veh, nextTier)
	costLocal := modern.ConvertCurrencyFX(state, costUSD, state.ReserveCurrency(), cc.Currency)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: costLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for aftermarket vehicle tuning",
		}
	}
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdTuneVehicle,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.garage_tuning", nil),
				Before: fmt.Sprintf("T%d", veh.TuningTier),
				After:  fmt.Sprintf("T%d", nextTier),
				Delta:  "+1",
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
				After:  h.eng.FormatDisplayMoney(balBefore-costLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: tuneVehiclePlan{
			ActorID:       actor.ID,
			VehicleID:     veh.ID,
			VehicleName:   kernel.NewTextRef("modern.item."+veh.ItemID, nil),
			FromTier:      veh.TuningTier,
			ToTier:        nextTier,
			CostLocal:     costLocal,
			Currency:      cc.Currency,
			HouseholdPool: cc.HouseholdPoolID,
			DepthUSD:      city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *tuneVehicleHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(tuneVehiclePlan)
	if !ok {
		return fmt.Errorf("%w: invalid tune_vehicle plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if p.CostLocal > 0 && p.HouseholdPool != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HouseholdPool, p.Currency, p.Currency, p.CostLocal, depth, "garage:tune"); err != nil {
			return err
		}
	}
	gc, _ := modern.SyncGarageFromItems(ws, ctx.Components, h.eng.Bundle, actor)
	idx, _, okV := modern.FindGarageVehicle(gc, p.VehicleID)
	if !okV {
		return fmt.Errorf("%w: vehicle %q missing during execute", ErrInvalidCommand, p.VehicleID)
	}
	gc.Vehicles[idx].TuningTier = p.ToTier
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompGarage, gc); err != nil {
		return err
	}
	ctx.RecordChronicle("item", kernel.NewTextRef("modern.chron.garage_tuned", map[string]kernel.ParamValue{
		"Vehicle": kernel.RefParam(p.VehicleName),
		"Tier":    kernel.IntParam(int64(p.ToTier)),
	}), nil)
	return nil
}

// --- 3. MaintainVehicle (restore condition to 100%) ---

type MaintainVehiclePayload struct {
	VehicleID string `json:"vehicle_id"`
}

type maintainVehiclePlan struct {
	ActorID       kernel.EntityID
	VehicleID     string
	VehicleName   kernel.TextRef
	BeforeCond    float64
	CostLocal     kernel.Amount
	Currency      kernel.ResourceID
	HouseholdPool kernel.EntityID
	DepthUSD      kernel.Amount
}

type maintainVehicleHandler struct{ eng *Engine }

func (h *maintainVehicleHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p MaintainVehiclePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot service vehicle while incarcerated"}
	}
	gc := h.eng.readGarageReadOnly(state, actor)
	_, veh, okV := modern.FindGarageVehicle(gc, p.VehicleID)
	if !okV {
		return ActionPlan{}, fmt.Errorf("%w: vehicle %q not found in garage", ErrInvalidCommand, p.VehicleID)
	}
	if veh.Condition >= 99.5 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "vehicle is already in peak condition"}
	}
	costUSD := modern.VehicleMaintainCostUSD(veh)
	costLocal := modern.ConvertCurrencyFX(state, costUSD, state.ReserveCurrency(), cc.Currency)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: costLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for vehicle workshop service",
		}
	}
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdMaintainVehicle,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.garage_condition", nil),
				Before: fmt.Sprintf("%.0f%%", veh.Condition),
				After:  "100%",
				Delta:  fmt.Sprintf("+%.0f%%", 100.0-veh.Condition),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
				After:  h.eng.FormatDisplayMoney(balBefore-costLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: maintainVehiclePlan{
			ActorID:       actor.ID,
			VehicleID:     veh.ID,
			VehicleName:   kernel.NewTextRef("modern.item."+veh.ItemID, nil),
			BeforeCond:    veh.Condition,
			CostLocal:     costLocal,
			Currency:      cc.Currency,
			HouseholdPool: cc.HouseholdPoolID,
			DepthUSD:      city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *maintainVehicleHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(maintainVehiclePlan)
	if !ok {
		return fmt.Errorf("%w: invalid maintain_vehicle plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if p.CostLocal > 0 && p.HouseholdPool != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HouseholdPool, p.Currency, p.Currency, p.CostLocal, depth, "garage:maintain"); err != nil {
			return err
		}
	}
	gc, _ := modern.SyncGarageFromItems(ws, ctx.Components, h.eng.Bundle, actor)
	idx, _, okV := modern.FindGarageVehicle(gc, p.VehicleID)
	if !okV {
		return fmt.Errorf("%w: vehicle %q missing during execute", ErrInvalidCommand, p.VehicleID)
	}
	gc.Vehicles[idx].Condition = 100.0
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompGarage, gc); err != nil {
		return err
	}
	ctx.RecordChronicle("item", kernel.NewTextRef("modern.chron.garage_maintained", map[string]kernel.ParamValue{
		"Vehicle": kernel.RefParam(p.VehicleName),
	}), nil)
	return nil
}

// --- 4. EnterCircuitRace (Legal Amateur / Pro Circuit Motorsport, CapPoolID purses) ---

type EnterCircuitRacePayload struct {
	VehicleID string `json:"vehicle_id"`
	Tier      string `json:"tier"` // amateur | pro
}

type enterCircuitRacePlan struct {
	ActorID     kernel.EntityID
	VehicleID   string
	VehicleName kernel.TextRef
	Spec        modern.CircuitRaceSpec
	FeeLocal    kernel.Amount
	WinLocal    kernel.Amount
	PodiumLocal kernel.Amount
	Currency    kernel.ResourceID
	WinOdds     float64
	PodiumOdds  float64
	DepthUSD    kernel.Amount
}

type enterCircuitRaceHandler struct{ eng *Engine }

func (h *enterCircuitRaceHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p EnterCircuitRacePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	tier := p.Tier
	if tier == "" {
		tier = modern.RaceTierAmateur
	}
	spec, okSpec := modern.LookupCircuitRaceSpec(tier)
	if !okSpec {
		return ActionPlan{}, fmt.Errorf("%w: invalid circuit race tier %q", ErrInvalidCommand, p.Tier)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot race while incarcerated"}
	}
	minAge := modern.MinCarLicenseAge(cc.ISO3)
	if pc.AgeYears < minAge {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: minAge, Detail: fmt.Sprintf("circuit racing requires age %d+ in %s", minAge, cc.ISO3)}
	}
	gc := h.eng.readGarageReadOnly(state, actor)
	if gc.LicenseSuspendedUntil > state.Clock.Tick || (pc.SuspendedCredUntil != nil && pc.SuspendedCredUntil["drivers_license"] > state.Clock.Tick) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "driving license is currently suspended"}
	}
	if hasRacedAtTick(gc, state.Clock.Tick) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: 1, Detail: "already entered a motorsport event this month"}
	}
	_, veh, okV := modern.FindGarageVehicle(gc, p.VehicleID)
	if !okV {
		return ActionPlan{}, fmt.Errorf("%w: vehicle %q not found in garage", ErrInvalidCommand, p.VehicleID)
	}
	if veh.Kind != modern.VehicleKindMotorbike {
		activeTags := h.eng.actorActiveCredTags(state, actor, cc.ISO3)
		if !slices.Contains(activeTags, "drivers_license") {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "requires license tag \"drivers_license\" for circuit racing"}
		}
	}
	if veh.Condition < spec.MinCondition {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: fmt.Sprintf("vehicle condition below %.0f%% minimum; service first", spec.MinCondition)}
	}
	if veh.TuningTier < spec.MinTuningTier {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: fmt.Sprintf("pro circuit requires tuning tier %d+", spec.MinTuningTier)}
	}

	resCcy := state.ReserveCurrency()
	feeLocal := modern.ConvertCurrencyFX(state, spec.EntryFeeUSD, resCcy, cc.Currency)
	winLocal := modern.ConvertCurrencyFX(state, spec.WinPurseUSD, resCcy, cc.Currency)
	podLocal := modern.ConvertCurrencyFX(state, spec.PodiumPurseUSD, resCcy, cc.Currency)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: feeLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for circuit track entry fee",
		}
	}

	inn := pc.Innate.Normalized()
	winOdds, podiumOdds := modern.ComputeCircuitRaceOdds(spec, veh, float64(inn.Physique), float64(inn.Luck))
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdEnterCircuitRace,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
				After:  h.eng.FormatDisplayMoney(balBefore-feeLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.garage_condition", nil),
				Before: fmt.Sprintf("%.0f%%", veh.Condition),
				After:  fmt.Sprintf("%.0f%%", kernel.Clamp(veh.Condition-spec.ConditionWear, 5, 100)),
				Delta:  fmt.Sprintf("-%.0f%%", spec.ConditionWear),
			},
		},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      spec.BasePodiumOdds,
			FinalOdds:     podiumOdds,
			Deterministic: false,
		},
		OnSuccess: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.race_purse", nil),
			Before: "—",
			After:  h.eng.FormatDisplayMoney(podLocal, cc.Currency) + "–" + h.eng.FormatDisplayMoney(winLocal, cc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(winLocal, cc.Currency),
		}},
		InternalData: enterCircuitRacePlan{
			ActorID:     actor.ID,
			VehicleID:   veh.ID,
			VehicleName: kernel.NewTextRef("modern.item."+veh.ItemID, nil),
			Spec:        spec,
			FeeLocal:    feeLocal,
			WinLocal:    winLocal,
			PodiumLocal: podLocal,
			Currency:    cc.Currency,
			WinOdds:     winOdds,
			PodiumOdds:  podiumOdds,
			DepthUSD:    city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *enterCircuitRaceHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(enterCircuitRacePlan)
	if !ok {
		return fmt.Errorf("%w: invalid enter_circuit_race plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	capPool := h.eng.CapPoolID
	if capPool == 0 {
		capPool = ws.Ledger.FXPoolID
	}
	if p.FeeLocal > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, capPool, p.Currency, p.Currency, p.FeeLocal, depth, "motorsport:circuit_entry"); err != nil {
			return err
		}
	}

	gc, _ := modern.SyncGarageFromItems(ws, ctx.Components, h.eng.Bundle, actor)
	idx, _, okV := modern.FindGarageVehicle(gc, p.VehicleID)
	if !okV {
		return fmt.Errorf("%w: vehicle %q missing during execute", ErrInvalidCommand, p.VehicleID)
	}
	gc.LastRaceTick = ws.Clock.Tick
	gc.CircuitLicense = true
	gc.Vehicles[idx].RacesEntered++
	gc.Vehicles[idx].Condition = kernel.Clamp(gc.Vehicles[idx].Condition-p.Spec.ConditionWear, 5.0, 100.0)

	u := ws.RNG.Float64()
	var purseLocal kernel.Amount
	var purseUSD kernel.Amount
	var resultKey string
	switch {
	case u < p.WinOdds:
		purseLocal = p.WinLocal
		purseUSD = p.Spec.WinPurseUSD
		gc.Vehicles[idx].Wins++
		gc.CareerCircuitWins++
		resultKey = "modern.chron.circuit_race_win"
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+p.Spec.RepRewardWin, -100, 100)
	case u < p.PodiumOdds:
		purseLocal = p.PodiumLocal
		purseUSD = p.Spec.PodiumPurseUSD
		resultKey = "modern.chron.circuit_race_podium"
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+p.Spec.RepRewardWin*0.5, -100, 100)
	default:
		resultKey = "modern.chron.circuit_race_finish"
	}
	if purseLocal > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, capPool, p.ActorID, p.Currency, purseLocal, "motorsport:circuit_purse", true); err != nil {
			return err
		}
		gc.TotalRacePursesUSD += purseUSD
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+p.Spec.StressDeltaTrack, 0, 100)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompGarage, gc); err != nil {
		return err
	}
	ctx.RecordChronicle("hobby", kernel.NewTextRef(resultKey, map[string]kernel.ParamValue{
		"Vehicle": kernel.RefParam(p.VehicleName),
		"Purse":   kernel.MoneyValParam(purseLocal, p.Currency),
	}), nil)
	return nil
}

// --- 5. EnterStreetRace (Underground Wagers, Heat, Suspension, Crash Risk; 100% Suppressed in Classroom Mode) ---

type EnterStreetRacePayload struct {
	VehicleID string        `json:"vehicle_id"`
	WagerUSD  kernel.Amount `json:"wager_usd"`
}

type enterStreetRacePlan struct {
	ActorID       kernel.EntityID
	VehicleID     string
	VehicleName   kernel.TextRef
	WagerUSD      kernel.Amount
	WagerLocal    kernel.Amount
	FineLocal     kernel.Amount
	Currency      kernel.ResourceID
	HouseholdPool kernel.EntityID
	TreasuryID    kernel.EntityID
	DepthUSD      kernel.Amount
	WinOdds       float64
	BustRisk      float64
	CrashRisk     float64
}

type enterStreetRaceHandler struct{ eng *Engine }

func (h *enterStreetRaceHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if h.eng.ContentFilter() == "classroom" {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "street racing is disabled in classroom mode",
		}
	}
	var p EnterStreetRacePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.WagerUSD < modern.StreetRaceMinWagerUSD || p.WagerUSD > modern.StreetRaceMaxWagerUSD {
		return ActionPlan{}, fmt.Errorf("%w: street race wager must be between $500 and $25,000", ErrInvalidCommand)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot street race while incarcerated"}
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "street racing requires age 18+"}
	}
	gc := h.eng.readGarageReadOnly(state, actor)
	if hasRacedAtTick(gc, state.Clock.Tick) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: 1, Detail: "already entered a race this month"}
	}
	_, veh, okV := modern.FindGarageVehicle(gc, p.VehicleID)
	if !okV {
		return ActionPlan{}, fmt.Errorf("%w: vehicle %q not found in garage", ErrInvalidCommand, p.VehicleID)
	}
	if veh.Condition < 30.0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "vehicle condition below 30%; repair before street racing"}
	}

	resCcy := state.ReserveCurrency()
	wagerLocal := modern.ConvertCurrencyFX(state, p.WagerUSD, resCcy, cc.Currency)
	fineLocal := modern.ConvertCurrencyFX(state, max(p.WagerUSD/2, 100_000), resCcy, cc.Currency)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, wagerLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: wagerLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for underground street race wager",
		}
	}

	inn := pc.Innate.Normalized()
	winOdds, bustRisk, crashRisk := modern.ComputeStreetRaceProfile(veh, float64(inn.Physique), pc.IllicitHeat, float64(inn.Luck))
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdEnterStreetRace,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
				After:  h.eng.FormatDisplayMoney(balBefore-wagerLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(wagerLocal, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.heat", nil),
				Before: fmt.Sprintf("%.0f", pc.IllicitHeat),
				After:  fmt.Sprintf("%.0f", clampFloat(pc.IllicitHeat+10.0, 0, 100)),
				Delta:  "+10",
			},
		},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      0.42,
			FinalOdds:     winOdds,
			Deterministic: false,
		},
		OnSuccess: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.race_purse", nil),
			Before: "—",
			After:  h.eng.FormatDisplayMoney(wagerLocal*2, cc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(wagerLocal, cc.Currency),
		}},
		OnFailure: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.street_race_risk", nil),
			Before: "—",
			After:  fmt.Sprintf("Bust %.0f%% / Crash %.0f%%", bustRisk*100, crashRisk*100),
			Delta:  "License suspension & injury risk",
		}},
		InternalData: enterStreetRacePlan{
			ActorID:       actor.ID,
			VehicleID:     veh.ID,
			VehicleName:   kernel.NewTextRef("modern.item."+veh.ItemID, nil),
			WagerUSD:      p.WagerUSD,
			WagerLocal:    wagerLocal,
			FineLocal:     fineLocal,
			Currency:      cc.Currency,
			HouseholdPool: cc.HouseholdPoolID,
			TreasuryID:    cc.TreasuryID,
			DepthUSD:      city.MonthlyDepthUSD,
			WinOdds:       winOdds,
			BustRisk:      bustRisk,
			CrashRisk:     crashRisk,
		},
	}, nil
}

func (h *enterStreetRaceHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(enterStreetRacePlan)
	if !ok {
		return fmt.Errorf("%w: invalid enter_street_race plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if p.WagerLocal > 0 && p.HouseholdPool != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HouseholdPool, p.Currency, p.Currency, p.WagerLocal, depth, "crime:street_race_wager"); err != nil {
			return err
		}
	}

	gc, _ := modern.SyncGarageFromItems(ws, ctx.Components, h.eng.Bundle, actor)
	idx, _, okV := modern.FindGarageVehicle(gc, p.VehicleID)
	if !okV {
		return fmt.Errorf("%w: vehicle %q missing during execute", ErrInvalidCommand, p.VehicleID)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.IllicitHeat = clampFloat(pc.IllicitHeat+10.0, 0, 100)

	gc.LastRaceTick = ws.Clock.Tick
	gc.Vehicles[idx].RacesEntered++
	gc.Vehicles[idx].Condition = kernel.Clamp(gc.Vehicles[idx].Condition-12.0, 5.0, 100.0)

	uRace := ws.RNG.Float64()
	uBust := ws.RNG.Float64()
	uCrash := ws.RNG.Float64()

	// Crash injury hazard first.
	if uCrash < p.CrashRisk {
		gc.Vehicles[idx].Condition = kernel.Clamp(gc.Vehicles[idx].Condition-30.0, 5.0, 100.0)
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-14.0, 5, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+12.0, 0, 100)
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth)
		hc.Injury = &modern.InjuryCondition{
			Kind:          "fracture_moderate",
			Severity:      "moderate",
			MonthsLeft:    3,
			BandwidthPen:  10,
			EfficiencyPen: -0.20,
			PausesSports:  true,
			StartedAtTick: ws.Clock.Tick,
		}
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompHealth, hc)
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompGarage, gc)
		ctx.RecordChronicle("crime", kernel.NewTextRef("modern.chron.street_race_crash", map[string]kernel.ParamValue{
			"Vehicle": kernel.RefParam(p.VehicleName),
		}), nil)
		return nil
	}

	// Police bust: license suspension (6 months) + fine -> TreasuryID + heat spike.
	if uBust < p.BustRisk {
		pc.IllicitHeat = clampFloat(pc.IllicitHeat+12.0, 0, 100)
		if pc.SuspendedCredUntil == nil {
			pc.SuspendedCredUntil = make(map[string]kernel.Tick)
		}
		suspendUntil := ws.Clock.Tick + 6
		pc.SuspendedCredUntil["drivers_license"] = suspendUntil
		gc.LicenseSuspendedUntil = suspendUntil
		gc.Vehicles[idx].SuspendedUntilTick = suspendUntil
		if p.FineLocal > 0 && p.TreasuryID != 0 {
			pay := min(p.FineLocal, ws.Ledger.Balance(p.ActorID, p.Currency))
			if pay > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, pay, "crime:street_race_fine", false)
			}
		}
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+10.0, 0, 100)
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompGarage, gc)
		ctx.RecordChronicle("crime", kernel.NewTextRef("modern.chron.street_race_busted", map[string]kernel.ParamValue{
			"Vehicle": kernel.RefParam(p.VehicleName),
			"Months":  kernel.IntParam(6),
		}), nil)
		return nil
	}

	// Clean race outcome: win pays 2x wager from HouseholdPoolID (net +1x wager).
	if uRace < p.WinOdds {
		grossWin, _ := kernel.MulDiv(p.WagerLocal, 2, 1)
		if grossWin > 0 && p.HouseholdPool != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HouseholdPool, p.ActorID, p.Currency, grossWin, "crime:street_race_payout", true); err != nil {
				return err
			}
		}
		gc.Vehicles[idx].Wins++
		gc.CareerStreetWins++
		gc.TotalRacePursesUSD += p.WagerUSD
		pc.UnderworldRep = clampFloat(pc.UnderworldRep+2.5, 0, 100)
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompGarage, gc)
		ctx.RecordChronicle("crime", kernel.NewTextRef("modern.chron.street_race_win", map[string]kernel.ParamValue{
			"Vehicle": kernel.RefParam(p.VehicleName),
			"Purse":   kernel.MoneyValParam(p.WagerLocal, p.Currency),
		}), nil)
		return nil
	}

	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4.0, 0, 100)
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompGarage, gc)
	ctx.RecordChronicle("crime", kernel.NewTextRef("modern.chron.street_race_loss", map[string]kernel.ParamValue{
		"Vehicle": kernel.RefParam(p.VehicleName),
	}), nil)
	return nil
}

// --- 6. GambleSession (Abstract Regulated Gambling, Strictly Negative EV, Zero Positive Stress Buffs, Classroom Suppressed) ---

type GambleSessionPayload struct {
	StakeUSD    kernel.Amount   `json:"stake_usd"`
	GameProfile string          `json:"game_profile"`          // table_low_edge | slots_standard | high_roller
	BusinessID  kernel.EntityID `json:"business_id,omitempty"` // optional owned casino clearing pool
}

type gambleSessionPlan struct {
	ActorID       kernel.EntityID
	Spec          modern.GamblingProfileSpec
	StakeUSD      kernel.Amount
	StakeLocal    kernel.Amount
	Currency      kernel.ResourceID
	Counterparty  kernel.EntityID
	DepthUSD      kernel.Amount
	NetWorthUSD   kernel.Amount
	SessionsPrior int
}

type gambleSessionHandler struct{ eng *Engine }

func (h *gambleSessionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if h.eng.ContentFilter() == "classroom" {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "gambling is disabled in classroom mode",
		}
	}
	var p GambleSessionPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	profID := p.GameProfile
	if profID == "" {
		profID = modern.GambleProfileTableLowEdge
	}
	spec, okSpec := modern.LookupGamblingProfile(profID)
	if !okSpec {
		return ActionPlan{}, fmt.Errorf("%w: unknown gambling profile %q", ErrInvalidCommand, p.GameProfile)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot gamble while incarcerated"}
	}
	minAge := modern.MinGamblingAge(cc.ISO3)
	if pc.AgeYears < minAge {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: minAge, Detail: fmt.Sprintf("legal gambling requires age %d+ in %s", minAge, cc.ISO3)}
	}
	if !modern.IsCasinoJurisdictionLegal(cc.ISO3) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: fmt.Sprintf("regulated gambling is prohibited in %s", cc.ISO3)}
	}
	if p.StakeUSD < spec.MinStakeUSD || p.StakeUSD > spec.MaxStakeUSD {
		return ActionPlan{}, fmt.Errorf("%w: stake out of bounds for %s", ErrInvalidCommand, spec.ID)
	}

	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	sessionsPrior := 0
	var monthlyLoss kernel.Amount
	var lossLimit kernel.Amount
	if hc.Gambling != nil {
		if hc.Gambling.SelfExcludedUntilTick > state.Clock.Tick {
			left := int(hc.Gambling.SelfExcludedUntilTick - state.Clock.Tick)
			return ActionPlan{}, &ActionBlockedError{
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: left,
				Detail:         fmt.Sprintf("voluntary gambling self-exclusion active (%d months remaining)", left),
			}
		}
		if hc.Gambling.LastSessionTick == state.Clock.Tick {
			sessionsPrior = hc.Gambling.MonthlySessions
			monthlyLoss = hc.Gambling.MonthlyNetLossUSD
		}
		lossLimit = hc.Gambling.MonthlyLossLimitUSD
	}
	if sessionsPrior >= modern.MaxMonthlyGamblingSessions {
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: 1,
			Detail:         fmt.Sprintf("monthly gambling session cap reached (%d/%d)", sessionsPrior, modern.MaxMonthlyGamblingSessions),
		}
	}
	if lossLimit > 0 && monthlyLoss >= lossLimit {
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusBlocked,
			CooldownMonths: 1,
			Detail:         "monthly responsible-gambling loss limit reached",
		}
	}

	counterparty := cc.HouseholdPoolID
	if p.BusinessID != 0 {
		bizEnt := state.Entities.Get(p.BusinessID)
		if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
			return ActionPlan{}, fmt.Errorf("%w: invalid casino business %d", ErrInvalidCommand, p.BusinessID)
		}
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
		if !okF || !modern.IsCasinoArchetype(fc.Archetype) {
			return ActionPlan{}, fmt.Errorf("%w: business %d is not a casino venue", ErrInvalidCommand, p.BusinessID)
		}
		if fc.CasinoCompliance != nil && fc.CasinoCompliance.SuspendedUntilTick > state.Clock.Tick {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "casino venue is currently suspended"}
		}
		counterparty = bizEnt.ID
	}

	resCcy := state.ReserveCurrency()
	stakeLocal := modern.ConvertCurrencyFX(state, p.StakeUSD, resCcy, cc.Currency)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, stakeLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: stakeLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for gambling stake",
		}
	}

	nwUSD := modern.EstimateNetWorthUSD(state, h.eng.Components, actor.ID)
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	evLossLocal, _ := kernel.MulDiv(stakeLocal, int64(math.Round(spec.HouseEdgePct*100)), 10_000)
	return ActionPlan{
		CommandType: CmdGambleSession,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.gambling_stake", nil),
				Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
				After:  h.eng.FormatDisplayMoney(balBefore-stakeLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(stakeLocal, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.gambling_ev", nil),
				Before: fmt.Sprintf("-%.0f%% EV", spec.HouseEdgePct),
				After:  "-" + h.eng.FormatDisplayMoney(evLossLocal, cc.Currency) + " exp.",
				Delta:  fmt.Sprintf("-%.0f%% house edge", spec.HouseEdgePct),
			},
		},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      spec.WinOdds,
			FinalOdds:     spec.WinOdds,
			Deterministic: false,
		},
		OnFailure: []PlanDelta{{
			Label: kernel.NewTextRef("modern.delta.gambling_risk", nil),
			Before: fmt.Sprintf("%.0f/100", func() float64 {
				if hc.Gambling != nil {
					return hc.Gambling.CompulsionRisk
				}
				return 0
			}()),
			After: "Compulsion & stress risk (zero stress relief)",
			Delta: fmt.Sprintf("+%.1f risk", spec.CompulsionDelta),
		}},
		InternalData: gambleSessionPlan{
			ActorID:       actor.ID,
			Spec:          spec,
			StakeUSD:      p.StakeUSD,
			StakeLocal:    stakeLocal,
			Currency:      cc.Currency,
			Counterparty:  counterparty,
			DepthUSD:      city.MonthlyDepthUSD,
			NetWorthUSD:   nwUSD,
			SessionsPrior: sessionsPrior,
		},
	}, nil
}

func (h *gambleSessionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(gambleSessionPlan)
	if !ok {
		return fmt.Errorf("%w: invalid gamble_session plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}

	// 1. Transfer stake to counterparty (HouseholdPoolID or owned casino business) via SFC.
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.Counterparty, p.Currency, p.Currency, p.StakeLocal, depth, "gambling:stake"); err != nil {
		return err
	}

	// 2. Resolve strictly negative-EV payout deterministically.
	u := ws.RNG.Float64()
	grossLocal, won := modern.ResolveGamblingPayout(p.Spec.ID, p.StakeLocal, u)
	grossUSD := modern.ConvertCurrencyFX(ws, grossLocal, p.Currency, ws.ReserveCurrency())
	if grossLocal > 0 {
		allowNeg := p.Counterparty != 0 && ws.Entities.Get(p.Counterparty) != nil && ws.Entities.Get(p.Counterparty).Kind == kernel.KindPool
		payout := grossLocal
		if !allowNeg {
			// Owned casino clears from its own balance; overflow backed by country household pool for SFC conservation.
			avail := ws.Ledger.Balance(p.Counterparty, p.Currency)
			if avail < payout {
				payout = avail
			}
		}
		if payout > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, p.Counterparty, p.ActorID, p.Currency, payout, "gambling:payout", allowNeg); err != nil {
				return err
			}
		}
	}

	// 3. Update GamblingState telemetry, compulsion risk, and stress (STRICTLY zero positive stress relief).
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth)
	if hc.Gambling == nil {
		hc.Gambling = &modern.GamblingState{}
	}
	g := hc.Gambling
	if g.LastSessionTick != ws.Clock.Tick {
		g.MonthlySessions = 0
		g.MonthlyNetLossUSD = 0
		g.LastLossResetTick = ws.Clock.Tick
	}
	g.MonthlySessions++
	g.LastSessionTick = ws.Clock.Tick
	g.TotalWageredUSD += p.StakeUSD
	g.TotalWonUSD += grossUSD
	if p.StakeUSD > grossUSD {
		g.MonthlyNetLossUSD += p.StakeUSD - grossUSD
	}

	riskDelta, stressDelta := modern.ComputeGamblingCompulsionDelta(p.Spec, p.StakeUSD, p.NetWorthUSD, g.MonthlySessions, won)
	g.CompulsionRisk = kernel.Clamp(g.CompulsionRisk+riskDelta, 0, 100)
	if g.CompulsionRisk >= 70.0 && !g.CompulsionActive {
		g.CompulsionActive = true
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.gambling_compulsion_onset", nil), nil)
	}
	if stressDelta > 0 {
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+stressDelta, 0, 100)
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompHealth, hc); err != nil {
		return err
	}

	if won && grossLocal >= p.StakeLocal {
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.gambling_win", map[string]kernel.ParamValue{
			"Profile": kernel.RefParam(kernel.NewTextRef("modern.gambling.profile."+p.Spec.ID, nil)),
			"Net":     kernel.MoneyValParam(grossLocal-p.StakeLocal, p.Currency),
		}), nil)
	} else {
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.gambling_loss", map[string]kernel.ParamValue{
			"Profile": kernel.RefParam(kernel.NewTextRef("modern.gambling.profile."+p.Spec.ID, nil)),
			"Stake":   kernel.MoneyValParam(p.StakeLocal, p.Currency),
		}), nil)
	}
	return nil
}

// --- 7. ToggleGamblingSelfExclusion (Voluntary Cooling-Off Lock, Loss Limit & Therapy Recovery) ---

type ToggleGamblingSelfExclusionPayload struct {
	Months              int           `json:"months,omitempty"`                 // 6..36 (default 12)
	StartTherapy        bool          `json:"start_therapy,omitempty"`          // enroll in behavioral gambling therapy
	MonthlyLossLimitUSD kernel.Amount `json:"monthly_loss_limit_usd,omitempty"` // optional hard monthly loss cap
}

type toggleGamblingSelfExclusionPlan struct {
	ActorID             kernel.EntityID
	Months              int
	UntilTick           kernel.Tick
	StartTherapy        bool
	MonthlyLossLimitUSD kernel.Amount
}

type toggleGamblingSelfExclusionHandler struct{ eng *Engine }

func (h *toggleGamblingSelfExclusionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ToggleGamblingSelfExclusionPayload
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
	months := p.Months
	if months <= 0 {
		months = 12
	}
	if months < 6 || months > 36 {
		return ActionPlan{}, fmt.Errorf("%w: self-exclusion months must be in [6, 36]", ErrInvalidCommand)
	}
	if p.MonthlyLossLimitUSD < 0 {
		return ActionPlan{}, fmt.Errorf("%w: monthly_loss_limit_usd cannot be negative", ErrInvalidCommand)
	}
	until := state.Clock.Tick + kernel.Tick(months)
	return ActionPlan{
		CommandType: CmdToggleGamblingSelfExclusion,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.gambling_self_exclusion", nil),
			Before: "—",
			After:  fmt.Sprintf("%dm lock", months),
			Delta:  fmt.Sprintf("%dm", months),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: toggleGamblingSelfExclusionPlan{
			ActorID:             actor.ID,
			Months:              months,
			UntilTick:           until,
			StartTherapy:        p.StartTherapy,
			MonthlyLossLimitUSD: p.MonthlyLossLimitUSD,
		},
	}, nil
}

func (h *toggleGamblingSelfExclusionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(toggleGamblingSelfExclusionPlan)
	if !ok {
		return fmt.Errorf("%w: invalid toggle_gambling_self_exclusion plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth)
	if hc.Gambling == nil {
		hc.Gambling = &modern.GamblingState{}
	}
	if p.UntilTick > hc.Gambling.SelfExcludedUntilTick {
		hc.Gambling.SelfExcludedUntilTick = p.UntilTick
	}
	if p.StartTherapy {
		hc.Gambling.InTherapy = true
	}
	if p.MonthlyLossLimitUSD > 0 {
		hc.Gambling.MonthlyLossLimitUSD = p.MonthlyLossLimitUSD
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompHealth, hc); err != nil {
		return err
	}
	ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.gambling_self_excluded", map[string]kernel.ParamValue{
		"Months": kernel.IntParam(int64(p.Months)),
	}), nil)
	return nil
}

// --- v2.13.0 Interrupt Resolver (Casino Compliance Audit & Gambling Compulsion) ---

func (e *Engine) resolveV2130Interrupt(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return
	}
	switch intr.StoryletID {
	case modern.StoryletCasinoAudit:
		bizEnt := ws.Entities.Get(intr.TargetID)
		if bizEnt == nil || !bizEnt.Alive {
			return
		}
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
		if !okF {
			return
		}
		if fc.CasinoCompliance == nil {
			fc.CasinoCompliance = &modern.CasinoComplianceState{LicenseActive: true, ComplianceScore: 80.0}
		}
		var treasuryID kernel.EntityID
		if ciEnt := ws.Entities.Get(fc.CityID); ciEnt != nil {
			if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](ciEnt, ctx.Components, modern.CompCity); okCi {
				if cEnt := ws.Entities.Get(ci.CountryID); cEnt != nil {
					if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC {
						treasuryID = cc.TreasuryID
					}
				}
			}
		}
		if choiceID == "pay_compliance_upgrade" && intr.Amount > 0 && treasuryID != 0 {
			pay := min(intr.Amount, ws.Ledger.Balance(bizEnt.ID, fc.Currency))
			if pay > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, bizEnt.ID, treasuryID, fc.Currency, pay, "business:casino_compliance_upgrade", false)
			}
			fc.CasinoCompliance.ComplianceScore = kernel.Clamp(fc.CasinoCompliance.ComplianceScore+14.0, 0, 100)
			ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.casino_audit_upgraded", map[string]kernel.ParamValue{
				"Business": kernel.EntityParam(bizEnt.ID),
			}), nil)
		} else {
			if fc.CasinoCompliance.ComplianceScore < 55.0 {
				fc.CasinoCompliance.AuditViolations++
				fc.CasinoCompliance.SuspendedUntilTick = ws.Clock.Tick + 2
				ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.casino_audit_suspended", map[string]kernel.ParamValue{
					"Business": kernel.EntityParam(bizEnt.ID),
				}), nil)
			} else {
				fc.CasinoCompliance.ComplianceScore = kernel.Clamp(fc.CasinoCompliance.ComplianceScore+5.0, 0, 100)
				ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.casino_audit_passed", map[string]kernel.ParamValue{
					"Business": kernel.EntityParam(bizEnt.ID),
				}), nil)
			}
		}
		_ = kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc)

	case modern.StoryletGamblingComp:
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth)
		if hc.Gambling == nil {
			hc.Gambling = &modern.GamblingState{}
		}
		switch choiceID {
		case "start_therapy":
			hc.Gambling.InTherapy = true
			hc.Gambling.SelfExcludedUntilTick = max(hc.Gambling.SelfExcludedUntilTick, ws.Clock.Tick+6)
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.gambling_self_excluded", map[string]kernel.ParamValue{
				"Months": kernel.IntParam(6),
			}), nil)
		case "ignore_warning":
			hc.Gambling.CompulsionRisk = kernel.Clamp(hc.Gambling.CompulsionRisk+6.0, 0, 100)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4.0, 0, 100)
		default:
			// self_exclude_free (Choices[0])
			hc.Gambling.SelfExcludedUntilTick = max(hc.Gambling.SelfExcludedUntilTick, ws.Clock.Tick+12)
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.gambling_self_excluded", map[string]kernel.ParamValue{
				"Months": kernel.IntParam(12),
			}), nil)
		}
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompHealth, hc)
	}
}

// --- Read-Only Views: QueryGarage & QueryGambling ---

// GarageVehicleRow is a UI-safe projection of one owned vehicle in CompGarage.
type GarageVehicleRow struct {
	ID                  string
	ItemEntityID        kernel.EntityID
	ItemID              string
	Name                string
	Kind                string
	KindLabel           string
	Condition           float64
	TuningTier          int
	CurrentValueUSD     kernel.Amount
	TradeInCreditUSD    kernel.Amount
	ClassicAppreciation float64
	RacesEntered        int
	Wins                int
	TuneCostUSD         kernel.Amount
	MaintainCostUSD     kernel.Amount
	CanTune             bool
	CanMaintain         bool
	CanCircuitRace      bool
	CanStreetRace       bool
}

// GarageView is the complete UI-safe projection for query.garage and TUI/WebUI Garage panels.
type GarageView struct {
	CountryISO3         string
	MinCarLicenseAge    int
	MinMopedLicenseAge  int
	HasDriversLicense   bool
	LicenseSuspended    bool
	SuspendedMonthsLeft int
	ClassroomSuppressed bool
	VehicleCount        int
	MaxVehicles         int
	MonthlyStorageUSD   kernel.Amount
	CareerCircuitWins   int
	CareerStreetWins    int
	TotalRacePursesUSD  kernel.Amount
	CanRaceThisMonth    bool
	Vehicles            []GarageVehicleRow
	TradeInTargets      []string
}

// GamblingProfileRow describes one strictly negative-EV gambling profile for UI/RPC display.
type GamblingProfileRow struct {
	ID           string
	Label        string
	HouseEdgePct float64
	ExpectedROI  float64
	MinStakeUSD  kernel.Amount
	MaxStakeUSD  kernel.Amount
	WinOdds      float64
}

// GamblingView is the complete UI-safe projection for query.gambling and contextual Crime/Gambling UI.
type GamblingView struct {
	CountryISO3         string
	ClassroomSuppressed bool
	JurisdictionLegal   bool
	MinGamblingAge      int
	Eligible            bool
	TotalWageredUSD     kernel.Amount
	TotalWonUSD         kernel.Amount
	MonthlySessions     int
	MaxMonthlySessions  int
	CompulsionRisk      float64
	CompulsionActive    bool
	SelfExcluded        bool
	SelfExcludedMonths  int
	InTherapy           bool
	MonthlyLossLimitUSD kernel.Amount
	MonthlyNetLossUSD   kernel.Amount
	Profiles            []GamblingProfileRow
}

// QueryGarage returns the read-only Garage, Country Driving Age & Motorsport projection.
func (e *Engine) QueryGarage(lang string) GarageView {
	ws := e.State
	actor, pc, _, cc, err := e.activeActorContext(ws)
	if err != nil {
		return GarageView{MaxVehicles: modern.MaxGarageVehicles}
	}
	gc := e.readGarageReadOnly(ws, actor)
	activeTags := e.actorActiveCredTags(ws, actor, cc.ISO3)
	hasDL := slices.Contains(activeTags, "drivers_license")
	suspUntil := gc.LicenseSuspendedUntil
	if pc.SuspendedCredUntil != nil && pc.SuspendedCredUntil["drivers_license"] > suspUntil {
		suspUntil = pc.SuspendedCredUntil["drivers_license"]
	}
	suspLeft := 0
	if suspUntil > ws.Clock.Tick {
		suspLeft = int(suspUntil - ws.Clock.Tick)
	}
	classroom := e.ContentFilter() == "classroom"
	canRaceNow := !hasRacedAtTick(gc, ws.Clock.Tick) && pc.LegalStatus != modern.LegalStatusIncarcerated
	minCarAge := modern.MinCarLicenseAge(cc.ISO3)
	minMopAge := modern.MinMopedLicenseAge(cc.ISO3)

	rows := make([]GarageVehicleRow, 0, len(gc.Vehicles))
	for _, v := range gc.Vehicles {
		name := e.RenderTextRef(lang, kernel.NewTextRef("modern.item."+v.ItemID, nil))
		kindLbl := e.RenderTextRef(lang, kernel.NewTextRef("modern.garage.kind."+v.Kind, nil))
		tuneCost := modern.VehicleTuneCostUSD(v, v.TuningTier+1)
		maintCost := modern.VehicleMaintainCostUSD(v)
		canCircuit := canRaceNow && suspLeft == 0 && pc.AgeYears >= minCarAge && v.Condition >= 35 && (v.Kind == modern.VehicleKindMotorbike || hasDL)
		canStreet := !classroom && canRaceNow && pc.AgeYears >= 18 && v.Condition >= 30
		rows = append(rows, GarageVehicleRow{
			ID:                  v.ID,
			ItemEntityID:        v.ItemEntityID,
			ItemID:              v.ItemID,
			Name:                name,
			Kind:                v.Kind,
			KindLabel:           kindLbl,
			Condition:           v.Condition,
			TuningTier:          v.TuningTier,
			CurrentValueUSD:     modern.EstimateVehicleCurrentValueUSD(v, ws.Clock.Tick),
			TradeInCreditUSD:    modern.EstimateVehicleTradeInValueUSD(v, ws.Clock.Tick),
			ClassicAppreciation: v.ClassicAppreciation,
			RacesEntered:        v.RacesEntered,
			Wins:                v.Wins,
			TuneCostUSD:         tuneCost,
			MaintainCostUSD:     maintCost,
			CanTune:             v.TuningTier < modern.MaxVehicleTuningTier,
			CanMaintain:         v.Condition < 99.5,
			CanCircuitRace:      canCircuit,
			CanStreetRace:       canStreet,
		})
	}
	return GarageView{
		CountryISO3:         cc.ISO3,
		MinCarLicenseAge:    minCarAge,
		MinMopedLicenseAge:  minMopAge,
		HasDriversLicense:   hasDL,
		LicenseSuspended:    suspLeft > 0,
		SuspendedMonthsLeft: suspLeft,
		ClassroomSuppressed: classroom,
		VehicleCount:        len(rows),
		MaxVehicles:         modern.MaxGarageVehicles,
		MonthlyStorageUSD:   modern.GarageMonthlyStorageUpkeepUSD(gc),
		CareerCircuitWins:   gc.CareerCircuitWins,
		CareerStreetWins:    gc.CareerStreetWins,
		TotalRacePursesUSD:  gc.TotalRacePursesUSD,
		CanRaceThisMonth:    canRaceNow,
		Vehicles:            rows,
		TradeInTargets:      []string{"commuter_scooter_moto", "used_economy_car", "commuter_car", "ev_crossover", "luxury_suv", "sports_coupe"},
	}
}

// QueryGambling returns the read-only Regulated Gambling & Self-Exclusion projection.
func (e *Engine) QueryGambling(lang string) GamblingView {
	ws := e.State
	actor, pc, _, cc, err := e.activeActorContext(ws)
	if err != nil {
		return GamblingView{MaxMonthlySessions: modern.MaxMonthlyGamblingSessions}
	}
	classroom := e.ContentFilter() == "classroom"
	legal := modern.IsCasinoJurisdictionLegal(cc.ISO3)
	minAge := modern.MinGamblingAge(cc.ISO3)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	v := GamblingView{
		CountryISO3:         cc.ISO3,
		ClassroomSuppressed: classroom,
		JurisdictionLegal:   legal,
		MinGamblingAge:      minAge,
		MaxMonthlySessions:  modern.MaxMonthlyGamblingSessions,
	}
	if hc.Gambling != nil {
		g := hc.Gambling
		v.TotalWageredUSD = g.TotalWageredUSD
		v.TotalWonUSD = g.TotalWonUSD
		if g.LastSessionTick == ws.Clock.Tick {
			v.MonthlySessions = g.MonthlySessions
			v.MonthlyNetLossUSD = g.MonthlyNetLossUSD
		}
		v.CompulsionRisk = g.CompulsionRisk
		v.CompulsionActive = g.CompulsionActive
		if g.SelfExcludedUntilTick > ws.Clock.Tick {
			v.SelfExcluded = true
			v.SelfExcludedMonths = int(g.SelfExcludedUntilTick - ws.Clock.Tick)
		}
		v.InTherapy = g.InTherapy
		v.MonthlyLossLimitUSD = g.MonthlyLossLimitUSD
	}
	v.Eligible = !classroom && legal && pc.AgeYears >= minAge && !v.SelfExcluded &&
		pc.LegalStatus != modern.LegalStatusIncarcerated && v.MonthlySessions < modern.MaxMonthlyGamblingSessions &&
		(v.MonthlyLossLimitUSD <= 0 || v.MonthlyNetLossUSD < v.MonthlyLossLimitUSD)
	if !classroom {
		for _, pid := range []string{
			modern.GambleProfileTableLowEdge,
			modern.GambleProfileSlotsStandard,
			modern.GambleProfileHighRoller,
		} {
			if spec, ok := modern.LookupGamblingProfile(pid); ok {
				v.Profiles = append(v.Profiles, GamblingProfileRow{
					ID:           spec.ID,
					Label:        e.RenderTextRef(lang, kernel.NewTextRef("modern.gambling.profile."+spec.ID, nil)),
					HouseEdgePct: spec.HouseEdgePct,
					ExpectedROI:  spec.ExpectedROI,
					MinStakeUSD:  spec.MinStakeUSD,
					MaxStakeUSD:  spec.MaxStakeUSD,
					WinOdds:      spec.WinOdds,
				})
			}
		}
	}
	return v
}
