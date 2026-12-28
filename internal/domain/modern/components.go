package modern

import (
	"encoding/json"
	"fmt"

	"birthseed/internal/kernel"
)

// Component IDs for strongly typed domain payloads stored in Entity.Components.
const (
	CompCountry      = "modern:country"
	CompCity         = "modern:city"
	CompMarket       = "modern:market"
	CompFirm         = "modern:firm"
	CompPerson       = "modern:person"
	CompCareer       = "modern:career"
	CompProperty     = "modern:property"
	CompLoan         = "modern:loan"
	CompBond         = "modern:bond"
	CompDeposit      = "modern:deposit"
	CompSavings      = "modern:savings"
	CompItem         = "modern:item"
	CompSimLOD       = "modern:simlod"
	CompTechWaves    = "modern:techwaves"
	CompHealth       = "modern:health"
	CompHobbies      = "modern:hobbies"
	CompSocial       = "modern:social"
	CompMacroRegime  = "modern:macro_regime"
	CompSyndicate    = "modern:syndicate"
	CompFamilyOffice = "modern:family_office"
	CompSecrets      = "modern:secrets"
	CompScenario     = "modern:scenario"
	CompCreative     = "modern:creative"
	CompGarage       = "modern:garage"

	MacroRegimePoolDefID = "modern:pool:macro_regime"
	SecretsPoolDefID     = "modern:pool:secrets" //nolint:gosec // canonical entity DefID, not a credential
	ScenarioPoolDefID    = "modern:pool:scenario"
)

// Political coalition regimes driving elections, tax policy, and capital controls.
const (
	CoalitionProMarket = "pro_market"
	CoalitionCentrist  = "centrist"
	CoalitionPopulist  = "populist"
	CoalitionStateCap  = "state_capitalist"
)

// Legal & compliance status values for PersonComponent.LegalStatus.
const (
	LegalStatusClean        = "clean"
	LegalStatusUnderAudit   = "under_audit"
	LegalStatusIndicted     = "indicted"
	LegalStatusIncarcerated = "incarcerated"
	LegalStatusArrested     = "arrested"
	LegalStatusParole       = "parole"
	LegalStatusFugitive     = "fugitive"
)

// IsInCustody reports whether the actor is physically confined (sentenced prison, arrested, or pretrial detention).
func IsInCustody(pc PersonComponent) bool {
	return pc.LegalStatus == LegalStatusIncarcerated ||
		pc.LegalStatus == LegalStatusArrested ||
		(pc.PendingCase != nil && pc.PendingCase.DetainedPretrial)
}

// Birth family socioeconomic class tiers (v0.10.2).
const (
	FamilyClassExtremePoverty = "extreme_poverty"
	FamilyClassWorkingClass   = "working_class"
	FamilyClassMiddleClass    = "middle_class"
	FamilyClassAffluent       = "affluent"
	FamilyClassUltraWealthy   = "ultra_wealthy"
)

// Trust fund categories, unlock stipulations, and settlement states (v0.10.2).
const (
	TrustKindFamilyEndowment   = "family_endowment"
	TrustKindMinorGuardianship = "minor_guardianship"
	TrustKindChildTrust        = "child_trust"

	TrustStipNone            = "none"
	TrustStipBachelorsDegree = "bachelors_degree"
	TrustStipCleanRecord     = "clean_record"

	TrustStatusLocked             = "locked"
	TrustStatusStipulationPending = "stipulation_pending"
	TrustStatusDisbursed          = "disbursed"
	TrustStatusForfeitedPartial   = "forfeited_partial"
)

// Canonical university financing modes (v0.10.2+).
const (
	EduPayCash         = "cash"
	EduPayLoan         = "loan"
	EduPayParentsFull  = "parents_full"
	EduPayParentsCopay = "parents_copay"
	EduPayICLLoan      = "icl_loan"
)

// Household childcare support tiers affecting youth bandwidth and costs (v0.10.2).
const (
	ChildCareFamily  = "family"
	ChildCareDaycare = "daycare"
	ChildCareNanny   = "nanny"
)

// Canonical youth and adult side-hustle modes (v0.10.2).
const (
	SideHustleTeenPartTime        = "teen_part_time"
	SideHustleGigDelivery         = "gig_delivery"
	SideHustleFreelanceConsulting = "freelance_consulting"
	SideHustleDigitalMicroshop    = "digital_microshop"
	SideHustleAcademicTutoring    = "academic_tutoring"
	SideHustleRideshareDriver     = "rideshare_driver"
	SideHustleSkilledHandyman     = "skilled_handyman"
	SideHustleCreatorChannel      = "creator_channel"
	SideHustleLicensedAdvisory    = "licensed_advisory"
	SideHustleIndieAppSideproject = "indie_app_sideproject"
)

// Earned resilience and stress-break coping trait identifiers (v0.10.2).
const (
	EarnedResilient = "resilient"

	CopingJournaling        = "coping_journaling"
	CopingExerciseOutlet    = "coping_exercise_outlet"
	CopingConfidant         = "coping_confidant"
	CopingComfortSpending   = "coping_comfort_spending"
	CopingWorkaholicNumbing = "coping_workaholic_numbing"
	CopingSubstanceUse      = "coping_substance_use"
	CopingCynicalDetachment = "coping_cynical_detachment"
)

// InstitutionTier classifies global university quality and prestige without trademarked brands.
type InstitutionTier string

// Canonical university quality tiers.
const (
	UniTier1GlobalElite        InstitutionTier = "tier_1_global_elite"
	UniTier2NationalFlagship   InstitutionTier = "tier_2_national_flagship"
	UniTier3StandardRegional   InstitutionTier = "tier_3_standard_regional"
	UniTier4OpenUnderresourced InstitutionTier = "tier_4_open_underresourced"
)

// SeatTrack distinguishes statutory free, merit-budget, contract, and private admissions tracks.
type SeatTrack string

// Canonical university seat tracks.
const (
	SeatPublicFree      SeatTrack = "public_free"
	SeatPublicBudget    SeatTrack = "public_budget"
	SeatPublicStandard  SeatTrack = "public_standard"
	SeatContract        SeatTrack = "contract"
	SeatPrivateStandard SeatTrack = "private_standard"
	SeatElitePrivate    SeatTrack = "elite_private"
)

// TuitionRegime identifies the national higher-education public funding regime.
type TuitionRegime string

// Canonical national tuition funding regimes.
const (
	TuitionStatutoryFree    TuitionRegime = "statutory_free"
	TuitionIncomeWaiverTier TuitionRegime = "income_waiver_tier"
	TuitionMeritBudgetSplit TuitionRegime = "merit_budget_split"
	TuitionSubsidizedFee    TuitionRegime = "subsidized_fee"
	TuitionICLDeferred      TuitionRegime = "icl_deferred"
	TuitionHighFeeNeedAid   TuitionRegime = "high_fee_need_aid"
	TuitionCitizenStipend   TuitionRegime = "citizen_stipend"
)

// TrustFundAccount models an escrowed family endowment or guardianship trust on PersonComponent.
type TrustFundAccount struct {
	ID               string            `json:"id"`
	Kind             string            `json:"kind"`
	EscrowEntityID   kernel.EntityID   `json:"escrow_entity_id"`
	GrantorID        kernel.EntityID   `json:"grantor_id,omitempty"`
	Currency         kernel.ResourceID `json:"currency"`
	InitialPrincipal kernel.Amount     `json:"initial_principal"`
	UnlockAge        int               `json:"unlock_age"`
	Stipulation      string            `json:"stipulation,omitempty"`
	Status           string            `json:"status"`
	CreatedTick      kernel.Tick       `json:"created_tick"`
	DisbursedTick    kernel.Tick       `json:"disbursed_tick,omitempty"`
}

// StressTrauma records an active decaying acute shock load on PersonComponent.
type StressTrauma struct {
	ID            string          `json:"id"`
	Kind          string          `json:"kind"`
	SourceKey     string          `json:"source_key"`
	TargetID      kernel.EntityID `json:"target_id,omitempty"`
	InitialLoad   float64         `json:"initial_load"`
	HalfLifeMo    float64         `json:"half_life_mo"`
	StartTick     kernel.Tick     `json:"start_tick"`
	ExpiresTick   kernel.Tick     `json:"expires_tick"`
	BWPenalty     int             `json:"bw_penalty,omitempty"`
	BWExpiresTick kernel.Tick     `json:"bw_expires_tick,omitempty"`
}

// ReliefEventShock describes a discrete positive life event or recovery relief payload.
type ReliefEventShock struct {
	ID             string         `json:"id"`
	Channel        string         `json:"channel,omitempty"`
	ImmediateDelta float64        `json:"immediate_delta"`
	AfterglowPeak  float64        `json:"afterglow_peak,omitempty"`
	HalfLifeMonths float64        `json:"half_life_months,omitempty"`
	MaxMonths      int            `json:"max_months,omitempty"`
	DRAlpha        float64        `json:"dr_alpha,omitempty"`
	DRGamma        float64        `json:"dr_gamma,omitempty"`
	DRFloor        float64        `json:"dr_floor,omitempty"`
	Source         kernel.TextRef `json:"source"`
}

// ActiveAfterglow tracks a decaying positive stress-relief modifier on PersonComponent.
type ActiveAfterglow struct {
	ID             string         `json:"id"`
	CurrentOffset  float64        `json:"current_offset"`
	HalfLifeMonths float64        `json:"half_life_months"`
	ExpiresAt      kernel.Tick    `json:"expires_at"`
	Source         kernel.TextRef `json:"source"`
}

// ReliefChannelUsage tracks rolling hedonic habituation load for one repeatable relief channel.
type ReliefChannelUsage struct {
	Channel string  `json:"channel"`
	Load    float64 `json:"load"`
}

// CountryComponent stores macro-level and political parameters for a KindCountry entity.
type CountryComponent struct {
	ISO3                      string                    `json:"iso3"`
	Currency                  kernel.ResourceID         `json:"currency"`
	PotentialGDP              float64                   `json:"potential_gdp"`
	TargetInflation           float64                   `json:"target_inflation"`
	NaturalUnemp              float64                   `json:"natural_unemp"`
	NeutralRate               float64                   `json:"neutral_rate"`
	PrevPolicyRate            float64                   `json:"prev_policy_rate,omitempty"`
	CPIIndex                  float64                   `json:"cpi_index"` // 1.0 in 2026 base; scales real YAML constants
	TaxRegime                 string                    `json:"tax_regime,omitempty"`
	MedianWageLocal           kernel.Amount             `json:"median_wage_local,omitempty"`
	IncomeTaxRate             float64                   `json:"income_tax_rate"`
	CapGainsTaxRate           float64                   `json:"cap_gains_tax_rate"`
	InheritanceTaxRate        float64                   `json:"inheritance_tax_rate"`
	ExitTaxThreshold          kernel.Amount             `json:"exit_tax_threshold"` // 2026 real USD minor units
	PropCGTExemptMonths       int                       `json:"prop_cgt_exempt_months,omitempty"`
	EqCGTExemptMonths         int                       `json:"eq_cgt_exempt_months,omitempty"`
	LifeExpectancy            float64                   `json:"life_expectancy"`
	IncomeGini                float64                   `json:"income_gini"`
	WealthGini                float64                   `json:"wealth_gini"`
	AnnualBirths              int64                     `json:"annual_births"`
	TZOffset                  int                       `json:"tz_offset"`
	CentralBankID             kernel.EntityID           `json:"central_bank_id"`
	TreasuryID                kernel.EntityID           `json:"treasury_id"`
	HouseholdPoolID           kernel.EntityID           `json:"household_pool_id"`
	RulingCoalition           string                    `json:"ruling_coalition,omitempty"`
	NextElectionTick          kernel.Tick               `json:"next_election_tick,omitempty"`
	CapitalControlRate        float64                   `json:"capital_control_rate,omitempty"` // 0.00..0.25 cross-border capital exit levy
	LobbyInfluence            float64                   `json:"lobby_influence,omitempty"`      // -1.0..+1.0 pro-market tilt
	SanctionRisk              float64                   `json:"sanction_risk,omitempty"`        // 0.00..1.00
	PrimaryEnrollRate         float64                   `json:"primary_enroll_rate,omitempty"`
	SecondaryEnrollRate       float64                   `json:"secondary_enroll_rate,omitempty"`
	TertiaryEnrollRate        float64                   `json:"tertiary_enroll_rate,omitempty"`
	UpperSecCompletionRate    float64                   `json:"upper_sec_completion_rate,omitempty"`
	ChildLabourRate           float64                   `json:"child_labour_rate,omitempty"`
	InformalEmpRate           float64                   `json:"informal_emp_rate,omitempty"`
	LayoffEPLMult             float64                   `json:"layoff_epl_mult,omitempty"`
	AccountOwnershipRate      float64                   `json:"account_ownership_rate,omitempty"`
	HomicideRatePer100K       float64                   `json:"homicide_rate_per_100k,omitempty"`
	ViolentVictimizationRate  float64                   `json:"violent_victimization_rate,omitempty"`
	PropertyVictimizationRate float64                   `json:"property_victimization_rate,omitempty"`
	GDPPerCapitaUSD           float64                   `json:"gdp_per_capita_usd,omitempty"`
	WealthParetoAlpha         float64                   `json:"wealth_pareto_alpha,omitempty"`
	Region                    string                    `json:"region,omitempty"`
	IllnessRiskMult           float64                   `json:"illness_risk_mult,omitempty"`
	CMNNHazardMult            float64                   `json:"cmnn_hazard_mult,omitempty"`
	NCDHazardMult             float64                   `json:"ncd_hazard_mult,omitempty"`
	PPPAnchorMinor            float64                   `json:"ppp_anchor_minor,omitempty"`
	HasCitizenshipTax         bool                      `json:"has_citizenship_tax,omitempty"`
	FEIEThresholdMinor        int64                     `json:"feie_threshold_minor,omitempty"`
	HealthcareRegime          string                    `json:"healthcare_regime,omitempty"`
	HealthcareOOPShare        float64                   `json:"healthcare_oop_share,omitempty"`
	PaidSickTier              string                    `json:"paid_sick_tier,omitempty"`
	TobaccoPrev               float64                   `json:"tobacco_prev,omitempty"`
	AUDPrev                   float64                   `json:"aud_prev,omitempty"`
	IdentityFamilyLaw         *CountryIdentityFamilyLaw `json:"identity_family_law,omitempty"`
	PrimaryLangs              []string                  `json:"primary_langs,omitempty"`
	EnglishProficiencyTier    string                    `json:"english_proficiency_tier,omitempty"`
	MobilityBlocs             []string                  `json:"mobility_blocs,omitempty"`
	PassportTier              int                       `json:"passport_tier,omitempty"`
	NaturalizationYears       int                       `json:"naturalization_years,omitempty"`
	DualCitizenshipAllowed    bool                      `json:"dual_citizenship_allowed,omitempty"`
	GoldenVisaMinUSD          kernel.Amount             `json:"golden_visa_min_usd,omitempty"`
	GoldenVisaAllowRealEstate bool                      `json:"golden_visa_allow_real_estate,omitempty"`
	VisaCriminalStrictness    string                    `json:"visa_criminal_strictness,omitempty"`
	WelfareTier               string                    `json:"welfare_tier,omitempty"`
	StatRetireAge             int                       `json:"stat_retire_age,omitempty"`
	PensionEmpRate            float64                   `json:"pension_emp_rate,omitempty"`
	PensionErRate             float64                   `json:"pension_er_rate,omitempty"`
	PensionVestYears          int                       `json:"pension_vest_years,omitempty"`
	PensionFullYears          int                       `json:"pension_full_years,omitempty"`
	PensionNetReplRate        float64                   `json:"pension_net_repl_rate,omitempty"`
	PensionSocialFloor        float64                   `json:"pension_social_floor,omitempty"`
	WrapperArch               string                    `json:"wrapper_arch,omitempty"`
	WrapperKey                string                    `json:"wrapper_key,omitempty"`
	WrapperAnnualCapUSD       kernel.Amount             `json:"wrapper_annual_cap_usd,omitempty"`
	WrapperMatchRate          float64                   `json:"wrapper_match_rate,omitempty"`
	RegimeType                string                    `json:"regime_type,omitempty"`
	CivicTrack                string                    `json:"civic_track,omitempty"`
	SemiConstMonarchy         bool                      `json:"semi_const_monarchy,omitempty"`
	ElectionCycleTicks        kernel.Tick               `json:"election_cycle_ticks,omitempty"`
	ExecTermLimit             int                       `json:"exec_term_limit,omitempty"`
	EducationFundingMult      float64                   `json:"education_funding_mult,omitempty"`
	AntiCorruptionUntilTick   kernel.Tick               `json:"anti_corruption_until_tick,omitempty"`
	CorruptionIndex           float64                   `json:"corruption_index,omitempty"`
	RuleOfLaw                 float64                   `json:"rule_of_law,omitempty"`
	EnforcementClearanceMult  float64                   `json:"enforcement_clearance_mult,omitempty"`
	SentencingTier            string                    `json:"sentencing_tier,omitempty"`

	// v1.4.0 Sovereign Debt/GDP fiscal dynamics and credit rating (omitempty for snapshot compat).
	DebtToGDP        float64 `json:"debt_to_gdp,omitempty"`
	FiscalDeficitPct float64 `json:"fiscal_deficit_pct,omitempty"`
	ForeignDebtShare float64 `json:"foreign_debt_share,omitempty"`
	SovereignRating  string  `json:"sovereign_rating,omitempty"`

	// v2.15.0 Birth registration (UNICEF 2024), citizenship rules & regional/historical war state (omitempty).
	BirthRegistrationRate   float64     `json:"birth_registration_rate,omitempty"`
	BirthRegUrbanRuralRatio float64     `json:"birth_reg_urban_rural_ratio,omitempty"`
	CitizenshipRule         string      `json:"citizenship_rule,omitempty"`
	ActiveWarKind           string      `json:"active_war_kind,omitempty"`
	ActiveWarUntilTick      kernel.Tick `json:"active_war_until_tick,omitempty"`
	ActiveWarRivalISO3      string      `json:"active_war_rival_iso3,omitempty"`

	// v2.18.0 Financial inclusion rails, 6 Schema v3 empirical columns, and DMP labor tightness (omitempty).
	MobileMoneyRate       float64 `json:"mobile_money_rate,omitempty"`
	PaymentRailTag        string  `json:"payment_rail_tag,omitempty"` // mpesa|pix|upi|gcash|wave|alipay_wechat|standard
	PovertyHeadcountRate  float64 `json:"poverty_headcount_rate,omitempty"`
	StrikeDaysPer1K       float64 `json:"strike_days_per_1k,omitempty"`
	HousingOverburdenRate float64 `json:"housing_overburden_rate,omitempty"`
	InsurancePenetration  float64 `json:"insurance_penetration,omitempty"`
	CrudeMarriageRate     float64 `json:"crude_marriage_rate,omitempty"`
	CrudeDivorceRate      float64 `json:"crude_divorce_rate,omitempty"`
	LaborMarketTightness  float64 `json:"labor_market_tightness,omitempty"` // DMP theta = V/U

	// v2.20.0 Wave K: Political parties, spatial voting coalition stability, 3-stage legislation, national budget & endogenous governance (omitempty).
	Parties                 []PartyState          `json:"parties,omitempty"`
	CoalitionDiameter       float64               `json:"coalition_diameter,omitempty"`
	RecentScandalCount      int                   `json:"recent_scandal_count,omitempty"`
	ActiveBill              *LegislativeBillState `json:"active_bill,omitempty"`
	NationalBudget          *NationalBudgetState  `json:"national_budget,omitempty"`
	LastGovernanceDriftTick kernel.Tick           `json:"last_governance_drift_tick,omitempty"`
}

