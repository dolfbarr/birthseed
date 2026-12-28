package sim

import (
	"encoding/json"
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
)

// Canonical v0.11.2 Hobbies, Youth Teams & Pro Pathways command types.
const (
	CmdStartHobby       = "start_hobby"
	CmdUpgradeHobbyTier = "upgrade_hobby_tier"
	CmdDropHobby        = "drop_hobby"
	CmdPublishWork      = "publish_work"
	CmdEnterCompetition = "enter_competition"
)

// StartHobbyPayload starts or resumes one of the 10 canonical hobbies at casual tier (6 BW).
type StartHobbyPayload struct {
	Discipline string `json:"discipline"`
}

// UpgradeHobbyTierPayload advances an active hobby from casual -> competitive -> elite.
type UpgradeHobbyTierPayload struct {
	Discipline string `json:"discipline,omitempty"`
}

// DropHobbyPayload pauses/archives an active hobby (0m cooldown, preserves earned skill and awards).
type DropHobbyPayload struct {
	Discipline string `json:"discipline,omitempty"`
}

// PublishWorkPayload publishes a creative work from an arts hobby (Skill >= 35, 6m cooldown).
type PublishWorkPayload struct {
	Discipline string `json:"discipline,omitempty"`
}

// EnterCompetitionPayload enters a regional, national, or international competition/olympiad (Skill >= 30, 6m cooldown).
type EnterCompetitionPayload struct {
	Discipline string `json:"discipline,omitempty"`
}

func (e *Engine) registerHobbyCommands() {
	e.RegisterCommand(CmdStartHobby, &startHobbyHandler{eng: e})
	e.RegisterCommand(CmdUpgradeHobbyTier, &upgradeHobbyTierHandler{eng: e})
	e.RegisterCommand(CmdDropHobby, &dropHobbyHandler{eng: e})
	e.RegisterCommand(CmdPublishWork, &publishWorkHandler{eng: e})
	e.RegisterCommand(CmdEnterCompetition, &enterCompetitionHandler{eng: e})
	e.RegisterCommand(CmdAttendHobbyClub, &attendHobbyClubHandler{eng: e})
}

func (e *Engine) actorHobbies(state *kernel.WorldState, actor *kernel.Entity) *modern.HobbiesComponent {
	if e == nil || state == nil || actor == nil {
		return nil
	}
	hob, ok, _ := kernel.GetComponent[modern.HobbiesComponent](actor, e.Components, modern.CompHobbies)
	if !ok {
		return nil
	}
	return &hob
}

func countActiveHobbies(hc *modern.HobbiesComponent) int {
	if hc == nil {
		return 0
	}
	n := 0
	for _, r := range hc.Hobbies {
		if r.Active {
			n++
		}
	}
	return n
}

func findHobbyRecord(hc *modern.HobbiesComponent, discipline string) (modern.HobbyRecord, bool) {
	if hc == nil {
		return modern.HobbyRecord{}, false
	}
	for _, r := range hc.Hobbies {
		if r.Discipline == discipline {
			return r, true
		}
	}
	return modern.HobbyRecord{}, false
}

// --- 1. StartHobby ---

type startHobbyPlan struct {
	ActorID    kernel.EntityID
	Discipline string
	Domain     string
}

type startHobbyHandler struct{ eng *Engine }

