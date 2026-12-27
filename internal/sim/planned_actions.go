package sim

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// MaxPlannedActions caps how many deferred actions may be queued simultaneously (QA-11).
const MaxPlannedActions = 16

// Canonical command_log entry types for persisted planned-action queue operations (QA-31).
const (
	LogCmdQueueAction        = "sim.queue_action"
	LogCmdCancelQueuedAction = "sim.cancel_queued_action"
)

// QueueActionLogPayload is the persisted command_log payload for sim.queue_action (QA-31).
type QueueActionLogPayload struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
	Lang    string          `json:"lang,omitempty"`
}

// CancelQueuedActionLogPayload is the persisted command_log payload for sim.cancel_queued_action (QA-31).
type CancelQueuedActionLogPayload struct {
	ID   string `json:"id"`
	Lang string `json:"lang,omitempty"`
}

// IsImmediateOnlyCommand reports whether cmdType is a meta/control/interrupt command that executes
// immediately rather than entering the paused PlannedActions queue (PT-29).
func IsImmediateOnlyCommand(cmdType string) bool {
	if strings.HasPrefix(cmdType, "sandbox_") {
		return true
	}
	switch cmdType {
	case CmdResolveInterrupt, CmdToggleAutopilot, CmdSetFocus, CmdSetCadence,
		CmdPassToHeir, CmdSwitchActor, CmdToggleStarChronicle, CmdAddJournalNote,
		CmdPinMemoryAnchor, CmdSetNicknameEpitaph:
		return true
	}
	return false
}

// PlannedActionLeadMonths returns the realistic multi-month execution lead-time for a queued command (PT-29):
// - Local housing move / lease handover: 1 month
// - Property purchase / mortgage closing: 2 months
// - Domestic city relocation: 1 month; International relocation: 2 months (same region) or 3 months (cross-region)
// - Standard gameplay action queued on Pause: 1 month (executes FIFO on next tick).
func (e *Engine) PlannedActionLeadMonths(env kernel.CommandEnvelope) int {
	if e == nil || e.State == nil {
		return 1
	}
	switch env.Type {
	case CmdChangeHousing:
		return 1
	case CmdTakeMortgage:
		return 2
	case CmdBuyItem:
		var p BuyItemPayload
		if len(env.Payload) > 0 && json.Unmarshal(env.Payload, &p) == nil &&
			strings.Contains(strings.ToLower(p.ItemDefID), "license") {
			return 2
		}
		return 1
	case CmdEnrollEducation:
		return 1
	case CmdRelocate:
		var p RelocatePayload
		if len(env.Payload) > 0 && json.Unmarshal(env.Payload, &p) == nil && p.TargetCityID != 0 {
			return e.relocationLeadMonths(p.TargetCityID, "")
		}
		return 2
	case CmdPromoteAndRelocate:
		var p PromoteAndRelocatePayload
		if len(env.Payload) > 0 && json.Unmarshal(env.Payload, &p) == nil {
			iso := ""
			if e.Bundle != nil && e.Bundle.WorldEarth != nil {
				for _, ci := range e.Bundle.WorldEarth.Cities {
					if ci.ID == p.GlobalCityID {
						iso = ci.CountryISO3
						break
					}
				}
			}
			return e.relocationLeadMonths(0, iso)
		}
		return 2
	default:
		return 1
	}
}

