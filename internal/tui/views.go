package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"worldline/internal/sim"
)

// RenderMarketsTab renders Tab 2: Sector Equities with 8-level sparklines, Sovereign Bonds, and Active Debt.
func (m *Model) RenderMarketsTab(mkts sim.MarketsView, width, bodyHeight int, compact bool) string {
	hint := ClampLine(m.Theme.Muted.Render(m.tr("ui.markets.hint")), width)
	panelH := bodyHeight - 1
	if panelH < 8 {
		panelH = 8
	}

	buildEquities := func(innerW, innerH int) []string {
		var leftLines []string
		leftLines = append(leftLines, m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.markets.equities"), innerW)))
		maxRows := innerH - 1
		sparkW := 10
		if innerW < 58 {
			sparkW = 8
		}
		for i, eq := range mkts.Equities {
			if i >= maxRows {
				break
			}
			prefix := "  "
			if i == m.MarketCursor {
				prefix = "> "
			}
			spark := RenderSparkline(eq.History, sparkW, m.Theme.ASCII)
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
			nameCol := FitWidth(fmt.Sprintf("%s%s %s", prefix, eq.CountryISO3, eq.Name), maxInt(innerW-26-sparkW, 14))
			row := fmt.Sprintf("%s %8s %s %6s%s", nameCol, priceStr, spark, deltaStr, ownStr)
			row = FitWidth(row, innerW)
			if i == m.MarketCursor {
				leftLines = append(leftLines, m.Theme.Selected.Render(row))
			} else if eq.DeltaPct > 0.05 {
				leftLines = append(leftLines, m.Theme.Value.Render(row))
			} else {
				leftLines = append(leftLines, m.Theme.Muted.Render(row))
			}
		}
		return leftLines
	}

	buildBonds := func(innerW, innerH int) []string {
		var rightLines []string
		rightLines = append(rightLines, m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.markets.bonds"), innerW)))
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
			rightLines = append(rightLines, m.Theme.Value.Render(FitWidth(line, innerW)))
		}
		if len(rightLines)+2 <= innerH {
			rightLines = append(rightLines, "", m.Theme.PanelTitle.Render(FitWidth(m.tr("hud.debt"), innerW)))
			if len(mkts.Debts) == 0 {
				msg := "No active debt contracts."
				if m.Lang == "ru" {
					msg = "Нет активных долгов."
				}
				rightLines = append(rightLines, m.Theme.Muted.Render(FitWidth(msg, innerW)))
			} else {
				for _, d := range mkts.Debts {
					if len(rightLines) >= innerH {
						break
					}
					line := fmt.Sprintf("%s: %s/m (arr %s)", d.Kind, sim.FormatCompactMoney(d.MonthlyAmt, d.Symbol), sim.FormatCompactMoney(d.Arrears, d.Symbol))
					rightLines = append(rightLines, m.Theme.Warning.Render(FitWidth(line, innerW)))
				}
			}
		}
		return rightLines
	}

	if compact {
		topH := maxInt(panelH*62/100, 6)
		botH := maxInt(panelH-topH, 5)
		innerW := maxInt(width-4, 20)
		topBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(topH-2, 4)).Render(strings.Join(buildEquities(innerW, maxInt(topH-2, 4)), "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(botH-2, 3)).Render(strings.Join(buildBonds(innerW, maxInt(botH-2, 3)), "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 64 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(buildEquities(leftW-4, innerH), "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(buildBonds(rightW-4, innerH), "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

// RenderCareerTab renders Tab 3: Character Profile, Tax Residency, Career Roles, and Owned Items.
func (m *Model) RenderCareerTab(ch sim.CharacterView, width, bodyHeight int, compact bool) string {
	hint := ClampLine(m.Theme.Muted.Render(m.tr("ui.career.hint")), width)
	panelH := bodyHeight - 1
	if panelH < 8 {
		panelH = 8
	}

	buildProfile := func(innerW, innerH int) []string {
		var leftLines []string
		leftLines = append(leftLines, m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.career.profile"), innerW)))
		leftLines = append(leftLines,
			m.Theme.Value.Render(FitWidth(fmt.Sprintf("Edu: %.0f  ·  Rep: %.0f  ·  Credit: %.0f", ch.Education, ch.Reputation, ch.CreditScore), innerW)),
			m.Theme.Value.Render(FitWidth(fmt.Sprintf("Lifestyle: %s · Tax: %s (%dm)", ch.LifestyleText, ch.TaxResidencyCountry, ch.ResidencyMonths), innerW)),
		)
		legalLine := fmt.Sprintf("Legal: %s (%.0f%%) · Offshore: %s · Bio: +%.0fy",
			ch.LegalStatusText, ch.ComplianceRisk, sim.FormatCompactMoney(ch.OffshoreBalanceUSD, "$"), ch.BioAgeOffsetYears)
		if m.Lang == "ru" {
			legalLine = fmt.Sprintf("Право: %s (%.0f%%) · Офшор: %s · Био: +%.0fл",
				ch.LegalStatusText, ch.ComplianceRisk, sim.FormatCompactMoney(ch.OffshoreBalanceUSD, "$"), ch.BioAgeOffsetYears)
		}
		legalStyle := m.Theme.Muted
		if ch.ComplianceRisk >= 35 || (ch.LegalStatus != "" && ch.LegalStatus != "clean") {
			legalStyle = m.Theme.Warning
		}
		leftLines = append(leftLines, legalStyle.Render(FitWidth(legalLine, innerW)))
		if ch.Employed {
			leftLines = append(leftLines,
				m.Theme.Positive.Render(FitWidth(fmt.Sprintf("%s (%s) · %s/mo", ch.RoleName, ch.RemoteTierText, ch.SalaryText), innerW)),
			)
		} else {
			leftLines = append(leftLines, m.Theme.Warning.Render(FitWidth(m.tr("ui.career.unemployed"), innerW)))
		}
		if len(leftLines)+2 <= innerH {
			leftLines = append(leftLines, "", m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.career.items"), innerW)))
			if len(ch.OwnedItems) == 0 {
				msg := "None owned. Press [B] to preview Used Laptop."
				if m.Lang == "ru" {
					msg = "Нет предметов. Нажмите [B/И] для покупки ноутбука."
				}
				leftLines = append(leftLines, m.Theme.Muted.Render(FitWidth(msg, innerW)))
			} else {
				for _, it := range ch.OwnedItems {
					if len(leftLines) >= innerH {
						break
					}
					leftLines = append(leftLines, m.Theme.Value.Render(FitWidth("• "+it.Name+" ("+it.PriceText+")", innerW)))
				}
			}
		}
		if len(leftLines) > innerH {
			leftLines = leftLines[:innerH]
		}
		return leftLines
	}

	buildJobs := func(innerW, innerH int) []string {
		var rightLines []string
		rightLines = append(rightLines, m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.career.jobs"), innerW)))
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
			line = FitWidth(line, innerW)
			if i == m.CareerCursor {
				rightLines = append(rightLines, m.Theme.Selected.Render(line))
			} else {
				rightLines = append(rightLines, m.Theme.Value.Render(line))
			}
		}
		return rightLines
	}

	if compact {
		topH := maxInt(panelH*46/100, 5)
		botH := maxInt(panelH-topH, 6)
		innerW := maxInt(width-4, 20)
		topBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(topH-2, 3)).Render(strings.Join(buildProfile(innerW, maxInt(topH-2, 3)), "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(botH-2, 4)).Render(strings.Join(buildJobs(innerW, maxInt(botH-2, 4)), "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 46 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(buildProfile(leftW-4, innerH), "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(buildJobs(rightW-4, innerH), "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

// RenderWorldTab renders Tab 6: Global Macro Economies, Cities Relocation, and Branching Timelines.
func (m *Model) RenderWorldTab(world sim.WorldView, width, bodyHeight int, compact bool) string {
	hint := ClampLine(m.Theme.Muted.Render(m.tr("ui.world.hint")), width)
	panelH := bodyHeight - 1
	if panelH < 8 {
		panelH = 8
	}

	buildMacro := func(innerW, innerH int) []string {
		var leftLines []string
		leftLines = append(leftLines, m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.world.macro"), innerW)))
		hdr := "ISO  GDP    CPI   Rate  Unemp   FX/USD"
		if innerW >= 54 {
			hdr = "ISO  GDP    CPI   Rate  Regime       CapC"
		}
		leftLines = append(leftLines, m.Theme.Muted.Render(FitWidth(hdr, innerW)))
		macroLimit := innerH - 7
		if compact {
			macroLimit = innerH
		}
		for _, c := range world.Countries {
			if len(leftLines) >= macroLimit {
				break
			}
			var row string
			if innerW >= 54 {
				col := FitWidth(c.CoalitionText, 12)
				if wCol := len([]rune(col)); wCol < 12 {
					col += strings.Repeat(" ", 12-wCol)
				}
				row = fmt.Sprintf("%-3s %+5.1f%% %5.1f%% %5.1f%% %s %3.0f%%",
					c.ISO3, c.GDPGrowth*100, c.Inflation*100, c.PolicyRate*100,
					col, c.CapitalControlRate*100)
			} else {
				row = fmt.Sprintf("%-3s %+5.1f%% %5.1f%% %5.1f%% %5.1f%% %8.2f",
					c.ISO3, c.GDPGrowth*100, c.Inflation*100, c.PolicyRate*100, c.Unemployment*100, c.FXRate)
			}
			leftLines = append(leftLines, m.Theme.Value.Render(FitWidth(row, innerW)))
		}
		waves, _ := m.Engine.QueryTechWaves(m.Lang)
		if len(waves) > 0 && len(leftLines)+3 <= innerH {
			leftLines = append(leftLines, "", m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.world.techwaves"), innerW)))
			shown := 0
			for _, tw := range waves {
				if tw.Phase == "dormant" || shown >= 2 || len(leftLines)+3 >= innerH {
					continue
				}
				wLine := fmt.Sprintf("• %s [%s %.0f%%] +%s", tw.Name, tw.PhaseText, tw.Maturity*100, tw.BoostSectorID)
				leftLines = append(leftLines, m.Theme.Positive.Render(FitWidth(wLine, innerW)))
				shown++
			}
		}
		if len(leftLines)+2 <= innerH {
			leftLines = append(leftLines, "", m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.world.timelines"), innerW)))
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
				leftLines = append(leftLines, style.Render(FitWidth(line, innerW)))
			}
		}
		return leftLines
	}

	buildCities := func(innerW, innerH int) []string {
		var rightLines []string
		sum := m.Engine.QuerySimLODSummary()
		cityTitle := m.tr("ui.world.cities")
		if sum.TotalCities > 0 {
			cityTitle = fmt.Sprintf("%s · [G] %d/%d", cityTitle, sum.ActiveCountries, sum.TotalCountries)
		}
		rightLines = append(rightLines, m.Theme.PanelTitle.Render(FitWidth(cityTitle, innerW)))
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
			line = FitWidth(line, innerW)
			if i == m.CityCursor {
				rightLines = append(rightLines, m.Theme.Selected.Render(line))
			} else {
				rightLines = append(rightLines, m.Theme.Value.Render(line))
			}
		}
		return rightLines
	}

	if compact {
		topH := maxInt(panelH*52/100, 5)
		botH := maxInt(panelH-topH, 5)
		innerW := maxInt(width-4, 20)
		topBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(topH-2, 3)).Render(strings.Join(buildMacro(innerW, maxInt(topH-2, 3)), "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(botH-2, 3)).Render(strings.Join(buildCities(innerW, maxInt(botH-2, 3)), "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 54 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(buildMacro(leftW-4, innerH), "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(buildCities(rightW-4, innerH), "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}
