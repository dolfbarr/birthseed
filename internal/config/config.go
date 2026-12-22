package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// MaxConfigBytes bounds user config.yaml reads (1 MiB).
const MaxConfigBytes = 1 << 20

// CurrentSchemaVersion identifies the persisted config.yaml schema format.
const CurrentSchemaVersion = 2

// LoadStatus classifies the outcome of loading config.yaml from disk.
type LoadStatus int

const (
	LoadOK LoadStatus = iota
	LoadMissing
	LoadCorrupt
	LoadNewerSchema
)

const configFileHeader = "# Birthseed persistent user settings (edit via [F2] Settings or directly).\n"

// Canonical AutoInvest mode and calculation basis constants.
const (
	AutoInvestModeOff      = "off"
	AutoInvestModeBonds    = "bonds"
	AutoInvestModeIndex    = "index"
	AutoInvestModeTech     = "tech"
	AutoInvestModeBalanced = "balanced_50_50"

	AutoInvestBasisNetIncome   = "net_income"
	AutoInvestBasisCashSurplus = "cash_surplus"
)

// AutopilotMilestones stores default life-beat pause checkboxes persisted in config.yaml.
type AutopilotMilestones struct {
	MarriageOrProposal      bool `yaml:"marriage_or_proposal"`
	ChildBirthOrAdoption    bool `yaml:"child_birth_or_adoption"`
	UniversityGraduation    bool `yaml:"university_graduation"`
	LayoffOrTermination     bool `yaml:"layoff_or_termination"`
	ArrestIndictmentAudit   bool `yaml:"arrest_indictment_audit"`
	InternationalRelocation bool `yaml:"international_relocation"`
	ChronicIllnessOrCrisis  bool `yaml:"chronic_illness_or_crisis"`
	DeathOrHeirSelection    bool `yaml:"death_or_heir_selection"`
}

// CharacterBuildPreset stores a named Custom Birth Studio character build saved locally in config.yaml (v2.16.0).
type CharacterBuildPreset struct {
	ID                            string  `yaml:"id" json:"id"`
	Name                          string  `yaml:"name" json:"name"`
	UpdatedAt                     int64   `yaml:"updated_at,omitempty" json:"updated_at,omitempty"`
	Mode                          string  `yaml:"mode,omitempty" json:"mode,omitempty"`
	CountryISO3                   string  `yaml:"country_iso3,omitempty" json:"country_iso3,omitempty"`
	CityDefID                     string  `yaml:"city_def_id,omitempty" json:"city_def_id,omitempty"`
	BirthEra                      string  `yaml:"birth_era,omitempty" json:"birth_era,omitempty"`
	BirthMonth                    int     `yaml:"birth_month,omitempty" json:"birth_month,omitempty"`
	StartingAge                   int     `yaml:"starting_age,omitempty" json:"starting_age,omitempty"`
	QuickStartPreset              string  `yaml:"quick_start_preset,omitempty" json:"quick_start_preset,omitempty"`
	FamilyWealthClass             string  `yaml:"family_wealth_class,omitempty" json:"family_wealth_class,omitempty"`
	BiologicalSex                 string  `yaml:"biological_sex,omitempty" json:"biological_sex,omitempty"`
	GenderIdentity                string  `yaml:"gender_identity,omitempty" json:"gender_identity,omitempty"`
	RomanticOrientation           string  `yaml:"romantic_orientation,omitempty" json:"romantic_orientation,omitempty"`
	EthnicityOverride             string  `yaml:"ethnicity_override,omitempty" json:"ethnicity_override,omitempty"`
	SecondaryEthnicityOverride    string  `yaml:"secondary_ethnicity_override,omitempty" json:"secondary_ethnicity_override,omitempty"`
	ReligionOverride              string  `yaml:"religion_override,omitempty" json:"religion_override,omitempty"`
	ReligiosityOverride           string  `yaml:"religiosity_override,omitempty" json:"religiosity_override,omitempty"`
	FamilyStructure               string  `yaml:"family_structure,omitempty" json:"family_structure,omitempty"`
	MultipleBirthMode             string  `yaml:"multiple_birth_mode,omitempty" json:"multiple_birth_mode,omitempty"`
	SocialStratumOverride         string  `yaml:"social_stratum_override,omitempty" json:"social_stratum_override,omitempty"`
	TraditionalLivelihoodOverride string  `yaml:"traditional_livelihood_override,omitempty" json:"traditional_livelihood_override,omitempty"`
	BirthRegisteredOverride       string  `yaml:"birth_registered_override,omitempty" json:"birth_registered_override,omitempty"`
	StudioMode                    string  `yaml:"studio_mode,omitempty" json:"studio_mode,omitempty"`
	CustomGivenEN                 string  `yaml:"custom_given_en,omitempty" json:"custom_given_en,omitempty"`
	CustomGivenRU                 string  `yaml:"custom_given_ru,omitempty" json:"custom_given_ru,omitempty"`
	CustomPatronymicEN            string  `yaml:"custom_patronymic_en,omitempty" json:"custom_patronymic_en,omitempty"`
	CustomPatronymicRU            string  `yaml:"custom_patronymic_ru,omitempty" json:"custom_patronymic_ru,omitempty"`
	CustomSurname1EN              string  `yaml:"custom_surname1_en,omitempty" json:"custom_surname1_en,omitempty"`
	CustomSurname1RU              string  `yaml:"custom_surname1_ru,omitempty" json:"custom_surname1_ru,omitempty"`
	CustomSurname2EN              string  `yaml:"custom_surname2_en,omitempty" json:"custom_surname2_en,omitempty"`
	CustomSurname2RU              string  `yaml:"custom_surname2_ru,omitempty" json:"custom_surname2_ru,omitempty"`
	InnateIntellect               int     `yaml:"innate_intellect,omitempty" json:"innate_intellect,omitempty"`
	InnatePhysique                int     `yaml:"innate_physique,omitempty" json:"innate_physique,omitempty"`
	InnateCharisma                int     `yaml:"innate_charisma,omitempty" json:"innate_charisma,omitempty"`
	InnateWillpower               int     `yaml:"innate_willpower,omitempty" json:"innate_willpower,omitempty"`
	InnateLuck                    int     `yaml:"innate_luck,omitempty" json:"innate_luck,omitempty"`
	StartingCashMinor             string  `yaml:"starting_cash_minor,omitempty" json:"starting_cash_minor,omitempty"`
	StartingEducation             float64 `yaml:"starting_education,omitempty" json:"starting_education,omitempty"`
	Ironman                       bool    `yaml:"ironman,omitempty" json:"ironman,omitempty"`
}

