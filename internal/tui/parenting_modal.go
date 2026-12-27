package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

var (
	tuiChildFocuses = []string{
		"balanced", "academics", "stem_craft", "arts_culture",
		"athletics", "social_leadership", "practical_trade",
	}
	tuiChildExtras = []string{
		"robotics_coding", "music_arts", "youth_sports",
		"debate_mun", "community_scout", "language_club",
	}
	tuiChildMentors = []string{
		"homework_tutor", "shared_hobby", "life_counsel", "weekend_outing",
	}
)

// OpenParentingModal opens the per-child Active Parenting Hub modal.
func (m *Model) OpenParentingModal() {
	m.pauseForModal()
	m.openModal("parenting")
	m.ParentingCursor = 0
	m.ParentingExtraCursor = 0
	m.ParentingMentorIdx = 0
	m.setPaneOffset("parenting_body", 0)
}

func (m *Model) handleParentingModalKey(key string) (tea.Model, tea.Cmd) {
	if m.client() == nil {
		m.popModal("parenting")
		return m, nil
	}
	ov := m.client().QueryParentingOverview(m.Lang)
	switch key {
	case "esc":
		m.popModal("parenting")
		return m, m.maybeResumeAutoPlay()
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "up":
		if len(ov.Children) > 0 && m.ParentingCursor > 0 {
			m.ParentingCursor--
		}
	case "down":
		if len(ov.Children) > 0 && m.ParentingCursor < len(ov.Children)-1 {
			m.ParentingCursor++
		}
	case "left":
		m.ParentingMentorIdx = (m.ParentingMentorIdx + len(tuiChildMentors) - 1) % len(tuiChildMentors)
	case "right":
		m.ParentingMentorIdx = (m.ParentingMentorIdx + 1) % len(tuiChildMentors)
	case "[":
		m.ParentingExtraCursor = (m.ParentingExtraCursor + len(tuiChildExtras) - 1) % len(tuiChildExtras)
	case "]":
		m.ParentingExtraCursor = (m.ParentingExtraCursor + 1) % len(tuiChildExtras)
	case "s":
		if len(ov.Children) > 0 {
			ch := ov.Children[clampInt(m.ParentingCursor, 0, len(ov.Children)-1)]
			nextPlan := "tutored"
			switch ch.SchoolPlan {
			case "tutored":
				nextPlan = "private"
			case "private":
				nextPlan = "public"
			}
			raw, _ := sim.MarshalPayload(sim.SetChildSchoolPayload{ChildID: ch.ChildID, Plan: nextPlan})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetChildSchool, Payload: raw})
		}
	case "f":
		if len(ov.Children) > 0 {
			ch := ov.Children[clampInt(m.ParentingCursor, 0, len(ov.Children)-1)]
			idx := slices.Index(tuiChildFocuses, ch.Focus)
			nextFocus := tuiChildFocuses[(idx+1)%len(tuiChildFocuses)]
			raw, _ := sim.MarshalPayload(sim.SetChildFocusPayload{ChildID: ch.ChildID, Focus: nextFocus})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetChildFocus, Payload: raw})
		}
	case "x":
		if len(ov.Children) > 0 {
			ch := ov.Children[clampInt(m.ParentingCursor, 0, len(ov.Children)-1)]
			exID := tuiChildExtras[clampInt(m.ParentingExtraCursor, 0, len(tuiChildExtras)-1)]
			enroll := !slices.Contains(ch.Extracurriculars, exID)
			raw, _ := sim.MarshalPayload(sim.ToggleChildExtraPayload{ChildID: ch.ChildID, ExtraID: exID, Enroll: enroll})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdToggleChildExtra, Payload: raw})
		}
	case "m", "enter":
		if len(ov.Children) > 0 {
			ch := ov.Children[clampInt(m.ParentingCursor, 0, len(ov.Children)-1)]
			kind := tuiChildMentors[clampInt(m.ParentingMentorIdx, 0, len(tuiChildMentors)-1)]
			raw, _ := sim.MarshalPayload(sim.MentorChildPayload{ChildID: ch.ChildID, Kind: kind})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdMentorChild, Payload: raw})
		}
	case "t":
		m.popModal("parenting")
		m.OpenEstateModal()
	}
	return m, nil
}

