# Worldline

A deterministic, offline, pure-Go economic and life simulation kernel with a bilingual (`en`/`ru`), mouse-enabled Bubble Tea TUI, Age-0-to-Succession lifecycle, and branching SQLite timelines.

## Architecture & Documentation

- [Implementation Plan](docs/architecture/IMPLEMENTATION_PLAN.md)
- [Multi-Version Roadmap (v0.4 – v0.9+)](docs/architecture/ROADMAP.md)
- [v0.5–v0.6 Deep Spec: Hidden RPG Soft Caps, Birth Aptitudes, Education & Careers](docs/architecture/V04_CHARACTER_GENETICS_EDUCATION_EVENTS_PLAN.md)
- [Visual & TUI Design Guidelines (incl. Nerd Fonts)](docs/design/VISUAL_GUIDELINES.md)
- [Character Decisions Graph & Command Matrix](docs/design/CHARACTER_DECISIONS_GRAPH.md)
- [Balance Curves & Ceilings (Live-Generated Charts)](docs/design/BALANCE_CURVES_AND_CEILINGS.md)
- [6-Agent Review Report](docs/architecture/REVIEW_REPORT.md)
- [ADR-0001: Universal Kernel & Determinism](docs/architecture/ADR-0001-universal-kernel.md)
- [ADR-0002: Storage, i18n & Wire Contracts](docs/architecture/ADR-0002-storage-i18n-wire.md)
- [Tech Stack & Dependency Policy](docs/engineering/TECH_STACK.md)
- [Git & GitHub Workflow](docs/engineering/GIT_AND_GH_WORKFLOW.md)
- [CI/CD & Code Quality Gates](docs/engineering/CICD_AND_QUALITY_GATES.md)
- [Statistical Data Sources & Licensing](docs/engineering/DATA_SOURCES.md)
- [Playthrough Reports](docs/playthroughs/README.md)

## Quick Commands

```bash
make build       # compile native standalone binary to bin/worldline
make build-all   # cross-compile release binaries to dist/ (linux/darwin/windows)
make run         # build and launch interactive bilingual TUI
make check       # format check, vet, golangci-lint (incl. DAG depguard), race tests, coverage gate
make test        # go test -race ./...
make cover       # per-package statement coverage enforcement
make soak        # 100-year multi-seed economic & active-bot soak tests
make bench       # 100-region / 1,000-actor / 10,000-modifier SQLite benchmark
make playthrough # scripted 6-scenario multi-year playthrough QA suite
make shots       # headless real-app TUI PNG screenshots (en/ru x viewports)
make balance     # regenerate Mermaid balance charts & ceilings from live pack data
```
