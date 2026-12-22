package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/tui/kit"
)

// RenderHelpOverlay renders the bilingual [?] / [F1] help modal centered in the viewport.
func (m *Model) RenderHelpOverlay(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	fm := kit.ComputeModalFrame(width, height, 78, 76)
	innerW := fm.InnerW

	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	hdrLine := m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(m.tr("ui.help.title")), m.Theme.Muted.Render(closeBtn), innerW)

	var bodySrc []string
	if ru {
		bodySrc = []string{
			"  [Space]      Запуск / пауза времени · [.] Шаг · [+ / -] Скорость · [C] Темп",
			"  [Мышь]       Клик по кнопкам, вкладкам и строкам · Колёсико — прокрутка",
			"  [1]..[3]     Разделы · [4] Бизнес · [5] Люди · [6] Мир · [Tab] Подразделы",
			"  [[ / ]]      Фокус панели (PgUp/PgDn) · [X / Backspace] Отмена в очереди",
			"  [/, Ctrl+P, K] Центр действий · [Ctrl+G] Поиск городов · [Ctrl+A / Alt+A] Авто",
			"  [F2]         Настройки (язык, валюта, единицы, палитра, тема, мышь)",
			"  [Tab]        Свернуть активное окно решения в панель возможностей",
			"  [W / Y / X / H] Инспектор [W] · Древо [Y] · Визы [X] · Зал славы [H] · [J] График",
			"  [i / Ш]      Панель подробностей · [L / Ctrl+L] Язык EN/RU · [V] Иконки",
			"  [G / K / D / E] Города · Криминал/Таймлайн · Сравнение · Досье · [N] Новости",
			"  [? / F1]     Открыть или закрыть справку · [Q x2 / Ctrl+C] Выход",
		}
	} else {
		bodySrc = []string{
			"  [Space]      Play / Pause time · [.] Step · [+ / -] Speed (1x..16x) · [C] Cadence",
			"  [Mouse]      Click buttons, tabs & rows · Wheel scrolls feeds and modals",
			"  [1]..[3]     Views · [4] Business · [5] Social · [6] World · [Tab] Sub-views",
			"  [[ / ]]      Cycle focused pane (PgUp/PgDn) · [X / Backspace] Cancel Queue item",
			"  [/, Ctrl+P, K] Actions Hub · [Ctrl+G] Global Search · [Ctrl+A / Alt+A] Autopilot",
			"  [F2]         Settings (lang, currency, units, color mode, theme, mouse)",
			"  [Tab]        Minimize active decision modal to the Opportunities Dock",
			"  [W / Y / X / H] Vital Status [W] · Family Tree [Y] · Visa Matrix [X] · Hall of Fame [H]",
			"  [i]          Toggle Details Inspector (also Cyrillic Ш) · [J] Graph · [V] Icons",
			"  [L / Ctrl+L] Language EN <-> RU (works in modals via Ctrl+L)",
			"  [G / K / D / E] Cities (1,116) · Justice/Timelines · Diff · Dossier · [N] News",
			"  [? / F1]     Toggle Help · [Q x2 / Ctrl+C] Quit",
		}
	}
	disclaimer := "  " + m.tr("ui.help.disclaimer")
	quickStart := "  " + m.tr("ui.help.quickstart")
	helpline := "  " + m.tr("ui.help.helpline_footer")
	bodySrc = append(bodySrc, "", quickStart, helpline, "", disclaimer)
	if m.LogPath != "" {
		logPrefix := pickLang(ru, "  Log: ", "  Лог: ")
		bodySrc = append(bodySrc, "", logPrefix+m.LogPath)
	}

	lineW := maxInt(innerW-1, 16)
	var bodyLines []string
	for _, raw := range bodySrc {
		if raw == "" {
			bodyLines = append(bodyLines, "")
			continue
		}
		if raw == disclaimer || strings.HasPrefix(raw, "  Log: ") || strings.HasPrefix(raw, "  Лог: ") {
			bodyLines = append(bodyLines, WrapStyledLines(raw, lineW, m.Theme.Muted)...)
		} else {
			bodyLines = append(bodyLines, WrapStyledLines(raw, lineW, m.Theme.Value)...)
		}
	}

	bodyH := clampInt(fm.MaxBodyH-4, 4, maxInt(len(bodyLines), 4))
	rendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "help_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    bodyLines,
		Offset:   m.paneOffset("help_body"),
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("help_body", actOff)

	allLines := []string{
		hdrLine,
		m.Theme.RuleLine(innerW),
	}
	allLines = append(allLines, strings.Split(rendered, "\n")...)
	allLines = append(allLines,
		m.Theme.RuleLine(innerW),
		m.Theme.Footer.Render(m.Theme.FitWidth(m.tr("ui.help.footer"), innerW)),
	)

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(allLines, "\n"), fm, width, height, false, m.Theme)
	closeW := ansi.StringWidth(closeBtn)
	m.addHit(startX+maxInt(innerW-closeW, 0), startY, minInt(startX+innerW-1, width-1), startY, func(mod *Model) tea.Cmd {
		return mod.closeModal("help")
	})
	m.registerPaneRect("help_body", startX, startY+2, minInt(startX+innerW-1, width-1), minInt(startY+2+bodyH-1, height-1), maxOff)
	return m.Theme.ClampFrame(placed, width, height)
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