// CityComponent stores local urban market parameters for a KindCity entity.
type CityComponent struct {
	CountryID               kernel.EntityID    `json:"country_id"`
	Population              int64              `json:"population"`
	CostOfLivingMult        float64            `json:"cost_of_living_mult"`
	MedianFormalWage        kernel.Amount      `json:"median_formal_wage"` // 2026 real monthly minor units in country ccy
	PropertyIndex           float64            `json:"property_index"`
	RentIndex               float64            `json:"rent_index"`
	MonthlyDepthUSD         kernel.Amount      `json:"monthly_depth_usd"`
	SectorBonuses           map[string]float64 `json:"sector_bonuses,omitempty"`
	SeismicAnnualProb       float64            `json:"seismic_annual_prob,omitempty"`
	CycloneAnnualProb       float64            `json:"cyclone_annual_prob,omitempty"`
	FloodAnnualProb         float64            `json:"flood_annual_prob,omitempty"`
	DroughtHeatAnnualProb   float64            `json:"drought_heat_annual_prob,omitempty"`
	CoastalTsunamiRisk      bool               `json:"coastal_tsunami_risk,omitempty"`
	BuildingCodeResilience  float64            `json:"building_code_resilience,omitempty"`
	Latitude                float64            `json:"latitude,omitempty"`
	ActiveDisasterKind      string             `json:"active_disaster_kind,omitempty"`
	ActiveDisasterUntilTick kernel.Tick        `json:"active_disaster_until_tick,omitempty"`
	LocalPolicingBonusUntil kernel.Tick        `json:"local_policing_bonus_until,omitempty"`
	LocalEduBonus           float64            `json:"local_edu_bonus,omitempty"`

	// v2.15.0 Subnational structural scalars, wildfire channel & WDI environmental/WASH/grid indicators (omitempty).
	AdminRegion             string  `json:"admin_region,omitempty"`
	SettlementTier          string  `json:"settlement_tier,omitempty"` // metro | urban | peri_urban | rural
	SubnationalLEDeltaYears float64 `json:"subnational_le_delta_years,omitempty"`
	SubnationalLiteracyMult float64 `json:"subnational_literacy_mult,omitempty"`
	SubnationalInformalMult float64 `json:"subnational_informal_mult,omitempty"`
	WildfireAnnualProb      float64 `json:"wildfire_annual_prob,omitempty"`
	PM25AnnualUgM3          float64 `json:"pm25_annual_ug_m3,omitempty"`        // World Bank WDI EN.ATM.PM25.MC.M3
	CleanCookingAccessPct   float64 `json:"clean_cooking_access_pct,omitempty"` // World Bank WDI EG.CFT.ACCS.ZS
	PowerOutageMonthlyAvg   float64 `json:"power_outage_monthly_avg,omitempty"` // World Bank Enterprise Surveys
	WASHSafeWaterPct        float64 `json:"wash_safe_water_pct,omitempty"`
	WASHSanitationPct       float64 `json:"wash_sanitation_pct,omitempty"`

	// v2.18.0 Urban gentrification waves, endogenous housing vacancy & Tobin's-q construction pipeline (omitempty).
	GentrificationWave   *GentrificationWave `json:"gentrification_wave,omitempty"`
	HousingVacancyRate   float64             `json:"housing_vacancy_rate,omitempty"`
	HousingPipelineUnits int64               `json:"housing_pipeline_units,omitempty"`
	ConstructionQueue    []int64             `json:"construction_queue,omitempty"` // 18-month completion ring

	// v2.19.0 Wave J: City-level SEIR epidemic waves & persistent local institutions (omitempty).
	EpidemicSEIR *SEIRState         `json:"epidemic_seir,omitempty"`
	Institutions []LocalInstitution `json:"institutions,omitempty"`
}

// GentrificationWave tracks a multi-year urban rent/property surge cycle on CityComponent (v2.18.0 H4).
type GentrificationWave struct {
	Active          bool        `json:"active"`
	StartTick       kernel.Tick `json:"start_tick"`
	EndTick         kernel.Tick `json:"end_tick"`
	AnnualRentSurge float64     `json:"annual_rent_surge"` // +0.06..+0.12/yr above CPI
	AnnualPropSurge float64     `json:"annual_prop_surge"` // +0.06..+0.12/yr above CPI
	DistrictTag     string      `json:"district_tag,omitempty"`
}

// MarketComponent stores sector equity pricing, flow slippage state, and 24-tick price history.
type MarketComponent struct {
	SectorID                string            `json:"sector_id"`
	CountryID               kernel.EntityID   `json:"country_id"`
	Currency                kernel.ResourceID `json:"currency"`
	Price                   kernel.Amount     `json:"price"`
	PrevPrice               kernel.Amount     `json:"prev_price"`
	QuarterlyDividend       kernel.Amount     `json:"quarterly_dividend"`
	MarketDepthUSD          kernel.Amount     `json:"market_depth_usd"`
	TickSignedFlowUSD       kernel.Amount     `json:"tick_signed_flow_usd"`
	History                 []kernel.Amount   `json:"history,omitempty"` // up to 24 ticks
	RateSensitivity         float64           `json:"rate_sensitivity"`
	InflationPassthrough    float64           `json:"inflation_passthrough"`
	Beta                    float64           `json:"beta"`
	Volatility              float64           `json:"volatility,omitempty"`
	DividendYieldBase       float64           `json:"dividend_yield_base,omitempty"`
	LastDividendTick        kernel.Tick       `json:"last_dividend_tick"`
	IsCompanyListing        bool              `json:"is_company_listing,omitempty"`
	IssuerBusinessID        kernel.EntityID   `json:"issuer_business_id,omitempty"`
	Ticker                  string            `json:"ticker,omitempty"`
	FounderID               kernel.EntityID   `json:"founder_id,omitempty"`
	FounderLockupUntil      kernel.Tick       `json:"founder_lockup_until,omitempty"`
	LastEarningsTick        kernel.Tick       `json:"last_earnings_tick,omitempty"`
	LastEarningsSurpriseBps int64             `json:"last_earnings_surprise_bps,omitempty"`
	AssetClass              string            `json:"asset_class,omitempty"` // sector_equity | index_etf | gold | commodity | crypto | company_ipo
	TotalSharesMillis       int64             `json:"total_shares_millis,omitempty"`
}

// CorpDebtTranche stores an explicit corporate debt facility on FirmComponent (v1.4.0).
type CorpDebtTranche struct {
	ID                string            `json:"id"`
	Kind              string            `json:"kind"` // term_loan | senior_notes | lbo_facility
	Principal         kernel.Amount     `json:"principal"`
	OriginalPrincipal kernel.Amount     `json:"original_principal"`
	AnnualRate        float64           `json:"annual_rate"`
	ContractID        kernel.ContractID `json:"contract_id,omitempty"`
	LenderID          kernel.EntityID   `json:"lender_id,omitempty"`
	IssuedTick        kernel.Tick       `json:"issued_tick"`
	MaturityTick      kernel.Tick       `json:"maturity_tick"`
	Amortizing        bool              `json:"amortizing,omitempty"`
}

// RDProgram stores an active or completed corporate R&D investment track (v1.4.0).
type RDProgram struct {
	ID            string        `json:"id"`
	Kind          string        `json:"kind"` // rd_efficiency | rd_adjacent_sku | rd_breakthrough_ip
	StartTick     kernel.Tick   `json:"start_tick"`
	TargetTicks   int           `json:"target_ticks"`
	ProgressTicks int           `json:"progress_ticks"`
	MonthlyBudget kernel.Amount `json:"monthly_budget"`
	Completed     bool          `json:"completed,omitempty"`
	MoatUntilTick kernel.Tick   `json:"moat_until_tick,omitempty"`
}

// FirmComponent stores state for autonomous AI firms and player-owned companies.
type FirmComponent struct {
	CityID                     kernel.EntityID   `json:"city_id"`
	SectorID                   string            `json:"sector_id"`
	Currency                   kernel.ResourceID `json:"currency"`
	Headcount                  int               `json:"headcount"`
	DistressStreak             int               `json:"distress_streak"`
	MonthlyRevenue             kernel.Amount     `json:"monthly_revenue"`
	MonthlyPayroll             kernel.Amount     `json:"monthly_payroll"`
	TrailingEBITDA             []kernel.Amount   `json:"trailing_ebitda,omitempty"` // up to 24 ticks
	PlayerOwned                bool              `json:"player_owned,omitempty"`
	HasGM                      bool              `json:"has_gm,omitempty"`
	SeedCapital                kernel.Amount     `json:"seed_capital,omitempty"`
	PricingLever               float64           `json:"pricing_lever,omitempty"`   // -0.20..+0.25
	MarketingLever             float64           `json:"marketing_lever,omitempty"` // 0.00..0.30
	ReinvestLever              float64           `json:"reinvest_lever,omitempty"`  // 0.00..0.50
	Productivity               float64           `json:"productivity,omitempty"`    // starts 1.0, up to 2.5
	DebtPrincipal              kernel.Amount     `json:"debt_principal,omitempty"`
	MarketShare                float64           `json:"market_share,omitempty"` // 0.0..0.85
	RivalReaction              string            `json:"rival_reaction,omitempty"`
	RivalReactionUntil         kernel.Tick       `json:"rival_reaction_until,omitempty"`
	RivalReactionCooldownUntil kernel.Tick       `json:"rival_reaction_cooldown_until,omitempty"`
	ProfitMilestoneAwarded     bool              `json:"profit_milestone_awarded,omitempty"`
	InvestorID                 kernel.EntityID   `json:"investor_id,omitempty"`
	InvestorEquityBps          int64             `json:"investor_equity_bps,omitempty"`
	InvestorPrincipal          kernel.Amount     `json:"investor_principal,omitempty"`
	InvestorLockUntil          kernel.Tick       `json:"investor_lock_until,omitempty"`
	HeirGMID                   kernel.EntityID   `json:"heir_gm_id,omitempty"`
	HandoverBonusUntil         kernel.Tick       `json:"handover_bonus_until,omitempty"`
	VisaSponsorshipTier        int               `json:"visa_sponsorship_tier,omitempty"`
	MNCGroupID                 string            `json:"mnc_group_id,omitempty"`
	MNCFootprintISO3s          []string          `json:"mnc_footprint_iso3s,omitempty"`
	PositiveEBITDAStreak       int               `json:"positive_ebitda_streak,omitempty"`
	ParentFirmID               kernel.EntityID   `json:"parent_firm_id,omitempty"`

	// v0.15.0 Commercial real estate own-business premises linkage (omitempty for snapshot compat).
	PremisesPropertyID  kernel.EntityID `json:"premises_property_id,omitempty"`
	MonthlyPremisesCost kernel.Amount   `json:"monthly_premises_cost,omitempty"`

	// v0.17.1 Organized crime business-front taint tracking (omitempty for snapshot compat).
	IsSyndicateFront   bool          `json:"is_syndicate_front,omitempty"`
	TaintedProceedsUSD kernel.Amount `json:"tainted_proceeds_usd,omitempty"`

	// v0.20.1 Business archetypes, private practice licensing, and franchising (omitempty for snapshot compat).
	Archetype              string `json:"archetype,omitempty"`
	LicenseTag             string `json:"license_tag,omitempty"`
	FranchiseRoyaltyBps    int64  `json:"franchise_royalty_bps,omitempty"`
	FranchiseNetworkActive bool   `json:"franchise_network_active,omitempty"`
	FranchiseNetworkUnits  int    `json:"franchise_network_units,omitempty"`

	// v0.20.2 Co-founders, institutional CapTable, venture rounds, M&A and IPO state (omitempty for snapshot compat).
	CapTable                      []EquityHolder  `json:"cap_table,omitempty"`
	FundingStage                  string          `json:"funding_stage,omitempty"`
	LastValuation                 kernel.Amount   `json:"last_valuation,omitempty"`
	LastRoundTick                 kernel.Tick     `json:"last_round_tick,omitempty"`
	BoardPressure                 float64         `json:"board_pressure,omitempty"`
	StrategicOfferCooldownUntil   kernel.Tick     `json:"strategic_offer_cooldown_until,omitempty"`
	CofounderDisputeCooldownUntil kernel.Tick     `json:"cofounder_dispute_cooldown_until,omitempty"`
	BoardPressureCooldownUntil    kernel.Tick     `json:"board_pressure_cooldown_until,omitempty"`
	PublicMarketID                kernel.EntityID `json:"public_market_id,omitempty"`
	Ticker                        string          `json:"ticker,omitempty"`
	IPOLockupUntil                kernel.Tick     `json:"ipo_lockup_until,omitempty"`
	LastTakePrivateTick           kernel.Tick     `json:"last_take_private_tick,omitempty"`

	// v1.4.0 Post-IPO governance, capital allocation, R&D tracks, debt tranches, and sanctions freeze (omitempty for snapshot compat).
	ExecutiveRole            string            `json:"executive_role,omitempty"` // founder_ceo | exec_chair | non_exec_chair | ousted
	ExternalCEOSalary        kernel.Amount     `json:"external_ceo_salary,omitempty"`
	DividendPayoutBps        int64             `json:"dividend_payout_bps,omitempty"`
	DividendPayoutSet        bool              `json:"dividend_payout_set,omitempty"`
	RDAllocBps               int64             `json:"rd_alloc_bps,omitempty"`
	RDPrograms               []RDProgram       `json:"rd_programs,omitempty"`
	DebtTranches             []CorpDebtTranche `json:"debt_tranches,omitempty"`
	Trailing4QtrEBITDA       [4]kernel.Amount  `json:"trailing_4qtr_ebitda,omitempty"`
	IntegrationDragUntilTick kernel.Tick       `json:"integration_drag_until_tick,omitempty"`
	LastBuybackTick          kernel.Tick       `json:"last_buyback_tick,omitempty"`
	LastSecondaryTick        kernel.Tick       `json:"last_secondary_tick,omitempty"`
	ProxyFightCooldownUntil  kernel.Tick       `json:"proxy_fight_cooldown_until,omitempty"`
	LastDebtRefiTick         kernel.Tick       `json:"last_debt_refi_tick,omitempty"`
	FrozenByCountryID        kernel.EntityID   `json:"frozen_by_country_id,omitempty"`

	// v2.11.0 Real-Sim Payroll Integrity: employer payroll arrears & streak when firm cash is exhausted (omitempty).
	PayrollArrears       kernel.Amount `json:"payroll_arrears,omitempty"`
	PayrollArrearsStreak int           `json:"payroll_arrears_streak,omitempty"`

	// v2.12.0 Hands-On Hospitality, Ethnic Cuisine & Multi-Venue SMB Operations (omitempty for golden snapshot compat).
	HospitalityOps *HospitalityOpsState `json:"hospitality_ops,omitempty"`

	// v2.13.0 Regulated Casino Licensing & Compliance State (omitempty for golden snapshot compat).
	CasinoCompliance *CasinoComplianceState `json:"casino_compliance,omitempty"`

	// v4.0.0 QA-27: Hiring cooldown, unpaid rent/compliance OpEx arrears, and quarterly post-tax net profit accumulator.
	HireCooldownUntilTick kernel.Tick   `json:"hire_cooldown_until_tick,omitempty"`
	OpExArrears           kernel.Amount `json:"opex_arrears,omitempty"`
	QuarterNetProfitAcc   kernel.Amount `json:"quarter_net_profit_acc,omitempty"`
}

// JournalPoint captures one periodic snapshot of the character's life trajectory for the Life Journal Graph.
type JournalPoint struct {
	Tick             kernel.Tick   `json:"tick"`
	AgeYears         int           `json:"age_years"`
	Health           float64       `json:"health"`
	Stress           float64       `json:"stress"`
	Education        float64       `json:"education"`
	CashUSD          kernel.Amount `json:"cash_usd"`
	NetWorthUSD      kernel.Amount `json:"net_worth_usd,omitempty"`
	Reputation       float64       `json:"reputation,omitempty"`
	SocialCapital    float64       `json:"social_capital,omitempty"`
	DebtUSD          kernel.Amount `json:"debt_usd,omitempty"`
	IncomeUSD        kernel.Amount `json:"income_usd,omitempty"`
	ExpensesUSD      kernel.Amount `json:"expenses_usd,omitempty"`
	PassiveIncomeUSD kernel.Amount `json:"passive_income_usd,omitempty"`
	BandwidthUsed    int           `json:"bandwidth_used,omitempty"`
	BioAge           float64       `json:"bio_age,omitempty"`
}

// EffectiveNetWorthUSD returns NetWorthUSD or falls back to legacy CashUSD on pre-v1.0.4 timelines.
func (p JournalPoint) EffectiveNetWorthUSD() kernel.Amount {
	if p.NetWorthUSD == 0 && p.CashUSD > 0 {
		return p.CashUSD
	}
	return p.NetWorthUSD
}

// Canonical cause-of-death keys stored in PersonComponent.DeathCauseKey and rendered via modern.death_cause.<key>.
const (
	DeathCauseOldAge               = "old_age"
	DeathCauseChronicBurnout       = "chronic_burnout"
	DeathCauseHealthFailure        = "health_failure"
	DeathCauseCardiovascular       = "cardiovascular"
	DeathCauseInfectiousDisease    = "infectious_disease"
	DeathCauseRespiratoryNCD       = "respiratory_ncd"
	DeathCauseInjuryTrauma         = "injury_trauma"
	DeathCauseSubstanceOverdose    = "substance_overdose"
	DeathCauseLiverFailure         = "liver_failure"
	DeathCauseSyndicateRetaliation = "syndicate_retaliation"
	DeathCauseNaturalDisaster      = "natural_disaster"
	DeathCauseSeverePersonalCrisis = "severe_personal_crisis"
	DeathCauseUnknown              = "unknown"
)

