# Worldline `v0.19.0` Technical Design Specification: `worlddata.sqlite` Schema v3 ETL, Zero-Drift Sync Guard & City Hazard Readiness

- **Status:** Shipped (`v0.19.0`) — Empirically Grounded & License-Audited
- **Target Releases:** `v0.19.0` (Schema v3 ETL + `packcheck` Zero-Drift Guard), `v0.19.1` (Empirical Calibration CI Gate), `v0.19.2` (186-Country I18n Tables), `v0.21.0` (City Multi-Hazard Events & Schema v3 Disasters, promoted in `PRE_V100`)
- **Scope:** `internal/storage/`, `tools/ingest/`, `packs/`, `internal/domain/modern/`, `internal/sim/`

---

## 1. Current `v2` Schema & Verified ETL Defects

### 1.1 Existing `v2` Baseline (`internal/storage/worlddata.go`, `fullearth.go`, `tools/ingest/`)
- **DDL (`worldDataSchemaVersion = 2`, `worlddata.go:20, 128-204`):**
  1. `worlddata_meta(version, country_count, city_count)`
  2. `countries` (32 cols): `iso3 PK, name_en, name_ru, region, currency_code, currency_symbol, base_fx, population, annual_births, gdp_per_capita_usd, potential_gdp, init_gdp_growth, init_inflation, init_policy_rate, init_unemployment, init_stability, life_expectancy, income_gini, wealth_gini, income_tax_rate, cap_gains_tax_rate, inheritance_tax_rate, tz_offset, regime_type, tier, primary_enroll_rate, secondary_enroll_rate, tertiary_enroll_rate, child_labour_rate, illness_risk_mult, seismic_hazard, crime_rate_per_100k`
  3. `cities` (14 cols): `id PK, country_iso3 FK, name_en, name_ru, population, latitude, longitude, tz_offset, median_formal_wage, cost_of_living_mult, property_index, rent_index, monthly_depth_usd, is_capital`
  4. `historical_series` (5 cols): `(country_iso3 FK, year) PK, gdp_per_capita_usd, life_expectancy, energy_clean_share`
  5. `data_attributions` (5 cols): `source_id PK, name, license, url, citation` (`10` default entries in `fullearth.go:27-100`).
- **Runtime Loading Gap:** `packs/embed.go:7-8` embeds YAML packs only; `cmd/worldline` and `internal/sim/bootstrap.go:361` call `InitSimLODDefault()` -> `storage.DefaultFullEarthDataset()` in Go memory (`worlddata.sqlite` is only built via `make ingest` / `tools/ingest` and opened in `worlddata_test.go` / `simlod_test.go`).

### 1.2 Verified Structural & Empirical Defects in `v2`
1. **Broken Country-Level `seismic_hazard` (`fullearth.go:380-414`):** `switch c.Region` assigns flat `0.45` to ALL of `east_asia`, `south_southeast_asia`, and `latin_america_oceania` (`KOR=0.45`, `VNM=0.45`, `BRA=0.45`, currently hardcoded in `worlddata_test.go:239-247`) and assigns `USA=0.35` identically to NYC, Austin, Miami, and San Francisco while omitting floods, cyclones, and heatwaves/droughts.
2. **GDP-Only Crime Regression (`fullearth.go:390`):** overstates Asian homicide by `10x–36x` (`IDN 14.4` vs `0.4`, `CHN 12.2` vs `0.5`, `KOR 9.0` vs `0.6`, `VNM 14.4` vs `1.5`, `IND 15.6` vs `2.8`, `EGY 14.6` vs `1.3`), understates Africa/LatAm by `~2x` (`ZAF 16.9` vs `33–39`, `BRA 14.4` vs `19.3–20.1`, `MEX 12.7` vs `24.9–25.9`), and conflates lethal homicide with violent/property victimization (`BJS NCVS`).
3. **Log-GDP Education Regression (`fullearth.go:373-375`):** understates primary schooling by `10–25 pp` across middle-income Asia/MENA/LatAm (`IND 68.9%`, `EGY 71.1%`, `IDN 75.3%`, `VNM 74.5%`, `BRA 83.3%`), overstates SSA tertiary (`ZAF 44.8%` vs `23.5%`, `KEN 28.5%` vs `10–15%`), and omits upper-secondary dropout.
4. **Log-GDP Child Labour Regression & Proxy Misuse (`fullearth.go:376`, `opportunities/system.go:431`):** predicts `IND 22.3%`, `VNM 18.7%`, `IDN 18.2%`, `CHN 11.6%` vs ILO/UNICEF 2024 Asia-Pacific `3%`; `opportunities/system.go:431` uses `ChildLabourRate` as an adult `micro_venture` probability proxy instead of `informal_emp_rate`.
5. **Fabricated PIT / Inheritance Taxes (`fullearth.go:159-161`):** synthesizes `InheritanceTaxRate = cgt * 0.5`, inventing phantom estate taxes across `61+` zero-estate-tax sovereigns (`SWE`, `NOR`, `AUT`, `AUS`, `CAN`, `RUS`, `SGP`, `NGA`, GCC).
6. **Spatial & `tools/ingest` Defects:**
   - `iso2ToISO3` (`tools/ingest/parsers.go:286-296`) covers only `54` of `186` ISO2 codes, silently dropping ~132 countries during ISO2-keyed CSV ingestion.
   - `ParseUSGSEarthquakeCSV` (`tools/ingest/parsers_v04.go:245-269`) expects an `iso3` column (absent from raw USGS FDSN feeds) and computes a country scalar instead of Haversine distance against the `1,116` city coordinates.
   - ~126 non-anchor countries still emit synthetic directional/Metro city names (`fullearth.go:290-313, 730-740`) with formula coordinate grids `(lat + (idx-2)*0.6, lon + (idx-2)*0.7)`, making GeoNames `cities15000` geocoding mandatory before spatial hazard joins.
