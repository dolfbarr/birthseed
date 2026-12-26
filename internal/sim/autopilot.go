package sim

import (
	"encoding/json"
	"fmt"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/systems/household"
)

// CmdToggleAutopilot arms, disarms, configures, or resumes Whole-Character Autopilot Mode.
const CmdToggleAutopilot = "toggle_autopilot"

// ToggleAutopilotPayload configures Whole-Character Autopilot on the active protagonist.
type ToggleAutopilotPayload struct {
	Enabled          *bool                       `json:"enabled,omitempty"`
	Preset           modern.AutopilotPreset      `json:"preset,omitempty"`
	Milestones       *modern.MilestoneGuardrails `json:"milestones,omitempty"`
	ResumeAfterPause bool                        `json:"resume_after_pause,omitempty"`
	DomainCareer     *bool                       `json:"domain_career,omitempty"`
	DomainFinance    *bool                       `json:"domain_finance,omitempty"`
	DomainRomance    *bool                       `json:"domain_romance,omitempty"`
	DomainSocial     *bool                       `json:"domain_social,omitempty"`
	DomainHealth     *bool                       `json:"domain_health,omitempty"`
}

type toggleAutopilotPlan struct {
	ActorID          kernel.EntityID
	NextEnabled      bool
	NextPreset       modern.AutopilotPreset
	NextMilestones   modern.MilestoneGuardrails
	ResumeAfterPause bool
	ChangedState     bool
	DomainCareer     *bool
	DomainFinance    *bool
	DomainRomance    *bool
	DomainSocial     *bool
	DomainHealth     *bool
}

type toggleAutopilotHandler struct{ eng *Engine }

func (h *toggleAutopilotHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ToggleAutopilotPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	if state == nil || state.ActiveActorID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: no active character", ErrInvalidCommand)
	}
	actor := state.Entities.Get(state.ActiveActorID)
	if actor == nil {
		return ActionPlan{}, fmt.Errorf("%w: active character missing", ErrInvalidCommand)
	}
	if !actor.Alive && !p.ResumeAfterPause && (p.Enabled == nil || *p.Enabled) {
		return ActionPlan{}, fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}

	nextEnabled := pc.Autopilot.Enabled
	hasDomainUpdate := p.DomainCareer != nil || p.DomainFinance != nil || p.DomainRomance != nil || p.DomainSocial != nil || p.DomainHealth != nil
	if p.Enabled != nil {
		nextEnabled = *p.Enabled
	} else if p.Preset == "" && p.Milestones == nil && !p.ResumeAfterPause && !hasDomainUpdate {
		nextEnabled = !pc.Autopilot.Enabled
	}
	if nextEnabled && h.eng.isScenarioAutopilotDisabled() {
		return ActionPlan{}, fmt.Errorf("%w: autopilot is disabled in this scenario", ErrInvalidCommand)
	}

	nextPreset := pc.Autopilot.Preset
	if p.Preset != "" {
		nextPreset = modern.NormalizeAutopilotPreset(string(p.Preset))
	} else if nextPreset == "" {
		nextPreset = modern.AutopilotPresetPersonality
	}

	nextMs := pc.Autopilot.Milestones
	if p.Milestones != nil {
		nextMs = *p.Milestones
	} else if !pc.Autopilot.Enabled && nextEnabled && nextMs == (modern.MilestoneGuardrails{}) && pc.Autopilot.LastAutoDecisionTick == 0 {
		nextMs = modern.MilestoneGuardrailsForMode(modern.MilestoneModeStandard)
	}

	stateKey := "modern.autopilot.state.off"
	if nextEnabled {
		stateKey = "modern.autopilot.state.on"
	}
	prevKey := "modern.autopilot.state.off"
	if pc.Autopilot.Enabled {
		prevKey = "modern.autopilot.state.on"
	}
	stateRef := kernel.NewTextRef(stateKey, nil)
	prevRef := kernel.NewTextRef(prevKey, nil)
	presetRef := kernel.NewTextRef("modern.autopilot.preset."+string(nextPreset), nil)

	return ActionPlan{
		CommandType: CmdToggleAutopilot,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.autopilot.state.on", nil),
			Before:    h.eng.RenderTextRef("en", prevRef),
			BeforeRef: &prevRef,
			After:     fmt.Sprintf("%s (%s)", h.eng.RenderTextRef("en", stateRef), h.eng.RenderTextRef("en", presetRef)),
			AfterRef:  &stateRef,
			Delta:     string(nextPreset),
			DeltaRef:  &presetRef,
		}},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
		InternalData: toggleAutopilotPlan{
			ActorID:          actor.ID,
			NextEnabled:      nextEnabled,
			NextPreset:       nextPreset,
			NextMilestones:   nextMs,
			ResumeAfterPause: p.ResumeAfterPause,
			ChangedState:     pc.Autopilot.Enabled != nextEnabled || pc.Autopilot.Preset != nextPreset,
			DomainCareer:     p.DomainCareer,
			DomainFinance:    p.DomainFinance,
			DomainRomance:    p.DomainRomance,
			DomainSocial:     p.DomainSocial,
			DomainHealth:     p.DomainHealth,
		},
	}, nil
}

