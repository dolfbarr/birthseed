package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

const (
	CmdEnterCivilUnion    = "enter_civil_union"
	CmdToggleDiscreetMode = "toggle_discreet_mode"
	CmdTransitionStep     = "transition_step"
	CmdChangeName         = "change_name"
	CmdChangeBelief       = "change_belief"
	CmdChurchTaxOptOut    = "church_tax_opt_out"
	CmdSetPronounPolicy   = "set_pronoun_policy"
)

func registerV0131IdentityCommands(e *Engine) {
	e.RegisterCommand(CmdEnterCivilUnion, &enterCivilUnionHandler{eng: e})
	e.RegisterCommand(CmdToggleDiscreetMode, &toggleDiscreetModeHandler{eng: e})
	e.RegisterCommand(CmdTransitionStep, &transitionStepHandler{eng: e})
	e.RegisterCommand(CmdChangeName, &changeNameHandler{eng: e})
	e.RegisterCommand(CmdChangeBelief, &changeBeliefHandler{eng: e})
	e.RegisterCommand(CmdChurchTaxOptOut, &churchTaxOptOutHandler{eng: e})
	e.RegisterCommand(CmdSetPronounPolicy, &setPronounPolicyHandler{eng: e})
}

// --- 1. CmdEnterCivilUnion ---

type EnterCivilUnionPayload struct {
	TargetID      kernel.EntityID `json:"target_id"`
	Prenup        bool            `json:"prenup,omitempty"`
	SurnameChoice string          `json:"surname_choice,omitempty"` // keep | take_partner | partner_takes_actor | both_hyphenate
}

type enterCivilUnionPlan struct {
	ActorID       kernel.EntityID
	TargetID      kernel.EntityID
	PartnerRel    kernel.RelationID
	CityID        kernel.EntityID
	CtryID        kernel.EntityID
	Currency      kernel.ResourceID
	TreasuryID    kernel.EntityID
	HHPoolID      kernel.EntityID
	DepthUSD      kernel.Amount
	Fee           kernel.Amount
	PrenupFee     kernel.Amount
	ApplyPrenup   bool
	SurnameChoice string
}

type enterCivilUnionHandler struct{ eng *Engine }

func (h *enterCivilUnionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p EnterCivilUnionPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: fmt.Sprintf("civil union requires age 18+ (current age %d)", pc.AgeYears),
		}
	}
	if hasMar, _ := modern.HasActiveLegalMarriage(state, actor.ID); hasMar {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted,
			Detail: "already_married",
		}
	}
	cityDefID := ""
	if cEnt := state.Entities.Get(pc.ResidenceCityID); cEnt != nil {
		cityDefID = cEnt.DefID
	}
	_, canCivil := modern.CanEnterSameSexUnion(cc.ISO3)
	if !canCivil {
		eff := modern.EffectiveUnionTierForCity(cc.ISO3, cityDefID)
		errKey := "modern.err.civil_union_not_available"
		switch eff {
		case modern.UnionMarriageEqual, modern.UnionCivilUnion:
			// Unreachable when !canCivil; keep default detail key.
		case modern.UnionCriminalizedPrison, modern.UnionCriminalizedCapital:
			errKey = "modern.err.samesex_union_criminalized"
		case modern.UnionUnrecognizedLegal:
			errKey = "modern.err.samesex_union_not_recognized"
		}
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: errKey,
		}
	}
	if p.TargetID == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Partner",
			PrereqTextRU: "Партнёр",
			Detail:       "marry_requires_partner",
		}
	}
	target := state.Entities.Get(p.TargetID)
	if target == nil || target.Kind != kernel.KindPerson || target.ID == actor.ID || !target.Alive {
		return ActionPlan{}, fmt.Errorf("%w: invalid civil union target %d", ErrInvalidCommand, p.TargetID)
	}
	tpc, hasTPC, _ := kernel.GetComponent[modern.PersonComponent](target, h.eng.Components, modern.CompPerson)
	if !hasTPC || tpc.AgeYears < 18 {
		return ActionPlan{}, fmt.Errorf("%w: partner must be at least age 18", ErrInvalidCommand)
	}
	if modern.HasForbiddenRomanticEdgeInCountry(state.Graph, actor.ID, target.ID, cc.ISO3) {
		return ActionPlan{}, fmt.Errorf("%w: cannot enter civil union with a close blood relative", ErrInvalidCommand)
	}
	partnerIDs := state.Graph.FindBetween(actor.ID, target.ID, kernel.RelPartner)
	if len(partnerIDs) == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Engaged / Cohabiting",
			PrereqTextRU: "Помолвка / Совм.",
			Detail:       "marry_requires_engagement",
		}
	}
	rel := state.Graph.Get(partnerIDs[0])
	if rel == nil {
		return ActionPlan{}, fmt.Errorf("%w: missing partner relation", ErrInvalidCommand)
	}
	st := modern.RelationStage(rel)
	eligible := (st == modern.StageEngaged || st == modern.StageCohabiting || st == modern.StageExclusive) && rel.Strength >= 70
	if !eligible {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Trust 70+ / Cohabiting",
			PrereqTextRU: "Доверие 70+",
			Detail:       "marry_requires_engagement",
		}
	}

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	rateBps := int64(500) // 0.05x median monthly wage
	switch strings.ToUpper(cc.ISO3) {
	case "JPN":
		rateBps = 100 // 0.01x municipal certificate fee
	case "ISR":
		rateBps = 1500 // 0.15x recognized foreign civil registry fee
	}
	fee, _ := kernel.MulDiv(scaledWage, rateBps, 10_000)
	if fee < 50 {
		fee = 50
	}
	var prenupFee kernel.Amount
	applyPrenup := p.Prenup && !modern.HasRelationTag(rel, "prenup")
	if applyPrenup {
		prenupFee = prenupDraftFee(state, city, cc)
	}
	totalOut := fee + prenupFee
	if totalOut > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, totalOut) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: totalOut,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for civil union registration",
		}
	}

	balB := state.Ledger.Balance(actor.ID, cc.Currency)
	targetGenderParams := map[string]kernel.ParamValue{targetGenderParamKey: kernel.IntParam(int64(target.ID))} // #nosec G115 -- EntityID fits in int64
	deltas := []PlanDelta{
		{
			Label:     kernel.NewTextRef("modern.delta.family", nil),
			Before:    st,
			BeforeRef: textRefPtr("modern."+strings.ReplaceAll(st, ":", "."), nil),
			After:     "Civil Union",
			AfterRef:  textRefPtr("modern.rel.civil_partner", targetGenderParams),
			Delta:     "+Civil Partner",
			DeltaRef:  textRefPtr("modern.rel.civil_partner", targetGenderParams),
		},
		{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balB, cc.Currency),
			After:  h.eng.FormatDisplayMoney(balB-totalOut, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(totalOut, cc.Currency),
		},
	}

	return ActionPlan{
		CommandType:      CmdEnterCivilUnion,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: enterCivilUnionPlan{
			ActorID:       actor.ID,
			TargetID:      target.ID,
			PartnerRel:    rel.ID,
			CityID:        pc.ResidenceCityID,
			CtryID:        pc.ResidenceCountryID,
			Currency:      cc.Currency,
			TreasuryID:    cc.TreasuryID,
			HHPoolID:      cc.HouseholdPoolID,
			DepthUSD:      city.MonthlyDepthUSD,
			Fee:           fee,
			PrenupFee:     prenupFee,
			ApplyPrenup:   applyPrenup,
			SurnameChoice: modern.NormalizeSurnameChoice(p.SurnameChoice),
		},
	}, nil
}

