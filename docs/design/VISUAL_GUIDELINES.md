# Worldline Visual & TUI Design Guidelines

Authoritative styling, typography, frame hierarchy, icon-set, and visual verification rules for Worldline's Bubble Tea TUI (`internal/tui`).

---

## 1. Visual Hierarchy & Frame Discipline

1. **Maximum Two Visual Borders per Screen**:
   - Use **clean typographic alignment and subtle horizontal rules** inside panes; reserve rounded box borders (`PanelBox`) exclusively for top-level structural columns (`About You`, `Life Story`, `World News`) and active Layer-1 modals (`ModalBox` / `IntrBox`).
   - Never nest bordered boxes inside bordered boxes.
2. **Strict Light & Dark Terminal Legibility**:
   - Every foreground/background pair MUST use `lipgloss.AdaptiveColor{Light: ..., Dark: ...}` calibrated for >= 4.5:1 WCAG AA contrast on both light (`#F8FAFC`/`#FFFFFF`) and dark (`#0B1120`/`#0F172A`) terminal backgrounds.
   - Never render dark-slate background bars (`#1E293B`) over light terminal themes without switching background polarity. Character identity headers use clean bold typography (`CharName`) or subtle tinted highlights (`Selected`), never heavy black full-width blocks on light themes.
   - Respect `NO_COLOR` and `TERM=dumb` automatically (`NewTheme`).
3. **Top Bar (HUD) Compactness**:
   - Strictly **3 lines total** (Line 1: Brand badge + Date + Age/Stage + City + Speed/Play indicator; Line 2: Health gauge + Stress gauge + Education + Reputation + Cash + `[C]` Cadence + `[Auto]` pill; Line 3: Navigation tabs + horizontal rule).
   - Never wrap HUD lines; truncate city/location cleanly with `ansi.Truncate` and ellipsis (`…`) when viewport width is tight (`80x24`).
4. **Semantic Color Tokens**:
   - **Accent (`#0369A1` / `#38BDF8`)**: Brand badge, active tab underline, panel headings.
   - **Positive (`#15803D` / `#4ADE80`)**: Income gains, promotions, good Life Story entries, healthy gauges.
   - **Warning (`#B45309` / `#FBBF24`)**: Moderate stress (`55–79`), expiring opportunities, queued decisions, pending alerts.
   - **Negative / Critical (`#B91C1C` / `#F87171`)**: Health danger, burnout (`Stress >= 80`), bad Life Story entries, deficits, death/legal crises.
   - **Muted (`#64748B` / `#94A3B8`)**: Dates, secondary metadata, locked underage tabs (`(18+)`), subtle dividers.

---

## 2. Three-Tier Icon System (`Unicode` / `Nerd Fonts` / `ASCII`)

Icons reinforce scannability without breaking plain terminals or misaligned columns.

| Mode | Activation | Target Terminal | Rule |
| :--- | :--- | :--- | :--- |
| **Unicode (Default)** | Default launch | Any modern UTF-8 terminal (Konsole, Kitty, Alacritty, iTerm2, Windows Terminal) | Clean BMP Unicode (`▶`, `⏸`, `●`, `▲`, `▼`, `★`, `─`, `▁..█`) — zero private-use glyphs |
| **Nerd Fonts (Opt-in)** | `--nerd-fonts` CLI flag or live in-game toggle `[V]` (`[i]` is Details Inspector) or Settings | Terminals configured with a patched Nerd Font (JetBrainsMono NF, MesloLGS NF, etc.) | Every 2-cell Nerd Font icon MUST include a **trailing ASCII space** (`"󰋑 "`, `" "`) so glyphs never collide with adjacent text |
| **ASCII (Fallback)** | `--ascii` flag or `TERM=dumb` | Minimal/CI/SSH terminals | Pure 7-bit ASCII (`>`, `||`, `*`, `+`, `-`, `=`, `.-:=+*#%`) |

### Canonical Icon Map

| Semantic Slot | ASCII | Unicode (Default) | Nerd Font (`--nerd-fonts`) |
| :--- | :---: | :---: | :---: |
| Playing | `>` | `>` | ` ` |
| Paused | `\|\|` | `\|\|` | ` ` |
| Health | `HP` | `♥` | `󰋑 ` |
| Stress | `ST` | `⚡` | `󱐋 ` |
| Education | `ED` | `◈` | `󰑴 ` |
| Cash / Money | `$` | `¤` | `󰇀 ` |
| Life Tab | `[1]` | `●` | ` ` |
| Career & Money Tab | `[2]` | `◆` | `󰃖 ` |
| People & World Tab | `[3]` | `◎` | `󰖟 ` |
| Good Life Story | `+` | `▲` | ` ` |
| Bad Life Story | `-` | `▼` | ` ` |
| World News | `*` | `◇` | ` ` |
| Queued Task | `~` | `◷` | `󱎫 ` |
| Opportunity | `!` | `★` | `󰛨 ` |
| Locked / Guard | `[x]` | `⊘` | ` ` |
| Death / Memorial | `[+]` | `†` | `󰯈 ` |

---

## 3. Content Formatting & Layout Invariance

- **Human-Readable Numbers & Durations**: Always format currency via `sim.FormatHumanMoney` (`$12.5K`, `€4,100`, `₦450K`, never raw minor units) and durations via `sim.FormatHumanDuration` (`1y 4m`, `6m`).
- **Zero Raw Acronyms or Keys**: Every stat, career, event, and relation label renders through localized `i18n` text (`en`/`ru`), never raw identifiers (`direct_offer`, `risk_taker`, `child_curiosity`).
- **Cell-Width Safety**: Never measure display width with `len()` or slice strings with `s[:n]`. Always use `lipgloss.Width`, `ansi.StringWidth`, and `ansi.Truncate`.
- **Responsive Breakpoints**:
  - **Wide (`>= 100x30`)**: 2-column primary layout (left Character/Action column + right Life Story & World News column).
  - **Compact (`80x24` – `99x29`)**: Single-column stacked layout with automatic truncation and scrollable panes.
  - **Guard (`< 80x24`)**: Centered minimal resize prompt with zero panics or garbled wrapping.
- **No Layout Shift**: Reserve fixed widths for gauges (`4` cells), scroll/selection prefixes (`"> "` vs `"  "`), and status badges so hovering or cursor motion never shifts neighboring text.

---

## 4. Mandatory Visual Verification Gate

Every UI change MUST pass both automated geometry tests and human/agent pixel review:
1. Run `go test -race ./internal/tui/...` (`layout_test.go` verifies `en`/`ru` × `120x36` / `100x30` / `80x24` × `ASCII`/`Unicode`/`Nerd` × all overlays with zero line overflow).
2. Capture headless PNGs via `make shots` (`tools/tuishot`) and visually inspect every affected screenshot via `read_file` (or live terminal via `spectacle -b -n -o <path>.png`) before merging.
