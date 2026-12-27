package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

func (m *Model) handlePaneKey(key string, hasIntr bool) (tea.Model, tea.Cmd) {
	switch m.normalizedView() {
	case viewLife:
		// Unified dock entries: MinimizedModals first, followed by non-duplicate active Opportunities.
		minOppIDs := make(map[string]bool, len(m.MinimizedModals))
		for _, mm := range m.MinimizedModals {
			if mm.Kind == MinimizedOpportunity && mm.RefID != "" {
				minOppIDs[mm.RefID] = true
			}
		}
		var opps []kernel.Opportunity
		for _, o := range m.stateSummary().Opportunities {
			if !minOppIDs[o.ID] {
				opps = append(opps, o)
			}
		}
		totalDock := len(m.MinimizedModals) + len(opps)
		switch key {
		case "up":
			if totalDock > 0 {
				if m.DeskCursor > 0 {
					m.DeskCursor--
				}
			} else if !m.ShowBookMode && m.ChronicleCursor > 0 {
				m.ChronicleCursor--
			}
		case "down":
			if totalDock > 0 {
				if m.DeskCursor+1 < totalDock {
					m.DeskCursor++
				}
			} else if !m.ShowBookMode {
				seqs := m.chroniclePageSeqs(m.ChronicleCategory, m.ChroniclePageOffset, 25)
				if m.ChronicleCursor+1 < len(seqs) {
					m.ChronicleCursor++
				}
			}
		case "shift+up", ",":
			if !m.ShowBookMode && m.ChronicleCursor > 0 {
				m.ChronicleCursor--
			}
		case "shift+down", ";":
			if !m.ShowBookMode {
				seqs := m.chroniclePageSeqs(m.ChronicleCategory, m.ChroniclePageOffset, 25)
				if m.ChronicleCursor+1 < len(seqs) {
					m.ChronicleCursor++
				}
			}
		case "*":
			if !m.ShowBookMode {
				m.ToggleStarSelectedChronicle()
				return m, nil
			}
		case "m":
			m.OpenNotePrompt()
			return m, nil
		case "enter":
			if len(m.MinimizedModals) > 0 && m.DeskCursor < len(m.MinimizedModals) {
				m.ReopenMinimizedModal(m.DeskCursor)
				return m, nil
			}
			if hasIntr {
				m.Playing = false
				m.InterruptCursor = 0
				m.openModal("interrupt")
				return m, nil
			}
			oppIdx := m.DeskCursor - len(m.MinimizedModals)
			if oppIdx >= 0 && oppIdx < len(opps) {
				m.OpenOpportunityModal(opps[oppIdx].ID)
			}
		case "p":
			oppIdx := m.DeskCursor - len(m.MinimizedModals)
			if !hasIntr && oppIdx >= 0 && oppIdx < len(opps) {
				raw, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: opps[oppIdx].ID})
				if _, err := m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdPinOpportunity, Payload: raw}); err != nil {
					m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
				}
			}
		case "b":
			m.ToggleBookMode()
			return m, nil
		case "left":
			if m.ShowBookMode && m.client() != nil {
				if n := len(m.cachedLifeBook().Chapters); n > 0 {
					if m.BookChapterIdx > 0 {
						m.BookChapterIdx--
					} else {
						m.BookChapterIdx = n - 1
					}
					m.JournalScroll = 0
					m.setPaneOffset("desk_story", 0)
				}
				return m, nil
			}
			if m.client() != nil && (m.ViewportTier() != TierCompact || !m.CompactShowNews) {
				if m.ChroniclePageOffset > 0 {
					m.ChroniclePageOffset = max(m.ChroniclePageOffset-25, 0)
					m.JournalScroll = 0
					m.setPaneOffset("desk_story", 0)
				}
				return m, nil
			}
		case "right":
			if m.ShowBookMode && m.client() != nil {
				if n := len(m.cachedLifeBook().Chapters); n > 0 {
					m.BookChapterIdx = (m.BookChapterIdx + 1) % n
					m.JournalScroll = 0
					m.setPaneOffset("desk_story", 0)
				}
				return m, nil
			}
			if m.client() != nil && (m.ViewportTier() != TierCompact || !m.CompactShowNews) {
				page := m.client().QueryChroniclePage(m.Lang, m.ChronicleCategory, m.ChroniclePageOffset, 25)
				if m.ChroniclePageOffset+25 < page.TotalCount {
					m.ChroniclePageOffset += 25
					m.JournalScroll = 0
					m.setPaneOffset("desk_story", 0)
				}
				return m, nil
			}
		case "h":
			if !m.ShowBookMode && (m.ViewportTier() != TierCompact || !m.CompactShowNews) {
				cats := []string{"", "career", "finance", "family", "health", "world"}
				m.ChronicleCategory = cycleOptionIndex(cats, m.ChronicleCategory, 1)
				m.ChroniclePageOffset = 0
				m.ChronicleCursor = 0
				m.JournalScroll = 0
				m.setPaneOffset("desk_story", 0)
				return m, nil
			}
		case "tab":
			if m.ShowBookMode {
				m.OpenMemoirReader()
				return m, nil
			}
		case "k":
			if !hasIntr {
				m.OpenCrimeModal()
				return m, nil
			}
		case "z":
			if !hasIntr && m.cachedHUD().AgeYears >= 18 {
				m.OpenSecretsModal()
				return m, nil
			}
		case "g":
			if !hasIntr {
				m.OpenBucketListModal(false)
				return m, nil
			}
		case "s":
			if !hasIntr && m.cachedHUD().AgeYears >= 16 {
				m.OpenLifestyleModal()
				return m, nil
			}
		case "d":
			if !hasIntr {
				m.OpenIdentityModal()
				return m, nil
			}
		case "y":
			if !hasIntr {
				m.OpenAgencyRhythmModal(0)
				return m, nil
			}
		case "u":
			if !hasIntr {
				m.OpenSanctuaryModal(0)
				return m, nil
			}
		case "o":
			if !hasIntr {
				m.OpenActiveProcessesModal()
				return m, nil
			}
		case "t":
			if !hasIntr {
				m.OpenHallOfFameModal()
				return m, nil
			}
		case "a":
			if !hasIntr {
				age := m.cachedHUD().AgeYears
				if age >= 6 && age < 18 {
					m.cycleYouthAllowancePolicy()
					return m, nil
				}
			}
		case "x", "backspace":
			if procs := m.queryActiveProcesses(); len(procs) > 0 {
				m.OpenActiveProcessesModal()
				return m, nil
			}
		case "n":
			if m.ViewportTier() == TierCompact || m.Width < CompactBreakpointW {
				m.CompactShowNews = !m.CompactShowNews
				m.JournalScroll = 0
				m.setPaneOffset("desk_story", 0)
				m.clearHits()
				return m, nil
			}
			m.OpenNotificationLogModal()
			return m, nil
		case "[":
			m.cycleTabPaneFocus(-1)
			return m, nil
		case "]":
			m.cycleTabPaneFocus(1)
			return m, nil
		}

	case viewCareerMoney:
		if key == "tab" {
			switch m.ActiveTab {
			case TabCareer:
				m.ActiveTab = TabBusiness
			case TabBusiness:
				m.ActiveTab = TabMarkets
			case TabMarkets:
				m.ActiveTab = TabItems
			case TabItems:
				m.ActiveTab = TabCashflow
			default:
				m.ActiveTab = TabCareer
			}
			m.FocusedPaneIdx = 0
			m.clearHits()
			m.markActiveTabPanelsSeen()
			return m, nil
		}
		if key == "shift+tab" {
			switch m.ActiveTab {
			case TabCareer:
				m.ActiveTab = TabCashflow
			case TabCashflow:
				m.ActiveTab = TabItems
			case TabItems:
				m.ActiveTab = TabMarkets
			case TabMarkets:
				m.ActiveTab = TabBusiness
			default:
				m.ActiveTab = TabCareer
			}
			m.FocusedPaneIdx = 0
			m.clearHits()
			m.markActiveTabPanelsSeen()
			return m, nil
		}
		if m.activeActorExists() && m.cachedHUD().AgeYears < 18 {
			m.SetToast(kit.PickLang(m.Lang == "ru",
				"Career & Money unlocks at age 18.",
				"Карьера и финансы открываются с 18 лет."),

				ToastWarning)
			return m, nil
		}
		switch m.ActiveTab {
		case TabBusiness:
			return m.handleBusinessKey(key)
		case TabMarkets:
			return m.handleMarketsKey(key)
		case TabItems:
			if key == "g" {
				m.OpenGlobalSearch()
				return m, nil
			}
			return m.handleItemsKey(key)
		case TabCashflow:
			if key == "g" {
				m.OpenGlobalSearch()
				return m, nil
			}
			if key == "[" {
				m.cycleTabPaneFocus(-1)
				return m, nil
			}
			if key == "]" {
				m.cycleTabPaneFocus(1)
				return m, nil
			}
			return m.handleCashflowKey(key)
		default:
			return m.handleJobsKey(key)
		}

	case viewPeopleWorld:
		if key == "tab" {
			if m.ActiveTab == TabSocial {
				m.ActiveTab = TabWorld
			} else {
				m.ActiveTab = TabSocial
			}
			m.FocusedPaneIdx = 0
			m.clearHits()
			m.markActiveTabPanelsSeen()
			return m, nil
		}
		if m.ActiveTab == TabWorld {
			return m.handleWorldKey(key)
		}
		return m.handleSocialKey(key)
	}
	return m, nil
}

