# Birthseed `v2.13.0` – `v2.14.0` Specification: Personal Memory UX, Lifecycle Realism, Bilateral Historical Memory & Cultural Depth

**Status:** Approved Roadmap Specification (`2026-12-21`)  
**Target Releases:** `v2.13.0` (Wave D), `v2.14.0` (Wave E)  
**Predecessor:** [`V2100_V2120_VERTICAL_DEPTH_SPEC.md`](./V2100_V2120_VERTICAL_DEPTH_SPEC.md)  
**Architectural Constraints:** Strict acyclic package DAG (`golangci-lint` `depguard`), 100% offline zero-telemetry execution, 128-bit SFC ledger conservation (`VerifyConservation`), two-phase `Plan == Execute` commands, `omitempty` backward snapshot compatibility with `v1.0.0`/`v2.0.0` golden fixtures, and full TUI + WebUI/Electron parity.

---

## 1. Design Principles & Guardrails

1. **100% Offline & Privacy-First**: All bookmarks, journal notes, Hall of Fame dashboards, Life Compass emblems, blocked-name filters, and external-AI clipboard prompt exports stay strictly local. Zero outbound HTTP calls, zero third-party API keys, zero analytics.
2. **Institutional, Symmetric Historical Memory (Zero Stereotyping)**: Bilateral historical ties and tensions (`v2.14.0`) model verifiable institutional, diplomatic, linguistic, and legal-ancestry structures (visa barriers, diplomatic recognition, trade blocs, *jus sanguinis* repatriation, shared lingua franca, multi-decade sanction scars, generational family reconciliation). Every tension is dynamic, symmetric across all 186 countries, and capable of decaying across peaceful decades or escalating after simulation wars/sanctions.
3. **Positive-Capability Neurodivergence**: Neurodivergent profiles (`v2.14.0`) never act as flat statistical debuffs; every profile pairs realistic country-dependent diagnosis/accommodation friction with distinct aptitude upsides (e.g., hyperfocus/divergent creativity/spatial-analytical lift).
4. **Content Safety & Classroom Compliance**:
   - Excludes graphic wartime atrocities, self-harm/suicide, and non-consensual sexual violence to protect multi-region age ratings (`ACB`/`USK`/`PEGI`/`ESRB`/Steam) and classroom usability.
   - When `ContentFilter == "classroom"`, bilateral diplomacy, visa rules, repatriation, and languages remain active while acute ethno-political household-friction storylets are suppressed.
5. **Progressive Disclosure**: Zero new top-level navigation tabs in TUI or WebUI/Electron. All controls mount cleanly inside existing Story, Life, Money, World, People, Settings, and Hall of Fame panels.

---

## 2. `v2.13.0` (Wave D) — Personal Memory UX, Accessibility & Lifecycle Realism

### D1. Chronicle Bookmarks (`★`), 1-Line Player Notes (`✎`) & "Unfinished Threads"
- **State (`internal/domain/modern/components.go`)**:
  - Add `StarredChronicleSeqs []uint64` (`json:"starred_chronicle_seqs,omitempty"`, cap `32`) and `PlayerNotes []PlayerJournalNote` (`json:"player_notes,omitempty"`, cap `64`: `{Tick, Seq, Text string <= 160 runes}`) on `PersonComponent`.
- **Commands (`internal/sim/`)**:
  - `toggle_star_chronicle` (`{seq}`): toggles bookmark on any personal chronicle entry (deterministic, zero RNG).
  - `add_journal_note` (`{text, seq}`): appends a UTF-8 rune-capped (`<= 160` runes) personal note at current tick.
- **Chronicle & Reflection Integration**:
  - `internal/chronicle` elevates starred beats into chapter highlights and weaves player notes into the corresponding chapter prose and `.md`/`.html`/`.json` biography exports.
  - `QueryLifeReflection` (`internal/sim/reflection_v2100.go`) adds an `UnfinishedThreads []string` section summarizing uncompleted Bucket List goals, un-echoed high-weight `MemoryAnchors`, or unachieved childhood dreams.
- **External AI Clipboard Prompt Export (100% Offline)**:
  - Add `BuildBiographyPrompt(lang)` returning a compact, structured plain-text summary + literary prompt that users can copy locally with one click in TUI/WebUI Biography Reader (`Copy Prompt for External AI`) without any built-in LLM API or subscription.

