package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

const (
	contraceptionNone          = "none"
	contraceptionBarrierPill   = "barrier_pill"
	contraceptionLARC          = "larc"
	contraceptionModalRowCount = 4
)

var contraceptionOrder = []string{
	contraceptionNone,
	contraceptionBarrierPill,
	contraceptionLARC,
}

// OpenContraceptionModal opens the Contraception & Family Planning modal ([K]).
func (m *Model) OpenContraceptionModal() {
	m.pauseForModal()
	m.openModal("contraception")
	m.ContraceptionModalNotice = ""
	m.ContraceptionModalCursor = 0
	if m.client() == nil {
		return
	}
	soc := m.client().QuerySocial(m.Lang)
	cur := soc.ContraceptionStance
	if cur == "" {
		cur = contraceptionNone
	}
	m.ContraceptionEditStance = cur
	for i, s := range contraceptionOrder {
		if s == cur {
			m.ContraceptionModalCursor = i
			break
		}
	}
}

func (m *Model) handleContraceptionModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	cur := m.ContraceptionEditStance
	if cur == "" {
		cur = contraceptionNone
	}
	commit := func() (tea.Model, tea.Cmd) {
		raw, _ := sim.MarshalPayload(sim.SetContraceptionPayload{Stance: cur})
		env := kernel.CommandEnvelope{Type: sim.CmdSetContraception, Payload: raw}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			if prev.ErrorText != "" {
				m.ContraceptionModalNotice = prev.ErrorText
			} else {
				m.ContraceptionModalNotice = kit.PickLang(ru, "Cannot apply contraception stance right now.", "Нельзя применить выбранный метод сейчас.")
			}
			return m, nil
		}
		m.popModal("contraception")
		m.ContraceptionModalNotice = ""
		return m, m.queuePreview(env)
	}

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.popModal("contraception")
		m.ContraceptionModalNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "up":
		if m.ContraceptionModalCursor > 0 {
			m.ContraceptionModalCursor--
		}
		return m, nil
	case "down":
		if m.ContraceptionModalCursor+1 < contraceptionModalRowCount {
			m.ContraceptionModalCursor++
		}
		return m, nil
	case "s":
		return commit()
	case "enter", "space":
		if m.ContraceptionModalCursor < len(contraceptionOrder) {
			cur = contraceptionOrder[m.ContraceptionModalCursor]
			m.ContraceptionEditStance = cur
			m.ContraceptionModalNotice = ""
			return m, nil
		}
		return commit()
	}
	return m, nil
}

