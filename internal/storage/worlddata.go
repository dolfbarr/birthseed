package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

var (
	ErrWorldCountryNotFound = errors.New("storage: worlddata country not found")
	ErrWorldDataSchema      = errors.New("storage: invalid worlddata schema")
)

// WorldDataSchemaVersion is the current immutable worlddata.sqlite schema version.
const WorldDataSchemaVersion = 3

const worldDataSchemaVersion = WorldDataSchemaVersion

// WorldCountryRecord stores one calibrated sovereign economy row inside immutable worlddata.sqlite.
type WorldCountryRecord struct {
	// v2 positional fields preserved for backward readability and snapshot migration.
	ISO3                string  `json:"iso3"`
	NameEN              string  `json:"name_en"`
	NameRU              string  `json:"name_ru"`
	Region              string  `json:"region"`
	CurrencyCode        string  `json:"currency_code"`
	CurrencySymbol      string  `json:"currency_symbol"`
	BaseFX              float64 `json:"base_fx"`
	Population          int64   `json:"population"`
	AnnualBirths        int64   `json:"annual_births"`
	GDPPerCapitaUSD     float64 `json:"gdp_per_capita_usd"`
	PotentialGDP        float64 `json:"potential_gdp"`
	InitGDPGrowth       float64 `json:"init_gdp_growth"`
	InitInflation       float64 `json:"init_inflation"`
	InitPolicyRate      float64 `json:"init_policy_rate"`
	InitUnemployment    float64 `json:"init_unemployment"`
	InitStability       float64 `json:"init_stability"`
	LifeExpectancy      float64 `json:"life_expectancy"`
	IncomeGini          float64 `json:"income_gini"`
	WealthGini          float64 `json:"wealth_gini"`
	IncomeTaxRate       float64 `json:"income_tax_rate"`
	CapGainsTaxRate     float64 `json:"cap_gains_tax_rate"`
	InheritanceTaxRate  float64 `json:"inheritance_tax_rate"`
	TZOffset            int     `json:"tz_offset"`
	RegimeType          string  `json:"regime_type"`
	Tier                string  `json:"tier"` // "active" or "cohort"
	PrimaryEnrollRate   float64 `json:"primary_enroll_rate"`
	SecondaryEnrollRate float64 `json:"secondary_enroll_rate"`
	TertiaryEnrollRate  float64 `json:"tertiary_enroll_rate"`
	ChildLabourRate     float64 `json:"child_labour_rate"`
	IllnessRiskMult     float64 `json:"illness_risk_mult"`
	SeismicHazard       float64 `json:"seismic_hazard"` // deprecated in v3 (0.0); use per-city SeismicAnnualProb
	CrimeRatePer100K    float64 `json:"crime_rate_per_100k"`

	// v3 Core Macro & Wealth Parity.
	TargetInflation   float64 `json:"target_inflation"`
	NaturalUnemp      float64 `json:"natural_unemp"`
	NeutralRate       float64 `json:"neutral_rate"`
	WealthParetoAlpha float64 `json:"wealth_pareto_alpha"`

	// v3 WB / ILO / OECD / Findex Labor & Social.
	InformalEmpRate       float64 `json:"informal_emp_rate"`
	LayoffEPLMult         float64 `json:"layoff_epl_mult"`
	AccountOwnershipRate  float64 `json:"account_ownership_rate"`
	PovertyHeadcountRate  float64 `json:"poverty_headcount_rate"`
	StrikeDaysPer1K       float64 `json:"strike_days_per_1k"`
	HousingOverburdenRate float64 `json:"housing_overburden_rate"`
	InsurancePenetration  float64 `json:"insurance_penetration"`

	// v3 Eurostat / FBI UCR & BJS / OECD / TI CPI / WGI Crime & Governance.
	HomicideRatePer100K       float64 `json:"homicide_rate_per_100k"`
	ViolentVictimizationRate  float64 `json:"violent_victimization_rate"`
	PropertyVictimizationRate float64 `json:"property_victimization_rate"`
	EnforcementClearanceMult  float64 `json:"enforcement_clearance_mult"`
	CorruptionIndex           float64 `json:"corruption_index"`
	RuleOfLaw                 float64 `json:"rule_of_law"`

	// v3 Education Completion.
	UpperSecCompletionRate float64 `json:"upper_sec_completion_rate"`

	// v3 UN DESA WPP 2024 / OECD Health / Eurostat / U.S. CDC Epidemiology & Demographics.
	CMNNHazardMult    float64 `json:"cmnn_hazard_mult"`
	NCDHazardMult     float64 `json:"ncd_hazard_mult"`
	TobaccoPrev       float64 `json:"tobacco_prev"`
	AUDPrev           float64 `json:"aud_prev"`
	TFR               float64 `json:"tfr"`
	CrudeMarriageRate float64 `json:"crude_marriage_rate"`
	CrudeDivorceRate  float64 `json:"crude_divorce_rate"`
	ASFRCurveJSON     string  `json:"asfr_curve_json"`
	LifeTableQXJSON   string  `json:"life_table_qx_json"`

	// v3 Tax, Pension, Welfare & Heirship (22 cols).
	TaxRegime           string  `json:"tax_regime"`
	ExpatRegime         string  `json:"expat_regime"`
	RemittanceTaxed     bool    `json:"remittance_taxed"`
	FEIEThresholdUSD    int64   `json:"feie_threshold_usd"`
	ExitTaxThresholdUSD int64   `json:"exit_tax_threshold_usd"`
	EstateExemptionUSD  int64   `json:"estate_exemption_usd"`
	PropCGTExemptMonths int     `json:"prop_cgt_exempt_months"`
	EqCGTExemptMonths   int     `json:"eq_cgt_exempt_months"`
	ForcedHeirship      string  `json:"forced_heirship"`
	CivilWillOptOut     bool    `json:"civil_will_opt_out"`
	StatRetireAge       int     `json:"stat_retire_age"`
	PensionEmpRate      float64 `json:"pension_emp_rate"`
	PensionErRate       float64 `json:"pension_er_rate"`
	PensionVestYears    int     `json:"pension_vest_years"`
	PensionFullYears    int     `json:"pension_full_years"`
	PensionNetReplRate  float64 `json:"pension_net_repl_rate"`
	PensionSocialFloor  float64 `json:"pension_social_floor"`
	WrapperArch         string  `json:"wrapper_arch"`
	WrapperKey          string  `json:"wrapper_key"`
	WrapperAnnualCapUSD int64   `json:"wrapper_annual_cap_usd"`
	WrapperMatchRate    float64 `json:"wrapper_match_rate"`
	WelfareTier         string  `json:"welfare_tier"`

	// v3 Legal, Health, Civic & Identity/Family Law (23 cols).
	HealthRegime               string  `json:"health_regime"`
	HealthOOP                  float64 `json:"health_oop"`
	PaidSickTier               string  `json:"paid_sick_tier"`
	EducationFundingMult       float64 `json:"education_funding_mult"`
	PrimaryLangsCSV            string  `json:"primary_langs_csv"`
	EnglishTier                string  `json:"english_tier"`
	CivicTrack                 string  `json:"civic_track"`
	SemiConstMonarchy          bool    `json:"semi_const_monarchy"`
	ElectionCycleMos           int     `json:"election_cycle_mos"`
	ExecTermLimit              int     `json:"exec_term_limit"`
	GenderLGRTier              string  `json:"gender_lgr_tier"`
	GenderMedTier              string  `json:"gender_med_tier"`
	MaritalProp                string  `json:"marital_prop"`
	DivorceAccess              string  `json:"divorce_access"`
	SentencingTier             string  `json:"sentencing_tier"`
	VisaCrimStrict             string  `json:"visa_crim_strict"`
	SameSexUnionTier           string  `json:"same_sex_union_tier"`
	PublicExpressionRestricted bool    `json:"public_expression_restricted"`
	ForeignUnionRec            string  `json:"foreign_union_rec"`
	SameSexParentingTier       string  `json:"same_sex_parenting_tier"`
	SurrogacyRegime            string  `json:"surrogacy_regime"`
	ExtraterritorialSurrBan    bool    `json:"extraterritorial_surr_ban"`
	SocialAcceptanceBand       int     `json:"social_acceptance_band"`
}

