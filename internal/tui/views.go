package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"worldline/internal/sim"
)

// RenderMarketsTab renders Tab 2: Sector Equities with 8-level sparklines, Sovereign Bonds, and Active Debt.
func (m *Model) RenderMarketsTab(mkts sim.MarketsView, width, bodyHeight int) string {
	hint := ClampLine(m.Theme.Muted.Render(m.tr("ui.markets.hint")), width)
	panelH := bodyHeight - 1
	if panelH < 8 {
		panelH = 8
	}
	leftW := width * 64 / 100
	rightW := width - leftW - 1
	leftInner := leftW - 4
	rightInner := rightW - 4
	innerH := panelH - 2
	if innerH < 4 {
		innerH = 4
	}

	// Left panel: Sector Equities table with 10-cell clamped sparklines + numeric delta% anchors.
	var leftLines []string
	leftLines = append(leftLines, m.Theme.PanelTitle.Render(m.tr("ui.markets.equities")))
	maxRows := innerH - 1
	for i, eq := range mkts.Equities {
		if i >= maxRows {
			break
		}
		prefix := "  "
		if i == m.MarketCursor {
			prefix = "> "
		}
		spark := RenderSparkline(eq.History, 10, m.Theme.ASCII)
		deltaStr := FormatDeltaPct(eq.DeltaPct)
		priceStr := sim.FormatCompactMoney(eq.Price, eq.Symbol)
		ownStr := ""
		if eq.OwnedMillis > 0 {
			if eq.OwnedMillis%1000 == 0 {
				ownStr = fmt.Sprintf(" [%d]", eq.OwnedMillis/1000)
			} else {
				ownStr = fmt.Sprintf(" [%.1f]", float64(eq.OwnedMillis)/1000.0)
			}
		}
		nameCol := FitWidth(fmt.Sprintf("%s%s %s", prefix, eq.CountryISO3, eq.Name), maxInt(leftInner-36, 16))
		row := fmt.Sprintf("%s %8s %s %6s%s", nameCol, priceStr, spark, deltaStr, ownStr)
		row = FitWidth(row, leftInner)
		if i == m.MarketCursor {
			leftLines = append(leftLines, m.Theme.Selected.Render(row))
		} else if eq.DeltaPct > 0.05 {
			leftLines = append(leftLines, m.Theme.Value.Render(row))
		} else {
			leftLines = append(leftLines, m.Theme.Muted.Render(row))
		}
	}

	// Right panel: Sovereign Bonds + Active Debt contracts.
	var rightLines []string
	rightLines = append(rightLines, m.Theme.PanelTitle.Render(m.tr("ui.markets.bonds")))
	for i, b := range mkts.Bonds {
		if len(rightLines) >= innerH {
			break
		}
		mark := "  "
		if i == m.BondCursor {
			mark = "• "
		}
		held := sim.FormatCompactMoney(b.OwnedPrincipal, b.Symbol)
		line := fmt.Sprintf("%s%s %4.1f%%  %s", mark, b.ISO3, b.PolicyRate*100.0, held)
		rightLines = append(rightLines, m.Theme.Value.Render(FitWidth(line, rightInner)))
	}
	rightLines = append(rightLines, "", m.Theme.PanelTitle.Render(m.tr("hud.debt")))
	if len(mkts.Debts) == 0 {
		msg := "No active debt contracts."
		if m.Lang == "ru" {
			msg = "Нет активных долгов."
		}
		rightLines = append(rightLines, m.Theme.Muted.Render(FitWidth(msg, rightInner)))
	} else {
		for _, d := range mkts.Debts {
			if len(rightLines) >= innerH {
				break
			}
			line := fmt.Sprintf("%s: %s/m (arr %s)", d.Kind, sim.FormatCompactMoney(d.MonthlyAmt, d.Symbol), sim.FormatCompactMoney(d.Arrears, d.Symbol))
			rightLines = append(rightLines, m.Theme.Warning.Render(FitWidth(line, rightInner)))
		}
	}

	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(leftLines, "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(rightLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

// RenderCareerTab renders Tab 3: Character Profile, Tax Residency, Career Roles, and Owned Items.
func (m *Model) RenderCareerTab(ch sim.CharacterView, width, bodyHeight int) string {
	hint := ClampLine(m.Theme.Muted.Render(m.tr("ui.career.hint")), width)
	panelH := bodyHeight - 1
	if panelH < 8 {
		panelH = 8
	}
	leftW := width * 46 / 100
	rightW := width - leftW - 1
	leftInner := leftW - 4
	rightInner := rightW - 4
	innerH := panelH - 2
	if innerH < 4 {
		innerH = 4
	}

	// Left panel: Stats + Current Job + Owned Items.
	var leftLines []string
	leftLines = append(leftLines, m.Theme.PanelTitle.Render(m.tr("ui.career.profile")))
	leftLines = append(leftLines,
		m.Theme.Value.Render(FitWidth(fmt.Sprintf("Edu: %.0f  ·  Rep: %.0f  ·  Credit: %.0f", ch.Education, ch.Reputation, ch.CreditScore), leftInner)),
		m.Theme.Value.Render(FitWidth(fmt.Sprintf("Lifestyle: %s", ch.LifestyleText), leftInner)),
		m.Theme.Muted.Render(FitWidth(fmt.Sprintf("Tax Residency: %s (%dm stay)", ch.TaxResidencyCountry, ch.ResidencyMonths), leftInner)),
		"",
	)
	if ch.Employed {
		leftLines = append(leftLines,
			m.Theme.Positive.Render(FitWidth(fmt.Sprintf("%s (%s)", ch.RoleName, ch.RemoteTierText), leftInner)),
			m.Theme.Value.Render(FitWidth(fmt.Sprintf("%s · %s/mo · %dm", ch.EmployerName, ch.SalaryText, ch.TenureMonths), leftInner)),
		)
	} else {
		leftLines = append(leftLines, m.Theme.Warning.Render(FitWidth(m.tr("ui.career.unemployed"), leftInner)))
	}

	leftLines = append(leftLines, "", m.Theme.PanelTitle.Render(m.tr("ui.career.items")))
	if len(ch.OwnedItems) == 0 {
		msg := "None owned. Press [B] to preview Used Laptop."
		if m.Lang == "ru" {
			msg = "Нет предметов. Нажмите [B/И] для покупки ноутбука."
		}
		leftLines = append(leftLines, m.Theme.Muted.Render(FitWidth(msg, leftInner)))
	} else {
		for _, it := range ch.OwnedItems {
			if len(leftLines) >= innerH {
				break
			}
			leftLines = append(leftLines, m.Theme.Value.Render(FitWidth("• "+it.Name+" ("+it.PriceText+")", leftInner)))
		}
	}

	// Right panel: Career Roles list.
	var rightLines []string
	rightLines = append(rightLines, m.Theme.PanelTitle.Render(m.tr("ui.career.jobs")))
	for i, role := range ch.Careers {
		if len(rightLines) >= innerH {
			break
		}
		prefix := "  "
		if i == m.CareerCursor {
			prefix = "> "
		}
		line := fmt.Sprintf("%s%s · %s · Edu>=%.0f · BW %d · %.2fx",
			prefix, role.Name, role.RemoteText, role.MinEducation, role.BandwidthCost, role.WageMult)
		line = FitWidth(line, rightInner)
		if i == m.CareerCursor {
			rightLines = append(rightLines, m.Theme.Selected.Render(line))
		} else {
			rightLines = append(rightLines, m.Theme.Value.Render(line))
		}
	}

	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(leftLines, "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(rightLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

// RenderWorldTab renders Tab 4: Global Macro Economies, Cities Relocation, and Branching Timelines.
func (m *Model) RenderWorldTab(world sim.WorldView, width, bodyHeight int) string {
	hint := ClampLine(m.Theme.Muted.Render(m.tr("ui.world.hint")), width)
	panelH := bodyHeight - 1
	if panelH < 8 {
		panelH = 8
	}
	leftW := width * 54 / 100
	rightW := width - leftW - 1
	leftInner := leftW - 4
	rightInner := rightW - 4
	innerH := panelH - 2
	if innerH < 4 {
		innerH = 4
	}

	// Left panel: 6 Economies Macro Table + Branching Timelines tree.
	var leftLines []string
	leftLines = append(leftLines, m.Theme.PanelTitle.Render(m.tr("ui.world.macro")))
	hdr := FitWidth("ISO  GDP    CPI   Rate  Unemp   FX/USD", leftInner)
	leftLines = append(leftLines, m.Theme.Muted.Render(hdr))
	for _, c := range world.Countries {
		if len(leftLines) >= innerH-5 {
			break
		}
		row := fmt.Sprintf("%-3s %+5.1f%% %5.1f%% %5.1f%% %5.1f%% %8.2f",
			c.ISO3, c.GDPGrowth*100, c.Inflation*100, c.PolicyRate*100, c.Unemployment*100, c.FXRate)
		leftLines = append(leftLines, m.Theme.Value.Render(FitWidth(row, leftInner)))
	}

	leftLines = append(leftLines, "", m.Theme.PanelTitle.Render(m.tr("ui.world.timelines")))
	for _, tl := range m.Timelines {
		if len(leftLines) >= innerH {
			break
		}
		mark := "  "
		style := m.Theme.Muted
		if tl.ID == m.ActiveTimelineID {
			mark = "● "
			if m.Theme.ASCII {
				mark = "* "
			}
			style = m.Theme.Badge
		}
		parent := "root"
		if tl.ParentID != "" {
			parent = fmt.Sprintf("fork@t%d", tl.ForkTick)
		}
		line := fmt.Sprintf("%s%s (%s · t=%d)", mark, tl.Name, parent, tl.HeadTick)
		leftLines = append(leftLines, style.Render(FitWidth(line, leftInner)))
	}

	// Right panel: 8 Cities list (selectable for [R] Relocate).
	var rightLines []string
	rightLines = append(rightLines, m.Theme.PanelTitle.Render(m.tr("ui.world.cities")))
	for i, ci := range world.Cities {
		if len(rightLines) >= innerH {
			break
		}
		prefix := "  "
		if i == m.CityCursor {
			prefix = "> "
		}
		here := ""
		if ci.IsCurrent {
			here = " [HERE]"
			if m.Lang == "ru" {
				here = " [ТУТ]"
			}
		}
		line := fmt.Sprintf("%s%s (%s) · %s/m · COL %.2fx%s",
			prefix, ci.Name, ci.CountryISO3, sim.FormatCompactMoney(ci.MedianWage, ci.Symbol), ci.COLMult, here)
		line = FitWidth(line, rightInner)
		if i == m.CityCursor {
			rightLines = append(rightLines, m.Theme.Selected.Render(line))
		} else {
			rightLines = append(rightLines, m.Theme.Value.Render(line))
		}
	}

	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(leftLines, "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(rightLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}
