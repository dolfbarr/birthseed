# Google Stitch Design System Analysis & Roadmap Integration (`v1.0.3` – `v2.1.0`)

- **Date:** `2026-12-14`
- **Status:** Audited & Integrated into [`ROADMAP.md`](../architecture/ROADMAP.md) (`v1.0.3` TUI Visual Design Overhaul, `v1.0.4` Vital/QoL/Dead-Hook integration, `v2.0.0` `wire` RPC additions, `v2.1.0` `WORLDLINE Desktop` Companion GUI)
- **Source Bundle:** `dist/stitch_worldline_tui_design_system.zip` (20 baseline PNGs, `worldline_terminal_design_system.md`, and 13 HTML/Tailwind design screens `a`–`k`)
- **Related Specs:**
  - [`TUI_UI_KIT_UNIFICATION_SPEC.md`](TUI_UI_KIT_UNIFICATION_SPEC.md) (`v1.0.2` Structural `Modal` stack, `internal/tui/kit`, UX bugfixes & a11y foundations)
  - [`ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md`](ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md) (`v1.0.2` Palette math, 7 non-color cues, `--ascii`, `--no-mouse`, ЙЦУКЕН & cross-terminal fixes)
  - [`V101_QOL_PORTFOLIO_MEMORIAL_LIFESTYLE_SPEC.md`](V101_QOL_PORTFOLIO_MEMORIAL_LIFESTYLE_SPEC.md) & [`V102_VITAL_STATUS_DIAGNOSTICS_SPEC.md`](V102_VITAL_STATUS_DIAGNOSTICS_SPEC.md) (`v1.0.4`)
  - [`V200_PLATFORM_WIRE_MODSDK_ERA_SPEC.md`](V200_PLATFORM_WIRE_MODSDK_ERA_SPEC.md) (`v2.0.0`)

---

## 1. Bundle Inventory & Provenance Audit

