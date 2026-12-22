package sim

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// v1.3.0 Active Parenting & Elder Care command types.
const (
	CmdSetChildFocus         = "set_child_focus"
	CmdToggleChildExtra      = "toggle_child_extra"
	CmdMentorChild           = "mentor_child"
	CmdResolveChildMilestone = "resolve_child_milestone"
	CmdSetSelfElderCare      = "set_self_elder_care"
	CmdRespondReciprocalCare = "respond_reciprocal_care"
)

// SetChildFocusPayload updates a minor child's developmental focus track.
type SetChildFocusPayload struct {
	ChildID kernel.EntityID `json:"child_id"`
	Focus   string          `json:"focus"`
}

// ToggleChildExtraPayload enrolls or drops a minor child in an extracurricular program.
type ToggleChildExtraPayload struct {
	ChildID kernel.EntityID `json:"child_id"`
	ExtraID string          `json:"extra_id"`
	Enroll  bool            `json:"enroll"`
}

// MentorChildPayload runs an active parental mentoring session (3-tick per-child cooldown, 4 BW).
type MentorChildPayload struct {
	ChildID kernel.EntityID `json:"child_id"`
	Kind    string          `json:"kind"`
}

// ResolveChildMilestonePayload sets a child's Age 12 secondary track or Age 16-17 teenage crossroads counsel.
type ResolveChildMilestonePayload struct {
	ChildID    kernel.EntityID `json:"child_id"`
	Milestone  string          `json:"milestone"` // "secondary_track" | "teen_crossroads"
	Choice     string          `json:"choice"`
	CoFundMode string          `json:"cofund_mode,omitempty"`
}

// SetSelfElderCarePayload sets the aging protagonist's self elder-care arrangement and/or physio rehab.
type SetSelfElderCarePayload struct {
	Mode         string `json:"mode,omitempty"` // independent | in_home_aide | assisted_living | family_co_residence
	TogglePhysio bool   `json:"toggle_physio,omitempty"`
}

// RespondReciprocalCarePayload accepts or declines an adult child's reciprocal elder care offer.
type RespondReciprocalCarePayload struct {
	ChildID kernel.EntityID `json:"child_id"`
	Accept  bool            `json:"accept"`
}

func (e *Engine) registerV130ParentingElderCommands() {
	e.RegisterCommand(CmdSetChildFocus, &setChildFocusHandler{eng: e})
	e.RegisterCommand(CmdToggleChildExtra, &toggleChildExtraHandler{eng: e})
	e.RegisterCommand(CmdMentorChild, &mentorChildHandler{eng: e})
	e.RegisterCommand(CmdResolveChildMilestone, &resolveChildMilestoneHandler{eng: e})
	e.RegisterCommand(CmdSetSelfElderCare, &setSelfElderCareHandler{eng: e})
	e.RegisterCommand(CmdRespondReciprocalCare, &respondReciprocalCareHandler{eng: e})
}

func (e *Engine) lookupMinorChild(state *kernel.WorldState, actorID, childID kernel.EntityID) (*kernel.Entity, modern.PersonComponent, error) {
	if childID == 0 {
		return nil, modern.PersonComponent{}, fmt.Errorf("%w: child_id required", ErrInvalidCommand)
	}
	if len(state.Graph.FindBetween(actorID, childID, kernel.RelChild)) == 0 {
		return nil, modern.PersonComponent{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "Your child", PrereqTextRU: "Ваш ребёнок",
			Detail: "target is not your child",
		}
	}
	chEnt := state.Entities.Get(childID)
	if chEnt == nil || !chEnt.Alive {
		return nil, modern.PersonComponent{}, fmt.Errorf("%w: child unavailable", ErrInvalidCommand)
	}
	cpc, ok, _ := kernel.GetComponent[modern.PersonComponent](chEnt, e.Components, modern.CompPerson)
	if !ok {
		return nil, modern.PersonComponent{}, fmt.Errorf("%w: child person component missing", ErrInvalidCommand)
	}
	if cpc.AgeYears >= 18 {
		return nil, modern.PersonComponent{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked, PrereqTextEN: "Minor child (<18)", PrereqTextRU: "Несовершеннолетний (<18)",
			Detail: "child is already an adult",
		}
	}
	return chEnt, cpc, nil
}

// --- 1. CmdSetChildFocus ---

