package sim

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// Canonical v2.23.0 Wave N command identifiers.
const (
	CmdDismissWhim               = "dismiss_whim"
	CmdConfrontFear              = "confront_fear"
	CmdAddCustomGoal             = "add_custom_goal"
	CmdTakeLifeVow               = "take_life_vow"
	CmdResolveVowCrossroads      = "resolve_vow_crossroads"
	CmdSetLifeRhythm             = "set_life_rhythm"
	CmdToggleRitual              = "toggle_ritual"
	CmdStartPassionProject       = "start_passion_project"
	CmdAdvancePassionProject     = "advance_passion_project"
	CmdRenovatePropertyRoom      = "renovate_property_room"
	CmdSetPropertyDecor          = "set_property_decor"
	CmdAcquireCollectionPiece    = "acquire_collection_piece"
	CmdLoanCollectionToMuseum    = "loan_collection_to_museum"
	CmdEstablishHomestead        = "establish_homestead"
	CmdTendHomestead             = "tend_homestead"
	CmdSwitchAlternativeDwelling = "switch_alternative_dwelling"
)

func (e *Engine) registerV2230Commands() {
	e.RegisterCommand(CmdDismissWhim, &dismissWhimHandler{eng: e})
	e.RegisterCommand(CmdConfrontFear, &confrontFearHandler{eng: e})
	e.RegisterCommand(CmdAddCustomGoal, &addCustomGoalHandler{eng: e})
	e.RegisterCommand(CmdTakeLifeVow, &takeLifeVowHandler{eng: e})
	e.RegisterCommand(CmdResolveVowCrossroads, &resolveVowCrossroadsHandler{eng: e})
	e.RegisterCommand(CmdSetLifeRhythm, &setLifeRhythmHandler{eng: e})
	e.RegisterCommand(CmdToggleRitual, &toggleRitualHandler{eng: e})
	e.RegisterCommand(CmdStartPassionProject, &startPassionProjectHandler{eng: e})
	e.RegisterCommand(CmdAdvancePassionProject, &advancePassionProjectHandler{eng: e})
	e.RegisterCommand(CmdRenovatePropertyRoom, &renovatePropertyRoomHandler{eng: e})
	e.RegisterCommand(CmdSetPropertyDecor, &setPropertyDecorHandler{eng: e})
	e.RegisterCommand(CmdAcquireCollectionPiece, &acquireCollectionPieceHandler{eng: e})
	e.RegisterCommand(CmdLoanCollectionToMuseum, &loanCollectionToMuseumHandler{eng: e})
	e.RegisterCommand(CmdEstablishHomestead, &establishHomesteadHandler{eng: e})
	e.RegisterCommand(CmdTendHomestead, &tendHomesteadHandler{eng: e})
	e.RegisterCommand(CmdSwitchAlternativeDwelling, &switchAlternativeDwellingHandler{eng: e})
}

func (e *Engine) resolveV2230VowCrossroadsInterrupt(ctx *kernel.TickContext, storyletID, choiceID string) {
	vowID := strings.TrimPrefix(storyletID, "v2230_vow_crossroads:")
	if vowID == "" {
		return
	}
	resolution := "make_amends"
	if choiceID == "renounce" {
		resolution = "renounce"
	}
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !ok {
		return
	}
	applyVowCrossroadsResolution(ctx, actor, &pc, vowID, resolution)
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

func applyVowCrossroadsResolution(ctx *kernel.TickContext, actor *kernel.Entity, pc *modern.PersonComponent, vowID, resolution string) bool {
	idx := -1
	for i := range pc.LifeVows {
		if pc.LifeVows[i].ID == vowID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}
	vowRef := kernel.NewTextRef("modern.v2230.vow."+vowID+".name", nil)
	if resolution == "renounce" {
		pc.LifeVows = append(pc.LifeVows[:idx], pc.LifeVows[idx+1:]...)
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_vow_renounced", map[string]kernel.ParamValue{
			"Vow": kernel.RefParam(vowRef),
		}), nil)
	} else {
		pc.LifeVows[idx].Breached = false
		pc.LifeVows[idx].PendingCrossroads = false
		pc.LifeVows[idx].AmendsCount++
		pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
			Kind:        modern.MoodletVowSteadfast,
			Valence:     1,
			StressNudge: -1.0,
			CreatedTick: ctx.State.Clock.Tick,
			ExpiresTick: ctx.State.Clock.Tick + 3,
		}, ctx.State.Clock.Tick)
		actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]+1.5, 0, 100)
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_vow_amends", map[string]kernel.ParamValue{
			"Vow": kernel.RefParam(vowRef),
		}), nil)
	}
	return true
}

// --- 1. CmdDismissWhim ---

type DismissWhimPayload struct {
	WhimID string `json:"whim_id"`
}

type dismissWhimPlan struct {
	ActorID kernel.EntityID
	WhimID  string
}

type dismissWhimHandler struct{ eng *Engine }

func (h *dismissWhimHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p DismissWhimPayload
	if err := json.Unmarshal(raw, &p); err != nil || strings.TrimSpace(p.WhimID) == "" {
		return ActionPlan{}, fmt.Errorf("%w: whim_id required", ErrInvalidCommand)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	found := false
	for _, w := range pc.Whims {
		if w.ID == p.WhimID {
			found = true
			break
		}
	}
	if !found {
		return ActionPlan{}, fmt.Errorf("%w: whim not found", ErrInvalidCommand)
	}
	return ActionPlan{
		CommandType:  CmdDismissWhim,
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: dismissWhimPlan{ActorID: actor.ID, WhimID: p.WhimID},
	}, nil
}

func (h *dismissWhimHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(dismissWhimPlan)
	if !ok {
		return fmt.Errorf("%w: invalid dismiss_whim plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	pc, has, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !has {
		return ErrInvalidCommand
	}
	out := make([]modern.ActiveWhim, 0, len(pc.Whims))
	for _, w := range pc.Whims {
		if w.ID != p.WhimID {
			out = append(out, w)
		}
	}
	pc.Whims = out
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- 2. CmdConfrontFear ---

type ConfrontFearPayload struct {
	WhimID string `json:"whim_id"`
}

type confrontFearPlan struct {
	ActorID    kernel.EntityID
	WhimID     string
	TemplateID string
}

type confrontFearHandler struct{ eng *Engine }

func (h *confrontFearHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p ConfrontFearPayload
	if err := json.Unmarshal(raw, &p); err != nil || strings.TrimSpace(p.WhimID) == "" {
		return ActionPlan{}, fmt.Errorf("%w: whim_id required", ErrInvalidCommand)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	var tplID string
	for _, w := range pc.Whims {
		if w.ID == p.WhimID && w.Kind == modern.WhimKindFear && !w.Confronted {
			tplID = w.TemplateID
			break
		}
	}
	if tplID == "" {
		return ActionPlan{}, fmt.Errorf("%w: active fear not found", ErrInvalidCommand)
	}
	return ActionPlan{
		CommandType: CmdConfrontFear,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.v2230.moodlet.fear_confronted", nil),
				Before: "Active Fear",
				After:  "Confronted",
				Delta:  "+1 Resilience Moodlet",
			},
		},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: confrontFearPlan{ActorID: actor.ID, WhimID: p.WhimID, TemplateID: tplID},
	}, nil
}

func (h *confrontFearHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(confrontFearPlan)
	if !ok {
		return fmt.Errorf("%w: invalid confront_fear plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	pc, has, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !has {
		return ErrInvalidCommand
	}
	tick := ctx.State.Clock.Tick
	for i := range pc.Whims {
		if pc.Whims[i].ID == p.WhimID {
			pc.Whims[i].Confronted = true
			break
		}
	}
	pc.TotalWhimsFulfilled++
	pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
		Kind:        modern.MoodletFearConfronted,
		Valence:     1,
		StressNudge: -2.0,
		CreatedTick: tick,
		ExpiresTick: tick + 4,
	}, tick)
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
		ID:       fmt.Sprintf("fear_%s_%d", p.TemplateID, tick),
		Kind:     "fear_confronted",
		Tick:     tick,
		AgeYears: pc.AgeYears,
		CityID:   pc.ResidenceCityID,
		Tag:      p.TemplateID,
		Weight:   2,
	})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_fear_confronted", map[string]kernel.ParamValue{
		"Fear": kernel.RefParam(kernel.NewTextRef("modern.v2230.whim."+p.TemplateID, nil)),
	}), nil)
	return nil
}

