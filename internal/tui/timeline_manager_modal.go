package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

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
		m.TimelineManagerCursor = max(len(m.TimelineManagerEntries)-1, 0)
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

	var lines []string
	var hits []modalHitSpec
	m.appendModalCloseHeader(m.tr("ui.timeline_mgr.title"), func(mod *Model) tea.Cmd { return mod.closeModal("timeline_manager") }, innerW, &lines, &hits)
	lines = append(lines, m.Theme.RuleLine(innerW))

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
				X2:      max(w-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.TimelineManagerCursor = idx
					return nil
				},
			})
			b = append(b, st.Render(ClampLine(row, w)))
		}
		return b, hits
	}

	bottomLines := []string{
		m.Theme.RuleLine(innerW),
		m.Theme.Muted.Render(ClampLine(m.tr("ui.timeline_mgr.footer"), innerW)),
	}
	maxBodyH := max(fm.MaxBodyH-len(lines)-len(bottomLines), 4)
	bodyLines, paneHits := buildBody(innerW)
	if len(bodyLines) > maxBodyH && innerW >= 8 {
		bodyLines, paneHits = buildBody(innerW - 1)
	}
	bodyH := kit.ClampInt(len(bodyLines), 1, maxBodyH)
	selStart, selEnd, cur := -1, -1, 0
	if len(m.TimelineManagerEntries) > 0 {
		cur = kit.ClampInt(m.TimelineManagerCursor, 0, len(m.TimelineManagerEntries)-1)
		selStart, selEnd = cur, cur
	}
	pane := m.renderModalScrollBodyRange("timeline_mgr_body", innerW, bodyH, cur, selStart, selEnd, bodyLines, paneHits, &lines)
	lines = append(lines, bottomLines...)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}
