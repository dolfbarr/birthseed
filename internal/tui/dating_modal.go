package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

const datingModalRowCount = 12

// OpenDatingModal opens the Online Dating Profile & Filters modal synced with the actor's persisted config.
func (m *Model) OpenDatingModal() {
	m.pauseForModal()
	m.openModal("dating")
	m.DatingModalNotice = ""
	m.DatingModalCursor = 0
	if m.client() == nil {
		return
	}
	hud := m.client().QueryHUD(m.Lang, m.ActiveTimelineID)
	soc := m.client().QuerySocial(m.Lang)
	dv := soc.DatingProfile

	m.DatingEditPlatform = dv.PlatformStyle
	if m.DatingEditPlatform == "" {
		m.DatingEditPlatform = sim.DatingPlatformSerious
	}
	m.DatingEditIntent = dv.Intent
	if m.DatingEditIntent == "" {
		m.DatingEditIntent = sim.DatingIntentLongTerm
	}
	m.DatingEditMinAge = dv.MinAge
	if m.DatingEditMinAge < 18 {
		m.DatingEditMinAge = maxInt(18, hud.AgeYears-5)
	}
	m.DatingEditMaxAge = dv.MaxAge
	if m.DatingEditMaxAge < m.DatingEditMinAge {
		m.DatingEditMaxAge = maxInt(m.DatingEditMinAge+4, hud.AgeYears+6)
	}
	m.DatingEditRadius = dv.SearchRadius
	if m.DatingEditRadius == "" {
		m.DatingEditRadius = sim.DatingRadiusLocal
	}
	m.DatingEditBio = dv.BioPresentation
	if m.DatingEditBio == "" {
		m.DatingEditBio = sim.DatingBioAuthentic
	}
	m.DatingFilterHobby = dv.FilterSharedHobby
	m.DatingFilterEdu = dv.FilterEducation
	m.DatingFilterFamily = dv.FilterFamilyPlans
}

func cycleDatingPlatform(cur string, dir int) string {
	opts := []string{sim.DatingPlatformSerious, sim.DatingPlatformCasual, sim.DatingPlatformMatchmaker}
	return cycleStringOption(opts, cur, dir)
}

func cycleDatingIntent(cur string, dir int) string {
	opts := []string{sim.DatingIntentCasual, sim.DatingIntentLongTerm, sim.DatingIntentMarriage}
	return cycleStringOption(opts, cur, dir)
}

func cycleDatingRadius(cur string, dir int) string {
	opts := []string{sim.DatingRadiusLocal, sim.DatingRadiusCrossBorder}
	return cycleStringOption(opts, cur, dir)
}

func cycleDatingBio(cur string, dir int) string {
	opts := []string{sim.DatingBioAuthentic, sim.DatingBioPolished, sim.DatingBioExaggerated}
	return cycleStringOption(opts, cur, dir)
}

func cycleStringOption(opts []string, cur string, dir int) string {
	if len(opts) == 0 {
		return cur
	}
	idx := 0
	for i, o := range opts {
		if o == cur {
			idx = i
			break
		}
	}
	next := (idx + dir) % len(opts)
	if next < 0 {
		next += len(opts)
	}
	return opts[next]
}

func (m *Model) dispatchDatingProfileCmd(payload sim.ManageDatingProfilePayload) (tea.Model, tea.Cmd) {
	raw, _ := sim.MarshalPayload(payload)
	env := kernel.CommandEnvelope{Type: sim.CmdManageDatingProfile, Payload: raw}
	m.popModal("dating")
	m.DatingModalNotice = ""
	return m, m.queuePreview(env)
}