func (h *enterCivilUnionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(enterCivilUnionPlan)
	if !ok {
		return fmt.Errorf("%w: invalid civil union plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if p.Fee > 0 && p.TreasuryID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.Fee, depth, "legal:civil_union"); err != nil {
			return err
		}
	}
	if p.ApplyPrenup && p.PrenupFee > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.PrenupFee, depth, "legal:prenup"); err != nil {
			return err
		}
	}

	oldStrength := 80.0
	oldRom := 75.0
	oldCompat, oldChem := 0.0, 0.0
	var preservedTags []string
	if rel := ws.Graph.Get(p.PartnerRel); rel != nil {
		if rel.Strength > oldStrength {
			oldStrength = rel.Strength
		}
		if rel.Meta[modern.MetaRomance] > oldRom {
			oldRom = rel.Meta[modern.MetaRomance]
		}
		oldCompat = rel.Meta[modern.MetaCompatibility]
		oldChem = rel.Meta[modern.MetaChemistry]
		if orig := modern.RelationOrigin(rel); orig != "" {
			preservedTags = append(preservedTags, "origin:"+orig)
		}
		for _, tag := range []string{"cohabiting_home", "was_boss", "discreet_mode", "discreet_opt_out"} {
			if modern.HasRelationTag(rel, tag) {
				preservedTags = append(preservedTags, tag)
			}
		}
		if modern.HasRelationTag(rel, "prenup") || p.ApplyPrenup {
			preservedTags = append(preservedTags, "prenup")
		}
		ws.Graph.Remove(p.PartnerRel)
	}
	preservedTags = appendUniqueTag(preservedTags, modern.StageCivilUnion)
	startNW := modern.EstimateNetWorthUSD(ws, ctx.Components, p.ActorID) + modern.EstimateNetWorthUSD(ws, ctx.Components, p.TargetID)
	ws.Graph.Add(kernel.Relation{
		From:      p.ActorID,
		To:        p.TargetID,
		Kind:      kernel.RelCivilPartner,
		Symmetric: true,
		Strength:  clampFloat(oldStrength, 80, 100),
		CreatedAt: ws.Clock.Tick,
		Tags:      preservedTags,
		Meta: map[string]float64{
			"co_ownership":               1,
			modern.MetaMaritalStartNWUSD: float64(startNW),
			modern.MetaRomance:           clampFloat(oldRom, 0, 100),
			modern.MetaCompatibility:     oldCompat,
			modern.MetaChemistry:         oldChem,
			modern.MetaStageSince:        float64(ws.Clock.Tick),
			modern.MetaLastInteractTick:  float64(ws.Clock.Tick),
		},
	})
	if actor := ws.Entities.Get(p.ActorID); actor != nil {
		if syncAutoPausedDatingProfile(ws, ctx.Components, actor) {
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dating_profile_paused", nil), nil)
		}
		if p.SurnameChoice != "" {
			if spEnt := ws.Entities.Get(p.TargetID); spEnt != nil {
				apc, hasA, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
				spc, hasS, _ := kernel.GetComponent[modern.PersonComponent](spEnt, ctx.Components, modern.CompPerson)
				if hasA && hasS && applyMaritalSurnameChoice(ws, ctx.Components, actor, &apc, spEnt, &spc, "", p.SurnameChoice) {
					ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.surname_changed", nil), nil)
				}
			}
		}
	}
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventReliefShock,
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextEventSeq(),
		SourceID: p.ActorID,
		Payload: modern.ReliefShockPayload{
			PersonID: p.ActorID,
			Key:      "marriage",
			Shock:    modern.ReliefShockMarriage(false),
		},
	})
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.civil_union_registered", map[string]kernel.ParamValue{
		"Partner": kernel.EntityParam(p.TargetID),
	}), nil)
	return nil
}

