# Statistical Data Sources & Open-Data Licensing

Worldline executes **100% offline** at runtime. All external real-world calibration data is ingested offline by `tools/ingest/` (v0.2) into read-only `worlddata.sqlite` or curated into versioned `packs/modern-2026/` YAML/CSV baselines.

## Authoritative Open Sources

| Domain | Source | License | Key Series / Indicators |
| :--- | :--- | :--- | :--- |
| **Macro & Demographics** (170+ countries) | World Bank Open Data API v2 (`https://api.worldbank.org/v2/`) | **CC BY 4.0** (attribution required) | `NY.GDP.MKTP.CD` (GDP), `FP.CPI.TOTL.ZG` (CPI Inflation), `SL.UEM.TOTL.ZS` (Unemployment), `SP.DYN.LE00.IN` (Life Expectancy), `SI.POV.GINI` (Gini), Population, Birth Rate, PPP Price Level Ratio |
| **Central Bank Policy Rates & Housing** (40-60+ countries) | Bank for International Settlements (`https://data.bis.org/`, `https://stats.bis.org/api/v2/data/`) | **BIS Open Data** (attribution required) | `CBPol` (Central Bank Policy Rates), `RPP / SPP` (Residential Property Prices) |
| **Multi-Century Historical Series** (1820-present) | Our World in Data (`https://ourworldindata.org/`) / Maddison Project Database (Bolt & van Zanden) | **CC BY 4.0** (OWID + Maddison attribution) | Historical GDP per capita, historical life expectancy, energy mix |
| **Cities & Spatial Topology** (1,000+ cities) | GeoNames / Natural Earth (offline dumps) | **CC BY 4.0** / **Public Domain** | City population, coordinates, ISO3 country mapping, timezones (`tz_offset`) |

## Calibration Rules

1. **Birth Weighting**: Driven by explicit `annual_births` (not raw total population) using exact `uint64` Vose Alias tables verified by chi-square goodness-of-fit tests.
2. **Wage vs. Wealth Separation**:
   - Formal city wages sample from a Log-Normal distribution anchored to city `median_formal_wage` and clamped Income Gini (`[0.20, 0.65]`).
   - Household starting wealth samples from a 3-part mixture (zero/debt mass + core Log-Normal + top-5% Pareto tail) calibrated to Wealth Gini.
3. **Real 2026 Indexing**: All YAML prices, wages, fees, and tax thresholds are authored in 2026 real base units and scaled dynamically by `country.CPI_Index / country.RedenomFactor`.
