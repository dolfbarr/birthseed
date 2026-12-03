package modern

import "worldline/internal/kernel"

// Canonical remote-work tiers for jobs.
const (
	RemoteOnsite   = "onsite"
	RemoteDomestic = "domestic"
	RemoteRegional = "regional"
	RemoteGlobal   = "global"
)

// Canonical lifestyle tiers.
const (
	LifestyleFrugal      = "frugal"
	LifestyleModest      = "modest"
	LifestyleComfortable = "comfortable"
	LifestyleLuxury      = "luxury"
)

// Canonical launch modes.
const (
	LaunchModeRandomBirth = "random_birth"
	LaunchModeCustomBirth = "custom_birth"
)

// Canonical career ladder branches and major gate modes (v0.8.0).
const (
	BranchCore       = "core"
	BranchIC         = "ic"
	BranchManagement = "management"

	MajorGateHard = "hard"
	MajorGateSoft = "soft"
)

// SpecializationDef describes a narrow sub-specialization within an ISCED-F academic faculty.
type SpecializationDef struct {
	ID        string  `yaml:"id" json:"id"`
	NameKey   string  `yaml:"name_key" json:"name_key"`
	BonusTag  string  `yaml:"bonus_tag,omitempty" json:"bonus_tag,omitempty"`
	OddsBonus float64 `yaml:"odds_bonus,omitempty" json:"odds_bonus,omitempty"`
}

// FacultyDef describes an ISCED-F 2013 academic faculty loaded from packs/modern-2026/faculties.yaml.
type FacultyDef struct {
	ID               string              `yaml:"id" json:"id"`
	ISCEDFCode       string              `yaml:"isced_f_code" json:"isced_f_code"`
	PackTier         string              `yaml:"pack_tier" json:"pack_tier"` // "core" | "expanded"
	NameKey          string              `yaml:"name_key" json:"name_key"`
	ShortKey         string              `yaml:"short_key" json:"short_key"`
	AllowedTiers     []string            `yaml:"allowed_tiers" json:"allowed_tiers"`
	DurationMult     float64             `yaml:"duration_mult" json:"duration_mult"`
	TuitionMult      float64             `yaml:"tuition_mult" json:"tuition_mult"`
	MinEduDelta      float64             `yaml:"min_edu_delta" json:"min_edu_delta"`
	SelectivityDelta float64             `yaml:"selectivity_delta" json:"selectivity_delta"`
	SecondaryTracks  map[string]float64  `yaml:"secondary_tracks,omitempty" json:"secondary_tracks,omitempty"`
	FavoredTracks    []string            `yaml:"favored_tracks" json:"favored_tracks"`
	Specializations  []SpecializationDef `yaml:"specializations,omitempty" json:"specializations,omitempty"`
}

// CareerDef defines a pack-driven employment role across dual IC/Management sector ladders and remote tiers.
type CareerDef struct {
	ID               string   `yaml:"id" json:"id"`
	SectorID         string   `yaml:"sector_id" json:"sector_id"`
	TrackID          string   `yaml:"track_id,omitempty" json:"track_id,omitempty"`
	Branch           string   `yaml:"branch,omitempty" json:"branch,omitempty"`       // core | ic | management
	GradeKey         string   `yaml:"grade_key,omitempty" json:"grade_key,omitempty"` // entry, junior, middle, resident, senior, staff, principal, fellow, team_lead, manager, director, vp, partner, chief
	Rung             int      `yaml:"rung,omitempty" json:"rung,omitempty"`
	NextCareerID     string   `yaml:"next_career_id,omitempty" json:"next_career_id,omitempty"`
	NextICCareerID   string   `yaml:"next_ic_career_id,omitempty" json:"next_ic_career_id,omitempty"`
	NextMgmtCareerID string   `yaml:"next_mgmt_career_id,omitempty" json:"next_mgmt_career_id,omitempty"`
	RequiredDegree   string   `yaml:"required_degree,omitempty" json:"required_degree,omitempty"`
	RequiredMajors   []string `yaml:"required_majors,omitempty" json:"required_majors,omitempty"`
	MajorGateMode    string   `yaml:"major_gate_mode,omitempty" json:"major_gate_mode,omitempty"`     // hard | soft | ""
	RequiredCredTag  string   `yaml:"required_cred_tag,omitempty" json:"required_cred_tag,omitempty"` // licensed_md, bar_admitted, etc.
	NameKey          string   `yaml:"name_key" json:"name_key"`
	MinEducation     float64  `yaml:"min_education" json:"min_education"`
	WageMult         float64  `yaml:"wage_mult" json:"wage_mult"`
	BandwidthCost    int      `yaml:"bandwidth_cost" json:"bandwidth_cost"`
	RemoteTier       string   `yaml:"remote_tier" json:"remote_tier"`
	LayoffRisk       float64  `yaml:"layoff_risk,omitempty" json:"layoff_risk,omitempty"`
}

