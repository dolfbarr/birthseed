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

// v0.21.1 command types (parent care, hobby club meetups, pet training/certification/shows).
const (
	CmdSetParentCare   = "set_parent_care"
	CmdAttendHobbyClub = "attend_hobby_club"
	CmdTrainPet        = "train_pet"
)

const (
	hobbyClubCooldownKey = "hobby:club"

	hobbyClubFeeUSD        kernel.Amount = 3_500   // $35 monthly club/meetup dues
	petObedienceFeeUSD     kernel.Amount = 8_000   // $80 obedience training session
	petTherapyCertFeeUSD   kernel.Amount = 25_000  // $250 therapy-animal evaluation
	petShowEntryFeeUSD     kernel.Amount = 12_000  // $120 show/competition entry fee
	petShowPrizeUSD        kernel.Amount = 35_000  // $350 regional pet show prize
	milestoneDinnerFeeUSD  kernel.Amount = 25_000  // $250 milestone family dinner
	milestonePartyFeeUSD   kernel.Amount = 120_000 // $1,200 milestone celebration
	estateBuyoutSettledUSD kernel.Amount = 60_000  // $600 sibling buyout settlement baseline
)

// SetParentCarePayload selects an aging-parent caregiving arrangement (per-parent when ParentID != 0).
type SetParentCarePayload struct {
	Mode     string          `json:"mode"` // none | family_hands_on | sibling_split | in_home_aide | assisted_facility
	ParentID kernel.EntityID `json:"parent_id,omitempty"`
}

// AttendHobbyClubPayload attends a local hobby club or volunteer meetup (3m cooldown).
type AttendHobbyClubPayload struct {
	Discipline string `json:"discipline,omitempty"`
}

// TrainPetPayload trains a companion animal (obedience | therapy_cert | enter_show).
type TrainPetPayload struct {
	PetID string `json:"pet_id,omitempty"`
	Mode  string `json:"mode,omitempty"` // obedience | therapy_cert | enter_show
}

type setParentCarePlan struct {
	ActorID      kernel.EntityID
	TargetParent kernel.EntityID
	HHPoolID     kernel.EntityID
	Currency     kernel.ResourceID
	PrevMode     string
	NextMode     string
	FirstCost    kernel.Amount
	DepthUSD     kernel.Amount
	BandwidthDel int
}

type setParentCareHandler struct{ eng *Engine }

