package sim

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
)

// Canonical v0.11.1 Habits, Cessation & Youth Conduct command types.
const (
	CmdQuitHabit    = "quit_habit"
	CmdRehabProgram = "rehab_program"
	CmdDistancePeer = "distance_peer"
)

const (
	medAssistedUSD     kernel.Amount = 68_000
	rehabOutpatientUSD kernel.Amount = 270_000
	rehabInpatientUSD  kernel.Amount = 990_000
	overdoseDetoxUSD   kernel.Amount = 220_000
)

// QuitHabitPayload transitions a casual or dependent habit track into in_remission.
type QuitHabitPayload struct {
	Kind string `json:"kind"` // smoking | alcohol | substance
	Mode string `json:"mode"` // cold_turkey | med_assisted
}

// RehabProgramPayload enrolls in outpatient (3m) or inpatient (2m) addiction rehabilitation.
type RehabProgramPayload struct {
	Kind string `json:"kind"` // smoking | alcohol | substance
	Mode string `json:"mode"` // outpatient | inpatient
}

func (e *Engine) registerHabitCommands() {
	e.RegisterCommand(CmdQuitHabit, &quitHabitHandler{eng: e})
	e.RegisterCommand(CmdRehabProgram, &rehabProgramHandler{eng: e})
	e.RegisterCommand(CmdDistancePeer, &distancePeerHandler{eng: e})
}

func isValidHabitKind(kind string) bool {
	return kind == modern.HabitSmoking || kind == modern.HabitAlcohol || kind == modern.HabitSubstance
}

func quitCooldownKey(kind string) string { return "habit:quit:" + kind }

func setPersonCooldown(pc *modern.PersonComponent, key string, until kernel.Tick) {
	if pc.CommandCooldowns == nil {
		pc.CommandCooldowns = make(map[string]kernel.Tick)
	}
	pc.CommandCooldowns[key] = until
}

// --- 1. QuitHabit ---

type quitHabitPlan struct {
	ActorID   kernel.EntityID
	HHPoolID  kernel.EntityID
	Currency  kernel.ResourceID
	CostLocal kernel.Amount
	Kind      string
	Mode      string
}

type quitHabitHandler struct{ eng *Engine }

func (h *quitHabitHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var p QuitHabitPayload
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &p)
	}
	if !isValidHabitKind(p.Kind) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "invalid habit track"}
	}
	if p.Mode == "" {
		p.Mode = "cold_turkey"
	}
	if p.Mode != "cold_turkey" && p.Mode != "med_assisted" {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "invalid quit mode"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	if cd := remainingCooldown(pc, quitCooldownKey(p.Kind), state.Clock.Tick); cd > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(cd), Detail: "quit cooldown active"}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	cur, ok := modern.GetHabit(&hc, p.Kind)
	if !ok || (cur.Stage != modern.HabitStageCasual && cur.Stage != modern.HabitStageDependent) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "No Active Habit", PrereqTextRU: "Нет активной привычки", Detail: "habit track is not currently active"}
	}

	var costLocal kernel.Amount
	if p.Mode == "med_assisted" {
		costLocal, _ = h.eng.actorHealthServiceCost(state, actor, &city, &cc, medAssistedUSD, true)
		if costLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusNeedCash, RequiredMinor: costLocal, RequiredCcy: cc.Currency,
				Detail: "insufficient cash for med-assisted cessation",
			}
		}
	}

	deltas := []PlanDelta{{
		Label:  kernel.NewTextRef("modern.delta.quit_habit", nil),
		Before: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.habit.stage."+cur.Stage, nil)),
		After:  h.eng.RenderTextRef("en", kernel.NewTextRef("modern.habit.stage.in_remission", nil)),
	}}
	if costLocal > 0 {
		bal := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal-costLocal, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
		})
	}
	return ActionPlan{
		CommandType:      CmdQuitHabit,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: quitHabitPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			CostLocal: costLocal, Kind: p.Kind, Mode: p.Mode,
		},
	}, nil
}

