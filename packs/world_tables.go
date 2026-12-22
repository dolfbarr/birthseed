package packs

import (
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
)

// WorldCountryYAML mirrors storage.WorldCountryRecord in packs/modern-2026/world_earth.yaml.
type WorldCountryYAML struct {
	ISO3                       string  `yaml:"iso3" json:"iso3"`
	NameEN                     string  `yaml:"name_en" json:"name_en"`
	NameRU                     string  `yaml:"name_ru" json:"name_ru"`
	Region                     string  `yaml:"region" json:"region"`
	CurrencyCode               string  `yaml:"currency_code" json:"currency_code"`
	CurrencySymbol             string  `yaml:"currency_symbol" json:"currency_symbol"`
	BaseFX                     float64 `yaml:"base_fx" json:"base_fx"`
	Population                 int64   `yaml:"population" json:"population"`
	AnnualBirths               int64   `yaml:"annual_births" json:"annual_births"`
	GDPPerCapitaUSD            float64 `yaml:"gdp_per_capita_usd" json:"gdp_per_capita_usd"`
	PotentialGDP               float64 `yaml:"potential_gdp" json:"potential_gdp"`
	InitGDPGrowth              float64 `yaml:"init_gdp_growth" json:"init_gdp_growth"`
	InitInflation              float64 `yaml:"init_inflation" json:"init_inflation"`
	InitPolicyRate             float64 `yaml:"init_policy_rate" json:"init_policy_rate"`
	InitUnemployment           float64 `yaml:"init_unemployment" json:"init_unemployment"`
	InitStability              float64 `yaml:"init_stability" json:"init_stability"`
	LifeExpectancy             float64 `yaml:"life_expectancy" json:"life_expectancy"`
	IncomeGini                 float64 `yaml:"income_gini" json:"income_gini"`
	WealthGini                 float64 `yaml:"wealth_gini" json:"wealth_gini"`
	IncomeTaxRate              float64 `yaml:"income_tax_rate" json:"income_tax_rate"`
	CapGainsTaxRate            float64 `yaml:"cap_gains_tax_rate" json:"cap_gains_tax_rate"`
	InheritanceTaxRate         float64 `yaml:"inheritance_tax_rate" json:"inheritance_tax_rate"`
	TZOffset                   int     `yaml:"tz_offset" json:"tz_offset"`
	RegimeType                 string  `yaml:"regime_type" json:"regime_type"`
	Tier                       string  `yaml:"tier" json:"tier"`
	PrimaryEnrollRate          float64 `yaml:"primary_enroll_rate" json:"primary_enroll_rate"`
	SecondaryEnrollRate        float64 `yaml:"secondary_enroll_rate" json:"secondary_enroll_rate"`
	TertiaryEnrollRate         float64 `yaml:"tertiary_enroll_rate" json:"tertiary_enroll_rate"`
	ChildLabourRate            float64 `yaml:"child_labour_rate" json:"child_labour_rate"`
	IllnessRiskMult            float64 `yaml:"illness_risk_mult" json:"illness_risk_mult"`
	SeismicHazard              float64 `yaml:"seismic_hazard,omitempty" json:"seismic_hazard"`
	CrimeRatePer100K           float64 `yaml:"crime_rate_per_100k" json:"crime_rate_per_100k"`
	TargetInflation            float64 `yaml:"target_inflation" json:"target_inflation"`
	NaturalUnemp               float64 `yaml:"natural_unemp" json:"natural_unemp"`
	NeutralRate                float64 `yaml:"neutral_rate" json:"neutral_rate"`
	WealthParetoAlpha          float64 `yaml:"wealth_pareto_alpha" json:"wealth_pareto_alpha"`
	InformalEmpRate            float64 `yaml:"informal_emp_rate" json:"informal_emp_rate"`
	LayoffEPLMult              float64 `yaml:"layoff_epl_mult" json:"layoff_epl_mult"`
	AccountOwnershipRate       float64 `yaml:"account_ownership_rate" json:"account_ownership_rate"`
	PovertyHeadcountRate       float64 `yaml:"poverty_headcount_rate" json:"poverty_headcount_rate"`
	StrikeDaysPer1K            float64 `yaml:"strike_days_per_1k" json:"strike_days_per_1k"`
	HousingOverburdenRate      float64 `yaml:"housing_overburden_rate" json:"housing_overburden_rate"`
	InsurancePenetration       float64 `yaml:"insurance_penetration" json:"insurance_penetration"`
	HomicideRatePer100K        float64 `yaml:"homicide_rate_per_100k" json:"homicide_rate_per_100k"`
	ViolentVictimizationRate   float64 `yaml:"violent_victimization_rate" json:"violent_victimization_rate"`
	PropertyVictimizationRate  float64 `yaml:"property_victimization_rate" json:"property_victimization_rate"`
	EnforcementClearanceMult   float64 `yaml:"enforcement_clearance_mult" json:"enforcement_clearance_mult"`
	CorruptionIndex            float64 `yaml:"corruption_index" json:"corruption_index"`
	RuleOfLaw                  float64 `yaml:"rule_of_law" json:"rule_of_law"`
	UpperSecCompletionRate     float64 `yaml:"upper_sec_completion_rate" json:"upper_sec_completion_rate"`
	CMNNHazardMult             float64 `yaml:"cmnn_hazard_mult" json:"cmnn_hazard_mult"`
	NCDHazardMult              float64 `yaml:"ncd_hazard_mult" json:"ncd_hazard_mult"`
	TobaccoPrev                float64 `yaml:"tobacco_prev" json:"tobacco_prev"`
	AUDPrev                    float64 `yaml:"aud_prev" json:"aud_prev"`
	TFR                        float64 `yaml:"tfr" json:"tfr"`
	CrudeMarriageRate          float64 `yaml:"crude_marriage_rate" json:"crude_marriage_rate"`
	CrudeDivorceRate           float64 `yaml:"crude_divorce_rate" json:"crude_divorce_rate"`
	ASFRCurveJSON              string  `yaml:"asfr_curve_json,omitempty" json:"asfr_curve_json"`
	LifeTableQXJSON            string  `yaml:"life_table_qx_json,omitempty" json:"life_table_qx_json"`
	TaxRegime                  string  `yaml:"tax_regime,omitempty" json:"tax_regime"`
	ExpatRegime                string  `yaml:"expat_regime,omitempty" json:"expat_regime"`
	RemittanceTaxed            bool    `yaml:"remittance_taxed,omitempty" json:"remittance_taxed"`
	FEIEThresholdUSD           int64   `yaml:"feie_threshold_usd,omitempty" json:"feie_threshold_usd"`
	ExitTaxThresholdUSD        int64   `yaml:"exit_tax_threshold_usd,omitempty" json:"exit_tax_threshold_usd"`
	EstateExemptionUSD         int64   `yaml:"estate_exemption_usd,omitempty" json:"estate_exemption_usd"`
	PropCGTExemptMonths        int     `yaml:"prop_cgt_exempt_months,omitempty" json:"prop_cgt_exempt_months"`
	EqCGTExemptMonths          int     `yaml:"eq_cgt_exempt_months,omitempty" json:"eq_cgt_exempt_months"`
	ForcedHeirship             string  `yaml:"forced_heirship,omitempty" json:"forced_heirship"`
	CivilWillOptOut            bool    `yaml:"civil_will_opt_out,omitempty" json:"civil_will_opt_out"`
	StatRetireAge              int     `yaml:"stat_retire_age,omitempty" json:"stat_retire_age"`
	PensionEmpRate             float64 `yaml:"pension_emp_rate,omitempty" json:"pension_emp_rate"`
	PensionErRate              float64 `yaml:"pension_er_rate,omitempty" json:"pension_er_rate"`
	PensionVestYears           int     `yaml:"pension_vest_years,omitempty" json:"pension_vest_years"`
	PensionFullYears           int     `yaml:"pension_full_years,omitempty" json:"pension_full_years"`
	PensionNetReplRate         float64 `yaml:"pension_net_repl_rate,omitempty" json:"pension_net_repl_rate"`
	PensionSocialFloor         float64 `yaml:"pension_social_floor,omitempty" json:"pension_social_floor"`
	WrapperArch                string  `yaml:"wrapper_arch,omitempty" json:"wrapper_arch"`
	WrapperKey                 string  `yaml:"wrapper_key,omitempty" json:"wrapper_key"`
	WrapperAnnualCapUSD        int64   `yaml:"wrapper_annual_cap_usd,omitempty" json:"wrapper_annual_cap_usd"`
	WrapperMatchRate           float64 `yaml:"wrapper_match_rate,omitempty" json:"wrapper_match_rate"`
	WelfareTier                string  `yaml:"welfare_tier,omitempty" json:"welfare_tier"`
	HealthRegime               string  `yaml:"health_regime,omitempty" json:"health_regime"`
	HealthOOP                  float64 `yaml:"health_oop,omitempty" json:"health_oop"`
	PaidSickTier               string  `yaml:"paid_sick_tier,omitempty" json:"paid_sick_tier"`
	EducationFundingMult       float64 `yaml:"education_funding_mult,omitempty" json:"education_funding_mult"`
	PrimaryLangsCSV            string  `yaml:"primary_langs_csv,omitempty" json:"primary_langs_csv"`
	EnglishTier                string  `yaml:"english_tier,omitempty" json:"english_tier"`
	CivicTrack                 string  `yaml:"civic_track,omitempty" json:"civic_track"`
	SemiConstMonarchy          bool    `yaml:"semi_const_monarchy,omitempty" json:"semi_const_monarchy"`
	ElectionCycleMos           int     `yaml:"election_cycle_mos,omitempty" json:"election_cycle_mos"`
	ExecTermLimit              int     `yaml:"exec_term_limit,omitempty" json:"exec_term_limit"`
	GenderLGRTier              string  `yaml:"gender_lgr_tier,omitempty" json:"gender_lgr_tier"`
	GenderMedTier              string  `yaml:"gender_med_tier,omitempty" json:"gender_med_tier"`
	MaritalProp                string  `yaml:"marital_prop,omitempty" json:"marital_prop"`
	DivorceAccess              string  `yaml:"divorce_access,omitempty" json:"divorce_access"`
	SentencingTier             string  `yaml:"sentencing_tier,omitempty" json:"sentencing_tier"`
	VisaCrimStrict             string  `yaml:"visa_crim_strict,omitempty" json:"visa_crim_strict"`
	SameSexUnionTier           string  `yaml:"same_sex_union_tier,omitempty" json:"same_sex_union_tier"`
	PublicExpressionRestricted bool    `yaml:"public_expression_restricted,omitempty" json:"public_expression_restricted"`
	ForeignUnionRec            string  `yaml:"foreign_union_rec,omitempty" json:"foreign_union_rec"`
	SameSexParentingTier       string  `yaml:"same_sex_parenting_tier,omitempty" json:"same_sex_parenting_tier"`
	SurrogacyRegime            string  `yaml:"surrogacy_regime,omitempty" json:"surrogacy_regime"`
	ExtraterritorialSurrBan    bool    `yaml:"extraterritorial_surr_ban,omitempty" json:"extraterritorial_surr_ban"`
	SocialAcceptanceBand       int     `yaml:"social_acceptance_band,omitempty" json:"social_acceptance_band"`
}

