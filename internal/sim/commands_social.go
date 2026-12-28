package sim

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
)

// v0.1b Social, Family, SwitchActor & Dynastic Succession commands.
const (
	CmdSocialAction = "social_action"
	CmdMarry        = "marry"
	CmdDivorce      = "divorce"
	CmdHaveChild    = "have_child"
	CmdSetChildCare = "set_child_care"
	CmdSwitchActor  = "switch_actor"
	CmdPassToHeir   = "pass_to_heir"
)

func (e *Engine) registerSocialCommands() {
	e.RegisterCommand(CmdSocialAction, &socialActionHandler{eng: e})
	e.RegisterCommand(CmdMarry, &marryHandler{eng: e})
	e.RegisterCommand(CmdDivorce, &divorceHandler{eng: e})
	e.RegisterCommand(CmdHaveChild, &haveChildHandler{eng: e})
	e.RegisterCommand(CmdSetChildCare, &setChildCareHandler{eng: e})
	e.RegisterCommand(CmdSetParentCare, &setParentCareHandler{eng: e})
	e.registerV130ParentingElderCommands()
	e.RegisterCommand(CmdSwitchActor, &switchActorHandler{eng: e})
	e.RegisterCommand(CmdPassToHeir, &passToHeirHandler{eng: e})
	e.RegisterCommand(CmdDesignateHeirloom, &designateHeirloomHandler{eng: e})
	registerRomanceCommands(e)
	registerV0121ConflictCommands(e)
	registerV0122ExpandedRelationshipCommands(e)
	registerV0130NetworkingCommands(e)
	registerV0131IdentityCommands(e)
	registerV0132ReproductionCommands(e)
	registerV0133EstateCommands(e)
}

// --- 1. SocialAction (Give-side social graph actions: gift_support, mentor_intro, deepen_bond) ---

type SocialActionPayload struct {
	TargetID kernel.EntityID `json:"target_id"`
	Kind     string          `json:"kind"` // "gift_support", "mentor_intro", "deepen_bond"
}

type socialActionPlan struct {
	ActorID    kernel.EntityID
	TargetID   kernel.EntityID
	Kind       string
	Currency   kernel.ResourceID
	GiftAmount kernel.Amount
	TrustDelta float64
	StressDiff float64
	RepDelta   float64
	DepthUSD   kernel.Amount
}

type socialActionHandler struct{ eng *Engine }

func (e *Engine) giftSupportCost(state *kernel.WorldState, city modern.CityComponent, cc modern.CountryComponent) kernel.Amount {
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	gift, _ := kernel.MulDiv(scaledWage, 25, 100)
	if gift < 100 {
		gift = 100
	}
	return gift
}

func (h *socialActionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SocialActionPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	target := state.Entities.Get(p.TargetID)
	if target == nil || target.Kind != kernel.KindPerson || target.ID == actor.ID {
		return ActionPlan{}, fmt.Errorf("%w: invalid social target %d", ErrInvalidCommand, p.TargetID)
	}
	if !target.Alive {
		return ActionPlan{}, fmt.Errorf("%w: cannot interact with a deceased person", ErrInvalidCommand)
	}

	var gift kernel.Amount
	var trustDelta, stressDiff, repDelta float64
	switch p.Kind {
	case "gift_support":
		if pc.LegalStatus == modern.LegalStatusIncarcerated {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusBlocked,
				Detail: "cannot send gifts while incarcerated",
			}
		}
		if pc.AgeYears < 18 {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusAgeLocked,
				MinAge: 18,
				Detail: "available from age 18",
			}
		}
		if rel := findAnyLivingOutgoingRel(state, actor.ID, p.TargetID); rel != nil && !modern.CanGiveGiftToRelation(rel) {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Anti-bribery rule",
				PrereqTextRU: "Антикоррупция",
				Detail:       "bribery_blocked",
			}
		}
		if pc.CommandCooldowns != nil {
			if until := pc.CommandCooldowns[fmt.Sprintf("gift_support:%d", p.TargetID)]; state.Clock.Tick < until {
				left := int(until - state.Clock.Tick)
				return ActionPlan{}, &ActionBlockedError{
					Status:         wire.ActionStatusCooldown,
					CooldownMonths: left,
					Detail:         fmt.Sprintf("gift_support cooldown active (%dm remaining)", left),
				}
			}
		}
		gift = h.eng.giftSupportCost(state, city, cc)
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, gift) {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: gift,
				RequiredCcy:   cc.Currency,
				Detail:        fmt.Sprintf("insufficient funds for gift_support (%s required)", h.eng.FormatDisplayMoney(gift, cc.Currency)),
			}
		}
		trustDelta = 15
		repDelta = 3
	case "mentor_intro":
		if pc.LegalStatus == modern.LegalStatusIncarcerated {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusBlocked,
				Detail: "cannot seek career introductions while incarcerated",
			}
		}
		trustDelta = 12
		stressDiff = 4
		repDelta = 4
	case "deepen_bond":
		cdKey := fmt.Sprintf("deepen_bond:%d", p.TargetID)
		if pc.CommandCooldowns != nil {
			if until := pc.CommandCooldowns[cdKey]; state.Clock.Tick < until {
				left := int(until - state.Clock.Tick)
				return ActionPlan{}, &ActionBlockedError{
					Status:         wire.ActionStatusCooldown,
					CooldownMonths: left,
					Detail:         fmt.Sprintf("deepen_bond cooldown active (%dm remaining)", left),
				}
			}
		}
		trustDelta = 8
		priorLoad := modern.ChannelLoad(pc.ReliefUsage, "deepen_bond")
		relRes := modern.ComputeEffectiveRelief(modern.ReliefEventShock{
			ID:             "deepen_bond",
			Channel:        "deepen_bond",
			ImmediateDelta: -4.0,
			DRAlpha:        0.50,
			DRGamma:        1.20,
			DRFloor:        0.25,
			Source:         kernel.NewTextRef("modern.delta.stress", nil),
		}, priorLoad, pc.MonthlyRepeatableReliefUsed, pc.MonthlyTotalReliefUsed)
		stressDiff = relRes.AppliedImmediate
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown social_action kind %q", ErrInvalidCommand, p.Kind)
	}

	deltas := []PlanDelta{{
		Label:    kernel.NewTextRef("modern.delta.trust", nil),
		Before:   "-",
		After:    fmt.Sprintf("+%.0f%%", trustDelta),
		Delta:    h.eng.RenderTextRef("en", kernel.NewTextRef("modern.social_kind."+p.Kind, nil)),
		DeltaRef: textRefPtr("modern.social_kind."+p.Kind, nil),
	}}
	if gift > 0 {
		balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore-gift, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(gift, cc.Currency),
		})
	}
	return ActionPlan{
		CommandType:      CmdSocialAction,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: socialActionPlan{
			ActorID:    actor.ID,
			TargetID:   target.ID,
			Kind:       p.Kind,
			Currency:   cc.Currency,
			GiftAmount: gift,
			TrustDelta: trustDelta,
			StressDiff: stressDiff,
			RepDelta:   repDelta,
			DepthUSD:   city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *socialActionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(socialActionPlan)
	if !ok {
		return fmt.Errorf("%w: invalid social_action plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.GiftAmount > 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TargetID, p.Currency, p.Currency, p.GiftAmount, depth, "social:gift"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+p.StressDiff, 0, 100)
	actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+p.RepDelta, -100, 100)
	switch p.Kind {
	case "deepen_bond":
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); ok {
			if pc.CommandCooldowns == nil {
				pc.CommandCooldowns = make(map[string]kernel.Tick)
			}
			pc.CommandCooldowns[fmt.Sprintf("deepen_bond:%d", p.TargetID)] = ws.Clock.Tick + 3
			pc.ReliefUsage, _ = modern.IncrementReliefUsage(pc.ReliefUsage, "deepen_bond")
			pc.MonthlyRepeatableReliefUsed += math.Abs(p.StressDiff)
			pc.MonthlyTotalReliefUsed += math.Abs(p.StressDiff)
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
	case "gift_support":
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); ok {
			if pc.CommandCooldowns == nil {
				pc.CommandCooldowns = make(map[string]kernel.Tick)
			}
			pc.CommandCooldowns[fmt.Sprintf("gift_support:%d", p.TargetID)] = ws.Clock.Tick + 6
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
	}

	// Boost existing outgoing relationship edge (including birth family, romantic, authority, & work edges) or create RelFriend.
	updated := false
	for _, kind := range v130AllOutgoingRelKinds {
		if ids := ws.Graph.FindBetween(p.ActorID, p.TargetID, kind); len(ids) > 0 {
			rel := ws.Graph.Get(ids[0])
			rel.Strength = clampFloat(rel.Strength+p.TrustDelta, 0, 100)
			if rel.Meta == nil {
				rel.Meta = make(map[string]float64)
			}
			rel.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
			rel.Meta[modern.MetaLastActionTick] = float64(ws.Clock.Tick)
			if p.Kind == "gift_support" || p.Kind == "mentor_intro" {
				rel.Meta[modern.MetaFavor] = clampFloat(rel.Meta[modern.MetaFavor]+0.5, -10, 10)
			}
			updated = true
			break
		}
	}
	if !updated {
		ws.Graph.Add(kernel.Relation{
			From: p.ActorID, To: p.TargetID, Kind: kernel.RelFriend,
			Strength: clampFloat(40+p.TrustDelta, 0, 100), CreatedAt: ws.Clock.Tick,
		})
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.social_action", map[string]kernel.ParamValue{
		"Kind":   kernel.RefParam(kernel.NewTextRef("modern.social_kind."+p.Kind, nil)),
		"Target": kernel.EntityParam(p.TargetID),
	}), nil)
	return nil
}

// --- 2. Marry ---

type MarryPayload struct {
	TargetID            kernel.EntityID `json:"target_id"`
	Prenup              bool            `json:"prenup,omitempty"`
	WeddingTier         string          `json:"wedding_tier,omitempty"` // courthouse | modest | lavish
	Honeymoon           bool            `json:"honeymoon,omitempty"`
	SurnameChoice       string          `json:"surname_choice,omitempty"`        // keep | take_partner | partner_takes_actor | both_hyphenate | matrilineal
	PayCulturalTransfer bool            `json:"pay_cultural_transfer,omitempty"` // optional bride price / dowry / prompt mahr
	MahrDeferredLocal   kernel.Amount   `json:"mahr_deferred_local,omitempty"`   // optional Islamic deferred mahr obligation
	FirstWifeConsent    bool            `json:"first_wife_consent,omitempty"`    // required where statutory polygyny notice applies
}

type marryPlan struct {
	ActorID           kernel.EntityID
	TargetID          kernel.EntityID
	PartnerRel        kernel.RelationID
	CityID            kernel.EntityID
	CtryID            kernel.EntityID
	Currency          kernel.ResourceID
	TreasuryID        kernel.EntityID
	HHPoolID          kernel.EntityID
	DepthUSD          kernel.Amount
	PrenupFee         kernel.Amount
	RegFee            kernel.Amount
	WeddingTier       string
	Honeymoon         bool
	CeremonyFee       kernel.Amount
	HoneymoonFee      kernel.Amount
	ApplyPrenup       bool
	SurnameChoice     string
	CulturalCustomKey string
	CulturalFee       kernel.Amount
	MahrDeferredLocal kernel.Amount
	IsPolygyny        bool
}

type marryHandler struct{ eng *Engine }

