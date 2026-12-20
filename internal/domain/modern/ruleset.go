package modern

import (
	"strings"

	"birthseed/internal/kernel"
)

// RulesetValidationBounds defines era/scenario-aware validation ranges checked by packcheck.
type RulesetValidationBounds struct {
	LifeExpectancyMin float64 `yaml:"life_expectancy_min,omitempty" json:"life_expectancy_min,omitempty"`
	LifeExpectancyMax float64 `yaml:"life_expectancy_max,omitempty" json:"life_expectancy_max,omitempty"`
	IncomeGiniMin     float64 `yaml:"income_gini_min,omitempty" json:"income_gini_min,omitempty"`
	IncomeGiniMax     float64 `yaml:"income_gini_max,omitempty" json:"income_gini_max,omitempty"`
	WealthGiniMin     float64 `yaml:"wealth_gini_min,omitempty" json:"wealth_gini_min,omitempty"`
	WealthGiniMax     float64 `yaml:"wealth_gini_max,omitempty" json:"wealth_gini_max,omitempty"`
}

// BenchmarkMarketDef defines an era/scenario global benchmark asset (e.g. WRLD/US500/XAU or 1920s Gold/Consols).
type BenchmarkMarketDef struct {
	DefID       string  `yaml:"def_id" json:"def_id"`
	Ticker      string  `yaml:"ticker" json:"ticker"`
	NameKey     string  `yaml:"name_key" json:"name_key"`
	SectorID    string  `yaml:"sector_id" json:"sector_id"`
	AssetClass  string  `yaml:"asset_class" json:"asset_class"`
	InitialPx   int64   `yaml:"initial_px" json:"initial_px"`
	BaseReturn  float64 `yaml:"base_return" json:"base_return"`
	Vol         float64 `yaml:"vol" json:"vol"`
	DivYield    float64 `yaml:"div_yield" json:"div_yield"`
	Liquidity   int64   `yaml:"liquidity" json:"liquidity"`
	Beta        float64 `yaml:"beta" json:"beta"`
	CrisisHedge bool    `yaml:"crisis_hedge,omitempty" json:"crisis_hedge,omitempty"`
}

// DisplayCurrencyDef configures a display currency choice for the UI and wire bridge.
type DisplayCurrencyDef struct {
	Code    string            `yaml:"code" json:"code"`
	Ccy     kernel.ResourceID `yaml:"ccy" json:"ccy"`
	Symbol  string            `yaml:"symbol" json:"symbol"`
	LabelEN string            `yaml:"label_en" json:"label_en"`
	LabelRU string            `yaml:"label_ru" json:"label_ru"`
}

// OffshoreJurisdictionDef configures an offshore banking hub in a scenario ruleset.
type OffshoreJurisdictionDef struct {
	ISO3             string `yaml:"iso3" json:"iso3"`
	MinDepositMinor  int64  `yaml:"min_deposit_minor,omitempty" json:"min_deposit_minor,omitempty"`
	CRSReportingTier string `yaml:"crs_reporting_tier,omitempty" json:"crs_reporting_tier,omitempty"`
}

// CitizenshipTaxRule configures citizenship-based extraterritorial taxation (e.g. USA FEIE/FTC).
type CitizenshipTaxRule struct {
	FEIEThresholdMinor int64 `yaml:"feie_threshold_minor,omitempty" json:"feie_threshold_minor,omitempty"`
}

// WorldRuleset encapsulates era/scenario macro, policy, market, and validation rules so
// historical (e.g. 1920s GBP) and sci-fi (e.g. 2240 Sol Credits) packs run cleanly on the
// universal kernel with zero modern-2026 leakage.
type WorldRuleset struct {
	ID                    string                        `yaml:"id" json:"id"`
	InheritModern2026     bool                          `yaml:"inherit_modern_2026,omitempty" json:"inherit_modern_2026,omitempty"`
	BaseEpochYear         int                           `yaml:"base_epoch_year,omitempty" json:"base_epoch_year,omitempty"`
	ReserveCurrency       kernel.ResourceID             `yaml:"reserve_currency,omitempty" json:"reserve_currency,omitempty"`
	ReserveAnchorISO3     string                        `yaml:"reserve_anchor_iso3,omitempty" json:"reserve_anchor_iso3,omitempty"`
	DefaultFallbackISO3   string                        `yaml:"default_fallback_iso3,omitempty" json:"default_fallback_iso3,omitempty"`
	ReserveBaselineInf    float64                       `yaml:"reserve_baseline_inflation,omitempty" json:"reserve_baseline_inflation,omitempty"`
	ReserveBaselineRate   float64                       `yaml:"reserve_baseline_rate,omitempty" json:"reserve_baseline_rate,omitempty"`
	PPPWageAnchorMinor    float64                       `yaml:"ppp_wage_anchor_minor,omitempty" json:"ppp_wage_anchor_minor,omitempty"`
	AngelMinNetWorth      kernel.Amount                 `yaml:"angel_min_net_worth,omitempty" json:"angel_min_net_worth,omitempty"`
	LPMinNetWorth         kernel.Amount                 `yaml:"lp_min_net_worth,omitempty" json:"lp_min_net_worth,omitempty"`
	ValidRegions          []string                      `yaml:"valid_regions,omitempty" json:"valid_regions,omitempty"`
	ValidationBounds      RulesetValidationBounds       `yaml:"validation_bounds,omitempty" json:"validation_bounds,omitempty"`
	BenchmarkMarkets      []BenchmarkMarketDef          `yaml:"benchmark_markets,omitempty" json:"benchmark_markets,omitempty"`
	TechWaves             []TechWaveRecord              `yaml:"tech_waves,omitempty" json:"tech_waves,omitempty"`
	DisplayCurrencies     []DisplayCurrencyDef          `yaml:"display_currencies,omitempty" json:"display_currencies,omitempty"`
	OffshoreJurisdictions []OffshoreJurisdictionDef     `yaml:"offshore_jurisdictions,omitempty" json:"offshore_jurisdictions,omitempty"`
	EnergyExporters       map[string]bool               `yaml:"energy_exporters,omitempty" json:"energy_exporters,omitempty"`
	TradeWarPoles         []string                      `yaml:"trade_war_poles,omitempty" json:"trade_war_poles,omitempty"`
	SanctionedHardBan     map[string]bool               `yaml:"sanctioned_hard_ban,omitempty" json:"sanctioned_hard_ban,omitempty"`
	CitizenshipTaxStates  map[string]CitizenshipTaxRule `yaml:"citizenship_tax_states,omitempty" json:"citizenship_tax_states,omitempty"`
}

