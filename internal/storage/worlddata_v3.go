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
	"sync"
)

// CountryEthnicityRow stores one weighted sovereign ethnicity row for country_ethnicities.
type CountryEthnicityRow struct {
	CountryISO3     string `json:"country_iso3"`
	EthnicityID     string `json:"ethnicity_id"`
	WeightBPS       int    `json:"weight_bps"`
	NamingPoolID    string `json:"naming_pool_id"`
	HeritageLangID  string `json:"heritage_lang_id"`
	DeclensionClass string `json:"declension_class"`
}

// CityEthnicityRow stores one city sub-national ethnicity row for city_ethnicities.
type CityEthnicityRow struct {
	CityID      string `json:"city_id"`
	EthnicityID string `json:"ethnicity_id"`
	WeightBPS   int    `json:"weight_bps"`
}

// CountryReligionRow stores one macro religious affiliation weight row for country_religions.
type CountryReligionRow struct {
	CountryISO3 string `json:"country_iso3"`
	ReligionID  string `json:"religion_id"`
	WeightBPS   int    `json:"weight_bps"`
}

// CountryReligionProfileRow stores observance, interfaith, personal law & church tax settings for country_religion_profiles.
type CountryReligionProfileRow struct {
	CountryISO3            string `json:"country_iso3"`
	SecularBps             int    `json:"secular_bps"`
	CulturalBps            int    `json:"cultural_bps"`
	ObservantBps           int    `json:"observant_bps"`
	DevoutBps              int    `json:"devout_bps"`
	InterfaithRateBps      int    `json:"interfaith_rate_bps"`
	YouthSwitchBps         int    `json:"youth_switch_bps"`
	PluralPersonalLaw      bool   `json:"plural_personal_law"`
	CivilInterfaithBar     bool   `json:"civil_interfaith_bar"`
	ChurchTaxBase          int    `json:"church_tax_base"`
	ChurchTaxRateBps       int    `json:"church_tax_rate_bps"`
	ChurchTaxAltBps        int    `json:"church_tax_alt_bps"`
	ChurchTaxAltCitiesJSON string `json:"church_tax_alt_cities_json"`
	TaxedReligionsCSV      string `json:"taxed_religions_csv"`
	ChurchExitFeeUSD       int64  `json:"church_exit_fee_usd"`
	ChurchTaxLocaleKey     string `json:"church_tax_locale_key"`
}

// HeritageReligionConditionalRow stores conditioned religion weights given ethnicity in a sovereign.
type HeritageReligionConditionalRow struct {
	CountryISO3 string `json:"country_iso3"`
	EthnicityID string `json:"ethnicity_id"`
	ReligionID  string `json:"religion_id"`
	WeightBPS   int    `json:"weight_bps"`
}

// CountryLanguageRow stores sovereign macro-language speaker shares for country_languages.
type CountryLanguageRow struct {
	CountryISO3     string `json:"country_iso3"`
	LangID          string `json:"lang_id"`
	IsOfficial      bool   `json:"is_official"`
	SpeakerShareBPS int    `json:"speaker_share_bps"`
}

// CountryEducationTuitionRow stores calibrated higher-education and tuition rules for country_education_tuition.
type CountryEducationTuitionRow struct {
	CountryISO3              string  `json:"country_iso3"`
	EduFamily                string  `json:"edu_family"`
	LocaleProfileKey         string  `json:"locale_profile_key"`
	LoanRegime               string  `json:"loan_regime"`
	BlocsMask                int     `json:"blocs_mask"`
	TuitionRegime            string  `json:"tuition_regime"`
	MaxUniTier               string  `json:"max_uni_tier"`
	UniQualityCeiling        int     `json:"uni_quality_ceiling"`
	HasTier4Fallback         bool    `json:"has_tier4_fallback"`
	TopTierIsPublic          bool    `json:"top_tier_is_public"`
	FacultyDiffPublic        bool    `json:"faculty_diff_public"`
	VocationalMonths         int     `json:"vocational_months"`
	BachelorsMonths          int     `json:"bachelors_months"`
	MastersMonths            int     `json:"masters_months"`
	MedMonths                int     `json:"med_months"`
	LawMonths                int     `json:"law_months"`
	PhdMonths                int     `json:"phd_months"`
	MedRequiresBA            bool    `json:"med_requires_ba"`
	LawRequiresBA            bool    `json:"law_requires_ba"`
	DirectLLB                bool    `json:"direct_llb"`
	PhdAllowsDirectBA        bool    `json:"phd_allows_direct_ba"`
	EntranceSelectivity      float64 `json:"entrance_selectivity"`
	DomPublicAnnualUSD       float64 `json:"dom_public_annual_usd"`
	DomPublicWageFrac        float64 `json:"dom_public_wage_frac"`
	AdminFeeAnnualUSD        float64 `json:"admin_fee_annual_usd"`
	ContractAnnualUSD        float64 `json:"contract_annual_usd"`
	ElitePrivateAnnualUSD    float64 `json:"elite_private_annual_usd"`
	FreeWaiverMaxClass       string  `json:"free_waiver_max_class"`
	PartialWaiverClass       string  `json:"partial_waiver_class"`
	PartialWaiverPct         float64 `json:"partial_waiver_pct"`
	EliteNeedAidMaxDisc      float64 `json:"elite_need_aid_max_disc"`
	BudgetSelectivityDelta   float64 `json:"budget_selectivity_delta"`
	ContractSelectivityDelta float64 `json:"contract_selectivity_delta"`
	DomStipendWageFrac       float64 `json:"dom_stipend_wage_frac"`
	StipendLowIncomeOnly     bool    `json:"stipend_low_income_only"`
	NonBlocLocalUSD          float64 `json:"non_bloc_local_usd"`
	NonBlocEnglishUSD        float64 `json:"non_bloc_english_usd"`
	EnglishTrackSelectivity  float64 `json:"english_track_selectivity"`
	BlockedAccountMonths     int     `json:"blocked_account_months"`
	ServiceBondMonths        int     `json:"service_bond_months"`
	ServiceBondDiscountPct   float64 `json:"service_bond_discount_pct"`
	ICLThresholdWageFrac     float64 `json:"icl_threshold_wage_frac"`
	ICLRepaymentRate         float64 `json:"icl_repayment_rate"`
	ICLWriteOffMonths        int     `json:"icl_write_off_months"`
	ICLRealInterestRate      float64 `json:"icl_real_interest_rate"`
}

// CountryConscriptionRow stores statutory national service rules for country_conscription.
type CountryConscriptionRow struct {
	CountryISO3         string  `json:"country_iso3"`
	Tier                int     `json:"tier"`
	Gender              int     `json:"gender"`
	NoStandingArmy      bool    `json:"no_standing_army"`
	MinAge              int     `json:"min_age"`
	MaxAge              int     `json:"max_age"`
	MaxDeferAge         int     `json:"max_defer_age"`
	CallUpRate          float64 `json:"call_up_rate"`
	ServiceMonths       int     `json:"service_months"`
	FemaleServiceMonths int     `json:"female_service_months"`
	GradServiceMonths   int     `json:"grad_service_months"`
	CivilianAltMonths   int     `json:"civilian_alt_months"`
	AllowsUniDeferment  bool    `json:"allows_uni_deferment"`
	WeekendOnly         bool    `json:"weekend_only"`
	BuyoutUSD           int64   `json:"buyout_usd"`
	BuyoutShortMonths   int     `json:"buyout_short_months"`
	BuyoutIsDeferOnly   bool    `json:"buyout_is_defer_only"`
	ExemptionTaxRate    float64 `json:"exemption_tax_rate"`
	StipendWageFrac     float64 `json:"stipend_wage_frac"`
	HarshnessMult       float64 `json:"harshness_mult"`
}

