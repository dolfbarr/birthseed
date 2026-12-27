package tui

import (
	"fmt"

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
			par := ov.Parents[kit.ClampInt(m.ElderCareParentCursor, 0, len(ov.Parents)-1)]
			mode := tuiParentCareModes[kit.ClampInt(m.ElderCareModeIdx, 0, len(tuiParentCareModes)-1)]
			raw, _ := sim.MarshalPayload(sim.SetParentCarePayload{ParentID: par.ParentID, Mode: mode})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetParentCare, Payload: raw})
		} else if m.ElderCareTab == 1 {
			mode := tuiSelfCareModes[kit.ClampInt(m.ElderCareModeIdx, 0, len(tuiSelfCareModes)-1)]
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

	title := kit.PickLang(ru, "Elder Care & Senior Autonomy", "Уход за старшими и зрелые годы")
	hdr := joinLeftRightOpt(
		m.Theme.PanelTitle.Render(title),
		m.Theme.Muted.Render(kit.PickLang(ru, "[Tab] Minimize · [Esc] Close", "[Tab] Свернуть · [Esc] Закрыть")),
		innerW,
		m.Theme.ASCII,
	)

	var outLines []string
	var hits []modalHitSpec
	outLines = append(outLines, hdr)
	m.renderModalTabRow([]modalTabSpec{
		{label: kit.PickLang(ru, "[1] Aging Parents", "[1] Пожилые родители"), cb: func(mod *Model) tea.Cmd { mod.ElderCareTab = 0; return nil }},
		{label: kit.PickLang(ru, "[2] Self Care (65+)", "[2] Личный уход (65+)"), cb: func(mod *Model) tea.Cmd { mod.ElderCareTab = 1; return nil }},
	}, m.ElderCareTab, " ", innerW, &outLines, &hits)
	outLines = append(outLines, rule)

	var lines []string
	if m.ElderCareTab == 0 {
		if len(ov.Parents) == 0 {
			lines = append(lines, m.Theme.Muted.Render(kit.PickLang(ru,
				"No aging parents currently need elder care.",
				"Пожилых родителей, нуждающихся в уходе, сейчас нет.")))
		} else {
			m.ElderCareParentCursor = kit.ClampInt(m.ElderCareParentCursor, 0, len(ov.Parents)-1)
			for i, p := range ov.Parents {
				prefix := "  "
				st := m.Theme.Value
				if i == m.ElderCareParentCursor {
					prefix = "> "
					st = m.Theme.Selected
				}
				loc := p.CityName
				if !p.SameCity {
					loc += kit.PickLang(ru, " (other city)", " (др. город)")
				}
				row := fmt.Sprintf("%s%s (%d) · %s · %s · %s · Q %.0f%%",
					prefix, p.Name, p.AgeYears, loc, p.CareNeedText, p.CareModeText, p.CareQuality*100)
				lines = append(lines, ClampLine(st.Render(TruncateTail(row, innerW-2, m.Theme.ASCII)), innerW-2))
			}
			selMode := tuiParentCareModes[kit.ClampInt(m.ElderCareModeIdx, 0, len(tuiParentCareModes)-1)]
			modeLbl := m.renderCatalogStr("modern.parent_care."+selMode, nil)
			lines = append(lines, "",
				m.Theme.PanelTitle.Render(fmt.Sprintf("%s < %s >", kit.PickLang(ru, "Selected Plan:", "Выбранный план:"), modeLbl)),
				m.Theme.Muted.Render(kit.PickLang(ru, "[←/→] Change Plan · [Enter] Apply to Selected Parent", "[←/→] Выбрать план · [Enter] Применить к родителю")),
			)
		}
	} else {
		lines = append(lines,
			m.Theme.Value.Render(fmt.Sprintf("%s: %d · %s: %s · %s %.0f%%",
				kit.PickLang(ru, "Age", "Возраст"), ov.ActorAge,
				kit.PickLang(ru, "Care Need", "Потребность"), ov.CareNeedText,
				kit.PickLang(ru, "Quality", "Качество"), ov.SelfCareQuality*100)),
			m.Theme.Value.Render(fmt.Sprintf("%s: %s (%s%s)",
				kit.PickLang(ru, "Current Arrangement", "Текущий режим"), ov.SelfCareModeText, ov.SelfCareCostText, m.tr("ui.tui.per_mo"))),
			m.Theme.Value.Render(fmt.Sprintf("%s: %s ([R] %s)",
				kit.PickLang(ru, "Physio & Cognitive Rehab", "ЛФК и когнитивная терапия"),
				kit.PickLang(ru, boolText(ov.PhysioActive, "Active", "Inactive"), boolText(ov.PhysioActive, "Активна", "Выкл.")),
				kit.PickLang(ru, "Toggle", "Перекл."))),
		)
		selMode := tuiSelfCareModes[kit.ClampInt(m.ElderCareModeIdx, 0, len(tuiSelfCareModes)-1)]
		modeLbl := m.renderCatalogStr("modern.elder_care."+selMode, nil)
		lines = append(lines, "",
			m.Theme.PanelTitle.Render(fmt.Sprintf("%s < %s >", kit.PickLang(ru, "Target Plan:", "Целевой режим:"), modeLbl)),
			m.Theme.Muted.Render(kit.PickLang(ru, "[←/→] Select Mode · [Enter] Apply", "[←/→] Режим · [Enter] Применить")),
		)
		if ov.ReciprocalOffer != nil {
			status := kit.PickLang(ru, "Pending Offer ([A] Accept / [D] Decline)", "Ожидает ответа ([A] Принять / [D] Отклонить)")
			if ov.ReciprocalOffer.Accepted {
				status = kit.PickLang(ru, "Active Family Support", "Активная семейная поддержка")
			}
			lines = append(lines, "",
				m.Theme.Positive.Render(TruncateTail(
					fmt.Sprintf("%s: %s · %s · %s",
						kit.PickLang(ru, "Adult Child Support", "Помощь детей"),
						ov.ReciprocalOffer.ChildName, ov.ReciprocalOffer.ModeText, status),
					innerW-2, m.Theme.ASCII,
				)),
			)
		}
	}

	bodyH := max(fm.MaxBodyH-5, 6)
	pane := m.renderModalScrollBody("elder_care_body", innerW, bodyH, -1, nil, lines, nil, &outLines)
	footer := m.Theme.Muted.Render(TruncateTail(kit.PickLang(ru,
		"[1/2] Section · [↑/↓] Parent · [←/→] Mode · [Enter] Apply · [R] Physio · [A/D] Family Offer",
		"[1/2] Раздел · [↑/↓] Родитель · [←/→] План · [Enter] Применить · [R] ЛФК · [A/D] Помощь детей",
	), innerW, m.Theme.ASCII))
	outLines = append(outLines, rule, footer)
	return m.placeModalFrame(outLines, fm, width, height, false, hits, pane)
}

func boolText(v bool, yes, no string) string {
	if v {
		return yes
	}
	return no
}