func isBloodRelativeRelation(rel string) bool {
	return sim.IsBloodRelativeKind(rel) || rel == kernel.RelInLaw
}

// cycleYouthAllowancePolicy cycles ages 6-17 pocket money stance via CmdSetYouthAllowancePolicy (UP-16).
func (m *Model) cycleYouthAllowancePolicy() {
	if m.client() == nil {
		return
	}
	order := []string{"save", "balanced", "fun_friends", "books_hobbies"}
	cur := m.cachedCharacter().YouthAllowancePolicy
	if cur == "" {
		cur = "balanced"
	}
	next := cycleOptionIndex(order, cur, 1)
	raw, _ := sim.MarshalPayload(sim.SetYouthAllowancePolicyPayload{Policy: next})
	env := kernel.CommandEnvelope{Type: sim.CmdSetYouthAllowancePolicy, Payload: raw}
	if _, err := m.client().Apply(env); err != nil {
		m.SetToast(m.client().FormatCommandError(m.Lang, err), ToastWarning)
		return
	}
	m.syncActiveTimelineHead()
	ch := m.cachedCharacter()
	lbl := ch.YouthAllowancePolicyText
	if lbl == "" {
		lbl = next
	}
	m.SetToast(m.tr("ui.tui.pocket_money_toast")+lbl, ToastSuccess)
}

