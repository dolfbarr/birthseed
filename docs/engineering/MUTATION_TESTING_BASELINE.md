# Mutation Testing Baseline Report (`v4.0.0`)

One-time initial mutation testing baseline executed across Birthseed's core pure-logic Go packages (`tools/muttest`) and pure-logic WebUI JavaScript modules (`@stryker-mutator/core`), per `.agents/rules/mutation-testing.md` and `AGENTS.md` §12.

- **Recorded (UTC):** `2026-12-27T07:24:01Z`
- **Go Toolchain:** `go1.27.5` (`tools/muttest` AST mutator via isolated `go test -overlay`)
- **JS Toolchain:** `@stryker-mutator/core 10.2.0` (`command` runner over Node `node --test` unit + `fast-check` property suites)
- **Score Formula:** $\text{Mutation Score} = \frac{\text{Killed} + \text{Timeout}}{\text{Killed} + \text{Timeout} + \text{Survived}} \times 100\%$ (compile errors excluded from denominator)

---

## 1. Go Core Packages Baseline (`tools/muttest`)

**Command executed:**

```bash
go run ./tools/muttest --all --max-per-file 15 --max-per-pkg 60 --workers 6 --timeout 20s \
  --report-md /tmp/go_mutation_baseline.md --report-json /tmp/go_mutation_baseline.json
```

**Execution wall time:** `1m31s` (zero workspace mutations; all mutants evaluated via temporary `-overlay` files).

| Package | Total | Killed | Timeout | Survived | CompileError | Mutation Score |
|---|---:|---:|---:|---:|---:|---:|
| `./internal/sim/wire` | 6 | 6 | 0 | 0 | 0 | **100.0%** |
| `./internal/storage` | 60 | 49 | 2 | 6 | 3 | **89.5%** |
| `./internal/i18n` | 46 | 32 | 0 | 12 | 2 | **72.7%** |
| `./internal/config` | 15 | 9 | 0 | 6 | 0 | **60.0%** |
| `./internal/kernel` | 60 | 33 | 1 | 25 | 1 | **57.6%** |
| `./internal/statsdb` | 60 | 21 | 0 | 38 | 1 | **35.6%** |
| `./internal/domain/modern` | 60 | 20 | 0 | 38 | 2 | **34.5%** |
| **TOTAL** | **307** | **170** | **3** | **125** | **9** | **58.1%** |

### Top Go Surviving-Mutant Improvement Targets

1. **`./internal/domain/modern` (`34.5%`, 38 survivors):**
   - Arithmetic & boundary conditions in pure helper calculators lack exact numeric pin tests (e.g. `careers_exams_v2170.go:171` `/ -> *`, `clinical_v2190.go:434` `+ -> -`, `crime.go:314` `* -> /`, `health_country.go:302` `* -> /`, `macro_first_principles_v2180.go:519` `- -> +`, `politics_v2200.go:627` `* -> /`, `aptitude.go:459` `>= -> >`, `bankruptcy.go:203` `<= -> <`).
   - Action: Add targeted boundary/exact-value unit and `rapid` property assertions when modifying any domain calculator.
2. **`./internal/statsdb` (`35.6%`, 38 survivors):**
   - `internal/statsdb/alias.go:106,118` (`< -> <=`) and `internal/statsdb/aptitude.go:21,42,54` (`+ -> -`, `< -> <=`) show that statistical distribution tests verify coarse ranges rather than exact boundary thresholds and deterministic quantile edges.
   - Action: Add exact small-table Vose Alias weight boundary tests and aptitude sampler monotonicity tests.
3. **`./internal/kernel` (`57.6%`, 25 survivors):**
   - Several survivors are defensive boundary guards (`clock.go:68,94` `<= -> <`, `bus.go:55,96` `> -> >=`, `contracts.go:135` `|| -> &&`).
   - Action: Add exact zero-boundary unit assertions for `Clock` defaults and `EventBus` subscriber limits.
