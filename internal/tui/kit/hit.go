package kit

import tea "github.com/charmbracelet/bubbletea"

// HitRegion maps an inclusive terminal cell rectangle to a click handler.
type HitRegion struct {
	X1, Y1 int
	X2, Y2 int
	Action func() tea.Cmd
}

// HitRegistry stores active clickable regions for the current frame in draw order.
type HitRegistry struct {
	regions []HitRegion
}

// NewHitRegistry returns an initialized HitRegistry.
func NewHitRegistry() *HitRegistry {
	return &HitRegistry{}
}

// Clear drops all registered hitboxes.
func (r *HitRegistry) Clear() {
	if r == nil {
		return
	}
	r.regions = r.regions[:0]
}

// Add appends a valid clickable rectangle to r.
func (r *HitRegistry) Add(x1, y1, x2, y2 int, fn func() tea.Cmd) {
	if r == nil || fn == nil || x2 < x1 || y2 < y1 {
		return
	}
	r.regions = append(r.regions, HitRegion{X1: x1, Y1: y1, X2: x2, Y2: y2, Action: fn})
}

// AddClamped appends a rectangle clipped strictly inside [0, maxW-1] x [0, maxH-1].
func (r *HitRegistry) AddClamped(x1, y1, x2, y2, maxW, maxH int, fn func() tea.Cmd) {
	if r == nil || fn == nil || maxW <= 0 || maxH <= 0 {
		return
	}
	cx1 := MaxInt(x1, 0)
	cy1 := MaxInt(y1, 0)
	cx2 := MinInt(x2, maxW-1)
	cy2 := MinInt(y2, maxH-1)
	if cx2 < cx1 || cy2 < cy1 {
		return
	}
	r.regions = append(r.regions, HitRegion{X1: cx1, Y1: cy1, X2: cx2, Y2: cy2, Action: fn})
}

// Dispatch evaluates hitboxes in reverse draw order (topmost first) and executes the first match.
func (r *HitRegistry) Dispatch(x, y int) (tea.Cmd, bool) {
	if r == nil {
		return nil, false
	}
	for i := len(r.regions) - 1; i >= 0; i-- {
		reg := r.regions[i]
		if x >= reg.X1 && x <= reg.X2 && y >= reg.Y1 && y <= reg.Y2 {
			if reg.Action == nil {
				return nil, true
			}
			return reg.Action(), true
		}
	}
	return nil, false
}

// Len returns the number of registered hitboxes.
func (r *HitRegistry) Len() int {
	if r == nil {
		return 0
	}
	return len(r.regions)
}

// Regions returns a copy of registered hitboxes.
func (r *HitRegistry) Regions() []HitRegion {
	if r == nil || len(r.regions) == 0 {
		return nil
	}
	out := make([]HitRegion, len(r.regions))
	copy(out, r.regions)
	return out
}

// PaneRect records the screen-space bounds of a scrollable pane for pointer-targeted wheel scrolling.
type PaneRect struct {
	ID        string
	X1, Y1    int
	X2, Y2    int
	MaxOffset int
}

// ScrollTracker maintains pane offsets, max offsets, active pane screen bounds,
// and last-known cursor indices to prevent wheel-vs-cursor auto-scroll snap fights.
type ScrollTracker struct {
	Offsets     map[string]int
	MaxOffsets  map[string]int
	LastCursors map[string]int
	LastViewH   map[string]int
	Rects       []PaneRect
}

// NewScrollTracker allocates an empty ScrollTracker.
func NewScrollTracker() *ScrollTracker {
	return &ScrollTracker{
		Offsets:     make(map[string]int),
		MaxOffsets:  make(map[string]int),
		LastCursors: make(map[string]int),
		LastViewH:   make(map[string]int),
	}
}

// Offset returns the current scroll offset for pane id.
func (s *ScrollTracker) Offset(id string) int {
	if s == nil || s.Offsets == nil {
		return 0
	}
	return s.Offsets[id]
}

