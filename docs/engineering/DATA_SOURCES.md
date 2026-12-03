# Statistical Data Sources & Open-Data Licensing

Worldline executes **100% offline** at runtime. All external real-world calibration data is ingested offline by `tools/ingest/` into read-only `worlddata.sqlite` or curated into versioned `packs/modern-2026/` YAML/CSV baselines and audited via `make balance` (`tools/balance/`).

## Authoritative Open Sources

| Domain | Source | License | Key Series / Indicators | Target Version |
| :--- | :--- | :--- | :--- | :---: |
| **Macro & Demographics** (170+ countries) | World Bank Open Data API v2 (`https://api.worldbank.org/v2/`) | **CC BY 4.0** (attribution required) | `NY.GDP.MKTP.CD` (GDP), `FP.CPI.TOTL.ZG` (CPI Inflation), `SL.UEM.TOTL.ZS` (Unemployment), `SP.DYN.LE00.IN` (Life Expectancy), `SI.POV.GINI` (Gini), Birth Rate, PPP Price Level Ratio | `v0.2` (Active) |
| **Central Bank Policy Rates & Housing** (40–60+ countries) | Bank for International Settlements (`https://stats.bis.org/api/v2/data/`) | **BIS Open Data** (attribution required) | `CBPol` (Central Bank Policy Rates), `RPP / SPP` (Residential Property Prices) | `v0.2` (Active) |
| **Multi-Century Historical Series** (1820–present) | Our World in Data (`https://ourworldindata.org/`) / Maddison Project Database | **CC BY 4.0** (OWID + Maddison attribution) | Historical GDP per capita, historical life expectancy, energy mix | `v0.2` (Active) |
| **Cities & Spatial Topology** (1,000+ cities) | GeoNames / Natural Earth (offline dumps) | **CC BY 4.0** / **Public Domain** | City population, coordinates, ISO3 country mapping, timezones (`tz_offset`) | `v0.2` (Active) |
| **Occupation Wages & Salary Ceilings** | ILOSTAT (`COND` / `ILOSDG` bulk & SDMX, `https://ilostat.ilo.org/data/bulk/`) & U.S. BLS OEWS (`https://www.bls.gov/oes/`) | **CC BY 4.0** (ILO) / **Public Domain** (BLS) | `SDG_0851_SEX_OCU_NB_A` earnings by ISCO-08 occupation, BLS 10th/25th/50th/75th/90th percentile wage bands per career ladder | `v0.4c` / `v0.6b` |
| **Education Attainment, Speeds & Aptitude Dispersion** | UNESCO UIS Public API (`https://uis.unesco.org/`) & OECD PISA | **CC BY 4.0** (UNESCO/OECD attribution) | ISCED 1–8 enrollment, graduation/completion probabilities, tertiary admission rates, PISA score dispersion (`mean/SD`) for calibrating birth learning-rate spread | `v0.4c` / `v0.5` / `v0.6a` |
| **Mortality Causes & Disease Morbidity** | WHO Global Health Observatory OData API (`https://ghoapi.azureedge.net/api`) | **CC BY 4.0** (WHO attribution, no endorsement) | `WHOSIS_000001` life expectancy, Global Health Estimates cause-of-death shares (cardiovascular, communicable, NCDs, injuries), age-stratified morbidity incidence | `v0.4c` / `v0.7c` |
| **Natural Disasters & Hazard Zones** | USGS Earthquake Hazards FDSN API (`https://earthquake.usgs.gov/`) & NOAA NCEI Historical Tsunami Database (`https://www.ngdc.noaa.gov/hazard/`) | **Public Domain** (U.S. Government Work) | Historical regional seismic frequency (`M >= 6.0`), coastal tsunami run-up zones, regional hazard multipliers per city | `v0.4c` / `v0.8b` |
| **Crime, Justice & Incarceration Rates** | UNODC Open Data (`https://dataunodc.un.org/`) | **UN Open Access / Attribution Terms** | National crime incidence rates, conviction/custody duration distributions for calibrating detection risk and sentencing | `v0.4c` / `v0.8a` |
| **Child Labour & Regional Social Stressors** | ILOSTAT Child Labour Microdata & Indicators (`https://ilostat.ilo.org/`) | **CC BY 4.0** (ILO attribution) | Regional child labour prevalence by age group and household poverty decile (calibrating distressed-household childhood events) | `v0.4c` / `v0.8b` |

## Calibration Rules

1. **Birth Weighting**: Driven by explicit `annual_births` (not raw total population) using exact `uint64` Vose Alias tables verified by chi-square goodness-of-fit tests.
2. **Wage vs. Wealth Separation**:
   - Formal city wages sample from a Log-Normal distribution anchored to city `median_formal_wage` and clamped Income Gini (`[0.20, 0.65]`).
   - Household starting wealth samples from a 3-part mixture (zero/debt mass + core Log-Normal + top-5% Pareto tail) calibrated to Wealth Gini.
3. **Empirical Career Ceilings & Raise Decay (`v0.4c` / `v0.6b`)**:
   - Occupation multipliers (`Entry` through `Executive`) anchor to ILOSTAT/BLS 10th-to-90th percentile wage ratios rather than arbitrary constants.
   - Annual merit raises decay smoothly by seniority rung (e.g., `+6–8%` early career -> `+2–3%` senior/executive) to eliminate unrealistic exponential 30-year salary blowups.
4. **Empirical Education Speeds & Soft-Cap Dispersion (`v0.4c` / `v0.5`)**:
   - Hidden `INT` / learning-speed dispersion is calibrated against normalized international assessment variance (OECD PISA SD) and UNESCO tertiary graduation rates so reaching `Education 100` reflects rare elite mastery rather than a guaranteed Age-10 cap.
5. **Real 2026 Indexing**: All YAML prices, wages, fees, and tax thresholds are authored in 2026 real base units and scaled dynamically by `country.CPI_Index / country.RedenomFactor`.
6. **Zero Runtime Network Calls**: All ingested external datasets compile offline into immutable `worlddata.sqlite` or versioned YAML packs with attribution metadata persisted in the database header table.