func (e *Engine) relocationLeadMonths(targetCityID kernel.EntityID, targetISO3 string) int {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return 2
	}
	ws := e.State
	_, pc, _, curCC, err := e.activeActorContext(ws)
	if err != nil {
		return 2
	}
	tgtISO := strings.ToUpper(strings.TrimSpace(targetISO3))
	tgtRegion := ""
	if targetCityID != 0 {
		if cEnt := ws.Entities.Get(targetCityID); cEnt != nil {
			if ci, ok, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); ok {
				if ci.CountryID == pc.ResidenceCountryID {
					return 1 // Domestic move: 1 month
				}
				if ctyEnt := ws.Entities.Get(ci.CountryID); ctyEnt != nil {
					if tcc, okC, _ := kernel.GetComponent[modern.CountryComponent](ctyEnt, e.Components, modern.CompCountry); okC {
						tgtISO = tcc.ISO3
						tgtRegion = tcc.Region
					}
				}
			}
		}
	}
	if tgtISO != "" && strings.EqualFold(tgtISO, curCC.ISO3) {
		return 1
	}
	if tgtRegion == "" && tgtISO != "" && e.Bundle != nil && e.Bundle.WorldEarth != nil {
		for _, wc := range e.Bundle.WorldEarth.Countries {
			if strings.EqualFold(wc.ISO3, tgtISO) {
				tgtRegion = wc.Region
				break
			}
		}
	}
	if tgtRegion != "" && curCC.Region != "" && !strings.EqualFold(tgtRegion, curCC.Region) {
		return 3 // Cross-continental relocation: 3 months
	}
	return 2 // Intra-regional international relocation: 2 months
}

func (e *Engine) plannedActionMetadata(lang string, env kernel.CommandEnvelope) (labelKey, title, subtitle, routeTab string) {
	cmdKey := strings.TrimPrefix(env.Type, "modern:cmd:")
	cmdKey = strings.TrimPrefix(cmdKey, "core:cmd:")
	cmdKey = strings.TrimPrefix(cmdKey, "modern:")
	cmdKey = strings.TrimPrefix(cmdKey, "core:")
	labelKey = "modern.cmd." + cmdKey
	routeTab = "life:profile"
	switch env.Type {
	case CmdChangeHousing:
		labelKey = "modern.proc.housing_move"
		routeTab = "life:housing"
		var p ChangeHousingPayload
		if len(env.Payload) > 0 && json.Unmarshal(env.Payload, &p) == nil && p.Mode != "" {
			subtitle = e.RenderTextRef(lang, kernel.NewTextRef("modern.housing.mode."+p.Mode, nil))
		}
	case CmdTakeMortgage:
		labelKey = "modern.proc.property_closing"
		routeTab = "life:housing"
	case CmdBuyItem:
		routeTab = "money:items"
		var p BuyItemPayload
		if len(env.Payload) > 0 && json.Unmarshal(env.Payload, &p) == nil && p.ItemDefID != "" {
			if e.Bundle != nil {
				if def, ok := e.Bundle.ItemDef(p.ItemDefID); ok && def.NameKey != "" {
					subtitle = e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil))
				}
			}
			if subtitle == "" {
				subtitle = e.lookupLocaleFirst(lang, "modern.item."+p.ItemDefID)
			}
			if subtitle == "" {
				subtitle = humanizeCommandTitle(p.ItemDefID)
			}
		}
	case CmdEnrollEducation:
		routeTab = "life:education"
		var p EnrollEducationPayload
		if len(env.Payload) > 0 && json.Unmarshal(env.Payload, &p) == nil {
			switch p.Kind {
			case "secondary_track":
				if p.Track != "" {
					subtitle = e.lookupLocaleFirst(lang, "modern.track."+p.Track, "modern.sec_track."+p.Track)
					if subtitle == "" {
						subtitle = humanizeCommandTitle(p.Track)
					}
				}
			case "night_school":
				subtitle = e.lookupLocaleFirst(lang, "modern.school.night_school")
			case "degree":
				if p.DegreeTier != "" {
					iso := strings.ToUpper(strings.TrimSpace(p.TargetCountryISO3))
					if iso == "" && e.State != nil {
						if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
							if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
								iso = e.countryISO3For(e.State, pc.ResidenceCountryID, pc.CitizenshipCountryID)
							}
						}
					}
					degFullKey, _ := modern.DegreeLocaleKeys(iso, p.DegreeTier, p.MajorID)
					subtitle = e.RenderTextRef(lang, kernel.NewTextRef(degFullKey, nil))
					if p.MajorID != "" && e.Bundle != nil {
						if fac, ok := e.Bundle.Faculties[p.MajorID]; ok {
							majorTxt := e.RenderTextRef(lang, kernel.NewTextRef(fac.ShortKey, nil))
							if majorTxt != "" && !strings.Contains(subtitle, majorTxt) {
								subtitle = subtitle + " — " + majorTxt
							}
						}
					}
				}
			}
		}
	case CmdRelocate:
		labelKey = "modern.proc.relocation_move"
		routeTab = "world:atlas"
		var p RelocatePayload
		if len(env.Payload) > 0 && json.Unmarshal(env.Payload, &p) == nil && p.TargetCityID != 0 {
			if cEnt := e.State.Entities.Get(p.TargetCityID); cEnt != nil {
				subtitle = e.RenderTextRef(lang, cEnt.NameRef)
			}
		}
	case CmdPromoteAndRelocate:
		labelKey = "modern.proc.relocation_move"
		routeTab = "world:atlas"
		var p PromoteAndRelocatePayload
		if len(env.Payload) > 0 && json.Unmarshal(env.Payload, &p) == nil && p.GlobalCityID != "" {
			if e.Bundle != nil && e.Bundle.WorldEarth != nil {
				for _, ci := range e.Bundle.WorldEarth.Cities {
					if ci.ID == p.GlobalCityID {
						if strings.EqualFold(lang, "ru") && ci.NameRU != "" {
							subtitle = ci.NameRU
						} else {
							subtitle = ci.NameEN
						}
						break
					}
				}
			}
		}
	default:
		switch categorizeWireCommand(env.Type) {
		case "finance", "business":
			routeTab = "money:balance"
		case "housing_mobility":
			routeTab = "world:atlas"
		case "career_education":
			routeTab = "life:career"
		case "social_family":
			routeTab = "people:social"
		case "civic_crime":
			routeTab = "world:politics"
		}
	}
	title = e.lookupLocaleFirst(lang, labelKey, "modern.cmd."+cmdKey, "ui.cmd."+cmdKey)
	if title == "" {
		title = humanizeCommandTitle(cmdKey)
	}
	return labelKey, title, subtitle, routeTab
}