// MaxCharacterPresets bounds local Custom Birth Studio presets persisted in config.yaml.
const MaxCharacterPresets = 24

// Config stores persistent user presentation and UX defaults across interactive sessions.
// Simulation packages never read Config directly, preserving 100% deterministic headless execution.
type Config struct {
	SchemaVersion             int                    `yaml:"schema_version"`
	Language                  string                 `yaml:"language"`                             // "en" | "ru"
	DisplayCurrency           string                 `yaml:"display_currency"`                     // "local" | "usd" | "eur" | "gbp" | "rub" | "jpy" | "chf" | "cny"
	MeasurementUnits          string                 `yaml:"measurement_units"`                    // "metric" | "imperial"
	ASCIIMode                 bool                   `yaml:"ascii_mode"`                           // true forces 7-bit ASCII borders/icons
	NerdFonts                 bool                   `yaml:"nerd_fonts"`                           // true enables patched Nerd Font glyphs (unless ascii_mode=true)
	DefaultCadence            string                 `yaml:"default_cadence"`                      // "1m" | "3m" | "12m"
	StorytellerPreset         string                 `yaml:"storyteller_preset"`                   // "calm" | "balanced" | "intense"
	DefaultBirthRegion        string                 `yaml:"default_birth_region"`                 // "whole_world" | "europe" | "asia" | "africa" | "americas" | "mena" | "core_6"
	ProMarketsMode            bool                   `yaml:"pro_markets_mode"`                     // false = Easy Investing, true = Pro Manual 36-index
	AutoInvestMode            string                 `yaml:"auto_invest_mode"`                     // "off" | "bonds" | "index" | "tech" | "balanced_50_50"
	AutoInvestBasis           string                 `yaml:"auto_invest_basis,omitempty"`          // "net_income" | "cash_surplus"
	AutoInvestPct             int                    `yaml:"auto_invest_pct,omitempty"`            // 5 | 10 | 15 | 25 | 50 | 75
	AutoInvestReserveMonths   int                    `yaml:"auto_invest_reserve_months,omitempty"` // 3 | 6 | 12 | 24
	LogFileMode               string                 `yaml:"log_file_mode"`                        // "default" | "off" (or explicit custom path)
	AutopilotDefault          bool                   `yaml:"autopilot_default"`                    // arm whole-character Autopilot on new life start
	AutopilotPreset           string                 `yaml:"autopilot_preset"`                     // "personality_driven" | "cautious" | "ambitious" | "balanced" | "underworld"
	AutopilotMilestoneMode    string                 `yaml:"autopilot_milestone_mode"`             // "all" | "standard" | "minimal" | "off" | "custom"
	AutopilotMilestones       AutopilotMilestones    `yaml:"autopilot_milestones"`
	PronounPolicy             string                 `yaml:"pronoun_policy,omitempty"` // "current" | "historical"
	MemoirVoice               string                 `yaml:"memoir_voice,omitempty"`   // "third_person" | "first_person" | "second_person"
	ColorMode                 string                 `yaml:"color_mode,omitempty"`     // "default" | "colorblind_okabe_ito" | "high_contrast"
	ColorPolarity             string                 `yaml:"color_polarity,omitempty"` // "auto" | "dark" | "light"
	MouseEnabled              bool                   `yaml:"mouse_enabled"`            // true enables terminal mouse capture
	DefaultIronman            bool                   `yaml:"default_ironman,omitempty"`
	DefaultQuickStart         string                 `yaml:"default_quick_start,omitempty"` // "" | "age18_uni_trade" | "age25_early_career" | "age35_mid_family" | "age50_late_pivot"
	ContentFilter             string                 `yaml:"content_filter,omitempty"`      // "standard" | "classroom"
	PackDirs                  []string               `yaml:"pack_dirs,omitempty"`
	EnabledPackIDs            []string               `yaml:"enabled_pack_ids,omitempty"`
	DefaultPlaySpeed          int                    `yaml:"default_play_speed,omitempty"`           // 1 | 2 | 4 | 8 | 16
	DisplayPriceBasis         string                 `yaml:"display_price_basis,omitempty"`          // "nominal" | "real_2026"
	LeaveOutFrighteningScenes bool                   `yaml:"leave_out_frightening_scenes,omitempty"` // independent of classroom filter
	PauseAndReflect           bool                   `yaml:"pause_and_reflect,omitempty"`            // ages 5/15/30/50/70 reflection cards
	HideDecisionCardsAuto     bool                   `yaml:"hide_decision_cards_auto,omitempty"`     // suppress card popup in Autopilot mode
	BreakReminderMinutes      int                    `yaml:"break_reminder_minutes,omitempty"`       // 0 (off) | 45 | 60 | 90 | 120
	FontScale                 int                    `yaml:"font_scale,omitempty"`                   // 90 | 100 | 115 | 130
	BlockedNames              []string               `yaml:"blocked_names,omitempty"`                // cap 64 local name blocklist
	SeenStorylets             []string               `yaml:"seen_storylets,omitempty"`               // cap 128 cross-life storylet dedupe
	CharacterPresets          []CharacterBuildPreset `yaml:"character_presets,omitempty"`            // cap 24 Custom Birth Studio presets (v2.16.0)
	TutorialCompleted         bool                   `yaml:"tutorial_completed,omitempty"`
	TutorialHintsEnabled      bool                   `yaml:"tutorial_hints_enabled"`
	AudioEnabled              bool                   `yaml:"audio_enabled,omitempty"`
	MasterVolume              int                    `yaml:"master_volume"` // 0..100
	MusicVolume               int                    `yaml:"music_volume"`  // 0..100
	SFXVolume                 int                    `yaml:"sfx_volume"`    // 0..100
}