func (h *setParentCareHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetParentCarePayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	rawMode := strings.ToLower(strings.TrimSpace(p.Mode))
	if rawMode == "" {
		rawMode = modern.ParentCareHandsOn
	}
	mode := modern.NormalizeParentCareMode(rawMode)
	if rawMode != mode {
		return ActionPlan{}, fmt.Errorf("%w: invalid parent care mode %q", ErrInvalidCommand, p.Mode)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "parent caregiving available from age 18"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	hasParent := false
	hasEligibleParent := false
	var targetParentEnt *kernel.Entity
	targetParentEligible := false
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelParent) {
		if modern.IsEstrangedEdge(edge) {
			continue
		}
		if pEnt := state.Entities.Get(edge.OtherEnd(actor.ID)); pEnt != nil && pEnt.Alive {
			hasParent = true
			ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, h.eng.Components, modern.CompPerson)
			phc, _, _ := kernel.GetComponent[modern.HealthComponent](pEnt, h.eng.Components, modern.CompHealth)
			curMode := modern.GetParentCareMode(pc, pEnt.ID)
			eligible := okP && modern.IsParentElderCareEligible(ppc, phc, curMode)
			if eligible {
				hasEligibleParent = true
			}
			if p.ParentID != 0 && pEnt.ID == p.ParentID {
				targetParentEnt = pEnt
				targetParentEligible = eligible
			}
		}
	}
	if !hasParent || (p.ParentID != 0 && targetParentEnt == nil) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Living parent",
			PrereqTextRU: "Живой родитель",
			Detail:       "parent_care_requires_living_parent",
		}
	}
	if mode != modern.ParentCareNone && ((!hasEligibleParent) || (p.ParentID != 0 && !targetParentEligible)) {
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusPrereq,
			Code:      "modern.err.parent_not_elder_eligible",
			PrereqKey: "modern.v2230.prereq.aging_parent",
			Detail:    "parent_not_elder_eligible",
		}
	}
	if mode == modern.ParentCareHandsOn && targetParentEnt != nil {
		if ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](targetParentEnt, h.eng.Components, modern.CompPerson); okP && ppc.ResidenceCityID != 0 && ppc.ResidenceCityID != pc.ResidenceCityID {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Same city as parent",
				PrereqTextRU: "Тот же город, что и родитель",
				Detail:       "hands_on_parent_care_requires_same_city",
			}
		}
	}
	if mode == modern.ParentCareSiblingSplit {
		hasLivingSibling := false
		for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelSibling) {
			if sEnt := state.Entities.Get(edge.OtherEnd(actor.ID)); sEnt != nil && sEnt.Alive {
				hasLivingSibling = true
				break
			}
		}
		if !hasLivingSibling {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Living sibling",
				PrereqTextRU: "Брат/сестра",
				Detail:       "no_living_sibling",
			}
		}
	}
	prevMode := modern.NormalizeParentCareMode(pc.ParentCareMode)
	if p.ParentID != 0 {
		prevMode = modern.GetParentCareMode(pc, p.ParentID)
	}
	if prevMode == mode {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "parent_care_already_set"}
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	firstCost := modern.ParentCareMonthlyCostLocal(mode, scaledWage)
	if firstCost > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, firstCost) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: firstCost, RequiredCcy: cc.Currency,
			Detail: "insufficient funds for parent care arrangement",
		}
	}
	bwDelta := modern.ParentCareBandwidth(mode) - modern.ParentCareBandwidth(prevMode)
	if modern.ExceedsPhysicalBWCeiling(pc.BandwidthUsed, pc.BandwidthCap, bwDelta) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Mental Bandwidth Ceiling", PrereqTextRU: "Предел ментального ресурса",
			Detail: fmt.Sprintf("exceeds physical mental bandwidth ceiling (cap + %d)", modern.MaxBandwidthOverloadCeiling),
		}
	}
	deltas := []PlanDelta{{
		Label:     kernel.NewTextRef("modern.delta.parent_care", nil),
		Before:    h.eng.RenderTextRef("en", kernel.NewTextRef("modern.parent_care."+prevMode, nil)),
		BeforeRef: textRefPtr("modern.parent_care."+prevMode, nil),
		After:     h.eng.RenderTextRef("en", kernel.NewTextRef("modern.parent_care."+mode, nil)),
		AfterRef:  textRefPtr("modern.parent_care."+mode, nil),
		Delta:     fmt.Sprintf("%+d Load", bwDelta),
		DeltaRef:  textRefPtr("modern.preview.bw_signed", map[string]kernel.ParamValue{"BW": kernel.StrParam(fmt.Sprintf("%+d", bwDelta))}),
	}}
	if firstCost > 0 {
		bal := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:    kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
			Before:   h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:    h.eng.FormatDisplayMoney(bal-firstCost, cc.Currency),
			Delta:    "-" + h.eng.FormatDisplayMoney(firstCost, cc.Currency),
			DeltaRef: signedMoneyBilingualRef(h.eng, -firstCost, cc.Currency),
		})
	}
	return ActionPlan{
		CommandType:      CmdSetParentCare,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setParentCarePlan{
			ActorID: actor.ID, TargetParent: p.ParentID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			PrevMode: prevMode, NextMode: mode, FirstCost: firstCost, DepthUSD: city.MonthlyDepthUSD, BandwidthDel: bwDelta,
		},
	}, nil
}

func (h *setParentCareHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setParentCarePlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_parent_care plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	if p.FirstCost > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.FirstCost, depth, "life:parent_care"); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if p.TargetParent != 0 {
		modern.SetParentCarePlan(&pc, modern.ParentCarePlan{
			ParentID:        p.TargetParent,
			Mode:            p.NextMode,
			SinceTick:       ws.Clock.Tick,
			MonthlyCostHint: p.FirstCost,
		})
	} else {
		updatedAny := false
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
			if pEnt := ws.Entities.Get(edge.OtherEnd(actor.ID)); pEnt != nil && pEnt.Alive {
				modern.SetParentCarePlan(&pc, modern.ParentCarePlan{
					ParentID:        pEnt.ID,
					Mode:            p.NextMode,
					SinceTick:       ws.Clock.Tick,
					MonthlyCostHint: p.FirstCost,
				})
				updatedAny = true
			}
		}
		if !updatedAny {
			pc.ParentCareMode = p.NextMode
		}
	}
	pc.ParentCarePrompted = true
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.parent_care_changed", map[string]kernel.ParamValue{
		"Mode": kernel.RefParam(kernel.NewTextRef("modern.parent_care."+p.NextMode, nil)),
	}), nil)
	return nil
}

