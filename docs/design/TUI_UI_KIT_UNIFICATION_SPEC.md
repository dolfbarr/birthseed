# Worldline `v1.0.2` Technical Specification: TUI UI-Kit Unification, UX Contract Fixes & Accessibility

- **Status:** Audited & Scheduled for `v1.0.2` (`TUI UI-Kit Unification, UX Contract Fixes & Accessibility`)
- **Target Release:** `v1.0.2`
- **Companion Specs:** [`ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md`](ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md), [`V10X_DEAD_HOOKS_AND_UX_PARITY_SPEC.md`](V10X_DEAD_HOOKS_AND_UX_PARITY_SPEC.md), [`GOOGLE_STITCH_TUI_DESIGN_PROMPT.md`](GOOGLE_STITCH_TUI_DESIGN_PROMPT.md), [`VISUAL_GUIDELINES.md`](VISUAL_GUIDELINES.md)
- **Primary Packages:** `internal/tui`, `internal/tui/kit` (or `internal/tui/kit_*.go` staged extraction), `cmd/worldline`, `internal/tuishot`

---

## 1. Executive Summary & Baseline Audit

A full structural audit of `internal/tui` establishes that the `v1.0.0` terminal interface suffers from massive modal/component duplication, ad-hoc hit-testing, layout/input Z-order inversions, keyboard layout collisions, and silent failure paths:

- **File Inventory (`internal/tui/`):** `48` non-test `.go` files total — `6` kit/foundation files (`1,128 LOC`), `32` modal/overlay files (`16,916 LOC`), and `model.go` (`4,349 LOC`).
- **Surface Inventory:** `39` overlay/modal/gate screens (`26` minimizable, `8` non-minimizable command/search/config/viewer screens, `3` fullscreen gates, `2` help/drawer overlays), `3` top-level views (`viewLife`, `viewCareerMoney`, `viewPeopleWorld`), and `8` `Tab` enum values (`TabDesk`, `TabCareer`, `TabBusiness`, `TabMarkets`, `TabItems`, `TabCashflow`, `TabSocial`, `TabWorld`).
- **State Bloat (`model.go:257-528`):** `188` of `255` fields (`73.7%`) on `Model` hold modal/overlay state:
  - `36` `Show*` booleans + `2` sentinels (`ActiveOppID`, `PendingCmd` / `ActivePreview`)
  - `38` cursor ints + `CareerCursor`
  - `5` tab/section ints, `22` sub-picker `*Idx`, `5` `*Scroll` fields duplicating `PaneScroll`, `1` `EduStep`
  - `23` `*Notice` strings + `StatusMsg` + `ConfigWarning`
  - `80`-field `MinimizedModal` flat union spanning `26` `MinimizedModalKind` constants
- **Dispatch Duplication:** `167` duplicated core dispatch branches / `239` total per-modal touchpoints across:
  - `Update` raw keys (`5`)
  - `handleKey` (`37`)
  - `RenderFrame` (`39`)
  - `handleWheel` (`34`)
  - `MinimizeActiveModal` (`26`)
  - `ReopenMinimizedModal` (`26`)
  - `isModalBlockingClock` (`35`)
  - `RestartNewLife` (`37`)
- **Zero Polymorphism & Structural Repetition:**
  - `0` Go interfaces for modals/overlays
  - `0` modal stack (boolean precedence soup)
  - `24` local copies of `hitSpec` / `crimeHitSpec` across `23` files
  - `37` copies of `startX` centering math across `31` files
  - `29` copies of `padV`/`padX`, `35` inline `.Padding(...)` overrides (`34` on `ModalBox`, `1` on `PillMuted`)
  - `14` distinct wide `boxW` caps (`56..114`), `6` inconsistent compact breakpoints (`height<=25 || width<96` x18, `<92` x3, `<90` x5, `height<=25` x3, dual Memoir breakpoint; `7` overlays with **zero** compact reduction: `Opportunity`, `Interrupt`, `GlobalSearch`, `Help`, `JournalGraph`, `TimelineDiff`, `InspectDrawerOverlay` — causing `Help` to clip vertically at `24h` when `LogPath != ""`)
  - `8` redundant `Theme.Rule.Render(Theme.RuleLine(...))` double-renders

