package wire

import "birthseed/internal/kernel"

// StateCacheKey is a compact comparable key summarizing all observable simulation state
// dimensions that invalidate UI view-model caches without exposing kernel.WorldState pointers.
type StateCacheKey struct {
	Epoch            uint64
	CompSeq          uint64
	GraphRev         uint64
	Tick             kernel.Tick
	Cadence          kernel.TurnCadence
	ActorID          kernel.EntityID
	ActorAlive       bool
	Focus            kernel.FocusMode
	ChronLen         int
	ChronSeq         uint64
	IntrCount        int
	OppCount         int
	Storyteller      string
	PronounPolicy    string
	DisplayCurr      string
	Units            string
	IronmanMode      bool
	ScenarioID       string
	ScenarioStatus   string
	ScenarioMedal    string
	WorldOriginEpoch int
}

// ClientStateSummary exposes read-only scalar and bounded snapshot metadata for UI/remote clients
// without allowing direct access to kernel.WorldState, ComponentRegistry, or PackBundle.
type ClientStateSummary struct {
	HasState          bool
	Tick              kernel.Tick
	Cadence           kernel.TurnCadence
	Seed              uint64
	ActiveActorID     kernel.EntityID
	ActorAlive        bool
	IsSandboxMode     bool
	IronmanMode       bool
	ScenarioID        string
	ScenarioStatus    string
	ScenarioMedal     string
	WorldOriginEpoch  int
	Focus             kernel.FocusMode
	StorytellerPreset string
	PronounPolicy     string
	ActiveHealth      float64
	ActiveStress      float64
	ActiveAgeYears    int
	ChronSeqCounter   uint64
	MaxChronicle      int
	PendingInterrupts []kernel.PendingInterrupt
	Opportunities     []kernel.Opportunity
	USCPIIndex        float64
	PackOrder         []string
	PackSimHash       string
	FXRates           map[kernel.ResourceID]float64
}

// SectorOptionDTO describes one economy sector entry for UI pickers.
type SectorOptionDTO struct {
	ID         string  `json:"id"`
	NameKey    string  `json:"name_key"`
	Volatility float64 `json:"volatility"`
}

// BusinessSetupDefaultsDTO returns resolved business launch defaults computed inside sim.
type BusinessSetupDefaultsDTO struct {
	SnappedSectorID          string        `json:"snapped_sector_id"`
	DefaultSeedCapital       kernel.Amount `json:"default_seed_capital"`
	ActivePracticeLicenseTag string        `json:"active_practice_license_tag"`
}

// PartnerRelocatePreviewDTO summarizes living-partner status and estimated relocation odds.
type PartnerRelocatePreviewDTO struct {
	HasLivingPartner bool    `json:"has_living_partner"`
	RelocateOdds     float64 `json:"relocate_odds"`
}

// JournalChronicleEntryDTO holds one localized personal chronicle row around a selected journal tick.
type JournalChronicleEntryDTO struct {
	Tick     kernel.Tick `json:"tick"`
	Date     string      `json:"date"`
	Category string      `json:"category"`
	Text     string      `json:"text"`
}