// RenderParentingModal renders the Active Parenting Hub covering all living minor children.
func (m *Model) RenderParentingModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	fm := kit.ComputeModalFrame(width, height, 102, 76)
	innerW := fm.InnerW
	rule := m.Theme.RuleLine(innerW)

	ov := sim.ParentingOverviewView{}
	if m.client() != nil {
		ov = m.client().QueryParentingOverview(m.Lang)
	}

	title := pickLang(ru, "Active Parenting & Children Hub", "Воспитание и развитие детей")
	hdr := joinLeftRightOpt(
		m.Theme.PanelTitle.Render(title),
		m.Theme.Muted.Render(pickLang(ru, "[Tab] Minimize · [Esc] Close", "[Tab] Свернуть · [Esc] Закрыть")),
		innerW,
		m.Theme.ASCII,
	)

	var lines []string
	if len(ov.Children) == 0 {
		lines = append(lines, m.Theme.Muted.Render(pickLang(ru,
			"No living minor children (<18) to manage right now.",
			"Сейчас нет несовершеннолетних детей (<18) под вашей опекой.",
		)))
	} else {
		m.ParentingCursor = clampInt(m.ParentingCursor, 0, len(ov.Children)-1)
		lines = append(lines, m.Theme.SectionHeader.Render(pickLang(ru,
			fmt.Sprintf("Minor Children (%d) · Childcare: %s", len(ov.Children), ov.ChildCareTierText),
			fmt.Sprintf("Дети до 18 (%d) · Присмотр: %s", len(ov.Children), ov.ChildCareTierText),
		)))
		for i, ch := range ov.Children {
			prefix := "  "
			st := m.Theme.Value
			if i == m.ParentingCursor {
				prefix = "> "
				st = m.Theme.Selected
			}
			row := fmt.Sprintf("%s%s (%d) · %s · %s · %s %.0f%%",
				prefix, ch.Name, ch.AgeYears, ch.SchoolPlanText, ch.FocusText,
				pickLang(ru, "Inv", "Уч."), ch.ParentInvolvement)
			lines = append(lines, ClampLine(st.Render(TruncateTail(row, innerW-2, m.Theme.ASCII)), innerW-2))
		}
		lines = append(lines, "", rule)

		sel := ov.Children[m.ParentingCursor]
		lines = append(lines, m.Theme.PanelTitle.Render(TruncateTail(
			fmt.Sprintf("%s (%d %s) · %s %.0f/100",
				sel.Name, sel.AgeYears, pickLang(ru, "y", "л."),
				pickLang(ru, "Trust", "Доверие"), sel.RelationshipTrust),
			innerW-2, m.Theme.ASCII,
		)))
		lines = append(lines, m.Theme.Value.Render(TruncateTail(
			fmt.Sprintf("%s: %s   |   %s: %s",
				pickLang(ru, "School", "Школа"), sel.SchoolPlanText,
				pickLang(ru, "Focus", "Уклон"), sel.FocusText),
			innerW-2, m.Theme.ASCII,
		)))
		if sel.SecondaryTrackText != "" {
			lines = append(lines, m.Theme.Muted.Render(pickLang(ru, "Secondary Track: ", "Школьный профиль: ")+sel.SecondaryTrackText))
		}
		exList := pickLang(ru, "None", "Нет")
		if len(sel.ExtraTexts) > 0 {
			exList = strings.Join(sel.ExtraTexts, ", ")
		}
		lines = append(lines, m.Theme.Value.Render(TruncateTail(
			fmt.Sprintf("%s (%d/2): %s", pickLang(ru, "Activities", "Кружки"), len(sel.Extracurriculars), exList),
			innerW-2, m.Theme.ASCII,
		)))
		if len(sel.ObservedAptitudes) > 0 {
			lines = append(lines, m.Theme.Positive.Render(TruncateTail(
				pickLang(ru, "Inclinations: ", "Склонности: ")+strings.Join(sel.ObservedAptitudes, " · "),
				innerW-2, m.Theme.ASCII,
			)))
		}
		exID := tuiChildExtras[clampInt(m.ParentingExtraCursor, 0, len(tuiChildExtras)-1)]
		exLabel := m.renderCatalogStr("modern.child_extra."+exID, nil)
		mentorID := tuiChildMentors[clampInt(m.ParentingMentorIdx, 0, len(tuiChildMentors)-1)]
		mentorLabel := m.renderCatalogStr("modern.child_mentor."+mentorID, nil)
		cdNote := ""
		if sel.MentorCooldownLeft > 0 {
			cdNote = fmt.Sprintf(pickLang(ru, " (cooldown %dm)", " (пауза %d мес.)"), sel.MentorCooldownLeft)
		}
		lines = append(lines, "",
			m.Theme.Muted.Render(TruncateTail(fmt.Sprintf("%s %s %s", pickLang(ru, "Selected Club [/]:", "Выбранный кружок [/]:"), exLabel, pickLang(ru, "([X] Toggle)", "([X] Вкл/Выкл)")), innerW-2, m.Theme.ASCII)),
			m.Theme.Muted.Render(TruncateTail(fmt.Sprintf("%s < %s >%s ([M] Run)", pickLang(ru, "Mentor Mode:", "Наставничество:"), mentorLabel, cdNote), innerW-2, m.Theme.ASCII)),
		)
	}

	bodyH := maxInt(fm.MaxBodyH-4, 6)
	bodyRendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "parenting_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    lines,
		Offset:   m.PaneScroll["parenting_body"],
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("parenting_body", actOff)

	footer := m.Theme.Muted.Render(TruncateTail(pickLang(ru,
		"[↑/↓] Child · [S] School · [F] Focus · [[/]]/[X] Clubs · [←/→]/[M] Mentor · [T] Trust",
		"[↑/↓] Ребёнок · [S] Школа · [F] Уклон · [[/]]/[X] Кружки · [←/→]/[M] Наставник · [T] Траст",
	), innerW, m.Theme.ASCII))

	content := strings.Join([]string{hdr, rule, bodyRendered, rule, footer}, "\n")
	placed, startX, startY, _, _ := kit.RenderModalBox(content, fm, width, height, false, m.Theme)
	m.registerPaneRect("parenting_body", startX, startY+2, minInt(startX+innerW-1, width-1), minInt(startY+2+bodyH-1, height-1), maxOff)
	return m.Theme.ClampFrame(placed, width, height)
}