`v1.0.2` replaces this copy-pasted modal scaffolding with a unified UI-Kit, single modal stack + minimizable dock, unified mouse/wheel contract, unified notification/toast system, keyboard & ЙЦУКЕН parity, and accessible color/non-TTY modes before any new `v1.0.3+` modals are added.

---

## 2. Target UI-Kit Architecture (`internal/tui/kit` / `kit_*.go`)

### 2.1 Package & DAG Boundary

- **Recommended Option A (`internal/tui/kit`):** Pure UI primitive package importing **only** Go stdlib + Charmbracelet (`bubbletea`, `lipgloss`, `bubbles` if needed), with **zero** imports of `internal/sim`, `internal/kernel`, or `internal/domain/*`. Complies strictly with `golangci-lint` `depguard` rules and keeps UI primitives unit-testable in isolation.
- **Alternative Phased Option B (`internal/tui/kit_*.go`):** Land primitives in `package tui` first alongside modal migrations, then extract to `internal/tui/kit` within `v1.0.2` once symbol boundaries stabilize.

### 2.2 Single `Modal` Interface, Stack & Minimizable Dock

Replace all `36` `Show*` booleans, `26` `MinimizedModalKind` cases, and `80`-field `MinimizedModal` union with a stack + dock model:

```go
type Modal interface {
    ID() string
    Title(lang string) string
    Minimizable() bool
    IsBlockingClock() bool
    HandleKey(msg tea.KeyMsg, ctx *ModalContext) ModalAction
    HandleWheel(msg tea.MouseMsg, ctx *ModalContext) bool
    Render(w, h int, ctx *RenderContext) string
}
```

- `Model.modalStack []Modal`: Top of stack (`len-1`) owns **both** top render layer and first keyboard/mouse dispatch — structurally eliminating Render vs Input Z-order inversion.
- `Model.minimizedDock []Modal`: Minimized modals remain live instances on the dock; reopening pushes the exact instance back onto `modalStack` with preserved internal state.
- `RenderModalShell(...)`: Single shared frame compositor for title bar, close/minimize header pills, content pane, footer action bar, and dock chip bar.

### 2.3 Eight Core UI-Kit Primitives

1. **`ModalFrame`:** Standard responsive box width/height computation (`height<=25 || width<96` compact breakpoint unified across **all** overlays including the 7 currently unadapted overlays), standardized border/padding tokens (removing 35 inline `.Padding(...)` overrides), and exact `startX = (termW - lipgloss.Width(modal)) / 2` centering (replacing 37 manual copies).
2. **`SplitPaneLayout`:** Responsive 2-column splitter (`leftW`, `rightW`, stacked fallback on compact terminals) eliminating 8 copy-pasted split layouts and 8 raw `lipgloss.NewStyle().Width(...)` wrappers in `diff`, `endscreen`, and `memoir`.
3. **`ActionBar` / `TabStrip`:** Reusable horizontal button strip and sub-tab bar with exact measured hitboxes per pill, eliminating 7 local `addBtn` closures and fixing `renderSubTabs` off-screen hit overflow (`views.go:85`).
4. **`Badge` / `StatusTag`:** Normalized pill styles (`PillOK`, `PillWarn`, `PillCrit`, `PillMuted`, etc.) ensuring every status pill accounts identically for horizontal padding in hitbox width calculations.
5. **`SelectableList` + `DetailRailCard`:** Standardized cursor list with integrated `PaneScroll` tracking, mouse wheel synchronization, keyboard navigation (`Up`/`Down`/`j`/`k`/`PgUp`/`PgDn`/`Home`/`End`), and right/bottom detail card. Absorbs 10 manual scroll loops, `Crime` Tab 0, Store Catalog (`items_view.go:530-687`), and 4 duplicated detail footers.
6. **`KeyValue` + `SettingRow`:** Uniform label/value alignment and option cycler / toggle / stepper rows for settings and configuration forms.
7. **`MetricFormat` + `Meter`:** Unified formatting for money, percentages, deltas, progress bars, and fixed-range sparklines (absorbing `renderFixedRangeSpark` from `journal_graph.go:290`).
8. **`TextChrome` + `IconSet`:** Moves `pickLang`, `minInt`, `maxInt`, and `clampInt` into kit helpers; provides `Theme.FitWidth`, `ClampLine`, and `JoinLeftRight` honoring `--ascii` mode; removes duplicate `WrapText` and redundant `Theme.Rule.Render(Theme.RuleLine(...))` double-renders (`8` call sites); reconciles `icons.go` against [`VISUAL_GUIDELINES.md`](VISUAL_GUIDELINES.md) §2 and fixes `hud.go:53` Nerd glyph trailing space stripping.

