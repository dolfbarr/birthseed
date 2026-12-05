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

// RenderItemsTab renders the dedicated My Stuff & Shop sub-tab inside Career & Money:
// Left: Owned Gear & Homes (Sell / Toggle Rental); Right: Full Shop Catalog (Click / Enter to Buy).
func (m *Model) RenderItemsTab(items sim.ItemsView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	const topY = 4

	m.ItemCatalogCursor = clampInt(m.ItemCatalogCursor, 0, maxInt(len(items.Catalog)-1, 0))
	selectedCanBuy := false
	if m.ItemCatalogCursor < len(items.Catalog) {
		sel := items.Catalog[m.ItemCatalogCursor]
		selectedCanBuy = !sel.AlreadyOwned && !sel.EligibilityBlocked && items.CashLocal >= sel.PriceLocal
	}
	buyBtn := pickLang(ru, "[Enter: Buy Selected]", "[Enter: Купить]")
	mortBtn := pickLang(ru, "[M: Buy Home]", "[M: Купить жильё]")
	sellBtn := pickLang(ru, "[S: Sell Owned]", "[S: Продать]")
	rentBtn := pickLang(ru, "[R: Toggle Home Rent]", "[R: Сдать/жить]")
	if compact {
		buyBtn = pickLang(ru, "[Enter: Buy]", "[Enter: Купить]")
		mortBtn = pickLang(ru, "[M: Home]", "[M: Жильё]")
		sellBtn = pickLang(ru, "[S: Sell]", "[S: Продать]")
		rentBtn = pickLang(ru, "[R: Rent]", "[R: Аренда]")
	}
	anyMortgageReady := false
	if items.HomeQuote != nil {
		for _, pr := range items.HomeQuote.Presets {
			if pr.Preview.Valid {
				anyMortgageReady = true
				break
			}
		}
	}
	mortStyle := m.Theme.Warning
	if anyMortgageReady {
		mortStyle = m.Theme.Positive
	}
	var barParts []string
	ax := 0
	addBtn := func(txt, key string, style lipgloss.Style, enabled bool) {
		barParts = append(barParts, style.Render(txt))
		bw := ansi.StringWidth(txt)
		if enabled {
			k := key
			m.addHit(ax, topY, ax+bw-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleItemsKey(k); return cmd })
		}
		ax += bw + 2
	}
	if selectedCanBuy {
		addBtn(buyBtn, "b", m.Theme.Positive, true)
	} else {
		addBtn(buyBtn, "b", m.Theme.Locked, false)
	}
	if items.HomeQuote != nil {
		addBtn(mortBtn, "m", mortStyle, true)
	}
	if len(items.OwnedItems) > 0 {
		addBtn(sellBtn, "s", m.Theme.Warning, true)
	}
	if len(items.OwnedProperties) > 0 {
		addBtn(rentBtn, "r", m.Theme.Badge, true)
	}
	hint := ClampLine(strings.Join(barParts, "  "), width)

	panelH := maxInt(bodyHeight-1, 8)
	buildOwned := func(innerW, innerH int) ([]string, []clickRegion, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(pickLang(ru, "Your Owned Gear & Homes", "Ваши вещи и жильё"), innerW, m.Theme.ASCII))
		bodyH := maxInt(innerH-1, 1)
		totalOwned := len(items.OwnedItems) + len(items.OwnedProperties)
		m.ItemOwnedCursor = clampInt(m.ItemOwnedCursor, 0, maxInt(totalOwned-1, 0))

		buildBody := func(w int) ([]string, []PaneHit) {
			var b []string
			var hits []PaneHit
			if len(items.OwnedItems) == 0 {
				b = append(b, WrapStyledLines(pickLang(ru, "No gear owned yet — pick an item on the right.", "Вещей пока нет — выберите товар справа."), w, m.Theme.Muted)...)
			}
			for i, it := range items.OwnedItems {
				prefix := "  "
				if !m.ItemsFocusCatalog && i == m.ItemOwnedCursor {
					prefix = "> "
				}
				extra := it.PriceText
				if it.UpkeepText != "" {
					extra += " · " + pickLang(ru, "Upkeep ", "Уход ") + it.UpkeepText
				}
				st := m.Theme.Value
				if !m.ItemsFocusCatalog && i == m.ItemOwnedCursor {
					st = m.Theme.Selected
				}
				y1 := len(b)
				idxCopy := i
				for _, wl := range WrapPlain(fmt.Sprintf("%s[%s] %s · %s", prefix, it.CategoryText, it.Name, extra), w) {
					b = append(b, st.Render(wl))
				}
				if it.BonusesText != "" {
					b = append(b, WrapStyledLines("    "+it.BonusesText, w, m.Theme.Positive)...)
				}
				y2 := len(b) - 1
				for ly := y1; ly <= y2; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.ItemsFocusCatalog = false
							mod.ItemOwnedCursor = idxCopy
							return nil
						},
					})
				}
			}

			star := "★ "
			if m.Theme.ASCII {
				star = "* "
			}
			hasPrimaryHome := false
			for _, prop := range items.OwnedProperties {
				if prop.IsPrimary {
					hasPrimaryHome = true
					break
				}
			}
			homeHdr := pickLang(ru, "Homes & Real Estate (Renting)", "Недвижимость (Аренда)")
			if hasPrimaryHome {
				homeHdr = fmt.Sprintf(pickLang(ru, "Homes & Real Estate (%sHome)", "Недвижимость (%sНаш дом)"), star)
			}
			if len(b) > 0 {
				b = append(b, "")
			}
			b = append(b, m.Theme.SectionHeader.Render(TruncateTail(homeHdr, w, m.Theme.ASCII)))
			for j, prop := range items.OwnedProperties {
				idx := len(items.OwnedItems) + j
				prefix := "  "
				if !m.ItemsFocusCatalog && idx == m.ItemOwnedCursor {
					prefix = "> "
				}
				mode := star + pickLang(ru, "Home", "Наш дом")
				if !prop.IsPrimary {
					mode = pickLang(ru, "Rented Out", "Сдаётся в аренду")
				}
				nameWithCity := prop.Name
				if prop.CityName != "" && !strings.Contains(prop.Name, prop.CityName) {
					nameWithCity = fmt.Sprintf("%s (%s)", prop.Name, prop.CityName)
				}
				areaPart := ""
				if prop.FloorAreaText != "" {
					areaPart = " · " + prop.FloorAreaText
				}
				st := m.Theme.Value
				if !m.ItemsFocusCatalog && idx == m.ItemOwnedCursor {
					st = m.Theme.Selected
				} else if prop.IsPrimary {
					st = m.Theme.Positive
				}
				y1 := len(b)
				for _, wl := range WrapPlain(fmt.Sprintf("%s%s · %s%s · %s", prefix, nameWithCity, prop.ValueText, areaPart, mode), w) {
					b = append(b, st.Render(wl))
				}
				y2 := len(b) - 1
				idxCopy := idx
				for ly := y1; ly <= y2; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.ItemsFocusCatalog = false
							mod.ItemOwnedCursor = idxCopy
							return nil
						},
					})
				}
			}
			if items.HomeQuote != nil && len(items.HomeQuote.Presets) > 0 {
				q := items.HomeQuote
				p0 := q.Presets[0]
				badge := p0.Preview.BadgeText
				ctaFull := fmt.Sprintf("+ %s · %s (%s · %s · 20%% %s)",
					pickLang(ru, "Buy Home", "Купить жильё"),
					q.CityName, q.PurchasePriceText, q.FloorAreaText, p0.DownPaymentText)
				if badge != "" {
					ctaFull += " " + badge
				}
				ctaStyle := m.Theme.Badge
				if anyMortgageReady {
					ctaStyle = m.Theme.Positive
				}
				y1 := len(b)
				for _, wl := range WrapPlain(ctaFull, w) {
					b = append(b, ctaStyle.Render(wl))
				}
				y2 := len(b) - 1
				for ly := y1; ly <= y2; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd { mod.OpenMortgageModal(); return nil },
					})
				}
			}
			return b, hits
		}

		body, hits := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body, hits = buildBody(innerW - 1)
		}
		rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "items_owned",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Hits:     hits,
			Offset:   m.paneOffset("items_owned"),
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("items_owned", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), relHits, maxOff
	}

	type rowHit struct {
		relY int
		idx  int
	}
	var catHits []rowHit
	buildCatalog := func(innerW, innerH int) []string {
		m.ItemCatalogCursor = clampInt(m.ItemCatalogCursor, 0, maxInt(len(items.Catalog)-1, 0))
		catPos := ""
		if len(items.Catalog) > 0 {
			catPos = fmt.Sprintf(" %d/%d", m.ItemCatalogCursor+1, len(items.Catalog))
		}
		lines := []string{
			m.Theme.PanelTitle.Render(TruncateTail(fmt.Sprintf("%s%s (%s: %s)",
				pickLang(ru, "Shop Catalog", "Магазин"), catPos,
				pickLang(ru, "Cash", "Деньги"),
				m.formatMoney(items.CashLocal, items.CashCurrency)), innerW, m.Theme.ASCII)),
		}
		detailLines := []string{}
		if innerH >= 10 && m.ItemCatalogCursor < len(items.Catalog) {
			sel := items.Catalog[m.ItemCatalogCursor]
			var meta []string
			info := fmt.Sprintf("%s · %s", sel.CategoryText, sel.PriceText)
			if sel.UpkeepText != "" {
				info += " · " + pickLang(ru, "Upkeep ", "Уход ") + sel.UpkeepText
			}
			meta = append(meta, info)
			if sel.EligibilityBlocked && sel.EligibilityReason != "" {
				meta = append(meta, sel.EligibilityReason)
			} else if sel.BonusesText != "" {
				meta = append(meta, sel.BonusesText)
			}
			railSt := m.Theme.RailPositive
			titleSt := m.Theme.PanelTitle
			if sel.EligibilityBlocked || items.CashLocal < sel.PriceLocal {
				railSt = m.Theme.RailWarning
				titleSt = m.Theme.Warning
			}
			card := RenderRailCard(sel.Name, meta, innerW, railSt, titleSt, m.Theme.ASCII)
			if len(card) > 3 {
				card = card[:3]
			}
			detailLines = append([]string{m.Theme.RuleLine(innerW)}, card...)
		}
		listBudget := maxInt(innerH-len(detailLines), 3)

		maxVisibleItems := maxInt((listBudget-1)/2, 1)
		startIdx := 0
		if len(items.Catalog) > maxVisibleItems {
			startIdx = m.ItemCatalogCursor - maxVisibleItems/2
			if startIdx < 0 {
				startIdx = 0
			}
			if startIdx+maxVisibleItems > len(items.Catalog) {
				startIdx = len(items.Catalog) - maxVisibleItems
			}
		}
		for i := startIdx; i < len(items.Catalog); i++ {
			c := items.Catalog[i]
			if len(lines) >= listBudget {
				break
			}
			prefix := "  "
			if (m.ItemsFocusCatalog || len(items.OwnedItems)+len(items.OwnedProperties) == 0) && i == m.ItemCatalogCursor {
				prefix = "> "
			}
			statusMark := ""
			canBuy := !c.AlreadyOwned && !c.EligibilityBlocked && items.CashLocal >= c.PriceLocal
			switch {
			case c.AlreadyOwned:
				statusMark = pickLang(ru, " [Owned]", " [Есть]")
			case c.CooldownMonths > 0:
				statusMark = fmt.Sprintf(pickLang(ru, " [Cooldown %dm]", " [Пауза %dм]"), c.CooldownMonths)
			case c.EligibilityBlocked:
				statusMark = pickLang(ru, " [Locked]", " [Недоступно]")
			case items.CashLocal < c.PriceLocal:
				statusMark = pickLang(ru, " [Need cash]", " [Нет средств]")
			case c.NeedsRecert:
				statusMark = pickLang(ru, " [Recert 35%]", " [Переатт. 35%]")
			case c.ExamOdds > 0:
				statusMark = fmt.Sprintf(pickLang(ru, " [Exam %.0f%%]", " [Экзамен %.0f%%]"), c.ExamOdds*100)
			}
			left := fmt.Sprintf("%s[%s] %s", prefix, c.CategoryText, c.Name)
			right := c.PriceText + statusMark
			row := FitWidth(joinLeftRightOpt(left, right, innerW, m.Theme.ASCII), innerW)
			catHits = append(catHits, rowHit{relY: len(lines), idx: i})
			if (m.ItemsFocusCatalog || len(items.OwnedItems)+len(items.OwnedProperties) == 0) && i == m.ItemCatalogCursor {
				if canBuy {
					lines = append(lines, m.Theme.Selected.Render(row))
				} else {
					lines = append(lines, m.Theme.Locked.Render(row))
				}
			} else if canBuy {
				lines = append(lines, m.Theme.Value.Render(row))
			} else {
				lines = append(lines, m.Theme.Locked.Render(row))
			}
			if len(lines) < listBudget {
				sub := c.BonusesText
				if c.EligibilityBlocked && c.EligibilityReason != "" {
					sub = c.EligibilityReason
				} else if c.UpkeepText != "" {
					if sub != "" {
						sub += " · "
					}
					sub += pickLang(ru, "Upkeep ", "Уход ") + c.UpkeepText
				}
				if sub != "" {
					lines = append(lines, m.Theme.Muted.Render(FitWidth("    "+sub, innerW)))
				}
			}
		}
		if len(detailLines) > 0 {
			for len(lines) < listBudget {
				lines = append(lines, "")
			}
			lines = append(lines, detailLines...)
		}
		return lines
	}

	if compact {
		topH := maxInt(panelH*45/100, 5)
		botH := maxInt(panelH-topH, 5)
		innerW := maxInt(width-4, 20)
		oH := maxInt(topH-2, 3)
		cH := maxInt(botH-2, 3)
		oLines, oRelHits, oMaxOff := buildOwned(innerW, oH)
		cLines := buildCatalog(innerW, cH)
		m.registerPaneHits(2, topY+3, oRelHits)
		m.registerPaneRect("items_owned", 2, topY+3, width-3, topY+1+oH, oMaxOff)
		for _, ch := range catHits {
			idx := ch.idx
			y := topY + 1 + topH + 1 + ch.relY
			m.addHit(2, y, width-3, y, func(mod *Model) tea.Cmd {
				mod.ItemsFocusCatalog = true
				mod.ItemCatalogCursor = idx
				_, cmd := mod.handleItemsKey("b")
				return cmd
			})
		}
		topBox := m.Theme.PanelBox.Width(width - 2).Height(oH).Render(strings.Join(oLines, "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(cH).Render(strings.Join(cLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 46 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	oLines, oRelHits, oMaxOff := buildOwned(leftW-4, innerH)
	cLines := buildCatalog(rightW-4, innerH)
	m.registerPaneHits(2, topY+3, oRelHits)
	m.registerPaneRect("items_owned", 2, topY+3, leftW-3, topY+1+innerH, oMaxOff)
	for _, ch := range catHits {
		idx := ch.idx
		y := topY + 2 + ch.relY
		m.addHit(leftW+3, y, width-3, y, func(mod *Model) tea.Cmd {
			mod.ItemsFocusCatalog = true
			mod.ItemCatalogCursor = idx
			_, cmd := mod.handleItemsKey("b")
			return cmd
		})
	}
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(oLines, "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(cLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

// renderEasyMarketsTab renders the approachable Easy Investing interface (3 guided funds + Monthly Auto-Invest)
// with a one-click [M: Pro Manual] switch for advanced traders.
func (m *Model) renderEasyMarketsTab(mkts sim.MarketsView, width, bodyHeight int, compact bool, topY int, ru bool) string {
	proBtn := fmt.Sprintf(pickLang(ru, "[M: Pro Manual (%d Markets)]", "[M: Профи-режим (%d рынков)]"), len(mkts.Equities))
	autoLbl := fmt.Sprintf("[A: %s: %s]", pickLang(ru, "Auto-Invest", "Автоинвест"), autoInvestLabel(m.AutoInvestMode, ru))
	sellBtn := pickLang(ru, "[S: Sell Holding]", "[S: Продать актив]")

	var barParts []string
	ax := 0
	addBtn := func(txt string, style lipgloss.Style, fn func(*Model) tea.Cmd) {
		barParts = append(barParts, style.Render(txt))
		bw := ansi.StringWidth(txt)
		m.addHit(ax, topY, ax+bw-1, topY, fn)
		ax += bw + 2
	}
	addBtn(proBtn, m.Theme.Badge, func(mod *Model) tea.Cmd { mod.ProMarketsMode = true; return nil })
	addBtn(autoLbl, m.Theme.Positive, func(mod *Model) tea.Cmd {
		mod.AutoInvestMode = (mod.AutoInvestMode + 1) % 4
		return nil
	})
	hasHoldings := false
	for _, eq := range mkts.Equities {
		if eq.OwnedMillis > 0 {
			hasHoldings = true
			break
		}
	}
	if hasHoldings {
		addBtn(sellBtn, m.Theme.Warning, func(mod *Model) tea.Cmd { _, cmd := mod.handleMarketsKey("s"); return cmd })
	} else {
		barParts = append(barParts, m.Theme.Locked.Render(sellBtn))
	}
	hint := ClampLine(strings.Join(barParts, "  "), width)

	panelH := maxInt(bodyHeight-1, 8)
	type fundOption struct {
		name string
		desc string
		risk string
	}
	funds := []fundOption{
		{
			name: pickLang(ru, "1. Safe Savings (Government Bonds)", "1. Надёжные сбережения (Гособлигации)"),
			desc: pickLang(ru, "Steady annual interest in your home country's bonds (~$1,000 unit).", "Стабильный годовой процент в гособлигациях вашей страны."),
			risk: pickLang(ru, "Low risk · Predictable income", "Низкий риск · Стабильный доход"),
		},
		{
			name: pickLang(ru, "2. Balanced Local Index Fund", "2. Сбалансированный индексный фонд"),
			desc: pickLang(ru, "Invest in your home country's leading stock index (1 share).", "Доля в ведущем фондовом индексе вашей страны (1 акция)."),
			risk: pickLang(ru, "Medium risk · Dividends + growth", "Средний риск · Дивиденды и рост"),
		},
		{
			name: pickLang(ru, "3. Global Technology Growth Fund", "3. Глобальный технологический фонд"),
			desc: pickLang(ru, "High-growth global technology sector shares (1 share).", "Акции быстрорастущего мирового технологического сектора."),
			risk: pickLang(ru, "Higher risk · Higher long-term return", "Высокий риск · Высокий потенциал"),
		},
	}

	buildFunds := func(innerW, innerH int) ([]string, []clickRegion, int) {
		title := pickLang(ru, "Markets — Easy Investing (Click / Enter to Invest)", "Фондовый рынок — Простой режим (Клик / Enter)")
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(title, innerW, m.Theme.ASCII))
		bodyH := maxInt(innerH-1, 1)
		m.EasyMarketCursor = clampInt(m.EasyMarketCursor, 0, len(funds)-1)

		buildBody := func(w int) ([]string, []PaneHit, []int) {
			var b []string
			if innerH > 10 {
				b = append(b, WrapStyledLines(pickLang(ru, "Simple guided options. Switch to Pro Manual [M] for all 36 indices.", "Простые фонды. Нажмите [M] для ручной торговли по 36 индексам."), w, m.Theme.Muted)...)
				b = append(b, "")
			}
			var hits []PaneHit
			fundStartLines := make([]int, len(funds))
			for i, f := range funds {
				prefix := "  "
				selected := i == m.EasyMarketCursor
				if selected {
					prefix = "> "
				}
				y1 := len(b)
				fundStartLines[i] = y1
				rowStyle := m.Theme.Value
				subStyle := m.Theme.Muted
				if selected {
					rowStyle = m.Theme.Selected
					subStyle = m.Theme.Value
				}
				b = append(b, WrapStyledLines(prefix+f.name, w, rowStyle)...)
				b = append(b, WrapStyledLines("    "+f.desc, w, subStyle)...)
				if !compact {
					b = append(b, WrapStyledLines("    "+f.risk, w, m.Theme.Positive)...)
				}
				y2 := len(b) - 1
				idxCopy := i
				for ly := y1; ly <= y2; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.EasyMarketCursor = idxCopy
							return mod.triggerEasyInvest(idxCopy, mkts)
						},
					})
				}
				if !compact && i+1 < len(funds) {
					b = append(b, "")
				}
			}
			return b, hits, fundStartLines
		}

		body, hits, fundStartLines := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body, hits, fundStartLines = buildBody(innerW - 1)
		}
		reqOff := m.paneOffset("easy_funds")
		if len(fundStartLines) > 0 {
			tl := fundStartLines[m.EasyMarketCursor]
			if tl < reqOff {
				reqOff = tl
			} else if tl+1 >= reqOff+bodyH {
				reqOff = maxInt(tl+2-bodyH, 0)
			}
		}
		rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "easy_funds",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Hits:     hits,
			Offset:   reqOff,
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("easy_funds", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), relHits, maxOff
	}

	buildPortfolio := func(innerW, innerH int) ([]string, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(pickLang(ru, "Your Investment Portfolio", "Ваш инвестиционный портфель"), innerW, m.Theme.ASCII))
		bodyH := maxInt(innerH-1, 1)
		buildBody := func(w int) []string {
			var b []string
			hasHoldings := false
			bul := "• "
			if m.Theme.ASCII {
				bul = "* "
			}
			for _, eq := range mkts.Equities {
				if eq.OwnedMillis <= 0 {
					continue
				}
				hasHoldings = true
				qty := float64(eq.OwnedMillis) / 1000.0
				val := kernel.Amount(float64(eq.Price) * qty)
				b = append(b, RenderWrappedBullet(bul, fmt.Sprintf("%s (%.1f) · %s", eq.Name, qty, m.formatMoney(val, eq.Currency)), w, m.Theme.Badge, m.Theme.Value)...)
			}
			for _, bd := range mkts.Bonds {
				if bd.OwnedPrincipal <= 0 {
					continue
				}
				hasHoldings = true
				b = append(b, RenderWrappedBullet(bul, fmt.Sprintf("%s %.1f%% · %s", bd.CountryName, bd.PolicyRate*100, m.formatMoney(bd.OwnedPrincipal, bd.Currency)), w, m.Theme.Badge, m.Theme.Value)...)
			}
			if !hasHoldings {
				b = append(b, WrapStyledLines(pickLang(ru, "No investments yet. Pick a fund on the left or turn on Auto-Invest [A].", "Инвестиций пока нет. Выберите фонд слева или включите Автоинвест [A]."), w, m.Theme.Muted)...)
			}
			b = append(b, "", m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Active Debts", "Активные долги"), w, m.Theme.ASCII)))
			if len(mkts.Debts) == 0 {
				b = append(b, WrapStyledLines(pickLang(ru, "Debt-free.", "Долгов нет."), w, m.Theme.Positive)...)
			} else {
				perMo := pickLang(ru, "/mo", "/мес.")
				for _, d := range mkts.Debts {
					b = append(b, RenderWrappedKV(d.Kind, m.formatMoney(d.MonthlyAmt, d.Currency)+perMo, w, m.Theme.Label, m.Theme.Warning)...)
				}
			}
			return b
		}
		body := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body = buildBody(innerW - 1)
		}
		rendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "easy_portfolio",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Offset:   m.paneOffset("easy_portfolio"),
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("easy_portfolio", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), maxOff
	}

	if compact {
		topH := maxInt(panelH*58/100, 6)
		botH := maxInt(panelH-topH, 5)
		innerW := maxInt(width-4, 20)
		fH := maxInt(topH-2, 4)
		pH := maxInt(botH-2, 3)
		fLines, fRelHits, fMaxOff := buildFunds(innerW, fH)
		pLines, pMaxOff := buildPortfolio(innerW, pH)
		m.registerPaneHits(2, topY+3, fRelHits)
		m.registerPaneRect("easy_funds", 2, topY+3, width-3, topY+1+fH, fMaxOff)
		pOriginY := topY + 1 + topH + 2
		m.registerPaneRect("easy_portfolio", 2, pOriginY, width-3, topY+1+topH+pH, pMaxOff)
		topBox := m.Theme.PanelBox.Width(width - 2).Height(fH).Render(strings.Join(fLines, "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(pH).Render(strings.Join(pLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 58 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	fLines, fRelHits, fMaxOff := buildFunds(leftW-4, innerH)
	pLines, pMaxOff := buildPortfolio(rightW-4, innerH)
	m.registerPaneHits(2, topY+3, fRelHits)
	m.registerPaneRect("easy_funds", 2, topY+3, leftW-3, topY+1+innerH, fMaxOff)
	m.registerPaneRect("easy_portfolio", leftW+3, topY+3, width-3, topY+1+innerH, pMaxOff)
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(fLines, "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(pLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func autoInvestLabel(mode int, ru bool) string {
	switch mode {
	case 1:
		return pickLang(ru, "Safe Bonds (15%)", "Облигации (15%)")
	case 2:
		return pickLang(ru, "Index Fund (15%)", "Индекс (15%)")
	case 3:
		return pickLang(ru, "Tech Growth (15%)", "Технологии (15%)")
	default:
		return pickLang(ru, "Off", "Выкл")
	}
}

func (m *Model) easyInvestCommand(idx int, mkts sim.MarketsView) (kernel.CommandEnvelope, bool) {
	hud := m.Engine.QueryHUD(m.Lang, m.ActiveTimelineID)
	switch idx {
	case 0: // Home country sovereign bonds
		for _, b := range mkts.Bonds {
			if b.ISO3 == hud.CountryISO3 {
				raw, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: b.CountryID, Principal: 100_000})
				return kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: raw}, true
			}
		}
		if len(mkts.Bonds) > 0 {
			raw, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: mkts.Bonds[0].CountryID, Principal: 100_000})
			return kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: raw}, true
		}
	case 1: // Balanced Local Index Fund
		for _, eq := range mkts.Equities {
			if eq.CountryISO3 == hud.CountryISO3 {
				raw, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: eq.MarketID, Qty: 1})
				return kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: raw}, true
			}
		}
		if len(mkts.Equities) > 0 {
			raw, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: mkts.Equities[0].MarketID, Qty: 1})
			return kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: raw}, true
		}
	case 2: // Global Tech Growth Fund
		for _, eq := range mkts.Equities {
			if eq.SectorID == "tech" {
				raw, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: eq.MarketID, Qty: 1})
				return kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: raw}, true
			}
		}
		if len(mkts.Equities) > 0 {
			raw, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: mkts.Equities[0].MarketID, Qty: 1})
			return kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: raw}, true
		}
	}
	return kernel.CommandEnvelope{}, false
}

func (m *Model) triggerEasyInvest(idx int, mkts sim.MarketsView) tea.Cmd {
	env, ok := m.easyInvestCommand(idx, mkts)
	if !ok {
		return nil
	}
	return m.queuePreview(env)
}

func (m *Model) runMonthlyAutoInvest() {
	if m.AutoInvestMode <= 0 || m.Engine == nil || m.Engine.State == nil {
		return
	}
	hud := m.Engine.QueryHUD(m.Lang, m.ActiveTimelineID)
	if hud.AutopilotEnabled || hud.AgeYears < 18 {
		return
	}
	reserve := (hud.MonthlyRentLocal + hud.MonthlyLivingLocal) * 3
	if reserve < 300_000 {
		reserve = 300_000
	}
	if hud.CashLocal <= reserve+100_000 {
		return
	}
	mkts := m.Engine.QueryMarkets(m.Lang, 0, 36)
	env, ok := m.easyInvestCommand(m.AutoInvestMode-1, mkts)
	if !ok {
		return
	}
	_, _ = m.Engine.Apply(env)
}
