package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
	"worldline/internal/statsdb"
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
	e.RegisterCommand(CmdSwitchActor, &switchActorHandler{eng: e})
	e.RegisterCommand(CmdPassToHeir, &passToHeirHandler{eng: e})
	registerRomanceCommands(e)
	registerV0121ConflictCommands(e)
	registerV0122ExpandedRelationshipCommands(e)
	registerV0130NetworkingCommands(e)
	registerV0131IdentityCommands(e)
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
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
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
		Label:  kernel.NewTextRef("modern.delta.trust", nil),
		Before: "-",
		After:  fmt.Sprintf("+%.0f%%", trustDelta),
		Delta:  h.eng.RenderTextRef("en", kernel.NewTextRef("modern.social_kind."+p.Kind, nil)),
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
	TargetID kernel.EntityID `json:"target_id"`
	Prenup   bool            `json:"prenup,omitempty"`
}

type marryPlan struct {
	ActorID     kernel.EntityID
	TargetID    kernel.EntityID
	PartnerRel  kernel.RelationID
	CityID      kernel.EntityID
	CtryID      kernel.EntityID
	Currency    kernel.ResourceID
	TreasuryID  kernel.EntityID
	HHPoolID    kernel.EntityID
	DepthUSD    kernel.Amount
	PrenupFee   kernel.Amount
	RegFee      kernel.Amount
	ApplyPrenup bool
}

type marryHandler struct{ eng *Engine }

func (h *marryHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p MarryPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: fmt.Sprintf("marriage requires age 18+ (current age %d)", pc.AgeYears),
		}
	}
	if hasMar, _ := modern.HasActiveLegalMarriage(state, actor.ID); hasMar {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted,
			Detail: "already_married",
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
	for _, relKind := range []string{kernel.RelParent, kernel.RelSibling, kernel.RelGrandparent, kernel.RelAuntUncle, kernel.RelChild} {
		if len(state.Graph.FindBetween(actor.ID, target.ID, relKind)) > 0 || len(state.Graph.FindBetween(target.ID, actor.ID, relKind)) > 0 {
			return ActionPlan{}, fmt.Errorf("%w: cannot marry a close blood relative", ErrInvalidCommand)
		}
	}
	modern.EnsurePersonIdentity(state.Seed, actor.ID, &pc)
	modern.EnsurePersonIdentity(state.Seed, target.ID, &tpc)
	if !modern.AreRomanticallyCompatible(pc, tpc) {
		return ActionPlan{}, &ActionBlockedError{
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
					Status:       wire.ActionStatusPrereq,
					PrereqTextEN: "Civil Union",
					PrereqTextRU: "Гражд. союз",
					Detail:       "modern.err.use_civil_union",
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
	eligible := st == modern.StageEngaged || ((st == modern.StageCohabiting || st == modern.StageExclusive) && rel.Strength >= 75)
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
	totalCashOut := prenupFee + regFee
	if totalCashOut > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, totalCashOut) {
		detail := "insufficient funds for prenuptial drafting"
		if regFee > 0 && prenupFee == 0 {
			detail = "insufficient funds for foreign marriage registration"
		}
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: totalCashOut,
			RequiredCcy:   cc.Currency,
			Detail:        detail,
		}
	}

	deltas := []PlanDelta{{
		Label:  kernel.NewTextRef("modern.delta.family", nil),
		Before: "Engaged",
		After:  "Married",
		Delta:  "+Spouse",
	}}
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
			ActorID:     actor.ID,
			TargetID:    p.TargetID,
			PartnerRel:  rel.ID,
			CityID:      pc.ResidenceCityID,
			CtryID:      pc.ResidenceCountryID,
			Currency:    cc.Currency,
			TreasuryID:  cc.TreasuryID,
			HHPoolID:    cc.HouseholdPoolID,
			DepthUSD:    city.MonthlyDepthUSD,
			PrenupFee:   prenupFee,
			RegFee:      regFee,
			ApplyPrenup: applyPrenup,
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
	ws.Graph.Add(kernel.Relation{
		From: p.ActorID, To: spouseID, Kind: kernel.RelSpouse,
		Symmetric: true, Strength: clampFloat(oldStrength, 80, 100), CreatedAt: ws.Clock.Tick,
		Tags: preservedTags,
		Meta: meta,
	})
	if actor := ws.Entities.Get(p.ActorID); actor != nil {
		if syncAutoPausedDatingProfile(ws, ctx.Components, actor) {
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dating_profile_paused", nil), nil)
		}
		if spEnt := ws.Entities.Get(spouseID); spEnt != nil {
			apc, hasA, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
			spc, hasS, _ := kernel.GetComponent[modern.PersonComponent](spEnt, ctx.Components, modern.CompPerson)
			if hasA && hasS && apc.ReligionID != "" && spc.ReligionID != "" && apc.ReligionID != spc.ReligionID {
				iso := ""
				if cEnt := ws.Entities.Get(p.CtryID); cEnt != nil {
					if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC {
						iso = cc.ISO3
					}
				}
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
						Body:       kernel.NewTextRef("modern.story.interfaith_marriage.body", nil),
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
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.married", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(spouseID),
	}), nil)
	return nil
}

