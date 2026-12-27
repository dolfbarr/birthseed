package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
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
	soc := m.client().QuerySocial(m.Lang)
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
		topicText = m.client().RenderTextRef(m.Lang, kernel.NewTextRef("modern.dispute.topic."+topic, nil))
	}
	return soc, disp.PartnerID, partnerRow, disp.Severity, topic, topicText
}

// OpenDisputeModal opens the 6-action Active Dispute & Reconciliation modal.
func (m *Model) OpenDisputeModal() {
	m.pauseForModal()
	m.openModal("dispute")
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
		act := disputeActionOrder[kit.ClampInt(m.DisputeModalCursor, 0, len(disputeActionOrder)-1)]
		raw, _ := sim.MarshalPayload(sim.ResolveDisputePayload{
			PartnerID:  partnerID,
			ActionKind: act,
		})
		env := kernel.CommandEnvelope{Type: sim.CmdResolveDispute, Payload: raw}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			if prev.ErrorText != "" {
				m.DisputeModalNotice = prev.ErrorText
			} else {
				m.DisputeModalNotice = kit.PickLang(ru, "This conflict action is currently unavailable.", "Это действие сейчас недоступно.")
			}
			return m, nil
		}
		m.popModal("dispute")
		m.DisputeModalNotice = ""
		return m, m.queuePreview(env)
	}

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.popModal("dispute")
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
	case "s", "enter":
		return commit()
	}
	return m, nil
}

// RenderDisputeModal renders the 6-action Dispute & Reconciliation modal.
func (m *Model) RenderDisputeModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	_, partnerID, partnerRow, severity, _, topicText := m.activeDisputeContext()
	m.DisputeModalCursor = kit.ClampInt(m.DisputeModalCursor, 0, len(disputeActionOrder)-1)

	fm := kit.ComputeModalFrame(width, height, 86, 78)
	innerW := fm.InnerW

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeader(m.tr("ui.dispute.title"), true, innerW, &lines, &hits)

	if partnerID == 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, WrapStyledLines(m.tr("ui.dispute.none"), innerW, m.Theme.Muted)...)
		lines = append(lines, m.Theme.RuleLine(innerW))
		m.appendModalFooterActions("Esc", []modalActionBtn{
			{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleDisputeModalKey("esc"); return cmd }},
		}, innerW, &lines, &hits)
		return m.placeModalFrame(lines, fm, width, height, false, hits)
	}

	partnerName := fmt.Sprintf("#%d", partnerID)
	trustVal, strainVal := 50.0, 50.0
	if partnerRow != nil {
		partnerName = fmt.Sprintf("%s (%s)", partnerRow.Name, partnerRow.StageText)
		trustVal = partnerRow.Strength
		strainVal = partnerRow.Strain
	}
	sevBadge := fmt.Sprintf("%s %d/3", m.tr("ui.dispute.severity"), max(severity, 1))
	lines = append(lines,
		joinLeftRightOpt(
			m.Theme.Selected.Render(TruncateTail(partnerName, max(innerW-ansi.StringWidth(sevBadge)-2, 16), m.Theme.ASCII)),
			m.Theme.Warning.Render(sevBadge),
			innerW, m.Theme.ASCII,
		),
		joinLeftRightOpt(
			m.Theme.Badge.Render(TruncateTail(topicText, max(innerW-24, 16), m.Theme.ASCII)),
			m.Theme.Muted.Render(fmt.Sprintf("%s %.0f%% · %s %.0f%%",
				kit.PickLang(ru, "Trust", "Дов."), trustVal,
				kit.PickLang(ru, "Strain", "Напр."), strainVal)),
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
		prev := m.client().Preview(m.Lang, kernel.CommandEnvelope{Type: sim.CmdResolveDispute, Payload: raw})
		badge := prev.BadgeText
		if badge == "" {
			if prev.Valid {
				badge = "100%"
			} else {
				badge = kit.PickLang(ru, "Blocked", "Недоступно")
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
				lst.Render(TruncateTail(prefix+r.label, max(paneW-ansi.StringWidth(r.badge)-2, 16), m.Theme.ASCII)),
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
	hintText := kit.PickLang(ru, "Choose how to address this conflict before it escalates trust loss.", "Выберите способ разрешения спора, пока напряжение не разрушило доверие.")
	hintSt := m.Theme.Footer
	if !sel.valid && sel.err != "" {
		hintText = sel.err
		hintSt = m.Theme.Warning
	}
	hintLines := WrapStyledLines(hintText, innerW, hintSt)
	if len(hintLines) > 2 {
		hintLines = hintLines[:2]
	}

	chromeH := 6 + 2*fm.PadV + len(hintLines) + 1
	paneH := min(max(height-chromeH-4, 5), 8)
	pane := m.appendModalScrollBody("dispute_body", innerW, paneH, m.DisputeModalCursor, buildBody, &lines)
	if len(hintLines) > 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, hintLines...)
	}
	lines = append(lines, m.Theme.RuleLine(innerW))
	if banner := m.renderNoticeBanner(m.DisputeModalNotice, innerW); banner != "" {
		lines = append(lines, banner)
	}
	m.appendModalFooterActions(
		kit.PickLang(ru, "Up/Dn Action · Tab Min", "Вверх/Вниз Выбор · Tab Свернуть"),
		[]modalActionBtn{
			{label: kit.PickLang(ru, "[Enter: Resolve]", "[Enter: Решить]"), style: m.Theme.Positive, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleDisputeModalKey("enter"); return cmd }},
			{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleDisputeModalKey("esc"); return cmd }},
		},
		innerW, &lines, &hits,
	)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}