func (h *quitHabitHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(quitHabitPlan)
	if !ok {
		return fmt.Errorf("%w: invalid quit plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	if p.CostLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, 1_000_000_000, "habit:quit"); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidCommand, err)
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	cur, _ := modern.GetHabit(&hc, p.Kind)

	wasDep := cur.Stage == modern.HabitStageDependent
	cur.Stage = modern.HabitStageRemission
	cur.MonthsSober = 0
	cur.QuitAttempts++
	if wasDep {
		cur.WithdrawalLeft = 3
	} else {
		cur.WithdrawalLeft = 2
	}
	if p.Mode == "med_assisted" {
		cur.MedAssistedUntilTick = ws.Clock.Tick + 3
	}
	hc.Habits = modern.UpsertHabit(hc.Habits, cur)
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc); err != nil {
		return err
	}
	setPersonCooldown(&pc, quitCooldownKey(p.Kind), ws.Clock.Tick+3)
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc); err != nil {
		return err
	}

	modeRef := kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
		"en": kernel.StrParam("cold turkey"),
		"ru": kernel.StrParam("без препаратов"),
	})
	if p.Mode == "med_assisted" {
		modeRef = kernel.NewTextRef("modern.factor.med_assisted", nil)
	}
	ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.habit_quit_started", map[string]kernel.ParamValue{
		"Kind": kernel.RefParam(kernel.NewTextRef("modern.habit.kind."+p.Kind, nil)),
		"Mode": kernel.RefParam(modeRef),
	}), nil)
	return nil
}

// --- 2. RehabProgram ---

type rehabPlan struct {
	ActorID    kernel.EntityID
	HHPoolID   kernel.EntityID
	Currency   kernel.ResourceID
	CostLocal  kernel.Amount
	Kind       string
	Mode       string
	StayMonths int
}

type rehabProgramHandler struct{ eng *Engine }

func (h *rehabProgramHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var p RehabProgramPayload
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &p)
	}
	if !isValidHabitKind(p.Kind) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "invalid habit track"}
	}
	if p.Mode == "" {
		p.Mode = "outpatient"
	}
	if p.Mode != "outpatient" && p.Mode != "inpatient" {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "invalid rehab mode"}
	}
	if pc.AgeYears < 14 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 14, Detail: "rehab requires age 14+"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	if cd := remainingCooldown(pc, "habit:rehab", state.Clock.Tick); cd > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(cd), Detail: "rehab cooldown active"}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	if hc.RehabUntilTick > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "already in rehab program"}
	}
	cur, ok := modern.GetHabit(&hc, p.Kind)
	if !ok || (cur.Stage != modern.HabitStageDependent && cur.Stage != modern.HabitStageRemission) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Need Dependent Track", PrereqTextRU: "Нужна зависимость", Detail: "rehab requires dependent or recovering track"}
	}
	if p.Mode == "inpatient" {
		car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
		employed := hasCar && car.EmployerID != 0
		onProtectedLeave := hc.MedicalLeaveUntilTick > state.Clock.Tick || hc.SabbaticalUntilTick > state.Clock.Tick || pc.ParentalLeaveUntilTick > state.Clock.Tick
		if employed && !onProtectedLeave {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "Need Leave",
				PrereqTextRU: "Нужен отпуск",
				Detail:       "inpatient rehab requires protected leave or unemployment",
			}
		}
	}

	baseUSD := rehabOutpatientUSD
	stayMonths := 3
	if p.Mode == "inpatient" {
		baseUSD = rehabInpatientUSD
		stayMonths = 2
	}
	costLocal, _ := h.eng.actorHealthServiceCost(state, actor, &city, &cc, baseUSD, true)
	if costLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: costLocal, RequiredCcy: cc.Currency,
			Detail: "insufficient cash for clinical rehab",
		}
	}
	deltas := []PlanDelta{{
		Label:  kernel.NewTextRef("modern.delta.rehab_program", nil),
		Before: "0m",
		After:  "12m",
		Delta:  "12m protection",
	}}
	if costLocal > 0 {
		bal := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal-costLocal, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
		})
	}
	return ActionPlan{
		CommandType:      CmdRehabProgram,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: rehabPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			CostLocal: costLocal, Kind: p.Kind, Mode: p.Mode, StayMonths: stayMonths,
		},
	}, nil
}

