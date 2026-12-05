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
	prevCursor, hasPrevCursor := m.paneMaxOffsets["__cur_social"]
	cursorChanged := !hasPrevCursor || prevCursor != m.SocialCursor

	type treeEntry struct {
		unifiedIdx int
		anchor     string
		lineCount  int
		bucket     int
	}
	renderContactPane := func(paneW, paneH int) (string, []clickRegion, int) {
		contentW := maxInt(paneW-2, 18)
		leafW := maxInt(contentW-8, 12)
		var paneLines []string
		var hits []PaneHit
		selStartY, selEndY := -1, -1

		if len(soc.Contacts) == 0 && len(soc.Memorial) == 0 {
			paneLines = append(paneLines, m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.social.contacts"), contentW, m.Theme.ASCII)))
			paneLines = append(paneLines, WrapStyledLines(m.tr("ui.social.empty"), contentW, m.Theme.Muted)...)
		} else {
			root := NewStyledTree(TruncateTail(m.tr("ui.social.contacts"), contentW, m.Theme.ASCII), m.Theme).
				RootStyle(m.Theme.PanelTitle).
				ItemStyle(lipgloss.NewStyle())

			bucketLabels := []string{
				pickLang(ru, "Elders", "Старшие"),
				pickLang(ru, "Family & Close", "Семья и близкие"),
				pickLang(ru, "Descendants", "Потомки"),
			}
			grouped := make([][]string, 3)
			groupedMeta := make([][]treeEntry, 3)

			for i, c := range soc.Contacts {
				prefix := "  "
				hdrSt := m.Theme.Value
				if i == m.SocialCursor {
					prefix = "> "
					hdrSt = m.Theme.Selected
				}
				rowRaw := fmt.Sprintf("%s%s · %s · %s · %s %.0f%%",
					prefix, c.Name, c.RelationText, c.CityName,
					pickLang(ru, "Trust", "Доверие"), c.Strength)
				hdrLines := WrapPlain(rowRaw, leafW)
				var styledItem []string
				for _, hl := range hdrLines {
					styledItem = append(styledItem, hdrSt.Render(hl))
				}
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
				subIndentW := maxInt(leafW-2, 10)
				curClause := ""
				flushClause := func(s string) {
					for _, sl := range WrapPlain(s, subIndentW) {
						styledItem = append(styledItem, m.Theme.Muted.Render("  "+sl))
					}
				}
				for _, part := range subParts {
					if curClause == "" {
						curClause = part
						continue
					}
					cand := curClause + " · " + part
					if ansi.StringWidth(cand) <= subIndentW {
						curClause = cand
					} else {
						flushClause(curClause)
						curClause = part
					}
				}
				if curClause != "" {
					flushClause(curClause)
				}
				b := socialRelationBucket(c.Relation)
				grouped[b] = append(grouped[b], strings.Join(styledItem, "\n"))
				groupedMeta[b] = append(groupedMeta[b], treeEntry{
					unifiedIdx: i,
					anchor:     hdrLines[0],
					lineCount:  len(styledItem),
					bucket:     b,
				})
			}

			var orderedMeta []treeEntry
			for b := 0; b < 3; b++ {
				if len(grouped[b]) == 0 {
					continue
				}
				grpTree := NewStyledTree(bucketLabels[b], m.Theme).
					RootStyle(m.Theme.SectionHeader).
					ItemStyle(lipgloss.NewStyle())
				for _, leaf := range grouped[b] {
					grpTree.Child(leaf)
				}
				root.Child(grpTree)
				orderedMeta = append(orderedMeta, groupedMeta[b]...)
			}

			if len(soc.Memorial) > 0 {
				memTree := NewStyledTree(pickLang(ru, "Memorial", "Память"), m.Theme).
					RootStyle(m.Theme.SectionHeader).
					ItemStyle(lipgloss.NewStyle())
				mark := "† "
				if m.Theme.ASCII {
					mark = "+ "
				}
				for k, mem := range soc.Memorial {
					unifiedIdx := totalLiving + k
					prefix := "  "
					st := m.Theme.Muted
					if unifiedIdx == m.SocialCursor {
						prefix = "> "
						st = m.Theme.Locked
					}
					rowRaw := fmt.Sprintf("%s%s%s · %s · %s %d %s",
						prefix, mark, mem.Name, mem.RelationText,
						pickLang(ru, "Age", "Возраст"), mem.AgeYears,
						pickLang(ru, "(Deceased)", "(Умер)"))
					hdrLines := WrapPlain(rowRaw, leafW)
					var styledItem []string
					for _, hl := range hdrLines {
						styledItem = append(styledItem, st.Render(hl))
					}
					memTree.Child(strings.Join(styledItem, "\n"))
					orderedMeta = append(orderedMeta, treeEntry{
						unifiedIdx: unifiedIdx,
						anchor:     hdrLines[0],
						lineCount:  len(styledItem),
						bucket:     3,
					})
				}
				root.Child(memTree)
			}

			rawTree := strings.TrimRight(root.String(), "\n")
			paneLines = strings.Split(rawTree, "\n")
			for i := range paneLines {
				if ansi.StringWidth(paneLines[i]) > contentW {
					paneLines[i] = TruncateTail(paneLines[i], contentW, m.Theme.ASCII)
				}
			}

			scan := 0
			for _, ent := range orderedMeta {
				found := -1
				for y := scan; y < len(paneLines); y++ {
					if strings.Contains(ansi.Strip(paneLines[y]), ent.anchor) {
						found = y
						break
					}
				}
				if found < 0 {
					continue
				}
				endY := minInt(found+ent.lineCount-1, len(paneLines)-1)
				idx := ent.unifiedIdx
				for ly := found; ly <= endY; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly,
						X1:      0,
						X2:      paneW - 1,
						Target:  func(mod *Model) tea.Cmd { mod.SocialCursor = idx; return nil },
					})
				}
				if idx == m.SocialCursor {
					selStartY, selEndY = found, endY
				}
				scan = endY + 1
			}
		}

		off := m.paneOffset("social_contacts")
		if cursorChanged && selStartY >= 0 {
			if selStartY < off {
				off = selStartY
			} else if selEndY >= off+paneH {
				off = maxInt(selEndY-paneH+1, 0)
			}
		}
		rendered, relHits, maxOff, actualOff := RenderScrollablePane(ScrollablePane{
			ID:       "social_contacts",
			Width:    paneW,
			Height:   paneH,
			Lines:    paneLines,
			Hits:     hits,
			Offset:   off,
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("social_contacts", actualOff)
		return rendered, relHits, maxOff
	}

	renderPeerPane := func(paneW, paneH int) (string, string, []clickRegion, int) {
		titleLine := m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.social.peers"), paneW))
		bodyH := maxInt(paneH-1, 2)
		contentW := maxInt(paneW-2, 16)
		var lines []string
		var hits []PaneHit
		selStartY, selEndY := -1, -1

		if len(soc.Peers) == 0 {
			lines = append(lines, WrapStyledLines(pickLang(ru, "No cohort peers found.", "Ровесники пока не найдены."), contentW, m.Theme.Muted)...)
		} else {
			for j, p := range soc.Peers {
				unifiedIdx := totalContacts + j
				prefix := "  "
				hdrSt := m.Theme.Value
				if unifiedIdx == m.SocialCursor {
					prefix = "> "
					hdrSt = m.Theme.Selected
				}
				ageLbl := fmt.Sprintf("%s %d", pickLang(ru, "Age", "Возраст"), p.AgeYears)
				rowRaw := fmt.Sprintf("%s%s (%s) · %s · %s",
					prefix, p.Name, ageLbl, p.CityName, m.formatMoney(p.NetWorthUSD, kernel.ReserveCurrency))
				startY := len(lines)
				for _, hl := range WrapPlain(rowRaw, contentW) {
					lines = append(lines, hdrSt.Render(hl))
				}
				sub := p.Nationality
				if len(p.TraitsText) > 0 {
					if sub != "" {
						sub += " · "
					}
					sub += strings.Join(p.TraitsText, ", ")
				}
				if sub != "" {
					for _, sl := range WrapPlain(sub, maxInt(contentW-4, 10)) {
						lines = append(lines, m.Theme.Muted.Render("    "+sl))
					}
				}
				endY := len(lines) - 1
				idx := unifiedIdx
				for ly := startY; ly <= endY; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly,
						X1:      0,
						X2:      paneW - 1,
						Target:  func(mod *Model) tea.Cmd { mod.SocialCursor = idx; return nil },
					})
				}
				if idx == m.SocialCursor {
					selStartY, selEndY = startY, endY
				}
			}
		}

		off := m.paneOffset("social_peers")
		if cursorChanged && selStartY >= 0 {
			if selStartY < off {
				off = selStartY
			} else if selEndY >= off+bodyH {
				off = maxInt(selEndY-bodyH+1, 0)
			}
		}
		rendered, relHits, maxOff, actualOff := RenderScrollablePane(ScrollablePane{
			ID:       "social_peers",
			Width:    paneW,
			Height:   bodyH,
			Lines:    lines,
			Hits:     hits,
			Offset:   off,
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("social_peers", actualOff)
		return titleLine, rendered, relHits, maxOff
	}

	if compact {
		topH := maxInt(panelH*52/100, 5)
		botH := maxInt(panelH-topH, 5)
		innerW := maxInt(width-4, 20)
		cInnerH := maxInt(topH-2, 3)
		pInnerH := maxInt(botH-2, 3)
		cRendered, cRelHits, cMaxOff := renderContactPane(innerW, cInnerH)
		pTitle, pRendered, pRelHits, pMaxOff := renderPeerPane(innerW, pInnerH)
		if m.paneMaxOffsets == nil {
			m.paneMaxOffsets = make(map[string]int)
		}
		m.paneMaxOffsets["__cur_social"] = m.SocialCursor
		m.registerPaneHits(2, topY+2, cRelHits)
		m.registerPaneRect("social_contacts", 2, topY+2, width-3, topY+1+cInnerH, cMaxOff)
		m.registerPaneHits(2, topY+1+topH+2, pRelHits)
		m.registerPaneRect("social_peers", 2, topY+1+topH+2, width-3, topY+1+topH+pInnerH, pMaxOff)
		topBox := m.Theme.PanelBox.Width(width - 2).Height(cInnerH).Render(cRendered)
		botBox := m.Theme.PanelBox.Width(width - 2).Height(pInnerH).Render(pTitle + "\n" + pRendered)
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 54 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	cRendered, cRelHits, cMaxOff := renderContactPane(leftW-4, innerH)
	pTitle, pRendered, pRelHits, pMaxOff := renderPeerPane(rightW-4, innerH)
	if m.paneMaxOffsets == nil {
		m.paneMaxOffsets = make(map[string]int)
	}
	m.paneMaxOffsets["__cur_social"] = m.SocialCursor
	m.registerPaneHits(2, topY+2, cRelHits)
	m.registerPaneRect("social_contacts", 2, topY+2, leftW-3, topY+1+innerH, cMaxOff)
	m.registerPaneHits(leftW+3, topY+3, pRelHits)
	m.registerPaneRect("social_peers", leftW+3, topY+3, width-3, topY+1+innerH, pMaxOff)
	leftBox := m.Theme.PanelBox.Width(leftW - 2).Height(innerH).Render(cRendered)
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(pTitle + "\n" + pRendered)
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func socialRelationBucket(rel string) int {
	switch rel {
	case "grandparent", "great_grandparent", "parent", "aunt_uncle":
		return 0
	case "child", "grandchild":
		return 2
	default:
		return 1
	}
}