func (h *toggleAutopilotHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(toggleAutopilotPlan)
	if !ok {
		return fmt.Errorf("%w: invalid toggle_autopilot plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !ok {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}

	wasEnabled := pc.Autopilot.Enabled
	if !wasEnabled && p.NextEnabled {
		pc.Autopilot.ManualGuardrailsBackup = pc.AutoPilotGuardrails
	} else if wasEnabled && !p.NextEnabled {
		pc.AutoPilotGuardrails = pc.Autopilot.ManualGuardrailsBackup
	}

	pc.Autopilot.Enabled = p.NextEnabled
	pc.Autopilot.Preset = p.NextPreset
	pc.Autopilot.Milestones = p.NextMilestones
	if p.DomainCareer != nil {
		pc.Autopilot.DomainCareer = modern.BoolPtr(*p.DomainCareer)
	}
	if p.DomainFinance != nil {
		pc.Autopilot.DomainFinance = modern.BoolPtr(*p.DomainFinance)
	}
	if p.DomainRomance != nil {
		pc.Autopilot.DomainRomance = modern.BoolPtr(*p.DomainRomance)
	}
	if p.DomainSocial != nil {
		pc.Autopilot.DomainSocial = modern.BoolPtr(*p.DomainSocial)
	}
	if p.DomainHealth != nil {
		pc.Autopilot.DomainHealth = modern.BoolPtr(*p.DomainHealth)
	}

	if p.ResumeAfterPause || !p.NextEnabled {
		if pc.Autopilot.PausedReasonKey != "" {
			if pc.Autopilot.LastMilestoneTicks == nil {
				pc.Autopilot.LastMilestoneTicks = make(map[string]kernel.Tick)
			}
			pc.Autopilot.LastMilestoneTicks[pc.Autopilot.PausedReasonKey] = ws.Clock.Tick
		}
		pc.Autopilot.PausedReasonKey = ""
		pc.Autopilot.PausedTick = 0
		pc.Autopilot.PausedInterruptID = ""
	}

	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}

	if p.ChangedState {
		stKey := "modern.autopilot.state.off"
		if p.NextEnabled {
			stKey = "modern.autopilot.state.on"
		}
		ctx.RecordChronicle("autopilot", kernel.NewTextRef("modern.chron.autopilot_toggled", map[string]kernel.ParamValue{
			"State":  kernel.RefParam(kernel.NewTextRef(stKey, nil)),
			"Preset": kernel.RefParam(kernel.NewTextRef("modern.autopilot.preset."+string(p.NextPreset), nil)),
		}), nil)
	}
	return nil
}

func (e *Engine) isAutopilotArmedAlive() bool {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 || e.isScenarioAutopilotDisabled() {
		return false
	}
	actor := e.State.Entities.Get(e.State.ActiveActorID)
	if actor == nil || !actor.Alive {
		return false
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	return ok && pc.Autopilot.Enabled
}

func (e *Engine) checkExistingAutopilotPause() (bool, string) {
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return false, ""
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok || !pc.Autopilot.Enabled || pc.Autopilot.PausedReasonKey == "" {
		return false, ""
	}
	if pc.Autopilot.PausedInterruptID != "" {
		if len(ws.PendingInterrupts) > 0 && ws.PendingInterrupts[0].ID == pc.Autopilot.PausedInterruptID {
			return true, pc.Autopilot.PausedReasonKey
		}
		// Player manually resolved the pausing interrupt: clear pause automatically.
		pc.Autopilot.PausedReasonKey = ""
		pc.Autopilot.PausedTick = 0
		pc.Autopilot.PausedInterruptID = ""
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		return false, ""
	}
	if ws.Clock.Tick == pc.Autopilot.PausedTick {
		return true, pc.Autopilot.PausedReasonKey
	}
	// V32-SIM-26: Clear stale non-interrupt pause reason after manual tick advance.
	pc.Autopilot.PausedReasonKey = ""
	pc.Autopilot.PausedTick = 0
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
	return false, ""
}

type preTickMilestoneSnap struct {
	Alive          bool
	Employed       bool
	DegreesCount   int
	ChildrenCount  int
	LegalStatus    string
	InCrisis       bool
	OwnedBizCount  int
	EnrolledDegree string
}

func (e *Engine) captureMilestoneSnap() preTickMilestoneSnap {
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return preTickMilestoneSnap{}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	hp := actor.BaseStats["core:stat:health"]
	st := actor.BaseStats["core:stat:stress"]
	legal := pc.LegalStatus
	if legal == "" {
		legal = modern.LegalStatusClean
	}
	children := 0
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
		if ch := ws.Entities.Get(edge.To); ch != nil && ch.Alive {
			children++
		}
	}
	bizCount := 0
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if b := ws.Entities.Get(edge.To); b != nil && b.Alive && b.Kind == kernel.KindBusiness {
			bizCount++
		}
	}
	inCrisis := hp <= 30 || pc.ChronicBurnout || st >= 85 || ws.Clock.Tick < pc.BankruptUntilTick
	return preTickMilestoneSnap{
		Alive:          actor.Alive,
		Employed:       hasCar && car.EmployerID != 0,
		DegreesCount:   len(pc.EarnedDegrees),
		ChildrenCount:  children,
		LegalStatus:    legal,
		InCrisis:       inCrisis,
		OwnedBizCount:  bizCount,
		EnrolledDegree: pc.EnrolledDegree,
	}
}

