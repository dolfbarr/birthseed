package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"worldline/internal/kernel"
	"worldline/internal/sim"
)

// OpenGlobalSearch opens the Layer-1 bilingual 1,080-city SimLOD search & promotion overlay.
func (m *Model) OpenGlobalSearch() {
	m.pauseForModal()
	m.ShowGlobalSearch = true
	m.GlobalSearchQuery = ""
	m.GlobalSearchCursor = 0
}

// handleGlobalSearchKey traps raw Unicode/Cyrillic runes at Layer 1 so typing city queries
// never triggers single-key shortcuts; Enter routes Promote & Relocate through Action Preview.
func (m *Model) handleGlobalSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		m.Quitting = true
		return m, tea.Quit
	case tea.KeyEsc:
		m.ShowGlobalSearch = false
		m.GlobalSearchQuery = ""
		m.GlobalSearchCursor = 0
		return m, m.maybeResumeAutoPlay()
	case tea.KeyUp, tea.KeyCtrlP:
		if m.GlobalSearchCursor > 0 {
			m.GlobalSearchCursor--
		}
		return m, nil
	case tea.KeyDown, tea.KeyCtrlN:
		matches := m.Engine.SearchGlobalCities(m.Lang, m.GlobalSearchQuery, 30)
		if m.GlobalSearchCursor+1 < len(matches) {
			m.GlobalSearchCursor++
		}
		return m, nil
	case tea.KeyBackspace:
		runes := []rune(m.GlobalSearchQuery)
		if len(runes) > 0 {
			m.GlobalSearchQuery = string(runes[:len(runes)-1])
			m.GlobalSearchCursor = 0
		}
		return m, nil
	case tea.KeyEnter:
		matches := m.Engine.SearchGlobalCities(m.Lang, m.GlobalSearchQuery, 30)
		m.ShowGlobalSearch = false
		m.GlobalSearchQuery = ""
		if len(matches) == 0 {
			m.GlobalSearchCursor = 0
			return m, nil
		}
		idx := minInt(maxInt(m.GlobalSearchCursor, 0), len(matches)-1)
		chosen := matches[idx]
		m.GlobalSearchCursor = 0
		raw, _ := sim.MarshalPayload(sim.PromoteAndRelocatePayload{GlobalCityID: chosen.CityID})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdPromoteAndRelocate, Payload: raw})
	case tea.KeyCtrlV:
		matches := m.Engine.SearchGlobalCities(m.Lang, m.GlobalSearchQuery, 30)
		targetISO := ""
		if len(matches) > 0 {
			idx := minInt(maxInt(m.GlobalSearchCursor, 0), len(matches)-1)
			targetISO = matches[idx].CountryISO3
		}
		m.ShowGlobalSearch = false
		m.GlobalSearchQuery = ""
		m.GlobalSearchCursor = 0
		m.OpenMobilityModal(targetISO)
		return m, nil
	case tea.KeySpace:
		m.GlobalSearchQuery += " "
		m.GlobalSearchCursor = 0
		return m, nil
	case tea.KeyRunes:
		if isMouseEscapeFragment(msg.Runes, msg.Paste) {
			return m, nil
		}
		if len(msg.Runes) > 0 {
			m.GlobalSearchQuery += string(msg.Runes)
			m.GlobalSearchCursor = 0
		}
		return m, nil
	default:
		return m, nil
	}
}