func (h *startHobbyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var p StartHobbyPayload
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &p)
	}
	spec, ok := modern.HobbySpecFor(p.Discipline)
	if !ok {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "unknown hobby discipline"}
	}
	if pc.AgeYears < 6 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 6, Detail: "hobbies available from age 6"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	hob := h.eng.actorHobbies(state, actor)
	if until := pc.CommandCooldowns["hobby:cmd"]; until > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(until - state.Clock.Tick), Detail: "hobby cooldown active"}
	}
	if hob != nil && hob.LastHobbyCmdTick > 0 && state.Clock.Tick < hob.LastHobbyCmdTick+modern.HobbyCmdCooldownMonths {
		rem := int(hob.LastHobbyCmdTick + modern.HobbyCmdCooldownMonths - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "hobby cooldown active"}
	}
	if existing, exists := findHobbyRecord(hob, spec.Discipline); exists && existing.Active {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Active", PrereqTextRU: "Активно", Detail: "hobby already active"}
	}
	activeCnt := countActiveHobbies(hob)
	if activeCnt >= modern.MaxActiveHobbies {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: fmt.Sprintf("Max %d Active", modern.MaxActiveHobbies),
			PrereqTextRU: fmt.Sprintf("Макс. %d хобби", modern.MaxActiveHobbies),
			Detail:       fmt.Sprintf("maximum %d active hobbies reached", modern.MaxActiveHobbies),
		}
	}
	if (spec.Discipline == modern.HobbyCoding || spec.Discipline == modern.HobbyEsports) && pc.AgeYears >= 18 {
		agg := h.eng.itemAggregateEffects(state, actor.ID)
		if !agg.HasRemoteReady {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Need Computer", PrereqTextRU: "Нужен компьютер", Detail: "adult coding or esports requires a remote-ready computer"}
		}
	}
	baseBW := modern.HobbyBaseBandwidth(spec.Discipline, modern.HobbyTierCasual)
	margBW := baseBW
	if !spec.Restorative {
		seriousCnt := 0
		if hob != nil {
			for _, r := range hob.Hobbies {
				if r.Active && !r.InjuryPaused {
					if spR, okR := modern.HobbySpecFor(r.Discipline); !okR || !spR.Restorative || r.Tier != modern.HobbyTierCasual {
						seriousCnt++
					}
				}
			}
		}
		margBW = modern.HobbyRankBandwidth(baseBW, seriousCnt+1)
	}
	if modern.ExceedsPhysicalBWCeiling(pc.BandwidthUsed, pc.BandwidthCap, margBW) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqKey:    "modern.prereq.bw_ceiling",
			PrereqTextEN: "Mental Bandwidth Ceiling",
			Detail:       "exceeds physical bandwidth ceiling (cap + 75)",
		}
	}

	return ActionPlan{
		CommandType: CmdStartHobby,
		GuaranteedDeltas: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.hobby", nil),
			Before:   fmt.Sprintf("%d/%d", activeCnt, modern.MaxActiveHobbies),
			After:    h.eng.RenderTextRef("en", kernel.NewTextRef("modern.hobby.discipline."+spec.Discipline, nil)),
			Delta:    fmt.Sprintf("+%d Load/mo", margBW),
			DeltaRef: textRefPtr("modern.preview.bw_mo", map[string]kernel.ParamValue{"BW": kernel.IntParam(int64(margBW))}),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: startHobbyPlan{ActorID: actor.ID, Discipline: spec.Discipline, Domain: spec.Domain},
	}, nil
}

func (h *startHobbyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(startHobbyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid start_hobby plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, h.eng.Components, modern.CompHobbies)
	rec, exists := findHobbyRecord(&hob, p.Discipline)
	if !exists {
		rec = modern.HobbyRecord{
			Discipline:  p.Discipline,
			Domain:      p.Domain,
			Tier:        modern.HobbyTierCasual,
			StartedTick: ws.Clock.Tick,
			PeakTier:    modern.HobbyTierCasual,
		}
	}
	rec.Active = true
	rec.Tier = modern.HobbyTierCasual
	if rec.PeakTier == "" {
		rec.PeakTier = rec.Tier
	}
	rec.BandwidthCost = modern.HobbyBaseBandwidth(p.Discipline, modern.HobbyTierCasual)
	hob.Hobbies = modern.UpsertHobby(hob.Hobbies, rec)
	hob.LastHobbyCmdTick = ws.Clock.Tick
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHobbies, hob); err != nil {
		return err
	}
	if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson); okPC {
		setPersonCooldown(&pc, "hobby:cmd", ws.Clock.Tick+modern.HobbyCmdCooldownMonths)
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
	}
	ctx.RecordChronicle("hobby", kernel.NewTextRef("modern.chron.hobby_started", map[string]kernel.ParamValue{
		"Discipline": kernel.RefParam(kernel.NewTextRef("modern.hobby.discipline."+p.Discipline, nil)),
		"Tier":       kernel.RefParam(kernel.NewTextRef("modern.hobby.tier."+rec.Tier, nil)),
	}), nil)
	return nil
}