func (h *rehabProgramHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(rehabPlan)
	if !ok {
		return fmt.Errorf("%w: invalid rehab plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	if p.CostLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, 1_000_000_000, "habit:rehab"); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidCommand, err)
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)

	cur, _ := modern.GetHabit(&hc, p.Kind)
	if cur.Stage != modern.HabitStageRemission {
		cur.Stage = modern.HabitStageRemission
		cur.MonthsSober = 0
		cur.QuitAttempts++
	}
	cur.WithdrawalLeft = 0
	cur.RehabBoostUntilTick = ws.Clock.Tick + 12
	hc.Habits = modern.UpsertHabit(hc.Habits, cur)
	hc.RehabUntilTick = ws.Clock.Tick + kernel.Tick(p.StayMonths)
	hc.RehabInpatient = p.Mode == "inpatient"
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc); err != nil {
		return err
	}
	setPersonCooldown(&pc, "habit:rehab", ws.Clock.Tick+12)
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc); err != nil {
		return err
	}

	modeRef := kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
		"en": kernel.StrParam("outpatient"),
		"ru": kernel.StrParam("амбулаторная"),
	})
	if p.Mode == "inpatient" {
		modeRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("inpatient"),
			"ru": kernel.StrParam("стационарная"),
		})
	}
	ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.habit_rehab_started", map[string]kernel.ParamValue{
		"Kind": kernel.RefParam(kernel.NewTextRef("modern.habit.kind."+p.Kind, nil)),
		"Mode": kernel.RefParam(modeRef),
	}), nil)
	return nil
}

// --- 3. DistancePeer ---

type distancePeerPlan struct {
	ActorID kernel.EntityID
}

type distancePeerHandler struct{ eng *Engine }

func (h *distancePeerHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 12 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 12, Detail: "requires age 12+"}
	}
	if cd := remainingCooldown(pc, "habit:distance_peer", state.Clock.Tick); cd > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(cd), Detail: "distance peer cooldown active"}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	badEdges := countBadPeerEdges(state, actor.ID)
	if hc.YouthConduct.BadCompanyLevel == 0 && badEdges == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "No Bad Peers", PrereqTextRU: "Нет плохой компании", Detail: "no bad-influence peers active"}
	}
	return ActionPlan{
		CommandType: CmdDistancePeer,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.distance_peer", nil),
			Before: fmt.Sprintf("%d", hc.YouthConduct.BadCompanyLevel),
			After:  "0",
			Delta:  "0",
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: distancePeerPlan{ActorID: actor.ID},
	}, nil
}

func (h *distancePeerHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(distancePeerPlan)
	if !ok {
		return fmt.Errorf("%w: invalid distance_peer plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)

	removed := removeBadPeerEdges(ws, actor.ID)
	hc.YouthConduct.BadCompanyLevel = 0
	hc.YouthConduct.TruancyScore = math.Max(0, hc.YouthConduct.TruancyScore-8)
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc); err != nil {
		return err
	}
	setPersonCooldown(&pc, "habit:distance_peer", ws.Clock.Tick+3)
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.youth_peer_distanced", map[string]kernel.ParamValue{
		"Count": kernel.IntParam(int64(max(removed, 1))),
	}), nil)
	return nil
}

// --- Shared Helpers & Interrupts ---

