package kit

import (
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// ModalActionKind describes the lifecycle transition requested by a Modal's key handler.
type ModalActionKind int

const (
	ModalContinue ModalActionKind = iota
	ModalClose
	ModalMinimize
	ModalQuit
)

// ModalAction is returned by Modal.HandleKey to drive ModalStack transitions.
type ModalAction struct {
	Kind ModalActionKind
	Cmd  tea.Cmd
}

// ModalContext supplies viewport dimensions and active theme/locale metadata to Modal input handlers.
type ModalContext struct {
	Width  int
	Height int
	Lang   string
	Theme  Theme
	Icons  IconSet
}

// RenderContext supplies layout dimensions, theme, hitboxes, scroll tracker, and toast to Modal.Render.
type RenderContext struct {
	Width  int
	Height int
	Lang   string
	Theme  Theme
	Icons  IconSet
	Hits   *HitRegistry
	Panes  *ScrollTracker
	Toast  Toast
}

// Modal defines the unified TUI overlay/dialog contract driven by ModalStack and MinimizedDock.
type Modal interface {
	ID() string
	Title(lang string) string
	Minimizable() bool
	IsBlockingClock() bool
	HandleKey(msg tea.KeyMsg, ctx *ModalContext) ModalAction
	HandleWheel(msg tea.MouseMsg, ctx *ModalContext) bool
	Render(w, h int, ctx *RenderContext) string
}

// ModalStack manages the active overlay Z-order (top of stack owns both top render and first input).
type ModalStack struct {
	stack        []Modal
	OnTransition func()
}

// NewModalStack returns an initialized ModalStack invoking onTransition on every stack change.
func NewModalStack(onTransition func()) *ModalStack {
	return &ModalStack{OnTransition: onTransition}
}

func (s *ModalStack) notify() {
	if s != nil && s.OnTransition != nil {
		s.OnTransition()
	}
}

// Push places m on top of the stack, deduplicating any prior entry with the same ID.
func (s *ModalStack) Push(m Modal) {
	if s == nil || m == nil {
		return
	}
	id := m.ID()
	kept := make([]Modal, 0, len(s.stack)+1)
	for _, existing := range s.stack {
		if existing != nil && existing.ID() != id {
			kept = append(kept, existing)
		}
	}
	s.stack = append(kept, m)
	s.notify()
}

// PushSorted inserts m into the stack ordered by ascending priority (highest priority on top),
// deduplicating any prior entry with the same ID and invoking OnTransition once.
func (s *ModalStack) PushSorted(m Modal, priority func(string) int) {
	if s == nil || m == nil {
		return
	}
	if priority == nil {
		s.Push(m)
		return
	}
	id := m.ID()
	p := priority(id)
	kept := make([]Modal, 0, len(s.stack)+1)
	inserted := false
	for _, existing := range s.stack {
		if existing == nil || existing.ID() == id {
			continue
		}
		if !inserted && priority(existing.ID()) > p {
			kept = append(kept, m)
			inserted = true
		}
		kept = append(kept, existing)
	}
	if !inserted {
		kept = append(kept, m)
	}
	s.stack = kept
	s.notify()
}

// Pop removes and returns the topmost modal, returning nil when empty.
func (s *ModalStack) Pop() Modal {
	if s == nil || len(s.stack) == 0 {
		return nil
	}
	top := s.stack[len(s.stack)-1]
	s.stack = s.stack[:len(s.stack)-1]
	s.notify()
	return top
}

// PopByID removes and returns the modal matching id if present.
func (s *ModalStack) PopByID(id string) Modal {
	if s == nil || len(s.stack) == 0 || id == "" {
		return nil
	}
	var removed Modal
	kept := make([]Modal, 0, len(s.stack))
	for _, m := range s.stack {
		if m != nil && m.ID() == id {
			removed = m
			continue
		}
		kept = append(kept, m)
	}
	if removed != nil {
		s.stack = kept
		s.notify()
	}
	return removed
}

// Top returns the topmost active modal or nil when empty.
func (s *ModalStack) Top() Modal {
	if s == nil || len(s.stack) == 0 {
		return nil
	}
	return s.stack[len(s.stack)-1]
}

// Len returns the number of active stacked modals.
func (s *ModalStack) Len() int {
	if s == nil {
		return 0
	}
	return len(s.stack)
}

// Has reports whether a modal with id is currently on the stack.
func (s *ModalStack) Has(id string) bool {
	if s == nil || id == "" {
		return false
	}
	for _, m := range s.stack {
		if m != nil && m.ID() == id {
			return true
		}
	}
	return false
}

// Items returns a shallow slice copy of stacked modals in bottom-to-top order.
func (s *ModalStack) Items() []Modal {
	if s == nil || len(s.stack) == 0 {
		return nil
	}
	return slices.Clone(s.stack)
}

// Clear empties the stack and invokes OnTransition when non-empty.
func (s *ModalStack) Clear() {
	if s == nil || len(s.stack) == 0 {
		return
	}
	s.stack = nil
	s.notify()
}

// HasBlockingClock reports whether any stacked modal pauses simulation time.
func (s *ModalStack) HasBlockingClock() bool {
	if s == nil {
		return false
	}
	for _, m := range s.stack {
		if m != nil && m.IsBlockingClock() {
			return true
		}
	}
	return false
}

// MinimizedDock holds live minimized modal instances parked until reopened.
type MinimizedDock struct {
	items        []Modal
	OnTransition func()
}

// NewMinimizedDock returns an initialized MinimizedDock.
func NewMinimizedDock(onTransition func()) *MinimizedDock {
	return &MinimizedDock{OnTransition: onTransition}
}

func (d *MinimizedDock) notify() {
	if d != nil && d.OnTransition != nil {
		d.OnTransition()
	}
}

// Park prepends m to the dock, deduplicating any earlier entry with the same ID.
func (d *MinimizedDock) Park(m Modal) {
	if d == nil || m == nil {
		return
	}
	id := m.ID()
	kept := make([]Modal, 0, len(d.items))
	for _, cur := range d.items {
		if cur != nil && cur.ID() != id {
			kept = append(kept, cur)
		}
	}
	d.items = append([]Modal{m}, kept...)
	d.notify()
}

// Take removes and returns the docked modal at idx, or nil if out of range.
func (d *MinimizedDock) Take(idx int) Modal {
	if d == nil || idx < 0 || idx >= len(d.items) {
		return nil
	}
	taken := d.items[idx]
	d.items = append(d.items[:idx], d.items[idx+1:]...)
	d.notify()
	return taken
}

// TakeByID removes and returns the docked modal matching id, or nil if missing.
func (d *MinimizedDock) TakeByID(id string) Modal {
	if d == nil || id == "" {
		return nil
	}
	for i, cur := range d.items {
		if cur != nil && cur.ID() == id {
			return d.Take(i)
		}
	}
	return nil
}

// RemoveByID drops any docked modal matching id.
func (d *MinimizedDock) RemoveByID(id string) {
	_ = d.TakeByID(id)
}

// Items returns a shallow slice copy of docked modals.
func (d *MinimizedDock) Items() []Modal {
	if d == nil || len(d.items) == 0 {
		return nil
	}
	return slices.Clone(d.items)
}

// Len returns the count of docked modals.
func (d *MinimizedDock) Len() int {
	if d == nil {
		return 0
	}
	return len(d.items)
}

// Clear removes all docked modals.
func (d *MinimizedDock) Clear() {
	if d == nil || len(d.items) == 0 {
		return
	}
	d.items = nil
	d.notify()
}

// ModalFrameMetrics holds unified responsive dimensions and padding for modal dialogs.
type ModalFrameMetrics struct {
	Compact  bool
	BoxW     int
	InnerW   int
	MaxBodyH int
	PadV     int
	PadX     int
}

// ComputeModalFrame computes unified responsive modal sizing using the single compact breakpoint (<=25h or <96w).
func ComputeModalFrame(termW, termH, wideCap, compactCap int) ModalFrameMetrics {
	if wideCap <= 0 {
		wideCap = 86
	}
	if compactCap <= 0 {
		compactCap = MinInt(wideCap, 78)
	}
	compact := termH <= 25 || termW < 96
	padV, padX := 1, 2
	boxW := MinInt(termW-4, wideCap)
	if compact {
		padV, padX = 0, 1
		boxW = MinInt(termW-2, compactCap)
	}
	if boxW < 28 {
		boxW = MaxInt(termW-2, 20)
	}
	innerW := MaxInt(boxW-2-2*padX, 24)
	maxBodyH := MaxInt(termH-2-2*padV, 6)
	return ModalFrameMetrics{
		Compact:  compact,
		BoxW:     boxW,
		InnerW:   innerW,
		MaxBodyH: maxBodyH,
		PadV:     padV,
		PadX:     padX,
	}
}

// RenderModalBox frames content inside ModalBox/IntrBox with responsive padding, places it centered
// inside (termW, termH), and returns the exact content origin (startX, startY) for hitbox placement.
func RenderModalBox(content string, fm ModalFrameMetrics, termW, termH int, urgent bool, th Theme) (placed string, startX, startY, modalW, modalH int) {
	modal := th.RenderModalSurface(fm.BoxW, fm.PadV, fm.PadX, urgent, content)
	placed = lipgloss.Place(termW, termH, lipgloss.Center, lipgloss.Center, modal)
	modalW = lipgloss.Width(modal)
	modalH = lipgloss.Height(modal)
	startX = MaxInt((termW-modalW)/2, 0) + 1 + fm.PadX
	startY = MaxInt((termH-modalH)/2, 0) + 1 + fm.PadV
	return placed, startX, startY, modalW, modalH
}

// ModalShell configures the canonical shared frame compositor (title bar, rule, body, non-destructive toast, action bar).
type ModalShell struct {
	Title         string
	HeaderButtons []ActionButton
	BodyLines     []string
	Toast         Toast
	FooterButtons []ActionButton
	FooterRight   string
	WideCap       int
	CompactCap    int
	Urgent        bool
}

// RenderModalShell composes a centered modal frame with non-destructive toast slot and exact ActionBar hitboxes.
func RenderModalShell(shell ModalShell, termW, termH int, ctx *RenderContext) string {
	var th Theme
	if ctx != nil {
		th = ctx.Theme
	} else {
		th = NewTheme(false, true)
	}
	fm := ComputeModalFrame(termW, termH, shell.WideCap, shell.CompactCap)
	innerW := fm.InnerW

	type relHit struct {
		x1, y, x2 int
		fn        func() tea.Cmd
	}
	var pendingHits []relHit

	var headerRight string
	var hdrBtns []relHit
	if len(shell.HeaderButtons) > 0 {
		headerRight = RenderActionBar(shell.HeaderButtons, " ", innerW, th, func(x1, x2 int, fn func() tea.Cmd) {
			hdrBtns = append(hdrBtns, relHit{x1: x1, y: 0, x2: x2, fn: fn})
		})
	}
	rw := ansi.StringWidth(headerRight)
	titleLine := th.JoinLeftRight(th.PanelTitle.Render(shell.Title), headerRight, innerW)
	if rw > 0 {
		rightStart := MaxInt(innerW-rw, 0)
		for _, hb := range hdrBtns {
			pendingHits = append(pendingHits, relHit{
				x1: rightStart + hb.x1,
				y:  0,
				x2: MinInt(rightStart+hb.x2, innerW-1),
				fn: hb.fn,
			})
		}
	}

	lines := []string{
		th.ClampLine(titleLine, innerW),
		th.RuleLine(innerW),
	}
	lines = append(lines, shell.BodyLines...)

	if !shell.Toast.IsEmpty() {
		lines = append(lines, RenderToastBanner(shell.Toast, innerW, th))
	}

	if len(shell.FooterButtons) > 0 || shell.FooterRight != "" {
		lines = append(lines, th.RuleLine(innerW))
		footY := len(lines)
		rightW := ansi.StringWidth(shell.FooterRight)
		availLeft := innerW
		if rightW > 0 {
			availLeft = MaxInt(innerW-rightW-1, 4)
		}
		var barLeft string
		if len(shell.FooterButtons) > 0 {
			barLeft = RenderActionBar(shell.FooterButtons, "  ", availLeft, th, func(x1, x2 int, fn func() tea.Cmd) {
				pendingHits = append(pendingHits, relHit{
					x1: x1,
					y:  footY,
					x2: MinInt(x2, availLeft-1),
					fn: fn,
				})
			})
		}
		lines = append(lines, th.ClampLine(th.JoinLeftRight(barLeft, shell.FooterRight, innerW), innerW))
	}

	placed, startX, startY, _, _ := RenderModalBox(strings.Join(lines, "\n"), fm, termW, termH, shell.Urgent, th)
	if ctx != nil && ctx.Hits != nil {
		for _, h := range pendingHits {
			ctx.Hits.AddClamped(startX+h.x1, startY+h.y, startX+h.x2, startY+h.y, termW, termH, h.fn)
		}
	}
	return th.ClampFrame(placed, termW, termH)
}