| Artifact Group | Count | Observed Role & Provenance | Limitations / Gaps |
| :--- | :---: | :--- | :--- |
| `01_*.png` .. `20_*.png` | 20 | Baseline `v1.0.0` PNG references attached to Stitch (`0/20` byte-exact with `dist/google_stitch_refs/` only due to Stitch PNG re-encoding; filenames retain 6-char SHA-256 prefixes of original refs) | Not rendered from Stitch HTML; baseline `v1.0.0` reference frames only |
| `worldline_terminal_design_system.md` | 1 | Consolidated token/typography/layout markdown guide inside the zip | References a `components/*.html` folder that is absent from the exported archive |
| `a_token_component_architecture_sheet/code.html` | 1 | Master token reference (`Obsidian`, `Light`, `Okabe-Ito`), spacing, fonts, HUD bars, 8-subcell meters, 10-cell sparklines, `┃` callout rails & 6 canonical modal archetypes | Tailwind browser mockup (`1440px` showcase grid), not `120x36` cell-locked |
| `b1_1_life_desk_120x36_obsidian_dark/code.html` | 1 | `[1] Life Desk` primary dark Obsidian wide (`120x36`) spec w/ docked `#38BDF8` `[i]` drawer | Line 2 pill + vitals mix measures ~132 cells (overflows `120` unless compact/priority-shedding rules run) |
| `b2_1_life_desk_light_okabe_ito_80x24_compact/code.html` | 1 | `Light` polarity, `Okabe-Ito Dark`, and `80x24` Compact stacked Desk layout | Omits `Okabe-Ito Light` and `High Contrast (AAA >=7:1)` variants |
| `c1_2_career_money_markets_pro_modals/code.html` | 1 | `[2] Career & Money -> Markets & Bonds` + Pro Bond yield/MtM table + `Selected Asset` 3-line footer + inline `[S]` Liquidation & `[A]` Auto-Invest previews | Sub-tab + action strip spans ~177+ cells single-row; renders `[S]`/`[A]` modals stacked inline inside the pane |
| `c2_2_career_money_cashflow_businesses/code.html` | 1 | `Monthly Cashflow` per-metric KPI strip + balanced `Inflows` vs `Outflows` panes + `My Businesses` `┃` left-rail cards (post-IPO + `2/20` Family Office) | Highlights **both** `My Businesses` and `Monthly Cashflow` in header strip; mixes two sub-tabs vertically |
| `d_3_people_world_kinship_memorial_macro/code.html` | 1 | `[3] People & World` rounded kinship tree (`├──`/`╰──`), `★` VIP pins, `†` Memorial row & dossier + 186-country Macro table & Relocation card | Highlights **both** `People & Family` and `World & Cities` sub-tabs in header |
| `e_unified_modal_showcase_grid/code.html` | 1 | Unified modals: `Actions Hub (/)` w/ bottom `┃ Block Reason` strip, 5-zone `Action Preview`, `Education Wizard` (`Step 1/4` + `lipgloss/tree`), 5-tier `Lifestyle Picker` | Grid showcase; must enforce strict Layer-1 modal centering + max `1`-line `Block Reason` wrap at `80x24` |
| `f_w_vital_status_causality_inspector/code.html` | 1 | `[W]` Vital Status Causality Inspector (`All Pillars`, `Health`, `Stress`, `Bandwidth`, `Work & Career` tabs, 1-click remediation controls) | Omits `[Tab: Minimize]`, places a speculative `Burnout Threshold: 65` (actual engine is 3-tier `55/78/95`) |
| `h_1_life_desk_120x36_russian_cyrillic_ru/code.html` | 1 | Full Russian Cyrillic translation of `[1] Жизнь` at `120x36` | Line 2 spans ~123–125 cells and Line 36 footer spans ~125–129 cells (wraps at `120` cols) |
| `i_multi_locale_stress_test_de_es_fr_zh_ja/code.html` | 1 | `DE`, `ES`, `FR`, `ZH`, `JA` HUD & modal localization stress matrix (`kind: "locale"` post-`v2.0.0` packs) | Omits `Rep` in HUD Line 2, moves Toast pill onto Line 3 (ES reaches `104` cols), CJK uses ambiguous-width glyphs |
| `j_launch_random_birth_sandbox_186_explorer/code.html` | 1 | Launch Screen 2-column 186-country Explorer (`Weighted Birth Regions` + live `Sandbox City Explorer`) + 3-mode selector | Pulls `v1.6.0` `Scenarios/Quick-Starts` early; assigns `[V]` to `Polarity` (conflicts with `[V]`/`[F2]` conventions) |
| `k_end_of_life_dynasty_succession/code.html` | 1 | End Screen (`Life Biography` + `Key Moments` `┃` rails left; `Choose an Heir` + `Heirloom & Governance Transfer` right; `[B]`/`[E]`/`[Y]`) | Pulls `v1.4.0` `Family Office 2/20` GP transfer ahead of schedule |
| `g_next_gen_desktop_companion_1440x900/code.html` | 1 | **`WORLDLINE Desktop v2.0.0-alpha`** (`1440x900` web/desktop workstation: `JetBrains Mono` telemetry + `Inter` Literary Life Book prose, SVG charts, docked Inspector) | Explicitly Post-`v1.x` GUI client over `wire` JSON-RPC/WS (`v2.1.0`), out of Bubble Tea TUI scope |

---

## 2. Adopted Visual System vs. Required Engine Fixes