7. **Core-6 / Core-8 Active Drift & Missing YAML Params (`geography.yaml`, `resources.yaml`, `fullearth.go`, `simlod.go:644-657`):**
   - `resources.yaml` vs `fullearth.go:428-433` FX drift: `JPY` `150.0 vs 152.0`, `TRY` `35.0 vs 35.5`, `NGN` `1550.0 vs 1580.0`.
   - Core-6 country drift across `PotentialGDP`, `InitGDP`, `InitInflation`, `InitPolicyRate`, `InitUnemployment`, `InitStability`, taxes, `LifeExpectancy`, `IncomeGini`, `WealthGini`, and enrollment (e.g., `NGA`: `init_unemployment 0.13 vs 0.055`, `life_expectancy 61.5 vs 55.4`, `secondary 0.54 vs 0.46`; `TUR`: `tertiary 0.56 vs 0.78`, `init_stability 58 vs 36.0`).
   - `WorldCountryRecord` omits `target_inflation`, `natural_unemp`, `neutral_rate`, and `exit_tax_threshold`; `simlod.go:644-657` synthesizes macro targets and hardcodes `ExitTaxThreshold: 200_000_000`.
   - Core-8 city drift: `fullearth.go:170-210` overwrites Core-8 cities with GDP-scaled formulas (`modern:city:nyc` gets `pop 37.51M vs 8.4M`, `wage 474,507 vs 680,000`, `depth $24.6B vs $50.0B`, `lat/lon 39.2/-75.9`) and drops `sector_bonuses`.

---

## 2. Target Schema `v3` (`worldDataSchemaVersion = 3`)

Architecture splits **scalar sovereign attributes** (appended positionally to `countries`), **city multi-hazards & Core parity columns** (appended to `cities`), and **variable-cardinality `v0.19.2` reference tables** (normalized FK tables instead of unbounded JSON blobs).

### 2.1 `worlddata_meta`
- Retain `(version INTEGER NOT NULL, country_count INTEGER NOT NULL, city_count INTEGER NOT NULL)` and add `schema_digest TEXT NOT NULL DEFAULT ''` (canonical SHA-256 of sorted tables for O(1) cache/CI verification).

### 2.2 `countries` (32 `v2` cols preserved + `v3` extensions)
Preserve positional `v2` columns (update values; deprecate country `seismic_hazard = 0.0`; split `regime_type` enum from `state_capitalist` into `one_party` [`CHN`,`VNM`,`LAO`,`CUB`,`PRK`], `theocratic_republic` [`IRN`], `military_junta` [`MMR`,`MLI`,`BFA`,`NER`,`GIN`,`GAB`]). Append:

