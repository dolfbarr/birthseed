# ADR-0005: UX Contract Consistency & `ast-grep` Custom Rule Engine (`v4.3.0`)

- **Status**: Accepted
- **Date**: 2026-12-27
- **Scope**: `design/shortcuts.json`, `desktop/electron/src/`, `internal/webui/assets/js/`, `internal/sim/wire/`, `internal/server/`, `tools/wiregen/`, `sdk/ts/`, `rules/ast-grep/`, `sgconfig.yml`, `scripts/check_i18n_parity.mjs`, `scripts/check_wiregen_sync.sh`, `.dependency-cruiser.cjs`, `.agents/rules/ast-grep-first.md`, `AGENTS.md`, `Makefile`, `.github/workflows/verify.yml`

---

## 1. Context & Verified Baseline (`v4.2.0`)

Following `v4.0.0` (Core Architecture Refactoring), `v4.1.0` (Tailwind CSS v4 Token Pipeline, `dependency-cruiser`, Go->TS wire DTO types), and `v4.2.0` (ADR-First, Read-Only Tests, Property/Mutation Testing, Storybook Visual & Axe-Core Gates), four cross-stack UX contract and static-enforcement gaps remain at `v4.2.0` (`HEAD`):

1. **Fragmented Keyboard Shortcut Declarations & Input Handling Bugs**
   - Shortcuts are declared independently across `desktop/electron/src/main.ts` (`buildMacMenuTemplate` accelerators and `before-input-event`), `internal/webui/assets/js/main.js` (global `keydown` dispatcher), `internal/webui/assets/js/render_panels.js` (`renderShortcutsHelpModal` hardcoded array), `internal/webui/assets/js/ui_kit.js`, and `internal/webui/assets/js/tutorial.js`.
   - `#dlg-shortcuts` omits Electron zoom shortcuts (`CmdOrCtrl+=`, `CmdOrCtrl+-`, `CmdOrCtrl+0`), Vitals tab switching (`1`–`5` in `#dlg-vitals`), Command Palette submission (`Enter` in `#dlg-actions`), and tutorial navigation (`Esc`/`←`/`→`/`Enter`), and displays static `Ctrl+` strings even on macOS (`⌘`).
   - **Confirmed defect (`ui_kit.js:834`):** Pressing `Escape` while an `.info-popover` is open closes the popover without calling `e.preventDefault(); e.stopImmediatePropagation();`, allowing the event to fall through to `main.js` and simultaneously open the Main Menu.
   - **Confirmed defect (`main.js`):** `KeyW`, `KeyB`, `KeyT`, `Ctrl+K`, `Ctrl+S`, `Space`, `F2`, `F5`, `F6`, and `F9` lack consistent `!e.altKey` / modifier hygiene guards, and `desktop/electron/src/main.ts` `before-input-event` checks `input.key` alone rather than physical `input.code` (`Equal`/`Minus`/`Digit0`) with `input.key` fallback for Cyrillic ЙЦУКЕН layouts.
2. **Orphan i18n Keys & Unenforced Bare-String Regression Risk**
   - `desktop/electron/src/i18n.ts` contains unused orphan keys (`sidecarRestartingNotice`, `sidecarRecoveredNotice`), and `internal/webui/assets/js/i18n_ui.js` (`UI_DICT`) contains dead keys (e.g., `sub.travel`, `top.refresh`, `top.demo_preset`, `foot.speed`, `foot.new_life`, `foot.book_log`, `foot.settings`) with zero callers across `index.html` or `internal/webui/assets/js/**/*.js`.
   - Existing unit tests verify EN/RU parity for WebUI dictionaries separately from Electron and YAML packs, without enforcing placeholder parity, 1:1 pack locale file/key parity, zero orphan keys, or blocking untranslated single-language string literals in `showToast(...)`, `confirmDialog(...)`, and Electron native dialogs.
3. **Non-Exhaustive Go->TS Error Contract & Conflated Error Codes**
   - `wire.RPCError` carries only `Code` and rendered `Message`, omitting an optional machine-readable `error_key` (`json:"error_key,omitempty"`).
   - `internal/server/rpc_error.go` omits explicit switch branches for `wire.CodePackHashMismatch`, `wire.CodeInterruptPending`, and `wire.CodeNotAuthenticated` (falling through to generic internal error).
   - `internal/webui/assets/js/format.js:424` conflates `-32004` (`CodePackHashMismatch`) with `-32002` (`CodeSeqMismatch`), returning a misleading session-sync message on pack hash mismatch.
   - `tools/wiregen` generates wire DTO interfaces (`sdk/ts/birthseed-wire.d.ts`) and Go command schemas, but does not emit a typed union of Go RPC and domain error codes (`RPCErrorCode`, `DomainErrorCode`), so new Go errors cannot trigger compile-time `tsc --noEmit` failures in Electron.
