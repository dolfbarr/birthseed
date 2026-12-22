# Technical Specification & ADR: `v2.10.0` (Shipped) & `v2.12.0`–`v2.13.0` Deep Vertical Loops, Stateful Narrative Echoes & Offline SDG Reflection

- **Status**: Approved (`v2.10.0` Shipped; Waves C–D shifted cleanly to `v2.12.0`–`v2.13.0` after `v2.11.0` Foundation promotion)
- **Target Releases**: `v2.10.0` (Shipped), `v2.12.0` (Wave C), `v2.13.0` (Wave D) (strictly forward-only atomic releases)
- **Scope Origin**: Cleanroom vertical-depth expansion — 100% original simulation architecture, prose, formulas, and empirical calibration.
- **Explicit Exclusions**: Further expansion of historical birth eras beyond `v2.9.0` (`1960`/`1980`/`2000`/`2026`); interactive card/roulette gambling minigames; outbound telemetry / server-hosted memorial walls; supernatural/magic/cult mechanics (left strictly to external Mod SDK packs).

---

## 1. Resolved Architectural Decisions

| # | Decision Branch | Locked Decision | Rationale & Guardrail |
| :---: | :--- | :--- | :--- |
| 1 | **Domain Scope** | Include 5 vertical clusters: (a) Stateful Long-Arc Echoes + Offline SDG/Cohort Album, (b) Creative & Media Production Studio, (c) Restaurant Ops + Inventor's Lab + Pro/Combat Sports, (d) Garage & Motorsport (Circuit + Street), (e) Gambling & Casino. Exclude deeper historical era timelines. | Keeps modern-2026 empirical world cohesive while closing the highest-replayability mechanical gaps. |
| 2 | **Gambling & Casino Compliance / SFC** | Full loop (player gambling sessions + casino ownership/licensing/compliance) with strictly negative EV (`-2%..-8%`) cleared through SFC counterparty pools, behavioral gambling-compulsion habit + therapy/self-exclusion, abstract two-phase `Plan`/`Execute` sessions (zero interactive minigames), zero positive stress buffs, and automatic hiding/suppression in `classroom` mode. | Preserves `Ledger.VerifyConservation()`, eliminates `ArchOptimizerBot` infinite-money exploits, avoids PEGI/ACB/Steam minigame pitfalls, and maintains 100% TUI + WebUI/Electron parity. |
| 3 | **UX Disclosure & Turn Pacing** | **Progressive Disclosure** with zero new top-level tabs: each loop surfaces contextually where relevant (`Creative/Sports/Inventor` in `Life -> Career/Hobbies`, `Restaurant/Casino` in `Money -> Businesses`, `Garage/Racing` in `People -> Inventory/Crime`) and runs monthly via standing policies with rare high-leverage decisions (release, bout, race, inspection, audit). | Prevents top-bar bloat and preserves crisp monthly tick pacing for players not engaging in a given vertical. |
| 4 | **Economic Variance & Anti-Exploit Balance** | **Realistic Pareto (winner-take-most)** distribution: median creator/athlete earns modest/side-hustle income; top 1–3% reach millions via royalties/contracts/purses; real risks include audience/algorithm decay, burnout, athletic peak decline (`30–35`) & career-ending injuries, vehicle depreciation/maintenance & street-racing crash/arrest liability — strictly enforced by `ArchOptimizerBot` & `tools/balance -mc -strict`. | Prevents arcade-style guaranteed age-25 multimillionaire inflation while rewarding mastery and lucky breakouts. |
| 5 | **Stateful Echoes & Offline Privacy** | 100% offline, zero-telemetry architecture: bounded `MemoryAnchor` list (`<= 24` entries, `omitempty`) on `PersonComponent` tracking pivotal early decisions with live/deceased `TargetID` guards for 15–35y callbacks + Chronicle integration; local End-of-Life Milestone Album & SDG/Cohort Reflection powered strictly by embedded 186-country UN WPP / World Bank / OECD baselines + local SQLite Hall of Fame. | Strictly honors `PRIVACY.md` zero-telemetry contract and guarantees `v1.0.0`/`v2.0.0` golden save backward compatibility (`< 2 KiB` serialized overhead). |
| 6 | **Release Sequencing & Client Parity** | 3 atomic releases (`v2.10.0` -> `v2.12.0` -> `v2.13.0`) with **100% TUI + WebUI/Electron parity** (`wire` DTOs + `query.*` RPCs + TUI views/modals + WebUI contextual panels) and full balance/coverage gates on every release. | Eliminates giant risky diffs and preserves permanent CLI/TUI/WebUI/Desktop parity. |

