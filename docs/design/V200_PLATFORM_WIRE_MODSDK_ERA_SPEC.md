# Worldline `v2.0.0` Platform Architecture Technical Specification
**Mod Pack SDK (`--pack-dir`), Complete `wire` JSON-RPC / WebSocket Server & Era / Sci-Fi Kernel Separation**

- **Target Release:** `v2.0.0` (Platform Architecture Milestone; builds on `v1.0.0` GA baseline at `internal/sim/engine.go:18`, `SimVersion = "1.0.0"`, `SnapshotFormatVersion = 3`, `WorldDataSchemaVersion = 3`, Go `1.27`, pure-Go `CGO_ENABLED=0`)
- **Upstream ADRs & Specs:** [`ADR-0001-universal-kernel.md`](../architecture/ADR-0001-universal-kernel.md), [`ADR-0002-storage-i18n-wire.md`](../architecture/ADR-0002-storage-i18n-wire.md), [`GOLDEN_SAVE_MIGRATION_SPEC.md`](GOLDEN_SAVE_MIGRATION_SPEC.md)
- **Architectural Invariants:** Zero kernel rewrites; 100% bit-exact determinism on `modern-2026` (`TestDeterminism -count=5`); zero regression on `v1.0.0` golden saves; strict adherence to `.golangci.yml` `depguard` isolation DAG; `VerifyConservation()` every tick.

---

## 1. Verified Platform Readiness Audit (Exact Code Anchors)

### 1.1 `internal/sim/wire` & Engine Surface Audit

`internal/sim/wire/dto.go` (159 LOC) and `internal/sim/wire/dto_test.go` (27 LOC) currently provide only a minimal TUI-facing subset of transport types:

| Existing Symbol | Anchor | Verified Gaps Blocking Web / Godot Clients |
| :--- | :--- | :--- |
| `MoneyDTO`, `NewMoneyDTO` | `internal/sim/wire/dto.go:10-23` | Correctly encodes `kernel.Amount` (`int64`) as JSON string `minor_units`, tested for `2^53+1` (`dto_test.go:12-27`). **Used in only 1 DTO field (`TickDeltaDTO.NetWorthUSD`) across the entire codebase.** |
| `LocalizedText`, `DeltaLineDTO`, `OddsFactorDTO`, `OddsBreakdownDTO` | `dto.go:26-51` | Ready for reuse; `DeltaLineDTO` lacks optional structured `MoneyDTO` for client-side charts/sorting. |
| `ActionAvailabilityStatus`, `ActionPreviewDTO` | `dto.go:54-83` | Ready for reuse; lacks optional `RequiredMoney *MoneyDTO` (currently pre-formatted string `CostText`). |
| `TickDeltaDTO` | `dto.go:87-103` | Hardcodes `NetWorthUSD MoneyDTO` (`json:"net_worth_usd"`, `engine.go:440`). Missing `WireVersion`, `TimelineID`, `ActiveActorID` (string-encoded `uint64`), `PausedReason`, `Notice`, `HeadInterrupt *InterruptDTO`, `OpportunitiesCount`, `CashLocal MoneyDTO`, `AgeYears`, `Alive`. |
| `LocaleCatalogDTO` | `dto.go:106-110`, `engine.go:482-498` | `Engine.LocaleCatalog` flattens plural entries to `entry.Forms[i18n.PluralOther]` (`engine.go:487-489`), silently dropping `one`/`few`/`many` CLDR plural forms, `Gender`, `Prep`, and `Cases` needed by rich clients. |
| `LifeBook*DTO` (4 structs) | `dto.go:113-159` | Ready for reuse (`Engine.QueryLifeBook`, `chronicle_bridge.go:168`). |

**Quantified Missing Wire Contract Surface:**
1. **No Protocol Envelope / Handshake / Transport:** Zero `WireVersion` constant, zero JSON-RPC 2.0 framing, zero HTTP/WebSocket server, zero auth/session handling. `go.mod` has zero WebSocket dependencies (`go.mod:5-14`).
2. **Un-tagged & JS-Unsafe Query Views (39 of 40 `Query*` methods):**
   - `internal/sim` exposes **40 `Engine.Query*` methods** across 17 files (`queries.go` [15], `queries_education.go` [6], `simlod.go` [3], `queries_v0213.go` [2], `commands_business_v0202.go` [2], plus 1 each in `queries_actions.go`, `queries_cashflow.go`, `queries_civic.go`, `queries_crime.go`, `queries_estate_v133.go`, `queries_identity_v131.go`, `queries_migration.go`, `queries_reproduction_v132.go`, `queries_retirement.go`, `queries_v0212.go`, `commands_techwaves.go`, `chronicle_bridge.go`) plus `InspectActorStat` (`queries.go:1486`), `DiffTimelineInputs` / `DiffStoredTimelines` (`diff.go:71,127`), and `ExportBiography` / `ExportLifeReviewMarkdown` / `ExportDossierMarkdown`.
   - Only `QueryLifeBook` returns a `wire.*DTO`.
   - **12 of 13 `internal/sim/queries*.go` files have zero `json:"..."` tags** (and `diff.go:46-67` `TimelineDiffDTO` has zero `json` tags). Only `queries_cashflow.go:13-36` defines `json:` tags, and it emits raw `int64` `kernel.Amount` (`amount_local`, `total_gross_inflow`, etc.).
   - Across `queries*.go` and `simlod.go`, **229 struct fields expose raw `kernel.Amount` (`int64`)** (110 in `queries.go`, 19 in `queries_cashflow.go`, 16 in `simlod.go`, 15 in `queries_estate_v133.go`, 14 in `queries_migration.go`, 13 in `queries_education.go`, 12 in `queries_retirement.go`, 9 in `queries_crime.go`, 7 in `queries_civic.go`, 5 in `queries_actions.go`, 4 in `queries_reproduction_v132.go`, 4 in `queries_v0213.go`, 1 in `queries_v0212.go`), alongside `kernel.EntityID` / `kernel.ContractID` (`uint64`). Raw JSON numbers truncate silently in JS/TS/GDScript float64 above $2^{53}-1$ (`9,007,199,254,740,991`), which occurs in UHNW net worth and pre-redenomination hyperinflation balances.
3. **Full Command Catalog Unexposed on Wire:**
   - **157 commands** are registered via `RegisterCommand` across 31 files in `internal/sim/` (`v1.0.0` baseline: 4 core built-ins in `commands.go:318-321` + 153 modern commands wired in `bootstrap.go:496-515`; plus `v1.1.0`–`v1.6.0` additions).
   - Legacy wire name invariant: `CmdFamilyPlan = "modern:family_plan"` (`commands_reproduction_v132.go:18`) is the sole namespaced command string vs 156 bare snake_case strings; preserve verbatim for backwards compatibility and expose via discovery RPC.
4. **Zero `IdempotencyKey` & `ExpectedSeq` Enforcement:**
   - `kernel.CommandEnvelope` (`internal/kernel/snapshot.go:40-48`) defines `IdempotencyKey`, `TimelineID`, and `ExpectedSeq`, but `Engine.Apply` (`internal/sim/commands.go:251-284`) never reads or validates any of them.
   - `internal/storage/migrations.go:47-54` (`command_log`) has no `idempotency_key` column, and `TimelineStore.RecordTurn` (`internal/storage/timeline.go:288-344`) performs plain `INSERT INTO command_log(timeline_id, seq_no, tick, cmd_type, payload_json)`.
5. **No Structured Wire Error Codes:** `Engine.Apply` returns raw Go sentinel errors (`ErrPendingInterrupt`, `ErrUnknownCommand`, `ErrInvalidCommand`, `*ActionBlockedError`) or localized text via `FormatCommandError` (`internal/sim/error_l10n.go:15-24`) without stable machine-readable error codes.
6. **DAG Constraint (`.golangci.yml:130-139`):** `wire_isolation` prohibits `internal/sim/wire/**` from importing `internal/systems`, `internal/storage`, or `internal/tui`. Therefore, `internal/sim/wire` MUST stay a pure schema/DTO/codec package (importing only `internal/kernel` + stdlib), and the RPC/WS server runtime MUST live in a dedicated sibling package `internal/server`.

---

### 1.2 Pack Loader, `packcheck` & CLI Wiring Audit

| Component | Anchor | Verified Current State & Blockers |
| :--- | :--- | :--- |
| Disk loader exists, unwired | `packs/loader.go:543-545` | `LoadFromDir(rootDir string, packDirs []string)` already wraps `LoadFromFS(os.DirFS(rootDir), packDirs)`. |
| CLI ignores disk packs | `cmd/worldline/main.go:26-153,234-247,316-331` | Zero `--pack-dir`, `--packs`, `--serve`, or `packcheck` subcommand. All 3 modes (`run:149`, `runHeadless:240-242`, `runBatch:319`) call `sim.NewModernEngine` / `sim.NewPlayableModernEngine`, which hardcodes `packs.LoadEmbeddedModern()` (`internal/sim/bootstrap.go:74`). |
| Single-root `fs.FS` | `packs/loader.go:350-367` | `LoadFromFS` takes one `fs.FS`, preventing a user disk mod from declaring `depends_on: [modern-2026]` against embedded `packs.EmbeddedFS` (`packs/embed.go:7-8`). |
| Minimal `PackManifest` | `packs/loader.go:27-32` | Contains only `ID string`, `Version int`, `DependsOn []string`, `Calendar *kernel.CalendarDef`. Lacks SemVer constraints, `engine_compat`, `kind` (`scenario`/`mod`/`locale`), `reserve_currency`, `languages`, `ruleset`, `worlddata`, and `tombstones`. |
| Duplicate-ID override failure | `packs/loader.go:450-477` | `storylets.yaml` (`:453-463`) and `mncs.yaml` (`:467-477`) hard-fail on duplicate IDs across layers, blocking mods from tuning existing storylets/MNCs; meanwhile `Bilateral` (`:425`) appends unsorted without deduplication (making `SimPackHash` at `:663` order-sensitive to duplicate bilateral edges). |
| Hardcoded `en`/`ru` locale loader | `packs/loader.go:478-502` | Loops strictly over `[]string{"en", "ru"}` and `[]string{lang+".yaml", "chronicle_"+lang+".yaml"}`; community translations (`de`, `fr`, `es`, `ja`, `zh`) are ignored. |
| Modern-hardcoded `packcheck.go` | `packs/packcheck.go:11,75-91,209-220,456-468,556-643` | Directly imports `internal/domain/modern`; hardcodes `en`/`ru` mandatory parity and `checkRUUntranslatedASCII` (`:747-798`); clamps `LifeExpectancy` to `[40, 100]` (`:218`), `IncomeGini` to `[0.20, 0.70]` (`:209`), `WealthGini` to `[0.40, 0.95]` (`:212`); hardcodes 7 Earth `RequireRegions` (`:456-463`) and `RequireMonthIn` `1..12` (`:464-468`, ignoring `b.Calendar.TicksPerYear`). |
| Modern-hardcoded `packcheck_sync.go` | `packs/packcheck_sync.go:13-16,178-194,216,512-607` | Hardcodes `186` countries, `1,116` cities, `"modern:country:"` DefID prefix (`:216`), exact 2026 partition counts (`40/13/74/49/10`, `27/49/110`, `34/68/84`, `16/56/71/43`, `40/21/26/99`), and `PHL`-only `DivorceCivilBanned` (`:576-578`). |
| Missing disk security limits | `packs/loader.go:543-558` | No max YAML file size, no total pack byte budget, no symlink-escape protection (`os.DirFS` follows symlinks inside the tree unless constrained by `os.OpenRoot`). |

