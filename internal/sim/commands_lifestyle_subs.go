package sim

import (
	"encoding/json"
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func (e *Engine) itemAggregateEffects(state *kernel.WorldState, actorID kernel.EntityID) modern.ItemAggregateEffects {
	if e == nil || state == nil || state.Entities == nil {
		return modern.ItemAggregateEffects{}
	}
	actor := state.Entities.Get(actorID)
	if actor == nil {
		return modern.ItemAggregateEffects{}
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	var pcPtr *modern.PersonComponent
	var cityPtr *modern.CityComponent
	var ccPtr *modern.CountryComponent
	var carPtr *modern.CareerComponent
	if okPC {
		pcPtr = &pc
		if cEnt := state.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			if ci, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okC {
				cityPtr = &ci
			}
		}
		if ctEnt := state.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
			if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okCC {
				ccPtr = &cc
			}
		}
	}
	if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
		carPtr = &car
	}
	return modern.AggregateActorItemEffects(state, e.Components, e.Bundle, actorID, cityPtr, ccPtr, pcPtr, carPtr)
}

func (e *Engine) medicalStoryletDiscount(state *kernel.WorldState, actor *kernel.Entity, st modern.StoryletDef) float64 {
	if actor == nil {
		return 0
	}
	if st.Category != "health" && st.ID != "health_scare" && st.ID != "burnout_warning" && st.ID != "stress_overwork_crisis" {
		return 0
	}
	return e.itemAggregateEffects(state, actor.ID).MedicalCostDiscount
}

func applyPercentDiscountAmount(amt kernel.Amount, disc float64) kernel.Amount {
	if amt <= 0 || disc <= 0 {
		return amt
	}
	if disc > 0.85 {
		disc = 0.85
	}
	keepBps := int64(math.Round((1.0 - disc) * 10_000))
	if scaled, err := kernel.MulDiv(amt, keepBps, 10_000); err == nil && scaled > 0 {
		return scaled
	}
	return amt
}