func (h *marryHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p MarryPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot marry while incarcerated",
		}
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: fmt.Sprintf("marriage requires age 18+ (current age %d)", pc.AgeYears),
		}
	}
	activeSpouses := modern.CountActiveLegalSpouses(state, actor.ID)
	legalLimit := modern.LegalMarriageLimitFor(cc.ISO3, pc)
	isPolygyny := false
	if activeSpouses >= legalLimit {
		detail := "already_married"
		if legalLimit > 1 {
			detail = "modern.err.polygyny_limit_reached"
		}
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted,
			Detail: detail,
		}
	}
	if activeSpouses > 0 {
		isPolygyny = true
		if modern.RequiresFirstWifeNotice(cc.ISO3) && !p.FirstWifeConsent {
			return ActionPlan{}, &ActionBlockedError{
				Code:   "modern.err.polygyny_notice_required",
				Status: wire.ActionStatusPrereq,
				Detail: "modern.err.polygyny_notice_required",
			}
		}
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
		minMaint := modern.PolygynyMaintenanceMinMonthly(scaledWage, activeSpouses)
		car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
		actorIncome := kernel.Amount(0)
		if hasCar && car.EmployerID != 0 {
			actorIncome = modern.ConvertCurrencyFX(state, car.MonthlySalary, car.Currency, cc.Currency)
		}
		if actorIncome < minMaint && state.Ledger.Balance(actor.ID, cc.Currency) < minMaint*12 {
			return ActionPlan{}, &ActionBlockedError{
				Code:          "modern.err.polygyny_maintenance_shortfall",
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: minMaint,
				RequiredCcy:   cc.Currency,
				Detail:        "modern.err.polygyny_maintenance_shortfall",
			}
		}
	}
	if p.TargetID == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Engaged partner",
			PrereqTextRU: "Помолвка",
			Detail:       "marry_requires_partner",
		}
	}
	target := state.Entities.Get(p.TargetID)
	if target == nil || target.Kind != kernel.KindPerson || target.ID == actor.ID {
		return ActionPlan{}, fmt.Errorf("%w: invalid spouse target %d", ErrInvalidCommand, p.TargetID)
	}
	if !target.Alive {
		return ActionPlan{}, fmt.Errorf("%w: cannot marry a deceased person", ErrInvalidCommand)
	}
	tpc, hasTPC, _ := kernel.GetComponent[modern.PersonComponent](target, h.eng.Components, modern.CompPerson)
	if !hasTPC || tpc.AgeYears < 18 {
		return ActionPlan{}, fmt.Errorf("%w: spouse must be at least age 18", ErrInvalidCommand)
	}
	if modern.HasForbiddenRomanticEdgeInCountry(state.Graph, actor.ID, target.ID, cc.ISO3) {
		return ActionPlan{}, fmt.Errorf("%w: cannot marry a close blood relative", ErrInvalidCommand)
	}
	modern.EnsurePersonIdentity(state.Seed, actor.ID, &pc)
	modern.EnsurePersonIdentity(state.Seed, target.ID, &tpc)
	if !modern.AreRomanticallyCompatible(pc, tpc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.orientation_mismatch",
			Status: wire.ActionStatusBlocked,
			Detail: "target orientation or gender does not match",
		}
	}
	var regFee kernel.Amount
	if modern.IsSameSexCouple(pc, tpc) {
		canMarry, canCivil := modern.CanEnterSameSexUnion(cc.ISO3)
		if !canMarry {
			if cc.ISO3 == "ISR" {
				scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
				regFee, _ = kernel.MulDiv(scaledWage, 15, 100)
				if regFee < 100 {
					regFee = 100
				}
			} else if canCivil {
				return ActionPlan{}, &ActionBlockedError{
					Status:    wire.ActionStatusPrereq,
					PrereqKey: "modern.prereq.civil_union_rec",
					Detail:    "modern.err.use_civil_union",
				}
			} else {
				cityDefID := ""
				if cEnt := state.Entities.Get(pc.ResidenceCityID); cEnt != nil {
					cityDefID = cEnt.DefID
				}
				eff := modern.EffectiveUnionTierForCity(cc.ISO3, cityDefID)
				errKey := "modern.err.samesex_union_not_recognized"
				if eff == modern.UnionCriminalizedPrison || eff == modern.UnionCriminalizedCapital {
					errKey = "modern.err.samesex_union_criminalized"
				}
				return ActionPlan{}, &ActionBlockedError{
					Status: wire.ActionStatusBlocked,
					Detail: errKey,
				}
			}
		}
	}
	partnerIDs := state.Graph.FindBetween(actor.ID, target.ID, kernel.RelPartner)
	if len(partnerIDs) == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Engagement",
			PrereqTextRU: "Помолвка",
			Detail:       "marry_requires_engagement",
		}
	}
	rel := state.Graph.Get(partnerIDs[0])
	if rel == nil {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Engagement",
			PrereqTextRU: "Помолвка",
			Detail:       "marry_requires_engagement",
		}
	}
	st := modern.RelationStage(rel)
	eligible := st == modern.StageEngaged || ((st == modern.StageCohabiting || st == modern.StageCohabitingCommon || st == modern.StageExclusive) && rel.Strength >= 75)
	if !eligible {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Engagement",
			PrereqTextRU: "Помолвка",
			Detail:       "marry_requires_engagement",
		}
	}

	var prenupFee kernel.Amount
	applyPrenup := p.Prenup && !modern.HasRelationTag(rel, "prenup")
	if applyPrenup {
		prenupFee = prenupDraftFee(state, city, cc)
	}
	weddingTier := modern.NormalizeWeddingTier(p.WeddingTier)
	var ceremonyFee, honeymoonFee kernel.Amount
	if cerUSD := modern.WeddingCeremonyUSD(weddingTier); cerUSD > 0 {
		ceremonyFee, _ = h.eng.actorHealthServiceCost(state, actor, &city, &cc, cerUSD, false)
	}
	if p.Honeymoon {
		honeymoonFee, _ = h.eng.actorHealthServiceCost(state, actor, &city, &cc, modern.HoneymoonBaseUSD, false)
	}
	var culturalCustomKey string
	var culturalFee, mahrDeferred kernel.Amount
	if spec, hasCust := modern.LookupCulturalMarriageTransfer(cc.ISO3, pc.ReligionID); hasCust {
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
		if p.PayCulturalTransfer {
			culturalCustomKey = spec.CustomKey
			culturalFee, _ = kernel.MulDiv(scaledWage, int64(math.Round(spec.DefaultWageMult*100)), 100)
			if culturalFee < 100 {
				culturalFee = 100
			}
		}
		if spec.HasDeferredMahr && p.MahrDeferredLocal > 0 {
			mahrDeferred = p.MahrDeferredLocal
		}
	}
	totalCashOut := prenupFee + regFee + ceremonyFee + honeymoonFee + culturalFee
	if totalCashOut > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, totalCashOut) {
		detail := "insufficient funds for prenuptial drafting"
		if regFee > 0 && prenupFee == 0 && ceremonyFee == 0 && honeymoonFee == 0 {
			detail = "insufficient funds for foreign marriage registration"
		} else if ceremonyFee+honeymoonFee > 0 {
			detail = "insufficient funds for wedding ceremony"
		}
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: totalCashOut,
			RequiredCcy:   cc.Currency,
			Detail:        detail,
		}
	}

	deltas := []PlanDelta{{
		Label:     kernel.NewTextRef("modern.delta.family", nil),
		Before:    "Engaged",
		BeforeRef: textRefPtr("modern.stage.engaged", nil),
		After:     "Married",
		AfterRef:  textRefPtr("modern.stage.married", nil),
		Delta:     "+Spouse",
		DeltaRef:  textRefPtr("modern.rel.spouse", map[string]kernel.ParamValue{targetGenderParamKey: kernel.IntParam(int64(p.TargetID))}), // #nosec G115 -- EntityID fits in int64
	}}
	// v2.14.0 D4: Pre-Wedding Financial Disclosure Card inside CmdMarry preview.
	if partnerEnt := state.Entities.Get(p.TargetID); partnerEnt != nil {
		partnerCash := state.Ledger.Balance(partnerEnt.ID, cc.Currency)
		var partnerDebt kernel.Amount
		for _, lid := range modern.SortedLoanIDsForActor(state, partnerEnt.ID) {
			if lEnt := state.Entities.Get(lid); lEnt != nil && lEnt.Alive {
				if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan); okL && lc.RemainingPrincipal > 0 {
					partnerDebt += modern.ConvertCurrencyFX(state, lc.RemainingPrincipal, lc.Currency, cc.Currency)
				}
			}
		}
		partnerCredit := partnerEnt.BaseStats["core:stat:credit_score"]
		if partnerCredit <= 0 {
			partnerCredit = 650
		}
		prenupLabel := "Joint marital pool"
		if p.Prenup || modern.HasRelationTag(rel, "prenup") {
			prenupLabel = "Prenup protected"
		}
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.prewedding_disclosure", nil),
			Before: fmt.Sprintf("Cash %s · Debt %s", h.eng.FormatDisplayMoney(partnerCash, cc.Currency), h.eng.FormatDisplayMoney(partnerDebt, cc.Currency)),
			After:  fmt.Sprintf("Credit %.0f · %s", partnerCredit, prenupLabel),
			Delta:  prenupLabel,
		})
	}
	if totalCashOut > 0 {
		balB := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balB, cc.Currency),
			After:  h.eng.FormatDisplayMoney(balB-totalCashOut, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(totalCashOut, cc.Currency),
		})
	}

	return ActionPlan{
		CommandType:      CmdMarry,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: marryPlan{
			ActorID:           actor.ID,
			TargetID:          p.TargetID,
			PartnerRel:        rel.ID,
			CityID:            pc.ResidenceCityID,
			CtryID:            pc.ResidenceCountryID,
			Currency:          cc.Currency,
			TreasuryID:        cc.TreasuryID,
			HHPoolID:          cc.HouseholdPoolID,
			DepthUSD:          city.MonthlyDepthUSD,
			PrenupFee:         prenupFee,
			RegFee:            regFee,
			WeddingTier:       weddingTier,
			Honeymoon:         p.Honeymoon,
			CeremonyFee:       ceremonyFee,
			HoneymoonFee:      honeymoonFee,
			ApplyPrenup:       applyPrenup,
			SurnameChoice:     modern.NormalizeSurnameChoice(p.SurnameChoice),
			CulturalCustomKey: culturalCustomKey,
			CulturalFee:       culturalFee,
			MahrDeferredLocal: mahrDeferred,
			IsPolygyny:        isPolygyny,
		},
	}, nil
}

func (h *marryHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(marryPlan)
	if !ok {
		return fmt.Errorf("%w: invalid marry plan", ErrInvalidCommand)
	}
	ws := ctx.State
	spouseID := p.TargetID
	if p.ApplyPrenup && p.PrenupFee > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.PrenupFee, depth, "legal:prenup"); err != nil {
			return err
		}
	}
	if p.RegFee > 0 && p.TreasuryID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.RegFee, depth, "legal:foreign_marriage_reg"); err != nil {
			return err
		}
	}
	if p.CeremonyFee > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CeremonyFee, depth, "life:wedding_ceremony"); err != nil {
			return err
		}
	}
	if p.HoneymoonFee > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.HoneymoonFee, depth, "life:honeymoon"); err != nil {
			return err
		}
	}
	if p.CulturalFee > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CulturalFee, depth, "life:cultural_marriage_transfer"); err != nil {
			return err
		}
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.cultural_marriage_transfer", map[string]kernel.ParamValue{
			"Custom": kernel.RefParam(kernel.NewTextRef("modern.marriage_custom."+p.CulturalCustomKey, nil)),
			"Target": kernel.EntityParam(spouseID),
		}), nil)
	}
	oldStrength := 80.0
	oldRom := 75.0
	oldCompat := 0.0
	oldChem := 0.0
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
		if modern.HasRelationTag(rel, "cohabiting_home") {
			preservedTags = append(preservedTags, "cohabiting_home")
		}
		if modern.HasRelationTag(rel, "was_boss") {
			preservedTags = append(preservedTags, "was_boss")
		}
		if modern.HasRelationTag(rel, "prenup") || p.ApplyPrenup {
			preservedTags = append(preservedTags, "prenup")
		}
		if modern.HasRelationTag(rel, "discreet_mode") {
			preservedTags = append(preservedTags, "discreet_mode")
		}
		if modern.HasRelationTag(rel, "discreet_opt_out") {
			preservedTags = append(preservedTags, "discreet_opt_out")
		}
		ws.Graph.Remove(p.PartnerRel)
	}
	if p.ApplyPrenup && oldStrength < 70 {
		oldStrength = clampFloat(oldStrength-6, 0, 100)
	}
	preservedTags = appendUniqueTag(preservedTags, modern.StageMarried)
	if p.IsPolygyny {
		preservedTags = appendUniqueTag(preservedTags, modern.TagPolygynyWife)
	}

	startNW := modern.EstimateNetWorthUSD(ws, ctx.Components, p.ActorID) + modern.EstimateNetWorthUSD(ws, ctx.Components, spouseID)
	meta := map[string]float64{
		"co_ownership":               1,
		modern.MetaMaritalStartNWUSD: float64(startNW),
		modern.MetaRomance:           clampFloat(oldRom, 0, 100),
		modern.MetaCompatibility:     oldCompat,
		modern.MetaChemistry:         oldChem,
		modern.MetaStageSince:        float64(ws.Clock.Tick),
		modern.MetaLastInteractTick:  float64(ws.Clock.Tick),
	}
	isRemarriage := len(ws.Graph.Outgoing(p.ActorID, kernel.RelExSpouse)) > 0
	bondBonus := modern.WeddingBondDelta(p.WeddingTier)
	ws.Graph.Add(kernel.Relation{
		From: p.ActorID, To: spouseID, Kind: kernel.RelSpouse,
		Symmetric: true, Strength: clampFloat(math.Max(oldStrength, 80)+bondBonus, 80, 100), CreatedAt: ws.Clock.Tick,
		Tags: preservedTags,
		Meta: meta,
	})
	modern.WireInLawEdges(ws, p.ActorID, spouseID)
	if actor := ws.Entities.Get(p.ActorID); actor != nil {
		if repDelta := modern.WeddingReputationDelta(p.WeddingTier); repDelta > 0 {
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+repDelta, -100, 100)
		}
		if syncAutoPausedDatingProfile(ws, ctx.Components, actor) {
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dating_profile_paused", nil), nil)
		}
		if spEnt := ws.Entities.Get(spouseID); spEnt != nil {
			apc, hasA, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
			spc, hasS, _ := kernel.GetComponent[modern.PersonComponent](spEnt, ctx.Components, modern.CompPerson)
			iso := ""
			if cEnt := ws.Entities.Get(p.CtryID); cEnt != nil {
				if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC {
					iso = cc.ISO3
				}
			}
			if hasA && hasS {
				if applyMaritalSurnameChoice(ws, ctx.Components, actor, &apc, spEnt, &spc, iso, p.SurnameChoice) && p.SurnameChoice != "" {
					ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.surname_changed", nil), nil)
				}
				if p.MahrDeferredLocal > 0 {
					apc.MahrDeferredAmount += p.MahrDeferredLocal
					apc.MahrCurrency = p.Currency
					apc.MahrCreditorID = spouseID
					_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, apc)
					ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.mahr_contracted", map[string]kernel.ParamValue{
						"Target": kernel.EntityParam(spouseID),
					}), nil)
				}
			}
			if hasA && hasS && apc.ReligionID != "" && spc.ReligionID != "" && apc.ReligionID != spc.ReligionID {
				prof, _ := modern.CountryReligionProfileFor(iso)
				highObs := apc.Religiosity == string(modern.ReligiosityObservant) || apc.Religiosity == string(modern.ReligiosityDevout) ||
					spc.Religiosity == string(modern.ReligiosityObservant) || spc.Religiosity == string(modern.ReligiosityDevout)
				if (highObs || prof.CivilInterfaithBar) && len(ws.PendingInterrupts) == 0 && ws.StoryletCooldowns[modern.StoryletRomanceInterfaithMarriage] <= ws.Clock.Tick {
					ws.StoryletCooldowns[modern.StoryletRomanceInterfaithMarriage] = ws.Clock.Tick + 24
					ws.EnqueueInterrupt(kernel.PendingInterrupt{
						ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRomanceInterfaithMarriage, ws.Clock.Tick),
						StoryletID: modern.StoryletRomanceInterfaithMarriage,
						Tick:       ws.Clock.Tick,
						PhaseOrder: int(kernel.PhasePlayer),
						EventSeq:   ws.NextEventSeq(),
						TargetID:   spouseID,
						Title:      kernel.NewTextRef("modern.story.interfaith_marriage.title", nil),
						Body:       kernel.NewTextRef("modern.story.interfaith_marriage.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(spouseID)}),
						Choices: []kernel.InterruptChoice{
							{ID: "mutual_respect", Label: kernel.NewTextRef("modern.story.interfaith_marriage.choice_mutual", nil)},
							{ID: "agree_upbringing", Label: kernel.NewTextRef("modern.story.interfaith_marriage.choice_upbringing", nil)},
							{ID: "voluntary_conversion", Label: kernel.NewTextRef("modern.story.interfaith_marriage.choice_convert", nil)},
						},
					})
				}
			}
		}
	}
	shock := modern.ReliefShockMarriage(isRemarriage)
	mult := modern.WeddingReliefMultiplier(p.WeddingTier, p.Honeymoon)
	shock.ImmediateDelta *= mult
	shock.AfterglowPeak *= mult
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventReliefShock,
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextEventSeq(),
		SourceID: p.ActorID,
		Payload: modern.ReliefShockPayload{
			PersonID: p.ActorID,
			Key:      "marriage",
			Shock:    shock,
		},
	})
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.married", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(spouseID),
	}), nil)
	if p.WeddingTier != "" && p.WeddingTier != modern.WeddingTierCourthouse {
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.wedding_ceremony", map[string]kernel.ParamValue{
			"Tier":   kernel.RefParam(kernel.NewTextRef("modern.wedding.tier."+p.WeddingTier, nil)),
			"Target": kernel.EntityParam(spouseID),
		}), nil)
	}
	if p.Honeymoon {
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.honeymoon", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(spouseID),
		}), nil)
	}
	return nil
}

// --- 3. Divorce Overhaul (v0.12.1 Marital Property Law, Prenups, Alimony & Ex-Spouse Preservation) ---

type DivorcePayload struct {
	SpouseID      kernel.EntityID `json:"spouse_id"`
	Mode          string          `json:"mode,omitempty"`           // "" | "amicable" | "contested" | "annulment" | "khula"
	CustodyPref   string          `json:"custody_pref,omitempty"`   // "" | "shared" | "primary_actor" | "primary_other"
	SurnameChoice string          `json:"surname_choice,omitempty"` // "" | "keep" | "revert_birth"
}

type divorcePropertySettlement struct {
	PropertyID      kernel.EntityID
	RelID           kernel.RelationID
	CityID          kernel.EntityID
	Currency        kernel.ResourceID
	HHPoolID        kernel.EntityID
	TreasuryID      kernel.EntityID
	LenderID        kernel.EntityID
	LoanEntityID    kernel.EntityID
	LoanContractID  kernel.ContractID
	Buyout          bool
	GrossValue      kernel.Amount
	NetProceeds     kernel.Amount
	SpouseProceeds  kernel.Amount
	ActorTransfer   kernel.Amount
	TaxArrears      kernel.Amount
	LoanPayoff      kernel.Amount
	WasPrimary      bool
	OccupiedByBizID kernel.EntityID
}

type divorcePlan struct {
	ActorID             kernel.EntityID
	SpouseID            kernel.EntityID
	RelID               kernel.RelationID
	Mode                string
	CustodyPref         string
	CustodyOdds         float64
	MinorChildIDs       []kernel.EntityID
	YoungestBirthTick   kernel.Tick
	ActorIncome         kernel.Amount
	SpouseIncome        kernel.Amount
	Currency            kernel.ResourceID
	HHPoolID            kernel.EntityID
	DepthUSD            kernel.Amount
	LegalFee            kernel.Amount
	SplitAmtLocal       kernel.Amount
	AlimonyLocal        kernel.Amount
	AlimonyMonths       int
	ChildSupportLocal   kernel.Amount
	ChildSupportPayer   kernel.EntityID
	ChildSupportPayee   kernel.EntityID
	PropertySettlements []divorcePropertySettlement
	SurnameChoice       string
	MahrSettlementLocal kernel.Amount
	MahrCurrency        kernel.ResourceID
}

type divorceHandler struct{ eng *Engine }

