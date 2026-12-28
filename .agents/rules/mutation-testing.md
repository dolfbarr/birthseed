---
trigger: always_on
description: Govern Go and JS mutation testing execution: one-time full baseline plus periodic diff-scoped runs.
---

## Birthseed Mutation Testing Protocol

Mutation testing (`tools/muttest` for Go AST mutations and Stryker for compiled WebUI JS emitted from `internal/webui/src/*.ts`) measures test-suite defect-detection strength beyond line coverage.

### Mandatory Rules
1. **One-Time Full Baseline Run:** Upon first introduction of mutation testing in the repository (and after major quarterly test-architecture milestones), execute a full baseline pass (`make mutate-all`) across core Go and compiled WebUI JS packages (`internal/webui/assets/js/` built from `internal/webui/src/*.ts`) and persist the verified Killed / Survived / Mutation Score report in `docs/engineering/MUTATION_TESTING_BASELINE.md`.
2. **Periodic Diff-Scoped Runs:** During routine feature development, refactors, and bug fixes, do **not** run slow full-repo mutation sweeps on every commit. Instead, run targeted diff-scoped mutation checks periodically—and **always** before merging changes touching security, finance/ledger, probability/hazards, tax/accounting, persistence/migrations, or critical domain invariants:
   - Combined diff-scoped target: `make mutate-diff` (runs `go run ./tools/muttest --diff HEAD~1` and `node scripts/run_js_mutation.mjs --diff HEAD~1`)
   - Go only: `go run ./tools/muttest --diff HEAD~1`
   - WebUI TS->JS only (run `make build-webui` first when `src/*.ts` changed): `node scripts/run_js_mutation.mjs --diff HEAD~1` (or `pnpm --dir webui-tests run mutate:diff`)
3. **Zero Surviving Mutants Policy (Diffs & Touched Code):** Any surviving mutant (`Survived > 0`) produced by `make mutate-diff` (`tools/muttest --diff` / `scripts/run_js_mutation.mjs --diff`) is a **blocking defect** and MUST be killed by adding a targeted unit or property-based test (`rapid` / `fast-check`). Never leave surviving mutants unaddressed; mathematically equivalent mutants must be explicitly refactored or documented with proof.
   - Both runners enforce zero survivors by default in `--diff` mode (`tools/muttest --diff` enables `--fail-on-survived` by default and exits non-zero if `Survived > 0`; `scripts/run_js_mutation.mjs --diff` enforces `thresholds.break: 100` unless `--allow-survived` is explicitly passed for baseline reporting).
   - Baseline survivors recorded from the one-time initial full run (`docs/engineering/MUTATION_TESTING_BASELINE.md`) are tracked as technical debt to be burned down to `0` whenever those files are touched or during dedicated coverage/mutation hardening passes.
4. **Isolated Execution:** Mutation runs must never leave mutated source files in the working tree. `tools/muttest` executes against isolated temporary overlays/copies, and Stryker operates inside its own `.stryker-tmp/` sandbox.
