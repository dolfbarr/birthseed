package modern

import (
	"fmt"

	"worldline/internal/kernel"
)

// Component IDs for strongly typed domain payloads stored in Entity.Components.
const (
	CompCountry  = "modern:country"
	CompCity     = "modern:city"
	CompMarket   = "modern:market"
	CompFirm     = "modern:firm"
	CompPerson   = "modern:person"
	CompProperty = "modern:property"
	CompBond     = "modern:bond"
)

// CountryComponent stores macro-level parameters for a KindCountry entity.
type CountryComponent struct {
	ISO3               string            `json:"iso3"`
	Currency           kernel.ResourceID `json:"currency"`
	PotentialGDP       float64           `json:"potential_gdp"`
	TargetInflation    float64           `json:"target_inflation"`
	NaturalUnemp       float64           `json:"natural_unemp"`
	NeutralRate        float64           `json:"neutral_rate"`
	CPIIndex           float64           `json:"cpi_index"` // 1.0 in 2026 base; scales real YAML constants
	IncomeTaxRate      float64           `json:"income_tax_rate"`
	CapGainsTaxRate    float64           `json:"cap_gains_tax_rate"`
	InheritanceTaxRate float64           `json:"inheritance_tax_rate"`
	ExitTaxThreshold   kernel.Amount     `json:"exit_tax_threshold"` // 2026 real USD minor units
	LifeExpectancy     float64           `json:"life_expectancy"`
	IncomeGini         float64           `json:"income_gini"`
	WealthGini         float64           `json:"wealth_gini"`
	AnnualBirths       int64             `json:"annual_births"`
	TZOffset           int               `json:"tz_offset"`
	CentralBankID      kernel.EntityID   `json:"central_bank_id"`
	TreasuryID         kernel.EntityID   `json:"treasury_id"`
	HouseholdPoolID    kernel.EntityID   `json:"household_pool_id"`
}

// CityComponent stores local urban market parameters for a KindCity entity.
type CityComponent struct {
	CountryID        kernel.EntityID    `json:"country_id"`
	Population       int64              `json:"population"`
	CostOfLivingMult float64            `json:"cost_of_living_mult"`
	MedianFormalWage kernel.Amount      `json:"median_formal_wage"` // 2026 real monthly minor units in country ccy
	PropertyIndex    float64            `json:"property_index"`
	RentIndex        float64            `json:"rent_index"`
	MonthlyDepthUSD  kernel.Amount      `json:"monthly_depth_usd"`
	SectorBonuses    map[string]float64 `json:"sector_bonuses,omitempty"`
}

// MarketComponent stores sector equity pricing, flow slippage state, and 24-tick price history.
type MarketComponent struct {
	SectorID             string            `json:"sector_id"`
	CountryID            kernel.EntityID   `json:"country_id"`
	Currency             kernel.ResourceID `json:"currency"`
	Price                kernel.Amount     `json:"price"`
	PrevPrice            kernel.Amount     `json:"prev_price"`
	QuarterlyDividend    kernel.Amount     `json:"quarterly_dividend"`
	MarketDepthUSD       kernel.Amount     `json:"market_depth_usd"`
	TickSignedFlowUSD    kernel.Amount     `json:"tick_signed_flow_usd"`
	History              []kernel.Amount   `json:"history,omitempty"` // up to 24 ticks
	RateSensitivity      float64           `json:"rate_sensitivity"`
	InflationPassthrough float64           `json:"inflation_passthrough"`
	Beta                 float64           `json:"beta"`
	LastDividendTick     kernel.Tick       `json:"last_dividend_tick"`
}

// FirmComponent stores state for autonomous AI firms and player-owned companies.
type FirmComponent struct {
	CityID         kernel.EntityID   `json:"city_id"`
	SectorID       string            `json:"sector_id"`
	Currency       kernel.ResourceID `json:"currency"`
	Headcount      int               `json:"headcount"`
	DistressStreak int               `json:"distress_streak"`
	MonthlyRevenue kernel.Amount     `json:"monthly_revenue"`
	MonthlyPayroll kernel.Amount     `json:"monthly_payroll"`
	TrailingEBITDA []kernel.Amount   `json:"trailing_ebitda,omitempty"` // up to 24 ticks
	PlayerOwned    bool              `json:"player_owned,omitempty"`
	HasGM          bool              `json:"has_gm,omitempty"`
}

// PersonComponent stores lifecycle, residency, tax, bandwidth, and mode state for a KindPerson entity.
type PersonComponent struct {
	BirthTick             kernel.Tick     `json:"birth_tick"`
	AgeYears              int             `json:"age_years"`
	ResidenceCountryID    kernel.EntityID `json:"residence_country_id"`
	ResidenceCityID       kernel.EntityID `json:"residence_city_id"`
	ResidencyMonths       int             `json:"residency_months"`
	TaxResidencyCountryID kernel.EntityID `json:"tax_residency_country_id"`
	LifestyleTier         string          `json:"lifestyle_tier"` // "frugal", "modest", "comfortable", "luxury"
	BandwidthUsed         int             `json:"bandwidth_used"`
	BankruptUntilTick     kernel.Tick     `json:"bankrupt_until_tick"`
	MortgageLockUntilTick kernel.Tick     `json:"mortgage_lock_until_tick"`
	Mode                  string          `json:"mode"` // "random_birth", "custom_sandbox"
	IsPeer                bool            `json:"is_peer,omitempty"`
	Traits                []string        `json:"traits,omitempty"`
}

// PropertyComponent stores owned real estate state with occupancy lock and vacancy tracking.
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
}

// BondHoldingComponent represents sovereign bond / money-market deposits yielding local policy_rate.
type BondHoldingComponent struct {
	CountryID kernel.EntityID   `json:"country_id"`
	Currency  kernel.ResourceID `json:"currency"`
	Principal kernel.Amount     `json:"principal"`
	YieldRate float64           `json:"yield_rate"`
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
		{CompProperty, func() error { return kernel.RegisterComponent[PropertyComponent](reg, CompProperty, 1, nil) }},
		{CompBond, func() error { return kernel.RegisterComponent[BondHoldingComponent](reg, CompBond, 1, nil) }},
	}
	for _, r := range registrations {
		if err := r.fn(); err != nil {
			return fmt.Errorf("register %s: %w", r.id, err)
		}
	}
	return nil
}