func (h *divorceHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p DivorcePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var edges []*kernel.Relation
	edges = append(edges, state.Graph.Outgoing(actor.ID, kernel.RelSpouse)...)
	edges = append(edges, state.Graph.Outgoing(actor.ID, kernel.RelCivilPartner)...)
	if len(edges) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: no active spouse", ErrInvalidCommand)
	}
	var chosen *kernel.Relation
	for _, e := range edges {
		st := modern.RelationStage(e)
		if st == modern.StageDivorced || st == modern.StageWidowed {
			continue
		}
		spEnt := state.Entities.Get(e.OtherEnd(actor.ID))
		if spEnt == nil || !spEnt.Alive {
			continue
		}
		if p.SpouseID == 0 || e.OtherEnd(actor.ID) == p.SpouseID {
			chosen = state.Graph.Get(e.ID)
			break
		}
	}
	if chosen == nil {
		return ActionPlan{}, fmt.Errorf("%w: no active spouse", ErrInvalidCommand)
	}
	spouseID := chosen.OtherEnd(actor.ID)
	spouseEnt := state.Entities.Get(spouseID)
	spc, _, _ := kernel.GetComponent[modern.PersonComponent](spouseEnt, h.eng.Components, modern.CompPerson)

	law := modern.MaritalLawProfileForISO(cc.ISO3)
	stage := modern.RelationStage(chosen)
	hasBetrayalScar := kernel.Tick(chosen.Meta[modern.MetaBetrayalScarUntil]) > state.Clock.Tick
	foreignSpouse := spc.CitizenshipCountryID != 0 && pc.CitizenshipCountryID != 0 && spc.CitizenshipCountryID != pc.CitizenshipCountryID

	mode := p.Mode
	if mode != "" && mode != "amicable" && mode != "contested" && mode != "annulment" && mode != modern.DivorceModeKhula {
		return ActionPlan{}, fmt.Errorf("%w: unknown divorce mode %q", ErrInvalidCommand, p.Mode)
	}
	if mode == modern.DivorceModeKhula && !modern.SupportsKhulaDivorce(cc.ISO3, pc.ReligionID, pc.BiologicalSex) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.khula_not_applicable",
			Status: wire.ActionStatusBlocked,
			Detail: "modern.err.khula_not_applicable",
		}
	}
	if law.DivorceAccess == modern.DivorceCivilBanned && !foreignSpouse && !modern.HasPersonalStatusDivorceException(cc.ISO3, modern.ReligionID(pc.ReligionID)) {
		if mode == "" {
			mode = "annulment"
		} else if mode != "annulment" {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Annulment Only",
				PrereqTextRU: "Аннулирование",
				Detail:       "divorce_phl_annulment",
			}
		}
	}
	switch mode {
	case "":
		if chosen.Strength >= 30 && !hasBetrayalScar && !(law.DivorceAccess == modern.DivorceFaultOrWait && stage != modern.StageSeparated && chosen.Strength < 60) {
			mode = "amicable"
		} else {
			mode = "contested"
		}
	case "amicable":
		if chosen.Strength < 30 || hasBetrayalScar {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Contested", PrereqTextRU: "Спорный развод", Detail: "divorce_wait_required"}
		}
		if law.DivorceAccess == modern.DivorceFaultOrWait && stage != modern.StageSeparated && chosen.Strength < 60 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Separated/Contested", PrereqTextRU: "Пауза/Спорный", Detail: "divorce_wait_required"}
		}
	}

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	startNWUSD := kernel.Amount(chosen.Meta[modern.MetaMaritalStartNWUSD])
	curActorNW := h.eng.NetWorthUSD(actor.ID)
	curSpouseNW := h.eng.NetWorthUSD(spouseID)
	maritalGainsUSD := (curActorNW + curSpouseNW) - startNWUSD
	if maritalGainsUSD < 0 {
		maritalGainsUSD = 0
	}
	fx := state.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	maritalGainsLocal := kernel.Amount(math.Round(float64(maritalGainsUSD) * fx))

	legalFee := modern.ComputeDivorceLegalFee(mode, maritalGainsLocal, scaledWage, pc.LegalDefenseTier)
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, legalFee) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: legalFee,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for divorce legal fees",
		}
	}

	hasPrenup := modern.HasRelationTag(chosen, "prenup")
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)
	idleDep := modern.NormalizeFinanceMode(soc.HouseholdFinanceMode) == modern.FinanceModePartnerSupported && soc.FinanceSupporterID == spouseID && pc.EnrolledDegree == ""
	shareFrac := modern.ComputeDivorceAssetShareFrac(law, hasPrenup, idleDep)

	splitAmtLocal, _ := kernel.MulDiv(maritalGainsLocal, int64(math.Round(shareFrac*1000)), 1000)
	if splitAmtLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, legalFee+splitAmtLocal) {
		lo, hi := kernel.Amount(0), splitAmtLocal
		best := kernel.Amount(0)
		for lo <= hi {
			mid := lo + (hi-lo)/2
			if canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, legalFee+mid) {
				best = mid
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
		splitAmtLocal = best
	}

	marriageMos := int(state.Clock.Tick - chosen.CreatedAt)
	if marriageMos < 0 {
		marriageMos = 0
	}
	var actorIncome, spouseIncome kernel.Amount
	if aCar, okAC, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); okAC && aCar.EmployerID != 0 {
		actorIncome = aCar.MonthlySalary
	}
	if sCar, okSC, _ := kernel.GetComponent[modern.CareerComponent](spouseEnt, h.eng.Components, modern.CompCareer); okSC && sCar.EmployerID != 0 {
		spouseIncome = sCar.MonthlySalary
	}
	alimonyAmt, alimonyMos := modern.ComputeAlimonyMonthly(marriageMos, actorIncome, spouseIncome, false)

	custodyPref := strings.ToLower(strings.TrimSpace(p.CustodyPref))
	if custodyPref == "" {
		custodyPref = modern.CustodyShared
	}
	if custodyPref != modern.CustodyShared && custodyPref != modern.CustodyPrimaryActor && custodyPref != modern.CustodyPrimaryOther {
		return ActionPlan{}, fmt.Errorf("%w: unknown custody_pref %q", ErrInvalidCommand, p.CustodyPref)
	}
	minorIDs, youngestBirthTick := sharedMinorChildrenForDivorce(state, h.eng.Components, actor.ID, spouseID, chosen.CreatedAt)
	custodyOdds := 1.0
	plannedCustody := custodyPref
	if mode == "contested" && len(minorIDs) > 0 {
		hasPrimaryHome := false
		for _, pe := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			if pEnt := state.Entities.Get(pe.To); pEnt != nil && pEnt.Alive && pEnt.Kind == kernel.KindProperty {
				if prop, okPr, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, h.eng.Components, modern.CompProperty); okPr && prop.IsPrimary && prop.CityID == pc.ResidenceCityID {
					hasPrimaryHome = true
					break
				}
			}
		}
		isCaregiver := modern.NormalizeFinanceMode(soc.HouseholdFinanceMode) == modern.FinanceModePartnerSupported
		custodyOdds = modern.ComputeContestedCustodyOdds(
			actorIncome, spouseIncome,
			actor.BaseStats["core:stat:health"], actor.BaseStats["core:stat:stress"],
			hasPrimaryHome, pc.LegalStatus == modern.LegalStatusIncarcerated, isCaregiver,
		)
		if custodyPref == modern.CustodyPrimaryActor && custodyOdds < 0.50 {
			plannedCustody = modern.CustodyShared
		}
	}
	csAmt, csPayer, csPayee := resolveDivorceChildSupport(plannedCustody, len(minorIDs), actor.ID, spouseID, actorIncome, spouseIncome)

	var propSettlements []divorcePropertySettlement
	var propBuyoutTotalUSD kernel.Amount
	totalActorUSD := legalFee + splitAmtLocal
	if fx > 0 {
		totalActorUSD = kernel.Amount(math.Round(float64(legalFee+splitAmtLocal) / fx))
	}
	availUSD := modern.ComputeLiquidUSD(state, actor.ID) - totalActorUSD
	var propEdges []*kernel.Relation
	for _, pe := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if pEnt := state.Entities.Get(pe.To); pEnt != nil && pEnt.Alive && pEnt.Kind == kernel.KindProperty {
			propEdges = append(propEdges, pe)
		}
	}
	slices.SortFunc(propEdges, func(a, b *kernel.Relation) int {
		return cmp.Compare(a.To, b.To)
	})
	for _, pe := range propEdges {
		pEnt := state.Entities.Get(pe.To)
		prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, h.eng.Components, modern.CompProperty)
		if !okP || prop.CoOwnerID != spouseID || prop.CoOwnerShareBps <= 0 || prop.CoOwnerShareBps >= 10_000 {
			continue
		}
		hhPool := cc.HouseholdPoolID
		treasuryID := cc.TreasuryID
		if cEnt := state.Entities.Get(prop.CityID); cEnt != nil {
			if pci, okCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, h.eng.Components, modern.CompCity); okCi {
				if pce := state.Entities.Get(pci.CountryID); pce != nil {
					if pcc, okCC, _ := kernel.GetComponent[modern.CountryComponent](pce, h.eng.Components, modern.CompCountry); okCC {
						if pcc.HouseholdPoolID != 0 {
							hhPool = pcc.HouseholdPoolID
						}
						if pcc.TreasuryID != 0 {
							treasuryID = pcc.TreasuryID
						}
					}
				}
			}
		}
		var loanEntID kernel.EntityID
		var loanContractID kernel.ContractID
		var lenderID kernel.EntityID
		var loanPayoff kernel.Amount
		if prop.LoanEntityID != 0 {
			loanEntID = prop.LoanEntityID
		} else {
			for _, lid := range modern.SortedLoanIDsForActor(state, actor.ID) {
				if lEnt := state.Entities.Get(lid); lEnt != nil && lEnt.Alive {
					if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan); okL && lc.CollateralEntityID == pe.To {
						loanEntID = lid
						break
					}
				}
			}
		}
		if loanEntID != 0 {
			if lEnt := state.Entities.Get(loanEntID); lEnt != nil && lEnt.Alive {
				if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan); okL {
					loanContractID = lc.ContractID
					lenderID = lc.LenderID
					loanPayoff = lc.RemainingPrincipal
					if lc.ContractID != 0 {
						if mc := state.Contracts.Get(lc.ContractID); mc != nil && mc.ArrearsAmount > 0 {
							loanPayoff += mc.ArrearsAmount
						}
					}
				}
			}
		}
		if lenderID == 0 {
			lenderID = hhPool
		}
		grossVal := prop.CurrentValue
		if grossVal <= 0 {
			grossVal = prop.PurchasePrice
		}
		netEq := max(grossVal-loanPayoff-prop.TaxArrears, 0)
		spouseEq, _ := kernel.MulDiv(netEq, prop.CoOwnerShareBps, 10_000)
		propFX := state.Ledger.FXRates[prop.Currency]
		if propFX <= 0 {
			propFX = 1.0
		}
		spouseEqUSD := kernel.Amount(math.Round(float64(spouseEq) / propFX))
		if availUSD >= spouseEqUSD+100 && grossVal >= loanPayoff+prop.TaxArrears {
			availUSD -= spouseEqUSD
			propBuyoutTotalUSD += spouseEqUSD
			propSettlements = append(propSettlements, divorcePropertySettlement{
				PropertyID:     pe.To,
				RelID:          pe.ID,
				CityID:         prop.CityID,
				Currency:       prop.Currency,
				LoanEntityID:   loanEntID,
				Buyout:         true,
				GrossValue:     grossVal,
				SpouseProceeds: spouseEq,
				WasPrimary:     prop.IsPrimary,
			})
			continue
		}
		closingFee, _ := kernel.MulDiv(grossVal, 6, 100)
		netProceeds := grossVal - closingFee
		distributable := netProceeds - loanPayoff - prop.TaxArrears
		spouseProc := kernel.Amount(0)
		settledLoan := loanPayoff
		if distributable >= 0 {
			spouseProc, _ = kernel.MulDiv(distributable, prop.CoOwnerShareBps, 10_000)
		} else {
			settledLoan = max(netProceeds-prop.TaxArrears, 0)
		}
		propSettlements = append(propSettlements, divorcePropertySettlement{
			PropertyID:      pe.To,
			RelID:           pe.ID,
			CityID:          prop.CityID,
			Currency:        prop.Currency,
			HHPoolID:        hhPool,
			TreasuryID:      treasuryID,
			LenderID:        lenderID,
			LoanEntityID:    loanEntID,
			LoanContractID:  loanContractID,
			Buyout:          false,
			GrossValue:      grossVal,
			NetProceeds:     netProceeds,
			SpouseProceeds:  spouseProc,
			ActorTransfer:   netProceeds - spouseProc,
			TaxArrears:      min(prop.TaxArrears, netProceeds),
			LoanPayoff:      settledLoan,
			WasPrimary:      prop.IsPrimary,
			OccupiedByBizID: prop.OccupiedByBusinessID,
		})
	}
	_ = propBuyoutTotalUSD

	totalCashOut := legalFee + splitAmtLocal
	afterBal := balBefore - totalCashOut
	if afterBal < 0 {
		afterBal = 0
	}
	deltas := []PlanDelta{{
		Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
		Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
		After:  h.eng.FormatDisplayMoney(afterBal, cc.Currency),
		Delta:  "-" + h.eng.FormatDisplayMoney(totalCashOut, cc.Currency),
	}}
	if alimonyAmt > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.alimony", nil),
			Before: h.eng.FormatDisplayMoney(0, cc.Currency),
			After:  h.eng.FormatDisplayMoney(alimonyAmt, cc.Currency),
			Delta:  fmt.Sprintf("%s (%dm)", h.eng.FormatDisplayMoney(alimonyAmt, cc.Currency), alimonyMos),
			DeltaRef: textRefPtr("modern.preview.alimony_dur", map[string]kernel.ParamValue{
				"Amount":   kernel.StrParam(h.eng.FormatDisplayMoney(alimonyAmt, cc.Currency)),
				"Duration": kernel.RefParam(FormatHumanDurationRef(alimonyMos)),
			}),
		})
	}
	if csAmt > 0 && csPayer == actor.ID {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.child_support", nil),
			Before: h.eng.FormatDisplayMoney(0, cc.Currency),
			After:  h.eng.FormatDisplayMoney(csAmt, cc.Currency),
			Delta:  fmt.Sprintf("-%s/mo", h.eng.FormatDisplayMoney(csAmt, cc.Currency)),
			DeltaRef: textRefPtr("modern.preview.minus_money_mo", map[string]kernel.ParamValue{
				"Amount": kernel.StrParam(h.eng.FormatDisplayMoney(csAmt, cc.Currency)),
			}),
		})
	}
	oddsDTO := &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true}
	if mode == "contested" && len(minorIDs) > 0 {
		oddsDTO = &wire.OddsBreakdownDTO{BaseRate: 0.50, FinalOdds: custodyOdds}
	}
	return ActionPlan{
		CommandType:      CmdDivorce,
		GuaranteedDeltas: deltas,
		Odds:             oddsDTO,
		InternalData: divorcePlan{
			ActorID:             actor.ID,
			SpouseID:            spouseID,
			RelID:               chosen.ID,
			Mode:                mode,
			CustodyPref:         custodyPref,
			CustodyOdds:         custodyOdds,
			MinorChildIDs:       minorIDs,
			YoungestBirthTick:   youngestBirthTick,
			ActorIncome:         actorIncome,
			SpouseIncome:        spouseIncome,
			Currency:            cc.Currency,
			HHPoolID:            cc.HouseholdPoolID,
			DepthUSD:            city.MonthlyDepthUSD,
			LegalFee:            legalFee,
			SplitAmtLocal:       splitAmtLocal,
			AlimonyLocal:        alimonyAmt,
			AlimonyMonths:       alimonyMos,
			ChildSupportLocal:   csAmt,
			ChildSupportPayer:   csPayer,
			ChildSupportPayee:   csPayee,
			PropertySettlements: propSettlements,
			SurnameChoice:       modern.NormalizeSurnameChoice(p.SurnameChoice),
			MahrSettlementLocal: func() kernel.Amount {
				if mode != modern.DivorceModeKhula && pc.MahrDeferredAmount > 0 && (pc.MahrCreditorID == 0 || pc.MahrCreditorID == spouseID) {
					return pc.MahrDeferredAmount
				}
				return 0
			}(),
			MahrCurrency: pc.MahrCurrency,
		},
	}, nil
}