func (e *Engine) reconcileOwnedItemsOnLoad(simVersion string) {
	if e == nil || e.State == nil || e.State.Entities == nil || !kernel.SemVerLess(simVersion, "0.10.5") {
		return
	}
	ws := e.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		actor := ws.Entities.Get(pid)
		if actor == nil || !actor.Alive {
			continue
		}
		pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
		if !hasPC {
			continue
		}
		var city modern.CityComponent
		var cc modern.CountryComponent
		var cityPtr *modern.CityComponent
		var ccPtr *modern.CountryComponent
		var carPtr *modern.CareerComponent
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			if ci, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okC {
				city = ci
				cityPtr = &city
			}
		}
		if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
			if ctry, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okCC {
				cc = ctry
				ccPtr = &cc
			}
		}
		if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
			carPtr = &car
		}
		nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, pid)

		hasRetainerItem := false
		for _, edge := range ws.Graph.Outgoing(pid, kernel.RelOwns) {
			itEnt := ws.Entities.Get(edge.To)
			if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
				continue
			}
			ic, okIC, _ := kernel.GetComponent[modern.ItemComponent](itEnt, e.Components, modern.CompItem)
			if !okIC {
				continue
			}
			if ic.DefID == "tax_legal_retainer" {
				hasRetainerItem = true
			}
			def, hasDef := kernel.ItemDef{}, false
			if e.Bundle != nil {
				def, hasDef = e.Bundle.ItemDef(ic.DefID)
			}
			changed := false
			if ic.AcquiredTick == 0 && itEnt.CreatedAt > 0 {
				ic.AcquiredTick = itEnt.CreatedAt
				changed = true
			}
			if hasDef {
				surface := string(def.EffectiveSurface())
				if ic.Surface == "" {
					ic.Surface = surface
					if surface == string(kernel.SurfaceSubscription) {
						ic.SubscriptionActive = true
						ic.SubscribedMonths = 1
					}
					changed = true
				}
				if ic.Slot == "" && def.Slot != "" {
					ic.Slot = def.Slot
					changed = true
				}
				if ic.DepreciationPerMonth == 0 && def.DepreciationPerMonth > 0 {
					ic.DepreciationPerMonth = def.DepreciationPerMonth
					changed = true
				}
				if ic.AppreciationPerMonth == 0 && def.AppreciationPerMonth > 0 {
					ic.AppreciationPerMonth = def.AppreciationPerMonth
					changed = true
				}
				if ic.Surface == string(kernel.SurfaceSubscription) && ccPtr != nil {
					_, upLoc := modern.ComputeItemPricing(ws, e.Components, cityPtr, ccPtr, carPtr, def, nwUSD)
					if upLoc > 0 {
						ic.PurchasePrice = 0
						ic.UpkeepMonthly = upLoc
						ic.Currency = ccPtr.Currency
						ic.Liquidity = 0
						changed = true
					}
				}
				tag := fmt.Sprintf("item:%d", itEnt.ID)
				ws.Modifiers.RemoveBySourceTag(tag)
				if ic.IsActivePaid() {
					for i, m := range def.GrantedModifiers {
						_ = ws.Modifiers.Add(kernel.Modifier{
							ID:        fmt.Sprintf("%s:%d", tag, i),
							EntityID:  pid,
							Stat:      m.Stat,
							Op:        m.Op,
							Value:     m.Value,
							Source:    kernel.NewTextRef(def.NameKey, nil),
							SourceTag: tag,
						})
					}
				}
			}
			if changed {
				_ = kernel.SetComponent(itEnt, e.Components, modern.CompItem, ic)
			}
		}

		legacyContractActive := false
		if ws.Contracts != nil {
			contractsChanged := false
			for _, c := range ws.Contracts.ActiveOutflows() {
				if c.Payer == pid && c.Kind == "tax_retainer" {
					legacyContractActive = true
					c.Active = false
					contractsChanged = true
				}
			}
			if contractsChanged {
				ws.Contracts.RebuildIndexes()
			}
		}
		if (pc.TaxRetainerActive || legacyContractActive) && !hasRetainerItem && ccPtr != nil {
			upkeepLoc := kernel.Amount(32_000)
			if e.Bundle != nil {
				if retDef, okDef := e.Bundle.ItemDef("tax_legal_retainer"); okDef {
					if _, u := modern.ComputeItemPricing(ws, e.Components, cityPtr, ccPtr, carPtr, retDef, nwUSD); u > 0 {
						upkeepLoc = u
					}
				}
			}
			retEnt := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindItem,
				DefID:     "tax_legal_retainer",
				NameRef:   kernel.NewTextRef("modern.item.tax_legal_retainer", nil),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			_ = kernel.SetComponent(retEnt, e.Components, modern.CompItem, modern.ItemComponent{
				DefID:              "tax_legal_retainer",
				Surface:            string(kernel.SurfaceSubscription),
				Slot:               "legal_retainer",
				Currency:           ccPtr.Currency,
				PurchasePrice:      0,
				UpkeepMonthly:      upkeepLoc,
				Liquidity:          0,
				AcquiredTick:       ws.Clock.Tick,
				JurisdictionISO3:   ccPtr.ISO3,
				SubscriptionActive: true,
				SubscribedMonths:   1,
			})
			ws.Graph.Add(kernel.Relation{From: pid, To: retEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
			pc.TaxRetainerActive = true
			_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		}

		if e.Bundle != nil {
			modern.RebuildActorItemTags(ws, e.Components, e.Bundle, actor)
		}
	}
}

type CancelSubscriptionPayload struct {
	ItemID kernel.EntityID `json:"item_id,omitempty"`
	DefID  string          `json:"def_id,omitempty"`
}

type cancelSubscriptionPlan struct {
	ActorID kernel.EntityID
	ItemID  kernel.EntityID
	DefID   string
	RelID   kernel.RelationID
	NameRef kernel.TextRef
}

type cancelSubscriptionHandler struct{ eng *Engine }

func (h *cancelSubscriptionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CancelSubscriptionPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var targetEnt *kernel.Entity
	var targetIC modern.ItemComponent
	var relID kernel.RelationID
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		itEnt := state.Entities.Get(edge.To)
		if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
			continue
		}
		ic, okIC, _ := kernel.GetComponent[modern.ItemComponent](itEnt, h.eng.Components, modern.CompItem)
		if !okIC {
			continue
		}
		if p.ItemID != 0 && itEnt.ID != p.ItemID {
			continue
		}
		if p.DefID != "" && ic.DefID != p.DefID {
			continue
		}
		surface := ic.Surface
		if surface == "" && h.eng.Bundle != nil {
			if def, hasDef := h.eng.Bundle.ItemDef(ic.DefID); hasDef {
				surface = string(def.EffectiveSurface())
			}
		}
		if surface == string(kernel.SurfaceSubscription) && ic.SubscriptionActive {
			targetEnt = itEnt
			targetIC = ic
			relID = edge.ID
			break
		}
	}
	if targetEnt == nil {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted,
			Detail: "subscription is not active",
		}
	}
	return ActionPlan{
		CommandType: CmdCancelSubscription,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.subscription", nil),
			Before:    h.eng.RenderTextRef("en", targetEnt.NameRef),
			BeforeRef: &targetEnt.NameRef,
			After:     "Canceled",
			AfterRef:  textRefPtr("modern.preview.canceled", nil),
			Delta:     h.eng.FormatDisplayMoney(0, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: cancelSubscriptionPlan{
			ActorID: actor.ID,
			ItemID:  targetEnt.ID,
			DefID:   targetIC.DefID,
			RelID:   relID,
			NameRef: targetEnt.NameRef,
		},
	}, nil
}

