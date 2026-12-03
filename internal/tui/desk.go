package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"worldline/internal/kernel"
	"worldline/internal/sim"
)

// TurnDelta tracks changes between the previous turn and current state for the Desk Last-Turn Delta Strip.
type TurnDelta struct {
	HasData      bool
	TicksStepped int64
	NetWorthDiff kernel.Amount
	HealthDiff   float64
	StressDiff   float64
	NewEvents    int
}

// RenderDeskTab renders Tab 1: Last-Turn Delta Strip + Opportunities/Focus and Chronicle Feed
// in either 2-column Wide or single-column stacked Compact (80x24) layout.
func (m *Model) RenderDeskTab(desk sim.DeskView, width, bodyHeight int, compact bool) string {
	deltaLine := m.renderDeltaStrip(width)
	panelH := bodyHeight - 1
	if panelH < 8 {
		panelH = 8
	}

	buildLeft := func(innerW, innerH int, includeFocus bool) []string {
		var leftLines []string
		leftLines = append(leftLines, m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.desk.opps"), innerW)))
		if desk.LockedByIntr {
			leftLines = append(leftLines, m.Theme.Critical.Render(FitWidth(m.tr("ui.interrupt.locked_banner"), maxInt(innerW-2, 12))))
		}
		if len(desk.Opportunities) == 0 {
			leftLines = append(leftLines, m.Theme.Muted.Render(FitWidth(m.tr("ui.desk.empty_opps"), innerW)))
		} else {
			maxOpps := minInt(len(desk.Opportunities), maxInt(innerH-2, 2))
			if includeFocus {
				maxOpps = minInt(len(desk.Opportunities), maxInt(innerH-8, 2))
			}
			for i := 0; i < maxOpps; i++ {
				if len(leftLines) >= innerH {
					break
				}
				o := desk.Opportunities[i]
				pin := " "
				if o.Pinned {
					pin = "*"
				}
				prefix := "  "
				if i == m.DeskCursor && !desk.LockedByIntr {
					prefix = "> "
				}
				row := fmt.Sprintf("%s%s %-s [%s · %dm]", prefix, pin, o.Title, o.PriceText, o.ExpiresIn)
				row = FitWidth(row, innerW)
				switch {
				case desk.LockedByIntr:
					leftLines = append(leftLines, m.Theme.Locked.Render(row))
				case i == m.DeskCursor:
					leftLines = append(leftLines, m.Theme.Selected.Render(row))
				default:
					leftLines = append(leftLines, m.Theme.Value.Render(row))
				}
				if !compact && len(leftLines) < innerH {
					detail := FitWidth("    "+o.Detail, innerW)
					if desk.LockedByIntr {
						leftLines = append(leftLines, m.Theme.Locked.Render(detail))
					} else {
						leftLines = append(leftLines, m.Theme.Muted.Render(detail))
					}
				}
			}
		}

		if includeFocus {
			leftLines = append(leftLines, "", m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.desk.focus"), innerW)))
			focuses := []kernel.FocusMode{
				kernel.FocusGrindCareer,
				kernel.FocusUpskill,
				kernel.FocusNetwork,
				kernel.FocusScoutDeals,
				kernel.FocusRecover,
			}
			for _, f := range focuses {
				if len(leftLines) >= innerH {
					break
				}
				lbl := m.tr("core.focus." + string(f))
				mark := "  "
				style := m.Theme.Muted
				if m.Engine.State.Focus == f {
					mark = "● "
					if m.Theme.ASCII {
						mark = "* "
					}
					style = m.Theme.Badge
				}
				leftLines = append(leftLines, style.Render(FitWidth(mark+lbl, innerW)))
			}
		}
		if len(leftLines) > innerH {
			leftLines = leftLines[:innerH]
		}
		return leftLines
	}

	buildRight := func(innerW, innerH int) []string {
		var rightLines []string
		rightLines = append(rightLines, m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.desk.chronicle"), innerW)))
		if len(desk.Chronicle) == 0 {
			if m.Lang == "ru" {
				rightLines = append(rightLines, m.Theme.Muted.Render(FitWidth("Событий пока нет. Нажмите [Space] для хода.", innerW)))
			} else {
				rightLines = append(rightLines, m.Theme.Muted.Render(FitWidth("No chronicle entries yet. Press [Space] to step.", innerW)))
			}
		} else {
			for _, c := range desk.Chronicle {
				if len(rightLines) >= innerH {
					break
				}
				line := fmt.Sprintf("%s [%s] %s", c.Date, strings.ToUpper(c.Category), c.Text)
				rightLines = append(rightLines, m.Theme.Value.Render(FitWidth(line, innerW)))
				if !compact && c.Cause != "" && len(rightLines) < innerH {
					rightLines = append(rightLines, m.Theme.Muted.Render(FitWidth("   ↳ "+c.Cause, innerW)))
				}
			}
		}
		return rightLines
	}

	if compact {
		topH := maxInt(panelH*50/100, 5)
		botH := maxInt(panelH-topH, 5)
		innerW := maxInt(width-4, 20)
		topBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(topH-2, 3)).Render(strings.Join(buildLeft(innerW, maxInt(topH-2, 3), false), "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(botH-2, 3)).Render(strings.Join(buildRight(innerW, maxInt(botH-2, 3)), "\n"))
		return deltaLine + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 46 / 100
	if leftW < 34 {
		leftW = 34
	}
	rightW := width - leftW - 1
	if rightW < 30 {
		rightW = 30
		leftW = width - rightW - 1
	}
	innerH := maxInt(panelH-2, 4)
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(buildLeft(leftW-4, innerH, true), "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(buildRight(rightW-4, innerH), "\n"))
	cols := lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
	return deltaLine + "\n" + cols
}

func (m *Model) renderDeltaStrip(width int) string {
	lbl := m.Theme.Badge.Render(m.tr("ui.desk.delta") + ":")
	if !m.LastDelta.HasData {
		msg := "Ready — press [Space] to step turn or [Enter] to act."
		if m.Lang == "ru" {
			msg = "Готово — нажмите [Space] для хода или [Enter] для действия."
		}
		return ClampLine(lbl+" "+m.Theme.Muted.Render(msg), width)
	}
	nwStyle := m.Theme.Positive
	nwSign := "+"
	if m.LastDelta.NetWorthDiff < 0 {
		nwStyle = m.Theme.Negative
		nwSign = ""
	}
	hpStyle := m.Theme.Positive
	if m.LastDelta.HealthDiff < 0 {
		hpStyle = m.Theme.Negative
	}
	stStyle := m.Theme.Positive
	if m.LastDelta.StressDiff > 0 {
		stStyle = m.Theme.Warning
	}
	evUnit := "ev"
	mUnit := "m"
	if m.Lang == "ru" {
		evUnit = "соб."
		mUnit = "м"
	}
	strip := fmt.Sprintf("%s Δ%s %s  ·  Δ%s %s  ·  Δ%s %s  ·  +%d %s (%d%s)",
		lbl,
		m.tr("hud.nw"),
		nwStyle.Render(nwSign+sim.FormatCompactMoney(m.LastDelta.NetWorthDiff, "$")),
		m.tr("hud.hp"),
		hpStyle.Render(fmt.Sprintf("%+.0f", m.LastDelta.HealthDiff)),
		m.tr("hud.stress"),
		stStyle.Render(fmt.Sprintf("%+.0f", m.LastDelta.StressDiff)),
		m.LastDelta.NewEvents,
		evUnit,
		m.LastDelta.TicksStepped,
		mUnit,
	)
	return ClampLine(strip, width)
}