type setChildFocusPlan struct {
	ActorID   kernel.EntityID
	ChildID   kernel.EntityID
	PrevFocus string
	NextFocus string
}

type setChildFocusHandler struct{ eng *Engine }

func (h *setChildFocusHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetChildFocusPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	_, cpc, err := h.eng.lookupMinorChild(state, actor.ID, p.ChildID)
	if err != nil {
		return ActionPlan{}, err
	}
	raw := strings.ToLower(strings.TrimSpace(p.Focus))
	nextFocus := modern.NormalizeChildFocus(raw)
	if raw != "" && raw != nextFocus {
		return ActionPlan{}, fmt.Errorf("%w: invalid child focus %q", ErrInvalidCommand, p.Focus)
	}
	prevFocus := modern.ChildFocusBalanced
	if cpc.ChildDev != nil && cpc.ChildDev.Focus != "" {
		prevFocus = modern.NormalizeChildFocus(cpc.ChildDev.Focus)
	}
	if prevFocus == nextFocus {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "child_focus_already_set"}
	}
	return ActionPlan{
		CommandType: CmdSetChildFocus,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.child_focus", nil),
			Before:    h.eng.RenderTextRef("en", kernel.NewTextRef("modern.child_focus."+prevFocus, nil)),
			BeforeRef: textRefPtr("modern.child_focus."+prevFocus, nil),
			After:     h.eng.RenderTextRef("en", kernel.NewTextRef("modern.child_focus."+nextFocus, nil)),
			AfterRef:  textRefPtr("modern.child_focus."+nextFocus, nil),
			Delta:     nextFocus,
			DeltaRef:  textRefPtr("modern.child_focus."+nextFocus, nil),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setChildFocusPlan{
			ActorID: actor.ID, ChildID: p.ChildID, PrevFocus: prevFocus, NextFocus: nextFocus,
		},
	}, nil
}

func (h *setChildFocusHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setChildFocusPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_child_focus plan", ErrInvalidCommand)
	}
	chEnt := ctx.State.Entities.Get(p.ChildID)
	if chEnt == nil || !chEnt.Alive {
		return fmt.Errorf("%w: child unavailable", ErrInvalidCommand)
	}
	cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](chEnt, h.eng.Components, modern.CompPerson)
	if !okC {
		return fmt.Errorf("%w: missing child person", ErrInvalidCommand)
	}
	dev := modern.EnsureChildDev(&cpc)
	dev.Focus = p.NextFocus
	if err := kernel.SetComponent(chEnt, h.eng.Components, modern.CompPerson, cpc); err != nil {
		return err
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_focus_changed", map[string]kernel.ParamValue{
		"Child": kernel.EntityParam(p.ChildID),
		"Focus": kernel.RefParam(kernel.NewTextRef("modern.child_focus."+p.NextFocus, nil)),
	}), nil)
	return nil
}

// --- 2. CmdToggleChildExtra ---

type toggleChildExtraPlan struct {
	ActorID     kernel.EntityID
	ChildID     kernel.EntityID
	ExtraID     string
	Enroll      bool
	HHPoolID    kernel.EntityID
	Currency    kernel.ResourceID
	MonthlyCost kernel.Amount
	BWDelta     int
}

type toggleChildExtraHandler struct{ eng *Engine }

