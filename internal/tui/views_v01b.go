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

// RenderPeopleWorldView renders View 3 ([3] People & World) with clickable sub-tabs:
// People & Family | World & Cities.
func (m *Model) RenderPeopleWorldView(_ sim.HUDView, width, bodyHeight int, compact bool) string {
	subBar := m.renderSubTabs(3, width, []subTabItem{
		{label: m.tr("ui.sub.people"), active: m.ActiveTab == TabSocial, onClick: func(mod *Model) { mod.ActiveTab = TabSocial }},
		{label: m.tr("ui.sub.world"), active: m.ActiveTab == TabWorld, onClick: func(mod *Model) { mod.ActiveTab = TabWorld }},
	})
	subBodyH := maxInt(bodyHeight-1, 8)
	var content string
	if m.ActiveTab == TabWorld {
		content = m.RenderWorldTab(m.Engine.QueryWorld(m.Lang), width, subBodyH, compact)
	} else {
		content = m.RenderSocialTab(m.Engine.QuerySocial(m.Lang), width, subBodyH, compact)
	}
	return subBar + "\n" + content
}

// RenderBusinessTab renders Owned Businesses and the fixed Start New Business panel
// showing exact required Seed Capital (2x city median wage) with instant Enter/Click launch!
func (m *Model) RenderBusinessTab(bizList []sim.BusinessRow, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	const topY = 4

	hud := m.Engine.QueryHUD(m.Lang, m.ActiveTimelineID)
	seedCap := m.defaultSeedCapital()
	seedText := m.formatMoney(seedCap, hud.CashCurrency)
	canAffordSeed := hud.CashLocal >= seedCap
	selfManaged := 0
	for _, bz := range bizList {
		if !bz.HasGM {
			selfManaged++
		}
	}
	canSelfStart := canAffordSeed && selfManaged < 2

	startBtn := pickLang(ru, "[Enter: Start Venture]", "[Enter: Открыть бизнес]")
	mgrStartBtn := pickLang(ru, "[M: Start w/ Manager]", "[M: С директором]")
	gmBtn := pickLang(ru, "[G: Manager]", "[G: Директор]")
	loanBtn := pickLang(ru, "[T: Credit]", "[T: Кредит]")
	sellBtn := pickLang(ru, "[X: Sell]", "[X: Продать]")
	startStyle := m.Theme.Positive
	if !canSelfStart {
		startStyle = m.Theme.Locked
	}
	mgrStyle := m.Theme.Badge
	if !canAffordSeed {
		mgrStyle = m.Theme.Locked
	}
	bar := startStyle.Render(startBtn) + "  " + mgrStyle.Render(mgrStartBtn)
	if len(bizList) > 0 {
		bar += "  " + m.Theme.Badge.Render(gmBtn) + "  " + m.Theme.Badge.Render(loanBtn) + "  " + m.Theme.Warning.Render(sellBtn)
	}
	hint := ClampLine(bar, width)

	ax := 0
	sw := ansi.StringWidth(startBtn)
	if canSelfStart {
		m.addHit(ax, topY, ax+sw-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleBusinessKey("n"); return cmd })
	}
	ax += sw + 2
	mw := ansi.StringWidth(mgrStartBtn)
	if canAffordSeed {
		m.addHit(ax, topY, ax+mw-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleBusinessKey("m"); return cmd })
	}
	if len(bizList) > 0 {
		ax += mw + 2
		gw := ansi.StringWidth(gmBtn)
		m.addHit(ax, topY, ax+gw-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleBusinessKey("g"); return cmd })
		ax += gw + 2
		lw := ansi.StringWidth(loanBtn)
		m.addHit(ax, topY, ax+lw-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleBusinessKey("t"); return cmd })
		ax += lw + 2
		xw := ansi.StringWidth(sellBtn)
		m.addHit(ax, topY, ax+xw-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleBusinessKey("x"); return cmd })
	}

	panelH := maxInt(bodyHeight-1, 8)
	sectors := m.Engine.Bundle.SectorList()
	if len(bizList) > 0 {
		m.BizCursor = clampInt(m.BizCursor, 0, len(bizList)-1)
	}
	if len(sectors) > 0 {
		m.BizSectorCursor = clampInt(m.BizSectorCursor, 0, len(sectors)-1)
	}

	buildOwnedLines := func(innerW, innerH int) ([]string, []clickRegion, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.business.owned"), innerW, m.Theme.ASCII))
		bodyH := maxInt(innerH-1, 1)
		buildBody := func(w int) ([]string, []PaneHit) {
			var b []string
			var hits []PaneHit
			if len(bizList) == 0 {
				b = append(b, WrapStyledLines(m.tr("ui.business.empty"), w, m.Theme.Muted)...)
				b = append(b, "")
				statusTxt := fmt.Sprintf("%s: %s (%s: %s)",
					pickLang(ru, "Required Seed Capital", "Стартовый капитал"), seedText,
					pickLang(ru, "Your Cash", "Ваши деньги"), m.formatMoney(hud.CashLocal, hud.CashCurrency))
				stStyle := m.Theme.Warning
				if canAffordSeed {
					stStyle = m.Theme.Positive
				}
				b = append(b, WrapStyledLines(statusTxt, w, stStyle)...)
				return b, hits
			}
			perMo := pickLang(ru, "/month", "/мес.")
			for i, bz := range bizList {
				prefix := ""
				selected := !m.BizFocusLaunch && i == m.BizCursor
				if selected {
					prefix = "> "
				}
				mgr := pickLang(ru, "Self-Run", "Сам")
				if bz.HasGM {
					mgr = pickLang(ru, "Manager Hired", "С директором")
				}
				cardTitle := fmt.Sprintf("%s%s · %s%s", prefix, bz.Name, m.formatMoney(bz.MonthlyRevenue, bz.Currency), perMo)
				cardBody := []string{
					fmt.Sprintf("%s %d · %s · %s %.1f%%",
						pickLang(ru, "Staff", "Штат"), bz.Headcount, mgr,
						pickLang(ru, "Share", "Доля"), bz.MarketShare*100),
					fmt.Sprintf("%s %+.0f%% · %s %.0f%% · %s %s",
						pickLang(ru, "Pricing", "Цена"), bz.PricingLever*100,
						pickLang(ru, "Marketing", "Маркетинг"), bz.MarketingLever*100,
						pickLang(ru, "Debt", "Долг"), m.formatMoney(bz.DebtPrincipal, bz.Currency)),
				}
				if bz.RivalReaction != "" {
					cardBody = append(cardBody, fmt.Sprintf("! %s: %s", pickLang(ru, "Competitor", "Конкурент"), bz.RivalReactionText))
				}
				railSt := m.Theme.ScrollRail
				titleSt := m.Theme.Value
				if selected {
					railSt = m.Theme.RailPositive
					titleSt = m.Theme.Selected
				} else if bz.RivalReaction != "" {
					railSt = m.Theme.RailWarning
				}
				y1 := len(b)
				b = append(b, RenderRailCard(cardTitle, cardBody, w, railSt, titleSt, m.Theme.ASCII)...)
				y2 := len(b) - 1
				idxCopy := i
				for ly := y1; ly <= y2; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd { mod.BizFocusLaunch = false; mod.BizCursor = idxCopy; return nil },
					})
				}
				if i+1 < len(bizList) {
					b = append(b, "")
				}
			}
			return b, hits
		}
		body, hits := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body, hits = buildBody(innerW - 1)
		}
		rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "biz_owned",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Hits:     hits,
			Offset:   m.paneOffset("biz_owned"),
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("biz_owned", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), relHits, maxOff
	}

	buildLaunchLines := func(innerW, innerH int) ([]string, []clickRegion, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.business.launch"), innerW, m.Theme.ASCII))
		bodyH := maxInt(innerH-1, 1)
		buildBody := func(w int) ([]string, []PaneHit, []int) {
			b := WrapStyledLines(fmt.Sprintf("%s: %s", pickLang(ru, "Minimum capital", "Мин. капитал"), seedText), w, m.Theme.Muted)
			var hits []PaneHit
			rowLines := make([]int, len(sectors))
			for i, sec := range sectors {
				prefix := "  "
				selected := (m.BizFocusLaunch || len(bizList) == 0) && i == m.BizSectorCursor
				if selected {
					prefix = "> "
				}
				name := m.Engine.RenderTextRef(m.Lang, kernel.NewTextRef(sec.NameKey, nil))
				risk := pickLang(ru, "Moderate risk", "Средний риск")
				if sec.Volatility >= 0.055 {
					risk = pickLang(ru, "High growth", "Высокий рост")
				} else if sec.Volatility <= 0.035 {
					risk = pickLang(ru, "Steady", "Стабильный")
				}
				lockTag := ""
				if !canAffordSeed {
					lockTag = pickLang(ru, " [Need cash]", " [Нет средств]")
				}
				st := m.Theme.Value
				if !canAffordSeed {
					st = m.Theme.Locked
				} else if selected {
					st = m.Theme.Selected
				}
				y1 := len(b)
				rowLines[i] = y1
				wrapped := WrapPlain(fmt.Sprintf("%s%s · %s · %s%s", prefix, name, seedText, risk, lockTag), w)
				idxCopy := i
				for _, wl := range wrapped {
					hits = append(hits, PaneHit{
						LineIdx: len(b), X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.BizFocusLaunch = true
							mod.BizSectorCursor = idxCopy
							_, cmd := mod.handleBusinessKey("n")
							return cmd
						},
					})
					b = append(b, st.Render(wl))
				}
			}
			return b, hits, rowLines
		}
		body, hits, rowLines := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body, hits, rowLines = buildBody(innerW - 1)
		}
		reqOff := m.paneOffset("biz_launch")
		if len(rowLines) > 0 && (m.BizFocusLaunch || len(bizList) == 0) {
			tl := rowLines[m.BizSectorCursor]
			if tl < reqOff {
				reqOff = tl
			} else if tl >= reqOff+bodyH {
				reqOff = tl - bodyH + 1
			}
		}
		rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "biz_launch",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Hits:     hits,
			Offset:   reqOff,
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("biz_launch", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), relHits, maxOff
	}

	if compact {
		topH := maxInt(panelH*52/100, 5)
		botH := maxInt(panelH-topH, 5)
		innerW := maxInt(width-4, 20)
		oH := maxInt(topH-2, 3)
		sH := maxInt(botH-2, 3)
		oLines, oRelHits, oMaxOff := buildOwnedLines(innerW, oH)
		sLines, sRelHits, sMaxOff := buildLaunchLines(innerW, sH)
		m.registerPaneHits(2, topY+3, oRelHits)
		m.registerPaneRect("biz_owned", 2, topY+3, width-3, topY+1+oH, oMaxOff)
		sOriginY := topY + 1 + topH + 2
		m.registerPaneHits(2, sOriginY, sRelHits)
		m.registerPaneRect("biz_launch", 2, sOriginY, width-3, topY+1+topH+sH, sMaxOff)
		topBox := m.Theme.PanelBox.Width(width - 2).Height(oH).Render(strings.Join(oLines, "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(sH).Render(strings.Join(sLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 54 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	oLines, oRelHits, oMaxOff := buildOwnedLines(leftW-4, innerH)
	sLines, sRelHits, sMaxOff := buildLaunchLines(rightW-4, innerH)
	m.registerPaneHits(2, topY+3, oRelHits)
	m.registerPaneRect("biz_owned", 2, topY+3, leftW-3, topY+1+innerH, oMaxOff)
	m.registerPaneHits(leftW+3, topY+3, sRelHits)
	m.registerPaneRect("biz_launch", leftW+3, topY+3, width-3, topY+1+innerH, sMaxOff)
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(oLines, "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(sLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

// RenderSocialTab renders Family, Friends, and Cohort Peers with authentic generated Names, Nationalities,
// fully translated Relations & Traits, readable Trust %, and clickable action buttons!
func (m *Model) RenderSocialTab(soc sim.SocialView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	const topY = 4

	hud := m.Engine.QueryHUD(m.Lang, m.ActiveTimelineID)
	isAdult := hud.AgeYears >= 18
	parentingAge := hud.AgeYears >= 18 && hud.AgeYears <= 58
	isSandbox := m.IsSandboxMode()

	allPeople := append(append(append([]sim.SocialContactRow(nil), soc.Contacts...), soc.Peers...), soc.Memorial...)
	hasSpouse := false
	for _, c := range soc.Contacts {
		if c.Alive && c.Relation == "spouse" {
			hasSpouse = true
			break
		}
	}
	var selPerson *sim.SocialContactRow
	if len(allPeople) > 0 {
		m.SocialCursor = clampInt(m.SocialCursor, 0, len(allPeople)-1)
		selPerson = &allPeople[m.SocialCursor]
	}
	canInteract := selPerson != nil && selPerson.Alive
	canMarry := isAdult && !hasSpouse && selPerson != nil && selPerson.Alive && selPerson.AgeYears >= 18 && !isBloodRelativeRelation(selPerson.Relation)

	type socialBtn struct {
		txt     string
		key     string
		style   lipgloss.Style
		enabled bool
	}
	spendStyle := m.Theme.Positive
	if !canInteract {
		spendStyle = m.Theme.Locked
	}
	btns := []socialBtn{
		{pickLang(ru, "[G: Spend Time]", "[G: Общаться]"), "g", spendStyle, canInteract},
	}
	if isAdult {
		canGift := canInteract && soc.CanAffordGift
		giftStyle := m.Theme.Badge
		if !canGift {
			giftStyle = m.Theme.Locked
		}
		giftBtn := pickLang(ru, "[V: Send Gift]", "[V: Подарок]")
		if soc.GiftCostText != "" {
			if compact {
				giftBtn = fmt.Sprintf(pickLang(ru, "[V: Gift %s]", "[V: Подарок %s]"), soc.GiftCostText)
			} else {
				giftBtn = fmt.Sprintf(pickLang(ru, "[V: Send Gift · %s]", "[V: Подарок · %s]"), soc.GiftCostText)
			}
		}
		marryStyle := m.Theme.Badge
		if !canMarry {
			marryStyle = m.Theme.Locked
		}
		canHaveChild := parentingAge && hasSpouse
		childStyle := m.Theme.Badge
		if !canHaveChild {
			childStyle = m.Theme.Locked
		}
		btns = append(btns,
			socialBtn{giftBtn, "v", giftStyle, canGift},
			socialBtn{pickLang(ru, "[M: Marry]", "[M: Брак]"), "m", marryStyle, canMarry},
			socialBtn{pickLang(ru, "[H: Have Child]", "[H: Ребёнок]"), "h", childStyle, canHaveChild},
		)
	}
	if isSandbox {
		canSwitch := selPerson != nil && selPerson.Alive && selPerson.AgeYears >= 18
		swStyle := m.Theme.Muted
		if !canSwitch {
			swStyle = m.Theme.Locked
		}
		btns = append(btns, socialBtn{pickLang(ru, "[W: Switch]", "[W: Переключиться]"), "w", swStyle, canSwitch})
	}
	var barParts []string
	ax := 0
	for _, btn := range btns {
		barParts = append(barParts, btn.style.Render(btn.txt))
		bw := ansi.StringWidth(btn.txt)
		if btn.enabled {
			k := btn.key
			m.addHit(ax, topY, ax+bw-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleSocialKey(k); return cmd })
		}
		ax += bw + 2
	}
	hint := ClampLine(strings.Join(barParts, "  "), width)

	panelH := maxInt(bodyHeight-1, 8)
	totalContacts := len(soc.Contacts)
	totalLiving := totalContacts + len(soc.Peers)

	type pHit struct {
		relY int
		idx  int
	}
	var cHits []pHit
	buildContactLines := func(innerW, maxLines int) []string {
		lines := []string{m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.social.contacts"), innerW))}
		if len(soc.Contacts) == 0 && len(soc.Memorial) == 0 {
			lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.social.empty"), innerW)))
			return lines
		}
		// Reserve space for Memorial section at the bottom if deceased contacts exist!
		memReserve := 0
		if len(soc.Memorial) > 0 && maxLines >= 6 {
			memReserve = minInt(len(soc.Memorial)+2, maxInt(maxLines/3, 3))
		}
		livingLimit := maxLines - memReserve
		for i, c := range soc.Contacts {
			if len(lines) >= livingLimit {
				break
			}
			prefix := "  "
			if i == m.SocialCursor {
				prefix = "> "
			}
			row := fmt.Sprintf("%s%s · %s · %s · %s %.0f%%",
				prefix, c.Name, c.RelationText, c.CityName,
				pickLang(ru, "Trust", "Доверие"), c.Strength)
			row = FitWidth(row, innerW)
			cHits = append(cHits, pHit{relY: len(lines), idx: i})
			if i == m.SocialCursor {
				lines = append(lines, m.Theme.Selected.Render(row))
			} else {
				lines = append(lines, m.Theme.Value.Render(row))
			}
			if len(lines) < livingLimit {
				subParts := []string{}
				if c.Nationality != "" {
					subParts = append(subParts, c.Nationality)
				}
				subParts = append(subParts, fmt.Sprintf("%s %d", pickLang(ru, "Age", "Возраст"), c.AgeYears))
				if c.OccupationText != "" {
					subParts = append(subParts, c.OccupationText)
				}
				if len(c.TraitsText) > 0 {
					subParts = append(subParts, strings.Join(c.TraitsText, ", "))
				}
				subParts = append(subParts, m.formatMoney(c.NetWorthUSD, kernel.ReserveCurrency))
				lines = append(lines, m.Theme.Muted.Render(FitWidth("    "+strings.Join(subParts, " · "), innerW)))
			}
		}
		if len(soc.Memorial) > 0 && len(lines)+2 <= maxLines {
			lines = append(lines, "", m.Theme.Muted.Render(FitWidth(pickLang(ru, "Memorial", "Память"), innerW)))
			for k, mem := range soc.Memorial {
				if len(lines) >= maxLines {
					break
				}
				unifiedIdx := totalLiving + k
				prefix := "  "
				if unifiedIdx == m.SocialCursor {
					prefix = "> "
				}
				mark := "† "
				if m.Theme.ASCII {
					mark = "+ "
				}
				row := fmt.Sprintf("%s%s%s · %s · %s %d %s",
					prefix, mark, mem.Name, mem.RelationText,
					pickLang(ru, "Age", "Возраст"), mem.AgeYears,
					pickLang(ru, "(Deceased)", "(Умер)"))
				row = FitWidth(row, innerW)
				cHits = append(cHits, pHit{relY: len(lines), idx: unifiedIdx})
				if unifiedIdx == m.SocialCursor {
					lines = append(lines, m.Theme.Locked.Render(row))
				} else {
					lines = append(lines, m.Theme.Muted.Render(row))
				}
			}
		}
		return lines
	}

	var pHits []pHit
	buildPeerLines := func(innerW, maxLines int) []string {
		lines := []string{m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.social.peers"), innerW))}
		for j, p := range soc.Peers {
			if len(lines) >= maxLines {
				break
			}
			unifiedIdx := totalContacts + j
			prefix := "  "
			if unifiedIdx == m.SocialCursor {
				prefix = "> "
			}
			ageLbl := fmt.Sprintf("%s %d", pickLang(ru, "Age", "Возраст"), p.AgeYears)
			row := fmt.Sprintf("%s%s (%s) · %s · %s",
				prefix, p.Name, ageLbl, p.CityName, m.formatMoney(p.NetWorthUSD, kernel.ReserveCurrency))
			row = FitWidth(row, innerW)
			pHits = append(pHits, pHit{relY: len(lines), idx: unifiedIdx})
			if unifiedIdx == m.SocialCursor {
				lines = append(lines, m.Theme.Selected.Render(row))
			} else {
				lines = append(lines, m.Theme.Value.Render(row))
			}
			if len(lines) < maxLines {
				sub := p.Nationality
				if len(p.TraitsText) > 0 {
					if sub != "" {
						sub += " · "
					}
					sub += strings.Join(p.TraitsText, ", ")
				}
				if sub != "" {
					lines = append(lines, m.Theme.Muted.Render(FitWidth("    "+sub, innerW)))
				}
			}
		}
		return lines
	}

	if compact {
		topH := maxInt(panelH*52/100, 5)
		botH := maxInt(panelH-topH, 5)
		innerW := maxInt(width-4, 20)
		cLines := buildContactLines(innerW, maxInt(topH-2, 3))
		pLines := buildPeerLines(innerW, maxInt(botH-2, 3))
		for _, ch := range cHits {
			idx := ch.idx
			y := topY + 2 + ch.relY
			m.addHit(2, y, width-3, y, func(mod *Model) tea.Cmd { mod.SocialCursor = idx; return nil })
		}
		for _, ph := range pHits {
			idx := ph.idx
			y := topY + 1 + topH + 1 + ph.relY
			m.addHit(2, y, width-3, y, func(mod *Model) tea.Cmd { mod.SocialCursor = idx; return nil })
		}
		topBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(topH-2, 3)).Render(strings.Join(cLines, "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(botH-2, 3)).Render(strings.Join(pLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 54 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	cLines := buildContactLines(leftW-4, innerH)
	pLines := buildPeerLines(rightW-4, innerH)
	for _, ch := range cHits {
		idx := ch.idx
		y := topY + 2 + ch.relY
		m.addHit(2, y, leftW-3, y, func(mod *Model) tea.Cmd { mod.SocialCursor = idx; return nil })
	}
	for _, ph := range pHits {
		idx := ph.idx
		y := topY + 2 + ph.relY
		m.addHit(leftW+3, y, width-3, y, func(mod *Model) tea.Cmd { mod.SocialCursor = idx; return nil })
	}
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(strings.Join(cLines, "\n"))
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(pLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}
