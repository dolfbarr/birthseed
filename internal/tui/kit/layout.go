package kit

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// SplitMetrics holds computed column widths and stacked-fallback state for SplitPaneLayout.
type SplitMetrics struct {
	Stacked bool
	LeftW   int
	RightW  int
	Gutter  int
}

// ComputeSplit computes responsive 2-column widths or stacked fallback below stackBelow cells.
func ComputeSplit(totalW, leftPct, minLeft, minRight, gutter, stackBelow int) SplitMetrics {
	if gutter < 0 {
		gutter = 0
	}
	if totalW < stackBelow || totalW < minLeft+minRight+gutter {
		return SplitMetrics{
			Stacked: true,
			LeftW:   MaxInt(totalW, 1),
			RightW:  MaxInt(totalW, 1),
			Gutter:  0,
		}
	}
	lw := totalW * leftPct / 100
	if lw < minLeft {
		lw = minLeft
	}
	rw := totalW - lw - gutter
	if rw < minRight {
		rw = minRight
		lw = MaxInt(totalW-rw-gutter, 1)
	}
	return SplitMetrics{
		Stacked: false,
		LeftW:   lw,
		RightW:  rw,
		Gutter:  gutter,
	}
}

// RenderSplitPane renders leftLines and rightLines side-by-side or stacked using FitWidth padding.
func RenderSplitPane(leftLines, rightLines []string, m SplitMetrics, th Theme) string {
	if m.Stacked {
		totalW := MaxInt(m.LeftW, 1)
		out := make([]string, 0, len(leftLines)+len(rightLines)+1)
		for _, ln := range leftLines {
			out = append(out, th.ClampLine(ln, totalW))
		}
		if len(leftLines) > 0 && len(rightLines) > 0 {
			out = append(out, th.RuleLine(totalW))
		}
		for _, ln := range rightLines {
			out = append(out, th.ClampLine(ln, totalW))
		}
		return strings.Join(out, "\n")
	}

	rows := MaxInt(len(leftLines), len(rightLines))
	gap := strings.Repeat(" ", m.Gutter)
	totalW := m.LeftW + m.Gutter + m.RightW
	out := make([]string, rows)
	for r := 0; r < rows; r++ {
		lStr, rStr := "", ""
		if r < len(leftLines) {
			lStr = leftLines[r]
		}
		if r < len(rightLines) {
			rStr = rightLines[r]
		}
		out[r] = th.ClampLine(th.FitWidth(lStr, m.LeftW)+gap+th.FitWidth(rStr, m.RightW), totalW)
	}
	return strings.Join(out, "\n")
}

// ActionButton describes a clickable control inside ActionBar or ModalShell.
type ActionButton struct {
	Label       string
	Style       lipgloss.Style
	Disabled    bool
	DisabledTag string
	OnClick     func() tea.Cmd
}

// RenderActionBar renders horizontal action buttons with measured hitboxes clamped strictly inside maxW.
func RenderActionBar(buttons []ActionButton, sep string, maxW int, th Theme, onHit func(x1, x2 int, fn func() tea.Cmd)) string {
	if maxW <= 0 || len(buttons) == 0 {
		return ""
	}
	sepW := ansi.StringWidth(sep)
	parts := make([]string, 0, len(buttons))
	x := 0
	for _, b := range buttons {
		if x >= maxW {
			break
		}
		lbl := b.Label
		st := b.Style
		if b.Disabled {
			if b.DisabledTag != "" {
				lbl += b.DisabledTag
			}
			st = th.Locked
		}
		rendered := st.Render(lbl)
		rw := ansi.StringWidth(rendered)
		if !b.Disabled && b.OnClick != nil && rw > 0 {
			x2 := MinInt(x+rw-1, maxW-1)
			if x2 >= x && onHit != nil {
				onHit(x, x2, b.OnClick)
			}
		}
		parts = append(parts, rendered)
		x += rw + sepW
	}
	return th.ClampLine(strings.Join(parts, sep), maxW)
}

// TabItem describes a sub-tab button inside TabStrip.
type TabItem struct {
	Label    string
	Active   bool
	Disabled bool
	OnClick  func() tea.Cmd
}