### D2. Cross-Life Hall of Fame Dashboard & Deterministic 4-Axis Life Compass SVG
- **Hall of Fame Aggregate (`internal/sim/hall_of_fame_summary.go`)**:
  - Compute local SQLite aggregate summary (`query.hall_of_fame_summary`): total archived lives, longest lifespan, peak net worth, distinct birth/lived countries, total generations played, most frequent career sector, and top outcome distribution.
  - Render as a compact KPI strip at the top of the Hall of Fame modal in both TUI and WebUI/Electron.
- **4-Axis Life Compass (`internal/sim/reflection_v2100.go` + `internal/webui/assets/js/render_viz.js`)**:
  - Deterministic offline 4-axis behavioral telemetry compass derived purely from real run state (no hidden RNG):
    1. **Rooted <-> Global** (migrations, countries visited, foreign languages, international assets)
    2. **Cautious <-> Bold** (entrepreneurship, equity/risky investments, leverage, career pivots)
    3. **Household <-> Ambition** (family/kin closeness, parenting involvement, elder care vs career rung/work hours)
    4. **Material <-> Civic/Creative** (net worth/luxury vs philanthropy, civic office, creative studio works, hobbies)
  - Render as a crisp 4-axis geometric SVG compass emblem on the Shareable End-of-Life Life Card (`.svg`/`.png`) and compact ASCII/Unicode quadrant indicator in TUI End Screen.

### D3. Controls, Accessibility & Wellbeing Polish
- **`Next Decision / Milestone »` Fast-Forward**:
  - Add deterministic `StepUntilBoundary(maxTicks)` (default cap `24` ticks) in `internal/sim` advancing `StepOneTick` cleanly until a `PendingInterrupt`, milestone birthday, major health/bereavement/job-loss event, death, or guardrail fires. Expose in TUI and WebUI topbar (`Next »`) — strictly deterministic, zero RNG drift.
- **WebUI/Electron Font Scale (`internal/config/config.go`, `internal/webui/`)**:
  - Add `FontScale int` (`90`, `100`, `115`, `130`; default `100`) to `config.yaml`, `session.set_prefs`, WebUI Settings modal, and root CSS variable `--font-scale` verified under Playwright zero-overlap & `axe-core`.
- **Local Name Blocklist (`internal/config/config.go`, `internal/statsdb/names.go`)**:
  - Add `BlockedNames []string` (`omitempty`, cap `64`) in `config.yaml` (passed non-serialized to `Engine` / name picker so deterministic seed rerolls skip case-insensitive blocked given/surnames without mutating save schemas).
- **Offline Support Resources (`internal/tui/help.go`, `internal/webui/`)**:
  - Add a static, offline, non-intrusive support-resources footer in the Help modal (`findahelpline.com`) with zero network calls.

### D4. Financial & Lifecycle Realism Additions
- **Reverse Mortgage for `65+` Homeowners (`internal/sim/commands_housing.go`, `internal/systems/housing/`)**:
  - Two-phase `open_reverse_mortgage` command for `AgeYears >= 65` owning unencumbered or low-LTV primary residence: pays monthly SFC-conserved tax-free equity draw from bank/household clearing pool up to `60%` equity cap, settled cleanly in the existing estate liquidation waterfall on sale or death.
- **Multi-Country Pro-Rata Pension Portability (`internal/domain/modern/pension.go`, `internal/systems/accounting/`)**:
  - Track `PensionContribByCountry map[string]int` (`omitempty`) on `PersonComponent` so characters who worked across 2+ countries receive proportional state pension entitlements upon retirement (converted via live FX, 100% SFC via origin `TreasuryID`).
- **Childhood Dream Profession (`internal/domain/modern/components.go`, `internal/systems/events/`)**:
  - Optional formative childhood aspiration (`ChildhoodDreamTrack string`, `omitempty`, set around age `6–10`) displayed on Character Dossier; achieving `Rung >= 3` in that track grants a one-shot fulfillment milestone + `MemoryAnchor`.
- **Custom Pet Naming & Vehicle Trade-In**:
  - Add `rename_pet` (`{pet_id, name}`) command (`<= 32` runes, UTF-8 safe) and automatic trade-in credit (`65%` depreciated value) when upgrading owned vehicles in `CompGarage` (`v2.12.0`).
