package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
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
	m.pauseForModal()
	m.openModal("finance")
	m.FinanceModalNotice = ""
	m.FinanceModalCursor = 0
	if m.client() == nil {
		return
	}
	soc := m.client().QuerySocial(m.Lang)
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
	actorID := m.stateSummary().ActiveActorID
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
		p.AllowanceFrac = float64(kit.ClampInt(m.FinanceEditAllowancePct, 0, 20)) / 100.0
	}
	return p
}

func (m *Model) handleFinanceModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	soc := m.client().QuerySocial(m.Lang)
	partner := m.activeFinancePartner(soc)
	actorID := m.stateSummary().ActiveActorID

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
		cur := kit.ClampInt((m.FinanceEditAllowancePct/5)*5, 0, 20)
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
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			if prev.ErrorText != "" {
				m.FinanceModalNotice = prev.ErrorText
			} else {
				m.FinanceModalNotice = kit.PickLang(ru, "Cannot apply this finance scheme right now.", "Сейчас нельзя применить этот режим бюджета.")
			}
			return m, nil
		}
		m.popModal("finance")
		m.FinanceModalNotice = ""
		return m, m.queuePreview(env)
	}

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.popModal("finance")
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
	soc := m.client().QuerySocial(m.Lang)
	partner := m.activeFinancePartner(soc)
	m.FinanceModalCursor = kit.ClampInt(m.FinanceModalCursor, 0, financeModalRowCount-1)

	if m.FinanceEditMode == "" {
		m.FinanceEditMode = soc.HouseholdFinanceMode
		if m.FinanceEditMode == "" {
			m.FinanceEditMode = financeModeSeparate
		}
	}

	fm := kit.ComputeModalFrame(width, height, 86, 78)
	innerW := fm.InnerW

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeader(m.tr("ui.finance.title"), true, innerW, &lines, &hits)

	partnerName := kit.PickLang(ru, "No live-in/spouse partner", "Нет партнёра/супруга")
	if partner != nil {
		partnerName = fmt.Sprintf("%s (%s)", partner.Name, partner.RelationText)
	}
	curModeTxt := soc.HouseholdFinanceModeText
	if curModeTxt == "" {
		curModeTxt = m.tr("modern.finance_mode.separate")
	}
	lines = append(lines,
		joinLeftRightOpt(
			m.Theme.Badge.Render(TruncateTail(curModeTxt, max(innerW/2, 18), m.Theme.ASCII)),
			m.Theme.Muted.Render(TruncateTail(partnerName, max(innerW/2-2, 14), m.Theme.ASCII)),
			innerW,
			m.Theme.ASCII,
		),
		m.Theme.RuleLine(innerW),
	)

	supporterName := kit.PickLang(ru, "You (Actor)", "Вы (Игрок)")
	if partner != nil && m.FinanceEditSupporterID == partner.PersonID {
		supporterName = partner.Name
	}

	pCheck := m.buildFinancePayload(soc)
	rawPrev, _ := sim.MarshalPayload(pCheck)
	livePrev := m.client().Preview(m.Lang, kernel.CommandEnvelope{Type: sim.CmdSetHouseholdFinance, Payload: rawPrev})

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
		tp := m.client().Preview(m.Lang, kernel.CommandEnvelope{Type: sim.CmdSetHouseholdFinance, Payload: rawT})
		badge := tp.BadgeText
		if badge == "" && !tp.Valid {
			badge = kit.PickLang(ru, "Blocked", "Недоступно")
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
			label: kit.PickLang(ru, ">> Apply Finance Scheme [S / Enter]", ">> Применить режим бюджета [S / Enter]"),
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
				lst.Render(TruncateTail(prefix+r.label, max(paneW-ansi.StringWidth(r.val)-2, 16), m.Theme.ASCII)),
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
	statusHint := kit.PickLang(ru, "Split household costs smoothly each month without extra friction.", "Прозрачное распределение ежемесячных расходов семьи без скрытого напряжения.")
	hintStyle := m.Theme.Footer
	if !livePrev.Valid && livePrev.ErrorText != "" {
		statusHint = livePrev.ErrorText
		hintStyle = m.Theme.Warning
	}
	detailLines = append(detailLines, WrapStyledLines(statusHint, innerW, hintStyle)...)
	if len(detailLines) > 3 {
		detailLines = detailLines[:3]
	}

	chromeH := 5 + 2*fm.PadV + len(detailLines) + 1
	paneH := min(max(height-chromeH-4, 5), 9)
	pane := m.appendModalScrollBody("finance_body", innerW, paneH, m.FinanceModalCursor, buildBody, &lines)
	if len(detailLines) > 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, detailLines...)
	}
	lines = append(lines, m.Theme.RuleLine(innerW))
	if banner := m.renderNoticeBanner(m.FinanceModalNotice, innerW); banner != "" {
		lines = append(lines, banner)
	}
	m.appendModalFooterActions(
		kit.PickLang(ru, "Up/Dn Nav · Left/Right Option · Tab Min", "Вверх/Вниз · Влево/Вправо · Tab Свернуть"),
		[]modalActionBtn{
			{label: kit.PickLang(ru, "[S: Apply]", "[S: Применить]"), style: m.Theme.Positive, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleFinanceModalKey("s"); return cmd }},
			{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleFinanceModalKey("esc"); return cmd }},
		},
		innerW, &lines, &hits,
	)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}
