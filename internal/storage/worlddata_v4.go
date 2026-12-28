package storage

import (
	"cmp"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// WorldDataSchemaVersionV4 is the additive 12-table Schema v4 worlddata.sqlite version (ADR-0009).
const WorldDataSchemaVersionV4 = 4

// CountryAgeSexPopulationRow stores Schema v4 Table #1 (country_age_sex_population).
type CountryAgeSexPopulationRow struct {
	CountryISO3         string  `json:"country_iso3" yaml:"country_iso3"`
	Sex                 string  `json:"sex" yaml:"sex"`
	AgeBin              int     `json:"age_bin" yaml:"age_bin"`
	PopCount            int64   `json:"pop_count,omitempty" yaml:"pop_count,omitempty"`
	CohortEduMean       float64 `json:"cohort_edu_mean,omitempty" yaml:"cohort_edu_mean,omitempty"`
	CohortLaborPartRate float64 `json:"cohort_labor_part_rate,omitempty" yaml:"cohort_labor_part_rate,omitempty"`
	UrbanShare          float64 `json:"urban_share,omitempty" yaml:"urban_share,omitempty"`
}

// CountrySexLifeTableRow stores Schema v4 Table #2 (country_sex_life_tables).
type CountrySexLifeTableRow struct {
	CountryISO3        string  `json:"country_iso3" yaml:"country_iso3"`
	Sex                string  `json:"sex" yaml:"sex"`
	LifeExpectancy     float64 `json:"life_expectancy,omitempty" yaml:"life_expectancy,omitempty"`
	BrassAlpha         float64 `json:"brass_alpha,omitempty" yaml:"brass_alpha,omitempty"`
	BrassBeta          float64 `json:"brass_beta,omitempty" yaml:"brass_beta,omitempty"`
	ResidualScalar     float64 `json:"residual_scalar,omitempty" yaml:"residual_scalar,omitempty"`
	QXJSON             string  `json:"qx_json,omitempty" yaml:"qx_json,omitempty"`
	InfantQ0           float64 `json:"infant_q0,omitempty" yaml:"infant_q0,omitempty"`
	Under5Q4           float64 `json:"under5_q4,omitempty" yaml:"under5_q4,omitempty"`
	MMRPer100K         float64 `json:"mmr_per_100k,omitempty" yaml:"mmr_per_100k,omitempty"`
	CMNNShare          float64 `json:"cmnn_share,omitempty" yaml:"cmnn_share,omitempty"`
	NCDShare           float64 `json:"ncd_share,omitempty" yaml:"ncd_share,omitempty"`
	InjuryShare        float64 `json:"injury_share,omitempty" yaml:"injury_share,omitempty"`
	SuicideRatePer100K float64 `json:"suicide_rate_per_100k,omitempty" yaml:"suicide_rate_per_100k,omitempty"`
}

// CountryFertilityUnionRow stores Schema v4 Table #3 (country_fertility_union_profiles).
type CountryFertilityUnionRow struct {
	CountryISO3          string  `json:"country_iso3" yaml:"country_iso3"`
	ASFR1549JSON         string  `json:"asfr_15_49_json,omitempty" yaml:"asfr_15_49_json,omitempty"`
	HadwigerA            float64 `json:"hadwiger_a,omitempty" yaml:"hadwiger_a,omitempty"`
	HadwigerB            float64 `json:"hadwiger_b,omitempty" yaml:"hadwiger_b,omitempty"`
	HadwigerC            float64 `json:"hadwiger_c,omitempty" yaml:"hadwiger_c,omitempty"`
	SMAMMale             float64 `json:"smam_male,omitempty" yaml:"smam_male,omitempty"`
	SMAMFemale           float64 `json:"smam_female,omitempty" yaml:"smam_female,omitempty"`
	ChildMarriageU18     float64 `json:"child_marriage_u18,omitempty" yaml:"child_marriage_u18,omitempty"`
	ConsensualUnionShare float64 `json:"consensual_union_share,omitempty" yaml:"consensual_union_share,omitempty"`
	AgeLeaveHomeMale     float64 `json:"age_leave_home_male,omitempty" yaml:"age_leave_home_male,omitempty"`
	AgeLeaveHomeFemale   float64 `json:"age_leave_home_female,omitempty" yaml:"age_leave_home_female,omitempty"`
	MultigenHHShare      float64 `json:"multigen_hh_share,omitempty" yaml:"multigen_hh_share,omitempty"`
	SingleHHShare        float64 `json:"single_hh_share,omitempty" yaml:"single_hh_share,omitempty"`
}

// CountryGenderLawNormRow stores Schema v4 Table #4 (country_gender_law_norms).
type CountryGenderLawNormRow struct {
	CountryISO3           string  `json:"country_iso3" yaml:"country_iso3"`
	Year                  int     `json:"year,omitempty" yaml:"year,omitempty"`
	WBLMobility           float64 `json:"wbl_mobility,omitempty" yaml:"wbl_mobility,omitempty"`
	WBLWorkplace          float64 `json:"wbl_workplace,omitempty" yaml:"wbl_workplace,omitempty"`
	WBLPay                float64 `json:"wbl_pay,omitempty" yaml:"wbl_pay,omitempty"`
	WBLMarriage           float64 `json:"wbl_marriage,omitempty" yaml:"wbl_marriage,omitempty"`
	WBLParenthood         float64 `json:"wbl_parenthood,omitempty" yaml:"wbl_parenthood,omitempty"`
	WBLAssets             float64 `json:"wbl_assets,omitempty" yaml:"wbl_assets,omitempty"`
	WBLPension            float64 `json:"wbl_pension,omitempty" yaml:"wbl_pension,omitempty"`
	SIGIFamilyCode        float64 `json:"sigi_family_code,omitempty" yaml:"sigi_family_code,omitempty"`
	SIGIPhysicalIntegrity float64 `json:"sigi_physical_integrity,omitempty" yaml:"sigi_physical_integrity,omitempty"`
	GenderWageGap         float64 `json:"gender_wage_gap,omitempty" yaml:"gender_wage_gap,omitempty"`
	PaidMaternityWks      float64 `json:"paid_maternity_wks,omitempty" yaml:"paid_maternity_wks,omitempty"`
	PaidPaternityWks      float64 `json:"paid_paternity_wks,omitempty" yaml:"paid_paternity_wks,omitempty"`
}

// CountrySectorStructureRow stores Schema v4 Table #5 (country_sector_structure).
type CountrySectorStructureRow struct {
	CountryISO3      string  `json:"country_iso3" yaml:"country_iso3"`
	SectorID         string  `json:"sector_id" yaml:"sector_id"`
	GDPShare         float64 `json:"gdp_share,omitempty" yaml:"gdp_share,omitempty"`
	EmpShare         float64 `json:"emp_share,omitempty" yaml:"emp_share,omitempty"`
	InformalShare    float64 `json:"informal_share,omitempty" yaml:"informal_share,omitempty"`
	LaborShareOfVA   float64 `json:"labor_share_of_va,omitempty" yaml:"labor_share_of_va,omitempty"`
	TFPLevel         float64 `json:"tfp_level,omitempty" yaml:"tfp_level,omitempty"`
	CapitalIntensity float64 `json:"capital_intensity,omitempty" yaml:"capital_intensity,omitempty"`
	ExportShare      float64 `json:"export_share,omitempty" yaml:"export_share,omitempty"`
	ImportEnergyDep  float64 `json:"import_energy_dep,omitempty" yaml:"import_energy_dep,omitempty"`
	IORowJSON        string  `json:"io_row_json,omitempty" yaml:"io_row_json,omitempty"`
}

// CountryOccupationWageRow stores Schema v4 Table #6 (country_occupation_wage_automation).
type CountryOccupationWageRow struct {
	CountryISO3            string  `json:"country_iso3" yaml:"country_iso3"`
	SectorID               string  `json:"sector_id" yaml:"sector_id"`
	SkillTier              string  `json:"skill_tier" yaml:"skill_tier"`
	P10WageMult            float64 `json:"p10_wage_mult,omitempty" yaml:"p10_wage_mult,omitempty"`
	P50WageMult            float64 `json:"p50_wage_mult,omitempty" yaml:"p50_wage_mult,omitempty"`
	P90WageMult            float64 `json:"p90_wage_mult,omitempty" yaml:"p90_wage_mult,omitempty"`
	WeeklyHoursMean        float64 `json:"weekly_hours_mean,omitempty" yaml:"weekly_hours_mean,omitempty"`
	AutomationTaskExposure float64 `json:"automation_task_exposure,omitempty" yaml:"automation_task_exposure,omitempty"`
	RemoteFeasibility      float64 `json:"remote_feasibility,omitempty" yaml:"remote_feasibility,omitempty"`
	UnionDensity           float64 `json:"union_density,omitempty" yaml:"union_density,omitempty"`
}

// CountryIncomeWealthDecileRow stores Schema v4 Table #7 (country_income_wealth_deciles).
type CountryIncomeWealthDecileRow struct {
	CountryISO3           string  `json:"country_iso3" yaml:"country_iso3"`
	IncomeSharesD1D10JSON string  `json:"income_shares_d1_d10_json,omitempty" yaml:"income_shares_d1_d10_json,omitempty"`
	Poverty215            float64 `json:"poverty_215,omitempty" yaml:"poverty_215,omitempty"`
	Poverty365            float64 `json:"poverty_365,omitempty" yaml:"poverty_365,omitempty"`
	Poverty685            float64 `json:"poverty_685,omitempty" yaml:"poverty_685,omitempty"`
	Bottom50WealthShare   float64 `json:"bottom50_wealth_share,omitempty" yaml:"bottom50_wealth_share,omitempty"`
	Top10WealthShare      float64 `json:"top10_wealth_share,omitempty" yaml:"top10_wealth_share,omitempty"`
	Top1WealthShare       float64 `json:"top1_wealth_share,omitempty" yaml:"top1_wealth_share,omitempty"`
	IntergenMobilityIGE   float64 `json:"intergen_mobility_ige,omitempty" yaml:"intergen_mobility_ige,omitempty"`
	HomeownershipRate     float64 `json:"homeownership_rate,omitempty" yaml:"homeownership_rate,omitempty"`
	HHDebtToGDP           float64 `json:"hh_debt_to_gdp,omitempty" yaml:"hh_debt_to_gdp,omitempty"`
}

// CountryHistoricalPanelRow stores Schema v4 Table #8 (country_historical_panel).
type CountryHistoricalPanelRow struct {
	CountryISO3      string  `json:"country_iso3" yaml:"country_iso3"`
	Year             int     `json:"year" yaml:"year"`
	RealGDPPC2011GK  float64 `json:"real_gdp_pc_2011gk,omitempty" yaml:"real_gdp_pc_2011gk,omitempty"`
	CPIAnnual        float64 `json:"cpi_annual,omitempty" yaml:"cpi_annual,omitempty"`
	LifeExpE0        float64 `json:"life_exp_e0,omitempty" yaml:"life_exp_e0,omitempty"`
	TFR              float64 `json:"tfr,omitempty" yaml:"tfr,omitempty"`
	PopTotal         int64   `json:"pop_total,omitempty" yaml:"pop_total,omitempty"`
	UrbanPct         float64 `json:"urban_pct,omitempty" yaml:"urban_pct,omitempty"`
	SchoolingYrs     float64 `json:"schooling_yrs,omitempty" yaml:"schooling_yrs,omitempty"`
	PolityWGIProxy   float64 `json:"polity_wgi_proxy,omitempty" yaml:"polity_wgi_proxy,omitempty"`
	EnergyCleanShare float64 `json:"energy_clean_share,omitempty" yaml:"energy_clean_share,omitempty"`
}

// CountryGovernanceConflictRow stores Schema v4 Table #9 (country_governance_conflict_panel).
type CountryGovernanceConflictRow struct {
	CountryISO3       string  `json:"country_iso3" yaml:"country_iso3"`
	Year              int     `json:"year,omitempty" yaml:"year,omitempty"`
	WGIVA             float64 `json:"wgi_va,omitempty" yaml:"wgi_va,omitempty"`
	WGIPV             float64 `json:"wgi_pv,omitempty" yaml:"wgi_pv,omitempty"`
	WGIGE             float64 `json:"wgi_ge,omitempty" yaml:"wgi_ge,omitempty"`
	WGIRQ             float64 `json:"wgi_rq,omitempty" yaml:"wgi_rq,omitempty"`
	WGIRL             float64 `json:"wgi_rl,omitempty" yaml:"wgi_rl,omitempty"`
	WGICC             float64 `json:"wgi_cc,omitempty" yaml:"wgi_cc,omitempty"`
	CPIScore          float64 `json:"cpi_score,omitempty" yaml:"cpi_score,omitempty"`
	UCDPBattleDeaths  int     `json:"ucdp_battle_deaths,omitempty" yaml:"ucdp_battle_deaths,omitempty"`
	ConflictState     int     `json:"conflict_state_0_2,omitempty" yaml:"conflict_state_0_2,omitempty"`
	CoupHazardPrior   float64 `json:"coup_hazard_prior,omitempty" yaml:"coup_hazard_prior,omitempty"`
	PrisonRate100K    float64 `json:"prison_rate_100k,omitempty" yaml:"prison_rate_100k,omitempty"`
	LPILogisticsScore float64 `json:"lpi_logistics_score,omitempty" yaml:"lpi_logistics_score,omitempty"`
}

// BilateralCorridorRow stores Schema v4 Table #10 (bilateral_corridors_matrix).
type BilateralCorridorRow struct {
	OriginISO3            string  `json:"origin_iso3" yaml:"origin_iso3"`
	DestISO3              string  `json:"dest_iso3" yaml:"dest_iso3"`
	MigrantStock          int64   `json:"migrant_stock,omitempty" yaml:"migrant_stock,omitempty"`
	RefugeeStock          int64   `json:"refugee_stock,omitempty" yaml:"refugee_stock,omitempty"`
	AsylumRecogRate       float64 `json:"asylum_recog_rate,omitempty" yaml:"asylum_recog_rate,omitempty"`
	RemittanceUSD         float64 `json:"remittance_usd,omitempty" yaml:"remittance_usd,omitempty"`
	RemitCostPct          float64 `json:"remit_cost_pct,omitempty" yaml:"remit_cost_pct,omitempty"`
	VisaTier              int     `json:"visa_tier,omitempty" yaml:"visa_tier,omitempty"`
	TradeIntensity        float64 `json:"trade_intensity,omitempty" yaml:"trade_intensity,omitempty"`
	BorderShared          bool    `json:"border_shared,omitempty" yaml:"border_shared,omitempty"`
	DistKm                float64 `json:"dist_km,omitempty" yaml:"dist_km,omitempty"`
	CorridorMortalityRate float64 `json:"corridor_mortality_rate,omitempty" yaml:"corridor_mortality_rate,omitempty"`
}

// CityClimateInfraRow stores Schema v4 Table #11 (city_climate_infra_trajectory).
type CityClimateInfraRow struct {
	CityID              string  `json:"city_id" yaml:"city_id"`
	HorizonYear         int     `json:"horizon_year" yaml:"horizon_year"`
	TempMeanC           float64 `json:"temp_mean_c,omitempty" yaml:"temp_mean_c,omitempty"`
	WetbulbDaysGT30     float64 `json:"wetbulb_days_gt30,omitempty" yaml:"wetbulb_days_gt30,omitempty"`
	PrecipAnom          float64 `json:"precip_anom,omitempty" yaml:"precip_anom,omitempty"`
	WaterStressIndex    float64 `json:"water_stress_index,omitempty" yaml:"water_stress_index,omitempty"`
	Flood100YrDepthM    float64 `json:"flood_100yr_depth_m,omitempty" yaml:"flood_100yr_depth_m,omitempty"`
	CoastalSLRRisk      float64 `json:"coastal_slr_risk,omitempty" yaml:"coastal_slr_risk,omitempty"`
	PopDensityKm2       float64 `json:"pop_density_km2,omitempty" yaml:"pop_density_km2,omitempty"`
	UrbanDegGHSL        int     `json:"urban_deg_ghsl,omitempty" yaml:"urban_deg_ghsl,omitempty"`
	AirportConnectivity float64 `json:"airport_connectivity,omitempty" yaml:"airport_connectivity,omitempty"`
	BroadbandMbps       float64 `json:"broadband_mbps,omitempty" yaml:"broadband_mbps,omitempty"`
	RTTMs               float64 `json:"rtt_ms,omitempty" yaml:"rtt_ms,omitempty"`
	InternetPenetration float64 `json:"internet_penetration,omitempty" yaml:"internet_penetration,omitempty"`
}

// CountryWellbeingTimeuseRow stores Schema v4 Table #12 (country_wellbeing_timeuse).
type CountryWellbeingTimeuseRow struct {
	CountryISO3      string  `json:"country_iso3" yaml:"country_iso3"`
	Sex              string  `json:"sex" yaml:"sex"`
	AgeBand          string  `json:"age_band" yaml:"age_band"`
	CantrilLadder    float64 `json:"cantril_ladder_0_10,omitempty" yaml:"cantril_ladder_0_10,omitempty"`
	SocialSupportIdx float64 `json:"social_support_idx,omitempty" yaml:"social_support_idx,omitempty"`
	LonelinessPrev   float64 `json:"loneliness_prev,omitempty" yaml:"loneliness_prev,omitempty"`
	DepressionPrev   float64 `json:"depression_prev,omitempty" yaml:"depression_prev,omitempty"`
	PaidWorkMinDay   float64 `json:"paid_work_min_day,omitempty" yaml:"paid_work_min_day,omitempty"`
	UnpaidCareMinDay float64 `json:"unpaid_care_min_day,omitempty" yaml:"unpaid_care_min_day,omitempty"`
	LeisureMinDay    float64 `json:"leisure_min_day,omitempty" yaml:"leisure_min_day,omitempty"`
	SleepMinDay      float64 `json:"sleep_min_day,omitempty" yaml:"sleep_min_day,omitempty"`
	CommuteMinDay    float64 `json:"commute_min_day,omitempty" yaml:"commute_min_day,omitempty"`
}

// WorldDataV4Tables bundles all 12 additive Schema v4 dynamic tables from ADR-0009.
type WorldDataV4Tables struct {
	AgeSexPopulation   []CountryAgeSexPopulationRow   `json:"country_age_sex_population,omitempty" yaml:"country_age_sex_population,omitempty"`
	SexLifeTables      []CountrySexLifeTableRow       `json:"country_sex_life_tables,omitempty" yaml:"country_sex_life_tables,omitempty"`
	FertilityUnion     []CountryFertilityUnionRow     `json:"country_fertility_union_profiles,omitempty" yaml:"country_fertility_union_profiles,omitempty"`
	GenderLawNorms     []CountryGenderLawNormRow      `json:"country_gender_law_norms,omitempty" yaml:"country_gender_law_norms,omitempty"`
	SectorStructure    []CountrySectorStructureRow    `json:"country_sector_structure,omitempty" yaml:"country_sector_structure,omitempty"`
	OccupationWages    []CountryOccupationWageRow     `json:"country_occupation_wage_automation,omitempty" yaml:"country_occupation_wage_automation,omitempty"`
	IncomeWealthDecile []CountryIncomeWealthDecileRow `json:"country_income_wealth_deciles,omitempty" yaml:"country_income_wealth_deciles,omitempty"`
	HistoricalPanel    []CountryHistoricalPanelRow    `json:"country_historical_panel,omitempty" yaml:"country_historical_panel,omitempty"`
	GovernanceConflict []CountryGovernanceConflictRow `json:"country_governance_conflict_panel,omitempty" yaml:"country_governance_conflict_panel,omitempty"`
	BilateralCorridors []BilateralCorridorRow         `json:"bilateral_corridors_matrix,omitempty" yaml:"bilateral_corridors_matrix,omitempty"`
	CityClimateInfra   []CityClimateInfraRow          `json:"city_climate_infra_trajectory,omitempty" yaml:"city_climate_infra_trajectory,omitempty"`
	WellbeingTimeuse   []CountryWellbeingTimeuseRow   `json:"country_wellbeing_timeuse,omitempty" yaml:"country_wellbeing_timeuse,omitempty"`
}

const worldDataV4TableCount = 12

const worldDataSchemaV4DDL = `
ALTER TABLE worlddata_meta ADD COLUMN v4_digest TEXT NOT NULL DEFAULT '';
CREATE TABLE country_age_sex_population (
	country_iso3 TEXT NOT NULL REFERENCES countries(iso3),
	sex TEXT NOT NULL CHECK (sex IN ('male', 'female')),
	age_bin INTEGER NOT NULL CHECK (age_bin >= 0 AND age_bin < 22),
	pop_count INTEGER NOT NULL DEFAULT 0,
	cohort_edu_mean REAL NOT NULL DEFAULT 0.0,
	cohort_labor_part_rate REAL NOT NULL DEFAULT 0.0,
	urban_share REAL NOT NULL DEFAULT 0.0,
	PRIMARY KEY (country_iso3, sex, age_bin)
);
CREATE TABLE country_sex_life_tables (
	country_iso3 TEXT NOT NULL REFERENCES countries(iso3),
	sex TEXT NOT NULL CHECK (sex IN ('male', 'female')),
	life_expectancy REAL NOT NULL DEFAULT 0.0,
	brass_alpha REAL NOT NULL DEFAULT 0.0,
	brass_beta REAL NOT NULL DEFAULT 1.0,
	residual_scalar REAL NOT NULL DEFAULT 1.0,
	qx_json TEXT NOT NULL DEFAULT '[]',
	infant_q0 REAL NOT NULL DEFAULT 0.0,
	under5_q4 REAL NOT NULL DEFAULT 0.0,
	mmr_per_100k REAL NOT NULL DEFAULT 0.0,
	cmnn_share REAL NOT NULL DEFAULT 0.0,
	ncd_share REAL NOT NULL DEFAULT 0.0,
	injury_share REAL NOT NULL DEFAULT 0.0,
	suicide_rate_per_100k REAL NOT NULL DEFAULT 0.0,
	PRIMARY KEY (country_iso3, sex)
);
CREATE TABLE country_fertility_union_profiles (
	country_iso3 TEXT PRIMARY KEY REFERENCES countries(iso3),
	asfr_15_49_json TEXT NOT NULL DEFAULT '[]',
	hadwiger_a REAL NOT NULL DEFAULT 0.0,
	hadwiger_b REAL NOT NULL DEFAULT 0.0,
	hadwiger_c REAL NOT NULL DEFAULT 0.0,
	smam_male REAL NOT NULL DEFAULT 0.0,
	smam_female REAL NOT NULL DEFAULT 0.0,
	child_marriage_u18 REAL NOT NULL DEFAULT 0.0,
	consensual_union_share REAL NOT NULL DEFAULT 0.0,
	age_leave_home_male REAL NOT NULL DEFAULT 0.0,
	age_leave_home_female REAL NOT NULL DEFAULT 0.0,
	multigen_hh_share REAL NOT NULL DEFAULT 0.0,
	single_hh_share REAL NOT NULL DEFAULT 0.0
);
CREATE TABLE country_gender_law_norms (
	country_iso3 TEXT PRIMARY KEY REFERENCES countries(iso3),
	year INTEGER NOT NULL DEFAULT 2026,
	wbl_mobility REAL NOT NULL DEFAULT 0.0,
	wbl_workplace REAL NOT NULL DEFAULT 0.0,
	wbl_pay REAL NOT NULL DEFAULT 0.0,
	wbl_marriage REAL NOT NULL DEFAULT 0.0,
	wbl_parenthood REAL NOT NULL DEFAULT 0.0,
	wbl_assets REAL NOT NULL DEFAULT 0.0,
	wbl_pension REAL NOT NULL DEFAULT 0.0,
	sigi_family_code REAL NOT NULL DEFAULT 0.0,
	sigi_physical_integrity REAL NOT NULL DEFAULT 0.0,
	gender_wage_gap REAL NOT NULL DEFAULT 0.0,
	paid_maternity_wks REAL NOT NULL DEFAULT 0.0,
	paid_paternity_wks REAL NOT NULL DEFAULT 0.0
);
CREATE TABLE country_sector_structure (
	country_iso3 TEXT NOT NULL REFERENCES countries(iso3),
	sector_id TEXT NOT NULL,
	gdp_share REAL NOT NULL DEFAULT 0.0,
	emp_share REAL NOT NULL DEFAULT 0.0,
	informal_share REAL NOT NULL DEFAULT 0.0,
	labor_share_of_va REAL NOT NULL DEFAULT 0.0,
	tfp_level REAL NOT NULL DEFAULT 0.0,
	capital_intensity REAL NOT NULL DEFAULT 0.0,
	export_share REAL NOT NULL DEFAULT 0.0,
	import_energy_dep REAL NOT NULL DEFAULT 0.0,
	io_row_json TEXT NOT NULL DEFAULT '[]',
	PRIMARY KEY (country_iso3, sector_id)
);
CREATE TABLE country_occupation_wage_automation (
	country_iso3 TEXT NOT NULL REFERENCES countries(iso3),
	sector_id TEXT NOT NULL,
	skill_tier TEXT NOT NULL,
	p10_wage_mult REAL NOT NULL DEFAULT 0.0,
	p50_wage_mult REAL NOT NULL DEFAULT 0.0,
	p90_wage_mult REAL NOT NULL DEFAULT 0.0,
	weekly_hours_mean REAL NOT NULL DEFAULT 0.0,
	automation_task_exposure REAL NOT NULL DEFAULT 0.0,
	remote_feasibility REAL NOT NULL DEFAULT 0.0,
	union_density REAL NOT NULL DEFAULT 0.0,
	PRIMARY KEY (country_iso3, sector_id, skill_tier)
);
CREATE TABLE country_income_wealth_deciles (
	country_iso3 TEXT PRIMARY KEY REFERENCES countries(iso3),
	income_shares_d1_d10_json TEXT NOT NULL DEFAULT '[]',
	poverty_215 REAL NOT NULL DEFAULT 0.0,
	poverty_365 REAL NOT NULL DEFAULT 0.0,
	poverty_685 REAL NOT NULL DEFAULT 0.0,
	bottom50_wealth_share REAL NOT NULL DEFAULT 0.0,
	top10_wealth_share REAL NOT NULL DEFAULT 0.0,
	top1_wealth_share REAL NOT NULL DEFAULT 0.0,
	intergen_mobility_ige REAL NOT NULL DEFAULT 0.0,
	homeownership_rate REAL NOT NULL DEFAULT 0.0,
	hh_debt_to_gdp REAL NOT NULL DEFAULT 0.0
);
CREATE TABLE country_historical_panel (
	country_iso3 TEXT NOT NULL REFERENCES countries(iso3),
	year INTEGER NOT NULL,
	real_gdp_pc_2011gk REAL NOT NULL DEFAULT 0.0,
	cpi_annual REAL NOT NULL DEFAULT 0.0,
	life_exp_e0 REAL NOT NULL DEFAULT 0.0,
	tfr REAL NOT NULL DEFAULT 0.0,
	pop_total INTEGER NOT NULL DEFAULT 0,
	urban_pct REAL NOT NULL DEFAULT 0.0,
	schooling_yrs REAL NOT NULL DEFAULT 0.0,
	polity_wgi_proxy REAL NOT NULL DEFAULT 0.0,
	energy_clean_share REAL NOT NULL DEFAULT 0.0,
	PRIMARY KEY (country_iso3, year)
);
CREATE TABLE country_governance_conflict_panel (
	country_iso3 TEXT PRIMARY KEY REFERENCES countries(iso3),
	year INTEGER NOT NULL DEFAULT 2026,
	wgi_va REAL NOT NULL DEFAULT 0.0,
	wgi_pv REAL NOT NULL DEFAULT 0.0,
	wgi_ge REAL NOT NULL DEFAULT 0.0,
	wgi_rq REAL NOT NULL DEFAULT 0.0,
	wgi_rl REAL NOT NULL DEFAULT 0.0,
	wgi_cc REAL NOT NULL DEFAULT 0.0,
	cpi_score REAL NOT NULL DEFAULT 0.0,
	ucdp_battle_deaths INTEGER NOT NULL DEFAULT 0,
	conflict_state_0_2 INTEGER NOT NULL DEFAULT 0 CHECK (conflict_state_0_2 BETWEEN 0 AND 2),
	coup_hazard_prior REAL NOT NULL DEFAULT 0.0,
	prison_rate_100k REAL NOT NULL DEFAULT 0.0,
	lpi_logistics_score REAL NOT NULL DEFAULT 0.0
);
CREATE TABLE bilateral_corridors_matrix (
	origin_iso3 TEXT NOT NULL REFERENCES countries(iso3),
	dest_iso3 TEXT NOT NULL REFERENCES countries(iso3),
	migrant_stock INTEGER NOT NULL DEFAULT 0,
	refugee_stock INTEGER NOT NULL DEFAULT 0,
	asylum_recog_rate REAL NOT NULL DEFAULT 0.0,
	remittance_usd REAL NOT NULL DEFAULT 0.0,
	remit_cost_pct REAL NOT NULL DEFAULT 0.0,
	visa_tier INTEGER NOT NULL DEFAULT 0,
	trade_intensity REAL NOT NULL DEFAULT 0.0,
	border_shared INTEGER NOT NULL DEFAULT 0,
	dist_km REAL NOT NULL DEFAULT 0.0,
	corridor_mortality_rate REAL NOT NULL DEFAULT 0.0,
	PRIMARY KEY (origin_iso3, dest_iso3)
);
CREATE TABLE city_climate_infra_trajectory (
	city_id TEXT NOT NULL REFERENCES cities(id),
	horizon_year INTEGER NOT NULL,
	temp_mean_c REAL NOT NULL DEFAULT 0.0,
	wetbulb_days_gt30 REAL NOT NULL DEFAULT 0.0,
	precip_anom REAL NOT NULL DEFAULT 0.0,
	water_stress_index REAL NOT NULL DEFAULT 0.0,
	flood_100yr_depth_m REAL NOT NULL DEFAULT 0.0,
	coastal_slr_risk REAL NOT NULL DEFAULT 0.0,
	pop_density_km2 REAL NOT NULL DEFAULT 0.0,
	urban_deg_ghsl INTEGER NOT NULL DEFAULT 0,
	airport_connectivity REAL NOT NULL DEFAULT 0.0,
	broadband_mbps REAL NOT NULL DEFAULT 0.0,
	rtt_ms REAL NOT NULL DEFAULT 0.0,
	internet_penetration REAL NOT NULL DEFAULT 0.0,
	PRIMARY KEY (city_id, horizon_year)
);
CREATE TABLE country_wellbeing_timeuse (
	country_iso3 TEXT NOT NULL REFERENCES countries(iso3),
	sex TEXT NOT NULL CHECK (sex IN ('male', 'female')),
	age_band TEXT NOT NULL,
	cantril_ladder_0_10 REAL NOT NULL DEFAULT 0.0,
	social_support_idx REAL NOT NULL DEFAULT 0.0,
	loneliness_prev REAL NOT NULL DEFAULT 0.0,
	depression_prev REAL NOT NULL DEFAULT 0.0,
	paid_work_min_day REAL NOT NULL DEFAULT 0.0,
	unpaid_care_min_day REAL NOT NULL DEFAULT 0.0,
	leisure_min_day REAL NOT NULL DEFAULT 0.0,
	sleep_min_day REAL NOT NULL DEFAULT 0.0,
	commute_min_day REAL NOT NULL DEFAULT 0.0,
	PRIMARY KEY (country_iso3, sex, age_band)
);
CREATE INDEX idx_v4_hist_panel_year ON country_historical_panel(year);
CREATE INDEX idx_v4_corridors_dest ON bilateral_corridors_matrix(dest_iso3);
CREATE INDEX idx_v4_climate_horizon ON city_climate_infra_trajectory(horizon_year);
`

func defaultJSONArray(s string) string {
	if strings.TrimSpace(s) == "" {
		return "[]"
	}
	return s
}

func cloneOrNilSorted[T any](in []T, cmpFn func(a, b T) int) []T {
	if len(in) == 0 {
		return nil
	}
	out := slices.Clone(in)
	slices.SortFunc(out, cmpFn)
	return out
}

func canonicalizeV4Tables(t WorldDataV4Tables) WorldDataV4Tables {
	ageSex := cloneOrNilSorted(t.AgeSexPopulation, func(x, y CountryAgeSexPopulationRow) int {
		if c := cmp.Compare(x.CountryISO3, y.CountryISO3); c != 0 {
			return c
		}
		if c := cmp.Compare(x.Sex, y.Sex); c != 0 {
			return c
		}
		return cmp.Compare(x.AgeBin, y.AgeBin)
	})
	sexLife := cloneOrNilSorted(t.SexLifeTables, func(x, y CountrySexLifeTableRow) int {
		if c := cmp.Compare(x.CountryISO3, y.CountryISO3); c != 0 {
			return c
		}
		return cmp.Compare(x.Sex, y.Sex)
	})
	for i := range sexLife {
		sexLife[i].QXJSON = defaultJSONArray(sexLife[i].QXJSON)
	}
	fertility := cloneOrNilSorted(t.FertilityUnion, func(x, y CountryFertilityUnionRow) int {
		return cmp.Compare(x.CountryISO3, y.CountryISO3)
	})
	for i := range fertility {
		fertility[i].ASFR1549JSON = defaultJSONArray(fertility[i].ASFR1549JSON)
	}
	genderLaw := cloneOrNilSorted(t.GenderLawNorms, func(x, y CountryGenderLawNormRow) int {
		return cmp.Compare(x.CountryISO3, y.CountryISO3)
	})
	sectors := cloneOrNilSorted(t.SectorStructure, func(x, y CountrySectorStructureRow) int {
		if c := cmp.Compare(x.CountryISO3, y.CountryISO3); c != 0 {
			return c
		}
		return cmp.Compare(x.SectorID, y.SectorID)
	})
	for i := range sectors {
		sectors[i].IORowJSON = defaultJSONArray(sectors[i].IORowJSON)
	}
	occWages := cloneOrNilSorted(t.OccupationWages, func(x, y CountryOccupationWageRow) int {
		if c := cmp.Compare(x.CountryISO3, y.CountryISO3); c != 0 {
			return c
		}
		if c := cmp.Compare(x.SectorID, y.SectorID); c != 0 {
			return c
		}
		return cmp.Compare(x.SkillTier, y.SkillTier)
	})
	deciles := cloneOrNilSorted(t.IncomeWealthDecile, func(x, y CountryIncomeWealthDecileRow) int {
		return cmp.Compare(x.CountryISO3, y.CountryISO3)
	})
	for i := range deciles {
		deciles[i].IncomeSharesD1D10JSON = defaultJSONArray(deciles[i].IncomeSharesD1D10JSON)
	}
	histPanel := cloneOrNilSorted(t.HistoricalPanel, func(x, y CountryHistoricalPanelRow) int {
		if c := cmp.Compare(x.CountryISO3, y.CountryISO3); c != 0 {
			return c
		}
		return cmp.Compare(x.Year, y.Year)
	})
	govConf := cloneOrNilSorted(t.GovernanceConflict, func(x, y CountryGovernanceConflictRow) int {
		return cmp.Compare(x.CountryISO3, y.CountryISO3)
	})
	corridors := cloneOrNilSorted(t.BilateralCorridors, func(x, y BilateralCorridorRow) int {
		if c := cmp.Compare(x.OriginISO3, y.OriginISO3); c != 0 {
			return c
		}
		return cmp.Compare(x.DestISO3, y.DestISO3)
	})
	climate := cloneOrNilSorted(t.CityClimateInfra, func(x, y CityClimateInfraRow) int {
		if c := cmp.Compare(x.CityID, y.CityID); c != 0 {
			return c
		}
		return cmp.Compare(x.HorizonYear, y.HorizonYear)
	})
	wellbeing := cloneOrNilSorted(t.WellbeingTimeuse, func(x, y CountryWellbeingTimeuseRow) int {
		if c := cmp.Compare(x.CountryISO3, y.CountryISO3); c != 0 {
			return c
		}
		if c := cmp.Compare(x.Sex, y.Sex); c != 0 {
			return c
		}
		return cmp.Compare(x.AgeBand, y.AgeBand)
	})
	return WorldDataV4Tables{
		AgeSexPopulation:   ageSex,
		SexLifeTables:      sexLife,
		FertilityUnion:     fertility,
		GenderLawNorms:     genderLaw,
		SectorStructure:    sectors,
		OccupationWages:    occWages,
		IncomeWealthDecile: deciles,
		HistoricalPanel:    histPanel,
		GovernanceConflict: govConf,
		BilateralCorridors: corridors,
		CityClimateInfra:   climate,
		WellbeingTimeuse:   wellbeing,
	}
}

// ComputeWorldDataV4Digest returns a deterministic SHA-256 hex digest over all 12 sorted Schema v4 tables.
func ComputeWorldDataV4Digest(v4Tables WorldDataV4Tables) string {
	canon := canonicalizeV4Tables(v4Tables)
	enc, _ := json.Marshal(canon)
	sum := sha256.Sum256(enc)
	return hex.EncodeToString(sum[:])
}

func execV4Insert[T any](ctx context.Context, tx *sql.Tx, table, insertSQL string, rows []T, argsFn func(T) []any) error {
	if len(rows) == 0 {
		return nil
	}
	stmt, err := tx.PrepareContext(ctx, insertSQL)
	if err != nil {
		return fmt.Errorf("prepare insert %s: %w", table, err)
	}
	defer func() { _ = stmt.Close() }()
	for i, r := range rows {
		if _, err := stmt.ExecContext(ctx, argsFn(r)...); err != nil {
			return fmt.Errorf("insert %s[%d]: %w", table, i, err)
		}
	}
	return nil
}

func insertV4Tables(ctx context.Context, tx *sql.Tx, t WorldDataV4Tables) error {
	if err := execV4Insert(ctx, tx, "country_age_sex_population",
		`INSERT INTO country_age_sex_population(country_iso3, sex, age_bin, pop_count, cohort_edu_mean, cohort_labor_part_rate, urban_share) VALUES (?,?,?,?,?,?,?);`,
		t.AgeSexPopulation, func(r CountryAgeSexPopulationRow) []any {
			return []any{r.CountryISO3, r.Sex, r.AgeBin, r.PopCount, r.CohortEduMean, r.CohortLaborPartRate, r.UrbanShare}
		}); err != nil {
		return err
	}
	if err := execV4Insert(ctx, tx, "country_sex_life_tables",
		`INSERT INTO country_sex_life_tables(country_iso3, sex, life_expectancy, brass_alpha, brass_beta, residual_scalar, qx_json, infant_q0, under5_q4, mmr_per_100k, cmnn_share, ncd_share, injury_share, suicide_rate_per_100k) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
		t.SexLifeTables, func(r CountrySexLifeTableRow) []any {
			return []any{r.CountryISO3, r.Sex, r.LifeExpectancy, r.BrassAlpha, r.BrassBeta, r.ResidualScalar, defaultJSONArray(r.QXJSON), r.InfantQ0, r.Under5Q4, r.MMRPer100K, r.CMNNShare, r.NCDShare, r.InjuryShare, r.SuicideRatePer100K}
		}); err != nil {
		return err
	}
	if err := execV4Insert(ctx, tx, "country_fertility_union_profiles",
		`INSERT INTO country_fertility_union_profiles(country_iso3, asfr_15_49_json, hadwiger_a, hadwiger_b, hadwiger_c, smam_male, smam_female, child_marriage_u18, consensual_union_share, age_leave_home_male, age_leave_home_female, multigen_hh_share, single_hh_share) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?);`,
		t.FertilityUnion, func(r CountryFertilityUnionRow) []any {
			return []any{r.CountryISO3, defaultJSONArray(r.ASFR1549JSON), r.HadwigerA, r.HadwigerB, r.HadwigerC, r.SMAMMale, r.SMAMFemale, r.ChildMarriageU18, r.ConsensualUnionShare, r.AgeLeaveHomeMale, r.AgeLeaveHomeFemale, r.MultigenHHShare, r.SingleHHShare}
		}); err != nil {
		return err
	}
	if err := execV4Insert(ctx, tx, "country_gender_law_norms",
		`INSERT INTO country_gender_law_norms(country_iso3, year, wbl_mobility, wbl_workplace, wbl_pay, wbl_marriage, wbl_parenthood, wbl_assets, wbl_pension, sigi_family_code, sigi_physical_integrity, gender_wage_gap, paid_maternity_wks, paid_paternity_wks) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
		t.GenderLawNorms, func(r CountryGenderLawNormRow) []any {
			return []any{r.CountryISO3, r.Year, r.WBLMobility, r.WBLWorkplace, r.WBLPay, r.WBLMarriage, r.WBLParenthood, r.WBLAssets, r.WBLPension, r.SIGIFamilyCode, r.SIGIPhysicalIntegrity, r.GenderWageGap, r.PaidMaternityWks, r.PaidPaternityWks}
		}); err != nil {
		return err
	}
	if err := execV4Insert(ctx, tx, "country_sector_structure",
		`INSERT INTO country_sector_structure(country_iso3, sector_id, gdp_share, emp_share, informal_share, labor_share_of_va, tfp_level, capital_intensity, export_share, import_energy_dep, io_row_json) VALUES (?,?,?,?,?,?,?,?,?,?,?);`,
		t.SectorStructure, func(r CountrySectorStructureRow) []any {
			return []any{r.CountryISO3, r.SectorID, r.GDPShare, r.EmpShare, r.InformalShare, r.LaborShareOfVA, r.TFPLevel, r.CapitalIntensity, r.ExportShare, r.ImportEnergyDep, defaultJSONArray(r.IORowJSON)}
		}); err != nil {
		return err
	}
	if err := execV4Insert(ctx, tx, "country_occupation_wage_automation",
		`INSERT INTO country_occupation_wage_automation(country_iso3, sector_id, skill_tier, p10_wage_mult, p50_wage_mult, p90_wage_mult, weekly_hours_mean, automation_task_exposure, remote_feasibility, union_density) VALUES (?,?,?,?,?,?,?,?,?,?);`,
		t.OccupationWages, func(r CountryOccupationWageRow) []any {
			return []any{r.CountryISO3, r.SectorID, r.SkillTier, r.P10WageMult, r.P50WageMult, r.P90WageMult, r.WeeklyHoursMean, r.AutomationTaskExposure, r.RemoteFeasibility, r.UnionDensity}
		}); err != nil {
		return err
	}
	if err := execV4Insert(ctx, tx, "country_income_wealth_deciles",
		`INSERT INTO country_income_wealth_deciles(country_iso3, income_shares_d1_d10_json, poverty_215, poverty_365, poverty_685, bottom50_wealth_share, top10_wealth_share, top1_wealth_share, intergen_mobility_ige, homeownership_rate, hh_debt_to_gdp) VALUES (?,?,?,?,?,?,?,?,?,?,?);`,
		t.IncomeWealthDecile, func(r CountryIncomeWealthDecileRow) []any {
			return []any{r.CountryISO3, defaultJSONArray(r.IncomeSharesD1D10JSON), r.Poverty215, r.Poverty365, r.Poverty685, r.Bottom50WealthShare, r.Top10WealthShare, r.Top1WealthShare, r.IntergenMobilityIGE, r.HomeownershipRate, r.HHDebtToGDP}
		}); err != nil {
		return err
	}
	if err := execV4Insert(ctx, tx, "country_historical_panel",
		`INSERT INTO country_historical_panel(country_iso3, year, real_gdp_pc_2011gk, cpi_annual, life_exp_e0, tfr, pop_total, urban_pct, schooling_yrs, polity_wgi_proxy, energy_clean_share) VALUES (?,?,?,?,?,?,?,?,?,?,?);`,
		t.HistoricalPanel, func(r CountryHistoricalPanelRow) []any {
			return []any{r.CountryISO3, r.Year, r.RealGDPPC2011GK, r.CPIAnnual, r.LifeExpE0, r.TFR, r.PopTotal, r.UrbanPct, r.SchoolingYrs, r.PolityWGIProxy, r.EnergyCleanShare}
		}); err != nil {
		return err
	}
	if err := execV4Insert(ctx, tx, "country_governance_conflict_panel",
		`INSERT INTO country_governance_conflict_panel(country_iso3, year, wgi_va, wgi_pv, wgi_ge, wgi_rq, wgi_rl, wgi_cc, cpi_score, ucdp_battle_deaths, conflict_state_0_2, coup_hazard_prior, prison_rate_100k, lpi_logistics_score) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
		t.GovernanceConflict, func(r CountryGovernanceConflictRow) []any {
			return []any{r.CountryISO3, r.Year, r.WGIVA, r.WGIPV, r.WGIGE, r.WGIRQ, r.WGIRL, r.WGICC, r.CPIScore, r.UCDPBattleDeaths, r.ConflictState, r.CoupHazardPrior, r.PrisonRate100K, r.LPILogisticsScore}
		}); err != nil {
		return err
	}
	if err := execV4Insert(ctx, tx, "bilateral_corridors_matrix",
		`INSERT INTO bilateral_corridors_matrix(origin_iso3, dest_iso3, migrant_stock, refugee_stock, asylum_recog_rate, remittance_usd, remit_cost_pct, visa_tier, trade_intensity, border_shared, dist_km, corridor_mortality_rate) VALUES (?,?,?,?,?,?,?,?,?,?,?,?);`,
		t.BilateralCorridors, func(r BilateralCorridorRow) []any {
			return []any{r.OriginISO3, r.DestISO3, r.MigrantStock, r.RefugeeStock, r.AsylumRecogRate, r.RemittanceUSD, r.RemitCostPct, r.VisaTier, r.TradeIntensity, boolToInt(r.BorderShared), r.DistKm, r.CorridorMortalityRate}
		}); err != nil {
		return err
	}
	if err := execV4Insert(ctx, tx, "city_climate_infra_trajectory",
		`INSERT INTO city_climate_infra_trajectory(city_id, horizon_year, temp_mean_c, wetbulb_days_gt30, precip_anom, water_stress_index, flood_100yr_depth_m, coastal_slr_risk, pop_density_km2, urban_deg_ghsl, airport_connectivity, broadband_mbps, rtt_ms, internet_penetration) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
		t.CityClimateInfra, func(r CityClimateInfraRow) []any {
			return []any{r.CityID, r.HorizonYear, r.TempMeanC, r.WetbulbDaysGT30, r.PrecipAnom, r.WaterStressIndex, r.Flood100YrDepthM, r.CoastalSLRRisk, r.PopDensityKm2, r.UrbanDegGHSL, r.AirportConnectivity, r.BroadbandMbps, r.RTTMs, r.InternetPenetration}
		}); err != nil {
		return err
	}
	return execV4Insert(ctx, tx, "country_wellbeing_timeuse",
		`INSERT INTO country_wellbeing_timeuse(country_iso3, sex, age_band, cantril_ladder_0_10, social_support_idx, loneliness_prev, depression_prev, paid_work_min_day, unpaid_care_min_day, leisure_min_day, sleep_min_day, commute_min_day) VALUES (?,?,?,?,?,?,?,?,?,?,?,?);`,
		t.WellbeingTimeuse, func(r CountryWellbeingTimeuseRow) []any {
			return []any{r.CountryISO3, r.Sex, r.AgeBand, r.CantrilLadder, r.SocialSupportIdx, r.LonelinessPrev, r.DepressionPrev, r.PaidWorkMinDay, r.UnpaidCareMinDay, r.LeisureMinDay, r.SleepMinDay, r.CommuteMinDay}
		})
}