// StoryletChoiceDef defines one player option on a QBN storylet.
// Critical storylets MUST include at least one choice with CostUSD == 0 to guarantee zero soft-locks.
type StoryletChoiceDef struct {
	ID              string        `yaml:"id" json:"id"`
	LabelKey        string        `yaml:"label_key" json:"label_key"`
	CostUSD         kernel.Amount `yaml:"cost_usd" json:"cost_usd"` // 2026 real USD minor units (>= 0)
	CashDeltaUSD    kernel.Amount `yaml:"cash_delta_usd" json:"cash_delta_usd"`
	StressDelta     float64       `yaml:"stress_delta" json:"stress_delta"`
	HealthDelta     float64       `yaml:"health_delta" json:"health_delta"`
	EducationDelta  float64       `yaml:"education_delta" json:"education_delta"`
	ReputationDelta float64       `yaml:"reputation_delta" json:"reputation_delta"`
	CreditDelta     float64       `yaml:"credit_delta" json:"credit_delta"`
	TraitAffinity   []string      `yaml:"trait_affinity,omitempty" json:"trait_affinity,omitempty"`
	TraitConflict   []string      `yaml:"trait_conflict,omitempty" json:"trait_conflict,omitempty"`
	GrantTrait      string        `yaml:"grant_trait,omitempty" json:"grant_trait,omitempty"`
}

// StoryletDef defines a focus-only Quality-Based Narrative (QBN) event loaded from scenario packs.
type StoryletDef struct {
	ID              string              `yaml:"id" json:"id"`
	TitleKey        string              `yaml:"title_key" json:"title_key"`
	BodyKey         string              `yaml:"body_key" json:"body_key"`
	Category        string              `yaml:"category" json:"category"`
	Critical        bool                `yaml:"critical" json:"critical"`
	CooldownTicks   kernel.Tick         `yaml:"cooldown_ticks" json:"cooldown_ticks"`
	MinAge          int                 `yaml:"min_age" json:"min_age"`
	MaxAge          int                 `yaml:"max_age" json:"max_age"`
	MinStress       float64             `yaml:"min_stress" json:"min_stress"`
	MaxHealth       float64             `yaml:"max_health" json:"max_health"` // 0 means unconstrained
	MinNetWorthUSD  kernel.Amount       `yaml:"min_net_worth_usd" json:"min_net_worth_usd"`
	RequireBankrupt bool                `yaml:"require_bankrupt" json:"require_bankrupt"`
	RequireEmployed bool                `yaml:"require_employed" json:"require_employed,omitempty"`
	MaxCareerRung   int                 `yaml:"max_career_rung,omitempty" json:"max_career_rung,omitempty"`
	Weight          float64             `yaml:"weight" json:"weight"`
	Choices         []StoryletChoiceDef `yaml:"choices" json:"choices"`
}
