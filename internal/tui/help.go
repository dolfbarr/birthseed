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
			"  [J / О]      Дневник и график прогресса по периодам жизни",
			"  [Enter]      Открыть диалог возможности / выполнить выбранное действие",
			"  [/, Ctrl+P]  Поиск всех действий (RU/EN)",
			"  [i / Ш]      Открыть или закрыть панель подробностей",
			"  [L / Д]      Мгновенно переключить язык EN <-> RU",
			"  [V / М]      Стиль иконок: Юникод / Nerd Fonts / ASCII",
			"  [G / П]      Поиск по всем 1 116 городам мира (раздел Мир)",
			"  [K / D / E]  Таймлайны (только Песочница) и полное досье жизни",
			"  [? / F1]     Открыть или закрыть справку · [Q / Й] Выход",
		)
	} else {
		lines = append(lines,
			"  [Space]      Play / Pause automatic time progression",
			"  [+ / -]      Adjust speed (1x / 2x / 4x) · [.] Step 1 month manually",
			"  [Mouse]      Click buttons, tabs, rows & choices · Wheel scrolls feeds",
			"  [1]..[3]     Views: Life / Career & Money / People & World ([Tab] sub-sections)",
			"  [J]          Open Life Journal & Progress Graph",
			"  [Enter]      Open multi-choice Opportunity dialog or act on selected row",
			"  [/, Ctrl+P]  Search all actions (EN/RU)",
			"  [i]          Toggle Details Inspector (also Cyrillic Ш)",
			"  [L]          Instant language switch EN <-> RU (also Cyrillic Д)",
			"  [V]          Cycle icon style: Unicode / Nerd Fonts / ASCII",
			"  [G]          Search all 1,116 World Cities (on World view)",
			"  [K / D / E]  Branching Timelines (Sandbox mode only) & Full Life Dossier",
			"  [? / F1]     Toggle Help · [Q / Ctrl+C] Quit",
		)
	}
	if m.LogPath != "" {
		lines = append(lines, "", m.Theme.Muted.Render("  Log: "+m.LogPath))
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