// WorldCityYAML mirrors storage.WorldCityRecord in packs/modern-2026/world_earth.yaml.
type WorldCityYAML struct {
	ID                     string  `yaml:"id" json:"id"`
	CountryISO3            string  `yaml:"country_iso3" json:"country_iso3"`
	NameEN                 string  `yaml:"name_en" json:"name_en"`
	NameRU                 string  `yaml:"name_ru" json:"name_ru"`
	Population             int64   `yaml:"population" json:"population"`
	Latitude               float64 `yaml:"latitude" json:"latitude"`
	Longitude              float64 `yaml:"longitude" json:"longitude"`
	TZOffset               int     `yaml:"tz_offset" json:"tz_offset"`
	MedianFormalWage       int64   `yaml:"median_formal_wage" json:"median_formal_wage"`
	CostOfLivingMult       float64 `yaml:"cost_of_living_mult" json:"cost_of_living_mult"`
	PropertyIndex          float64 `yaml:"property_index" json:"property_index"`
	RentIndex              float64 `yaml:"rent_index" json:"rent_index"`
	MonthlyDepthUSD        int64   `yaml:"monthly_depth_usd" json:"monthly_depth_usd"`
	IsCapital              bool    `yaml:"is_capital,omitempty" json:"is_capital"`
	SeismicAnnualProb      float64 `yaml:"seismic_annual_prob,omitempty" json:"seismic_annual_prob"`
	CycloneAnnualProb      float64 `yaml:"cyclone_annual_prob,omitempty" json:"cyclone_annual_prob"`
	FloodAnnualProb        float64 `yaml:"flood_annual_prob,omitempty" json:"flood_annual_prob"`
	DroughtHeatAnnualProb  float64 `yaml:"drought_heat_annual_prob,omitempty" json:"drought_heat_annual_prob"`
	CoastalTsunamiRisk     bool    `yaml:"coastal_tsunami_risk,omitempty" json:"coastal_tsunami_risk"`
	BuildingCodeResilience float64 `yaml:"building_code_resilience" json:"building_code_resilience"`
	Tier                   string  `yaml:"tier" json:"tier"`
	SectorBonusesJSON      string  `yaml:"sector_bonuses_json,omitempty" json:"sector_bonuses_json"`
	UnionTierOverride      string  `yaml:"union_tier_override,omitempty" json:"union_tier_override"`
}

