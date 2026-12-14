package sim

import (
	"encoding/json"
	"fmt"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
)

const CmdDesignateHeirloom = "designate_heirloom"

type DesignateHeirloomPayload struct {
	ItemEntityID kernel.EntityID `json:"item_entity_id"`
	Designate    *bool           `json:"designate,omitempty"`
}

type designateHeirloomPlan struct {
	ActorID   kernel.EntityID
	ItemID    kernel.EntityID
	DefID     string
	Designate bool
	OwnerEN   string
	OwnerRU   string
}

type designateHeirloomHandler struct{ eng *Engine }

func (h *designateHeirloomHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p DesignateHeirloomPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor := state.Entities.Get(state.ActiveActorID)
	if actor == nil || !actor.Alive {
		return ActionPlan{}, fmt.Errorf("%w: no living active character", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if !hasPC {
		return ActionPlan{}, fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if p.ItemEntityID == 0 || len(state.Graph.FindBetween(actor.ID, p.ItemEntityID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Owned item",
			PrereqTextRU: "Вещь в собственности",
			Detail:       "item_not_heirloom_eligible",
		}
	}
	itemEnt := state.Entities.Get(p.ItemEntityID)
	if itemEnt == nil || !itemEnt.Alive || itemEnt.Kind != kernel.KindItem {
		return ActionPlan{}, fmt.Errorf("%w: invalid item entity %d", ErrInvalidCommand, p.ItemEntityID)
	}
	ic, hasIC, _ := kernel.GetComponent[modern.ItemComponent](itemEnt, h.eng.Components, modern.CompItem)
	if !hasIC {
		return ActionPlan{}, fmt.Errorf("%w: item missing component", ErrInvalidCommand)
	}
	surf := ic.Surface
	if surf == "" && h.eng.Bundle != nil {
		if def, okD := h.eng.Bundle.Items[ic.DefID]; okD {
			surf = string(def.Surface)
		}
	}
	icCheck := ic
	icCheck.Surface = surf
	if !modern.CanDesignateHeirloom(icCheck) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "item_not_heirloom_eligible",
		}
	}

	nextState := !ic.IsHeirloom
	if p.Designate != nil {
		nextState = *p.Designate
	}
	beforeKey := "modern.heirloom.unmarked"
	afterKey := "modern.heirloom.marked"
	if ic.IsHeirloom {
		beforeKey = "modern.heirloom.marked"
	}
	if !nextState {
		afterKey = "modern.heirloom.unmarked"
	}
	deltas := []PlanDelta{{
		Label:     kernel.NewTextRef("modern.delta.heirloom", nil),
		Before:    h.eng.RenderTextRef("en", kernel.NewTextRef(beforeKey, nil)),
		BeforeRef: textRefPtr(beforeKey, nil),
		After:     h.eng.RenderTextRef("en", kernel.NewTextRef(afterKey, nil)),
		AfterRef:  textRefPtr(afterKey, nil),
		Delta:     h.eng.RenderTextRef("en", kernel.NewTextRef(afterKey, nil)),
		DeltaRef:  textRefPtr(afterKey, nil),
	}}
	return ActionPlan{
		CommandType:      CmdDesignateHeirloom,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: designateHeirloomPlan{
			ActorID:   actor.ID,
			ItemID:    itemEnt.ID,
			DefID:     ic.DefID,
			Designate: nextState,
			OwnerEN:   pc.FullNameEN,
			OwnerRU:   pc.FullNameRU,
		},
	}, nil
}

func (h *designateHeirloomHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(designateHeirloomPlan)
	if !ok {
		return fmt.Errorf("%w: invalid designate_heirloom plan", ErrInvalidCommand)
	}
	ws := ctx.State
	itemEnt := ws.Entities.Get(p.ItemID)
	if itemEnt == nil || !itemEnt.Alive {
		return fmt.Errorf("%w: missing item entity", ErrInvalidCommand)
	}
	ic, hasIC, _ := kernel.GetComponent[modern.ItemComponent](itemEnt, ctx.Components, modern.CompItem)
	if !hasIC {
		return fmt.Errorf("%w: missing item component", ErrInvalidCommand)
	}
	ic.IsHeirloom = p.Designate
	if p.Designate {
		if ic.HeirloomOriginID == 0 {
			ic.HeirloomOriginID = p.ActorID
			ic.HeirloomOriginNameEN = p.OwnerEN
			ic.HeirloomOriginNameRU = p.OwnerRU
			ic.HeirloomFoundedTick = ws.Clock.Tick
		}
		if ic.HeirloomGenCount <= 0 {
			ic.HeirloomGenCount = 1
		}
	}
	if err := kernel.SetComponent(itemEnt, ctx.Components, modern.CompItem, ic); err != nil {
		return err
	}
	chronKey := "modern.chron.heirloom_unmarked"
	if p.Designate {
		chronKey = "modern.chron.heirloom_designated"
	}
	ctx.RecordChronicle("life", kernel.NewTextRef(chronKey, map[string]kernel.ParamValue{
		"Item": kernel.EntityParam(itemEnt.ID),
	}), nil)
	return nil
}

func migrateActorOwnedItemModifiers(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	cat kernel.WorldCatalog,
	fromID, toID, itemID kernel.EntityID,
) {
	if ws == nil || ws.Modifiers == nil {
		return
	}
	tag := fmt.Sprintf("item:%d", itemID)
	var ids []string
	for id, mod := range ws.Modifiers.Items {
		if mod.EntityID == fromID && mod.SourceTag == tag {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	moved := make([]kernel.Modifier, 0, len(ids))
	for _, id := range ids {
		mod := ws.Modifiers.Items[id]
		mod.EntityID = toID
		moved = append(moved, mod)
	}
	if len(moved) > 0 {
		ws.Modifiers.RemoveBySourceTag(tag)
		for _, m := range moved {
			_ = ws.Modifiers.Add(m)
		}
		return
	}
	if cat != nil && comps != nil {
		if itEnt := ws.Entities.Get(itemID); itEnt != nil {
			if ic, okIC, _ := kernel.GetComponent[modern.ItemComponent](itEnt, comps, modern.CompItem); okIC && ic.IsActivePaid() {
				if def, okD := cat.ItemDef(ic.DefID); okD {
					for i, gm := range def.GrantedModifiers {
						_ = ws.Modifiers.Add(kernel.Modifier{
							ID:        fmt.Sprintf("%s:%d", tag, i),
							EntityID:  toID,
							Stat:      gm.Stat,
							Op:        gm.Op,
							Value:     gm.Value,
							Source:    kernel.NewTextRef(def.NameKey, nil),
							SourceTag: tag,
						})
					}
				}
			}
		}
	}
}
