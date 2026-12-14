package kit

import (
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ColorMode selects semantic palette tuning for normal, colorblind-safe, or high-contrast terminals.
type ColorMode string

const (
	ColorModeDefault      ColorMode = "default"
	ColorModeOkabeIto     ColorMode = "colorblind_okabe_ito"
	ColorModeHighContrast ColorMode = "high_contrast"
)

// ColorPolarity selects light/dark background resolution for terminal contrast pairs.
type ColorPolarity string

const (
	PolarityAuto  ColorPolarity = "auto"
	PolarityDark  ColorPolarity = "dark"
	PolarityLight ColorPolarity = "light"
)

// NormalizeColorMode normalizes raw config/CLI strings onto supported ColorMode constants.
func NormalizeColorMode(raw string) ColorMode {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(ColorModeOkabeIto), "okabe_ito", "colorblind":
		return ColorModeOkabeIto
	case string(ColorModeHighContrast), "high-contrast", "aaa":
		return ColorModeHighContrast
	default:
		return ColorModeDefault
	}
}

// NormalizeColorPolarity normalizes raw config/CLI strings onto supported ColorPolarity constants.
func NormalizeColorPolarity(raw string) ColorPolarity {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(PolarityDark):
		return PolarityDark
	case string(PolarityLight):
		return PolarityLight
	default:
		return PolarityAuto
	}
}

// ThemeOptions configures accessible Lipgloss theme construction.
type ThemeOptions struct {
	ASCII             bool
	ForceColorUnicode bool
	ColorMode         ColorMode
	Polarity          ColorPolarity
}

// Theme holds contrast-calibrated Lipgloss styles with NO_COLOR, ColorMode, Polarity, and ASCII fallbacks.
type Theme struct {
	ASCII     bool
	NoColor   bool
	ColorMode ColorMode
	Polarity  ColorPolarity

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

	SectionHeader lipgloss.Style
	TableHeader   lipgloss.Style
	RailPositive  lipgloss.Style
	RailNegative  lipgloss.Style
	RailWarning   lipgloss.Style
	PillMuted     lipgloss.Style
	PillOK        lipgloss.Style
	PillWarn      lipgloss.Style
	PillCrit      lipgloss.Style
	ScrollRail    lipgloss.Style
	ScrollThumb   lipgloss.Style
}

// RuleLine returns a horizontal divider of visible cell width using ASCII hyphens or Unicode box-drawing rules.
func (t Theme) RuleLine(width int) string {
	if width <= 0 {
		return ""
	}
	ch := "─"
	if t.ASCII {
		ch = "-"
	}
	return t.Rule.Render(strings.Repeat(ch, width))
}

// FitWidth truncates or pads s strictly to width terminal cells using Theme's ASCII ellipsis setting.
func (t Theme) FitWidth(s string, width int) string {
	return FitWidth(s, width, t.ASCII)
}

// ClampLine truncates a single rendered line so its visible cell width never exceeds width.
func (t Theme) ClampLine(s string, width int) string {
	return ClampLine(s, width, t.ASCII)
}

// ClampFrame strictly ensures frame has at most height lines and every line <= width cells.
func (t Theme) ClampFrame(rendered string, width, height int) string {
	return ClampFrame(rendered, width, height, t.ASCII)
}

// JoinLeftRight aligns left and right segments within width cells using Theme's ASCII mode.
func (t Theme) JoinLeftRight(left, right string, width int) string {
	return JoinLeftRight(left, right, width, t.ASCII)
}

// NewTheme builds a dark/light-safe AdaptiveColor theme respecting NO_COLOR and TERM=dumb.
func NewTheme(ascii, forceColorUnicode bool) Theme {
	return NewThemeWithOptions(ThemeOptions{
		ASCII:             ascii,
		ForceColorUnicode: forceColorUnicode,
		ColorMode:         ColorModeDefault,
		Polarity:          PolarityAuto,
	})
}