// --- 3. CmdAddCustomGoal ---

type AddCustomGoalPayload struct {
	Title          string `json:"title"`
	MetricKind     string `json:"metric_kind"`
	TargetValue    int64  `json:"target_value"`
	DeadlineMonths int    `json:"deadline_months,omitempty"`
}

type addCustomGoalPlan struct {
	ActorID      kernel.EntityID
	Title        string
	MetricKind   string
	TargetValue  int64
	DeadlineTick kernel.Tick
}

type addCustomGoalHandler struct{ eng *Engine }

func (h *addCustomGoalHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p AddCustomGoalPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: invalid add_custom_goal payload", ErrInvalidCommand)
	}
	if !modern.IsValidGoalMetricKind(p.MetricKind) || p.TargetValue <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: valid metric_kind and positive target_value required", ErrInvalidCommand)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 12 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 12, Detail: "available from age 12"}
	}
	activeCnt := 0
	for _, g := range pc.CustomGoals {
		if !g.Completed {
			activeCnt++
		}
	}
	if activeCnt >= modern.MaxCustomGoals {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "maximum active custom goals reached"}
	}
	title := modern.SanitizeFreeText(p.Title, modern.MaxCustomTitleRunes)
	if title == "" {
		title = p.MetricKind
	}
	var dl kernel.Tick
	if p.DeadlineMonths > 0 {
		if p.DeadlineMonths > 600 {
			p.DeadlineMonths = 600
		}
		dl = state.Clock.Tick + kernel.Tick(p.DeadlineMonths)
	}
	return ActionPlan{
		CommandType: CmdAddCustomGoal,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.v2230_goal", nil),
				Before: fmt.Sprintf("%d/%d", activeCnt, modern.MaxCustomGoals),
				After:  fmt.Sprintf("%d/%d", activeCnt+1, modern.MaxCustomGoals),
				Delta:  title,
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: addCustomGoalPlan{
			ActorID: actor.ID, Title: title, MetricKind: p.MetricKind, TargetValue: p.TargetValue, DeadlineTick: dl,
		},
	}, nil
}

func (h *addCustomGoalHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(addCustomGoalPlan)
	if !ok {
		return fmt.Errorf("%w: invalid add_custom_goal plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	pc, has, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !has {
		return ErrInvalidCommand
	}
	g := modern.CustomGoal{
		ID:           fmt.Sprintf("goal_%d_%d", ctx.State.Clock.Tick, len(pc.CustomGoals)+1),
		Title:        p.Title,
		MetricKind:   p.MetricKind,
		TargetValue:  p.TargetValue,
		CreatedTick:  ctx.State.Clock.Tick,
		DeadlineTick: p.DeadlineTick,
	}
	pc.CustomGoals = append(pc.CustomGoals, g)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_custom_goal_added", map[string]kernel.ParamValue{
		"Title": kernel.StrParam(p.Title),
	}), nil)
	return nil
}

// --- 4. CmdTakeLifeVow ---

type TakeLifeVowPayload struct {
	VowID string `json:"vow_id"`
}

type takeLifeVowPlan struct {
	ActorID kernel.EntityID
	VowID   string
}

type takeLifeVowHandler struct{ eng *Engine }

func (h *takeLifeVowHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p TakeLifeVowPayload
	if err := json.Unmarshal(raw, &p); err != nil || !modern.IsValidLifeVow(p.VowID) {
		return ActionPlan{}, fmt.Errorf("%w: invalid vow_id", ErrInvalidCommand)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if len(pc.LifeVows) >= modern.MaxLifeVows {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "maximum active life vows reached (3)"}
	}
	for _, v := range pc.LifeVows {
		if v.ID == p.VowID {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "vow already active"}
		}
	}
	return ActionPlan{
		CommandType: CmdTakeLifeVow,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:    kernel.NewTextRef("modern.delta.v2230_vow", nil),
				Before:   fmt.Sprintf("%d/%d", len(pc.LifeVows), modern.MaxLifeVows),
				After:    fmt.Sprintf("%d/%d", len(pc.LifeVows)+1, modern.MaxLifeVows),
				DeltaRef: textRefPtr("modern.v2230.vow."+p.VowID+".name", nil),
			},
		},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: takeLifeVowPlan{ActorID: actor.ID, VowID: p.VowID},
	}, nil
}

func (h *takeLifeVowHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(takeLifeVowPlan)
	if !ok {
		return fmt.Errorf("%w: invalid take_life_vow plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	pc, has, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !has {
		return ErrInvalidCommand
	}
	pc.LifeVows = append(pc.LifeVows, modern.ActiveVow{
		ID:          p.VowID,
		StartedTick: ctx.State.Clock.Tick,
	})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_vow_taken", map[string]kernel.ParamValue{
		"Vow": kernel.RefParam(kernel.NewTextRef("modern.v2230.vow."+p.VowID+".name", nil)),
	}), nil)
	return nil
}

// --- 5. CmdResolveVowCrossroads ---

type ResolveVowCrossroadsPayload struct {
	VowID      string `json:"vow_id"`
	Resolution string `json:"resolution"` // "renounce" | "make_amends"
}

type resolveVowCrossroadsPlan struct {
	ActorID    kernel.EntityID
	VowID      string
	Resolution string
}

type resolveVowCrossroadsHandler struct{ eng *Engine }

