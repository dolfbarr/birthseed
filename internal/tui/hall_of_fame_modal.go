package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

var (
	hofFilterModes = []string{"all", "ironman", "scenarios", "dynasties"}
	hofSortModes   = []string{"recent", "net_worth", "age", "generation", "medal"}
)

// OpenHallOfFameModal opens the persistent Legacy Hall of Fame modal.
func (m *Model) OpenHallOfFameModal() {
	m.Playing = false
	m.HOFCursor = 0
	m.refreshHallOfFameEntries()
	m.openModal("hall_of_fame")
}

func (m *Model) refreshHallOfFameEntries() {
	m.HOFEntries = nil
	if m.TimelineStore == nil {
		return
	}
	fMode := hofFilterModes[clampInt(m.HOFFilterIdx, 0, len(hofFilterModes)-1)]
	sMode := hofSortModes[clampInt(m.HOFSortIdx, 0, len(hofSortModes)-1)]
	rows, err := m.TimelineStore.QueryHallOfFame(context.Background(), sim.HallOfFameFilter{
		FilterMode: fMode,
		SortBy:     sMode,
		Limit:      200,
	})
	if err == nil {
		m.HOFEntries = rows
	}
	if m.HOFCursor >= len(m.HOFEntries) {
		m.HOFCursor = maxInt(len(m.HOFEntries)-1, 0)
	}
}

// archiveCurrentLifeToHallOfFame records the active actor into timelines.sqlite hall_of_fame idempotently.
func (m *Model) archiveCurrentLifeToHallOfFame(outcome string) {
	if m.TimelineStore == nil || m.client() == nil {
		return
	}
	rec := m.client().BuildHallOfFameRecord(m.ActiveTimelineID, outcome)
	if rec.ActorEntityID == 0 {
		return
	}
	if err := m.TimelineStore.UpsertHallOfFame(context.Background(), rec); err != nil {
		m.SetToast(m.client().FormatCommandError(m.Lang, err), ToastWarning)
	}
}

// StartNewLifeInEvolvedWorld spawns an unrelated new life inside the currently evolved world (preserving CPI/FX/TechWaves).
func (m *Model) StartNewLifeInEvolvedWorld() tea.Cmd {
	if m.client() == nil {
		return nil
	}
	m.archiveCurrentLifeToHallOfFame("deceased")
	opts := sim.DefaultLaunchOptions()
	opts.Mode = sim.LaunchModeRandomBirth
	opts.BirthRegion = m.LaunchBirthRegion
	opts.QuickStartPreset = m.LaunchQuickStart
	opts.Ironman = m.LaunchIronman
	opts.StorytellerPreset = m.StorytellerPreset
	if _, err := m.client().SpawnNewLifeInEvolvedWorld(opts); err != nil {
		m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
		return nil
	}
	m.ClearModals()
	m.ActiveTab = TabDesk
	m.JournalScroll = 0
	m.DecisionQueue = nil
	m.SeenOppIDs = make(map[string]bool)
	m.applyAutopilotDefaultsToActor()
	m.applyPronounPolicyToActor(m.PronounPolicy)
	m.initRootTimelineBranch()
	yr := m.stateSummary().Tick/12 + 2026
	m.SetToast(m.client().RenderTextRef(m.Lang, kernel.NewTextRef("ui.hof.evolved_spawn_ok", map[string]kernel.ParamValue{
		"Year": kernel.IntParam(int64(yr)),
	})), ToastInfo)
	m.Playing = true
	return m.scheduleAutoTick()
}