// --- 2. CmdToggleDiscreetMode ---

type ToggleDiscreetModePayload struct {
	TargetID kernel.EntityID `json:"target_id"`
}

type toggleDiscreetModePlan struct {
	ActorID  kernel.EntityID
	TargetID kernel.EntityID
	RelID    kernel.RelationID
	Enable   bool
}

type toggleDiscreetModeHandler struct{ eng *Engine }

func (h *toggleDiscreetModeHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ToggleDiscreetModePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var chosen *kernel.Relation
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
		for _, e := range state.Graph.Outgoing(actor.ID, kind) {
			st := modern.RelationStage(e)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp {
				continue
			}
			other := state.Entities.Get(e.OtherEnd(actor.ID))
			if other == nil || !other.Alive {
				continue
			}
			if p.TargetID != 0 && other.ID != p.TargetID {
				continue
			}
			opc, hasOPC, _ := kernel.GetComponent[modern.PersonComponent](other, h.eng.Components, modern.CompPerson)
			if hasOPC && modern.IsSameSexCouple(pc, opc) {
				chosen = state.Graph.Get(e.ID)
				break
			}
		}
		if chosen != nil {
			break
		}
	}
	if chosen == nil {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "discreet_mode_requires_partner",
		}
	}
	currentlyDiscreet := slices.Contains(chosen.Tags, "discreet_mode")
	enableNext := !currentlyDiscreet
	beforeKey, afterKey := "ui.discreet.on", "ui.discreet.off"
	beforeStr, afterStr := "Discreet", "Open"
	if enableNext {
		beforeKey, afterKey = "ui.discreet.off", "ui.discreet.on"
		beforeStr, afterStr = "Open", "Discreet"
	}
	return ActionPlan{
		CommandType: CmdToggleDiscreetMode,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.cmd.toggle_discreet_mode", nil),
			Before:    beforeStr,
			BeforeRef: textRefPtr(beforeKey, nil),
			After:     afterStr,
			AfterRef:  textRefPtr(afterKey, nil),
			Delta:     afterStr,
			DeltaRef:  textRefPtr(afterKey, nil),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: toggleDiscreetModePlan{
			ActorID:  actor.ID,
			TargetID: chosen.OtherEnd(actor.ID),
			RelID:    chosen.ID,
			Enable:   enableNext,
		},
	}, nil
}

func (h *toggleDiscreetModeHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(toggleDiscreetModePlan)
	if !ok {
		return fmt.Errorf("%w: invalid toggle_discreet plan", ErrInvalidCommand)
	}
	ws := ctx.State
	rel := ws.Graph.Get(p.RelID)
	if rel == nil {
		return fmt.Errorf("%w: relation no longer exists", ErrInvalidCommand)
	}
	filtered := make([]string, 0, len(rel.Tags)+1)
	for _, t := range rel.Tags {
		if t == "discreet_mode" || t == "discreet_opt_out" {
			continue
		}
		filtered = append(filtered, t)
	}
	stateStr := "Open"
	if p.Enable {
		filtered = append(filtered, "discreet_mode")
		stateStr = "Discreet"
	} else {
		filtered = append(filtered, "discreet_opt_out")
	}
	rel.Tags = filtered
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.discreet_toggled", map[string]kernel.ParamValue{
		"Partner": kernel.EntityParam(p.TargetID),
		"State":   kernel.StrParam(stateStr),
	}), nil)
	return nil
}

// --- 3. CmdTransitionStep (Decoupled Social / Clinical / Legal Marker) ---

type TransitionStepPayload struct {
	Step         string `json:"step"`                    // "social" | "clinical_care" | "legal_marker"
	TargetGender string `json:"target_gender,omitempty"` // optional "woman" | "man" | "non_binary"
}

type transitionStepPlan struct {
	ActorID      kernel.EntityID
	Step         string
	TargetGender string
	NextState    string
	Currency     kernel.ResourceID
	PayeeID      kernel.EntityID
	DepthUSD     kernel.Amount
	Fee          kernel.Amount
}

type transitionStepHandler struct{ eng *Engine }

