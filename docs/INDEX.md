# Birthseed Documentation Hub

- **Status:** Canonical Entry Point
- **Baseline:** `v4.8.1` (`SimVersion = "4.8.1"`)
- **Automated Guard:** `node scripts/check_docs_sync.mjs`

Single entry point for Birthseed's architecture, engineering guides, active `v5.x` design specifications, modding SDK, playthrough telemetry, and empirical research archive. Active canonical documents are separated from historical and superseded snapshots.

---

## 1. Root Repository & Governance Documents (Active / Canonical)

| Document | Purpose |
| :--- | :--- |
| [README.md](../README.md) | Project overview, quick-start launch modes, capabilities, developer commands, and license summary |
| [CHANGELOG.md](../CHANGELOG.md) | Versioned release history (`[Unreleased]` through `v4.8.1`) |
| [AGENTS.md](../AGENTS.md) | Repository engineering rules: 13-layer package DAG, determinism, coverage, `ADR-0010` TUI policy, Stitch/Storybook & testing integrity |
| [CONTRIBUTING.md](../CONTRIBUTING.md) | Contribution paths (community packs vs. core PRs) and PR checklist |
| [SECURITY.md](../SECURITY.md) | Supported versions (`v4.8.x` forward-only), vulnerability disclosure, and runtime/supply-chain security boundaries |
| [PRIVACY.md](../PRIVACY.md) | Zero-telemetry offline contract, XDG `0600`/`0750` paths, loopback binding, and Btrfs `FS_NOCOW_FL` |
| [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md) | Third-party Go dependencies and clean-room open-data attributions |
| [CODE_OF_CONDUCT.md](../CODE_OF_CONDUCT.md) | Community Contributor Covenant |

---

## 2. Architecture & Decisions (`docs/architecture/`)

### Active Roadmap & ADRs

| Document | Status | Scope |
| :--- | :--- | :--- |
| [ROADMAP.md](./architecture/ROADMAP.md) | Active Master Plan | `v0.4.0`–`v4.8.1` shipped history and `v5.0.0`–`v5.9.0+` expansion program |
| [ADR-0001-universal-kernel.md](./architecture/ADR-0001-universal-kernel.md) | Accepted (Immutable) | Universal kernel, 128-bit SFC ledger, deterministic PRNG, two-phase commands |
| [ADR-0002-storage-i18n-wire.md](./architecture/ADR-0002-storage-i18n-wire.md) | Accepted (Immutable) | Pure-Go SQLite WAL storage, language-agnostic `TextRef`, wire DTO invariants |
| [ADR-0003-architecture-hardening-waves.md](./architecture/ADR-0003-architecture-hardening-waves.md) | Implemented | `v1.0.7`–`v1.0.9` hardening (`depguard`, `SimClient`, YAML SSOT, l10n ratchet) |
| [ADR-0005-ux-contracts-and-ast-grep.md](./architecture/ADR-0005-ux-contracts-and-ast-grep.md) | Accepted (`v4.3.0`) | Shortcuts registry, i18n parity, exhaustive TS error catalog, `ast-grep` structural rules |
| [ADR-0006-typescript-migration-vite-deadcode-duplication.md](./architecture/ADR-0006-typescript-migration-vite-deadcode-duplication.md) | Accepted (`v4.4.0`) | Strict TypeScript (`internal/webui/src/`), dual-pass Vite 8, `knip`, `jscpd`, `depcruise` |
| [ADR-0007-utility-first-tailwind-migration.md](./architecture/ADR-0007-utility-first-tailwind-migration.md) | Accepted (`v4.6.0`) | Utility-first Tailwind CSS v4 (`<= 250 LOC` input ceiling), `tw_classes.ts`, `stylelint` |
| [ADR-0008-structural-discrimination-and-legal-recourse.md](./architecture/ADR-0008-structural-discrimination-and-legal-recourse.md) | Accepted (`v5.0.0`) | 6-axis structural bias and legal recourse contract |
| [ADR-0009-incremental-worlddata-v4-and-ingest-hardening.md](./architecture/ADR-0009-incremental-worlddata-v4-and-ingest-hardening.md) | Accepted (`v5.0.0`–`v5.6.0`) | Incremental `worlddata.sqlite` Schema v4 (12 tables), sharded packs, 4-trap ingest remediation |
| [ADR-0010-v5x-tui-parity-and-desktop-allowlist-policy.md](./architecture/ADR-0010-v5x-tui-parity-and-desktop-allowlist-policy.md) | Accepted (`v5.0.0`–`v5.9.0`) | Focused Companion TUI & machine-checked `DesktopOnlyCommands` allowlist |

