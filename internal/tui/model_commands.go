package tui

import (
	"encoding/json"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// OpenOpportunityModal opens the multi-choice Opportunity decision dialog for oppID,
// focusing the first affordable choice by default.
func (m *Model) OpenOpportunityModal(oppID string) {
	if m.Playing {
		m.ResumeAfterModal = true
	}
	m.Playing = false
	m.ActiveOppID = oppID
	m.OppChoiceCursor = 0
	desk := m.cachedDesk(4)
	for _, o := range desk.Opportunities {
		if o.ID == oppID {
			for i, ch := range o.Choices {
				if ch.Affordable {
					m.OppChoiceCursor = i
					break
				}
			}
			break
		}
	}
}

func (m *Model) handleOppModalKey(key string) (tea.Model, tea.Cmd) {
	desk := m.cachedDesk(4)
	var active *sim.OpportunityRow
	for i := range desk.Opportunities {
		if desk.Opportunities[i].ID == m.ActiveOppID {
			active = &desk.Opportunities[i]
			break
		}
	}
	if active == nil {
		m.ActiveOppID = ""
		return m, m.maybeResumeAutoPlay()
	}
	n := len(active.Choices)
	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.OppChoiceCursor = 0
		return m, m.closeModal("opportunity")
	case "up":
		if m.OppChoiceCursor > 0 {
			m.OppChoiceCursor--
		}
	case "down":
		if m.OppChoiceCursor+1 < n {
			m.OppChoiceCursor++
		}
	case "1":
		m.OppChoiceCursor = 0
		return m, m.executeOppChoice(active)
	case "2":
		if n > 1 {
			m.OppChoiceCursor = 1
			return m, m.executeOppChoice(active)
		}
	case "3":
		if n > 2 {
			m.OppChoiceCursor = 2
			return m, m.executeOppChoice(active)
		}
	case "enter":
		return m, m.executeOppChoice(active)
	case "p":
		raw, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: active.ID})
		if _, err := m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdPinOpportunity, Payload: raw}); err != nil {
			m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
		} else {
			m.StatusMsg = pickLang(m.Lang == "ru", "Opportunity pinned.", "Возможность закреплена.")
		}
	case "l":
		m.ToggleLang()
	case "v":
		m.CycleIconMode()
	}
	return m, nil
}

func (m *Model) executeOppChoice(active *sim.OpportunityRow) tea.Cmd {
	if active == nil || len(active.Choices) == 0 {
		m.ActiveOppID = ""
		return m.maybeResumeAutoPlay()
	}
	idx := clampInt(m.OppChoiceCursor, 0, len(active.Choices)-1)
	choice := active.Choices[idx]
	if !choice.Affordable {
		m.StatusMsg = pickLang(m.Lang == "ru", "Not enough cash for this option.", "Недостаточно средств для этого варианта.")
		return nil
	}
	raw, _ := sim.MarshalPayload(sim.OpportunityPayload{
		OpportunityID: active.ID,
		ChoiceID:      choice.ID,
	})
	if _, err := m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: raw}); err != nil {
		m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
		return nil
	}
	m.ActiveOppID = ""
	m.OppChoiceCursor = 0
	m.StatusMsg = choice.Label
	m.syncActiveTimelineHead()
	return m.maybeResumeAutoPlay()
}

func (m *Model) activeTabPanes() []string {
	switch m.ActiveTab {
	case TabDesk:
		if m.ViewportTier() == TierCompact || m.Width < CompactBreakpointW {
			return []string{"desk_story", "desk_char"}
		}
		return []string{"desk_story", "desk_char", "desk_news"}
	case TabCareer:
		return []string{"career_profile"}
	case TabBusiness:
		if m.BizFocusLaunch || len(m.cachedBusinesses()) == 0 {
			return []string{"biz_launch"}
		}
		return []string{"biz_owned"}
	case TabMarkets:
		if !m.ProMarketsMode {
			return []string{"easy_portfolio"}
		}
		if m.MarketsFocusBonds {
			return []string{"markets_bonds"}
		}
		return []string{"markets_equities"}
	case TabItems:
		items := m.cachedItems()
		if m.ItemsFocusCatalog || len(items.OwnedItems)+len(items.OwnedProperties) == 0 {
			return []string{"items_catalog"}
		}
		return []string{"items_owned"}
	case TabCashflow:
		return []string{"cashflow_in", "cashflow_out"}
	case TabSocial:
		return []string{"social_contacts"}
	case TabWorld:
		return []string{"world_cities", "world_macro"}
	default:
		return nil
	}
}

