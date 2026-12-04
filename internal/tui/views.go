package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/kernel"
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
			priceStr := m.formatMoney(eq.Price, eq.Currency)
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
			held := m.formatMoney(b.OwnedPrincipal, b.Currency)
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
					line := fmt.Sprintf("%s: %s%s", d.Kind, m.formatMoney(d.MonthlyAmt, d.Currency), perMo)
					if d.Arrears > 0 {
						line += fmt.Sprintf(" (%s %s)", pickLang(ru, "past due", "просрочка"), m.formatMoney(d.Arrears, d.Currency))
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

// RenderCareerTab renders the clean full-width Career, Education, Resume, Research/IP, and Owned Gear view
// (RTM #44: permanent "Job Search Results" box removed; active vacancies browse on-demand via [B]/[H] Job Search Modal).
func (m *Model) RenderCareerTab(ch sim.CharacterView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	const topY = 4
	hud := m.Engine.QueryHUD(m.Lang, m.ActiveTimelineID)

	canEnroll := ch.EnrolledDegree == ""
	canRetire := ch.AgeYears >= 55

	var jobsBtn, degBtn, lifeBtn, resignBtn, retBtn string
	sep := "  "
	if compact {
		sep = " "
		jobsBtn = pickLang(ru, "[H: Jobs]", "[H: Вакансии]")
		if len(ch.Careers) > 0 {
			jobsBtn = fmt.Sprintf(pickLang(ru, "[H: Jobs (%d)]", "[H: Вакансии (%d)]"), len(ch.Careers))
		}
		degBtn = pickLang(ru, "[U: Study]", "[U: Вуз]")
		if ch.EnrolledDegree != "" {
			degBtn = pickLang(ru, "[U: Study*]", "[U: Учёба]")
		}
		lifeBtn = pickLang(ru, "[S: Life]", "[S: Быт]")
		if ch.Employed {
			resignBtn = pickLang(ru, "[R: Quit]", "[R: Уйти]")
		}
		if canRetire {
			retBtn = pickLang(ru, "[X: Ret]", "[X: Пенсия]")
		}
	} else {
		jobsBtn = pickLang(ru, "[H: Browse Jobs / Hunt]", "[H: Поиск работы и вакансии]")
		if len(ch.Careers) > 0 {
			jobsBtn = fmt.Sprintf(pickLang(ru, "[H: Browse Jobs (%d)]", "[H: Вакансии (%d)]"), len(ch.Careers))
		}
		degBtn = pickLang(ru, "[U: Study Degree]", "[U: Диплом/Вуз]")
		if ch.EnrolledDegree != "" {
			degBtn = pickLang(ru, "[U: Studying]", "[U: Идёт учёба]")
		}
		lifeBtn = pickLang(ru, "[S: Lifestyle]", "[S: Уровень жизни]")
		if ch.Employed {
			resignBtn = pickLang(ru, "[R: Resign]", "[R: Уволиться]")
		}
		if canRetire {
			retBtn = pickLang(ru, "[X: Retire]", "[X: Пенсия]")
		} else if !ch.Employed {
			retBtn = pickLang(ru, "[X: Retire 55+]", "[X: Пенсия 55+]")
		}
	}

	jobsStyle := m.Theme.Positive
	if ch.NotSeekingJob {
		jobsStyle = m.Theme.Muted
	}
	degStyle := m.Theme.Badge
	if !canEnroll {
		degStyle = m.Theme.Locked
	}
	retStyle := m.Theme.Locked
	if canRetire {
		retStyle = m.Theme.Warning
	}

	type actionBtn struct {
		text    string
		key     string
		style   lipgloss.Style
		enabled bool
	}
	btns := []actionBtn{
		{jobsBtn, "h", jobsStyle, true},
		{degBtn, "u", degStyle, canEnroll},
		{lifeBtn, "s", m.Theme.Badge, true},
	}
	if resignBtn != "" {
		btns = append(btns, actionBtn{resignBtn, "r", m.Theme.Warning, true})
	}
	if retBtn != "" {
		btns = append(btns, actionBtn{retBtn, "x", retStyle, canRetire})
	}
	sepW := ansi.StringWidth(sep)
	renderedBtns := make([]string, 0, len(btns))
	ax := 0
	for _, b := range btns {
		renderedBtns = append(renderedBtns, b.style.Render(b.text))
		bw := ansi.StringWidth(b.text)
		if b.enabled && ax < width {
			k := b.key
			m.addHit(ax, topY, minInt(ax+bw-1, width-1), topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleJobsKey(k); return cmd })
		}
		ax += bw + sepW
	}
	hint := ClampLine(strings.Join(renderedBtns, sep), width)

	panelH := maxInt(bodyHeight-1, 8)
	perMo := pickLang(ru, "/month", "/мес.")
	buildProfile := func(innerW, innerH int) []string {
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
				m.formatMoney(ch.MonthlyRentLocal+ch.MonthlyLivingLocal, hud.CashCurrency), perMo,
				pickLang(ru, "Rent", "Жильё"), m.formatMoney(ch.MonthlyRentLocal, hud.CashCurrency),
				pickLang(ru, "Daily", "Быт"), m.formatMoney(ch.MonthlyLivingLocal, hud.CashCurrency)), innerW)),
		}
		if ch.LegalStatus != "" && ch.LegalStatus != "clean" || ch.ComplianceRisk > 0 || ch.OffshoreBalanceUSD > 0 {
			legalLine := fmt.Sprintf("%s: %s (%.0f%%) · %s: %s",
				pickLang(ru, "Legal", "Право"), ch.LegalStatusText, ch.ComplianceRisk,
				pickLang(ru, "Offshore", "Офшор"), m.formatMoney(ch.OffshoreBalanceUSD, kernel.ReserveCurrency))
			lines = append(lines, m.Theme.Warning.Render(FitWidth(legalLine, innerW)))
		}
		if ch.EnrolledDegreeText != "" && ch.DegreeMonthsLeft > 0 {
			lines = append(lines, m.Theme.Badge.Render(FitWidth(
				fmt.Sprintf("%s: %s (%s)", pickLang(ru, "Studying", "Учёба"), enrolledStudyLabel(ch), sim.FormatHumanDuration(ch.DegreeMonthsLeft, m.Lang)), innerW)))
		} else {
			degText := pickLang(ru, "None", "нет")
			if len(ch.DegreesText) > 0 {
				degText = strings.Join(ch.DegreesText, ", ")
			}
			grantNote := ""
			if ch.HasScholarshipVoucher {
				grantNote = pickLang(ru, " · [Grant -100% -> U]", " · [Грант -100% -> U]")
			}
			lines = append(lines, m.Theme.Label.Render(FitWidth(
				fmt.Sprintf("%s: %s · %s: %s%s",
					pickLang(ru, "School", "Школа"), ch.SchoolStatusText,
					pickLang(ru, "Degrees", "Дипломы"), degText, grantNote), innerW)))
		}
		if ch.Employed {
			badgeStr := ""
			if ch.RoleBadge != "" {
				badgeStr = " " + ch.RoleBadge
			}
			lines = append(lines, m.Theme.Positive.Render(FitWidth(
				fmt.Sprintf("%s%s (%s) · %s%s · %s", ch.RoleName, badgeStr, ch.RemoteTierText, ch.SalaryText, perMo, ch.TenureText), innerW)))
		} else if ch.OwnedBusinessCount > 0 {
			ownerTxt := m.Engine.RenderTextRef(m.Lang, kernel.NewTextRef("modern.career.business_owner", map[string]kernel.ParamValue{
				"Count": kernel.IntParam(int64(ch.OwnedBusinessCount)),
			}))
			lines = append(lines, m.Theme.Positive.Render(FitWidth(ownerTxt, innerW)))
		} else if ch.NotSeekingJob {
			lines = append(lines, m.Theme.Muted.Render(FitWidth(m.Engine.RenderTextRef(m.Lang, kernel.NewTextRef("modern.career.not_seeking", nil)), innerW)))
		} else {
			lines = append(lines, m.Theme.Warning.Render(FitWidth(m.tr("ui.career.unemployed"), innerW)))
		}
		if ch.PublicationsCount > 0 || ch.PatentsCount > 0 {
			ipLine := fmt.Sprintf(pickLang(ru,
				"Research: %d papers · %d patents",
				"Наука: %d публ. · %d пат."),
				ch.PublicationsCount, ch.PatentsCount)
			if ch.MonthlyRoyaltyText != "" {
				ipLine += fmt.Sprintf(" · %s%s %s", ch.MonthlyRoyaltyText, perMo, pickLang(ru, "IP", "роялти"))
			}
			lines = append(lines, m.Theme.Badge.Render(FitWidth(ipLine, innerW)))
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
		if len(lines) > innerH {
			lines = lines[:innerH]
		}
		return lines
	}

	ctaRelY := -1
	buildResumeAndGear := func(innerW, innerH int) []string {
		lines := []string{m.Theme.PanelTitle.Render(FitWidth(pickLang(ru, "Resume & Career History", "Опыт работы и резюме"), innerW))}
		if len(ch.Resume) == 0 {
			lines = append(lines, m.Theme.Muted.Render(FitWidth(
				pickLang(ru, "No recorded career history yet.", "Опыт работы пока не накоплен."), innerW)))
		} else {
			maxRes := maxInt(innerH/2-1, 3)
			for i, r := range ch.Resume {
				if i >= maxRes || len(lines) >= innerH-4 {
					break
				}
				staleNote := ""
				if r.IsStale {
					staleNote = fmt.Sprintf(pickLang(ru, " (gap %s)", " (пауза %s)"), sim.FormatHumanDuration(r.GapMonths, m.Lang))
				}
				grade := ""
				if r.PeakGradeText != "" {
					grade = " [" + r.PeakGradeText + "]"
				}
				lines = append(lines, m.Theme.Value.Render(FitWidth(
					fmt.Sprintf("• %s%s — %s (%s)%s", r.TrackText, grade, r.PeakRoleName, r.DurationText, staleNote), innerW)))
			}
		}

		// Clean on-demand Job Search status line & clickable CTA opening the dedicated Job Search Modal.
		if len(lines)+2 <= innerH {
			lines = append(lines, "")
			statusTxt := pickLang(ru, "Job Search: Off", "Поиск работы: Выкл.")
			if ch.JobSearchActive {
				statusTxt = fmt.Sprintf(pickLang(ru, "Job Search: ON (%d open)", "Поиск работы: ВКЛ (%d вак.)"), len(ch.Careers))
			} else if ch.NotSeekingJob {
				statusTxt = pickLang(ru, "Job Search: Not Looking", "Поиск работы: Не ищу")
			}
			ctaBtn := pickLang(ru, "[H: Open Job Search]", "[H: Открыть вакансии]")
			ctaRelY = len(lines)
			lines = append(lines, FitWidth(joinLeftRight(m.Theme.Label.Render(statusTxt), m.Theme.Positive.Render(ctaBtn), innerW), innerW))
		}

		// Owned Gear & Credentials summary.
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

	if compact {
		topH := maxInt(panelH*56/100, 7)
		botH := maxInt(panelH-topH, 6)
		innerW := maxInt(width-4, 20)
		pLines := buildProfile(innerW, maxInt(topH-2, 4))
		rLines := buildResumeAndGear(innerW, maxInt(botH-2, 4))
		if ctaRelY >= 0 {
			y := topY + 1 + topH + 1 + ctaRelY
			m.addHit(2, y, width-3, y, func(mod *Model) tea.Cmd {
				_, cmd := mod.handleJobsKey("h")
				return cmd
			})
		}
		topBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(topH-2, 4)).Render(strings.Join(pLines, "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(botH-2, 4)).Render(strings.Join(rLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 54 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	pLines := buildProfile(leftW-4, innerH)
	rLines := buildResumeAndGear(rightW-4, innerH)
	if ctaRelY >= 0 {
		y := topY + 2 + ctaRelY
		m.addHit(leftW+3, y, width-3, y, func(mod *Model) tea.Cmd {
			_, cmd := mod.handleJobsKey("h")
			return cmd
		})
	}
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(pLines, "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(rLines, "\n"))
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
			distPart := ""
			if ci.DistanceText != "" {
				distPart = " · " + ci.DistanceText
			}
			line := fmt.Sprintf("%s%s · %s %s%s · %s: %s%s%s",
				prefix, ci.Name,
				pickLang(ru, "Wage", "ЗП"), m.formatMoney(ci.MedianWage, ci.Currency), perMo,
				pickLang(ru, "Cost", "Цены"), costOfLivingWord(ci.COLMult, ru), distPart, here)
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
