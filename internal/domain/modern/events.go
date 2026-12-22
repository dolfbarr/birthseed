package modern

import "birthseed/internal/kernel"

// Canonical domain event type constants emitted over kernel.EventBus.
const (
	EventPolicyRateChanged       = "modern:policy_rate_changed"
	EventSanctionsImposed        = "modern:sanctions_imposed"
	EventSanctionsLifted         = "modern:sanctions_lifted"
	EventCurrencyRedenominated   = "modern:currency_redenominated"
	EventFirmBankrupt            = "modern:firm_bankrupt"
	EventContractDefault         = "modern:contract_default"
	EventEntityBankrupt          = "modern:entity_bankrupt"
	EventJobLost                 = "modern:job_lost"
	EventTaxAudit                = "modern:tax_audit"
	EventRivalReaction           = "modern:rival_reaction"
	EventPersonDied              = "modern:person_died"
	EventContractPaidOff         = "modern:contract_paid_off"
	EventReliefShock             = "modern:relief_shock"
	EventMacroShockStarted       = "modern:macro_shock_started"
	EventSovereignHaircut        = "modern:sovereign_haircut"
	EventSecretExposed           = "modern:secret_exposed"
	EventSecretBlackmailDemanded = "modern:secret_blackmail_demanded"
	EventTradeSecretStolen       = "modern:trade_secret_stolen"
	EventMoodletTriggered        = "modern:moodlet_triggered"
)

type MacroShockStartedPayload struct {
	ShockID           string            `json:"shock_id"`
	Kind              string            `json:"kind"`
	Severity          float64           `json:"severity"`
	EndTick           kernel.Tick       `json:"end_tick"`
	AffectedCountries []kernel.EntityID `json:"affected_countries,omitempty"`
}

type SovereignHaircutPayload struct {
	CountryID   kernel.EntityID `json:"country_id"`
	HaircutFrac float64         `json:"haircut_frac"`
	Moratorium  int             `json:"moratorium_months"`
}

type PolicyRateChangedPayload struct {
	CountryID kernel.EntityID `json:"country_id"`
	OldRate   float64         `json:"old_rate"`
	NewRate   float64         `json:"new_rate"`
}

type SanctionsImposedPayload struct {
	FromCountryID kernel.EntityID `json:"from_country_id"`
	ToCountryID   kernel.EntityID `json:"to_country_id"`
	Severity      float64         `json:"severity"`
}

type SanctionsLiftedPayload struct {
	FromCountryID kernel.EntityID `json:"from_country_id"`
	ToCountryID   kernel.EntityID `json:"to_country_id"`
}

type CurrencyRedenominatedPayload struct {
	Currency kernel.ResourceID `json:"currency"`
	Factor   int64             `json:"factor"`
	Epoch    int               `json:"epoch"`
}

type FirmBankruptPayload struct {
	FirmID   kernel.EntityID `json:"firm_id"`
	CityID   kernel.EntityID `json:"city_id"`
	SectorID string          `json:"sector_id"`
}

type ContractDefaultPayload struct {
	ContractID   kernel.ContractID `json:"contract_id"`
	PayerID      kernel.EntityID   `json:"payer_id"`
	PayeeID      kernel.EntityID   `json:"payee_id"`
	Kind         string            `json:"kind"`
	MissedStreak int               `json:"missed_streak"`
	Foreclosed   bool              `json:"foreclosed"`
}

type EntityBankruptPayload struct {
	PersonID  kernel.EntityID `json:"person_id"`
	UntilTick kernel.Tick     `json:"until_tick"`
}

type JobLostPayload struct {
	PersonID kernel.EntityID `json:"person_id"`
	FirmID   kernel.EntityID `json:"firm_id"`
}

type TaxAuditPayload struct {
	PersonID   kernel.EntityID   `json:"person_id"`
	CountryID  kernel.EntityID   `json:"country_id"`
	Currency   kernel.ResourceID `json:"currency"`
	PenaltyAmt kernel.Amount     `json:"penalty_amt"`
}

type RivalReactionPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
	CityID     kernel.EntityID `json:"city_id"`
	SectorID   string          `json:"sector_id"`
	Reaction   string          `json:"reaction"` // "price_war", "talent_poach", "lobby_regulation"
}

// PersonDiedPayload is emitted whenever a KindPerson transitions Alive: true -> false.
type PersonDiedPayload struct {
	PersonID      kernel.EntityID `json:"person_id"`
	AgeYears      int             `json:"age_years"`
	DeathCauseKey string          `json:"death_cause_key"`
}

// ContractPaidOffPayload is emitted when an outflow debt contract settles cleanly without default.
type ContractPaidOffPayload struct {
	ContractID kernel.ContractID `json:"contract_id"`
	PayerID    kernel.EntityID   `json:"payer_id"`
	PayeeID    kernel.EntityID   `json:"payee_id,omitempty"`
	Kind       string            `json:"kind"`
	Resource   kernel.ResourceID `json:"resource"`
}

// MoodletTriggeredPayload transmits cross-system situational micro-moodlets without direct sibling imports (v2.23.0 O2).
type MoodletTriggeredPayload struct {
	PersonID       kernel.EntityID `json:"person_id"`
	Kind           string          `json:"kind"`
	Valence        int8            `json:"valence"`
	StressNudge    float64         `json:"stress_nudge"`
	HealthNudge    float64         `json:"health_nudge,omitempty"`
	DurationMonths int             `json:"duration_months"`
}

// ReliefShockPayload transmits cross-system stress-relief events without direct package imports.
type ReliefShockPayload struct {
	PersonID kernel.EntityID  `json:"person_id"`
	Key      string           `json:"key,omitempty"`
	Tier     int              `json:"tier,omitempty"`
	Shock    ReliefEventShock `json:"shock"`
}

// SecretExposedPayload is emitted when a concealed SecretRecord is exposed publicly or to regulators.
type SecretExposedPayload struct {
	SecretID         string          `json:"secret_id"`
	SubjectID        kernel.EntityID `json:"subject_id"`
	RelatedEntityID  kernel.EntityID `json:"related_entity_id,omitempty"`
	Category         string          `json:"category"`
	Kind             string          `json:"kind"`
	Severity         float64         `json:"severity"`
	EvidenceStrength float64         `json:"evidence_strength"`
	ExposureChannel  string          `json:"exposure_channel"`
	Preemptive       bool            `json:"preemptive,omitempty"`
	StatuteExpired   bool            `json:"statute_expired,omitempty"`
	CountryISO3      string          `json:"country_iso3,omitempty"`
	IllicitAmountUSD kernel.Amount   `json:"illicit_amount_usd,omitempty"`
	ExposedByID      kernel.EntityID `json:"exposed_by_id,omitempty"`
}

// SecretBlackmailPayload is emitted when a hostile holder issues a leverage demand on a secret.
type SecretBlackmailPayload struct {
	SecretID          string            `json:"secret_id"`
	SubjectID         kernel.EntityID   `json:"subject_id"`
	DemanderID        kernel.EntityID   `json:"demander_id"`
	DemandAmountLocal kernel.Amount     `json:"demand_amount_local"`
	Currency          kernel.ResourceID `json:"currency"`
}

// TradeSecretStolenPayload transmits corporate trade-secret theft outcomes to internal/systems/business.
type TradeSecretStolenPayload struct {
	SecretID          string          `json:"secret_id"`
	ThiefBusinessID   kernel.EntityID `json:"thief_business_id"`
	VictimFirmID      kernel.EntityID `json:"victim_firm_id"`
	SectorID          string          `json:"sector_id,omitempty"`
	ProductivityDelta float64         `json:"productivity_delta"`
	ExpiresTick       kernel.Tick     `json:"expires_tick"`
}
