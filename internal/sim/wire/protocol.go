package wire

import (
	"encoding/json"

	"birthseed/internal/kernel"
)

// WireVersion is the schema version negotiated during session.hello.
const WireVersion = 1

// JSON-RPC 2.0 standard and Birthseed domain error codes.
const (
	CodeParseError        = -32700
	CodeInvalidRequest    = -32600
	CodeMethodNotFound    = -32601
	CodeInvalidParams     = -32602
	CodeInternalError     = -32603
	CodeSimBlocked        = -32001
	CodeSeqMismatch       = -32002
	CodeIronmanForbidden  = -32003
	CodePackHashMismatch  = -32004
	CodeInterruptPending  = -32005
	CodeTimelineNotFound  = -32006
	CodeNotAuthenticated  = -32007
	CodeInvalidInput      = -32008
	CodeConflict          = -32009
	CodePersistenceFailed = -32010
)

// RPCRequest is a JSON-RPC 2.0 request frame.
type RPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// RPCError is a JSON-RPC 2.0 structured error payload.
type RPCError struct {
	Code     int             `json:"code"`
	Message  string          `json:"message"`
	ErrorKey string          `json:"error_key,omitempty"`
	Data     json.RawMessage `json:"data,omitempty"`
}

// RPCResponse is a JSON-RPC 2.0 response frame.
type RPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// RPCNotification is a server-initiated JSON-RPC 2.0 push frame (no ID).
type RPCNotification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

// SessionHelloDTO is returned by session.hello for version and capability handshake.
type SessionHelloDTO struct {
	WireVersion       int               `json:"wire_version"`
	SimVersion        string            `json:"sim_version"`
	PackOrder         []string          `json:"pack_order"`
	PackSimHash       string            `json:"pack_sim_hash"`
	LocaleHash        string            `json:"locale_hash"`
	Languages         []string          `json:"languages"`
	DisplayCurrencies []string          `json:"display_currencies,omitempty"`
	ReserveCurrency   kernel.ResourceID `json:"reserve_currency"`
	ActiveTimelineID  string            `json:"active_timeline_id,omitempty"`
	HeadSeq           uint64            `json:"head_seq"`
	HeadTick          kernel.Tick       `json:"head_tick"`
	Prefs             SessionPrefsDTO   `json:"prefs"`
	Capabilities      []string          `json:"capabilities"`
}

// AutopilotMilestonesDTO mirrors config.AutopilotMilestones over JSON-RPC.
type AutopilotMilestonesDTO struct {
	MarriageOrProposal      bool `json:"marriage_or_proposal"`
	ChildBirthOrAdoption    bool `json:"child_birth_or_adoption"`
	UniversityGraduation    bool `json:"university_graduation"`
	LayoffOrTermination     bool `json:"layoff_or_termination"`
	ArrestIndictmentAudit   bool `json:"arrest_indictment_audit"`
	InternationalRelocation bool `json:"international_relocation"`
	ChronicIllnessOrCrisis  bool `json:"chronic_illness_or_crisis"`
	DeathOrHeirSelection    bool `json:"death_or_heir_selection"`
}