| Group | Target Columns (SQLite Types) | Source / Calibration Anchor | Notes / Consolidation |
| :--- | :--- | :--- | :--- |
| **Core Macro & Wealth Parity** | `target_inflation REAL`, `natural_unemp REAL`, `neutral_rate REAL`, `wealth_pareto_alpha REAL` | `geography.yaml` + Vermeulen / WID (`FAMILY_WEALTH_AND_SUPPORT_SPEC.md`) | Eliminates `simlod.go:644-657` synthesis & `200_000_000` constant |
| **WB / ILO / OECD / Findex Labor & Social** | `informal_emp_rate REAL`, `layoff_epl_mult REAL`, `account_ownership_rate REAL`, `poverty_headcount_rate REAL`, `strike_days_per_1k REAL`, `housing_overburden_rate REAL`, `insurance_penetration REAL` | ILOSTAT (`EMP_TEMP` / Strikes), WB API v2 (`SI.POV.DDAY`), Global Findex (15+), OECD EPL & Housing (`>40%` cost), OECD Insurance / WB FinStats | Fixes `opportunities/system.go:431`; drives `v0.16.0`, `v0.16.1`, post-`v1.0.0` social events & hazard protection gap |
| **UNODC / TI / WGI Crime & Governance** | `homicide_rate_per_100k REAL`, `violent_victimization_rate REAL`, `property_victimization_rate REAL`, `enforcement_clearance_mult REAL`, `corruption_index REAL`, `rule_of_law REAL` | UNODC intentional homicide & ICCS surveys, FBI/BJS/regional priors, TI CPI (`0..100`), WB WGI (`0..100`) | Replaces `v2` `crime_rate_per_100k` scalar; drives `v0.17.0`–`v0.17.1` |
| **Education Completion** | `upper_sec_completion_rate REAL` | UNESCO UIS completion + OECD EAG 2024 | Separates Grade-1/secondary entry (`SE.*`) from upper-sec dropout (`ZAF`, `BRA`, `MEX`, `KEN`) |
| **WHO / UN WPP Epidemiology & Demographics** | `cmnn_hazard_mult REAL`, `ncd_hazard_mult REAL`, `tobacco_prev REAL`, `aud_prev REAL`, `tfr REAL`, `crude_marriage_rate REAL`, `crude_divorce_rate REAL`, `asfr_curve_json TEXT`, `life_table_qx_json TEXT` | WHO GHO (`WHOSIS_000001`, GHE CMNN/NCD, `M_Est_smk_curr_std`, `SA_0000001688`), UN WPP 2024 (ASFR & `nMx`/`nqx`), OECD Family DB | `cmnn_hazard_mult` vs `ncd_hazard_mult` replaces flat `illness_risk_mult` (`fullearth.go:377`) |
| **Tax, Pension, Welfare & Heirship (`GLOBAL_186_TAX_PENSION_SPEC.md` §4.1 — 22 cols)** | `tax_regime TEXT`, `expat_regime TEXT`, `remittance_taxed INTEGER`, `feie_threshold_usd INTEGER`, `exit_tax_threshold_usd INTEGER`, `estate_exemption_usd INTEGER`, `prop_cgt_exempt_months INTEGER`, `eq_cgt_exempt_months INTEGER`, `forced_heirship TEXT`, `civil_will_opt_out INTEGER`, `stat_retire_age INTEGER`, `pension_emp_rate REAL`, `pension_er_rate REAL`, `pension_vest_years INTEGER`, `pension_full_years INTEGER`, `pension_net_repl_rate REAL`, `pension_social_floor REAL`, `wrapper_arch TEXT`, `wrapper_key TEXT`, `wrapper_annual_cap_usd INTEGER`, `wrapper_match_rate REAL`, `welfare_tier TEXT` | OECD Taxing Wages / Pensions at a Glance / SOCX, ILO WSPR, WB ASPIRE, U.S. SSA SSPTW | All USD caps in `int64` minor units (`cents`); `tax_regime` uses the 6-value canonical enum |
| **Legal, Health, Civic & Identity/Family Law (`GLOBAL_186_LEGAL_CIVIC_LANG_SPEC` §7 + `GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC` §5.1 — 23 cols)** | `health_regime TEXT`, `health_oop REAL`, `paid_sick_tier TEXT`, `education_funding_mult REAL`, `primary_langs_csv TEXT`, `english_tier TEXT`, `civic_track TEXT`, `semi_const_monarchy INTEGER`, `election_cycle_mos INTEGER`, `exec_term_limit INTEGER`, `gender_lgr_tier TEXT`, `gender_med_tier TEXT`, `marital_prop TEXT`, `divorce_access TEXT`, `sentencing_tier TEXT`, `visa_crim_strict TEXT`, `same_sex_union_tier TEXT`, `public_expression_restricted INTEGER`, `foreign_union_rec TEXT`, `same_sex_parenting_tier TEXT`, `surrogacy_regime TEXT`, `extraterritorial_surr_ban INTEGER`, `social_acceptance_band INTEGER` | WHO GHED / WB `SH.XPD.OOPC.CH.ZS`, WORLD/OECD paid sick leave, EF EPI, V-Dem / IPU Parline, World Bank WBL, ICPR World Prison Brief, ILGA World / HDT / Williams GAI | Single canonical `gender_lgr_tier` (`27 S / 49 M / 110 R`) + split `gender_med_tier` (`34 A / 68 G / 84 B`); `same_sex_union_tier` `40/13/74/49/10` |