---

### 1.3 Quantified Inventory of Hardcoded Modern-World Assumptions Blocking Historical & Sci-Fi Packs

#### A. Reserve Currency (`"usd"`) & US CPI Coupling
- **Kernel (`internal/kernel/ledger.go`):** `const ReserveCurrency ResourceID = "usd"` (`:23`), `FXFlowState.{DecayedNetFlowUSD, TickVolumeUSD}` (`:48-49`), `ConvertToUSD` (`:189-202`), `orderedCurrencies` (`:426`, prioritizes `ReserveCurrency`).
- **Domain (`internal/domain/modern/` — 12 direct sites across 5 files):**
  - `scale.go:50-91`: `USCPIIndex` scans for `cc.ISO3 == "USA"`; `ScaleLocalReal2026` & `ScaleUSDReal2026ToLocal` anchor all real-unit scaling to 2026 USD + US CPI.
  - `pricing.go:147,152-168,714`: duplicate `usCPIIndexFromState`, hardcoded `$6,000/mo` (`600_000.0 * usCPI`) PPP wage denominator, `kernel.ReserveCurrency`.
  - `world_helpers.go:125-343,520-559`: `ComputeLiquidUSD`, `EstimateNetWorthUSD`, `ComputeLockedTrustFundsUSD` (literal `"usd"` `:343`), `WithholdIncomeTaxForIncome` (hardcoded `"USA"` citizenship-based FEIE/FTC + literal `"usd"` `:531,537`).
  - `wealth_v0205.go:45-46,177,190,208`: hardcoded `AngelMinNetWorthUSD`, `LPMinNetWorthUSD`, literal `"usd"`.
  - `pension.go:393,447,515,636` & `bankruptcy.go:207`: `kernel.ReserveCurrency` & literal `"usd"`.
- **Systems (`internal/systems/` — 14 direct sites across 9 files):**
  - `macro/system.go:40-53,148` (reserve anchor lookup by `cc.Currency == kernel.ReserveCurrency`, default `usCPI=0.025`, `usRate=0.04`); `macro/shocks.go:302`; `simlod/system.go:105` (`c.CurrencyCode != "USD"`); `accounting/system.go:599,627,636` (offshore yield debits `usdTreasuryID`); `accounting/wealth_v0205.go:163`; `crime/system.go:42` (`p.Currency != "usd"` redenom guard); `legal/civil_lawsuits_v0213.go:15,245,266-267`; `household/system.go:1079` (`"usd"`); `social/dating_funnels.go:259` (`"usd"`).
- **Sim (`internal/sim/` — 158 occurrences across 27 files):** `engine.go:440`, `bootstrap.go:1975-1984` (`globalBenchmarkSpecs` with `WRLD`/`US500`/`EURX`/`XAU`/`CRYP`), `currency_display.go:27-36` (8 hardcoded modern currencies + `"$"`), `queries*.go`, `commands_*.go`, `autopilot*.go`, `diff.go`, `lifereview.go`, `runlog.go`.

#### B. Gregorian / 2026 Epoch / 12-Tick Calendar Coupling
- `internal/kernel/clock.go:16-24,109-119`: `DefaultMonthlyCalendar()` hardcodes `StartYear: 2026, TicksPerYear: 12, UnitName: "month", TicksPerQuarter: 3`; `FormatLang` special-cases `TicksPerYear == 12` (`YYYY-MM (Qn)` / `(n кв.)`) with no era label or custom sub-unit names.
- `internal/kernel/types.go:59-90`: `TurnCadence` (`1m`/`3m`/`12m`) and `ParseCadence` reject custom tick cadences (e.g., `1t`/`5t`/`10t` for 10-cycle Sci-Fi years).
- **Hardcoded `/12.0` and `*12` bypassing `ws.Clock.Calendar.TicksPerYear`:** `macro/system.go:132,194,195`; `macro/shocks.go:164,165,169`; `simlod/system.go:93,94,99,106,109,113,130`; `household/system.go:960,2214,2622`; `household/wealth_family.go:70`; `household/tax_visibility.go:37`; `household/conscription_v143.go:257,264`; `health/system.go:634,678`; `techwaves/system.go:24-64,121` (hardcoded 4 modern waves: `ai_automation` @ 0, `clean_energy` @ 60, `biotech_longevity` @ 120, `orbital_defense` @ 216); `sim/bootstrap.go:727-735,759`; `packs/packcheck.go:464-468`.

#### C. Complete Inventory of Hardcoded Go ISO3 Lookup Tables & Modern DefID Checks
**27 Go static country/ISO3 registries** across `internal/domain/modern/` (24 files), `internal/statsdb/` (3 files), plus `internal/storage/fullearth*.go` (3 files):

| # | File & Line Anchor | Symbol(s) | Hardcoded Scope |
| :-: | :--- | :--- | :--- |
| 1 | `internal/domain/modern/identity_family_law.go:144,552` | `identityFamilyLawByISO3`, `isGlobalHubOrMetro` | 186 ISO3s + `"modern:city:"` prefix |
| 2 | `internal/domain/modern/civic.go:76` | `civicProfileByISO` | 186 ISO3s (V-Dem civic tracks) |
| 3 | `internal/domain/modern/governance.go:34,104,163` | `curatedGovernanceByISO`, `sentencingTierByISO`, `rehabilitativeRegionISO` | 119 ISO3 tokens (WGI/TI/sentencing) |
| 4 | `internal/domain/modern/health_country.go:29` | `countryHealthTable` | 186 ISO3s (WHO regimes, OOP, sick leave) |
| 5 | `internal/domain/modern/pension.go:41,79,141` | `curatedPensionPolicies`, `countryWrapperArchMap`, `totalizationBlocISOs` | 94 ISO3 tokens (35 national wrappers) |
| 6 | `internal/domain/modern/welfare.go:105` | `countryWelfareTierMap` | 63 ISO3 tokens (5 welfare tiers) |
| 7 | `internal/domain/modern/tuition_tiers.go:97,185,648,1504` | `All186MaxUniTierMap`, `curatedCountryTuitionProfile`, `derivedRegionalTuitionProfile`, `waiverTagForISO3` | 186 ISO3s (102 explicit literals) |
| 8 | `internal/domain/modern/conscription_v143.go:98-100` | `countryConscriptionPolicies` (`buildCountryConscriptionPolicies`) | 186 ISO3s (40/21/26/99 tiers) |
| 9 | `internal/domain/modern/languages_v140.go:54,123` | `macroLanguageRegistry`, `countryLanguageSpecs` | 186 ISO3s + 22 macro-languages |
| 10 | `internal/domain/modern/religion.go:188,197,206,260,465,517` | `churchTaxRules`, `countryReligionProfiles`, `heritageReligionConditional`, `cityReligionConditional` | 186 ISO3s + `modern:city:{lagos,berlin,frankfurt}` (`:522-525`) |
| 11 | `internal/domain/modern/relationships_v121.go:94` | `maritalLawByISO3` | 186 ISO3s (incl. `PHL` civil divorce ban) |
| 12 | `internal/domain/modern/estate_v133.go:91,178,188,197` | `forcedHeirshipByISO3`, `estateExemptionUSDByISO3`, `SupportsCivilWillOptOut`, `NapoleonicTwoChildReserve` | 66 ISO3 literals |
| 13 | `internal/domain/modern/mobility_v140.go:33,85,92,100,110,125` | `mobilityBlocMembers`, `dualCitizenshipDisallowed`, `tier{1,2,4}Passports`, `goldenVisaSpecs` | 74 ISO3 literals |
| 14 | `internal/domain/modern/mobility_v141.go:22,32,155,170,267,279` | `oecdOrDevelopedISO`, `StudentWorkPolicyForISO`, `PostStudyWorkMonthsFor`, `IntlTuitionMultForISO`, `WHVPartnerGroup`, `whvAge35Extended` | 31 ISO3 literals |
| 15 | `internal/domain/modern/mobility_v142.go:24,34,43,52,66,121,185,253` | `zeroPITISO3`, `territorialTaxISOs`, `remittanceTaxedISOs`, `regionalDNVHubs`, `ICTDurationForISO`, `DigitalNomadPolicyForISO`, `AutoExpatTaxRegimeForArrival`, `ExpatRegimeKeyForISO` | 51 ISO3 literals (tax & nomad law) |
| 16 | `internal/domain/modern/education_v08.go:39,71,93,156,256,272,280,539,559` | `CountryEducationRegion`, `CountryEducationProfileKey`, `CountryTuitionMultiplier`, `CountryDegreeDurationMonths`, `CountryProtectionTier`, `BankruptcyBenefitPct` | 54 ISO3 literals |
| 17 | `internal/domain/modern/reciprocity_v192.go:50` | `ReciprocityBlocsMaskForISO` | 10 licensing blocs |
| 18 | `internal/domain/modern/housing_credit.go:189-224` | `LookupForeignRealEstatePolicy` | `SGP` ABSD + FTA (`USA`/`CHE`/`NOR`/`ISL`/`LIE`), 15 nations |
| 19 | `internal/domain/modern/pricing.go:84-124` | `HardwareImportMult` | `USA`/`DEU`/`JPN`/`SGP`/`TUR`/`NGA` + 15 EU ISO3s |
| 20 | `internal/domain/modern/heritage.go:156,196` | `CountryIntermarriageRate`, `CountrySurnameNorm` | 16 ISO3 literals |
| 21 | `internal/domain/modern/reproduction_v132.go:175,186,261,283` | `IVFSubsidyOOPMult`, `isStrictMarriedARTISO`, `SurrogacyTerms`, `ParentalLeavePolicyFor` | 5 ISO3 clusters |
| 22 | `internal/domain/modern/macro_shocks.go:59-68` | `IsEnergyExporterISO` | 28 hydrocarbon exporter ISO3s |
| 23 | `internal/domain/modern/stress.go:129,133` | `highSubsidyOECDCountries`, `highOOPOECDCountries` | 4 ISO3 literals |
| 24 | `internal/domain/modern/crime.go:579` | `RegionalSyndicateArchetype` | ISO3/region switch (Mafia/Cartel/Triad/Bratva) |
| 25 | `internal/statsdb/names.go:32,789,832,1193,1277` | `culturePools`, `isoCultureMap`, `nationalityByISO`, `femRussianDemonymOverrides`, `neutralOriginRU` | 186 ISO3s (274 literals) |
| 26 | `internal/statsdb/heritage.go:17,996,1365,1414,1436,1660` | `expandedCulturePoolsV131`, `ethnicityRegistry`, `countryEthnicityTables`, `cityEthnicityOverrides`, `countryTypologyMap`, `gccCitizenEthnicity` | 186 ISO3s (136 literals) |
| 27 | `internal/statsdb/samplers.go:242` | `paretoAlphaByISO` | 17 ISO3 literals |
| 28 | `internal/storage/fullearth{,_v3,_cities_ext}.go` | `DefaultFullEarthDataset()` | 186 countries / 1,116 cities unconditionally loaded in `bootstrap.go:99,517` & `worlddata_v3_bridge.go:564` |