func (h *resolveVowCrossroadsHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p ResolveVowCrossroadsPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: invalid resolve_vow_crossroads payload", ErrInvalidCommand)
	}
	if p.Resolution != "renounce" && p.Resolution != "make_amends" {
		return ActionPlan{}, fmt.Errorf("%w: resolution must be renounce or make_amends", ErrInvalidCommand)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	found := false
	for _, v := range pc.LifeVows {
		if v.ID == p.VowID {
			found = true
			break
		}
	}
	if !found {
		return ActionPlan{}, fmt.Errorf("%w: active vow not found", ErrInvalidCommand)
	}
	return ActionPlan{
		CommandType: CmdResolveVowCrossroads,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.v2230_vow", nil),
				Before: p.VowID,
				After:  p.Resolution,
				Delta:  p.Resolution,
			},
		},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: resolveVowCrossroadsPlan{ActorID: actor.ID, VowID: p.VowID, Resolution: p.Resolution},
	}, nil
}

func (h *resolveVowCrossroadsHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(resolveVowCrossroadsPlan)
	if !ok {
		return fmt.Errorf("%w: invalid resolve_vow_crossroads plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	pc, has, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !has {
		return ErrInvalidCommand
	}
	applyVowCrossroadsResolution(ctx, actor, &pc, p.VowID, p.Resolution)
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- 6. CmdSetLifeRhythm ---

type SetLifeRhythmPayload struct {
	Blocks      [6]uint8 `json:"blocks"`
	PresetFocus string   `json:"preset_focus,omitempty"`
	ResetLegacy bool     `json:"reset_legacy,omitempty"`
}

type setLifeRhythmPlan struct {
	ActorID     kernel.EntityID
	Alloc       *[6]uint8
	PresetFocus kernel.FocusMode
}

type setLifeRhythmHandler struct{ eng *Engine }

func (h *setLifeRhythmHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p SetLifeRhythmPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: invalid set_life_rhythm payload", ErrInvalidCommand)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if p.ResetLegacy {
		return ActionPlan{
			CommandType: CmdSetLifeRhythm,
			GuaranteedDeltas: []PlanDelta{
				{Label: kernel.NewTextRef("modern.delta.v2230_rhythm", nil), Before: "Custom", After: "FocusMode", Delta: "Reset"},
			},
			Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: setLifeRhythmPlan{ActorID: actor.ID, Alloc: nil},
		}, nil
	}
	blocks := p.Blocks
	var preset kernel.FocusMode
	if p.PresetFocus != "" {
		preset = kernel.FocusMode(p.PresetFocus)
		blocks = modern.FocusModeToRoutineAlloc(preset)
	}
	if !modern.ValidateRoutineAlloc(blocks) {
		return ActionPlan{}, fmt.Errorf("%w: weekly rhythm blocks must sum to 40 (each <= 28)", ErrInvalidCommand)
	}
	prevBW := 0
	if pc.RoutineAlloc != nil {
		prevBW = modern.RoutineAllocBandwidth(pc.RoutineAlloc)
	}
	nextAlloc := blocks
	nextBW := modern.RoutineAllocBandwidth(&nextAlloc)
	return ActionPlan{
		CommandType: CmdSetLifeRhythm,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.v2230_rhythm", nil),
				Before: fmt.Sprintf("%d Load", prevBW),
				After:  fmt.Sprintf("%d Load", nextBW),
				Delta:  fmt.Sprintf("%d/%d/%d/%d/%d/%d", blocks[0], blocks[1], blocks[2], blocks[3], blocks[4], blocks[5]),
			},
		},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setLifeRhythmPlan{ActorID: actor.ID, Alloc: &nextAlloc, PresetFocus: preset},
	}, nil
}

func (h *setLifeRhythmHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setLifeRhythmPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_life_rhythm plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	pc, has, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !has {
		return ErrInvalidCommand
	}
	if p.Alloc == nil {
		pc.RoutineAlloc = nil
	} else {
		cp := *p.Alloc
		pc.RoutineAlloc = &cp
		if p.PresetFocus != "" {
			ctx.State.Focus = p.PresetFocus
		}
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_rhythm_set", nil), nil)
	return nil
}

// --- 7. CmdToggleRitual ---

type ToggleRitualPayload struct {
	RitualID string `json:"ritual_id"`
}

type toggleRitualPlan struct {
	ActorID  kernel.EntityID
	RitualID string
	Enable   bool
	BWCost   int
}

type toggleRitualHandler struct{ eng *Engine }

func (h *toggleRitualHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p ToggleRitualPayload
	if err := json.Unmarshal(raw, &p); err != nil || p.RitualID == "" {
		return ActionPlan{}, fmt.Errorf("%w: ritual_id required", ErrInvalidCommand)
	}
	def, ok := h.eng.Bundle.Rituals[p.RitualID]
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown ritual %q", ErrInvalidCommand, p.RitualID)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	active := slices.Contains(pc.Rituals, p.RitualID)
	if !active {
		if def.MinAge > 0 && pc.AgeYears < def.MinAge {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: def.MinAge, Detail: fmt.Sprintf("available from age %d", def.MinAge)}
		}
		if len(pc.Rituals) >= modern.MaxActiveRituals {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "maximum active rituals reached (4)"}
		}
		if def.MonthlyCostUSD > 0 {
			costLoc := modern.ScaleUSD2026LocalPPP(state, h.eng.Components, &city, &cc, def.MonthlyCostUSD)
			liquid := state.Ledger.Balance(actor.ID, cc.Currency)
			if costLoc > 0 && liquid < costLoc {
				return ActionPlan{}, &ActionBlockedError{
					Status:        wire.ActionStatusNeedCash,
					RequiredMinor: costLoc,
					RequiredCcy:   cc.Currency,
					Detail:        "insufficient funds for ritual",
				}
			}
		}
	}
	deltaTxt := fmt.Sprintf("+%d Load", def.BandwidthCost)
	if active {
		deltaTxt = fmt.Sprintf("-%d Load", def.BandwidthCost)
	}
	return ActionPlan{
		CommandType: CmdToggleRitual,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.v2230_ritual", nil),
				Before: fmt.Sprintf("%d/%d", len(pc.Rituals), modern.MaxActiveRituals),
				After:  fmt.Sprintf("%d/%d", len(pc.Rituals)+boolDelta(!active), modern.MaxActiveRituals),
				Delta:  deltaTxt,
			},
		},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: toggleRitualPlan{ActorID: actor.ID, RitualID: p.RitualID, Enable: !active, BWCost: def.BandwidthCost},
	}, nil
}

func boolDelta(add bool) int {
	if add {
		return 1
	}
	return -1
}

