package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

// All 10 canonical v2.23.0 Custom Goal metrics (matching modern.GoalMetric*).
var canonicalCustomGoalMetrics = []struct {
	id         string
	defaultVal int64
	step       int64
	minVal     int64
}{
	{"net_worth_usd", 100_000, 50_000, 10_000},
	{"education", 80, 10, 20},
	{"health", 90, 5, 50},
	{"reputation", 60, 10, 10},
	{"countries_visited", 5, 2, 1},
	{"books_read", 10, 5, 2},
	{"savings_usd", 25_000, 10_000, 5_000},
	{"hobby_skill", 60, 10, 20},
	{"whims_fulfilled", 5, 2, 1},
	{"vow_months", 24, 12, 12},
}

var customGoalDeadlinePresets = []int{0, 12, 36, 60, 120}

// OpenAgencyRhythmModal opens the v2.23.0 Wave N Daily Agency, Wishes/Fears/Custom Goals, Life Vows,
// 40-Block Life Rhythm & Daily Rituals modal (UP-65 / UP-69).
func (m *Model) OpenAgencyRhythmModal(tab int) {
	m.pauseForModal()
	m.openModal("agency_rhythm")
	m.AgencyTab = kit.ClampInt(tab, 0, 3)
	m.AgencyCursor = 0
	m.AgencyNotice = ""
	m.AgencyGoalBuilder = false
	m.AgencyGoalMetricIdx = kit.ClampInt(m.AgencyGoalMetricIdx, 0, len(canonicalCustomGoalMetrics)-1)
	if m.AgencyGoalTarget <= 0 {
		m.AgencyGoalTarget = canonicalCustomGoalMetrics[m.AgencyGoalMetricIdx].defaultVal
	}
	if m.client() != nil {
		ar := m.client().QueryAgencyRhythm(m.Lang)
		m.AgencyDraftBlocks = ar.RoutineBlocks
	}
	m.setPaneOffset("agency_rhythm_body", 0)
}

func (m *Model) agencyGoalMetricLabel(metricID string) string {
	lbl := m.tr("modern.v2230.goal_metric." + metricID)
	if strings.Contains(lbl, "[missing:") || lbl == "modern.v2230.goal_metric."+metricID {
		return metricID
	}
	return lbl
}

func (m *Model) applyAgencyEnvelope(env kernel.CommandEnvelope) tea.Cmd {
	if m.client() == nil {
		return nil
	}
	prev := m.client().Preview(m.Lang, env)
	if !prev.Valid {
		m.AgencyNotice = prev.ErrorText
		return nil
	}
	if _, err := m.client().Apply(env); err != nil {
		m.AgencyNotice = m.client().FormatCommandError(m.Lang, err)
		return nil
	}
	m.syncActiveTimelineHead()
	title := humanCommandTitle(env.Type, m.Lang == "ru")
	m.AgencyNotice = title
	m.SetToast(title, ToastSuccess)
	return nil
}