func (h *transitionStepHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p TransitionStepPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 16 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 16, Detail: "requires age 16+"}
	}
	law, _ := modern.IdentityFamilyLawFor(cc.ISO3)
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])

	targetGender := p.TargetGender
	if targetGender != "" && targetGender != modern.GenderWoman && targetGender != modern.GenderMan && targetGender != modern.GenderNonBinary {
		return ActionPlan{}, fmt.Errorf("%w: invalid target gender %q", ErrInvalidCommand, p.TargetGender)
	}

	curState := pc.TransitionState
	if curState == "" {
		curState = modern.TransitionNone
	}

	var fee kernel.Amount
	payeeID := cc.HouseholdPoolID
	nextState := curState

	switch p.Step {
	case "social":
		fee = 0
		if curState == modern.TransitionNone {
			nextState = modern.TransitionSocial
		}
	case "clinical_care":
		if law.GenderMed == modern.GenderMedBanned {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusBlocked,
				Detail: "modern.err.transition_med_barred",
			}
		}
		rateBps := int64(4000) // Accessible A: 0.40x scaled median wage
		if law.GenderMed == modern.GenderMedClinicalGated {
			rateBps = 12000 // Clinical-Gated G: 1.20x scaled median wage
		}
		fee, _ = kernel.MulDiv(scaledWage, rateBps, 10_000)
		if fee < 500 {
			fee = 500
		}
		if curState == modern.TransitionNone || curState == modern.TransitionSocial {
			nextState = modern.TransitionMedical
		}
	case "legal_marker":
		if law.GenderLGR == modern.GenderLGRRestricted {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusBlocked,
				Detail: "modern.err.transition_lgr_barred",
			}
		}
		payeeID = cc.TreasuryID
		if law.GenderLGR == modern.GenderLGRMedGated {
			if curState != modern.TransitionMedical && curState != modern.TransitionLegalComplete {
				return ActionPlan{}, &ActionBlockedError{
					Status:       wire.ActionStatusPrereq,
					PrereqTextEN: "Clinical Assessment",
					PrereqTextRU: "Мед. заключение",
					Detail:       "transition_lgr_requires_clinical",
				}
			}
			fee, _ = kernel.MulDiv(scaledWage, 2500, 10_000) // 0.25x court/admin fee
		} else {
			fee, _ = kernel.MulDiv(scaledWage, 500, 10_000) // Self-ID S: 0.05x
		}
		if fee < 100 {
			fee = 100
		}
		nextState = modern.TransitionLegalComplete
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown transition step %q", ErrInvalidCommand, p.Step)
	}

	if fee > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, fee) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: fee,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for transition step",
		}
	}

	deltas := []PlanDelta{{
		Label:     kernel.NewTextRef("modern.cmd.transition_step", nil),
		Before:    curState,
		BeforeRef: textRefPtr("ui.transition."+curState, nil),
		After:     nextState,
		AfterRef:  textRefPtr("ui.transition."+nextState, nil),
		Delta:     p.Step,
		DeltaRef:  textRefPtr("ui.transition."+nextState, nil),
	}}
	if fee > 0 {
		balB := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balB, cc.Currency),
			After:  h.eng.FormatDisplayMoney(balB-fee, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(fee, cc.Currency),
		})
	}

	return ActionPlan{
		CommandType:      CmdTransitionStep,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: transitionStepPlan{
			ActorID:      actor.ID,
			Step:         p.Step,
			TargetGender: targetGender,
			NextState:    nextState,
			Currency:     cc.Currency,
			PayeeID:      payeeID,
			DepthUSD:     city.MonthlyDepthUSD,
			Fee:          fee,
		},
	}, nil
}

func (h *transitionStepHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(transitionStepPlan)
	if !ok {
		return fmt.Errorf("%w: invalid transition_step plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.Fee > 0 && p.PayeeID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.PayeeID, p.Currency, p.Currency, p.Fee, depth, "identity:transition_"+p.Step); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: missing actor", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return fmt.Errorf("%w: missing PersonComponent", ErrInvalidCommand)
	}
	if p.TargetGender != "" && p.TargetGender != pc.GenderIdentity {
		if len(pc.IdentityHistory) == 0 {
			pc.IdentityHistory = append(pc.IdentityHistory, modern.IdentityChangeRecord{
				Tick:           0,
				FullNameEN:     pc.FullNameEN,
				FullNameRU:     pc.FullNameRU,
				PatronymicRU:   pc.PatronymicRU,
				GenderIdentity: pc.GenderIdentity,
			})
		}
		pc.GenderIdentity = p.TargetGender
		pc.IdentityHistory = append(pc.IdentityHistory, modern.IdentityChangeRecord{
			Tick:           ws.Clock.Tick,
			FullNameEN:     pc.FullNameEN,
			FullNameRU:     pc.FullNameRU,
			PatronymicRU:   pc.PatronymicRU,
			GenderIdentity: pc.GenderIdentity,
		})
	} else if p.TargetGender != "" {
		pc.GenderIdentity = p.TargetGender
	}
	if p.NextState == modern.TransitionMedical || pc.TransitionState == modern.TransitionMedical {
		pc.HadMedicalTransition = true
	}
	pc.TransitionState = p.NextState
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.transition_updated", map[string]kernel.ParamValue{
		"Step": kernel.StrParam(p.Step),
	}), nil)
	return nil
}

// --- 4. CmdChangeName ---

type ChangeNamePayload struct {
	FullNameEN string `json:"full_name_en"`
	FullNameRU string `json:"full_name_ru,omitempty"`
}

type changeNamePlan struct {
	ActorID    kernel.EntityID
	FullNameEN string
	FullNameRU string
	Currency   kernel.ResourceID
	TreasuryID kernel.EntityID
	DepthUSD   kernel.Amount
	Fee        kernel.Amount
}

type changeNameHandler struct{ eng *Engine }

