package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
)

// RenderTooSmallGate renders the fullscreen guard whenever terminal dimensions are below 100x30.
func (m *Model) RenderTooSmallGate(width, height int) string {
	title := m.Theme.Critical.Render(m.tr("ui.too_small.title"))
	body := m.Theme.Value.Render(m.trParams("ui.too_small.body", map[string]kernel.ParamValue{
		"W": kernel.IntParam(int64(width)),
		"H": kernel.IntParam(int64(height)),
	}))
	boxW := minInt(maxInt(width-4, 24), 56)
	box := m.Theme.ModalBox.Width(boxW).Render(title + "\n\n" + body)
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box), width, height)
}

// RenderLaunchFork renders the Age-18 Coming-of-Age Launch Dossier fullscreen selector.
func (m *Model) RenderLaunchFork(width, height int) string {
	world := m.Engine.QueryWorld(m.Lang)
	boxW := minInt(width-4, 82)
	innerW := boxW - 6

	trueMark := "( ) "
	customMark := "( ) "
	if m.LaunchMode == modern.LaunchModeTrueRandom Birth {
		trueMark = "(●) "
		if m.Theme.ASCII {
			trueMark = "(*) "
		}
	} else {
		customMark = "(●) "
		if m.Theme.ASCII {
			customMark = "(*) "
		}
	}

	lines := []string{
		m.Theme.Brand.Render("WORLDLINE") + "  " + m.Theme.PanelTitle.Render(m.tr("ui.launch.title")),
		m.Theme.Muted.Render(fmt.Sprintf("%s  ·  Seed #%d  ·  [%s]", m.tr("ui.launch.subtitle"), m.Seed, strings.ToUpper(m.Lang))),
		"",
	}
	if m.LaunchMode == modern.LaunchModeTrueRandom Birth {
		lines = append(lines,
			m.Theme.Selected.Render(FitWidth(trueMark+m.tr("ui.launch.mode_true"), innerW)),
			m.Theme.Muted.Render(FitWidth(customMark+m.tr("ui.launch.mode_custom"), innerW)),
		)
	} else {
		lines = append(lines,
			m.Theme.Muted.Render(FitWidth(trueMark+m.tr("ui.launch.mode_true"), innerW)),
			m.Theme.Selected.Render(FitWidth(customMark+m.tr("ui.launch.mode_custom"), innerW)),
		)
	}

	lines = append(lines, "", m.Theme.PanelTitle.Render(m.tr("ui.launch.city_label")+":"))
	for i, ci := range world.Cities {
		prefix := "  "
		if i == m.LaunchCityCursor {
			prefix = "> "
		}
		row := FitWidth(fmt.Sprintf("%s%s (%s) · COL %.2fx", prefix, ci.Name, ci.CountryISO3, ci.COLMult), innerW)
		if m.LaunchMode == modern.LaunchModeTrueRandom Birth {
			lines = append(lines, m.Theme.Locked.Render(row))
		} else if i == m.LaunchCityCursor {
			lines = append(lines, m.Theme.Selected.Render(row))
		} else {
			lines = append(lines, m.Theme.Value.Render(row))
		}
	}
	lines = append(lines, "", m.Theme.Footer.Render(FitWidth(m.tr("ui.launch.hint"), innerW)))

	modal := m.Theme.ModalBox.Width(boxW).Render(strings.Join(lines, "\n"))
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal), width, height)
}