*(Note: historical `ADR-0004` proposal concepts were implemented across `v4.0.0`–`v4.7.0` and superseded by `ADR-0005`–`ADR-0007`.)*

---

## 3. Engineering Guides & Operations (`docs/engineering/` & `design/`)

### Active Engineering Guides

| Document | Scope |
| :--- | :--- |
| [LOCAL_SETUP.md](./engineering/LOCAL_SETUP.md) | Contributor environment setup (`mise`, Go 1.27, pnpm/npm workspaces, Vite/Tailwind/Storybook, Playwright/Electron Linux deps, `.worktrees/`) |
| [RELEASE_AND_PLAYTEST_RUNBOOK.md](./engineering/RELEASE_AND_PLAYTEST_RUNBOOK.md) | End-to-end release checklist, version sync, `make verify`, desktop packaging, `site/` sync, playtest & CI-first tagging |
| [TECH_STACK.md](./engineering/TECH_STACK.md) | Runtime stack, strict TS + Vite 8 + Tailwind v4 + Storybook 11 + Go/JS QA toolchain |
| [CICD_AND_QUALITY_GATES.md](./engineering/CICD_AND_QUALITY_GATES.md) | `make check`, `make verify`, uniform `>= 90.0%` Go & `>= 90%` V8 JS/TS coverage floors, GitHub Actions & supply chain |
| [GIT_AND_GH_WORKFLOW.md](./engineering/GIT_AND_GH_WORKFLOW.md) | Worktree isolation, Conventional Commits, PR checks (`verify.yml`), CI-first tagging |
| [DATA_SOURCES.md](./engineering/DATA_SOURCES.md) | Authoritative commercial-safe open-data sources, `65`-dataset manifest & `ADR-0009` Schema v4 mapping |
| [PROBABILITY_CALIBRATION.md](./engineering/PROBABILITY_CALIBRATION.md) | Empirical probability calibration methodology and gameplay-calibrated deviations |
| [MUTATION_TESTING_BASELINE.md](./engineering/MUTATION_TESTING_BASELINE.md) | Verified Go (`tools/muttest`) & WebUI JS (`Stryker`) mutation baseline and diff-scoped zero-survivor policy |
| [design/DESIGN.md](../design/DESIGN.md) | Editorial-Analytics design system tokens, typography, and theme contract (implemented via Tailwind v4 per `ADR-0007`) |

---

## 4. Design Specifications (`docs/design/`), Modding & Playthroughs

| Document | Scope |
| :--- | :--- |
| [Design Specifications & Audit Index](./design/INDEX.md) | Full catalog of all design specifications, active `v5.x` specs, shipped specs, and historical audits |
| [BALANCE_CURVES_AND_CEILINGS.md](./design/BALANCE_CURVES_AND_CEILINGS.md) | Auto-generated (`make balance`) live career, item, storylet, and economy curves |
| [V2250_LIVING_CIRCLES_HOSTING_DREAM_VENTURES_SPEC.md](./design/V2250_LIVING_CIRCLES_HOSTING_DREAM_VENTURES_SPEC.md) | Active `v5.5.0` spec: Living Circles, intentional hosting, boutique passion ventures & moonshots |
| [V2260_DEEP_COMPUTATIONAL_ENGINE_AND_GLOBAL_DATA_SPEC.md](./design/V2260_DEEP_COMPUTATIONAL_ENGINE_AND_GLOBAL_DATA_SPEC.md) | Active `v5.6.0` spec: 100-year living-world dynamical math & `ADR-0009` Schema v4 global data |
| [V2270_ALMANAC_OPEN_DATA_ENCYCLOPEDIA_SPEC.md](./design/V2270_ALMANAC_OPEN_DATA_ENCYCLOPEDIA_SPEC.md) | Active `v5.7.0` spec: Birthseed Almanac interactive open-data & formula encyclopedia (strict TS + Tailwind v4) |
| [V2220_PROCEDURAL_AUDIO_AND_GLOBAL_LOCALES_SPEC.md](./design/V2220_PROCEDURAL_AUDIO_AND_GLOBAL_LOCALES_SPEC.md) | Active `UP-02` (WebAudio) & `v5.8.0`–`v5.8.1` (staged global locales) spec |
| [Mod Pack SDK Guide](./modding/PACK_SDK_GUIDE.md) | Sandboxed (`os.OpenRoot`) `mod`/`locale`/`scenario` pack authoring, `v2.4` features, `packcheck`, and starter templates |
| [Playthrough Reports README](./playthroughs/README.md) · [Latest Report](./playthroughs/latest.md) | Automated 19-scenario multi-year playthrough QA suite and archived milestone reports |

