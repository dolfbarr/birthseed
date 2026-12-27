package wire

import "birthseed/internal/kernel"

// CommandFieldSchemaDTO describes one parameter accepted in a command payload.
type CommandFieldSchemaDTO struct {
	Name        string                  `json:"name"`
	Title       string                  `json:"title,omitempty"`
	Type        string                  `json:"type"` // "string" | "int" | "float" | "bool" | "money_minor" | "entity_id" | "object"
	Required    bool                    `json:"required,omitempty"`
	Enum        []string                `json:"enum,omitempty"`
	EnumInts    []int                   `json:"enum_ints,omitempty"`
	Properties  []CommandFieldSchemaDTO `json:"properties,omitempty"`
	Default     string                  `json:"default,omitempty"`
	Placeholder string                  `json:"placeholder,omitempty"`
	Description string                  `json:"description,omitempty"`
}

// CommandSchemaDTO describes one registered two-phase player command for dynamic GUI forms.
type CommandSchemaDTO struct {
	Type          string                   `json:"type"`
	Title         string                   `json:"title,omitempty"`
	Category      string                   `json:"category"`
	CategoryLabel string                   `json:"category_label,omitempty"`
	Description   string                   `json:"description,omitempty"`
	Available     bool                     `json:"available"`
	Status        ActionAvailabilityStatus `json:"status,omitempty"`
	LockReason    string                   `json:"lock_reason,omitempty"`
	MinAge        int                      `json:"min_age,omitempty"`
	Fields        []CommandFieldSchemaDTO  `json:"fields,omitempty"`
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
	CharacterName    string      `json:"character_name,omitempty"`
	AgeYears         int         `json:"age_years,omitempty"`
	Year             int         `json:"year,omitempty"`
	Month            int         `json:"month,omitempty"`
	City             string      `json:"city,omitempty"`
	Country          string      `json:"country,omitempty"`
	Role             string      `json:"role,omitempty"`
	NetWorthDisplay  string      `json:"net_worth_display,omitempty"`
	Generation       int         `json:"generation,omitempty"`
	SaveKind         string      `json:"save_kind,omitempty"`
	UpdatedAt        int64       `json:"updated_at,omitempty"`
}

// LaunchOptionsDTO configures timeline.create over JSON-RPC without raw kernel.Amount.
type LaunchOptionsDTO struct {
	Mode                          string  `json:"mode,omitempty"`
	BirthRegion                   string  `json:"birth_region,omitempty"`
	StartingAge                   int     `json:"starting_age,omitempty"`
	CountryISO3                   string  `json:"country_iso3,omitempty"`
	CityDefID                     string  `json:"city_def_id,omitempty"`
	StartingCashMinor             string  `json:"starting_cash_minor,omitempty"`
	StartingEducation             float64 `json:"starting_education,omitempty"`
	FamilyWealthClass             string  `json:"family_wealth_class,omitempty"`
	BiologicalSex                 string  `json:"biological_sex,omitempty"`
	GenderIdentity                string  `json:"gender_identity,omitempty"`
	RomanticOrientation           string  `json:"romantic_orientation,omitempty"`
	EthnicityOverride             string  `json:"ethnicity_override,omitempty"`
	SecondaryEthnicityOverride    string  `json:"secondary_ethnicity_override,omitempty"`
	ReligionOverride              string  `json:"religion_override,omitempty"`
	ReligiosityOverride           string  `json:"religiosity_override,omitempty"`
	StorytellerPreset             string  `json:"storyteller_preset,omitempty"`
	QuickStartPreset              string  `json:"quick_start_preset,omitempty"`
	BirthEra                      string  `json:"birth_era,omitempty"`
	ScenarioID                    string  `json:"scenario_id,omitempty"`
	Ironman                       bool    `json:"ironman,omitempty"`
	CustomGivenEN                 string  `json:"custom_given_en,omitempty"`
	CustomGivenRU                 string  `json:"custom_given_ru,omitempty"`
	CustomPatronymicEN            string  `json:"custom_patronymic_en,omitempty"`
	CustomPatronymicRU            string  `json:"custom_patronymic_ru,omitempty"`
	CustomSurname1EN              string  `json:"custom_surname1_en,omitempty"`
	CustomSurname1RU              string  `json:"custom_surname1_ru,omitempty"`
	CustomSurname2EN              string  `json:"custom_surname2_en,omitempty"`
	CustomSurname2RU              string  `json:"custom_surname2_ru,omitempty"`
	BirthMonth                    int     `json:"birth_month,omitempty"`
	FamilyStructure               string  `json:"family_structure,omitempty"`
	MultipleBirthMode             string  `json:"multiple_birth_mode,omitempty"`
	SocialStratumOverride         string  `json:"social_stratum_override,omitempty"`
	TraditionalLivelihoodOverride string  `json:"traditional_livelihood_override,omitempty"`
	BirthRegisteredOverride       string  `json:"birth_registered_override,omitempty"`
	BankingTierOverride           string  `json:"banking_tier_override,omitempty"`
	DisabilityOverride            string  `json:"disability_override,omitempty"`
	StudioMode                    string  `json:"studio_mode,omitempty"`
	InnateIntellect               int     `json:"innate_intellect,omitempty"`
	InnatePhysique                int     `json:"innate_physique,omitempty"`
	InnateCharisma                int     `json:"innate_charisma,omitempty"`
	InnateWillpower               int     `json:"innate_willpower,omitempty"`
	InnateLuck                    int     `json:"innate_luck,omitempty"`
}

