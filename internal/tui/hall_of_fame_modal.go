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

type trophyWallQuerier interface {
	QueryTrophyWall(lang string) sim.TrophyWallView
}

type compareLivesQuerier interface {
	CompareTwoLives(idA, idB string) (sim.LifeComparisonDiff, bool)
}

func (m *Model) queryTrophyWall() sim.TrophyWallView {
	if q, ok := m.client().(trophyWallQuerier); ok {
		return q.QueryTrophyWall(m.Lang)
	}
	if m.Engine != nil {
		return m.Engine.QueryTrophyWall(m.Lang)
	}
	return sim.TrophyWallView{}
}

func (m *Model) queryCompareLives(idA, idB string) (sim.LifeComparisonDiff, bool) {
	if q, ok := m.client().(compareLivesQuerier); ok {
		if diff, okC := q.CompareTwoLives(idA, idB); okC {
			return diff, true
		}
	}
	if m.Engine != nil {
		if diff, okC := m.Engine.CompareTwoLives(idA, idB); okC {
			return diff, true
		}
	}
	// Fallback when HOFEntries were loaded directly from TimelineStore without Engine attachment.
	var a, b sim.HallOfFameRecord
	var hasA, hasB bool
	for _, r := range m.HOFEntries {
		if r.ID == idA {
			a = r
			hasA = true
		}
		if r.ID == idB {
			b = r
			hasB = true
		}
	}
	if !hasA || !hasB {
		return sim.LifeComparisonDiff{}, false
	}
	return sim.LifeComparisonDiff{
		LifeA:          a,
		LifeB:          b,
		AgeDelta:       a.AgeYears - b.AgeYears,
		PeakNWDeltaUSD: a.PeakNetWorthUSD - b.PeakNetWorthUSD,
		ChildrenDelta:  a.ChildrenCount - b.ChildrenCount,
		CountriesDelta: a.CountriesLived - b.CountriesLived,
		CharityDelta:   a.TotalCharityUSD - b.TotalCharityUSD,
		SameCountry:    a.BirthCountryISO3 != "" && a.BirthCountryISO3 == b.BirthCountryISO3,
	}, true
}

