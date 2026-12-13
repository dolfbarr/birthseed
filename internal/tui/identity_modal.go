package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

const identityModalRowCount = 11

var identityNamePresets = []struct {
	en, ru string
}{
	{"Alex Mercer", "Алекс Мерсер"},
	{"Elena Vance", "Елена Ванс"},
	{"Samir Patel", "Самир Патель"},
	{"Nora Lindqvist", "Нора Линдквист"},
	{"Daniel Novak", "Даниэль Новак"},
	{"Sofia Rossi", "София Росси"},
}

var identityReligionCycle = []struct {
	id, en, ru string
}{
	{"catholic", "Catholic", "Католицизм"},
	{"protestant", "Protestant", "Протестантизм"},
	{"orthodox", "Orthodox", "Православие"},
	{"sunni_islam", "Sunni Islam", "Ислам (суннизм)"},
	{"shia_islam", "Shia Islam", "Ислам (шиизм)"},
	{"hindu", "Hindu", "Индуизм"},
	{"buddhist", "Buddhist", "Буддизм"},
	{"jewish", "Jewish", "Иудаизм"},
	{"sikh", "Sikh", "Сикхизм"},
	{"shinto_folk", "Folk / Shinto", "Синтоизм / народн."},
	{"indigenous_traditional", "Indigenous", "Традиционная"},
}

var identityTransitionCycle = []struct {
	id, en, ru string
}{
	{"social", "Social Presentation", "Соц. адаптация"},
	{"clinical_care", "Clinical Care", "Медпомощь"},
	{"legal_marker", "Legal Marker", "Смена маркера"},
}

var identityGenderCycle = []struct {
	id, en, ru string
}{
	{modern.GenderWoman, "Woman", "Женщина"},
	{modern.GenderMan, "Man", "Мужчина"},
	{modern.GenderNonBinary, "Non-Binary", "Небинарный"},
}

// OpenIdentityModal opens the Identity, Heritage, Beliefs & Host Law modal.
func (m *Model) OpenIdentityModal() {
	m.pauseForModal()
	m.ShowIdentityModal = true
	m.IdentityModalNotice = ""
	m.IdentityModalCursor = clampInt(m.IdentityModalCursor, 0, identityModalRowCount-1)
	if len(identityNamePresets) > 0 {
		m.IdentityModalNameIdx = clampInt(m.IdentityModalNameIdx, 0, len(identityNamePresets)-1)
	}
	if len(identityReligionCycle) > 0 {
		m.IdentityModalRelIdx = clampInt(m.IdentityModalRelIdx, 0, len(identityReligionCycle)-1)
	}
	if len(identityTransitionCycle) > 0 {
		m.IdentityModalTransIdx = clampInt(m.IdentityModalTransIdx, 0, len(identityTransitionCycle)-1)
	}
	if len(identityGenderCycle) > 0 {
		m.IdentityModalGenderIdx = clampInt(m.IdentityModalGenderIdx, 0, len(identityGenderCycle)-1)
	}
}

