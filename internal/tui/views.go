package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/domain/modern"
	"worldline/internal/sim"
)

// RenderCareerMoneyView renders View 2 ([2] Career & Money) with clickable sub-tabs:
// Jobs & Lifestyle | My Businesses | Markets & Bonds.
func (m *Model) RenderCareerMoneyView(hud sim.HUDView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	if hud.AgeYears < 18 {
		boxW := minInt(width-4, 78)
		innerW := boxW - 6
		lines := []string{
			m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.nav.career_money"), innerW)),
			"",
			m.Theme.Value.Render(FitWidth(m.tr("ui.minor_lock"), innerW)),
			"",
			m.Theme.Muted.Render(FitWidth(fmt.Sprintf("%s: %d / 18   ·   %s: %.0f",
				pickLang(ru, "Current Age", "Текущий возраст"), hud.AgeYears,
				pickLang(ru, "Education", "Образование"), hud.Education), innerW)),
		}
		box := m.Theme.PanelBox.Width(boxW).Render(strings.Join(lines, "\n"))
		return lipgloss.Place(width, bodyHeight, lipgloss.Center, lipgloss.Center, box)
	}

	subBar := m.renderSubTabs(3, width, []subTabItem{
		{label: m.tr("ui.sub.jobs"), active: m.ActiveTab == TabCareer, onClick: func(mod *Model) { mod.ActiveTab = TabCareer }},
		{label: m.tr("ui.sub.business"), active: m.ActiveTab == TabBusiness, onClick: func(mod *Model) { mod.ActiveTab = TabBusiness }},
		{label: m.tr("ui.sub.markets"), active: m.ActiveTab == TabMarkets, onClick: func(mod *Model) { mod.ActiveTab = TabMarkets }},
		{label: m.tr("ui.sub.items"), active: m.ActiveTab == TabItems, onClick: func(mod *Model) { mod.ActiveTab = TabItems }},
	})
	subBodyH := maxInt(bodyHeight-1, 8)
	var content string
	switch m.ActiveTab {
	case TabBusiness:
		content = m.RenderBusinessTab(m.Engine.QueryBusinesses(m.Lang), width, subBodyH, compact)
	case TabMarkets:
		content = m.RenderMarketsTab(m.Engine.QueryMarkets(m.Lang, 0, maxInt(subBodyH-3, 8)), width, subBodyH, compact)
	case TabItems:
		content = m.RenderItemsTab(m.Engine.QueryItems(m.Lang), width, subBodyH, compact)
	default:
		content = m.RenderCareerTab(m.Engine.QueryCharacter(m.Lang), width, subBodyH, compact)
	}
	return subBar + "\n" + content
}

type subTabItem struct {
	label   string
	active  bool
	onClick func(*Model)
}

func (m *Model) renderSubTabs(y, width int, items []subTabItem) string {
	var parts []string
	x := 0
	for _, it := range items {
		raw := " " + it.label + " "
		w := ansi.StringWidth(raw)
		cb := it.onClick
		m.addHit(x, y, x+w-1, y, func(mod *Model) tea.Cmd {
			cb(mod)
			return nil
		})
		if it.active {
			parts = append(parts, m.Theme.Selected.Render(raw))
		} else {
			parts = append(parts, m.Theme.Muted.Render(raw))
		}
		x += w + 2
	}
	return ClampLine(strings.Join(parts, "  "), width)
}