4. **`./internal/config` (`60.0%`, 6 survivors) & `./internal/i18n` (`72.7%`, 12 survivors):**
   - `config.go:292,561,667,765,855,860` normalization boundary guards and `i18n/template.go:115` / `i18n/context.go:142` edge cases.
5. **`./internal/storage` (`89.5%`, 6 survivors) & `./internal/sim/wire` (`100.0%`, 0 survivors):**
   - Strong baseline; remaining storage survivors are minor non-critical branches (`fullearth.go:98`, `hall_of_fame.go:286`, `nocow_linux.go:28`, `timeline.go:335`, `worlddata_v3.go:548`).

---

## 2. WebUI JavaScript Baseline (Stryker)

**Command executed:**

```bash
node scripts/run_js_mutation.mjs --mutate internal/webui/assets/js/format.js:1-208,internal/webui/assets/js/ui_kit.js:1-110 --concurrency 4
```

*(Line ranges focus Stryker on executable formatting, currency, XSS-escaping, text-unwrapping, and core primitive-builder logic while excluding the static 200-entry `ISO3_FALLBACK_NAMES` dictionary table in `format.js:209-415`.)*

**Execution wall time:** `2m26s` (isolated inside `webui-tests/.stryker-tmp/`).

| Module Scope | Total | Killed | Timeout | Survived | NoCoverage | Mutation Score |
|---|---:|---:|---:|---:|---:|---:|
| `internal/webui/assets/js/format.js:1-208` | 432 | 136 | 1 | 295 | 0 | **31.71%** |
| `internal/webui/assets/js/ui_kit.js:1-110` | 255 | 95 | 0 | 160 | 0 | **37.25%** |
| **TOTAL** | **687** | **231** | **1** | **455** | **0** | **33.77%** |

### Top JS Surviving-Mutant & Property-Test Findings

1. **`format.js:1-208` (`31.71%`, 295 survivors):**
   - `SCRIPT_LOCKED_CURRENCY_MAP` fallback replacement strings (`lines 6–10`), `uuidKey()` fallback branch (`line 24`), `convertReserveDeltaToDisplay()` scaling thresholds (`|rawBase| >= 100`), `playSpeedDelayMs()` exact millisecond timings, and `formatYearsLabel()` decimal-vs-integer Russian plural branches have survived mutants where tests checked only non-emptiness or one branch.
2. **`ui_kit.js:1-110` (`37.25%`, 160 survivors):**
   - `button()` / `badge()` optional attribute branches (`idAttr`, `disAttr`, `titleAttr`, `extra`, `variant === 'icon'`, icon class `'ico'` vs `'ico-xs'`, empty-string fallback branches) had `StringLiteral` and `ConditionalExpression` survivors because existing DOM tests asserted presence of primary classes rather than exact negative/empty-attribute behavior.
3. **Real Defect Surfaced by `fast-check` Property Tests (`i18n_ui.js`):**
   - `fast-check` found counterexample `humanizeEnum("toString")` in `internal/webui/assets/js/i18n_ui.js:1094`: `ENUM_FALLBACKS[lang][clean]` performs an unguarded prototype-chain lookup on a plain object, returning `Object.prototype.toString` (`[Function: toString]`) instead of a string. Tracked for follow-up hardening with `Object.hasOwn(...)` in `i18n_ui.js`.

---

## 3. Routine Diff-Scoped Usage

Do **not** run full-repo mutation sweeps on every commit. Use fast diff-scoped runs during routine development and before merging security, finance, probability, persistence, or critical domain changes:

```bash
# Go diff-scoped (mutates only changed non-test Go lines vs HEAD~1)
go run ./tools/muttest --diff HEAD~1

# JS diff-scoped (mutates only changed internal/webui/assets/js/*.js files vs HEAD~1)
node scripts/run_js_mutation.mjs --diff HEAD~1
```
