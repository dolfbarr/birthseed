package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
)

const (
	CmdSetSocialPriority    = "set_social_priority"
	CmdSetContactPin        = "set_contact_pin"
	CmdNetworkGive          = "network_give"
	CmdAskRecommendation    = "ask_recommendation"
	CmdRequestIntro         = "request_intro"
	CmdPitchInvestor        = "pitch_investor"
	CmdEnrollApprenticeship = "enroll_apprenticeship"
)

func registerV0130NetworkingCommands(e *Engine) {
	e.RegisterCommand(CmdSetSocialPriority, &setSocialPriorityHandler{eng: e})
	e.RegisterCommand(CmdSetContactPin, &setContactPinHandler{eng: e})
	e.RegisterCommand(CmdNetworkGive, &networkGiveHandler{eng: e})
	e.RegisterCommand(CmdAskRecommendation, &askRecommendationHandler{eng: e})
	e.RegisterCommand(CmdRequestIntro, &requestIntroHandler{eng: e})
	e.RegisterCommand(CmdPitchInvestor, &pitchInvestorHandler{eng: e})
	e.RegisterCommand(CmdEnrollApprenticeship, &enrollApprenticeshipHandler{eng: e})
}

var v130AllOutgoingRelKinds = []string{
	kernel.RelSpouse, kernel.RelPartner, kernel.RelParent, kernel.RelSibling, kernel.RelGrandparent,
	kernel.RelGrandchild, kernel.RelAuntUncle, kernel.RelNieceNephew, kernel.RelCousin, kernel.RelInLaw,
	kernel.RelChild, kernel.RelFriend, kernel.RelAcquaintance,
	kernel.RelTeacher, kernel.RelCoach, kernel.RelProfessor, kernel.RelBoss, kernel.RelColleague,
	kernel.RelMentor, kernel.RelProtege, kernel.RelRival, kernel.RelInvestor, kernel.RelClient,
	kernel.RelServicePro, kernel.RelGuardian, kernel.RelExPartner, kernel.RelExSpouse,
	kernel.RelPeer, kernel.RelFling, kernel.RelAppMatch,
}

func findAnyLivingOutgoingRel(ws *kernel.WorldState, actorID, targetID kernel.EntityID) *kernel.Relation {
	if ws == nil || actorID == 0 || targetID == 0 {
		return nil
	}
	target := ws.Entities.Get(targetID)
	if target == nil || !target.Alive || target.Kind != kernel.KindPerson {
		return nil
	}
	for _, kind := range v130AllOutgoingRelKinds {
		if ids := ws.Graph.FindBetween(actorID, targetID, kind); len(ids) > 0 {
			if rel := ws.Graph.Get(ids[0]); rel != nil {
				return rel
			}
		}
	}
	return nil
}

func hasLivingPartnerInState(ws *kernel.WorldState, pid kernel.EntityID) bool {
	for _, kind := range []string{kernel.RelSpouse, kernel.RelPartner} {
		for _, e := range ws.Graph.Outgoing(pid, kind) {
			st := modern.RelationStage(e)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp {
				continue
			}
			if other := ws.Entities.Get(e.OtherEnd(pid)); other != nil && other.Alive {
				return true
			}
		}
	}
	return false
}

func logOddsToWireDTO(res modern.LogOddsResult, eng *Engine, lang string) *wire.OddsBreakdownDTO {
	factors := make([]wire.OddsFactorDTO, 0, len(res.Factors))
	for _, f := range res.Factors {
		factors = append(factors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{
				Key:  f.LabelKey,
				Text: eng.RenderTextRef(lang, kernel.NewTextRef(f.LabelKey, nil)),
			},
			Delta: f.Delta,
		})
	}
	return &wire.OddsBreakdownDTO{
		BaseRate:      res.BaseRate,
		Factors:       factors,
		FinalOdds:     res.FinalOdds,
		Deterministic: false,
	}
}

// --- 1. CmdSetSocialPriority (0 months) ---

type SetSocialPriorityPayload struct {
	Circle   string `json:"circle"`
	Priority string `json:"priority"`
}

type setSocialPriorityPlan struct {
	ActorID  kernel.EntityID
	Circle   string
	Priority string
}

type setSocialPriorityHandler struct{ eng *Engine }

func (h *setSocialPriorityHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetSocialPriorityPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if !slices.Contains(modern.AllCircles, p.Circle) {
		return ActionPlan{}, fmt.Errorf("%w: unknown social circle %q", ErrInvalidCommand, p.Circle)
	}
	switch p.Priority {
	case modern.PrioOff, modern.PrioLow, modern.PrioNorm, modern.PrioHigh:
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown priority tier %q", ErrInvalidCommand, p.Priority)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: "available from age 18",
		}
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)
	hasPartner := hasLivingPartnerInState(state, actor.ID)
	curCircleBW, vipBW, _ := modern.ComputeSocialCirclesBW(soc, pc.AgeYears, hasPartner)
	nextPrios := modern.NormalizeCirclePriorities(soc.CirclePriorities, hasPartner)
	nextPrios[p.Circle] = p.Priority
	nextSoc := soc
	nextSoc.CirclePriorities = nextPrios
	nextCircleBW, _, _ := modern.ComputeSocialCirclesBW(nextSoc, pc.AgeYears, hasPartner)

	beforeTotal := curCircleBW + vipBW
	afterTotal := nextCircleBW + vipBW
	diff := afterTotal - beforeTotal
	return ActionPlan{
		CommandType: CmdSetSocialPriority,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.social_circles", nil),
			Before:    fmt.Sprintf("%d Load", beforeTotal),
			BeforeRef: textRefPtr("modern.preview.bw_val", map[string]kernel.ParamValue{"BW": kernel.IntParam(int64(beforeTotal))}),
			After:     fmt.Sprintf("%d Load", afterTotal),
			AfterRef:  textRefPtr("modern.preview.bw_val", map[string]kernel.ParamValue{"BW": kernel.IntParam(int64(afterTotal))}),
			Delta:     fmt.Sprintf("%+d Load", diff),
			DeltaRef:  textRefPtr("modern.preview.bw_signed", map[string]kernel.ParamValue{"BW": kernel.StrParam(fmt.Sprintf("%+d", diff))}),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setSocialPriorityPlan{
			ActorID:  actor.ID,
			Circle:   p.Circle,
			Priority: p.Priority,
		},
	}, nil
}

