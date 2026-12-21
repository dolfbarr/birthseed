# Contributing to Birthseed

Thank you for your interest in Birthseed.

## Contribution Paths

1. **Community Mod, Locale & Scenario Packs (Recommended for Content/Translations):**
   - Author external packs using the [Mod Pack SDK Guide](docs/modding/PACK_SDK_GUIDE.md) and starter templates under `examples/packs/`.
   - Validate packs locally with `./bin/birthseed packcheck <dir> --json`.
   - Per [EULA.txt](EULA.txt) Section 1(e), you retain ownership of original external packs and third-party wire clients (`sdk/ts/birthseed-wire.d.ts`, MIT) and may distribute them freely for non-commercial community use.
2. **Core Engine, TUI, WebUI, Packs & Documentation PRs:**
   - Read [AGENTS.md](AGENTS.md) for strict acyclic package DAG boundaries (`golangci-lint` `depguard`), determinism invariants (zero unsorted map iteration, zero global `math/rand`, 128-bit ledger conservation, two-phase `Plan`/`Execute`), and per-package coverage floors.
   - Read [Git & GitHub Workflow](docs/engineering/GIT_AND_GH_WORKFLOW.md) and [CI/CD & Quality Gates](docs/engineering/CICD_AND_QUALITY_GATES.md).

## Development Setup

```bash
mise install          # installs pinned Go & tooling from mise.toml
make build            # builds ./bin/birthseed
make test-fast        # quick short race tests
make check            # full lint, DAG depguard, race tests & coverage gates
```

## Pull Request Requirements

- Use Conventional Commits in imperative present tense (`feat:`, `fix:`, `docs:`, `chore:`).
- Update `CHANGELOG.md` under `[Unreleased]` for user-visible changes.
- Every bug fix ships with a regression test verified to fail before the fix.
- All contributions submitted to this repository are licensed under [EULA.txt](EULA.txt) Section 4 (Contributions).