type attendHobbyClubPlan struct {
	ActorID    kernel.EntityID
	HHPoolID   kernel.EntityID
	Currency   kernel.ResourceID
	Discipline string
	Domain     string
	FeeLocal   kernel.Amount
	DepthUSD   kernel.Amount
}

type attendHobbyClubHandler struct{ eng *Engine }

func (h *attendHobbyClubHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AttendHobbyClubPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 12 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 12, Detail: "hobby club meetups require age 12+"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	if rem := remainingCooldown(pc, hobbyClubCooldownKey, state.Clock.Tick); rem > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(rem), Detail: "hobby club cooldown active"}
	}
	hob := h.eng.actorHobbies(state, actor)
	var chosen modern.HobbyRecord
	found := false
	reqDisc := strings.ToLower(strings.TrimSpace(p.Discipline))
	if hob != nil {
		for _, r := range hob.Hobbies {
			if !r.Active {
				continue
			}
			if reqDisc != "" && r.Discipline != reqDisc {
				continue
			}
			chosen = r
			found = true
			break
		}
	}
	if !found {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "Active hobby", PrereqTextRU: "Активное хобби",
			Detail: "hobby_club_requires_active_hobby",
		}
	}
	feeLocal, _ := h.eng.actorHealthServiceCost(state, actor, &city, &cc, hobbyClubFeeUSD, false)
	if feeLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: feeLocal, RequiredCcy: cc.Currency,
			Detail: "insufficient cash for hobby club meetup",
		}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdAttendHobbyClub,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:    kernel.NewTextRef("modern.delta.hobby_skill", nil),
				Before:   fmt.Sprintf("%.0f", chosen.Skill),
				After:    fmt.Sprintf("%.0f+", math.Min(100, chosen.Skill+2.5)),
				Delta:    "+2.5",
				DeltaRef: textRefPtr("modern.preview.travel_mood_delta", nil),
			},
			{
				Label:    kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before:   h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:    h.eng.FormatDisplayMoney(bal-feeLocal, cc.Currency),
				Delta:    "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
				DeltaRef: signedMoneyBilingualRef(h.eng, -feeLocal, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: attendHobbyClubPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			Discipline: chosen.Discipline, Domain: chosen.Domain, FeeLocal: feeLocal, DepthUSD: city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *attendHobbyClubHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(attendHobbyClubPlan)
	if !ok {
		return fmt.Errorf("%w: invalid attend_hobby_club plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	if p.FeeLocal > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.FeeLocal, depth, "hobby:club"); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if hasPC {
		setPersonCooldown(&pc, hobbyClubCooldownKey, ws.Clock.Tick+3)
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
	}
	if hob := h.eng.actorHobbies(ws, actor); hob != nil {
		for i := range hob.Hobbies {
			if hob.Hobbies[i].Discipline == p.Discipline && hob.Hobbies[i].Active {
				softCap := modern.HobbyDisciplineSoftCap(p.Discipline, p.Domain, pc.Innate, pc.CongenitalTraits)
				gain := modern.ApplySoftCapGain(hob.Hobbies[i].Skill, 2.5, 1.0, softCap)
				hob.Hobbies[i].Skill = clampFloat(hob.Hobbies[i].Skill+math.Max(1.0, gain), 0, 100)
				break
			}
		}
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompHobbies, *hob)
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-5, 0, 100)
	if curRep, okR := actor.BaseStats["core:stat:reputation"]; okR && curRep < 65 {
		actor.BaseStats["core:stat:reputation"] = math.Min(65, curRep+1.5)
	}
	adjustRelKindStrength(ws, actor.ID, kernel.RelFriend, 1.5)
	ctx.RecordChronicle("hobby", kernel.NewTextRef("modern.chron.hobby_club_attended", map[string]kernel.ParamValue{
		"Discipline": kernel.RefParam(kernel.NewTextRef("modern.hobby.discipline."+p.Discipline, nil)),
	}), nil)
	return nil
}

type trainPetPlan struct {
	ActorID  kernel.EntityID
	HHPoolID kernel.EntityID
	Currency kernel.ResourceID
	PetID    string
	Species  string
	NameKey  string
	Mode     string
	CurSkill float64
	FeeLocal kernel.Amount
	DepthUSD kernel.Amount
	WinOdds  float64
}

type trainPetHandler struct{ eng *Engine }

func (h *trainPetHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p TrainPetPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	mode := strings.ToLower(strings.TrimSpace(p.Mode))
	if mode == "" {
		mode = "obedience"
	}
	switch mode {
	case "obedience", "therapy_cert", "enter_show":
	default:
		return ActionPlan{}, fmt.Errorf("%w: invalid train_pet mode %q", ErrInvalidCommand, p.Mode)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	if len(hc.Pets) == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "Owned pet", PrereqTextRU: "Питомец",
			Detail: "train_pet_requires_pet",
		}
	}
	var pet modern.PetRecord
	found := false
	reqID := strings.TrimSpace(p.PetID)
	for _, cand := range hc.Pets {
		if reqID == "" || cand.ID == reqID {
			pet = cand
			found = true
			break
		}
	}
	if !found {
		return ActionPlan{}, fmt.Errorf("%w: unknown pet id %q", ErrInvalidCommand, p.PetID)
	}
	if pet.LastTrainTick > 0 && state.Clock.Tick < pet.LastTrainTick+3 {
		rem := int(pet.LastTrainTick + 3 - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "pet training cooldown active"}
	}

	var baseUSD kernel.Amount
	winOdds := 1.0
	switch mode {
	case "obedience":
		baseUSD = petObedienceFeeUSD
	case "therapy_cert":
		if !modern.PetSpeciesSpec(pet.Species).TherapyEligible {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "pet_therapy_species_ineligible"}
		}
		if pet.TherapyCertified {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "pet_already_therapy_certified"}
		}
		if pet.TrainingSkill < 50 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Training >= 50", PrereqTextRU: "Дрессировка >= 50", Detail: "pet_therapy_requires_skill_50"}
		}
		baseUSD = petTherapyCertFeeUSD
	case "enter_show":
		if pet.TrainingSkill < 40 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Training >= 40", PrereqTextRU: "Дрессировка >= 40", Detail: "pet_show_requires_skill_40"}
		}
		baseUSD = petShowEntryFeeUSD
		winOdds = clampFloat(0.30+pet.TrainingSkill*0.004, 0.30, 0.75)
	}
	feeLocal, _ := h.eng.actorHealthServiceCost(state, actor, &city, &cc, baseUSD, false)
	if feeLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: feeLocal, RequiredCcy: cc.Currency,
			Detail: "insufficient cash for pet training",
		}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	afterSkill := clampFloat(pet.TrainingSkill+18, 0, 100)
	if mode != "obedience" {
		afterSkill = clampFloat(pet.TrainingSkill+6, 0, 100)
	}
	return ActionPlan{
		CommandType: CmdTrainPet,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:    kernel.NewTextRef("modern.delta.pet", nil),
				Before:   fmt.Sprintf("%.0f", pet.TrainingSkill),
				After:    fmt.Sprintf("%.0f", afterSkill),
				Delta:    fmt.Sprintf("+%.0f", afterSkill-pet.TrainingSkill),
				DeltaRef: textRefPtr("modern.preview.pet_training_delta", map[string]kernel.ParamValue{"Delta": kernel.StrParam(fmt.Sprintf("%.0f", afterSkill-pet.TrainingSkill))}),
			},
			{
				Label:    kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before:   h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:    h.eng.FormatDisplayMoney(bal-feeLocal, cc.Currency),
				Delta:    "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
				DeltaRef: signedMoneyBilingualRef(h.eng, -feeLocal, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: winOdds, FinalOdds: winOdds, Deterministic: mode != "enter_show"},
		InternalData: trainPetPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			PetID: pet.ID, Species: pet.Species, NameKey: pet.NameKey, Mode: mode,
			CurSkill: pet.TrainingSkill, FeeLocal: feeLocal, DepthUSD: city.MonthlyDepthUSD, WinOdds: winOdds,
		},
	}, nil
}