func (h *changeNameHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ChangeNamePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 16 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 16, Detail: "requires age 16+"}
	}
	nameEN := strings.TrimSpace(p.FullNameEN)
	nameRU := strings.TrimSpace(p.FullNameRU)
	if nameEN == "" && nameRU == "" {
		return ActionPlan{}, fmt.Errorf("%w: name cannot be empty", ErrInvalidCommand)
	}
	if nameEN == "" {
		nameEN = nameRU
	}
	if nameRU == "" {
		nameRU = nameEN
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	fee, _ := kernel.MulDiv(scaledWage, 200, 10_000) // 0.02x scaled median wage
	if fee < 50 {
		fee = 50
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, fee) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: fee,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for name change",
		}
	}
	balB := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdChangeName,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:     kernel.NewTextRef("modern.cmd.change_name", nil),
				Before:    pc.FullNameEN,
				BeforeRef: entityNameRefPtr(state, actor.ID),
				After:     nameEN,
				AfterRef:  textRefPtr("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam(nameEN), "ru": kernel.StrParam(nameRU)}),
				Delta:     nameEN,
				DeltaRef:  textRefPtr("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam(nameEN), "ru": kernel.StrParam(nameRU)}),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(balB, cc.Currency),
				After:  h.eng.FormatDisplayMoney(balB-fee, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(fee, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: changeNamePlan{
			ActorID:    actor.ID,
			FullNameEN: nameEN,
			FullNameRU: nameRU,
			Currency:   cc.Currency,
			TreasuryID: cc.TreasuryID,
			DepthUSD:   city.MonthlyDepthUSD,
			Fee:        fee,
		},
	}, nil
}

func (h *changeNameHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(changeNamePlan)
	if !ok {
		return fmt.Errorf("%w: invalid change_name plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.Fee > 0 && p.TreasuryID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.Fee, depth, "identity:change_name"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: missing actor", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return fmt.Errorf("%w: missing PersonComponent", ErrInvalidCommand)
	}
	if p.FullNameEN != pc.FullNameEN || p.FullNameRU != pc.FullNameRU {
		if len(pc.IdentityHistory) == 0 {
			pc.IdentityHistory = append(pc.IdentityHistory, modern.IdentityChangeRecord{
				Tick:           0,
				FullNameEN:     pc.FullNameEN,
				FullNameRU:     pc.FullNameRU,
				PatronymicRU:   pc.PatronymicRU,
				GenderIdentity: pc.GenderIdentity,
			})
		}
		pc.FullNameEN = p.FullNameEN
		pc.FullNameRU = p.FullNameRU
		pc.IdentityHistory = append(pc.IdentityHistory, modern.IdentityChangeRecord{
			Tick:           ws.Clock.Tick,
			FullNameEN:     pc.FullNameEN,
			FullNameRU:     pc.FullNameRU,
			PatronymicRU:   pc.PatronymicRU,
			GenderIdentity: pc.GenderIdentity,
		})
	} else {
		pc.FullNameEN = p.FullNameEN
		pc.FullNameRU = p.FullNameRU
	}
	actor.NameRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
		"en": kernel.StrParam(p.FullNameEN),
		"ru": kernel.StrParam(p.FullNameRU),
	})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.name_changed", map[string]kernel.ParamValue{
		"Name": kernel.StrParam(p.FullNameEN),
	}), nil)
	return nil
}

// --- 5. CmdChangeBelief ---

type ChangeBeliefPayload struct {
	Mode           string `json:"mode"`                      // "deepen_practice" | "step_back" | "convert" | "disaffiliate"
	TargetReligion string `json:"target_religion,omitempty"` // canonical ReligionID when Mode == "convert"
}

type changeBeliefPlan struct {
	ActorID       kernel.EntityID
	Mode          string
	PrevReligion  modern.ReligionID
	NextReligion  modern.ReligionID
	NextObs       modern.ReligiosityLevel
	CheckParentFX bool
}

type changeBeliefHandler struct{ eng *Engine }

func (h *changeBeliefHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ChangeBeliefPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 16 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 16, Detail: "requires age 16+"}
	}
	if pc.CommandCooldowns != nil {
		if until := pc.CommandCooldowns["change_belief"]; until > state.Clock.Tick {
			return ActionPlan{}, &ActionBlockedError{
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: int(until - state.Clock.Tick),
				Detail:         "modern.err.belief_cooldown",
			}
		}
	}
	if modern.ExceedsPhysicalBWCeiling(pc.BandwidthUsed, pc.BandwidthCap, 2) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "exceeds physical mental bandwidth ceiling",
		}
	}

	cityDefID := ""
	if cEnt := state.Entities.Get(pc.ResidenceCityID); cEnt != nil {
		cityDefID = cEnt.DefID
	}
	modern.EnsurePersonReligion(state.Seed, actor.ID, &pc, cc.ISO3, cityDefID)
	curRel := modern.ReligionID(pc.ReligionID)
	curObs := modern.ReligiosityLevel(pc.Religiosity)
	nextRel := curRel
	var nextObs modern.ReligiosityLevel
	checkParentFX := false

	stepLevel := func(lvl modern.ReligiosityLevel, d int) (modern.ReligiosityLevel, bool) {
		order := []modern.ReligiosityLevel{
			modern.ReligiositySecular,
			modern.ReligiosityCultural,
			modern.ReligiosityObservant,
			modern.ReligiosityDevout,
		}
		idx := 0
		for i, v := range order {
			if v == lvl {
				idx = i
				break
			}
		}
		nidx := idx + d
		if nidx < 0 || nidx >= len(order) {
			return lvl, false
		}
		return order[nidx], true
	}

	switch p.Mode {
	case "deepen_practice":
		n, changed := stepLevel(curObs, 1)
		if curRel == modern.ReligionUnaffiliated && (n == modern.ReligiosityObservant || n == modern.ReligiosityDevout) {
			changed = false
		}
		if !changed {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "already at maximum observance"}
		}
		nextObs = n
	case "step_back":
		n, changed := stepLevel(curObs, -1)
		if !changed {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "already secular"}
		}
		nextObs = n
	case "convert":
		cand := modern.ReligionID(strings.TrimSpace(p.TargetReligion))
		if cand == "" || cand == modern.ReligionUnaffiliated || !slices.Contains(modern.AllCanonicalReligions(), cand) {
			return ActionPlan{}, fmt.Errorf("%w: invalid target religion %q", ErrInvalidCommand, p.TargetReligion)
		}
		if cand == curRel {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "already following this religion"}
		}
		nextRel = cand
		nextObs = modern.ReligiosityObservant
		if curObs == modern.ReligiositySecular {
			nextObs = modern.ReligiosityCultural
		}
		checkParentFX = curRel != nextRel
	case "disaffiliate":
		if curRel == modern.ReligionUnaffiliated && curObs == modern.ReligiositySecular {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "already secular"}
		}
		nextRel = modern.ReligionUnaffiliated
		nextObs = modern.ReligiositySecular
		checkParentFX = curRel != modern.ReligionUnaffiliated
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown change_belief mode %q", ErrInvalidCommand, p.Mode)
	}

	return ActionPlan{
		CommandType: CmdChangeBelief,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.cmd.change_belief", nil),
			Before:    string(curRel) + " / " + string(curObs),
			BeforeRef: textRefPtr("modern.religion."+string(curRel), nil),
			After:     string(nextRel) + " / " + string(nextObs),
			AfterRef:  textRefPtr("modern.religion."+string(nextRel), nil),
			Delta:     p.Mode,
			DeltaRef:  textRefPtr("modern.religiosity."+string(nextObs), nil),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: changeBeliefPlan{
			ActorID:       actor.ID,
			Mode:          p.Mode,
			PrevReligion:  curRel,
			NextReligion:  nextRel,
			NextObs:       nextObs,
			CheckParentFX: checkParentFX,
		},
	}, nil
}