// Programmatic v0.11.0 health & pet interrupt IDs (pet IDs intentionally omit "adopt" to avoid Autopilot childbirth mismatch).
const (
	StoryletHealthAcuteSevere    = "health_acute_severe"
	StoryletHealthInjurySevere   = "health_injury_severe"
	StoryletPetVetEmergency      = "pet_vet_emergency"
	StoryletPetMourningBeat      = "pet_mourning_beat"
	StoryletPetCareWarning       = "pet_care_warning"
	StoryletRomanceFirstSpark    = "romance_first_spark"
	StoryletRomanceDatingCatfish = "romance_dating_catfish"
	StoryletRomanceCohabitHabits = "romance_cohabit_habits"
)

// EarnedDegree records a completed higher-education diploma with faculty, specialization, minor, and awarding country.
type EarnedDegree struct {
	Tier               string          `json:"tier"`
	MajorID            string          `json:"major_id"`
	SpecializationID   string          `json:"specialization_id,omitempty"`
	MinorMajorID       string          `json:"minor_major_id,omitempty"`
	CountryISO3        string          `json:"country_iso3"`
	GradTick           kernel.Tick     `json:"grad_tick"`
	InstitutionTier    InstitutionTier `json:"institution_tier,omitempty"`
	InstitutionQuality int             `json:"institution_quality,omitempty"`
	SeatTrack          SeatTrack       `json:"seat_track,omitempty"`
	StudyAbroad        bool            `json:"study_abroad,omitempty"`
}

// DeferredStudentLoan records a tuition loan whose 120-month amortization begins upon graduation.
type DeferredStudentLoan struct {
	Principal               kernel.Amount     `json:"principal"`
	Currency                kernel.ResourceID `json:"currency"`
	AnnualRate              float64           `json:"annual_rate"`
	PayeeID                 kernel.EntityID   `json:"payee_id"`
	TermMonths              int               `json:"term_months"`
	DegreeTier              string            `json:"degree_tier"`
	IncomeContingent        bool              `json:"income_contingent,omitempty"`
	RepaymentThresholdLocal kernel.Amount     `json:"repayment_threshold_local,omitempty"`
	RepaymentRate           float64           `json:"repayment_rate,omitempty"`
	WriteOffMonths          int               `json:"write_off_months,omitempty"`
}

// ActiveICLLoan tracks a graduated income-contingent student loan with threshold-based withholding & statutory write-off.
type ActiveICLLoan struct {
	RemainingPrincipal      kernel.Amount     `json:"remaining_principal"`
	Currency                kernel.ResourceID `json:"currency"`
	AnnualRate              float64           `json:"annual_rate"`
	PayeeID                 kernel.EntityID   `json:"payee_id"`
	DegreeTier              string            `json:"degree_tier"`
	RepaymentThresholdLocal kernel.Amount     `json:"repayment_threshold_local"`
	RepaymentRate           float64           `json:"repayment_rate"`
	WriteOffMonthsLeft      int               `json:"write_off_months_left,omitempty"`
	HasWriteOff             bool              `json:"has_write_off,omitempty"`
	MonthsElapsed           int               `json:"months_elapsed,omitempty"`
	ActivatedTick           kernel.Tick       `json:"activated_tick,omitempty"`
	RepaymentPlan           string            `json:"repayment_plan,omitempty"`
	PSLFQualifyingMonths    int               `json:"pslf_qualifying_months,omitempty"`
}

// InterviewState tracks an active multi-stage job interview loop (screen -> panel -> offer).
type InterviewState struct {
	Stage            string            `json:"stage"` // "screen" | "panel_queued" | "panel" | "offer"
	CareerDefID      string            `json:"career_def_id"`
	FirmID           kernel.EntityID   `json:"firm_id"`
	TargetCityID     kernel.EntityID   `json:"target_city_id"`
	TargetCountryID  kernel.EntityID   `json:"target_country_id"`
	RemoteTier       string            `json:"remote_tier"`
	Currency         kernel.ResourceID `json:"currency"`
	EstSalary        kernel.Amount     `json:"est_salary"`
	PrepBonus        float64           `json:"prep_bonus,omitempty"`
	ScheduledTick    kernel.Tick       `json:"scheduled_tick"`
	TargetedApply    bool              `json:"targeted_apply,omitempty"`
	ReferredByID     kernel.EntityID   `json:"referred_by_id,omitempty"`
	ReferralLogDelta float64           `json:"referral_log_delta,omitempty"`
	OfferBumpPct     float64           `json:"offer_bump_pct,omitempty"`
}

// LayoffContext captures employer restructuring or bankruptcy severance terms for career_layoff_notice.
type LayoffContext struct {
	FirmID            kernel.EntityID   `json:"firm_id"`
	EmployerCountryID kernel.EntityID   `json:"employer_country_id,omitempty"`
	CareerDefID       string            `json:"career_def_id"`
	Currency          kernel.ResourceID `json:"currency"`
	MonthlySalary     kernel.Amount     `json:"monthly_salary"`
	SeveranceMonths   int               `json:"severance_months"`
	SeveranceMonthly  kernel.Amount     `json:"severance_monthly"`
	PayerID           kernel.EntityID   `json:"payer_id"`
	IsBankruptcy      bool              `json:"is_bankruptcy,omitempty"`
	FirmDistress      int               `json:"firm_distress,omitempty"`
	TenureMonths      int               `json:"tenure_months,omitempty"`
	Performance       float64           `json:"performance,omitempty"`
}

// PromotionForkContext stores an active dual-track IC vs Management promotion fork choice.
type PromotionForkContext struct {
	CurrentCareerID string            `json:"current_career_id"`
	ICCareerID      string            `json:"ic_career_id"`
	MgmtCareerID    string            `json:"mgmt_career_id"`
	ICSalary        kernel.Amount     `json:"ic_salary"`
	MgmtSalary      kernel.Amount     `json:"mgmt_salary"`
	Currency        kernel.ResourceID `json:"currency"`
}

// TrackExperience aggregates a character's cumulative career history within one canonical career track.
// Maintained sorted lexicographically by TrackID on PersonComponent.
type TrackExperience struct {
	TrackID         string      `json:"track_id"`                   // CareerDef.TrackID ("tech", "finance", "medicine", "law", ...)
	SectorID        string      `json:"sector_id"`                  // latest CareerDef.SectorID
	TotalMonths     int         `json:"total_months"`               // cumulative months worked across all roles in this track
	PeakRung        int         `json:"peak_rung"`                  // highest rung held in this track (1..7)
	PeakBranch      string      `json:"peak_branch,omitempty"`      // "core" | "ic" | "management" at PeakRung
	PeakRoleDefID   string      `json:"peak_role_def_id,omitempty"` // CareerDef.ID at PeakRung (for Resume UI / Dossier)
	PeakRungTick    kernel.Tick `json:"peak_rung_tick,omitempty"`   // last tick proving PeakRung currency (decay reference)
	LastWorkedTick  kernel.Tick `json:"last_worked_tick"`           // most recent tick employed in this track
	LastCareerDefID string      `json:"last_career_def_id"`         // latest CareerDef.ID held in this track
	LastGradeKey    string      `json:"last_grade_key,omitempty"`   // latest GradeKey for compact badge rendering
}

// PatentRecord tracks one granted intellectual-property patent, its passive royalty stream, and spinout status.
type PatentRecord struct {
	ID                string            `json:"id"`
	TitleKey          string            `json:"title_key"`
	SectorID          string            `json:"sector_id"`
	TechWaveID        string            `json:"tech_wave_id,omitempty"`
	FiledTick         kernel.Tick       `json:"filed_tick"`
	RoyaltyContractID kernel.ContractID `json:"royalty_contract_id,omitempty"`
	SpinoutLaunched   bool              `json:"spinout_launched,omitempty"`
	LabAdvisorID      kernel.EntityID   `json:"lab_advisor_id,omitempty"`
}

// RecommendationLetter records an active, single-use academic or career endorsement voucher.
type RecommendationLetter struct {
	ID            string          `json:"id"`
	Category      string          `json:"category"` // "undergrad", "grad_phd", "career"
	IssuerID      kernel.EntityID `json:"issuer_id"`
	IssuerKind    string          `json:"issuer_kind"`
	IssuerInf     float64         `json:"issuer_influence,omitempty"`
	FacultyID     string          `json:"faculty_id,omitempty"`
	TrackID       string          `json:"track_id,omitempty"`
	SectorID      string          `json:"sector_id,omitempty"`
	OddsLogDelta  float64         `json:"odds_log_delta"`
	ScholarshipPt float64         `json:"scholarship_pt,omitempty"`
	OfferBumpPct  float64         `json:"offer_bump_pct,omitempty"`
	BypassScreen  bool            `json:"bypass_screen,omitempty"`
	IssuedAt      kernel.Tick     `json:"issued_at"`
	ExpiresAt     kernel.Tick     `json:"expires_at"`
}

// ApprenticeshipState tracks an active Age 16-20 paid dual-system trade apprenticeship.
type ApprenticeshipState struct {
	TradeSpec       string            `json:"trade_spec"` // "elec_hvac", "industrial_cnc", "it_field_ops"
	MasterID        kernel.EntityID   `json:"master_id"`
	MonthsRemaining int               `json:"months_remaining"`
	MonthsCompleted int               `json:"months_completed"`
	CountryISO3     string            `json:"country_iso3"`
	Currency        kernel.ResourceID `json:"currency"`
	MonthlyStipend  kernel.Amount     `json:"monthly_stipend"`
	BandwidthCost   int               `json:"bandwidth_cost"`
}

// InvestorTermVoucher records a 6m pre-seed investor commitment for CmdStartBusiness / CmdSpinoutDeepTech.
type InvestorTermVoucher struct {
	InvestorID     kernel.EntityID   `json:"investor_id"`
	Tier           string            `json:"tier"` // "angel" | "vc"
	SectorID       string            `json:"sector_id"`
	Currency       kernel.ResourceID `json:"currency,omitempty"`
	MatchMult      float64           `json:"match_mult"`
	MaxCheckLocal  kernel.Amount     `json:"max_check_local,omitempty"`
	EquityBps      int64             `json:"equity_bps"`
	LaunchLogDelta float64           `json:"launch_log_delta"`
	ExpiresAt      kernel.Tick       `json:"expires_at"`
}

// IdentityChangeRecord captures an affirmed name/pronoun/gender or naturalization transition snapshot (v0.18.0, extended v2.16.0).
type IdentityChangeRecord struct {
	Tick              kernel.Tick `json:"tick"`
	FullNameEN        string      `json:"full_name_en,omitempty"`
	FullNameRU        string      `json:"full_name_ru,omitempty"`
	PatronymicRU      string      `json:"patronymic_ru,omitempty"`
	GenderIdentity    string      `json:"gender_identity,omitempty"`
	Reason            string      `json:"reason,omitempty"`
	AdoptedLocalGiven bool        `json:"adopted_local_given,omitempty"`
	TargetISO3        string      `json:"target_iso3,omitempty"`
}

// PersonComponent stores identity, lifecycle, residency, tax, bandwidth/strain, bankruptcy, and mode state for a KindPerson entity.
// ScheduledStoryletChain queues a delayed storylet follow-up scheduled by a choice's ChainStoryletID (v2.4.0 F5).
type ScheduledStoryletChain struct {
	StoryletID  string      `json:"storylet_id"`
	TriggerTick kernel.Tick `json:"trigger_tick"`
}