// HistoricalPointYAML mirrors storage.HistoricalSeriesPoint in packs/modern-2026/world_earth.yaml.
type HistoricalPointYAML struct {
	CountryISO3      string  `yaml:"country_iso3" json:"country_iso3"`
	Year             int     `yaml:"year" json:"year"`
	GDPPerCapitaUSD  float64 `yaml:"gdp_per_capita_usd" json:"gdp_per_capita_usd"`
	LifeExpectancy   float64 `yaml:"life_expectancy" json:"life_expectancy"`
	EnergyCleanShare float64 `yaml:"energy_clean_share" json:"energy_clean_share"`
}

// DataAttributionYAML mirrors storage.DataAttribution in packs/modern-2026/world_earth.yaml.
type DataAttributionYAML struct {
	SourceID string `yaml:"source_id" json:"source_id"`
	Name     string `yaml:"name" json:"name"`
	License  string `yaml:"license" json:"license"`
	URL      string `yaml:"url" json:"url"`
	Citation string `yaml:"citation" json:"citation"`
}

// WorldEarthPackData holds the canonical 186-country, 1,116-city dataset from world_earth.yaml.
type WorldEarthPackData struct {
	Countries    []WorldCountryYAML    `yaml:"countries" json:"countries"`
	Cities       []WorldCityYAML       `yaml:"cities" json:"cities"`
	Historical   []HistoricalPointYAML `yaml:"historical" json:"historical"`
	Attributions []DataAttributionYAML `yaml:"attributions" json:"attributions"`
}

// BiNameYAML mirrors statsdb.BiName in packs/modern-2026/names_*.yaml.
type BiNameYAML struct {
	EN  string   `yaml:"en" json:"en"`
	RU  string   `yaml:"ru" json:"ru"`
	W   []uint64 `yaml:"w,omitempty" json:"w,omitempty"`
	Wt  uint64   `yaml:"wt,omitempty" json:"wt,omitempty"`
	Py  []string `yaml:"py,omitempty" json:"py,omitempty"`
	Hz  string   `yaml:"hz,omitempty" json:"hz,omitempty"`
	Syl []string `yaml:"syl,omitempty" json:"syl,omitempty"`
}

// CulturePoolYAML mirrors statsdb.CulturePool in packs/modern-2026/names_*.yaml.
type CulturePoolYAML struct {
	Order       string       `yaml:"order,omitempty" json:"order,omitempty"`
	Morph       string       `yaml:"morph,omitempty" json:"morph,omitempty"`
	DualSurname string       `yaml:"dual_surname,omitempty" json:"dual_surname,omitempty"`
	Patronymic  string       `yaml:"patronymic,omitempty" json:"patronymic,omitempty"`
	Honorific   string       `yaml:"honorific,omitempty" json:"honorific,omitempty"`
	WifeRetains bool         `yaml:"wife_retains,omitempty" json:"wife_retains,omitempty"`
	First       []BiNameYAML `yaml:"first" json:"first"`
	Last        []BiNameYAML `yaml:"last" json:"last"`
}

