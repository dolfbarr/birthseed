package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"birthseed/internal/kernel"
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
	innerW := clampInt(width-6, 56, 100)
	innerH := clampInt(height-8, 10, 24)

	var lines []string
	lines = append(lines, m.Theme.PanelTitle.Render(ClampLine(m.tr("ui.timeline_mgr.title"), innerW)))
	lines = append(lines, m.Theme.RuleLine(innerW))

	listStartLine := -1
	var rowStart, rowEnd int
	if len(m.TimelineManagerEntries) == 0 {
		lines = append(lines, m.Theme.Muted.Render(ClampLine(m.tr("ui.timeline_mgr.empty"), innerW)))
	} else {
		listH := maxInt(innerH-6, 4)
		rowStart = clampInt(m.TimelineManagerCursor-listH/2, 0, maxInt(len(m.TimelineManagerEntries)-listH, 0))
		rowEnd = minInt(rowStart+listH, len(m.TimelineManagerEntries))
		listStartLine = len(lines)
		for i := rowStart; i < rowEnd; i++ {
			tm := m.TimelineManagerEntries[i]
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
			row := cur + padRightCols(tm.Name, 24) + "  " + padRightCols(tickStr, 6) + "  " + padRightCols(seqStr, 9) + "  " + seedStr + badge
			lines = append(lines, st.Render(ClampLine(row, innerW)))
		}
	}

	lines = append(lines, m.Theme.RuleLine(innerW))
	lines = append(lines, m.Theme.Muted.Render(ClampLine(m.tr("ui.timeline_mgr.footer"), innerW)))
	boxW := minInt(innerW+6, width)
	box := m.Theme.RenderModalSurface(boxW, 1, 2, false, strings.Join(lines, "\n"))
	boxH := lipgloss.Height(box)
	ox := maxInt((width-lipgloss.Width(box))/2, 0)
	oy := maxInt((height-boxH)/2, 0)
	if listStartLine >= 0 {
		for i := rowStart; i < rowEnd; i++ {
			idx := i
			y := oy + 2 + listStartLine + (i - rowStart)
			m.addHit(ox+2, y, ox+boxW-3, y, func(mod *Model) tea.Cmd {
				mod.TimelineManagerCursor = idx
				return nil
			})
		}
	}
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}
