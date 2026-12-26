package kernel

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
)

// Phase defines the deterministic execution order of pluggable Systems per atomic 1-month tick.
type Phase int

const (
	PhaseWorldMacro Phase = iota
	PhasePolicy
	PhaseMarkets
	PhaseAIAgents
	PhasePlayer
	PhaseEvents
	PhaseAccounting
)

// System is implemented by every pluggable domain module.
type System interface {
	Name() string
	Phase() Phase
	Tick(ctx *TickContext) error
}

// FocusMode defines the player's standing Quarterly Focus.
type FocusMode string

const (
	FocusGrindCareer FocusMode = "grind_career"
	FocusUpskill     FocusMode = "upskill"
	FocusNetwork     FocusMode = "network"
	FocusScoutDeals  FocusMode = "scout_deals"
	FocusRecover     FocusMode = "recover"
)

// Opportunity is a time-limited, state-generated deal surfaced to the player on Desk.
type Opportunity struct {
	ID          string     `json:"id"`
	Kind        string     `json:"kind"`                    // e.g. "micro_venture", "job_offer", "uni_scholarship", "headhunter_pitch"
	Category    string     `json:"category,omitempty"`      // "career", "university", "business", "life"
	Tier        string     `json:"tier,omitempty"`          // "likely", "stretch", "dream"
	CareerDefID string     `json:"career_def_id,omitempty"` // concrete career ID for job_offer / headhunter_pitch
	Title       TextRef    `json:"title"`
	Detail      TextRef    `json:"detail"`
	TargetID    EntityID   `json:"target_id,omitempty"`
	Resource    ResourceID `json:"resource"`
	Price       Amount     `json:"price"`
	Pinned      bool       `json:"pinned"`
	CreatedAt   Tick       `json:"created_at"`
	ExpiresAt   Tick       `json:"expires_at"`
}

// InterruptChoice is a player decision option on a PendingInterrupt.
type InterruptChoice struct {
	ID    string  `json:"id"`
	Label TextRef `json:"label"`
}

// PendingInterrupt represents a blocking critical event surfaced exclusively at tick boundaries.
type PendingInterrupt struct {
	ID                string            `json:"id"`
	StoryletID        string            `json:"storylet_id"`
	Tick              Tick              `json:"tick"`
	PhaseOrder        int               `json:"phase_order"`
	EventSeq          uint64            `json:"event_seq"`
	Title             TextRef           `json:"title"`
	Body              TextRef           `json:"body"`
	TargetID          EntityID          `json:"target_id,omitempty"`
	SecondaryTargetID EntityID          `json:"secondary_target_id,omitempty"`
	Resource          ResourceID        `json:"resource,omitempty"`
	Amount            Amount            `json:"amount,omitempty"`
	Choices           []InterruptChoice `json:"choices"`
}

// TickContext is passed to each System during an atomic 1-month tick.
type TickContext struct {
	State        *WorldState
	Bus          *EventBus
	Catalog      WorldCatalog
	Components   *ComponentRegistry
	NewChronicle []ChronicleEntry
}

// RecordChronicle appends an entry both to the bounded UI ring buffer and TickContext.NewChronicle
// (for append-only persistence into chronicle_archive).
func (ctx *TickContext) RecordChronicle(category string, text TextRef, cause *TextRef) ChronicleEntry {
	entry := ChronicleEntry{
		Tick:     ctx.State.Clock.Tick,
		Seq:      ctx.State.NextChronicleSeq(),
		ActorID:  ctx.State.ActiveActorID,
		Category: category,
		Text:     text,
		Cause:    cause,
	}
	ctx.NewChronicle = append(ctx.NewChronicle, entry)
	ctx.State.AppendChronicle(entry)
	return entry
}

