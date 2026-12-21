package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

var defaultCompareCityPool = []string{
	"modern:city:berlin",
	"modern:city:singapore",
	"modern:city:nyc",
	"modern:city:tokyo",
	"modern:city:istanbul",
	"modern:city:lagos",
}

func padRightCols(s string, cols int) string {
	s = ClampLine(s, cols)
	w := ansi.StringWidth(s)
	if w >= cols {
		return s
	}
	return s + strings.Repeat(" ", cols-w)
}

// OpenCityCompareModal opens the read-only 2-to-3 City Comparison modal.
func (m *Model) OpenCityCompareModal() {
	m.Playing = false
	m.openModal("city_compare")
}

// AddCityToComparison pins a city DefID into the City Comparison target slots (deduplicated, max 2 targets).
func (m *Model) AddCityToComparison(cityDefID string) {
	cityDefID = strings.TrimSpace(cityDefID)
	if cityDefID == "" {
		return
	}
	if len(m.CityCompareSlots) == 0 {
		m.CityCompareSlots = []string{cityDefID}
		return
	}
	for _, existing := range m.CityCompareSlots {
		if existing == cityDefID {
			return
		}
	}
	if len(m.CityCompareSlots) == 1 {
		m.CityCompareSlots = append(m.CityCompareSlots, cityDefID)
		return
	}
	m.CityCompareSlots[1] = m.CityCompareSlots[0]
	m.CityCompareSlots[0] = cityDefID
}

func (m *Model) cycleCityCompareSlot(slotIdx int) {
	pool := defaultCompareCityPool
	if m.client() != nil {
		w := m.cachedWorld()
		if len(w.Cities) >= 2 {
			pool = make([]string, 0, len(w.Cities))
			for _, ci := range w.Cities {
				if !ci.IsCurrent && ci.DefID != "" {
					pool = append(pool, ci.DefID)
				}
			}
			if len(pool) == 0 {
				pool = defaultCompareCityPool
			}
		}
	}
	for len(m.CityCompareSlots) <= slotIdx {
		m.CityCompareSlots = append(m.CityCompareSlots, pool[len(m.CityCompareSlots)%len(pool)])
	}
	cur := m.CityCompareSlots[slotIdx]
	nextIdx := 0
	for i, id := range pool {
		if id == cur {
			nextIdx = (i + 1) % len(pool)
			break
		}
	}
	m.CityCompareSlots[slotIdx] = pool[nextIdx]
}

func (m *Model) handleCityCompareKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		m.CloseModal("city_compare")
		return m, nil
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "2":
		m.cycleCityCompareSlot(0)
	case "3":
		m.cycleCityCompareSlot(1)
	case "x":
		m.CloseModal("city_compare")
		m.OpenVisaMatrixModal()
	}
	return m, nil
}

