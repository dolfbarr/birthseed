package tui

import (
	"slices"
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	wrapPlainCacheMaxEntries = 1024
	wrapPlainCacheMaxStrLen  = 1024
)

type wrapPlainCacheKey struct {
	text  string
	width int
}

var (
	wrapPlainCacheMu sync.RWMutex
	wrapPlainCache   = make(map[wrapPlainCacheKey][]string, 256)
)

// KVItem represents a labeled key-value pair for multi-column or stacked wrapped rendering.
type KVItem struct {
	Label      string
	Value      string
	ValueStyle lipgloss.Style
	HasStyle   bool
}

// TruncateTail truncates s strictly to maxW terminal cells using "..." in ASCII mode or "…" in Unicode mode.
func TruncateTail(s string, maxW int, ascii bool) string {
	if maxW <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= maxW {
		return s
	}
	tail := "…"
	if ascii {
		tail = "..."
		if maxW <= 3 {
			tail = strings.Repeat(".", maxW)
		}
	} else if maxW <= 1 {
		tail = "."
	}
	return ansi.Truncate(s, maxW, tail)
}

// WrapPlain wraps plain UTF-8 text cleanly to terminal cell width using ansi.Wrap
// so wide/unbreakable tokens (Cyrillic, long labels, URLs) never overflow narrow panes.
func WrapPlain(s string, width int) []string {
	if width <= 0 {
		return nil
	}
	if s == "" {
		return []string{""}
	}
	if len(s) <= wrapPlainCacheMaxStrLen {
		key := wrapPlainCacheKey{text: s, width: width}
		wrapPlainCacheMu.RLock()
		if cached, ok := wrapPlainCache[key]; ok {
			wrapPlainCacheMu.RUnlock()
			return slices.Clone(cached)
		}
		wrapPlainCacheMu.RUnlock()
	}
	var out []string
	for _, para := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		wrapped := ansi.Wrap(para, width, "")
		for _, ln := range strings.Split(wrapped, "\n") {
			if ansi.StringWidth(ln) > width {
				ln = ansi.Truncate(ln, width, "")
			}
			out = append(out, ln)
		}
	}
	if len(out) == 0 {
		out = []string{""}
	}
	if len(s) <= wrapPlainCacheMaxStrLen {
		key := wrapPlainCacheKey{text: s, width: width}
		wrapPlainCacheMu.Lock()
		if len(wrapPlainCache) >= wrapPlainCacheMaxEntries {
			clear(wrapPlainCache)
		}
		wrapPlainCache[key] = slices.Clone(out)
		wrapPlainCacheMu.Unlock()
	}
	return out
}

// WrapStyledLines wraps plain text first, then applies style individually to each wrapped line
// to avoid ANSI SGR escape bleed across lines or indent gutters.
func WrapStyledLines(s string, width int, style lipgloss.Style) []string {
	plainLines := WrapPlain(s, width)
	out := make([]string, len(plainLines))
	for i, ln := range plainLines {
		out[i] = style.Render(ln)
	}
	return out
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
	// If prefix fits comfortably in the left 45%, use hanging indent matching prefix width.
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
	// Narrow column or long label: stack label above 2-space indented wrapped value.
	lblLines := WrapStyledLines(strings.TrimRight(prefix, " "), width, labelStyle)
	vWidth := maxInt(width-2, 4)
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
func RenderKVGrid2Col(items []KVItem, width int, labelStyle, defaultValStyle lipgloss.Style) []string {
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
		rows := maxInt(len(leftLines), len(rightLines))
		for r := 0; r < rows; r++ {
			lStr := ""
			if r < len(leftLines) {
				lStr = leftLines[r]
			}
			rStr := ""
			if r < len(rightLines) {
				rStr = rightLines[r]
			}
			if rStr == "" {
				out = append(out, ClampLine(lStr, width))
			} else {
				out = append(out, ClampLine(FitWidth(lStr, leftW)+"  "+rStr, width))
			}
		}
	}
	return out
}