func (h *setSocialPriorityHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setSocialPriorityPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_social_priority plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	soc.CirclePriorities = modern.NormalizeCirclePriorities(soc.CirclePriorities, hasLivingPartnerInState(ws, actor.ID))
	soc.CirclePriorities[p.Circle] = p.Priority
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
		return err
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.social_circles_updated", map[string]kernel.ParamValue{
		"Circle":   kernel.RefParam(kernel.NewTextRef("modern.circle."+p.Circle, nil)),
		"Priority": kernel.RefParam(kernel.NewTextRef("modern.circle.prio."+p.Priority, nil)),
	}), nil)
	return nil
}

// --- 2. CmdSetContactPin (0 months) ---

type SetContactPinPayload struct {
	TargetID kernel.EntityID `json:"target_id"`
	Pin      string          `json:"pin"` // "pin_high" | "pin_normal" | "pin_low"
}

type setContactPinPlan struct {
	ActorID  kernel.EntityID
	TargetID kernel.EntityID
	Pin      string
}

type setContactPinHandler struct{ eng *Engine }

func (h *setContactPinHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetContactPinPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	switch p.Pin {
	case modern.PinHigh, modern.PinNormal, modern.PinLow:
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown pin level %q", ErrInvalidCommand, p.Pin)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: "available from age 18",
		}
	}
	rel := findAnyLivingOutgoingRel(state, actor.ID, p.TargetID)
	if rel == nil {
		return ActionPlan{}, fmt.Errorf("%w: no living contact edge for %d", ErrInvalidCommand, p.TargetID)
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)
	curPin := modern.PinNormal
	if soc.ContactPins != nil {
		curPin = modern.NormalizePinLevel(soc.ContactPins[p.TargetID])
	}
	hasPartner := hasLivingPartnerInState(state, actor.ID)
	_, curVIPBW, curVIPCount := modern.ComputeSocialCirclesBW(soc, pc.AgeYears, hasPartner)
	if p.Pin == modern.PinHigh && curPin != modern.PinHigh && curVIPCount >= modern.MaxVIPPins {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "VIP 3/3 limit",
			PrereqTextRU: "Лимит VIP 3/3",
			Detail:       "vip_pin_cap",
		}
	}
	nextPins := make(map[kernel.EntityID]string, len(soc.ContactPins)+1)
	for k, v := range soc.ContactPins {
		nextPins[k] = v
	}
	if p.Pin == modern.PinNormal {
		delete(nextPins, p.TargetID)
	} else {
		nextPins[p.TargetID] = p.Pin
	}
	nextSoc := soc
	nextSoc.ContactPins = nextPins
	_, nextVIPBW, _ := modern.ComputeSocialCirclesBW(nextSoc, pc.AgeYears, hasPartner)

	return ActionPlan{
		CommandType: CmdSetContactPin,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.contact_pin", nil),
			Before:    h.eng.RenderTextRef("en", kernel.NewTextRef("modern.pin."+curPin, nil)),
			BeforeRef: textRefPtr("modern.pin."+curPin, nil),
			After:     h.eng.RenderTextRef("en", kernel.NewTextRef("modern.pin."+p.Pin, nil)),
			AfterRef:  textRefPtr("modern.pin."+p.Pin, nil),
			Delta:     fmt.Sprintf("%+d Load", nextVIPBW-curVIPBW),
			DeltaRef:  textRefPtr("modern.preview.bw_signed", map[string]kernel.ParamValue{"BW": kernel.StrParam(fmt.Sprintf("%+d", nextVIPBW-curVIPBW))}),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setContactPinPlan{
			ActorID:  actor.ID,
			TargetID: p.TargetID,
			Pin:      p.Pin,
		},
	}, nil
}

func (h *setContactPinHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setContactPinPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_contact_pin plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	if soc.ContactPins == nil {
		soc.ContactPins = make(map[kernel.EntityID]string)
	}
	if p.Pin == modern.PinNormal {
		delete(soc.ContactPins, p.TargetID)
	} else {
		soc.ContactPins[p.TargetID] = p.Pin
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
		return err
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.contact_pinned", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(p.TargetID),
	}), nil)
	return nil
}

// --- 3. CmdNetworkGive (1 month) ---

type NetworkGivePayload struct {
	TargetID kernel.EntityID `json:"target_id"`
	Kind     string          `json:"kind"` // help_project | write_reference | offer_intro | mentor_guidance | gift_support
}

type networkGivePlan struct {
	ActorID    kernel.EntityID
	TargetID   kernel.EntityID
	RelID      kernel.RelationID
	Kind       string
	Currency   kernel.ResourceID
	CostLocal  kernel.Amount
	DepthUSD   kernel.Amount
	TrustDelta float64
	FavorDelta float64
	StressDiff float64
}

type networkGiveHandler struct{ eng *Engine }

