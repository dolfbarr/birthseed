package modern

import (
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Scenario status and medal constants (v1.6.0).
const (
	ScenarioStatusActive = "active"
	ScenarioStatusWon    = "won"
	ScenarioStatusFailed = "failed"

	ScenarioMedalNone   = ""
	ScenarioMedalBronze = "bronze"
	ScenarioMedalSilver = "silver"
	ScenarioMedalGold   = "gold"

	ScenarioDiffStandard = "standard"
	ScenarioDiffHard     = "hard"
	ScenarioDiffExtreme  = "extreme"

	ScenarioCatMigration  = "migration"
	ScenarioCatMacro      = "macro"
	ScenarioCatDynasty    = "dynasty"
	ScenarioCatCivic      = "civic"
	ScenarioCatBusiness   = "business"
	ScenarioCatUnderworld = "underworld"
	ScenarioCatAcademic   = "academic"

	ScenarioObjNetWorthUSD      = "net_worth_usd"
	ScenarioObjOwnBusinessEV    = "own_business_ev_usd"
	ScenarioObjTakePublicIPO    = "take_company_public"
	ScenarioObjCivicRung        = "civic_rung"
	ScenarioObjCitizenshipISO   = "citizenship_iso3"
	ScenarioObjDynastyGen       = "dynasty_generation"
	ScenarioObjDegreeTier       = "degree_tier"
	ScenarioObjSurviveYear      = "survive_year"
	ScenarioObjSurviveAge       = "survive_age"
	ScenarioObjRealNWPreserve   = "real_nw_preserve"
	ScenarioObjZeroCriminalHist = "zero_criminal_history"
	ScenarioObjFamilyOffice     = "establish_family_office"
	ScenarioObjSyndicateRank    = "syndicate_rank"
	ScenarioObjCareerRung       = "career_rung"
	ScenarioObjPropertiesOwned  = "properties_owned"
	ScenarioObjLanguagesFluent  = "languages_fluent"
	ScenarioObjBucketCompleted  = "bucket_completed"

	ScenarioFailDeathBeforeWin  = "death_before_win"
	ScenarioFailBankruptcy      = "bankruptcy"
	ScenarioFailConviction      = "conviction"
	ScenarioFailIllicitAccepted = "illicit_accepted"
	ScenarioFailEmigrated       = "emigrated"
	ScenarioFailDeadlineYear    = "deadline_year"
)

// ScenarioObjectiveDef defines a single evaluable goal inside a curated scenario.
type ScenarioObjectiveDef struct {
	ID           string  `yaml:"id" json:"id"`
	LabelKey     string  `yaml:"label_key" json:"label_key"`
	Kind         string  `yaml:"kind" json:"kind"`
	TargetNum    int64   `yaml:"target_num,omitempty" json:"target_num,omitempty"`
	TargetStr    string  `yaml:"target_str,omitempty" json:"target_str,omitempty"`
	DeadlineYear int     `yaml:"deadline_year,omitempty" json:"deadline_year,omitempty"`
	Required     bool    `yaml:"required" json:"required"`
	MedalTier    string  `yaml:"medal_tier,omitempty" json:"medal_tier,omitempty"` // "" | "bronze" | "silver" | "gold"
	TargetFloat  float64 `yaml:"target_float,omitempty" json:"target_float,omitempty"`
}

// ScenarioFailRuleDef defines an automatic failure condition for a curated scenario.
type ScenarioFailRuleDef struct {
	ID         string `yaml:"id" json:"id"`
	LabelKey   string `yaml:"label_key" json:"label_key"`
	Kind       string `yaml:"kind" json:"kind"`
	TargetYear int    `yaml:"target_year,omitempty" json:"target_year,omitempty"`
}

// ScenarioStartSpec defines deterministic initial birth/launch overrides for a scenario.
type ScenarioStartSpec struct {
	CountryISO3        string        `yaml:"country_iso3" json:"country_iso3"`
	CityDefID          string        `yaml:"city_def_id" json:"city_def_id"`
	CitizenshipISO3    string        `yaml:"citizenship_iso3,omitempty" json:"citizenship_iso3,omitempty"`
	InitialVisaKind    string        `yaml:"initial_visa_kind,omitempty" json:"initial_visa_kind,omitempty"`
	StartingAge        int           `yaml:"starting_age" json:"starting_age"`
	StartingCashUSD    kernel.Amount `yaml:"starting_cash_usd" json:"starting_cash_usd"`
	StartingEducation  float64       `yaml:"starting_education" json:"starting_education"`
	FamilyWealthClass  string        `yaml:"family_wealth_class,omitempty" json:"family_wealth_class,omitempty"`
	QuickStartPreset   string        `yaml:"quick_start_preset,omitempty" json:"quick_start_preset,omitempty"`
	InitialMacroShock  string        `yaml:"initial_macro_shock,omitempty" json:"initial_macro_shock,omitempty"`
	StorytellerPreset  string        `yaml:"storyteller_preset,omitempty" json:"storyteller_preset,omitempty"`
	LockIronmanDefault bool          `yaml:"lock_ironman_default,omitempty" json:"lock_ironman_default,omitempty"`
	DisableAutopilot   bool          `yaml:"disable_autopilot,omitempty" json:"disable_autopilot,omitempty"`
}

// ScenarioDef is a curated playable scenario loaded from packs/modern-2026/scenarios.yaml.
type ScenarioDef struct {
	ID         string                 `yaml:"id" json:"id"`
	TitleKey   string                 `yaml:"title_key" json:"title_key"`
	SummaryKey string                 `yaml:"summary_key" json:"summary_key"`
	Difficulty string                 `yaml:"difficulty" json:"difficulty"` // standard | hard | extreme
	Category   string                 `yaml:"category" json:"category"`     // migration | macro | dynasty | civic | business
	Start      ScenarioStartSpec      `yaml:"start" json:"start"`
	Objectives []ScenarioObjectiveDef `yaml:"objectives" json:"objectives"`
	FailRules  []ScenarioFailRuleDef  `yaml:"fail_rules,omitempty" json:"fail_rules,omitempty"`
}

// ScenarioRuntimeComponent persists active scenario progress on the canonical modern:pool:scenario entity.
type ScenarioRuntimeComponent struct {
	ScenarioID        string        `json:"scenario_id"`
	Status            string        `json:"status"`               // active | won | failed
	BestMedal         string        `json:"best_medal,omitempty"` // "" | bronze | silver | gold
	CompletedObjIDs   []string      `json:"completed_obj_ids,omitempty"`
	StartedTick       kernel.Tick   `json:"started_tick"`
	ResolvedTick      kernel.Tick   `json:"resolved_tick,omitempty"`
	FailReasonKey     string        `json:"fail_reason_key,omitempty"`
	VerifiedIronman   bool          `json:"verified_ironman,omitempty"`
	InitialRealNWUSD  kernel.Amount `json:"initial_real_nw_usd,omitempty"`
	OriginCountryISO3 string        `json:"origin_country_iso3,omitempty"`
	EverBankrupt      bool          `json:"ever_bankrupt,omitempty"`
	EverConvicted     bool          `json:"ever_convicted,omitempty"`
	EverIllicit       bool          `json:"ever_illicit,omitempty"`
	EverEmigrated     bool          `json:"ever_emigrated,omitempty"`
	NotifiedObjIDs    []string      `json:"notified_obj_ids,omitempty"`
}

// IsValidScenarioDifficulty validates canonical scenario difficulty values.
func IsValidScenarioDifficulty(d string) bool {
	switch strings.ToLower(strings.TrimSpace(d)) {
	case ScenarioDiffStandard, ScenarioDiffHard, ScenarioDiffExtreme:
		return true
	default:
		return false
	}
}

// IsValidScenarioCategory validates canonical scenario category values.
func IsValidScenarioCategory(c string) bool {
	switch strings.ToLower(strings.TrimSpace(c)) {
	case ScenarioCatMigration, ScenarioCatMacro, ScenarioCatDynasty, ScenarioCatCivic, ScenarioCatBusiness, ScenarioCatUnderworld, ScenarioCatAcademic:
		return true
	default:
		return false
	}
}

// IsValidScenarioMedal validates optional medal tier strings.
func IsValidScenarioMedal(m string) bool {
	switch strings.ToLower(strings.TrimSpace(m)) {
	case ScenarioMedalNone, ScenarioMedalBronze, ScenarioMedalSilver, ScenarioMedalGold:
		return true
	default:
		return false
	}
}

// MedalRank orders bronze < silver < gold for monotonic best-medal retention.
func MedalRank(m string) int {
	switch strings.ToLower(strings.TrimSpace(m)) {
	case ScenarioMedalBronze:
		return 1
	case ScenarioMedalSilver:
		return 2
	case ScenarioMedalGold:
		return 3
	default:
		return 0
	}
}

// IsValidScenarioObjectiveKind validates canonical scenario objective kinds.
func IsValidScenarioObjectiveKind(k string) bool {
	switch strings.ToLower(strings.TrimSpace(k)) {
	case ScenarioObjNetWorthUSD, ScenarioObjOwnBusinessEV, ScenarioObjTakePublicIPO,
		ScenarioObjCivicRung, ScenarioObjCitizenshipISO, ScenarioObjDynastyGen,
		ScenarioObjDegreeTier, ScenarioObjSurviveYear, ScenarioObjSurviveAge,
		ScenarioObjRealNWPreserve, ScenarioObjZeroCriminalHist,
		ScenarioObjFamilyOffice, ScenarioObjSyndicateRank, ScenarioObjCareerRung,
		ScenarioObjPropertiesOwned, ScenarioObjLanguagesFluent, ScenarioObjBucketCompleted:
		return true
	default:
		return false
	}
}

// IsValidScenarioFailRuleKind validates canonical scenario fail rule kinds.
func IsValidScenarioFailRuleKind(k string) bool {
	switch strings.ToLower(strings.TrimSpace(k)) {
	case ScenarioFailDeathBeforeWin, ScenarioFailBankruptcy, ScenarioFailConviction,
		ScenarioFailIllicitAccepted, ScenarioFailEmigrated, ScenarioFailDeadlineYear:
		return true
	default:
		return false
	}
}

// IsValidMacroShockKind validates canonical macro shock kinds referenced by scenarios.
func IsValidMacroShockKind(k string) bool {
	switch strings.ToLower(strings.TrimSpace(k)) {
	case "", ShockEnergy, ShockCreditCrisis, ShockTradeWar, ShockSovereignHaircut, ShockHousingBoom, ShockHousingBust:
		return true
	default:
		return false
	}
}

// FindScenarioState returns the canonical modern:pool:scenario entity without mutating WorldState.
func findSingletonComponent[T any](ws *kernel.WorldState, reg *kernel.ComponentRegistry, defID, compID string) (*kernel.Entity, T, bool) {
	var zero T
	if ws == nil || reg == nil {
		return nil, zero, false
	}
	ids := ws.Entities.ByDef(defID)
	if len(ids) == 0 {
		return nil, zero, false
	}
	ent := ws.Entities.Get(ids[0])
	if ent == nil || !ent.Alive {
		return nil, zero, false
	}
	c, ok, err := kernel.GetComponent[T](ent, reg, compID)
	if err != nil || !ok {
		return ent, zero, false
	}
	return ent, c, true
}

func FindScenarioState(ws *kernel.WorldState, reg *kernel.ComponentRegistry) (*kernel.Entity, ScenarioRuntimeComponent, bool) {
	return findSingletonComponent[ScenarioRuntimeComponent](ws, reg, ScenarioPoolDefID, CompScenario)
}

// FindOrCreateScenarioState returns or lazily creates the $0-balance modern:pool:scenario entity.
func FindOrCreateScenarioState(ws *kernel.WorldState, reg *kernel.ComponentRegistry) (*kernel.Entity, ScenarioRuntimeComponent) {
	ent, sc, ok := FindScenarioState(ws, reg)
	if ok && ent != nil {
		return ent, sc
	}
	if ent == nil {
		ent = ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPool,
			DefID:     ScenarioPoolDefID,
			Alive:     true,
			CreatedAt: ws.Clock.Tick,
		})
	}
	sc = ScenarioRuntimeComponent{}
	_ = kernel.SetComponent(ent, reg, CompScenario, sc)
	return ent, sc
}

// AddUniqueString inserts s into a sorted unique string slice.
func AddUniqueString(ss []string, s string) []string {
	if s == "" {
		return ss
	}
	idx, found := slices.BinarySearch(ss, s)
	if found {
		return ss
	}
	return slices.Insert(ss, idx, s)
}