func (h *toggleChildExtraHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ToggleChildExtraPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	_, cpc, err := h.eng.lookupMinorChild(state, actor.ID, p.ChildID)
	if err != nil {
		return ActionPlan{}, err
	}
	if cpc.AgeYears < 5 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 5, Detail: "extracurriculars available from child age 5"}
	}
	extraID, okEx := modern.NormalizeChildExtra(p.ExtraID)
	if !okEx {
		return ActionPlan{}, fmt.Errorf("%w: invalid extracurricular %q", ErrInvalidCommand, p.ExtraID)
	}
	has := modern.HasChildExtra(cpc.ChildDev, extraID)
	if p.Enroll {
		if has {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "extracurricular_already_enrolled"}
		}
		if cpc.ChildDev != nil && len(cpc.ChildDev.Extracurriculars) >= modern.MaxChildExtracurriculars {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusBlocked, PrereqTextEN: fmt.Sprintf("Max %d activities", modern.MaxChildExtracurriculars), PrereqTextRU: fmt.Sprintf("Максимум %d кружков", modern.MaxChildExtracurriculars),
				Detail: fmt.Sprintf("maximum %d extracurriculars per child", modern.MaxChildExtracurriculars),
			}
		}
	} else if !has {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "extracurricular_not_enrolled"}
	}

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	cost := modern.ChildExtraMonthlyCostLocal(scaledWage)
	bwDelta := 0
	if pc.ChildCareTier != modern.ChildCareNanny {
		if p.Enroll {
			bwDelta = 2
		} else {
			bwDelta = -2
		}
	}
	if p.Enroll && bwDelta > 0 && modern.ExceedsPhysicalBWCeiling(pc.BandwidthUsed, pc.BandwidthCap, bwDelta) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked, PrereqTextEN: "Mental Bandwidth Ceiling", PrereqTextRU: "Предел ментального ресурса",
			Detail: "exceeds physical mental bandwidth ceiling for extracurricular coordination",
		}
	}
	deltas := []PlanDelta{{
		Label:     kernel.NewTextRef("modern.delta.child_extra", nil),
		Before:    fmt.Sprintf("%v", has),
		After:     fmt.Sprintf("%v", p.Enroll),
		Delta:     extraID,
		DeltaRef:  textRefPtr("modern.child_extra."+extraID, nil),
		BeforeRef: textRefPtr("modern.child_extra."+extraID, nil),
		AfterRef:  textRefPtr("modern.child_extra."+extraID, nil),
	}}
	if p.Enroll && cost > 0 {
		deltas = append(deltas, PlanDelta{
			Label:    kernel.NewTextRef("modern.delta.monthly_fee", nil),
			Before:   h.eng.FormatDisplayMoney(0, cc.Currency),
			After:    h.eng.FormatDisplayMoney(cost, cc.Currency),
			Delta:    "-" + h.eng.FormatDisplayMoney(cost, cc.Currency),
			DeltaRef: signedMoneyBilingualRef(h.eng, -cost, cc.Currency),
		})
	}
	return ActionPlan{
		CommandType:      CmdToggleChildExtra,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: toggleChildExtraPlan{
			ActorID: actor.ID, ChildID: p.ChildID, ExtraID: extraID, Enroll: p.Enroll,
			HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, MonthlyCost: cost, BWDelta: bwDelta,
		},
	}, nil
}

func (h *toggleChildExtraHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(toggleChildExtraPlan)
	if !ok {
		return fmt.Errorf("%w: invalid toggle_child_extra plan", ErrInvalidCommand)
	}
	ws := ctx.State
	chEnt := ws.Entities.Get(p.ChildID)
	if chEnt == nil || !chEnt.Alive {
		return fmt.Errorf("%w: child unavailable", ErrInvalidCommand)
	}
	cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](chEnt, h.eng.Components, modern.CompPerson)
	if !okC {
		return fmt.Errorf("%w: missing child person", ErrInvalidCommand)
	}
	dev := modern.EnsureChildDev(&cpc)
	contractKind := fmt.Sprintf("child_extra:%d:%s", p.ChildID, p.ExtraID)
	if ws.Contracts != nil {
		for _, c := range slices.Clone(ws.Contracts.OutflowsForPayer(p.ActorID)) {
			if c.Kind == contractKind {
				ws.Contracts.Remove(c.ID)
			}
		}
	}
	if p.Enroll {
		modern.AddChildExtra(dev, p.ExtraID)
		if ws.Contracts != nil && p.HHPoolID != 0 && p.MonthlyCost > 0 {
			ws.Contracts.Add(kernel.Contract{
				Kind:      contractKind,
				Payer:     p.ActorID,
				Payee:     p.HHPoolID,
				Resource:  p.Currency,
				Amount:    p.MonthlyCost,
				Priority:  kernel.PriorityDiscretionary,
				OnDefault: kernel.DefaultCancel,
				CreatedAt: ws.Clock.Tick,
			})
		}
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_extra_enrolled", map[string]kernel.ParamValue{
			"Child": kernel.EntityParam(p.ChildID),
			"Extra": kernel.RefParam(kernel.NewTextRef("modern.child_extra."+p.ExtraID, nil)),
		}), nil)
	} else {
		modern.RemoveChildExtra(dev, p.ExtraID)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_extra_dropped", map[string]kernel.ParamValue{
			"Child": kernel.EntityParam(p.ChildID),
			"Extra": kernel.RefParam(kernel.NewTextRef("modern.child_extra."+p.ExtraID, nil)),
		}), nil)
	}
	return kernel.SetComponent(chEnt, h.eng.Components, modern.CompPerson, cpc)
}

