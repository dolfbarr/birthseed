package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// v0.12.0 Online Dating & Structured Courtship Lifecycle commands.
const (
	CmdManageDatingProfile = "manage_dating_profile"
	CmdDatingMessage       = "dating_message"
	CmdRomanceAction       = "romance_action"
)

func registerRomanceCommands(e *Engine) {
	e.RegisterCommand(CmdManageDatingProfile, &manageDatingProfileHandler{eng: e})
	e.RegisterCommand(CmdDatingMessage, &datingMessageHandler{eng: e})
	e.RegisterCommand(CmdRomanceAction, &romanceActionHandler{eng: e})
}

func datingBoostMonthlyFee(state *kernel.WorldState, city modern.CityComponent, cc modern.CountryComponent) kernel.Amount {
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	fee, _ := kernel.MulDiv(scaledWage, 25, 1000) // 0.025x monthly wage
	if fee < 500 {
		fee = 500
	}
	return fee
}

func deactivateDatingBoostContracts(ws *kernel.WorldState, actorID kernel.EntityID) {
	changed := false
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == actorID && c.Kind == "dating_subscription" {
			c.Active = false
			changed = true
		}
	}
	if changed {
		ws.Contracts.RebuildIndexes()
	}
}

func syncAutoPausedDatingProfile(ws *kernel.WorldState, comps *kernel.ComponentRegistry, actor *kernel.Entity) bool {
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, comps, modern.CompSocial)
	if !soc.DatingProfile.Active && !soc.DatingProfile.BoostActive {
		return false
	}
	soc.DatingProfile.Active = false
	soc.DatingProfile.PausedForExclusive = true
	soc.DatingProfile.BoostActive = false
	deactivateDatingBoostContracts(ws, actor.ID)
	_ = kernel.SetComponent(actor, comps, modern.CompSocial, soc)
	return true
}

func findAnySocialEdge(ws *kernel.WorldState, actorID, targetID kernel.EntityID, kinds []string) *kernel.Relation {
	for _, k := range kinds {
		if ids := ws.Graph.FindBetween(actorID, targetID, k); len(ids) > 0 {
			if rel := ws.Graph.Get(ids[0]); rel != nil {
				return rel
			}
		}
	}
	return nil
}

func actorPairCompatScore(ws *kernel.WorldState, comps *kernel.ComponentRegistry, actorID, targetID kernel.EntityID, actorIntent string, rel *kernel.Relation) modern.CompatibilityResult {
	aEnt := ws.Entities.Get(actorID)
	tEnt := ws.Entities.Get(targetID)
	if aEnt == nil || tEnt == nil {
		return modern.CompatibilityResult{Score: 50, Tier: "moderate"}
	}
	aPC, _, _ := kernel.GetComponent[modern.PersonComponent](aEnt, comps, modern.CompPerson)
	tPC, _, _ := kernel.GetComponent[modern.PersonComponent](tEnt, comps, modern.CompPerson)
	aCar, _, _ := kernel.GetComponent[modern.CareerComponent](aEnt, comps, modern.CompCareer)
	tCar, _, _ := kernel.GetComponent[modern.CareerComponent](tEnt, comps, modern.CompCareer)
	aHob, _, _ := kernel.GetComponent[modern.HobbiesComponent](aEnt, comps, modern.CompHobbies)
	tHob, _, _ := kernel.GetComponent[modern.HobbiesComponent](tEnt, comps, modern.CompHobbies)
	return modern.ComputeCompatibility(modern.CompatibilityInput{
		Seed:          ws.Seed,
		ActorID:       actorID,
		TargetID:      targetID,
		Actor:         aPC,
		Target:        tPC,
		ActorCareer:   aCar,
		TargetCareer:  tCar,
		ActorHobbies:  aHob,
		TargetHobbies: tHob,
		ActorIntent:   actorIntent,
		TargetIntent:  modern.RelationIntent(rel),
		CurrentTick:   ws.Clock.Tick,
	})
}

func oddsFromResult(eng *Engine, lang string, res modern.LogOddsResult) *wire.OddsBreakdownDTO {
	factors := make([]wire.OddsFactorDTO, 0, len(res.Factors))
	for _, f := range res.Factors {
		factors = append(factors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: f.LabelKey, Text: eng.RenderTextRef(lang, kernel.NewTextRef(f.LabelKey, nil))},
			Delta:  f.Delta,
		})
	}
	return &wire.OddsBreakdownDTO{
		BaseRate:  res.BaseRate,
		FinalOdds: res.FinalOdds,
		Factors:   factors,
	}
}

// --- 1. CmdManageDatingProfile ---

type ManageDatingProfilePayload struct {
	Action            string `json:"action"` // "toggle" | "configure" | "toggle_boost"
	PlatformStyle     string `json:"platform_style,omitempty"`
	Intent            string `json:"intent,omitempty"`
	MinAge            int    `json:"min_age,omitempty"`
	MaxAge            int    `json:"max_age,omitempty"`
	SearchRadius      string `json:"search_radius,omitempty"`
	BioPresentation   string `json:"bio_presentation,omitempty"`
	FilterSharedHobby *bool  `json:"filter_shared_hobby,omitempty"`
	FilterEducation   *bool  `json:"filter_education,omitempty"`
	FilterFamilyPlans *bool  `json:"filter_family_plans,omitempty"`
}

type manageDatingProfilePlan struct {
	ActorID       kernel.EntityID
	Action        string
	NextConfig    modern.DatingProfileConfig
	HHPoolID      kernel.EntityID
	Currency      kernel.ResourceID
	BoostFee      kernel.Amount
	MatchmakerFee kernel.Amount
	TurnOnProf    bool
	TurnOffProf   bool
	TurnOnBoost   bool
	TurnOffBoost  bool
}

type manageDatingProfileHandler struct{ eng *Engine }

