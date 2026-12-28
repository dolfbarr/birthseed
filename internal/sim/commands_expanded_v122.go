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

const (
	CmdStartAffair             = "start_affair"
	CmdFlingEncounter          = "fling_encounter"
	CmdProposeOpenRelationship = "propose_open_relationship"
	CmdAddPolyPartner          = "add_poly_partner"
	CmdCloseRelationship       = "close_relationship"
	CmdSetContraception        = "set_contraception"
)

func registerV0122ExpandedRelationshipCommands(e *Engine) {
	e.RegisterCommand(CmdStartAffair, &startAffairHandler{eng: e})
	e.RegisterCommand(CmdFlingEncounter, &flingEncounterHandler{eng: e})
	e.RegisterCommand(CmdProposeOpenRelationship, &proposeOpenRelHandler{eng: e})
	e.RegisterCommand(CmdAddPolyPartner, &addPolyPartnerHandler{eng: e})
	e.RegisterCommand(CmdCloseRelationship, &closeRelationshipHandler{eng: e})
	e.RegisterCommand(CmdSetContraception, &setContraceptionHandler{eng: e})
}

func v0122ValidateAdultRomanticTarget(state *kernel.WorldState, comps *kernel.ComponentRegistry, actor *kernel.Entity, actorPC modern.PersonComponent, targetID kernel.EntityID) (*kernel.Entity, modern.PersonComponent, error) {
	if targetID == 0 {
		return nil, modern.PersonComponent{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Adult contact",
			PrereqTextRU: "Взрослый контакт",
			Detail:       "invalid_target",
		}
	}
	target := state.Entities.Get(targetID)
	if target == nil || target.Kind != kernel.KindPerson || target.ID == actor.ID || !target.Alive {
		return nil, modern.PersonComponent{}, fmt.Errorf("%w: invalid target person %d", ErrInvalidCommand, targetID)
	}
	tpc, hasTPC, _ := kernel.GetComponent[modern.PersonComponent](target, comps, modern.CompPerson)
	if !hasTPC || tpc.AgeYears < 18 {
		return nil, modern.PersonComponent{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: "target must be an adult age 18+",
		}
	}
	resISO := resolveCountryISO3(state, comps, actorPC.ResidenceCountryID)
	if modern.HasForbiddenRomanticEdgeInCountry(state.Graph, actor.ID, target.ID, resISO) {
		return nil, modern.PersonComponent{}, fmt.Errorf("%w: cannot pursue romance with a close blood relative", ErrInvalidCommand)
	}
	modern.EnsurePersonIdentity(state.Seed, actor.ID, &actorPC)
	modern.EnsurePersonIdentity(state.Seed, target.ID, &tpc)
	if !modern.AreRomanticallyCompatible(actorPC, tpc) {
		return nil, modern.PersonComponent{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "target orientation or gender does not match",
		}
	}
	return target, tpc, nil
}

func v0122ScaledWagePctFee(state *kernel.WorldState, city modern.CityComponent, cc modern.CountryComponent, pct int64, minFloor kernel.Amount) kernel.Amount {
	scaled := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	fee, _ := kernel.MulDiv(scaled, pct, 100)
	if fee < minFloor {
		fee = minFloor
	}
	return fee
}

func v0122RemoveConflictingRomanticEdges(ws *kernel.WorldState, a, b kernel.EntityID) (oldStrength float64, oldMeta map[string]float64, oldTags []string) {
	oldMeta = make(map[string]float64)
	for _, kind := range []string{kernel.RelFling, kernel.RelAppMatch, kernel.RelPartner, kernel.RelAcquaintance, kernel.RelFriend, kernel.RelColleague, kernel.RelBoss, kernel.RelMentor, kernel.RelExPartner} {
		for _, eid := range ws.Graph.FindBetween(a, b, kind) {
			if rel := ws.Graph.Get(eid); rel != nil {
				if rel.Strength > oldStrength {
					oldStrength = rel.Strength
				}
				for k, v := range rel.Meta {
					oldMeta[k] = v
				}
				for _, t := range rel.Tags {
					if strings.HasPrefix(t, "origin:") || strings.HasPrefix(t, "intent:") || strings.HasPrefix(t, "hobby_") || t == "was_boss" || t == "values_checked" || t == "verified_video" {
						oldTags = appendUniqueTag(oldTags, t)
					}
				}
				if kind == kernel.RelFling || kind == kernel.RelAppMatch || kind == kernel.RelPartner || kind == kernel.RelExPartner {
					ws.Graph.Remove(rel.ID)
				}
			}
		}
	}
	return oldStrength, oldMeta, oldTags
}