var defaultModern2026Ruleset = &WorldRuleset{
	ID:                  "modern-2026",
	InheritModern2026:   true,
	BaseEpochYear:       2026,
	ReserveCurrency:     kernel.ReserveCurrency,
	ReserveAnchorISO3:   "USA",
	DefaultFallbackISO3: "USA",
	ReserveBaselineInf:  0.025,
	ReserveBaselineRate: 0.04,
	PPPWageAnchorMinor:  600_000.0,
	AngelMinNetWorth:    AngelMinNetWorthUSD,
	LPMinNetWorth:       LPMinNetWorthUSD,
	ValidRegions: []string{
		"north_america", "europe", "east_asia",
		"south_southeast_asia", "mena", "sub_saharan_africa",
		"latin_america_oceania",
	},
	ValidationBounds: RulesetValidationBounds{
		LifeExpectancyMin: 40,
		LifeExpectancyMax: 100,
		IncomeGiniMin:     0.20,
		IncomeGiniMax:     0.70,
		WealthGiniMin:     0.40,
		WealthGiniMax:     0.95,
	},
	TradeWarPoles:     []string{"USA", "CHN"},
	SanctionedHardBan: map[string]bool{"PRK": true},
}

// DefaultModern2026Ruleset returns the canonical modern-2026 ruleset singleton.
func DefaultModern2026Ruleset() *WorldRuleset {
	return defaultModern2026Ruleset
}

// ActiveRuleset resolves the active WorldRuleset from cat if it implements kernel.RulesetProvider,
// falling back to DefaultModern2026Ruleset() when nil or unset.
func ActiveRuleset(cat kernel.WorldCatalog) *WorldRuleset {
	if cat != nil {
		if rp, ok := cat.(kernel.RulesetProvider); ok {
			if rs, okRS := rp.Ruleset().(*WorldRuleset); okRS && rs != nil {
				return rs
			}
		}
	}
	return defaultModern2026Ruleset
}

// EffectiveValidationBounds returns validation bounds with safe defaults filled in.
func (rs *WorldRuleset) EffectiveValidationBounds() RulesetValidationBounds {
	b := defaultModern2026Ruleset.ValidationBounds
	if rs == nil {
		return b
	}
	if rs.ValidationBounds.LifeExpectancyMin > 0 {
		b.LifeExpectancyMin = rs.ValidationBounds.LifeExpectancyMin
	}
	if rs.ValidationBounds.LifeExpectancyMax > 0 {
		b.LifeExpectancyMax = rs.ValidationBounds.LifeExpectancyMax
	}
	if rs.ValidationBounds.IncomeGiniMin > 0 {
		b.IncomeGiniMin = rs.ValidationBounds.IncomeGiniMin
	}
	if rs.ValidationBounds.IncomeGiniMax > 0 {
		b.IncomeGiniMax = rs.ValidationBounds.IncomeGiniMax
	}
	if rs.ValidationBounds.WealthGiniMin > 0 {
		b.WealthGiniMin = rs.ValidationBounds.WealthGiniMin
	}
	if rs.ValidationBounds.WealthGiniMax > 0 {
		b.WealthGiniMax = rs.ValidationBounds.WealthGiniMax
	}
	return b
}

// EffectiveReserveBaseline returns baseline reserve inflation and policy rate.
func (rs *WorldRuleset) EffectiveReserveBaseline() (inf, rate float64) {
	inf = 0.025
	rate = 0.04
	if rs == nil {
		return inf, rate
	}
	if rs.ReserveBaselineInf > 0 {
		inf = rs.ReserveBaselineInf
	}
	if rs.ReserveBaselineRate > 0 {
		rate = rs.ReserveBaselineRate
	}
	return inf, rate
}

// EffectivePPPWageAnchor returns the PPP reference monthly wage in reserve minor units.
func (rs *WorldRuleset) EffectivePPPWageAnchor() float64 {
	if rs != nil && rs.PPPWageAnchorMinor > 0 {
		return rs.PPPWageAnchorMinor
	}
	return 600_000.0
}

// IsCanonicalPoolDefID reports whether defID matches either "core:pool:<suffix>" or legacy "modern:pool:<suffix>".
func IsCanonicalPoolDefID(defID, suffix string) bool {
	return defID == "modern:pool:"+suffix || defID == "core:pool:"+suffix
}

// IsValidRegion reports whether region is valid under rs (falling back to modern-2026 Earth regions if unset).
func (rs *WorldRuleset) IsValidRegion(region string) bool {
	list := defaultModern2026Ruleset.ValidRegions
	if rs != nil && len(rs.ValidRegions) > 0 {
		list = rs.ValidRegions
	}
	r := strings.TrimSpace(region)
	for _, cand := range list {
		if cand == r {
			return true
		}
	}
	return false
}