4. **Prose-Only Enforcement of Recurring Code Anti-Patterns**
   - Several recurring Go and JS/TS engineering invariants (determinism bans on `time.Now` in `internal/sim`/`internal/systems`, zero `panic`/`os.Exit` in library packages, zero `fmt.Print*` stdout pollution on JSON-RPC stdio, zero `http.DefaultClient`, zero direct `&wire.RPCError{}` outside `rpc_error.go`, zero `strings.Contains` error localization, zero `eval`/`document.write`, zero blocking browser dialogs, zero production `console.log`, zero untranslated toast/dialog literals, zero Electron `url.startsWith` origin checks, zero explicit TypeScript `any`) rely on prose rules or ad-hoc regexes rather than fast structural AST rules.

---

## 2. Resolved Architectural Decisions

### D1. Unified Typed Shortcut Registry (Pillar 1)
- Introduce canonical single-source shortcut metadata in `design/shortcuts.json` mirrored 1:1 into typed runtime modules:
  - `desktop/electron/src/shortcuts.ts` (typed Electron accelerators, physical `input.code` + `input.key` zoom matching, collision checker).
  - `internal/webui/assets/js/shortcuts_registry.js` (WebUI shortcut definitions, platform-aware `⌘`/`Ctrl` formatting, `matchShortcut()` helper, and context collision validation).
- Cover all six execution contexts: `'electron_menu' | 'global' | 'workstation' | 'modal' | 'interrupt' | 'tutorial'`.
- Wire `desktop/electron/src/main.ts` (`buildMacMenuTemplate` and `before-input-event` zoom dispatch) directly to `shortcuts.ts`, and wire `internal/webui/assets/js/render_panels.js` (`renderShortcutsHelpModal`) and `internal/webui/assets/js/main.js` directly to `shortcuts_registry.js`.
- Fix `ui_kit.js` popover `Escape` handling (`e.preventDefault(); e.stopImmediatePropagation();` when closing `activePop`) and normalize modifier guards (`!e.altKey`, editable-input guards on `Ctrl/Cmd+S` while preserving existing E2E behavior) in `main.js`.
- Enforce zero intra-context collisions, zero overlapping-context collisions (`electron_menu ∩ global ∩ workstation`), 100% parity between `design/shortcuts.json`, Electron TS, and WebUI JS, and RU ЙЦУКЕН `Slash` vs `Period` separation via `webui-tests/unit/shortcuts_registry.test.mjs` and `desktop/electron/test/shortcuts.test.mjs`.

### D2. Zero Literal Strings & 100% i18n Key Parity / Zero-Orphan Gate (Pillar 2)
- Remove all verified dead/orphan keys from `internal/webui/assets/js/i18n_ui.js` (`UI_DICT`), `internal/webui/assets/js/state.js` (`UI_COPY`, `THEME_LABELS` if any), and wire or remove `sidecarRestartingNotice`/`sidecarRecoveredNotice` in `desktop/electron/src/i18n.ts` so every catalog has **0 orphan keys**.
- Add zero-dependency `scripts/check_i18n_parity.mjs` (`make check-i18n`, CI `verify.yml` `lint` job, and unit test verification) enforcing:
  1. 100% EN↔RU key parity and `{placeholder}` parity across `UI_DICT`, `UI_COPY`, `THEME_LABELS`, `ENUM_FALLBACKS`, `desktop/electron/src/i18n.ts`, and `packs/{core,modern-2026}/locale/*.yaml` (1:1 `*_en.yaml` ↔ `*_ru.yaml` file and key parity).
  2. **0 orphan keys** in `UI_DICT`, `UI_COPY`, `THEME_LABELS`, and `ELECTRON_STRINGS` (respecting dynamic prefixes `focus.*`, `sub.*`, `story.filter_*`, `map.impact_*`, `tip.*`, `shortcuts.*`, and `error_catalog.ts` message keys).
