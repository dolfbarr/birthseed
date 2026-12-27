package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/systems/household"
)

const (
	CmdSetHouseholdFinance = "set_household_finance"
	CmdResolveDispute      = "resolve_dispute"
	CmdDraftPrenup         = "draft_prenup"
	CmdSeparate            = "separate"
)

func registerV0121ConflictCommands(e *Engine) {
	e.RegisterCommand(CmdSetHouseholdFinance, &setHouseholdFinanceHandler{eng: e})
	e.RegisterCommand(CmdResolveDispute, &resolveDisputeHandler{eng: e})
	e.RegisterCommand(CmdDraftPrenup, &draftPrenupHandler{eng: e})
	e.RegisterCommand(CmdSeparate, &separateHandler{eng: e})
}

func activeHouseholdPartnerRel(ws *kernel.WorldState, comps *kernel.ComponentRegistry, actorID kernel.EntityID) (*kernel.Relation, *kernel.Entity) {
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelSpouse) {
		rel := ws.Graph.Get(edge.ID)
		if rel == nil {
			continue
		}
		st := modern.RelationStage(rel)
		if st == modern.StageSeparated || st == modern.StageDivorced || st == modern.StageWidowed {
			continue
		}
		other := ws.Entities.Get(rel.OtherEnd(actorID))
		if other != nil && other.Alive {
			return rel, other
		}
	}
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelPartner) {
		rel := ws.Graph.Get(edge.ID)
		if rel == nil {
			continue
		}
		st := modern.RelationStage(rel)
		if st != modern.StageCohabiting && st != modern.StageCohabitingCommon && !modern.HasRelationTag(rel, "cohabiting_home") && st != modern.StageEngaged {
			continue
		}
		other := ws.Entities.Get(rel.OtherEnd(actorID))
		if other != nil && other.Alive {
			if _, ok, _ := kernel.GetComponent[modern.PersonComponent](other, comps, modern.CompPerson); ok {
				return rel, other
			}
		}
	}
	return nil, nil
}

func deactivateSocialContractKind(ws *kernel.WorldState, payerID kernel.EntityID, kind string) {
	changed := false
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == payerID && c.Kind == kind {
			c.Active = false
			changed = true
		}
	}
	if changed {
		ws.Contracts.RebuildIndexes()
	}
}

func counselingMonthlyFee(state *kernel.WorldState, city modern.CityComponent, cc modern.CountryComponent) kernel.Amount {
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	fee, _ := kernel.MulDiv(scaledWage, 30, 100)
	if fee < 1500 {
		fee = 1500
	}
	return fee
}

func prenupDraftFee(state *kernel.WorldState, city modern.CityComponent, cc modern.CountryComponent) kernel.Amount {
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	fee, _ := kernel.MulDiv(scaledWage, 20, 100)
	if fee < 1000 {
		fee = 1000
	}
	return fee
}

func ldrTravelMonthlyFee(state *kernel.WorldState, city modern.CityComponent, cc modern.CountryComponent) kernel.Amount {
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	fee, _ := kernel.MulDiv(scaledWage, 12, 100)
	if fee < 1000 {
		fee = 1000
	}
	return fee
}

// --- 1. CmdSetHouseholdFinance ---

type SetHouseholdFinancePayload struct {
	Mode          string          `json:"mode"` // "separate" | "proportional_split" | "joint_pool" | "partner_supported"
	SupporterID   kernel.EntityID `json:"supporter_id,omitempty"`
	AllowanceFrac float64         `json:"allowance_frac,omitempty"`
}

type setHouseholdFinancePlan struct {
	ActorID       kernel.EntityID
	PartnerID     kernel.EntityID
	Mode          string
	SupporterID   kernel.EntityID
	AllowanceFrac float64
	Odds          float64
	CheckConsent  bool
}

type setHouseholdFinanceHandler struct{ eng *Engine }

