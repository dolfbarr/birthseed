# Birthseed

[![CI](https://github.com/dolfbarr/birthseed/actions/workflows/ci.yml/badge.svg)](https://github.com/dolfbarr/birthseed/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/dolfbarr/birthseed?label=release)](https://github.com/dolfbarr/birthseed/releases/latest)
[![Pages](https://img.shields.io/badge/portal-dolfbarr.github.io%2Fbirthseed-38bdf8)](https://dolfbarr.github.io/birthseed/)
[![Go](https://img.shields.io/badge/Go-1.27%2B%20%7C%20CGO__ENABLED%3D0-00ADD8)](go.mod)
[![License](https://img.shields.io/badge/license-Source--Available%20%2B%20MIT%20SDK-slate)](EULA.txt)

A deterministic, offline, pure-Go economic and life simulation platform (`v4.8.1`) spanning **186 countries**, **1,116 cities**, **240+ careers**, double-entry **Stock-Flow-Consistent (SFC)** monthly accounting, Age-0-to-Dynasty succession, curated scenarios, decision planners, and branching SQLite timelines — playable via a native **Electron Desktop Workstation**, an embedded **Desktop Companion GUI** (`--web`), and a bilingual (`en`/`ru`) **Bubble Tea TUI**, plus a headless **JSON-RPC 2.0 / WebSocket / Stdio** server (`--serve`) and **Mod Pack SDK** (`--pack-dir`).

<p align="center">
  <img src="site/assets/shots/desktop_obsidian_en.png" alt="Birthseed Desktop Companion GUI (1440x900 Obsidian Dark)" width="49%">
  <img src="site/assets/shots/desk_en.png" alt="Birthseed Terminal TUI (120x36 Obsidian Dark)" width="49%">
</p>

Portal & Downloads: [https://dolfbarr.github.io/birthseed/](https://dolfbarr.github.io/birthseed/) · Hosted Privacy Policy: [https://dolfbarr.github.io/birthseed/privacy.html](https://dolfbarr.github.io/birthseed/privacy.html) · [Changelog](CHANGELOG.md)

---

## Quick Start (3 Launch Modes)

Download pre-built static binaries (`linux`/`darwin`/`windows` × `amd64`/`arm64`) with `SHA256SUMS.txt`, keyless Cosign signatures, and CycloneDX SBOM from [GitHub Releases](https://github.com/dolfbarr/birthseed/releases/latest) or build from source (`go build ./cmd/birthseed`):

```bash
# 1. Interactive Terminal TUI (mouse-enabled, EN/RU, Obsidian/Light/Okabe-Ito)
./birthseed --lang en --theme dark

# 2. Embedded Desktop Companion GUI (opens local loopback 127.0.0.1:7777 workstation)
./birthseed --web

# 3. Headless JSON-RPC 2.0 Server (WebSocket, HTTP, or zero-contamination NDJSON Stdio)
./birthseed --serve stdio
./birthseed --serve ws --listen 127.0.0.1:7777
```

Verify downloaded release archives:

```bash
sha256sum -c SHA256SUMS.txt --ignore-missing
cosign verify-blob --bundle SHA256SUMS.txt.sigstore.json \
  --certificate-identity-regexp 'https://github.com/dolfbarr/birthseed/' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' \
  SHA256SUMS.txt
```

---

## Mod Pack SDK & Multi-Era Platform (`v2.0+`)

Birthseed supports sandboxed (`os.OpenRoot`) external data, translation, and multi-era total-conversion packs plus typed wire clients:

- **Guide:** [Mod Pack SDK Guide](docs/modding/PACK_SDK_GUIDE.md)
- **Starter Packs:** [`examples/packs/mod-starter`](examples/packs/mod-starter), [`examples/packs/locale-de-starter`](examples/packs/locale-de-starter), [`examples/packs/scifi-sol-starter`](examples/packs/scifi-sol-starter)
- **TypeScript Wire & Error Definitions (MIT):** [`sdk/ts/birthseed-wire.d.ts`](sdk/ts/birthseed-wire.d.ts) · [`sdk/ts/birthseed-errors.ts`](sdk/ts/birthseed-errors.ts)

```bash
./birthseed packcheck --json examples/packs/mod-starter
./birthseed --pack-dir ./examples/packs --packs scifi-sol-starter --headless-sim=24
```

---

## Key Capabilities

- **Global 186-Country / 1,116-City Simulation:** Macro shocks, FX/redenomination conservation, inflation, sovereign bonds, 4 business archetypes + M&A/IPO + 2/20 Family Office, real estate/HELOC/SBLOC, regulated Medicine/Surgery/Law, organized crime/syndicates, civic elections, secrets/espionage, and 6-channel natural disasters.
- **Full Lifecycle & Dynasty Saga:** Latent predispositions, schooling & 19 university faculties, romance/family/fertility/custody/parenting, aging-parent care, wills & 186-country forced heirship, 4-axis behavioral typology & botanical emblems, multi-generation succession, and bilingual EN/RU morphologically inflected Literary Life Books.
- **Editorial-Analytics Desktop Workstation & Focused Companion TUI (`v4.8.1`):** Single unified 48px Topbar, Editorial Main Menu & Save/Load Manager (`F9`), `Ctrl+K` typed schema-driven Action Command Palette, 5-tab Vitals Inspector (`W`), fixed Settings (`F2`), Stitch Business Command Center, SVG Cashflow Sankey, Natural Earth 110m 186-country Unified World Atlas, Interactive SVG Family Tree & Person Dossier, Graded Chronicle, 100% strict TypeScript WebUI (`internal/webui/src/**/*.ts`, dual-pass Vite 8 -> `internal/webui/assets/js/`, `ADR-0006`) styled with utility-first Tailwind CSS v4 (`design/tailwind.input.css`, `ADR-0007`), paired with split Go query/action handlers (`internal/server/queries_actions*.go`) and a Focused Companion Bubble Tea TUI governed by [`ADR-0010`](docs/architecture/ADR-0010-v5x-tui-parity-and-desktop-allowlist-policy.md).
- **Security, Determinism & Verification (`v4.8.1` Hardening):** Bit-exact PCG determinism (`-count=5`), closed P0 economy exploits, sandboxed `os.OpenRoot` packs, strict WebSocket origin/CSP validation, Electron loopback-only CSP + ephemeral 256-bit bearer auth + `onSidecarStatus`/`onMaximizedChange` shell wiring + canceled-export toast guards, WCAG AA/AAA themes (`check_design_system.mjs` + `check_css_magic_values.mjs` zero-violation gates), 100% Storybook component coverage gate (`check_storybook_coverage.mjs`), 5-gate EN/RU localization ratchet, uniform `>= 90.0%` per-package Go statement coverage, and independent `>= 90%` WebUI + Electron V8 line coverage with live Chromium & Electron Playwright E2E suites.

---

## Developer Commands

```bash
make build          # compile native CGO_ENABLED=0 binary to bin/birthseed
make build-all      # cross-compile all 6 release targets to dist/
make build-webui    # compile strict TypeScript WebUI sources (internal/webui/src/) via Vite 8
make build-css      # compile Tailwind CSS v4 stylesheets for WebUI & promo site
make run            # launch interactive bilingual TUI
make test-fast      # fast short race test loop (<30s)
make check          # fmt, vet, golangci-lint (incl. DAG depguard), determinism & >=90% Go coverage
make verify         # full quality gate (check + TS/deadcode/dupl/deps/wiregen/i18n/ast-grep/CSS/site/Storybook)
make storybook      # launch Storybook 11 component catalog dev server (:6006)
make vulncheck      # scan dependencies with govulncheck
make soak           # 100-year multi-seed economic & active-bot soak tests
make bench          # SimLOD & 100-region SQLite scale benchmarks
make playthrough    # scripted 19-scenario multi-year playthrough QA suite
make shots          # headless real-app TUI PNG screenshots (en/ru x viewports)
make balance-strict # strict balance ceiling & Monte Carlo verification
make calibrate-ci   # 10,000-seed empirical calibration CI gate
```

Run `./bin/birthseed --licenses` anytime to display the bundled EULA, repository license, Apache-2.0 `NOTICE`, third-party Go & clean-room open-data attributions, and offline privacy contract.

---

## Documentation Index

- **[Master Documentation Hub (`docs/INDEX.md`)](docs/INDEX.md)** — unified index separating active canonical docs from historical snapshots
- [Multi-Version Roadmap (`v0.4.0` – `v5.9.0+`)](docs/architecture/ROADMAP.md) · [Changelog](CHANGELOG.md)
- [Global Life-Simulation Research Archive (`00`–`28` + `65`-dataset commercial manifest)](docs/research/global_life_simulation/README.md)
- [Design Specifications & Audit Index](docs/design/INDEX.md) · [Design System (`design/DESIGN.md`)](design/DESIGN.md)
- [ADRs](docs/INDEX.md#2-architecture--decisions-docsarchitecture): [ADR-0001 Kernel](docs/architecture/ADR-0001-universal-kernel.md) · [ADR-0002 Storage/i18n/Wire](docs/architecture/ADR-0002-storage-i18n-wire.md) · [ADR-0003 Hardening](docs/architecture/ADR-0003-architecture-hardening-waves.md) · [ADR-0005 UX/ast-grep](docs/architecture/ADR-0005-ux-contracts-and-ast-grep.md) · [ADR-0006 Strict TS/Vite 8](docs/architecture/ADR-0006-typescript-migration-vite-deadcode-duplication.md) · [ADR-0007 Tailwind v4](docs/architecture/ADR-0007-utility-first-tailwind-migration.md) · [ADR-0008 Structural Bias](docs/architecture/ADR-0008-structural-discrimination-and-legal-recourse.md) · [ADR-0009 Schema v4 & Ingest](docs/architecture/ADR-0009-incremental-worlddata-v4-and-ingest-hardening.md) · [ADR-0010 Companion TUI Policy](docs/architecture/ADR-0010-v5x-tui-parity-and-desktop-allowlist-policy.md)
- [Engineering Guides](docs/INDEX.md#3-engineering-guides--operations-docsengineering--design): [Local Setup](docs/engineering/LOCAL_SETUP.md) · [Release & Playtest Runbook](docs/engineering/RELEASE_AND_PLAYTEST_RUNBOOK.md) · [Tech Stack](docs/engineering/TECH_STACK.md) · [Git & GitHub Workflow](docs/engineering/GIT_AND_GH_WORKFLOW.md) · [CI/CD & Quality Gates](docs/engineering/CICD_AND_QUALITY_GATES.md) · [Empirical Calibration](docs/engineering/PROBABILITY_CALIBRATION.md) · [Data Sources](docs/engineering/DATA_SOURCES.md) · [Mutation Baseline](docs/engineering/MUTATION_TESTING_BASELINE.md)
- [Playthrough Reports](docs/playthroughs/README.md) · [Mod Pack SDK Guide](docs/modding/PACK_SDK_GUIDE.md) · [Contributing](CONTRIBUTING.md) · [Security Policy](SECURITY.md)

---

## Fiction & Non-Advice Disclaimer

Birthseed is a stylized, procedural work of interactive fiction built for entertainment and systems exploration. All characters, multinational employers (`mncs.yaml`), career progressions, market curves, geopolitical indicators, and life outcomes are simulated abstractions and **do not constitute medical, psychological, financial, investment, legal, or tax advice**, nor do they reflect real-world organizations or sovereign policy endorsements.

## Privacy & License

Birthseed makes **zero outbound network requests** and collects **zero telemetry**; opt-in `--web`/`--serve` binds strictly to `127.0.0.1` loopback by default. See [`PRIVACY.md`](PRIVACY.md) or the hosted [Privacy Policy](https://dolfbarr.github.io/birthseed/privacy.html).

Copyright (c) 2026 Dolf Barr. All rights reserved.

Birthseed is **source-available** software distributed under [`EULA.txt`](EULA.txt) (summarized in [`LICENSE`](LICENSE)):
- Personal, non-commercial source inspection, modification, and compilation are permitted.
- **Community Mod & Wire Client Carve-Out (`EULA.txt §1(e)`):** Creators retain ownership of original external mod/locale/scenario packs and third-party thin clients targeting MIT-licensed [`sdk/ts/birthseed-wire.d.ts`](sdk/ts/birthseed-wire.d.ts) and may freely distribute them for non-commercial community use.
- Redistribution of compiled binaries or commercial exploitation requires a separate written agreement from the Licensor.
- Third-party Go modules and clean-room open-data attributions are documented in [`NOTICE`](NOTICE) and [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
