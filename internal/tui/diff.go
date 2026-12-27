package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

// OpenTimelineDiff opens the 2-Branch Visual Timeline Diff modal (Sandbox mode only).
func (m *Model) OpenTimelineDiff() {
	if m.stateSummary().IronmanMode {
		m.SetToast(m.tr("ui.ironman.locked"), ToastWarning)
		return
	}
	if !m.IsSandboxMode() {
		m.StatusMsg = m.tr("ui.sandbox_only")
		return
	}
	m.syncActiveTimelineHeadWithSnapshot()
	if len(m.Timelines) < 2 {
		if m.Lang == "ru" {
			m.StatusMsg = "Сначала создайте форк [K/Л] для сравнения веток"
		} else {
			m.StatusMsg = "Fork a timeline [K] first to compare branches"
		}
		return
	}
	activeIdx := 0
	for i, tl := range m.Timelines {
		if tl.ID == m.ActiveTimelineID {
			activeIdx = i
			break
		}
	}
	active := m.Timelines[activeIdx]
	branchA := active.ParentID
	if branchA == "" || branchA == active.ID {
		for _, tl := range m.Timelines {
			if tl.ID != active.ID {
				branchA = tl.ID
				break
			}
		}
	}
	m.pauseForModal()
	m.DiffBranchA = branchA
	m.DiffBranchB = active.ID
	m.DiffLatestHeads = false // Default: Common-Tick USD alignment
	m.setPaneOffset("timeline_diff", 0)
	m.openModal("diff")
}

// CycleDiffBranchB cycles Branch B across available branches other than Branch A.
func (m *Model) CycleDiffBranchB() {
	if len(m.Timelines) < 2 {
		return
	}
	var candidates []string
	for _, tl := range m.Timelines {
		if tl.ID != m.DiffBranchA {
			candidates = append(candidates, tl.ID)
		}
	}
	if len(candidates) == 0 {
		return
	}
	next := candidates[0]
	for i, id := range candidates {
		if id == m.DiffBranchB {
			next = candidates[(i+1)%len(candidates)]
			break
		}
	}
	m.DiffBranchB = next
}

func (m *Model) buildTimelineDiffInputs() []sim.TimelineBranchInput {
	var commonTick kernel.Tick = -1
	var brA, brB *TimelineBranch
	for i := range m.Timelines {
		if m.Timelines[i].ID == m.DiffBranchA {
			brA = &m.Timelines[i]
		}
		if m.Timelines[i].ID == m.DiffBranchB {
			brB = &m.Timelines[i]
		}
	}
	if brA != nil && brB != nil {
		commonTick = brA.HeadTick
		if brB.HeadTick < commonTick {
			commonTick = brB.HeadTick
		}
	}

	out := make([]sim.TimelineBranchInput, 0, len(m.Timelines))
	for _, tl := range m.Timelines {
		var headRaw []byte
		if len(tl.SnapshotGZ) > 0 && (tl.ID == m.DiffBranchA || tl.ID == m.DiffBranchB) {
			headRaw, _ = sim.DecompressSnapshot(tl.SnapshotGZ)
		}
		var hist map[kernel.Tick][]byte
		if !m.DiffLatestHeads && commonTick >= 0 && m.snapCache != nil &&
			(tl.ID == m.DiffBranchA || tl.ID == m.DiffBranchB) && tl.HeadTick > commonTick {
			if tickFound, rawAtTick, ok := m.snapCache.NearestRawAtOrBefore(tl.ID, commonTick); ok {
				hist = map[kernel.Tick][]byte{tickFound: rawAtTick}
			}
		}
		out = append(out, sim.TimelineBranchInput{
			ID:           tl.ID,
			Name:         tl.Name,
			ParentID:     tl.ParentID,
			ForkTick:     tl.ForkTick,
			HeadTick:     tl.HeadTick,
			HeadSnapshot: headRaw,
			History:      hist,
		})
	}
	return out
}