func v0122PromoteOrAttachPartnerEdge(ws *kernel.WorldState, actorID, targetID kernel.EntityID, stage, mode string) *kernel.Relation {
	oldStr, meta, tags := v0122RemoveConflictingRomanticEdges(ws, actorID, targetID)
	if oldStr < 40 {
		oldStr = 45
	}
	if meta[modern.MetaRomance] < 50 {
		meta[modern.MetaRomance] = 55
	}
	meta[modern.MetaStageSince] = float64(ws.Clock.Tick)
	if meta[modern.MetaRomanceSince] == 0 {
		meta[modern.MetaRomanceSince] = float64(ws.Clock.Tick)
	}
	meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
	meta[modern.MetaLastQualityTick] = float64(ws.Clock.Tick)
	if mode == modern.RelModePolyPartner || mode == modern.RelModePolyPrimary {
		meta[modern.MetaPolyComfort] = 65
	}
	tags = appendUniqueTag(tags, stage)
	tags = appendUniqueTag(tags, "rel_mode:"+mode)
	return ws.Graph.Add(kernel.Relation{
		From:      actorID,
		To:        targetID,
		Kind:      kernel.RelPartner,
		Symmetric: true,
		Strength:  clampFloat(oldStr, 0, 100),
		Tags:      tags,
		Meta:      meta,
		CreatedAt: ws.Clock.Tick,
	})
}

func v0122ActivePrimaryEdge(ws *kernel.WorldState, actorID kernel.EntityID) (*kernel.Relation, string) {
	for _, kind := range []string{kernel.RelSpouse, kernel.RelPartner} {
		for _, e := range ws.Graph.Outgoing(actorID, kind) {
			rel := ws.Graph.Get(e.ID)
			if rel == nil {
				continue
			}
			st := modern.RelationStage(rel)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp {
				continue
			}
			if other := ws.Entities.Get(rel.OtherEnd(actorID)); other != nil && other.Alive {
				return rel, modern.RelationMode(rel)
			}
		}
	}
	return nil, ""
}

// --- 1. CmdStartAffair ---

type StartAffairPayload struct {
	TargetID kernel.EntityID `json:"target_id"`
}

type startAffairPlan struct {
	ActorID  kernel.EntityID
	TargetID kernel.EntityID
	Currency kernel.ResourceID
	HHPoolID kernel.EntityID
	DepthUSD kernel.Amount
	Cost     kernel.Amount
	Odds     float64
}

type startAffairHandler struct{ eng *Engine }

func (h *startAffairHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p StartAffairPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot start affair while incarcerated"}
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "requires age 18+"}
	}
	primaryRel, primaryMode := v0122ActivePrimaryEdge(state, actor.ID)
	if primaryRel == nil || primaryMode != modern.RelModeMonogamous || modern.RelationStage(primaryRel) == modern.StageDating || modern.RelationStage(primaryRel) == modern.StageCasual {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Monogamous partner", PrereqTextRU: "Моногамный партнёр", Detail: "affair_requires_monogamy"}
	}
	if modern.HasActiveAffairEdge(state, actor.ID) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "already maintaining an active secret affair"}
	}
	target, tpc, err := v0122ValidateAdultRomanticTarget(state, h.eng.Components, actor, pc, p.TargetID)
	if err != nil {
		return ActionPlan{}, err
	}
	if target.ID == primaryRel.OtherEnd(actor.ID) || len(state.Graph.FindBetween(actor.ID, target.ID, kernel.RelSpouse)) > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot start a secret affair with primary spouse or partner"}
	}
	cost := v0122ScaledWagePctFee(state, city, cc, 3, 200)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, cost) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: cost, RequiredCcy: cc.Currency,
			Detail: "insufficient funds to start affair",
		}
	}
	compat := 55.0
	if rel := findAnySocialEdge(state, actor.ID, target.ID, []string{kernel.RelFling, kernel.RelAppMatch, kernel.RelFriend, kernel.RelColleague, kernel.RelBoss, kernel.RelAcquaintance, kernel.RelExPartner}); rel != nil {
		if rel.Meta[modern.MetaCompatibility] > 0 {
			compat = rel.Meta[modern.MetaCompatibility]
		}
	}
	isMar, _ := modern.HasActiveLegalMarriage(state, actor.ID)
	targetPartnered, _ := modern.HasActiveExclusiveOrMarried(state, target.ID)
	res := modern.ComputeStartAffairOdds(
		compat, modern.CharismaOddsBias(pc.Innate, pc.CongenitalTraits),
		tpc.Traits, isMar, targetPartnered,
	)
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdStartAffair,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore-cost, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(cost, cc.Currency),
		}},
		Odds: oddsFromResult(h.eng, "en", res),
		InternalData: startAffairPlan{
			ActorID: actor.ID, TargetID: target.ID, Currency: cc.Currency,
			HHPoolID: cc.HouseholdPoolID, DepthUSD: city.MonthlyDepthUSD, Cost: cost, Odds: res.FinalOdds,
		},
	}, nil
}

func (h *startAffairHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(startAffairPlan)
	if !ok {
		return fmt.Errorf("%w: invalid start_affair plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.Cost > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.Cost, depth, "social:affair_cover"); err != nil {
			return err
		}
	}
	if kernel.SplitRNG(ws.Seed, "start_affair", p.TargetID, ws.Clock.Tick).Float64() >= p.Odds {
		if actor := ws.Entities.Get(p.ActorID); actor != nil {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
		}
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.affair_rejected", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)
		return nil
	}
	v0122PromoteOrAttachPartnerEdge(ws, p.ActorID, p.TargetID, modern.StageSteadyNonMarital, modern.RelModeAffairSecret)
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.affair_started", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)
	return nil
}

// --- 2. CmdFlingEncounter ---