type PersonComponent struct {
	FullNameEN                 string                   `json:"full_name_en,omitempty"`
	FullNameRU                 string                   `json:"full_name_ru,omitempty"`
	NationalityEN              string                   `json:"nationality_en,omitempty"`
	NationalityRU              string                   `json:"nationality_ru,omitempty"`
	BiologicalSex              string                   `json:"biological_sex,omitempty"`
	GenderIdentity             string                   `json:"gender_identity,omitempty"`
	PronounPolicy              string                   `json:"pronoun_policy,omitempty"` // "current" (default) | "historical"
	PatronymicRU               string                   `json:"patronymic_ru,omitempty"`
	IdentityHistory            []IdentityChangeRecord   `json:"identity_history,omitempty"`
	RomanticOrientation        string                   `json:"romantic_orientation,omitempty"`
	TransitionState            string                   `json:"transition_state,omitempty"`
	HadMedicalTransition       bool                     `json:"had_medical_transition,omitempty"`
	BirthCityID                kernel.EntityID          `json:"birth_city_id,omitempty"`
	BirthTick                  kernel.Tick              `json:"birth_tick"`
	AgeYears                   int                      `json:"age_years"`
	CitizenshipCountryID       kernel.EntityID          `json:"citizenship_country_id"`
	ResidenceCountryID         kernel.EntityID          `json:"residence_country_id"`
	ResidenceCityID            kernel.EntityID          `json:"residence_city_id"`
	ResidencyMonths            int                      `json:"residency_months"`
	TaxResidencyCountryID      kernel.EntityID          `json:"tax_residency_country_id"`
	LifestyleTier              string                   `json:"lifestyle_tier"` // "frugal", "modest", "comfortable", "luxury"
	BandwidthCap               int                      `json:"bandwidth_cap"`  // default 100
	BandwidthUsed              int                      `json:"bandwidth_used"`
	StrainLevel                int                      `json:"strain_level"`
	ChronicBurnout             bool                     `json:"chronic_burnout,omitempty"`
	BankruptUntilTick          kernel.Tick              `json:"bankrupt_until_tick"`
	MortgageLockUntilTick      kernel.Tick              `json:"mortgage_lock_until_tick"`
	Mode                       string                   `json:"mode"` // "random_birth", "custom_birth"
	StartingWealthTier         string                   `json:"starting_wealth_tier,omitempty"`
	AuditCount                 int                      `json:"audit_count,omitempty"`
	Retired                    bool                     `json:"retired,omitempty"`
	StatePensionStarted        bool                     `json:"state_pension_started,omitempty"`
	AutoPilotGuardrails        bool                     `json:"auto_pilot_guardrails,omitempty"`
	IsPeer                     bool                     `json:"is_peer,omitempty"`
	LastMilestoneAge           int                      `json:"last_milestone_age,omitempty"`
	BioAgeOffsetYears          float64                  `json:"bio_age_offset_years,omitempty"`
	ComplianceRisk             float64                  `json:"compliance_risk,omitempty"` // 0..100
	OffshoreBalanceUSD         kernel.Amount            `json:"offshore_balance_usd,omitempty"`
	OffshoreJurisdiction       string                   `json:"offshore_jurisdiction,omitempty"` // "CHE", "SGP", "CYM"
	LegalStatus                string                   `json:"legal_status,omitempty"`          // clean, under_audit, indicted, incarcerated
	IncarceratedUntilTick      kernel.Tick              `json:"incarcerated_until_tick,omitempty"`
	FineOwedUSD                kernel.Amount            `json:"fine_owed_usd,omitempty"`
	LegalDefenseTier           int                      `json:"legal_defense_tier,omitempty"` // 0=none, 1=boutique, 2=elite
	DeathCauseKey              string                   `json:"death_cause_key,omitempty"`
	DeathTick                  kernel.Tick              `json:"death_tick,omitempty"`
	Innate                     InnateAttributes         `json:"innate,omitempty"`
	CongenitalTraits           []string                 `json:"congenital_traits,omitempty"`
	RevealedCongenital         []string                 `json:"revealed_congenital,omitempty"`
	Traits                     []string                 `json:"traits,omitempty"`
	EarnedTraits               []string                 `json:"earned_traits,omitempty"`
	SchoolStatus               string                   `json:"school_status,omitempty"` // not_yet, enrolled, not_enrolled, night_school, completed
	PrimaryEnrolled            bool                     `json:"primary_enrolled,omitempty"`
	PrimaryCompleted           bool                     `json:"primary_completed,omitempty"`
	SecondaryEnrolled          bool                     `json:"secondary_enrolled,omitempty"`
	SecondaryCompleted         bool                     `json:"secondary_completed,omitempty"`
	SecondaryTrack             string                   `json:"secondary_track,omitempty"` // stem, economics, humanities, trades, athletics
	EnrolledDegree             string                   `json:"enrolled_degree,omitempty"` // vocational, bachelors, masters, mba, professional, phd
	EnrolledMajor              string                   `json:"enrolled_major,omitempty"`
	EnrolledSpecialization     string                   `json:"enrolled_specialization,omitempty"`
	EnrolledMinorMajor         string                   `json:"enrolled_minor_major,omitempty"`
	EnrolledCountryISO3        string                   `json:"enrolled_country_iso3,omitempty"`
	DegreeMonthsLeft           int                      `json:"degree_months_left,omitempty"`
	Degrees                    []string                 `json:"degrees,omitempty"`
	EarnedDegrees              []EarnedDegree           `json:"earned_degrees,omitempty"`
	PendingStudentLoans        []DeferredStudentLoan    `json:"pending_student_loans,omitempty"`
	ActiveICLLoans             []ActiveICLLoan          `json:"active_icl_loans,omitempty"`
	LicenseRetakeCooldown      map[string]kernel.Tick   `json:"license_retake_cooldown,omitempty"`
	ChildSchoolPlan            string                   `json:"child_school_plan,omitempty"` // public, tutored, private
	ChildDev                   *ChildDevState           `json:"child_dev,omitempty"`         // v1.3.0 active parenting state
	JobBoardDefIDs             []string                 `json:"job_board_def_ids,omitempty"` // active searched vacancies shown on Career tab
	JobSearchActive            bool                     `json:"job_search_active,omitempty"`
	NotSeekingJob              bool                     `json:"not_seeking_job,omitempty"`
	JobSearchTargetTrack       string                   `json:"job_search_target_track,omitempty"`
	JobSearchTargetBranch      string                   `json:"job_search_target_branch,omitempty"` // "", "ic", "management"
	JobSearchRemotePref        string                   `json:"job_search_remote_pref,omitempty"`
	JobSearchMonthsActive      int                      `json:"job_search_months_active,omitempty"`
	JobSearchCooldownTick      kernel.Tick              `json:"job_search_cooldown_tick,omitempty"`
	ActiveInterview            *InterviewState          `json:"active_interview,omitempty"`
	SeveranceMonthsLeft        int                      `json:"severance_months_left,omitempty"`
	SeveranceMonthlyAmt        kernel.Amount            `json:"severance_monthly_amt,omitempty"`
	SeveranceCurrency          kernel.ResourceID        `json:"severance_currency,omitempty"`
	SeverancePayerID           kernel.EntityID          `json:"severance_payer_id,omitempty"`
	SeveranceEmployerCountryID kernel.EntityID          `json:"severance_employer_country_id,omitempty"`
	PendingLayoff              *LayoffContext           `json:"pending_layoff,omitempty"`
	LastLayoffTick             kernel.Tick              `json:"last_layoff_tick,omitempty"`
	PendingPromotionFork       *PromotionForkContext    `json:"pending_promotion_fork,omitempty"`
	CareerHistory              []TrackExperience        `json:"career_history,omitempty"`
	JournalHistory             []JournalPoint           `json:"journal_history,omitempty"`
	PublicationsCount          int                      `json:"publications_count,omitempty"`
	Patents                    []PatentRecord           `json:"patents,omitempty"`
	LastPublishTick            kernel.Tick              `json:"last_publish_tick,omitempty"`
	LastPatentTick             kernel.Tick              `json:"last_patent_tick,omitempty"`
	ScholarshipVoucherPct      float64                  `json:"scholarship_voucher_pct,omitempty"`
	ScholarshipVoucherExpires  kernel.Tick              `json:"scholarship_voucher_expires,omitempty"`
	FiredOneShotStorylets      []string                 `json:"fired_one_shot_storylets,omitempty"`
	PendingStoryletChains      []ScheduledStoryletChain `json:"pending_storylet_chains,omitempty"`
	ChildhoodActivity          string                   `json:"childhood_activity,omitempty"`
	YouthAllowancePolicy       string                   `json:"youth_allowance_policy,omitempty"`
	RetirementPursuit          string                   `json:"retirement_pursuit,omitempty"`
	ComingOfAgeGiftPaid        bool                     `json:"coming_of_age_gift_paid,omitempty"`
	HealthNeglectUntilTick     kernel.Tick              `json:"health_neglect_until_tick,omitempty"`
	CampaignCooldownUntil      kernel.Tick              `json:"campaign_cooldown_until,omitempty"`

	// v0.10.2 stress/relief, side hustles, family wealth, trusts, and university tiers (omitempty for snapshot compat).
	ActiveTraumas               []StressTrauma         `json:"active_traumas,omitempty"`
	CrisisAdaptation            float64                `json:"crisis_adaptation,omitempty"`
	LastStressBreakTick         kernel.Tick            `json:"last_stress_break_tick,omitempty"`
	LastStressBreakTier         int                    `json:"last_stress_break_tier,omitempty"`
	CopingTraits                []string               `json:"coping_traits,omitempty"`
	UnemployedMonths            int                    `json:"unemployed_months,omitempty"`
	CommandCooldowns            map[string]kernel.Tick `json:"command_cooldowns,omitempty"`
	ActiveAfterglows            []ActiveAfterglow      `json:"active_afterglows,omitempty"`
	ReliefUsage                 []ReliefChannelUsage   `json:"relief_usage,omitempty"`
	MonthlyRepeatableReliefUsed float64                `json:"monthly_repeatable_relief_used,omitempty"`
	MonthlyTotalReliefUsed      float64                `json:"monthly_total_relief_used,omitempty"`
	TherapyBufferUntilTick      kernel.Tick            `json:"therapy_buffer_until_tick,omitempty"`
	UpkeepShortfallStreak       int                    `json:"upkeep_shortfall_streak,omitempty"`
	ActiveSideHustle            string                 `json:"active_side_hustle,omitempty"`
	SideHustleMonths            int                    `json:"side_hustle_months,omitempty"`
	TeenWorkRemitShare          float64                `json:"teen_work_remit_share,omitempty"`
	ChildCareTier               string                 `json:"child_care_tier,omitempty"`
	TaxRetainerActive           bool                   `json:"tax_retainer_active,omitempty"`
	PovertyWorkPressureCount    int                    `json:"poverty_work_pressure_count,omitempty"`
	FamilyWealthClass           string                 `json:"family_wealth_class,omitempty"`
	TrustFunds                  []TrustFundAccount     `json:"trust_funds,omitempty"`
	ParentTuitionGrantsUsed     int                    `json:"parent_tuition_grants_used,omitempty"`
	StudentAllowancePaused      bool                   `json:"student_allowance_paused,omitempty"`
	EnrolledUniTier             InstitutionTier        `json:"enrolled_uni_tier,omitempty"`
	EnrolledSeatTrack           SeatTrack              `json:"enrolled_seat_track,omitempty"`
	EnrolledLanguageTrack       string                 `json:"enrolled_lang_track,omitempty"`
	EnrolledFellowshipID        string                 `json:"enrolled_fellowship_id,omitempty"`
	EnrolledStipendMonthly      kernel.Amount          `json:"enrolled_stipend_monthly,omitempty"`
	LifetimeStipendMonthsUsed   int                    `json:"lifetime_stipend_months_used,omitempty"`
	PeakNetWorth6mUSD           kernel.Amount          `json:"peak_net_worth_6m_usd,omitempty"`
	Autopilot                   AutopilotState         `json:"autopilot,omitempty"`

	// v0.12.2 / v0.13.2 unified contraception & reproduction lifecycle (omitempty for snapshot compat).
	TryingToConceive            bool            `json:"trying_to_conceive,omitempty"`
	ContraceptionStance         string          `json:"contraception_stance,omitempty"`
	ContraceptionExpiresTick    kernel.Tick     `json:"contraception_expires_tick,omitempty"`
	PregnancyMonthsLeft         int             `json:"pregnancy_months_left,omitempty"`
	PregnancyPartnerID          kernel.EntityID `json:"pregnancy_partner_id,omitempty"`
	PregnancyFetusCount         int             `json:"pregnancy_fetus_count,omitempty"`
	PregnancyConfirmed          bool            `json:"pregnancy_confirmed,omitempty"`
	PrenatalPrepTier            string          `json:"prenatal_prep_tier,omitempty"`
	PostpartumCooldownUntilTick kernel.Tick     `json:"postpartum_cooldown_until_tick,omitempty"`
	ParentalLeaveUntilTick      kernel.Tick     `json:"parental_leave_until_tick,omitempty"`
	ParentalLeavePayRatio       float64         `json:"parental_leave_pay_ratio,omitempty"`
	FertilityPreserved          bool            `json:"fertility_preserved,omitempty"`
	PregnancyOrigin             string          `json:"pregnancy_origin,omitempty"`
	PrenatalScreened            bool            `json:"prenatal_screened,omitempty"`

	// v0.13.1 Identity, Heritage, Religion & Family Law fields (omitempty for snapshot compat).
	Heritage                   []HeritageShare `json:"heritage,omitempty"`
	CulturePoolID              string          `json:"culture_pool_id,omitempty"`
	ReligionID                 string          `json:"religion_id,omitempty"`
	Religiosity                string          `json:"religiosity,omitempty"`
	UpbringingReligionID       string          `json:"upbringing_religion_id,omitempty"`
	ChurchTaxOptOut            bool            `json:"church_tax_opt_out,omitempty"`
	DocumentedStatePersecution bool            `json:"documented_state_persecution,omitempty"`

	// v0.13.3 Minor Guardianship lock tick (omitempty for snapshot compat).
	TrustLockedUntilTick kernel.Tick `json:"trust_locked_until_tick,omitempty"`

	// v0.14.0 Global Mobility, Visas, Presence Window, Languages & Citizenships (omitempty for snapshot compat).
	CitizenshipISO3s      []string               `json:"citizenship_iso3s,omitempty"`
	ActiveVisas           []VisaRecord           `json:"active_visas,omitempty"`
	PresenceWindow        []string               `json:"presence_window,omitempty"`
	CountryStayMonths     map[string]int         `json:"country_stay_months,omitempty"`
	RecentMoveTicks       []kernel.Tick          `json:"recent_move_ticks,omitempty"`
	LanguageFluencies     map[string]float64     `json:"language_fluencies,omitempty"`
	B2AchievedLangs       []string               `json:"b2_achieved_langs,omitempty"`
	ActiveLanguageCourse  string                 `json:"active_language_course,omitempty"`
	VisaBanUntil          map[string]kernel.Tick `json:"visa_ban_until,omitempty"`
	IrregularOverstayISO3 string                 `json:"irregular_overstay_iso3,omitempty"`

	// v0.14.1 Study Abroad, Work & Travel, and Accompanying Family state (omitempty for snapshot compat).
	UsedWorkingHolidays      []string        `json:"used_working_holidays,omitempty"`
	SpouseJobSearchMonths    int             `json:"spouse_job_search_months,omitempty"`
	WHVMonthsAbroad          int             `json:"whv_months_abroad,omitempty"`
	WHVCurrentEmployerID     kernel.EntityID `json:"whv_current_employer_id,omitempty"`
	WHVCurrentEmployerMonths int             `json:"whv_current_employer_months,omitempty"`

	// v0.14.2 MNC Transfers, ICT cooling-off, and Digital Nomad burnout state (omitempty for snapshot compat).
	ExpatCooldownUntil  kernel.Tick            `json:"expat_cooldown_until,omitempty"`
	ICTCoolingOff       map[string]kernel.Tick `json:"ict_cooling_off,omitempty"`
	NomadBurnoutActive  bool                   `json:"nomad_burnout_active,omitempty"`
	SettledMonthsInCity int                    `json:"settled_months_in_city,omitempty"`

	// v0.14.3 Compulsory Military Service / Conscription state (omitempty for snapshot compat).
	Conscription ConscriptionState `json:"conscription,omitempty"`

	// v0.15.0 Decoupled housing arrangement & primary lease state (omitempty for snapshot compat).
	HousingMode             string            `json:"housing_mode,omitempty"`
	HousingTier             string            `json:"housing_tier,omitempty"`
	PrimaryLeaseContractID  kernel.ContractID `json:"primary_lease_contract_id,omitempty"`
	LeaseSharedSplitApplied bool              `json:"lease_shared_split_applied,omitempty"`
	LeaseDepositHeld        kernel.Amount     `json:"lease_deposit_held,omitempty"`
	LeaseLockUntilTick      kernel.Tick       `json:"lease_lock_until_tick,omitempty"`
	LeaseSignedRentIndex    float64           `json:"lease_signed_rent_index,omitempty"`

	// v0.16.0 Trade Union & Professional Association membership (omitempty for snapshot compat).
	UnionActive     bool        `json:"union_active,omitempty"`
	UnionSectorID   string      `json:"union_sector_id,omitempty"`
	UnionJoinedTick kernel.Tick `json:"union_joined_tick,omitempty"`

	// v0.16.1 Deep Bankruptcy, 5-Tier Welfare & Emergency Housing state (omitempty for snapshot compat).
	BankruptcyCount        int               `json:"bankruptcy_count,omitempty"`
	DebtDistressStreak     int               `json:"debt_distress_streak,omitempty"`
	EmergencyHousingMonths int               `json:"emergency_housing_months,omitempty"`
	WelfareProgram         string            `json:"welfare_program,omitempty"`
	WelfareMonthsLeft      int               `json:"welfare_months_left,omitempty"`
	WelfareMonthlyLocal    kernel.Amount     `json:"welfare_monthly_local,omitempty"`
	WelfareCurrency        kernel.ResourceID `json:"welfare_currency,omitempty"`
	WelfareCountryID       kernel.EntityID   `json:"welfare_country_id,omitempty"`
	LastLayoffSalaryLocal  kernel.Amount     `json:"last_layoff_salary_local,omitempty"`
	LastLayoffInvoluntary  bool              `json:"last_layoff_involuntary,omitempty"`
	LastNWCrashShockTick   kernel.Tick       `json:"last_nw_crash_shock_tick,omitempty"`

	// v0.16.2 National State Pensions & Tax-Advantaged Retirement Accounts (omitempty for snapshot compat).
	RetiredAtAge              int                      `json:"retired_at_age,omitempty"`
	PensionClaimAge           int                      `json:"pension_claim_age,omitempty"`
	PensionContribMonthsByISO map[string]int           `json:"pension_contrib_months_by_iso,omitempty"`
	PensionAvgRealWageByISO   map[string]kernel.Amount `json:"pension_avg_real_wage_by_iso,omitempty"`
	RetirementAccounts        []RetirementAccount      `json:"retirement_accounts,omitempty"`

	// v0.17.0 Criminal Paths, Pretrial/Prison Loop & Criminal Record (omitempty for snapshot compat).
	IllicitHeat             float64                `json:"illicit_heat,omitempty"`
	DirtyProceedsUSD        kernel.Amount          `json:"dirty_proceeds_usd,omitempty"`
	UnderworldRep           float64                `json:"underworld_rep,omitempty"`
	LaunderEffBonus         float64                `json:"launder_eff_bonus,omitempty"`
	RacketActive            bool                   `json:"racket_active,omitempty"`
	RacketCityID            kernel.EntityID        `json:"racket_city_id,omitempty"`
	PendingCase             *LegalCase             `json:"pending_case,omitempty"`
	PrisonState             *PrisonState           `json:"prison_state,omitempty"`
	ParoleUntilTick         kernel.Tick            `json:"parole_until_tick,omitempty"`
	ParoleMonthsRemaining   int                    `json:"parole_months_remaining,omitempty"`
	CriminalRecord          []ConvictionRecord     `json:"criminal_record,omitempty"`
	DelayedInvestigations   []DelayedInvestigation `json:"delayed_investigations,omitempty"`
	OffenseCooldowns        map[string]kernel.Tick `json:"offense_cooldowns,omitempty"`
	ExpungementCooldownTick kernel.Tick            `json:"expungement_cooldown_tick,omitempty"`
	LastPrisonNetTick       kernel.Tick            `json:"last_prison_net_tick,omitempty"`
	PrisonNetCooldowns      map[string]kernel.Tick `json:"prison_net_cooldowns,omitempty"`
	WantedFugitive          bool                   `json:"wanted_fugitive,omitempty"`

	// v0.17.2 Civic Office, Campaigns & Electoral Politics state (omitempty for snapshot compat).
	CivicOffice *CivicOfficeState `json:"civic_office,omitempty"`

	// v0.20.5 Philanthropy, Endowed Private Foundations, Child Trusts & Private Markets (omitempty for snapshot compat).
	TotalCharityDonatedUSD   kernel.Amount             `json:"total_charity_donated_usd,omitempty"`
	CharityDonationCount     int                       `json:"charity_donation_count,omitempty"`
	YTDCharitableGivingLocal kernel.Amount             `json:"ytd_charitable_giving_local,omitempty"`
	YTDCharityResetYear      int                       `json:"ytd_charity_reset_year,omitempty"`
	LastCharityBenefitTick   kernel.Tick               `json:"last_charity_benefit_tick,omitempty"`
	LastChildTrustTick       kernel.Tick               `json:"last_child_trust_tick,omitempty"`
	Foundation               *PrivateFoundationAccount `json:"foundation,omitempty"`
	AngelInvestments         []AngelInvestment         `json:"angel_investments,omitempty"`
	LPFundCommitments        []LPFundCommitment        `json:"lp_fund_commitments,omitempty"`

	// v0.21.0 Climate TPS Humanitarian Asylum eligibility window (12m post Major/Catastrophic disaster).
	ClimateTPSUntilTick  kernel.Tick `json:"climate_tps_until_tick,omitempty"`
	ClimateTPSOriginISO3 string      `json:"climate_tps_origin_iso3,omitempty"`

	// v1.1.0 Regulated Professions (Medicine, Surgery & Law) training & credential discipline (omitempty for snapshot compat).
	ClinicalTraining   *ClinicalTrainingProgress `json:"clinical_training,omitempty"`
	LegalTraining      *LegalTrainingProgress    `json:"legal_training,omitempty"`
	RevokedCredTags    map[string]bool           `json:"revoked_cred_tags,omitempty"`
	SuspendedCredUntil map[string]kernel.Tick    `json:"suspended_cred_until,omitempty"`

	// v1.2.0 Latent Predispositions & Socioeconomic Education Crossroads (omitempty for snapshot compat).
	LatentAptitudes     LatentAptitudes   `json:"latent_aptitudes,omitempty"`
	AptitudeDiscovery   map[string]string `json:"aptitude_discovery,omitempty"` // axis -> "hinted" | "observed"
	UniCrossroadsCount  int               `json:"uni_crossroads_count,omitempty"`
	PendingOpenEduModal bool              `json:"pending_open_edu_modal,omitempty"`

	// v1.3.0 Active Parenting, Per-Parent Care Plans & Self/Reciprocal Elder Care (omitempty for snapshot compat).
	ParentCarePlans   []ParentCarePlan     `json:"parent_care_plans,omitempty"`
	SelfElderCareMode string               `json:"self_elder_care_mode,omitempty"`
	ReciprocalCare    *ReciprocalCareOffer `json:"reciprocal_care,omitempty"`

	// v0.21.1 Milestones, Parent Caregiving, Destination Travel & Gap Year (omitempty for snapshot compat).
	LastBirthdayMilestoneAge int         `json:"last_birthday_milestone_age,omitempty"`
	ParentCareMode           string      `json:"parent_care_mode,omitempty"`
	ParentCarePrompted       bool        `json:"parent_care_prompted,omitempty"`
	VisitedISO3s             []string    `json:"visited_iso3s,omitempty"`
	TripsTaken               int         `json:"trips_taken,omitempty"`
	GapYearPrompted          bool        `json:"gap_year_prompted,omitempty"`
	GapYearActiveUntil       kernel.Tick `json:"gap_year_active_until,omitempty"`

	// v0.21.2 3-Generation Dynasties & Family Lineage (omitempty for snapshot compat).
	DynastyGeneration  int              `json:"dynasty_generation,omitempty"`
	DynastySurnameEN   string           `json:"dynasty_surname_en,omitempty"`
	DynastySurnameRU   string           `json:"dynasty_surname_ru,omitempty"`
	DynastyFounderID   kernel.EntityID  `json:"dynasty_founder_id,omitempty"`
	DynastyFoundedTick kernel.Tick      `json:"dynasty_founded_tick,omitempty"`
	DynastyLineage     []AncestorRecord `json:"dynasty_lineage,omitempty"`

	// v0.21.3 Bucket List & Aspirations, and Non-Criminal Civil Lawsuits (omitempty for snapshot compat).
	BucketList       []BucketGoalRecord     `json:"bucket_list,omitempty"`
	ActiveCivilCases []CivilLawsuit         `json:"active_civil_cases,omitempty"`
	CivilHistory     []CivilLawsuitRecord   `json:"civil_history,omitempty"`
	CivilCooldowns   map[string]kernel.Tick `json:"civil_cooldowns,omitempty"`

	// v1.4.0 Family Office, Capital Tax Ledger, Sanctions Escrow, Remittances, Family Reunification & Heritage Languages (omitempty for snapshot compat).
	FamilyOfficeID         kernel.EntityID                     `json:"family_office_id,omitempty"`
	TaxLedger              *CapitalTaxLedger                   `json:"tax_ledger,omitempty"`
	LifetimeGiftUsedUSD    kernel.Amount                       `json:"lifetime_gift_used_usd,omitempty"`
	FrozenOffshoreUSD      kernel.Amount                       `json:"frozen_offshore_usd,omitempty"`
	FrozenEscrowByCcy      map[kernel.ResourceID]kernel.Amount `json:"frozen_escrow_by_ccy,omitempty"`
	LastSanctionsLicTick   kernel.Tick                         `json:"last_sanctions_lic_tick,omitempty"`
	Remittances            []RemittanceOrder                   `json:"remittances,omitempty"`
	SponsoredRelatives     []SponsorshipRecord                 `json:"sponsored_relatives,omitempty"`
	HeritageLangIDs        []string                            `json:"heritage_lang_ids,omitempty"`
	HeritageLangPlan       string                              `json:"heritage_lang_plan,omitempty"`
	EmigratedUnderAge12    bool                                `json:"emigrated_under_age_12,omitempty"`
	SchoolTransitionMonths int                                 `json:"school_transition_months,omitempty"`

	// v1.6.0 Adult Quick-Start & Evolved World spawn metadata (omitempty for golden snapshot compat).
	QuickStartPreset string `json:"quick_start_preset,omitempty"`
	WorldOriginYear  int    `json:"world_origin_year,omitempty"`

	// v2.10.0 Stateful Long-Arc Memory Anchors (capped <= 24, omitempty for golden snapshot compat).
	MemoryAnchors []MemoryAnchor `json:"memory_anchors,omitempty"`

	// v2.11.0 Organic Soft-Caps backward-compatible scalar->slice upgrades (omitempty for golden snapshot compat).
	ActiveSideHustles     []ActiveSideHustleRecord `json:"active_side_hustles,omitempty"`
	EnrolledDegrees       []EnrolledDegree         `json:"enrolled_degrees,omitempty"`
	ActiveLanguageCourses []string                 `json:"active_language_courses,omitempty"`

	// v2.12.0 Inventor's Lab prototypes (capped <= 16) and Pro/Combat Sports career profile (omitempty for golden snapshot compat).
	Prototypes    []PrototypeProject `json:"prototypes,omitempty"`
	SportsProfile *SportsCareerState `json:"sports_profile,omitempty"`

	// v2.21.0 Wave L: Performing Arts (Idol / Symphony), Go/Chess Ratings & Local Team Fandom (omitempty).
	IdolCareer   *IdolCareerState      `json:"idol_career,omitempty"`
	Symphony     *SymphonyCareerState  `json:"symphony,omitempty"`
	BoardGames   *BoardGameRatingState `json:"board_games,omitempty"`
	FavoriteClub *FavoriteClubState    `json:"favorite_club,omitempty"`

	// v2.14.0 Memory UX, Death Epilogue, Emergent Age-5 Temperament & Childhood Gifts (omitempty for golden snapshot compat).
	StarredChronicleSeqs    []uint64              `json:"starred_chronicle_seqs,omitempty"`
	PlayerNotes             []PlayerJournalNote   `json:"player_notes,omitempty"`
	CustomNickname          string                `json:"custom_nickname,omitempty"`
	CustomEpitaph           string                `json:"custom_epitaph,omitempty"`
	HeirLetter              string                `json:"heir_letter,omitempty"`
	FuneralWishes           string                `json:"funeral_wishes,omitempty"`
	LifetimeMetrics         *LifetimeMetrics      `json:"lifetime_metrics,omitempty"`
	Temperament             *ChildhoodTemperament `json:"temperament,omitempty"`
	ChildhoodGifts          []string              `json:"childhood_gifts,omitempty"`
	DiscoveredGifts         []string              `json:"discovered_gifts,omitempty"`
	ChildhoodDreamTrack     string                `json:"childhood_dream_track,omitempty"`
	ChildhoodDreamFulfilled bool                  `json:"childhood_dream_fulfilled,omitempty"`
	PauseReflectAgesSeen    []int                 `json:"pause_reflect_ages_seen,omitempty"`

	// v2.15.0 Subnational caste/stratum, traditional livelihoods, statelessness, mahr/kafala/foster & crisis/cohort state (omitempty).
	SocialStratum             string            `json:"social_stratum,omitempty"`
	TraditionalLivelihoodID   string            `json:"traditional_livelihood_id,omitempty"`
	BirthUnregistered         bool              `json:"birth_unregistered,omitempty"`
	StatelessCohortID         string            `json:"stateless_cohort_id,omitempty"`
	MahrDeferredAmount        kernel.Amount     `json:"mahr_deferred_amount,omitempty"`
	MahrCurrency              kernel.ResourceID `json:"mahr_currency,omitempty"`
	MahrCreditorID            kernel.EntityID   `json:"mahr_creditor_id,omitempty"`
	IsKafalaWard              bool              `json:"is_kafala_ward,omitempty"`
	IsFosterChild             bool              `json:"is_foster_child,omitempty"`
	FosterAgingOutPrompted    bool              `json:"foster_aging_out_prompted,omitempty"`
	MHCrisisWarnings          int               `json:"mh_crisis_warnings,omitempty"`
	UntreatedSevereMHMonths   int               `json:"untreated_severe_mh_months,omitempty"`
	CohortPeerCheckinAgesSeen []int             `json:"cohort_peer_checkin_ages_seen,omitempty"`

	// v2.16.0 Structured CLDR Onomastics tokens, Country-Calibrated Biological Milestones, MZ/DZ Multiples & Birth Studio (omitempty).
	NameOrder            string `json:"name_order,omitempty"`
	GivenNameEN          string `json:"given_name_en,omitempty"`
	GivenNameRU          string `json:"given_name_ru,omitempty"`
	Surname1EN           string `json:"surname1_en,omitempty"`
	Surname1RU           string `json:"surname1_ru,omitempty"`
	Surname2EN           string `json:"surname2_en,omitempty"`
	Surname2RU           string `json:"surname2_ru,omitempty"`
	PatronymicEN         string `json:"patronymic_en,omitempty"`
	HonorificEN          string `json:"honorific_en,omitempty"`
	HonorificRU          string `json:"honorific_ru,omitempty"`
	MenarcheAgeMonths    int    `json:"menarche_age_months,omitempty"`
	MenarcheOccurred     bool   `json:"menarche_occurred,omitempty"`
	VoiceBreakAgeMonths  int    `json:"voice_break_age_months,omitempty"`
	VoiceBreakOccurred   bool   `json:"voice_break_occurred,omitempty"`
	MenopauseAgeMonths   int    `json:"menopause_age_months,omitempty"`
	MenopauseOccurred    bool   `json:"menopause_occurred,omitempty"`
	SurgicalMenopause    bool   `json:"surgical_menopause,omitempty"`
	HRTActive            bool   `json:"hrt_active,omitempty"`
	MultipleBirthGroupID uint64 `json:"multiple_birth_group_id,omitempty"`
	Zygosity             string `json:"zygosity,omitempty"` // "mz" | "dz" | "tz"
	BirthOrderInMultiple int    `json:"birth_order_in_multiple,omitempty"`
	PregnancyZygosity    string `json:"pregnancy_zygosity,omitempty"`
	BirthMonth           int    `json:"birth_month,omitempty"` // 1..12
	FamilyStructure      string `json:"family_structure,omitempty"`

	// v2.17.0 Wave H: School Tracking, Youth Rites, Lifelong Higher-Ed, Named Research, Adaptation & Military Career (omitempty).
	SecondaryTrackID          string                   `json:"secondary_track_id,omitempty"`
	SchoolEntryChoice         string                   `json:"school_entry_choice,omitempty"` // "" | "redshirt" | "early_entry"
	MagnetSchool              string                   `json:"magnet_school,omitempty"`       // "" | "gifted_science" | "arts_magnet" | "sports_magnet"
	HomeschoolActive          bool                     `json:"homeschool_active,omitempty"`
	FutokoActive              bool                     `json:"futoko_active,omitempty"`
	NationalExamID            string                   `json:"national_exam_id,omitempty"`
	NationalExamScore         float64                  `json:"national_exam_score,omitempty"`
	ExamRetakeMonthsLeft      int                      `json:"exam_retake_months_left,omitempty"`
	ExamRetakeCount           int                      `json:"exam_retake_count,omitempty"`
	ClubTournamentStage       int                      `json:"club_tournament_stage,omitempty"` // 0..3
	PersonalQuirks            []string                 `json:"personal_quirks,omitempty"`
	EnrolledStudyMode         string                   `json:"enrolled_study_mode,omitempty"`
	CompletedCreditsByFaculty map[string]int           `json:"completed_credits_by_faculty,omitempty"`
	SemesterExchange          *SemesterExchangeState   `json:"semester_exchange,omitempty"`
	ResearchRecords           []ResearchRecord         `json:"research_records,omitempty"`
	HIndex                    int                      `json:"h_index,omitempty"`
	LicenseAdaptations        []LicenseAdaptationState `json:"license_adaptations,omitempty"`
	MilitaryServiceMonths     int                      `json:"military_service_months,omitempty"`
	Military                  *MilitaryCareerState     `json:"military,omitempty"`
	SurvivorStipend           *SurvivorStipendState    `json:"survivor_stipend,omitempty"`

	// v2.18.0 Wave I: Financial inclusion, retail FX, shelter tiers, commute mode, self-build, named benefits & foundation chair (omitempty).
	BankingTier                string                              `json:"banking_tier,omitempty"` // ""|"formal_bank"|"mobile_money"|"unbanked"
	RetailFXBalances           map[kernel.ResourceID]kernel.Amount `json:"retail_fx_balances,omitempty"`
	ShelterStage               string                              `json:"shelter_stage,omitempty"` // ""|"rough_sleeping"|"public_shelter"|"transitional_housing"
	CommuteMode                string                              `json:"commute_mode,omitempty"`  // ""|"walk"|"transit"|"car"|"remote"
	CommuteZone                string                              `json:"commute_zone,omitempty"`  // ""|"downtown"|"suburb"
	SelfBuild                  *SelfBuildProject                   `json:"self_build,omitempty"`
	PrivatizationOffered       bool                                `json:"privatization_offered,omitempty"`
	LastPFDPayoutYear          int                                 `json:"last_pfd_payout_year,omitempty"`
	LastNamedBenefitTick       kernel.Tick                         `json:"last_named_benefit_tick,omitempty"`
	ActiveChildBenefitKey      string                              `json:"active_child_benefit_key,omitempty"`
	ActiveDisabilityBenefitKey string                              `json:"active_disability_benefit_key,omitempty"`
	FoundationChairRole        bool                                `json:"foundation_chair_role,omitempty"`
	YTDInflowLocal             kernel.Amount                       `json:"ytd_inflow_local,omitempty"`
	YTDOutflowLocal            kernel.Amount                       `json:"ytd_outflow_local,omitempty"`
	YTDResetYear               int                                 `json:"ytd_reset_year,omitempty"`
	InheritedTick              kernel.Tick                         `json:"inherited_tick,omitempty"`
	LifetimeInflowUSD          kernel.Amount                       `json:"lifetime_inflow_usd,omitempty"`
	LifetimeOutflowUSD         kernel.Amount                       `json:"lifetime_outflow_usd,omitempty"`
	PostInheritInflowUSD       kernel.Amount                       `json:"post_inherit_inflow_usd,omitempty"`
	PostInheritOutflowUSD      kernel.Amount                       `json:"post_inherit_outflow_usd,omitempty"`

	// v2.19.0 Wave J: Consolidated disability/neurodivergence, Vaupel frailty, local alumni,
	// US EB-2/EB-3 priority queue, irregular entry/PRK defection, civic duties, wrongful conviction & deportation (omitempty).
	Disability               *DisabilityProfile `json:"disability,omitempty"`
	FrailtyZ                 float64            `json:"frailty_z,omitempty"`
	AlumniInstitutionID      string             `json:"alumni_institution_id,omitempty"`
	USPriorityDateTick       kernel.Tick        `json:"us_priority_date_tick,omitempty"`
	USImmigrationCategory    string             `json:"us_immigration_category,omitempty"`
	IrregularEntryISO3       string             `json:"irregular_entry_iso3,omitempty"`
	PRKDefectionStage        int                `json:"prk_defection_stage,omitempty"`
	PRKBrokerDebtUSD         kernel.Amount      `json:"prk_broker_debt_usd,omitempty"`
	LastDefectionAttemptTick kernel.Tick        `json:"last_defection_attempt_tick,omitempty"`
	DefectionAttemptsCount   int                `json:"defection_attempts_count,omitempty"`
	LastBloodDonationTick    kernel.Tick        `json:"last_blood_donation_tick,omitempty"`
	BloodDonationsCount      int                `json:"blood_donations_count,omitempty"`
	LastJuryDutyTick         kernel.Tick        `json:"last_jury_duty_tick,omitempty"`
	WrongfulConvictionID     string             `json:"wrongful_conviction_id,omitempty"`
	DeportationPendingISO3   string             `json:"deportation_pending_iso3,omitempty"`
	DeportationBanUntilTick  kernel.Tick        `json:"deportation_ban_until_tick,omitempty"`

	// v2.20.0 Wave K: Citizen voting history (omitempty).
	LastElectionVoteTick  kernel.Tick `json:"last_election_vote_tick,omitempty"`
	LastVotedElectionTick kernel.Tick `json:"last_voted_election_tick,omitempty"`
	VotesCastCount        int         `json:"votes_cast_count,omitempty"`

	// v2.22.0 Wave M: 4-Axis Behavioral Typology [Horizon, Venture, Devotion, Purpose] in [-100, +100] (omitzero for golden compat).
	Typology [4]int8 `json:"typology,omitzero"`

	// v2.23.0 Wave N: Daily Agency, Wishes/Fears/Goals/Vows, 40-Block Life Rhythm, Moodlets, Rituals,
	// Magnum Opus Passion Projects, Themed Collections, Homesteading & Alternative Dwellings (omitempty for golden compat).
	Whims                   []ActiveWhim           `json:"whims,omitempty"`
	CustomGoals             []CustomGoal           `json:"custom_goals,omitempty"`
	LifeVows                []ActiveVow            `json:"life_vows,omitempty"`
	RoutineAlloc            *[6]uint8              `json:"routine_alloc,omitempty"`
	Moodlets                []Moodlet              `json:"moodlets,omitempty"`
	Rituals                 []string               `json:"rituals,omitempty"`
	PassionProjects         []PassionProject       `json:"passion_projects,omitempty"`
	CollectionPieces        []OwnedCollectionPiece `json:"collection_pieces,omitempty"`
	LoanedCollections       []string               `json:"loaned_collections,omitempty"`
	Homestead               *HomesteadState        `json:"homestead,omitempty"`
	DwellingMeta            *DwellingMeta          `json:"dwelling_meta,omitempty"`
	TotalWhimsFulfilled     int                    `json:"total_whims_fulfilled,omitempty"`
	TotalVowMonthsSustained int                    `json:"total_vow_months_sustained,omitempty"`
	JournalRitualEntries    int                    `json:"journal_ritual_entries,omitempty"`

	// v5.0.0 Institutional realism, 6-axis bias recourse, work FTE, health/loan plans & national regimes (omitempty for v4.8.0 golden compat).
	WorkFTEBps                   int               `json:"work_fte_bps,omitempty"`
	COBRACoverageKind            string            `json:"cobra_coverage_kind,omitempty"`
	COBRAMonthsLeft              int               `json:"cobra_months_left,omitempty"`
	FMLAMonthsUsedYTD            int               `json:"fmla_months_used_ytd,omitempty"`
	FMLAResetYear                int               `json:"fmla_reset_year,omitempty"`
	StudentLoanRepaymentPlan     string            `json:"student_loan_repayment_plan,omitempty"`
	PSLFQualifyingMonths         int               `json:"pslf_qualifying_months,omitempty"`
	FrozenDepositLocal           kernel.Amount     `json:"frozen_deposit_local,omitempty"`
	FrozenDepositCurrency        kernel.ResourceID `json:"frozen_deposit_currency,omitempty"`
	PublicHousingQueueScheme     string            `json:"public_housing_queue_scheme,omitempty"`
	PublicHousingQueueTicks      int               `json:"public_housing_queue_ticks,omitempty"`
	JeonseDepositLocal           kernel.Amount     `json:"jeonse_deposit_local,omitempty"`
	PresaleEscrowLocal           kernel.Amount     `json:"presale_escrow_local,omitempty"`
	PresaleDeliveryTick          kernel.Tick       `json:"presale_delivery_tick,omitempty"`
	UndergroundStudyCount        int               `json:"underground_study_count,omitempty"`
	DiscriminationEvidenceStreak int               `json:"discrimination_evidence_streak,omitempty"`
	HukouPoints                  int               `json:"hukou_points,omitempty"`
	FertilityCryoAge             int               `json:"fertility_cryo_age,omitempty"`
	TrailingSpouseEADActive      bool              `json:"trailing_spouse_ead_active,omitempty"`
	HagueConsentObtained         bool              `json:"hague_consent_obtained,omitempty"`
}