// --- 3. CmdMentorChild ---

type mentorChildPlan struct {
	ActorID kernel.EntityID
	ChildID kernel.EntityID
	Kind    string
}

type mentorChildHandler struct{ eng *Engine }

func (h *mentorChildHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p MentorChildPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	_, cpc, err := h.eng.lookupMinorChild(state, actor.ID, p.ChildID)
	if err != nil {
		return ActionPlan{}, err
	}
	if cpc.AgeYears < 2 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 2, Detail: "mentoring sessions available from child age 2"}
	}
	kind, okK := modern.NormalizeParentMentorKind(p.Kind)
	if !okK {
		return ActionPlan{}, fmt.Errorf("%w: invalid mentor kind %q", ErrInvalidCommand, p.Kind)
	}
	if cpc.ChildDev != nil && cpc.ChildDev.MentorSessionsCount > 0 && state.Clock.Tick < cpc.ChildDev.LastMentoredTick+modern.ChildMentorCooldownTicks {
		rem := int(cpc.ChildDev.LastMentoredTick + modern.ChildMentorCooldownTicks - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCooldown, CooldownMonths: rem,
			Detail: fmt.Sprintf("child mentoring on cooldown (%d months)", rem),
		}
	}
	if modern.ExceedsPhysicalBWCeiling(pc.BandwidthUsed, pc.BandwidthCap, 4) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked, PrereqTextEN: "Mental Bandwidth Ceiling", PrereqTextRU: "Предел ментального ресурса",
			Detail: "exceeds physical mental bandwidth ceiling for mentoring session",
		}
	}
	curStress := actor.BaseStats["core:stat:stress"]
	nextStress := clampFloat(curStress-3.0, 0, 100)
	return ActionPlan{
		CommandType: CmdMentorChild,
		GuaranteedDeltas: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.stress", nil),
			Before:   fmt.Sprintf("%.0f", curStress),
			After:    fmt.Sprintf("%.0f", nextStress),
			Delta:    "-3",
			DeltaRef: textRefPtr("modern.preview.minus_3_stress", nil),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: mentorChildPlan{
			ActorID: actor.ID, ChildID: p.ChildID, Kind: kind,
		},
	}, nil
}

func (h *mentorChildHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(mentorChildPlan)
	if !ok {
		return fmt.Errorf("%w: invalid mentor_child plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	chEnt := ws.Entities.Get(p.ChildID)
	if actor == nil || !actor.Alive || chEnt == nil || !chEnt.Alive {
		return fmt.Errorf("%w: actor or child unavailable", ErrInvalidCommand)
	}
	cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](chEnt, h.eng.Components, modern.CompPerson)
	if !okC {
		return fmt.Errorf("%w: missing child person", ErrInvalidCommand)
	}
	dev := modern.EnsureChildDev(&cpc)
	dev.ParentInvolvement = clampFloat(dev.ParentInvolvement+12.0, 0, 100)
	dev.LastMentoredTick = ws.Clock.Tick
	dev.MentorSessionsCount++

	// Probe both primary axes for this mentor kind on the child's LatentAptitudes.
	probeRNG := kernel.SplitRNG(ws.Seed, "parenting.aptitude_probe", chEnt.ID, ws.Clock.Tick)
	axes := modern.ParentMentorAxes(p.Kind)
	primaryAx := axes[probeRNG.IntN(2)]
	cpc.AptitudeDiscovery, _, _ = modern.AdvanceAptitudeDiscovery(cpc.AptitudeDiscovery, primaryAx)

	// Kind-specific child growth.
	bondGain := 7.0
	switch p.Kind {
	case modern.ParentMentorHomework:
		chEnt.BaseStats["core:stat:education"] = clampFloat(chEnt.BaseStats["core:stat:education"]+1.5, 0, 100)
		bondGain = 6.0
	case modern.ParentMentorHobbyCraft:
		bondGain = 8.0
	case modern.ParentMentorLifeCounsel:
		chEnt.BaseStats["core:stat:stress"] = clampFloat(chEnt.BaseStats["core:stat:stress"]-6.0, 0, 100)
		bondGain = 8.0
	case modern.ParentMentorFamilyTrip:
		bondGain = 10.0
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3.0, 0, 100)

	for _, relID := range ws.Graph.FindBetween(actor.ID, chEnt.ID, kernel.RelChild) {
		if rel := ws.Graph.Get(relID); rel != nil {
			rel.Strength = clampFloat(rel.Strength+bondGain, 0, 100)
		}
	}
	for _, relID := range ws.Graph.FindBetween(chEnt.ID, actor.ID, kernel.RelParent) {
		if rel := ws.Graph.Get(relID); rel != nil {
			rel.Strength = clampFloat(rel.Strength+bondGain, 0, 100)
		}
	}
	if err := kernel.SetComponent(chEnt, h.eng.Components, modern.CompPerson, cpc); err != nil {
		return err
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_mentored", map[string]kernel.ParamValue{
		"Child": kernel.EntityParam(p.ChildID),
		"Kind":  kernel.RefParam(kernel.NewTextRef("modern.child_mentor."+p.Kind, nil)),
	}), nil)
	return nil
}