// SubcommunityRouteYAML routes composite (iso3, heritage, religion, city) to a specialized naming pool.
type SubcommunityRouteYAML struct {
	ID          string `yaml:"id" json:"id"`
	ISO3        string `yaml:"iso3,omitempty" json:"iso3,omitempty"`
	HeritageID  string `yaml:"heritage_id,omitempty" json:"heritage_id,omitempty"`
	ReligionID  string `yaml:"religion_id,omitempty" json:"religion_id,omitempty"`
	CityPattern string `yaml:"city_pattern,omitempty" json:"city_pattern,omitempty"`
	Pool        string `yaml:"pool" json:"pool"`
	Morph       string `yaml:"morph,omitempty" json:"morph,omitempty"`
	Order       string `yaml:"order,omitempty" json:"order,omitempty"`
	DualSurname string `yaml:"dual_surname,omitempty" json:"dual_surname,omitempty"`
	Patronymic  string `yaml:"patronymic,omitempty" json:"patronymic,omitempty"`
	Honorific   string `yaml:"honorific,omitempty" json:"honorific,omitempty"`
	WifeRetains *bool  `yaml:"wife_retains,omitempty" json:"wife_retains,omitempty"`
	Priority    int    `yaml:"priority,omitempty" json:"priority,omitempty"`
}

// MorphologyRuleYAML describes one of the 11 feminine surname inflection systems.
type MorphologyRuleYAML struct {
	System           string   `yaml:"system" json:"system"`
	InvariantSuffix  []string `yaml:"invariant_suffix,omitempty" json:"invariant_suffix,omitempty"`
	EraCutoverYear   int      `yaml:"era_cutover_year,omitempty" json:"era_cutover_year,omitempty"`
	MaritalStatusReq bool     `yaml:"marital_status_req,omitempty" json:"marital_status_req,omitempty"`
}

// IrregularPatronymicYAML describes one YAML-driven irregular patronymic entry.
type IrregularPatronymicYAML struct {
	System   string `yaml:"system" json:"system"`
	Father   string `yaml:"father" json:"father"`
	MaleEN   string `yaml:"male_en,omitempty" json:"male_en,omitempty"`
	FemaleEN string `yaml:"female_en,omitempty" json:"female_en,omitempty"`
	MaleRU   string `yaml:"male_ru,omitempty" json:"male_ru,omitempty"`
	FemaleRU string `yaml:"female_ru,omitempty" json:"female_ru,omitempty"`
}

// SinosphereTabooYAML encodes Chinese/Korean surname-given taboo & homophone rules.
type SinosphereTabooYAML struct {
	System           string              `yaml:"system" json:"system"`
	BannedSurnamePy  map[string][]string `yaml:"banned_surname_py,omitempty" json:"banned_surname_py,omitempty"`
	BannedGlobalPy   []string            `yaml:"banned_global_py,omitempty" json:"banned_global_py,omitempty"`
	UrbanMatrilineal float64             `yaml:"urban_matrilineal,omitempty" json:"urban_matrilineal,omitempty"`
}

// NamesPackData holds sharded naming pools & 186-country nationality/onomastics maps.
type NamesPackData struct {
	CulturePools               map[string]CulturePoolYAML `yaml:"culture_pools,omitempty" json:"culture_pools,omitempty"`
	ISOCultureMap              map[string]string          `yaml:"iso_culture_map,omitempty" json:"iso_culture_map,omitempty"`
	Nationalities              map[string]BiNameYAML      `yaml:"nationalities,omitempty" json:"nationalities,omitempty"`
	FemRussianDemonymOverrides map[string]string          `yaml:"fem_russian_demonym_overrides,omitempty" json:"fem_russian_demonym_overrides,omitempty"`
	NeutralOriginRU            map[string]string          `yaml:"neutral_origin_ru,omitempty" json:"neutral_origin_ru,omitempty"`
	SubcommunityRoutes         []SubcommunityRouteYAML    `yaml:"subcommunity_routes,omitempty" json:"subcommunity_routes,omitempty"`
	MorphologyRules            []MorphologyRuleYAML       `yaml:"morphology_rules,omitempty" json:"morphology_rules,omitempty"`
	IrregularPatronymics       []IrregularPatronymicYAML  `yaml:"irregular_patronymics,omitempty" json:"irregular_patronymics,omitempty"`
	SinosphereTaboos           []SinosphereTabooYAML      `yaml:"sinosphere_taboos,omitempty" json:"sinosphere_taboos,omitempty"`
}

// EthnicitySpecYAML mirrors statsdb.EthnicitySpec in packs/modern-2026/heritage.yaml.
type EthnicitySpecYAML struct {
	ID              string `yaml:"id" json:"id"`
	LabelEN         string `yaml:"label_en" json:"label_en"`
	LabelRU         string `yaml:"label_ru" json:"label_ru"`
	NamingPoolID    string `yaml:"naming_pool_id" json:"naming_pool_id"`
	HeritageLangID  string `yaml:"heritage_lang_id" json:"heritage_lang_id"`
	DeclensionClass string `yaml:"declension_class" json:"declension_class"`
}

// EthnicityWeightYAML mirrors statsdb.EthnicityWeight in packs/modern-2026/heritage.yaml.
type EthnicityWeightYAML struct {
	EthnicityID string `yaml:"ethnicity_id" json:"ethnicity_id"`
	WeightBPS   int    `yaml:"weight_bps" json:"weight_bps"`
}

// HeritagePackData holds ethnicity specs & 186-country/city weights from heritage.yaml.
type HeritagePackData struct {
	Ethnicities    []EthnicitySpecYAML              `yaml:"ethnicities" json:"ethnicities"`
	CountryWeights map[string][]EthnicityWeightYAML `yaml:"country_weights" json:"country_weights"`
	CityOverrides  map[string][]EthnicityWeightYAML `yaml:"city_overrides" json:"city_overrides"`
}