func (h *trainPetHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(trainPetPlan)
	if !ok {
		return fmt.Errorf("%w: invalid train_pet plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	if p.FeeLocal > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.FeeLocal, depth, "health:pet_train"); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	for i := range hc.Pets {
		if hc.Pets[i].ID != p.PetID {
			continue
		}
		hc.Pets[i].LastTrainTick = ws.Clock.Tick
		switch p.Mode {
		case "obedience":
			hc.Pets[i].TrainingSkill = clampFloat(hc.Pets[i].TrainingSkill+18, 0, 100)
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_trained", map[string]kernel.ParamValue{
				"Name": kernel.RefParam(kernel.NewTextRef(p.NameKey, nil)),
			}), nil)
		case "therapy_cert":
			hc.Pets[i].TherapyCertified = true
			hc.Pets[i].TrainingSkill = clampFloat(hc.Pets[i].TrainingSkill+6, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_therapy_certified", map[string]kernel.ParamValue{
				"Name": kernel.RefParam(kernel.NewTextRef(p.NameKey, nil)),
			}), nil)
		case "enter_show":
			hc.Pets[i].TrainingSkill = clampFloat(hc.Pets[i].TrainingSkill+6, 0, 100)
			if ws.RNG.Float64() < p.WinOdds {
				hc.Pets[i].ShowAwards++
				actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+3, -100, 100)
				fx := ws.Ledger.FXRates[p.Currency]
				if fx <= 0 {
					fx = 1.0
				}
				prizeLocal := modern.ScaleUSDReal2026ToLocal(petShowPrizeUSD, modern.USCPIIndex(ws, h.eng.Components), fx)
				if prizeLocal > 0 && p.HHPoolID != 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Currency, prizeLocal, "health:pet_show_prize", true)
				}
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_show_win", map[string]kernel.ParamValue{
					"Name": kernel.RefParam(kernel.NewTextRef(p.NameKey, nil)),
				}), nil)
			} else {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_trained", map[string]kernel.ParamValue{
					"Name": kernel.RefParam(kernel.NewTextRef(p.NameKey, nil)),
				}), nil)
			}
		}
		break
	}
	return kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc)
}