func (e *Engine) syncAutopilotHireTick(pre preTickMilestoneSnap) {
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	nowEmployed := hasCar && car.EmployerID != 0
	if !pre.Employed && nowEmployed {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok && pc.Autopilot.Enabled {
			pc.Autopilot.LastHireTick = ws.Clock.Tick
			_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		}
	}
}

func appendAutopilotChronicle(ws *kernel.WorldState, text kernel.TextRef) {
	ws.AppendChronicle(kernel.ChronicleEntry{
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextChronicleSeq(),
		ActorID:  ws.ActiveActorID,
		Category: "autopilot",
		Text:     text,
	})
}

func (e *Engine) triggerAutopilotPause(actor *kernel.Entity, pc *modern.PersonComponent, reasonKey, interruptID string) {
	ws := e.State
	if pc.Autopilot.LastMilestoneTicks == nil {
		pc.Autopilot.LastMilestoneTicks = make(map[string]kernel.Tick)
	}
	pc.Autopilot.PausedReasonKey = reasonKey
	pc.Autopilot.PausedTick = ws.Clock.Tick
	pc.Autopilot.PausedInterruptID = interruptID
	pc.Autopilot.LastMilestoneTicks[reasonKey] = ws.Clock.Tick
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, *pc)

	appendAutopilotChronicle(ws, kernel.NewTextRef("modern.chron.autopilot_paused", map[string]kernel.ParamValue{
		"Reason": kernel.RefParam(kernel.NewTextRef(reasonKey, nil)),
	}))
}

func (e *Engine) isMilestoneInCooldown(pc modern.PersonComponent, reasonKey string, minGap kernel.Tick) bool {
	if pc.Autopilot.LastMilestoneTicks == nil || minGap <= 0 {
		return false
	}
	last, ok := pc.Autopilot.LastMilestoneTicks[reasonKey]
	return ok && (e.State.Clock.Tick-last) < minGap
}