func (h *manageDatingProfileHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ManageDatingProfilePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "online dating requires age 18+"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	modern.EnsurePersonIdentity(state.Seed, actor.ID, &pc)
	if pc.RomanticOrientation == modern.OrientAro {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Romance pref", PrereqTextRU: "Ориентация", Detail: "aromantic_dating_blocked"}
	}

	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)
	nextCfg := soc.DatingProfile
	modern.NormalizeDatingProfile(&nextCfg, pc.AgeYears)

	isExcl, _ := modern.HasActiveExclusiveOrMarried(state, actor.ID)
	act := strings.TrimSpace(p.Action)
	if act == "" {
		act = "toggle"
	}

	var turnOnProf, turnOffProf, turnOnBoost, turnOffBoost bool
	fee := datingBoostMonthlyFee(state, city, cc)
	var matchmakerFee kernel.Amount
	wasMatchmaker := soc.DatingProfile.PlatformStyle == modern.DatingPlatformMatchmaker && soc.DatingProfile.Active

	switch act {
	case "toggle":
		if !nextCfg.Active {
			if isExcl {
				return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Single", PrereqTextRU: "Свободен", Detail: "already_in_exclusive_relationship"}
			}
			nextCfg.Active = true
			nextCfg.PausedForExclusive = false
			turnOnProf = true
		} else {
			nextCfg.Active = false
			if nextCfg.BoostActive {
				nextCfg.BoostActive = false
				turnOffBoost = true
			}
			turnOffProf = true
		}
	case "configure":
		if isExcl {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Single", PrereqTextRU: "Свободен", Detail: "already_in_exclusive_relationship"}
		}
		if p.MinAge < 0 || p.MaxAge < 0 {
			return ActionPlan{}, fmt.Errorf("%w: dating age bounds cannot be negative", ErrInvalidCommand)
		}
		if p.MinAge > 0 && (p.MinAge < 18 || p.MinAge > 120) {
			return ActionPlan{}, fmt.Errorf("%w: min_age must be in [18, 120]", ErrInvalidCommand)
		}
		if p.MaxAge > 0 && (p.MaxAge < 18 || p.MaxAge > 120) {
			return ActionPlan{}, fmt.Errorf("%w: max_age must be in [18, 120]", ErrInvalidCommand)
		}
		if p.MinAge > 0 && p.MaxAge > 0 && p.MinAge > p.MaxAge {
			return ActionPlan{}, fmt.Errorf("%w: min_age cannot exceed max_age", ErrInvalidCommand)
		}
		if p.PlatformStyle != "" {
			nextCfg.PlatformStyle = p.PlatformStyle
		}
		if p.Intent != "" {
			nextCfg.Intent = p.Intent
		}
		if p.SearchRadius != "" {
			nextCfg.SearchRadius = p.SearchRadius
		}
		if p.BioPresentation != "" {
			nextCfg.BioPresentation = p.BioPresentation
		}
		if p.MinAge > 0 {
			nextCfg.MinAge = p.MinAge
		}
		if p.MaxAge > 0 {
			nextCfg.MaxAge = p.MaxAge
		}
		if p.FilterSharedHobby != nil {
			nextCfg.FilterSharedHobby = *p.FilterSharedHobby
		}
		if p.FilterEducation != nil {
			nextCfg.FilterEducation = *p.FilterEducation
		}
		if p.FilterFamilyPlans != nil {
			nextCfg.FilterFamilyPlans = *p.FilterFamilyPlans
		}
		modern.NormalizeDatingProfile(&nextCfg, pc.AgeYears)
		if nextCfg.PlatformStyle == modern.DatingPlatformMatchmaker && !wasMatchmaker {
			matchmakerFee, _ = h.eng.actorHealthServiceCost(state, actor, &city, &cc, modern.MatchmakingAgencyFeeUSD, false)
			if matchmakerFee > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, matchmakerFee) {
				return ActionPlan{}, &ActionBlockedError{
					Status:        wire.ActionStatusNeedCash,
					RequiredMinor: matchmakerFee,
					RequiredCcy:   cc.Currency,
					Detail:        fmt.Sprintf("insufficient funds for matchmaking agency retainer (%s required)", h.eng.FormatDisplayMoney(matchmakerFee, cc.Currency)),
				}
			}
		}
		if !nextCfg.Active {
			nextCfg.Active = true
			nextCfg.PausedForExclusive = false
			turnOnProf = true
		}
	case "toggle_boost":
		if !nextCfg.BoostActive {
			if isExcl || !nextCfg.Active {
				return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Active profile", PrereqTextRU: "Анкета", Detail: "dating_boost_requires_profile"}
			}
			if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, fee) {
				return ActionPlan{}, &ActionBlockedError{
					Status:        wire.ActionStatusNeedCash,
					RequiredMinor: fee,
					RequiredCcy:   cc.Currency,
					Detail:        fmt.Sprintf("insufficient funds for dating_boost (%s required)", h.eng.FormatDisplayMoney(fee, cc.Currency)),
				}
			}
			nextCfg.BoostActive = true
			turnOnBoost = true
		} else {
			nextCfg.BoostActive = false
			turnOffBoost = true
		}
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown manage_dating_profile action %q", ErrInvalidCommand, act)
	}

	var deltas []PlanDelta
	if turnOnProf || turnOffProf || act == "configure" {
		bStr, aStr := "Off", "On"
		bKey, aKey := "ui.toggle.off", "ui.toggle.on"
		if soc.DatingProfile.Active {
			bStr = "On"
			bKey = "ui.toggle.on"
		}
		if !nextCfg.Active {
			aStr = "Off"
			aKey = "ui.toggle.off"
		}
		deltas = append(deltas, PlanDelta{
			Label:     kernel.NewTextRef("modern.delta.dating_profile", nil),
			Before:    bStr,
			BeforeRef: textRefPtr(bKey, nil),
			After:     aStr,
			AfterRef:  textRefPtr(aKey, nil),
			Delta:     h.eng.RenderTextRef("en", kernel.NewTextRef("modern.dating.intent."+nextCfg.Intent, nil)),
			DeltaRef:  textRefPtr("modern.dating.intent."+nextCfg.Intent, nil),
		})
	}
	if turnOnBoost || turnOffBoost {
		bStr, aStr, dStr := "Off", "On", fmt.Sprintf("-%s/mo", h.eng.FormatDisplayMoney(fee, cc.Currency))
		bKey, aKey := "ui.toggle.off", "ui.toggle.on"
		dRef := textRefPtr("modern.preview.minus_money_mo", map[string]kernel.ParamValue{
			"Amount": kernel.StrParam(h.eng.FormatDisplayMoney(fee, cc.Currency)),
		})
		if turnOffBoost {
			zeroTxt := h.eng.FormatDisplayMoney(0, cc.Currency)
			bStr, aStr, dStr = "On", "Off", zeroTxt+"/mo"
			bKey, aKey = "ui.toggle.on", "ui.toggle.off"
			dRef = textRefPtr("modern.preview.money_mo", map[string]kernel.ParamValue{
				"Amount": kernel.StrParam(zeroTxt),
			})
		}
		deltas = append(deltas, PlanDelta{
			Label:     kernel.NewTextRef("modern.delta.dating_boost", nil),
			Before:    bStr,
			BeforeRef: textRefPtr(bKey, nil),
			After:     aStr,
			AfterRef:  textRefPtr(aKey, nil),
			Delta:     dStr,
			DeltaRef:  dRef,
		})
	}

	if matchmakerFee > 0 {
		balB := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.matchmaking_agency", nil),
			Before: h.eng.FormatDisplayMoney(balB, cc.Currency),
			After:  h.eng.FormatDisplayMoney(balB-matchmakerFee, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(matchmakerFee, cc.Currency),
		})
	}
	return ActionPlan{
		CommandType:      CmdManageDatingProfile,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: manageDatingProfilePlan{
			ActorID:       actor.ID,
			Action:        act,
			NextConfig:    nextCfg,
			HHPoolID:      cc.HouseholdPoolID,
			Currency:      cc.Currency,
			BoostFee:      fee,
			MatchmakerFee: matchmakerFee,
			TurnOnProf:    turnOnProf,
			TurnOffProf:   turnOffProf,
			TurnOnBoost:   turnOnBoost,
			TurnOffBoost:  turnOffBoost,
		},
	}, nil
}

func (h *manageDatingProfileHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(manageDatingProfilePlan)
	if !ok {
		return fmt.Errorf("%w: invalid dating profile plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	soc.DatingProfile = p.NextConfig
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
		return err
	}
	if p.MatchmakerFee > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, p.HHPoolID, p.Currency, p.Currency, p.MatchmakerFee, 1_000_000_000, "social:matchmaking_agency"); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.matchmaking_agency_joined", map[string]kernel.ParamValue{
			"Fee": kernel.MoneyValParam(p.MatchmakerFee, p.Currency),
		}), nil)
	}

	if p.TurnOnBoost && p.HHPoolID != 0 {
		deactivateDatingBoostContracts(ws, actor.ID)
		ws.Contracts.Add(kernel.Contract{
			Kind:      "dating_subscription",
			Direction: kernel.DirectionOutflow,
			Priority:  kernel.PriorityDiscretionary,
			Payer:     actor.ID,
			Payee:     p.HHPoolID,
			Resource:  p.Currency,
			Amount:    p.BoostFee,
			OnDefault: kernel.DefaultCancel,
			Source:    kernel.NewTextRef("modern.delta.dating_boost", nil),
			CreatedAt: ws.Clock.Tick,
			Active:    true,
		})
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dating_boost_on", map[string]kernel.ParamValue{
			"Fee": kernel.MoneyValParam(p.BoostFee, p.Currency),
		}), nil)
	} else if p.TurnOffBoost {
		deactivateDatingBoostContracts(ws, actor.ID)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dating_boost_off", nil), nil)
	}

	if p.TurnOnProf {
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dating_profile_on", map[string]kernel.ParamValue{
			"Platform": kernel.RefParam(kernel.NewTextRef("modern.dating.platform."+p.NextConfig.PlatformStyle, nil)),
			"Intent":   kernel.RefParam(kernel.NewTextRef("modern.dating.intent."+p.NextConfig.Intent, nil)),
		}), nil)
	} else if p.TurnOffProf {
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dating_profile_off", nil), nil)
	}
	return nil
}