func (h *setHouseholdFinanceHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetHouseholdFinancePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "household finances require age 18+"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}

	mode := p.Mode
	switch mode {
	case modern.FinanceModeSeparate, modern.FinanceModeProportional, modern.FinanceModeJointPool, modern.FinanceModePartnerSupported:
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown household finance mode %q", ErrInvalidCommand, p.Mode)
	}

	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)
	curMode := modern.NormalizeFinanceMode(soc.HouseholdFinanceMode)
	if mode != curMode && soc.ActionCooldowns != nil {
		if until := soc.ActionCooldowns["finance_mode"]; state.Clock.Tick < until {
			left := int(until - state.Clock.Tick)
			return ActionPlan{}, &ActionBlockedError{
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: left,
				Detail:         fmt.Sprintf("finance_cooldown (%dm remaining)", left),
			}
		}
	}

	rel, partner := activeHouseholdPartnerRel(state, h.eng.Components, actor.ID)
	if mode != modern.FinanceModeSeparate && (rel == nil || partner == nil) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Spouse/Cohabiting",
			PrereqTextRU: "Супруг/Быт",
			Detail:       "finance_requires_partner",
		}
	}

	var partnerID kernel.EntityID
	if partner != nil {
		partnerID = partner.ID
	}
	if math.IsNaN(p.AllowanceFrac) || math.IsInf(p.AllowanceFrac, 0) || p.AllowanceFrac < 0 || p.AllowanceFrac > 0.20+1e-9 {
		return ActionPlan{}, fmt.Errorf("%w: allowance_frac must be finite and in [0, 0.20]", ErrInvalidCommand)
	}
	supID := p.SupporterID
	allow := clampFloat(p.AllowanceFrac, 0, 0.20)
	if allow == 0 && mode == modern.FinanceModePartnerSupported {
		allow = 0.10
	}

	finalOdds := 1.0
	oddsDTO := &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true}
	checkConsent := false

	if mode == modern.FinanceModePartnerSupported {
		if supID == 0 {
			supID = partnerID
		}
		if supID != actor.ID && supID != partnerID {
			return ActionPlan{}, fmt.Errorf("%w: invalid supporter id %d", ErrInvalidCommand, p.SupporterID)
		}
		if rel.Strength < 55 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Trust 55+",
				PrereqTextRU: "Доверие 55+",
				Detail:       "partner_supported_trust",
			}
		}
		supEnt := state.Entities.Get(supID)
		supPC, _, _ := kernel.GetComponent[modern.PersonComponent](supEnt, h.eng.Components, modern.CompPerson)
		_, _, soloUpkeep := household.EstimateMonthlyLivingCost(state, city, cc, pc, false)
		if soloUpkeep < 5000 {
			soloUpkeep = 50_000
		}
		var supInc kernel.Amount
		if car, okC, _ := kernel.GetComponent[modern.CareerComponent](supEnt, h.eng.Components, modern.CompCareer); okC && car.EmployerID != 0 {
			supInc = car.MonthlySalary
		}
		supLiqUSD := h.eng.NetWorthUSD(supID)
		fx := state.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		supLiqLocal := kernel.Amount(math.Round(float64(supLiqUSD) * fx))
		if supInc*10 < soloUpkeep*12 && supLiqLocal < soloUpkeep*12 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Supporter Solvency",
				PrereqTextRU: "Доход кормильца",
				Detail:       "supporter_insufficient",
			}
		}
		if supID == partnerID {
			checkConsent = true
			hasChildYoung := false
			for _, ce := range state.Graph.Outgoing(actor.ID, kernel.RelChild) {
				if ch := state.Entities.Get(ce.To); ch != nil && ch.Alive {
					if cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](ch, h.eng.Components, modern.CompPerson); okC && cpc.AgeYears < 6 {
						hasChildYoung = true
						break
					}
				}
			}
			hc, hasHC, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
			justified := pc.EnrolledDegree != "" || hasChildYoung || (pc.UnemployedMonths < 12 && pc.JobSearchActive) || (hasHC && hc.MedicalLeaveUntilTick > state.Clock.Tick) || pc.ParentalLeaveUntilTick > state.Clock.Tick || pc.PregnancyMonthsLeft > 0
			res := modern.ComputePartnerSupportedConsentOdds(rel.Strength, supPC.Traits, justified)
			finalOdds = res.FinalOdds
			oddsDTO = oddsFromResult(h.eng, "en", res)
		}
	} else {
		supID = 0
		allow = 0
	}

	deltas := []PlanDelta{{
		Label:  kernel.NewTextRef("modern.delta.finance_mode", nil),
		Before: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.finance_mode."+curMode, nil)),
		After:  h.eng.RenderTextRef("en", kernel.NewTextRef("modern.finance_mode."+mode, nil)),
		Delta:  h.eng.RenderTextRef("en", kernel.NewTextRef("modern.finance_mode."+mode, nil)),
	}}
	return ActionPlan{
		CommandType:      CmdSetHouseholdFinance,
		GuaranteedDeltas: deltas,
		Odds:             oddsDTO,
		InternalData: setHouseholdFinancePlan{
			ActorID:       actor.ID,
			PartnerID:     partnerID,
			Mode:          mode,
			SupporterID:   supID,
			AllowanceFrac: allow,
			Odds:          finalOdds,
			CheckConsent:  checkConsent,
		},
	}, nil
}

