package tui

import (
	"worldline/internal/kernel"
	"worldline/internal/tui/kit"
)

// RenderSparkline renders an 8-level clamped sparkline of width cells with Unicode block elements
// (or ASCII fallback when ascii == true), avoiding misleading scaling on flat series.
func RenderSparkline(history []kernel.Amount, width int, ascii bool) string {
	vals := make([]int64, len(history))
	for i, v := range history {
		vals[i] = int64(v)
	}
	return kit.RenderSparklineInt64(vals, width, ascii)
}

// RenderGauge4 renders a compact 4-cell horizontal meter (0..100) for the borderless 2-line HUD.
func RenderGauge4(val float64, ascii bool) string {
	return kit.RenderGauge4(val, ascii)
}

// FormatDeltaPct formats a percentage delta anchor (e.g., "+4.2%" or "-1.8%").
func FormatDeltaPct(pct float64) string {
	return kit.FormatDeltaPct(pct)
}