// --- 2. CmdDatingMessage ---

type DatingMessagePayload struct {
	TargetID kernel.EntityID `json:"target_id"`
	Kind     string          `json:"kind"` // "casual_chat" | "values_check" | "verify_video" | "unmatch"
}

type datingMessagePlan struct {
	ActorID  kernel.EntityID
	TargetID kernel.EntityID
	RelID    kernel.RelationID
	Kind     string
	TrustD   float64
	RomD     float64
	Compat   float64
}

type datingMessageHandler struct{ eng *Engine }

func (h *datingMessageHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p DatingMessagePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "dating messaging requires age 18+"}
	}
	target := state.Entities.Get(p.TargetID)
	if target == nil || !target.Alive || target.Kind != kernel.KindPerson || target.ID == actor.ID {
		return ActionPlan{}, fmt.Errorf("%w: invalid dating match target %d", ErrInvalidCommand, p.TargetID)
	}
	ids := state.Graph.FindBetween(actor.ID, target.ID, kernel.RelAppMatch)
	if len(ids) == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "App match", PrereqTextRU: "Матч", Detail: "target is not an active online dating match"}
	}
	rel := state.Graph.Get(ids[0])
	if rel == nil {
		return ActionPlan{}, fmt.Errorf("%w: missing dating match relation", ErrInvalidCommand)
	}

	var trustD, romD float64
	switch p.Kind {
	case "casual_chat", "values_check", "verify_video":
		cdKey := fmt.Sprintf("dating_msg:%d", p.TargetID)
		if pc.CommandCooldowns != nil {
			if until := pc.CommandCooldowns[cdKey]; state.Clock.Tick < until {
				left := int(until - state.Clock.Tick)
				return ActionPlan{}, &ActionBlockedError{
					Status:         wire.ActionStatusCooldown,
					CooldownMonths: left,
					Detail:         fmt.Sprintf("dating message cooldown active (%dm remaining)", left),
				}
			}
		}
		if p.Kind == "verify_video" && modern.HasRelationTag(rel, "verified_video") {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "already verified on video call"}
		}
		switch p.Kind {
		case "casual_chat":
			trustD, romD = 6, 5
		case "values_check":
			trustD, romD = 10, 6
			if rel.Meta[modern.MetaCompatibility] < 50 {
				trustD, romD = 4, -4
			}
		case "verify_video":
			trustD, romD = 6, 4
		}
	case "unmatch":
		// Instant cleanup, zero cooldown.
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown dating_message kind %q", ErrInvalidCommand, p.Kind)
	}

	deltas := []PlanDelta{{
		Label:    kernel.NewTextRef("modern.delta.trust", nil),
		Before:   fmt.Sprintf("%.0f%%", rel.Strength),
		After:    fmt.Sprintf("%.0f%%", clampFloat(rel.Strength+trustD, 0, 100)),
		Delta:    h.eng.RenderTextRef("en", kernel.NewTextRef("modern.dating_msg."+p.Kind, nil)),
		DeltaRef: textRefPtr("modern.dating_msg."+p.Kind, nil),
	}}
	return ActionPlan{
		CommandType:      CmdDatingMessage,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: datingMessagePlan{
			ActorID:  actor.ID,
			TargetID: target.ID,
			RelID:    rel.ID,
			Kind:     p.Kind,
			TrustD:   trustD,
			RomD:     romD,
			Compat:   rel.Meta[modern.MetaCompatibility],
		},
	}, nil
}

func (h *datingMessageHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(datingMessagePlan)
	if !ok {
		return fmt.Errorf("%w: invalid dating_message plan", ErrInvalidCommand)
	}
	ws := ctx.State
	rel := ws.Graph.Get(p.RelID)
	if rel == nil {
		return fmt.Errorf("%w: dating match no longer active", ErrInvalidCommand)
	}
	if p.Kind == "unmatch" {
		ws.Graph.Remove(p.RelID)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dating_msg", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(p.TargetID),
			"Kind":   kernel.RefParam(kernel.NewTextRef("modern.dating_msg."+p.Kind, nil)),
		}), nil)
		return nil
	}

	if actor := ws.Entities.Get(p.ActorID); actor != nil {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC {
			if pc.CommandCooldowns == nil {
				pc.CommandCooldowns = make(map[string]kernel.Tick)
			}
			pc.CommandCooldowns[fmt.Sprintf("dating_msg:%d", p.TargetID)] = ws.Clock.Tick + 1
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
	}

	rel.Strength = clampFloat(rel.Strength+p.TrustD, 0, 100)
	rel.Meta[modern.MetaRomance] = clampFloat(rel.Meta[modern.MetaRomance]+p.RomD, 0, 100)
	rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
	rel.ExpiresAt = ws.Clock.Tick + 3

	switch p.Kind {
	case "casual_chat":
		rel.Meta[modern.MetaRevealedTraits] = math.Min(2, rel.Meta[modern.MetaRevealedTraits]+1)
		unc := rel.Meta[modern.MetaCompatUncertainty]
		if unc <= 0 {
			unc = 12
		}
		rel.Meta[modern.MetaCompatUncertainty] = math.Max(5, unc-4)
	case "values_check":
		modern.SetRelationTag(rel, "values_checked")
		rel.Meta[modern.MetaRevealedTraits] = 2
		rel.Meta[modern.MetaCompatUncertainty] = 3
	case "verify_video":
		modern.SetRelationTag(rel, "verified_video")
		rel.Meta[modern.MetaCompatUncertainty] = math.Max(2, rel.Meta[modern.MetaCompatUncertainty]-4)
	}

	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dating_msg", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(p.TargetID),
		"Kind":   kernel.RefParam(kernel.NewTextRef("modern.dating_msg."+p.Kind, nil)),
	}), nil)
	return nil
}

// --- 3. CmdRomanceAction ---

type RomanceActionPayload struct {
	TargetID kernel.EntityID `json:"target_id"`
	Kind     string          `json:"kind"` // "ask_out" | "date_night" | "shared_trip" | "become_exclusive" | "cohabit" | "propose" | "break_up" | "rekindle" | "counseling" | "reconcile" | "toggle_ldr_travel" | "move_in"
}

type romanceActionPlan struct {
	ActorID        kernel.EntityID
	TargetID       kernel.EntityID
	RelID          kernel.RelationID
	RelKind        string
	Stage          string
	Kind           string
	Currency       kernel.ResourceID
	Cost           kernel.Amount
	DepthUSD       kernel.Amount
	HHPoolID       kernel.EntityID
	Odds           float64
	Compat         float64
	StressRelief   float64
	BioExaggerated bool
	IsAppOrigin    bool
	WasBoss        bool
}

