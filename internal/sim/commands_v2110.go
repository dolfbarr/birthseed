package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// v2.11.0 High-ROI Quick Plumbing (N3): Mid-Run Sandbox God-Mode & Chronicle Memory Anchor Pinning.
const (
	CmdSandboxAdjustStat      = "sandbox_adjust_stat"
	CmdSandboxGrantCash       = "sandbox_grant_cash"
	CmdSandboxTeleportCity    = "sandbox_teleport_city"
	CmdSandboxTriggerStorylet = "sandbox_trigger_storylet"
	CmdPinMemoryAnchor        = "pin_memory_anchor"
)

func (e *Engine) registerV2110Commands() {
	e.RegisterCommand(CmdSandboxAdjustStat, &sandboxAdjustStatHandler{eng: e})
	e.RegisterCommand(CmdSandboxGrantCash, &sandboxGrantCashHandler{eng: e})
	e.RegisterCommand(CmdSandboxTeleportCity, &sandboxTeleportCityHandler{eng: e})
	e.RegisterCommand(CmdSandboxTriggerStorylet, &sandboxTriggerStoryletHandler{eng: e})
	e.RegisterCommand(CmdPinMemoryAnchor, &pinMemoryAnchorHandler{eng: e})
}

func requireSandboxMode(state *kernel.WorldState, pc modern.PersonComponent) error {
	if state == nil || pc.Mode != modern.LaunchModeCustomBirth || state.IronmanMode {
		return &ActionBlockedError{
			Status: wire.ActionStatusSandboxOnly,
			Detail: "sandbox mode only",
		}
	}
	return nil
}

// --- 1. CmdSandboxAdjustStat ---

type SandboxAdjustStatPayload struct {
	StatID string  `json:"stat_id"` // core:stat:health | stress | education | reputation | credit_score
	Value  float64 `json:"value"`   // absolute target value (clamped to valid range)
}

type sandboxAdjustStatPlan struct {
	ActorID kernel.EntityID
	StatID  kernel.StatID
	Before  float64
	After   float64
}

type sandboxAdjustStatHandler struct{ eng *Engine }

func (h *sandboxAdjustStatHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SandboxAdjustStatPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if err := requireSandboxMode(state, pc); err != nil {
		return ActionPlan{}, err
	}
	if math.IsNaN(p.Value) || math.IsInf(p.Value, 0) {
		return ActionPlan{}, fmt.Errorf("%w: sandbox stat value must be finite", ErrInvalidCommand)
	}
	var lo, hi float64
	switch kernel.StatID(p.StatID) {
	case "core:stat:health", "core:stat:stress", "core:stat:education":
		lo, hi = 0, 100
	case "core:stat:reputation":
		lo, hi = -100, 100
	case "core:stat:credit_score":
		lo, hi = 300, 850
	default:
		return ActionPlan{}, fmt.Errorf("%w: unsupported sandbox stat %q", ErrInvalidCommand, p.StatID)
	}
	before := actor.BaseStats[kernel.StatID(p.StatID)]
	after := clampFloat(p.Value, lo, hi)
	return ActionPlan{
		CommandType: CmdSandboxAdjustStat,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("ui.cmd.sandbox_adjust_stat", nil),
			Before: fmt.Sprintf("%.1f", before),
			After:  fmt.Sprintf("%.1f", after),
			Delta:  fmt.Sprintf("%+.1f", after-before),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: sandboxAdjustStatPlan{
			ActorID: actor.ID,
			StatID:  kernel.StatID(p.StatID),
			Before:  before,
			After:   after,
		},
	}, nil
}

func (h *sandboxAdjustStatHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sandboxAdjustStatPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sandbox_adjust_stat plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	if actor.BaseStats == nil {
		actor.BaseStats = make(map[kernel.StatID]float64)
	}
	actor.BaseStats[p.StatID] = p.After
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.sandbox_adjusted", map[string]kernel.ParamValue{
		"Detail": kernel.StrParam(fmt.Sprintf("%s=%.1f", p.StatID, p.After)),
	}), nil)
	return nil
}

// --- 2. CmdSandboxGrantCash ---

type SandboxGrantCashPayload struct {
	Amount   kernel.Amount     `json:"amount"` // positive grants from HouseholdPool, negative deducts to HouseholdPool
	Currency kernel.ResourceID `json:"currency,omitempty"`
}