func (h *changeBeliefHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(changeBeliefPlan)
	if !ok {
		return fmt.Errorf("%w: invalid change_belief plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: missing actor", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return fmt.Errorf("%w: missing PersonComponent", ErrInvalidCommand)
	}
	if pc.UpbringingReligionID == "" {
		pc.UpbringingReligionID = pc.ReligionID
	}
	pc.ReligionID = string(p.NextReligion)
	pc.Religiosity = string(p.NextObs)
	if pc.CommandCooldowns == nil {
		pc.CommandCooldowns = make(map[string]kernel.Tick)
	}
	pc.CommandCooldowns["change_belief"] = ws.Clock.Tick + 12

	var devoutParentID kernel.EntityID
	if p.CheckParentFX {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
			rel := ws.Graph.Get(edge.ID)
			if rel == nil {
				continue
			}
			pEnt := ws.Entities.Get(edge.OtherEnd(actor.ID))
			if pEnt == nil || !pEnt.Alive {
				continue
			}
			ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson)
			if !okP || ppc.ReligionID == string(p.NextReligion) {
				continue
			}
			switch modern.ReligiosityLevel(ppc.Religiosity) {
			case modern.ReligiositySecular, modern.ReligiosityCultural:
				// Minimal kinship friction on conversion.
			case modern.ReligiosityObservant:
				rel.Strength = clampFloat(rel.Strength-4, 0, 100)
			case modern.ReligiosityDevout:
				rel.Strength = clampFloat(rel.Strength-10, 0, 100)
				if devoutParentID == 0 {
					devoutParentID = pEnt.ID
				}
			}
		}
	}

	if devoutParentID != 0 &&
		!slices.Contains(pc.FiredOneShotStorylets, modern.StoryletFamilyBeliefConversation) &&
		len(ws.PendingInterrupts) == 0 {
		pc.FiredOneShotStorylets = append(pc.FiredOneShotStorylets, modern.StoryletFamilyBeliefConversation)
		ws.StoryletCooldowns[modern.StoryletFamilyBeliefConversation] = ws.Clock.Tick + 1_000_000
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletFamilyBeliefConversation, ws.Clock.Tick),
			StoryletID: modern.StoryletFamilyBeliefConversation,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhasePlayer),
			EventSeq:   ws.NextEventSeq(),
			TargetID:   devoutParentID,
			Title:      kernel.NewTextRef("modern.story.family_belief.title", nil),
			Body:       kernel.NewTextRef("modern.story.family_belief.body", nil),
			Choices: []kernel.InterruptChoice{
				{ID: "explain_respectfully", Label: kernel.NewTextRef("modern.story.family_belief.choice_explain", nil)},
				{ID: "find_common_values", Label: kernel.NewTextRef("modern.story.family_belief.choice_common", nil)},
				{ID: "firm_boundary", Label: kernel.NewTextRef("modern.story.family_belief.choice_boundary", nil)},
			},
		})
	}

	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.belief_changed", map[string]kernel.ParamValue{
		"Belief": kernel.RefParam(kernel.NewTextRef("modern.religion."+pc.ReligionID, nil)),
	}), nil)
	return nil
}

// --- 6. CmdChurchTaxOptOut ---

type churchTaxOptOutPlan struct {
	ActorID    kernel.EntityID
	Currency   kernel.ResourceID
	TreasuryID kernel.EntityID
	DepthUSD   kernel.Amount
	Fee        kernel.Amount
}

type churchTaxOptOutHandler struct{ eng *Engine }