- Enforce `no-literal-string` via `ast-grep` rule `js-no-bare-literal-toast-dialog` blocking untranslated bare string literals in `showToast(...)`, `confirmDialog(...)`, and Electron `dialog.showErrorBox`/`showMessageBox`/`showSaveDialog`.

### D3. End-to-End Exhaustive Go->TS Error Catalog (Pillar 3)
- Extend `wire.RPCError` in `internal/sim/wire/protocol.go` with optional `ErrorKey string \`json:"error_key,omitempty"\`` (backward-compatible additive wire field).
- Update `internal/server/rpc_error.go` to handle `wire.CodePackHashMismatch`, `wire.CodeInterruptPending`, and `wire.CodeNotAuthenticated` explicitly and populate `ErrorKey` whenever resolved.
- Update `internal/webui/assets/js/format.js` (`formatRPCError`) to handle `-32004` (`CodePackHashMismatch`) distinctly from `-32002` (`CodeSeqMismatch`) with localized pack-version/hash mismatch messaging while preserving all existing `error_contract.test.mjs` invariants.
- Extend `tools/wiregen/main.go` to AST-extract:
  - All `Code* = -32...` integer constants from `internal/sim/wire/protocol.go`
  - All `ErrCode*` typed domain error constants from `internal/sim/error_codes.go`
  - All `modern.err.server.*` string keys used in `internal/server/*.go`
  and emit deterministic TypeScript error catalogs to both `sdk/ts/birthseed-errors.ts` and `desktop/electron/src/birthseed_errors_gen.ts` (`RPC_ERROR_CODES`, `RPCErrorCode`, `ALL_RPC_ERROR_CODES`, `ALL_DOMAIN_ERROR_CODES`, `DomainErrorCode`, `isDomainErrorCode`, `isRPCErrorCode`).
- Extend `scripts/check_wiregen_sync.sh` and `tools/wiregen/main_test.go` to verify zero drift on both generated error catalog files.
- Create `desktop/electron/src/error_catalog.ts` with `assertNever(x: never): never`, `resolveDomainError(code: DomainErrorCode): ErrorCatalogEntry`, and `resolveRPCError(code: RPCErrorCode): ErrorCatalogEntry` using exhaustive `switch (code)` statements with zero fallback defaults (`default: return assertNever(code);`). Each entry maps to `{ messageKey: keyof ElectronStrings, recovery: ErrorRecoveryAction, severity: 'info' | 'warning' | 'error' }` backed by EN/RU strings in `desktop/electron/src/i18n.ts`.
- Wire `error_catalog.ts` into `desktop/electron/src/main.ts` (and expose typed metadata/helpers via `preload.ts` where appropriate), update `.dependency-cruiser.cjs` `electron-security-leaf` to include `error_catalog|shortcuts|birthseed_errors_gen`, and update `sdk/ts/tsconfig.json` and `sdk/ts/wire_contract_test.ts` to type-check `sdk/ts/birthseed-errors.ts`.

### D4. `ast-grep` Custom Go & JS/TS Rule Engine & Governance (Pillar 4)
- Add `sgconfig.yml` at repo root pointing to `rules/ast-grep` and `rules/ast-grep/__tests__`.
- Encode 12 structural AST rules in `rules/ast-grep/`:
  - **Go (6):** `go-no-time-now-in-sim.yml`, `go-no-panic-or-os-exit.yml`, `go-no-fmt-print-stdout.yml`, `go-no-http-default-client.yml`, `go-no-direct-rpc-error.yml`, `go-no-strings-contains-error-l10n.yml`.
  - **JS/TS (6):** `js-no-eval-or-document-write.yml`, `js-no-blocking-browser-dialogs.yml`, `js-no-console-log-prod.yml`, `js-no-bare-literal-toast-dialog.yml`, `ts-electron-no-url-startswith.yml`, `ts-no-explicit-any.yml`.
- Add positive and negative rule tests under `rules/ast-grep/__tests__/` verified by `ast-grep test --config sgconfig.yml` and `ast-grep scan --config sgconfig.yml` (0 violations on `HEAD`).
- Add `.agents/rules/ast-grep-first.md` (`trigger: always_on`) and a short reference in `AGENTS.md §12` establishing that recurring code anti-patterns must be encoded as `rules/ast-grep/*.yml` rules rather than prose instructions.

---

## 3. Rejected Alternatives & Trade-Offs