func (m *Model) identityActionCommand(ov sim.IdentityOverviewDTO, row int) (kernel.CommandEnvelope, bool) {
	switch row {
	case 0:
		raw, _ := sim.MarshalPayload(sim.ChangeBeliefPayload{Mode: "deepen_practice"})
		return kernel.CommandEnvelope{Type: sim.CmdChangeBelief, Payload: raw}, true
	case 1:
		raw, _ := sim.MarshalPayload(sim.ChangeBeliefPayload{Mode: "step_back"})
		return kernel.CommandEnvelope{Type: sim.CmdChangeBelief, Payload: raw}, true
	case 2:
		idx := clampInt(m.IdentityModalRelIdx, 0, len(identityReligionCycle)-1)
		raw, _ := sim.MarshalPayload(sim.ChangeBeliefPayload{Mode: "convert", TargetReligion: identityReligionCycle[idx].id})
		return kernel.CommandEnvelope{Type: sim.CmdChangeBelief, Payload: raw}, true
	case 3:
		raw, _ := sim.MarshalPayload(sim.ChangeBeliefPayload{Mode: "disaffiliate"})
		return kernel.CommandEnvelope{Type: sim.CmdChangeBelief, Payload: raw}, true
	case 4:
		raw, _ := sim.MarshalPayload(struct{}{})
		return kernel.CommandEnvelope{Type: sim.CmdChurchTaxOptOut, Payload: raw}, true
	case 5:
		return kernel.CommandEnvelope{}, false
	case 6:
		idx := clampInt(m.IdentityModalTransIdx, 0, len(identityTransitionCycle)-1)
		genIdx := clampInt(m.IdentityModalGenderIdx, 0, len(identityGenderCycle)-1)
		raw, _ := sim.MarshalPayload(sim.TransitionStepPayload{
			Step:         identityTransitionCycle[idx].id,
			TargetGender: identityGenderCycle[genIdx].id,
		})
		return kernel.CommandEnvelope{Type: sim.CmdTransitionStep, Payload: raw}, true
	case 7:
		raw, _ := sim.MarshalPayload(sim.ToggleDiscreetModePayload{TargetID: ov.HostLaw.DiscreetTargetID})
		return kernel.CommandEnvelope{Type: sim.CmdToggleDiscreetMode, Payload: raw}, true
	case 8:
		raw, _ := sim.MarshalPayload(sim.EnterCivilUnionPayload{TargetID: ov.HostLaw.CivilUnionTargetID})
		return kernel.CommandEnvelope{Type: sim.CmdEnterCivilUnion, Payload: raw}, true
	case 9:
		nIdx := clampInt(m.IdentityModalNameIdx, 0, len(identityNamePresets)-1)
		preset := identityNamePresets[nIdx]
		raw, _ := sim.MarshalPayload(sim.ChangeNamePayload{FullNameEN: preset.en, FullNameRU: preset.ru})
		return kernel.CommandEnvelope{Type: sim.CmdChangeName, Payload: raw}, true
	case 10:
		nextPolicy := "historical"
		if ov.PronounPolicy == "historical" {
			nextPolicy = "current"
		}
		raw, _ := sim.MarshalPayload(sim.SetPronounPolicyPayload{Policy: nextPolicy})
		return kernel.CommandEnvelope{Type: sim.CmdSetPronounPolicy, Payload: raw}, true
	default:
		return kernel.CommandEnvelope{}, false
	}
}