// --- 2. UpgradeHobbyTier ---

type upgradeHobbyPlan struct {
	ActorID    kernel.EntityID
	Discipline string
	NextTier   string
	NextBW     int
}

type upgradeHobbyTierHandler struct{ eng *Engine }

func (h *upgradeHobbyTierHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	actor, pc, _, _, err := h.eng.activeActorContext(state)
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
	var p UpgradeHobbyTierPayload
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &p)
	}
	hob := h.eng.actorHobbies(state, actor)
	if until := pc.CommandCooldowns["hobby:cmd"]; until > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(until - state.Clock.Tick), Detail: "hobby cooldown active"}
	}
	if hob != nil && hob.LastHobbyCmdTick > 0 && state.Clock.Tick < hob.LastHobbyCmdTick+modern.HobbyCmdCooldownMonths {
		rem := int(hob.LastHobbyCmdTick + modern.HobbyCmdCooldownMonths - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "hobby cooldown active"}
	}
	var cur modern.HobbyRecord
	found := false
	if p.Discipline != "" {
		cur, found = findHobbyRecord(hob, p.Discipline)
	} else if hob != nil {
		bestSk := -1.0
		for _, r := range hob.Hobbies {
			if r.Active && r.Tier != modern.HobbyTierElite && r.Skill > bestSk {
				bestSk = r.Skill
				cur = r
				found = true
			}
		}
	}
	if !found || !cur.Active {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Need Active Hobby", PrereqTextRU: "Нужно активное хобби", Detail: "no upgradeable active hobby"}
	}
	var nextTier string
	switch cur.Tier {
	case modern.HobbyTierCasual:
		if pc.AgeYears < 10 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 10, Detail: "competitive tier requires age 10+"}
		}
		if cur.Skill < 35 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Skill 35+", PrereqTextRU: "Навык 35+", Detail: "requires skill >= 35"}
		}
		nextTier = modern.HobbyTierCompetitive
	case modern.HobbyTierCompetitive:
		if pc.AgeYears < 14 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 14, Detail: "elite squad requires age 14+"}
		}
		// SA-56: Prevent instant click-to-national-team without high mastery + tournament award (or elite mastery >= 80).
		if cur.Skill < 70 || (cur.AwardsCount < 1 && cur.Skill < 80) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Skill 70+ & Medal", PrereqTextRU: "Навык 70+ и медаль", Detail: "requires skill >= 70 and competition medal"}
		}
		nextTier = modern.HobbyTierElite
	default:
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Max Tier", PrereqTextRU: "Макс. уровень", Detail: "already at elite hobby tier"}
	}
	nextBW := modern.HobbyBaseBandwidth(cur.Discipline, nextTier)

	return ActionPlan{
		CommandType: CmdUpgradeHobbyTier,
		GuaranteedDeltas: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.hobby", nil),
			Before:   h.eng.RenderTextRef("en", kernel.NewTextRef("modern.hobby.tier."+cur.Tier, nil)),
			After:    h.eng.RenderTextRef("en", kernel.NewTextRef("modern.hobby.tier."+nextTier, nil)),
			Delta:    fmt.Sprintf("%d Load/mo", nextBW),
			DeltaRef: textRefPtr("modern.preview.bw_mo", map[string]kernel.ParamValue{"BW": kernel.IntParam(int64(nextBW))}),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: upgradeHobbyPlan{ActorID: actor.ID, Discipline: cur.Discipline, NextTier: nextTier, NextBW: nextBW},
	}, nil
}

