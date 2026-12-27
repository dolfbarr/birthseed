package wire

import (
	"strconv"

	"birthseed/internal/kernel"
)

// MoneyDTO encodes fixed-point Amount as a decimal string to prevent JavaScript float64 >2^53 truncation.
type MoneyDTO struct {
	MinorUnits string            `json:"minor_units"`
	Resource   kernel.ResourceID `json:"resource"`
	Symbol     string            `json:"symbol,omitempty"`
	Formatted  string            `json:"formatted"`
	Display    *MoneyDTO         `json:"display,omitempty"`
}

// NewMoneyDTO constructs a transport-safe MoneyDTO.
func NewMoneyDTO(a kernel.Amount, r kernel.ResourceID, symbol string) MoneyDTO {
	return MoneyDTO{
		MinorUnits: strconv.FormatInt(int64(a), 10),
		Resource:   r,
		Symbol:     symbol,
		Formatted:  kernel.FormatMoneyForCurrency(a, r, symbol),
	}
}

// LocalizedText pairs a language-agnostic key with server-rendered localized copy.
type LocalizedText struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

// DeltaLineDTO describes one projected or executed change for Action Preview modals and Delta Strips.
type DeltaLineDTO struct {
	Label  LocalizedText `json:"label"`
	Before string        `json:"before"`
	After  string        `json:"after"`
	Delta  string        `json:"delta"`
}

// OddsFactorDTO explains one additive term in a transparent decision odds breakdown.
type OddsFactorDTO struct {
	Source LocalizedText `json:"source"`
	Delta  float64       `json:"delta"`
}

// OddsBreakdownDTO presents the full transparent probability formula for stochastic commands.
type OddsBreakdownDTO struct {
	BaseRate      float64         `json:"base_rate"`
	FinalOdds     float64         `json:"final_odds"`
	Factors       []OddsFactorDTO `json:"factors,omitempty"`
	Deterministic bool            `json:"deterministic"`
}

// ActionAvailabilityStatus classifies live command availability evaluated strictly via Plan().
type ActionAvailabilityStatus string

const (
	ActionStatusReady       ActionAvailabilityStatus = "ready"
	ActionStatusAgeLocked   ActionAvailabilityStatus = "age_locked"
	ActionStatusNeedCash    ActionAvailabilityStatus = "need_cash"
	ActionStatusCooldown    ActionAvailabilityStatus = "cooldown"
	ActionStatusInProgress  ActionAvailabilityStatus = "in_progress"
	ActionStatusPrereq      ActionAvailabilityStatus = "prereq"
	ActionStatusCompleted   ActionAvailabilityStatus = "completed"
	ActionStatusSandboxOnly ActionAvailabilityStatus = "sandbox_only"
	ActionStatusBlocked     ActionAvailabilityStatus = "blocked"
)

// ActionPreviewDTO is the 3-part payload rendered by TUI/Web/Godot before confirming a command:
// (1) GuaranteedDeltas, (2) OddsBreakdown, (3) Success vs. Failure Outcomes.
type ActionPreviewDTO struct {
	CommandType      string                   `json:"command_type"`
	Valid            bool                     `json:"valid"`
	Status           ActionAvailabilityStatus `json:"status,omitempty"`
	BadgeText        string                   `json:"badge_text,omitempty"`
	CostText         string                   `json:"cost_text,omitempty"`
	RequiredMoney    *MoneyDTO                `json:"required_money,omitempty"`
	MinAge           int                      `json:"min_age,omitempty"`
	DurationMonths   int                      `json:"duration_months,omitempty"`
	ErrorText        string                   `json:"error_text,omitempty"`
	GuaranteedDeltas []DeltaLineDTO           `json:"guaranteed_deltas,omitempty"`
	Odds             *OddsBreakdownDTO        `json:"odds,omitempty"`
	RiskOdds         *OddsBreakdownDTO        `json:"risk_odds,omitempty"`
	OnSuccess        []DeltaLineDTO           `json:"on_success,omitempty"`
	OnFailure        []DeltaLineDTO           `json:"on_failure,omitempty"`
}