1. **ESLint custom JS plugins instead of `ast-grep`:** Rejected because Birthseed spans both Go and JS/TS; ESLint cannot lint Go ASTs, adds heavy Node plugin trees, and runs seconds slower than `ast-grep`'s Rust tree-sitter engine (`sg scan` runs in milliseconds across both languages from a single `sgconfig.yml`).
2. **Runtime fallback map (`Record<string, ErrorCatalogEntry>`) instead of exhaustive `switch` + `assertNever`:** Rejected because string-indexed maps silently compile when Go introduces a new error code; an exhaustive `switch` over the generated `DomainErrorCode` and `RPCErrorCode` unions causes `tsc --noEmit` to fail immediately at compile time.
3. **Importing `desktop/electron/src/shortcuts.ts` directly from WebUI JS at runtime:** Rejected because WebUI assets are embedded raw ES modules (`//go:embed assets/*`) without a bundler until `v4.4.0` (Vite + full TypeScript migration). Maintaining `design/shortcuts.json` as the canonical specification mirrored into `shortcuts.ts` and `shortcuts_registry.js` with an automated 100% parity unit test guarantees zero drift now and simplifies `v4.4.0` consolidation.
4. **Silently modifying existing `error_contract.test.mjs` assertions:** Rejected per `.agents/rules/testing-integrity.md`. Existing tests remain untouched; new additive unit tests verify the separated `-32004` pack-hash mismatch contract and exhaustive catalog behavior.

---

## 4. Affected Package Boundaries, Wire Contracts & Compatibility

- **Wire Compatibility (`wire_version = 1`):** Adding `ErrorKey string \`json:"error_key,omitempty"\`` to `wire.RPCError` is strictly additive and backward-compatible with existing clients; `omitempty` ensures empty keys are omitted on the wire.
- **Package DAG (`AGENTS.md §1` & `.dependency-cruiser.cjs`):**
  - Go package DAG is unchanged (`tools/wiregen` continues reading `internal/sim`, `internal/sim/wire`, and `internal/server` ASTs without altering production Go imports).
  - `.dependency-cruiser.cjs` adds `shortcuts_registry` as a WebUI leaf primitive (no upward imports) and adds `error_catalog|shortcuts|birthseed_errors_gen` to `electron-security-leaf` (never importing `main.ts` or `preload.ts`).
- **Storybook Coverage (`AGENTS.md §10`):** `shortcuts_registry.js` is a pure data/matching primitive (like `state.js` and `i18n_ui.js`), preserving 100.0% Storybook coverage across all 11 tracked UI renderer modules.

---

## 5. Verification Gates & Rollback Plan

### Acceptance Gates
1. `ast-grep scan --config sgconfig.yml` -> **0 issues**; `ast-grep test --config sgconfig.yml` -> **100% PASS**.
2. `node scripts/check_i18n_parity.mjs` (`make check-i18n`) -> **0 parity errors, 0 placeholder mismatches, 0 orphan keys**.
3. `bash scripts/check_wiregen_sync.sh` (`make check-wiregen`) -> **0 drift** across `sdk/ts/birthseed-wire.d.ts`, `sdk/ts/birthseed-errors.ts`, `desktop/electron/src/birthseed_errors_gen.ts`, and `internal/sim/command_schema_gen.go`.
4. `depcruise internal/webui/assets/js desktop/electron/src --config .dependency-cruiser.cjs` -> **0 errors, 0 warnings**.
5. `tsc -p sdk/ts/tsconfig.json --noEmit` and `tsc -p desktop/electron/tsconfig.json --noEmit` -> **0 errors**.
6. `node --test desktop/electron/test/*.test.mjs`, `node --test webui-tests/unit/*.test.mjs`, `node --test webui-tests/property/*.test.mjs` -> **100% PASS**.
7. `node scripts/check_design_system.mjs`, `node scripts/check_css_magic_values.mjs`, `node scripts/check_storybook_coverage.mjs` -> **ALL PASS**.
8. `golangci-lint run ./...` -> **0 issues**, `gofumpt -l .` -> **empty**, `go test -race` across affected Go packages -> **100% PASS**, `python3 scripts/check_tracked_file_sizes.py` -> **PASS**.

### Rollback Plan
All changes land on isolated branch `release/v4.3.0`. Because `wire.RPCError.ErrorKey` is `omitempty` and all other deliverables are additive static checks, generated TS files, or localized registry refactors, reverting the `v4.3.0` merge commit restores `v4.2.0` cleanly with zero save-file or SQLite schema impact.