func (h *upgradeHobbyTierHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(upgradeHobbyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid upgrade_hobby_tier plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, h.eng.Components, modern.CompHobbies)
	cur, ok := findHobbyRecord(&hob, p.Discipline)
	if !ok {
		return fmt.Errorf("%w: hobby missing", ErrInvalidCommand)
	}
	cur.Tier = p.NextTier
	cur.BandwidthCost = p.NextBW
	if modern.HobbyTierRank(p.NextTier) > modern.HobbyTierRank(cur.PeakTier) {
		cur.PeakTier = p.NextTier
	}
	hob.Hobbies = modern.UpsertHobby(hob.Hobbies, cur)
	hob.LastHobbyCmdTick = ws.Clock.Tick
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHobbies, hob); err != nil {
		return err
	}
	if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson); okPC {
		setPersonCooldown(&pc, "hobby:cmd", ws.Clock.Tick+modern.HobbyCmdCooldownMonths)
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
	}
	ctx.RecordChronicle("hobby", kernel.NewTextRef("modern.chron.hobby_upgraded", map[string]kernel.ParamValue{
		"Discipline": kernel.RefParam(kernel.NewTextRef("modern.hobby.discipline."+p.Discipline, nil)),
		"Tier":       kernel.RefParam(kernel.NewTextRef("modern.hobby.tier."+p.NextTier, nil)),
	}), nil)
	return nil
}

// --- 3. DropHobby (0m instant pause, preserves skill & trophies) ---

type dropHobbyPlan struct {
	ActorID    kernel.EntityID
	Discipline string
}

type dropHobbyHandler struct{ eng *Engine }

func (h *dropHobbyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var p DropHobbyPayload
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &p)
	}
	hob := h.eng.actorHobbies(state, actor)
	var cur modern.HobbyRecord
	found := false
	if p.Discipline != "" {
		cur, found = findHobbyRecord(hob, p.Discipline)
	} else if hob != nil {
		for _, r := range hob.Hobbies {
			if r.Active {
				cur = r
				found = true
				break
			}
		}
	}
	if !found || !cur.Active {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "No Active Hobby", PrereqTextRU: "Нет активного хобби", Detail: "no active hobby to pause"}
	}
	return ActionPlan{
		CommandType: CmdDropHobby,
		GuaranteedDeltas: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.hobby", nil),
			Before:   h.eng.RenderTextRef("en", kernel.NewTextRef("modern.hobby.discipline."+cur.Discipline, nil)),
			After:    h.eng.RenderTextRef("en", kernel.NewTextRef("ui.hobbies.archived", nil)),
			Delta:    fmt.Sprintf("-%d Load/mo", cur.BandwidthCost),
			DeltaRef: textRefPtr("modern.preview.minus_bw_mo", map[string]kernel.ParamValue{"BW": kernel.IntParam(int64(cur.BandwidthCost))}),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: dropHobbyPlan{ActorID: actor.ID, Discipline: cur.Discipline},
	}, nil
}

func (h *dropHobbyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(dropHobbyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid drop_hobby plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, h.eng.Components, modern.CompHobbies)
	cur, ok := findHobbyRecord(&hob, p.Discipline)
	if !ok {
		return fmt.Errorf("%w: hobby missing", ErrInvalidCommand)
	}
	cur.Active = false
	cur.InjuryPaused = false
	hob.Hobbies = modern.UpsertHobby(hob.Hobbies, cur)
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHobbies, hob); err != nil {
		return err
	}
	ctx.RecordChronicle("hobby", kernel.NewTextRef("modern.chron.hobby_dropped", map[string]kernel.ParamValue{
		"Discipline": kernel.RefParam(kernel.NewTextRef("modern.hobby.discipline."+p.Discipline, nil)),
	}), nil)
	return nil
}

// --- 4. PublishWork (Arts -> SFC 24-36m Royalty Contract) ---