// QueuePlannedAction validates env via read-only Preview and schedules it in WorldState.PlannedActions
// for deterministic FIFO execution at ExecuteAtTick (PT-29, QA-11).
func (e *Engine) QueuePlannedAction(lang string, env kernel.CommandEnvelope) (wire.PlannedActionDTO, error) {
	if e == nil || e.State == nil {
		return wire.PlannedActionDTO{}, fmt.Errorf("sim: engine not initialized")
	}
	if strings.TrimSpace(env.Type) == "" {
		return wire.PlannedActionDTO{}, &ActionBlockedError{
			Code:   "modern.err.server.command_type_required",
			Status: wire.ActionStatusBlocked,
		}
	}
	if IsImmediateOnlyCommand(env.Type) {
		return wire.PlannedActionDTO{}, &ActionBlockedError{
			Code:   "modern.err.cmd.planned_action_immediate_only",
			Status: wire.ActionStatusBlocked,
		}
	}
	prev := e.Preview(lang, env)
	if !prev.Valid {
		h := e.handlers[env.Type]
		if h != nil {
			if _, err := h.Plan(e.State, env.Payload); err != nil {
				return wire.PlannedActionDTO{}, err
			}
		}
		return wire.PlannedActionDTO{}, fmt.Errorf("%w: %s", ErrInvalidCommand, prev.ErrorText)
	}

	ws := e.State
	normPayload := bytes.TrimSpace(env.Payload)
	leadMo := e.PlannedActionLeadMonths(env)
	if leadMo < 1 {
		leadMo = 1
	}
	execAt := ws.Clock.Tick + kernel.Tick(leadMo)

	for _, existing := range ws.PlannedActions {
		if existing.CommandType == env.Type &&
			(bytes.Equal(bytes.TrimSpace(existing.Payload), normPayload) ||
				existing.QueuedAtTick == ws.Clock.Tick ||
				existing.ExecuteAtTick == execAt) {
			return wire.PlannedActionDTO{}, &ActionBlockedError{
				Code:   "modern.err.cmd.planned_action_duplicate",
				Status: wire.ActionStatusBlocked,
			}
		}
	}
	if len(ws.PlannedActions) >= MaxPlannedActions {
		return wire.PlannedActionDTO{}, &ActionBlockedError{
			Code:   "modern.err.cmd.planned_queue_full",
			Status: wire.ActionStatusBlocked,
		}
	}

	labelKey, title, subtitle, routeTab := e.plannedActionMetadata(lang, env)
	id := fmt.Sprintf("plan_%d_%d", ws.Clock.Tick, ws.NextEventSeq())
	pa := kernel.PlannedAction{
		ID:            id,
		CommandType:   env.Type,
		Payload:       append(json.RawMessage(nil), normPayload...),
		QueuedAtTick:  ws.Clock.Tick,
		ExecuteAtTick: execAt,
		LeadMonths:    leadMo,
		LabelKey:      labelKey,
		Title:         title,
		Subtitle:      subtitle,
		RouteTab:      routeTab,
	}
	ws.PlannedActions = append(ws.PlannedActions, pa)
	e.mutSeq++
	return e.plannedActionToDTO(lang, pa), nil
}