// RecordWorldChronicle appends a global/macro world-news entry (ActorID = 0, WorldNews = true)
// to both TickContext.NewChronicle and WorldState's bounded WorldNews buffer.
func (ctx *TickContext) RecordWorldChronicle(category string, text TextRef, cause *TextRef) ChronicleEntry {
	entry := ChronicleEntry{
		Tick:      ctx.State.Clock.Tick,
		Seq:       ctx.State.NextChronicleSeq(),
		ActorID:   0,
		Category:  category,
		WorldNews: true,
		Text:      text,
		Cause:     cause,
	}
	ctx.NewChronicle = append(ctx.NewChronicle, entry)
	ctx.State.AppendChronicle(entry)
	return entry
}

// PlannedAction represents a player-queued command scheduled for deterministic FIFO execution
// at ExecuteAtTick (PT-29: queued actions on pause and realistic multi-month move/closing lead-times).
type PlannedAction struct {
	ID            string          `json:"id"`
	CommandType   string          `json:"command_type"`
	Payload       json.RawMessage `json:"payload,omitempty"`
	QueuedAtTick  Tick            `json:"queued_at_tick"`
	ExecuteAtTick Tick            `json:"execute_at_tick"`
	LeadMonths    int             `json:"lead_months"`
	LabelKey      string          `json:"label_key,omitempty"`
	Title         string          `json:"title,omitempty"`
	Subtitle      string          `json:"subtitle,omitempty"`
	RouteTab      string          `json:"route_tab,omitempty"`
}

// WorldState is the complete serializable simulation state.
type WorldState struct {
	Seed              uint64                 `json:"seed"`
	ActiveActorID     EntityID               `json:"active_actor_id"`
	Clock             Clock                  `json:"clock"`
	RNG               *RNG                   `json:"-"` // serialized explicitly in SnapshotEnvelope
	Entities          *EntityStore           `json:"entities"`
	Graph             *RelationGraph         `json:"graph"`
	Modifiers         *ModifierStack         `json:"modifiers"`
	Contracts         *ContractStore         `json:"contracts"`
	Ledger            *ResourceLedger        `json:"ledger"`
	Focus             FocusMode              `json:"focus"`
	StorytellerPreset string                 `json:"storyteller_preset,omitempty"`
	Opportunities     []Opportunity          `json:"opportunities,omitempty"`
	PendingInterrupts []PendingInterrupt     `json:"pending_interrupts,omitempty"`
	PlannedActions    []PlannedAction        `json:"planned_actions,omitempty"`
	StoryletCooldowns map[string]Tick        `json:"storylet_cooldowns,omitempty"`
	CurrencyEpoch     map[ResourceID]int     `json:"currency_epoch,omitempty"`
	RedenomFactor     map[ResourceID]float64 `json:"redenom_factor,omitempty"`
	Chronicle         []ChronicleEntry       `json:"chronicle,omitempty"`
	MaxChronicle      int                    `json:"max_chronicle"`
	MaxWorldNews      int                    `json:"max_world_news,omitempty"`
	EventSeqCounter   uint64                 `json:"event_seq_counter"`
	ChronSeqCounter   uint64                 `json:"chron_seq_counter"`
	IronmanMode       bool                   `json:"ironman_mode,omitempty"`
	WorldOriginEpoch  int                    `json:"world_origin_epoch,omitempty"`

	worldNewsCount       int
	worldNewsCountSynced bool
	worldNewsTrackedLen  int
}

// NewWorldState initializes an empty deterministic WorldState with all stores and clearing accounts.
func NewWorldState(seed uint64, cal CalendarDef, resources []ResourceDef, fxPoolID, fxSpreadRevID, redenomRoundID EntityID) *WorldState {
	ws := &WorldState{
		Seed:              seed,
		Clock:             NewClock(cal),
		RNG:               NewRNGFromSeed(seed),
		Entities:          NewEntityStore(),
		Graph:             NewRelationGraph(),
		Modifiers:         NewModifierStack(),
		Contracts:         NewContractStore(),
		Ledger:            NewResourceLedger(resources, fxPoolID, fxSpreadRevID, redenomRoundID),
		Focus:             FocusGrindCareer,
		StoryletCooldowns: make(map[string]Tick),
		CurrencyEpoch:     make(map[ResourceID]int),
		RedenomFactor:     make(map[ResourceID]float64),
		MaxChronicle:      0,
		MaxWorldNews:      200,
	}
	for _, r := range resources {
		ws.CurrencyEpoch[r.ID] = 0
		ws.RedenomFactor[r.ID] = 1.0
	}
	return ws
}