// --- 3. Divorce Overhaul (v0.12.1 Marital Property Law, Prenups, Alimony & Ex-Spouse Preservation) ---

type DivorcePayload struct {
	SpouseID kernel.EntityID `json:"spouse_id"`
	Mode     string          `json:"mode,omitempty"` // "" | "amicable" | "contested" | "annulment"
}

type divorcePlan struct {
	ActorID       kernel.EntityID
	SpouseID      kernel.EntityID
	RelID         kernel.RelationID
	Mode          string
	Currency      kernel.ResourceID
	HHPoolID      kernel.EntityID
	DepthUSD      kernel.Amount
	LegalFee      kernel.Amount
	SplitAmtLocal kernel.Amount
	AlimonyLocal  kernel.Amount
	AlimonyMonths int
}

type divorceHandler struct{ eng *Engine }

func (h *divorceHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p DivorcePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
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
	if mode != "" && mode != "amicable" && mode != "contested" && mode != "annulment" {
		return ActionPlan{}, fmt.Errorf("%w: unknown divorce mode %q", ErrInvalidCommand, p.Mode)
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
		})
	}
	return ActionPlan{
		CommandType:      CmdDivorce,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: divorcePlan{
			ActorID:       actor.ID,
			SpouseID:      spouseID,
			RelID:         chosen.ID,
			Mode:          mode,
			Currency:      cc.Currency,
			HHPoolID:      cc.HouseholdPoolID,
			DepthUSD:      city.MonthlyDepthUSD,
			LegalFee:      legalFee,
			SplitAmtLocal: splitAmtLocal,
			AlimonyLocal:  alimonyAmt,
			AlimonyMonths: alimonyMos,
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
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+divShock, 0, 100)
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.divorced_settlement", map[string]kernel.ParamValue{
		"Target":     kernel.EntityParam(p.SpouseID),
		"Mode":       kernel.RefParam(kernel.NewTextRef("modern.divorce.mode."+p.Mode, nil)),
		"Settlement": kernel.MoneyValParam(p.SplitAmtLocal, p.Currency),
	}), nil)
	return nil
}

// --- 4. HaveChild ---

type HaveChildPayload struct{}

type haveChildPlan struct {
	ActorID      kernel.EntityID
	CityID       kernel.EntityID
	CountryID    kernel.EntityID
	Currency     kernel.ResourceID
	HHPoolID     kernel.EntityID
	MonthlyCost  kernel.Amount
	ChildOrdinal int64
}

type haveChildHandler struct{ eng *Engine }

