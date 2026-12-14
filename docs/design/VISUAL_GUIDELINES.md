# Worldline Visual & TUI Design Guidelines

Authoritative styling, typography, frame hierarchy, icon-set, and visual verification rules for Worldline's Bubble Tea TUI (`internal/tui`).

---

## 1. Visual Hierarchy & Frame Discipline

1. **Maximum Two Visual Borders per Screen**:
   - Use **clean typographic alignment and subtle horizontal rules** inside panes; reserve rounded box borders (`PanelBox`) exclusively for top-level structural columns (`About You`, `Life Story`, `World News`) and active Layer-1 modals (`ModalBox` / `IntrBox`).
   - Never nest bordered boxes inside bordered boxes.
2. **Strict Light & Dark Terminal Legibility, Polarity & Accessibility Palettes**:
   - Every foreground/background pair uses calibrated Light/Dark `CompleteAdaptiveColor` / `AdaptiveColor` tokens targeting `>= 4.5:1` WCAG AA contrast on both light (`#F8FAFC`/`#FFFFFF`) and dark (`#0B1120`/`#0F172A`) terminal backgrounds.
   - Supports `--color-mode` / Settings `color_mode` (`default`, `colorblind_okabe_ito`, `high_contrast`) and `--theme` / Settings `color_polarity` (`auto`, `dark`, `light`, applied via startup `lipgloss.SetHasDarkBackground` for Windows Terminal / `tmux` / `screen`), plus Foot `TERM=foot*` TrueColor detection when `COLORTERM` is unset.
   - Never render dark-slate background bars (`#1E293B`) over light terminal themes without switching background polarity. Character identity headers use clean bold typography (`CharName`) or subtle tinted highlights (`Selected`), never heavy black full-width blocks on light themes.
   - Respect `NO_COLOR` and `TERM=dumb` automatically (`kit.NewThemeWithOptions`), distinguishing semantic states via `Bold`, `Underline`, `Italic`, `Reverse`, and `>`, `=`, `~`, `!` glyphs without `Faint` dimness.
3. **Top Bar (HUD) Compactness**:
   - Strictly **3 lines total** (Line 1: Brand badge + Date + Age/Stage + City + Speed/Play (`>`/`||`) + `[C]` Cadence + `[J]` + Locale `[EN]`/`[RU]`; Line 2: Health gauge + Stress gauge + Education + Reputation + Cash + Net Worth (`18+`) + non-color alert tags + `[Auto]` / `[Queue: N]` / status pills; Line 3: Navigation tabs + `[Actions]` / `[F2]`).
   - Never wrap HUD lines; truncate city/location cleanly with `ansi.Truncate` and ellipsis (`…` or `...` in ASCII) when viewport width is tight (`80x24`), keeping right-aligned pill hitbox widths aligned to measured `ansi.StringWidth(rendered)`.
4. **Semantic Color Tokens & 7 Non-Color Cues**:
   - **Accent (`#0369A1` / `#38BDF8`, Okabe-Ito Blue `#005A9C`/`#56B4E9`)**: Brand badge, active tab underline, panel headings.
   - **Positive (`#15803D` / `#4ADE80`, Okabe-Ito Bluish-Green `#007256`/`#009E73`)**: Income gains, promotions, good Life Story entries, healthy gauges.
   - **Warning (`#B45309` / `#FBBF24`, Okabe-Ito Amber `#B45309`/`#E69F00`)**: Moderate stress (`50–74`, HUD warning at `>= 50`), expiring opportunities, queued decisions, pending alerts.
   - **Negative / Critical (`#B91C1C` / `#F87171`, Okabe-Ito Vermilion `#C23B00`/`#D55E00`)**: Health danger (`< 40`), burnout (`Stress >= 75`), bad Life Story entries, deficits, death/legal crises.
   - **Muted (`#64748B` / `#94A3B8`)**: Dates, secondary metadata, locked underage tabs (`(18+)`), subtle dividers.
   - **Mandatory Non-Color Cues**: Every color-encoded status ALSO carries a deterministic text/glyph cue:
     1. HUD compact auto-play pills `[Auto+]` / `[Auto-]` (`[Авт+]` / `[Авт-]` in RU).
     2. Life Book good/bad paragraph bullets (`m.Icons.Good` / `m.Icons.Bad`).
     3. HUD Line 2 vital warning/critical tags (`!`, `~`).
     4. World Macro Inflation markers (`!` high > 6%, `~` elevated > 3.5%, `v` deflation < 0%).
     5. `RenderMeter` `NoColor` tone glyphs (`=`, `~`, `!`, `#`) + `kit.MeterBandTag` (`[OK]`/`[WARN]`/`[HIGH]`) & SBLOC LTV state tags (`[OK]`/`[WARN]`/`[CALL!]`).
     6. Disabled action-bar buttons tagged with `(x)` alongside `Locked` styling.
     7. Cashflow KPI header styling each metric independently with `+`/`-`/`!`/`~`/`*` cues.