func (h *divorceHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(divorcePlan)
	if !ok {
		return fmt.Errorf("%w: invalid divorce plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if p.LegalFee > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.LegalFee, depth, "divorce:legal_fee"); err != nil {
			return err
		}
	}
	if p.SplitAmtLocal > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.SpouseID, p.Currency, p.Currency, p.SplitAmtLocal, depth, "divorce:asset_split"); err != nil {
			return err
		}
	}
	var partitionedPrimary bool
	for _, ps := range p.PropertySettlements {
		pEnt := ws.Entities.Get(ps.PropertyID)
		if ps.Buyout {
			if ps.SpouseProceeds > 0 {
				if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.SpouseID, ps.Currency, p.Currency, ps.SpouseProceeds, depth, "divorce:property_buyout"); err != nil {
					return err
				}
			}
			if pEnt != nil && pEnt.Alive {
				if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, ctx.Components, modern.CompProperty); okP {
					prop.CoOwnerID = 0
					prop.CoOwnerShareBps = 0
					prop.JointMortgage = false
					_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompProperty, prop)
				}
			}
			if ps.LoanEntityID != 0 {
				if lEnt := ws.Entities.Get(ps.LoanEntityID); lEnt != nil && lEnt.Alive {
					if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, ctx.Components, modern.CompLoan); okL {
						lc.CoBorrowerID = 0
						lc.CoBorrowerShareBps = 0
						_ = kernel.SetComponent(lEnt, ctx.Components, modern.CompLoan, lc)
					}
				}
			}
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.divorce_property_split", map[string]kernel.ParamValue{
				"Property": kernel.EntityParam(ps.PropertyID),
				"Target":   kernel.EntityParam(p.SpouseID),
				"Amount":   kernel.MoneyValParam(ps.SpouseProceeds, ps.Currency),
			}), nil)
			continue
		}

		// Forced partition sale.
		if ps.ActorTransfer > 0 && ps.HHPoolID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, ps.HHPoolID, p.ActorID, ps.Currency, ps.ActorTransfer, "divorce:property_partition_sale", true); err != nil {
				return err
			}
		}
		if ps.SpouseProceeds > 0 && ps.HHPoolID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, ps.HHPoolID, p.SpouseID, ps.Currency, ps.SpouseProceeds, "divorce:property_partition_spouse", true); err != nil {
				return err
			}
		}
		if ps.TaxArrears > 0 && ps.TreasuryID != 0 {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, ps.TreasuryID, ps.Currency, p.Currency, ps.TaxArrears, depth, "property:tax_arrears_divorce")
		}
		if ps.LoanPayoff > 0 && ps.LenderID != 0 {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, ps.LenderID, ps.Currency, p.Currency, ps.LoanPayoff, depth, "loan:divorce_partition_payoff")
		}
		if ps.LoanEntityID != 0 {
			if lEnt := ws.Entities.Get(ps.LoanEntityID); lEnt != nil {
				if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, ctx.Components, modern.CompLoan); okL {
					lc.RemainingPrincipal = 0
					lc.CoBorrowerID = 0
					lc.CoBorrowerShareBps = 0
					_ = kernel.SetComponent(lEnt, ctx.Components, modern.CompLoan, lc)
				}
				lEnt.Alive = false
			}
		}
		if ps.LoanContractID != 0 {
			if mc := ws.Contracts.Get(ps.LoanContractID); mc != nil {
				mc.Active = false
				mc.ArrearsAmount = 0
				ws.Contracts.RebuildIndexes()
			}
		}
		if ps.OccupiedByBizID != 0 {
			if bEnt := ws.Entities.Get(ps.OccupiedByBizID); bEnt != nil && bEnt.Alive {
				if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, ctx.Components, modern.CompFirm); hasF && fc.PremisesPropertyID == ps.PropertyID {
					fc.PremisesPropertyID = 0
					_ = kernel.SetComponent(bEnt, ctx.Components, modern.CompFirm, fc)
				}
			}
		}
		ws.Graph.Remove(ps.RelID)
		if pEnt != nil {
			pEnt.Alive = false
		}
		if ps.WasPrimary {
			partitionedPrimary = true
		}
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.divorce_property_split", map[string]kernel.ParamValue{
			"Property": kernel.EntityParam(ps.PropertyID),
			"Target":   kernel.EntityParam(p.SpouseID),
			"Amount":   kernel.MoneyValParam(ps.SpouseProceeds, ps.Currency),
		}), nil)
	}
	if partitionedPrimary {
		if act := ws.Entities.Get(p.ActorID); act != nil {
			if apc, okP, _ := kernel.GetComponent[modern.PersonComponent](act, ctx.Components, modern.CompPerson); okP &&
				apc.HousingMode == modern.HousingOwnedPrimary && !h.eng.actorOwnsPrimaryHome(p.ActorID, apc.ResidenceCityID) {
				if actorHasLivingLocalParent(ws, ctx.Components, p.ActorID, apc.ResidenceCityID) {
					apc.HousingMode = modern.HousingParents
				} else {
					apc.HousingMode = modern.HousingRoommates
				}
				_ = kernel.SetComponent(act, ctx.Components, modern.CompPerson, apc)
			}
		}
	}

	var keptTags []string
	var compat, chem float64
	if rel := ws.Graph.Get(p.RelID); rel != nil {
		if orig := modern.RelationOrigin(rel); orig != "" {
			keptTags = append(keptTags, "origin:"+orig)
		}
		compat = rel.Meta[modern.MetaCompatibility]
		chem = rel.Meta[modern.MetaChemistry]
		ws.Graph.Remove(p.RelID)
	}
	keptTags = appendUniqueTag(keptTags, modern.StageDivorced)
	exStrength := 35.0
	baseShock := 12.0
	switch p.Mode {
	case "contested":
		exStrength = 10.0
		baseShock = 26.0
	case "annulment":
		exStrength = 25.0
		baseShock = 16.0
	}
	ws.Graph.Add(kernel.Relation{
		From: p.ActorID, To: p.SpouseID, Kind: kernel.RelExSpouse, Symmetric: true,
		Strength: exStrength, CreatedAt: ws.Clock.Tick, Tags: keptTags,
		Meta: map[string]float64{
			modern.MetaCompatibility:    compat,
			modern.MetaChemistry:        chem,
			modern.MetaStageSince:       float64(ws.Clock.Tick),
			modern.MetaLastInteractTick: float64(ws.Clock.Tick),
		},
	})

	if p.AlimonyLocal > 0 && p.AlimonyMonths > 0 {
		ws.Contracts.Add(kernel.Contract{
			Kind:      "alimony",
			Direction: kernel.DirectionOutflow,
			Priority:  kernel.PriorityEssential,
			Payer:     p.ActorID,
			Payee:     p.SpouseID,
			Resource:  p.Currency,
			Amount:    p.AlimonyLocal,
			OnDefault: kernel.DefaultAccrueArrears,
			Source:    kernel.NewTextRef("modern.delta.alimony", nil),
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: ws.Clock.Tick + kernel.Tick(p.AlimonyMonths),
			Active:    true,
		})
	}

	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: missing actor entity", ErrInvalidCommand)
	}
	// v2.15.0 E4: Islamic Khula release vs deferred Mahr settlement & optional revert_birth SurnameChoice.
	if apc, okA, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okA {
		if p.Mode == modern.DivorceModeKhula {
			if apc.MahrDeferredAmount > 0 && (apc.MahrCreditorID == 0 || apc.MahrCreditorID == p.SpouseID) {
				apc.MahrDeferredAmount = 0
				apc.MahrCreditorID = 0
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, apc)
			}
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.khula_divorce", map[string]kernel.ParamValue{
				"Target": kernel.EntityParam(p.SpouseID),
			}), nil)
		} else if p.MahrSettlementLocal > 0 {
			mCcy := p.MahrCurrency
			if mCcy == "" {
				mCcy = p.Currency
			}
			if canAffordWithAutoFX(ws, p.ActorID, mCcy, p.Currency, p.MahrSettlementLocal) {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.SpouseID, mCcy, p.Currency, p.MahrSettlementLocal, depth, "divorce:mahr_settlement")
			}
			apc.MahrDeferredAmount = 0
			apc.MahrCreditorID = 0
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, apc)
		}
		if p.SurnameChoice == modern.SurnameRevertBirth {
			if applyMaritalSurnameChoice(ws, ctx.Components, actor, &apc, nil, &modern.PersonComponent{}, "", modern.SurnameRevertBirth) {
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.surname_changed", nil), nil)
			}
		}
	}
	deactivateSocialContractKind(ws, actor.ID, "couples_counseling")
	deactivateSocialContractKind(ws, actor.ID, "ldr_travel")
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	soc.HouseholdFinanceMode = modern.FinanceModeSeparate
	soc.FinanceSupporterID = 0
	soc.ActiveDisputes = modern.RemoveDispute(soc.ActiveDisputes, p.SpouseID)
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)

	divShock := baseShock
	if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); ok {
		divShock = modern.StressEventShock(baseShock, pc.Innate, pc.CongenitalTraits, pc.CrisisAdaptation)
		bwPen := 2
		if p.Mode == "contested" {
			bwPen = 4
		}
		pc.ActiveTraumas = modern.UpsertTrauma(pc.ActiveTraumas, modern.StressTrauma{
			ID:            fmt.Sprintf("divorce:%d", p.SpouseID),
			Kind:          "divorce",
			SourceKey:     "modern.delta.stress",
			TargetID:      p.SpouseID,
			InitialLoad:   12.0,
			HalfLifeMo:    4.0,
			StartTick:     ws.Clock.Tick,
			ExpiresTick:   ws.Clock.Tick + 12,
			BWPenalty:     bwPen,
			BWExpiresTick: ws.Clock.Tick + 2,
		}, ws.Clock.Tick)
		// v0.14.1: Divorce within 24 months places conditional Spousal Visa under 3m status review.
		for i := range pc.ActiveVisas {
			v := &pc.ActiveVisas[i]
			if v.Kind == modern.VisaSpouseFamily && (v.SponsorSpouseID == p.SpouseID || v.SponsorSpouseID == 0) &&
				ws.Clock.Tick-v.GrantedAtTick < 24 && v.GraceUntilTick == 0 {
				v.GraceUntilTick = ws.Clock.Tick + 3
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.spouse_visa_divorce_review", map[string]kernel.ParamValue{
					"Country": kernel.EntityParam(v.CountryID),
					"Months":  kernel.IntParam(3),
				}), nil)
			}
		}
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+divShock, 0, 100)
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.divorced_settlement", map[string]kernel.ParamValue{
		"Target":     kernel.EntityParam(p.SpouseID),
		"Mode":       kernel.RefParam(kernel.NewTextRef("modern.divorce.mode."+p.Mode, nil)),
		"Settlement": kernel.MoneyValParam(p.SplitAmtLocal, p.Currency),
	}), nil)

	if len(p.MinorChildIDs) > 0 {
		custodyOutcome := p.CustodyPref
		if p.Mode == "contested" {
			won := ws.RNG.Float64() < p.CustodyOdds
			switch p.CustodyPref {
			case modern.CustodyPrimaryActor:
				if won {
					custodyOutcome = modern.CustodyPrimaryActor
				} else {
					custodyOutcome = modern.CustodyShared
				}
			case modern.CustodyPrimaryOther:
				custodyOutcome = modern.CustodyPrimaryOther
			default:
				if won {
					custodyOutcome = modern.CustodyShared
				} else {
					custodyOutcome = modern.CustodyPrimaryOther
				}
			}
		}
		tag := modern.TagCustodyShared
		switch custodyOutcome {
		case modern.CustodyPrimaryActor:
			tag = modern.TagCustodyPrimaryActor
		case modern.CustodyPrimaryOther:
			tag = modern.TagCustodyPrimaryOther
		}
		for _, cid := range p.MinorChildIDs {
			for _, eid := range ws.Graph.FindBetween(p.ActorID, cid, kernel.RelChild) {
				if rel := ws.Graph.Get(eid); rel != nil {
					filtered := make([]string, 0, len(rel.Tags)+1)
					for _, t := range rel.Tags {
						if t != modern.TagCustodyShared && t != modern.TagCustodyPrimaryActor && t != modern.TagCustodyPrimaryOther {
							filtered = append(filtered, t)
						}
					}
					rel.Tags = append(filtered, tag)
				}
			}
		}
		csAmt, csPayer, csPayee := resolveDivorceChildSupport(custodyOutcome, len(p.MinorChildIDs), p.ActorID, p.SpouseID, p.ActorIncome, p.SpouseIncome)
		if csAmt > 0 && csPayer != 0 && csPayee != 0 {
			expTick := p.YoungestBirthTick + 216
			if expTick <= ws.Clock.Tick {
				expTick = ws.Clock.Tick + 12
			}
			ws.Contracts.Add(kernel.Contract{
				Kind:      "child_support",
				Direction: kernel.DirectionOutflow,
				Priority:  kernel.PriorityEssential,
				Payer:     csPayer,
				Payee:     csPayee,
				Resource:  p.Currency,
				Amount:    csAmt,
				OnDefault: kernel.DefaultAccrueArrears,
				Source:    kernel.NewTextRef("modern.delta.child_support", nil),
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: expTick,
				Active:    true,
			})
		}
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.divorce_custody_order", map[string]kernel.ParamValue{
			"Custody": kernel.RefParam(kernel.NewTextRef("modern.custody."+custodyOutcome, nil)),
		}), nil)
	}
	return nil
}

func sharedMinorChildrenForDivorce(ws *kernel.WorldState, comps *kernel.ComponentRegistry, actorID, spouseID kernel.EntityID, marriedAt kernel.Tick) ([]kernel.EntityID, kernel.Tick) {
	var ids []kernel.EntityID
	var youngest kernel.Tick
	seen := map[kernel.EntityID]bool{}
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelChild) {
		cid := edge.To
		if seen[cid] {
			continue
		}
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive || cEnt.Kind != kernel.KindPerson {
			continue
		}
		cpc, ok, _ := kernel.GetComponent[modern.PersonComponent](cEnt, comps, modern.CompPerson)
		if !ok || cpc.AgeYears >= 18 {
			continue
		}
		isShared := len(ws.Graph.FindBetween(spouseID, cid, kernel.RelChild)) > 0 || cpc.BirthTick >= marriedAt
		if !isShared {
			continue
		}
		seen[cid] = true
		ids = append(ids, cid)
		if cpc.BirthTick > youngest {
			youngest = cpc.BirthTick
		}
	}
	slices.SortFunc(ids, cmp.Compare[kernel.EntityID])
	return ids, youngest
}

func resolveDivorceChildSupport(custody string, minorCount int, actorID, spouseID kernel.EntityID, actorInc, spouseInc kernel.Amount) (amt kernel.Amount, payer, payee kernel.EntityID) {
	if minorCount <= 0 {
		return 0, 0, 0
	}
	switch custody {
	case modern.CustodyPrimaryOther:
		if actorInc > 0 {
			return modern.ComputeChildSupportMonthly(actorInc, minorCount, modern.CustodyPrimaryOther), actorID, spouseID
		}
	case modern.CustodyPrimaryActor:
		if spouseInc > 0 {
			return modern.ComputeChildSupportMonthly(spouseInc, minorCount, modern.CustodyPrimaryOther), spouseID, actorID
		}
	default:
		if actorInc > spouseInc {
			return modern.ComputeChildSupportMonthly(actorInc, minorCount, modern.CustodyShared), actorID, spouseID
		}
		if spouseInc > actorInc {
			return modern.ComputeChildSupportMonthly(spouseInc, minorCount, modern.CustodyShared), spouseID, actorID
		}
	}
	return 0, 0, 0
}

// --- 4. HaveChild ---

type HaveChildPayload struct{}

type haveChildPlan struct {
	ActorID   kernel.EntityID
	PartnerID kernel.EntityID
}

type haveChildHandler struct{ eng *Engine }

