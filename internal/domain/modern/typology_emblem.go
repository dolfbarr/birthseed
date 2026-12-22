package modern

import (
	"fmt"
	"math"
	"strings"
)

// TypologyPalette holds deterministic WCAG-safe OKLCH-derived sRGB hex colors for dark & light surfaces.
type TypologyPalette struct {
	HueDeg       float64 `json:"hue_deg"`
	DarkPrimary  string  `json:"dark_primary"`  // >= 7.5:1 on #0b1120
	DarkAccent   string  `json:"dark_accent"`   // >= 7.5:1 on #0b1120
	LightPrimary string  `json:"light_primary"` // >= 6.0:1 on #f8fafc
	LightAccent  string  `json:"light_accent"`  // >= 6.0:1 on #f8fafc
}

const (
	emblemDarkBgHex  = "#0b1120"
	emblemLightBgHex = "#f8fafc"
)

func clampEmblem01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

func linearToSRGBChannel(c float64) float64 {
	c = clampEmblem01(c)
	if c <= 0.0031308 {
		return 12.92 * c
	}
	return 1.055*math.Pow(c, 1.0/2.4) - 0.055
}

func srgbChannelToLinear(c float64) float64 {
	c = clampEmblem01(c)
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func oklabToLinearSRGB(L, a, b float64) (float64, float64, float64) {
	l_ := L + 0.3963377774*a + 0.2158037573*b
	m_ := L - 0.1055613458*a - 0.0638541728*b
	s_ := L - 0.0894841775*a - 1.2914855480*b

	l := l_ * l_ * l_
	m := m_ * m_ * m_
	s := s_ * s_ * s_

	r := +4.0767416621*l - 3.3077115913*m + 0.2309699292*s
	g := -1.2684380046*l + 2.6097574011*m - 0.3413193965*s
	bl := -0.0041960863*l - 0.7034186147*m + 1.7076147010*s
	return r, g, bl
}

func inSRGBGamut(r, g, b float64) bool {
	return r >= 0 && r <= 1 && g >= 0 && g <= 1 && b >= 0 && b <= 1
}

// OklchToSRGBHex converts Ottosson OKLCH (L in [0,1], C >= 0, Hdeg in degrees) to lowercase #rrggbb
// using deterministic 14-step chroma binary search for in-gamut projection.
// Shared identically with internal/webui/assets/js/render_viz.js.
func OklchToSRGBHex(L, C, Hdeg float64) string {
	L = clampEmblem01(L)
	if C < 0 {
		C = 0
	}
	rad := Hdeg * math.Pi / 180.0
	cosH := math.Cos(rad)
	sinH := math.Sin(rad)

	r, g, b := oklabToLinearSRGB(L, C*cosH, C*sinH)
	if !inSRGBGamut(r, g, b) {
		lo, hi := 0.0, C
		for i := 0; i < 14; i++ {
			mid := 0.5 * (lo + hi)
			mr, mg, mb := oklabToLinearSRGB(L, mid*cosH, mid*sinH)
			if inSRGBGamut(mr, mg, mb) {
				lo = mid
			} else {
				hi = mid
			}
		}
		r, g, b = oklabToLinearSRGB(L, lo*cosH, lo*sinH)
	}
	rb := int(math.Round(linearToSRGBChannel(r) * 255.0))
	gb := int(math.Round(linearToSRGBChannel(g) * 255.0))
	bb := int(math.Round(linearToSRGBChannel(b) * 255.0))
	return fmt.Sprintf("#%02x%02x%02x", rb, gb, bb)
}

func parseHexByte(s string) int {
	val := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		val <<= 4
		switch {
		case c >= '0' && c <= '9':
			val |= int(c - '0')
		case c >= 'a' && c <= 'f':
			val |= int(c-'a') + 10
		case c >= 'A' && c <= 'F':
			val |= int(c-'A') + 10
		}
	}
	return val
}

// RelativeLuminanceHex returns WCAG 2.1 relative luminance [0, 1] for a #rrggbb string.
func RelativeLuminanceHex(hexStr string) float64 {
	s := strings.TrimPrefix(strings.TrimSpace(hexStr), "#")
	if len(s) != 6 {
		return 0
	}
	r := srgbChannelToLinear(float64(parseHexByte(s[0:2])) / 255.0)
	g := srgbChannelToLinear(float64(parseHexByte(s[2:4])) / 255.0)
	b := srgbChannelToLinear(float64(parseHexByte(s[4:6])) / 255.0)
	return 0.2126*r + 0.7152*g + 0.0722*b
}