func (h *haveChildHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 || pc.AgeYears > 58 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			MaxAge: 58,
			Detail: fmt.Sprintf("age %d outside parenting range [18, 58]", pc.AgeYears),
		}
	}
	if !hasLivingSpouse(state, actor.ID) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Spouse",
			PrereqTextRU: "Брак",
			Detail:       "requires a living spouse or partner",
		}
	}
	if pc.PregnancyMonthsLeft > 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "already_pregnant",
		}
	}
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelSpouse) {
		if spEnt := state.Entities.Get(edge.OtherEnd(actor.ID)); spEnt != nil && spEnt.Alive {
			if spc, okS, _ := kernel.GetComponent[modern.PersonComponent](spEnt, h.eng.Components, modern.CompPerson); okS && spc.PregnancyMonthsLeft > 0 {
				return ActionPlan{}, &ActionBlockedError{
					Status: wire.ActionStatusBlocked,
					Detail: "already_pregnant",
				}
			}
		}
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	cost, _ := kernel.MulDiv(scaledWage, 18, 100)
	if cost < 100 {
		cost = 100
	}
	childNum := int64(len(state.Graph.Outgoing(actor.ID, kernel.RelChild)) + 1)
	return ActionPlan{
		CommandType: CmdHaveChild,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.family", nil),
			Before: fmt.Sprintf("%d", childNum-1),
			After:  fmt.Sprintf("%d", childNum),
			Delta:  "+1 child",
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: haveChildPlan{
			ActorID:      actor.ID,
			CityID:       pc.ResidenceCityID,
			CountryID:    pc.ResidenceCountryID,
			Currency:     cc.Currency,
			HHPoolID:     cc.HouseholdPoolID,
			MonthlyCost:  cost,
			ChildOrdinal: childNum,
		},
	}, nil
}