func (e *Engine) v0211InterruptCostLocal(ws *kernel.WorldState, storyletID, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if e == nil || ws == nil {
		return 0, "", 0
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return 0, "", 0
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return 0, "", 0
	}
	var city modern.CityComponent
	var cc modern.CountryComponent
	var cityPtr *modern.CityComponent
	var ccPtr *modern.CountryComponent
	if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
		if ci, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okC {
			city = ci
			cityPtr = &city
		}
	}
	if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
		if ctry, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okCC {
			cc = ctry
			ccPtr = &cc
		}
	}
	if ccPtr == nil || cc.Currency == "" {
		return 0, "", 0
	}

	var baseUSD kernel.Amount
	switch storyletID {
	case modern.StoryletMilestoneBirthday:
		switch choiceID {
		case "family_dinner":
			baseUSD = milestoneDinnerFeeUSD
		case "milestone_party":
			baseUSD = milestonePartyFeeUSD
		}
	case modern.StoryletSandwichCaregiving:
		var mode string
		switch choiceID {
		case "assisted_facility":
			mode = modern.ParentCareFacility
		case "sibling_split":
			mode = modern.ParentCareSiblingSplit
		}
		if mode != "" {
			scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
			careLocal := modern.ParentCareMonthlyCostLocal(mode, scaledWage)
			return careLocal, cc.Currency, cc.HouseholdPoolID
		}
		return 0, cc.Currency, cc.HouseholdPoolID
	case modern.StoryletFuneralRites:
		switch choiceID {
		case "religious_funeral":
			baseUSD = modern.FuneralReligiousBaseUSD
		case "celebration_of_life":
			baseUSD = modern.FuneralCelebrationBaseUSD
		}
	case modern.StoryletEstateSiblingDispute:
		switch choiceID {
		case "litigate_probate":
			baseUSD = modern.EstateLitigationFeeBaseUSD
		case "buy_out_sibling":
			baseUSD = estateBuyoutSettledUSD
		}
	case modern.StoryletGapYearCrossroads:
		switch choiceID {
		case "working_holiday_year":
			baseUSD = modern.GapYearWHVBaseUSD
		case "nomad_backpacking":
			baseUSD = modern.GapYearNomadBaseUSD
		}
	default:
		return 0, "", 0
	}
	if baseUSD <= 0 {
		return 0, cc.Currency, cc.HouseholdPoolID
	}
	costLocal, _ := e.actorHealthServiceCost(ws, actor, cityPtr, ccPtr, baseUSD, false)
	return costLocal, cc.Currency, cc.HouseholdPoolID
}

