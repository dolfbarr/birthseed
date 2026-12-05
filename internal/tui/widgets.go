package tui

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/list"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/charmbracelet/lipgloss/tree"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/sim/wire"
)

// NewBorderlessTable renders a borderless structured data table using lipgloss/table with header divider only.
// When width < 32 it falls back to stacked wrapped KV lines to keep columns readable without narrow-table panics.
func NewBorderlessTable(
	headers []string,
	rows [][]string,
	width int,
	th Theme,
	alignRightCols map[int]bool,
	styleFn func(row, col int) lipgloss.Style,
) string {
	if width <= 0 || len(headers) == 0 {
		return ""
	}
	if width < 32 {
		var out []string
		for rIdx, row := range rows {
			if rIdx > 0 {
				out = append(out, th.RuleLine(minInt(width, 16)))
			}
			for cIdx, h := range headers {
				val := ""
				if cIdx < len(row) {
					val = row[cIdx]
				}
				st := th.Value
				if styleFn != nil {
					st = styleFn(rIdx, cIdx)
				}
				out = append(out, RenderWrappedKV(h, val, width, th.TableHeader, st)...)
			}
		}
		return strings.Join(out, "\n")
	}

	border := lipgloss.NormalBorder()
	if th.ASCII {
		border = lipgloss.ASCIIBorder()
	}

	tbl := table.New().
		Border(border).
		BorderTop(false).
		BorderBottom(false).
		BorderLeft(false).
		BorderRight(false).
		BorderColumn(false).
		BorderHeader(true).
		BorderRow(false).
		BorderStyle(th.ScrollRail).
		Width(width).
		Wrap(true).
		Headers(headers...).
		Rows(rows...)

	lastCol := len(headers) - 1
	tbl.StyleFunc(func(row, col int) lipgloss.Style {
		var st lipgloss.Style
		if row == table.HeaderRow {
			st = th.TableHeader
		} else if styleFn != nil {
			st = styleFn(row, col)
		} else {
			st = th.Value
		}
		if alignRightCols[col] {
			st = st.Align(lipgloss.Right)
		}
		if col < lastCol {
			st = st.PaddingRight(1)
		}
		return st
	})

	rendered := strings.TrimRight(tbl.Render(), "\n")
	lines := strings.Split(rendered, "\n")
	for i := range lines {
		if ansi.StringWidth(lines[i]) > width {
			lines[i] = TruncateTail(lines[i], width, th.ASCII)
		}
	}
	return strings.Join(lines, "\n")
}

// NewStyledTree constructs a lipgloss/tree with RoundedEnumerator (Unicode) or +-- / |-- (ASCII).
func NewStyledTree(root string, th Theme) *tree.Tree {
	t := tree.Root(root).
		RootStyle(th.SectionHeader).
		EnumeratorStyle(th.ScrollRail).
		ItemStyle(th.Value)
	if th.ASCII {
		t.Enumerator(func(children tree.Children, index int) string {
			if children.Length()-1 == index {
				return "+-- "
			}
			return "|-- "
		}).Indenter(func(children tree.Children, index int) string {
			if children.Length()-1 == index {
				return "    "
			}
			return "|   "
		})
	} else {
		t.Enumerator(tree.RoundedEnumerator)
	}
	return t
}

// NewStyledList renders bulleted items with strict ANSI wrapping so lines never overflow width.
func NewStyledList(items []string, width int, th Theme, bulletStyle, itemStyle lipgloss.Style) []string {
	if width <= 0 || len(items) == 0 {
		return nil
	}
	bullet := "• "
	if th.ASCII {
		bullet = "* "
	}
	// Delegate simple single-line list creation to lipgloss/list when items wrap cleanly within width-2.
	wrapW := maxInt(width-2, 6)
	wrappedItems := make([]any, 0, len(items))
	for _, it := range items {
		wrappedItems = append(wrappedItems, strings.Join(WrapPlain(it, wrapW), "\n"))
	}
	l := list.New(wrappedItems...).
		Enumerator(func(_ list.Items, _ int) string { return bullet }).
		EnumeratorStyle(bulletStyle).
		ItemStyle(itemStyle)
	lines := strings.Split(strings.TrimRight(l.String(), "\n"), "\n")
	for i := range lines {
		if ansi.StringWidth(lines[i]) > width {
			lines[i] = TruncateTail(lines[i], width, th.ASCII)
		}
	}
	return lines
}

// RenderMeter draws a deterministic probability/progress bar using 8-subcell Unicode blocks or ASCII #/-.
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
	switch tone {
	case "positive":
		barStyle = th.Positive
	case "warning":
		barStyle = th.Warning
	case "negative":
		barStyle = th.Negative
	default:
		barStyle = th.Badge
	}

	if th.ASCII || th.NoColor {
		filled := int(math.Round(ratio * float64(width)))
		filled = clampInt(filled, 0, width)
		fillStr := strings.Repeat("#", filled)
		emptyStr := strings.Repeat("-", width-filled)
		if th.NoColor {
			return fillStr + emptyStr
		}
		return barStyle.Render(fillStr) + th.Muted.Render(emptyStr)
	}

	subBlocks := []rune{' ', '▏', '▎', '▍', '▌', '▋', '▊', '▉', '█'}
	totalSub := int(math.Round(ratio * float64(width*8)))
	totalSub = clampInt(totalSub, 0, width*8)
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
			fallback = append(fallback, ClampLine(bl, width))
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
			out = append(out, railPrefix+ClampLine(bl, innerW))
			continue
		}
		for _, ln := range WrapPlain(bl, innerW) {
			out = append(out, railPrefix+ln)
		}
	}
	return out
}

// classifyDeltaStyle maps DeltaLineDTO metrics & direction to semantic Positive/Negative/Muted styles.
func classifyDeltaStyle(d wire.DeltaLineDTO, th Theme) lipgloss.Style {
	dt := strings.TrimSpace(d.Delta)
	if dt == "" || dt == "0" || dt == "+0" || dt == "-0" || dt == "0%" {
		return th.Muted
	}
	metricLow := strings.ToLower(d.Label.Key + " " + d.Label.Text)
	inverted := containsAny(metricLow,
		"stress", "стресс",
		"bandwidth", "нагруз", "bw",
		"debt", "долг", "кредит",
		"cost", "стоим", "расход", "tuition", "обуч",
		"tax", "налог", "штраф", "penalt", "risk", "риск",
		"arrears", "задолж", "expense", "трат",
	)
	isNeg := strings.HasPrefix(dt, "-") || strings.HasPrefix(dt, "−")
	isPos := strings.HasPrefix(dt, "+")
	if !isNeg && !isPos {
		// Unprefixed money/duration or neutral descriptor.
		if strings.Contains(dt, "->") || strings.Contains(dt, "→") {
			return th.Badge
		}
		return th.Value
	}
	if inverted {
		if isNeg {
			return th.Positive
		}
		return th.Negative
	}
	if isPos {
		return th.Positive
	}
	return th.Negative
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
