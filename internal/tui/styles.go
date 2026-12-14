package tui

import (
	"strings"

	"birthseed/internal/tui/kit"
)

// Theme, ColorMode, ColorPolarity, ThemeOptions, Toast, and ToastLevel alias kit types
// so callers across internal/tui and tests share the unified UI-kit contract.
type (
	Theme         = kit.Theme
	ColorMode     = kit.ColorMode
	ColorPolarity = kit.ColorPolarity
	ThemeOptions  = kit.ThemeOptions
	Toast         = kit.Toast
	ToastLevel    = kit.ToastLevel
)

const (
	ColorModeDefault      = kit.ColorModeDefault
	ColorModeOkabeIto     = kit.ColorModeOkabeIto
	ColorModeHighContrast = kit.ColorModeHighContrast

	PolarityAuto  = kit.PolarityAuto
	PolarityDark  = kit.PolarityDark
	PolarityLight = kit.PolarityLight

	ToastInfo    = kit.ToastInfo
	ToastSuccess = kit.ToastSuccess
	ToastWarning = kit.ToastWarning
	ToastError   = kit.ToastError
)

// NewTheme builds a dark/light-safe AdaptiveColor theme respecting NO_COLOR and TERM=dumb.
func NewTheme(ascii, forceColorUnicode bool) Theme {
	return kit.NewTheme(ascii, forceColorUnicode)
}

// NewThemeWithOptions builds a Theme honoring ASCII, NO_COLOR, ColorMode, and Polarity.
func NewThemeWithOptions(opts ThemeOptions) Theme {
	return kit.NewThemeWithOptions(opts)
}

// FitWidth truncates or right-pads s strictly by terminal cell width (ANSI-aware, Cyrillic-safe).
func FitWidth(s string, width int) string {
	return kit.FitWidth(s, width, false)
}

// ClampLine strictly truncates a single rendered line so its visible cell width never exceeds width.
func ClampLine(s string, width int) string {
	return kit.ClampLine(s, width, false)
}

// WrapText wraps s cleanly into lines each at most maxWidth visible terminal cells wide.
func WrapText(s string, maxWidth int) []string {
	return kit.WrapPlain(strings.TrimSpace(s), maxWidth)
}

// ClampFrame strictly ensures rendered frame has at most height lines and every line <= width cells.
func ClampFrame(rendered string, width, height int) string {
	return kit.ClampFrame(rendered, width, height, false)
}