func (m *Model) handleDatingModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	soc := m.client().QuerySocial(m.Lang)
	dv := soc.DatingProfile

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.popModal("dating")
		m.DatingModalNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "up":
		if m.DatingModalCursor > 0 {
			m.DatingModalCursor--
			m.DatingModalNotice = ""
		}
		return m, nil
	case "down":
		if m.DatingModalCursor+1 < datingModalRowCount {
			m.DatingModalCursor++
			m.DatingModalNotice = ""
		}
		return m, nil
	case "pgup":
		m.DatingModalCursor = maxInt(m.DatingModalCursor-5, 0)
		m.DatingModalNotice = ""
		return m, nil
	case "pgdown":
		m.DatingModalCursor = minInt(m.DatingModalCursor+5, datingModalRowCount-1)
		m.DatingModalNotice = ""
		return m, nil
	case "home":
		m.DatingModalCursor = 0
		m.DatingModalNotice = ""
		return m, nil
	case "end":
		m.DatingModalCursor = datingModalRowCount - 1
		m.DatingModalNotice = ""
		return m, nil
	case "s":
		return m.commitDatingConfig(dv, ru)
	case "b":
		return m.toggleDatingBoost(dv, ru)
	case "left", "right":
		dir := 1
		if key == "left" {
			dir = -1
		}
		m.DatingModalNotice = ""
		switch m.DatingModalCursor {
		case 0:
			return m.toggleDatingActive(dv, ru)
		case 1:
			m.DatingEditPlatform = cycleDatingPlatform(m.DatingEditPlatform, dir)
		case 2:
			m.DatingEditIntent = cycleDatingIntent(m.DatingEditIntent, dir)
		case 3:
			m.DatingEditMinAge = clampInt(m.DatingEditMinAge+dir, 18, maxInt(m.DatingEditMaxAge, 18))
		case 4:
			m.DatingEditMaxAge = clampInt(m.DatingEditMaxAge+dir, maxInt(m.DatingEditMinAge, 18), 99)
		case 5:
			m.DatingEditRadius = cycleDatingRadius(m.DatingEditRadius, dir)
		case 6:
			m.DatingEditBio = cycleDatingBio(m.DatingEditBio, dir)
		case 7:
			m.DatingFilterHobby = !m.DatingFilterHobby
		case 8:
			m.DatingFilterEdu = !m.DatingFilterEdu
		case 9:
			m.DatingFilterFamily = !m.DatingFilterFamily
		case 10:
			return m.toggleDatingBoost(dv, ru)
		}
		return m, nil
	case "enter", "space":
		switch m.DatingModalCursor {
		case 0:
			return m.toggleDatingActive(dv, ru)
		case 1:
			m.DatingEditPlatform = cycleDatingPlatform(m.DatingEditPlatform, 1)
		case 2:
			m.DatingEditIntent = cycleDatingIntent(m.DatingEditIntent, 1)
		case 3:
			next := m.DatingEditMinAge + 1
			if next > m.DatingEditMaxAge {
				next = 18
			}
			m.DatingEditMinAge = next
		case 4:
			next := m.DatingEditMaxAge + 1
			if next > 99 {
				next = m.DatingEditMinAge
			}
			m.DatingEditMaxAge = next
		case 5:
			m.DatingEditRadius = cycleDatingRadius(m.DatingEditRadius, 1)
		case 6:
			m.DatingEditBio = cycleDatingBio(m.DatingEditBio, 1)
		case 7:
			m.DatingFilterHobby = !m.DatingFilterHobby
		case 8:
			m.DatingFilterEdu = !m.DatingFilterEdu
		case 9:
			m.DatingFilterFamily = !m.DatingFilterFamily
		case 10:
			return m.toggleDatingBoost(dv, ru)
		case 11:
			return m.commitDatingConfig(dv, ru)
		}
		return m, nil
	default:
		return m, nil
	}
}

func (m *Model) toggleDatingActive(dv sim.DatingProfileView, ru bool) (tea.Model, tea.Cmd) {
	if !dv.Active && !dv.Eligible {
		if dv.BlockReason != "" {
			m.DatingModalNotice = dv.BlockReason
		} else {
			m.DatingModalNotice = pickLang(ru, "Online dating is currently unavailable.", "Знакомства сейчас недоступны.")
		}
		return m, nil
	}
	return m.dispatchDatingProfileCmd(sim.ManageDatingProfilePayload{Action: "toggle"})
}

