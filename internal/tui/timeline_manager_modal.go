package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/tui/kit"
)

// HasSavedTimelines reports whether an attached SQLite TimelineStore contains any resumable saved lives.
func (m *Model) HasSavedTimelines() bool {
	if m.TimelineStore == nil {
		return false
	}
	metas, err := m.TimelineStore.ListTimelines(context.Background())
	return err == nil && len(metas) > 0
}

// OpenTimelineManagerModal opens the persistent SQLite Timeline Branch Manager modal ([B] on Launch Screen).
func (m *Model) OpenTimelineManagerModal() {
	m.Playing = false
	m.TimelineManagerCursor = 0
	m.refreshTimelineManagerEntries()
	m.openModal("timeline_manager")
}

func (m *Model) refreshTimelineManagerEntries() {
	m.TimelineManagerEntries = nil
	if m.TimelineStore == nil {
		return
	}
	metas, err := m.TimelineStore.ListTimelines(context.Background())
	if err == nil {
		m.TimelineManagerEntries = metas
	}
	if m.TimelineManagerCursor >= len(m.TimelineManagerEntries) {
		m.TimelineManagerCursor = maxInt(len(m.TimelineManagerEntries)-1, 0)
	}
}

// ResumeSavedTimeline replays timelineID (or the most recently progressed saved timeline if empty)
// from TimelineStore into the live simulation client and enters active play.
func (m *Model) ResumeSavedTimeline(timelineID string) tea.Cmd {
	if m.TimelineStore == nil || m.client() == nil {
		m.SetToast(m.tr("ui.timeline_mgr.empty"), ToastWarning)
		return nil
	}
	ctx := context.Background()
	targetID := strings.TrimSpace(timelineID)
	if targetID == "" {
		metas, err := m.TimelineStore.ListTimelines(ctx)
		if err != nil || len(metas) == 0 {
			m.SetToast(m.tr("ui.timeline_mgr.empty"), ToastWarning)
			return nil
		}
		latest := metas[0]
		for _, cand := range metas[1:] {
			if cand.HeadTick > latest.HeadTick ||
				(cand.HeadTick == latest.HeadTick && cand.HeadSeq > latest.HeadSeq) ||
				(cand.HeadTick == latest.HeadTick && cand.HeadSeq == latest.HeadSeq && cand.CreatedAt > latest.CreatedAt) {
				latest = cand
			}
		}
		targetID = latest.ID
	}
	meta, err := m.client().ResumeTimelineFromArchive(ctx, m.TimelineStore, targetID)
	if err != nil {
		m.SetToast(m.client().FormatCommandError(m.Lang, err), ToastWarning)
		return nil
	}
	m.client().SetDisplayCurrency(m.DisplayCurrency)
	m.client().SetMeasurementUnits(m.MeasurementUnits)
	m.ActiveTimelineID = meta.ID
	m.cmdSeq = meta.HeadSeq
	m.Timelines = []TimelineBranch{{
		ID:           meta.ID,
		Name:         meta.Name,
		ParentID:     meta.ParentID,
		ForkTick:     meta.ForkTick,
		HeadTick:     meta.HeadTick,
		HeadSeq:      meta.HeadSeq,
		HeadChronSeq: meta.HeadChronSeq,
	}}
	m.viewCache = nil
	m.ClearModals()
	m.ActiveTab = TabDesk
	m.JournalScroll = 0
	m.SetToast(fmt.Sprintf("%s: %s (t%d)", m.tr("ui.timeline_mgr.resumed"), meta.Name, meta.HeadTick), ToastInfo)
	return nil
}

func (m *Model) handleTimelineManagerKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		m.CloseModal("timeline_manager")
		return m, nil
	case "up", "k":
		if m.TimelineManagerCursor > 0 {
			m.TimelineManagerCursor--
		}
	case "down", "j":
		if m.TimelineManagerCursor+1 < len(m.TimelineManagerEntries) {
			m.TimelineManagerCursor++
		}
	case "enter":
		if m.TimelineManagerCursor >= 0 && m.TimelineManagerCursor < len(m.TimelineManagerEntries) {
			id := m.TimelineManagerEntries[m.TimelineManagerCursor].ID
			return m, m.ResumeSavedTimeline(id)
		}
	}
	return m, nil
}

