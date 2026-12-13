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

var disputeActionOrder = []string{
	"talk_it_out",
	"compromise",
	"apologize",
	"couples_counseling",
	"trial_separation",
	"ultimatum_or_escalate",
}

func (m *Model) activeDisputeContext() (sim.SocialView, kernel.EntityID, *sim.SocialContactRow, int, string, string) {
	soc := m.Engine.QuerySocial(m.Lang)
	if len(soc.ActiveDisputes) == 0 {
		return soc, 0, nil, 0, "", ""
	}
	disp := soc.ActiveDisputes[0]
	var partnerRow *sim.SocialContactRow
	for i := range soc.Contacts {
		c := &soc.Contacts[i]
		if c.PersonID == disp.PartnerID {
			partnerRow = c
			break
		}
	}
	topic := disp.Topic
	topicText := topic
	if partnerRow != nil && partnerRow.DisputeTopicText != "" {
		topicText = partnerRow.DisputeTopicText
	} else if topic != "" {
		topicText = m.Engine.RenderTextRef(m.Lang, kernel.NewTextRef("modern.dispute.topic."+topic, nil))
	}
	return soc, disp.PartnerID, partnerRow, disp.Severity, topic, topicText
}

// OpenDisputeModal opens the 6-action Active Dispute & Reconciliation modal.
func (m *Model) OpenDisputeModal() {
	m.pauseForModal()
	m.ShowDisputeModal = true
	m.DisputeModalNotice = ""
	m.DisputeModalCursor = 0
}

func (m *Model) handleDisputeModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	_, partnerID, _, _, _, _ := m.activeDisputeContext()

	commit := func() (tea.Model, tea.Cmd) {
		if partnerID == 0 {
			m.DisputeModalNotice = m.tr("ui.dispute.none")
			return m, nil
		}
		act := disputeActionOrder[clampInt(m.DisputeModalCursor, 0, len(disputeActionOrder)-1)]
		raw, _ := sim.MarshalPayload(sim.ResolveDisputePayload{
			PartnerID:  partnerID,
			ActionKind: act,
		})
		env := kernel.CommandEnvelope{Type: sim.CmdResolveDispute, Payload: raw}
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			if prev.ErrorText != "" {
				m.DisputeModalNotice = prev.ErrorText
			} else {
				m.DisputeModalNotice = pickLang(ru, "This conflict action is currently unavailable.", "Это действие сейчас недоступно.")
			}
			return m, nil
		}
		m.ShowDisputeModal = false
		m.DisputeModalNotice = ""
		return m, m.queuePreview(env)
	}

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.ShowDisputeModal = false
		m.DisputeModalNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "up":
		if m.DisputeModalCursor > 0 {
			m.DisputeModalCursor--
		}
		return m, nil
	case "down":
		if m.DisputeModalCursor+1 < len(disputeActionOrder) {
			m.DisputeModalCursor++
		}
		return m, nil
	case "s", "enter", "space":
		return commit()
	}
	return m, nil
}