---

## 2. Three-Tier Icon System (`Unicode` / `Nerd Fonts` / `ASCII`)

Icons reinforce scannability without breaking plain terminals or misaligned columns.

| Mode | Activation | Target Terminal | Rule |
| :--- | :--- | :--- | :--- |
| **Unicode (Default)** | Default launch | Any modern UTF-8 terminal (Konsole, Kitty, Alacritty, iTerm2, Windows Terminal) | Clean BMP Unicode (`>`, `\|\|`, `●`, `▲`, `▼`, `★`, `◇`, `◷`, `†`, `─`, `▁..█`) — zero private-use glyphs |
| **Nerd Fonts (Opt-in)** | `--nerd-fonts` CLI flag or live in-game toggle `[V]` (`[i]` is Details Inspector) or Settings | Terminals configured with a patched Nerd Font (JetBrainsMono NF, MesloLGS NF, etc.) | Every 2-cell Nerd Font icon MUST include a **trailing ASCII space** (`"󰋑 "`, `" "`) preserved in compact `80x24` headers so glyphs never collide |
| **ASCII (Fallback)** | `--ascii` flag or `TERM=dumb` | Minimal/CI/SSH terminals | Pure 7-bit ASCII (`>`, `\|\|`, `*`, `+`, `-`, `~`, `!`, `._-=+*#%`), enforced across every frame via `kit.SanitizeASCIIFrame` |

### Canonical Icon Map (`internal/tui/kit/icons.go`)

| Semantic Slot | ASCII | Unicode (Default) | Nerd Font (`--nerd-fonts`) |
| :--- | :---: | :---: | :---: |
| Playing | `>` | `>` | ` ` |
| Paused | `\|\|` | `\|\|` | ` ` |
| Health (`HUD label`) | `""` (text) | `""` (text) | `󰋑 ` |
| Stress (`HUD label`) | `""` (text) | `""` (text) | `󱐋 ` |
| Education (`HUD label`) | `""` (text) | `""` (text) | `󰑴 ` |
| Reputation (`HUD label`) | `""` (text) | `""` (text) | `󰓎 ` |
| Cash / Money (`HUD label`) | `""` (text) | `""` (text) | `󰇀 ` |
| Life Tab | `""` (`[1]`) | `""` (`[1]`) | ` ` |
| Career & Money Tab | `""` (`[2]`) | `""` (`[2]`) | `󰃖 ` |
| People & World Tab | `""` (`[3]`) | `""` (`[3]`) | `󰖟 ` |
| Good Life Story | `+ ` | `▲ ` | ` ` |
| Bad Life Story | `- ` | `▼ ` | ` ` |
| World News | `* ` | `◇ ` | ` ` |
| Queued Task | `~ ` | `◷ ` | `󱎫 ` |
| Opportunity / Pin | `! ` / `* ` | `★ ` | `󰛨 ` / ` ` |
| Locked / Guard | `""` (tag) | `""` (tag) | ` ` |
| Death / Memorial | `[+] ` | `† ` | `󰯈 ` |
| Bullet | `* ` | `● ` | ` ` |

