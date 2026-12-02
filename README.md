# Worldline

A deterministic, offline, pure-Go economic and life simulation kernel with a bilingual (`en`/`ru`) Bubble Tea TUI and branching SQLite timelines.

## Architecture & Documentation

- [Implementation Plan](docs/architecture/IMPLEMENTATION_PLAN.md)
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
make check       # format check, vet, golangci-lint (incl. DAG depguard), race tests, coverage gate
make test        # go test -race ./...
make cover       # per-package statement coverage enforcement
make soak        # 100-year multi-seed economic & active-bot soak tests
make bench       # 100-region / 1,000-actor / 10,000-modifier SQLite benchmark
make playthrough # scripted multi-year playthrough QA suite
make shots       # headless real-app TUI PNG screenshots (en/ru x viewports)
```