func (m *Model) cycleTabPaneFocus(delta int) {
	panes := m.activeTabPanes()
	if len(panes) <= 1 {
		return
	}
	idx := (m.FocusedPaneIdx + delta) % len(panes)
	if idx < 0 {
		idx += len(panes)
	}
	m.FocusedPaneIdx = idx
	paneID := panes[idx]
	ru := m.Lang == "ru"
	label := paneID
	switch paneID {
	case "desk_story":
		label = pickLang(ru, "Life Story", "История жизни")
	case "desk_char":
		label = pickLang(ru, "About You", "О вас")
	case "desk_news":
		label = pickLang(ru, "World News", "Новости мира")
	case "cashflow_in":
		label = pickLang(ru, "Monthly Inflows", "Доходы в месяц")
	case "cashflow_out":
		label = pickLang(ru, "Monthly Outflows", "Расходы в месяц")
	case "world_cities":
		label = pickLang(ru, "Cities", "Города")
	case "world_macro":
		label = pickLang(ru, "Macro News", "Макроэкономика")
	}
	m.SetToast(pickLang(ru, "Focused: ", "Фокус: ")+label, ToastInfo)
}

func (m *Model) scrollActiveTabPane(delta int) {
	if m.ShowDrawer {
		id := "inspect_drawer"
		m.scrollPane(id, delta, m.maxOffsetForPane(id))
		return
	}
	panes := m.activeTabPanes()
	if len(panes) == 0 {
		return
	}
	id := panes[clampInt(m.FocusedPaneIdx, 0, len(panes)-1)]
	if id == "desk_story" {
		next := m.scrollPane(id, delta, m.maxOffsetForPane(id))
		m.JournalScroll = next
		return
	}
	m.scrollPane(id, delta, m.maxOffsetForPane(id))
}

func (m *Model) handlePreviewModalKey(key string) (tea.Model, tea.Cmd) {
	if m.handlePreviewOptionKey(key) {
		return m, nil
	}
	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		return m, m.closeModal("preview")
	case "enter":
		return m, m.confirmPendingPreview()
	case "up", "k":
		m.scrollPane("preview_body", -1, m.maxOffsetForPane("preview_body"))
	case "down", "j":
		m.scrollPane("preview_body", 1, m.maxOffsetForPane("preview_body"))
	case "pgup":
		m.scrollPane("preview_body", -6, m.maxOffsetForPane("preview_body"))
	case "pgdown":
		m.scrollPane("preview_body", 6, m.maxOffsetForPane("preview_body"))
	case "home":
		m.setPaneOffset("preview_body", 0)
	case "end":
		m.setPaneOffset("preview_body", m.maxOffsetForPane("preview_body"))
	case "f":
		m.togglePreviewFamily()
	case "l":
		m.ToggleLang()
	case "v":
		m.CycleIconMode()
		if m.PendingCmd != nil {
			prev := m.client().Preview(m.Lang, *m.PendingCmd)
			m.ActivePreview = &prev
		}
	}
	return m, nil
}

