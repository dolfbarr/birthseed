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
	financeModeSeparate         = "separate"
	financeModeProportional     = "proportional_split"
	financeModeJointPool        = "joint_pool"
	financeModePartnerSupported = "partner_supported"
	financeModalRowCount        = 7
)

var financeModeOrder = []string{
	financeModeSeparate,
	financeModeProportional,
	financeModeJointPool,
	financeModePartnerSupported,
}

func (m *Model) activeFinancePartner(soc sim.SocialView) *sim.SocialContactRow {
	for i := range soc.Contacts {
		c := &soc.Contacts[i]
		if !c.Alive {
			continue
		}
		if c.Relation == kernel.RelSpouse && c.Stage != "stage:separated" && c.Stage != "stage:divorced" && c.Stage != "stage:widowed" {
			return c
		}
	}
	for i := range soc.Contacts {
		c := &soc.Contacts[i]
		if !c.Alive {
			continue
		}
		if c.Relation == kernel.RelPartner && (c.Stage == "stage:cohabiting" || c.Stage == "stage:engaged") {
			return c
		}
	}
	return nil
}

// OpenFinanceModal opens the 4-scheme Household Finances & Partner Support modal.
func (m *Model) OpenFinanceModal() {
	m.Playing = false
	m.ShowFinanceModal = true
	m.FinanceModalNotice = ""
	m.FinanceModalCursor = 0
	if m.Engine == nil {
		return
	}
	soc := m.Engine.QuerySocial(m.Lang)
	mode := soc.HouseholdFinanceMode
	if mode == "" {
		mode = financeModeSeparate
	}
	m.FinanceEditMode = mode
	for i, opt := range financeModeOrder {
		if opt == mode {
			m.FinanceModalCursor = i
			break
		}
	}
	partner := m.activeFinancePartner(soc)
	var actorID kernel.EntityID
	if m.Engine.State != nil {
		actorID = m.Engine.State.ActiveActorID
	}
	supID := soc.FinanceSupporterID
	if supID == 0 {
		if partner != nil {
			supID = partner.PersonID
		} else {
			supID = actorID
		}
	}
	m.FinanceEditSupporterID = supID
	pct := int(soc.DependentAllowanceFrac*100 + 0.5)
	if pct == 0 {
		pct = 10
	}
	if pct > 20 {
		pct = 20
	}
	m.FinanceEditAllowancePct = (pct / 5) * 5
}

func (m *Model) buildFinancePayload(soc sim.SocialView) sim.SetHouseholdFinancePayload {
	mode := m.FinanceEditMode
	if mode == "" {
		mode = financeModeSeparate
	}
	p := sim.SetHouseholdFinancePayload{Mode: mode}
	if mode == financeModePartnerSupported {
		supID := m.FinanceEditSupporterID
		if supID == 0 {
			if partner := m.activeFinancePartner(soc); partner != nil {
				supID = partner.PersonID
			}
		}
		p.SupporterID = supID
		p.AllowanceFrac = float64(clampInt(m.FinanceEditAllowancePct, 0, 20)) / 100.0
	}
	return p
}

func (m *Model) handleFinanceModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	soc := m.Engine.QuerySocial(m.Lang)
	partner := m.activeFinancePartner(soc)
	var actorID kernel.EntityID
	if m.Engine != nil && m.Engine.State != nil {
		actorID = m.Engine.State.ActiveActorID
	}

	toggleSupporter := func() {
		if partner == nil {
			m.FinanceEditSupporterID = actorID
			return
		}
		if m.FinanceEditSupporterID == partner.PersonID {
			m.FinanceEditSupporterID = actorID
		} else {
			m.FinanceEditSupporterID = partner.PersonID
		}
	}
	stepAllowance := func(dir int) {
		steps := []int{0, 5, 10, 15, 20}
		cur := clampInt((m.FinanceEditAllowancePct/5)*5, 0, 20)
		idx := 2
		for i, s := range steps {
			if s == cur {
				idx = i
				break
			}
		}
		next := (idx + dir + len(steps)) % len(steps)
		m.FinanceEditAllowancePct = steps[next]
	}
	commit := func() (tea.Model, tea.Cmd) {
		p := m.buildFinancePayload(soc)
		raw, _ := sim.MarshalPayload(p)
		env := kernel.CommandEnvelope{Type: sim.CmdSetHouseholdFinance, Payload: raw}
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			if prev.ErrorText != "" {
				m.FinanceModalNotice = prev.ErrorText
			} else {
				m.FinanceModalNotice = pickLang(ru, "Cannot apply this finance scheme right now.", "Сейчас нельзя применить этот режим бюджета.")
			}
			return m, nil
		}
		m.ShowFinanceModal = false
		m.FinanceModalNotice = ""
		return m, m.queuePreview(env)
	}

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.ShowFinanceModal = false
		m.FinanceModalNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "up":
		if m.FinanceModalCursor > 0 {
			m.FinanceModalCursor--
		}
		return m, nil
	case "down":
		if m.FinanceModalCursor+1 < financeModalRowCount {
			m.FinanceModalCursor++
		}
		return m, nil
	case "left":
		switch m.FinanceModalCursor {
		case 4:
			toggleSupporter()
		case 5:
			stepAllowance(-1)
		}
		return m, nil
	case "right":
		switch m.FinanceModalCursor {
		case 4:
			toggleSupporter()
		case 5:
			stepAllowance(1)
		}
		return m, nil
	case "s":
		return commit()
	case "enter", "space":
		if m.FinanceModalCursor < len(financeModeOrder) {
			m.FinanceEditMode = financeModeOrder[m.FinanceModalCursor]
			m.FinanceModalNotice = ""
			return m, nil
		}
		switch m.FinanceModalCursor {
		case 4:
			toggleSupporter()
			return m, nil
		case 5:
			stepAllowance(1)
			return m, nil
		case 6:
			return commit()
		}
	}
	return m, nil
}

