package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"birthseed/internal/sim"
)

var (
	visaMatrixFilterModes = []string{"all", "free_movement", "dnv", "golden", "zero_tax", "dual_cit", "eligible_now"}
	visaMatrixSortModes   = []string{"odds", "tax", "col", "upfront", "nat_years", "name"}
)

// OpenVisaMatrixModal opens the read-only 186-country Global Visa & Mobility Matrix modal.
func (m *Model) OpenVisaMatrixModal() {
	m.Playing = false
	m.VisaMatrixCursor = 0
	m.VisaMatrixSearchActive = false
	m.setPaneOffset("visa_matrix_rows", 0)
	m.openModal("visa_matrix")
}

func (m *Model) activeVisaMatrixFilter() sim.VisaMatrixFilter {
	mode := "all"
	if m.VisaMatrixModeIdx >= 0 && m.VisaMatrixModeIdx < len(visaMatrixFilterModes) {
		mode = visaMatrixFilterModes[m.VisaMatrixModeIdx]
	}
	sortBy := "odds"
	if m.VisaMatrixSortIdx >= 0 && m.VisaMatrixSortIdx < len(visaMatrixSortModes) {
		sortBy = visaMatrixSortModes[m.VisaMatrixSortIdx]
	}
	return sim.VisaMatrixFilter{
		VisaMode:    mode,
		SortBy:      sortBy,
		SearchQuery: m.VisaMatrixSearch,
	}
}

func (m *Model) handleVisaMatrixKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.VisaMatrixSearchActive {
		switch msg.Type {
		case tea.KeyCtrlC:
			m.Quitting = true
			return m, tea.Quit
		case tea.KeyEsc:
			if m.VisaMatrixSearch != "" {
				m.VisaMatrixSearch = ""
				m.VisaMatrixCursor = 0
			} else {
				m.VisaMatrixSearchActive = false
			}
			return m, nil
		case tea.KeyEnter:
			m.VisaMatrixSearchActive = false
			return m, nil
		case tea.KeyBackspace:
			runes := []rune(m.VisaMatrixSearch)
			if len(runes) > 0 {
				m.VisaMatrixSearch = string(runes[:len(runes)-1])
				m.VisaMatrixCursor = 0
			}
			return m, nil
		case tea.KeyRunes:
			m.VisaMatrixSearch += string(msg.Runes)
			m.VisaMatrixCursor = 0
			return m, nil
		case tea.KeySpace:
			m.VisaMatrixSearch += " "
			m.VisaMatrixCursor = 0
			return m, nil
		default:
			return m, nil
		}
	}
	return m.handleVisaMatrixKey(NormalizeKey(msg))
}

func (m *Model) handleVisaMatrixKey(key string) (tea.Model, tea.Cmd) {
	if m.client() == nil {
		return m, nil
	}
	view := m.client().QueryVisaMatrix(m.Lang, m.activeVisaMatrixFilter())
	switch key {
	case "/":
		m.VisaMatrixSearchActive = true
		return m, nil
	case "esc", "q":
		if m.VisaMatrixSearch != "" {
			m.VisaMatrixSearch = ""
			m.VisaMatrixCursor = 0
			return m, nil
		}
		m.CloseModal("visa_matrix")
		return m, nil
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "up":
		if m.VisaMatrixCursor > 0 {
			m.VisaMatrixCursor--
		}
	case "down":
		if m.VisaMatrixCursor+1 < len(view.Rows) {
			m.VisaMatrixCursor++
		}
	case "1":
		m.VisaMatrixModeIdx = 0
		m.VisaMatrixCursor = 0
	case "2":
		m.VisaMatrixModeIdx = 1
		m.VisaMatrixCursor = 0
	case "3":
		m.VisaMatrixModeIdx = 2
		m.VisaMatrixCursor = 0
	case "4":
		m.VisaMatrixModeIdx = 3
		m.VisaMatrixCursor = 0
	case "5":
		m.VisaMatrixModeIdx = 4
		m.VisaMatrixCursor = 0
	case "6":
		m.VisaMatrixModeIdx = 5
		m.VisaMatrixCursor = 0
	case "7":
		m.VisaMatrixModeIdx = 6
		m.VisaMatrixCursor = 0
	case "f":
		m.VisaMatrixModeIdx = (m.VisaMatrixModeIdx + 1) % len(visaMatrixFilterModes)
		m.VisaMatrixCursor = 0
	case "s":
		m.VisaMatrixSortIdx = (m.VisaMatrixSortIdx + 1) % len(visaMatrixSortModes)
		m.VisaMatrixCursor = 0
	case "c":
		if m.VisaMatrixCursor >= 0 && m.VisaMatrixCursor < len(view.Rows) {
			row := view.Rows[m.VisaMatrixCursor]
			m.AddCityToComparison(row.PrimaryCityDefID)
			m.CloseModal("visa_matrix")
			m.OpenCityCompareModal()
		}
	case "enter":
		if m.VisaMatrixCursor >= 0 && m.VisaMatrixCursor < len(view.Rows) {
			iso := view.Rows[m.VisaMatrixCursor].ISO3
			m.CloseModal("visa_matrix")
			m.OpenMobilityModal(iso)
		}
	}
	return m, nil
}

