package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"worldline/internal/kernel"
	"worldline/internal/sim"
)

// RenderBusinessTab renders Tab 4: Owned Ventures, 4 Operating Levers, Rival Reactions, and Sector Launch catalog.
func (m *Model) RenderBusinessTab(bizList []sim.BusinessRow, width, bodyHeight int, compact bool) string {
	hint := ClampLine(m.Theme.Muted.Render(m.tr("ui.business.hint")), width)
	panelH := bodyHeight - 1
	if panelH < 8 {
		panelH = 8
	}

	sectors := m.Engine.Bundle.SectorList()
	buildOwnedLines := func(innerW, maxLines int) []string {
		lines := []string{m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.business.owned"), innerW))}
		if len(bizList) == 0 {
			lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.business.empty"), innerW)))
			return lines
		}
		for i, bz := range bizList {
			if len(lines) >= maxLines {
				break
			}
			prefix := "  "
			if i == m.BizCursor {
				prefix = "> "
			}
			gmBadge := ""
			if bz.HasGM {
				gmBadge = " [GM]"
			}
			perMo := "/m"
			if m.Lang == "ru" {
				perMo = "/м"
			}
			row := fmt.Sprintf("%s%s · %s%s · %.1f%% · HC %d%s",
				prefix, bz.Name, sim.FormatCompactMoney(bz.MonthlyRevenue, bz.Symbol), perMo, bz.MarketShare*100, bz.Headcount, gmBadge)
			row = FitWidth(row, innerW)
			if i == m.BizCursor {
				lines = append(lines, m.Theme.Selected.Render(row))
			} else {
				lines = append(lines, m.Theme.Value.Render(row))
			}
			if len(lines) < maxLines {
				sub := fmt.Sprintf("    Px %+.0f%% · Mkt %.0f%% · Reinv %.0f%% · Debt %s",
					bz.PricingLever*100, bz.MarketingLever*100, bz.ReinvestLever*100, sim.FormatCompactMoney(bz.DebtPrincipal, bz.Symbol))
				if m.Lang == "ru" {
					sub = fmt.Sprintf("    Цена %+.0f%% · Марк %.0f%% · Реинв %.0f%% · Долг %s",
						bz.PricingLever*100, bz.MarketingLever*100, bz.ReinvestLever*100, sim.FormatCompactMoney(bz.DebtPrincipal, bz.Symbol))
				}
				lines = append(lines, m.Theme.Muted.Render(FitWidth(sub, innerW)))
			}
			if bz.RivalReaction != "" && len(lines) < maxLines {
				lbl := "    ! Rival: " + bz.RivalReactionText
				if m.Lang == "ru" {
					lbl = "    ! Конкурент: " + bz.RivalReactionText
				}
				lines = append(lines, m.Theme.Warning.Render(FitWidth(lbl, innerW)))
			}
		}
		return lines
	}

	buildLaunchLines := func(innerW, maxLines int) []string {
		lines := []string{m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.business.launch"), innerW))}
		for i, sec := range sectors {
			if len(lines) >= maxLines {
				break
			}
			prefix := "  "
			if i == m.BizSectorCursor {
				prefix = "> "
			}
			name := m.Engine.RenderTextRef(m.Lang, kernel.NewTextRef(sec.NameKey, nil))
			row := fmt.Sprintf("%s%s (%s) · Vol %.1f%%", prefix, name, sec.ID, sec.Volatility*100)
			row = FitWidth(row, innerW)
			if i == m.BizSectorCursor {
				lines = append(lines, m.Theme.Selected.Render(row))
			} else {
				lines = append(lines, m.Theme.Value.Render(row))
			}
		}
		return lines
	}

	if compact {
		topH := maxInt(panelH*58/100, 5)
		botH := maxInt(panelH-topH, 5)
		innerW := maxInt(width-4, 20)
		topBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(topH-2, 3)).Render(strings.Join(buildOwnedLines(innerW, maxInt(topH-2, 3)), "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(botH-2, 3)).Render(strings.Join(buildLaunchLines(innerW, maxInt(botH-2, 3)), "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 60 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(buildOwnedLines(leftW-4, innerH), "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(buildLaunchLines(rightW-4, innerH), "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

// RenderSocialTab renders Tab 5: Asymmetric Social Contacts, Family, and 3 Branching Timelines Peers.
func (m *Model) RenderSocialTab(soc sim.SocialView, width, bodyHeight int, compact bool) string {
	hint := ClampLine(m.Theme.Muted.Render(m.tr("ui.social.hint")), width)
	panelH := bodyHeight - 1
	if panelH < 8 {
		panelH = 8
	}

	totalContacts := len(soc.Contacts)
	buildContactLines := func(innerW, maxLines int) []string {
		lines := []string{m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.social.contacts"), innerW))}
		if len(soc.Contacts) == 0 {
			lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.social.empty"), innerW)))
			return lines
		}
		for i, c := range soc.Contacts {
			if len(lines) >= maxLines {
				break
			}
			prefix := "  "
			if i == m.SocialCursor {
				prefix = "> "
			}
			status := ""
			if !c.Alive {
				status = " [†]"
			}
			row := fmt.Sprintf("%s[%s] %s · %s · T:%.0f · %s%s",
				prefix, c.Relation, c.Name, c.CityName, c.Strength, sim.FormatCompactMoney(c.NetWorthUSD, "$"), status)
			row = FitWidth(row, innerW)
			if i == m.SocialCursor {
				lines = append(lines, m.Theme.Selected.Render(row))
			} else if !c.Alive {
				lines = append(lines, m.Theme.Muted.Render(row))
			} else {
				lines = append(lines, m.Theme.Value.Render(row))
			}
		}
		return lines
	}

	buildPeerLines := func(innerW, maxLines int) []string {
		lines := []string{m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.social.peers"), innerW))}
		for j, p := range soc.Peers {
			if len(lines) >= maxLines {
				break
			}
			unifiedIdx := totalContacts + j
			prefix := "  "
			if unifiedIdx == m.SocialCursor {
				prefix = "> "
			}
			ageUnit := "y"
			if m.Lang == "ru" {
				ageUnit = "л"
			}
			row := fmt.Sprintf("%s%s (%d%s) · %s · %s",
				prefix, p.Name, p.AgeYears, ageUnit, p.CityName, sim.FormatCompactMoney(p.NetWorthUSD, "$"))
			row = FitWidth(row, innerW)
			if unifiedIdx == m.SocialCursor {
				lines = append(lines, m.Theme.Selected.Render(row))
			} else {
				lines = append(lines, m.Theme.Value.Render(row))
			}
			if len(p.Traits) > 0 && len(lines) < maxLines {
				lines = append(lines, m.Theme.Muted.Render(FitWidth("    "+strings.Join(p.Traits, ", "), innerW)))
			}
		}
		return lines
	}

	if compact {
		topH := maxInt(panelH*52/100, 5)
		botH := maxInt(panelH-topH, 5)
		innerW := maxInt(width-4, 20)
		topBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(topH-2, 3)).Render(strings.Join(buildContactLines(innerW, maxInt(topH-2, 3)), "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(botH-2, 3)).Render(strings.Join(buildPeerLines(innerW, maxInt(botH-2, 3)), "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 54 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(buildContactLines(leftW-4, innerH), "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(buildPeerLines(rightW-4, innerH), "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}
