---
name: worldline-playthrough-qa
description: >-
  Runs scripted multi-year Worldline playthrough scenarios on major milestones to validate
  economic balance, fun/pacing telemetry, decision tension, timeline forks, and bilingual UX.
---

# Worldline Automated Playthrough QA

Use this skill on every major gameplay, economy, or UI change (Commits 5, 6, 8, 9, 10, 11, 12, 13, 14) to evaluate the game as a real player across short and long runs.

## Standard Playthrough Suite (`make playthrough`)

Execute `cmd/playthrough` across 4 deterministic scenarios:

1. **Lagos Bootstrap Survival (10 years / 120 ticks)**:
   - Low-wealth Age-18 start, job/micro-venture progression, Bandwidth + Strain dynamics, zero early burnout soft-lock.
2. **Berlin-NYC Remote Geo-Arbitrage & Mortgage Stress (15 years / 180 ticks)**:
   - Relocation with exit-tax preview, 3-rule international tax residency, tiered remote COLA/timezone friction, mortgage DTI/DSCR enforcement under Taylor-rule hike.
3. **Istanbul High-Inflation & Redenomination (25 years / 300 ticks)**:
   - Sovereign Bonds hedge, FX flow slippage, forced/organic 1,000:1 atomic redenomination with exact `VerifyConservation()`.
4. **Fork, Divergence & Retroactive `--lang ru` (10 years / 120 ticks)**:
   - Fork at Year 5, diverge strategies across branches, validate `DiffTimelines`, switch locale `en -> ru`, verify zero raw keys or `{{.` placeholders.

## Evaluation Criteria

- **Hard Invariants**: Zero panics, zero NaNs/Infs, strict conservation, zero deadlocked interrupts, zero unresolved `TextRef`s.
- **Game-Feel Telemetry**: Record median net worth, stress distribution, bankruptcy/recovery counts, opportunity hit rate, and decision tension notes.
- **Artifact**: Write a dated summary under `docs/playthroughs/<milestone>.md` and flag any balance regressions (e.g., dominant exploit, boring idle stretches, runaway inflation) as `P0/P1` follow-up tasks.
