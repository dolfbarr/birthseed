package sim

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/packs"
)

const (
	CmdSetChildhoodActivity    = "modern:cmd:set_childhood_activity"
	CmdSetYouthAllowancePolicy = "modern:cmd:set_youth_allowance_policy"
	CmdSetRetirementPursuit    = "modern:cmd:set_retirement_pursuit"
)

func (e *Engine) registerLifecycleV240Commands() {
	e.RegisterCommand(CmdSetChildhoodActivity, &setChildhoodActivityHandler{eng: e})
	e.RegisterCommand(CmdSetYouthAllowancePolicy, &setYouthAllowancePolicyHandler{eng: e})
	e.RegisterCommand(CmdSetRetirementPursuit, &setRetirementPursuitHandler{eng: e})
}

// --- 1. CmdSetChildhoodActivity (Ages 6-17, v2.4.0 G3) ---

type SetChildhoodActivityPayload struct {
	Activity string `json:"activity"` // "" | sports | olympiad | arts | coding | volunteer
}

type setChildhoodActivityPlan struct {
	ActorID  kernel.EntityID
	Activity string
}

type setChildhoodActivityHandler struct{ eng *Engine }

func (h *setChildhoodActivityHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetChildhoodActivityPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	act := strings.ToLower(strings.TrimSpace(p.Activity))
	if !modern.IsValidChildhoodActivity(act) {
		return ActionPlan{}, fmt.Errorf("%w: invalid childhood activity %q", ErrInvalidCommand, p.Activity)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 6 || pc.AgeYears >= 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 6,
			MaxAge: 17,
			Code:   "modern.err.cmd.age_6_17",
			Detail: "age_out_of_range",
		}
	}
	actRef := kernel.NewTextRef("modern.child_act."+act, nil)
	return ActionPlan{
		CommandType: CmdSetChildhoodActivity,
		GuaranteedDeltas: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.childhood_activity", nil),
			After:    act,
			AfterRef: &actRef,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setChildhoodActivityPlan{
			ActorID:  actor.ID,
			Activity: act,
		},
	}, nil
}

func (h *setChildhoodActivityHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	pl, ok := plan.InternalData.(setChildhoodActivityPlan)
	if !ok {
		return ErrInvalidCommand
	}
	actor := ctx.State.Entities.Get(pl.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if !okPC {
		return ErrInvalidCommand
	}
	pc.ChildhoodActivity = pl.Activity
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.childhood_activity_set", map[string]kernel.ParamValue{
		"Activity": kernel.RefParam(kernel.NewTextRef("modern.child_act."+pl.Activity, nil)),
	}), nil)
	return nil
}

// --- 1b. CmdSetYouthAllowancePolicy (Ages 6-17, UP-16) ---

type SetYouthAllowancePolicyPayload struct {
	Policy string `json:"policy"` // save | balanced | fun_friends | books_hobbies
}

type setYouthAllowancePolicyPlan struct {
	ActorID kernel.EntityID
	Policy  string
}

type setYouthAllowancePolicyHandler struct{ eng *Engine }

func (h *setYouthAllowancePolicyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetYouthAllowancePolicyPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	pol := strings.ToLower(strings.TrimSpace(p.Policy))
	if !modern.IsValidYouthAllowancePolicy(pol) {
		return ActionPlan{}, fmt.Errorf("%w: invalid youth allowance policy %q", ErrInvalidCommand, p.Policy)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 6 || pc.AgeYears >= 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 6,
			MaxAge: 17,
			Code:   "modern.err.cmd.age_6_17",
			Detail: "age_out_of_range",
		}
	}
	return ActionPlan{
		CommandType: CmdSetYouthAllowancePolicy,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.youth_allowance_policy", nil),
			Before: modern.NormalizeYouthAllowancePolicy(pc.YouthAllowancePolicy),
			After:  pol,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setYouthAllowancePolicyPlan{
			ActorID: actor.ID,
			Policy:  pol,
		},
	}, nil
}

