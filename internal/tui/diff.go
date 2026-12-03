package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"worldline/internal/sim"
)

// OpenTimelineDiff opens the 2-Branch Visual Timeline Diff modal (Sandbox mode only).
func (m *Model) OpenTimelineDiff() {
	if !m.IsSandboxMode() {
		m.StatusMsg = m.tr("ui.sandbox_only")
		return
	}
	m.syncActiveTimelineHead()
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
	m.DiffBranchA = branchA
	m.DiffBranchB = active.ID
	m.DiffLatestHeads = false // Default: Common-Tick USD alignment
	m.ShowDiff = true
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
	out := make([]sim.TimelineBranchInput, 0, len(m.Timelines))
	for _, tl := range m.Timelines {
		out = append(out, sim.TimelineBranchInput{
			ID:           tl.ID,
			Name:         tl.Name,
			ParentID:     tl.ParentID,
			ForkTick:     tl.ForkTick,
			HeadTick:     tl.HeadTick,
			HeadSnapshot: tl.Snapshot,
			History:      tl.History,
		})
	}
	return out
}

func (m *Model) handleDiffModalKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "d", "q":
		m.ShowDiff = false
	case "m":
		m.DiffLatestHeads = !m.DiffLatestHeads
	case "tab":
		m.CycleDiffBranchB()
	case "l":
		m.ToggleLang()
	}
	return m, nil
}

func (m *Model) handleLifeReviewModalKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "e", "q":
		m.ShowLifeReview = false
		m.LifeReviewScroll = 0
	case "up", "k":
		if m.LifeReviewScroll > 0 {
			m.LifeReviewScroll--
		}
	case "down", "j":
		m.LifeReviewScroll++
	case "l":
		m.ToggleLang()
	}
	return m, nil
}

