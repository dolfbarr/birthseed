# Birthseed Editorial-Analytics Design System (`DESIGN.md`)

**Status:** Locked Canonical Specification (`v2.24.0` · Phase 3A)  
**Single Source of Truth Tokens:** [tokens.json](tokens.json)  
**Canonical Stitch Project:** `projects/14809272388822417453` (`Birthseed Editorial-Analytics`)  
**Stitch Lock Registry:** [STITCH_DESIGN_SYSTEM_LOCK.md](../docs/design/STITCH_DESIGN_SYSTEM_LOCK.md)  
**Automated Gate:** `node scripts/check_design_system.mjs` (`--report` / strict CI)

---

## 1. Aesthetic Philosophy & Brand Voice

Birthseed is a high-craft, deterministic life-and-macro simulation workstation combining **Editorial Print Clarity** with **Precision Analytics**:

- **Calm, Scannable Hierarchy:** Low-contrast tonal layering and hairline borders (`1px`) replace heavy shadows and wireframe boxes.
- **Book-Grade Editorial Prose Meets Tabular Telemetry:** `Newsreader` anchors chapter titles and literary narrative; `Inter` drives crisp UI chrome; `JetBrains Mono` with `tabular-nums` guarantees zero jitter on every currency figure, date, delta, and keyboard badge.
- **Zero Duplication, Zero Clutter:** Every metric has exactly one authoritative home. No vitals or net worth pills in the header; no raw JSON parameter editors (`UP-52`); no vanity counters (`UP-48`); no parenthetical clutter (`Elena Conti` + muted `Mother · Age 52`, never `Elena Conti (Mother)`).
- **Dual-Theme First-Class Parity:** **Editorial Paper Light** and **Obsidian Dark** are strictly separated, independently WCAG-verified design systems with zero cross-theme token leakage.

---

## 2. Color Architecture & 6-Theme Governance

All CSS custom properties, canvas/SVG visualizations, and TUI `kit.Theme` palettes derive exclusively from `design/tokens.json`. Hardcoded hex literals outside theme declaration blocks are forbidden by `scripts/check_design_system.mjs`.

### 2.1 Core Locked Themes (Stitch Parity Pair)

| Role Token | Editorial Paper Light (`light`) | Obsidian Dark (`obsidian`) | Semantics & Usage |
| :--- | :--- | :--- | :--- |
| `--canvas` | `#F7F5F0` | `#0D1117` | Application background canvas |
| `--surface` | `#FFFFFF` | `#161B22` | Primary elevated cards, panels, modal frames |
| `--surface-2` | `#EFECE4` | `#1E252F` | Recessed wells, KPI tiles, segmented tracks, table stripes |
| `--surface-3` | `#E5E1D6` | `#28313E` | Progress/meter tracks, hover wells, divider fills |
| `--chrome` | `#FFFFFF` | `#0D1117` | Unified header bar & bottom status bar |
| `--text` | `#141413` | `#E6EDF3` | Primary ink (`>= 14:1` contrast on surface) |
| `--muted` | `#4A4944` | `#9BA7B4` | Secondary labels, subtitles (`>= 7:1` contrast) |
| `--muted-2` | `#5F5D56` | `#8B949E` | Tertiary metadata, timestamps (`>= 5.5:1` contrast) |
| `--accent` | `#1B5E3C` (Editorial Forest Green) | `#3FB978` (Obsidian Emerald) | Primary brand actions, active tab underline, focus |
| `--accent-hover` | `#14482D` | `#56D38E` | Hover/pressed state for primary accent |
| `--secondary` | `#B44B2A` (Warm Terracotta) | `#E3A008` (Warm Amber) | Warm editorial secondary accent, milestones, highlights |
| `--brand-bg` / `--brand-fg` | `#1B5E3C` / `#FFFFFF` | `#3FB978` / `#0D1117` | Primary CTA button surface + ink (`>= 7.5:1`) |
| `--positive` / `-bg` / `-border` | `#166534` / `#ECFDF5` / `#86EFAC` | `#3FB978` / `rgba(63,185,120,.14)` / `rgba(63,185,120,.42)` | Gains, healthy bars, `.unlock-dot` |
| `--warning` / `-bg` / `-border` | `#92400E` / `#FFFBEB` / `#FCD34D` | `#E3A008` / `rgba(227,160,8,.15)` / `rgba(227,160,8,.42)` | Caution states, Chronicle warnings (`UP-56`) |
| `--negative` / `-bg` / `-border` | `#B91C1C` / `#FEF2F2` / `#FCA5A5` | `#F87171` / `rgba(248,113,113,.15)` / `rgba(248,113,113,.42)` | Losses, critical vitals, danger CTAs (`UP-56`) |
| `--critical-bg` / `--critical-fg` | `#B91C1C` / `#FFFFFF` | `#EF4444` / `#0D1117` | Destructive hover (window close, critical chips) |
| `--stress-calm` | `#4D5D6E` | `#7C8FA6` | `.bar-fill.secondary` normal Stress bar (`>= 3.7:1` vs `--surface-3`) |
| `--chart-1..8` | `#0F5C8C`, `#B44B2A`, `#8F5408`, `#62349E`, `#0D6E68`, `#A8203B`, `#475569`, `#7C5A2E` | `#58A6FF`, `#E3A008`, `#F0885B`, `#BC8CFF`, `#39C5CF`, `#F87171`, `#94A3B8`, `#D2A8FF` | Strictly pairwise distinct AND `--chart-1 !== --accent` (`UP-24`) |