func (m *Model) resolveTimelineDiff() (sim.TimelineDiffDTO, error) {
	for i := range m.Timelines {
		if m.Timelines[i].ID == m.ActiveTimelineID &&
			(len(m.Timelines[i].SnapshotGZ) == 0 || m.Timelines[i].LastKeyframeTick != m.Timelines[i].HeadTick) {
			m.syncActiveTimelineHeadWithSnapshot()
			break
		}
	}
	var headTickA, headTickB kernel.Tick
	var headSeqA, headSeqB uint64
	for _, tl := range m.Timelines {
		if tl.ID == m.DiffBranchA {
			headTickA = tl.HeadTick
			headSeqA = tl.HeadSeq
		}
		if tl.ID == m.DiffBranchB {
			headTickB = tl.HeadTick
			headSeqB = tl.HeadSeq
		}
	}
	key := fmt.Sprintf("%s|%d|%d|%s|%d|%d|%v|%s",
		m.DiffBranchA, headTickA, headSeqA,
		m.DiffBranchB, headTickB, headSeqB,
		m.DiffLatestHeads, m.Lang,
	)
	if m.diffCache != nil && m.diffCache.key == key {
		return m.diffCache.dto, nil
	}

	inputs := m.buildTimelineDiffInputs()
	var needStoredFallback bool
	if !m.DiffLatestHeads && m.TimelineStore != nil {
		commonTick := headTickA
		if headTickB < commonTick {
			commonTick = headTickB
		}
		for _, in := range inputs {
			if (in.ID == m.DiffBranchA || in.ID == m.DiffBranchB) && in.HeadTick > commonTick {
				if _, ok := in.History[commonTick]; !ok {
					needStoredFallback = true
					break
				}
			}
		}
	}
	var (
		diff sim.TimelineDiffDTO
		err  error
	)
	if needStoredFallback && m.TimelineStore != nil {
		diff, err = m.client().DiffStoredTimelineArchives(context.Background(), m.TimelineStore, m.Lang, m.DiffBranchA, m.DiffBranchB, m.DiffLatestHeads)
	} else {
		diff, err = m.client().DiffTimelineInputs(m.Lang, inputs, m.DiffBranchA, m.DiffBranchB, m.DiffLatestHeads)
	}
	if err == nil {
		m.diffCache = &cachedTimelineDiff{key: key, dto: diff}
	}
	return diff, err
}

func (m *Model) handleDiffModalKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "d":
		m.popModal("diff")
		return m, m.maybeResumeAutoPlay()
	case "m":
		m.DiffLatestHeads = !m.DiffLatestHeads
	case "tab":
		m.CycleDiffBranchB()
		m.setPaneOffset("timeline_diff", 0)
	case "l":
		m.ToggleLang()
	case "up", "k":
		m.scrollPane("timeline_diff", -1, m.maxOffsetForPane("timeline_diff"))
	case "down", "j":
		m.scrollPane("timeline_diff", 1, m.maxOffsetForPane("timeline_diff"))
	case "pgup":
		m.scrollPane("timeline_diff", -6, m.maxOffsetForPane("timeline_diff"))
	case "pgdown", "pgdn":
		m.scrollPane("timeline_diff", 6, m.maxOffsetForPane("timeline_diff"))
	case "home":
		m.setPaneOffset("timeline_diff", 0)
	case "end":
		m.setPaneOffset("timeline_diff", m.maxOffsetForPane("timeline_diff"))
	}
	return m, nil
}

func (m *Model) handleLifeReviewModalKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "e":
		m.popModal("life_review")
		m.LifeReviewScroll = 0
		return m, m.maybeResumeAutoPlay()
	case "up", "k":
		if m.LifeReviewScroll > 0 {
			m.LifeReviewScroll--
		}
	case "down", "j":
		m.LifeReviewScroll++
	case "pgup":
		m.LifeReviewScroll = max(m.LifeReviewScroll-6, 0)
	case "pgdown", "pgdn":
		m.LifeReviewScroll += 6
	case "home":
		m.LifeReviewScroll = 0
	case "end":
		m.LifeReviewScroll = 9999
	case "l":
		m.ToggleLang()
	case "s":
		m.exportDossierFromModal()
	}
	return m, nil
}

func (m *Model) exportDossierFromModal() {
	ru := m.Lang == "ru"
	st := m.stateSummary()
	if !st.HasState {
		return
	}
	md, err := m.client().ExportDossierMarkdown(m.Lang)
	if err != nil {
		m.SetToast(m.client().FormatCommandError(m.Lang, err), ToastError)
		return
	}
	dir := strings.TrimSpace(m.BookSaveDir)
	if dir == "" && strings.TrimSpace(m.ConfigPath) != "" {
		dir = filepath.Dir(m.ConfigPath)
	}
	if dir == "" {
		dir = os.TempDir()
	}
	_ = os.MkdirAll(dir, 0o750)
	outName := fmt.Sprintf("birthseed_dossier_%d_%s.md", st.ActiveActorID, time.Now().Format("20060102_150405"))
	outPath := filepath.Join(dir, outName)
	if wErr := os.WriteFile(outPath, []byte(md), 0o600); wErr != nil {
		m.SetToast(kit.PickLang(ru, "Export failed: ", "Ошибка экспорта: ")+m.formatFileIOError(wErr), ToastError)
		return
	}
	m.SetToast(kit.PickLang(ru, "Exported dossier: ", "Досье сохранено: ")+outPath, ToastSuccess)
}

