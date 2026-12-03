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

// RenderDeskTab renders Tab 1: Last-Turn Delta Strip + 2-column Opportunities/Focus and Chronicle Feed.
func (m *Model) RenderDeskTab(desk sim.DeskView, width, bodyHeight int) string {
	deltaLine := m.renderDeltaStrip(width)
	panelH := bodyHeight - 1
	if panelH < 8 {
		panelH = 8
	}

	leftW := width * 46 / 100
	if leftW < 42 {
		leftW = 42
	}
	rightW := width - leftW - 1
	if rightW < 36 {
		rightW = 36
	}

	leftInnerW := leftW - 4
	rightInnerW := rightW - 4
	innerH := panelH - 2
	if innerH < 4 {
		innerH = 4
	}

	// Left panel: Opportunities (dimmed & locked if PendingInterrupts > 0) + Standing Focus bar.
	var leftLines []string
	leftLines = append(leftLines, m.Theme.PanelTitle.Render(m.tr("ui.desk.opps")))
	if desk.LockedByIntr {
		leftLines = append(leftLines, m.Theme.Critical.Render(FitWidth(m.tr("ui.interrupt.locked_banner"), maxInt(leftInnerW-2, 12))))
	}
	if len(desk.Opportunities) == 0 {
		leftLines = append(leftLines, m.Theme.Muted.Render(FitWidth(m.tr("ui.desk.empty_opps"), leftInnerW)))
	} else {
		maxOpps := minInt(len(desk.Opportunities), maxInt(innerH-8, 3))
		for i := 0; i < maxOpps; i++ {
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
			row = FitWidth(row, leftInnerW)
			switch {
			case desk.LockedByIntr:
				leftLines = append(leftLines, m.Theme.Locked.Render(row))
			case i == m.DeskCursor:
				leftLines = append(leftLines, m.Theme.Selected.Render(row))
			default:
				leftLines = append(leftLines, m.Theme.Value.Render(row))
			}
			detail := FitWidth("    "+o.Detail, leftInnerW)
			if desk.LockedByIntr {
				leftLines = append(leftLines, m.Theme.Locked.Render(detail))
			} else {
				leftLines = append(leftLines, m.Theme.Muted.Render(detail))
			}
		}
	}

	// Standing Focus list at bottom of left panel.
	leftLines = append(leftLines, "", m.Theme.PanelTitle.Render(m.tr("ui.desk.focus")))
	focuses := []kernel.FocusMode{
		kernel.FocusGrindCareer,
		kernel.FocusUpskill,
		kernel.FocusNetwork,
		kernel.FocusScoutDeals,
		kernel.FocusRecover,
	}
	for _, f := range focuses {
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
		leftLines = append(leftLines, style.Render(FitWidth(mark+lbl, leftInnerW)))
	}
	if len(leftLines) > innerH {
		leftLines = leftLines[:innerH]
	}

	// Right panel: Live bilingual Chronicle Feed.
	var rightLines []string
	rightLines = append(rightLines, m.Theme.PanelTitle.Render(m.tr("ui.desk.chronicle")))
	maxChron := innerH - 1
	if len(desk.Chronicle) == 0 {
		if m.Lang == "ru" {
			rightLines = append(rightLines, m.Theme.Muted.Render("Событий пока нет. Нажмите [Space] для первого хода."))
		} else {
			rightLines = append(rightLines, m.Theme.Muted.Render("No chronicle entries yet. Press [Space] to advance."))
		}
	} else {
		for _, c := range desk.Chronicle {
			if len(rightLines) >= maxChron+1 {
				break
			}
			line := fmt.Sprintf("%s [%s] %s", c.Date, strings.ToUpper(c.Category), c.Text)
			rightLines = append(rightLines, m.Theme.Value.Render(FitWidth(line, rightInnerW)))
			if c.Cause != "" && len(rightLines) < maxChron+1 {
				rightLines = append(rightLines, m.Theme.Muted.Render(FitWidth("   ↳ "+c.Cause, rightInnerW)))
			}
		}
	}

	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(leftLines, "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(rightLines, "\n"))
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