func (h *setHouseholdFinanceHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setHouseholdFinancePlan)
	if !ok {
		return fmt.Errorf("%w: invalid finance plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not alive", ErrInvalidCommand)
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	if soc.ActionCooldowns == nil {
		soc.ActionCooldowns = make(map[string]kernel.Tick)
	}
	curMode := modern.NormalizeFinanceMode(soc.HouseholdFinanceMode)
	if p.Mode != curMode {
		soc.ActionCooldowns["finance_mode"] = ws.Clock.Tick + 6
	}

	if p.CheckConsent {
		rng := kernel.SplitRNG(ws.Seed, "finance_consent", p.PartnerID, ws.Clock.Tick)
		if rng.Float64() >= p.Odds {
			if rel, _ := activeHouseholdPartnerRel(ws, ctx.Components, p.ActorID); rel != nil {
				rel.Strength = clampFloat(rel.Strength-4, 0, 100)
				if rel.Meta == nil {
					rel.Meta = make(map[string]float64)
				}
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+6, 0, 100)
			}
			return kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)
		}
	}

	soc.HouseholdFinanceMode = p.Mode
	soc.FinanceSupporterID = p.SupporterID
	soc.DependentAllowanceFrac = p.AllowanceFrac
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
		return err
	}
	if p.PartnerID != 0 {
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.finance_mode_set", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(p.PartnerID),
			"Mode":   kernel.RefParam(kernel.NewTextRef("modern.finance_mode."+p.Mode, nil)),
		}), nil)
	}
	return nil
}

// --- 2. CmdResolveDispute ---

type ResolveDisputePayload struct {
	PartnerID  kernel.EntityID `json:"partner_id,omitempty"`
	ActionKind string          `json:"action_kind"` // talk_it_out | compromise | apologize | couples_counseling | trial_separation | ultimatum_or_escalate
}

type resolveDisputePlan struct {
	ActorID    kernel.EntityID
	PartnerID  kernel.EntityID
	RelID      kernel.RelationID
	ActionKind string
	Topic      string
	Currency   kernel.ResourceID
	FeeLocal   kernel.Amount
	DepthUSD   kernel.Amount
	HHPoolID   kernel.EntityID
	Odds       float64
}

type resolveDisputeHandler struct{ eng *Engine }