### 2.2 Complete 6-Theme Matrix (+ Accessibility Light Variants)

All 6 canonical themes are defined and WCAG-validated in `design/tokens.json`:
1. **`light` — Editorial Paper Light** (Default light, WCAG AA `>= 5.28:1` text / `>= 3.84:1` UI)
2. **`obsidian` — Obsidian Dark** (Default dark, WCAG AA `>= 5.03:1` text / `>= 3.77:1` UI)
3. **`warm-sepia` — Warm Sepia** (Archival parchment `#F4ECD8`, WCAG AA `>= 5.88:1` text / `>= 4.02:1` UI)
4. **`midnight-slate` — Midnight Slate** (Deep slate `#0F172A`, WCAG AA `>= 4.67:1` text / `>= 4.14:1` UI)
5. **`okabe-ito` — Okabe-Ito Colorblind** (Colorblind-safe dark `#0B111C`, WCAG AA `>= 5.20:1` text / `>= 4.10:1` UI)
6. **`high_contrast` — High Contrast** (Pure `#000000` canvas, WCAG AAA `>= 8.51:1` text / `>= 8.58:1` UI)

*(Backward-compatible light accessibility variants `okabe-ito-light` and `high_contrast_light` are preserved under `accessibilityLightVariants` in `design/tokens.json` and pass the same automated contrast checks.)*

### 2.3 Hard Palette Invariants
- **Polarity Lock:** Dark themes strictly forbid light canvas/surface luminance (`L < 0.15`) and require light ink (`L > 0.65`). Light themes require `L > 0.70` surfaces and `L < 0.15` ink.
- **Critical Close Button Fix:** `.desktop-win-close:hover` MUST use `background: var(--critical-bg); color: var(--critical-fg);` (never hardcoded `#ffffff`), eliminating the High Contrast WCAG failure.
- **Calm Stress Bar Fix (`UP-25`/`UP-31`):** `.bar-fill.secondary { background: var(--stress-calm); }` MUST exist in CSS so normal Stress renders legibly instead of invisible.
- **Newly Unlocked Green Dot (`UP-46`):** `.unlock-dot` is `6px × 6px`, `border-radius: 9999px`, `background: var(--positive)`, `box-shadow: 0 0 0 2px var(--surface)` on newly unlocked subtabs and rolled up onto parent primary tabs.

### 2.4 12-Cell Chronicle Visual Grading Matrix (`UP-56`)

Every Chronicle row is deterministically graded across `Sentiment (positive | negative | warning | neutral) × Importance (milestone | notable | routine)`:

| Importance | Left Rail | Background | Border | Semantics |
| :--- | :--- | :--- | :--- | :--- |
| **`milestone`** | `4px solid var(--<sent>)` | `var(--<sent>-bg)` (`--selected-bg` for neutral) | `1px solid var(--<sent>-border)` | Pinned life milestones (graduations, marriage, crises, major wins) |
| **`notable`** | `3px solid var(--<sent>)` | `var(--surface)` | `1px solid var(--border)` | Meaningful monthly beats, promotions, relationship shifts |
| **`routine`** | `2px solid var(--<sent>-border)` | `transparent` | `transparent` | Quiet background cadence entries |

---

## 3. Typography, Spacing, Radii & Z-Index Scale

### 3.1 Typography Families & Rules
- **Display & Editorial Serif (`--font-serif`):** `Newsreader`, Georgia, serif — used for Main Menu display wordmark, Life Book chapter titles & prose (`UP-54`), End-of-Life Memorial headings.
- **UI Sans (`--font-sans`):** `Inter`, system-ui, sans-serif — used for chrome, cards, labels, `.kpi-val-text`, buttons, tables, tooltips.
- **Telemetry Monospace (`--font-mono`):** `JetBrains Mono`, ui-monospace — used exclusively for numeric KPIs (`.kpi-val`), currency, dates, deltas, `<kbd>` chips, and chart ticks. **Mandatory:** `font-variant-numeric: tabular-nums`.
- **Russian & Long-String Resilience (`UP-21`):**
  - Separate `.kpi-val` (numeric mono) from `.kpi-val-text` (`--font-sans`, `15px`, `overflow-wrap: normal`, `hyphens: auto`).
  - Always synchronize `<html lang="en|ru">` with active locale so browser hyphenation works natively.
  - Split `.pill-trunc` (block/inline-block inner span with `text-overflow: ellipsis` + mandatory `title`) from `.pill-wrap` (`border-radius: 8px`, `white-space: normal`). NEVER put `text-overflow: ellipsis` directly on a `display: inline-flex` element.

### 3.2 Spacing & Radii Tokens
- **Spacing:** `2xs: 2px`, `xs: 4px`, `sm: 8px`, `md: 12px`, `lg: 16px`, `xl: 24px`, `2xl: 32px`.
- **Radii:** `none: 0px`, `xs: 4px` (`<kbd>`), `sm: 6px` (segmented items, small chips), `md: 8px` (inputs, selects, buttons, inner wells), `lg: 12px` (cards, modals), `xl: 16px` (Main Menu hero cards), `full: 9999px` (pills, dots, scrollbars). No ad-hoc radii (`5px`, `9px`, `10px`) outside this scale.

### 3.3 Collision-Free Z-Index Scale
Fixes the legacy `z-index: 950` collision between `.toast-stack` and `.tutorial-overlay`:

| Layer Token | Value | Consumers |
| :--- | :---: | :--- |
| `--z-base` | `0` | Normal document flow |
| `--z-sticky` | `20` | Sticky table headers, docked sub-nav |
| `--z-dropdown` | `100` | Dropdown menus, export menu |
| `--z-popover` | `200` | `(i)` info popovers, `In Progress` footer popover, Notification Drawer |
| `--z-drawer` | `300` | Slide-over form drawers |
| `--z-modal` | `400` | Modal reference layer (native `<dialog>` uses top-layer) |
| `--z-tutorial` | `800` | `.tutorial-overlay` (strictly below toasts) |
| `--z-toast` | `900` | `.toast-stack` (strictly above tutorial) |
| `--z-modal-toast` | `1000` | `dialog[open] > .modal-toast-host` |

---

## 4. Unified Single Header, 3-Column Workstation & Clean Footer

### 4.1 Unified Single 48px Header Bar (`UP-03` / `UP-07` / `UP-08`)
Eliminates the stacked 32px Electron titlebar and the duplicate top `Birthseed` wordmark.