// PlaySpeedOptions returns canonical playback speed multipliers in UI cycle order.
func PlaySpeedOptions() []int {
	return []int{1, 2, 4, 8, 16}
}

// DisplayPriceBasisOptions returns canonical price basis modes ("nominal" | "real_2026" | "ppp_2026").
func DisplayPriceBasisOptions() []string {
	return []string{"nominal", "real_2026", "ppp_2026"}
}

// FontScaleOptions returns canonical WebUI/Electron font scale percentages.
func FontScaleOptions() []int {
	return []int{90, 100, 115, 130}
}

// BreakReminderOptions returns canonical long-session break reminder intervals in minutes (0 = off).
func BreakReminderOptions() []int {
	return []int{0, 45, 60, 90, 120}
}

// QuickStartOptions returns canonical Adult Quick-Start preset IDs ("" = classic birth age 0).
func QuickStartOptions() []string {
	return []string{"", "age18_uni_trade", "age25_early_career", "age35_mid_family", "age50_late_pivot"}
}

// ContentFilterOptions returns canonical content safety filter modes ("standard" | "classroom").
func ContentFilterOptions() []string {
	return []string{"standard", "classroom"}
}

// DefaultAutopilotMilestones returns the "standard" pause-on-milestone defaults.
func DefaultAutopilotMilestones() AutopilotMilestones {
	return AutopilotMilestonesForMode("standard")
}