func (e *Engine) formatV0211InterruptEffects(lang, storyletID, choiceID string) string {
	ru := lang == "ru"
	costTxt := ""
	if cost, ccy, _ := e.v0211InterruptCostLocal(e.State, storyletID, choiceID); cost > 0 && ccy != "" {
		costTxt = e.FormatDisplayMoney(cost, ccy)
	}
	withCost := func(en, r string) string {
		txt := en
		if ru {
			txt = r
		}
		if costTxt != "" {
			if ru {
				return "Стоимость " + costTxt + " · " + txt
			}
			return "Cost " + costTxt + " · " + txt
		}
		if ru {
			return "Бесплатно · " + txt
		}
		return "Free · " + txt
	}
	switch storyletID {
	case modern.StoryletMilestoneBirthday:
		switch choiceID {
		case "quiet_reflection":
			return withCost("Stress -4", "Стресс -4")
		case "family_dinner":
			return withCost("Stress -8 · Family +4", "Стресс -8 · Семья +4")
		case "milestone_party":
			return withCost("Stress -12 · Reputation +3 · Friends +4", "Стресс -12 · Репутация +3 · Друзья +4")
		}
	case modern.StoryletSandwichCaregiving:
		switch choiceID {
		case "family_hands_on":
			return withCost("8 Load/mo · Stress +1.5/mo · Parent Care", "8 нагр./мес. · Стресс +1.5/мес. · Личный уход")
		case "assisted_facility":
			return withCost("2 Load/mo · Stress -1.5/mo · Assisted Care", "2 нагр./мес. · Стресс -1.5/мес. · Пансионат")
		case "sibling_split":
			return withCost("4 Load/mo · Stress -0.5/mo · Shared Care", "4 нагр./мес. · Стресс -0.5/мес. · Совместный уход")
		}
	case modern.StoryletFuneralRites:
		switch choiceID {
		case "simple_memorial":
			return withCost("Stress -4 · Family +2", "Стресс -4 · Семья +2")
		case "religious_funeral":
			return withCost("Stress -8 · Reputation +3 · Kin +5", "Стресс -8 · Репутация +3 · Семья +5")
		case "celebration_of_life":
			return withCost("Stress -9 · Friends +4 · Reputation +2", "Стресс -9 · Друзья +4 · Репутация +2")
		}
	case modern.StoryletEstateSiblingDispute:
		switch choiceID {
		case "split_amicably":
			return withCost("Sibling +6 · Stress -3", "Сиблинги +6 · Стресс -3")
		case "litigate_probate":
			return withCost("Contest Probate · Sibling -12", "Судебный спор · Сиблинги -12")
		case "buy_out_sibling":
			return withCost("Retain Claim · Sibling +2 · Reputation +1", "Выкуп доли · Сиблинги +2 · Репутация +1")
		}
	case modern.StoryletGapYearCrossroads:
		switch choiceID {
		case "stay_home_path":
			return withCost("Stay Local · Stress -2", "Остаться дома · Стресс -2")
		case "working_holiday_year":
			return withCost("12m Working Holiday Visa · Fluency +8", "Виза Work&Holiday 12м · Язык +8")
		case "nomad_backpacking":
			return withCost("3 Passport Stamps · Stress -8 · Rep +2", "3 визовые отметки · Стресс -8 · Репутация +2")
		}
	}
	return ""
}

