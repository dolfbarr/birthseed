# Birthseed Post-`v3.0.0` Architectural Implementation Blueprint (`v3.0.1` – `v4.0.0`)

**Document Status:** Engineering Blueprint (Implementation-Ready Architecture Contract)  
**Target Codebase:** Birthseed (`SimVersion = "3.0.0"`, commit `339c2d2092a8`)  
**Scope:** Concrete, DAG-compliant implementation plan resolving all **16 live-verified `v3.0.0` defects**, **1 `RED` commercial-license audit alert (`IPU Parline`)**, **86 `Gap` scenarios**, and **166 `Partial` scenarios** across the 286-scenario audit (`SC-001`–`SC-208` and `CAR-01`–`CAR-78`).  
**Primary Inputs:** [`AGENTS.md`](file:///home/dolf/Projects/dolfbarr/worldline/AGENTS.md), [`ROADMAP.md`](file:///home/dolf/Projects/dolfbarr/worldline/docs/architecture/ROADMAP.md), [`08_v300_feasibility_matrix.md`](file:///home/dolf/Projects/dolfbarr/worldline/docs/research/global_life_simulation/08_v300_feasibility_matrix.md), [`09_v300_live_playtest_and_ux_report.md`](file:///home/dolf/Projects/dolfbarr/worldline/docs/research/global_life_simulation/09_v300_live_playtest_and_ux_report.md), [`05_commercial_open_datasets_catalog.md`](file:///home/dolf/Projects/dolfbarr/worldline/docs/research/global_life_simulation/05_commercial_open_datasets_catalog.md).

---

## 1. Executive Architecture Overview & Projected Scenario Lift

### 1.1 Baseline vs. Projected Wave-by-Wave Scenario Coverage (`N = 286`)

In `v3.0.0`, Birthseed achieves `34 Full / 166 Partial / 86 Gap` (`11.9% Full`, `69.9% Playable`). Executing the 6 waves below lifts coverage to **`285 Full / 1 Partial / 0 Gap`** (`99.7% Full`, `100.0% Playable`), with the sole remaining `Partial` (`SC-202`, 1890s–1959 pre-modern history) intentionally supported via an official Mod SDK v2.4 `decades-1890` overlay pack rather than inflating `packs/modern-2026`.

| Release Wave | Target Focus | Delta (`Full / Partial / Gap`) | `SC-001`–`SC-208` (`208`) | `CAR-01`–`CAR-78` (`78`) | Combined (`286`) `Full / Partial / Gap` | `Full %` | `Playable %` |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| **Baseline (`v3.0.0`)** | Verified live production build | — | `18 / 127 / 63` | `16 / 39 / 23` | **`34 / 166 / 86`** | `11.9%` | `69.9%` |
| **Wave 0 (`v3.0.1`)** | Live-playtest hotfixes, `wiregen` enums & `IPU Parline` purge | `+3 / -3 / 0` | `21 / 124 / 63` | `16 / 39 / 23` | **`37 / 163 / 86`** | `12.9%` | `69.9%` |
| **Wave 1 (`v3.1.0`)** | Country × Gender law, sex mortality, conscription, `hukou`/caste/statelessness | `+51 / -42 / -9` | `72 / 82 / 54` | `16 / 39 / 23` | **`88 / 121 / 77`** | `30.8%` | `73.1%` |
| **Wave 2 (`v3.2.0`)** | Live UN/NGO aid actors, refugee camps, youth agency, ROSCAs & `PAT-15` subsistence | `+67 / -38 / -29` | `134 / 46 / 28` | `21 / 37 / 20` | **`155 / 83 / 48`** | `54.2%` | `83.2%` |
| **Wave 3 (`v3.3.0`)** | Bespoke operational loops for generic-ladder professions & crime depth | `+78 / -64 / -14` | `169 / 15 / 24` | `64 / 4 / 10` | **`233 / 19 / 34`** | `81.5%` | `88.1%` |
| **Wave 4 (`v3.4.0`)** | Historical era economics, faith/enclaves, alt governance & ultra-rare callings | `+42 / -9 / -33` | `197 / 10 / 1` | `78 / 0 / 0` | **`275 / 10 / 1`** | `96.2%` | `99.7%` |
| **Wave 5 (`v4.0.0`)** | Persistent NPC memory graph, Autopilot v2, living-town sandbox & `ADR-0004` | `+10 / -9 / -1` | `207 / 1 / 0` | `78 / 0 / 0` | **`285 / 1 / 0`** | **`99.7%`** | **`100.0%`** |

### 1.2 Alignment with Existing `ROADMAP.md` (`ADR-0004` and Waves O–R)

[`ROADMAP.md`](file:///home/dolf/Projects/dolfbarr/worldline/docs/architecture/ROADMAP.md) currently schedules `ADR-0004` (Fullstack Architecture Refactoring) immediately after `v3.0.0`, followed by `v5.0.0+` Waves O–R (Living Circles, Deep Computational Engine Closure, Birthseed Almanac, Global Localization) and standalone Audio (`UP-02`) / Avatar (`UP-20`). This blueprint integrates with zero rework:

1. **Zero God-File Regressions (`ADR-0004` Discipline):** Every new capability lands in isolated domain files (`internal/domain/modern/<topic>_v3xx.go`), isolated systems (`internal/systems/{aid,vocation_ops,enclave,era,town_sandbox}`), and modular command/query files (`<800 LOC` each). Full decomposition of legacy monoliths (`render_center.js`, `actions.js`, `queries_actions.go`) executes in Wave 5 (`v4.0.0`) alongside Living-Town Sandbox so Waves 1–4 never merge-conflict against a mid-flight fullstack rewrite.
2. **Wave P (`v5.1.0`) Data Synergy:** Wave 1 ingests World Bank WBL, OECD SIGI, UN WPP sex-disaggregated `q_x`, Eurostat `yth_demo_030`, and NASA POWER/ERA5 monthly climate normals (`CC BY 4.0`/`CC BY 3.0 IGO`). Wave P's subsequent 12 open-data columns (`koppen_zone`, `female_lfp_rate`, `mean_weekly_hours`, `airport_hub_tier`) and 18-bin Leslie pyramid drop cleanly onto the same `packs/modern-2026/world_earth.yaml` schema.
3. **Wave Q (`v5.2.0`) Almanac & Wave R (`v5.3.0`) Localization Freeze:** All new formulas (WBL gating, sex-specific Gompertz, ROSCA default risk, duty-roster stress, historical CPI deflators) are pure functions in `internal/domain/modern`, directly introspectable by Wave Q's Almanac. Keeping EN/RU as the only active locales through `v4.0.0` prevents mid-roadmap translation churn before Wave R freezes `11–15` languages.

### 1.3 Acyclic Package DAG Architecture (`depguard`-Safe Integration)

All new modules strictly honor the 13-layer unidirectional DAG enforced by `.golangci.yml` `depguard`. Sibling `internal/systems/*` packages communicate **only** through typed components on `kernel.WorldState` and domain events on `kernel.EventBus` — never by importing each other, `yaml.v3`, `i18n`, `storage`, or `sim`.

```mermaid
flowchart TD
    L1["Layer 1: internal/kernel (Zero internal imports: Ledger, SplitRNG, EventBus, TextRef)"]
    L2["Layer 2: internal/i18n (CLDR en/ru, rumorph, units)"]
    L3["Layer 3: internal/config (config.yaml + ContentSafetyPolicy)"]
    L4["Layer 4: internal/domain/modern (New structs: GenderLaw, AidOps, VocationOps, Enclave, EraDeflator, NPCMemory)"]
    L5["Layer 5: internal/statsdb (Sex-split Vose/LifeTable samplers)"]
    L6["Layer 6: packs/modern-2026 (world_earth.yaml, eras.yaml, aid_actors.yaml, vocations.yaml, enclaves.yaml)"]

    subgraph L7["Layer 7: internal/systems/* (Strictly isolated siblings — ZERO cross-imports)"]
        S_EXIST["Existing Systems: health, household, career, migration, crime, legal, business, politics, social, macro, events"]
        S_AID["NEW: internal/systems/aid (UN/NGO camps, rations, clinics, youth survival, ROSCAs, PAT-15 subsistence)"]
        S_VOC["NEW: internal/systems/vocation_ops (Police/Fire/EMS/SAR, Military ROE, CPS, FIFO/Maritime/Aviation, Press, Clinical/Legal dockets)"]
        S_ENC["NEW: internal/systems/enclave (Clergy, Monasticism, Cults, Shunning, Royal House, Rare Callings)"]
        S_ERA["NEW: internal/systems/era (Historical CPI/Wage/Legal Deflators 1960-2026 + Mod Hooks)"]
        S_TOWN["NEW: internal/systems/town_sandbox (Multi-household Living-Town Scheduler & Town Macro)"]
    end

    L8["Layer 8: internal/storage (SQLite WAL TimelineStore, worlddata.sqlite v4)"]
    L9["Layer 9: internal/sim/wire (BigInt MoneyDTO, CommandFieldSchemaDTO w/ Enums & Bounds)"]
    L10["Layer 10: internal/sim (Orchestrator: Plan/Execute commands, Autopilot v2, Queries, wiregen)"]
    L11["Layer 11: internal/server (JSON-RPC 2.0 / WS / Stdio)"]
    L12["Layer 12: internal/webui (Embedded Desktop Companion + Stitch 1:1 ui_kit.js)"]
    L13["Layer 13: internal/tui & cmd/birthseed (Bubble Tea Modals, Ctrl+K Palette, Electron Sidecar)"]

    L1 --> L4
    L1 --> L5
    L1 --> L6
    L2 --> L6
    L1 --> L8
    L1 --> L9
    L4 --> S_EXIST
    L4 --> S_AID
    L4 --> S_VOC
    L4 --> S_ENC
    L4 --> S_ERA
    L4 --> S_TOWN
    L5 --> S_EXIST
    L5 --> S_AID
    L5 --> S_VOC
    L5 --> S_ENC
    L5 --> S_ERA
    L5 --> S_TOWN
    L6 --> L10
    S_EXIST --> L10
    S_AID --> L10
    S_VOC --> L10
    S_ENC --> L10
    S_ERA --> L10
    S_TOWN --> L10
    L8 --> L10
    L9 --> L10
    L2 --> L10
    L10 --> L11
    L9 --> L11
    L11 --> L12
    L3 --> L13
    L9 --> L13
    L10 --> L13
    L11 --> L13
    L12 --> L13
```

---

## 2. Wave-by-Wave Engineering Blueprint (`v3.0.1` – `v4.0.0`)

---

### Wave 0 (`v3.0.1`) — Critical Live-Playtest Hotfix & Legal Compliance

**Goal:** Eliminate every P0/P1/P2 defect empirically verified in [`09_v300_live_playtest_and_ux_report.md`](file:///home/dolf/Projects/dolfbarr/worldline/docs/research/global_life_simulation/09_v300_live_playtest_and_ux_report.md) and purge the `RED` non-commercial `IPU Parline` dependency before shipping new simulation mechanics.

#### 2.0.1 Exact Package & Schema Changes

1. **P0 Exploit — `appeal_wrongful_conviction` Validation (`internal/sim/commands_v2190.go#L674-L697`):**
   - Require `targetID` to match an actual unexpunged record in `pc.CriminalRecord` (`found && !rec.Expunged`) AND either `targetID == pc.WrongfulConvictionID` or `rec.FlaggedWrongful == true`. Reject innocent/arbitrary IDs with `ActionBlockedError{Code: "modern.err.v2190_no_wrongful", Status: wire.ActionStatusPrereq}`. Remove the `monthsServed := 6` fallback when no matching conviction exists.
2. **P1 Age-0 Command Leak & Stderr Spam (`internal/sim/queries_actions.go`, `internal/sim/commands.go`):**
   - Check declarative `CommandMeta.MinAge` / `MaxAge` / `RequireAlive` / `RequireUnlocked` **before** calling `handler.Plan(state, emptyPayload)` during `commands.catalog` evaluation. For `MinAge > pc.AgeYears`, immediately return `{Available: false, Status: ActionStatusAgeLocked, MinAge: meta.MinAge}` without invoking `Plan` on `{}` — eliminating all `137` Age-0 adult leaks and `130+` `[birthseed:error_contract:raw]` stderr lines.
3. **P1 Double-Outcome Crime Chronicle (`internal/sim/commands_crime.go#L496-L551`):**
   - Roll `rngDet` **before** emitting `modern.chron.crime_botched`. If execution failed AND detected, emit a single unified `modern.chron.crime_botched_arrested` entry; emit `modern.chron.crime_botched` (*escaped without payout*) strictly when `!detected`.
4. **P1 Toddler Autopilot Focus & Mislabeled Milestone (`internal/sim/autopilot.go#L364-L367`, `autopilot_plan.go`):**
   - Replace `strings.Contains(sid, "child")` with an explicit allowlist (`StoryletBirthDelivery`, `StoryletAdoptionMatch`, `StoryletCasualPregnancyCrossroads`, `StoryletParentingMilestone`).
   - Add age-tier guard in `AutopilotSelectFocus`: `AgeYears < 5` locks focus to `FocusEarlyChildhoodPlay` (zero `WorkHard`/`StudyLearn`); `AgeYears 5..17` allows only `FocusStudy`, `FocusSocial`, `FocusHobby`, `FocusRecover`.
5. **P1 Irregular Border Crossing Housing Reset (`internal/sim/commands_v2190.go`):**
   - On successful `attempt_irregular_crossing`, reset `pc.HousingMode = modern.HousingEmergency` (or `HousingRoommates` if `cash >= 2m` shared-room deposit in destination city), severing origin `HousingParents`.
6. **P1 Desktop WebUI Payload Bugs (`internal/webui/assets/js/render_power.js`, `render_profile.js`):**
   - `render_power.js`: replace hardcoded invalid payloads with live schema-backed selectors (`join_syndicate`: `mafia_camorra|cartel|triad_yakuza|bratva_eurasian|cyber_syndicate|white_collar_ring`; `found_syndicate_crew`: same 6 enums; `manage_syndicate_racket`: `protection_extortion|smuggling_corridor|cyber_fraud_ops|illicit_finance_skim|bid_rigging_waste`; `expunge_record` & `appeal_wrongful_conviction`: populate `<select>` from `state.crime.convictions` IDs instead of literal `"latest"`).
   - `render_profile.js:439-453`: map Sleep/Diet selector values to `[35, 65, 90]` (on the backend `20..100` scale) instead of `0.5/0.8/1.0`.
   - `render_profile.js:430,436,486`: expose all 5 `cancer_screening` modalities (`mammography|pap|colonoscopy|psa|ldct`), unlock `elect_palliative_care` when `oncology.stage >= 4 || age >= 65`, and expose both `late_diagnosis` and `workplace_iep` modes on `request_accommodation` gated by T1/T2 availability.
7. **P1 Medical Collections & Wrongful Conviction Gate (`internal/systems/health/v2190_clinical_disability.go#L158,202,240`, `internal/systems/legal/system.go#L144`):**
   - When `ws.Ledger.Balance(pid, cc.Currency) < cost` for cardiac rehab, oncology, or dialysis, transfer available cash (down to `0`) and post the unpaid shortfall into a `LoanKindMedicalCollections` liability on `ContractStore` (0% grace 3m, then collections credit-score hit and bankruptcy-dischargeable debt).
   - Replace `cc.RuleOfLaw < 68` with a smooth inverse-logit hazard `AnnualToTickHazard(0.00018 * (1.0 + (95.0 - cc.RuleOfLaw)/22.0))` so `USA` (`RuleOfLaw ~81`) retains realistic nonzero wrongful-conviction risk (`SC-110`).
8. **P2 Climate Cliff, Name Pool, Env Fields, Studio Mismatches & RPC Bugs:**
   - **Tropical/Subtropical Climate (`internal/sim/v2140_analytics.go#L324-L344`):** Replace the discontinuous `absLat < 15` piecewise formula with a continuous cosine-latitude + elevation + continentality curve (calibrated against NASA POWER / ERA5 `CC BY 4.0` city monthly normals stored in `packs/modern-2026/world_earth.yaml` as `jan_temp_c` / `jul_temp_c`), fixing `OMN` Muscat (`8°C -> 21°C`), `IND` Mumbai (`10°C -> 24°C`), and `NER` Dosso (`11°C -> 25°C`).
   - **Age-0 `register_birth` (`internal/sim/commands_v2150.go`):** Require `pc.AgeYears >= 14` (self-registration) OR parent-initiated legal-aid registration with country-calibrated administrative fee/processing delay (`3–12m`, non-zero refusal odds in `SOM`/`ETH`/`TCD`).
   - **Traditional Livelihood Studio ID Unification (`internal/sim/wire_launch_v260.go`, `internal/domain/modern/subnational_v2150.go`):** Emit canonical IDs (`mongolian_malchin`, `sami_reindeer`, `andean_quechua_aymara`, `maya_milpa`, `maasai_pastoral`, `inuit_arctic`, `jeju_haenyeo`, `adivasi_forest`, plus Wave 2 aliases `smallholder_farmer`, `pastoralist_herder`, `artisanal_fisher`) from a single exported `modern.CanonicalTraditionalLivelihoods()` registry and add `LaunchOptionsDTO` field-name aliases (`disabilities` <-> `disability_override`).
   - **`ITA` Name Pool & Non-Core City Env Fields:** Audit `packs/modern-2026/names_anglo_west_eu.yaml` (`ita` routing table) so Milan/Naples/Rome resolve strictly to `italian` pool (zero Hispanic bleed); hydrate `pm25_annual_ug_m3`, `wash_safe_water_pct`, `power_outage_monthly_avg`, and `wildfire_hazard_pct` for all `1,116` cities in `SimLOD` from `world_earth.yaml` (`World Bank WDI` + `WRI Aqueduct`).
   - **`timeline.evolved_world` RPC (`internal/server/handlers_timeline.go`):** Support standalone `{target_year: 2070, seed, launch_options}` matching CLI `--evolve-to-year`, allocate a fresh isolated `Chronicle` buffer (zero prior-timeline chronicle bleed), and retain `from_timeline_id` as an optional fork mode.
   - **Early FIRE Retirement (`internal/sim/commands_retirement.go`):** Allow `CmdRetire` when `pc.AgeYears >= 55` **OR** `netWorthLocal >= 25 * annualLivingCostLocal` (unlocking FIRE at 35 for `SC-076` while keeping `state_pension` payouts gated to statutory country `StatRetireAge`).
9. **Legal Compliance Purge (`docs/engineering/DATA_SOURCES.md`, `tools/ingest/`, `packs/packcheck_world_tables.go`):**
   - Remove **`IPU Parline`** (`CC BY-NC-SA 4.0`, `RED`). Re-anchor parliamentary chamber counts, voting/candidacy ages, and women-in-parliament baselines to **CIA World Factbook** (`Public Domain`), **World Bank WDI `SG.GEN.PARL.ZS`** (`CC BY 4.0`), and **Wikidata** (`CC0 1.0`).
   - Add automated ingest/packcheck guards: (a) hard-fail any `CC-BY-NC*`/`CC-BY-ND*` tag in `worlddata.sqlite` `dataset_attributions`; (b) reject `FRED` series containing `"Copyright"` or third-party notice metadata; (c) reject `OWID` URLs in `tools/ingest/` (require direct upstream `GREEN`/`GREEN-ATTR` publishers); (d) restrict `WID.world` ingest strictly to raw open CSV endpoints.

#### 2.0.2 New/Updated `sim.Cmd*` Commands & `command_schema_gen.go` Contracts

- **No net-new player commands** (hotfix wave).
- **Mandatory `tools/wiregen` Schema Upgrade (`internal/sim/command_schema_gen.go` + `internal/sim/wire/catalog_dto.go`):**
  - Extend `CommandFieldSchemaDTO` with `MinInt *int64`, `MaxInt *int64`, `MinMoneyUSD *int64`, `MaxMoneyUSD *int64`, and `DynamicSource string` (e.g., `"convictions"`, `"cities"`, `"careers"`, `"businesses"`).
  - Populate explicit `Enum` arrays for every single string-enum command caught live:
    - `apply_visa.kind`: `["skilled_work", "student", "digital_nomad", "investor_golden", "spouse_family", "guest_worker", "asylum", "working_holiday"]`
    - `commit_offense.offense_id`: all 14 canonical offense IDs from `modern.AllOffenseDefs()`
    - `join_syndicate.archetype` & `found_syndicate_crew.archetype`: all 6 canonical syndicate archetypes
    - `manage_syndicate_racket.racket_id`: all 5 canonical racket IDs
    - `set_prison_routine.routine`: all 6 canonical prison routines
    - `start_creative_project.medium`: `["film", "music_album", "book_doc"]` + `budget_usd` bounds (`MinMoneyUSD: 1000, MaxMoneyUSD: 25000` for `book_doc`)
    - `start_prototype.domain`: `["hardware_device", "software_tool", "biotech_kit", "clean_energy"]`
    - `switch_alternative_dwelling.dwelling_kind`: `["camper_van", "liveaboard_sailboat", "off_grid_cabin", "intentional_cohousing"]`
    - `take_life_vow.vow_id`: `["zero_debt", "minimalist_4_items", "zero_flight_climate", "radical_generosity_10pct", "lifelong_learner"]`
    - `divorce.mode`: `["amicable", "contested", "annulment"]`, `divorce.custody_pref`: `["joint", "primary_actor", "primary_spouse"]`
    - `apply_welfare.program`: `["basic_aid", "unemployment_benefit", "child_benefit", "disability_benefit"]`
  - **Opaque `UP-71` Fallback Elimination (`internal/sim/error_l10n.go`):** Replace all fallback `"Action currently unavailable."` paths on `apply_naturalization`, `swap_retail_fx`, `apply_visa`, `enter_shelter`, and `start_creative_project` with structured `modern.err.*` codes carrying exact parameters (`RequiredYears`, `MinBudgetUSD`, `MaxBudgetUSD`, `CapitalControlsActive`, `RequireEmergencyHousing`). Add CI test `TestNoOpaqueUnavailableFallbackOnKnownCommands`.

#### 2.0.3 Dual-Client UI & UX Home

- **Desktop WebUI / Electron:** `render_power.js` and `render_profile.js` read valid enums directly from `commands.catalog` (zero hardcoded string literals). `Ctrl+K` Command Palette renders typed `<select>` dropdowns for `Enum` fields, dynamic entity pickers for `DynamicSource` fields, and inline min/max hints. Launch Studio unifies field names with `LaunchOptionsDTO`.
- **TUI (`internal/tui`):** Actions Hub (`[/]`) and `GlobalSearch` (`Ctrl+K`) hide `AgeLocked` adult commands for `<18` actors cleanly under T1, display exact parameterized T2 block reasons on `apply_naturalization`/`enter_shelter`/`swap_retail_fx`, and expose `appeal_wrongful_conviction` in `crime_modal.go`.

#### 2.0.4 Verified Commercial Open Datasets Used

- **CIA World Factbook** (`GREEN`, `Public Domain`), **World Bank WDI** (`GREEN-ATTR`, `CC BY 4.0`), **Wikidata** (`GREEN`, `CC0 1.0`) — replacing `RED` `IPU Parline`.
- **NASA POWER** (`GREEN-ATTR`, `CC BY 4.0`) & **Copernicus ERA5** (`GREEN-ATTR`, `CC BY 4.0`) — city Jan/Jul temperature normals.
- **WRI Aqueduct** (`GREEN-ATTR`, `CC BY 4.0`) & **World Bank WDI** (`CC BY 4.0`) — 1,116-city environmental fields.

#### 2.0.5 Determinism, SFC & Coverage Test Contracts

- **Regression Tests (seen to fail before fix):** `TestAppealWrongfulConvictionRejectsCleanCitizen`, `TestAgeZeroCatalogZeroAdultLeaksAndZeroStderr`, `TestCrimeBotchedNoContradictoryEscapeAndArrest`, `TestIrregularCrossingResetsParentsHousing`, `TestMedicalShortfallPostsCollectionsLiabilitySFC`, `TestEvolvedWorldRPCNoChronicleBleed`, `TestTropicalCityJanuaryTempNormals`, `TestPackcheckRejectsNonCommercialLicenseTag`.
- **Coverage & Parity:** Maintain `>=90%` `internal/kernel`, `>=85%` `internal/sim`/`internal/systems/*`/`internal/server`/`internal/webui`, `>=75%` `internal/tui`, `>=80%` WebUI JS V8 line coverage (`node --test` + Playwright E2E + Electron E2E).

#### 2.0.6 Scenarios Unlocked (`+3 Full`)

- **`Partial -> Full` (`3`):** `SC-076` (FIRE at 35 via `25x` early-retirement gate), `SC-117` (Rock-bottom to honest comeback after crime log & expunge WebUI fixes), `SC-173` (Indie filmmaker after catalog enum/budget & final-cut polish).
- **Stabilized without grade inflation (`20+`):** `CAR-33`, `SC-001`, `SC-002`, `SC-021`, `SC-029`, `SC-038`, `SC-050`, `SC-065`, `SC-067`, `SC-109`, `SC-110`, `SC-143`, `SC-172`, `SC-196`, `SC-204`.

---

### Wave 1 (`v3.1.0`) — Country × Gender Institutional Reality & Demographic Fidelity

**Goal:** Eliminate Birthseed's largest realism blind spot — gender-blind institutions, unisex mortality tables, dormant `hukou`/caste/statelessness flags, unreliable conscription triggers, and missing country-specific housing/labor traps.

#### 2.1.1 Exact Package & Schema Changes

1. **Pack Data Expansion (`packs/modern-2026/world_earth.yaml` + `packs/world_tables.go`):**
   - Add per-country commercial-open-data columns (all `186` countries, compiled into `SimPackHash`):
     - `wbl_index_0_100`, `wbl_mobility_score`, `wbl_workplace_score`, `wbl_marriage_score`, `wbl_assets_score` (**World Bank WBL**, `CC BY 4.0`)
     - `sigi_family_discrim_0_100`, `sigi_physical_integrity_0_100` (**OECD SIGI**, `CC BY 4.0`)
     - `female_edu_ban_level` (`none|secondary_plus|university_plus`, e.g., `AFG`: `secondary_plus`) & `female_work_ban_scope` (`none|ngo_public|near_total`, e.g., `AFG`, `YEM`)
     - `male_guardianship_tier` (`none|marriage_only|travel_and_marriage|comprehensive`, e.g., `OMN`/`IRN`/`SAU`/`YEM`)
     - `public_religious_dress_law` (`none|mandatory_modesty|assertive_laicite`, e.g., `IRN`, `FRA`)
     - `life_table_qx_male_json`, `life_table_qx_female_json`, `le_male`, `le_female` (**UN WPP 2024**, `CC BY 3.0 IGO`)
     - `mmr_per_100k` (**World Bank WDI `SH.STA.MMRT`**, `CC BY 4.0`)
     - `child_marriage_u18_pct` (**UN DESA World Marriage Data**, `CC BY 3.0 IGO` + **World Bank WDI**, `CC BY 4.0`)
     - `fgmc_prevalence_pct` (country-level aggregate risk tier derived strictly from **OECD SIGI** `CC BY 4.0` & **WHO `data.who.int`** `CC BY 4.0` — zero `RED` MICS/DHS raw files)
     - `mean_age_leave_home_m`, `mean_age_leave_home_f` (**Eurostat `yth_demo_030`**, `CC BY 4.0` + **UN DESA Household**, `CC BY 3.0 IGO`)
     - `housing_institution_flags`: `["hdb_bto_marriage_gate"]` (`SGP`), `["jeonse_deposit_system"]` (`KOR`), `["presale_escrow_risk"]` (`CHN`), `["lollar_freeze_risk"]` (`LBN`), `["str_seasonal_eviction"]` (`HRV`), `["patrilineal_land_bar"]` (`TON`/`PNG`/`KEN_rural`), `["huf_coparcenary"]` (`IND`).
2. **Domain Layer (`internal/domain/modern/`):**
   - **New `gender_institutions_v310.go`:** Pure evaluation helpers (`EvaluateFemaleEducationGate`, `EvaluateFemaleWorkGate`, `EvaluateGuardianshipTravelGate`, `EvaluateLaicitePublicJobGate`, `EvaluateMaternalMortalityTickHazard`, `EvaluateHarmfulPracticeProtectionRisk`). Strict content-safety gate: whenever `ws.ContentFilter == "classroom" || ws.LeaveOutFrightening`, harmful-practice events (FGM/C, forced early marriage) automatically suppress graphic/coercive variants and convert into non-graphic public-health/legal-advocacy resilience beats.
   - **Update `health.go#L455` (`ComputeMonthlyMortalityHazardPrecomputed`):** Select `life_table_qx_male_json` vs `life_table_qx_female_json` by `pc.BiologicalSex` (with `intersex`/`unknown` taking weighted midpoint), reproducing the verified `11.8–13y` male excess mortality gap in `RUS`/`UKR`/`BLR` (`SC-135`) and female centenarian longevity in `ITA`/`JPN` (`SC-143`).
   - **Update `reproduction_v132.go`:** Scale `DeliveryComplicationProb` with country `mmr_per_100k`, settlement rurality (`rural` `1.6x` obstetric transfer delay), and `prenatal_care` adherence; unlock `FertilityPreserved` (elective egg-freezing) for non-transition career actors (`SC-005`).
   - **Update `conscription_v143.go` & `internal/systems/household/conscription_v143.go`:**
     - Fix start-age screening: evaluate `CheckConscriptionCallUp` on tick `0` for Quick-Start/Custom-Birth actors spawned within `[MinAge, MaxAge]` (fixing the live `KOR` Age-18->20 zero-draft miss in `SC-082`).
     - Add post-service **Annual Reservist (`ICT`) Recall** (`SGP`/`ISR`/`CHE`/`KOR`/`FIN`, 1m active duty interrupting work/startups) and **Wartime Martial-Law Male Exit Ban** (`UKR` ages 18–60 during `rus_ukr_war`, gating `relocate`/`apply_visa` outbound and consular passport renewal abroad — `SC-043`, `SC-095`).
   - **Update `subnational_v2150.go` & `statelessness_v2150.go`:**
     - Give `hukou_rural` (`CHN`) real structural teeth: without urban `hukou` conversion (`CmdApplyHukouPoints`), children in Tier-1/2 metros face non-local school-fee surcharges (`3.5x`), public-school slot locks (driving left-behind skip-generation care by living grandparents via relaxed `accept_kinship_guardianship`), and rural-tier `0.35x` pension accrual (`SC-055`, `SC-123`, `SC-194`).
     - Wire caste/stratum (`sc`/`st`/`dalit`) into marriage endogamy family-opinion friction (`SC-154`), rural landlord/credit access, and `IND` Hindu Succession Act coparcenary partition claims (`SC-008`).
     - Add `StatelessCohortOverride string` and `InitialVisaKind string` / `InitialCitizenshipISO3 string` to `LaunchOptions` (`internal/sim/bootstrap.go`, `wire_launch_v260.go`), plus retroactive citizenship-stripping court storylet for `DOM` (`SC-048`) and expired *Bidoon* security-card coercion (`SC-044`).
   - **Work Schedule, Housing & Macro-Institution Extensions (`internal/systems/{career,housing,macro,accounting}`):**
     - **Part-Time FTE Contract (`pc.WorkFTEBps`: `10000` full-time, `6000` 60%, `5000` 50%):** Reduces salary, `BW` load, and Pillar-2 occupational pension accrual proportionally; reduces executive/partner-track promotion log-odds (`-0.85`), modeling the Swiss/European 1.5-earner motherhood penalty (`SC-001`, `SC-072`, `SC-127`).
     - **Employer Health Plan + COBRA / FMLA (`USA` `HealthRegimeMEP`):** Job loss or `>3m` medical leave severs employer health subsidy, triggering an interactive COBRA (`$2,100` scaled/mo) vs ACA exchange vs uninsured choice (`SC-075`, `SC-131`).
     - **Student Loan IDR & 10-Year PSLF (`USA`):** Add `RepaymentPlan` (`standard|idr_10pct|pslf_public`) to student loan contracts (`SC-088`).
     - **Country Housing & Banking Regimes:** `SGP` HDB BTO flat queue (married or age `>=35` singles, `SC-006`, `SC-083`); `KOR` *Jeonse* lump-sum lease deposit + landlord default fraud hazard (`SC-077`); `CHN` off-plan presale mortgage + developer stall risk (`SC-071`); `LBN` sovereign-crisis bank deposit freeze (`FrozenDepositLocal` / 85% *lollar* cash-out haircut, `SC-068`, `SC-130`); `HRV` seasonal STR eviction (`SC-080`); `ARG`/`TUR` parallel street FX & gold-coin hedge (`SC-066`, `SC-067`); `ZAF` Eskom load-shedding uptime drag + private solar/security reliability capex (`SC-073`).
     - **Eurostat/UN DESA Leaving-Home Pressure (`internal/systems/household`):** Calibrate monthly autonomy-desire stress and parental-contribution friction to `mean_age_leave_home_{m,f}` (Nordic `21y` vs Southern Europe `30y`, `SC-079`, `SC-081`) plus `DNK` SU student stipend and `CHN` "full-time child" parental stipend (`SC-085`).

#### 2.1.2 New/Updated `sim.Cmd*` Commands (with `command_schema_gen.go` Enums)

| Command | Payload Fields & `wiregen` Schema | Pre-Click Gate (`UP-71`) |
| :--- | :--- | :--- |
| `CmdSetWorkSchedule` (`set_work_schedule`) | `fte_pct: int` (`Enum: [50, 60, 80, 100]`) | T1 hidden if unemployed or `Age < 18`; T2 blocked if `EmployerAllowsPartTime == false` (`modern.err.part_time_not_offered`). |
| `CmdApplyHukouPoints` (`apply_hukou_points`) | `target_city_id: entity_id` (`DynamicSource: "cities"`) | T1 visible only when `Country == CHN && SocialStratum == hukou_rural`. T2 shows points threshold (`modern.err.hukou_points_insufficient`). |
| `CmdUndergroundStudy` (`underground_study`) | `channel: string` (`Enum: ["home_circle", "radio_online", "foreign_correspondence"]`) | T1 visible only when `EvaluateFemaleEducationGate == blocked` (`AFG`). Carries morality-patrol detection risk. |
| `CmdPetitionGuardianship` (`petition_guardianship`) | `purpose: string` (`Enum: ["travel", "marriage", "employment", "passport"]`), `route: string` (`Enum: ["family_guardian", "sharia_court"]`) | T1 visible only under `male_guardianship_tier != none` for female actors. |
| `CmdManageHealthCoverage` (`manage_health_coverage`) | `plan_kind: string` (`Enum: ["cobra", "aca_marketplace", "uninsured"]`) | T1 visible in `HealthRegimeMEP` when employer plan lapses (`SC-075`, `SC-131`). |
| `CmdSetStudentLoanPlan` (`set_student_loan_plan`) | `loan_id: string` (`DynamicSource: "student_loans"`), `plan: string` (`Enum: ["standard", "idr_10pct", "pslf_public"]`) | T1 visible with active `student_loan:*` in `USA`/`GBR`/`AUS`. |
| `CmdApplyPublicHousingQueue` (`apply_public_housing_queue`) | `scheme: string` (`Enum: ["sgp_hdb_bto", "eu_social_housing", "student_coop"]`) | T1 visible in countries with public housing queues; T2 enforces `SGP` married-or-`Age>=35` rule (`modern.err.sgp_bto_age35_or_married`). |
| `CmdWithdrawFrozenDeposit` (`withdraw_frozen_deposit`) | `amount_local: int64` (`MinInt: 1`), `accept_haircut: bool` | T1 visible only when `FrozenDepositLocal > 0` (`LBN` *lollar* crisis). |
| `CmdElectEggFreezing` (`elect_egg_freezing`) | `clinic_tier: string` (`Enum: ["standard", "private_specialist"]`) | T1 visible for `BioSexFemale` age `22..42`; T2 cash gate (`modern.err.insufficient_funds`). |
| `CmdAcceptKinshipGuardianship` *(updated)* | Add `allow_living_migrant_parents: bool` | Unlocks skip-generation grandmother care for living migrant parents (`SC-123`, `SC-194`). |

#### 2.1.3 Dual-Client UI & UX Home

- **Desktop (Stitch-First Light + Obsidian Dark):**
  - **Life -> Identity & Legal Status Card:** Displays active WBL Legal Rights badges (guardianship, education/work eligibility, *laïcité*, *hukou*, stateless cohort) with click-to-open focused modal for `CmdPetitionGuardianship` / `CmdApplyHukouPoints` / `CmdUndergroundStudy`.
  - **Career Panel:** Inline `Schedule: 100% FTE` pill opening compact `WorkScheduleModal` (shows live salary, `BW`, promotion odds, and Pillar-2 pension delta).
  - **Housing & Finance Panels:** Contextual `HDB BTO Queue`, `*Jeonse* Deposit`, `Presale Escrow Progress`, `COBRA / Coverage`, `IDR / PSLF`, and `Frozen Deposits` status rows (display-first; forms open in fixed-height modals per `UP-72`).
  - **Launch Studio:** Adds `Stateless Cohort` (`7` UNHCR cohorts), `Initial Citizenship`, and `Initial Visa` pickers.
- **TUI (`internal/tui`):** Mirror all controls in `identity_modal.go`, `career` subtab (`[F]` FTE schedule), `housing_modal.go` (BTO/*Jeonse*/Presale), `debt_modal.go` (IDR/PSLF), `health` coverage modal, and `Ctrl+K` Command Palette (`UP-69`).

#### 2.1.4 Verified Commercial Open Datasets Used

- **World Bank WBL** (`GREEN-ATTR`, `CC BY 4.0`) — legal autonomy, mobility, marriage, workplace, assets, pension.
- **OECD SIGI & Family Database** (`GREEN-ATTR`, `CC BY 4.0`) — discriminatory family/physical-integrity social norms, childcare/leave.
- **UNDP HDR / GII** (`GREEN-ATTR`, `CC BY 3.0 IGO`) — gender inequality & human development anchors.
- **UN WPP 2024** (`GREEN-ATTR`, `CC BY 3.0 IGO`) — sex-disaggregated single-year `q_x` life tables (`186` countries).
- **WHO `data.who.int`** (`GREEN-ATTR`, `CC BY 4.0`) & **World Bank WDI** (`CC BY 4.0`) — `SH.STA.MMRT`, `SH.STA.SUIC.P5`, immunization, FGM/C country tiers.
- **UN DESA World Marriage Data & Household Composition** (`GREEN-ATTR`, `CC BY 3.0 IGO`) — SMAM, `<18` early union, extended households.
- **Eurostat `yth_demo_030` & `ilc_lvho*`** (`GREEN-ATTR`, `CC BY 4.0`) — age leaving parental home & tenure overburden.

#### 2.1.5 Determinism, SFC & Coverage Test Contracts

- `TestSexDisaggregatedGompertzRUSMaleGap`: verify `N=2000` cohort median male LE trails female LE by `10–13y` in `RUS` and `3–6y` in `ITA`/`JPN`.
- `TestAFGFemaleSecondaryEducationBanAndUndergroundStudy`: verify `AFG` girl cannot enroll in formal secondary/university (`ActionStatusPrereq` `modern.err.female_edu_banned`) while `underground_study` works deterministically.
- `TestContentFilterSuppressesGraphicHarmfulPractice`: assert zero graphic FGM/child-marriage prompts when `classroom` or `LeaveOutFrightening` is active.
- `TestConscriptionStartAgeKORTrigger`: Age-18 `KOR` male receives mandatory draft call-up within 12 ticks unless explicitly deferred.
- `TestLollarDepositFreezeSFCConservation`: verify `FrozenDepositLocal` haircut posts exact residual to `BankReservesID` with `Ledger.VerifyConservation() == nil`.
- `TestHukouRuralGatingAndPointsConversion`, `TestPartTimeFTEPensionDivergence`, `make check` (`>=85%` coverage, `TestDeterminism -count=5`, EN/RU `l10n` AST gate).

#### 2.1.6 Scenarios Unlocked (`+51 Full`, `-9 Gap`)

- **`Gap -> Full` (`5`):** `SC-016`, `SC-055`, `SC-068`, `SC-071`, `SC-167`.
- **`Gap -> Partial` (`4`, completed in Wave 2/3):** `SC-015`, `SC-022`, `SC-095`, `SC-138`.
- **`Partial -> Full` (`46`):** `SC-001`, `SC-002`, `SC-003`, `SC-006`, `SC-007`, `SC-008`, `SC-010`, `SC-043`, `SC-044`, `SC-048`, `SC-066`, `SC-067`, `SC-070`, `SC-072`, `SC-073`, `SC-075`, `SC-077`, `SC-078`, `SC-079`, `SC-080`, `SC-081`, `SC-082`, `SC-083`, `SC-084`, `SC-085`, `SC-086`, `SC-088`, `SC-091`, `SC-118`, `SC-119`, `SC-120`, `SC-123`, `SC-125`, `SC-126`, `SC-127`, `SC-129`, `SC-130`, `SC-131`, `SC-132`, `SC-135`, `SC-141`, `SC-142`, `SC-143`, `SC-154`, `SC-156`, `SC-194`.

---

### Wave 2 (`v3.2.0`) — Humanitarian Systems, Fragile-State Childhood, Refugee Camps & Informal Economy

**Goal:** Transform low-income, humanitarian, displacement, youth-precarity, informal-sector, and rural-subsistence lives (`PAT-02`, `PAT-03`, `PAT-04`, `PAT-15`, `FAM-18`) from empty or generic salaried shells into deeply authentic, SFC-conserved simulation loops.

#### 2.2.1 Exact Package & Schema Changes

1. **New Isolated System Package `internal/systems/aid` (registered in `internal/sim/engine.go`, zero sibling system imports):**
   - **Live Humanitarian Actors (`internal/domain/modern/aid_actors_v320.go`, `packs/modern-2026/aid_actors.yaml`):**
     - Promote `cohort_ngo_v2150.go` from End-of-Life text into live runtime `AidPresenceComponent` on fragile/disaster/camp cities (`UNHCR`, `UNICEF`, `WFP`, `MSF`, `ICRC`, `LocalCommunityNGO` — using clean generic/verified factual roles without institutional logo/endorsement violations).
     - Monthly operations: mobile vaccination & borehole water drives (reducing `WASH` & `CMNN` infant hazard `0–5`, `SC-014`), nutrition & obstetric-fistula surgical repair clinics (`SC-015`, `SC-138`), school-feeding stipends (`SC-017`), conditional cash transfers (*Bolsa Família*-style attendance gates, `SC-036`), and village aid-liaison grant oversight with district-prefect graft vs transparency-committee audits (`SC-019`).
     - Add playable `humanitarian_aid` career track (`aid_field_assistant` -> `ngo_field_medic` / `camp_logistics_officer` -> `emergency_relief_coordinator` -> `regional_humanitarian_director`) covering `SC-099` and `CAR-48` (6m field rotations, cholera convoy tolls, counterterrorism donor compliance, national-vs-expat pay gap).
   - **Refugee Camps, Asylum Bureaucracy & Mass Expulsion (`internal/domain/modern/camp_asylum_v320.go`):**
     - `CampResidenceState` on `PersonComponent`: `CampID` (`coxs_bazar`, `zaatari`, `dadaab`, `adre_border`, `levant_shelter`, `reception_center`), `RationVoucherPct` (subject to donor cuts), `MovementPermitStatus` (`confined|county_only|urban_self_settled`), `ResettlementQueueMonths`, `CredibilityInterviewStage`, `DublinEurodacISO3`, `TemporaryProtectionKind` (`eu_pesel|col_ppt|none`).
     - Armed-conflict flight interrupts (`UCDP` conflict-zone cities) triggering 72h evacuation triage (`SC-042`, `SC-049`), host-country mass administrative expulsion decrees (`PAK`->`AFG`, `SC-051`), and immigration detention / bond / credible-fear hearings (`SC-052`).
   - **Youth Agency (`Age 8–17`), Runaway Survival & Captivity/Trafficking (`internal/domain/modern/youth_survival_v320.go`):**
     - **Ages 8–15 Household Labor vs Schooling Allocation (`CmdSetYouthHouseholdRole`):** `full_time_school` vs `split_chores_school` vs `child_labor_income` (herding/artisanal mining/brick kiln/piecework), impacting household solvency, literacy, injury hazard, and NGO school-feeding eligibility (`SC-017`, `SC-021`, `SC-023`).
     - **Ages 13–17 Runaway / Unaccompanied Minor Survival:** Unlock `CmdLeaveUnsafeHome` (`Age 13–17`), youth drop-in shelters (`McKinney-Vento` school liaison / LGBTQ+ youth housing / church refuge), informal teen odd jobs, and CPS/foster home capacity & reunification inspections (`SC-020`, `SC-030`, `SC-089`, `SC-124`).
     - **Coerced Captivity / Debt-Bondage Loop (`CaptivityState`):** Models *restavèk* domestic servitude (`SC-020`), brick-kiln *jamadar* wage-advance bondage (`SC-021`), and Mekong cyber-scam walled compounds (`SC-108`) with quota survival, covert escape planning, ransom, or NGO/police raid extraction (strictly gated off in `classroom` / `LeaveOutFrightening` modes).
   - **Informal Economy, ROSCAs & Parallel Brokers (`internal/domain/modern/informal_econ_v320.go`):**
     - **ROSCA (`CompROSCA`):** Country-named rotating savings & credit associations (`ajo` `NGA`, `chama` `KEN`, `gam'iyya` `EGY`, `susu` `GHA`, `tontine` `SEN`, `tanda` `MEX`) — N-member deterministic pool, monthly contribution, payout-slot order, member default risk, shielded from kin-request visibility (`SC-027`, `SC-033`, `SC-039`, `SC-069`, `SC-122`).
     - **Informal Micro-Vending, Scrap/E-Waste & Street FX/*Hawala*:** Unregistered stall/cart inventory (`CmdOperateInformalTrade`), municipal *serenazgo*/*askari* confiscation sweeps, formalization-cliff tax step (`CAR-69`), scrap/e-waste copper/lead-fume sorting (`CAR-70`), unlicensed street FX/*hawala* spread brokerage (`CAR-71`, `SC-035`), and inbound extended-family kin-request ("Black Tax" / *harambee* / *wantok*) interrupts (`SC-024`, `SC-061`, `SC-121`, `SC-122`).
   - **`PAT-15` Subsistence Livelihoods Engine (`internal/domain/modern/subsistence_v320.go`):**
     - Promote `TraditionalLivelihoodID` from a HUD badge into a live `SubsistenceState` component supporting 4 full economic models:
       1. **Smallholder Cash/Staple Crop (`smallholder_farmer`, `maya_milpa`, `andean_quechua_aymara`):** Plot hectares, soil salinity/glacial-water index (slow-onset annual drift), planting input loans, harvest season yield, crop disease/monsoon/El Niño shocks, and women's seed-credit cooperatives (`SC-018`, `SC-025`, `SC-183`, `SC-186`, `SC-189`, `SC-191`, `SC-192`, `CAR-57`).
       2. **Pastoralist & Arctic Herder (`pastoralist_herder`, `mongolian_malchin`, `sami_reindeer`, `maasai_pastoral`):** Herd headcount, hay reserves, *dzud* / rain-on-snow ice-crust mortality shocks, pasture/mining-fence litigation, and cashmere/meat sales (`SC-184`, `SC-185`, `SC-187`).
       3. **Artisanal Coastal Fisher (`artisanal_fisher`, `jeju_haenyeo`):** *Pirogue* boat ownership/fuel, daily catch vs industrial-trawler stock depletion, coast-guard fines, and inshore exclusion advocacy (`SC-190`, `SC-195`).
       4. **Circular Seasonal Guest-Worker & Occupational Disease Hooks:** 8m-on / 4m-off circular seasonal contracts (`SAWP`/`PALM`/Moscow labor patent, `SC-054`, `SC-057`, `SC-060`, `SC-062`), occupational CKDu heat/creatinine screening (`SC-136`), RMG textile asthma (`SC-134`), and mine silicosis/MDR-TB cross-border compensation claims (`SC-137`).

#### 2.2.2 New/Updated `sim.Cmd*` Commands (with `command_schema_gen.go` Enums)

| Command | Payload Fields & `wiregen` Schema | Pre-Click Gate (`UP-71`) |
| :--- | :--- | :--- |
| `CmdAccessAidService` (`access_aid_service`) | `service_kind: string` (`Enum: ["mobile_clinic", "nutrition_voucher", "borehole_committee", "school_feeding", "legal_aid_id", "fistula_surgery"]`) | T1 visible only when city/camp has active `AidPresenceComponent` offering `service_kind`. |
| `CmdCampAction` (`camp_action`) | `action: string` (`Enum: ["collect_rations", "camp_school", "ngo_translator_stipend", "apply_resettlement", "apply_urban_permit", "request_return_grant"]`) | T1 visible only while `pc.CampState != nil && pc.CampState.Active`. |
| `CmdSetYouthHouseholdRole` (`set_youth_household_role`) | `role: string` (`Enum: ["full_time_school", "split_chores_school", "child_labor_income"]`) | T1 visible for `Age 8..15` in low-income/informal households. |
| `CmdLeaveUnsafeHome` (`leave_unsafe_home`) | `destination: string` (`Enum: ["youth_shelter", "kin_couch", "street_encampment", "ngo_refuge"]`) | T1 visible for `Age 13..17` (suppressed in `classroom` mode). |
| `CmdCaptivityAction` (`captivity_action`) | `action: string` (`Enum: ["meet_quota", "smuggle_gps_alert", "negotiate_ransom", "attempt_escape"]`) | T1 visible only while `pc.CaptivityState != nil && pc.CaptivityState.Active`. |
| `CmdJoinROSCA` (`join_rosca`) | `monthly_usd: int64` (`MinMoneyUSD: 10, MaxMoneyUSD: 500`), `cycle_months: int` (`Enum: [6, 10, 12]`), `shield_from_kin: bool` | T1 visible in informal/emerging economies or `BankingTier != formal_bank`; T2 liquidity check. |
| `CmdOperateInformalTrade` (`operate_informal_trade`) | `trade_kind: string` (`Enum: ["street_stall", "piecework_sewing", "scrap_ewaste", "street_fx_hawala", "informal_lending"]`), `working_cap_usd: int64` (`MinMoneyUSD: 20`) | T1 hidden if `Age < 16` or formal full-time executive; T2 capital/permit check. |
| `CmdSubsistenceAction` (`subsistence_action`) | `action: string` (`Enum: ["plant_season", "buy_salt_tolerant_seed", "stockpile_hay", "join_women_coop", "fishing_sortie", "sell_harvest_herd", "defend_water_pasture"]`), `investment_usd: int64` | T1 visible only when `pc.SubsistenceState != nil` (`PAT-15` rural/traditional households). |
| `CmdRespondKinRequest` (`respond_kin_request`) | `request_id: string`, `decision: string` (`Enum: ["send_full", "send_partial", "decline_explain", "decline_firm"]`) | T1 visible when an inbound kin-request exists (`SC-061`, `SC-121`, `SC-122`). |
| `CmdHumanitarianMission` (`humanitarian_mission`) | `action: string` (`Enum: ["deploy_field_mission", "audit_village_grant", "negotiate_checkpoint_convoy", "report_graft_leak"]`) | T1 visible in `humanitarian_aid` career track (`SC-019`, `SC-099`, `CAR-48`). |

#### 2.2.3 Dual-Client UI & UX Home

- **Desktop (Stitch-First Light + Obsidian Dark):**
  - **World -> Humanitarian & Camp Desk (contextual T1 subtab):** Shows active NGO clinics, WFP ration index, asylum/resettlement queue progress bar, and 1-click service actions.
  - **Money -> Informal & ROSCA Panel:** Displays active `Ajo`/`Chama`/`Gam'iyya` cycle wheel (slot position, pooled pot, default risk), informal stall/scrap/FX margin, and inbound Kin-Request badge.
  - **Life -> Subsistence / Youth Agency Card:** Contextual display-first status card for `PAT-15` herd/crop/catch/salinity KPIs or Age 8–17 school-vs-labor status; all multi-field inputs open in focused modals (`UP-72`).
- **TUI (`internal/tui`):** New `aid_camp_modal.go`, `rosca_informal_modal.go`, and `subsistence_modal.go` built on `internal/tui/kit` archetypes + `Ctrl+K` Command Palette (`UP-69`).

#### 2.2.4 Verified Commercial Open Datasets Used

- **UNHCR Refugee Data Finder** (`GREEN-ATTR`, `CC BY 4.0`; filter out third-party IDMC/UNRWA series) — camp demographics, asylum recognition rates, stateless cohorts.
- **UCDP Armed Conflict & GED** (`GREEN-ATTR`, `CC BY 4.0`) — active conflict zones triggering displacement & humanitarian deployments.
- **IOM Missing Migrants Project** (`GREEN-ATTR`, `CC BY 4.0`) — irregular crossing corridor hazards (`SC-046`, `SC-052`, `SC-195`).
- **World Bank PIP & Global Findex** (`GREEN-ATTR`, `CC BY 4.0`) — extreme-poverty consumption deciles, unbanked/mobile-money rates.
- **ILOSTAT** (`GREEN-ATTR`, `CC BY 4.0`) — `child_labour_rate`, `informal_emp_rate`, agricultural/domestic employment shares.
- **KNOMAD / World Bank Bilateral Remittances** (`GREEN-ATTR`, `CC BY 4.0`) — corridor fees & household transfer volumes.
- **WRI Aqueduct Floods & Water Risk** (`GREEN-ATTR`, `CC BY 4.0`) — slow-onset coastal salinization & drought trajectories.

#### 2.2.5 Determinism, SFC & Coverage Test Contracts

- **SFC Conservation:** Every WFP voucher, NGO clinic transfer, ROSCA contribution/payout, informal trade inventory purchase/seizure, and subsistence harvest sale settles strictly against `AidPoolID` / `HouseholdPoolID` / `ROSCAEscrowPoolID` via `ws.Ledger.Transfer`. Verify `Ledger.VerifyConservation() == nil` across 120-tick camp, ROSCA, and pastoralist soaks.
- **Deterministic `SplitRNG`:** All camp ration cuts, ROSCA defaults, *dzud* shocks, and aid audits use dedicated domain tags (`"aid_camp"`, `"rosca_tick"`, `"subsistence_season"`). Verify `TestDeterminism -count=5`.
- **Content Safety:** `TestClassroomFilterDisablesCaptivityAndRunawayGraphicEvents`.
- **Coverage:** `internal/systems/aid >= 85%`, `internal/domain/modern >= 85%`, `internal/sim >= 85%`, EN/RU `packcheck` + Playwright/Electron E2E.

#### 2.2.6 Scenarios Unlocked (`+67 Full`, `-29 Gap`)

- **`Gap -> Full` (`29`):** `SC-014`, `SC-017`, `SC-019`, `SC-020`, `SC-023`, `SC-024`, `SC-030`, `SC-040`, `SC-041`, `SC-042`, `SC-045`, `SC-049`, `SC-051`, `SC-089`, `SC-099`, `SC-108`, `SC-183`, `SC-184`, `SC-185`, `SC-186`, `SC-187`, `SC-189`, `SC-190`, `SC-191`, `SC-192`, `SC-195`, `CAR-48`, `CAR-70`, `CAR-71`.
- **`Partial -> Full` (`38`):** `SC-015`, `SC-018`, `SC-021`, `SC-022`, `SC-025`, `SC-026`, `SC-027`, `SC-028`, `SC-029`, `SC-031`, `SC-033`, `SC-034`, `SC-035`, `SC-036`, `SC-037`, `SC-038`, `SC-039`, `SC-046`, `SC-047`, `SC-050`, `SC-052`, `SC-054`, `SC-057`, `SC-060`, `SC-061`, `SC-062`, `SC-063`, `SC-069`, `SC-121`, `SC-122`, `SC-124`, `SC-133`, `SC-134`, `SC-136`, `SC-137`, `SC-138`, `CAR-57`, `CAR-69`.

---

### Wave 3 (`v3.3.0`) — Bespoke Operational Loops for Generic-Ladder Professions & Crime Depth

**Goal:** Eliminate the "generic salaried ladder" bottleneck across `FAM-01`, `FAM-02`, `FAM-03`, `FAM-04`, `FAM-06`, `FAM-07`, `FAM-11`, `FAM-12`, `FAM-13`, `FAM-14`, `FAM-15`, `FAM-16`, and sharpen the mechanical contrast between solo crime (`FAM-09`) and organized syndicates (`FAM-08`).

#### 2.3.1 Exact Package & Schema Changes

1. **New Isolated System Package `internal/systems/vocation_ops` (zero sibling imports) + `internal/domain/modern/vocation_ops_v330.go`:**
   - Attach a compact `VocationOpsComponent` (`omitempty`) to `PersonComponent` active only while employed in a supported operational track — zero overhead for non-matching actors.
   - **Module A — Policing & Law Enforcement (`FAM-01`: `CAR-01`..`CAR-04`, `SC-112`):**
     - Split `public_safety` into distinct `policing` and `fire_ems_sar` tracks in `packs/modern-2026/careers.yaml` (fixing the absurd `emergency_battalion_chief -> police_commissioner` promotion edge).
     - Add `undercover_narcotics_detective` and `internal_affairs_investigator` roles.
     - Monthly operational state: `ActiveCases []PoliceCase` (48h solvability decay, witness integrity, `BradyList` risk), `UseOfForceReviews`, `PrecinctIntegrity`, `CoverIntegrity` (for deep-cover infiltration with encrypted handler extraction & loyalty-drift tests).
   - **Module B — Fire, EMS & SAR (`FAM-02`: `CAR-05`..`CAR-08`):**
     - Add `wildland_hotshot_crew`, `flight_paramedic`, and `sar_rescue_specialist` roles.
     - 24/48 shift-fatigue & forced-holdover accumulator, structure-fire interior-vs-defensive command interrupts, 14-day seasonal wildland fire rolls, ER "wall-time" medication-error risk, SAR weather-minimum launch checks, and cumulative `CarcinogenLoad` / PTSD wear.
   - **Module C — Military Deployments, ROE, State HUMINT & PMC (`FAM-07`: `CAR-25`..`CAR-28`, `SC-103`, `SC-116`):**
     - Add `state_intel_case_officer`, `sof_combat_medic`, and `pmc_security_contractor` roles.
     - `DeploymentState`: 6–12m combat or UN Peacekeeping (`UNDOF`/`UNIFIL` hard-currency USD stipend, `SC-103`) rotations, ambiguous-target ROE dilemmas, Red-X aircraft safety waivers / UCMJ review (`CAR-26`), VA disability transition rating (`CAR-25`), TS-SCI clearance & foreign HUMINT asset recruitment/exfiltration (`CAR-27`), and penal-colony wartime convict recruitment dilemma (`SC-116`).
   - **Module D — Education, Social Work & Counseling (`FAM-12`: `CAR-45`..`CAR-47`, `SC-169`):**
     - Add `district_superintendent`, `cps_social_worker`, and `addiction_correctional_counselor` roles (`social_work` track).
     - Classroom grade-integrity vs district KPI gaming, union *plaza* patronage vs ghost-payroll whistleblowing (`CAR-45`, `SC-169`); 44-case CPS safety-plan vs emergency-removal triage (`CAR-46`); parolee relapse confidentiality vs mandatory reporting (`CAR-47`).
   - **Module E — Rotational Enclaves, Maritime, Aviation, Trades & Unions (`FAM-11` / `PAT-08`: `CAR-41`..`CAR-44`, `CAR-60`, `SC-094`–`096`, `SC-098`, `SC-100`, `SC-104`, `SC-179`):**
     - `RosterState`: `RosterKind` (`maritime_9on_3off`, `fifo_2on_1off`, `arctic_vakhta_45on`, `high_altitude_7on`, `embassy_hardship_c`), camp lodging/free-meals, spousal home-reentry strain, high-altitude hypoxia / circadian wear, and flag-of-convenience MARPOL bilge-dumping whistleblower beats.
     - **Aviation (`CAR-43`):** Carrier-locked `AirlineSeniorityNumber` (resets on airline change), 6m simulator checkrides, minimum-fuel diversion calls, and binary FAA/EASA Class-1 cardiac grounding.
     - **Diplomacy (`CAR-19`, `SC-104`):** Unlock embassy hardship postings, Dissent Channel cables, and citizen evacuation airlifts directly for active `foreign_service_officer`..`ambassador_policy_director` (no longer locked behind retired `PostOffice.Eligible`).
     - **Trades & Union Leadership (`CAR-41`, `CAR-42`, `SC-179`, `SC-165`):** Fixed-price contractor bid/code-inspection loop; playable Shop Steward / Union Organizer role (`CmdCallStrikeVote`, strike-fund burn, automation-retraining bargaining, climate/labor coalition split).
   - **Module F — Journalism/War Reporting, Algorithmic Gig, Domestic *Kafala* & Nightlife (`FAM-13`/`FAM-16`: `CAR-49`, `CAR-62`..`CAR-64`, `SC-032`, `SC-053`, `SC-064`, `SC-102`, `SC-158`, `SC-162`):**
     - **Journalism/Press Desk:** Source verification, pre-publication SLAPP libel risk, press censorship/blacklists, encrypted citizen-journalism under junta (`SC-158`), freelance war-zone dispatches & local fixer hiring/survival (`SC-102`, `SC-162`, `CAR-49`).
     - **Algorithmic Gig Platform (`CAR-63`, `SC-032`):** Promote `gig_delivery`/`rideshare_driver` with `PlatformRating` (`4.50–5.00`, auto-deactivation `<4.65`), human-less appeals, surge shifts, and per-mile `GarageComponent` transmission wear.
     - **Domestic *Kafala* & Nightlife/Stigma (`CAR-62`, `CAR-64`, `SC-053`, `SC-064`):** Add `domestic_care_worker` (*badante*/live-in nanny) with passport-retention/overtime/embassy-shelter escape loop, and `vip_nightlife_host` with earnings-age cliff and digital-stigma background-check friction.
   - **Module G — Clinical Triage, Courtroom Dockets, Academic Tenure, Quant & Esports (`FAM-03`/`FAM-04`/`FAM-06`/`FAM-10`/`FAM-14`: `CAR-09`..`CAR-16`, `CAR-21`..`CAR-24`, `CAR-39`, `CAR-56`, `SC-139`, `SC-170`–`172`, `SC-174`, `SC-180`):**
     - Clinical OR trauma triage, RVU/charity-care clinic cap, 13-week travel-nurse contracts (`2.8x` pay), public-health outbreak cluster investigation (`public_health_epidemiologist`).
     - Active legal dockets for PD (caseload plea-vs-trial penalty), DA (`Brady` lab disclosure + elected DA race), BigLaw (2,350h billable ledger + 7y up-or-out), and Trial/Appellate Judge (suppression rulings + reversal rate).
     - Academic 6-year up-or-out tenure clock, NIH/NSF grant runway, Phase I–III DSMB toxicity trials, rival-lab scoop race, field-expedition science (`field_expedition_scientist`), and scientific-fraud RIO whistleblowing.
     - Quant pod-shop `-5%` drawdown limit (`CAR-39`); Esports draft/tournament brackets (`CAR-56`); youth athletic boarding academy (`SC-170`, `SC-171`), catastrophic injury career-end (`SC-139`), creator sponsor/algorithm-cliff crises (`SC-172`), and foundation self-dealing fraud hook (`SC-180`).
2. **Solo Crime vs. Syndicate Mechanical Contrast (`internal/systems/crime`, `internal/domain/modern/crime.go`):**
   - **Physical Stolen Loot & Fencing Haircut (`CAR-33`):** Property offenses (`burglary`, `auto_theft`, `smuggling_run`) deposit `StolenLootFaceUSD` instead of instant cash; player must fence via `CmdFenceLoot` (`60–90%` haircut by fence risk tier) with CCTV/forensic lag (`3–18m` delayed trace), zero subordinate-flip RICO exposure.
   - **Solo Con-Artist, Zero-Day Exploit & Syndicate Turf Tax (`CAR-34`..`CAR-36`, `SC-105`–`107`, `SC-109`–`111`, `SC-113`–`115`):** Multi-stage long-con / verification-call beats; independent zero-day bug-bounty vs crypto-drain fork; autonomous local syndicate demanding 40% street-tax / *cobro de piso* extortion from independent earners/farms; RaaS target/hospital-encryption dilemma (`CAR-32`); innocent-bystander WITSEC & multi-year DNA habeas exoneration (`SC-110`, `SC-113`); non-PRK whistleblowing/political asylum defection (`SC-158`, `SC-161`).

#### 2.3.2 New/Updated `sim.Cmd*` Commands (with `command_schema_gen.go` Enums)

| Command | Payload Fields & `wiregen` Schema | Pre-Click Gate (`UP-71`) |
| :--- | :--- | :--- |
| `CmdResolveVocationIncident` (`resolve_vocation_incident`) | `incident_id: string`, `tactic: string` (`Enum: ["by_the_book", "aggressive_fast", "compassionate_waive", "cover_up", "escalate_whistleblow"]`) | T1 visible when active operational docket/shift/case incident is queued. |
| `CmdManageRoster` (`manage_roster`) | `action: string` (`Enum: ["accept_rotation", "extend_hitch", "take_shore_leave", "file_marpol_report", "request_embassy_evac", "decline_red_x_waiver"]`) | T1 visible in rotational/military/diplomatic/aviation tracks. |
| `CmdManageDocket` (`manage_docket`) | `domain: string` (`Enum: ["police_case", "cps_case", "legal_docket", "clinical_triage", "grant_proposal", "press_story"]`), `priority_mode: string` (`Enum: ["thorough", "high_volume", "ethical_stand"]`) | T1 visible in matching regulated/operational career track. |
| `CmdOrganizeLaborAction` (`organize_labor_action`) | `action: string` (`Enum: ["run_shop_steward", "call_strike_vote", "disburse_strike_fund", "negotiate_automation_buyout", "climate_litigation_coalition"]`) | T1 visible for union members (`manage_union` active) or labor/climate tracks. |
| `CmdFenceLoot` (`fence_loot`) | `channel: string` (`Enum: ["street_pawn_quick", "connected_broker", "cross_border_auction"]`), `amount_usd: int64` (`MinMoneyUSD: 50`) | T1 visible when `pc.StolenLootFaceUSD > 0`; T2 shows haircut `%` & forensic trace odds. |
| `CmdSoloExploitOrCon` (`solo_exploit_or_con`) | `kind: string` (`Enum: ["zero_day_bounty", "zero_day_drain", "long_con_setup", "extortion_pay_tax", "extortion_refuse"]`) | T1 visible for matching tech/underworld/solo-crime state. |
| `CmdStateIntelOp` (`state_intel_op`) | `action: string` (`Enum: ["recruit_asset", "dead_drop", "extract_burned_asset", "dissent_cable", "institutional_whistleblow"]`) | T1 visible in `state_intel_case_officer`, `defense`, or `diplomat` tracks. |
| `CmdGigPlatformAction` (`gig_platform_action`) | `action: string` (`Enum: ["work_surge_shift", "appeal_deactivation", "switch_platform", "buy_commercial_insurance"]`) | T1 visible while `gig_delivery` or `rideshare_driver` active. |
| `CmdAttemptDefection` *(updated)* | `route: string` (`Enum: ["prk_broker", "junta_border_exile", "non_extradition_asylum"]`), `use_broker: bool` | Replaces `modern.err.v2190_prk_only` lock; supports `PRK`, `MMR`, `RUS`, `IRN`, and indicted whistleblowers (`SC-158`, `SC-161`). |

#### 2.3.3 Dual-Client UI & UX Home

- **Desktop (Stitch-First Light + Obsidian Dark):**
  - **Career -> Operational Desk Subtab (T1 contextual):** Single polymorphic Stitch card rendering the active track's operational telemetry (Police Caseboard & Cover Meter, Fire/EMS Shift & Fatigue, Military Deployment/ROE, Legal/Clinical Docket Queue, Roster Countdown & Seniority, Newsroom Desk, or Gig Rating Bar) with 1-click incident/docket modals (`UP-72`).
  - **Power -> Underworld:** Split clearly into `Solo Operations & Fence Stash` vs `Syndicate Hierarchy & Rackets`, displaying `StolenLootFaceUSD`, forensic lag timer, and turf-extortion status.
- **TUI (`internal/tui`):** New `vocation_ops_modal.go` (polymorphic per active track) + `fence_loot` sub-view in `crime_modal.go` + full `Ctrl+K` Command Palette parity (`UP-69`).

#### 2.3.4 Verified Commercial Open Datasets Used

- **U.S. BLS OEWS** (`GREEN`, `Public Domain`) — occupational wage percentiles across policing, fire/EMS, pilots, teachers, social workers, journalists.
- **U.S. BJS & FBI UCR/NIBRS** (`GREEN`, `Public Domain`) + **Eurostat `crim_*`** (`GREEN-ATTR`, `CC BY 4.0`) — clearance rates, caseloads, recidivism, wrongful-conviction baselines.
- **UCDP Armed Conflict** (`GREEN-ATTR`, `CC BY 4.0`) — peacekeeping/combat/war-correspondent flashpoint theaters.
- **OurAirports** (`GREEN`, `Public Domain`) & **World Bank LPI** (`GREEN-ATTR`, `CC BY 4.0`) — aviation hubs & maritime port corridors.
- **OECD Time Use & Health Statistics** (`GREEN-ATTR`, `CC BY 4.0`) — shift-work fatigue, clinician/teacher hours.

#### 2.3.5 Determinism, SFC & Coverage Test Contracts

- `TestSoloFenceHaircutVsSyndicateRICOInvariant`: verify solo property crime deposits `StolenLootFaceUSD`, `CmdFenceLoot` transfers `10-40%` net payout with `Ledger.VerifyConservation() == nil` and `0` RICO flip risk.
- `TestVocationOpsTrackIsolationAndDeterminism`: 120-tick determinism soak across all 7 operational modules (`TestDeterminism -count=5`).
- `TestPublicSafetyTrackSplitNoFireToPolicePromotion`: `packcheck` graph check ensuring `emergency_battalion_chief` never promotes to `police_commissioner`.
- `TestAirlineSeniorityResetAndClass1MedicalGrounding`, `TestGigRatingDeactivationCliff`, `TestCoverage >= 85%` on `internal/systems/vocation_ops`.

#### 2.3.6 Scenarios Unlocked (`+78 Full`, `-14 Gap`)

- **`Gap -> Full` (`14`):** `SC-102`, `SC-112`, `SC-116`, `SC-162`, `CAR-03`, `CAR-06`, `CAR-08`, `CAR-23`, `CAR-27`, `CAR-28`, `CAR-46`, `CAR-47`, `CAR-62`, `CAR-64`.
- **`Partial -> Full` (`64`):** `SC-032`, `SC-053`, `SC-064`, `SC-094`, `SC-095`, `SC-096`, `SC-098`, `SC-100`, `SC-103`, `SC-104`, `SC-105`, `SC-106`, `SC-107`, `SC-109`, `SC-110`, `SC-111`, `SC-113`, `SC-114`, `SC-115`, `SC-139`, `SC-158`, `SC-159`, `SC-161`, `SC-165`, `SC-169`, `SC-170`, `SC-171`, `SC-172`, `SC-174`, `SC-179`, `SC-180`, `CAR-01`, `CAR-02`, `CAR-04`, `CAR-05`, `CAR-07`, `CAR-09`, `CAR-10`, `CAR-11`, `CAR-12`, `CAR-13`, `CAR-14`, `CAR-15`, `CAR-16`, `CAR-19`, `CAR-21`, `CAR-22`, `CAR-24`, `CAR-25`, `CAR-26`, `CAR-32`, `CAR-34`, `CAR-35`, `CAR-36`, `CAR-39`, `CAR-41`, `CAR-42`, `CAR-43`, `CAR-44`, `CAR-45`, `CAR-49`, `CAR-56`, `CAR-60`, `CAR-63`.

---

### Wave 4 (`v3.4.0`) — Historical Era Economics, Faith/Closed Enclaves, Alternative Governance & Ultra-Rare Callings

**Goal:** Fix nominal-era economic realism (`1960`/`1980`/`2000` + pre-1960 Decades mod-pack hooks), build the missing `PAT-12` / `FAM-17` faith & closed-enclave layer, add cooperative/royal/central-bank governance & positive-EV advantage economics, and deliver the `FAM-19` Ultra-Rare Callings pack.

#### 2.4.1 Exact Package & Schema Changes

1. **New Isolated System Package `internal/systems/era` + `packs/modern-2026/eras.yaml`:**
   - Replace `internal/sim/birth_era_v290.go`'s rate-only tweak with full historical economic scaling:
     - `EraDeflatorTable` (`1960`, `1980`, `2000`, `2026`, plus extensible `WorldRuleset.EraTables` hook allowing a standalone `decades-1890` Mod SDK v2.4 pack for `1890`–`1959` without bloating `modern-2026`): per-country/regional `NominalCPIDeflator` (e.g., `USA` `1960 = 0.095x`, `1980 = 0.265x`, `2000 = 0.555x`), `HousingPriceToIncomeMult` (`1960 = 0.52x`), `TuitionToWageMult` (`GBR` `1960 = 0.00x` free grant vs `2026` loans), `DBPensionShare`, and historical regime transitions (`1991` post-Soviet command-to-market shock, wage arrears & voucher privatization for `SC-160`).
     - Apply `EraDeflator` consistently across `bootstrap.go` initial cash/wages/rent/property prices AND `ScaleUSDReal2026ToLocal`, eliminating byte-identical `1960 == 2000 == 2026` budgets (`SC-203`).
     - Add **Unrecognized De Facto Territory Overlay** (`world_earth.yaml` city-level `DeFactoPolityID`, e.g., `somaliland` on `world:city:som_hargeisa` with distinct stability `62` vs federal `SOM`, non-recognized passport/SWIFT friction, and *hawala* settlement — `SC-168`).
2. **New Isolated System Package `internal/systems/enclave` + `packs/modern-2026/enclaves.yaml` (`PAT-12` / `FAM-17`):**
   - **Clergy & Monastic Careers (`CAR-65`, `CAR-66`, `SC-146`–`149`):**
     - Add `clergy_monastic` track (`novice_seminarian` -> `parish_clergy` / `monastic_brother_sister` -> `abbot_senior_cleric`), supporting temporary *Vassa* ordination (education/draft bridge in `THA`, `SC-146`), lifelong cloister/Mount Athos *Avaton* vows (zero private assets, *dana*/convent craft economy, dispensation exit cliff, `SC-147`–`149`, `CAR-66`), and congregation tithe/roof/tainted-endowment management (`CAR-65`).
   - **High-Control Closed Enclaves, Shunning & Cults (`SC-144`, `SC-145`, `SC-150`–`153`, `CAR-68`):**
     - `EnclaveComponent`: `EnclaveKind` (`haredi_yeshiva`, `anabaptist_ordnung`, `insular_apostolic`, `underground_house_church`, `high_control_cult`), `ControlLevel` (`0..100`), `SocialExitPenalty` (*Meidung* shunning / *shidduch* family impact / zero secular credit), `RumspringaWindow` (`Age 16–18`), `SurveillanceHeat` (state house-church raids in `CHN`), and founder-mode `CmdFoundMovement` (charismatic-vs-audited-board governance fork, tithing, schism, and ex-member exposé, `SC-151`, `CAR-68`).
     - Defection & Deprogramming (`CmdExitEnclave`): covert ID/savings prep, NGO *OTD*/shelter bridge, deprogramming therapy, and family reconciliation (`SC-144`, `SC-145`, `SC-150`, `SC-152`). Strict `classroom` / `LeaveOutFrightening` safety gating on coercive sect scenes.
3. **Alternative Governance, Business Archetypes & Advantage Economics (`internal/domain/modern/business_archetypes.go`, `internal/systems/{business,politics,hobbies}`):**
   - **New Business Archetypes (`business_archetypes.go`):**
     - `BizArchetypeWorkerCoop` (`worker_cooperative`): `4:1` max pay ratio, one-worker-one-vote assembly votes (shared wage cut vs layoffs), *pago único* seed capitalization, zero VC dilution (`SC-074`, `SC-005`).
     - `BizArchetypeCommercialFarm` (`commercial_farm_ranch`): arable/ranch acreage, planting/harvest P&L, commodity-futures hedging + margin calls, wartime UXO field demining / agroholding lease buyouts (`CAR-58`, `SC-193`).
     - `BizArchetypeMediaConglomerate` (`media_conglomerate`): editorial slant lever shifting `politics` 2D voter blocs by `±4%`, cabinet-kingmaker leverage, and anti-corruption wiretap risk (`SC-163`).
   - **Salaried Nonprofit Executive Director (`CAR-67`):** Add `nonprofit_program_mgr` -> `nonprofit_exec_director` (`nonprofit` track) with 5-month grant runway, donor mission-drift dilemmas, and 501(c)(3)/(4) splits.
   - **Constitutional Monarchy & Central Bank Governor (`internal/systems/politics` + `internal/systems/policy`):**
     - `RoyalHouseBirth` toggle in Launch Studio (for constitutional/semi-constitutional monarchies `GBR`/`ESP`/`SWE`/`JPN`/`NOR`/`TON`): hereditary succession, Sovereign Grant audit, strict political neutrality lock, tabloid scrutiny, abdication, and republican abolition referendum (`SC-012`, `SC-166`).
     - `CentralBankGovernor` appointive office (`r4_cb_gov`): player-controlled `CmdSetPolicyRate` (`±25–150 bps`) directly overriding `policy/system.go`'s Taylor rule, FX reserve intervention, executive-interference independence clash, and bond-market credibility (`SC-011`, `SC-164`, `CAR-20`).
   - **Positive-EV Pro Gambling & Commercial Flipping (`internal/domain/modern/v2130_garage_gambling.go`, `agency_rhythm_sanctuary_v2230.go`):**
     - Unlock `AdvantageGambler` mode when `INT >= 75 && SkillMath/Poker >= 70` (removing hardcoded `-2%..-8%` floor into `+1.5%..+4.5%` skill EV with high variance, Kelly bankroll sizing, and `CasinoHeat` backroom bans — `CAR-72`; strictly suppressed in `classroom` mode).
     - Unlock `LicensedDealerFlip` on `acquire_collection_piece` when actor holds `antique_dealer_permit` (replacing the `65%` resale cap with appraised auction spread `0.70x–1.45x` based on authentication skill — `CAR-72`).
4. **Ultra-Rare Callings Pack (`packs/modern-2026/careers.yaml`, `internal/systems/enclave/rare_callings_v340.go`):**
   - **Antarctic Overwintering Station (`SC-092`, `CAR-73`):** `polar_station_crew` / `antarctic_wildlife_biologist` 12m contracts (8m sealed polar night, Treaty 2,000-ft seabird flight rule, -55°C diesel repair, 30-person cabin psychology).
   - **Humanitarian UXO Demining (`CAR-74`, `SC-193`):** `eod_humanitarian_deminer` (wet-season clay calibration, donor m² quota vs manual-prodding lethality, limb/trauma hazard).
   - **Deep-Sea Saturation Diving & Shipwreck Salvage (`SC-093`, `CAR-75`):** `saturation_diver` (28-day heliox habitat, decompression/osteonecrosis wear) & `marine_salvage_director` ($48k/day vessel charter clock, admiralty *in rem* sovereign-immunity litigation).
   - **Backcountry Fire Lookout & Remote Caretaker (`SC-097`, `CAR-78`, `SC-196`):** `backcountry_fire_lookout` / `remote_caretaker` seasonal contracts + Working Holiday Visa (`working_holiday`) + formal Homemaker spousal-IRA/caregiver pension credit parity (`CAR-78`).
   - **Commercial Deep-Sea Fisher (`CAR-59`):** `commercial_trawler_fisher` (crew-share catch split, 96h quota derby, deck-icing capsize, bycatch compliance).
   - **Master Horologist / Luthier Atelier (`SC-181`, `SC-188`, `CAR-76`):** Commercialize `handbuilt_violin`/`horology_tourbillon` with 3-year patron waitlist, CITES tonewood/forgery authentication, non-kin apprentice succession (`assign_business_heir` extended to apprentices), and fine-motor tremor career risk.
   - **Astronaut & Mars-Analog Pipeline (`SC-101`):** `astronaut_candidate` -> `orbital_mission_specialist` (centrifuge/EVA/8m Arctic analog isolation, flight-surgeon grounding, microgravity bone loss).
   - **Jockey / Sumo *Rikishi* / Stunt Performer (`CAR-77`):** `jockey_stunt_sumo` body-regime track (15-day *basho* unpaid *heya* -> *sekitori* cliff, sauna weight-making dehydration, stunt safety rigging).

#### 2.4.2 New/Updated `sim.Cmd*` Commands (with `command_schema_gen.go` Enums)

| Command | Payload Fields & `wiregen` Schema | Pre-Click Gate (`UP-71`) |
| :--- | :--- | :--- |
| `CmdEnclaveAction` (`enclave_action`) | `action: string` (`Enum: ["take_vows", "serve_congregation", "rumspringa_explore", "hold_underground_service", "plan_covert_exit", "exit_enclave", "dispensation_leave"]`) | T1 visible for enclave members/clergy/monastics. |
| `CmdFoundMovement` (`found_movement`) | `name: string`, `governance: string` (`Enum: ["audited_board", "charismatic_centralized"]`), `tithe_pct: int` (`MinInt: 0, MaxInt: 30`) | T1 visible `Age >= 21`, `CHA >= 65`; T2 seed-cost gate. |
| `CmdSetPolicyRate` (`set_policy_rate`) | `delta_bps: int` (`Enum: [-150, -100, -50, -25, 0, 25, 50, 100, 150]`), `fx_intervene: bool` | T1 visible ONLY when actor holds `r4_cb_gov` office. |
| `CmdRoyalAction` (`royal_action`) | `action: string` (`Enum: ["patronage_tour", "voluntary_tax_pledge", "crisis_address", "abdicate_throne"]`) | T1 visible ONLY for `RoyalHouseBirth` actors. |
| `CmdCoopAssemblyVote` (`coop_assembly_vote`) | `business_id: entity_id` (`DynamicSource: "businesses"`), `proposal: string` (`Enum: ["shared_wage_cut", "patronage_dividend", "reinvest_equipment", "cap_pay_ratio"]`) | T1 visible ONLY for `BizArchetypeWorkerCoop` firms. |
| `CmdRareCallingAction` (`rare_calling_action`) | `calling: string` (`Enum: ["polar_overwinter", "uxo_clearance", "sat_dive_bell", "salvage_charter", "lookout_season", "atelier_commission", "astronaut_analog", "basho_bout", "trawler_derby"]`), `risk_stance: string` (`Enum: ["protocol_safe", "quota_push", "abort_weather"]`) | T1 visible when enrolled in the matching `FAM-19` calling. |
| `CmdAdvantagePlay` (`advantage_play`) | `mode: string` (`Enum: ["kelly_poker", "card_count_session", "authenticated_flip"]`), `stake_pct_bankroll: int` (`MinInt: 1, MaxInt: 25`) | T1 visible when `AdvantageGambler` or `antique_dealer_permit` unlocked (suppressed in `classroom`). |

#### 2.4.3 Dual-Client UI & UX Home

- **Desktop (Stitch-First Light + Obsidian Dark):**
  - **Launch Studio:** Adds `Royal House` toggle (for monarchies), `Enclave Birth` selector (`none|haredi|amish|apostolic`), and live **Era Preview** showing real `1960` vs `2026` scaled starting cash, rent, and tuition.
  - **Politics -> Central Bank & Crown Subtab (T1 contextual):** Live policy-rate MPC dial (`±25–150 bps`), inflation/yield-curve preview, and Crown approval / neutrality gauge.
  - **Life -> Enclave & Calling Card (T1 contextual):** Displays monastic/clergy/cult control & exit readiness, or active `FAM-19` expedition/charter/atelier telemetry; all forms open in modals (`UP-72`).
  - **Business -> Start Business Modal:** Adds `Worker Cooperative`, `Commercial Farm/Ranch`, and `Media Conglomerate` cards with exact governance rules.
- **TUI (`internal/tui`):** New `enclave_modal.go`, `central_bank_modal.go`, and `rare_callings_modal.go` + updated `business_modal.go` and `Ctrl+K` Command Palette (`UP-69`).

#### 2.4.4 Verified Commercial Open Datasets Used

- **Penn World Table 10.01+** (`GREEN-ATTR`, `CC BY 4.0`) — real GDP, capital stock, labor share, price levels `1950–2019+`.
- **Maddison Project Database** (`GREEN-ATTR`, `CC BY 4.0`) — long-run real GDP per capita `1890–2022`.
- **U.S. BLS CPI & Federal FRED** (`GREEN`, `Public Domain` — filtered for zero third-party copyright) — historical nominal CPI deflators & policy rates.
- **CIA World Factbook** (`GREEN`, `Public Domain`) & **Wikidata** (`GREEN`, `CC0 1.0`) — constitutional monarchies, religious shares, autonomous territories.
- **Copernicus ERA5** (`GREEN-ATTR`, `CC BY 4.0`) — polar/mountain/marine weather envelopes.

#### 2.4.5 Determinism, SFC & Coverage Test Contracts

- `TestHistoricalEraDeflatorScaling1960vs2000vs2026`: assert `1960` NYC starting cash & rent are `~9–11%` of `2026` nominal values and `Real 2026` display basis reconciles within `±1%`.
- `TestCentralBankGovernorRateOverridesTaylorRule`: verify `CmdSetPolicyRate` directly moves sovereign yields, mortgage resets, and inflation without SFC leaks.
- `TestWorkerCoopPayRatioAndAssemblyVoteSFC`: verify `4:1` pay cap and patronage dividend conservation.
- `TestEnclaveMonasticZeroPrivateAssetsAndExitCliff`, `TestAdvantageGamblingClassroomSuppressed`, `TestDeterminism -count=5`, `>=85%` coverage on `internal/systems/{era,enclave}`.

#### 2.4.6 Scenarios Unlocked (`+42 Full`, `-33 Gap`)

- **`Gap -> Full` (`32`):** `SC-012`, `SC-074`, `SC-092`, `SC-093`, `SC-097`, `SC-101`, `SC-144`, `SC-145`, `SC-146`, `SC-147`, `SC-148`, `SC-149`, `SC-150`, `SC-151`, `SC-152`, `SC-153`, `SC-160`, `SC-164`, `SC-166`, `SC-168`, `SC-181`, `SC-193`, `CAR-20`, `CAR-59`, `CAR-65`, `CAR-66`, `CAR-68`, `CAR-72`, `CAR-73`, `CAR-74`, `CAR-75`, `CAR-77`.
- **`Gap -> Partial` (`1`):** `SC-202` (1890s–2020s Decades Challenge — `Full` when paired with optional `decades-1890` Mod SDK v2.4 pack; base pack unlocks `1960–2026` scaled multi-gen).
- **`Partial -> Full` (`10`):** `SC-005`, `SC-011`, `SC-163`, `SC-188`, `SC-196`, `SC-203`, `CAR-58`, `CAR-67`, `CAR-76`, `CAR-78`.

---

### Wave 5 (`v4.0.0`) — Persistent NPC Memory Graph, Scenario-Aware Autopilot v2, Living-Town Sandbox & `ADR-0004`

**Goal:** Deliver the capstone relational/emergent simulation upgrades (`NPC Memory Graph`, `Autopilot v2`, `Living-Town Sandbox`) alongside `ROADMAP.md`'s scheduled `ADR-0004` Fullstack Architecture Refactoring.

#### 2.5.1 Exact Package & Schema Changes

1. **Persistent NPC Memory Graph (`internal/domain/modern/npc_memory_v400.go`, `internal/systems/social`):**
   - Add bounded `NPCMemoryLedger` (`<=16` typed `MemoryEdge` records per significant NPC, `omitempty`) recording `Grudge`, `Gratitude`, `GossipWitness`, `BereavementEcho` (calendar-month anniversary spikes), `IdeologicalRift`, and `DisclosureReaction`.
   - **Autonomous Disclosure & Household Intrigue:** Coming-out disclosure event to devout/conservative parents branching deterministically on `Religiosity + GAI + Opinion` into acceptance vs financial cutoff/eviction (`SC-090`); suspicious adult stepchildren hiring PIs & contesting probate (`SC-004`); *siloviki*/*reiderstvo* rival-faction patron betrayal & sibling estate-war blocks (`SC-009`, `SC-013`); second-city secret residence (`SecondaryCityID` + dual-household lease/child tracking for `SC-128`); 12-resident boarding-house roommate roster with grocery/utility/romance/grudge dynamics (`SC-155`).
   - **Genealogy Scale & Trait-Locked Ironman:** Paginated/virtualized 5-generation `QueryFamilyTree` handling `100+` descendants (`SC-206`) with accidental half-sibling encounter checks; `TraitLockedIronman` launch flag (`SC-205`) hard-disabling commands violating active core traits (`honest` blocks crime/bribery, `volatile` forces reckless branches).
2. **Scenario- & Personality-Coherent Autopilot v2 (`internal/sim/autopilot_v2.go`):**
   - Replace flat utility scoring with a 3-layer **Hierarchical Goal Planner**:
     1. **Age-Stage State Machine:** `Infant (0–4)`, `Child (5–12)`, `Teen (13–17)`, `Adult (18–64)`, `Elder (65+)`.
     2. **Scenario Goal Alignment:** Reads active `ScenarioDef.Objectives` & `ScenarioDef.TagWeights` (so `medellin_underworld_kingpin` prioritizes underworld reputation/rackets/syndicates and scores academic thesis defense `-999`).
     3. **Realistic Wealth & Milestone Damping:** Cap autopilot equity/side-hustle churning to human behavioral friction (`1–2` deliberate reallocations/yr), eliminating `26x` 2.75y wealth spikes (`SC-118`, `SC-207`) and adding a true zero-pause `"Documentary Observer"` preset for `RealLives`-style hands-off cradle-to-grave observation (`SC-207`).
3. **New Isolated System Package `internal/systems/town_sandbox` (`SC-208`):**
   - **Multi-Household Living-Town Mode (`LaunchModeLivingTown`):** Seeds `12–30` independent `KindHousehold` families (`<=120` full-budget NPCs) in a chosen town (e.g., `CRI` coastal town) with deterministic `O(H)` monthly tick (`< 4 ms/tick` budget).
   - Background households autonomously earn wages, open local shops/boutique hotels, buy/sell town parcels (driving endogenous town property-tax & gentrification cascades), marry across families, and age across 100+ years into a persistent `TownChronicleArchive`.
   - Extend `CmdSwitchActor` in Living-Town / Sandbox mode to allow switching to **any** living resident (including minors `Age >= 6`) or entering `ObserverMode` (zero active protagonist, town-level macro/zoning/disaster injector).
4. **`ADR-0004` Fullstack Architecture Refactoring (Co-Delivered in `v4.0.0`):**
   - Decompose legacy god-files into `<800 LOC` focused modules: `internal/webui/assets/js/render_center.js` -> `panels/*.js`, `actions.js` -> `actions/*.js`, `internal/sim/queries_actions.go` -> `queries_actions_*.go`. Enforce file-size and `depguard` ceilings in CI.

#### 2.5.2 New/Updated `sim.Cmd*` Commands (with `command_schema_gen.go` Enums)

| Command | Payload Fields & `wiregen` Schema | Pre-Click Gate (`UP-71`) |
| :--- | :--- | :--- |
| `CmdDiscloseIdentity` (`disclose_identity`) | `target_id: entity_id` (`DynamicSource: "family"`), `topic: string` (`Enum: ["orientation_gender", "belief_change", "secret_family", "career_defiance"]`) | T1 visible when actor has undisclosed identity/secret toward living kin (`SC-090`). |
| `CmdMaintainSecondHome` (`maintain_second_home`) | `city_id: entity_id` (`DynamicSource: "cities"`), `secret: bool`, `tier: string` (`Enum: ["studio", "apartment_1br", "family_home"]`) | T1 visible `Age >= 18`; T2 affordability check (`SC-128`). |
| `CmdBoardingHouseAction` (`boarding_house_action`) | `action: string` (`Enum: ["call_house_meeting", "audit_utility_pool", "become_caretaker", "evict_problem_tenant"]`), `target_id: entity_id` | T1 visible when `HousingMode == intentional_cohousing` (`SC-155`). |
| `CmdTownSandboxAction` (`town_sandbox_action`) | `action: string` (`Enum: ["seed_household", "toggle_observer_mode", "inject_town_shock", "set_zoning_policy"]`), `shock_kind: string` (`Enum: ["airport_boom", "boutique_gentrification", "hurricane", "factory_closure"]`) | T1 visible ONLY in `LaunchModeLivingTown` or `SandboxMode` (`SC-208`). |
| `CmdSwitchActor` *(updated)* | `target_actor_id: entity_id`, `allow_minor: bool` | Unlocks minor (`Age >= 6`) rotational play strictly inside `LaunchModeLivingTown` / `SandboxMode` (blocked in Ironman). |
| `CmdToggleAutopilot` *(updated)* | `preset: string` (`Enum: ["balanced", "cautious", "ambitious", "personality_driven", "underworld", "documentary_observer"]`) | Adds zero-pause observer preset & scenario-aware policy (`SC-207`). |

#### 2.5.3 Dual-Client UI & UX Home

- **Desktop (Stitch-First Light + Obsidian Dark):**
  - **People -> Relationship Dossier:** Adds `Memory & Grudges` timeline strip (`<=5` visible echoes), `Disclose...` action button, and virtualized 100+ descendant Family Tree canvas zoom/search (`SC-206`).
  - **Launch Studio -> Living Town Tab (`SC-208`):** Household count (`12–30`), town picker, `Observer Mode`, and `Trait-Locked Ironman` toggle (`SC-205`).
  - **Town Overview Panel (T1 Living-Town mode):** Household roster table with 1-click `Switch Household`, town gentrification/property-tax sparkline, and Town Chronicle filter.
- **TUI (`internal/tui`):** Updated `family_tree_modal.go` (paginated search), `drawer.go` NPC memory echoes, new `town_sandbox_modal.go`, and `Ctrl+K` Command Palette (`UP-69`).

#### 2.5.4 Verified Commercial Open Datasets Used

- **OECD Better Life Index & Eurostat Quality of Life (`ilc_pw*`)** (`GREEN-ATTR`, `CC BY 4.0`) — social trust, loneliness, and neighborhood cohesion calibration.
- **Global Human Settlement Layer (GHSL) & WorldPop** (`GREEN-ATTR`, `CC BY 4.0`) — town density and demographic age-structure seeding for Living-Town households.
- **World Happiness Report Aggregate Tables** (`GREEN-ATTR`, `CC BY 4.0`) — cross-country well-being baselines for documentary observer runs.

#### 2.5.5 Determinism, SFC & Coverage Test Contracts

- `TestLivingTown30Households100YearSoakAndPerf`: assert `StepOneTick < 10 ms/tick` (including town scheduler), `Ledger.VerifyConservation() == nil` across all 30 households, and bit-exact `TestDeterminism -count=5`.
- `TestAutopilotV2UnderworldNeverWritesThesis`: run `medellin_underworld_kingpin` for 60 ticks on autopilot; assert `>0` underworld actions and `0` academic thesis defenses.
- `TestAutopilotV2WealthEnvelope`: assert Age 18–21 `FIN`/`ITA` and 3-gen `USA` autopilot runs stay within calibrated `tools/balance -autopilot-mc` P50/P90 envelopes (zero `26x` spikes).
- `TestTraitLockedIronmanEnforcesCommandMask`, `TestNPCMemoryGrudgeAndAnniversaryDeterminism`, `internal/systems/town_sandbox >= 85%` coverage, full `make check` + Playwright + Electron E2E.

#### 2.5.6 Scenarios Unlocked (`+10 Full`, `-1 Gap`)

- **`Gap -> Full` (`1`):** `SC-208` (Autonomous Living-Town Multi-Family Ecosystem Sandbox).
- **`Partial -> Full` (`9`):** `SC-004`, `SC-009`, `SC-013`, `SC-090`, `SC-128`, `SC-155`, `SC-205`, `SC-206`, `SC-207`.
- **Remaining Intentional `Partial` (`1`):** `SC-202` (1890s–1959 historical eras provided via official `decades-1890` Mod SDK v2.4 pack).

---

## 3. Master Prioritization & Effort/Impact Matrix

| Wave | Version | Eng. Effort | New Systems / Packages | Scenarios -> `Full` | ROI (`Full` / Dev-Week) | Primary Technical Risk & Mitigation | Recommended Sequencing |
| :--- | :---: | :---: | :--- | :---: | :---: | :--- | :--- |
| **Wave 0** | `v3.0.1` | **S** (`1–2w`) | None (bugfixes + `wiregen` + license guard) | `+3` *(+20 stabilized)* | **Critical Gate** | Zero risk; closes P0 Treasury exploit, broken Desktop buttons, and `RED` `IPU Parline` legal exposure immediately. | **Execute First (Immediate Release)** |
| **Wave 1** | `v3.1.0` | **M/L** (`4–5w`) | Extend `health`, `household`, `career`, `housing`, `migration` | **`+51`** | **Highest (`~11/w`)** | Balance drift from sex-split mortality & WBL gates; mitigate via `tools/balance -calibrate-ci` (`N=10,000`) & `classroom` filter matrix. | **Execute Second (Highest Realism ROI)** |
| **Wave 2** | `v3.2.0` | **L** (`5–6w`) | `internal/systems/aid` | **`+67`** | **Highest (`~12/w`)** | SFC leaks across ROSCAs, camps & aid pools; mitigate with explicit `AidPoolID`/`ROSCAEscrowPoolID` ledger accounts and 120-tick conservation soaks. | **Execute Third (Unlocks Global South & `PAT-02`/`04`/`15`)** |
| **Wave 3** | `v3.3.0` | **XL** (`6–8w`) | `internal/systems/vocation_ops` | **`+78`** | **High (`~11/w`)** | UI bloat across 10+ tracks; mitigate via single polymorphic `Operational Desk` card & T1 contextual gating so only the active career renders controls. | **Execute Fourth (Unlocks `64/78` Careers to `Full`)** |
| **Wave 4** | `v3.4.0` | **L** (`5–6w`) | `internal/systems/era`, `internal/systems/enclave` | **`+42`** | **Medium-High (`~7.5/w`)** | Historical deflator edge cases across redenomination & `v1.0.0`/`v2.0.0` golden saves; mitigate by pinning `EraDeflator = 1.0` for `2026` saves & adding `TestHistoricalEraDeflatorScaling`. | **Execute Fifth (Completes `78/78` Careers & `PAT-12`/`16`)** |
| **Wave 5** | `v4.0.0` | **XL** (`6–8w`) | `internal/systems/town_sandbox` + `ADR-0004` refactor | **`+10`** | **Foundational** | `StepOneTick` latency with 30 autonomous households; mitigate with `O(H)` lightweight household tick budget (`<4 ms/tick`) and benchmark gate in `make bench`. | **Execute Sixth (Co-shipped with `ADR-0004` ahead of `v5.0.0+` Waves O–R)** |

### Summary Governance Invariants Across All 6 Waves
1. **Zero `depguard` Violations:** Every new system lives under `internal/systems/*` and imports strictly `internal/kernel`, `internal/domain/modern`, and `internal/statsdb`.
2. **Zero `RED` Datasets:** Every empirical parameter traces exclusively to `GREEN` (`Public Domain`/`CC0`/`Unicode-3.0`) or `GREEN-ATTR` (`CC BY 4.0`/`CC BY 3.0 IGO`/`OGL v3.0`) publishers cataloged in [`05_commercial_open_datasets_catalog.md`](file:///home/dolf/Projects/dolfbarr/worldline/docs/research/global_life_simulation/05_commercial_open_datasets_catalog.md), enforced by automated `packcheck` allowlist gates.
3. **100% Dual-Client & `UP-69`/`UP-71`/`UP-72` Parity:** Every command ships with generated `wiregen` `Enum`/range schemas, bilingual `modern.err.*` codes, T1/T2 pre-click gating, Stitch-approved Light/Dark Desktop UI (display-first panels + modal forms), Bubble Tea TUI modals, and `Ctrl+K` Command Palette reachability in the same PR.
4. **Backward Compatibility & Performance:** All new component fields are `omitempty`, golden save corpora (`v1.0.0`, `v2.0.0`, `v3.0.0`) load cleanly with zero migration breaks, `StepOneTick` stays `<10 ms/tick`, and `make check` enforces full per-package coverage and `TestDeterminism -count=5`.