// SelfBuildProject tracks mortgage-free 4-stage incremental rural/owner home construction (v2.18.0 H4).
type SelfBuildProject struct {
	CityID        kernel.EntityID   `json:"city_id"`
	Currency      kernel.ResourceID `json:"currency"`
	Stage         int               `json:"stage"` // 1: Land/Plot, 2: Structural Shell (livable), 3: Roof & Utilities, 4: Finished Home
	TotalSpent    kernel.Amount     `json:"total_spent"`
	TargetValue   kernel.Amount     `json:"target_value"`
	StartedTick   kernel.Tick       `json:"started_tick"`
	LastStageTick kernel.Tick       `json:"last_stage_tick"`
	PropertyID    kernel.EntityID   `json:"property_id,omitempty"`
}

// IsBirthRegistered reports whether the person's birth is formally registered (defaults to true for pre-v2.15.0 saves).
func (pc PersonComponent) IsBirthRegistered() bool {
	return !pc.BirthUnregistered
}

// SetBirthRegistered updates the birth registration status while keeping zero-value true for backward compatibility.
func (pc *PersonComponent) SetBirthRegistered(registered bool) {
	if pc != nil {
		pc.BirthUnregistered = !registered
	}
}

// PlayerJournalNote stores one player-authored 1-line memoir annotation (<= 160 runes, cap 64 per life).
type PlayerJournalNote struct {
	Tick kernel.Tick `json:"tick"`
	Seq  uint64      `json:"seq,omitempty"`
	Text string      `json:"text"`
}

