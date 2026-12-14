# Worldline Visual & TUI Design Guidelines

Authoritative styling, typography, frame hierarchy, icon-set, and visual verification rules for Worldline's Bubble Tea TUI (`internal/tui`).

---

## 1. Visual Hierarchy & Frame Discipline

1. **Maximum Two Visual Borders per Screen**:
   - Use **clean typographic alignment, 1-cell `┃` / `|` left-rail accents, and subtle horizontal rules** inside panes; reserve rounded box borders (`PanelBox`) exclusively for top-level structural columns (`About You`, `Life Story`, `World News`), sky-blue accented docked drawers (`DrawerBox` `#38BDF8` / `#0369A1`), and active Layer-1 modals (`ModalBox` / `IntrBox`).
   - Elevated panel (`SurfaceBG`: `#0F172A` Dark / `#FFFFFF` Light), HUD/footer bar (`ChromeBG`: `#111827` Dark / `#F1F5F9` Light), and selection (`#1E293B` / `#F8FAFC`) tones lift panes above the **transparent outer terminal canvas** using SGR-reset-aware `PaintSurface` / `PaintChromeLine`.
   - Never nest bordered boxes inside bordered boxes.
2. **Strict Light & Dark Terminal Legibility, Polarity & Accessibility Palettes**:
   - Every foreground/background pair uses calibrated Light/Dark `CompleteAdaptiveColor` (`ANSI256` fallback included) tokens targeting `>= 4.5:1` WCAG AA contrast (`default`, `colorblind_okabe_ito`) and `>= 7.0:1` WCAG AAA (`high_contrast`) across Surface, Chrome, and Pill states.
   - `Locked` / unavailable items keep `>= 4.5:1` AA legibility (`#94A3B8` Dark / `#475569` Light); active selection (`Theme.Selected`) always takes precedence over `Locked`.
   - Supports `--color-mode` / Settings `color_mode` (`default`, `colorblind_okabe_ito`, `high_contrast`) and `--theme` / Settings `color_polarity` (`auto`, `dark`, `light`, live-switchable on `LaunchScreen` via `[T]` / `[Ctrl+T]` or Settings row `15`), plus Foot `TERM=foot*` TrueColor detection when `COLORTERM` is unset.
   - Never render dark-slate background bars (`#1E293B`) over light terminal themes without switching background polarity. Character identity headers use clean bold typography (`CharName`) or subtle tinted highlights (`Selected`), never heavy black full-width blocks on light themes.
   - Respect `NO_COLOR` and `TERM=dumb` automatically (`kit.NewThemeWithOptions`), distinguishing semantic states via `Bold`, `Underline`, `Italic`, `Reverse`, and `>`, `=`, `~`, `!` glyphs without `Faint` dimness.
3. **Top Bar (HUD) Compactness**:
   - Strictly **3 chrome-painted HUD lines total** (Line 1: Brand badge + Date + Age/Stage + City + Speed/Play (`>`/`||`) + `[C]` Cadence + `[J]` + Locale `[EN]`/`[RU]`; Line 2: Stitch status pills for Health + Stress + `Load`/`Нагр` bandwidth [clickable to toggle Inspect Drawer] + Education + preserved `Rep`/`Реп.` across `80x24`–`120x36` + Cash + Net Worth (`18+`) + non-color alert tags + `[Auto]` / `[Queue: N]`; Line 3: Navigation tabs with `#38BDF8` active underline + `[Actions]` / `[F2]`).
   - Row 36 global footer renders inside `PaintChromeLine` with non-destructive `Toast` slot, version tag, and tight EN/RU keybind hints (`<= 118` visible cols on `120x36`).
   - Never wrap HUD lines; truncate city/location cleanly with `ansi.Truncate` and ellipsis (`…` or `...` in ASCII) when viewport width is tight (`80x24`), keeping right-aligned pill hitbox widths aligned to measured `ansi.StringWidth(rendered)`.
4. **Semantic Color Tokens & 7 Non-Color Cues**:
   - **Accent (`#0369A1` / `#38BDF8`, Okabe-Ito Rose `#8C2D62`/`#D68FB5`)**: Brand badge, active tab underline, panel headings.
   - **Positive (`#166534` / `#4ADE80`, Okabe-Ito Sky Blue `#0072B2`/`#56B4E9`)**: Income gains, promotions, good Life Story entries, healthy gauges.
   - **Warning (`#92400E` / `#FBBF24`, Okabe-Ito Amber `#8C5300`/`#F0E442`)**: Moderate stress (`50–74`, HUD warning at `>= 50`), expiring opportunities, queued decisions, pending alerts.
   - **Negative / Critical (`#B91C1C` / `#F87171`, Okabe-Ito Vermilion `#B83A00`/`#FF7A3D`)**: Health danger (`< 40`), burnout (`Stress >= 75`), bad Life Story entries, deficits, death/legal crises.
   - **Muted (`#526277` / `#94A3B8`)**: Dates, secondary metadata, locked underage tabs (`(18+)`), subtle dividers.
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

