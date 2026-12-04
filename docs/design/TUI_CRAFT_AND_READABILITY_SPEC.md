# Worldline TUI Craft, Multi-Line Wrapping & Visual Readability Specification (v0.10.4)

- **Target Release:** `v0.10.4` (`S/M` scope, `internal/tui` + locale/shot tests; zero kernel or simulation mutation)
- **Prerequisite Baseline:** Builds directly atop `v0.9.0` (`SimVersion = "0.9.0"`) and composes cleanly with `v0.10.0` (`docs/design/V010_ACTIONS_HUB_CONFIG_SPEC.md`: Modal Minimize Dock `[Tab: Minimize]`, Auto-Hide Empty Opportunities Panel, Styled Native TUI Life Dossier, On-Demand Job Search Modal, HUD Reputation polish, and Display Currency)
- **Build & Runtime Invariants:** `CGO_ENABLED=0` static binaries across Linux/macOS/Windows, deterministic headless rendering (`internal/tui/layout_test.go` + `tools/tuishot`), strict frame containment at `120×36`, `100×30`, and `80×24`, WCAG AA (`>= 4.5:1`) Light/Dark `AdaptiveColor` contrast, `NO_COLOR` / `--ascii` / Unicode / Nerd Font parity, exact mouse hit-testing, and full `en`/`ru` + Cyrillic ЙЦУКЕН parity

---

## 1. Empirical Visual Audit of Current `v0.9.0` Screens

Direct pixel inspection of `21` rendered `tuishot` PNGs in `docs/playthroughs/screenshots/` paired with a full grep of `internal/tui` (`236` calls to `FitWidth(...)` across `13` files) reveals a systemic layout anti-pattern: **single-line `FitWidth(..., innerW)` clipping destroys primary player data with `…` directly above `10–22` completely empty vertical rows.**

### 1.1 Per-Screen Truncation & Wasted-Space Inventory

| Screen / Component | Source Location | Screenshot Evidence | Exact Observed Clipping Defect | Unused Vertical Space |
| :--- | :--- | :--- | :--- | :---: |
| **HUD Line 2 (Net Worth)** | `internal/tui/hud.go:142-210`, `276-290` | `09_social_peers_ru_120x36.png`, `17_items_shop_ru_120x36.png`, `10_compact_desk_ru_80x24.png`, `11_compact_markets_en_80x24.png` | `joinLeftRight` truncates the left vitals strip whenever status pills (`[Песочница] ВЫГОРАНИЕ` / `[Sandbox] BURNOUT`) are active: Net Worth becomes `$550,8…` (`120×36` RU & `80×24` EN) and `Капита…` (digits completely erased in `80×24` RU). | N/A (1-line chrome; caused by pill/label width bloat) |
| **HUD Line 1 (City)** | `internal/tui/hud.go:31-79` | `02_desk_ru_100x30.png` | City name clips to `Бер…` at `100×30` RU because `stagePart` (`(Взрослая жизнь)`) and full `[График жизни]` button consume `~44` cells. | N/A (1-line chrome) |
| **Global Footer** | `internal/tui/model.go:2122-2133`, `packs/core/locale/{en,ru}.yaml:144-149` | `02_desk_ru_100x30.png`, `06_world_timelines_ru_120x36.png`, `10_compact_desk_ru_80x24.png`, `11_compact_markets_en_80x24.png` | `[?] Справка` / `[?] Help` drops to `…` at `100×30` and `80×24`, and whenever `StatusMsg` is non-empty (`Forked timeline: fork-1`). | N/A (1-line chrome) |
| **`[1] Life` — World News Box** | `internal/tui/desk.go:214-234` | `02_desk_ru_120x36.png`, `02_desk_ru_100x30.png` | Empty-state copy clips to `Новостей по вашей стране и активам пока…`; populated headlines force 1-line `FitWidth`. | **`4` blank rows** (`120×36`), **`2` blank rows** (`100×30`) |
| **`[1] Life` — Opportunities Strip** | `internal/tui/desk.go:424-476` | `02_desk_ru_120x36.png`, `02_desk_ru_100x30.png`, `10_compact_desk_ru_80x24.png` | Empty-state copy clips to `…выберите «Поиск возмож…` (auto-hidden when empty in `v0.10.0`, but active opportunity rows at `desk.go:448` still hard-clamp to 1 line). | **`2` blank rows** inside strip + `10` blank rows above in Life Story |
| **`[1] Life` — Character Profile (`100×30` & `80×24`)** | `internal/tui/desk.go:106-211`, `485-502` | `02_desk_ru_100x30.png`, `10_compact_desk_ru_80x24.png` | At `100×30` (`leftW=37`, `innerW=33`): Traits (`Черты: Любознательный, Чуткий · …`), Natural (`Хлад…`), Rent (`Жильё: €1…`), and active Focus hint (`-стресс, +здор…`) all clip. At `80×24`: role clips (`Спец. (Удалёнк…`) and every Chronicle entry forces 1-line clipping (`desk.go:350`). | `1–2` rows (`100×30`); Chronicle wastes `1` blank row below feed |
| **`[2] Career` — Profile, Taxes & Resume** | `internal/tui/views.go:417-538` | `18_career_grades_en_120x36.png`, `18_career_grades_ru_120x36.png`, `18c_career_resume_ru_80x24.png` | **Severe:** At `120×36`, `leftW=51` (`innerW=47`) causes **all 6 core rows** to clip: `Credit: 6…` (RU: `Кредит: …` — entire number gone), `Tax Country: Germany (19…` (RU: entire rate gone), `Living Costs: … + Dail…`, `Degrees: Bachelor (CS & IC…`, `Senior Software Engineer … (Region…`, `Resume: Tech Senior (3y 6m) · Finance Entry (1…`. Paradoxically, `80×24` (`innerW=76`) shows more profile data than `120×36`. | **`16` blank rows** below `Owned Gear` at `120×36` |
| **`[2] Career` — Job Listings (and `v0.10.0` Job Search Modal)** | `internal/tui/views.go:545-622` | `18_career_grades_en_120x36.png`, `18_career_grades_ru_120x36.png`, `18c_career_resume_ru_80x24.png` | Every single vacancy line concatenates 7 fields with `·` (`grade + name + lock + match + salary + degree + remote + edu + workload`), clipping salary (`€9,58…`), degree requirement (`Deg: Bach…`), remote tier, and workload on 6/6 rows. | **`20` blank rows** below row 6 at `120×36` |
| **`[2] Career` — Businesses** | `internal/tui/views_v01b.go:99-189` | `08_business_drawer_ru_120x36.png` | `ui.business.empty` (`100+` chars) and long business/sector rows truncate on 1 line; when `[i]` Drawer is open (`mainW=85`), view collapses to compact stacked mode. | **`9` blank rows** (`Owned`) + **`4` blank rows** (`Launch`) |
| **`[2] Career` — Markets & Bonds** | `internal/tui/views.go:135-214`, `internal/tui/items_view.go:337-410` | `03_markets_ru_120x36.png`, `11_compact_markets_en_80x24.png` | At `80×24` Easy Mode (`11_compact_markets_en_80x24.png`), **Fund 3 (`Global Technology Growth Fund`) is silently dropped** (`items_view.go:346`) and portfolio holdings #3–#4 are silently dropped (`items_view.go:378`) with zero scroll indicator. Empty portfolio string (`items_view.go:394`) truncates on 1 line. | **`10–19` blank rows** at `120×36`; silent drop at `80×24` |
| **`[5] Items` (`My Stuff & Shop`)** | `internal/tui/items_view.go:60-221` | `17_items_shop_ru_120x36.png` | Left panel empty message clips (`Выберите предмет с…`) above **22 empty lines**. Right catalog clips license titles (`Аттестация инженера (PE / …`, `Статус адвоката (Bar / 2. …`) because right-aligned price + `[Недоступно]` squeezes the name column. | **`22` blank rows** on left panel |
| **`[3] People` (`Family & Peers`)** | `internal/tui/views_v01b.go:332-442` | `09_social_peers_ru_120x36.png` | Flat `·`-delimited strings with no generational hierarchy (`Grandparent`, `Father`, `Aunt/Uncle`, `Friend`, `Memorial` stacked flatly); long trait lists and long names clip; unlabeled `$0` trailing wealth figure. | **`5` blank rows** (`Peers`), **`3` blank rows** (`Family`) |
| **`[3] World & Cities`** | `internal/tui/views.go:712-826` | `06_world_timelines_ru_120x36.png` | World News headlines on bottom-right clip mid-verb on 8 of 16 visible rows (`(Стамбул)…`, `перешла…`, `об…`, `о…`, `Ко…`), making news unreadable. | **`10` blank rows** on left column under Timelines |
| **`[i]` Inspector Drawer** | `internal/tui/drawer.go:98-382` | `08_business_drawer_ru_120x36.png`, `09_social_peers_ru_120x36.png` | Narrow `innerW` (`26–30` cells) clips drawer target title (`Предприятие: Технологии (Берл…`), opportunity `Detail` (`drawer.go:128`), `Traits`, `Resume`, `Stretch role` warning (`drawer.go:186`), and modifier `SourceText` (`drawer.go:375`) on 1 line. | **`13–16` blank rows** below `[i/Ш · Esc] Закрыть` |
| **`Action Preview` Modal** | `internal/tui/modals.go:414-526` | `04_preview_modal_ru_120x36.png`, `04_preview_modal_en_120x36.png` | Plain unaligned text list; uncolored guaranteed delta (`Стресс: 0 -> 3 (+3)`); no visual probability bar; 11 unaligned raw factor lines including a red **`-0%`** (`Stretch above comfort zone: -0%` / `Выше зоны комфорта: -0%`); un-wrapped outcome lines that clip at `80×24`; overflows vertically when factor count + deltas exceed `20` lines at `80×24`. | Modal has no scroll container and poor horizontal density |
| **`End Screen`, `Journal Graph`, `Timeline Diff`** | `internal/tui/endscreen.go:184`, `journal_graph.go:198`, `diff.go:215,341` | `16_end_succession_ru_120x36.png`, `15_journal_graph_ru_120x36.png`, `07_timeline_diff_ru_120x36.png` | All 5 `Key Moments` clip in End Screen (`— П…`, `вашим д…`); 4 of 11 period events clip in Journal Graph (`(+8% …`, `оффе…`); `Only in A` clips in Timeline Diff (`(Германия) (…`). | `3–6` rows inside modal / scrollable viewport unused |