func (h *networkGiveHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p NetworkGivePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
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
	rel := findAnyLivingOutgoingRel(state, actor.ID, p.TargetID)
	if rel == nil {
		return ActionPlan{}, fmt.Errorf("%w: invalid contact %d", ErrInvalidCommand, p.TargetID)
	}

	var cdKey string
	var cdLen int
	var trustDelta, favorDelta, stressDiff float64
	var costLocal kernel.Amount

	switch p.Kind {
	case modern.GiveHelpProject:
		tEnt := state.Entities.Get(p.TargetID)
		if tEnt == nil || !tEnt.Alive {
			return ActionPlan{}, fmt.Errorf("%w: invalid contact %d", ErrInvalidCommand, p.TargetID)
		}
		tPC, _, _ := kernel.GetComponent[modern.PersonComponent](tEnt, h.eng.Components, modern.CompPerson)
		tCar, _, _ := kernel.GetComponent[modern.CareerComponent](tEnt, h.eng.Components, modern.CompCareer)
		tOwnsBiz := h.eng.actorOwnsBusiness(state, tEnt.ID)
		if !modern.IsEligibleProjectAssistTarget(rel, tPC, tCar, tOwnsBiz) {
			return ActionPlan{}, &ActionBlockedError{
				Code:   ErrorCode("modern.err.v322_project_assist_ineligible"),
				Status: wire.ActionStatusPrereq,
			}
		}
		cdKey = fmt.Sprintf("network_give:%d", p.TargetID)
		cdLen = 3
		trustDelta, favorDelta, stressDiff = 6, 1.5, 3
	case modern.GiveWriteReference:
		cdKey = fmt.Sprintf("network_give:%d", p.TargetID)
		cdLen = 3
		trustDelta, favorDelta, stressDiff = 5, 1.2, 2
	case modern.GiveOfferIntro:
		cdKey = fmt.Sprintf("network_give:%d", p.TargetID)
		cdLen = 3
		trustDelta, favorDelta, stressDiff = 7, 1.8, 2
	case modern.GiveMentorGuidance:
		cdKey = fmt.Sprintf("network_give:%d", p.TargetID)
		cdLen = 3
		trustDelta, favorDelta, stressDiff = 8, 2.0, 3
	case modern.GiveGiftSupport:
		if pc.AgeYears < 18 {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusAgeLocked,
				MinAge: 18,
				Detail: "available from age 18",
			}
		}
		if !modern.CanGiveGiftToRelation(rel) {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Anti-bribery rule",
				PrereqTextRU: "Антикоррупция",
				Detail:       "bribery_blocked",
			}
		}
		cdKey = fmt.Sprintf("gift_support:%d", p.TargetID)
		cdLen = 6
		costLocal = h.eng.giftSupportCost(state, city, cc)
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: costLocal,
				RequiredCcy:   cc.Currency,
				Detail:        fmt.Sprintf("insufficient funds for gift_support (%s required)", h.eng.FormatDisplayMoney(costLocal, cc.Currency)),
			}
		}
		trustDelta, favorDelta, stressDiff = 10, 1.0, 0
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown network_give kind %q", ErrInvalidCommand, p.Kind)
	}

	if pc.CommandCooldowns != nil {
		if until := pc.CommandCooldowns[cdKey]; state.Clock.Tick < until {
			left := int(until - state.Clock.Tick)
			return ActionPlan{}, &ActionBlockedError{
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: left,
				Detail:         fmt.Sprintf("%s cooldown active (%dm remaining)", cdKey, left),
			}
		}
	}
	_ = cdLen

	curFavor := 0.0
	if rel.Meta != nil {
		curFavor = rel.Meta[modern.MetaFavor]
	}
	nextFavor := clampFloat(curFavor+favorDelta, -10, 10)
	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.trust", nil),
			Before: fmt.Sprintf("%.0f%%", rel.Strength),
			After:  fmt.Sprintf("%.0f%%", clampFloat(rel.Strength+trustDelta, 0, 100)),
			Delta:  fmt.Sprintf("+%.0f%%", trustDelta),
		},
		{
			Label:  kernel.NewTextRef("modern.delta.favor", nil),
			Before: fmt.Sprintf("%+.1f", curFavor),
			After:  fmt.Sprintf("%+.1f", nextFavor),
			Delta:  fmt.Sprintf("%+.1f", nextFavor-curFavor),
		},
	}
	if costLocal > 0 {
		balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore-costLocal, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
		})
	}
	return ActionPlan{
		CommandType:      CmdNetworkGive,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: networkGivePlan{
			ActorID:    actor.ID,
			TargetID:   p.TargetID,
			RelID:      rel.ID,
			Kind:       p.Kind,
			Currency:   cc.Currency,
			CostLocal:  costLocal,
			DepthUSD:   city.MonthlyDepthUSD,
			TrustDelta: trustDelta,
			FavorDelta: favorDelta,
			StressDiff: stressDiff,
		},
	}, nil
}

func (h *networkGiveHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(networkGivePlan)
	if !ok {
		return fmt.Errorf("%w: invalid network_give plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	if p.CostLocal > 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TargetID, p.Currency, p.Currency, p.CostLocal, depth, "social:gift"); err != nil {
			return err
		}
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+p.StressDiff, 0, 100)
	if pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); hasPC {
		if pc.CommandCooldowns == nil {
			pc.CommandCooldowns = make(map[string]kernel.Tick)
		}
		if p.Kind == modern.GiveGiftSupport {
			pc.CommandCooldowns[fmt.Sprintf("gift_support:%d", p.TargetID)] = ws.Clock.Tick + 6
		} else {
			pc.CommandCooldowns[fmt.Sprintf("network_give:%d", p.TargetID)] = ws.Clock.Tick + 3
		}
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	}
	if rel := ws.Graph.Get(p.RelID); rel != nil {
		rel.Strength = clampFloat(rel.Strength+p.TrustDelta, 0, 100)
		if rel.Meta == nil {
			rel.Meta = make(map[string]float64)
		}
		rel.Meta[modern.MetaFavor] = clampFloat(rel.Meta[modern.MetaFavor]+p.FavorDelta, -10, 10)
		rel.Meta[modern.MetaLastActionTick] = float64(ws.Clock.Tick)
		rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.network_give", map[string]kernel.ParamValue{
		"Kind":   kernel.RefParam(kernel.NewTextRef("modern.give."+p.Kind, nil)),
		"Target": kernel.EntityParam(p.TargetID),
	}), nil)
	return nil
}