// LifetimeMetrics tracks lightweight quirk/trivia counters rendered on the Death Screen ("Life in Quirky Numbers").
type LifetimeMetrics struct {
	CoffeesOrTeas  int `json:"coffees_or_teas,omitempty"`
	BooksRead      int `json:"books_read,omitempty"`
	FlightsTaken   int `json:"flights_taken,omitempty"`
	PetsLoved      int `json:"pets_loved,omitempty"`
	YearsWorked    int `json:"years_worked,omitempty"`
	LettersWritten int `json:"letters_written,omitempty"`
}

// ChildhoodTemperament models Rothbart CBQ continuous infant/early-childhood temperament axes (1..100)
// that emerge into starting personality Traits at Age 5.
type ChildhoodTemperament struct {
	Surgency            int  `json:"surgency"`             // 1..100 (extraversion/activity)
	NegativeAffectivity int  `json:"negative_affectivity"` // 1..100 (caution/sensitivity)
	EffortfulControl    int  `json:"effortful_control"`    // 1..100 (diligence/focus)
	Emerged             bool `json:"emerged,omitempty"`
}

// Memory UX structural caps (v2.14.0).
const (
	MaxStarredChronicleSeqs = 32
	MaxPlayerJournalNotes   = 64
	MaxPlayerNoteRunes      = 160
	MaxHeirLetterRunes      = 400
	MaxNicknameRunes        = 40
	MaxEpitaphRunes         = 140
	MaxFuneralWishesRunes   = 200
)

// CapitalTaxLedger tracks annual realized capital gains/losses, loss carryforward, and wash-sale windows (v1.4.0).
type CapitalTaxLedger struct {
	TaxYear           int                                 `json:"tax_year"`
	YTDRealizedGain   map[kernel.ResourceID]kernel.Amount `json:"ytd_realized_gain,omitempty"`
	YTDRealizedLoss   map[kernel.ResourceID]kernel.Amount `json:"ytd_realized_loss,omitempty"`
	LossCarryforward  map[kernel.ResourceID]kernel.Amount `json:"loss_carryforward,omitempty"`
	WashSaleLocks     map[kernel.EntityID]kernel.Tick     `json:"wash_sale_locks,omitempty"`
	WashSaleLossByMkt map[kernel.EntityID]kernel.Amount   `json:"wash_sale_loss_by_mkt,omitempty"`
}

// FamilyOfficeComponent stores state for a player-founded SFO or external-LP MFO vehicle (v1.4.0).
type FamilyOfficeComponent struct {
	OwnerID             kernel.EntityID   `json:"owner_id"`
	CountryID           kernel.EntityID   `json:"country_id"`
	Currency            kernel.ResourceID `json:"currency"`
	Tier                string            `json:"tier"` // sfo | mfo
	FoundedTick         kernel.Tick       `json:"founded_tick"`
	GPCapital           kernel.Amount     `json:"gp_capital"`
	ExternalLPCommitted kernel.Amount     `json:"external_lp_committed,omitempty"`
	ExternalLPCapital   kernel.Amount     `json:"external_lp_capital,omitempty"`
	ExternalLPNAV       kernel.Amount     `json:"external_lp_nav,omitempty"`
	HighWaterMark       kernel.Amount     `json:"high_water_mark,omitempty"`
	AccruedCarry        kernel.Amount     `json:"accrued_carry,omitempty"`
	OpExContractID      kernel.ContractID `json:"opex_contract_id,omitempty"`
	LastFundraiseTick   kernel.Tick       `json:"last_fundraise_tick,omitempty"`
	LastCarryTick       kernel.Tick       `json:"last_carry_tick,omitempty"`
	Strategy            string            `json:"strategy,omitempty"`
	PriorYearLPNAV      kernel.Amount     `json:"prior_year_lp_nav,omitempty"`
	TaxLedger           *CapitalTaxLedger `json:"tax_ledger,omitempty"`
}

// LandDevState tracks phased ground-up construction on raw/agricultural land (v1.4.0).
type LandDevState struct {
	TargetClass      string          `json:"target_class"`
	TargetTier       string          `json:"target_tier"`
	Phase            string          `json:"phase"` // permitting | construction
	StartTick        kernel.Tick     `json:"start_tick"`
	PhaseEndTick     kernel.Tick     `json:"phase_end_tick"`
	HardBudget       kernel.Amount   `json:"hard_budget"`
	SpentSoFar       kernel.Amount   `json:"spent_so_far"`
	MonthlyDraw      kernel.Amount   `json:"monthly_draw"`
	ConstructionLoan kernel.EntityID `json:"construction_loan,omitempty"`
	OverrunCount     int             `json:"overrun_count,omitempty"`
}

// RemittanceOrder tracks a standing cross-border or domestic family remittance transfer (v1.4.0).
type RemittanceOrder struct {
	ID                 string            `json:"id"`
	RecipientID        kernel.EntityID   `json:"recipient_id"`
	ContractID         kernel.ContractID `json:"contract_id,omitempty"`
	TargetCountryID    kernel.EntityID   `json:"target_country_id"`
	SendCurrency       kernel.ResourceID `json:"send_currency"`
	ReceiveCurrency    kernel.ResourceID `json:"receive_currency"`
	MonthlyAmountMinor kernel.Amount     `json:"monthly_amount_minor"`
	CorridorFeeBps     int64             `json:"corridor_fee_bps"`
	CreatedTick        kernel.Tick       `json:"created_tick"`
	TotalSentUSD       kernel.Amount     `json:"total_sent_usd,omitempty"`
	Active             bool              `json:"active"`
}

// SponsorshipRecord tracks an active or completed family-reunification visa sponsorship (v1.4.0).
type SponsorshipRecord struct {
	RelativeID           kernel.EntityID `json:"relative_id"`
	TargetCountryID      kernel.EntityID `json:"target_country_id"`
	TargetISO3           string          `json:"target_iso3"`
	RelationKind         string          `json:"relation_kind"`
	FiledTick            kernel.Tick     `json:"filed_tick"`
	ApproveTick          kernel.Tick     `json:"approve_tick"`
	SponsorshipUntilTick kernel.Tick     `json:"sponsorship_until_tick,omitempty"`
	Status               string          `json:"status"` // queued | approved | arrived | denied
}

// AncestorRecord captures one predecessor generation summary preserved along the dynasty lineage (v0.21.2).
type AncestorRecord struct {
	EntityID         kernel.EntityID `json:"entity_id"`
	Generation       int             `json:"generation"`
	FullNameEN       string          `json:"full_name_en,omitempty"`
	FullNameRU       string          `json:"full_name_ru,omitempty"`
	BirthTick        kernel.Tick     `json:"birth_tick,omitempty"`
	EndTick          kernel.Tick     `json:"end_tick,omitempty"`
	DeathCauseKey    string          `json:"death_cause_key,omitempty"`
	FinalNetWorthUSD kernel.Amount   `json:"final_net_worth_usd,omitempty"`
	PeakCareerDefID  string          `json:"peak_career_def_id,omitempty"`
	CountryISO3      string          `json:"country_iso3,omitempty"`
	HeirID           kernel.EntityID `json:"heir_id,omitempty"`
	BucketCompleted  int             `json:"bucket_completed,omitempty"`
	BucketTotal      int             `json:"bucket_total,omitempty"`
}

// BucketGoalRecord persists one selected lifetime aspiration and completion state (v0.21.3).
type BucketGoalRecord struct {
	GoalID        string      `json:"goal_id"`
	SelectedTick  kernel.Tick `json:"selected_tick,omitempty"`
	Completed     bool        `json:"completed,omitempty"`
	CompletedTick kernel.Tick `json:"completed_tick,omitempty"`
}

// CivilLawsuit tracks an active non-criminal civil docket proceeding independent of criminal LegalStatus (v0.21.3).
type CivilLawsuit struct {
	CaseID                string        `json:"case_id"`
	Kind                  string        `json:"kind"`
	Role                  string        `json:"role"` // plaintiff | defendant
	CountryISO3           string        `json:"country_iso3"`
	ClaimUSD              kernel.Amount `json:"claim_usd"`
	SettlementUSD         kernel.Amount `json:"settlement_usd"`
	RetainedCounsel       bool          `json:"retained_counsel,omitempty"`
	FiledTick             kernel.Tick   `json:"filed_tick"`
	ResolveTick           kernel.Tick   `json:"resolve_tick"`
	WinOdds               float64       `json:"win_odds"`
	Axis                  string        `json:"axis,omitempty"`
	EvidenceStreak        int           `json:"evidence_streak,omitempty"`
	RetaliationRisk       float64       `json:"retaliation_risk,omitempty"`
	ReinstatementEligible bool          `json:"reinstatement_eligible,omitempty"`
}

// CivilLawsuitRecord archives one resolved non-criminal civil dispute outcome (v0.21.3).
type CivilLawsuitRecord struct {
	CaseID       string        `json:"case_id"`
	Kind         string        `json:"kind"`
	Role         string        `json:"role"`
	Outcome      string        `json:"outcome"` // won | lost | settled
	NetDeltaUSD  kernel.Amount `json:"net_delta_usd,omitempty"`
	ResolvedTick kernel.Tick   `json:"resolved_tick"`
}

// CivicOfficeState persists personal elected/appointed civic office, active electoral campaign & scandal state.
type CivicOfficeState struct {
	CountryID             kernel.EntityID   `json:"country_id"`
	CountryISO3           string            `json:"country_iso3"`
	CityID                kernel.EntityID   `json:"city_id,omitempty"`
	Currency              kernel.ResourceID `json:"currency,omitempty"`
	Track                 string            `json:"track"` // electoral | bureaucratic | appointive | opposition
	Rung                  int               `json:"rung"`  // 0=candidate only, 1..4=held office
	TitleKey              string            `json:"title_key,omitempty"`
	TermStartTick         kernel.Tick       `json:"term_start_tick,omitempty"`
	TermEndTick           kernel.Tick       `json:"term_end_tick,omitempty"`
	ExecTermsServed       int               `json:"exec_terms_served,omitempty"`
	PeakRung              int               `json:"peak_rung,omitempty"`
	ApprovalRating        float64           `json:"approval_rating,omitempty"`
	CampaignActive        bool              `json:"campaign_active,omitempty"`
	CampaignTargetRung    int               `json:"campaign_target_rung,omitempty"`
	CampaignResolveTick   kernel.Tick       `json:"campaign_resolve_tick,omitempty"`
	CampaignOpposition    bool              `json:"campaign_opposition,omitempty"`
	CampaignWarChestLocal kernel.Amount     `json:"campaign_war_chest_local,omitempty"`
	CampaignActionsUsed   int               `json:"campaign_actions_used,omitempty"`
	CampaignBoostLogOdds  float64           `json:"campaign_boost_log_odds,omitempty"`
	LastCampaignActTick   kernel.Tick       `json:"last_campaign_act_tick,omitempty"`
	LastPolicyTick        kernel.Tick       `json:"last_policy_tick,omitempty"`
	LastTaskforceTick     kernel.Tick       `json:"last_taskforce_tick,omitempty"`
	LastIllicitFundsTick  kernel.Tick       `json:"last_illicit_funds_tick,omitempty"`
	IllicitFundsTaken     int               `json:"illicit_funds_taken,omitempty"`
	IllicitFundsUSD       kernel.Amount     `json:"illicit_funds_usd,omitempty"`
	ScandalHeat           float64           `json:"scandal_heat,omitempty"`

	// v2.20.0 Wave K: Expanded constitutional office ladder, party/nomination state, rivals, impeachment & post-presidency (omitempty).
	OfficeRole              string            `json:"office_role,omitempty"`
	CabinetPortfolio        string            `json:"cabinet_portfolio,omitempty"`
	PartyID                 string            `json:"party_id,omitempty"`
	NominationPath          string            `json:"nomination_path,omitempty"` // ""|"major"|"minor"|"independent"
	PrimaryWon              bool              `json:"primary_won,omitempty"`
	PrimaryPartyID          string            `json:"primary_party_id,omitempty"`
	PrimaryTargetRole       string            `json:"primary_target_role,omitempty"`
	LastPrimaryTick         kernel.Tick       `json:"last_primary_tick,omitempty"`
	CampaignTargetRole      string            `json:"campaign_target_role,omitempty"`
	CampaignTargetPortfolio string            `json:"campaign_target_portfolio,omitempty"`
	CampaignRivalIDs        []kernel.EntityID `json:"campaign_rival_ids,omitempty"`
	ConstitutionalOverreach int               `json:"constitutional_overreach,omitempty"`
	ImpeachedCount          int               `json:"impeached_count,omitempty"`
	CensuredCount           int               `json:"censured_count,omitempty"`
	PostOffice              *PostOfficeState  `json:"post_office,omitempty"`
}

// RetirementAccount stores a country-scoped tax-advantaged retirement wrapper balance (EET or TEE).
type RetirementAccount struct {
	CountryISO3       string            `json:"country_iso3"`
	WrapperKey        string            `json:"wrapper_key"`
	Currency          kernel.ResourceID `json:"currency"`
	TaxTreatment      string            `json:"tax_treatment"` // "eet" | "tee"
	Balance           kernel.Amount     `json:"balance"`
	CostBasis         kernel.Amount     `json:"cost_basis"`
	YTDContrib        kernel.Amount     `json:"ytd_contrib"`
	YTDResetYear      int               `json:"ytd_reset_year,omitempty"`
	YTDRebateBasis    kernel.Amount     `json:"ytd_rebate_basis,omitempty"`
	LastContribTick   kernel.Tick       `json:"last_contrib_tick,omitempty"`
	LastContribAge    int               `json:"last_contrib_age,omitempty"`
	LastContribRebate kernel.Amount     `json:"last_contrib_rebate,omitempty"`
	UnlockAge         int               `json:"unlock_age"`
	EarlyPenaltyRate  float64           `json:"early_penalty_rate"`
}

// ConvictionRecord stores one historical criminal adjudication on PersonComponent.
type ConvictionRecord struct {
	ID             string        `json:"id"`
	OffenseID      string        `json:"offense_id"`
	Class          string        `json:"class"` // misdemeanor, felony_property, felony_violent, felony_organized, felony_white_collar
	CountryISO3    string        `json:"country_iso3"`
	ConvictedTick  kernel.Tick   `json:"convicted_tick"`
	CompletedTick  kernel.Tick   `json:"completed_tick,omitempty"`
	SentenceMonths int           `json:"sentence_months"`
	FineUSD        kernel.Amount `json:"fine_usd,omitempty"`
	Expunged       bool          `json:"expunged,omitempty"`
	ExpungedTick   kernel.Tick   `json:"expunged_tick,omitempty"`
}

// LegalCase tracks an active criminal prosecution between booking and sentencing.
type LegalCase struct {
	CaseID           string        `json:"case_id"`
	OffenseID        string        `json:"offense_id"`
	Class            string        `json:"class"`
	CountryISO3      string        `json:"country_iso3"`
	IllicitUSD       kernel.Amount `json:"illicit_usd"`
	EvidenceStrength string        `json:"evidence_strength"` // weak, moderate, strong
	BailUSD          kernel.Amount `json:"bail_usd"`
	BailEscrowUSD    kernel.Amount `json:"bail_escrow_usd,omitempty"`
	DetainedPretrial bool          `json:"detained_pretrial,omitempty"`
	PleaMonths       int           `json:"plea_months"`
	PleaFineUSD      kernel.Amount `json:"plea_fine_usd"`
	TrialMonths      int           `json:"trial_months"`
	TrialFineUSD     kernel.Amount `json:"trial_fine_usd"`
	ArrestedTick     kernel.Tick   `json:"arrested_tick"`
	TrialTick        kernel.Tick   `json:"trial_tick"`
	VictimInjured    bool          `json:"victim_injured,omitempty"`
}

// PrisonState persists standing routine, good behavior, study progress, and custodial bridge tags during incarceration.
type PrisonState struct {
	Routine                   string          `json:"routine"` // prison_ged_study, prison_workshop, prison_yard_pt, prison_hustle
	StartTick                 kernel.Tick     `json:"start_tick"`
	OrigSentenceMonths        int             `json:"orig_sentence_months"`
	ServedMonths              int             `json:"served_months"`
	GoodBehavior              float64         `json:"good_behavior"`
	Infractions               int             `json:"infractions,omitempty"`
	StudyMonths               int             `json:"study_months,omitempty"`
	PrisonEduCompleted        bool            `json:"prison_edu_completed,omitempty"`
	NextParoleTick            kernel.Tick     `json:"next_parole_tick,omitempty"`
	SnitchFlag                bool            `json:"snitch_flag,omitempty"`
	HasContrabandChannel      bool            `json:"has_contraband_channel,omitempty"`
	ContrabandGuardID         kernel.EntityID `json:"contraband_guard_id,omitempty"`
	SyndicateSponsorArchetype string          `json:"syndicate_sponsor_archetype,omitempty"`
	PrisonNetCount            int             `json:"prison_net_count,omitempty"`
}

// DelayedInvestigation tracks a tail audit/investigation lookback from T2/T3 white-collar operations.
type DelayedInvestigation struct {
	ID           string        `json:"id"`
	OffenseID    string        `json:"offense_id"`
	Class        string        `json:"class"`
	CountryISO3  string        `json:"country_iso3"`
	IllicitUSD   kernel.Amount `json:"illicit_usd"`
	AnnualHazard float64       `json:"annual_hazard"`
	ExpiresTick  kernel.Tick   `json:"expires_tick"`
}

// Visa / immigration authorization categories, work rights, tax regimes, entry statuses, and storylets (v0.14.0).
const (
	VisaCitizen              = "citizen"
	VisaFreeMovement         = "free_movement"
	VisaPermanentRes         = "permanent_res"
	VisaSkilledWork          = "skilled_work"
	VisaICT                  = "ict"
	VisaStudent              = "student"
	VisaPostStudyWork        = "post_study_work"
	VisaSpouseFamily         = "spouse_family"
	VisaInvestor             = "investor"
	VisaAsylum               = "asylum"
	VisaAncestryRepatriation = "ancestry_repatriation"
	VisaWorkingHoliday       = "working_holiday"
	VisaDigitalNomad         = "digital_nomad"
	VisaShortStay            = "short_stay"

	WorkRightFull          = "full"
	WorkRightEmployerBound = "employer_bound"
	WorkRightPartTime      = "part_time"
	WorkRightSeasonal      = "seasonal"
	WorkRightRemoteOnly    = "remote_only"
	WorkRightNone          = "none"

	TaxRegimeWorldwide    = "worldwide_standard"
	TaxRegimeSpecialExpat = "special_expat_flat"
	TaxRegimeTerritorial  = "territorial"
	TaxRegimeCitizenship  = "citizenship_based"
	TaxRegimeExemptDNV    = "dnv_exempt"

	VisaStatusHome         = "home"
	VisaStatusDomestic     = "domestic"
	VisaStatusFreeMove     = "free_move"
	VisaStatusActiveVisa   = "active_visa"
	VisaStatusVisaRequired = "visa_required"
	VisaStatusSanctioned   = "sanctioned_blocked"

	StoryletImmigrationStatusExpiry = "immigration_status_expiry"
	StoryletImmigrationAsylumDenied = "immigration_asylum_denied"
	StoryletWHVSponsorshipOffer     = "whv_sponsorship_offer"
)