func (h *resolveDisputeHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ResolveDisputePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)
	if len(soc.ActiveDisputes) == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Dispute", PrereqTextRU: "Конфликт", Detail: "no_active_dispute"}
	}
	var disp modern.DisputeState
	if p.PartnerID != 0 {
		var okD bool
		disp, okD = modern.GetDisputeForPartner(soc.ActiveDisputes, p.PartnerID)
		if !okD {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Dispute", PrereqTextRU: "Конфликт", Detail: "no_active_dispute"}
		}
	} else {
		disp = soc.ActiveDisputes[0]
	}

	rel := findAnySocialEdge(state, actor.ID, disp.PartnerID, []string{kernel.RelSpouse, kernel.RelPartner})
	if rel == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Partner", PrereqTextRU: "Партнёр", Detail: "no_active_dispute"}
	}
	switch p.ActionKind {
	case modern.DisputeActTalkItOut, modern.DisputeActCompromise, modern.DisputeActApologize,
		modern.DisputeActCounseling, modern.DisputeActTrialSeparation, modern.DisputeActUltimatum:
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown resolve_dispute action %q", ErrInvalidCommand, p.ActionKind)
	}
	if p.ActionKind == modern.DisputeActTrialSeparation && rel.Kind != kernel.RelSpouse {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Married", PrereqTextRU: "В браке", Detail: "trial separation requires spouse"}
	}

	var fee kernel.Amount
	if p.ActionKind == modern.DisputeActCounseling {
		if soc.ActionCooldowns != nil {
			if until := soc.ActionCooldowns[fmt.Sprintf("counseling:%d", disp.PartnerID)]; state.Clock.Tick < until {
				left := int(until - state.Clock.Tick)
				return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: left, Detail: fmt.Sprintf("counseling cooldown (%dm remaining)", left)}
			}
		}
		fee = counselingMonthlyFee(state, city, cc)
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, fee) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: fee, RequiredCcy: cc.Currency, Detail: "insufficient funds for counseling"}
		}
	}

	chBias := modern.CharismaOddsBias(pc.Innate, pc.CongenitalTraits)
	oddsRes := modern.ComputeDisputeResolutionOdds(p.ActionKind, rel.Strength, rel.Meta[modern.MetaStrain], chBias, pc.Traits, disp.Severity >= 2)
	oddsDTO := oddsFromResult(h.eng, "en", oddsRes)
	if oddsRes.FinalOdds >= 1.0 {
		oddsDTO = &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true}
	}

	deltas := []PlanDelta{{
		Label:  kernel.NewTextRef("modern.delta.strain", nil),
		Before: fmt.Sprintf("%.0f", rel.Meta[modern.MetaStrain]),
		After:  "Resolved",
		Delta:  h.eng.RenderTextRef("en", kernel.NewTextRef("modern.dispute.action."+p.ActionKind, nil)),
	}}
	if fee > 0 {
		balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore-fee, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(fee, cc.Currency),
		})
	}

	return ActionPlan{
		CommandType:      CmdResolveDispute,
		GuaranteedDeltas: deltas,
		Odds:             oddsDTO,
		InternalData: resolveDisputePlan{
			ActorID:    actor.ID,
			PartnerID:  disp.PartnerID,
			RelID:      rel.ID,
			ActionKind: p.ActionKind,
			Topic:      disp.Topic,
			Currency:   cc.Currency,
			FeeLocal:   fee,
			DepthUSD:   city.MonthlyDepthUSD,
			HHPoolID:   cc.HouseholdPoolID,
			Odds:       oddsRes.FinalOdds,
		},
	}, nil
}