// AutopilotMilestonesForMode returns canonical AutopilotMilestones for all | standard | minimal | off.
func AutopilotMilestonesForMode(mode string) AutopilotMilestones {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "all":
		return AutopilotMilestones{
			MarriageOrProposal:      true,
			ChildBirthOrAdoption:    true,
			UniversityGraduation:    true,
			LayoffOrTermination:     true,
			ArrestIndictmentAudit:   true,
			InternationalRelocation: true,
			ChronicIllnessOrCrisis:  true,
			DeathOrHeirSelection:    true,
		}
	case "minimal":
		return AutopilotMilestones{
			ArrestIndictmentAudit:  true,
			ChronicIllnessOrCrisis: true,
			DeathOrHeirSelection:   true,
		}
	case "off":
		return AutopilotMilestones{}
	default: // "standard"
		return AutopilotMilestones{
			MarriageOrProposal:      true,
			ChildBirthOrAdoption:    true,
			UniversityGraduation:    false,
			LayoffOrTermination:     true,
			ArrestIndictmentAudit:   true,
			InternationalRelocation: true,
			ChronicIllnessOrCrisis:  true,
			DeathOrHeirSelection:    true,
		}
	}
}

// Default returns the built-in Birthseed configuration defaults.
func Default() Config {
	return Config{
		SchemaVersion:           CurrentSchemaVersion,
		Language:                "en",
		DisplayCurrency:         "local",
		MeasurementUnits:        "metric",
		ASCIIMode:               false,
		NerdFonts:               false,
		DefaultCadence:          "3m",
		StorytellerPreset:       "balanced",
		DefaultBirthRegion:      "whole_world",
		ProMarketsMode:          false,
		AutoInvestMode:          AutoInvestModeOff,
		AutoInvestBasis:         AutoInvestBasisNetIncome,
		AutoInvestPct:           15,
		AutoInvestReserveMonths: 6,
		LogFileMode:             "default",
		AutopilotDefault:        false,
		AutopilotPreset:         "personality_driven",
		AutopilotMilestoneMode:  "standard",
		AutopilotMilestones:     DefaultAutopilotMilestones(),
		PronounPolicy:           "current",
		ColorMode:               "default",
		ColorPolarity:           "auto",
		MouseEnabled:            true,
		DefaultPlaySpeed:        1,
		DisplayPriceBasis:       "nominal",
		FontScale:               100,
		TutorialHintsEnabled:    false,
		AudioEnabled:            false,
		MasterVolume:            80,
		MusicVolume:             55,
		SFXVolume:               65,
	}
}

func configPathForApp(appDir string) string {
	base := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME"))
	if base == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			base = filepath.Join(home, ".config")
		} else {
			base = "."
		}
	}
	return filepath.Join(base, appDir, "config.yaml")
}

// DefaultPath resolves $XDG_CONFIG_HOME/birthseed/config.yaml with ~/.config/birthseed/config.yaml fallback.
func DefaultPath() string {
	return configPathForApp("birthseed")
}

// LegacyDefaultPath resolves the read-only pre-v1.0.5 $XDG_CONFIG_HOME/worldline/config.yaml path.
func LegacyDefaultPath() string {
	return configPathForApp("worldline")
}

// LoadWithLegacyFallback reads primary first; if missing, falls back read-only to legacy without mutating legacy.
func LoadWithLegacyFallback(primary, legacy string) (Config, LoadStatus, bool, error) {
	cfg, status, err := Load(primary)
	if status != LoadMissing {
		return cfg, status, false, err
	}
	cleanLegacy := filepath.Clean(strings.TrimSpace(legacy))
	cleanPrimary := filepath.Clean(strings.TrimSpace(primary))
	if cleanLegacy == "" || cleanLegacy == "." || cleanLegacy == cleanPrimary {
		return cfg, status, false, err
	}
	legacyCfg, legacyStatus, legacyErr := Load(cleanLegacy)
	if legacyStatus == LoadMissing {
		return Default(), LoadMissing, false, nil
	}
	return legacyCfg, legacyStatus, true, legacyErr
}

// DisplayCurrencies returns the canonical supported DisplayCurrency enum values in UI cycle order.
func DisplayCurrencies() []string {
	return []string{"local", "usd", "eur", "gbp", "rub", "jpy", "chf", "cny"}
}