func (h *toggleRitualHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(toggleRitualPlan)
	if !ok {
		return fmt.Errorf("%w: invalid toggle_ritual plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	pc, has, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !has {
		return ErrInvalidCommand
	}
	if p.Enable {
		if !slices.Contains(pc.Rituals, p.RitualID) {
			pc.Rituals = append(pc.Rituals, p.RitualID)
			slices.Sort(pc.Rituals)
		}
	} else {
		pc.Rituals = slices.DeleteFunc(pc.Rituals, func(id string) bool { return id == p.RitualID })
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	chronKey := "modern.chron.v2230_ritual_stopped"
	if p.Enable {
		chronKey = "modern.chron.v2230_ritual_started"
	}
	ctx.RecordChronicle("life", kernel.NewTextRef(chronKey, map[string]kernel.ParamValue{
		"Ritual": kernel.RefParam(kernel.NewTextRef("modern.v2230.ritual."+p.RitualID+".name", nil)),
	}), nil)
	return nil
}

// --- 8. CmdStartPassionProject ---

type StartPassionProjectPayload struct {
	Kind        string          `json:"kind"`
	Title       string          `json:"title,omitempty"`
	Inscription string          `json:"inscription,omitempty"`
	CoBuilderID kernel.EntityID `json:"co_builder_id,omitempty"`
}

type startPassionProjectPlan struct {
	ActorID      kernel.EntityID
	Kind         string
	Title        string
	Inscription  string
	CoBuilderID  kernel.EntityID
	TargetMonths int
	BWCost       int
	UpfrontUSD   kernel.Amount
	UpfrontLocal kernel.Amount
	Currency     kernel.ResourceID
	HHPoolID     kernel.EntityID
	DepthUSD     kernel.Amount
}

type startPassionProjectHandler struct{ eng *Engine }

func (h *startPassionProjectHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p StartPassionProjectPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: invalid start_passion_project payload", ErrInvalidCommand)
	}
	spec, ok := modern.LookupPassionProjectSpec(p.Kind)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown passion project kind %q", ErrInvalidCommand, p.Kind)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	activeCnt := 0
	for _, pp := range pc.PassionProjects {
		if !pp.Completed {
			activeCnt++
		}
		if pp.Kind == p.Kind && !pp.Completed {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "passion project already in progress"}
		}
	}
	if activeCnt >= modern.MaxPassionProjects {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "maximum active passion projects reached"}
	}
	if p.CoBuilderID != 0 {
		coEnt := state.Entities.Get(p.CoBuilderID)
		if coEnt == nil || !coEnt.Alive || coEnt.Kind != kernel.KindPerson || p.CoBuilderID == actor.ID {
			return ActionPlan{}, fmt.Errorf("%w: invalid co_builder_id", ErrInvalidCommand)
		}
	}
	upfrontLocal := h.eng.ScaleUSD2026ToLocal(spec.UpfrontMaterialUSD, cc.Currency)
	if upfrontLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, upfrontLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: upfrontLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for Magnum Opus materials",
		}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	title := modern.SanitizeFreeText(p.Title, modern.MaxCustomTitleRunes)
	inscr := modern.SanitizeFreeText(p.Inscription, modern.MaxInscriptionRunes)
	return ActionPlan{
		CommandType: CmdStartPassionProject,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal-upfrontLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(upfrontLocal, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.v2230_passion", nil),
				Before: fmt.Sprintf("0/%dm", spec.TargetMonths),
				After:  fmt.Sprintf("%d Load", spec.BandwidthCost),
				Delta:  fmt.Sprintf("+%d Load", spec.BandwidthCost),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: startPassionProjectPlan{
			ActorID: actor.ID, Kind: p.Kind, Title: title, Inscription: inscr, CoBuilderID: p.CoBuilderID,
			TargetMonths: spec.TargetMonths, BWCost: spec.BandwidthCost,
			UpfrontUSD: spec.UpfrontMaterialUSD, UpfrontLocal: upfrontLocal,
			Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID, DepthUSD: city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *startPassionProjectHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(startPassionProjectPlan)
	if !ok {
		return fmt.Errorf("%w: invalid start_passion_project plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.UpfrontLocal > 0 && p.HHPoolID != 0 {
		depth := maxAmount(p.DepthUSD, 1_000_000_000)
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.UpfrontLocal, depth, "passion_project:upfront"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, has, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !has {
		return ErrInvalidCommand
	}
	pp := modern.PassionProject{
		ID:            fmt.Sprintf("pp_%s_%d", p.Kind, ws.Clock.Tick),
		Kind:          p.Kind,
		Title:         p.Title,
		Inscription:   p.Inscription,
		CoBuilderID:   p.CoBuilderID,
		TargetMonths:  p.TargetMonths,
		BandwidthCost: p.BWCost,
		TotalSpentUSD: p.UpfrontUSD,
		StartedTick:   ws.Clock.Tick,
		ArtifactTitle: p.Title,
	}
	pc.PassionProjects = append(pc.PassionProjects, pp)
	pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
		Kind:        modern.MoodletCreativeFlow,
		Valence:     1,
		StressNudge: -1.2,
		CreatedTick: ws.Clock.Tick,
		ExpiresTick: ws.Clock.Tick + 3,
	}, ws.Clock.Tick)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_passion_started", map[string]kernel.ParamValue{
		"Project": kernel.RefParam(kernel.NewTextRef("modern.v2230.passion."+p.Kind+".name", nil)),
	}), nil)
	return nil
}

// --- 9. CmdAdvancePassionProject ---

type AdvancePassionProjectPayload struct {
	ProjectID   string `json:"project_id"`
	Inscription string `json:"inscription,omitempty"`
}

type advancePassionProjectPlan struct {
	ActorID     kernel.EntityID
	ProjectID   string
	Inscription string
	StepMonths  int
	MaterialUSD kernel.Amount
	MaterialLoc kernel.Amount
	Currency    kernel.ResourceID
	HHPoolID    kernel.EntityID
	DepthUSD    kernel.Amount
}

type advancePassionProjectHandler struct{ eng *Engine }