// WCAGContrastRatio computes the WCAG 2.1 contrast ratio [1, 21] between two #rrggbb colors.
func WCAGContrastRatio(hexA, hexB string) float64 {
	l1 := RelativeLuminanceHex(hexA)
	l2 := RelativeLuminanceHex(hexB)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func clampOKLCHForContrast(baseL, baseC, hueDeg float64, bgHex string, minRatio float64, lighten bool) string {
	L := baseL
	C := baseC
	hex := OklchToSRGBHex(L, C, hueDeg)
	for step := 0; step < 30 && WCAGContrastRatio(hex, bgHex) < minRatio; step++ {
		if lighten {
			L = math.Min(0.98, L+0.02)
		} else {
			L = math.Max(0.14, L-0.02)
		}
		if step >= 12 {
			C *= 0.92
		}
		hex = OklchToSRGBHex(L, C, hueDeg)
	}
	return hex
}

// ComputeTypologyPalette deterministically maps a 4-axis typology vector to WCAG-safe OKLCH colors:
// H = (atan2(s_3, s_0)*180/pi + 25) mod 360, chroma scaled by ||s||_2,
// lightness clamped for >= 7.5:1 on dark (#0b1120) and >= 6.0:1 on light (#f8fafc).
func ComputeTypologyPalette(axes [4]int8) TypologyPalette {
	s0 := float64(axes[AxisHorizon])
	s1 := float64(axes[AxisVenture])
	s2 := float64(axes[AxisDevotion])
	s3 := float64(axes[AxisPurpose])

	hue := math.Mod(math.Atan2(s3, s0)*180.0/math.Pi+25.0+360.0, 360.0)
	accentHue := math.Mod(hue+42.0, 360.0)
	norm := math.Sqrt(s0*s0+s1*s1+s2*s2+s3*s3) / 140.0
	if norm < 0.15 {
		norm = 0.15
	} else if norm > 1.0 {
		norm = 1.0
	}
	chroma := 0.07 + 0.11*norm

	return TypologyPalette{
		HueDeg:       math.Round(hue*10.0) / 10.0,
		DarkPrimary:  clampOKLCHForContrast(0.79, chroma, hue, emblemDarkBgHex, 7.5, true),
		DarkAccent:   clampOKLCHForContrast(0.82, chroma*0.85, accentHue, emblemDarkBgHex, 7.5, true),
		LightPrimary: clampOKLCHForContrast(0.42, chroma, hue, emblemLightBgHex, 6.0, false),
		LightAccent:  clampOKLCHForContrast(0.44, chroma*0.85, accentHue, emblemLightBgHex, 6.0, false),
	}
}

// TypologyTUIBadge returns a strict width-1 3-character badge [▣|◎][●|❀|◆|✿][◈|▲]
// guaranteed to render at exactly 3 terminal cells in TUI views.
func TypologyTUIBadge(axes [4]int8) string {
	c0 := "▣"
	if axes[AxisHorizon] >= 0 {
		c0 = "◎"
	}
	var c1 string
	switch {
	case axes[AxisDevotion] < 0 && axes[AxisPurpose] < 0:
		c1 = "●"
	case axes[AxisDevotion] < 0 && axes[AxisPurpose] >= 0:
		c1 = "❀"
	case axes[AxisDevotion] >= 0 && axes[AxisPurpose] < 0:
		c1 = "◆"
	default:
		c1 = "✿"
	}
	c2 := "◈"
	if axes[AxisVenture] >= 0 {
		c2 = "▲"
	}
	return c0 + c1 + c2
}

// BuildTypologyEmblemSVG generates a deterministic compact (< 1.4 KB) inline SVG flower/compass
// emblem (viewBox="0 0 120 120") using <defs>/<use> instancing.
// If aspired != nil, overlays a dashed ghost flower for Lived vs Aspired comparison.
func BuildTypologyEmblemSVG(axes [4]int8, aspired *[4]int8, darkMode bool) string {
	pal := ComputeTypologyPalette(axes)
	pri := pal.LightPrimary
	acc := pal.LightAccent
	if darkMode {
		pri = pal.DarkPrimary
		acc = pal.DarkAccent
	}

	petals := 4 + int(math.Round((float64(axes[AxisDevotion])+100.0)/200.0*6.0))
	if petals < 4 {
		petals = 4
	} else if petals > 10 {
		petals = 10
	}

	// Venture [-100..+100]: rounded botanical petals (-100) vs sharp compass blades (+100).
	vNorm := (float64(axes[AxisVenture]) + 100.0) / 200.0 // 0..1
	ctrlX := 16.0 - 10.0*vNorm                            // 16 (round) -> 6 (blade)
	ctrlY := 34.0 - 12.0*vNorm                            // 34 -> 22
	tipY := 14.0 - 4.0*vNorm                              // 14 -> 10
	petalPath := fmt.Sprintf("M60 54 C%.1f %.1f %.1f %.1f 60 %.1f C%.1f %.1f %.1f %.1f 60 54 Z",
		60.0-ctrlX, ctrlY, 60.0-ctrlX*0.55, tipY+8.0, tipY,
		60.0+ctrlX*0.55, tipY+8.0, 60.0+ctrlX, ctrlY)

	var b strings.Builder
	b.Grow(1024)
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 120" role="img" aria-label="Typology %s">`, ArchetypeCode(axes))
	fmt.Fprintf(&b, `<defs><path id="tp" d="%s"/></defs>`, petalPath)

	// Meridian orbit ring (Horizon: Rooted solid anchor ring vs Global dashed compass meridian).
	if axes[AxisHorizon] < 0 {
		fmt.Fprintf(&b, `<circle cx="60" cy="60" r="52" fill="none" stroke="%s" stroke-width="1.6" opacity="0.65"/>`, acc)
	} else {
		fmt.Fprintf(&b, `<circle cx="60" cy="60" r="52" fill="none" stroke="%s" stroke-width="1.6" stroke-dasharray="5 3" opacity="0.75"/>`, acc)
	}

	// Instanced outer petals via <use> inside one shared styling group (keeps SVG < 1.1 KB even at 10 petals).
	fmt.Fprintf(&b, `<g fill="%s" fill-opacity=".22" stroke="%s" stroke-width="1.5">`, pri, pri)
	for i := 0; i < petals; i++ {
		ang := float64(i) * 360.0 / float64(petals)
		fmt.Fprintf(&b, `<use href="#tp" transform="rotate(%.1f 60 60)"/>`, ang)
	}
	b.WriteString(`</g>`)

	// Optional dashed Aspired ghost flower overlay ("The Life I Wish For").
	if aspired != nil {
		aPal := ComputeTypologyPalette(*aspired)
		aCol := aPal.LightAccent
		if darkMode {
			aCol = aPal.DarkAccent
		}
		aPetals := 4 + int(math.Round((float64(aspired[AxisDevotion])+100.0)/200.0*6.0))
		if aPetals < 4 {
			aPetals = 4
		} else if aPetals > 10 {
			aPetals = 10
		}
		// Compact dashed star/flower polygon tracing the aspired silhouette.
		var pts strings.Builder
		aV := (float64(aspired[AxisVenture]) + 100.0) / 200.0
		outerR := 44.0 + 4.0*aV
		innerR := 20.0 - 6.0*aV
		for i := 0; i < aPetals*2; i++ {
			r := outerR
			if i%2 == 1 {
				r = innerR
			}
			rad := (float64(i)*math.Pi/float64(aPetals) - math.Pi/2.0)
			if i > 0 {
				pts.WriteByte(' ')
			}
			fmt.Fprintf(&pts, "%.1f,%.1f", 60.0+r*math.Cos(rad), 60.0+r*math.Sin(rad))
		}
		fmt.Fprintf(&b, `<polygon points="%s" fill="none" stroke="%s" stroke-width="1.4" stroke-dasharray="3 2" opacity="0.9"/>`, pts.String(), aCol)
	}

	// Center core: faceted diamond (Material < 0) vs open seed-rosette (Civic-Creative >= 0).
	if axes[AxisPurpose] < 0 {
		fmt.Fprintf(&b, `<polygon points="60,48 70,60 60,72 50,60" fill="%s" stroke="%s" stroke-width="1.4"/>`, pri, acc)
	} else {
		fmt.Fprintf(&b, `<circle cx="60" cy="60" r="10" fill="none" stroke="%s" stroke-width="1.8"/><circle cx="60" cy="60" r="3.5" fill="%s"/>`, pri, acc)
	}
	b.WriteString(`</svg>`)
	return b.String()
}