func (m *Model) handleIdentityModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	m.IdentityModalCursor = clampInt(m.IdentityModalCursor, 0, identityModalRowCount-1)

	switch key {
	case "esc", "q":
		m.ShowIdentityModal = false
		m.IdentityModalNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "up", "k":
		m.IdentityModalCursor = (m.IdentityModalCursor - 1 + identityModalRowCount) % identityModalRowCount
		m.IdentityModalNotice = ""
		return m, nil
	case "down", "j":
		m.IdentityModalCursor = (m.IdentityModalCursor + 1) % identityModalRowCount
		m.IdentityModalNotice = ""
		return m, nil
	case "left", "h":
		switch m.IdentityModalCursor {
		case 2:
			m.IdentityModalRelIdx = (m.IdentityModalRelIdx - 1 + len(identityReligionCycle)) % len(identityReligionCycle)
			m.IdentityModalNotice = ""
		case 5:
			m.IdentityModalGenderIdx = (m.IdentityModalGenderIdx - 1 + len(identityGenderCycle)) % len(identityGenderCycle)
			m.IdentityModalNotice = ""
		case 6:
			m.IdentityModalTransIdx = (m.IdentityModalTransIdx - 1 + len(identityTransitionCycle)) % len(identityTransitionCycle)
			m.IdentityModalNotice = ""
		case 9:
			m.IdentityModalNameIdx = (m.IdentityModalNameIdx - 1 + len(identityNamePresets)) % len(identityNamePresets)
			m.IdentityModalNotice = ""
		case 10:
			curPolicy := m.PronounPolicy
			if m.Engine != nil && m.activeActorExists() {
				curPolicy = m.Engine.QueryIdentityOverview(m.Lang).PronounPolicy
			}
			nextPolicy := "historical"
			if curPolicy == "historical" {
				nextPolicy = "current"
			}
			m.applyPronounPolicyToActor(nextPolicy)
			m.IdentityModalNotice = ""
		}
		return m, nil
	case "right", "l":
		switch m.IdentityModalCursor {
		case 2:
			m.IdentityModalRelIdx = (m.IdentityModalRelIdx + 1) % len(identityReligionCycle)
			m.IdentityModalNotice = ""
		case 5:
			m.IdentityModalGenderIdx = (m.IdentityModalGenderIdx + 1) % len(identityGenderCycle)
			m.IdentityModalNotice = ""
		case 6:
			m.IdentityModalTransIdx = (m.IdentityModalTransIdx + 1) % len(identityTransitionCycle)
			m.IdentityModalNotice = ""
		case 9:
			m.IdentityModalNameIdx = (m.IdentityModalNameIdx + 1) % len(identityNamePresets)
			m.IdentityModalNotice = ""
		case 10:
			curPolicy := m.PronounPolicy
			if m.Engine != nil && m.activeActorExists() {
				curPolicy = m.Engine.QueryIdentityOverview(m.Lang).PronounPolicy
			}
			nextPolicy := "historical"
			if curPolicy == "historical" {
				nextPolicy = "current"
			}
			m.applyPronounPolicyToActor(nextPolicy)
			m.IdentityModalNotice = ""
		}
		return m, nil
	case "enter", " ", "space":
		if m.IdentityModalCursor == 5 {
			m.IdentityModalGenderIdx = (m.IdentityModalGenderIdx + 1) % len(identityGenderCycle)
			m.IdentityModalNotice = ""
			return m, nil
		}
		if m.Engine == nil {
			return m, nil
		}
		ov := m.Engine.QueryIdentityOverview(m.Lang)
		env, ok := m.identityActionCommand(ov, m.IdentityModalCursor)
		if !ok {
			return m, nil
		}
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			if prev.ErrorText != "" {
				m.IdentityModalNotice = prev.ErrorText
			} else {
				m.IdentityModalNotice = pickLang(ru, "This action is currently unavailable under current constraints.", "Это действие сейчас недоступно по текущим условиям.")
			}
			return m, nil
		}
		m.ShowIdentityModal = false
		m.IdentityModalNotice = ""
		return m, m.queuePreview(env)
	}
	return m, nil
}