### 2.1 Color Palette, Adaptive Polarities & Accessibility Parity
Stitch standardizes Worldline's dark and light design tokens and extends them cleanly onto `internal/tui/styles.go`:
- **Obsidian Surface Refinement (stitch `obsidian-surface` `#0F172A` inside terminal `#0B1120`):** Retain terminal-transparent outer canvas in Bubble Tea (`styles.go` uses adaptive foreground/border tokens without forcing an opaque outer backdrop), while adopting crisp two-step elevation contrast (`#111827` bar chrome / `#0F172A` card/panel internals / `#1E293B` active selection `#F8FAFC`), hairline `#334155` borders/rules/scroll tracks, `#94A3B8` scroll thumbs (`┃`), `#38BDF8` accents/active-tabs/Layer-1 borders, `#0EA5E9` brand badge, `#4ADE80`/`#34D399` positive/rails, `#FBBF24` warning, and `#F87171`/`#EF4444` negative/critical.
- **Four Critical Stitch Palette Omissions Fixed at Implementation Time:**
  1. **Light Okabe-Ito Missing:** Stitch only emitted `okabe-*` dark hexes (`#D68FB5`, `#56B4E9`, `#F0E442`, `#FF7A3D`). Implementation (`v1.0.2`/`v1.0.3`) must pair Light Okabe-Ito hexes from `ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md` (`Positive #0072B2`, `Warning #8C5300`, `Negative #B83A00`, `Accent #8C2D62`).
  2. **High Contrast (`AAA >=7:1`) Missing:** Pair WCAG AAA palette (`#86EFAC`/`#FDE047`/`#FCA5A5`/`#7DD3FC` Dark; `#005A32`/`#7A4100`/`#990000`/`#004488` Light).
  3. **`Locked` Token Contrast Fix:** Keep `Locked` >= 4.5:1 AA (`#475569` Light, `#94A3B8` Dark) rather than legacy `#94A3B8`/`#64748B` (`2.53:1` / `3.75:1`).
  4. **`CompleteAdaptiveColor` ANSI256 Fallbacks & Typographic `NO_COLOR`:** Supply ANSI256 fallback indices for `Terminal.app`/`screen`, and differentiate `NO_COLOR` tokens via `Bold`, `Bold+Italic`, `Bold+Underline`, and `Reverse` instead of uniform bolding.

### 2.2 Feasibility & Cell-Budget Audit (`120x36` & `80x24`)
Direct cell-width measurement of the Stitch HTML mockups reveals **five layout bugs** that must be corrected before landing in `internal/tui`:
1. **`b1_1` & `h_1` HUD Line 2 Overflow at `120` cols:** Stitch's Line 2 (`Health ████ 84 ... NW $214.5K` + 5 uncompressed status pills `[Auto:ON] [Queue: 1] [Paused: 1] BURNOUT [! 1]`) exceeds `120` cells (`~132` EN, `~123–125` RU). Retain `hud.go`'s priority-shedding cascade (`drop gauges -> compact BW -> shed secondary pills`) while adopting Stitch's uniform pill padding and clickable `Health`/`Stress`/`BW` hitboxes.
2. **`h_1` Russian Footer (`Row 36`) Overflow (`125–129` cols):** Stitch's literal RU footer + right-anchored `Автоинвест €420 v1.0.2` overflows `120` cols, reproducing the live `StatusMsg` suppression bug (`internal/tui/model.go:4339`). Abbreviate RU key labels concisely (keeping `<= 118` visible cells total including the non-destructive Toast slot).
3. **`c1_2` Career & Markets Header Bar (`~177+` cols) & Inline Modal Stacking:** Merging all 5 sub-tabs plus `[M] [B] [S] [A] [O] [T] [X]` onto one row exceeds `120` cols; retain `[2] Career & Money`'s **2-row stack** (sub-tabs on Row 4, contextual action tokens below) and keep `[S]` Liquidation / `[A]` Auto-Invest strictly as **Layer-1 centered modal overlays** rather than inline stacked boxes inside panes.
4. **`c2_2` / `d_3` Dual Sub-Tab Highlight Defect:** Both files accidentally apply `.bg-obsidian-selected-bg` to two sub-tabs simultaneously and pack two distinct views into one viewport. Enforce strict single active sub-tab highlighting and per-tab focus rules (`PgUp`/`PgDn`/`Tab`).
5. **`i_*` International Locale Pitfalls:** `i_multi_locale_stress_test_de_es_fr_zh_ja` drops `Rep` from HUD Line 2, places the Toast onto Line 3 (ES reaches `104` cols), and uses ambiguous-width characters (`·`, `▲`, `█`, `░`, `─`) adjacent to CJK double-width glyphs. Preserve `Rep`, keep toasts exclusively in Footer / Modal toast strips, and validate CJK `runewidth`/`uniseg` alignment in `v2.0.0` `kind: "locale"` `packcheck`.

---

## 3. Feature & Screen Promotion Mapping Across Versions