- **Height:** Fixed `48px`, `flex-wrap: nowrap` down to `900px` (zero 1->2 row CLS jump at `1024×768` RU).
- **Electron Framing:** Uses `titleBarStyle: 'hidden'` + `-webkit-app-region: drag` on empty header space and `-webkit-app-region: no-drag` on all interactive buttons. On macOS (`darwin`), reserves `76px` left safe padding for traffic lights; on Linux/Windows, renders subtle right-aligned window controls (`Minimize`, `Maximize`, `Close` using `--critical-bg`/`--critical-fg` on hover).
- **Header Left:** Character Name (bold) · Age · City & Country · Current Date chip (`YYYY-MM`, mono `tabular-nums`). *Never show Health, Stress, Load, or Net Worth here.*
- **Header Center:** `Play / Pause` primary button (`Space`, constant min-width so label toggle never shifts siblings) · Speed preset pill (`1x`–`16x`, keys `1`–`5`) · Step track (`+1m`, `+3m`, `+12m`, `Next Event`) · constant-width `Autopilot` chip with status dot.
- **Header Right:** `Actions` / Command Palette button (`Ctrl+K` / `/`, `UP-09`) · Primary `Save` button (`F5`, inline `Saved` confirmation state, no spam toast) · `Settings` icon button · (Electron Linux/Win window controls).
- **Explicitly Excluded from Header:** `New Life` (relocated to Main Menu `UP-05`/`UP-08`), `WS: LIVE`, `Int$`, Audio mute/controls (`UP-02`), Theme/Language toggles (live in Settings).

### 4.2 3-Column Workstation Layout
- **Left Sidebar (`272px` fixed):**
  1. **Character Identity Card (`UP-62`):** Spacious editorial card with name, active timeline badge (truncated safely with tooltip), age/life-stage, location & citizenship, current occupation/education, key identity/origin pills, and moodlets with tooltips. Avatar slot cleanly hidden until dedicated future Avatar System release (`UP-20`).
  2. **Finances & 24m Snapshot:** 2-tile `Cash` + `Net Worth` well, `Net / mo` row, and `24m` tick-filtered sparkline (`UP-23`).
  3. **Monthly Focus:** 2×3 interactive focus grid (`Career`, `Study`, `Social`, `Ventures`, `Rest`) visible above the fold at `1280×800`.
- **Center Pane (Fluid):**
  - Flush underline primary tabs (`Story`, `Life`, `Money`, `World`, `People & Power`) + single-row `40px` pill `.sub-nav` (`flex-wrap: nowrap; overflow-x: auto`).
  - Progressive disclosure strictly enforced via `UIVisibilityDTO` (`UP-15`): ineligible tabs/subtabs are **hidden (T1)**, not dumped as disabled walls; newly unlocked panels surface a `6px` green `.unlock-dot` (`UP-46`) cleared on visit.
  - Parked minimized decision banner (`#minimized-decision-banner`) and coaching tips render as non-shifting overlays (never pushing `.center-scroll` in-flow, `UP-10`).
- **Right Sidebar (`272px` fixed):**
  1. **Active Opportunities (`UP-63`):** Promoted to top of right sidebar (compact collapsible strip when active, hidden when empty) so time-limited opportunities are never missed.
  2. **Tier-1 Vitals (`UP-06` / `UP-31` / `UP-45`):** **Exactly 3 core bars**: `Health (0–100)`, `Stress (0–100)` with inline Resting Target tick and visible `.bar-fill.secondary`, and `Load (Used/Cap BW)`. `Resilience` is removed from Tier-1 and surfaced inside the click-to-open 5-tab `#dlg-vitals` breakdown inspector (`W`). Top-2 causal drivers by `|delta|` with explicit units (`hp/mo`, `stress/mo`, `BW`) + `+N more`. Never auto-inject `focus_recover` remediation button in right sidebar (`UP-45`).
  3. **Close Bonds:** Compact scannable household & top ties; clicking any person opens `#dlg-person-detail` (`UP-39`).