// Clone returns a deep copy of WorldEarthPackData.
func (d *WorldEarthPackData) Clone() *WorldEarthPackData {
	if d == nil {
		return nil
	}
	return &WorldEarthPackData{
		Countries:    slices.Clone(d.Countries),
		Cities:       slices.Clone(d.Cities),
		Historical:   slices.Clone(d.Historical),
		Attributions: slices.Clone(d.Attributions),
	}
}

func cloneBiNameYAML(n BiNameYAML) BiNameYAML {
	return BiNameYAML{
		EN:  n.EN,
		RU:  n.RU,
		W:   slices.Clone(n.W),
		Wt:  n.Wt,
		Py:  slices.Clone(n.Py),
		Hz:  n.Hz,
		Syl: slices.Clone(n.Syl),
	}
}

func cloneCulturePoolYAML(p CulturePoolYAML) CulturePoolYAML {
	out := CulturePoolYAML{
		Order:       p.Order,
		Morph:       p.Morph,
		DualSurname: p.DualSurname,
		Patronymic:  p.Patronymic,
		Honorific:   p.Honorific,
		WifeRetains: p.WifeRetains,
		First:       make([]BiNameYAML, len(p.First)),
		Last:        make([]BiNameYAML, len(p.Last)),
	}
	for i, n := range p.First {
		out.First[i] = cloneBiNameYAML(n)
	}
	for i, n := range p.Last {
		out.Last[i] = cloneBiNameYAML(n)
	}
	return out
}

// Clone returns a deep copy of NamesPackData.
func (d *NamesPackData) Clone() *NamesPackData {
	if d == nil {
		return nil
	}
	out := &NamesPackData{
		CulturePools:               make(map[string]CulturePoolYAML, len(d.CulturePools)),
		ISOCultureMap:              make(map[string]string, len(d.ISOCultureMap)),
		Nationalities:              make(map[string]BiNameYAML, len(d.Nationalities)),
		FemRussianDemonymOverrides: make(map[string]string, len(d.FemRussianDemonymOverrides)),
		NeutralOriginRU:            make(map[string]string, len(d.NeutralOriginRU)),
		SubcommunityRoutes:         make([]SubcommunityRouteYAML, len(d.SubcommunityRoutes)),
		MorphologyRules:            make([]MorphologyRuleYAML, len(d.MorphologyRules)),
		IrregularPatronymics:       slices.Clone(d.IrregularPatronymics),
		SinosphereTaboos:           make([]SinosphereTabooYAML, len(d.SinosphereTaboos)),
	}
	for k, p := range d.CulturePools {
		out.CulturePools[k] = cloneCulturePoolYAML(p)
	}
	for k, v := range d.ISOCultureMap {
		out.ISOCultureMap[k] = v
	}
	for k, v := range d.Nationalities {
		out.Nationalities[k] = cloneBiNameYAML(v)
	}
	for k, v := range d.FemRussianDemonymOverrides {
		out.FemRussianDemonymOverrides[k] = v
	}
	for k, v := range d.NeutralOriginRU {
		out.NeutralOriginRU[k] = v
	}
	for i, r := range d.SubcommunityRoutes {
		if r.WifeRetains != nil {
			v := *r.WifeRetains
			r.WifeRetains = &v
		}
		out.SubcommunityRoutes[i] = r
	}
	for i, m := range d.MorphologyRules {
		m.InvariantSuffix = slices.Clone(m.InvariantSuffix)
		out.MorphologyRules[i] = m
	}
	for i, t := range d.SinosphereTaboos {
		nt := SinosphereTabooYAML{
			System:           t.System,
			BannedGlobalPy:   slices.Clone(t.BannedGlobalPy),
			UrbanMatrilineal: t.UrbanMatrilineal,
		}
		if len(t.BannedSurnamePy) > 0 {
			nt.BannedSurnamePy = make(map[string][]string, len(t.BannedSurnamePy))
			for sk, sv := range t.BannedSurnamePy {
				nt.BannedSurnamePy[sk] = slices.Clone(sv)
			}
		}
		out.SinosphereTaboos[i] = nt
	}
	return out
}

// Clone returns a deep copy of HeritagePackData.
func (d *HeritagePackData) Clone() *HeritagePackData {
	if d == nil {
		return nil
	}
	out := &HeritagePackData{
		Ethnicities:    slices.Clone(d.Ethnicities),
		CountryWeights: make(map[string][]EthnicityWeightYAML, len(d.CountryWeights)),
		CityOverrides:  make(map[string][]EthnicityWeightYAML, len(d.CityOverrides)),
	}
	for k, w := range d.CountryWeights {
		out.CountryWeights[k] = slices.Clone(w)
	}
	for k, w := range d.CityOverrides {
		out.CityOverrides[k] = slices.Clone(w)
	}
	return out
}

func cloneReligionTableData(d *modern.ReligionTableData) *modern.ReligionTableData {
	if d == nil {
		return nil
	}
	out := &modern.ReligionTableData{
		CountryProfiles:      make(map[string]modern.CountryReligionProfile, len(d.CountryProfiles)),
		HeritageConditionals: make(map[string][]modern.ReligionWeight, len(d.HeritageConditionals)),
		CityConditionals:     make(map[string][]modern.ReligionWeight, len(d.CityConditionals)),
	}
	for k, p := range d.CountryProfiles {
		p.Affiliations = slices.Clone(p.Affiliations)
		if p.ChurchTax != nil {
			ct := *p.ChurchTax
			ct.AltCitySlugs = slices.Clone(ct.AltCitySlugs)
			ct.TaxedReligions = slices.Clone(ct.TaxedReligions)
			p.ChurchTax = &ct
		}
		out.CountryProfiles[k] = p
	}
	for k, w := range d.HeritageConditionals {
		out.HeritageConditionals[k] = slices.Clone(w)
	}
	for k, w := range d.CityConditionals {
		out.CityConditionals[k] = slices.Clone(w)
	}
	return out
}

