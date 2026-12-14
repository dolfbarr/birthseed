# Worldline UI/UX Design Specification & Google Stitch Prompt Engineering Pack

- **Target Archive Path:** `docs/design/GOOGLE_STITCH_TUI_DESIGN_PROMPT.md`
- **Primary Target:** Worldline Bubble Tea TUI (`internal/tui/`, `v1.0.0` GA baseline + `v1.0.1` / `v1.0.2` / `v1.1.0` planned views & UI-Kit unification)
- **Secondary Target:** Next-Gen Web / Desktop Companion Client bound to `internal/sim/wire` ([`ADR-0002-storage-i18n-wire.md`](../architecture/ADR-0002-storage-i18n-wire.md))
- **Codebase Anchors Verified:** `internal/tui/{styles,icons,hud,desk,drawer,actions_hub,widgets,cashflow_view,model,views,views_v01b,items_view,modals,education_modal,family_tree_modal,settings_modal,viewport_pane,layout_test}.go`, `tools/tuishot/{main,ansi_svg,png_render}.go`, `packs/core/locale/{en,ru}.yaml`, `docs/design/{VISUAL_GUIDELINES,TUI_CRAFT_AND_READABILITY_SPEC,ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT,V101_QOL_PORTFOLIO_MEMORIAL_LIFESTYLE_SPEC,V102_VITAL_STATUS_DIAGNOSTICS_SPEC}.md`

---

## Section 1: Google Stitch Prompting Strategy for TUI Systems

### 1.1 Verified Google Stitch Capabilities & Prompting Mechanics