type romanceActionHandler struct{ eng *Engine }

func romanceActionCostLocal(state *kernel.WorldState, city modern.CityComponent, cc modern.CountryComponent, kind string) kernel.Amount {
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	var bps int64
	var minAmt kernel.Amount
	switch kind {
	case "date_night":
		bps, minAmt = 600, 500
	case "shared_trip":
		bps, minAmt = 3500, 2500
	case "cohabit":
		bps, minAmt = 1500, 1500
	default:
		return 0
	}
	amt, _ := kernel.MulDiv(scaledWage, bps, 10_000)
	if amt < minAmt {
		amt = minAmt
	}
	return amt
}

func (h *romanceActionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RomanceActionPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "romance actions require age 18+"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	target := state.Entities.Get(p.TargetID)
	if target == nil || target.Kind != kernel.KindPerson || target.ID == actor.ID {
		return ActionPlan{}, fmt.Errorf("%w: invalid romance target %d", ErrInvalidCommand, p.TargetID)
	}
	if !target.Alive {
		return ActionPlan{}, fmt.Errorf("%w: cannot interact with a deceased person", ErrInvalidCommand)
	}
	tpc, hasTPC, _ := kernel.GetComponent[modern.PersonComponent](target, h.eng.Components, modern.CompPerson)
	if !hasTPC || tpc.AgeYears < 18 {
		return ActionPlan{}, fmt.Errorf("%w: target must be at least age 18", ErrInvalidCommand)
	}
	if modern.HasForbiddenRomanticEdgeInCountry(state.Graph, actor.ID, target.ID, cc.ISO3) {
		return ActionPlan{}, fmt.Errorf("%w: cannot pursue romance with a close blood relative", ErrInvalidCommand)
	}

	modern.EnsurePersonIdentity(state.Seed, actor.ID, &pc)
	modern.EnsurePersonIdentity(state.Seed, target.ID, &tpc)
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)

	rel := findAnySocialEdge(state, actor.ID, target.ID, []string{
		kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelFling, kernel.RelAppMatch, kernel.RelAcquaintance,
		kernel.RelFriend, kernel.RelColleague, kernel.RelBoss, kernel.RelMentor, kernel.RelExPartner,
	})
	if rel == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Contact", PrereqTextRU: "Контакт", Detail: "no existing relationship with target"}
	}

	stage := modern.RelationStage(rel)
	origin := modern.RelationOrigin(rel)
	isApp := origin == modern.OriginApp || rel.Kind == kernel.RelAppMatch
	bioExag := isApp && soc.DatingProfile.BioPresentation == modern.DatingBioExaggerated
	compRes := actorPairCompatScore(state, h.eng.Components, actor.ID, target.ID, soc.DatingProfile.Intent, rel)
	compat := compRes.Score
	if rel.Meta[modern.MetaCompatibility] > 0 && isApp {
		compat = rel.Meta[modern.MetaCompatibility]
	}
	trust := rel.Strength
	rom := rel.Meta[modern.MetaRomance]
	monthsStage := int(state.Clock.Tick) - int(rel.Meta[modern.MetaStageSince])
	if monthsStage < 0 {
		monthsStage = 0
	}
	monthsRom := int(state.Clock.Tick) - int(rel.Meta[modern.MetaRomanceSince])
	if rel.Meta[modern.MetaRomanceSince] == 0 {
		monthsRom = monthsStage
	}

	checkCD := func(key string) error {
		if pc.CommandCooldowns != nil {
			if until := pc.CommandCooldowns[key]; state.Clock.Tick < until {
				left := int(until - state.Clock.Tick)
				return &ActionBlockedError{
					Status:         wire.ActionStatusCooldown,
					CooldownMonths: left,
					Detail:         fmt.Sprintf("%s cooldown active (%dm remaining)", p.Kind, left),
				}
			}
		}
		return nil
	}

	cost := romanceActionCostLocal(state, city, cc, p.Kind)
	chBias := modern.CharismaOddsBias(pc.Innate, pc.CongenitalTraits)
	oddsDTO := &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true}
	finalOdds := 1.0
	var stressRelief float64
	var nextStageLabel string

	switch p.Kind {
	case "ask_out":
		if !modern.AreRomanticallyCompatible(pc, tpc) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "target orientation or gender does not match"}
		}
		if rel.Kind == kernel.RelPartner || rel.Kind == kernel.RelSpouse || rel.Kind == kernel.RelCivilPartner || rel.Kind == kernel.RelExPartner {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "already romantically linked or former partner"}
		}
		if errCD := checkCD(fmt.Sprintf("romance_ask:%d", p.TargetID)); errCD != nil {
			return ActionPlan{}, errCD
		}
		res := modern.ComputeAskOutOdds(compat, trust, chBias, compRes.IntentDelta, soc.DatingProfile.BioPresentation, isApp)
		finalOdds = res.FinalOdds
		oddsDTO = oddsFromResult(h.eng, "en", res)
		nextStageLabel = modern.StageDating

	case "date_night":
		isActiveSpouse := (rel.Kind == kernel.RelSpouse || rel.Kind == kernel.RelCivilPartner) && stage != modern.StageSeparated && stage != modern.StageDivorced
		if rel.Kind != kernel.RelPartner && !isActiveSpouse {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Dating", PrereqTextRU: "Свидания", Detail: "date_night requires an active dating or romantic partner"}
		}
		if errCD := checkCD(fmt.Sprintf("romance_date:%d", p.TargetID)); errCD != nil {
			return ActionPlan{}, errCD
		}
		priorLoad := modern.ChannelLoad(pc.ReliefUsage, "date_night")
		rRes := modern.ComputeEffectiveRelief(modern.ReliefEventShock{
			ID: "date_night", Channel: "date_night", ImmediateDelta: -4.0,
			DRAlpha: 0.45, DRGamma: 1.20, DRFloor: 0.25, Source: kernel.NewTextRef("modern.delta.stress", nil),
		}, priorLoad, pc.MonthlyRepeatableReliefUsed, pc.MonthlyTotalReliefUsed)
		stressRelief = rRes.AppliedImmediate
		nextStageLabel = stage

	case "shared_trip":
		isActiveSpouse := (rel.Kind == kernel.RelSpouse || rel.Kind == kernel.RelCivilPartner) && stage != modern.StageSeparated
		isDeepPartner := rel.Kind == kernel.RelPartner && (stage == modern.StageExclusive || stage == modern.StageSteadyNonMarital || stage == modern.StageCohabiting || stage == modern.StageCohabitingCommon || stage == modern.StageEngaged)
		if !isActiveSpouse && !isDeepPartner {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Exclusive", PrereqTextRU: "Пара", Detail: "shared_trip requires exclusive, cohabiting, engaged, or married partner"}
		}
		if errCD := checkCD(fmt.Sprintf("romance_trip:%d", p.TargetID)); errCD != nil {
			return ActionPlan{}, errCD
		}
		priorLoad := modern.ChannelLoad(pc.ReliefUsage, "shared_trip")
		rRes := modern.ComputeEffectiveRelief(modern.ReliefEventShock{
			ID: "shared_trip", Channel: "shared_trip", ImmediateDelta: -12.0, AfterglowPeak: -4.0, HalfLifeMonths: 2.0, MaxMonths: 4,
			DRAlpha: 0.35, DRGamma: 1.15, DRFloor: 0.35, Source: kernel.NewTextRef("modern.delta.stress", nil),
		}, priorLoad, pc.MonthlyRepeatableReliefUsed, pc.MonthlyTotalReliefUsed)
		stressRelief = rRes.AppliedImmediate
		nextStageLabel = stage

	case "become_exclusive":
		if !modern.AreRomanticallyCompatible(pc, tpc) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "target orientation or gender does not match"}
		}
		if rel.Kind != kernel.RelPartner || stage != modern.StageDating {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Dating", PrereqTextRU: "Свидания", Detail: "become_exclusive requires active dating stage"}
		}
		if hasExcl, exclID := modern.HasActiveExclusiveOrMarried(state, actor.ID); hasExcl && exclID != target.ID {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Single", PrereqTextRU: "Свободен", Detail: "already_in_exclusive_relationship"}
		}
		if monthsStage < 3 || trust < 45 || rom < 45 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "3m Dating / Trust 45 / Rom 45",
				PrereqTextRU: "3м / Доверие 45 / Ром 45",
				Detail:       "become_exclusive requires >=3m dating, Trust >= 45, Romance >= 45",
			}
		}
		if errCD := checkCD(fmt.Sprintf("romance_excl:%d", p.TargetID)); errCD != nil {
			return ActionPlan{}, errCD
		}
		res := modern.ComputeExclusiveOdds(compat, trust, rom, chBias, compRes.IntentDelta)
		finalOdds = res.FinalOdds
		oddsDTO = oddsFromResult(h.eng, "en", res)
		nextStageLabel = modern.StageExclusive

	case "cohabit":
		if rel.Kind != kernel.RelPartner || (stage != modern.StageExclusive && stage != modern.StageSteadyNonMarital) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Exclusive", PrereqTextRU: "Пара", Detail: "cohabit requires exclusive stage"}
		}
		if tpc.ResidenceCityID != pc.ResidenceCityID {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Same City", PrereqTextRU: "Один город", Detail: "partner must reside in the same city to move in together"}
		}
		if monthsStage < 6 || trust < 60 || rom < 55 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "6m Excl / Trust 60 / Rom 55",
				PrereqTextRU: "6м пары / Дов 60 / Ром 55",
				Detail:       "cohabit requires >=6m exclusive, Trust >= 60, Romance >= 55",
			}
		}
		nextStageLabel = modern.StageCohabiting

	case "propose":
		if rel.Kind != kernel.RelPartner || (stage != modern.StageCohabiting && stage != modern.StageCohabitingCommon && stage != modern.StageExclusive && stage != modern.StageSteadyNonMarital) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Exclusive/Cohabiting", PrereqTextRU: "Пара/Быт", Detail: "propose requires exclusive or cohabiting relationship"}
		}
		isCohab := stage == modern.StageCohabiting || stage == modern.StageCohabitingCommon
		reqMonths := 12
		reqTrust := 72.0
		if isCohab {
			reqMonths = 9
			reqTrust = 70.0
		}
		if monthsRom < reqMonths || trust < reqTrust || rom < 68 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: fmt.Sprintf("%dm / Trust %.0f / Rom 68", reqMonths, reqTrust),
				PrereqTextRU: fmt.Sprintf("%dм / Дов %.0f / Ром 68", reqMonths, reqTrust),
				Detail:       fmt.Sprintf("propose requires >=%dm, Trust >= %.0f, Romance >= 68", reqMonths, reqTrust),
			}
		}
		if errCD := checkCD(fmt.Sprintf("romance_propose:%d", p.TargetID)); errCD != nil {
			return ActionPlan{}, errCD
		}
		res := modern.ComputeProposeOdds(compat, trust, rom, chBias, isCohab)
		finalOdds = res.FinalOdds
		oddsDTO = oddsFromResult(h.eng, "en", res)
		nextStageLabel = modern.StageEngaged

	case "break_up":
		if rel.Kind != kernel.RelPartner && rel.Kind != kernel.RelFling {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Partner", PrereqTextRU: "Партнёр", Detail: "break_up requires a non-married dating/engaged partner"}
		}
		nextStageLabel = modern.StageBrokenUp

	case "rekindle":
		if rel.Kind != kernel.RelExPartner {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Ex-Partner", PrereqTextRU: "Бывший партнёр", Detail: "rekindle requires an ex-partner"}
		}
		if trust < 40 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Trust 40+", PrereqTextRU: "Доверие 40+", Detail: "rekindle requires Trust >= 40"}
		}
		if hasExcl, exclID := modern.HasActiveExclusiveOrMarried(state, actor.ID); hasExcl && exclID != target.ID {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Single", PrereqTextRU: "Свободен", Detail: "already_in_exclusive_relationship"}
		}
		if errCD := checkCD(fmt.Sprintf("romance_rekindle:%d", p.TargetID)); errCD != nil {
			return ActionPlan{}, errCD
		}
		res := modern.ComputeRekindleOdds(compat, trust, chBias)
		finalOdds = res.FinalOdds
		oddsDTO = oddsFromResult(h.eng, "en", res)
		nextStageLabel = modern.StageDating

	case "counseling":
		isActiveSpouse := (rel.Kind == kernel.RelSpouse || rel.Kind == kernel.RelCivilPartner) && stage != modern.StageDivorced && stage != modern.StageWidowed
		if rel.Kind != kernel.RelPartner && !isActiveSpouse {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Partner", PrereqTextRU: "Партнёр", Detail: "counseling requires an active partner or spouse"}
		}
		if soc.ActionCooldowns != nil {
			if until := soc.ActionCooldowns[fmt.Sprintf("counseling:%d", p.TargetID)]; state.Clock.Tick < until {
				left := int(until - state.Clock.Tick)
				return ActionPlan{}, &ActionBlockedError{
					Status:         wire.ActionStatusCooldown,
					CooldownMonths: left,
					Detail:         fmt.Sprintf("counseling cooldown (%dm remaining)", left),
				}
			}
		}
		if errCD := checkCD(fmt.Sprintf("counseling:%d", p.TargetID)); errCD != nil {
			return ActionPlan{}, errCD
		}
		cost = counselingMonthlyFee(state, city, cc)
		nextStageLabel = stage

	case "reconcile":
		if (rel.Kind != kernel.RelSpouse && rel.Kind != kernel.RelCivilPartner) || stage != modern.StageSeparated {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Separated", PrereqTextRU: "В раздельном быту", Detail: "reconcile requires a separated spouse"}
		}
		if errCD := checkCD(fmt.Sprintf("romance_reconcile:%d", p.TargetID)); errCD != nil {
			return ActionPlan{}, errCD
		}
		factors := []modern.LogOddsFactor{
			{LabelKey: "modern.odds.trust", LogOddsDelta: (trust - 50.0) * 0.025},
			{LabelKey: "modern.odds.strain", LogOddsDelta: -(rel.Meta[modern.MetaStrain] - 40.0) * 0.022},
			{LabelKey: "modern.odds.charisma", LogOddsDelta: chBias * 3.5},
		}
		res := modern.ComputeLogOdds(0.55, factors, 0.15, 0.95)
		finalOdds = res.FinalOdds
		oddsDTO = oddsFromResult(h.eng, "en", res)
		nextStageLabel = modern.StageMarried

	case "toggle_ldr_travel":
		isActiveSpouse := (rel.Kind == kernel.RelSpouse || rel.Kind == kernel.RelCivilPartner) && stage != modern.StageSeparated && stage != modern.StageDivorced && stage != modern.StageWidowed
		isActivePartner := rel.Kind == kernel.RelPartner && stage != modern.StageBrokenUp
		if (!isActiveSpouse && !isActivePartner) || (!modern.HasRelationTag(rel, "ldr") && rel.Meta[modern.MetaLDRTravelActive] <= 0 && tpc.ResidenceCityID == pc.ResidenceCityID) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Long-Distance", PrereqTextRU: "На расстоянии", Detail: "toggle_ldr_travel requires a long-distance partner or active LDR plan"}
		}
		if rel.Meta[modern.MetaLDRTravelActive] <= 0 {
			cost = ldrTravelMonthlyFee(state, city, cc)
		} else {
			cost = 0
		}
		nextStageLabel = stage

	case "move_in":
		isActiveSpouse := (rel.Kind == kernel.RelSpouse || rel.Kind == kernel.RelCivilPartner) && stage != modern.StageSeparated && stage != modern.StageDivorced && stage != modern.StageWidowed
		if !isActiveSpouse {
			return ActionPlan{}, &ActionBlockedError{
				Code:         "modern.err.cmd.no_active_spouse",
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.prereq.active_spouse", nil)),
				PrereqTextRU: h.eng.RenderTextRef("ru", kernel.NewTextRef("modern.prereq.active_spouse", nil)),
				Detail:       "move_in requires an active spouse or civil partner",
			}
		}
		if tpc.ResidenceCountryID != pc.ResidenceCountryID {
			return ActionPlan{}, &ActionBlockedError{
				Code:         "modern.err.cmd.cohabit_same_city",
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.prereq.same_country", nil)),
				PrereqTextRU: h.eng.RenderTextRef("ru", kernel.NewTextRef("modern.prereq.same_country", nil)),
				Detail:       "spouse resides abroad; sponsor family reunification visa instead",
			}
		}
		if tpc.ResidenceCityID == pc.ResidenceCityID && !modern.HasRelationTag(rel, "ldr") {
			return ActionPlan{}, &ActionBlockedError{Code: "modern.err.cmd.already_in_country", Status: wire.ActionStatusCompleted, Detail: "spouse already resides in your city"}
		}
		nextStageLabel = stage

	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown romance_action kind %q", ErrInvalidCommand, p.Kind)
	}
	if cost > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, cost) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: cost,
			RequiredCcy:   cc.Currency,
			Detail:        fmt.Sprintf("insufficient funds for %s (%s required)", p.Kind, h.eng.FormatDisplayMoney(cost, cc.Currency)),
		}
	}

	deltaKindKey := p.Kind
	if deltaKindKey == "move_in" {
		deltaKindKey = "cohabit"
	}
	deltas := []PlanDelta{{
		Label:     kernel.NewTextRef("modern.delta.stage", nil),
		Before:    h.eng.RenderTextRef("en", kernel.NewTextRef("modern."+strings.ReplaceAll(stage, ":", "."), nil)),
		BeforeRef: textRefPtr("modern."+strings.ReplaceAll(stage, ":", "."), nil),
		After:     h.eng.RenderTextRef("en", kernel.NewTextRef("modern."+strings.ReplaceAll(nextStageLabel, ":", "."), nil)),
		AfterRef:  textRefPtr("modern."+strings.ReplaceAll(nextStageLabel, ":", "."), nil),
		Delta:     h.eng.RenderTextRef("en", kernel.NewTextRef("modern.romance_kind."+deltaKindKey, nil)),
		DeltaRef:  textRefPtr("modern.romance_kind."+deltaKindKey, nil),
	}}
	if cost > 0 {
		balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore-cost, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(cost, cc.Currency),
		})
	}

	return ActionPlan{
		CommandType:      CmdRomanceAction,
		GuaranteedDeltas: deltas,
		Odds:             oddsDTO,
		InternalData: romanceActionPlan{
			ActorID:        actor.ID,
			TargetID:       target.ID,
			RelID:          rel.ID,
			RelKind:        rel.Kind,
			Stage:          stage,
			Kind:           p.Kind,
			Currency:       cc.Currency,
			Cost:           cost,
			DepthUSD:       city.MonthlyDepthUSD,
			HHPoolID:       cc.HouseholdPoolID,
			Odds:           finalOdds,
			Compat:         compat,
			StressRelief:   stressRelief,
			BioExaggerated: bioExag,
			IsAppOrigin:    isApp,
			WasBoss:        rel.Kind == kernel.RelBoss || modern.HasRelationTag(rel, "was_boss"),
		},
	}, nil
}