func (m *Model) handleAgencyRhythmModalKey(key string) (tea.Model, tea.Cmd) {
	if m.client() == nil {
		m.popModal("agency_rhythm")
		return m, m.maybeResumeAutoPlay()
	}
	ar := m.client().QueryAgencyRhythm(m.Lang)
	ru := m.Lang == "ru"

	switch key {
	case "esc":
		if m.AgencyGoalBuilder {
			m.AgencyGoalBuilder = false
			m.AgencyNotice = ""
			return m, nil
		}
		m.popModal("agency_rhythm")
		m.AgencyNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "1":
		m.AgencyTab = 0
		m.AgencyCursor = 0
		m.AgencyGoalBuilder = false
		m.AgencyNotice = ""
		return m, nil
	case "2":
		m.AgencyTab = 1
		m.AgencyCursor = 0
		m.AgencyGoalBuilder = false
		m.AgencyNotice = ""
		return m, nil
	case "3":
		m.AgencyTab = 2
		m.AgencyCursor = 0
		m.AgencyGoalBuilder = false
		m.AgencyDraftBlocks = ar.RoutineBlocks
		m.AgencyNotice = ""
		return m, nil
	case "4":
		m.AgencyTab = 3
		m.AgencyCursor = 0
		m.AgencyGoalBuilder = false
		m.AgencyNotice = ""
		return m, nil
	case "tab":
		m.AgencyTab = (m.AgencyTab + 1) % 4
		m.AgencyCursor = 0
		m.AgencyGoalBuilder = false
		if m.AgencyTab == 2 {
			m.AgencyDraftBlocks = ar.RoutineBlocks
		}
		m.AgencyNotice = ""
		return m, nil
	}

	switch m.AgencyTab {
	case 0: // Wishes, Fears & Custom Goals
		if m.AgencyGoalBuilder {
			spec := canonicalCustomGoalMetrics[kit.ClampInt(m.AgencyGoalMetricIdx, 0, len(canonicalCustomGoalMetrics)-1)]
			switch key {
			case "up", "k":
				m.AgencyGoalMetricIdx = (m.AgencyGoalMetricIdx + len(canonicalCustomGoalMetrics) - 1) % len(canonicalCustomGoalMetrics)
				m.AgencyGoalTarget = canonicalCustomGoalMetrics[m.AgencyGoalMetricIdx].defaultVal
			case "down", "j":
				m.AgencyGoalMetricIdx = (m.AgencyGoalMetricIdx + 1) % len(canonicalCustomGoalMetrics)
				m.AgencyGoalTarget = canonicalCustomGoalMetrics[m.AgencyGoalMetricIdx].defaultVal
			case "left", "-":
				if next := m.AgencyGoalTarget - spec.step; next >= spec.minVal {
					m.AgencyGoalTarget = next
				}
			case "right", "+", "=":
				m.AgencyGoalTarget += spec.step
			case "d":
				m.AgencyGoalDeadlineIdx = (m.AgencyGoalDeadlineIdx + 1) % len(customGoalDeadlinePresets)
			case "enter":
				title := m.tr("ui.tui.goal_default." + spec.id)
				dl := customGoalDeadlinePresets[kit.ClampInt(m.AgencyGoalDeadlineIdx, 0, len(customGoalDeadlinePresets)-1)]
				raw, _ := sim.MarshalPayload(sim.AddCustomGoalPayload{
					Title:          title,
					MetricKind:     spec.id,
					TargetValue:    m.AgencyGoalTarget,
					DeadlineMonths: dl,
				})
				cmd := m.applyAgencyEnvelope(kernel.CommandEnvelope{Type: sim.CmdAddCustomGoal, Payload: raw})
				if m.AgencyNotice == humanCommandTitle(sim.CmdAddCustomGoal, ru) {
					m.AgencyGoalBuilder = false
				}
				return m, cmd
			}
			return m, nil
		}
		maxIdx := max(len(ar.Whims)-1, 0)
		m.AgencyCursor = kit.ClampInt(m.AgencyCursor, 0, maxIdx)
		switch key {
		case "up", "k":
			if m.AgencyCursor > 0 {
				m.AgencyCursor--
			}
		case "down", "j":
			if m.AgencyCursor < maxIdx {
				m.AgencyCursor++
			}
		case "a":
			m.AgencyGoalBuilder = true
			m.AgencyGoalMetricIdx = kit.ClampInt(m.AgencyGoalMetricIdx, 0, len(canonicalCustomGoalMetrics)-1)
			m.AgencyGoalTarget = canonicalCustomGoalMetrics[m.AgencyGoalMetricIdx].defaultVal
			m.AgencyNotice = ""
		case "d":
			if len(ar.Whims) > 0 {
				w := ar.Whims[m.AgencyCursor]
				raw, _ := sim.MarshalPayload(sim.DismissWhimPayload{WhimID: w.ID})
				return m, m.applyAgencyEnvelope(kernel.CommandEnvelope{Type: sim.CmdDismissWhim, Payload: raw})
			}
		case "c":
			if len(ar.Whims) > 0 {
				w := ar.Whims[m.AgencyCursor]
				raw, _ := sim.MarshalPayload(sim.ConfrontFearPayload{WhimID: w.ID})
				return m, m.applyAgencyEnvelope(kernel.CommandEnvelope{Type: sim.CmdConfrontFear, Payload: raw})
			}
		case "enter":
			if len(ar.Whims) > 0 {
				w := ar.Whims[m.AgencyCursor]
				if w.Kind == "fear" {
					raw, _ := sim.MarshalPayload(sim.ConfrontFearPayload{WhimID: w.ID})
					return m, m.applyAgencyEnvelope(kernel.CommandEnvelope{Type: sim.CmdConfrontFear, Payload: raw})
				}
				raw, _ := sim.MarshalPayload(sim.DismissWhimPayload{WhimID: w.ID})
				return m, m.applyAgencyEnvelope(kernel.CommandEnvelope{Type: sim.CmdDismissWhim, Payload: raw})
			}
		}

	case 1: // Life Vows
		maxIdx := max(len(ar.LifeVows)-1, 0)
		m.AgencyCursor = kit.ClampInt(m.AgencyCursor, 0, maxIdx)
		switch key {
		case "up", "k":
			if m.AgencyCursor > 0 {
				m.AgencyCursor--
			}
		case "down", "j":
			if m.AgencyCursor < maxIdx {
				m.AgencyCursor++
			}
		case "enter":
			if len(ar.LifeVows) > 0 {
				v := ar.LifeVows[m.AgencyCursor]
				if v.PendingCrossroads {
					raw, _ := sim.MarshalPayload(sim.ResolveVowCrossroadsPayload{VowID: v.ID, Resolution: "make_amends"})
					return m, m.applyAgencyEnvelope(kernel.CommandEnvelope{Type: sim.CmdResolveVowCrossroads, Payload: raw})
				}
				raw, _ := sim.MarshalPayload(sim.TakeLifeVowPayload{VowID: v.ID})
				return m, m.applyAgencyEnvelope(kernel.CommandEnvelope{Type: sim.CmdTakeLifeVow, Payload: raw})
			}
		case "r":
			if len(ar.LifeVows) > 0 {
				v := ar.LifeVows[m.AgencyCursor]
				if v.PendingCrossroads {
					raw, _ := sim.MarshalPayload(sim.ResolveVowCrossroadsPayload{VowID: v.ID, Resolution: "renounce"})
					return m, m.applyAgencyEnvelope(kernel.CommandEnvelope{Type: sim.CmdResolveVowCrossroads, Payload: raw})
				}
			}
		}

	case 2: // 40-Block Life Rhythm
		m.AgencyCursor = kit.ClampInt(m.AgencyCursor, 0, 5)
		sumBlocks := func(b [6]uint8) int {
			t := 0
			for _, v := range b {
				t += int(v)
			}
			return t
		}
		if sumBlocks(m.AgencyDraftBlocks) == 0 {
			m.AgencyDraftBlocks = ar.RoutineBlocks
		}
		switch key {
		case "up", "k":
			if m.AgencyCursor > 0 {
				m.AgencyCursor--
			}
		case "down", "j":
			if m.AgencyCursor < 5 {
				m.AgencyCursor++
			}
		case "left", "-":
			if m.AgencyDraftBlocks[m.AgencyCursor] > 0 {
				m.AgencyDraftBlocks[m.AgencyCursor]--
				// Transfer freed block to Rest/Sleep (or Work if editing Rest) so sum stays 40.
				donor := 1
				if m.AgencyCursor == 1 {
					donor = 0
				}
				if m.AgencyDraftBlocks[donor] < 28 {
					m.AgencyDraftBlocks[donor]++
				}
			}
		case "right", "+", "=":
			if m.AgencyDraftBlocks[m.AgencyCursor] < 28 {
				// Borrow a block from the largest other slot to keep sum == 40 seamlessly.
				bestIdx := -1
				for i := 0; i < 6; i++ {
					if i == m.AgencyCursor || m.AgencyDraftBlocks[i] == 0 {
						continue
					}
					if bestIdx < 0 || m.AgencyDraftBlocks[i] > m.AgencyDraftBlocks[bestIdx] {
						bestIdx = i
					}
				}
				if bestIdx >= 0 {
					m.AgencyDraftBlocks[bestIdx]--
					m.AgencyDraftBlocks[m.AgencyCursor]++
				}
			}
		case "0", "r":
			raw, _ := sim.MarshalPayload(sim.SetLifeRhythmPayload{ResetLegacy: true})
			cmd := m.applyAgencyEnvelope(kernel.CommandEnvelope{Type: sim.CmdSetLifeRhythm, Payload: raw})
			m.AgencyDraftBlocks = m.client().QueryAgencyRhythm(m.Lang).RoutineBlocks
			return m, cmd
		case "enter":
			raw, _ := sim.MarshalPayload(sim.SetLifeRhythmPayload{Blocks: m.AgencyDraftBlocks})
			return m, m.applyAgencyEnvelope(kernel.CommandEnvelope{Type: sim.CmdSetLifeRhythm, Payload: raw})
		}

	case 3: // Daily Rituals
		maxIdx := max(len(ar.Rituals)-1, 0)
		m.AgencyCursor = kit.ClampInt(m.AgencyCursor, 0, maxIdx)
		switch key {
		case "up", "k":
			if m.AgencyCursor > 0 {
				m.AgencyCursor--
			}
		case "down", "j":
			if m.AgencyCursor < maxIdx {
				m.AgencyCursor++
			}
		case "enter", "space":
			if len(ar.Rituals) > 0 {
				r := ar.Rituals[m.AgencyCursor]
				raw, _ := sim.MarshalPayload(sim.ToggleRitualPayload{RitualID: r.ID})
				return m, m.applyAgencyEnvelope(kernel.CommandEnvelope{Type: sim.CmdToggleRitual, Payload: raw})
			}
		}
	}
	return m, nil
}

