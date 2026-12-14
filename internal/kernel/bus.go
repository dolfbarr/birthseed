package kernel

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrEventCycleDetected = errors.New("kernel: event bus wave depth exceeded (possible cycle)")
	ErrEventFloodDetected = errors.New("kernel: event bus maximum events per tick exceeded")
)

const (
	DefaultMaxEventWaveDepth = 16
	DefaultMaxEventsPerTick  = 100_000
)

// Event is a typed domain event dispatched synchronously in deterministic FIFO wave order.
type Event struct {
	Type     string   `json:"type"`
	Tick     Tick     `json:"tick"`
	Seq      uint64   `json:"seq"`
	SourceID EntityID `json:"source_id,omitempty"`
	Payload  any      `json:"payload,omitempty"`
}

// EventHandler reacts to an event during EventBus.Drain.
type EventHandler func(ctx *TickContext, e Event) error

// EventBus decouples domain systems via deterministic BFS wave-tracked pub/sub.
type EventBus struct {
	handlers     map[string][]EventHandler
	queue        []queuedEvent
	maxWaveDepth int
	maxEvents    int
	currentWave  int
}

type queuedEvent struct {
	event Event
	wave  int
}

// NewEventBus creates a bounded FIFO event bus.
func NewEventBus() *EventBus {
	return &EventBus{
		handlers:     make(map[string][]EventHandler),
		maxWaveDepth: DefaultMaxEventWaveDepth,
		maxEvents:    DefaultMaxEventsPerTick,
	}
}

// SetLimits overrides wave-depth and total-event guards (useful in unit tests).
func (b *EventBus) SetLimits(maxWaveDepth, maxEvents int) {
	if maxWaveDepth > 0 {
		b.maxWaveDepth = maxWaveDepth
	}
	if maxEvents > 0 {
		b.maxEvents = maxEvents
	}
}

// Subscribe registers handler for eventType in deterministic invocation order.
func (b *EventBus) Subscribe(eventType string, h EventHandler) {
	b.handlers[eventType] = append(b.handlers[eventType], h)
}

// Emit appends an event to the next BFS wave.
func (b *EventBus) Emit(e Event) {
	b.queue = append(b.queue, queuedEvent{
		event: e,
		wave:  b.currentWave + 1,
	})
}

// Pending returns the number of queued undrained events.
func (b *EventBus) Pending() int {
	return len(b.queue)
}

// Drain processes all queued events in BFS FIFO wave order until empty, guarding against infinite cycles.
func (b *EventBus) Drain(ctx *TickContext) error {
	processed := 0
	for len(b.queue) > 0 {
		item := b.queue[0]
		b.queue = b.queue[1:]

		if item.wave > b.maxWaveDepth {
			b.queue = b.queue[:0]
			b.currentWave = 0
			return fmt.Errorf("%w: event %q reached wave %d (max %d)", ErrEventCycleDetected, item.event.Type, item.wave, b.maxWaveDepth)
		}
		processed++
		if processed > b.maxEvents {
			b.queue = b.queue[:0]
			b.currentWave = 0
			return fmt.Errorf("%w: processed %d events (max %d)", ErrEventFloodDetected, processed, b.maxEvents)
		}

		b.currentWave = item.wave
		for _, h := range b.handlers[item.event.Type] {
			if err := h(ctx, item.event); err != nil {
				b.queue = b.queue[:0]
				b.currentWave = 0
				return err
			}
		}
	}
	b.currentWave = 0
	return nil
}

// ChronicleEntry is a language-agnostic historical record with an optional 1-line causal headline.
type ChronicleEntry struct {
	Tick     Tick     `json:"tick"`
	Seq      uint64   `json:"seq"`
	ActorID  EntityID `json:"actor_id,omitempty"`
	Category string   `json:"category"` // "macro", "market", "career", "family", "event", "fx"
	Text     TextRef  `json:"text"`
	Cause    *TextRef `json:"cause,omitempty"`
}

// IsWorldNewsChronicle reports whether a chronicle category represents a global/macro
// world ticker entry subject to bounded retention (personal history is retained unbounded).
func IsWorldNewsChronicle(category string) bool {
	switch category {
	case "macro", "market", "fx", "world", "tech":
		return true
	default:
		return false
	}
}

// IsWorldNewsEntry reports whether a chronicle entry is global world ticker news
// (subject to bounded WorldNews retention and excluded from the personal Life Book).
func IsWorldNewsEntry(entry ChronicleEntry) bool {
	switch entry.Text.Key {
	case "modern.chron.biotech_therapy",
		"modern.chron.equity_trade",
		"modern.chron.bond_bought",
		"modern.chron.bond_sold",
		"modern.chron.bond_matured",
		"modern.chron.cd_opened",
		"modern.chron.cd_matured",
		"modern.chron.cd_redeemed_early",
		"modern.chron.offshore_yield",
		"modern.chron.angel_invested",
		"modern.chron.angel_exit_win",
		"modern.chron.angel_writeoff",
		"modern.chron.lp_committed",
		"modern.chron.lp_call_paid",
		"modern.chron.lp_call_shortfall",
		"modern.chron.lp_matured",
		"modern.chron.world_inflation_hit",
		"modern.chron.world_boom_hit",
		"modern.chron.world_recession_hit",
		"modern.chron.world_tech_tailwind",
		"modern.chron.world_tech_disrupt",
		"modern.chron.lobby_success",
		"modern.chron.lobby_failed":
		return false
	case "modern.chron.firm_bankrupt":
		return entry.Category != "business"
	case "modern.chron.election",
		"modern.chron.capital_controls",
		"modern.chron.policy_rate",
		"modern.chron.redenom",
		"modern.chron.tech_wave_phase",
		"modern.chron.country_promoted",
		"modern.chron.macro_shock_started",
		"modern.chron.macro_shock_ended",
		"modern.chron.sovereign_haircut",
		"modern.chron.world_disaster":
		return true
	}
	if strings.HasPrefix(entry.Text.Key, "modern.chron.civic_") {
		return false
	}
	return IsWorldNewsChronicle(entry.Category)
}
