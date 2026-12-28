# Birthseed Local Contributor Setup Guide

- **Status:** Active / Canonical
- **Applies To:** `v4.8.x+`
- **Related Docs:** [AGENTS.md](../../AGENTS.md), [GIT_AND_GH_WORKFLOW.md](./GIT_AND_GH_WORKFLOW.md), [CICD_AND_QUALITY_GATES.md](./CICD_AND_QUALITY_GATES.md)

---

## 1. Prerequisites & Pinned Toolchain

Birthseed uses `mise.toml` to pin the Go toolchain and linter so local runs match CI:

- **Go:** `1.27.5` (`mise.toml`, `go.mod`, `CGO_ENABLED=0` static builds)
- **`golangci-lint`:** `v2.16.0` (`mise.toml`)
- **Go `tools.mod` utilities:** `gofumpt` and `govulncheck` (invoked via `go tool -modfile=tools.mod ...` inside `Makefile`)
- **Node.js:** `>= 20.0.0` (LTS recommended) with `pnpm` (preferred) or `npm`
- **Git & GitHub CLI (`gh`):** Required for worktree isolation, SSH-signed commits, and PR/release verification

Install pinned Go tools:

```bash
mise install
go version
golangci-lint --version
```

---

## 2. Worktree Branch Isolation (`.worktrees/`)

Never develop features or bug fixes directly on `main`. Create an isolated Git worktree under `.worktrees/` (already ignored by `.gitignore` and excluded from test collectors):

```bash
git worktree add -b feat/<short-slug> .worktrees/feat-<short-slug> main
cd .worktrees/feat-<short-slug>
```

After merge, clean up:

```bash
git worktree remove .worktrees/feat-<short-slug>
git worktree prune
```

---

## 3. Installing JS/TS Package Dependencies

Birthseed manages five self-contained Node/TS package directories (each with its own `package.json`):

| Directory | Purpose | Install Command |
| :--- | :--- | :--- |
| `design/` | Tailwind CSS v4 compiler + `stylelint` (`ADR-0007`) | `pnpm --dir design install` |
| `internal/webui/` | Strict TypeScript (`src/*.ts`) -> Vite 8 dual-pass build (`assets/js/*.js`) (`ADR-0006`) | `pnpm --dir internal/webui install` |
| `desktop/electron/` | Electron 35 native shell (`src/*.ts` -> `dist/*.js`), Playwright E2E, `electron-builder` | `pnpm --dir desktop/electron install` |
| `storybook/` | Storybook 11 (`@storybook/html-vite`) component catalog (`*.stories.ts`) | `pnpm --dir storybook install` |
| `webui-tests/` | Playwright Chromium E2E, `axe-core`, `fast-check`, `tsc`, `knip`, `jscpd`, `depcruise`, `ast-grep`, `Stryker` | `pnpm --dir webui-tests install` |

*(If using `npm`, substitute `npm --prefix <dir> install --no-audit --no-fund`.)*

---

## 4. Linux Dependencies for Playwright, Electron & TUI Screenshots

On Ubuntu/Debian Linux (and matching CI `ubuntu-24.04`), install browser binaries, headless display support, and monospace fonts:

```bash
# Playwright Chromium + system libraries
npx --prefix webui-tests playwright install --with-deps chromium

# Headless X11 wrapper for Electron E2E and packaged desktop launch verification
sudo apt-get install -y xvfb

# Monospace TrueType fonts for headless TUI PNG captures (make shots)
sudo apt-get install -y fonts-dejavu-core
```

For Linux AppImage testing, ensure FUSE (`libfuse2` / `fuse3`) is available or pass `--extract-and-run` to `scripts/verify_desktop_package.mjs`.

---

## 5. Core Build Targets

```bash
# Build Tailwind v4 CSS for both WebUI (internal/webui/assets/styles.css) and promo site (site/styles.css)
make build-css

# Compile strict TypeScript WebUI sources (internal/webui/src/*.ts) into internal/webui/assets/js/*.js
make build-webui

# Compile static pure-Go binary (CGO_ENABLED=0) to bin/birthseed
make build

# Compile browser WASM demo binary to dist/birthseed.wasm
make build-wasm

# Build pure-Go sidecar for Electron desktop shell
make build-desktop-sidecar
```

Launch modes for local testing:

```bash
make run                                            # interactive Bubble Tea TUI
./bin/birthseed --web                               # embedded loopback Desktop Companion GUI
pnpm --dir desktop/electron run start               # native Electron Desktop workstation
make storybook                                      # Storybook 11 dev server on :6006
```

---

## 6. Verification & QA Loops

### Fast Inner Loop (`< 30s`)

```bash
make test-fast                                      # go test -short ./...
node --test webui-tests/unit/*.test.mjs             # zero-dep WebUI unit tests
```

### Standard Local Gate (`make check`)

```bash
make check                                          # fmt-check, vet, golangci-lint (depguard), determinism (-count=5), race + >=90% Go coverage
```

### Full Repository Gate (`make verify`)

Run before opening a PR when touching Go, TypeScript, CSS, Storybook, packs, or site assets:

```bash
make verify
```

`make verify` chains `check`, `check-no-js`, `check-webui-sync`, `check-deadcode`, `check-duplication`, `check-deps`, `check-wiregen`, `check-ts-sdk`, `check-i18n`, `check-ast-grep`, `check-css`, `check-site-sync`, and `check-storybook`.

### Extended Test & Mutation Suites

```bash
make test-property                                  # Go rapid + JS fast-check property tests
make mutate-diff                                    # Diff-scoped Go (muttest) + JS (Stryker) mutation checks (zero survivors allowed)
make test-a11y-storybook                            # Storybook axe-core accessibility audit
make test-visual                                    # Storybook Playwright visual regression suite
make shots                                          # Headless TUI PNG captures -> docs/playthroughs/screenshots/ (gitignored)
node scripts/check_docs_sync.mjs                    # Documentation version, pack compat, index & relative-link guard
```

To check independent `>= 90%` V8 WebUI and Electron line coverage locally, collect coverage artifacts as documented in `Makefile` (`check-js-cov`) and run:

```bash
make check-js-cov
```