// RenderFinanceModal renders the Household Finances & Partner Support modal.
func (m *Model) RenderFinanceModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 96
	soc := m.Engine.QuerySocial(m.Lang)
	partner := m.activeFinancePartner(soc)
	m.FinanceModalCursor = clampInt(m.FinanceModalCursor, 0, financeModalRowCount-1)

	if m.FinanceEditMode == "" {
		m.FinanceEditMode = soc.HouseholdFinanceMode
		if m.FinanceEditMode == "" {
			m.FinanceEditMode = financeModeSeparate
		}
	}

	boxW := minInt(width-4, 86)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 78)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 38)

	minBtn := m.tr("ui.dock.minimize_btn")
	title := m.tr("ui.finance.title")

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

	partnerName := pickLang(ru, "No live-in/spouse partner", "Нет партнёра/супруга")
	if partner != nil {
		partnerName = fmt.Sprintf("%s (%s)", partner.Name, partner.RelationText)
	}
	curModeTxt := soc.HouseholdFinanceModeText
	if curModeTxt == "" {
		curModeTxt = m.tr("modern.finance_mode.separate")
	}
	lines = append(lines,
		joinLeftRightOpt(
			m.Theme.Badge.Render(TruncateTail(curModeTxt, maxInt(innerW/2, 18), m.Theme.ASCII)),
			m.Theme.Muted.Render(TruncateTail(partnerName, maxInt(innerW/2-2, 14), m.Theme.ASCII)),
			innerW,
			m.Theme.ASCII,
		),
		m.Theme.RuleLine(innerW),
	)

	supporterName := pickLang(ru, "You (Actor)", "Вы (Игрок)")
	if partner != nil && m.FinanceEditSupporterID == partner.PersonID {
		supporterName = partner.Name
	}

	pCheck := m.buildFinancePayload(soc)
	rawPrev, _ := sim.MarshalPayload(pCheck)
	livePrev := m.Engine.Preview(m.Lang, kernel.CommandEnvelope{Type: sim.CmdSetHouseholdFinance, Payload: rawPrev})

	type finRow struct {
		idx   int
		label string
		val   string
		st    lipgloss.Style
	}
	rows := []finRow{}
	for idx, modeID := range financeModeOrder {
		mark := "( )"
		st := m.Theme.Value
		if m.FinanceEditMode == modeID {
			mark = "(*)"
			st = m.Theme.Positive
		}
		testP := sim.SetHouseholdFinancePayload{Mode: modeID}
		if modeID == financeModePartnerSupported {
			testP = pCheck
			testP.Mode = modeID
		}
		rawT, _ := sim.MarshalPayload(testP)
		tp := m.Engine.Preview(m.Lang, kernel.CommandEnvelope{Type: sim.CmdSetHouseholdFinance, Payload: rawT})
		badge := tp.BadgeText
		if badge == "" && !tp.Valid {
			badge = pickLang(ru, "Blocked", "Недоступно")
		}
		if !tp.Valid {
			st = m.Theme.Warning
		}
		rows = append(rows, finRow{
			idx:   idx,
			label: fmt.Sprintf("%s %s", mark, m.tr("modern.finance_mode."+modeID)),
			val:   badge,
			st:    st,
		})
	}
	allowSt := m.Theme.Locked
	if m.FinanceEditMode == financeModePartnerSupported {
		allowSt = m.Theme.Badge
	}
	rows = append(rows,
		finRow{
			idx:   4,
			label: m.tr("ui.finance.supporter"),
			val:   fmt.Sprintf("< %s >", supporterName),
			st:    allowSt,
		},
		finRow{
			idx:   5,
			label: m.tr("ui.finance.allowance"),
			val:   fmt.Sprintf("< %d%% >", m.FinanceEditAllowancePct),
			st:    allowSt,
		},
		finRow{
			idx:   6,
			label: pickLang(ru, ">> Apply Finance Scheme [S / Enter]", ">> Применить режим бюджета [S / Enter]"),
			val:   livePrev.BadgeText,
			st: func() lipgloss.Style {
				if !livePrev.Valid {
					return m.Theme.Warning
				}
				return m.Theme.Positive
			}(),
		},
	)

	buildBody := func(paneW int) ([]string, []PaneHit, []int) {
		var body []string
		var ph []PaneHit
		rl := make([]int, len(rows))
		for _, r := range rows {
			rl[r.idx] = len(body)
			prefix := "  "
			lst := m.Theme.Value
			if m.FinanceModalCursor == r.idx {
				prefix = "> "
				lst = m.Theme.Selected
			}
			line := ClampLine(joinLeftRightOpt(
				lst.Render(TruncateTail(prefix+r.label, maxInt(paneW-ansi.StringWidth(r.val)-2, 16), m.Theme.ASCII)),
				r.st.Render(r.val),
				paneW, m.Theme.ASCII), paneW)
			y := len(body)
			body = append(body, line)
			rowIdx := r.idx
			ph = append(ph, PaneHit{
				LineIdx: y, X1: 0, X2: paneW - 1,
				Target: func(mod *Model) tea.Cmd {
					mod.FinanceModalCursor = rowIdx
					_, cmd := mod.handleFinanceModalKey("enter")
					return cmd
				},
			})
		}
		return body, ph, rl
	}

	var detailLines []string
	if soc.MaritalPropText != "" {
		detailLines = append(detailLines, m.Theme.Muted.Render(TruncateTail(
			fmt.Sprintf("%s · %s", soc.MaritalPropText, soc.DivorceAccessText), innerW, m.Theme.ASCII)))
	}
	statusHint := pickLang(ru, "Split household costs smoothly each month without extra friction.", "Прозрачное распределение ежемесячных расходов семьи без скрытого напряжения.")
	hintStyle := m.Theme.Footer
	if !livePrev.Valid && livePrev.ErrorText != "" {
		statusHint = livePrev.ErrorText
		hintStyle = m.Theme.Warning
	}
	detailLines = append(detailLines, WrapStyledLines(statusHint, innerW, hintStyle)...)
	if len(detailLines) > 3 {
		detailLines = detailLines[:3]
	}

	chromeH := 5 + 2*padV + len(detailLines) + 1
	paneH := maxInt(height-chromeH-4, 5)
	if paneH > 9 {
		paneH = 9
	}

	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}
	reqOff := m.paneOffset("finance_body")
	if m.FinanceModalCursor < len(rowLines) {
		rl := rowLines[m.FinanceModalCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl >= reqOff+paneH {
			reqOff = maxInt(rl+1-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "finance_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("finance_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	if len(detailLines) > 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, detailLines...)
	}
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.FinanceModalNotice != "" {
		lines = append(lines, WrapStyledLines(m.FinanceModalNotice, innerW, m.Theme.Warning)...)
	} else {
		saveBtn := pickLang(ru, "[S: Apply]", "[S: Применить]")
		closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		rightBtns := saveBtn + " " + closeBtn
		footRelY := len(lines)
		footTxt := TruncateTail(pickLang(ru, "Up/Dn Nav · Left/Right Option · Tab Min", "Вверх/Вниз · Влево/Вправо · Tab Свернуть"), maxInt(innerW-ansi.StringWidth(rightBtns)-2, 12), m.Theme.ASCII)
		lines = append(lines, joinLeftRightOpt(m.Theme.Footer.Render(footTxt), m.Theme.Positive.Render(saveBtn)+" "+m.Theme.Muted.Render(closeBtn), innerW, m.Theme.ASCII))
		rw := ansi.StringWidth(rightBtns)
		sw := ansi.StringWidth(saveBtn)
		cw := ansi.StringWidth(closeBtn)
		rightX := maxInt(innerW-rw, 0)
		hits = append(hits,
			hitSpec{
				relX: rightX, relY: footRelY, w: sw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleFinanceModalKey("s"); return cmd },
			},
			hitSpec{
				relX: rightX + sw + 1, relY: footRelY, w: cw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleFinanceModalKey("esc"); return cmd },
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
	m.registerPaneRect("finance_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}
