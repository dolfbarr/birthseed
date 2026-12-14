package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"worldline/internal/tui/kit"
)

// PaneHit describes a clickable line band inside a scrollable pane in pre-scroll content line coordinates.
type PaneHit struct {
	LineIdx int
	X1      int
	X2      int
	Target  func(*Model) tea.Cmd
}

// PaneRect records the screen-space bounds of a scrollable pane for pointer-targeted wheel scrolling.
type PaneRect = kit.PaneRect

// ScrollablePane configures a vertical viewport-backed pane with optional minimal scroll rail and hit-box translation.
type ScrollablePane struct {
	ID       string
	Width    int
	Height   int
	Lines    []string
	Hits     []PaneHit
	Offset   int
	ShowRail bool
}

var basePaneAllowlist = map[string]bool{
	"desk_char":        true,
	"desk_story":       true,
	"desk_news":        true,
	"career_profile":   true,
	"biz_owned":        true,
	"biz_launch":       true,
	"markets_equities": true,
	"markets_bonds":    true,
	"easy_portfolio":   true,
	"easy_funds":       true,
	"items_owned":      true,
	"items_catalog":    true,
	"cashflow_in":      true,
	"cashflow_out":     true,
	"social_contacts":  true,
	"world_cities":     true,
	"world_macro":      true,
	"inspect_drawer":   true,
}

// RenderScrollablePane renders p through kit.RenderScrollablePane and translates hits into clickRegion coordinates.
func RenderScrollablePane(p ScrollablePane, th Theme) (rendered string, relHits []clickRegion, maxOffset int, actualOffset int) {
	kHits := make([]kit.PaneHit, len(p.Hits))
	for i, h := range p.Hits {
		tgt := h.Target
		kHits[i] = kit.PaneHit{
			LineIdx: h.LineIdx,
			X1:      h.X1,
			X2:      h.X2,
			Target: func() tea.Cmd {
				if tgt == nil {
					return nil
				}
				return tgt(nil)
			},
		}
	}
	rendered, hitRegs, maxOffset, actualOffset := kit.RenderScrollablePane(kit.ScrollablePane{
		ID:       p.ID,
		Width:    p.Width,
		Height:   p.Height,
		Lines:    p.Lines,
		Hits:     kHits,
		Offset:   p.Offset,
		ShowRail: p.ShowRail,
	}, th)

	// Re-bind Model-taking callbacks using original p.Hits indices where lines match visible window.
	if len(hitRegs) > 0 {
		relHits = make([]clickRegion, 0, len(hitRegs))
		vi := 0
		for _, h := range p.Hits {
			if h.Target == nil {
				continue
			}
			if h.LineIdx < actualOffset || h.LineIdx >= actualOffset+p.Height {
				continue
			}
			if vi < len(hitRegs) {
				hr := hitRegs[vi]
				vi++
				relHits = append(relHits, clickRegion{
					X1:     hr.X1,
					Y1:     hr.Y1,
					X2:     hr.X2,
					Y2:     hr.Y2,
					Action: h.Target,
				})
			}
		}
	}
	return rendered, relHits, maxOffset, actualOffset
}

func (m *Model) ensureTracker() *kit.ScrollTracker {
	if m.scrollTracker == nil {
		m.scrollTracker = kit.NewScrollTracker()
	}
	return m.scrollTracker
}

func (m *Model) paneOffset(id string) int {
	if m.PaneScroll == nil {
		return 0
	}
	return m.PaneScroll[id]
}

func (m *Model) setPaneOffset(id string, off int) {
	if id == "" {
		return
	}
	if m.PaneScroll == nil {
		m.PaneScroll = make(map[string]int)
	}
	if off < 0 {
		off = 0
	}
	m.PaneScroll[id] = off
	m.ensureTracker().SetOffset(id, off)
}

func (m *Model) scrollPane(id string, delta, maxOffset int) int {
	if maxOffset <= 0 {
		m.setPaneOffset(id, 0)
		return 0
	}
	next := clampInt(m.paneOffset(id)+delta, 0, maxOffset)
	m.setPaneOffset(id, next)
	return next
}

func (m *Model) ensureCursorVisible(id string, cursor, targetStart, targetEnd, viewH int) int {
	st := m.ensureTracker()
	st.SetOffset(id, m.paneOffset(id))
	next := st.EnsureCursorVisible(id, cursor, targetStart, targetEnd, viewH)
	m.setPaneOffset(id, next)
	return next
}

func (m *Model) resetModalPaneScrolls() {
	m.ensureTracker().ResetExcept(basePaneAllowlist)
	for id := range m.PaneScroll {
		if !basePaneAllowlist[id] {
			delete(m.PaneScroll, id)
		}
	}
	for id := range m.paneMaxOffsets {
		if !basePaneAllowlist[id] && !startsWith(id, "__cur_") {
			delete(m.paneMaxOffsets, id)
		}
		if id == "__cur_bond" || id == "__cur_end_heir" || startsWith(id, "__cur_modal_") {
			delete(m.paneMaxOffsets, id)
		}
	}
}

func startsWith(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func (m *Model) registerPaneHits(originX, originY int, relHits []clickRegion) {
	for _, h := range relHits {
		m.addHit(originX+h.X1, originY+h.Y1, originX+h.X2, originY+h.Y2, h.Action)
	}
}

func (m *Model) registerPaneRect(id string, x1, y1, x2, y2, maxOffset int) {
	if id == "" || x2 < x1 || y2 < y1 {
		return
	}
	if m.paneMaxOffsets == nil {
		m.paneMaxOffsets = make(map[string]int)
	}
	m.paneMaxOffsets[id] = maxInt(maxOffset, 0)
	m.paneRects = append(m.paneRects, PaneRect{
		ID:        id,
		X1:        x1,
		Y1:        y1,
		X2:        x2,
		Y2:        y2,
		MaxOffset: maxInt(maxOffset, 0),
	})
	m.ensureTracker().RegisterRect(id, x1, y1, x2, y2, maxOffset)
}

func (m *Model) maxOffsetForPane(id string) int {
	if m.paneMaxOffsets == nil {
		return 0
	}
	return m.paneMaxOffsets[id]
}