// WorldCityRecord stores one calibrated urban hub inside immutable worlddata.sqlite.
type WorldCityRecord struct {
	// v2 positional fields.
	ID               string  `json:"id"`
	CountryISO3      string  `json:"country_iso3"`
	NameEN           string  `json:"name_en"`
	NameRU           string  `json:"name_ru"`
	Population       int64   `json:"population"`
	Latitude         float64 `json:"latitude"`
	Longitude        float64 `json:"longitude"`
	TZOffset         int     `json:"tz_offset"`
	MedianFormalWage int64   `json:"median_formal_wage"` // 2026 real monthly minor units in country ccy
	CostOfLivingMult float64 `json:"cost_of_living_mult"`
	PropertyIndex    float64 `json:"property_index"`
	RentIndex        float64 `json:"rent_index"`
	MonthlyDepthUSD  int64   `json:"monthly_depth_usd"`
	IsCapital        bool    `json:"is_capital"`

	// v3 multi-hazard vector + zero-drift Core parity & sub-national overrides (9 cols).
	SeismicAnnualProb      float64 `json:"seismic_annual_prob"`
	CycloneAnnualProb      float64 `json:"cyclone_annual_prob"`
	FloodAnnualProb        float64 `json:"flood_annual_prob"`
	DroughtHeatAnnualProb  float64 `json:"drought_heat_annual_prob"`
	CoastalTsunamiRisk     bool    `json:"coastal_tsunami_risk"`
	BuildingCodeResilience float64 `json:"building_code_resilience"`
	Tier                   string  `json:"tier"` // "active" or "cohort"
	SectorBonusesJSON      string  `json:"sector_bonuses_json"`
	UnionTierOverride      string  `json:"union_tier_override"`
}