func (h *haveChildHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(haveChildPlan)
	if !ok {
		return fmt.Errorf("%w: invalid have_child plan", ErrInvalidCommand)
	}
	ws := ctx.State
	childISO := "USA"
	if cEnt := ws.Entities.Get(p.CountryID); cEnt != nil {
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); ok {
			childISO = cc.ISO3
		}
	}
	var parentAInnate modern.InnateAttributes
	var parentACong []string
	var parentAPC modern.PersonComponent
	if actorEnt := ws.Entities.Get(p.ActorID); actorEnt != nil {
		if apc, hasA, _ := kernel.GetComponent[modern.PersonComponent](actorEnt, ctx.Components, modern.CompPerson); hasA {
			parentAInnate = apc.Innate
			parentACong = apc.CongenitalTraits
			parentAPC = apc
		}
	}
	parentBInnate := modern.DefaultInnateAttributes()
	var parentBCong []string
	var parentBPC modern.PersonComponent
	var hasPartner bool
	for _, k := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		if spouses := ws.Graph.Outgoing(p.ActorID, k); len(spouses) > 0 {
			if spEnt := ws.Entities.Get(spouses[0].OtherEnd(p.ActorID)); spEnt != nil {
				if spc, hasB, _ := kernel.GetComponent[modern.PersonComponent](spEnt, ctx.Components, modern.CompPerson); hasB {
					parentBInnate = spc.Innate
					parentBCong = spc.CongenitalTraits
					parentBPC = spc
					hasPartner = true
					break
				}
			}
		}
	}
	chRNG := kernel.SplitRNG(ws.Seed, "child_name", p.ActorID, ws.Clock.Tick+kernel.Tick(p.ChildOrdinal))
	chSex, chGender, chOrient := modern.SampleIdentity(chRNG)
	chHer := modern.BlendParentHeritage(parentAPC.Heritage, parentBPC.Heritage)
	chPool := parentAPC.CulturePoolID
	chDecl := ""
	if domEth := modern.PrimaryEthnicity(chHer); domEth != "" {
		if spec, okSpec := statsdb.LookupEthnicity(domEth); okSpec {
			if spec.NamingPoolID != "" {
				chPool = spec.NamingPoolID
			}
			chDecl = spec.DeclensionClass
		}
	}
	surEN := statsdb.ExtractSurname(parentAPC.FullNameEN)
	surRU := statsdb.ExtractSurname(parentAPC.FullNameRU)
	if hasPartner && modern.CountrySurnameNorm(childISO) != "matrilineal" &&
		parentAPC.BiologicalSex != modern.BioSexMale && parentBPC.BiologicalSex == modern.BioSexMale {
		if sEN := statsdb.ExtractSurname(parentBPC.FullNameEN); sEN != "" {
			surEN = sEN
		}
		if sRU := statsdb.ExtractSurname(parentBPC.FullNameRU); sRU != "" {
			surRU = sRU
		}
	}
	femaleCh := chSex == modern.BioSexFemale
	var chIdent statsdb.GeneratedIdentity
	if chPool != "" && surEN != "" {
		chIdent = statsdb.GenerateRelativeIdentityForPool(chRNG, childISO, chPool, surEN, surRU, chDecl, &femaleCh)
	} else if chPool != "" {
		chIdent = statsdb.GenerateIdentityForPool(chRNG, childISO, chPool, chSex, chDecl)
	} else if surEN != "" {
		chIdent = statsdb.GenerateRelativeIdentity(chRNG, childISO, surEN, surRU, &femaleCh)
	} else {
		chIdent = statsdb.GenerateIdentityForSex(chRNG, childISO, chSex)
	}
	chRel, chObs := modern.InheritChildReligion(
		kernel.SplitRNG(ws.Seed, "child_rel_hc", p.ActorID, ws.Clock.Tick+kernel.Tick(p.ChildOrdinal)),
		modern.ReligionID(parentAPC.ReligionID), modern.ReligionID(parentBPC.ReligionID),
		modern.ReligiosityLevel(parentAPC.Religiosity), modern.ReligiosityLevel(parentBPC.Religiosity),
	)
	chApt := statsdb.InheritBirthAptitude(
		kernel.SplitRNG(ws.Seed, "child_aptitude", p.ActorID, ws.Clock.Tick+kernel.Tick(p.ChildOrdinal)),
		parentAInnate, parentBInnate, parentACong, parentBCong,
	)
	child := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		DefID: "modern:person:child",
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(chIdent.FullNameEN),
			"ru": kernel.StrParam(chIdent.FullNameRU),
		}),
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health": 94, "core:stat:stress": 4, "core:stat:education": 5, "core:stat:credit_score": 650,
		},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	if err := kernel.SetComponent(child, ctx.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:            chIdent.FullNameEN,
		FullNameRU:            chIdent.FullNameRU,
		NationalityEN:         chIdent.NationalityEN,
		NationalityRU:         chIdent.NationalityRU,
		BiologicalSex:         chSex,
		GenderIdentity:        chGender,
		RomanticOrientation:   chOrient,
		TransitionState:       modern.TransitionNone,
		Heritage:              chHer,
		CulturePoolID:         chPool,
		ReligionID:            string(chRel),
		UpbringingReligionID:  string(chRel),
		Religiosity:           string(chObs),
		BirthCityID:           p.CityID,
		BirthTick:             ws.Clock.Tick,
		AgeYears:              0,
		CitizenshipCountryID:  p.CountryID,
		ResidenceCountryID:    p.CountryID,
		ResidenceCityID:       p.CityID,
		TaxResidencyCountryID: p.CountryID,
		LifestyleTier:         modern.LifestyleModest,
		BandwidthCap:          modern.PersonalBandwidthCap(chApt.Innate, chApt.CongenitalTraits),
		Innate:                chApt.Innate,
		CongenitalTraits:      chApt.CongenitalTraits,
		RevealedCongenital:    chApt.RevealedCongenital,
		Traits:                []string{"curious"},
	}); err != nil {
		return err
	}
	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: child.ID, Kind: kernel.RelChild, Strength: 90, CreatedAt: ws.Clock.Tick})
	ws.Graph.Add(kernel.Relation{From: child.ID, To: p.ActorID, Kind: kernel.RelParent, Strength: 90, CreatedAt: ws.Clock.Tick})
	if p.HHPoolID != 0 {
		ws.Contracts.Add(kernel.Contract{
			Kind:      "childcare",
			Direction: kernel.DirectionOutflow,
			Priority:  kernel.PriorityEssential,
			Payer:     p.ActorID,
			Payee:     p.HHPoolID,
			Resource:  p.Currency,
			Amount:    p.MonthlyCost,
			OnDefault: kernel.DefaultAccrueArrears,
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: ws.Clock.Tick + 216, // 18 years
			Active:    true,
		})
	}
	if actorEnt := ws.Entities.Get(p.ActorID); actorEnt != nil {
		if apc, hasA, _ := kernel.GetComponent[modern.PersonComponent](actorEnt, ctx.Components, modern.CompPerson); hasA {
			birthShock := modern.StressEventShock(10.0, apc.Innate, apc.CongenitalTraits, apc.CrisisAdaptation)
			actorEnt.BaseStats["core:stat:stress"] = clampFloat(actorEnt.BaseStats["core:stat:stress"]+birthShock, 0, 100)
			apc.ActiveTraumas = modern.UpsertTrauma(apc.ActiveTraumas, modern.StressTrauma{
				ID:          fmt.Sprintf("newborn:%d", child.ID),
				Kind:        "newborn",
				SourceKey:   "modern.delta.family",
				TargetID:    child.ID,
				InitialLoad: 6.0,
				HalfLifeMo:  2.0,
				StartTick:   ws.Clock.Tick,
				ExpiresTick: ws.Clock.Tick + 4,
			}, ws.Clock.Tick)
			_ = kernel.SetComponent(actorEnt, ctx.Components, modern.CompPerson, apc)
		}
	}
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventReliefShock,
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextEventSeq(),
		SourceID: p.ActorID,
		Payload: modern.ReliefShockPayload{
			PersonID: p.ActorID,
			Key:      "child_birth",
			Shock:    modern.ReliefShockChildBirth(int(p.ChildOrdinal)),
		},
	})
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_born", map[string]kernel.ParamValue{
		"Child": kernel.EntityParam(child.ID),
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
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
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
			},
			{
				Label:  kernel.NewTextRef("modern.delta.upkeep", nil),
				Before: h.eng.FormatDisplayMoney(beforeCost, cc.Currency),
				After:  h.eng.FormatDisplayMoney(afterCost, cc.Currency),
				Delta:  fmt.Sprintf("%+d", afterCost-beforeCost),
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
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	curEnt := state.Entities.Get(state.ActiveActorID)
	if curEnt == nil {
		return ActionPlan{}, fmt.Errorf("%w: no active actor", ErrInvalidCommand)
	}
	curPC, hasCurPC, _ := kernel.GetComponent[modern.PersonComponent](curEnt, h.eng.Components, modern.CompPerson)
	if !hasCurPC || curPC.Mode != modern.LaunchModeCustomBirth {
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
			Label:  kernel.NewTextRef("modern.delta.actor", nil),
			Before: curName,
			After:  targetName,
			Delta:  "Switch perspective",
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

// --- 6. PassToHeir (Dynastic Succession with Inheritance Tax & 5% Probate Friction) ---

type PassToHeirPayload struct {
	HeirID kernel.EntityID `json:"heir_id"`
}

type passToHeirPlan struct {
	FromID             kernel.EntityID
	HeirID             kernel.EntityID
	InheritanceTaxRate float64
	TreasuryID         kernel.EntityID
	HHPoolID           kernel.EntityID
}

type passToHeirHandler struct{ eng *Engine }

func (h *passToHeirHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p PassToHeirPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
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
	if !ok || heirPC.AgeYears < 18 {
		return ActionPlan{}, fmt.Errorf("%w: heir %d must be at least age 18", ErrInvalidCommand, p.HeirID)
	}

	var taxRate float64
	var trID, hhID kernel.EntityID
	if cEnt := state.Entities.Get(fromPC.TaxResidencyCountryID); cEnt != nil {
		if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry); okCC {
			taxRate = cc.InheritanceTaxRate
			trID = cc.TreasuryID
			hhID = cc.HouseholdPoolID
		}
	}
	return ActionPlan{
		CommandType: CmdPassToHeir,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.inheritance", nil),
			Before: h.eng.RenderTextRef("en", from.NameRef),
			After:  h.eng.RenderTextRef("en", heir.NameRef),
			Delta:  fmt.Sprintf("-%.0f%% estate tax, -5%% probate", taxRate*100),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: passToHeirPlan{
			FromID:             from.ID,
			HeirID:             heir.ID,
			InheritanceTaxRate: taxRate,
			TreasuryID:         trID,
			HHPoolID:           hhID,
		},
	}, nil
}

func (*passToHeirHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(passToHeirPlan)
	if !ok {
		return fmt.Errorf("%w: invalid pass_to_heir plan", ErrInvalidCommand)
	}
	ws := ctx.State

	// 1. Transfer all positive currency balances in deterministic sorted currency order with inheritance tax + 5% probate friction.
	ccys := make([]kernel.ResourceID, 0, len(ws.Ledger.FXRates))
	for ccy := range ws.Ledger.FXRates {
		ccys = append(ccys, ccy)
	}
	slices.Sort(ccys)
	for _, ccy := range ccys {
		bal := ws.Ledger.Balance(p.FromID, ccy)
		if bal <= 0 {
			continue
		}
		taxBps := int64(math.Round(clampFloat(p.InheritanceTaxRate, 0, 0.60) * 10_000))
		taxAmt, _ := kernel.MulDiv(bal, taxBps, 10_000)
		probateAmt, _ := kernel.MulDiv(bal, 500, 10_000) // 5% probate friction
		if taxAmt+probateAmt > bal {
			probateAmt = 0
			taxAmt = bal / 2
		}
		if taxAmt > 0 && p.TreasuryID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, p.FromID, p.TreasuryID, ccy, taxAmt, "estate:inheritance_tax", false)
		}
		if probateAmt > 0 && p.HHPoolID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, p.FromID, p.HHPoolID, ccy, probateAmt, "estate:probate_fee", false)
		}
		if rem := ws.Ledger.Balance(p.FromID, ccy); rem > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, p.FromID, p.HeirID, ccy, rem, "estate:transfer", false)
		}
	}

	// 2. Transfer ownership edges (equities, bonds, properties, businesses, items) cleanly to HeirID.
	owns := slices.Clone(ws.Graph.Outgoing(p.FromID, kernel.RelOwns))
	for _, edge := range owns {
		targetID := edge.To
		metaCopy := make(map[string]float64, len(edge.Meta))
		for k, v := range edge.Meta {
			metaCopy[k] = v
		}
		ws.Graph.Remove(edge.ID)
		ws.Graph.Add(kernel.Relation{
			From:      p.HeirID,
			To:        targetID,
			Kind:      kernel.RelOwns,
			Meta:      metaCopy,
			CreatedAt: ws.Clock.Tick,
		})
	}

	// Mark predecessor retired and switch control to HeirID.
	if fromEnt := ws.Entities.Get(p.FromID); fromEnt != nil {
		if pc, has, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, ctx.Components, modern.CompPerson); has {
			pc.Retired = true
			_ = kernel.SetComponent(fromEnt, ctx.Components, modern.CompPerson, pc)
		}
	}
	ws.ActiveActorID = p.HeirID
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.passed_to_heir", map[string]kernel.ParamValue{
		"Heir": kernel.EntityParam(p.HeirID),
	}), nil)
	return nil
}