type FlingEncounterPayload struct {
	TargetID    kernel.EntityID `json:"target_id"`
	Unprotected bool            `json:"unprotected"`
}

type flingEncounterPlan struct {
	ActorID     kernel.EntityID
	TargetID    kernel.EntityID
	Unprotected bool
	Currency    kernel.ResourceID
	HHPoolID    kernel.EntityID
	DepthUSD    kernel.Amount
	Cost        kernel.Amount
}

type flingEncounterHandler struct{ eng *Engine }

func (h *flingEncounterHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p FlingEncounterPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "requires age 18+"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot have casual encounters while incarcerated"}
	}
	target, _, err := v0122ValidateAdultRomanticTarget(state, h.eng.Components, actor, pc, p.TargetID)
	if err != nil {
		return ActionPlan{}, err
	}
	primaryRel, primaryMode := v0122ActivePrimaryEdge(state, actor.ID)
	if primaryRel != nil && primaryRel.OtherEnd(actor.ID) != target.ID &&
		primaryMode != modern.RelModeOpen && primaryMode != modern.RelModePolyPrimary {
		existing := findAnySocialEdge(state, actor.ID, target.ID, []string{kernel.RelFling, kernel.RelPartner})
		if existing == nil || (existing.Kind != kernel.RelFling && modern.RelationMode(existing) != modern.RelModeAffairSecret) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Open or single", PrereqTextRU: "Свободен или открыт", Detail: "affair_requires_monogamy"}
		}
	}
	cost := v0122ScaledWagePctFee(state, city, cc, 2, 150)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, cost) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: cost, RequiredCcy: cc.Currency,
			Detail: "insufficient funds for casual encounter",
		}
	}
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdFlingEncounter,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore-cost, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(cost, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: flingEncounterPlan{
			ActorID: actor.ID, TargetID: target.ID, Unprotected: p.Unprotected,
			Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID, DepthUSD: city.MonthlyDepthUSD, Cost: cost,
		},
	}, nil
}

func (h *flingEncounterHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(flingEncounterPlan)
	if !ok {
		return fmt.Errorf("%w: invalid fling_encounter plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.Cost > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.Cost, depth, "social:fling_encounter"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	target := ws.Entities.Get(p.TargetID)
	if actor == nil || target == nil {
		return fmt.Errorf("%w: missing fling participants", ErrInvalidCommand)
	}
	// Preserve existing romantic edge (RelSpouse/RelPartner/RelFling) to satisfy single-romantic-edge invariant.
	existing := findAnySocialEdge(ws, actor.ID, target.ID, []string{kernel.RelSpouse, kernel.RelPartner, kernel.RelFling})
	if existing != nil {
		if existing.Meta == nil {
			existing.Meta = make(map[string]float64)
		}
		existing.Strength = clampFloat(existing.Strength+4, 0, 100)
		existing.Meta[modern.MetaRomance] = clampFloat(existing.Meta[modern.MetaRomance]+8, 0, 100)
		existing.Meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
		existing.Meta[modern.MetaLastQualityTick] = float64(ws.Clock.Tick)
	} else {
		oldStr, meta, tags := v0122RemoveConflictingRomanticEdges(ws, actor.ID, target.ID)
		if oldStr < 35 {
			oldStr = 35
		}
		meta[modern.MetaRomance] = math.Max(45, meta[modern.MetaRomance]+8)
		meta[modern.MetaChemistry] = math.Max(55, meta[modern.MetaChemistry])
		meta[modern.MetaStageSince] = float64(ws.Clock.Tick)
		meta[modern.MetaLastInteractTick] = float64(ws.Clock.Tick)
		tags = appendUniqueTag(tags, modern.StageCasual)
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: target.ID, Kind: kernel.RelFling, Symmetric: true,
			Strength: oldStr, Tags: tags, Meta: meta, CreatedAt: ws.Clock.Tick,
		})
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2.0, 0, 100)
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.fling_encounter", map[string]kernel.ParamValue{"Target": kernel.EntityParam(target.ID)}), nil)

	// Conception hazard roll under strict BioSexFemale max-1 pregnancy lock.
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	tpc, _, _ := kernel.GetComponent[modern.PersonComponent](target, ctx.Components, modern.CompPerson)
	modern.EnsurePersonIdentity(ws.Seed, actor.ID, &apc)
	modern.EnsurePersonIdentity(ws.Seed, target.ID, &tpc)
	gestEnt, otherEnt, gestPC, otherPC := actor, target, apc, tpc
	if apc.BiologicalSex == modern.BioSexMale && tpc.BiologicalSex == modern.BioSexFemale {
		gestEnt, otherEnt, gestPC, otherPC = target, actor, tpc, apc
	}
	if okC, _ := modern.CanConceive(gestPC, otherPC, gestEnt.Alive, otherEnt.Alive, ws.Clock.Tick); okC {
		stance := modern.EffectiveEncounterContraception(apc.ContraceptionStance, tpc.ContraceptionStance, p.Unprotected)
		pCon := modern.CasualEncounterConceptionProb(gestPC.AgeYears, stance, gestEnt.BaseStats["core:stat:health"], gestEnt.BaseStats["core:stat:stress"])
		if pCon > 0 && kernel.SplitRNG(ws.Seed, "fling_conception", target.ID, ws.Clock.Tick).Float64() < pCon {
			twins := 1
			if kernel.SplitRNG(ws.Seed, "twin_roll", gestEnt.ID, ws.Clock.Tick).Float64() < modern.SpontaneousTwinProb(gestPC.AgeYears) {
				twins = 2
			}
			gestPC.PregnancyMonthsLeft = 9
			gestPC.PregnancyPartnerID = otherEnt.ID
			gestPC.PregnancyFetusCount = twins
			gestPC.PregnancyConfirmed = false
			_ = kernel.SetComponent(gestEnt, ctx.Components, modern.CompPerson, gestPC)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.pregnancy_conceived", map[string]kernel.ParamValue{"Target": kernel.EntityParam(target.ID)}), nil)
		}
	}
	return nil
}

