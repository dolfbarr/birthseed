package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// OpenFamilyTreeModal opens the v0.21.2 5-tier Family Tree & Dynasty Lineage modal.
func (m *Model) OpenFamilyTreeModal(returnToEnd bool) {
	if !returnToEnd {
		m.pauseForModal()
	}
	m.openModal("family_tree")
	m.FamilyTreeReturnToEnd = returnToEnd
	m.FamilyTreeCursor = 0
	m.setPaneOffset("family_tree_body", 0)
}

func (m *Model) handleFamilyTreeModalKey(key string) (tea.Model, tea.Cmd) {
	ft := m.client().QueryFamilyTree(m.Lang)
	maxIdx := len(ft.Nodes) - 1
	if m.FamilyTreeTab == 1 {
		maxIdx = len(ft.Ancestors) - 1
	}
	if maxIdx < 0 {
		maxIdx = 0
	}
	m.FamilyTreeCursor = clampInt(m.FamilyTreeCursor, 0, maxIdx)

	switch key {
	case "esc", "y":
		m.popModal("family_tree")
		retEnd := m.FamilyTreeReturnToEnd
		m.FamilyTreeReturnToEnd = false
		if retEnd {
			m.openModal("end_screen")
			return m, nil
		}
		return m, m.maybeResumeAutoPlay()
	case "tab":
		if !m.FamilyTreeReturnToEnd && !m.HasModal("end_screen") {
			m.MinimizeActiveModal()
		}
		return m, nil
	case "left", "h", "1":
		m.FamilyTreeTab = 0
		m.FamilyTreeCursor = 0
		m.setPaneOffset("family_tree_body", 0)
		return m, nil
	case "right", "2":
		m.FamilyTreeTab = 1
		m.FamilyTreeCursor = 0
		m.setPaneOffset("family_tree_body", 0)
		return m, nil
	case "l":
		m.ToggleLang()
		return m, nil
	case "up", "k":
		if m.FamilyTreeCursor > 0 {
			m.FamilyTreeCursor--
		}
		return m, nil
	case "down", "j":
		if m.FamilyTreeCursor < maxIdx {
			m.FamilyTreeCursor++
		}
		return m, nil
	case "pgup":
		m.FamilyTreeCursor = clampInt(m.FamilyTreeCursor-5, 0, maxIdx)
		m.setPaneOffset("family_tree_body", maxInt(m.paneOffset("family_tree_body")-5, 0))
		return m, nil
	case "pgdown":
		m.FamilyTreeCursor = clampInt(m.FamilyTreeCursor+5, 0, maxIdx)
		m.setPaneOffset("family_tree_body", m.paneOffset("family_tree_body")+5)
		return m, nil
	case "enter":
		if m.FamilyTreeTab == 0 && !m.HasModal("end_screen") && !m.FamilyTreeReturnToEnd &&
			m.FamilyTreeCursor >= 0 && m.FamilyTreeCursor < len(ft.Nodes) {
			sel := ft.Nodes[m.FamilyTreeCursor]
			if sel.IsActiveActor {
				m.popModal("family_tree")
				m.ActiveTab = TabDesk
				return m, m.maybeResumeAutoPlay()
			}
			soc := m.client().QuerySocial(m.Lang)
			foundIdx := -1
			for i, c := range soc.Contacts {
				if c.PersonID == sel.PersonID {
					foundIdx = i
					break
				}
			}
			if foundIdx < 0 {
				for i, p := range soc.Peers {
					if p.PersonID == sel.PersonID {
						foundIdx = len(soc.Contacts) + i
						break
					}
				}
			}
			if foundIdx < 0 {
				for i, mem := range soc.Memorial {
					if mem.PersonID == sel.PersonID {
						foundIdx = len(soc.Contacts) + len(soc.Peers) + i
						break
					}
				}
			}
			if foundIdx >= 0 {
				m.popModal("family_tree")
				m.ActiveTab = TabSocial
				m.WorldSubTab = worldSubPeople
				m.SocialCursor = foundIdx
				return m, m.maybeResumeAutoPlay()
			}
			m.StatusMsg = pickLang(m.Lang == "ru", "Direct contact card not in social feed.", "Для этого родственника нет отдельной карточки.")
		}
		return m, nil
	}
	return m, nil
}