func (e *Engine) resolveV0211StoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor, pc, _, cc, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	costLocal, ccy, poolID := e.v0211InterruptCostLocal(ws, intr.StoryletID, choiceID)
	if costLocal > 0 && poolID != 0 {
		_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, costLocal, 1_000_000_000, "storylet:"+intr.StoryletID)
	}

	switch intr.StoryletID {
	case modern.StoryletMilestoneBirthday:
		mAge := int(intr.Amount)
		if mAge <= 0 {
			mAge = pc.AgeYears
		}
		switch choiceID {
		case "family_dinner":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-8, 0, 100)
			for _, rk := range []string{kernel.RelParent, kernel.RelSpouse, kernel.RelChild, kernel.RelSibling} {
				adjustRelKindStrength(ws, actor.ID, rk, 4)
			}
		case "milestone_party":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-12, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+3, -100, 100)
			adjustRelKindStrength(ws, actor.ID, kernel.RelFriend, 4)
		default: // quiet_reflection
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4, 0, 100)
		}
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.milestone_birthday", map[string]kernel.ParamValue{
			"Age": kernel.IntParam(int64(mAge)),
		}), nil)

	case modern.StoryletSandwichCaregiving:
		mode := modern.ParentCareHandsOn
		switch choiceID {
		case "assisted_facility":
			mode = modern.ParentCareFacility
		case "sibling_split":
			mode = modern.ParentCareSiblingSplit
		}
		pc.ParentCareMode = mode
		pc.ParentCarePrompted = true
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.parent_care_changed", map[string]kernel.ParamValue{
			"Mode": kernel.RefParam(kernel.NewTextRef("modern.parent_care."+mode, nil)),
		}), nil)

	case modern.StoryletFuneralRites:
		switch choiceID {
		case "religious_funeral":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-8, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+3, -100, 100)
			for _, rk := range []string{kernel.RelParent, kernel.RelSpouse, kernel.RelChild, kernel.RelSibling} {
				adjustRelKindStrength(ws, actor.ID, rk, 5)
			}
		case "celebration_of_life":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-9, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
			adjustRelKindStrength(ws, actor.ID, kernel.RelFriend, 4)
		default: // simple_memorial
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4, 0, 100)
			for _, rk := range []string{kernel.RelParent, kernel.RelSpouse, kernel.RelChild, kernel.RelSibling} {
				adjustRelKindStrength(ws, actor.ID, rk, 2)
			}
		}
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.funeral_rites", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(intr.TargetID),
		}), nil)

	case modern.StoryletEstateSiblingDispute:
		sibID := intr.SecondaryTargetID
		switch choiceID {
		case "litigate_probate":
			hasFormalWill := false
			if socEstate, okSoc, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, e.Components, modern.CompSocial); okSoc {
				hasFormalWill = modern.NormalizeWillPreset(socEstate.Will.Preset) != modern.WillPresetIntestate
			}
			odds := modern.ComputeEstateLitigationWinOdds(hasFormalWill, pc.LegalDefenseTier)
			won := kernel.SplitRNG(ws.Seed, "estate_dispute_verdict", intr.TargetID, ws.Clock.Tick).Float64() < odds
			if sibID != 0 {
				for _, edge := range ws.Graph.FindBetween(actor.ID, sibID, kernel.RelSibling) {
					if r := ws.Graph.Get(edge); r != nil {
						r.Strength = clampFloat(r.Strength-12, 0, 100)
					}
				}
			}
			if won && cc.HouseholdPoolID != 0 {
				fx := ws.Ledger.FXRates[cc.Currency]
				if fx <= 0 {
					fx = 1.0
				}
				awardLocal := modern.ScaleUSDReal2026ToLocal(900_000, modern.USCPIIndex(ws, e.Components), fx)
				if awardLocal > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actor.ID, cc.Currency, awardLocal, "estate:dispute_win", true)
				}
				actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
			} else {
				actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
			}
		case "buy_out_sibling":
			if sibID != 0 {
				for _, edge := range ws.Graph.FindBetween(actor.ID, sibID, kernel.RelSibling) {
					if r := ws.Graph.Get(edge); r != nil {
						r.Strength = clampFloat(r.Strength+2, 0, 100)
					}
				}
			}
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+1, -100, 100)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2, 0, 100)
		default: // split_amicably
			if sibID != 0 {
				for _, edge := range ws.Graph.FindBetween(actor.ID, sibID, kernel.RelSibling) {
					if r := ws.Graph.Get(edge); r != nil {
						r.Strength = clampFloat(r.Strength+6, 0, 100)
					}
				}
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3, 0, 100)
		}
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.estate_dispute_resolved", nil), nil)

	case modern.StoryletGapYearCrossroads:
		switch choiceID {
		case "working_holiday_year":
			pc.GapYearActiveUntil = ws.Clock.Tick + modern.GapYearDurationTicks
			whvISO, whvCID := pickGapYearDestinationISO3(ws, e.Components, cc.ISO3, 0)
			if whvISO != "" {
				destCountryID, destCityID, okDest := e.resolveAndPromoteCountryCity(ws, whvISO)
				if okDest && destCountryID != 0 {
					whvCID = destCountryID
				}
				modern.UpsertVisaRecord(&pc, modern.VisaRecord{
					CountryISO3:   whvISO,
					CountryID:     whvCID,
					Kind:          modern.VisaWorkingHoliday,
					WorkRight:     modern.WorkRightSeasonal,
					GrantedAtTick: ws.Clock.Tick,
					ExpiresAtTick: ws.Clock.Tick + modern.GapYearDurationTicks,
				})
				if !slices.Contains(pc.VisitedISO3s, whvISO) {
					pc.VisitedISO3s = append(pc.VisitedISO3s, whvISO)
				}
				pc.TripsTaken++
				if okDest && destCountryID != 0 && destCityID != 0 &&
					(destCountryID != pc.ResidenceCountryID || destCityID != pc.ResidenceCityID) {
					var oldLeaseID kernel.ContractID
					var leaseCloseNet kernel.Amount
					if pc.PrimaryLeaseContractID != 0 {
						if lc := ws.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
							oldLeaseID = lc.ID
							var breakFee kernel.Amount
							if ws.Clock.Tick < pc.LeaseLockUntilTick {
								breakFee = lc.Amount * 2
							}
							leaseCloseNet = breakFee + lc.ArrearsAmount - pc.LeaseDepositHeld
						}
					}
					pc.ResidenceCountryID = destCountryID
					pc.ResidenceCityID = destCityID
					pc.ResidencyMonths = 0
					pc.SettledMonthsInCity = 0
					modern.RecordRecentMove(&pc, ws.Clock.Tick)
					cleanupActorCityRelocationHousingAndJob(
						ws, e.Components, e, actor, &pc,
						destCityID, destCountryID,
						oldLeaseID, leaseCloseNet,
						cc.HouseholdPoolID, cc.Currency, 1_000_000_000,
					)
				}
				hostLangID, _ := modern.HostLanguageFluency(pc.LanguageFluencies, whvISO)
				if hostLangID != "" {
					if pc.LanguageFluencies == nil {
						pc.LanguageFluencies = make(map[string]float64, 4)
					}
					nextScore := clampFloat(pc.LanguageFluencies[hostLangID]+8, 0, 100)
					pc.LanguageFluencies[hostLangID] = nextScore
					modern.RecordB2Achieved(&pc, hostLangID, nextScore)
				}
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-6, 0, 100)
		case "nomad_backpacking":
			pc.GapYearActiveUntil = ws.Clock.Tick + modern.GapYearDurationTicks
			for slot := 0; slot < 3; slot++ {
				iso, _ := pickGapYearDestinationISO3(ws, e.Components, cc.ISO3, slot)
				if iso != "" && !slices.Contains(pc.VisitedISO3s, iso) {
					pc.VisitedISO3s = append(pc.VisitedISO3s, iso)
				}
			}
			pc.TripsTaken += 3
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-8, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
		default: // stay_home_path
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2, 0, 100)
		}
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("study", kernel.NewTextRef("modern.chron.gap_year_started", nil), nil)
	}
}