func (h *advancePassionProjectHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p AdvancePassionProjectPayload
	if err := json.Unmarshal(raw, &p); err != nil || p.ProjectID == "" {
		return ActionPlan{}, fmt.Errorf("%w: project_id required", ErrInvalidCommand)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var target *modern.PassionProject
	for i := range pc.PassionProjects {
		if pc.PassionProjects[i].ID == p.ProjectID {
			target = &pc.PassionProjects[i]
			break
		}
	}
	if target == nil || target.Completed {
		return ActionPlan{}, fmt.Errorf("%w: active passion project not found", ErrInvalidCommand)
	}
	spec, _ := modern.LookupPassionProjectSpec(target.Kind)
	matUSD := spec.MonthlyMaterialUSD * 2
	matLoc := h.eng.ScaleUSD2026ToLocal(matUSD, cc.Currency)
	if matLoc > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, matLoc) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: matLoc, RequiredCcy: cc.Currency, Detail: "insufficient funds for workshop sprint"}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	stepMo := 3
	if target.CoBuilderID != 0 {
		stepMo = 4
	}
	nextProg := min(target.TargetMonths, target.ProgressMonths+stepMo)
	return ActionPlan{
		CommandType: CmdAdvancePassionProject,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.v2230_passion", nil),
				Before: fmt.Sprintf("%d/%dm", target.ProgressMonths, target.TargetMonths),
				After:  fmt.Sprintf("%d/%dm", nextProg, target.TargetMonths),
				Delta:  fmt.Sprintf("+%dm", nextProg-target.ProgressMonths),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal-matLoc, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(matLoc, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: advancePassionProjectPlan{
			ActorID: actor.ID, ProjectID: p.ProjectID, Inscription: modern.SanitizeFreeText(p.Inscription, modern.MaxInscriptionRunes),
			StepMonths: stepMo, MaterialUSD: matUSD, MaterialLoc: matLoc,
			Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID, DepthUSD: city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *advancePassionProjectHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(advancePassionProjectPlan)
	if !ok {
		return fmt.Errorf("%w: invalid advance_passion_project plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.MaterialLoc > 0 && p.HHPoolID != 0 {
		depth := maxAmount(p.DepthUSD, 1_000_000_000)
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.MaterialLoc, depth, "passion_project:sprint"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, has, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !has {
		return ErrInvalidCommand
	}
	tick := ws.Clock.Tick
	for i := range pc.PassionProjects {
		pp := &pc.PassionProjects[i]
		if pp.ID != p.ProjectID {
			continue
		}
		if p.Inscription != "" {
			pp.Inscription = p.Inscription
		}
		pp.TotalSpentUSD += p.MaterialUSD
		pp.ProgressMonths = min(pp.TargetMonths, pp.ProgressMonths+p.StepMonths)
		if pp.ProgressMonths >= pp.TargetMonths && !pp.Completed {
			pp.Completed = true
			pp.CompletedTick = tick
			pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
				Kind:        modern.MoodletMagnumOpusPride,
				Valence:     1,
				StressNudge: -2.2,
				CreatedTick: tick,
				ExpiresTick: tick + 6,
			}, tick)
			modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
				ID:       fmt.Sprintf("magnum_opus_%s_%d", pp.Kind, tick),
				Kind:     "magnum_opus",
				Tick:     tick,
				AgeYears: pc.AgeYears,
				CityID:   pc.ResidenceCityID,
				Tag:      pp.Kind,
				Weight:   3,
			})
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_passion_completed", map[string]kernel.ParamValue{
				"Project": kernel.RefParam(kernel.NewTextRef("modern.v2230.passion."+pp.Kind+".name", nil)),
			}), nil)
		}
		break
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- 10. CmdRenovatePropertyRoom ---

type RenovatePropertyRoomPayload struct {
	PropertyID kernel.EntityID `json:"property_id"`
	RoomKind   string          `json:"room_kind"`
}

type renovatePropertyRoomPlan struct {
	ActorID    kernel.EntityID
	PropertyID kernel.EntityID
	RoomKind   string
	CostUSD    kernel.Amount
	CostLocal  kernel.Amount
	Currency   kernel.ResourceID
	HHPoolID   kernel.EntityID
	DepthUSD   kernel.Amount
}

type renovatePropertyRoomHandler struct{ eng *Engine }

func (h *renovatePropertyRoomHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p RenovatePropertyRoomPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: invalid renovate_property_room payload", ErrInvalidCommand)
	}
	spec, ok := modern.LookupRoomUpgradeSpec(p.RoomKind)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown room_kind %q", ErrInvalidCommand, p.RoomKind)
	}
	actor, _, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	propEnt := state.Entities.Get(p.PropertyID)
	if propEnt == nil || !propEnt.Alive || !slices.Contains(h.eng.sortedOwnedPropertyIDs(actor.ID), p.PropertyID) {
		return ActionPlan{}, fmt.Errorf("%w: owned property not found", ErrInvalidCommand)
	}
	prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, h.eng.Components, modern.CompProperty)
	if !okP || modern.IsIncomeOnlyPropertyClass(modern.NormalizePropertyClass(prop.PropertyClass)) {
		return ActionPlan{}, fmt.Errorf("%w: room renovations require residential property", ErrInvalidCommand)
	}
	maxRooms := modern.MaxSanctuaryRoomsForProperty(prop.PropertyTier)
	if len(prop.Rooms) >= maxRooms {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "floor area room capacity reached"}
	}
	for _, r := range prop.Rooms {
		if r.Kind == p.RoomKind {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "room already built"}
		}
	}
	costLocal := h.eng.ScaleUSD2026ToLocal(spec.CostUSD, cc.Currency)
	if costLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: costLocal, RequiredCcy: cc.Currency, Detail: "insufficient funds for room renovation"}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdRenovatePropertyRoom,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal-costLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.v2230_room", nil),
				Before: fmt.Sprintf("%d/%d", len(prop.Rooms), maxRooms),
				After:  fmt.Sprintf("%d/%d", len(prop.Rooms)+1, maxRooms),
				Delta:  p.RoomKind,
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: renovatePropertyRoomPlan{
			ActorID: actor.ID, PropertyID: p.PropertyID, RoomKind: p.RoomKind,
			CostUSD: spec.CostUSD, CostLocal: costLocal,
			Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID, DepthUSD: city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *renovatePropertyRoomHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(renovatePropertyRoomPlan)
	if !ok {
		return fmt.Errorf("%w: invalid renovate_property_room plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.CostLocal > 0 && p.HHPoolID != 0 {
		depth := maxAmount(p.DepthUSD, 1_000_000_000)
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, depth, "housing:sanctuary_room"); err != nil {
			return err
		}
	}
	propEnt := ws.Entities.Get(p.PropertyID)
	prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty)
	if !okP {
		return ErrInvalidCommand
	}
	prop.Rooms = append(prop.Rooms, modern.RoomUpgrade{
		Kind:          p.RoomKind,
		CompletedTick: ws.Clock.Tick,
		CostUSD:       p.CostUSD,
	})
	if ciEnt := ws.Entities.Get(prop.CityID); ciEnt != nil {
		if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](ciEnt, ctx.Components, modern.CompCity); okCi {
			cpi := 1.0
			if cEnt := ws.Entities.Get(ci.CountryID); cEnt != nil {
				if cComp, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okC && cComp.CPIIndex > 0 {
					cpi = cComp.CPIIndex
				}
			}
			prop.CurrentValue = modern.ComputePropertyCurrentValueWithCPI(prop, ci.PropertyIndex, cpi)
		}
	}
	if err := kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, prop); err != nil {
		return err
	}
	if actor := ws.Entities.Get(p.ActorID); actor != nil {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC {
			pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
				Kind:        modern.MoodletFreshNest,
				Valence:     1,
				StressNudge: -1.5,
				CreatedTick: ws.Clock.Tick,
				ExpiresTick: ws.Clock.Tick + 3,
			}, ws.Clock.Tick)
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_room_renovated", map[string]kernel.ParamValue{
		"Room": kernel.RefParam(kernel.NewTextRef("modern.v2230.room."+p.RoomKind+".name", nil)),
	}), nil)
	return nil
}