// TickDeltaDTO is a sequenced incremental update returned by Advance/Step for reactive clients.
// Clients detecting a gap (FromSeq != lastSeenSeq) trigger a full paginated resync.
type TickDeltaDTO struct {
	WireVersion         int                     `json:"wire_version,omitempty"`
	TimelineID          string                  `json:"timeline_id,omitempty"`
	ActiveActorID       EntityIDStr             `json:"active_actor_id,omitempty"`
	FromSeq             uint64                  `json:"from_seq"`
	ToSeq               uint64                  `json:"to_seq"`
	Tick                kernel.Tick             `json:"tick"`
	Date                string                  `json:"date"`
	TicksExecuted       int64                   `json:"ticks_executed"`
	PausedByInterrupt   bool                    `json:"paused_by_interrupt"`
	PausedByMilestone   bool                    `json:"paused_by_milestone,omitempty"`
	PausedReason        string                  `json:"paused_reason,omitempty"`
	Notice              *LocalizedText          `json:"notice,omitempty"`
	HeadInterrupt       *InterruptDTO           `json:"head_interrupt,omitempty"`
	OpportunitiesCount  int                     `json:"opportunities_count,omitempty"`
	AutopilotEnabled    bool                    `json:"autopilot_enabled,omitempty"`
	AutopilotPreset     string                  `json:"autopilot_preset,omitempty"`
	AutopilotPausedNote string                  `json:"autopilot_paused_note,omitempty"`
	PendingInterrupts   int                     `json:"pending_interrupts"`
	NewChronicle        []LocalizedText         `json:"new_chronicle,omitempty"`
	NewChronicleEntries []ChronicleEntryWireDTO `json:"new_chronicle_entries,omitempty"`
	NetWorthUSD         MoneyDTO                `json:"net_worth_usd"`
	CashLocal           *MoneyDTO               `json:"cash_local,omitempty"`
	AgeYears            int                     `json:"age_years,omitempty"`
	Alive               bool                    `json:"alive"`
	Health              float64                 `json:"health"`
	Stress              float64                 `json:"stress"`
}

// LocaleEntryDTO exposes full plural and morphological metadata for a single i18n entry.
type LocaleEntryDTO struct {
	Text   string            `json:"text,omitempty"`
	Forms  map[string]string `json:"forms,omitempty"`
	Gender string            `json:"gender,omitempty"`
	Prep   string            `json:"prep,omitempty"`
	Cases  map[string]string `json:"cases,omitempty"`
}

// LocaleCatalogDTO exposes a language catalog snapshot to future Web/Godot clients.
type LocaleCatalogDTO struct {
	Lang       string                    `json:"lang"`
	LocaleHash string                    `json:"locale_hash"`
	Strings    map[string]string         `json:"strings"`
	Entries    map[string]LocaleEntryDTO `json:"entries,omitempty"`
}

// LifeBookStatDeltaDTO pairs a chapter summary label with a formatted value.
type LifeBookStatDeltaDTO struct {
	Kind  string `json:"kind,omitempty"`
	Label string `json:"label"`
	Value string `json:"value"`
}

// LifeBookParagraphDTO represents a synthesized literary paragraph or quiet-years bridge inside a chapter.
type LifeBookParagraphDTO struct {
	Tick     kernel.Tick `json:"tick"`
	Date     string      `json:"date"`
	AgeYears int         `json:"age_years"`
	Text     string      `json:"text"`
	Tone     string      `json:"tone,omitempty"`
	IsBridge bool        `json:"is_bridge,omitempty"`
}

// LifeBookChapterDTO represents one titled chronological chapter of a character's Life Book.
type LifeBookChapterDTO struct {
	Number       int                    `json:"number"`
	Title        string                 `json:"title"`
	Archetype    string                 `json:"archetype"`
	StartTick    kernel.Tick            `json:"start_tick"`
	EndTick      kernel.Tick            `json:"end_tick"`
	StartYear    int                    `json:"start_year"`
	EndYear      int                    `json:"end_year"`
	StartAge     int                    `json:"start_age"`
	EndAge       int                    `json:"end_age"`
	City         string                 `json:"city,omitempty"`
	Generation   int                    `json:"generation,omitempty"`
	ActorName    string                 `json:"actor_name,omitempty"`
	IsPreHistory bool                   `json:"is_pre_history,omitempty"`
	Paragraphs   []LifeBookParagraphDTO `json:"paragraphs,omitempty"`
	Highlights   []LifeBookStatDeltaDTO `json:"highlights,omitempty"`
}

// LifeBookDTO is the transport-safe structured memoir payload served by sim to TUI/Web/Godot clients.
type LifeBookDTO struct {
	Title       string               `json:"title"`
	Subtitle    string               `json:"subtitle"`
	AuthorName  string               `json:"author_name"`
	Lang        string               `json:"lang"`
	Voice       string               `json:"voice"`
	Scope       string               `json:"scope,omitempty"`
	Generations int                  `json:"generations,omitempty"`
	StartYear   int                  `json:"start_year"`
	EndYear     int                  `json:"end_year"`
	FinalAge    int                  `json:"final_age"`
	Alive       bool                 `json:"alive"`
	Retired     bool                 `json:"retired"`
	Chapters    []LifeBookChapterDTO `json:"chapters,omitempty"`
	Epilogue    string               `json:"epilogue,omitempty"`
	TotalEvents int                  `json:"total_events"`
}