// --- 4. CmdAskRecommendation (1 month) ---

type AskRecommendationPayload struct {
	TargetID kernel.EntityID `json:"target_id"`
	Category string          `json:"category"` // undergrad | grad_phd | career
}

type askRecommendationPlan struct {
	ActorID      kernel.EntityID
	TargetID     kernel.EntityID
	RelID        kernel.RelationID
	Category     string
	IssuerKind   string
	IssuerInf    float64
	OddsLogDelta float64
	ScholarPt    float64
	OfferBumpPct float64
	FinalOdds    float64
}

type askRecommendationHandler struct{ eng *Engine }

func (h *askRecommendationHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AskRecommendationPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	switch p.Category {
	case modern.LetterUndergrad, modern.LetterGradPhD, modern.LetterCareer:
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown recommendation category %q", ErrInvalidCommand, p.Category)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 16 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 16, Detail: "available from age 16"}
	}
	rel := findAnyLivingOutgoingRel(state, actor.ID, p.TargetID)
	if rel == nil {
		return ActionPlan{}, fmt.Errorf("%w: invalid contact %d", ErrInvalidCommand, p.TargetID)
	}
	switch rel.Kind {
	case kernel.RelTeacher, kernel.RelCoach, kernel.RelProfessor, kernel.RelBoss, kernel.RelMentor:
	default:
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusPrereq,
			PrereqKey: "modern.prereq.mentor_or_boss",
			Detail:    "not_eligible_broker",
		}
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)
	for _, ltr := range soc.ActiveLetters {
		if ltr.Category == p.Category && ltr.ExpiresAt > state.Clock.Tick {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Active letter exists",
				PrereqTextRU: "Письмо уже активно",
				Detail:       "letter_exists",
			}
		}
	}
	favor := 0.0
	inf := 0.45
	if rel.Meta != nil {
		favor = rel.Meta[modern.MetaFavor]
		if rel.Meta[modern.MetaInfluence] > 0 {
			inf = rel.Meta[modern.MetaInfluence]
		}
	}
	if favor < 0.5 || rel.Strength < 60 {
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusPrereq,
			PrereqKey: "modern.prereq.trust_60_favors_05",
			Detail:    "favor_too_low",
		}
	}

	edu := actor.BaseStats["core:stat:education"]
	merit := math.Max(0, (edu-50)/50.0)
	scandal := pc.LegalStatus == modern.LegalStatusIncarcerated || pc.LegalStatus == modern.LegalStatusIndicted
	oddsRes := modern.ComputeRecommendationIssueOdds(rel.Strength, favor, merit, modern.CharismaOddsBias(pc.Innate, pc.CongenitalTraits), scandal)

	logDelta := clampFloat(0.25+inf*0.35, 0.25, 0.65)
	scholPt := clampFloat(0.05+inf*0.10, 0.05, 0.15)
	offerBump := clampFloat(math.Round(3.0+inf*3.0), 3.0, 6.0)

	return ActionPlan{
		CommandType: CmdAskRecommendation,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.favor", nil),
			Before: fmt.Sprintf("%+.1f", favor),
			After:  fmt.Sprintf("%+.1f", clampFloat(favor-1.5, -10, 10)),
			Delta:  "-1.5",
		}},
		Odds: logOddsToWireDTO(oddsRes, h.eng, "en"),
		OnSuccess: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.letter."+p.Category, nil),
			Before:   "0",
			After:    "12m valid",
			AfterRef: textRefPtr("modern.preview.valid_12m", nil),
			Delta:    "+1 letter",
			DeltaRef: textRefPtr("modern.preview.plus_1_letter", nil),
		}},
		InternalData: askRecommendationPlan{
			ActorID:      actor.ID,
			TargetID:     p.TargetID,
			RelID:        rel.ID,
			Category:     p.Category,
			IssuerKind:   rel.Kind,
			IssuerInf:    inf,
			OddsLogDelta: logDelta,
			ScholarPt:    scholPt,
			OfferBumpPct: offerBump,
			FinalOdds:    oddsRes.FinalOdds,
		},
	}, nil
}

func (h *askRecommendationHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(askRecommendationPlan)
	if !ok {
		return fmt.Errorf("%w: invalid ask_recommendation plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	if rel := ws.Graph.Get(p.RelID); rel != nil {
		if rel.Meta == nil {
			rel.Meta = make(map[string]float64)
		}
		rel.Meta[modern.MetaFavor] = clampFloat(rel.Meta[modern.MetaFavor]-1.5, -10, 10)
		rel.Meta[modern.MetaLastActionTick] = float64(ws.Clock.Tick)
	}
	if ws.RNG.Float64() >= p.FinalOdds {
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.letter_declined", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(p.TargetID),
		}), nil)
		return nil
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	soc.ActiveLetters = append(soc.ActiveLetters, modern.RecommendationLetter{
		ID:            fmt.Sprintf("ltr_%s_%d_%d", p.Category, p.TargetID, ws.Clock.Tick),
		Category:      p.Category,
		IssuerID:      p.TargetID,
		IssuerKind:    p.IssuerKind,
		IssuerInf:     p.IssuerInf,
		OddsLogDelta:  p.OddsLogDelta,
		ScholarshipPt: p.ScholarPt,
		OfferBumpPct:  p.OfferBumpPct,
		BypassScreen:  p.Category == modern.LetterCareer,
		IssuedAt:      ws.Clock.Tick,
		ExpiresAt:     ws.Clock.Tick + 12,
	})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
		return err
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.letter_issued", map[string]kernel.ParamValue{
		"Category": kernel.RefParam(kernel.NewTextRef("modern.letter."+p.Category, nil)),
		"Target":   kernel.EntityParam(p.TargetID),
	}), nil)
	return nil
}