func (h *romanceActionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(romanceActionPlan)
	if !ok {
		return fmt.Errorf("%w: invalid romance_action plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	rel := ws.Graph.Get(p.RelID)
	if actor == nil || !actor.Alive || rel == nil {
		return fmt.Errorf("%w: target relationship missing", ErrInvalidCommand)
	}

	if p.Cost > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, p.HHPoolID, p.Currency, p.Currency, p.Cost, depth, "social:"+p.Kind); err != nil {
			return err
		}
	}

	setCD := func(prefix string, months kernel.Tick) {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC {
			if pc.CommandCooldowns == nil {
				pc.CommandCooldowns = make(map[string]kernel.Tick)
			}
			pc.CommandCooldowns[fmt.Sprintf("%s:%d", prefix, p.TargetID)] = ws.Clock.Tick + months
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
	}

	var tidTick kernel.Tick
	if p.TargetID <= math.MaxInt64 {
		tidTick = kernel.Tick(p.TargetID)
	}
	rng := kernel.SplitRNG(ws.Seed, "romance:"+p.Kind, actor.ID, ws.Clock.Tick+tidTick)
	switch p.Kind {
	case "ask_out":
		setCD("romance_ask", 3)
		if rng.Float64() >= p.Odds {
			rel.Strength = clampFloat(rel.Strength-3, 0, 100)
			rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_rejected", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)
			return nil
		}
		promoteEdgeToPartner(ws, actor.ID, p.TargetID, rel, p.BioExaggerated, p.WasBoss)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_started", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)

	case "date_night":
		setCD("romance_date", 3)
		romGain := 6.0 + (p.Compat/100.0)*4.0
		rel.Meta[modern.MetaRomance] = clampFloat(rel.Meta[modern.MetaRomance]+romGain, 0, 100)
		rel.Strength = clampFloat(rel.Strength+4, 0, 100)
		rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-5, 0, 100)
		rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
		rel.Meta[modern.MetaLastQualityTick] = float64(ws.Clock.Tick)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+p.StressRelief, 0, 100)
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC {
			pc.ReliefUsage, _ = modern.IncrementReliefUsage(pc.ReliefUsage, "date_night")
			pc.MonthlyRepeatableReliefUsed += math.Abs(p.StressRelief)
			pc.MonthlyTotalReliefUsed += math.Abs(p.StressRelief)
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_date_night", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)

	case "shared_trip":
		setCD("romance_trip", 6)
		rel.Meta[modern.MetaRomance] = clampFloat(rel.Meta[modern.MetaRomance]+12, 0, 100)
		rel.Strength = clampFloat(rel.Strength+8, 0, 100)
		rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-12, 0, 100)
		rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
		rel.Meta[modern.MetaLastQualityTick] = float64(ws.Clock.Tick)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+p.StressRelief, 0, 100)
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC {
			pc.ReliefUsage, _ = modern.IncrementReliefUsage(pc.ReliefUsage, "shared_trip")
			pc.MonthlyRepeatableReliefUsed += math.Abs(p.StressRelief)
			pc.MonthlyTotalReliefUsed += math.Abs(p.StressRelief)
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_shared_trip", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)

	case "become_exclusive":
		setCD("romance_excl", 3)
		if rng.Float64() >= p.Odds {
			rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_exclusive_declined", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)
			return nil
		}
		modern.SetRelationStage(rel, modern.StageExclusive, ws.Clock.Tick)
		rel.Strength = clampFloat(rel.Strength+6, 0, 100)
		rel.Meta[modern.MetaRomance] = clampFloat(rel.Meta[modern.MetaRomance]+8, 0, 100)
		rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
		if syncAutoPausedDatingProfile(ws, ctx.Components, actor) {
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dating_profile_paused", nil), nil)
		}
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_exclusive", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)

	case "cohabit":
		modern.SetRelationStage(rel, modern.StageCohabiting, ws.Clock.Tick)
		modern.SetRelationTag(rel, "cohabiting_home")
		rel.Strength = clampFloat(rel.Strength+5, 0, 100)
		rel.Meta[modern.MetaRomance] = clampFloat(rel.Meta[modern.MetaRomance]+5, 0, 100)
		rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_cohabit", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)

	case "propose":
		setCD("romance_propose", 6)
		if rng.Float64() >= p.Odds {
			rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_proposal_declined", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)
			return nil
		}
		modern.SetRelationStage(rel, modern.StageEngaged, ws.Clock.Tick)
		rel.Strength = clampFloat(rel.Strength+8, 0, 100)
		rel.Meta[modern.MetaRomance] = clampFloat(rel.Meta[modern.MetaRomance]+10, 0, 100)
		rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_engaged", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)

	case "break_up":
		newTags := []string{modern.StageBrokenUp}
		if origin := modern.RelationOrigin(rel); origin != "" {
			newTags = append(newTags, "origin:"+origin)
		}
		oldCompat := rel.Meta[modern.MetaCompatibility]
		oldChem := rel.Meta[modern.MetaChemistry]
		oldStr := rel.Strength
		ws.Graph.Remove(rel.ID)
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: p.TargetID, Kind: kernel.RelExPartner, Symmetric: true,
			Strength: clampFloat(oldStr-25, 10, 80), Tags: newTags,
			Meta: map[string]float64{
				modern.MetaCompatibility:    oldCompat,
				modern.MetaChemistry:        oldChem,
				modern.MetaStageSince:       float64(ws.Clock.Tick),
				modern.MetaLastInteractTick: float64(ws.Clock.Tick),
			},
			CreatedAt: ws.Clock.Tick,
		})
		if p.WasBoss {
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-5, -100, 100)
		}
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_breakup", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)

	case "rekindle":
		setCD("romance_rekindle", 6)
		if rng.Float64() >= p.Odds {
			rel.Strength = clampFloat(rel.Strength-4, 0, 100)
			rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_rekindle_declined", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)
			return nil
		}
		promoteEdgeToPartner(ws, actor.ID, p.TargetID, rel, false, false)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_rekindled", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)

	case "counseling":
		if rel.Meta == nil {
			rel.Meta = make(map[string]float64)
		}
		setCD("counseling", 12)
		if p.Cost > 0 && p.HHPoolID != 0 {
			deactivateSocialContractKind(ws, actor.ID, "couples_counseling")
			ws.Contracts.Add(kernel.Contract{
				Kind:      "couples_counseling",
				Direction: kernel.DirectionOutflow,
				Priority:  kernel.PriorityDiscretionary,
				Payer:     actor.ID,
				Payee:     p.HHPoolID,
				Resource:  p.Currency,
				Amount:    p.Cost,
				OnDefault: kernel.DefaultCancel,
				Source:    kernel.NewTextRef("modern.romance_kind.counseling", nil),
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: ws.Clock.Tick + 3,
				Active:    true,
			})
		}
		rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-24, 0, 100)
		rel.Strength = clampFloat(rel.Strength+8, 0, 100)
		rel.Meta[modern.MetaCounselingUntil] = float64(ws.Clock.Tick + 3)
		rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
		soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
		if soc.ActionCooldowns == nil {
			soc.ActionCooldowns = make(map[string]kernel.Tick)
		}
		soc.CounselingUntilTick = ws.Clock.Tick + 3
		soc.ActionCooldowns[fmt.Sprintf("counseling:%d", p.TargetID)] = ws.Clock.Tick + 12
		soc.ActionCooldowns[fmt.Sprintf("dispute:%d", p.TargetID)] = ws.Clock.Tick + 12
		soc.ActiveDisputes = modern.RemoveDispute(soc.ActiveDisputes, p.TargetID)
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.counseling_started", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)

	case "reconcile":
		if rel.Meta == nil {
			rel.Meta = make(map[string]float64)
		}
		setCD("romance_reconcile", 3)
		if rng.Float64() >= p.Odds {
			rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+4, 0, 100)
			rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.spouse_reconcile_declined", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)
			return nil
		}
		modern.SetRelationStage(rel, modern.StageMarried, ws.Clock.Tick)
		rel.Strength = clampFloat(rel.Strength+8, 0, 100)
		rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-15, 0, 100)
		rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.spouse_reconciled", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)

	case "toggle_ldr_travel":
		if rel.Meta == nil {
			rel.Meta = make(map[string]float64)
		}
		if rel.Meta[modern.MetaLDRTravelActive] > 0 {
			rel.Meta[modern.MetaLDRTravelActive] = 0
			deactivateSocialContractKind(ws, actor.ID, "ldr_travel")
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.ldr_travel_off", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)
		} else {
			rel.Meta[modern.MetaLDRTravelActive] = 1
			rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-6, 0, 100)
			if p.Cost > 0 && p.HHPoolID != 0 {
				deactivateSocialContractKind(ws, actor.ID, "ldr_travel")
				ws.Contracts.Add(kernel.Contract{
					Kind:      "ldr_travel",
					Direction: kernel.DirectionOutflow,
					Priority:  kernel.PriorityDiscretionary,
					Payer:     actor.ID,
					Payee:     p.HHPoolID,
					Resource:  p.Currency,
					Amount:    p.Cost,
					OnDefault: kernel.DefaultCancel,
					Source:    kernel.NewTextRef("modern.romance_kind.toggle_ldr_travel", nil),
					CreatedAt: ws.Clock.Tick,
					Active:    true,
				})
			}
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.ldr_travel_on", map[string]kernel.ParamValue{
				"Target": kernel.EntityParam(p.TargetID),
				"Fee":    kernel.MoneyValParam(p.Cost, p.Currency),
			}), nil)
		}

	case "move_in":
		if tEnt := ws.Entities.Get(p.TargetID); tEnt != nil && tEnt.Alive {
			if pcAct, okA, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okA {
				if tpc, okT, _ := kernel.GetComponent[modern.PersonComponent](tEnt, ctx.Components, modern.CompPerson); okT {
					tpc.ResidenceCityID = pcAct.ResidenceCityID
					tpc.ResidenceCountryID = pcAct.ResidenceCountryID
					_ = kernel.SetComponent(tEnt, ctx.Components, modern.CompPerson, tpc)
				}
			}
		}
		modern.RemoveRelationTag(rel, "ldr")
		modern.SetRelationTag(rel, "cohabiting_home")
		if rel.Meta == nil {
			rel.Meta = make(map[string]float64)
		}
		if rel.Meta[modern.MetaLDRTravelActive] > 0 {
			rel.Meta[modern.MetaLDRTravelActive] = 0
			deactivateSocialContractKind(ws, actor.ID, "ldr_travel")
		}
		rel.Strength = clampFloat(rel.Strength+5, 0, 100)
		rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-8, 0, 100)
		rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_cohabit", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)
	}
	return nil
}