func countBadPeerEdges(ws *kernel.WorldState, pid kernel.EntityID) int {
	n := 0
	for _, e := range ws.Graph.Outgoing(pid, kernel.RelFriend) {
		if slices.Contains(e.Tags, modern.RelTagBadInfluence) {
			n++
		}
	}
	return n
}

func removeBadPeerEdges(ws *kernel.WorldState, pid kernel.EntityID) int {
	var ids []kernel.RelationID
	for _, e := range ws.Graph.Outgoing(pid, kernel.RelFriend) {
		if slices.Contains(e.Tags, modern.RelTagBadInfluence) {
			ids = append(ids, e.ID)
		}
	}
	for _, id := range ids {
		ws.Graph.Remove(id)
	}
	return len(ids)
}

func countSupportiveContactsEngine(ws *kernel.WorldState, pid kernel.EntityID) int {
	kinds := []string{
		kernel.RelParent, kernel.RelSibling, kernel.RelSpouse,
		kernel.RelChild, kernel.RelFriend, kernel.RelMentor,
	}
	count := 0
	for _, rk := range kinds {
		for _, edge := range ws.Graph.Outgoing(pid, rk) {
			if slices.Contains(edge.Tags, modern.RelTagBadInfluence) {
				continue
			}
			other := ws.Entities.Get(edge.OtherEnd(pid))
			if other != nil && other.Alive && edge.Strength >= 60 {
				count++
			}
		}
	}
	return count
}

func (e *Engine) buildCravingInput(ws *kernel.WorldState, actor *kernel.Entity, pc modern.PersonComponent, hc modern.HealthComponent, h modern.HabitTrackState) modern.RelapseFactorsInput {
	return modern.RelapseFactorsInput{
		Willpower:          pc.Innate.Normalized().Willpower,
		Stress:             actor.BaseStats["core:stat:stress"],
		EarnedTraits:       pc.EarnedTraits,
		CongenitalTraits:   pc.CongenitalTraits,
		TherapyActive:      hc.TherapyActive,
		RehabBoostActive:   h.RehabBoostUntilTick > ws.Clock.Tick,
		MedAssistedActive:  h.MedAssistedUntilTick > ws.Clock.Tick,
		SupportiveContacts: countSupportiveContactsEngine(ws, actor.ID),
		BadCompanyLevel:    hc.YouthConduct.BadCompanyLevel,
		QuitAttempts:       h.QuitAttempts,
	}
}

