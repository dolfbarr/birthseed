# ADR-0007: Pure Utility-First Tailwind CSS v4 Migration & Authored CSS Ceiling

- **Status:** Accepted
- **Date:** 2026-12-27
- **Target Release:** `v4.6.0`
- **Supersedes / Extends:** `v4.1.0` Tailwind CSS v4 Token Pipeline (`design/tailwind.theme.css`, `design/tailwind.input.css`)

---

## 1. Context

In `v4.1.0`, Birthseed migrated its design token foundation (`design/tokens.json`) to Tailwind CSS v4 CSS-first `@theme` tokens (`design/tailwind.theme.css`, 796 LOC across `@theme inline`, `@theme static`, and 8 WCAG `[data-theme]` token overrides) and enforced zero magic values via `stylelint` and `scripts/check_css_magic_values.mjs`.

However, `design/tailwind.input.css` still retains **2,925 LOC** of legacy hand-authored semantic component CSS (~245 custom selectors: `.card`, `.kpi-box`, `.kv-row`, `.cmd-btn`, `.pill`, `.sub-pill`, `.filter-pill`, `.modal-*`, `.chron-*`, `.world-atlas-*`, etc.). Maintaining ~2,700 LOC of bespoke component selectors alongside Tailwind CSS v4 duplicates styling abstractions, weakens utility-first composition, and risks style drift across WebUI panels, modals, and Storybook stories.

---

## 2. Decision

We retire legacy bespoke component CSS in `design/tailwind.input.css` and migrate WebUI (`internal/webui/assets/index.html`, `internal/webui/src/**/*.ts`) and Storybook (`storybook/stories/**/*.ts`) to **pure utility-first Tailwind CSS v4 composition**, governed by five hard invariants:

### 2.1 Typed Utility Composition Module (`internal/webui/src/tw_classes.ts`)
- Introduce a zero-dependency leaf TypeScript module `internal/webui/src/tw_classes.ts` (re-exported by `ui_kit.ts`, registered in `.dependency-cruiser.cjs`) providing:
  - `cx(...parts)` deterministic class composition helper.
  - `TW`: immutable typed map of canonical Tailwind CSS v4 utility class strings (surfaces, typography, grids, KPI boxes, controls, forms, modals, toasts, popovers, meters, badges) referencing **only** registered `@theme` utilities and `(--token)` CSS variables declared in `design/tailwind.theme.css`.
  - Typed variant builders (`btnClass`, `pillClass`, `chronRowClass`, `barFillClass`, `toastChipClass`, `notifItemClass`, `calloutClass`, `modalSizeClass`) encoding all multi-state component variants (including the 12-cell Chronicle Matrix) in TypeScript rather than bespoke CSS combinators.

### 2.2 Complete Token Coverage in `design/tailwind.theme.css`
- Extend `design/tailwind.theme.css` strictly inside `@theme inline` / `@theme static` with any missing semantic tokens (`--shadow-card`, `--shadow-modal`, sRGB `color-mix` surface/border tokens preserving 0.00% oklab pixel drift against `v3.2.2` golden baselines, `--leading-*`, `--animate-*`, and `--grid-cols-*`).
- All 8 WCAG AA/AAA `[data-theme]` token blocks (`light`, `obsidian`, `warm-sepia`, `midnight-slate`, `okabe-ito`, `okabe-ito-light`, `high_contrast`, `high_contrast_light`) remain the exclusive source of theme values.

