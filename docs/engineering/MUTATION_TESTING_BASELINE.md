# Mutation Testing Baseline & `v4.5.0` Post-Ratchet Report

Mutation testing comparison across Birthseed's core pure-logic Go packages (`tools/muttest`) and pure-logic WebUI TypeScript/JavaScript modules (`@stryker-mutator/core`), per `.agents/rules/mutation-testing.md` and `AGENTS.md` §12.

- **Initial Baseline (`v4.2.0`, UTC):** `2026-12-27T07:24:01Z`
- **Post-Ratchet Verification (`v4.5.0`, UTC):** `2026-12-27T15:22:59Z`
- **Go Toolchain:** `go1.27.5` (`tools/muttest` AST mutator via isolated `go test -overlay`)
- **JS Toolchain:** `@stryker-mutator/core 10.2.0` (`command` runner over Node `node --test` zero-dep unit + `fast-check` property suites)
- **Score Formula:** $\text{Mutation Score} = \frac{\text{Killed} + \text{Timeout}}{\text{Killed} + \text{Timeout} + \text{Survived}} \times 100\%$ (compile errors excluded from denominator)

---

## 1. Go Core Packages (`tools/muttest --all`)

**Command executed:**

```bash
mise x go@1.27.5 -- go run ./tools/muttest --all --max-per-file 15 --max-per-pkg 60 --workers 6 \
  --report-md /tmp/v450_go_mut_after.md --report-json /tmp/v450_go_mut_after.json
```

**Execution wall time:** `1m43s` (zero workspace mutations; all mutants evaluated via temporary `-overlay` files).

### Before (`v4.2.0`) vs After (`v4.5.0` Post-Ratchet + Survivor Kills)

| Package | `v4.2.0` Baseline | `v4.5.0` Post-Ratchet (Pre-Kill) | `v4.5.0` Post-Kill Final | Killed / Timeout / Survived / CompileErr (Total) | Delta vs `v4.2.0` |
|---|---:|---:|---:|---|---:|
| `./internal/sim/wire` | `100.0%` | `100.0%` | **100.0%** | `14 / 0 / 0 / 1 (15)` | `+0.0 pp` |
| `./internal/statsdb` | `35.6%` | `53.4%` | **100.0%** | `58 / 0 / 0 / 2 (60)` | **+64.4 pp** |
| `./internal/config` | `60.0%` | `80.0%` | **93.3%** | `14 / 0 / 1 / 0 (15)` | **+33.3 pp** |
| `./internal/storage` | `89.5%` | `89.5%` | **89.5%** | `49 / 2 / 6 / 3 (60)` | `+0.0 pp` |
| `./internal/i18n` | `72.7%` | `77.3%` | **88.6%** | `39 / 0 / 5 / 2 (46)` | **+15.9 pp** |
| `./internal/kernel` | `57.6%` | `59.3%` | **72.9%** | `42 / 1 / 16 / 1 (60)` | **+15.3 pp** |
| `./internal/domain/modern` | `34.5%` | `34.5%` | **62.1%** | `36 / 0 / 22 / 2 (60)` | **+27.6 pp** |
| **TOTAL** | **58.1%** (`173/298`) | **64.6%** (`197/305`) | **83.6%** (`255/305`) | **`252 / 3 / 50 / 11 (316)`** | **+25.5 pp** |

### Go Survivor-Kill Suites Added in `v4.5.0`

