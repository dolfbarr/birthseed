package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/config"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

const autoInvestModalRows = 4

// OpenAutoInvestModal opens the [A] Configurable Monthly Auto-Invest modal from Easy or Pro Markets.
func (m *Model) OpenAutoInvestModal() {
	m.pauseForModal()
	m.openModal("autoinvest")
	m.AutoInvestCursor = kit.ClampInt(m.AutoInvestCursor, 0, autoInvestModalRows-1)
	m.AutoInvestMode = kit.ClampInt(m.AutoInvestMode, 0, 4)
	if m.AutoInvestBasis != config.AutoInvestBasisCashSurplus {
		m.AutoInvestBasis = config.AutoInvestBasisNetIncome
	}
	defCfg := config.Default()
	if m.AutoInvestPct <= 0 {
		m.AutoInvestPct = defCfg.AutoInvestPct
	}
	if m.AutoInvestReserveMonths <= 0 {
		m.AutoInvestReserveMonths = defCfg.AutoInvestReserveMonths
	}
	m.clearHits()
}

func (m *Model) cycleAutoInvestRow(row, delta int) {
	switch row {
	case 0:
		m.AutoInvestMode = (m.AutoInvestMode + delta + 5) % 5
	case 1:
		m.AutoInvestBasis = cycleOptionIndex(config.AutoInvestBasisOptions(), m.AutoInvestBasis, delta)
	case 2:
		m.AutoInvestPct = cycleIntOptionIndex(config.AutoInvestPctOptions(), m.AutoInvestPct, delta)
	case 3:
		m.AutoInvestReserveMonths = cycleIntOptionIndex(config.AutoInvestReserveMonthsOptions(), m.AutoInvestReserveMonths, delta)
	}
	m.savePrefs()
	ru := m.Lang == "ru"
	m.SetToast(kit.PickLang(ru, "Auto-Invest: ", "Автоинвест: ")+m.autoInvestRuleSummary(ru), ToastInfo)
}

func (m *Model) handleAutoInvestModalKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "ctrl+c":
		m.Quitting = true
		return m, tea.Quit
	case "esc", "a":
		return m, m.closeModal("autoinvest")
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "l":
		m.ToggleLang()
		return m, nil
	case "v":
		m.CycleIconMode()
		return m, nil
	case "up", "k":
		m.AutoInvestCursor = (m.AutoInvestCursor - 1 + autoInvestModalRows) % autoInvestModalRows
	case "down", "j":
		m.AutoInvestCursor = (m.AutoInvestCursor + 1) % autoInvestModalRows
	case "left", "h":
		m.cycleAutoInvestRow(m.AutoInvestCursor, -1)
	case "right", "enter", "space":
		m.cycleAutoInvestRow(m.AutoInvestCursor, +1)
	case "1":
		m.AutoInvestCursor = 0
		m.cycleAutoInvestRow(0, +1)
	case "2":
		m.AutoInvestCursor = 1
		m.cycleAutoInvestRow(1, +1)
	case "3":
		m.AutoInvestCursor = 2
		m.cycleAutoInvestRow(2, +1)
	case "4":
		m.AutoInvestCursor = 3
		m.cycleAutoInvestRow(3, +1)
	}
	return m, nil
}