**Scattered Hardcoded ISO3 / `modern:*` DefID Checks in `systems/` & `sim/`:**
- `internal/systems/household/conscription_v143.go:247` (hardcoded `"CHE"` Wehrpflichtersatz lookup); `internal/systems/macro/shocks.go:336-338` (`"USA"`/`"CHN"` trade war); `internal/systems/health/system.go:68,437` (`"USA"` fallback, `"NGA"`/`"sub_saharan_africa"` branch); `internal/systems/{health/habits.go:41,legal/system.go:510,career/job_search.go:904,social/dating_funnels.go:410,766,800,993,social/identity_v131.go:107,social/reproduction_v132.go:312}` (hardcoded `"USA"` fallbacks).
- `internal/sim/commands_legal.go:47,94,98,195,218` (`"CHE"`/`"SGP"`/`"CYM"` offshore jurisdictions); `commands_migration.go:335,697,717,2189` & `commands_education.go:515` (`"PRK"` ban, `"HRV"` DNV); `commands_identity_v131.go:148,150,1300` & `commands_social.go:375` (`"JPN"`/`"ISR"`/`"LBN"`); `currency_display.go:266-276` (`coreCityFallbackCoords`); `bootstrap.go:91,348,412,679,1952,2002` & `simlod.go:684,892,1121` (`"modern:*"` DefID prefixes); `domain/modern/{bankruptcy.go:212,pension.go:368,business_archetypes.go:343,components.go:31}` (`"modern:pool:*"`).

---

## 2. Pillar A — User Mod Pack SDK (`--pack-dir` & `worldline packcheck`)

### 2.1 Pack Manifest v2 Schema (`pack.yaml`)

Extend `packs.PackManifest` (`packs/loader.go:27-32`) with backward-compatible v1/v2 parsing (preserving `version: 1` for embedded `core` and `modern-2026` while supporting v2 mod metadata under strict `KnownFields(true)`):

```yaml
id: "scifi-2240"                     # required; regex ^[a-z0-9][a-z0-9_-]{1,63}$
manifest_version: 2                  # optional (defaults to 1 if omitted; 1 or 2)
version: "1.0.0"                     # int (v1 legacy) OR SemVer string (v2) via custom YAML unmarshaler
kind: "scenario"                     # "scenario" | "mod" | "locale" (default "mod" if depends_on non-empty else "scenario")
name: "Sol Belt 2240"                # optional display name
author: "Community Author"           # optional
license: "MIT"                       # optional SPDX identifier
engine_compat: ">=2.0.0 <3.0.0"      # optional SemVer range validated against sim.SimVersion
depends_on:                          # v1 []string OR v2 []PackDependency{id, version}
  - id: "core"
    version: ">=1.0.0"
reserve_currency: "credits"          # optional; overrides ledger reserve currency (default inherits parent or "usd")
reserve_anchor_iso3: "SOL"           # optional; overrides CPI/policy anchor country code (default inherits parent or "USA")
languages: ["en", "ru", "de"]        # optional; declares locale bundles shipped by this pack (default auto-discover locale/*.yaml)
calendar:                            # optional; overrides parent CalendarDef
  start_year: 2240
  ticks_per_year: 10
  unit_name: "cycle"
  ticks_per_quarter: 2
  default_cadence: 2
  era_suffix: " CE"
  allowed_cadences: [1, 2, 5, 10]
worlddata:                           # optional; relative path to custom immutable SQLite dataset or "none" to disable Earth SimLOD
  sqlite_path: "worlddata.sqlite"    # or "none" for pure-YAML custom worlds
  disable_default_earth: true
ruleset: "ruleset.yaml"              # optional; Pillar C era/world policy registry overlay
merge_policy:                        # optional; explicit per-collection override behavior
  allow_override: ["stats", "resources", "items", "countries", "cities", "sectors", "faculties", "careers", "storylets", "mncs", "locale"]
tombstones:                          # optional; explicit removals of upstream IDs by mod packs
  items: ["luxury_yacht"]
  careers: ["crypto_analyst"]
  storylets: ["desire_adopt_pet"]
  mncs: ["mnc:example"]
  countries: []
  cities: []
```

**Custom `PackVersion` Unmarshaler:** Accepts either YAML integer `1` (normalized to `1.0.0` for `core`/`modern-2026` backwards compatibility) or SemVer string `"1.2.3"`. `depends_on` accepts either YAML string `"core"` (normalized to `{ID: "core", Version: ""}`) or mapping `{id: "modern-2026", version: ">=1.0.0 <2.0.0"}`. `dec.KnownFields(true)` remains strictly enforced across every YAML file.

### 2.2 Multi-Root Resolution & Deterministic Merge Rules

Replace single-`fs.FS` loading with a layered `PackSource` resolver in `packs/loader.go`:
```go
type PackSource struct {
    ID     string
    FS     fs.FS  // EmbeddedFS OR os.Root.FS() for disk --pack-dir
    SubDir string // e.g. "core", "modern-2026", or "."
    Origin string // "embedded" | "disk"
}
```
1. **Discovery & Precedence:**
   - Embedded packs (`core`, `modern-2026`) are always available as base layers.
   - Disk packs under `--pack-dir <dir>` are discovered as immediate subdirectories containing `pack.yaml` (or `<dir>/pack.yaml` if `--pack-dir` points directly at a single pack directory).
   - If a disk pack shares an `id` with an embedded pack, loader rejects unless `--allow-builtin-override` is explicitly set (prevents accidental shadowing of `core`/`modern-2026`).
   - Dependency closure is computed automatically from requested `--packs` (default: `["core", "modern-2026"]` plus any discovered `mod`/`locale` packs in `--pack-dir` when `--packs` is omitted, or exact explicit list when `--packs` is passed).
   - Topological sort (`topoSortPacks`, `packs/loader.go:573-618`) preserves canonical lexicographic tie-breaking (`slices.Sort(ids)` and `slices.Sort(deps)`), validates SemVer constraints (`internal/kernel/semver.go`), and returns `ErrPackCycle` on cycles.