// CountryMobilityRow stores passport tier, blocs, DNV, Golden Visa & naturalization parameters for country_mobility.
type CountryMobilityRow struct {
	CountryISO3               string  `json:"country_iso3"`
	PassportTier              int     `json:"passport_tier"`
	MobilityBlocsCSV          string  `json:"mobility_blocs_csv"`
	DNVEnabled                bool    `json:"dnv_enabled"`
	DNVIncomeMult             float64 `json:"dnv_income_mult"`
	DNVSavingsUSD             int64   `json:"dnv_savings_usd"`
	DNVDurationMonths         int     `json:"dnv_duration_months"`
	GoldenVisaMinUSD          int64   `json:"golden_visa_min_usd"`
	GoldenVisaAllowRealEstate bool    `json:"golden_visa_allow_real_estate"`
	NaturalizationYears       int     `json:"naturalization_years"`
	DualCitizenshipAllowed    bool    `json:"dual_citizenship_allowed"`
	PostStudyWorkMonths       int     `json:"post_study_work_months"`
	PostStudySTEMBonusMonths  int     `json:"post_study_stem_bonus_months"`
	WHVPartnerGroup           string  `json:"whv_partner_group"`
}

// WorldDataV3RefTables groups the 9 normalized FK reference tables introduced in Schema v3.
type WorldDataV3RefTables struct {
	CountryEthnicities           []CountryEthnicityRow            `json:"country_ethnicities,omitempty"`
	CityEthnicities              []CityEthnicityRow               `json:"city_ethnicities,omitempty"`
	CountryReligions             []CountryReligionRow             `json:"country_religions,omitempty"`
	CountryReligionProfiles      []CountryReligionProfileRow      `json:"country_religion_profiles,omitempty"`
	HeritageReligionConditionals []HeritageReligionConditionalRow `json:"heritage_religion_conditionals,omitempty"`
	CountryLanguages             []CountryLanguageRow             `json:"country_languages,omitempty"`
	CountryEducationTuition      []CountryEducationTuitionRow     `json:"country_education_tuition,omitempty"`
	CountryConscription          []CountryConscriptionRow         `json:"country_conscription,omitempty"`
	CountryMobility              []CountryMobilityRow             `json:"country_mobility,omitempty"`
}

// WorldDataBundleV3 is the complete payload stored in worlddata.sqlite Schema v3.
type WorldDataBundleV3 struct {
	Countries    []WorldCountryRecord    `json:"countries"`
	Cities       []WorldCityRecord       `json:"cities"`
	Historical   []HistoricalSeriesPoint `json:"historical"`
	Attributions []DataAttribution       `json:"attributions"`
	Refs         WorldDataV3RefTables    `json:"refs"`
	SchemaDigest string                  `json:"schema_digest"`
}