// RenderActionPreviewModal renders the 3-part unified Action Preview modal:
// (1) Guaranteed Deltas, (2) Transparent Odds Breakdown, (3) Success/Failure Outcomes.
func (m *Model) RenderActionPreviewModal(prev wire.ActionPreviewDTO, width, height int) string {
	boxW := minInt(width-6, 74)
	innerW := boxW - 6

	lines := []string{
		m.Theme.PanelTitle.Render(fmt.Sprintf("%s — %s", m.tr("ui.preview.title"), prev.CommandType)),
		"",
	}
	if !prev.Valid {
		lines = append(lines,
			m.Theme.Critical.Render(m.tr("ui.preview.invalid")),
			"",
			m.Theme.Negative.Render(FitWidth(prev.ErrorText, innerW)),
			"",
			m.Theme.Muted.Render("[Esc] Close"),
		)
	} else {
		// Part 1: Guaranteed Deltas
		lines = append(lines, m.Theme.Badge.Render(m.tr("ui.preview.guaranteed")))
		if len(prev.GuaranteedDeltas) == 0 {
			lines = append(lines, m.Theme.Muted.Render("  (none)"))
		} else {
			for _, d := range prev.GuaranteedDeltas {
				row := fmt.Sprintf("  %s: %s -> %s (%s)", d.Label.Text, d.Before, d.After, d.Delta)
				lines = append(lines, m.Theme.Value.Render(FitWidth(row, innerW)))
			}
		}

		// Part 2: Transparent Odds Breakdown
		lines = append(lines, "", m.Theme.Badge.Render(m.tr("ui.preview.odds")))
		if prev.Odds == nil || prev.Odds.Deterministic {
			lines = append(lines, m.Theme.Positive.Render("  "+m.tr("ui.preview.deterministic")))
		} else {
			oddsLine := fmt.Sprintf("  Base %.0f%% -> Final %.0f%%", prev.Odds.BaseRate*100, prev.Odds.FinalOdds*100)
			if m.Lang == "ru" {
				oddsLine = fmt.Sprintf("  База %.0f%% -> Итого %.0f%%", prev.Odds.BaseRate*100, prev.Odds.FinalOdds*100)
			}
			lines = append(lines, m.Theme.Value.Render(oddsLine))
			for _, f := range prev.Odds.Factors {
				row := fmt.Sprintf("    %s: %+.0f%%", f.Source.Text, f.Delta*100)
				style := m.Theme.Positive
				if f.Delta < 0 {
					style = m.Theme.Negative
				}
				lines = append(lines, style.Render(FitWidth(row, innerW)))
			}
		}

		// Part 3: Success / Failure Outcomes
		if len(prev.OnSuccess) > 0 || len(prev.OnFailure) > 0 {
			lines = append(lines, "", m.Theme.Badge.Render(m.tr("ui.preview.outcomes")))
			for _, d := range prev.OnSuccess {
				row := fmt.Sprintf("  + %s: %s (%s)", d.Label.Text, d.After, d.Delta)
				lines = append(lines, m.Theme.Positive.Render(FitWidth(row, innerW)))
			}
			for _, d := range prev.OnFailure {
				row := fmt.Sprintf("  - %s: %s (%s)", d.Label.Text, d.After, d.Delta)
				lines = append(lines, m.Theme.Negative.Render(FitWidth(row, innerW)))
			}
		}
		lines = append(lines, "", m.Theme.Footer.Render(m.tr("ui.preview.confirm")))
	}

	modal := m.Theme.ModalBox.Width(boxW).Render(strings.Join(lines, "\n"))
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal), width, height)
}

// RenderInterruptModal renders the blocking FIFO head PendingInterrupt decision dialog.
func (m *Model) RenderInterruptModal(intr kernel.PendingInterrupt, width, height int) string {
	boxW := minInt(width-6, 74)
	innerW := boxW - 6

	title := m.Engine.RenderTextRef(m.Lang, intr.Title)
	body := m.Engine.RenderTextRef(m.Lang, intr.Body)
	lines := []string{
		m.Theme.Critical.Render(m.tr("ui.interrupt.title")),
		"",
		m.Theme.PanelTitle.Render(FitWidth(title, innerW)),
		m.Theme.Value.Render(FitWidth(body, innerW)),
		"",
	}
	for i, ch := range intr.Choices {
		prefix := "  "
		if i == m.InterruptCursor {
			prefix = "> "
		}
		row := FitWidth(fmt.Sprintf("%s[%d] %s", prefix, i+1, m.Engine.RenderTextRef(m.Lang, ch.Label)), innerW)
		if i == m.InterruptCursor {
			lines = append(lines, m.Theme.Selected.Render(row))
		} else {
			lines = append(lines, m.Theme.Value.Render(row))
		}
	}
	lines = append(lines, "", m.Theme.Footer.Render(m.tr("ui.interrupt.choose")))
	modal := m.Theme.IntrBox.Width(boxW).Render(strings.Join(lines, "\n"))
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal), width, height)
}