func (h *haveChildHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	modern.EnsurePersonIdentity(state.Seed, actor.ID, &pc)
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot initiate conception while incarcerated",
		}
	}
	if pc.AgeYears < 18 || pc.AgeYears > 58 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			MaxAge: 58,
			Detail: fmt.Sprintf("age %d outside parenting range [18, 58]", pc.AgeYears),
		}
	}
	partnerEnt, partnerPC, hasPartner := h.eng.resolveFamilyPartner(state, actor.ID, 0)
	if !hasPartner {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Partner",
			PrereqTextRU: "Партнёр",
			Detail:       "requires a living spouse or partner",
		}
	}
	if pc.PregnancyMonthsLeft > 0 || partnerPC.PregnancyMonthsLeft > 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "already_pregnant",
		}
	}
	for _, k := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
		for _, edge := range state.Graph.Outgoing(actor.ID, k) {
			if spEnt := state.Entities.Get(edge.OtherEnd(actor.ID)); spEnt != nil && spEnt.Alive {
				if spc, okS, _ := kernel.GetComponent[modern.PersonComponent](spEnt, h.eng.Components, modern.CompPerson); okS && spc.PregnancyMonthsLeft > 0 {
					return ActionPlan{}, &ActionBlockedError{
						Status: wire.ActionStatusBlocked,
						Detail: "already_pregnant",
					}
				}
			}
		}
	}
	if pc.TryingToConceive {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusInProgress,
			Detail: "already_trying_to_conceive",
		}
	}
	gestPC, otherPC := pc, partnerPC
	gestAlive, otherAlive := actor.Alive, partnerEnt.Alive
	if pc.BiologicalSex == modern.BioSexMale && partnerPC.BiologicalSex == modern.BioSexFemale {
		gestPC, otherPC = partnerPC, pc
		gestAlive, otherAlive = partnerEnt.Alive, actor.Alive
	}
	if okC, reason := modern.CanConceive(gestPC, otherPC, gestAlive, otherAlive, state.Clock.Tick); !okC {
		errKey := "modern.err.ttc_requires_fertile_partner"
		switch reason {
		case "postpartum_cooldown":
			errKey = "modern.err.postpartum_cooldown"
		case "medical_transition":
			errKey = "modern.err.ttc_disabled_medical"
		}
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: errKey,
		}
	}
	pMonth := modern.MonthlyTTCConceptionProb(gestPC.AgeYears, actor.BaseStats["core:stat:health"], actor.BaseStats["core:stat:stress"])
	return ActionPlan{
		CommandType: CmdHaveChild,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.family_plan", nil),
			Before:    modern.NormalizeContraceptionStance(pc.ContraceptionStance),
			BeforeRef: textRefPtr("modern.contraception."+modern.NormalizeContraceptionStance(pc.ContraceptionStance), nil),
			After:     "TTC",
			AfterRef:  textRefPtr("ui.family_plan.ttc_active", nil),
			Delta:     "Trying to Conceive",
			DeltaRef:  textRefPtr("ui.family_plan.ttc_active", nil),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: pMonth, FinalOdds: pMonth, Deterministic: false},
		InternalData: haveChildPlan{
			ActorID:   actor.ID,
			PartnerID: partnerEnt.ID,
		},
	}, nil
}

func (h *haveChildHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(haveChildPlan)
	if !ok {
		return fmt.Errorf("%w: invalid have_child plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actorEnt := ws.Entities.Get(p.ActorID)
	if actorEnt == nil || !actorEnt.Alive {
		return ErrInvalidCommand
	}
	if apc, hasA, _ := kernel.GetComponent[modern.PersonComponent](actorEnt, ctx.Components, modern.CompPerson); hasA {
		apc.TryingToConceive = true
		apc.ContraceptionStance = modern.ContraceptionNone
		apc.ContraceptionExpiresTick = 0
		if err := kernel.SetComponent(actorEnt, ctx.Components, modern.CompPerson, apc); err != nil {
			return err
		}
	}
	if p.PartnerID != 0 {
		if pEnt := ws.Entities.Get(p.PartnerID); pEnt != nil && pEnt.Alive {
			if ppc, hasP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); hasP {
				ppc.TryingToConceive = true
				ppc.ContraceptionStance = modern.ContraceptionNone
				ppc.ContraceptionExpiresTick = 0
				_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompPerson, ppc)
			}
		}
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.contraception_set", map[string]kernel.ParamValue{
		"Stance": kernel.RefParam(kernel.NewTextRef("ui.family_plan.ttc_active", nil)),
	}), nil)
	return nil
}

// --- 4b. SetChildCare ---

type SetChildCarePayload struct {
	Tier string `json:"tier"` // "family", "daycare", "nanny"
}

type setChildCarePlan struct {
	ActorID kernel.EntityID
	Tier    string
}

type setChildCareHandler struct{ eng *Engine }

func (h *setChildCareHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if len(state.PendingInterrupts) > 0 {
		return ActionPlan{}, ErrPendingInterrupt
	}
	var p SetChildCarePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	switch p.Tier {
	case modern.ChildCareFamily, modern.ChildCareDaycare, modern.ChildCareNanny:
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown childcare tier %q", ErrInvalidCommand, p.Tier)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, fmt.Errorf("%w: cannot configure childcare while incarcerated", ErrInvalidCommand)
	}
	curTier := pc.ChildCareTier
	if curTier == "" {
		curTier = modern.ChildCareFamily
	}
	if curTier == p.Tier {
		return ActionPlan{}, fmt.Errorf("%w: already using childcare tier %q", ErrInvalidCommand, p.Tier)
	}
	var childAgesMonths []int
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelChild) {
		chEnt := state.Entities.Get(edge.To)
		if chEnt == nil || !chEnt.Alive {
			continue
		}
		if cpc, ok, _ := kernel.GetComponent[modern.PersonComponent](chEnt, h.eng.Components, modern.CompPerson); ok && cpc.AgeYears < 18 {
			m := int(state.Clock.Tick - cpc.BirthTick)
			if m < 0 {
				m = cpc.AgeYears * 12
			}
			childAgesMonths = append(childAgesMonths, m)
		}
	}
	if len(childAgesMonths) == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Minor child",
			PrereqTextRU: "Несовершеннолетний ребёнок",
			Detail:       "requires at least one living minor child (< 18)",
		}
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	beforeCost := modern.ComputeChildUpkeepMonthly(scaledWage, childAgesMonths, cc.ISO3, curTier)
	afterCost := modern.ComputeChildUpkeepMonthly(scaledWage, childAgesMonths, cc.ISO3, p.Tier)
	beforeRef := kernel.NewTextRef("modern.childcare."+curTier, nil)
	afterRef := kernel.NewTextRef("modern.childcare."+p.Tier, nil)
	return ActionPlan{
		CommandType: CmdSetChildCare,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:     kernel.NewTextRef("modern.delta.child_care", nil),
				Before:    h.eng.RenderTextRef("en", beforeRef),
				BeforeRef: &beforeRef,
				After:     h.eng.RenderTextRef("en", afterRef),
				AfterRef:  &afterRef,
				Delta:     p.Tier,
				DeltaRef:  &afterRef,
			},
			{
				Label:    kernel.NewTextRef("modern.delta.upkeep", nil),
				Before:   h.eng.FormatDisplayMoney(beforeCost, cc.Currency),
				After:    h.eng.FormatDisplayMoney(afterCost, cc.Currency),
				Delta:    fmt.Sprintf("%+d", afterCost-beforeCost),
				DeltaRef: signedMoneyBilingualRef(h.eng, afterCost-beforeCost, cc.Currency),
			},
		},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setChildCarePlan{ActorID: actor.ID, Tier: p.Tier},
	}, nil
}

func (h *setChildCareHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setChildCarePlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_child_care plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not alive", ErrInvalidCommand)
	}
	pc, okPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !okPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	pc.ChildCareTier = p.Tier
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("family", kernel.NewTextRef("modern.chron.child_care_changed", map[string]kernel.ParamValue{
		"Tier": kernel.RefParam(kernel.NewTextRef("modern.childcare."+p.Tier, nil)),
	}), nil)
	return nil
}

// --- 5. SwitchActor (seamlessly switch active control to a Cohort Peer, Spouse, or Adult Child) ---

type SwitchActorPayload struct {
	TargetPersonID kernel.EntityID `json:"target_person_id"`
}

type switchActorHandler struct{ eng *Engine }

func (h *switchActorHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SwitchActorPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	curEnt := state.Entities.Get(state.ActiveActorID)
	if curEnt == nil {
		return ActionPlan{}, fmt.Errorf("%w: no active actor", ErrInvalidCommand)
	}
	curPC, hasCurPC, _ := kernel.GetComponent[modern.PersonComponent](curEnt, h.eng.Components, modern.CompPerson)
	if !hasCurPC || curPC.Mode != modern.LaunchModeCustomBirth || state.IronmanMode {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusSandboxOnly,
			Detail: "switching characters is available in Sandbox mode only",
		}
	}
	target := state.Entities.Get(p.TargetPersonID)
	if target == nil || !target.Alive || target.Kind != kernel.KindPerson {
		return ActionPlan{}, fmt.Errorf("%w: target person %d not alive", ErrInvalidCommand, p.TargetPersonID)
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](target, h.eng.Components, modern.CompPerson)
	if !ok || pc.AgeYears < 18 {
		return ActionPlan{}, fmt.Errorf("%w: target person %d must be at least age 18", ErrInvalidCommand, p.TargetPersonID)
	}
	if p.TargetPersonID == state.ActiveActorID {
		return ActionPlan{}, fmt.Errorf("%w: already controlling person %d", ErrInvalidCommand, p.TargetPersonID)
	}
	curName := h.eng.RenderTextRef("en", curEnt.NameRef)
	targetName := h.eng.RenderTextRef("en", target.NameRef)
	return ActionPlan{
		CommandType: CmdSwitchActor,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.actor", nil),
			Before:    curName,
			BeforeRef: entityNameRefPtr(state, curEnt.ID),
			After:     targetName,
			AfterRef:  entityNameRefPtr(state, target.ID),
			Delta:     "Switch perspective",
			DeltaRef:  textRefPtr("modern.cmd.switch_actor", nil),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: p.TargetPersonID,
	}, nil
}

func (h *switchActorHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	targetID, ok := plan.InternalData.(kernel.EntityID)
	if !ok {
		return fmt.Errorf("%w: invalid switch_actor plan", ErrInvalidCommand)
	}
	if tEnt := ctx.State.Entities.Get(targetID); tEnt != nil {
		if tpc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](tEnt, ctx.Components, modern.CompPerson); hasPC {
			tpc.Mode = modern.LaunchModeCustomBirth
			_ = kernel.SetComponent(tEnt, ctx.Components, modern.CompPerson, tpc)
		}
	}
	ctx.State.ActiveActorID = targetID
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.switched_actor", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(targetID),
	}), nil)
	return nil
}

// --- 6. PassToHeir (4-Step SFC Estate Settlement Pipeline, Wills, Forced Heirship & Minor-Heir Succession) ---

type PassToHeirPayload struct {
	HeirID             kernel.EntityID `json:"heir_id"`
	PetCustodyOverride string          `json:"pet_custody_override,omitempty"`
}

type passToHeirPlan struct {
	FromID             kernel.EntityID
	FromAlive          bool
	FromAge            int
	HeirID             kernel.EntityID
	HeirIsMinor        bool
	ISO3               string
	EffectiveHeirship  string
	Will               modern.WillConfig
	PetCustodyPolicy   string
	ProbateBps         int64
	InheritanceTaxRate float64
	TreasuryID         kernel.EntityID
	HHPoolID           kernel.EntityID
	ScaledWage         kernel.Amount
	LocalCcy           kernel.ResourceID
}

type passToHeirHandler struct{ eng *Engine }

func (h *passToHeirHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p PassToHeirPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	from := state.Entities.Get(state.ActiveActorID)
	if from == nil {
		return ActionPlan{}, fmt.Errorf("%w: no active character", ErrInvalidCommand)
	}
	fromPC, hasPC, _ := kernel.GetComponent[modern.PersonComponent](from, h.eng.Components, modern.CompPerson)
	if !hasPC {
		return ActionPlan{}, fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if from.Alive && fromPC.AgeYears < 55 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 55,
			Detail: fmt.Sprintf("pass_to_heir requires character death or retirement age >= 55 (current %d)", fromPC.AgeYears),
		}
	}
	heir := state.Entities.Get(p.HeirID)
	if heir == nil || !heir.Alive || heir.Kind != kernel.KindPerson || heir.ID == from.ID {
		return ActionPlan{}, fmt.Errorf("%w: invalid living heir %d", ErrInvalidCommand, p.HeirID)
	}
	heirPC, ok, _ := kernel.GetComponent[modern.PersonComponent](heir, h.eng.Components, modern.CompPerson)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: heir %d missing person component", ErrInvalidCommand, p.HeirID)
	}
	heirIsMinor := heirPC.AgeYears < 18
	if heirIsMinor {
		hasMinorKin := len(state.Graph.FindBetween(from.ID, heir.ID, kernel.RelChild)) > 0 ||
			len(state.Graph.FindBetween(from.ID, heir.ID, kernel.RelGrandchild)) > 0 ||
			len(state.Graph.FindBetween(from.ID, heir.ID, kernel.RelNieceNephew)) > 0
		if from.Alive || !hasMinorKin {
			return ActionPlan{}, fmt.Errorf("%w: heir %d must be at least age 18", ErrInvalidCommand, p.HeirID)
		}
	}

	var iso3 string
	var taxRate float64
	var trID, hhID kernel.EntityID
	var localCcy kernel.ResourceID
	var scaledWage kernel.Amount
	txCountryID := fromPC.TaxResidencyCountryID
	if txCountryID == 0 {
		txCountryID = fromPC.ResidenceCountryID
	}
	if cEnt := state.Entities.Get(txCountryID); cEnt != nil {
		if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry); okCC {
			iso3 = cc.ISO3
			taxRate = cc.InheritanceTaxRate
			trID = cc.TreasuryID
			hhID = cc.HouseholdPoolID
			localCcy = cc.Currency
			if cityEnt := state.Entities.Get(fromPC.ResidenceCityID); cityEnt != nil {
				if city, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, h.eng.Components, modern.CompCity); okCi {
					scaledWage = modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
				}
			}
		}
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](from, h.eng.Components, modern.CompSocial)
	will := soc.Will
	will.Preset = modern.NormalizeWillPreset(will.Preset)
	probateBps := modern.ProbateRateBps(will.Preset)
	effHeirship := modern.EffectiveForcedHeirship(iso3, will.CivilWillOptOut, modern.ReligionID(fromPC.ReligionID))

	deltas := []PlanDelta{{
		Label:     kernel.NewTextRef("modern.delta.inheritance", nil),
		Before:    h.eng.RenderTextRef("en", from.NameRef),
		BeforeRef: &from.NameRef,
		After:     h.eng.RenderTextRef("en", heir.NameRef),
		AfterRef:  &heir.NameRef,
		Delta:     fmt.Sprintf("-%.0f%% estate tax (>exemption), -%d%% probate", taxRate*100, probateBps/100),
		DeltaRef: textRefPtr("modern.preview.estate_tax_probate", map[string]kernel.ParamValue{
			"TaxPct":     kernel.StrParam(fmt.Sprintf("%.0f", taxRate*100)),
			"ProbatePct": kernel.IntParam(probateBps / 100),
		}),
	}}
	if !from.Alive && fromPC.AgeYears < modern.TermLifeExpireAge {
		if tlAmt, tlCcy, _ := activeTermLifeCoverage(state, h.eng.Components, from.ID, scaledWage, localCcy); tlAmt > 0 {
			deltas = append(deltas, PlanDelta{
				Label:  kernel.NewTextRef("modern.delta.term_life", nil),
				Before: "0",
				After:  h.eng.FormatDisplayMoney(tlAmt, tlCcy),
				Delta:  "+" + h.eng.FormatDisplayMoney(tlAmt, tlCcy) + " (tax/debt exempt)",
				DeltaRef: textRefPtr("modern.preview.term_life_exempt", map[string]kernel.ParamValue{
					"Amount": kernel.StrParam(h.eng.FormatDisplayMoney(tlAmt, tlCcy)),
				}),
			})
		}
	}
	petPolicyRaw := strings.TrimSpace(p.PetCustodyOverride)
	if petPolicyRaw == "" {
		petPolicyRaw = will.PetCustodyPolicy
	}
	petPolicy := modern.NormalizePetCustodyPolicy(petPolicyRaw)
	if !from.Alive && petPolicy == modern.PetCustodyStayRetiree {
		petPolicy = modern.PetCustodyTransferHeir
	}
	return ActionPlan{
		CommandType:      CmdPassToHeir,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: passToHeirPlan{
			FromID:             from.ID,
			FromAlive:          from.Alive,
			FromAge:            fromPC.AgeYears,
			HeirID:             heir.ID,
			HeirIsMinor:        heirIsMinor,
			ISO3:               iso3,
			EffectiveHeirship:  effHeirship,
			Will:               will,
			PetCustodyPolicy:   petPolicy,
			ProbateBps:         probateBps,
			InheritanceTaxRate: taxRate,
			TreasuryID:         trID,
			HHPoolID:           hhID,
			ScaledWage:         scaledWage,
			LocalCcy:           localCcy,
		},
	}, nil
}

