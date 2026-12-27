package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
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
	fm := kit.ComputeModalFrame(width, height, 108, 78)
	innerW := fm.InnerW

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
			return m.tr("ui.planner.visa.yes")
		}
		return m.tr("ui.planner.visa.no")
	}
	stratText := view.WrapperStrategy
	switch view.WrapperStrategy {
	case "max_wrapper":
		stratText = m.tr("ui.planner.tax_fire.strat_max_wrapper")
	case "taxable_only":
		stratText = m.tr("ui.planner.tax_fire.strat_taxable_only")
	case "balanced":
		stratText = m.tr("ui.planner.tax_fire.strat_balanced")
	}

	closeBtn := m.tr("ui.tui.close_esc")
	hdrLine := m.Theme.JoinLeftRight(
		m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.planner.tax_fire.title"), maxInt(innerW-ansi.StringWidth(closeBtn)-2, 12), m.Theme.ASCII)),
		m.Theme.Muted.Render(closeBtn),
		innerW,
	)
	kpi := fmt.Sprintf(
		pickLang(ru, "FI Number: %s (%d%%) | FIRE Age: %d | Wrapper Alpha: +%s",
			"Цель ФН: %s (%d%%) | Возраст ФН: %d | Выгода льгот: +%s"),
		fmtUSD(view.FINumberUSD), view.FIProgressPct, view.ProjectedFIREAge, fmtUSD(view.WrapperTaxAlphaUSD),
	)
	ctrl := fmt.Sprintf(
		pickLang(ru, "SWR [1/2]: %.1f%% | Real Return [3/4]: %.1f%% | Strategy [W]: %s | Pension [P]: %s | Expat [E]: %s",
			"Изъятие [1/2]: %.1f%% | Доходность [3/4]: %.1f%% | Счета [W]: %s | Пенсия [P]: %s | Экспат [E]: %s"),
		view.SafeWithdrawalPct, view.ExpectedRealReturnPct, stratText, yesNo(view.IncludeStatePension), yesNo(view.AssumeExpatRegime),
	)

	topLines := []string{
		hdrLine,
		m.Theme.Positive.Render(ClampLine(kpi, innerW)),
		m.Theme.Muted.Render(ClampLine(ctrl, innerW)),
	}
	if view.IsUSCitizen {
		topLines = append(topLines, m.Theme.Warning.Render(ClampLine(m.tr("ui.planner.tax_fire.us_cbt_note"), innerW)))
	}
	topLines = append(topLines, m.Theme.RuleLine(innerW))

	bottomLines := []string{
		m.Theme.RuleLine(innerW),
		m.Theme.Muted.Render(ClampLine(m.tr("ui.planner.tax_fire.footer"), innerW)),
	}

	buildBody := func(w int) []string {
		var b []string
		compactCols := w < 86
		if compactCols {
			b = append(b, m.Theme.Badge.Render(ClampLine(
				padRightCols(m.tr("ui.planner.tax_fire.col_age"), 4)+
					padRightCols(m.tr("ui.planner.tax_fire.col_year"), 5)+
					padRightCols(m.tr("ui.planner.tax_fire.col_taxable"), 11)+
					padRightCols(m.tr("ui.planner.tax_fire.col_wrapper"), 11)+
					padRightCols(m.tr("ui.planner.tax_fire.col_total"), 12)+
					padRightCols(m.tr("ui.planner.tax_fire.col_safe_draw"), 12)+
					m.tr("ui.planner.tax_fire.col_pension"),
				w,
			)))
		} else {
			b = append(b, m.Theme.Badge.Render(ClampLine(
				padRightCols(m.tr("ui.planner.tax_fire.col_age"), 5)+
					padRightCols(m.tr("ui.planner.tax_fire.col_year"), 6)+
					padRightCols(m.tr("ui.planner.tax_fire.col_taxable"), 14)+
					padRightCols(m.tr("ui.planner.tax_fire.col_wrapper"), 14)+
					padRightCols(m.tr("ui.planner.tax_fire.col_total"), 14)+
					padRightCols(m.tr("ui.planner.tax_fire.col_safe_draw"), 14)+
					m.tr("ui.planner.tax_fire.col_pension"),
				w,
			)))
		}
		maxTraj := minInt(len(view.Trajectory), 6)
		for i := 0; i < maxTraj; i++ {
			pt := view.Trajectory[i]
			mark := " "
			if pt.FIREDone {
				mark = "*"
			}
			var row string
			if compactCols {
				row = padRightCols(fmt.Sprintf("%s%d", mark, pt.AgeYears), 4) +
					padRightCols(fmt.Sprintf("%d", pt.Year), 5) +
					padRightCols(fmtUSD(pt.TaxableBalanceUSD), 11) +
					padRightCols(fmtUSD(pt.WrapperBalanceUSD), 11) +
					padRightCols(fmtUSD(pt.TotalPortfolioUSD), 12) +
					padRightCols(fmtUSD(pt.SafeAnnualDrawUSD), 12) +
					fmtUSD(pt.StatePensionAnnUSD)
			} else {
				row = padRightCols(fmt.Sprintf("%s%d", mark, pt.AgeYears), 5) +
					padRightCols(fmt.Sprintf("%d", pt.Year), 6) +
					padRightCols(fmtUSD(pt.TaxableBalanceUSD), 14) +
					padRightCols(fmtUSD(pt.WrapperBalanceUSD), 14) +
					padRightCols(fmtUSD(pt.TotalPortfolioUSD), 14) +
					padRightCols(fmtUSD(pt.SafeAnnualDrawUSD), 14) +
					fmtUSD(pt.StatePensionAnnUSD)
			}
			st := m.Theme.Value
			if pt.FIREDone {
				st = m.Theme.Positive
			}
			b = append(b, st.Render(ClampLine(row, w)))
		}

		b = append(b, m.Theme.RuleLine(w))
		if compactCols {
			b = append(b, m.Theme.Badge.Render(ClampLine(
				padRightCols(m.tr("ui.planner.tax_fire.col_jurisdiction"), 14)+
					padRightCols(m.tr("ui.planner.tax_fire.col_pit"), 6)+
					padRightCols(m.tr("ui.planner.tax_fire.col_cgt"), 6)+
					padRightCols(m.tr("ui.planner.tax_fire.col_annual_tax"), 11)+
					padRightCols(m.tr("ui.planner.tax_fire.col_savings"), 11)+
					padRightCols(m.tr("ui.planner.tax_fire.col_move_cost"), 10)+
					padRightCols(m.tr("ui.planner.tax_fire.col_breakeven"), 7)+
					m.tr("ui.planner.tax_fire.col_fire"),
				w,
			)))
		} else {
			b = append(b, m.Theme.Badge.Render(ClampLine(
				padRightCols(m.tr("ui.planner.tax_fire.col_jurisdiction"), 20)+
					padRightCols(m.tr("ui.planner.tax_fire.col_pit"), 7)+
					padRightCols(m.tr("ui.planner.tax_fire.col_cgt"), 7)+
					padRightCols(m.tr("ui.planner.tax_fire.col_annual_tax"), 14)+
					padRightCols(m.tr("ui.planner.tax_fire.col_savings"), 14)+
					padRightCols(m.tr("ui.planner.tax_fire.col_move_cost"), 13)+
					padRightCols(m.tr("ui.planner.tax_fire.col_breakeven"), 11)+
					m.tr("ui.planner.tax_fire.col_fire"),
				w,
			)))
		}
		yrUnit := m.tr("ui.planner.tax_fire.yr_short")
		for _, jr := range view.Jurisdictions {
			be := "-"
			if jr.BreakEvenYears > 0 {
				be = fmt.Sprintf("%.1f%s", jr.BreakEvenYears, yrUnit)
			}
			cur := " "
			if jr.IsCurrent {
				cur = "*"
			}
			var row string
			if compactCols {
				row = padRightCols(cur+jr.CountryName+" ("+jr.ISO3+")", 14) +
					padRightCols(fmt.Sprintf("%.0f%%", jr.EffectivePITPct), 6) +
					padRightCols(fmt.Sprintf("%.0f%%", jr.EffectiveCGTPct), 6) +
					padRightCols(fmtUSD(jr.AnnualTaxTotalUSD), 11) +
					padRightCols(fmtUSD(jr.AnnualTaxSavingsUSD), 11) +
					padRightCols(fmtUSD(jr.ExitAndMoveCostUSD), 10) +
					padRightCols(be, 7) +
					fmt.Sprintf("%d", jr.ProjectedFIREAge)
			} else {
				row = padRightCols(cur+jr.CountryName+" ("+jr.ISO3+")", 20) +
					padRightCols(fmt.Sprintf("%.1f%%", jr.EffectivePITPct), 7) +
					padRightCols(fmt.Sprintf("%.1f%%", jr.EffectiveCGTPct), 7) +
					padRightCols(fmtUSD(jr.AnnualTaxTotalUSD), 14) +
					padRightCols(fmtUSD(jr.AnnualTaxSavingsUSD), 14) +
					padRightCols(fmtUSD(jr.ExitAndMoveCostUSD), 13) +
					padRightCols(be, 11) +
					fmt.Sprintf("%d", jr.ProjectedFIREAge)
			}
			b = append(b, m.Theme.Value.Render(ClampLine(row, w)))
		}
		return b
	}

	maxBodyH := maxInt(fm.MaxBodyH-len(topLines)-len(bottomLines), 4)
	bodyLines := buildBody(innerW)
	if len(bodyLines) > maxBodyH && innerW >= 8 {
		bodyLines = buildBody(innerW - 1)
	}
	bodyH := clampInt(len(bodyLines), 1, maxBodyH)
	paneRendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "tax_fire_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    bodyLines,
		Offset:   m.paneOffset("tax_fire_body"),
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("tax_fire_body", actOff)

	lines := make([]string, 0, len(topLines)+bodyH+len(bottomLines))
	lines = append(lines, topLines...)
	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, bottomLines...)
	footerLineIdx := len(lines) - 1

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	closeW := ansi.StringWidth(closeBtn)
	m.addHit(startX+maxInt(innerW-closeW, 0), startY, minInt(startX+innerW-1, width-1), startY, func(mod *Model) tea.Cmd {
		return mod.closeModal("tax_fire_sim")
	})
	m.registerPaneRect("tax_fire_body", startX, startY+paneRelY, minInt(startX+innerW-1, width-1), minInt(startY+paneRelY+bodyH-1, height-1), maxOff)
	m.addHit(startX+maxInt(innerW-14, 0), startY+footerLineIdx, minInt(startX+innerW-1, width-1), startY+footerLineIdx, func(mod *Model) tea.Cmd {
		return mod.closeModal("tax_fire_sim")
	})
	return m.Theme.ClampFrame(placed, width, height)
}