func matchesInterruptMilestone(head kernel.PendingInterrupt, g modern.MilestoneGuardrails, pc modern.PersonComponent) (bool, string) {
	sid := strings.ToLower(head.StoryletID)
	switch sid {
	case modern.StoryletCareerLayoffNotice:
		return g.LayoffOrTermination, "modern.autopilot.pause.layoff"
	case "tax_enforcement_hearing", "tax_audit_notice":
		return g.ArrestIndictmentAudit, "modern.autopilot.pause.legal"
	case "health_scare", "burnout_warning", "stress_overwork_crisis", "bankruptcy_restructure",
		modern.StoryletStressBreakTier2, modern.StoryletStressBreakTier3,
		modern.StoryletHealthAcuteSevere, modern.StoryletHealthInjurySevere,
		modern.StoryletHabitOverdoseCrisis, modern.StoryletYouthExpulsion, "autopilot_guardrail",
		modern.StoryletDisasterStrike, modern.StoryletDisasterTsunamiEvac:
		return g.ChronicIllnessOrCrisis, "modern.autopilot.pause.crisis"
	case modern.StoryletRomanceFirstSpark:
		return g.MarriageOrProposal, "modern.autopilot.pause.marriage"
	}
	if pc.PendingLayoff != nil && g.LayoffOrTermination {
		return true, "modern.autopilot.pause.layoff"
	}
	if strings.Contains(sid, "marriage") || strings.Contains(sid, "proposal") || strings.Contains(sid, "divorce") {
		return g.MarriageOrProposal, "modern.autopilot.pause.marriage"
	}
	// PT-14: Exact childbirth/adoption milestone allowlist (never loose substring "child" which falsely
	// matched 17+ childhood/birthday/pet/grandchild storylets).
	switch sid {
	case modern.StoryletBirthParentalLeave, modern.StoryletFamilyAdoptionMatch, "child_birth_decision":
		if g.ChildBirthOrAdoption {
			return true, "modern.autopilot.pause.child"
		}
	case modern.StoryletChildSecondaryTrack, modern.StoryletChildTeenCrossroads:
		if g.ChildBirthOrAdoption && pc.AgeYears >= 18 {
			return true, "modern.autopilot.pause.child"
		}
	}
	if strings.Contains(sid, "arrest") || strings.Contains(sid, "indict") || strings.Contains(sid, "audit") {
		return g.ArrestIndictmentAudit, "modern.autopilot.pause.legal"
	}
	if strings.Contains(sid, "expat") || strings.Contains(sid, "relocat") || strings.Contains(sid, "visa") {
		return g.InternationalRelocation, "modern.autopilot.pause.relocation"
	}
	return false, ""
}