// RenderTabStrip renders padded horizontal sub-tabs with clipped on-screen hitboxes.
func RenderTabStrip(items []TabItem, sep string, maxW int, th Theme, onHit func(x1, x2 int, fn func() tea.Cmd)) string {
	if maxW <= 0 || len(items) == 0 {
		return ""
	}
	sepW := ansi.StringWidth(sep)
	parts := make([]string, 0, len(items))
	x := 0
	for _, it := range items {
		if x >= maxW {
			break
		}
		raw := " " + it.Label + " "
		w := ansi.StringWidth(raw)
		if !it.Disabled && it.OnClick != nil && w > 0 {
			x2 := MinInt(x+w-1, maxW-1)
			if x2 >= x && onHit != nil {
				onHit(x, x2, it.OnClick)
			}
		}
		switch {
		case it.Active:
			parts = append(parts, th.Selected.Render(raw))
		case it.Disabled:
			parts = append(parts, th.Locked.Render(raw))
		default:
			parts = append(parts, th.Muted.Render(raw))
		}
		x += w + sepW
	}
	return th.ClampLine(strings.Join(parts, sep), maxW)
}

// BadgeTone identifies semantic badge styling variants.
type BadgeTone int

const (
	BadgeDefault BadgeTone = iota
	BadgeOK
	BadgeWarn
	BadgeCrit
	BadgeMuted
	BadgeAccent
)

// RenderBadge renders a status badge/pill and returns its exact rendered terminal cell width (including padding).
func RenderBadge(text string, tone BadgeTone, th Theme) (rendered string, cellWidth int) {
	var st lipgloss.Style
	switch tone {
	case BadgeOK:
		st = th.PillOK
	case BadgeWarn:
		st = th.PillWarn
	case BadgeCrit:
		st = th.PillCrit
	case BadgeMuted:
		st = th.PillMuted
	case BadgeAccent:
		st = th.Badge
	default:
		st = th.Value
	}
	rendered = st.Render(text)
	return rendered, ansi.StringWidth(rendered)
}