// --- 5. CmdRequestIntro (1 month) ---

type RequestIntroPayload struct {
	BrokerID   kernel.EntityID `json:"broker_id"`
	TargetKind string          `json:"target_kind,omitempty"` // mentor | investor | client | boss
}

type requestIntroPlan struct {
	ActorID    kernel.EntityID
	BrokerID   kernel.EntityID
	RelID      kernel.RelationID
	TargetKind string
	BrokerInf  float64
	CityID     kernel.EntityID
	CountryID  kernel.EntityID
	ISO3       string
	CityTier   int
	FinalOdds  float64
}

type requestIntroHandler struct{ eng *Engine }

func (h *requestIntroHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RequestIntroPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	targetKind := p.TargetKind
	if targetKind == "" {
		targetKind = kernel.RelMentor
	}
	switch targetKind {
	case kernel.RelMentor, kernel.RelInvestor, kernel.RelClient, kernel.RelBoss:
	default:
		return ActionPlan{}, fmt.Errorf("%w: invalid intro target_kind %q", ErrInvalidCommand, targetKind)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
	}
	rel := findAnyLivingOutgoingRel(state, actor.ID, p.BrokerID)
	if rel == nil {
		return ActionPlan{}, fmt.Errorf("%w: invalid broker %d", ErrInvalidCommand, p.BrokerID)
	}
	switch rel.Kind {
	case kernel.RelProfessor, kernel.RelBoss, kernel.RelMentor, kernel.RelColleague, kernel.RelInvestor, kernel.RelClient, kernel.RelFriend:
	default:
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Eligible broker",
			PrereqTextRU: "Подходящий посредник",
			Detail:       "not_eligible_broker",
		}
	}
	favor := 0.0
	inf := 0.45
	if rel.Meta != nil {
		favor = rel.Meta[modern.MetaFavor]
		if rel.Meta[modern.MetaInfluence] > 0 {
			inf = rel.Meta[modern.MetaInfluence]
		}
	}
	if rel.Strength < 65 || favor < 1.5 {
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusPrereq,
			PrereqKey: "modern.prereq.trust_65_favors_15",
			Detail:    "favor_too_low",
		}
	}
	if modern.CountNonFamilyLivingContacts(state, actor.ID) >= modern.MaxNonFamilyLivingContacts {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Contact cap 28",
			PrereqTextRU: "Лимит контактов 28",
			Detail:       "contact_cap_reached",
		}
	}

	fxRate := state.Ledger.FXRates[cc.Currency]
	if fxRate <= 0 {
		fxRate = 1.0
	}
	_, cityTier := modern.ComputeCityHubScore(city, fxRate, false)
	rep := actor.BaseStats["core:stat:reputation"]
	cred := clampFloat((actor.BaseStats["core:stat:education"]-50)/50.0, 0, 1)
	oddsRes := modern.ComputeWarmIntroOdds(rel.Strength, favor, rep, modern.CharismaOddsBias(pc.Innate, pc.CongenitalTraits), cred)

	return ActionPlan{
		CommandType: CmdRequestIntro,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.favor", nil),
			Before: fmt.Sprintf("%+.1f", favor),
			After:  fmt.Sprintf("%+.1f", clampFloat(favor-2.0, -10, 10)),
			Delta:  "-2.0",
		}},
		Odds: logOddsToWireDTO(oddsRes, h.eng, "en"),
		OnSuccess: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.rel."+targetKind, nil),
			Before:   "-",
			After:    h.eng.RenderTextRef("en", kernel.NewTextRef("modern.rel."+targetKind, nil)),
			AfterRef: textRefPtr("modern.rel."+targetKind, nil),
			Delta:    "+1 warm contact",
			DeltaRef: textRefPtr("modern.preview.plus_1_warm_contact", nil),
		}},
		InternalData: requestIntroPlan{
			ActorID:    actor.ID,
			BrokerID:   p.BrokerID,
			RelID:      rel.ID,
			TargetKind: targetKind,
			BrokerInf:  inf,
			CityID:     pc.ResidenceCityID,
			CountryID:  pc.ResidenceCountryID,
			ISO3:       cc.ISO3,
			CityTier:   cityTier,
			FinalOdds:  oddsRes.FinalOdds,
		},
	}, nil
}

