---
trigger: always_on
description: Govern Go and JS mutation testing execution: one-time full baseline plus periodic diff-scoped runs.
---

## Birthseed Mutation Testing Protocol

Mutation testing (`tools/muttest` for Go AST mutations and Stryker for WebUI JS) measures test-suite defect-detection strength beyond line coverage.

### Mandatory Rules
1. **One-Time Full Baseline Run:** Upon first introduction of mutation testing in the repository (and after major quarterly test-architecture milestones), execute a full baseline pass across core Go and WebUI JS packages and persist the verified Killed / Survived / Mutation Score report in `docs/engineering/MUTATION_TESTING_BASELINE.md`.
2. **Periodic Diff-Scoped Runs:** During routine feature development, refactors, and bug fixes, do **not** run slow full-repo mutation sweeps on every commit. Instead, run targeted diff-scoped mutation checks periodically—and **always** before merging changes touching security, finance/ledger, probability/hazards, tax/accounting, persistence/migrations, or critical domain invariants:
   - Go diff-scoped: `go run ./tools/muttest --diff HEAD~1` (or `make mutate-diff` once wired)
   - JS diff-scoped: `node scripts/run_js_mutation.mjs --diff HEAD~1` (or `pnpm --dir webui-tests run mutate:diff`)
3. **Isolated Execution:** Mutation runs must never leave mutated source files in the working tree. `tools/muttest` executes against isolated temporary overlays/copies, and Stryker operates inside its own `.stryker-tmp/` sandbox.
4. **Act on High-Value Survivors:** When surviving mutants expose missing boundary checks, sign/overflow guards, or XSS/escaping assertions, add targeted unit or property-based tests (`rapid` / `fast-check`) rather than ignoring survivors.
