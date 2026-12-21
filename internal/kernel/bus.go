package kernel

import (
	"errors"
	"fmt"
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
	defer func() {
		clear(b.queue)
		b.queue = b.queue[:0]
		b.currentWave = 0
	}()
	processed := 0
	for head := 0; head < len(b.queue); head++ {
		item := b.queue[head]

		if item.wave > b.maxWaveDepth {
			return fmt.Errorf("%w: event %q reached wave %d (max %d)", ErrEventCycleDetected, item.event.Type, item.wave, b.maxWaveDepth)
		}
		processed++
		if processed > b.maxEvents {
			return fmt.Errorf("%w: processed %d events (max %d)", ErrEventFloodDetected, processed, b.maxEvents)
		}

		b.currentWave = item.wave
		for _, h := range b.handlers[item.event.Type] {
			if err := h(ctx, item.event); err != nil {
				return err
			}
		}
	}
	return nil
}

// ChronicleEntry is a language-agnostic historical record with an optional 1-line causal headline.
type ChronicleEntry struct {
	Tick      Tick     `json:"tick"`
	Seq       uint64   `json:"seq"`
	ActorID   EntityID `json:"actor_id,omitempty"`
	Category  string   `json:"category"` // "macro", "market", "career", "family", "event", "fx"
	WorldNews bool     `json:"world_news,omitempty"`
	Text      TextRef  `json:"text"`
	Cause     *TextRef `json:"cause,omitempty"`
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
// Explicit WorldNews=true always classifies as world news; entries with ActorID == 0
// fall back to category classification for kernel-level/legacy records.
func IsWorldNewsEntry(entry ChronicleEntry) bool {
	if entry.WorldNews {
		return true
	}
	return entry.ActorID == 0 && IsWorldNewsChronicle(entry.Category)
}
