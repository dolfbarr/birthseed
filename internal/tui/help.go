package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// RenderHelpOverlay renders the bilingual [?] / [F1] help modal centered in the viewport.
func (m *Model) RenderHelpOverlay(width, height int) string {
	lines := []string{
		m.Theme.PanelTitle.Render(m.tr("ui.help.title")),
		"",
	}
	if m.Lang == "ru" {
		lines = append(lines,
			"  [Space]      Прокрутить ход (1m / 3m / 12m)",
			"  [1]..[4]     Переключить вкладки (Пульт / Рынки / Карьера / Мир)",
			"  [C / С]      Переключить шаг хода (1m -> 3m -> 12m)",
			"  [F / А]      Сменить фокус квартала",
			"  [L / Д]      Мгновенно переключить язык EN <-> RU",
			"  [↑/↓, J/K]   Навигация по строкам активной вкладки",
			"  [Enter]      Открыть предпросмотр действия / решить событие",
			"  [P / З]      Закрепить возможность (+3 мес., макс. 2)",
			"  [B / И]      Купить актив / облигацию / ноутбук (по вкладке)",
			"  [S / Ы]      Продать актив / сменить уровень жизни",
			"  [R / К]      Переехать в выбранный город (проверка Exit Tax)",
			"  [K / Л]      Создать форк таймлайна в текущей точке",
			"  [? / F1]     Открыть или закрыть эту справку",
			"  [Q / Й]      Выйти из Worldline",
		)
	} else {
		lines = append(lines,
			"  [Space]      Advance turn by active cadence (1m / 3m / 12m)",
			"  [1]..[4]     Switch tabs (Desk / Markets / Career / World)",
			"  [C]          Cycle turn cadence (1m -> 3m -> 12m)",
			"  [F]          Cycle standing Quarterly Focus",
			"  [L]          Instant bilingual toggle EN <-> RU (also Cyrillic Д)",
			"  [Up/Down]    Move cursor inside active panel (also J/K)",
			"  [Enter]      Open 3-part Action Preview or resolve Interrupt",
			"  [P]          Pin selected Opportunity (+3 months, max 2)",
			"  [B]          Buy Equity / Gear depending on active tab",
			"  [S]          Sell Equity / Cycle Lifestyle tier",
			"  [O]          Buy Sovereign Bond on Markets tab",
			"  [R]          Relocate to selected city (with Exit Tax preview)",
			"  [K]          Fork branching Timeline at current tick",
			"  [? / F1]     Toggle this Help reference",
			"  [Q / Ctrl+C] Quit Worldline",
		)
	}
	lines = append(lines, "", m.Theme.Muted.Render(m.tr("ui.help.footer")))

	boxW := minInt(width-4, 78)
	if boxW < 40 {
		boxW = width - 2
	}
	content := strings.Join(lines, "\n")
	modal := m.Theme.ModalBox.Width(boxW).Render(content)
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal), width, height)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