---

## 2. Acyclic Package DAG & Persistence Invariants

All changes strictly obey `AGENTS.md` `depguard` boundaries:
- **State Ownership**: New typed structs live exclusively in `internal/domain/modern/` using `omitempty` JSON fields (zero breaking changes to frozen `testdata/golden/v1.0.0/` and `testdata/golden/v2.0.0/` fixtures).
- **Zero Cross-System Imports**: Domain systems (`business`, `career`, `hobbies`, `crime`, `health`, `events`, `accounting`) communicate strictly via `kernel.EventBus` and `WorldState` components.
- **Determinism**: Zero unsorted `map` iteration, zero global `math/rand` (strictly `kernel.SplitRNG(ws.Seed, domainTag, entityID, tick)`), 128-bit `kernel.MulDiv` for all monetary math, and `Ledger.VerifyConservation()` at every tick boundary.
- **Two-Phase Commands**: Every new mutation implements pure read-only `Plan(readView) (ActionPlan, error)` (zero RNG mutation) and `Execute(state, rng, plan)` with `Plan.GuaranteedDeltas == Execute` tests.
- **Language-Agnostic State**: Zero translated prose stored in components or chronicle entries; all UI/event strings use `kernel.TextRef{Key, Params}` rendered in EN & RU via `internal/i18n` with gender-exact `ResolveEntityGender` / `{{g:...|...|...}}` support.

---

## 3. Edge Cases, Failure Modes & Guardrails

1. **Deceased / Relocated NPCs in `MemoryAnchor` Callbacks**:
   - Before firing a 15–35y callback referencing `anchor.TargetID`, check `ws.Entities.Get(anchor.TargetID)`. If `!ent.Alive`, route cleanly to a memorial/heir/legacy variant (never spawn a "zombie" dialogue with a dead contact).
2. **SFC Conservation on Gambling, Purses, Royalties & Racing Stakes**:
   - Casino bets/payouts clear against country `HouseholdPoolID` or the owned `KindBusiness` casino ledger; sports purses/media royalties clear against `CapPoolID` / country `HouseholdPoolID`; street-racing wagers clear against `HouseholdPoolID` / `CapPoolID` with explicit tax/seizure flows. Zero money creation or destruction.
3. **Classroom / Safe Mode (`contentFilter == "classroom"`)**:
   - Suppresses gambling sessions, casino ownership actions, gambling-compulsion interrupts, and underground street-racing actions/interrupts across both simulation (`StepOneTick` + `Plan()` guards) and UI (hidden in WebUI/Electron & TUI).
4. **Save Migration & Snapshot Bounds**:
   - `MemoryAnchors` capped at `24` entries per person (oldest low-weight anchor evicted deterministically); `CreativeProjects` catalog capped at `32` active/archived works; `Garage` capped at `24` vehicles. All new fields `omitempty` so pre-`v2.10.0` saves load with zero errors.
5. **Anti-Exploit Guards**:
   - Gambling house edge (`2%–8%`) + monthly session cap + addiction spiral risk prevents positive-EV farming.
   - Creator channels apply monthly audience decay + saturation curve + bandwidth cost (`+8..+14 BW`) so passive infinite scaling is impossible.
   - Combat/Pro sports enforce age-30+ physical attrition curve, injury risk, and anti-doping/medical suspension gates.

---

## 4. Three-Wave Implementation Roadmap & Checklist