// HistoricalSeriesPoint stores an OWID/Maddison multi-century benchmark point.
type HistoricalSeriesPoint struct {
	CountryISO3      string  `json:"country_iso3"`
	Year             int     `json:"year"`
	GDPPerCapitaUSD  float64 `json:"gdp_per_capita_usd"`
	LifeExpectancy   float64 `json:"life_expectancy"`
	EnergyCleanShare float64 `json:"energy_clean_share"`
}

// DataAttribution documents mandatory open-data license attribution embedded in worlddata.sqlite.
type DataAttribution struct {
	SourceID string `json:"source_id"`
	Name     string `json:"name"`
	License  string `json:"license"`
	URL      string `json:"url"`
	Citation string `json:"citation"`
}

// WorldDataStore provides read-only immutable SQLite access to full-Earth statistical datasets.
type WorldDataStore struct {
	dbPath string
	db     *sql.DB
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

// WriteWorldDataSQLite builds a clean, compacted, read-only-ready Schema v3 worlddata.sqlite file atomically.
func WriteWorldDataSQLite(
	ctx context.Context,
	dbPath string,
	countries []WorldCountryRecord,
	cities []WorldCityRecord,
	historical []HistoricalSeriesPoint,
	attributions []DataAttribution,
) error {
	return WriteWorldDataSQLiteV3(ctx, dbPath, WorldDataBundleV3{
		Countries:    countries,
		Cities:       cities,
		Historical:   historical,
		Attributions: attributions,
	})
}

const countrySelectColumns = `iso3, name_en, name_ru, region, currency_code, currency_symbol, base_fx,
	population, annual_births, gdp_per_capita_usd, potential_gdp, init_gdp_growth,
	init_inflation, init_policy_rate, init_unemployment, init_stability, life_expectancy,
	income_gini, wealth_gini, income_tax_rate, cap_gains_tax_rate, inheritance_tax_rate,
	tz_offset, regime_type, tier,
	primary_enroll_rate, secondary_enroll_rate, tertiary_enroll_rate,
	child_labour_rate, illness_risk_mult, seismic_hazard, crime_rate_per_100k,
	target_inflation, natural_unemp, neutral_rate, wealth_pareto_alpha,
	informal_emp_rate, layoff_epl_mult, account_ownership_rate, poverty_headcount_rate,
	strike_days_per_1k, housing_overburden_rate, insurance_penetration,
	homicide_rate_per_100k, violent_victimization_rate, property_victimization_rate,
	enforcement_clearance_mult, corruption_index, rule_of_law, upper_sec_completion_rate,
	cmnn_hazard_mult, ncd_hazard_mult, tobacco_prev, aud_prev, tfr,
	crude_marriage_rate, crude_divorce_rate, asfr_curve_json, life_table_qx_json,
	tax_regime, expat_regime, remittance_taxed, feie_threshold_usd, exit_tax_threshold_usd,
	estate_exemption_usd, prop_cgt_exempt_months, eq_cgt_exempt_months, forced_heirship,
	civil_will_opt_out, stat_retire_age, pension_emp_rate, pension_er_rate,
	pension_vest_years, pension_full_years, pension_net_repl_rate, pension_social_floor,
	wrapper_arch, wrapper_key, wrapper_annual_cap_usd, wrapper_match_rate, welfare_tier,
	health_regime, health_oop, paid_sick_tier, education_funding_mult, primary_langs_csv,
	english_tier, civic_track, semi_const_monarchy, election_cycle_mos, exec_term_limit,
	gender_lgr_tier, gender_med_tier, marital_prop, divorce_access, sentencing_tier,
	visa_crim_strict, same_sex_union_tier, public_expression_restricted, foreign_union_rec,
	same_sex_parenting_tier, surrogacy_regime, extraterritorial_surr_ban, social_acceptance_band`

const citySelectColumns = `id, country_iso3, name_en, name_ru, population, latitude, longitude, tz_offset,
	median_formal_wage, cost_of_living_mult, property_index, rent_index, monthly_depth_usd, is_capital,
	seismic_annual_prob, cyclone_annual_prob, flood_annual_prob, drought_heat_annual_prob,
	coastal_tsunami_risk, building_code_resilience, tier, sector_bonuses_json, union_tier_override`

func insertWorldCountries(ctx context.Context, tx *sql.Tx, countries []WorldCountryRecord) error {
	const insertSQL = `INSERT INTO countries(` + countrySelectColumns + `) VALUES (` +
		`?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,` +
		`?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,` +
		`?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,` +
		`?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`
	stmt, err := tx.PrepareContext(ctx, insertSQL)
	if err != nil {
		return fmt.Errorf("prepare insert countries: %w", err)
	}
	defer func() { _ = stmt.Close() }()

	for _, c := range countries {
		if _, err := stmt.ExecContext(ctx,
			c.ISO3, c.NameEN, c.NameRU, c.Region, c.CurrencyCode, c.CurrencySymbol, c.BaseFX,
			c.Population, c.AnnualBirths, c.GDPPerCapitaUSD, c.PotentialGDP, c.InitGDPGrowth,
			c.InitInflation, c.InitPolicyRate, c.InitUnemployment, c.InitStability, c.LifeExpectancy,
			c.IncomeGini, c.WealthGini, c.IncomeTaxRate, c.CapGainsTaxRate, c.InheritanceTaxRate,
			c.TZOffset, c.RegimeType, c.Tier,
			c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate,
			c.ChildLabourRate, c.IllnessRiskMult, c.SeismicHazard, c.CrimeRatePer100K,
			c.TargetInflation, c.NaturalUnemp, c.NeutralRate, c.WealthParetoAlpha,
			c.InformalEmpRate, c.LayoffEPLMult, c.AccountOwnershipRate, c.PovertyHeadcountRate,
			c.StrikeDaysPer1K, c.HousingOverburdenRate, c.InsurancePenetration,
			c.HomicideRatePer100K, c.ViolentVictimizationRate, c.PropertyVictimizationRate,
			c.EnforcementClearanceMult, c.CorruptionIndex, c.RuleOfLaw, c.UpperSecCompletionRate,
			c.CMNNHazardMult, c.NCDHazardMult, c.TobaccoPrev, c.AUDPrev, c.TFR,
			c.CrudeMarriageRate, c.CrudeDivorceRate, c.ASFRCurveJSON, c.LifeTableQXJSON,
			c.TaxRegime, c.ExpatRegime, boolToInt(c.RemittanceTaxed), c.FEIEThresholdUSD, c.ExitTaxThresholdUSD,
			c.EstateExemptionUSD, c.PropCGTExemptMonths, c.EqCGTExemptMonths, c.ForcedHeirship,
			boolToInt(c.CivilWillOptOut), c.StatRetireAge, c.PensionEmpRate, c.PensionErRate,
			c.PensionVestYears, c.PensionFullYears, c.PensionNetReplRate, c.PensionSocialFloor,
			c.WrapperArch, c.WrapperKey, c.WrapperAnnualCapUSD, c.WrapperMatchRate, c.WelfareTier,
			c.HealthRegime, c.HealthOOP, c.PaidSickTier, c.EducationFundingMult, c.PrimaryLangsCSV,
			c.EnglishTier, c.CivicTrack, boolToInt(c.SemiConstMonarchy), c.ElectionCycleMos, c.ExecTermLimit,
			c.GenderLGRTier, c.GenderMedTier, c.MaritalProp, c.DivorceAccess, c.SentencingTier,
			c.VisaCrimStrict, c.SameSexUnionTier, boolToInt(c.PublicExpressionRestricted), c.ForeignUnionRec,
			c.SameSexParentingTier, c.SurrogacyRegime, boolToInt(c.ExtraterritorialSurrBan), c.SocialAcceptanceBand,
		); err != nil {
			return fmt.Errorf("insert country %s: %w", c.ISO3, err)
		}
	}
	return nil
}

func insertWorldCities(ctx context.Context, tx *sql.Tx, cities []WorldCityRecord) error {
	const insertSQL = `INSERT INTO cities(` + citySelectColumns + `) VALUES (` +
		`?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`
	stmt, err := tx.PrepareContext(ctx, insertSQL)
	if err != nil {
		return fmt.Errorf("prepare insert cities: %w", err)
	}
	defer func() { _ = stmt.Close() }()

	for _, ci := range cities {
		tier := ci.Tier
		if tier == "" {
			tier = "cohort"
		}
		bonuses := ci.SectorBonusesJSON
		if bonuses == "" {
			bonuses = "{}"
		}
		if _, err := stmt.ExecContext(ctx,
			ci.ID, ci.CountryISO3, ci.NameEN, ci.NameRU, ci.Population, ci.Latitude, ci.Longitude, ci.TZOffset,
			ci.MedianFormalWage, ci.CostOfLivingMult, ci.PropertyIndex, ci.RentIndex, ci.MonthlyDepthUSD, boolToInt(ci.IsCapital),
			ci.SeismicAnnualProb, ci.CycloneAnnualProb, ci.FloodAnnualProb, ci.DroughtHeatAnnualProb,
			boolToInt(ci.CoastalTsunamiRisk), ci.BuildingCodeResilience, tier, bonuses, ci.UnionTierOverride,
		); err != nil {
			return fmt.Errorf("insert city %s: %w", ci.ID, err)
		}
	}
	return nil
}

func insertWorldHistorical(ctx context.Context, tx *sql.Tx, historical []HistoricalSeriesPoint) error {
	for _, h := range historical {
		if _, err := tx.ExecContext(ctx, `INSERT INTO historical_series(country_iso3, year, gdp_per_capita_usd, life_expectancy, energy_clean_share) VALUES (?,?,?,?,?);`,
			h.CountryISO3, h.Year, h.GDPPerCapitaUSD, h.LifeExpectancy, h.EnergyCleanShare,
		); err != nil {
			return fmt.Errorf("insert historical %s/%d: %w", h.CountryISO3, h.Year, err)
		}
	}
	return nil
}

func insertWorldAttributions(ctx context.Context, tx *sql.Tx, attributions []DataAttribution) error {
	for _, a := range attributions {
		if _, err := tx.ExecContext(ctx, `INSERT INTO data_attributions(source_id, name, license, url, citation) VALUES (?,?,?,?,?);`,
			a.SourceID, a.Name, a.License, a.URL, a.Citation,
		); err != nil {
			return fmt.Errorf("insert attribution %s: %w", a.SourceID, err)
		}
	}
	return nil
}

// OpenWorldDataStore opens an immutable read-only worlddata.sqlite (mode=ro&immutable=1)
// hardened with query_only(ON) and trusted_schema(OFF) (AUD-15).
func OpenWorldDataStore(ctx context.Context, dbPath string) (*WorldDataStore, error) {
	return OpenWorldDataStoreVerified(ctx, dbPath, "")
}

// OpenWorldDataStoreVerified verifies optional expectedSHA256 before opening an immutable read-only worlddata.sqlite.
func OpenWorldDataStoreVerified(ctx context.Context, dbPath, expectedSHA256 string) (*WorldDataStore, error) {
	if _, err := os.Stat(dbPath); err != nil {
		return nil, fmt.Errorf("stat worlddata %s: %w", dbPath, err)
	}
	if want := strings.ToLower(strings.TrimSpace(expectedSHA256)); want != "" {
		f, err := os.Open(dbPath) // #nosec G304 -- path validated by pack loader / caller
		if err != nil {
			return nil, fmt.Errorf("open worlddata for hash %s: %w", dbPath, err)
		}
		h := sha256.New()
		_, copyErr := io.Copy(h, f)
		_ = f.Close()
		if copyErr != nil {
			return nil, fmt.Errorf("hash worlddata %s: %w", dbPath, copyErr)
		}
		got := hex.EncodeToString(h.Sum(nil))
		if got != want {
			return nil, fmt.Errorf("%w: worlddata SHA-256 mismatch (got %s, want %s)", ErrWorldDataSchema, got, want)
		}
	}
	dsn := sqliteFileURI(dbPath, "mode=ro&immutable=1&_pragma=query_only(ON)&_pragma=trusted_schema(OFF)&_pragma=temp_store(MEMORY)")
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open immutable worlddata: %w", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)

	var ver int
	if err := db.QueryRowContext(ctx, `SELECT version FROM worlddata_meta LIMIT 1;`).Scan(&ver); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("%w: %w", ErrWorldDataSchema, err)
	}
	if ver != worldDataSchemaVersion && ver != WorldDataSchemaVersionV4 {
		_ = db.Close()
		return nil, fmt.Errorf("%w: unsupported version %d", ErrWorldDataSchema, ver)
	}
	return &WorldDataStore{dbPath: dbPath, db: db}, nil
}