// RenderContraceptionModal renders the Contraception & Family Planning modal.
func (m *Model) RenderContraceptionModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	soc := m.client().QuerySocial(m.Lang)
	m.ContraceptionModalCursor = kit.ClampInt(m.ContraceptionModalCursor, 0, contraceptionModalRowCount-1)

	if m.ContraceptionEditStance == "" {
		m.ContraceptionEditStance = soc.ContraceptionStance
		if m.ContraceptionEditStance == "" {
			m.ContraceptionEditStance = contraceptionNone
		}
	}

	fm := kit.ComputeModalFrame(width, height, 82, 76)
	innerW := fm.InnerW

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeader(m.tr("ui.contraception.title"), true, innerW, &lines, &hits)

	curTxt := soc.ContraceptionText
	if curTxt == "" {
		curTxt = m.tr("modern.contraception." + contraceptionNone)
	}
	pregInfo := kit.PickLang(ru, "Pregnancy: Not Pregnant", "Беременность: нет")
	if soc.ActorPregnancyMonths > 0 {
		pregInfo = fmt.Sprintf(kit.PickLang(ru, "Expecting (%dm remaining)", "Ожидание (%d мес.)"), soc.ActorPregnancyMonths)
	}
	lines = append(lines,
		joinLeftRightOpt(
			m.Theme.Badge.Render(TruncateTail(curTxt, max(innerW/2, 18), m.Theme.ASCII)),
			m.Theme.Muted.Render(TruncateTail(pregInfo, max(innerW/2-2, 14), m.Theme.ASCII)),
			innerW,
			m.Theme.ASCII,
		),
		m.Theme.RuleLine(innerW),
	)

	rawSel, _ := sim.MarshalPayload(sim.SetContraceptionPayload{Stance: m.ContraceptionEditStance})
	selPrev := m.client().Preview(m.Lang, kernel.CommandEnvelope{Type: sim.CmdSetContraception, Payload: rawSel})

	buildBody := func(rowW int) ([]string, []PaneHit, []int) {
		var bLines []string
		var pHits []PaneHit
		rLines := make([]int, contraceptionModalRowCount)
		for idx, stID := range contraceptionOrder {
			rLines[idx] = len(bLines)
			mark := "( )"
			rowSt := m.Theme.Value
			if m.ContraceptionEditStance == stID {
				mark = "(*)"
				rowSt = m.Theme.Positive
			}
			rawOpt, _ := sim.MarshalPayload(sim.SetContraceptionPayload{Stance: stID})
			optPrev := m.client().Preview(m.Lang, kernel.CommandEnvelope{Type: sim.CmdSetContraception, Payload: rawOpt})
			badge := optPrev.BadgeText
			if badge == "" {
				badge = kit.PickLang(ru, "Free / 0m", "Беспл. / 0м")
			}
			if !optPrev.Valid {
				rowSt = m.Theme.Warning
			}
			if m.ContraceptionModalCursor == idx {
				rowSt = m.Theme.Selected
			}
			prefix := "  "
			if m.ContraceptionModalCursor == idx {
				prefix = "> "
			}
			label := prefix + fmt.Sprintf("%s %s", mark, m.tr("modern.contraception."+stID))
			rendered := joinLeftRightOpt(rowSt.Render(TruncateTail(label, max(rowW-18, 20), m.Theme.ASCII)), m.Theme.Muted.Render(badge), rowW, m.Theme.ASCII)
			yLine := len(bLines)
			bLines = append(bLines, rendered)
			rowIdx := idx
			pHits = append(pHits, PaneHit{
				LineIdx: yLine, X1: 0, X2: max(rowW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.ContraceptionModalCursor = rowIdx
					_, cmd := mod.handleContraceptionModalKey("enter")
					return cmd
				},
			})
		}

		// Row 3: Apply Changes action row.
		rLines[3] = len(bLines)
		applyPrefix := "  "
		applySt := m.Theme.Positive
		if m.ContraceptionModalCursor == 3 {
			applyPrefix = "> "
			applySt = m.Theme.Selected
		}
		yApply := len(bLines)
		bLines = append(bLines, applySt.Render(TruncateTail(applyPrefix+kit.PickLang(ru, "[ Apply & Preview Selection ]", "[ Применить и предпросмотр ]"), rowW, m.Theme.ASCII)))
		pHits = append(pHits, PaneHit{
			LineIdx: yApply, X1: 0, X2: max(rowW-1, 0),
			Target: func(mod *Model) tea.Cmd {
				mod.ContraceptionModalCursor = 3
				_, cmd := mod.handleContraceptionModalKey("enter")
				return cmd
			},
		})
		return bLines, pHits, rLines
	}

	var detailStr string
	switch m.ContraceptionEditStance {
	case contraceptionBarrierPill:
		detailStr = kit.PickLang(ru, "94-97% typical encounter protection; modest monthly OOP upkeep (UHC-free).", "Надёжность 94-97% при встрече; небольшой ежемесячный расход (бесплатно при ВМС/УМС).")
	case contraceptionLARC:
		detailStr = kit.PickLang(ru, "99.5% protection for 36 months (IUD/implant); one-time insertion cost (UHC-free).", "Надёжность 99.5% на 36 мес. (ВМС/имплант); разовая установка (бесплатно при УМС).")
	default:
		detailStr = kit.PickLang(ru, "No active birth control; full clinical monthly & encounter conception risk.", "Без контрацепции; естественная вероятность зачатия по клинической шкале.")
	}
	if !selPrev.Valid && selPrev.ErrorText != "" {
		detailStr = selPrev.ErrorText
	}
	detailLines := WrapStyledLines(detailStr, innerW, m.Theme.Muted)
	if len(detailLines) > 3 {
		detailLines = detailLines[:3]
	}

	chromeH := 5 + 2*fm.PadV + len(detailLines) + 1
	paneH := min(max(height-chromeH-4, 4), 6)
	pane := m.appendModalScrollBody("contraception_body", innerW, paneH, m.ContraceptionModalCursor, buildBody, &lines)
	if len(detailLines) > 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, detailLines...)
	}
	lines = append(lines, m.Theme.RuleLine(innerW))
	if banner := m.renderNoticeBanner(m.ContraceptionModalNotice, innerW); banner != "" {
		lines = append(lines, banner)
	}
	m.appendModalFooterActions(
		kit.PickLang(ru, "Up/Dn Nav · Enter Select · Tab Min", "Вверх/Вниз · Enter Выбор · Tab Свернуть"),
		[]modalActionBtn{
			{label: kit.PickLang(ru, "[S: Apply]", "[S: Применить]"), style: m.Theme.Positive, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleContraceptionModalKey("s"); return cmd }},
			{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleContraceptionModalKey("esc"); return cmd }},
		},
		innerW, &lines, &hits,
	)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}