### 4.3 Clean 32px Footer Bar (`UP-07` / `UP-44` / `UP-68`)
- **Left:** Clickable `<kbd>` shortcut bar reflecting PC strategy/life-sim keymap (`Space` Play/Pause · `1–5` Speed · `Ctrl+K` Actions · `F5` Save · `F9` Load · `?` Shortcuts).
- **Right:**
  - Conditional **`In Progress (N)`** pill (`UP-68`, hidden when `N === 0`) opening an anchored popover listing active multi-month engine processes with progress bars, ETA, jump-to-tab, and inline cancel.
  - **Notifications Bell (`UP-44`)** with unread counter dot opening the chronological **Notification History Drawer** (filterable by `All`, `Milestones`, `Finance`, `Warnings`, `Unlocks`).
  - **Single Version Stamp:** `Birthseed vX.Y.Z` (the sole app-version display across the entire UI).
- **Explicitly Excluded from Footer:** No `Refresh` (`Обновить`) button (`UP-07`).

---

## 5. Display-First Canvas / Modal Forms Principle (`UP-72`)

> **"Panels are for display; Modals and Drawers are for forms."**

1. **Primary Workspace Canvases Are Read-Optimized:** Every tab (`Life`, `Money`, `World`, `People & Power`) presents structured editorial cards, KPIs, charts, and clear contextual CTA buttons — never sprawling permanent multi-field inline forms that bloat height or cause horizontal overflow.
2. **Transactional Workflows Open Focused Modals/Drawers:**
   - `Buy Property / Mortgage Calculator` (`UP-72`) -> CTA opens modal with property picker, down-payment slider, live mortgage calculator, and standalone right-aligned `Purchase` submit.
   - `University Enrollment` (`UP-13`) -> CTA opens stepped Enrollment Modal (degree tier -> faculty/specialization -> university tier -> financing -> summary).
   - `Launch Business` & `Business Levers / Staffing` (`P0-1`, `P0-2`) -> CTAs open dedicated typed modals preserving untouched fields.
   - `Add Custom Goal` (`UP-50`), `Borrow / Repay Credit` (`UP-78`), `Dating Profile / Matchmaking` & `Joint Household Budget` (`UP-77`), `Identity & Transition` (`UP-71`) -> all modal-triggered.
3. **Zero Raw JSON Forms (`UP-52`):** Every player-facing command parameter renders as a proper typed UI control (`select`, numeric stepper, slider, contact picker, currency input). Raw JSON textareas are permanently banned from player UI.

---

## 6. Controls Kit Specification (`UP-01` / `UP-25` / `UP-38` / `UP-57` / `UP-70`)

All interactive primitives are centralized in `internal/webui/assets/js/ui_kit.js` (Phase 4) with zero direct `rpc`/`state` coupling:

### 6.1 Dropdowns / `<select>` (`UP-01`)
- Native OS arrows are disabled (`appearance: none`).
- Mandatory geometry: `min-height: 34px` (`30px` for `.compact-select`), `padding: 6px 32px 6px 10px` (minimum `32px` right padding so text never collides with chevron), `border: 1px solid var(--border-control)`, `border-radius: var(--radius-md)`.
- Chevron indicator: crisp `14×14px` geometric SVG `i-chevron-down` (`stroke-width: 1.5`) positioned strictly `10px` from the right edge (`right: 10px`), `color: var(--muted)`, `pointer-events: none`.

### 6.2 Buttons & Loading States (`UP-25` / `UP-10`)
- **4 Canonical Variants:**
  - `.cmd-primary` (`background: var(--brand-bg); color: var(--brand-fg);` — max 1 primary CTA per modal/section).
  - `.cmd-btn` (secondary bordered control on `--surface` with `--border-control`).
  - `.cmd-ghost` (borderless quiet action, e.g., cancel/secondary navigation).
  - `.cmd-danger` (`background: var(--negative-bg); color: var(--negative); border: 1px solid var(--negative-border);` — mandatory inline confirmation modal for irreversible actions: `File Bankruptcy`, `Exit Business`, `Resign`, `Sell Property`, `Sell All`, `Estrange`, `Delete Save`).