### 1.2 Latent Hit-Box & Width-Measurement Bugs Found in Audit

Code inspection uncovered three deterministic mouse/width bugs that `v0.10.4` fixes alongside the visual overhaul:

1. **Modal X-Offset Drift (`boxW` vs `lipgloss.Width(modal)`):** `Theme.ModalBox` (`styles.go:110`) sets `Border(border).Padding(1, 2)`. In Lipgloss v1, `.Width(boxW)` sets content+padding width *excluding* the 2-cell left/right border, so total rendered width is `boxW + 2`. `RenderLaunchFork` (`modals.go:237`) correctly computes `modalW := lipgloss.Width(modal)`, whereas `RenderOpportunityModal` (`modals.go:388`), `RenderActionPreviewModal` (`modals.go:503`), `RenderInterruptModal` (`modals.go:599`), `RenderEducationModal` (`education_modal.go:413`), `RenderEndScreen` (`endscreen.go:290`), and `RenderJournalGraphModal` (`journal_graph.go:218`) compute `(width - boxW) / 2`, shifting mouse hit-boxes right by `1` cell.
2. **`len([]rune(...))` Instead of `ansi.StringWidth(...)`:** Used for mouse hit-box widths in `desk.go:256-257, 488`, `modals.go:398-399, 506-507, 517`, `endscreen.go:317, 324, 330`, `journal_graph.go:238-240`, and `palette.go:772`. This violates `AGENTS.md` §3 and drifts whenever 2-cell Nerd Font or wide Unicode glyphs appear inside button labels.
3. **Negative Zero Odds Factor Rendering (`modals.go:472-476`):** `fmt.Sprintf("%+.0f%%", f.Delta*100)` prints `-0%` in red whenever `-0.005 < f.Delta < 0` (observed verbatim in `04_preview_modal_en_120x36.png` and `04_preview_modal_ru_120x36.png`).

---

## 2. Smart Multi-Line Wrapping & Viewport Architecture (Zero-Truncation Rule)

### 2.1 Wrapping Policy Matrix: Wrap vs. Column-Aligned vs. Clamped

Blindly wrapping every string harms scannability in tabular lists; blindly clamping every string causes the `v0.9.0` truncation defects. `v0.10.4` enforces a strict three-tier layout contract:

| Tier | Policy | Applies To | Rule |
| :--- | :--- | :--- | :--- |
| **Tier A: Multi-Line Flow (Zero-Truncation)** | **Always wrap** with hanging indent; never clip prose or metadata while vertical space (or scroll) exists. | Character Profile fields (Degrees, Traits, Natural qualities, Tax Residency, Living Costs breakdown, Current Role, Resume History), Inspector Drawer cards & modifier provenance, Action Preview effects/outcomes/errors, Opportunity & Interrupt descriptions + choices, World News headlines, Chronicle entries (wide + compact selected/all), End Screen Key Moments, Journal Graph Period Events, Empty-state copy. | Wrap via `ansi.Wrap` (never bare `FitWidth`); cap pathological single items only at explicit `maxLines` (`2–4`) inside multi-item feeds, or `0` (unlimited inside `ScrollablePane`). |
| **Tier B: Aligned Table / Scannable List + Detail Strip** | **Keep 1-line aligned columns** for fast vertical scanning, **paired with a wrapped 2–3 line Selected Detail Footer** (or `[i]` Drawer) so zero characters are permanently hidden. | Markets Equities table (Pro Mode), Sovereign Bonds table, World Macro Economies table, Active Cities list, Shop Catalog (`[5] Items`), On-Demand Job Search list, Command Palette / Actions Hub rows, Education Faculties picker. | Columns align vertically via `lipgloss/table` or fixed-width right-aligned cells; the currently selected row expands cleanly in a dedicated bottom detail card (e.g. full license title + eligibility reason in Shop; full role title + degree/workload/remote in Job Search). |
| **Tier C: Strict 1-Line Structural Chrome** | **Never wrap** (preserves exact `Y=0..2` HUD and `Y=H-1` footer invariants). | HUD lines `0–2`, sub-tab strips (`Y=3`), action button bars (`Y=4`), global footer (`Y=H-1`). | Use responsive abbreviation tiers (`>=114`, `100..113`, `80..99`) and priority shedding so **numeric vitals (Cash, Net Worth, HP, Stress, Edu, Rep) never truncate** before secondary tags (`[Sandbox]`, life stage parenthetical). |

### 2.2 Critical Upstream `x/ansi` Findings & Wrapping Helper Contract (`internal/tui/textwrap.go`)

Direct inspection of `github.com/charmbracelet/x/ansi@v0.12.0/wrap.go` establishes two non-obvious implementation invariants:

1. **Prefer `ansi.Wrap` over `ansi.Wordwrap` for Strict Frame Safety:**
   - In `x/ansi@v0.12.0/wrap.go:206-209`, `ansi.Wordwrap(s, limit, bp)` guards line breaks with `if curWidth+space.Len()+wordLen > limit && wordLen < limit`. Any single unbreakable token with display width `>= limit` (common in narrow `26–30`-cell Inspector Drawers, Russian compound words, or bracketed badges like `[Недоступно]`) **overflows `limit`** and breaks `layout_test.go`!
   - By contrast, `ansi.Wrap(s, limit, breakpoints)` (`wrap.go:276`) wraps cleanly at word boundaries first and falls back to grapheme-safe mid-word breaks *only* when an individual token exceeds `limit` (the exact function `lipgloss/table` uses internally at `resizing.go:415`).
2. **Style Per Wrapped Line (Never Wrap Pre-Styled ANSI Strings Before Indenting):**
   - `x/ansi/wrap.go:331-336` writes a literal `\n` on wrap without emitting `\x1b[0m` before `\n` or re-emitting active SGR parameters after `\n`. Wrapping a pre-rendered `lipgloss.Style.Render(...)` string and then prepending indent spaces causes foreground/background styles to bleed into gutters or break under `Selected` highlighting.
   - **Invariant:** Wrap plain UTF-8 text first with `ansi.Wrap(plain, availW, "")`, split on `"\n"`, apply indent/prefix, apply `style.Render(...)` per line, and finalize with `ClampLine(line, width)`.

#### Canonical Helper Signatures (`internal/tui/textwrap.go`)

```go
package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// KVItem represents a structured semantic key-value pair for wrapped cards and 2-column grids.
type KVItem struct {
	Label      string
	Value      string
	ValueStyle lipgloss.Style // Zero value falls back to Theme.Value.
	HasStyle   bool
}

// WrapPlain splits plain text into ANSI/grapheme-safe lines each <= width cells.
// If maxLines > 0 and content exceeds maxLines, the final line is truncated with "…" (or "..." in ASCII).
func WrapPlain(text string, width, maxLines int, ascii bool) []string

// WrapStyledLines wraps plain text into width cells and renders each line cleanly with style,
// preventing SGR escape bleed across newlines. Every returned line has display width <= width.
func WrapStyledLines(text string, width, maxLines int, style lipgloss.Style, ascii bool) []string

// RenderWrappedKV renders "Label: Value" with automatic multi-line hanging indentation.
// - Inline mode (width >= 40 and labelW <= width/2):
//     Degrees: Bachelor (Computer Science & IT ·
//              Software Engineering)
// - Stacked/compact-indent mode (narrow drawer width < 40 or long label):
//     Degrees:
//       Bachelor (Computer Science & IT ·
//       Software Engineering)
// - maxLines == 0 means unlimited (for use inside ScrollablePane / bubbles/viewport).
func RenderWrappedKV(
	label, val string,
	width, maxLines int,
	labelStyle, valStyle lipgloss.Style,
	ascii bool,
) []string

// RenderWrappedBullet renders a bullet/icon-prefixed item (e.g., Chronicle, World News, Milestones)
// where continuation lines align cleanly under the first text glyph after the prefix.
// Example:
//   ▲ 2026-10 (Q4) · World — Economic boom in Germany opened new
//     opportunities in Berlin
func RenderWrappedBullet(
	prefix, text string,
	width, maxLines int,
	prefixStyle, textStyle lipgloss.Style,
	ascii bool,
) []string

// RenderKVGrid2Col lays out pairs into a balanced 2-column scannable grid when width >= 48
// (left column = (width-2)/2, 2-cell gutter, right column = remainder), wrapping long values
// inside each column cell. Automatically degrades to stacked RenderWrappedKV when width < 48.
func RenderKVGrid2Col(pairs []KVItem, width int, theme Theme) []string

// TruncateTail returns "…" in Unicode/Nerd mode and "..." in strict ASCII mode.
func TruncateTail(ascii bool) string
```