func (h *resolveDisputeHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(resolveDisputePlan)
	if !ok {
		return fmt.Errorf("%w: invalid dispute plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	rel := ws.Graph.Get(p.RelID)
	if actor == nil || !actor.Alive || rel == nil {
		return fmt.Errorf("%w: missing actor or partner edge", ErrInvalidCommand)
	}
	if rel.Meta == nil {
		rel.Meta = make(map[string]float64)
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	if soc.ActionCooldowns == nil {
		soc.ActionCooldowns = make(map[string]kernel.Tick)
	}
	rng := kernel.SplitRNG(ws.Seed, "dispute:"+p.ActionKind, p.PartnerID, ws.Clock.Tick)

	switch p.ActionKind {
	case modern.DisputeActTalkItOut:
		if rng.Float64() < p.Odds {
			rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-12, 0, 100)
			rel.Strength = clampFloat(rel.Strength+4, 0, 100)
			soc.ActiveDisputes = modern.RemoveDispute(soc.ActiveDisputes, p.PartnerID)
		} else {
			rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+5, 0, 100)
			rel.Strength = clampFloat(rel.Strength-3, 0, 100)
		}
	case modern.DisputeActCompromise:
		rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-16, 0, 100)
		rel.Strength = clampFloat(rel.Strength+6, 0, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
		soc.ActionCooldowns[fmt.Sprintf("dispute:%d", p.PartnerID)] = ws.Clock.Tick + 12
		soc.ActiveDisputes = modern.RemoveDispute(soc.ActiveDisputes, p.PartnerID)
	case modern.DisputeActApologize:
		if rng.Float64() < p.Odds {
			rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-10, 0, 100)
			rel.Strength = clampFloat(rel.Strength+5, 0, 100)
			soc.ActiveDisputes = modern.RemoveDispute(soc.ActiveDisputes, p.PartnerID)
		} else {
			rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+3, 0, 100)
			rel.Strength = clampFloat(rel.Strength-2, 0, 100)
		}
	case modern.DisputeActCounseling:
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if p.FeeLocal > 0 && p.HHPoolID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, p.HHPoolID, p.Currency, p.Currency, p.FeeLocal, depth, "social:counseling"); err != nil {
				return err
			}
			deactivateSocialContractKind(ws, actor.ID, "couples_counseling")
			ws.Contracts.Add(kernel.Contract{
				Kind:      "couples_counseling",
				Direction: kernel.DirectionOutflow,
				Priority:  kernel.PriorityDiscretionary,
				Payer:     actor.ID,
				Payee:     p.HHPoolID,
				Resource:  p.Currency,
				Amount:    p.FeeLocal,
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
		soc.CounselingUntilTick = ws.Clock.Tick + 3
		soc.ActionCooldowns[fmt.Sprintf("counseling:%d", p.PartnerID)] = ws.Clock.Tick + 12
		soc.ActionCooldowns[fmt.Sprintf("dispute:%d", p.PartnerID)] = ws.Clock.Tick + 12
		soc.ActiveDisputes = modern.RemoveDispute(soc.ActiveDisputes, p.PartnerID)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.counseling_started", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.PartnerID)}), nil)
	case modern.DisputeActTrialSeparation:
		modern.SetRelationStage(rel, modern.StageSeparated, ws.Clock.Tick)
		soc.HouseholdFinanceMode = modern.FinanceModeSeparate
		soc.FinanceSupporterID = 0
		soc.ActiveDisputes = modern.RemoveDispute(soc.ActiveDisputes, p.PartnerID)
		deactivateSocialContractKind(ws, actor.ID, "ldr_travel")
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+8, 0, 100)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.spouse_separated", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.PartnerID)}), nil)
	case modern.DisputeActUltimatum:
		soc.ActiveDisputes = modern.RemoveDispute(soc.ActiveDisputes, p.PartnerID)
		if rng.Float64() < p.Odds {
			rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-8, 0, 100)
			rel.Strength = clampFloat(rel.Strength-6, 0, 100)
		} else {
			if rel.Kind == kernel.RelSpouse {
				modern.SetRelationStage(rel, modern.StageSeparated, ws.Clock.Tick)
				rel.Strength = clampFloat(rel.Strength-15, 0, 100)
				soc.HouseholdFinanceMode = modern.FinanceModeSeparate
				actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+22, 0, 100)
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.spouse_separated", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.PartnerID)}), nil)
			} else {
				newTags := []string{modern.StageBrokenUp}
				if orig := modern.RelationOrigin(rel); orig != "" {
					newTags = append(newTags, "origin:"+orig)
				}
				oldStr := rel.Strength
				ws.Graph.Remove(rel.ID)
				ws.Graph.Add(kernel.Relation{
					From: actor.ID, To: p.PartnerID, Kind: kernel.RelExPartner, Symmetric: true,
					Strength: clampFloat(oldStr-20, 5, 100), Tags: newTags, CreatedAt: ws.Clock.Tick,
				})
				actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+18, 0, 100)
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.romance_breakup", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.PartnerID)}), nil)
			}
		}
	}

	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
		return err
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dispute_resolved", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(p.PartnerID),
		"Action": kernel.RefParam(kernel.NewTextRef("modern.dispute.action."+p.ActionKind, nil)),
	}), nil)
	return nil
}

// --- 3. CmdDraftPrenup ---

type DraftPrenupPayload struct {
	TargetID kernel.EntityID `json:"target_id,omitempty"`
}

