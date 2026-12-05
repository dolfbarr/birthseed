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
		content = m.RenderMarketsTab(m.Engine.QueryMarkets(m.Lang, 0, 36), width, subBodyH, compact)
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
	buildEquities := func(innerW, innerH int) ([]string, []clickRegion, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.markets.equities"), innerW, m.Theme.ASCII))
		bodyH := maxInt(innerH-1, 1)
		if len(mkts.Equities) > 0 {
			m.MarketCursor = clampInt(m.MarketCursor, 0, len(mkts.Equities)-1)
		} else {
			m.MarketCursor = 0
		}

		renderEqTable := func(w int) ([]string, []PaneHit) {
			sparkW := 10
			if w < 58 {
				sparkW = 8
			}
			headers := []string{
				pickLang(ru, "Ticker", "Индекс"),
				pickLang(ru, "Price", "Цена"),
				pickLang(ru, "Trend", "Тренд"),
				pickLang(ru, "Δ", "Изм."),
				pickLang(ru, "Qty", "Шт."),
			}
			rows := make([][]string, len(mkts.Equities))
			for i, eq := range mkts.Equities {
				prefix := "  "
				if i == m.MarketCursor {
					prefix = "> "
				}
				spark := RenderSparkline(eq.History, sparkW, m.Theme.ASCII)
				deltaStr := strings.TrimSpace(FormatDeltaPct(eq.DeltaPct))
				priceStr := m.formatMoney(eq.Price, eq.Currency)
				ownStr := "-"
				if eq.OwnedMillis > 0 {
					if eq.OwnedMillis%1000 == 0 {
						ownStr = fmt.Sprintf("%d", eq.OwnedMillis/1000)
					} else {
						ownStr = fmt.Sprintf("%.1f", float64(eq.OwnedMillis)/1000.0)
					}
				}
				nameCap := maxInt(w-26-sparkW, 12)
				nameCol := TruncateTail(prefix+eq.Name, nameCap, m.Theme.ASCII)
				rows[i] = []string{nameCol, priceStr, spark, deltaStr, ownStr}
			}
			tbl := NewBorderlessTable(headers, rows, w, m.Theme, map[int]bool{1: true, 3: true, 4: true}, func(row, col int) lipgloss.Style {
				if row == m.MarketCursor {
					return m.Theme.Selected
				}
				if col == 3 && row >= 0 && row < len(mkts.Equities) {
					if mkts.Equities[row].DeltaPct > 0.05 {
						return m.Theme.Positive
					}
					if mkts.Equities[row].DeltaPct < -0.05 {
						return m.Theme.Negative
					}
				}
				if row >= 0 && row < len(mkts.Equities) && mkts.Equities[row].DeltaPct > 0.05 {
					return m.Theme.Value
				}
				return m.Theme.Muted
			})
			tLines := strings.Split(tbl, "\n")
			var hits []PaneHit
			if w >= 32 {
				for i := range mkts.Equities {
					lineIdx := 2 + i
					if lineIdx < len(tLines) {
						idxCopy := i
						hits = append(hits, PaneHit{
							LineIdx: lineIdx, X1: 0, X2: w - 1,
							Target: func(mod *Model) tea.Cmd { mod.MarketCursor = idxCopy; return nil },
						})
					}
				}
			}
			return tLines, hits
		}

		eqLines, eqHits := renderEqTable(innerW)
		if len(eqLines) > bodyH && innerW >= 8 {
			eqLines, eqHits = renderEqTable(innerW - 1)
		}
		reqOff := m.paneOffset("markets_equities")
		targetLine := 2 + m.MarketCursor
		if innerW >= 32 && len(mkts.Equities) > 0 && bodyH > 2 {
			if targetLine < reqOff {
				reqOff = targetLine
			} else if targetLine >= reqOff+bodyH {
				reqOff = targetLine - bodyH + 1
			}
		}
		rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "markets_equities",
			Width:    innerW,
			Height:   bodyH,
			Lines:    eqLines,
			Hits:     eqHits,
			Offset:   reqOff,
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("markets_equities", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), relHits, maxOff
	}

	buildBonds := func(innerW, innerH int) ([]string, []clickRegion, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.markets.bonds"), innerW, m.Theme.ASCII))
		bodyH := maxInt(innerH-1, 1)
		if len(mkts.Bonds) > 0 {
			m.BondCursor = clampInt(m.BondCursor, 0, len(mkts.Bonds)-1)
		} else {
			m.BondCursor = 0
		}
		buildBody := func(w int) ([]string, []PaneHit) {
			var b []string
			var hits []PaneHit
			if len(mkts.Bonds) > 0 {
				headers := []string{
					pickLang(ru, "Country", "Страна"),
					pickLang(ru, "Rate", "Ставка"),
					pickLang(ru, "Held", "Объём"),
				}
				rows := make([][]string, len(mkts.Bonds))
				for i, bd := range mkts.Bonds {
					mark := "  "
					if i == m.BondCursor {
						mark = "> "
					}
					rows[i] = []string{
						TruncateTail(mark+bd.CountryName, maxInt(w-18, 10), m.Theme.ASCII),
						fmt.Sprintf("%.1f%%", bd.PolicyRate*100.0),
						m.formatMoney(bd.OwnedPrincipal, bd.Currency),
					}
				}
				tbl := NewBorderlessTable(headers, rows, w, m.Theme, map[int]bool{1: true, 2: true}, func(row, _ int) lipgloss.Style {
					if row == m.BondCursor {
						return m.Theme.Selected
					}
					return m.Theme.Value
				})
				tLines := strings.Split(tbl, "\n")
				baseIdx := len(b)
				b = append(b, tLines...)
				if w >= 32 {
					for i := range mkts.Bonds {
						lineIdx := baseIdx + 2 + i
						if lineIdx < len(b) {
							idxCopy := i
							hits = append(hits, PaneHit{
								LineIdx: lineIdx, X1: 0, X2: w - 1,
								Target: func(mod *Model) tea.Cmd { mod.BondCursor = idxCopy; return nil },
							})
						}
					}
				}
			}

			b = append(b, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("hud.debt"), w, m.Theme.ASCII)))
			if len(mkts.Debts) == 0 {
				b = append(b, WrapStyledLines(pickLang(ru, "No active debts.", "Нет активных долгов."), w, m.Theme.Muted)...)
			} else {
				perMo := pickLang(ru, "/month", "/мес.")
				for _, d := range mkts.Debts {
					line := m.formatMoney(d.MonthlyAmt, d.Currency) + perMo
					if d.Arrears > 0 {
						line += fmt.Sprintf(" (%s %s)", pickLang(ru, "past due", "просрочка"), m.formatMoney(d.Arrears, d.Currency))
					}
					b = append(b, RenderWrappedKV(d.Kind, line, w, m.Theme.Label, m.Theme.Warning)...)
				}
			}
			return b, hits
		}

		body, hits := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body, hits = buildBody(innerW - 1)
		}
		rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "markets_bonds",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Hits:     hits,
			Offset:   m.paneOffset("markets_bonds"),
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("markets_bonds", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), relHits, maxOff
	}

	if compact {
		topH := maxInt(panelH*62/100, 6)
		botH := maxInt(panelH-topH, 5)
		innerW := maxInt(width-4, 20)
		eqH := maxInt(topH-2, 4)
		bH := maxInt(botH-2, 3)
		eqLines, eqRelHits, eqMaxOff := buildEquities(innerW, eqH)
		bLines, bRelHits, bMaxOff := buildBonds(innerW, bH)
		m.registerPaneHits(2, topY+3, eqRelHits)
		m.registerPaneRect("markets_equities", 2, topY+3, width-3, topY+1+eqH, eqMaxOff)
		bOriginY := topY + 1 + topH + 2
		m.registerPaneHits(2, bOriginY, bRelHits)
		m.registerPaneRect("markets_bonds", 2, bOriginY, width-3, topY+1+topH+bH, bMaxOff)
		topBox := m.Theme.PanelBox.Width(width - 2).Height(eqH).Render(strings.Join(eqLines, "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(bH).Render(strings.Join(bLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 62 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	eqLines, eqRelHits, eqMaxOff := buildEquities(leftW-4, innerH)
	bLines, bRelHits, bMaxOff := buildBonds(rightW-4, innerH)
	m.registerPaneHits(2, topY+3, eqRelHits)
	m.registerPaneRect("markets_equities", 2, topY+3, leftW-3, topY+1+innerH, eqMaxOff)
	m.registerPaneHits(leftW+3, topY+3, bRelHits)
	m.registerPaneRect("markets_bonds", leftW+3, topY+3, width-3, topY+1+innerH, bMaxOff)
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
	buildProfile := func(innerW, innerH int) ([]string, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.career.profile"), innerW, m.Theme.ASCII))
		bodyH := maxInt(innerH-1, 1)
		buildBody := func(w int) []string {
			var b []string
			grid := []KVItem{
				{Label: pickLang(ru, "Education", "Образование"), Value: fmt.Sprintf("%.0f/100", ch.Education)},
				{Label: pickLang(ru, "Reputation", "Репутация"), Value: fmt.Sprintf("%.0f", ch.Reputation)},
				{Label: pickLang(ru, "Credit", "Кредит"), Value: fmt.Sprintf("%.0f", ch.CreditScore)},
				{Label: pickLang(ru, "Lifestyle", "Уровень жизни"), Value: ch.LifestyleText},
			}
			b = append(b, RenderKVGrid2Col(grid, w, m.Theme.Label, m.Theme.Value)...)
			b = append(b, RenderWrappedKV(
				pickLang(ru, "Tax Country", "Налоги"),
				fmt.Sprintf("%s (%s)", ch.TaxResidencyCountry, ch.ResidencyText),
				w, m.Theme.Label, m.Theme.Value)...)
			b = append(b, RenderWrappedKV(
				pickLang(ru, "Living Costs", "Расходы на жизнь"),
				fmt.Sprintf("%s%s (%s %s + %s %s)",
					m.formatMoney(ch.MonthlyRentLocal+ch.MonthlyLivingLocal, hud.CashCurrency), perMo,
					pickLang(ru, "Rent", "Жильё"), m.formatMoney(ch.MonthlyRentLocal, hud.CashCurrency),
					pickLang(ru, "Daily", "Быт"), m.formatMoney(ch.MonthlyLivingLocal, hud.CashCurrency)),
				w, m.Theme.Label, m.Theme.Value)...)

			if ch.LegalStatus != "" && ch.LegalStatus != "clean" || ch.ComplianceRisk > 0 || ch.OffshoreBalanceUSD > 0 {
				legalVal := fmt.Sprintf("%s (%.0f%%) · %s: %s",
					ch.LegalStatusText, ch.ComplianceRisk,
					pickLang(ru, "Offshore", "Офшор"), m.formatMoney(ch.OffshoreBalanceUSD, kernel.ReserveCurrency))
				b = append(b, RenderWrappedKV(pickLang(ru, "Legal", "Право"), legalVal, w, m.Theme.Label, m.Theme.Warning)...)
			}
			if ch.EnrolledDegreeText != "" && ch.DegreeMonthsLeft > 0 {
				b = append(b, RenderWrappedKV(
					pickLang(ru, "Studying", "Учёба"),
					fmt.Sprintf("%s (%s)", enrolledStudyLabel(ch), sim.FormatHumanDuration(ch.DegreeMonthsLeft, m.Lang)),
					w, m.Theme.Label, m.Theme.Badge)...)
			} else {
				degText := pickLang(ru, "None", "нет")
				if len(ch.DegreesText) > 0 {
					degText = strings.Join(ch.DegreesText, ", ")
				}
				grantNote := ""
				if ch.HasScholarshipVoucher {
					grantNote = pickLang(ru, " [Grant -100% -> U]", " [Грант -100% -> U]")
				}
				b = append(b, RenderWrappedKV(pickLang(ru, "School", "Школа"), ch.SchoolStatusText, w, m.Theme.Label, m.Theme.Value)...)
				b = append(b, RenderWrappedKV(pickLang(ru, "Degrees", "Дипломы"), degText+grantNote, w, m.Theme.Label, m.Theme.Badge)...)
			}

			b = append(b, "")
			if ch.Employed {
				badgeStr := ""
				if ch.RoleBadge != "" {
					badgeStr = " " + ch.RoleBadge
				}
				b = append(b, RenderRailCard(
					ch.RoleName+badgeStr,
					[]string{fmt.Sprintf("%s%s · %s · %s", ch.SalaryText, perMo, ch.RemoteTierText, ch.TenureText)},
					w, m.Theme.RailPositive, m.Theme.Positive, m.Theme.ASCII,
				)...)
			} else if ch.OwnedBusinessCount > 0 {
				ownerTxt := m.Engine.RenderTextRef(m.Lang, kernel.NewTextRef("modern.career.business_owner", map[string]kernel.ParamValue{
					"Count": kernel.IntParam(int64(ch.OwnedBusinessCount)),
				}))
				b = append(b, RenderRailCard(ownerTxt, nil, w, m.Theme.RailPositive, m.Theme.Positive, m.Theme.ASCII)...)
			} else if ch.NotSeekingJob {
				notSeekTxt := m.Engine.RenderTextRef(m.Lang, kernel.NewTextRef("modern.career.not_seeking", nil))
				b = append(b, RenderRailCard(notSeekTxt, nil, w, m.Theme.ScrollRail, m.Theme.Muted, m.Theme.ASCII)...)
			} else {
				b = append(b, RenderRailCard(m.tr("ui.career.unemployed"), nil, w, m.Theme.RailWarning, m.Theme.Warning, m.Theme.ASCII)...)
			}

			if ch.PublicationsCount > 0 || ch.PatentsCount > 0 {
				ipVal := fmt.Sprintf(pickLang(ru, "%d papers · %d patents", "%d публ. · %d пат."), ch.PublicationsCount, ch.PatentsCount)
				if ch.MonthlyRoyaltyText != "" {
					ipVal += fmt.Sprintf(" · %s%s %s", ch.MonthlyRoyaltyText, perMo, pickLang(ru, "IP", "роялти"))
				}
				b = append(b, RenderWrappedKV(pickLang(ru, "Research", "Наука"), ipVal, w, m.Theme.Label, m.Theme.Badge)...)
			}
			if ch.SeveranceMonthsLeft > 0 {
				b = append(b, RenderWrappedKV(
					pickLang(ru, "Severance", "Пособие"),
					fmt.Sprintf("%s · %s%s", sim.FormatHumanDuration(ch.SeveranceMonthsLeft, m.Lang), ch.SeveranceMonthlyText, perMo),
					w, m.Theme.Label, m.Theme.Badge)...)
			}
			if ch.ActiveInterviewStage != "" {
				b = append(b, RenderWrappedKV(
					pickLang(ru, "Interview", "Интервью"),
					fmt.Sprintf("%s (%s)", ch.ActiveInterviewRole, ch.ActiveInterviewStage),
					w, m.Theme.Label, m.Theme.Warning)...)
			}
			return b
		}

		body := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body = buildBody(innerW - 1)
		}
		rendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "career_profile",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Offset:   m.paneOffset("career_profile"),
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("career_profile", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), maxOff
	}

	buildResumeAndGear := func(innerW, innerH int) ([]string, []clickRegion, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(pickLang(ru, "Resume & Career History", "Опыт работы и резюме"), innerW, m.Theme.ASCII))
		bodyH := maxInt(innerH-1, 1)
		buildBody := func(w int) ([]string, []PaneHit) {
			var b []string
			var hits []PaneHit
			if len(ch.Resume) == 0 {
				b = append(b, WrapStyledLines(pickLang(ru, "No recorded career history yet.", "Опыт работы пока не накоплен."), w, m.Theme.Muted)...)
			} else {
				resItems := make([]string, len(ch.Resume))
				for i, r := range ch.Resume {
					staleNote := ""
					if r.IsStale {
						staleNote = fmt.Sprintf(pickLang(ru, " (gap %s)", " (пауза %s)"), sim.FormatHumanDuration(r.GapMonths, m.Lang))
					}
					grade := ""
					if r.PeakGradeText != "" {
						grade = " [" + r.PeakGradeText + "]"
					}
					resItems[i] = fmt.Sprintf("%s%s — %s (%s)%s", r.TrackText, grade, r.PeakRoleName, r.DurationText, staleNote)
				}
				b = append(b, NewStyledList(resItems, w, m.Theme, m.Theme.Badge, m.Theme.Value)...)
			}

			b = append(b, "")
			statusTxt := pickLang(ru, "Job Search: Off", "Поиск работы: Выкл.")
			if ch.JobSearchActive {
				statusTxt = fmt.Sprintf(pickLang(ru, "Job Search: ON (%d open)", "Поиск работы: ВКЛ (%d вак.)"), len(ch.Careers))
			} else if ch.NotSeekingJob {
				statusTxt = pickLang(ru, "Job Search: Not Looking", "Поиск работы: Не ищу")
			}
			ctaBtn := pickLang(ru, "[H: Open Job Search]", "[H: Открыть вакансии]")
			ctaLine := FitWidth(joinLeftRightOpt(m.Theme.Label.Render(statusTxt), m.Theme.Positive.Render(ctaBtn), w, m.Theme.ASCII), w)
			hits = append(hits, PaneHit{
				LineIdx: len(b), X1: 0, X2: w - 1,
				Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleJobsKey("h"); return cmd },
			})
			b = append(b, ctaLine)

			b = append(b, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.career.items"), w, m.Theme.ASCII)))
			if len(ch.OwnedItems) == 0 {
				b = append(b, WrapStyledLines(pickLang(ru, "No gear owned yet.", "Пока нет купленных вещей."), w, m.Theme.Muted)...)
			} else {
				gearItems := make([]string, len(ch.OwnedItems))
				for i, it := range ch.OwnedItems {
					gearItems[i] = it.Name + " (" + it.PriceText + ")"
				}
				b = append(b, NewStyledList(gearItems, w, m.Theme, m.Theme.Badge, m.Theme.Value)...)
			}
			return b, hits
		}

		body, hits := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body, hits = buildBody(innerW - 1)
		}
		rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "career_resume",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Hits:     hits,
			Offset:   m.paneOffset("career_resume"),
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("career_resume", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), relHits, maxOff
	}

	if compact {
		topH := maxInt(panelH*56/100, 7)
		botH := maxInt(panelH-topH, 6)
		innerW := maxInt(width-4, 20)
		pH := maxInt(topH-2, 4)
		rH := maxInt(botH-2, 4)
		pLines, pMaxOff := buildProfile(innerW, pH)
		rLines, rRelHits, rMaxOff := buildResumeAndGear(innerW, rH)
		m.registerPaneRect("career_profile", 2, topY+3, width-3, topY+1+pH, pMaxOff)
		rOriginY := topY + 1 + topH + 2
		m.registerPaneHits(2, rOriginY, rRelHits)
		m.registerPaneRect("career_resume", 2, rOriginY, width-3, topY+1+topH+rH, rMaxOff)
		topBox := m.Theme.PanelBox.Width(width - 2).Height(pH).Render(strings.Join(pLines, "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(rH).Render(strings.Join(rLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 54 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	pLines, pMaxOff := buildProfile(leftW-4, innerH)
	rLines, rRelHits, rMaxOff := buildResumeAndGear(rightW-4, innerH)
	m.registerPaneRect("career_profile", 2, topY+3, leftW-3, topY+1+innerH, pMaxOff)
	m.registerPaneHits(leftW+3, topY+3, rRelHits)
	m.registerPaneRect("career_resume", leftW+3, topY+3, width-3, topY+1+innerH, rMaxOff)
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