func (h *churchTaxOptOutHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 16 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 16,
			Detail: "available from age 16",
		}
	}
	taxCC := cc
	if taxEnt := state.Entities.Get(pc.TaxResidencyCountryID); taxEnt != nil {
		if tcc, okT, _ := kernel.GetComponent[modern.CountryComponent](taxEnt, h.eng.Components, modern.CompCountry); okT && tcc.ISO3 != "" {
			taxCC = tcc
		}
	}
	cityDefID := ""
	if cEnt := state.Entities.Get(pc.ResidenceCityID); cEnt != nil {
		cityDefID = cEnt.DefID
	}
	sampleTax := modern.ComputeMonthlyChurchTax(taxCC.ISO3, cityDefID, modern.ReligionID(pc.ReligionID), pc.ChurchTaxOptOut, 1_000_000, 200_000)
	if sampleTax <= 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "modern.err.church_tax_not_applicable",
		}
	}
	fx := state.Ledger.FXRates[taxCC.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	var fee kernel.Amount
	if prof, okP := modern.CountryReligionProfileFor(taxCC.ISO3); okP && prof.ChurchTax != nil && prof.ChurchTax.ExitFeeUSD > 0 {
		fee = kernel.Amount(math.Round(float64(prof.ChurchTax.ExitFeeUSD) * fx))
	} else {
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, taxCC.CPIIndex, state.RedenomFactor[taxCC.Currency])
		fee, _ = kernel.MulDiv(scaledWage, 50, 10_000)
	}
	if fee > 0 && !canAffordWithAutoFX(state, actor.ID, taxCC.Currency, taxCC.Currency, fee) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: fee,
			RequiredCcy:   taxCC.Currency,
			Detail:        "insufficient funds for church registry opt-out fee",
		}
	}
	balB := state.Ledger.Balance(actor.ID, taxCC.Currency)
	return ActionPlan{
		CommandType: CmdChurchTaxOptOut,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.cmd.church_tax_opt_out", nil),
				Before: "Active",
				After:  "Opted Out",
				Delta:  "0% Tax",
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(taxCC.Currency))}),
				Before: h.eng.FormatDisplayMoney(balB, taxCC.Currency),
				After:  h.eng.FormatDisplayMoney(balB-fee, taxCC.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(fee, taxCC.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: churchTaxOptOutPlan{
			ActorID:    actor.ID,
			Currency:   taxCC.Currency,
			TreasuryID: taxCC.TreasuryID,
			DepthUSD:   city.MonthlyDepthUSD,
			Fee:        fee,
		},
	}, nil
}

func (h *churchTaxOptOutHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(churchTaxOptOutPlan)
	if !ok {
		return fmt.Errorf("%w: invalid church_tax_opt_out plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.Fee > 0 && p.TreasuryID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.Fee, depth, "tax:church_opt_out"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: missing actor", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return fmt.Errorf("%w: missing PersonComponent", ErrInvalidCommand)
	}
	pc.ChurchTaxOptOut = true
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.church_tax_opt_out", nil), nil)
	return nil
}

// --- 6b. CmdSetPronounPolicy ---

// SetPronounPolicyPayload configures whether retroactive Chronicle/Book lines
// render using the actor's current identity pronouns or historical per-tick identity.
type SetPronounPolicyPayload struct {
	Policy string `json:"policy"` // "current" | "historical"
}

type setPronounPolicyPlan struct {
	ActorID kernel.EntityID
	Policy  string
}

type setPronounPolicyHandler struct{ eng *Engine }

func normalizePronounPolicyValue(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "current":
		return "current", true
	case "historical":
		return "historical", true
	default:
		return "", false
	}
}

func pronounPolicyLabelRef(policy string) *kernel.TextRef {
	if policy == "historical" {
		return textRefPtr("modern.preview.historical_per_tick", nil)
	}
	return textRefPtr("modern.preview.current_identity", nil)
}

func (h *setPronounPolicyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetPronounPolicyPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	next, ok := normalizePronounPolicyValue(p.Policy)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: invalid pronoun policy %q", ErrInvalidCommand, p.Policy)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	cur := "current"
	if pc.PronounPolicy == "historical" {
		cur = "historical"
	}
	return ActionPlan{
		CommandType: CmdSetPronounPolicy,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.cmd.set_pronoun_policy", nil),
			Before:    cur,
			BeforeRef: pronounPolicyLabelRef(cur),
			After:     next,
			AfterRef:  pronounPolicyLabelRef(next),
			Delta:     next,
			DeltaRef:  pronounPolicyLabelRef(next),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setPronounPolicyPlan{
			ActorID: actor.ID,
			Policy:  next,
		},
	}, nil
}

func (h *setPronounPolicyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setPronounPolicyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_pronoun_policy plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: missing actor", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return fmt.Errorf("%w: missing PersonComponent", ErrInvalidCommand)
	}
	pc.PronounPolicy = p.Policy
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- 7. v0.13.1 Identity, Belief & Law Exposure Storylet Resolvers ---

