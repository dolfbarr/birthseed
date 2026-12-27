package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

// OpenRemittanceModal opens the Diaspora Remittances & Family Reunification modal (v1.4.0).
func (m *Model) OpenRemittanceModal() {
	m.pauseForModal()
	m.openModal("remittance")
	m.RemittanceCursor = 0
	m.setPaneOffset("remit_body", 0)
}

func (m *Model) handleRemittanceModalKey(key string) (tea.Model, tea.Cmd) {
	if m.client() == nil {
		m.popModal("remittance")
		return m, nil
	}
	ov := m.client().QueryRemittances(m.Lang)
	switch key {
	case "esc":
		m.popModal("remittance")
		return m, m.maybeResumeAutoPlay()
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "up":
		if len(ov.Recipients) > 0 && m.RemittanceCursor > 0 {
			m.RemittanceCursor--
		}
	case "down":
		if len(ov.Recipients) > 0 && m.RemittanceCursor < len(ov.Recipients)-1 {
			m.RemittanceCursor++
		}
	case "r":
		if len(ov.Recipients) > 0 {
			idx := clampInt(m.RemittanceCursor, 0, len(ov.Recipients)-1)
			rec := ov.Recipients[idx]
			raw, _ := sim.MarshalPayload(sim.SetRemittancePayload{RecipientID: rec.PersonID, MonthlyAmount: 50_000})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetRemittance, Payload: raw})
		}
	case "o":
		if len(ov.Recipients) > 0 {
			idx := clampInt(m.RemittanceCursor, 0, len(ov.Recipients)-1)
			rec := ov.Recipients[idx]
			raw, _ := sim.MarshalPayload(sim.SendRemittanceOneOffPayload{RecipientID: rec.PersonID, Amount: 100_000})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSendRemittanceOneOff, Payload: raw})
		}
	case "c":
		if len(ov.Recipients) > 0 {
			idx := clampInt(m.RemittanceCursor, 0, len(ov.Recipients)-1)
			rec := ov.Recipients[idx]
			raw, _ := sim.MarshalPayload(sim.SetRemittancePayload{RecipientID: rec.PersonID, Cancel: true})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetRemittance, Payload: raw})
		}
	case "s":
		if len(ov.Recipients) > 0 {
			idx := clampInt(m.RemittanceCursor, 0, len(ov.Recipients)-1)
			rec := ov.Recipients[idx]
			raw, _ := sim.MarshalPayload(sim.SponsorRelativeVisaPayload{RelativeID: rec.PersonID})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSponsorRelativeVisa, Payload: raw})
		}
	}
	return m, nil
}

// RenderRemittanceModal renders diaspora remittance corridors & family reunification sponsorship status.
func (m *Model) RenderRemittanceModal(w, h int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	fm := kit.ComputeModalFrame(w, h, 98, 74)
	innerW := fm.InnerW
	rule := m.Theme.RuleLine(innerW)

	title := m.client().RenderCatalogKey(m.Lang, "modern.tui.remit.title", nil)
	footerTxt := m.client().RenderCatalogKey(m.Lang, "modern.tui.remit.footer", nil)
	hdr := joinLeftRightOpt(
		m.Theme.PanelTitle.Render(title),
		m.Theme.Muted.Render(pickLang(ru, "[Tab] Minimize · [Esc] Close", "[Tab] Свернуть · [Esc] Закрыть")),
		innerW,
		m.Theme.ASCII,
	)

	ov := m.client().QueryRemittances(m.Lang)
	var lines []string
	if len(ov.Recipients) == 0 {
		lines = append(lines, m.Theme.Muted.Render(m.client().RenderCatalogKey(m.Lang, "modern.tui.remit.empty", nil)))
	} else {
		curIdx := clampInt(m.RemittanceCursor, 0, len(ov.Recipients)-1)
		for i, rec := range ov.Recipients {
			prefix := "  "
			style := m.Theme.Value
			if i == curIdx {
				prefix = "> "
				style = m.Theme.Selected
			}
			feeTxt := fmt.Sprintf("%.1f%%", float64(rec.CorridorFeeBps)/100.0)
			if rec.CorridorBlocked {
				feeTxt = pickLang(ru, "EMBARGO", "ЭМБАРГО")
			}
			moTxt := pickLang(ru, "none", "нет")
			if rec.ActiveMonthly > 0 {
				moTxt = m.client().FormatDisplayMoney(rec.ActiveMonthly, ov.SendCurrency)
			}
			visaTxt := ""
			if rec.SponsorshipState != "" {
				visaTxt = " · " + pickLang(ru, "Visa: ", "Виза: ") + rec.SponsorshipState
			}
			row := fmt.Sprintf("%s%s (%s) · %s · %s: %s%s",
				prefix, rec.Name, rec.CountryISO3, feeTxt,
				pickLang(ru, "Monthly", "В мес."), moTxt, visaTxt)
			lines = append(lines, ClampLine(style.Render(TruncateTail(row, innerW-2, m.Theme.ASCII)), innerW-2))
		}
	}

	bodyH := maxInt(fm.MaxBodyH-4, 6)
	bodyRendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "remit_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    lines,
		Offset:   m.PaneScroll["remit_body"],
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("remit_body", actOff)

	footer := m.Theme.Muted.Render(TruncateTail(footerTxt, innerW, m.Theme.ASCII))
	content := strings.Join([]string{hdr, rule, bodyRendered, rule, footer}, "\n")
	placed, startX, startY, _, _ := kit.RenderModalBox(content, fm, w, h, false, m.Theme)
	m.registerPaneRect("remit_body", startX, startY+2, minInt(startX+innerW-1, w-1), minInt(startY+2+bodyH-1, h-1), maxOff)
	return m.Theme.ClampFrame(placed, w, h)
}