// RenderTimelineDiffModal renders the 2-Branch Visual Timeline Diff overlay with LCA Fork Point,
// Common-Tick USD vs [M] Latest Heads toggle, Actor/Macro metric deltas, and Only-in-A / Only-in-B entities.
func (m *Model) RenderTimelineDiffModal(width, height int) string {
	boxW := minInt(width-4, 114)
	if boxW < 70 {
		boxW = width - 2
	}
	innerW := boxW - 6
	maxContentH := height - 6
	if maxContentH < 14 {
		maxContentH = 14
	}

	diff, err := m.Engine.DiffTimelineInputs(m.Lang, m.buildTimelineDiffInputs(), m.DiffBranchA, m.DiffBranchB, m.DiffLatestHeads)
	if err != nil {
		errLines := []string{
			m.Theme.PanelTitle.Render(m.tr("ui.diff.title")),
			"",
			m.Theme.Negative.Render(FitWidth(err.Error(), innerW)),
			"",
			m.Theme.Footer.Render(m.tr("ui.diff.footer")),
		}
		modal := m.Theme.ModalBox.Width(boxW).Render(strings.Join(errLines, "\n"))
		return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal), width, height)
	}

	modeText := m.tr("ui.diff.mode_common")
	if diff.LatestHeads {
		modeText = m.tr("ui.diff.mode_latest")
	}
	lcaLabel := fmt.Sprintf("LCA: %s @ t=%d (%s)", diff.LCABranchID, diff.LCAForkTick, diff.LCAForkDate)
	if diff.LCABranchID == "" {
		lcaLabel = fmt.Sprintf("LCA: t=%d", diff.LCAForkTick)
	}
	titleLeft := m.Theme.PanelTitle.Render(m.tr("ui.diff.title")) + "  " + m.Theme.Badge.Render("["+modeText+"]")
	titleRight := m.Theme.Muted.Render(lcaLabel)
	headerLine := joinLeftRight(titleLeft, titleRight, innerW)

	ctxA := fmt.Sprintf("A: %s (t=%d · %s) — %s", diff.BranchAName, diff.ComparedTickA, diff.ComparedDateA, diff.ContextA)
	ctxB := fmt.Sprintf("B: %s (t=%d · %s) — %s", diff.BranchBName, diff.ComparedTickB, diff.ComparedDateB, diff.ContextB)

	// Split columns: left 56%, right 42%, 2-cell gutter.
	leftW := innerW * 56 / 100
	rightW := innerW - leftW - 2
	if rightW < 28 {
		rightW = 28
		leftW = innerW - rightW - 2
	}

	// Top-left: Character Metrics table.
	var metricLines []string
	metricLines = append(metricLines, m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.diff.metrics"), leftW)))
	labelW := maxInt(leftW-30, 14)
	hdr := fmt.Sprintf("%-*s %8s %8s %9s", labelW, "", "A", "B", "Δ")
	metricLines = append(metricLines, m.Theme.Muted.Render(FitWidth(hdr, leftW)))
	for _, row := range diff.ActorMetrics {
		metricLines = append(metricLines, m.renderMetricDiffRow(row, labelW, leftW))
	}

	// Top-right: Home Macro table.
	var macroLines []string
	macroLines = append(macroLines, m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.diff.macro"), rightW)))
	mLabelW := maxInt(rightW-26, 10)
	mHdr := fmt.Sprintf("%-*s %7s %7s %8s", mLabelW, "", "A", "B", "Δ")
	macroLines = append(macroLines, m.Theme.Muted.Render(FitWidth(mHdr, rightW)))
	for _, row := range diff.MacroDeltas {
		macroLines = append(macroLines, m.renderCompactMacroRow(row, mLabelW, rightW))
	}

	topLeft := lipgloss.NewStyle().Width(leftW).Render(strings.Join(metricLines, "\n"))
	topRight := lipgloss.NewStyle().Width(rightW).Render(strings.Join(macroLines, "\n"))
	topBlock := lipgloss.JoinHorizontal(lipgloss.Top, topLeft, "  ", topRight)

	// Bottom split: Only in A vs Only in B (50/50 split).
	halfW := (innerW - 2) / 2
	rightHalfW := innerW - halfW - 2
	entBudget := maxContentH - len(metricLines) - 7
	if entBudget < 3 {
		entBudget = 3
	}
	if entBudget > 8 {
		entBudget = 8
	}

	onlyALines := []string{m.Theme.PanelTitle.Render(FitWidth(fmt.Sprintf("%s (%s)", m.tr("ui.diff.only_a"), diff.BranchAName), halfW))}
	if len(diff.OnlyInA) == 0 {
		onlyALines = append(onlyALines, m.Theme.Muted.Render(FitWidth("  "+m.tr("ui.diff.none"), halfW)))
	} else {
		for i, item := range diff.OnlyInA {
			if i >= entBudget {
				break
			}
			line := fmt.Sprintf("- %s (%s)", item.Label, item.Detail)
			onlyALines = append(onlyALines, m.Theme.Warning.Render(FitWidth(line, halfW)))
		}
	}

	onlyBLines := []string{m.Theme.PanelTitle.Render(FitWidth(fmt.Sprintf("%s (%s)", m.tr("ui.diff.only_b"), diff.BranchBName), rightHalfW))}
	if len(diff.OnlyInB) == 0 {
		onlyBLines = append(onlyBLines, m.Theme.Muted.Render(FitWidth("  "+m.tr("ui.diff.none"), rightHalfW)))
	} else {
		for i, item := range diff.OnlyInB {
			if i >= entBudget {
				break
			}
			line := fmt.Sprintf("+ %s (%s)", item.Label, item.Detail)
			onlyBLines = append(onlyBLines, m.Theme.Positive.Render(FitWidth(line, rightHalfW)))
		}
	}

	botLeft := lipgloss.NewStyle().Width(halfW).Render(strings.Join(onlyALines, "\n"))
	botRight := lipgloss.NewStyle().Width(rightHalfW).Render(strings.Join(onlyBLines, "\n"))
	botBlock := lipgloss.JoinHorizontal(lipgloss.Top, botLeft, "  ", botRight)

	ruleChar := "─"
	if m.Theme.ASCII {
		ruleChar = "-"
	}
	rule := m.Theme.Rule.Render(strings.Repeat(ruleChar, innerW))
	body := strings.Join([]string{
		headerLine,
		m.Theme.Value.Render(FitWidth(ctxA, innerW)),
		m.Theme.Positive.Render(FitWidth(ctxB, innerW)),
		rule,
		topBlock,
		rule,
		botBlock,
		"",
		m.Theme.Footer.Render(FitWidth(m.tr("ui.diff.footer"), innerW)),
	}, "\n")

	modal := m.Theme.ModalBox.Width(boxW).Render(body)
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal), width, height)
}

