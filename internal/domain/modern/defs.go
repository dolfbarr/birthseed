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

// CareerDef defines a pack-driven employment role across multi-rung sector ladders and remote tiers.
type CareerDef struct {
	ID             string  `yaml:"id" json:"id"`
	SectorID       string  `yaml:"sector_id" json:"sector_id"`
	TrackID        string  `yaml:"track_id,omitempty" json:"track_id,omitempty"`
	Rung           int     `yaml:"rung,omitempty" json:"rung,omitempty"`
	NextCareerID   string  `yaml:"next_career_id,omitempty" json:"next_career_id,omitempty"`
	RequiredDegree string  `yaml:"required_degree,omitempty" json:"required_degree,omitempty"`
	NameKey        string  `yaml:"name_key" json:"name_key"`
	MinEducation   float64 `yaml:"min_education" json:"min_education"`
	WageMult       float64 `yaml:"wage_mult" json:"wage_mult"`
	BandwidthCost  int     `yaml:"bandwidth_cost" json:"bandwidth_cost"`
	RemoteTier     string  `yaml:"remote_tier" json:"remote_tier"`
	LayoffRisk     float64 `yaml:"layoff_risk,omitempty" json:"layoff_risk,omitempty"`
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
	Weight          float64             `yaml:"weight" json:"weight"`
	Choices         []StoryletChoiceDef `yaml:"choices" json:"choices"`
}