- **Zero-CLS Spinner (`.is-loading`):** Spinner renders `position: absolute; inset: 0; margin: auto;` while child label switches to `visibility: hidden` — guaranteeing `0px` horizontal width shift on click (`UP-10`).

### 6.3 Unified SVG Icon System (`UP-38`)
- Single offline SVG sprite (`internal/webui/assets/icons.svg`): `viewBox="0 0 24 24"`, `fill="none"`, `stroke="currentColor"`, `stroke-width="1.5"`, `stroke-linecap="round"`, `stroke-linejoin="round"`.
- Standardized icon sizes: `.ico-xs` (`14px`), `.ico-sm` / `.ico` (`16px`), `.ico-md` (`18px`), `.ico-lg` (`20px`), `.ico-xl` (`24px`).
- **Strictly Banned in WebUI:** Raw ASCII/Unicode UI dingbats (`★`, `☆`, `✦`, `◇`, `✎`, `♪`, standalone `»`, `▲`, `▼`, `►`, `◄`, `●`, `○`, `◆`, `■`, `□`, `█`, `░`, `✓`, `✕`, `⚡`, `⚠`, `ℹ`, `[i]`, `(i)`). Enforced automatically by `scripts/check_design_system.mjs`.

### 6.4 Universal `(i)` Info Tooltip & Formula Popover (`UP-57`)
- Trigger: `<button class="tip-btn" type="button">` containing `14px` `i-info` SVG (`stroke-width: 1.5`) inside a `22×22px` accessible hit target (`flex-shrink: 0`).
- **Placement Guard (`UP-21`):** NEVER nest `.tip-btn` inside a `display: inline-flex; overflow: hidden;` text container that can clip the icon. Always place it as a flex sibling after the truncated label span.
- Popover (`z-index: var(--z-popover)`, `max-width: 280px`): structured plain-language 3-section card: **What it is** · **How it is calculated** · **How to improve**.

### 6.5 Fixed Modal Geometry (`UP-70`)
- Every native `<dialog class="modal-dialog">` uses a fixed `.modal-frame` (`header` + scrollable `.modal-body` with `scrollbar-gutter: stable` + right-aligned `.modal-foot` ordered `[Cancel] [Primary]`).
- **Zero Tab-Switch Height Jumps:** `#dlg-settings` is locked to `width: min(780px, 94vw); height: min(620px, 84vh);` across ALL tabs (`Appearance`, `Gameplay`, `Tools & Diagnostics`, `Mods`).
- **Interrupt Modal (`#dlg-interrupt`):** Reserves a fixed `32px` auto-resume indicator slot in the header/footer so `"Auto-play resumes after choice"` never pushes choices downward (`UP-10`).

---

## 7. Stitch Anti-Drift Shell Lock Protocol (`UP-19`)

To permanently prevent visual drift between Google Stitch mockups and production code:

1. **Single Canonical Project:** All Birthseed UI design work lives exclusively inside Stitch project **`projects/14809272388822417453`**. Do not spawn duplicate projects.
2. **Two Locked Design Systems Only:** Attach **`Birthseed Editorial Light (Locked)`** for Light Editorial screens and **`Birthseed Obsidian Dark (Locked)`** for Obsidian Dark screens. Exact asset IDs are recorded in `docs/design/STITCH_DESIGN_SYSTEM_LOCK.md`.
3. **Edit Masters, Never Regenerate Shells:** Always invoke `edit_screens` on registered master screen IDs (or generate only genuinely new flows such as Main Menu `UP-05`, Save/Load Manager `UP-59`, Person Dossier `UP-39`, Vitals Inspector `UP-31`, Controls Sheet `UP-01`) with the **Locked Shell Preamble** pasted verbatim from `docs/design/STITCH_DESIGN_SYSTEM_LOCK.md`.
4. **Never Copy Raw Stitch Shell CSS:** Extract visual changes into `design/tokens.json` and `ui_kit.js` primitives rather than pasting full Stitch HTML/CSS snapshots into `styles.css`.
5. **Automated CI Gate:** Every design/UI PR runs `node scripts/check_design_system.mjs` (validating `design/tokens.json` schema, polarity lock, WCAG AA/AAA contrast, zero raw hex leaks, zero z-index collisions, zero inline `style=` drift, and zero ASCII/Unicode dingbats) plus Playwright CLS (`passiveCLS <= 0.01`, anchor delta `<= 1.5px`) and RU overflow assertions.

