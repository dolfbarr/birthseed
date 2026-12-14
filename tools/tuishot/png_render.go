package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type fontBundle struct {
	regular font.Face
	bold    font.Face
	cellW   int
	cellH   int
	ascent  int
}

func loadMonoFonts() (*fontBundle, error) {
	regularCandidates := []string{
		"/usr/share/fonts/truetype/DejaVuSansMono.ttf",
		"/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
		"/usr/share/fonts/TTF/DejaVuSansMono.ttf",
		"/usr/share/fonts/truetype/liberation/LiberationMono-Regular.ttf",
	}
	boldCandidates := []string{
		"/usr/share/fonts/truetype/DejaVuSansMono-Bold.ttf",
		"/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf",
		"/usr/share/fonts/TTF/DejaVuSansMono-Bold.ttf",
		"/usr/share/fonts/truetype/liberation/LiberationMono-Bold.ttf",
	}

	regFace := loadFirstFace(regularCandidates, 16.0)
	boldFace := loadFirstFace(boldCandidates, 16.0)
	if regFace == nil {
		// Graceful fallback when running in minimal containers without system TTF fonts.
		regFace = basicfont.Face7x13
		boldFace = basicfont.Face7x13
		return &fontBundle{
			regular: regFace,
			bold:    boldFace,
			cellW:   7,
			cellH:   15,
			ascent:  11,
		}, nil
	}
	if boldFace == nil {
		boldFace = regFace
	}
	adv, ok := regFace.GlyphAdvance('M')
	cellW := adv.Round()
	if !ok || cellW < 7 {
		cellW = 10
	}
	metrics := regFace.Metrics()
	ascent := metrics.Ascent.Ceil()
	descent := metrics.Descent.Ceil()
	cellH := ascent + descent + 3
	if cellH < 18 {
		cellH = 20
	}
	return &fontBundle{
		regular: regFace,
		bold:    boldFace,
		cellW:   cellW,
		cellH:   cellH,
		ascent:  ascent + 1,
	}, nil
}

func loadFirstFace(paths []string, size float64) font.Face {
	for _, p := range paths {
		// #nosec G304 -- reading fixed system font candidates only
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		ft, err := opentype.Parse(raw)
		if err != nil {
			continue
		}
		face, err := opentype.NewFace(ft, &opentype.FaceOptions{
			Size:    size,
			DPI:     72,
			Hinting: font.HintingFull,
		})
		if err == nil {
			return face
		}
	}
	return nil
}

// RenderANSIToPNG rasterizes a true-color ANSI terminal frame directly to PNG bytes in pure Go
// using DejaVu Sans Mono (full Latin, Cyrillic, box-drawing, currency, and Unicode sparkline glyphs).
func RenderANSIToPNG(ansiFrame, title string, cols, rows int) ([]byte, error) {
	return RenderANSIToPNGWithPolarity(ansiFrame, title, cols, rows, false)
}

// RenderANSIToPNGWithPolarity rasterizes a true-color ANSI terminal frame to PNG with Dark or Light frame polarity.
func RenderANSIToPNGWithPolarity(ansiFrame, title string, cols, rows int, lightBG bool) ([]byte, error) {
	return RenderANSIToPNGWithOptions(ansiFrame, title, cols, rows, lightBG, false)
}