// SetOffset clamps off >= 0 and stores it for pane id.
func (s *ScrollTracker) SetOffset(id string, off int) {
	if s == nil || id == "" {
		return
	}
	if s.Offsets == nil {
		s.Offsets = make(map[string]int)
	}
	if off < 0 {
		off = 0
	}
	s.Offsets[id] = off
}

// MaxOffset returns the last registered MaxOffset for pane id.
func (s *ScrollTracker) MaxOffset(id string) int {
	if s == nil || s.MaxOffsets == nil {
		return 0
	}
	return s.MaxOffsets[id]
}

// Scroll adjusts pane id offset by delta clamped within [0, maxOffset].
func (s *ScrollTracker) Scroll(id string, delta, maxOffset int) int {
	if s == nil {
		return 0
	}
	if maxOffset <= 0 {
		s.SetOffset(id, 0)
		return 0
	}
	next := ClampInt(s.Offset(id)+delta, 0, maxOffset)
	s.SetOffset(id, next)
	return next
}

// ClearRects clears screen-space pane bounds before frame re-render.
func (s *ScrollTracker) ClearRects() {
	if s == nil {
		return
	}
	s.Rects = s.Rects[:0]
}

// RegisterRect records screen-space bounds and maxOffset for pane id.
func (s *ScrollTracker) RegisterRect(id string, x1, y1, x2, y2, maxOffset int) {
	if s == nil || id == "" || x2 < x1 || y2 < y1 {
		return
	}
	if s.MaxOffsets == nil {
		s.MaxOffsets = make(map[string]int)
	}
	mo := MaxInt(maxOffset, 0)
	s.MaxOffsets[id] = mo
	s.Rects = append(s.Rects, PaneRect{
		ID:        id,
		X1:        x1,
		Y1:        y1,
		X2:        x2,
		Y2:        y2,
		MaxOffset: mo,
	})
}

// HitRect finds the topmost registered scrollable pane under terminal coordinate (x, y).
func (s *ScrollTracker) HitRect(x, y int) (PaneRect, bool) {
	if s == nil {
		return PaneRect{}, false
	}
	for i := len(s.Rects) - 1; i >= 0; i-- {
		pr := s.Rects[i]
		if pr.MaxOffset > 0 && x >= pr.X1 && x <= pr.X2 && y >= pr.Y1 && y <= pr.Y2 {
			return pr, true
		}
	}
	return PaneRect{}, false
}

// EnsureCursorVisible scrolls pane id so [targetStart, targetEnd] is visible inside viewH
// ONLY when cursor differs from the last recorded cursor for id (or id has not been tracked yet).
// This preserves independent mouse-wheel scroll position until keyboard navigation moves the cursor.
func (s *ScrollTracker) EnsureCursorVisible(id string, cursor, targetStart, targetEnd, viewH int) int {
	if s == nil || id == "" {
		return 0
	}
	off := s.Offset(id)
	if viewH <= 0 {
		return off
	}
	if s.LastCursors == nil {
		s.LastCursors = make(map[string]int)
	}
	if s.LastViewH == nil {
		s.LastViewH = make(map[string]int)
	}
	prev, seen := s.LastCursors[id]
	prevH, seenH := s.LastViewH[id]
	if !seen || prev != cursor || !seenH || prevH != viewH {
		if targetStart < off {
			off = MaxInt(targetStart, 0)
		} else if targetEnd >= off+viewH {
			off = MaxInt(targetEnd-viewH+1, 0)
		}
		s.SetOffset(id, off)
		s.LastCursors[id] = cursor
		s.LastViewH[id] = viewH
	}
	return off
}

// ResetExcept deletes scroll offsets, max offsets, and tracked cursors for all pane IDs not in keep.
func (s *ScrollTracker) ResetExcept(keep map[string]bool) {
	if s == nil {
		return
	}
	for id := range s.Offsets {
		if !keep[id] {
			delete(s.Offsets, id)
		}
	}
	for id := range s.MaxOffsets {
		if !keep[id] {
			delete(s.MaxOffsets, id)
		}
	}
	for id := range s.LastViewH {
		if !keep[id] {
			delete(s.LastViewH, id)
		}
	}
	for id := range s.LastCursors {
		if !keep[id] {
			delete(s.LastCursors, id)
		}
	}
}