// MeasurementUnitOptions returns the canonical MeasurementUnits enum values in UI cycle order.
func MeasurementUnitOptions() []string {
	return []string{"metric", "imperial"}
}

// CadenceOptions returns the canonical DefaultCadence enum values in UI cycle order.
func CadenceOptions() []string {
	return []string{"1m", "3m", "12m"}
}

// StorytellerOptions returns the canonical StorytellerPreset enum values in UI cycle order.
func StorytellerOptions() []string {
	return []string{"calm", "balanced", "intense"}
}

// BirthRegionOptions returns the canonical DefaultBirthRegion enum values in UI cycle order.
func BirthRegionOptions() []string {
	return []string{"whole_world", "europe", "asia", "africa", "americas", "mena", "core_6"}
}

// AutoInvestOptions returns the canonical AutoInvestMode enum values in UI cycle order.
func AutoInvestOptions() []string {
	return []string{AutoInvestModeOff, AutoInvestModeBonds, AutoInvestModeIndex, AutoInvestModeTech, AutoInvestModeBalanced}
}

// AutoInvestBasisOptions returns the canonical AutoInvestBasis enum values in UI cycle order.
func AutoInvestBasisOptions() []string {
	return []string{AutoInvestBasisNetIncome, AutoInvestBasisCashSurplus}
}

// AutoInvestPctOptions returns the canonical AutoInvestPct presets in UI cycle order.
func AutoInvestPctOptions() []int {
	return []int{5, 10, 15, 25, 50, 75}
}

// AutoInvestReserveMonthsOptions returns the canonical AutoInvestReserveMonths presets in UI cycle order.
func AutoInvestReserveMonthsOptions() []int {
	return []int{3, 6, 12, 24}
}

// AutopilotPresetOptions returns canonical AutopilotPreset values in UI cycle order.
func AutopilotPresetOptions() []string {
	return []string{"personality_driven", "cautious", "ambitious", "balanced", "underworld"}
}

// AutopilotMilestoneModeOptions returns canonical AutopilotMilestoneMode values in UI cycle order.
func AutopilotMilestoneModeOptions() []string {
	return []string{"all", "standard", "minimal", "off", "custom"}
}

// PronounPolicyOptions returns canonical PronounPolicy values in UI cycle order.
func PronounPolicyOptions() []string {
	return []string{"current", "historical"}
}

// MemoirVoiceOptions returns canonical MemoirVoice values in UI cycle order.
func MemoirVoiceOptions() []string {
	return []string{"third_person", "first_person", "second_person"}
}

// ColorModeOptions returns canonical ColorMode values in UI cycle order.
func ColorModeOptions() []string {
	return []string{"default", "colorblind_okabe_ito", "high_contrast"}
}

// ColorPolarityOptions returns canonical ColorPolarity values in UI cycle order.
func ColorPolarityOptions() []string {
	return []string{"auto", "dark", "light"}
}