### 2.4 Six Canonical Modal Archetypes

Consolidate all `39` existing screens plus planned `v1.0.x` modals into `6` canonical archetypes:

| # | Archetype | Current & Planned Screens Consolidated |
|---|-----------|----------------------------------------|
| 1 | **Command Palette / Search** (`2`) | `ActionsHub`, `GlobalSearch` |
| 2 | **Selectable List Picker** (`9` + `2`) | `Housing`, `JobSearch`, `Credentials`, `Plans`, `Dispute`, `BucketList`, `Travel`, `Retirement`, `Credit` + planned `LifestyleModal`, `TradeLiquidationModal` |
| 3 | **Form / Option-Cycler Configurator** (`11` + `1`) | `Settings`, `Autopilot`, `Dating`, `Finance`, `Contraception`, `SocialCircles`, `Identity`, `FamilyPlan`, `Estate`, `Wedding`, `Mortgage` + planned `AutoInvest` *(consolidates `4,578 LOC` across Clone Clusters 1 & 2)* |
| 4 | **Multi-Step Wizard** (`1`..`3`) | `Education` (4-step), `LaunchFork`, `Mobility` |
| 5 | **Preview / Blocking Decision** (`3`) | `ActionPreview`, `Opportunity`, `Interrupt` (`IntrBox`) |
| 6 | **Tabbed Hub & Reader / Diagnostics** (`12` + `1`) | `Civic`, `Mobility`, `FamilyTree`, `Crime`; `TimelineDiff`, `LifeReview`, `Memoir`, `JournalGraph`, `Help`, `InspectDrawerOverlay`, `EndScreen`, `TooSmallGate` + planned `StatusInspectorModal [W]` |

---

## 3. Critical UX, Mouse, Scroll & Input Bug Fixes (`v1.0.2`)

1. **Render vs. Input Z-Order Inversion (`model.go:1508-1651` vs `4144-4266`):**
   - `TierTooSmall`, `ShowHelp`, `ShowDiff`, `ShowMemoirReader`, `ShowLifeReview`, and `ShowJournalGraph` currently render **above** Layer-1 modals / `ActionPreview`, while `handleKey` dispatches keys **below** them.
   - **Fix:** Unified `modalStack` drives both draw order (bottom-to-top) and key/mouse dispatch (top-to-bottom).
2. **Inter-Frame Stale-Hitbox Leak (`mouse.go:39-41,58-60`):**
   - Opening, closing, or minimizing a modal inside `Update()` does not call `clearHits()`, allowing rapid consecutive clicks or wheel ticks to hit the previous screen's regions before `RenderFrame()` executes.
   - **Fix:** Always invoke `clearHits()` on any modal stack transition (`Push`, `Pop`, `Minimize`, `Reopen`, tab switch) inside `Update()`.
