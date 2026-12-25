package tui

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
	"birthseed/internal/tui/kit"
)

type sanctuaryActionRow struct {
	label  string
	detail string
	badge  string
	cmd    kernel.CommandEnvelope
	valid  bool
}

func parseEntityIDStr(s wire.EntityIDStr) kernel.EntityID {
	v, err := strconv.ParseUint(strings.TrimSpace(string(s)), 10, 64)
	if err != nil {
		return 0
	}
	return kernel.EntityID(v)
}

func mapStr(m map[string]any, key string) string {
	if v, ok := m[key]; ok {
		if s, okS := v.(string); okS {
			return s
		}
	}
	return ""
}

// OpenSanctuaryModal opens the v2.23.0 Wave N Passion Projects, Collections & Home Sanctuary/Homestead modal (UP-65 / UP-69).
func (m *Model) OpenSanctuaryModal(tab int) {
	m.pauseForModal()
	m.openModal("sanctuary")
	m.SanctuaryTab = clampInt(tab, 0, 2)
	m.SanctuaryCursor = 0
	m.SanctuaryNotice = ""
	m.setPaneOffset("sanctuary_body", 0)
}

func (m *Model) buildSanctuaryRows(sanc sim.SanctuaryView) []sanctuaryActionRow {
	ru := m.Lang == "ru"
	var rows []sanctuaryActionRow
	switch m.SanctuaryTab {
	case 0: // Passion Projects (advance active + start new)
		for _, pp := range sanc.PassionProjects {
			if pp.Completed {
				continue
			}
			raw, _ := sim.MarshalPayload(sim.AdvancePassionProjectPayload{ProjectID: pp.ID})
			lbl := pp.Name
			if pp.Title != "" {
				lbl = pp.Title
			}
			rows = append(rows, sanctuaryActionRow{
				label:  fmt.Sprintf("%s (%d/%d%s)", lbl, pp.ProgressMonths, pp.TargetMonths, pickLang(ru, "m", "м")),
				detail: pickLang(ru, "Advance active passion project", "Продвинуть проект мечты"),
				badge:  pickLang(ru, "[Advance]", "[Продвинуть]"),
				cmd:    kernel.CommandEnvelope{Type: sim.CmdAdvancePassionProject, Payload: raw},
				valid:  true,
			})
		}
		for _, opt := range sanc.PassionOptions {
			kind := mapStr(opt, "kind")
			name := mapStr(opt, "name")
			cost := mapStr(opt, "cost_text")
			raw, _ := sim.MarshalPayload(sim.StartPassionProjectPayload{Kind: kind, Title: name})
			rows = append(rows, sanctuaryActionRow{
				label:  name,
				detail: mapStr(opt, "desc"),
				badge:  fmt.Sprintf("%s %s", pickLang(ru, "[Start]", "[Начать]"), cost),
				cmd:    kernel.CommandEnvelope{Type: sim.CmdStartPassionProject, Payload: raw},
				valid:  true,
			})
		}

	case 1: // Collections (acquire pieces + loan completed sets to museum)
		for _, col := range sanc.Collections {
			if col.Completed && !col.MuseumLoan {
				raw, _ := sim.MarshalPayload(sim.LoanCollectionToMuseumPayload{CollectionID: col.ID})
				rows = append(rows, sanctuaryActionRow{
					label:  fmt.Sprintf("%s (%d/%d)", col.Name, col.OwnedCount, col.TotalCount),
					detail: pickLang(ru, "Loan completed collection to museum", "Передать коллекцию в музей"),
					badge:  pickLang(ru, "[Museum Loan]", "[В музей]"),
					cmd:    kernel.CommandEnvelope{Type: sim.CmdLoanCollectionToMuseum, Payload: raw},
					valid:  true,
				})
			}
			for _, pc := range col.Pieces {
				if pc.Owned {
					continue
				}
				raw, _ := sim.MarshalPayload(sim.AcquireCollectionPiecePayload{
					CollectionID: col.ID,
					PieceID:      pc.PieceID,
				})
				rows = append(rows, sanctuaryActionRow{
					label:  fmt.Sprintf("%s · %s", col.Name, pc.Name),
					detail: fmt.Sprintf("%d/%d", col.OwnedCount, col.TotalCount),
					badge:  pc.PriceText,
					cmd:    kernel.CommandEnvelope{Type: sim.CmdAcquireCollectionPiece, Payload: raw},
					valid:  true,
				})
			}
		}

	case 2: // Sanctuary Rooms, Decor & Homestead
		if sanc.Homestead.Active {
			raw, _ := sim.MarshalPayload(sim.TendHomesteadPayload{})
			badge := pickLang(ru, "[Tend]", "[Уход]")
			if sanc.Homestead.TendedThisSeason {
				badge = pickLang(ru, "[Tended]", "[Ухожено]")
			}
			rows = append(rows, sanctuaryActionRow{
				label:  fmt.Sprintf("%s · %s %.0f%%", sanc.Homestead.Name, pickLang(ru, "Soil", "Почва"), sanc.Homestead.SoilHealth),
				detail: fmt.Sprintf(pickLang(ru, "Grocery offset -%d%% · Harvests: %d", "Экономия на еде -%d%% · Урожаев: %d"), sanc.Homestead.GroceryOffsetPct, sanc.Homestead.TotalHarvests),
				badge:  badge,
				cmd:    kernel.CommandEnvelope{Type: sim.CmdTendHomestead, Payload: raw},
				valid:  !sanc.Homestead.TendedThisSeason,
			})
		}
		if len(sanc.Properties) > 0 {
			m.SanctuaryPropIdx = clampInt(m.SanctuaryPropIdx, 0, len(sanc.Properties)-1)
			pr := sanc.Properties[m.SanctuaryPropIdx]
			pid := parseEntityIDStr(pr.PropertyID)
			for _, opt := range sanc.RoomOptions {
				rKind := mapStr(opt, "kind")
				rName := mapStr(opt, "name")
				rCost := mapStr(opt, "cost_text")
				raw, _ := sim.MarshalPayload(sim.RenovatePropertyRoomPayload{PropertyID: pid, RoomKind: rKind})
				rows = append(rows, sanctuaryActionRow{
					label:  fmt.Sprintf("%s: %s", pickLang(ru, "Room", "Комната"), rName),
					detail: mapStr(opt, "desc"),
					badge:  rCost,
					cmd:    kernel.CommandEnvelope{Type: sim.CmdRenovatePropertyRoom, Payload: raw},
					valid:  true,
				})
			}
			for _, opt := range sanc.DecorOptions {
				styleID := mapStr(opt, "style")
				dName := mapStr(opt, "name")
				raw, _ := sim.MarshalPayload(sim.SetPropertyDecorPayload{PropertyID: pid, DecorStyle: styleID})
				badge := pickLang(ru, "[Set Decor]", "[Декор]")
				if pr.DecorStyle == styleID {
					badge = pickLang(ru, "[Active]", "[Текущий]")
				}
				rows = append(rows, sanctuaryActionRow{
					label:  fmt.Sprintf("%s: %s", pickLang(ru, "Decor", "Стиль"), dName),
					detail: pr.Name,
					badge:  badge,
					cmd:    kernel.CommandEnvelope{Type: sim.CmdSetPropertyDecor, Payload: raw},
					valid:  pr.DecorStyle != styleID,
				})
			}
			if !sanc.Homestead.Active {
				for _, opt := range sanc.HomesteadOpts {
					hKind := mapStr(opt, "kind")
					hName := mapStr(opt, "name")
					hCost := mapStr(opt, "cost_text")
					raw, _ := sim.MarshalPayload(sim.EstablishHomesteadPayload{PropertyID: pid, Kind: hKind})
					rows = append(rows, sanctuaryActionRow{
						label:  fmt.Sprintf("%s: %s", pickLang(ru, "Homestead", "Поместье"), hName),
						detail: mapStr(opt, "desc"),
						badge:  hCost,
						cmd:    kernel.CommandEnvelope{Type: sim.CmdEstablishHomestead, Payload: raw},
						valid:  true,
					})
				}
			}
		}
	}
	return rows
}