---

## 5. Global Life-Simulation Research Archive (`docs/research/global_life_simulation/`)

| Document | Scope |
| :--- | :--- |
| [Research Archive README](./research/global_life_simulation/README.md) | Complete index of all `29` numbered research documents (`00`–`28`) and roadmap reconciliation |
| [datasets_manifest.yaml](./research/global_life_simulation/datasets_manifest.yaml) | Machine-readable catalog of `65` verified `GREEN`/`GREEN-ATTR` commercial-safe open datasets |
| [00_master_life_scenarios_catalog.md](./research/global_life_simulation/00_master_life_scenarios_catalog.md) | 208 cross-country, cross-gender life scenarios (`SC-001`–`SC-208`) across 16 patterns |
| [05_commercial_open_datasets_catalog.md](./research/global_life_simulation/05_commercial_open_datasets_catalog.md) | Commercial-readiness legal audit of 109 datasets (allowlist vs. `RED` license traps) |
| [10_missing_mechanics_implementation_blueprint.md](./research/global_life_simulation/10_missing_mechanics_implementation_blueprint.md) | DAG-compliant mechanic blueprint driving `v5.0.0`–`v5.4.1` (`285/286` Full coverage target) |
| [26_dynamic_simulation_math_coupling_and_data_gap_synthesis.md](./research/global_life_simulation/26_dynamic_simulation_math_coupling_and_data_gap_synthesis.md) | 12 multidimensional Schema v4 tables, 10 feedback loops, and deterministic numerical architecture |
| [27_executive_master_synthesis.md](./research/global_life_simulation/27_executive_master_synthesis.md) | Release-agnostic synthesis of pillars `00`–`26` and top structural findings |
| [28_commercial_datasets_integration_and_replacement_guide.md](./research/global_life_simulation/28_commercial_datasets_integration_and_replacement_guide.md) | 1:1 `RED`/`YELLOW` -> `GREEN` replacement guide, 7 automated ingest filters, and Schema v4 ETL blueprint |

---

## 6. Historical & Superseded Snapshots (Read-Only Reference)

These documents preserve point-in-time decisions, pre-GA milestones, and remediated audits. Do not treat them as active engineering policy:

- **Architecture (Pre-GA Historical):** [IMPLEMENTATION_PLAN.md](./architecture/IMPLEMENTATION_PLAN.md) (`v0.1a`/`v0.1b`), [REVIEW_REPORT.md](./architecture/REVIEW_REPORT.md) (pre-Commit-1), [V04_CHARACTER_GENETICS_EDUCATION_EVENTS_PLAN.md](./architecture/V04_CHARACTER_GENETICS_EDUCATION_EVENTS_PLAN.md) (`v0.5`–`v0.6`).
- **Engineering (Remediated / Superseded Audits):** [V320_ADVERSARIAL_QA_MASTER_AUDIT.md](./engineering/V320_ADVERSARIAL_QA_MASTER_AUDIT.md) (remediated in `v3.2.2`–`v4.8.0`), [V320_DESKTOP_UI_UX_RESEARCH.md](./engineering/V320_DESKTOP_UI_UX_RESEARCH.md) (remediated in `v4.6.0`–`v4.7.0`), [V320_TUI_UI_UX_RESEARCH.md](./engineering/V320_TUI_UI_UX_RESEARCH.md) (remediated in `v3.2.2`–`v4.7.0`), [V2231_PLAYTEST_UX_AND_PARITY_SPEC.md](./engineering/V2231_PLAYTEST_UX_AND_PARITY_SPEC.md) (shipped `v2.23.1`), [TUI_DESKTOP_PARITY_AND_PLAYTEST_MASTER_LOG.md](./engineering/TUI_DESKTOP_PARITY_AND_PLAYTEST_MASTER_LOG.md) (superseded by `v2.23.2`–`v4.8.0` & `ADR-0010`).
- **Design (Superseded Design-System Snapshots):** [STITCH_DESIGN_SYSTEM_LOCK.md](./design/STITCH_DESIGN_SYSTEM_LOCK.md) (superseded by `ADR-0006` & `ADR-0007`), plus shipped `v0.8`–`v2.23` specs cataloged in [docs/design/INDEX.md](./design/INDEX.md).
- **Playthrough Archives:** Historical milestone runs (`v0.1a`–`v1.0.0`) linked from [docs/playthroughs/README.md](./playthroughs/README.md).