func cloneTuitionTableData(d *modern.TuitionTableData) *modern.TuitionTableData {
	if d == nil {
		return nil
	}
	out := &modern.TuitionTableData{
		Tier1GlobalElite:        slices.Clone(d.Tier1GlobalElite),
		Tier2NationalFlagship:   slices.Clone(d.Tier2NationalFlagship),
		Tier3StandardRegional:   slices.Clone(d.Tier3StandardRegional),
		Tier4OpenUnderresourced: slices.Clone(d.Tier4OpenUnderresourced),
		CountryProfiles:         make(map[string]modern.CountryTuitionProfile, len(d.CountryProfiles)),
	}
	for k, p := range d.CountryProfiles {
		out.CountryProfiles[k] = p
	}
	return out
}

// Canonical deterministic hash payloads (all maps converted to sorted KV slices).
type kvPair[V any] struct {
	K string `json:"k"`
	V V      `json:"v"`
}

func sortedKVs[V any](m map[string]V) []kvPair[V] {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	out := make([]kvPair[V], 0, len(keys))
	for _, k := range keys {
		out = append(out, kvPair[V]{K: k, V: m[k]})
	}
	return out
}

type worldTablesHashPayload struct {
	WorldEarth   *WorldEarthPackData `json:"world_earth,omitempty"`
	Religions    *religionsHashDTO   `json:"religions,omitempty"`
	TuitionTiers *tuitionHashDTO     `json:"tuition_tiers,omitempty"`
	Heritage     *heritageHashDTO    `json:"heritage,omitempty"`
	Names        *namesHashDTO       `json:"names,omitempty"`
}

type religionsHashDTO struct {
	CountryProfiles      []kvPair[modern.CountryReligionProfile] `json:"country_profiles,omitempty"`
	HeritageConditionals []kvPair[[]modern.ReligionWeight]       `json:"heritage_conditionals,omitempty"`
	CityConditionals     []kvPair[[]modern.ReligionWeight]       `json:"city_conditionals,omitempty"`
}

type tuitionHashDTO struct {
	Tier1GlobalElite        []string                               `json:"tier1_global_elite,omitempty"`
	Tier2NationalFlagship   []string                               `json:"tier2_national_flagship,omitempty"`
	Tier3StandardRegional   []string                               `json:"tier3_standard_regional,omitempty"`
	Tier4OpenUnderresourced []string                               `json:"tier4_open_underresourced,omitempty"`
	CountryProfiles         []kvPair[modern.CountryTuitionProfile] `json:"country_profiles,omitempty"`
}

type heritageHashDTO struct {
	Ethnicities    []EthnicitySpecYAML             `json:"ethnicities,omitempty"`
	CountryWeights []kvPair[[]EthnicityWeightYAML] `json:"country_weights,omitempty"`
	CityOverrides  []kvPair[[]EthnicityWeightYAML] `json:"city_overrides,omitempty"`
}

type sinosphereTabooHashDTO struct {
	System           string             `json:"system"`
	BannedSurnamePy  []kvPair[[]string] `json:"banned_surname_py,omitempty"`
	BannedGlobalPy   []string           `json:"banned_global_py,omitempty"`
	UrbanMatrilineal float64            `json:"urban_matrilineal,omitempty"`
}

type namesHashDTO struct {
	CulturePools               []kvPair[CulturePoolYAML] `json:"culture_pools,omitempty"`
	ISOCultureMap              []kvPair[string]          `json:"iso_culture_map,omitempty"`
	Nationalities              []kvPair[BiNameYAML]      `json:"nationalities,omitempty"`
	FemRussianDemonymOverrides []kvPair[string]          `json:"fem_russian_demonym_overrides,omitempty"`
	NeutralOriginRU            []kvPair[string]          `json:"neutral_origin_ru,omitempty"`
	SubcommunityRoutes         []SubcommunityRouteYAML   `json:"subcommunity_routes,omitempty"`
	MorphologyRules            []MorphologyRuleYAML      `json:"morphology_rules,omitempty"`
	IrregularPatronymics       []IrregularPatronymicYAML `json:"irregular_patronymics,omitempty"`
	SinosphereTaboos           []sinosphereTabooHashDTO  `json:"sinosphere_taboos,omitempty"`
}