type publishWorkPlan struct {
	ActorID       kernel.EntityID
	HHPoolID      kernel.EntityID
	Currency      kernel.ResourceID
	Discipline    string
	FinalOdds     float64
	Skill         float64
	HitRoyalty    kernel.Amount
	BestsellerRoy kernel.Amount
}

type publishWorkHandler struct{ eng *Engine }

func (h *publishWorkHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 16 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 16, Detail: "publishing requires age 16+"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	var p PublishWorkPayload
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &p)
	}
	hob := h.eng.actorHobbies(state, actor)
	if until := pc.CommandCooldowns["hobby:publish"]; until > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(until - state.Clock.Tick), Detail: "publish cooldown active"}
	}
	if hob != nil && hob.LastPublishTick > 0 && state.Clock.Tick < hob.LastPublishTick+modern.PublishWorkCooldownMonths {
		rem := int(hob.LastPublishTick + modern.PublishWorkCooldownMonths - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "publish cooldown active"}
	}
	var chosen modern.HobbyRecord
	found := false
	if p.Discipline != "" {
		chosen, found = findHobbyRecord(hob, p.Discipline)
	} else if hob != nil {
		bestSk := -1.0
		for _, r := range hob.Hobbies {
			if r.Domain == modern.HobbyDomainArts && r.Skill > bestSk {
				bestSk = r.Skill
				chosen = r
				found = true
			}
		}
	}
	if !found || chosen.Domain != modern.HobbyDomainArts || chosen.Skill < 35 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Arts Skill 35+", PrereqTextRU: "Искусство 35+", Detail: "requires an arts hobby with skill >= 35"}
	}

	rep := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	inn := pc.Innate.Normalized()
	baseRate := 0.36
	factors := []statsdb.OddsFactor{
		{LabelKey: "modern.odds.hobby_skill", Delta: clampFloat((chosen.Skill-35)*0.008, 0, 0.36)},
		{LabelKey: "modern.odds.charisma", Delta: clampFloat(float64(inn.Charisma-10)*0.015, -0.10, 0.12)},
		{LabelKey: "modern.odds.reputation", Delta: clampFloat(rep*0.0025, -0.05, 0.14)},
	}
	if luckBias := modern.LuckOddsBias(pc.Innate, pc.CongenitalTraits); luckBias != 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.luck", Delta: luckBias})
	}
	agg := h.eng.itemAggregateEffects(state, actor.ID)
	if agg.HasProGear {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.pro_gear", Delta: 0.08})
	}
	if agg.HasArtsGear {
		delta := 0.06
		if agg.HasProGear {
			delta = 0.04
		}
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.pro_gear", Delta: delta})
	}
	odds := computeLogOddsAdapter(baseRate, factors, 0.15, 0.92)
	dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
	for _, f := range odds.Factors {
		dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
			Delta:  f.Delta,
		})
	}

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	hitRoy, _ := kernel.MulDiv(scaledWage, 3_500, 10_000)
	if hitRoy < 200 {
		hitRoy = 200
	}
	bestRoy, _ := kernel.MulDiv(scaledWage, 8_500, 10_000)
	if bestRoy < 500 {
		bestRoy = 500
	}
	if agg.HasProGear {
		if boosted, bErr := kernel.MulDiv(hitRoy, 115, 100); bErr == nil && boosted > hitRoy {
			hitRoy = boosted
		}
		if boosted, bErr := kernel.MulDiv(bestRoy, 115, 100); bErr == nil && boosted > bestRoy {
			bestRoy = boosted
		}
	}

	pubWorks := 0
	if hob != nil {
		pubWorks = hob.PublishedWorks
	}
	return ActionPlan{
		CommandType: CmdPublishWork,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.royalty", nil),
			Before: fmt.Sprintf("%d", pubWorks),
			After:  fmt.Sprintf("%d", pubWorks+1),
			Delta:  "+1 work",
		}},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      odds.BaseRate,
			Factors:       dtoFactors,
			FinalOdds:     odds.FinalOdds,
			Deterministic: false,
		},
		OnSuccess: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.royalty", nil),
			Before: "-",
			After:  h.eng.FormatDisplayMoney(hitRoy, cc.Currency) + "/mo",
			Delta:  "24-36m SFC",
		}},
		InternalData: publishWorkPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			Discipline: chosen.Discipline, FinalOdds: odds.FinalOdds, Skill: chosen.Skill,
			HitRoyalty: hitRoy, BestsellerRoy: bestRoy,
		},
	}, nil
}