func promoteEdgeToPartner(ws *kernel.WorldState, actorID, targetID kernel.EntityID, rel *kernel.Relation, bioExag, wasBoss bool) {
	if rel == nil {
		return
	}
	oldStrength := rel.Strength
	oldMeta := make(map[string]float64, len(rel.Meta)+4)
	for k, v := range rel.Meta {
		oldMeta[k] = v
	}
	var newTags []string
	for _, t := range rel.Tags {
		if strings.HasPrefix(t, "origin:") || strings.HasPrefix(t, "intent:") || strings.HasPrefix(t, "hobby_") || t == "values_checked" || t == "verified_video" {
			newTags = append(newTags, t)
		}
	}
	if wasBoss {
		newTags = append(newTags, "was_boss")
	}
	newTags = append(newTags, modern.StageDating)
	newTrust := clampFloat(oldStrength+8, 35, 100)
	if bioExag {
		newTrust = clampFloat(newTrust-15, 15, 100)
	}
	newRom := math.Max(40, oldMeta[modern.MetaRomance]+12)
	oldMeta[modern.MetaRomance] = clampFloat(newRom, 0, 100)
	oldMeta[modern.MetaStageSince] = float64(ws.Clock.Tick)
	oldMeta[modern.MetaRomanceSince] = float64(ws.Clock.Tick)
	oldMeta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)

	ws.Graph.Remove(rel.ID)
	ws.Graph.Add(kernel.Relation{
		From:      actorID,
		To:        targetID,
		Kind:      kernel.RelPartner,
		Symmetric: true,
		Strength:  newTrust,
		Tags:      newTags,
		Meta:      oldMeta,
		CreatedAt: ws.Clock.Tick,
	})
}

