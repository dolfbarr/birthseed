package tui

import (
	"github.com/charmbracelet/lipgloss"

	"birthseed/internal/tui/kit"
)

// KVItem represents a labeled key-value pair for multi-column or stacked wrapped rendering.
type KVItem = kit.KVItem

// TruncateTail truncates s strictly to maxW terminal cells using "..." in ASCII mode or "…" in Unicode mode.
func TruncateTail(s string, maxW int, ascii bool) string {
	return kit.TruncateTail(s, maxW, ascii)
}

// WrapPlain wraps plain UTF-8 text cleanly to terminal cell width using ansi.Wrap.
func WrapPlain(s string, width int) []string {
	return kit.WrapPlain(s, width)
}

// WrapStyledLines wraps plain text first, then applies style individually to each wrapped line.
func WrapStyledLines(s string, width int, style lipgloss.Style) []string {
	return kit.WrapStyledLines(s, width, style)
}

// RenderWrappedKV renders a key-value pair wrapping onto multiple lines instead of clipping.
func RenderWrappedKV(label, value string, width int, labelStyle, valStyle lipgloss.Style) []string {
	return kit.RenderWrappedKV(label, value, width, labelStyle, valStyle)
}

// RenderWrappedBullet renders a bullet item with clean hanging indentation equal to the bullet width.
func RenderWrappedBullet(bullet, text string, width int, bulletStyle, textStyle lipgloss.Style) []string {
	return kit.RenderWrappedBullet(bullet, text, width, bulletStyle, textStyle)
}

// RenderKVGrid2Col lays out KV items in a 2-column grid when width >= 54, or stacks vertically below 54.
func RenderKVGrid2Col(items []KVItem, width int, labelStyle, defaultValStyle lipgloss.Style) []string {
	return kit.RenderKVGrid2Col(items, width, labelStyle, defaultValStyle, false)
}

// RenderKVGrid2ColOpt lays out KV items in a 2-column grid honoring ASCII ellipsis fallback.
func RenderKVGrid2ColOpt(items []KVItem, width int, labelStyle, defaultValStyle lipgloss.Style, ascii bool) []string {
	return kit.RenderKVGrid2Col(items, width, labelStyle, defaultValStyle, ascii)
}
