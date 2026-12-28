# Birthseed `v5.7.0` Specification: Birthseed Almanac — Interactive Open-Data & Engine Formula Encyclopedia

**Status:** Approved Active Roadmap Specification (re-targeted to `v5.7.0` per [`ROADMAP.md`](../architecture/ROADMAP.md))  
**Target Release:** `v5.7.0` (formerly Wave Q `v2.26.0`, preceding `v5.8.0`–`v5.8.1` Global Locales)  
**Predecessor:** [`V2260_DEEP_COMPUTATIONAL_ENGINE_AND_GLOBAL_DATA_SPEC.md`](./V2260_DEEP_COMPUTATIONAL_ENGINE_AND_GLOBAL_DATA_SPEC.md) & [`ADR-0009`](../architecture/ADR-0009-incremental-worlddata-v4-and-ingest-hardening.md)  
**Architectural Constraints:** Strict acyclic package DAG (`golangci-lint` `depguard` — read-only Almanac view builder in `internal/sim/almanac.go` + DTOs in `internal/sim/wire`, exposed via `sim.almanac` RPC in `internal/server`, rendered in strict TypeScript `internal/webui/src/` per [`ADR-0006`](../architecture/ADR-0006-typescript-migration-vite-deadcode-duplication.md), styled purely via utility-first Tailwind CSS v4 per [`ADR-0007`](../architecture/ADR-0007-utility-first-tailwind-migration.md), and Tier-A TUI Almanac per [`ADR-0010`](../architecture/ADR-0010-v5x-tui-parity-and-desktop-allowlist-policy.md) with zero direct `packs`/`storage`/`systems` imports in UI), **100% offline zero-CDN execution**, **live single-source-of-truth** introspection from compiled `WorldCatalog` & Schema v4 `worlddata.sqlite` metadata (`65` verified clean-room datasets, zero banned RED sources), bilingual `EN`/`RU` (ready for `v5.8.0` Global Locales), uniform `>= 90.0%` Go & `>= 90%` WebUI/Electron coverage, and `WCAG 2.1 AA` / `axe-core` compliance.

---

## 1. Objective & Design Principle

