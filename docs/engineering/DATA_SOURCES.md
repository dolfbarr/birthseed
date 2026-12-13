# Statistical Data Sources & Open-Data Licensing

Worldline executes **100% offline** at runtime. All external real-world calibration data is ingested offline by `tools/ingest/` into read-only `worlddata.sqlite` or curated into versioned `packs/modern-2026/` YAML/CSV baselines and audited via `make balance` (`tools/balance/`).

## Authoritative Open Sources

| Domain | Source | License | Key Series / Indicators | Target Version |
| :--- | :--- | :--- | :--- | :---: |
| **Macro & Demographics** (186 countries) | World Bank Open Data API v2 (`https://api.worldbank.org/v2/`) & UN WPP 2024 | **CC BY 4.0** (attribution required) | `NY.GDP.MKTP.CD` (GDP), `FP.CPI.TOTL.ZG` (CPI Inflation), `SL.UEM.TOTL.ZS` (Unemployment), `SP.DYN.LE00.IN` (Life Expectancy), `SI.POV.GINI` (Gini), Birth Rate, PPP Price Level Ratio | `v0.2.0` / `v0.19.0` |
| **Central Bank Policy Rates & Housing** (40–60+ countries) | Bank for International Settlements (`https://data.bis.org/`) | **BIS Open Data Terms** | `WS_CBPOL` (Central Bank Policy Rates), `WS_SPP` (Residential Property Prices) | `v0.2.0` / `v0.19.0` |
| **Multi-Century Historical Series** (1820–present) | Our World in Data (`https://ourworldindata.org/`) / Maddison Project Database | **CC BY 4.0** (OWID + Maddison attribution) | Historical GDP per capita, historical life expectancy, energy mix | `v0.2.0` (Active) |
| **Cities & Spatial Topology** (1,116 cities across 186 countries) | GeoNames (`cities15000`) & Natural Earth (offline dumps) | **CC BY 4.0** / **Public Domain** | Authentic EN/RU city names (`v0.19.5`), population, WGS84 coordinates, ISO3 country mapping, timezones (`tz_offset`) | `v0.2.0` / `v0.19.5` |
| **Occupation Wages & Salary Ceilings** | ILOSTAT (`COND` / `ILOSDG` bulk & SDMX, `https://ilostat.ilo.org/data/bulk/`) & U.S. BLS OEWS (`https://www.bls.gov/oes/`) | **CC BY 4.0** (ILO) / **Public Domain** (BLS) | `SDG_0851_SEX_OCU_NB_A` earnings by ISCO-08 occupation, informal employment rates, BLS 10th/50th/90th percentile wage bands | `v0.4.0` / `v0.19.0` |
| **Education Attainment, Speeds & Aptitude Dispersion** | UNESCO UIS Public API (`https://uis.unesco.org/`) & OECD PISA | **CC BY 4.0** (UNESCO/OECD attribution) | ISCED 1–8 enrollment, upper-secondary completion, tertiary admission rates, PISA score dispersion (`mean/SD`) | `v0.4.0`–`v0.6.0` |
| **Natural Disasters & Multi-Hazard Exposure** | USGS Earthquake Hazards (`https://earthquake.usgs.gov/`), NOAA IBTrACS / NCEI Tsunami, GDACS (`https://www.gdacs.org/`), WRI Aqueduct Floods (`https://www.wri.org/aqueduct`) | **Public Domain** / **CC BY 4.0** | City-level seismic frequency (`M >= 5.5`), tropical cyclone tracks, fluvial/pluvial/coastal flood return periods, tsunami zones | `v0.8.0` / `v0.19.0` |
| **Mortality Causes & Disease Morbidity** | WHO Global Health Observatory OData API (`https://ghoapi.azureedge.net/api`) & WHO GISAH | **CC BY 4.0** (WHO attribution, no endorsement) | Life tables, Global Health Estimates CMNN vs NCD morbidity/mortality causes, tobacco & alcohol (GISAH) prevalence | `v0.7.0` / `v0.19.0` |
| **Crime, Justice & Incarceration Rates** | UNODC Open Data (`https://dataunodc.un.org/`) & World Bank WGI | **UN Open Access** / **CC BY 4.0** | National homicide & victimization rates, custody sentencing priors, Rule of Law governance indicators | `v0.8.0` / `v0.19.0` |
| **Public Policy, Tax, Pensions & Financial Inclusion** | OECD SDMX (`https://sdmx.oecd.org/`), TI CPI (`https://www.transparency.org/en/cpi`), World Bank Global Findex (`https://www.worldbank.org/en/publication/globalfindex`), ILO WSPR | **CC BY 4.0** | OECD Taxing Wages / Pensions / SOCX / EPL, Corruption Perceptions Index (`CPI 0..100`), Global Findex account ownership, social protection floors | `v0.19.0`–`v0.19.2` |
| **Identity Law & Comparative Beliefs** | ILGA World (`https://ilga.org/`), Equaldex (`https://www.equaldex.com/`), Pew GRL, WVS Wave 7 | **CC BY 4.0** / **CC BY-NC 4.0** / Research Attribution | 186-country marriage/union/ART/legal-gender matrices, comparative religious & social-norms baselines | `v0.19.0`–`v0.19.2` |
| **Child Labour & Regional Social Stressors** | ILOSTAT Child Labour Microdata & Indicators (`https://ilostat.ilo.org/`) | **CC BY 4.0** (ILO attribution) | Regional child labour prevalence by age group and household poverty decile (calibrating distressed-household childhood events) | `v0.8.0` / `v0.19.0` |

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
