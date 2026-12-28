# Birthseed TUI UI/UX Research Audit (`internal/tui/`, `v3.2.0` / `HEAD 60f678f2`)

> **Status (`2026-12-28` — Historical / Substantially Remediated):** Point-in-time `v3.2.0`–`v3.2.1` TUI audit. P0 issues were fixed in `v3.2.2`, kit consolidation progressed in `v4.7.0`, and `v5.x` TUI scope/parity is now governed by [`ADR-0010`](../architecture/ADR-0010-v5x-tui-parity-and-desktop-allowlist-policy.md); remaining `UP-UX` cleanup items are tracked in [`ROADMAP.md` §1e](../architecture/ROADMAP.md#1e-engineering-qa-uiux--code-audits-reconciliation-docsengineering).

- **Date:** 2026-12-27
- **Scope:** `internal/tui/kit/*`, core chrome & views (`hud.go`, `desk.go`, `views.go`, `views_v01b.go`, `cashflow_view.go`, `items_view.go`, `drawer.go`, `model_launch.go`, `modals.go`, `endscreen.go`, `help.go`, `actions_hub.go`, `global_search.go`, `diff.go`, `journal_graph.go`, `memoir.go`, `keymap.go`, `mouse.go`), all ~40 `*_modal.go` overlays, and 375 real PNG captures rendered via `tools/tuishot` across `en`/`ru`, `120x36`/`100x30`/`80x24`, Dark/Light/Okabe-Ito/High-Contrast.

---

## Executive Summary

| Severity | Count | Core Themes |
| :--- | ---: | :--- |
| **P0** | 8 | Launch Screen mouse hitboxes shifted onto wrong actions when saves exist; End Screen mouse click skips Hall of Fame archival; 23/40 modals have broken/frozen mouse-wheel scrolling; 5 modals chop off right border at `80x24`/`100x30`; `life_review`, `Interrupt`, and `Opportunity` clip bottom choices/footer; 12 raw `err.Error()` UI leaks (`UP-71`); `business_levers` `Tab` minimize dead no-op; Cyrillic ЙЦУКЕН `/` advances clock +1m instead of opening Actions Hub |
| **P1** | 11 | `kit.RenderModalShell`/`RenderSelectableList`/`RenderBadge` have 0 production callers; `m.hitRegistry` never dispatched; 5 modals have 0 mouse hitboxes; Life Story 26-cell hanging-indent prose chimney; inconsistent `q`/`Tab`/`j`/`k`/`l` across modals (`l` switches language in `autoinvest_modal`!); `Help` advertises `K` (Crime!) for Actions Hub & omits `[X]` in RU; Launch Sandbox binds 23 terminal-hostile `Ctrl+B`/`Ctrl+A`/`Ctrl+J`/`Ctrl+D` keys; live `os.Stderr` spam corrupting TTY |
| **P2** | 9 | 3 raw `lipgloss.Color(DarkPrimary)` calls bypassing Light/Okabe-Ito/High-Contrast/`NO_COLOR`; forced-polarity dark seams between panels; 5 competing keycap notations; 5 Esc-close variants; 4 Tab-minimize variants with header/footer self-contradiction on same modal; 3 checkbox glyphs; 0-cell scroll-rail collision; unlocalized English tokens & Russian gender mismatches; success notices styled as `[!]` warnings |
| **P3** | 5 | Non-clickable main footer hints; toolbar button overload on Social/Items/Markets; cramped 2-line Desk `World News` box; `NO_COLOR` flat hierarchy; `RenderTooSmallGate` overflow at `<24w` and `0x0` |

---

## Pillar 1 — Kit Reuse & Architectural Consistency (`internal/tui/kit/`)

### 1.1 Dead-in-Production `kit` Primitives
Because `kit` callbacks use `func() tea.Cmd` while `Model` hitboxes use `func(*Model) tea.Cmd`, core `kit` primitives are almost unused:
- `kit.RenderModalShell` (`internal/tui/kit/modal.go#L368`) — **0 production callers**.
- `kit.RenderSelectableList` (`internal/tui/kit/layout.go#L343`) — **0 production callers**.
- `kit.RenderBadge` (`internal/tui/kit/layout.go#L183`) — **0 production callers**.
- `kit.RenderActionBar` (`internal/tui/kit/layout.go#L96`) — **1 caller** (`global_search.go#L275`), needing a parallel-index shim.
- `kit.RenderTabStrip` (`internal/tui/kit/layout.go#L138`) — **1 caller** (`views.go#L109`). Every tabbed modal (`status_modal`, `agency_rhythm_modal`, `sanctuary_modal`, `secrets_modal`, `elder_care_modal`, `notification_log_modal`, `hall_of_fame_modal`, `civic_modal`, `crime_modal`) hand-rolls divergent active tab styles.
- `kit.RenderSettingRow` (`internal/tui/kit/layout.go#L613`) — **2 callers** (`settings_modal.go#L554`, `autoinvest_modal.go#L141`); `autopilot_modal.go#L265-L285` and `business_levers_modal.go#L304-L322` hand-roll divergent setting rows.
- **`m.hitRegistry` split (`mouse.go#L19-L31,L49-L56`):** Populated on every `addHit`, **never dispatched** (`handleMouse` iterates `m.hits` exclusively).

### 1.2 Three Incompatible Modal-Framing Patterns (~40 Modals)
1. **`kit.ComputeModalFrame` + `kit.RenderModalBox` (19 modals):** `status`, `settings`, `autopilot`, `autoinvest`, `active_processes`, `notification_log`, `agency_rhythm`, `sanctuary`, `business_levers`, `lifestyle`, `liquidation`, `parenting`, `elder_care`, `family_office`, `remittance`, `secrets`, `global_search`, `help`, `drawer`, `diff`/`life_review`, `journal_graph`, `Opportunity`/`Interrupt`.
2. **Ad-hoc `padV`/`padX` + `RenderModalSurface` + `lipgloss.Place` (21 modals):** `actions_hub`, `education`, `housing`, `mortgage`, `credit`, `crime`, `civic`, `dating`, `finance`, `dispute`, `contraception`, `social_circles`, `identity`, `family_plan`, `estate`, `mobility`, `travel_wedding`, `family_tree`, `bucket_list`, `job_search`, `credentials`, `plans`, `retirement`, `endscreen`, `memoir`, `Launch`/`Action Preview`.
3. **Hardcoded `(1, 2)` padding bypassing compact breakpoint + raw `lipgloss.Place` (6 modals):** `timeline_manager`, `pack_manager`, `hall_of_fame`, `tax_fire`, `visa_matrix`, `city_compare`.

### 1.3 Cursor, Checkbox & Table Drift
- **Cursors:** `"> "` (most modals), `">"` without space colliding into text (`visa_matrix_modal.go#L242`, `hall_of_fame_modal.go#L456`), `"▸ "` (`desk.go#L1072`), `"  %d) "` (`crime_modal.go#L344`).
- **Checkboxes:** `[x]` (`kit/layout.go#L623`, `pack_manager_modal.go#L162`), `[✓]` (`autopilot_modal.go#L315`), `[*]` (`agency_rhythm_modal.go#L503`), `[●]` / `(●)` (`modals.go#L51,L164`).
- **Tables:** `NewBorderlessTable` (`widgets.go#L18`) is used in only 4 places; 6 modals hand-roll fixed-width `padRightCols` tables that ignore viewport width.

---

## Pillar 2 — Spacing, Margins, Borders & Viewport Ergonomics (`120x36`, `100x30`, `80x24`)

- **[P0] 5 modals overflow width by +2 cells, slicing off their entire right border (`╮│╯`) at `80x24` and `100x30`:**
  - `visa_matrix_modal.go#L153-L279`, `city_compare_modal.go#L118-L197`, `tax_fire_modal.go#L88-L198`, `timeline_manager_modal.go#L121-L168`, `pack_manager_modal.go#L136-L183`. Passing `boxW == width` into Lipgloss `.Width(boxW)` yields `width + 2` cells because Lipgloss borders sit outside `.Width()`.
- **[P0] `life_review` overflows height on ALL viewports (`80x24`..`240x80`), slicing off footer, `[S: Export MD]` button, and bottom border** (`diff.go#L460-L462,L739-L756`).
- **[P0] `Interrupt` & `Opportunity` modals silently clip choices and footer at `80x24`** (`modals.go#L730-L845,L1226-L1315` lack `RenderScrollablePane`).
- **[P0] `tax_fire_modal.go` (92-col fixed table, 26–29 rows) & `visa_matrix_modal.go` (82+ col fixed table) clip columns and footers at `80x24`.**
- **[P1] `launch_fork` overflows height at `100x30` RU (and EN with toast)** (`modals.go#L445`), slicing off the bottom border.
- **[P1] Life Story 26-cell hanging-indent prose chimney (`desk.go#L1077-L1079`, `kit/layout.go#L533-L547`):** Indenting by full metadata prefix width crushes prose into a 15-col vertical strip when Inspect Drawer is open (same in `notification_log_modal.go#L137-L141`).
- **[P1] `kit.ComputeModalFrame` asymmetric 2-cell right margin (`kit/modal.go#L330`):** Subtracts 2 border columns that Lipgloss `.Width(boxW)` already excludes across all 19 callers.
- **[P2] Zero-cell collision between right-aligned values and scroll rail (`│`):** `status_modal.go#L377`, `views.go#L378`, `desk.go#L670`, `cashflow_view.go#L251`, `agency_rhythm_modal.go#L530`, `sanctuary_modal.go#L341`, `notification_log_modal.go#L147`, `active_processes_modal.go#L195` pass `innerW - 1` instead of `innerW - 2`.
- **[P2] 17 modals lack scroll rails/viewports entirely**, and `desk.go#L689-L695,L1325-L1333` allocates only 2 body lines to `World News` (hard-clipping empty-state text mid-sentence without ellipsis in both EN and RU) while `About You` orphans the `Monthly Budget` heading.
- **[P3] `RenderTooSmallGate` (`modals.go#L25`)** forces `boxW = 24` even at `width < 24` (clipping borders at `20x8` and emitting 10 blank lines at `0x0`).
- *Verified pass:* Zero raw `fmt.Sprintf("%Ns")` byte-padding violations across `internal/tui/`.

---

## Pillar 3 — Color Palette, Polarity & Accessibility

- **[P1] 3 raw `lipgloss.Color` truecolor calls bypass `NoColor`, Light polarity, Okabe-Ito, and High Contrast:**
  - `drawer.go#L531` (`p.TypologyColorHex`), `drawer.go#L1127` (`tv.Palette.DarkPrimary`), `hall_of_fame_modal.go#L409` (`grain.CentroidPalette.DarkPrimary`) — light pastels become illegible on white light-polarity surfaces.
- **[P2] Forced `--theme light` on dark terminals leaves unstyled black seams** between `lipgloss.JoinHorizontal(..., " ", ...)` panels (`desk.go#L1360`, `model_timelines_render.go#L603`) and around `lipgloss.Place` modals (`kit/modal.go#L346`).
- **[P2] Misleading semantic toast severity styling:**
  - `settings_modal.go#L606` & `autopilot_modal.go#L343` route `"Settings saved"` through `m.noticeToast` (`ToastWarning`), rendering success as amber `[!] Settings saved`.
  - `sanctuary_modal.go#L360` & `agency_rhythm_modal.go#L545` render error messages in informational `m.Theme.Badge` cyan instead of `Negative`/`Warning`.
  - `notification_log_modal.go#L125` renders `ToastError` with full-width padded `Critical` pills on every wrapped line.
  - `modals.go#L821,L1292` render raw `m.StatusMsg` without `kit.RenderToastBanner`.
- **[P3] `NO_COLOR=1` collapses hierarchy** (`kit/theme.go#L172-L189`): `Value`, `Muted`, `Locked`, `TabIdle`, and `Footer` are all bare `lipgloss.NewStyle()` with no faint/italic/bracket differentiation.

---

## Pillar 4 — Typography, Hierarchy & Copy (EN & RU)

- **[P0] 12 raw Go `err.Error()` leaks in player UI (`UP-71` violation):**
  - `pack_manager_modal.go#L93,L109`, `settings_modal.go#L290`, `diff.go#L270,L289,L491`, `memoir.go#L95,L100,L106,L114,L119,L124,L129`.
- **[P1] Live TTY visual corruption via `os.Stderr` `[birthseed:error_contract:raw]` spam:**
  - `internal/sim/diff.go#L237-L249` constructs bare `&Engine{}` (`handlers == nil`), causing `ComputeTimelineDiff` to spam `os.Stderr` on every preview; no-actor Launch Screen rendering emits 47–68 raw stderr lines bypassing Bubble Tea's alt-screen.
- **[P1] Outdated & factually wrong `Help` modal (`help.go#L25-L56`):**
  - Advertises `[/, Ctrl+P, K]` for Actions Hub — bare `K` actually opens **Crime & Underworld** (`model_keys_life_career.go#L154`)! Russian `Help` omits `[X]` Visa Matrix and `[H]` Hall of Fame entirely.
- **[P1] Hardcoded English leaks, wrong labels & Russian gender bugs:**
  - `secrets_modal.go#L288` (`[Hidden in Play]`), `views_v01b.go#L293,L296` (`[H:Ops]`, `[V:+Loc]`), `views_v01b.go#L1394` (`[Поездки LDR]`), `elder_care_modal.go#L130` (`Q %.0f%%`), `internal/sim/diff.go#L608` (raw `[boss]` in RU diff), `parenting_modal.go#L196` (advertises `[/]` instead of `[` / `]`).
  - Gender mismatches in RU Family Tree / End Screen / Desk: female names labelled `Дедушка`, `Сын`, `Племянник`, masculine `"Финансово независим"` for female protagonist, and `2 publications · 1 patents` (`diff.go#L561`).
  - End Screen (`endscreen.go#L379-L385,L676`) truncates crisis helplines, eulogies, and footer `[Q/Й] Выход` to 1 line even at `120x36`.
- **[P2] Visual grammar chaos (5 keycap notations, 5 Esc variants, 4 Tab-minimize variants, mixed `->` arrows):**
  - Simultaneous `[1] Life`, `[B: Book]`, `[Graph · J]`, `Inspect Drawer [i]`, `[✓ Confirm (Enter)]`, plus identical `[...]` brackets for non-hotkey status badges (`[Auto:Off]`, `[Sandbox]`, `[|| Paused]`).
  - Same modal self-contradicts (`status_modal`, `autoinvest_modal`, `liquidation_modal`, `lifestyle_modal` show `[Tab: Minimize]` in header and `[Tab: Dock]` in footer; `modals.go#L880,L1138` prints `[Tab: Minimize]` twice).
  - Compact RU footer displays duplicate `[?] ?` (`packs/core/locale/ru.yaml#L188-L189`).

---

## Pillar 5 — Navigation, Hotkeys & Interaction Consistency

### 5.1 Mouse Hitboxes & Wheel Scrolling
- **[P0] Launch Screen hitboxes shift onto WRONG actions when saved timelines exist (`modals.go#L593-L600` vs `#L702-L726`):** Clicking `[Continue]` triggers **Start New Life**; clicking `[Branches]` rerolls the seed; `[Weekly Challenge]` and Scenario list rows have 0 hitboxes.
- **[P0] End Screen `[N: New Life]` mouse click skips Hall of Fame archival** (`endscreen.go#L708-L710` vs keyboard `#L34-L36`).
- **[P0] 23 of ~40 modals have broken or dead mouse-wheel scrolling:**
  - 18 modals snap scroll back to cursor on every wheel tick (unconditional `if rl < reqOff` instead of `ensureCursorVisible`).
  - 4 modals discard `maxOff` and never call `registerPaneRect` (`parenting`, `elder_care`, `family_office`, `remittance` — `family_office` scrolling is 100% dead).
  - 1 modal passes width/height instead of absolute `(x2, y2)` (`secrets_modal.go#L323`).
  - `agency_rhythm`, `sanctuary`, `active_processes` never call `ensureCursorVisible` (keyboard `down` goes off-screen); `city_compare` wheel cycles City Slot 0; `tax_fire_sim` wheel mutates Safe Withdrawal Rate!
- **[P1] 5 modals have 0 mouse hitboxes (`parenting`, `elder_care`, `family_office`, `remittance`, `secrets`)**, 3 more have only `[Esc]` clickable, 4 place blind right-aligned close hitboxes over left-aligned footers (`tax_fire`, `visa_matrix`, `city_compare`, `hall_of_fame`), and stale mouse hitboxes persist across `tea.WindowSizeMsg` (`model_update.go#L23-L26` never calls `m.clearHits()`).

### 5.2 Keybindings, Minimize & Cyrillic ЙЦУКЕН
- **[P0] Cyrillic ЙЦУКЕН hazards (`keymap.go#L11-L26`):**
  - Physical `/` in Russian layout sends `.` → triggers `[.] Step One Month` instead of opening Actions Hub!
  - `'ж': ':'` breaks Chronicle scroll-down (`case ";":` at `model_keys_life_career.go#L53`).
- **[P0] 3 modals marked `minimizable: true` fail to minimize (`business_levers`, `agency_rhythm`, `sanctuary`):** `model_minimize.go` lacks cases for all three; `business_levers` `Tab` mutates `m.Playing = false` and leaves the modal stuck open.
- **[P1] Fragmented modal navigation (`q`, `Tab`, `j/k`, `l`):**
  - `q` closes 6 modals, quits on `endscreen` (2x) and `too_small` (1x instant quit!), and does nothing in ~34 modals.
  - `j`/`k` rejected by 25 modals and hijacked for domain actions in 5 (`mortgage`, `secrets`, `job_search`, `journal_graph`, `crime`).
  - `l` toggles EN/RU language inside 11 modals — in `autoinvest_modal.go#L62-L70`, `h` decrements a setting while `l` switches the entire game to Russian!
  - Launch Sandbox binds 23 terminal-hostile shortcuts (`Ctrl+B` tmux, `Ctrl+A` screen, `Ctrl+J` LF, `Ctrl+D` EOF, `F3..F8`), and advertises dead plain-letter `[R]/[V]/[L]/[X]` buttons while city search traps all letters.
  - `visa_matrix_modal.go#L48-L76` search input lacks `isMouseEscapeFragment`, `msg.Alt` guard, and `Ctrl+H` backspace.

---

## Pillar 6 — Information Density & Cognitive Load

- **[P1] 40+ modals with colliding per-tab single-letter hotkeys (`N`, `Y`, `[`/`]`, `G`)** and an inaccurate `Help` modal.
- **[P2] Toolbar overload on `Social` (13 buttons), `Items` (10), and `Markets` (8)** — collapses to 3-char cryptic labels or clips off `80x24` RU (`[R...`, `[V:$...`, `[M:Бр...`).
- **[P2] Stat duplication across HUD + `About You` + `Inspect Drawer`** while actionable CTAs scroll off the bottom of `About You`.
- **[P3] Weak primary-next-action hierarchy** when paused with no interrupts.

---

## Pillar 7 — Prioritized Remediation Plan

1. **P0 Core Fixes:** Single-slice Launch bottom bar rendering+hitboxes (`modals.go`), End Screen mouse archival (`endscreen.go`), eliminate all 12 `err.Error()` UI leaks + `os.Stderr` spam (`diff.go` bare engine & no-actor preview), migrate 5 overflowing modals + `life_review`/`Interrupt`/`Opportunity` to `kit.ComputeModalFrame` + `RenderScrollablePane`, fix wheel scrolling across all 23 modals, wire/clean `minimizable` in `model_minimize.go`, fix `keymap.go` `'ж': ';'` + RU-safe Actions Hub hint.
2. **P1 Unification & Ergonomics:** Dispatch `m.hitRegistry` in `mouse.go`, adopt `kit.RenderModalShell`/`RenderTabStrip`/`RenderActionBar`, fix `kit.ComputeModalFrame` `innerW` + `clearHits()` on resize, add mouse hitboxes to the 5 mouse-dead modals, fix Life Story 2-cell hanging indent, standardize `Esc`/`j`/`k`/`Ctrl+L`/`Tab` across all 40 modals, replace Launch Sandbox's 23 `Ctrl+*` keys with a selectable form list, fix `help.go` and remaining RU leaks.
3. **P2/P3 Visual Polish:** Gate raw `lipgloss.Color` on polarity/accessibility modes, paint forced-polarity inter-panel seams, reserve `innerW - 2` scroll-rail gutter, unify `[K]` keycaps vs `RenderBadge` status pills, fix toast severity routing (`settings`/`autopilot`/`sanctuary`/`agency_rhythm`), collapse >100w toolbar overflow into `[/] More`, and auto-collapse empty Desk `World News` to 1 line.
