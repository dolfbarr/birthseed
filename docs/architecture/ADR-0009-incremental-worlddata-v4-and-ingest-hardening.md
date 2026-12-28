# ADR-0009: Incremental `worlddata.sqlite` Schema v4 Foundation, Sharded Pack Loading & Ingest Hardening

- **Status:** Accepted
- **Date:** 2026-12-28
- **Target Release:** `v5.0.0` (foundation + Tables `#1–#4, #6`), populated incrementally through `v5.6.0`
- **Deciders:** Pairing Agent, User
- **Related Docs:** [`ROADMAP.md`](ROADMAP.md), [`26_dynamic_simulation_math_coupling_and_data_gap_synthesis.md`](../research/global_life_simulation/26_dynamic_simulation_math_coupling_and_data_gap_synthesis.md), [`28_commercial_datasets_integration_and_replacement_guide.md`](../research/global_life_simulation/28_commercial_datasets_integration_and_replacement_guide.md), [`datasets_manifest.yaml`](../research/global_life_simulation/datasets_manifest.yaml)

---

## 1. Context & Problem Statement

The `2026-12-27` deep codebase audit exposed a severe architectural inversion and four active ingest defects in the `v4.8.0` data pipeline (`internal/storage/worlddata.go:22`, `WorldDataSchemaVersion = 3`):

1. **Schema v4 Inversion:** `ROADMAP.md` previously deferred `worlddata.sqlite` Schema v4 (12 multidimensional tables) to `v5.6.0`. Live mapping proves **10 of 12 tables are consumed BEFORE `v5.6.0`**: Tables `#1–#4` and `#6` in `v5.0.0` (sex-split demography, fertility/unions, WBL/SIGI/GII, ILOSTAT/BLS OEWS salaries), Tables `#7`, `#9` (UCDP), `#10`, and `#11` (WRI water-stress) in `v5.1.0`, Table `#8` (historical panel) in `v5.3.0`, and Table `#12` (wellbeing/time-use) in `v5.4.0`.
2. **Broken Historical Series in Schema v3:** `packs/modern-2026/world_earth.yaml:39354-40674` contains only `264` sparse synthetic rows (`66/186` countries × `{1900, 1950, 1990, 2026}`) with zero `1960/1980/2000` points and zero CPI/HPI deflators, making `v5.3.0` (`internal/systems/era`) impossible without Schema v4 Table `#8`.
3. **Manifest Count & Spec Drift:** `datasets_manifest.yaml` actually contains **`65`** verified `GREEN`/`GREEN-ATTR` `source_id` entries (not `46`), and stale `V-Dem` / `OWID/WID` references remained in roadmap/Almanac specs despite `v-dem` being hard-banned in `packs/packcheck_world_tables.go:71`.
4. **Four Active Landmines in `tools/ingest/main.go`:**
   - `main.go:239-241`: `--apply-v220-empirical` executes LAST, silently overwriting `--un-wpp-qx` (`:170`), `--un-wpp-asfr` (`:184`), and `--owid-csv` (`:205`).
   - `main.go:70-74, 264`: Any override flag sets `hasOverrides = true`, silently skipping `packs.Check` (`*strictSync && !hasOverrides`).
   - `tools/ingest/commercial_filters.go:15-107`: Only `FilterTICPIAsset` (`main.go:135`) is wired in production; `FilterWorldBankIndicator` is never called inside `ParseWorldBankJSON` (`parsers.go:19-50`), leaving `--wb-gdp`/`--wb-cpi`/`--wb-unemp` unprotected against IMF/UNODC pass-through rows.
   - `main.go:123-129`: `--bls-oews` parses `ParseBLSOEWSCsv` and silently discards `bands` without writing any destination table.
5. **Mortality Double-Count Risk:** `internal/systems/health/system.go:760-780` applies acute CMNN/NCD HP wear on top of `qMort`. Plugging raw all-cause UN WPP `q_x` directly into `qMort` double-counts mortality and fails `make calibrate-ci` Moment `#10` (`max |mean - LE| <= 2.0y`).

---

## 2. Decision Drivers

- **Single Migration, Zero Throwaway Tables:** Eliminate redundant migrations (`v3 -> v3.5 -> v4`) and throwaway Go maps across `v5.0`–`v5.6`.
- **512 KiB Tracked-File Budget:** All emitted canonical YAML shards under `packs/modern-2026/` MUST stay `<= 512 KiB` (`scripts/check_file_sizes` / `v2110_yaml_limit_test.go`).
- **Strict Commercial Cleanliness:** Zero `RED` licenses (`NC`/`SA`/`ND`/proprietary); automated enforcement in both `tools/ingest` and `packs/packcheck`.
- **Zero Save-Compatibility Regression:** Freeze `testdata/golden/v4.8.0/` prior to modifying `WorldState` and enforce `omitempty` zero-value legacy semantics.