### 2.3 Strict `<= 250 LOC` Authored CSS Ceiling (`design/tailwind.input.css`)
`design/tailwind.input.css` (all authored CSS outside `design/tailwind.theme.css`) MUST shrink from `2,925 LOC` to **`<= 250 LOC`**, restricted strictly to:
1. Tailwind v4 directives (`@import`, `@source`, `@custom-variant`, zero-bracket `@utility` primitives such as `scrollbar-stable` and `bg-shimmer`).
2. `@layer base`: unavoidable browser/element/pseudo-element rules (`*` box-sizing, `::-webkit-scrollbar*`, `html`/`body`, `:focus-visible`, `prefers-reduced-motion`, `<dialog>` & `::backdrop`, native `<select>` chevron, `html[data-boot-menu="1"]`, `:root.is-electron-desktop` drag regions, `@keyframes`, `.cmd-btn.is-loading::after`, `.sub-nav-wrap.has-overflow-*` mask gradients, `table.data-table`, `.kv-row` child alignment, SVG hover/visited selectors, and 1-line read-only `styles.css` regex test contract shims using `theme(--...)`/`var(--...)`).
3. `@layer components`: 1-line pure `@apply` shims strictly for the exact-HTML-locked selectors asserted verbatim by read-only unit tests (`.topbar`, `.pane`, `.pane-left`, `.pane-right`, `.card`, `.panel-body-stack`, `.form-stack`, `.btn-seg`, `.sub-nav-wrap`, `.kpi-val-text`, `.studio-adv-details`, `.finance-mini-row`, `.finance-spark-head`, `.mkt-table`, `.mkt-inst-cell`, `.viz-svg-map`, `.map-ocean`, `.ftree-*`). Zero raw CSS property declarations in `@layer components`.
4. Unlayered high-priority overrides strictly required to beat `@layer utilities`: `.hidden { display: none !important; }` and compact `@media` / `@container` / `@media print` responsive overrides.

### 2.4 Zero-Breakage Compatibility with Read-Only Tests & Runtime JS Hooks
Per `.agents/rules/testing-integrity.md`, all existing unit/E2E tests and all **54 pre-refactor `v3.2.2` Storybook golden visual PNGs** are strictly read-only:
- Runtime JS `querySelector`/`closest`/`classList` selectors and Playwright/unit test locators remain present as **empty zero-CSS marker tokens** alongside Tailwind utilities (registered in `ALLOWED_HOOK_CLASSES` inside `scripts/check_design_system.mjs`).
- `scripts/check_design_system.mjs` ignores `@layer utilities` rules during dead-CSS analysis so Storybook-only Tailwind utilities never produce false positives.

### 2.5 Automated Linter & `ast-grep` Lock
1. **`scripts/check_css_magic_values.mjs`:**
   - Fails if `design/tailwind.input.css` exceeds **`250 LOC`** (`authored-css-loc-ceiling`).
   - Fails on any Tailwind arbitrary bracket value (`bg-[#...]`, `p-[13px]`, `text-[15px]`, `w-[272px]`, `grid-cols-[...]`) across `index.html`, `internal/webui/src/**/*.ts`, `storybook/stories/**/*.ts`, and `design/tailwind.input.css` (`tailwind-arbitrary-value`).
   - Verifies every `(--token)` CSS variable shorthand referenced in HTML/TS/Stories is declared in `design/tailwind.theme.css` (`tailwind-unregistered-var`).
2. **`rules/ast-grep/ts-no-tailwind-arbitrary-values.yml`:**
   - Millisecond structural AST rule (with `rules/ast-grep-tests/` positive/negative tests) blocking Tailwind arbitrary bracket values across all WebUI and Storybook TypeScript sources in `sg scan` and CI.

---

## 3. Consequences & Verification Contract

- **Positive:** >91% reduction in authored non-token CSS (`2,925 -> <= 250 LOC`); single source of truth in typed TS (`tw_classes.ts`) backed by `@theme` tokens; arbitrary Tailwind magic values structurally impossible in CI; sets up clean component deduplication in `v4.7.0`.
- **Risk Mitigation:**
  - *Cascade risk:* `.hidden` stays unlayered with `!important` so Tailwind `@layer utilities` `.flex`/`.grid` never breaks JS `classList.toggle('hidden')`.
  - *Visual drift risk:* sRGB `color-mix` tokens in `tailwind.theme.css` plus mandatory verification of **54/54 Storybook visual regression snapshots against `v3.2.2` golden baselines** (zero snapshot updates) and **58×2 `@axe-core/playwright` WCAG 2.1 AA** tests.
  - *Read-only test risk:* Zero edits to existing unit/E2E/visual tests; 167+ WebUI unit tests, 5 property tests, 34 Electron tests, `check_design_system.mjs`, `check_css_magic_values.mjs`, `check_webui_build_sync.mjs`, `knip`, `jscpd`, `depcruise`, and `ast-grep` must all exit 0.