- **Destination Legal Safety Notice in Visa Matrix (`internal/sim/queries_planners.go`, `internal/webui/`, `internal/tui/`)**:
  - Surface existing `IdentityFamilyLaw` legal-recognition / safety badges (`Same-sex union`, `Legal gender recognition`, `Public expression risk`) directly inside the 186-country Visa Matrix & Relocation Planner before moving.

---

## 3. `v2.14.0` (Wave E) — Bilateral Historical Memory, Cultural Depth & Adaptive Pathways

### E1. Bilateral Historical Memory & Evolving Geopolitical Scars (`BilateralHistory`)
- **Static Seed Table (`packs/modern-2026/world_earth.yaml` / `internal/domain/modern/bilateral_history_v2140.go`)**:
  - Define curated, empirically grounded bilateral & regional-bloc entries (`BilateralTieDef`) covering:
    - **Shared Linguistic / Institutional / Post-Colonial Blocs**: `post_soviet` (`rus` lingua franca, mutual networks, divergent EU/CIS trajectories), `ex_yugoslav` (`hbs` mutual intelligibility + bilateral diplomatic friction), `ibero_america` & `lusophone` (fast-track Spain/Portugal naturalization), `commonwealth`, `francophonie`, `nordic`, `eu_eea`, `gcc`, `asean`.
    - **Documented Diplomatic / Border Frictions**: pairs with verifiable real-world passport/visa restrictions, non-recognition, or elevated sanction risk (e.g., `ISR` <-> non-recognizing MENA states, `IND` <-> `PAK`, `ARM` <-> `AZE`, `PRK` <-> `KOR`/`USA`/`JPN`, `RUS` <-> sanctioned EU/Baltic corridors, `GRC`/`CYP` <-> `TUR`, `SRB` <-> `XKX`/`HRV`/`BIH`).
- **Dynamic Runtime Graph Memory (`internal/kernel/graph.go`, `internal/systems/macro/geopolitics.go`)**:
  - Add `RelHistoricalScar` (`Strength` in `[-1.0, +1.0]`, negative = friction, positive = affinity) seeded deterministically at bootstrap from `BilateralHistory` (scaled by `BirthEra`: `1960`/`1980` carry deeper Cold War/post-colonial ties; `2000`/`2026` reflect modern alignments).
  - **Living Generational Evolution**:
    - Active `RelSanctions` or border crises deposit a decaying negative `RelHistoricalScar` persisting `30–50` years into Generation 2+ and `Evolved World 2070+`.
    - Sustained `RelTradePact` and peaceful decades monotonically heal negative scars (`+0.02/yr`), letting simulated history genuinely reshape the world across dynasties.
- **Concrete Gameplay Consumers**:
  1. **Visa, Border & Asset Corridors (`internal/systems/migration`, `mobility_v140.go`)**: Hard diplomatic entry bans where verified in reality; elevated visa scrutiny and slower clearance for high-friction corridors; faster citizenship/work paths for positive-affinity blocs.
  2. ***Jus Sanguinis* / Ancestry Repatriation (`internal/domain/modern/heritage.go`, `mobility_v140.go`)**: Characters whose `[]HeritageShare` holds `>= 25%` (`2500 BPS`) ancestry matching a country with statutory repatriation/ancestry citizenship (`ISR`, `DEU`, `POL`, `HUN`, `ITA`, `IRL`, `ESP`, `PRT`, `ARM`, `GRC`) unlock a verifiable `VisaAncestryRepatriation` / accelerated naturalization pathway.
  3. **Security Clearance & Regulated Career Checks (`internal/systems/career/`)**: Defense, intelligence, and senior diplomatic roles apply realistic background-check wait times or dual-citizenship restrictions when holding passports from high-tension/sanctioned states.
  4. **Intergenerational Family & Social Reconciliation Storylets (`packs/modern-2026/storylets_v2140.yaml`)**: 12 bilingual 3-choice storylets triggered by cross-border marriages, relocations, or multi-heritage children across high-friction pairs (elder-generation skepticism, language/name choices, diaspora community bridges, and multi-decade reconciliation recording a `MemoryAnchor`). Automatically suppressed when `ContentFilter == "classroom"`.

