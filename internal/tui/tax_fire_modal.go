package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

var taxFIREStrategies = []string{"max_wrapper", "balanced", "taxable_only"}

// OpenTaxFIRESimModal opens the read-only Tax & FIRE Retirement Simulator modal.
func (m *Model) OpenTaxFIRESimModal() {
	m.Playing = false
	if m.TaxFIRESWRPct <= 0 {
		m.TaxFIRESWRPct = 4.0
	}
	if m.TaxFIRERealReturn <= 0 {
		m.TaxFIRERealReturn = 0.05
	}
	m.openModal("tax_fire_sim")
}

func (m *Model) activeTaxFIREParams() sim.TaxFIRESimParams {
	strat := taxFIREStrategies[clampInt(m.TaxFIREStratIdx, 0, len(taxFIREStrategies)-1)]
	return sim.TaxFIRESimParams{
		TargetAnnualSpendUSD: m.TaxFIRESpendUSD,
		SafeWithdrawalPct:    m.TaxFIRESWRPct,
		ExpectedRealReturn:   m.TaxFIRERealReturn,
		WrapperStrategy:      strat,
		IncludeStatePension:  !m.TaxFIREExcludePension,
		AssumeExpatRegime:    m.TaxFIREAssumeExpat,
	}
}

func (m *Model) handleTaxFIRESimKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		m.CloseModal("tax_fire_sim")
		return m, nil
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "1":
		m.TaxFIRESWRPct = max(2.5, m.TaxFIRESWRPct-0.5)
	case "2":
		m.TaxFIRESWRPct = min(6.0, m.TaxFIRESWRPct+0.5)
	case "3":
		m.TaxFIRERealReturn = max(0.02, m.TaxFIRERealReturn-0.01)
	case "4":
		m.TaxFIRERealReturn = min(0.10, m.TaxFIRERealReturn+0.01)
	case "w":
		m.TaxFIREStratIdx = (m.TaxFIREStratIdx + 1) % len(taxFIREStrategies)
	case "p":
		m.TaxFIREExcludePension = !m.TaxFIREExcludePension
	case "e":
		m.TaxFIREAssumeExpat = !m.TaxFIREAssumeExpat
	case "+", "=":
		base := m.TaxFIRESpendUSD
		if base <= 0 && m.client() != nil {
			base = m.client().QueryTaxFIRESimulation(m.Lang, m.activeTaxFIREParams()).TargetAnnualSpendUSD
		}
		m.TaxFIRESpendUSD = kernel.Amount(float64(base) * 1.10)
	case "-":
		base := m.TaxFIRESpendUSD
		if base <= 0 && m.client() != nil {
			base = m.client().QueryTaxFIRESimulation(m.Lang, m.activeTaxFIREParams()).TargetAnnualSpendUSD
		}
		m.TaxFIRESpendUSD = max(kernel.Amount(600_000), kernel.Amount(float64(base)*0.90))
	}
	return m, nil
}