type sandboxGrantCashPlan struct {
	ActorID  kernel.EntityID
	PoolID   kernel.EntityID
	Currency kernel.ResourceID
	Amount   kernel.Amount
}

type sandboxGrantCashHandler struct{ eng *Engine }

func (h *sandboxGrantCashHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SandboxGrantCashPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if err := requireSandboxMode(state, pc); err != nil {
		return ActionPlan{}, err
	}
	if p.Amount == 0 {
		return ActionPlan{}, fmt.Errorf("%w: sandbox cash amount must be non-zero", ErrInvalidCommand)
	}
	const maxSandboxCashGrant kernel.Amount = 100_000_000_000_000 // $1T in minor units (prevents int64 overflow)
	if p.Amount == math.MinInt64 || p.Amount > maxSandboxCashGrant || p.Amount < -maxSandboxCashGrant {
		return ActionPlan{}, fmt.Errorf("%w: sandbox cash amount out of safe bounds", ErrInvalidCommand)
	}
	ccy := p.Currency
	if ccy == "" {
		ccy = cc.Currency
	}
	if cc.HouseholdPoolID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: missing household pool", ErrInvalidCommand)
	}
	bal := state.Ledger.Balance(actor.ID, ccy)
	if p.Amount < 0 && bal < -p.Amount {
		return ActionPlan{}, fmt.Errorf("%w: deduction exceeds current balance", ErrInvalidCommand)
	}
	nextBal, addErr := kernel.SafeAdd(bal, p.Amount)
	if addErr != nil {
		return ActionPlan{}, fmt.Errorf("%w: sandbox cash grant would overflow balance", ErrInvalidCommand)
	}
	poolBal := state.Ledger.Balance(cc.HouseholdPoolID, ccy)
	if p.Amount > 0 {
		if _, subErr := kernel.SafeSub(poolBal, p.Amount); subErr != nil {
			return ActionPlan{}, fmt.Errorf("%w: sandbox cash grant would overflow household pool", ErrInvalidCommand)
		}
	} else {
		if _, pAddErr := kernel.SafeAdd(poolBal, -p.Amount); pAddErr != nil {
			return ActionPlan{}, fmt.Errorf("%w: sandbox cash deduction would overflow household pool", ErrInvalidCommand)
		}
	}
	deltaStr := "+" + h.eng.FormatDisplayMoney(p.Amount, ccy)
	if p.Amount < 0 {
		deltaStr = "-" + h.eng.FormatDisplayMoney(-p.Amount, ccy)
	}
	return ActionPlan{
		CommandType: CmdSandboxGrantCash,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("ui.cmd.sandbox_grant_cash", nil),
			Before: h.eng.FormatDisplayMoney(bal, ccy),
			After:  h.eng.FormatDisplayMoney(nextBal, ccy),
			Delta:  deltaStr,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: sandboxGrantCashPlan{
			ActorID:  actor.ID,
			PoolID:   cc.HouseholdPoolID,
			Currency: ccy,
			Amount:   p.Amount,
		},
	}, nil
}

func (h *sandboxGrantCashHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sandboxGrantCashPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sandbox_grant_cash plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.Amount > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.PoolID, p.ActorID, p.Currency, p.Amount, "sandbox:grant_cash", true); err != nil {
			return err
		}
	} else {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.PoolID, p.Currency, -p.Amount, "sandbox:deduct_cash", false); err != nil {
			return err
		}
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.sandbox_adjusted", map[string]kernel.ParamValue{
		"Detail": kernel.StrParam(h.eng.FormatDisplayMoney(p.Amount, p.Currency)),
	}), nil)
	return nil
}

// --- 3. CmdSandboxTeleportCity ---

type SandboxTeleportCityPayload struct {
	CityID kernel.EntityID `json:"city_id"`
}

type sandboxTeleportCityPlan struct {
	ActorID       kernel.EntityID
	FromCityID    kernel.EntityID
	ToCityID      kernel.EntityID
	ToCountryID   kernel.EntityID
	ToCountryISO3 string
}

type sandboxTeleportCityHandler struct{ eng *Engine }