// RenderFamilyTreeModal renders the v0.21.2 5-tier Family Tree & Dynasty Lineage explorer.
func (m *Model) RenderFamilyTreeModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	ft := m.client().QueryFamilyTree(m.Lang)

	compact := height <= 25 || width < 96
	boxW := minInt(width-4, 96)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	title := pickLang(ru, "Family Tree & Dynasty Lineage", "Семейное древо и хроника династии")
	canMinimize := !m.FamilyTreeReturnToEnd && !m.HasModal("end_screen")
	var lines []string
	if canMinimize {
		minBtn := m.tr("ui.dock.minimize_btn")
		lines = append(lines, joinLeftRightOpt(
			m.Theme.PanelTitle.Render(TruncateTail(title, maxInt(innerW-ansi.StringWidth(minBtn)-2, 16), m.Theme.ASCII)),
			m.Theme.Badge.Render(minBtn),
			innerW,
			m.Theme.ASCII,
		))
		minW := ansi.StringWidth(minBtn)
		hits = append(hits, hitSpec{
			relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
			cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil },
		})
	} else {
		lines = append(lines, m.Theme.PanelTitle.Render(TruncateTail(title, innerW, m.Theme.ASCII)))
	}

	surname := ft.DynastySurname
	if surname == "" {
		surname = pickLang(ru, "Lineage", "Род")
	}
	summaryStr := fmt.Sprintf("%s: %s · %s %d · %s: %d / %s: %d",
		pickLang(ru, "Dynasty", "Династия"), surname,
		pickLang(ru, "Gen", "Пок."), ft.DynastyGeneration,
		pickLang(ru, "Living", "Живых"), ft.LivingCount,
		pickLang(ru, "Deceased", "Ушедших"), ft.DeceasedCount,
	)
	if ft.HeirloomCount > 0 {
		hBonus := ft.HeirloomResaleText
		if hBonus == "" {
			hBonus = "+0%"
		}
		summaryStr += fmt.Sprintf(" · %s: %d (%s)", pickLang(ru, "Heirlooms", "Реликвии"), ft.HeirloomCount, hBonus)
	}
	lines = append(lines, ClampLine(m.Theme.Muted.Render(TruncateTail(summaryStr, innerW, m.Theme.ASCII)), innerW))

	tab0Lbl := pickLang(ru, "[1: Family Tree]", "[1: Семейное древо]")
	tab1Lbl := fmt.Sprintf(pickLang(ru, "[2: Dynasty Lineage (%d)]", "[2: Поколения предков (%d)]"), len(ft.Ancestors))
	tab0St, tab1St := m.Theme.Selected, m.Theme.Muted
	if m.FamilyTreeTab == 1 {
		tab0St, tab1St = m.Theme.Muted, m.Theme.Selected
	}
	tabRelY := len(lines)
	lines = append(lines, ClampLine(tab0St.Render(tab0Lbl)+"  "+tab1St.Render(tab1Lbl), innerW))
	t0w := ansi.StringWidth(tab0Lbl)
	t1w := ansi.StringWidth(tab1Lbl)
	hits = append(hits,
		hitSpec{
			relX: 0, relY: tabRelY, w: t0w,
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleFamilyTreeModalKey("1"); return cmd },
		},
		hitSpec{
			relX: t0w + 2, relY: tabRelY, w: t1w,
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleFamilyTreeModalKey("2"); return cmd },
		},
	)
	lines = append(lines, m.Theme.RuleLine(innerW))

	buildBody := func(w int) ([]string, []PaneHit, []int) {
		var bl []string
		var ph []PaneHit
		var rowLines []int
		if m.FamilyTreeTab == 0 {
			maxIdx := maxInt(len(ft.Nodes)-1, 0)
			cur := clampInt(m.FamilyTreeCursor, 0, maxIdx)
			rowLines = make([]int, len(ft.Nodes))
			if len(ft.Nodes) == 0 {
				bl = append(bl, WrapStyledLines(pickLang(ru, "No family members recorded yet.", "Записи о семье пока отсутствуют."), w, m.Theme.Muted)...)
				return bl, ph, rowLines
			}
			prevTier := -999
			ageUnit := pickLang(ru, "y", " л.")
			for i, n := range ft.Nodes {
				if n.Tier != prevTier {
					if prevTier != -999 {
						bl = append(bl, "")
					}
					bl = append(bl, m.Theme.SectionHeader.Render(TruncateTail(n.TierLabel, w, m.Theme.ASCII)))
					prevTier = n.Tier
				}
				rowLines[i] = len(bl)
				prefix := "  "
				rowSt := m.Theme.Value
				if i == cur {
					prefix = "> "
					rowSt = m.Theme.Selected
				} else if !n.Alive {
					rowSt = m.Theme.Muted
				}
				var tags []string
				if n.IsActiveActor {
					tags = append(tags, pickLang(ru, "[You]", "[Вы]"))
				}
				if !n.Alive {
					deadLbl := n.StatusText
					if deadLbl == "" {
						deadLbl = pickLang(ru, "Deceased", "Ушедший из жизни")
					}
					tags = append(tags, "["+deadLbl+"]")
				}
				if n.StageText != "" {
					tags = append(tags, "["+n.StageText+"]")
				}
				if n.TypologyFogTier >= 2 && n.TypologyBadge != "" {
					bTxt := n.TypologyBadge
					if m.Theme.ASCII {
						bTxt = n.TypologyArchetype
					}
					if n.TypologyArchetype != "" && !m.Theme.ASCII {
						tags = append(tags, bTxt+" "+n.TypologyArchetype)
					} else if bTxt != "" {
						tags = append(tags, bTxt)
					}
				}
				tagStr := ""
				if len(tags) > 0 {
					tagStr = " " + strings.Join(tags, " ")
				}
				hdr := fmt.Sprintf("%s%s (%d%s) · %s%s", prefix, n.Name, n.AgeYears, ageUnit, n.RelationText, tagStr)
				startY := len(bl)
				for _, wl := range WrapPlain(hdr, w) {
					bl = append(bl, rowSt.Render(wl))
				}
				var meta []string
				if n.OccupationText != "" {
					meta = append(meta, n.OccupationText)
				}
				if n.CityName != "" {
					meta = append(meta, n.CityName)
				}
				if n.SpouseName != "" {
					meta = append(meta, pickLang(ru, "Spouse: ", "В браке с: ")+n.SpouseName)
				}
				if n.ChildrenCount > 0 {
					meta = append(meta, fmt.Sprintf("%s: %d", pickLang(ru, "Children", "Дети"), n.ChildrenCount))
				}
				if len(meta) > 0 {
					for _, wl := range WrapPlain("    "+strings.Join(meta, " · "), w) {
						bl = append(bl, m.Theme.Muted.Render(wl))
					}
				}
				endY := len(bl) - 1
				idxCopy := i
				for ly := startY; ly <= endY; ly++ {
					ph = append(ph, PaneHit{
						LineIdx: ly, X1: 0, X2: maxInt(w-1, 0),
						Target: func(mod *Model) tea.Cmd {
							mod.FamilyTreeCursor = idxCopy
							if !mod.HasModal("end_screen") && !mod.FamilyTreeReturnToEnd {
								_, cmd := mod.handleFamilyTreeModalKey("enter")
								return cmd
							}
							return nil
						},
					})
				}
			}
			return bl, ph, rowLines
		}

		// Tab 1: Dynasty Lineage & Ancestors
		maxIdx := maxInt(len(ft.Ancestors)-1, 0)
		cur := clampInt(m.FamilyTreeCursor, 0, maxIdx)
		rowLines = make([]int, len(ft.Ancestors))
		if len(ft.Ancestors) == 0 {
			bl = append(bl, WrapStyledLines(pickLang(ru,
				"First generation active. Pass your dynasty to an heir (age 55+ or post-mortem) to record ancestral legacies here.",
				"Идёт первое поколение династии. Передайте эстафету наследнику (с 55 лет или после смерти), чтобы открыть родовую хронику."), w, m.Theme.Muted)...)
			return bl, ph, rowLines
		}
		for i, anc := range ft.Ancestors {
			rowLines[i] = len(bl)
			prefix := "  "
			rowSt := m.Theme.Value
			if i == cur {
				prefix = "> "
				rowSt = m.Theme.Selected
			}
			hdr := fmt.Sprintf("%s%s %d — %s (%s)", prefix, pickLang(ru, "Gen", "Пок."), anc.Generation, anc.Name, anc.LifespanText)
			startY := len(bl)
			for _, wl := range WrapPlain(hdr, w) {
				bl = append(bl, rowSt.Render(wl))
			}
			var details []string
			if anc.FinalNetWorthText != "" {
				details = append(details, pickLang(ru, "Final Net Worth: ", "Капитал: ")+anc.FinalNetWorthText)
			}
			if anc.CareerText != "" {
				details = append(details, anc.CareerText)
			}
			if anc.CountryName != "" {
				details = append(details, anc.CountryName)
			}
			if anc.DeathCauseText != "" {
				details = append(details, pickLang(ru, "Cause: ", "Исход: ")+anc.DeathCauseText)
			}
			if len(details) > 0 {
				for _, wl := range WrapPlain("    "+strings.Join(details, " · "), w) {
					bl = append(bl, m.Theme.Muted.Render(wl))
				}
			}
			endY := len(bl) - 1
			idxCopy := i
			for ly := startY; ly <= endY; ly++ {
				ph = append(ph, PaneHit{
					LineIdx: ly, X1: 0, X2: maxInt(w-1, 0),
					Target: func(mod *Model) tea.Cmd { mod.FamilyTreeCursor = idxCopy; return nil },
				})
			}
		}
		return bl, ph, rowLines
	}

	chromeH := len(lines) + 2 + 2*padV + 2
	paneH := minInt(maxInt(height-chromeH-1, 5), 20)
	if compact {
		paneH = minInt(maxInt(height-chromeH-1, 4), 13)
	}
	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}

	reqOff := m.paneOffset("family_tree_body")
	if m.FamilyTreeCursor >= 0 && m.FamilyTreeCursor < len(rowLines) {
		rl := rowLines[m.FamilyTreeCursor]
		reqOff = m.ensureCursorVisible("family_tree_body", m.FamilyTreeTab*10000+m.FamilyTreeCursor, rl, rl, paneH)
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "family_tree_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("family_tree_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))

	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	footRelY := len(lines)
	if m.FamilyTreeTab == 0 && !m.HasModal("end_screen") && !m.FamilyTreeReturnToEnd {
		inspectBtn := pickLang(ru, "[Enter: Inspect]", "[Enter: Контакт]")
		rightBtns := inspectBtn + " " + closeBtn
		footLeft := pickLang(ru, "1/2 Tab · Up/Down Move · L Lang", "1/2 Вкладка · Вверх/Вниз · L Язык")
		lines = append(lines, joinLeftRightOpt(
			m.Theme.Footer.Render(TruncateTail(footLeft, maxInt(innerW-ansi.StringWidth(rightBtns)-2, 10), m.Theme.ASCII)),
			m.Theme.Positive.Render(inspectBtn)+" "+m.Theme.Muted.Render(closeBtn),
			innerW, m.Theme.ASCII,
		))
		rw := ansi.StringWidth(rightBtns)
		iw := ansi.StringWidth(inspectBtn)
		cw := ansi.StringWidth(closeBtn)
		rightX := maxInt(innerW-rw, 0)
		hits = append(hits,
			hitSpec{
				relX: rightX, relY: footRelY, w: iw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleFamilyTreeModalKey("enter"); return cmd },
			},
			hitSpec{
				relX: rightX + iw + 1, relY: footRelY, w: cw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleFamilyTreeModalKey("esc"); return cmd },
			},
		)
	} else {
		footLeft := pickLang(ru, "1/2 Tab · Up/Down Move · L Lang", "1/2 Вкладка · Вверх/Вниз · L Язык")
		lines = append(lines, joinLeftRightOpt(
			m.Theme.Footer.Render(TruncateTail(footLeft, maxInt(innerW-ansi.StringWidth(closeBtn)-2, 10), m.Theme.ASCII)),
			m.Theme.Muted.Render(closeBtn),
			innerW, m.Theme.ASCII,
		))
		cw := ansi.StringWidth(closeBtn)
		hits = append(hits, hitSpec{
			relX: maxInt(innerW-cw, 0), relY: footRelY, w: cw,
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleFamilyTreeModalKey("esc"); return cmd },
		})
	}

	modal := m.Theme.RenderModalSurface(boxW, padV, padX, false, strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV

	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("family_tree_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}