func (h *publishWorkHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(publishWorkPlan)
	if !ok {
		return fmt.Errorf("%w: invalid publish_work plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, h.eng.Components, modern.CompHobbies)
	hob.PublishedWorks++
	hob.LastPublishTick = ws.Clock.Tick
	_ = kernel.SetComponent(actor, h.eng.Components, modern.CompHobbies, hob)
	if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson); okPC {
		setPersonCooldown(&pc, "hobby:publish", ws.Clock.Tick+modern.PublishWorkCooldownMonths)
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
	}

	roll := ws.RNG.Float64()
	if roll >= p.FinalOdds {
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+1, -100, 100)
		ctx.RecordChronicle("hobby", kernel.NewTextRef("modern.chron.hobby_publish_niche", map[string]kernel.ParamValue{
			"Discipline": kernel.RefParam(kernel.NewTextRef("modern.hobby.discipline."+p.Discipline, nil)),
		}), nil)
		return nil
	}

	bestsellerCut := 0.25 * p.FinalOdds
	if p.Skill < 70 {
		bestsellerCut = 0.08 * p.FinalOdds
	}
	hitCut := 0.65 * p.FinalOdds
	var chronKey string
	var royAmt kernel.Amount
	var term kernel.Tick
	var repAdd float64
	switch {
	case roll < bestsellerCut:
		chronKey = "modern.chron.hobby_publish_bestseller"
		royAmt = p.BestsellerRoy
		term = 36
		repAdd = 12
	case roll < hitCut:
		chronKey = "modern.chron.hobby_publish_hit"
		royAmt = p.HitRoyalty
		term = 24
		repAdd = 6
	default:
		chronKey = "modern.chron.hobby_publish_acclaimed"
		repAdd = 3
	}
	actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+repAdd, -100, 100)
	if royAmt > 0 && p.HHPoolID != 0 && ws.Contracts != nil {
		ws.Contracts.Add(kernel.Contract{
			Kind:      "creative_royalty",
			Direction: kernel.DirectionInflow,
			Priority:  kernel.PriorityEssential,
			Payer:     p.HHPoolID,
			Payee:     p.ActorID,
			Resource:  p.Currency,
			Amount:    royAmt,
			OnDefault: kernel.DefaultCancel,
			Source:    kernel.NewTextRef("modern.delta.royalty", nil),
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: ws.Clock.Tick + term,
			Active:    true,
		})
	}
	ctx.RecordChronicle("hobby", kernel.NewTextRef(chronKey, map[string]kernel.ParamValue{
		"Discipline": kernel.RefParam(kernel.NewTextRef("modern.hobby.discipline."+p.Discipline, nil)),
	}), nil)
	return nil
}

// --- 5. EnterCompetition (Regional / National / International Olympiad & Open) ---

type enterCompPlan struct {
	ActorID     kernel.EntityID
	HHPoolID    kernel.EntityID
	Currency    kernel.ResourceID
	Discipline  string
	Domain      string
	CompTierKey string
	TierRank    int
	PrizeLocal  kernel.Amount
	EduGain     float64
	RepGain     float64
	STEMFrac    float64
	FinalOdds   float64
}

type enterCompetitionHandler struct{ eng *Engine }