// RenderTimelineDiffModal renders the 2-Branch Visual Timeline Diff overlay with LCA Fork Point,
// Common-Tick USD vs [M] Latest Heads toggle, Actor/Macro metric deltas, and Only-in-A / Only-in-B entities.
func (m *Model) RenderTimelineDiffModal(width, height int) string {
	m.clearHits()
	fm := kit.ComputeModalFrame(width, height, 114, 78)
	innerW := fm.InnerW
	maxContentH := max(fm.MaxBodyH-2, 12)

	diff, err := m.resolveTimelineDiff()
	if err != nil {
		errLines := []string{
			m.Theme.PanelTitle.Render(m.tr("ui.diff.title")),
			"",
			m.Theme.Negative.Render(TruncateTail(m.formatUIError(err), innerW, m.Theme.ASCII)),
			"",
			m.Theme.Footer.Render(m.tr("ui.diff.footer")),
		}
		placed, _, _, _, _ := kit.RenderModalBox(strings.Join(errLines, "\n"), fm, width, height, false, m.Theme)
		return m.Theme.ClampFrame(placed, width, height)
	}

	modeText := m.tr("ui.diff.mode_common")
	if diff.LatestHeads {
		modeText = m.tr("ui.diff.mode_latest")
	}
	lcaLabel := m.trParams("ui.tui.lca_branch", map[string]kernel.ParamValue{
		"Branch": kernel.StrParam(diff.LCABranchID),
		"Tick":   kernel.IntParam(int64(diff.LCAForkTick)),
		"Date":   kernel.StrParam(diff.LCAForkDate),
	})
	if diff.LCABranchID == "" {
		lcaLabel = m.trParams("ui.tui.lca_tick", map[string]kernel.ParamValue{
			"Tick": kernel.IntParam(int64(diff.LCAForkTick)),
		})
	}
	titleLeft := m.Theme.PanelTitle.Render(m.tr("ui.diff.title")) + "  " + m.Theme.Badge.Render("["+modeText+"]")
	titleRight := m.Theme.Muted.Render(lcaLabel)
	headerLine := joinLeftRightOpt(titleLeft, titleRight, innerW, m.Theme.ASCII)

	ctxA := fmt.Sprintf("A: %s (t=%d · %s) — %s", diff.BranchAName, diff.ComparedTickA, diff.ComparedDateA, diff.ContextA)
	ctxB := fmt.Sprintf("B: %s (t=%d · %s) — %s", diff.BranchBName, diff.ComparedTickB, diff.ComparedDateB, diff.ContextB)
	rule := m.Theme.RuleLine(innerW)

	pinnedTop := []string{headerLine}
	pinnedTop = append(pinnedTop, WrapStyledLines(ctxA, innerW, m.Theme.Value)...)
	pinnedTop = append(pinnedTop, WrapStyledLines(ctxB, innerW, m.Theme.Positive)...)
	pinnedTop = append(pinnedTop, rule)

	contentW := max(innerW-2, 44)
	// Split columns: left 56%, right 42%, 2-cell gutter.
	leftW := contentW * 56 / 100
	rightW := contentW - leftW - 2
	if rightW < 28 {
		rightW = 28
		leftW = contentW - rightW - 2
	}

	deltaHeader := "Δ"
	if m.Theme.ASCII {
		deltaHeader = "d"
	}
	alignDiff := map[int]bool{1: true, 2: true, 3: true}

	deltaStyleFor := func(deltaRaw float64, positiveIsGood bool) lipgloss.Style {
		if deltaRaw > 0.0001 {
			if positiveIsGood {
				return m.Theme.Positive
			}
			return m.Theme.Negative
		}
		if deltaRaw < -0.0001 {
			if positiveIsGood {
				return m.Theme.Negative
			}
			return m.Theme.Positive
		}
		return m.Theme.Muted
	}

	// Top-left: Character Metrics table.
	var metricLines []string
	metricLines = append(metricLines, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.diff.metrics"), leftW, m.Theme.ASCII)))
	mRows := make([][]string, 0, len(diff.ActorMetrics))
	for _, r := range diff.ActorMetrics {
		mRows = append(mRows, []string{r.Label, r.ValueA, r.ValueB, r.Delta})
	}
	if len(mRows) > 0 {
		tbl := NewBorderlessTable([]string{"", "A", "B", deltaHeader}, mRows, leftW, m.Theme, alignDiff, func(row, col int) lipgloss.Style {
			if col == 3 && row >= 0 && row < len(diff.ActorMetrics) {
				return deltaStyleFor(diff.ActorMetrics[row].DeltaRaw, diff.ActorMetrics[row].PositiveIsGood)
			}
			return m.Theme.Value
		})
		metricLines = append(metricLines, strings.Split(tbl, "\n")...)
	}

	// Top-right: Home Macro table.
	var macroLines []string
	macroLines = append(macroLines, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.diff.macro"), rightW, m.Theme.ASCII)))
	macRows := make([][]string, 0, len(diff.MacroDeltas))
	for _, r := range diff.MacroDeltas {
		macRows = append(macRows, []string{r.Label, r.ValueA, r.ValueB, r.Delta})
	}
	if len(macRows) > 0 {
		tbl := NewBorderlessTable([]string{"", "A", "B", deltaHeader}, macRows, rightW, m.Theme, alignDiff, func(row, col int) lipgloss.Style {
			if col == 3 && row >= 0 && row < len(diff.MacroDeltas) {
				return deltaStyleFor(diff.MacroDeltas[row].DeltaRaw, diff.MacroDeltas[row].PositiveIsGood)
			}
			return m.Theme.Value
		})
		macroLines = append(macroLines, strings.Split(tbl, "\n")...)
	}

	topBlock := kit.RenderSplitPane(metricLines, macroLines, kit.SplitMetrics{
		Stacked: false,
		LeftW:   leftW,
		RightW:  rightW,
		Gutter:  2,
	}, m.Theme)

	// Bottom split: Only in A vs Only in B (50/50 split).
	halfW := (contentW - 2) / 2
	rightHalfW := contentW - halfW - 2

	onlyALines := []string{m.Theme.SectionHeader.Render(TruncateTail(fmt.Sprintf("%s (%s)", m.tr("ui.diff.only_a"), diff.BranchAName), halfW, m.Theme.ASCII))}
	if len(diff.OnlyInA) == 0 {
		onlyALines = append(onlyALines, WrapStyledLines("  "+m.tr("ui.diff.none"), halfW, m.Theme.Muted)...)
	} else {
		for _, item := range diff.OnlyInA {
			onlyALines = append(onlyALines, RenderWrappedBullet("- ", fmt.Sprintf("%s (%s)", item.Label, item.Detail), halfW, m.Theme.Warning, m.Theme.Warning)...)
		}
	}

	onlyBLines := []string{m.Theme.SectionHeader.Render(TruncateTail(fmt.Sprintf("%s (%s)", m.tr("ui.diff.only_b"), diff.BranchBName), rightHalfW, m.Theme.ASCII))}
	if len(diff.OnlyInB) == 0 {
		onlyBLines = append(onlyBLines, WrapStyledLines("  "+m.tr("ui.diff.none"), rightHalfW, m.Theme.Muted)...)
	} else {
		for _, item := range diff.OnlyInB {
			onlyBLines = append(onlyBLines, RenderWrappedBullet("+ ", fmt.Sprintf("%s (%s)", item.Label, item.Detail), rightHalfW, m.Theme.Positive, m.Theme.Positive)...)
		}
	}

	botBlock := kit.RenderSplitPane(onlyALines, onlyBLines, kit.SplitMetrics{
		Stacked: false,
		LeftW:   halfW,
		RightW:  rightHalfW,
		Gutter:  2,
	}, m.Theme)

	contentRule := m.Theme.RuleLine(contentW)
	scrollContent := append(strings.Split(topBlock, "\n"), contentRule)
	scrollContent = append(scrollContent, strings.Split(botBlock, "\n")...)

	maxBodyBudget := max(maxContentH-len(pinnedTop)-2, 4)
	paneH := min(len(scrollContent), maxBodyBudget)
	if paneH < 4 {
		paneH = 4
	}
	paneRendered, _, maxOff, actualOff := RenderScrollablePane(ScrollablePane{
		ID:       "timeline_diff",
		Width:    innerW,
		Height:   paneH,
		Lines:    scrollContent,
		Offset:   m.paneOffset("timeline_diff"),
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("timeline_diff", actualOff)

	allLines := make([]string, 0, len(pinnedTop)+paneH+2)
	allLines = append(allLines, pinnedTop...)
	allLines = append(allLines, strings.Split(paneRendered, "\n")...)
	allLines = append(allLines, "", m.Theme.Footer.Render(TruncateTail(m.tr("ui.diff.footer"), innerW, m.Theme.ASCII)))

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(allLines, "\n"), fm, width, height, false, m.Theme)
	paneY := startY + len(pinnedTop)
	m.registerPaneRect("timeline_diff", startX, paneY, min(startX+innerW-1, width-1), min(paneY+max(paneH-1, 0), height-1), maxOff)
	return m.Theme.ClampFrame(placed, width, height)
}

// RenderLifeReviewModal renders the styled native Lipgloss Life Dossier overlay backed by sim.LifeReviewView
// (RTM #52: structured bordered cards, aligned key-value tables, badges, and stat bars — zero raw Markdown!).
func (m *Model) RenderLifeReviewModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	reviewFM := kit.ComputeModalFrame(width, height, 102, 78)
	innerW := reviewFM.InnerW
	chromeLines := 4
	if toast := m.effectiveToast(); !toast.IsEmpty() {
		chromeLines++
	}
	maxBodyLines := max(reviewFM.MaxBodyH-chromeLines, 4)

	rule := m.Theme.RuleLine(innerW)
	thinChar := "·"
	if m.Theme.ASCII {
		thinChar = "."
	}
	contentW := max(innerW-2, 36)
	contentRule := m.Theme.RuleLine(contentW)
	thinRule := m.Theme.Rule.Render(strings.Repeat(thinChar, contentW))

	view, err := m.client().BuildLifeReviewView(m.Lang)
	badge := kit.PickLang(ru, "LIVE DOSSIER", "ТЕКУЩЕЕ ДОСЬЕ")
	if err == nil && view.IsFinal {
		badge = kit.PickLang(ru, "FINAL LIFE REVIEW", "ИТОГИ ЖИЗНИ")
	} else if m.client().CanExportLifeReview() {
		badge = kit.PickLang(ru, "FINAL LIFE REVIEW", "ИТОГИ ЖИЗНИ")
	}
	closeBtn := kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	titleLeft := m.Theme.Brand.Render("BIRTHSEED") + "  " + m.Theme.PanelTitle.Render(m.tr("ui.review.title"))
	titleRight := m.Theme.Badge.Render("["+badge+"]") + " " + m.Theme.Muted.Render(closeBtn)
	headerLine := joinLeftRightOpt(titleLeft, titleRight, innerW, m.Theme.ASCII)

	bullet := "• "
	if m.Theme.ASCII {
		bullet = "* "
	}
	var content []string
	if err != nil {
		content = append(content, WrapStyledLines(m.formatUIError(err), contentW, m.Theme.Negative)...)
	} else {
		perMo := kit.PickLang(ru, "/mo", "/мес.")
		sectionHdr := func(en, r string) string {
			return m.Theme.SectionHeader.Render(TruncateTail(kit.PickLang(ru, en, r), contentW, m.Theme.ASCII))
		}
		kvPair := func(k1, v1, k2, v2 string) []string {
			return RenderKVGrid2Col([]KVItem{
				{Label: k1 + ":", Value: v1},
				{Label: k2 + ":", Value: v2},
			}, contentW, m.Theme.Label, m.Theme.Value)
		}

		// 1. Identity & Status Banner
		statusStyle := m.Theme.Positive
		switch view.StatusKey {
		case "deceased":
			statusStyle = m.Theme.Negative
		case "retired":
			statusStyle = m.Theme.Badge
		}
		nameLine := m.Theme.CharName.Render(view.ActorName)
		if view.Nationality != "" {
			nameLine += m.Theme.Muted.Render(" · " + view.Nationality)
		}
		statusPill := statusStyle.Render("[" + view.Status + "]")
		content = append(content, joinLeftRightOpt(nameLine, statusPill, contentW, m.Theme.ASCII))
		if view.DeathCauseText != "" {
			content = append(content, RenderWrappedKV(m.Icons.Death+kit.PickLang(ru, "Cause of Death:", "Причина смерти:"), view.DeathCauseText, contentW, m.Theme.Negative, m.Theme.Negative)...)
		}
		content = append(content, kvPair(
			kit.PickLang(ru, "Age & Date", "Возраст и дата"), fmt.Sprintf("%d (%s)", view.AgeYears, view.Date),
			kit.PickLang(ru, "Location", "Город"), fmt.Sprintf("%s (%s)", view.CityName, view.CountryISO3),
		)...)
		content = append(content, kvPair(
			kit.PickLang(ru, "Tax Residency", "Налоги"), fmt.Sprintf("%s (%s)", view.TaxResidencyCountry, sim.FormatHumanDuration(view.ResidencyMonths, m.Lang)),
			kit.PickLang(ru, "Lifestyle", "Уровень жизни"), view.LifestyleText,
		)...)

		// 2. Wealth & Vitals Cards (aligned table + stat bars)
		content = append(content, thinRule)
		wealthItems := []KVItem{
			{Label: kit.PickLang(ru, "Net Worth:", "Капитал:"), Value: view.NetWorthText, ValueStyle: m.Theme.Positive, HasStyle: true},
			{Label: kit.PickLang(ru, "Cash:", "Наличные:"), Value: view.CashText, ValueStyle: m.Theme.Value, HasStyle: true},
			{Label: kit.PickLang(ru, "Debt:", "Долг:"), Value: view.MonthlyDebtText + perMo, ValueStyle: m.Theme.Warning, HasStyle: true},
		}
		content = append(content, RenderKVGrid2Col(wealthItems, contentW, m.Theme.Label, m.Theme.Value)...)

		hpBar := RenderGauge4(view.Health, m.Theme.ASCII)
		stBar := RenderGauge4(view.Stress, m.Theme.ASCII)
		eduBar := RenderGauge4(view.Education, m.Theme.ASCII)
		repBar := RenderGauge4((view.Reputation+100.0)/2.0, m.Theme.ASCII)
		vitals1 := fmt.Sprintf("%s %s %.0f   %s %s %.0f   %s %s %.0f",
			m.Theme.Label.Render(kit.PickLang(ru, "Health", "Здоровье")), m.Theme.Positive.Render(hpBar), view.Health,
			m.Theme.Label.Render(kit.PickLang(ru, "Stress", "Стресс")), m.Theme.Warning.Render(stBar), view.Stress,
			m.Theme.Label.Render(kit.PickLang(ru, "Education", "Образование")), m.Theme.Badge.Render(eduBar), view.Education)
		vitals2 := fmt.Sprintf("%s %s %.0f   ·   %s %.0f",
			m.Theme.Label.Render(kit.PickLang(ru, "Reputation", "Репутация")), m.Theme.Value.Render(repBar), view.Reputation,
			m.Theme.Label.Render(kit.PickLang(ru, "Credit Score:", "Кредитный рейтинг:")), view.CreditScore)
		content = append(content, ClampLine(vitals1, contentW), ClampLine(vitals2, contentW))

		// 3. Career, Degrees, Resume & Research
		content = append(content, contentRule, sectionHdr("Career, Education & Research", "Карьера, образование и наука"))
		content = append(content, RenderWrappedKV(kit.PickLang(ru, "Role:", "Занятость:"), view.OccupationLine, contentW, m.Theme.Label, m.Theme.Value)...)
		if len(view.Degrees) > 0 {
			content = append(content, RenderWrappedKV(kit.PickLang(ru, "Degrees:", "Дипломы:"), strings.Join(view.Degrees, ", "), contentW, m.Theme.Label, m.Theme.Badge)...)
		}
		if view.PublicationsCount > 0 || view.PatentsCount > 0 {
			ipLine := fmt.Sprintf(kit.PickLang(ru, "Research & IP: %d publications · %d patents", "Наука и патенты: %d публ. · %d пат."), view.PublicationsCount, view.PatentsCount)
			if view.MonthlyRoyaltyText != "" {
				ipLine += fmt.Sprintf(" · %s%s %s", view.MonthlyRoyaltyText, perMo, kit.PickLang(ru, "royalties", "роялти"))
			}
			content = append(content, WrapStyledLines(ipLine, contentW, m.Theme.Positive)...)
		}
		if len(view.Resume) > 0 {
			content = append(content, m.Theme.Label.Render(TruncateTail(kit.PickLang(ru, "Work History:", "Опыт работы:"), contentW, m.Theme.ASCII)))
			resItems := make([]string, 0, len(view.Resume))
			for _, r := range view.Resume {
				stale := ""
				if r.IsStale {
					stale = fmt.Sprintf(kit.PickLang(ru, " (gap %s)", " (перерыв %s)"), sim.FormatHumanDuration(r.GapMonths, m.Lang))
				}
				resItems = append(resItems, fmt.Sprintf("%s — %s (%s)%s", r.TrackText, r.PeakRoleName, r.DurationText, stale))
			}
			content = append(content, NewStyledList(resItems, contentW, m.Theme, m.Theme.Badge, m.Theme.Value)...)
		}

		// 4. Businesses & Real Estate
		content = append(content, contentRule, sectionHdr("Businesses & Real Estate", "Бизнес и недвижимость"))
		if len(view.Businesses) == 0 && len(view.Properties) == 0 {
			content = append(content, WrapStyledLines(kit.PickLang(ru, "No owned businesses or real estate.", "Нет активов в бизнесе и недвижимости."), contentW, m.Theme.Muted)...)
		} else {
			for _, bz := range view.Businesses {
				row := fmt.Sprintf("%s (%s) · %s %d · %.1f%% · %s%s · %s %s",
					bz.Name, bz.CityName, kit.PickLang(ru, "Staff", "Штат"), bz.Headcount, bz.MarketShare*100,
					bz.RevenueText, perMo, kit.PickLang(ru, "Debt", "Долг"), bz.DebtText)
				content = append(content, RenderWrappedBullet(bullet, row, contentW, m.Theme.Badge, m.Theme.Value)...)
			}
			star := "★ "
			if m.Theme.ASCII {
				star = "* "
			}
			for _, pr := range view.Properties {
				tag := "[" + pr.ModeText + "]"
				if pr.IsPrimary {
					tag = "[" + star + pr.ModeText + "]"
				}
				areaPart := ""
				if pr.FloorAreaText != "" {
					areaPart = " · " + pr.FloorAreaText
				}
				row := fmt.Sprintf("%s %s · %s%s", pr.Name, tag, pr.ValueText, areaPart)
				st := m.Theme.Value
				if pr.IsPrimary {
					st = m.Theme.Positive
				}
				content = append(content, RenderWrappedBullet(bullet, row, contentW, st, st)...)
			}
		}

		// 5. Financial Portfolio & Gear
		content = append(content, contentRule, sectionHdr("Financial Portfolio & Gear", "Финансовый портфель и имущество"))
		if len(view.Holdings) == 0 {
			content = append(content, WrapStyledLines(kit.PickLang(ru, "No financial holdings or gear.", "Нет финансовых позиций или имущества."), contentW, m.Theme.Muted)...)
		} else {
			holdItems := make([]string, 0, len(view.Holdings))
			for _, h := range view.Holdings {
				holdItems = append(holdItems, fmt.Sprintf("%s · %s", h.Name, h.Detail))
			}
			content = append(content, NewStyledList(holdItems, contentW, m.Theme, m.Theme.Badge, m.Theme.Value)...)
		}

		// 6. Family, Network & Cohort Peers
		content = append(content, contentRule, sectionHdr("Family, Network & Cohort Peers", "Семья, контакты и сверстники"))
		if len(view.Contacts) == 0 && len(view.Peers) == 0 {
			content = append(content, WrapStyledLines(kit.PickLang(ru, "No recorded social connections.", "Нет зарегистрированных связей."), contentW, m.Theme.Muted)...)
		} else {
			for _, c := range view.Contacts {
				row := fmt.Sprintf("[%s] %s (%s, %d) · %s %.0f%% · %s",
					c.RelationText, c.Name, c.CityName, c.AgeYears,
					kit.PickLang(ru, "Trust", "Доверие"), c.Strength, c.NetWorthText)
				content = append(content, RenderWrappedBullet(bullet, row, contentW, m.Theme.Badge, m.Theme.Value)...)
			}
			for _, p := range view.Peers {
				row := fmt.Sprintf("[%s] %s (%s, %d) · %s",
					p.RelationText, p.Name, p.CityName, p.AgeYears, p.NetWorthText)
				content = append(content, RenderWrappedBullet(bullet, row, contentW, m.Theme.Muted, m.Theme.Muted)...)
			}
		}

		// 7. Crime, Justice & Syndicate / Civic Office / Retirement Pension
		hasCrime := view.Crime.LegalStatusText != "" && (view.Crime.ConvictionsCount > 0 || view.Crime.TotalPrisonMonths > 0 || view.Crime.SyndicateRankText != "" || view.Crime.InWITSEC)
		if hasCrime {
			content = append(content, contentRule, sectionHdr("Justice, Crime & Syndicate", "Право, судимости и синдикат"))
			crimeKV := []KVItem{
				{Label: kit.PickLang(ru, "Legal Status:", "Статус:"), Value: view.Crime.LegalStatusText},
				{Label: kit.PickLang(ru, "Convictions:", "Судимости:"), Value: fmt.Sprintf("%d", view.Crime.ConvictionsCount)},
			}
			if view.Crime.TotalPrisonMonths > 0 {
				crimeKV = append(crimeKV, KVItem{
					Label: kit.PickLang(ru, "Prison Served:", "Отбыто срока:"),
					Value: sim.FormatHumanDuration(view.Crime.TotalPrisonMonths, m.Lang),
				})
			}
			if view.Crime.SyndicateRankText != "" {
				synVal := view.Crime.SyndicateRankText
				if view.Crime.SyndicateArchText != "" {
					synVal += " · " + view.Crime.SyndicateArchText
				}
				crimeKV = append(crimeKV, KVItem{
					Label: kit.PickLang(ru, "Syndicate:", "Синдикат:"),
					Value: synVal,
				})
			}
			if view.Crime.InWITSEC {
				crimeKV = append(crimeKV, KVItem{
					Label: kit.PickLang(ru, "WITSEC:", "Защита свидетелей:"),
					Value: kit.PickLang(ru, "Active", "Активна"),
				})
			}
			content = append(content, RenderKVGrid2Col(crimeKV, contentW, m.Theme.Label, m.Theme.Warning)...)
		}

		if view.Civic.PeakRung > 0 || view.Civic.ExecTermsServed > 0 || view.Civic.CurrentTitleText != "" {
			content = append(content, contentRule, sectionHdr("Civic Office & Governance", "Госслужба и политика"))
			civTitle := view.Civic.CurrentTitleText
			if civTitle == "" {
				civTitle = kit.PickLang(ru, "Former Officeholder", "Экс-чиновник")
			}
			civKV := []KVItem{
				{Label: kit.PickLang(ru, "Office:", "Должность:"), Value: civTitle},
				{Label: kit.PickLang(ru, "Peak Rung:", "Макс. ранг:"), Value: m.trParams("ui.tui.rung_short", map[string]kernel.ParamValue{"Rung": kernel.IntParam(int64(view.Civic.PeakRung))})},
			}
			if view.Civic.TrackText != "" {
				civKV = append(civKV, KVItem{Label: kit.PickLang(ru, "Track:", "Система:"), Value: view.Civic.TrackText})
			}
			if view.Civic.ExecTermsServed > 0 {
				civKV = append(civKV, KVItem{Label: kit.PickLang(ru, "Terms Served:", "Сроков у власти:"), Value: fmt.Sprintf("%d", view.Civic.ExecTermsServed)})
			}
			content = append(content, RenderKVGrid2Col(civKV, contentW, m.Theme.Label, m.Theme.Positive)...)
		}

		if view.AgeYears >= 18 {
			ret := m.client().QueryRetirement(m.Lang)
			content = append(content, contentRule, sectionHdr("State Pension & Retirement", "Пенсия и накопления"))
			retStatus := kit.PickLang(ru, fmt.Sprintf("Accruing (Age %d+)", ret.StatRetireAge), fmt.Sprintf("Накопление (с %d л.)", ret.StatRetireAge))
			if ret.Retired {
				retStatus = kit.PickLang(ru, "Retired", "На пенсии")
			}
			penKV := []KVItem{
				{Label: kit.PickLang(ru, "Status:", "Статус:"), Value: retStatus},
				{Label: kit.PickLang(ru, "Projected Pension:", "Пенсия/мес.:"), Value: ret.CurrentProjText + perMo},
				{Label: kit.PickLang(ru, "Totalized Service:", "Общий стаж:"), Value: sim.FormatHumanDuration(ret.TotalizedMonths, m.Lang)},
				{Label: kit.PickLang(ru, "Ret. Balance:", "Пенс. счета:"), Value: ret.TotalRetBalanceText},
			}
			content = append(content, RenderKVGrid2Col(penKV, contentW, m.Theme.Label, m.Theme.Value)...)
		}

		// 8. Chronicle Highlights
		content = append(content, contentRule, sectionHdr("Chronicle Highlights", "Хроника ключевых событий"))
		if len(view.Highlights) == 0 {
			content = append(content, WrapStyledLines(kit.PickLang(ru, "No chronicle entries yet.", "Записей хроники пока нет."), contentW, m.Theme.Muted)...)
		} else {
			for _, hl := range view.Highlights {
				catLbl := humanCategoryLabel(hl.Category, ru)
				row := fmt.Sprintf("%s [%s] %s", hl.Date, catLbl, hl.Text)
				style := m.Theme.Value
				switch hl.Tone {
				case "good":
					style = m.Theme.Positive
				case "bad":
					style = m.Theme.Negative
				}
				content = append(content, RenderWrappedBullet(bullet, row, contentW, style, style)...)
			}
		}
	}

	rendered, _, maxOff, actualOff := RenderScrollablePane(ScrollablePane{
		ID:       "life_dossier",
		Width:    innerW,
		Height:   maxBodyLines,
		Lines:    content,
		Offset:   m.LifeReviewScroll,
		ShowRail: true,
	}, m.Theme)
	m.LifeReviewScroll = actualOff
	m.setPaneOffset("life_dossier", actualOff)

	lines := []string{headerLine, rule}
	lines = append(lines, strings.Split(rendered, "\n")...)
	scrollInfo := ""
	if maxOff > 0 {
		scrollInfo = fmt.Sprintf("  (%d/%d)", m.LifeReviewScroll+1, maxOff+1)
	}
	exportBtn := kit.PickLang(ru, "[S: Export MD]", "[S: Экспорт MD]")
	footStr := m.tr("ui.review.footer")
	if toast := m.effectiveToast(); !toast.IsEmpty() {
		lines = append(lines, rule, kit.RenderToastBanner(toast, innerW, m.Theme))
	} else {
		lines = append(lines, rule)
	}
	footLineRelY := len(lines)
	rightFoot := m.Theme.Positive.Render(exportBtn) + m.Theme.Muted.Render(scrollInfo)
	rwFoot := ansi.StringWidth(exportBtn) + ansi.StringWidth(scrollInfo)
	lines = append(lines, m.Theme.JoinLeftRight(m.Theme.Footer.Render(TruncateTail(footStr, max(innerW-rwFoot-2, 12), m.Theme.ASCII)), rightFoot, innerW))

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), reviewFM, width, height, false, m.Theme)
	m.registerPaneRect("life_dossier", startX, startY+2, min(startX+innerW-1, width-1), min(startY+2+max(maxBodyLines-1, 0), height-1), maxOff)
	cw := ansi.StringWidth(closeBtn)
	m.addHit(startX+max(innerW-cw, 0), startY, min(startX+innerW-1, width-1), startY, func(mod *Model) tea.Cmd {
		return mod.closeModal("life_review")
	})
	ew := ansi.StringWidth(exportBtn)
	ex1 := startX + max(innerW-rwFoot, 0)
	m.addHit(ex1, startY+footLineRelY, min(ex1+ew-1, width-1), startY+footLineRelY, func(mod *Model) tea.Cmd {
		mod.exportDossierFromModal()
		return nil
	})
	return m.Theme.ClampFrame(placed, width, height)
}
