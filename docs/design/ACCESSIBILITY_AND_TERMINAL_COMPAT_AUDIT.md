# Worldline Accessibility & Cross-Terminal Compatibility Audit (Backlog #5)

- **Status:** Audited (`2026-12-14`) & Tracked in [`ROADMAP.md`](../architecture/ROADMAP.md) §5 Deferred Backlog #5 *(Lower Priority — aligns naturally with TUI UI-Kit unification)*
- **Primary Packages:** `cmd/worldline`, `internal/config`, `internal/tui`, `packs/core/locale`, `docs/design/VISUAL_GUIDELINES.md`
- **Pinned Terminal Stack (`go.mod`):** `bubbletea v1.3.11`, `lipgloss v1.1.1`, `termenv v0.16.0`

---

## 1. Color & Contrast Accessibility

### 1.1 Palette & Colorblind Failure Modes (`internal/tui/styles.go:72-86, 123-130`)
Current semantic tokens (`Positive`, `Warning`, `Negative`, `Rail*`) sit directly on the Red-Green-Amber confusion axis with insufficient luminance separation:
- **Light theme (`#F8FAFC`/`#FFFFFF` bg):** `posCol` `#15803D` ($L \approx 0.171$), `warnCol` `#B45309` ($L \approx 0.159$), `negCol` `#B91C1C` ($L \approx 0.114$). Under **Deuteranopia** and **Protanopia**, all three collapse into near-identical dark olive/ochre hues at matching luminance. `lockedCol` `#94A3B8` ($L \approx 0.365$) yields **2.53:1** on `#FFFFFF` (below WCAG AA).
- **Dark theme (`#0B1120`/`#0F172A` bg):** `posCol` `#4ADE80` ($L \approx 0.601$) and `warnCol` `#FBBF24` ($L \approx 0.587$) collapse into matching yellow-ochre under **Deuteranopia/Protanopia**. Under **Protanopia**, `negCol` `#F87171` loses red luminance and collides with muted/amber tones. Under **Tritanopia**, `railPosCol` `#34D399` / `posCol` `#4ADE80` collide with accent `#38BDF8`. `lockedCol` `#64748B` yields **3.75:1** on `#0F172A`.
- **`NO_COLOR` collapse (`styles.go:88-121`):** `Positive`, `Negative`, `Warning`, `Label`, `PanelTitle`, `Badge`, `SectionHeader`, `RailPositive`, `RailNegative`, and `RailWarning` all resolve to identical `lipgloss.NewStyle().Bold(true)`. `Locked` and `PillMuted` rely on `Faint(true)`, which Apple `Terminal.app`, legacy `conhost.exe`, and some `tmux` profiles render inconsistently.

### 1.2 Seven Color-Only State Conveyances (Missing Non-Color Cues)
1. **Compact HUD `[Auto]` pill (`hud.go:214-215, 233, 240-241, 247`; `packs/core/locale/en.yaml:388-389`):** Both `AutopilotEnabled=true` and `AutopilotEnabled=false` render the identical literal `[Auto]`, distinguished only by `Positive` vs `Muted`.
2. **Life Book mode paragraphs (`desk.go:735-746`):** Unlike the Life Story feed (`desk.go:764-775`, which prepends `m.Icons.Good`/`Bad`), Book mode tints `p.Tone == "good"` / `"bad"` solely via foreground color.
3. **HUD Line 2 severity thresholds (`hud.go:137-160, 426-463`):** Health (`<40`/`<65`), Stress (`>=75`/`>=50`), Education (`<30`/`>=70`), and Reputation (`<-10`/`>=30`) omit non-color severity markers (`!`/`~`), especially in `<100`-col compact mode where gauges drop (`hud.go:454-476`).
4. **World Macro Inflation column (`views.go:1208, 1228-1236`):** Renders bare `%.1f%%` with regime tiers conveyed strictly via `Positive`/`Warning`/`Negative`.
5. **Probability / Risk / SBLOC LTV meters (`widgets.go:152-210`, `modals.go:581-596,660-676`, `credit_modal.go:295-311`):** `RenderMeter` differentiates bands strictly by color (`NO_COLOR` yields identical `#`/`-`).
6. **Disabled action bar buttons (`views.go:146-154`, `views_v01b.go:67-74,237-244`):** Disabled controls differ from active ones only via `Locked`/`Muted` vs `Positive`/`Warning`.
7. **Cashflow KPI strip (`cashflow_view.go:93-115`):** Entire KPI row is tinted one solid `Positive` or `Negative` style from `NetMonthlySurplus`.