func (h *enterCompetitionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 10 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 10, Detail: "competitions require age 10+"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	var p EnterCompetitionPayload
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &p)
	}
	if p.Discipline != "" && !modern.IsCompetitiveHobby(p.Discipline) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Competitive hobby",
			PrereqTextRU: "Соревновательное хобби",
			Detail:       "hobby_not_competitive",
		}
	}
	hob := h.eng.actorHobbies(state, actor)
	if until := pc.CommandCooldowns["hobby:comp"]; until > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(until - state.Clock.Tick), Detail: "competition cooldown active"}
	}
	if hob != nil && hob.LastCompetitionTick > 0 && state.Clock.Tick < hob.LastCompetitionTick+modern.CompetitionCooldownMonths {
		rem := int(hob.LastCompetitionTick + modern.CompetitionCooldownMonths - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "competition cooldown active"}
	}
	var chosen modern.HobbyRecord
	found := false
	if p.Discipline != "" {
		chosen, found = findHobbyRecord(hob, p.Discipline)
	} else if hob != nil {
		bestSk := -1.0
		sawNonCompQualified := false
		for _, r := range hob.Hobbies {
			if !modern.IsCompetitiveHobby(r.Discipline) {
				if r.Skill >= 30 {
					sawNonCompQualified = true
				}
				continue
			}
			if r.Skill > bestSk {
				bestSk = r.Skill
				chosen = r
				found = true
			}
		}
		if !found && sawNonCompQualified {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "Competitive hobby",
				PrereqTextRU: "Соревновательное хобби",
				Detail:       "hobby_not_competitive",
			}
		}
	}
	if !found || chosen.Skill < 30 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Skill 30+", PrereqTextRU: "Навык 30+", Detail: "requires any hobby with skill >= 30"}
	}
	if !modern.IsCompetitiveHobby(chosen.Discipline) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Competitive hobby",
			PrereqTextRU: "Соревновательное хобби",
			Detail:       "hobby_not_competitive",
		}
	}

	compTierKey := modern.HobbyTierCasual
	tierRank := 1
	prizeBps := int64(2_000) // 0.2x median wage
	eduGain := 2.0
	repGain := 3.0
	stemFrac := 0.0
	switch {
	case chosen.Skill >= 78:
		compTierKey = modern.HobbyTierElite
		tierRank = 3
		prizeBps = 35_000 // 3.5x median wage
		eduGain = 5.0
		repGain = 10.0
		if chosen.Domain == modern.HobbyDomainTech {
			stemFrac = 1.00
		}
	case chosen.Skill >= 55:
		compTierKey = modern.HobbyTierCompetitive
		tierRank = 2
		prizeBps = 10_000 // 1.0x median wage
		eduGain = 3.0
		repGain = 6.0
		if chosen.Domain == modern.HobbyDomainTech {
			stemFrac = 0.50
		}
	}

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	prizeLocal, _ := kernel.MulDiv(scaledWage, prizeBps, 10_000)
	if prizeLocal < 100 {
		prizeLocal = 100
	}

	baseRate := 0.42
	rateMult := modern.HobbyDisciplineRateMult(chosen.Discipline, chosen.Domain, pc.Innate, pc.CongenitalTraits)
	factors := []statsdb.OddsFactor{
		{LabelKey: "modern.odds.hobby_skill", Delta: clampFloat((chosen.Skill-30)*0.006, 0, 0.30)},
		{LabelKey: "modern.odds.charisma", Delta: clampFloat((rateMult-1.0)*0.25, -0.08, 0.12)},
	}
	if luckBias := modern.LuckOddsBias(pc.Innate, pc.CongenitalTraits); luckBias != 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.luck", Delta: luckBias})
	}
	aggComp := h.eng.itemAggregateEffects(state, actor.ID)
	if chosen.Domain == modern.HobbyDomainArts && aggComp.HasArtsGear {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.pro_gear", Delta: 0.06})
	} else if chosen.Domain == modern.HobbyDomainTech && aggComp.HasMakerGear {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.pro_gear", Delta: 0.06})
	}
	odds := computeLogOddsAdapter(baseRate, factors, 0.18, 0.90)
	dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
	for _, f := range odds.Factors {
		dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
			Delta:  f.Delta,
		})
	}

	medals := 0
	if hob != nil {
		medals = hob.CompetitionMedals
	}
	return ActionPlan{
		CommandType: CmdEnterCompetition,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", actor.BaseStats["core:stat:stress"]),
			After:  fmt.Sprintf("%.0f", clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)),
			Delta:  "+2",
		}},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      odds.BaseRate,
			Factors:       dtoFactors,
			FinalOdds:     odds.FinalOdds,
			Deterministic: false,
		},
		OnSuccess: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.prize", nil),
			Before: fmt.Sprintf("%d", medals),
			After:  h.eng.FormatDisplayMoney(prizeLocal, cc.Currency),
			Delta:  fmt.Sprintf("+%.0f Edu / +%.0f Rep", eduGain, repGain),
		}},
		OnFailure: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.education", nil),
			Before: fmt.Sprintf("%.0f", actor.BaseStats["core:stat:education"]),
			After:  fmt.Sprintf("%.0f", clampFloat(actor.BaseStats["core:stat:education"]+1, 0, 100)),
			Delta:  "+1",
		}},
		InternalData: enterCompPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			Discipline: chosen.Discipline, Domain: chosen.Domain,
			CompTierKey: compTierKey, TierRank: tierRank,
			PrizeLocal: prizeLocal, EduGain: eduGain, RepGain: repGain, STEMFrac: stemFrac,
			FinalOdds: odds.FinalOdds,
		},
	}, nil
}