// RenderTaxFIRESimModal renders the read-only Tax & FIRE Retirement Simulator modal.
func (m *Model) RenderTaxFIRESimModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	innerW := clampInt(width-6, 56, 108)

	var view sim.TaxFIRESimView
	if m.client() != nil {
		view = m.client().QueryTaxFIRESimulation(m.Lang, m.activeTaxFIREParams())
	}
	fmtUSD := func(amt kernel.Amount) string {
		if m.client() != nil {
			return m.client().FormatDisplayMoney(amt, kernel.ReserveCurrency)
		}
		return fmt.Sprintf("$%d", amt/100)
	}
	yesNo := func(b bool) string {
		if b {
			return pickLang(ru, "Yes", "Да")
		}
		return pickLang(ru, "No", "Нет")
	}
	stratText := view.WrapperStrategy
	switch view.WrapperStrategy {
	case "max_wrapper":
		stratText = pickLang(ru, "Max Wrapper", "Макс. льготн.")
	case "taxable_only":
		stratText = pickLang(ru, "Taxable Only", "Только брокер")
	case "balanced":
		stratText = pickLang(ru, "Balanced", "Баланс")
	}

	var lines []string
	lines = append(lines, m.Theme.PanelTitle.Render(ClampLine(m.tr("ui.planner.tax_fire.title"), innerW)))
	kpi := fmt.Sprintf(
		pickLang(ru, "FI Number: %s (%d%%) | FIRE Age: %d | Wrapper Alpha: +%s",
			"Цель FI: %s (%d%%) | Возраст FI: %d | Выгода льгот: +%s"),
		fmtUSD(view.FINumberUSD), view.FIProgressPct, view.ProjectedFIREAge, fmtUSD(view.WrapperTaxAlphaUSD),
	)
	lines = append(lines, m.Theme.Positive.Render(ClampLine(kpi, innerW)))
	ctrl := fmt.Sprintf(
		pickLang(ru, "SWR [1/2]: %.1f%% | Real Return [3/4]: %.1f%% | Strategy [W]: %s | Pension [P]: %s | Expat [E]: %s",
			"Изъятие [1/2]: %.1f%% | Доходность [3/4]: %.1f%% | Счета [W]: %s | Пенсия [P]: %s | Экспат [E]: %s"),
		view.SafeWithdrawalPct, view.ExpectedRealReturnPct, stratText, yesNo(view.IncludeStatePension), yesNo(view.AssumeExpatRegime),
	)
	lines = append(lines, m.Theme.Muted.Render(ClampLine(ctrl, innerW)))
	if view.IsUSCitizen {
		lines = append(lines, m.Theme.Warning.Render(ClampLine(m.tr("ui.planner.tax_fire.us_cbt_note"), innerW)))
	}
	lines = append(lines, m.Theme.RuleLine(innerW))

	// Trajectory table (compact up to 6 rows).
	lines = append(lines, m.Theme.Badge.Render(ClampLine(
		padRightCols(pickLang(ru, "Age", "Лет"), 5)+
			padRightCols(pickLang(ru, "Year", "Год"), 6)+
			padRightCols(pickLang(ru, "Taxable", "Брокер"), 14)+
			padRightCols(pickLang(ru, "Wrapper", "Льготный"), 14)+
			padRightCols(pickLang(ru, "Total", "Итого"), 14)+
			padRightCols(pickLang(ru, "Safe Draw/yr", "Доход/год"), 14)+
			pickLang(ru, "Pension/yr", "Пенсия/год"),
		innerW,
	)))
	maxTraj := minInt(len(view.Trajectory), 6)
	for i := 0; i < maxTraj; i++ {
		pt := view.Trajectory[i]
		mark := " "
		if pt.FIREDone {
			mark = "*"
		}
		row := padRightCols(fmt.Sprintf("%s%d", mark, pt.AgeYears), 5) +
			padRightCols(fmt.Sprintf("%d", pt.Year), 6) +
			padRightCols(fmtUSD(pt.TaxableBalanceUSD), 14) +
			padRightCols(fmtUSD(pt.WrapperBalanceUSD), 14) +
			padRightCols(fmtUSD(pt.TotalPortfolioUSD), 14) +
			padRightCols(fmtUSD(pt.SafeAnnualDrawUSD), 14) +
			fmtUSD(pt.StatePensionAnnUSD)
		st := m.Theme.Value
		if pt.FIREDone {
			st = m.Theme.Positive
		}
		lines = append(lines, st.Render(ClampLine(row, innerW)))
	}

	lines = append(lines, m.Theme.RuleLine(innerW))
	lines = append(lines, m.Theme.Badge.Render(ClampLine(
		padRightCols(pickLang(ru, "Jurisdiction", "Юрисдикция"), 20)+
			padRightCols(pickLang(ru, "PIT%", "НДФЛ"), 7)+
			padRightCols(pickLang(ru, "CGT%", "Прир."), 7)+
			padRightCols(pickLang(ru, "Annual Tax", "Налог/год"), 14)+
			padRightCols(pickLang(ru, "Savings/yr", "Эконом./год"), 14)+
			padRightCols(pickLang(ru, "Move Cost", "Переезд"), 13)+
			padRightCols(pickLang(ru, "Break-Even", "Окупаем."), 11)+
			pickLang(ru, "FIRE", "FI"),
		innerW,
	)))
	yrUnit := pickLang(ru, "y", "л")
	for _, jr := range view.Jurisdictions {
		be := "-"
		if jr.BreakEvenYears > 0 {
			be = fmt.Sprintf("%.1f%s", jr.BreakEvenYears, yrUnit)
		}
		cur := " "
		if jr.IsCurrent {
			cur = "*"
		}
		row := padRightCols(cur+jr.CountryName+" ("+jr.ISO3+")", 20) +
			padRightCols(fmt.Sprintf("%.1f%%", jr.EffectivePITPct), 7) +
			padRightCols(fmt.Sprintf("%.1f%%", jr.EffectiveCGTPct), 7) +
			padRightCols(fmtUSD(jr.AnnualTaxTotalUSD), 14) +
			padRightCols(fmtUSD(jr.AnnualTaxSavingsUSD), 14) +
			padRightCols(fmtUSD(jr.ExitAndMoveCostUSD), 13) +
			padRightCols(be, 11) +
			fmt.Sprintf("%d", jr.ProjectedFIREAge)
		lines = append(lines, m.Theme.Value.Render(ClampLine(row, innerW)))
	}

	lines = append(lines, m.Theme.RuleLine(innerW))
	footerLineIdx := len(lines)
	footer := pickLang(ru,
		"[1/2] SWR  [3/4] Return  [W] Strategy  [P] Pension  [E] Expat  [+/-] Spend  [Tab] Min  [Esc] Close",
		"[1/2] Изъятие  [3/4] Доходн.  [W] Счета  [P] Пенсия  [E] Экспат  [+/-] Расходы  [Tab] Свернуть  [Esc] Закрыть",
	)
	lines = append(lines, m.Theme.Muted.Render(ClampLine(footer, innerW)))
	boxW := minInt(innerW+6, width)
	box := m.Theme.RenderModalSurface(boxW, 1, 2, false, strings.Join(lines, "\n"))
	boxH := lipgloss.Height(box)
	ox := maxInt((width-lipgloss.Width(box))/2, 0)
	oy := maxInt((height-boxH)/2, 0)
	fy := oy + 2 + footerLineIdx
	m.addHit(ox+boxW-16, fy, ox+boxW-3, fy, func(mod *Model) tea.Cmd {
		return mod.closeModal("tax_fire_sim")
	})
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}