func (h *requestIntroHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(requestIntroPlan)
	if !ok {
		return fmt.Errorf("%w: invalid request_intro plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	if rel := ws.Graph.Get(p.RelID); rel != nil {
		if rel.Meta == nil {
			rel.Meta = make(map[string]float64)
		}
		rel.Meta[modern.MetaFavor] = clampFloat(rel.Meta[modern.MetaFavor]-2.0, -10, 10)
		rel.Meta[modern.MetaLastActionTick] = float64(ws.Clock.Tick)
	}
	if ws.RNG.Float64() >= p.FinalOdds {
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.warm_intro_declined", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(p.BrokerID),
		}), nil)
		return nil
	}

	rng := kernel.SplitRNG(ws.Seed, "warm_intro_npc", actor.ID, ws.Clock.Tick)
	ident := statsdb.GenerateIdentity(rng, p.ISO3)
	npcAge := 32 + rng.IntN(24)
	npcEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(ident.FullNameEN),
			"ru": kernel.StrParam(ident.FullNameRU),
		}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:stress": 16, "core:stat:education": 78},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(npcEnt, ctx.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: ident.FullNameEN, FullNameRU: ident.FullNameRU,
		NationalityEN: ident.NationalityEN, NationalityRU: ident.NationalityRU,
		AgeYears: npcAge, BirthTick: ws.Clock.Tick - kernel.Tick(npcAge*12),
		ResidenceCountryID: p.CountryID, ResidenceCityID: p.CityID,
		LifestyleTier: modern.LifestyleComfortable,
		Traits:        []string{modern.TraitAmbitious, modern.TraitCurious},
	})
	cMinInf, cMaxInf := modern.InfluenceRangeForCityTier(p.CityTier)
	targetInf := clampFloat(math.Max(p.BrokerInf*0.95, (cMinInf+cMaxInf)*0.55), 0.15, 0.96)
	var tags []string
	switch p.TargetKind {
	case kernel.RelInvestor:
		if p.CityTier == modern.CityHubGlobal {
			tags = []string{"tier:vc"}
		} else {
			tags = []string{"tier:angel"}
		}
	case kernel.RelClient:
		tags = []string{"role:key_client"}
	}
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: npcEnt.ID, Kind: p.TargetKind,
		Strength: 58, Tags: tags,
		Meta: map[string]float64{
			modern.MetaInfluence:      targetInf,
			modern.MetaCityTier:       float64(p.CityTier),
			modern.MetaNpcRung:        5,
			modern.MetaLastActionTick: float64(ws.Clock.Tick),
		},
		CreatedAt: ws.Clock.Tick,
	})
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.warm_intro_success", map[string]kernel.ParamValue{
		"Target":  kernel.EntityParam(p.BrokerID),
		"Contact": kernel.EntityParam(npcEnt.ID),
	}), nil)
	return nil
}

// --- 6. CmdPitchInvestor (1 month) ---

type PitchInvestorPayload struct {
	InvestorID kernel.EntityID `json:"investor_id"`
	SectorID   string          `json:"sector_id,omitempty"`
}

type pitchInvestorPlan struct {
	ActorID        kernel.EntityID
	InvestorID     kernel.EntityID
	Tier           string
	SectorID       string
	Currency       kernel.ResourceID
	MatchMult      float64
	MaxCheckLocal  kernel.Amount
	EquityBps      int64
	LaunchLogDelta float64
	FinalOdds      float64
}

type pitchInvestorHandler struct{ eng *Engine }

func (h *pitchInvestorHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p PitchInvestorPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
	}
	rel := findAnyLivingOutgoingRel(state, actor.ID, p.InvestorID)
	if rel == nil || rel.Kind != kernel.RelInvestor {
		return ActionPlan{}, fmt.Errorf("%w: target %d is not a living investor", ErrInvalidCommand, p.InvestorID)
	}
	if rel.Strength < 55 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Investor Trust 55+",
			PrereqTextRU: "Доверие инвест. 55+",
			Detail:       "favor_too_low",
		}
	}
	secID := p.SectorID
	if secID == "" {
		secID = "tech"
	}
	tier := "angel"
	matchMult := 1.0
	equityBps := int64(1200)
	launchLogDelta := 0.25
	checkWages := int64(12)
	if modern.HasRelationTag(rel, "tier:vc") {
		tier = "vc"
		matchMult = 2.0
		equityBps = 2000
		launchLogDelta = 0.35
		checkWages = 30
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	maxCheck := max(scaledWage*kernel.Amount(checkWages), 1_000_000)

	hasPatentOrSpinout := len(pc.Patents) > 0
	positiveEBITDA := false
	for _, oe := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if bEnt := state.Entities.Get(oe.To); bEnt != nil && bEnt.Alive && bEnt.Kind == kernel.KindBusiness {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, h.eng.Components, modern.CompFirm); okF && len(fc.TrailingEBITDA) > 0 && fc.TrailingEBITDA[len(fc.TrailingEBITDA)-1] > 0 {
				positiveEBITDA = true
				break
			}
		}
	}
	_, wavePhase, _, _ := findAlignedTechWave(state, h.eng.Components, secID)
	activeWave := wavePhase == modern.WavePhaseBoom || wavePhase == modern.WavePhaseEmerging
	burnoutOrIndicted := pc.ChronicBurnout || pc.LegalStatus == modern.LegalStatusIncarcerated || pc.LegalStatus == modern.LegalStatusIndicted
	oddsRes := modern.ComputeInvestorPitchOdds(
		rel.Strength, modern.CharismaOddsBias(pc.Innate, pc.CongenitalTraits),
		actor.BaseStats["core:stat:reputation"], hasPatentOrSpinout, positiveEBITDA, activeWave, burnoutOrIndicted,
	)

	stressBefore := actor.BaseStats["core:stat:stress"]
	return ActionPlan{
		CommandType: CmdPitchInvestor,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", stressBefore),
			After:  fmt.Sprintf("%.0f", clampFloat(stressBefore+4, 0, 100)),
			Delta:  "+4",
		}},
		Odds: logOddsToWireDTO(oddsRes, h.eng, "en"),
		OnSuccess: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.equity", nil),
			Before:   "0%",
			After:    fmt.Sprintf("%.0f%% / %s", float64(equityBps)/100.0, h.eng.FormatDisplayMoney(maxCheck, cc.Currency)),
			Delta:    "6m term sheet",
			DeltaRef: textRefPtr("modern.preview.term_sheet_6m", nil),
		}},
		InternalData: pitchInvestorPlan{
			ActorID:        actor.ID,
			InvestorID:     p.InvestorID,
			Tier:           tier,
			SectorID:       secID,
			Currency:       cc.Currency,
			MatchMult:      matchMult,
			MaxCheckLocal:  maxCheck,
			EquityBps:      equityBps,
			LaunchLogDelta: launchLogDelta,
			FinalOdds:      oddsRes.FinalOdds,
		},
	}, nil
}