// RenderDisputeModal renders the 6-action Dispute & Reconciliation modal.
func (m *Model) RenderDisputeModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 96
	_, partnerID, partnerRow, severity, _, topicText := m.activeDisputeContext()
	m.DisputeModalCursor = clampInt(m.DisputeModalCursor, 0, len(disputeActionOrder)-1)

	boxW := minInt(width-4, 86)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 78)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 38)

	minBtn := m.tr("ui.dock.minimize_btn")
	title := m.tr("ui.dispute.title")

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

	if partnerID == 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, WrapStyledLines(m.tr("ui.dispute.none"), innerW, m.Theme.Muted)...)
		lines = append(lines, m.Theme.RuleLine(innerW))
		closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		footY := len(lines)
		lines = append(lines, joinLeftRightOpt(m.Theme.Footer.Render("Esc"), m.Theme.Muted.Render(closeBtn), innerW, m.Theme.ASCII))
		cw := ansi.StringWidth(closeBtn)
		hits = append(hits, hitSpec{
			relX: maxInt(innerW-cw, 0), relY: footY, w: cw,
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleDisputeModalKey("esc"); return cmd },
		})
		modal := m.Theme.ModalBox.Padding(padV, padX).Width(boxW).Render(strings.Join(lines, "\n"))
		placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)
		modalH := strings.Count(modal, "\n") + 1
		modalW := lipgloss.Width(modal)
		startX := maxInt((width-modalW)/2, 0) + 1 + padX
		startY := maxInt((height-modalH)/2, 0) + 1 + padV
		for _, h := range hits {
			m.addHit(startX+h.relX, startY+h.relY, minInt(startX+h.relX+h.w-1, width-1), startY+h.relY, h.cb)
		}
		return ClampFrame(placed, width, height)
	}

	partnerName := fmt.Sprintf("#%d", partnerID)
	trustVal, strainVal := 50.0, 50.0
	if partnerRow != nil {
		partnerName = fmt.Sprintf("%s (%s)", partnerRow.Name, partnerRow.StageText)
		trustVal = partnerRow.Strength
		strainVal = partnerRow.Strain
	}
	sevBadge := fmt.Sprintf("%s %d/3", m.tr("ui.dispute.severity"), maxInt(severity, 1))
	lines = append(lines,
		joinLeftRightOpt(
			m.Theme.Selected.Render(TruncateTail(partnerName, maxInt(innerW-ansi.StringWidth(sevBadge)-2, 16), m.Theme.ASCII)),
			m.Theme.Warning.Render(sevBadge),
			innerW, m.Theme.ASCII,
		),
		joinLeftRightOpt(
			m.Theme.Badge.Render(TruncateTail(topicText, maxInt(innerW-24, 16), m.Theme.ASCII)),
			m.Theme.Muted.Render(fmt.Sprintf("%s %.0f%% · %s %.0f%%",
				pickLang(ru, "Trust", "Дов."), trustVal,
				pickLang(ru, "Strain", "Напр."), strainVal)),
			innerW, m.Theme.ASCII,
		),
		m.Theme.RuleLine(innerW),
	)

	type dispRow struct {
		idx   int
		label string
		badge string
		valid bool
		err   string
	}
	rows := make([]dispRow, 0, len(disputeActionOrder))
	for idx, act := range disputeActionOrder {
		raw, _ := sim.MarshalPayload(sim.ResolveDisputePayload{PartnerID: partnerID, ActionKind: act})
		prev := m.Engine.Preview(m.Lang, kernel.CommandEnvelope{Type: sim.CmdResolveDispute, Payload: raw})
		badge := prev.BadgeText
		if badge == "" {
			if prev.Valid {
				badge = "100%"
			} else {
				badge = pickLang(ru, "Blocked", "Недоступно")
			}
		}
		rows = append(rows, dispRow{
			idx:   idx,
			label: m.tr("modern.dispute.action." + act),
			badge: badge,
			valid: prev.Valid,
			err:   prev.ErrorText,
		})
	}

	buildBody := func(paneW int) ([]string, []PaneHit, []int) {
		var body []string
		var ph []PaneHit
		rl := make([]int, len(rows))
		for _, r := range rows {
			rl[r.idx] = len(body)
			prefix := "  "
			lst := m.Theme.Value
			if !r.valid {
				lst = m.Theme.Locked
			}
			if m.DisputeModalCursor == r.idx {
				prefix = "> "
				lst = m.Theme.Selected
			}
			bst := m.Theme.Badge
			if !r.valid {
				bst = m.Theme.Locked
			} else if r.idx == 4 || r.idx == 5 {
				bst = m.Theme.Warning
			} else if r.idx == 1 || r.idx == 3 {
				bst = m.Theme.Positive
			}
			line := ClampLine(joinLeftRightOpt(
				lst.Render(TruncateTail(prefix+r.label, maxInt(paneW-ansi.StringWidth(r.badge)-2, 16), m.Theme.ASCII)),
				bst.Render(r.badge),
				paneW, m.Theme.ASCII), paneW)
			y := len(body)
			body = append(body, line)
			rowIdx := r.idx
			ph = append(ph, PaneHit{
				LineIdx: y, X1: 0, X2: paneW - 1,
				Target: func(mod *Model) tea.Cmd {
					mod.DisputeModalCursor = rowIdx
					_, cmd := mod.handleDisputeModalKey("enter")
					return cmd
				},
			})
		}
		return body, ph, rl
	}

	sel := rows[m.DisputeModalCursor]
	hintText := pickLang(ru, "Choose how to address this conflict before it escalates trust loss.", "Выберите способ разрешения спора, пока напряжение не разрушило доверие.")
	hintSt := m.Theme.Footer
	if !sel.valid && sel.err != "" {
		hintText = sel.err
		hintSt = m.Theme.Warning
	}
	hintLines := WrapStyledLines(hintText, innerW, hintSt)
	if len(hintLines) > 2 {
		hintLines = hintLines[:2]
	}

	chromeH := 6 + 2*padV + len(hintLines) + 1
	paneH := maxInt(height-chromeH-4, 5)
	if paneH > 8 {
		paneH = 8
	}

	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}
	reqOff := m.paneOffset("dispute_body")
	if m.DisputeModalCursor < len(rowLines) {
		rl := rowLines[m.DisputeModalCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl >= reqOff+paneH {
			reqOff = maxInt(rl+1-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "dispute_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("dispute_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	if len(hintLines) > 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, hintLines...)
	}
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.DisputeModalNotice != "" {
		lines = append(lines, WrapStyledLines(m.DisputeModalNotice, innerW, m.Theme.Warning)...)
	} else {
		actBtn := pickLang(ru, "[Enter: Resolve]", "[Enter: Решить]")
		closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		rightBtns := actBtn + " " + closeBtn
		footRelY := len(lines)
		footTxt := TruncateTail(pickLang(ru, "Up/Dn Action · Tab Min", "Вверх/Вниз Выбор · Tab Свернуть"), maxInt(innerW-ansi.StringWidth(rightBtns)-2, 12), m.Theme.ASCII)
		lines = append(lines, joinLeftRightOpt(m.Theme.Footer.Render(footTxt), m.Theme.Positive.Render(actBtn)+" "+m.Theme.Muted.Render(closeBtn), innerW, m.Theme.ASCII))
		rw := ansi.StringWidth(rightBtns)
		aw := ansi.StringWidth(actBtn)
		cw := ansi.StringWidth(closeBtn)
		rightX := maxInt(innerW-rw, 0)
		hits = append(hits,
			hitSpec{
				relX: rightX, relY: footRelY, w: aw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleDisputeModalKey("enter"); return cmd },
			},
			hitSpec{
				relX: rightX + aw + 1, relY: footRelY, w: cw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleDisputeModalKey("esc"); return cmd },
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
	m.registerPaneRect("dispute_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}