// NewThemeWithOptions builds a Theme honoring ASCII, NO_COLOR, ColorMode, and Polarity without mutating global lipgloss state.
func NewThemeWithOptions(opts ThemeOptions) Theme {
	ascii := opts.ASCII
	noColor := !opts.ForceColorUnicode && (os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb")
	if !opts.ForceColorUnicode && os.Getenv("TERM") == "dumb" {
		ascii = true
	}
	mode := NormalizeColorMode(string(opts.ColorMode))
	pol := NormalizeColorPolarity(string(opts.Polarity))

	border := lipgloss.RoundedBorder()
	if ascii {
		border = lipgloss.ASCIIBorder()
	}

	if noColor {
		return Theme{
			ASCII:         ascii,
			NoColor:       true,
			ColorMode:     mode,
			Polarity:      pol,
			Brand:         lipgloss.NewStyle().Bold(true),
			CharName:      lipgloss.NewStyle().Bold(true),
			TabActive:     lipgloss.NewStyle().Bold(true).Underline(true),
			TabIdle:       lipgloss.NewStyle(),
			Rule:          lipgloss.NewStyle(),
			Muted:         lipgloss.NewStyle(),
			Label:         lipgloss.NewStyle().Bold(true),
			Value:         lipgloss.NewStyle(),
			Positive:      lipgloss.NewStyle().Bold(true),
			Negative:      lipgloss.NewStyle().Bold(true).Underline(true),
			Warning:       lipgloss.NewStyle().Bold(true).Italic(true),
			Critical:      lipgloss.NewStyle().Bold(true).Reverse(true).Padding(0, 1),
			Selected:      lipgloss.NewStyle().Reverse(true),
			PanelTitle:    lipgloss.NewStyle().Bold(true),
			PanelBox:      lipgloss.NewStyle().Border(border).Padding(0, 1),
			ModalBox:      lipgloss.NewStyle().Border(border).Padding(1, 2),
			IntrBox:       lipgloss.NewStyle().Border(border).Padding(1, 2),
			Locked:        lipgloss.NewStyle(),
			Badge:         lipgloss.NewStyle().Bold(true).Underline(true),
			Footer:        lipgloss.NewStyle(),
			SectionHeader: lipgloss.NewStyle().Bold(true),
			TableHeader:   lipgloss.NewStyle().Bold(true).Underline(true),
			RailPositive:  lipgloss.NewStyle().Bold(true),
			RailNegative:  lipgloss.NewStyle().Bold(true).Underline(true),
			RailWarning:   lipgloss.NewStyle().Bold(true).Italic(true),
			PillMuted:     lipgloss.NewStyle().Padding(0, 1),
			PillOK:        lipgloss.NewStyle().Bold(true).Padding(0, 1),
			PillWarn:      lipgloss.NewStyle().Bold(true).Italic(true).Padding(0, 1),
			PillCrit:      lipgloss.NewStyle().Bold(true).Reverse(true).Padding(0, 1),
			ScrollRail:    lipgloss.NewStyle(),
			ScrollThumb:   lipgloss.NewStyle().Bold(true),
		}
	}

	pal := resolvePalette(mode)
	accent := resolveColor(pal.accentL, pal.accentD, pol)
	brandBg := resolveColor(pal.brandBgL, pal.brandBgD, pol)
	brandFg := resolveColor(pal.brandFgL, pal.brandFgD, pol)
	posCol := resolveColor(pal.posL, pal.posD, pol)
	negCol := resolveColor(pal.negL, pal.negD, pol)
	warnCol := resolveColor(pal.warnL, pal.warnD, pol)
	critBg := resolveColor(pal.critBgL, pal.critBgD, pol)
	critFg := resolveColor(pal.critFgL, pal.critFgD, pol)
	labelCol := resolveColor(pal.labelL, pal.labelD, pol)
	mutedCol := resolveColor(pal.mutedL, pal.mutedD, pol)
	lockedCol := resolveColor(pal.lockedL, pal.lockedD, pol)
	borderCol := resolveColor(pal.borderL, pal.borderD, pol)
	selBg := resolveColor(pal.selBgL, pal.selBgD, pol)
	selFg := resolveColor(pal.selFgL, pal.selFgD, pol)
	textCol := resolveColor(pal.textL, pal.textD, pol)
	secHdrCol := resolveColor(pal.secHdrL, pal.secHdrD, pol)
	tblHdrCol := resolveColor(pal.tblHdrL, pal.tblHdrD, pol)
	railPosCol := resolveColor(pal.railPosL, pal.railPosD, pol)
	railNegCol := resolveColor(pal.railNegL, pal.railNegD, pol)
	railWarnCol := resolveColor(pal.railWarnL, pal.railWarnD, pol)
	pillMutedBg := resolveColor(pal.pillMutedBgL, pal.pillMutedBgD, pol)
	pillOkBg := resolveColor(pal.pillOkBgL, pal.pillOkBgD, pol)
	pillWarnBg := resolveColor(pal.pillWarnBgL, pal.pillWarnBgD, pol)
	scrollRailCol := resolveColor(pal.scrollRailL, pal.scrollRailD, pol)
	scrollThumbCol := resolveColor(pal.scrollThumbL, pal.scrollThumbD, pol)

	negStyle := lipgloss.NewStyle().Bold(true).Foreground(negCol)
	if mode == ColorModeHighContrast {
		negStyle = negStyle.Underline(true)
	}

	return Theme{
		ASCII:         ascii,
		NoColor:       false,
		ColorMode:     mode,
		Polarity:      pol,
		Brand:         lipgloss.NewStyle().Bold(true).Foreground(brandFg).Background(brandBg).Padding(0, 1),
		CharName:      lipgloss.NewStyle().Bold(true).Foreground(textCol),
		TabActive:     lipgloss.NewStyle().Bold(true).Foreground(accent).Underline(true),
		TabIdle:       lipgloss.NewStyle().Foreground(labelCol),
		Rule:          lipgloss.NewStyle().Foreground(borderCol),
		Muted:         lipgloss.NewStyle().Foreground(mutedCol),
		Label:         lipgloss.NewStyle().Foreground(labelCol),
		Value:         lipgloss.NewStyle().Foreground(textCol),
		Positive:      lipgloss.NewStyle().Bold(true).Foreground(posCol),
		Negative:      negStyle,
		Warning:       lipgloss.NewStyle().Bold(true).Foreground(warnCol),
		Critical:      lipgloss.NewStyle().Bold(true).Foreground(critFg).Background(critBg).Padding(0, 1),
		Selected:      lipgloss.NewStyle().Bold(true).Foreground(selFg).Background(selBg),
		PanelTitle:    lipgloss.NewStyle().Bold(true).Foreground(accent),
		PanelBox:      lipgloss.NewStyle().Border(border).BorderForeground(borderCol).Padding(0, 1),
		ModalBox:      lipgloss.NewStyle().Border(border).BorderForeground(accent).Padding(1, 2),
		IntrBox:       lipgloss.NewStyle().Border(border).BorderForeground(negCol).Padding(1, 2),
		Locked:        lipgloss.NewStyle().Foreground(lockedCol),
		Badge:         lipgloss.NewStyle().Bold(true).Foreground(accent),
		Footer:        lipgloss.NewStyle().Foreground(mutedCol),
		SectionHeader: lipgloss.NewStyle().Bold(true).Foreground(secHdrCol),
		TableHeader:   lipgloss.NewStyle().Bold(true).Foreground(tblHdrCol),
		RailPositive:  lipgloss.NewStyle().Foreground(railPosCol),
		RailNegative:  lipgloss.NewStyle().Foreground(railNegCol),
		RailWarning:   lipgloss.NewStyle().Foreground(railWarnCol),
		PillMuted:     lipgloss.NewStyle().Foreground(labelCol).Background(pillMutedBg).Padding(0, 1),
		PillOK:        lipgloss.NewStyle().Bold(true).Foreground(posCol).Background(pillOkBg).Padding(0, 1),
		PillWarn:      lipgloss.NewStyle().Bold(true).Foreground(warnCol).Background(pillWarnBg).Padding(0, 1),
		PillCrit:      lipgloss.NewStyle().Bold(true).Foreground(critFg).Background(critBg).Padding(0, 1),
		ScrollRail:    lipgloss.NewStyle().Foreground(scrollRailCol),
		ScrollThumb:   lipgloss.NewStyle().Foreground(scrollThumbCol),
	}
}

func resolveColor(light, dark lipgloss.CompleteColor, pol ColorPolarity) lipgloss.TerminalColor {
	switch pol {
	case PolarityDark:
		return dark
	case PolarityLight:
		return light
	default:
		return lipgloss.CompleteAdaptiveColor{Light: light, Dark: dark}
	}
}

type themePalette struct {
	accentL, accentD           lipgloss.CompleteColor
	brandBgL, brandBgD         lipgloss.CompleteColor
	brandFgL, brandFgD         lipgloss.CompleteColor
	posL, posD                 lipgloss.CompleteColor
	negL, negD                 lipgloss.CompleteColor
	warnL, warnD               lipgloss.CompleteColor
	critBgL, critBgD           lipgloss.CompleteColor
	critFgL, critFgD           lipgloss.CompleteColor
	labelL, labelD             lipgloss.CompleteColor
	mutedL, mutedD             lipgloss.CompleteColor
	lockedL, lockedD           lipgloss.CompleteColor
	borderL, borderD           lipgloss.CompleteColor
	selBgL, selBgD             lipgloss.CompleteColor
	selFgL, selFgD             lipgloss.CompleteColor
	textL, textD               lipgloss.CompleteColor
	secHdrL, secHdrD           lipgloss.CompleteColor
	tblHdrL, tblHdrD           lipgloss.CompleteColor
	railPosL, railPosD         lipgloss.CompleteColor
	railNegL, railNegD         lipgloss.CompleteColor
	railWarnL, railWarnD       lipgloss.CompleteColor
	pillMutedBgL, pillMutedBgD lipgloss.CompleteColor
	pillOkBgL, pillOkBgD       lipgloss.CompleteColor
	pillWarnBgL, pillWarnBgD   lipgloss.CompleteColor
	scrollRailL, scrollRailD   lipgloss.CompleteColor
	scrollThumbL, scrollThumbD lipgloss.CompleteColor
}

func cc(tc, a256, ansi16 string) lipgloss.CompleteColor {
	return lipgloss.CompleteColor{TrueColor: tc, ANSI256: a256, ANSI: ansi16}
}

func resolvePalette(mode ColorMode) themePalette {
	base := themePalette{
		accentL:      cc("#0369A1", "25", "4"),
		accentD:      cc("#38BDF8", "75", "14"),
		brandBgL:     cc("#0369A1", "25", "4"),
		brandBgD:     cc("#0EA5E9", "39", "14"),
		brandFgL:     cc("#FFFFFF", "15", "15"),
		brandFgD:     cc("#0B1120", "16", "0"),
		posL:         cc("#15803D", "28", "2"),
		posD:         cc("#4ADE80", "84", "10"),
		negL:         cc("#B91C1C", "124", "1"),
		negD:         cc("#F87171", "203", "9"),
		warnL:        cc("#B45309", "130", "3"),
		warnD:        cc("#FBBF24", "220", "11"),
		critBgL:      cc("#B91C1C", "124", "1"),
		critBgD:      cc("#EF4444", "196", "9"),
		critFgL:      cc("#FFFFFF", "15", "15"),
		critFgD:      cc("#0B1120", "16", "0"),
		labelL:       cc("#475569", "240", "8"),
		labelD:       cc("#94A3B8", "246", "7"),
		mutedL:       cc("#64748B", "242", "8"),
		mutedD:       cc("#94A3B8", "246", "7"),
		lockedL:      cc("#475569", "240", "8"),
		lockedD:      cc("#94A3B8", "246", "7"),
		borderL:      cc("#CBD5E1", "252", "7"),
		borderD:      cc("#334155", "237", "8"),
		selBgL:       cc("#DBEAFE", "189", "7"),
		selBgD:       cc("#1E293B", "235", "8"),
		selFgL:       cc("#0F172A", "16", "0"),
		selFgD:       cc("#F8FAFC", "15", "15"),
		textL:        cc("#0F172A", "16", "0"),
		textD:        cc("#E2E8F0", "254", "7"),
		secHdrL:      cc("#1F2937", "236", "0"),
		secHdrD:      cc("#E2E8F0", "254", "15"),
		tblHdrL:      cc("#475569", "240", "8"),
		tblHdrD:      cc("#94A3B8", "246", "7"),
		railPosL:     cc("#15803D", "28", "2"),
		railPosD:     cc("#34D399", "79", "10"),
		railNegL:     cc("#B91C1C", "124", "1"),
		railNegD:     cc("#F87171", "203", "9"),
		railWarnL:    cc("#B45309", "130", "3"),
		railWarnD:    cc("#FBBF24", "220", "11"),
		pillMutedBgL: cc("#E2E8F0", "254", "7"),
		pillMutedBgD: cc("#1E293B", "235", "8"),
		pillOkBgL:    cc("#DCFCE7", "194", "7"),
		pillOkBgD:    cc("#14532D", "22", "0"),
		pillWarnBgL:  cc("#FEF3C7", "230", "7"),
		pillWarnBgD:  cc("#451A03", "52", "0"),
		scrollRailL:  cc("#CBD5E1", "252", "7"),
		scrollRailD:  cc("#334155", "237", "8"),
		scrollThumbL: cc("#64748B", "242", "8"),
		scrollThumbD: cc("#94A3B8", "246", "7"),
	}

	switch mode {
	case ColorModeOkabeIto:
		base.accentL = cc("#8C2D62", "89", "5")
		base.accentD = cc("#D68FB5", "175", "13")
		base.brandBgL = cc("#8C2D62", "89", "5")
		base.brandBgD = cc("#D68FB5", "175", "13")
		base.posL = cc("#0072B2", "25", "4")
		base.posD = cc("#56B4E9", "74", "12")
		base.railPosL = base.posL
		base.railPosD = base.posD
		base.warnL = cc("#8C5300", "94", "3")
		base.warnD = cc("#F0E442", "227", "11")
		base.railWarnL = base.warnL
		base.railWarnD = base.warnD
		base.negL = cc("#B83A00", "130", "1")
		base.negD = cc("#FF7A3D", "209", "9")
		base.railNegL = base.negL
		base.railNegD = base.negD
		base.critBgL = cc("#B83A00", "130", "1")
		base.critBgD = cc("#FF7A3D", "209", "9")
		base.critFgL = cc("#FFFFFF", "15", "15")
		base.critFgD = cc("#0B1120", "16", "0")
		base.lockedL = cc("#475569", "240", "8")
		base.lockedD = cc("#94A3B8", "246", "7")
		base.selBgL = cc("#DBEAFE", "189", "7")
		base.selBgD = cc("#1E293B", "235", "8")
		base.selFgL = cc("#0F172A", "16", "0")
		base.selFgD = cc("#F8FAFC", "15", "15")
	case ColorModeHighContrast:
		base.accentL = cc("#004488", "24", "4")
		base.accentD = cc("#7DD3FC", "117", "14")
		base.brandBgL = cc("#004488", "24", "4")
		base.brandBgD = cc("#7DD3FC", "117", "14")
		base.posL = cc("#005A32", "22", "2")
		base.posD = cc("#86EFAC", "120", "10")
		base.railPosL = base.posL
		base.railPosD = base.posD
		base.warnL = cc("#7A4100", "94", "3")
		base.warnD = cc("#FDE047", "227", "11")
		base.railWarnL = base.warnL
		base.railWarnD = base.warnD
		base.negL = cc("#990000", "88", "1")
		base.negD = cc("#FCA5A5", "217", "9")
		base.railNegL = base.negL
		base.railNegD = base.negD
		base.critBgL = cc("#990000", "88", "1")
		base.critBgD = cc("#FCA5A5", "217", "9")
		base.critFgL = cc("#FFFFFF", "15", "15")
		base.critFgD = cc("#000000", "16", "0")
		base.lockedL = cc("#475569", "240", "8")
		base.lockedD = cc("#94A3B8", "246", "7")
		base.selBgL = cc("#000000", "16", "0")
		base.selBgD = cc("#FFFFFF", "15", "15")
		base.selFgL = cc("#FFFFFF", "15", "15")
		base.selFgD = cc("#000000", "16", "0")
		base.labelL = cc("#1E293B", "235", "0")
		base.labelD = cc("#E2E8F0", "254", "15")
		base.mutedL = cc("#334155", "237", "8")
		base.mutedD = cc("#CBD5E1", "252", "7")
		base.textL = cc("#000000", "16", "0")
		base.textD = cc("#FFFFFF", "15", "15")
	case ColorModeDefault:
	}
	return base
}