### 1.3 Additive Color Modes & Polarity Override Design
Add `ColorMode string` (`"default"` | `"colorblind_okabe_ito"` | `"high_contrast"`) and `ColorPolarity string` (`"auto"` | `"dark"` | `"light"`) to `config.Config` (`internal/config/config.go:41-59`), CLI flags (`--color-mode`, `--theme`), and `[F2]` Settings (`settings_modal.go`). Keep `NO_COLOR != ""` and `TERM == "dumb"` overriding all color modes (`styles.go:63`).

| Token | `colorblind_okabe_ito` (Light / Dark) | `high_contrast` (Light / Dark, WCAG AAA >=7:1) | `NO_COLOR` Typographic Fix |
| :--- | :--- | :--- | :--- |
| `Positive` / `RailPos` | `#0072B2` (5.2:1) / `#56B4E9` (7.7:1) | `#005A32` (8.3:1) / `#86EFAC` (14.9:1) | `Bold(true)` |
| `Warning` / `RailWarn` | `#8C5300` (6.2:1) / `#F0E442` (13.5:1) | `#7A4100` (7.9:1) / `#FDE047` (16.2:1) | `Bold(true).Italic(true)` |
| `Negative` / `RailNeg` | `#B83A00` (5.8:1) / `#FF7A3D` (6.9:1) | `#990000` (8.9:1) / `#FCA5A5` (10.3:1) + `Underline` | `Bold(true).Underline(true)` |
| `Critical` (fg / bg) | `#FFFFFF` on `#B83A00` / `#0B1120` on `#FF7A3D` | `#FFFFFF` on `#990000` / `#000000` on `#FCA5A5` | `Bold(true).Reverse(true)` |
| `Accent` / `Badge` | `#8C2D62` (7.8:1) / `#D68FB5` (7.2:1) | `#004488` (9.9:1) / `#7DD3FC` (12.8:1) | `Bold(true).Underline(true)` |
| `Locked` | `#475569` / `#94A3B8` | `#475569` (7.6:1) / `#94A3B8` (7.0:1) | Normal (drop `Faint`) |
| `Selected` (fg / bg) | `#0F172A` on `#DBEAFE` / `#F8FAFC` on `#1E293B` | `#FFFFFF` on `#000000` / `#000000` on `#FFFFFF` | `Reverse(true)` |

When `ColorPolarity != "auto"`, call `lipgloss.SetHasDarkBackground(bool)` explicitly to resolve Windows and `tmux`/`screen` light-background detection failures.

---

## 2. Input, Mouse & Keyboard-Only Reachability

### 2.1 Unconditional Alt-Screen / Mouse / Non-TTY Launch (`cmd/worldline/main.go:229-232`)
- `tea.WithMouseCellMotion()` captures mouse clicks/wheel unconditionally (interfering with native copy-paste, QuickEdit, screen readers, and requiring `isMouseEscapeFragment()` at `actions_hub.go:366-388` for leaked SGR sequences). Add `--no-mouse` CLI flag + `mouse_enabled: true` config field.
- When stdin/stdout is redirected or non-TTY without a controlling TTY, `bubbletea` either fails with raw `open /dev/tty: no such device or address` or emits VT alt-screen escapes into redirected output. Add `term.IsTerminal` pre-flight validation pointing non-TTY callers to `--headless-sim`.