### E2. Positive-Capability Neurodivergence & Adaptive Accessibility
- **State (`internal/domain/modern/neurodivergence_v2140.go`)**:
  - Optional congenital traits (`adhd`, `dyslexia`, `autism_spectrum`) sampled at WHO/CDC prevalence rates (`omitempty`), with country-dependent diagnosis probability (`SchoolSupport`, `AdultAssessment` command).
  - **Balanced Trade-Offs (Zero Pure Penalty)**:
    - `adhd`: `+3` `Aesthetic`/`Strategic` aptitude ceiling + creative/entrepreneurial breakthrough lift; `+3 BW` routine administrative friction (mitigable via coaching/medication/accommodations).
    - `dyslexia`: `+3` `Practical`/`Aesthetic` spatial-design aptitude lift; early schooling literacy support option (`CmdRequestSchoolSupport`).
    - `autism_spectrum`: `+4` `Analytical` deep-focus ceiling & STEM/research velocity lift; elevated social-circle bandwidth cost + workplace accommodation support.
  - Add adaptive/Para-sports competition branch inside `internal/systems/hobbies/` for mobility/sensory-impaired characters.

### E3. Top-20 Country Everyday Cultural Vignettes & Infrastructure Hooks
- **Everyday Local Culture Deck (`packs/modern-2026/storylets_v2140.yaml`)**:
  - 40 bilingual, non-stereotyping everyday cultural/seasonal vignettes gated by `RequireISO3s` across the 20 highest-birth/most-played countries (seasonal festivals, transit/market rhythms, local family rituals, civic milestones).
- **Infrastructure Mechanics (`internal/systems/household/`, `internal/systems/health/`)**:
  - Wire existing `CountryComponent.AccountOwnershipRate` into a lightweight unbanked-to-banked onboarding step (`open_bank_account` or automatic on formal payroll) in low-inclusion economies.
  - Wire city-level ambient air-quality (`PM2.5` proxy from World Bank/WHO Schema v3) and grid-outage frequency so existing store items (`solar_backup`, `air_purifier`) provide concrete health and remote-work productivity protection.

### E4. Deterministic Offline Cohort Peers, Kinship Guardianship & Marital Surnames
- **3 Offline Same-Tick Cohort Peers (`internal/domain/modern/cohort_peers_v2140.go`, `internal/sim/reflection_v2100.go`)**:
  - Deterministically generate 3 lightweight background contemporaries (`CohortPeerSummary`) born on the same tick across Low / Middle / High income countries (pure seed-derived struct, zero EntityStore bloat), surfacing 1-line comparative check-ins at Ages `18`, `35`, `60`, and End-of-Life Reflection.
- **Kinship Guardianship & Foster Care (`internal/systems/social/`, `internal/sim/commands_social.go`)**:
  - Allow adult players to assume guardianship of orphaned minor nieces/nephews/grandchildren (`accept_kinship_guardianship`), and route orphaned minor protagonists to living grandparents/aunts/uncles/adult siblings before institutional foster fallback.
- **Marital & Divorce Surname Choice (`internal/sim/commands_social.go`, `internal/sim/gender_labels.go`)**:
  - Extend wedding & divorce commands with explicit `SurnameChoice` (`keep`, `take_partner`, `hyphenate`, `revert_birth`), respecting `rumorph` Slavic feminine declension and `IdentityHistory`.

---

## 4. Verification & Release Contract (Per Wave)

Every wave (`v2.13.0`, `v2.14.0`) MUST pass before merging to `main`:
1. `make check` (`0` `golangci-lint` issues including `depguard` DAG rules, `TestDeterminism -count=5`, all 44+ packages meeting coverage thresholds).
2. `go test -race ./internal/sim -run TestGolden` verifying 100% backward compatibility with frozen `v1.0.0` & `v2.0.0` snapshots.
3. `go run ./tools/balance -mc -seeds 200 -strict` & `ArchOptimizerBot` wealth/burnout envelopes + `Ledger.VerifyConservation()` = `0` leaks.
4. `packs/l10n_ast_test.go` (`0` new hardcoded Cyrillic Go literals, `100%` EN/RU parity in `packs/modern-2026/locale/`).
5. Headless Playwright Chromium E2E (`workstation.spec.mjs` + `promo_site.spec.mjs`) with zero fluid overlaps across 5 viewports and zero `axe-core` critical/serious violations across all 6 WCAG themes + visual inspection of fresh TUI/WebUI PNGs.
6. CI-first two-step forward-only release tagging (`git push origin main` -> wait `CI (main)` `success` -> `./scripts/tag_release.sh vX.Y.Z --push`).