type draftPrenupPlan struct {
	ActorID  kernel.EntityID
	TargetID kernel.EntityID
	RelID    kernel.RelationID
	Currency kernel.ResourceID
	FeeLocal kernel.Amount
	DepthUSD kernel.Amount
	HHPoolID kernel.EntityID
}

type draftPrenupHandler struct{ eng *Engine }

func (h *draftPrenupHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p DraftPrenupPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, _, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var rel *kernel.Relation
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelPartner) {
		if modern.RelationStage(edge) == modern.StageEngaged && (p.TargetID == 0 || edge.OtherEnd(actor.ID) == p.TargetID) {
			rel = state.Graph.Get(edge.ID)
			break
		}
	}
	if rel == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Engaged", PrereqTextRU: "Помолвка", Detail: "prenup_requires_engaged"}
	}
	if modern.HasRelationTag(rel, "prenup") {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "prenuptial agreement already signed"}
	}
	targetID := rel.OtherEnd(actor.ID)
	aNW := h.eng.NetWorthUSD(actor.ID)
	pNW := h.eng.NetWorthUSD(targetID)
	hasAsset := false
	for _, oe := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if e := state.Entities.Get(oe.To); e != nil && e.Alive && (e.Kind == kernel.KindBusiness || e.Kind == kernel.KindProperty) {
			hasAsset = true
			break
		}
	}
	ratioMet := (pNW <= 0 && aNW >= 1_000_000) || (pNW > 0 && aNW > pNW*3) || (aNW > 0 && pNW > aNW*3)
	if !ratioMet && !hasAsset {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.prenup_assets_3x", Detail: "prenup_threshold"}
	}

	fee := prenupDraftFee(state, city, cc)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, fee) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: fee, RequiredCcy: cc.Currency, Detail: "insufficient funds for prenuptial drafting"}
	}
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdDraftPrenup,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore-fee, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(fee, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: draftPrenupPlan{
			ActorID:  actor.ID,
			TargetID: targetID,
			RelID:    rel.ID,
			Currency: cc.Currency,
			FeeLocal: fee,
			DepthUSD: city.MonthlyDepthUSD,
			HHPoolID: cc.HouseholdPoolID,
		},
	}, nil
}

func (h *draftPrenupHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(draftPrenupPlan)
	if !ok {
		return fmt.Errorf("%w: invalid prenup plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.FeeLocal, depth, "legal:prenup"); err != nil {
		return err
	}
	if rel := ws.Graph.Get(p.RelID); rel != nil {
		modern.SetRelationTag(rel, "prenup")
		if rel.Strength < 70 {
			rel.Strength = clampFloat(rel.Strength-6, 0, 100)
		}
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.prenup_drafted", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)
	return nil
}

// --- 4. CmdSeparate ---

type SeparatePayload struct {
	SpouseID kernel.EntityID `json:"spouse_id,omitempty"`
}

type separatePlan struct {
	ActorID  kernel.EntityID
	SpouseID kernel.EntityID
	RelID    kernel.RelationID
}

type separateHandler struct{ eng *Engine }

func (h *separateHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SeparatePayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var chosen *kernel.Relation
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, edge := range state.Graph.Outgoing(actor.ID, kind) {
			sp := state.Entities.Get(edge.OtherEnd(actor.ID))
			if sp == nil || !sp.Alive {
				continue
			}
			st := modern.RelationStage(edge)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageSeparated {
				continue
			}
			if p.SpouseID == 0 || sp.ID == p.SpouseID {
				chosen = state.Graph.Get(edge.ID)
				break
			}
		}
		if chosen != nil {
			break
		}
	}
	if chosen == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Spouse", PrereqTextRU: "В браке", Detail: "no active spouse"}
	}
	return ActionPlan{
		CommandType: CmdSeparate,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stage", nil),
			Before: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.stage.married", nil)),
			After:  h.eng.RenderTextRef("en", kernel.NewTextRef("modern.stage.separated", nil)),
			Delta:  h.eng.RenderTextRef("en", kernel.NewTextRef("modern.romance_kind.separate", nil)),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: separatePlan{
			ActorID:  actor.ID,
			SpouseID: chosen.OtherEnd(actor.ID),
			RelID:    chosen.ID,
		},
	}, nil
}

