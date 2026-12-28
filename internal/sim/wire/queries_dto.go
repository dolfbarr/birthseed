package wire

import "birthseed/internal/kernel"

// InterruptChoiceDTO describes one interactive decision option on a blocking modal interrupt.
type InterruptChoiceDTO struct {
	ID             string        `json:"id"`
	Label          LocalizedText `json:"label"`
	Cost           *MoneyDTO     `json:"cost,omitempty"`
	StressHint     float64       `json:"stress_hint,omitempty"`
	Disabled       bool          `json:"disabled,omitempty"`
	DisabledReason string        `json:"disabled_reason,omitempty"`
}

// InterruptDTO is a transport-safe pending interrupt payload.
type InterruptDTO struct {
	ID                   string               `json:"id"`
	Kind                 string               `json:"kind"`
	Tick                 kernel.Tick          `json:"tick"`
	Title                LocalizedText        `json:"title"`
	Body                 LocalizedText        `json:"body"`
	Choices              []InterruptChoiceDTO `json:"choices,omitempty"`
	StoryID              string               `json:"story_id,omitempty"`
	ActorID              EntityIDStr          `json:"actor_id,omitempty"`
	DismissOk            bool                 `json:"dismiss_ok,omitempty"`
	AutopilotPauseReason *LocalizedText       `json:"autopilot_pause_reason,omitempty"`
}

// OpportunityDTO is a transport-safe time-bounded opportunity card.
type OpportunityDTO struct {
	ID          string        `json:"id"`
	Kind        string        `json:"kind"`
	Title       LocalizedText `json:"title"`
	Summary     LocalizedText `json:"summary,omitempty"`
	Pinned      bool          `json:"pinned,omitempty"`
	ExpiresTick kernel.Tick   `json:"expires_tick"`
	Pay         *MoneyDTO     `json:"pay,omitempty"`
	CityName    string        `json:"city_name,omitempty"`
	CareerID    string        `json:"career_id,omitempty"`
}

// VitalContributorDTO explains one additive driver on a vital bar (health, stress, social, etc.).
type VitalContributorDTO struct {
	Label      LocalizedText `json:"label"`
	Category   string        `json:"category"`
	Unit       string        `json:"unit,omitempty"`
	Group      string        `json:"group,omitempty"`
	Delta      float64       `json:"delta"`
	Direction  string        `json:"direction"` // "positive" | "negative" | "neutral"
	Mitigation string        `json:"mitigation,omitempty"`
}

// VitalBarDTO summarizes one vital gauge with its top causality contributors.
type VitalBarDTO struct {
	ID           string                `json:"id"`
	Label        LocalizedText         `json:"label"`
	Value        float64               `json:"value"`
	BaseValue    float64               `json:"base_value,omitempty"`
	NetMonthly   float64               `json:"net_monthly,omitempty"`
	TargetValue  float64               `json:"target_value,omitempty"`
	Max          float64               `json:"max"`
	Status       string                `json:"status"` // "healthy" | "caution" | "critical"
	Contributors []VitalContributorDTO `json:"contributors,omitempty"`
}