// RenderTimelineManagerModal renders the persistent SQLite saved timeline manager modal.
func (m *Model) RenderTimelineManagerModal(width, height int) string {
	m.clearHits()
	fm := kit.ComputeModalFrame(width, height, 100, 78)
	innerW := fm.InnerW

	closeBtn := m.tr("ui.tui.close_esc")
	hdrLine := m.Theme.JoinLeftRight(
		m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.timeline_mgr.title"), maxInt(innerW-ansi.StringWidth(closeBtn)-2, 12), m.Theme.ASCII)),
		m.Theme.Muted.Render(closeBtn),
		innerW,
	)

	buildBody := func(w int) ([]string, []PaneHit) {
		if len(m.TimelineManagerEntries) == 0 {
			return []string{m.Theme.Muted.Render(ClampLine(m.tr("ui.timeline_mgr.empty"), w))}, nil
		}
		nameW := 24
		if w < 78 {
			nameW = 18
		}
		b := make([]string, 0, len(m.TimelineManagerEntries))
		hits := make([]PaneHit, 0, len(m.TimelineManagerEntries))
		for i, tm := range m.TimelineManagerEntries {
			cur := "  "
			st := m.Theme.Value
			if i == m.TimelineManagerCursor {
				cur = "> "
				st = m.Theme.Selected
			}
			badge := ""
			if tm.IsIronman {
				badge += " [" + m.tr("ui.tui.ironman_short") + "]"
			}
			if tm.ScenarioID != "" {
				scenLbl := m.tr("modern.scenario." + tm.ScenarioID + ".name")
				if scenLbl == "" || strings.HasPrefix(scenLbl, "[missing:") || scenLbl == "modern.scenario."+tm.ScenarioID+".name" {
					scenLbl = tm.ScenarioID
				}
				badge += " [" + scenLbl + "]"
			}
			tickStr := m.trParams("ui.tui.timeline_meta_tick", map[string]kernel.ParamValue{"N": kernel.IntParam(int64(tm.HeadTick))})
			seqStr := m.trParams("ui.tui.timeline_meta_seq", map[string]kernel.ParamValue{"N": kernel.StrParam(fmt.Sprintf("%d", tm.HeadSeq))})
			seedStr := m.trParams("ui.tui.timeline_meta_seed", map[string]kernel.ParamValue{"N": kernel.StrParam(fmt.Sprintf("%d", tm.Seed))})
			row := cur + padRightCols(tm.Name, nameW) + "  " + padRightCols(tickStr, 6) + "  " + padRightCols(seqStr, 9) + "  " + seedStr + badge
			idx := i
			hits = append(hits, PaneHit{
				LineIdx: len(b),
				X1:      0,
				X2:      maxInt(w-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.TimelineManagerCursor = idx
					return nil
				},
			})
			b = append(b, st.Render(ClampLine(row, w)))
		}
		return b, hits
	}

	topLines := []string{
		hdrLine,
		m.Theme.RuleLine(innerW),
	}
	bottomLines := []string{
		m.Theme.RuleLine(innerW),
		m.Theme.Muted.Render(ClampLine(m.tr("ui.timeline_mgr.footer"), innerW)),
	}
	maxBodyH := maxInt(fm.MaxBodyH-len(topLines)-len(bottomLines), 4)
	bodyLines, paneHits := buildBody(innerW)
	if len(bodyLines) > maxBodyH && innerW >= 8 {
		bodyLines, paneHits = buildBody(innerW - 1)
	}
	bodyH := clampInt(len(bodyLines), 1, maxBodyH)
	reqOff := m.paneOffset("timeline_mgr_body")
	if len(m.TimelineManagerEntries) > 0 {
		cur := clampInt(m.TimelineManagerCursor, 0, len(m.TimelineManagerEntries)-1)
		reqOff = m.ensureCursorVisible("timeline_mgr_body", cur, cur, cur, bodyH)
	}
	paneRendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "timeline_mgr_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("timeline_mgr_body", actOff)

	lines := make([]string, 0, len(topLines)+bodyH+len(bottomLines))
	lines = append(lines, topLines...)
	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, bottomLines...)

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	closeW := ansi.StringWidth(closeBtn)
	m.addHit(startX+maxInt(innerW-closeW, 0), startY, minInt(startX+innerW-1, width-1), startY, func(mod *Model) tea.Cmd {
		return mod.closeModal("timeline_manager")
	})
	m.registerPaneHits(startX, startY+paneRelY, relHits)
	m.registerPaneRect("timeline_mgr_body", startX, startY+paneRelY, minInt(startX+innerW-1, width-1), minInt(startY+paneRelY+bodyH-1, height-1), maxOff)
	return m.Theme.ClampFrame(placed, width, height)
}