func (m *Model) renderMetricDiffRow(row sim.MetricDiffRow, labelW, totalW int) string {
	lbl := FitWidth(row.Label, labelW)
	deltaStyle := m.Theme.Muted
	if row.DeltaRaw > 0.0001 {
		if row.PositiveIsGood {
			deltaStyle = m.Theme.Positive
		} else {
			deltaStyle = m.Theme.Negative
		}
	} else if row.DeltaRaw < -0.0001 {
		if row.PositiveIsGood {
			deltaStyle = m.Theme.Negative
		} else {
			deltaStyle = m.Theme.Positive
		}
	}
	base := fmt.Sprintf("%s %8s %8s ", lbl, row.ValueA, row.ValueB)
	return ClampLine(m.Theme.Value.Render(base)+deltaStyle.Render(fmt.Sprintf("%9s", row.Delta)), totalW)
}

func (m *Model) renderCompactMacroRow(row sim.MetricDiffRow, labelW, totalW int) string {
	lbl := FitWidth(row.Label, labelW)
	deltaStyle := m.Theme.Muted
	if row.DeltaRaw > 0.0001 {
		if row.PositiveIsGood {
			deltaStyle = m.Theme.Positive
		} else {
			deltaStyle = m.Theme.Negative
		}
	} else if row.DeltaRaw < -0.0001 {
		if row.PositiveIsGood {
			deltaStyle = m.Theme.Negative
		} else {
			deltaStyle = m.Theme.Positive
		}
	}
	base := fmt.Sprintf("%s %7s %7s ", lbl, row.ValueA, row.ValueB)
	return ClampLine(m.Theme.Value.Render(base)+deltaStyle.Render(fmt.Sprintf("%8s", row.Delta)), totalW)
}

// RenderLifeReviewModal renders the scrollable Markdown Life Review / Character Dossier overlay.
func (m *Model) RenderLifeReviewModal(width, height int) string {
	boxW := minInt(width-6, 92)
	innerW := boxW - 6
	maxLines := height - 8
	if maxLines < 8 {
		maxLines = 8
	}

	md, err := m.Engine.ExportDossierMarkdown(m.Lang)
	if err != nil {
		md = err.Error()
	}
	rawLines := strings.Split(strings.TrimRight(md, "\n"), "\n")
	maxScroll := len(rawLines) - maxLines
	if maxScroll < 0 {
		maxScroll = 0
	}
	if m.LifeReviewScroll > maxScroll {
		m.LifeReviewScroll = maxScroll
	}
	end := minInt(m.LifeReviewScroll+maxLines, len(rawLines))

	badge := "LIVE DOSSIER"
	if m.Engine.CanExportLifeReview() {
		badge = "FINAL LIFE REVIEW"
	}
	if m.Lang == "ru" {
		if m.Engine.CanExportLifeReview() {
			badge = "ИТОГИ ЖИЗНИ"
		} else {
			badge = "ТЕКУЩЕЕ ДОСЬЕ"
		}
	}

	ruleChar := "─"
	if m.Theme.ASCII {
		ruleChar = "-"
	}
	lines := []string{
		joinLeftRight(m.Theme.PanelTitle.Render(m.tr("ui.review.title")), m.Theme.Badge.Render("["+badge+"]"), innerW),
		m.Theme.Rule.Render(strings.Repeat(ruleChar, innerW)),
	}
	for _, ln := range rawLines[m.LifeReviewScroll:end] {
		clamped := FitWidth(ln, innerW)
		switch {
		case strings.HasPrefix(ln, "# "):
			lines = append(lines, m.Theme.Brand.Render(clamped))
		case strings.HasPrefix(ln, "## "):
			lines = append(lines, m.Theme.PanelTitle.Render(clamped))
		default:
			lines = append(lines, m.Theme.Value.Render(clamped))
		}
	}
	lines = append(lines, "", m.Theme.Footer.Render(FitWidth(m.tr("ui.review.footer"), innerW)))
	modal := m.Theme.ModalBox.Width(boxW).Render(strings.Join(lines, "\n"))
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal), width, height)
}