// --- 11. CmdSetPropertyDecor ---

type SetPropertyDecorPayload struct {
	PropertyID kernel.EntityID `json:"property_id"`
	DecorStyle string          `json:"decor_style"`
}

type setPropertyDecorPlan struct {
	ActorID    kernel.EntityID
	PropertyID kernel.EntityID
	DecorStyle string
	CostLocal  kernel.Amount
	Currency   kernel.ResourceID
	HHPoolID   kernel.EntityID
	DepthUSD   kernel.Amount
}

type setPropertyDecorHandler struct{ eng *Engine }

func (h *setPropertyDecorHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p SetPropertyDecorPayload
	if err := json.Unmarshal(raw, &p); err != nil || !modern.IsValidDecorStyle(p.DecorStyle) {
		return ActionPlan{}, fmt.Errorf("%w: valid decor_style required", ErrInvalidCommand)
	}
	actor, _, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	propEnt := state.Entities.Get(p.PropertyID)
	if propEnt == nil || !propEnt.Alive || !slices.Contains(h.eng.sortedOwnedPropertyIDs(actor.ID), p.PropertyID) {
		return ActionPlan{}, fmt.Errorf("%w: owned property not found", ErrInvalidCommand)
	}
	prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, h.eng.Components, modern.CompProperty)
	if !okP {
		return ActionPlan{}, ErrInvalidCommand
	}
	costLocal := h.eng.ScaleUSD2026ToLocal(250_000, cc.Currency)
	if costLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: costLocal, RequiredCcy: cc.Currency, Detail: "insufficient funds for decor refresh"}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdSetPropertyDecor,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.v2230_decor", nil),
				Before: prop.DecorStyle,
				After:  p.DecorStyle,
				Delta:  p.DecorStyle,
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal-costLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setPropertyDecorPlan{
			ActorID: actor.ID, PropertyID: p.PropertyID, DecorStyle: p.DecorStyle,
			CostLocal: costLocal, Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID, DepthUSD: city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *setPropertyDecorHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setPropertyDecorPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_property_decor plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.CostLocal > 0 && p.HHPoolID != 0 {
		depth := maxAmount(p.DepthUSD, 1_000_000_000)
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, depth, "housing:decor"); err != nil {
			return err
		}
	}
	propEnt := ws.Entities.Get(p.PropertyID)
	prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty)
	if !okP {
		return ErrInvalidCommand
	}
	prop.DecorStyle = p.DecorStyle
	if err := kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, prop); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_decor_set", map[string]kernel.ParamValue{
		"Decor": kernel.RefParam(kernel.NewTextRef("modern.v2230.decor."+p.DecorStyle, nil)),
	}), nil)
	return nil
}

// --- 12. CmdAcquireCollectionPiece ---

type AcquireCollectionPiecePayload struct {
	CollectionID string `json:"collection_id"`
	PieceID      string `json:"piece_id"`
}

type acquireCollectionPiecePlan struct {
	ActorID      kernel.EntityID
	CollectionID string
	PieceID      string
	PieceNameKey string
	ColNameKey   string
	Source       string
	PriceUSD     kernel.Amount
	PriceLocal   kernel.Amount
	Currency     kernel.ResourceID
	HHPoolID     kernel.EntityID
	DepthUSD     kernel.Amount
}

type acquireCollectionPieceHandler struct{ eng *Engine }

func (h *acquireCollectionPieceHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p AcquireCollectionPiecePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: invalid acquire_collection_piece payload", ErrInvalidCommand)
	}
	col, ok := h.eng.Bundle.Collections[p.CollectionID]
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown collection %q", ErrInvalidCommand, p.CollectionID)
	}
	var piece modern.CollectionPieceDef
	found := false
	for _, cp := range col.Pieces {
		if cp.ID == p.PieceID {
			piece = cp
			found = true
			break
		}
	}
	if !found {
		return ActionPlan{}, fmt.Errorf("%w: unknown piece %q in collection %q", ErrInvalidCommand, p.PieceID, p.CollectionID)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 14 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 14, Detail: "available from age 14"}
	}
	if modern.HasOwnedCollectionPiece(pc.CollectionPieces, p.CollectionID, p.PieceID) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "piece already owned"}
	}
	if piece.Source == "travel" && len(pc.VisitedISO3s) == 0 && pc.TripsTaken == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusPrereq,
			PrereqKey: "modern.v2230.prereq.foreign_travel",
			Detail:    "travel collectible requires at least one trip or visited country",
		}
	}
	priceLocal := h.eng.ScaleUSD2026ToLocal(piece.BasePriceUSD, cc.Currency)
	if priceLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, priceLocal) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: priceLocal, RequiredCcy: cc.Currency, Detail: "insufficient funds for collectible"}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	ownedNow := modern.CountOwnedPiecesInCollection(pc.CollectionPieces, p.CollectionID)
	return ActionPlan{
		CommandType: CmdAcquireCollectionPiece,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.v2230_collection", nil),
				Before: fmt.Sprintf("%d/5", ownedNow),
				After:  fmt.Sprintf("%d/5", ownedNow+1),
				Delta:  "+1",
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal-priceLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(priceLocal, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: acquireCollectionPiecePlan{
			ActorID: actor.ID, CollectionID: p.CollectionID, PieceID: p.PieceID,
			PieceNameKey: piece.NameKey, ColNameKey: col.NameKey, Source: piece.Source,
			PriceUSD: piece.BasePriceUSD, PriceLocal: priceLocal,
			Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID, DepthUSD: city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *acquireCollectionPieceHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(acquireCollectionPiecePlan)
	if !ok {
		return fmt.Errorf("%w: invalid acquire_collection_piece plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.PriceLocal > 0 && p.HHPoolID != 0 {
		depth := maxAmount(p.DepthUSD, 1_000_000_000)
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.PriceLocal, depth, "collection:acquire"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, has, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !has {
		return ErrInvalidCommand
	}
	pc.CollectionPieces = append(pc.CollectionPieces, modern.OwnedCollectionPiece{
		CollectionID: p.CollectionID,
		PieceID:      p.PieceID,
		AcquiredTick: ws.Clock.Tick,
		CostBasisUSD: p.PriceUSD,
		Source:       p.Source,
		InheritedGen: 1,
	})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_collection_acquired", map[string]kernel.ParamValue{
		"Piece":      kernel.RefParam(kernel.NewTextRef(p.PieceNameKey, nil)),
		"Collection": kernel.RefParam(kernel.NewTextRef(p.ColNameKey, nil)),
	}), nil)
	return nil
}

// --- 13. CmdLoanCollectionToMuseum ---

type LoanCollectionToMuseumPayload struct {
	CollectionID string `json:"collection_id"`
}

type loanCollectionToMuseumPlan struct {
	ActorID      kernel.EntityID
	CollectionID string
	ColNameKey   string
}

type loanCollectionToMuseumHandler struct{ eng *Engine }

func (h *loanCollectionToMuseumHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p LoanCollectionToMuseumPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: invalid loan_collection_to_museum payload", ErrInvalidCommand)
	}
	col, ok := h.eng.Bundle.Collections[p.CollectionID]
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown collection %q", ErrInvalidCommand, p.CollectionID)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.CountOwnedPiecesInCollection(pc.CollectionPieces, p.CollectionID) < len(col.Pieces) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.v2230.prereq.complete_set", Detail: "collection set incomplete"}
	}
	if slices.Contains(pc.LoanedCollections, p.CollectionID) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "collection already loaned to museum"}
	}
	rep := actor.BaseStats["core:stat:reputation"]
	return ActionPlan{
		CommandType: CmdLoanCollectionToMuseum,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.v2230_collection", nil),
				Before: fmt.Sprintf("%.0f Rep", rep),
				After:  fmt.Sprintf("%.0f Rep", kernel.Clamp(rep+4.0, -100, 100)),
				Delta:  "+4 Rep",
			},
		},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: loanCollectionToMuseumPlan{ActorID: actor.ID, CollectionID: p.CollectionID, ColNameKey: col.NameKey},
	}, nil
}