func (h *passToHeirHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(passToHeirPlan)
	if !ok {
		return fmt.Errorf("%w: invalid pass_to_heir plan", ErrInvalidCommand)
	}
	ws := ctx.State
	heirEnt := ws.Entities.Get(p.HeirID)
	if heirEnt == nil || !heirEnt.Alive {
		return fmt.Errorf("%w: missing heir entity", ErrInvalidCommand)
	}
	heirPC, _, _ := kernel.GetComponent[modern.PersonComponent](heirEnt, ctx.Components, modern.CompPerson)
	heirPCDirty := false

	// Snapshot predecessor dynasty identity, peak career & net worth BEFORE estate transfers/taxes drain assets.
	var fromPCSnap modern.PersonComponent
	var fromPeakCareerDefID string
	var fromBucketDone, fromBucketTotal int
	fromFinalNWUSD := modern.EstimateNetWorthUSD(ws, ctx.Components, p.FromID)
	if fromEnt := ws.Entities.Get(p.FromID); fromEnt != nil {
		fromPCSnap, _, _ = kernel.GetComponent[modern.PersonComponent](fromEnt, ctx.Components, modern.CompPerson)
		fromBucketDone, fromBucketTotal = modern.CountBucketProgress(fromPCSnap.BucketList)
		if fCar, okCar, _ := kernel.GetComponent[modern.CareerComponent](fromEnt, ctx.Components, modern.CompCareer); okCar && fCar.CareerDefID != "" {
			fromPeakCareerDefID = fCar.CareerDefID
		} else if len(fromPCSnap.CareerHistory) > 0 {
			bestRung := -1
			for _, tr := range fromPCSnap.CareerHistory {
				if tr.PeakRung > bestRung && tr.PeakRoleDefID != "" {
					bestRung = tr.PeakRung
					fromPeakCareerDefID = tr.PeakRoleDefID
				}
			}
		}
	}

	placeIntoMinorTrust := func(ccy kernel.ResourceID, amt kernel.Amount, reason, idPrefix string) {
		if amt <= 0 {
			return
		}
		if p.FromAlive || !p.HeirIsMinor {
			return
		}
		escrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, CreatedAt: ws.Clock.Tick})
		payer := p.FromID
		allowOverdraft := false
		if reason == "estate:term_life_payout" {
			payer = p.HHPoolID
			allowOverdraft = true
		}
		if payer != 0 && ws.Ledger.Transfer(ws.Clock.Tick, payer, escrow.ID, ccy, amt, reason, allowOverdraft) == nil {
			heirPC.TrustFunds = append(heirPC.TrustFunds, modern.TrustFundAccount{
				ID:               fmt.Sprintf("%s_%d_%s_%d", idPrefix, p.FromID, ccy, ws.Clock.Tick),
				Kind:             modern.TrustKindMinorGuardianship,
				EscrowEntityID:   escrow.ID,
				GrantorID:        p.FromID,
				Currency:         ccy,
				InitialPrincipal: amt,
				UnlockAge:        18,
				Stipulation:      modern.TrustStipNone,
				Status:           modern.TrustStatusLocked,
				CreatedTick:      ws.Clock.Tick,
			})
			if heirPC.TrustLockedUntilTick < heirPC.BirthTick+216 {
				heirPC.TrustLockedUntilTick = heirPC.BirthTick + 216
			}
			heirPCDirty = true
		}
	}

	// Step 1: Tax-exempt, debt-shielded Term Life lump sum on premature death (< 65).
	if !p.FromAlive && p.FromAge < modern.TermLifeExpireAge && p.HHPoolID != 0 {
		if tlAmt, tlCcy, _ := activeTermLifeCoverage(ws, ctx.Components, p.FromID, p.ScaledWage, p.LocalCcy); tlAmt > 0 {
			if p.HeirIsMinor {
				placeIntoMinorTrust(tlCcy, tlAmt, "estate:term_life_payout", "minor_term_life")
			} else {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.HeirID, tlCcy, tlAmt, "estate:term_life_payout", true)
			}
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.term_life_payout", map[string]kernel.ParamValue{
				"Amount": kernel.MoneyValParam(tlAmt, tlCcy),
			}), nil)
		}
	}

	// Step 2: Limited-liability clearance of deceased's active contracts, arrears & KindLoan debt,
	// Step 2 (v1.4.0 Unified Creditor Settlement Waterfall on death, or living-succession reconciliation to heir).
	capPoolID := modern.FindCapitalMarketsPoolID(ws)
	var assumedDebtsUSD, settledDebtsUSD kernel.Amount
	assumedLoanIDs := make(map[kernel.EntityID]bool)
	if !p.FromAlive {
		changedContracts := false
		for _, c := range ws.Contracts.ActiveOutflows() {
			if c.Payer != p.FromID {
				continue
			}
			if c.ArrearsAmount > 0 && c.Payee != 0 && c.Resource != "" {
				dueUSD := modern.ConvertCurrencyFX(ws, c.ArrearsAmount, c.Resource, kernel.ReserveCurrency)
				_, _, _, _ = modern.RaiseEstateLiquidityUSD(ws, ctx.Components, p.FromID, capPoolID, p.HHPoolID, dueUSD, c.Resource)
				avail := ws.Ledger.Balance(p.FromID, c.Resource)
				payAmt := min(c.ArrearsAmount, avail)
				if payAmt > 0 {
					if ws.Ledger.Transfer(ws.Clock.Tick, p.FromID, c.Payee, c.Resource, payAmt, "estate:debt_settlement", false) == nil {
						settledDebtsUSD += modern.ConvertCurrencyFX(ws, payAmt, c.Resource, kernel.ReserveCurrency)
					}
				}
			}
			c.ArrearsAmount = 0
			c.Active = false
			changedContracts = true
		}
		for _, edge := range slices.Clone(ws.Graph.Outgoing(p.FromID, kernel.RelOwes)) {
			loanEnt := ws.Entities.Get(edge.To)
			if loanEnt == nil || !loanEnt.Alive || loanEnt.Kind != kernel.KindLoan {
				ws.Graph.Remove(edge.ID)
				continue
			}
			lc, okL, _ := kernel.GetComponent[modern.LoanComponent](loanEnt, ctx.Components, modern.CompLoan)
			if !okL {
				ws.Graph.Remove(edge.ID)
				continue
			}
			// Adult heir mortgage/HELOC assumption when CLTV <= 0.85; otherwise mandatory SFC payoff cascade.
			assumed := false
			if !p.HeirIsMinor && (lc.LoanKind == modern.LoanKindMortgage || lc.LoanKind == modern.LoanKindHELOC) && lc.CollateralEntityID != 0 && lc.RemainingPrincipal > 0 {
				if pEnt := ws.Entities.Get(lc.CollateralEntityID); pEnt != nil && pEnt.Alive {
					if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, ctx.Components, modern.CompProperty); okP && prop.CurrentValue > 0 && float64(lc.RemainingPrincipal)/float64(prop.CurrentValue) <= 0.85 {
						assumed = true
						assumedLoanIDs[loanEnt.ID] = true
						if lc.CoBorrowerID == p.HeirID {
							lc.CoBorrowerID = 0
							lc.CoBorrowerShareBps = 0
							_ = kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, lc)
						}
						ws.Graph.Remove(edge.ID)
						ws.Graph.Add(kernel.Relation{From: p.HeirID, To: loanEnt.ID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})
						if lc.ContractID != 0 {
							if c := ws.Contracts.Get(lc.ContractID); c != nil {
								c.Payer = p.HeirID
								c.Active = true
								changedContracts = true
							}
						}
						assumedDebtsUSD += modern.ConvertCurrencyFX(ws, lc.RemainingPrincipal, lc.Currency, kernel.ReserveCurrency)
					}
				}
			}
			if !assumed {
				if lc.RemainingPrincipal > 0 {
					lender := lc.LenderID
					if lender == 0 {
						lender = p.HHPoolID
					}
					dueUSD := modern.ConvertCurrencyFX(ws, lc.RemainingPrincipal, lc.Currency, kernel.ReserveCurrency)
					_, _, _, _ = modern.RaiseEstateLiquidityUSD(ws, ctx.Components, p.FromID, capPoolID, p.HHPoolID, dueUSD, lc.Currency)
					if lender != 0 {
						avail := ws.Ledger.Balance(p.FromID, lc.Currency)
						payAmt := min(avail, lc.RemainingPrincipal)
						if payAmt > 0 {
							if ws.Ledger.Transfer(ws.Clock.Tick, p.FromID, lender, lc.Currency, payAmt, "estate:creditor_payoff", false) == nil {
								settledDebtsUSD += modern.ConvertCurrencyFX(ws, payAmt, lc.Currency, kernel.ReserveCurrency)
							}
						}
					}
				}
				if lc.ContractID != 0 {
					if c := ws.Contracts.Get(lc.ContractID); c != nil {
						c.ArrearsAmount = 0
						c.Active = false
						changedContracts = true
					}
				}
				lc.RemainingPrincipal = 0
				lc.CoBorrowerID = 0
				lc.CoBorrowerShareBps = 0
				_ = kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, lc)
				if lc.CollateralEntityID != 0 {
					if pEnt := ws.Entities.Get(lc.CollateralEntityID); pEnt != nil {
						if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, ctx.Components, modern.CompProperty); okP {
							if prop.LoanEntityID == loanEnt.ID {
								prop.LoanEntityID = 0
								prop.JointMortgage = false
							}
							if prop.HELOCLoanID == loanEnt.ID {
								prop.HELOCLoanID = 0
							}
							_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompProperty, prop)
						}
					}
				}
				loanEnt.Alive = false
				ws.Graph.Remove(edge.ID)
			}
		}
		if changedContracts {
			ws.Contracts.RebuildIndexes()
		}
	} else {
		var fromLeaseID kernel.ContractID
		if fromEnt := ws.Entities.Get(p.FromID); fromEnt != nil {
			if fromPC, hasFromPC, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, ctx.Components, modern.CompPerson); hasFromPC {
				fromLeaseID = fromPC.PrimaryLeaseContractID
				if fromLeaseID != 0 {
					if fromPC.LeaseDepositHeld > 0 && p.HHPoolID != 0 && p.LocalCcy != "" {
						_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.FromID, p.LocalCcy, fromPC.LeaseDepositHeld, "housing:deposit_refund", true)
					}
					fromPC.PrimaryLeaseContractID = 0
					fromPC.LeaseDepositHeld = 0
					fromPC.LeaseLockUntilTick = 0
					_ = kernel.SetComponent(fromEnt, ctx.Components, modern.CompPerson, fromPC)
				}
			}
		}
		// V32-SIM-24: On living pass_to_heir, transfer ONLY contracts tied to transferred loans/properties/businesses;
		// keep personal contracts (alimony, child_support, dating_subscription, term_life, personal subscriptions) on parent.
		transferredLoanContracts := make(map[kernel.ContractID]bool)
		for _, edge := range ws.Graph.Outgoing(p.FromID, kernel.RelOwes) {
			if loanEnt := ws.Entities.Get(edge.To); loanEnt != nil && loanEnt.Alive {
				if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](loanEnt, ctx.Components, modern.CompLoan); okL && lc.ContractID != 0 {
					transferredLoanContracts[lc.ContractID] = true
				}
			}
		}
		changedContracts := false
		for _, c := range ws.Contracts.ActiveOutflows() {
			if c.Payer != p.FromID {
				continue
			}
			if fromLeaseID != 0 && c.ID == fromLeaseID && c.Kind == "rent" {
				c.ArrearsAmount = 0
				c.Active = false
				changedContracts = true
				continue
			}
			transferContract := transferredLoanContracts[c.ID]
			if !transferContract {
				switch c.Kind {
				case "mortgage", "heloc", "sbloc", "construction_loan", "corp_interest", "property_tax", "hoa", "fo_opex", "credit_line", "auto_loan", "loan", "personal_loan", "business_loan":
					transferContract = true
				}
			}
			if transferContract {
				c.Payer = p.HeirID
				changedContracts = true
			}
		}
		for _, edge := range slices.Clone(ws.Graph.Outgoing(p.FromID, kernel.RelOwes)) {
			targetLoanID := edge.To
			ws.Graph.Remove(edge.ID)
			if loanEnt := ws.Entities.Get(targetLoanID); loanEnt != nil && loanEnt.Alive {
				ws.Graph.Add(kernel.Relation{From: p.HeirID, To: targetLoanID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})
			}
		}
		if changedContracts {
			ws.Contracts.RebuildIndexes()
		}
	}

	// Step 2b (Retirement Wrappers): Liquidate predecessor tax-advantaged retirement accounts into estate cash before probate.
	if fromEnt := ws.Entities.Get(p.FromID); fromEnt != nil {
		if fromPC, hasFromPC, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, ctx.Components, modern.CompPerson); hasFromPC && len(fromPC.RetirementAccounts) > 0 {
			capPoolID := modern.FindCapitalMarketsPoolID(ws)
			for _, acct := range fromPC.RetirementAccounts {
				if acct.Balance > 0 && capPoolID != 0 && acct.Currency != "" {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, p.FromID, acct.Currency, acct.Balance, "estate:retirement_liquidate", true)
				}
			}
			fromPC.RetirementAccounts = nil
			_ = kernel.SetComponent(fromEnt, ctx.Components, modern.CompPerson, fromPC)
		}
	}

	// Step 2c (Syndicate Forfeiture): If predecessor faces elevated wiretap (>=40%), seize 50% dirty proceeds before estate distribution.
	var fromSyn modern.SyndicateProfileComponent
	var hasFromSyn bool
	if fromEnt := ws.Entities.Get(p.FromID); fromEnt != nil {
		fromSyn, hasFromSyn, _ = kernel.GetComponent[modern.SyndicateProfileComponent](fromEnt, ctx.Components, modern.CompSyndicate)
		if hasFromSyn && fromSyn.Investigation.WiretapEvidence >= 40 && p.TreasuryID != 0 {
			if fromPC, hasFromPC, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, ctx.Components, modern.CompPerson); hasFromPC && fromPC.DirtyProceedsUSD > 0 {
				seizeUSD := fromPC.DirtyProceedsUSD / 2
				fx := ws.Ledger.FXRates[p.LocalCcy]
				if fx <= 0 {
					fx = 1.0
				}
				seizeLocal := modern.USDToLocalRounded(seizeUSD, fx)
				bal := ws.Ledger.Balance(p.FromID, p.LocalCcy)
				paid := min(bal, seizeLocal)
				if paid > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, p.FromID, p.TreasuryID, p.LocalCcy, paid, "legal:estate_dirty_forfeiture", false)
				}
				fromPC.DirtyProceedsUSD -= seizeUSD
				_ = kernel.SetComponent(fromEnt, ctx.Components, modern.CompPerson, fromPC)
			}
		}
	}

	// Step 2d (Offshore Balance USD): Liquidate into estate USD on death, or transfer offshore custody to living heir.
	if fromEnt := ws.Entities.Get(p.FromID); fromEnt != nil {
		if fromPC, hasFromPC, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, ctx.Components, modern.CompPerson); hasFromPC && fromPC.OffshoreBalanceUSD > 0 {
			if !p.FromAlive {
				capPoolID := modern.FindCapitalMarketsPoolID(ws)
				if capPoolID != 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, p.FromID, kernel.ReserveCurrency, fromPC.OffshoreBalanceUSD, "estate:offshore_liquidate", true)
				}
			} else {
				heirPC.OffshoreBalanceUSD += fromPC.OffshoreBalanceUSD
				if heirPC.OffshoreJurisdiction == "" {
					heirPC.OffshoreJurisdiction = fromPC.OffshoreJurisdiction
				}
				heirPCDirty = true
			}
			fromPC.OffshoreBalanceUSD = 0
			fromPC.OffshoreJurisdiction = ""
			_ = kernel.SetComponent(fromEnt, ctx.Components, modern.CompPerson, fromPC)
		}
	}

	// Step 2e (v0.20.5 Child Trust 36-month deathbed clawback, Foundation stewardship, & Angel/LP transfers).
	if fromEnt := ws.Entities.Get(p.FromID); fromEnt != nil {
		if fromPC, hasFromPC, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, ctx.Components, modern.CompPerson); hasFromPC {
			fromDirty := false
			if !p.FromAlive && p.InheritanceTaxRate > 0 && p.TreasuryID != 0 {
				var clawbackTaxTotal kernel.Amount
				for _, ce := range ws.Graph.Outgoing(p.FromID, kernel.RelChild) {
					cEnt := ws.Entities.Get(ce.To)
					if cEnt == nil || !cEnt.Alive {
						continue
					}
					childPC, okC, _ := kernel.GetComponent[modern.PersonComponent](cEnt, ctx.Components, modern.CompPerson)
					if !okC {
						continue
					}
					for _, tf := range childPC.TrustFunds {
						if tf.Kind != modern.TrustKindChildTrust || tf.GrantorID != p.FromID || tf.EscrowEntityID == 0 {
							continue
						}
						if ws.Clock.Tick-tf.CreatedTick > modern.ChildTrustClawbackTicks {
							continue
						}
						if tf.Status != modern.TrustStatusLocked && tf.Status != modern.TrustStatusStipulationPending {
							continue
						}
						clawBal := ws.Ledger.Balance(tf.EscrowEntityID, tf.Currency)
						if clawBal <= 0 {
							continue
						}
						fx := ws.Ledger.FXRates[tf.Currency]
						if fx <= 0 {
							fx = 1.0
						}
						estBal := ws.Ledger.Balance(p.FromID, tf.Currency)
						taxWith := modern.ComputeEstateTaxLocal(estBal+clawBal, p.InheritanceTaxRate, p.ISO3, fx)
						taxBase := modern.ComputeEstateTaxLocal(estBal, p.InheritanceTaxRate, p.ISO3, fx)
						marginal := max(taxWith-taxBase, 0)
						if marginal <= 0 {
							continue
						}
						paidFromEstate := min(estBal, marginal)
						if paidFromEstate > 0 && ws.Ledger.Transfer(ws.Clock.Tick, p.FromID, p.TreasuryID, tf.Currency, paidFromEstate, "estate:trust_clawback_tax", false) == nil {
							clawbackTaxTotal += paidFromEstate
							marginal -= paidFromEstate
						}
						if marginal > 0 {
							remFromTrust := min(clawBal, marginal)
							if remFromTrust > 0 && ws.Ledger.Transfer(ws.Clock.Tick, tf.EscrowEntityID, p.TreasuryID, tf.Currency, remFromTrust, "estate:trust_clawback_tax", false) == nil {
								clawbackTaxTotal += remFromTrust
							}
						}
					}
				}
				if clawbackTaxTotal > 0 {
					ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.child_trust_clawback", map[string]kernel.ParamValue{
						"Amount": kernel.MoneyValParam(clawbackTaxTotal, p.LocalCcy),
					}), nil)
				}
			}

			if fromPC.Foundation != nil {
				if heirPC.Foundation == nil {
					cp := *fromPC.Foundation
					cp.ChairPersonID = p.HeirID
					heirPC.Foundation = &cp
				} else if fromPC.Foundation.EscrowEntityID != 0 && heirPC.Foundation.EscrowEntityID != 0 {
					balF := ws.Ledger.Balance(fromPC.Foundation.EscrowEntityID, fromPC.Foundation.Currency)
					if balF > 0 && fromPC.Foundation.Currency == heirPC.Foundation.Currency {
						if ws.Ledger.Transfer(ws.Clock.Tick, fromPC.Foundation.EscrowEntityID, heirPC.Foundation.EscrowEntityID, fromPC.Foundation.Currency, balF, "foundation:merge", false) == nil {
							heirPC.Foundation.InitialCorpus += balF
						}
					} else if balF > 0 && p.HHPoolID != 0 {
						conv := modern.ConvertCurrencyFX(ws, balF, fromPC.Foundation.Currency, heirPC.Foundation.Currency)
						_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, fromPC.Foundation.EscrowEntityID, heirPC.Foundation.EscrowEntityID, heirPC.Foundation.Currency, fromPC.Foundation.Currency, conv, 10_000_000_000, "foundation:merge")
						heirPC.Foundation.InitialCorpus += conv
					}
					heirPC.Foundation.TotalGrantsPaid += fromPC.Foundation.TotalGrantsPaid
					heirPC.Foundation.ChairPersonID = p.HeirID
				}
				heirPC.FoundationChairRole = true
				fromPC.FoundationChairRole = false
				fromPC.Foundation = nil
				heirPCDirty = true
				fromDirty = true
			}
			for _, a := range fromPC.AngelInvestments {
				if a.Status == modern.PrivateWealthStatusActive {
					heirPC.AngelInvestments = append(heirPC.AngelInvestments, a)
					heirPCDirty = true
				}
			}
			if len(fromPC.AngelInvestments) > 0 {
				fromPC.AngelInvestments = nil
				fromDirty = true
			}
			for _, lp := range fromPC.LPFundCommitments {
				if lp.Status == modern.PrivateWealthStatusActive {
					heirPC.LPFundCommitments = append(heirPC.LPFundCommitments, lp)
					heirPCDirty = true
				}
			}
			if len(fromPC.LPFundCommitments) > 0 {
				fromPC.LPFundCommitments = nil
				fromDirty = true
			}
			if fromDirty {
				_ = kernel.SetComponent(fromEnt, ctx.Components, modern.CompPerson, fromPC)
			}
		}
	}

	// Step 3 (v1.4.0 Unified Single-USD Estate & Gift Tax Assessment across ALL asset classes).
	// Applies EstateExemptionUSDForISO ONCE in USD (minus LifetimeGiftUsedUSD) instead of multiplying across currencies,
	// taxes living transfers above annual gift exclusion + lifetime exemption, and raises cash via ascending-friction waterfall.
	var fromLifetimeUsed kernel.Amount
	if fromEnt := ws.Entities.Get(p.FromID); fromEnt != nil {
		if fpc, okF, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, ctx.Components, modern.CompPerson); okF {
			fromLifetimeUsed = fpc.LifetimeGiftUsedUSD
		}
	}
	valSummary := modern.ComputeUnifiedEstateValuationUSD(ws, ctx.Components, p.FromID)
	netTaxableEstateUSD := max(kernel.Amount(0), valSummary.GrossEstateUSD-assumedDebtsUSD)
	_ = settledDebtsUSD
	cpiScale := 1.0
	if p.FromID != 0 {
		if fromEnt := ws.Entities.Get(p.FromID); fromEnt != nil {
			if fpc, okF, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, ctx.Components, modern.CompPerson); okF {
				if cEnt := ws.Entities.Get(fpc.ResidenceCountryID); cEnt != nil {
					if rcc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okC && rcc.CPIIndex > 0 {
						cpiScale = rcc.CPIIndex
					}
				}
			}
		}
	}
	unifiedTaxUSD, newLifetimeUsed := modern.ComputeUnifiedEstateOrGiftTaxUSD(netTaxableEstateUSD, p.InheritanceTaxRate, p.ISO3, fromLifetimeUsed, p.FromAlive, cpiScale)
	if fromEnt := ws.Entities.Get(p.FromID); fromEnt != nil && newLifetimeUsed != fromLifetimeUsed {
		if fpc, okF, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, ctx.Components, modern.CompPerson); okF {
			fpc.LifetimeGiftUsedUSD = newLifetimeUsed
			_ = kernel.SetComponent(fromEnt, ctx.Components, modern.CompPerson, fpc)
		}
	}
	var unifiedProbateUSD kernel.Amount
	if !p.FromAlive && p.ProbateBps > 0 {
		afterTaxUSD := max(kernel.Amount(0), netTaxableEstateUSD-unifiedTaxUSD)
		unifiedProbateUSD, _ = kernel.MulDiv(afterTaxUSD, p.ProbateBps, 10_000)
	}
	if totalDueUSD := unifiedTaxUSD + unifiedProbateUSD; totalDueUSD > 0 {
		_, _, _, _ = modern.RaiseEstateLiquidityUSD(ws, ctx.Components, p.FromID, capPoolID, p.HHPoolID, totalDueUSD, p.LocalCcy)
	}
	if unifiedTaxUSD > 0 && p.TreasuryID != 0 && p.LocalCcy != "" {
		taxLocal := modern.ConvertCurrencyFX(ws, unifiedTaxUSD, kernel.ReserveCurrency, p.LocalCcy)
		if avail := ws.Ledger.Balance(p.FromID, p.LocalCcy); avail < taxLocal {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.FromID, p.TreasuryID, p.LocalCcy, p.LocalCcy, taxLocal, 10_000_000_000, "estate:inheritance_tax")
		} else if taxLocal > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, p.FromID, p.TreasuryID, p.LocalCcy, taxLocal, "estate:inheritance_tax", false)
		}
	}
	if unifiedProbateUSD > 0 && p.HHPoolID != 0 && p.LocalCcy != "" {
		probLocal := modern.ConvertCurrencyFX(ws, unifiedProbateUSD, kernel.ReserveCurrency, p.LocalCcy)
		if avail := ws.Ledger.Balance(p.FromID, p.LocalCcy); avail < probLocal {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.FromID, p.HHPoolID, p.LocalCcy, p.LocalCcy, probLocal, 10_000_000_000, "estate:probate_fee")
		} else if probLocal > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, p.FromID, p.HHPoolID, p.LocalCcy, probLocal, "estate:probate_fee", false)
		}
	}

	// Step 4 (Cash): Tax-exempt Charity Legacy bequest + Forced Heirship distribution in sorted currency order.
	ccys := make([]kernel.ResourceID, 0, len(ws.Ledger.FXRates))
	for ccy := range ws.Ledger.FXRates {
		ccys = append(ccys, ccy)
	}
	slices.Sort(ccys)

	spouseID, children := collectLivingEstateFamily(ws, ctx.Components, p.FromID)
	willForSplit := p.Will
	if willForSplit.Preset == modern.WillPresetPrimaryHeir && willForSplit.PrimaryHeirID == 0 {
		willForSplit.PrimaryHeirID = p.HeirID
	}

	for _, ccy := range ccys {
		bal := ws.Ledger.Balance(p.FromID, ccy)
		if bal <= 0 {
			continue
		}
		if p.FromAlive {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, p.FromID, p.HeirID, ccy, bal, "estate:transfer", false)
			continue
		}

		if willForSplit.Preset == modern.WillPresetCharityLegacy {
			charityDest := p.HHPoolID
			useFoundation := heirPC.Foundation != nil && heirPC.Foundation.EscrowEntityID != 0 && heirPC.Foundation.Currency == ccy
			if useFoundation {
				charityDest = heirPC.Foundation.EscrowEntityID
			}
			if charityDest != 0 {
				preShares := modern.ComputeEstateDistribution(modern.EstateDistInput{
					NetDistributable: bal,
					ISO3:             p.ISO3,
					Tradition:        p.EffectiveHeirship,
					Will:             willForSplit,
					SpouseID:         spouseID,
					Children:         children,
					FallbackHeirID:   p.HeirID,
					CharityPoolID:    charityDest,
				})
				var charityPaid kernel.Amount
				for _, sh := range preShares {
					if sh.Role == "charity" && sh.Amount > 0 {
						if ws.Ledger.Transfer(ws.Clock.Tick, p.FromID, sh.RecipientID, ccy, sh.Amount, "estate:charity_bequest", false) == nil {
							charityPaid += sh.Amount
							if useFoundation {
								heirPC.Foundation.InitialCorpus += sh.Amount
								heirPCDirty = true
							}
						}
					}
				}
				if charityPaid > 0 {
					ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.charity_legacy_bequest", map[string]kernel.ParamValue{
						"Amount": kernel.MoneyValParam(charityPaid, ccy),
					}), nil)
				}
			}
		}

		rem := ws.Ledger.Balance(p.FromID, ccy)
		if rem <= 0 {
			continue
		}
		distWill := willForSplit
		if distWill.Preset == modern.WillPresetCharityLegacy {
			distWill.Preset = modern.WillPresetEqualFamily
		}
		shares := modern.ComputeEstateDistribution(modern.EstateDistInput{
			NetDistributable: rem,
			ISO3:             p.ISO3,
			Tradition:        p.EffectiveHeirship,
			Will:             distWill,
			SpouseID:         spouseID,
			Children:         children,
			FallbackHeirID:   p.HeirID,
		})
		for _, sh := range shares {
			if sh.Amount <= 0 || sh.RecipientID == 0 {
				continue
			}
			if sh.RecipientID == p.HeirID && p.HeirIsMinor {
				placeIntoMinorTrust(ccy, sh.Amount, "estate:minor_trust", "minor_estate")
			} else {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.FromID, sh.RecipientID, ccy, sh.Amount, "estate:transfer", false)
			}
		}
		if leftover := ws.Ledger.Balance(p.FromID, ccy); leftover > 0 {
			if !p.FromAlive && p.HeirIsMinor {
				placeIntoMinorTrust(ccy, leftover, "estate:minor_trust", "minor_estate_rem")
			} else {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.FromID, p.HeirID, ccy, leftover, "estate:transfer", false)
			}
		}
	}

	// Step 4 (Ownership): Transfer RelOwns edges, honoring business HeirGMID continuity & heirloom provenance,
	// while stripping personal credentials and recurring subscriptions.
	heirloomCount := 0
	maxHeirloomGen := 0
	owns := slices.Clone(ws.Graph.Outgoing(p.FromID, kernel.RelOwns))
	for _, edge := range owns {
		targetID := edge.To
		destOwnerID := p.HeirID
		if ent := ws.Entities.Get(targetID); ent != nil && ent.Alive && ent.Kind == kernel.KindProperty {
			if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](ent, ctx.Components, modern.CompProperty); okP {
				changedProp := false
				if !p.FromAlive && prop.LoanEntityID != 0 && !assumedLoanIDs[prop.LoanEntityID] {
					prop.LoanEntityID = 0
					prop.JointMortgage = false
					changedProp = true
				}
				if prop.CoOwnerID == destOwnerID {
					prop.CoOwnerID = 0
					prop.CoOwnerShareBps = 0
					prop.JointMortgage = false
					changedProp = true
				}
				if changedProp {
					_ = kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop)
				}
			}
		} else if ent := ws.Entities.Get(targetID); ent != nil && ent.Alive && ent.Kind == kernel.KindFamilyOffice {
			if fo, okFO, _ := kernel.GetComponent[modern.FamilyOfficeComponent](ent, ctx.Components, modern.CompFamilyOffice); okFO {
				fo.OwnerID = destOwnerID
				_ = kernel.SetComponent(ent, ctx.Components, modern.CompFamilyOffice, fo)
				if heirPC.FamilyOfficeID == 0 {
					heirPC.FamilyOfficeID = targetID
					heirPCDirty = true
				}
				if fromEnt := ws.Entities.Get(p.FromID); fromEnt != nil {
					if fpc, okF, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, ctx.Components, modern.CompPerson); okF && fpc.FamilyOfficeID == targetID {
						fpc.FamilyOfficeID = 0
						_ = kernel.SetComponent(fromEnt, ctx.Components, modern.CompPerson, fpc)
					}
				}
			}
		} else if ent := ws.Entities.Get(targetID); ent != nil && ent.Alive && ent.Kind == kernel.KindBusiness {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](ent, ctx.Components, modern.CompFirm); okF && fc.PlayerOwned {
				if fc.HeirGMID != 0 && h.eng.isEligibleBusinessHeir(ws, p.FromID, fc.HeirGMID) {
					destOwnerID = fc.HeirGMID
					fc.HasGM = true
					fc.HandoverBonusUntil = max(fc.HandoverBonusUntil, ws.Clock.Tick+24)
				}
				modern.ReassignCapTableFounder(&fc, destOwnerID)
				_ = kernel.SetComponent(ent, ctx.Components, modern.CompFirm, fc)
			}
		} else if ent != nil && ent.Alive && ent.Kind == kernel.KindItem {
			if ic, okI, _ := kernel.GetComponent[modern.ItemComponent](ent, ctx.Components, modern.CompItem); okI {
				surf := ic.Surface
				if surf == "" && h.eng.Bundle != nil {
					if def, okD := h.eng.Bundle.Items[ic.DefID]; okD {
						surf = string(def.EffectiveSurface())
					}
				}
				if surf == string(kernel.SurfaceCredential) || surf == string(kernel.SurfaceSubscription) {
					if !p.FromAlive {
						ws.Graph.Remove(edge.ID)
						if ws.Modifiers != nil {
							ws.Modifiers.RemoveBySourceTag(fmt.Sprintf("item:%d", targetID))
						}
					}
					continue
				}
				migrateActorOwnedItemModifiers(ws, ctx.Components, h.eng.Bundle, p.FromID, destOwnerID, targetID)
				if ic.IsHeirloom {
					if ic.HeirloomGenCount < 1 {
						ic.HeirloomGenCount = 1
					}
					ic.HeirloomGenCount++
					if ic.HeirloomGenCount > maxHeirloomGen {
						maxHeirloomGen = ic.HeirloomGenCount
					}
					heirloomCount++
					_ = kernel.SetComponent(ent, ctx.Components, modern.CompItem, ic)
				}
			}
		}
		metaCopy := make(map[string]float64, len(edge.Meta))
		for k, v := range edge.Meta {
			metaCopy[k] = v
		}
		ws.Graph.Remove(edge.ID)
		if ent := ws.Entities.Get(targetID); ent != nil && ent.Kind == kernel.KindMarket {
			if existing := ws.Graph.FindBetween(destOwnerID, targetID, kernel.RelOwns); len(existing) > 0 {
				if dstRel := ws.Graph.Get(existing[0]); dstRel != nil {
					if dstRel.Meta == nil {
						dstRel.Meta = make(map[string]float64)
					}
					prevMillis := dstRel.Meta["qty_millis"]
					if prevMillis <= 0 {
						prevMillis = dstRel.Meta["qty"] * 1000
					}
					addMillis := metaCopy["qty_millis"]
					if addMillis <= 0 {
						addMillis = metaCopy["qty"] * 1000
					}
					nextMillis := prevMillis + addMillis
					dstRel.Meta["qty_millis"] = nextMillis
					dstRel.Meta["qty"] = math.Floor(nextMillis / 1000.0)
					dstRel.Meta["cost_basis"] += metaCopy["cost_basis"]
					continue
				}
			}
		}
		ws.Graph.Add(kernel.Relation{
			From:      destOwnerID,
			To:        targetID,
			Kind:      kernel.RelOwns,
			Meta:      metaCopy,
			CreatedAt: ws.Clock.Tick,
		})
	}
	modern.RebuildActorItemTags(ws, ctx.Components, h.eng.Bundle, heirEnt)
	if fromEnt := ws.Entities.Get(p.FromID); fromEnt != nil {
		modern.RebuildActorItemTags(ws, ctx.Components, h.eng.Bundle, fromEnt)
	}

	// Step 4b (v0.21.2 3-Generation Dynasty Lineage, Heirloom Prestige & Mode Continuity).
	prevGen := modern.EffectiveDynastyGeneration(fromPCSnap)
	nextGen := prevGen + 1
	founderID := fromPCSnap.DynastyFounderID
	if founderID == 0 {
		founderID = p.FromID
	}
	foundedTick := fromPCSnap.DynastyFoundedTick
	surEN := fromPCSnap.DynastySurnameEN
	if surEN == "" {
		surEN = statsdb.ExtractSurname(fromPCSnap.FullNameEN)
	}
	surRU := fromPCSnap.DynastySurnameRU
	if surRU == "" {
		surRU = statsdb.ExtractSurname(fromPCSnap.FullNameRU)
	}
	lineage := slices.Clone(fromPCSnap.DynastyLineage)
	lineage = append(lineage, modern.AncestorRecord{
		EntityID:         p.FromID,
		Generation:       prevGen,
		FullNameEN:       fromPCSnap.FullNameEN,
		FullNameRU:       fromPCSnap.FullNameRU,
		BirthTick:        fromPCSnap.BirthTick,
		EndTick:          ws.Clock.Tick,
		DeathCauseKey:    fromPCSnap.DeathCauseKey,
		FinalNetWorthUSD: fromFinalNWUSD,
		PeakCareerDefID:  fromPeakCareerDefID,
		CountryISO3:      p.ISO3,
		HeirID:           p.HeirID,
		BucketCompleted:  fromBucketDone,
		BucketTotal:      fromBucketTotal,
	})
	heirPC.DynastyGeneration = nextGen
	heirPC.InheritedTick = ws.Clock.Tick
	heirPC.DynastyFounderID = founderID
	heirPC.DynastyFoundedTick = foundedTick
	heirPC.DynastySurnameEN = surEN
	heirPC.DynastySurnameRU = surRU
	heirPC.DynastyLineage = lineage
	// v2.23.0 O3: Unified dynasty heirloom inheritance of completed Magnum Opus Crafted Artifacts & Themed Collections.
	for _, pp := range fromPCSnap.PassionProjects {
		if !pp.Completed {
			continue
		}
		inherited := pp
		if inherited.InheritedGen < 1 {
			inherited.InheritedGen = 1
		}
		inherited.InheritedGen++
		heirPC.PassionProjects = append(heirPC.PassionProjects, inherited)
		heirloomCount++
	}
	for _, cp := range fromPCSnap.CollectionPieces {
		if modern.HasOwnedCollectionPiece(heirPC.CollectionPieces, cp.CollectionID, cp.PieceID) {
			continue
		}
		inherited := cp
		if inherited.InheritedGen < 1 {
			inherited.InheritedGen = 1
		}
		inherited.InheritedGen++
		heirPC.CollectionPieces = append(heirPC.CollectionPieces, inherited)
	}
	for _, colID := range fromPCSnap.LoanedCollections {
		if !slices.Contains(heirPC.LoanedCollections, colID) {
			heirPC.LoanedCollections = append(heirPC.LoanedCollections, colID)
			heirloomCount++
		}
	}
	heirPC.IsPeer = false
	if fromPCSnap.Mode != "" {
		heirPC.Mode = fromPCSnap.Mode
	}
	heirPC.AutoPilotGuardrails = fromPCSnap.AutoPilotGuardrails
	if len(heirPC.BucketList) == 0 {
		heirPC.BucketList = modern.DefaultBucketListForPerson(heirPC, ws.Clock.Tick)
	}
	heirPCDirty = true
	if bonus := modern.HeirloomPrestigeBonus(heirloomCount); bonus > 0 {
		if heirEnt.BaseStats == nil {
			heirEnt.BaseStats = make(map[kernel.StatID]float64)
		}
		heirEnt.BaseStats["core:stat:reputation"] = clampFloat(heirEnt.BaseStats["core:stat:reputation"]+bonus, -100, 100)
	}

	// Step 4 (Minor Guardian Assignment & Relocation when !from.Alive && heir < 18).
	if !p.FromAlive && p.HeirIsMinor {
		if gID := resolveMinorGuardianForHeir(ws, ctx.Components, p.FromID, p.HeirID, p.Will.GuardianID); gID != 0 {
			if len(ws.Graph.FindBetween(gID, p.HeirID, kernel.RelGuardian)) == 0 {
				ws.Graph.Add(kernel.Relation{From: gID, To: p.HeirID, Kind: kernel.RelGuardian, Strength: 70, CreatedAt: ws.Clock.Tick})
			}
			if gEnt := ws.Entities.Get(gID); gEnt != nil {
				if gPC, okG, _ := kernel.GetComponent[modern.PersonComponent](gEnt, ctx.Components, modern.CompPerson); okG && gPC.ResidenceCityID != 0 {
					heirPC.ResidenceCityID = gPC.ResidenceCityID
					heirPC.ResidenceCountryID = gPC.ResidenceCountryID
					heirPC.TaxResidencyCountryID = gPC.TaxResidencyCountryID
					for _, le := range slices.Clone(ws.Graph.Outgoing(p.HeirID, kernel.RelLocatedIn)) {
						ws.Graph.Remove(le.ID)
					}
					ws.Graph.Add(kernel.Relation{From: p.HeirID, To: gPC.ResidenceCityID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
				}
			}
			if heirPC.TrustLockedUntilTick < heirPC.BirthTick+216 {
				heirPC.TrustLockedUntilTick = heirPC.BirthTick + 216
			}
			heirPCDirty = true
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.minor_guardian_assigned", map[string]kernel.ParamValue{
				"Guardian": kernel.EntityParam(gID),
				"Heir":     kernel.EntityParam(p.HeirID),
			}), nil)
		}
	}
	if heirPCDirty {
		_ = kernel.SetComponent(heirEnt, ctx.Components, modern.CompPerson, heirPC)
	}

	if fromEnt := ws.Entities.Get(p.FromID); fromEnt != nil {
		if pc, has, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, ctx.Components, modern.CompPerson); has {
			pc.Retired = true
			if pc.CivicOffice != nil {
				if pc.CivicOffice.CampaignWarChestLocal > 0 {
					trID, hhID, ccy := p.TreasuryID, p.HHPoolID, pc.CivicOffice.Currency
					if pc.CivicOffice.CountryID != 0 {
						if oCEnt := ws.Entities.Get(pc.CivicOffice.CountryID); oCEnt != nil {
							if occ, okO, _ := kernel.GetComponent[modern.CountryComponent](oCEnt, ctx.Components, modern.CompCountry); okO {
								if occ.TreasuryID != 0 {
									trID = occ.TreasuryID
								}
								if occ.HouseholdPoolID != 0 {
									hhID = occ.HouseholdPoolID
								}
								if ccy == "" {
									ccy = occ.Currency
								}
							}
						}
					}
					if ccy == "" {
						ccy = p.LocalCcy
					}
					if trID != 0 && hhID != 0 && ccy != "" {
						_ = ws.Ledger.Transfer(ws.Clock.Tick, trID, hhID, ccy, pc.CivicOffice.CampaignWarChestLocal, "politics:campaign_refund_pool", true)
					}
					pc.CivicOffice.CampaignWarChestLocal = 0
				}
				pc.CivicOffice.Rung = 0
				pc.CivicOffice.CampaignActive = false
			}
			_ = kernel.SetComponent(fromEnt, ctx.Components, modern.CompPerson, pc)
		}
	}
	// Step 4b (v1.3.0 Pet Custody & Inheritance): transfer, rehome, or keep companion animals on retiree.
	if fromEnt := ws.Entities.Get(p.FromID); fromEnt != nil {
		if fromHC, okFH, _ := kernel.GetComponent[modern.HealthComponent](fromEnt, ctx.Components, modern.CompHealth); okFH && len(fromHC.Pets) > 0 {
			policy := modern.NormalizePetCustodyPolicy(p.PetCustodyPolicy)
			if !p.FromAlive && policy == modern.PetCustodyStayRetiree {
				policy = modern.PetCustodyTransferHeir
			}
			switch policy {
			case modern.PetCustodyStayRetiree:
				// Retiree remains alive and keeps their companion animals.
			case modern.PetCustodyRehome:
				rehomed := len(fromHC.Pets)
				fromHC.Pets = nil
				_ = kernel.SetComponent(fromEnt, ctx.Components, modern.CompHealth, fromHC)
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_estate_rehomed", map[string]kernel.ParamValue{
					"Count": kernel.IntParam(int64(rehomed)),
					"From":  kernel.EntityParam(p.FromID),
				}), nil)
			default: // PetCustodyTransferHeir
				heirHC, _, _ := kernel.GetComponent[modern.HealthComponent](heirEnt, ctx.Components, modern.CompHealth)
				transferred := 0
				rehomedExcess := 0
				for _, pet := range fromHC.Pets {
					if len(heirHC.Pets) < modern.MaxInheritedPets {
						if !p.FromAlive {
							pet.Health = clampFloat(pet.Health-8.0, 35, 100)
						}
						heirHC.Pets = append(heirHC.Pets, pet)
						transferred++
					} else {
						rehomedExcess++
					}
				}
				fromHC.Pets = nil
				_ = kernel.SetComponent(fromEnt, ctx.Components, modern.CompHealth, fromHC)
				_ = kernel.SetComponent(heirEnt, ctx.Components, modern.CompHealth, heirHC)
				if transferred > 0 {
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_inherited", map[string]kernel.ParamValue{
						"Count": kernel.IntParam(int64(transferred)),
						"From":  kernel.EntityParam(p.FromID),
					}), nil)
				}
				if rehomedExcess > 0 {
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_estate_rehomed", map[string]kernel.ParamValue{
						"Count": kernel.IntParam(int64(rehomedExcess)),
						"From":  kernel.EntityParam(p.FromID),
					}), nil)
				}
			}
		}
	}

	ws.ActiveActorID = p.HeirID
	// V32-SIM-24: Clear predecessor-queued planned actions on actor handover so they never run against the heir.
	ws.PlannedActions = nil

	// Step 5 (Syndicate Legacy): Never transfer CompSyndicate to minors; adult heirs of Capo+ face dismantling vs mantle crossroads.
	if hasFromSyn && fromSyn.Rank >= modern.SyndRankCapo {
		if p.HeirIsMinor || heirPC.AgeYears < 18 {
			for _, edge := range ws.Graph.Outgoing(p.HeirID, kernel.RelOwns) {
				if fEnt := ws.Entities.Get(edge.To); fEnt != nil && fEnt.Alive {
					if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); okF && (fc.IsSyndicateFront || fc.TaintedProceedsUSD > 0) {
						fc.IsSyndicateFront = false
						fc.TaintedProceedsUSD = 0
						_ = kernel.SetComponent(fEnt, ctx.Components, modern.CompFirm, fc)
					}
				}
			}
		} else {
			staged := modern.SyndicateProfileComponent{
				Archetype: fromSyn.Archetype,
				Rank:      modern.SyndRankNone,
				Crew:      slices.Clone(fromSyn.Crew),
				Investigation: modern.InvestigationState{
					WiretapEvidence:     fromSyn.Investigation.WiretapEvidence * 0.5,
					LegacyTailUntilTick: ws.Clock.Tick + 24,
				},
			}
			_ = kernel.SetComponent(heirEnt, ctx.Components, modern.CompSyndicate, staged)
			if !modern.HasPendingInterruptStorylet(ws, modern.StoryletInheritSyndicate) {
				intr := modern.BuildInheritSyndicateInterrupt(ws.Clock.Tick, fromSyn.Archetype)
				intr.EventSeq = ws.NextEventSeq()
				ws.EnqueueInterrupt(intr)
			}
		}
	}

	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.passed_to_heir", map[string]kernel.ParamValue{
		"Heir": kernel.EntityParam(p.HeirID),
	}), nil)
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.dynasty_succeeded", map[string]kernel.ParamValue{
		"Generation": kernel.IntParam(int64(nextGen)),
		"Ancestor":   kernel.EntityParam(p.FromID),
		"Heir":       kernel.EntityParam(p.HeirID),
		"Heirlooms":  kernel.IntParam(int64(heirloomCount)),
	}), nil)
	if fromPCSnap.HeirLetter != "" {
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.heir_letter_received", map[string]kernel.ParamValue{
			"From":   kernel.EntityParam(p.FromID),
			"Letter": kernel.StrParam(fromPCSnap.HeirLetter),
		}), nil)
	}
	if fromPCSnap.FuneralWishes != "" {
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.funeral_wishes_noted", map[string]kernel.ParamValue{
			"From":   kernel.EntityParam(p.FromID),
			"Wishes": kernel.StrParam(fromPCSnap.FuneralWishes),
		}), nil)
	}
	return nil
}

