// Package kit provides standalone Bubble Tea / Lipgloss UI primitives,
// modal stack management, hitbox registration, scroll tracking, and ASCII/WCAG theme utilities.
package kit

import (
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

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

// MinInt returns the smaller of a and b.
func MinInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// MaxInt returns the larger of a and b.
func MaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ClampInt constrains v to [lo, hi].
func ClampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// PickLang returns ruStr when ru is true, otherwise enStr.
func PickLang(ru bool, enStr, ruStr string) string {
	if ru {
		return ruStr
	}
	return enStr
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

// FitWidth truncates or right-pads s strictly by terminal cell width (ANSI-aware, Cyrillic-safe).
func FitWidth(s string, width int, ascii bool) string {
	if width <= 0 {
		return ""
	}
	w := ansi.StringWidth(s)
	if w > width {
		return TruncateTail(s, width, ascii)
	}
	if w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

// ClampLine strictly truncates a single rendered line so its visible cell width never exceeds width.
func ClampLine(s string, width int, ascii bool) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(s) > width {
		return TruncateTail(s, width, ascii)
	}
	return s
}

// ClampFrame strictly ensures rendered frame has at most height lines and every line <= width cells.
func ClampFrame(rendered string, width, height int, ascii bool) string {
	lines := strings.Split(rendered, "\n")
	if height > 0 && len(lines) > height {
		lines = lines[:height]
	}
	for i := range lines {
		lines[i] = ClampLine(lines[i], width, ascii)
	}
	return strings.Join(lines, "\n")
}

// JoinLeftRight aligns left and right segments within width terminal cells, honoring ASCII ellipsis fallback.
func JoinLeftRight(left, right string, width int, ascii bool) string {
	if width <= 0 {
		return ""
	}
	lw := ansi.StringWidth(left)
	rw := ansi.StringWidth(right)
	if rw == 0 {
		return TruncateTail(left, width, ascii)
	}
	if lw+rw+1 >= width {
		availLeft := width - rw - 1
		if availLeft < 4 {
			return TruncateTail(left, width, ascii)
		}
		return TruncateTail(left, availLeft, ascii) + " " + right
	}
	return left + strings.Repeat(" ", width-lw-rw) + right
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

// SanitizeASCIIFrame converts non-ASCII UI chrome glyphs (borders, arrows, blocks, PUA icons, typographic marks)
// into 1-cell-preserving 7-bit ASCII equivalents while preserving ANSI SGR sequences, Cyrillic text,
// international Latin diacritics, and currency symbols.
func SanitizeASCIIFrame(frame string) string {
	if frame == "" {
		return ""
	}
	var sb strings.Builder
	sb.Grow(len(frame))

	for i := 0; i < len(frame); {
		if frame[i] == '\x1b' {
			end := consumeEscapeSequence(frame, i)
			sb.WriteString(frame[i:end])
			i = end
			continue
		}
		r, sz := utf8.DecodeRuneInString(frame[i:])
		if r == utf8.RuneError && sz == 1 {
			sb.WriteByte('?')
			i++
			continue
		}
		if r <= 0x7F {
			sb.WriteRune(r)
			i += sz
			continue
		}
		if rep, replace := asciiChromeReplacement(r); replace {
			sb.WriteByte(rep)
		} else {
			sb.WriteRune(r)
		}
		i += sz
	}
	return sb.String()
}

// HasNonASCIIChrome reports whether frame contains any non-ASCII UI chrome rune after stripping ANSI escapes.
// Cyrillic prose, Latin diacritics, and currency symbols are intentionally permitted.
func HasNonASCIIChrome(frame string) (bool, rune) {
	plain := ansi.Strip(frame)
	for _, r := range plain {
		if r <= 0x7F {
			continue
		}
		if isASCIIChromeRune(r) {
			return true, r
		}
	}
	return false, 0
}

func consumeEscapeSequence(s string, start int) int {
	n := len(s)
	if start+1 >= n {
		return n
	}
	switch s[start+1] {
	case '[': // CSI: ESC [ ... final byte 0x40..0x7E
		j := start + 2
		for j < n {
			b := s[j]
			j++
			if b >= 0x40 && b <= 0x7E {
				return j
			}
		}
		return n
	case ']': // OSC: ESC ] ... BEL or ST (ESC \)
		j := start + 2
		for j < n {
			if s[j] == '\x07' {
				return j + 1
			}
			if s[j] == '\x1b' && j+1 < n && s[j+1] == '\\' {
				return j + 2
			}
			j++
		}
		return n
	default:
		return start + 2
	}
}

func asciiChromeReplacement(r rune) (byte, bool) {
	switch r {
	case '─', '━', '═', '╌', '╍', '┄', '┅', '┈', '┉', '—', '–', '−', '↔':
		return '-', true
	case '│', '┃', '║', '┆', '┇', '┊', '┋', '∣', '⏸':
		return '|', true
	case '╭', '╮', '╰', '╯', '┌', '┐', '└', '┘', '├', '┤', '┬', '┴', '┼',
		'╠', '╣', '╦', '╩', '╬', '╔', '╗', '╚', '╝', '╞', '╡', '╤', '╧', '╪', '╟', '╢', '╥', '╨', '╫',
		'╒', '╕', '╘', '╛', '✓', '✔', '†':
		return '+', true
	case '←', '◀', '◂', '◄':
		return '<', true
	case '→', '▶', '▸', '►':
		return '>', true
	case '↑', '▲', '△', '▴', '▵':
		return '^', true
	case '↓', '▼', '▽', '▾', '▿':
		return 'v', true
	case '●', '•', '◉', '◎', '○', '◆', '◇', '◈', '★', '☆', '■', '□', '▪', '▫':
		return '*', true
	case '✕', '✖', '✗', '✘', '×', '⊘':
		return 'x', true
	case '◷', '±', '≈':
		return '~', true
	case '♥', '♡':
		return 'H', true
	case '⚡', '≠':
		return '!', true
	case '≤':
		return '<', true
	case '≥':
		return '>', true
	case '…':
		return '.', true
	case '·':
		return '|', true
	case 'Δ':
		return 'd', true
	case 'σ':
		return 's', true
	case 'β':
		return 'b', true
	case '²':
		return '2', true
	case '°', '\u00a0':
		return ' ', true
	case '‘', '’':
		return '\'', true
	case '“', '”', '«', '»':
		return '"', true
	case '█', '▉', '▊', '▋', '▆', '▇':
		return '#', true
	case '▌', '▍', '▅', '▄':
		return '=', true
	case '▎', '▏', '▃', '▂':
		return '-', true
	case '▁', '░', '▒', '▓':
		return '.', true
	}

	if isASCIIChromeRune(r) {
		switch {
		case r >= 0x2500 && r <= 0x257F:
			return '+', true
		case r >= 0x2580 && r <= 0x259F:
			return '#', true
		case r >= 0x2190 && r <= 0x21FF:
			return '*', true
		case (r >= 0xE000 && r <= 0xF8FF) || (r >= 0xF0000 && r <= 0xFFFFD) || (r >= 0x100000 && r <= 0x10FFFD):
			return ' ', true
		default:
			return '*', true
		}
	}
	return 0, false
}

func isASCIIChromeRune(r rune) bool {
	switch r {
	case '·', '°', '²', '×', 'Δ', 'σ', 'β', '\u00a0', '«', '»':
		return true
	}
	switch {
	case r >= 0x2010 && r <= 0x2027: // General punctuation dashes, quotes, daggers, bullets, ellipsis
		return true
	case r >= 0x2190 && r <= 0x21FF: // Arrows
		return true
	case r >= 0x2200 && r <= 0x22FF: // Math operators
		return true
	case r >= 0x2300 && r <= 0x23FF: // Misc technical (e.g., ⏸)
		return true
	case r >= 0x2500 && r <= 0x257F: // Box drawing
		return true
	case r >= 0x2580 && r <= 0x259F: // Block elements
		return true
	case r >= 0x25A0 && r <= 0x25FF: // Geometric shapes
		return true
	case r >= 0x2600 && r <= 0x27BF: // Misc symbols & Dingbats
		return true
	case r >= 0x2B00 && r <= 0x2BFF: // Misc symbols & arrows
		return true
	case r >= 0xE000 && r <= 0xF8FF: // BMP Private Use Area
		return true
	case r >= 0xF0000 && r <= 0xFFFFD: // Plane 15 PUA
		return true
	case r >= 0x100000 && r <= 0x10FFFD: // Plane 16 PUA
		return true
	}
	return false
}
