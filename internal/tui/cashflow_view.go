package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/sim"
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
	sep := "  "
	if compact {
		hBtn = pickLang(ru, "[H:Housing]", "[H:Жильё]")
		cBtn = pickLang(ru, "[C:Credit]", "[C:Кредиты]")
		mBtn = pickLang(ru, "[M:Property]", "[M:Ипотека]")
		pBtn = pickLang(ru, "[P:Plans]", "[P:Полисы]")
		rBtn = pickLang(ru, "[R:Pen]", "[R:Пен]")
		sep = " "
	} else {
		totalW := ansi.StringWidth(hBtn) + ansi.StringWidth(cBtn) + ansi.StringWidth(mBtn) + ansi.StringWidth(pBtn) + ansi.StringWidth(rBtn) + 8
		if totalW > width {
			sep = " "
			if ansi.StringWidth(hBtn)+ansi.StringWidth(cBtn)+ansi.StringWidth(mBtn)+ansi.StringWidth(pBtn)+ansi.StringWidth(rBtn)+4 > width {
				pBtn = pickLang(ru, "[P:Plans]", "[P:Полисы]")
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
	if compact {
		netSeg = surplusStyle.Render(fmt.Sprintf("%s:%s%s%s", pickLang(ru, "Net", "Итог"), surplusSign, m.formatMoney(cf.NetMonthlySurplus, cf.Currency), surplusCue))
		savSeg = savStyle.Render(fmt.Sprintf("%s:%.0f%%%s", pickLang(ru, "Sav", "Сбер."), cf.SavingsRatePct, savCue))
		passSeg = passStyle.Render(fmt.Sprintf("%s:%.0f%%%s", pickLang(ru, "Pass", "Пасс."), cf.PassiveCoveragePct, passCue))
		dtiSeg = dtiStyle.Render(fmt.Sprintf("DTI:%.0f%%%s", cf.DTIPct, dtiCue))
		runSeg = runStyle.Render(fmt.Sprintf("%s:%s%s", pickLang(ru, "Run", "Запас"), runwayTxt, runCue))
	} else {
		netSeg = surplusStyle.Render(fmt.Sprintf("%s: %s%s%s", pickLang(ru, "Net/mo", "Баланс/мес"), surplusSign, m.formatMoney(cf.NetMonthlySurplus, cf.Currency), surplusCue))
		savSeg = savStyle.Render(fmt.Sprintf("%s: %.0f%%%s", pickLang(ru, "Savings", "Сбережения"), cf.SavingsRatePct, savCue))
		passSeg = passStyle.Render(fmt.Sprintf("%s: %.0f%%%s", pickLang(ru, "Passive Cov.", "Пассив."), cf.PassiveCoveragePct, passCue))
		dtiSeg = dtiStyle.Render(fmt.Sprintf("DTI: %.0f%%%s", cf.DTIPct, dtiCue))
		runSeg = runStyle.Render(fmt.Sprintf("%s: %s%s", pickLang(ru, "Runway", "Запас"), runwayTxt, runCue))
	}
	kpiLine := ClampLine(netSeg+sepDot+savSeg+sepDot+passSeg+sepDot+dtiSeg+sepDot+runSeg, width)

	panelH := maxInt(bodyHeight-2, 6)
	buildInflowPane := func(innerW, innerH int) ([]string, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(
			fmt.Sprintf("%s (%s)", pickLang(ru, "Monthly Inflows", "Доходы в месяц"), m.formatMoney(cf.TotalGrossInflow, cf.Currency)),
			innerW, m.Theme.ASCII))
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
			b = append(b, "")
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
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(
			fmt.Sprintf("%s (%s)", pickLang(ru, "Monthly Outflows", "Расходы в месяц"), m.formatMoney(cf.TotalOutflow, cf.Currency)),
			innerW, m.Theme.ASCII))
		bodyH := maxInt(innerH-1, 1)
		buildBody := func(w int) []string {
			var b []string
			appendGroup := func(hdr string, items []sim.CashflowLine, st lipgloss.Style) {
				if len(items) == 0 {
					return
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
			appendGroup(pickLang(ru, "Housing & Living", "Жильё и жизнь"), cf.HousingAndLiving, m.Theme.Value)
			appendGroup(
				fmt.Sprintf("%s (%s)", pickLang(ru, "Debt Service", "Обслуживание долга"), m.formatMoney(cf.TotalDebtService, cf.Currency)),
				cf.DebtService, m.Theme.Negative,
			)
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
		topBox := m.Theme.PanelBox.Width(width - 2).Height(inH).Render(strings.Join(inLines, "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(outH).Render(strings.Join(outLines, "\n"))
		return hint + "\n" + kpiLine + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 46 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	inLines, inMaxOff := buildInflowPane(leftW-4, innerH)
	outLines, outMaxOff := buildOutflowPane(rightW-4, innerH)
	m.registerPaneRect("cashflow_in", 2, topY+4, leftW-3, topY+2+innerH, inMaxOff)
	m.registerPaneRect("cashflow_out", leftW+3, topY+4, width-3, topY+2+innerH, outMaxOff)
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(inLines, "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(outLines, "\n"))
	return hint + "\n" + kpiLine + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}