func (e *Engine) habitInterruptCostLocal(ws *kernel.WorldState, actor *kernel.Entity, storyletID, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if ws == nil || actor == nil || storyletID != modern.StoryletHabitOverdoseCrisis || choiceID != "private_detox" {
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
	costLocal, _ := e.actorHealthServiceCost(ws, actor, cityPtr, ccPtr, overdoseDetoxUSD, true)
	return costLocal, cc.Currency, cc.HouseholdPoolID
}

func (e *Engine) isHabitInterruptChoiceBlocked(storyletID, choiceID string) bool {
	if _, ok := modern.HabitKindFromCravingStorylet(storyletID); !ok || choiceID != "lean_on_support" {
		return false
	}
	ws := e.State
	if ws == nil {
		return true
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return true
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	if hc.TherapyActive {
		return false
	}
	return countSupportiveContactsEngine(ws, actor.ID) < 1
}

func (e *Engine) resolveHabitCraving(ctx *kernel.TickContext, storyletID, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	kind, ok := modern.HabitKindFromCravingStorylet(storyletID)
	if !ok {
		return
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	cur, has := modern.GetHabit(&hc, kind)
	if !has {
		return
	}

	revert := func(extraStress float64) {
		if cur.ExposureMonths < 12 {
			cur.Stage = modern.HabitStageCasual
		} else {
			cur.Stage = modern.HabitStageDependent
		}
		cur.MonthsSober = 0
		cur.WithdrawalLeft = 0
		cur.MedAssistedUntilTick = 0
		cur.LastRelapseTick = ws.Clock.Tick
		hc.Habits = modern.UpsertHabit(hc.Habits, cur)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+extraStress, 0, 100)
		_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.habit_relapsed", map[string]kernel.ParamValue{
			"Kind": kernel.RefParam(kernel.NewTextRef("modern.habit.kind."+kind, nil)),
		}), nil)
	}

	if choiceID == "give_in_lapse" {
		revert(-6.0)
		return
	}

	lean := choiceID == "lean_on_support"
	relIn := e.buildCravingInput(ws, actor, pc, hc, cur)
	monthsCompleted := max(cur.MonthsSober-1, 0)
	_, resistRes := modern.ComputeCravingResistOdds(kind, monthsCompleted, relIn, lean)
	roll := kernel.SplitRNG(ws.Seed, "habit_craving_choice_"+kind, actor.ID, ws.Clock.Tick).Float64()
	if roll < resistRes.FinalOdds {
		if lean {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2.0, 0, 100)
		} else {
			strain := 3.0
			if hc.TherapyActive {
				strain = 1.0
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+strain, 0, 100)
		}
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.habit_craving_resisted", map[string]kernel.ParamValue{
			"Kind":   kernel.RefParam(kernel.NewTextRef("modern.habit.kind."+kind, nil)),
			"Months": kernel.IntParam(int64(cur.MonthsSober)),
		}), nil)
		e.SetNotice(kernel.NewTextRef("modern.chron.habit_craving_resisted", map[string]kernel.ParamValue{
			"Kind":   kernel.RefParam(kernel.NewTextRef("modern.habit.kind."+kind, nil)),
			"Months": kernel.IntParam(int64(cur.MonthsSober)),
		}))
		return
	}
	revert(8.0)
	e.SetNotice(kernel.NewTextRef("modern.chron.habit_relapsed", map[string]kernel.ParamValue{
		"Kind": kernel.RefParam(kernel.NewTextRef("modern.habit.kind."+kind, nil)),
	}))
}

func (e *Engine) resolveHabitOverdoseCrisis(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	switch choiceID {
	case "private_detox":
		if amt, ccy, poolID := e.habitInterruptCostLocal(ws, actor, modern.StoryletHabitOverdoseCrisis, choiceID); amt > 0 && poolID != 0 {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, amt, 1_000_000_000, "storylet:habit_overdose")
		}
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+8, 0, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4, 0, 100)
		if sub, ok := modern.GetHabit(&hc, modern.HabitSubstance); ok {
			sub.Stage = modern.HabitStageRemission
			sub.MonthsSober = 0
			sub.WithdrawalLeft = 0
			sub.RehabBoostUntilTick = ws.Clock.Tick + 6
			hc.Habits = modern.UpsertHabit(hc.Habits, sub)
			_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)
		}
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.habit_overdose_survived", nil), nil)
	case "refuse_help":
		rng := kernel.SplitRNG(ws.Seed, "habit_od_refuse", actor.ID, ws.Clock.Tick)
		if rng.Float64() < 0.35 {
			actor.Alive = false
			pc.DeathCauseKey = modern.DeathCauseSubstanceOverdose
			pc.DeathTick = ws.Clock.Tick
			_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
			cause := kernel.NewTextRef("modern.death_cause."+modern.DeathCauseSubstanceOverdose, nil)
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.death", map[string]kernel.ParamValue{
				"Age": kernel.IntParam(int64(pc.AgeYears)),
			}), &cause)
			ctx.Bus.Emit(kernel.Event{
				Type:     modern.EventPersonDied,
				Tick:     ws.Clock.Tick,
				Seq:      ws.NextEventSeq(),
				SourceID: actor.ID,
				Payload: modern.PersonDiedPayload{
					PersonID:      actor.ID,
					AgeYears:      pc.AgeYears,
					DeathCauseKey: modern.DeathCauseSubstanceOverdose,
				},
			})
			return
		}
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-25, 0, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+10, 0, 100)
	default: // emergency_er
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-15, 0, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.habit_overdose_survived", nil), nil)
	}
}

