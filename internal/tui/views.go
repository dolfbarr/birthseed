package tui

import (
	"fmt"
	"math"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

func disabledBtnLabel(s string) string {
	if strings.HasSuffix(s, "]") {
		return strings.TrimSuffix(s, "]") + " (x)]"
	}
	return s + " (x)"
}

// RenderCareerMoneyView renders View 2 ([2] Career & Money) with clickable sub-tabs:
// Jobs & Lifestyle | My Businesses | Markets & Bonds.
func (m *Model) RenderCareerMoneyView(hud sim.HUDView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	if hud.AgeYears < 18 {
		boxW := min(width-4, 78)
		innerW := boxW - 6
		lines := []string{
			m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.nav.career_money"), innerW)),
			"",
		}
		lines = append(lines, WrapStyledLines(m.tr("ui.minor_lock"), innerW, m.Theme.Value)...)
		lines = append(lines,
			"",
			m.Theme.Muted.Render(FitWidth(fmt.Sprintf("%s: %d / 18   ·   %s: %.0f",
				kit.PickLang(ru, "Current Age", "Текущий возраст"), hud.AgeYears,
				kit.PickLang(ru, "Education", "Образование"), hud.Education), innerW)),
		)
		box := m.Theme.RenderPanel(boxW, 0, strings.Join(lines, "\n"))
		return lipgloss.Place(width, bodyHeight, lipgloss.Center, lipgloss.Center, box)
	}

	lblJobs := m.tr("ui.sub.jobs")
	lblBiz := m.tr("ui.sub.business")
	lblMkts := m.tr("ui.sub.markets")
	lblItems := m.tr("ui.sub.items")
	lblCash := m.tr("ui.sub.cashflow")
	if width < 92 {
		lblJobs = kit.PickLang(ru, "Jobs", "Работа")
		lblBiz = kit.PickLang(ru, "Biz", "Бизнес")
		lblMkts = kit.PickLang(ru, "Markets", "Рынки")
		lblItems = kit.PickLang(ru, "Stuff", "Вещи")
		lblCash = kit.PickLang(ru, "Cashflow", "Поток")
	}

	vis := m.queryUIVisibility()
	jobsDot := m.unlockDotPlain(hasAnyPanelKey(vis.NewUnlocks, sim.PanelLifeCareer, sim.PanelLifeEducationUniversity))
	bizDot := m.unlockDotPlain(hasAnyPanelKey(vis.NewUnlocks, sim.PanelMoneyBusinesses))
	mktsDot := m.unlockDotPlain(hasAnyPanelKey(vis.NewUnlocks, sim.PanelMoneyMarkets, sim.PanelMoneyFO))
	itemsDot := m.unlockDotPlain(hasAnyPanelKey(vis.NewUnlocks, sim.PanelPeopleItems, sim.PanelLifeHousing))
	cashDot := m.unlockDotPlain(hasAnyPanelKey(vis.NewUnlocks, sim.PanelMoneyCashflow, sim.PanelMoneyBalance, sim.PanelMoneyPlanners))

	subBar := m.renderSubTabs(3, width, []subTabItem{
		{label: lblJobs + jobsDot, active: m.ActiveTab == TabCareer, onClick: func(mod *Model) { mod.ActiveTab = TabCareer; mod.markActiveTabPanelsSeen() }},
		{label: lblBiz + bizDot, active: m.ActiveTab == TabBusiness, onClick: func(mod *Model) { mod.ActiveTab = TabBusiness; mod.markActiveTabPanelsSeen() }},
		{label: lblMkts + mktsDot, active: m.ActiveTab == TabMarkets, onClick: func(mod *Model) { mod.ActiveTab = TabMarkets; mod.markActiveTabPanelsSeen() }},
		{label: lblItems + itemsDot, active: m.ActiveTab == TabItems, onClick: func(mod *Model) { mod.ActiveTab = TabItems; mod.markActiveTabPanelsSeen() }},
		{label: lblCash + cashDot, active: m.ActiveTab == TabCashflow, onClick: func(mod *Model) { mod.ActiveTab = TabCashflow; mod.markActiveTabPanelsSeen() }},
	})
	subBodyH := max(bodyHeight-1, 8)
	var content string
	switch m.ActiveTab {
	case TabBusiness:
		content = m.RenderBusinessTab(m.cachedBusinesses(), width, subBodyH, compact)
	case TabMarkets:
		content = m.RenderMarketsTab(m.cachedMarkets(), width, subBodyH, compact)
	case TabItems:
		content = m.RenderItemsTab(m.cachedItems(), width, subBodyH, compact)
	case TabCashflow:
		content = m.RenderCashflowTab(m.queryCashflowForHorizon(m.CashflowPeriodMode), width, subBodyH, compact)
	default:
		content = m.RenderCareerTab(m.cachedCharacter(), width, subBodyH, compact)
	}
	return subBar + "\n" + content
}

type subTabItem struct {
	label   string
	active  bool
	onClick func(*Model)
}

func (m *Model) renderSubTabs(y, width int, items []subTabItem) string {
	kitItems := make([]kit.TabItem, len(items))
	for i, it := range items {
		cb := it.onClick
		kitItems[i] = kit.TabItem{
			Label:  it.label,
			Active: it.active,
			OnClick: func() tea.Cmd {
				cb(m)
				return nil
			},
		}
	}
	return kit.RenderTabStrip(kitItems, "  ", width, m.Theme, func(x1, x2 int, fn func() tea.Cmd) {
		m.addHit(x1, y, x2, y, func(_ *Model) tea.Cmd { return fn() })
	})
}

// RenderMarketsTab renders Easy Investing by default (3 guided funds + Auto-Invest toggle)
// with a one-click [M: Pro Manual] switch to the full 36-index sparkline + sovereign bond terminal.
func (m *Model) RenderMarketsTab(mkts sim.MarketsView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	const topY = 4 // HUD (3) + sub-tab bar (1)

	if !m.ProMarketsMode {
		return m.renderEasyMarketsTab(mkts, width, bodyHeight, compact, topY, ru)
	}

	tenor := m.selectedBondTenor()
	tenorLbl := formatBondTenorLabel(tenor, ru)
	var hasOwnedBond bool
	for _, bd := range mkts.Bonds {
		if bd.BondEntityID != 0 {
			hasOwnedBond = true
			break
		}
	}
	buySz := m.marketBuyPresetLabel(ru)
	var easyBtn, buyBtn, sizeBtn, sellBtn, autoBtn, bondBtn, tenorBtn, sellBondBtn string
	sep := "  "
	if compact {
		sep = " "
		easyBtn = kit.PickLang(ru, "[M: Easy]", "[M: Прост.]")
		buyBtn = fmt.Sprintf(kit.PickLang(ru, "[B: Buy %s]", "[B: Куп. %s]"), buySz)
		sizeBtn = "[Z]"
		sellBtn = kit.PickLang(ru, "[S: Sell]", "[S: Прод.]")
		autoBtn = "[A]"
		bondBtn = kit.PickLang(ru, "[O: Bond]", "[O: Обл.]")
		tenorBtn = fmt.Sprintf("[T: %s]", tenorLbl)
		sellBondBtn = kit.PickLang(ru, "[X: SellB]", "[X: Пр.обл]")
	} else {
		easyBtn = kit.PickLang(ru, "[M: Easy Mode]", "[M: Простой режим]")
		buyBtn = fmt.Sprintf(kit.PickLang(ru, "[B: Buy %s]", "[B: Купить %s]"), buySz)
		sizeBtn = kit.PickLang(ru, "[Z: Size]", "[Z: Объём]")
		sellBtn = kit.PickLang(ru, "[S: Sell]", "[S: Продать]")
		autoBtn = kit.PickLang(ru, "[A: Auto]", "[A: Авто]")
		bondBtn = kit.PickLang(ru, "[O: Buy Bond]", "[O: Купить обл.]")
		tenorBtn = fmt.Sprintf("[T: %s]", tenorLbl)
		sellBondBtn = kit.PickLang(ru, "[X: Sell Bond]", "[X: Прод. обл.]")
	}
	if totalWideW := ansi.StringWidth(easyBtn) + ansi.StringWidth(buyBtn) + ansi.StringWidth(sizeBtn) + ansi.StringWidth(sellBtn) + ansi.StringWidth(autoBtn) + ansi.StringWidth(bondBtn) + ansi.StringWidth(tenorBtn) + ansi.StringWidth(sellBondBtn) + 14; !compact && totalWideW > width {
		sep = " "
		if ansi.StringWidth(easyBtn)+ansi.StringWidth(buyBtn)+ansi.StringWidth(sizeBtn)+ansi.StringWidth(sellBtn)+ansi.StringWidth(autoBtn)+ansi.StringWidth(bondBtn)+ansi.StringWidth(tenorBtn)+ansi.StringWidth(sellBondBtn)+7 > width {
			easyBtn = kit.PickLang(ru, "[M: Easy]", "[M: Прост.]")
			buyBtn = fmt.Sprintf(kit.PickLang(ru, "[B: Buy %s]", "[B: Куп.%s]"), buySz)
			sizeBtn = "[Z]"
			sellBtn = kit.PickLang(ru, "[S: Sell]", "[S: Прод.]")
			autoBtn = "[A]"
			bondBtn = kit.PickLang(ru, "[O: Bond]", "[O: Обл.]")
			sellBondBtn = kit.PickLang(ru, "[X: SellB]", "[X: Пр.обл]")
		}
	}
	var hasAnyEquity bool
	for _, eq := range mkts.Equities {
		if eq.OwnedMillis > 0 {
			hasAnyEquity = true
			break
		}
	}
	sellStyle := m.Theme.Locked
	if hasAnyEquity {
		sellStyle = m.Theme.Warning
	} else {
		sellBtn = disabledBtnLabel(sellBtn)
	}
	sellBondStyle := m.Theme.Locked
	if hasOwnedBond {
		sellBondStyle = m.Theme.Warning
	} else {
		sellBondBtn = disabledBtnLabel(sellBondBtn)
	}
	hint := ClampLine(
		m.Theme.Badge.Render(easyBtn)+sep+
			m.Theme.Positive.Render(buyBtn)+sep+
			m.Theme.Muted.Render(sizeBtn)+sep+
			sellStyle.Render(sellBtn)+sep+
			m.Theme.Badge.Render(autoBtn)+sep+
			m.Theme.Badge.Render(bondBtn)+sep+
			m.Theme.Positive.Render(tenorBtn)+sep+
			sellBondStyle.Render(sellBondBtn),
		width,
	)

	sepW := ansi.StringWidth(sep)
	bx := 0
	ew := ansi.StringWidth(easyBtn)
	m.addHit(bx, topY, bx+ew-1, topY, func(mod *Model) tea.Cmd { mod.ProMarketsMode = false; return nil })
	bx += ew + sepW
	bw := ansi.StringWidth(buyBtn)
	m.addHit(bx, topY, bx+bw-1, topY, func(mod *Model) tea.Cmd {
		_, cmd := mod.handleMarketsKey("b")
		return cmd
	})
	bx += bw + sepW
	zw := ansi.StringWidth(sizeBtn)
	m.addHit(bx, topY, bx+zw-1, topY, func(mod *Model) tea.Cmd {
		_, cmd := mod.handleMarketsKey("z")
		return cmd
	})
	bx += zw + sepW
	sw := ansi.StringWidth(sellBtn)
	if hasAnyEquity {
		m.addHit(bx, topY, bx+sw-1, topY, func(mod *Model) tea.Cmd {
			_, cmd := mod.handleMarketsKey("s")
			return cmd
		})
	}
	bx += sw + sepW
	aw := ansi.StringWidth(autoBtn)
	m.addHit(bx, topY, bx+aw-1, topY, func(mod *Model) tea.Cmd {
		_, cmd := mod.handleMarketsKey("a")
		return cmd
	})
	bx += aw + sepW
	ow := ansi.StringWidth(bondBtn)
	m.addHit(bx, topY, bx+ow-1, topY, func(mod *Model) tea.Cmd {
		_, cmd := mod.handleMarketsKey("o")
		return cmd
	})
	bx += ow + sepW
	tw := ansi.StringWidth(tenorBtn)
	m.addHit(bx, topY, min(bx+tw-1, width-1), topY, func(mod *Model) tea.Cmd {
		_, cmd := mod.handleMarketsKey("t")
		return cmd
	})
	bx += tw + sepW
	sbw := ansi.StringWidth(sellBondBtn)
	if hasOwnedBond && bx < width {
		m.addHit(bx, topY, min(bx+sbw-1, width-1), topY, func(mod *Model) tea.Cmd {
			_, cmd := mod.handleMarketsKey("x")
			return cmd
		})
	}

	panelH := max(bodyHeight-1, 8)
	buildEquities := func(innerW, innerH int) ([]string, []clickRegion, int, int) {
		visEq := m.visibleMarketEquities(mkts)
		secPill := fmt.Sprintf("[H: %s]", TruncateTail(m.marketSectorFilterLabel(ru), max(innerW/4, 8), m.Theme.ASCII))
		sortPill := fmt.Sprintf("[Y: %s]", m.marketSortLabel(ru))
		toolsPlain := secPill + " " + sortPill
		toolsW := ansi.StringWidth(toolsPlain)
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.markets.equities"), innerW, m.Theme.ASCII))
		if innerW >= toolsW+10 {
			titleLine = joinLeftRightOpt(
				m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.markets.equities"), max(innerW-toolsW-1, 8), m.Theme.ASCII)),
				m.Theme.Badge.Render(secPill)+" "+m.Theme.Muted.Render(sortPill),
				innerW,
				m.Theme.ASCII,
			)
			secW := ansi.StringWidth(secPill)
			sortW := ansi.StringWidth(sortPill)
			secX := 2 + innerW - toolsW
			sortX := secX + secW + 1
			titleY := topY + 2
			m.addHit(secX, titleY, min(secX+secW-1, 2+innerW-1), titleY, func(mod *Model) tea.Cmd {
				_, cmd := mod.handleMarketsKey("h")
				return cmd
			})
			m.addHit(sortX, titleY, min(sortX+sortW-1, 2+innerW-1), titleY, func(mod *Model) tea.Cmd {
				_, cmd := mod.handleMarketsKey("y")
				return cmd
			})
		}
		hasPinnedFooter := innerH >= 11 && len(visEq) > 0
		footerH := 0
		if hasPinnedFooter {
			footerH = 4
		}
		bodyH := max(innerH-1-footerH, 3)
		if len(visEq) > 0 {
			m.MarketCursor = kit.ClampInt(m.MarketCursor, 0, len(visEq)-1)
		} else {
			m.MarketCursor = 0
		}

		renderEqTable := func(w int) ([]string, []PaneHit) {
			if len(visEq) == 0 {
				return WrapStyledLines(kit.PickLang(ru, "No equities match sector filter [H].", "Нет акций в выбранном секторе [H]."), w, m.Theme.Muted), nil
			}
			sparkW := 10
			if w < 54 {
				sparkW = 8
			}
			deltaHdr := kit.PickLang(ru, "Δ", "Изм.")
			if !ru && m.Theme.ASCII {
				deltaHdr = "d"
			}
			headers := []string{
				kit.PickLang(ru, "Ticker", "Индекс"),
				kit.PickLang(ru, "Price", "Цена"),
				kit.PickLang(ru, "Trend", "Тренд"),
				deltaHdr,
				kit.PickLang(ru, "Qty", "Шт."),
			}
			rows := make([][]string, len(visEq))
			for i, eq := range visEq {
				prefix := "  "
				if !m.MarketsFocusBonds && i == m.MarketCursor {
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
				nameCap := max(w-26-sparkW, 12)
				nameCol := TruncateTail(prefix+eq.Name, nameCap, m.Theme.ASCII)
				rows[i] = []string{nameCol, priceStr, spark, deltaStr, ownStr}
			}
			tbl := NewBorderlessTable(headers, rows, w, m.Theme, map[int]bool{1: true, 3: true, 4: true}, func(row, col int) lipgloss.Style {
				if !m.MarketsFocusBonds && row == m.MarketCursor {
					return m.Theme.Selected
				}
				if row >= 0 && row < len(visEq) {
					d := visEq[row].DeltaPct
					if col == 2 || col == 3 {
						if d > 0.05 {
							return m.Theme.Positive
						}
						if d < -0.05 {
							return m.Theme.Negative
						}
						if col == 2 {
							return m.Theme.Badge
						}
						return m.Theme.Muted
					}
					if d > 0.05 {
						return m.Theme.Value
					}
				}
				return m.Theme.Muted
			})
			tLines := strings.Split(tbl, "\n")
			var hits []PaneHit
			if w >= 32 {
				for i := range visEq {
					lineIdx := 2 + i
					if lineIdx < len(tLines) {
						idxCopy := i
						hits = append(hits, PaneHit{
							LineIdx: lineIdx, X1: 0, X2: w - 1,
							Target: func(mod *Model) tea.Cmd {
								mod.MarketsFocusBonds = false
								mod.MarketCursor = idxCopy
								return nil
							},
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
		if !m.MarketsFocusBonds && innerW >= 32 && len(visEq) > 0 && bodyH > 2 {
			reqOff = m.ensureCursorVisible("markets_equities", m.MarketCursor, targetLine, targetLine, bodyH)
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
		out := append([]string{titleLine}, strings.Split(rendered, "\n")...)
		if hasPinnedFooter {
			ch := m.cachedCharacter()
			eq := visEq[m.MarketCursor]
			posStyle := m.Theme.Muted
			posValStr := fmt.Sprintf("0 (%s)", m.formatMoney(0, eq.Currency))
			if eq.OwnedMillis > 0 {
				posStyle = m.Theme.Value
				qtyStr := fmt.Sprintf("%.1f", float64(eq.OwnedMillis)/1000.0)
				if eq.OwnedMillis%1000 == 0 {
					qtyStr = fmt.Sprintf("%d", eq.OwnedMillis/1000)
				}
				ownedVal := kernel.Amount(math.Round(float64(eq.Price) * float64(eq.OwnedMillis) / 1000.0))
				posValStr = fmt.Sprintf("%s (%s)", qtyStr, m.formatMoney(ownedVal, eq.Currency))
			}
			selLbl := kit.PickLang(ru, "Selected: ", "Выбрано: ")
			posLbl := kit.PickLang(ru, " · Pos: ", " · Поз.: ")
			nameBudget := max(innerW-ansi.StringWidth(selLbl)-ansi.StringWidth(posLbl)-ansi.StringWidth(posValStr), 8)
			line1 := ClampLine(
				m.Theme.Label.Render(selLbl)+
					m.Theme.Badge.Render(TruncateTail(eq.Name, nameBudget, m.Theme.ASCII))+
					m.Theme.Label.Render(posLbl)+
					posStyle.Render(posValStr),
				innerW,
			)
			line2 := ClampLine(
				m.Theme.Label.Render(kit.PickLang(ru, "Div Yield: ", "Див. дох.: "))+
					m.Theme.Positive.Render(fmt.Sprintf("%.1f%%", eq.DividendYieldPct))+
					m.Theme.Label.Render(kit.PickLang(ru, " · Vol: ", " · Волат.: "))+
					m.Theme.Value.Render(fmt.Sprintf("%.0f%%", eq.Volatility*100.0))+
					m.Theme.Label.Render(kit.PickLang(ru, " · Beta: ", " · Бета: "))+
					m.Theme.Badge.Render(fmt.Sprintf("%.2f", eq.Beta)),
				innerW,
			)
			var line3 string
			switch {
			case ch.SBLOCUsedLocal > 0 || ch.SBLOCLimitLocal > 0:
				creditSt := m.Theme.Badge
				if ch.SBLOCLTVPct >= 55 {
					creditSt = m.Theme.Warning
				}
				if ru {
					line3 = ClampLine(
						m.Theme.Label.Render("Кредит под залог: ")+
							creditSt.Render(fmt.Sprintf("%s/%s (долг %.0f%%)", ch.SBLOCUsedText, ch.SBLOCLimitText, ch.SBLOCLTVPct)),
						innerW,
					)
				} else {
					line3 = ClampLine(
						m.Theme.Label.Render("SBLOC: ")+
							creditSt.Render(fmt.Sprintf("%s/%s (LTV %.0f%%)", ch.SBLOCUsedText, ch.SBLOCLimitText, ch.SBLOCLTVPct)),
						innerW,
					)
				}
			case eq.FounderLockupLeft > 0:
				line3 = ClampLine(
					m.Theme.Label.Render(kit.PickLang(ru, "Founder lockup: ", "Блокировка основателя: "))+
						m.Theme.Warning.Render(sim.FormatHumanDuration(eq.FounderLockupLeft, m.Lang)),
					innerW,
				)
			default:
				line3 = ClampLine(
					m.Theme.Label.Render(kit.PickLang(ru, "Auto-Invest: ", "Автоинвест: "))+
						m.Theme.Badge.Render(m.autoInvestRuleSummary(ru))+
						m.Theme.Label.Render(kit.PickLang(ru, " · Size: ", " · Объём: "))+
						m.Theme.Value.Render(buySz),
					innerW,
				)
			}
			out = append(out, m.Theme.RuleLine(innerW), line1, line2, line3)
		}
		return out, relHits, maxOff, bodyH
	}

	buildBonds := func(innerW, innerH int) ([]string, []clickRegion, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.markets.bonds"), innerW, m.Theme.ASCII))
		bodyH := max(innerH-1, 1)
		if len(mkts.Bonds) > 0 {
			m.BondCursor = kit.ClampInt(m.BondCursor, 0, len(mkts.Bonds)-1)
		} else {
			m.BondCursor = 0
		}
		detailLineIdx := -1
		buildBody := func(w int) ([]string, []PaneHit) {
			var b []string
			var hits []PaneHit
			if len(mkts.Bonds) > 0 {
				headers := []string{
					kit.PickLang(ru, "Country", "Страна"),
					fmt.Sprintf("%s %s", kit.PickLang(ru, "Yield", "Дох."), tenorLbl),
					kit.PickLang(ru, "MtM Val", "Оценка"),
				}
				rows := make([][]string, len(mkts.Bonds))
				for i, bd := range mkts.Bonds {
					mark := "  "
					if m.MarketsFocusBonds && i == m.BondCursor {
						mark = "> "
					}
					yShow := bd.LiveYield5Y
					switch tenor {
					case 12:
						if bd.LiveYield1Y > 0 {
							yShow = bd.LiveYield1Y
						}
					case 120:
						if bd.LiveYield10Y > 0 {
							yShow = bd.LiveYield10Y
						}
					}
					if yShow <= 0 {
						yShow = bd.PolicyRate
					}
					valShow := bd.OwnedMarketValue
					if valShow <= 0 {
						valShow = bd.OwnedPrincipal
					}
					rows[i] = []string{
						TruncateTail(mark+bd.CountryName, max(w-20, 10), m.Theme.ASCII),
						fmt.Sprintf("%.1f%%", yShow*100.0),
						m.formatMoney(valShow, bd.Currency),
					}
				}
				curTick := m.stateSummary().Tick
				tbl := NewBorderlessTable(headers, rows, w, m.Theme, map[int]bool{1: true, 2: true}, func(row, col int) lipgloss.Style {
					if m.MarketsFocusBonds && row == m.BondCursor {
						return m.Theme.Selected
					}
					if row >= 0 && row < len(mkts.Bonds) {
						bd := mkts.Bonds[row]
						if col == 1 {
							if bd.MoratoriumUntilTick > curTick || bd.HaircutCount > 0 {
								return m.Theme.Warning
							}
							return m.Theme.Positive
						}
						if col == 2 {
							if bd.OwnedPrincipal > 0 {
								if bd.OwnedMarketValue > bd.OwnedPrincipal {
									return m.Theme.Positive
								}
								if bd.OwnedMarketValue < bd.OwnedPrincipal {
									return m.Theme.Negative
								}
							}
							return m.Theme.Value
						}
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
								Target: func(mod *Model) tea.Cmd {
									mod.MarketsFocusBonds = true
									mod.BondCursor = idxCopy
									return nil
								},
							})
						}
					}
				}
				if m.BondCursor < len(mkts.Bonds) && mkts.Bonds[m.BondCursor].OwnedPrincipal > 0 {
					sb := mkts.Bonds[m.BondCursor]
					nowTick := m.stateSummary().Tick
					remMo := 0
					if sb.MaturityTick > nowTick {
						remMo = int(sb.MaturityTick - nowTick)
					}
					detail := fmt.Sprintf("%s · %s %.1f%% · %s %s",
						formatBondTenorLabel(sb.TenorMonths, ru),
						kit.PickLang(ru, "Cpn", "Купон"), sb.CouponRate*100.0,
						kit.PickLang(ru, "Face", "Ном."), m.formatMoney(sb.OwnedPrincipal, sb.Currency))
					if remMo > 0 {
						detail += " · " + sim.FormatHumanDuration(remMo, m.Lang)
					}
					st := m.Theme.Muted
					if sb.MoratoriumUntilTick > nowTick {
						detail += kit.PickLang(ru, " · MORATORIUM", " · МОРАТОРИЙ")
						st = m.Theme.Negative
					} else if sb.HaircutCount > 0 {
						detail += fmt.Sprintf(kit.PickLang(ru, " · Haircut x%d", " · Списание x%d"), sb.HaircutCount)
						st = m.Theme.Warning
					}
					detailLineIdx = len(b)
					b = append(b, RenderWrappedKV(m.tr("ui.markets.tenor"), detail, w, m.Theme.Label, st)...)
				}
			}

			nowTick := m.stateSummary().Tick
			b = append(b, "", m.Theme.SectionHeader.Render(TruncateTail(kit.PickLang(ru, "Fixed-Term Deposits", "Срочные вклады"), w, m.Theme.ASCII)))
			cdTenorLbl := formatCDTenorLabel(m.selectedCDTenor(), ru)
			cdOpenBtn := kit.PickLang(ru, "[D: Open CD]", "[D: Вклад]")
			cdTenorBtn := fmt.Sprintf("[K: %s]", cdTenorLbl)
			cdRedeemBtn := kit.PickLang(ru, "[R: Redeem]", "[R: Закрыть]")
			if w < 38 {
				cdOpenBtn = kit.PickLang(ru, "[D: CD]", "[D: Вкл.]")
				cdRedeemBtn = kit.PickLang(ru, "[R: Red.]", "[R: Закр.]")
			}
			hasDep := len(mkts.Deposits) > 0
			cdRedeemSt := m.Theme.Locked
			if hasDep {
				cdRedeemSt = m.Theme.Warning
			} else {
				cdRedeemBtn = disabledBtnLabel(cdRedeemBtn)
			}
			cdSep := " "
			cdHintIdx := len(b)
			cdHintStr := ClampLine(
				m.Theme.Badge.Render(cdOpenBtn)+cdSep+
					m.Theme.Positive.Render(cdTenorBtn)+cdSep+
					cdRedeemSt.Render(cdRedeemBtn),
				w,
			)
			b = append(b, cdHintStr)
			cdSepW := ansi.StringWidth(cdSep)
			cx := 0
			ow := ansi.StringWidth(cdOpenBtn)
			if cx < w {
				hits = append(hits, PaneHit{
					LineIdx: cdHintIdx, X1: cx, X2: min(cx+ow-1, w-1),
					Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleMarketsKey("d"); return cmd },
				})
			}
			cx += ow + cdSepW
			kw := ansi.StringWidth(cdTenorBtn)
			if cx < w {
				hits = append(hits, PaneHit{
					LineIdx: cdHintIdx, X1: cx, X2: min(cx+kw-1, w-1),
					Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleMarketsKey("k"); return cmd },
				})
			}
			cx += kw + cdSepW
			rw := ansi.StringWidth(cdRedeemBtn)
			if hasDep && cx < w {
				hits = append(hits, PaneHit{
					LineIdx: cdHintIdx, X1: cx, X2: min(cx+rw-1, w-1),
					Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleMarketsKey("r"); return cmd },
				})
			}
			if len(mkts.CDQuotes) > 0 {
				qParts := make([]string, 0, len(mkts.CDQuotes))
				for _, q := range mkts.CDQuotes {
					qParts = append(qParts, fmt.Sprintf("%s %.1f%%", formatCDTenorLabel(q.TenorMonths, ru), q.AnnualRate*100.0))
				}
				b = append(b, WrapStyledLines(strings.Join(qParts, " · "), w, m.Theme.Muted)...)
			}
			if len(mkts.Deposits) == 0 {
				b = append(b, WrapStyledLines(kit.PickLang(ru, "No active fixed deposits.", "Нет активных срочных вкладов."), w, m.Theme.Muted)...)
			} else {
				cdLabel := kit.PickLang(ru, "Term CD", "Вклад")
				for _, dep := range mkts.Deposits {
					rem := kit.PickLang(ru, "Matured", "Завершён")
					if dep.MaturityTick > nowTick {
						rem = sim.FormatHumanDuration(int(dep.MaturityTick-nowTick), m.Lang)
					}
					depVal := fmt.Sprintf("%s · %.1f%% · %s (%s)", m.formatMoney(dep.Principal, dep.Currency), dep.AnnualRate*100.0, formatCDTenorLabel(dep.TenorMonths, ru), rem)
					b = append(b, RenderWrappedKV(cdLabel, depVal, w, m.Theme.Label, m.Theme.Positive)...)
				}
			}
			if mkts.OffshoreBalanceUSD > 0 {
				b = append(b, "", m.Theme.SectionHeader.Render(TruncateTail(kit.PickLang(ru, "Offshore Banking", "Офшорный банкинг"), w, m.Theme.ASCII)))
				offVal := m.formatMoney(mkts.OffshoreBalanceUSD, kernel.ReserveCurrency)
				offSt := m.Theme.Muted
				if mkts.OffshorePrivateBankEligible {
					offVal += fmt.Sprintf(" · %.1f%%", mkts.OffshoreAnnualRate*100.0)
					offSt = m.Theme.Positive
				} else {
					offVal += kit.PickLang(ru, " (min $500K)", " (от $500 тыс.)")
				}
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Private Bank", "Частный банк"), offVal, w, m.Theme.Label, offSt)...)
			}

			b = append(b, "", m.Theme.SectionHeader.Render(TruncateTail(kit.PickLang(ru, "Private Markets (Angel & VC)", "Частные рынки (Ангел и венчур)"), w, m.Theme.ASCII)))
			accTxt := kit.PickLang(ru, "Locked (<$250K)", "Нужно $250 тыс.")
			if mkts.AngelAccredited {
				accTxt = kit.PickLang(ru, "Accredited", "Доступен")
			}
			qualTxt := kit.PickLang(ru, "Locked (<$1M)", "Нужно $1 млн")
			if mkts.LPQualified {
				qualTxt = kit.PickLang(ru, "Qualified", "Доступен")
			}
			gateLine := fmt.Sprintf(kit.PickLang(ru,
				"Angel: %s · VC/PE LP: %s · Investor Net: %d",
				"Ангел: %s · Фонды: %s · Инвест. связи: %d"),

				accTxt, qualTxt, mkts.InvestorContactCount)
			b = append(b, WrapStyledLines(gateLine, w, m.Theme.Muted)...)

			pmNextBtn := kit.PickLang(ru, "[N: Next Deal]", "[N: Сделка]")
			pmAngBtn := kit.PickLang(ru, "[U: Angel]", "[U: Ангел]")
			pmLPBtn := kit.PickLang(ru, "[G: VC LP]", "[G: В фонд]")
			if w < 38 {
				pmNextBtn = kit.PickLang(ru, "[N:Deal]", "[N:След.]")
				pmAngBtn = kit.PickLang(ru, "[U:Ang]", "[U:Анг.]")
				pmLPBtn = kit.PickLang(ru, "[G:LP]", "[G:Фонд]")
			}
			pmSep := " "
			pmHintIdx := len(b)
			angSt := m.Theme.Locked
			if mkts.AngelAccredited && len(mkts.AngelOffers) > 0 {
				angSt = m.Theme.Positive
			} else {
				pmAngBtn = disabledBtnLabel(pmAngBtn)
			}
			lpSt := m.Theme.Locked
			if mkts.LPQualified && len(mkts.LPOffers) > 0 {
				lpSt = m.Theme.Badge
			} else {
				pmLPBtn = disabledBtnLabel(pmLPBtn)
			}
			b = append(b, ClampLine(m.Theme.Badge.Render(pmNextBtn)+pmSep+angSt.Render(pmAngBtn)+pmSep+lpSt.Render(pmLPBtn), w))
			pmSepW := ansi.StringWidth(pmSep)
			px := 0
			pnw := ansi.StringWidth(pmNextBtn)
			if px < w {
				hits = append(hits, PaneHit{
					LineIdx: pmHintIdx, X1: px, X2: min(px+pnw-1, w-1),
					Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleMarketsKey("n"); return cmd },
				})
			}
			px += pnw + pmSepW
			paw := ansi.StringWidth(pmAngBtn)
			if px < w {
				hits = append(hits, PaneHit{
					LineIdx: pmHintIdx, X1: px, X2: min(px+paw-1, w-1),
					Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleMarketsKey("u"); return cmd },
				})
			}
			px += paw + pmSepW
			plw := ansi.StringWidth(pmLPBtn)
			if px < w {
				hits = append(hits, PaneHit{
					LineIdx: pmHintIdx, X1: px, X2: min(px+plw-1, w-1),
					Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleMarketsKey("g"); return cmd },
				})
			}
			if len(mkts.AngelOffers) > 0 {
				off := mkts.AngelOffers[kit.ClampInt(m.PrivateDealCursor, 0, len(mkts.AngelOffers)-1)]
				aMeta := m.trParams("ui.tui.angel_row_meta", map[string]kernel.ParamValue{
					"Min": kernel.StrParam(off.MinTicketText),
					"Dur": kernel.StrParam(fmt.Sprintf("%d%s", off.MaturityMonths, m.tr("ui.tui.month_short"))),
				})
				aVal := fmt.Sprintf("%s (%s) · %s", off.DealName, off.SectorText, aMeta)
				if off.InvestorEdge > 0 {
					aVal += fmt.Sprintf(" (+%.0f%%)", off.InvestorEdge*100)
				}
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Angel Deal", "Ангел-сделка"), aVal, w, m.Theme.Label, angSt)...)
			}
			if len(mkts.LPOffers) > 0 {
				lp := mkts.LPOffers[kit.ClampInt(m.PrivateDealCursor, 0, len(mkts.LPOffers)-1)]
				lpVal := fmt.Sprintf("%s · %s · Min %s · %dy", lp.FundName, lp.StrategyText, lp.MinCommitText, lp.LockupMonths/12)
				if ru {
					lpVal = fmt.Sprintf("%s · %s · Мин %s · %dг", lp.FundName, lp.StrategyText, lp.MinCommitText, lp.LockupMonths/12)
				}
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Fund Offer", "Фонд инв."), lpVal, w, m.Theme.Label, lpSt)...)
			}
			for _, ag := range mkts.ActiveAngels {
				remTxt := ag.StatusText
				if ag.MonthsLeft > 0 {
					remTxt = fmt.Sprintf("%s (%s)", ag.StatusText, sim.FormatHumanDuration(ag.MonthsLeft, m.Lang))
				}
				b = append(b, RenderWrappedKV(ag.DealName, fmt.Sprintf("%s · %s", ag.InvestedText, remTxt), w, m.Theme.Label, m.Theme.Positive)...)
			}
			for _, lp := range mkts.ActiveLPs {
				lpLine := fmt.Sprintf("%s: %s · %s %s",
					kit.PickLang(ru, "NAV", "Чист. ст-ть"), lp.NAVText,
					kit.PickLang(ru, "Dist", "Выпл."), lp.DistributedText)
				if lp.MonthsLeft > 0 {
					lpLine += fmt.Sprintf(" (%s)", sim.FormatHumanDuration(lp.MonthsLeft, m.Lang))
				}
				b = append(b, RenderWrappedKV(lp.FundName, lpLine, w, m.Theme.Label, m.Theme.Positive)...)
			}

			b = append(b, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("hud.debt"), w, m.Theme.ASCII)))
			if len(mkts.Debts) == 0 {
				b = append(b, WrapStyledLines(kit.PickLang(ru, "No active debts.", "Нет активных долгов."), w, m.Theme.Muted)...)
			} else {
				perMo := kit.PickLang(ru, "/month", "/мес.")
				for _, d := range mkts.Debts {
					line := m.formatMoney(d.MonthlyAmt, d.Currency) + perMo
					if d.Arrears > 0 {
						line += fmt.Sprintf(" (%s %s)", kit.PickLang(ru, "past due", "просрочка"), m.formatMoney(d.Arrears, d.Currency))
					}
					kindLbl := d.KindLabel
					if kindLbl == "" {
						kindLbl = d.Kind
					}
					b = append(b, RenderWrappedKV(kindLbl, line, w, m.Theme.Label, m.Theme.Warning)...)
				}
			}
			return b, hits
		}

		body, hits := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body, hits = buildBody(innerW - 1)
		}
		bondOff := m.paneOffset("markets_bonds")
		if m.MarketsFocusBonds && len(mkts.Bonds) > 0 && bodyH > 2 {
			rowTop := 2 + m.BondCursor
			rowBot := rowTop
			if detailLineIdx >= rowBot && detailLineIdx-rowTop+1 <= bodyH {
				rowBot = detailLineIdx
			}
			bondOff = m.ensureCursorVisible("markets_bonds", m.BondCursor, rowTop, rowBot, bodyH)
		}
		rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "markets_bonds",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Hits:     hits,
			Offset:   bondOff,
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("markets_bonds", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), relHits, maxOff
	}

	if compact {
		topH := max(panelH*62/100, 6)
		botH := max(panelH-topH, 5)
		innerW := max(width-4, 20)
		eqH := max(topH-2, 4)
		bH := max(botH-2, 3)
		eqLines, eqRelHits, eqMaxOff, eqPaneH := buildEquities(innerW, eqH)
		bLines, bRelHits, bMaxOff := buildBonds(innerW, bH)
		m.registerPaneHits(2, topY+3, eqRelHits)
		m.registerPaneRect("markets_equities", 2, topY+3, width-3, topY+2+eqPaneH, eqMaxOff)
		bOriginY := topY + 1 + topH + 2
		m.registerPaneHits(2, bOriginY, bRelHits)
		m.registerPaneRect("markets_bonds", 2, bOriginY, width-3, topY+1+topH+bH, bMaxOff)
		topBox := m.Theme.RenderPanel(width-2, eqH, strings.Join(eqLines, "\n"))
		botBox := m.Theme.RenderPanel(width-2, bH, strings.Join(bLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 62 / 100
	rightW := width - leftW - 1
	innerH := max(panelH-2, 4)
	eqLines, eqRelHits, eqMaxOff, eqPaneH := buildEquities(leftW-4, innerH)
	bLines, bRelHits, bMaxOff := buildBonds(rightW-4, innerH)
	m.registerPaneHits(2, topY+3, eqRelHits)
	m.registerPaneRect("markets_equities", 2, topY+3, leftW-3, topY+2+eqPaneH, eqMaxOff)
	m.registerPaneHits(leftW+3, topY+3, bRelHits)
	m.registerPaneRect("markets_bonds", leftW+3, topY+3, width-3, topY+1+innerH, bMaxOff)
	leftBox := m.Theme.RenderPanel(leftW-2, innerH, strings.Join(eqLines, "\n"))
	rightBox := m.Theme.RenderPanel(rightW-2, innerH, strings.Join(bLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

// RenderCareerTab renders the clean full-width Career, Education, Resume, Research/IP, and Owned Gear view
// (RTM #44: permanent "Job Search Results" box removed; active vacancies browse on-demand via [B]/[H] Job Search Modal).
func (m *Model) RenderCareerTab(ch sim.CharacterView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	const topY = 4
	hud := m.cachedHUD()

	canEnroll := ch.EnrolledDegree == ""
	canRetire := ch.AgeYears >= 55

	var jobsBtn, degBtn, licBtn, lifeBtn, penBtn, resBtn, hobBtn, colaBtn, unionBtn, resignBtn, retBtn string
	sep := "  "
	if compact {
		sep = " "
		jobsBtn = kit.PickLang(ru, "[H: Jobs]", "[H: Вакансии]")
		if len(ch.Careers) > 0 {
			jobsBtn = fmt.Sprintf(kit.PickLang(ru, "[H: Jobs (%d)]", "[H: Вакансии (%d)]"), len(ch.Careers))
		}
		degBtn = kit.PickLang(ru, "[U: Study]", "[U: Вуз]")
		if ch.EnrolledDegree != "" {
			degBtn = kit.PickLang(ru, "[U: Study*]", "[U: Учёба]")
		}
		licBtn = kit.PickLang(ru, "[L: Certs]", "[L: Лиц.]")
		lifeBtn = kit.PickLang(ru, "[S: Life]", "[S: Быт]")
		penBtn = kit.PickLang(ru, "[P:Pen]", "[P:Пен]")
		resBtn = kit.PickLang(ru, "[Y:Sci]", "[Y:Нау]")
		hobBtn = kit.PickLang(ru, "[O:Hob]", "[O:Хоб]")
		if ch.Employed {
			colaBtn = kit.PickLang(ru, "[N: COLA]", "[N: Индекс.]")
		}
		if ch.AgeYears >= 18 {
			unionBtn = kit.PickLang(ru, "[G: Union]", "[G: Союз]")
		}
		if ch.Employed {
			resignBtn = kit.PickLang(ru, "[R: Quit]", "[R: Уйти]")
		}
		if canRetire {
			retBtn = kit.PickLang(ru, "[X: Ret]", "[X: Пенсия]")
		}
	} else {
		jobsBtn = kit.PickLang(ru, "[H: Browse Jobs / Hunt]", "[H: Поиск работы и вакансии]")
		if len(ch.Careers) > 0 {
			jobsBtn = fmt.Sprintf(kit.PickLang(ru, "[H: Browse Jobs (%d)]", "[H: Вакансии (%d)]"), len(ch.Careers))
		}
		degBtn = kit.PickLang(ru, "[U: Study Degree]", "[U: Диплом/Вуз]")
		if ch.EnrolledDegree != "" {
			degBtn = kit.PickLang(ru, "[U: Studying]", "[U: Идёт учёба]")
		}
		licBtn = m.tr("ui.career.licenses_btn")
		lifeBtn = kit.PickLang(ru, "[S: Lifestyle]", "[S: Уровень жизни]")
		penBtn = "[" + m.tr("ui.career.pension_btn") + "]"
		resBtn = kit.PickLang(ru, "[Y: Research]", "[Y: Наука]")
		hobBtn = kit.PickLang(ru, "[O: Hobbies]", "[O: Хобби]")
		if ch.Employed {
			colaBtn = kit.PickLang(ru, "[N: COLA Raise]", "[N: Индексация]")
		}
		if ch.AgeYears >= 18 {
			if ch.UnionActive {
				unionBtn = kit.PickLang(ru, "[G: Union*]", "[G: Профсоюз*]")
			} else {
				unionBtn = kit.PickLang(ru, "[G: Union]", "[G: Профсоюз]")
			}
		}
		if ch.Employed {
			resignBtn = kit.PickLang(ru, "[R: Resign]", "[R: Уволиться]")
		}
		if canRetire {
			retBtn = kit.PickLang(ru, "[X: Retire]", "[X: Пенсия]")
		} else if !ch.Employed {
			retBtn = kit.PickLang(ru, "[X: Retire 55+]", "[X: Пенсия 55+]")
		}
	}

	jobsStyle := m.Theme.Positive
	if ch.NotSeekingJob {
		jobsStyle = m.Theme.Muted
	}
	degStyle := m.Theme.Badge
	if !canEnroll {
		degStyle = m.Theme.Locked
		degBtn = disabledBtnLabel(degBtn)
	}
	retStyle := m.Theme.Locked
	if canRetire {
		retStyle = m.Theme.Warning
	} else if retBtn != "" {
		retBtn = disabledBtnLabel(retBtn)
	}
	colaStyle := m.Theme.Muted
	if ch.COLAAvailable {
		colaStyle = m.Theme.Positive
	}
	unionStyle := m.Theme.Badge
	if ch.UnionActive {
		unionStyle = m.Theme.Positive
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
		{licBtn, "l", m.Theme.Badge, true},
		{lifeBtn, "s", m.Theme.Badge, true},
		{penBtn, "p", m.Theme.Badge, true},
	}
	if colaBtn != "" {
		btns = append(btns, actionBtn{colaBtn, "n", colaStyle, true})
	}
	if unionBtn != "" {
		btns = append(btns, actionBtn{unionBtn, "g", unionStyle, true})
	}
	if resignBtn != "" {
		btns = append(btns, actionBtn{resignBtn, "r", m.Theme.Warning, true})
	}
	if retBtn != "" {
		btns = append(btns, actionBtn{retBtn, "x", retStyle, canRetire})
	}
	btns = append(btns,
		actionBtn{resBtn, "y", m.Theme.Badge, true},
		actionBtn{hobBtn, "o", m.Theme.Badge, true},
	)
	rowWidth := func(sepLen int) int {
		if len(btns) == 0 {
			return 0
		}
		total := (len(btns) - 1) * sepLen
		for _, b := range btns {
			total += ansi.StringWidth(b.text)
		}
		return total
	}
	if !compact && rowWidth(ansi.StringWidth(sep)) > width {
		sep = " "
		if rowWidth(1) > width {
			for idx := range btns {
				switch btns[idx].key {
				case "l":
					btns[idx].text = kit.PickLang(ru, "[L: Licenses]", "[L: Лицензии]")
				case "s":
					btns[idx].text = kit.PickLang(ru, "[S: Life]", "[S: Быт]")
				case "p":
					btns[idx].text = kit.PickLang(ru, "[P:Pen]", "[P:Пен]")
				case "y":
					btns[idx].text = kit.PickLang(ru, "[Y:Sci]", "[Y:Нау]")
				case "o":
					btns[idx].text = kit.PickLang(ru, "[O:Hob]", "[O:Хоб]")
				}
			}
		}
		if rowWidth(1) > width {
			for idx := range btns {
				switch btns[idx].key {
				case "n":
					btns[idx].text = kit.PickLang(ru, "[N: COLA]", "[N: Индекс.]")
				case "g":
					if ch.UnionActive {
						btns[idx].text = kit.PickLang(ru, "[G: Union*]", "[G: Союз*]")
					} else {
						btns[idx].text = kit.PickLang(ru, "[G: Union]", "[G: Союз]")
					}
				}
			}
		}
	}
	sepW := ansi.StringWidth(sep)
	renderedBtns := make([]string, 0, len(btns))
	ax := 0
	for _, b := range btns {
		renderedBtns = append(renderedBtns, b.style.Render(b.text))
		bw := ansi.StringWidth(b.text)
		if b.enabled && ax < width {
			k := b.key
			m.addHit(ax, topY, min(ax+bw-1, width-1), topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleJobsKey(k); return cmd })
		}
		ax += bw + sepW
	}
	hint := ClampLine(strings.Join(renderedBtns, sep), width)

	panelH := max(bodyHeight-1, 8)
	perMo := kit.PickLang(ru, "/month", "/мес.")
	buildProfile := func(innerW, innerH int) ([]string, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.career.profile"), innerW, m.Theme.ASCII))
		bodyH := max(innerH-1, 1)
		buildBody := func(w int) []string {
			var b []string
			grid := []KVItem{
				{Label: kit.PickLang(ru, "Education", "Образование"), Value: fmt.Sprintf("%.0f/100", ch.Education)},
				{Label: kit.PickLang(ru, "Reputation", "Репутация"), Value: fmt.Sprintf("%.0f", ch.Reputation)},
				{Label: kit.PickLang(ru, "Credit", "Кредит"), Value: fmt.Sprintf("%.0f", ch.CreditScore)},
				{Label: kit.PickLang(ru, "Lifestyle", "Уровень жизни"), Value: ch.LifestyleText},
			}
			b = append(b, RenderKVGrid2Col(grid, w, m.Theme.Label, m.Theme.Value)...)
			b = append(b, RenderWrappedKV(
				kit.PickLang(ru, "Tax Country", "Налоги"),
				fmt.Sprintf("%s (%s)", ch.TaxResidencyCountry, ch.ResidencyText),
				w, m.Theme.Label, m.Theme.Value)...)
			b = append(b, RenderWrappedKV(
				kit.PickLang(ru, "Living Costs", "Расходы на жизнь"),
				fmt.Sprintf("%s%s (%s %s + %s %s)",
					m.formatMoney(ch.MonthlyRentLocal+ch.MonthlyLivingLocal, hud.CashCurrency), perMo,
					kit.PickLang(ru, "Rent", "Жильё"), m.formatMoney(ch.MonthlyRentLocal, hud.CashCurrency),
					kit.PickLang(ru, "Daily", "Быт"), m.formatMoney(ch.MonthlyLivingLocal, hud.CashCurrency)),
				w, m.Theme.Label, m.Theme.Value)...)

			if ch.LegalStatus != "" && ch.LegalStatus != "clean" || ch.ComplianceRisk > 0 || ch.OffshoreBalanceUSD > 0 {
				legalVal := fmt.Sprintf("%s (%.0f%%) · %s: %s",
					ch.LegalStatusText, ch.ComplianceRisk,
					kit.PickLang(ru, "Offshore", "Офшор"), m.formatMoney(ch.OffshoreBalanceUSD, kernel.ReserveCurrency))
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Legal", "Право"), legalVal, w, m.Theme.Label, m.Theme.Warning)...)
			}
			if c := m.client(); c != nil {
				if inv := c.QueryInventorLab(m.Lang); inv.TotalCount > 0 {
					invVal := fmt.Sprintf("%d/%d · %s/m", inv.TotalCount, inv.MaxPrototypes, m.formatMoney(inv.MonthlyRoyaltyUSD, kernel.ReserveCurrency))
					b = append(b, RenderWrappedKV(m.tr("modern.vital.driver.bw_inventor_lab"), invVal, w, m.Theme.Label, m.Theme.Badge)...)
				}
				if cs := c.QueryCreativeStudio(m.Lang); cs.Idol.Active || cs.Symphony.Active {
					if cs.Idol.Active {
						idVal := fmt.Sprintf("%s · V%.0f/D%.0f · %d", cs.Idol.StageLabel, cs.Idol.VocalSkill, cs.Idol.DanceSkill, cs.Idol.FanclubSize)
						b = append(b, RenderWrappedKV(m.tr("modern.vital.driver.bw_idol_career"), idVal, w, m.Theme.Label, m.Theme.Badge)...)
					}
					if cs.Symphony.Active {
						symVal := fmt.Sprintf("%s (%s)", cs.Symphony.ChairLabel, cs.Symphony.TierLabel)
						b = append(b, RenderWrappedKV(m.tr("modern.vital.driver.bw_symphony"), symVal, w, m.Theme.Label, m.Theme.Positive)...)
					}
				}
				if sp := c.QuerySportsCareer(m.Lang); sp.Active || sp.Retired || sp.BoardGames != nil || sp.FavoriteClub != nil || sp.OlympicGold+sp.OlympicSilver+sp.OlympicBronze > 0 {
					if sp.Active || sp.Retired {
						spVal := fmt.Sprintf("%s #%d · %d-%d · %d★", sp.DisciplineLabel, sp.DivisionRank, sp.Wins, sp.Losses, sp.ChampionshipTitles)
						if sp.ProTeamLeagueLabel != "" {
							spVal += " · " + sp.ProTeamLeagueLabel
						}
						if sp.BeltDanLabel != "" {
							spVal += " · " + sp.BeltDanLabel
						}
						b = append(b, RenderWrappedKV(m.tr("modern.vital.driver.bw_sports_career"), spVal, w, m.Theme.Label, m.Theme.Positive)...)
					}
					if sp.OlympicGold+sp.OlympicSilver+sp.OlympicBronze > 0 {
						olVal := m.trParams("ui.tui.medals_gsb", map[string]kernel.ParamValue{
							"G": kernel.IntParam(int64(sp.OlympicGold)),
							"S": kernel.IntParam(int64(sp.OlympicSilver)),
							"B": kernel.IntParam(int64(sp.OlympicBronze)),
						})
						if sp.OlympicPensionMonthlyUSD > 0 {
							olVal += " · " + m.formatMoney(sp.OlympicPensionMonthlyUSD, kernel.ReserveCurrency) + perMo
						}
						b = append(b, RenderWrappedKV(m.tr("modern.cmd.compete_olympics"), olVal, w, m.Theme.Label, m.Theme.Positive)...)
					}
					if sp.BoardGames != nil && (sp.BoardGames.ChessElo > 0 || sp.BoardGames.GoRank != "") {
						var bgParts []string
						if sp.BoardGames.ChessElo > 0 {
							bgParts = append(bgParts, m.trParams("ui.tui.chess_elo", map[string]kernel.ParamValue{
								"Elo":   kernel.IntParam(int64(sp.BoardGames.ChessElo)),
								"Title": kernel.StrParam(sp.BoardGames.ChessTitle),
							}))
						}
						if sp.BoardGames.GoRank != "" {
							bgParts = append(bgParts, m.tr("ui.tui.go_prefix")+" "+sp.BoardGames.GoRank)
						}
						b = append(b, RenderWrappedKV(m.tr("modern.cmd.compete_board_tournament"), strings.Join(bgParts, " · "), w, m.Theme.Label, m.Theme.Badge)...)
					}
					if sp.FavoriteClub != nil && sp.FavoriteClub.ClubID != "" {
						fcVal := fmt.Sprintf("%s · %d", strings.ToUpper(sp.FavoriteClub.ClubID), sp.FavoriteClub.MatchesAttended)
						b = append(b, RenderWrappedKV(m.tr("modern.cmd.adopt_favorite_club"), fcVal, w, m.Theme.Label, m.Theme.Value)...)
					}
				}
			}
			if ch.EnrolledDegreeText != "" && ch.DegreeMonthsLeft > 0 {
				studyLine := fmt.Sprintf("%s (%s)", enrolledStudyLabel(ch), sim.FormatHumanDuration(ch.DegreeMonthsLeft, m.Lang))
				if ch.EnrolledStudyModeText != "" {
					studyLine += " · " + ch.EnrolledStudyModeText
				}
				if ch.SemesterExchangeText != "" {
					studyLine += " · " + ch.SemesterExchangeText
				}
				b = append(b, RenderWrappedKV(
					kit.PickLang(ru, "Studying", "Учёба"),
					studyLine,
					w, m.Theme.Label, m.Theme.Badge)...)
			} else {
				degText := kit.PickLang(ru, "None", "нет")
				if len(ch.DegreesText) > 0 {
					degText = strings.Join(ch.DegreesText, ", ")
				}
				grantNote := ""
				if ch.HasScholarshipVoucher {
					grantNote = kit.PickLang(ru, " [Grant -100% -> U]", " [Грант -100% -> U]")
				}
				schoolVal := ch.SchoolStatusText
				if ch.SecondaryTrackIDText != "" {
					schoolVal += " · " + ch.SecondaryTrackIDText
				}
				if ch.MagnetSchoolText != "" {
					schoolVal += " (" + ch.MagnetSchoolText + ")"
				}
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "School", "Школа"), schoolVal, w, m.Theme.Label, m.Theme.Value)...)
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Degrees", "Дипломы"), degText+grantNote, w, m.Theme.Label, m.Theme.Badge)...)
			}
			if ch.NationalExamScore > 0 || ch.ExamRetakeMonthsLeft > 0 {
				exVal := fmt.Sprintf("%s: %.0f", ch.NationalExamText, ch.NationalExamScore)
				if ch.ExamRetakeMonthsLeft > 0 {
					exVal += fmt.Sprintf(" · %s (%s)", m.tr("modern.delta.exam_retake"), sim.FormatHumanDuration(ch.ExamRetakeMonthsLeft, m.Lang))
				}
				b = append(b, RenderWrappedKV(m.tr("modern.delta.school_option"), exVal, w, m.Theme.Label, m.Theme.Badge)...)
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
				if ch.RegulatedTrainingSummary != "" {
					b = append(b, RenderWrappedKV(kit.PickLang(ru, "Training", "Подготовка"), ch.RegulatedTrainingSummary, w, m.Theme.Label, m.Theme.Badge)...)
				}
				if ch.JudicialRestrictionNote != "" {
					b = append(b, RenderWrappedKV(kit.PickLang(ru, "Bench", "Суд"), ch.JudicialRestrictionNote, w, m.Theme.Label, m.Theme.Warning)...)
				}
				if ch.SuspendedCredentialsNote != "" {
					b = append(b, RenderWrappedKV(kit.PickLang(ru, "License", "Лицензия"), ch.SuspendedCredentialsNote, w, m.Theme.Label, m.Theme.Warning)...)
				}
				colaSt := m.Theme.Muted
				colaVal := fmt.Sprintf("%+.1f%%", ch.COLAGapPct)
				if ch.COLACooldownMonths > 0 {
					colaVal += fmt.Sprintf(" (%s)", sim.FormatHumanDuration(ch.COLACooldownMonths, m.Lang))
				} else if ch.COLAAvailable {
					colaSt = m.Theme.Positive
					colaVal += kit.PickLang(ru, " · Ready [N]", " · Готово [N]")
				} else {
					colaVal += kit.PickLang(ru, " (<3%)", " (<3%)")
				}
				b = append(b, RenderWrappedKV(m.tr("ui.career.cola"), colaVal, w, m.Theme.Label, colaSt)...)
			} else if ch.OwnedBusinessCount > 0 {
				ownerTxt := m.client().RenderTextRef(m.Lang, kernel.NewTextRef("modern.career.business_owner", map[string]kernel.ParamValue{
					"Count": kernel.IntParam(int64(ch.OwnedBusinessCount)),
				}))
				b = append(b, RenderRailCard(ownerTxt, nil, w, m.Theme.RailPositive, m.Theme.Positive, m.Theme.ASCII)...)
			} else if ch.NotSeekingJob {
				notSeekTxt := m.client().RenderTextRef(m.Lang, kernel.NewTextRef("modern.career.not_seeking", nil))
				b = append(b, RenderRailCard(notSeekTxt, nil, w, m.Theme.ScrollRail, m.Theme.Muted, m.Theme.ASCII)...)
			} else {
				b = append(b, RenderRailCard(m.tr("ui.career.unemployed"), nil, w, m.Theme.RailWarning, m.Theme.Warning, m.Theme.ASCII)...)
			}

			if ch.PublicationsCount > 0 || ch.PatentsCount > 0 {
				ipVal := fmt.Sprintf(kit.PickLang(ru, "%d papers · %d patents", "%d публ. · %d пат."), ch.PublicationsCount, ch.PatentsCount)
				if ch.HIndex > 0 {
					ipVal += fmt.Sprintf(" · h=%d", ch.HIndex)
				}
				if ch.MonthlyRoyaltyText != "" {
					ipVal += fmt.Sprintf(" · %s%s %s", ch.MonthlyRoyaltyText, perMo, kit.PickLang(ru, "IP", "роялти"))
				}
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Research", "Наука"), ipVal, w, m.Theme.Label, m.Theme.Badge)...)
			}
			if ch.MilitaryServiceMonths > 0 || ch.MilitaryAcademyText != "" {
				var milParts []string
				if ch.MilitaryAcademyText != "" {
					milParts = append(milParts, ch.MilitaryAcademyText)
				}
				if ch.MilitaryServiceMonths > 0 {
					milParts = append(milParts, fmt.Sprintf("%d%s", ch.MilitaryServiceMonths, m.tr("ui.tui.month_short")))
				}
				if ch.MilitaryOfficerGrade > 0 {
					milParts = append(milParts, m.trParams("ui.tui.officer_grade", map[string]kernel.ParamValue{"Grade": kernel.IntParam(int64(ch.MilitaryOfficerGrade))}))
				}
				if ch.MilitaryPensionVested {
					milParts = append(milParts, m.tr("ui.tui.mil_pension_20y"))
				}
				b = append(b, RenderWrappedKV(m.tr("modern.delta.military_academy"), strings.Join(milParts, " · "), w, m.Theme.Label, m.Theme.Positive)...)
			}
			if ch.SeveranceMonthsLeft > 0 {
				b = append(b, RenderWrappedKV(
					kit.PickLang(ru, "Severance", "Пособие"),
					fmt.Sprintf("%s · %s%s", sim.FormatHumanDuration(ch.SeveranceMonthsLeft, m.Lang), ch.SeveranceMonthlyText, perMo),
					w, m.Theme.Label, m.Theme.Badge)...)
			}
			if ch.ActiveInterviewStage != "" {
				b = append(b, RenderWrappedKV(
					kit.PickLang(ru, "Interview", "Интервью"),
					fmt.Sprintf("%s (%s)", ch.ActiveInterviewRole, formatInterviewStageLabel(ch.ActiveInterviewStage, ru)),
					w, m.Theme.Label, m.Theme.Warning)...)
			}
			if ch.AgeYears >= 18 {
				uSt := m.Theme.Muted
				uVal := kit.PickLang(ru, "None", "Нет")
				if ch.UnionActive {
					uSt = m.Theme.Positive
					uVal = fmt.Sprintf("%s · %s", kit.PickLang(ru, "Active", "Состоит"), ch.UnionSectorLabel)
				}
				if ch.UnionDuesText != "" {
					uVal += fmt.Sprintf(" (%s%s) [G]", ch.UnionDuesText, perMo)
				}
				b = append(b, RenderWrappedKV(m.tr("ui.career.union"), uVal, w, m.Theme.Label, uSt)...)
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
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(kit.PickLang(ru, "Resume & Career History", "Опыт работы и резюме"), innerW, m.Theme.ASCII))
		bodyH := max(innerH-1, 1)
		buildBody := func(w int) ([]string, []PaneHit) {
			var b []string
			var hits []PaneHit
			if len(ch.Resume) == 0 {
				b = append(b, WrapStyledLines(kit.PickLang(ru, "No recorded career history yet.", "Опыт работы пока не накоплен."), w, m.Theme.Muted)...)
			} else {
				resItems := make([]string, len(ch.Resume))
				for i, r := range ch.Resume {
					staleNote := ""
					if r.IsStale {
						staleNote = fmt.Sprintf(kit.PickLang(ru, " (gap %s)", " (пауза %s)"), sim.FormatHumanDuration(r.GapMonths, m.Lang))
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
			statusTxt := kit.PickLang(ru, "Job Search: Off", "Поиск работы: Выкл.")
			if ch.JobSearchActive {
				statusTxt = fmt.Sprintf(kit.PickLang(ru, "Job Search: ON (%d open)", "Поиск работы: ВКЛ (%d вак.)"), len(ch.Careers))
			} else if ch.NotSeekingJob {
				statusTxt = kit.PickLang(ru, "Job Search: Not Looking", "Поиск работы: Не ищу")
			}
			ctaBtn := kit.PickLang(ru, "[H: Open Job Search]", "[H: Открыть вакансии]")
			ctaLine := FitWidth(joinLeftRightOpt(m.Theme.Label.Render(statusTxt), m.Theme.Positive.Render(ctaBtn), w, m.Theme.ASCII), w)
			hits = append(hits, PaneHit{
				LineIdx: len(b), X1: 0, X2: w - 1,
				Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleJobsKey("h"); return cmd },
			})
			b = append(b, ctaLine)

			b = append(b, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.career.items"), w, m.Theme.ASCII)))
			if len(ch.OwnedItems) == 0 {
				b = append(b, WrapStyledLines(kit.PickLang(ru, "No gear owned yet.", "Пока нет купленных вещей."), w, m.Theme.Muted)...)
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
		topH := max(panelH*56/100, 7)
		botH := max(panelH-topH, 6)
		innerW := max(width-4, 20)
		pH := max(topH-2, 4)
		rH := max(botH-2, 4)
		pLines, pMaxOff := buildProfile(innerW, pH)
		rLines, rRelHits, rMaxOff := buildResumeAndGear(innerW, rH)
		m.registerPaneRect("career_profile", 2, topY+3, width-3, topY+1+pH, pMaxOff)
		rOriginY := topY + 1 + topH + 2
		m.registerPaneHits(2, rOriginY, rRelHits)
		m.registerPaneRect("career_resume", 2, rOriginY, width-3, topY+1+topH+rH, rMaxOff)
		topBox := m.Theme.RenderPanel(width-2, pH, strings.Join(pLines, "\n"))
		botBox := m.Theme.RenderPanel(width-2, rH, strings.Join(rLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 54 / 100
	rightW := width - leftW - 1
	innerH := max(panelH-2, 4)
	pLines, pMaxOff := buildProfile(leftW-4, innerH)
	rLines, rRelHits, rMaxOff := buildResumeAndGear(rightW-4, innerH)
	m.registerPaneRect("career_profile", 2, topY+3, leftW-3, topY+1+innerH, pMaxOff)
	m.registerPaneHits(leftW+3, topY+3, rRelHits)
	m.registerPaneRect("career_resume", leftW+3, topY+3, width-3, topY+1+innerH, rMaxOff)
	leftBox := m.Theme.RenderPanel(leftW-2, innerH, strings.Join(pLines, "\n"))
	rightBox := m.Theme.RenderPanel(rightW-2, innerH, strings.Join(rLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

// RenderWorldTab renders World Economies, Active Cities, Global 1,116-City Search, and Sandbox-Only Timelines.
func (m *Model) RenderWorldTab(world sim.WorldView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	const topY = 4

	searchBtn := kit.PickLang(ru, "[G: 1,116 Cities]", "[G: 1 116 городов]")
	moveBtn := kit.PickLang(ru, "[R: Move Here]", "[R: Переехать]")
	buyREBtn := kit.PickLang(ru, "[M: Buy RE]", "[M: Недв.]")
	visasBtn := m.tr("ui.world.visas_btn")
	travelBtn := m.tr("ui.tui.world.travel_btn")
	remitBtn := m.tr("ui.tui.world.remit_btn")
	ictBtn := m.tr("ui.world.btn_ict")
	civicBtn := m.tr("ui.world.btn_civic")
	lobbyBtn := kit.PickLang(ru, "[Y: Lobby]", "[Y: Лобби]")
	forkBtn := kit.PickLang(ru, "[K: Fork]", "[K: Ветка]")
	diffBtn := kit.PickLang(ru, "[D: Compare]", "[D: Сравнить]")
	sep := "  "
	calcW := func(s string) int { return ansi.StringWidth(s) }
	rowWidth := func(sepLen int) int {
		n := 8
		wSum := calcW(searchBtn) + calcW(moveBtn) + calcW(buyREBtn) + calcW(visasBtn) + calcW(travelBtn) + calcW(remitBtn) + calcW(ictBtn) + calcW(civicBtn) + calcW(lobbyBtn)
		if m.IsSandboxMode() {
			n += 2
			wSum += calcW(forkBtn) + calcW(diffBtn)
		}
		return wSum + n*sepLen
	}
	if !compact && rowWidth(2) > width {
		sep = " "
		if rowWidth(1) > width {
			searchBtn = kit.PickLang(ru, "[G: Cities]", "[G: Города]")
			buyREBtn = kit.PickLang(ru, "[M: RE]", "[M: Дом]")
			travelBtn = m.tr("ui.tui.world.travel_btn_c")
			remitBtn = m.tr("ui.tui.world.remit_btn_c")
			ictBtn = "[T: ICT]"
			lobbyBtn = kit.PickLang(ru, "[Y: Lob]", "[Y: Лоб]")
			forkBtn = kit.PickLang(ru, "[K:Fk]", "[K:Вт]")
			diffBtn = kit.PickLang(ru, "[D:Df]", "[D:Ср]")
		}
	}
	if compact || rowWidth(1) > width {
		sep = " "
		searchBtn = kit.PickLang(ru, "[G:World]", "[G:Мир]")
		moveBtn = kit.PickLang(ru, "[R:Move]", "[R:Ехать]")
		buyREBtn = kit.PickLang(ru, "[M:RE]", "[M:Дом]")
		visasBtn = kit.PickLang(ru, "[V:Visa]", "[V:Визы]")
		travelBtn = m.tr("ui.tui.world.travel_btn_c")
		remitBtn = m.tr("ui.tui.world.remit_btn_c")
		ictBtn = "[T:ICT]"
		civicBtn = kit.PickLang(ru, "[O:Civ]", "[O:Гос]")
		lobbyBtn = kit.PickLang(ru, "[Y:Lob]", "[Y:Лоб]")
		forkBtn = kit.PickLang(ru, "[K:Fk]", "[K:Вт]")
		diffBtn = kit.PickLang(ru, "[D:Df]", "[D:Ср]")
	}
	m.CityCursor = kit.ClampInt(m.CityCursor, 0, max(len(world.Cities)-1, 0))
	canRelocateSelected := m.CityCursor < len(world.Cities) && !world.Cities[m.CityCursor].IsCurrent && world.Cities[m.CityCursor].EligibleNow
	canRequestSelectedICT := m.CityCursor < len(world.Cities) && !world.Cities[m.CityCursor].IsCurrent && world.Cities[m.CityCursor].CanRequestICT
	selectedISO := ""
	if m.CityCursor >= 0 && m.CityCursor < len(world.Cities) {
		selectedISO = world.Cities[m.CityCursor].CountryISO3
	}
	moveStyle := m.Theme.Positive
	if !canRelocateSelected {
		moveStyle = m.Theme.Locked
	}
	ictStyle := m.Theme.Positive
	if !canRequestSelectedICT {
		ictStyle = m.Theme.Locked
	}
	var bar string
	if m.IsSandboxMode() {
		bar = m.Theme.Badge.Render(searchBtn) + sep + moveStyle.Render(moveBtn) + sep + m.Theme.Badge.Render(buyREBtn) + sep + m.Theme.Badge.Render(visasBtn) + sep + m.Theme.Badge.Render(travelBtn) + sep + m.Theme.Badge.Render(remitBtn) + sep + ictStyle.Render(ictBtn) + sep + m.Theme.Badge.Render(civicBtn) + sep + m.Theme.Badge.Render(lobbyBtn) + sep + m.Theme.Badge.Render(forkBtn) + sep + m.Theme.Muted.Render(diffBtn)
	} else {
		bar = m.Theme.Badge.Render(searchBtn) + sep + moveStyle.Render(moveBtn) + sep + m.Theme.Badge.Render(buyREBtn) + sep + m.Theme.Badge.Render(visasBtn) + sep + m.Theme.Badge.Render(travelBtn) + sep + m.Theme.Badge.Render(remitBtn) + sep + ictStyle.Render(ictBtn) + sep + m.Theme.Badge.Render(civicBtn) + sep + m.Theme.Badge.Render(lobbyBtn)
	}
	hint := ClampLine(bar, width)

	sepW := ansi.StringWidth(sep)
	ax := 0
	sw := ansi.StringWidth(searchBtn)
	if ax < width {
		m.addHit(ax, topY, min(ax+sw-1, width-1), topY, func(mod *Model) tea.Cmd { mod.OpenGlobalSearch(); return nil })
	}
	ax += sw + sepW
	mw := ansi.StringWidth(moveBtn)
	if canRelocateSelected && ax < width {
		m.addHit(ax, topY, min(ax+mw-1, width-1), topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleWorldKey("r"); return cmd })
	}
	ax += mw + sepW
	bw := ansi.StringWidth(buyREBtn)
	if ax < width {
		m.addHit(ax, topY, min(ax+bw-1, width-1), topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleWorldKey("m"); return cmd })
	}
	ax += bw + sepW
	vw := ansi.StringWidth(visasBtn)
	selISOCopy := selectedISO
	if ax < width {
		m.addHit(ax, topY, min(ax+vw-1, width-1), topY, func(mod *Model) tea.Cmd { mod.OpenMobilityModal(selISOCopy); return nil })
	}
	ax += vw + sepW
	trw := ansi.StringWidth(travelBtn)
	if ax < width {
		m.addHit(ax, topY, min(ax+trw-1, width-1), topY, func(mod *Model) tea.Cmd { mod.OpenTravelModal(selISOCopy); return nil })
	}
	ax += trw + sepW
	rmw := ansi.StringWidth(remitBtn)
	if ax < width {
		m.addHit(ax, topY, min(ax+rmw-1, width-1), topY, func(mod *Model) tea.Cmd { mod.OpenRemittanceModal(); return nil })
	}
	ax += rmw + sepW
	tw := ansi.StringWidth(ictBtn)
	if ax < width {
		m.addHit(ax, topY, min(ax+tw-1, width-1), topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleWorldKey("t"); return cmd })
	}
	ax += tw + sepW
	cw := ansi.StringWidth(civicBtn)
	if ax < width {
		m.addHit(ax, topY, min(ax+cw-1, width-1), topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleWorldKey("o"); return cmd })
	}
	ax += cw + sepW
	lw := ansi.StringWidth(lobbyBtn)
	if ax < width {
		m.addHit(ax, topY, min(ax+lw-1, width-1), topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleWorldKey("y"); return cmd })
	}
	if m.IsSandboxMode() {
		ax += lw + sepW
		fw := ansi.StringWidth(forkBtn)
		if ax < width {
			m.addHit(ax, topY, min(ax+fw-1, width-1), topY, func(mod *Model) tea.Cmd { mod.ForkTimeline(); return nil })
		}
		ax += fw + sepW
		dw := ansi.StringWidth(diffBtn)
		if ax < width {
			m.addHit(ax, topY, min(ax+dw-1, width-1), topY, func(mod *Model) tea.Cmd { mod.OpenTimelineDiff(); return nil })
		}
	}

	panelH := max(bodyHeight-1, 8)
	prevCityCursor, hasPrevCity := m.paneMaxOffsets["__cur_city"]
	cityCursorChanged := !hasPrevCity || prevCityCursor != m.CityCursor

	renderMacroPane := func(paneW, paneH int) (string, string, int) {
		titleLine := m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.world.macro"), paneW))
		bodyH := max(paneH-1, 2)
		contentW := max(paneW-2, 18)
		var lines []string

		if len(world.Countries) > 0 {
			headers := []string{"Country", "Growth", "Infl.", "Rate", "Debt", "Rating", "Government"}
			if ru {
				headers = []string{"Страна", "Рост", "Инфл.", "Ставка", "Долг", "Рейт.", "Политика"}
			}
			hud := m.cachedHUD()
			rows := make([][]string, 0, len(world.Countries))
			for _, c := range world.Countries {
				inflMark := ""
				switch {
				case c.Inflation > 0.06:
					inflMark = "!"
				case c.Inflation < 0:
					inflMark = "v"
				case c.Inflation > 0.035:
					inflMark = "~"
				}
				cName := "  " + c.Name
				if c.ISO3 == hud.CountryISO3 {
					cName = "> " + c.Name
				}
				rating := c.SovereignRating
				if rating == "" {
					rating = "—"
				}
				rows = append(rows, []string{
					cName,
					fmt.Sprintf("%+.1f%%", c.GDPGrowth*100),
					fmt.Sprintf("%.1f%%%s", c.Inflation*100, inflMark),
					fmt.Sprintf("%.1f%%", c.PolicyRate*100),
					fmt.Sprintf("%.0f%%", c.DebtToGDP*100),
					rating,
					c.CoalitionText,
				})
			}
			alignRight := map[int]bool{1: true, 2: true, 3: true, 4: true}
			tbl := NewBorderlessTable(headers, rows, contentW, m.Theme, alignRight, func(row, col int) lipgloss.Style {
				if row < 0 || row >= len(world.Countries) {
					return m.Theme.Value
				}
				c := world.Countries[row]
				if c.ISO3 == hud.CountryISO3 {
					return m.Theme.Selected
				}
				switch col {
				case 1:
					if c.GDPGrowth >= 0.02 {
						return m.Theme.Positive
					}
					if c.GDPGrowth < 0 {
						return m.Theme.Negative
					}
					return m.Theme.Value
				case 2:
					if c.Inflation > 0.06 || c.Inflation < 0 {
						return m.Theme.Negative
					}
					if c.Inflation > 0.035 {
						return m.Theme.Warning
					}
					return m.Theme.Positive
				case 4:
					return m.Theme.Muted
				default:
					return m.Theme.Value
				}
			})
			lines = append(lines, strings.Split(tbl, "\n")...)
		}

		if len(world.ActiveShocks) > 0 {
			lines = append(lines, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.world.macro_shocks"), contentW, m.Theme.ASCII)))
			mark := "● "
			if m.Theme.ASCII {
				mark = "* "
			}
			for _, sh := range world.ActiveShocks {
				scope := kit.PickLang(ru, "Global", "Мировой")
				if !sh.Global && sh.CountryISO3 != "" {
					scope = sh.CountryISO3
				}
				txt := fmt.Sprintf("%s (%s · %s)", sh.Title, scope, sim.FormatHumanDuration(sh.RemainingMonths, m.Lang))
				lines = append(lines, RenderWrappedBullet(mark, txt, contentW, m.Theme.Warning, m.Theme.Value)...)
			}
			if world.CreditSpreadAdd > 0 {
				lines = append(lines, RenderWrappedKV(
					kit.PickLang(ru, "Credit Spread", "Кред. спред"),
					fmt.Sprintf("+%.1f%%", world.CreditSpreadAdd*100.0),
					contentW, m.Theme.Label, m.Theme.Negative)...)
			}
		}

		geo := m.client().QueryGeopolitics(m.Lang)
		if len(geo.Edges) > 0 || geo.HasFrozenAssets {
			lines = append(lines, "", m.Theme.SectionHeader.Render(TruncateTail(kit.PickLang(ru, "GEOPOLITICS & DIPLOMACY", "ГЕОПОЛИТИКА И ДИПЛОМАТИЯ"), contentW, m.Theme.ASCII)))
			var sancN, pactN, tarN int
			for _, ge := range geo.Edges {
				switch ge.Kind {
				case "sanctions":
					sancN++
				case "trade_pact":
					pactN++
				case "tariffs":
					tarN++
				}
			}
			geoSummary := fmt.Sprintf("%s: %d · %s: %d · %s: %d",
				kit.PickLang(ru, "Sanctions", "Санкции"), sancN,
				kit.PickLang(ru, "Trade Pacts", "Торговые пакты"), pactN,
				kit.PickLang(ru, "Tariffs", "Пошлины"), tarN)
			lines = append(lines, m.Theme.Value.Render(TruncateTail(geoSummary, contentW, m.Theme.ASCII)))
			if geo.HasFrozenAssets {
				lines = append(lines, m.Theme.Negative.Render(TruncateTail(kit.PickLang(ru, "FROZEN ASSETS: Sanctions compliance license required", "ЗАМОРОЖЕННЫЕ АКТИВЫ: требуется лицензия на разблокировку"), contentW, m.Theme.ASCII)))
			}
		}

		waves, _ := m.client().QueryTechWaves(m.Lang)
		var waveItems []string
		for _, tw := range waves {
			if tw.Phase == "dormant" {
				continue
			}
			waveItems = append(waveItems, fmt.Sprintf("%s — %s (%.0f%%)", tw.Name, tw.PhaseText, tw.Maturity*100))
		}
		if len(waveItems) > 0 {
			lines = append(lines, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.world.techwaves"), contentW, m.Theme.ASCII)))
			lines = append(lines, NewStyledList(waveItems, contentW, m.Theme, m.Theme.Positive, m.Theme.Value)...)
		}

		lines = append(lines, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.world.timelines"), contentW, m.Theme.ASCII)))
		if !m.IsSandboxMode() {
			lines = append(lines, WrapStyledLines(m.tr("ui.sandbox_only"), contentW, m.Theme.Muted)...)
		} else {
			for _, tl := range m.Timelines {
				mark := "  "
				style := m.Theme.Muted
				if tl.ID == m.ActiveTimelineID {
					mark = "● "
					if m.Theme.ASCII {
						mark = "* "
					}
					style = m.Theme.Badge
				}
				parent := kit.PickLang(ru, "main branch", "основная ветка")
				if tl.ParentID != "" {
					parent = fmt.Sprintf("%s %d", kit.PickLang(ru, "branched at month", "ответвление на мес."), tl.ForkTick)
				}
				lines = append(lines, RenderWrappedBullet(mark, fmt.Sprintf("%s (%s)", tl.Name, parent), contentW, style, style)...)
			}
		}

		rendered, _, maxOff, actualOff := RenderScrollablePane(ScrollablePane{
			ID:       "world_macro",
			Width:    paneW,
			Height:   bodyH,
			Lines:    lines,
			Offset:   m.paneOffset("world_macro"),
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("world_macro", actualOff)
		return titleLine, rendered, maxOff
	}

	renderCitiesPane := func(paneW, paneH int) (string, string, []clickRegion, int) {
		sum := m.client().QuerySimLODSummary()
		cityTitle := m.tr("ui.world.cities")
		if sum.TotalCities > 0 {
			cityTitle = fmt.Sprintf("%s (%d/%d %s)", cityTitle, sum.ActiveCountries, sum.TotalCountries, kit.PickLang(ru, "countries", "стран"))
		}
		titleLine := m.Theme.PanelTitle.Render(FitWidth(cityTitle, paneW))
		bodyH := max(paneH-1, 2)
		contentW := max(paneW-2, 18)
		var lines []string
		var hits []PaneHit
		selStartY, selEndY := -1, -1
		perMo := kit.PickLang(ru, "/mo", "/мес.")
		for i, ci := range world.Cities {
			prefix := "  "
			st := m.Theme.Value
			if i == m.CityCursor {
				prefix = "> "
				st = m.Theme.Selected
			}
			clauses := []string{
				prefix + ci.Name,
				fmt.Sprintf("%s %s%s", kit.PickLang(ru, "Wage", "ЗП"), m.formatMoney(ci.MedianWage, ci.Currency), perMo),
				m.trParams("ui.tui.col_mult", map[string]kernel.ParamValue{"Mult": kernel.StrParam(fmt.Sprintf("%.2f", ci.COLMult))}),
			}
			if !ci.IsCurrent && ci.MoveCostText != "" {
				moveStr := fmt.Sprintf("%s %s", kit.PickLang(ru, "Move", "Переезд"), ci.MoveCostText)
				if ci.VisaFeeLocal > 0 && ci.VisaFeeText != "" {
					moveStr += fmt.Sprintf(" +%s %s", kit.PickLang(ru, "Visa", "Виза"), ci.VisaFeeText)
				}
				clauses = append(clauses, moveStr)
			}
			if ci.VisaStatusText != "" {
				clauses = append(clauses, "["+ci.VisaStatusText+"]")
			} else if ci.IsCurrent {
				clauses = append(clauses, kit.PickLang(ru, "[HOME]", "[ДОМ]"))
			}
			if ci.IsMNCHub {
				clauses = append(clauses, "["+m.tr("ui.world.mnc_hub_tag")+"]")
			}
			if ci.ActiveDisasterKind != "" && ci.ActiveDisasterMonthsLeft > 0 {
				clauses = append(clauses, "["+m.trParams("ui.hazard.active_world_badge", map[string]kernel.ParamValue{
					"Kind":   kernel.RefParam(kernel.NewTextRef("modern.hazard."+ci.ActiveDisasterKind, nil)),
					"Months": kernel.IntParam(int64(ci.ActiveDisasterMonthsLeft)),
				})+"]")
			}
			if !ci.IsCurrent && ci.EligibleNow {
				if ci.CanAffordUpfront {
					clauses = append(clauses, kit.PickLang(ru, "[Ready]", "[Готово]"))
				} else {
					clauses = append(clauses, kit.PickLang(ru, "[Need Cash]", "[Мало средств]"))
				}
			}
			startY := len(lines)
			curClause := ""
			for _, cl := range clauses {
				if curClause == "" {
					curClause = cl
					continue
				}
				cand := curClause + " · " + cl
				if ansi.StringWidth(cand) <= contentW {
					curClause = cand
				} else {
					lines = append(lines, WrapStyledLines(curClause, contentW, st)...)
					curClause = "  " + cl
				}
			}
			if curClause != "" {
				lines = append(lines, WrapStyledLines(curClause, contentW, st)...)
			}
			endY := len(lines) - 1
			idx := i
			for ly := startY; ly <= endY; ly++ {
				hits = append(hits, PaneHit{
					LineIdx: ly,
					X1:      0,
					X2:      paneW - 1,
					Target:  func(mod *Model) tea.Cmd { mod.CityCursor = idx; return nil },
				})
			}
			if i == m.CityCursor {
				selStartY, selEndY = startY, endY
			}
		}

		if len(world.Cities) > 0 && m.CityCursor < len(world.Cities) {
			sel := world.Cities[m.CityCursor]
			visaKind := ""
			if sel.BestVisaText != "" {
				visaKind = " (" + sel.BestVisaText + ")"
			}
			line1 := fmt.Sprintf("%s: %s · %s: %s%s · %s: %s · %s: %s",
				kit.PickLang(ru, "Move", "Переезд"), sel.MoveCostText,
				kit.PickLang(ru, "Visa", "Виза"), sel.VisaFeeText, visaKind,
				kit.PickLang(ru, "Exit Tax", "Налог выезда"), sel.EstExitTaxText,
				kit.PickLang(ru, "Total", "Итого"), sel.TotalUpfrontText,
			)
			langLbl := fmt.Sprintf("%s %s (%.0f%%)", sel.HostLangName, sel.HostLangCEFR, sel.HostLangFluency)
			if sel.HostLangName == "" {
				langLbl = "—"
			}
			line2 := fmt.Sprintf("%s: %+.0f%% (%.2fx) · %s: %s · %s: %s",
				kit.PickLang(ru, "COL vs Home", "Цены к дому"), sel.COLDeltaPct, sel.COLMult,
				kit.PickLang(ru, "Language", "Язык"), langLbl,
				kit.PickLang(ru, "Access", "Доступ"), sel.VisaStatusText,
			)
			hazLine := fmt.Sprintf("%s %.0f%% · %s %.1f%% · %s %.1f%% · %s %.1f%% · %s %.1f%%",
				m.tr("ui.hazard.resilience"), sel.BuildingCodeResilience*100,
				m.tr("ui.hazard.seismic_short"), sel.SeismicAnnualProb*100,
				m.tr("ui.hazard.cyclone_short"), sel.CycloneAnnualProb*100,
				m.tr("ui.hazard.flood_short"), sel.FloodAnnualProb*100,
				m.tr("ui.hazard.heat_short"), sel.DroughtHeatAnnualProb*100,
			)
			if sel.CoastalTsunamiRisk {
				hazLine += " · [" + m.tr("ui.hazard.tsunami_zone") + "]"
			}
			railSt := m.Theme.RailAccent
			titleSt := m.Theme.Badge
			switch {
			case sel.ActiveDisasterKind != "" && sel.ActiveDisasterMonthsLeft > 0:
				railSt = m.Theme.RailNegative
				titleSt = m.Theme.Negative
			case !sel.IsCurrent && sel.EligibleNow && sel.CanAffordUpfront:
				railSt = m.Theme.RailPositive
				titleSt = m.Theme.Positive
			case !sel.IsCurrent:
				railSt = m.Theme.RailWarning
				titleSt = m.Theme.Warning
			}
			relocTitle := fmt.Sprintf("%s: %s", kit.PickLang(ru, "Relocation Target", "Цель переезда"), sel.Name)
			relocBody := []string{line1, line2, hazLine}
			if sel.ActiveDisasterKind != "" && sel.ActiveDisasterMonthsLeft > 0 {
				alertTxt := m.trParams("ui.hazard.active_banner", map[string]kernel.ParamValue{
					"Kind":   kernel.RefParam(kernel.NewTextRef("modern.hazard."+sel.ActiveDisasterKind, nil)),
					"Months": kernel.IntParam(int64(sel.ActiveDisasterMonthsLeft)),
				})
				relocBody = append(relocBody, alertTxt)
			}
			lines = append(lines, m.Theme.RuleLine(contentW))
			lines = append(lines, RenderRailCard(relocTitle, relocBody, contentW, railSt, titleSt, m.Theme.ASCII)...)
		}

		lines = append(lines, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.life.world_news"), contentW, m.Theme.ASCII)))
		if len(world.WorldChronicle) == 0 {
			lines = append(lines, WrapStyledLines(kit.PickLang(ru, "No major world headlines yet.", "Крупных мировых новостей пока нет."), contentW, m.Theme.Muted)...)
		} else {
			bullet := "• "
			if m.Theme.ASCII {
				bullet = "* "
			}
			for _, wn := range world.WorldChronicle {
				dateShort := wn.Date
				if idx := strings.Index(dateShort, " "); idx > 0 {
					dateShort = dateShort[:idx]
				}
				lines = append(lines, RenderWrappedBullet(bullet, dateShort+" · "+wn.Text, contentW, m.Theme.RailPositive, m.Theme.Muted)...)
			}
		}

		off := m.paneOffset("world_cities")
		if cityCursorChanged && selStartY >= 0 {
			if selStartY < off {
				off = selStartY
			} else if selEndY >= off+bodyH {
				off = max(selEndY-bodyH+1, 0)
			}
		}
		rendered, relHits, maxOff, actualOff := RenderScrollablePane(ScrollablePane{
			ID:       "world_cities",
			Width:    paneW,
			Height:   bodyH,
			Lines:    lines,
			Hits:     hits,
			Offset:   off,
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("world_cities", actualOff)
		return titleLine, rendered, relHits, maxOff
	}

	if compact {
		topH := max(panelH*52/100, 5)
		botH := max(panelH-topH, 5)
		innerW := max(width-4, 20)
		mInnerH := max(topH-2, 3)
		cInnerH := max(botH-2, 3)
		mTitle, mRendered, mMaxOff := renderMacroPane(innerW, mInnerH)
		cTitle, cRendered, cRelHits, cMaxOff := renderCitiesPane(innerW, cInnerH)
		if m.paneMaxOffsets == nil {
			m.paneMaxOffsets = make(map[string]int)
		}
		m.paneMaxOffsets["__cur_city"] = m.CityCursor
		m.registerPaneRect("world_macro", 2, topY+3, width-3, topY+1+mInnerH, mMaxOff)
		m.registerPaneHits(2, topY+1+topH+2, cRelHits)
		m.registerPaneRect("world_cities", 2, topY+1+topH+2, width-3, topY+1+topH+cInnerH, cMaxOff)
		topBox := m.Theme.RenderPanel(width-2, mInnerH, mTitle+"\n"+mRendered)
		botBox := m.Theme.RenderPanel(width-2, cInnerH, cTitle+"\n"+cRendered)
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 54 / 100
	rightW := width - leftW - 1
	innerH := max(panelH-2, 4)
	mTitle, mRendered, mMaxOff := renderMacroPane(leftW-4, innerH)
	cTitle, cRendered, cRelHits, cMaxOff := renderCitiesPane(rightW-4, innerH)
	if m.paneMaxOffsets == nil {
		m.paneMaxOffsets = make(map[string]int)
	}
	m.paneMaxOffsets["__cur_city"] = m.CityCursor
	m.registerPaneRect("world_macro", 2, topY+3, leftW-3, topY+1+innerH, mMaxOff)
	m.registerPaneHits(leftW+3, topY+3, cRelHits)
	m.registerPaneRect("world_cities", leftW+3, topY+3, width-3, topY+1+innerH, cMaxOff)
	leftBox := m.Theme.RenderPanel(leftW-2, innerH, mTitle+"\n"+mRendered)
	rightBox := m.Theme.RenderPanel(rightW-2, innerH, cTitle+"\n"+cRendered)
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func formatInterviewStageLabel(stage string, ru bool) string {
	switch stage {
	case "screen_queued":
		return kit.PickLang(ru, "Screen Scheduled", "Скрининг назначен")
	case "screen":
		return kit.PickLang(ru, "Screening", "Скрининг")
	case "panel_queued":
		return kit.PickLang(ru, "Final Panel Scheduled", "Финал назначен")
	case "panel":
		return kit.PickLang(ru, "Final Panel", "Финальное интервью")
	case "offer":
		return kit.PickLang(ru, "Offer", "Оффер")
	default:
		return stage
	}
}