// RenderMarketsTab renders Easy Investing by default (3 guided funds + Auto-Invest toggle)
// with a one-click [M: Pro Manual] switch to the full 36-index sparkline + sovereign bond terminal.
func (m *Model) RenderMarketsTab(mkts sim.MarketsView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	const topY = 4 // HUD (3) + sub-tab bar (1)

	if !m.ProMarketsMode {
		return m.renderEasyMarketsTab(mkts, width, bodyHeight, compact, topY, ru)
	}

	easyBtn := pickLang(ru, "[M: Easy Mode]", "[M: Простой режим]")
	buyBtn := pickLang(ru, "[B: Buy 1 Share]", "[B: Купить 1]")
	sellBtn := pickLang(ru, "[S: Sell 1 Share]", "[S: Продать 1]")
	bondBtn := pickLang(ru, "[O: Buy Bond]", "[O: Облигация]")
	canSellSelected := m.MarketCursor < len(mkts.Equities) && mkts.Equities[m.MarketCursor].OwnedMillis > 0
	sellStyle := m.Theme.Locked
	if canSellSelected {
		sellStyle = m.Theme.Warning
	}
	hint := ClampLine(m.Theme.Badge.Render(easyBtn)+"  "+m.Theme.Positive.Render(buyBtn)+"  "+sellStyle.Render(sellBtn)+"  "+m.Theme.Badge.Render(bondBtn), width)

	bx := 0
	ew := ansi.StringWidth(easyBtn)
	m.addHit(bx, topY, bx+ew-1, topY, func(mod *Model) tea.Cmd { mod.ProMarketsMode = false; return nil })
	bx += ew + 2
	bw := ansi.StringWidth(buyBtn)
	m.addHit(bx, topY, bx+bw-1, topY, func(mod *Model) tea.Cmd {
		_, cmd := mod.handleMarketsKey("b")
		return cmd
	})
	bx += bw + 2
	sw := ansi.StringWidth(sellBtn)
	if canSellSelected {
		m.addHit(bx, topY, bx+sw-1, topY, func(mod *Model) tea.Cmd {
			_, cmd := mod.handleMarketsKey("s")
			return cmd
		})
	}
	bx += sw + 2
	ow := ansi.StringWidth(bondBtn)
	m.addHit(bx, topY, bx+ow-1, topY, func(mod *Model) tea.Cmd {
		_, cmd := mod.handleMarketsKey("o")
		return cmd
	})

	panelH := maxInt(bodyHeight-1, 8)
	type rowHit struct {
		relY int
		idx  int
	}
	var eqHits []rowHit
	buildEquities := func(innerW, innerH int) []string {
		lines := []string{m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.markets.equities"), innerW))}
		maxRows := innerH - 1
		sparkW := 10
		if innerW < 58 {
			sparkW = 8
		}
		for i, eq := range mkts.Equities {
			if i >= maxRows {
				break
			}
			prefix := "  "
			if i == m.MarketCursor {
				prefix = "> "
			}
			spark := RenderSparkline(eq.History, sparkW, m.Theme.ASCII)
			deltaStr := FormatDeltaPct(eq.DeltaPct)
			priceStr := sim.FormatHumanMoney(eq.Price, eq.Symbol)
			ownStr := ""
			if eq.OwnedMillis > 0 {
				if eq.OwnedMillis%1000 == 0 {
					ownStr = fmt.Sprintf(" (%d)", eq.OwnedMillis/1000)
				} else {
					ownStr = fmt.Sprintf(" (%.1f)", float64(eq.OwnedMillis)/1000.0)
				}
			}
			nameCol := FitWidth(fmt.Sprintf("%s%s", prefix, eq.Name), maxInt(innerW-28-sparkW, 14))
			row := FitWidth(fmt.Sprintf("%s %9s %s %6s%s", nameCol, priceStr, spark, deltaStr, ownStr), innerW)
			eqHits = append(eqHits, rowHit{relY: len(lines), idx: i})
			if i == m.MarketCursor {
				lines = append(lines, m.Theme.Selected.Render(row))
			} else if eq.DeltaPct > 0.05 {
				lines = append(lines, m.Theme.Value.Render(row))
			} else {
				lines = append(lines, m.Theme.Muted.Render(row))
			}
		}
		return lines
	}

	var bondHits []rowHit
	buildBonds := func(innerW, innerH int) []string {
		lines := []string{m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.markets.bonds"), innerW))}
		for i, b := range mkts.Bonds {
			if len(lines) >= innerH {
				break
			}
			mark := "  "
			if i == m.BondCursor {
				mark = "> "
			}
			held := sim.FormatHumanMoney(b.OwnedPrincipal, b.Symbol)
			line := fmt.Sprintf("%s%s · %.1f%% · %s", mark, b.CountryName, b.PolicyRate*100.0, held)
			bondHits = append(bondHits, rowHit{relY: len(lines), idx: i})
			if i == m.BondCursor {
				lines = append(lines, m.Theme.Selected.Render(FitWidth(line, innerW)))
			} else {
				lines = append(lines, m.Theme.Value.Render(FitWidth(line, innerW)))
			}
		}
		if len(lines)+2 <= innerH {
			lines = append(lines, "", m.Theme.PanelTitle.Render(FitWidth(m.tr("hud.debt"), innerW)))
			if len(mkts.Debts) == 0 {
				lines = append(lines, m.Theme.Muted.Render(FitWidth(pickLang(ru, "No active debts.", "Нет активных долгов."), innerW)))
			} else {
				perMo := pickLang(ru, "/month", "/мес.")
				for _, d := range mkts.Debts {
					if len(lines) >= innerH {
						break
					}
					line := fmt.Sprintf("%s: %s%s", d.Kind, sim.FormatHumanMoney(d.MonthlyAmt, d.Symbol), perMo)
					if d.Arrears > 0 {
						line += fmt.Sprintf(" (%s %s)", pickLang(ru, "past due", "просрочка"), sim.FormatHumanMoney(d.Arrears, d.Symbol))
					}
					lines = append(lines, m.Theme.Warning.Render(FitWidth(line, innerW)))
				}
			}
		}
		return lines
	}

	if compact {
		topH := maxInt(panelH*62/100, 6)
		botH := maxInt(panelH-topH, 5)
		innerW := maxInt(width-4, 20)
		eqLines := buildEquities(innerW, maxInt(topH-2, 4))
		for _, h := range eqHits {
			idx := h.idx
			y := topY + 2 + h.relY
			m.addHit(2, y, width-3, y, func(mod *Model) tea.Cmd { mod.MarketCursor = idx; return nil })
		}
		bLines := buildBonds(innerW, maxInt(botH-2, 3))
		for _, h := range bondHits {
			idx := h.idx
			y := topY + 1 + topH + 1 + h.relY
			m.addHit(2, y, width-3, y, func(mod *Model) tea.Cmd { mod.BondCursor = idx; return nil })
		}
		topBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(topH-2, 4)).Render(strings.Join(eqLines, "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(botH-2, 3)).Render(strings.Join(bLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 62 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	eqLines := buildEquities(leftW-4, innerH)
	bLines := buildBonds(rightW-4, innerH)
	for _, h := range eqHits {
		idx := h.idx
		y := topY + 2 + h.relY
		m.addHit(2, y, leftW-3, y, func(mod *Model) tea.Cmd { mod.MarketCursor = idx; return nil })
	}
	for _, h := range bondHits {
		idx := h.idx
		y := topY + 2 + h.relY
		m.addHit(leftW+3, y, width-3, y, func(mod *Model) tea.Cmd { mod.BondCursor = idx; return nil })
	}
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(eqLines, "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(bLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

// RenderCareerTab renders Jobs, Lifestyle & Taxes with human-readable salaries, durations, and zero acronyms.
func (m *Model) RenderCareerTab(ch sim.CharacterView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	const topY = 4

	canEnroll := ch.EnrolledDegree == ""
	canRetire := ch.AgeYears >= 55

	lifeBtn := pickLang(ru, "[S: Lifestyle]", "[S: Уровень жизни]")
	degBtn := pickLang(ru, "[U: Study Degree]", "[U: Диплом/Вуз]")
	if ch.EnrolledDegree != "" {
		degBtn = pickLang(ru, "[U: Studying]", "[U: Идёт учёба]")
	}
	bwCost := 8
	if ch.Employed {
		bwCost = 12
	}
	huntBtn := pickLang(ru, "[H: Job Search OFF]", "[H: Поиск ВЫКЛ]")
	huntStyle := m.Theme.Badge
	if ch.JobSearchActive {
		huntBtn = fmt.Sprintf(pickLang(ru, "[H: Job Search ON +%d load]", "[H: Поиск ВКЛ +%d]"), bwCost)
		huntStyle = m.Theme.Positive
	}
	branchLbl := pickLang(ru, "All", "Все")
	switch ch.JobSearchTargetBranch {
	case modern.BranchIC:
		branchLbl = pickLang(ru, "IC", "Спец.")
	case modern.BranchManagement:
		branchLbl = pickLang(ru, "Mgmt", "Упр.")
	}
	branchBtn := fmt.Sprintf(pickLang(ru, "[K: Track: %s]", "[K: Ветка: %s]"), branchLbl)
	retBtn := pickLang(ru, "[X: Retire (55+)]", "[X: Пенсия (55+)]")

	degStyle := m.Theme.Badge
	if !canEnroll {
		degStyle = m.Theme.Locked
	}
	retStyle := m.Theme.Locked
	if canRetire {
		retStyle = m.Theme.Warning
	}
	hint := ClampLine(
		m.Theme.Badge.Render(lifeBtn)+"  "+
			degStyle.Render(degBtn)+"  "+
			huntStyle.Render(huntBtn)+"  "+
			m.Theme.Muted.Render(branchBtn)+"  "+
			retStyle.Render(retBtn),
		width,
	)

	ax := 0
	lw := ansi.StringWidth(lifeBtn)
	m.addHit(ax, topY, ax+lw-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleJobsKey("s"); return cmd })
	ax += lw + 2
	dw := ansi.StringWidth(degBtn)
	if canEnroll {
		m.addHit(ax, topY, ax+dw-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleJobsKey("u"); return cmd })
	}
	ax += dw + 2
	hw := ansi.StringWidth(huntBtn)
	m.addHit(ax, topY, ax+hw-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleJobsKey("h"); return cmd })
	ax += hw + 2
	bwBtn := ansi.StringWidth(branchBtn)
	m.addHit(ax, topY, ax+bwBtn-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleJobsKey("k"); return cmd })
	ax += bwBtn + 2
	rw := ansi.StringWidth(retBtn)
	if canRetire {
		m.addHit(ax, topY, ax+rw-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleJobsKey("x"); return cmd })
	}

	panelH := maxInt(bodyHeight-1, 8)
	buildProfile := func(innerW, innerH int) []string {
		perMo := pickLang(ru, "/month", "/мес.")
		lines := []string{
			m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.career.profile"), innerW)),
			m.Theme.Value.Render(FitWidth(fmt.Sprintf("%s: %.0f  ·  %s: %.0f  ·  %s: %.0f",
				pickLang(ru, "Education", "Образование"), ch.Education,
				pickLang(ru, "Reputation", "Репутация"), ch.Reputation,
				pickLang(ru, "Credit", "Кредит"), ch.CreditScore), innerW)),
			m.Theme.Value.Render(FitWidth(fmt.Sprintf("%s: %s  ·  %s: %s (%s)",
				pickLang(ru, "Lifestyle", "Уровень жизни"), ch.LifestyleText,
				pickLang(ru, "Tax Country", "Налоги"), ch.TaxResidencyCountry, ch.ResidencyText), innerW)),
			m.Theme.Value.Render(FitWidth(fmt.Sprintf("%s: %s%s (%s %s + %s %s)",
				pickLang(ru, "Living Costs", "Расходы на жизнь"),
				sim.FormatHumanMoney(ch.MonthlyRentLocal+ch.MonthlyLivingLocal, ch.CashSymbol), perMo,
				pickLang(ru, "Rent", "Жильё"), sim.FormatHumanMoney(ch.MonthlyRentLocal, ch.CashSymbol),
				pickLang(ru, "Daily", "Быт"), sim.FormatHumanMoney(ch.MonthlyLivingLocal, ch.CashSymbol)), innerW)),
		}
		if ch.LegalStatus != "" && ch.LegalStatus != "clean" || ch.ComplianceRisk > 0 || ch.OffshoreBalanceUSD > 0 {
			legalLine := fmt.Sprintf("%s: %s (%.0f%%) · %s: %s",
				pickLang(ru, "Legal", "Право"), ch.LegalStatusText, ch.ComplianceRisk,
				pickLang(ru, "Offshore", "Офшор"), sim.FormatHumanMoney(ch.OffshoreBalanceUSD, "$"))
			lines = append(lines, m.Theme.Warning.Render(FitWidth(legalLine, innerW)))
		}
		if ch.EnrolledDegreeText != "" && ch.DegreeMonthsLeft > 0 {
			studyDetail := ch.EnrolledDegreeText
			if ch.EnrolledMajorText != "" {
				studyDetail += " · " + ch.EnrolledMajorText
				if ch.EnrolledMinorText != "" {
					studyDetail += " + " + ch.EnrolledMinorText
				}
			}
			lines = append(lines, m.Theme.Badge.Render(FitWidth(
				fmt.Sprintf("%s: %s (%s)", pickLang(ru, "Studying", "Учёба"), studyDetail, sim.FormatHumanDuration(ch.DegreeMonthsLeft, m.Lang)), innerW)))
		} else {
			degText := pickLang(ru, "None", "нет")
			if len(ch.DegreesText) > 0 {
				degText = strings.Join(ch.DegreesText, ", ")
			}
			lines = append(lines, m.Theme.Label.Render(FitWidth(
				fmt.Sprintf("%s: %s · %s: %s",
					pickLang(ru, "School", "Школа"), ch.SchoolStatusText,
					pickLang(ru, "Degrees", "Дипломы"), degText), innerW)))
		}
		if ch.Employed {
			badgeStr := ""
			if ch.RoleBadge != "" {
				badgeStr = " " + ch.RoleBadge
			}
			lines = append(lines, m.Theme.Positive.Render(FitWidth(
				fmt.Sprintf("%s%s (%s) · %s%s · %s", ch.RoleName, badgeStr, ch.RemoteTierText, ch.SalaryText, perMo, ch.TenureText), innerW)))
		} else {
			lines = append(lines, m.Theme.Warning.Render(FitWidth(m.tr("ui.career.unemployed"), innerW)))
		}
		if ch.SeveranceMonthsLeft > 0 {
			lines = append(lines, m.Theme.Badge.Render(FitWidth(
				fmt.Sprintf("%s: %s · %s%s", pickLang(ru, "Severance", "Пособие"),
					sim.FormatHumanDuration(ch.SeveranceMonthsLeft, m.Lang), ch.SeveranceMonthlyText, perMo), innerW)))
		}
		if ch.ActiveInterviewStage != "" {
			lines = append(lines, m.Theme.Warning.Render(FitWidth(
				fmt.Sprintf("%s: %s (%s)", pickLang(ru, "Interview", "Интервью"), ch.ActiveInterviewRole, ch.ActiveInterviewStage), innerW)))
		}
		if len(lines)+2 <= innerH {
			lines = append(lines, "", m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.career.items"), innerW)))
			if len(ch.OwnedItems) == 0 {
				lines = append(lines, m.Theme.Muted.Render(FitWidth(pickLang(ru, "No gear owned yet.", "Пока нет купленных вещей."), innerW)))
			} else {
				for _, it := range ch.OwnedItems {
					if len(lines) >= innerH {
						break
					}
					lines = append(lines, m.Theme.Value.Render(FitWidth("• "+it.Name+" ("+it.PriceText+")", innerW)))
				}
			}
		}
		if len(lines) > innerH {
			lines = lines[:innerH]
		}
		return lines
	}

	type jobHit struct {
		relY int
		idx  int // -1 indicates [H: Job Hunt] CTA
	}
	var jobHits []jobHit
	buildJobs := func(innerW, innerH int) []string {
		title := pickLang(ru, "Job Search Results ([H] Search New · Enter: Apply)", "Найденные вакансии ([H] Новый поиск · Enter — отклик)")
		lines := []string{m.Theme.PanelTitle.Render(FitWidth(title, innerW))}
		if len(ch.Careers) == 0 {
			ctaMsg := pickLang(ru,
				"You haven't searched for jobs yet — press [H: Job Hunt] to search open vacancies.",
				"Вы ещё не искали работу — нажмите [H: Поиск работы], чтобы найти актуальные вакансии.")
			lines = append(lines, "")
			for _, wl := range WrapText(ctaMsg, innerW) {
				if len(lines) >= innerH-2 {
					break
				}
				lines = append(lines, m.Theme.Muted.Render(FitWidth(wl, innerW)))
			}
			if len(lines)+2 <= innerH {
				lines = append(lines, "")
				jobHits = append(jobHits, jobHit{relY: len(lines), idx: -1})
				lines = append(lines, m.Theme.Badge.Render(FitWidth(m.Icons.Bullet+pickLang(ru, "[H: Start Job Hunt]", "[H: Начать поиск работы]"), innerW)))
			}
			return lines
		}
		visibleRows := maxInt(innerH-1, 1)
		startIdx := 0
		if m.CareerCursor >= visibleRows {
			startIdx = m.CareerCursor - visibleRows + 1
		}
		for i := startIdx; i < len(ch.Careers) && len(lines) < innerH; i++ {
			role := ch.Careers[i]
			prefix := "  "
			if i == m.CareerCursor {
				prefix = "> "
			}
			sal := role.EstSalaryText
			if sal == "" {
				sal = fmt.Sprintf("%.1fx", role.WageMult)
			}
			gradeTag := ""
			if role.GradeBadge != "" {
				gradeTag = role.GradeBadge + " "
			}
			degTag := ""
			if role.RequiredDegreeText != "" {
				degTag = fmt.Sprintf(" · %s: %s", pickLang(ru, "Deg", "Диплом"), role.RequiredDegreeText)
			}
			lockTag := ""
			blocked := role.MobilityBlocked || role.DegreeBlocked || role.MajorBlocked || role.LicenseBlocked
			if role.MobilityBlocked {
				lockTag = pickLang(ru, " [Unavailable]", " [Недоступно]")
			} else if role.GateReason != "" {
				lockTag = " [" + role.GateReason + "]"
			}
			line := fmt.Sprintf("%s%s%s%s%s · %s · %s · %s %.0f+ · %s",
				prefix, gradeTag, role.Name, lockTag, degTag, sal, role.RemoteText,
				pickLang(ru, "Edu", "Обр."), role.MinEducation, role.WorkloadText)
			line = FitWidth(line, innerW)
			if !blocked {
				jobHits = append(jobHits, jobHit{relY: len(lines), idx: i})
			}
			if blocked {
				lines = append(lines, m.Theme.Locked.Render(line))
			} else if i == m.CareerCursor {
				lines = append(lines, m.Theme.Selected.Render(line))
			} else {
				lines = append(lines, m.Theme.Value.Render(line))
			}
		}
		return lines
	}

	if compact {
		topH := maxInt(panelH*46/100, 5)
		botH := maxInt(panelH-topH, 6)
		innerW := maxInt(width-4, 20)
		pLines := buildProfile(innerW, maxInt(topH-2, 3))
		jLines := buildJobs(innerW, maxInt(botH-2, 4))
		for _, jh := range jobHits {
			idx := jh.idx
			y := topY + 1 + topH + 1 + jh.relY
			m.addHit(2, y, width-3, y, func(mod *Model) tea.Cmd {
				if idx < 0 {
					_, cmd := mod.handleJobsKey("h")
					return cmd
				}
				mod.CareerCursor = idx
				_, cmd := mod.handleJobsKey("enter")
				return cmd
			})
		}
		topBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(topH-2, 3)).Render(strings.Join(pLines, "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(botH-2, 4)).Render(strings.Join(jLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 43 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	pLines := buildProfile(leftW-4, innerH)
	jLines := buildJobs(rightW-4, innerH)
	for _, jh := range jobHits {
		idx := jh.idx
		y := topY + 2 + jh.relY
		m.addHit(leftW+3, y, width-3, y, func(mod *Model) tea.Cmd {
			if idx < 0 {
				_, cmd := mod.handleJobsKey("h")
				return cmd
			}
			mod.CareerCursor = idx
			_, cmd := mod.handleJobsKey("enter")
			return cmd
		})
	}
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(pLines, "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(jLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

// RenderWorldTab renders World Economies, Active Cities, Global 1,116-City Search, and Sandbox-Only Timelines.
func (m *Model) RenderWorldTab(world sim.WorldView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	const topY = 4

	searchBtn := pickLang(ru, "[G: Search 1,116 Cities]", "[G: Поиск 1 116 городов]")
	moveBtn := pickLang(ru, "[R: Move to Selected]", "[R: Переехать]")
	forkBtn := pickLang(ru, "[K: Fork Timeline]", "[K: Новая ветка]")
	diffBtn := pickLang(ru, "[D: Compare]", "[D: Сравнить]")
	m.CityCursor = clampInt(m.CityCursor, 0, maxInt(len(world.Cities)-1, 0))
	canRelocateSelected := m.CityCursor < len(world.Cities) && !world.Cities[m.CityCursor].IsCurrent
	moveStyle := m.Theme.Positive
	if !canRelocateSelected {
		moveStyle = m.Theme.Locked
	}
	var bar string
	if m.IsSandboxMode() {
		bar = m.Theme.Badge.Render(searchBtn) + "  " + moveStyle.Render(moveBtn) + "  " + m.Theme.Badge.Render(forkBtn) + "  " + m.Theme.Muted.Render(diffBtn)
	} else {
		bar = m.Theme.Badge.Render(searchBtn) + "  " + moveStyle.Render(moveBtn)
	}
	hint := ClampLine(bar, width)

	ax := 0
	sw := ansi.StringWidth(searchBtn)
	m.addHit(ax, topY, ax+sw-1, topY, func(mod *Model) tea.Cmd { mod.Playing = false; mod.OpenGlobalSearch(); return nil })
	ax += sw + 2
	mw := ansi.StringWidth(moveBtn)
	if canRelocateSelected {
		m.addHit(ax, topY, ax+mw-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleWorldKey("r"); return cmd })
	}
	if m.IsSandboxMode() {
		ax += mw + 2
		fw := ansi.StringWidth(forkBtn)
		m.addHit(ax, topY, ax+fw-1, topY, func(mod *Model) tea.Cmd { mod.ForkTimeline(); return nil })
		ax += fw + 2
		dw := ansi.StringWidth(diffBtn)
		m.addHit(ax, topY, ax+dw-1, topY, func(mod *Model) tea.Cmd { mod.OpenTimelineDiff(); return nil })
	}

	panelH := maxInt(bodyHeight-1, 8)
	buildMacro := func(innerW, innerH int) []string {
		lines := []string{m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.world.macro"), innerW))}
		hdr := pickLang(ru, "Country       Growth  Infl.   Rate  Government", "Страна         Рост   Инфл. Ставка  Политика")
		lines = append(lines, m.Theme.Muted.Render(FitWidth(hdr, innerW)))
		macroLimit := innerH - 7
		if compact {
			macroLimit = innerH
		}
		for _, c := range world.Countries {
			if len(lines) >= macroLimit {
				break
			}
			cName := FitWidth(c.Name, 13)
			row := fmt.Sprintf("%s %+5.1f%% %5.1f%% %5.1f%%  %s",
				cName, c.GDPGrowth*100, c.Inflation*100, c.PolicyRate*100, c.CoalitionText)
			lines = append(lines, m.Theme.Value.Render(FitWidth(row, innerW)))
		}
		waves, _ := m.Engine.QueryTechWaves(m.Lang)
		if len(waves) > 0 && len(lines)+3 <= innerH {
			lines = append(lines, "", m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.world.techwaves"), innerW)))
			shown := 0
			for _, tw := range waves {
				if tw.Phase == "dormant" || shown >= 2 || len(lines)+3 >= innerH {
					continue
				}
				wLine := fmt.Sprintf("• %s — %s (%.0f%%)", tw.Name, tw.PhaseText, tw.Maturity*100)
				lines = append(lines, m.Theme.Positive.Render(FitWidth(wLine, innerW)))
				shown++
			}
		}
		if len(lines)+2 <= innerH {
			lines = append(lines, "", m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.world.timelines"), innerW)))
			if !m.IsSandboxMode() {
				lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.sandbox_only"), innerW)))
			} else {
				for _, tl := range m.Timelines {
					if len(lines) >= innerH {
						break
					}
					mark := "  "
					style := m.Theme.Muted
					if tl.ID == m.ActiveTimelineID {
						mark = "● "
						if m.Theme.ASCII {
							mark = "* "
						}
						style = m.Theme.Badge
					}
					parent := pickLang(ru, "main branch", "основная ветка")
					if tl.ParentID != "" {
						parent = fmt.Sprintf("%s %s", pickLang(ru, "branched at month", "ответвление на мес."), fmt.Sprintf("%d", tl.ForkTick))
					}
					lines = append(lines, style.Render(FitWidth(fmt.Sprintf("%s%s (%s)", mark, tl.Name, parent), innerW)))
				}
			}
		}
		return lines
	}

	type cityHit struct {
		relY int
		idx  int
	}
	var cHits []cityHit
	buildCities := func(innerW, innerH int) []string {
		sum := m.Engine.QuerySimLODSummary()
		cityTitle := m.tr("ui.world.cities")
		if sum.TotalCities > 0 {
			cityTitle = fmt.Sprintf("%s (%d/%d %s)", cityTitle, sum.ActiveCountries, sum.TotalCountries, pickLang(ru, "countries", "стран"))
		}
		lines := []string{m.Theme.PanelTitle.Render(FitWidth(cityTitle, innerW))}
		perMo := pickLang(ru, "/mo", "/мес.")
		for i, ci := range world.Cities {
			if len(lines) >= innerH {
				break
			}
			prefix := "  "
			if i == m.CityCursor {
				prefix = "> "
			}
			here := ""
			if ci.IsCurrent {
				here = pickLang(ru, " [HOME]", " [ДОМ]")
			}
			line := fmt.Sprintf("%s%s · %s %s%s · %s: %s%s",
				prefix, ci.Name,
				pickLang(ru, "Wage", "ЗП"), sim.FormatHumanMoney(ci.MedianWage, ci.Symbol), perMo,
				pickLang(ru, "Cost", "Цены"), costOfLivingWord(ci.COLMult, ru), here)
			line = FitWidth(line, innerW)
			cHits = append(cHits, cityHit{relY: len(lines), idx: i})
			if i == m.CityCursor {
				lines = append(lines, m.Theme.Selected.Render(line))
			} else {
				lines = append(lines, m.Theme.Value.Render(line))
			}
		}
		if len(lines)+3 <= innerH {
			lines = append(lines, "", m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.life.world_news"), innerW)))
			if len(world.WorldChronicle) == 0 {
				lines = append(lines, m.Theme.Muted.Render(FitWidth(pickLang(ru, "No major world headlines yet.", "Крупных мировых новостей пока нет."), innerW)))
			} else {
				for _, wn := range world.WorldChronicle {
					if len(lines) >= innerH {
						break
					}
					dateShort := wn.Date
					if idx := strings.Index(dateShort, " "); idx > 0 {
						dateShort = dateShort[:idx]
					}
					lines = append(lines, m.Theme.Muted.Render(FitWidth("• "+dateShort+" · "+wn.Text, innerW)))
				}
			}
		}
		return lines
	}

	if compact {
		topH := maxInt(panelH*52/100, 5)
		botH := maxInt(panelH-topH, 5)
		innerW := maxInt(width-4, 20)
		mLines := buildMacro(innerW, maxInt(topH-2, 3))
		cLines := buildCities(innerW, maxInt(botH-2, 3))
		for _, ch := range cHits {
			idx := ch.idx
			y := topY + 1 + topH + 1 + ch.relY
			m.addHit(2, y, width-3, y, func(mod *Model) tea.Cmd { mod.CityCursor = idx; return nil })
		}
		topBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(topH-2, 3)).Render(strings.Join(mLines, "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(botH-2, 3)).Render(strings.Join(cLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 54 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	mLines := buildMacro(leftW-4, innerH)
	cLines := buildCities(rightW-4, innerH)
	for _, ch := range cHits {
		idx := ch.idx
		y := topY + 2 + ch.relY
		m.addHit(leftW+3, y, width-3, y, func(mod *Model) tea.Cmd {
			mod.CityCursor = idx
			return nil
		})
	}
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(mLines, "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(cLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}