// ReserveCurrency returns the world's active reserve currency (defaulting to "usd").
func (ws *WorldState) ReserveCurrency() ResourceID {
	if ws == nil || ws.Ledger == nil {
		return ReserveCurrency
	}
	return ws.Ledger.Reserve()
}

// NextEventSeq allocates a monotonically increasing deterministic event sequence number.
func (ws *WorldState) NextEventSeq() uint64 {
	ws.EventSeqCounter++
	return ws.EventSeqCounter
}

// NextChronicleSeq allocates a monotonically increasing chronicle entry sequence number.
func (ws *WorldState) NextChronicleSeq() uint64 {
	ws.ChronSeqCounter++
	return ws.ChronSeqCounter
}

// AppendChronicle adds an entry to the bounded in-memory UI cache ring buffer.
func (ws *WorldState) AppendChronicle(e ChronicleEntry) {
	prevLen := len(ws.Chronicle)
	ws.Chronicle = append(ws.Chronicle, e)
	if ws.MaxWorldNews == 0 && ws.MaxChronicle > 0 {
		if len(ws.Chronicle) > ws.MaxChronicle {
			copy(ws.Chronicle, ws.Chronicle[len(ws.Chronicle)-ws.MaxChronicle:])
			ws.Chronicle = ws.Chronicle[:ws.MaxChronicle]
		}
		ws.worldNewsCountSynced = false
		ws.worldNewsTrackedLen = len(ws.Chronicle)
		return
	}
	limit := ws.MaxWorldNews
	if limit <= 0 {
		limit = 200
	}
	if !ws.worldNewsCountSynced || ws.worldNewsTrackedLen != prevLen {
		cnt := 0
		for _, entry := range ws.Chronicle {
			if IsWorldNewsEntry(entry) {
				cnt++
			}
		}
		ws.worldNewsCount = cnt
		ws.worldNewsCountSynced = true
	} else if IsWorldNewsEntry(e) {
		ws.worldNewsCount++
	}
	slack := min(max(limit/12, 8), 16)
	if ws.worldNewsCount <= limit+slack {
		ws.worldNewsTrackedLen = len(ws.Chronicle)
		return
	}
	toDrop := ws.worldNewsCount - limit
	dst := 0
	for _, entry := range ws.Chronicle {
		if toDrop > 0 && IsWorldNewsEntry(entry) {
			toDrop--
			ws.worldNewsCount--
			continue
		}
		ws.Chronicle[dst] = entry
		dst++
	}
	clear(ws.Chronicle[dst:])
	ws.Chronicle = ws.Chronicle[:dst]
	ws.worldNewsTrackedLen = len(ws.Chronicle)
}

// PruneArchivedPersonalChronicle trims non-world-news entries in RAM down to the trailing
// keepPersonal entries once durable persistence (such as TimelineStore) has archived older history.
func (ws *WorldState) PruneArchivedPersonalChronicle(keepPersonal int) int {
	if ws == nil || keepPersonal <= 0 || len(ws.Chronicle) <= keepPersonal {
		return 0
	}
	personalTotal := 0
	for _, entry := range ws.Chronicle {
		if !IsWorldNewsEntry(entry) {
			personalTotal++
		}
	}
	if personalTotal <= keepPersonal {
		return 0
	}
	toDrop := personalTotal - keepPersonal
	dropped := 0
	dst := 0
	for _, entry := range ws.Chronicle {
		if toDrop > 0 && !IsWorldNewsEntry(entry) {
			toDrop--
			dropped++
			continue
		}
		ws.Chronicle[dst] = entry
		dst++
	}
	clear(ws.Chronicle[dst:])
	ws.Chronicle = ws.Chronicle[:dst]
	ws.worldNewsCountSynced = false
	ws.worldNewsTrackedLen = len(ws.Chronicle)
	return dropped
}