> **Note on `TruncateTail(ascii)`:** Currently `FitWidth` and `ClampLine` (`styles.go:125, 139`) hardcode Unicode `"…"` even when `Theme.ASCII == true`. Adding `FitWidthMode(s, w, ascii)` / updating `ClampLine` ensures strict 7-bit ASCII purity under `--ascii` and `TERM=dumb`.

### 2.3 Scrollable Viewport Architecture (`internal/tui/viewport_pane.go`)

`github.com/charmbracelet/bubbles/viewport` (`bubbles@v1.0.1`) is already present in `go.mod` and imports **zero additional external dependencies** (only `bubbles/key`, `bubbletea`, `lipgloss`, `x/ansi`).

#### `ScrollablePane` Contract

Every panel or modal body whose wrapped content can exceed `innerH` renders through a deterministic helper built on `viewport.Model`:

```go
// PaneHit binds a content-space vertical row range [ContentY1..ContentY2] to a click action.
type PaneHit struct {
	ContentY1 int
	ContentY2 int
	XStart    int // Relative to pane inner left edge (0..innerW-1).
	XEnd      int
	Action    func(*Model) tea.Cmd
}

// PaneRect records a rendered scrollable pane's screen bounds for pointer-targeted wheel scrolling.
type PaneRect struct {
	ID     string // e.g. "life_story", "world_news", "drawer", "career_profile", "preview_body"
	X1, Y1 int
	X2, Y2 int
}

// ScrollablePane wraps bubbles/viewport with deterministic indicators and hit-box translation.
type ScrollablePane struct {
	ID       string
	Viewport viewport.Model
}

// RenderPaneContent renders lines inside a viewport of size (innerW, innerH):
// 1. If len(lines) <= innerH: renders directly with zero scrollbar overhead (preserves 100% width).
// 2. If len(lines) > innerH: reserves the rightmost 1 cell (or 2 cells with 1-cell gutter) for a
//    minimal scroll rail (▲/█/│/▼ in Unicode, ^/#/|/v in ASCII), clamps YOffset safely via
//    vp.SetYOffset, and returns exact innerH lines + optional footer/header position badge ("4–18/32").
// 3. Translates PaneHit slices into screen-space clickRegions ONLY for visible rows where
//    vp.YOffset <= contentY < vp.YOffset + innerH:
//       visY1 := max(hit.ContentY1 - vp.YOffset, 0)
//       visY2 := min(hit.ContentY2 - vp.YOffset, innerH - 1)
//       if visY1 <= visY2 {
//           m.addHit(screenInnerX + hit.XStart, screenInnerY + visY1,
//                    screenInnerX + hit.XEnd,   screenInnerY + visY2, hit.Action)
//       }
func (m *Model) RenderScrollablePane(
	id string,
	screenInnerX, screenInnerY, innerW, innerH int,
	lines []string,
	hits []PaneHit,
) []string
```

#### Pointer-Targeted Mouse Wheel & Keyboard Scrolling Contract
- **Pointer-Targeted Wheel (`mouse.go`):** During `RenderFrame`, every `ScrollablePane` appends its `PaneRect` to `m.paneRects` (cleared alongside `m.hits` in `m.clearHits()`). When `tea.MouseButtonWheelUp` or `tea.MouseButtonWheelDown` arrives at `(msg.X, msg.Y)`, `handleMouse` checks `m.paneRects` in reverse z-order first—so hovering over the docked `[i]` Inspector Drawer scrolls the Drawer, hovering over `[1] Life` Character Profile scrolls Profile, and hovering over Life Story scrolls Life Story! If the cursor is not over a registered scroll pane, it falls back cleanly to the existing tab cursor scroll (`mouse.go:55-150`).
- **Keyboard Parity (`keymap.go` + `model.go`):** `PgUp` / `PgDn` scroll the active pane (or modal body viewport) by `innerH - 1` rows; `Home` / `End` jump to top/bottom; `↑`/`↓` continue to drive selection cursors in selectable lists and auto-scroll the viewport (`ensureCursorVisible`) so the selected item stays in view.
- **Persistent Scroll Offsets (`model.go`):** Store `PaneScroll map[string]int` (keyed by stable pane IDs like `"drawer"`, `"preview"`, `"career_profile"`, `"world_news"`, `"life_story"`), resetting `"preview"` to `0` whenever `ActivePreview` changes and `"drawer"` to `0` whenever `ActiveInspectTarget()` changes.

---

## 3. Complete Redesign of the 3-Part Action Preview Modal (`modals.go:414-526`)

The current `RenderActionPreviewModal` (`04_preview_modal_ru_120x36.png`, `04_preview_modal_en_120x36.png`) renders all three decision sections as flat unformatted lines with uncolored deltas, no visual probability gauge, ungrouped factors including a red `-0%` entry, and no overflow scrolling at `80×24`.

### 3.1 Structural Architecture (5 Composed Zones)

1. **Zone 1 — Action Header Banner (Pinned Top, 2 lines + rule):**
   - **Left:** Action title in `Theme.PanelTitle` (e.g., `Отклик на вакансию` / `Job Application`), with optional concise target subtitle on the same line or line 2 when derivable from `OnSuccess` / `GuaranteedDeltas` (e.g., `Старший инженер (Staff) · €9,370/мес.`).
   - **Right:** Execution-time pill badge + `v0.10.0` minimize pill:
     - Delayed (`dur > 0`): `[◷ 1 мес.]` / `[◷ 1 mo]` (`Theme.Badge`; ASCII `[~ 1m]`)
     - Instant (`dur == 0`): `[⚡ Мгновенно]` / `[Instant]` (`Theme.Positive`)
     - Minimize dock pill (from `v0.10.0`): `[Tab: Свернуть]` / `[Tab: Minimize]` (compact `80×24`: `[Tab]` / `[Tab: Св.]`)
   - Followed by a single full-width horizontal rule (`Theme.Rule`).

2. **Zone 2 — Part 1: Guaranteed Effects (`lipgloss/table`, Borderless Horizontal-Rule Style):**
   - Rendered using `github.com/charmbracelet/lipgloss/table` with `BorderTop(false)`, `BorderBottom(false)`, `BorderLeft(false)`, `BorderRight(false)`, `BorderColumn(false)`, `BorderHeader(true)`, `BorderRow(false)`, `Width(innerW)`, `Wrap(true)` — strictly honoring `VISUAL_GUIDELINES.md` §1.1 (zero nested box borders).
   - **3 Aligned Columns:**
     - Col 0 (`Metric` / `Показатель`, left-aligned, `~36%` width, `Theme.Label`)
     - Col 1 (`Before → After` / `Было → Стало`, left-aligned, `~40%` width, `Theme.Value`, using `->` in ASCII and `→` in Unicode)
     - Col 2 (`Change` / `Изменение`, right-aligned, `~24%` width, **semantic polarity color**)
   - **Semantic Delta Polarity Helper (`classifyDeltaStyle(labelKey, deltaStr, theme)`):**
     - Stress / Debt / Tax / Risk keys (`modern.delta.stress`, `modern.delta.debt`, `modern.delta.arrears`, `modern.delta.compliance_risk`, `modern.delta.bandwidth`): positive `+` change renders `Theme.Warning` (moderate) or `Theme.Negative` (severe); negative `-` change renders `Theme.Positive`.
     - Cash / Cost / Tuition / Upkeep (`modern.delta.cash`, `modern.delta.cost`, `modern.delta.tuition`, `modern.delta.balance`): negative outflow (`-€2,500`) renders `Theme.Warning` (amber cost) or `Theme.Negative` (if causing debt); positive inflow (`+€9,370`) renders `Theme.Positive`.
     - Health / Education / Reputation / Equity / Income (`modern.delta.health`, `modern.delta.education`, `modern.delta.reputation`): `+` renders `Theme.Positive`, `-` renders `Theme.Negative`.
     - Neutral state transitions (e.g., Lifestyle `Modest → Comfortable`): renders `Theme.Badge`.
   - If `len(prev.GuaranteedDeltas) == 0`: render a compact single muted line `Без гарантированных затрат` / `No guaranteed upfront costs` (no empty table chrome).

