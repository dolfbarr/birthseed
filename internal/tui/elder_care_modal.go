package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

var (
	tuiParentCareModes = []string{"none", "family_hands_on", "sibling_split", "in_home_aide", "assisted_facility"}
	tuiSelfCareModes   = []string{"independent", "in_home_aide", "assisted_living", "family_co_residence"}
)

// OpenElderCareModal opens the per-parent & Age 65+ Self Elder Care hub.
func (m *Model) OpenElderCareModal() {
	m.pauseForModal()
	m.openModal("elder_care")
	m.ElderCareTab = 0
	m.ElderCareParentCursor = 0
	m.ElderCareModeIdx = 3 // default highlight: in_home_aide
	m.setPaneOffset("elder_care_body", 0)
}

func (m *Model) handleElderCareModalKey(key string) (tea.Model, tea.Cmd) {
	if m.client() == nil {
		m.popModal("elder_care")
		return m, nil
	}
	ov := m.client().QueryElderCareOverview(m.Lang)
	switch key {
	case "esc":
		m.popModal("elder_care")
		return m, m.maybeResumeAutoPlay()
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "1":
		m.ElderCareTab = 0
	case "2":
		m.ElderCareTab = 1
	case "up":
		if m.ElderCareTab == 0 && len(ov.Parents) > 0 && m.ElderCareParentCursor > 0 {
			m.ElderCareParentCursor--
		}
	case "down":
		if m.ElderCareTab == 0 && len(ov.Parents) > 0 && m.ElderCareParentCursor < len(ov.Parents)-1 {
			m.ElderCareParentCursor++
		}
	case "left":
		if m.ElderCareTab == 0 {
			m.ElderCareModeIdx = (m.ElderCareModeIdx + len(tuiParentCareModes) - 1) % len(tuiParentCareModes)
		} else {
			m.ElderCareModeIdx = (m.ElderCareModeIdx + len(tuiSelfCareModes) - 1) % len(tuiSelfCareModes)
		}
	case "right":
		if m.ElderCareTab == 0 {
			m.ElderCareModeIdx = (m.ElderCareModeIdx + 1) % len(tuiParentCareModes)
		} else {
			m.ElderCareModeIdx = (m.ElderCareModeIdx + 1) % len(tuiSelfCareModes)
		}
	case "enter":
		if m.ElderCareTab == 0 && len(ov.Parents) > 0 {
			par := ov.Parents[clampInt(m.ElderCareParentCursor, 0, len(ov.Parents)-1)]
			mode := tuiParentCareModes[clampInt(m.ElderCareModeIdx, 0, len(tuiParentCareModes)-1)]
			raw, _ := sim.MarshalPayload(sim.SetParentCarePayload{ParentID: par.ParentID, Mode: mode})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetParentCare, Payload: raw})
		} else if m.ElderCareTab == 1 {
			mode := tuiSelfCareModes[clampInt(m.ElderCareModeIdx, 0, len(tuiSelfCareModes)-1)]
			raw, _ := sim.MarshalPayload(sim.SetSelfElderCarePayload{Mode: mode})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetSelfElderCare, Payload: raw})
		}
	case "r":
		raw, _ := sim.MarshalPayload(sim.SetSelfElderCarePayload{TogglePhysio: true})
		m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetSelfElderCare, Payload: raw})
	case "a":
		if ov.ReciprocalOffer != nil && !ov.ReciprocalOffer.Accepted {
			raw, _ := sim.MarshalPayload(sim.RespondReciprocalCarePayload{ChildID: ov.ReciprocalOffer.ChildID, Accept: true})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRespondReciprocalCare, Payload: raw})
		}
	case "d":
		if ov.ReciprocalOffer != nil && !ov.ReciprocalOffer.Accepted {
			raw, _ := sim.MarshalPayload(sim.RespondReciprocalCarePayload{ChildID: ov.ReciprocalOffer.ChildID, Accept: false})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRespondReciprocalCare, Payload: raw})
		}
	}
	return m, nil
}

