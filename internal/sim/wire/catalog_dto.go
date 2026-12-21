package wire

import "birthseed/internal/kernel"

// CommandFieldSchemaDTO describes one parameter accepted in a command payload.
type CommandFieldSchemaDTO struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"` // "string" | "int" | "float" | "bool" | "money_minor" | "entity_id"
	Required    bool     `json:"required,omitempty"`
	Enum        []string `json:"enum,omitempty"`
	Default     string   `json:"default,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Description string   `json:"description,omitempty"`
}

// CommandSchemaDTO describes one registered two-phase player command for dynamic GUI forms.
type CommandSchemaDTO struct {
	Type     string                  `json:"type"`
	Title    string                  `json:"title,omitempty"`
	Category string                  `json:"category"`
	Fields   []CommandFieldSchemaDTO `json:"fields,omitempty"`
}

// CommandCatalogDTO lists all registered commands on the active engine.
type CommandCatalogDTO struct {
	WireVersion int                `json:"wire_version"`
	Commands    []CommandSchemaDTO `json:"commands"`
}

// TimelineMetaDTO is the transport-safe timeline branch descriptor.
type TimelineMetaDTO struct {
	ID               string      `json:"id"`
	Name             string      `json:"name"`
	ParentID         string      `json:"parent_id,omitempty"`
	ForkTick         kernel.Tick `json:"fork_tick"`
	ForkSeq          uint64      `json:"fork_seq"`
	Seed             string      `json:"seed"`
	PackSimHash      string      `json:"pack_sim_hash"`
	Packs            []string    `json:"packs"`
	HeadTick         kernel.Tick `json:"head_tick"`
	HeadSeq          uint64      `json:"head_seq"`
	CreatedAt        int64       `json:"created_at"`
	IsIronman        bool        `json:"is_ironman,omitempty"`
	ScenarioID       string      `json:"scenario_id,omitempty"`
	QuickStartPreset string      `json:"quick_start_preset,omitempty"`
	WorldEpochYear   int         `json:"world_epoch_year,omitempty"`
}

// LaunchOptionsDTO configures timeline.create over JSON-RPC without raw kernel.Amount.
type LaunchOptionsDTO struct {
	Mode                string  `json:"mode,omitempty"`
	BirthRegion         string  `json:"birth_region,omitempty"`
	StartingAge         int     `json:"starting_age,omitempty"`
	CountryISO3         string  `json:"country_iso3,omitempty"`
	CityDefID           string  `json:"city_def_id,omitempty"`
	StartingCashMinor   string  `json:"starting_cash_minor,omitempty"`
	StartingEducation   float64 `json:"starting_education,omitempty"`
	FamilyWealthClass   string  `json:"family_wealth_class,omitempty"`
	BiologicalSex       string  `json:"biological_sex,omitempty"`
	GenderIdentity      string  `json:"gender_identity,omitempty"`
	RomanticOrientation string  `json:"romantic_orientation,omitempty"`
	StorytellerPreset   string  `json:"storyteller_preset,omitempty"`
	QuickStartPreset    string  `json:"quick_start_preset,omitempty"`
	BirthEra            string  `json:"birth_era,omitempty"`
	ScenarioID          string  `json:"scenario_id,omitempty"`
	Ironman             bool    `json:"ironman,omitempty"`
}

// TimelineCreateRequestDTO creates and activates a new timeline branch.
type TimelineCreateRequestDTO struct {
	ID      string           `json:"id,omitempty"`
	Name    string           `json:"name,omitempty"`
	Seed    string           `json:"seed,omitempty"`
	Cadence string           `json:"cadence,omitempty"`
	Launch  LaunchOptionsDTO `json:"launch,omitempty"`
}

// TimelineForkRequestDTO forks an existing timeline at its current head or specified tick.
type TimelineForkRequestDTO struct {
	ParentID string `json:"parent_id,omitempty"`
	ChildID  string `json:"child_id,omitempty"`
	Name     string `json:"name,omitempty"`
}

// TimelineMetricDiffDTO compares one scalar metric between two timeline branches.
type TimelineMetricDiffDTO struct {
	Metric  string  `json:"metric"`
	ValueA  float64 `json:"value_a"`
	ValueB  float64 `json:"value_b"`
	DeltaBA float64 `json:"delta_ba"`
}

// TimelineDiffWireDTO is the transport-safe branch comparison summary.
type TimelineDiffWireDTO struct {
	BranchAID  string                  `json:"branch_a_id"`
	BranchBID  string                  `json:"branch_b_id"`
	LCABranch  string                  `json:"lca_branch"`
	LCATick    kernel.Tick             `json:"lca_tick"`
	CommonTick kernel.Tick             `json:"common_tick"`
	Metrics    []TimelineMetricDiffDTO `json:"metrics,omitempty"`
}

// ExportBiographyRequestDTO configures export.biography.
type ExportBiographyRequestDTO struct {
	Lang   string `json:"lang,omitempty"`
	Format string `json:"format,omitempty"` // "markdown" | "json"
	Scope  string `json:"scope,omitempty"`  // "actor" | "dynasty"
	Voice  string `json:"voice,omitempty"`  // "auto" | "literary" | "chronicle"
}

// ExportBiographyResultDTO returns the rendered biography text or structured memoir.
type ExportBiographyResultDTO struct {
	Format   string       `json:"format"`
	Lang     string       `json:"lang"`
	Markdown string       `json:"markdown,omitempty"`
	Book     *LifeBookDTO `json:"book,omitempty"`
}
