package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

const socialCirclesRowCount = 5

var socialCircleOrder = []string{
	"family",
	"partner",
	"friends",
	"work",
	"useful",
}

var socialPrioOrder = []string{
	"off",
	"low",
	"norm",
	"high",
}

func circleBWForPrio(prio string) int {
	switch prio {
	case "off":
		return 0
	case "low":
		return 2
	case "norm":
		return 5
	case "high":
		return 10
	default:
		return 2
	}
}

func stepSocialPrio(cur string, delta int) string {
	idx := 1
	for i, p := range socialPrioOrder {
		if p == cur {
			idx = i
			break
		}
	}
	next := (idx + delta + len(socialPrioOrder)) % len(socialPrioOrder)
	return socialPrioOrder[next]
}

// OpenSocialCirclesModal opens the Social Circles & Priorities configurator modal ([O]).
func (m *Model) OpenSocialCirclesModal() {
	m.pauseForModal()
	m.openModal("social_circles")
	m.SocialCirclesNotice = ""
	m.SocialCirclesCursor = kit.ClampInt(m.SocialCirclesCursor, 0, socialCirclesRowCount-1)
	if m.client() == nil {
		return
	}
	soc := m.client().QuerySocial(m.Lang)
	cKey := socialCircleOrder[m.SocialCirclesCursor]
	cur := soc.CirclePriorities[cKey]
	if cur == "" {
		cur = "low"
	}
	m.SocialCirclesEditPrio = cur
}

func (m *Model) syncSocialCirclesEditPrioFromState() {
	if m.client() == nil {
		return
	}
	soc := m.client().QuerySocial(m.Lang)
	cKey := socialCircleOrder[kit.ClampInt(m.SocialCirclesCursor, 0, socialCirclesRowCount-1)]
	cur := soc.CirclePriorities[cKey]
	if cur == "" {
		cur = "low"
	}
	m.SocialCirclesEditPrio = cur
}

func (m *Model) handleSocialCirclesModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	m.SocialCirclesCursor = kit.ClampInt(m.SocialCirclesCursor, 0, socialCirclesRowCount-1)
	cKey := socialCircleOrder[m.SocialCirclesCursor]
	prio := m.SocialCirclesEditPrio
	if prio == "" {
		prio = "low"
	}
	commit := func() (tea.Model, tea.Cmd) {
		raw, _ := sim.MarshalPayload(sim.SetSocialPriorityPayload{Circle: cKey, Priority: prio})
		env := kernel.CommandEnvelope{Type: sim.CmdSetSocialPriority, Payload: raw}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			if prev.ErrorText != "" {
				m.SocialCirclesNotice = prev.ErrorText
			} else {
				m.SocialCirclesNotice = kit.PickLang(ru, "Cannot update social circle right now.", "Нельзя изменить приоритет круга сейчас.")
			}
			return m, nil
		}
		m.popModal("social_circles")
		m.SocialCirclesNotice = ""
		return m, m.queuePreview(env)
	}

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.popModal("social_circles")
		m.SocialCirclesNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "up":
		if m.SocialCirclesCursor > 0 {
			m.SocialCirclesCursor--
			m.syncSocialCirclesEditPrioFromState()
		}
		return m, nil
	case "down":
		if m.SocialCirclesCursor+1 < socialCirclesRowCount {
			m.SocialCirclesCursor++
			m.syncSocialCirclesEditPrioFromState()
		}
		return m, nil
	case "left":
		m.SocialCirclesEditPrio = stepSocialPrio(prio, -1)
		m.SocialCirclesNotice = ""
		return m, nil
	case "right", "enter", "space":
		m.SocialCirclesEditPrio = stepSocialPrio(prio, 1)
		m.SocialCirclesNotice = ""
		return m, nil
	case "1":
		m.SocialCirclesEditPrio = "off"
		m.SocialCirclesNotice = ""
		return m, nil
	case "2":
		m.SocialCirclesEditPrio = "low"
		m.SocialCirclesNotice = ""
		return m, nil
	case "3":
		m.SocialCirclesEditPrio = "norm"
		m.SocialCirclesNotice = ""
		return m, nil
	case "4":
		m.SocialCirclesEditPrio = "high"
		m.SocialCirclesNotice = ""
		return m, nil
	case "s":
		return commit()
	}
	return m, nil
}

