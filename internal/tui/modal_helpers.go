package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/tui/kit"
)

// modalHitSpec describes a modal-relative single-line clickable rectangle bound to a Model callback.
type modalHitSpec struct {
	relX, relY, w int
	cb            func(*Model) tea.Cmd
}

// modalActionBtn describes a clickable button in a modal action row or footer bar.
type modalActionBtn struct {
	label       string
	style       lipgloss.Style
	disabled    bool
	disabledTag string
	cb          func(*Model) tea.Cmd
}

// modalTabSpec describes a clickable tab item in a modal tab strip.
type modalTabSpec struct {
	label    string
	active   bool
	disabled bool
	cb       func(*Model) tea.Cmd
}

// modalScrollPaneSpec records a rendered scrollable pane's modal-relative layout and hitboxes for placement.
type modalScrollPaneSpec struct {
	paneID  string
	relX    int
	relY    int
	width   int
	height  int
	maxOff  int
	relHits []clickRegion
}

func noopModalAction() tea.Cmd { return nil }

// appendModalHeader appends a modal title line with an optional right-aligned [Tab: Min] button and hitbox.
func (m *Model) appendModalHeader(title string, minimizable bool, innerW int, lines *[]string, hits *[]modalHitSpec) {
	if !minimizable {
		*lines = append(*lines, m.Theme.PanelTitle.Render(TruncateTail(title, innerW, m.Theme.ASCII)))
		return
	}
	minBtn := m.tr("ui.dock.minimize_btn")
	minW := ansi.StringWidth(minBtn)
	relY := len(*lines)
	*lines = append(*lines, m.Theme.JoinLeftRight(
		m.Theme.PanelTitle.Render(TruncateTail(title, max(innerW-minW-2, 16), m.Theme.ASCII)),
		m.Theme.Badge.Render(minBtn),
		innerW,
	))
	*hits = append(*hits, modalHitSpec{
		relX: max(innerW-minW, 0),
		relY: relY,
		w:    minW,
		cb:   func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil },
	})
}

// appendModalHeaderRule appends a modal title header followed by a horizontal rule.
func (m *Model) appendModalHeaderRule(title string, minimizable bool, innerW int, lines *[]string, hits *[]modalHitSpec) {
	m.appendModalHeader(title, minimizable, innerW, lines, hits)
	*lines = append(*lines, m.Theme.RuleLine(innerW))
}

// appendModalCloseHeader appends a modal title line with a right-aligned [Esc: Close] button and hitbox.
func (m *Model) appendModalCloseHeader(title string, closeCB func(*Model) tea.Cmd, innerW int, lines *[]string, hits *[]modalHitSpec) {
	closeBtn := m.tr("ui.tui.close_esc")
	closeW := ansi.StringWidth(closeBtn)
	relY := len(*lines)
	*lines = append(*lines, m.Theme.JoinLeftRight(
		m.Theme.PanelTitle.Render(TruncateTail(title, max(innerW-closeW-2, 12), m.Theme.ASCII)),
		m.Theme.Muted.Render(closeBtn),
		innerW,
	))
	if closeCB != nil {
		*hits = append(*hits, modalHitSpec{
			relX: max(innerW-closeW, 0),
			relY: relY,
			w:    closeW,
			cb:   closeCB,
		})
	}
}