// VisaRecord stores an immigration permit, sponsorship link, validity window, and tax modifier (v0.14.0).
type VisaRecord struct {
	CountryISO3           string            `json:"country_iso3"`
	CountryID             kernel.EntityID   `json:"country_id,omitempty"`
	Kind                  string            `json:"kind"`
	SponsorFirmID         kernel.EntityID   `json:"sponsor_firm_id,omitempty"`
	SponsorSpouseID       kernel.EntityID   `json:"sponsor_spouse_id,omitempty"`
	DependentIDs          []kernel.EntityID `json:"dependent_ids,omitempty"`
	LockedAssetID         kernel.EntityID   `json:"locked_asset_id,omitempty"`
	GrantedAtTick         kernel.Tick       `json:"granted_at_tick"`
	ExpiresAtTick         kernel.Tick       `json:"expires_at_tick"`
	GraceUntilTick        kernel.Tick       `json:"grace_until_tick,omitempty"`
	RenewableLeft         int               `json:"renewable_left,omitempty"`
	WorkRight             string            `json:"work_right"`
	PendingAdjudication   bool              `json:"pending_adjudication,omitempty"`
	AdjudicationTick      kernel.Tick       `json:"adjudication_tick,omitempty"`
	AsylumOriginISO3      string            `json:"asylum_origin_iso3,omitempty"`
	AsylumOriginCityDefID string            `json:"asylum_origin_city_def_id,omitempty"`
	AsylumAppealUsed      bool              `json:"asylum_appeal_used,omitempty"`
	IsClimateTPS          bool              `json:"is_climate_tps,omitempty"`
	ExpatTaxActiveUntil   kernel.Tick       `json:"expat_tax_until,omitempty"`
	ExpatFlatTaxRate      float64           `json:"expat_flat_tax_rate,omitempty"`
}

// CareerComponent tracks a person's active employment, remote tier, ladder rung, branch, grade, salary, and tenure.
type CareerComponent struct {
	EmployerID             kernel.EntityID   `json:"employer_id,omitempty"`
	EmployerCityID         kernel.EntityID   `json:"employer_city_id,omitempty"`
	EmployerCountryID      kernel.EntityID   `json:"employer_country_id,omitempty"`
	CareerDefID            string            `json:"career_def_id,omitempty"`
	SectorID               string            `json:"sector_id,omitempty"`
	TrackID                string            `json:"track_id,omitempty"`
	Branch                 string            `json:"branch,omitempty"`
	GradeKey               string            `json:"grade_key,omitempty"`
	Rung                   int               `json:"rung,omitempty"`
	RemoteTier             string            `json:"remote_tier,omitempty"` // "onsite", "domestic", "regional", "global"
	Currency               kernel.ResourceID `json:"currency,omitempty"`
	MonthlySalary          kernel.Amount     `json:"monthly_salary,omitempty"`
	BaseMonthlySalary      kernel.Amount     `json:"base_monthly_salary,omitempty"`
	BandwidthCost          int               `json:"bandwidth_cost,omitempty"`
	TenureMonths           int               `json:"tenure_months,omitempty"`
	Performance            float64           `json:"performance,omitempty"` // 0..100
	CumulativeMNCMonths    int               `json:"cumulative_mnc_months,omitempty"`
	ExpatStipendMonthly    kernel.Amount     `json:"expat_stipend_monthly,omitempty"`
	ExpatStipendMonthsLeft int               `json:"expat_stipend_months_left,omitempty"`
	ExpatMonthsAbroad      int               `json:"expat_months_abroad,omitempty"`
	LastCOLACPIIndex       float64           `json:"last_cola_cpi_index,omitempty"`
	LastCOLANegotiateTick  kernel.Tick       `json:"last_cola_negotiate_tick,omitempty"`
}

// Housing arrangements, 7 residential tiers, multifamily/agri/CRE classes/grades, property use modes, and loan constants (v0.15.0 / v0.20.4).
const (
	HousingParents              = "parents"
	HousingRoommates            = "roommates"
	HousingRent                 = "rent"
	HousingOwnedPrimary         = "owned_primary"
	HousingEmergency            = "emergency"
	HousingCamperVan            = "camper_van"
	HousingLiveaboardSailboat   = "liveaboard_sailboat"
	HousingOffGridCabin         = "off_grid_cabin"
	HousingIntentionalCohousing = "intentional_cohousing"

	TierStudio        = "studio"
	Tier1BR           = "apartment_1br"
	TierFamily        = "family_home"
	TierSuburban      = "suburban_house"
	TierPenthouse     = "luxury_penthouse"
	TierLuxuryVilla   = "luxury_villa_estate"
	TierPrivateIsland = "private_compound_island"

	PropClassResidential = "residential"
	PropClassMultifamily = "residential_multifamily"
	PropClassLandAgri    = "land_agri_timber"
	PropClassRetail      = "commercial_retail"
	PropClassOffice      = "commercial_office"
	PropClassWarehouse   = "commercial_warehouse"

	CommGradeSmall = "small"
	CommGradeMid   = "mid"
	CommGradePrime = "prime"

	MFGrade4Plex  = "mf_4plex"
	MFGrade12Unit = "mf_12unit"
	MFGrade40Unit = "mf_40unit"

	LandGradeSmallPlot  = "land_small_plot"
	LandGradeCropland   = "land_cropland"
	LandGradeTimberland = "land_timberland"

	PropUsePrimary         = "primary"
	PropUseRental          = "rental"
	PropUseVacation        = "vacation"
	PropUseShortTermRental = "short_term_rental"
	PropUseCommercialSelf  = "commercial_self"
	PropUseCommercialRent  = "commercial_rental"
	PropUseRenovating      = "renovating"

	StoryletRERenoPermitOverrun = "re_renovation_permit_overrun"
	StoryletRENonpayingEviction = "re_nonpaying_tenant_eviction"
	StoryletREMunicipalRezoning = "re_municipal_rezoning_vote"
	StoryletREVocationSTRReg    = "re_vacation_str_regulation"

	LoanKindMortgage        = "mortgage"
	LoanKindAuto            = "auto"
	LoanKindCreditLine      = "credit_line"
	LoanKindSBLOC           = "sbloc"
	LoanKindHELOC           = "heloc"
	LoanKindConstruction    = "construction"
	LoanKindReverseMortgage = "reverse_mortgage"
	LoanKindMoneylender     = "moneylender"

	RateTypeFixed    = "fixed"
	RateTypeVariable = "variable"
)

// PropertyComponent stores owned real estate state with occupancy lock, valuation sync, wear, co-ownership, flipping, and CRE premises link.
type PropertyComponent struct {
	CityID             kernel.EntityID   `json:"city_id"`
	Currency           kernel.ResourceID `json:"currency"`
	PurchasePrice      kernel.Amount     `json:"purchase_price"`
	CurrentValue       kernel.Amount     `json:"current_value"`
	MonthlyRent        kernel.Amount     `json:"monthly_rent"`
	IsPrimary          bool              `json:"is_primary"`
	OccupancyLockUntil kernel.Tick       `json:"occupancy_lock_until"`
	VacantMonths       int               `json:"vacant_months"`
	ManagedByAgency    bool              `json:"managed_by_agency"`

	// v0.15.0 residential/commercial tiers, live index valuation, physical condition, renovation, and premises linkage.
	PropertyClass         string          `json:"property_class,omitempty"`
	PropertyTier          string          `json:"property_tier,omitempty"`
	LoanEntityID          kernel.EntityID `json:"loan_entity_id,omitempty"`
	BaselinePropertyIndex float64         `json:"baseline_property_index,omitempty"`
	BaselineCPIIndex      float64         `json:"baseline_cpi_index,omitempty"`
	Condition             float64         `json:"condition,omitempty"`
	RenovationLevel       int             `json:"renovation_level,omitempty"`
	RenovationAgeMonths   int             `json:"renovation_age_months,omitempty"`
	RentAskMult           float64         `json:"rent_ask_mult,omitempty"`
	LeaseMonthsLeft       int             `json:"lease_months_left,omitempty"`
	OccupiedByBusinessID  kernel.EntityID `json:"occupied_by_business_id,omitempty"`
	CapacityHeadcount     int             `json:"capacity_headcount,omitempty"`
	AcquiredTick          kernel.Tick     `json:"acquired_tick,omitempty"`
	TaxArrears            kernel.Amount   `json:"tax_arrears,omitempty"`
	InsuranceLapsed       bool            `json:"insurance_lapsed,omitempty"`

	// v0.20.4 global real estate, vacation homes, co-ownership, multi-unit/agri land, and timed flipping fields.
	UseMode                string          `json:"use_mode,omitempty"`
	SavedUseMode           string          `json:"saved_use_mode,omitempty"`
	CoOwnerID              kernel.EntityID `json:"co_owner_id,omitempty"`
	CoOwnerShareBps        int64           `json:"co_owner_share_bps,omitempty"`
	JointMortgage          bool            `json:"joint_mortgage,omitempty"`
	MarketValueBasis       kernel.Amount   `json:"market_value_basis,omitempty"`
	PurchaseStampDuty      kernel.Amount   `json:"purchase_stamp_duty,omitempty"`
	DistressedPurchase     bool            `json:"distressed_purchase,omitempty"`
	RenovationCostBasis    kernel.Amount   `json:"renovation_cost_basis,omitempty"`
	RenovationLockUntil    kernel.Tick     `json:"renovation_lock_until,omitempty"`
	PendingRenovationLevel int             `json:"pending_renovation_level,omitempty"`
	RenovationOverrunFired bool            `json:"renovation_overrun_fired,omitempty"`
	TenantEvictionActive   bool            `json:"tenant_eviction_active,omitempty"`
	TenantArrearsMonths    int             `json:"tenant_arrears_months,omitempty"`
	RezonedBonusBps        int64           `json:"rezoned_bonus_bps,omitempty"`
	TotalUnits             int             `json:"total_units,omitempty"`
	OccupiedUnits          int             `json:"occupied_units,omitempty"`
	BiologicalGrowthBps    int64           `json:"biological_growth_bps,omitempty"`
	EventCooldownUntil     kernel.Tick     `json:"event_cooldown_until,omitempty"`

	// v1.4.0 Ground-up land development, HELOC 2nd-lien link, and bilateral sanctions freeze (omitempty for snapshot compat).
	Development       *LandDevState   `json:"development,omitempty"`
	HELOCLoanID       kernel.EntityID `json:"heloc_loan_id,omitempty"`
	FrozenByCountryID kernel.EntityID `json:"frozen_by_country_id,omitempty"`

	// v2.23.0 Wave N: Home Sanctuary Rooms & Interior Decor Style (omitempty for golden snapshot compat).
	Rooms      []RoomUpgrade `json:"rooms,omitempty"`
	DecorStyle string        `json:"decor_style,omitempty"`
}

// LoanComponent stores amortized or revolving debt linked to a KindLoan entity via RelOwes (v0.15.0 / v0.20.4).
type LoanComponent struct {
	LoanKind              string            `json:"loan_kind"` // mortgage, auto, credit_line
	RateType              string            `json:"rate_type"` // fixed, variable
	CountryID             kernel.EntityID   `json:"country_id"`
	Currency              kernel.ResourceID `json:"currency"`
	LenderID              kernel.EntityID   `json:"lender_id"`
	CollateralEntityID    kernel.EntityID   `json:"collateral_entity_id,omitempty"`
	ContractID            kernel.ContractID `json:"contract_id"`
	OriginalPrincipal     kernel.Amount     `json:"original_principal"`
	RemainingPrincipal    kernel.Amount     `json:"remaining_principal"`
	CreditLimit           kernel.Amount     `json:"credit_limit,omitempty"`
	AnnualRate            float64           `json:"annual_rate"`
	BaseSpread            float64           `json:"base_spread"`
	InitialRate           float64           `json:"initial_rate"`
	TermMonths            int               `json:"term_months"`
	RemainingMonths       int               `json:"remaining_months"`
	ResetCadenceTicks     int               `json:"reset_cadence_ticks,omitempty"`
	NextResetTick         kernel.Tick       `json:"next_reset_tick,omitempty"`
	LastRefiTick          kernel.Tick       `json:"last_refi_tick,omitempty"`
	PMISpread             float64           `json:"pmi_spread,omitempty"`
	CoBorrowerID          kernel.EntityID   `json:"co_borrower_id,omitempty"`
	CoBorrowerShareBps    int64             `json:"co_borrower_share_bps,omitempty"`
	MarginCallCount       int               `json:"margin_call_count,omitempty"`
	LienRank              int               `json:"lien_rank,omitempty"` // 1=senior, 2=heloc
	IsReverseMortgage     bool              `json:"is_reverse_mortgage,omitempty"`
	ReverseMonthlyDraw    kernel.Amount     `json:"reverse_monthly_draw,omitempty"`
	ReverseMaxPrincipal   kernel.Amount     `json:"reverse_max_principal,omitempty"`
	FXDenominatedCurrency kernel.ResourceID `json:"fx_denominated_currency,omitempty"`
	FXOriginationRate     float64           `json:"fx_origination_rate,omitempty"`
	RepaymentPlan         string            `json:"repayment_plan,omitempty"`
	PSLFQualifyingMonths  int               `json:"pslf_qualifying_months,omitempty"`
}

// BondHoldingComponent represents sovereign bond holdings with tenor, fixed coupon, duration PV, and haircut support (v0.16.0).
type BondHoldingComponent struct {
	CountryID           kernel.EntityID   `json:"country_id"`
	Currency            kernel.ResourceID `json:"currency"`
	Principal           kernel.Amount     `json:"principal"`
	YieldRate           float64           `json:"yield_rate"`
	TenorMonths         int               `json:"tenor_months,omitempty"`
	CouponRate          float64           `json:"coupon_rate,omitempty"`
	IssuedTick          kernel.Tick       `json:"issued_tick,omitempty"`
	MaturityTick        kernel.Tick       `json:"maturity_tick,omitempty"`
	PurchaseCost        kernel.Amount     `json:"purchase_cost,omitempty"`
	MoratoriumUntilTick kernel.Tick       `json:"moratorium_until_tick,omitempty"`
	HaircutCount        int               `json:"haircut_count,omitempty"`
	FrozenByCountryID   kernel.EntityID   `json:"frozen_by_country_id,omitempty"`
	IsInflationLinked   bool              `json:"is_inflation_linked,omitempty"`
	IndexBaseCPI        float64           `json:"index_base_cpi,omitempty"`
	OriginalPrincipal   kernel.Amount     `json:"original_principal,omitempty"`
}

// SavingsAccountComponent tracks a liquid HYSA or mobile-money micro-savings account (v2.18.0 H2).
type SavingsAccountComponent struct {
	CountryID         kernel.EntityID   `json:"country_id"`
	Currency          kernel.ResourceID `json:"currency"`
	Balance           kernel.Amount     `json:"balance"`
	AnnualRate        float64           `json:"annual_rate"`
	Spread            float64           `json:"spread,omitempty"`
	AccruedInterest   kernel.Amount     `json:"accrued_interest,omitempty"`
	IsMobileMicro     bool              `json:"is_mobile_micro,omitempty"`
	OpenedTick        kernel.Tick       `json:"opened_tick,omitempty"`
	FrozenByCountryID kernel.EntityID   `json:"frozen_by_country_id,omitempty"`
}

// DepositComponent tracks a fixed-term bank Certificate of Deposit (3m/12m/36m) in v0.20.3.
type DepositComponent struct {
	CountryID         kernel.EntityID   `json:"country_id"`
	Currency          kernel.ResourceID `json:"currency"`
	Principal         kernel.Amount     `json:"principal"`
	AnnualRate        float64           `json:"annual_rate"`
	TenorMonths       int               `json:"tenor_months"`
	IssuedTick        kernel.Tick       `json:"issued_tick,omitempty"`
	MaturityTick      kernel.Tick       `json:"maturity_tick"`
	AccruedInterest   kernel.Amount     `json:"accrued_interest,omitempty"`
	EarlyPenaltyBps   int64             `json:"early_penalty_bps,omitempty"`
	FrozenByCountryID kernel.EntityID   `json:"frozen_by_country_id,omitempty"`
}

// ActiveMacroShock stores an active global, regional, or sovereign macroeconomic shock regime (v0.16.0).
type ActiveMacroShock struct {
	ID                string            `json:"id"`
	Kind              string            `json:"kind"` // "energy_shock", "credit_crisis", "trade_war", "sovereign_haircut", "housing_boom", "housing_bust"
	Severity          float64           `json:"severity"`
	StartTick         kernel.Tick       `json:"start_tick"`
	EndTick           kernel.Tick       `json:"end_tick"`
	OriginCountryID   kernel.EntityID   `json:"origin_country_id,omitempty"`
	AffectedCountries []kernel.EntityID `json:"affected_countries,omitempty"` // empty = global
}

// MacroRegimeComponent persists global and per-country macro shock regimes on modern:pool:macro_regime (v0.16.0).
type MacroRegimeComponent struct {
	ActiveShocks     []ActiveMacroShock          `json:"active_shocks,omitempty"`
	LastGlobalTick   kernel.Tick                 `json:"last_global_tick,omitempty"`
	CreditSpreadAdd  float64                     `json:"credit_spread_add,omitempty"`
	HousingHeatByCty map[kernel.EntityID]float64 `json:"housing_heat_by_cty,omitempty"`
}

// ItemComponent tracks an instantiated owned durable item, credential, or recurring subscription (v2).
type ItemComponent struct {
	DefID                string            `json:"def_id"`
	Surface              string            `json:"surface,omitempty"`
	Slot                 string            `json:"slot,omitempty"`
	Currency             kernel.ResourceID `json:"currency"`
	PurchasePrice        kernel.Amount     `json:"purchase_price"`
	UpkeepMonthly        kernel.Amount     `json:"upkeep_monthly"`
	Liquidity            float64           `json:"liquidity"`
	DepreciationPerMonth float64           `json:"depreciation_per_month,omitempty"`
	AppreciationPerMonth float64           `json:"appreciation_per_month,omitempty"`
	AcquiredTick         kernel.Tick       `json:"acquired_tick,omitempty"`
	JurisdictionISO3     string            `json:"jurisdiction_iso3,omitempty"`
	SubscriptionActive   bool              `json:"subscription_active,omitempty"`
	SubscribedMonths     int               `json:"subscribed_months,omitempty"`
	MissedUpkeepMonths   int               `json:"missed_upkeep_months,omitempty"`
	UpkeepLapsed         bool              `json:"upkeep_lapsed,omitempty"`

	// v0.21.2 Dynasty Heirloom provenance (omitempty for snapshot compat).
	IsHeirloom           bool            `json:"is_heirloom,omitempty"`
	HeirloomOriginID     kernel.EntityID `json:"heirloom_origin_id,omitempty"`
	HeirloomOriginNameEN string          `json:"heirloom_origin_name_en,omitempty"`
	HeirloomOriginNameRU string          `json:"heirloom_origin_name_ru,omitempty"`
	HeirloomGenCount     int             `json:"heirloom_gen_count,omitempty"`
	HeirloomFoundedTick  kernel.Tick     `json:"heirloom_founded_tick,omitempty"`
}

