package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/tui/kit"
)

// OpenNotificationLogModal opens the chronological Notification History viewer (UP-44).
func (m *Model) OpenNotificationLogModal() {
	m.pauseForModal()
	m.openModal("notifications")
	for i := range m.NotificationLog {
		m.NotificationLog[i].Read = true
	}
	m.setPaneOffset("notif_log_body", 0)
}

func (m *Model) filteredNotifications() []NotificationEntry {
	var out []NotificationEntry
	for i := len(m.NotificationLog) - 1; i >= 0; i-- {
		e := m.NotificationLog[i]
		switch m.NotifFilterIdx {
		case 1:
			if e.Category != "milestone" && e.Level != ToastSuccess {
				continue
			}
		case 2:
			if e.Category != "warning" && e.Level != ToastWarning && e.Level != ToastError {
				continue
			}
		case 3:
			if e.Category != "unlock" {
				continue
			}
		}
		out = append(out, e)
	}
	return out
}

func (m *Model) handleNotificationLogModalKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "ctrl+n":
		m.popModal("notifications")
		return m, m.maybeResumeAutoPlay()
	case "left":
		m.NotifFilterIdx = (m.NotifFilterIdx + 3) % 4
		m.setPaneOffset("notif_log_body", 0)
	case "right", "tab":
		m.NotifFilterIdx = (m.NotifFilterIdx + 1) % 4
		m.setPaneOffset("notif_log_body", 0)
	case "1":
		m.NotifFilterIdx = 0
		m.setPaneOffset("notif_log_body", 0)
	case "2":
		m.NotifFilterIdx = 1
		m.setPaneOffset("notif_log_body", 0)
	case "3":
		m.NotifFilterIdx = 2
		m.setPaneOffset("notif_log_body", 0)
	case "4":
		m.NotifFilterIdx = 3
		m.setPaneOffset("notif_log_body", 0)
	case "c":
		m.NotificationLog = nil
		m.setPaneOffset("notif_log_body", 0)
	case "up", "k":
		m.scrollPane("notif_log_body", -1, m.maxOffsetForPane("notif_log_body"))
	case "down", "j":
		m.scrollPane("notif_log_body", 1, m.maxOffsetForPane("notif_log_body"))
	case "pgup":
		m.scrollPane("notif_log_body", -6, m.maxOffsetForPane("notif_log_body"))
	case "pgdown":
		m.scrollPane("notif_log_body", 6, m.maxOffsetForPane("notif_log_body"))
	}
	return m, nil
}

// RenderNotificationLogModal renders the chronological Notification History modal (UP-44).
func (m *Model) RenderNotificationLogModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	fm := kit.ComputeModalFrame(width, height, 92, 76)
	innerW := fm.InnerW

	items := m.filteredNotifications()
	title := fmt.Sprintf("%s (%d)", pickLang(ru, "Notification Log", "Журнал уведомлений"), len(items))
	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	hdrLine := m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(TruncateTail(title, maxInt(innerW-ansi.StringWidth(closeBtn)-2, 12), m.Theme.ASCII)), m.Theme.Muted.Render(closeBtn), innerW)

	filters := []string{
		pickLang(ru, "[1] All", "[1] Все"),
		pickLang(ru, "[2] Milestones", "[2] Вехи"),
		pickLang(ru, "[3] Warnings", "[3] Важное"),
		pickLang(ru, "[4] Unlocks", "[4] Открытия"),
	}
	var fParts []string
	for i, lbl := range filters {
		if i == m.NotifFilterIdx {
			fParts = append(fParts, m.Theme.Selected.Render(lbl))
		} else {
			fParts = append(fParts, m.Theme.Muted.Render(lbl))
		}
	}
	filterLine := ClampLine(strings.Join(fParts, "  "), innerW)

	buildBody := func(w int) []string {
		if len(items) == 0 {
			return WrapStyledLines(pickLang(ru,
				"No notifications recorded yet. Milestones, warnings, unlocks, and action results appear here chronologically.",
				"Уведомлений пока нет. Вехи, предупреждения, открытия и итоги действий сохраняются здесь хронологически."), w, m.Theme.Muted)
		}
		var b []string
		for _, it := range items {
			st := m.Theme.Value
			tag := "[i]"
			switch it.Level {
			case ToastInfo:
				st = m.Theme.Value
				tag = "[i]"
			case ToastSuccess:
				st = m.Theme.Positive
				tag = "[+]"
			case ToastWarning:
				st = m.Theme.Warning
				tag = "[!]"
			case ToastError:
				st = m.Theme.Critical
				tag = "[X]"
			}
			if it.Category == "unlock" {
				st = m.Theme.Positive
				tag = "[*]"
			}
			prefix := tag + " "
			if it.Date != "" {
				prefix = fmt.Sprintf("%s %s · ", tag, it.Date)
			}
			b = append(b, RenderWrappedBullet(prefix, it.Text, w, st, st)...)
		}
		return b
	}

	bodyH := clampInt(fm.MaxBodyH-6, 4, 18)
	bodyLines := buildBody(innerW)
	if len(bodyLines) > bodyH && innerW >= 8 {
		bodyLines = buildBody(innerW - 1)
	}
	rendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "notif_log_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    bodyLines,
		Offset:   m.paneOffset("notif_log_body"),
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("notif_log_body", actOff)

	lines := []string{hdrLine, filterLine, m.Theme.RuleLine(innerW)}
	paneRelY := len(lines)
	lines = append(lines, strings.Split(rendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))
	foot := pickLang(ru, "[1-4 / Tab] Filter · [Up/Down] Scroll · [C] Clear · [Esc] Close", "[1-4 / Tab] Фильтр · [↑/↓] Прокрутка · [C] Очистить · [Esc] Закрыть")
	lines = append(lines, m.Theme.Footer.Render(FitWidth(foot, innerW)))

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	closeW := ansi.StringWidth(closeBtn)
	m.addHit(startX+maxInt(innerW-closeW, 0), startY, minInt(startX+innerW-1, width-1), startY, func(mod *Model) tea.Cmd {
		_, cmd := mod.handleNotificationLogModalKey("esc")
		return cmd
	})
	m.registerPaneRect("notif_log_body", startX, startY+paneRelY, minInt(startX+innerW-1, width-1), minInt(startY+paneRelY+bodyH-1, height-1), maxOff)
	return ClampFrame(placed, width, height)
}
