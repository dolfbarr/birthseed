package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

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
	case "pgup":
		m.LifeReviewScroll = maxInt(m.LifeReviewScroll-6, 0)
	case "pgdown":
		m.LifeReviewScroll += 6
	case "home":
		m.LifeReviewScroll = 0
	case "end":
		m.LifeReviewScroll = 9999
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

// RenderLifeReviewModal renders the styled native Lipgloss Life Dossier overlay backed by sim.LifeReviewView
// (RTM #52: structured bordered cards, aligned key-value tables, badges, and stat bars — zero raw Markdown!).
func (m *Model) RenderLifeReviewModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := width < 96 || height <= 25
	boxW := minInt(width-4, 102)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 78)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)
	maxBodyLines := maxInt(height-6-2*padV, 8)

	ruleChar := "─"
	if m.Theme.ASCII {
		ruleChar = "-"
	}
	rule := m.Theme.Rule.Render(strings.Repeat(ruleChar, innerW))
	thinRule := m.Theme.Rule.Render(strings.Repeat("·", innerW))

	view, err := m.Engine.BuildLifeReviewView(m.Lang)
	badge := pickLang(ru, "LIVE DOSSIER", "ТЕКУЩЕЕ ДОСЬЕ")
	if err == nil && view.IsFinal {
		badge = pickLang(ru, "FINAL LIFE REVIEW", "ИТОГИ ЖИЗНИ")
	} else if m.Engine.CanExportLifeReview() {
		badge = pickLang(ru, "FINAL LIFE REVIEW", "ИТОГИ ЖИЗНИ")
	}
	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	titleLeft := m.Theme.Brand.Render("WORLDLINE") + "  " + m.Theme.PanelTitle.Render(m.tr("ui.review.title"))
	titleRight := m.Theme.Badge.Render("["+badge+"]") + " " + m.Theme.Muted.Render(closeBtn)
	headerLine := joinLeftRight(titleLeft, titleRight, innerW)

	var content []string
	if err != nil {
		content = append(content, m.Theme.Negative.Render(FitWidth(err.Error(), innerW)))
	} else {
		perMo := pickLang(ru, "/mo", "/мес.")
		sectionHdr := func(en, r string) string {
			return m.Theme.PanelTitle.Render(FitWidth(pickLang(ru, en, r), innerW))
		}
		kvPair := func(k1, v1, k2, v2 string) string {
			half := (innerW - 2) / 2
			left := FitWidth(fmt.Sprintf("%s: %s", k1, v1), half)
			right := FitWidth(fmt.Sprintf("%s: %s", k2, v2), innerW-half-2)
			return FitWidth(m.Theme.Value.Render(left)+"  "+m.Theme.Value.Render(right), innerW)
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
		content = append(content, joinLeftRight(nameLine, statusPill, innerW))
		if view.DeathCauseText != "" {
			content = append(content, m.Theme.Negative.Render(FitWidth(
				fmt.Sprintf("%s%s: %s", m.Icons.Death, pickLang(ru, "Cause of Death", "Причина смерти"), view.DeathCauseText), innerW)))
		}
		content = append(content,
			kvPair(
				pickLang(ru, "Age & Date", "Возраст и дата"), fmt.Sprintf("%d (%s)", view.AgeYears, view.Date),
				pickLang(ru, "Location", "Город"), fmt.Sprintf("%s (%s)", view.CityName, view.CountryISO3),
			),
			kvPair(
				pickLang(ru, "Tax Residency", "Налоги"), fmt.Sprintf("%s (%s)", view.TaxResidencyCountry, sim.FormatHumanDuration(view.ResidencyMonths, m.Lang)),
				pickLang(ru, "Lifestyle", "Уровень жизни"), view.LifestyleText,
			),
		)

		// 2. Wealth & Vitals Cards (aligned table + stat bars)
		content = append(content, thinRule)
		wealthLine := fmt.Sprintf("%s %s   ·   %s %s   ·   %s %s%s",
			m.Theme.Label.Render(pickLang(ru, "Net Worth:", "Капитал:")), m.Theme.Positive.Render(view.NetWorthText),
			m.Theme.Label.Render(pickLang(ru, "Cash:", "Наличные:")), m.Theme.Value.Render(view.CashText),
			m.Theme.Label.Render(pickLang(ru, "Debt:", "Долг:")), m.Theme.Warning.Render(view.MonthlyDebtText), perMo)
		content = append(content, ClampLine(wealthLine, innerW))

		hpBar := RenderGauge4(view.Health, m.Theme.ASCII)
		stBar := RenderGauge4(view.Stress, m.Theme.ASCII)
		eduBar := RenderGauge4(view.Education, m.Theme.ASCII)
		repBar := RenderGauge4((view.Reputation+100.0)/2.0, m.Theme.ASCII)
		vitals1 := fmt.Sprintf("%s %s %.0f   %s %s %.0f   %s %s %.0f",
			m.Theme.Label.Render(pickLang(ru, "Health", "Здоровье")), m.Theme.Positive.Render(hpBar), view.Health,
			m.Theme.Label.Render(pickLang(ru, "Stress", "Стресс")), m.Theme.Warning.Render(stBar), view.Stress,
			m.Theme.Label.Render(pickLang(ru, "Education", "Образование")), m.Theme.Badge.Render(eduBar), view.Education)
		vitals2 := fmt.Sprintf("%s %s %.0f   ·   %s %.0f",
			m.Theme.Label.Render(pickLang(ru, "Reputation", "Репутация")), m.Theme.Value.Render(repBar), view.Reputation,
			m.Theme.Label.Render(pickLang(ru, "Credit Score:", "Кредитный рейтинг:")), view.CreditScore)
		content = append(content, ClampLine(vitals1, innerW), ClampLine(vitals2, innerW))

		// 3. Career, Degrees, Resume & Research
		content = append(content, rule, sectionHdr("Career, Education & Research", "Карьера, образование и наука"))
		content = append(content, m.Theme.Value.Render(FitWidth(fmt.Sprintf("%s: %s", pickLang(ru, "Role", "Занятость"), view.OccupationLine), innerW)))
		if len(view.Degrees) > 0 {
			content = append(content, m.Theme.Badge.Render(FitWidth(fmt.Sprintf("%s: %s", pickLang(ru, "Degrees", "Дипломы"), strings.Join(view.Degrees, ", ")), innerW)))
		}
		if view.PublicationsCount > 0 || view.PatentsCount > 0 {
			ipLine := fmt.Sprintf(pickLang(ru, "Research & IP: %d publications · %d patents", "Наука и патенты: %d публ. · %d пат."), view.PublicationsCount, view.PatentsCount)
			if view.MonthlyRoyaltyText != "" {
				ipLine += fmt.Sprintf(" · %s%s %s", view.MonthlyRoyaltyText, perMo, pickLang(ru, "royalties", "роялти"))
			}
			content = append(content, m.Theme.Positive.Render(FitWidth(ipLine, innerW)))
		}
		if len(view.Resume) > 0 {
			content = append(content, m.Theme.Label.Render(FitWidth(pickLang(ru, "Work History:", "Опыт работы:"), innerW)))
			for _, r := range view.Resume {
				stale := ""
				if r.IsStale {
					stale = fmt.Sprintf(pickLang(ru, " (gap %s)", " (перерыв %s)"), sim.FormatHumanDuration(r.GapMonths, m.Lang))
				}
				row := fmt.Sprintf("  • %s — %s (%s)%s", r.TrackText, r.PeakRoleName, r.DurationText, stale)
				content = append(content, m.Theme.Value.Render(FitWidth(row, innerW)))
			}
		}

		// 4. Businesses & Real Estate
		content = append(content, rule, sectionHdr("Businesses & Real Estate", "Бизнес и недвижимость"))
		if len(view.Businesses) == 0 && len(view.Properties) == 0 {
			content = append(content, m.Theme.Muted.Render(FitWidth(pickLang(ru, "No owned businesses or real estate.", "Нет активов в бизнесе и недвижимости."), innerW)))
		} else {
			for _, bz := range view.Businesses {
				row := fmt.Sprintf("  • %s (%s) · %s %d · %.1f%% · %s%s · %s %s",
					bz.Name, bz.CityName, pickLang(ru, "Staff", "Штат"), bz.Headcount, bz.MarketShare*100,
					bz.RevenueText, perMo, pickLang(ru, "Debt", "Долг"), bz.DebtText)
				content = append(content, m.Theme.Value.Render(FitWidth(row, innerW)))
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
				row := fmt.Sprintf("  • %s %s · %s%s", pr.Name, tag, pr.ValueText, areaPart)
				if pr.IsPrimary {
					content = append(content, m.Theme.Positive.Render(FitWidth(row, innerW)))
				} else {
					content = append(content, m.Theme.Value.Render(FitWidth(row, innerW)))
				}
			}
		}

		// 5. Financial Portfolio & Gear
		content = append(content, rule, sectionHdr("Financial Portfolio & Gear", "Финансовый портфель и имущество"))
		if len(view.Holdings) == 0 {
			content = append(content, m.Theme.Muted.Render(FitWidth(pickLang(ru, "No financial holdings or gear.", "Нет финансовых позиций или имущества."), innerW)))
		} else {
			for _, h := range view.Holdings {
				row := fmt.Sprintf("  • %s · %s", h.Name, h.Detail)
				content = append(content, m.Theme.Value.Render(FitWidth(row, innerW)))
			}
		}

		// 6. Family, Network & Cohort Peers
		content = append(content, rule, sectionHdr("Family, Network & Cohort Peers", "Семья, контакты и сверстники"))
		if len(view.Contacts) == 0 && len(view.Peers) == 0 {
			content = append(content, m.Theme.Muted.Render(FitWidth(pickLang(ru, "No recorded social connections.", "Нет зарегистрированных связей."), innerW)))
		} else {
			for _, c := range view.Contacts {
				row := fmt.Sprintf("  • [%s] %s (%s, %d) · %s %.0f%% · %s",
					c.RelationText, c.Name, c.CityName, c.AgeYears,
					pickLang(ru, "Trust", "Доверие"), c.Strength, c.NetWorthText)
				content = append(content, m.Theme.Value.Render(FitWidth(row, innerW)))
			}
			for _, p := range view.Peers {
				row := fmt.Sprintf("  • [%s] %s (%s, %d) · %s",
					p.RelationText, p.Name, p.CityName, p.AgeYears, p.NetWorthText)
				content = append(content, m.Theme.Muted.Render(FitWidth(row, innerW)))
			}
		}

		// 7. Chronicle Highlights
		content = append(content, rule, sectionHdr("Chronicle Highlights", "Хроника ключевых событий"))
		if len(view.Highlights) == 0 {
			content = append(content, m.Theme.Muted.Render(FitWidth(pickLang(ru, "No chronicle entries yet.", "Записей хроники пока нет."), innerW)))
		} else {
			for _, hl := range view.Highlights {
				catLbl := humanCategoryLabel(hl.Category, ru)
				row := fmt.Sprintf("  • %s [%s] %s", hl.Date, catLbl, hl.Text)
				style := m.Theme.Value
				switch hl.Tone {
				case "good":
					style = m.Theme.Positive
				case "bad":
					style = m.Theme.Negative
				}
				content = append(content, style.Render(FitWidth(row, innerW)))
			}
		}
	}

	maxScroll := maxInt(len(content)-maxBodyLines, 0)
	m.LifeReviewScroll = clampInt(m.LifeReviewScroll, 0, maxScroll)
	end := minInt(m.LifeReviewScroll+maxBodyLines, len(content))

	lines := []string{headerLine, rule}
	lines = append(lines, content[m.LifeReviewScroll:end]...)
	for len(lines) < 2+maxBodyLines {
		lines = append(lines, FitWidth("", innerW))
	}
	scrollInfo := ""
	if maxScroll > 0 {
		scrollInfo = fmt.Sprintf("  (%d/%d)", m.LifeReviewScroll+1, maxScroll+1)
	}
	lines = append(lines, rule, joinLeftRight(m.Theme.Footer.Render(m.tr("ui.review.footer")), m.Theme.Muted.Render(scrollInfo), innerW))

	modalStyle := m.Theme.ModalBox.Padding(padV, padX).Width(boxW)
	modal := modalStyle.Render(strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV
	cw := ansi.StringWidth(closeBtn)
	m.addHit(startX+maxInt(innerW-cw, 0), startY, minInt(startX+innerW-1, width-1), startY, func(mod *Model) tea.Cmd {
		mod.ShowLifeReview = false
		mod.LifeReviewScroll = 0
		return nil
	})
	return ClampFrame(placed, width, height)
}