func (m *Model) handleSanctuaryModalKey(key string) (tea.Model, tea.Cmd) {
	if m.client() == nil {
		m.popModal("sanctuary")
		return m, m.maybeResumeAutoPlay()
	}
	sanc := m.client().QuerySanctuary(m.Lang)
	rows := m.buildSanctuaryRows(sanc)
	m.SanctuaryCursor = clampInt(m.SanctuaryCursor, 0, maxInt(len(rows)-1, 0))

	switch key {
	case "esc":
		m.popModal("sanctuary")
		m.SanctuaryNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "1":
		m.SanctuaryTab = 0
		m.SanctuaryCursor = 0
		m.SanctuaryNotice = ""
	case "2":
		m.SanctuaryTab = 1
		m.SanctuaryCursor = 0
		m.SanctuaryNotice = ""
	case "3":
		m.SanctuaryTab = 2
		m.SanctuaryCursor = 0
		m.SanctuaryNotice = ""
	case "tab", "right":
		m.SanctuaryTab = (m.SanctuaryTab + 1) % 3
		m.SanctuaryCursor = 0
		m.SanctuaryNotice = ""
	case "left":
		m.SanctuaryTab = (m.SanctuaryTab + 2) % 3
		m.SanctuaryCursor = 0
		m.SanctuaryNotice = ""
	case "p":
		if m.SanctuaryTab == 2 && len(sanc.Properties) > 1 {
			m.SanctuaryPropIdx = (m.SanctuaryPropIdx + 1) % len(sanc.Properties)
			m.SanctuaryCursor = 0
			m.SanctuaryNotice = ""
		}
	case "up", "k":
		if m.SanctuaryCursor > 0 {
			m.SanctuaryCursor--
			m.SanctuaryNotice = ""
		}
	case "down", "j":
		if m.SanctuaryCursor+1 < len(rows) {
			m.SanctuaryCursor++
			m.SanctuaryNotice = ""
		}
	case "enter":
		if len(rows) > 0 {
			sel := rows[m.SanctuaryCursor]
			prev := m.client().Preview(m.Lang, sel.cmd)
			if !prev.Valid {
				m.SanctuaryNotice = prev.ErrorText
				return m, nil
			}
			if _, err := m.client().Apply(sel.cmd); err != nil {
				m.SanctuaryNotice = m.client().FormatCommandError(m.Lang, err)
				return m, nil
			}
			m.syncActiveTimelineHead()
			title := humanCommandTitle(sel.cmd.Type, m.Lang == "ru")
			m.SanctuaryNotice = title
			m.SetToast(title, ToastSuccess)
			return m, nil
		}
	}
	return m, nil
}

