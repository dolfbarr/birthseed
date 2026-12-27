package tui

import (
	"fmt"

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
			idx := kit.ClampInt(m.RemittanceCursor, 0, len(ov.Recipients)-1)
			rec := ov.Recipients[idx]
			raw, _ := sim.MarshalPayload(sim.SetRemittancePayload{RecipientID: rec.PersonID, MonthlyAmount: 50_000})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetRemittance, Payload: raw})
		}
	case "o":
		if len(ov.Recipients) > 0 {
			idx := kit.ClampInt(m.RemittanceCursor, 0, len(ov.Recipients)-1)
			rec := ov.Recipients[idx]
			raw, _ := sim.MarshalPayload(sim.SendRemittanceOneOffPayload{RecipientID: rec.PersonID, Amount: 100_000})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSendRemittanceOneOff, Payload: raw})
		}
	case "c":
		if len(ov.Recipients) > 0 {
			idx := kit.ClampInt(m.RemittanceCursor, 0, len(ov.Recipients)-1)
			rec := ov.Recipients[idx]
			raw, _ := sim.MarshalPayload(sim.SetRemittancePayload{RecipientID: rec.PersonID, Cancel: true})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetRemittance, Payload: raw})
		}
	case "s":
		if len(ov.Recipients) > 0 {
			idx := kit.ClampInt(m.RemittanceCursor, 0, len(ov.Recipients)-1)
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
		m.Theme.Muted.Render(kit.PickLang(ru, "[Tab] Minimize · [Esc] Close", "[Tab] Свернуть · [Esc] Закрыть")),
		innerW,
		m.Theme.ASCII,
	)

	ov := m.client().QueryRemittances(m.Lang)
	var lines []string
	if len(ov.Recipients) == 0 {
		lines = append(lines, m.Theme.Muted.Render(m.client().RenderCatalogKey(m.Lang, "modern.tui.remit.empty", nil)))
	} else {
		curIdx := kit.ClampInt(m.RemittanceCursor, 0, len(ov.Recipients)-1)
		for i, rec := range ov.Recipients {
			prefix := "  "
			style := m.Theme.Value
			if i == curIdx {
				prefix = "> "
				style = m.Theme.Selected
			}
			feeTxt := fmt.Sprintf("%.1f%%", float64(rec.CorridorFeeBps)/100.0)
			if rec.CorridorBlocked {
				feeTxt = kit.PickLang(ru, "EMBARGO", "ЭМБАРГО")
			}
			moTxt := kit.PickLang(ru, "none", "нет")
			if rec.ActiveMonthly > 0 {
				moTxt = m.client().FormatDisplayMoney(rec.ActiveMonthly, ov.SendCurrency)
			}
			visaTxt := ""
			if rec.SponsorshipState != "" {
				visaTxt = " · " + kit.PickLang(ru, "Visa: ", "Виза: ") + rec.SponsorshipState
			}
			row := fmt.Sprintf("%s%s (%s) · %s · %s: %s%s",
				prefix, rec.Name, rec.CountryISO3, feeTxt,
				kit.PickLang(ru, "Monthly", "В мес."), moTxt, visaTxt)
			lines = append(lines, ClampLine(style.Render(TruncateTail(row, innerW-2, m.Theme.ASCII)), innerW-2))
		}
	}

	bodyH := max(fm.MaxBodyH-4, 6)
	outLines := []string{hdr, rule}
	pane := m.renderModalScrollBody("remit_body", innerW, bodyH, -1, nil, lines, nil, &outLines)
	outLines = append(outLines, rule, m.Theme.Muted.Render(TruncateTail(footerTxt, innerW, m.Theme.ASCII)))
	return m.placeModalFrame(outLines, fm, w, h, false, nil, pane)
}
