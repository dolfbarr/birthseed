---
trigger: always_on
description: Enforce read-only existing tests during bug fixes, optimizations, and refactorings; fix production code when tests turn red.
---

## Birthseed Testing Integrity Rule

Tests are the executable specification of Birthseed's deterministic invariants, financial conservation, and UX contracts.

### Mandatory Rules
1. **Existing Tests Are Read-Only:** All existing test files (`*_test.go`, `*.test.mjs`, `*.spec.mjs`, and Storybook visual baselines) are strictly read-only during bug fixes, performance optimizations, and refactorings.
2. **Red Test = Fix Production Code, Never the Test:** Never modify, weaken, skip (`t.Skip`, `.skip`), relax assertions, or delete an existing failing (red) test to make a suite green. Diagnose the root cause and fix the production implementation until the red test passes.
3. **Additive Regression Coverage Only:** When fixing a defect or adding behavior, add new tests (or new subtests in a new test file) that reproduce the defect first (seen failing against broken code) and verify the fix, without altering existing assertions.
4. **Explicit Spec-Change Gate:** An existing test may only be edited when the user explicitly requests a breaking specification or contract change. Document the approved specification change clearly in the commit message and, for architectural or wire-contract changes, in the corresponding ADR under `docs/architecture/ADR-NNNN-*.md`.