// canTogglePreviewFamily reports whether the active Preview modal represents a cross-border
// visa, study abroad, or relocation command for an actor with an eligible spouse/minor children.
func (m *Model) canTogglePreviewFamily() (eligible bool, accompany bool) {
	if m.client() == nil || m.PendingCmd == nil || m.ActivePreview == nil || !m.client().HasAccompanyingEligibleFamily() {
		return false, false
	}
	homeISO := strings.ToUpper(strings.TrimSpace(m.client().QueryEducationCatalog(m.Lang).CountryISO3))
	switch m.PendingCmd.Type {
	case sim.CmdApplyVisa:
		var p sim.ApplyVisaPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil && p.TargetISO3 != "" && !strings.EqualFold(p.TargetISO3, homeISO) {
			return true, p.AccompanyFamily
		}
	case sim.CmdEnrollEducation:
		var p sim.EnrollEducationPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil && p.TargetCountryISO3 != "" && !strings.EqualFold(p.TargetCountryISO3, homeISO) {
			return true, p.AccompanyFamily
		}
	case sim.CmdRelocate:
		var p sim.RelocatePayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil && p.TargetCityID != 0 {
			for _, ci := range m.cachedWorld().Cities {
				if ci.CityID == p.TargetCityID && ci.CountryISO3 != "" && !strings.EqualFold(ci.CountryISO3, homeISO) {
					return true, p.AccompanyFamily
				}
			}
		}
	case sim.CmdPromoteAndRelocate:
		var p sim.PromoteAndRelocatePayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil && p.GlobalCityID != "" {
			for _, ci := range m.client().SearchGlobalCities(m.Lang, "", 2000) {
				if ci.CityID == p.GlobalCityID && ci.CountryISO3 != "" && !strings.EqualFold(ci.CountryISO3, homeISO) {
					return true, p.AccompanyFamily
				}
			}
		}
	case sim.CmdRequestICT:
		var p sim.RequestICTPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil && (p.TargetCityID != 0 || p.GlobalCityID != "") {
			return true, p.AccompanyFamily
		}
	}
	return false, false
}

// togglePreviewFamily flips AccompanyFamily on cross-border preview payloads and refreshes ActionPreview.
func (m *Model) togglePreviewFamily() {
	eligible, cur := m.canTogglePreviewFamily()
	if !eligible || m.PendingCmd == nil || m.client() == nil {
		return
	}
	next := !cur
	var (
		raw []byte
		err error
	)
	switch m.PendingCmd.Type {
	case sim.CmdApplyVisa:
		var p sim.ApplyVisaPayload
		if err = json.Unmarshal(m.PendingCmd.Payload, &p); err == nil {
			p.AccompanyFamily = next
			raw, err = sim.MarshalPayload(p)
		}
	case sim.CmdEnrollEducation:
		var p sim.EnrollEducationPayload
		if err = json.Unmarshal(m.PendingCmd.Payload, &p); err == nil {
			p.AccompanyFamily = next
			raw, err = sim.MarshalPayload(p)
		}
	case sim.CmdRelocate:
		var p sim.RelocatePayload
		if err = json.Unmarshal(m.PendingCmd.Payload, &p); err == nil {
			p.AccompanyFamily = next
			raw, err = sim.MarshalPayload(p)
		}
	case sim.CmdPromoteAndRelocate:
		var p sim.PromoteAndRelocatePayload
		if err = json.Unmarshal(m.PendingCmd.Payload, &p); err == nil {
			p.AccompanyFamily = next
			raw, err = sim.MarshalPayload(p)
		}
	case sim.CmdRequestICT:
		var p sim.RequestICTPayload
		if err = json.Unmarshal(m.PendingCmd.Payload, &p); err == nil {
			p.AccompanyFamily = next
			raw, err = sim.MarshalPayload(p)
		}
	default:
		return
	}
	if err != nil || len(raw) == 0 {
		return
	}
	m.PendingCmd.Payload = raw
	prev := m.client().Preview(m.Lang, *m.PendingCmd)
	m.ActivePreview = &prev
}

// RemoveQueuedDecision cancels a scheduled decision from the Planned Queue by ID.
func (m *Model) RemoveQueuedDecision(id uint64) {
	for i, q := range m.DecisionQueue {
		if q.ID == id {
			m.DecisionQueue = append(m.DecisionQueue[:i], m.DecisionQueue[i+1:]...)
			m.StatusMsg = pickLang(m.Lang == "ru", "Canceled planned action.", "Запланированное действие отменено.")
			return
		}
	}
}