func buildWorldTablesHashPayload(b *LoadedBundle) *worldTablesHashPayload {
	if b.WorldEarth == nil && b.Religions == nil && b.TuitionTiers == nil && b.Heritage == nil && b.Names == nil {
		return nil
	}
	out := &worldTablesHashPayload{}
	if b.WorldEarth != nil {
		we := b.WorldEarth.Clone()
		slices.SortFunc(we.Countries, func(a, c WorldCountryYAML) int { return strings.Compare(a.ISO3, c.ISO3) })
		slices.SortFunc(we.Cities, func(a, c WorldCityYAML) int { return strings.Compare(a.ID, c.ID) })
		slices.SortFunc(we.Historical, func(a, c HistoricalPointYAML) int {
			if cmp := strings.Compare(a.CountryISO3, c.CountryISO3); cmp != 0 {
				return cmp
			}
			return a.Year - c.Year
		})
		slices.SortFunc(we.Attributions, func(a, c DataAttributionYAML) int { return strings.Compare(a.SourceID, c.SourceID) })
		out.WorldEarth = we
	}
	if b.Religions != nil {
		out.Religions = &religionsHashDTO{
			CountryProfiles:      sortedKVs(b.Religions.CountryProfiles),
			HeritageConditionals: sortedKVs(b.Religions.HeritageConditionals),
			CityConditionals:     sortedKVs(b.Religions.CityConditionals),
		}
	}
	if b.TuitionTiers != nil {
		t1 := slices.Clone(b.TuitionTiers.Tier1GlobalElite)
		t2 := slices.Clone(b.TuitionTiers.Tier2NationalFlagship)
		t3 := slices.Clone(b.TuitionTiers.Tier3StandardRegional)
		t4 := slices.Clone(b.TuitionTiers.Tier4OpenUnderresourced)
		slices.Sort(t1)
		slices.Sort(t2)
		slices.Sort(t3)
		slices.Sort(t4)
		out.TuitionTiers = &tuitionHashDTO{
			Tier1GlobalElite:        t1,
			Tier2NationalFlagship:   t2,
			Tier3StandardRegional:   t3,
			Tier4OpenUnderresourced: t4,
			CountryProfiles:         sortedKVs(b.TuitionTiers.CountryProfiles),
		}
	}
	if b.Heritage != nil {
		eths := slices.Clone(b.Heritage.Ethnicities)
		slices.SortFunc(eths, func(a, c EthnicitySpecYAML) int { return strings.Compare(a.ID, c.ID) })
		out.Heritage = &heritageHashDTO{
			Ethnicities:    eths,
			CountryWeights: sortedKVs(b.Heritage.CountryWeights),
			CityOverrides:  sortedKVs(b.Heritage.CityOverrides),
		}
	}
	if b.Names != nil {
		routes := slices.Clone(b.Names.SubcommunityRoutes)
		slices.SortFunc(routes, func(a, c SubcommunityRouteYAML) int { return strings.Compare(a.ID, c.ID) })
		morphs := slices.Clone(b.Names.MorphologyRules)
		slices.SortFunc(morphs, func(a, c MorphologyRuleYAML) int { return strings.Compare(a.System, c.System) })
		pats := slices.Clone(b.Names.IrregularPatronymics)
		slices.SortFunc(pats, func(a, c IrregularPatronymicYAML) int {
			if cmp := strings.Compare(a.System, c.System); cmp != 0 {
				return cmp
			}
			return strings.Compare(a.Father, c.Father)
		})
		taboos := make([]sinosphereTabooHashDTO, 0, len(b.Names.SinosphereTaboos))
		for _, t := range b.Names.SinosphereTaboos {
			taboos = append(taboos, sinosphereTabooHashDTO{
				System:           t.System,
				BannedSurnamePy:  sortedKVs(t.BannedSurnamePy),
				BannedGlobalPy:   slices.Clone(t.BannedGlobalPy),
				UrbanMatrilineal: t.UrbanMatrilineal,
			})
		}
		slices.SortFunc(taboos, func(a, c sinosphereTabooHashDTO) int { return strings.Compare(a.System, c.System) })
		out.Names = &namesHashDTO{
			CulturePools:               sortedKVs(b.Names.CulturePools),
			ISOCultureMap:              sortedKVs(b.Names.ISOCultureMap),
			Nationalities:              sortedKVs(b.Names.Nationalities),
			FemRussianDemonymOverrides: sortedKVs(b.Names.FemRussianDemonymOverrides),
			NeutralOriginRU:            sortedKVs(b.Names.NeutralOriginRU),
			SubcommunityRoutes:         routes,
			MorphologyRules:            morphs,
			IrregularPatronymics:       pats,
			SinosphereTaboos:           taboos,
		}
	}
	return out
}

func mergeWorldEarthPackData(dst **WorldEarthPackData, src *WorldEarthPackData) {
	if src == nil {
		return
	}
	if *dst == nil {
		*dst = src.Clone()
		return
	}
	d := *dst
	if len(src.Countries) > 0 {
		idx := make(map[string]int, len(d.Countries))
		for i, c := range d.Countries {
			idx[c.ISO3] = i
		}
		for _, c := range src.Countries {
			if pos, ok := idx[c.ISO3]; ok {
				d.Countries[pos] = c
			} else {
				idx[c.ISO3] = len(d.Countries)
				d.Countries = append(d.Countries, c)
			}
		}
	}
	if len(src.Cities) > 0 {
		idx := make(map[string]int, len(d.Cities))
		for i, c := range d.Cities {
			idx[c.ID] = i
		}
		for _, c := range src.Cities {
			if pos, ok := idx[c.ID]; ok {
				d.Cities[pos] = c
			} else {
				idx[c.ID] = len(d.Cities)
				d.Cities = append(d.Cities, c)
			}
		}
	}
	if len(src.Historical) > 0 {
		d.Historical = append(d.Historical, src.Historical...)
	}
	if len(src.Attributions) > 0 {
		idx := make(map[string]int, len(d.Attributions))
		for i, a := range d.Attributions {
			idx[a.SourceID] = i
		}
		for _, a := range src.Attributions {
			if pos, ok := idx[a.SourceID]; ok {
				d.Attributions[pos] = a
			} else {
				idx[a.SourceID] = len(d.Attributions)
				d.Attributions = append(d.Attributions, a)
			}
		}
	}
}

func mergeReligionTableData(dst **modern.ReligionTableData, src *modern.ReligionTableData) {
	if src == nil {
		return
	}
	if *dst == nil {
		*dst = cloneReligionTableData(src)
		return
	}
	d := *dst
	for k, v := range src.CountryProfiles {
		d.CountryProfiles[k] = v
	}
	for k, v := range src.HeritageConditionals {
		d.HeritageConditionals[k] = slices.Clone(v)
	}
	for k, v := range src.CityConditionals {
		d.CityConditionals[k] = slices.Clone(v)
	}
}

