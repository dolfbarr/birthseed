package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

func (m *Model) filteredGlobalCities(limit int) []sim.GlobalCityRow {
	if m.client() == nil {
		return nil
	}
	if m.GlobalSearchRegionFilter == "" {
		return m.client().SearchGlobalCities(m.Lang, m.GlobalSearchQuery, limit)
	}
	raw := m.client().SearchGlobalCities(m.Lang, m.GlobalSearchQuery, 2000)
	var out []sim.GlobalCityRow
	for _, ci := range raw {
		if m.GlobalSearchRegionFilter == "core" && !ci.Promoted {
			continue
		}
		if m.GlobalSearchRegionFilter == "world" && ci.Promoted {
			continue
		}
		out = append(out, ci)
		if len(out) >= limit {
			break
		}
	}
	return out
}

// OpenGlobalSearch opens the Layer-1 bilingual 1,080-city SimLOD search & promotion overlay.
func (m *Model) OpenGlobalSearch() {
	m.openModal("global_search")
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
		m.GlobalSearchQuery = ""
		m.GlobalSearchCursor = 0
		return m, m.closeModal("global_search")
	case tea.KeyUp, tea.KeyCtrlP:
		if m.GlobalSearchCursor > 0 {
			m.GlobalSearchCursor--
		}
		return m, nil
	case tea.KeyDown, tea.KeyCtrlN:
		matches := m.filteredGlobalCities(30)
		if m.GlobalSearchCursor+1 < len(matches) {
			m.GlobalSearchCursor++
		}
		return m, nil
	case tea.KeyCtrlR:
		m.GlobalSearchRegionFilter = cycleOptionIndex([]string{"", "core", "world"}, m.GlobalSearchRegionFilter, 1)
		m.GlobalSearchCursor = 0
		return m, nil
	case tea.KeyBackspace, tea.KeyCtrlH:
		runes := []rune(m.GlobalSearchQuery)
		if len(runes) > 0 {
			m.GlobalSearchQuery = string(runes[:len(runes)-1])
			m.GlobalSearchCursor = 0
		}
		return m, nil
	case tea.KeyEnter:
		matches := m.filteredGlobalCities(30)
		m.GlobalSearchQuery = ""
		if len(matches) == 0 {
			m.GlobalSearchCursor = 0
			return m, m.closeModal("global_search")
		}
		idx := min(max(m.GlobalSearchCursor, 0), len(matches)-1)
		chosen := matches[idx]
		m.GlobalSearchCursor = 0
		m.popModal("global_search")
		m.ensureStack().PopByID("global_search")
		m.clearHits()
		raw, _ := sim.MarshalPayload(sim.PromoteAndRelocatePayload{GlobalCityID: chosen.CityID})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdPromoteAndRelocate, Payload: raw})
	case tea.KeyCtrlV:
		matches := m.filteredGlobalCities(30)
		targetISO := ""
		if len(matches) > 0 {
			idx := min(max(m.GlobalSearchCursor, 0), len(matches)-1)
			targetISO = matches[idx].CountryISO3
		}
		m.GlobalSearchQuery = ""
		m.GlobalSearchCursor = 0
		m.popModal("global_search")
		m.ensureStack().PopByID("global_search")
		m.clearHits()
		m.OpenMobilityModal(targetISO)
		return m, nil
	case tea.KeySpace:
		m.GlobalSearchQuery += " "
		m.GlobalSearchCursor = 0
		return m, nil
	case tea.KeyRunes:
		if msg.Alt || isMouseEscapeFragment(msg.Runes, msg.Paste) {
			return m, nil
		}
		if len(msg.Runes) == 1 && msg.Runes[0] == ' ' {
			m.GlobalSearchQuery += " "
			m.GlobalSearchCursor = 0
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
	ru := m.Lang == "ru"
	fm := kit.ComputeModalFrame(width, height, 98, 76)
	innerW := fm.InnerW
	maxRows := kit.ClampInt(height-9-2*fm.PadV, 5, 14)

	summary := m.client().QuerySimLODSummary()
	matches := m.filteredGlobalCities(30)
	if m.GlobalSearchCursor >= len(matches) {
		m.GlobalSearchCursor = max(len(matches)-1, 0)
	}

	counter := fmt.Sprintf("%d countries · %d cities", summary.TotalCountries, summary.TotalCities)
	if ru {
		counter = fmt.Sprintf("%d стран · %d гор.", summary.TotalCountries, summary.TotalCities)
	}
	header := m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(m.tr("ui.globalsearch.title")), m.Theme.Muted.Render(counter), innerW)

	var inputLine string
	if m.GlobalSearchQuery == "" {
		inputLine = m.Theme.Badge.Render("> ") + m.Theme.Muted.Render(m.Theme.FitWidth(m.tr("ui.globalsearch.placeholder"), innerW-2))
	} else {
		inputLine = m.Theme.Selected.Render(m.Theme.FitWidth("> "+m.GlobalSearchQuery+"_", innerW))
	}

	lines := []string{
		header,
		inputLine,
		m.Theme.RuleLine(innerW),
	}

	var rowHits []struct {
		relY int
		idx  int
	}
	if len(matches) == 0 {
		lines = append(lines, m.Theme.Muted.Render(m.Theme.FitWidth("  "+m.tr("ui.globalsearch.empty"), innerW)))
	} else {
		start := 0
		if m.GlobalSearchCursor >= maxRows {
			start = m.GlobalSearchCursor - maxRows + 1
		}
		end := min(start+maxRows, len(matches))
		for i := start; i < end; i++ {
			ci := matches[i]
			prefix := "  "
			if i == m.GlobalSearchCursor {
				prefix = "> "
			}
			tag := kit.PickLang(ru, "[World]", "[Мир]")
			if ci.Promoted {
				tag = kit.PickLang(ru, "[Active]", "[Активен]")
			}
			perMo := kit.PickLang(ru, "/mo", "/мес.")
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
				movePart = " · " + kit.PickLang(ru, "Move ", "Переезд ") + ci.MoveCostText
			}
			visaTag := tag
			if ci.VisaStatusText != "" {
				visaTag = "[" + ci.VisaStatusText + "]"
			}
			colStr := m.trParams("ui.tui.col_mult", map[string]kernel.ParamValue{"Mult": kernel.StrParam(fmt.Sprintf("%.2f", ci.COLMult))})
			right := fmt.Sprintf("%s%s · %s%s%s · %s",
				wageText, perMo, colStr, movePart, distPart, visaTag)
			if innerW < 70 {
				right = fmt.Sprintf("%s%s · %s %s", wageText, perMo, ci.MoveCostText, visaTag)
			}
			row := m.Theme.FitWidth(m.Theme.JoinLeftRight(left, right, innerW), innerW)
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
	enterBtn := kit.PickLang(ru, "[Enter: Relocate]", "[Enter: Переехать]")
	escBtn := kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	visasBtn := kit.PickLang(ru, "[Ctrl+V: Visas]", "[Ctrl+V: Визы]")
	tierVal := kit.PickLang(ru, "All", "Все")
	switch m.GlobalSearchRegionFilter {
	case "core":
		tierVal = kit.PickLang(ru, "Core", "База")
	case "world":
		tierVal = kit.PickLang(ru, "World", "Мир")
	}
	tierBtn := fmt.Sprintf("[Ctrl+R: %s]", tierVal)
	type actHit struct {
		x1, x2 int
		fn     func(*Model) tea.Cmd
	}
	var footHits []actHit
	buttons := []kit.ActionButton{
		{Label: enterBtn, Style: m.Theme.Positive, Disabled: len(matches) == 0},
		{Label: tierBtn, Style: m.Theme.Badge},
		{Label: escBtn, Style: m.Theme.Muted},
		{Label: visasBtn, Style: m.Theme.Badge},
	}
	btnFns := []func(*Model) tea.Cmd{
		func(mod *Model) tea.Cmd {
			_, cmd := mod.handleGlobalSearchKey(tea.KeyMsg{Type: tea.KeyEnter})
			return cmd
		},
		func(mod *Model) tea.Cmd {
			_, cmd := mod.handleGlobalSearchKey(tea.KeyMsg{Type: tea.KeyCtrlR})
			return cmd
		},
		func(mod *Model) tea.Cmd {
			mod.GlobalSearchQuery = ""
			mod.GlobalSearchCursor = 0
			return mod.closeModal("global_search")
		},
		func(mod *Model) tea.Cmd {
			_, cmd := mod.handleGlobalSearchKey(tea.KeyMsg{Type: tea.KeyCtrlV})
			return cmd
		},
	}
	var enabledIdx []int
	for idx, b := range buttons {
		if !b.Disabled {
			enabledIdx = append(enabledIdx, idx)
			buttons[idx].OnClick = func() tea.Cmd { return nil }
		}
	}
	hitCursor := 0
	footBar := kit.RenderActionBar(buttons, " · ", innerW, m.Theme, func(x1, x2 int, _ func() tea.Cmd) {
		if hitCursor < len(enabledIdx) {
			bIdx := enabledIdx[hitCursor]
			footHits = append(footHits, actHit{x1: x1, x2: x2, fn: btnFns[bIdx]})
			hitCursor++
		}
	})
	lines = append(lines,
		m.Theme.RuleLine(innerW),
		m.Theme.FitWidth(footBar, innerW),
	)

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	for _, rh := range rowHits {
		idxCopy := rh.idx
		y := startY + rh.relY
		m.addHit(startX, y, min(startX+innerW-1, width-1), y, func(mod *Model) tea.Cmd {
			mod.GlobalSearchCursor = idxCopy
			_, cmd := mod.handleGlobalSearchKey(tea.KeyMsg{Type: tea.KeyEnter})
			return cmd
		})
	}
	fy := startY + footRelY
	for _, fh := range footHits {
		m.addHit(startX+fh.x1, fy, min(startX+fh.x2, width-1), fy, fh.fn)
	}
	return m.Theme.ClampFrame(placed, width, height)
}