---

## 3. Considered Options

1. **Option A (Chosen): Incremental Schema v4 Foundation in `v5.0.0` + Wave-Aligned Table Population + Immediate 4-Trap Ingest Hardening.** Upgrade `WorldDataSchemaVersion = 4` once in `v5.0.0` with all 12 empty-safe DDL tables, sharded YAML loader (`<= 512 KiB`), and offline calibrator; populate each table in the exact release wave that first consumes it.
2. **Option B: Keep Schema v3 Until `v5.6.0` and Hardcode `v5.0–v5.4` Data in Go/Ad-Hoc YAML.** Rejected: forces writing, testing, and later ripping out 10 hardcoded data tables, duplicates effort, and blocks unified `SimPackHash` / Almanac introspection.
3. **Option C: Ingest All 65 Datasets Upfront in `v5.0.0`.** Rejected: balloons `v5.0.0` into an unreviewable data monolith and adds unused embedded pack bloat (`worlddata.sqlite` + WASM) for tables not consumed until `v5.3`–`v5.6`.

---

## 4. Decision Outcome

**Chosen Option: Option A.**

### 4.1 Incremental 12-Table Schema v4 Schedule (`internal/storage/worlddata_v4.go`)
`WorldDataSchemaVersion` bumps `3 -> 4` in `v5.0.0`. All Schema v3 tables (`countries`, `cities`, `historical_series`, 10 ref tables) remain readable during transition; all 12 new Schema v4 tables exist in DDL with deterministic empty-safe defaults and sharded YAML storage (`world_v4_<domain>_<shard>.yaml`, hard-checked `<= 512 KiB`):

| Wave | Tables Populated (`Doc 28 §6.1`) | Primary Verified Clean-Room Sources (`datasets_manifest.yaml`, `65` total) |
| :---: | :--- | :--- |
| **`v5.0.0`** | **#1** `country_age_sex_population`, **#2** `country_sex_life_tables`, **#3** `country_fertility_union_profiles`, **#4** `country_gender_law_norms`, **#6** `country_occupation_wage_automation` (salary/dispersion slice) | `un_wpp_2024`, `us_census_idb`, `hmd_outputs`, `hfd_outputs`, `who_data_portal`, `worldbank_v2`, `wb_wbl`, `oecd_sigi_family`, `undp_hdr`, `un_desa_marriage`, `un_desa_households`, `eurostat` (`yth_demo_030`), `ilostat`, `bls_oews`, `oecd_sdmx`, `ilo_wspr` |
| **`v5.1.0`** | **#7** `country_income_wealth_deciles`, **#9** `country_governance_conflict_panel` (UCDP subset), **#10** `bilateral_corridors_matrix`, **#11** `city_climate_infra_trajectory` (WRI water-stress subset) | `wb_pip`, `wb_findex`, `oecd_edu_ineq`, `us_census_acs_pums`, `ucdp_conflict`, `unhcr_refugee` *(excl. IDMC/UNRWA)*, `iom_missing_migrants`, `wb_knomad_remittances`, `un_desa_migrant_stock`, `wri_aqueduct` |
| **`v5.2.1`** | **#6** AI exposure columns | `ilo_genai_exposure` |
| **`v5.3.0`** | **#8** `country_historical_panel` (replaces sparse 264-row `historical_series`) | `ggdc_maddison`, `ggdc_pwt`, `un_wpp_2024`, `worldbank_v2`, `us_fhfa_hpi`, `bls_cpi` |
| **`v5.4.0`** | **#12** `country_wellbeing_timeuse` | `whr_aggregate`, `oecd_bli_timeuse`, `eurostat` (`ilc_pw*`), `uk_ons_wellbeing`, `us_cdc_nhis` |
| **`v5.6.0`** | **#5** `country_sector_structure`, **#9** (full WGI/CPI/sanctions/LPI), **#11** (full `2026–2100` SSP/ERA5/SLR/GHSL/M-Lab/OurAirports) | `ggdc_etd`, `us_bea_nipa`, `wb_wgi`, `wb_lpi`, `ti_cpi`, `statutory_sanctions`, `copernicus_era5`, `nasa_power`, `wb_cckp`, `ipcc_ar6_atlas_data`, `nasa_ipcc_slr`, `geoboundaries_open`, `copernicus_ghsl`, `worldpop_age_sex`, `ourairports`, `mlab_ndt`, `gdacs`, `usgs_noaa` |