// --- 3. CmdProposeOpenRelationship ---

type ProposeOpenRelPayload struct {
	TargetID   kernel.EntityID `json:"target_id"`
	TargetMode string          `json:"target_mode"` // "open" | "poly_primary"
}

type proposeOpenRelPlan struct {
	ActorID    kernel.EntityID
	TargetID   kernel.EntityID
	RelID      kernel.RelationID
	TargetMode string
	Odds       float64
}

type proposeOpenRelHandler struct{ eng *Engine }

func (h *proposeOpenRelHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ProposeOpenRelPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.TargetMode != modern.RelModeOpen && p.TargetMode != modern.RelModePolyPrimary {
		return ActionPlan{}, fmt.Errorf("%w: target_mode must be open or poly_primary", ErrInvalidCommand)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot negotiate relationship structure while incarcerated"}
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "requires age 18+"}
	}
	rel := findAnySocialEdge(state, actor.ID, p.TargetID, []string{kernel.RelSpouse, kernel.RelPartner})
	if rel == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Partner", PrereqTextRU: "Партнёр", Detail: "requires an active partner or spouse"}
	}
	st := modern.RelationStage(rel)
	if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp || st == modern.StageSeparated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "relationship is not active"}
	}
	target := state.Entities.Get(p.TargetID)
	if target == nil || !target.Alive {
		return ActionPlan{}, fmt.Errorf("%w: invalid target partner", ErrInvalidCommand)
	}
	tpc, _, _ := kernel.GetComponent[modern.PersonComponent](target, h.eng.Components, modern.CompPerson)
	modern.EnsurePersonIdentity(state.Seed, target.ID, &tpc)
	band := modern.SocialAcceptanceBandForISO(cc.ISO3)
	hasScar := kernel.Tick(rel.Meta[modern.MetaBetrayalScarUntil]) > state.Clock.Tick
	res := modern.ComputeOpenPolyConsentOdds(
		p.TargetMode, rel.Strength, rel.Meta[modern.MetaStrain],
		modern.CharismaOddsBias(pc.Innate, pc.CongenitalTraits),
		tpc.Traits, tpc.RomanticOrientation, band, hasScar,
	)
	return ActionPlan{
		CommandType: CmdProposeOpenRelationship,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.rel_mode", nil),
			Before: modern.RelationMode(rel),
			After:  p.TargetMode,
			Delta:  p.TargetMode,
		}},
		Odds: oddsFromResult(h.eng, "en", res),
		InternalData: proposeOpenRelPlan{
			ActorID: actor.ID, TargetID: p.TargetID, RelID: rel.ID, TargetMode: p.TargetMode, Odds: res.FinalOdds,
		},
	}, nil
}

func (h *proposeOpenRelHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(proposeOpenRelPlan)
	if !ok {
		return fmt.Errorf("%w: invalid propose_open_relationship plan", ErrInvalidCommand)
	}
	ws := ctx.State
	rel := ws.Graph.Get(p.RelID)
	if rel == nil {
		return nil
	}
	if rel.Meta == nil {
		rel.Meta = make(map[string]float64)
	}
	if kernel.SplitRNG(ws.Seed, "open_rel:"+p.TargetMode, p.TargetID, ws.Clock.Tick).Float64() >= p.Odds {
		rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+6, 0, 100)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.open_rel_declined", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(p.TargetID),
			"Mode":   kernel.RefParam(kernel.NewTextRef("modern.rel.mode."+p.TargetMode, nil)),
		}), nil)
		return nil
	}
	modern.SetRelationMode(rel, p.TargetMode)
	rel.Meta[modern.MetaPolyComfort] = math.Max(60, rel.Strength*0.8)
	rel.Meta[modern.MetaLastQualityTick] = float64(ws.Clock.Tick)
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.open_rel_agreed", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(p.TargetID),
		"Mode":   kernel.RefParam(kernel.NewTextRef("modern.rel.mode."+p.TargetMode, nil)),
	}), nil)
	return nil
}

// --- 4. CmdAddPolyPartner ---

type AddPolyPartnerPayload struct {
	TargetID kernel.EntityID `json:"target_id"`
}

type addPolyPartnerPlan struct {
	ActorID    kernel.EntityID
	TargetID   kernel.EntityID
	PrimaryRel kernel.RelationID
}

type addPolyPartnerHandler struct{ eng *Engine }

