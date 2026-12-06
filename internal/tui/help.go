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
			"  [Space]      Запустить / поставить время на паузу (авто-ход)",
			"  [+ / -]      Скорость времени (1x / 2x / 4x) · [.] Шаг на 1 месяц",
			"  [Мышь]       Клик по кнопкам, вкладкам, строкам и выборам · Колёсико — прокрутка",
			"  [1]..[3]     Разделы: Жизнь / Карьера и финансы / Люди и мир ([Tab] — подразделы)",
			"  [/, Ctrl+P]  Центр действий (8 категорий, поиск EN/RU)",
			"  [F2]         Настройки (язык, валюта отображения, единицы, тема, звук)",
			"  [Tab]        Свернуть активное окно решения в панель возможностей",
			"  [H / B / L]  Поиск вакансий и лицензий (Карьера) · [M / P] Жильё и полисы (Вещи)",
			"  [J / О]      Дневник и график прогресса по периодам жизни",
			"  [i / Ш]      Открыть или закрыть панель подробностей",
			"  [L / Д]      Мгновенно переключить язык EN <-> RU · [V] Стиль иконок",
			"  [G / П]      Поиск по всем 1 116 городам мира · [K / D / E] Таймлайны и досье",
			"  [? / F1]     Открыть или закрыть справку · [Q / Й] Выход",
		)
	} else {
		lines = append(lines,
			"  [Space]      Play / Pause automatic time progression",
			"  [+ / -]      Adjust speed (1x / 2x / 4x) · [.] Step 1 month manually",
			"  [Mouse]      Click buttons, tabs, rows & choices · Wheel scrolls feeds",
			"  [1]..[3]     Views: Life / Career & Money / People & World ([Tab] sub-sections)",
			"  [/, Ctrl+P]  Actions Hub (8 categories, EN/RU fuzzy search)",
			"  [F2]         Settings (language, display currency, units, theme, audio)",
			"  [Tab]        Minimize active decision modal to the Opportunities Dock",
			"  [H / B / L]  Jobs & Licenses (on Career) · [M / P] Home & Plans (on Items)",
			"  [J]          Open Life Journal & Progress Graph",
			"  [i]          Toggle Details Inspector (also Cyrillic Ш)",
			"  [L]          Instant language switch EN <-> RU · [V] Cycle icon style",
			"  [G]          Search all 1,116 World Cities · [K / D / E] Timelines & Dossier",
			"  [? / F1]     Toggle Help · [Q / Ctrl+C] Quit",
		)
	}
	if m.LogPath != "" {
		logPrefix := pickLang(m.Lang == "ru", "  Log: ", "  Лог: ")
		lines = append(lines, "", m.Theme.Muted.Render(logPrefix+m.LogPath))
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