// renderModalScrollBodyRange renders a viewport-backed scrollable pane with explicit cursor visibility bounds,
// appends its lines into *lines, and returns the modalScrollPaneSpec for placeModalFrame.
func (m *Model) renderModalScrollBodyRange(
	paneID string,
	innerW, paneH, cursorKey, selStart, selEnd int,
	bodyLines []string,
	paneHits []PaneHit,
	lines *[]string,
) modalScrollPaneSpec {
	reqOff := m.paneOffset(paneID)
	if selStart >= 0 && selEnd >= selStart {
		reqOff = m.ensureCursorVisible(paneID, cursorKey, selStart, selEnd, paneH)
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       paneID,
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset(paneID, actOff)
	relY := len(*lines)
	*lines = append(*lines, strings.Split(paneRendered, "\n")...)
	return modalScrollPaneSpec{
		paneID:  paneID,
		relY:    relY,
		width:   innerW,
		height:  paneH,
		maxOff:  maxOff,
		relHits: relPaneHits,
	}
}

// renderModalScrollBody renders a viewport-backed scrollable pane tracking rowLines[cursor] when valid.
func (m *Model) renderModalScrollBody(
	paneID string,
	innerW, paneH, cursor int,
	rowLines []int,
	bodyLines []string,
	paneHits []PaneHit,
	lines *[]string,
) modalScrollPaneSpec {
	selStart, selEnd := -1, -1
	if cursor >= 0 && cursor < len(rowLines) {
		selStart, selEnd = rowLines[cursor], rowLines[cursor]
	}
	return m.renderModalScrollBodyRange(paneID, innerW, paneH, cursor, selStart, selEnd, bodyLines, paneHits, lines)
}

// appendModalScrollBody builds body content (re-building at innerW-1 when a scroll rail is needed)
// and appends the scrollable pane into *lines.
func (m *Model) appendModalScrollBody(
	paneID string,
	innerW, paneH, cursor int,
	build func(w int) ([]string, []PaneHit, []int),
	lines *[]string,
) modalScrollPaneSpec {
	bodyLines, paneHits, rowLines := build(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = build(innerW - 1)
	}
	return m.renderModalScrollBody(paneID, innerW, paneH, cursor, rowLines, bodyLines, paneHits, lines)
}

// appendModalPlainScrollBody builds a read-only scrollable pane (optionally clamping height to content)
// and appends it into *lines.
func (m *Model) appendModalPlainScrollBody(
	paneID string,
	innerW, maxBodyH int,
	clampHeight bool,
	build func(w int) []string,
	lines *[]string,
) modalScrollPaneSpec {
	bodyLines := build(innerW)
	if len(bodyLines) > maxBodyH && innerW >= 8 {
		bodyLines = build(innerW - 1)
	}
	paneH := maxBodyH
	if clampHeight {
		paneH = kit.ClampInt(len(bodyLines), 1, maxBodyH)
	}
	return m.renderModalScrollBody(paneID, innerW, paneH, -1, nil, bodyLines, nil, lines)
}

func (m *Model) buildKitActionBar(actions []modalActionBtn, sep string, maxW, relY, offsetX int, hits *[]modalHitSpec) string {
	kitBtns := make([]kit.ActionButton, len(actions))
	cbByOrder := make([]func(*Model) tea.Cmd, 0, len(actions))
	for i, a := range actions {
		var onClick func() tea.Cmd
		if !a.disabled && a.cb != nil && ansi.StringWidth(a.style.Render(a.label)) > 0 {
			cbByOrder = append(cbByOrder, a.cb)
			onClick = noopModalAction
		}
		kitBtns[i] = kit.ActionButton{
			Label:       a.label,
			Style:       a.style,
			Disabled:    a.disabled,
			DisabledTag: a.disabledTag,
			OnClick:     onClick,
		}
	}
	idx := 0
	return kit.RenderActionBar(kitBtns, sep, maxW, m.Theme, func(x1, x2 int, _ func() tea.Cmd) {
		if idx < len(cbByOrder) {
			cb := cbByOrder[idx]
			idx++
			*hits = append(*hits, modalHitSpec{
				relX: offsetX + x1,
				relY: relY,
				w:    x2 - x1 + 1,
				cb:   cb,
			})
		}
	})
}

// renderModalActionRow delegates horizontal button rendering and hitbox registration to kit.RenderActionBar.
func (m *Model) renderModalActionRow(actions []modalActionBtn, sep string, innerW int, lines *[]string, hits *[]modalHitSpec) {
	relY := len(*lines)
	bar := m.buildKitActionBar(actions, sep, innerW, relY, 0, hits)
	*lines = append(*lines, FitWidth(bar, innerW))
}

// renderModalActionRowWithRight renders left actions via kit.RenderActionBar and aligns a single right action button.
func (m *Model) renderModalActionRowWithRight(
	leftActions []modalActionBtn,
	sep string,
	rightBtn modalActionBtn,
	innerW int,
	lines *[]string,
	hits *[]modalHitSpec,
) {
	relY := len(*lines)
	rightRendered := rightBtn.style.Render(rightBtn.label)
	rw := ansi.StringWidth(rightRendered)
	leftMaxW := innerW
	if rw > 0 {
		leftMaxW = max(innerW-rw-1, 4)
	}
	leftBar := m.buildKitActionBar(leftActions, sep, leftMaxW, relY, 0, hits)
	*lines = append(*lines, FitWidth(m.Theme.JoinLeftRight(leftBar, rightRendered, innerW), innerW))
	if !rightBtn.disabled && rightBtn.cb != nil && rw > 0 {
		*hits = append(*hits, modalHitSpec{
			relX: max(innerW-rw, 0),
			relY: relY,
			w:    rw,
			cb:   rightBtn.cb,
		})
	}
}

// appendModalFooterActions renders a footer hint on the left and right-aligned action buttons via kit.RenderActionBar.
func (m *Model) appendModalFooterActions(
	footLeft string,
	rightActions []modalActionBtn,
	innerW int,
	lines *[]string,
	hits *[]modalHitSpec,
) {
	relY := len(*lines)
	var rightHits []modalHitSpec
	rightBar := m.buildKitActionBar(rightActions, " ", innerW, relY, 0, &rightHits)
	rw := ansi.StringWidth(rightBar)
	footTxt := TruncateTail(footLeft, max(innerW-rw-2, 10), m.Theme.ASCII)
	*lines = append(*lines, m.Theme.JoinLeftRight(m.Theme.Footer.Render(footTxt), rightBar, innerW))
	rightX := max(innerW-rw, 0)
	for _, rh := range rightHits {
		rh.relX += rightX
		*hits = append(*hits, rh)
	}
}

// renderModalTabRow delegates modal sub-tab rendering and hitboxes to kit.RenderTabStrip.
func (m *Model) renderModalTabRow(tabs []modalTabSpec, activeIdx int, sep string, innerW int, lines *[]string, hits *[]modalHitSpec) {
	m.renderModalTabRowWithRight(tabs, activeIdx, sep, "", innerW, lines, hits)
}

// renderModalTabRowWithRight delegates modal sub-tab rendering to kit.RenderTabStrip with optional right-aligned metadata.
func (m *Model) renderModalTabRowWithRight(
	tabs []modalTabSpec,
	activeIdx int,
	sep, rightStyled string,
	innerW int,
	lines *[]string,
	hits *[]modalHitSpec,
) {
	relY := len(*lines)
	kitItems := make([]kit.TabItem, len(tabs))
	cbByOrder := make([]func(*Model) tea.Cmd, 0, len(tabs))
	for i, t := range tabs {
		var onClick func() tea.Cmd
		if !t.disabled && t.cb != nil {
			cbByOrder = append(cbByOrder, t.cb)
			onClick = noopModalAction
		}
		kitItems[i] = kit.TabItem{
			Label:    t.label,
			Active:   i == activeIdx || t.active,
			Disabled: t.disabled,
			OnClick:  onClick,
		}
	}
	maxTabW := innerW
	if rightStyled != "" {
		maxTabW = max(innerW-ansi.StringWidth(rightStyled)-1, 10)
	}
	idx := 0
	tabBar := kit.RenderTabStrip(kitItems, sep, maxTabW, m.Theme, func(x1, x2 int, _ func() tea.Cmd) {
		if idx < len(cbByOrder) {
			cb := cbByOrder[idx]
			idx++
			*hits = append(*hits, modalHitSpec{
				relX: x1,
				relY: relY,
				w:    x2 - x1 + 1,
				cb:   cb,
			})
		}
	})
	if rightStyled != "" {
		*lines = append(*lines, m.Theme.JoinLeftRight(tabBar, rightStyled, innerW))
	} else {
		*lines = append(*lines, tabBar)
	}
}

// placeModalFrame renders lines inside kit.RenderModalBox, registers all scroll panes and hitboxes,
// and clamps the resulting frame to (width, height).
func (m *Model) placeModalFrame(
	lines []string,
	fm kit.ModalFrameMetrics,
	width, height int,
	urgent bool,
	hits []modalHitSpec,
	scrollPanes ...modalScrollPaneSpec,
) string {
	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, urgent, m.Theme)
	for _, sp := range scrollPanes {
		if sp.paneID == "" {
			continue
		}
		m.registerPaneHits(startX+sp.relX, startY+sp.relY, sp.relHits)
		m.registerPaneRect(
			sp.paneID,
			startX+sp.relX,
			startY+sp.relY,
			min(startX+sp.relX+sp.width-1, width-1),
			min(startY+sp.relY+sp.height-1, height-1),
			sp.maxOff,
		)
	}
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := min(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return m.Theme.ClampFrame(placed, width, height)
}