func (h *setYouthAllowancePolicyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	pl, ok := plan.InternalData.(setYouthAllowancePolicyPlan)
	if !ok {
		return ErrInvalidCommand
	}
	actor := ctx.State.Entities.Get(pl.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if !okPC {
		return ErrInvalidCommand
	}
	pc.YouthAllowancePolicy = pl.Policy
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.youth_allowance_policy_set", map[string]kernel.ParamValue{
		"Policy": kernel.RefParam(kernel.NewTextRef("modern.youth_allowance_policy."+pl.Policy, nil)),
	}), nil)
	return nil
}

// --- 2. CmdSetRetirementPursuit (Retired or Age 65+, v2.4.0 G3) ---

type SetRetirementPursuitPayload struct {
	Pursuit string `json:"pursuit"` // "" | board_advisory | mentoring | volunteer_civic | memoir_craft | active_wellness
}

type setRetirementPursuitPlan struct {
	ActorID kernel.EntityID
	Pursuit string
}

type setRetirementPursuitHandler struct{ eng *Engine }

func (h *setRetirementPursuitHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetRetirementPursuitPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	pursuit := strings.ToLower(strings.TrimSpace(p.Pursuit))
	if !modern.IsValidRetirementPursuit(pursuit) {
		return ActionPlan{}, fmt.Errorf("%w: invalid retirement pursuit %q", ErrInvalidCommand, p.Pursuit)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if !pc.Retired && pc.AgeYears < 65 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 65,
			Code:   "modern.err.cmd.retired_or_65",
			Detail: "not_retired",
		}
	}
	pursRef := kernel.NewTextRef("modern.ret_pursuit."+pursuit, nil)
	return ActionPlan{
		CommandType: CmdSetRetirementPursuit,
		GuaranteedDeltas: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.retirement_pursuit", nil),
			After:    pursuit,
			AfterRef: &pursRef,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setRetirementPursuitPlan{
			ActorID: actor.ID,
			Pursuit: pursuit,
		},
	}, nil
}

func (h *setRetirementPursuitHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	pl, ok := plan.InternalData.(setRetirementPursuitPlan)
	if !ok {
		return ErrInvalidCommand
	}
	actor := ctx.State.Entities.Get(pl.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if !okPC {
		return ErrInvalidCommand
	}
	pc.RetirementPursuit = pl.Pursuit
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.retirement_pursuit_set", map[string]kernel.ParamValue{
		"Pursuit": kernel.RefParam(kernel.NewTextRef("modern.ret_pursuit."+pl.Pursuit, nil)),
	}), nil)
	return nil
}

var (
	cmdTitleBundleOnce sync.Once
	cmdTitleBundle     *packs.LoadedBundle
)

// LookupCommandTitle resolves a localized command title from the embedded pack catalog
// via "ui.cmd.<short_name>", allowing TUI/WebUI surfaces to localize new commands without
// adding hardcoded Go string literals.
func LookupCommandTitle(lang, cmdType string) string {
	cmdTitleBundleOnce.Do(func() {
		cmdTitleBundle, _ = packs.LoadEmbeddedModern()
	})
	if cmdTitleBundle == nil || cmdTitleBundle.Catalog == nil {
		return ""
	}
	short := cmdType
	if idx := strings.LastIndex(short, ":"); idx >= 0 {
		short = short[idx+1:]
	}
	key := "ui.cmd." + short
	if !cmdTitleBundle.Catalog.HasKey(lang, key) {
		return ""
	}
	return cmdTitleBundle.Catalog.Render(lang, key, nil, nil)
}

// LookupPackLocaleText resolves a static localized string from the embedded modern pack catalog.
func LookupPackLocaleText(lang, key string) string {
	cmdTitleBundleOnce.Do(func() {
		cmdTitleBundle, _ = packs.LoadEmbeddedModern()
	})
	if cmdTitleBundle == nil || cmdTitleBundle.Catalog == nil || !cmdTitleBundle.Catalog.HasKey(lang, key) {
		return ""
	}
	return cmdTitleBundle.Catalog.Render(lang, key, nil, nil)
}