func (h *cancelSubscriptionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(cancelSubscriptionPlan)
	if !ok {
		return fmt.Errorf("%w: invalid cancel_subscription plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	ent := ctx.State.Entities.Get(p.ItemID)
	return h.eng.executeCancelSubscription(ctx, actor, ent, p.RelID, p.DefID, p.NameRef)
}

func (e *Engine) executeCancelSubscription(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	itemEnt *kernel.Entity,
	relID kernel.RelationID,
	defID string,
	nameRef kernel.TextRef,
) error {
	ws := ctx.State
	if itemEnt != nil {
		ws.Modifiers.RemoveBySourceTag(fmt.Sprintf("item:%d", itemEnt.ID))
		if ic, okIC, _ := kernel.GetComponent[modern.ItemComponent](itemEnt, ctx.Components, modern.CompItem); okIC {
			ic.SubscriptionActive = false
			ic.UpkeepLapsed = false
			ic.MissedUpkeepMonths = 0
			_ = kernel.SetComponent(itemEnt, ctx.Components, modern.CompItem, ic)
		}
		itemEnt.Alive = false
	}
	if relID != 0 {
		ws.Graph.Remove(relID)
	}
	if actor != nil {
		if defID == "tax_legal_retainer" {
			if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC && pc.TaxRetainerActive {
				pc.TaxRetainerActive = false
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			}
			if ws.Contracts != nil {
				changed := false
				for _, c := range ws.Contracts.ActiveOutflows() {
					if c.Payer == actor.ID && c.Kind == "tax_retainer" {
						c.Active = false
						changed = true
					}
				}
				if changed {
					ws.Contracts.RebuildIndexes()
				}
			}
		}
		modern.RebuildActorItemTags(ws, ctx.Components, e.Bundle, actor)
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.policy_canceled", map[string]kernel.ParamValue{
		"Item": kernel.RefParam(nameRef),
	}), nil)
	return nil
}

// --- 5. SetLifestyle ---

type SetLifestylePayload struct {
	Tier string `json:"tier"`
}

type setLifestylePlan struct {
	ActorID kernel.EntityID
	Tier    string
}

type setLifestyleHandler struct{ eng *Engine }

func (h *setLifestyleHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetLifestylePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	switch p.Tier {
	case modern.LifestyleFrugal, modern.LifestyleModest, modern.LifestyleComfortable, modern.LifestyleLuxury, modern.LifestyleUltra:
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown lifestyle tier %q", ErrInvalidCommand, p.Tier)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: "available from age 18",
		}
	}
	beforeRef := kernel.NewTextRef("modern.lifestyle."+pc.LifestyleTier, nil)
	afterRef := kernel.NewTextRef("modern.lifestyle."+p.Tier, nil)
	return ActionPlan{
		CommandType: CmdSetLifestyle,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.lifestyle", nil),
			Before:    pc.LifestyleTier,
			After:     p.Tier,
			Delta:     p.Tier,
			BeforeRef: &beforeRef,
			AfterRef:  &afterRef,
			DeltaRef:  &afterRef,
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setLifestylePlan{ActorID: actor.ID, Tier: p.Tier},
	}, nil
}

func (h *setLifestyleHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setLifestylePlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_lifestyle plan", ErrInvalidCommand)
	}
	ent := ctx.State.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
	pc.LifestyleTier = p.Tier
	if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.lifestyle", map[string]kernel.ParamValue{
		"Tier": kernel.RefParam(kernel.NewTextRef("modern.lifestyle."+p.Tier, nil)),
	}), nil)
	return nil
}