3. **Zone 3 — Part 2: Transparent Odds Breakdown (Visual Probability Meter + Grouped Factors):**
   - **Deterministic Actions (`prev.Odds == nil || prev.Odds.Deterministic`):**
     - Collapse cleanly into a single scannable line: `Шанс успеха` / `Success Chance` + right-aligned pill `[✓ 100% Гарантировано]` / `[✓ 100% Guaranteed]` (`Theme.Positive`). Saves `3` vertical rows on deterministic actions (buying shares, changing lifestyle, switching focus).
   - **Stochastic Actions (`!prev.Odds.Deterministic`):**
     - **Visual Probability Meter Row:**
       - Wide (`innerW >= 64`): `Шанс успеха:  █████████████████░░░  86%   (База 54% → Итого 86%)`
       - Compact (`innerW < 64`): `Шанс: ████████████░░░ 86% (База 54%)`
       - Color-coded by `FinalOdds`: `>= 0.70` `Theme.Positive` (green), `0.40..0.69` `Theme.Warning` (amber), `< 0.40` `Theme.Negative` (red/coral).
       - Uses 8-subcell precision Unicode blocks (`▏▎▍▌▋▊▉█` + `░`) or `bubbles/progress` (`ViewAs`) with `--ascii` (`#`/`.`) and `NO_COLOR` fallback (see §4.2.5 for exact library contract).
     - **Zero-Impact Factor Filtering (Fixes `-0%` Bug):**
       - Filter out noise terms where `math.Abs(f.Delta) < 0.005` (`0%` after integer rounding) *unless* `len(filtered) == 0`, eliminating red `Stretch above comfort zone: -0%` / `Выше зоны комфорта: -0%`.
     - **Sorted Positive vs. Negative Factor Split:**
       - Partition factors into **Drivers (`f.Delta > 0`)** sorted descending by magnitude and **Penalties (`f.Delta < 0`)** sorted descending by `abs(Delta)`.
       - **Wide Layout (`innerW >= 68`):** Render a clean **2-column split** (`Drivers (+)` left column `~50%` | `2`-cell gutter `│` muted | `Penalties (-)` right column `~48%`). Each row uses `joinLeftRight(wrappedLabel, rightColoredChip, colW)` so every `+14%` (green) and `-20%` (coral) aligns on a crisp right edge! This compresses `11` vertical lines (`04_preview_modal_ru_120x36.png`) into just **`7` vertical rows**, dramatically improving comparison speed and eliminating vertical bloat!
       - **Compact Layout (`innerW < 68`, i.e., `80×24`):** Render a single aligned list with Drivers first (green `+XX%` right-aligned) followed by Penalties (coral `-XX%` right-aligned), wrapped cleanly if a label exceeds `innerW - 7`.

4. **Zone 4 — Part 3: On Success / On Failure Outcome Sub-Cards (Left-Rail Cards, Zero Nested Boxes):**
   - Uses a crisp 1-cell vertical colored rail (`▎` Unicode / `|` ASCII) with zero nested outer box borders (`VISUAL_GUIDELINES.md` §1.1):
     - **Success Card (`Theme.Positive` rail):** Header `✓ При успехе (86%)` / `✓ On Success (86%)`, wrapped key-value lines (`Собеседование: €9,370/мес.`, `Роль: Старший инженер (Staff)`).
     - **Failure Card (`Theme.Negative` rail):** Header `✕ При неудаче (14%)` / `✕ On Failure (14%)`, wrapped key-value lines (`Занятость: Без оффера`, `Итог: Отказ на собеседовании (+1 Образование)`).
   - **Wide Layout (`innerW >= 68`):** Side-by-side 2-column horizontal join (`lipgloss.JoinHorizontal(lipgloss.Top, succCard, "  ", failCard)`) with equalized height.
   - **Compact Layout (`innerW < 68`):** Stacked vertically (Success card above Failure card) with full `innerW - 2` wrapping width.

5. **Zone 5 — Scrollable Body Guard + Pinned Bottom Action Bar (1 line + optional scroll hint):**
   - Zones 2–4 render into a `ScrollablePane` (`id = "preview_body"`) with `maxBodyH = height - 10` (reserving modal borders + padding + pinned header + pinned action bar). When content fits (the common case at `120×36`), zero scrollbar chrome is shown. When factor count is large at `80×24`, the body scrolls smoothly via wheel / `↑`/`↓` / `PgUp`/`PgDn` with `▲/▼` indicators while the Header and Confirm/Cancel buttons stay **permanently visible and clickable**.
   - **Pinned Action Bar:**
     - Primary button: `[✓ В план (Enter)]` / `[✓ Schedule (Enter)]` (or `[✓ Принять (Enter)]` / `[✓ Confirm (Enter)]` when `dur == 0`) rendered in bold high-contrast `Theme.Positive` (or subtle tinted pill).
     - Secondary button: `[Tab: Свернуть]` / `[Tab: Minimize]` rendered in `Theme.Badge` (parks modal in Opportunities Dock per `v0.10.0`).
     - Tertiary button: `[✕ Отмена (Esc)]` / `[✕ Cancel (Esc)]` rendered in `Theme.Muted`.
     - Invalid / Blocked Preview (`!prev.Valid`): renders a red left-rail `Action Blocked` callout with wrapped `prev.ErrorText` and a single `[✕ Close (Esc)]` button.

### 3.2 Visual Wireframes (`120×36` Wide & `80×24` Compact)

#### A. Wide Viewport `120×36` — Russian (`boxW = 84`, `innerW = 78`, outer width `86`)

```text
╭────────────────────────────────────────────────────────────────────────────────────╮
│                                                                                    │
│  Отклик на вакансию — Старший инженер (Staff)                         [◷ 1 мес.]   │
│  ────────────────────────────────────────────────────────────────────────────────  │
│  1. ГАРАНТИРОВАННЫЕ ИЗМЕНЕНИЯ                                                      │
│  Показатель                    Было → Стало                            Изменение   │
│  ────────────────────────────────────────────────────────────────────────────────  │
│  Стресс                        0 → 3                                          +3   │
│                                                                                    │
│  2. ПРОЗРАЧНЫЙ РАСЧЁТ ШАНСОВ                                                       │
│  Шанс успеха   █████████████████░░░  86%               (База 54% → Итого 86%)      │
│                                                                                    │
│  Плюсы (факторы успеха)            │  Штрафы и риски                               │
│  Совпадение факультета       +14%  │  Конкуренция за удалёнку              -20%    │
│  Уровень образования         +11%  │  Коммуникация и харизма                -2%    │
│  Опыт работы                  +9%  │                                               │
│  Локальная безработица        +5%  │                                               │
│  Профильная специализация     +5%  │                                               │
│  Репутация                    +5%  │                                               │
│  Личные качества и привычки   +4%  │                                               │
│  Стечение обстоятельств       +2%  │                                               │
│                                                                                    │
│  3. ВОЗМОЖНЫЕ ИСХОДЫ                                                               │
│  ▎ ✓ При успехе (86%)                 ▎ ✕ При неудаче (14%)                        │
│  ▎ Собеседование: €9,370/мес.         ▎ Занятость: Без оффера                      │
│  ▎ Старший инженер (Staff)            ▎ Отказ на собеседовании (+1 Образование)    │
│  ────────────────────────────────────────────────────────────────────────────────  │
│  [✓ В план (Enter)]   [Tab: Свернуть]   [✕ Отмена (Esc)]                           │
│                                                                                    │
╰────────────────────────────────────────────────────────────────────────────────────╯
```

#### B. Wide Viewport `120×36` — English (`boxW = 84`, `innerW = 78`, outer width `86`)

```text
╭────────────────────────────────────────────────────────────────────────────────────╮
│                                                                                    │
│  Job Application — Staff Software Engineer                            [◷ 1 mo]     │
│  ────────────────────────────────────────────────────────────────────────────────  │
│  1. GUARANTEED EFFECTS                                                             │
│  Metric                        Current → After                            Change   │
│  ────────────────────────────────────────────────────────────────────────────────  │
│  Stress                        0 → 3                                          +3   │
│                                                                                    │
│  2. TRANSPARENT ODDS BREAKDOWN                                                     │
│  Success Odds  █████████████████░░░  86%               (Base 54% → Final 86%)      │
│                                                                                    │
│  Positive Drivers                  │  Penalties & Risks                            │
│  Academic faculty match      +14%  │  Remote competition                   -20%    │
│  Education level             +11%  │  Interpersonal presence                -2%    │
│  Work experience              +9%  │                                               │
│  Local unemployment           +5%  │                                               │
│  Sub-specialization match     +5%  │                                               │
│  Reputation                   +5%  │                                               │
│  Personal habits & qualities  +4%  │                                               │
│  Timing & fortune             +2%  │                                               │
│                                                                                    │
│  3. POSSIBLE OUTCOMES                                                              │
│  ▎ ✓ On Success (86%)                 ▎ ✕ On Failure (14%)                         │
│  ▎ Interview: €9,370/month            ▎ Employment: No offer                       │
│  ▎ Staff Software Engineer            ▎ Rejected at panel (+1 Education)           │
│  ────────────────────────────────────────────────────────────────────────────────  │
│  [✓ Schedule (Enter)]   [Tab: Minimize]   [✕ Cancel (Esc)]                         │
│                                                                                    │
╰────────────────────────────────────────────────────────────────────────────────────╯
```