---

## 3. UI-Kit Architecture, Content Formatting & Input Invariants

- **Isolated `internal/tui/kit` Primitives (`depguard` enforced)**: `internal/tui/kit` may import ONLY Go stdlib and Charmbracelet (`bubbletea`, `lipgloss`, `bubbles/viewport`, `x/ansi`). Shared components: `Modal`/`ModalStack` (unified Z-order across Render/Key/Wheel), `MinimizedDock`, `ComputeModalFrame`/`RenderModalBox`/`ModalShell`, `SplitPane`, `ActionBar`, `TabStrip`, `SettingRow`, typed non-destructive `Toast`/`RenderToastBanner`, `ScrollTracker.EnsureCursorVisible` (no mouse-wheel snap fight), and `SanitizeASCIIFrame`/`HasNonASCIIChrome`.
- **Two-Step Quit & Non-Destructive Notices**: Bare `q` NEVER dismisses modals or quits immediately on main screens (`[Q]` x2 with confirmation toast, `[Esc]` cancels; single `q` remains on `<80x24` `TierTooSmall`; `Alt+q` is ignored). Modal feedback renders in `Toast`/`RenderToastBanner` above active footer buttons rather than replacing buttons.
- **Human-Readable Numbers & Durations**: Always format currency via `sim.FormatHumanMoney` (`$12.5K`, `€4,100`, `₦450K`, never raw minor units) and durations via `sim.FormatHumanDuration` (`1y 4m`, `6m`).
- **Zero Raw Acronyms or Keys**: Every stat, career, event, and relation label renders through localized `i18n` text (`en`/`ru`), never raw identifiers (`direct_offer`, `risk_taker`, `child_curiosity`).
- **Cell-Width Safety**: Never measure display width with `len()` or slice strings with `s[:n]`. Always use `lipgloss.Width`, `ansi.StringWidth`, and `ansi.Truncate`.
- **Responsive Breakpoints**:
  - **Wide (`>= 96` wide, `> 25` tall / `>= 100x30`)**: 2-column primary layout and comfortable modal padding (`PadV=1, PadX=2`).
  - **Compact (`80x24` – `95x25`)**: Single-column stacked layout with automatic truncation, scrollable panes, and tight modal padding (`PadV=0, PadX=1`).
  - **Guard (`< 80x24`)**: Centered minimal resize prompt with zero panics or garbled wrapping.
- **No Layout Shift**: Reserve fixed widths for gauges (`4` cells), scroll/selection prefixes (`"> "` vs `"  "`), and status badges so hovering or cursor motion never shifts neighboring text. Selected rows always display `Theme.Selected` even when locked/unaffordable.
- **Keyboard-Only Reachability & Mouse Toggle**: Support `--no-mouse` and runtime `MouseEnabled` toggle (`Settings` row 16) plus non-TTY startup guard. Every action has keyboard bindings (`[`/`]` pane focus cycling, `[X]`/`[Backspace]` queue cancel, `[N]` compact news toggle, `[Ctrl+G]` Global Search, `[Ctrl+A]`/`[Alt+A]` Autopilot, `[Ctrl+L]` language toggle inside modals, Cyrillic ЙЦУКЕН parity, `Ctrl+H` backspace, and Windows `Space` rune handling).

---

## 4. Mandatory Visual Verification Gate

Every UI change MUST pass both automated geometry tests and human/agent pixel review:
1. Run `go test -race ./internal/tui/...` (`layout_test.go` verifies `en`/`ru` × `120x36` / `100x30` / `80x24` × `ASCII`/`Unicode`/`Nerd` × all overlays with zero line overflow).
2. Capture headless PNGs via `make shots` (`tools/tuishot`) and visually inspect every affected screenshot via `read_file` (or live terminal via `spectacle -b -n -o <path>.png`) before merging.