// RenderCityCompareModal renders side-by-side comparison metrics for 2 to 3 cities (read-only).
func (m *Model) RenderCityCompareModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	innerW := clampInt(width-6, 56, 108)

	var view sim.CityComparisonView
	if m.client() != nil {
		view = m.client().QueryCityComparison(m.Lang, m.CityCompareSlots)
	}

	var lines []string
	lines = append(lines, m.Theme.PanelTitle.Render(ClampLine(m.tr("ui.planner.city.title"), innerW)))
	lines = append(lines, m.Theme.Muted.Render(ClampLine(m.tr("ui.planner.city.hint"), innerW)))
	lines = append(lines, m.Theme.RuleLine(innerW))

	cols := view.Columns
	if len(cols) > 3 {
		cols = cols[:3]
	}
	if len(cols) == 0 {
		lines = append(lines, m.Theme.Muted.Render(pickLang(ru, "No cities available.", "Нет доступных городов.")))
	} else {
		lblW := 18
		colW := maxInt((innerW-lblW)/len(cols), 12)
		fmtRow := func(label string, vals []string, st lipgloss.Style) string {
			var b strings.Builder
			b.WriteString(padRightCols(label, lblW))
			for _, v := range vals {
				b.WriteString(padRightCols(v, colW))
			}
			return st.Render(ClampLine(b.String(), innerW))
		}
		fmtUSD := func(amt kernel.Amount) string {
			if m.client() != nil {
				return m.client().FormatDisplayMoney(amt, kernel.ReserveCurrency)
			}
			return fmt.Sprintf("$%d", amt/100)
		}

		headers := make([]string, len(cols))
		for i, c := range cols {
			tag := c.CityName + " (" + c.CountryISO3 + ")"
			if c.IsCurrent {
				tag = "* " + tag
			}
			headers[i] = tag
		}
		lines = append(lines, fmtRow(pickLang(ru, "Metric", "Показатель"), headers, m.Theme.Badge))
		lines = append(lines, m.Theme.RuleLine(innerW))

		addMetric := func(label string, fn func(sim.CityComparisonColumn) string, st lipgloss.Style) {
			vals := make([]string, len(cols))
			for i, c := range cols {
				vals[i] = fn(c)
			}
			lines = append(lines, fmtRow(label, vals, st))
		}

		addMetric(pickLang(ru, "Est. Gross/mo", "Доход/мес."), func(c sim.CityComparisonColumn) string { return fmtUSD(c.EstActorGrossUSD) }, m.Theme.Value)
		addMetric(pickLang(ru, "Eff. Tax %", "Эфф. налог"), func(c sim.CityComparisonColumn) string { return fmt.Sprintf("%.1f%%", c.EstEffectiveTaxPct) }, m.Theme.Value)
		addMetric(pickLang(ru, "Rent/mo", "Аренда/мес."), func(c sim.CityComparisonColumn) string { return fmtUSD(c.EstMonthlyRentUSD) }, m.Theme.Value)
		addMetric(pickLang(ru, "Living/mo", "Жизнь/мес."), func(c sim.CityComparisonColumn) string { return fmtUSD(c.EstMonthlyLivingUSD) }, m.Theme.Value)
		addMetric(pickLang(ru, "Net Save/mo", "Остаток/мес."), func(c sim.CityComparisonColumn) string { return fmtUSD(c.EstNetMonthlySaveUSD) }, m.Theme.Positive)
		addMetric(pickLang(ru, "COL Delta", "Индекс цен"), func(c sim.CityComparisonColumn) string { return fmt.Sprintf("%+d%%", c.COLDeltaPct) }, m.Theme.Value)
		addMetric(pickLang(ru, "Visa Status", "Виза"), func(c sim.CityComparisonColumn) string { return c.VisaStatusText }, m.Theme.Value)
		addMetric(pickLang(ru, "Upfront Move", "Переезд"), func(c sim.CityComparisonColumn) string { return fmtUSD(c.UpfrontMoveCostUSD) }, m.Theme.Value)
		addMetric(pickLang(ru, "Language", "Язык"), func(c sim.CityComparisonColumn) string { return c.HostLangSummary }, m.Theme.Value)
		addMetric(pickLang(ru, "TZ Delta", "Час. пояс"), func(c sim.CityComparisonColumn) string {
			return fmt.Sprintf("%+dh (%s)", c.TimezoneDeltaHours, c.RemoteSyncPenaltyText)
		}, m.Theme.Value)
		addMetric(pickLang(ru, "Stability / RoL", "Стаб. / Право"), func(c sim.CityComparisonColumn) string { return fmt.Sprintf("%d / %d", c.StabilityScore, c.RuleOfLaw) }, m.Theme.Value)
		addMetric(pickLang(ru, "Hazards S/F/H", "Риски С/Н/Ж"), func(c sim.CityComparisonColumn) string {
			return fmt.Sprintf("%d%%/%d%%/%d%%", c.SeismicHazardPct, c.FloodHazardPct, c.WildfireHazardPct)
		}, m.Theme.Muted)
		addMetric(pickLang(ru, "Distance", "Дистанция"), func(c sim.CityComparisonColumn) string { return c.DistanceText }, m.Theme.Muted)
	}

	lines = append(lines, m.Theme.RuleLine(innerW))
	footerLineIdx := len(lines)
	footer := pickLang(ru,
		"[2] Cycle Col 2  [3] Cycle Col 3  [X] Visa Matrix  [Tab] Min  [Esc] Close",
		"[2] Город 2  [3] Город 3  [X] Матрица виз  [Tab] Свернуть  [Esc] Закрыть",
	)
	lines = append(lines, m.Theme.Muted.Render(ClampLine(footer, innerW)))
	boxW := minInt(innerW+6, width)
	box := m.Theme.RenderModalSurface(boxW, 1, 2, false, strings.Join(lines, "\n"))
	boxH := lipgloss.Height(box)
	ox := maxInt((width-lipgloss.Width(box))/2, 0)
	oy := maxInt((height-boxH)/2, 0)
	fy := oy + 2 + footerLineIdx
	m.addHit(ox+boxW-16, fy, ox+boxW-3, fy, func(mod *Model) tea.Cmd {
		return mod.closeModal("city_compare")
	})
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}