// --- 4. CmdResolveChildMilestone ---

type resolveChildMilestonePlan struct {
	ActorID    kernel.EntityID
	ChildID    kernel.EntityID
	Milestone  string
	Choice     string
	CoFundMode string
}

type resolveChildMilestoneHandler struct{ eng *Engine }

func (h *resolveChildMilestoneHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ResolveChildMilestonePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	_, _, err = h.eng.lookupMinorChild(state, actor.ID, p.ChildID)
	if err != nil {
		return ActionPlan{}, err
	}
	ms := strings.ToLower(strings.TrimSpace(p.Milestone))
	if ms != "secondary_track" && ms != "teen_crossroads" {
		return ActionPlan{}, fmt.Errorf("%w: invalid child milestone %q", ErrInvalidCommand, p.Milestone)
	}
	return ActionPlan{
		CommandType:      CmdResolveChildMilestone,
		GuaranteedDeltas: []PlanDelta{},
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: resolveChildMilestonePlan{
			ActorID: actor.ID, ChildID: p.ChildID, Milestone: ms,
			Choice: strings.ToLower(strings.TrimSpace(p.Choice)), CoFundMode: modern.NormalizeCoFundMode(p.CoFundMode),
		},
	}, nil
}

func (h *resolveChildMilestoneHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(resolveChildMilestonePlan)
	if !ok {
		return fmt.Errorf("%w: invalid resolve_child_milestone plan", ErrInvalidCommand)
	}
	return h.eng.applyChildMilestoneChoice(ctx, p.ActorID, p.ChildID, p.Milestone, p.Choice, p.CoFundMode)
}

func (e *Engine) applyChildMilestoneChoice(ctx *kernel.TickContext, actorID, childID kernel.EntityID, milestone, choice, coFund string) error {
	ws := ctx.State
	chEnt := ws.Entities.Get(childID)
	if chEnt == nil || !chEnt.Alive {
		return nil
	}
	cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](chEnt, e.Components, modern.CompPerson)
	if !okC {
		return nil
	}
	dev := modern.EnsureChildDev(&cpc)
	switch milestone {
	case "secondary_track":
		track := choice
		if track == "" || track == "child_choice" || !modern.IsValidSecondaryTrack(track) {
			track = modern.PickChildSecondaryTrack(cpc, ws.Seed, childID, ws.Clock.Tick)
		}
		cpc.SecondaryTrack = track
		dev.SecondaryTrackChosen = true
		_ = kernel.SetComponent(chEnt, e.Components, modern.CompPerson, cpc)
	case "teen_crossroads":
		desired := modern.NormalizeCrossroadsChoice(choice)
		if desired == modern.CrossroadsUndecided {
			desired = modern.CrossroadsUniPrep
		}
		// Compliance scales with RelChild strength: >=70 (90%), 45-69 (65%), <45 (35%).
		trust := 65.0
		if rels := ws.Graph.FindBetween(actorID, childID, kernel.RelChild); len(rels) > 0 {
			if rel := ws.Graph.Get(rels[0]); rel != nil {
				trust = rel.Strength
			}
		}
		complyProb := 0.35
		switch {
		case trust >= 70:
			complyProb = 0.90
		case trust >= 45:
			complyProb = 0.65
		}
		finalChoice := desired
		if kernel.SplitRNG(ws.Seed, "parenting.crossroads_comply", childID, ws.Clock.Tick).Float64() >= complyProb {
			// Teen asserts own aptitude-driven preference.
			lat := modern.EffectiveLatentAptitudes(cpc, ws.Seed, childID)
			if lat.Analytical >= 13 || lat.Verbal >= 13 {
				finalChoice = modern.CrossroadsUniPrep
			} else if lat.Practical >= 13 || lat.Kinesthetic >= 13 {
				finalChoice = modern.CrossroadsTradeApp
			} else {
				finalChoice = modern.CrossroadsWorkforce
			}
		}
		dev.CrossroadsChoice = finalChoice
		dev.CrossroadsPrompted = true
		dev.CoFundUniMode = modern.NormalizeCoFundMode(coFund)
		_ = kernel.SetComponent(chEnt, e.Components, modern.CompPerson, cpc)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_crossroads_chosen", map[string]kernel.ParamValue{
			"Child":  kernel.EntityParam(childID),
			"Choice": kernel.RefParam(kernel.NewTextRef("modern.child_crossroads."+finalChoice, nil)),
		}), nil)
	}
	return nil
}