Google Stitch ([`stitch.withgoogle.com`](https://stitch.withgoogle.com), documentation at [`stitch.withgoogle.com/docs`](https://stitch.withgoogle.com/docs)) is Google Labs' Gemini-powered AI-native UI design canvas (launched May 2025; expanded March 2026 with an infinite canvas, "vibe design" agent steering, multi-screen flow generation, variants, and `DESIGN.md` synchronization via [`google-labs-code/design.md`](https://github.com/google-labs-code/design.md) and [`google-labs-code/stitch-skills`](https://github.com/google-labs-code/stitch-skills)).

Official Stitch documentation and engineering workflows establish five operational rules:

1. **Four-Part Foundation Formula:** Structure every screen prompt explicitly as **Platform & Surface** + **Product Context & User Task** + **Theme / Aesthetic Guardrails** + **Exact Content & Layout Blocks** (plus optional reference screenshot from `dist/google_stitch_refs/*.png` or `docs/playthroughs/screenshots/*.png`).
2. **Hard Constraint Locking via `DESIGN.md`:** Stitch treats an imported `DESIGN.md` (YAML front matter for exact tokens + Markdown body for usage rules and anti-patterns) as a persistent hard-constraint dictionary across all generated screens (`Settings -> Design System -> Import DESIGN.md`), preventing spacing, typography, and border-radius drift during multi-screen generation.
3. **Generate -> Observe -> Revise Loop (One Major Change Rule):** Never ask Stitch to simultaneously redesign layout geometry, swap theme polarity, and rewrite component density in a single refinement pass. Lock structure first, extract/lock the Design System (`Modify -> Design System -> Create from selected screen` or import `DESIGN.md`), then iterate one structural or stylistic variable at a time using **Targeted Annotations** on isolated components.
4. **Variants for Polarity & Accessibility Audits:** Use Stitch's **Generate Variants** workflow to fork a locked screen into alternate visual modes (Dark -> Light -> Okabe-Ito Colorblind-Safe) without altering DOM/grid topology.
5. **Multimodal Grounding with `tuishot` Reference PNGs:** Uploading actual Worldline headless PNGs from `dist/google_stitch_refs/` (e.g., `03_life_desk_main_en_120x36.png`, `08_markets_pro_sparklines_en_120x36.png`, `14_modal_actions_hub_en_120x36.png`) alongside a structured prompt anchors Stitch's Gemini vision path to true character-grid proportions far more reliably than prose alone.

### 1.2 Anti-SaaS Drift Playbook (Enforcing Strict Terminal Fidelity)

Left unconstrained, generative UI tools drift toward generic rounded SaaS cards (`border-radius: 16px`), soft drop shadows, pastel pill clouds, generous 32px whitespace padding, hero illustrations, and proportional sans-serif marketing copy. Every Worldline TUI prompt MUST enforce these hard counter-constraints:

- **Surface Declaration:** Declare `"Desktop terminal emulator window (1184×778 px viewport representing a strict 120×36 monospaced character cell grid)"` — never `"web app"` or `"SaaS dashboard"` (except in Prompt #6).
- **Zero Web Ornamentation:** Explicitly ban drop shadows, box-shadow blur, glassmorphism, backdrop-filter, gradients, avatars, stock icons, rounded SaaS buttons, floating action buttons, and marketing copy.
- **Strict Character-Grid Geometry:** Specify uniform monospaced glyph advance (`9.6×20 px` cell ratio matching `tools/tuishot/ansi_svg.go:16-18`), `1px` box-drawing hairline borders (`╭─╮│╰─╯`) strictly on outer columns and Layer-1 modals (max 2 visual border levels; zero nested boxes per `docs/design/VISUAL_GUIDELINES.md:9-11`), and `┃ ` 1-cell vertical left-rail accents (`internal/tui/widgets.go:212-254`) for sub-cards.
- **Keyboard-First Chrome with Mouse Hit-Box Affordances:** Represent interactive controls as bracketed monospaced command tokens (`[Space]`, `[1x][2x][4x]`, `[/ Actions]`, `[Tab: Minimize]`) rather than web `<button>` capsules, with fixed-width cursor prefixes (`"> "` vs `"  "`) and selection highlight bars (`#1E293B` dark / `#DBEAFE` light) so cursor movement never causes horizontal shift.
- **Information Density Discipline:** Mandate Bloomberg-terminal / institutional ledger scannability: right-aligned tabular numerals, `lipgloss/table` borderless header-rule tables (horizontal header divider only, zero vertical column rules), and 8-subcell Unicode block meters (`▏▎▍▌▋▊▉█` + `░`) and sparklines (`▁▂▃▄▅▆▇█`).

### 1.3 Multi-Screen & Polarity Execution Sequence in Stitch

Execute the prompt pack in this exact order inside a single Google Stitch project:

1. **Step 0 — Import `DESIGN.md`:** Open `Settings -> Design System -> Import DESIGN.md` and paste the machine-readable manifest in §1.4 below.
2. **Step 1 — Anchor Screen (Dark Baseline):** Paste **Master Prompt #1** (`[1] Life Desk`, `120×36` Wide Dark) + attach `03_life_desk_main_en_120x36.png` (`docs/playthroughs/screenshots/02_desk_en_120x36.png`).
3. **Step 2 — Lock Design System:** Select the approved Screen #1 frame -> `Modify -> Design System -> Create from selected screen` (or confirm imported `DESIGN.md` binding).
4. **Step 3 — Polarity & Accessibility Variants:** Run **Generate Variants** on Screen #1 twice:
   - *Variant A (Light Terminal Polarity):* Swap only canvas/chrome/text/border tokens to Light Palette (`#F8FAFC`/`#FFFFFF` bg, `#0F172A` text, `#0369A1` accent, `#DBEAFE` selection, zero dark-slate bars on light background per `VISUAL_GUIDELINES.md:12-15`).
   - *Variant B (Okabe-Ito Colorblind-Safe Dark):* Swap only semantic tokens (`#56B4E9` Positive, `#F0E442` Warning, `#FF7A3D` Negative, `#D68FB5` Accent) and verify all non-color secondary cues (`▲`/`▼`, `[ON]`/`[OFF]`, `[!]`, `[OVERLOAD]`).
5. **Step 4 — Sequential Domain Screens (#2–#5):** With the locked Design System active, generate **Prompt #2** (`[2] Career & Money`), **Prompt #3** (`[3] People & World`), **Prompt #4** (`Actions Hub & Unified Modal Kit`), and **Prompt #5** (`Status Causality Inspector [W]`) one per turn alongside matching PNG references. Use `Modify -> Update to Latest Design System` if any token is refined globally.
6. **Step 5 — Companion Evolution (#6):** Branch into a separate Stitch canvas section or variant project for **Prompt #6** (`Next-Gen Web / Desktop Companion`), carrying over exact color tokens and density rules while relaxing the strict character grid into a hybrid monospaced-data + proportional-prose desktop layout.

### 1.4 Turnkey `DESIGN.md` Manifest for Stitch Import

Copy and paste directly into Google Stitch (`Settings -> Design System -> Import DESIGN.md`) before running Prompts #1–#6:

```markdown
---
version: "alpha"
name: "Worldline TUI Precision Dark"
description: "Monospaced institutional life-and-macro simulation terminal design system (Bubble Tea / Lipgloss v1.1.1 parity)."

colors:
  canvas: "#0B1120"
  chrome: "#111827"
  surface-elevated: "#0F172A"
  surface-selected: "#1E293B"
  surface-pill-muted: "#1E293B"
  border-hairline: "#334155"
  border-modal: "#38BDF8"
  border-interrupt: "#F87171"
  text-primary: "#E2E8F0"
  text-selected: "#F8FAFC"
  text-label: "#94A3B8"
  text-muted: "#94A3B8"
  text-locked: "#94A3B8"
  brand-bg: "#0EA5E9"
  brand-fg: "#0B1120"
  accent: "#38BDF8"
  positive: "#4ADE80"
  rail-positive: "#34D399"
  warning: "#FBBF24"
  negative: "#F87171"
  critical-bg: "#EF4444"
  critical-fg: "#0B1120"
  scroll-rail: "#334155"
  scroll-thumb: "#94A3B8"

typography:
  terminal-base:
    fontFamily: "DejaVu Sans Mono, JetBrains Mono, Fira Code, monospace"
    fontSize: "15px"
    fontWeight: "400"
    lineHeight: "20px"
  terminal-bold:
    fontFamily: "DejaVu Sans Mono, JetBrains Mono, Fira Code, monospace"
    fontSize: "15px"
    fontWeight: "700"
    lineHeight: "20px"
  window-title:
    fontFamily: "DejaVu Sans Mono, Fira Code, monospace"
    fontSize: "13px"
    fontWeight: "400"
    lineHeight: "18px"

rounded:
  none: "0px"
  window: "10px"

spacing:
  cell-x: "9.6px"
  cell-y: "20px"
  gutter: "9.6px"
  canvas-pad-x: "16px"
  canvas-pad-y: "14px"

components:
  panel-box:
    backgroundColor: "{colors.canvas}"
    borderColor: "{colors.border-hairline}"
    borderWidth: "1px"
    rounded: "{rounded.none}"
    padding: "0px 9.6px"
  modal-box:
    backgroundColor: "{colors.canvas}"
    borderColor: "{colors.border-modal}"
    borderWidth: "1px"
    rounded: "{rounded.none}"
    padding: "20px 19.2px"
  selected-row:
    backgroundColor: "{colors.surface-selected}"
    textColor: "{colors.text-selected}"
  brand-badge:
    backgroundColor: "{colors.brand-bg}"
    textColor: "{colors.brand-fg}"
    padding: "0px 9.6px"
  critical-pill:
    backgroundColor: "{colors.critical-bg}"
    textColor: "{colors.critical-fg}"
    padding: "0px 9.6px"
---

# Worldline Design System Rules

## Visual Philosophy
- Institutional financial & macro life-simulation terminal inspired by Bloomberg Terminal, Linear command palettes, and modern Charmbracelet Lipgloss TUIs.
- Strict monospaced character-cell grid (`9.6px × 20px` per cell). Every column, numeric delta, sparkline, and gauge aligns strictly to character columns.
- Zero web SaaS ornamentation: no drop shadows, no blur/glassmorphism, no rounded pill buttons, no gradients, no illustrations, no proportional sans-serif fonts.

## Structural & Accessibility Guardrails
- **Maximum 2 Visual Borders:** Outer hairline box borders (`╭─╮│╰─╯` in `{colors.border-hairline}`) ONLY on primary top-level panes and Layer-1 modals. Never nest a bordered box inside another bordered box.
- **Borderless Tables & Left-Rail Sub-Cards:** Inside panes and modals, separate data using subtle horizontal rules (`─`), borderless header-rule tables (no vertical column bars), and 1-cell colored vertical left rails (`┃ `) for callouts/cards.
- **Zero Layout Shift:** Reserve fixed widths for cursor prefixes (`"> "` vs `"  "`), 4-cell HUD gauges (`████`), and scroll rails (`│`/`┃`).
- **Non-Color Secondary Cues:** Every semantic color MUST pair with a shape, sign, or text cue (`▲`/`▼`, `+`/`-`, `[ON]`/`[OFF]`, `[!]`, `[OVERLOAD]`, `[Ready]`/`[Locked]`).
- **Cyrillic Expansion Headroom:** All labels, tabs, and action bars must leave 25–35% horizontal margin to accommodate Russian localization without clipping numeric vitals.
```

---

## Section 2: Worldline Visual Identity & Unified Design System Tokens

### 2.1 Complete Adaptive Color & Accessibility Token Matrix

Verified directly against `internal/tui/styles.go:72-162`, `tools/tuishot/ansi_svg.go:12-15`, `docs/design/VISUAL_GUIDELINES.md:12-25`, and `docs/design/ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md:11-39`:

| Semantic Token (`Theme.*`) | Default Dark (`#0B1120` bg) | Default Light (`#F8FAFC`/`#FFFFFF` bg) | Okabe-Ito Colorblind (Light / Dark) | High-Contrast AAA `>=7:1` (Light / Dark) | `NO_COLOR` Typographic Style | Usage Contract |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `CanvasBG` / `ChromeBG` | `#0B1120` / `#111827` | `#F8FAFC` / `#E2E8F0` | `#FFFFFF` / `#0B1120` | `#FFFFFF` / `#000000` | Terminal default | Viewport canvas & window title bar (`tuishot/ansi_svg.go:13-14`) |
| `Brand` (fg on bg) | `#0B1120` on `#0EA5E9` | `#FFFFFF` on `#0369A1` | `#FFFFFF` on `#8C2D62` / `#0B1120` on `#D68FB5` | `#FFFFFF` on `#004488` / `#000000` on `#7DD3FC` | `Bold` | `WORLDLINE` HUD Line 1 badge, Wizard step header |
| `Accent` (`PanelTitle`, `Badge`, `TabActive`, `ModalBox`) | `#38BDF8` | `#0369A1` | `#8C2D62` (7.8:1) / `#D68FB5` (7.2:1) | `#004488` (9.9:1) / `#7DD3FC` (12.8:1) | `Bold` (`+Underline` on active tab/badge) | Panel headers, active top tab underline, interactive hotkey badges, Layer-1 modal frame |
| `Value` / `CharName` | `#E2E8F0` (bold on `CharName`) | `#0F172A` | `#0F172A` / `#E2E8F0` | `#000000` / `#FFFFFF` | Regular / `Bold` | Primary data values, character identity, active table cells |
| `Label` / `TableHeader` / `TabIdle` | `#94A3B8` | `#475569` | `#475569` / `#94A3B8` | `#1E293B` / `#E2E8F0` | `Bold` (`+Underline` on `TableHeader`) | KV keys, borderless table headers, inactive top tabs |
| `Muted` / `Footer` | `#94A3B8` | `#64748B` | `#475569` / `#94A3B8` | `#334155` / `#CBD5E1` | Regular | Timestamps, secondary provenance, global footer hints |
| `Locked` *(audited AA fix)* | `#94A3B8` *(was `#64748B`, 3.75:1)* | `#475569` *(was `#94A3B8`, 2.53:1)* | `#475569` / `#94A3B8` | `#475569` (7.6:1) / `#94A3B8` (7.0:1) | Regular *(drop `Faint`)* | Underage `(18+)` tab, ineligible actions, disabled bar buttons |
| `Positive` / `RailPositive` | `#4ADE80` / `#34D399` | `#15803D` / `#15803D` | `#0072B2` (5.2:1) / `#56B4E9` (7.7:1) | `#005A32` (8.3:1) / `#86EFAC` (14.9:1) | `Bold` | Inflows, promotions, healthy gauges, Success left rail (`┃ `), `[Ready]` |
| `Warning` / `RailWarning` | `#FBBF24` | `#B45309` | `#8C5300` (6.2:1) / `#F0E442` (13.5:1) | `#7A4100` (7.9:1) / `#FDE047` (16.2:1) | `Bold + Italic` | Stress `50–74`, BW overload, expiring opps, `[Need $X]`, Caution rail |
| `Negative` / `RailNegative` / `IntrBox` | `#F87171` | `#B91C1C` | `#B83A00` (5.8:1) / `#FF7A3D` (6.9:1) | `#990000` (8.9:1) / `#FCA5A5` (10.3:1) + `Underline` | `Bold + Underline` | Health `<40`, Stress `>=75`, deficits, Failure left rail, Interrupt border |
| `Critical` (fg on bg) | `#0B1120` on `#EF4444` | `#FFFFFF` on `#B91C1C` | `#FFFFFF` on `#B83A00` / `#0B1120` on `#FF7A3D` | `#FFFFFF` on `#990000` / `#000000` on `#FCA5A5` | `Bold + Reverse` | Pending interrupts (`! N`), Emergency Housing, Incarcerated, Active Disaster |
| `Selected` (fg on bg) | `#F8FAFC` on `#1E293B` | `#0F172A` on `#DBEAFE` | `#0F172A` on `#DBEAFE` / `#F8FAFC` on `#1E293B` | `#FFFFFF` on `#000000` / `#000000` on `#FFFFFF` | `Reverse` | Active cursor row, active sub-tab, active speed pill `[2x]`, active Focus |
| `SectionHeader` | `#E2E8F0` bold | `#1F2937` bold | `#0F172A` / `#F8FAFC` bold | `#000000` / `#FFFFFF` bold | `Bold` | Modal & panel section headings (`1. GUARANTEED EFFECTS`, `Monthly Budget`) |
| `PillMuted` (fg on bg) | `#94A3B8` on `#1E293B` | `#475569` on `#E2E8F0` | `#334155` on `#E2E8F0` / `#CBD5E1` on `#1E293B` | `#000000` on `#E2E8F0` / `#FFFFFF` on `#1E293B` | `[text]` | Execution-time pill (`[◷ 1 mo]`), metadata chips |
| `Rule` / `PanelBox` / `ScrollRail` | `#334155` | `#CBD5E1` | `#CBD5E1` / `#334155` | `#475569` / `#64748B` | Plain `─` / `│` | Outer panel borders, horizontal rules, scroll track |
| `ScrollThumb` | `#94A3B8` | `#64748B` | `#475569` / `#94A3B8` | `#000000` / `#FFFFFF` | `Bold` `#` | Active viewport scroll thumb (`┃` Unicode, `#` ASCII) |

### 2.2 Typography, Character Grid & Responsive Breakpoints

- **Font Stack & Cell Geometry (`tools/tuishot/ansi_svg.go:16-22, 63`, `png_render.go:29-78`):** `DejaVu Sans Mono`, `JetBrains Mono`, `Fira Code`, `monospace`; `15px` font on `9.6px × 20.0px` character cells (`~0.48` width-to-height aspect ratio). All numeric tables enforce strict monospaced tabular alignment.
- **Responsive Viewport Breakpoints (`internal/tui/model.go:66-81, 4277-4286`):**
  1. **Wide (`>= 120×36`, pixel canvas `1184×778`):** Full 2-column primary layout (e.g., `[1] Life` `37%` left / `63%` right) + optional docked right `[i]` Inspect Drawer (`34` cells wide; `30` cells at `100..115` cols, `model.go:4280-4285`). Full HUD Line 1 `(Life Stage)` + wide gauges + full footer hints.
  2. **Standard (`100×30`, pixel canvas `992×658`):** 2-column primary layout (minimum `leftW=36`, `rightW=42` per `desk.go:984-992`); opening docked `[i]` drawer shrinks `mainW < 100` (`bodyCompact = true`), gracefully collapsing main body to single-column stacked view alongside the docked drawer. HUD Line 1 omits `(Life Stage)` below `108` cols (`hud.go:29`) and shortens `[Graph]` below `114` cols (`hud.go:86`).
  3. **Compact (`80×24`, pixel canvas `800×538`):** Single-column stacked layout. `[1] Life` compresses Character Profile into a 2-line top summary strip (`desk.go:952-982`), HUD Line 2 drops 4-cell gauges to compact numeric vitals (`hud.go:454-477`), `[i]` Drawer opens as a centered overlay (`drawer.go:131-144`), and modals switch to `Padding(0, 1)` (`modals.go:479-482`) to maximize body viewport height.
  4. **Minimum Guard (`< 80×24`):** Centered `RenderTooSmallGate` resize prompt with zero overflow or panics (`model.go:4144-4147`).

### 2.3 Hairline Frame Discipline, Primitives & Three-Tier Icons

- **Borderless Data Primitives (`internal/tui/widgets.go`, `viewport_pane.go`):**
  - `PanelBox` (`styles.go:148`): Rounded hairline border (`╭─╮│╰─╯`, ASCII `+--+`), `Padding(0, 1)`, `#334155` dark / `#CBD5E1` light.
  - `ModalBox` (`styles.go:149`): Rounded hairline border `#38BDF8` / `#0369A1`, `Padding(1, 2)` wide (`Padding(0, 1)` compact).
  - `IntrBox` (`styles.go:150`): Rounded hairline border `#F87171` / `#B91C1C` for blocking interrupts/crises.
  - `NewBorderlessTable` (`widgets.go:18-97`): `BorderHeader(true)` only; zero top/bottom/left/right/column borders; degrades to stacked `RenderWrappedKV` below `32` cells.
  - `RenderRailCard` (`widgets.go:213-254`): 1-cell colored vertical bar (`┃ ` Unicode, `| ` ASCII) — zero nested boxes.
  - `NewStyledTree` (`widgets.go:100-121`): `lipgloss/tree` with `tree.RoundedEnumerator` (`├──`, `╰──`) or ASCII (`|--`, `+--`).
  - `RenderMeter` (`widgets.go:152-210`): 8-subcell precision Unicode blocks (`▏▎▍▌▋▊▉█` + `░`) or ASCII (`#`/`-`).
  - `ScrollablePane` (`viewport_pane.go:41-127`): Zero scrollbar overhead when content fits; 1-cell right-edge `│` track + `┃` thumb (`|`/`#` ASCII) only when overflowing.
- **Three-Tier Icon System (`internal/tui/icons.go:40-107`, reconciled with `ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md:81-84`):**
  - **Unicode (Default):** Single-cell BMP glyphs (`>`, `||`, `▲ `, `▼ `, `◇ `, `◷ `, `★ `, `† `, `● `, `▁..█`). Zero emoji or double-width PUA drift.
  - **Nerd Fonts (`--nerd-fonts` / `[V]`):** Patched 2-cell icons with **mandatory trailing ASCII space** preserved in both wide and compact modes (`"󰋑 "`, `"󱐋 "`, `"󰑴 "`, `"󰓎 "`, `"󰇀 "` — fixing `hud.go:53` trailing-space strip).
  - **ASCII (`--ascii` / `TERM=dumb`):** Strict 7-bit printable ASCII (`>`, `||`, `+ `, `- `, `* `, `[+] `, `...` tail, `#`/`-` meters, `|`/`#` scroll rail).

### 2.4 Unified Navigation & 6 Canonical Modal Archetypes (`internal/tui/kit/`)

Worldline's navigation hierarchy (`model.go:24-54, 4141-4266`) consists of **3 top-level views**, **8 logical tabs**, and **39 existing modal/overlay renderers** (+3 upcoming `v1.0.1`/`v1.0.2` modals). To eliminate bespoke modal drift, all 42 overlays consolidate into **6 canonical UI-Kit archetypes**:

| Top-Level View (`Y=2`) | Sub-Tabs (`Y=3`) | Active Logical `Tab` Enum |
| :--- | :--- | :--- |
| `[1] Life` | *(none — direct workspace)* | `TabDesk` |
| `[2] Career & Money` *(locked `<18`)* | `Jobs & Lifestyle` · `My Businesses` · `Markets & Bonds` · `My Stuff & Shop` · `Monthly Cashflow` | `TabCareer`, `TabBusiness`, `TabMarkets`, `TabItems`, `TabCashflow` |
| `[3] People & World` | `People & Family` · `World & Cities` | `TabSocial`, `TabWorld` |

| # | Canonical Kit Archetype | Shared Structural Contract (`kit.DialogShell`) | Worldline Screens Consolidated (39 Current + 3 Planned) |
| :---: | :--- | :--- | :--- |
| **1** | **Command Palette / Fuzzy Search** | Pinned title + `[Esc: Close]` · Live `Search: _` input · Wide 2-pane split (category rail + filtered list) or Compact `2×4` grid · Right-aligned semantic status badge · Bottom notice/block-reason strip | `ActionsHub` (`/`), `GlobalSearch` (`G`) |
| **2** | **Selectable List Picker** | Pinned title + `[Tab: Minimize]` · Filter/summary strip · Scrollable single-line aligned rows (`> ` cursor) · Pinned bottom 2–3 line **Wrapped Selected Detail Footer** · Action bar | `JobSearch`, `Credentials`, `Plans`, `Housing`, `BucketList`, `Travel`, `Wedding`, **`LifestyleModal` (`v1.0.1`)**, **`TradeLiquidationModal` (`v1.0.1`)** |
| **3** | **Multi-Step Wizard** | Pinned `Brand` step header (`Step N/M`) + `[Tab: Minimize]` · Context switcher bar (`[<] Country [>]`) · `ScrollablePane` step body (`lipgloss/tree` or cards) · Pinned `[Back / Next / Confirm]` bar | `EducationModal` (`U` + `v1.1.0` Residency), `MortgageModal` (`M`), `LaunchFork`, `MobilityModal` (`V`) |
| **4** | **Settings / Form Config** | Pinned title (`· unsaved` indicator) + `[Esc: Close]` · 2-column aligned rows (`Label` 42% · `< Value >` 58%) · Live computed preview/FX readout strip · Pinned `[Save / Reset / Close]` footer | `SettingsModal` (`F2`), `AutopilotModal`, **`AutoInvestModal` (`v1.0.1`)**, `DatingModal`, `FinanceModal`, `ContraceptionModal`, `SocialCirclesModal`, `IdentityModal`, `FamilyPlanModal`, `EstateModal`, `CreditModal`, `RetirementModal`, `CrimeModal`, `CivicModal` |
| **5** | **Action Preview / Confirm Dialog** | Pinned title + `[◷ Dur]` pill + `[Tab: Minimize]` · Scrollable middle body (Borderless Guaranteed Effects table, Visual Odds Meter + 2-col Drivers/Penalties, Side-by-side `┃ ` Success/Failure cards) · Pinned `[✓ Confirm/Schedule (Enter)] [Tab] [Esc]` | `ActionPreviewModal`, `OpportunityModal`, `InterruptModal` (`IntrBox`), `DisputeModal` |
| **6** | **Reader / Graph / Diagnostics Viewer** | Pinned title + `[Tab: Minimize]` (when non-terminal) · Sub-section tab strip (`[1]..[4]`) · `ScrollablePane` body (tables, sparklines/charts, trees, or literary prose) · Pinned navigation/export footer | **`StatusInspectorModal` (`W`, `v1.0.2`)**, `FamilyTreeModal`, `JournalGraphModal` (`J`), `TimelineDiffModal` (`D`), `LifeReviewModal`, `MemoirReaderModal`, `EndScreen`, `HelpOverlay` (`?`), `InspectDrawerOverlay` (`i` compact) |

*(Note: `RenderTooSmallGate` at `model.go:4146` remains a standalone minimal `<80×24` guard.)*

### 2.5 Unified Status Badges, Non-Color Secondary Cues & Bilingual Cyrillic Budget

- **Unified Status Badge Vocabulary (`actions_hub.go:522-535`, `hud.go:163-418`):**
  - `[✓ Ready]` (`Positive`), `[! Need $X]` / `[◷ Cooldown]` (`Warning`), `[● In Progress]` (`Badge`), `[✓ Done]` (`Muted`), `[⊘ Age 18+]` / `[⊘ Locked]` (`Locked`), `[! N]` (`Critical`).
- **HUD Line 2 Priority-Shedding Pill Order (`hud.go:163-418, 530-548`):** Numeric vitals (`Health`, `Stress`, `BW`, `Edu`, `Rep`, `Cash`, `Net Worth`) NEVER truncate with `…`. Pills compress to compact glyphs in ascending priority order (`0`: `[Sandbox]`->`[SB]`, `1`: `[Queue: N]`->`[Q:N]`, `BURNOUT`->`BURN`, `2`: `[Auto: Off]`->`[Auto:OFF]`, `3–4`: `[Paused: N]`, `EMERGENCY`, `[! N]`) before any numeric vital shrinks.
- **Footer + Non-Crushing Toast Bar (`model.go:4306-4347`):** Strictly 1 line (`Y=H-1`). Left side renders clickable shortcut hints (`ui.footer.hints` wide / `ui.footer.hints_compact` `<112` cols). Right side reserves `v1.0.0` version tag + bounded transient Toast badge (`maxStatusW = W - hintsW - verW - 5`) styled by severity (`Badge` info, `Positive` saved/invested, `Warning` blocked) so status messages never crush `[?] Help` off-screen.
- **Mandatory Non-Color Secondary Cues (`ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md:17-24`):**
  1. Compact HUD Autopilot pill MUST read `[Auto:ON]` / `[Auto:OFF]` / `[Auto:PAUSE]` (never identical `[Auto]`).
  2. Life Book mode paragraphs MUST carry subtle left-edge tone markers (`▲ ` / `▼ ` or `┃ ` rail) matching Life Story feed cues.
  3. HUD Line 2 threshold breaches MUST show inline severity markers (`HP 34!` / `ST 82!` / `BW 114/100!`) plus `LastDelta` arrows (`▲`/`▼` when `|Diff| >= 0.5` per `V102` §3.3).
  4. World Macro Inflation column MUST append compact regime tags (`7.4%!`, `4.2%~`, `2.1%`).
  5. Probability / Risk / SBLOC LTV meters MUST pair bars with explicit text bands (`86% High`, `48% Med`, `22% Low`).
  6. Disabled action-bar buttons MUST carry a non-color lock marker (`[⊘ S: Sell]`) or bracket dim cue.
  7. Cashflow KPI strip (`cashflow_view.go:93-115`) MUST style each KPI metric independently (`Net/mo +€2,410` positive, `DTI 38%!` warning) rather than tinting the entire line one uniform color.
- **Bilingual EN/RU Cyrillic Expansion Budget (+25–35%):** Russian labels expand width by 25–35% (`Reputation` 10 -> `Репутация` 9, `Monthly Cashflow` 16 -> `Денежный поток` 14, `Actions` 7 -> `Действия` 8, `Settings` 8 -> `Настройки` 9, `Comfortable` 11 -> `Комфортный` 10, `Opportunities` 13 -> `Возможности` 11, `University Enrollment` 21 -> `Поступление в вуз` 17, `Job Application` 15 -> `Отклик на вакансию` 18). Every horizontal chrome row reserves `>= 15%` slack in EN (`>= 30%` on `120×36` wide frames) and uses `ansi.Wrap` (never `ansi.Wordwrap`) inside `ScrollablePane` bodies.

---

## Section 3: Master Copy-Paste Prompt #1 — Core Design System & `[1] Life Desk` Main Workspace

> **Stitch Workflow Note:** Import the §1.4 `DESIGN.md` first, attach `dist/google_stitch_refs/03_life_desk_main_en_120x36.png` (`docs/playthroughs/screenshots/02_desk_en_120x36.png`) as a layout reference, then paste the prompt block below verbatim. Once generated, select the frame and click **Modify -> Design System -> Create from selected screen** (or verify `DESIGN.md` lock) before running Prompts #2–#5.

```text
Design a desktop terminal emulator UI mockup (1184×778 px viewport representing a strict 120×36 monospaced character-cell grid) for WORLDLINE, an institutional-grade real-world life, personal finance, and macroeconomic simulation TUI built with Go Bubble Tea and Lipgloss.

VISUAL SYSTEM & HARD ANTI-SAAS CONSTRAINTS:
- Render as an authentic modern Linux/macOS terminal window: dark obsidian canvas (#0B1120), subtle top window bar (#111827, 30px tall, window title "worldline — [1] Life Desk [en 120x36]"), 16px horizontal padding, 14px vertical padding.
- 100% monospaced typography everywhere ("DejaVu Sans Mono" or "JetBrains Mono", 15px on strict 9.6×20px character cells). Zero proportional sans-serif fonts, zero drop shadows, zero glassmorphism, zero gradients, zero web cards, zero avatars, zero marketing copy.
- Maximum two visual border levels: crisp 1px box-drawing hairline borders (╭─╮│╰─╯ in #334155) ONLY around primary top-level panes, and #38BDF8 border around the docked right-hand Inspector Drawer. Never nest a bordered box inside another bordered box. Inside panes, use only clean typography, horizontal hairline rules (─), and 1-cell vertical scroll rails (│ track in #334155, ┃ thumb in #94A3B8).
- Semantic color palette (WCAG AA >= 4.5:1 on #0B1120): Accent/Headers/Active Tab #38BDF8; Primary Text #E2E8F0; Labels/Muted #94A3B8; Brand Badge #0B1120 text on #0EA5E9 background; Selected Row #F8FAFC text on #1E293B background; Positive #4ADE80; Warning #FBBF24; Negative #F87171; Critical #0B1120 text on #EF4444 background.
- Every color signal MUST include a non-color secondary cue (▲/▼, +/-, !, [ON]/[OFF], or explicit prefix).

EXACT 3-LINE TOP HUD (Rows 1–3, zero line wrapping):
- Line 1 (Identity & Time): Left: solid #0EA5E9 badge " WORLDLINE " followed by "2027-07 · Age 28 (Adult) · Berlin". Right-aligned bracketed clickable terminal controls: "[> Playing]" (#4ADE80) "[1x]" (#94A3B8) "[2x]" (selected #F8FAFC on #1E293B) "[4x]" (#94A3B8) "[C:1m]" (#38BDF8) "[Graph]" (#38BDF8) "[EN]" (#38BDF8).
- Line 2 (Vitals & Status Pills): Left: "Health ████ 84" (#4ADE80 bar + value, clickable), "Stress ██░░ 42 ▲" (#4ADE80 bar + subtle delta), "BW 68/100" (#E2E8F0), "Edu 76" (#4ADE80), "Rep +32" (#4ADE80), "Cash €18.4K" (#E2E8F0), "NW $214.5K" (#4ADE80). Right-aligned priority pills: "[Auto:ON]" (#4ADE80) "[Queue: 1]" (#38BDF8) "[Paused: 1]" (#FBBF24).
- Line 3 (3-View Navigation Bar): Left: "[1] Life" (bold #38BDF8 underlined active tab), "   [2] Career & Money" (#94A3B8), "   [3] People & World" (#94A3B8). Right-aligned: "[/ Actions]" (#38BDF8) "[F2 Settings]" (#94A3B8).

MAIN WORKSPACE BODY (Rows 4–35, 3-Pane Wide Layout with Docked [i] Inspector Drawer Open):
1. LEFT COLUMN (~32 cells wide, vertically split into 2 hairline #334155 PanelBoxes):
   - Top Box "About You" (#38BDF8 title, scrollable with subtle right-edge │/┃ rail):
     - Bold identity: "Lukas Weber" (#E2E8F0 bold), "German · Berlin, Germany", "Middle Class · Born in Berlin" (#94A3B8).
     - Occupation (#4ADE80): "Senior Software Engineer (Regional Remote)".
     - Key-value rows (label #94A3B8, value wrapped cleanly with hanging indent):
       "Degrees: Bachelor (CS & IT · Software Eng.)"
       "Traits: Curious, Disciplined"
       "Health: Healthy · Bio 27.4"
       "Hobbies: Running (Club, 64, 4 BW)"
     - Section header "Monthly Budget" (#E2E8F0 bold):
       "Income: €7,450/mo (Tax: -€2,380)"
       "Passive: +€420/mo" (#4ADE80)
       "Housing: Rent · 1BR Apartment" (#38BDF8)
       "Rent & Food: -€2,660/mo"
       "Monthly Net: +€2,830/mo" (#4ADE80)
       "Lifestyle: [Comfortable]" (#38BDF8 clickable bracket pill)
     - Section header "Current Focus" (#E2E8F0 bold) — 5 fixed-width clickable radio rows:
       "  Recover" (#94A3B8)
       "  Upskill" (#94A3B8)
       "● Grind Career (+career, +stress)" (selected #F8FAFC on #1E293B)
       "  Network" (#94A3B8)
       "  Scout Deals" (#94A3B8)
   - Bottom Box "◇ World News" (#38BDF8 title, ~8 rows tall):
     - Two wrapped 2-line news bullets with hanging indent and right scroll rail:
       "• 2027-07 · Eurozone CPI cools to 2.1%; ECB holds rate at 3.0%."
       "• 2027-05 · AI Infrastructure wave accelerates in DEU & USA (+14% tech hiring)."

2. CENTER COLUMN (~51 cells wide, full-height hairline #334155 PanelBox):
   - Header row: Left "Life Story" (#38BDF8 bold); Right "[Log | Book · B] [Graph · J]" (#38BDF8).
   - Scrollable Narrative Chronicle feed (top 65% of box, 1-cell │/┃ rail on right):
     - "▲ 2027-07 · Career — Promoted to Senior Software Engineer at Helion Systems (+€1,150/mo)." (#4ADE80)
       "   Driven by strong CS specialization match and 42m tech track experience." (#94A3B8)
     - "▲ 2027-05 · Money — Auto-Invest allocated €420 (15% net income) into DEU Index ETF." (#4ADE80)
     - "  2027-04 · People — Dinner with Hannah Weber (Sister) strengthened family trust to 84%." (#E2E8F0)
     - "▼ 2027-02 · Health — Mild winter flu reduced monthly efficiency (-8%) for 1 month." (#F87171)
   - Horizontal rule (─) anchoring bottom "◷ Planned Queue (1) — click to cancel" (#38BDF8):
     - "  1. Apply: Staff Software Engineer (1 mo)  [✕]" (#38BDF8)
   - Horizontal rule (─) anchoring bottom "★ Opportunities (2) · [Paused: 1]" (#38BDF8):
     - "> [Paused] Direct Lifestyle Picker        [Enter: Resume]" (selected #F8FAFC on #1E293B)
     - "  [Career · R5] Staff Engineer Lead   €0 · 3 mo" (#E2E8F0)

3. RIGHT DOCKED PANEL (~34 cells wide, full-height #38BDF8 ModalBox border — "[i] Details Inspector"):
   - Header: "Details Inspector" (#38BDF8 bold), subtitle "Vital & Status Summary" (#38BDF8), horizontal rule (─).
   - Scrollable body with clean hanging-indent KV pairs:
     - Section "Vital Drivers (Live)" (#E2E8F0 bold):
       "Health: 84 -> 84 (+0.2/mo)" (#4ADE80)
       "  + Running hobby (+0.2/mo)" (#4ADE80)
       "  - Mild work strain (-0.0/mo)" (#94A3B8)
       "Stress: 42 -> Eq. 44" (#4ADE80)
       "  + Grind Career (+9.0)" (#FBBF24)
       "  - Passive buffer (-22%)" (#4ADE80)
       "Bandwidth: 68 / 100 (OK)" (#E2E8F0)
       "Efficiency: 1.00x (Optimal)" (#4ADE80)
       "[W: Full Status Diagnostics]" (#38BDF8 clickable cue)
     - Section "Mobility & Languages" (#E2E8F0 bold):
       "Passports: DEU"
       "Tax Res.: DEU"
       "Languages: German C2 · English C1"
   - Pinned bottom line: "[i · Esc] Close" (#94A3B8).

STRICT 1-LINE GLOBAL FOOTER (Row 36):
- Left (#94A3B8): "[Space] Play · [+/-] Speed · [.] Step · [J] Graph · [I] Info · [/] Actions · [F2] Settings · [?] Help"
- Right: compact toast badge "Auto-invested €420" (#38BDF8) + "  v1.0.0" (#94A3B8).
- Preserve ~15% breathing slack on every chrome row so Russian Cyrillic localization fits cleanly without truncating numbers.
```

> **Quick Variant Prompts for Screen #1 (run via Stitch `Generate Variants`):**
> - **Light Polarity Variant:** `"Keep exact 120×36 layout, character grid, and content identical. Switch strictly to Worldline Light Terminal Polarity: canvas #F8FAFC, window bar #E2E8F0, outer borders #CBD5E1, primary text #0F172A, labels #475569, muted #64748B, accent/modal border #0369A1, brand badge #FFFFFF on #0369A1, selected row #0F172A on #DBEAFE, positive #15803D, warning #B45309, negative #B91C1C, critical #FFFFFF on #B91C1C. Zero dark-slate bars on light background."`
> - **Okabe-Ito Colorblind-Safe Variant:** `"Keep exact 120×36 Dark layout and content identical. Remap semantic colors strictly to Okabe-Ito Colorblind-Safe Dark tokens: Positive #56B4E9, Warning #F0E442, Negative #FF7A3D, Critical #0B1120 on #FF7A3D, Accent/Brand #D68FB5. Verify every state retains non-color markers (▲/▼, +/-, [ON]/[OFF])."`

---

## Section 4: Screen-by-Screen Copy-Paste Prompts #2–#6

All five prompts below assume the **Worldline TUI Precision Dark** Design System from Master Prompt #1 is locked in Google Stitch.

### Prompt #2: `[2] Career & Money` (Pro Markets, Portfolio, Cashflow & `v1.0.1` `Sell All` + `Auto-Invest` Config Modal)

```text
Using the locked Worldline TUI Precision Dark design system (1184×778 px, strict 120×36 monospaced grid, #0B1120 canvas, DejaVu Sans Mono / JetBrains Mono, 1px hairline #334155 PanelBoxes, zero web cards or drop shadows), generate Screen #2: View [2] Career & Money — Pro Markets & Portfolio Terminal with an adjacent v1.0.1 Auto-Invest & Batch Liquidation overlay reference.

PERSISTENT 3-LINE HUD (Y=0..2):
- Identical to Screen #1, except Line 3 highlights "[2] Career & Money" as the bold #38BDF8 underlined active tab ("[1] Life" and "[3] People & World" muted #94A3B8).

SUB-TAB BAR (Row 4, clickable inline tabs):
- " Jobs & Lifestyle " (#94A3B8)  " My Businesses " (#94A3B8)  " Markets & Bonds " (selected #F8FAFC on #1E293B)  " My Stuff & Shop " (#94A3B8)  " Monthly Cashflow " (#94A3B8)

CONTEXTUAL ACTION BAR & LIVE AUTO-INVEST RULE STRIP (Rows 5–6):
- Row 5: "[M: Easy Mode]" (#38BDF8)  "[B: Buy: 5 sh]" (#4ADE80)  "[S: Sell / Liquidate]" (#FBBF24)  "[A: Auto-Invest Config]" (#4ADE80)  "[O: Buy Bond]" (#38BDF8)  "[T: 10Y]" (#4ADE80)  "[X: Sell Bond]" (#FBBF24)
- Row 6 (subtle status bar, no box): "Auto-Invest: 15% of monthly net income -> Index ETF (keep 6m reserve: €15,960) · Portfolio: €142.8K · SBLOC LTV: 18% (Safe)" (#94A3B8 labels, #4ADE80 rule active & safe LTV).

MAIN 2-COLUMN WORKSPACE (Rows 7–35):
1. LEFT PANEL (~64% width, hairline #334155 PanelBox, title "Equities & Global Markets (36 Indices)" in #38BDF8):
   - Borderless lipgloss/table (horizontal header divider ─ in #334155 ONLY; zero vertical column borders; right-aligned numeric columns; 10-cell 8-level Unicode sparklines ▁▂▃▄▅▆▇█):
     Headers (#94A3B8 bold): Ticker / Index              Price      Trend        Δ       Qty
     ─────────────────────────────────────────────────────────────────────────────────────
     > DEU DAX Broad Index     €184.20   ▁▂▃▃▄▅▆▆▇█   +3.4%    140   (selected row #F8FAFC on #1E293B)
       USA Global Tech ETF     $412.80   ▂▃▄▅▅▆▇▇██   +5.1%     85   (+5.1% in #4ADE80)
       GLB World Equities      $128.50   ▃▃▄▄▅▅▆▆▆▇   +1.8%    220   (+1.8% in #4ADE80)
       GLB Physical Gold       $245.10   ▄▄▅▅▆▆▆▇▇▇   +0.9%     40   (+0.9% in #4ADE80)
       HELIO Helion Sys (IPO)   €96.40   ▅▆▇▆▅▄▄▃▄▅   -2.4%    500   (-2.4% in #F87171, tag "[Lock 4m]" #FBBF24)
       GLB Crypto Basket       $812.00   ▇█▆▄▃▂▃▅▆▄   -6.8%      -   (-6.8% in #F87171)
   - Bottom pinned 3-line Selected Asset Detail Footer separated by hairline rule (─):
     "DEU DAX Broad Index · Asset Class: Domestic Equity · Vol σ 14.2% · β 1.00 · Yield 2.8% (€1.29/qtr)"
     "Held: 140.0 sh (€25,788) · Max Sellable: 140 sh (100% unlocked · SBLOC Floor OK)"

2. RIGHT COLUMN (~36% width, vertically stacked into 2 hairline #334155 PanelBoxes):
   - Top Box "Sovereign Bonds & Fixed-Term CDs" (#38BDF8):
     - Borderless table (Country | Yield | Tenor | Held):
       "DEU Bunds        3.1%   10Y   €15.0K"
       "USA Treasuries   4.4%   10Y   $10.0K"
       "GBR Gilts        4.2%    5Y       -"
       "Fixed-Term CD    3.8%   12m    €8.0K"
   - Bottom Box "Trade Liquidation & Auto-Invest Config [Preview]" (#38BDF8 modal-accent border demonstrating the v1.0.1 modal design in-context):
     - Section 1 "Sell / Liquidate — DEU DAX (140 sh)" (#E2E8F0 bold):
       "  [1] 1 share (€184)      [2] 25% (35 sh · €6.4K)"
       "  [3] 50% (70 sh · €12.9K)"
       "> [4] Max Sellable (140 sh · €25.8K · Unlocked)" (selected #1E293B)
       "  [5] Sell All Holdings (Excludes 4m IPO Lockup & 50% SBLOC Floor)"
     - Hairline rule (─)
     - Section 2 "Auto-Invest Rule [A]" (#E2E8F0 bold):
       "Target Asset:  < Balanced Index ETF >"
       "Basis:         < Monthly Net Income >"
       "Rate:          < 15% >   Reserve: < 6 months >"
       "Guard: Never drains savings in deficit months." (#4ADE80)

PERSISTENT 1-LINE FOOTER (Row 36):
- Left: "[Space] Play · [+/-] Speed · [.] Step · [J] Graph · [I] Info · [/] Actions · [F2] Settings · [?] Help"
- Right: "Est. CGT: -€1,420 on full exit  v1.0.1"
```

> **Optional Sub-Tab Companion Prompt (`Monthly Cashflow` & `My Businesses`):**
> `"Using the locked Worldline TUI Precision Dark design system (120×36), render two sibling sub-tabs under [2] Career & Money: (A) Monthly Cashflow with clickable action bar ([H: Housing] [C: Credit & Loans] [M: Buy Property] [P: Plans] [R: Pension]), a per-metric color-coded KPI strip ('Net/mo: +€2,830' #4ADE80 · 'Savings: 38%' #4ADE80 · 'Passive Cov: 16%' #E2E8F0 · 'DTI: 24% OK' #4ADE80 · 'Runway: Unlimited' #4ADE80 — never monochrome), and 2 balanced hairline PanelBoxes (Monthly Inflows: Active + Passive vs Monthly Outflows: Taxes & Statutory #FBBF24, Housing & Living #E2E8F0, Debt Service #F87171); (B) My Businesses with left owned-venture ┃ left-rail cards (Revenue, Equity Valuation, Founder Stake %, Co-Founders, Staff, Manager/Self-Run, Pricing/Marketing levers, Own CRE 35% carry, Competitor alert rail in #FBBF24) and right Start New Venture sector & archetype picker."`

---

### Prompt #3: `[3] People & World` (Contacts, `v1.0.1` Memorial w/ Cause of Death, Dynasty Tree & 186-Country Macro)

```text
Using the locked Worldline TUI Precision Dark design system (1184×778 px, strict 120×36 monospaced grid, #0B1120 canvas, DejaVu Sans Mono / JetBrains Mono, 1px hairline borders, zero web cards or drop shadows), generate Screen #3: View [3] People & World showing the People & Family hierarchical kinship tree (including v1.0.1 Memorial Cause of Death) alongside World & Cities 186-Country Macro + Dynasty Tree context.

PERSISTENT 3-LINE HUD (Y=0..2):
- Line 3 highlights "[3] People & World" as the bold #38BDF8 underlined active tab.

SUB-TAB BAR (Row 4):
- " People & Family " (selected #F8FAFC on #1E293B)  " World & Cities " (#94A3B8)

CONTEXTUAL ACTION BAR (Row 5):
- "[G: Spend Time]" (#4ADE80)  "[D: Dating ON]" (#4ADE80)  "[U: Budget]" (#38BDF8)  "[B: Wills]" (#38BDF8)  "[O: Circles]" (#38BDF8)  "[N: Pin ★]" (#38BDF8)  "[A: Romance]" (#4ADE80)  "[V: Gift · €120]" (#38BDF8)  "[F: Dynasty Tree]" (#38BDF8)  "[T: Peers]" (#94A3B8)

MAIN 2-COLUMN WORKSPACE (Rows 6–35):
1. LEFT PANEL (~54% width, hairline #334155 PanelBox, title "Family & Social Network" in #38BDF8, 1-cell │/┃ scroll rail):
   - Rendered using crisp Unicode rounded tree connectors (├──, ╰──, │ in #334155):
     "Lukas Weber (28 · Berlin · Gen 2 · Weber Dynasty)" (#E2E8F0 bold)
     "├── Family & Kin" (#E2E8F0 bold)
     "│   ├── ★ Clara Weber · Spouse · 27 · Trust 91% · Architect · Affluent (€180K)" (#4ADE80)
     "│   ├── Felix Weber · Father · 56 · Trust 82% · Engineer · Upper-Mid (€420K)" (#E2E8F0)
     "│   ╰── Hannah Weber · Sister · 25 · Trust 84% · Resident MD · Modest (€24K)" (#E2E8F0)
     "├── Work, Mentors & Useful" (#E2E8F0 bold)
     "│   ├── ★ Dr. Klaus Brandt · Professor · 61 · Trust 74% · High Reach · Favor +2.5" (#38BDF8)
     "│   ╰── Sofia Lindqvist · VP Eng · 41 · Trust 68% · High Reach · Munich" (#E2E8F0)
     "├── Friends & Circles (BW: 11/100)" (#E2E8F0 bold)
     "│   ╰── Jonas Schulz · Friend · 28 · Trust 62% · FinTech PM · Middle (€65K)" (#E2E8F0)
     "╰── Memorial (Deceased)" (#E2E8F0 bold)
     "    ├── > † Elena Weber · Mother · Age 54 (Deceased 2026 · Cardiovascular)" (selected row #F8FAFC on #1E293B — v1.0.1 explicit cause of death & year!)
     "    ╰──   † Otto Weber · Grandfather · Age 82 (Deceased 2021 · Natural Aging)" (#94A3B8)
   - Note: Every living contact displays explicit occupation + labeled wealth tier/figure (never an unlabeled "$0").

2. RIGHT COLUMN (~46% width, vertically stacked into 2 hairline #334155 PanelBoxes):
   - Top Box "Selected Contact & Memorial Dossier" (#38BDF8):
     - Header: "† Elena Weber" (#E2E8F0 bold) + badge "[Memorial · Gen 1]" (#94A3B8 on #1E293B).
     - Clean wrapped KV pairs:
       "Relationship: Mother (Family)"
       "Status: Deceased (2026) · Age at Death: 54"
       "Cause of Death: Cardiovascular Disease" (#F87171)
       "Heritage: German (100%) · Berlin, DEU"
       "Occupation: Secondary Teacher (Former)"
       "Estate / Legacy: Heirloom Watch (Gen 2, +15% resale)" (#4ADE80)
     - Hairline rule (─) + compact preview strip: "[F: Open 5-Tier Dynasty Tree · Gen 2 · 6 Living / 2 Deceased · 1 Heirloom]" (#38BDF8).
   - Bottom Box "World & Cities Snapshot (186 Countries · 1,116 Cities)" (#38BDF8 — previewing the sibling [World & Cities] sub-tab grammar):
     - Borderless lipgloss/table (Country | Growth | Infl. | Rate | Regime):
       "Germany    +1.8%   2.1%     3.0%   Coalition"
       "USA        +2.6%   2.8%     4.5%   Presidential"
       "Japan      +1.1%   2.4%     0.8%   Parliamentary"
       "Turkey     +3.2%  18.4%!   24.0%   Presidential" ("18.4%!" in #F87171 with non-color "!" cue)
     - Hairline rule (─) + 2 Relocation City Rows showing upfront cost & visa status:
       "  Zurich (CHE) · Avg €6.8K/mo · Move €4,200 · Visa: EU/EFTA Free" (#4ADE80)
       "  Tokyo (JPN)  · Avg €3.9K/mo · Move €5,900 · Visa: Work 68% (B1 JP)" (#FBBF24)

PERSISTENT 1-LINE FOOTER (Row 36):
- Same 1-line global shortcut bar + "v1.0.1".
```

> **Dedicated `FamilyTreeModal` (`[F]`) Sub-Prompt:**
> `"Using the locked Worldline TUI Precision Dark design system (120×36), generate the centered FamilyTreeModal (box width 96 cells, #38BDF8 hairline border, header 'Family Tree & Dynasty Lineage' + '[Tab: Minimize]', summary line 'Dynasty: Weber · Gen 3 · Living: 9 / Deceased: 4 · Heirlooms: 2 (+25%)', tab pills '[1: Family Tree]' active vs '[2: Dynasty Lineage (3)]', scrollable 5-tier kinship list: Grandparents / Parents & Aunts-Uncles / Protagonist, Spouse & Siblings / Children / Grandchildren with age, living/deceased + cause of death, occupation, heirloom badge, and clickable Inspect action)."`

---

### Prompt #4: `Actions Hub (/)` Command Palette & Unified Modal Kit (Wizard, Direct Lifestyle Picker & Action Preview)

```text
Using the locked Worldline TUI Precision Dark design system (1184×778 px, strict 120×36 monospaced grid, #0B1120 canvas, DejaVu Sans Mono / JetBrains Mono, 1px hairline borders, zero web cards or drop shadows), generate a 2×2 architectural design-sheet showcase (each frame strictly honoring terminal cell geometry) demonstrating Worldline's Actions Hub (/) Command Palette plus the 3 primary UI-Kit modal archetypes:

FRAME A (Top-Left, primary hero scale — 108×26 centered modal): "Actions Hub (/) — Command Palette Archetype"
- Outer hairline #38BDF8 ModalBox over dimmed #0B1120 backdrop.
- Header: "Actions Hub" (#38BDF8 bold) left; "[Esc: Close]" (#94A3B8) right.
- Row 2 Search Input: "Search: " (#38BDF8) + "med_" (#E2E8F0 bold cursor block) with live result count "· Search Results (4)" OR category browse mode.
- Horizontal rule (─).
- 2-Pane Split separated by a single vertical hairline " │ " (#334155):
  - Left Rail (31 cells, 8 categories with right-aligned ready counts):
    "  [1] Daily & Wellness     (6)" (#E2E8F0)
    "> [2] Career & Education   (5)" (selected #F8FAFC on #1E293B)
    "  [3] Business & Hustles   (3)" (#E2E8F0)
    "  [4] Money & Property     (7)" (#E2E8F0)
    "  [5] People & Family      (8)" (#E2E8F0)
    "  [6] Mobility & Travel    (4)" (#E2E8F0)
    "  [7] Legal, Crime & Civic (3)" (#E2E8F0)
    "  [8] Tools & Timelines    (5)" (#94A3B8)
  - Right List (action rows with unified right-aligned semantic status badges):
    "> Enroll in University [U] · 19 Faculties         [✓ Ready]" (selected #1E293B, badge #4ADE80)
    "  Apply for Jobs [H] · Active Search               [✓ Ready]" (#E2E8F0, badge #4ADE80)
    "  Apply: Medical Residency [v1.1]                  [⊘ Need MD]" (#94A3B8, badge #94A3B8)
    "  Take Professional License Exam [L]        [1m]   [! Need €1.2K]" (#94A3B8, badge #FBBF24)
    "  Publish Research Paper · Tech Wave +8%    [3m]   [● In Progress]" (#94A3B8, badge #38BDF8)
- Horizontal rule (─) + Bottom Notice Footer:
  "Requires primary Medical Doctor (MD) degree & licensed_md credential." (#FBBF24 warning context for blocked row).

FRAME B (Top-Right — 84×26 modal): "Action Preview & Confirm Archetype (modals.go 5-Zone Redesign)"
- Outer hairline #38BDF8 ModalBox.
- Zone 1 Pinned Header: "Job Application — Staff Software Engineer" (#38BDF8 bold) | right pills "[◷ 1 mo]" (#94A3B8 on #1E293B) "[Tab: Minimize]" (#38BDF8) + rule (─).
- Zone 2 "1. GUARANTEED EFFECTS" (#E2E8F0 bold): Borderless table (Metric | Current -> After | Change):
  "Stress          42 -> 45          +3" ("+3" in #FBBF24).
- Zone 3 "2. TRANSPARENT ODDS BREAKDOWN" (#E2E8F0 bold):
  - Visual 8-subcell meter: "Success Odds  █████████████████░░░  86% High   (Base 54% -> Final 86%)" (#4ADE80 fill, #334155 ░ track).
  - 2-Column Factor Split separated by " │ " (#334155), zero "-0%" noise rows:
    Left "Positive Drivers" (#4ADE80): "Academic faculty match  +14%", "Education level  +11%", "Work experience  +9%", "Reputation  +5%".
    Right "Penalties & Risks" (#F87171): "Remote competition  -20%", "Interpersonal presence  -2%".
- Zone 4 "3. POSSIBLE OUTCOMES" (#E2E8F0 bold) — Side-by-side 1-cell Left-Rail Sub-Cards (zero nested boxes):
  - Left card (┃ rail #34D399): "┃ ✓ On Success (86%)" (#4ADE80), "┃ Offer: €9,370/month", "┃ Role: Staff Software Engineer".
  - Right card (┃ rail #F87171): "┃ ✕ On Failure (14%)" (#F87171), "┃ Employment: No offer", "┃ Outcome: Panel rejection (+1 Edu)".
- Zone 5 Pinned Footer after rule (─): "[✓ Schedule (Enter)]" (#4ADE80 bold)  "[Tab: Minimize]" (#38BDF8)  "[Esc: Cancel]" (#94A3B8).

FRAME C (Bottom-Left — 86×22 modal): "Multi-Step Wizard Archetype — Education & Residency Enrollment (Step 1/4)"
- Header: Brand badge " University Enrollment (DEU) — Step 1/4 [Grant -100%] " (#0B1120 on #0EA5E9) | right "[Tab: Minimize]" (#38BDF8).
- Country switcher bar: "[<] Study Country: Germany (DEU) [Home Country] [>]" (#38BDF8 arrows, #E2E8F0 text).
- Rule (─) + lipgloss/tree Prerequisite Hierarchy:
  "Higher Education & Regulated Tracks (DEU)"
  "├── ✓ High School Diploma (Completed)" (#4ADE80)
  "├── ✓ Bachelor of Science — CS & IT (Completed)" (#4ADE80)
  "├── > ● Master / Conversion Master's (24m · €0 Public Tuition · Tier 1)" (selected #1E293B)
  "├──   ● Direct Specialist / MD / JD (60–72m · Regulated Pathway)" (#E2E8F0)
  "╰──   ⊘ PhD Doctorate (Locked: Requires Master's · Unlocks R4–R5 Research)" (#94A3B8)
- Pinned bottom bar: "Roadmap: Master's -> +12% R4/R5 hiring · [F: Financing: Cash / Loan / Parents] · [Enter: Next] [Esc: Back]".

FRAME D (Bottom-Right — 78×18 modal): "Selectable List Picker Archetype — Direct 5-Tier Lifestyle Picker (v1.0.1 [S])"
- Outer hairline #38BDF8 ModalBox.
- Header: "Select Lifestyle Tier" (#38BDF8 bold) | right "[Tab: Minimize]" (#38BDF8) + rule (─).
- Borderless aligned 5-row picker comparing all 5 tiers in one glance (Tier | Cost/mo | BW | Monthly Effects | Status):
  "  [1] Frugal         €620/mo   +4 BW   -1 HP · +4 Stress          Affordable"
  "  [2] Modest       €1,180/mo    0 BW   Neutral baseline           Affordable"
  "> [3] Comfortable  €2,140/mo   -2 BW   +1 HP · -3 Stress · +1 Rep [Current]" (selected #1E293B, badge #38BDF8)
  "  [4] Luxury       €5,400/mo   -4 BW   +2 HP · -6 Stress · +3 Rep Affordable"
  "  [5] Ultra       €18,500/mo   -6 BW   +3 HP · -9 Stress · +6 Rep [! Runway <1m]" (#FBBF24 warning)
- Rule (─) + Pinned Footer: "Current Cash: €18,400 · Monthly Net: +€2,830 · [1–5 / Enter: Preview Change] [Esc: Cancel]".
```

---

### Prompt #5: `Status Causality Inspector ([W])` (`v1.0.2` Vital Diagnostics)

```text
Using the locked Worldline TUI Precision Dark design system (1184×778 px, strict 120×36 monospaced grid, #0B1120 canvas, DejaVu Sans Mono / JetBrains Mono, 1px hairline borders, zero web cards or drop shadows), generate Screen #5: the v1.0.2 Vital & Status Causality Inspector modal ([W]) opened over a stressed, bandwidth-overloaded mid-career character state.

BACKGROUND CONTEXT:
- Dimmed 3-line Worldline HUD visible at top edge showing clickable triggers: "Health ███░ 61! ▼" (#FBBF24), "Stress ████ 76! ▲" (#F87171), "BW 114/100!" (#F87171), and active clickable pill "BURNOUT" (#FBBF24).

CENTERED MODAL SHELL (96×30 cells, hairline #38BDF8 ModalBox, Padding 1×2):
1. PINNED HEADER (Rows 1–3):
   - Line 1: Left "Vital & Status Causality Inspector [W]" (#38BDF8 bold); Right "[Tab: Minimize]" (#38BDF8)  "[Esc: Close]" (#94A3B8).
   - Line 2 (4 Navigable Diagnostic Tabs, clickable):
     " [1] Health & Bio-Age " (#94A3B8)  " [2] Stress & Buffers " (selected #F8FAFC on #1E293B)  " [3] Bandwidth & Strain " (#FBBF24)  " [4] Efficiency & Care " (#94A3B8)
   - Line 3: Full-width horizontal hairline rule (─ in #334155).

2. TOP VITAL SUMMARY STRIP (Borderless 4-column metric grid inside body, zero nested boxes):
   - Col 1: "Health: 61/100 (-1.1/mo)" (#FBBF24) · "Bio-Age 43.8 (Chrono 39)" (#94A3B8)
   - Col 2: "Stress: 76 -> Eq. 81 (+4▲)" (#F87171) · "Break 78 in ~1m [!]" (#F87171)
   - Col 3: "Bandwidth: 114/100 (+14!)" (#F87171) · "Strain 2/3 -> Burnout" (#FBBF24)
   - Col 4: "Efficiency: 0.78x (-22%)" (#FBBF24) · "2 Active Conditions" (#FBBF24)
   - Followed by subtle horizontal rule (─).

3. PRIMARY DIAGNOSTIC BODY (2-Column Balanced Split inside ScrollablePane with 1-cell │/┃ scroll rail, showcasing all 4 pillars cleanly):
   - LEFT COLUMN (~50% width):
     - Section "STRESS EQUILIBRIUM & RESILIENCE" (#E2E8F0 bold):
       - Meter row: "Target 81  ████████████████░░░░  High Risk  (Next Break: 78)" (#F87171 fill).
       - Compact KV equations:
         "Work/Life Ambient:   +94.0   Non-Suppressible Floor: 14.0 (Trauma)"
         "Passive Buffer:      -24%    Willpower Mult: 0.92x gain / 1.08x rec."
       - Borderless table (Active Stressors & Relief Buffers | Monthly Impact):
         "Senior Staff Role (R5 Tech)                   +28.0" (#FBBF24)
         "Self-Managed SaaS Venture (Hybrid Switch)     +24.0" (#F87171)
         "Bandwidth Overload (+14 BW convex)           +11.2" (#F87171)
         "Two Minor Dependents (Age 4, Age 7)          +12.0" (#FBBF24)
         "Active Trauma: Bereavement (5m left)         +14.0" (#F87171)
         "Therapy Streak (4m) + Running Club           -10.5" (#4ADE80)
         "Ergonomic Home Office Relief (-10% ovld)      -1.1" (#4ADE80)
     - Section "HEALTH & BIO-AGE DECOMPOSITION" (#E2E8F0 bold):
       - "Effective Bio-Age: 39.0 Chrono + 1.8 Chronic + 3.0 High-Stress = 43.8"
       - "Monthly HP Trend: -1.1/mo (Stress >=75 -0.8 · Hypertension -0.3 · Private Care +0.0)"

   - VERTICAL HAIRLINE DIVIDER (" │ " in #334155)

   - RIGHT COLUMN (~48% width):
     - Section "BANDWIDTH (114 / 100) & BURNOUT STRAIN" (#E2E8F0 bold):
       - Meter row: "Load 114%  ████████████████████  OVERLOAD (+14 BW)" (#F87171).
       - Strain gauge: "Chronic Burnout Strain: 2 / 3 ticks  [██░]  (1 tick away!)" (#FBBF24).
       - Itemized BW Consumers (right-aligned):
         "Primary Career (Staff Eng)                    48 BW"
         "Self-Managed Venture + Hybrid Penalty         38 BW"
         "2 Minor Dependents                            16 BW"
         "Social Circles (Norm) + 2 VIP Pins            12 BW"
     - Section "EFFICIENCY (0.78x) & RECENT SHOCKS" (#E2E8F0 bold):
       - ┃ Left-Rail Warning Card (#FBBF24 rail):
         "┃ Active ModifierStack Debuffs:"
         "┃  -14% Stress Break Pressure (stress_debuff)"
         "┃  -8%  Mild Insomnia / Overwork (mental_eff)"
       - Recent Personal Shocks (Chronicle):
         "▼ 2029-05 · Quarterly tax audit notice (+6 Stress)" (#F87171)
         "▼ 2029-03 · Venture competitor price war (+8 Stress)" (#F87171)

4. PINNED BOTTOM ACTION BAR (after hairline rule ─):
- Direct clickable Wellness remediation shortcuts (single-click jump into preview):
  "[1: Hire Venture Manager (-26 BW)]" (#4ADE80)  "[2: Switch Focus: Recover]" (#4ADE80)  "[3: Take Sabbatical / Vacation]" (#38BDF8)  "[Esc: Close]" (#94A3B8)
```

---

### Prompt #6: Next-Gen Web / Desktop Companion Evolution (Web / Godot Client over `internal/sim/wire`)

```text
Design a next-generation Desktop & Web Companion application (1440×900 px high-DPI desktop viewport) for WORLDLINE that evolves the locked Worldline TUI Precision Dark visual DNA into a modern institutional desktop workstation (bound to Worldline's JSON/WebSocket internal/sim/wire contract) WITHOUT losing Bloomberg-terminal authority or slipping into generic consumer SaaS bloat.

DESIGN EVOLUTION RULES (PRESERVE TUI DNA, UPGRADE GRAPHICAL AFFORDANCES):
- Color Tokens (100% preserved from Worldline TUI Dark): Deep obsidian canvas #0B1120, recessed command chrome #111827, panel surface #0F172A, hairline 1px borders #334155 (sharp 2px max corner radius — zero 16px rounded SaaS cards, zero drop shadows, zero glassmorphism). Semantic colors identical: #38BDF8 Accent, #0EA5E9 Brand, #4ADE80 Positive, #FBBF24 Warning, #F87171 Negative, #1E293B Selected.
- Hybrid Typography Hierarchy:
  - "JetBrains Mono" / "IBM Plex Mono" with tabular numerals for ALL HUD vitals, prices, deltas, tables, gauges, tickers, keyboard shortcut badges, and command palette entries.
  - Crisp "Inter" or "IBM Plex Sans" (14px/1.55 line height) ONLY for narrative Life Book chapters, storylet prose, and world news headlines.
- Keyboard-First Visual Language: Every navigation tab, filter, and action button retains a visible monospaced keycap badge ([1], [2], [3], [/], [W], [I], [Space], [C]) so TUI veterans feel instantly at home alongside full mouse hover tooltips and drag-resizable panes.

LAYOUT ARCHITECTURE (1440×900 DESKTOP WORKSTATION — 4 PRECISION ZONES):
1. ULTRA-DENSE TOP COMMAND BAR (44px tall, #111827, 1px bottom border #334155):
   - Left: crisp square "WORLDLINE" (#0EA5E9) emblem, "2027-07 · Age 28 · Berlin, DEU", segmented 3-view switcher "[1] Life" (active #38BDF8 bottom border) | "[2] Career & Money" | "[3] People & World".
   - Center: Live clickable vital micro-gauges with hover causality popovers — Health 84 (mini bar + trend), Stress 42 (mini bar), BW 68/100, Edu 76, Rep +32, Cash €18.4K, Net Worth $214.5K. Clicking any gauge opens the [W] Causality Inspector.
   - Right: Segmented playback controls [▶ Playing] [1x|2x|4x] [1m/3m/12m], [Auto: ON] pill, [⌘K / Actions] command-palette trigger, [EN/RU] toggle, [Dark/Light/Okabe-Ito] theme toggle, [F2] Settings icon.

2. LEFT IDENTITY & TELEMETRY RAIL (300px wide, 1px right border #334155):
   - Compact Character Dossier card (flat #0F172A surface, 1px hairline divider, zero photo avatar): Name, nationality/heritage badge, current role, degree badge, active Lifestyle chip ([Comfortable] clickable), 5-item Focus selector with live effect hints.
   - Interactive mini SVG Net Worth & Cashflow spark-chart (1px crisp #4ADE80 line on subtle dotted baseline, hover scrub tooltip) + itemized Monthly Budget waterfall (Income, Tax, Housing, Net +€2,830/mo).
   - Compact World News ticker strip at bottom with category tags.

3. CENTER SPLIT WORKSPACE (Flexible ~760px wide):
   - Top Toolbar: Toggle between "Chronicle Log" / "Literary Life Book (Chapter 3)" / "Interactive Telemetry Graph [J]" + live filter pills (All, Career, Money, People, Health, World).
   - Main Area: Clean editorial Life Chronicle / Book view rendered with generous typographic rhythm, subtle 2px left-edge semantic tone rails (#34D399 positive, #F87171 negative), expandable causal provenance sublines, and crisp inline sparkline callouts on major financial milestones.
   - Anchored Bottom Dock: Collapsible "Planned Queue (1)" and "Opportunities & Minimized Decisions (2)" tray with 1-click hover preview tooltips and instant resume cards.

4. RIGHT SLIDE-OVER INSPECTOR & QUICK-METRICS RAIL (380px wide, 1px left border #334155, toggleable via [I]):
   - Tabbed between "Details Inspector [I]" and "Vital Causality [W]".
   - Shows live Stress Equilibrium Target gauge (Current 42 vs Target 44, Break Threshold markers at 55/78/95), Bandwidth stacked horizontal bar (Job 48 + Hobby 4 + Social 16 = 68/100), and crisp 1px SVG mini-sparklines for active equity holdings or contact trust trajectories.

5. BOTTOM STATUS & KEYBOARD HINT STRIP (28px tall, #111827, 1px top border #334155):
   - Monospaced shortcut hints on left, live SQLite timeline branch indicator ("Branch: main · Seed #2026 · Seq #412"), transient Toast notification pill, and "v1.0.0 · Wire WS Connected" on right.
- Leave 25–35% width headroom on all tabs and badges for live Russian Cyrillic switching without layout wrap.
```

---

## Section 5: Stitch-to-Bubble-Tea Implementation Bridge

### 5.1 Design-Token Mapping (`DESIGN.md` -> `internal/tui/styles.go` & `internal/config/config.go`)

| Stitch `DESIGN.md` Token / Pattern | Worldline Go Symbol & Target Location | Implementation Notes |
| :--- | :--- | :--- |
| `colors.*` (Dark / Light / Okabe-Ito / High-Contrast) | `Theme` in `internal/tui/styles.go:12-163` + `ColorMode` / `ColorPolarity` in `internal/config/config.go:41-59` | Replace hardcoded `NewTheme(ascii, forceColorUnicode)` with `NewThemeWithOptions(ThemeOptions{ASCII, ForceColorUnicode, ColorMode, ColorPolarity})`. When `ColorPolarity != "auto"`, explicitly call `lipgloss.SetHasDarkBackground(polarity == "dark")` (fixes Windows Terminal & `tmux`/`screen` Light-mode detection per `ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md`). Fix `Locked` AA contrast (`#475569` Light / `#94A3B8` Dark) and `NO_COLOR` typographic differentiation (`Italic` warning, `Underline` negative, drop `Faint`). |
| `components.modal-box` + 6 canonical modal shells | New `internal/tui/kit/` (or `internal/tui/kit_*.go` primitives) | Consolidate all 39 `Render*Modal` / overlay functions (`model.go:4146-4266`) + 3 planned `v1.0.1`/`v1.0.2` modals onto 6 reusable constructors (`kit.RenderModalFrame`, `kit.RenderPicker`, `kit.RenderWizardHeader`, `kit.RenderFormRows`, `kit.RenderPreviewBody`, `kit.RenderViewerTabs`). Enforces single-source `lipgloss.Width(modal)` X-centering and `ansi.StringWidth(...)` hit-box math everywhere, eliminating 1-cell hit-box drift (`TUI_CRAFT_AND_READABILITY_SPEC.md:38-39`). |
| Borderless data tables, rail cards, trees & meters | `internal/tui/widgets.go:16-254` | Existing `NewBorderlessTable`, `NewStyledTree`, `NewStyledList`, `RenderMeter`, and `RenderRailCard` already match Stitch specs. Extend `RenderMeter` to optionally emit non-color text bands (`High`/`Med`/`Low`) and fix `FitWidth`/`ClampLine`/`ClampFrame` (`styles.go:166-206`) + `joinLeftRight` (`hud.go:639-641`) to honor `Theme.ASCII` (`"..."` instead of `"…"`). |
| Scrollable panes + pointer wheel + keyboard scroll | `internal/tui/viewport_pane.go:13-127`, `mouse.go`, `model.go` | Keep `RenderScrollablePane` as the sole `PaneHit` Y-offset translator. Add keyboard pane-focus cycling (`[`/`]`) so `desk_char`, `desk_news`, `cashflow_out`, and `world_macro` achieve 100% keyboard parity (`ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md`). |
| Unified Badge & Non-Crushing Toast | `internal/tui/hud.go:163-418`, `internal/tui/model.go:4306-4347` | Extract `StatusBadge(status, theme, icons)` so Actions Hub, HUD pills, Markets, and Modals share identical `[✓ Ready]` / `[! Need $X]` / `[⊘ Locked]` glyphs. Formalize `Model.StatusToast{Text, Tone, ExpiresTick}` replacing raw `m.StatusMsg string` on the footer line. |
| Icon Set Parity | `internal/tui/icons.go:40-107`, `internal/tui/hud.go:53` | Reconcile `icons.go` against `VISUAL_GUIDELINES.md` as one source of truth; preserve trailing ASCII space on 2-cell Nerd Font glyphs in compact HUD (`hud.go:53`). |

### 5.2 Package DAG Boundary for `internal/tui/kit`

Worldline enforces a strict acyclic package DAG via `golangci-lint` `depguard`. Two clean organization options exist:

1. **Option A (Recommended — Sub-package `internal/tui/kit`):** Pure presentation primitives (`Theme`, `Icons`, `ModalShell`, `BorderlessTable`, `ScrollablePane`, `Meter`, `RailCard`, `Badge`, `FormRow`, `PickerFooter`, `TextWrap`) importing **only** stdlib + Charmbracelet (`lipgloss`, `bubbles/viewport`, `x/ansi`). Zero imports of `internal/sim`, `internal/kernel`, or `internal/domain/*`. `internal/tui` imports `internal/tui/kit` and binds domain DTOs + `Model` `PaneHit` callbacks cleanly. Reusable across future standalone tools (`tools/balance` interactive TUI, debug viewers).
2. **Option B (Lower-Churn Incremental — `internal/tui/kit_*.go`):** Keep primitives inside `package tui` across `kit_dialog.go`, `kit_picker.go`, `kit_form.go`, `kit_badge.go` during initial unification, then extract to `internal/tui/kit` once all 39 overlays migrate.

### 5.3 Closed-Loop Verification Harness (`layout_test.go` & `tools/tuishot`)

Every visual refinement inspired by Google Stitch outputs MUST pass Worldline's deterministic verification loop before merge:

1. **Automated Geometry, ASCII Purity & Hit-Box Matrix (`go test -race ./internal/tui/...`):**
   - `internal/tui/layout_test.go:19-149` (`assertFrameGeometry`): verifies zero `{{` unresolved placeholders, zero line-width overflow (`ansi.StringWidth(ln) <= W`), and zero height overflow across `en`/`ru` × `120×36` / `100×30` / `80×24` / `<80×24` × `Unicode`/`Nerd`/`ASCII` × all overlays.
   - `internal/tui/viewport_hitbox_test.go` & `preview_modal_test.go`: asserts exact `(X, Y)` click regions before and after scrolling (`YOffset > 0`) and zero `-0%` odds factor noise.
   - Extend `internal/tui/v0214_viewport_matrix_test.go` with a strict `--ascii` 7-bit chrome check (`sanitizeASCIIFrame` invariant per `ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md`) and non-color state differentiation assertions under `NO_COLOR=1`.
2. **Headless Pixel Regression (`make shots` via `tools/tuishot`):**
   - `tools/tuishot/main.go:39-41` currently forces `termenv.TrueColor` + `lipgloss.SetHasDarkBackground(true)` and rasterizes ANSI frames via `tools/tuishot/ansi_svg.go` and `tools/tuishot/png_render.go`.
   - **Recommended Extension:** Add `-theme dark|light` and `-color-mode default|okabe_ito|high_contrast` flags to `tools/tuishot/main.go` (swapping `defaultCanvasBG`/`defaultChromeBG`/`defaultTextFG` in `ansi_svg.go:13-15` and `png_render.go`) so every Stitch Light & Okabe-Ito variant can be side-by-side visually diffed against real Bubble Tea PNG renders via `read_file`.
   - Capture dedicated shots for upcoming `Sell All`, `Auto-Invest Config`, `Memorial Cause of Death`, `LifestyleModal`, and `StatusInspectorModal [W]` across `120×36`, `100×30`, and `80×24` in both `en` and `ru`.

### 5.4 Pre-Mortem: 5 Stitch-to-TUI Translation Failure Modes & Mitigations

| # | Failure Mode | Trigger During Stitch -> Go Translation | Mitigation |
| :---: | :--- | :--- | :--- |
| **1** | **Sub-Cell Padding & Fractional Alignment Illusion** | Stitch HTML/CSS exports use `6px` gaps, `12px` secondary captions, or variable font sizes impossible on a single-font terminal grid. | Treat Stitch PNGs strictly as *information-hierarchy, color-balance, and zone-proportion references*; quantize every exported dimension back into integer terminal cells (`cols × rows`) before coding. |
| **2** | **Proportional-Font Width Underestimation (Cyrillic Overflow)** | If Stitch slips into proportional fonts on headers or tables, narrow glyphs (`i`, `l`) pack more text than monospaced cells allow, breaking `100×30` and `80×24` Russian frames. | Audit Stitch output for strict monospaced vertical column alignment; test every new label string in `packs/core/locale/ru.yaml` against `assertFrameGeometry` at `80×24` before merging. |
| **3** | **Nested Box Creep** | Stitch's default web instincts wrap sub-cards inside rounded bordered boxes inside outer panels, violating `VISUAL_GUIDELINES.md:9-11` and burning `4` cells of width per nesting level. | Reject any inner box border during translation; map inner Stitch cards strictly to `RenderRailCard` (`┃ ` 2-cell prefix) or hairline horizontal dividers (`Theme.RuleLine`). |
| **4** | **Color-Only State Regression** | Translating vibrant Stitch pill colors directly to `Theme.Positive`/`Warning`/`Negative` without non-color markers recreates the 7 accessibility gaps in `ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md`. | Require every colored badge/meter/delta in `kit` to render a paired symbol (`▲`/`▼`, `+`/`-`, `!`, `[ON]`/`[OFF]`, `High/Med/Low`) verified under `NO_COLOR=1`. |
| **5** | **Modal Hit-Box & Compact Height Overflow** | Copying a spacious `120×36` Stitch modal verbatim into Go without a pinned-header/footer `ScrollablePane` pushes `[Enter]`/`[Esc]` buttons off-screen at `80×24`. | Route every modal body through `kit.ModalShell` (`ScrollablePane` middle body + pinned top header + pinned bottom action bar + `Padding(0, 1)` when `height <= 25` + `lipgloss.Width(modal)` hit-box math). |

---

## Sources

### Primary External Sources (Google Stitch & Standards)
1. **Google Stitch Platform & Official Documentation:** [stitch.withgoogle.com](https://stitch.withgoogle.com) & [stitch.withgoogle.com/docs](https://stitch.withgoogle.com/docs) (Core 4-part prompting formula, Generate–Observe–Revise loop, Design Systems, Variants, `DESIGN.md`, and MCP workflows).
2. **Google Labs `DESIGN.md` Specification & Tooling:** [github.com/google-labs-code/design.md](https://github.com/google-labs-code/design.md) (`DESIGN.md` YAML front matter + prose format, `@google/design.md` linter/diff/export CLI).
3. **Google Labs Stitch Agent Skills:** [github.com/google-labs-code/stitch-skills](https://github.com/google-labs-code/stitch-skills) (`extract-design-md`, code-to-design roundtrips, agent workflows).
4. **Charmbracelet TUI Stack (`v1.3.11` / `v1.1.1` / `v1.0.1`):** [github.com/charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea), [github.com/charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss), [github.com/charmbracelet/bubbles](https://github.com/charmbracelet/bubbles), [github.com/charmbracelet/x/tree/main/ansi](https://github.com/charmbracelet/x/tree/main/ansi).
5. **WCAG 2.1 Contrast & Terminal Color Standards:** [w3.org/TR/WCAG21/#contrast-minimum](https://www.w3.org/TR/WCAG21/#contrast-minimum) & [no-color.org](https://no-color.org/).

### Authoritative Local Repository Sources (`/home/dolf/Projects/dolfbarr/worldline`)
- `docs/design/VISUAL_GUIDELINES.md:9-78`
- `docs/design/TUI_CRAFT_AND_READABILITY_SPEC.md:15-54, 197-349, 412-520`
- `docs/design/ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md`
- `docs/design/V101_QOL_PORTFOLIO_MEMORIAL_LIFESTYLE_SPEC.md:20-94`
- `docs/design/V102_VITAL_STATUS_DIAGNOSTICS_SPEC.md:15-81`
- `docs/architecture/ADR-0002-storage-i18n-wire.md:13-33`
- `docs/architecture/ROADMAP.md`
- `internal/tui/styles.go:12-206`, `icons.go:15-122`, `hud.go:18-657`, `desk.go:31-1026`, `drawer.go:16-1001`, `actions_hub.go:539-846`, `widgets.go:16-299`, `cashflow_view.go:44-242`, `viewport_pane.go:13-127`
- `internal/tui/model.go:24-132, 4141-4349`, `views.go:17-260, 1076-1310`, `views_v01b.go:18-220, 441-600, 940-1050`, `items_view.go:758-920`, `modals.go:473-620`, `education_modal.go:515-620`, `family_tree_modal.go:128-240`, `settings_modal.go:322-430`, `layout_test.go:19-149`
- `packs/core/locale/en.yaml:170-173`, `packs/core/locale/ru.yaml:172-175`
- `tools/tuishot/main.go:39-41`, `tools/tuishot/ansi_svg.go:12-90`, `tools/tuishot/png_render.go:29-79`