// WriteWorldDataSQLiteV4 atomically writes a compacted Schema v4 worlddata.sqlite containing
// all Schema v3 tables plus all 12 empty-safe Schema v4 tables and deterministic digests.
func WriteWorldDataSQLiteV4(ctx context.Context, dbPath string, bundle WorldDataBundleV3, v4Tables WorldDataV4Tables) error {
	if dbPath == "" {
		return fmt.Errorf("worlddata path must not be empty")
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
		return fmt.Errorf("create worlddata dir: %w", err)
	}
	tmpPath := dbPath + ".tmp"
	_ = os.Remove(tmpPath)

	dsn := sqliteFileURI(tmpPath, "_pragma=journal_mode(DELETE)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)&_pragma=temp_store(MEMORY)")
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("open temp worlddata v4 sqlite: %w", err)
	}
	cleanup := func() {
		_ = db.Close()
		_ = os.Remove(tmpPath)
	}

	if _, err := db.ExecContext(ctx, worldDataSchemaV3DDL); err != nil {
		cleanup()
		return fmt.Errorf("create worlddata v3 base schema: %w", err)
	}
	if _, err := db.ExecContext(ctx, worldDataSchemaV4DDL); err != nil {
		cleanup()
		return fmt.Errorf("create worlddata v4 schema: %w", err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		cleanup()
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
			cleanup()
		}
	}()

	if err := insertWorldCountries(ctx, tx, bundle.Countries); err != nil {
		return err
	}
	if err := insertWorldCities(ctx, tx, bundle.Cities); err != nil {
		return err
	}
	if err := insertWorldHistorical(ctx, tx, bundle.Historical); err != nil {
		return err
	}
	if err := insertWorldAttributions(ctx, tx, bundle.Attributions); err != nil {
		return err
	}
	if err := insertV3RefTables(ctx, tx, bundle.Refs); err != nil {
		return err
	}
	if err := insertV4Tables(ctx, tx, v4Tables); err != nil {
		return err
	}

	v3Digest := bundle.SchemaDigest
	if v3Digest == "" {
		v3Digest = ComputeWorldDataDigest(bundle)
	}
	v4Digest := ComputeWorldDataV4Digest(v4Tables)
	if _, err := tx.ExecContext(ctx, `INSERT INTO worlddata_meta(version, country_count, city_count, schema_digest, v4_digest) VALUES (?,?,?,?,?);`,
		WorldDataSchemaVersionV4, len(bundle.Countries), len(bundle.Cities), v3Digest, v4Digest); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit worlddata v4 tx: %w", err)
	}
	committed = true
	if _, err := db.ExecContext(ctx, `VACUUM;`); err != nil {
		cleanup()
		return fmt.Errorf("vacuum worlddata v4: %w", err)
	}
	if err := db.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close temp worlddata v4: %w", err)
	}
	if err := os.Rename(tmpPath, dbPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("atomic rename worlddata v4: %w", err)
	}
	return nil
}