3. **`GlobalSearch` Footer Hitbox Mismatch (`global_search.go:224-228`):**
   - Entire footer string (`[Enter] Relocate · [Esc] Close · [Ctrl+V] Visas`) is registered under a single hitbox sending `tea.KeyCtrlV`, causing clicks on `[Esc] Close` or `[Enter] Relocate` to jump to Mobility.
   - **Fix:** Replace with `ActionBar` assigning distinct hitboxes (`Enter`, `Esc`, `Ctrl+V`) to each token.
4. **HUD Line 2 Hitbox Width Drift (`hud.go:305,368,385,557`):**
   - `Critical` pills `EmergencyHousing`, `WiretapPct`, and `ActiveDisaster` omit `.Padding(0,1)` (`+2` cells width), shifting the X coordinates of every clickable pill to their right by 2 cells; `[Queue: N]` renders with `onClick: nil`.
   - **Fix:** Normalize pill width helpers via `Badge`/`StatusTag` and wire `[Queue: N]` click handler.
5. **Wheel-vs-Cursor Snap Fight & Partial Scroll Reset:**
   - `19` modal panes and `3` base panes (`markets_equities`, `easy_funds`, `biz_launch`) fight between mouse wheel scroll and cursor auto-centering because `mouse.go:61-88` lacks the `__cur_*` change-tracking guard implemented by only 6 panes.
   - `resetModalPaneScrolls()` (`viewport_pane.go:170-177`) clears only `6` of `27` modal pane IDs.
   - Store Catalog (`items_view.go:530-687`) lacks `RenderScrollablePane` / `PaneRect`.
   - **Fix:** Move wheel/cursor delta tracking into `SelectableList` / `PaneScroll`, reset all active modal pane IDs on lifecycle boundaries, and migrate Store Catalog onto `SelectableList`.
6. **Broken Auto-Play Resume on Modal Close:**
   - `Estate` (`estate_modal.go:344-347`) and `FamilyPlan` (`family_plan_modal.go:121-124`) ignore `maybeResumeAutoPlay()` completely.
   - `Autopilot` (`262-265`), `Settings` (`357-360`), and `JournalGraph` (`270-273`) skip `maybeResumeAutoPlay()` on mouse-driven close.
   - **Fix:** Centralize `maybeResumeAutoPlay()` inside `ModalStack.Pop` / close lifecycle so neither keyboard nor mouse close paths bypass it.
7. **Keyboard Collisions, Russian ЙЦУКЕН Layout & Hotkey Parity:**
   - Physical `/` on Russian ЙЦУКЕН emits `.` -> silently triggers `StepOneTurn` instead of opening Actions Hub. **Fix:** Add `Ctrl+K` / `Ctrl+P` command-palette bindings alongside `/` and normalize physical-key aliases (`ё`/`ж`/`э`, `pgdn`).
   - Remove bare `q` quit binding from `17` modals (`Esc` closes modals) and gate `q` on main view / `EndScreen` / `LaunchFork` with explicit quit confirmation.
   - Stop binding `Space` to immediate-execute actions in `6` modals (`Estate`, `FamilyPlan`, `Identity`, `Dispute`, `JobSearch`, `Mobility`).
   - Wire numeric `1`/`2` keys explicitly advertised by `MobilityModal` (`mobility_modal.go:337-338`).
   - Reconcile `help.go` vs actual active hotkeys: `[G]` Global Search works only on `TabWorld` and is shadowed on other tabs -> promote `[G]` globally; align `ActionsHub` (`[F]` Fork vs `[K]`); drop or document legacy `4`/`5`/`6`; fix `Ctrl+L` language toggle so it works while modals are open.
