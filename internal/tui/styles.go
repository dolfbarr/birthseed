package tui

import (
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Theme holds AdaptiveColor-based Lipgloss styles with clean NO_COLOR and ASCII fallbacks.
type Theme struct {
	ASCII   bool
	NoColor bool

	Brand      lipgloss.Style
	CharName   lipgloss.Style
	TabActive  lipgloss.Style
	TabIdle    lipgloss.Style
	Rule       lipgloss.Style
	Muted      lipgloss.Style
	Label      lipgloss.Style
	Value      lipgloss.Style
	Positive   lipgloss.Style
	Negative   lipgloss.Style
	Warning    lipgloss.Style
	Critical   lipgloss.Style
	Selected   lipgloss.Style
	PanelTitle lipgloss.Style
	PanelBox   lipgloss.Style
	ModalBox   lipgloss.Style
	IntrBox    lipgloss.Style
	Locked     lipgloss.Style
	Badge      lipgloss.Style
	Footer     lipgloss.Style
}

// NewTheme builds a dark/light-safe AdaptiveColor theme respecting NO_COLOR and TERM=dumb.
// When forceColorUnicode is true (e.g. headless screenshot rendering in CI), TrueColor + Unicode are preserved.
func NewTheme(ascii, forceColorUnicode bool) Theme {
	noColor := !forceColorUnicode && (os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb")
	if !forceColorUnicode && os.Getenv("TERM") == "dumb" {
		ascii = true
	}
	border := lipgloss.RoundedBorder()
	if ascii {
		border = lipgloss.ASCIIBorder()
	}

	accent := lipgloss.AdaptiveColor{Light: "#0369A1", Dark: "#38BDF8"}
	brandBg := lipgloss.AdaptiveColor{Light: "#0369A1", Dark: "#0EA5E9"}
	brandFg := lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#0B1120"}
	posCol := lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#4ADE80"}
	negCol := lipgloss.AdaptiveColor{Light: "#B91C1C", Dark: "#F87171"}
	warnCol := lipgloss.AdaptiveColor{Light: "#B45309", Dark: "#FBBF24"}
	critBg := lipgloss.AdaptiveColor{Light: "#B91C1C", Dark: "#EF4444"}
	critFg := lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#0B1120"}
	labelCol := lipgloss.AdaptiveColor{Light: "#475569", Dark: "#94A3B8"}
	mutedCol := lipgloss.AdaptiveColor{Light: "#64748B", Dark: "#94A3B8"}
	lockedCol := lipgloss.AdaptiveColor{Light: "#94A3B8", Dark: "#64748B"}
	borderCol := lipgloss.AdaptiveColor{Light: "#CBD5E1", Dark: "#334155"}
	selBg := lipgloss.AdaptiveColor{Light: "#DBEAFE", Dark: "#1E293B"}
	selFg := lipgloss.AdaptiveColor{Light: "#0F172A", Dark: "#F8FAFC"}
	textCol := lipgloss.AdaptiveColor{Light: "#0F172A", Dark: "#E2E8F0"}

	if noColor {
		return Theme{
			ASCII:      ascii,
			NoColor:    true,
			Brand:      lipgloss.NewStyle().Bold(true),
			CharName:   lipgloss.NewStyle().Bold(true),
			TabActive:  lipgloss.NewStyle().Bold(true).Underline(true),
			TabIdle:    lipgloss.NewStyle(),
			Rule:       lipgloss.NewStyle(),
			Muted:      lipgloss.NewStyle(),
			Label:      lipgloss.NewStyle().Bold(true),
			Value:      lipgloss.NewStyle(),
			Positive:   lipgloss.NewStyle().Bold(true),
			Negative:   lipgloss.NewStyle().Bold(true),
			Warning:    lipgloss.NewStyle().Bold(true),
			Critical:   lipgloss.NewStyle().Bold(true).Reverse(true),
			Selected:   lipgloss.NewStyle().Reverse(true),
			PanelTitle: lipgloss.NewStyle().Bold(true),
			PanelBox:   lipgloss.NewStyle().Border(border).Padding(0, 1),
			ModalBox:   lipgloss.NewStyle().Border(border).Padding(1, 2),
			IntrBox:    lipgloss.NewStyle().Border(border).Padding(1, 2),
			Locked:     lipgloss.NewStyle().Faint(true),
			Badge:      lipgloss.NewStyle().Bold(true),
			Footer:     lipgloss.NewStyle(),
		}
	}

	return Theme{
		ASCII:      ascii,
		Brand:      lipgloss.NewStyle().Bold(true).Foreground(brandFg).Background(brandBg).Padding(0, 1),
		CharName:   lipgloss.NewStyle().Bold(true).Foreground(textCol),
		TabActive:  lipgloss.NewStyle().Bold(true).Foreground(accent).Underline(true),
		TabIdle:    lipgloss.NewStyle().Foreground(labelCol),
		Rule:       lipgloss.NewStyle().Foreground(borderCol),
		Muted:      lipgloss.NewStyle().Foreground(mutedCol),
		Label:      lipgloss.NewStyle().Foreground(labelCol),
		Value:      lipgloss.NewStyle().Foreground(textCol),
		Positive:   lipgloss.NewStyle().Bold(true).Foreground(posCol),
		Negative:   lipgloss.NewStyle().Bold(true).Foreground(negCol),
		Warning:    lipgloss.NewStyle().Bold(true).Foreground(warnCol),
		Critical:   lipgloss.NewStyle().Bold(true).Foreground(critFg).Background(critBg).Padding(0, 1),
		Selected:   lipgloss.NewStyle().Bold(true).Foreground(selFg).Background(selBg),
		PanelTitle: lipgloss.NewStyle().Bold(true).Foreground(accent),
		PanelBox:   lipgloss.NewStyle().Border(border).BorderForeground(borderCol).Padding(0, 1),
		ModalBox:   lipgloss.NewStyle().Border(border).BorderForeground(accent).Padding(1, 2),
		IntrBox:    lipgloss.NewStyle().Border(border).BorderForeground(negCol).Padding(1, 2),
		Locked:     lipgloss.NewStyle().Foreground(lockedCol),
		Badge:      lipgloss.NewStyle().Bold(true).Foreground(accent),
		Footer:     lipgloss.NewStyle().Foreground(mutedCol),
	}
}

// FitWidth truncates or right-pads s strictly by terminal cell width (ANSI-aware, Cyrillic-safe).
func FitWidth(s string, width int) string {
	if width <= 0 {
		return ""
	}
	w := ansi.StringWidth(s)
	if w > width {
		return ansi.Truncate(s, width, "…")
	}
	if w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

// ClampLine strictly truncates a single rendered line so its visible cell width never exceeds width.
func ClampLine(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(s) > width {
		return ansi.Truncate(s, width, "…")
	}
	return s
}

// WrapText word-wraps s cleanly into lines each at most maxWidth visible terminal cells wide.
func WrapText(s string, maxWidth int) []string {
	if maxWidth <= 0 {
		return nil
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return []string{""}
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{""}
	}
	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		cand := cur + " " + w
		if ansi.StringWidth(cand) <= maxWidth {
			cur = cand
			continue
		}
		lines = append(lines, ClampLine(cur, maxWidth))
		cur = w
	}
	lines = append(lines, ClampLine(cur, maxWidth))
	return lines
}

// ClampFrame strictly ensures rendered frame has at most height lines and every line <= width cells.
func ClampFrame(rendered string, width, height int) string {
	lines := strings.Split(rendered, "\n")
	if height > 0 && len(lines) > height {
		lines = lines[:height]
	}
	for i := range lines {
		lines[i] = ClampLine(lines[i], width)
	}
	return strings.Join(lines, "\n")
}