- **Isolated `internal/tui/kit` Primitives (`depguard` enforced)**: `internal/tui/kit` may import ONLY Go stdlib and Charmbracelet (`bubbletea`, `lipgloss`, `bubbles/viewport`, `x/ansi`). Shared components: `Modal`/`ModalStack` (unified Z-order across Render/Key/Wheel), `MinimizedDock`, `ComputeModalFrame`/`RenderModalBox`/`ModalShell`, `RenderPanel`/`RenderDrawer`/`RenderModalSurface`, `SplitPane`, `ActionBar`, `TabStrip`, `SettingRow`, typed non-destructive `Toast`/`RenderToastBanner`, 1-cell `┃`/`│` scroll rails, 8-subcell meters (`▏`..`▉`), 10-cell sparklines (`▁`..`█`), `ScrollTracker.EnsureCursorVisible` (no mouse-wheel snap fight), and `SanitizeASCIIFrame`/`HasNonASCIIChrome`.
- **Two-Step Quit & Non-Destructive Notices**: Bare `q` NEVER dismisses modals or quits immediately on main screens (`[Q]` x2 with confirmation toast, `[Esc]` cancels; single `q` remains on `<80x24` `TierTooSmall`; `Alt+q` is ignored). Modal feedback renders in `Toast`/`RenderToastBanner` above active footer buttons, and `ActionsHub` isolates blocked/status notices in a dedicated `┃` bottom strip without suppressing controls hints.
- **Human-Readable Numbers & Durations**: Always format currency via `sim.FormatHumanMoney` (`$12.5K`, `€4,100`, `₦450K`, never raw minor units) and durations via `sim.FormatHumanDuration` (`1y 4m`, `6m`).
- **Zero Raw Acronyms or Keys**: Every stat, career, event, and relation label renders through localized `i18n` text (`en`/`ru`), never raw identifiers (`direct_offer`, `risk_taker`, `child_curiosity`).
- **Cell-Width Safety**: Never measure display width with `len()` or slice strings with `s[:n]`. Always use `lipgloss.Width`, `ansi.StringWidth`, and `ansi.Truncate`.
- **Responsive Breakpoints**:
  - **3-Pane Wide (`mainW >= 80`, e.g. `120x36` with Docked `[i]` Drawer width `33`/`28`)**: `[1] Life Desk` maintains simultaneous `About You` + `Life Story` + `Inspect Drawer` panes cleanly without collapsing to compact.
  - **Wide (`>= 96` wide, `> 25` tall / `>= 100x30`)**: 2-column primary layout (`LaunchScreen` 186-country Explorer, `EndScreen` Bio + Heirs/Heirloom Transfer, `ActionPreview` side-by-side Outcomes & `│` Factors) and comfortable modal padding (`PadV=1, PadX=2`).
  - **Compact (`80x24` – `95x25`)**: Single-column stacked layout with chrome top strip, automatic truncation, scrollable panes, `<= 1`-line block strip, and tight modal padding (`PadV=0, PadX=1`).
  - **Guard (`< 80x24`)**: Centered minimal resize prompt with zero panics or garbled wrapping.
- **No Layout Shift**: Reserve fixed widths for gauges (`4` cells), scroll/selection prefixes (`"> "` vs `"  "`), and status badges so hovering or cursor motion never shifts neighboring text. Selected rows always display `Theme.Selected` even when locked/unaffordable.
- **Keyboard-Only Reachability & Mouse Toggle**: Support `--no-mouse` and runtime `MouseEnabled` toggle (`Settings` row 16) plus non-TTY startup guard. Every action has keyboard bindings (`[`/`]` pane focus cycling, `[X]`/`[Backspace]` queue cancel, `[N]` compact news toggle, `[Ctrl+G]` Global Search, `[Ctrl+A]`/`[Alt+A]` Autopilot, `[Ctrl+L]` language toggle inside modals, Cyrillic ЙЦУКЕН parity, `Ctrl+H` backspace, and Windows `Space` rune handling).

---

## 4. Mandatory Visual Verification Gate

Every UI change MUST pass both automated geometry tests and human/agent pixel review:
1. Run `go test -race ./internal/tui/...` (`layout_test.go` verifies `en`/`ru` × `120x36` / `100x30` / `80x24` × `ASCII`/`Unicode`/`Nerd` × all overlays with zero line overflow).
2. Capture headless PNGs via `make shots` (`tools/tuishot`) and visually inspect every affected screenshot via `read_file` (or live terminal via `spectacle -b -n -o <path>.png`) before merging.
