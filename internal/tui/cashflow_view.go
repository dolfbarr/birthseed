package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/sim"
)

func (m *Model) handleCashflowKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "h":
		m.OpenHousingModal()
		return m, nil
	case "c":
		m.OpenCreditModal()
		return m, nil
	case "m":
		m.OpenMortgageModal()
		return m, nil
	case "p":
		m.OpenPlansModal()
		return m, nil
	case "r":
		m.OpenRetirementModal()
		return m, nil
	case "f":
		m.OpenTaxFIRESimModal()
		return m, nil
	case "o":
		m.OpenFamilyOfficeModal()
		return m, nil
	case "a":
		cf := m.queryCashflowForHorizon(m.CashflowPeriodMode)
		horizons := []string{"monthly", "annual", "ytd", "5y", "birth"}
		if cf.IsHeir {
			horizons = append(horizons, "inheritance")
		}
		cur := m.CashflowPeriodMode
		switch cur {
		case "", "month":
			cur = "monthly"
		case "year":
			cur = "annual"
		}
		m.CashflowPeriodMode = cycleOptionIndex(horizons, cur, 1)
		return m, nil
	case "up":
		m.setPaneOffset("cashflow_in", maxInt(m.paneOffset("cashflow_in")-1, 0))
		m.setPaneOffset("cashflow_out", maxInt(m.paneOffset("cashflow_out")-1, 0))
		return m, nil
	case "down":
		m.setPaneOffset("cashflow_in", m.paneOffset("cashflow_in")+1)
		m.setPaneOffset("cashflow_out", m.paneOffset("cashflow_out")+1)
		return m, nil
	}
	return m, nil
}