// SessionPrefsDTO mirrors user presentation preferences negotiated for the session.
type SessionPrefsDTO struct {
	Lang                      string                  `json:"lang"`
	DisplayCurrency           string                  `json:"display_currency"`
	DisplayPriceBasis         string                  `json:"display_price_basis,omitempty"` // "nominal" | "real_2026"
	Units                     string                  `json:"units"`
	Theme                     string                  `json:"theme,omitempty"`
	ContentFilter             string                  `json:"content_filter,omitempty"`
	LeaveOutFrighteningScenes *bool                   `json:"leave_out_frightening_scenes,omitempty"`
	PauseAndReflect           *bool                   `json:"pause_and_reflect,omitempty"`
	HideDecisionCardsAuto     *bool                   `json:"hide_decision_cards_auto,omitempty"`
	DefaultPlaySpeed          int                     `json:"default_play_speed,omitempty"`
	BreakReminderMinutes      int                     `json:"break_reminder_minutes,omitempty"`
	FontScale                 int                     `json:"font_scale,omitempty"`
	TutorialCompleted         *bool                   `json:"tutorial_completed,omitempty"`
	TutorialHintsEnabled      *bool                   `json:"tutorial_hints_enabled,omitempty"`
	AudioEnabled              *bool                   `json:"audio_enabled,omitempty"`
	MasterVolume              *int                    `json:"master_volume,omitempty"`
	MusicVolume               *int                    `json:"music_volume,omitempty"`
	SFXVolume                 *int                    `json:"sfx_volume,omitempty"`
	AutoInvestMode            string                  `json:"auto_invest_mode,omitempty"`
	AutoInvestBasis           string                  `json:"auto_invest_basis,omitempty"`
	AutoInvestPct             int                     `json:"auto_invest_pct,omitempty"`
	AutoInvestReserveMonths   int                     `json:"auto_invest_reserve_months,omitempty"`
	DefaultCadence            string                  `json:"default_cadence,omitempty"`
	StorytellerPreset         string                  `json:"storyteller_preset,omitempty"`
	DefaultBirthRegion        string                  `json:"default_birth_region,omitempty"`
	ProMarketsMode            *bool                   `json:"pro_markets_mode,omitempty"`
	AutopilotDefault          *bool                   `json:"autopilot_default,omitempty"`
	AutopilotPreset           string                  `json:"autopilot_preset,omitempty"`
	AutopilotMilestoneMode    string                  `json:"autopilot_milestone_mode,omitempty"`
	AutopilotMilestones       *AutopilotMilestonesDTO `json:"autopilot_milestones,omitempty"`
	PronounPolicy             string                  `json:"pronoun_policy,omitempty"`
}

// CommandEnvelopeDTO carries a transport-safe player mutation request with optimistic locking & idempotency.
type CommandEnvelopeDTO struct {
	TimelineID     string          `json:"timeline_id,omitempty"`
	IdempotencyKey string          `json:"idempotency_key,omitempty"`
	ExpectedSeq    *uint64         `json:"expected_seq,omitempty"`
	Type           string          `json:"type"`
	Payload        json.RawMessage `json:"payload,omitempty"`
}

// CommandReceiptDTO reports the committed outcome of sim.apply.
type CommandReceiptDTO struct {
	TimelineID    string             `json:"timeline_id"`
	Applied       bool               `json:"applied"`
	Deduplicated  bool               `json:"deduplicated,omitempty"`
	NewSeq        uint64             `json:"new_seq"`
	Tick          kernel.Tick        `json:"tick"`
	Date          string             `json:"date"`
	CommandType   string             `json:"command_type"`
	Outcome       string             `json:"outcome,omitempty"`
	Notice        *LocalizedText     `json:"notice,omitempty"`
	Delta         *TickDeltaDTO      `json:"delta,omitempty"`
	PreviewError  string             `json:"preview_error,omitempty"`
	ErrorCode     string             `json:"error_code,omitempty"`
	AppliedDeltas []DeltaLineDTO     `json:"applied_deltas,omitempty"`
	HeadInterrupt *InterruptDTO      `json:"head_interrupt,omitempty"`
	Overview      *WorkstationBundle `json:"overview,omitempty"`
}

// AdvanceRequestDTO requests advancing the simulation by ticks or current cadence.
type AdvanceRequestDTO struct {
	TimelineID     string  `json:"timeline_id,omitempty"`
	IdempotencyKey string  `json:"idempotency_key,omitempty"`
	ExpectedSeq    *uint64 `json:"expected_seq,omitempty"`
	Ticks          int64   `json:"ticks,omitempty"`
	Cadence        string  `json:"cadence,omitempty"`
}

// ResyncBundleDTO is returned by sim.resync when a client detects a sequence gap or reconnects.
type ResyncBundleDTO struct {
	WireVersion int                `json:"wire_version"`
	TimelineID  string             `json:"timeline_id"`
	HeadSeq     uint64             `json:"head_seq"`
	HeadTick    kernel.Tick        `json:"head_tick"`
	Date        string             `json:"date"`
	PackSimHash string             `json:"pack_sim_hash"`
	LocaleHash  string             `json:"locale_hash"`
	Workstation *WorkstationBundle `json:"workstation"`
}