// RenderIdentityModal renders Identity, Heritage, Beliefs, Church Tax & Host Law inside a single scrollable rounded box.
func (m *Model) RenderIdentityModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	ov := sim.IdentityOverviewDTO{}
	if m.Engine != nil {
		ov = m.Engine.QueryIdentityOverview(m.Lang)
	}

	compact := height <= 25 || width < 96
	boxW := minInt(width-4, 96)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	minBtn := m.tr("ui.dock.minimize_btn")
	title := m.tr("ui.identity.title")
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
	subTxt := fmt.Sprintf("%s · %s · %s", ov.BioSexLabel, ov.GenderLabel, ov.OrientationLabel)
	lines = append(lines, ClampLine(m.Theme.Muted.Render(TruncateTail(subTxt, innerW, m.Theme.ASCII)), innerW))
	lines = append(lines, m.Theme.RuleLine(innerW))

	relIdx := clampInt(m.IdentityModalRelIdx, 0, len(identityReligionCycle)-1)
	trIdx := clampInt(m.IdentityModalTransIdx, 0, len(identityTransitionCycle)-1)
	genIdx := clampInt(m.IdentityModalGenderIdx, 0, len(identityGenderCycle)-1)
	nameIdx := clampInt(m.IdentityModalNameIdx, 0, len(identityNamePresets)-1)
	relOpt := identityReligionCycle[relIdx]
	trOpt := identityTransitionCycle[trIdx]
	genOpt := identityGenderCycle[genIdx]
	nameOpt := identityNamePresets[nameIdx]
	policyID := m.PronounPolicy
	if ov.PronounPolicy != "" {
		policyID = ov.PronounPolicy
	}
	policyEN, policyRU := "Current Identity", "Текущая идентичность"
	if policyID == "historical" {
		policyEN, policyRU = "Historical Per-Tick", "По эпохам (истор.)"
	}

	rows := []struct {
		en, ru  string
		avail   bool
		badgeEN string
		badgeRU string
	}{
		{"Deepen Practice (2 Load)", "Углубить практику (2 нагр.)", ov.CanChangeBelief && ov.ReligionID != "unaffiliated" && ov.ReligiosityID != "devout", "+1 Step", "+1 ступ."},
		{"Step Back Observance (2 Load)", "Снизить строгость (2 нагр.)", ov.CanChangeBelief && ov.ReligiosityID != "secular", "-1 Step", "-1 ступ."},
		{fmt.Sprintf("Convert -> < %s > (2 Load)", relOpt.en), fmt.Sprintf("Перейти -> < %s > (2 нагр.)", relOpt.ru), ov.CanChangeBelief && ov.ReligionID != relOpt.id, "Left/Right", "Влево/Вправо"},
		{"Step Back to Secular (Unaffiliated)", "Перейти к светскому / вне конфессий", ov.CanChangeBelief && (ov.ReligionID != "unaffiliated" || ov.ReligiosityID != "secular"), "2 Load", "2 нагр."},
		{"Opt Out of Church Tax (0% Future)", "Отказаться от церковного налога (0%)", ov.CanChurchTaxOptOut, "Tax Exit", "Отказ 0%"},
		{fmt.Sprintf("Target Identity -> < %s >", genOpt.en), fmt.Sprintf("Целевой пол -> < %s >", genOpt.ru), ov.AgeYears >= 16, genOpt.en, genOpt.ru},
		{fmt.Sprintf("Transition -> < %s >", trOpt.en), fmt.Sprintf("Транзиция -> < %s >", trOpt.ru), ov.AgeYears >= 16, ov.TransitionLabel, ov.TransitionLabel},
		{"Toggle Discreet Mode (Partner)", "Приватный режим пары", ov.HostLaw.CanDiscreetToggle, pickLang(false, "Toggle", ""), pickLang(true, "", "Перекл.")},
		{"Register Civil Union", "Оформить гражданский союз", ov.HostLaw.CanCivilUnion, ov.HostLaw.CivilUnionTargetName, ov.HostLaw.CivilUnionTargetName},
		{fmt.Sprintf("Change Legal Name -> < %s >", nameOpt.en), fmt.Sprintf("Сменить имя -> < %s >", nameOpt.ru), ov.AgeYears >= 18, "Left/Right", "Влево/Вправо"},
		{fmt.Sprintf("Chronicle Pronouns -> < %s >", policyEN), fmt.Sprintf("Местоимения хроники -> < %s >", policyRU), true, "Left/Right", "Влево/Вправо"},
	}

	buildBody := func(w int) ([]string, []PaneHit, []int) {
		var bl []string
		var ph []PaneHit
		rowLines := make([]int, len(rows))

		appendKV := func(kEN, kRU, val string, st lipgloss.Style) {
			if strings.TrimSpace(val) == "" {
				return
			}
			bl = append(bl, RenderWrappedKV(pickLang(ru, kEN, kRU), val, w, m.Theme.Label, st)...)
		}

		appendKV("Heritage", "Наследие", ov.HeritageFull, m.Theme.Value)
		appendKV("Belief", "Убеждения", ov.BeliefSummary, m.Theme.Value)
		if ov.UpbringingReligionLabel != "" {
			appendKV("Upbringing", "Воспитание", ov.UpbringingReligionLabel, m.Theme.Muted)
		}
		if ov.CongregationActive && ov.CongregationSummary != "" {
			appendKV("Community", "Община", ov.CongregationSummary, m.Theme.Positive)
		}
		if ov.ChurchTaxNotice != "" {
			taxSt := m.Theme.Warning
			if !ov.ChurchTaxActive {
				taxSt = m.Theme.Muted
			}
			appendKV("Church Tax", "Церк. налог", ov.ChurchTaxNotice, taxSt)
		}

		hostSummary := fmt.Sprintf("[%s] %s · %s · %s", ov.HostLaw.CountryISO3, ov.HostLaw.UnionTierLabel, ov.HostLaw.ParentingTierLabel, ov.HostLaw.SurrogacyLabel)
		appendKV("Host Law", "Закон страны", hostSummary, m.Theme.Badge)
		genderLaw := fmt.Sprintf("%s · %s · %s", ov.HostLaw.LGRLabel, ov.HostLaw.MedLabel, ov.HostLaw.ForeignRecLabel)
		appendKV("Legal / Med", "Докум. / Мед.", genderLaw, m.Theme.Muted)
		bl = append(bl, m.Theme.RuleLine(w))

		for i, r := range rows {
			rowLines[i] = len(bl)
			active := m.IdentityModalCursor == i
			prefix := "  "
			nameSt := m.Theme.Value
			if !r.avail {
				nameSt = m.Theme.Muted
			}
			if active {
				prefix = "> "
				nameSt = m.Theme.Selected
			}
			lbl := pickLang(ru, r.en, r.ru)
			badge := pickLang(ru, r.badgeEN, r.badgeRU)
			if i == 7 && r.avail {
				if ov.HostLaw.DiscreetActive {
					badge = pickLang(ru, "Discreet ON", "Приватно ВКЛ")
				} else {
					badge = pickLang(ru, "Open", "Открыто")
				}
			}
			badgeTxt := TruncateTail(badge, maxInt(minInt(w/3, 18), 8), m.Theme.ASCII)
			leftW := maxInt(w-ansi.StringWidth(prefix)-ansi.StringWidth(badgeTxt)-2, 16)
			lblTxt := TruncateTail(lbl, leftW, m.Theme.ASCII)
			line := ClampLine(joinLeftRightOpt(nameSt.Render(prefix+lblTxt), m.Theme.Muted.Render(badgeTxt), w, m.Theme.ASCII), w)
			idxCopy := i
			ph = append(ph, PaneHit{
				LineIdx: len(bl), X1: 0, X2: maxInt(w-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.IdentityModalCursor = idxCopy
					_, cmd := mod.handleIdentityModalKey("enter")
					return cmd
				},
			})
			bl = append(bl, line)
		}
		return bl, ph, rowLines
	}

	chromeH := len(lines) + 2 + 2*padV + 2
	paneH := minInt(maxInt(height-chromeH-4, 6), 19)
	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}

	reqOff := m.paneOffset("identity_body")
	if m.IdentityModalCursor < len(rowLines) {
		rl := rowLines[m.IdentityModalCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl >= reqOff+paneH {
			reqOff = maxInt(rl+1-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "identity_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("identity_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.IdentityModalNotice != "" {
		lines = append(lines, WrapStyledLines(m.IdentityModalNotice, innerW, m.Theme.Warning)...)
	} else {
		applyBtn := pickLang(ru, "[Enter: Select]", "[Enter: Выбрать]")
		closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		rightBtns := applyBtn + " " + closeBtn
		footRelY := len(lines)
		footTxt := TruncateTail(pickLang(ru, "Up/Down Row · Left/Right Cycle · Tab Min", "Вверх/Вниз · Влево/Вправо · Tab Свернуть"), maxInt(innerW-ansi.StringWidth(rightBtns)-2, 12), m.Theme.ASCII)
		lines = append(lines, joinLeftRightOpt(m.Theme.Footer.Render(footTxt), m.Theme.Positive.Render(applyBtn)+" "+m.Theme.Muted.Render(closeBtn), innerW, m.Theme.ASCII))
		rw := ansi.StringWidth(rightBtns)
		aw := ansi.StringWidth(applyBtn)
		cw := ansi.StringWidth(closeBtn)
		rightX := maxInt(innerW-rw, 0)
		hits = append(hits,
			hitSpec{
				relX: rightX, relY: footRelY, w: aw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleIdentityModalKey("enter"); return cmd },
			},
			hitSpec{
				relX: rightX + aw + 1, relY: footRelY, w: cw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleIdentityModalKey("esc"); return cmd },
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
	m.registerPaneRect("identity_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}