const worldDataSchemaV3DDL = `
CREATE TABLE worlddata_meta (
	version INTEGER NOT NULL,
	country_count INTEGER NOT NULL,
	city_count INTEGER NOT NULL,
	schema_digest TEXT NOT NULL DEFAULT ''
);
CREATE TABLE countries (
	iso3 TEXT PRIMARY KEY,
	name_en TEXT NOT NULL,
	name_ru TEXT NOT NULL,
	region TEXT NOT NULL,
	currency_code TEXT NOT NULL,
	currency_symbol TEXT NOT NULL,
	base_fx REAL NOT NULL,
	population INTEGER NOT NULL,
	annual_births INTEGER NOT NULL,
	gdp_per_capita_usd REAL NOT NULL,
	potential_gdp REAL NOT NULL,
	init_gdp_growth REAL NOT NULL,
	init_inflation REAL NOT NULL,
	init_policy_rate REAL NOT NULL,
	init_unemployment REAL NOT NULL,
	init_stability REAL NOT NULL,
	life_expectancy REAL NOT NULL,
	income_gini REAL NOT NULL,
	wealth_gini REAL NOT NULL,
	income_tax_rate REAL NOT NULL,
	cap_gains_tax_rate REAL NOT NULL,
	inheritance_tax_rate REAL NOT NULL,
	tz_offset INTEGER NOT NULL,
	regime_type TEXT NOT NULL,
	tier TEXT NOT NULL,
	primary_enroll_rate REAL NOT NULL,
	secondary_enroll_rate REAL NOT NULL,
	tertiary_enroll_rate REAL NOT NULL,
	child_labour_rate REAL NOT NULL,
	illness_risk_mult REAL NOT NULL,
	seismic_hazard REAL NOT NULL,
	crime_rate_per_100k REAL NOT NULL,
	target_inflation REAL NOT NULL DEFAULT 0.02,
	natural_unemp REAL NOT NULL DEFAULT 0.05,
	neutral_rate REAL NOT NULL DEFAULT 0.03,
	wealth_pareto_alpha REAL NOT NULL DEFAULT 1.50,
	informal_emp_rate REAL NOT NULL DEFAULT 0.0,
	layoff_epl_mult REAL NOT NULL DEFAULT 1.0,
	account_ownership_rate REAL NOT NULL DEFAULT 0.0,
	poverty_headcount_rate REAL NOT NULL DEFAULT 0.0,
	strike_days_per_1k REAL NOT NULL DEFAULT 0.0,
	housing_overburden_rate REAL NOT NULL DEFAULT 0.0,
	insurance_penetration REAL NOT NULL DEFAULT 0.0,
	homicide_rate_per_100k REAL NOT NULL DEFAULT 0.0,
	violent_victimization_rate REAL NOT NULL DEFAULT 0.0,
	property_victimization_rate REAL NOT NULL DEFAULT 0.0,
	enforcement_clearance_mult REAL NOT NULL DEFAULT 1.0,
	corruption_index REAL NOT NULL DEFAULT 50.0,
	rule_of_law REAL NOT NULL DEFAULT 50.0,
	upper_sec_completion_rate REAL NOT NULL DEFAULT 0.0,
	cmnn_hazard_mult REAL NOT NULL DEFAULT 1.0,
	ncd_hazard_mult REAL NOT NULL DEFAULT 1.0,
	tobacco_prev REAL NOT NULL DEFAULT 0.20,
	aud_prev REAL NOT NULL DEFAULT 0.05,
	tfr REAL NOT NULL DEFAULT 2.0,
	crude_marriage_rate REAL NOT NULL DEFAULT 5.0,
	crude_divorce_rate REAL NOT NULL DEFAULT 1.5,
	asfr_curve_json TEXT NOT NULL DEFAULT '[]',
	life_table_qx_json TEXT NOT NULL DEFAULT '[]',
	tax_regime TEXT NOT NULL DEFAULT 'worldwide_standard',
	expat_regime TEXT NOT NULL DEFAULT '',
	remittance_taxed INTEGER NOT NULL DEFAULT 0,
	feie_threshold_usd INTEGER NOT NULL DEFAULT 0,
	exit_tax_threshold_usd INTEGER NOT NULL DEFAULT 0,
	estate_exemption_usd INTEGER NOT NULL DEFAULT 0,
	prop_cgt_exempt_months INTEGER NOT NULL DEFAULT 0,
	eq_cgt_exempt_months INTEGER NOT NULL DEFAULT 0,
	forced_heirship TEXT NOT NULL DEFAULT '',
	civil_will_opt_out INTEGER NOT NULL DEFAULT 0,
	stat_retire_age INTEGER NOT NULL DEFAULT 65,
	pension_emp_rate REAL NOT NULL DEFAULT 0.0,
	pension_er_rate REAL NOT NULL DEFAULT 0.0,
	pension_vest_years INTEGER NOT NULL DEFAULT 0,
	pension_full_years INTEGER NOT NULL DEFAULT 0,
	pension_net_repl_rate REAL NOT NULL DEFAULT 0.0,
	pension_social_floor REAL NOT NULL DEFAULT 0.0,
	wrapper_arch TEXT NOT NULL DEFAULT '',
	wrapper_key TEXT NOT NULL DEFAULT '',
	wrapper_annual_cap_usd INTEGER NOT NULL DEFAULT 0,
	wrapper_match_rate REAL NOT NULL DEFAULT 0.0,
	welfare_tier TEXT NOT NULL DEFAULT '',
	health_regime TEXT NOT NULL DEFAULT '',
	health_oop REAL NOT NULL DEFAULT 0.0,
	paid_sick_tier TEXT NOT NULL DEFAULT '',
	education_funding_mult REAL NOT NULL DEFAULT 1.0,
	primary_langs_csv TEXT NOT NULL DEFAULT '',
	english_tier TEXT NOT NULL DEFAULT '',
	civic_track TEXT NOT NULL DEFAULT '',
	semi_const_monarchy INTEGER NOT NULL DEFAULT 0,
	election_cycle_mos INTEGER NOT NULL DEFAULT 48,
	exec_term_limit INTEGER NOT NULL DEFAULT 2,
	gender_lgr_tier TEXT NOT NULL DEFAULT '',
	gender_med_tier TEXT NOT NULL DEFAULT '',
	marital_prop TEXT NOT NULL DEFAULT '',
	divorce_access TEXT NOT NULL DEFAULT '',
	sentencing_tier TEXT NOT NULL DEFAULT '',
	visa_crim_strict TEXT NOT NULL DEFAULT '',
	same_sex_union_tier TEXT NOT NULL DEFAULT '',
	public_expression_restricted INTEGER NOT NULL DEFAULT 0,
	foreign_union_rec TEXT NOT NULL DEFAULT '',
	same_sex_parenting_tier TEXT NOT NULL DEFAULT '',
	surrogacy_regime TEXT NOT NULL DEFAULT '',
	extraterritorial_surr_ban INTEGER NOT NULL DEFAULT 0,
	social_acceptance_band INTEGER NOT NULL DEFAULT 3
);
CREATE TABLE cities (
	id TEXT PRIMARY KEY,
	country_iso3 TEXT NOT NULL REFERENCES countries(iso3),
	name_en TEXT NOT NULL,
	name_ru TEXT NOT NULL,
	population INTEGER NOT NULL,
	latitude REAL NOT NULL,
	longitude REAL NOT NULL,
	tz_offset INTEGER NOT NULL,
	median_formal_wage INTEGER NOT NULL,
	cost_of_living_mult REAL NOT NULL,
	property_index REAL NOT NULL,
	rent_index REAL NOT NULL,
	monthly_depth_usd INTEGER NOT NULL,
	is_capital INTEGER NOT NULL,
	seismic_annual_prob REAL NOT NULL DEFAULT 0.0,
	cyclone_annual_prob REAL NOT NULL DEFAULT 0.0,
	flood_annual_prob REAL NOT NULL DEFAULT 0.0,
	drought_heat_annual_prob REAL NOT NULL DEFAULT 0.0,
	coastal_tsunami_risk INTEGER NOT NULL DEFAULT 0,
	building_code_resilience REAL NOT NULL DEFAULT 0.50,
	tier TEXT NOT NULL DEFAULT 'cohort',
	sector_bonuses_json TEXT NOT NULL DEFAULT '{}',
	union_tier_override TEXT NOT NULL DEFAULT ''
);
CREATE TABLE historical_series (
	country_iso3 TEXT NOT NULL REFERENCES countries(iso3),
	year INTEGER NOT NULL,
	gdp_per_capita_usd REAL NOT NULL,
	life_expectancy REAL NOT NULL,
	energy_clean_share REAL NOT NULL,
	PRIMARY KEY (country_iso3, year)
);
CREATE TABLE data_attributions (
	source_id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	license TEXT NOT NULL,
	url TEXT NOT NULL,
	citation TEXT NOT NULL
);
CREATE TABLE country_ethnicities (
	country_iso3 TEXT NOT NULL REFERENCES countries(iso3),
	ethnicity_id TEXT NOT NULL,
	weight_bps INTEGER NOT NULL CHECK (weight_bps > 0 AND weight_bps <= 10000),
	naming_pool_id TEXT NOT NULL,
	heritage_lang_id TEXT NOT NULL,
	declension_class TEXT NOT NULL,
	PRIMARY KEY (country_iso3, ethnicity_id)
);
CREATE TABLE city_ethnicities (
	city_id TEXT NOT NULL REFERENCES cities(id),
	ethnicity_id TEXT NOT NULL,
	weight_bps INTEGER NOT NULL CHECK (weight_bps > 0 AND weight_bps <= 10000),
	PRIMARY KEY (city_id, ethnicity_id)
);
CREATE TABLE country_religions (
	country_iso3 TEXT NOT NULL REFERENCES countries(iso3),
	religion_id TEXT NOT NULL,
	weight_bps INTEGER NOT NULL CHECK (weight_bps >= 0 AND weight_bps <= 10000),
	PRIMARY KEY (country_iso3, religion_id)
);
CREATE TABLE country_religion_profiles (
	country_iso3 TEXT PRIMARY KEY REFERENCES countries(iso3),
	secular_bps INTEGER NOT NULL,
	cultural_bps INTEGER NOT NULL,
	observant_bps INTEGER NOT NULL,
	devout_bps INTEGER NOT NULL,
	interfaith_rate_bps INTEGER NOT NULL,
	youth_switch_bps INTEGER NOT NULL,
	plural_personal_law INTEGER NOT NULL,
	civil_interfaith_bar INTEGER NOT NULL,
	church_tax_base INTEGER NOT NULL DEFAULT 0,
	church_tax_rate_bps INTEGER NOT NULL DEFAULT 0,
	church_tax_alt_bps INTEGER NOT NULL DEFAULT 0,
	church_tax_alt_cities_json TEXT NOT NULL DEFAULT '[]',
	taxed_religions_csv TEXT NOT NULL DEFAULT '',
	church_exit_fee_usd INTEGER NOT NULL DEFAULT 0,
	church_tax_locale_key TEXT NOT NULL DEFAULT ''
);
CREATE TABLE heritage_religion_conditionals (
	country_iso3 TEXT NOT NULL REFERENCES countries(iso3),
	ethnicity_id TEXT NOT NULL,
	religion_id TEXT NOT NULL,
	weight_bps INTEGER NOT NULL CHECK (weight_bps > 0 AND weight_bps <= 10000),
	PRIMARY KEY (country_iso3, ethnicity_id, religion_id)
);
CREATE TABLE country_languages (
	country_iso3 TEXT NOT NULL REFERENCES countries(iso3),
	lang_id TEXT NOT NULL,
	is_official INTEGER NOT NULL,
	speaker_share_bps INTEGER NOT NULL,
	PRIMARY KEY (country_iso3, lang_id)
);
CREATE TABLE country_education_tuition (
	country_iso3 TEXT PRIMARY KEY REFERENCES countries(iso3),
	edu_family TEXT NOT NULL,
	locale_profile_key TEXT NOT NULL,
	loan_regime TEXT NOT NULL,
	blocs_mask INTEGER NOT NULL,
	tuition_regime TEXT NOT NULL,
	max_uni_tier TEXT NOT NULL,
	uni_quality_ceiling INTEGER NOT NULL,
	has_tier4_fallback INTEGER NOT NULL,
	top_tier_is_public INTEGER NOT NULL,
	faculty_diff_public INTEGER NOT NULL,
	vocational_months INTEGER NOT NULL,
	bachelors_months INTEGER NOT NULL,
	masters_months INTEGER NOT NULL,
	med_months INTEGER NOT NULL,
	law_months INTEGER NOT NULL,
	phd_months INTEGER NOT NULL,
	med_requires_ba INTEGER NOT NULL,
	law_requires_ba INTEGER NOT NULL,
	direct_llb INTEGER NOT NULL,
	phd_allows_direct_ba INTEGER NOT NULL,
	entrance_selectivity REAL NOT NULL,
	dom_public_annual_usd REAL NOT NULL,
	dom_public_wage_frac REAL NOT NULL,
	admin_fee_annual_usd REAL NOT NULL,
	contract_annual_usd REAL NOT NULL,
	elite_private_annual_usd REAL NOT NULL,
	free_waiver_max_class TEXT NOT NULL,
	partial_waiver_class TEXT NOT NULL,
	partial_waiver_pct REAL NOT NULL,
	elite_need_aid_max_disc REAL NOT NULL,
	budget_selectivity_delta REAL NOT NULL,
	contract_selectivity_delta REAL NOT NULL,
	dom_stipend_wage_frac REAL NOT NULL,
	stipend_low_income_only INTEGER NOT NULL,
	non_bloc_local_usd REAL NOT NULL,
	non_bloc_english_usd REAL NOT NULL,
	english_track_selectivity REAL NOT NULL,
	blocked_account_months INTEGER NOT NULL,
	service_bond_months INTEGER NOT NULL,
	service_bond_discount_pct REAL NOT NULL,
	icl_threshold_wage_frac REAL NOT NULL,
	icl_repayment_rate REAL NOT NULL,
	icl_write_off_months INTEGER NOT NULL,
	icl_real_interest_rate REAL NOT NULL
);
CREATE TABLE country_conscription (
	country_iso3 TEXT PRIMARY KEY REFERENCES countries(iso3),
	tier INTEGER NOT NULL CHECK (tier BETWEEN 0 AND 3),
	gender INTEGER NOT NULL CHECK (gender BETWEEN 0 AND 2),
	no_standing_army INTEGER NOT NULL,
	min_age INTEGER NOT NULL,
	max_age INTEGER NOT NULL,
	max_defer_age INTEGER NOT NULL,
	call_up_rate REAL NOT NULL,
	service_months INTEGER NOT NULL,
	female_service_months INTEGER NOT NULL,
	grad_service_months INTEGER NOT NULL,
	civilian_alt_months INTEGER NOT NULL,
	allows_uni_deferment INTEGER NOT NULL,
	weekend_only INTEGER NOT NULL,
	buyout_usd INTEGER NOT NULL,
	buyout_short_months INTEGER NOT NULL,
	buyout_is_defer_only INTEGER NOT NULL,
	exemption_tax_rate REAL NOT NULL,
	stipend_wage_frac REAL NOT NULL,
	harshness_mult REAL NOT NULL
);
CREATE TABLE country_mobility (
	country_iso3 TEXT PRIMARY KEY REFERENCES countries(iso3),
	passport_tier INTEGER NOT NULL CHECK (passport_tier BETWEEN 1 AND 4),
	mobility_blocs_csv TEXT NOT NULL DEFAULT '',
	dnv_enabled INTEGER NOT NULL,
	dnv_income_mult REAL NOT NULL,
	dnv_savings_usd INTEGER NOT NULL,
	dnv_duration_months INTEGER NOT NULL,
	golden_visa_min_usd INTEGER NOT NULL,
	golden_visa_allow_real_estate INTEGER NOT NULL,
	naturalization_years INTEGER NOT NULL,
	dual_citizenship_allowed INTEGER NOT NULL,
	post_study_work_months INTEGER NOT NULL,
	post_study_stem_bonus_months INTEGER NOT NULL,
	whv_partner_group TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_countries_region ON countries(region);
CREATE INDEX idx_cities_country ON cities(country_iso3, population DESC);
CREATE INDEX idx_cities_pop ON cities(population DESC, id ASC);
CREATE INDEX idx_cities_name_en ON cities(name_en);
CREATE INDEX idx_cities_name_ru ON cities(name_ru);
`