func (h *enterCompetitionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(enterCompPlan)
	if !ok {
		return fmt.Errorf("%w: invalid enter_competition plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if hasPC {
		setPersonCooldown(&pc, "hobby:comp", ws.Clock.Tick+modern.CompetitionCooldownMonths)
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
	}
	hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, h.eng.Components, modern.CompHobbies)
	hob.LastCompetitionTick = ws.Clock.Tick
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)

	if ws.RNG.Float64() >= p.FinalOdds {
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompHobbies, hob)
		addSoftCapStatDelta(actor, pc, hasPC, "core:stat:education", 1.0)
		ctx.RecordChronicle("hobby", kernel.NewTextRef("modern.chron.hobby_comp_loss", map[string]kernel.ParamValue{
			"Discipline": kernel.RefParam(kernel.NewTextRef("modern.hobby.discipline."+p.Discipline, nil)),
			"Tier":       kernel.RefParam(kernel.NewTextRef("modern.hobby.tier."+p.CompTierKey, nil)),
		}), nil)
		return nil
	}

	if p.PrizeLocal > 0 && p.HHPoolID != 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Currency, p.PrizeLocal, "hobby:competition_prize", true)
	}
	addSoftCapStatDelta(actor, pc, hasPC, "core:stat:education", p.EduGain)
	actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+p.RepGain, -100, 100)

	hob.CompetitionMedals++
	if p.STEMFrac > hob.STEMScholarshipFrac {
		hob.STEMScholarshipFrac = p.STEMFrac
	}
	if rec, okRec := findHobbyRecord(&hob, p.Discipline); okRec {
		rec.AwardsCount++
		hob.Hobbies = modern.UpsertHobby(hob.Hobbies, rec)
	}
	_ = kernel.SetComponent(actor, h.eng.Components, modern.CompHobbies, hob)

	ctx.RecordChronicle("hobby", kernel.NewTextRef("modern.chron.hobby_comp_win", map[string]kernel.ParamValue{
		"Discipline": kernel.RefParam(kernel.NewTextRef("modern.hobby.discipline."+p.Discipline, nil)),
		"Tier":       kernel.RefParam(kernel.NewTextRef("modern.hobby.tier."+p.CompTierKey, nil)),
		"Prize":      kernel.MoneyValParam(p.PrizeLocal, p.Currency),
	}), nil)
	return nil
}