func (m *Model) handleHallOfFameKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		m.CloseModal("hall_of_fame")
		return m, nil
	case "up":
		if m.HOFCursor > 0 {
			m.HOFCursor--
		}
	case "down":
		if m.HOFCursor+1 < len(m.HOFEntries) {
			m.HOFCursor++
		}
	case "f":
		m.HOFFilterIdx = (m.HOFFilterIdx + 1) % len(hofFilterModes)
		m.refreshHallOfFameEntries()
	case "s":
		m.HOFSortIdx = (m.HOFSortIdx + 1) % len(hofSortModes)
		m.refreshHallOfFameEntries()
	case "w":
		if m.HOFCursor >= 0 && m.HOFCursor < len(m.HOFEntries) && m.TimelineStore != nil && m.client() != nil {
			rec := m.HOFEntries[m.HOFCursor]
			raw, _, _, err := m.TimelineStore.LoadNearestKeyframe(context.Background(), rec.TimelineID, rec.WorldSnapshotTick)
			if err != nil {
				m.SetToast(m.tr("ui.hof.evolved_spawn_missing"), ToastWarning)
				return m, nil
			}
			if _, err := m.client().LoadSnapshot(raw); err != nil {
				m.SetToast(m.client().FormatCommandError(m.Lang, err), ToastWarning)
				return m, nil
			}
			return m, m.StartNewLifeInEvolvedWorld()
		}
	}
	return m, nil
}

