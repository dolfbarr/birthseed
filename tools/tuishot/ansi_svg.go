package main

import (
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const (
	defaultCanvasBG = "#0B1120"
	defaultChromeBG = "#111827"
	defaultTextFG   = "#E2E8F0"
	defaultTitleFG  = "#94A3B8"
	lightCanvasBG   = "#F8FAFC"
	lightChromeBG   = "#E2E8F0"
	lightTextFG     = "#0F172A"
	lightTitleFG    = "#475569"
	cellWidthPx     = 9.6
	cellHeightPx    = 20.0
	fontSizePx      = 15.0
	padXPx          = 16.0
	padYPx          = 14.0
	titleBarPx      = 30.0
)

type cellStyle struct {
	fg        string
	bg        string
	bold      bool
	faint     bool
	underline bool
	reverse   bool
}

type styledSpan struct {
	col   int
	width int
	text  string
	style cellStyle
}

// RenderANSIToSVG converts a true-color ANSI terminal frame into a crisp styled monospace SVG document.
func RenderANSIToSVG(ansiFrame, title string, cols, rows int) string {
	return RenderANSIToSVGWithPolarity(ansiFrame, title, cols, rows, false)
}

// RenderANSIToSVGWithPolarity converts a true-color ANSI terminal frame into SVG with Dark or Light outer frame polarity.
func RenderANSIToSVGWithPolarity(ansiFrame, title string, cols, rows int, lightBG bool) string {
	lines := strings.Split(ansiFrame, "\n")
	if len(lines) > rows {
		lines = lines[:rows]
	}

	canvasBGHex := defaultCanvasBG
	chromeBGHex := defaultChromeBG
	textFGHex := defaultTextFG
	titleFGHex := defaultTitleFG
	if lightBG {
		canvasBGHex = lightCanvasBG
		chromeBGHex = lightChromeBG
		textFGHex = lightTextFG
		titleFGHex = lightTitleFG
	}

	svgW := int(padXPx*2 + float64(cols)*cellWidthPx)
	svgH := int(titleBarPx + padYPx*2 + float64(rows)*cellHeightPx)

	var sb strings.Builder
	_, _ = fmt.Fprintf(&sb,
		`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n",
		svgW, svgH, svgW, svgH,
	)
	// Outer terminal frame and title bar.
	_, _ = fmt.Fprintf(&sb, `<rect x="0" y="0" width="%d" height="%d" rx="10" fill="%s"/>`+"\n", svgW, svgH, canvasBGHex)
	_, _ = fmt.Fprintf(&sb, `<rect x="0" y="0" width="%d" height="%.0f" rx="10" fill="%s"/>`+"\n", svgW, titleBarPx, chromeBGHex)
	_, _ = fmt.Fprintf(&sb, `<rect x="0" y="%.0f" width="%d" height="10" fill="%s"/>`+"\n", titleBarPx-10, svgW, chromeBGHex)
	sb.WriteString(`<circle cx="18" cy="15" r="5" fill="#EF4444"/>` + "\n")
	sb.WriteString(`<circle cx="34" cy="15" r="5" fill="#F59E0B"/>` + "\n")
	sb.WriteString(`<circle cx="50" cy="15" r="5" fill="#10B981"/>` + "\n")
	_, _ = fmt.Fprintf(&sb,
		`<text x="%d" y="20" text-anchor="middle" fill="%s" font-family="DejaVu Sans Mono, Fira Code, monospace" font-size="13">%s</text>`+"\n",
		svgW/2, titleFGHex, html.EscapeString(title),
	)

	var bgRects strings.Builder
	var textElems strings.Builder

	for rowIdx, line := range lines {
		spans := parseANSILine(line)
		yTop := titleBarPx + padYPx + float64(rowIdx)*cellHeightPx
		yBase := yTop + cellHeightPx*0.76
		for _, sp := range spans {
			if sp.width == 0 {
				continue
			}
			fg := sp.style.fg
			bg := sp.style.bg
			if fg == "" {
				fg = textFGHex
			}
			if sp.style.reverse {
				if bg == "" {
					bg = canvasBGHex
				}
				fg, bg = bg, fg
			}
			x := padXPx + float64(sp.col)*cellWidthPx
			w := float64(sp.width) * cellWidthPx
			if bg != "" {
				_, _ = fmt.Fprintf(&bgRects, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`+"\n", x, yTop, w+0.5, cellHeightPx, bg)
			}
			if strings.TrimSpace(sp.text) == "" && !sp.style.underline {
				continue
			}
			weight := "normal"
			if sp.style.bold {
				weight = "bold"
			}
			opacity := ""
			if sp.style.faint {
				opacity = ` fill-opacity="0.48"`
			}
			deco := ""
			if sp.style.underline {
				deco = ` text-decoration="underline"`
			}
			_, _ = fmt.Fprintf(&textElems,
				`<text x="%.1f" y="%.1f" fill="%s"%s font-family="DejaVu Sans Mono, Fira Code, monospace" font-size="%.0f" font-weight="%s"%s xml:space="preserve">%s</text>`+"\n",
				x, yBase, fg, opacity, fontSizePx, weight, deco, html.EscapeString(sp.text),
			)
		}
	}

	sb.WriteString(bgRects.String())
	sb.WriteString(textElems.String())
	sb.WriteString("</svg>\n")
	return sb.String()
}

