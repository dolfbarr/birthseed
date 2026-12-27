package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

// OpenFamilyOfficeModal opens the Family Office (SFO / 2-20 MFO) management modal (v1.4.0).
func (m *Model) OpenFamilyOfficeModal() {
	m.pauseForModal()
	m.openModal("family_office")
	m.setPaneOffset("fo_body", 0)
}

func (m *Model) handleFamilyOfficeModalKey(key string) (tea.Model, tea.Cmd) {
	if m.client() == nil {
		m.popModal("family_office")
		return m, nil
	}
	fo := m.client().QueryFamilyOffice(m.Lang)
	switch key {
	case "esc":
		m.popModal("family_office")
		return m, m.maybeResumeAutoPlay()
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "up":
		m.scrollPane("fo_body", -1, m.maxOffsetForPane("fo_body"))
	case "down":
		m.scrollPane("fo_body", 1, m.maxOffsetForPane("fo_body"))
	case "e":
		if !fo.Established {
			raw, _ := sim.MarshalPayload(sim.EstablishFamilyOfficePayload{Strategy: "multi_asset"})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdEstablishFamilyOffice, Payload: raw})
		}
	case "d":
		if fo.Established {
			raw, _ := sim.MarshalPayload(sim.FundFamilyOfficePayload{FOID: fo.FOID, Amount: 50_000_000})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdFundFamilyOffice, Payload: raw})
		}
	case "w":
		if fo.Established {
			raw, _ := sim.MarshalPayload(sim.FundFamilyOfficePayload{FOID: fo.FOID, Amount: 50_000_000, Withdraw: true})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdFundFamilyOffice, Payload: raw})
		}
	case "l":
		if fo.Established && fo.EligibleForMFO {
			raw, _ := sim.MarshalPayload(sim.RaiseFOLPCapitalPayload{
				FOID:           fo.FOID,
				TargetLPAmount: fo.MaxAdditionalLP / 2,
				Strategy:       fo.Strategy,
			})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRaiseFOLPCapital, Payload: raw})
		}
	}
	return m, nil
}

// RenderFamilyOfficeModal renders the Family Office & 2/20 External Capital modal using internal/tui/kit.
func (m *Model) RenderFamilyOfficeModal(w, h int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	fm := kit.ComputeModalFrame(w, h, 96, 74)
	innerW := fm.InnerW
	rule := m.Theme.RuleLine(innerW)

	title := m.client().RenderCatalogKey(m.Lang, "modern.tui.fo.title", nil)
	footerTxt := m.client().RenderCatalogKey(m.Lang, "modern.tui.fo.footer", nil)
	hdr := joinLeftRightOpt(
		m.Theme.PanelTitle.Render(title),
		m.Theme.Muted.Render(pickLang(ru, "[Tab] Minimize · [Esc] Close", "[Tab] Свернуть · [Esc] Закрыть")),
		innerW,
		m.Theme.ASCII,
	)

	fo := m.client().QueryFamilyOffice(m.Lang)
	var lines []string
	if !fo.Established {
		lines = append(lines, m.Theme.Muted.Render(m.client().RenderCatalogKey(m.Lang, "modern.tui.fo.empty", nil)))
		status := pickLang(ru, "Eligibility: Not yet met", "Статус: требования пока не выполнены")
		if fo.EligibleForSFO {
			status = pickLang(ru, "Eligibility: Ready to establish SFO ([E])", "Статус: можно учредить семейный офис ([E])")
		}
		lines = append(lines, "", m.Theme.Value.Render(status))
	} else {
		tierLabel := pickLang(ru, "Single-Family Office", "Частный семейный офис")
		if fo.Tier == "mfo" {
			tierLabel = pickLang(ru, "Multi-Family Office (2/20)", "Мультисемейный фонд (2/20)")
		}
		lines = append(lines,
			RenderWrappedKV(pickLang(ru, "Structure", "Структура"), tierLabel, innerW-2, m.Theme.Label, m.Theme.Selected)...,
		)
		lines = append(lines,
			RenderWrappedKV(pickLang(ru, "Total AUM / NAV", "Активы под управлением"), m.client().FormatDisplayMoney(fo.TotalNAV, fo.Currency), innerW-2, m.Theme.Label, m.Theme.Positive)...,
		)
		lines = append(lines,
			RenderWrappedKV(pickLang(ru, "Liquid Treasury", "Ликвидный остаток"), m.client().FormatDisplayMoney(fo.LiquidCash, fo.Currency), innerW-2, m.Theme.Label, m.Theme.Value)...,
		)
		lines = append(lines,
			RenderWrappedKV(pickLang(ru, "Owner Capital / Equity", "Собственный капитал"), fmt.Sprintf("%s / %s", m.client().FormatDisplayMoney(fo.GPCapital, fo.Currency), m.client().FormatDisplayMoney(fo.GPEquity, fo.Currency)), innerW-2, m.Theme.Label, m.Theme.Value)...,
		)
		lines = append(lines,
			RenderWrappedKV(pickLang(ru, "External Investors NAV", "Капитал внешних пайщиков"), m.client().FormatDisplayMoney(fo.ExternalLPNAV, fo.Currency), innerW-2, m.Theme.Label, m.Theme.Value)...,
		)
		lines = append(lines,
			RenderWrappedKV(pickLang(ru, "High-Water Mark", "Порог максимума"), m.client().FormatDisplayMoney(fo.HighWaterMark, fo.Currency), innerW-2, m.Theme.Label, m.Theme.Muted)...,
		)
		lines = append(lines,
			RenderWrappedKV(pickLang(ru, "Accrued Carry", "Накопленная премия"), m.client().FormatDisplayMoney(fo.AccruedCarry, fo.Currency), innerW-2, m.Theme.Label, m.Theme.Positive)...,
		)
		lines = append(lines,
			RenderWrappedKV(pickLang(ru, "Monthly Overhead", "Ежемесячные расходы"), m.client().FormatDisplayMoney(fo.MonthlyOpEx, fo.Currency), innerW-2, m.Theme.Label, m.Theme.Warning)...,
		)
	}

	bodyH := maxInt(fm.MaxBodyH-4, 6)
	bodyRendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "fo_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    lines,
		Offset:   m.PaneScroll["fo_body"],
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("fo_body", actOff)

	footer := m.Theme.Muted.Render(TruncateTail(footerTxt, innerW, m.Theme.ASCII))
	content := strings.Join([]string{hdr, rule, bodyRendered, rule, footer}, "\n")
	placed, startX, startY, _, _ := kit.RenderModalBox(content, fm, w, h, false, m.Theme)
	m.registerPaneRect("fo_body", startX, startY+2, minInt(startX+innerW-1, w-1), minInt(startY+2+bodyH-1, h-1), maxOff)
	return m.Theme.ClampFrame(placed, w, h)
}
