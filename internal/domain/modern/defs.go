package modern

import "birthseed/internal/kernel"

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
	LifestyleUltra       = "ultra"
)

// Canonical KindMarket asset classes (v0.20.3 / v2.18.0).
const (
	AssetClassSectorEquity = "sector_equity"
	AssetClassIndexETF     = "index_etf"
	AssetClassBalancedFund = "balanced_fund"
	AssetClassTargetDate   = "target_date"
	AssetClassREIT         = "reit"
	AssetClassCompanyStock = "company_stock"
	AssetClassGold         = "gold"
	AssetClassCommodity    = "commodity"
	AssetClassCrypto       = "crypto"
	AssetClassCompanyIPO   = "company_ipo"
)

// NormalizeMarketAssetClass returns the canonical AssetClass for mc.
func NormalizeMarketAssetClass(mc MarketComponent) string {
	if mc.IsCompanyListing {
		return AssetClassCompanyIPO
	}
	if mc.AssetClass != "" {
		return mc.AssetClass
	}
	return AssetClassSectorEquity
}

// IsNonDividendAssetClass reports whether an asset class pays zero cash dividends.
func IsNonDividendAssetClass(assetClass string) bool {
	switch assetClass {
	case AssetClassGold, AssetClassCommodity, AssetClassCrypto:
		return true
	default:
		return false
	}
}

// AssetClassAnnualERP returns the empirical annual arithmetic equity/asset risk premium (above cash/CPI)
// for each tradable KindMarket asset class (DMS Global Investment Returns / Shiller / WGC calibration, v2.2.0 / v2.18.0).
func AssetClassAnnualERP(assetClass string) float64 {
	switch assetClass {
	case AssetClassIndexETF:
		return 0.050
	case AssetClassBalancedFund:
		return 0.036
	case AssetClassTargetDate:
		return 0.042
	case AssetClassREIT:
		return 0.046
	case AssetClassCompanyStock:
		return 0.052
	case AssetClassSectorEquity, AssetClassCompanyIPO:
		return 0.048
	case AssetClassGold:
		return 0.012
	case AssetClassCommodity:
		return 0.015
	case AssetClassCrypto:
		return 0.045
	default:
		return 0.048
	}
}

// Canonical launch modes.
const (
	LaunchModeRandomBirth = "random_birth"
	LaunchModeCustomBirth = "custom_birth"
	LaunchModeScenario    = "scenario"
)

// Canonical career ladder branches and major gate modes (v0.8.0).
const (
	BranchCore       = "core"
	BranchIC         = "ic"
	BranchManagement = "management"

	MajorGateHard = "hard"
	MajorGateSoft = "soft"
)