#### C. Compact Viewport `80×24` — Russian (`boxW = 74`, `innerW = 68`, outer width `76`, height `22` — Pinned Header & Action Bar + Scrolled Body)

```text
╭──────────────────────────────────────────────────────────────────────────╮
│  Отклик на вакансию                                          [◷ 1 мес.]  │
│  ──────────────────────────────────────────────────────────────────────  │
│  1. ГАРАНТИРОВАННЫЕ ИЗМЕНЕНИЯ                                        ▲   │
│  Показатель               Было → Стало                      Изменение│   │
│  ─────────────────────────────────────────────────────────────────── │   │
│  Стресс                   0 → 3                                    +3│   │
│                                                                      █   │
│  2. ПРОЗРАЧНЫЙ РАСЧЁТ ШАНСОВ                                         █   │
│  Шанс: █████████████████░░░ 86%  (База 54% → Итого 86%)              █   │
│    + Совпадение факультета                                       +14%│   │
│    + Уровень образования                                         +11%│   │
│    + Опыт работы                                                  +9%│   │
│    + Локальная безработица                                        +5%│   │
│    + Профильная специализация                                     +5%│   │
│    - Конкуренция за удалёнку                                     -20%│   │
│    - Коммуникация и харизма                                       -2%│   │
│  3. ИСХОДЫ (прокрутите ↓ для деталей)                                ▼   │
│  ──────────────────────────────────────────────────────────────────────  │
│  [✓ В план (Enter)]   [Tab: Св.]   [✕ Отмена (Esc)]         [↑/↓ 1–14/19]│
╰──────────────────────────────────────────────────────────────────────────╯
```

*(Note: At `80×24`, `ModalBox` uses `Padding(0, 1)` instead of `Padding(1, 2)` when `height <= 25`, reclaiming `2` vertical rows and `2` horizontal cells so `15` scrollable body rows remain visible inside a `22`-row modal—fitting all deterministic previews and most stochastic previews without scrolling at all!)*

---

## 4. Charmbracelet Library Integration & Visual Hierarchy Upgrades

### 4.1 Dependency & Ecosystem Assessment (`CGO_ENABLED=0` Audit)

| Package | Version in `go.mod` | `CGO_ENABLED=0` Safe | Action for `v0.10.4` | Rationale |
| :--- | :---: | :---: | :--- | :--- |
| `github.com/charmbracelet/lipgloss` (`table`, `tree`, `list`) | `v1.1.1` | Yes (pure Go) | **Adopt immediately** | Already in `go.mod`; zero new transitive dependencies; `table`, `tree`, and `list` are stable sub-packages in `v1.1.1`. |
| `github.com/charmbracelet/bubbles/viewport` | `v1.0.1` | Yes (pure Go) | **Adopt immediately** | Already in `go.mod`; imports only `bubbles/key`, `bubbletea`, `lipgloss`, `x/ansi` (zero new `go.sum` entries). |
| `github.com/charmbracelet/x/ansi` | `v0.12.0` | Yes (pure Go) | **Adopt `ansi.Wrap` & `ansi.Cut`** | Already in `go.mod`; grapheme-cluster-aware (`clipperhouse/uax29/v2` + `displaywidth`) with exact Cyrillic/CJK/Nerd Font width handling. |
| `github.com/charmbracelet/bubbles/progress` | `v1.0.1` | Yes (pure Go) | **Optional / Evaluate Trade-off** | Importing `bubbles/progress` pulls `github.com/charmbracelet/harmonica v0.2.0` (spring physics) into `go.mod` and uses `termenv.ColorProfile()` hex strings directly rather than `lipgloss.AdaptiveColor`. See §4.2.5 below. |
| `github.com/charmbracelet/colorprofile` | `v0.4.1` | Yes (pure Go) | **Keep transitive** | Already manages profile downsampling under `lipgloss` / `x/ansi`. |
| **Charmbracelet v2 (`charm.land/{bubbletea,lipgloss,bubbles}/v2`)** | N/A | Yes (pure Go) | **Defer (Do NOT migrate in `v0.10.4`)** | V2 changes `Model.View()` from `string` to `tea.View`, replaces `AdaptiveColor` with `tea.BackgroundColorMsg`, and breaks `tools/tuishot/main.go:39-40` (`lipgloss.SetColorProfile`). High refactor blast radius with zero visual gain that v1.1.1 cannot already deliver cleanly. |
| `github.com/charmbracelet/glamour` / `huh` | Not in `go.mod` | Yes | **Reject** | Heavy dependency trees (`goldmark`, `chroma`, `yuin/goldmark-emoji`) unneeded since Worldline renders structured native TUI widgets rather than terminal Markdown (`v0.10.0` Styled Dossier). |

### 4.2 Concrete Component-by-Component Adoption Map

#### 1. `lipgloss/table` — Borderless Horizontal-Rule Tables
Configure all embedded tables via a single factory `NewBorderlessTable(innerW int, theme Theme) *table.Table` (`internal/tui/widgets.go`) setting `BorderTop(false).BorderBottom(false).BorderLeft(false).BorderRight(false).BorderColumn(false).BorderHeader(true).BorderRow(false).Width(innerW).Wrap(true)`.
- **Verified Upstream Guard (`lipgloss@v1.1.1/table/resizing.go:388-406`):** Keeping `BorderLeft`, `BorderRight`, and `BorderColumn` all `false` guarantees `totalHorizontalBorder() == 0` matches rendered borders identically with zero 2-cell drift. Always guard `innerW >= 32` before calling `table.Render()`.
- **Target Views:**
  - `Action Preview` Modal (`modals.go`): Guaranteed Effects (`Metric | Before → After | Change`).
  - `[3] World` Macro Economies (`views.go:714-728`): `Country | Growth | Infl. | Rate | Policy` with color-coded `Growth` (`Positive`/`Negative`) and high `Inflation` (`Warning`/`Negative`) cells via `StyleFunc` (replaces manual `fmt.Sprintf("%+5.1f%%")` string alignment).
  - `[2] Markets` Pro Equities & Sovereign Bonds (`views.go:135-214`): Aligned `Index | Price | Trend | Δ | Held` and `Country | Rate | Held` headers + rows, paired with `Active Debts` table.
  - `Timeline Diff` (`diff.go:171-190`): Character Metrics & Home Macro tables (replaces manual `fmt.Sprintf("%-*s %8s %8s %9s")` which fails when Cyrillic headers change rune vs byte/cell alignment).
  - `Styled Life Dossier` (`diff.go`, composing with `v0.10.0`): Career summary & Financial ledger tables.

