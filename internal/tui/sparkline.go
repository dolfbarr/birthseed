package tui

import (
	"fmt"
	"strings"

	"worldline/internal/kernel"
)

var (
	unicodeBars = []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
	asciiBars   = []rune{'.', '_', '-', '=', '+', '*', '#', '%'}
)

// RenderSparkline renders an 8-level clamped sparkline of width cells with Unicode block elements
// (or ASCII fallback when ascii == true), avoiding misleading scaling on flat series.
func RenderSparkline(history []kernel.Amount, width int, ascii bool) string {
	if width <= 0 {
		return ""
	}
	bars := unicodeBars
	if ascii {
		bars = asciiBars
	}
	if len(history) == 0 {
		return strings.Repeat(string(bars[0]), width)
	}

	// Sample or pad to exact width cells from the rightmost window of history.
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
		idx := 3 // flat baseline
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

// RenderGauge4 renders a compact 4-cell horizontal meter (0..100) for the borderless 2-line HUD.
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