func (m *Model) handleJobsKey(key string) (tea.Model, tea.Cmd) {
	ch := m.cachedCharacter()
	switch key {
	case "up":
		if m.CareerCursor > 0 {
			m.CareerCursor--
		}
	case "down":
		if m.CareerCursor+1 < len(ch.Careers) {
			m.CareerCursor++
		}
	case "enter":
		if m.CareerCursor < len(ch.Careers) {
			role := ch.Careers[m.CareerCursor]
			if role.MobilityBlocked {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "This physical role is incompatible with your mobility condition.", "Эта физическая работа несовместима с ограничением подвижности.")
				return m, nil
			}
			if role.DegreeBlocked {
				m.StatusMsg = kit.PickLang(m.Lang == "ru",
					fmt.Sprintf("Requires %s.", role.RequiredDegreeText),
					fmt.Sprintf("Требуется диплом: %s.", role.RequiredDegreeText))

				return m, nil
			}
			if role.MajorBlocked {
				m.StatusMsg = kit.PickLang(m.Lang == "ru",
					"Requires a degree in the matching regulated faculty.",
					"Требуется диплом профильного факультета.")

				return m, nil
			}
			if role.LicenseBlocked {
				m.StatusMsg = kit.PickLang(m.Lang == "ru",
					"Requires an active local professional license (press [L] for Licenses & Certs).",
					"Требуется действующая местная лицензия (нажмите [L] — Лицензии и серт.).")

				return m, nil
			}
			raw, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: role.DefID, RemoteTier: role.RemoteTier})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: raw})
		}
	case "s":
		m.OpenLifestyleModal()
		return m, nil
	case "u":
		if ch.SchoolStatus == sim.SchoolStatusNotEnrolled {
			raw, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "night_school"})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: raw})
		}
		if ch.EnrolledDegree != "" {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Already enrolled in an active degree program.", "Вы уже учитесь на дипломной программе.")
			return m, nil
		}
		m.OpenEducationModal()
		return m, nil
	case "h":
		// Open dedicated on-demand Job Search Modal (RTM #44). If search is off & board empty, activate search immediately so vacancies appear.
		if !ch.JobSearchActive && len(ch.Careers) == 0 {
			notSeek := false
			raw, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{
				Active:        true,
				NotSeekingJob: &notSeek,
				TargetTrack:   ch.JobSearchTargetTrack,
				TargetBranch:  ch.JobSearchTargetBranch,
			})
			_, _ = m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: raw})
		}
		m.OpenJobSearchModal()
		return m, nil
	case "l":
		m.OpenCredentialsModal()
		return m, nil
	case "b":
		m.OpenJobSearchModal()
		return m, nil
	case "t", "k":
		m.OpenJobSearchModal()
		return m.handleJobSearchModalKey(key)
	case "r":
		if !ch.Employed {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "You are not currently employed.", "Вы сейчас не трудоустроены.")
			return m, nil
		}
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdResignJob})
	case "n":
		raw, _ := sim.MarshalPayload(sim.NegotiateCOLARaisePayload{})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdNegotiateCOLARaise, Payload: raw})
	case "g":
		raw, _ := sim.MarshalPayload(sim.ManageUnionPayload{Join: !ch.UnionActive})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdManageUnion, Payload: raw})
	case "x":
		if ch.AgeYears < 55 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Retirement is available from age 55.", "Выход на пенсию доступен с 55 лет.")
			return m, nil
		}
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRetire})
	case "p":
		m.OpenRetirementModal()
		return m, nil
	case "y":
		raw, _ := sim.MarshalPayload(sim.PublishPaperPayload{})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdPublishPaper, Payload: raw})
	case "o":
		m.OpenActionsHubCategory(sim.ActionCatWellness)
		return m, nil
	}
	return m, nil
}