func (e *Engine) romanceInterruptCostLocalForIntr(state *kernel.WorldState, intr kernel.PendingInterrupt, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if state == nil {
		return 0, "", 0
	}
	actor, _, _, cc, err := e.activeActorContext(state)
	if err != nil || cc.HouseholdPoolID == 0 || actor == nil {
		return 0, "", 0
	}
	if intr.StoryletID == modern.StoryletRomanceDatingCatfish && choiceID == "wire_funds" && intr.Amount > 0 && intr.Resource != "" {
		return intr.Amount, intr.Resource, cc.HouseholdPoolID
	}
	if intr.StoryletID == modern.StoryletRomanceCohabitHabits && choiceID == "hire_cleaner" {
		fx := state.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		if amt := modern.ScaleUSDReal2026ToLocal(15_000, modern.USCPIIndex(state, e.Components), fx); amt > 0 {
			return amt, cc.Currency, cc.HouseholdPoolID
		}
	}
	if intr.StoryletID == modern.StoryletRomanceWorkaholicNeglect && choiceID == "compensatory_getaway" {
		fx := state.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		if amt := modern.ScaleUSDReal2026ToLocal(60_000, modern.USCPIIndex(state, e.Components), fx); amt > 0 {
			return amt, cc.Currency, cc.HouseholdPoolID
		}
	}
	if intr.StoryletID == modern.StoryletRomanceLDRCrossroads && choiceID == "ldr_travel_visits" {
		fx := state.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		if amt := modern.ScaleUSDReal2026ToLocal(30_000, modern.USCPIIndex(state, e.Components), fx); amt > 0 {
			return amt, cc.Currency, cc.HouseholdPoolID
		}
	}
	return 0, "", 0
}