---

## 8. Storybook Component Catalog & Maintenance Protocol

To make every component's exact visual appearance, props contract, theme behavior, and bilingual EN/RU ergonomics immediately inspectable without booting a full game session, Birthseed maintains a **100% live component catalog** in `storybook/` (`@storybook/html-vite` + `@storybook/addon-docs` + `@storybook/addon-a11y`).

### 8.1 Commands & Toolbar Controls
- **Interactive Dev Catalog:** `make storybook` (launches `http://localhost:6006`)
- **Static Production Build:** `make storybook-build` (emits `storybook/storybook-static/`)
- **100% Coverage Gate:** `make check-storybook` (`node scripts/check_storybook_coverage.mjs`)
- **Live Toolbar Switchers:** Every story supports instant switching across all **8 WCAG themes** (`obsidian`, `light`, `warm-sepia`, `midnight-slate`, `okabe-ito`, `high_contrast`, `okabe-ito-light`, `high_contrast_light`), **EN / RU locale**, and **90%–130% font scale** alongside the live `axe-core` Accessibility panel.

### 8.2 Catalog Taxonomy (`storybook/stories/`)
1. **`Foundations/`** — Live `design/tokens.json` palette/spacing/radii/z-index swatches, typography specimens, full searchable `icons.svg` sprite catalog, and the 12-cell Chronicle visual grading matrix.
2. **`UI Kit/`** — `100%` of exported primitives in `internal/webui/assets/js/ui_kit.js` (`button`, `dangerButton`, `lockedAction`, `gatedActionButton`, `badge`, `kpi`, `card`, `emptyState`, `segmentedControl`, `horizonBar`, `infoPopover`, `meterSegments`, `modalShell`, `ensureModalDialog`, `submitModalCommand`, `renderPreviewSummaryHTML`, `openAmountPickerModal`, `confirmDialog`, `resolveText`, `svgIcon`).
3. **`Shell & Patterns/`** — Topbar, primary/sub-nav tabs, `.unlock-dot`, bottombar, planned queue, HUD/Dossier, Vitals + 5-tab Inspector, Regime Banner, Notifications Drawer, Active Processes, Timelines, Command Palette, Main Menu, Save/Load Manager, forms, tables, and toasts.
4. **`Data Visualizations/`** — `100%` of visual builders in `internal/webui/assets/js/render_viz.js` (Sparkline, Trajectory, Cashflow Waterfall/Sankey, Balance Sheet Donut, 186-Country Vector World Map, Family Tree, Timeline DAG, FIRE Curve, Gompertz Survival, Typology Emblem, Village Diorama, Shareable Life Card, Aging Portrait, Printable Life Album).
5. **`Domain Panels/`** — `100%` of domain views and transactional modal launchers across `Story`, `Life`, `Money`, `World`, `People & Power`, `Capital`, `Launch`, `Packs`, and `Tools`.

### 8.3 Mandatory Usage & Support Rules
1. **Check Storybook Before Implementing UI:** Before authoring new markup or CSS, inspect the relevant section in `storybook/stories/` to reuse existing `ui_kit.js` and `render_viz.js` primitives.
2. **Never Ship Uncovered Components:** Adding any exported UI component/renderer/modal to `internal/webui/assets/js/{ui_kit,render_*}.js` without a matching `.stories.js` entry fails `make check-storybook` in CI.
3. **Keep Stories Synced With Code Changes:** Whenever props, layout classes, icons, or tokens change, update the affected story and verify both `Light` and `Obsidian Dark` themes in EN and RU plus `make storybook-build`.