// Normalized returns a copy of c with all unknown or empty enum values safely defaulted.
func (c Config) Normalized() Config {
	out := c
	out.SchemaVersion = CurrentSchemaVersion

	if lang := normalizeLanguageTag(out.Language); lang != "" {
		out.Language = lang
	} else {
		out.Language = "en"
	}

	switch strings.ToLower(strings.TrimSpace(out.DisplayCurrency)) {
	case "local", "usd", "eur", "gbp", "rub", "jpy", "chf", "cny":
		out.DisplayCurrency = strings.ToLower(strings.TrimSpace(out.DisplayCurrency))
	default:
		out.DisplayCurrency = "local"
	}

	switch strings.ToLower(strings.TrimSpace(out.MeasurementUnits)) {
	case "imperial":
		out.MeasurementUnits = "imperial"
	default:
		out.MeasurementUnits = "metric"
	}

	switch strings.ToLower(strings.TrimSpace(out.DefaultCadence)) {
	case "1m", "3m", "12m":
		out.DefaultCadence = strings.ToLower(strings.TrimSpace(out.DefaultCadence))
	default:
		out.DefaultCadence = "3m"
	}

	switch strings.ToLower(strings.TrimSpace(out.StorytellerPreset)) {
	case "calm", "balanced", "intense":
		out.StorytellerPreset = strings.ToLower(strings.TrimSpace(out.StorytellerPreset))
	default:
		out.StorytellerPreset = "balanced"
	}

	switch strings.ToLower(strings.TrimSpace(out.DefaultBirthRegion)) {
	case "whole_world", "europe", "asia", "africa", "americas", "mena", "core_6":
		out.DefaultBirthRegion = strings.ToLower(strings.TrimSpace(out.DefaultBirthRegion))
	default:
		out.DefaultBirthRegion = "whole_world"
	}

	switch strings.ToLower(strings.TrimSpace(out.AutoInvestMode)) {
	case AutoInvestModeBonds, "1":
		out.AutoInvestMode = AutoInvestModeBonds
	case AutoInvestModeIndex, "2":
		out.AutoInvestMode = AutoInvestModeIndex
	case AutoInvestModeTech, "3":
		out.AutoInvestMode = AutoInvestModeTech
	case AutoInvestModeBalanced, "balanced", "4":
		out.AutoInvestMode = AutoInvestModeBalanced
	default:
		out.AutoInvestMode = AutoInvestModeOff
	}

	switch strings.ToLower(strings.TrimSpace(out.AutoInvestBasis)) {
	case AutoInvestBasisCashSurplus:
		out.AutoInvestBasis = AutoInvestBasisCashSurplus
	default:
		out.AutoInvestBasis = AutoInvestBasisNetIncome
	}

	switch strings.ToLower(strings.TrimSpace(out.MemoirVoice)) {
	case "first_person", "first", "1p":
		out.MemoirVoice = "first_person"
	case "second_person", "second", "2p":
		out.MemoirVoice = "second_person"
	default:
		out.MemoirVoice = "third_person"
	}

	out.AutoInvestPct = snapPresetInt(out.AutoInvestPct, AutoInvestPctOptions(), 15)
	out.AutoInvestReserveMonths = snapPresetInt(out.AutoInvestReserveMonths, AutoInvestReserveMonthsOptions(), 6)

	logMode := strings.TrimSpace(out.LogFileMode)
	switch strings.ToLower(logMode) {
	case "", "default":
		out.LogFileMode = "default"
	case "off":
		out.LogFileMode = "off"
	default:
		out.LogFileMode = logMode
	}

	switch strings.ToLower(strings.TrimSpace(out.AutopilotPreset)) {
	case "cautious", "ambitious", "balanced", "underworld":
		out.AutopilotPreset = strings.ToLower(strings.TrimSpace(out.AutopilotPreset))
	default:
		out.AutopilotPreset = "personality_driven"
	}

	switch strings.ToLower(strings.TrimSpace(out.AutopilotMilestoneMode)) {
	case "all", "standard", "minimal", "off", "custom":
		out.AutopilotMilestoneMode = strings.ToLower(strings.TrimSpace(out.AutopilotMilestoneMode))
	default:
		out.AutopilotMilestoneMode = "standard"
	}
	if out.AutopilotMilestoneMode != "custom" {
		out.AutopilotMilestones = AutopilotMilestonesForMode(out.AutopilotMilestoneMode)
	}

	switch strings.ToLower(strings.TrimSpace(out.PronounPolicy)) {
	case "historical":
		out.PronounPolicy = "historical"
	default:
		out.PronounPolicy = "current"
	}

	switch strings.ToLower(strings.TrimSpace(out.ColorMode)) {
	case "colorblind_okabe_ito", "okabe_ito", "colorblind":
		out.ColorMode = "colorblind_okabe_ito"
	case "high_contrast", "high-contrast", "aaa":
		out.ColorMode = "high_contrast"
	default:
		out.ColorMode = "default"
	}

	switch strings.ToLower(strings.TrimSpace(out.ColorPolarity)) {
	case "dark":
		out.ColorPolarity = "dark"
	case "light":
		out.ColorPolarity = "light"
	default:
		out.ColorPolarity = "auto"
	}

	switch strings.ToLower(strings.TrimSpace(out.DefaultQuickStart)) {
	case "age18_uni_trade", "age25_early_career", "age35_mid_family", "age50_late_pivot":
		out.DefaultQuickStart = strings.ToLower(strings.TrimSpace(out.DefaultQuickStart))
	default:
		out.DefaultQuickStart = ""
	}

	switch strings.ToLower(strings.TrimSpace(out.ContentFilter)) {
	case "classroom":
		out.ContentFilter = "classroom"
	default:
		out.ContentFilter = "standard"
	}

	out.DefaultPlaySpeed = snapPresetInt(out.DefaultPlaySpeed, PlaySpeedOptions(), 1)
	switch strings.ToLower(strings.TrimSpace(out.DisplayPriceBasis)) {
	case "real_2026", "real2026", "2026":
		out.DisplayPriceBasis = "real_2026"
	case "ppp_2026", "ppp", "int$":
		out.DisplayPriceBasis = "ppp_2026"
	default:
		out.DisplayPriceBasis = "nominal"
	}
	if out.BreakReminderMinutes <= 0 {
		out.BreakReminderMinutes = 0
	} else {
		out.BreakReminderMinutes = snapPresetInt(out.BreakReminderMinutes, []int{45, 60, 90, 120}, 60)
	}
	out.FontScale = snapPresetInt(out.FontScale, FontScaleOptions(), 100)
	out.MasterVolume = clampConfigPct(out.MasterVolume, 80)
	out.MusicVolume = clampConfigPct(out.MusicVolume, 55)
	out.SFXVolume = clampConfigPct(out.SFXVolume, 65)
	out.BlockedNames = normalizeStringCap(out.BlockedNames, 64)
	out.SeenStorylets = normalizeStringCap(out.SeenStorylets, 128)
	out.CharacterPresets = normalizeCharacterPresets(out.CharacterPresets)

	return out
}