- `internal/config/v450_mutation_kill_test.go`: exact `MaxConfigBytes` boundary load, empty legacy path fallback guard, and `'z'` BCP-47 language tag upper bound (`60.0% -> 93.3%`).
- `internal/i18n/v450_mutation_kill_test.go`: plural directive form-count bounds (`<2` / `>4`), explicit `ru` lexeme gender lookup, trailing single `{` template guard, and `FormatHeight`/`FormatSpeed` NaN/Inf/negative guards (`72.7% -> 88.6%`; all 5 remaining `i18n` survivors are mathematically equivalent boundary no-ops at `0`).
- `internal/kernel/v450_mutation_kill_test.go`: `EventBus.SetLimits` & exact `maxEvents` boundary, `NewClock` zero-cadence default, `ContractStore.Expire` `minExpiry` advancement, `ItemDef.EffectiveSurface`, `EntityStore.Add` non-nil `Tags`, `RelationGraph` directed/symmetric index invariants, `QuoteSwapFX` tiny-rate clamp, `ModifierStack` `minExpiry` Add/Rebuild, `RNG.ensureInit`, `ParseSemVer` empty segment, `DecodeSnapshot` version bounds, and `FormatMoneyForCurrency` zero-decimal currency rule (`57.6% -> 72.9%`).
- `internal/statsdb/v450_mutation_kill_test.go`: Vose Alias exact `1:3` distribution check (`u < prob[col]`), `SampleBirthEthnicity`/`SampleNonMixedBirthEthnicity` fallbacks, `capturePatEnvelope` casing boundaries, `invNormalCDF` exact quantiles, `FamilyWealthClassProbs` sum conservation, `SampleFamilyWealthForClass` working-class multiplier and trust unlock age splits, and `world_tables_registry` normalization/sort invariants (`35.6% -> 100.0%`, `0` survivors).
- `internal/domain/modern/v450_mutation_kill_test.go`: exact numeric and logical boundary assertions across `EvaluateFearRealizationStress`, `EvaluateEarnedTraits`, `CommodityCycleMultiplier`, `DietRoutineMonthlyCostMult`, `ComputeOffenseDetectionOdds`, `schoolGapWealthMultiplier`, `DeriveCountryGovernance`, `HealthProfileForISO`, `ComputeBaseLivingCost`, `LanguagesMatch`, `YouthAllowanceAgeBandMult`, `ComputeActuarialInsuranceQuotes`, `ComputeNaturalizationOddsForISO`, `ComputeVoterBlocs`, `ComputeDisputeResolutionOdds`, `ComputeRelocationCostLocal`, `ComputeChildBurden`, `UniTierHiringDeltaForWorkISO`, `deriveSocialAcceptanceBand`, `ComputeGarnishedBankruptcyAmount`, `SelectAdultChildCareer`, and `ComputeCompatibility` (`34.5% -> 62.1%`).

---

## 2. WebUI JS/TS Pure Modules (`@stryker-mutator/core`)

**Command executed (`v4.5.0` full `--all` scope across 2,477 mutants):**

```bash
node scripts/run_js_mutation.mjs --all --concurrency 4
```

*(Covers all executable pure-logic functions in `internal/webui/assets/js/format.js:1-175,974-1077`, `internal/webui/assets/js/ui_kit.js:1-437`, and `internal/webui/assets/js/i18n_ui.js:924-1047` — 3.6× wider than the `v4.2.0` initial 687-mutant slice while excluding static dictionary/ISO tables.)*

**Execution wall time:** `4m10s` (isolated inside `webui-tests/.stryker-tmp/`).

### Before (`v4.2.0`) vs After (`v4.5.0` Post-Ratchet + Survivor Kills)

| Module Scope | `v4.2.0` Baseline (Narrow 687-Mutant Slice) | `v4.5.0` `--all` Pre-Kill (`2,477` Mutants) | `v4.5.0` `--all` Post-Kill Final | Killed / Timeout / Survived (Total) | Delta vs Pre-Kill |
|---|---:|---:|---:|---|---:|
| `format.js` (`1-175`, `974-1077`) | `31.71%` *(432)* | `28.63%` | **88.18%** | `618 / 1 / 83 (702)` | **+59.55 pp** |
| `ui_kit.js` (`1-437`) | `37.25%` *(255)* | `22.32%` | **69.11%** | `904 / 0 / 404 (1,308)` | **+46.79 pp** |
| `i18n_ui.js` (`924-1047`) | *(not in v4.2.0 slice)* | `10.28%` | **68.09%** | `318 / 0 / 149 (467)` | **+57.81 pp** |
| **TOTAL** | **33.77%** (`232/687`) | **21.84%** (`541/2,477`) | **74.32%** (`1,841/2,477`) | **`1,840 / 1 / 636 (2,477)`** | **+52.48 pp** *(+40.55 pp vs `v4.2.0`)* |

### JS Survivor-Kill Suite Added in `v4.5.0`

- `webui-tests/unit/v450_mutation_kill.test.mjs` (100% zero-dependency, registered in `webui-tests/stryker.config.mjs`): added exact return-value, boundary, error-code, EN/RU localization, DOM attribute, and modal lifecycle assertions across all 3 pure-logic modules (`+1,300` mutants killed on the full 2,477-mutant sweep).
- Note: the `v4.2.0` prototype-lookup finding (`humanizeEnum("toString")`) was resolved via `Object.hasOwn(...)` guards in `i18n_ui.ts` and is now locked by both `v400_property.test.mjs` and `v450_mutation_kill.test.mjs`.

---

## 3. Routine Diff-Scoped Usage

Do **not** run full-repo mutation sweeps on every commit. Use fast diff-scoped runs during routine development and before merging security, finance, probability, persistence, or critical domain changes:

```bash
# Go diff-scoped (mutates only changed non-test Go lines vs HEAD~1)
go run ./tools/muttest --diff HEAD~1

# JS diff-scoped (mutates only changed internal/webui/assets/js/*.js files vs HEAD~1)
node scripts/run_js_mutation.mjs --diff HEAD~1
```