// RenderAutoInvestModal renders the [A] Auto-Invest configuration dialog cleanly at 80x24..120x36.
func (m *Model) RenderAutoInvestModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	fm := kit.ComputeModalFrame(width, height, 84, 72)
	innerW := fm.InnerW

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeaderRule(kit.PickLang(ru, "Monthly Auto-Invest Settings", "Настройки автоинвестирования"), true, innerW, &lines, &hits)

	basisLabel := kit.PickLang(ru, "Net Income (positive CF only)", "Чистый доход (только при плюсе)")
	if m.AutoInvestBasis == config.AutoInvestBasisCashSurplus {
		basisLabel = kit.PickLang(ru, "Cash Surplus Sweep", "Остаток сверх резерва")
	}
	pctLabel := fmt.Sprintf("%d%%", max(m.AutoInvestPct, 5))
	reserveMonths := m.AutoInvestReserveMonths
	if reserveMonths <= 0 {
		reserveMonths = config.Default().AutoInvestReserveMonths
	}
	resLabel := sim.FormatHumanDuration(reserveMonths, m.Lang)

	rows := [autoInvestModalRows]struct {
		label string
		value string
	}{
		{"[1] " + m.tr("ui.settings.autoinvest"), autoInvestLabel(m.AutoInvestMode, ru)},
		{"[2] " + m.tr("ui.settings.autoinvest_basis"), basisLabel},
		{"[3] " + m.tr("ui.settings.autoinvest_pct"), pctLabel},
		{"[4] " + m.tr("ui.settings.autoinvest_reserve"), resLabel},
	}

	labelW := min(innerW*44/100, 34)
	valW := max(innerW-labelW-2, 18)
	m.AutoInvestCursor = kit.ClampInt(m.AutoInvestCursor, 0, autoInvestModalRows-1)
	for i, r := range rows {
		relY := len(lines)
		lines = append(lines, kit.RenderSettingRow(kit.SettingRowSpec{
			Label:    r.label,
			Value:    r.value,
			Selected: i == m.AutoInvestCursor,
			Kind:     kit.SettingCycle,
		}, labelW, valW, innerW, m.Theme))
		idxCopy := i
		hits = append(hits, modalHitSpec{
			relX: 0, relY: relY, w: innerW,
			cb: func(mod *Model) tea.Cmd {
				mod.AutoInvestCursor = idxCopy
				mod.cycleAutoInvestRow(idxCopy, +1)
				return nil
			},
		})
	}

	lines = append(lines, "", m.Theme.RuleLine(innerW))
	hud := m.cachedHUD()
	reserveAmt, estBudget, netCF := m.computeAutoInvestOrderBudget(hud)
	reserveTxt := m.formatMoney(reserveAmt, hud.CashCurrency)
	estTxt := m.formatMoney(estBudget, hud.CashCurrency)
	var cardLines []string
	cardLines = append(cardLines,
		fmt.Sprintf("%s: %s", kit.PickLang(ru, "Active Rule", "Текущее правило"), m.autoInvestRuleSummary(ru)),
		fmt.Sprintf("%s: %s · %s: %s",
			kit.PickLang(ru, "Reserve Floor", "Порог резерва"), reserveTxt,
			kit.PickLang(ru, "Est. Next Order", "Следующий ордер"), estTxt),
		kit.PickLang(ru,
			"Fee: 0.75%/order · Auto-sells equities if cash < 75% reserve.",
			"Комиссия: 0.75%/ордер · Автопродажа акций при кэше < 75% резерва."),
	)
	if m.AutoInvestBasis != config.AutoInvestBasisCashSurplus && netCF <= 0 {
		cardLines = append(cardLines, kit.PickLang(ru,
			"Buys paused until net income > 0 (auto-sells equities if cash drops below 75% reserve).",
			"Покупки на паузе при минусовом потоке (акции продаются при кэше < 75% резерва)."))
	} else if hud.CashLocal <= reserveAmt {
		cardLines = append(cardLines, kit.PickLang(ru,
			"Buys paused below reserve; equities auto-sell below 75% reserve to refill cash.",
			"Покупки ниже резерва на паузе; ниже 75% резерва акции продаются для пополнения кэша."))
	}
	lines = append(lines, RenderRailCard(
		kit.PickLang(ru, "Live Rule Preview", "Предпросмотр правила"),
		cardLines,
		innerW,
		m.Theme.RailAccent,
		m.Theme.Badge,
		m.Theme.ASCII,
	)...)

	lines = append(lines, m.Theme.RuleLine(innerW))
	m.appendModalFooterActions(
		kit.PickLang(ru, "[<-/-> / Enter: Change] [1-4: Row] [Tab: Dock]", "[<-/-> / Enter: Изм.] [1-4: Стр.] [Tab: В док]"),
		[]modalActionBtn{{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: func(mod *Model) tea.Cmd { return mod.closeModal("autoinvest") }}},
		innerW, &lines, &hits,
	)
	return m.placeModalFrame(lines, fm, width, height, false, hits)
}