### 2.3 `cities` (14 `v2` cols preserved + 9 `v3` cols)
- **Post-`v1.0.0` Multi-Hazard Vector (`CRIME_JUSTICE_HAZARDS_SPEC.md` §3.1):**
  - `seismic_annual_prob REAL NOT NULL` (`M >= 6.5` / MMI VII+ annualized Poisson prob)
  - `cyclone_annual_prob REAL NOT NULL` (Cat 1+ wind/surge strike prob via NOAA IBTrACS)
  - `flood_annual_prob REAL NOT NULL` (urban fluvial/pluvial/coastal flood exceedance prob)
  - `drought_heat_annual_prob REAL NOT NULL` (severe heatwave `>= 5` extreme days / municipal drought rationing)
  - `coastal_tsunami_risk INTEGER NOT NULL` (`0/1` NOAA NCEI coastal tsunami run-up flag)
  - `building_code_resilience REAL NOT NULL` (`[0.25, 0.95]`, deterministic fallback `clamp(0.30 + 0.16*log10(gdp/500), 0.30, 0.92)` + curated anchors)
- **Zero-Drift Core Parity & Sub-National Overrides:**
  - `tier TEXT NOT NULL DEFAULT 'cohort'` (`'active'` for the 8 Core YAML cities)
  - `sector_bonuses_json TEXT NOT NULL DEFAULT '{}'` (persists Core-8 `SectorBonuses`)
  - `union_tier_override TEXT NOT NULL DEFAULT ''` (e.g., `nga_kano -> 'CC'`)
- **Offline Geocoding Order:** `tools/ingest` resolves GeoNames `cities15000` coordinates and populates `iso2ToISO3` (`54 -> 186+` sovereigns) **before** spatial USGS/NOAA/Aqueduct radius joins; `fullearth.go` retains coordinate + cyclone-basin (`|lat| in [6°, 34°]`) fallback for offline determinism.

### 2.4 Normalized `v0.19.2` Reference Tables (`worlddata.sqlite` v3)

```sql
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
```

---

## 3. Exact `packcheck` Zero-Drift Sync Verification Algorithm

- **DAG-Safe Seam:** Define `type WorldDataSyncSnapshot struct` and `CheckWithWorldData(b *LoadedBundle, snap WorldDataSyncSnapshot) error` inside `packs/packcheck_sync.go`, with `internal/storage` exposing `BuildPackSyncSnapshot(...)` tested in `packs/sync_test.go` / `internal/sim/sync_test.go` and invoked by `tools/ingest --verify`. Keeps `storage_isolation` clean and eliminates `simlod.go:644-657`'s hardcoded `200_000_000` / synthesized macro targets by pinning Core-6/Core-8 fields from `packs/modern-2026/{geography,resources}.yaml` in `fullearth.go`.
- **5 Verification Stages (`checkWorldDataZeroDrift`):**
  1. **Structural Cardinality & Active Bijection:** assert `len(ds.Countries) == 186`, `len(ds.Cities) == 1116`, every country has `6` cities with `1` capital, `len(activeCountries) == len(b.Countries)` (`6`), and `len(activeCities) == len(b.Cities)` (`8`).
  2. **Core-6 Country Exact Sync:** for sorted `b.CountryList()`, verify `ID == "modern:country:" + strings.ToLower(ISO3)`, `Tier == "active"`, `resources.yaml` currency code/symbol/`BaseFX` (`eps = 1e-6`), exact `AnnualBirths` / `TZOffset` / `ExitTaxThresholdUSD`, all shared macro/tax/Gini/enrollment floats (`eps = 1e-6`), shared v3 enums, and EN/RU localized names.
  3. **Core-8 City Exact Sync:** for sorted `b.CityList()`, verify `Tier == "active"`, parent `CountryISO3`, exact `Population` / `MedianFormalWage` / `MonthlyDepthUSD`, float parity (`CostOfLivingMult`, `PropertyIndex`, `RentIndex` at `eps = 1e-6`), exact `SectorBonuses` map keys/values (referencing valid `b.Sectors`), and EN/RU localized names.
  4. **186-Country / 1,116-City `v3` Invariants:** valid city hazard vectors (`[0, 1]` probabilities, `{0, 1}` tsunami flag, `[0.25, 0.95]` building resilience); exact partitions (`40/13/74/49/10` union tiers, `27/49/110` LGR, `34/68/84` medical transition, `16/56/71/43` uni tiers, `40/21/26/99` conscription); zero-PIT and 61+ zero-estate sovereign guards; `sum(weight_bps) == 10000` across ethnicity/religion/observance tables; EN/RU locale key existence & `ansi.StringWidth` cell budgets.
  5. **SQLite Artifact Parity (`--verify`):** open `worlddata.sqlite` in `mode=ro&immutable=1`, assert `version == 3`, recompute canonical sorted `schema_digest`, and assert 1:1 parity with `DefaultFullEarthDataset()`.