#### 2. `lipgloss/tree` — True Kinship & Prerequisite Hierarchies
Provide a theme-aware tree builder `NewStyledTree(root string, theme Theme) *tree.Tree`:
- Unicode/Nerd mode: `tree.RoundedEnumerator` (`├──`, `╰──`) + `tree.DefaultIndenter` (`│  `, `   `) styled in `theme.Rule`.
- ASCII mode: custom enumerator (`|--`, `` `-- ``) + indenter (`|  `, `   `) so `--ascii` remains 100% 7-bit clean.
- **Target Views:**
  - **`[3] People & Family` (`views_v01b.go:332-404`):** Group existing `soc.Contacts` + `soc.Memorial` (already tagged with `kernel.RelGrandparent`, `RelParent`, `RelAuntUncle`, `RelSpouse`, `RelSibling`, `RelChild`, `RelFriend`, `RelMentor` in `internal/sim/queries.go:724-726`) into a crisp generational Family Tree + Social Circle tree instead of an undifferentiated flat list:
    ```text
    Йонас Вагнер (19 л. · Берлин)
    ├── Старшее поколение
    │   ├── Ханна Вагнер · Бабушка · 84 л. · Доверие 72%
    │   ├── Феликс Вагнер · Отец · 51 г. · Доверие 82%
    │   ├── † Эмма Вагнер · Мать · 50 л. (Память)
    │   └── София Вагнер · Тётя · 59 л. · Доверие 65%
    └── Друзья и знакомые
        └── Феликс Шульц · Друг · Берлин · Доверие 50%
    ```
    Interactive selection maps each selectable person leaf directly to its `SocialCursor` index + `PaneHit` row! (Non-leaf branch headers are skipped during `↑`/`↓` cursor traversal.)
  - **`[U]` Education Enrollment Modal Step 1 (`education_modal.go:271-307`) & `[2] Career` Progression:** Render degree progression (`High School -> Vocational / Bachelor / Specialist -> Master / MBA / MD -> PhD`) with locked prerequisites visibly indented under their parent tier (`✓ Completed`, `● Available`, `⊘ Locked: Needs Bachelor`).

#### 3. `lipgloss/list` — Structured Multi-Line Bullet Lists
Use `lipgloss/list` (with `theme.Rule` or semantic tone enumerators `▲`/`▼`/`•`, ASCII `+`/`-`/`*`) for clean hanging-indent lists where items wrap naturally without manual `"    "` string spacing:
- End-of-Life `Key Moments` (`endscreen.go:175-185`)
- `[3] World` `Tech Waves` (`views.go:729-741`)
- `[i]` Drawer `Stat Modifier Provenance` (`drawer.go:356-380`)

#### 4. `bubbles/viewport` — Unified Scrollable Panes
Adopt `ScrollablePane` (§2.3) across:
- `[1] Life`: `Life Story` feed (replacing manual `m.JournalScroll` slicing at `desk.go:329-366` which counts *entries* instead of *wrapped lines*—causing abrupt jumps!) and `Character Profile` when traits/degrees/budget exceed `charInnerH` at `100×30`.
- `[2] Career`: `Work, Lifestyle & Taxes` + `Resume` card (guarantees zero truncation even with 5 degrees, 4 resume tracks, publications/patents, legal status, and owned gear).
- `[3] World`: `World News` wrapped feed (`views.go:809-824`), so every headline wraps cleanly to 2 lines and scrolls smoothly.
- `[i]` Inspector Drawer (`drawer.go:81-96`): both Docked (`120×36`) and Overlay (`80×24`), ensuring full Traits, Opportunity Detail, Resume, and Stat Provenance never drop lines.
- Modals: `Action Preview` body (`modals.go`), `Journal Graph` Period Events (`journal_graph.go:185-200`), and `Life Dossier` (`diff.go:298-354`).

#### 5. Visual Progress & Probability Meters (`RenderMeter` vs. `bubbles/progress`)
- **Architectural Recommendation:** Implement a deterministic, zero-extra-dependency **`RenderMeter(pct float64, width int, tone MeterTone, theme Theme) string`** in `internal/tui/widgets.go` modeled directly on `bubbles/progress`'s visual grammar:
  - Uses 8-step sub-cell Unicode fill (`▏▎▍▌▋▊▉█` + `░` empty track) for crisp `~1%` precision inside `10–20`-cell widths (Action Preview Odds bar, Degree Completion bar `18/48m`, Career Rung bar, Dossier stat bars), and `4`-cell HUD gauges (`█`/`░`).
  - Strictly respects `theme.ASCII` (`#`/`.`), `theme.NoColor` (plain monochrome blocks without ANSI color escapes), and `lipgloss.AdaptiveColor` Light/Dark polarity automatically—avoiding both the unused `harmonica` spring-physics dependency and `bubbles/progress`'s raw `termenv.ColorProfile()` Light-mode blind spot (`bubbles@v1.0.1/progress/progress.go:182, 324`).
  - *(Alternative if animated/gradient `bubbles/progress` is explicitly desired for the Action Preview bar: import `github.com/charmbracelet/bubbles/progress`, run `go mod tidy` to record `charmbracelet/harmonica v0.2.0` (pure Go, `CGO_ENABLED=0` safe), construct strictly with `progress.WithoutPercentage()`, `progress.WithFillCharacters(full, empty)`, `progress.WithColorProfile(profile)` where `profile = termenv.Ascii` if `theme.NoColor` else `lipgloss.ColorProfile()`, resolve Light/Dark hex via `lipgloss.HasDarkBackground()`, and call pure static `prog.ViewAs(pct)` — never `SetPercent`/`FrameMsg` ticks so headless frames remain 100% deterministic.)*

### 4.3 Semantic Color Tokens & Visual Hierarchy Upgrades (`internal/tui/styles.go`)

Extend `Theme` cleanly while keeping `>= 4.5:1` WCAG AA contrast on both Light (`#F8FAFC`/`#FFFFFF`) and Dark (`#0B1120`/`#0F172A`) backgrounds:

| New Token | Light Hex | Dark Hex | `NO_COLOR` Fallback | Visual Purpose |
| :--- | :---: | :---: | :---: | :--- |
| `SectionHeader` | `#0369A1` bold | `#38BDF8` bold | Bold | Uppercase/title section dividers inside modals & cards (`1. GUARANTEED EFFECTS`). |
| `TableHeader` | `#475569` bold | `#94A3B8` bold | Bold + Underline | Column headers in `lipgloss/table`. |
| `RailPositive` | `#15803D` | `#4ADE80` | Plain (`\|`) | Left vertical accent bar (`▎`) on Success outcome cards & positive notices. |
| `RailNegative` | `#B91C1C` | `#F87171` | Plain (`\|`) | Left vertical accent bar (`▎`) on Failure outcome cards & Action Blocked callouts. |
| `RailWarning` | `#B45309` | `#FBBF24` | Plain (`\|`) | Left vertical accent bar (`▎`) on Caution/Stretch warnings & active alerts. |
| `PillMuted` | fg `#334155` bg `#E2E8F0` | fg `#CBD5E1` bg `#1E293B` | `[text]` | Subtle execution-time / metadata pills (`[◷ 1 mo]`, `[Match]`). |
| `ScrollRail` | `#CBD5E1` | `#334155` | Plain (`\|`) | Vertical track on `ScrollablePane`. |
| `ScrollThumb` | `#0369A1` | `#38BDF8` | Bold (`#`) | Active viewport thumb + `▲`/`▼` indicators. |

### 4.4 Cognitive-Load Reduction & HUD/Footer De-Truncation

1. **Fix HUD Line 2 Net Worth Clipping (`hud.go:142-210`):**
   - Measure `leftW + rightW + 1` *before* rendering. If total width exceeds `width`, apply progressive compression **in strict priority order** so numeric values never truncate with `…`:
     1. Drop `[Sandbox]` / `[Песочница]` pill from HUD Line 2 (it is non-urgent and already visible in `[3] World` / Launch / Settings) whenever critical pills (`ВЫГОРАНИЕ` / `BURNOUT`, `Queue`, `! N`, `Audit`) appear, or abbreviate to `[SB]` / `[П]`.
     2. Switch `sep2` from `"  "` to `" "`, abbreviate labels (`Здор.`, `Обр.`, `Реп.`, `Нал.`, `Кап.`), and use compact money (`sim.FormatCompactMoney`: `$550.8K` instead of `$550,819`) on tight widths (`< 100` or when `>= 2` status pills exist).
     3. Never allow `joinLeftRight` to clip `Cash` or `Net Worth` while verbose non-numeric labels remain uncompressed.
2. **Fix HUD Line 1 City Clipping at `100×30` (`hud.go:28-79`):**
   - Omit `stagePart` (`(Взрослая жизнь)`) when `width < 108` (currently only omitted when `< 100`) and shorten `[График жизни]` to `[График]` at `100..113`, freeing `16` cells so full city names (`Берлин`, `Санкт-Петербург`) never clip at `100×30`.
3. **Fix Global Footer Clipping (`packs/core/locale/{en,ru}.yaml`, `model.go:2122-2133`):**
   - Tighten `ui.footer.hints_compact` to `<= 64` cells (e.g., EN: `[Space] Play · [+/-] Spd · [J] Graph · [/] Act · [L] Lang · [?] Help` = `69` cells; RU: `[Space] Старт · [+/-] Скор. · [J] Граф. · [/] Действ. · [L] Яз. · [?] Спр.` = `72` cells — leaving room for `v0.10.4` at `80` cols with zero `…`!).
   - When `m.StatusMsg != ""` is displayed in the footer, cap `StatusMsg` cleanly to `max(width/3, 24)` cells (or render as a subtle right-side toast) rather than crushing core shortcut hints off-screen, and localize `"Forked timeline: ..."` (`model.go`) in RU (`"Создана ветка: ..."`).
4. **Split Dense `·`-Separated Mega-Lines Into Scannable 2-Column KV Grids & Cards:**
   - **`[2] Career` Profile (`views.go:417-538`):** Replace the 6 cramped `·`-concatenated mega-lines with:
     - Top **2-Column Metric Grid** (`RenderKVGrid2Col`):
       - `Education: 76` | `Reputation: 12`
       - `Credit Score: 650` | `Lifestyle: Modest`
       - `Tax Country: Germany (19y 3m)` | `Living Costs: €2,957/mo` *(subline: `Rent €1,675 + Daily €1,281`)*
     - **Wrapped Education & Degrees Section** (`RenderWrappedKV`, `maxLines=0`): Full school status + every earned degree with Faculty & Specialization (or active enrolled degree + `RenderMeter` completion bar `18/48m`).
     - **Current Role Card** (`RailPositive` left rail): Role name + grade badge on line 1; salary, remote tier, tenure on line 2.
     - **Resume History List** (`lipgloss/list`): One cleanly wrapped bullet per track (`Tech · Senior (3y 6m)`, `Finance · Entry (1y)`).
     - *(Note: Once `v0.10.0` removes the permanent right-hand `Job Search Results` panel from `[2] Career`, `[2] Career` uses the right column cleanly for `Resume History, Research/IP & Owned Gear`, giving BOTH columns generous breathing room while keeping the on-demand Job Search modal (`[H]`) structured as a 1-line aligned list + 3-line wrapped Selected Vacancy Detail Footer!)*
   - **`[5] Items` Shop Catalog (`items_view.go:142-221`):** Reserve the bottom `4` lines of the Shop pane for a **Selected Item Detail Card** (separated by a thin horizontal rule) showing the full unwrapped item/license name, exact bonuses/upkeep, and full wrapped eligibility requirement (e.g., `Нужен диплом: Бакалавриат (Юриспруденция) + Экзамен 85%`). On the left pane, wrap the empty-state prompt cleanly across 2–3 lines with a direct `[Enter]` / `[→]` hint.
   - **`[1] Life` Character Profile (`desk.go:106-211`):** Use `RenderWrappedKV` for `Occupation`, `Degrees/Studying`, `Traits`, `Qualities`, and `Natural` inside a `ScrollablePane` (`charInnerH`), and split `Budget` into crisp right-aligned 2-column rows (`Income / Tax / Rent & Food / Net`).

---

## 5. Implementation Blueprint (`v0.10.4`), File Matrix, Pre-Mortem & Verification Plan

### 5.1 Phased Atomic Commit Sequence

| Phase | Scope | Primary Files | Gate |
| :---: | :--- | :--- | :--- |
| **P1** | Wrapping & Viewport Foundation + Systemic Hit-Box Fixes (`WrapPlain`, `RenderWrappedKV`, `RenderWrappedBullet`, `RenderKVGrid2Col`, `ScrollablePane`, `NewBorderlessTable`, `NewStyledTree`, `RenderMeter`, `Theme` new tokens, fix `boxW` vs `lipgloss.Width(modal)` & `len([]rune)` -> `ansi.StringWidth` across all modals/tabs) | `internal/tui/textwrap.go` (new), `internal/tui/viewport_pane.go` (new), `internal/tui/widgets.go` (new), `internal/tui/styles.go`, `internal/tui/mouse.go`, `internal/tui/model.go` | `go test -race ./internal/tui -run "TestTextWrap|TestViewportHitbox"` |
| **P2** | **3-Part Action Preview Modal Redesign** (Header Banner + execution pill, Borderless `lipgloss/table` Guaranteed Effects with polarity coloring, Visual Odds Meter + `-0%` suppression + 2-column Drivers/Penalties split, Left-Rail Success/Failure sub-cards, Scrollable body at `80×24`, `[Tab: Minimize]` integration) | `internal/tui/modals.go`, `packs/core/locale/{en,ru}.yaml` | `preview_modal_test.go` + `tuishot` (`04_preview_modal_*` at `120×36` & `80×24`) |
| **P3** | **HUD, Footer & `[1] Life` Readability Pass** (Zero-truncation HUD Line 2 Net Worth priority rules, `100×30` Line 1 city space, non-clipping footer hints, wrapped World News & Profile fields, line-accurate `bubbles/viewport` Life Story feed) | `internal/tui/hud.go`, `internal/tui/desk.go`, `internal/tui/model.go`, `packs/core/locale/{en,ru}.yaml` | `layout_test.go` anti-truncation assertions on `02_desk_*` & `10_compact_desk_*` |
| **P4** | **`[2] Career & Money` (`Jobs`, `Businesses`, `Markets`, `Items`) Craft Pass** (2-col KV grid + wrapped Degrees/Resume/Taxes, Job Search modal/board detail footer, `lipgloss/table` for Pro Markets & Bonds/Debts, `80×24` Easy Mode scroll fix, `[5] Items` wrapped empty state + Selected Item Detail Card) | `internal/tui/views.go`, `internal/tui/views_v01b.go`, `internal/tui/items_view.go`, `internal/tui/education_modal.go` | `layout_test.go` + `tuishot` (`03_markets`, `08_business`, `11_compact_markets`, `17_items_shop`, `18_career_*`) |
| **P5** | **`[3] People & World`, `[i]` Drawer & Remaining Modals** (`lipgloss/tree` Family Tree in `[3] People`, `lipgloss/table` Macro Economies + wrapped scrollable World News in `[3] World`, wrapped `ScrollablePane` Inspector Drawer, wrapped Milestones in `EndScreen` + wrapped Period Events in `JournalGraph` + `lipgloss/table` in `TimelineDiff`) | `internal/tui/views_v01b.go`, `internal/tui/views.go`, `internal/tui/drawer.go`, `internal/tui/endscreen.go`, `internal/tui/journal_graph.go`, `internal/tui/diff.go`, `docs/design/VISUAL_GUIDELINES.md`, `tools/tuishot/main.go` | Full `make check` (`>= 75%` `internal/tui`) + `make shots` full visual inspection |

### 5.2 Complete File Touch Matrix

| File | Action | Key Changes |
| :--- | :---: | :--- |
| `internal/tui/textwrap.go` | **New** | `WrapPlain`, `WrapStyledLines`, `RenderWrappedKV`, `RenderWrappedBullet`, `RenderKVGrid2Col`, `TruncateTail`, `KVItem`. |
| `internal/tui/viewport_pane.go` | **New** | `ScrollablePane`, `PaneHit`, `PaneRect`, `RenderScrollablePane` (wrapping `bubbles/viewport` + hit-box Y-offset translation + minimal scroll rail). |
| `internal/tui/widgets.go` | **New** | `NewBorderlessTable` (`lipgloss/table`), `NewStyledTree` (`lipgloss/tree`), `NewStyledList` (`lipgloss/list`), `RenderMeter` (8-subcell Unicode / ASCII / `NO_COLOR`), `RenderRailCard`, `classifyDeltaStyle`. |
| `internal/tui/styles.go` | Modify | Add 8 WCAG AA Light/Dark `AdaptiveColor` tokens (§4.3); make `FitWidth`/`ClampLine` ASCII-tail safe (`"..."` when `Theme.ASCII`); replace naive `WrapText` with `WrapPlain`. |
| `internal/tui/modals.go` | Modify | Full Action Preview redesign (§3); fix `lipgloss.Width(modal)` and `ansi.StringWidth` hit-box calculations across `RenderActionPreviewModal`, `RenderOpportunityModal`, `RenderInterruptModal`; `Padding(0, 1)` compact modal mode when `height <= 25`. |
| `internal/tui/hud.go` | Modify | Priority-preserving HUD Line 2 layout (zero Net Worth/Cash truncation at `120×36`, `100×30`, `80×24`); `100×30` Line 1 city clearance. |
| `internal/tui/desk.go` | Modify | Wrapped Character Profile & World News (`ScrollablePane`), `bubbles/viewport` Life Story feed (line-based scrolling), `ansi.StringWidth` hit-boxes. |
| `internal/tui/views.go` | Modify | `[2] Career` 2-col KV grid + wrapped Degrees/Resume/Taxes + Job Search detail footer; Pro Markets & World Macro `lipgloss/table`; wrapped scrollable World News. |
| `internal/tui/views_v01b.go` | Modify | `[3] People` generational `lipgloss/tree` with cursor/hit-box leaf mapping; wrapped `[2] Businesses` empty state & cards. |
| `internal/tui/items_view.go` | Modify | Wrapped empty state in `[5] Items`, Selected Item Detail Card footer in Shop Catalog, scrollable `80×24` Easy Markets (fixing silent Fund 3 & holdings drop). |
| `internal/tui/drawer.go` | Modify | `ScrollablePane` docked/overlay Inspector Drawer with wrapped title, `RenderWrappedKV` fields, and `lipgloss/list` stat provenance. |
| `internal/tui/endscreen.go` | Modify | Wrapped `Key Moments` (`lipgloss/list`), fix `lipgloss.Width(modal)` & `ansi.StringWidth` button hit-boxes. |
| `internal/tui/journal_graph.go` | Modify | Wrapped `ScrollablePane` for Period Events, fix `lipgloss.Width(modal)` & `ansi.StringWidth` hit-boxes. |
| `internal/tui/diff.go` | Modify | `lipgloss/table` for Actor & Macro diff matrices; wrapped `Only in A/B`; `ScrollablePane` for Life Dossier. |
| `internal/tui/education_modal.go` | Modify | `lipgloss/tree` prerequisite visualization in Step 1; fix `lipgloss.Width(modal)` hit-boxes. |
| `internal/tui/model.go` & `mouse.go` | Modify | Add `PaneScroll map[string]int` & `paneRects []PaneRect`; pointer-targeted wheel dispatch; `PgUp`/`PgDn`/`Home`/`End` scroll handling; localize timeline fork toast; fix footer truncation. |
| `packs/core/locale/{en,ru}.yaml` | Modify | Add Action Preview table headers & sub-card labels (`ui.preview.col_metric`, `ui.preview.col_change`, `ui.preview.drivers`, `ui.preview.penalties`, `ui.preview.on_success`, `ui.preview.on_failure`, `ui.preview.instant`); tighten `ui.footer.hints_compact`. |
| `internal/tui/layout_test.go` + new unit tests | Modify/New | Add `textwrap_test.go`, `preview_modal_test.go`, `viewport_hitbox_test.go`, and anti-truncation regression checks. |
| `tools/tuishot/main.go` | Modify | Add compact `04b_preview_modal_ru_80x24` & `04b_preview_modal_en_80x24` shots to lock Action Preview pixel verification at `80×24`. |

### 5.3 Architectural Pre-Mortem (6 Failure Modes & Mitigations)

| # | Failure Mode | Root Cause Trigger | Concrete Mitigation |
| :---: | :--- | :--- | :--- |
| 1 | **Mouse Hit-Box Drift in Scrolled Panes & Modals** | Content rows move by `vp.YOffset` when wrapped lines scroll, or centered modal X uses `boxW` instead of `lipgloss.Width(modal)` (`boxW+2`), or button width uses `len([]rune)`. | Enforce `RenderScrollablePane` as the sole hit-box translator (filtering `0 <= relY < innerH` strictly); enforce `modalW := lipgloss.Width(modal)` and `ansi.StringWidth(...)` in every modal; verify via dedicated click-coordinate tests at `YOffset = 0` and `YOffset > 0` in `viewport_hitbox_test.go`. |
| 2 | **ANSI Escape Bleed & Unbreakable Token Line Overflow** | Wrapping a pre-styled ANSI string splits before `\x1b[0m`; or `ansi.Wordwrap` refuses to break a token with `wordLen >= limit`, failing `assertFrameGeometry`. | Wrap plain text strictly via `ansi.Wrap` (never `ansi.Wordwrap` on narrow panes), apply `lipgloss.Style.Render` *per wrapped line*, and clamp output via `ClampLine(line, width)`. |
| 3 | **`lipgloss/table` Width Mismatch / Narrow-Width Collapse** | Mixing `BorderLeft(true)` with `BorderColumn(false)` triggers `resizing.go:388` 2-cell border mismatch; passing `Width < sum(padding)` causes negative inner cell width at `resizing.go:297`. | Always construct tables via `NewBorderlessTable` (all vertical borders `false`, only `BorderHeader(true)`), guard `innerW >= 32` (falling back to `RenderWrappedKV` below `32`), and run `ClampLine` on every rendered table line. |
| 4 | **`80×24` Vertical Overflow from Multi-Line Expansion** | Wrapping a 1-line row into 2–3 lines expands a modal or panel past `24` rows, silently pushing Confirm/Cancel buttons or bottom sections below `ClampFrame` cut-off. | Wrap every variable-height modal body and panel body in `ScrollablePane` with explicit `innerH` budget; keep modal Header Banner and Action Bar **pinned outside the viewport**; switch `ModalBox` to `Padding(0, 1)` when `height <= 25`. |
| 5 | **Light Theme, `NO_COLOR`, or `--ascii` Visual Breakage** | Raw hex fills (e.g., `bubbles/progress` defaults) render dark-on-dark on light terminals or emit ANSI escapes under `NO_COLOR=1`; `lipgloss/tree` default enumerator emits UTF-8 `├──`/`╰──` under `--ascii`. | Use `RenderMeter` backed strictly by `Theme`'s `AdaptiveColor` + `NoColor` + `ASCII` flags; pass custom ASCII enumerator/indenter to `lipgloss/tree` when `theme.ASCII == true`; run `layout_test.go` across all 4 modes (`Unicode`, `Nerd`, `ASCII`, `NO_COLOR`). |
| 6 | **`v0.10.0` Scope Overlap / Merge Friction** | `v0.10.0` modifies `desk.go` (auto-hide empty Opportunities + Minimize Dock), `views.go` (moves Job Search Results to modal), `modals.go` (`[Tab: Minimize]`), and `diff.go` (Styled Life Dossier). | Sequence `v0.10.4` strictly after `v0.10.0` merges to `main` (matching `ROADMAP.md` DAG `V100 --> V104`). Design all `v0.10.4` primitives (`textwrap.go`, `viewport_pane.go`, `widgets.go`) as standalone additive files that cleanly adopt `v0.10.0`'s `[Tab: Minimize]` button, Job Search modal, and Styled Dossier cards. |

### 5.4 Closed-Loop Verification Plan

1. **Automated Unit & Geometry Suites (`go test -race ./internal/tui/...`):**
   - `textwrap_test.go`: Cyrillic/English/Nerd Font grapheme width invariance, long unbreakable token wrapping (zero overflow at `width=18..80`), hanging-indent alignment, `ASCII` `"..."` vs Unicode `"…"` tail check, zero ANSI SGR bleed across lines.
   - `preview_modal_test.go`: Deterministic vs stochastic previews, zero `-0%` factor emission, polarity coloring (Stress `+3` warning/red vs Education `+5` green vs Cash `-€2,500` amber), 2-column Drivers/Penalties split at `120×36`, stacked scrollable layout at `80×24` with pinned `[Enter]`/`[Tab]`/`[Esc]` buttons verified clickable at exact `(X, Y)`.
   - `viewport_hitbox_test.go`: Scroll `YOffset` via mouse wheel at pointer coordinates `(X, Y)`, click visible row `k` after scrolling, confirm exact row `k + YOffset` activates and off-viewport rows never intercept clicks.
   - **Anti-Truncation Regression Assertions in `layout_test.go`:** Strip ANSI from rendered `120×36` frames (both `en` and `ru`) and assert that populated fields—HUD Net Worth & Cash (even with `BURNOUT` + `[Sandbox]`), `[2] Career` Credit Score / Tax Country / Living Costs / Degrees / Resume, `[i]` Drawer full title, and `Action Preview` Guaranteed Effects & Outcomes—render their full values with **zero `…` clipping**.
2. **Full Repository Quality Gate (`make check` & Static Build):**
   - `make check` (`gofumpt`, `go vet`, `golangci-lint`, `go test -race ./...`, `TestDeterminism -count=5`, per-package coverage `>= 75%` for `internal/tui`).
   - `CGO_ENABLED=0 make build-all` verifying zero CGO regressions across all 5 cross-compile targets.
   - `packcheck` confirming 100% `en`/`ru` locale key parity for all new `ui.preview.*` and updated `ui.footer.*` keys.
3. **Mandatory Pixel Verification Gate (`make shots`):**
   - Regenerate PNGs via `make shots` (`tools/tuishot`) covering `120×36`, `100×30`, and `80×24` in both `en` and `ru` (including new `04b_preview_modal_{en,ru}_80x24.png`).
   - Visually inspect every modified screen via `read_file` to confirm crisp typography, balanced negative space, zero unintended `…`, and clean `NO_COLOR`/`--ascii`/Nerd Font rendering before merge.

---

## Sources

1. **Charmbracelet Lipgloss (`v1.1.1`) — Style, `table`, `tree`, `list` Sub-packages:** [github.com/charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss) & [pkg.go.dev/github.com/charmbracelet/lipgloss](https://pkg.go.dev/github.com/charmbracelet/lipgloss) (verified locally against `lipgloss@v1.1.1/{table/table.go,table/resizing.go,tree/tree.go,tree/enumerator.go,list/list.go}`).
2. **Charmbracelet Bubbles (`v1.0.1`) — `viewport` & `progress` Components:** [github.com/charmbracelet/bubbles](https://github.com/charmbracelet/bubbles) & [pkg.go.dev/github.com/charmbracelet/bubbles/viewport](https://pkg.go.dev/github.com/charmbracelet/bubbles/viewport) (verified locally against `bubbles@v1.0.1/{viewport/viewport.go,progress/progress.go,go.mod}`).
3. **Charmbracelet Bubble Tea (`v1.3.11`) — Elm-Architecture TUI Runtime & Mouse/Key Events:** [github.com/charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea).
4. **Charmbracelet `x/ansi` (`v0.12.0`) — Grapheme-Aware `Wrap`, `Wordwrap`, `Truncate`, `Cut`, `StringWidth`:** [github.com/charmbracelet/x/tree/main/ansi](https://github.com/charmbracelet/x/tree/main/ansi) (verified locally against `x/ansi@v0.12.0/{wrap.go,truncate.go}`).
5. **Charmbracelet v2 Architecture & Migration Reference (`charm.land`):** [github.com/charmbracelet/bubbletea/releases](https://github.com/charmbracelet/bubbletea/releases) & [github.com/charmbracelet/lipgloss/releases](https://github.com/charmbracelet/lipgloss/releases).
6. **WCAG 2.1 Contrast Guidelines (AA `>= 4.5:1` Text Legibility):** [w3.org/TR/WCAG21/#contrast-minimum](https://www.w3.org/TR/WCAG21/#contrast-minimum).
7. **NO_COLOR Standard for Terminal Accessibility:** [no-color.org](https://no-color.org/).
8. **Worldline Authoritative Local References:** `docs/design/VISUAL_GUIDELINES.md`, `docs/design/V010_ACTIONS_HUB_CONFIG_SPEC.md`, `docs/architecture/ROADMAP.md`, `internal/tui/{styles,icons,hud,desk,views,views_v01b,items_view,modals,drawer,endscreen,education_modal,journal_graph,diff,model,mouse,keymap,layout_test}.go`, and `docs/playthroughs/screenshots/*.png`.
