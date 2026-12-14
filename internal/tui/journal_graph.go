package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

// OpenJournalGraph opens the Visual Life Journal Progress Graph overlay anchored at the latest recorded point.
func (m *Model) OpenJournalGraph() {
	m.pauseForModal()
	ch := m.Engine.QueryCharacter(m.Lang)
	m.ShowJournalGraph = true
	m.GraphEventScroll = 0
	if len(ch.JournalHistory) > 0 {
		m.GraphCursor = len(ch.JournalHistory) - 1
	} else {
		m.GraphCursor = 0
	}
}

func (m *Model) handleJournalGraphKey(key string) (tea.Model, tea.Cmd) {
	ch := m.Engine.QueryCharacter(m.Lang)
	n := len(ch.JournalHistory)
	switch key {
	case "esc", "j":
		m.GraphEventScroll = 0
		return m, m.closeModal("journal_graph")
	case "left":
		if m.GraphCursor > 0 {
			m.GraphCursor--
			m.GraphEventScroll = 0
		}
	case "right":
		if m.GraphCursor+1 < n {
			m.GraphCursor++
			m.GraphEventScroll = 0
		}
	case "up":
		if m.GraphEventScroll > 0 {
			m.GraphEventScroll--
		}
	case "down":
		m.GraphEventScroll++
	case "l":
		m.ToggleLang()
	}
	return m, nil
}