func mergeTuitionTableData(dst **modern.TuitionTableData, src *modern.TuitionTableData) {
	if src == nil {
		return
	}
	if *dst == nil {
		*dst = cloneTuitionTableData(src)
		return
	}
	d := *dst
	if len(src.Tier1GlobalElite) > 0 {
		d.Tier1GlobalElite = slices.Clone(src.Tier1GlobalElite)
	}
	if len(src.Tier2NationalFlagship) > 0 {
		d.Tier2NationalFlagship = slices.Clone(src.Tier2NationalFlagship)
	}
	if len(src.Tier3StandardRegional) > 0 {
		d.Tier3StandardRegional = slices.Clone(src.Tier3StandardRegional)
	}
	if len(src.Tier4OpenUnderresourced) > 0 {
		d.Tier4OpenUnderresourced = slices.Clone(src.Tier4OpenUnderresourced)
	}
	for k, v := range src.CountryProfiles {
		d.CountryProfiles[k] = v
	}
}

func mergeHeritagePackData(dst **HeritagePackData, src *HeritagePackData) {
	if src == nil {
		return
	}
	if *dst == nil {
		*dst = src.Clone()
		return
	}
	d := *dst
	if len(src.Ethnicities) > 0 {
		idx := make(map[string]int, len(d.Ethnicities))
		for i, e := range d.Ethnicities {
			idx[e.ID] = i
		}
		for _, e := range src.Ethnicities {
			if pos, ok := idx[e.ID]; ok {
				d.Ethnicities[pos] = e
			} else {
				idx[e.ID] = len(d.Ethnicities)
				d.Ethnicities = append(d.Ethnicities, e)
			}
		}
	}
	for k, v := range src.CountryWeights {
		d.CountryWeights[k] = slices.Clone(v)
	}
	for k, v := range src.CityOverrides {
		d.CityOverrides[k] = slices.Clone(v)
	}
}

func mergeNamesPackData(dst **NamesPackData, src *NamesPackData) {
	if src == nil {
		return
	}
	if *dst == nil {
		*dst = src.Clone()
		return
	}
	d := *dst
	for k, v := range src.CulturePools {
		d.CulturePools[k] = cloneCulturePoolYAML(v)
	}
	for k, v := range src.ISOCultureMap {
		d.ISOCultureMap[k] = v
	}
	for k, v := range src.Nationalities {
		d.Nationalities[k] = cloneBiNameYAML(v)
	}
	for k, v := range src.FemRussianDemonymOverrides {
		d.FemRussianDemonymOverrides[k] = v
	}
	for k, v := range src.NeutralOriginRU {
		d.NeutralOriginRU[k] = v
	}
	if len(src.SubcommunityRoutes) > 0 {
		idx := make(map[string]int, len(d.SubcommunityRoutes))
		for i, r := range d.SubcommunityRoutes {
			idx[r.ID] = i
		}
		for _, r := range src.SubcommunityRoutes {
			if r.WifeRetains != nil {
				v := *r.WifeRetains
				r.WifeRetains = &v
			}
			if pos, ok := idx[r.ID]; ok {
				d.SubcommunityRoutes[pos] = r
			} else {
				idx[r.ID] = len(d.SubcommunityRoutes)
				d.SubcommunityRoutes = append(d.SubcommunityRoutes, r)
			}
		}
	}
	if len(src.MorphologyRules) > 0 {
		idx := make(map[string]int, len(d.MorphologyRules))
		for i, m := range d.MorphologyRules {
			idx[m.System] = i
		}
		for _, m := range src.MorphologyRules {
			m.InvariantSuffix = slices.Clone(m.InvariantSuffix)
			if pos, ok := idx[m.System]; ok {
				d.MorphologyRules[pos] = m
			} else {
				idx[m.System] = len(d.MorphologyRules)
				d.MorphologyRules = append(d.MorphologyRules, m)
			}
		}
	}
	if len(src.IrregularPatronymics) > 0 {
		idx := make(map[string]int, len(d.IrregularPatronymics))
		for i, p := range d.IrregularPatronymics {
			idx[p.System+"|"+p.Father] = i
		}
		for _, p := range src.IrregularPatronymics {
			k := p.System + "|" + p.Father
			if pos, ok := idx[k]; ok {
				d.IrregularPatronymics[pos] = p
			} else {
				idx[k] = len(d.IrregularPatronymics)
				d.IrregularPatronymics = append(d.IrregularPatronymics, p)
			}
		}
	}
	if len(src.SinosphereTaboos) > 0 {
		idx := make(map[string]int, len(d.SinosphereTaboos))
		for i, t := range d.SinosphereTaboos {
			idx[t.System] = i
		}
		for _, t := range src.SinosphereTaboos {
			nt := SinosphereTabooYAML{
				System:           t.System,
				BannedGlobalPy:   slices.Clone(t.BannedGlobalPy),
				UrbanMatrilineal: t.UrbanMatrilineal,
			}
			if len(t.BannedSurnamePy) > 0 {
				nt.BannedSurnamePy = make(map[string][]string, len(t.BannedSurnamePy))
				for sk, sv := range t.BannedSurnamePy {
					nt.BannedSurnamePy[sk] = slices.Clone(sv)
				}
			}
			if pos, ok := idx[nt.System]; ok {
				d.SinosphereTaboos[pos] = nt
			} else {
				idx[nt.System] = len(d.SinosphereTaboos)
				d.SinosphereTaboos = append(d.SinosphereTaboos, nt)
			}
		}
	}
}
