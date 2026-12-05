package tui

import (
	"math"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// PaneHit describes a clickable line band inside a scrollable pane in pre-scroll content line coordinates.
type PaneHit struct {
	LineIdx int
	X1      int
	X2      int
	Target  func(*Model) tea.Cmd
}

// PaneRect records the screen-space bounds of a scrollable pane for pointer-targeted wheel scrolling.
type PaneRect struct {
	ID        string
	X1, Y1    int
	X2, Y2    int
	MaxOffset int
}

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

// RenderScrollablePane renders p through bubbles/viewport, appends a minimal 1-cell scroll rail when overflowing,
// and translates visible PaneHit entries to pane-relative clickRegion coordinates.
func RenderScrollablePane(p ScrollablePane, th Theme) (rendered string, relHits []clickRegion, maxOffset int, actualOffset int) {
	if p.Width <= 0 || p.Height <= 0 {
		return "", nil, 0, 0
	}
	totalLines := len(p.Lines)
	maxOffset = maxInt(totalLines-p.Height, 0)
	actualOffset = clampInt(p.Offset, 0, maxOffset)

	showRail := maxOffset > 0 && p.ShowRail && p.Width >= 6
	contentW := p.Width
	if showRail {
		contentW = p.Width - 1
	}

	clamped := make([]string, totalLines)
	for i, ln := range p.Lines {
		clamped[i] = ClampLine(ln, contentW)
	}

	vp := viewport.New(contentW, p.Height)
	vp.SetContent(strings.Join(clamped, "\n"))
	vp.SetYOffset(actualOffset)
	viewLines := strings.Split(vp.View(), "\n")
	for len(viewLines) < p.Height {
		viewLines = append(viewLines, "")
	}
	if len(viewLines) > p.Height {
		viewLines = viewLines[:p.Height]
	}

	if showRail {
		thumbH := maxInt(int(math.Round(float64(p.Height*p.Height)/float64(maxInt(totalLines, 1)))), 1)
		if thumbH > p.Height {
			thumbH = p.Height
		}
		thumbTop := 0
		if maxOffset > 0 && p.Height > thumbH {
			thumbTop = int(math.Round(float64(actualOffset) * float64(p.Height-thumbH) / float64(maxOffset)))
		}
		trackChar := "│"
		thumbChar := "┃"
		if th.ASCII {
			trackChar = "|"
			thumbChar = "#"
		}
		trackStr := th.ScrollRail.Render(trackChar)
		thumbStr := th.ScrollThumb.Render(thumbChar)
		for r := 0; r < p.Height; r++ {
			glyph := trackStr
			if r >= thumbTop && r < thumbTop+thumbH {
				glyph = thumbStr
			}
			viewLines[r] = padRightExact(viewLines[r], contentW) + glyph
		}
	} else {
		for r := 0; r < p.Height; r++ {
			if ansi.StringWidth(viewLines[r]) > contentW {
				viewLines[r] = ClampLine(viewLines[r], contentW)
			}
		}
	}

	for _, h := range p.Hits {
		if h.Target == nil {
			continue
		}
		if h.LineIdx < actualOffset || h.LineIdx >= actualOffset+p.Height {
			continue
		}
		relY := h.LineIdx - actualOffset
		x1 := clampInt(h.X1, 0, maxInt(contentW-1, 0))
		x2 := h.X2
		if x2 <= 0 || x2 >= contentW {
			x2 = maxInt(contentW-1, 0)
		}
		x2 = clampInt(x2, x1, maxInt(contentW-1, 0))
		relHits = append(relHits, clickRegion{
			X1:     x1,
			Y1:     relY,
			X2:     x2,
			Y2:     relY,
			Action: h.Target,
		})
	}

	return strings.Join(viewLines, "\n"), relHits, maxOffset, actualOffset
}

func padRightExact(s string, width int) string {
	w := ansi.StringWidth(s)
	if w > width {
		return ClampLine(s, width)
	}
	if w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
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

func (m *Model) resetModalPaneScrolls() {
	if m.PaneScroll == nil {
		return
	}
	for _, id := range []string{"preview_body", "edu_body", "journal_graph_events", "timeline_diff", "life_dossier", "inspect_drawer"} {
		delete(m.PaneScroll, id)
	}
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
}

func (m *Model) maxOffsetForPane(id string) int {
	if m.paneMaxOffsets == nil {
		return 0
	}
	return m.paneMaxOffsets[id]
}