func (m *Model) confirmPendingPreview() tea.Cmd {
	if m.PendingCmd != nil {
		if m.ActivePreview == nil {
			prev := m.client().Preview(m.Lang, *m.PendingCmd)
			m.ActivePreview = &prev
		}
		if m.ActivePreview.Valid {
			cmdCopy := *m.PendingCmd
			cmdType := cmdCopy.Type
			dur := m.client().CommandDurationMonths(cmdCopy)
			if dur > 0 {
				m.QueueSeq++
				m.DecisionQueue = append(m.DecisionQueue, QueuedDecision{
					ID:              m.QueueSeq,
					TitleEN:         humanCommandTitle(cmdType, false),
					TitleRU:         humanCommandTitle(cmdType, true),
					TotalMonths:     dur,
					RemainingMonths: dur,
					Cmd:             cmdCopy,
				})
				m.StatusMsg = fmt.Sprintf("%s: %s (%s)",
					pickLang(m.Lang == "ru", "Scheduled", "В плане"),
					humanCommandTitle(cmdType, m.Lang == "ru"),
					sim.FormatHumanDuration(dur, m.Lang))
			} else if _, err := m.client().Apply(cmdCopy); err != nil {
				m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
			} else {
				m.StatusMsg = humanCommandTitle(cmdType, m.Lang == "ru")
				if cmdType == sim.CmdSetPronounPolicy {
					m.PronounPolicy = m.client().QueryIdentityOverview(m.Lang).PronounPolicy
				}
				m.syncActiveTimelineHead()
			}
		}
	}
	m.PendingCmd = nil
	m.ActivePreview = nil
	return m.maybeResumeAutoPlay()
}

func (m *Model) handleInterruptModalKey(key string) (tea.Model, tea.Cmd) {
	intrs := m.stateSummary().PendingInterrupts
	if len(intrs) == 0 {
		return m, m.closeModal("interrupt")
	}
	intr := intrs[0]
	n := len(intr.Choices)
	switch key {
	case "tab", "esc":
		m.MinimizeActiveModal()
		return m, nil
	case "up":
		if m.InterruptCursor > 0 {
			m.InterruptCursor--
		}
	case "down":
		if m.InterruptCursor+1 < n {
			m.InterruptCursor++
		}
	case "1":
		if n > 0 {
			m.InterruptCursor = 0
			return m, m.resolveActiveInterrupt(intr)
		}
	case "2":
		if n > 1 {
			m.InterruptCursor = 1
			return m, m.resolveActiveInterrupt(intr)
		}
	case "3":
		if n > 2 {
			m.InterruptCursor = 2
			return m, m.resolveActiveInterrupt(intr)
		}
	case "enter":
		return m, m.resolveActiveInterrupt(intr)
	case "l":
		m.ToggleLang()
	case "v":
		m.CycleIconMode()
	}
	return m, nil
}

func (m *Model) resolveActiveInterrupt(intr kernel.PendingInterrupt) tea.Cmd {
	n := len(intr.Choices)
	choiceID := ""
	if n > 0 && m.InterruptCursor < n {
		choiceID = intr.Choices[m.InterruptCursor].ID
	}
	if choiceID != "" && !m.client().CanAffordInterruptChoice(intr.StoryletID, choiceID) {
		m.StatusMsg = pickLang(m.Lang == "ru", "Not enough cash for this choice.", "Недостаточно средств для этого варианта.")
		return nil
	}
	if choiceID != "" && m.client().IsInterruptChoiceBlocked(intr.StoryletID, choiceID) {
		m.StatusMsg = pickLang(m.Lang == "ru", "Unavailable for character condition.", "Недоступно для текущего состояния.")
		return nil
	}
	raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choiceID})
	if _, err := m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
		m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
		return nil
	}
	m.StatusMsg = m.client().ConsumeNotice(m.Lang)
	m.removeMinimized(MinimizedInterrupt, intr.ID)
	m.InterruptCursor = 0
	if len(m.stateSummary().PendingInterrupts) == 0 {
		m.popModal("interrupt")
		m.flushReadyDecision()
		if m.client().ConsumePendingOpenEduModal() {
			m.OpenEducationModal()
			m.syncActiveTimelineHead()
			return nil
		}
	}
	m.syncActiveTimelineHead()
	return m.maybeResumeAutoPlay()
}