Give players, educators, and simulation enthusiasts a transparent, browsable, searchable **in-app encyclopedia ("Birthseed Almanac" / «Альманах Birthseed»)** accessible from both the Main Menu and inside any live game (`F8` / sidebar `Almanac` tab in WebUI & Electron, `Almanac` modal/drawer in TUI) that answers two questions with zero black-box mystery:
1. **What real-world open data drives every country and city?** (Exact indicators, year, primary open-data source, SPDX license, world median/rank, and side-by-side comparison with the player's current country/city).
2. **How does the engine actually compute outcomes?** (Concise plain-language summary + clean typographic equation + parameter definitions + empirical vs gameplay-calibrated tag + optional **"Live Character / City Preview"** plugging in the active save's live variables to show the exact step-by-step computed number).

---

## 2. Core Modules (`Q1`–`Q4`)

### `Q1` — Live Almanac Read Facade & Wire DTOs (`internal/sim/almanac.go`, `internal/sim/wire/almanac.go`, `internal/server`)
- **Zero-Drift Live Data Extraction**: Builds deterministic, ID-sorted `AlmanacCatalogDTO` directly from the loaded `WorldCatalog`, `worlddata.sqlite` attribution headers, `CountryCulture`, `Careers`, `Sectors`, `Degrees`, `Hobbies`, and live `WorldState` (when a save is loaded).
- **JSON-RPC Endpoints**:
  - `sim.almanac.index`: returns section counts, dataset provenance registry (`DataSourceProvenanceDTO`: ID, publisher, series codes, SPDX license `CC0`/`Public Domain`/`CC BY 3.0 IGO`/`CC BY 4.0`, coverage count, wave introduced), and model catalog summaries (`ModelFormulaDTO`).
  - `sim.almanac.country` (`iso3`, optional `compare_iso3`): returns all structured indicators for any of the **186 countries** and its **1,116 cities** grouped into 7 tabs (`Demographics & Birth`, `Macro & Labor`, `Housing & Cost of Living`, `Health & Mortality`, `Education & Mobility`, `Politics & Governance`, `Culture, Hazards & Climate`), including global percentile rank (`P10` / `Median` / `P90`), currency/PPP scale, and exact source citation per metric.
  - `sim.almanac.formula` (`model_id`, optional `live_preview: true`): returns plain-language explanation (`TextRef` EN/RU), clean typographic equation lines, variable glossary, calibration badge (`Empirical`, `First-Principles`, or `Gameplay-Calibrated` with rationale), primary literature/dataset citation, and—when a live game is active—a **Live Calculation Trace** substituting the player's actual current numbers (e.g., current Vaupel frailty & monthly survival prob, Mincer wage multiplier, DMP job-finding prob, Engel housing share, soft-cap bandwidth/stress curve, Nominal-to-Real `2026` CPI deflator, 2D Downs voter distance).
  - `sim.almanac.search` (`query`, `category`): instant offline case-insensitive bilingual substring/tag search across all 186 countries, 1,116 cities, indicators, data sources, and engine models.

### `Q2` — Curated Engine Formula & Systems Compendium (`packs/modern-2026/almanac_models.yaml` + `locale/almanac_{en,ru}.yaml`)
Covers **28 concise, self-contained model cards** across 6 domains (all `EN`/`RU` localized, validated by `packcheck` for zero missing keys and zero banned trademarks):
1. **Economy & Macro (7)**: 128-bit Stock-Flow Consistency (`VerifyConservation`), `8×8` Leontief Input–Output Sector Shocks, Godley–Lavoie 5-Sector National Balance Sheet & Bank CAR, Mortensen–Pissarides DMP Job Matching & Hiring, Poterba User-Cost Housing & Error-Correcting `RentIndex`, Engel's Law & OECD Equivalence Scaling, Nominal vs Real `2026` CPI Deflation & Redenomination.
2. **Demographics & Mortality (5)**: Exact `uint64` Vose Alias Birth Weighting, 18-Bin Leslie Aging Pyramid & PAYG Pensions, UN WPP Gompertz–Makeham + Vaupel Frailty & Allostatic Load, City-Level SEIR Epidemic Waves, Easterlin Fertility + Inter-City Gravity Migration + 3-Tier Schelling Sorting.
3. **Labor, Education & Firms (5)**: Mincer Earnings & `TechWave` Obsolescence, Smooth Seniority Merit Raise & Cognitive Efficiency, BLS BED Weibull Startup Survival & WACC DCF Valuation, Gap-Scaled K–12 & NCES/OECD Degree Attrition, Log-Odds Promotion & EPL Layoff Hazards.
4. **Health, Risk & Personal Life (4)**: Actuarial Insurance Pricing & Term-Life Hazard, 40-Block Life Rhythm & Organic Soft-Cap Fatigue/Stress, Granovetter Weak-Tie / Triadic Closure / SIR Secret Diffusion / Dunbar Decay, 4-Axis Behavioral Typology & Bradley–Terry Pairwise Reflection.
5. **Politics & Hazards (4)**: 2D Downs / Enelow–Hinich 7-Bloc Spatial Voting, D'Hondt Proportional & Cube-Law Majoritarian Seat Allocation, Laver–Sergenti Minimum-Winning Connected Coalitions & Endogenous `RuleOfLaw`, City Haversine Multi-Hazard Poisson (Seismic/Cyclone/Flood/Heat/PM2.5/Wildfire).
6. **Simulation Architecture & Fairness (3)**: Deterministic PCG PRNG & `SplitRNG` Replayability, Two-Phase `Plan`/`Execute` Parity, Open-Data Licensing (`V105` Commercial-Safe Allowlist).

### `Q3` — WebUI & Electron Encyclopedia Workspace (`internal/webui/src/panels/almanac.ts`, Tailwind CSS v4 `tw_classes.ts`)
- **4-Tab Fluid Workspace** (strict TypeScript per `ADR-0006` + Tailwind CSS v4 utility classes per `ADR-0007` with zero bespoke `almanac.css`, respecting system/user Dark/Light theme, `Font Scale`, `Nominal`/`Real 2026` price basis, and `WCAG 2.1 AA` keyboard navigation):
  1. **Countries & Cities Atlas**: Searchable/filterable table + sortable indicator explorer across 186 countries & 1,116 cities (filter by region, Köppen climate, income tier, mobility profile), side-by-side **Compare 2 Countries** view, percentile spark-bars (`World P10–P50–P90`), and `"Jump to My Current Country"` shortcut.
  2. **Engine Formulas & Mechanics**: Categorized accordion/card catalog of all 28 model summaries with crisp offline Unicode/HTML math typography (zero external MathJax/KaTeX CDN), variable tables, calibration badges, and an expandable **"Compute With My Active Life"** live sandbox drawer (read-only, zero RNG touch).
  3. **Open-Data Sources & Licenses**: Interactive provenance registry reading live from Schema v4 attribution headers covering all `65` verified clean-room datasets in [`datasets_manifest.yaml`](../research/global_life_simulation/datasets_manifest.yaml) (`World Bank WDI/WGI/WBL/PIP/Findex`, `UN WPP 2024`, `ILOSTAT`, `OECD`, `Eurostat`, `GeoNames`, `Natural Earth`, `GGDC Maddison/PWT/ETD`, `UCDP`, `UNHCR`, `BLS`, `FRED`, `USGS`, `NOAA`, `OurAirports`, `NGA WPI`, `Beck Köppen-Geiger`, `WRI Aqueduct`, `GDACS`, `Copernicus ERA5/GHSL`, `IPCC AR6`), exact series codes, SPDX license badge, and indicator count.
  4. **Quick Glossary & Mechanics Index**: Concise lookup for in-game terms (`SFC`, `PPP`, `Gini`, `OADR`, `FICO`, `EPL`, `Kafala`, `Bansu`, `Allostatic Load`, `Soft Cap`, `Real 2026`) linking directly to the relevant formula/country indicator.
- **Contextual `"How is this calculated?"` Deep-Links**: Subtle `(?)` info buttons in Money Breakdown, Health/Mortality, Career/Job Odds, Housing, Markets, and Politics panels jump directly to the exact Almanac formula card with live character values pre-populated!

### `Q4` — TUI Almanac Viewer (`internal/tui/almanac_modal.go`)
- Full keyboard-driven Tier-A terminal parity (`F8` / Actions Hub `Almanac`, `Tab` switching `Countries | Formulas | Sources`, `/` live filter, `Enter` detail view, `c` compare with current country, `l` toggle live character numbers) respecting `lipgloss.Width`/`ansi.Truncate` and `80x24`/`100x30`/`120x36` layout invariance.

---

## 3. Verification & Acceptance Gate (`v5.7.0`)
1. **Zero-Drift Data Sync Test**: Automated test verifying every indicator exposed by `sim.almanac.country` matches live `WorldCatalog` / Schema v4 values across all 186 countries / 1,116 cities, every data source carries an allowlisted commercial-safe SPDX license (`PD`/`CC0`/`CC BY 3.0 IGO`/`CC BY 4.0`/`CC BY`), and every `almanac_models.yaml` key renders cleanly in both `EN` and `RU` with zero missing `TextRef` tokens.
2. **Live Preview Read-Only Purity Test**: Calling `sim.almanac.formula` with `live_preview: true` on any active state produces identical `StateHash` and zero RNG advancement (`TestDeterminism -count=5`).
3. **Full Quality, E2E & Visual Gate**: `make verify` (uniform `>= 90.0%` Go statement coverage across `sim`/`server`/`webui`/`tui`, `>= 90%` independent WebUI/Electron V8 coverage, `100.0%` Storybook coverage with `almanac.stories.ts`, zero CSS magic values), `layout_test.go` (`120x36`/`100x30`/`80x24`), `make shots` + Playwright Chromium/Electron E2E & `axe-core` audit across Dark/Light themes and `EN`/`RU`.