// RenderANSIToPNGWithOptions rasterizes a true-color ANSI terminal frame to PNG with optional polarity and frameless output.
func RenderANSIToPNGWithOptions(ansiFrame, title string, cols, rows int, lightBG, noChrome bool) ([]byte, error) {
	fb, err := loadMonoFonts()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(ansiFrame, "\n")
	if len(lines) > rows {
		lines = lines[:rows]
	}

	const (
		padX = 18
		padY = 14
	)
	titleBar := 32
	if noChrome {
		titleBar = 0
	}
	imgW := padX*2 + cols*fb.cellW
	imgH := titleBar + padY*2 + rows*fb.cellH

	img := image.NewRGBA(image.Rect(0, 0, imgW, imgH))
	canvasBG := parseHexColor(defaultCanvasBG)
	defaultFG := parseHexColor(defaultTextFG)
	if lightBG {
		canvasBG = parseHexColor(lightCanvasBG)
		defaultFG = parseHexColor(lightTextFG)
	}

	// Fill terminal canvas.
	draw.Draw(img, img.Bounds(), &image.Uniform{C: canvasBG}, image.Point{}, draw.Src)

	if !noChrome {
		chromeBG := parseHexColor(defaultChromeBG)
		dividerBG := parseHexColor("#1E293B")
		titleFG := parseHexColor(defaultTitleFG)
		if lightBG {
			chromeBG = parseHexColor(lightChromeBG)
			dividerBG = parseHexColor("#CBD5E1")
			titleFG = parseHexColor(lightTitleFG)
		}
		draw.Draw(img, image.Rect(0, 0, imgW, titleBar), &image.Uniform{C: chromeBG}, image.Point{}, draw.Src)
		draw.Draw(img, image.Rect(0, titleBar-1, imgW, titleBar), &image.Uniform{C: dividerBG}, image.Point{}, draw.Src)

		// Traffic-light dots in chrome.
		drawCircle(img, 20, titleBar/2, 5, parseHexColor("#EF4444"))
		drawCircle(img, 36, titleBar/2, 5, parseHexColor("#F59E0B"))
		drawCircle(img, 52, titleBar/2, 5, parseHexColor("#10B981"))

		// Centered title bar text.
		titleDrawer := &font.Drawer{
			Dst:  img,
			Src:  image.NewUniform(titleFG),
			Face: fb.regular,
		}
		tw := titleDrawer.MeasureString(title).Round()
		titleDrawer.Dot = fixed.P((imgW-tw)/2, titleBar/2+fb.ascent/2-2)
		titleDrawer.DrawString(title)
	}

	// Render every ANSI terminal row cell-by-cell on exact monospace grid.
	for rowIdx, line := range lines {
		spans := parseANSILine(line)
		yTop := titleBar + padY + rowIdx*fb.cellH
		yBase := yTop + fb.ascent

		for _, sp := range spans {
			if sp.width == 0 {
				continue
			}
			fgCol := defaultFG
			if sp.style.fg != "" {
				fgCol = parseHexColor(sp.style.fg)
			}
			hasBG := sp.style.bg != ""
			bgCol := canvasBG
			if hasBG {
				bgCol = parseHexColor(sp.style.bg)
			}
			if sp.style.reverse {
				fgCol, bgCol = bgCol, fgCol
				hasBG = true
			}
			if sp.style.faint {
				fgCol = blendColor(fgCol, bgCol, 0.48)
			}

			xStart := padX + sp.col*fb.cellW
			if hasBG {
				rect := image.Rect(xStart, yTop, xStart+sp.width*fb.cellW, yTop+fb.cellH)
				draw.Draw(img, rect, &image.Uniform{C: bgCol}, image.Point{}, draw.Src)
			}

			face := fb.regular
			if sp.style.bold {
				face = fb.bold
			}
			d := &font.Drawer{
				Dst:  img,
				Src:  image.NewUniform(fgCol),
				Face: face,
			}
			curCol := sp.col
			for _, r := range sp.text {
				rw := ansi.StringWidth(string(r))
				if r != ' ' {
					d.Dot = fixed.P(padX+curCol*fb.cellW, yBase)
					d.DrawString(string(r))
				}
				curCol += rw
			}
			if sp.style.underline {
				uy := yBase + 2
				if uy < yTop+fb.cellH {
					uRect := image.Rect(xStart, uy, xStart+sp.width*fb.cellW, uy+1)
					draw.Draw(img, uRect, &image.Uniform{C: fgCol}, image.Point{}, draw.Src)
				}
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}
	return buf.Bytes(), nil
}

func parseHexColor(hex string) color.RGBA {
	s := strings.TrimPrefix(hex, "#")
	if len(s) != 6 {
		return color.RGBA{R: 226, G: 232, B: 240, A: 255}
	}
	r, _ := strconv.ParseUint(s[0:2], 16, 8)
	g, _ := strconv.ParseUint(s[2:4], 16, 8)
	b, _ := strconv.ParseUint(s[4:6], 16, 8)
	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
}

func blendColor(fg, bg color.RGBA, alpha float64) color.RGBA {
	return color.RGBA{
		R: uint8(float64(fg.R)*alpha + float64(bg.R)*(1-alpha)),
		G: uint8(float64(fg.G)*alpha + float64(bg.G)*(1-alpha)),
		B: uint8(float64(fg.B)*alpha + float64(bg.B)*(1-alpha)),
		A: 255,
	}
}

func drawCircle(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r {
				img.SetRGBA(cx+dx, cy+dy, c)
			}
		}
	}
}
