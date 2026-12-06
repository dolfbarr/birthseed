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
	m.Playing = false
	m.ShowContraceptionModal = true
	m.ContraceptionModalNotice = ""
	m.ContraceptionModalCursor = 0
	if m.Engine == nil {
		return
	}
	soc := m.Engine.QuerySocial(m.Lang)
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
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			if prev.ErrorText != "" {
				m.ContraceptionModalNotice = prev.ErrorText
			} else {
				m.ContraceptionModalNotice = pickLang(ru, "Cannot apply contraception stance right now.", "Нельзя применить выбранный метод сейчас.")
			}
			return m, nil
		}
		m.ShowContraceptionModal = false
		m.ContraceptionModalNotice = ""
		return m, m.queuePreview(env)
	}

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.ShowContraceptionModal = false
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
	compact := height <= 25 || width < 96
	soc := m.Engine.QuerySocial(m.Lang)
	m.ContraceptionModalCursor = clampInt(m.ContraceptionModalCursor, 0, contraceptionModalRowCount-1)

	if m.ContraceptionEditStance == "" {
		m.ContraceptionEditStance = soc.ContraceptionStance
		if m.ContraceptionEditStance == "" {
			m.ContraceptionEditStance = contraceptionNone
		}
	}

	boxW := minInt(width-4, 82)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 38)

	minBtn := m.tr("ui.dock.minimize_btn")
	title := m.tr("ui.contraception.title")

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

	curTxt := soc.ContraceptionText
	if curTxt == "" {
		curTxt = m.tr("modern.contraception." + contraceptionNone)
	}
	pregInfo := pickLang(ru, "Pregnancy: Not Pregnant", "Беременность: нет")
	if soc.ActorPregnancyMonths > 0 {
		pregInfo = fmt.Sprintf(pickLang(ru, "Expecting (%dm remaining)", "Ожидание (%d мес.)"), soc.ActorPregnancyMonths)
	}
	lines = append(lines,
		joinLeftRightOpt(
			m.Theme.Badge.Render(TruncateTail(curTxt, maxInt(innerW/2, 18), m.Theme.ASCII)),
			m.Theme.Muted.Render(TruncateTail(pregInfo, maxInt(innerW/2-2, 14), m.Theme.ASCII)),
			innerW,
			m.Theme.ASCII,
		),
		m.Theme.RuleLine(innerW),
	)

	rawSel, _ := sim.MarshalPayload(sim.SetContraceptionPayload{Stance: m.ContraceptionEditStance})
	selPrev := m.Engine.Preview(m.Lang, kernel.CommandEnvelope{Type: sim.CmdSetContraception, Payload: rawSel})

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
			optPrev := m.Engine.Preview(m.Lang, kernel.CommandEnvelope{Type: sim.CmdSetContraception, Payload: rawOpt})
			badge := optPrev.BadgeText
			if badge == "" {
				badge = pickLang(ru, "Free / 0m", "Беспл. / 0м")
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
			rendered := joinLeftRightOpt(rowSt.Render(TruncateTail(label, maxInt(rowW-18, 20), m.Theme.ASCII)), m.Theme.Muted.Render(badge), rowW, m.Theme.ASCII)
			yLine := len(bLines)
			bLines = append(bLines, rendered)
			rowIdx := idx
			pHits = append(pHits, PaneHit{
				LineIdx: yLine, X1: 0, X2: maxInt(rowW-1, 0),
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
		bLines = append(bLines, applySt.Render(TruncateTail(applyPrefix+pickLang(ru, "[ Apply & Preview Selection ]", "[ Применить и предпросмотр ]"), rowW, m.Theme.ASCII)))
		pHits = append(pHits, PaneHit{
			LineIdx: yApply, X1: 0, X2: maxInt(rowW-1, 0),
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
		detailStr = pickLang(ru, "94-97% typical encounter protection; modest monthly OOP upkeep (UHC-free).", "Надёжность 94-97% при встрече; небольшой ежемесячный расход (бесплатно при ВМС/УМС).")
	case contraceptionLARC:
		detailStr = pickLang(ru, "99.5% protection for 36 months (IUD/implant); one-time insertion cost (UHC-free).", "Надёжность 99.5% на 36 мес. (ВМС/имплант); разовая установка (бесплатно при УМС).")
	default:
		detailStr = pickLang(ru, "No active birth control; full clinical monthly & encounter conception risk.", "Без контрацепции; естественная вероятность зачатия по клинической шкале.")
	}
	if !selPrev.Valid && selPrev.ErrorText != "" {
		detailStr = selPrev.ErrorText
	}
	detailLines := WrapStyledLines(detailStr, innerW, m.Theme.Muted)
	if len(detailLines) > 3 {
		detailLines = detailLines[:3]
	}

	chromeH := 5 + 2*padV + len(detailLines) + 1
	paneH := maxInt(height-chromeH-4, 4)
	if paneH > 6 {
		paneH = 6
	}
	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}
	reqOff := m.paneOffset("contraception_body")
	if m.ContraceptionModalCursor < len(rowLines) {
		rl := rowLines[m.ContraceptionModalCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl >= reqOff+paneH {
			reqOff = maxInt(rl+1-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "contraception_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("contraception_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	if len(detailLines) > 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, detailLines...)
	}
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.ContraceptionModalNotice != "" {
		lines = append(lines, WrapStyledLines(m.ContraceptionModalNotice, innerW, m.Theme.Warning)...)
	} else {
		saveBtn := pickLang(ru, "[S: Apply]", "[S: Применить]")
		closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		rightBtns := saveBtn + " " + closeBtn
		footRelY := len(lines)
		footTxt := TruncateTail(pickLang(ru, "Up/Dn Nav · Enter Select · Tab Min", "Вверх/Вниз · Enter Выбор · Tab Свернуть"), maxInt(innerW-ansi.StringWidth(rightBtns)-2, 12), m.Theme.ASCII)
		lines = append(lines, joinLeftRightOpt(m.Theme.Footer.Render(footTxt), m.Theme.Positive.Render(saveBtn)+" "+m.Theme.Muted.Render(closeBtn), innerW, m.Theme.ASCII))
		rw := ansi.StringWidth(rightBtns)
		sw := ansi.StringWidth(saveBtn)
		cw := ansi.StringWidth(closeBtn)
		rightX := maxInt(innerW-rw, 0)
		hits = append(hits,
			hitSpec{
				relX: rightX, relY: footRelY, w: sw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleContraceptionModalKey("s"); return cmd },
			},
			hitSpec{
				relX: rightX + sw + 1, relY: footRelY, w: cw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleContraceptionModalKey("esc"); return cmd },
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
	m.registerPaneRect("contraception_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}
