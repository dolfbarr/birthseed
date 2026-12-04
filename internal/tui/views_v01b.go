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

	type rowHit struct {
		relY int
		idx  int
	}
	var ownedHits []rowHit
	buildOwnedLines := func(innerW, maxLines int) []string {
		lines := []string{m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.business.owned"), innerW))}
		if len(bizList) == 0 {
			lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.business.empty"), innerW)))
			lines = append(lines, "")
			statusTxt := fmt.Sprintf("%s: %s  (%s: %s)",
				pickLang(ru, "Required Seed Capital", "Стартовый капитал"), seedText,
				pickLang(ru, "Your Cash", "Ваши деньги"), m.formatMoney(hud.CashLocal, hud.CashCurrency))
			if canAffordSeed {
				lines = append(lines, m.Theme.Positive.Render(FitWidth(statusTxt, innerW)))
			} else {
				lines = append(lines, m.Theme.Warning.Render(FitWidth(statusTxt, innerW)))
			}
			return lines
		}
		perMo := pickLang(ru, "/month", "/мес.")
		for i, bz := range bizList {
			if len(lines) >= maxLines {
				break
			}
			prefix := "  "
			if !m.BizFocusLaunch && i == m.BizCursor {
				prefix = "> "
			}
			mgr := pickLang(ru, "Self-Run", "Сам")
			if bz.HasGM {
				mgr = pickLang(ru, "Manager Hired", "С директором")
			}
			row := fmt.Sprintf("%s%s · %s%s · %s %d · %s",
				prefix, bz.Name, m.formatMoney(bz.MonthlyRevenue, bz.Currency), perMo,
				pickLang(ru, "Staff", "Штат"), bz.Headcount, mgr)
			row = FitWidth(row, innerW)
			ownedHits = append(ownedHits, rowHit{relY: len(lines), idx: i})
			if !m.BizFocusLaunch && i == m.BizCursor {
				lines = append(lines, m.Theme.Selected.Render(row))
			} else {
				lines = append(lines, m.Theme.Value.Render(row))
			}
			if len(lines) < maxLines {
				sub := fmt.Sprintf("    %s %.1f%% · %s %+.0f%% · %s %.0f%% · %s %s",
					pickLang(ru, "Share", "Доля"), bz.MarketShare*100,
					pickLang(ru, "Pricing", "Цена"), bz.PricingLever*100,
					pickLang(ru, "Marketing", "Маркетинг"), bz.MarketingLever*100,
					pickLang(ru, "Debt", "Долг"), m.formatMoney(bz.DebtPrincipal, bz.Currency))
				lines = append(lines, m.Theme.Muted.Render(FitWidth(sub, innerW)))
			}
			if bz.RivalReaction != "" && len(lines) < maxLines {
				lbl := fmt.Sprintf("    ! %s: %s", pickLang(ru, "Competitor", "Конкурент"), bz.RivalReactionText)
				lines = append(lines, m.Theme.Warning.Render(FitWidth(lbl, innerW)))
			}
		}
		return lines
	}

	var secHits []rowHit
	buildLaunchLines := func(innerW, maxLines int) []string {
		lines := []string{
			m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.business.launch"), innerW)),
			m.Theme.Muted.Render(FitWidth(fmt.Sprintf("%s: %s", pickLang(ru, "Minimum capital", "Мин. капитал"), seedText), innerW)),
		}
		for i, sec := range sectors {
			if len(lines) >= maxLines {
				break
			}
			prefix := "  "
			if (m.BizFocusLaunch || len(bizList) == 0) && i == m.BizSectorCursor {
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
			row := FitWidth(fmt.Sprintf("%s%s · %s · %s%s", prefix, name, seedText, risk, lockTag), innerW)
			secHits = append(secHits, rowHit{relY: len(lines), idx: i})
			if !canAffordSeed {
				lines = append(lines, m.Theme.Locked.Render(row))
			} else if (m.BizFocusLaunch || len(bizList) == 0) && i == m.BizSectorCursor {
				lines = append(lines, m.Theme.Selected.Render(row))
			} else {
				lines = append(lines, m.Theme.Value.Render(row))
			}
		}
		return lines
	}

	if compact {
		topH := maxInt(panelH*52/100, 5)
		botH := maxInt(panelH-topH, 5)
		innerW := maxInt(width-4, 20)
		oLines := buildOwnedLines(innerW, maxInt(topH-2, 3))
		sLines := buildLaunchLines(innerW, maxInt(botH-2, 3))
		for _, oh := range ownedHits {
			idx := oh.idx
			y := topY + 2 + oh.relY
			m.addHit(2, y, width-3, y, func(mod *Model) tea.Cmd { mod.BizFocusLaunch = false; mod.BizCursor = idx; return nil })
		}
		for _, sh := range secHits {
			idx := sh.idx
			y := topY + 1 + topH + 1 + sh.relY
			m.addHit(2, y, width-3, y, func(mod *Model) tea.Cmd {
				mod.BizFocusLaunch = true
				mod.BizSectorCursor = idx
				_, cmd := mod.handleBusinessKey("n")
				return cmd
			})
		}
		topBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(topH-2, 3)).Render(strings.Join(oLines, "\n"))
		botBox := m.Theme.PanelBox.Width(width - 2).Height(maxInt(botH-2, 3)).Render(strings.Join(sLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 54 / 100
	rightW := width - leftW - 1
	innerH := maxInt(panelH-2, 4)
	oLines := buildOwnedLines(leftW-4, innerH)
	sLines := buildLaunchLines(rightW-4, innerH)
	for _, oh := range ownedHits {
		idx := oh.idx
		y := topY + 2 + oh.relY
		m.addHit(2, y, leftW-3, y, func(mod *Model) tea.Cmd { mod.BizFocusLaunch = false; mod.BizCursor = idx; return nil })
	}
	for _, sh := range secHits {
		idx := sh.idx
		y := topY + 2 + sh.relY
		m.addHit(leftW+3, y, width-3, y, func(mod *Model) tea.Cmd {
			mod.BizFocusLaunch = true
			mod.BizSectorCursor = idx
			_, cmd := mod.handleBusinessKey("n")
			return cmd
		})
	}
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