func (e *Engine) resolveYouthExpulsion(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	switch choiceID {
	case "drop_out":
		pc.SchoolStatus = modern.SchoolStatusNotEnrolled
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("education", kernel.NewTextRef("modern.chron.youth_expelled", nil), nil)
	case "probation_transfer":
		hc.YouthConduct.DisciplinaryStrikes++
		hc.YouthConduct.TruancyScore *= 0.75
		_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)
	default: // appeal_night_school
		pc.SchoolStatus = modern.SchoolStatusNightSchool
		hc.YouthConduct.TruancyScore *= 0.65
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)
		ctx.RecordChronicle("education", kernel.NewTextRef("modern.chron.youth_night_school", nil), nil)
	}
}

func (e *Engine) applyYouthStoryletHabitEffects(ctx *kernel.TickContext, storyletID, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	switch storyletID {
	case "youth_skip_class", "youth_peer_smoke_drink", "youth_shoplift_dare":
	default:
		return
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	switch storyletID {
	case "youth_skip_class":
		switch choiceID {
		case "skip_with_peers":
			hc.YouthConduct.TruancyScore = math.Min(100, hc.YouthConduct.TruancyScore+12)
			hc.YouthConduct.BadCompanyLevel = min(2, hc.YouthConduct.BadCompanyLevel+1)
		case "stay_in_class":
			hc.YouthConduct.TruancyScore = math.Max(0, hc.YouthConduct.TruancyScore-2)
		case "join_afterschool_club":
			hc.YouthConduct.TruancyScore = math.Max(0, hc.YouthConduct.TruancyScore-4)
		}
	case "youth_peer_smoke_drink":
		switch choiceID {
		case "try_with_peers":
			hc.YouthConduct.BadCompanyLevel = min(2, hc.YouthConduct.BadCompanyLevel+1)
			kind := modern.HabitSmoking
			if kernel.SplitRNG(ws.Seed, "youth_smoke_drink", actor.ID, ws.Clock.Tick).Float64() < 0.45 {
				kind = modern.HabitAlcohol
			}
			if cur, exists := modern.GetHabit(&hc, kind); !exists || cur.Stage == modern.HabitStageNone {
				hc.Habits = modern.UpsertHabit(hc.Habits, modern.HabitTrackState{
					Kind:  kind,
					Stage: modern.HabitStageCasual,
				})
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.habit_started", map[string]kernel.ParamValue{
					"Kind":  kernel.RefParam(kernel.NewTextRef("modern.habit.kind."+kind, nil)),
					"Stage": kernel.RefParam(kernel.NewTextRef("modern.habit.stage.casual", nil)),
				}), nil)
			}
		case "refuse_calmly":
			hc.YouthConduct.TruancyScore = math.Max(0, hc.YouthConduct.TruancyScore-2)
		case "cut_ties_crowd":
			removeBadPeerEdges(ws, actor.ID)
			hc.YouthConduct.BadCompanyLevel = 0
			hc.YouthConduct.TruancyScore = math.Max(0, hc.YouthConduct.TruancyScore-4)
		}
	case "youth_shoplift_dare":
		switch choiceID {
		case "join_dare":
			hc.YouthConduct.DelinquencyCount++
			hc.YouthConduct.TruancyScore = math.Min(100, hc.YouthConduct.TruancyScore+10)
			if kernel.SplitRNG(ws.Seed, "youth_shoplift_strike", actor.ID, ws.Clock.Tick).Float64() < 0.35 {
				hc.YouthConduct.DisciplinaryStrikes++
			}
		case "report_distance":
			removeBadPeerEdges(ws, actor.ID)
			hc.YouthConduct.BadCompanyLevel = 0
			hc.YouthConduct.TruancyScore = math.Max(0, hc.YouthConduct.TruancyScore-5)
		}
	}
	_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)
}