// Dynamic v0.10.2 interactive storylet IDs triggered explicitly by simulation systems rather than QBN roll.
const (
	StoryletFamilyPovertyWorkPressure = "family_poverty_work_pressure"
	StoryletBereavementMourning       = "bereavement_mourning"
	StoryletStressBreakTier1          = "stress_break_tier_1"
	StoryletStressBreakTier2          = "stress_break_tier_2"
	StoryletStressBreakTier3          = "stress_break_tier_3"
	StoryletDisasterStrike            = "disaster_city_strike"
	StoryletDisasterTsunamiEvac       = "disaster_tsunami_evac"
	StoryletMilestoneBirthday         = "milestone_birthday"
	StoryletSandwichCaregiving        = "sandwich_parent_care"
	StoryletFuneralRites              = "funeral_rites"
	StoryletEstateSiblingDispute      = "estate_sibling_dispute"
	StoryletGapYearCrossroads         = "gap_year_crossroads"
	StoryletUniCrossroadsYouth        = "uni_crossroads_youth"
	StoryletUniCrossroadsAdult        = "uni_crossroads_adult"
	StoryletPauseReflect              = "pause_and_reflect_era"
	StoryletPetLostSearch             = "pet_lost_search"
	StoryletPetLitter                 = "pet_litter_arrival"
	StoryletFosterAgingOut            = "foster_aging_out_crossroads"
	StoryletInLawElderCare            = "inlaw_elder_care_dilemma"
	StoryletMHCrisisIntervention      = "mh_crisis_support_intervention"
	StoryletPersonalTraumaCrisis      = "personal_trauma_crisis"
	StoryletRegionalWarShock          = "regional_war_shock"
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
	ID                       string   `yaml:"id" json:"id"`
	SectorID                 string   `yaml:"sector_id" json:"sector_id"`
	TrackID                  string   `yaml:"track_id,omitempty" json:"track_id,omitempty"`
	Branch                   string   `yaml:"branch,omitempty" json:"branch,omitempty"`       // core | ic | management
	GradeKey                 string   `yaml:"grade_key,omitempty" json:"grade_key,omitempty"` // entry, junior, middle, resident, senior, staff, principal, fellow, team_lead, manager, director, vp, partner, chief
	Rung                     int      `yaml:"rung,omitempty" json:"rung,omitempty"`
	NextCareerID             string   `yaml:"next_career_id,omitempty" json:"next_career_id,omitempty"`
	NextICCareerID           string   `yaml:"next_ic_career_id,omitempty" json:"next_ic_career_id,omitempty"`
	NextMgmtCareerID         string   `yaml:"next_mgmt_career_id,omitempty" json:"next_mgmt_career_id,omitempty"`
	RequiredDegree           string   `yaml:"required_degree,omitempty" json:"required_degree,omitempty"`
	RequiredMajors           []string `yaml:"required_majors,omitempty" json:"required_majors,omitempty"`
	PreferredSpecs           []string `yaml:"preferred_specs,omitempty" json:"preferred_specs,omitempty"`
	MajorGateMode            string   `yaml:"major_gate_mode,omitempty" json:"major_gate_mode,omitempty"`     // hard | soft | ""
	RequiredCredTag          string   `yaml:"required_cred_tag,omitempty" json:"required_cred_tag,omitempty"` // licensed_md, bar_admitted, etc.
	NameKey                  string   `yaml:"name_key" json:"name_key"`
	MinEducation             float64  `yaml:"min_education" json:"min_education"`
	WageMult                 float64  `yaml:"wage_mult" json:"wage_mult"`
	BandwidthCost            int      `yaml:"bandwidth_cost" json:"bandwidth_cost"`
	RemoteTier               string   `yaml:"remote_tier" json:"remote_tier"`
	LayoffRisk               float64  `yaml:"layoff_risk,omitempty" json:"layoff_risk,omitempty"`
	LayoffImmune             bool     `yaml:"layoff_immune,omitempty" json:"layoff_immune,omitempty"`
	RequireSurgicalResidency bool     `yaml:"require_surgical_residency,omitempty" json:"require_surgical_residency,omitempty"`
	RequireCleanRecord       bool     `yaml:"require_clean_record,omitempty" json:"require_clean_record,omitempty"`
	MinAge                   int      `yaml:"min_age,omitempty" json:"min_age,omitempty"`
}

