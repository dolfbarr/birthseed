package tui

import (
	"encoding/json"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/tui/kit"
)

// OpenActiveProcessesModal opens the persisted engine-backed In-Progress Processes viewer (UP-68).
func (m *Model) OpenActiveProcessesModal() {
	m.pauseForModal()
	m.openModal("active_processes")
	m.ActiveProcNotice = ""
	procs := m.queryActiveProcesses()
	m.ActiveProcCursor = clampInt(m.ActiveProcCursor, 0, maxInt(len(procs)-1, 0))
	m.setPaneOffset("active_proc_body", 0)
}

func (m *Model) routeToActiveProcessTab(proc wire.ActiveProcessDTO) {
	switch proc.RouteTab {
	case "life:career":
		m.ActiveTab = TabCareer
		m.MoneySubTab = moneySubJobs
	case "life:education":
		m.ActiveTab = TabCareer
		m.MoneySubTab = moneySubJobs
	case "life:housing", "life:sanctuary":
		m.ActiveTab = TabDesk
		m.OpenHousingModal()
		return
	case "money:business", "money:businesses":
		m.ActiveTab = TabBusiness
		m.MoneySubTab = moneySubBusiness
	case "world:mobility", "world:atlas":
		m.ActiveTab = TabWorld
		m.WorldSubTab = worldSubWorld
	case "people:secrets":
		m.OpenSecretsModal()
		return
	case "people:kinship", "people:social":
		m.ActiveTab = TabSocial
		m.WorldSubTab = worldSubPeople
	default:
		m.ActiveTab = TabDesk
	}
	m.markActiveTabPanelsSeen()
}

func (m *Model) cancelActiveProcess(proc wire.ActiveProcessDTO) tea.Cmd {
	ru := m.Lang == "ru"
	if !proc.Cancellable || proc.CancelCmd == "" {
		m.ActiveProcNotice = pickLang(ru, "This ongoing process cannot be canceled directly.", "Этот процесс нельзя отменить напрямую.")
		return nil
	}
	var payload json.RawMessage
	if len(proc.CancelPayload) > 0 {
		raw, err := json.Marshal(proc.CancelPayload)
		if err == nil {
			payload = raw
		}
	}
	env := kernel.CommandEnvelope{Type: proc.CancelCmd, Payload: payload}
	if m.client() == nil {
		return nil
	}
	prev := m.client().Preview(m.Lang, env)
	if !prev.Valid {
		m.ActiveProcNotice = prev.ErrorText
		if m.ActiveProcNotice == "" {
			m.ActiveProcNotice = pickLang(ru, "Cannot cancel this process right now.", "Сейчас нельзя отменить этот процесс.")
		}
		return nil
	}
	m.popModal("active_processes")
	m.ActiveProcNotice = ""
	return m.queuePreview(env)
}

func (m *Model) handleActiveProcessesModalKey(key string) (tea.Model, tea.Cmd) {
	procs := m.queryActiveProcesses()
	m.ActiveProcCursor = clampInt(m.ActiveProcCursor, 0, maxInt(len(procs)-1, 0))
	switch key {
	case "esc", "o":
		m.popModal("active_processes")
		m.ActiveProcNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "up", "k":
		if m.ActiveProcCursor > 0 {
			m.ActiveProcCursor--
			m.ActiveProcNotice = ""
		}
	case "down", "j":
		if m.ActiveProcCursor+1 < len(procs) {
			m.ActiveProcCursor++
			m.ActiveProcNotice = ""
		}
	case "enter":
		if len(procs) > 0 {
			sel := procs[m.ActiveProcCursor]
			m.popModal("active_processes")
			m.ActiveProcNotice = ""
			m.routeToActiveProcessTab(sel)
			return m, m.maybeResumeAutoPlay()
		}
	case "x", "backspace":
		if len(procs) > 0 {
			return m, m.cancelActiveProcess(procs[m.ActiveProcCursor])
		}
	}
	return m, nil
}