// ComputeWorldDataDigest returns a deterministic SHA-256 hex digest over canonical sorted Schema v3 tables.
func ComputeWorldDataDigest(b WorldDataBundleV3) string {
	canon := canonicalizeBundleForDigest(b)
	enc, _ := json.Marshal(canon)
	sum := sha256.Sum256(enc)
	return hex.EncodeToString(sum[:])
}

func canonicalizeBundleForDigest(b WorldDataBundleV3) WorldDataBundleV3 {
	countries := slices.Clone(b.Countries)
	for i := range countries {
		if countries[i].ASFRCurveJSON == "" {
			countries[i].ASFRCurveJSON = "[]"
		}
		if countries[i].LifeTableQXJSON == "" {
			countries[i].LifeTableQXJSON = "[]"
		}
	}
	slices.SortFunc(countries, func(x, y WorldCountryRecord) int {
		return cmp.Compare(x.ISO3, y.ISO3)
	})
	cities := slices.Clone(b.Cities)
	for i := range cities {
		if cities[i].Tier == "" {
			cities[i].Tier = "cohort"
		}
		if cities[i].SectorBonusesJSON == "" {
			cities[i].SectorBonusesJSON = "{}"
		}
	}
	slices.SortFunc(cities, func(x, y WorldCityRecord) int {
		if c := cmp.Compare(x.ID, y.ID); c != 0 {
			return c
		}
		return cmp.Compare(x.CountryISO3, y.CountryISO3)
	})
	hist := slices.Clone(b.Historical)
	slices.SortFunc(hist, func(x, y HistoricalSeriesPoint) int {
		if c := cmp.Compare(x.CountryISO3, y.CountryISO3); c != 0 {
			return c
		}
		return cmp.Compare(x.Year, y.Year)
	})
	attrs := slices.Clone(b.Attributions)
	slices.SortFunc(attrs, func(x, y DataAttribution) int {
		return cmp.Compare(x.SourceID, y.SourceID)
	})

	refs := WorldDataV3RefTables{
		CountryEthnicities:           slices.Clone(b.Refs.CountryEthnicities),
		CityEthnicities:              slices.Clone(b.Refs.CityEthnicities),
		CountryReligions:             slices.Clone(b.Refs.CountryReligions),
		CountryReligionProfiles:      slices.Clone(b.Refs.CountryReligionProfiles),
		HeritageReligionConditionals: slices.Clone(b.Refs.HeritageReligionConditionals),
		CountryLanguages:             slices.Clone(b.Refs.CountryLanguages),
		CountryEducationTuition:      slices.Clone(b.Refs.CountryEducationTuition),
		CountryConscription:          slices.Clone(b.Refs.CountryConscription),
		CountryMobility:              slices.Clone(b.Refs.CountryMobility),
	}
	for i := range refs.CountryReligionProfiles {
		if refs.CountryReligionProfiles[i].ChurchTaxAltCitiesJSON == "" {
			refs.CountryReligionProfiles[i].ChurchTaxAltCitiesJSON = "[]"
		}
	}
	slices.SortFunc(refs.CountryEthnicities, func(x, y CountryEthnicityRow) int {
		if c := cmp.Compare(x.CountryISO3, y.CountryISO3); c != 0 {
			return c
		}
		return cmp.Compare(x.EthnicityID, y.EthnicityID)
	})
	slices.SortFunc(refs.CityEthnicities, func(x, y CityEthnicityRow) int {
		if c := cmp.Compare(x.CityID, y.CityID); c != 0 {
			return c
		}
		return cmp.Compare(x.EthnicityID, y.EthnicityID)
	})
	slices.SortFunc(refs.CountryReligions, func(x, y CountryReligionRow) int {
		if c := cmp.Compare(x.CountryISO3, y.CountryISO3); c != 0 {
			return c
		}
		return cmp.Compare(x.ReligionID, y.ReligionID)
	})
	slices.SortFunc(refs.CountryReligionProfiles, func(x, y CountryReligionProfileRow) int {
		return cmp.Compare(x.CountryISO3, y.CountryISO3)
	})
	slices.SortFunc(refs.HeritageReligionConditionals, func(x, y HeritageReligionConditionalRow) int {
		if c := cmp.Compare(x.CountryISO3, y.CountryISO3); c != 0 {
			return c
		}
		if c := cmp.Compare(x.EthnicityID, y.EthnicityID); c != 0 {
			return c
		}
		return cmp.Compare(x.ReligionID, y.ReligionID)
	})
	slices.SortFunc(refs.CountryLanguages, func(x, y CountryLanguageRow) int {
		if c := cmp.Compare(x.CountryISO3, y.CountryISO3); c != 0 {
			return c
		}
		return cmp.Compare(x.LangID, y.LangID)
	})
	slices.SortFunc(refs.CountryEducationTuition, func(x, y CountryEducationTuitionRow) int {
		return cmp.Compare(x.CountryISO3, y.CountryISO3)
	})
	slices.SortFunc(refs.CountryConscription, func(x, y CountryConscriptionRow) int {
		return cmp.Compare(x.CountryISO3, y.CountryISO3)
	})
	slices.SortFunc(refs.CountryMobility, func(x, y CountryMobilityRow) int {
		return cmp.Compare(x.CountryISO3, y.CountryISO3)
	})

	return WorldDataBundleV3{
		Countries:    countries,
		Cities:       cities,
		Historical:   hist,
		Attributions: attrs,
		Refs:         refs,
	}
}