// StoryletChoiceDef defines one player option on a QBN storylet.
// Critical storylets MUST include at least one unblocked choice with CostUSD == 0 to guarantee zero soft-locks.
type StoryletChoiceDef struct {
	ID                     string        `yaml:"id" json:"id"`
	LabelKey               string        `yaml:"label_key" json:"label_key"`
	CostUSD                kernel.Amount `yaml:"cost_usd" json:"cost_usd"` // 2026 real USD minor units (>= 0)
	CashDeltaUSD           kernel.Amount `yaml:"cash_delta_usd" json:"cash_delta_usd"`
	RawUSD                 bool          `yaml:"raw_usd,omitempty" json:"raw_usd,omitempty"` // bypass local PPP scaling for international USD-priced deals
	StressDelta            float64       `yaml:"stress_delta" json:"stress_delta"`
	HealthDelta            float64       `yaml:"health_delta" json:"health_delta"`
	EducationDelta         float64       `yaml:"education_delta" json:"education_delta"`
	ReputationDelta        float64       `yaml:"reputation_delta" json:"reputation_delta"`
	CreditDelta            float64       `yaml:"credit_delta" json:"credit_delta"`
	TraitAffinity          []string      `yaml:"trait_affinity,omitempty" json:"trait_affinity,omitempty"`
	TraitConflict          []string      `yaml:"trait_conflict,omitempty" json:"trait_conflict,omitempty"`
	GrantTrait             string        `yaml:"grant_trait,omitempty" json:"grant_trait,omitempty"`
	TraitGrantChance       float64       `yaml:"trait_grant_chance,omitempty" json:"trait_grant_chance,omitempty"`
	BlocksCongenitalTraits []string      `yaml:"blocks_congenital_traits,omitempty" json:"blocks_congenital_traits,omitempty"`
	ComplianceRiskDelta    float64       `yaml:"compliance_risk_delta,omitempty" json:"compliance_risk_delta,omitempty"`
	FocusMode              string        `yaml:"focus_mode,omitempty" json:"focus_mode,omitempty"`
	SetChronicBurnout      bool          `yaml:"set_chronic_burnout,omitempty" json:"set_chronic_burnout,omitempty"`
	HealthNeglectMonths    int           `yaml:"health_neglect_months,omitempty" json:"health_neglect_months,omitempty"`
	SpawnFriend            bool          `yaml:"spawn_friend,omitempty" json:"spawn_friend,omitempty"`
	AdoptPetSpecies        string        `yaml:"adopt_pet_species,omitempty" json:"adopt_pet_species,omitempty"`
	StartHobbyDiscipline   string        `yaml:"start_hobby_discipline,omitempty" json:"start_hobby_discipline,omitempty"`
	ActivateDatingApp      bool          `yaml:"activate_dating_app,omitempty" json:"activate_dating_app,omitempty"`
	UpgradeHousingRentTier string        `yaml:"upgrade_housing_rent_tier,omitempty" json:"upgrade_housing_rent_tier,omitempty"`
	EnrollSubscriptionID   string        `yaml:"enroll_subscription_id,omitempty" json:"enroll_subscription_id,omitempty"`
	BuyItemDefID           string        `yaml:"buy_item_def_id,omitempty" json:"buy_item_def_id,omitempty"`
	RelStrengthDelta       float64       `yaml:"rel_strength_delta,omitempty" json:"rel_strength_delta,omitempty"`
	EmitReliefShock        string        `yaml:"emit_relief_shock,omitempty" json:"emit_relief_shock,omitempty"`
	PropertyConditionDelta float64       `yaml:"property_condition_delta,omitempty" json:"property_condition_delta,omitempty"`
	BusinessProdDelta      float64       `yaml:"business_prod_delta,omitempty" json:"business_prod_delta,omitempty"`
	SuspendCredTag         string        `yaml:"suspend_cred_tag,omitempty" json:"suspend_cred_tag,omitempty"`
	SuspendCredMonths      int           `yaml:"suspend_cred_months,omitempty" json:"suspend_cred_months,omitempty"`
	RevokeCredTag          string        `yaml:"revoke_cred_tag,omitempty" json:"revoke_cred_tag,omitempty"`
	StripCareer            bool          `yaml:"strip_career,omitempty" json:"strip_career,omitempty"`
	DiscoverAptitudeAxis   string        `yaml:"discover_aptitude_axis,omitempty" json:"discover_aptitude_axis,omitempty"`
	SeedSecretKind         string        `yaml:"seed_secret_kind,omitempty" json:"seed_secret_kind,omitempty"`
	SecretEvidenceDelta    float64       `yaml:"secret_evidence_delta,omitempty" json:"secret_evidence_delta,omitempty"`
	AddTags                []string      `yaml:"add_tags,omitempty" json:"add_tags,omitempty"`
	RemoveTags             []string      `yaml:"remove_tags,omitempty" json:"remove_tags,omitempty"`
	ChainStoryletID        string        `yaml:"chain_storylet_id,omitempty" json:"chain_storylet_id,omitempty"`
	ChainDelayTicks        int           `yaml:"chain_delay_ticks,omitempty" json:"chain_delay_ticks,omitempty"`
	CashDeltaWageMult      float64       `yaml:"cash_delta_wage_mult,omitempty" json:"cash_delta_wage_mult,omitempty"`
	GrantChronicKind       string        `yaml:"grant_chronic_kind,omitempty" json:"grant_chronic_kind,omitempty"`
}