// RenderSocialCirclesModal renders the 5-circle priority & VIP budget modal.
func (m *Model) RenderSocialCirclesModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	soc := m.client().QuerySocial(m.Lang)
	m.SocialCirclesCursor = kit.ClampInt(m.SocialCirclesCursor, 0, socialCirclesRowCount-1)
	if m.SocialCirclesEditPrio == "" {
		m.syncSocialCirclesEditPrioFromState()
	}

	fm := kit.ComputeModalFrame(width, height, 84, 76)
	innerW := fm.InnerW

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeader(m.tr("ui.social_circles.title"), true, innerW, &lines, &hits)

	totalBW := soc.CircleBW + soc.VIPPinBW
	bwSummary := fmt.Sprintf("%s: %d %s · VIP %d/3 (+%d)",
		kit.PickLang(ru, "Total", "Итого"), totalBW, kit.PickLang(ru, "Load", "нагр."), soc.VIPPinCount, soc.VIPPinBW)
	hubInfo := soc.CityHubText
	if hubInfo == "" {
		hubInfo = m.tr("modern.city_hub.tier3")
	}
	lines = append(lines,
		joinLeftRightOpt(
			m.Theme.Badge.Render(TruncateTail(bwSummary, max(innerW/2+6, 22), m.Theme.ASCII)),
			m.Theme.Muted.Render(TruncateTail(hubInfo, max(innerW/2-6, 14), m.Theme.ASCII)),
			innerW,
			m.Theme.ASCII,
		),
		m.Theme.RuleLine(innerW),
	)

	buildBody := func(rowW int) ([]string, []PaneHit, []int) {
		var bLines []string
		var pHits []PaneHit
		rLines := make([]int, socialCirclesRowCount)
		for idx, cID := range socialCircleOrder {
			rLines[idx] = len(bLines)
			curPrio := soc.CirclePriorities[cID]
			if curPrio == "" {
				curPrio = "low"
			}
			shownPrio := curPrio
			if idx == m.SocialCirclesCursor && m.SocialCirclesEditPrio != "" {
				shownPrio = m.SocialCirclesEditPrio
			}
			rowSt := m.Theme.Value
			if idx == m.SocialCirclesCursor {
				rowSt = m.Theme.Selected
			}
			prefix := "  "
			if idx == m.SocialCirclesCursor {
				prefix = "> "
			}
			cName := m.tr("modern.circle." + cID)
			pName := m.tr("modern.circle.prio." + shownPrio)
			bwCost := circleBWForPrio(shownPrio)
			loadUnit := kit.PickLang(ru, "Load", "нагр.")
			rightTxt := fmt.Sprintf("[%s · %d %s]", pName, bwCost, loadUnit)
			if shownPrio != curPrio {
				rightTxt = fmt.Sprintf("*[%s · %d %s]", pName, bwCost, loadUnit)
			}
			rendered := joinLeftRightOpt(
				rowSt.Render(TruncateTail(prefix+cName, max(rowW-ansi.StringWidth(rightTxt)-2, 16), m.Theme.ASCII)),
				m.Theme.Positive.Render(rightTxt),
				rowW,
				m.Theme.ASCII,
			)
			yLine := len(bLines)
			bLines = append(bLines, rendered)
			rowIdx := idx
			pHits = append(pHits, PaneHit{
				LineIdx: yLine, X1: 0, X2: max(rowW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.SocialCirclesCursor = rowIdx
					_, cmd := mod.handleSocialCirclesModalKey("right")
					return cmd
				},
			})
		}
		return bLines, pHits, rLines
	}

	selCircle := socialCircleOrder[m.SocialCirclesCursor]
	selPrio := m.SocialCirclesEditPrio
	if selPrio == "" {
		selPrio = "low"
	}
	rawSel, _ := sim.MarshalPayload(sim.SetSocialPriorityPayload{Circle: selCircle, Priority: selPrio})
	selPrev := m.client().Preview(m.Lang, kernel.CommandEnvelope{Type: sim.CmdSetSocialPriority, Payload: rawSel})
	detailStr := m.tr("ui.tip.social_bw")
	if !selPrev.Valid && selPrev.ErrorText != "" {
		detailStr = selPrev.ErrorText
	}
	detailLines := WrapStyledLines(detailStr, innerW, m.Theme.Muted)
	if len(detailLines) > 3 {
		detailLines = detailLines[:3]
	}

	chromeH := 5 + 2*fm.PadV + len(detailLines) + 1
	paneH := min(max(height-chromeH-4, 5), 6)
	pane := m.appendModalScrollBody("social_circles_body", innerW, paneH, m.SocialCirclesCursor, buildBody, &lines)
	if len(detailLines) > 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, detailLines...)
	}
	lines = append(lines, m.Theme.RuleLine(innerW))
	if banner := m.renderNoticeBanner(m.SocialCirclesNotice, innerW); banner != "" {
		lines = append(lines, banner)
	}
	m.appendModalFooterActions(
		kit.PickLang(ru, "Left/Right Tier · Tab Min", "Влево/Вправо Уровень · Tab Свернуть"),
		[]modalActionBtn{
			{label: kit.PickLang(ru, "[S: Apply]", "[S: Применить]"), style: m.Theme.Positive, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleSocialCirclesModalKey("s"); return cmd }},
			{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleSocialCirclesModalKey("esc"); return cmd }},
		},
		innerW, &lines, &hits,
	)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}
