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

	var lines []string
	lines = append(lines, m.Theme.PanelTitle.Render(ClampLine(m.tr("ui.planner.tax_fire.title"), innerW)))
	kpi := fmt.Sprintf(
		pickLang(ru, "FI Number: %s (%d%%) | FIRE Age: %d | Wrapper Alpha: +%s",
			"Цель FI: %s (%d%%) | Возраст FI: %d | Выгода льгот: +%s"),
		fmtUSD(view.FINumberUSD), view.FIProgressPct, view.ProjectedFIREAge, fmtUSD(view.WrapperTaxAlphaUSD),
	)
	lines = append(lines, m.Theme.Positive.Render(ClampLine(kpi, innerW)))
	ctrl := fmt.Sprintf(
		pickLang(ru, "SWR [1/2]: %.1f%% | Real Return [3/4]: %.1f%% | Strategy [W]: %s | Pension [P]: %v | Expat [E]: %v",
			"Изъятие [1/2]: %.1f%% | Доходность [3/4]: %.1f%% | Счета [W]: %s | Пенсия [P]: %v | Экспат [E]: %v"),
		view.SafeWithdrawalPct, view.ExpectedRealReturnPct, view.WrapperStrategy, view.IncludeStatePension, view.AssumeExpatRegime,
	)
	lines = append(lines, m.Theme.Muted.Render(ClampLine(ctrl, innerW)))
	if view.IsUSCitizen {
		lines = append(lines, m.Theme.Warning.Render(ClampLine(m.tr("ui.planner.tax_fire.us_cbt_note"), innerW)))
	}
	lines = append(lines, m.Theme.RuleLine(innerW))

	// Trajectory table (compact up to 6 rows).
	lines = append(lines, m.Theme.Badge.Render(ClampLine(
		pickLang(ru, "Age  Year  Taxable       Wrapper       Total         Safe Draw/yr  Pension/yr",
			"Лет  Год   Брокер        Льготный      Итого         Доход/год     Пенсия/год"),
		innerW,
	)))
	maxTraj := minInt(len(view.Trajectory), 6)
	for i := 0; i < maxTraj; i++ {
		pt := view.Trajectory[i]
		mark := " "
		if pt.FIREDone {
			mark = "*"
		}
		row := fmt.Sprintf("%s%-3d %4d  %-13s %-13s %-13s %-13s %s",
			mark, pt.AgeYears, pt.Year,
			ClampLine(fmtUSD(pt.TaxableBalanceUSD), 13),
			ClampLine(fmtUSD(pt.WrapperBalanceUSD), 13),
			ClampLine(fmtUSD(pt.TotalPortfolioUSD), 13),
			ClampLine(fmtUSD(pt.SafeAnnualDrawUSD), 13),
			fmtUSD(pt.StatePensionAnnUSD),
		)
		st := m.Theme.Value
		if pt.FIREDone {
			st = m.Theme.Positive
		}
		lines = append(lines, st.Render(ClampLine(row, innerW)))
	}

	lines = append(lines, m.Theme.RuleLine(innerW))
	lines = append(lines, m.Theme.Badge.Render(ClampLine(
		pickLang(ru, "Jurisdiction        PIT%   CGT%   Annual Tax    Savings/yr    Move Cost    Break-Even  FIRE",
			"Юрисдикция          НДФЛ   Прир.  Налог/год     Экономия/год  Переезд      Окупаем.    FI"),
		innerW,
	)))
	for _, jr := range view.Jurisdictions {
		be := "-"
		if jr.BreakEvenYears > 0 {
			be = fmt.Sprintf("%.1fy", jr.BreakEvenYears)
		}
		cur := " "
		if jr.IsCurrent {
			cur = "*"
		}
		row := fmt.Sprintf("%s%-18s %4.1f%% %4.1f%%  %-13s %-13s %-12s %-10s  %d",
			cur, ClampLine(jr.CountryName+" ("+jr.ISO3+")", 18),
			jr.EffectivePITPct, jr.EffectiveCGTPct,
			ClampLine(fmtUSD(jr.AnnualTaxTotalUSD), 13),
			ClampLine(fmtUSD(jr.AnnualTaxSavingsUSD), 13),
			ClampLine(fmtUSD(jr.ExitAndMoveCostUSD), 12),
			be, jr.ProjectedFIREAge,
		)
		lines = append(lines, m.Theme.Value.Render(ClampLine(row, innerW)))
	}

	lines = append(lines, m.Theme.RuleLine(innerW))
	footer := pickLang(ru,
		"[1/2] SWR  [3/4] Return  [W] Strategy  [P] Pension  [E] Expat  [+/-] Spend  [Tab] Min  [Esc] Close",
		"[1/2] Изъятие  [3/4] Доходн.  [W] Счета  [P] Пенсия  [E] Экспат  [+/-] Расходы  [Tab] Свернуть  [Esc] Закрыть",
	)
	lines = append(lines, m.Theme.Muted.Render(ClampLine(footer, innerW)))
	box := m.Theme.RenderModalSurface(minInt(innerW+6, width), 1, 2, false, strings.Join(lines, "\n"))
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}