// Close closes the read-only immutable connection pool.
func (w *WorldDataStore) Close() error {
	if w == nil || w.db == nil {
		return nil
	}
	return w.db.Close()
}

// Counts returns total sovereign countries and cities indexed in worlddata.sqlite.
func (w *WorldDataStore) Counts(ctx context.Context) (countries, cities int, err error) {
	err = w.db.QueryRowContext(ctx, `SELECT country_count, city_count FROM worlddata_meta LIMIT 1;`).Scan(&countries, &cities)
	return countries, cities, err
}

type countryScanner interface {
	Scan(dest ...any) error
}

func scanCountryRow(sc countryScanner) (WorldCountryRecord, error) {
	var c WorldCountryRecord
	var remitTax, civilOpt, semiConst, pubExpr, extSurr int
	if err := sc.Scan(
		&c.ISO3, &c.NameEN, &c.NameRU, &c.Region, &c.CurrencyCode, &c.CurrencySymbol, &c.BaseFX,
		&c.Population, &c.AnnualBirths, &c.GDPPerCapitaUSD, &c.PotentialGDP, &c.InitGDPGrowth,
		&c.InitInflation, &c.InitPolicyRate, &c.InitUnemployment, &c.InitStability, &c.LifeExpectancy,
		&c.IncomeGini, &c.WealthGini, &c.IncomeTaxRate, &c.CapGainsTaxRate, &c.InheritanceTaxRate,
		&c.TZOffset, &c.RegimeType, &c.Tier,
		&c.PrimaryEnrollRate, &c.SecondaryEnrollRate, &c.TertiaryEnrollRate,
		&c.ChildLabourRate, &c.IllnessRiskMult, &c.SeismicHazard, &c.CrimeRatePer100K,
		&c.TargetInflation, &c.NaturalUnemp, &c.NeutralRate, &c.WealthParetoAlpha,
		&c.InformalEmpRate, &c.LayoffEPLMult, &c.AccountOwnershipRate, &c.PovertyHeadcountRate,
		&c.StrikeDaysPer1K, &c.HousingOverburdenRate, &c.InsurancePenetration,
		&c.HomicideRatePer100K, &c.ViolentVictimizationRate, &c.PropertyVictimizationRate,
		&c.EnforcementClearanceMult, &c.CorruptionIndex, &c.RuleOfLaw, &c.UpperSecCompletionRate,
		&c.CMNNHazardMult, &c.NCDHazardMult, &c.TobaccoPrev, &c.AUDPrev, &c.TFR,
		&c.CrudeMarriageRate, &c.CrudeDivorceRate, &c.ASFRCurveJSON, &c.LifeTableQXJSON,
		&c.TaxRegime, &c.ExpatRegime, &remitTax, &c.FEIEThresholdUSD, &c.ExitTaxThresholdUSD,
		&c.EstateExemptionUSD, &c.PropCGTExemptMonths, &c.EqCGTExemptMonths, &c.ForcedHeirship,
		&civilOpt, &c.StatRetireAge, &c.PensionEmpRate, &c.PensionErRate,
		&c.PensionVestYears, &c.PensionFullYears, &c.PensionNetReplRate, &c.PensionSocialFloor,
		&c.WrapperArch, &c.WrapperKey, &c.WrapperAnnualCapUSD, &c.WrapperMatchRate, &c.WelfareTier,
		&c.HealthRegime, &c.HealthOOP, &c.PaidSickTier, &c.EducationFundingMult, &c.PrimaryLangsCSV,
		&c.EnglishTier, &c.CivicTrack, &semiConst, &c.ElectionCycleMos, &c.ExecTermLimit,
		&c.GenderLGRTier, &c.GenderMedTier, &c.MaritalProp, &c.DivorceAccess, &c.SentencingTier,
		&c.VisaCrimStrict, &c.SameSexUnionTier, &pubExpr, &c.ForeignUnionRec,
		&c.SameSexParentingTier, &c.SurrogacyRegime, &extSurr, &c.SocialAcceptanceBand,
	); err != nil {
		return WorldCountryRecord{}, err
	}
	c.RemittanceTaxed = remitTax != 0
	c.CivilWillOptOut = civilOpt != 0
	c.SemiConstMonarchy = semiConst != 0
	c.PublicExpressionRestricted = pubExpr != 0
	c.ExtraterritorialSurrBan = extSurr != 0
	return c, nil
}