// StoryletDef defines a focus-only Quality-Based Narrative (QBN) event loaded from scenario packs.
type StoryletDef struct {
	ID                           string              `yaml:"id" json:"id"`
	TitleKey                     string              `yaml:"title_key" json:"title_key"`
	BodyKey                      string              `yaml:"body_key" json:"body_key"`
	Category                     string              `yaml:"category" json:"category"`
	Critical                     bool                `yaml:"critical" json:"critical"`
	ManualTrigger                bool                `yaml:"manual_trigger,omitempty" json:"manual_trigger,omitempty"`
	OneShot                      bool                `yaml:"one_shot,omitempty" json:"one_shot,omitempty"`
	CooldownTicks                kernel.Tick         `yaml:"cooldown_ticks" json:"cooldown_ticks"`
	MinAge                       int                 `yaml:"min_age" json:"min_age"`
	MaxAge                       int                 `yaml:"max_age" json:"max_age"` // 0 means unconstrained (supports biotech longevity)
	MinStress                    float64             `yaml:"min_stress" json:"min_stress"`
	MaxHealth                    float64             `yaml:"max_health" json:"max_health"` // 0 means unconstrained
	MinEducation                 float64             `yaml:"min_education,omitempty" json:"min_education,omitempty"`
	MaxEducation                 float64             `yaml:"max_education,omitempty" json:"max_education,omitempty"` // 0 means unconstrained
	MinReputation                float64             `yaml:"min_reputation,omitempty" json:"min_reputation,omitempty"`
	MinResidencyMonths           int                 `yaml:"min_residency_months,omitempty" json:"min_residency_months,omitempty"`
	MinNetWorthUSD               kernel.Amount       `yaml:"min_net_worth_usd" json:"min_net_worth_usd"`
	MaxNetWorthUSD               kernel.Amount       `yaml:"max_net_worth_usd,omitempty" json:"max_net_worth_usd,omitempty"`
	RequireBankrupt              bool                `yaml:"require_bankrupt" json:"require_bankrupt"`
	RequireNotBankrupt           bool                `yaml:"require_not_bankrupt,omitempty" json:"require_not_bankrupt,omitempty"`
	RequireNoPets                bool                `yaml:"require_no_pets,omitempty" json:"require_no_pets,omitempty"`
	RequireHasPets               bool                `yaml:"require_has_pets,omitempty" json:"require_has_pets,omitempty"`
	Frightening                  bool                `yaml:"frightening,omitempty" json:"frightening,omitempty"`
	RequireNoHobbies             bool                `yaml:"require_no_hobbies,omitempty" json:"require_no_hobbies,omitempty"`
	RequireNoPartner             bool                `yaml:"require_no_partner,omitempty" json:"require_no_partner,omitempty"`
	RequireNotOwnsPrimaryHome    bool                `yaml:"require_not_owns_primary_home,omitempty" json:"require_not_owns_primary_home,omitempty"`
	RequireNoVehicle             bool                `yaml:"require_no_vehicle,omitempty" json:"require_no_vehicle,omitempty"`
	RequireHousingModes          []string            `yaml:"require_housing_modes,omitempty" json:"require_housing_modes,omitempty"`
	RequireEmployed              bool                `yaml:"require_employed" json:"require_employed,omitempty"`
	MinCareerRung                int                 `yaml:"min_career_rung,omitempty" json:"min_career_rung,omitempty"`
	MaxCareerRung                int                 `yaml:"max_career_rung,omitempty" json:"max_career_rung,omitempty"`
	RequireNotStudent            bool                `yaml:"require_not_student,omitempty" json:"require_not_student,omitempty"`
	RequireEnrolledSchool        bool                `yaml:"require_enrolled_school,omitempty" json:"require_enrolled_school,omitempty"`
	RequireEnrolledDegree        bool                `yaml:"require_enrolled_degree,omitempty" json:"require_enrolled_degree,omitempty"`
	RequireBusinessOwner         bool                `yaml:"require_business_owner,omitempty" json:"require_business_owner,omitempty"`
	AllowRetired                 bool                `yaml:"allow_retired,omitempty" json:"allow_retired,omitempty"`
	RequireRetired               bool                `yaml:"require_retired,omitempty" json:"require_retired,omitempty"`
	AllowIncarcerated            bool                `yaml:"allow_incarcerated,omitempty" json:"allow_incarcerated,omitempty"`
	RequireIncarcerated          bool                `yaml:"require_incarcerated,omitempty" json:"require_incarcerated,omitempty"`
	AllowConscripted             bool                `yaml:"allow_conscripted,omitempty" json:"allow_conscripted,omitempty"`
	RequireConscripted           bool                `yaml:"require_conscripted,omitempty" json:"require_conscripted,omitempty"`
	RequireRegions               []string            `yaml:"require_regions,omitempty" json:"require_regions,omitempty"`
	RequireISO3s                 []string            `yaml:"require_iso3s,omitempty" json:"require_iso3s,omitempty"`
	RequireMonthIn               []int               `yaml:"require_month_in,omitempty" json:"require_month_in,omitempty"`
	RequireMacroShocks           []string            `yaml:"require_macro_shocks,omitempty" json:"require_macro_shocks,omitempty"`
	MinInflation                 float64             `yaml:"min_inflation,omitempty" json:"min_inflation,omitempty"`
	MaxGDPGrowth                 *float64            `yaml:"max_gdp_growth,omitempty" json:"max_gdp_growth,omitempty"`
	RequireLivingParents         bool                `yaml:"require_living_parents,omitempty" json:"require_living_parents,omitempty"`
	MinParentAge                 int                 `yaml:"min_parent_age,omitempty" json:"min_parent_age,omitempty"`
	RequireHasChildren           bool                `yaml:"require_has_children,omitempty" json:"require_has_children,omitempty"`
	RequireMinorChild            bool                `yaml:"require_minor_child,omitempty" json:"require_minor_child,omitempty"`
	MinChildAge                  int                 `yaml:"min_child_age,omitempty" json:"min_child_age,omitempty"`
	MaxChildAge                  int                 `yaml:"max_child_age,omitempty" json:"max_child_age,omitempty"`
	MinElderCareNeed             string              `yaml:"min_elder_care_need,omitempty" json:"min_elder_care_need,omitempty"`
	RequireOwnsRentalProperty    bool                `yaml:"require_owns_rental_property,omitempty" json:"require_owns_rental_property,omitempty"`
	RequireSectorIDs             []string            `yaml:"require_sector_ids,omitempty" json:"require_sector_ids,omitempty"`
	RequireTrackIDs              []string            `yaml:"require_track_ids,omitempty" json:"require_track_ids,omitempty"`
	MinPublications              int                 `yaml:"min_publications,omitempty" json:"min_publications,omitempty"`
	RequireCivicOffice           bool                `yaml:"require_civic_office,omitempty" json:"require_civic_office,omitempty"`
	MinSyndicateRank             int                 `yaml:"min_syndicate_rank,omitempty" json:"min_syndicate_rank,omitempty"`
	RequireActiveHobby           string              `yaml:"require_active_hobby,omitempty" json:"require_active_hobby,omitempty"`
	MinHobbySkill                float64             `yaml:"min_hobby_skill,omitempty" json:"min_hobby_skill,omitempty"`
	RequireMaritalStatus         string              `yaml:"require_marital_status,omitempty" json:"require_marital_status,omitempty"` // "" | "single" | "married"
	RequirePartnerStage          string              `yaml:"require_partner_stage,omitempty" json:"require_partner_stage,omitempty"`
	MinRelStrain                 float64             `yaml:"min_rel_strain,omitempty" json:"min_rel_strain,omitempty"`
	RequireLDR                   bool                `yaml:"require_ldr,omitempty" json:"require_ldr,omitempty"`
	TargetRole                   string              `yaml:"target_role,omitempty" json:"target_role,omitempty"`
	RequiredOwnedItems           []string            `yaml:"required_owned_items,omitempty" json:"required_owned_items,omitempty"`
	RequiredTags                 []string            `yaml:"required_tags,omitempty" json:"required_tags,omitempty"`
	ForbiddenTags                []string            `yaml:"forbidden_tags,omitempty" json:"forbidden_tags,omitempty"`
	MinDynastyGeneration         int                 `yaml:"min_dynasty_generation,omitempty" json:"min_dynasty_generation,omitempty"`
	RequireFamilyOffice          bool                `yaml:"require_family_office,omitempty" json:"require_family_office,omitempty"`
	BlocksCongenitalTraits       []string            `yaml:"blocks_congenital_traits,omitempty" json:"blocks_congenital_traits,omitempty"`
	RequireHasOwnSecret          bool                `yaml:"require_has_own_secret,omitempty" json:"require_has_own_secret,omitempty"`
	RequireSecretKinds           []string            `yaml:"require_secret_kinds,omitempty" json:"require_secret_kinds,omitempty"`
	MinSecretSeverity            float64             `yaml:"min_secret_severity,omitempty" json:"min_secret_severity,omitempty"`
	RequireHoldsLeverage         bool                `yaml:"require_holds_leverage,omitempty" json:"require_holds_leverage,omitempty"`
	RequireActiveNDA             bool                `yaml:"require_active_nda,omitempty" json:"require_active_nda,omitempty"`
	RequireAnchorKind            string              `yaml:"require_anchor_kind,omitempty" json:"require_anchor_kind,omitempty"`
	MinAnchorAgeYears            int                 `yaml:"min_anchor_age_years,omitempty" json:"min_anchor_age_years,omitempty"`
	RequireExpat                 bool                `yaml:"require_expat,omitempty" json:"require_expat,omitempty"`
	RequireReligions             []string            `yaml:"require_religions,omitempty" json:"require_religions,omitempty"`
	RequireHeritageIDs           []string            `yaml:"require_heritage_ids,omitempty" json:"require_heritage_ids,omitempty"`
	RequireDiasporaNetwork       string              `yaml:"require_diaspora_network,omitempty" json:"require_diaspora_network,omitempty"`
	RequireStateless             bool                `yaml:"require_stateless,omitempty" json:"require_stateless,omitempty"`
	RequireUnregisteredBirth     bool                `yaml:"require_unregistered_birth,omitempty" json:"require_unregistered_birth,omitempty"`
	RequireReturningDay          bool                `yaml:"require_returning_day,omitempty" json:"require_returning_day,omitempty"`
	SuppressInClassroom          bool                `yaml:"suppress_in_classroom,omitempty" json:"suppress_in_classroom,omitempty"`
	RequireTraditionalLivelihood bool                `yaml:"require_traditional_livelihood,omitempty" json:"require_traditional_livelihood,omitempty"`
	RequireBilateralFriction     bool                `yaml:"require_bilateral_friction,omitempty" json:"require_bilateral_friction,omitempty"`
	RequireMultipleBirth         bool                `yaml:"require_multiple_birth,omitempty" json:"require_multiple_birth,omitempty"`
	Weight                       float64             `yaml:"weight" json:"weight"`
	Choices                      []StoryletChoiceDef `yaml:"choices" json:"choices"`
}