func (e *Engine) formatHabitInterruptEffects(lang, storyletID, choiceID string) string {
	ru := lang == "ru"
	if kind, ok := modern.HabitKindFromCravingStorylet(storyletID); ok {
		if choiceID == "give_in_lapse" {
			if ru {
				return "Стресс -6 · Гарантированный срыв (сброс серии трезвости)"
			}
			return "Stress -6 · Guaranteed relapse (resets sobriety streak)"
		}
		actor := e.State.Entities.Get(e.State.ActiveActorID)
		if actor == nil {
			return ""
		}
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
		cur, has := modern.GetHabit(&hc, kind)
		if !has {
			return ""
		}
		lean := choiceID == "lean_on_support"
		relIn := e.buildCravingInput(e.State, actor, pc, hc, cur)
		monthsCompleted := max(cur.MonthsSober-1, 0)
		_, res := modern.ComputeCravingResistOdds(kind, monthsCompleted, relIn, lean)

		factors := slices.Clone(res.Factors)
		slices.SortFunc(factors, func(a, b modern.LogOddsContribution) int {
			return cmp.Compare(math.Abs(b.Delta), math.Abs(a.Delta))
		})
		var top []string
		for _, f := range factors {
			if math.Abs(f.Delta) < 0.015 {
				continue
			}
			lbl := e.RenderTextRef(lang, kernel.NewTextRef(f.LabelKey, nil))
			sign := "+"
			if f.Delta < 0 {
				sign = ""
			}
			top = append(top, fmt.Sprintf("%s %s%.0f%%", lbl, sign, f.Delta*100))
			if len(top) >= 2 {
				break
			}
		}
		pct := int(math.Round(res.FinalOdds * 100))
		if ru {
			base := fmt.Sprintf("Шанс удержаться: %d%%", pct)
			if lean {
				base += " (+поддержка, Стресс -2)"
			}
			if len(top) > 0 {
				return base + " · " + strings.Join(top, ", ")
			}
			return base
		}
		base := fmt.Sprintf("Resist Odds: %d%%", pct)
		if lean {
			base += " (+support, Stress -2)"
		}
		if len(top) > 0 {
			return base + " · " + strings.Join(top, ", ")
		}
		return base
	}

	switch storyletID {
	case modern.StoryletHabitOverdoseCrisis:
		amt, ccy, _ := e.habitInterruptCostLocal(e.State, e.State.Entities.Get(e.State.ActiveActorID), storyletID, choiceID)
		switch choiceID {
		case "emergency_er":
			if ru {
				return "Бесплатная скорая · Здоровье -15 · Стресс +6"
			}
			return "Public ER · Health -15 · Stress +6"
		case "private_detox":
			costStr := e.FormatDisplayMoney(amt, ccy)
			if ru {
				return fmt.Sprintf("Стоимость %s · Здоровье +8 · Стресс -4 · Ремиссия", costStr)
			}
			return fmt.Sprintf("Cost %s · Health +8 · Stress -4 · Enter Remission", costStr)
		case "refuse_help":
			if ru {
				return "35% летального исхода · Здоровье -25 · Стресс +10"
			}
			return "35% Fatal Risk · Health -25 · Stress +10"
		}
	case modern.StoryletYouthExpulsion:
		switch choiceID {
		case "appeal_night_school":
			if ru {
				return "Перевод в вечернюю школу · Снижение риска прогулов"
			}
			return "Transfer to Evening School · Reduces Truancy"
		case "probation_transfer":
			if ru {
				return "Остаться на испытательном сроке · Выговор +1"
			}
			return "Stay Enrolled on Probation · Strikes +1"
		case "drop_out":
			if ru {
				return "Отчисление из школы · Ограничит будущие дипломы"
			}
			return "Drop Out of School · Limits Future Degrees"
		}
	}
	return ""
}