// RenderHallOfFameModal renders the permanent Legacy Hall of Fame modal.
func (m *Model) RenderHallOfFameModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	innerW := clampInt(width-6, 56, 108)
	innerH := clampInt(height-8, 12, 26)

	fKey := "ui.hof.filter_" + hofFilterModes[clampInt(m.HOFFilterIdx, 0, len(hofFilterModes)-1)]
	sKey := "ui.hof.sort_" + hofSortModes[clampInt(m.HOFSortIdx, 0, len(hofSortModes)-1)]

	var lines []string
	lines = append(lines, m.Theme.PanelTitle.Render(ClampLine(m.tr("ui.hof.title"), innerW)))
	lines = append(lines, m.Theme.Muted.Render(ClampLine(
		fmt.Sprintf(pickLang(ru, "Filter [F]: %s | Sort [S]: %s | Entries: %d", "Фильтр [F]: %s | Сорт. [S]: %s | Записей: %d"),
			m.tr(fKey), m.tr(sKey), len(m.HOFEntries)),
		innerW,
	)))
	if len(m.HOFEntries) > 0 && m.TimelineStore != nil && m.client() != nil {
		grain := m.client().QueryMyGrain(context.Background(), m.TimelineStore, m.Lang, 0, 20)
		if grain.TotalLives > 0 {
			bSt := m.Theme.Badge
			if !m.Theme.ASCII && grain.CentroidPalette.DarkPrimary != "" {
				bSt = lipgloss.NewStyle().Foreground(lipgloss.Color(grain.CentroidPalette.DarkPrimary)).Bold(true)
			}
			badge := grain.CentroidBadge
			if m.Theme.ASCII {
				badge = grain.CentroidArchetype
			}
			gLine := fmt.Sprintf("%s: %s %s · %s (%s · %s)",
				m.tr("ui.typology.my_grain"), badge, grain.CentroidArchetype, grain.CentroidName,
				grain.ConsistencyBand, grain.SignaturePoleLabel)
			lines = append(lines, bSt.Render(ClampLine(gLine, innerW)))
		}
	}
	lines = append(lines, m.Theme.RuleLine(innerW))

	listStartLine := -1
	var rowStart, rowEnd int
	if len(m.HOFEntries) == 0 {
		lines = append(lines, m.Theme.Muted.Render(ClampLine(m.tr("ui.hof.empty"), innerW)))
	} else {
		hdr := padRightCols(m.tr("ui.hof.col_name"), 21) +
			padRightCols(m.tr("ui.hof.col_years"), 11) +
			padRightCols(m.tr("ui.hof.col_age"), 5) +
			padRightCols(m.tr("ui.hof.col_gen"), 5) +
			padRightCols(m.tr("ui.hof.col_peak_nw"), 13) +
			m.tr("ui.hof.col_mode_medal")
		lines = append(lines, m.Theme.Badge.Render(ClampLine(hdr, innerW)))
		listH := maxInt(innerH-7, 4)
		rowStart = clampInt(m.HOFCursor-listH/2, 0, maxInt(len(m.HOFEntries)-listH, 0))
		rowEnd = minInt(rowStart+listH, len(m.HOFEntries))
		listStartLine = len(lines)
		for i := rowStart; i < rowEnd; i++ {
			rec := m.HOFEntries[i]
			name := rec.FullNameEN
			if ru && rec.FullNameRU != "" {
				name = rec.FullNameRU
			}
			nwText := fmt.Sprintf("$%d", rec.PeakNetWorthUSD/100)
			if m.client() != nil {
				nwText = m.client().FormatDisplayMoney(rec.PeakNetWorthUSD, kernel.ReserveCurrency)
			}
			badge := rec.Outcome
			switch rec.Outcome {
			case "deceased":
				badge = m.tr("ui.hof.outcome_deceased")
			case "retired":
				badge = m.tr("ui.hof.outcome_retired")
			case "handed_off":
				badge = m.tr("ui.hof.outcome_handed_off")
			}
			if rec.ScenarioMedal != "" {
				badge = rec.ScenarioID + " [" + rec.ScenarioMedal + "]"
			}
			if rec.VerifiedIronman {
				badge += " [IM]"
			}
			cur := " "
			if i == m.HOFCursor {
				cur = ">"
			}
			row := padRightCols(cur+name, 21) +
				padRightCols(fmt.Sprintf("%4d-%d", rec.BirthYear, rec.EndYear), 11) +
				padRightCols(fmt.Sprintf("%d", rec.AgeYears), 5) +
				padRightCols(fmt.Sprintf("G%d", rec.DynastyGeneration), 5) +
				padRightCols(nwText, 13) +
				ClampLine(badge, 24)
			st := m.Theme.Value
			if i == m.HOFCursor {
				st = m.Theme.Selected
			}
			lines = append(lines, st.Render(ClampLine(row, innerW)))
		}
	}

	if len(m.HOFEntries) > 0 && m.HOFCursor >= 0 && m.HOFCursor < len(m.HOFEntries) {
		sel := m.HOFEntries[m.HOFCursor]
		detail := fmt.Sprintf(
			pickLang(ru,
				"Details: Children %d · Countries %d · Businesses %d · Peak Edu %.0f · Peak Rep %.0f · Work %dm",
				"Детали: Дети %d · Страны %d · Бизнесы %d · Макс. обр. %.0f · Макс. реп. %.0f · Стаж %dм"),
			sel.ChildrenCount, sel.CountriesLived, sel.BusinessesFounded,
			sel.PeakEducation, sel.PeakReputation, sel.TotalWorkMonths,
		)
		lines = append(lines, m.Theme.Label.Render(ClampLine(detail, innerW)))
	}
	lines = append(lines, m.Theme.RuleLine(innerW))
	footerLineIdx := len(lines)
	lines = append(lines, m.Theme.Muted.Render(ClampLine(m.tr("ui.hof.footer"), innerW)))
	boxW := minInt(innerW+6, width)
	box := m.Theme.RenderModalSurface(boxW, 1, 2, false, strings.Join(lines, "\n"))
	boxH := lipgloss.Height(box)
	ox := maxInt((width-lipgloss.Width(box))/2, 0)
	oy := maxInt((height-boxH)/2, 0)
	if listStartLine >= 0 {
		for i := rowStart; i < rowEnd; i++ {
			idx := i
			y := oy + 2 + listStartLine + (i - rowStart)
			m.addHit(ox+2, y, ox+boxW-3, y, func(mod *Model) tea.Cmd {
				mod.HOFCursor = idx
				return nil
			})
		}
	}
	fy := oy + 2 + footerLineIdx
	m.addHit(ox+boxW-16, fy, ox+boxW-3, fy, func(mod *Model) tea.Cmd {
		return mod.closeModal("hall_of_fame")
	})
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}