// --- 5. CmdSetSelfElderCare ---

type setSelfElderCarePlan struct {
	ActorID      kernel.EntityID
	PrevMode     string
	NextMode     string
	TogglePhysio bool
	PrevPhysio   bool
	NextPhysio   bool
	MonthlyCost  kernel.Amount
	Currency     kernel.ResourceID
}

type setSelfElderCareHandler struct{ eng *Engine }

func (h *setSelfElderCareHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetSelfElderCarePayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	careNeed := modern.CareNeedTier(hc.ElderAutonomy)
	if pc.AgeYears < 65 && careNeed == modern.CareNeedNone {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 65, Detail: "self elder care available from age 65"}
	}
	prevMode := modern.NormalizeSelfElderCareMode(pc.SelfElderCareMode)
	nextMode := prevMode
	if strings.TrimSpace(p.Mode) != "" {
		raw := strings.ToLower(strings.TrimSpace(p.Mode))
		nextMode = modern.NormalizeSelfElderCareMode(raw)
		if raw != nextMode {
			return ActionPlan{}, fmt.Errorf("%w: invalid self elder care mode %q", ErrInvalidCommand, p.Mode)
		}
	}
	if nextMode == modern.SelfElderCareFamilyHome {
		if pc.ReciprocalCare == nil || !pc.ReciprocalCare.Accepted || pc.ReciprocalCare.Mode != modern.ReciprocalModeCoResidence {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusPrereq, PrereqTextEN: "Family Co-Residence Offer", PrereqTextRU: "Предложение совместного проживания",
				Detail: "family co-residence requires an accepted adult child offer",
			}
		}
	}
	prevPhysio := hc.ElderAutonomy != nil && hc.ElderAutonomy.PhysioActive
	nextPhysio := prevPhysio
	if p.TogglePhysio {
		nextPhysio = !prevPhysio
	}
	if prevMode == nextMode && prevPhysio == nextPhysio {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "self_elder_care_already_set"}
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	cost := modern.SelfElderCareMonthlyCostLocal(nextMode, hc.ElderAutonomy, scaledWage)
	if nextPhysio {
		cost += modern.PhysioMonthlyCostLocal(scaledWage)
	}
	if cost > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, cost) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: cost, RequiredCcy: cc.Currency,
			Detail: "insufficient funds for elder care plan",
		}
	}
	return ActionPlan{
		CommandType: CmdSetSelfElderCare,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.self_elder_care", nil),
			Before:    h.eng.RenderTextRef("en", kernel.NewTextRef("modern.elder_care."+prevMode, nil)),
			BeforeRef: textRefPtr("modern.elder_care."+prevMode, nil),
			After:     h.eng.RenderTextRef("en", kernel.NewTextRef("modern.elder_care."+nextMode, nil)),
			AfterRef:  textRefPtr("modern.elder_care."+nextMode, nil),
			Delta:     nextMode,
			DeltaRef:  textRefPtr("modern.elder_care."+nextMode, nil),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setSelfElderCarePlan{
			ActorID: actor.ID, PrevMode: prevMode, NextMode: nextMode,
			TogglePhysio: p.TogglePhysio, PrevPhysio: prevPhysio, NextPhysio: nextPhysio,
			MonthlyCost: cost, Currency: cc.Currency,
		},
	}, nil
}