// VitalRemediationDTO describes an actionable 1-click remediation offered in the Vital Diagnostics inspector (v2.7.0).
type VitalRemediationDTO struct {
	ActionID    string `json:"action_id"`
	Label       string `json:"label"`
	Subtitle    string `json:"subtitle,omitempty"`
	CommandType string `json:"command_type"`
	PayloadJSON string `json:"payload_json,omitempty"`
	Available   bool   `json:"available"`
	Urgent      bool   `json:"urgent,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

// VitalTraumaDTO projects an active decaying psychological trauma for desktop Vital Inspector parity with TUI [W].
type VitalTraumaDTO struct {
	Label           string  `json:"label"`
	RemainingLoad   float64 `json:"remaining_load"`
	RemainingMonths int     `json:"remaining_months"`
	BWPenalty       int     `json:"bw_penalty,omitempty"`
}

// VitalAfterglowDTO projects an active positive hedonic afterglow for desktop Vital Inspector parity.
type VitalAfterglowDTO struct {
	Label           string  `json:"label"`
	Delta           float64 `json:"delta"`
	RemainingMonths int     `json:"remaining_months"`
}

// VitalShockDTO projects a recent health/stress Chronicle shock for desktop Vital Inspector parity.
type VitalShockDTO struct {
	Tick     kernel.Tick `json:"tick"`
	Date     string      `json:"date"`
	Category string      `json:"category"`
	Tone     string      `json:"tone"`
	Text     string      `json:"text"`
	Cause    string      `json:"cause,omitempty"`
}

// VitalModDTO projects a live ModifierStack entry affecting a vital or efficiency stat.
type VitalModDTO struct {
	SourceText  string  `json:"source_text"`
	Op          string  `json:"op"`
	Value       float64 `json:"value"`
	ExpiresText string  `json:"expires_text,omitempty"`
}

// VitalStatusDTO is returned by query.vital_status.
type VitalStatusDTO struct {
	Tick                  kernel.Tick           `json:"tick"`
	Date                  string                `json:"date"`
	AgeYears              int                   `json:"age_years"`
	Alive                 bool                  `json:"alive"`
	LifeStage             string                `json:"life_stage"`
	BioAge                float64               `json:"bio_age,omitempty"`
	BioAgeOffset          float64               `json:"bio_age_offset,omitempty"`
	BioAgeDelta           float64               `json:"bio_age_delta,omitempty"`
	HabitBioAgeYears      float64               `json:"habit_bio_age_years,omitempty"`
	ChronicBioAgeYears    float64               `json:"chronic_bio_age_years,omitempty"`
	PhysiqueWearMult      float64               `json:"physique_wear_mult,omitempty"`
	HealthRegimeText      string                `json:"health_regime_text,omitempty"`
	HasHomeMedicalMonitor bool                  `json:"has_home_medical_monitor,omitempty"`
	HealthNetMonthly      float64               `json:"health_net_monthly,omitempty"`
	StressNetMonthly      float64               `json:"stress_net_monthly,omitempty"`
	StressEquilibrium     float64               `json:"stress_equilibrium,omitempty"`
	WorkLifeAmbient       float64               `json:"work_life_ambient,omitempty"`
	NonSuppressibleFloor  float64               `json:"non_suppressible_floor,omitempty"`
	RecoveryFloor         float64               `json:"recovery_floor,omitempty"`
	IsRecoveryMode        bool                  `json:"is_recovery_mode,omitempty"`
	PassiveAttenPct       float64               `json:"passive_atten_pct,omitempty"`
	MainReliefPerMonth    float64               `json:"main_relief_per_month,omitempty"`
	StressGainMult        float64               `json:"stress_gain_mult,omitempty"`
	StressRecoverMult     float64               `json:"stress_recover_mult,omitempty"`
	CrisisAdaptation      float64               `json:"crisis_adaptation,omitempty"`
	StrainLevel           int                   `json:"strain_level,omitempty"`
	ChronicBurnout        bool                  `json:"chronic_burnout,omitempty"`
	OverloadStressMonthly float64               `json:"overload_stress_monthly,omitempty"`
	EfficiencyMult        float64               `json:"efficiency_mult,omitempty"`
	NextStressThreshold   float64               `json:"next_stress_threshold,omitempty"`
	CopingSummary         LocalizedText         `json:"coping_summary,omitempty"`
	CopingTraits          []string              `json:"coping_traits,omitempty"`
	Bars                  []VitalBarDTO         `json:"bars"`
	Conditions            []string              `json:"conditions,omitempty"`
	FloorDrivers          []VitalContributorDTO `json:"floor_drivers,omitempty"`
	StressMonthlyDrivers  []VitalContributorDTO `json:"stress_monthly_drivers,omitempty"`
	BufferSources         []VitalContributorDTO `json:"buffer_sources,omitempty"`
	EfficiencyDrivers     []VitalContributorDTO `json:"efficiency_drivers,omitempty"`
	BandwidthCapDrivers   []VitalContributorDTO `json:"bandwidth_cap_drivers,omitempty"`
	HealthModifiers       []VitalModDTO         `json:"health_modifiers,omitempty"`
	StressModifiers       []VitalModDTO         `json:"stress_modifiers,omitempty"`
	ActiveTraumas         []VitalTraumaDTO      `json:"active_traumas,omitempty"`
	ActiveAfterglows      []VitalAfterglowDTO   `json:"active_afterglows,omitempty"`
	RecentShocks          []VitalShockDTO       `json:"recent_shocks,omitempty"`
	ResilienceScore       float64               `json:"resilience_score,omitempty"`
	ReliefHabituation     []VitalContributorDTO `json:"relief_habituation,omitempty"`
	Remediations          []VitalRemediationDTO `json:"remediations,omitempty"`
}

// OverviewDTO is the transport-safe primary character dossier and HUD snapshot.
type OverviewDTO struct {
	TimelineID                 string            `json:"timeline_id"`
	ActorID                    EntityIDStr       `json:"actor_id"`
	FullName                   string            `json:"full_name"`
	AgeYears                   int               `json:"age_years"`
	LifeStage                  string            `json:"life_stage,omitempty"`
	BiologicalSex              string            `json:"biological_sex,omitempty"`
	GenderIdentity             string            `json:"gender_identity,omitempty"`
	RomanticOrientation        string            `json:"romantic_orientation,omitempty"`
	PronounPolicy              string            `json:"pronoun_policy,omitempty"`
	ChildhoodActivity          string            `json:"childhood_activity,omitempty"`
	YouthAllowancePolicy       string            `json:"youth_allowance_policy,omitempty"`
	RetirementPursuit          string            `json:"retirement_pursuit,omitempty"`
	Alive                      bool              `json:"alive"`
	Tick                       kernel.Tick       `json:"tick"`
	Date                       string            `json:"date"`
	Cadence                    string            `json:"cadence"`
	Focus                      string            `json:"focus"`
	CountryISO3                string            `json:"country_iso3"`
	CountryName                string            `json:"country_name"`
	CityDefID                  string            `json:"city_def_id"`
	CityName                   string            `json:"city_name"`
	Currency                   kernel.ResourceID `json:"currency"`
	ReserveCurrency            kernel.ResourceID `json:"reserve_currency"`
	CashLocal                  MoneyDTO          `json:"cash_local"`
	NetWorthReserve            MoneyDTO          `json:"net_worth_reserve"`
	MonthlyIncome              MoneyDTO          `json:"monthly_income"`
	MonthlyExpenses            MoneyDTO          `json:"monthly_expenses"`
	Health                     float64           `json:"health"`
	Stress                     float64           `json:"stress"`
	Happiness                  float64           `json:"happiness"`
	Education                  float64           `json:"education"`
	Reputation                 float64           `json:"reputation"`
	SocialCapital              float64           `json:"social_capital"`
	BandwidthUsed              int               `json:"bandwidth_used"`
	BandwidthTotal             int               `json:"bandwidth_total"`
	CareerTitle                string            `json:"career_title,omitempty"`
	LifestyleTier              string            `json:"lifestyle_tier,omitempty"`
	HousingMode                string            `json:"housing_mode,omitempty"`
	MaritalStatus              string            `json:"marital_status,omitempty"`
	IronmanMode                bool              `json:"ironman_mode,omitempty"`
	ScenarioID                 string            `json:"scenario_id,omitempty"`
	ScenarioStatus             string            `json:"scenario_status,omitempty"`
	ScenarioMedal              string            `json:"scenario_medal,omitempty"`
	PendingInterrupts          int               `json:"pending_interrupts"`
	Opportunities              int               `json:"opportunities"`
	CustomNickname             string            `json:"custom_nickname,omitempty"`
	CustomEpitaph              string            `json:"custom_epitaph,omitempty"`
	DisplayPriceBasis          string            `json:"display_price_basis,omitempty"`
	PriceBasisDeflator         float64           `json:"price_basis_deflator,omitempty"`
	DisplayCurrencyCode        string            `json:"display_currency_code,omitempty"`
	DisplayCurrencySymbol      string            `json:"display_currency_symbol,omitempty"`
	DisplayPerLocalFX          float64           `json:"display_per_local_fx,omitempty"`
	DisplayPerReserveFX        float64           `json:"display_per_reserve_fx,omitempty"`
	SeasonalWeatherLabel       string            `json:"seasonal_weather_label,omitempty"`
	SeasonalWeatherKey         string            `json:"seasonal_weather_key,omitempty"`
	SeasonalTempC              int               `json:"seasonal_temp_c,omitempty"`
	StarredChronicleSeqs       []uint64          `json:"starred_chronicle_seqs,omitempty"`
	DiscoveredGifts            []string          `json:"discovered_gifts,omitempty"`
	DiscoveredGiftLabels       []string          `json:"discovered_gift_labels,omitempty"`
	ChildhoodDreamTrack        string            `json:"childhood_dream_track,omitempty"`
	ChildhoodDreamLabel        string            `json:"childhood_dream_label,omitempty"`
	ChildhoodDreamFulfilled    bool              `json:"childhood_dream_fulfilled,omitempty"`
	TemperamentSurgency        int               `json:"temperament_surgency,omitempty"`
	TemperamentNegAff          int               `json:"temperament_neg_aff,omitempty"`
	TemperamentEffCtrl         int               `json:"temperament_eff_ctrl,omitempty"`
	BirthRegistered            bool              `json:"birth_registered"`
	StatelessCohortID          string            `json:"stateless_cohort_id,omitempty"`
	StatelessCohortLabel       string            `json:"stateless_cohort_label,omitempty"`
	SocialStratum              string            `json:"social_stratum,omitempty"`
	SocialStratumLabel         string            `json:"social_stratum_label,omitempty"`
	TraditionalLivelihoodID    string            `json:"traditional_livelihood_id,omitempty"`
	TraditionalLivelihoodLabel string            `json:"traditional_livelihood_label,omitempty"`
	AdminRegion                string            `json:"admin_region,omitempty"`
	SettlementTier             string            `json:"settlement_tier,omitempty"`
	PM25AnnualUgM3             float64           `json:"pm25_annual_ug_m3,omitempty"`
	PowerOutageMonthlyAvg      float64           `json:"power_outage_monthly_avg,omitempty"`
	WASHSafeWaterPct           float64           `json:"wash_safe_water_pct,omitempty"`
	WildfireHazardPct          int               `json:"wildfire_hazard_pct,omitempty"`
	ActiveWarKind              string            `json:"active_war_kind,omitempty"`
	BirthMonth                 int               `json:"birth_month,omitempty"`
	Zygosity                   string            `json:"zygosity,omitempty"`
	MultipleBirthGroupID       uint64            `json:"multiple_birth_group_id,string,omitempty"`
	BirthOrderInMultiple       int               `json:"birth_order_in_multiple,omitempty"`
	MenarcheOccurred           bool              `json:"menarche_occurred,omitempty"`
	VoiceBreakOccurred         bool              `json:"voice_break_occurred,omitempty"`
	MenopauseOccurred          bool              `json:"menopause_occurred,omitempty"`
	SurgicalMenopause          bool              `json:"surgical_menopause,omitempty"`
	HRTActive                  bool              `json:"hrt_active,omitempty"`
	FamilyStructure            string            `json:"family_structure,omitempty"`
	SecondaryTrackID           string            `json:"secondary_track_id,omitempty"`
	MagnetSchool               string            `json:"magnet_school,omitempty"`
	NationalExamScore          float64           `json:"national_exam_score,omitempty"`
	ExamRetakeMonthsLeft       int               `json:"exam_retake_months_left,omitempty"`
	EnrolledStudyMode          string            `json:"enrolled_study_mode,omitempty"`
	HIndex                     int               `json:"h_index,omitempty"`
	MilitaryServiceMonths      int               `json:"military_service_months,omitempty"`
	MilitaryAcademyActive      bool              `json:"military_academy_active,omitempty"`
	MilitaryPensionVested      bool              `json:"military_pension_vested,omitempty"`
	BankingTier                string            `json:"banking_tier,omitempty"`
	PaymentRailTag             string            `json:"payment_rail_tag,omitempty"`
	ShelterStage               string            `json:"shelter_stage,omitempty"`
	CommuteMode                string            `json:"commute_mode,omitempty"`
	CommuteZone                string            `json:"commute_zone,omitempty"`
	SelfBuildStage             int               `json:"self_build_stage,omitempty"`
	FoundationChairRole        bool              `json:"foundation_chair_role,omitempty"`
	Moodlets                   []MoodletChipDTO  `json:"moodlets,omitempty"`
	RoutineAlloc               *[6]uint8         `json:"routine_alloc,omitempty"`
	WorkFTEPct                 int               `json:"work_fte_pct,omitempty"`
	WBLScore                   float64           `json:"wbl_score,omitempty"`
	SIGIScore                  float64           `json:"sigi_score,omitempty"`
	FemaleEduBanned            bool              `json:"female_edu_banned,omitempty"`
	GuardianshipActive         bool              `json:"guardianship_active,omitempty"`
	COBRACoverageKind          string            `json:"cobra_coverage_kind,omitempty"`
	COBRAMonthsLeft            int               `json:"cobra_months_left,omitempty"`
	StudentLoanPlan            string            `json:"student_loan_plan,omitempty"`
	PSLFMonths                 int               `json:"pslf_months,omitempty"`
	FrozenDepositLocal         *MoneyDTO         `json:"frozen_deposit_local,omitempty"`
	PublicHousingQueue         string            `json:"public_housing_queue,omitempty"`
	PublicHousingTicks         int               `json:"public_housing_ticks,omitempty"`
	UndergroundStudyCount      int               `json:"underground_study_count,omitempty"`
	TrailingSpouseEAD          bool              `json:"trailing_spouse_ead,omitempty"`
	HagueConsentObtained       bool              `json:"hague_consent_obtained,omitempty"`
	NationalRegimeFlags        []string          `json:"national_regime_flags,omitempty"`
}

// MoodletChipDTO is a compact transport-safe situational emotional weather chip (v2.23.0 O2).
type MoodletChipDTO struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Label      string `json:"label"`
	Valence    int    `json:"valence"`
	MonthsLeft int    `json:"months_left"`
}

// ChronicleEntryWireDTO is a single localized chronicle entry for cursor-paginated feeds.
type ChronicleEntryWireDTO struct {
	Seq        uint64      `json:"seq"`
	Tick       kernel.Tick `json:"tick"`
	Date       string      `json:"date"`
	ActorID    EntityIDStr `json:"actor_id,omitempty"`
	Category   string      `json:"category"`
	Key        string      `json:"key"`
	Text       string      `json:"text"`
	Cause      string      `json:"cause,omitempty"`
	Scope      string      `json:"scope,omitempty"`
	Sentiment  string      `json:"sentiment,omitempty"`
	Importance string      `json:"importance,omitempty"`
	Domain     string      `json:"domain,omitempty"`
	WorldNews  bool        `json:"world_news,omitempty"`
	CountryID  EntityIDStr `json:"country_id,omitempty"`
}

// ChroniclePageDTO is returned by query.chronicle.
type ChroniclePageDTO struct {
	Entries     []ChronicleEntryWireDTO `json:"entries"`
	HasMore     bool                    `json:"has_more"`
	NextBefore  uint64                  `json:"next_before,omitempty"`
	TotalStored int                     `json:"total_stored,omitempty"`
}

// MarketRowDTO represents one tradable security in query.markets.
type MarketRowDTO struct {
	EntityID      EntityIDStr       `json:"entity_id"`
	DefID         string            `json:"def_id"`
	Ticker        string            `json:"ticker"`
	Name          string            `json:"name"`
	CountryISO3   string            `json:"country_iso3"`
	SectorID      string            `json:"sector_id"`
	AssetClass    string            `json:"asset_class"`
	Currency      kernel.ResourceID `json:"currency"`
	Price         MoneyDTO          `json:"price"`
	Change1MPct   float64           `json:"change_1m_pct"`
	DividendYield float64           `json:"dividend_yield"`
	Volatility    float64           `json:"volatility"`
	HeldShares    int64             `json:"held_shares,string,omitempty"`
}

// HoldingRowDTO represents one portfolio holding in query.portfolio.
type HoldingRowDTO struct {
	MarketID      EntityIDStr `json:"market_id"`
	Ticker        string      `json:"ticker"`
	Name          string      `json:"name"`
	Shares        int64       `json:"shares,string"`
	AvgCost       MoneyDTO    `json:"avg_cost"`
	MarketValue   MoneyDTO    `json:"market_value"`
	UnrealizedPnL MoneyDTO    `json:"unrealized_pnl"`
	ReturnPct     float64     `json:"return_pct"`
}

// PortfolioDTO is returned by query.portfolio.
type PortfolioDTO struct {
	TotalEquityValue MoneyDTO        `json:"total_equity_value"`
	TotalCashReserve MoneyDTO        `json:"total_cash_reserve"`
	TotalDebtReserve MoneyDTO        `json:"total_debt_reserve"`
	NetWorthReserve  MoneyDTO        `json:"net_worth_reserve"`
	Holdings         []HoldingRowDTO `json:"holdings,omitempty"`
	WealthTrajectory []TrajectoryPt  `json:"wealth_trajectory,omitempty"`
}

// TrajectoryPt is one time-series point for SVG wealth/health/macro charts in desktop clients.
type TrajectoryPt struct {
	Tick    kernel.Tick `json:"tick"`
	Label   string      `json:"label"`
	Value   float64     `json:"value"`
	Display string      `json:"display,omitempty"`
	Health  float64     `json:"health,omitempty"`
	Stress  float64     `json:"stress,omitempty"`
	CashUSD float64     `json:"cash_usd,omitempty"`
	DebtUSD float64     `json:"debt_usd,omitempty"`
}

// TelemetryPointDTO is one numeric time-series observation from telemetry_monthly (v2.3.0 S1).
type TelemetryPointDTO struct {
	Tick  kernel.Tick `json:"tick"`
	Value float64     `json:"value"`
}

// TelemetrySeriesDTO is returned by query.telemetry for multi-metric desktop charts (v2.3.0 S1).
type TelemetrySeriesDTO struct {
	TimelineID string                         `json:"timeline_id"`
	EntityID   EntityIDStr                    `json:"entity_id"`
	Series     map[string][]TelemetryPointDTO `json:"series"`
}

// CharacterBenchmarkRowDTO is one peer/country/global percentile row (v2.3.0 S10).
type CharacterBenchmarkRowDTO struct {
	MetricID     string  `json:"metric_id"`
	Label        string  `json:"label"`
	ValueText    string  `json:"value_text"`
	CohortPct    float64 `json:"cohort_pct"`
	CountryPct   float64 `json:"country_pct"`
	GlobalPct    float64 `json:"global_pct"`
	PeerCount    int     `json:"peer_count"`
	SummaryLabel string  `json:"summary_label"`
}

// CharacterBenchmarksDTO is returned by query.benchmarks (v2.3.0 S10).
type CharacterBenchmarksDTO struct {
	CountryISO3 string                     `json:"country_iso3"`
	AgeYears    int                        `json:"age_years"`
	Rows        []CharacterBenchmarkRowDTO `json:"rows"`
}

// HallOfFameRowDTO is one archived past-life milestone returned by query.hall_of_fame (v2.3.0 S9).
type HallOfFameRowDTO struct {
	ID                string   `json:"id"`
	TimelineID        string   `json:"timeline_id"`
	FullName          string   `json:"full_name"`
	BirthCountryISO3  string   `json:"birth_country_iso3"`
	FinalCountryISO3  string   `json:"final_country_iso3"`
	BirthYear         int      `json:"birth_year"`
	EndYear           int      `json:"end_year"`
	AgeYears          int      `json:"age_years"`
	Outcome           string   `json:"outcome"`
	ScenarioID        string   `json:"scenario_id,omitempty"`
	ScenarioMedal     string   `json:"scenario_medal,omitempty"`
	IsIronman         bool     `json:"is_ironman,omitempty"`
	VerifiedIronman   bool     `json:"verified_ironman,omitempty"`
	DynastyGeneration int      `json:"dynasty_generation"`
	FinalNetWorth     MoneyDTO `json:"final_net_worth"`
	PeakNetWorth      MoneyDTO `json:"peak_net_worth"`
	ChildrenCount     int      `json:"children_count,omitempty"`
	CountriesLived    int      `json:"countries_lived,omitempty"`
	BusinessesFounded int      `json:"businesses_founded,omitempty"`
	PeakEducation     float64  `json:"peak_education,omitempty"`
	PeakReputation    float64  `json:"peak_reputation,omitempty"`
	TotalWorkMonths   int      `json:"total_work_months,omitempty"`
	AxisHorizon       int8     `json:"axis_horizon,omitempty"`
	AxisVenture       int8     `json:"axis_venture,omitempty"`
	AxisDevotion      int8     `json:"axis_devotion,omitempty"`
	AxisPurpose       int8     `json:"axis_purpose,omitempty"`
	ArchetypeID       string   `json:"archetype_id,omitempty"`
	Highlights        []string `json:"highlights,omitempty"`
}

// WorldCitySummaryDTO describes one destination city inside a country inspector card (PT-63/PT-64).
type WorldCitySummaryDTO struct {
	EntityID       EntityIDStr `json:"entity_id,omitempty"`
	DefID          string      `json:"def_id"`
	Name           string      `json:"name"`
	COLIndex       float64     `json:"col_index,omitempty"`
	MedianWageText string      `json:"median_wage_text,omitempty"`
	MoveMonths     int         `json:"move_months,omitempty"`
}

// WorldCountryRowDTO summarizes one country for query.world_map & Stitch Country Inspector (PT-63/PT-64).
type WorldCountryRowDTO struct {
	EntityID        EntityIDStr           `json:"entity_id,omitempty"`
	ISO3            string                `json:"iso3"`
	Name            string                `json:"name"`
	CountryName     string                `json:"country_name,omitempty"`
	Region          string                `json:"region"`
	Currency        kernel.ResourceID     `json:"currency"`
	Active          bool                  `json:"active"`
	GDPGrowth       float64               `json:"gdp_growth"`
	GDPPerCapitaUSD float64               `json:"gdp_per_capita_usd,omitempty"`
	COLIndex        float64               `json:"col_index,omitempty"`
	EffectiveTaxPct float64               `json:"effective_tax_pct,omitempty"`
	HealthcareScore int                   `json:"healthcare_score,omitempty"`
	SafetyScore     int                   `json:"safety_score,omitempty"`
	Inflation       float64               `json:"inflation"`
	PolicyRate      float64               `json:"policy_rate"`
	Unemployment    float64               `json:"unemployment"`
	Stability       float64               `json:"stability"`
	IncomeTax       float64               `json:"income_tax"`
	CitiesCount     int                   `json:"cities_count"`
	VisaStatus      string                `json:"visa_status,omitempty"`
	VisaFreeCount   int                   `json:"visa_free_count,omitempty"`
	ActiveVisas     []string              `json:"active_visas,omitempty"`
	Passports       []string              `json:"passports,omitempty"`
	Cities          []WorldCitySummaryDTO `json:"cities,omitempty"`
}

// CompatFactorDTO represents one scored compatibility dimension between the protagonist and an NPC (UP-37).
type CompatFactorDTO struct {
	Key       string  `json:"key"`
	Label     string  `json:"label"`
	Delta     float64 `json:"delta"`
	DeltaText string  `json:"delta_text"`
}

// ContactActionDTO represents one contextually available social action on an NPC (UP-39).
type ContactActionDTO struct {
	CommandType string `json:"command_type"`
	Label       string `json:"label"`
	Detail      string `json:"detail,omitempty"`
}

// SocialContactDTO summarizes one family/social contact for query.social and WorkstationBundle.
type SocialContactDTO struct {
	EntityID              EntityIDStr        `json:"entity_id"`
	FullName              string             `json:"full_name"`
	Relation              string             `json:"relation"`
	RelationLabel         string             `json:"relation_label,omitempty"`
	Category              string             `json:"category,omitempty"`
	CategoryText          string             `json:"category_text,omitempty"`
	Stage                 string             `json:"stage,omitempty"`
	StageText             string             `json:"stage_text,omitempty"`
	Origin                string             `json:"origin,omitempty"`
	OriginText            string             `json:"origin_text,omitempty"`
	Nationality           string             `json:"nationality,omitempty"`
	Gender                string             `json:"gender,omitempty"`
	GenderText            string             `json:"gender_text,omitempty"`
	Orientation           string             `json:"orientation,omitempty"`
	OrientationText       string             `json:"orientation_text,omitempty"`
	AgeYears              int                `json:"age_years"`
	Alive                 bool               `json:"alive"`
	Affinity              float64            `json:"affinity"`
	Trust                 float64            `json:"trust"`
	Romance               float64            `json:"romance,omitempty"`
	Strain                float64            `json:"strain,omitempty"`
	Compatibility         float64            `json:"compatibility,omitempty"`
	CompatUncertainty     float64            `json:"compat_uncertainty,omitempty"`
	CompatTier            string             `json:"compat_tier,omitempty"`
	CompatTierText        string             `json:"compat_tier_text,omitempty"`
	CompatFactors         []CompatFactorDTO  `json:"compat_factors,omitempty"`
	IsRomanticEligible    bool               `json:"is_romantic_eligible,omitempty"`
	IsSameCity            bool               `json:"is_same_city,omitempty"`
	IsLDR                 bool               `json:"is_ldr,omitempty"`
	StatedIntent          string             `json:"stated_intent,omitempty"`
	StatedIntentText      string             `json:"stated_intent_text,omitempty"`
	MonthsInStage         int                `json:"months_in_stage,omitempty"`
	MonthsInRomance       int                `json:"months_in_romance,omitempty"`
	CanMarryDirect        bool               `json:"can_marry_direct,omitempty"`
	HasPrenup             bool               `json:"has_prenup,omitempty"`
	InCounseling          bool               `json:"in_counseling,omitempty"`
	HasActiveDispute      bool               `json:"has_active_dispute,omitempty"`
	DisputeTopic          string             `json:"dispute_topic,omitempty"`
	DisputeTopicText      string             `json:"dispute_topic_text,omitempty"`
	RelMode               string             `json:"rel_mode,omitempty"`
	RelModeText           string             `json:"rel_mode_text,omitempty"`
	Circle                string             `json:"circle,omitempty"`
	PinLevel              string             `json:"pin_level,omitempty"`
	PinLevelText          string             `json:"pin_level_text,omitempty"`
	ReachTier             string             `json:"reach_tier,omitempty"`
	ReachTierText         string             `json:"reach_tier_text,omitempty"`
	Influence             float64            `json:"influence,omitempty"`
	FavorBalance          float64            `json:"favor_balance,omitempty"`
	RivalryScore          float64            `json:"rivalry_score,omitempty"`
	Occupation            string             `json:"occupation,omitempty"`
	SchoolStatus          string             `json:"school_status,omitempty"`
	Traits                []string           `json:"traits,omitempty"`
	TraitsText            []string           `json:"traits_text,omitempty"`
	FinancesText          string             `json:"finances_text,omitempty"`
	HeritageInline        string             `json:"heritage_inline,omitempty"`
	BeliefSummary         string             `json:"belief_summary,omitempty"`
	HostLawChip           string             `json:"host_law_chip,omitempty"`
	CoParentName          string             `json:"co_parent_name,omitempty"`
	CityName              string             `json:"city_name,omitempty"`
	DeathCause            string             `json:"death_cause,omitempty"`
	DeathYear             int                `json:"death_year,omitempty"`
	IsHeirTarget          bool               `json:"is_heir_target,omitempty"`
	TypologyFogTier       int                `json:"typology_fog_tier,omitempty"`
	TypologyBadge         string             `json:"typology_badge,omitempty"`
	TypologyColorHex      string             `json:"typology_color_hex,omitempty"`
	TypologyArchetype     string             `json:"typology_archetype,omitempty"`
	TypologyArchetypeName string             `json:"typology_archetype_name,omitempty"`
	TypologyAxes          []int8             `json:"typology_axes,omitempty"`
	AvailableActions      []ContactActionDTO `json:"available_actions,omitempty"`
}

// LedgerRowDTO summarizes one currency balance for query.ledger.
type LedgerRowDTO struct {
	Resource kernel.ResourceID `json:"resource"`
	Balance  MoneyDTO          `json:"balance"`
	FXRate   float64           `json:"fx_rate"`
}

// ScenarioRowDTO summarizes one playable scenario for query.scenarios.
type ScenarioRowDTO struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Summary    string `json:"summary"`
	Difficulty string `json:"difficulty"`
	Category   string `json:"category"`
	Active     bool   `json:"active,omitempty"`
	Status     string `json:"status,omitempty"`
	Medal      string `json:"medal,omitempty"`
}

// UIVisibilityDTO is the single-source progressive disclosure contract shared by Desktop and TUI (UP-15, UP-46).
type UIVisibilityDTO struct {
	UnlockedPanels     []string `json:"unlocked_panels"`
	SeenPanels         []string `json:"seen_panels"`
	NewUnlocks         []string `json:"new_unlocks"`
	IsAdult            bool     `json:"is_adult"`
	ShowFinanceSidebar bool     `json:"show_finance_sidebar"`
	ShowElderCare      bool     `json:"show_elder_care"`
	ShowParenting      bool     `json:"show_parenting"`
	ShowDating         bool     `json:"show_dating"`
	ShowUniversity     bool     `json:"show_university"`
	ShowHomestead      bool     `json:"show_homestead"`
	ShowJointBudget    bool     `json:"show_joint_budget"`
	ShowSecrets        bool     `json:"show_secrets"`
	ShowTotalDebt      bool     `json:"show_total_debt"`
	SecretsCount       int      `json:"secrets_count"`
}

// ActiveProcessDTO represents one real persisted multi-month WorldState process (UP-68).
type ActiveProcessDTO struct {
	ID              string         `json:"id"`
	Kind            string         `json:"kind"`
	Domain          string         `json:"domain"`
	Title           string         `json:"title"`
	Subtitle        string         `json:"subtitle,omitempty"`
	MonthsElapsed   int            `json:"months_elapsed"`
	MonthsTotal     int            `json:"months_total"`
	MonthsRemaining int            `json:"months_remaining"`
	ETADate         string         `json:"eta_date,omitempty"`
	Cancellable     bool           `json:"cancellable,omitempty"`
	CancelCmd       string         `json:"cancel_cmd,omitempty"`
	CancelPayload   map[string]any `json:"cancel_payload,omitempty"`
	RouteTab        string         `json:"route_tab"`
}

// PlannedActionDTO describes one player-queued command waiting for FIFO execution on a future tick (PT-29).
type PlannedActionDTO struct {
	ID              string      `json:"id"`
	CommandType     string      `json:"command_type"`
	Title           string      `json:"title"`
	Subtitle        string      `json:"subtitle,omitempty"`
	QueuedAtTick    kernel.Tick `json:"queued_at_tick"`
	ExecuteAtTick   kernel.Tick `json:"execute_at_tick"`
	LeadMonths      int         `json:"lead_months"`
	MonthsElapsed   int         `json:"months_elapsed"`
	MonthsRemaining int         `json:"months_remaining"`
	ETADate         string      `json:"eta_date,omitempty"`
	RouteTab        string      `json:"route_tab,omitempty"`
	Cancellable     bool        `json:"cancellable"`
}

// WorkstationBundle is the composite multi-pane snapshot returned by query.workstation_bundle
// and sim.resync so desktop/web clients paint all panes in a single round-trip.
type WorkstationBundle struct {
	Overview        OverviewDTO             `json:"overview"`
	VitalStatus     VitalStatusDTO          `json:"vital_status"`
	Portfolio       PortfolioDTO            `json:"portfolio"`
	Chronicle       []ChronicleEntryWireDTO `json:"chronicle,omitempty"`
	Interrupts      []InterruptDTO          `json:"interrupts,omitempty"`
	Opportunities   []OpportunityDTO        `json:"opportunities,omitempty"`
	Markets         []MarketRowDTO          `json:"markets,omitempty"`
	Countries       []WorldCountryRowDTO    `json:"countries,omitempty"`
	Contacts        []SocialContactDTO      `json:"contacts,omitempty"`
	Balances        []LedgerRowDTO          `json:"balances,omitempty"`
	Timelines       []TimelineMetaDTO       `json:"timelines,omitempty"`
	Scenarios       []ScenarioRowDTO        `json:"scenarios,omitempty"`
	UIVisibility    *UIVisibilityDTO        `json:"ui_visibility,omitempty"`
	ActiveProcesses []ActiveProcessDTO      `json:"active_processes,omitempty"`
	PlannedActions  []PlannedActionDTO      `json:"planned_actions,omitempty"`
}

// GenericViewDTO wraps structured read-only domain views serialized with transport-safe values.
type GenericViewDTO struct {
	View    string           `json:"view"`
	Tick    kernel.Tick      `json:"tick"`
	Date    string           `json:"date"`
	Summary string           `json:"summary,omitempty"`
	Items   []map[string]any `json:"items,omitempty"`
	Meta    map[string]any   `json:"meta,omitempty"`
}