// RenderCashflowTab renders the itemized monthly cashflow ledger & FI KPI dashboard inside Career & Money.
func (m *Model) RenderCashflowTab(cf sim.CashflowBreakdownView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	const topY = 4

	hBtn := pickLang(ru, "[H: Housing]", "[H: Жильё]")
	cBtn := pickLang(ru, "[C: Credit & Loans]", "[C: Кредиты и долг]")
	mBtn := pickLang(ru, "[M: Buy Property]", "[M: Недвижимость]")
	pBtn := m.tr("ui.items.plans_btn")
	rBtn := "[" + m.tr("ui.cashflow.pension_btn") + "]"
	fBtn := pickLang(ru, "[F: Tax & FIRE]", "[F: Налоги/FI]")
	sep := "  "
	if compact {
		hBtn = pickLang(ru, "[H:Housing]", "[H:Жильё]")
		cBtn = pickLang(ru, "[C:Credit]", "[C:Кредиты]")
		mBtn = pickLang(ru, "[M:Property]", "[M:Ипотека]")
		pBtn = pickLang(ru, "[P:Plans]", "[P:Полисы]")
		rBtn = pickLang(ru, "[R:Pen]", "[R:Пен]")
		fBtn = pickLang(ru, "[F:FI]", "[F:FI]")
		sep = " "
	} else {
		totalW := ansi.StringWidth(hBtn) + ansi.StringWidth(cBtn) + ansi.StringWidth(mBtn) + ansi.StringWidth(pBtn) + ansi.StringWidth(rBtn) + ansi.StringWidth(fBtn) + 10
		if totalW > width {
			sep = " "
			if ansi.StringWidth(hBtn)+ansi.StringWidth(cBtn)+ansi.StringWidth(mBtn)+ansi.StringWidth(pBtn)+ansi.StringWidth(rBtn)+ansi.StringWidth(fBtn)+5 > width {
				pBtn = pickLang(ru, "[P:Plans]", "[P:Полисы]")
				fBtn = pickLang(ru, "[F:FI]", "[F:FI]")
			}
		}
	}
	sepW := ansi.StringWidth(sep)
	var barParts []string
	ax := 0
	addBar := func(lbl string, st lipgloss.Style, fn func(*Model) tea.Cmd) {
		barParts = append(barParts, st.Render(lbl))
		bw := ansi.StringWidth(lbl)
		if fn != nil && ax < width {
			m.addHit(ax, topY, minInt(ax+bw-1, width-1), topY, fn)
		}
		ax += bw + sepW
	}
	addBar(hBtn, m.Theme.Badge, func(mod *Model) tea.Cmd { mod.OpenHousingModal(); return nil })
	addBar(cBtn, m.Theme.Badge, func(mod *Model) tea.Cmd { mod.OpenCreditModal(); return nil })
	addBar(mBtn, m.Theme.Positive, func(mod *Model) tea.Cmd { mod.OpenMortgageModal(); return nil })
	addBar(pBtn, m.Theme.Badge, func(mod *Model) tea.Cmd { mod.OpenPlansModal(); return nil })
	addBar(rBtn, m.Theme.Badge, func(mod *Model) tea.Cmd { mod.OpenRetirementModal(); return nil })
	addBar(fBtn, m.Theme.Positive, func(mod *Model) tea.Cmd { mod.OpenTaxFIRESimModal(); return nil })
	periodBtn := m.tr("ui.cashflow.toggle_period")
	if !compact && ax+ansi.StringWidth(periodBtn) <= width {
		addBar(periodBtn, m.Theme.Badge, func(mod *Model) tea.Cmd {
			_, _ = mod.handleCashflowKey("a")
			return nil
		})
	}
	hint := ClampLine(strings.Join(barParts, sep), width)

	// KPI strip line.
	runwayTxt := pickLang(ru, "Unlimited", "Безлим.")
	if cf.CashRunwayMonths >= 0 {
		runwayTxt = fmt.Sprintf(pickLang(ru, "%d mo", "%d мес."), cf.CashRunwayMonths)
	}
	surplusSign := "+"
	surplusCue := ""
	surplusStyle := m.Theme.Positive
	if cf.NetMonthlySurplus < 0 {
		surplusSign = ""
		surplusCue = "!"
		surplusStyle = m.Theme.Negative
	} else if cf.NetMonthlySurplus == 0 {
		surplusSign = ""
		surplusCue = "~"
		surplusStyle = m.Theme.Warning
	}
	savCue := ""
	savStyle := m.Theme.Positive
	if cf.SavingsRatePct < 0 {
		savCue = "!"
		savStyle = m.Theme.Negative
	} else if cf.SavingsRatePct < 10 {
		savCue = "~"
		savStyle = m.Theme.Warning
	}
	passCue := ""
	passStyle := m.Theme.Muted
	if cf.PassiveCoveragePct >= 100 {
		passCue = "*"
		passStyle = m.Theme.Positive
	} else if cf.PassiveCoveragePct >= 25 {
		passStyle = m.Theme.Badge
	}
	dtiCue := ""
	dtiStyle := m.Theme.Positive
	if cf.DTIPct > 40 {
		dtiCue = "!"
		dtiStyle = m.Theme.Negative
	} else if cf.DTIPct > 20 {
		dtiCue = "~"
		dtiStyle = m.Theme.Warning
	}
	runCue := ""
	runStyle := m.Theme.Positive
	if cf.CashRunwayMonths >= 0 && cf.CashRunwayMonths < 2 {
		runCue = "!"
		runStyle = m.Theme.Negative
	} else if cf.CashRunwayMonths >= 0 && cf.CashRunwayMonths < 6 {
		runCue = "~"
		runStyle = m.Theme.Warning
	}
	sepDot := m.Theme.Muted.Render(" · ")
	var netSeg, savSeg, passSeg, dtiSeg, runSeg string
	// Period scaling for all 6 canonical horizons (1M/YTD/1Y/5Y/Birth/Inheritance, UP-22/UP-23).
	horizon := normalizeCashflowHorizon(m.CashflowPeriodMode)
	displayNet := cf.NetMonthlySurplus
	periodLbl := pickLang(ru, "1M Net", "Итог 1М")
	switch horizon {
	case "ytd":
		periodLbl = pickLang(ru, "YTD Net", "Итог YTD")
	case "year":
		periodLbl = pickLang(ru, "1Y Net", "Итог 1Г")
	case "5y":
		periodLbl = pickLang(ru, "5Y Net", "Итог 5Л")
	case "birth":
		periodLbl = pickLang(ru, "Since Birth", "С рождения")
	case "inheritance":
		periodLbl = pickLang(ru, "Since Heir", "С наследства")
	}
	showDebtKPI := cf.HasDebt || cf.TotalDebtService > 0 || len(cf.DebtService) > 0
	if compact {
		netSeg = m.Theme.Label.Render(pickLang(ru, "Net:", "Итог:")) + surplusStyle.Render(fmt.Sprintf("%s%s%s", surplusSign, m.formatMoney(displayNet, cf.Currency), surplusCue))
		savSeg = m.Theme.Label.Render(pickLang(ru, "Sav:", "Сбер.:")) + savStyle.Render(fmt.Sprintf("%.0f%%%s", cf.SavingsRatePct, savCue))
		passSeg = m.Theme.Label.Render(pickLang(ru, "Pass:", "Пасс.:")) + passStyle.Render(fmt.Sprintf("%.0f%%%s", cf.PassiveCoveragePct, passCue))
		if showDebtKPI {
			dtiSeg = sepDot + m.Theme.Label.Render("DTI:") + dtiStyle.Render(fmt.Sprintf("%.0f%%%s", cf.DTIPct, dtiCue))
		}
		runSeg = m.Theme.Label.Render(pickLang(ru, "Run:", "Запас:")) + runStyle.Render(fmt.Sprintf("%s%s", runwayTxt, runCue))
	} else {
		netSeg = m.Theme.Label.Render(periodLbl+": ") + surplusStyle.Render(fmt.Sprintf("%s%s%s", surplusSign, m.formatMoney(displayNet, cf.Currency), surplusCue))
		savSeg = m.Theme.Label.Render(pickLang(ru, "Savings: ", "Сбережения: ")) + savStyle.Render(fmt.Sprintf("%.0f%%%s", cf.SavingsRatePct, savCue))
		passSeg = m.Theme.Label.Render(pickLang(ru, "Passive Cov.: ", "Пассив.: ")) + passStyle.Render(fmt.Sprintf("%.0f%%%s", cf.PassiveCoveragePct, passCue))
		if showDebtKPI {
			dtiSeg = sepDot + m.Theme.Label.Render(pickLang(ru, "Debt: ", "Долг: ")) + dtiStyle.Render(fmt.Sprintf("%s (%.0f%%%s)", m.formatMoney(cf.TotalDebtLocal, cf.Currency), cf.DTIPct, dtiCue))
		}
		runSeg = m.Theme.Label.Render(pickLang(ru, "Runway: ", "Запас: ")) + runStyle.Render(fmt.Sprintf("%s%s", runwayTxt, runCue))
		if cf.BankingTier != "" {
			tierKey := "ui.banking_tier." + cf.BankingTier
			runSeg += sepDot + m.Theme.Badge.Render(m.tr("ui.banking_tier.label")+": "+m.tr(tierKey))
		}
	}
	kpiLine := m.Theme.PaintChromeLine(ClampLine(netSeg+sepDot+savSeg+sepDot+passSeg+dtiSeg+sepDot+runSeg, width), width)

	panelH := maxInt(bodyHeight-2, 6)
	buildInflowPane := func(innerW, innerH int) ([]string, int) {
		inAmt := fmt.Sprintf(" (+%s)", m.formatMoney(cf.TotalGrossInflow, cf.Currency))
		titleCap := maxInt(innerW-ansi.StringWidth(inAmt), 8)
		titleLine := ClampLine(
			m.Theme.PanelTitle.Render(TruncateTail(pickLang(ru, "Monthly Inflows", "Доходы в месяц"), titleCap, m.Theme.ASCII))+
				m.Theme.Positive.Render(inAmt),
			innerW,
		)
		bodyH := maxInt(innerH-1, 1)
		buildBody := func(w int) []string {
			var b []string
			if len(cf.ActiveIncome) == 0 && len(cf.PassiveIncome) == 0 {
				b = append(b, WrapStyledLines(pickLang(ru, "No active or passive income streams yet.", "Постоянных источников дохода пока нет."), w, m.Theme.Muted)...)
				return b
			}
			b = append(b, m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Active Income", "Активный доход"), w, m.Theme.ASCII)))
			if len(cf.ActiveIncome) == 0 {
				b = append(b, m.Theme.Muted.Render(FitWidth(pickLang(ru, "  None", "  Нет"), w)))
			}
			for _, ln := range cf.ActiveIncome {
				row := joinLeftRightOpt("  "+ln.Label, "+"+m.formatMoney(ln.AmountLocal, cf.Currency), w, m.Theme.ASCII)
				b = append(b, m.Theme.Value.Render(FitWidth(row, w)))
			}
			b = append(b, "", m.Theme.RuleLine(w))
			b = append(b, m.Theme.SectionHeader.Render(TruncateTail(
				fmt.Sprintf("%s (%s)", pickLang(ru, "Passive Income", "Пассивный доход"), m.formatMoney(cf.TotalPassiveInflow, cf.Currency)),
				w, m.Theme.ASCII)))
			if len(cf.PassiveIncome) == 0 {
				b = append(b, m.Theme.Muted.Render(FitWidth(pickLang(ru, "  None yet", "  Пока нет"), w)))
			}
			for _, ln := range cf.PassiveIncome {
				row := joinLeftRightOpt("  "+ln.Label, "+"+m.formatMoney(ln.AmountLocal, cf.Currency), w, m.Theme.ASCII)
				b = append(b, m.Theme.Positive.Render(FitWidth(row, w)))
			}
			return b
		}
		body := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body = buildBody(innerW - 1)
		}
		rendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "cashflow_in",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Offset:   m.paneOffset("cashflow_in"),
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("cashflow_in", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), maxOff
	}

	buildOutflowPane := func(innerW, innerH int) ([]string, int) {
		outAmt := fmt.Sprintf(" (-%s)", m.formatMoney(cf.TotalOutflow, cf.Currency))
		titleCap := maxInt(innerW-ansi.StringWidth(outAmt), 8)
		titleLine := ClampLine(
			m.Theme.PanelTitle.Render(TruncateTail(pickLang(ru, "Monthly Outflows", "Расходы в месяц"), titleCap, m.Theme.ASCII))+
				m.Theme.Negative.Render(outAmt),
			innerW,
		)
		bodyH := maxInt(innerH-1, 1)
		buildBody := func(w int) []string {
			var b []string
			appendGroup := func(hdr string, items []sim.CashflowLine, st lipgloss.Style) {
				if len(items) == 0 {
					return
				}
				if len(b) > 0 {
					b = append(b, m.Theme.RuleLine(w))
				}
				b = append(b, m.Theme.SectionHeader.Render(TruncateTail(hdr, w, m.Theme.ASCII)))
				for _, ln := range items {
					amtTxt := "-" + m.formatMoney(ln.AmountLocal, cf.Currency)
					rowStyle := st
					if ln.Category == "info" {
						amtTxt = "+" + m.formatMoney(ln.AmountLocal, cf.Currency)
						rowStyle = m.Theme.Positive
					}
					row := joinLeftRightOpt("  "+ln.Label, amtTxt, w, m.Theme.ASCII)
					b = append(b, rowStyle.Render(FitWidth(row, w)))
				}
				b = append(b, "")
			}
			appendGroup(pickLang(ru, "Taxes & Statutory", "Налоги и взносы"), cf.TaxAndStatutory, m.Theme.Warning)
			if len(cf.HousingLines) > 0 || len(cf.LivingLines) > 0 {
				livingHdr := cf.HousingAndLivingLabel
				if livingHdr == "" {
					livingHdr = pickLang(ru, "Living & Housing", "Быт и жильё")
				}
				if len(b) > 0 {
					b = append(b, m.Theme.RuleLine(w))
				}
				b = append(b, m.Theme.SectionHeader.Render(TruncateTail(livingHdr, w, m.Theme.ASCII)))
				if len(cf.HousingLines) > 0 {
					b = append(b, m.Theme.Label.Render(TruncateTail("  "+pickLang(ru, "Rent / Housing", "Аренда / жильё"), w, m.Theme.ASCII)))
					for _, ln := range cf.HousingLines {
						row := joinLeftRightOpt("    "+ln.Label, "-"+m.formatMoney(ln.AmountLocal, cf.Currency), w, m.Theme.ASCII)
						b = append(b, m.Theme.Value.Render(FitWidth(row, w)))
					}
				}
				if len(cf.LivingLines) > 0 {
					b = append(b, m.Theme.Label.Render(TruncateTail("  "+pickLang(ru, "Daily Living", "Питание и быт"), w, m.Theme.ASCII)))
					for _, ln := range cf.LivingLines {
						amtTxt := "-" + m.formatMoney(ln.AmountLocal, cf.Currency)
						rowStyle := m.Theme.Value
						if ln.Category == "info" {
							amtTxt = "+" + m.formatMoney(ln.AmountLocal, cf.Currency)
							rowStyle = m.Theme.Positive
						}
						row := joinLeftRightOpt("    "+ln.Label, amtTxt, w, m.Theme.ASCII)
						b = append(b, rowStyle.Render(FitWidth(row, w)))
					}
				}
				b = append(b, "")
			} else {
				livingHdr := cf.HousingAndLivingLabel
				if livingHdr == "" {
					livingHdr = pickLang(ru, "Living & Housing", "Быт и жильё")
				}
				appendGroup(livingHdr, cf.HousingAndLiving, m.Theme.Value)
			}
			if cf.HasDebt || cf.TotalDebtService > 0 || len(cf.DebtService) > 0 {
				appendGroup(
					fmt.Sprintf("%s (%s)", pickLang(ru, "Debt Service", "Обслуживание долга"), m.formatMoney(cf.TotalDebtService, cf.Currency)),
					cf.DebtService, m.Theme.Negative,
				)
			}
			if len(b) == 0 {
				b = append(b, WrapStyledLines(pickLang(ru, "No monthly outflows recorded.", "Ежемесячные расходы отсутствуют."), w, m.Theme.Muted)...)
			}
			return b
		}
		body := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body = buildBody(innerW - 1)
		}
		rendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "cashflow_out",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Offset:   m.paneOffset("cashflow_out"),
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("cashflow_out", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), maxOff
	}

	if compact {
		topH := maxInt(panelH*44/100, 4)
		botH := maxInt(panelH-topH, 4)
		innerW := maxInt(width-4, 20)
		inH := maxInt(topH-2, 2)
		outH := maxInt(botH-2, 2)
		inLines, inMaxOff := buildInflowPane(innerW, inH)
		outLines, outMaxOff := buildOutflowPane(innerW, outH)
		m.registerPaneRect("cashflow_in", 2, topY+4, width-3, topY+2+inH, inMaxOff)
		m.registerPaneRect("cashflow_out", 2, topY+2+topH+2, width-3, topY+2+topH+outH, outMaxOff)
		topBox := m.Theme.RenderPanel(width-2, inH, strings.Join(inLines, "\n"))
		botBox := m.Theme.RenderPanel(width-2, outH, strings.Join(outLines, "\n"))
		return hint + "\n" + kpiLine + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 46 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	inLines, inMaxOff := buildInflowPane(leftW-4, innerH)
	outLines, outMaxOff := buildOutflowPane(rightW-4, innerH)
	m.registerPaneRect("cashflow_in", 2, topY+4, leftW-3, topY+2+innerH, inMaxOff)
	m.registerPaneRect("cashflow_out", leftW+3, topY+4, width-3, topY+2+innerH, outMaxOff)
	leftBox := m.Theme.RenderPanel(leftW-2, innerH, strings.Join(inLines, "\n"))
	rightBox := m.Theme.RenderPanel(rightW-2, innerH, strings.Join(outLines, "\n"))
	return hint + "\n" + kpiLine + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}
