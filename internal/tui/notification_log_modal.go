package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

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
	fm := kit.ComputeModalFrame(width, height, 92, 76)
	innerW := fm.InnerW

	items := m.filteredNotifications()
	title := fmt.Sprintf("%s (%d)", m.tr("ui.tui.notif.title"), len(items))
	var lines []string
	var hits []modalHitSpec
	m.appendModalCloseHeader(title, func(mod *Model) tea.Cmd { _, cmd := mod.handleNotificationLogModalKey("esc"); return cmd }, innerW, &lines, &hits)

	filters := []string{
		m.tr("ui.tui.notif.tab_all"),
		m.tr("ui.tui.notif.tab_milestones"),
		m.tr("ui.tui.notif.tab_warnings"),
		m.tr("ui.tui.notif.tab_unlocks"),
	}
	tabSpecs := make([]modalTabSpec, len(filters))
	for i, lbl := range filters {
		idxCopy := i
		tabSpecs[i] = modalTabSpec{
			label: lbl,
			cb: func(mod *Model) tea.Cmd {
				mod.NotifFilterIdx = idxCopy
				mod.setPaneOffset("notif_log_body", 0)
				return nil
			},
		}
	}
	m.renderModalTabRow(tabSpecs, m.NotifFilterIdx, " ", innerW, &lines, &hits)
	lines = append(lines, m.Theme.RuleLine(innerW))

	buildBody := func(w int) []string {
		if len(items) == 0 {
			return WrapStyledLines(m.tr("ui.tui.notif.empty"), w, m.Theme.Muted)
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

	bodyH := kit.ClampInt(fm.MaxBodyH-6, 4, 18)
	pane := m.appendModalPlainScrollBody("notif_log_body", innerW, bodyH, false, buildBody, &lines)
	lines = append(lines,
		m.Theme.RuleLine(innerW),
		m.Theme.Footer.Render(FitWidth(m.tr("ui.tui.notif.footer"), innerW)),
	)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}
