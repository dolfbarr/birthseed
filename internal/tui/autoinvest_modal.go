package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/config"
	"worldline/internal/sim"
	"worldline/internal/tui/kit"
)

const autoInvestModalRows = 4

// OpenAutoInvestModal opens the [A] Configurable Monthly Auto-Invest modal from Easy or Pro Markets.
func (m *Model) OpenAutoInvestModal() {
	m.pauseForModal()
	m.ShowAutoInvestModal = true
	m.AutoInvestCursor = clampInt(m.AutoInvestCursor, 0, autoInvestModalRows-1)
	m.AutoInvestMode = clampInt(m.AutoInvestMode, 0, 4)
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
	m.SetToast(pickLang(ru, "Auto-Invest: ", "Автоинвест: ")+m.autoInvestRuleSummary(ru), ToastInfo)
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

	minBtn := m.tr("ui.dock.minimize_btn")
	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	titleMax := maxInt(innerW-ansi.StringWidth(minBtn)-2, 16)
	title := TruncateTail(pickLang(ru, "Monthly Auto-Invest Settings", "Настройки автоинвестирования"), titleMax, m.Theme.ASCII)

	var hits []crimeHitSpec
	lines := []string{
		m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(title), m.Theme.Badge.Render(minBtn), innerW),
		m.Theme.RuleLine(innerW),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, crimeHitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil },
	})

	basisLabel := pickLang(ru, "Net Income (positive CF only)", "Чистый доход (только при плюсе)")
	if m.AutoInvestBasis == config.AutoInvestBasisCashSurplus {
		basisLabel = pickLang(ru, "Cash Surplus Sweep", "Остаток сверх резерва")
	}
	pctLabel := fmt.Sprintf("%d%%", maxInt(m.AutoInvestPct, 5))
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

	labelW := minInt(innerW*44/100, 34)
	valW := maxInt(innerW-labelW-2, 18)
	m.AutoInvestCursor = clampInt(m.AutoInvestCursor, 0, autoInvestModalRows-1)
	for i, r := range rows {
		relY := len(lines)
		lines = append(lines, kit.RenderSettingRow(kit.SettingRowSpec{
			Label:    r.label,
			Value:    r.value,
			Selected: i == m.AutoInvestCursor,
			Kind:     kit.SettingCycle,
		}, labelW, valW, innerW, m.Theme))
		idxCopy := i
		hits = append(hits, crimeHitSpec{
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
		fmt.Sprintf("%s: %s", pickLang(ru, "Active Rule", "Текущее правило"), m.autoInvestRuleSummary(ru)),
		fmt.Sprintf("%s: %s · %s: %s",
			pickLang(ru, "Reserve Floor", "Порог резерва"), reserveTxt,
			pickLang(ru, "Est. Next Order", "Следующий ордер"), estTxt),
	)
	if m.AutoInvestBasis != config.AutoInvestBasisCashSurplus && netCF <= 0 {
		cardLines = append(cardLines, pickLang(ru,
			"Paused until monthly income exceeds expenses (savings protected).",
			"На паузе, пока доходы не превышают расходы (резерв защищён)."))
	} else if hud.CashLocal <= reserveAmt {
		cardLines = append(cardLines, pickLang(ru,
			"Paused until liquid cash exceeds your reserve floor.",
			"На паузе, пока наличные не превысят ваш резерв."))
	}
	lines = append(lines, RenderRailCard(
		pickLang(ru, "Live Rule Preview", "Предпросмотр правила"),
		cardLines,
		innerW,
		m.Theme.RailAccent,
		m.Theme.Badge,
		m.Theme.ASCII,
	)...)

	lines = append(lines, m.Theme.RuleLine(innerW))
	footRelY := len(lines)
	footLeft := pickLang(ru, "[<-/-> / Enter: Change] [1-4: Row] [Tab: Dock]", "[<-/-> / Enter: Изм.] [1-4: Стр.] [Tab: В док]")
	cw := ansi.StringWidth(closeBtn)
	lines = append(lines, joinLeftRightOpt(
		m.Theme.Footer.Render(TruncateTail(footLeft, maxInt(innerW-cw-2, 10), m.Theme.ASCII)),
		m.Theme.Muted.Render(closeBtn),
		innerW,
		m.Theme.ASCII,
	))
	hits = append(hits, crimeHitSpec{
		relX: maxInt(innerW-cw, 0), relY: footRelY, w: cw,
		cb: func(mod *Model) tea.Cmd { return mod.closeModal("autoinvest") },
	})

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return m.Theme.ClampFrame(placed, width, height)
}
