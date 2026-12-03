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
			"  [1]..[6]     Вкладки: Пульт / Рынки / Карьера / Бизнес / Связи / Мир",
			"  [/, Ctrl+P]  Палитра команд (нечёткий поиск RU/EN + Превью)",
			"  [i / Ш]      Открыть или закрыть Инспектор выбранного объекта",
			"  [C / С]      Переключить шаг хода (1m -> 3m -> 12m)",
			"  [F / А]      Сменить фокус квартала",
			"  [L / Д]      Мгновенно переключить язык EN <-> RU",
			"  [↑/↓, J/K]   Навигация по строкам активной вкладки",
			"  [Enter]      Предпросмотр действия / решить событие",
			"  [N/G/T/X]    Бизнес: Старт / Директор / Корп. кредит / Продажа",
			"  [G/V/M/H/W]  Связи: Сблиз. / Подарок / Брак / Ребёнок / Персонаж",
			"  [R/K/D/E]    Мир: Переезд / Форк / Сравнить ветки / Итоги жизни",
			"  [? / F1]     Открыть или закрыть справку · [Q / Й] Выход",
		)
	} else {
		lines = append(lines,
			"  [Space]      Advance turn by active cadence (1m / 3m / 12m)",
			"  [1]..[6]     Switch tabs (Desk/Markets/Career/Business/Social/World)",
			"  [/, Ctrl+P]  Localized fuzzy Command Palette (routed via Preview)",
			"  [i]          Toggle cross-tab Inspect Drawer (also Cyrillic Ш)",
			"  [C]          Cycle turn cadence (1m -> 3m -> 12m)",
			"  [F]          Cycle standing Quarterly Focus",
			"  [L]          Instant bilingual toggle EN <-> RU (also Cyrillic Д)",
			"  [Up/Down]    Move cursor inside active panel (also J/K)",
			"  [Enter]      Open 3-part Action Preview or resolve Interrupt",
			"  [N/G/T/X]    Business: Start Venture / Toggle GM / Debt / Exit",
			"  [G/V/M/H/W]  Social: Deepen / Gift / Marry / Child / Switch Actor",
			"  [R/K/D/E]    World: Relocate / Fork / 2-Branch Diff / Life Review",
			"  [? / F1]     Toggle Help reference · [Q / Ctrl+C] Quit",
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