func (w *WorldDataStore) hasV4TablesChecked(ctx context.Context) (bool, error) {
	if w == nil || w.db == nil {
		return false, nil
	}
	var cnt int
	err := w.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name IN (
		'country_age_sex_population',
		'country_sex_life_tables',
		'country_fertility_union_profiles',
		'country_gender_law_norms',
		'country_sector_structure',
		'country_occupation_wage_automation',
		'country_income_wealth_deciles',
		'country_historical_panel',
		'country_governance_conflict_panel',
		'bilateral_corridors_matrix',
		'city_climate_infra_trajectory',
		'country_wellbeing_timeuse'
	);`).Scan(&cnt)
	if err != nil {
		return false, err
	}
	return cnt == worldDataV4TableCount, nil
}

// HasSchemaV4Tables reports whether the opened worlddata.sqlite contains all 12 Schema v4 tables.
func (w *WorldDataStore) HasSchemaV4Tables(ctx context.Context) bool {
	ok, err := w.hasV4TablesChecked(ctx)
	return err == nil && ok
}

// SchemaV4Digest returns the persisted SHA-256 digest of all 12 Schema v4 tables, or "" on Schema v3 databases.
func (w *WorldDataStore) SchemaV4Digest(ctx context.Context) (string, error) {
	ok, err := w.hasV4TablesChecked(ctx)
	if err != nil || !ok {
		return "", err
	}
	var digest string
	if err := w.db.QueryRowContext(ctx, `SELECT v4_digest FROM worlddata_meta LIMIT 1;`).Scan(&digest); err != nil {
		return "", err
	}
	return digest, nil
}

type v4TableQuery struct {
	table, cols, keyCol, orderAll, orderKey string
	upperKey                                bool
}

var (
	v4QAgeSexPopulation = v4TableQuery{
		table: "country_age_sex_population", cols: "country_iso3, sex, age_bin, pop_count, cohort_edu_mean, cohort_labor_part_rate, urban_share",
		keyCol: "country_iso3", orderAll: "country_iso3 ASC, sex ASC, age_bin ASC", orderKey: "sex ASC, age_bin ASC", upperKey: true,
	}
	v4QSexLifeTables = v4TableQuery{
		table: "country_sex_life_tables", cols: "country_iso3, sex, life_expectancy, brass_alpha, brass_beta, residual_scalar, qx_json, infant_q0, under5_q4, mmr_per_100k, cmnn_share, ncd_share, injury_share, suicide_rate_per_100k",
		keyCol: "country_iso3", orderAll: "country_iso3 ASC, sex ASC", orderKey: "sex ASC", upperKey: true,
	}
	v4QFertilityUnion = v4TableQuery{
		table: "country_fertility_union_profiles", cols: "country_iso3, asfr_15_49_json, hadwiger_a, hadwiger_b, hadwiger_c, smam_male, smam_female, child_marriage_u18, consensual_union_share, age_leave_home_male, age_leave_home_female, multigen_hh_share, single_hh_share",
		keyCol: "country_iso3", orderAll: "country_iso3 ASC", orderKey: "country_iso3 ASC", upperKey: true,
	}
	v4QGenderLawNorm = v4TableQuery{
		table: "country_gender_law_norms", cols: "country_iso3, year, wbl_mobility, wbl_workplace, wbl_pay, wbl_marriage, wbl_parenthood, wbl_assets, wbl_pension, sigi_family_code, sigi_physical_integrity, gender_wage_gap, paid_maternity_wks, paid_paternity_wks",
		keyCol: "country_iso3", orderAll: "country_iso3 ASC", orderKey: "country_iso3 ASC", upperKey: true,
	}
	v4QSectorStructure = v4TableQuery{
		table: "country_sector_structure", cols: "country_iso3, sector_id, gdp_share, emp_share, informal_share, labor_share_of_va, tfp_level, capital_intensity, export_share, import_energy_dep, io_row_json",
		keyCol: "country_iso3", orderAll: "country_iso3 ASC, sector_id ASC", orderKey: "sector_id ASC", upperKey: true,
	}
	v4QOccupationWages = v4TableQuery{
		table: "country_occupation_wage_automation", cols: "country_iso3, sector_id, skill_tier, p10_wage_mult, p50_wage_mult, p90_wage_mult, weekly_hours_mean, automation_task_exposure, remote_feasibility, union_density",
		keyCol: "country_iso3", orderAll: "country_iso3 ASC, sector_id ASC, skill_tier ASC", orderKey: "sector_id ASC, skill_tier ASC", upperKey: true,
	}
	v4QIncomeWealthDeciles = v4TableQuery{
		table: "country_income_wealth_deciles", cols: "country_iso3, income_shares_d1_d10_json, poverty_215, poverty_365, poverty_685, bottom50_wealth_share, top10_wealth_share, top1_wealth_share, intergen_mobility_ige, homeownership_rate, hh_debt_to_gdp",
		keyCol: "country_iso3", orderAll: "country_iso3 ASC", orderKey: "country_iso3 ASC", upperKey: true,
	}
	v4QHistoricalPanel = v4TableQuery{
		table: "country_historical_panel", cols: "country_iso3, year, real_gdp_pc_2011gk, cpi_annual, life_exp_e0, tfr, pop_total, urban_pct, schooling_yrs, polity_wgi_proxy, energy_clean_share",
		keyCol: "country_iso3", orderAll: "country_iso3 ASC, year ASC", orderKey: "year ASC", upperKey: true,
	}
	v4QGovernanceConflict = v4TableQuery{
		table: "country_governance_conflict_panel", cols: "country_iso3, year, wgi_va, wgi_pv, wgi_ge, wgi_rq, wgi_rl, wgi_cc, cpi_score, ucdp_battle_deaths, conflict_state_0_2, coup_hazard_prior, prison_rate_100k, lpi_logistics_score",
		keyCol: "country_iso3", orderAll: "country_iso3 ASC", orderKey: "country_iso3 ASC", upperKey: true,
	}
	v4QBilateralCorridors = v4TableQuery{
		table: "bilateral_corridors_matrix", cols: "origin_iso3, dest_iso3, migrant_stock, refugee_stock, asylum_recog_rate, remittance_usd, remit_cost_pct, visa_tier, trade_intensity, border_shared, dist_km, corridor_mortality_rate",
		keyCol: "origin_iso3", orderAll: "origin_iso3 ASC, dest_iso3 ASC", orderKey: "dest_iso3 ASC", upperKey: true,
	}
	v4QCityClimateInfra = v4TableQuery{
		table: "city_climate_infra_trajectory", cols: "city_id, horizon_year, temp_mean_c, wetbulb_days_gt30, precip_anom, water_stress_index, flood_100yr_depth_m, coastal_slr_risk, pop_density_km2, urban_deg_ghsl, airport_connectivity, broadband_mbps, rtt_ms, internet_penetration",
		keyCol: "city_id", orderAll: "city_id ASC, horizon_year ASC", orderKey: "horizon_year ASC", upperKey: false,
	}
	v4QWellbeingTimeuse = v4TableQuery{
		table: "country_wellbeing_timeuse", cols: "country_iso3, sex, age_band, cantril_ladder_0_10, social_support_idx, loneliness_prev, depression_prev, paid_work_min_day, unpaid_care_min_day, leisure_min_day, sleep_min_day, commute_min_day",
		keyCol: "country_iso3", orderAll: "country_iso3 ASC, sex ASC, age_band ASC", orderKey: "sex ASC, age_band ASC", upperKey: true,
	}
)

func queryV4Slice[T any](
	ctx context.Context,
	w *WorldDataStore,
	q v4TableQuery,
	filterVal string,
	scan func(*sql.Rows) (T, error),
) ([]T, error) {
	ok, err := w.hasV4TablesChecked(ctx)
	if err != nil || !ok {
		return nil, err
	}
	key := strings.TrimSpace(filterVal)
	if q.upperKey {
		key = strings.ToUpper(key)
	}
	var rows *sql.Rows
	if key == "" {
		// #nosec G202 -- q fields are strictly internal static table/column descriptors
		rows, err = w.db.QueryContext(ctx, `SELECT `+q.cols+` FROM `+q.table+` ORDER BY `+q.orderAll+`;`)
	} else {
		// #nosec G202 -- q fields are strictly internal static table/column descriptors
		rows, err = w.db.QueryContext(ctx, `SELECT `+q.cols+` FROM `+q.table+` WHERE `+q.keyCol+` = ? ORDER BY `+q.orderKey+`;`, key)
	}
	if err != nil {
		return nil, fmt.Errorf("query %s: %w", q.table, err)
	}
	defer func() { _ = rows.Close() }()
	var out []T
	for rows.Next() {
		item, sErr := scan(rows)
		if sErr != nil {
			return nil, fmt.Errorf("scan %s: %w", q.table, sErr)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// AgeSexPopulation returns Schema v4 Table #1 rows for iso3 (or all rows when iso3 == "").
func (w *WorldDataStore) AgeSexPopulation(ctx context.Context, iso3 string) ([]CountryAgeSexPopulationRow, error) {
	return queryV4Slice(ctx, w, v4QAgeSexPopulation, iso3, func(rows *sql.Rows) (CountryAgeSexPopulationRow, error) {
		var r CountryAgeSexPopulationRow
		err := rows.Scan(&r.CountryISO3, &r.Sex, &r.AgeBin, &r.PopCount, &r.CohortEduMean, &r.CohortLaborPartRate, &r.UrbanShare)
		return r, err
	})
}

// SexLifeTables returns Schema v4 Table #2 rows for iso3 (or all rows when iso3 == "").
func (w *WorldDataStore) SexLifeTables(ctx context.Context, iso3 string) ([]CountrySexLifeTableRow, error) {
	return queryV4Slice(ctx, w, v4QSexLifeTables, iso3, func(rows *sql.Rows) (CountrySexLifeTableRow, error) {
		var r CountrySexLifeTableRow
		err := rows.Scan(&r.CountryISO3, &r.Sex, &r.LifeExpectancy, &r.BrassAlpha, &r.BrassBeta, &r.ResidualScalar, &r.QXJSON, &r.InfantQ0, &r.Under5Q4, &r.MMRPer100K, &r.CMNNShare, &r.NCDShare, &r.InjuryShare, &r.SuicideRatePer100K)
		return r, err
	})
}

// FertilityUnion returns Schema v4 Table #3 rows for iso3 (or all rows when iso3 == "").
func (w *WorldDataStore) FertilityUnion(ctx context.Context, iso3 string) ([]CountryFertilityUnionRow, error) {
	return queryV4Slice(ctx, w, v4QFertilityUnion, iso3, func(rows *sql.Rows) (CountryFertilityUnionRow, error) {
		var r CountryFertilityUnionRow
		err := rows.Scan(&r.CountryISO3, &r.ASFR1549JSON, &r.HadwigerA, &r.HadwigerB, &r.HadwigerC, &r.SMAMMale, &r.SMAMFemale, &r.ChildMarriageU18, &r.ConsensualUnionShare, &r.AgeLeaveHomeMale, &r.AgeLeaveHomeFemale, &r.MultigenHHShare, &r.SingleHHShare)
		return r, err
	})
}

// GenderLawNorm returns Schema v4 Table #4 rows for iso3 (or all rows when iso3 == "").
func (w *WorldDataStore) GenderLawNorm(ctx context.Context, iso3 string) ([]CountryGenderLawNormRow, error) {
	return queryV4Slice(ctx, w, v4QGenderLawNorm, iso3, func(rows *sql.Rows) (CountryGenderLawNormRow, error) {
		var r CountryGenderLawNormRow
		err := rows.Scan(&r.CountryISO3, &r.Year, &r.WBLMobility, &r.WBLWorkplace, &r.WBLPay, &r.WBLMarriage, &r.WBLParenthood, &r.WBLAssets, &r.WBLPension, &r.SIGIFamilyCode, &r.SIGIPhysicalIntegrity, &r.GenderWageGap, &r.PaidMaternityWks, &r.PaidPaternityWks)
		return r, err
	})
}

// SectorStructure returns Schema v4 Table #5 rows for iso3 (or all rows when iso3 == "").
func (w *WorldDataStore) SectorStructure(ctx context.Context, iso3 string) ([]CountrySectorStructureRow, error) {
	return queryV4Slice(ctx, w, v4QSectorStructure, iso3, func(rows *sql.Rows) (CountrySectorStructureRow, error) {
		var r CountrySectorStructureRow
		err := rows.Scan(&r.CountryISO3, &r.SectorID, &r.GDPShare, &r.EmpShare, &r.InformalShare, &r.LaborShareOfVA, &r.TFPLevel, &r.CapitalIntensity, &r.ExportShare, &r.ImportEnergyDep, &r.IORowJSON)
		return r, err
	})
}

// OccupationWages returns Schema v4 Table #6 rows for iso3 (or all rows when iso3 == "").
func (w *WorldDataStore) OccupationWages(ctx context.Context, iso3 string) ([]CountryOccupationWageRow, error) {
	return queryV4Slice(ctx, w, v4QOccupationWages, iso3, func(rows *sql.Rows) (CountryOccupationWageRow, error) {
		var r CountryOccupationWageRow
		err := rows.Scan(&r.CountryISO3, &r.SectorID, &r.SkillTier, &r.P10WageMult, &r.P50WageMult, &r.P90WageMult, &r.WeeklyHoursMean, &r.AutomationTaskExposure, &r.RemoteFeasibility, &r.UnionDensity)
		return r, err
	})
}

// IncomeWealthDeciles returns Schema v4 Table #7 rows for iso3 (or all rows when iso3 == "").
func (w *WorldDataStore) IncomeWealthDeciles(ctx context.Context, iso3 string) ([]CountryIncomeWealthDecileRow, error) {
	return queryV4Slice(ctx, w, v4QIncomeWealthDeciles, iso3, func(rows *sql.Rows) (CountryIncomeWealthDecileRow, error) {
		var r CountryIncomeWealthDecileRow
		err := rows.Scan(&r.CountryISO3, &r.IncomeSharesD1D10JSON, &r.Poverty215, &r.Poverty365, &r.Poverty685, &r.Bottom50WealthShare, &r.Top10WealthShare, &r.Top1WealthShare, &r.IntergenMobilityIGE, &r.HomeownershipRate, &r.HHDebtToGDP)
		return r, err
	})
}

// HistoricalPanel returns Schema v4 Table #8 rows for iso3 (or all rows when iso3 == "").
func (w *WorldDataStore) HistoricalPanel(ctx context.Context, iso3 string) ([]CountryHistoricalPanelRow, error) {
	return queryV4Slice(ctx, w, v4QHistoricalPanel, iso3, func(rows *sql.Rows) (CountryHistoricalPanelRow, error) {
		var r CountryHistoricalPanelRow
		err := rows.Scan(&r.CountryISO3, &r.Year, &r.RealGDPPC2011GK, &r.CPIAnnual, &r.LifeExpE0, &r.TFR, &r.PopTotal, &r.UrbanPct, &r.SchoolingYrs, &r.PolityWGIProxy, &r.EnergyCleanShare)
		return r, err
	})
}

// GovernanceConflict returns Schema v4 Table #9 rows for iso3 (or all rows when iso3 == "").
func (w *WorldDataStore) GovernanceConflict(ctx context.Context, iso3 string) ([]CountryGovernanceConflictRow, error) {
	return queryV4Slice(ctx, w, v4QGovernanceConflict, iso3, func(rows *sql.Rows) (CountryGovernanceConflictRow, error) {
		var r CountryGovernanceConflictRow
		err := rows.Scan(&r.CountryISO3, &r.Year, &r.WGIVA, &r.WGIPV, &r.WGIGE, &r.WGIRQ, &r.WGIRL, &r.WGICC, &r.CPIScore, &r.UCDPBattleDeaths, &r.ConflictState, &r.CoupHazardPrior, &r.PrisonRate100K, &r.LPILogisticsScore)
		return r, err
	})
}

// BilateralCorridors returns Schema v4 Table #10 rows for originISO3 (or all rows when originISO3 == "").
func (w *WorldDataStore) BilateralCorridors(ctx context.Context, originISO3 string) ([]BilateralCorridorRow, error) {
	return queryV4Slice(ctx, w, v4QBilateralCorridors, originISO3, func(rows *sql.Rows) (BilateralCorridorRow, error) {
		var r BilateralCorridorRow
		var borderInt int
		err := rows.Scan(&r.OriginISO3, &r.DestISO3, &r.MigrantStock, &r.RefugeeStock, &r.AsylumRecogRate, &r.RemittanceUSD, &r.RemitCostPct, &r.VisaTier, &r.TradeIntensity, &borderInt, &r.DistKm, &r.CorridorMortalityRate)
		r.BorderShared = borderInt != 0
		return r, err
	})
}

// CityClimateInfra returns Schema v4 Table #11 rows for cityID (or all rows when cityID == "").
func (w *WorldDataStore) CityClimateInfra(ctx context.Context, cityID string) ([]CityClimateInfraRow, error) {
	return queryV4Slice(ctx, w, v4QCityClimateInfra, cityID, func(rows *sql.Rows) (CityClimateInfraRow, error) {
		var r CityClimateInfraRow
		err := rows.Scan(&r.CityID, &r.HorizonYear, &r.TempMeanC, &r.WetbulbDaysGT30, &r.PrecipAnom, &r.WaterStressIndex, &r.Flood100YrDepthM, &r.CoastalSLRRisk, &r.PopDensityKm2, &r.UrbanDegGHSL, &r.AirportConnectivity, &r.BroadbandMbps, &r.RTTMs, &r.InternetPenetration)
		return r, err
	})
}

// WellbeingTimeuse returns Schema v4 Table #12 rows for iso3 (or all rows when iso3 == "").
func (w *WorldDataStore) WellbeingTimeuse(ctx context.Context, iso3 string) ([]CountryWellbeingTimeuseRow, error) {
	return queryV4Slice(ctx, w, v4QWellbeingTimeuse, iso3, func(rows *sql.Rows) (CountryWellbeingTimeuseRow, error) {
		var r CountryWellbeingTimeuseRow
		err := rows.Scan(&r.CountryISO3, &r.Sex, &r.AgeBand, &r.CantrilLadder, &r.SocialSupportIdx, &r.LonelinessPrev, &r.DepressionPrev, &r.PaidWorkMinDay, &r.UnpaidCareMinDay, &r.LeisureMinDay, &r.SleepMinDay, &r.CommuteMinDay)
		return r, err
	})
}

// ReadV4Tables reads all 12 Schema v4 tables in canonical sorted order.
// On Schema v3 databases, it returns an empty WorldDataV4Tables struct and nil error.
func (w *WorldDataStore) ReadV4Tables(ctx context.Context) (WorldDataV4Tables, error) {
	var out WorldDataV4Tables
	var err error
	if out.AgeSexPopulation, err = w.AgeSexPopulation(ctx, ""); err != nil {
		return out, err
	}
	if out.SexLifeTables, err = w.SexLifeTables(ctx, ""); err != nil {
		return out, err
	}
	if out.FertilityUnion, err = w.FertilityUnion(ctx, ""); err != nil {
		return out, err
	}
	if out.GenderLawNorms, err = w.GenderLawNorm(ctx, ""); err != nil {
		return out, err
	}
	if out.SectorStructure, err = w.SectorStructure(ctx, ""); err != nil {
		return out, err
	}
	if out.OccupationWages, err = w.OccupationWages(ctx, ""); err != nil {
		return out, err
	}
	if out.IncomeWealthDecile, err = w.IncomeWealthDeciles(ctx, ""); err != nil {
		return out, err
	}
	if out.HistoricalPanel, err = w.HistoricalPanel(ctx, ""); err != nil {
		return out, err
	}
	if out.GovernanceConflict, err = w.GovernanceConflict(ctx, ""); err != nil {
		return out, err
	}
	if out.BilateralCorridors, err = w.BilateralCorridors(ctx, ""); err != nil {
		return out, err
	}
	if out.CityClimateInfra, err = w.CityClimateInfra(ctx, ""); err != nil {
		return out, err
	}
	out.WellbeingTimeuse, err = w.WellbeingTimeuse(ctx, "")
	return out, err
}