func resolveMinorGuardianForHeir(ws *kernel.WorldState, comps *kernel.ComponentRegistry, fromID, heirID, willGuardianID kernel.EntityID) kernel.EntityID {
	isValidAdult := func(id kernel.EntityID) bool {
		if id == 0 || id == fromID || id == heirID {
			return false
		}
		ent := ws.Entities.Get(id)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindPerson {
			return false
		}
		pc, ok, _ := kernel.GetComponent[modern.PersonComponent](ent, comps, modern.CompPerson)
		return ok && pc.AgeYears >= 18 && pc.LegalStatus != modern.LegalStatusIncarcerated
	}
	// 1. Living co-parent (any incoming RelChild on heir other than fromID).
	var coParents []kernel.EntityID
	for _, edge := range ws.Graph.Incoming(heirID, kernel.RelChild) {
		if isValidAdult(edge.From) {
			coParents = append(coParents, edge.From)
		}
	}
	slices.SortFunc(coParents, cmp.Compare[kernel.EntityID])
	if len(coParents) > 0 {
		return coParents[0]
	}
	// 2. Named guardian in formal Will.
	if isValidAdult(willGuardianID) {
		return willGuardianID
	}
	// 3. Living adult kin of heir or deceased parent.
	for _, rk := range []string{kernel.RelParent, kernel.RelSibling, kernel.RelGrandparent, kernel.RelAuntUncle, kernel.RelCousin, kernel.RelInLaw} {
		var cands []kernel.EntityID
		for _, edge := range ws.Graph.Outgoing(heirID, rk) {
			if id := edge.OtherEnd(heirID); isValidAdult(id) {
				cands = append(cands, id)
			}
		}
		for _, edge := range ws.Graph.Outgoing(fromID, rk) {
			if id := edge.OtherEnd(fromID); isValidAdult(id) {
				cands = append(cands, id)
			}
		}
		slices.SortFunc(cands, cmp.Compare[kernel.EntityID])
		if len(cands) > 0 {
			return cands[0]
		}
	}
	return 0
}