func (h *loanCollectionToMuseumHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(loanCollectionToMuseumPlan)
	if !ok {
		return fmt.Errorf("%w: invalid loan_collection_to_museum plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, has, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !has {
		return ErrInvalidCommand
	}
	pc.LoanedCollections = append(pc.LoanedCollections, p.CollectionID)
	slices.Sort(pc.LoanedCollections)
	actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]+4.0, -100, 100)
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
		ID:       fmt.Sprintf("museum_loan_%s_%d", p.CollectionID, ws.Clock.Tick),
		Kind:     "collection_museum_loan",
		Tick:     ws.Clock.Tick,
		AgeYears: pc.AgeYears,
		CityID:   pc.ResidenceCityID,
		Tag:      p.CollectionID,
		Weight:   2,
	})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_collection_museum_loan", map[string]kernel.ParamValue{
		"Collection": kernel.RefParam(kernel.NewTextRef(p.ColNameKey, nil)),
	}), nil)
	return nil
}

// --- 14. CmdEstablishHomestead ---

type EstablishHomesteadPayload struct {
	PropertyID kernel.EntityID `json:"property_id"`
	Kind       string          `json:"kind"`
}

type establishHomesteadPlan struct {
	ActorID    kernel.EntityID
	PropertyID kernel.EntityID
	Kind       string
	CostLocal  kernel.Amount
	Currency   kernel.ResourceID
	HHPoolID   kernel.EntityID
	DepthUSD   kernel.Amount
}

type establishHomesteadHandler struct{ eng *Engine }

func (h *establishHomesteadHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p EstablishHomesteadPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: invalid establish_homestead payload", ErrInvalidCommand)
	}
	spec, ok := modern.LookupHomesteadSpec(p.Kind)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown homestead kind %q", ErrInvalidCommand, p.Kind)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if pc.Homestead != nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "homestead already established"}
	}
	propEnt := state.Entities.Get(p.PropertyID)
	if propEnt == nil || !propEnt.Alive || !slices.Contains(h.eng.sortedOwnedPropertyIDs(actor.ID), p.PropertyID) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.v2230.prereq.owned_home_land", Detail: "owned property required for homestead"}
	}
	prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, h.eng.Components, modern.CompProperty)
	if !okP {
		return ActionPlan{}, ErrInvalidCommand
	}
	cls := modern.NormalizePropertyClass(prop.PropertyClass)
	eligibleProp := cls == modern.PropClassLandAgri ||
		prop.PropertyTier == modern.TierSuburban || prop.PropertyTier == modern.TierFamily ||
		prop.PropertyTier == modern.TierLuxuryVilla || prop.PropertyTier == modern.TierPrivateIsland ||
		city.SettlementTier == "rural" || city.SettlementTier == "peri_urban"
	if !eligibleProp {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.v2230.prereq.suburban_rural_plot", Detail: "homestead requires suburban/rural home or land"}
	}
	costLocal := h.eng.ScaleUSD2026ToLocal(spec.SetupCostUSD, cc.Currency)
	if costLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: costLocal, RequiredCcy: cc.Currency, Detail: "insufficient funds to establish homestead"}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdEstablishHomestead,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal-costLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.v2230_homestead", nil),
				Before: "None",
				After:  p.Kind,
				Delta:  fmt.Sprintf("+%d Load", spec.BandwidthCost),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: establishHomesteadPlan{
			ActorID: actor.ID, PropertyID: p.PropertyID, Kind: p.Kind,
			CostLocal: costLocal, Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID, DepthUSD: city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *establishHomesteadHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(establishHomesteadPlan)
	if !ok {
		return fmt.Errorf("%w: invalid establish_homestead plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.CostLocal > 0 && p.HHPoolID != 0 {
		depth := maxAmount(p.DepthUSD, 1_000_000_000)
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, depth, "homestead:establish"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, has, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !has {
		return ErrInvalidCommand
	}
	pc.Homestead = &modern.HomesteadState{
		Kind:             p.Kind,
		PropertyID:       p.PropertyID,
		StartedTick:      ws.Clock.Tick,
		TendedThisSeason: true,
		SoilHealth:       80.0,
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_homestead_started", map[string]kernel.ParamValue{
		"Homestead": kernel.RefParam(kernel.NewTextRef("modern.v2230.homestead."+p.Kind+".name", nil)),
	}), nil)
	return nil
}

// --- 15. CmdTendHomestead ---

type TendHomesteadPayload struct{}

type tendHomesteadPlan struct {
	ActorID   kernel.EntityID
	SeasonKey string
	CostLocal kernel.Amount
	Currency  kernel.ResourceID
	HHPoolID  kernel.EntityID
	DepthUSD  kernel.Amount
}

type tendHomesteadHandler struct{ eng *Engine }

