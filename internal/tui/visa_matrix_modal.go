package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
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
	return m.handleVisaMatrixKey(NormalizeKeyForLang(msg, m.Lang))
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
	fm := kit.ComputeModalFrame(width, height, 108, 78)
	innerW := fm.InnerW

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

	closeBtn := m.tr("ui.tui.close_esc")
	hdrLine := m.Theme.JoinLeftRight(
		m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.planner.visa.title"), maxInt(innerW-ansi.StringWidth(closeBtn)-2, 12), m.Theme.ASCII)),
		m.Theme.Muted.Render(closeBtn),
		innerW,
	)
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

	yesText := m.tr("ui.planner.visa.yes")
	noText := m.tr("ui.planner.visa.no")
	compactCols := innerW < 86
	formatHdr := func(w int) string {
		if compactCols {
			return ClampLine(
				padRightCols("ISO", 5)+
					padRightCols(m.tr("ui.planner.visa.col_country"), 14)+
					padRightCols(m.tr("ui.planner.visa.col_status"), 12)+
					padRightCols(m.tr("ui.planner.visa.col_odds"), 5)+
					padRightCols(m.tr("ui.planner.visa.col_pit"), 5)+
					padRightCols(m.tr("ui.planner.visa.col_col"), 6)+
					padRightCols(m.tr("ui.planner.visa.col_upfront"), 9)+
					m.tr("ui.planner.visa.col_dual"),
				w,
			)
		}
		return ClampLine(
			padRightCols("ISO", 5)+
				padRightCols(m.tr("ui.planner.visa.col_country"), 19)+
				padRightCols(m.tr("ui.planner.visa.col_status"), 14)+
				padRightCols(m.tr("ui.planner.visa.col_odds"), 6)+
				padRightCols(m.tr("ui.planner.visa.col_pit"), 6)+
				padRightCols(m.tr("ui.planner.visa.col_expat"), 12)+
				padRightCols(m.tr("ui.planner.visa.col_col"), 6)+
				padRightCols(m.tr("ui.planner.visa.col_upfront"), 10)+
				m.tr("ui.planner.visa.col_dual"),
			w,
		)
	}

	buildBody := func(w int) ([]string, []PaneHit) {
		if len(view.Rows) == 0 {
			return []string{m.Theme.Muted.Render(ClampLine(m.tr("ui.planner.visa.empty"), w))}, nil
		}
		b := make([]string, 0, len(view.Rows))
		hits := make([]PaneHit, 0, len(view.Rows))
		for i, r := range view.Rows {
			dual := noText
			if r.DualCitAllowed {
				dual = yesText
			}
			curMark := " "
			if i == m.VisaMatrixCursor {
				curMark = ">"
			}
			var rowStr string
			if compactCols {
				rowStr = padRightCols(curMark+r.ISO3, 5) +
					padRightCols(r.CountryName, 14) +
					padRightCols(r.VisaStatusText, 12) +
					padRightCols(fmt.Sprintf("%3d%%", r.SkilledOddsPct), 5) +
					padRightCols(fmt.Sprintf("%3.0f%%", r.IncomeTaxPct), 5) +
					padRightCols(fmt.Sprintf("%.2fx", r.COLMult), 6) +
					padRightCols(r.UpfrontCostText, 9) +
					dual
			} else {
				rowStr = padRightCols(curMark+r.ISO3, 5) +
					padRightCols(r.CountryName, 19) +
					padRightCols(r.VisaStatusText, 14) +
					padRightCols(fmt.Sprintf("%3d%%", r.SkilledOddsPct), 6) +
					padRightCols(fmt.Sprintf("%4.0f%%", r.IncomeTaxPct), 6) +
					padRightCols(r.ExpatRegimeText, 12) +
					padRightCols(fmt.Sprintf("%.2fx", r.COLMult), 6) +
					padRightCols(r.UpfrontCostText, 10) +
					dual
			}
			st := m.Theme.Value
			if i == m.VisaMatrixCursor {
				st = m.Theme.Selected
			} else if r.IsCurrentCountry {
				st = m.Theme.Positive
			}
			idx := i
			hits = append(hits, PaneHit{
				LineIdx: len(b),
				X1:      0,
				X2:      maxInt(w-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.VisaMatrixCursor = idx
					return nil
				},
			})
			b = append(b, st.Render(ClampLine(rowStr, w)))
		}
		return b, hits
	}

	topLines := []string{
		hdrLine,
		m.Theme.Muted.Render(ClampLine(metaLine, innerW)),
		m.Theme.RuleLine(innerW),
	}
	var bottomLines []string
	if len(view.Rows) > 0 {
		topLines = append(topLines, m.Theme.Badge.Render(formatHdr(innerW)))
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
		bottomLines = append(bottomLines,
			m.Theme.RuleLine(innerW),
			m.Theme.Badge.Render(ClampLine(detail, innerW)),
		)
	}
	bottomLines = append(bottomLines,
		m.Theme.RuleLine(innerW),
		m.Theme.Muted.Render(ClampLine(m.tr("ui.planner.visa.footer"), innerW)),
	)

	bodyH := maxInt(fm.MaxBodyH-len(topLines)-len(bottomLines), 4)
	bodyLines, paneHits := buildBody(innerW)
	if len(bodyLines) > bodyH && innerW >= 8 {
		bodyLines, paneHits = buildBody(innerW - 1)
	}
	reqOff := m.paneOffset("visa_matrix_rows")
	if len(view.Rows) > 0 {
		reqOff = m.ensureCursorVisible("visa_matrix_rows", m.VisaMatrixCursor, m.VisaMatrixCursor, m.VisaMatrixCursor, bodyH)
	}
	paneRendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "visa_matrix_rows",
		Width:    innerW,
		Height:   bodyH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("visa_matrix_rows", actOff)

	lines := make([]string, 0, len(topLines)+bodyH+len(bottomLines))
	lines = append(lines, topLines...)
	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, bottomLines...)
	footerLineIdx := len(lines) - 1

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	closeW := ansi.StringWidth(closeBtn)
	m.addHit(startX+maxInt(innerW-closeW, 0), startY, minInt(startX+innerW-1, width-1), startY, func(mod *Model) tea.Cmd {
		return mod.closeModal("visa_matrix")
	})
	m.registerPaneHits(startX, startY+paneRelY, relHits)
	m.registerPaneRect("visa_matrix_rows", startX, startY+paneRelY, minInt(startX+innerW-1, width-1), minInt(startY+paneRelY+bodyH-1, height-1), maxOff)
	m.addHit(startX+maxInt(innerW-14, 0), startY+footerLineIdx, minInt(startX+innerW-1, width-1), startY+footerLineIdx, func(mod *Model) tea.Cmd {
		return mod.closeModal("visa_matrix")
	})
	return m.Theme.ClampFrame(placed, width, height)
}