// CancelPlannedAction removes a pending queued action before its ExecuteAtTick arrives (PT-29).
func (e *Engine) CancelPlannedAction(lang, id string) (bool, error) {
	if e == nil || e.State == nil {
		return false, fmt.Errorf("sim: engine not initialized")
	}
	target := strings.TrimSpace(id)
	if target == "" {
		return false, &ActionBlockedError{
			Code:   "modern.err.server.planned_action_id_required",
			Status: wire.ActionStatusBlocked,
		}
	}
	ws := e.State
	for i, pa := range ws.PlannedActions {
		if pa.ID == target {
			ws.PlannedActions = append(ws.PlannedActions[:i], ws.PlannedActions[i+1:]...)
			e.mutSeq++
			return true, nil
		}
	}
	return false, &ActionBlockedError{
		Code:   "modern.err.cmd.planned_action_not_found",
		Status: wire.ActionStatusBlocked,
	}
}

// ApplyLoggedCommand replays one persisted command_log entry onto Engine, supporting both
// standard gameplay commands and persisted planned-action queue operations (QA-31).
func (e *Engine) ApplyLoggedCommand(env kernel.CommandEnvelope) error {
	switch env.Type {
	case "", "advance":
		return nil
	case LogCmdQueueAction:
		var p QueueActionLogPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			return fmt.Errorf("%w: decode queued action: %v", ErrInvalidCommand, err)
		}
		lang := strings.TrimSpace(p.Lang)
		if lang == "" {
			lang = "en"
		}
		_, err := e.QueuePlannedAction(lang, kernel.CommandEnvelope{
			TimelineID: env.TimelineID,
			SeqNo:      env.SeqNo,
			Tick:       env.Tick,
			Type:       strings.TrimSpace(p.Type),
			Payload:    p.Payload,
		})
		return err
	case LogCmdCancelQueuedAction:
		var p CancelQueuedActionLogPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			return fmt.Errorf("%w: decode cancel queued action: %v", ErrInvalidCommand, err)
		}
		lang := strings.TrimSpace(p.Lang)
		if lang == "" {
			lang = "en"
		}
		_, err := e.CancelPlannedAction(lang, p.ID)
		return err
	default:
		_, err := e.Apply(env)
		return err
	}
}