func (h *addPolyPartnerHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AddPolyPartnerPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot add partners while incarcerated"}
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "requires age 18+"}
	}
	var primaryRel *kernel.Relation
	for _, kind := range []string{kernel.RelSpouse, kernel.RelPartner} {
		for _, e := range state.Graph.Outgoing(actor.ID, kind) {
			rel := state.Graph.Get(e.ID)
			if rel == nil {
				continue
			}
			m := modern.RelationMode(rel)
			if m == modern.RelModePolyPrimary || m == modern.RelModeOpen {
				primaryRel = rel
				break
			}
		}
		if primaryRel != nil {
			break
		}
	}
	if primaryRel == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Open/Poly mode", PrereqTextRU: "Открытый/поли-режим", Detail: "poly_requires_mode"}
	}
	if modern.CountCommittedPartners(state, actor.ID) >= 3 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "poly_cap_reached"}
	}
	target, _, err := v0122ValidateAdultRomanticTarget(state, h.eng.Components, actor, pc, p.TargetID)
	if err != nil {
		return ActionPlan{}, err
	}
	if len(state.Graph.FindBetween(actor.ID, target.ID, kernel.RelSpouse)) > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "target is already a spouse"}
	}
	if pids := state.Graph.FindBetween(actor.ID, target.ID, kernel.RelPartner); len(pids) > 0 {
		if rel := state.Graph.Get(pids[0]); rel != nil && modern.RelationStage(rel) != modern.StageDating && modern.RelationStage(rel) != modern.StageBrokenUp {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "target is already a committed partner"}
		}
	}
	return ActionPlan{
		CommandType: CmdAddPolyPartner,
		GuaranteedDeltas: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.rel_mode", nil),
			Before:   fmt.Sprintf("%d/3", modern.CountCommittedPartners(state, actor.ID)),
			After:    fmt.Sprintf("%d/3", modern.CountCommittedPartners(state, actor.ID)+1),
			Delta:    "+1 partner",
			DeltaRef: textRefPtr("modern.preview.plus_1_partner", nil),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: addPolyPartnerPlan{
			ActorID: actor.ID, TargetID: target.ID, PrimaryRel: primaryRel.ID,
		},
	}, nil
}

func (h *addPolyPartnerHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(addPolyPartnerPlan)
	if !ok {
		return fmt.Errorf("%w: invalid add_poly_partner plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if prim := ws.Graph.Get(p.PrimaryRel); prim != nil && modern.RelationMode(prim) == modern.RelModeOpen {
		modern.SetRelationMode(prim, modern.RelModePolyPrimary)
	}
	v0122PromoteOrAttachPartnerEdge(ws, p.ActorID, p.TargetID, modern.StageSteadyNonMarital, modern.RelModePolyPartner)
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.poly_partner_added", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)
	return nil
}

// --- 5. CmdCloseRelationship ---

type CloseRelationshipPayload struct {
	TargetID kernel.EntityID `json:"target_id"`
}

type closeRelPlan struct {
	ActorID  kernel.EntityID
	TargetID kernel.EntityID
	RelID    kernel.RelationID
}

type closeRelationshipHandler struct{ eng *Engine }

func (h *closeRelationshipHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CloseRelationshipPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "requires age 18+"}
	}
	if modern.CountCommittedPartners(state, actor.ID) > 1 || modern.CountActiveFlings(state, actor.ID) > 0 || modern.HasActiveAffairEdge(state, actor.ID) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "close_rel_active_secondaries"}
	}
	rel := findAnySocialEdge(state, actor.ID, p.TargetID, []string{kernel.RelSpouse, kernel.RelPartner})
	if rel == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Partner", PrereqTextRU: "Партнёр", Detail: "requires an active partner or spouse"}
	}
	return ActionPlan{
		CommandType: CmdCloseRelationship,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.rel_mode", nil),
			Before:    modern.RelationMode(rel),
			BeforeRef: textRefPtr("modern.rel.mode."+modern.RelationMode(rel), nil),
			After:     modern.RelModeMonogamous,
			AfterRef:  textRefPtr("modern.rel.mode."+modern.RelModeMonogamous, nil),
			Delta:     modern.RelModeMonogamous,
			DeltaRef:  textRefPtr("modern.rel.mode."+modern.RelModeMonogamous, nil),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: closeRelPlan{
			ActorID: actor.ID, TargetID: p.TargetID, RelID: rel.ID,
		},
	}, nil
}

