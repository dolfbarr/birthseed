package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite" // Pure-Go SQLite driver
)

var (
	ErrWorldCountryNotFound = errors.New("storage: worlddata country not found")
	ErrWorldDataSchema      = errors.New("storage: invalid worlddata schema")
)

const worldDataSchemaVersion = 2

// WorldCountryRecord stores one calibrated sovereign economy row inside immutable worlddata.sqlite.
type WorldCountryRecord struct {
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
	SeismicHazard       float64 `json:"seismic_hazard"`
	CrimeRatePer100K    float64 `json:"crime_rate_per_100k"`
}

// WorldCityRecord stores one calibrated urban hub inside immutable worlddata.sqlite.
type WorldCityRecord struct {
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

// WriteWorldDataSQLite builds a clean, compacted, read-only-ready worlddata.sqlite file atomically.
func WriteWorldDataSQLite(
	ctx context.Context,
	dbPath string,
	countries []WorldCountryRecord,
	cities []WorldCityRecord,
	historical []HistoricalSeriesPoint,
	attributions []DataAttribution,
) error {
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

	const ddl = `
CREATE TABLE worlddata_meta (
	version INTEGER NOT NULL,
	country_count INTEGER NOT NULL,
	city_count INTEGER NOT NULL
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
	crime_rate_per_100k REAL NOT NULL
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
	is_capital INTEGER NOT NULL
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
CREATE INDEX idx_countries_region ON countries(region);
CREATE INDEX idx_cities_country ON cities(country_iso3, population DESC);
CREATE INDEX idx_cities_pop ON cities(population DESC, id ASC);
CREATE INDEX idx_cities_name_en ON cities(name_en);
CREATE INDEX idx_cities_name_ru ON cities(name_ru);
`
	if _, err := db.ExecContext(ctx, ddl); err != nil {
		cleanup()
		return fmt.Errorf("create worlddata schema: %w", err)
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

	if err := insertWorldCountries(ctx, tx, countries); err != nil {
		return err
	}
	if err := insertWorldCities(ctx, tx, cities); err != nil {
		return err
	}
	if err := insertWorldHistorical(ctx, tx, historical); err != nil {
		return err
	}
	if err := insertWorldAttributions(ctx, tx, attributions); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO worlddata_meta(version, country_count, city_count) VALUES (?,?,?);`,
		worldDataSchemaVersion, len(countries), len(cities)); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit worlddata tx: %w", err)
	}
	committed = true
	if _, err := db.ExecContext(ctx, `VACUUM;`); err != nil {
		cleanup()
		return fmt.Errorf("vacuum worlddata: %w", err)
	}
	if err := db.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close temp worlddata: %w", err)
	}
	if err := os.Rename(tmpPath, dbPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("atomic rename worlddata: %w", err)
	}
	return nil
}

func insertWorldCountries(ctx context.Context, tx *sql.Tx, countries []WorldCountryRecord) error {
	for _, c := range countries {
		if _, err := tx.ExecContext(ctx, `INSERT INTO countries(
			iso3, name_en, name_ru, region, currency_code, currency_symbol, base_fx,
			population, annual_births, gdp_per_capita_usd, potential_gdp, init_gdp_growth,
			init_inflation, init_policy_rate, init_unemployment, init_stability, life_expectancy,
			income_gini, wealth_gini, income_tax_rate, cap_gains_tax_rate, inheritance_tax_rate,
			tz_offset, regime_type, tier,
			primary_enroll_rate, secondary_enroll_rate, tertiary_enroll_rate,
			child_labour_rate, illness_risk_mult, seismic_hazard, crime_rate_per_100k
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
			c.ISO3, c.NameEN, c.NameRU, c.Region, c.CurrencyCode, c.CurrencySymbol, c.BaseFX,
			c.Population, c.AnnualBirths, c.GDPPerCapitaUSD, c.PotentialGDP, c.InitGDPGrowth,
			c.InitInflation, c.InitPolicyRate, c.InitUnemployment, c.InitStability, c.LifeExpectancy,
			c.IncomeGini, c.WealthGini, c.IncomeTaxRate, c.CapGainsTaxRate, c.InheritanceTaxRate,
			c.TZOffset, c.RegimeType, c.Tier,
			c.PrimaryEnrollRate, c.SecondaryEnrollRate, c.TertiaryEnrollRate,
			c.ChildLabourRate, c.IllnessRiskMult, c.SeismicHazard, c.CrimeRatePer100K,
		); err != nil {
			return fmt.Errorf("insert country %s: %w", c.ISO3, err)
		}
	}
	return nil
}

func insertWorldCities(ctx context.Context, tx *sql.Tx, cities []WorldCityRecord) error {
	for _, ci := range cities {
		capInt := 0
		if ci.IsCapital {
			capInt = 1
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO cities(
			id, country_iso3, name_en, name_ru, population, latitude, longitude, tz_offset,
			median_formal_wage, cost_of_living_mult, property_index, rent_index, monthly_depth_usd, is_capital
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
			ci.ID, ci.CountryISO3, ci.NameEN, ci.NameRU, ci.Population, ci.Latitude, ci.Longitude, ci.TZOffset,
			ci.MedianFormalWage, ci.CostOfLivingMult, ci.PropertyIndex, ci.RentIndex, ci.MonthlyDepthUSD, capInt,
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

// OpenWorldDataStore opens an immutable read-only worlddata.sqlite (mode=ro&immutable=1).
func OpenWorldDataStore(ctx context.Context, dbPath string) (*WorldDataStore, error) {
	if _, err := os.Stat(dbPath); err != nil {
		return nil, fmt.Errorf("stat worlddata %s: %w", dbPath, err)
	}
	dsn := fmt.Sprintf("file:%s?mode=ro&immutable=1&_pragma=temp_store(MEMORY)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open immutable worlddata: %w", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)

	var ver int
	if err := db.QueryRowContext(ctx, `SELECT version FROM worlddata_meta LIMIT 1;`).Scan(&ver); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("%w: %v", ErrWorldDataSchema, err)
	}
	if ver != worldDataSchemaVersion {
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

// ListCountries returns all countries ordered deterministically by ISO3 ASC.
func (w *WorldDataStore) ListCountries(ctx context.Context) ([]WorldCountryRecord, error) {
	rows, err := w.db.QueryContext(ctx, `SELECT
		iso3, name_en, name_ru, region, currency_code, currency_symbol, base_fx,
		population, annual_births, gdp_per_capita_usd, potential_gdp, init_gdp_growth,
		init_inflation, init_policy_rate, init_unemployment, init_stability, life_expectancy,
		income_gini, wealth_gini, income_tax_rate, cap_gains_tax_rate, inheritance_tax_rate,
		tz_offset, regime_type, tier,
		primary_enroll_rate, secondary_enroll_rate, tertiary_enroll_rate,
		child_labour_rate, illness_risk_mult, seismic_hazard, crime_rate_per_100k
		FROM countries ORDER BY iso3 ASC;`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []WorldCountryRecord
	for rows.Next() {
		var c WorldCountryRecord
		if err := rows.Scan(
			&c.ISO3, &c.NameEN, &c.NameRU, &c.Region, &c.CurrencyCode, &c.CurrencySymbol, &c.BaseFX,
			&c.Population, &c.AnnualBirths, &c.GDPPerCapitaUSD, &c.PotentialGDP, &c.InitGDPGrowth,
			&c.InitInflation, &c.InitPolicyRate, &c.InitUnemployment, &c.InitStability, &c.LifeExpectancy,
			&c.IncomeGini, &c.WealthGini, &c.IncomeTaxRate, &c.CapGainsTaxRate, &c.InheritanceTaxRate,
			&c.TZOffset, &c.RegimeType, &c.Tier,
			&c.PrimaryEnrollRate, &c.SecondaryEnrollRate, &c.TertiaryEnrollRate,
			&c.ChildLabourRate, &c.IllnessRiskMult, &c.SeismicHazard, &c.CrimeRatePer100K,
		); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CountryByISO3 fetches a single country row by 3-letter ISO3 code.
func (w *WorldDataStore) CountryByISO3(ctx context.Context, iso3 string) (WorldCountryRecord, error) {
	var c WorldCountryRecord
	err := w.db.QueryRowContext(ctx, `SELECT
		iso3, name_en, name_ru, region, currency_code, currency_symbol, base_fx,
		population, annual_births, gdp_per_capita_usd, potential_gdp, init_gdp_growth,
		init_inflation, init_policy_rate, init_unemployment, init_stability, life_expectancy,
		income_gini, wealth_gini, income_tax_rate, cap_gains_tax_rate, inheritance_tax_rate,
		tz_offset, regime_type, tier,
		primary_enroll_rate, secondary_enroll_rate, tertiary_enroll_rate,
		child_labour_rate, illness_risk_mult, seismic_hazard, crime_rate_per_100k
		FROM countries WHERE iso3 = ?;`, strings.ToUpper(strings.TrimSpace(iso3)),
	).Scan(
		&c.ISO3, &c.NameEN, &c.NameRU, &c.Region, &c.CurrencyCode, &c.CurrencySymbol, &c.BaseFX,
		&c.Population, &c.AnnualBirths, &c.GDPPerCapitaUSD, &c.PotentialGDP, &c.InitGDPGrowth,
		&c.InitInflation, &c.InitPolicyRate, &c.InitUnemployment, &c.InitStability, &c.LifeExpectancy,
		&c.IncomeGini, &c.WealthGini, &c.IncomeTaxRate, &c.CapGainsTaxRate, &c.InheritanceTaxRate,
		&c.TZOffset, &c.RegimeType, &c.Tier,
		&c.PrimaryEnrollRate, &c.SecondaryEnrollRate, &c.TertiaryEnrollRate,
		&c.ChildLabourRate, &c.IllnessRiskMult, &c.SeismicHazard, &c.CrimeRatePer100K,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return WorldCountryRecord{}, fmt.Errorf("%w: %s", ErrWorldCountryNotFound, iso3)
	}
	return c, err
}

// ListCities returns all cities ordered deterministically by population DESC, id ASC.
func (w *WorldDataStore) ListCities(ctx context.Context, limit int) ([]WorldCityRecord, error) {
	query := `SELECT id, country_iso3, name_en, name_ru, population, latitude, longitude, tz_offset,
		median_formal_wage, cost_of_living_mult, property_index, rent_index, monthly_depth_usd, is_capital
		FROM cities ORDER BY population DESC, id ASC`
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
	rows, err := w.db.QueryContext(ctx, `SELECT id, country_iso3, name_en, name_ru, population, latitude, longitude, tz_offset,
		median_formal_wage, cost_of_living_mult, property_index, rent_index, monthly_depth_usd, is_capital
		FROM cities WHERE country_iso3 = ? ORDER BY population DESC, id ASC;`, strings.ToUpper(strings.TrimSpace(countryISO3)))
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
		var capInt int
		if err := rows.Scan(
			&ci.ID, &ci.CountryISO3, &ci.NameEN, &ci.NameRU, &ci.Population, &ci.Latitude, &ci.Longitude,
			&ci.TZOffset, &ci.MedianFormalWage, &ci.CostOfLivingMult, &ci.PropertyIndex, &ci.RentIndex,
			&ci.MonthlyDepthUSD, &capInt,
		); err != nil {
			return nil, err
		}
		ci.IsCapital = capInt != 0
		out = append(out, ci)
	}
	return out, rows.Err()
}