func (h *separateHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(separatePlan)
	if !ok {
		return fmt.Errorf("%w: invalid separate plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	rel := ws.Graph.Get(p.RelID)
	if actor == nil || rel == nil {
		return fmt.Errorf("%w: missing spouse edge", ErrInvalidCommand)
	}
	modern.SetRelationStage(rel, modern.StageSeparated, ws.Clock.Tick)
	modern.RemoveRelationTag(rel, "ldr")
	deactivateSocialContractKind(ws, actor.ID, "ldr_travel")

	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	soc.HouseholdFinanceMode = modern.FinanceModeSeparate
	soc.FinanceSupporterID = 0
	soc.ActiveDisputes = modern.RemoveDispute(soc.ActiveDisputes, p.SpouseID)
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)

	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+8, 0, 100)
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.spouse_separated", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.SpouseID)}), nil)
	return nil
}

// --- 5. v0.12.1 Critical Storylet Interrupt Resolutions ---

func (e *Engine) resolveV0121RomanceStoryletChoice(ctx *kernel.TickContext, actor *kernel.Entity, targetID kernel.EntityID, rel *kernel.Relation, storyletID, choiceID string, intr kernel.PendingInterrupt) bool {
	ws := ctx.State
	if rel != nil && rel.Meta == nil {
		rel.Meta = make(map[string]float64)
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	if soc.ActionCooldowns == nil {
		soc.ActionCooldowns = make(map[string]kernel.Tick)
	}

	switch storyletID {
	case modern.StoryletRomanceActiveDispute:
		switch choiceID {
		case "compromise_repair":
			if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-16, 0, 100)
				rel.Strength = clampFloat(rel.Strength+6, 0, 100)
			}
			soc.ActiveDisputes = modern.RemoveDispute(soc.ActiveDisputes, targetID)
			soc.ActionCooldowns[fmt.Sprintf("dispute:%d", targetID)] = ws.Clock.Tick + 12
		case "talk_apologize":
			if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-10, 0, 100)
				rel.Strength = clampFloat(rel.Strength+4, 0, 100)
			}
			soc.ActiveDisputes = modern.RemoveDispute(soc.ActiveDisputes, targetID)
		default: // separate_escalate
			if rel != nil && rel.Kind == kernel.RelSpouse {
				modern.SetRelationStage(rel, modern.StageSeparated, ws.Clock.Tick)
				soc.HouseholdFinanceMode = modern.FinanceModeSeparate
			} else if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+10, 0, 100)
			}
			soc.ActiveDisputes = modern.RemoveDispute(soc.ActiveDisputes, targetID)
		}
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)
		return true

	case modern.StoryletRomanceWorkaholicNeglect:
		switch choiceID {
		case "rebalance_hours":
			ws.Focus = kernel.FocusRecover
			soc.NeglectStreakMonths = 0
			if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-14, 0, 100)
				rel.Strength = clampFloat(rel.Strength+4, 0, 100)
			}
		case "compensatory_getaway":
			if costLocal, ccy, poolID := e.romanceInterruptCostLocalForIntr(ws, intr, choiceID); costLocal > 0 && poolID != 0 {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, costLocal, 1_000_000_000, "social:neglect_getaway")
			}
			soc.NeglectStreakMonths = 0
			if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-20, 0, 100)
				rel.Meta[modern.MetaRomance] = clampFloat(rel.Meta[modern.MetaRomance]+10, 0, 100)
			}
		default: // prioritize_career
			if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+12, 0, 100)
				rel.Strength = clampFloat(rel.Strength-5, 0, 100)
			}
		}
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)
		return true

	case modern.StoryletRomanceLDRCrossroads:
		switch choiceID {
		case "plan_relocation":
			if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-8, 0, 100)
				rel.Strength = clampFloat(rel.Strength+4, 0, 100)
			}
		case "ldr_travel_visits":
			if costLocal, ccy, poolID := e.romanceInterruptCostLocalForIntr(ws, intr, choiceID); costLocal > 0 && poolID != 0 {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, costLocal, 1_000_000_000, "social:ldr_visits")
			}
			if rel != nil {
				rel.Meta[modern.MetaLDRTravelActive] = 1
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-12, 0, 100)
			}
		default: // end_amicably
			if rel != nil && rel.Kind == kernel.RelSpouse {
				modern.SetRelationStage(rel, modern.StageSeparated, ws.Clock.Tick)
				soc.HouseholdFinanceMode = modern.FinanceModeSeparate
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)
			} else if rel != nil {
				ws.Graph.Remove(rel.ID)
				ws.Graph.Add(kernel.Relation{From: actor.ID, To: targetID, Kind: kernel.RelExPartner, Symmetric: true, Strength: 35, Tags: []string{modern.StageBrokenUp}, CreatedAt: ws.Clock.Tick})
			}
		}
		return true

	case modern.StoryletRomanceFinancialStrain:
		switch choiceID {
		case "frugal_budget_together":
			if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC {
				pc.LifestyleTier = modern.LifestyleFrugal
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			}
			if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-12, 0, 100)
				rel.Strength = clampFloat(rel.Strength+4, 0, 100)
			}
		case "draw_savings_cushion":
			if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-6, 0, 100)
			}
		default: // argue_over_spending
			if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+15, 0, 100)
				rel.Strength = clampFloat(rel.Strength-4, 0, 100)
			}
		}
		return true

	case modern.StoryletRomanceTemptation:
		switch choiceID {
		case "stay_faithful":
			if rel != nil {
				rel.Strength = clampFloat(rel.Strength+4, 0, 100)
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-4, 0, 100)
			}
		case "confess_counseling":
			soc.CounselingUntilTick = ws.Clock.Tick + 3
			if rel != nil {
				rel.Meta[modern.MetaCounselingUntil] = float64(ws.Clock.Tick + 3)
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-8, 0, 100)
			}
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)
		default: // cross_the_line
			if rel != nil {
				rel.Strength = clampFloat(rel.Strength-25, 0, 100)
				rel.Meta[modern.MetaRomance] = clampFloat(rel.Meta[modern.MetaRomance]-22, 0, 100)
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+30, 0, 100)
				rel.Meta[modern.MetaBetrayalScarUntil] = float64(ws.Clock.Tick + 24)
			}
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.infidelity_scar", map[string]kernel.ParamValue{"Target": kernel.EntityParam(targetID)}), nil)
		}
		return true

	case modern.StoryletRomanceBetrayalDiscovered:
		switch choiceID {
		case "file_divorce_end":
			if rel != nil && rel.Kind == kernel.RelSpouse {
				modern.SetRelationStage(rel, modern.StageSeparated, ws.Clock.Tick)
				rel.Meta[modern.MetaBetrayalScarUntil] = float64(ws.Clock.Tick + 24)
				rel.Strength = clampFloat(rel.Strength-30, 5, 100)
			} else if rel != nil {
				ws.Graph.Remove(rel.ID)
				ws.Graph.Add(kernel.Relation{From: actor.ID, To: targetID, Kind: kernel.RelExPartner, Symmetric: true, Strength: 12, Tags: []string{modern.StageBrokenUp}, CreatedAt: ws.Clock.Tick})
			}
		case "counseling_repair":
			soc.CounselingUntilTick = ws.Clock.Tick + 3
			if rel != nil {
				rel.Meta[modern.MetaBetrayalScarUntil] = float64(ws.Clock.Tick + 24)
				rel.Meta[modern.MetaCounselingUntil] = float64(ws.Clock.Tick + 3)
				rel.Strength = clampFloat(math.Min(rel.Strength-12, 75), 5, 75)
			}
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)
		default: // stay_for_stability
			if rel != nil {
				rel.Meta[modern.MetaBetrayalScarUntil] = float64(ws.Clock.Tick + 24)
				rel.Meta[modern.MetaRomance] = clampFloat(rel.Meta[modern.MetaRomance]-25, 0, 100)
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+15, 0, 100)
			}
		}
		return true
	}
	return false
}

// Helper preserving slice sort cleanly.
func appendUniqueTag(tags []string, t string) []string {
	if slices.Contains(tags, t) {
		return tags
	}
	out := append(tags, t)
	slices.Sort(out)
	return out
}