func (h *closeRelationshipHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(closeRelPlan)
	if !ok {
		return fmt.Errorf("%w: invalid close_relationship plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if rel := ws.Graph.Get(p.RelID); rel != nil {
		modern.SetRelationMode(rel, modern.RelModeMonogamous)
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.rel_closed_monogamy", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.TargetID)}), nil)
	return nil
}

// --- 6. CmdSetContraception ---

type SetContraceptionPayload struct {
	Stance string `json:"stance"` // "none" | "barrier_pill" | "larc"
}

type setContraceptionPlan struct {
	ActorID  kernel.EntityID
	Stance   string
	Currency kernel.ResourceID
	HHPoolID kernel.EntityID
	DepthUSD kernel.Amount
	Cost     kernel.Amount
}

type setContraceptionHandler struct{ eng *Engine }

func (h *setContraceptionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetContraceptionPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.Stance != modern.ContraceptionNone && p.Stance != modern.ContraceptionBarrierPill && p.Stance != modern.ContraceptionLARC {
		return ActionPlan{}, fmt.Errorf("%w: unknown contraception stance %q", ErrInvalidCommand, p.Stance)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "requires age 18+"}
	}
	var cost kernel.Amount
	if p.Stance == modern.ContraceptionLARC {
		hp := modern.HealthProfileForISO(cc.ISO3, cc.Region, cc.GDPPerCapitaUSD, cc.LifeExpectancy)
		switch hp.Regime {
		case modern.HealthRegimeUTF:
			cost = 0
		case modern.HealthRegimeUSI:
			cost = v0122ScaledWagePctFee(state, city, cc, 2, 0)
		default:
			cost = v0122ScaledWagePctFee(state, city, cc, 4, 200)
		}
		if cost > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, cost) {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusNeedCash, RequiredMinor: cost, RequiredCcy: cc.Currency,
				Detail: "insufficient funds for LARC insertion",
			}
		}
	}
	curStance := modern.NormalizeContraceptionStance(pc.ContraceptionStance)
	deltas := []PlanDelta{{
		Label:     kernel.NewTextRef("modern.delta.contraception", nil),
		Before:    curStance,
		BeforeRef: textRefPtr("modern.contraception."+curStance, nil),
		After:     p.Stance,
		AfterRef:  textRefPtr("modern.contraception."+p.Stance, nil),
		Delta:     p.Stance,
		DeltaRef:  textRefPtr("modern.contraception."+p.Stance, nil),
	}}
	if cost > 0 {
		bal := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal-cost, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(cost, cc.Currency),
		})
	}
	return ActionPlan{
		CommandType:      CmdSetContraception,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setContraceptionPlan{
			ActorID: actor.ID, Stance: p.Stance, Currency: cc.Currency,
			HHPoolID: cc.HouseholdPoolID, DepthUSD: city.MonthlyDepthUSD, Cost: cost,
		},
	}, nil
}

func (h *setContraceptionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setContraceptionPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_contraception plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.Cost > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.Cost, depth, "health:contraception"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: missing actor entity", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return fmt.Errorf("%w: missing PersonComponent", ErrInvalidCommand)
	}
	pc.ContraceptionStance = p.Stance
	if p.Stance == modern.ContraceptionLARC {
		pc.ContraceptionExpiresTick = ws.Clock.Tick + 36
	} else {
		pc.ContraceptionExpiresTick = 0
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.contraception_set", map[string]kernel.ParamValue{
		"Stance": kernel.RefParam(kernel.NewTextRef("modern.contraception."+p.Stance, nil)),
	}), nil)
	return nil
}

// --- 7. v0.12.2 Critical & Narrative Storylet Handlers ---