// DefaultStoryletTraitGrantChance is used when a choice sets GrantTrait with no explicit probability.
const DefaultStoryletTraitGrantChance = 0.40

// EffectiveTraitGrantChance returns the calibrated trait acquisition probability in [0, 1].
func (c StoryletChoiceDef) EffectiveTraitGrantChance() float64 {
	if c.GrantTrait == "" {
		return 0
	}
	if c.TraitGrantChance > 0 {
		if c.TraitGrantChance > 1 {
			return 1
		}
		return c.TraitGrantChance
	}
	return DefaultStoryletTraitGrantChance
}

// HasCongenitalOrMobilityBlock reports whether any trait in blocked matches congenitalTraits
// or (when CongLame is listed) trauma-acquired mobility impairment.
func HasCongenitalOrMobilityBlock(blocked, congenital []string, acquiredMobility bool) bool {
	for _, tr := range blocked {
		if HasTrait(congenital, tr) {
			return true
		}
		if tr == CongLame && acquiredMobility {
			return true
		}
	}
	return false
}

// IsBlockedByCongenital reports whether any trait in BlocksCongenitalTraits disables this choice.
func (c StoryletChoiceDef) IsBlockedByCongenital(congenital []string) bool {
	return HasCongenitalOrMobilityBlock(c.BlocksCongenitalTraits, congenital, false)
}

// IsBlockedByMobilityOrCongenital reports whether congenital traits or acquired mobility impairment disable this choice.
func (c StoryletChoiceDef) IsBlockedByMobilityOrCongenital(congenital []string, hc *HealthComponent) bool {
	acq := hc != nil && hc.AcquiredMobilityImpaired
	return HasCongenitalOrMobilityBlock(c.BlocksCongenitalTraits, congenital, acq)
}