// NamePoolRequestDTO queries culturally authentic given names, surnames, and live EN/RU inflected preview (v2.16.0).
type NamePoolRequestDTO struct {
	Lang              string  `json:"lang,omitempty"`
	ISO3              string  `json:"iso3"`
	CityDefID         string  `json:"city_def_id,omitempty"`
	EthnicityID       string  `json:"ethnicity_id,omitempty"`
	ReligionID        string  `json:"religion_id,omitempty"`
	BiologicalSex     string  `json:"biological_sex,omitempty"`
	BirthEra          string  `json:"birth_era,omitempty"`
	Query             string  `json:"query,omitempty"`
	Limit             int     `json:"limit,omitempty"`
	Seed              SeedStr `json:"seed,omitempty"`
	PreviewGivenEN    string  `json:"preview_given_en,omitempty"`
	PreviewGivenRU    string  `json:"preview_given_ru,omitempty"`
	PreviewPatronymEN string  `json:"preview_patronym_en,omitempty"`
	PreviewPatronymRU string  `json:"preview_patronym_ru,omitempty"`
	PreviewSurname1EN string  `json:"preview_surname1_en,omitempty"`
	PreviewSurname1RU string  `json:"preview_surname1_ru,omitempty"`
	PreviewSurname2EN string  `json:"preview_surname2_en,omitempty"`
	PreviewSurname2RU string  `json:"preview_surname2_ru,omitempty"`
	PreviewFatherEN   string  `json:"preview_father_en,omitempty"`
	PreviewFatherRU   string  `json:"preview_father_ru,omitempty"`
	Married           bool    `json:"married,omitempty"`
}

// NamePoolEntryDTO is one localized name candidate returned by query.name_pool.
type NamePoolEntryDTO struct {
	ID     string `json:"id,omitempty"`
	EN     string `json:"en"`
	RU     string `json:"ru"`
	Weight uint32 `json:"weight,omitempty"`
}

// NamePoolResponseDTO returns resolved naming pool metadata, era-weighted candidates, and live inflected preview.
type NamePoolResponseDTO struct {
	PoolID            string             `json:"pool_id"`
	DeclensionClass   string             `json:"declension_class"`
	DisplayOrder      string             `json:"display_order"`
	DualSurname       string             `json:"dual_surname,omitempty"`
	PatronymicStyle   string             `json:"patronymic_style,omitempty"`
	WifeRetains       bool               `json:"wife_retains,omitempty"`
	GivenNames        []NamePoolEntryDTO `json:"given_names"`
	Surnames          []NamePoolEntryDTO `json:"surnames"`
	Ethnicities       []NamePoolEntryDTO `json:"ethnicities,omitempty"`
	PreviewFullNameEN string             `json:"preview_full_name_en,omitempty"`
	PreviewFullNameRU string             `json:"preview_full_name_ru,omitempty"`
	PreviewSurname1EN string             `json:"preview_surname1_en,omitempty"`
	PreviewSurname1RU string             `json:"preview_surname1_ru,omitempty"`
	PreviewPatronymEN string             `json:"preview_patronym_en,omitempty"`
	PreviewPatronymRU string             `json:"preview_patronym_ru,omitempty"`
	RolledGivenEN     string             `json:"rolled_given_en,omitempty"`
	RolledGivenRU     string             `json:"rolled_given_ru,omitempty"`
	RolledSurname1EN  string             `json:"rolled_surname1_en,omitempty"`
	RolledSurname1RU  string             `json:"rolled_surname1_ru,omitempty"`
	RolledSurname2EN  string             `json:"rolled_surname2_en,omitempty"`
	RolledSurname2RU  string             `json:"rolled_surname2_ru,omitempty"`
	RolledPatronymEN  string             `json:"rolled_patronym_en,omitempty"`
	RolledPatronymRU  string             `json:"rolled_patronym_ru,omitempty"`
}

// WildcardRollRequestDTO asks for a 1-click fun premise custom character configuration (v2.16.0).
type WildcardRollRequestDTO struct {
	Lang string  `json:"lang,omitempty"`
	Seed SeedStr `json:"seed,omitempty"`
}

// WildcardRollResponseDTO returns a complete fun custom birth premise ready to populate Custom Birth Studio.
type WildcardRollResponseDTO struct {
	Seed       SeedStr          `json:"seed"`
	PremiseEN  string           `json:"premise_en"`
	PremiseRU  string           `json:"premise_ru"`
	FullNameEN string           `json:"full_name_en"`
	FullNameRU string           `json:"full_name_ru"`
	Launch     LaunchOptionsDTO `json:"launch"`
}

// CharacterPresetDTO stores one named local Custom Birth Studio character build preset in config.yaml.
type CharacterPresetDTO struct {
	ID        string           `json:"id"`
	Name      string           `json:"name"`
	UpdatedAt int64            `json:"updated_at,omitempty"`
	Launch    LaunchOptionsDTO `json:"launch"`
}

// PresetsListDTO is returned by presets.list / presets.save / presets.delete.
type PresetsListDTO struct {
	Presets []CharacterPresetDTO `json:"presets"`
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