func (e *Engine) resolveV0122RomanceStoryletChoice(ctx *kernel.TickContext, actor *kernel.Entity, targetID kernel.EntityID, rel *kernel.Relation, storyletID, choiceID string, intr kernel.PendingInterrupt) bool {
	ws := ctx.State
	if rel != nil && rel.Meta == nil {
		rel.Meta = make(map[string]float64)
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	if soc.ActionCooldowns == nil {
		soc.ActionCooldowns = make(map[string]kernel.Tick)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)

	switch storyletID {
	case modern.StoryletAffairDiscovery:
		loverID := intr.SecondaryTargetID
		if loverID == 0 {
			if aff := modern.FindActiveAffairEdge(ws, actor.ID); aff != nil {
				loverID = aff.OtherEnd(actor.ID)
			}
		}
		var affRel *kernel.Relation
		if loverID != 0 {
			affRel = findAnySocialEdge(ws, actor.ID, loverID, []string{kernel.RelPartner, kernel.RelFling})
		}
		sameWorkplace := affRel != nil && (modern.RelationOrigin(affRel) == modern.OriginWorkplace || modern.RelationOrigin(affRel) == modern.OriginMutual)
		primTraits := []string(nil)
		if targetID != 0 {
			if pEnt := ws.Entities.Get(targetID); pEnt != nil {
				if ppc, ok, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); ok {
					primTraits = ppc.Traits
				}
			}
		}
		affairTarget := loverID
		if affairTarget == 0 {
			affairTarget = targetID
		}
		switch choiceID {
		case "confess_apologize":
			if affRel != nil {
				ws.Graph.Remove(affRel.ID)
				if loverID != 0 {
					ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.affair_ended", map[string]kernel.ParamValue{"Target": kernel.EntityParam(loverID)}), nil)
				}
			}
			if sameWorkplace {
				actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-6, -100, 100)
			}
			if rel != nil {
				marriedOrChildren := rel.Kind == kernel.RelSpouse || len(ws.Graph.Outgoing(actor.ID, kernel.RelChild)) > 0
				stayRes := modern.ComputeAffairStayOdds(
					primTraits, marriedOrChildren, rel.Meta[modern.MetaStrain],
					kernel.Tick(rel.Meta[modern.MetaCounselingUntil]) > ws.Clock.Tick,
				)
				if kernel.SplitRNG(ws.Seed, "affair_stay", targetID, ws.Clock.Tick).Float64() < stayRes.FinalOdds {
					rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+22, 0, 100)
					rel.Meta[modern.MetaTrustCap] = 75
					rel.Meta[modern.MetaBetrayalScarUntil] = float64(ws.Clock.Tick + 24)
					rel.Strength = math.Min(rel.Strength, 75)
					ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.affair_confessed", map[string]kernel.ParamValue{
						"Target":  kernel.EntityParam(affairTarget),
						"Primary": kernel.EntityParam(targetID),
					}), nil)
				} else {
					if rel.Kind == kernel.RelSpouse {
						modern.SetRelationStage(rel, modern.StageSeparated, ws.Clock.Tick)
					} else {
						modern.SetRelationStage(rel, modern.StageBrokenUp, ws.Clock.Tick)
					}
					ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.affair_exposed_split", map[string]kernel.ParamValue{
						"Target":  kernel.EntityParam(affairTarget),
						"Primary": kernel.EntityParam(targetID),
					}), nil)
				}
			}
		case "negotiate_open_relationship":
			if rel != nil {
				var primOrient string
				if pEnt := ws.Entities.Get(targetID); pEnt != nil {
					if ppc, ok, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); ok {
						primOrient = ppc.RomanticOrientation
					}
				}
				yearsTogether := 1
				if rel.CreatedAt < ws.Clock.Tick {
					yearsTogether = max(1, int((ws.Clock.Tick-rel.CreatedAt)/12))
				}
				consent := modern.ComputeOpenPolyConsentOdds(
					modern.RelModeOpen,
					rel.Strength,
					rel.Meta[modern.MetaStrain],
					0,
					primTraits,
					primOrient,
					yearsTogether,
					rel.Kind == kernel.RelSpouse,
				)
				if kernel.SplitRNG(ws.Seed, "affair_open_negotiate", targetID, ws.Clock.Tick).Float64() < consent.FinalOdds {
					modern.SetRelationMode(rel, modern.RelModeOpen)
					rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+10, 0, 100)
					if affRel != nil {
						modern.RemoveRelationTag(affRel, "affair")
						modern.SetRelationMode(affRel, modern.RelModeOpen)
					}
					ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.affair_negotiated_open", map[string]kernel.ParamValue{
						"Primary": kernel.EntityParam(targetID),
					}), nil)
				} else {
					if rel.Kind == kernel.RelSpouse {
						modern.SetRelationStage(rel, modern.StageSeparated, ws.Clock.Tick)
					} else {
						modern.SetRelationStage(rel, modern.StageBrokenUp, ws.Clock.Tick)
					}
					rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+28, 0, 100)
					ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.affair_open_rejected", map[string]kernel.ParamValue{
						"Primary": kernel.EntityParam(targetID),
					}), nil)
				}
			}
		case "deny_cover_up":
			if sameWorkplace {
				actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-12, -100, 100)
			}
			denyRes := modern.ComputeAffairDenyOdds(
				pc.Innate.Charisma, pc.Traits,
				modern.NormalizeFinanceMode(soc.HouseholdFinanceMode) == modern.FinanceModeJointPool,
				actor.BaseStats["core:stat:reputation"],
			)
			if kernel.SplitRNG(ws.Seed, "affair_deny", targetID, ws.Clock.Tick).Float64() < denyRes.FinalOdds {
				if affRel != nil {
					if affRel.Meta == nil {
						affRel.Meta = make(map[string]float64)
					}
					affRel.Meta[modern.MetaSuspicionActive] = 1
				}
				actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+12, 0, 100)
			} else {
				if affRel != nil {
					ws.Graph.Remove(affRel.ID)
				}
				if rel != nil {
					rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+30, 0, 100)
					rel.Meta[modern.MetaTrustCap] = 75
					rel.Meta[modern.MetaBetrayalScarUntil] = float64(ws.Clock.Tick + 24)
					rel.Strength = math.Min(rel.Strength, 65)
				}
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.affair_exposed_split", map[string]kernel.ParamValue{
					"Target":  kernel.EntityParam(affairTarget),
					"Primary": kernel.EntityParam(targetID),
				}), nil)
			}
		default: // leave_for_lover
			if sameWorkplace {
				actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-12, -100, 100)
			}
			if rel != nil {
				if rel.Kind == kernel.RelSpouse {
					modern.SetRelationStage(rel, modern.StageSeparated, ws.Clock.Tick)
				} else {
					ws.Graph.Remove(rel.ID)
				}
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.affair_exposed_split", map[string]kernel.ParamValue{
					"Target":  kernel.EntityParam(affairTarget),
					"Primary": kernel.EntityParam(targetID),
				}), nil)
			}
			if affRel != nil {
				modern.SetRelationMode(affRel, modern.RelModeMonogamous)
				modern.SetRelationStage(affRel, modern.StageExclusive, ws.Clock.Tick)
			}
		}
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)
		return true

	case modern.StoryletCivicAffairScandal:
		switch choiceID {
		case "hold_press_apology":
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-8, -100, 100)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+8, 0, 100)
		case "step_down_publicly":
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-4, -100, 100)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
		default: // deny_media_claims
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-15, -100, 100)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+14, 0, 100)
		}
		// Public/civic scandal NEVER sets criminal LegalStatus.
		return true

	case modern.StoryletCasualPregnancyCrossroads:
		if rel == nil && targetID != 0 {
			rel = findAnySocialEdge(ws, actor.ID, targetID, []string{kernel.RelFling, kernel.RelPartner, kernel.RelSpouse})
		}
		pTraits := []string(nil)
		pMarried := false
		if targetID != 0 {
			if tEnt := ws.Entities.Get(targetID); tEnt != nil {
				if tpc, ok, _ := kernel.GetComponent[modern.PersonComponent](tEnt, ctx.Components, modern.CompPerson); ok {
					pTraits = tpc.Traits
				}
			}
			pMarried, _ = modern.HasActiveLegalMarriage(ws, targetID)
		}
		aMarried, _ := modern.HasActiveLegalMarriage(ws, actor.ID)
		switch choiceID {
		case "propose_family_marriage":
			accepted := false
			if !aMarried && !pMarried && targetID != 0 {
				compat, str := 60.0, 50.0
				if rel != nil {
					str = rel.Strength
					if rel.Meta[modern.MetaCompatibility] > 0 {
						compat = rel.Meta[modern.MetaCompatibility]
					}
				}
				band := 4
				if coEnt := ws.Entities.Get(pc.ResidenceCountryID); coEnt != nil {
					if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](coEnt, ctx.Components, modern.CompCountry); okC && cc.ISO3 != "" {
						band = modern.SocialAcceptanceBandForISO(cc.ISO3)
					}
				}
				res := modern.ComputePostPregnancyProposalOdds(compat, str, modern.CharismaOddsBias(pc.Innate, pc.CongenitalTraits), pTraits, band)
				accepted = kernel.SplitRNG(ws.Seed, "post_preg_proposal", targetID, ws.Clock.Tick).Float64() < res.FinalOdds
			}
			if accepted && targetID != 0 {
				var oldMeta map[string]float64
				var oldTags []string
				_, oldMeta, oldTags = v0122RemoveConflictingRomanticEdges(ws, actor.ID, targetID)
				oldMeta[modern.MetaStageSince] = float64(ws.Clock.Tick)
				oldMeta[modern.MetaStrain] = 18
				oldTags = appendUniqueTag(oldTags, modern.StageMarried)
				oldTags = appendUniqueTag(oldTags, "origin:mid_pregnancy")
				oldTags = appendUniqueTag(oldTags, "custody:joint")
				ws.Graph.Add(kernel.Relation{
					From: actor.ID, To: targetID, Kind: kernel.RelSpouse, Symmetric: true,
					Strength: 75, Tags: oldTags, Meta: oldMeta, CreatedAt: ws.Clock.Tick,
				})
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.married", map[string]kernel.ParamValue{"Target": kernel.EntityParam(targetID)}), nil)
				return true
			}
			// Enforce zero-bigamy / declined fallback into joint co-parenting cleanly.
			fallthrough
		case "committed_coparenting":
			if rel != nil {
				if rel.Kind == kernel.RelFling {
					rel = v0122PromoteOrAttachPartnerEdge(ws, actor.ID, targetID, modern.StageSteadyNonMarital, modern.RelModeMonogamous)
				}
				modern.SetRelationTag(rel, "custody:joint")
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
		default: // single_parent_support
			if rel != nil {
				modern.SetRelationTag(rel, "pending_child_support")
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		}
		return true

	case modern.StoryletPolyJealousyCheckin:
		switch choiceID {
		case "dedicated_quality_time":
			if rel != nil {
				rel.Meta[modern.MetaLastQualityTick] = float64(ws.Clock.Tick)
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-12, 0, 100)
				rel.Meta[modern.MetaPolyComfort] = clampFloat(math.Max(65, rel.Meta[modern.MetaPolyComfort]+12), 0, 100)
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
		case "joint_checkin_reassure":
			if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-8, 0, 100)
				rel.Meta[modern.MetaPolyComfort] = clampFloat(math.Max(60, rel.Meta[modern.MetaPolyComfort]+8), 0, 100)
			}
		default: // deescalate_exclusive
			if rel != nil && rel.Kind != kernel.RelSpouse {
				modern.SetRelationStage(rel, modern.StageBrokenUp, ws.Clock.Tick)
				ws.Graph.Remove(rel.ID)
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		}
		return true

	case modern.StoryletRomanceEarlyMarriageFriction:
		switch choiceID {
		case "embrace_counseling":
			if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-10, 0, 100)
				rel.Strength = clampFloat(rel.Strength+5, 0, 100)
			}
		case "set_patient_boundaries":
			if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]-5, 0, 100)
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2, 0, 100)
		default: // withdraw_emotionally
			if rel != nil {
				rel.Meta[modern.MetaStrain] = clampFloat(rel.Meta[modern.MetaStrain]+10, 0, 100)
			}
		}
		return true

	case modern.StoryletCommonLawRecognition:
		if rel != nil {
			if choiceID == "draft_cohab_agreement" {
				modern.SetRelationTag(rel, "prenup")
			}
			rel.Strength = clampFloat(rel.Strength+5, 0, 100)
		}
		return true
	}
	return false
}
