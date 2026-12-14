package kit

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ToastLevel classifies user-facing feedback severity with matching non-color prefixes.
type ToastLevel int

const (
	ToastInfo ToastLevel = iota
	ToastSuccess
	ToastWarning
	ToastError
)

// Toast represents a non-destructive notification banner that never overwrites modal footer controls.
type Toast struct {
	Text   string
	Level  ToastLevel
	Sticky bool
}

// IsEmpty reports whether the toast carries no message text.
func (t Toast) IsEmpty() bool {
	return strings.TrimSpace(t.Text) == ""
}

// Prefix returns a deterministic 7-bit ASCII severity cue so status never depends on color alone.
func (t Toast) Prefix(_ bool) string {
	switch t.Level {
	case ToastSuccess:
		return "[+] "
	case ToastWarning:
		return "[!] "
	case ToastError:
		return "[X] "
	default:
		return "[i] "
	}
}

// Style resolves the semantic Lipgloss style for t's severity level.
func (t Toast) Style(th Theme) lipgloss.Style {
	switch t.Level {
	case ToastSuccess:
		return th.Positive
	case ToastWarning:
		return th.Warning
	case ToastError:
		return th.Negative
	default:
		return th.Badge
	}
}

// Render formats t within width terminal cells using non-color severity prefixes.
func (t Toast) Render(width int, th Theme) string {
	if t.IsEmpty() || width <= 0 {
		return ""
	}
	msg := strings.TrimSpace(t.Text)
	txt := t.Prefix(th.ASCII) + msg
	if width < 10 {
		txt = TruncateTail(txt, width, th.ASCII)
	} else {
		txt = TruncateTail(txt, width, th.ASCII)
	}
	return t.Style(th).Render(txt)
}

// RenderToastBanner renders a full-width non-destructive banner line for toast when non-empty.
func RenderToastBanner(toast Toast, width int, th Theme) string {
	if toast.IsEmpty() || width <= 0 {
		return ""
	}
	return FitWidth(toast.Render(width, th), width, th.ASCII)
}
