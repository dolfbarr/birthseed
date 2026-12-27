package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/tui/kit"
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
	m.FamilyTreeCursor = kit.ClampInt(m.FamilyTreeCursor, 0, maxIdx)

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
		m.FamilyTreeCursor = kit.ClampInt(m.FamilyTreeCursor-5, 0, maxIdx)
		m.setPaneOffset("family_tree_body", max(m.paneOffset("family_tree_body")-5, 0))
		return m, nil
	case "pgdown":
		m.FamilyTreeCursor = kit.ClampInt(m.FamilyTreeCursor+5, 0, maxIdx)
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
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Direct contact card not in social feed.", "Для этого родственника нет отдельной карточки.")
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

	fm := kit.ComputeModalFrame(width, height, 96, 76)
	compact := fm.Compact
	innerW := fm.InnerW

	var hits []modalHitSpec
	var lines []string
	title := kit.PickLang(ru, "Family Tree & Dynasty Lineage", "Семейное древо и хроника династии")
	canMinimize := !m.FamilyTreeReturnToEnd && !m.HasModal("end_screen")
	m.appendModalHeader(title, canMinimize, innerW, &lines, &hits)

	surname := ft.DynastySurname
	if surname == "" {
		surname = kit.PickLang(ru, "Lineage", "Род")
	}
	summaryStr := fmt.Sprintf("%s: %s · %s %d · %s: %d / %s: %d",
		kit.PickLang(ru, "Dynasty", "Династия"), surname,
		kit.PickLang(ru, "Gen", "Пок."), ft.DynastyGeneration,
		kit.PickLang(ru, "Living", "Живых"), ft.LivingCount,
		kit.PickLang(ru, "Deceased", "Ушедших"), ft.DeceasedCount,
	)
	if ft.HeirloomCount > 0 {
		hBonus := ft.HeirloomResaleText
		if hBonus == "" {
			hBonus = "+0%"
		}
		summaryStr += fmt.Sprintf(" · %s: %d (%s)", kit.PickLang(ru, "Heirlooms", "Реликвии"), ft.HeirloomCount, hBonus)
	}
	lines = append(lines, ClampLine(m.Theme.Muted.Render(TruncateTail(summaryStr, innerW, m.Theme.ASCII)), innerW))

	m.renderModalTabRow([]modalTabSpec{
		{
			label: kit.PickLang(ru, "[1: Family Tree]", "[1: Семейное древо]"),
			cb:    func(mod *Model) tea.Cmd { _, cmd := mod.handleFamilyTreeModalKey("1"); return cmd },
		},
		{
			label: fmt.Sprintf(kit.PickLang(ru, "[2: Dynasty Lineage (%d)]", "[2: Поколения предков (%d)]"), len(ft.Ancestors)),
			cb:    func(mod *Model) tea.Cmd { _, cmd := mod.handleFamilyTreeModalKey("2"); return cmd },
		},
	}, m.FamilyTreeTab, " ", innerW, &lines, &hits)
	lines = append(lines, m.Theme.RuleLine(innerW))

	buildBody := func(w int) ([]string, []PaneHit, []int) {
		var bl []string
		var ph []PaneHit
		var rowLines []int
		if m.FamilyTreeTab == 0 {
			maxIdx := max(len(ft.Nodes)-1, 0)
			cur := kit.ClampInt(m.FamilyTreeCursor, 0, maxIdx)
			rowLines = make([]int, len(ft.Nodes))
			if len(ft.Nodes) == 0 {
				bl = append(bl, WrapStyledLines(kit.PickLang(ru, "No family members recorded yet.", "Записи о семье пока отсутствуют."), w, m.Theme.Muted)...)
				return bl, ph, rowLines
			}
			prevTier := -999
			ageUnit := kit.PickLang(ru, "y", " л.")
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
					tags = append(tags, kit.PickLang(ru, "[You]", "[Вы]"))
				}
				if !n.Alive {
					deadLbl := n.StatusText
					if deadLbl == "" {
						deadLbl = kit.PickLang(ru, "Deceased", "Ушедший из жизни")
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
					meta = append(meta, kit.PickLang(ru, "Spouse: ", "В браке с: ")+n.SpouseName)
				}
				if n.ChildrenCount > 0 {
					meta = append(meta, fmt.Sprintf("%s: %d", kit.PickLang(ru, "Children", "Дети"), n.ChildrenCount))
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
						LineIdx: ly, X1: 0, X2: max(w-1, 0),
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
		maxIdx := max(len(ft.Ancestors)-1, 0)
		cur := kit.ClampInt(m.FamilyTreeCursor, 0, maxIdx)
		rowLines = make([]int, len(ft.Ancestors))
		if len(ft.Ancestors) == 0 {
			bl = append(bl, WrapStyledLines(kit.PickLang(ru,
				"First generation active. Pass your dynasty to an heir (age 55+ or post-mortem) to record ancestral legacies here.",
				"Идёт первое поколение династии. Передайте эстафету наследнику (с 55 лет или после смерти), чтобы открыть родовую хронику."),

				w, m.Theme.Muted)...)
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
			hdr := fmt.Sprintf("%s%s %d — %s (%s)", prefix, kit.PickLang(ru, "Gen", "Пок."), anc.Generation, anc.Name, anc.LifespanText)
			startY := len(bl)
			for _, wl := range WrapPlain(hdr, w) {
				bl = append(bl, rowSt.Render(wl))
			}
			var details []string
			if anc.FinalNetWorthText != "" {
				details = append(details, kit.PickLang(ru, "Final Net Worth: ", "Капитал: ")+anc.FinalNetWorthText)
			}
			if anc.CareerText != "" {
				details = append(details, anc.CareerText)
			}
			if anc.CountryName != "" {
				details = append(details, anc.CountryName)
			}
			if anc.DeathCauseText != "" {
				details = append(details, kit.PickLang(ru, "Cause: ", "Исход: ")+anc.DeathCauseText)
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
					LineIdx: ly, X1: 0, X2: max(w-1, 0),
					Target: func(mod *Model) tea.Cmd { mod.FamilyTreeCursor = idxCopy; return nil },
				})
			}
		}
		return bl, ph, rowLines
	}

	chromeH := len(lines) + 2 + 2*fm.PadV + 2
	paneH := min(max(height-chromeH-1, 5), 20)
	if compact {
		paneH = min(max(height-chromeH-1, 4), 13)
	}
	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}
	selStart, selEnd := -1, -1
	if m.FamilyTreeCursor >= 0 && m.FamilyTreeCursor < len(rowLines) {
		selStart, selEnd = rowLines[m.FamilyTreeCursor], rowLines[m.FamilyTreeCursor]
	}
	pane := m.renderModalScrollBodyRange("family_tree_body", innerW, paneH, m.FamilyTreeTab*10000+m.FamilyTreeCursor, selStart, selEnd, bodyLines, paneHits, &lines)
	lines = append(lines, m.Theme.RuleLine(innerW))

	var footBtns []modalActionBtn
	if m.FamilyTreeTab == 0 && !m.HasModal("end_screen") && !m.FamilyTreeReturnToEnd {
		footBtns = append(footBtns, modalActionBtn{
			label: kit.PickLang(ru, "[Enter: Inspect]", "[Enter: Контакт]"),
			style: m.Theme.Positive,
			cb:    func(mod *Model) tea.Cmd { _, cmd := mod.handleFamilyTreeModalKey("enter"); return cmd },
		})
	}
	footBtns = append(footBtns, modalActionBtn{
		label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"),
		style: m.Theme.Muted,
		cb:    func(mod *Model) tea.Cmd { _, cmd := mod.handleFamilyTreeModalKey("esc"); return cmd },
	})
	m.appendModalFooterActions(kit.PickLang(ru, "1/2 Tab · Up/Down Move · L Lang", "1/2 Вкладка · Вверх/Вниз · L Язык"), footBtns, innerW, &lines, &hits)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}