// RenderGlobalSearchModal renders the centered 180-country / 1,080-city SimLOD search overlay.
func (m *Model) RenderGlobalSearchModal(width, height int) string {
	m.clearHits()
	boxW := minInt(width-4, 98)
	if boxW < 68 {
		boxW = width - 2
	}
	innerW := maxInt(boxW-6, 24)
	maxRows := height - 11
	if maxRows < 5 {
		maxRows = 5
	}
	if maxRows > 14 {
		maxRows = 14
	}

	summary := m.Engine.QuerySimLODSummary()
	matches := m.Engine.SearchGlobalCities(m.Lang, m.GlobalSearchQuery, 30)
	if m.GlobalSearchCursor >= len(matches) {
		m.GlobalSearchCursor = maxInt(len(matches)-1, 0)
	}

	ruleChar := "─"
	if m.Theme.ASCII {
		ruleChar = "-"
	}
	counter := fmt.Sprintf("%d countries · %d cities", summary.TotalCountries, summary.TotalCities)
	if m.Lang == "ru" {
		counter = fmt.Sprintf("%d стран · %d гор.", summary.TotalCountries, summary.TotalCities)
	}
	header := joinLeftRight(m.Theme.PanelTitle.Render(m.tr("ui.globalsearch.title")), m.Theme.Muted.Render(counter), innerW)

	var inputLine string
	if m.GlobalSearchQuery == "" {
		inputLine = m.Theme.Badge.Render("> ") + m.Theme.Muted.Render(FitWidth(m.tr("ui.globalsearch.placeholder"), innerW-2))
	} else {
		inputLine = m.Theme.Selected.Render(FitWidth("> "+m.GlobalSearchQuery+"_", innerW))
	}

	lines := []string{
		header,
		inputLine,
		m.Theme.Rule.Render(strings.Repeat(ruleChar, innerW)),
	}

	var rowHits []struct {
		relY int
		idx  int
	}
	if len(matches) == 0 {
		lines = append(lines, m.Theme.Muted.Render(FitWidth("  "+m.tr("ui.globalsearch.empty"), innerW)))
	} else {
		start := 0
		if m.GlobalSearchCursor >= maxRows {
			start = m.GlobalSearchCursor - maxRows + 1
		}
		end := minInt(start+maxRows, len(matches))
		for i := start; i < end; i++ {
			ci := matches[i]
			prefix := "  "
			if i == m.GlobalSearchCursor {
				prefix = "> "
			}
			ru := m.Lang == "ru"
			tag := pickLang(ru, "[World]", "[Мир]")
			if ci.Promoted {
				tag = pickLang(ru, "[Active]", "[Активен]")
			}
			perMo := pickLang(ru, "/mo", "/мес.")
			left := fmt.Sprintf("%s%s, %s", prefix, ci.CityName, ci.CountryName)
			cityCurr := kernel.ResourceID(strings.ToLower(ci.CurrencyCode))
			if cityCurr == "" {
				cityCurr = kernel.ReserveCurrency
			}
			wageText := m.formatMoney(ci.MedianFormalWage, cityCurr)
			distPart := ""
			if ci.DistanceText != "" && innerW >= 78 {
				distPart = " · " + ci.DistanceText
			}
			movePart := ""
			if ci.MoveCostText != "" {
				movePart = " · " + pickLang(ru, "Move ", "Переезд ") + ci.MoveCostText
			}
			visaTag := tag
			if ci.VisaStatusText != "" {
				visaTag = "[" + ci.VisaStatusText + "]"
			}
			right := fmt.Sprintf("%s%s · COL %.2fx%s%s · %s",
				wageText, perMo, ci.COLMult, movePart, distPart, visaTag)
			if innerW < 70 {
				right = fmt.Sprintf("%s%s · %s %s", wageText, perMo, ci.MoveCostText, visaTag)
			}
			row := FitWidth(joinLeftRight(left, right, innerW), innerW)
			rowHits = append(rowHits, struct {
				relY int
				idx  int
			}{relY: len(lines), idx: i})
			if i == m.GlobalSearchCursor {
				lines = append(lines, m.Theme.Selected.Render(row))
			} else if ci.Promoted {
				lines = append(lines, m.Theme.Positive.Render(row))
			} else {
				lines = append(lines, m.Theme.Value.Render(row))
			}
		}
	}

	footRelY := len(lines) + 1
	footText := m.tr("ui.globalsearch.footer") + pickLang(m.Lang == "ru", " · [Ctrl+V] Visas", " · [Ctrl+V] Визы")
	lines = append(lines,
		m.Theme.Rule.Render(strings.Repeat(ruleChar, innerW)),
		m.Theme.Footer.Render(FitWidth(footText, innerW)),
	)

	modal := m.Theme.ModalBox.Width(boxW).Render(strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)
	modalH := lipgloss.Height(modal)
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 3
	startY := maxInt((height-modalH)/2, 0) + 2
	for _, rh := range rowHits {
		idxCopy := rh.idx
		y := startY + rh.relY
		m.addHit(startX, y, minInt(startX+innerW-1, width-1), y, func(mod *Model) tea.Cmd {
			mod.GlobalSearchCursor = idxCopy
			_, cmd := mod.handleGlobalSearchKey(tea.KeyMsg{Type: tea.KeyEnter})
			return cmd
		})
	}
	fy := startY + footRelY
	m.addHit(startX, fy, minInt(startX+innerW-1, width-1), fy, func(mod *Model) tea.Cmd {
		_, cmd := mod.handleGlobalSearchKey(tea.KeyMsg{Type: tea.KeyCtrlV})
		return cmd
	})
	return ClampFrame(placed, width, height)
}
