package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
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
	{sim.GenderWoman, "Woman", "Женщина"},
	{sim.GenderMan, "Man", "Мужчина"},
	{sim.GenderNonBinary, "Non-Binary", "Небинарный"},
}

// OpenIdentityModal opens the Identity, Heritage, Beliefs & Host Law modal.
func (m *Model) OpenIdentityModal() {
	m.pauseForModal()
	m.openModal("identity")
	m.IdentityModalNotice = ""
	m.IdentityModalCursor = kit.ClampInt(m.IdentityModalCursor, 0, identityModalRowCount-1)
	if len(identityNamePresets) > 0 {
		m.IdentityModalNameIdx = kit.ClampInt(m.IdentityModalNameIdx, 0, len(identityNamePresets)-1)
	}
	if len(identityReligionCycle) > 0 {
		m.IdentityModalRelIdx = kit.ClampInt(m.IdentityModalRelIdx, 0, len(identityReligionCycle)-1)
	}
	if len(identityTransitionCycle) > 0 {
		m.IdentityModalTransIdx = kit.ClampInt(m.IdentityModalTransIdx, 0, len(identityTransitionCycle)-1)
	}
	if len(identityGenderCycle) > 0 {
		m.IdentityModalGenderIdx = kit.ClampInt(m.IdentityModalGenderIdx, 0, len(identityGenderCycle)-1)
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
		idx := kit.ClampInt(m.IdentityModalRelIdx, 0, len(identityReligionCycle)-1)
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
		idx := kit.ClampInt(m.IdentityModalTransIdx, 0, len(identityTransitionCycle)-1)
		genIdx := kit.ClampInt(m.IdentityModalGenderIdx, 0, len(identityGenderCycle)-1)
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
		nIdx := kit.ClampInt(m.IdentityModalNameIdx, 0, len(identityNamePresets)-1)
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
	m.IdentityModalCursor = kit.ClampInt(m.IdentityModalCursor, 0, identityModalRowCount-1)

	switch key {
	case "esc":
		return m, m.closeModal("identity")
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
			if m.client() != nil && m.activeActorExists() {
				curPolicy = m.client().QueryIdentityOverview(m.Lang).PronounPolicy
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
			if m.client() != nil && m.activeActorExists() {
				curPolicy = m.client().QueryIdentityOverview(m.Lang).PronounPolicy
			}
			nextPolicy := "historical"
			if curPolicy == "historical" {
				nextPolicy = "current"
			}
			m.applyPronounPolicyToActor(nextPolicy)
			m.IdentityModalNotice = ""
		}
		return m, nil
	case "enter":
		if m.IdentityModalCursor == 5 {
			m.IdentityModalGenderIdx = (m.IdentityModalGenderIdx + 1) % len(identityGenderCycle)
			m.IdentityModalNotice = ""
			return m, nil
		}
		if m.client() == nil {
			return m, nil
		}
		ov := m.client().QueryIdentityOverview(m.Lang)
		env, ok := m.identityActionCommand(ov, m.IdentityModalCursor)
		if !ok {
			return m, nil
		}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			if prev.ErrorText != "" {
				m.IdentityModalNotice = prev.ErrorText
			} else {
				m.IdentityModalNotice = kit.PickLang(ru, "This action is currently unavailable under current constraints.", "Это действие сейчас недоступно по текущим условиям.")
			}
			return m, nil
		}
		m.popModal("identity")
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
	if m.client() != nil {
		ov = m.client().QueryIdentityOverview(m.Lang)
	}

	fm := kit.ComputeModalFrame(width, height, 96, 76)
	innerW := fm.InnerW

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeader(m.tr("ui.identity.title"), true, innerW, &lines, &hits)
	subTxt := fmt.Sprintf("%s · %s · %s", ov.BioSexLabel, ov.GenderLabel, ov.OrientationLabel)
	lines = append(lines, ClampLine(m.Theme.Muted.Render(TruncateTail(subTxt, innerW, m.Theme.ASCII)), innerW))
	lines = append(lines, m.Theme.RuleLine(innerW))

	relIdx := kit.ClampInt(m.IdentityModalRelIdx, 0, len(identityReligionCycle)-1)
	trIdx := kit.ClampInt(m.IdentityModalTransIdx, 0, len(identityTransitionCycle)-1)
	genIdx := kit.ClampInt(m.IdentityModalGenderIdx, 0, len(identityGenderCycle)-1)
	nameIdx := kit.ClampInt(m.IdentityModalNameIdx, 0, len(identityNamePresets)-1)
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
		{"Toggle Discreet Mode (Partner)", "Приватный режим пары", ov.HostLaw.CanDiscreetToggle, kit.PickLang(false, "Toggle", ""), kit.PickLang(true, "", "Перекл.")},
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
			bl = append(bl, RenderWrappedKV(kit.PickLang(ru, kEN, kRU), val, w, m.Theme.Label, st)...)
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
			lbl := kit.PickLang(ru, r.en, r.ru)
			badge := kit.PickLang(ru, r.badgeEN, r.badgeRU)
			if i == 7 && r.avail {
				if ov.HostLaw.DiscreetActive {
					badge = kit.PickLang(ru, "Discreet ON", "Приватно ВКЛ")
				} else {
					badge = kit.PickLang(ru, "Open", "Открыто")
				}
			}
			badgeTxt := TruncateTail(badge, max(min(w/3, 18), 8), m.Theme.ASCII)
			leftW := max(w-ansi.StringWidth(prefix)-ansi.StringWidth(badgeTxt)-2, 16)
			lblTxt := TruncateTail(lbl, leftW, m.Theme.ASCII)
			line := ClampLine(joinLeftRightOpt(nameSt.Render(prefix+lblTxt), m.Theme.Muted.Render(badgeTxt), w, m.Theme.ASCII), w)
			idxCopy := i
			ph = append(ph, PaneHit{
				LineIdx: len(bl), X1: 0, X2: max(w-1, 0),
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

	chromeH := len(lines) + 2 + 2*fm.PadV + 2
	paneH := min(max(height-chromeH-4, 6), 19)
	pane := m.appendModalScrollBody("identity_body", innerW, paneH, m.IdentityModalCursor, buildBody, &lines)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if banner := m.renderNoticeBanner(m.IdentityModalNotice, innerW); banner != "" {
		lines = append(lines, banner)
	}
	m.appendModalFooterActions(
		kit.PickLang(ru, "Up/Down Row · Left/Right Cycle · Tab Min", "Вверх/Вниз · Влево/Вправо · Tab Свернуть"),
		[]modalActionBtn{
			{label: kit.PickLang(ru, "[Enter: Select]", "[Enter: Выбрать]"), style: m.Theme.Positive, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleIdentityModalKey("enter"); return cmd }},
			{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleIdentityModalKey("esc"); return cmd }},
		},
		innerW, &lines, &hits,
	)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}