func (e *Engine) checkPostTickMilestones(pre preTickMilestoneSnap) (bool, string) {
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return false, ""
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok || !pc.Autopilot.Enabled {
		return false, ""
	}
	g := pc.Autopilot.Milestones

	// 1. Death or Heir Selection.
	if pre.Alive && !actor.Alive && g.DeathOrHeirSelection {
		e.triggerAutopilotPause(actor, &pc, "modern.autopilot.pause.death", "")
		return true, "modern.autopilot.pause.death"
	}
	if !actor.Alive {
		return false, ""
	}

	// 2. University Graduation.
	if g.UniversityGraduation && len(pc.EarnedDegrees) > pre.DegreesCount {
		e.triggerAutopilotPause(actor, &pc, "modern.autopilot.pause.graduation", "")
		return true, "modern.autopilot.pause.graduation"
	}

	// 3. Spontaneous Child Birth / Adoption.
	if g.ChildBirthOrAdoption {
		children := 0
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
			if ch := ws.Entities.Get(edge.To); ch != nil && ch.Alive {
				children++
			}
		}
		if children > pre.ChildrenCount {
			e.triggerAutopilotPause(actor, &pc, "modern.autopilot.pause.child", "")
			return true, "modern.autopilot.pause.child"
		}
	}

	// 4. Legal Status Escalation (clean -> under_audit / indicted / incarcerated).
	curLegal := pc.LegalStatus
	if curLegal == "" {
		curLegal = modern.LegalStatusClean
	}
	if g.ArrestIndictmentAudit && curLegal != pre.LegalStatus && curLegal != modern.LegalStatusClean {
		e.triggerAutopilotPause(actor, &pc, "modern.autopilot.pause.legal", "")
		return true, "modern.autopilot.pause.legal"
	}

	// 5. Involuntary Layoff or Owned Business Liquidation.
	if g.LayoffOrTermination {
		car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
		nowEmp := hasCar && car.EmployerID != 0
		bizNow := 0
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			if b := ws.Entities.Get(edge.To); b != nil && b.Alive && b.Kind == kernel.KindBusiness {
				bizNow++
			}
		}
		if (pre.Employed && !nowEmp && !e.isMilestoneInCooldown(pc, "modern.autopilot.pause.layoff", 2)) ||
			bizNow < pre.OwnedBizCount {
			e.triggerAutopilotPause(actor, &pc, "modern.autopilot.pause.layoff", "")
			return true, "modern.autopilot.pause.layoff"
		}
	}

	// 6. Chronic Illness, Burnout or Acute Solvency Crisis (rising edge + 12-tick cooldown).
	if g.ChronicIllnessOrCrisis {
		hp := actor.BaseStats["core:stat:health"]
		st := actor.BaseStats["core:stat:stress"]
		cashUSD := modern.ComputeLiquidUSD(ws, actor.ID)
		hasArrears := false
		for _, c := range ws.Contracts.ActiveOutflows() {
			if c.Payer == actor.ID && c.ArrearsAmount > 0 {
				hasArrears = true
				break
			}
		}
		nowCrisis := hp <= 30 || pc.ChronicBurnout || st >= 85 || ws.Clock.Tick < pc.BankruptUntilTick || (cashUSD == 0 && hasArrears)
		if nowCrisis && !pre.InCrisis && !e.isMilestoneInCooldown(pc, "modern.autopilot.pause.crisis", 12) {
			e.triggerAutopilotPause(actor, &pc, "modern.autopilot.pause.crisis", "")
			return true, "modern.autopilot.pause.crisis"
		}
	}

	return false, ""
}