func normalizeCharacterPresets(in []CharacterBuildPreset) []CharacterBuildPreset {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]CharacterBuildPreset, 0, min(len(in), MaxCharacterPresets))
	for _, p := range in {
		id := strings.TrimSpace(p.ID)
		name := strings.TrimSpace(p.Name)
		if id == "" {
			id = strings.ToLower(strings.ReplaceAll(name, " ", "_"))
		}
		if id == "" {
			continue
		}
		if name == "" {
			name = id
		}
		if rs := []rune(name); len(rs) > 48 {
			name = string(rs[:48])
		}
		if _, dup := seen[strings.ToLower(id)]; dup {
			continue
		}
		seen[strings.ToLower(id)] = struct{}{}
		p.ID = id
		p.Name = name
		if p.BirthMonth < 0 || p.BirthMonth > 12 {
			p.BirthMonth = 0
		}
		out = append(out, p)
		if len(out) >= MaxCharacterPresets {
			break
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// UpsertCharacterPreset inserts or replaces a named character build preset and enforces MaxCharacterPresets.
func (c *Config) UpsertCharacterPreset(p CharacterBuildPreset) {
	if c == nil {
		return
	}
	id := strings.TrimSpace(p.ID)
	name := strings.TrimSpace(p.Name)
	if id == "" {
		id = strings.ToLower(strings.ReplaceAll(name, " ", "_"))
	}
	if id == "" {
		return
	}
	p.ID = id
	if name == "" {
		p.Name = id
	}
	replaced := false
	for i := range c.CharacterPresets {
		if strings.EqualFold(c.CharacterPresets[i].ID, id) {
			c.CharacterPresets[i] = p
			replaced = true
			break
		}
	}
	if !replaced {
		c.CharacterPresets = append([]CharacterBuildPreset{p}, c.CharacterPresets...)
	}
	c.CharacterPresets = normalizeCharacterPresets(c.CharacterPresets)
}

// DeleteCharacterPreset removes a saved character build preset by ID.
func (c *Config) DeleteCharacterPreset(id string) bool {
	if c == nil {
		return false
	}
	needle := strings.TrimSpace(id)
	if needle == "" {
		return false
	}
	out := make([]CharacterBuildPreset, 0, len(c.CharacterPresets))
	removed := false
	for _, p := range c.CharacterPresets {
		if strings.EqualFold(p.ID, needle) {
			removed = true
			continue
		}
		out = append(out, p)
	}
	c.CharacterPresets = normalizeCharacterPresets(out)
	return removed
}

func clampConfigPct(v, fallback int) int {
	if v < 0 {
		return fallback
	}
	if v > 100 {
		return 100
	}
	return v
}

func normalizeStringCap(in []string, maxLen int) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, min(len(in), maxLen))
	for _, raw := range in {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		key := strings.ToLower(s)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, s)
		if len(out) >= maxLen {
			break
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func snapPresetInt(val int, presets []int, fallback int) int {
	if val <= 0 || len(presets) == 0 {
		return fallback
	}
	best := presets[0]
	bestDist := absInt(val - best)
	for _, p := range presets[1:] {
		if p == val {
			return p
		}
		d := absInt(val - p)
		if d < bestDist {
			best = p
			bestDist = d
		}
	}
	return best
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// AutoInvestIndex converts AutoInvestMode into the 0..4 index used by TUI Markets.
func (c Config) AutoInvestIndex() int {
	switch c.Normalized().AutoInvestMode {
	case AutoInvestModeBonds:
		return 1
	case AutoInvestModeIndex:
		return 2
	case AutoInvestModeTech:
		return 3
	case AutoInvestModeBalanced:
		return 4
	default:
		return 0
	}
}

// AutoInvestModeFromIndex converts a 0..4 TUI AutoInvestMode index into the canonical config string.
func AutoInvestModeFromIndex(idx int) string {
	switch idx {
	case 1:
		return AutoInvestModeBonds
	case 2:
		return AutoInvestModeIndex
	case 3:
		return AutoInvestModeTech
	case 4:
		return AutoInvestModeBalanced
	default:
		return AutoInvestModeOff
	}
}

// Load reads and validates a YAML config file at path.
// Missing files return Default(), LoadMissing, nil without creating a file.
// Unreadable or malformed YAML returns Default(), LoadCorrupt, err without altering disk state.
// Files declaring a schema_version newer than CurrentSchemaVersion return LoadNewerSchema and warn callers not to overwrite disk state.
func Load(path string) (Config, LoadStatus, error) {
	clean := filepath.Clean(strings.TrimSpace(path))
	if clean == "" || clean == "." {
		return Default(), LoadMissing, nil
	}
	f, err := os.Open(clean)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), LoadMissing, nil
		}
		return Default(), LoadCorrupt, fmt.Errorf("open config %s: %w", clean, err)
	}
	defer func() { _ = f.Close() }()

	info, err := f.Stat()
	if err != nil {
		return Default(), LoadCorrupt, fmt.Errorf("stat config %s: %w", clean, err)
	}
	if info.IsDir() {
		return Default(), LoadCorrupt, fmt.Errorf("read config %s: path is a directory", clean)
	}

	raw, err := io.ReadAll(io.LimitReader(f, MaxConfigBytes+1))
	if err != nil {
		return Default(), LoadCorrupt, fmt.Errorf("read config %s: %w", clean, err)
	}
	if int64(len(raw)) > MaxConfigBytes {
		return Default(), LoadCorrupt, fmt.Errorf("config %s exceeds maximum %d bytes", clean, MaxConfigBytes)
	}

	var header struct {
		SchemaVersion int `yaml:"schema_version"`
	}
	if err := yaml.Unmarshal(raw, &header); err != nil {
		return Default(), LoadCorrupt, fmt.Errorf("parse config %s: %w", clean, err)
	}

	cfg := Default()
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	if header.SchemaVersion <= CurrentSchemaVersion {
		dec.KnownFields(true)
	}
	if err := dec.Decode(&cfg); err != nil {
		if errors.Is(err, io.EOF) {
			return Default(), LoadOK, nil
		}
		return Default(), LoadCorrupt, fmt.Errorf("parse config %s: %w", clean, err)
	}
	if cfg.SchemaVersion > CurrentSchemaVersion {
		return cfg.Normalized(), LoadNewerSchema, fmt.Errorf("config schema_version %d exceeds supported %d", cfg.SchemaVersion, CurrentSchemaVersion)
	}
	return cfg.Normalized(), LoadOK, nil
}

