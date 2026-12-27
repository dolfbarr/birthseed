# ADR-0006: Full TypeScript Migration, Raw `.js` Source Ban, Vite Bundling (Electron & WebUI), Dead-Code Detection & Duplication Control

- **Status:** Accepted
- **Date:** 2026-12-27
- **Target Release:** `v4.4.0`
- **Related:** `ADR-0004`, `ADR-0005`, `.agents/rules/adr-first.md`, `.agents/rules/testing-integrity.md`

---

## Context

Through `v4.0.0`–`v4.3.0`, Birthseed decomposed its WebUI god-files into 52 focused ES modules (`< 800 LOC`), eliminated all 25 circular dependencies via `dependency-cruiser`, generated Go→TS wire DTOs (`sdk/ts/birthseed-wire.d.ts`) and exhaustive error codes (`sdk/ts/birthseed-errors.ts`), and adopted Tailwind CSS v4 with a zero-magic-values linter.

However, four structural gaps remain prior to the `v4.5.0` coverage ratchet and `v5.0.0` content expansion:

1. **Untyped WebUI & Storybook JavaScript:** All 52 WebUI modules (`~25k LOC`) and 35 Storybook story files (`~3.9k LOC`) remain untyped `.js`, allowing silent `ReferenceError` / property-typo regressions and leaving generated Go→TS wire contracts unconsumed in WebUI code.
2. **Legacy `tsc`-Only Electron Build:** `desktop/electron` builds with raw `tsc` without modern Vite bundling/tree-shaking/source-map alignment.
3. **No Automated Dead-Code Detection:** Unreachable functions in Go and unused exports/files in TS can accumulate silently and distort coverage metrics.
4. **No Automated Code Duplication Guard:** Copy-paste logic across Go packages or TS/CSS files is not bounded by CI gates.

---

## Decision

### 1. Full Strict TypeScript Migration & Ban on Raw `.js` Source Code
- Move all authored WebUI modules from `internal/webui/assets/js/**/*.js` to `internal/webui/src/**/*.ts` compiled under `internal/webui/tsconfig.json` (`strict: true`, `allowJs: false`, `noImplicitAny: true`, `noEmit: true` for typechecking, zero explicit `any` enforced by `rules/ast-grep/ts-no-explicit-any.yml`).
- Migrate all 35 Storybook files and `.storybook/{main,manager,preview}` to strict `.ts` (`storybook/tsconfig.json`: `strict: true`, `allowJs: false`).
- **Dual-Pass Vite Build (`internal/webui/vite.config.ts`) Preserving Zero-Node Go Builds & Read-Only Test Contracts:**
  - **Pass 1 (ESM Library, `preserveModules: true`, `minify: false`):** Compiles all `internal/webui/src/**/*.ts` (except `boot_prepaint.ts` and `src/types/**`) into committed `internal/webui/assets/js/**/*.js` preserving exact module filenames (so `//go:embed all:assets`, `internal/webui/webui_test.go`, read-only `webui-tests/unit/*.test.mjs`, `site/demo/`, and per-file V8 line coverage work unchanged with zero Node dependency during `go build`). Source maps are NEVER emitted inside `internal/webui/assets/` to avoid bloating the embedded Go binary or exceeding the 512 KiB file-size budget.
  - **Pass 2 (`boot_prepaint.ts` Classic IIFE):** Compiles `src/boot_prepaint.ts` as a standalone non-module IIFE into `assets/js/boot_prepaint.js` (compatible with synchronous `<script src="/js/boot_prepaint.js">` and `new Function(...)` unit tests), preserving single-quoted attribute tokens required by read-only `v400_security_test.go`.
  - **Zero-Drift CI Gate (`scripts/check_webui_build_sync.mjs`):** Verifies committed `internal/webui/assets/js/**/*.js` matches fresh Vite output byte-for-byte.
- **Permanent Raw `.js` Source Ban (`scripts/check_no_js_sources.mjs`):**
  - Fails CI if any `.js`, `.mjs`, or `.cjs` file exists inside authored source roots (`internal/webui/src/`, `desktop/electron/src/`, `sdk/ts/`, `storybook/stories/`, `storybook/.storybook/`).
  - Fails CI if any file in `internal/webui/assets/js/` lacks a 1:1 `.ts` counterpart in `internal/webui/src/`.
  - Fails CI if any `tsconfig.json` sets `"allowJs": true` or disables `"strict": true`.
  - Explicitly allows static GitHub Pages promo portal (`site/`), build/CI scripts (`scripts/*.mjs`), tool config files (`*.config.mjs`/`.cjs`), and existing read-only Node test harnesses (`webui-tests/**/*.mjs`, `desktop/electron/test/*.test.mjs`).

### 2. Vite for Electron (`desktop/electron/vite.config.ts`)
- Replace `desktop/electron` `"build": "tsc -p tsconfig.json"` with Vite 8 (`"build": "vite build"`, keeping `"typecheck": "tsc -p tsconfig.json --noEmit"` and `"allowJs": false`).
- Build multi-entry CommonJS (`src/main.ts`, `src/preload.ts`) with `preserveModules: true`, `preserveModulesRoot: 'src'`, `sourcemap: true`, `minify: false`, and externalized `electron`, `steamworks.js`, and `node:*` builtins.
- Using `preserveModules: true` prevents duplicating helper modules into both `dist/main.js` and standalone `dist/*.js`, keeping Electron V8 line coverage accurate and preserving `Module._load` interception in read-only `desktop/electron/test/*.test.mjs` and `electron-builder` packaging.

### 3. Automated Dead-Code Detection (Go + TypeScript)
- **Go:** Pin `golang.org/x/tools/cmd/deadcode` in `tools.mod` alongside `gofumpt` and `govulncheck`, enable `unused` explicitly in `.golangci.yml`, and enforce `make check-deadcode` across all binary/tool entrypoints (`./cmd/birthseed`, `./cmd/birthseed-wasm`, `./cmd/playthrough`, `./tools/...`).
- **TypeScript:** Configure root `knip.json` spanning all workspaces (`internal/webui`, `desktop/electron`, `sdk/ts`, `storybook`, `webui-tests`) so cross-workspace imports from tests and stories are resolved accurately, wired into `make check-deadcode` and CI.

### 4. Automated Code Duplication Control (Go + Cross-Repo TS/CSS)
- **Go:** Enable `dupl` in `.golangci.yml` (excluding `*_test.go` and generated `command_schema_gen.go`) with calibrated token threshold (`150`–`200`), refactoring genuine production duplicates.
- **TypeScript & CSS:** Configure root `.jscpd.json` (`jscpd`) over authored TypeScript and CSS (`internal/webui/src`, `desktop/electron/src`, `design/tailwind.input.css`), ignoring generated artifacts and `node_modules`, wired into `make check-duplication` and CI.

---

## Consequences

- **Positive:** 100% strict TypeScript coverage across WebUI, Electron, SDK, and Storybook consuming Go-generated wire & error contracts; zero-Node Go compilation preserved; unified Vite toolchain across Electron, WebUI, and Storybook; automated dead-code and duplication ceilings before `v4.5.0` raises mandatory coverage to `95%` Go / `90%` TS.
- **Trade-offs:** `internal/webui/assets/js/**/*.js` remains committed build output checked by a zero-drift gate (matching `internal/webui/assets/styles.css` from Tailwind CSS v4). Developers run `make build-webui` after editing `internal/webui/src/**/*.ts`.
