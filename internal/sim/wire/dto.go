package wire

import (
	"strconv"

	"worldline/internal/kernel"
)

// MoneyDTO encodes fixed-point Amount as a decimal string to prevent JavaScript float64 >2^53 truncation.
type MoneyDTO struct {
	MinorUnits string            `json:"minor_units"`
	Resource   kernel.ResourceID `json:"resource"`
	Formatted  string            `json:"formatted"`
}

// NewMoneyDTO constructs a transport-safe MoneyDTO.
func NewMoneyDTO(a kernel.Amount, r kernel.ResourceID, symbol string) MoneyDTO {
	return MoneyDTO{
		MinorUnits: strconv.FormatInt(int64(a), 10),
		Resource:   r,
		Formatted:  kernel.FormatMoney(a, symbol),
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
	FromSeq             uint64          `json:"from_seq"`
	ToSeq               uint64          `json:"to_seq"`
	Tick                kernel.Tick     `json:"tick"`
	Date                string          `json:"date"`
	TicksExecuted       int64           `json:"ticks_executed"`
	PausedByInterrupt   bool            `json:"paused_by_interrupt"`
	PausedByMilestone   bool            `json:"paused_by_milestone,omitempty"`
	AutopilotEnabled    bool            `json:"autopilot_enabled,omitempty"`
	AutopilotPreset     string          `json:"autopilot_preset,omitempty"`
	AutopilotPausedNote string          `json:"autopilot_paused_note,omitempty"`
	PendingInterrupts   int             `json:"pending_interrupts"`
	NewChronicle        []LocalizedText `json:"new_chronicle,omitempty"`
	NetWorthUSD         MoneyDTO        `json:"net_worth_usd"`
	Health              float64         `json:"health"`
	Stress              float64         `json:"stress"`
}

// LocaleCatalogDTO exposes a language catalog snapshot to future Web/Godot clients.
type LocaleCatalogDTO struct {
	Lang       string            `json:"lang"`
	LocaleHash string            `json:"locale_hash"`
	Strings    map[string]string `json:"strings"`
}