// EnqueueInterrupt appends a PendingInterrupt and keeps the FIFO queue canonically sorted.
func (ws *WorldState) EnqueueInterrupt(intr PendingInterrupt) {
	ws.PendingInterrupts = append(ws.PendingInterrupts, intr)
	ws.SortInterrupts()
}

// SortInterrupts enforces canonical FIFO order: (Tick, PhaseOrder, EventSeq, StoryletID, ID).
func (ws *WorldState) SortInterrupts() {
	slices.SortFunc(ws.PendingInterrupts, func(a, b PendingInterrupt) int {
		if n := cmp.Compare(a.Tick, b.Tick); n != 0 {
			return n
		}
		if n := cmp.Compare(a.PhaseOrder, b.PhaseOrder); n != 0 {
			return n
		}
		if n := cmp.Compare(a.EventSeq, b.EventSeq); n != 0 {
			return n
		}
		if n := cmp.Compare(a.StoryletID, b.StoryletID); n != 0 {
			return n
		}
		return cmp.Compare(a.ID, b.ID)
	})
}

// RedenominateAll executes an atomic pre-settlement currency redenomination across
// ResourceLedger, ContractStore, Opportunities, PendingInterrupts, and CurrencyEpoch/RedenomFactor.
// Domain systems subscribe to the redenomination hook to rescale market histories and EBITDA windows.
func (ws *WorldState) RedenominateAll(ccy ResourceID, factor int64) error {
	if factor <= 1 {
		return fmt.Errorf("redenomination factor must be > 1, got %d", factor)
	}
	if err := ws.Ledger.Redenominate(ccy, factor); err != nil {
		return err
	}
	if err := ws.Contracts.RescaleCurrency(ccy, factor); err != nil {
		return err
	}
	for i := range ws.Opportunities {
		if ws.Opportunities[i].Resource == ccy {
			scaled, err := MulDiv(ws.Opportunities[i].Price, 1, factor)
			if err != nil {
				return err
			}
			ws.Opportunities[i].Price = scaled
		}
	}
	for i := range ws.PendingInterrupts {
		if ws.PendingInterrupts[i].Resource == ccy && ws.PendingInterrupts[i].Amount != 0 {
			scaled, err := MulDiv(ws.PendingInterrupts[i].Amount, 1, factor)
			if err != nil {
				return err
			}
			ws.PendingInterrupts[i].Amount = scaled
		}
	}
	ws.CurrencyEpoch[ccy]++
	if ws.RedenomFactor[ccy] <= 0 {
		ws.RedenomFactor[ccy] = 1.0
	}
	ws.RedenomFactor[ccy] *= float64(factor)
	return nil
}

// RebuildIndexes deterministically reconstructs every derived index across all kernel stores.
func (ws *WorldState) RebuildIndexes() {
	if ws.Entities == nil {
		ws.Entities = NewEntityStore()
	}
	if ws.Graph == nil {
		ws.Graph = NewRelationGraph()
	}
	if ws.Modifiers == nil {
		ws.Modifiers = NewModifierStack()
	}
	if ws.Contracts == nil {
		ws.Contracts = NewContractStore()
	}
	if ws.Ledger == nil {
		ws.Ledger = NewResourceLedger(nil, 0, 0, 0)
	}
	if ws.StoryletCooldowns == nil {
		ws.StoryletCooldowns = make(map[string]Tick)
	}
	if ws.CurrencyEpoch == nil {
		ws.CurrencyEpoch = make(map[ResourceID]int)
	}
	if ws.RedenomFactor == nil {
		ws.RedenomFactor = make(map[ResourceID]float64)
	}
	ws.Entities.RebuildIndexes()
	ws.Graph.RebuildIndexes()
	ws.Modifiers.RebuildIndexes()
	ws.Contracts.RebuildIndexes()
	ws.SortInterrupts()
}