### 2.2 Keyboard-Only Navigation Gaps
1. **`DecisionQueue` cancellation (`desk.go:817-848`, `model.go:2096-2105`):** Currently 100% mouse-only (`RemoveQueuedDecision` has no keyboard trigger on `TabDesk`). Bind `[X]` / `[Backspace]` + cursor row selection or Actions Hub entry.
2. **Compact `80x24` `CompactShowNews` toggle (`desk.go:600-629`):** Currently mutated only inside mouse `rightHits`; bind keyboard toggle `[N]` in compact mode.
3. **Secondary scrollable panes (`model.go:1923-1958`):** `PgUp`/`PgDn`/`Home`/`End` scroll only `desk_story`, `cashflow_in`, and `world_cities` — leaving `desk_char` (`desk.go:526,1011`), `desk_news` (`desk.go:566,1013`), `cashflow_out` (`cashflow_view.go:206`), and `world_macro` (`views.go:1303`) mouse-wheel-only. Add pane-focus cycling (`[`/`]` or `Ctrl+Tab`).
4. **HUD Pill Shortcuts & `Ctrl+A` Multiplexer Collision:** `Ctrl+A` (`model.go:1668`) collides with GNU `screen` prefix; add secondary Autopilot key / Actions Hub action and document `[K]` for Justice/Crime in `help.go`.