func (e *Engine) buildAutopilotProfile() (modern.CharacterProfile, *kernel.Entity, modern.PersonComponent, modern.CityComponent, modern.CountryComponent, bool) {
	ws := e.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return modern.CharacterProfile{}, nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, false
	}

	hp := actor.BaseStats["core:stat:health"]
	st := actor.BaseStats["core:stat:stress"]
	edu := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	rep := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	cred := actor.BaseStats["core:stat:credit_score"]
	traumaLoad, _ := modern.EffectiveTraumaLoad(pc.ActiveTraumas, ws.Clock.Tick)

	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	employed := hasCar && car.EmployerID != 0
	var salUSD kernel.Amount
	var empDistress int
	if employed {
		salUSD = modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, kernel.ReserveCurrency)
		if empEnt := ws.Entities.Get(car.EmployerID); empEnt != nil {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](empEnt, e.Components, modern.CompFirm); okF {
				empDistress = fc.DistressStreak
			}
		}
	}

	maxDegRank := 0
	for _, d := range pc.EarnedDegrees {
		r := degreeTierRank(d.Tier)
		if r > maxDegRank {
			maxDegRank = r
		}
	}

	hasSpouse := false
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelSpouse) {
		if sp := ws.Entities.Get(edge.To); sp != nil && sp.Alive {
			hasSpouse = true
			break
		}
	}
	minorChildren := 0
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
		if ch := ws.Entities.Get(edge.To); ch != nil && ch.Alive {
			if cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](ch, e.Components, modern.CompPerson); okC && cpc.AgeYears < 18 {
				minorChildren++
			}
		}
	}

	contactCount := 0
	sumStr := 0.0
	lowStrCount := 0
	seenContacts := make(map[kernel.EntityID]bool)
	for _, kind := range []string{kernel.RelSpouse, kernel.RelChild, kernel.RelParent, kernel.RelSibling, kernel.RelFriend, kernel.RelMentor} {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kind) {
			otherID := edge.OtherEnd(actor.ID)
			if seenContacts[otherID] {
				continue
			}
			ent := ws.Entities.Get(otherID)
			if ent == nil || !ent.Alive || ent.Kind != kernel.KindPerson {
				continue
			}
			seenContacts[otherID] = true
			contactCount++
			sumStr += edge.Strength
			if edge.Strength < 50 {
				lowStrCount++
			}
		}
	}
	avgStr := 60.0
	famStrain := 0.0
	if contactCount > 0 {
		avgStr = sumStr / float64(contactCount)
		famStrain = float64(lowStrCount) / float64(contactCount)
	}

	ownsHome := e.actorOwnsPrimaryHome(actor.ID, pc.ResidenceCityID)
	sharedHousing := modern.HasSharedHousingPartner(ws, e.Components, actor.ID, pc.ResidenceCityID)
	agg := e.itemAggregateEffects(ws, actor.ID)
	rentL, livL, _ := household.EstimateMonthlyLivingCostWithHousehold(ws, city, cc, pc, ownsHome, sharedHousing, agg)
	nwUSDForItems := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)
	itemUpkeepL := modern.EstimateMonthlyItemUpkeep(ws, e.Components, e.Bundle, actor.ID, &city, &cc, &car, nwUSDForItems)
	outflowUSD := modern.ConvertCurrencyFX(ws, rentL+livL+itemUpkeepL, cc.Currency, kernel.ReserveCurrency)

	var arrearsUSD, debtSvcUSD kernel.Amount
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer != actor.ID {
			continue
		}
		if c.ArrearsAmount > 0 {
			arrearsUSD += modern.ConvertCurrencyFX(ws, c.ArrearsAmount, c.Resource, kernel.ReserveCurrency)
		}
		if c.Priority == kernel.PrioritySecuredDebt || c.Priority == kernel.PriorityUnsecuredDebt {
			debtSvcUSD += modern.ConvertCurrencyFX(ws, c.Amount, c.Resource, kernel.ReserveCurrency)
		}
		outflowUSD += modern.ConvertCurrencyFX(ws, c.Amount, c.Resource, kernel.ReserveCurrency)
	}

	liquidUSD := modern.ComputeLiquidUSD(ws, actor.ID)
	nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)

	var eqUSD, bondUSD kernel.Amount
	bizCount, selfMgmtBiz := 0, 0
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		target := ws.Entities.Get(edge.To)
		if target == nil || !target.Alive {
			continue
		}
		switch target.Kind {
		case kernel.KindMarket:
			if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](target, e.Components, modern.CompMarket); okM {
				millis := int64(edge.Meta["qty_millis"])
				if millis <= 0 {
					millis = int64(edge.Meta["qty"]) * 1000
				}
				if val, mErr := kernel.MulDiv(mc.Price, millis, 1000); mErr == nil && val > 0 {
					eqUSD += modern.ConvertCurrencyFX(ws, val, mc.Currency, kernel.ReserveCurrency)
				}
			}
		case kernel.KindItem:
			if dep, okD, _ := kernel.GetComponent[modern.DepositComponent](target, e.Components, modern.CompDeposit); okD && dep.Principal > 0 {
				bondUSD += modern.ConvertCurrencyFX(ws, dep.Principal, dep.Currency, kernel.ReserveCurrency)
			} else if bond, okB, _ := kernel.GetComponent[modern.BondHoldingComponent](target, e.Components, modern.CompBond); okB && bond.Principal > 0 {
				mv := modern.EstimateBondMarketValue(ws, e.Components, bond)
				bondUSD += modern.ConvertCurrencyFX(ws, mv, bond.Currency, kernel.ReserveCurrency)
			}
		case kernel.KindBusiness:
			bizCount++
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](target, e.Components, modern.CompFirm); okF && fc.PlayerOwned && !fc.HasGM {
				selfMgmtBiz++
			}
		default:
		}
	}

	eqShare, bondShare := 0.0, 0.0
	if totInv := eqUSD + bondUSD; totInv > 0 {
		eqShare = float64(eqUSD) / float64(totInv)
		bondShare = float64(bondUSD) / float64(totInv)
	}

	var netIncUSD kernel.Amount
	if employed {
		netIncL, _ := e.monthlyIncomeAndTaxLocal(ws, pc, car, cc)
		netIncUSD = modern.ConvertCurrencyFX(ws, netIncL, cc.Currency, kernel.ReserveCurrency)
	}

	scaledMed := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	medUSD := modern.ConvertCurrencyFX(ws, scaledMed, cc.Currency, kernel.ReserveCurrency)

	var infl, polRate, unemp, stab float64
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		infl = cEnt.BaseStats["modern:stat:inflation"]
		polRate = cEnt.BaseStats["modern:stat:policy_rate"]
		unemp = cEnt.BaseStats["modern:stat:unemployment"]
		stab = cEnt.BaseStats["modern:stat:stability"]
	}

	prof := modern.BuildCharacterProfile(modern.CharacterProfileInput{
		Person:                   pc,
		CurrentTick:              ws.Clock.Tick,
		Health:                   hp,
		Stress:                   st,
		Education:                edu,
		Reputation:               rep,
		CreditScore:              cred,
		TraumaLoad:               traumaLoad,
		Employed:                 employed,
		CurrentRung:              car.Rung,
		TenureMonths:             car.TenureMonths,
		Performance:              car.Performance,
		MonthlySalaryUSD:         salUSD,
		EmployerDistress:         empDistress,
		HighestDegreeRank:        maxDegRank,
		HasSpouse:                hasSpouse,
		MinorChildrenCount:       minorChildren,
		FamilyStrain:             famStrain,
		ContactCount:             contactCount,
		AvgStrength:              avgStr,
		LiquidCashUSD:            liquidUSD,
		MonthlyOutflowUSD:        outflowUSD,
		NetWorthUSD:              nwUSD,
		ArrearsUSD:               arrearsUSD,
		MonthlyDebtServiceUSD:    debtSvcUSD,
		MonthlyNetIncomeUSD:      netIncUSD,
		OwnsPrimaryHome:          ownsHome,
		BusinessCount:            bizCount,
		SelfManagedBusinessCount: selfMgmtBiz,
		EquityShare:              eqShare,
		BondShare:                bondShare,
		Inflation:                infl,
		PolicyRate:               polRate,
		Unemployment:             unemp,
		StabilityIndex:           stab,
		EffectiveTaxRate:         cc.IncomeTaxRate,
		MedianWageUSD:            medUSD,
	})
	return prof, actor, pc, city, cc, true
}