func (h *tendHomesteadHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	if pc.Homestead == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "no active homestead"}
	}
	lat := city.Latitude
	if lat == 0 {
		lat = 40.0
	}
	atm := modern.ComputeSeasonalWeatherAtmosphere(lat, int(state.Clock.Tick%12), city.ActiveDisasterKind, state.Seed, pc.ResidenceCityID, state.Clock.Tick)
	costLocal := h.eng.ScaleUSD2026ToLocal(15_000, cc.Currency)
	if costLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: costLocal, RequiredCcy: cc.Currency, Detail: "insufficient funds for seeds/supplies"}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdTendHomestead,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.v2230_homestead", nil),
				Before: fmt.Sprintf("%.0f%%", pc.Homestead.SoilHealth),
				After:  fmt.Sprintf("%.0f%%", kernel.Clamp(pc.Homestead.SoilHealth+10, 0, 100)),
				Delta:  "+10% Soil",
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal-costLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: tendHomesteadPlan{
			ActorID: actor.ID, SeasonKey: atm.SeasonKey, CostLocal: costLocal,
			Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID, DepthUSD: city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *tendHomesteadHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(tendHomesteadPlan)
	if !ok {
		return fmt.Errorf("%w: invalid tend_homestead plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.CostLocal > 0 && p.HHPoolID != 0 {
		depth := maxAmount(p.DepthUSD, 1_000_000_000)
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, depth, "homestead:tend"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, has, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !has || pc.Homestead == nil {
		return ErrInvalidCommand
	}
	pc.Homestead.TendedThisSeason = true
	pc.Homestead.LastSeasonTended = p.SeasonKey
	pc.Homestead.SoilHealth = kernel.Clamp(pc.Homestead.SoilHealth+10.0, 20, 100)
	pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
		Kind:        modern.MoodletSanctuaryCalm,
		Valence:     1,
		StressNudge: -1.2,
		CreatedTick: ws.Clock.Tick,
		ExpiresTick: ws.Clock.Tick + 2,
	}, ws.Clock.Tick)
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- 16. CmdSwitchAlternativeDwelling ---

type SwitchAlternativeDwellingPayload struct {
	Mode string `json:"mode"` // "camper_van" | "liveaboard_sailboat" | "off_grid_cabin" | "intentional_cohousing"
	Name string `json:"name,omitempty"`
}

type switchAlternativeDwellingPlan struct {
	ActorID        kernel.EntityID
	Mode           string
	Name           string
	PurchaseUSD    kernel.Amount
	PurchaseLocal  kernel.Amount
	Currency       kernel.ResourceID
	HHPoolID       kernel.EntityID
	DepthUSD       kernel.Amount
	OldLeaseID     kernel.ContractID
	OldDepositHeld kernel.Amount
	MooringCityID  kernel.EntityID
}

type switchAlternativeDwellingHandler struct{ eng *Engine }

func (h *switchAlternativeDwellingHandler) Plan(state *kernel.WorldState, raw json.RawMessage) (ActionPlan, error) {
	var p SwitchAlternativeDwellingPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: invalid switch_alternative_dwelling payload", ErrInvalidCommand)
	}
	spec, ok := modern.LookupAlternativeDwellingSpec(p.Mode)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: invalid alternative dwelling mode %q", ErrInvalidCommand, p.Mode)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if spec.RequiresCoastal {
		var cityDefID, cityNameEN string
		if cityEnt := state.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
			cityDefID = cityEnt.DefID
			cityNameEN = h.eng.RenderTextRef("en", cityEnt.NameRef)
		}
		if !modern.IsCoastalCity(cityDefID, cityNameEN, cc.ISO3, city.CoastalTsunamiRisk) {
			return ActionPlan{}, &ActionBlockedError{
				Status:    wire.ActionStatusPrereq,
				Code:      "modern.err.requires_coastal_city",
				PrereqKey: "modern.v2230.prereq.coastal_city",
				Detail:    "requires_coastal_city",
			}
		}
	}
	costLocal := h.eng.ScaleUSD2026ToLocal(spec.PurchaseCostUSD, cc.Currency)
	var oldLeaseID kernel.ContractID
	if pc.PrimaryLeaseContractID != 0 {
		if c := state.Contracts.Get(pc.PrimaryLeaseContractID); c != nil && c.Active && c.Kind == "rent" {
			oldLeaseID = c.ID
		}
	}
	netDue := costLocal - pc.LeaseDepositHeld
	if netDue > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, netDue) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: netDue, RequiredCcy: cc.Currency, Detail: "insufficient funds for alternative dwelling"}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdSwitchAlternativeDwelling,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:    kernel.NewTextRef("modern.delta.housing_rent", nil),
				Before:   pc.HousingMode,
				After:    p.Mode,
				DeltaRef: textRefPtr("modern.housing_mode."+p.Mode, nil),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal-netDue, cc.Currency),
				Delta:  signedMoneyDeltaStr(h.eng, -netDue, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: switchAlternativeDwellingPlan{
			ActorID: actor.ID, Mode: p.Mode, Name: modern.SanitizeFreeText(p.Name, modern.MaxCustomTitleRunes),
			PurchaseUSD: spec.PurchaseCostUSD, PurchaseLocal: costLocal,
			Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID, DepthUSD: city.MonthlyDepthUSD,
			OldLeaseID: oldLeaseID, OldDepositHeld: pc.LeaseDepositHeld, MooringCityID: pc.ResidenceCityID,
		},
	}, nil
}

func signedMoneyDeltaStr(eng *Engine, delta kernel.Amount, ccy kernel.ResourceID) string {
	if delta > 0 {
		return "+" + eng.FormatDisplayMoney(delta, ccy)
	}
	if delta < 0 {
		return "-" + eng.FormatDisplayMoney(-delta, ccy)
	}
	return eng.FormatDisplayMoney(0, ccy)
}

func (h *switchAlternativeDwellingHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(switchAlternativeDwellingPlan)
	if !ok {
		return fmt.Errorf("%w: invalid switch_alternative_dwelling plan", ErrInvalidCommand)
	}
	ws := ctx.State
	netDue := p.PurchaseLocal - p.OldDepositHeld
	if netDue > 0 && p.HHPoolID != 0 {
		depth := maxAmount(p.DepthUSD, 1_000_000_000)
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, netDue, depth, "housing:alt_dwelling"); err != nil {
			return err
		}
	} else if netDue < 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Currency, -netDue, "housing:deposit_refund", true); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, has, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !has {
		return ErrInvalidCommand
	}
	if p.OldLeaseID != 0 {
		if c := ws.Contracts.Get(p.OldLeaseID); c != nil {
			c.Active = false
			c.ArrearsAmount = 0
		}
		ws.Contracts.RebuildIndexes()
		pc.PrimaryLeaseContractID = 0
		pc.LeaseDepositHeld = 0
		pc.LeaseLockUntilTick = 0
	}
	clearOtherPrimaryResidences(ws, ctx.Components, p.ActorID, 0, 0)
	pc.HousingMode = p.Mode
	pc.DwellingMeta = &modern.DwellingMeta{
		Name:            p.Name,
		AcquiredTick:    ws.Clock.Tick,
		PurchaseCostUSD: p.PurchaseUSD,
		Condition:       95.0,
		MooringCityID:   p.MooringCityID,
		SolarOffGrid:    p.Mode == modern.HousingOffGridCabin,
		SharedMealPool:  p.Mode == modern.HousingIntentionalCohousing,
	}
	pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
		Kind:        modern.MoodletFreshNest,
		Valence:     1,
		StressNudge: -1.5,
		CreatedTick: ws.Clock.Tick,
		ExpiresTick: ws.Clock.Tick + 3,
	}, ws.Clock.Tick)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_alt_dwelling", map[string]kernel.ParamValue{
		"Mode": kernel.RefParam(kernel.NewTextRef("modern.housing_mode."+p.Mode, nil)),
	}), nil)
	return nil
}