| Stitch Concept / Screen | Target Release | Concrete Changes Planned |
| :--- | :---: | :--- |
| **Modal Interface, Stack, Primitives & Accessibility Infrastructure** | **`v1.0.2`** | Ship structural `internal/tui/kit` (`Modal` interface, `modalStack`, `minimizedDock`, `8` primitives, `6` archetypes), fix Z-order/hitbox/scroll/ЙЦУКЕН/`Toast` bugs, and add `ColorMode` + `ColorPolarity` + `--no-mouse` / `--ascii` |
| **Stitch Visual Design System Overhaul & Multi-Locale Hardening** *(New Dedicated Release)* | **`v1.0.3`** *(New)* | Apply Stitch Obsidian/Light/Okabe-Ito/High-Contrast styling across all screens & `kit` primitives: `#0F172A` panel surfaces, `┃` left-rail cards, 1-cell `┃`/`│` scroll rails, 8-subcell meters & sparklines, `ActionHub` `┃ Block Reason` strip, 5-zone `ActionPreview`, `Launch 2-Col 186 Explorer` (remapping theme toggle to `[F2]`/`[T]`, deferring Scenarios), `EndScreen` 2-col overhaul, `Life Desk` 3-col drawer threshold + `80x24` stacked layout, `Markets` pinned 3-line asset footer, `Cashflow` per-metric KPI strip, RU/EN `120x36` width tightening, and full `361+` PNG `tuishot` visual refresh |
| **QoL Upgrades, `[W]` Vital Causality Inspector & `v1.0.0` Dead Hooks** *(Bumped `v1.0.3 -> v1.0.4`)* | **`v1.0.4`** | Merge Stitch `f_w` upgrades into [`V102_VITAL_STATUS_DIAGNOSTICS_SPEC.md`](V102_VITAL_STATUS_DIAGNOSTICS_SPEC.md): `[1] All Pillars` overview tab + 3 pillar tabs + Work & Career `Promotion Odds` breakdown + 1-click remediation buttons (`EnterRehab`, `SetFocus`) + preserved `[Tab: Minimize]`, strictly anchored to live `55/78/95` stress-break math (rejecting Stitch's `65` placeholder); keep `V101` Trade Liquidation / Auto-Invest / DeathCause / Lifestyle modals on `v1.0.3` Stitch styling |
| **Commercial Licensing & Security Hardening** *(Bumped `v1.0.4 -> v1.0.5`)* | **`v1.0.5`** | Unchanged scope; re-sequenced behind `v1.0.3` visual overhaul and `v1.0.4` Vital/Dead-Hook ship |
| **Family Office `2/20` Presentation & Succession Transfer** | **`v1.4.0`** | Adopt Stitch `c2_2` / `k_*` Family Office card KPI layout (`AUM`, `Mgmt Fee 2.0%`, `Carry 20% above 8% Hurdle`, `Portfolio` summary, GP Control succession transfer) inside [`V140_BUSINESS_FAMILY_OFFICE_GEOPOLITICS_SPEC.md`](V140_BUSINESS_FAMILY_OFFICE_GEOPOLITICS_SPEC.md) |
| **`wire` RPC Completeness & CJK Width Gate** | **`v2.0.0`** | Add `query.vital_status`, `query.planner_tax`/`career`/`stress`, and consolidated `query.workstation_bundle` JSON-RPC methods to `V200` `internal/server/`; add CJK ambiguous-width `packcheck` assertions for external `kind: "locale"` packs (`DE`/`ES`/`FR`/`ZH`/`JA`) |
| **Next-Gen Desktop & Web Companion GUI (`WORLDLINE Desktop`)** *(New Post-`v2.0.0` Release)* | **`v2.1.0`** *(New)* | Implement Stitch `g_next_gen_desktop_companion_1440x900` multi-pane GUI workstation (`Obsidian` / `Light` / `Okabe-Ito`) strictly as a thin client over `v2.0.0`'s `wire` JSON-RPC/WebSocket protocol (`MoneyDTO` safe, zero client sim logic): `JetBrains Mono` telemetry + `Inter` Literary Life Book prose, interactive SVG charts, branch DAG switcher, and docked `[W]`/`[i]` diagnostics |