func pickGapYearDestinationISO3(ws *kernel.WorldState, comps *kernel.ComponentRegistry, homeISO string, offset int) (string, kernel.EntityID) {
	if ws == nil || comps == nil {
		return "", 0
	}
	type cPair struct {
		iso string
		id  kernel.EntityID
	}
	var pairs []cPair
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, comps, modern.CompCountry); ok && cc.ISO3 != "" && !strings.EqualFold(cc.ISO3, homeISO) {
			pairs = append(pairs, cPair{iso: strings.ToUpper(cc.ISO3), id: cid})
		}
	}
	if len(pairs) == 0 {
		return homeISO, 0
	}
	slices.SortFunc(pairs, func(a, b cPair) int { return strings.Compare(a.iso, b.iso) })
	n := uint64(len(pairs))
	idx := ws.Seed % n
	if offset > 0 {
		idx = (idx + uint64(offset)) % n
	}
	chosen := pairs[idx]
	return chosen.iso, chosen.id
}

func hasPendingStoryletSim(ws *kernel.WorldState, storyletID string) bool {
	if ws == nil || storyletID == "" {
		return false
	}
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == storyletID {
			return true
		}
	}
	return false
}

func lowestLivingRelID(ws *kernel.WorldState, actorID kernel.EntityID, relKind string) kernel.EntityID {
	if ws == nil {
		return 0
	}
	var best kernel.EntityID
	for _, edge := range ws.Graph.Outgoing(actorID, relKind) {
		if ent := ws.Entities.Get(edge.OtherEnd(actorID)); ent != nil && ent.Alive {
			if best == 0 || ent.ID < best {
				best = ent.ID
			}
		}
	}
	return best
}