// PaneHit describes a clickable line band inside a scrollable pane in pre-scroll content line coordinates.
type PaneHit struct {
	LineIdx int
	X1      int
	X2      int
	Target  func() tea.Cmd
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

// RenderScrollablePane renders p through bubbles/viewport, appends a 1-cell scroll rail when overflowing,
// and translates visible PaneHit entries to pane-relative HitRegion coordinates.
func RenderScrollablePane(p ScrollablePane, th Theme) (rendered string, relHits []HitRegion, maxOffset, actualOffset int) {
	if p.Width <= 0 || p.Height <= 0 {
		return "", nil, 0, 0
	}
	totalLines := len(p.Lines)
	maxOffset = MaxInt(totalLines-p.Height, 0)
	actualOffset = ClampInt(p.Offset, 0, maxOffset)

	showRail := maxOffset > 0 && p.ShowRail && p.Width >= 6
	contentW := p.Width
	if showRail {
		contentW = p.Width - 1
	}

	clamped := make([]string, totalLines)
	for i, ln := range p.Lines {
		clamped[i] = th.ClampLine(ln, contentW)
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
		thumbH := MaxInt(int(math.Round(float64(p.Height*p.Height)/float64(MaxInt(totalLines, 1)))), 1)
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
			viewLines[r] = padRightExact(viewLines[r], contentW, th.ASCII) + glyph
		}
	} else {
		for r := 0; r < p.Height; r++ {
			if ansi.StringWidth(viewLines[r]) > contentW {
				viewLines[r] = th.ClampLine(viewLines[r], contentW)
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
		x1 := ClampInt(h.X1, 0, MaxInt(contentW-1, 0))
		x2 := h.X2
		if x2 <= 0 || x2 >= contentW {
			x2 = MaxInt(contentW-1, 0)
		}
		x2 = ClampInt(x2, x1, MaxInt(contentW-1, 0))
		relHits = append(relHits, HitRegion{
			X1:     x1,
			Y1:     relY,
			X2:     x2,
			Y2:     relY,
			Action: h.Target,
		})
	}

	return strings.Join(viewLines, "\n"), relHits, maxOffset, actualOffset
}

func padRightExact(s string, width int, ascii bool) string {
	w := ansi.StringWidth(s)
	if w > width {
		return ClampLine(s, width, ascii)
	}
	if w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

// SelectableListItem describes one row in SelectableList.
type SelectableListItem struct {
	Title       string
	Subtitle    string
	Disabled    bool
	DisabledTag string
	OnClick     func() tea.Cmd
}

// SelectableListConfig configures a scrollable cursor-tracked list.
type SelectableListConfig struct {
	ID      string
	Width   int
	Height  int
	Cursor  int
	Focused bool
	Items   []SelectableListItem
}

// RenderSelectableList renders a cursor-aware scrollable list keeping disabled selected rows highlighted.
func RenderSelectableList(cfg SelectableListConfig, th Theme, tracker *ScrollTracker) (rendered string, relHits []HitRegion, maxOff, actOff int) {
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return "", nil, 0, 0
	}
	contentW := MaxInt(cfg.Width-1, 8)
	var lines []string
	var hits []PaneHit
	selStart, selEnd := 0, 0
	cursor := ClampInt(cfg.Cursor, 0, MaxInt(len(cfg.Items)-1, 0))

	for i, it := range cfg.Items {
		isCur := cfg.Focused && i == cursor
		prefix := "  "
		if isCur {
			prefix = "> "
		}
		title := it.Title
		if it.Disabled && it.DisabledTag != "" {
			title += it.DisabledTag
		}
		rowText := th.FitWidth(prefix+title, contentW)
		var st lipgloss.Style
		switch {
		case isCur:
			st = th.Selected
		case it.Disabled:
			st = th.Locked
		default:
			st = th.Value
		}
		startY := len(lines)
		lines = append(lines, st.Render(rowText))
		if it.Subtitle != "" {
			sub := th.FitWidth("    "+it.Subtitle, contentW)
			lines = append(lines, th.Muted.Render(sub))
		}
		endY := len(lines) - 1
		if isCur {
			selStart, selEnd = startY, endY
		}
		if it.OnClick != nil {
			for ly := startY; ly <= endY; ly++ {
				hits = append(hits, PaneHit{
					LineIdx: ly,
					X1:      0,
					X2:      contentW - 1,
					Target:  it.OnClick,
				})
			}
		}
	}

	off := 0
	if tracker != nil {
		if len(cfg.Items) > 0 && cfg.Focused {
			off = tracker.EnsureCursorVisible(cfg.ID, cursor, selStart, selEnd, cfg.Height)
		} else {
			off = tracker.Offset(cfg.ID)
		}
	}
	rendered, relHits, maxOff, actOff = RenderScrollablePane(ScrollablePane{
		ID:       cfg.ID,
		Width:    cfg.Width,
		Height:   cfg.Height,
		Lines:    lines,
		Hits:     hits,
		Offset:   off,
		ShowRail: true,
	}, th)
	if tracker != nil {
		tracker.SetOffset(cfg.ID, actOff)
	}
	return rendered, relHits, maxOff, actOff
}

// RenderRailCard renders a compact left-rail accented sub-card (`┃ ` / `| `) safely wrapped inside width.
func RenderRailCard(title string, bodyLines []string, width int, railStyle, titleStyle lipgloss.Style, ascii bool) []string {
	if width <= 0 {
		return nil
	}
	rail := "┃ "
	if ascii {
		rail = "| "
	}
	rw := ansi.StringWidth(rail)
	if width <= rw+2 {
		var fallback []string
		if title != "" {
			fallback = append(fallback, WrapStyledLines(title, width, titleStyle)...)
		}
		for _, bl := range bodyLines {
			fallback = append(fallback, ClampLine(bl, width, ascii))
		}
		return fallback
	}
	innerW := width - rw
	railPrefix := railStyle.Render(rail)
	var out []string
	if title != "" {
		for _, ln := range WrapPlain(title, innerW) {
			out = append(out, railPrefix+titleStyle.Render(ln))
		}
	}
	for _, bl := range bodyLines {
		if strings.TrimSpace(bl) == "" {
			out = append(out, railStyle.Render(strings.TrimRight(rail, " ")))
			continue
		}
		if strings.Contains(bl, "\x1b") {
			out = append(out, railPrefix+ClampLine(bl, innerW, ascii))
			continue
		}
		for _, ln := range WrapPlain(bl, innerW) {
			out = append(out, railPrefix+ln)
		}
	}
	return out
}

// KVItem represents a labeled key-value pair for multi-column or stacked wrapped rendering.
type KVItem struct {
	Label      string
	Value      string
	ValueStyle lipgloss.Style
	HasStyle   bool
}

func formatKVPrefix(label string) string {
	if label == "" {
		return ""
	}
	if strings.HasSuffix(label, ":") || strings.HasSuffix(label, ": ") {
		if strings.HasSuffix(label, " ") {
			return label
		}
		return label + " "
	}
	return label + ": "
}

// RenderWrappedKV renders a key-value pair wrapping onto multiple lines instead of clipping.
func RenderWrappedKV(label, value string, width int, labelStyle, valStyle lipgloss.Style) []string {
	if width <= 0 {
		return nil
	}
	if label == "" {
		return WrapStyledLines(value, width, valStyle)
	}
	prefix := formatKVPrefix(label)
	pw := ansi.StringWidth(prefix)
	if !strings.Contains(value, "\n") && pw+ansi.StringWidth(value) <= width {
		return []string{labelStyle.Render(prefix) + valStyle.Render(value)}
	}
	if pw <= width*45/100 && width-pw >= 12 {
		vLines := WrapPlain(value, width-pw)
		out := make([]string, len(vLines))
		indent := strings.Repeat(" ", pw)
		for i, vl := range vLines {
			if i == 0 {
				out[i] = labelStyle.Render(prefix) + valStyle.Render(vl)
			} else {
				out[i] = indent + valStyle.Render(vl)
			}
		}
		return out
	}
	lblLines := WrapStyledLines(strings.TrimRight(prefix, " "), width, labelStyle)
	vWidth := MaxInt(width-2, 4)
	vLines := WrapPlain(value, vWidth)
	out := make([]string, 0, len(lblLines)+len(vLines))
	out = append(out, lblLines...)
	pad := "  "
	if width <= 2 {
		pad = ""
	}
	for _, vl := range vLines {
		out = append(out, pad+valStyle.Render(vl))
	}
	return out
}

// RenderWrappedBullet renders a bullet item with clean hanging indentation equal to the bullet width.
func RenderWrappedBullet(bullet, text string, width int, bulletStyle, textStyle lipgloss.Style) []string {
	if width <= 0 {
		return nil
	}
	bw := ansi.StringWidth(bullet)
	if bw >= width || width-bw < 6 {
		return WrapStyledLines(bullet+text, width, textStyle)
	}
	vLines := WrapPlain(text, width-bw)
	out := make([]string, len(vLines))
	indent := strings.Repeat(" ", bw)
	for i, vl := range vLines {
		if i == 0 {
			out[i] = bulletStyle.Render(bullet) + textStyle.Render(vl)
		} else {
			out[i] = indent + textStyle.Render(vl)
		}
	}
	return out
}

// RenderKVGrid2Col lays out KV items in a 2-column grid when width >= 54, or stacks vertically below 54.
func RenderKVGrid2Col(items []KVItem, width int, labelStyle, defaultValStyle lipgloss.Style, ascii bool) []string {
	if len(items) == 0 || width <= 0 {
		return nil
	}
	resolveStyle := func(it KVItem) lipgloss.Style {
		if it.HasStyle {
			return it.ValueStyle
		}
		return defaultValStyle
	}
	if width < 54 {
		var out []string
		for _, it := range items {
			out = append(out, RenderWrappedKV(it.Label, it.Value, width, labelStyle, resolveStyle(it))...)
		}
		return out
	}
	gutterW := 2
	leftW := (width - gutterW) / 2
	rightW := width - gutterW - leftW
	var out []string
	for i := 0; i < len(items); i += 2 {
		leftLines := RenderWrappedKV(items[i].Label, items[i].Value, leftW, labelStyle, resolveStyle(items[i]))
		var rightLines []string
		if i+1 < len(items) {
			rightLines = RenderWrappedKV(items[i+1].Label, items[i+1].Value, rightW, labelStyle, resolveStyle(items[i+1]))
		}
		rows := MaxInt(len(leftLines), len(rightLines))
		for r := 0; r < rows; r++ {
			lStr, rStr := "", ""
			if r < len(leftLines) {
				lStr = leftLines[r]
			}
			if r < len(rightLines) {
				rStr = rightLines[r]
			}
			if rStr == "" {
				out = append(out, ClampLine(lStr, width, ascii))
			} else {
				out = append(out, ClampLine(FitWidth(lStr, leftW, ascii)+"  "+rStr, width, ascii))
			}
		}
	}
	return out
}

// SettingRowKind classifies setting row interaction style.
type SettingRowKind int

const (
	SettingCycle SettingRowKind = iota
	SettingToggle
	SettingAction
)

// SettingRowSpec configures one aligned settings row.
type SettingRowSpec struct {
	Label    string
	Value    string
	Checked  bool
	Selected bool
	Disabled bool
	Kind     SettingRowKind
}

// RenderSettingRow renders a single aligned configuration row using prefix cursor + value framing.
func RenderSettingRow(spec SettingRowSpec, labelW, valW, innerW int, th Theme) string {
	prefix := "  "
	if spec.Selected {
		prefix = "> "
	}
	valText := spec.Value
	switch spec.Kind {
	case SettingCycle:
		valText = "< " + spec.Value + " >"
	case SettingToggle:
		mark := "[ ]"
		if spec.Checked {
			mark = "[x]"
		}
		if spec.Value != "" {
			valText = mark + " " + spec.Value
		} else {
			valText = mark
		}
	case SettingAction:
	}
	left := th.FitWidth(prefix+spec.Label, labelW)
	right := th.FitWidth(valText, valW)
	rowStr := th.FitWidth(left+"  "+right, innerW)
	switch {
	case spec.Selected:
		return th.Selected.Render(rowStr)
	case spec.Disabled:
		return th.Locked.Render(rowStr)
	default:
		return th.Label.Render(left) + "  " + th.Value.Render(right)
	}
}

// RenderMeter draws a deterministic probability/progress bar using 8-subcell Unicode blocks, ASCII #/-,
// or distinct NO_COLOR tone glyphs (=, ~, !, #).
func RenderMeter(ratio float64, width int, th Theme, tone string) string {
	if width <= 0 {
		return ""
	}
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}

	var barStyle lipgloss.Style
	noColorChar := "#"
	switch tone {
	case "positive":
		barStyle = th.Positive
		noColorChar = "="
	case "warning":
		barStyle = th.Warning
		noColorChar = "~"
	case "negative":
		barStyle = th.Negative
		noColorChar = "!"
	default:
		barStyle = th.Badge
	}

	if th.ASCII || th.NoColor {
		filled := ClampInt(int(math.Round(ratio*float64(width))), 0, width)
		fillGlyph := "#"
		if th.NoColor {
			fillGlyph = noColorChar
		}
		fillStr := strings.Repeat(fillGlyph, filled)
		emptyStr := strings.Repeat("-", width-filled)
		if th.NoColor {
			return fillStr + emptyStr
		}
		return barStyle.Render(fillStr) + th.Muted.Render(emptyStr)
	}

	subBlocks := []rune{' ', '▏', '▎', '▍', '▌', '▋', '▊', '▉', '█'}
	totalSub := ClampInt(int(math.Round(ratio*float64(width*8))), 0, width*8)
	fullCells := totalSub / 8
	remSub := totalSub % 8

	var fillBuf strings.Builder
	for i := 0; i < fullCells; i++ {
		fillBuf.WriteRune('█')
	}
	emptyCells := width - fullCells
	if remSub > 0 && fullCells < width {
		fillBuf.WriteRune(subBlocks[remSub])
		emptyCells--
	}
	fillRendered := ""
	if fillBuf.Len() > 0 {
		fillRendered = barStyle.Render(fillBuf.String())
	}
	emptyRendered := ""
	if emptyCells > 0 {
		emptyRendered = th.ScrollRail.Render(strings.Repeat("░", emptyCells))
	}
	return fillRendered + emptyRendered
}

// MeterBandTag returns a non-color text tag corresponding to meter tone.
func MeterBandTag(tone string, ru bool) string {
	switch tone {
	case "positive":
		return PickLang(ru, "[OK]", "[ОК]")
	case "warning":
		return PickLang(ru, "[WARN]", "[ВНИМ]")
	case "negative":
		return PickLang(ru, "[HIGH]", "[РИСК]")
	default:
		return ""
	}
}

var (
	unicodeSparkBars = []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
	asciiSparkBars   = []rune{'.', '_', '-', '=', '+', '*', '#', '%'}
)

// RenderSparklineInt64 renders an 8-level clamped sparkline of width cells with Unicode or ASCII blocks.
func RenderSparklineInt64(history []int64, width int, ascii bool) string {
	if width <= 0 {
		return ""
	}
	bars := unicodeSparkBars
	if ascii {
		bars = asciiSparkBars
	}
	if len(history) == 0 {
		return strings.Repeat(string(bars[0]), width)
	}

	series := history
	if len(series) > width {
		series = series[len(series)-width:]
	}

	minVal, maxVal := series[0], series[0]
	for _, v := range series[1:] {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}

	var sb strings.Builder
	if len(series) < width {
		sb.WriteString(strings.Repeat(" ", width-len(series)))
	}
	span := float64(maxVal - minVal)
	for _, v := range series {
		idx := 3
		if span > 0 {
			norm := float64(v-minVal) / span
			if norm < 0 {
				norm = 0
			}
			if norm > 1 {
				norm = 1
			}
			idx = int(norm * float64(len(bars)-1))
		}
		sb.WriteRune(bars[idx])
	}
	return sb.String()
}

// RenderFixedRangeSpark renders an 8-level sparkline over vals, optionally fixed to [0, 100] scaled x100.
func RenderFixedRangeSpark(vals []int64, width int, ascii, fixed0to100 bool) string {
	bars := unicodeSparkBars
	if ascii {
		bars = asciiSparkBars
	}
	if len(vals) == 0 {
		return FitWidth("", width, ascii)
	}
	var minV, maxV float64
	if fixed0to100 {
		minV, maxV = 0, 100
	} else {
		minV, maxV = float64(vals[0]), float64(vals[0])
		for _, v := range vals[1:] {
			fv := float64(v)
			if fv < minV {
				minV = fv
			}
			if fv > maxV {
				maxV = fv
			}
		}
	}
	span := maxV - minV
	var sb strings.Builder
	for i := 0; i < len(vals) && i < width; i++ {
		idx := 3
		if fixed0to100 {
			v := float64(vals[i]) / 100.0
			if v < 0 {
				v = 0
			}
			if v > 100 {
				v = 100
			}
			idx = int(v / 100.0 * float64(len(bars)-1))
		} else if span > 0 {
			norm := (float64(vals[i]) - minV) / span
			if norm < 0 {
				norm = 0
			}
			if norm > 1 {
				norm = 1
			}
			idx = int(norm * float64(len(bars)-1))
		}
		if idx >= len(bars) {
			idx = len(bars) - 1
		}
		if idx < 0 {
			idx = 0
		}
		sb.WriteRune(bars[idx])
	}
	return FitWidth(sb.String(), width, ascii)
}

// RenderGauge4 renders a compact 4-cell horizontal meter (0..100) for the borderless HUD.
func RenderGauge4(val float64, ascii bool) string {
	if val < 0 {
		val = 0
	}
	if val > 100 {
		val = 100
	}
	filled := int((val + 12.5) / 25.0)
	if filled > 4 {
		filled = 4
	}
	on, off := "█", "░"
	if ascii {
		on, off = "#", "."
	}
	return strings.Repeat(on, filled) + strings.Repeat(off, 4-filled)
}

// FormatDeltaPct formats a percentage delta anchor (e.g., "+4.2%" or "-1.8%").
func FormatDeltaPct(pct float64) string {
	if pct > 0.05 {
		return fmt.Sprintf("+%.1f%%", pct)
	}
	if pct < -0.05 {
		return fmt.Sprintf("%.1f%%", pct)
	}
	return " 0.0%"
}