func (e *Engine) romanceInterruptCostLocal(state *kernel.WorldState, storyletID, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if state == nil || len(state.PendingInterrupts) == 0 {
		return 0, "", 0
	}
	head := state.PendingInterrupts[0]
	if head.StoryletID != storyletID {
		return 0, "", 0
	}
	return e.romanceInterruptCostLocalForIntr(state, head, choiceID)
}

func (e *Engine) resolveRomanceStoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	storyletID := intr.StoryletID
	targetID := intr.TargetID
	var rel *kernel.Relation
	if targetID != 0 {
		rel = findAnySocialEdge(ws, actor.ID, targetID, []string{
			kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelFling, kernel.RelAppMatch, kernel.RelFriend, kernel.RelAcquaintance, kernel.RelColleague, kernel.RelBoss,
		})
	}

	switch storyletID {
	case modern.StoryletRomanceFirstSpark:
		switch choiceID {
		case "ask_date":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+1, -100, 100)
			if rel != nil && rel.Kind != kernel.RelPartner && rel.Kind != kernel.RelSpouse && rel.Kind != kernel.RelCivilPartner {
				promoteEdgeToPartner(ws, actor.ID, targetID, rel, false, rel.Kind == kernel.RelBoss)
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_started", map[string]kernel.ParamValue{"Target": kernel.EntityParam(targetID)}), nil)
			}
		case "keep_platonic":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-1, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+1, -100, 100)
			if rel != nil {
				rel.Strength = clampFloat(rel.Strength+8, 0, 100)
				rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
			}
		default: // stay_focused
			pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
			addSoftCapStatDelta(actor, pc, hasPC, "core:stat:education", 2)
		}

	case modern.StoryletRomanceDatingCatfish:
		switch choiceID {
		case "report_block":
			if rel != nil {
				ws.Graph.Remove(rel.ID)
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+1, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+1, -100, 100)
			if targetID != 0 {
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.catfish_blocked", map[string]kernel.ParamValue{"Target": kernel.EntityParam(targetID)}), nil)
			}
		case "confront_walk":
			if rel != nil {
				ws.Graph.Remove(rel.ID)
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)
		case "give_chance":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
			if rel != nil {
				rel.Strength = clampFloat(rel.Strength-8, 0, 100)
				rel.Meta[modern.MetaCompatibility] = clampFloat(rel.Meta[modern.MetaCompatibility]-6, 0, 100)
				rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
			}
			if targetID != 0 {
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.catfish_chance", map[string]kernel.ParamValue{"Target": kernel.EntityParam(targetID)}), nil)
			}
		case "wire_funds":
			if costLocal, ccy, poolID := e.romanceInterruptCostLocalForIntr(ws, intr, choiceID); costLocal > 0 && poolID != 0 {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, costLocal, 1_000_000_000, "social:catfish_scam")
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.catfish_scammed", map[string]kernel.ParamValue{
					"Target": kernel.EntityParam(targetID),
					"Amount": kernel.MoneyValParam(costLocal, ccy),
				}), nil)
			}
			if rel != nil {
				ws.Graph.Remove(rel.ID)
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+8, 0, 100)
		}

	case modern.StoryletRomanceCohabitHabits:
		switch choiceID {
		case "compromise":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2, 0, 100)
			if rel != nil {
				rel.Strength = clampFloat(rel.Strength+6, 0, 100)
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-6, 0, 100)
				rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
			}
		case "hire_cleaner":
			if costLocal, ccy, poolID := e.romanceInterruptCostLocalForIntr(ws, intr, choiceID); costLocal > 0 && poolID != 0 {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, costLocal, 1_000_000_000, "social:cohabit_cleaner")
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4, 0, 100)
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+1, 0, 100)
		default: // defend_routine
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
			if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+8, 0, 100)
			}
		}

	case modern.StoryletRomanceActiveDispute, modern.StoryletRomanceWorkaholicNeglect, modern.StoryletRomanceLDRCrossroads,
		modern.StoryletRomanceFinancialStrain, modern.StoryletRomanceTemptation, modern.StoryletRomanceBetrayalDiscovered:
		e.resolveV0121RomanceStoryletChoice(ctx, actor, targetID, rel, storyletID, choiceID, intr)
	case modern.StoryletAffairDiscovery, modern.StoryletCivicAffairScandal, modern.StoryletCasualPregnancyCrossroads,
		modern.StoryletPolyJealousyCheckin, modern.StoryletRomanceEarlyMarriageFriction, modern.StoryletCommonLawRecognition:
		e.resolveV0122RomanceStoryletChoice(ctx, actor, targetID, rel, storyletID, choiceID, intr)
	}
}