var (
	defaultDigestOnce sync.Once
	defaultDigestVal  string
)

// DefaultWorldDataDigest returns the deterministic Schema v3 SHA-256 digest of DefaultFullEarthDataset.
func DefaultWorldDataDigest() string {
	defaultDigestOnce.Do(func() {
		cs, cis, hist, attrs := DefaultFullEarthDataset()
		defaultDigestVal = ComputeWorldDataDigest(WorldDataBundleV3{
			Countries:    cs,
			Cities:       cis,
			Historical:   hist,
			Attributions: attrs,
		})
	})
	return defaultDigestVal
}

// WriteWorldDataSQLiteV3 writes a clean, compacted, read-only-ready Schema v3 worlddata.sqlite atomically.
func WriteWorldDataSQLiteV3(ctx context.Context, dbPath string, bundle WorldDataBundleV3) error {
	if dbPath == "" {
		return fmt.Errorf("worlddata path must not be empty")
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
		return fmt.Errorf("create worlddata dir: %w", err)
	}
	tmpPath := dbPath + ".tmp"
	_ = os.Remove(tmpPath)

	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(DELETE)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)&_pragma=temp_store(MEMORY)", tmpPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("open temp worlddata sqlite: %w", err)
	}
	cleanup := func() {
		_ = db.Close()
		_ = os.Remove(tmpPath)
	}

	if _, err := db.ExecContext(ctx, worldDataSchemaV3DDL); err != nil {
		cleanup()
		return fmt.Errorf("create worlddata v3 schema: %w", err)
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

	digest := bundle.SchemaDigest
	if digest == "" {
		digest = ComputeWorldDataDigest(bundle)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO worlddata_meta(version, country_count, city_count, schema_digest) VALUES (?,?,?,?);`,
		worldDataSchemaVersion, len(bundle.Countries), len(bundle.Cities), digest); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit worlddata v3 tx: %w", err)
	}
	committed = true
	if _, err := db.ExecContext(ctx, `VACUUM;`); err != nil {
		cleanup()
		return fmt.Errorf("vacuum worlddata v3: %w", err)
	}
	if err := db.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close temp worlddata v3: %w", err)
	}
	if err := os.Rename(tmpPath, dbPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("atomic rename worlddata v3: %w", err)
	}
	return nil
}

func insertV3RefTables(ctx context.Context, tx *sql.Tx, refs WorldDataV3RefTables) error {
	for _, r := range refs.CountryEthnicities {
		if _, err := tx.ExecContext(ctx, `INSERT INTO country_ethnicities(country_iso3, ethnicity_id, weight_bps, naming_pool_id, heritage_lang_id, declension_class) VALUES (?,?,?,?,?,?);`,
			r.CountryISO3, r.EthnicityID, r.WeightBPS, r.NamingPoolID, r.HeritageLangID, r.DeclensionClass,
		); err != nil {
			return fmt.Errorf("insert country_ethnicities %s/%s: %w", r.CountryISO3, r.EthnicityID, err)
		}
	}
	for _, r := range refs.CityEthnicities {
		if _, err := tx.ExecContext(ctx, `INSERT INTO city_ethnicities(city_id, ethnicity_id, weight_bps) VALUES (?,?,?);`,
			r.CityID, r.EthnicityID, r.WeightBPS,
		); err != nil {
			return fmt.Errorf("insert city_ethnicities %s/%s: %w", r.CityID, r.EthnicityID, err)
		}
	}
	for _, r := range refs.CountryReligions {
		if _, err := tx.ExecContext(ctx, `INSERT INTO country_religions(country_iso3, religion_id, weight_bps) VALUES (?,?,?);`,
			r.CountryISO3, r.ReligionID, r.WeightBPS,
		); err != nil {
			return fmt.Errorf("insert country_religions %s/%s: %w", r.CountryISO3, r.ReligionID, err)
		}
	}
	for _, r := range refs.CountryReligionProfiles {
		altCities := r.ChurchTaxAltCitiesJSON
		if altCities == "" {
			altCities = "[]"
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO country_religion_profiles(
			country_iso3, secular_bps, cultural_bps, observant_bps, devout_bps, interfaith_rate_bps,
			youth_switch_bps, plural_personal_law, civil_interfaith_bar, church_tax_base, church_tax_rate_bps,
			church_tax_alt_bps, church_tax_alt_cities_json, taxed_religions_csv, church_exit_fee_usd, church_tax_locale_key
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
			r.CountryISO3, r.SecularBps, r.CulturalBps, r.ObservantBps, r.DevoutBps, r.InterfaithRateBps,
			r.YouthSwitchBps, boolToInt(r.PluralPersonalLaw), boolToInt(r.CivilInterfaithBar), r.ChurchTaxBase, r.ChurchTaxRateBps,
			r.ChurchTaxAltBps, altCities, r.TaxedReligionsCSV, r.ChurchExitFeeUSD, r.ChurchTaxLocaleKey,
		); err != nil {
			return fmt.Errorf("insert country_religion_profiles %s: %w", r.CountryISO3, err)
		}
	}
	for _, r := range refs.HeritageReligionConditionals {
		if _, err := tx.ExecContext(ctx, `INSERT INTO heritage_religion_conditionals(country_iso3, ethnicity_id, religion_id, weight_bps) VALUES (?,?,?,?);`,
			r.CountryISO3, r.EthnicityID, r.ReligionID, r.WeightBPS,
		); err != nil {
			return fmt.Errorf("insert heritage_religion_conditionals %s/%s/%s: %w", r.CountryISO3, r.EthnicityID, r.ReligionID, err)
		}
	}
	for _, r := range refs.CountryLanguages {
		if _, err := tx.ExecContext(ctx, `INSERT INTO country_languages(country_iso3, lang_id, is_official, speaker_share_bps) VALUES (?,?,?,?);`,
			r.CountryISO3, r.LangID, boolToInt(r.IsOfficial), r.SpeakerShareBPS,
		); err != nil {
			return fmt.Errorf("insert country_languages %s/%s: %w", r.CountryISO3, r.LangID, err)
		}
	}
	for _, r := range refs.CountryEducationTuition {
		if _, err := tx.ExecContext(ctx, `INSERT INTO country_education_tuition(
			country_iso3, edu_family, locale_profile_key, loan_regime, blocs_mask, tuition_regime,
			max_uni_tier, uni_quality_ceiling, has_tier4_fallback, top_tier_is_public, faculty_diff_public,
			vocational_months, bachelors_months, masters_months, med_months, law_months, phd_months,
			med_requires_ba, law_requires_ba, direct_llb, phd_allows_direct_ba, entrance_selectivity,
			dom_public_annual_usd, dom_public_wage_frac, admin_fee_annual_usd, contract_annual_usd,
			elite_private_annual_usd, free_waiver_max_class, partial_waiver_class, partial_waiver_pct,
			elite_need_aid_max_disc, budget_selectivity_delta, contract_selectivity_delta, dom_stipend_wage_frac,
			stipend_low_income_only, non_bloc_local_usd, non_bloc_english_usd, english_track_selectivity,
			blocked_account_months, service_bond_months, service_bond_discount_pct,
			icl_threshold_wage_frac, icl_repayment_rate, icl_write_off_months, icl_real_interest_rate
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
			r.CountryISO3, r.EduFamily, r.LocaleProfileKey, r.LoanRegime, r.BlocsMask, r.TuitionRegime,
			r.MaxUniTier, r.UniQualityCeiling, boolToInt(r.HasTier4Fallback), boolToInt(r.TopTierIsPublic), boolToInt(r.FacultyDiffPublic),
			r.VocationalMonths, r.BachelorsMonths, r.MastersMonths, r.MedMonths, r.LawMonths, r.PhdMonths,
			boolToInt(r.MedRequiresBA), boolToInt(r.LawRequiresBA), boolToInt(r.DirectLLB), boolToInt(r.PhdAllowsDirectBA), r.EntranceSelectivity,
			r.DomPublicAnnualUSD, r.DomPublicWageFrac, r.AdminFeeAnnualUSD, r.ContractAnnualUSD,
			r.ElitePrivateAnnualUSD, r.FreeWaiverMaxClass, r.PartialWaiverClass, r.PartialWaiverPct,
			r.EliteNeedAidMaxDisc, r.BudgetSelectivityDelta, r.ContractSelectivityDelta, r.DomStipendWageFrac,
			boolToInt(r.StipendLowIncomeOnly), r.NonBlocLocalUSD, r.NonBlocEnglishUSD, r.EnglishTrackSelectivity,
			r.BlockedAccountMonths, r.ServiceBondMonths, r.ServiceBondDiscountPct,
			r.ICLThresholdWageFrac, r.ICLRepaymentRate, r.ICLWriteOffMonths, r.ICLRealInterestRate,
		); err != nil {
			return fmt.Errorf("insert country_education_tuition %s: %w", r.CountryISO3, err)
		}
	}
	for _, r := range refs.CountryConscription {
		if _, err := tx.ExecContext(ctx, `INSERT INTO country_conscription(
			country_iso3, tier, gender, no_standing_army, min_age, max_age, max_defer_age,
			call_up_rate, service_months, female_service_months, grad_service_months, civilian_alt_months,
			allows_uni_deferment, weekend_only, buyout_usd, buyout_short_months, buyout_is_defer_only,
			exemption_tax_rate, stipend_wage_frac, harshness_mult
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
			r.CountryISO3, r.Tier, r.Gender, boolToInt(r.NoStandingArmy), r.MinAge, r.MaxAge, r.MaxDeferAge,
			r.CallUpRate, r.ServiceMonths, r.FemaleServiceMonths, r.GradServiceMonths, r.CivilianAltMonths,
			boolToInt(r.AllowsUniDeferment), boolToInt(r.WeekendOnly), r.BuyoutUSD, r.BuyoutShortMonths, boolToInt(r.BuyoutIsDeferOnly),
			r.ExemptionTaxRate, r.StipendWageFrac, r.HarshnessMult,
		); err != nil {
			return fmt.Errorf("insert country_conscription %s: %w", r.CountryISO3, err)
		}
	}
	for _, r := range refs.CountryMobility {
		if _, err := tx.ExecContext(ctx, `INSERT INTO country_mobility(
			country_iso3, passport_tier, mobility_blocs_csv, dnv_enabled, dnv_income_mult,
			dnv_savings_usd, dnv_duration_months, golden_visa_min_usd, golden_visa_allow_real_estate,
			naturalization_years, dual_citizenship_allowed, post_study_work_months,
			post_study_stem_bonus_months, whv_partner_group
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
			r.CountryISO3, r.PassportTier, r.MobilityBlocsCSV, boolToInt(r.DNVEnabled), r.DNVIncomeMult,
			r.DNVSavingsUSD, r.DNVDurationMonths, r.GoldenVisaMinUSD, boolToInt(r.GoldenVisaAllowRealEstate),
			r.NaturalizationYears, boolToInt(r.DualCitizenshipAllowed), r.PostStudyWorkMonths,
			r.PostStudySTEMBonusMonths, r.WHVPartnerGroup,
		); err != nil {
			return fmt.Errorf("insert country_mobility %s: %w", r.CountryISO3, err)
		}
	}
	return nil
}

// SchemaDigest reads the persisted SHA-256 digest from worlddata_meta.
func (w *WorldDataStore) SchemaDigest(ctx context.Context) (string, error) {
	var digest string
	if err := w.db.QueryRowContext(ctx, `SELECT schema_digest FROM worlddata_meta LIMIT 1;`).Scan(&digest); err != nil {
		return "", err
	}
	return digest, nil
}

// ListAllHistorical returns all historical series rows ordered deterministically by ISO3, year.
func (w *WorldDataStore) ListAllHistorical(ctx context.Context) ([]HistoricalSeriesPoint, error) {
	rows, err := w.db.QueryContext(ctx, `SELECT country_iso3, year, gdp_per_capita_usd, life_expectancy, energy_clean_share
		FROM historical_series ORDER BY country_iso3 ASC, year ASC;`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []HistoricalSeriesPoint
	for rows.Next() {
		var pt HistoricalSeriesPoint
		if err := rows.Scan(&pt.CountryISO3, &pt.Year, &pt.GDPPerCapitaUSD, &pt.LifeExpectancy, &pt.EnergyCleanShare); err != nil {
			return nil, err
		}
		out = append(out, pt)
	}
	return out, rows.Err()
}

// ReadV3RefCounts returns row counts for all 9 Schema v3 reference tables.
func (w *WorldDataStore) ReadV3RefCounts(ctx context.Context) (map[string]int, error) {
	tables := []string{
		"country_ethnicities",
		"city_ethnicities",
		"country_religions",
		"country_religion_profiles",
		"heritage_religion_conditionals",
		"country_languages",
		"country_education_tuition",
		"country_conscription",
		"country_mobility",
	}
	out := make(map[string]int, len(tables))
	for _, tbl := range tables {
		var cnt int
		// #nosec G202 -- tbl is strictly from a fixed internal whitelist
		if err := w.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+tbl+`;`).Scan(&cnt); err != nil {
			return nil, fmt.Errorf("count %s: %w", tbl, err)
		}
		out[tbl] = cnt
	}
	return out, nil
}

// ReadV3RefTables reads all 9 normalized Schema v3 reference tables in deterministic sorted order.
func (w *WorldDataStore) ReadV3RefTables(ctx context.Context) (WorldDataV3RefTables, error) {
	var refs WorldDataV3RefTables
	var err error
	if refs.CountryEthnicities, err = queryCountryEthnicities(ctx, w.db); err != nil {
		return refs, err
	}
	if refs.CityEthnicities, err = queryCityEthnicities(ctx, w.db); err != nil {
		return refs, err
	}
	if refs.CountryReligions, err = queryCountryReligions(ctx, w.db); err != nil {
		return refs, err
	}
	if refs.CountryReligionProfiles, err = queryCountryReligionProfiles(ctx, w.db); err != nil {
		return refs, err
	}
	if refs.HeritageReligionConditionals, err = queryHeritageReligionConditionals(ctx, w.db); err != nil {
		return refs, err
	}
	if refs.CountryLanguages, err = queryCountryLanguages(ctx, w.db); err != nil {
		return refs, err
	}
	if refs.CountryEducationTuition, err = queryCountryEducationTuition(ctx, w.db); err != nil {
		return refs, err
	}
	if refs.CountryConscription, err = queryCountryConscription(ctx, w.db); err != nil {
		return refs, err
	}
	if refs.CountryMobility, err = queryCountryMobility(ctx, w.db); err != nil {
		return refs, err
	}
	return refs, nil
}

func queryCountryEthnicities(ctx context.Context, db *sql.DB) ([]CountryEthnicityRow, error) {
	rows, err := db.QueryContext(ctx, `SELECT country_iso3, ethnicity_id, weight_bps, naming_pool_id, heritage_lang_id, declension_class FROM country_ethnicities ORDER BY country_iso3 ASC, ethnicity_id ASC;`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CountryEthnicityRow
	for rows.Next() {
		var r CountryEthnicityRow
		if err := rows.Scan(&r.CountryISO3, &r.EthnicityID, &r.WeightBPS, &r.NamingPoolID, &r.HeritageLangID, &r.DeclensionClass); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func queryCityEthnicities(ctx context.Context, db *sql.DB) ([]CityEthnicityRow, error) {
	rows, err := db.QueryContext(ctx, `SELECT city_id, ethnicity_id, weight_bps FROM city_ethnicities ORDER BY city_id ASC, ethnicity_id ASC;`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CityEthnicityRow
	for rows.Next() {
		var r CityEthnicityRow
		if err := rows.Scan(&r.CityID, &r.EthnicityID, &r.WeightBPS); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func queryCountryReligions(ctx context.Context, db *sql.DB) ([]CountryReligionRow, error) {
	rows, err := db.QueryContext(ctx, `SELECT country_iso3, religion_id, weight_bps FROM country_religions ORDER BY country_iso3 ASC, religion_id ASC;`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CountryReligionRow
	for rows.Next() {
		var r CountryReligionRow
		if err := rows.Scan(&r.CountryISO3, &r.ReligionID, &r.WeightBPS); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func queryCountryReligionProfiles(ctx context.Context, db *sql.DB) ([]CountryReligionProfileRow, error) {
	rows, err := db.QueryContext(ctx, `SELECT country_iso3, secular_bps, cultural_bps, observant_bps, devout_bps,
		interfaith_rate_bps, youth_switch_bps, plural_personal_law, civil_interfaith_bar,
		church_tax_base, church_tax_rate_bps, church_tax_alt_bps, church_tax_alt_cities_json,
		taxed_religions_csv, church_exit_fee_usd, church_tax_locale_key
		FROM country_religion_profiles ORDER BY country_iso3 ASC;`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CountryReligionProfileRow
	for rows.Next() {
		var r CountryReligionProfileRow
		var pluralInt, barInt int
		if err := rows.Scan(&r.CountryISO3, &r.SecularBps, &r.CulturalBps, &r.ObservantBps, &r.DevoutBps,
			&r.InterfaithRateBps, &r.YouthSwitchBps, &pluralInt, &barInt,
			&r.ChurchTaxBase, &r.ChurchTaxRateBps, &r.ChurchTaxAltBps, &r.ChurchTaxAltCitiesJSON,
			&r.TaxedReligionsCSV, &r.ChurchExitFeeUSD, &r.ChurchTaxLocaleKey); err != nil {
			return nil, err
		}
		r.PluralPersonalLaw = pluralInt != 0
		r.CivilInterfaithBar = barInt != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

func queryHeritageReligionConditionals(ctx context.Context, db *sql.DB) ([]HeritageReligionConditionalRow, error) {
	rows, err := db.QueryContext(ctx, `SELECT country_iso3, ethnicity_id, religion_id, weight_bps
		FROM heritage_religion_conditionals ORDER BY country_iso3 ASC, ethnicity_id ASC, religion_id ASC;`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []HeritageReligionConditionalRow
	for rows.Next() {
		var r HeritageReligionConditionalRow
		if err := rows.Scan(&r.CountryISO3, &r.EthnicityID, &r.ReligionID, &r.WeightBPS); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func queryCountryLanguages(ctx context.Context, db *sql.DB) ([]CountryLanguageRow, error) {
	rows, err := db.QueryContext(ctx, `SELECT country_iso3, lang_id, is_official, speaker_share_bps
		FROM country_languages ORDER BY country_iso3 ASC, lang_id ASC;`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CountryLanguageRow
	for rows.Next() {
		var r CountryLanguageRow
		var offInt int
		if err := rows.Scan(&r.CountryISO3, &r.LangID, &offInt, &r.SpeakerShareBPS); err != nil {
			return nil, err
		}
		r.IsOfficial = offInt != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

func queryCountryEducationTuition(ctx context.Context, db *sql.DB) ([]CountryEducationTuitionRow, error) {
	rows, err := db.QueryContext(ctx, `SELECT country_iso3, edu_family, locale_profile_key, loan_regime, blocs_mask, tuition_regime,
		max_uni_tier, uni_quality_ceiling, has_tier4_fallback, top_tier_is_public, faculty_diff_public,
		vocational_months, bachelors_months, masters_months, med_months, law_months, phd_months,
		med_requires_ba, law_requires_ba, direct_llb, phd_allows_direct_ba, entrance_selectivity,
		dom_public_annual_usd, dom_public_wage_frac, admin_fee_annual_usd, contract_annual_usd,
		elite_private_annual_usd, free_waiver_max_class, partial_waiver_class, partial_waiver_pct,
		elite_need_aid_max_disc, budget_selectivity_delta, contract_selectivity_delta, dom_stipend_wage_frac,
		stipend_low_income_only, non_bloc_local_usd, non_bloc_english_usd, english_track_selectivity,
		blocked_account_months, service_bond_months, service_bond_discount_pct,
		icl_threshold_wage_frac, icl_repayment_rate, icl_write_off_months, icl_real_interest_rate
		FROM country_education_tuition ORDER BY country_iso3 ASC;`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CountryEducationTuitionRow
	for rows.Next() {
		var r CountryEducationTuitionRow
		var t4, topPub, facDiff, medBA, lawBA, dirLLB, phdBA, lowStip int
		if err := rows.Scan(
			&r.CountryISO3, &r.EduFamily, &r.LocaleProfileKey, &r.LoanRegime, &r.BlocsMask, &r.TuitionRegime,
			&r.MaxUniTier, &r.UniQualityCeiling, &t4, &topPub, &facDiff,
			&r.VocationalMonths, &r.BachelorsMonths, &r.MastersMonths, &r.MedMonths, &r.LawMonths, &r.PhdMonths,
			&medBA, &lawBA, &dirLLB, &phdBA, &r.EntranceSelectivity,
			&r.DomPublicAnnualUSD, &r.DomPublicWageFrac, &r.AdminFeeAnnualUSD, &r.ContractAnnualUSD,
			&r.ElitePrivateAnnualUSD, &r.FreeWaiverMaxClass, &r.PartialWaiverClass, &r.PartialWaiverPct,
			&r.EliteNeedAidMaxDisc, &r.BudgetSelectivityDelta, &r.ContractSelectivityDelta, &r.DomStipendWageFrac,
			&lowStip, &r.NonBlocLocalUSD, &r.NonBlocEnglishUSD, &r.EnglishTrackSelectivity,
			&r.BlockedAccountMonths, &r.ServiceBondMonths, &r.ServiceBondDiscountPct,
			&r.ICLThresholdWageFrac, &r.ICLRepaymentRate, &r.ICLWriteOffMonths, &r.ICLRealInterestRate,
		); err != nil {
			return nil, err
		}
		r.HasTier4Fallback = t4 != 0
		r.TopTierIsPublic = topPub != 0
		r.FacultyDiffPublic = facDiff != 0
		r.MedRequiresBA = medBA != 0
		r.LawRequiresBA = lawBA != 0
		r.DirectLLB = dirLLB != 0
		r.PhdAllowsDirectBA = phdBA != 0
		r.StipendLowIncomeOnly = lowStip != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

func queryCountryConscription(ctx context.Context, db *sql.DB) ([]CountryConscriptionRow, error) {
	rows, err := db.QueryContext(ctx, `SELECT country_iso3, tier, gender, no_standing_army, min_age, max_age, max_defer_age,
		call_up_rate, service_months, female_service_months, grad_service_months, civilian_alt_months,
		allows_uni_deferment, weekend_only, buyout_usd, buyout_short_months, buyout_is_defer_only,
		exemption_tax_rate, stipend_wage_frac, harshness_mult
		FROM country_conscription ORDER BY country_iso3 ASC;`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CountryConscriptionRow
	for rows.Next() {
		var r CountryConscriptionRow
		var noArmy, uniDef, wknd, buyDef int
		if err := rows.Scan(
			&r.CountryISO3, &r.Tier, &r.Gender, &noArmy, &r.MinAge, &r.MaxAge, &r.MaxDeferAge,
			&r.CallUpRate, &r.ServiceMonths, &r.FemaleServiceMonths, &r.GradServiceMonths, &r.CivilianAltMonths,
			&uniDef, &wknd, &r.BuyoutUSD, &r.BuyoutShortMonths, &buyDef,
			&r.ExemptionTaxRate, &r.StipendWageFrac, &r.HarshnessMult,
		); err != nil {
			return nil, err
		}
		r.NoStandingArmy = noArmy != 0
		r.AllowsUniDeferment = uniDef != 0
		r.WeekendOnly = wknd != 0
		r.BuyoutIsDeferOnly = buyDef != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

func queryCountryMobility(ctx context.Context, db *sql.DB) ([]CountryMobilityRow, error) {
	rows, err := db.QueryContext(ctx, `SELECT country_iso3, passport_tier, mobility_blocs_csv, dnv_enabled, dnv_income_mult,
		dnv_savings_usd, dnv_duration_months, golden_visa_min_usd, golden_visa_allow_real_estate,
		naturalization_years, dual_citizenship_allowed, post_study_work_months,
		post_study_stem_bonus_months, whv_partner_group
		FROM country_mobility ORDER BY country_iso3 ASC;`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CountryMobilityRow
	for rows.Next() {
		var r CountryMobilityRow
		var dnvInt, gvREInt, dualInt int
		if err := rows.Scan(
			&r.CountryISO3, &r.PassportTier, &r.MobilityBlocsCSV, &dnvInt, &r.DNVIncomeMult,
			&r.DNVSavingsUSD, &r.DNVDurationMonths, &r.GoldenVisaMinUSD, &gvREInt,
			&r.NaturalizationYears, &dualInt, &r.PostStudyWorkMonths,
			&r.PostStudySTEMBonusMonths, &r.WHVPartnerGroup,
		); err != nil {
			return nil, err
		}
		r.DNVEnabled = dnvInt != 0
		r.GoldenVisaAllowRealEstate = gvREInt != 0
		r.DualCitizenshipAllowed = dualInt != 0
		out = append(out, r)
	}
	return out, rows.Err()
}