func (h *pitchInvestorHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(pitchInvestorPlan)
	if !ok {
		return fmt.Errorf("%w: invalid pitch_investor plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
	if ws.RNG.Float64() >= p.FinalOdds {
		ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.investor_declined", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(p.InvestorID),
		}), nil)
		return nil
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	soc.ActiveInvestorOffer = &modern.InvestorTermVoucher{
		InvestorID:     p.InvestorID,
		Tier:           p.Tier,
		SectorID:       p.SectorID,
		Currency:       p.Currency,
		MatchMult:      p.MatchMult,
		MaxCheckLocal:  p.MaxCheckLocal,
		EquityBps:      p.EquityBps,
		LaunchLogDelta: p.LaunchLogDelta,
		ExpiresAt:      ws.Clock.Tick + 6,
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
		return err
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.investor_backed", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(p.InvestorID),
		"Amount": kernel.MoneyValParam(p.MaxCheckLocal, p.Currency),
	}), nil)
	return nil
}

// --- 7. CmdEnrollApprenticeship (1 month) ---

type EnrollApprenticeshipPayload struct {
	TradeSpec string `json:"trade_spec"` // elec_hvac | industrial_cnc | it_field_ops
}

type enrollApprenticeshipPlan struct {
	ActorID   kernel.EntityID
	CityID    kernel.EntityID
	CountryID kernel.EntityID
	ISO3      string
	Currency  kernel.ResourceID
	CityTier  int
	TradeSpec string
	Months    int
	Stipend   kernel.Amount
	BWCost    int
}

type enrollApprenticeshipHandler struct{ eng *Engine }

func (h *enrollApprenticeshipHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p EnrollApprenticeshipPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	switch p.TradeSpec {
	case modern.TradeElecHVAC, modern.TradeIndustrialCNC, modern.TradeITFieldOps:
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown trade specialization %q", ErrInvalidCommand, p.TradeSpec)
	}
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
	if pc.AgeYears < 16 || pc.AgeYears > 20 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 16,
			MaxAge: 20,
			Detail: "apprenticeship_ineligible",
		}
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)
	if (pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0) || (soc.Apprenticeship != nil && soc.Apprenticeship.MonthsRemaining > 0) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusInProgress,
			PrereqTextEN: "Already studying",
			PrereqTextRU: "Уже на обучении",
			Detail:       "apprenticeship_ineligible",
		}
	}
	durMo := modern.ApprenticeshipDurationMonths(cc.ISO3)
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	stipend, _ := kernel.MulDiv(scaledWage, 42, 100)
	if stipend < 25_000 {
		stipend = 25_000
	}
	fxRate := state.Ledger.FXRates[cc.Currency]
	if fxRate <= 0 {
		fxRate = 1.0
	}
	_, cityTier := modern.ComputeCityHubScore(city, fxRate, false)

	return ActionPlan{
		CommandType: CmdEnrollApprenticeship,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.trade."+p.TradeSpec, nil),
			Before: "-",
			After:  fmt.Sprintf("%dm (%s/mo)", durMo, h.eng.FormatDisplayMoney(stipend, cc.Currency)),
			AfterRef: textRefPtr("modern.preview.apprentice_after", map[string]kernel.ParamValue{
				"Duration": kernel.RefParam(FormatHumanDurationRef(durMo)),
				"Stipend":  kernel.StrParam(h.eng.FormatDisplayMoney(stipend, cc.Currency)),
			}),
			Delta:    "38 Load · paid trade",
			DeltaRef: textRefPtr("modern.preview.apprentice_delta", nil),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: enrollApprenticeshipPlan{
			ActorID:   actor.ID,
			CityID:    pc.ResidenceCityID,
			CountryID: pc.ResidenceCountryID,
			ISO3:      cc.ISO3,
			Currency:  cc.Currency,
			CityTier:  cityTier,
			TradeSpec: p.TradeSpec,
			Months:    durMo,
			Stipend:   stipend,
			BWCost:    38,
		},
	}, nil
}

func (h *enrollApprenticeshipHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(enrollApprenticeshipPlan)
	if !ok {
		return fmt.Errorf("%w: invalid enroll_apprenticeship plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}

	rng := kernel.SplitRNG(ws.Seed, "master_craftsman", actor.ID, ws.Clock.Tick)
	ident := statsdb.GenerateIdentity(rng, p.ISO3)
	masterAge := 44 + rng.IntN(16)
	master := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(ident.FullNameEN),
			"ru": kernel.StrParam(ident.FullNameRU),
		}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:stress": 14, "core:stat:education": 72},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(master, ctx.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: ident.FullNameEN, FullNameRU: ident.FullNameRU,
		NationalityEN: ident.NationalityEN, NationalityRU: ident.NationalityRU,
		AgeYears: masterAge, BirthTick: ws.Clock.Tick - kernel.Tick(masterAge*12),
		ResidenceCountryID: p.CountryID, ResidenceCityID: p.CityID,
		LifestyleTier: modern.LifestyleModest,
		Traits:        []string{modern.TraitLoyal, modern.TraitAmbitious},
	})
	cMinInf, cMaxInf := modern.InfluenceRangeForCityTier(p.CityTier)
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: master.ID, Kind: kernel.RelMentor,
		Strength: 62, Tags: []string{"role:master_craftsman", "trade:" + p.TradeSpec},
		Meta: map[string]float64{
			modern.MetaInfluence:      (cMinInf + cMaxInf) * 0.5,
			modern.MetaCityTier:       float64(p.CityTier),
			modern.MetaNpcRung:        5,
			modern.MetaLastActionTick: float64(ws.Clock.Tick),
		},
		CreatedAt: ws.Clock.Tick,
	})

	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	soc.Apprenticeship = &modern.ApprenticeshipState{
		TradeSpec:       p.TradeSpec,
		MasterID:        master.ID,
		MonthsRemaining: p.Months,
		MonthsCompleted: 0,
		CountryISO3:     p.ISO3,
		Currency:        p.Currency,
		MonthlyStipend:  p.Stipend,
		BandwidthCost:   p.BWCost,
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.apprenticeship_started", map[string]kernel.ParamValue{
		"Spec": kernel.RefParam(kernel.NewTextRef("modern.trade."+p.TradeSpec, nil)),
	}), nil)
	return nil
}