func (h *sandboxTeleportCityHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SandboxTeleportCityPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if err := requireSandboxMode(state, pc); err != nil {
		return ActionPlan{}, err
	}
	cityEnt := state.Entities.Get(p.CityID)
	if cityEnt == nil || !cityEnt.Alive || cityEnt.Kind != kernel.KindCity {
		return ActionPlan{}, fmt.Errorf("%w: unknown target city %d", ErrInvalidCommand, p.CityID)
	}
	ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, h.eng.Components, modern.CompCity)
	if !okCi || ci.CountryID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: invalid target city component", ErrInvalidCommand)
	}
	iso := resolveCountryISO3(state, h.eng.Components, ci.CountryID)
	fromName := ""
	if curEnt := state.Entities.Get(pc.ResidenceCityID); curEnt != nil {
		fromName = h.eng.RenderTextRef("en", curEnt.NameRef)
	}
	toName := h.eng.RenderTextRef("en", cityEnt.NameRef)
	return ActionPlan{
		CommandType: CmdSandboxTeleportCity,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("ui.cmd.sandbox_teleport_city", nil),
			Before: fromName,
			After:  toName,
			Delta:  iso,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: sandboxTeleportCityPlan{
			ActorID:       actor.ID,
			FromCityID:    pc.ResidenceCityID,
			ToCityID:      p.CityID,
			ToCountryID:   ci.CountryID,
			ToCountryISO3: iso,
		},
	}, nil
}

func (h *sandboxTeleportCityHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sandboxTeleportCityPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sandbox_teleport_city plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	pc.ResidenceCityID = p.ToCityID
	pc.ResidenceCountryID = p.ToCountryID
	pc.TaxResidencyCountryID = p.ToCountryID
	if p.ToCountryISO3 != "" && !slices.Contains(pc.VisitedISO3s, p.ToCountryISO3) {
		pc.VisitedISO3s = append(pc.VisitedISO3s, p.ToCountryISO3)
	}
	for _, e := range slices.Clone(ws.Graph.Outgoing(actor.ID, kernel.RelLocatedIn)) {
		ws.Graph.Remove(e.ID)
	}
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: p.ToCityID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.sandbox_adjusted", map[string]kernel.ParamValue{
		"Detail": kernel.EntityParam(p.ToCityID),
	}), nil)
	return nil
}

// --- 4. CmdSandboxTriggerStorylet ---

type SandboxTriggerStoryletPayload struct {
	StoryletID string `json:"storylet_id"`
}

type sandboxTriggerStoryletPlan struct {
	ActorID    kernel.EntityID
	StoryletID string
	Storylet   modern.StoryletDef
}

type sandboxTriggerStoryletHandler struct{ eng *Engine }

func (h *sandboxTriggerStoryletHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SandboxTriggerStoryletPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if err := requireSandboxMode(state, pc); err != nil {
		return ActionPlan{}, err
	}
	if h.eng.Bundle == nil {
		return ActionPlan{}, fmt.Errorf("%w: pack bundle unavailable", ErrInvalidCommand)
	}
	st, ok := h.eng.Bundle.Storylets[p.StoryletID]
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown storylet %q", ErrInvalidCommand, p.StoryletID)
	}
	return ActionPlan{
		CommandType: CmdSandboxTriggerStorylet,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("ui.cmd.sandbox_trigger_storylet", nil),
			Before: fmt.Sprintf("%d", len(state.PendingInterrupts)),
			After:  fmt.Sprintf("%d", len(state.PendingInterrupts)+1),
			Delta:  p.StoryletID,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: sandboxTriggerStoryletPlan{
			ActorID:    actor.ID,
			StoryletID: p.StoryletID,
			Storylet:   st,
		},
	}, nil
}

func (h *sandboxTriggerStoryletHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sandboxTriggerStoryletPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sandbox_trigger_storylet plan", ErrInvalidCommand)
	}
	ws := ctx.State
	choices := make([]kernel.InterruptChoice, 0, len(p.Storylet.Choices))
	for _, c := range p.Storylet.Choices {
		choices = append(choices, kernel.InterruptChoice{
			ID:    c.ID,
			Label: kernel.NewTextRef(c.LabelKey, nil),
		})
	}
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_sandbox_%s_%d_%d", p.StoryletID, ws.Clock.Tick, ws.NextEventSeq()),
		StoryletID: p.StoryletID,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhaseEvents),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef(p.Storylet.TitleKey, nil),
		Body:       kernel.NewTextRef(p.Storylet.BodyKey, nil),
		Choices:    choices,
	})
	return nil
}

// --- 5. CmdPinMemoryAnchor (Chronicle-to-MemoryAnchor Pinning) ---