// Save atomically persists cfg to path with 0o600 permissions using a same-directory temp file and rename.
func Save(path string, cfg Config) error {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return fmt.Errorf("save config: empty path")
	}
	clean := filepath.Clean(trimmed)
	dir := filepath.Dir(clean)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create config directory %s: %w", dir, err)
	}
	marshaled, err := yaml.Marshal(cfg.Normalized())
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	payload := append([]byte(configFileHeader), marshaled...)

	tmp, err := os.CreateTemp(dir, "config-*.yaml.tmp")
	if err != nil {
		return fmt.Errorf("create temp config in %s: %w", dir, err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp config: %w", err)
	}
	if _, err := tmp.Write(payload); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp config: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temp config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp config: %w", err)
	}
	if err := os.Rename(tmpName, clean); err != nil {
		return fmt.Errorf("rename config to %s: %w", clean, err)
	}
	cleanup = false
	return nil
}

// normalizeLanguageTag validates a lowercase BCP-47 language tag (e.g. "en", "ru", "de", "pt-br").
func normalizeLanguageTag(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if len(s) < 2 || len(s) > 12 {
		return ""
	}
	parts := strings.Split(s, "-")
	if len(parts) > 2 {
		return ""
	}
	for i, p := range parts {
		if len(p) < 2 || len(p) > 4 {
			return ""
		}
		for j := 0; j < len(p); j++ {
			ch := p[j]
			isAlpha := ch >= 'a' && ch <= 'z'
			isDigit := ch >= '0' && ch <= '9'
			if i == 0 && !isAlpha {
				return ""
			}
			if i > 0 && !isAlpha && !isDigit {
				return ""
			}
		}
	}
	return s
}