- **Pre-existing Tests to Update Atomically in `v0.19.0`:** `internal/storage/worlddata_test.go:239-247` (replace old `SeismicHazard == 0.45` assertions on `VNM`/`BRA`/`KOR`) and `tools/ingest/ingest_test.go` (`len(attrs) == 10` bumped to match v3 attributions).

---

## 4. Verified Data Licensing & Open Engineering Decisions

### 4.1 Redistribution Licensing Constraints
| Source | Verified Terms / License | Impact & Required Action |
| :--- | :--- | :--- |
| **EM-DAT (CRED/UCLouvain)** | Strictly Non-Commercial on free portal access; prohibits redistribution or derivative DBs without paid license. | **DO NOT redistribute EM-DAT derivatives.** Replace EM-DAT city flood/drought/storm hazards with **WRI Aqueduct Floods** (CC BY 4.0), **GDACS** (CC BY 4.0), **NOAA IBTrACS / NCEI** (Public Domain), and **USGS FDSN** (Public Domain). |
| **V-Dem (`v2x_regime`)** | **CC BY-SA 4.0** (ShareAlike). | Either dual-license `worlddata.sqlite` under CC BY-SA 4.0 or derive `civic_track` solely from non-SA open sources (IPU Parline, WB WGI, national constitutions). |
| **Swiss Re *sigma*** | Proprietary commercial copyright. | Derive `insurance_penetration` from **OECD Insurance Statistics / WB FinStats / Global Findex** (CC BY 4.0); use *sigma* strictly as literature validation. |
| **Equaldex & Pew Research Center** | Free Equaldex API is non-commercial; Pew microdata restricts redistribution. | Encode identity/family law from national statutes + verified open legal sources; verify Pew aggregate-table/WVS terms prior to persisting raw weights. |
| **UNODC Data Portal** | UN Open Access for aggregate indicators; survey microdata restricted. | Ingest aggregate portal CSV/SDMX indicators only. |
| **WB v2, ILOSTAT (post-May 2023), OECD SDMX, UNESCO UIS, WHO GHO OData, TI CPI, GeoNames, WRI Aqueduct, GDACS** | **CC BY 4.0** (WHO requires attribution + no endorsement). | Persist exact per-source attribution rows in `data_attributions`. |
| **USGS FDSN, NOAA IBTrACS/NCEI Tsunami, U.S. BLS OEWS/JOLTS/BED, U.S. SSA SSPTW** | **Public Domain** (U.S. Gov Works). | Unrestricted ingestion and embedding with attribution. |

### 4.2 Open Decisions Before `v0.19.0` Implementation
1. **Runtime Source of Truth:** `go:embed` compiled `worlddata.sqlite` inside `packs/` for `InitSimLODFromStore()` vs keep Go `DefaultFullEarthDataset()` pinned by CI digest parity.
2. **Core-6/Core-8 Editing Authority:** YAML (`geography.yaml`/`resources.yaml`) as canonical input into `tools/ingest` vs `worlddata.sqlite` generating YAML.
3. **GeoNames Synthetic City Replacement Order:** expand `iso2ToISO3` (`54 -> 186+`) and replace remaining ~750 synthetic cities with real GeoNames `cities15000` entries before spatial hazard joins.
4. **Imputation & Mortality Curve Form:** finalize structural formulas for non-OECD SME survival (`account_ownership_rate` + `informal_emp_rate`), non-OECD victimization ratios (`Insufficient verified data` panels in `PROBABILITY_CALIBRATION.md` §7), and 19-band `nqx` JSON vs fitted 3-parameter Gompertz-Makeham `(alpha, beta, makeham)` + UN WPP 7-band ASFR curves.
5. **Cross-Spec Enum Deduplication:** unify `TaxRegime` (6-value + `ExpatRegime`), naming-pool cardinality (`48` vs `37`), and `country_mobility` column placement.