### Wave A — `v2.10.0`: Stateful Narrative Echoes, Offline SDG Cohort Album & Creative/Media Studio *(Shipped)*
- [x] **A1. `MemoryAnchor` Engine & Long-Arc Echoes**:
  - Add `MemoryAnchor` (`ID`, `Kind`, `Tick`, `TargetID`, `CityID`, `Tag`, `Weight`) + `MemoryAnchors []MemoryAnchor` (`omitempty`, max 24) on `modern.PersonComponent`.
  - Record anchors on pivotal life events (mentorship, university/olympiad, emigration, first startup/rejection, arrest, marriage/divorce, breakout creative release).
  - Add `20+` bilingual EN/RU stateful 15–35y callback storylets (`packs/modern-2026/storylets_v2100.yaml`) referencing live/deceased `TargetID` and `CityID` cleanly; wire echo references into `internal/chronicle` literary chapters.
- [x] **A2. Offline End-of-Life Milestone Album & SDG / Birth-Cohort Reflection**:
  - Add `QueryLifeReflection(lang)` (`internal/sim`) & `query.life_reflection` RPC comparing finished life outcomes (lifespan, education attainment, real peak/final net worth, health/stability, mobility, civic/philanthropic footprint) against embedded 186-country UN WPP / World Bank / OECD baselines + local SQLite Hall of Fame percentiles.
  - Render visual Milestone Album & SDG Cohort Reflection card in Death/Succession modal (WebUI/Electron + TUI `EndScreen`) and enrich the downloadable `.svg`/`.png` Life Card.
- [x] **A3. Active Creative & Media Production Studio**:
  - Add `modern.CompCreative` (`CreativeStudioComponent`, `omitempty`) supporting 3 production tracks: **Film/Documentary**, **Music Album/Masters**, and **Creator/Video Channel** (standing monthly cadence, audience/subscribers, algorithm decay, sponsorships, festival/award rolls, back-catalog royalties cleared via SFC).
  - Add two-phase commands (`start_creative_project`, `set_creator_channel_policy`, `sell_catalog_rights`), `query.creative_studio` RPC, TUI contextual panel in `Career/Hobbies`, and WebUI contextual card in `Life -> Career`.
- [x] **A4. Verification Gate (`v2.10.0`)**:
  - `make check` (`>=85%` coverage), `TestDeterminism -count=5`, `testdata/golden/v1.0.0` + `v2.0.0` compat, `tools/balance -mc -strict` (`ArchOptimizerBot`), Playwright E2E + `axe-core`, and visual screenshot inspection.

### Wave C — `v2.12.0`: Operational Verticals — Restaurant/Retail Ops, Inventor's Lab & Pro/Combat Sports
- [ ] **B1. Hands-On Hospitality, Ethnic Restaurants, Small Retail & Franchise Operations**:
  - Extend `modern.FirmComponent` with `HospitalityOps *HospitalityOpsState` (`omitempty`: menu tier, **origin/ethnic cuisine tag** linking player heritage/birth/lived countries to local & diaspora demand, kitchen/FOH staffing ratio, hygiene/inspection score, star rating `0..3`, reputation/review trend) for `hospitality` businesses.
  - Add dedicated `small_retail_shop` (corner shop / neighborhood market) archetype and regional convenience/cafe franchise formats (`convenience_mini_mart`, `specialty_cafe_chain`, including East Asian / Korean high-saturation convenience & cafe franchise royalty/competition curves) alongside existing `franchise_unit` (strictly distinct archetype IDs from `v2.24.0` `BizArchetypePassionVenture`).
  - Add two-phase commands (`set_restaurant_ops`, `expand_venue_location` supporting multi-unit expansion gambles for `<30`-staff small/mid-size firms), monthly inspection/critic storylets, structured **Retirement Business Disposition Prompt** on `CmdRetire` (Sell / Hand over to `HeirGMID` / Keep passive GM), and TUI & WebUI contextual controls inside `Money -> Businesses`. *(macOS CI `timeout-minutes: 35` moved upfront to `v2.11.0` Foundation.)*
- [ ] **B2. Inventor's Lab (Prototypes -> Products)**:
  - Extend `PersonComponent` with `Prototypes []PrototypeProject` (`omitempty`) linking R&D work, `TechWaves` phase, `Patents`, hardware/software prototyping costs, regulatory testing, and commercial product launch/licensing royalties.
  - Add two-phase commands (`start_prototype`, `commercialize_prototype`), `query.inventor_lab` RPC, and contextual TUI/WebUI panels under `Life -> Career`.