// --- 8. v0.13.0 Rival Storylet Resolvers ---

func (e *Engine) resolveV0130RivalStoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	var rel *kernel.Relation
	if intr.TargetID != 0 {
		if ids := ws.Graph.FindBetween(actor.ID, intr.TargetID, kernel.RelRival); len(ids) > 0 {
			rel = ws.Graph.Get(ids[0])
		}
	}
	ensureMeta := func(r *kernel.Relation) {
		if r.Meta == nil {
			r.Meta = make(map[string]float64)
		}
	}

	switch intr.StoryletID {
	case modern.StoryletRivalCreditTheft:
		switch choiceID {
		case "document_to_boss":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+3, -100, 100)
			if rel != nil {
				ensureMeta(rel)
				rel.Meta[modern.MetaRivalry] = clampFloat(rel.Meta[modern.MetaRivalry]+10, 0, 100)
			}
			for _, be := range ws.Graph.Outgoing(actor.ID, kernel.RelBoss) {
				if br := ws.Graph.Get(be.ID); br != nil {
					br.Strength = clampFloat(br.Strength+5, 0, 100)
				}
			}
		case "confront_privately":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+1, -100, 100)
			if rel != nil {
				ensureMeta(rel)
				rel.Meta[modern.MetaRivalry] = clampFloat(rel.Meta[modern.MetaRivalry]-12, 0, 100)
				rel.Strength = clampFloat(rel.Strength+8, 0, 100)
			}
		default: // absorb_quietly
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-2, -100, 100)
			if rel != nil {
				ensureMeta(rel)
				rel.Meta[modern.MetaRivalry] = clampFloat(rel.Meta[modern.MetaRivalry]+5, 0, 100)
			}
		}

	case modern.StoryletRivalPromotionRace:
		switch choiceID {
		case "outcompete_sprint":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
			if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); ok {
				car.Performance = clampFloat(car.Performance+5, 0, 100)
				_ = kernel.SetComponent(actor, e.Components, modern.CompCareer, car)
			}
			if rel != nil {
				ensureMeta(rel)
				rel.Meta[modern.MetaRivalry] = clampFloat(rel.Meta[modern.MetaRivalry]+8, 0, 100)
			}
		case "joint_pitch_truce":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
			if rel != nil {
				ensureMeta(rel)
				rel.Meta[modern.MetaRivalry] = clampFloat(rel.Meta[modern.MetaRivalry]-18, 0, 100)
				rel.Strength = clampFloat(rel.Strength+12, 0, 100)
			}
		default: // call_in_sponsor
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+3, -100, 100)
			for _, mKind := range []string{kernel.RelBoss, kernel.RelMentor} {
				for _, me := range ws.Graph.Outgoing(actor.ID, mKind) {
					if mr := ws.Graph.Get(me.ID); mr != nil && mr.Meta != nil && mr.Meta[modern.MetaFavor] >= 1.0 {
						mr.Meta[modern.MetaFavor] = clampFloat(mr.Meta[modern.MetaFavor]-1.0, -10, 10)
						goto sponsorDone
					}
				}
			}
		sponsorDone:
			if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); ok {
				car.Performance = clampFloat(car.Performance+7, 0, 100)
				_ = kernel.SetComponent(actor, e.Components, modern.CompCareer, car)
			}
		}

	case modern.StoryletRivalReconcile:
		switch choiceID {
		case "bury_the_hatchet":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+3, -100, 100)
			if rel != nil {
				targetID := rel.OtherEnd(actor.ID)
				tags := slices.Clone(rel.Tags)
				meta := map[string]float64{}
				for k, v := range rel.Meta {
					meta[k] = v
				}
				meta[modern.MetaRivalry] = 0
				str := clampFloat(rel.Strength+15, 55, 100)
				ws.Graph.Remove(rel.ID)
				newRel := kernel.Relation{
					From: actor.ID, To: targetID, Kind: kernel.RelColleague, Symmetric: true,
					Strength: str, Tags: tags, Meta: meta, CreatedAt: ws.Clock.Tick,
				}
				modern.SetRelationTag(&newRel, "stage:reconciled")
				ws.Graph.Add(newRel)
			}
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.rival_resolved", map[string]kernel.ParamValue{
				"Target": kernel.EntityParam(intr.TargetID),
			}), nil)
		case "keep_distance":
			if rel != nil {
				ensureMeta(rel)
				rel.Meta[modern.MetaRivalry] = clampFloat(rel.Meta[modern.MetaRivalry]-5, 0, 100)
			}
		default: // hold_grudge
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
			if rel != nil {
				ensureMeta(rel)
				rel.Meta[modern.MetaRivalry] = clampFloat(rel.Meta[modern.MetaRivalry]+10, 0, 100)
			}
		}
	}
}