// RenderAgencyRhythmModal renders the 4-tab Wishes/Fears/Goals, Vows, 40-Block Rhythm & Rituals modal (UP-65).
func (m *Model) RenderAgencyRhythmModal(width, height int) string {
	m.clearHits()
	ar := m.client().QueryAgencyRhythm(m.Lang)
	fm := kit.ComputeModalFrame(width, height, 96, 76)
	innerW := fm.InnerW

	var lines []string
	var hits []modalHitSpec
	m.appendModalCloseHeader(m.tr("ui.tui.agency.title"), func(mod *Model) tea.Cmd { _, cmd := mod.handleAgencyRhythmModalKey("esc"); return cmd }, innerW, &lines, &hits)

	tabs := []string{
		m.tr("ui.tui.agency.tab_goals"),
		m.tr("ui.tui.agency.tab_vows"),
		m.tr("ui.tui.agency.tab_rhythm"),
		m.tr("ui.tui.agency.tab_rituals"),
	}
	if fm.Compact {
		tabs = []string{
			m.tr("ui.tui.agency.tab_goals_c"),
			m.tr("ui.tui.agency.tab_vows_c"),
			m.tr("ui.tui.agency.tab_rhythm_c"),
			m.tr("ui.tui.agency.tab_rituals_c"),
		}
	}
	tabSpecs := make([]modalTabSpec, len(tabs))
	for i, lbl := range tabs {
		idxCopy := i
		tabSpecs[i] = modalTabSpec{
			label: lbl,
			cb: func(mod *Model) tea.Cmd {
				mod.AgencyTab = idxCopy
				mod.AgencyCursor = 0
				mod.AgencyGoalBuilder = false
				mod.AgencyNotice = ""
				return nil
			},
		}
	}
	m.renderModalTabRow(tabSpecs, m.AgencyTab, " ", innerW, &lines, &hits)
	lines = append(lines, m.Theme.RuleLine(innerW))

	buildBody := func(w int) ([]string, int, int) {
		var b []string
		selStart, selEnd := -1, -1
		switch m.AgencyTab {
		case 0:
			if m.AgencyGoalBuilder {
				b = append(b, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.tui.agency.goal_builder_hdr"), w, m.Theme.ASCII)))
				for i, spec := range canonicalCustomGoalMetrics {
					sel := i == m.AgencyGoalMetricIdx
					prefix := "  "
					st := m.Theme.Value
					if sel {
						prefix = "> "
						st = m.Theme.Selected
						selStart = len(b)
					}
					lbl := m.agencyGoalMetricLabel(spec.id)
					valTxt := fmt.Sprintf("%d", spec.defaultVal)
					if sel {
						valTxt = fmt.Sprintf("[%d]", m.AgencyGoalTarget)
					}
					b = append(b, st.Render(ClampLine(joinLeftRightOpt(prefix+lbl, valTxt, w, m.Theme.ASCII), w)))
					if sel {
						selEnd = len(b) - 1
					}
				}
				dl := customGoalDeadlinePresets[kit.ClampInt(m.AgencyGoalDeadlineIdx, 0, len(customGoalDeadlinePresets)-1)]
				dlTxt := m.tr("ui.tui.agency.no_deadline")
				if dl > 0 {
					dlTxt = sim.FormatHumanDuration(dl, m.Lang)
				}
				b = append(b, "", m.Theme.Badge.Render(FitWidth(fmt.Sprintf("[D] %s: %s · [←/→] %s · [Enter] %s",
					m.tr("ui.tui.agency.deadline"), dlTxt,
					m.tr("ui.tui.agency.target"),
					m.tr("ui.tui.agency.create_goal")), w)))
				return b, selStart, selEnd
			}
			b = append(b, m.Theme.SectionHeader.Render(TruncateTail(fmt.Sprintf("%s (%d)", m.tr("ui.tui.agency.active_whims"), len(ar.Whims)), w, m.Theme.ASCII)))
			if len(ar.Whims) == 0 {
				b = append(b, m.Theme.Muted.Render(FitWidth(m.tr("ui.tui.agency.no_whims"), w)))
			}
			for i, wh := range ar.Whims {
				sel := i == m.AgencyCursor
				prefix := "  "
				if sel {
					prefix = "> "
					selStart = len(b)
				}
				kindTag := m.tr("ui.tui.agency.tag_wish")
				actHint := m.tr("ui.tui.agency.hint_dismiss")
				st := m.Theme.Value
				if wh.Kind == "fear" {
					kindTag = m.tr("ui.tui.agency.tag_fear")
					actHint = m.tr("ui.tui.agency.hint_confront")
					st = m.Theme.Warning
				}
				if sel {
					st = m.Theme.Selected
				}
				right := fmt.Sprintf("%d%s %s", wh.MonthsLeft, m.tr("ui.tui.month_short"), actHint)
				left := TruncateTail(fmt.Sprintf("%s%s %s", prefix, kindTag, wh.Label), max(w-ansi.StringWidth(right)-2, 14), m.Theme.ASCII)
				b = append(b, st.Render(ClampLine(joinLeftRightOpt(left, right, w, m.Theme.ASCII), w)))
				if sel {
					selEnd = len(b) - 1
				}
			}
			b = append(b, "", m.Theme.SectionHeader.Render(TruncateTail(fmt.Sprintf("%s (%d)", m.tr("ui.tui.agency.custom_goals"), len(ar.CustomGoals)), w, m.Theme.ASCII)))
			if len(ar.CustomGoals) == 0 {
				b = append(b, m.Theme.Muted.Render(FitWidth(m.tr("ui.tui.agency.no_goals"), w)))
			}
			for _, g := range ar.CustomGoals {
				mark := "[ ]"
				st := m.Theme.Value
				if g.Completed {
					mark = "[*]"
					st = m.Theme.Positive
				}
				right := fmt.Sprintf("%s: %d", g.MetricLabel, g.TargetValue)
				if g.DeadlineLeft > 0 && !g.Completed {
					right += fmt.Sprintf(" (%d%s)", g.DeadlineLeft, m.tr("ui.tui.month_short"))
				}
				left := TruncateTail(fmt.Sprintf("  %s %s", mark, g.Title), max(w-ansi.StringWidth(right)-2, 12), m.Theme.ASCII)
				b = append(b, st.Render(ClampLine(joinLeftRightOpt(left, right, w, m.Theme.ASCII), w)))
			}

		case 1:
			b = append(b, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.tui.agency.vows_hdr"), w, m.Theme.ASCII)))
			for i, v := range ar.LifeVows {
				sel := i == m.AgencyCursor
				prefix := "  "
				if sel {
					prefix = "> "
					selStart = len(b)
				}
				badge := m.tr("ui.tui.agency.vow_take")
				st := m.Theme.Value
				switch {
				case v.PendingCrossroads:
					badge = m.tr("ui.tui.agency.vow_crossroads")
					st = m.Theme.Warning
				case v.Breached:
					badge = m.tr("ui.tui.agency.vow_breached")
					st = m.Theme.Negative
				case v.Active:
					badge = m.trParams("ui.tui.agency.vow_active", map[string]kernel.ParamValue{"Months": kernel.IntParam(int64(v.SustainedMonths))})
					st = m.Theme.Positive
				}
				if sel {
					st = m.Theme.Selected
				}
				left := TruncateTail(prefix+v.Name, max(w-ansi.StringWidth(badge)-2, 14), m.Theme.ASCII)
				b = append(b, st.Render(ClampLine(joinLeftRightOpt(left, badge, w, m.Theme.ASCII), w)))
				if sel && v.Desc != "" {
					b = append(b, WrapStyledLines("    "+v.Desc, w, m.Theme.Muted)...)
				}
				if sel {
					selEnd = len(b) - 1
				}
			}

		case 2:
			sum := 0
			for _, v := range m.AgencyDraftBlocks {
				sum += int(v)
			}
			b = append(b, m.Theme.SectionHeader.Render(TruncateTail(fmt.Sprintf("%s (%d/40 · %d %s)", m.tr("ui.tui.agency.rhythm_hdr"), sum, ar.RhythmBW, m.tr("ui.tui.bw_unit")), w, m.Theme.ASCII)))
			for i := 0; i < 6; i++ {
				sel := i == m.AgencyCursor
				prefix := "  "
				st := m.Theme.Value
				if sel {
					prefix = "> "
					st = m.Theme.Selected
					selStart = len(b)
				}
				val := int(m.AgencyDraftBlocks[i])
				meter := RenderMeter(float64(val)/28.0, kit.ClampInt(w/4, 8, 16), m.Theme, "positive")
				right := fmt.Sprintf("%s %2d/40", meter, val)
				left := TruncateTail(prefix+ar.RhythmSlotLabels[i], max(w-ansi.StringWidth(right)-2, 14), m.Theme.ASCII)
				b = append(b, st.Render(ClampLine(joinLeftRightOpt(left, right, w, m.Theme.ASCII), w)))
				if sel {
					selEnd = len(b) - 1
				}
			}

		case 3:
			b = append(b, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.tui.agency.rituals_hdr"), w, m.Theme.ASCII)))
			for i, r := range ar.Rituals {
				sel := i == m.AgencyCursor
				prefix := "  "
				if sel {
					prefix = "> "
					selStart = len(b)
				}
				mark := "[ ]"
				st := m.Theme.Value
				if r.Active {
					mark = "[*]"
					st = m.Theme.Positive
				} else if !r.Available {
					st = m.Theme.Locked
				}
				if sel {
					st = m.Theme.Selected
				}
				right := fmt.Sprintf("%d %s · %s", r.Bandwidth, m.tr("ui.tui.bw_unit"), r.CostText)
				if !r.Available && r.LockReason != "" {
					right = TruncateTail(r.LockReason, max(w/3, 14), m.Theme.ASCII)
				}
				left := TruncateTail(fmt.Sprintf("%s%s %s", prefix, mark, r.Name), max(w-ansi.StringWidth(right)-2, 14), m.Theme.ASCII)
				b = append(b, st.Render(ClampLine(joinLeftRightOpt(left, right, w, m.Theme.ASCII), w)))
				if sel && r.Desc != "" {
					b = append(b, WrapStyledLines("    "+r.Desc, w, m.Theme.Muted)...)
				}
				if sel {
					selEnd = len(b) - 1
				}
			}
		}
		return b, selStart, selEnd
	}

	noticeLines := 0
	if m.AgencyNotice != "" {
		noticeLines = 1
	}
	bodyH := kit.ClampInt(fm.MaxBodyH-6-noticeLines, 4, 18)
	bodyLines, selStart, selEnd := buildBody(innerW)
	if len(bodyLines) > bodyH && innerW >= 8 {
		bodyLines, selStart, selEnd = buildBody(innerW - 1)
	}
	curKey := m.AgencyTab*10000 + m.AgencyCursor
	if m.AgencyTab == 0 && m.AgencyGoalBuilder {
		curKey = 90000 + m.AgencyGoalMetricIdx
	}
	pane := m.renderModalScrollBodyRange("agency_rhythm_body", innerW, bodyH, curKey, selStart, selEnd, bodyLines, nil, &lines)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.AgencyNotice != "" {
		lines = append(lines, m.Theme.Badge.Render(FitWidth(TruncateTail(m.AgencyNotice, innerW, m.Theme.ASCII), innerW)))
	}
	var foot string
	switch m.AgencyTab {
	case 0:
		foot = m.tr("ui.tui.agency.foot_goals")
	case 1:
		foot = m.tr("ui.tui.agency.foot_vows")
	case 2:
		foot = m.tr("ui.tui.agency.foot_rhythm")
	default:
		foot = m.tr("ui.tui.agency.foot_rituals")
	}
	lines = append(lines, m.Theme.Footer.Render(FitWidth(TruncateTail(foot, innerW, m.Theme.ASCII), innerW)))
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}