// OpenHallOfFameModal opens the persistent Legacy Hall of Fame modal.
func (m *Model) OpenHallOfFameModal() {
	m.Playing = false
	m.HOFCursor = 0
	m.HOFTab = 0
	m.HOFTrophyScroll = 0
	m.HOFCompareIdxA = 0
	m.HOFCompareIdxB = 1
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
	case "tab", "right":
		m.HOFTab = (m.HOFTab + 1) % 3
		return m, nil
	case "shift+tab", "left":
		m.HOFTab = (m.HOFTab + 2) % 3
		return m, nil
	case "1":
		m.HOFTab = 0
		return m, nil
	case "2":
		m.HOFTab = 1
		return m, nil
	case "3":
		m.HOFTab = 2
		return m, nil
	}

	switch m.HOFTab {
	case 1: // Trophy Wall
		tw := m.queryTrophyWall()
		maxScroll := maxInt(len(tw.Trophies)-1, 0)
		switch key {
		case "up":
			if m.HOFTrophyScroll > 0 {
				m.HOFTrophyScroll--
			}
		case "down":
			if m.HOFTrophyScroll < maxScroll {
				m.HOFTrophyScroll++
			}
		case "pgup":
			m.HOFTrophyScroll = maxInt(m.HOFTrophyScroll-6, 0)
		case "pgdown", "pgdn":
			m.HOFTrophyScroll = minInt(m.HOFTrophyScroll+6, maxScroll)
		}
		return m, nil

	case 2: // Compare Lives
		n := len(m.HOFEntries)
		if n < 2 {
			return m, nil
		}
		switch key {
		case "a", "[":
			m.HOFCompareIdxA = (m.HOFCompareIdxA + 1) % n
			if m.HOFCompareIdxA == m.HOFCompareIdxB {
				m.HOFCompareIdxA = (m.HOFCompareIdxA + 1) % n
			}
		case "b", "]", "down":
			m.HOFCompareIdxB = (m.HOFCompareIdxB + 1) % n
			if m.HOFCompareIdxB == m.HOFCompareIdxA {
				m.HOFCompareIdxB = (m.HOFCompareIdxB + 1) % n
			}
		case "up":
			m.HOFCompareIdxB = (m.HOFCompareIdxB - 1 + n) % n
			if m.HOFCompareIdxB == m.HOFCompareIdxA {
				m.HOFCompareIdxB = (m.HOFCompareIdxB - 1 + n) % n
			}
		}
		return m, nil
	}

	// Tab 0: Hall of Fame Ledger
	switch key {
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
	case "c":
		if len(m.HOFEntries) >= 2 {
			m.HOFCompareIdxA = clampInt(m.HOFCursor, 0, len(m.HOFEntries)-1)
			if m.HOFCompareIdxB == m.HOFCompareIdxA || m.HOFCompareIdxB >= len(m.HOFEntries) {
				m.HOFCompareIdxB = (m.HOFCompareIdxA + 1) % len(m.HOFEntries)
			}
			m.HOFTab = 2
		}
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

// RenderHallOfFameModal renders the permanent Legacy Hall of Fame modal with
// Tab 0 (Ledger), Tab 1 (Cross-Life Trophy Wall), and Tab 2 (Side-by-Side Life Comparison).
func (m *Model) RenderHallOfFameModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	innerW := clampInt(width-8, 52, 104)
	innerH := clampInt(height-8, 12, 26)
	m.HOFTab = clampInt(m.HOFTab, 0, 2)

	var lines []string
	lines = append(lines, m.Theme.PanelTitle.Render(ClampLine(m.tr("ui.hof.title"), innerW)))

	tabLabels := [3]string{
		pickLang(ru, "[1] Ledger", "[1] Летопись"),
		pickLang(ru, "[2] Trophy Wall", "[2] Стена трофеев"),
		pickLang(ru, "[3] Compare Lives", "[3] Сравнение жизней"),
	}
	tabLineIdx := len(lines)
	var tabParts []string
	for i, lbl := range tabLabels {
		if i == m.HOFTab {
			tabParts = append(tabParts, m.Theme.Selected.Render(" "+lbl+" "))
		} else {
			tabParts = append(tabParts, m.Theme.Muted.Render(" "+lbl+" "))
		}
	}
	lines = append(lines, ClampLine(strings.Join(tabParts, " "), innerW))

	listStartLine := -1
	var rowStart, rowEnd int
	footerText := m.tr("ui.hof.footer")

	switch m.HOFTab {
	case 1: // Cross-Life Trophy Wall
		tw := m.queryTrophyWall()
		lines = append(lines, m.Theme.Badge.Render(ClampLine(
			fmt.Sprintf(pickLang(ru, "Cross-Life Trophy Wall · Unlocked: %d / %d", "Стена трофеев · Открыто: %d / %d"),
				tw.UnlockedCount, tw.TotalCount),
			innerW,
		)))
		lines = append(lines, m.Theme.RuleLine(innerW))
		listH := maxInt(innerH-6, 5)
		if len(tw.Trophies) == 0 {
			lines = append(lines, m.Theme.Muted.Render(ClampLine(pickLang(ru, "No trophies tracked yet.", "Трофеи пока не доступны."), innerW)))
		} else {
			start := clampInt(m.HOFTrophyScroll, 0, maxInt(len(tw.Trophies)-listH, 0))
			m.HOFTrophyScroll = start
			end := minInt(start+listH, len(tw.Trophies))
			for i := start; i < end; i++ {
				tr := tw.Trophies[i]
				mark := "[ ]"
				st := m.Theme.Muted
				if tr.Unlocked {
					mark = "[✓]"
					if m.Theme.ASCII {
						mark = "[x]"
					}
					st = m.Theme.Positive
				}
				row := fmt.Sprintf("%s %s (%s) · %s", mark, tr.Title, tr.Progress, tr.Description)
				lines = append(lines, st.Render(ClampLine(TruncateTail(row, innerW, m.Theme.ASCII), innerW)))
			}
		}
		footerText = pickLang(ru, "[Tab/1-3] Views · [Up/Down] Scroll · [Esc] Close", "[Tab/1-3] Вкладки · [Вверх/Вниз] Прокрутка · [Esc] Закрыть")

	case 2: // Side-by-Side Life Comparison
		lines = append(lines, m.Theme.RuleLine(innerW))
		if len(m.HOFEntries) < 2 {
			lines = append(lines, m.Theme.Muted.Render(ClampLine(
				pickLang(ru, "Archive at least 2 lives in the Hall of Fame to compare them side-by-side.", "Сохраните минимум 2 жизни в Зале славы для сравнения."),
				innerW,
			)))
		} else {
			idxA := clampInt(m.HOFCompareIdxA, 0, len(m.HOFEntries)-1)
			idxB := clampInt(m.HOFCompareIdxB, 0, len(m.HOFEntries)-1)
			if idxA == idxB {
				idxB = (idxA + 1) % len(m.HOFEntries)
			}
			m.HOFCompareIdxA = idxA
			m.HOFCompareIdxB = idxB
			recA := m.HOFEntries[idxA]
			recB := m.HOFEntries[idxB]
			diff, ok := m.queryCompareLives(recA.ID, recB.ID)
			if ok {
				nameA := diff.LifeA.FullNameEN
				if ru && diff.LifeA.FullNameRU != "" {
					nameA = diff.LifeA.FullNameRU
				}
				nameB := diff.LifeB.FullNameEN
				if ru && diff.LifeB.FullNameRU != "" {
					nameB = diff.LifeB.FullNameRU
				}
				fmtNW := func(amt kernel.Amount) string {
					if m.client() != nil {
						return m.client().FormatDisplayMoney(amt, kernel.ReserveCurrency)
					}
					return fmt.Sprintf("$%d", amt/100)
				}
				colLblW := 18
				colValW := maxInt((innerW-colLblW-16)/2, 12)
				hdrRow := padRightCols(pickLang(ru, "Metric", "Показатель"), colLblW) +
					padRightCols(TruncateTail("[A] "+nameA, colValW-1, m.Theme.ASCII), colValW) +
					padRightCols(TruncateTail("[B] "+nameB, colValW-1, m.Theme.ASCII), colValW) +
					pickLang(ru, "Delta (A-B)", "Разница")
				lines = append(lines, m.Theme.Badge.Render(ClampLine(hdrRow, innerW)))
				addRow := func(lbl, valA, valB, delta string) {
					r := padRightCols(lbl, colLblW) +
						padRightCols(TruncateTail(valA, colValW-1, m.Theme.ASCII), colValW) +
						padRightCols(TruncateTail(valB, colValW-1, m.Theme.ASCII), colValW) +
						delta
					lines = append(lines, m.Theme.Value.Render(ClampLine(r, innerW)))
				}
				sameTxt := pickLang(ru, "Different", "Разные")
				if diff.SameCountry {
					sameTxt = pickLang(ru, "Same", "Одна")
				}
				addRow(pickLang(ru, "Birth Country", "Страна рожд."), diff.LifeA.BirthCountryISO3, diff.LifeB.BirthCountryISO3, sameTxt)
				addRow(pickLang(ru, "Lifespan", "Возраст"), fmt.Sprintf("%d", diff.LifeA.AgeYears), fmt.Sprintf("%d", diff.LifeB.AgeYears), fmt.Sprintf("%+d", diff.AgeDelta))
				addRow(pickLang(ru, "Peak Net Worth", "Пик капитала"), fmtNW(diff.LifeA.PeakNetWorthUSD), fmtNW(diff.LifeB.PeakNetWorthUSD), fmtNW(diff.PeakNWDeltaUSD))
				addRow(pickLang(ru, "Children", "Дети"), fmt.Sprintf("%d", diff.LifeA.ChildrenCount), fmt.Sprintf("%d", diff.LifeB.ChildrenCount), fmt.Sprintf("%+d", diff.ChildrenDelta))
				addRow(pickLang(ru, "Countries", "Страны"), fmt.Sprintf("%d", diff.LifeA.CountriesLived), fmt.Sprintf("%d", diff.LifeB.CountriesLived), fmt.Sprintf("%+d", diff.CountriesDelta))
				addRow(pickLang(ru, "Charity", "Благотвор."), fmtNW(diff.LifeA.TotalCharityUSD), fmtNW(diff.LifeB.TotalCharityUSD), fmtNW(diff.CharityDelta))
				addRow(pickLang(ru, "Dynasty Gen", "Поколение"), fmt.Sprintf("G%d", diff.LifeA.DynastyGeneration), fmt.Sprintf("G%d", diff.LifeB.DynastyGeneration), fmt.Sprintf("%+d", diff.LifeA.DynastyGeneration-diff.LifeB.DynastyGeneration))
				addRow(pickLang(ru, "Businesses", "Бизнесы"), fmt.Sprintf("%d", diff.LifeA.BusinessesFounded), fmt.Sprintf("%d", diff.LifeB.BusinessesFounded), fmt.Sprintf("%+d", diff.LifeA.BusinessesFounded-diff.LifeB.BusinessesFounded))
			}
		}
		footerText = pickLang(ru, "[Tab/1-3] Views · [A] Cycle Life A · [B/Up/Down] Cycle Life B · [Esc] Close", "[Tab/1-3] Вкладки · [A] Жизнь A · [B/Вверх/Вниз] Жизнь B · [Esc] Закрыть")

	default: // Tab 0: Hall of Fame Ledger
		fKey := "ui.hof.filter_" + hofFilterModes[clampInt(m.HOFFilterIdx, 0, len(hofFilterModes)-1)]
		sKey := "ui.hof.sort_" + hofSortModes[clampInt(m.HOFSortIdx, 0, len(hofSortModes)-1)]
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
			listH := maxInt(innerH-8, 4)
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
		footerText = footerText + pickLang(ru, " · [Tab] Trophies/Compare", " · [Tab] Трофеи/Сравнение")
	}

	lines = append(lines, m.Theme.RuleLine(innerW))
	footerLineIdx := len(lines)
	lines = append(lines, m.Theme.Muted.Render(ClampLine(footerText, innerW)))
	boxW := minInt(innerW+6, width-2)
	box := m.Theme.RenderModalSurface(boxW, 1, 2, false, strings.Join(lines, "\n"))
	boxH := lipgloss.Height(box)
	ox := maxInt((width-lipgloss.Width(box))/2, 0)
	oy := maxInt((height-boxH)/2, 0)
	tabY := oy + 2 + tabLineIdx
	tabSegW := maxInt(innerW/3, 12)
	for ti := 0; ti < 3; ti++ {
		tabIdx := ti
		tx1 := ox + 2 + ti*tabSegW
		tx2 := minInt(tx1+tabSegW-1, ox+boxW-3)
		m.addHit(tx1, tabY, tx2, tabY, func(mod *Model) tea.Cmd {
			mod.HOFTab = tabIdx
			return nil
		})
	}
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
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box), width, height)
}