// RenderJournalGraphModal renders the visual life progress charts (Health, Stress, Education, Cash)
// paired with an interactive period selector showing every life event that occurred during that period.
func (m *Model) RenderJournalGraphModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	fm := kit.ComputeModalFrame(width, height, 110, 78)
	innerW := fm.InnerW

	ch := m.Engine.QueryCharacter(m.Lang)
	pts := ch.JournalHistory
	if len(pts) == 0 {
		// Synthesize a single current point so newly born characters always have a valid graph.
		hud := m.cachedHUD()
		pts = []modern.JournalPoint{{
			Tick:        hud.Tick,
			AgeYears:    hud.AgeYears,
			Health:      hud.Health,
			Stress:      hud.Stress,
			Education:   hud.Education,
			CashUSD:     hud.NetWorthUSD,
			NetWorthUSD: hud.NetWorthUSD,
		}}
	}
	m.GraphCursor = clampInt(m.GraphCursor, 0, len(pts)-1)

	chartW := minInt(maxInt(innerW-28, 20), 60)
	// Map chart columns cleanly across available history points.
	sampled := sampleJournalPoints(pts, chartW)
	selCol := 0
	if len(pts) > 1 && len(sampled) > 1 {
		selCol = m.GraphCursor * (len(sampled) - 1) / (len(pts) - 1)
	}
	selPt := pts[m.GraphCursor]

	rule := m.Theme.RuleLine(innerW)

	healthVals := make([]kernel.Amount, len(sampled))
	stressVals := make([]kernel.Amount, len(sampled))
	eduVals := make([]kernel.Amount, len(sampled))
	cashVals := make([]kernel.Amount, len(sampled))
	for i, p := range sampled {
		healthVals[i] = kernel.Amount(p.Health * 100)
		stressVals[i] = kernel.Amount(p.Stress * 100)
		eduVals[i] = kernel.Amount(p.Education * 100)
		cashVals[i] = p.EffectiveNetWorthUSD()
	}

	lblW := 14
	valW := innerW - lblW - chartW - 3
	if valW < 8 {
		valW = 8
	}
	makeSeriesLine := func(enLbl, ruLbl string, vals []kernel.Amount, curText string, style lipgloss.Style) string {
		lbl := enLbl
		if ru {
			lbl = ruLbl
		}
		bar := renderFixedRangeSpark(vals, chartW, m.Theme.ASCII, enLbl != "Net Worth")
		return m.Theme.ClampLine(
			m.Theme.Label.Render(m.Theme.FitWidth(lbl, lblW))+" "+style.Render(bar)+"  "+m.Theme.Value.Render(m.Theme.FitWidth(curText, valW)),
			innerW,
		)
	}

	markerStr := strings.Repeat(" ", selCol) + "▲"
	if m.Theme.ASCII {
		markerStr = strings.Repeat(" ", selCol) + "^"
	}
	markerLine := m.Theme.Label.Render(m.Theme.FitWidth(pickLang(ru, "Period", "Период"), lblW)) + " " + m.Theme.Badge.Render(m.Theme.FitWidth(markerStr, chartW))

	dateStr := m.Engine.State.Clock.FormatLang(selPt.Tick, m.Lang)
	nwText := m.formatMoney(selPt.EffectiveNetWorthUSD(), kernel.ReserveCurrency)
	cashText := m.formatMoney(selPt.CashUSD, kernel.ReserveCurrency)
	snapSummary := fmt.Sprintf("%s  ·  Age %d  ·  Health %.0f  ·  Stress %.0f  ·  Net Worth %s  ·  Cash %s",
		dateStr, selPt.AgeYears, selPt.Health, selPt.Stress, nwText, cashText)
	if ru {
		snapSummary = fmt.Sprintf("%s  ·  Возраст %d  ·  Здоровье %.0f  ·  Стресс %.0f  ·  Капитал %s  ·  Нал. %s",
			dateStr, selPt.AgeYears, selPt.Health, selPt.Stress, nwText, cashText)
	}

	// Filter personal chronicle entries around the selected period (+/- 6 months window).
	winStart := selPt.Tick - 6
	if winStart < 0 {
		winStart = 0
	}
	winEnd := selPt.Tick + 6
	var periodEvents []sim.ChronicleRow
	ws := m.Engine.State
	for i := len(ws.Chronicle) - 1; i >= 0; i-- {
		entry := ws.Chronicle[i]
		if kernel.IsWorldNewsEntry(entry) {
			continue
		}
		if entry.Tick >= winStart && entry.Tick <= winEnd {
			periodEvents = append(periodEvents, sim.ChronicleRow{
				Tick:     entry.Tick,
				Date:     ws.Clock.FormatLang(entry.Tick, m.Lang),
				Category: entry.Category,
				Text:     m.Engine.RenderTextRefAtTick(m.Lang, entry.Text, entry.Tick),
			})
		}
	}

	// Build modal lines.
	titleLine := m.Theme.JoinLeftRight(
		m.Theme.PanelTitle.Render(m.tr("ui.graph.title")),
		m.Theme.Badge.Render(fmt.Sprintf("%s (%d/%d)", ch.FullName, m.GraphCursor+1, len(pts))),
		innerW,
	)

	lines := []string{
		titleLine,
		rule,
		makeSeriesLine("Health", "Здоровье", healthVals, fmt.Sprintf("%.0f / 100", selPt.Health), m.Theme.Positive),
		makeSeriesLine("Stress", "Стресс", stressVals, fmt.Sprintf("%.0f / 100", selPt.Stress), m.Theme.Warning),
		makeSeriesLine("Education", "Образование", eduVals, fmt.Sprintf("%.0f / 100", selPt.Education), m.Theme.Badge),
		makeSeriesLine("Net Worth", "Капитал", cashVals, nwText, m.Theme.Value),
		markerLine,
		rule,
	}
	lines = append(lines, WrapStyledLines(" "+snapSummary, innerW, m.Theme.Selected)...)
	lines = append(lines, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.graph.events_header"), innerW, m.Theme.ASCII)))

	eventBudget := maxInt(height-len(lines)-6-2*fm.PadV, 4)
	contentW := maxInt(innerW-2, 18)
	var evLines []string
	if len(periodEvents) == 0 {
		msg := "Quiet period — steady daily life with no major milestones."
		if ru {
			msg = "Спокойный период — размеренная повседневная жизнь без потрясений."
		}
		evLines = WrapStyledLines(msg, contentW, m.Theme.Muted)
	} else {
		bullet := "• "
		if m.Theme.ASCII {
			bullet = "* "
		}
		for _, ev := range periodEvents {
			tag := humanCategoryLabel(ev.Category, ru)
			evLines = append(evLines, RenderWrappedBullet(bullet, fmt.Sprintf("%s · %s — %s", ev.Date, tag, ev.Text), contentW, m.Theme.Badge, m.Theme.Value)...)
		}
	}
	evStartRelY := len(lines)
	evRendered, _, evMaxOff, evActualOff := RenderScrollablePane(ScrollablePane{
		ID:       "journal_graph_events",
		Width:    innerW,
		Height:   eventBudget,
		Lines:    evLines,
		Offset:   m.GraphEventScroll,
		ShowRail: true,
	}, m.Theme)
	m.GraphEventScroll = evActualOff
	m.setPaneOffset("journal_graph_events", evActualOff)
	lines = append(lines, strings.Split(evRendered, "\n")...)

	prevBtn := pickLang(ru, "[← Prev]", "[← Назад]")
	nextBtn := pickLang(ru, "[Next →]", "[Вперёд →]")
	if m.Theme.ASCII {
		prevBtn = pickLang(ru, "[<- Prev]", "[<- Назад]")
		nextBtn = pickLang(ru, "[Next ->]", "[Вперёд ->]")
	}
	closeBtn := pickLang(ru, "[Esc Close]", "[Esc Закрыть]")
	controls := m.Theme.Badge.Render(prevBtn) + "  " + m.Theme.Badge.Render(nextBtn) + "  " + m.Theme.Muted.Render(closeBtn)
	ctrlRelY := len(lines) + 1
	lines = append(lines,
		"",
		m.Theme.ClampLine(controls, innerW),
		m.Theme.Footer.Render(TruncateTail(m.tr("ui.graph.footer"), innerW, m.Theme.ASCII)),
	)

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)

	// Register exact mouse hit-boxes for clicking anywhere along the 4 charts + scrollable events + Prev/Next/Close buttons!
	contentX := startX
	m.registerPaneRect("journal_graph_events", contentX, startY+evStartRelY, contentX+innerW-1, startY+evStartRelY+maxInt(eventBudget-1, 0), evMaxOff)
	chartX := contentX + lblW + 1
	chartY1 := startY + 2 // Health..marker lines (rows 2..6 of lines)
	chartY2 := startY + 6
	for col := 0; col < len(sampled); col++ {
		c := col
		targetIdx := 0
		if len(sampled) > 1 {
			targetIdx = c * (len(pts) - 1) / (len(sampled) - 1)
		}
		m.addHit(chartX+c, chartY1, chartX+c, chartY2, func(mod *Model) tea.Cmd {
			mod.GraphCursor = targetIdx
			mod.GraphEventScroll = 0
			return nil
		})
	}
	ctrlY := startY + ctrlRelY
	prevW := ansi.StringWidth(prevBtn)
	nextW := ansi.StringWidth(nextBtn)
	closeW := ansi.StringWidth(closeBtn)
	m.addHit(contentX, ctrlY, contentX+maxInt(prevW-1, 0), ctrlY, func(mod *Model) tea.Cmd {
		if mod.GraphCursor > 0 {
			mod.GraphCursor--
			mod.GraphEventScroll = 0
		}
		return nil
	})
	m.addHit(contentX+prevW+2, ctrlY, contentX+prevW+2+maxInt(nextW-1, 0), ctrlY, func(mod *Model) tea.Cmd {
		if mod.GraphCursor+1 < len(pts) {
			mod.GraphCursor++
			mod.GraphEventScroll = 0
		}
		return nil
	})
	m.addHit(contentX+prevW+nextW+4, ctrlY, contentX+prevW+nextW+4+maxInt(closeW-1, 0), ctrlY, func(mod *Model) tea.Cmd {
		mod.GraphEventScroll = 0
		return mod.closeModal("journal_graph")
	})

	return m.Theme.ClampFrame(placed, width, height)
}

func sampleJournalPoints(pts []modern.JournalPoint, maxCols int) []modern.JournalPoint {
	if len(pts) <= maxCols || maxCols <= 1 {
		return pts
	}
	out := make([]modern.JournalPoint, maxCols)
	for i := 0; i < maxCols; i++ {
		idx := i * (len(pts) - 1) / (maxCols - 1)
		out[i] = pts[idx]
	}
	return out
}

func renderFixedRangeSpark(vals []kernel.Amount, width int, ascii, fixed0to100 bool) string {
	raw := make([]int64, len(vals))
	for i, v := range vals {
		raw[i] = int64(v)
	}
	return kit.RenderFixedRangeSpark(raw, width, ascii, fixed0to100)
}

func pickLang(ru bool, en, ruText string) string {
	return kit.PickLang(ru, en, ruText)
}