2. **Additive vs. Override vs. Tombstone Merge Rules (Deterministic by Topo Order):**
   - **Within a single pack file:** Duplicate entity IDs inside the **same** YAML file ALWAYS fail load (`duplicate id %q in pack %s`).
   - **Across packs (later pack in topo order overriding earlier pack):**
     - `stats`, `resources`, `items`, `countries`, `cities`, `sectors`, `faculties`, `careers`, `storylets`, `mncs`: Replace-by-ID if ID is present in `manifest.MergePolicy.AllowOverride` (default: enabled for `kind: "mod"` and `kind: "scenario"`, forbidden for `kind: "locale"`). Remove-by-ID when listed in `manifest.Tombstones.<collection>` (evaluated *before* applying the current pack's YAML files so a mod can cleanly delete and re-add or purely prune).
     - `Bilateral`: Keyed canonically by `(From, To, Kind)` (or `(min(From,To), max(From,To), Kind)` for `RelTradePact`) so mods can override bilateral strength without duplicates; `computeSimPackHash` sorts `Bilateral` canonically by `(From, To, Kind)` before marshaling (fixing the insertion-order sensitivity at `packs/loader.go:425,663`).
     - `locale`: Auto-discovers `locale/<lang>.yaml` and `locale/chronicle_<lang>.yaml` for any BCP-47 language code matching `^[a-z]{2,3}(-[a-z0-9]{2,8})?$`. Keys merge per-language (`bundle.Catalog.Merge(lang, entries)`).
     - **Localization Overlay Packs (`kind: "locale"`):** Strictly forbidden from shipping gameplay YAML files (`stats.yaml`, `geography.yaml`, `careers.yaml`, `items.yaml`, `storylets.yaml`, `ruleset.yaml`, etc. — rejected by loader & `packcheck`) and guaranteed to produce **0 change to `SimPackHash`**, modifying ONLY `LocaleHash`.

3. **`SimPackHash` vs. `LocaleHash` Determinism Contract:**
   - `SimPackHash` (`packs/loader.go:620-676`) hashes canonical sorted JSON of `{Order, Calendar, ReserveCurrency, ReserveAnchorISO3, Ruleset, Stats, Resources, Items, Countries, Cities, Bilateral (sorted), Sectors, Faculties, Careers, Storylets, MNCs, WorldDataMode}`.
   - **Zero-Regression Hash Preservation:** When `ReserveCurrency == "usd"`, `ReserveAnchorISO3 == "USA"`, `Ruleset == nil`, and `WorldDataMode == ""`, the hash payload omits those zero-value `omitempty` fields so `modern-2026` produces a stable canonical hash and `TestSimPackHashIsInvariantToLocaleEdits` (`packs/packcheck_test.go:145`) continues to pass identically.
   - `LocaleHash` (`packs/loader.go:678-700`) hashes sorted `(lang, key, Entry)` across all loaded languages.

### 2.3 Filesystem Safety Limits & Path Hardening

Because `--pack-dir` loads untrusted community packs from disk, `packs/loader_fs.go` MUST enforce strict bounds before decoding:
- **Symlink & Traversal Jail:** Use Go's `os.OpenRoot(rootDir)` (available in Go 1.24+; workspace uses Go `1.27`) to open `--pack-dir` strictly jailed to the root directory, preventing `..` traversal and out-of-tree symlink escapes (`ErrPathEscape`). Reject non-regular files (FIFOs, device nodes, sockets).
- **Resource Quotas (`PackLoadLimits`):**
  - `MaxPacks = 32`
  - `MaxDependencyDepth = 8`
  - `MaxSingleFileBytes = 16 << 20` (16 MiB per YAML file; `io.LimitReader` before `yaml.NewDecoder`)
  - `MaxTotalBundleBytes = 128 << 20` (128 MiB cumulative across disk packs)
  - `MaxWorldDataBytes = 256 << 20` (256 MiB for custom `worlddata.sqlite`, opened strictly `mode=ro&immutable=1`)
  - `MaxEntriesPerCollection = 50_000` (prevents YAML billion-laughs / anchor expansion DoS; also limit YAML alias depth).

### 2.4 CLI Flags & `worldline packcheck` Subcommand

Extend `cmd/worldline/main.go`:
1. **Subcommand Dispatch (checked on `args[0]` before `flag.NewFlagSet`):**
   - `worldline packcheck [flags] <pack-or-dir>...`
     - Flags: `--base <embedded-pack-list>` (default `"core,modern-2026"`, or `""` for standalone scenario), `--worlddata <path>` (optional SQLite sync check), `--strict-sync` (runs `CheckWithWorldData`), `--strict-i18n` (enforces 100% key parity across declared languages), `--json` (structured JSON diagnostics array for CI/IDE integration).
     - Exit codes: `0` = pass (prints `packcheck OK: order=[...] sim_hash=<12> locale_hash=<12>`), `1` = validation error(s) listed deterministically, `2` = CLI/flag usage error.
   - `worldline pack-init <dir> --kind <mod|scenario|locale> --id <pack-id>` (optional scaffold generator, or documented starter template).
2. **Runtime Pack Flags (available across TUI, `--headless-sim`, `--sim-batch`, and `--serve`):**
   - `--pack-dir <path>` (repeatable or colon/list-separated): disk pack directory or pack root.
   - `--packs <csv>`: explicit pack ID list (e.g. `core,modern-2026,my-mod` or `core,scifi-2240`). If `--pack-dir` is set without `--packs`, auto-layer all valid disk packs on top of their declared `depends_on` closure.
   - `--worlddata <path>`: optional override path to immutable `worlddata.sqlite`.
3. **Engine Constructor Plumbing (`internal/sim/bootstrap.go`):**
   - Add `NewEngineFromBundle(seed uint64, cadence kernel.TurnCadence, bundle *packs.LoadedBundle, opts *EngineBootstrapOptions) (*Engine, error)` and `NewPlayableEngineFromBundle(...)`.
   - Refactor `NewModernEngine` (`bootstrap.go:73`) to delegate directly to `NewEngineFromBundle` using `packs.LoadEmbeddedModern()` so there is zero duplicated bootstrap logic.

### 2.5 Ruleset-Aware `packs/packcheck.go` Refactor

Split `packs.Check(b)` into two explicit validation tiers so non-modern packs validate cleanly without weakening `modern-2026` invariants:
- **Tier 1 (Universal Pack Invariants — always enforced):**
  - `Calendar.TicksPerYear > 0`; `ReserveCurrency` exists in `b.Resources` with `BaseFX == 1.0`.
  - Stat bounds (`Min <= Default <= Max`), positive `BaseFX` and non-empty `Symbol` on resources, item price/upkeep/liquidity/depreciation/surface invariants, valid stat/sector/faculty/career/city/country cross-references, `RequireMonthIn` in `[1, b.Calendar.TicksPerYear]`, `RequireRegions` validated against `b.Ruleset.ValidRegions` (defaulting to the 7 modern regions when modern ruleset is active), critical storylet soft-lock check (`>= 1` unblocked free choice), locale template syntax (`i18n.ValidateTemplate`), placeholder parity across languages present in `b.Catalog`, CLDR plural completeness for every language in `b.Catalog`, and TUI width budgets.
  - Economic bounds (`LifeExpectancy`, `IncomeGini`, `WealthGini`) read from `b.Ruleset.ValidationBounds` (defaults: `[40, 100]`, `[0.20, 0.70]`, `[0.40, 0.95]` for `modern-2026`; customizable e.g. `[20, 250]` for historical/Sci-Fi scenarios).
- **Tier 2 (Modern-2026 Strict Checks — enforced when `modern-2026` is in `b.Order` or `--strict-sync`):**
  - Exact `en`/`ru` mutual parity + `checkRUUntranslatedASCII`, `modern.AllPetSpecies` / `modern.AllHobbyDisciplines` locale checks, `CheckWithWorldData` 186-country / 1,116-city zero-drift guard (`packcheck_sync.go`).

### 2.6 Modding Documentation & Starter Template Contract

Deliver under `docs/modding/` and `examples/packs/`:
- `docs/modding/PACK_SDK_GUIDE.md`: Complete schema reference for `pack.yaml`, `ruleset.yaml`, `geography.yaml`, `sectors.yaml`, `careers.yaml`, `faculties.yaml`, `items.yaml`, `storylets.yaml`, `mncs.yaml`, `locale/*.yaml`, merge/tombstone precedence, `SimPackHash` vs `LocaleHash` save compatibility rules, and `worldline packcheck` workflow.
- Three tested starter templates under `examples/packs/` (validated in `go test ./packs/...`):
  1. `examples/packs/mod-starter/` (`kind: "mod"`, `depends_on: [modern-2026]`): adds 1 custom career, 1 store item, 1 QBN storylet, overrides 1 item price, with bilingual `en`/`ru` locale.
  2. `examples/packs/locale-de-starter/` (`kind: "locale"`, `depends_on: [modern-2026]`): German overlay verifying `SimPackHash` invariance.
  3. `examples/packs/scifi-sol-starter/` (`kind: "scenario"`, `depends_on: [core]`): minimal 2-polity, 2-habitat, 10-cycle/year `credits` Sci-Fi scenario proving Pillar C end-to-end.

---

## 3. Pillar B — Complete `internal/sim/wire` Contract & Headless JSON-RPC / WebSocket Server

### 3.1 Package Layout & DAG Compliance

Respecting `.golangci.yml:130-139` (`wire_isolation`):
- **`internal/sim/wire/`** (imports ONLY `internal/kernel` + stdlib):
  - `protocol.go`: `WireVersion = 1`, JSON-RPC 2.0 request/response/notification envelopes, `WireErrorCode` constants, `SessionHelloDTO`, `CommandEnvelopeDTO`, `CommandReceiptDTO`.
  - `money.go`: `MoneyDTO`, `EntityIDStr` (`string` decimal encoding of `uint64`), `ContractIDStr`, `NewMoneyDTO`, `ParseMoneyMinor`.
  - `dto.go`: Existing preview/delta/locale/lifebook DTOs (enriched with backward-compatible `omitempty` fields).
  - `queries_dto.go`: Complete JSON-tagged, `MoneyDTO`-safe projections mirroring all TUI views.
  - `catalog_dto.go`: `CommandSchemaDTO`, `TimelineMetaDTO`, `TimelineDiffWireDTO`, `LaunchOptionsDTO`.
- **`internal/sim/wire_bridge.go`** (inside `internal/sim`, maps internal views & commands -> `wire.*DTO` cleanly without duplicating TUI logic).
- **`internal/server/`** (imports `internal/sim`, `internal/sim/wire`, `internal/storage`, `internal/kernel`, `packs`, `github.com/coder/websocket`):
  - `dispatcher.go`: Protocol-agnostic JSON-RPC 2.0 router, session manager, `IdempotencyKey` / `ExpectedSeq` coordinator, push notification broadcaster.
  - `stdio.go`: Newline-delimited JSON-RPC 2.0 (`NDJSON`) transport over `os.Stdin`/`os.Stdout` (strictly zero non-JSON bytes on `os.Stdout`; all diagnostics to `os.Stderr`).
  - `ws_http.go`: Local HTTP + WebSocket server (`127.0.0.1:7780` default) using Go `net/http` + pure-Go `github.com/coder/websocket` (zero CGO).

### 3.2 Transport Modes, Security & Lifecycle (`worldline --serve`)

Add server flags to `cmd/worldline/main.go`:
- `--serve <mode>`: `"stdio"` | `"ws"` (or `"http"` alias for HTTP+WS).
- `--listen <addr>`: default `"127.0.0.1:7780"`. **Security Guard:** Refuses non-loopback bind addresses (`0.0.0.0`, external IP) unless `--allow-remote` AND `--auth-token` are BOTH explicitly supplied.
- `--auth-token <token|auto>`: default `"auto"` for `ws` mode (generates 256-bit `crypto/rand` hex token printed once to `os.Stderr` and written `0600` to `<data-dir>/server.token` or JSON startup line on stderr). Every HTTP request requires `Authorization: Bearer <token>` and every WS upgrade validates `Authorization: Bearer <token>` (or `Sec-WebSocket-Protocol: worldline-v1, bearer.<token>` for browser WebSocket APIs that cannot set custom headers). Constant-time comparison via `crypto/subtle.ConstantTimeCompare`.
- `--allowed-origins <csv>`: default `"http://localhost,http://127.0.0.1,app://godot,null"` (strict `Origin` check on WS upgrade against CSWSH attacks).
- `--data-dir <path>`: persistent `TimelineStore` root (default `~/.local/share/worldline`).
- **Limits & Shutdown:** Max RPC request frame `4 MiB`; per-connection write queue bounded (`256` frames, drop/close slow consumer); per-timeline mutex serializing mutating RPCs while allowing concurrent read queries on snapshot/read-lock; `SIGINT`/`SIGTERM` triggers graceful drain -> synchronous keyframe flush -> `TimelineStore.Close()` (`PRAGMA wal_checkpoint(TRUNCATE)`).

### 3.3 Wire Protocol v1 (`WireVersion = 1`) & JSON-RPC 2.0 Methods

All requests use standard JSON-RPC 2.0:
```json
{"jsonrpc":"2.0","id":"req-1","method":"sim.apply","params":{...}}
```
Server-initiated push notifications (on WebSocket and stdio) omit `"id"`:
```json
{"jsonrpc":"2.0","method":"sim.tick_delta","params":{...}}
```

#### Complete RPC Method Surface

| Category | Method | Params | Result DTO | Notes |
| :--- | :--- | :--- | :--- | :--- |
| **Session & Discovery** | `session.hello` | `{client_name, client_version, lang, display_currency, measurement_units}` | `SessionHelloDTO` | Returns `wire_version: 1`, `sim_version`, `sim_pack_hash`, `locale_hash`, `world_data_hash`, `calendar`, `reserve_currency`, `supported_langs`, `active_timeline_id`, `head_seq`, `delta_seq`. |
| | `session.set_prefs` | `{lang?, display_currency?, measurement_units?}` | `SessionPrefsDTO` | Mutates non-serialized presentation prefs only (zero `WorldState`/RNG touch). |
| | `locale.catalog` | `{lang, include_morphology?}` | `LocaleCatalogDTO` | Returns full entries including `forms` (all CLDR plural categories), `gender`, `prep`, `cases` when `include_morphology=true`. |
| | `commands.catalog` | `{lang}` | `CommandCatalogDTO` | Lists all 157+ registered command types, category, duration base, JSON Schema of payload, and deprecation/legacy aliases (incl. `modern:family_plan`). |
| **Timelines & Saves** | `timeline.list` | `{}` | `[]TimelineMetaDTO` | Mirrors `TimelineStore.ListTimelines`. |
| | `timeline.create` | `{name, seed?, cadence?, launch_options}` | `TimelineSessionDTO` | Creates playable world via active bundle, spawns character, creates root timeline + Tick-0 keyframe. |
| | `timeline.load` | `{timeline_id}` | `TimelineSessionDTO` | Loads nearest keyframe + replays `command_log` validating `SimPackHash` (safe 0-command continuation per [`GOLDEN_SAVE_MIGRATION_SPEC.md`](GOLDEN_SAVE_MIGRATION_SPEC.md)). |
| | `timeline.fork` | `{parent_id, name}` | `TimelineMetaDTO` | O(1) SQLite fork at current `(Tick, HeadSeq, ChronSeq)` with immediate sync keyframe. |
| | `timeline.diff` | `{branch_a_id, branch_b_id, latest_heads, lang}` | `TimelineDiffWireDTO` | Mirrors `DiffStoredTimelines` with `MoneyDTO` rows. |
| | `timeline.export_snapshot` | `{timeline_id}` | `{envelope_b64, checksum, tick, seq}` | Portable checksum-verified `SnapshotEnvelope` export. |
| **Simulation Control** | `sim.preview` | `{timeline_id, lang, command}` | `ActionPreviewDTO` | Pure read-only `Engine.Preview` (zero RNG touch). |
| | `sim.apply` | `CommandEnvelopeDTO` | `CommandReceiptDTO` | Enforces `ExpectedSeq` & `IdempotencyKey`, runs `Apply`, persists `RecordTurn`, returns `{seq_no, tick, idempotency_key, replayed, deltas, notice, delta_seq}`. |
| | `sim.advance` | `{timeline_id, ticks?, idempotency_key, expected_seq, lang}` | `TickDeltaDTO` | Runs `AdvanceTurn` (or `Advance(ticks)`), persists `RecordTurn` + async/periodic keyframe, emits `sim.tick_delta` notification. |
| | `sim.resync` | `{timeline_id, lang, views?: [...]}` | `ResyncBundleDTO` | Atomic snapshot of `delta_seq`, `head_seq`, `hud`, `desk`, `pending_interrupt`, plus requested views when client detects `FromSeq != lastSeenSeq`. |
| **Read-Only Queries (TUI Parity)** | `query.hud` | `{timeline_id, lang}` | `HUDViewDTO` | Mirrors `QueryHUD` (`queries.go:2313`). |
| | `query.desk` | `{timeline_id, lang, chronicle_limit}` | `DeskViewDTO` | Mirrors `QueryDesk` (`queries.go:2468`) + `PendingInterruptHead`. |
| | `query.character` | `{timeline_id, lang}` | `CharacterViewDTO` | Mirrors `QueryCharacter` (`queries.go:4608`). |
| | `query.social` | `{timeline_id, lang}` | `SocialViewDTO` | Mirrors `QuerySocial` (`queries.go:1530`). |
| | `query.items` | `{timeline_id, lang}` | `ItemsViewDTO` | Mirrors `QueryItems` (`queries.go:3096`). |
| | `query.credentials` | `{timeline_id, lang, show_all}` | `CredentialsViewDTO` | Mirrors `QueryCredentials` (`queries.go:3476`). |
| | `query.subscriptions` | `{timeline_id, lang}` | `SubscriptionsViewDTO` | Mirrors `QuerySubscriptions` (`queries.go:3658`). |
| | `query.markets` | `{timeline_id, lang, offset, limit}` | `MarketsViewDTO` | Mirrors `QueryMarkets` (`queries.go:4215`). |
| | `query.businesses` | `{timeline_id, lang}` | `[]BusinessRowDTO` | Mirrors `QueryBusinesses` (`queries.go:2145`) + `QueryEligibleCofounders` / `QueryAcquirableFirms`. |
| | `query.loans` | `{timeline_id, lang}` | `[]LoanRowDTO` | Mirrors `QueryLoans` (`queries.go:6681`). |
| | `query.housing` | `{timeline_id, lang}` | `HousingSummaryDTO` | Mirrors `QueryHousingSummary` (`queries.go:6766`) + `QueryRealEstateCities` (`:6962`). |
| | `query.cashflow` | `{timeline_id, lang}` | `CashflowBreakdownDTO` | Mirrors `QueryCashflow` (`queries_cashflow.go:41`) with string `MoneyDTO`. |
| | `query.world` | `{timeline_id, lang}` | `WorldViewDTO` | Mirrors `QueryWorld` (`queries.go:5504`) + `QuerySimLODSummary` + `QueryBirthRegions` + `QueryLaunchSandboxCities`. |
| | `query.education` | `{timeline_id, lang, target_iso3?, degree_tier?, major_id?, minor_id?}` | `EducationBundleDTO` | Mirrors `QueryEducationCatalog*`, `Query*UniOptions`, `QueryStudyAbroadDestinations`, `QueryParentTuitionSupport`. |
| | `query.migration` | `{timeline_id, lang, target_iso3}` | `MobilityOverviewDTO` | Mirrors `QueryMobilityOverview` (`queries_migration.go:501`) + `QueryTravelCatalog`. |
| | `query.retirement` | `{timeline_id, lang}` | `RetirementViewDTO` | Mirrors `QueryRetirement` (`queries_retirement.go:91`). |
| | `query.estate` | `{timeline_id, lang}` | `EstateOverviewDTO` | Mirrors `QueryEstateOverview` (`queries_estate_v133.go:109`). |
| | `query.identity` | `{timeline_id, lang}` | `IdentityOverviewDTO` | Mirrors `QueryIdentityOverview` (`queries_identity_v131.go:194`). |
| | `query.family_plan` | `{timeline_id, lang}` | `FamilyPlanOverviewDTO` | Mirrors `QueryFamilyPlanOverview` (`queries_reproduction_v132.go:62`). |
| | `query.crime_legal` | `{timeline_id, lang}` | `CrimeLegalViewDTO` | Mirrors `QueryCrimeLegal` (`queries_crime.go:171`). |
| | `query.civil_legal` | `{timeline_id, lang}` | `CivilLegalViewDTO` | Mirrors `QueryCivilLegal` (`queries_v0213.go:179`). |
| | `query.civic` | `{timeline_id, lang}` | `CivicOfficeViewDTO` | Mirrors `QueryCivicOffice` (`queries_civic.go:93`). |
| | `query.bucket_list` | `{timeline_id, lang}` | `BucketListViewDTO` | Mirrors `QueryBucketList` (`queries_v0213.go:97`). |
| | `query.family_tree` | `{timeline_id, lang}` | `FamilyTreeViewDTO` | Mirrors `QueryFamilyTree` (`queries_v0212.go:106`). |
| | `query.tech_waves` | `{timeline_id, lang}` | `TechWavesViewDTO` | Mirrors `QueryTechWaves` (`commands_techwaves.go:40`). |
| | `query.actions_hub` | `{timeline_id, lang, context}` | `ActionsHubViewDTO` | Mirrors `QueryActionsHub` (`queries_actions.go:151`). |
| | `query.life_summary` | `{timeline_id, lang}` | `LifeSummaryViewDTO` | Mirrors `QueryLifeSummary` (`queries.go:1337`). |
| | `query.life_book` | `{timeline_id, lang}` | `LifeBookDTO` | Mirrors `QueryLifeBook` (`chronicle_bridge.go:168`). |
| | `query.stat_inspect` | `{timeline_id, lang, stat_id}` | `StatInspectionWireDTO` | Mirrors `InspectActorStat` (`queries.go:1486`). |
| | `query.chronicle_page` | `{timeline_id, lang, actor_only, before_seq?, limit}` | `ChroniclePageDTO` | Paginated deep chronicle over `TimelineStore.QueryActorChronicle` (`storage/timeline.go:540`). |
| | `export.biography` | `{timeline_id, lang, format}` | `{filename, mime, content_b64}` | Mirrors `ExportBiography` (`md` / `html` / `json`). |

### 3.4 Strict `MoneyDTO` & 64-Bit Integer Safety Invariants

Every struct inside `internal/sim/wire/` MUST satisfy:
1. **Zero raw `kernel.Amount` (`int64`) fields:** Every monetary quantity (cash, net worth, wages, prices, debt, taxes, dividends, thresholds, historical price sparklines `[]MoneyDTO` or `[]string` minor units) MUST serialize as `wire.MoneyDTO{MinorUnits string, Resource kernel.ResourceID, Formatted string, Display *MoneyDTO}` where `MinorUnits` is a base-10 string (`strconv.FormatInt`).
2. **64-bit unsigned IDs encoded as strings:** `EntityIDStr` (`type EntityIDStr string`) and `ContractIDStr` (`type ContractIDStr string`) wrap `uint64` IDs as base-10 JSON strings (with explicit JSON marshalers accepting string on input and emitting string on output) so TypeScript (`BigInt` / opaque `string` ID) and Godot 4 (`String` / `int64` signed) never lose bits above $2^{53}-1$.
3. **Static Reflection Guard Test:** `internal/sim/wire/safety_test.go` walks every exported DTO type recursively via `reflect` and fails CI if any struct field anywhere in `wire` has type `kernel.Amount`, `int64` (except explicitly whitelisted small bounded counters like `Tick`, `TicksExecuted`, `AgeMonths`), `uint64` (except sequence numbers bounded `< 2^53` or string-tagged `,string`), or lacks a snake_case `json:"..."` tag.

### 3.5 `IdempotencyKey`, `ExpectedSeq` & Error Taxonomy

1. **SQLite Schema Migration (`internal/storage/migrations.go`):**
   ```sql
   ALTER TABLE command_log ADD COLUMN idempotency_key TEXT;
   ALTER TABLE command_log ADD COLUMN result_json TEXT;
   CREATE UNIQUE INDEX IF NOT EXISTS idx_command_log_idempotency
       ON command_log(timeline_id, idempotency_key)
       WHERE idempotency_key IS NOT NULL AND idempotency_key != '';
   ```
   *(Versioned sequentially after `v1.6.0`'s Schema v3 migration -> Schema v4 if `v1.6.0` ships first.)*
2. **Execution Semantics in `Engine.ApplyEnvelope` / `server.Dispatcher`:**
   - **Idempotency Lookup First:** If `env.IdempotencyKey != ""`:
     - Check in-memory ring cache (latest 256 keys per timeline) + `TimelineStore.LookupIdempotencyKey(ctx, timelineID, key)`.
     - If found with identical `(Type, canonical Payload)` -> return the exact cached `CommandReceiptDTO` with `Replayed: true` (zero state mutation, zero RNG consumption, even if `ExpectedSeq` now lags `head_seq`).
     - If found with DIFFERENT `(Type, Payload)` -> reject with `ErrCodeIdempotencyConflict` (`-32005`).
   - **Optimistic Concurrency (`ExpectedSeq`):**
     - If `env.ExpectedSeq > 0 && env.ExpectedSeq != currentHeadSeq` -> reject with `ErrCodeSeqMismatch` (`-32004`) returning `{expected: env.ExpectedSeq, actual: currentHeadSeq}` so clients trigger `sim.resync`.
   - **Atomic Commit:** Execute `Apply` / `Advance`, persist `RecordTurn` (with `IdempotencyKey` and serialized `result_json`) in one `BEGIN IMMEDIATE` SQLite transaction. If `RecordTurn` fails, roll back in-memory `Engine.State` from the pre-command snapshot buffer (or reload nearest keyframe + log) so memory and SQLite never diverge.
3. **Structured JSON-RPC 2.0 Error Codes (`internal/sim/wire/protocol.go`):**
   - `-32700` Parse Error, `-32600` Invalid Request, `-32601` Method Not Found, `-32602` Invalid Params, `-32603` Internal Error.
   - `-32001` `ERR_PENDING_INTERRUPT` (`sim.ErrPendingInterrupt`)
   - `-32002` `ERR_UNKNOWN_COMMAND` (`sim.ErrUnknownCommand`)
   - `-32003` `ERR_ACTION_BLOCKED` (`*sim.ActionBlockedError`; `data` carries `status`, `badge_text`, `required_money`, `min_age`, `cooldown_months`, `localized_message`)
   - `-32004` `ERR_SEQ_MISMATCH` (`data: {expected_seq, current_seq}`)
   - `-32005` `ERR_IDEMPOTENCY_CONFLICT` (reused key with different payload)
   - `-32006` `ERR_TIMELINE_NOT_FOUND` (`storage.ErrTimelineNotFound`)
   - `-32007` `ERR_PACK_HASH_MISMATCH` (`storage.ErrPackHashMismatch`; `data: {timeline_hash, loaded_hash}`)
   - `-32008` `ERR_UNAUTHORIZED` (missing/invalid bearer token)
   - `-32009` `ERR_CONSERVATION_VIOLATION` (fatal ledger invariant halt)
   - `-32010` `ERR_SNAPSHOT_CORRUPT` (`ErrSnapshotChecksumMismatch` / `ErrUnsupportedSnapshotVersion`)

### 3.6 Deterministic Client-Server Replay & Reference Client Notes

- **Replay Verification:** Every `sim.apply` and `sim.advance` records its exact `CommandEnvelope` (with `TicksExecuted` for `advance` matching `internal/sim/timeline_replay_test.go:14-16`) in `command_log`. Replaying a server session's `command_log` from Tick-0 keyframe into a fresh headless `sim.Engine` MUST produce a byte-identical `SnapshotEnvelope` and identical `Checksum`.
- **Web Frontend (TypeScript / React / Solid):**
  - Generate TypeScript interfaces (`sdk/ts/worldline-wire.d.ts`) from Go `internal/sim/wire` types via a small `tools/wiregen` AST generator committed in-repo (generated client contracts committed so frontend compiles without backend).
  - Represent `MoneyDTO.minor_units` using native JS `BigInt` for arithmetic/comparisons and `MoneyDTO.formatted` for display; NEVER call `Number(dto.minor_units)`.
  - Maintain `lastDeltaSeq` in client store; on every `sim.tick_delta` push, assert `delta.from_seq === lastDeltaSeq`, else call `sim.resync` and replace view slices atomically.
  - Attach UUIDv4 `idempotency_key` + `expected_seq` to every user click so double-clicks and WS reconnect retries are strictly at-most-once.
- **Godot 4 Frontend (GDScript / C#):**
  - Two supported bindings with identical protocol: (a) **Local Subprocess Stdio** (`OS.execute_with_pipe("worldline", ["--serve", "stdio", "--pack-dir", ...])` with background thread reading NDJSON lines from stdout and forwarding signals to main scene tree via `call_deferred`), OR (b) **Local WebSocket** (`WebSocketPeer` connecting to `ws://127.0.0.1:7780/ws` with `Sec-WebSocket-Protocol` bearer token).
  - Parse `minor_units` with `int(str)` (GDScript `int` is signed 64-bit, exact for all `kernel.Amount` values), keep `EntityIDStr` as `String` dictionary keys, and render pre-localized strings from server DTOs or mirror `locale.catalog` for static UI labels.

---

## 4. Pillar C — Era / Sci-Fi Kernel Separation Blueprint (Zero Kernel Rewrites)

`internal/kernel` is already 98% domain-agnostic (`EntityStore`, `RelationGraph`, `ModifierStack`, `ContractStore`, `EventBus`, `ComponentRegistry`, `RNG`). Eliminating modern-world lock-in requires **zero rewrites** of those 7 kernel subsystems — only three surgical, backward-compatible phases:

### Phase C1 — Parameterize Kernel Reserve Currency & Calendar (100% `v1.0.0` Byte-Parity)

1. **`internal/kernel/ledger.go`:**
   - Keep `const ReserveCurrency ResourceID = "usd"` as the default constant (`DefaultReserveCurrency`).
   - Add `ReserveCurrency ResourceID` (`json:"reserve_currency,omitempty"`) to `ResourceLedger` and `ledgerJSON` (`:54-66,574-586`).
   - Add helper `(l *ResourceLedger) Reserve() ResourceID` returning `l.ReserveCurrency` if non-empty, else `ReserveCurrency` (`"usd"`).
   - Keep `MarshalJSON` omitting `reserve_currency` when `l.ReserveCurrency == "" || l.ReserveCurrency == "usd"` -> **100% byte-identical `v1.0.0` snapshots for `modern-2026`.**
   - Add `(l *ResourceLedger) ConvertToReserve(r ResourceID, amount Amount) (Amount, error)` using `l.Reserve()`; keep `ConvertToUSD` as a thin alias calling `ConvertToReserve` for zero API breakage.
   - Update `orderedCurrencies` (`:426`) to use `l.Reserve()` instead of the package constant.
   - Update `NewWorldState` (`state.go:146`) via functional option or `SetReserveCurrency(ccy ResourceID)` (so existing callers stay source-compatible).
2. **`internal/kernel/clock.go` & `types.go`:**
   - Extend `CalendarDef` (`clock.go:7-13`) with `omitempty` fields:
     - `EraPrefix string` (`yaml:"era_prefix,omitempty" json:"era_prefix,omitempty"`)
     - `EraSuffix string` (`yaml:"era_suffix,omitempty" json:"era_suffix,omitempty"`)
     - `SubUnitNames []string` (`yaml:"sub_unit_names,omitempty" json:"sub_unit_names,omitempty"`)
     - `AllowedCadences []int64` (`yaml:"allowed_cadences,omitempty" json:"allowed_cadences,omitempty"`)
   - Update `Clock.FormatLang` (`:109-119`) to emit `EraPrefix`/`EraSuffix` and `SubUnitNames[u-1]` when configured, preserving exact `"2026-04 (Q2)"` / `"2026-04 (2 кв.)"` output when omitted.
   - Add `ParseCadenceForCalendar(s string, cal CalendarDef) (TurnCadence, error)` supporting both legacy `1m`/`3m`/`12m` AND generic `<N>t` (`1t`, `2t`, `10t`, `cycle`, `year`) validated against `cal.AllowedCadences`.
3. **Replace All Hardcoded `/12.0` & `*12` Tick Assumptions:**
   - Introduce `kernel.Clock.TicksPerYearFloat() float64` and `kernel.Clock.TicksPerQuarterInt() int64`.
   - Replace every hardcoded `/12.0`, `*12`, `%3`, `/4.0` in `macro/system.go:132,194,195`, `macro/shocks.go:164-169`, `simlod/system.go:93-130`, `household/system.go:960,2214,2622`, `household/wealth_family.go:70`, `household/tax_visibility.go:37`, `health/system.go:634,678`, `techwaves/system.go:121`, and `sim/bootstrap.go:727-759` with `ws.Clock.Calendar.TicksPerYear` / `TicksPerQuarter`. (When `TicksPerYear == 12` and `TicksPerQuarter == 3`, floating-point operations evaluate to the exact same IEEE-754 bits.)

### Phase C2 — Data-Driven `WorldRuleset` Registry (Migrating the ~27 Go ISO3 Tables)

**DAG-Clean Injection Design (respects `.golangci.yml:78-139`):**
- `internal/kernel/snapshot.go:52-57` defines `kernel.WorldCatalog`. Add `Ruleset() any` (or a small read-only `RulesetLookup` hook) on `WorldCatalog`, OR pass `*modern.WorldRuleset` into domain systems at construction in `sim/bootstrap.go` (like `career.New().WithCatalog(...)` at `bootstrap.go:454`) AND expose helper `modern.ActiveRuleset(ctx.Catalog)` falling back to `modern.DefaultModern2026Ruleset()` when `ctx.Catalog == nil` or ruleset is unset.
- **Define `modern.WorldRuleset` in `internal/domain/modern/ruleset.go`** (pure Go structs with YAML + JSON tags, zero external imports):

```go
type WorldRuleset struct {
    ID                    string                               `yaml:"id" json:"id"`
    InheritModern2026     bool                                 `yaml:"inherit_modern_2026,omitempty" json:"inherit_modern_2026,omitempty"`
    BaseEpochYear         int                                  `yaml:"base_epoch_year" json:"base_epoch_year"`                 // default 2026
    ReserveCurrency       kernel.ResourceID                    `yaml:"reserve_currency" json:"reserve_currency"`               // default "usd"
    ReserveAnchorISO3     string                               `yaml:"reserve_anchor_iso3" json:"reserve_anchor_iso3"`         // default "USA"
    DefaultFallbackISO3   string                               `yaml:"default_fallback_iso3" json:"default_fallback_iso3"`     // default "USA"
    ReserveBaselineInf    float64                              `yaml:"reserve_baseline_inflation" json:"reserve_baseline_inflation"` // default 0.025
    ReserveBaselineRate   float64                              `yaml:"reserve_baseline_rate" json:"reserve_baseline_rate"`     // default 0.04
    PPPWageAnchorMinor    float64                              `yaml:"ppp_wage_anchor_minor" json:"ppp_wage_anchor_minor"`     // default 600_000.0
    AngelMinNetWorth      kernel.Amount                        `yaml:"angel_min_net_worth" json:"angel_min_net_worth"`         // default 25_000_000
    LPMinNetWorth         kernel.Amount                        `yaml:"lp_min_net_worth" json:"lp_min_net_worth"`               // default 100_000_000
    ValidRegions          []string                             `yaml:"valid_regions,omitempty" json:"valid_regions,omitempty"`
    ValidationBounds      RulesetValidationBounds              `yaml:"validation_bounds,omitempty" json:"validation_bounds,omitempty"`
    OffshoreJurisdictions []OffshoreJurisdictionDef            `yaml:"offshore_jurisdictions,omitempty" json:"offshore_jurisdictions,omitempty"`
    BenchmarkMarkets      []BenchmarkMarketDef                 `yaml:"benchmark_markets,omitempty" json:"benchmark_markets,omitempty"`
    TechWaves             []TechWaveRecord                     `yaml:"tech_waves,omitempty" json:"tech_waves,omitempty"`
    DisplayCurrencies     []DisplayCurrencyDef                 `yaml:"display_currencies,omitempty" json:"display_currencies,omitempty"`
    EnergyExporters       map[string]bool                      `yaml:"energy_exporters,omitempty" json:"energy_exporters,omitempty"`
    TradeWarPoles         []string                             `yaml:"trade_war_poles,omitempty" json:"trade_war_poles,omitempty"` // default ["USA","CHN"]
    SanctionedHardBan     map[string]bool                      `yaml:"sanctioned_hard_ban,omitempty" json:"sanctioned_hard_ban,omitempty"` // default {"PRK":true}
    CitizenshipTaxStates  map[string]CitizenshipTaxRule        `yaml:"citizenship_tax_states,omitempty" json:"citizenship_tax_states,omitempty"` // default USA FEIE/FTC

    // Country / Polity Policy Registries (replaces the ~20+ hardcoded Go ISO3 maps):
    IdentityFamilyLaw     map[string]CountryIdentityFamilyLaw  `yaml:"identity_family_law,omitempty" json:"identity_family_law,omitempty"`
    CivicProfiles         map[string]CountryCivicProfile       `yaml:"civic_profiles,omitempty" json:"civic_profiles,omitempty"`
    GovernanceProfiles    map[string]CountryGovernanceProfile  `yaml:"governance_profiles,omitempty" json:"governance_profiles,omitempty"`
    HealthProfiles        map[string]CountryHealthProfile      `yaml:"health_profiles,omitempty" json:"health_profiles,omitempty"`
    PensionPolicies       map[string]PensionPolicy             `yaml:"pension_policies,omitempty" json:"pension_policies,omitempty"`
    WelfareTiers          map[string]string                    `yaml:"welfare_tiers,omitempty" json:"welfare_tiers,omitempty"`
    TuitionProfiles       map[string]CountryTuitionProfile     `yaml:"tuition_profiles,omitempty" json:"tuition_profiles,omitempty"`
    EducationProfiles     map[string]CountryEducationProfile   `yaml:"education_profiles,omitempty" json:"education_profiles,omitempty"`
    ConscriptionPolicies  map[string]CountryConscriptionPolicy `yaml:"conscription_policies,omitempty" json:"conscription_policies,omitempty"`
    LanguageProfiles      map[string]CountryLanguageProfile    `yaml:"language_profiles,omitempty" json:"language_profiles,omitempty"`
    ReligionProfiles      map[string]CountryReligionProfile    `yaml:"religion_profiles,omitempty" json:"religion_profiles,omitempty"`
    MaritalLawProfiles    map[string]MaritalLawProfile         `yaml:"marital_law_profiles,omitempty" json:"marital_law_profiles,omitempty"`
    EstateRules           map[string]CountryEstateRule         `yaml:"estate_rules,omitempty" json:"estate_rules,omitempty"`
    MobilityProfiles      map[string]CountryMobilityProfile    `yaml:"mobility_profiles,omitempty" json:"mobility_profiles,omitempty"`
    TaxRegimes            map[string]CountryTaxPolicy          `yaml:"tax_regimes,omitempty" json:"tax_regimes,omitempty"`
    ForeignREPolicies     map[string]ForeignRealEstatePolicy   `yaml:"foreign_re_policies,omitempty" json:"foreign_re_policies,omitempty"`
    HardwareImportMults   map[string]HardwareImportRule        `yaml:"hardware_import_mults,omitempty" json:"hardware_import_mults,omitempty"`
    ReciprocityBlocs      map[string]uint64                    `yaml:"reciprocity_blocs,omitempty" json:"reciprocity_blocs,omitempty"`
    SyndicateArchetypes   map[string]string                    `yaml:"syndicate_archetypes,omitempty" json:"syndicate_archetypes,omitempty"`

    // Default fallback policies when a custom scenario country omits an optional table:
    Defaults              CountryPolicyDefaults                `yaml:"defaults,omitempty" json:"defaults,omitempty"`
}
```

**Migration Strategy Across All 27 Go Registries (Zero Rewrite, Zero Regression):**
1. **Tier A — Direct `WorldRuleset` Hydration (20 domain tables):**
   - `identity_family_law.go`, `civic.go`, `governance.go`, `health_country.go`, `pension.go`, `welfare.go`, `tuition_tiers.go`, `conscription_v143.go`, `languages_v140.go`, `religion.go`, `relationships_v121.go`, `estate_v133.go`, `mobility_v140.go`, `mobility_v141.go`, `mobility_v142.go`, `education_v08.go`, `reciprocity_v192.go`, `housing_credit.go`, `pricing.go`, `macro_shocks.go`, `stress.go`, `crime.go`, `heritage.go`, `reproduction_v132.go`.
   - For each table, add a ruleset-scoped lookup method (e.g. `rs.IdentityFamilyLawFor(iso3)`, `rs.PensionPolicyFor(iso3, gdp)`, `rs.ConscriptionPolicyFor(iso3)`, etc.) that checks `rs.<Map>[iso3]` -> `rs.Defaults` -> (ONLY if `rs.InheritModern2026 == true`) existing package-level Go map.
   - Keep every existing package-level function (`modern.IdentityFamilyLawFor(iso3)`, etc.) delegating to `DefaultModern2026Ruleset()` so all ~100 existing unit tests compile and pass unchanged, while `Engine` and `systems/*` route through `rs := modern.ActiveRuleset(ctx.Catalog)`.
   - `storage/worlddata_v3.go` already stores 9 of these tables in SQLite (`country_ethnicities`, `city_ethnicities`, `country_religions`, `country_religion_profiles`, `heritage_religion_conditionals`, `country_languages`, `country_education_tuition`, `country_conscription`, `country_mobility`) plus 22 tax/pension/welfare/heirship columns on `countries`; add `sim.HydrateRulesetFromWorldData(store *storage.WorldDataStore, rs *modern.WorldRuleset)` so a custom `worlddata.sqlite` automatically populates `WorldRuleset` without duplicating rows into giant YAML files.
2. **Tier B — Naming & Heritage Pools (`internal/statsdb/`):**
   - Add `statsdb.Registry` struct holding `CulturePools`, `ISOCultureMap`, `NationalityByISO`, `EthnicityRegistry`, `CountryEthnicities`, `CityEthnicities`, `ParetoAlphaByISO`.
   - Load optional `naming.yaml` / `ethnicities.yaml` from scenario packs into `bundle.NamingRegistry`, falling back to `statsdb.DefaultModernRegistry()` when `InheritModern2026 == true` (allowing 1920s period names or Sci-Fi Belter/Martian naming pools).
3. **Tier C — Eliminate Scattered `USA`/`USD`/`modern:*` Hardcodes:**
   - Replace `USCPIIndex(ws, comps)` (`scale.go:50`) with `ReserveAnchorCPIIndex(ws, comps, rs.ReserveAnchorISO3)` (keeping `USCPIIndex` as wrapper calling `"USA"`).
   - Rename internal semantic helpers (`ScaleLocalRealBase`, `ScaleReserveRealToLocal`, `EstimateNetWorthReserve`, `ComputeLiquidReserve`), keeping `ScaleLocalReal2026`, `ScaleUSDReal2026ToLocal`, `EstimateNetWorthUSD` as aliases.
   - Replace `globalBenchmarkSpecs` (`bootstrap.go:1975-1984`) with `rs.BenchmarkMarkets` (empty slice if a historical/Sci-Fi pack sets `benchmark_markets: []` — no `CRYP` crypto market in 1925).
   - Replace `techwaves.DefaultWaves()` (`techwaves/system.go:24-64`) with `rs.TechWaves` (e.g., 1920s: `electrification`, `radio_broadcast`, `aviation`, `assembly_line`; Sci-Fi 2240: `fusion_drives`, `orbital_manufacturing`, `neural_mesh`, `terraforming`).
   - Replace `displayCurrencyTable` (`currency_display.go:27-36`) with `rs.DisplayCurrencies` (derived dynamically from `bundle.ResourceList()` when omitted) and `coreCityFallbackCoords` (`:266-276`) with `CityDef.Latitude`/`Longitude` in `geography.yaml`.
   - Replace `DefaultFullEarthDataset()` unconditional calls in `bootstrap.go:99,517` and `worlddata_v3_bridge.go:564` with `bundle.Manifest.WorldData`: when `disable_default_earth: true`, SimLOD initializes ONLY from `bundle.Countries`/`bundle.Cities` (or the pack's custom `worlddata.sqlite`), never leaking modern Earth countries (`USA`/`NGA`/`DEU`) into a Sci-Fi or 1920s world.
   - Replace `"modern:pool:*"` lookups (`bankruptcy.go:212`, `pension.go:368`, `business_archetypes.go:343`, `components.go:31`, `simlod/system.go:12`, `techwaves/system.go:11`) with canonical `core:pool:*` aliases (matching both `core:pool:<name>` and legacy `modern:pool:<name>` so `v1.0.0` golden saves load identically).
   - Guard `conscription_v143.go:247` (`"CHE"` Wehrpflichtersatz), `commands_legal.go:47-218` (`CHE`/`SGP`/`CYM`), `commands_migration.go:335,697` (`PRK`/`HRV`), `commands_identity_v131.go:148,150,1300` (`JPN`/`ISR`/`LBN`), and `world_helpers.go:520` (`USA` FEIE/FTC) behind `WorldRuleset` policy flags (`ExemptionTaxRate > 0`, `rs.OffshoreJurisdictions`, `rs.SanctionedHardBan`, `rs.CitizenshipTaxStates`, `rp.PluralPersonalLaw`).

### Phase C3 — Concrete Era / Sci-Fi Proof Scenarios (Zero Go Edits)

| Scenario Pack | `pack.yaml` Core Settings | `ruleset.yaml` Highlights | Verified Behavior |
| :--- | :--- | :--- | :--- |
| **`historical-1920`** | `depends_on: [core]`, `start_year: 1920`, `ticks_per_year: 12`, `reserve_currency: "gbp"`, `reserve_anchor_iso3: "GBR"`, `disable_default_earth: true` | `validation_bounds.life_expectancy: [30, 85]`, `benchmark_markets: [gold, rail_bonds, consols]` (zero crypto), `tech_waves: [radio, aviation, electrification]`, `offshore_jurisdictions: [CHE]`, 1920s `tax_regimes` & `conscription_policies`, `naming.yaml` 1920s names | Runs full macro/career/family/housing/business/QBN loop in GBP (`£`) anchored to `GBR` CPI with zero `USD` or 2026 leakage. |
| **`scifi-2240`** | `depends_on: [core]`, `start_year: 2240`, `ticks_per_year: 10`, `unit_name: "cycle"`, `ticks_per_quarter: 2`, `default_cadence: 2`, `allowed_cadences: [1, 2, 5, 10]`, `era_suffix: " GSC"`, `reserve_currency: "credits"`, `reserve_anchor_iso3: "SOL"`, `disable_default_earth: true` | `validation_bounds.life_expectancy: [60, 220]`, `valid_regions: [inner_sol, belt, outer_moons]`, `tech_waves: [fusion_torch, orbital_fab, neural_lace]`, `credits` (`¤`) + `belt_scrip` (`฿`) FX & redenomination, custom polity laws & habitat cities | Formats `"2240 cycle 3 GSC"`, advances 10-tick years cleanly across macro/aging/loans/events, passes `packcheck` and `VerifyConservation()`. |

---

## 5. Verification Contract (CI Hard Gates)

Every PR across Pillars A, B, and C MUST satisfy the following executable verification suites:

### 5.1 Wire Protocol, JS `2^53` Precision & Server Gates (`internal/sim/wire`, `internal/server`)
1. **Static `2^53` Reflection Safety Gate (`internal/sim/wire/safety_test.go`):** Recursively inspects every exported DTO struct in `internal/sim/wire`; fails if any `kernel.Amount` field is unboxed as JSON number, any `EntityID`/`ContractID` is unstringified `uint64`, or any exported field lacks a snake_case `json` tag.
2. **Wire Round-Trip & Extreme-Value Precision Suite (`internal/sim/wire/roundtrip_test.go`):** Serializes and deserializes every DTO carrying `Amount(9_007_199_254_740_993)` (`2^53 + 1`), `Amount(-9_007_199_254_740_993)`, `Amount(math.MaxInt64)`, and `EntityID(1<<54 + 7)` and asserts exact string preservation and lossless round-trip parity.
3. **Idempotency & Concurrency Contract (`internal/server/idempotency_test.go`):**
   - Re-sending `sim.apply` and `sim.advance` with the same `idempotency_key` and identical payload returns `replayed: true` with identical receipt and **zero** duplicate ledger debit or RNG drift (both in-memory and after server restart reloading `timelines.sqlite`).
   - Re-sending the same `idempotency_key` with mutated payload returns `-32005` (`ERR_IDEMPOTENCY_CONFLICT`).
   - Submitting stale `expected_seq` returns `-32004` (`ERR_SEQ_MISMATCH`) with current head sequence.
4. **Full TUI-Parity Query & Command Coverage (`internal/server/rpc_parity_test.go`):** Exercises all 30+ `query.*` RPCs, `sim.preview`, `sim.apply`, `sim.advance`, `sim.resync`, `locale.catalog` (verifying full RU 4-form CLDR plurals + morphology preserved), `timeline.{create,fork,load,diff}`, and `commands.catalog` (asserting exact command count matches `Engine.RegisteredCommands()`).
5. **Client-Server Deterministic Replay Proof (`internal/server/replay_test.go`):** Drives a 60-tick interactive session over real loopback WebSocket AND over stdio NDJSON pipes (mixed commands, interrupt resolution, timeline fork), then replays `command_log` from Tick-0 keyframe into a clean headless `sim.Engine` and asserts `bytes.Equal(serverSnap, replayedSnap)`.
6. **Transport Security Gate (`internal/server/security_test.go`):** Verifies missing/wrong bearer token -> HTTP `401` / WS close `1008`, disallowed `Origin` -> HTTP `403`, non-loopback `--listen` without `--allow-remote` + `--auth-token` -> exit code `2`, oversized `>4 MiB` frame -> clean rejection, and stdio mode emits zero non-JSON bytes on `os.Stdout`.

### 5.2 Mod Pack SDK & CLI Gates (`packs`, `cmd/worldline`)
1. **Layered Mod Overlay, Override & Tombstone Suite (`packs/mod_sdk_test.go`):**
   - Loads disk mod on top of embedded `core` + `modern-2026`: verifies additive career/item/storylet, cross-pack storylet/MNC/item override, tombstone deletion, and canonical sorted `Bilateral` hashing.
   - Loads `kind: "locale"` German (`de`) overlay: asserts `SimPackHash()` is **100% identical** to unmodified `modern-2026` while `LocaleHash()` changes and `RenderTextRef("de", ...)` resolves with `en` fallback.
   - Verifies duplicate ID inside a single file still fails load, `KnownFields(true)` rejects typos, SemVer `engine_compat` mismatch fails loud, and symlink escape (`../etc/passwd`) / oversized YAML (`>16 MiB`) fail safely via `os.OpenRoot`.
2. **CLI Integration Suite (`cmd/worldline/main_test.go`):** Tests `worldline packcheck <dir>` (exit `0` on valid starter packs, exit `1` on broken pack, valid `--json` schema), `--pack-dir` + `--packs` in `--headless-sim` and `--serve stdio`, and validates all 3 packs in `examples/packs/`.

### 5.3 Era / Sci-Fi Separation & Zero-Regression Hard Gates (`internal/sim`, `internal/kernel`)
1. **Non-Modern Era & Sci-Fi End-to-End Soak (`internal/sim/v200_era_scifi_test.go`):**
   - Bootstraps both `historical-1920` (GBP, 1920 start, 12 ticks/yr, `disable_default_earth: true`) and `scifi-2240` (`credits`, 2240 start, 10 ticks/yr, `cadence=2t`, `disable_default_earth: true`) from disk packs via `NewPlayableEngineFromBundle`.
   - Advances 120 ticks with commands, FX swaps, loans, careers, and storylets; asserts `VerifyConservation() == nil` every tick, zero `NaN`/`Inf`, zero `"usd"`/`"USA"` entities/ledger rows, deterministic dual-run `bytes.Equal(snap1, snap2)`, and snapshot reload fixed-point parity.
2. **`modern-2026` Zero-Regression & Golden Save Gates:**
   - All 7 `v1.0.0` golden save fixtures (`testdata/golden/v1.0.0/`, per [`GOLDEN_SAVE_MIGRATION_SPEC.md`](GOLDEN_SAVE_MIGRATION_SPEC.md)) load cleanly, preserve byte-exact fixed-point snapshots (`reserve_currency` omitted for default `"usd"`), and pass 120-tick conservation & bilingual query sweeps.
   - `go test -race -timeout=20m -count=5 ./internal/sim -run TestDeterminism` (`TestDeterminism` + `TestDeterminismModernFullPipeline`) passes 5/5 runs.
   - `make check` (`gofumpt`, `go vet`, `golangci-lint` incl. all `depguard` isolation rules, full `-race` test suite, coverage gates `>=90%` kernel, `>=85%` sim/systems/storage/packs/server/i18n, `>=75%` tui) + `packs.CheckWithWorldData` zero-drift sync guard pass with zero issues.
