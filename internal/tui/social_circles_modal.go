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
	m.Playing = false
	m.ShowSocialCirclesModal = true
	m.SocialCirclesNotice = ""
	m.SocialCirclesCursor = clampInt(m.SocialCirclesCursor, 0, socialCirclesRowCount-1)
	if m.Engine == nil {
		return
	}
	soc := m.Engine.QuerySocial(m.Lang)
	cKey := socialCircleOrder[m.SocialCirclesCursor]
	cur := soc.CirclePriorities[cKey]
	if cur == "" {
		cur = "low"
	}
	m.SocialCirclesEditPrio = cur
}

func (m *Model) syncSocialCirclesEditPrioFromState() {
	if m.Engine == nil {
		return
	}
	soc := m.Engine.QuerySocial(m.Lang)
	cKey := socialCircleOrder[clampInt(m.SocialCirclesCursor, 0, socialCirclesRowCount-1)]
	cur := soc.CirclePriorities[cKey]
	if cur == "" {
		cur = "low"
	}
	m.SocialCirclesEditPrio = cur
}

func (m *Model) handleSocialCirclesModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	m.SocialCirclesCursor = clampInt(m.SocialCirclesCursor, 0, socialCirclesRowCount-1)
	cKey := socialCircleOrder[m.SocialCirclesCursor]
	prio := m.SocialCirclesEditPrio
	if prio == "" {
		prio = "low"
	}
	commit := func() (tea.Model, tea.Cmd) {
		raw, _ := sim.MarshalPayload(sim.SetSocialPriorityPayload{Circle: cKey, Priority: prio})
		env := kernel.CommandEnvelope{Type: sim.CmdSetSocialPriority, Payload: raw}
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			if prev.ErrorText != "" {
				m.SocialCirclesNotice = prev.ErrorText
			} else {
				m.SocialCirclesNotice = pickLang(ru, "Cannot update social circle right now.", "Нельзя изменить приоритет круга сейчас.")
			}
			return m, nil
		}
		m.ShowSocialCirclesModal = false
		m.SocialCirclesNotice = ""
		return m, m.queuePreview(env)
	}

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.ShowSocialCirclesModal = false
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
	compact := height <= 25 || width < 96
	soc := m.Engine.QuerySocial(m.Lang)
	m.SocialCirclesCursor = clampInt(m.SocialCirclesCursor, 0, socialCirclesRowCount-1)
	if m.SocialCirclesEditPrio == "" {
		m.syncSocialCirclesEditPrioFromState()
	}

	boxW := minInt(width-4, 84)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	minBtn := m.tr("ui.dock.minimize_btn")
	title := m.tr("ui.social_circles.title")

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	lines := []string{
		joinLeftRightOpt(
			m.Theme.PanelTitle.Render(TruncateTail(title, maxInt(innerW-ansi.StringWidth(minBtn)-2, 16), m.Theme.ASCII)),
			m.Theme.Badge.Render(minBtn),
			innerW,
			m.Theme.ASCII,
		),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil },
	})

	totalBW := soc.CircleBW + soc.VIPPinBW
	bwSummary := fmt.Sprintf("%s: %d %s · VIP %d/3 (+%d)",
		pickLang(ru, "Total", "Итого"), totalBW, pickLang(ru, "Load", "нагр."), soc.VIPPinCount, soc.VIPPinBW)
	hubInfo := soc.CityHubText
	if hubInfo == "" {
		hubInfo = m.tr("modern.city_hub.tier3")
	}
	lines = append(lines,
		joinLeftRightOpt(
			m.Theme.Badge.Render(TruncateTail(bwSummary, maxInt(innerW/2+6, 22), m.Theme.ASCII)),
			m.Theme.Muted.Render(TruncateTail(hubInfo, maxInt(innerW/2-6, 14), m.Theme.ASCII)),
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
			loadUnit := pickLang(ru, "Load", "нагр.")
			rightTxt := fmt.Sprintf("[%s · %d %s]", pName, bwCost, loadUnit)
			if shownPrio != curPrio {
				rightTxt = fmt.Sprintf("*[%s · %d %s]", pName, bwCost, loadUnit)
			}
			rendered := joinLeftRightOpt(
				rowSt.Render(TruncateTail(prefix+cName, maxInt(rowW-ansi.StringWidth(rightTxt)-2, 16), m.Theme.ASCII)),
				m.Theme.Positive.Render(rightTxt),
				rowW,
				m.Theme.ASCII,
			)
			yLine := len(bLines)
			bLines = append(bLines, rendered)
			rowIdx := idx
			pHits = append(pHits, PaneHit{
				LineIdx: yLine, X1: 0, X2: maxInt(rowW-1, 0),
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
	selPrev := m.Engine.Preview(m.Lang, kernel.CommandEnvelope{Type: sim.CmdSetSocialPriority, Payload: rawSel})
	detailStr := pickLang(ru,
		"Up/Dn Circle · Left/Right or 1-4 Tier (0/2/5/10 Load). High strengthens trust & yields quarterly Favor; Press [N] in People to pin up to 3 VIPs (+3 Load).",
		"Вверх/Вниз Круг · Влево/Вправо или 1-4 Уровень (0/2/5/10 нагр.). Высокий растит доверие и раз в кв. даёт услугу; [N] в Людях крепит до 3 VIP (+3 нагр.).")
	if !selPrev.Valid && selPrev.ErrorText != "" {
		detailStr = selPrev.ErrorText
	}
	detailLines := WrapStyledLines(detailStr, innerW, m.Theme.Muted)
	if len(detailLines) > 3 {
		detailLines = detailLines[:3]
	}

	chromeH := 5 + 2*padV + len(detailLines) + 1
	paneH := minInt(maxInt(height-chromeH-4, 5), 6)
	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}
	reqOff := m.paneOffset("social_circles_body")
	if m.SocialCirclesCursor < len(rowLines) {
		rl := rowLines[m.SocialCirclesCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl >= reqOff+paneH {
			reqOff = maxInt(rl+1-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "social_circles_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("social_circles_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	if len(detailLines) > 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, detailLines...)
	}
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.SocialCirclesNotice != "" {
		lines = append(lines, WrapStyledLines(m.SocialCirclesNotice, innerW, m.Theme.Warning)...)
	} else {
		saveBtn := pickLang(ru, "[S: Apply]", "[S: Применить]")
		closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		rightBtns := saveBtn + " " + closeBtn
		footRelY := len(lines)
		footTxt := TruncateTail(pickLang(ru, "Left/Right Tier · Tab Min", "Влево/Вправо Уровень · Tab Свернуть"), maxInt(innerW-ansi.StringWidth(rightBtns)-2, 12), m.Theme.ASCII)
		lines = append(lines, joinLeftRightOpt(m.Theme.Footer.Render(footTxt), m.Theme.Positive.Render(saveBtn)+" "+m.Theme.Muted.Render(closeBtn), innerW, m.Theme.ASCII))
		rw := ansi.StringWidth(rightBtns)
		sw := ansi.StringWidth(saveBtn)
		cw := ansi.StringWidth(closeBtn)
		rightX := maxInt(innerW-rw, 0)
		hits = append(hits,
			hitSpec{
				relX: rightX, relY: footRelY, w: sw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleSocialCirclesModalKey("s"); return cmd },
			},
			hitSpec{
				relX: rightX + sw + 1, relY: footRelY, w: cw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleSocialCirclesModalKey("esc"); return cmd },
			},
		)
	}
	modalStyle := m.Theme.ModalBox.Padding(padV, padX).Width(boxW)
	modal := modalStyle.Render(strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV

	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("social_circles_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}