// RenderElderCareModal renders the per-parent caregiving and Age 65+ Self Elder Care hub.
func (m *Model) RenderElderCareModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	fm := kit.ComputeModalFrame(width, height, 102, 76)
	innerW := fm.InnerW
	rule := m.Theme.RuleLine(innerW)

	ov := sim.ElderCareOverviewView{}
	if m.client() != nil {
		ov = m.client().QueryElderCareOverview(m.Lang)
	}

	title := pickLang(ru, "Elder Care & Senior Autonomy", "Уход за старшими и зрелые годы")
	hdr := joinLeftRightOpt(
		m.Theme.PanelTitle.Render(title),
		m.Theme.Muted.Render(pickLang(ru, "[Tab] Minimize · [Esc] Close", "[Tab] Свернуть · [Esc] Закрыть")),
		innerW,
		m.Theme.ASCII,
	)

	tab1 := pickLang(ru, "[1] Aging Parents", "[1] Пожилые родители")
	tab2 := pickLang(ru, "[2] Self Care (65+)", "[2] Личный уход (65+)")
	if m.ElderCareTab == 0 {
		tab1 = m.Theme.Selected.Render(tab1)
		tab2 = m.Theme.Muted.Render(tab2)
	} else {
		tab1 = m.Theme.Muted.Render(tab1)
		tab2 = m.Theme.Selected.Render(tab2)
	}
	tabBar := tab1 + "   " + tab2

	var lines []string
	if m.ElderCareTab == 0 {
		if len(ov.Parents) == 0 {
			lines = append(lines, m.Theme.Muted.Render(pickLang(ru,
				"No aging parents currently need elder care.",
				"Пожилых родителей, нуждающихся в уходе, сейчас нет.",
			)))
		} else {
			m.ElderCareParentCursor = clampInt(m.ElderCareParentCursor, 0, len(ov.Parents)-1)
			for i, p := range ov.Parents {
				prefix := "  "
				st := m.Theme.Value
				if i == m.ElderCareParentCursor {
					prefix = "> "
					st = m.Theme.Selected
				}
				loc := p.CityName
				if !p.SameCity {
					loc += pickLang(ru, " (other city)", " (др. город)")
				}
				row := fmt.Sprintf("%s%s (%d) · %s · %s · %s · Q %.0f%%",
					prefix, p.Name, p.AgeYears, loc, p.CareNeedText, p.CareModeText, p.CareQuality*100)
				lines = append(lines, ClampLine(st.Render(TruncateTail(row, innerW-2, m.Theme.ASCII)), innerW-2))
			}
			selMode := tuiParentCareModes[clampInt(m.ElderCareModeIdx, 0, len(tuiParentCareModes)-1)]
			modeLbl := m.renderCatalogStr("modern.parent_care."+selMode, nil)
			lines = append(lines, "",
				m.Theme.PanelTitle.Render(fmt.Sprintf("%s < %s >", pickLang(ru, "Selected Plan:", "Выбранный план:"), modeLbl)),
				m.Theme.Muted.Render(pickLang(ru, "[←/→] Change Plan · [Enter] Apply to Selected Parent", "[←/→] Выбрать план · [Enter] Применить к родителю")),
			)
		}
	} else {
		lines = append(lines,
			m.Theme.Value.Render(fmt.Sprintf("%s: %d · %s: %s · %s %.0f%%",
				pickLang(ru, "Age", "Возраст"), ov.ActorAge,
				pickLang(ru, "Care Need", "Потребность"), ov.CareNeedText,
				pickLang(ru, "Quality", "Качество"), ov.SelfCareQuality*100)),
			m.Theme.Value.Render(fmt.Sprintf("%s: %s (%s%s)",
				pickLang(ru, "Current Arrangement", "Текущий режим"), ov.SelfCareModeText, ov.SelfCareCostText, m.tr("ui.tui.per_mo"))),
			m.Theme.Value.Render(fmt.Sprintf("%s: %s ([R] %s)",
				pickLang(ru, "Physio & Cognitive Rehab", "ЛФК и когнитивная терапия"),
				pickLang(ru, boolText(ov.PhysioActive, "Active", "Inactive"), boolText(ov.PhysioActive, "Активна", "Выкл.")),
				pickLang(ru, "Toggle", "Перекл."))),
		)
		selMode := tuiSelfCareModes[clampInt(m.ElderCareModeIdx, 0, len(tuiSelfCareModes)-1)]
		modeLbl := m.renderCatalogStr("modern.elder_care."+selMode, nil)
		lines = append(lines, "",
			m.Theme.PanelTitle.Render(fmt.Sprintf("%s < %s >", pickLang(ru, "Target Plan:", "Целевой режим:"), modeLbl)),
			m.Theme.Muted.Render(pickLang(ru, "[←/→] Select Mode · [Enter] Apply", "[←/→] Режим · [Enter] Применить")),
		)
		if ov.ReciprocalOffer != nil {
			status := pickLang(ru, "Pending Offer ([A] Accept / [D] Decline)", "Ожидает ответа ([A] Принять / [D] Отклонить)")
			if ov.ReciprocalOffer.Accepted {
				status = pickLang(ru, "Active Family Support", "Активная семейная поддержка")
			}
			lines = append(lines, "",
				m.Theme.Positive.Render(TruncateTail(
					fmt.Sprintf("%s: %s · %s · %s",
						pickLang(ru, "Adult Child Support", "Помощь детей"),
						ov.ReciprocalOffer.ChildName, ov.ReciprocalOffer.ModeText, status),
					innerW-2, m.Theme.ASCII,
				)),
			)
		}
	}

	bodyH := maxInt(fm.MaxBodyH-5, 6)
	bodyRendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "elder_care_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    lines,
		Offset:   m.PaneScroll["elder_care_body"],
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("elder_care_body", actOff)

	footer := m.Theme.Muted.Render(TruncateTail(pickLang(ru,
		"[1/2] Section · [↑/↓] Parent · [←/→] Mode · [Enter] Apply · [R] Physio · [A/D] Family Offer",
		"[1/2] Раздел · [↑/↓] Родитель · [←/→] План · [Enter] Применить · [R] ЛФК · [A/D] Помощь детей",
	), innerW, m.Theme.ASCII))

	content := strings.Join([]string{hdr, tabBar, rule, bodyRendered, rule, footer}, "\n")
	placed, startX, startY, _, _ := kit.RenderModalBox(content, fm, width, height, false, m.Theme)
	m.registerPaneRect("elder_care_body", startX, startY+3, minInt(startX+innerW-1, width-1), minInt(startY+3+bodyH-1, height-1), maxOff)
	return m.Theme.ClampFrame(placed, width, height)
}

func boolText(v bool, yes, no string) string {
	if v {
		return yes
	}
	return no
}