type PinMemoryAnchorPayload struct {
	ChronicleSeq uint64 `json:"chronicle_seq,omitempty"` // 0 pins latest personal chronicle entry
	Caption      string `json:"caption,omitempty"`
}

type pinMemoryAnchorPlan struct {
	ActorID      kernel.EntityID
	ChronicleSeq uint64
	EntryTick    kernel.Tick
	EntryCat     string
	EntryKey     string
	Caption      string
}

type pinMemoryAnchorHandler struct{ eng *Engine }

func (h *pinMemoryAnchorHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p PinMemoryAnchorPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var target *kernel.ChronicleEntry
	for i := len(state.Chronicle) - 1; i >= 0; i-- {
		e := &state.Chronicle[i]
		if e.ActorID != 0 && e.ActorID != actor.ID {
			continue
		}
		if p.ChronicleSeq == 0 || e.Seq == p.ChronicleSeq {
			target = e
			break
		}
	}
	if target == nil {
		return ActionPlan{}, fmt.Errorf("%w: personal chronicle entry %d not found", ErrInvalidCommand, p.ChronicleSeq)
	}
	caption := strings.TrimSpace(p.Caption)
	if utf8.RuneCountInString(caption) > 120 {
		runes := []rune(caption)
		caption = string(runes[:120])
	}
	nextCnt := len(pc.MemoryAnchors) + 1
	if nextCnt > modern.MaxMemoryAnchors {
		nextCnt = modern.MaxMemoryAnchors
	}
	return ActionPlan{
		CommandType: CmdPinMemoryAnchor,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("ui.cmd.pin_memory_anchor", nil),
			Before: fmt.Sprintf("%d/%d", len(pc.MemoryAnchors), modern.MaxMemoryAnchors),
			After:  fmt.Sprintf("%d/%d", nextCnt, modern.MaxMemoryAnchors),
			Delta:  "+1",
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: pinMemoryAnchorPlan{
			ActorID:      actor.ID,
			ChronicleSeq: target.Seq,
			EntryTick:    target.Tick,
			EntryCat:     target.Category,
			EntryKey:     target.Text.Key,
			Caption:      caption,
		},
	}, nil
}

func (h *pinMemoryAnchorHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(pinMemoryAnchorPlan)
	if !ok {
		return fmt.Errorf("%w: invalid pin_memory_anchor plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	tag := p.EntryKey
	if tag == "" {
		tag = p.EntryCat
	}
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
		ID:       fmt.Sprintf("anchor:pin:%d", p.ChronicleSeq),
		Kind:     modern.AnchorKindPinned,
		Tick:     p.EntryTick,
		AgeYears: pc.AgeYears,
		CityID:   pc.ResidenceCityID,
		Tag:      tag,
		Caption:  p.Caption,
		Weight:   9,
	})
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// BucketListUtilityBoost returns a positive deterministic utility bonus for autopilot candidates
// aligned with the actor's active uncompleted BucketList goals (v2.11.0 N3).
func BucketListUtilityBoost(pc modern.PersonComponent, domain string) float64 {
	if len(pc.BucketList) == 0 {
		return 0
	}
	boost := 0.0
	for _, g := range pc.BucketList {
		if g.Completed {
			continue
		}
		switch domain {
		case "career":
			if g.GoalID == "reach_executive" || g.GoalID == "found_profitable_firm" || g.GoalID == "publish_or_patent" || g.GoalID == "serve_civic_office" {
				boost += 0.35
			}
		case "education":
			if g.GoalID == "earn_graduate_degree" || g.GoalID == "master_second_language" {
				boost += 0.45
			}
		case "finance":
			if g.GoalID == "own_primary_home" || g.GoalID == "millionaire_net_worth" || g.GoalID == "philanthropy_legacy" {
				boost += 0.35
			}
		case "romance":
			if g.GoalID == "build_family_home" || g.GoalID == "multi_gen_heirloom" {
				boost += 0.35
			}
		case "social":
			if g.GoalID == "visit_5_countries" || g.GoalID == "visit_12_countries" || g.GoalID == "dual_citizenship" {
				boost += 0.30
			}
		case "health":
			if g.GoalID == "hobby_mastery" || g.GoalID == "train_therapy_pet" {
				boost += 0.35
			}
		}
	}
	if boost > 1.25 {
		boost = 1.25
	}
	return boost
}