func parseANSILine(line string) []styledSpan {
	var spans []styledSpan
	var curStyle cellStyle
	var buf strings.Builder
	spanStartCol := 0
	spanWidth := 0
	col := 0

	flush := func() {
		if buf.Len() == 0 {
			return
		}
		spans = append(spans, styledSpan{
			col:   spanStartCol,
			width: spanWidth,
			text:  buf.String(),
			style: curStyle,
		})
		buf.Reset()
		spanStartCol = col
		spanWidth = 0
	}

	i := 0
	for i < len(line) {
		if line[i] == 0x1b && i+1 < len(line) && line[i+1] == '[' {
			flush()
			j := i + 2
			for j < len(line) && (line[j] < 0x40 || line[j] > 0x7E) {
				j++
			}
			if j < len(line) {
				if line[j] == 'm' {
					applySGR(&curStyle, line[i+2:j])
				}
				i = j + 1
				continue
			}
			break
		}
		// Read next UTF-8 rune cleanly.
		r, size := decodeRuneAt(line, i)
		i += size
		rw := ansi.StringWidth(string(r))
		buf.WriteRune(r)
		col += rw
		spanWidth += rw
	}
	flush()
	return spans
}

func decodeRuneAt(s string, idx int) (rune, int) {
	for _, r := range s[idx:] {
		return r, len(string(r))
	}
	return 0, 1
}

func applySGR(st *cellStyle, seq string) {
	if seq == "" {
		*st = cellStyle{}
		return
	}
	parts := strings.Split(seq, ";")
	for i := 0; i < len(parts); i++ {
		code, err := strconv.Atoi(parts[i])
		if err != nil {
			continue
		}
		switch {
		case code == 0:
			*st = cellStyle{}
		case code == 1:
			st.bold = true
		case code == 2:
			st.faint = true
		case code == 4:
			st.underline = true
		case code == 7:
			st.reverse = true
		case code == 22:
			st.bold = false
			st.faint = false
		case code == 24:
			st.underline = false
		case code == 27:
			st.reverse = false
		case code == 39:
			st.fg = ""
		case code == 49:
			st.bg = ""
		case code >= 30 && code <= 37:
			st.fg = ansi16Color(code - 30)
		case code >= 90 && code <= 97:
			st.fg = ansi16Color(code - 90 + 8)
		case code >= 40 && code <= 47:
			st.bg = ansi16Color(code - 40)
		case code >= 100 && code <= 107:
			st.bg = ansi16Color(code - 100 + 8)
		case (code == 38 || code == 48) && i+1 < len(parts):
			isFG := code == 38
			mode, _ := strconv.Atoi(parts[i+1])
			if mode == 2 && i+4 < len(parts) {
				r, _ := strconv.Atoi(parts[i+2])
				g, _ := strconv.Atoi(parts[i+3])
				b, _ := strconv.Atoi(parts[i+4])
				hex := fmt.Sprintf("#%02X%02X%02X", clampByte(r), clampByte(g), clampByte(b))
				if isFG {
					st.fg = hex
				} else {
					st.bg = hex
				}
				i += 4
			} else if mode == 5 && i+2 < len(parts) {
				idx, _ := strconv.Atoi(parts[i+2])
				hex := ansi256Color(idx)
				if isFG {
					st.fg = hex
				} else {
					st.bg = hex
				}
				i += 2
			}
		}
	}
}

func clampByte(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

func ansi16Color(idx int) string {
	palette := [16]string{
		"#0F172A", "#EF4444", "#22C55E", "#EAB308", "#3B82F6", "#A855F7", "#06B6D4", "#CBD5E1",
		"#64748B", "#F87171", "#4ADE80", "#FACC15", "#60A5FA", "#C084FC", "#38BDF8", "#F8FAFC",
	}
	if idx < 0 || idx >= len(palette) {
		return defaultTextFG
	}
	return palette[idx]
}

func ansi256Color(idx int) string {
	if idx < 16 {
		return ansi16Color(idx)
	}
	if idx >= 232 && idx <= 255 {
		g := 8 + (idx-232)*10
		return fmt.Sprintf("#%02X%02X%02X", g, g, g)
	}
	if idx >= 16 && idx <= 231 {
		n := idx - 16
		r := (n / 36) % 6
		g := (n / 6) % 6
		b := n % 6
		levels := [6]int{0, 95, 135, 175, 215, 255}
		return fmt.Sprintf("#%02X%02X%02X", levels[r], levels[g], levels[b])
	}
	return defaultTextFG
}
