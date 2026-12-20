# Birthseed

A deterministic, offline, pure-Go economic and life simulation kernel (`v1.6.0`, `SimVersion = "1.6.0"`) with a bilingual (`en`/`ru`), mouse-enabled Bubble Tea TUI, Age-0-to-Succession lifecycle, curated scenarios, decision planners, and branching SQLite timelines.

Portal & Downloads: [https://dolfbarr.github.io/birthseed/](https://dolfbarr.github.io/birthseed/) · Hosted Privacy Policy: [https://dolfbarr.github.io/birthseed/privacy.html](https://dolfbarr.github.io/birthseed/privacy.html)

## Architecture & Documentation

- [Implementation Plan (Historical v0.1a Bootstrap)](docs/architecture/IMPLEMENTATION_PLAN.md)
- [Multi-Version Roadmap (v0.4.0 – v1.0.0)](docs/architecture/ROADMAP.md)
- [Pre-v1.0.0 Stabilization & Expansion Spec (`v0.19.4` – `v0.21.4`)](docs/design/PRE_V100_STABILIZATION_AND_EXPANSION_SPEC.md)
- [Empirical Probability Calibration](docs/engineering/PROBABILITY_CALIBRATION.md)
- [Storylets & Life Events Catalog](docs/design/EVENTS_CATALOG.md)
- [WorldData Schema v3 ETL Spec](docs/design/WORLDDATA_V3_ETL_SPEC.md)
- [Whole-Character Autopilot Spec](docs/design/AUTOPILOT_SPEC.md)
- [Russian Morphology & Book Chronicle Spec (Archival v0.6–v0.18.1)](docs/design/RU_GRAMMAR_AND_CHRONICLE_SPEC.md)
- [v0.5–v0.6 Deep Spec: Hidden RPG Soft Caps, Birth Aptitudes, Education & Careers](docs/architecture/V04_CHARACTER_GENETICS_EDUCATION_EVENTS_PLAN.md)
- [Visual & TUI Design Guidelines (incl. Nerd Fonts)](docs/design/VISUAL_GUIDELINES.md)
- [Character Decisions Graph & Command Matrix](docs/design/CHARACTER_DECISIONS_GRAPH.md)
- [Balance Curves & Ceilings (Live-Generated Charts)](docs/design/BALANCE_CURVES_AND_CEILINGS.md)
- [6-Agent Review Report](docs/architecture/REVIEW_REPORT.md)
- [ADR-0001: Universal Kernel & Determinism](docs/architecture/ADR-0001-universal-kernel.md)
- [ADR-0002: Storage, i18n & Wire Contracts](docs/architecture/ADR-0002-storage-i18n-wire.md)
- [ADR-0003: Architecture Hardening Waves (`v1.0.7`, `v1.0.8` & Pre-`v2.0.0`)](docs/architecture/ADR-0003-architecture-hardening-waves.md)
- [Tech Stack & Dependency Policy](docs/engineering/TECH_STACK.md)
- [Git & GitHub Workflow](docs/engineering/GIT_AND_GH_WORKFLOW.md)
- [CI/CD & Code Quality Gates](docs/engineering/CICD_AND_QUALITY_GATES.md)
- [Statistical Data Sources & Licensing](docs/engineering/DATA_SOURCES.md)
- [Playthrough Reports](docs/playthroughs/README.md)

## Quick Commands

```bash
make build       # compile native standalone binary to bin/birthseed
make build-all   # cross-compile release binaries to dist/ (linux/darwin/windows)
make run         # build and launch interactive bilingual TUI (supports --currency, --units, --export-bio)
make playtest    # launch isolated local playtest profile
make check       # format check, vet, golangci-lint (incl. DAG depguard), race tests, coverage gate
make vulncheck   # scan Go module dependencies against the Go vulnerability database
make test        # go test -race ./...
make cover       # per-package statement coverage enforcement
make soak        # 100-year multi-seed economic & active-bot soak tests
make bench       # 100-region / 1,000-actor / 10,000-modifier SQLite benchmark
make playthrough # scripted 12-scenario multi-year playthrough QA suite
make shots       # headless real-app TUI PNG screenshots (en/ru x viewports)
make balance     # regenerate Mermaid balance charts & ceilings from live pack data
make balance-strict # strict balance validation across career/economy ceilings
make calibrate-ci   # 10,000-seed empirical calibration CI gate
make ingest      # build and verify offline worlddata.sqlite Schema v3 database
```

Run `./bin/birthseed --licenses` (or `--notices`) anytime to display the bundled EULA, repository license, Apache-2.0 `NOTICE`, third-party Go & clean-room open-data attributions, and offline privacy contract.

## Fiction & Non-Advice Disclaimer

Birthseed is a stylized, procedural work of interactive fiction built for entertainment and systems exploration. All characters, multinational employers (`mncs.yaml`), career progressions, market curves, geopolitical indicators, and life outcomes are simulated abstractions and **do not constitute medical, psychological, financial, investment, legal, or tax advice**, nor do they reflect real-world organizations or sovereign policy endorsements.

## Privacy & License

Birthseed is **100% offline** with zero telemetry, zero analytics, and zero network requests at runtime; see [`PRIVACY.md`](PRIVACY.md) or the hosted [Privacy Policy](https://dolfbarr.github.io/birthseed/privacy.html) for exact XDG file storage and cloud-sync exclusion rules.

Copyright (c) 2026 Dolf Barr. All rights reserved.

Birthseed is **source-available** software distributed under [`EULA.txt`](EULA.txt) (summarized in [`LICENSE`](LICENSE)):
- You may inspect, modify, and compile the source code for **personal, non-commercial use** (subject to the Non-Restriction Carve-Out for unmodified underlying open-source and open-data components).
- You may **not** redistribute compiled binaries or commercially exploit derivative builds without a separate written agreement from the Licensor.
- Third-party open-source dependencies (`MIT`, `BSD-3-Clause`, `Apache-2.0`) and clean-room open-data dataset attributions (`CC BY 4.0`, `CC BY 3.0 IGO`, Public Domain) are documented in [`NOTICE`](NOTICE) and [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