func (m *Model) toggleDatingBoost(dv sim.DatingProfileView, ru bool) (tea.Model, tea.Cmd) {
	if !dv.Active {
		m.DatingModalNotice = pickLang(ru, "Activate or apply your dating profile before toggling Boost.", "Сначала включите или сохраните анкету перед подключением буста.")
		return m, nil
	}
	return m.dispatchDatingProfileCmd(sim.ManageDatingProfilePayload{Action: "toggle_boost"})
}

func (m *Model) commitDatingConfig(dv sim.DatingProfileView, ru bool) (tea.Model, tea.Cmd) {
	if !dv.Eligible && !dv.Active {
		if dv.BlockReason != "" {
			m.DatingModalNotice = dv.BlockReason
		} else {
			m.DatingModalNotice = pickLang(ru, "Online dating is currently unavailable.", "Знакомства сейчас недоступны.")
		}
		return m, nil
	}
	hobby := m.DatingFilterHobby
	edu := m.DatingFilterEdu
	fam := m.DatingFilterFamily
	return m.dispatchDatingProfileCmd(sim.ManageDatingProfilePayload{
		Action:            "configure",
		PlatformStyle:     m.DatingEditPlatform,
		Intent:            m.DatingEditIntent,
		MinAge:            m.DatingEditMinAge,
		MaxAge:            m.DatingEditMaxAge,
		SearchRadius:      m.DatingEditRadius,
		BioPresentation:   m.DatingEditBio,
		FilterSharedHobby: &hobby,
		FilterEducation:   &edu,
		FilterFamilyPlans: &fam,
	})
}