// IsActivePaid reports whether the item or subscription is currently active and not suspended for unpaid upkeep.
func (ic ItemComponent) IsActivePaid() bool {
	if ic.UpkeepLapsed {
		return false
	}
	if ic.Surface == string(kernel.SurfaceSubscription) {
		return ic.SubscriptionActive
	}
	return true
}

func upcastItemV1ToV2(fromVersion int, raw json.RawMessage) (int, json.RawMessage, error) {
	if fromVersion < 2 {
		return 2, raw, nil
	}
	return fromVersion, raw, nil
}

// SimLODCountry stores lightweight statistical cohort state for one of 180+ global economies.
type SimLODCountry struct {
	ISO3                      string          `json:"iso3"`
	NameEN                    string          `json:"name_en"`
	NameRU                    string          `json:"name_ru"`
	Region                    string          `json:"region"`
	CurrencyCode              string          `json:"currency_code"`
	CurrencySymbol            string          `json:"currency_symbol"`
	BaseFX                    float64         `json:"base_fx"`
	FXRate                    float64         `json:"fx_rate"`
	Population                int64           `json:"population"`
	AnnualBirths              int64           `json:"annual_births"`
	GDPPerCapitaUSD           float64         `json:"gdp_per_capita_usd"`
	PotentialGDP              float64         `json:"potential_gdp"`
	TargetInflation           float64         `json:"target_inflation,omitempty"`
	NaturalUnemp              float64         `json:"natural_unemp,omitempty"`
	NeutralRate               float64         `json:"neutral_rate,omitempty"`
	GDPGrowth                 float64         `json:"gdp_growth"`
	Inflation                 float64         `json:"inflation"`
	PolicyRate                float64         `json:"policy_rate"`
	Unemployment              float64         `json:"unemployment"`
	Stability                 float64         `json:"stability"`
	CPIIndex                  float64         `json:"cpi_index"`
	LifeExpectancy            float64         `json:"life_expectancy"`
	IncomeGini                float64         `json:"income_gini"`
	WealthGini                float64         `json:"wealth_gini"`
	WealthParetoAlpha         float64         `json:"wealth_pareto_alpha,omitempty"`
	IncomeTaxRate             float64         `json:"income_tax_rate"`
	CapGainsTaxRate           float64         `json:"cap_gains_tax_rate"`
	InheritanceTaxRate        float64         `json:"inheritance_tax_rate"`
	ExitTaxThreshold          kernel.Amount   `json:"exit_tax_threshold,omitempty"`
	PropCGTExemptMonths       int             `json:"prop_cgt_exempt_months,omitempty"`
	EqCGTExemptMonths         int             `json:"eq_cgt_exempt_months,omitempty"`
	TZOffset                  int             `json:"tz_offset"`
	RegimeType                string          `json:"regime_type"`
	CivicTrack                string          `json:"civic_track,omitempty"`
	SemiConstMonarchy         bool            `json:"semi_const_monarchy,omitempty"`
	ElectionCycleTicks        kernel.Tick     `json:"election_cycle_ticks,omitempty"`
	ExecTermLimit             int             `json:"exec_term_limit,omitempty"`
	PrimaryEnrollRate         float64         `json:"primary_enroll_rate,omitempty"`
	SecondaryEnrollRate       float64         `json:"secondary_enroll_rate,omitempty"`
	TertiaryEnrollRate        float64         `json:"tertiary_enroll_rate,omitempty"`
	UpperSecCompletionRate    float64         `json:"upper_sec_completion_rate,omitempty"`
	ChildLabourRate           float64         `json:"child_labour_rate,omitempty"`
	InformalEmpRate           float64         `json:"informal_emp_rate,omitempty"`
	LayoffEPLMult             float64         `json:"layoff_epl_mult,omitempty"`
	AccountOwnershipRate      float64         `json:"account_ownership_rate,omitempty"`
	MobileMoneyRate           float64         `json:"mobile_money_rate,omitempty"`
	PaymentRailTag            string          `json:"payment_rail_tag,omitempty"`
	PovertyHeadcountRate      float64         `json:"poverty_headcount_rate,omitempty"`
	StrikeDaysPer1K           float64         `json:"strike_days_per_1k,omitempty"`
	HousingOverburdenRate     float64         `json:"housing_overburden_rate,omitempty"`
	InsurancePenetration      float64         `json:"insurance_penetration,omitempty"`
	CrudeMarriageRate         float64         `json:"crude_marriage_rate,omitempty"`
	CrudeDivorceRate          float64         `json:"crude_divorce_rate,omitempty"`
	HomicideRatePer100K       float64         `json:"homicide_rate_per_100k,omitempty"`
	ViolentVictimizationRate  float64         `json:"violent_victimization_rate,omitempty"`
	PropertyVictimizationRate float64         `json:"property_victimization_rate,omitempty"`
	IllnessRiskMult           float64         `json:"illness_risk_mult,omitempty"`
	CMNNHazardMult            float64         `json:"cmnn_hazard_mult,omitempty"`
	NCDHazardMult             float64         `json:"ncd_hazard_mult,omitempty"`
	TaxRegime                 string          `json:"tax_regime,omitempty"`
	MedianWageLocal           kernel.Amount   `json:"median_wage_local,omitempty"`
	HealthcareRegime          string          `json:"healthcare_regime,omitempty"`
	HealthcareOOPShare        float64         `json:"healthcare_oop_share,omitempty"`
	PaidSickTier              string          `json:"paid_sick_tier,omitempty"`
	TobaccoPrev               float64         `json:"tobacco_prev,omitempty"`
	AUDPrev                   float64         `json:"aud_prev,omitempty"`
	WelfareTier               string          `json:"welfare_tier,omitempty"`
	StatRetireAge             int             `json:"stat_retire_age,omitempty"`
	PensionEmpRate            float64         `json:"pension_emp_rate,omitempty"`
	PensionErRate             float64         `json:"pension_er_rate,omitempty"`
	PensionVestYears          int             `json:"pension_vest_years,omitempty"`
	PensionFullYears          int             `json:"pension_full_years,omitempty"`
	PensionNetReplRate        float64         `json:"pension_net_repl_rate,omitempty"`
	PensionSocialFloor        float64         `json:"pension_social_floor,omitempty"`
	WrapperArch               string          `json:"wrapper_arch,omitempty"`
	WrapperKey                string          `json:"wrapper_key,omitempty"`
	WrapperAnnualCapUSD       kernel.Amount   `json:"wrapper_annual_cap_usd,omitempty"`
	WrapperMatchRate          float64         `json:"wrapper_match_rate,omitempty"`
	CorruptionIndex           float64         `json:"corruption_index,omitempty"`
	RuleOfLaw                 float64         `json:"rule_of_law,omitempty"`
	EnforcementClearanceMult  float64         `json:"enforcement_clearance_mult,omitempty"`
	SentencingTier            string          `json:"sentencing_tier,omitempty"`
	Promoted                  bool            `json:"promoted,omitempty"`
	EntityID                  kernel.EntityID `json:"entity_id,omitempty"`
}

// SimLODCity stores lightweight statistical cohort state for one of 1,080+ global cities.
type SimLODCity struct {
	ID                     string             `json:"id"`
	CountryISO3            string             `json:"country_iso3"`
	NameEN                 string             `json:"name_en"`
	NameRU                 string             `json:"name_ru"`
	Population             int64              `json:"population"`
	Latitude               float64            `json:"latitude,omitempty"`
	Longitude              float64            `json:"longitude,omitempty"`
	TZOffset               int                `json:"tz_offset"`
	MedianFormalWage       kernel.Amount      `json:"median_formal_wage"`
	CostOfLivingMult       float64            `json:"cost_of_living_mult"`
	PropertyIndex          float64            `json:"property_index"`
	RentIndex              float64            `json:"rent_index"`
	MonthlyDepthUSD        kernel.Amount      `json:"monthly_depth_usd"`
	IsCapital              bool               `json:"is_capital,omitempty"`
	SeismicAnnualProb      float64            `json:"seismic_annual_prob,omitempty"`
	CycloneAnnualProb      float64            `json:"cyclone_annual_prob,omitempty"`
	FloodAnnualProb        float64            `json:"flood_annual_prob,omitempty"`
	DroughtHeatAnnualProb  float64            `json:"drought_heat_annual_prob,omitempty"`
	CoastalTsunamiRisk     bool               `json:"coastal_tsunami_risk,omitempty"`
	BuildingCodeResilience float64            `json:"building_code_resilience,omitempty"`
	SectorBonuses          map[string]float64 `json:"sector_bonuses,omitempty"`
	Promoted               bool               `json:"promoted,omitempty"`
	EntityID               kernel.EntityID    `json:"entity_id,omitempty"`
}

// SimLODComponent holds the full-Earth 2-tier statistical cohort catalog on the canonical SimLOD pool entity.
type SimLODComponent struct {
	Countries []SimLODCountry `json:"countries,omitempty"`
	Cities    []SimLODCity    `json:"cities,omitempty"`
}

// Tech wave lifecycle phases.
const (
	WavePhaseDormant  = "dormant"
	WavePhaseEmerging = "emerging"
	WavePhaseBoom     = "boom"
	WavePhaseMature   = "mature"
)

// TechWaveRecord tracks one multi-decade structural technological wave.
type TechWaveRecord struct {
	ID                 string      `json:"id"`
	Phase              string      `json:"phase"`
	ActivateTick       kernel.Tick `json:"activate_tick"`
	Maturity           float64     `json:"maturity"` // 0.0..1.0
	BoostSectorID      string      `json:"boost_sector_id"`
	DisruptSectorID    string      `json:"disrupt_sector_id"`
	AutomationPressure float64     `json:"automation_pressure"`
	LongevityUnlock    bool        `json:"longevity_unlock,omitempty"`
}

// TechWavesComponent stores global structural tech waves on the canonical techwaves pool entity.
type TechWavesComponent struct {
	Waves                []TechWaveRecord `json:"waves,omitempty"`
	GlobalLongevityYears float64          `json:"global_longevity_years,omitempty"`
}

// CrewMemberRecord stores an O(1) compact underworld crew subordinate inside SyndicateProfileComponent,
// linked to a real KindPerson graph entity via EntityID (v2.19.0 V2230 §2.9).
type CrewMemberRecord struct {
	ID           string          `json:"id"`
	EntityID     kernel.EntityID `json:"entity_id,omitempty"`
	NameEN       string          `json:"name_en"`
	NameRU       string          `json:"name_ru"`
	Role         string          `json:"role"`                    // enforcer, smuggler, hacker, accountant
	Loyalty      float64         `json:"loyalty"`                 // 0..100
	Competence   float64         `json:"competence"`              // 0.60..1.50
	HeatExposure float64         `json:"heat_exposure,omitempty"` // 0..100
	Arrested     bool            `json:"arrested,omitempty"`
	SuspectedRat bool            `json:"suspected_rat,omitempty"`
	IsInformant  bool            `json:"is_informant,omitempty"`
}

// ActiveRacket stores a recurring v0.17.1 racket strictly bound to an owned KindBusiness front.
type ActiveRacket struct {
	RacketID        string          `json:"racket_id"`
	FrontFirmID     kernel.EntityID `json:"front_firm_id"`
	StartedTick     kernel.Tick     `json:"started_tick"`
	PausedUntilTick kernel.Tick     `json:"paused_until_tick,omitempty"`
	TurfBonusMult   float64         `json:"turf_bonus_mult,omitempty"` // 0.85..1.20
	Active          bool            `json:"active"`
}

// BribeHook stores an active corrupt public-official protection retainer.
type BribeHook struct {
	Role            string            `json:"role"` // police_chief, prosecutor_judge, customs_port, civic_politician
	OfficialID      kernel.EntityID   `json:"official_id,omitempty"`
	CountryISO3     string            `json:"country_iso3"`
	Currency        kernel.ResourceID `json:"currency"`
	MonthlyRetainer kernel.Amount     `json:"monthly_retainer"`
	EstablishedTick kernel.Tick       `json:"established_tick"`
	ExposureRisk    float64           `json:"exposure_risk,omitempty"`
}

// InvestigationState tracks cumulative federal/national RICO wiretap & predicate escalation.
type InvestigationState struct {
	WiretapEvidence     float64     `json:"wiretap_evidence,omitempty"` // 0..100
	PredicateCount      int         `json:"predicate_count,omitempty"`
	CaseStage           string      `json:"case_stage,omitempty"` // none, preliminary, wiretap_warrant, grand_jury
	InformantTestifying bool        `json:"informant_testifying,omitempty"`
	LegacyTailUntilTick kernel.Tick `json:"legacy_tail_until_tick,omitempty"`
}

// SyndicateProfileComponent persists organized crime syndicate rank, crew, bound rackets, bribes & WITSEC state.
type SyndicateProfileComponent struct {
	Archetype            string             `json:"archetype,omitempty"`
	Rank                 int                `json:"rank,omitempty"` // 0..5
	IsIndependentCrew    bool               `json:"is_independent_crew,omitempty"`
	MonthsInRank         int                `json:"months_in_rank,omitempty"`
	BossTrust            float64            `json:"boss_trust,omitempty"`   // 0..100
	CrewLoyalty          float64            `json:"crew_loyalty,omitempty"` // 0..100
	HeatSuspicion        float64            `json:"heat_suspicion,omitempty"`
	MissedTributeStreak  int                `json:"missed_tribute_streak,omitempty"`
	LaunderEffBonus      float64            `json:"launder_eff_bonus,omitempty"` // +0.15 prison blueprint
	Rackets              []ActiveRacket     `json:"rackets,omitempty"`
	Crew                 []CrewMemberRecord `json:"crew,omitempty"`   // capped <= 12
	Bribes               []BribeHook        `json:"bribes,omitempty"` // capped <= 2
	Investigation        InvestigationState `json:"investigation,omitempty"`
	MarkedTraitor        bool               `json:"marked_traitor,omitempty"`
	InWitnessProtection  bool               `json:"in_witness_protection,omitempty"`
	ProtocolBroken       bool               `json:"protocol_broken,omitempty"`
	WitnessOriginCityID  kernel.EntityID    `json:"witness_origin_city_id,omitempty"`
	WitnessStipendUntil  kernel.Tick        `json:"witness_stipend_until,omitempty"`
	SyndicateSuccessorID kernel.EntityID    `json:"syndicate_successor_id,omitempty"`
}

// RegisterAll registers all typed modern-pack component codecs in reg.
func RegisterAll(reg *kernel.ComponentRegistry) error {
	registrations := []struct {
		id string
		fn func() error
	}{
		{CompCountry, func() error { return kernel.RegisterComponent[CountryComponent](reg, CompCountry, 1, nil) }},
		{CompCity, func() error { return kernel.RegisterComponent[CityComponent](reg, CompCity, 1, nil) }},
		{CompMarket, func() error { return kernel.RegisterComponent[MarketComponent](reg, CompMarket, 1, nil) }},
		{CompFirm, func() error { return kernel.RegisterComponent[FirmComponent](reg, CompFirm, 1, nil) }},
		{CompPerson, func() error { return kernel.RegisterComponent[PersonComponent](reg, CompPerson, 1, nil) }},
		{CompCareer, func() error { return kernel.RegisterComponent[CareerComponent](reg, CompCareer, 1, nil) }},
		{CompProperty, func() error { return kernel.RegisterComponent[PropertyComponent](reg, CompProperty, 1, nil) }},
		{CompLoan, func() error { return kernel.RegisterComponent[LoanComponent](reg, CompLoan, 1, nil) }},
		{CompBond, func() error { return kernel.RegisterComponent[BondHoldingComponent](reg, CompBond, 1, nil) }},
		{CompDeposit, func() error { return kernel.RegisterComponent[DepositComponent](reg, CompDeposit, 1, nil) }},
		{CompSavings, func() error { return kernel.RegisterComponent[SavingsAccountComponent](reg, CompSavings, 1, nil) }},
		{CompItem, func() error { return kernel.RegisterComponent[ItemComponent](reg, CompItem, 2, upcastItemV1ToV2) }},
		{CompSimLOD, func() error { return kernel.RegisterComponent[SimLODComponent](reg, CompSimLOD, 2, upcastSimLODV1ToV2) }},
		{CompTechWaves, func() error { return kernel.RegisterComponent[TechWavesComponent](reg, CompTechWaves, 1, nil) }},
		{CompHealth, func() error { return kernel.RegisterComponent[HealthComponent](reg, CompHealth, 1, nil) }},
		{CompHobbies, func() error { return kernel.RegisterComponent[HobbiesComponent](reg, CompHobbies, 1, nil) }},
		{CompSocial, func() error { return kernel.RegisterComponent[SocialProfileComponent](reg, CompSocial, 1, nil) }},
		{CompMacroRegime, func() error { return kernel.RegisterComponent[MacroRegimeComponent](reg, CompMacroRegime, 1, nil) }},
		{CompSyndicate, func() error { return kernel.RegisterComponent[SyndicateProfileComponent](reg, CompSyndicate, 1, nil) }},
		{CompFamilyOffice, func() error { return kernel.RegisterComponent[FamilyOfficeComponent](reg, CompFamilyOffice, 1, nil) }},
		{CompSecrets, func() error { return kernel.RegisterComponent[SecretsStoreComponent](reg, CompSecrets, 1, nil) }},
		{CompScenario, func() error { return kernel.RegisterComponent[ScenarioRuntimeComponent](reg, CompScenario, 1, nil) }},
		{CompCreative, func() error { return kernel.RegisterComponent[CreativeStudioComponent](reg, CompCreative, 1, nil) }},
		{CompGarage, func() error { return kernel.RegisterComponent[GarageComponent](reg, CompGarage, 1, nil) }},
	}
	for _, r := range registrations {
		if err := r.fn(); err != nil {
			return fmt.Errorf("register %s: %w", r.id, err)
		}
	}
	return nil
}