- [ ] **B3. Pro & Combat Sports Career Loop**:
  - Add `SportsProfile *SportsCareerState` (`omitempty`, with upfront `LeagueID`/`DisciplineID` extensibility slots for `v2.21.0` Pro Team Leagues/Martial Arts/Olympics) on `CareerComponent` / `PersonComponent` for pro-athlete & combat-sports tracks: division ranking, seasonal schedule / bout offers, purse & endorsement contracts, championship titles, age-30–35 physical peak curve, concussion/injury wear, and transition to Coach/Commentator.
  - Add two-phase commands (`schedule_bout_or_season`, `sign_sports_endorsement`, `retire_from_sport`), `query.sports_career` RPC, and contextual TUI/WebUI panels under `Life -> Career`.
- [ ] **B4. Verification Gate (`v2.12.0`)**:
  - Full `make check`, `ArchOptimizerBot` balance envelope gate, `TestDeterminism -count=5`, golden save compat, Playwright E2E + `axe-core`, and visual inspection.

### Wave D — `v2.13.0`: Garage, Motorsport & Regulated Gambling / Casino
- [ ] **C1. Garage, Collector Vehicles, Country Driving Ages, Trade-In & Motorsport**:
  - Add `modern.CompGarage` (`GarageComponent`, `omitempty`, max 24 vehicles) tracking owned cars/motorcycles, condition/maintenance, tuning tier, appreciation/depreciation, **car & motorbike trade-in** (`TradeInVehicleID` crediting `65%` condition-adjusted depreciated value toward a replacement car/motorcycle via SFC), legal amateur/pro circuit racing, and underground street racing (linked to `crime`, heat, license suspension, crash injury, and `classroom` suppression).
  - Introduce country-varied minimum driving & motorcycle/moped licensing ages (`16–18`). *(Verified age-16 scooter bugfix in `packs/modern-2026/items.yaml:278,930` already promoted upfront to `v2.11.0` Foundation.)*
  - Add two-phase commands (`tune_vehicle`, `enter_circuit_race`, `enter_street_race`), `query.garage` RPC, and contextual panels in `People -> Inventory` & `People -> Crime`.
- [ ] **C2. Regulated Gambling & Casino Loop**:
  - Add `GamblingState` (`omitempty`) on `HealthComponent` / `PersonComponent` (behavioral compulsion risk, self-exclusion lock, therapy recovery) + casino business archetype (`casino_venue` with licensing fee, regulatory audits, compliance risk, SFC pool clearing).
  - Add abstract two-phase commands (`gamble_session` with `-2%..-8%` EV Preview & hard loss-limit / self-exclusion support, `toggle_gambling_self_exclusion`) with zero positive stress buffs and full `classroom` suppression in both engine & UI.
- [ ] **C3. Verification Gate (`v2.13.0`)**:
  - SFC zero-leak tests for all gambling/racing/casino cashflows, negative-EV Monte Carlo verification (`mean ROI < 0` across 10,000 sessions), `classroom` suppression tests, `make check`, `ArchOptimizerBot` strict gate, Playwright E2E + `axe-core`, and visual inspection.

---

## 5. Verification & Acceptance Contract (Per Release)

Every release (`v2.10.0`, `v2.12.0`, `v2.13.0`) must pass before tagging:
1. `make check` — `fmt`, `vet`, `golangci-lint` (`depguard` 0 issues), `-race` tests across all Go packages, per-package statement coverage thresholds (`kernel >= 90%`, `sim/systems/server/webui/packs >= 85%`, `tui >= 75%`, `cmd >= 70%`), `TestDeterminism -count=5`.
2. `go test ./internal/sim -run TestGolden` — 100% compatibility with frozen `v1.0.0` and `v2.0.0` golden saves.
3. `go run ./tools/balance -mc -seeds 200 -strict` — `ArchOptimizerBot` confirms zero infinite-money exploits across Creative, Restaurant, Inventor, Sports, Motorsport, and Gambling loops.
4. `node --test webui-tests/unit/webui_core.test.mjs` + Playwright Chromium E2E (`workstation.spec.mjs` + `promo_site.spec.mjs`) + `axe-core` WCAG AA/AAA + `bash packaging/dry_run.sh`.
5. Visual verification of EN/RU WebUI/Electron & TUI screenshots via `read_file` before merging to `main`.