### 2.3 Cross-OS Input & Cyrillic ЙЦУКЕН / Layout Edge Cases (`internal/tui/keymap.go`)
1. **Russian ЙЦУКЕН `/` vs `.` collision (`keymap.go:20,68-71`, `model.go:1670,1730`):** Physical QWERTY `/` produces `.` unshifted on Russian layouts, stepping the simulation 1 turn instead of opening Actions Hub (`ю` maps to `.`). Keep `Ctrl+P`/`Ctrl+K` prominent and avoid destructive layout collisions.
2. **`msg.Alt` silently discarded (`keymap.go:59-72`):** `Alt+q` (or `Esc+q` coalesced in `tmux`/`Terminal.app` "Option as Meta") normalizes to `"q"` and **immediately quits without confirmation** (`model.go:1655`). Guard `!msg.Alt` on single-letter rune commands (preserving `AltGr` punctuation on German QWERTZ / European Windows layouts).
3. **Missing Cyrillic map entries (`keymap.go:11-21`):** `'ж'`/`:`, `'э'`/`'`, `'ё'`/`` ` `` are unmapped.
4. **Missing `Ctrl+H` Backspace handling (`model.go:2302`, `actions_hub.go:302`, `global_search.go:45`):** Handle `tea.KeyCtrlH` (`0x08`) alongside `tea.KeyBackspace` (`0x7f`).
5. **Windows `coninput` Space bug (`actions_hub.go:314-359`):** On Windows, `VK_SPACE` arrives as `tea.KeyRunes` `[' ']`, bypassing `case tea.KeySpace` and unexpectedly opening search mode; match `' '` explicitly.

---

## 3. Cross-Platform Emulator Matrix, `--ascii` Purity & `icons.go` Drift

### 3.1 Platform Pitfalls (Verified Against `termenv v0.16.0` & `bubbletea v1.3.11`)
- **macOS `Terminal.app`:** Drops to `ANSI256` (`termenv_unix.go:65`, no `COLORTERM`), Option-as-Meta triggers `Alt` quit bug, `Faint` renders weakly -> add `CompleteAdaptiveColor` ANSI256 indices, `msg.Alt` guard, `Ctrl+H` backspace.
- **macOS `iTerm2` / `Ghostty` / `Kitty` / `WezTerm`:** TrueColor OK; **`hud.go:53` strips trailing space from 2-cell Nerd icons in compact mode**, causing PUA glyph overlap -> keep trailing space in compact `IconNerd`.
- **Windows Terminal:** **`termenv_windows.go:52-55` hardcodes black background** (`ANSIColor(0)`), breaking Light profiles (~1.25:1 contrast) + `VK_SPACE -> KeyRunes` bug -> fix via `--theme light|dark|auto` (`lipgloss.SetHasDarkBackground`).
- **Windows legacy `conhost.exe`:** Same dark-bg bug + default `Consolas`/`Lucida Console` lacks `◷`, `◇`, `✕`, `★`, `▏..▉` -> recommend/auto-fallback `--ascii --no-mouse` when `WT_SESSION == ""`.
- **Linux `tmux` / `screen`:** `termenv_unix.go:237-240` skips OSC 11 on `TERM=screen*|tmux*` (breaks Light terminals), `screen` downgrades to `ANSI256`, default 500ms `escape-time` triggers `Alt` quit, `Ctrl+A` intercepted by `screen` -> fix via `--theme`, `msg.Alt` guard, and secondary Autopilot shortcut.
- **Linux `Foot`:** `TERM=foot*` without `COLORTERM=truecolor` (e.g. over SSH/elevation) falls through to uncolored `Ascii` in `termenv_unix.go:52-63` -> detect `TERM=foot*` / document `COLORTERM=truecolor`.

### 3.2 `--ascii` Mode Leak Inventory
`layout_test.go` and `v0214_viewport_matrix_test.go` verify geometry only — never 7-bit ASCII purity when `ASCII: true`:
- `styles.go:172,186,203` (`FitWidth`, `ClampLine`, `ClampFrame`) + `viewport_pane.go:57,98,132` hardcode `"…"`.
- `hud.go:639-641` (`joinLeftRight` -> `joinLeftRightOpt(..., false)`) leaks `"…"` across **27 call sites in 13 files**.
- Unprotected Unicode literals: `✕` (`desk.go:836`), `σ`/`β` (`drawer.go:238-239`), `Δ` (`views.go:223`), `±` (`drawer.go:560`, `views_v01b.go:895,1173`), `▲`/`▼` (`settings_modal.go:376,379`), `│` (`actions_hub.go:746`, `memoir.go:326`), `★`/`≤` (`housing_modal.go:72`, `mortgage_modal.go:678,797`, `mobility_modal.go:472`), `m²`/`°C`/`°F` (`settings_modal.go:245,247`), arrows (`←`/`→`/`↑`/`↓`) + `·`/`—`/`–` across **39 TUI files** and `packs/core/locale/{en,ru}.yaml`.
- **Fix:** Make `FitWidth`/`ClampLine`/`ClampFrame` ASCII-aware (or `Theme` methods), migrate all `joinLeftRight` calls to `joinLeftRightOpt`, apply `sanitizeASCIIFrame` in `Model.RenderFrame()` when `m.Theme.ASCII` (preserving Cyrillic text/currency), and add an automated `--ascii` chrome assertion to `v0214_viewport_matrix_test.go`.

### 3.3 `icons.go` vs `docs/design/VISUAL_GUIDELINES.md` Drift
- Doc specifies `Health`/`Stress`/`Education`/`Cash`/`TabLife`/`TabMoney`/`TabWorld`/`Lock` glyphs in both ASCII & Unicode plus `News`=`*`, `Queue`=`~`, `Opp`=`!` in ASCII, while `icons.go:68-105` sets all 11 empty (with 7 files bypassing `m.Icons` to hardcode `★`/`†`/`•`).
- `VISUAL_GUIDELINES.md` has 4 internal contradictions (`▶`/`⏸` line 34 vs `>`/`||` lines 42–43; `[C]` Line 2 vs `hud.go:77` Line 1; Stress thresholds `55-79`/`>=80` vs `hud.go:144-147` `>=50`/`>=75`; ASCII sparkline `.-` vs `sparkline.go:12` `._`).
- Fix `hud.go:53` Nerd compact trailing-space strip and reconcile `VISUAL_GUIDELINES.md` + `icons.go` as a single source of truth alongside TUI UI-Kit unification.