// ListCountries returns all countries ordered deterministically by ISO3 ASC.
func (w *WorldDataStore) ListCountries(ctx context.Context) ([]WorldCountryRecord, error) {
	rows, err := w.db.QueryContext(ctx, `SELECT `+countrySelectColumns+` FROM countries ORDER BY iso3 ASC;`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []WorldCountryRecord
	for rows.Next() {
		c, err := scanCountryRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CountryByISO3 fetches a single country row by 3-letter ISO3 code.
func (w *WorldDataStore) CountryByISO3(ctx context.Context, iso3 string) (WorldCountryRecord, error) {
	row := w.db.QueryRowContext(ctx, `SELECT `+countrySelectColumns+` FROM countries WHERE iso3 = ?;`, strings.ToUpper(strings.TrimSpace(iso3)))
	c, err := scanCountryRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return WorldCountryRecord{}, fmt.Errorf("%w: %s", ErrWorldCountryNotFound, iso3)
	}
	return c, err
}

// ListCities returns all cities ordered deterministically by population DESC, id ASC.
func (w *WorldDataStore) ListCities(ctx context.Context, limit int) ([]WorldCityRecord, error) {
	query := `SELECT ` + citySelectColumns + ` FROM cities ORDER BY population DESC, id ASC`
	var rows *sql.Rows
	var err error
	if limit > 0 {
		rows, err = w.db.QueryContext(ctx, query+` LIMIT ?;`, limit)
	} else {
		rows, err = w.db.QueryContext(ctx, query+`;`)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanWorldCities(rows)
}

// ListCitiesByCountry returns all cities inside countryISO3 ordered by population DESC, id ASC.
func (w *WorldDataStore) ListCitiesByCountry(ctx context.Context, countryISO3 string) ([]WorldCityRecord, error) {
	rows, err := w.db.QueryContext(ctx, `SELECT `+citySelectColumns+` FROM cities WHERE country_iso3 = ? ORDER BY population DESC, id ASC;`, strings.ToUpper(strings.TrimSpace(countryISO3)))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanWorldCities(rows)
}

// SearchCities performs case-insensitive prefix/substring search across English, Russian, and ISO3 names.
func (w *WorldDataStore) SearchCities(ctx context.Context, query string, limit int) ([]WorldCityRecord, error) {
	if limit <= 0 {
		limit = 25
	}
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" {
		return w.ListCities(ctx, limit)
	}
	// Load ordered list and filter in Go using full Unicode strings.ToLower so Cyrillic case-folding is exact.
	all, err := w.ListCities(ctx, 0)
	if err != nil {
		return nil, err
	}
	out := make([]WorldCityRecord, 0, limit)
	for _, ci := range all {
		if strings.Contains(strings.ToLower(ci.NameEN), q) ||
			strings.Contains(strings.ToLower(ci.NameRU), q) ||
			strings.Contains(strings.ToLower(ci.CountryISO3), q) {
			out = append(out, ci)
			if len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}

// HistoricalSeries returns chronological OWID/Maddison points for countryISO3.
func (w *WorldDataStore) HistoricalSeries(ctx context.Context, countryISO3 string) ([]HistoricalSeriesPoint, error) {
	rows, err := w.db.QueryContext(ctx, `SELECT country_iso3, year, gdp_per_capita_usd, life_expectancy, energy_clean_share
		FROM historical_series WHERE country_iso3 = ? ORDER BY year ASC;`, strings.ToUpper(strings.TrimSpace(countryISO3)))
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

// Attributions returns open-data license attribution records embedded in worlddata.sqlite.
func (w *WorldDataStore) Attributions(ctx context.Context) ([]DataAttribution, error) {
	rows, err := w.db.QueryContext(ctx, `SELECT source_id, name, license, url, citation FROM data_attributions ORDER BY source_id ASC;`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []DataAttribution
	for rows.Next() {
		var a DataAttribution
		if err := rows.Scan(&a.SourceID, &a.Name, &a.License, &a.URL, &a.Citation); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func scanWorldCities(rows *sql.Rows) ([]WorldCityRecord, error) {
	var out []WorldCityRecord
	for rows.Next() {
		var ci WorldCityRecord
		var capInt, tsunamiInt int
		if err := rows.Scan(
			&ci.ID, &ci.CountryISO3, &ci.NameEN, &ci.NameRU, &ci.Population, &ci.Latitude, &ci.Longitude,
			&ci.TZOffset, &ci.MedianFormalWage, &ci.CostOfLivingMult, &ci.PropertyIndex, &ci.RentIndex,
			&ci.MonthlyDepthUSD, &capInt,
			&ci.SeismicAnnualProb, &ci.CycloneAnnualProb, &ci.FloodAnnualProb, &ci.DroughtHeatAnnualProb,
			&tsunamiInt, &ci.BuildingCodeResilience, &ci.Tier, &ci.SectorBonusesJSON, &ci.UnionTierOverride,
		); err != nil {
			return nil, err
		}
		ci.IsCapital = capInt != 0
		ci.CoastalTsunamiRisk = tsunamiInt != 0
		out = append(out, ci)
	}
	return out, rows.Err()
}