func degreeTierRank(tier string) int {
	switch tier {
	case modern.DegreeVocational:
		return 1
	case modern.DegreeBachelors:
		return 2
	case modern.DegreeMasters:
		return 3
	case modern.DegreeMBA:
		return 4
	case modern.DegreeProfessional:
		return 5
	case modern.DegreePhD:
		return 6
	default:
		return 0
	}
}

func (e *Engine) recordAutopilotDecision(actorID kernel.EntityID, actionRef kernel.TextRef, scored modern.ScoredCandidate, countThisTick *int) {
	ws := e.State
	if actor := ws.Entities.Get(actorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			pc.Autopilot.LastAutoDecisionTick = ws.Clock.Tick
			_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		}
	}
	if countThisTick != nil && *countThisTick >= 2 {
		return
	}
	d1, d2 := modern.TopTwoDrivers(scored.Drivers)
	appendAutopilotChronicle(ws, kernel.NewTextRef("modern.chron.autopilot_decision", map[string]kernel.ParamValue{
		"Action":  kernel.RefParam(actionRef),
		"Driver1": kernel.RefParam(d1),
		"Driver2": kernel.RefParam(d2),
	}))
	if countThisTick != nil {
		*countThisTick++
	}
}

func applyScoredEnvelope(e *Engine, actorID kernel.EntityID, env kernel.CommandEnvelope, actionRef kernel.TextRef, scored modern.ScoredCandidate, chronCount *int) bool {
	if !e.Preview("en", env).Valid {
		return false
	}
	if _, err := e.Apply(env); err != nil {
		return false
	}
	e.recordAutopilotDecision(actorID, actionRef, scored, chronCount)
	return true
}