8. **Under-18 Guard, Pro Markets Focus & Focus/Cursor Invariants:**
   - `handlePaneKey` (`model.go:2550-2592`) does not block `<18` input on `viewCareerMoney`. **Fix:** Enforce unified age/capability guard in pane dispatcher.
   - `Pro Markets` (`views.go:229,248,330,358`) ignores `MarketsFocusBonds`: both Equities and Bonds tables render `>` cursor and wheel/`PgUp` move only Equities. **Fix:** Bind focus state exclusively to the active table and route wheel/paging to hovered or focused pane.
   - Fix inverted `Selected` vs `Locked` styling in `Opportunity`, `Interrupt`, and `EndScreen` (where `Locked` hides the cursor).
   - Fix `cashflow_view.go:226` compact `cashflow_out` Y1 off-by-1 hitbox error.
9. **Non-Destructive Notifications, `StatusMsg` Suppression & Zero Silent Failures:**
   - `model.go:4339-4345` shrinks `maxStatusW < 10` on `80–87` cols **and** `112–126` cols (including standard `120x36`!), silently suppressing `StatusMsg`.
   - `14` modals overwrite their footer buttons whenever `*Notice != ""`.
   - **Fix:** Replace `25` untyped `*Notice` / status strings with typed `Toast{Text string, Level ToastLevel, Sticky bool}` rendered in a dedicated non-destructive banner/slot that never hides footer controls and never suppresses alerts at `120x36` or `80x24`.

---

## 4. Accessibility & Cross-Terminal Compatibility Integration (`v1.0.2`)

Full findings are cataloged in [`ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md`](ACCESSIBILITY_AND_TERMINAL_COMPAT_AUDIT.md). All Backlog #5 items are promoted into `v1.0.2` alongside UI-Kit unification:

- **`ColorMode` setting (`SettingsModal`):** `default`, `colorblind_okabe_ito`, `high_contrast` token palettes routed through `Theme`.
- **`ColorPolarity` setting & startup probe fix:** `auto` / `dark` / `light`, replacing broken `lipgloss.SetHasDarkBackground` assumptions with validated foreground/background contrast pairs.
- **7 Non-Color Cues:** Ensure status severity, positive/negative deltas, focus vs selection, locked/disabled actions, active hazards, and chart series never rely solely on color (`+`/`-`, `[!]`, `[LOCKED]`, distinct borders/prefixes).
- **`--no-mouse` flag & Non-TTY Guard:** Disable mouse capture cleanly when `--no-mouse` is passed or when stdin/stdout is not an interactive TTY (returning explicit diagnostic exit error on non-TTY interactive launch without `--ascii`/headless flag).
- **`--ascii` Frame Sanitizer & Input Fixes:** Enforce `sanitizeASCIIFrame` across 100% of frame outputs in `--ascii` mode, add `Alt`-modifier key guard so terminal shortcuts are not swallowed as character input, and fix Windows `Space` key string handling.

---

## 5. Verification Plan (`v1.0.2`)

- **UI-Kit Unit Tests (`internal/tui/kit`):** Frame sizing across `80x24`, `96x28`, `120x36`, `160x48`; hitbox coordinate exactness vs `lipgloss.Width` / `lipgloss.Height`; scroll clamping; `--ascii` sanitization.
- **Golden Visual Snapshots (`internal/tuishot` + `tuishot_test.go`):** Zero footer button obstruction on `Toast`, zero clipping on `Help` at `80x24`, visible `StatusMsg` at `120x36`, single active cursor in `Pro Markets`, and parity across `ColorMode` / `ColorPolarity` presets.
- **Interaction & Input Tests:** Stack push/pop `clearHits()` verification, Russian ЙЦУКЕН alias dispatch (`/` / `.`), zero `<18` `viewCareerMoney` bypass, `maybeResumeAutoPlay()` across keyboard & mouse closes on all modal archetypes.
- **Full Regression Gate:** `go test -race ./...`, `golangci-lint run`, `bash scripts/check_repo_hygiene.sh`.