// RenderActiveProcessesModal renders the real persisted In-Progress Processes viewer (UP-68).
func (m *Model) RenderActiveProcessesModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	procs := m.queryActiveProcesses()
	m.ActiveProcCursor = clampInt(m.ActiveProcCursor, 0, maxInt(len(procs)-1, 0))

	fm := kit.ComputeModalFrame(width, height, 92, 76)
	innerW := fm.InnerW
	title := fmt.Sprintf("%s (%d)", pickLang(ru, "In Progress", "В процессе"), len(procs))
	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	hdrLine := m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(TruncateTail(title, maxInt(innerW-ansi.StringWidth(closeBtn)-2, 12), m.Theme.ASCII)), m.Theme.Muted.Render(closeBtn), innerW)

	buildBody := func(w int) ([]string, []PaneHit) {
		var b []string
		var hits []PaneHit
		if len(procs) == 0 {
			b = append(b, WrapStyledLines(pickLang(ru,
				"No multi-month processes are currently in progress. Degrees, interviews, renovations, R&D, passion projects, and visas appear here automatically.",
				"Сейчас нет активных длительных процессов. Обучение, собеседования, ремонты, НИОКР, проекты мечты и визы отображаются здесь автоматически."), w, m.Theme.Muted)...)
			return b, hits
		}
		for i, p := range procs {
			sel := i == m.ActiveProcCursor
			prefix := "  "
			if sel {
				prefix = "> "
			}
			progTxt := fmt.Sprintf("%d/%d%s", p.MonthsElapsed, maxInt(p.MonthsTotal, 1), pickLang(ru, "m", "м"))
			etaTxt := ""
			if p.ETADate != "" {
				etaTxt = " · " + p.ETADate
			}
			cancelTag := ""
			if p.Cancellable {
				cancelTag = pickLang(ru, " [X:Cancel]", " [X:Отмена]")
			}
			right := progTxt + etaTxt + cancelTag
			leftCap := maxInt(w-ansi.StringWidth(right)-2, 14)
			left := TruncateTail(prefix+p.Title, leftCap, m.Theme.ASCII)
			line := ClampLine(joinLeftRightOpt(left, right, w, m.Theme.ASCII), w)
			st := m.Theme.Value
			if sel {
				st = m.Theme.Selected
			}
			y1 := len(b)
			b = append(b, st.Render(line))
			pct := 0.0
			if p.MonthsTotal > 0 {
				pct = float64(p.MonthsElapsed) / float64(p.MonthsTotal)
			}
			meter := RenderMeter(pct, clampInt(w/4, 8, 18), m.Theme, "positive")
			domLbl := canonicalDomainLabel(p.Domain, p.Domain, ru)
			sub := fmt.Sprintf("    %s  %s", meter, m.Theme.Muted.Render(domLbl))
			if p.Subtitle != "" {
				sub += m.Theme.Muted.Render(" · " + p.Subtitle)
			}
			b = append(b, ClampLine(sub, w))
			y2 := len(b) - 1
			idxCopy := i
			for ly := y1; ly <= y2; ly++ {
				hits = append(hits, PaneHit{
					LineIdx: ly, X1: 0, X2: maxInt(w-1, 0),
					Target: func(mod *Model) tea.Cmd {
						mod.ActiveProcCursor = idxCopy
						mod.ActiveProcNotice = ""
						return nil
					},
				})
			}
		}
		return b, hits
	}

	noticeLines := 0
	if m.ActiveProcNotice != "" {
		noticeLines = 1
	}
	bodyH := clampInt(fm.MaxBodyH-5-noticeLines, 4, 16)
	bodyLines, pHits := buildBody(innerW)
	if len(bodyLines) > bodyH && innerW >= 8 {
		bodyLines, pHits = buildBody(innerW - 1)
	}
	rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "active_proc_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    bodyLines,
		Hits:     pHits,
		Offset:   m.paneOffset("active_proc_body"),
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("active_proc_body", actOff)

	lines := []string{hdrLine, m.Theme.RuleLine(innerW)}
	paneRelY := len(lines)
	lines = append(lines, strings.Split(rendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.ActiveProcNotice != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.ActiveProcNotice, innerW)))
	}
	foot := pickLang(ru, "[Enter] Open View · [X] Cancel (if cancellable) · [Esc] Close", "[Enter] Перейти · [X] Отменить (если доступно) · [Esc] Закрыть")
	lines = append(lines, m.Theme.Footer.Render(FitWidth(foot, innerW)))

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	closeW := ansi.StringWidth(closeBtn)
	m.addHit(startX+maxInt(innerW-closeW, 0), startY, minInt(startX+innerW-1, width-1), startY, func(mod *Model) tea.Cmd {
		_, cmd := mod.handleActiveProcessesModalKey("esc")
		return cmd
	})
	m.registerPaneHits(startX, startY+paneRelY, relHits)
	m.registerPaneRect("active_proc_body", startX, startY+paneRelY, minInt(startX+innerW-1, width-1), minInt(startY+paneRelY+bodyH-1, height-1), maxOff)
	return ClampFrame(placed, width, height)
}