// RenderDatingModal renders the Online Dating Profile, Filters & Boost configuration overlay.
func (m *Model) RenderDatingModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 96
	soc := m.client().QuerySocial(m.Lang)
	dv := soc.DatingProfile
	if m.DatingEditPlatform == "" {
		m.DatingEditPlatform = dv.PlatformStyle
		if m.DatingEditPlatform == "" {
			m.DatingEditPlatform = sim.DatingPlatformSerious
		}
	}
	if m.DatingEditIntent == "" {
		m.DatingEditIntent = dv.Intent
		if m.DatingEditIntent == "" {
			m.DatingEditIntent = sim.DatingIntentLongTerm
		}
	}
	if m.DatingEditRadius == "" {
		m.DatingEditRadius = dv.SearchRadius
		if m.DatingEditRadius == "" {
			m.DatingEditRadius = sim.DatingRadiusLocal
		}
	}
	if m.DatingEditBio == "" {
		m.DatingEditBio = dv.BioPresentation
		if m.DatingEditBio == "" {
			m.DatingEditBio = sim.DatingBioAuthentic
		}
	}
	if m.DatingEditMinAge < 18 {
		m.DatingEditMinAge = maxInt(18, dv.MinAge)
	}
	if m.DatingEditMaxAge < m.DatingEditMinAge {
		m.DatingEditMaxAge = maxInt(m.DatingEditMinAge+4, dv.MaxAge)
	}
	m.DatingModalCursor = clampInt(m.DatingModalCursor, 0, datingModalRowCount-1)

	boxW := minInt(width-4, 88)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 78)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 38)

	minBtn := m.tr("ui.dock.minimize_btn")
	title := m.tr("ui.dating.title")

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
		cb: func(mod *Model) tea.Cmd {
			mod.MinimizeActiveModal()
			return nil
		},
	})

	statusTxt := pickLang(ru, "Inactive", "Выключена")
	statusSt := m.Theme.Muted
	if dv.Active {
		statusTxt = fmt.Sprintf(pickLang(ru, "Active · %d BW/mo", "Активна · %d BW/мес."), maxInt(dv.BandwidthCost, sim.DatingProfileBWCost))
		statusSt = m.Theme.Positive
	} else if dv.PausedForExclusive {
		statusTxt = pickLang(ru, "Paused (Exclusive)", "Пауза (в паре)")
		statusSt = m.Theme.Warning
	}
	queueTxt := fmt.Sprintf("%s: %d/%d", pickLang(ru, "Queue", "Очередь"), dv.ActiveMatchCount, maxInt(dv.MaxMatchCount, sim.MaxDatingQueue))
	if dv.BoostFeeText != "" {
		queueTxt += fmt.Sprintf(" · %s: %s", pickLang(ru, "Boost", "Буст"), dv.BoostFeeText)
	}
	lines = append(lines,
		joinLeftRightOpt(
			statusSt.Render(TruncateTail(statusTxt, maxInt(innerW-ansi.StringWidth(queueTxt)-2, 16), m.Theme.ASCII)),
			m.Theme.Muted.Render(queueTxt),
			innerW,
			m.Theme.ASCII,
		),
		m.Theme.RuleLine(innerW),
	)

	boolMark := func(v bool) string {
		if v {
			return pickLang(ru, "[x] Yes", "[x] Да")
		}
		return pickLang(ru, "[ ] No", "[ ] Нет")
	}

	type datingRow struct {
		idx   int
		label string
		val   string
		st    lipgloss.Style
	}
	activeVal := pickLang(ru, "OFF", "ВЫКЛ")
	activeSt := m.Theme.Muted
	if dv.Active {
		activeVal = fmt.Sprintf("%s (-%d BW)", pickLang(ru, "ON", "ВКЛ"), maxInt(dv.BandwidthCost, sim.DatingProfileBWCost))
		activeSt = m.Theme.Positive
	}
	boostVal := pickLang(ru, "OFF", "ВЫКЛ")
	boostSt := m.Theme.Muted
	if dv.BoostActive {
		boostVal = pickLang(ru, "ON", "ВКЛ")
		boostSt = m.Theme.Positive
	}
	if dv.BoostFeeText != "" {
		boostVal += " (" + dv.BoostFeeText + pickLang(ru, "/mo", "/мес.") + ")"
	}

	rows := []datingRow{
		{0, m.tr("ui.dating.active"), activeVal, activeSt},
		{1, pickLang(ru, "Platform Style", "Формат площадки"), m.tr("modern.dating.platform." + m.DatingEditPlatform), m.Theme.Badge},
		{2, pickLang(ru, "Relationship Intent", "Цель знакомства"), m.tr("modern.dating.intent." + m.DatingEditIntent), m.Theme.Badge},
		{3, pickLang(ru, "Min Target Age", "Мин. возраст"), fmt.Sprintf("<- %d ->", m.DatingEditMinAge), m.Theme.Value},
		{4, pickLang(ru, "Max Target Age", "Макс. возраст"), fmt.Sprintf("<- %d ->", m.DatingEditMaxAge), m.Theme.Value},
		{5, pickLang(ru, "Search Radius", "Радиус поиска"), m.tr("modern.dating.radius." + m.DatingEditRadius), m.Theme.Value},
		{6, pickLang(ru, "Bio Presentation", "Подача анкеты"), m.tr("modern.dating.bio." + m.DatingEditBio), m.Theme.Value},
		{7, pickLang(ru, "Filter: Shared Hobby", "Фильтр: общее хобби"), boolMark(m.DatingFilterHobby), m.Theme.Value},
		{8, pickLang(ru, "Filter: Education Match", "Фильтр: образование"), boolMark(m.DatingFilterEdu), m.Theme.Value},
		{9, pickLang(ru, "Filter: Family Plans", "Фильтр: взгляды на семью"), boolMark(m.DatingFilterFamily), m.Theme.Value},
		{10, m.tr("ui.dating.boost"), boostVal, boostSt},
		{11, pickLang(ru, "Apply & Save Profile", "Применить и сохранить анкету"), pickLang(ru, "[Enter: Save]", "[Enter: Сохранить]"), m.Theme.Positive},
	}

	buildBody := func(w int) ([]string, []PaneHit, []int) {
		var b []string
		var pHits []PaneHit
		rowLines := make([]int, len(rows))
		for _, r := range rows {
			rowLines[r.idx] = len(b)
			prefix := "  "
			if r.idx == m.DatingModalCursor {
				prefix = "> "
			}
			left := TruncateTail(prefix+r.label, maxInt(w-ansi.StringWidth(r.val)-2, 14), m.Theme.ASCII)
			line := ClampLine(joinLeftRightOpt(left, r.val, w, m.Theme.ASCII), w)
			st := r.st
			if r.idx == m.DatingModalCursor {
				st = m.Theme.Selected
			}
			y := len(b)
			b = append(b, st.Render(line))
			idxCopy := r.idx
			pHits = append(pHits, PaneHit{
				LineIdx: y, X1: 0, X2: w - 1,
				Target: func(mod *Model) tea.Cmd {
					mod.DatingModalCursor = idxCopy
					_, cmd := mod.handleDatingModalKey("enter")
					return cmd
				},
			})
		}
		return b, pHits, rowLines
	}

	hintTxt := pickLang(ru,
		"Authentic bio builds steady trust; Exaggerated bio boosts matches (+25%) but carries a First-Date Backfire Trust penalty.",
		"Честная анкета строит стабильное доверие; приукрашенная даёт +25% откликов, но грозит штрафом при встрече.")
	if m.DatingEditBio == sim.DatingBioExaggerated {
		hintTxt = pickLang(ru,
			"Warning: Exaggerated bio speeds initial replies (+25%) but inflicts a steep Trust penalty on first date.",
			"Внимание: приукрашенная анкета ускоряет отклики (+25%), но бьёт по доверию на первом свидании.")
	} else if !dv.Eligible && dv.BlockReason != "" {
		hintTxt = dv.BlockReason
	}
	hintLines := WrapStyledLines(hintTxt, innerW, m.Theme.Muted)
	if !dv.Eligible && dv.BlockReason != "" || m.DatingEditBio == sim.DatingBioExaggerated {
		hintLines = WrapStyledLines(hintTxt, innerW, m.Theme.Warning)
	}
	if compact && len(hintLines) > 2 {
		hintLines = hintLines[:2]
	}

	chromeH := 5 + 2*padV + len(hintLines)
	if len(hintLines) > 0 {
		chromeH++
	}
	paneH := maxInt(height-chromeH-4, 5)
	if paneH > 14 {
		paneH = 14
	}

	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}
	reqOff := m.paneOffset("dating_body")
	if m.DatingModalCursor >= 0 && m.DatingModalCursor < len(rowLines) {
		rl := rowLines[m.DatingModalCursor]
		reqOff = m.ensureCursorVisible("dating_body", m.DatingModalCursor, rl, rl+1, paneH)
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "dating_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("dating_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	if len(hintLines) > 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, hintLines...)
	}
	lines = append(lines, m.Theme.RuleLine(innerW))
	if banner := m.renderNoticeBanner(m.DatingModalNotice, innerW); banner != "" {
		lines = append(lines, banner)
	}
	saveBtn := pickLang(ru, "[S: Save]", "[S: Сохранить]")
	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	rightBtns := saveBtn + " " + closeBtn
	footRelY := len(lines)
	footTxt := TruncateTail(pickLang(ru, "Up/Dn Nav · Left/Right Option · B Boost · Tab Min", "Вверх/Вниз · Влево/Вправо · B Буст · Tab Свернуть"), maxInt(innerW-ansi.StringWidth(rightBtns)-2, 14), m.Theme.ASCII)
	lines = append(lines, m.Theme.JoinLeftRight(m.Theme.Footer.Render(footTxt), m.Theme.Positive.Render(saveBtn)+" "+m.Theme.Muted.Render(closeBtn), innerW))
	rw := ansi.StringWidth(rightBtns)
	sw := ansi.StringWidth(saveBtn)
	cw := ansi.StringWidth(closeBtn)
	rightX := maxInt(innerW-rw, 0)
	hits = append(hits,
		hitSpec{
			relX: rightX, relY: footRelY, w: sw,
			cb: func(mod *Model) tea.Cmd {
				_, cmd := mod.handleDatingModalKey("s")
				return cmd
			},
		},
		hitSpec{
			relX: rightX + sw + 1, relY: footRelY, w: cw,
			cb: func(mod *Model) tea.Cmd {
				_, cmd := mod.handleDatingModalKey("esc")
				return cmd
			},
		},
	)

	modal := m.Theme.RenderModalSurface(boxW, padV, padX, false, strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV

	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("dating_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}