// RenderVisaMatrixModal renders the read-only 186-country Visa & Mobility Matrix inside a responsive modal frame.
func (m *Model) RenderVisaMatrixModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	innerW := clampInt(width-6, 56, 108)
	innerH := clampInt(height-8, 12, 28)

	var view sim.VisaMatrixView
	if m.client() != nil {
		view = m.client().QueryVisaMatrix(m.Lang, m.activeVisaMatrixFilter())
	}
	if m.VisaMatrixCursor >= len(view.Rows) {
		m.VisaMatrixCursor = maxInt(len(view.Rows)-1, 0)
	}

	modeKey := "ui.planner.visa.filter_all"
	switch visaMatrixFilterModes[clampInt(m.VisaMatrixModeIdx, 0, len(visaMatrixFilterModes)-1)] {
	case "free_movement":
		modeKey = "ui.planner.visa.filter_free"
	case "dnv":
		modeKey = "ui.planner.visa.filter_dnv"
	case "golden":
		modeKey = "ui.planner.visa.filter_golden"
	case "zero_tax":
		modeKey = "ui.planner.visa.filter_zero_tax"
	case "dual_cit":
		modeKey = "ui.planner.visa.filter_dual"
	case "eligible_now":
		modeKey = "ui.planner.visa.filter_eligible"
	}
	sortRaw := visaMatrixSortModes[clampInt(m.VisaMatrixSortIdx, 0, len(visaMatrixSortModes)-1)]
	sortName := m.tr("ui.planner.visa.sort_" + sortRaw)

	var lines []string
	lines = append(lines, m.Theme.PanelTitle.Render(ClampLine(m.tr("ui.planner.visa.title"), innerW)))
	metaLine := fmt.Sprintf(
		pickLang(ru, "Passports: %s | Filter [F]: %s (%d/%d) | Sort [S]: %s | [/] Search: %s", "Паспорта: %s | Фильтр [F]: %s (%d/%d) | Сорт. [S]: %s | [/] Поиск: %s"),
		strings.Join(view.PassportISO3s, ","), m.tr(modeKey), view.MatchedCountries, view.TotalCountries, sortName,
		func() string {
			if m.VisaMatrixSearchActive {
				return m.VisaMatrixSearch + "_"
			}
			if m.VisaMatrixSearch != "" {
				return m.VisaMatrixSearch
			}
			return "-"
		}(),
	)
	lines = append(lines, m.Theme.Muted.Render(ClampLine(metaLine, innerW)))
	lines = append(lines, m.Theme.RuleLine(innerW))

	listStartLine := -1
	var rowScroll int
	var rowEnd int
	if len(view.Rows) == 0 {
		lines = append(lines, m.Theme.Muted.Render(ClampLine(m.tr("ui.planner.visa.empty"), innerW)))
	} else {
		hdr := padRightCols("ISO", 5) + padRightCols(m.tr("ui.planner.visa.col_country"), 19) +
			padRightCols(m.tr("ui.planner.visa.col_status"), 14) + padRightCols(m.tr("ui.planner.visa.col_odds"), 6) +
			padRightCols(m.tr("ui.planner.visa.col_pit"), 6) + padRightCols(m.tr("ui.planner.visa.col_expat"), 12) +
			padRightCols(m.tr("ui.planner.visa.col_col"), 6) + padRightCols(m.tr("ui.planner.visa.col_upfront"), 10) +
			m.tr("ui.planner.visa.col_dual")
		lines = append(lines, m.Theme.Badge.Render(ClampLine(hdr, innerW)))
		listH := maxInt(innerH-8, 4)
		scroll := m.paneOffset("visa_matrix_rows")
		if m.VisaMatrixCursor < scroll {
			scroll = m.VisaMatrixCursor
		} else if m.VisaMatrixCursor >= scroll+listH {
			scroll = m.VisaMatrixCursor - listH + 1
		}
		scroll = clampInt(scroll, 0, maxInt(len(view.Rows)-listH, 0))
		m.setPaneOffset("visa_matrix_rows", scroll)

		rowScroll = scroll
		rowEnd = minInt(scroll+listH, len(view.Rows))
		listStartLine = len(lines)
		yesText := m.tr("ui.planner.visa.yes")
		noText := m.tr("ui.planner.visa.no")
		for i := scroll; i < rowEnd; i++ {
			r := view.Rows[i]
			dual := noText
			if r.DualCitAllowed {
				dual = yesText
			}
			curMark := " "
			if i == m.VisaMatrixCursor {
				curMark = ">"
			}
			rowStr := padRightCols(curMark+r.ISO3, 5) +
				padRightCols(r.CountryName, 19) +
				padRightCols(r.VisaStatusText, 14) +
				padRightCols(fmt.Sprintf("%3d%%", r.SkilledOddsPct), 6) +
				padRightCols(fmt.Sprintf("%4.0f%%", r.IncomeTaxPct), 6) +
				padRightCols(r.ExpatRegimeText, 12) +
				padRightCols(fmt.Sprintf("%.2fx", r.COLMult), 6) +
				padRightCols(r.UpfrontCostText, 10) +
				dual
			st := m.Theme.Value
			if i == m.VisaMatrixCursor {
				st = m.Theme.Selected
			} else if r.IsCurrentCountry {
				st = m.Theme.Positive
			}
			lines = append(lines, st.Render(ClampLine(rowStr, innerW)))
		}
		if m.VisaMatrixCursor >= 0 && m.VisaMatrixCursor < len(view.Rows) {
			sel := view.Rows[m.VisaMatrixCursor]
			dnvYes := noText
			if sel.DNVEligible {
				dnvYes = yesText
			}
			detail := fmt.Sprintf(
				pickLang(ru, "%s (%s) | DNV: %s (%d%%) | Nat: %dy | Lang: %s %d%%",
					"%s (%s) | Кочевник: %s (%d%%) | Гражд.: %dл | Язык: %s %d%%"),
				sel.PrimaryCityName, sel.ISO3, dnvYes, sel.DNVOddsPct, sel.NaturalizationYears,
				sel.HostLangName, sel.HostLangFluency,
			)
			lines = append(lines, m.Theme.RuleLine(innerW))
			lines = append(lines, m.Theme.Badge.Render(ClampLine(detail, innerW)))
		}
	}

	footerLineIdx := len(lines)
	lines = append(lines, m.Theme.Muted.Render(ClampLine(m.tr("ui.planner.visa.footer"), innerW)))
	boxW := minInt(innerW+6, width)
	box := m.Theme.RenderModalSurface(boxW, 1, 2, false, strings.Join(lines, "\n"))
	boxH := lipgloss.Height(box)
	ox := maxInt((width-lipgloss.Width(box))/2, 0)
	oy := maxInt((height-boxH)/2, 0)
	if listStartLine >= 0 {
		for i := rowScroll; i < rowEnd; i++ {
			idx := i
			y := oy + 2 + listStartLine + (i - rowScroll)
			m.addHit(ox+2, y, ox+boxW-3, y, func(mod *Model) tea.Cmd {
				mod.VisaMatrixCursor = idx
				return nil
			})
		}
	}
	fy := oy + 2 + footerLineIdx
	m.addHit(ox+boxW-16, fy, ox+boxW-3, fy, func(mod *Model) tea.Cmd {
		return mod.closeModal("visa_matrix")
	})
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}