func (e *Engine) resolveV0131IdentityStoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return
	}

	setPartnerTag := func(targetID kernel.EntityID, enableDiscreet bool) {
		for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
			for _, edge := range ws.Graph.FindBetween(actor.ID, targetID, kind) {
				if r := ws.Graph.Get(edge); r != nil {
					tags := make([]string, 0, len(r.Tags)+1)
					for _, t := range r.Tags {
						if t == "discreet_mode" || t == "discreet_opt_out" {
							continue
						}
						tags = append(tags, t)
					}
					if enableDiscreet {
						tags = append(tags, "discreet_mode")
					} else {
						tags = append(tags, "discreet_opt_out")
					}
					r.Tags = tags
				}
			}
		}
	}

	switch intr.StoryletID {
	case modern.StoryletBeliefWorldviewCrossroads:
		switch choiceID {
		case "affirm_upbringing":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2, 0, 100)
			if pc.UpbringingReligionID != "" && pc.UpbringingReligionID != string(modern.ReligionUnaffiliated) {
				pc.ReligionID = pc.UpbringingReligionID
				if pc.Religiosity == string(modern.ReligiositySecular) || pc.Religiosity == string(modern.ReligiosityCultural) {
					pc.Religiosity = string(modern.ReligiosityObservant)
				}
			}
		case "reflect_cultural":
			pc.Religiosity = string(modern.ReligiosityCultural)
		default: // step_back_secular
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+1, 0, 100)
			pc.ReligionID = string(modern.ReligionUnaffiliated)
			pc.Religiosity = string(modern.ReligiositySecular)
		}
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)

	case modern.StoryletFamilyBeliefConversation:
		var parentRel *kernel.Relation
		if intr.TargetID != 0 {
			if ids := ws.Graph.FindBetween(actor.ID, intr.TargetID, kernel.RelParent); len(ids) > 0 {
				parentRel = ws.Graph.Get(ids[0])
			}
		}
		switch choiceID {
		case "explain_respectfully":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+1, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+1, -100, 100)
			if parentRel != nil {
				parentRel.Strength = clampFloat(parentRel.Strength+4, 0, 100)
			}
		case "find_common_values":
			if parentRel != nil {
				parentRel.Strength = clampFloat(parentRel.Strength+2, 0, 100)
			}
		default: // firm_boundary
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
		}

	case modern.StoryletRomanceInterfaithMarriage:
		var spouseRel *kernel.Relation
		for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
			if ids := ws.Graph.FindBetween(actor.ID, intr.TargetID, kind); len(ids) > 0 {
				spouseRel = ws.Graph.Get(ids[0])
				break
			}
		}
		switch choiceID {
		case "voluntary_conversion":
			if spEnt := ws.Entities.Get(intr.TargetID); spEnt != nil {
				if spc, okS, _ := kernel.GetComponent[modern.PersonComponent](spEnt, e.Components, modern.CompPerson); okS && spc.ReligionID != "" {
					pc.ReligionID = spc.ReligionID
					if pc.Religiosity == string(modern.ReligiositySecular) {
						pc.Religiosity = string(modern.ReligiosityCultural)
					}
					_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
				}
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-1, 0, 100)
			if spouseRel != nil {
				if spouseRel.Meta == nil {
					spouseRel.Meta = make(map[string]float64)
				}
				spouseRel.Meta[modern.MetaStrain] = clampFloat(spouseRel.Meta[modern.MetaStrain]-4, 0, 100)
			}
		case "agree_upbringing":
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+1, -100, 100)
			if spouseRel != nil {
				if spouseRel.Meta == nil {
					spouseRel.Meta = make(map[string]float64)
				}
				spouseRel.Meta[modern.MetaStrain] = clampFloat(spouseRel.Meta[modern.MetaStrain]-2, 0, 100)
			}
		default: // mutual_respect
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+1, 0, 100)
			if cc.ISO3 == "ISR" || cc.ISO3 == "LBN" {
				scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
				if fee, err := kernel.MulDiv(scaledWage, 1500, 10_000); err == nil && fee > 0 && cc.TreasuryID != 0 {
					if ws.Ledger.Balance(actor.ID, cc.Currency) >= fee {
						_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.TreasuryID, cc.Currency, cc.Currency, fee, max(city.MonthlyDepthUSD, 1_000_000_000), "legal:civil_interfaith_reg")
					}
				}
			}
		}

	case modern.StoryletIdentityExpressionCitation:
		pc.DocumentedStatePersecution = true
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		switch choiceID {
		case "deescalate_discreet":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-2, -100, 100)
			if intr.TargetID != 0 {
				setPartnerTag(intr.TargetID, true)
			}
		case "pay_fine_quietly":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-4, -100, 100)
			fineBps := int64(5000)
			if fine, err := kernel.MulDiv(scaledWage, fineBps, 10_000); err == nil && fine > 0 && cc.TreasuryID != 0 && ws.Ledger.Balance(actor.ID, cc.Currency) >= fine {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.TreasuryID, cc.Currency, cc.Currency, fine, max(city.MonthlyDepthUSD, 1_000_000_000), "legal:expression_citation")
			}
		default: // record_citation
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-6, -100, 100)
			if fine, err := kernel.MulDiv(scaledWage, 8000, 10_000); err == nil && fine > 0 && cc.TreasuryID != 0 && ws.Ledger.Balance(actor.ID, cc.Currency) >= fine {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.TreasuryID, cc.Currency, cc.Currency, fine, max(city.MonthlyDepthUSD, 1_000_000_000), "legal:expression_citation")
			}
		}
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)

	case modern.StoryletIdentityPoliceInvestigationWarn:
		pc.DocumentedStatePersecution = true
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		switch choiceID {
		case "emergency_flight_asylum":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+8, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-4, -100, 100)
			if cost, err := kernel.MulDiv(scaledWage, 1500, 10_000); err == nil && cost > 0 && cc.HouseholdPoolID != 0 && ws.Ledger.Balance(actor.ID, cc.Currency) >= cost {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, cost, max(city.MonthlyDepthUSD, 1_000_000_000), "asylum:emergency_flight")
			}
			if intr.TargetID != 0 {
				setPartnerTag(intr.TargetID, true)
			}
		case "settle_return_discreet":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+12, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-5, -100, 100)
			if intr.TargetID != 0 {
				setPartnerTag(intr.TargetID, true)
			}
		default: // contest_inquiry
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+16, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-10, -100, 100)
		}
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
	}
}