// QueryPlannedActions returns all pending queued actions formatted for Desktop/WebUI/TUI (PT-29).
func (e *Engine) QueryPlannedActions(lang string) []wire.PlannedActionDTO {
	if e == nil || e.State == nil || len(e.State.PlannedActions) == 0 {
		return nil
	}
	out := make([]wire.PlannedActionDTO, 0, len(e.State.PlannedActions))
	for _, pa := range e.State.PlannedActions {
		out = append(out, e.plannedActionToDTO(lang, pa))
	}
	return out
}

func (e *Engine) plannedActionToDTO(lang string, pa kernel.PlannedAction) wire.PlannedActionDTO {
	now := e.State.Clock.Tick
	rem := int(pa.ExecuteAtTick - now)
	if rem < 1 {
		rem = 1
	}
	total := pa.LeadMonths
	if total < 1 {
		total = 1
	}
	elapsed := total - rem
	if elapsed < 0 {
		elapsed = 0
	}
	_, title, subtitle, routeTab := e.plannedActionMetadata(lang, kernel.CommandEnvelope{Type: pa.CommandType, Payload: pa.Payload})
	if pa.Subtitle != "" && subtitle == "" {
		subtitle = pa.Subtitle
	}
	if pa.RouteTab != "" {
		routeTab = pa.RouteTab
	}
	return wire.PlannedActionDTO{
		ID:              pa.ID,
		CommandType:     pa.CommandType,
		Title:           title,
		Subtitle:        subtitle,
		QueuedAtTick:    pa.QueuedAtTick,
		ExecuteAtTick:   pa.ExecuteAtTick,
		LeadMonths:      total,
		MonthsElapsed:   elapsed,
		MonthsRemaining: rem,
		ETADate:         e.State.Clock.FormatLang(pa.ExecuteAtTick, lang),
		RouteTab:        routeTab,
		Cancellable:     true,
	}
}

// drainDuePlannedActions executes all PlannedActions whose ExecuteAtTick <= targetTick in strict FIFO order.
func (e *Engine) drainDuePlannedActions(ctx *kernel.TickContext, targetTick kernel.Tick) int {
	if e == nil || e.State == nil || len(e.State.PlannedActions) == 0 {
		return 0
	}
	ws := e.State
	due := make([]kernel.PlannedAction, 0, len(ws.PlannedActions))
	remaining := make([]kernel.PlannedAction, 0, len(ws.PlannedActions))
	for _, pa := range ws.PlannedActions {
		if pa.ExecuteAtTick <= targetTick {
			due = append(due, pa)
		} else {
			remaining = append(remaining, pa)
		}
	}
	if len(due) == 0 {
		return 0
	}
	ws.PlannedActions = remaining
	executed := 0
	for i, pa := range due {
		if len(ws.PendingInterrupts) > 0 {
			// V32-SIM-19: Preserve strict FIFO order for remaining due actions when an interrupt pauses draining.
			ws.PlannedActions = append(slices.Clone(due[i:]), ws.PlannedActions...)
			break
		}
		if _, err := e.Apply(kernel.CommandEnvelope{Type: pa.CommandType, Payload: pa.Payload}); err != nil {
			titleRef := kernel.NewTextRef(pa.LabelKey, nil)
			if pa.LabelKey == "" {
				titleRef = kernel.NewTextRef("modern.cmd."+pa.CommandType, nil)
			}
			reasonEN := e.FormatCommandError("en", err)
			reasonRU := e.FormatCommandError("ru", err)
			reasonRef := kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(reasonEN),
				"ru": kernel.StrParam(reasonRU),
			})
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.planned_action_skipped_reason", map[string]kernel.ParamValue{
				"Action": kernel.RefParam(titleRef),
				"Reason": kernel.RefParam(reasonRef),
			}), nil)
			continue
		}
		executed++
	}
	return executed
}