func (h *setSelfElderCareHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setSelfElderCarePlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_self_elder_care plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	pc.SelfElderCareMode = p.NextMode
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	if hc.ElderAutonomy == nil {
		hc.ElderAutonomy = &modern.ElderAutonomyState{}
	}
	hc.ElderAutonomy.PhysioActive = p.NextPhysio
	hc.ElderAutonomy.ActiveCareQuality = modern.SelfElderCareQuality(p.NextMode, modern.CareNeedTier(hc.ElderAutonomy))
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc); err != nil {
		return err
	}
	ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.self_elder_care_changed", map[string]kernel.ParamValue{
		"Mode": kernel.RefParam(kernel.NewTextRef("modern.elder_care."+p.NextMode, nil)),
	}), nil)
	return nil
}

// --- 6. CmdRespondReciprocalCare ---

type respondReciprocalCarePlan struct {
	ActorID kernel.EntityID
	ChildID kernel.EntityID
	Accept  bool
}

type respondReciprocalCareHandler struct{ eng *Engine }

func (h *respondReciprocalCareHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RespondReciprocalCarePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.ReciprocalCare == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "no active reciprocal care offer"}
	}
	chID := p.ChildID
	if chID == 0 {
		chID = pc.ReciprocalCare.ChildID
	}
	return ActionPlan{
		CommandType:      CmdRespondReciprocalCare,
		GuaranteedDeltas: []PlanDelta{},
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData:     respondReciprocalCarePlan{ActorID: actor.ID, ChildID: chID, Accept: p.Accept},
	}, nil
}

func (h *respondReciprocalCareHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(respondReciprocalCarePlan)
	if !ok {
		return fmt.Errorf("%w: invalid respond_reciprocal_care plan", ErrInvalidCommand)
	}
	return h.eng.applyReciprocalCareResponse(ctx, p.ActorID, p.Accept)
}

func (e *Engine) applyReciprocalCareResponse(ctx *kernel.TickContext, actorID kernel.EntityID, accept bool) error {
	ws := ctx.State
	actor := ws.Entities.Get(actorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok || pc.ReciprocalCare == nil {
		return nil
	}
	offer := *pc.ReciprocalCare
	if accept {
		pc.ReciprocalCare.Accepted = true
		switch offer.Mode {
		case modern.ReciprocalModeCoResidence:
			pc.SelfElderCareMode = modern.SelfElderCareFamilyHome
		case modern.ReciprocalModeCostAide:
			pc.SelfElderCareMode = modern.SelfElderCareInHomeAide
		case modern.ReciprocalModeCostFac:
			pc.SelfElderCareMode = modern.SelfElderCareAssisted
		}
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.elder_reciprocal_care", map[string]kernel.ParamValue{
			"Child": kernel.EntityParam(offer.ChildID),
			"Mode":  kernel.RefParam(kernel.NewTextRef("modern.elder_care."+pc.SelfElderCareMode, nil)),
		}), nil)
	} else {
		pc.ReciprocalCare = nil
	}
	return kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
}

// --- Interrupt Dispatchers ---

func (e *Engine) resolveChildSecondaryTrack(ctx *kernel.TickContext, choiceID string) {
	// Format: "track:<childID>:<track>"
	parts := strings.Split(choiceID, ":")
	if len(parts) < 3 {
		return
	}
	cid, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		return
	}
	_ = e.applyChildMilestoneChoice(ctx, ctx.State.ActiveActorID, kernel.EntityID(cid), "secondary_track", parts[2], modern.CoFundNone)
}

func (e *Engine) resolveChildTeenCrossroads(ctx *kernel.TickContext, choiceID string) {
	// Format: "cross:<childID>:<choice>:<cofund>"
	parts := strings.Split(choiceID, ":")
	if len(parts) < 4 {
		return
	}
	cid, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		return
	}
	_ = e.applyChildMilestoneChoice(ctx, ctx.State.ActiveActorID, kernel.EntityID(cid), "teen_crossroads", parts[2], parts[3])
}

func (e *Engine) resolveElderReciprocalCare(ctx *kernel.TickContext, choiceID string) {
	_ = e.applyReciprocalCareResponse(ctx, ctx.State.ActiveActorID, choiceID == "accept_care")
}