### 4.2 Mandatory `tools/ingest` 4-Trap Remediation (Entry Gate for `v5.0.0`)
1. **Fix Override Execution Order:** Run `ApplyEmpiricalV220Refinements` BEFORE applying any explicit empirical CSV/JSON CLI flags (`--un-wpp-qx`, `--un-wpp-asfr`, `--ggdc-maddison-csv`, etc.).
2. **Eliminate Silent `packs.Check` Bypass:** Separate `--verify-pack-sync` (exact digest match against embedded packs) from `--verify-commercial-policy` (always-on, NEVER skipped by `hasOverrides`: runs banned-token, license allowlist, bounds, and shard-size `<= 512 KiB` checks on every ingest run).
3. **Wire All 7 Commercial Filters (`commercial_filters.go`):** Upgrade `ParseWorldBankJSON` (`parsers.go:19-50`) to inspect `indicator.id` + `sourceOrganization` and invoke `FilterWorldBankIndicator`; wire the remaining 5 filters (`FilterFREDSeriesMetadata`, `FilterUNHCRSource`, `FilterWHODataset`, `FilterOWIDAttribution`, `FilterWIDSeries`) into their respective Schema v4 parsers.
4. **Persist `--bls-oews` & Retire Legacy Stubs:** Write parsed `ParseBLSOEWSCsv` occupation ratios into Schema v4 Table `#6`; rename `--owid-csv` -> `--ggdc-maddison-csv`; delete dead `ParseBISPolicyCSV` (`parsers.go:53-112`); schedule `wid_world` retirement once `wb_pip` + `oecd_edu_ineq` + `eurostat` populate Table `#7`.

### 4.3 Sex-Split Mortality Residual Calibration Invariant
- `tools/ingest/calibrate_offline.go` (and runtime hydration fallback) solves a deterministic per-country, per-sex multiplicative residual scalar $\kappa_{c,s} \in [0.55, 1.15]$ such that combining Table `#2` (`country_sex_life_tables` `qx_male`/`qx_female`) with live acute CMNN/NCD morbidity and Strehler-Mildvan wear (`internal/systems/health/system.go:760-780`) reproduces `le_male` and `le_female` within **`<= 1.5 years`** in 50/50 sex-balanced cohort runs (`SimulateWHOCohortLifespanYears`).

### 4.4 Golden Save Corpus & Zero-Drift Digest Contract
- Freeze **`testdata/golden/v4.8.0/`** (`7` immutable fixtures + `MANIFEST.json` at commit `e5b23d58`, `SimVersion = "4.8.0"`, `SQLiteSchemaVersion = 9`, `SnapshotFormatVersion = 3`) prior to any `v5.0.0` `WorldState` mutation, verified by dedicated new test suites (`v500_golden_v480_test.go`) alongside untouched `v1.0.0` and `v2.0.0` golden tests.
- `WorldDataBundle.SchemaDigest` hashes all 12 Schema v4 tables deterministically; `packs.CheckWithWorldData` enforces zero drift between embedded YAML shards and `worlddata.sqlite`.

---

## 5. Consequences & Trade-Offs

- **Positive:** One clean Schema v4 migration; zero throwaway tables in `v5.0`–`v5.4`; immediate closure of 4 ingest compliance/correctness traps; calibrated salaries and sex-split life tables ready in `v5.0.0`; 100% commercial-clean provenance (`65` verified datasets, zero `V-Dem`).
- **Trade-Off / Mitigation:** Embedded YAML shards increase binary/WASM footprint over `v5.0`–`v5.6`. Mitigated by `<= 512 KiB` shard caps, gzip-friendly normalized integer/fixed-point encoding, and the `v5.9.0` `wasm_slim` build tag for the 10-year browser demo.

---

## 6. Implementation Checklist & Test Contract

- [x] Freeze `testdata/golden/v4.8.0/` (`7` fixtures + `MANIFEST.json`) via `tools/gen_golden` and add `v4.8.0` 8-point migration, SQLite, and config golden tests.
- [ ] Fix all 4 `tools/ingest/main.go` traps + wire `FilterWorldBankIndicator` into `ParseWorldBankJSON` + delete dead `ParseBISPolicyCSV` (`v5.0.0` PR 1).
- [ ] Implement `internal/storage/worlddata_v4.go` (12-table DDL, sharded `<= 512 KiB` YAML loader, zero-drift `SchemaDigest`, `v4` `packcheck` gates) + `tools/ingest/calibrate_offline.go` (`v5.0.0` PR 1).
- [ ] Populate Tables `#1–#4` and `#6` (salary/dispersion slice) + per-sex mortality residual calibration (`max |mean - LE_{m,f}| <= 1.5y`) (`v5.0.0` PR 2).
- [ ] Verify `go test -race ./...`, `make calibrate-ci`, `packs.CheckWithWorldData`, and `>= 90.0%` coverage across `internal/storage`, `tools/ingest`, and `packs`.