// RenderSanctuaryModal renders Passion Projects, Collections, and Sanctuary Rooms/Decor/Homestead (UP-65).
func (m *Model) RenderSanctuaryModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	sanc := m.client().QuerySanctuary(m.Lang)
	rows := m.buildSanctuaryRows(sanc)
	m.SanctuaryCursor = clampInt(m.SanctuaryCursor, 0, maxInt(len(rows)-1, 0))

	fm := kit.ComputeModalFrame(width, height, 96, 76)
	innerW := fm.InnerW

	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	title := pickLang(ru, "Passion Projects, Collections & Sanctuary", "Проекты мечты, коллекции и дом")
	hdrLine := m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(TruncateTail(title, maxInt(innerW-ansi.StringWidth(closeBtn)-2, 12), m.Theme.ASCII)), m.Theme.Muted.Render(closeBtn), innerW)

	tabs := []string{
		pickLang(ru, "[1] Passion Projects", "[1] Проекты мечты"),
		pickLang(ru, "[2] Collections", "[2] Коллекции"),
		pickLang(ru, "[3] Sanctuary & Homestead", "[3] Комнаты и поместье"),
	}
	if fm.Compact {
		tabs = []string{
			pickLang(ru, "[1]Passion", "[1]Проекты"),
			pickLang(ru, "[2]Collect", "[2]Коллекц."),
			pickLang(ru, "[3]Home", "[3]Дом"),
		}
	}
	var tabParts []string
	for i, lbl := range tabs {
		if i == m.SanctuaryTab {
			tabParts = append(tabParts, m.Theme.Selected.Render(lbl))
		} else {
			tabParts = append(tabParts, m.Theme.Muted.Render(lbl))
		}
	}
	tabLine := ClampLine(strings.Join(tabParts, "  "), innerW)

	buildBody := func(w int) []string {
		var b []string
		if m.SanctuaryTab == 2 && len(sanc.Properties) > 0 {
			pr := sanc.Properties[clampInt(m.SanctuaryPropIdx, 0, len(sanc.Properties)-1)]
			propInfo := fmt.Sprintf("%s: %s · %s %d/%d",
				pickLang(ru, "Property", "Объект"), pr.Name,
				pickLang(ru, "Rooms", "Комнаты"), len(pr.Rooms), pr.MaxRooms)
			if pr.DecorLabel != "" {
				propInfo += " · " + pr.DecorLabel
			}
			b = append(b, m.Theme.Badge.Render(FitWidth(TruncateTail(propInfo, w, m.Theme.ASCII), w)))
		}
		if len(rows) == 0 {
			msg := pickLang(ru, "No actions available in this section yet.", "В этом разделе пока нет доступных действий.")
			if m.SanctuaryTab == 2 && len(sanc.Properties) == 0 {
				msg = pickLang(ru, "Buy a residential home or land first to customize Sanctuary rooms, decor, or establish a Homestead.", "Сначала купите жильё или землю, чтобы обустраивать комнаты, декор и поместье.")
			}
			b = append(b, WrapStyledLines(msg, w, m.Theme.Muted)...)
			return b
		}
		for i, r := range rows {
			sel := i == m.SanctuaryCursor
			prefix := "  "
			st := m.Theme.Value
			if !r.valid {
				st = m.Theme.Muted
			}
			if sel {
				prefix = "> "
				st = m.Theme.Selected
			}
			left := TruncateTail(prefix+r.label, maxInt(w-ansi.StringWidth(r.badge)-2, 14), m.Theme.ASCII)
			b = append(b, st.Render(ClampLine(joinLeftRightOpt(left, r.badge, w, m.Theme.ASCII), w)))
			if sel && r.detail != "" && !fm.Compact {
				b = append(b, WrapStyledLines("    "+r.detail, w, m.Theme.Muted)...)
			}
		}
		return b
	}

	noticeLines := 0
	if m.SanctuaryNotice != "" {
		noticeLines = 1
	}
	bodyH := clampInt(fm.MaxBodyH-6-noticeLines, 4, 18)
	bodyLines := buildBody(innerW)
	if len(bodyLines) > bodyH && innerW >= 8 {
		bodyLines = buildBody(innerW - 1)
	}
	rendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "sanctuary_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    bodyLines,
		Offset:   m.paneOffset("sanctuary_body"),
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("sanctuary_body", actOff)

	lines := []string{hdrLine, tabLine, m.Theme.RuleLine(innerW)}
	paneRelY := len(lines)
	lines = append(lines, strings.Split(rendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.SanctuaryNotice != "" {
		lines = append(lines, m.Theme.Badge.Render(FitWidth(TruncateTail(m.SanctuaryNotice, innerW, m.Theme.ASCII), innerW)))
	}
	foot := pickLang(ru, "[Enter] Execute · [1-3 / Tab] Tabs · [P] Next Property · [Esc] Close", "[Enter] Выполнить · [1-3 / Tab] Вкладки · [P] След. объект · [Esc] Закрыть")
	lines = append(lines, m.Theme.Footer.Render(FitWidth(TruncateTail(foot, innerW, m.Theme.ASCII), innerW)))

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	closeW := ansi.StringWidth(closeBtn)
	m.addHit(startX+maxInt(innerW-closeW, 0), startY, minInt(startX+innerW-1, width-1), startY, func(mod *Model) tea.Cmd {
		_, cmd := mod.handleSanctuaryModalKey("esc")
		return cmd
	})
	m.registerPaneRect("sanctuary_body", startX, startY+paneRelY, minInt(startX+innerW-1, width-1), minInt(startY+paneRelY+bodyH-1, height-1), maxOff)
	return ClampFrame(placed, width, height)
}
