## Summary

- What changed and why?

## Verification

- [ ] `make check` passes locally (lint, `depguard` DAG, race tests, per-package coverage gates)
- [ ] New/updated regression tests cover the change
- [ ] `CHANGELOG.md` updated under `[Unreleased]` (if user-visible)
- [ ] Determinism & SFC conservation preserved (no unsorted map iteration, no global `math/rand`)
- [ ] Visual screenshot / layout check completed (if UI changed)

## Contribution License Notice

By submitting this pull request, I agree that my contribution is licensed under [EULA.txt](EULA.txt) Section 4.
