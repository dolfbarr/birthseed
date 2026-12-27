package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/config"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

func (m *Model) Init() tea.Cmd {
	if m.Playing {
		return m.scheduleAutoTick()
	}
	return nil
}

// Update processes resize, live auto-tick playback, debounced previews, mouse clicks/scrolls, and keyboard input.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil
	case autoTickMsg:
		if msg.seq != m.AutoTickSeq || !m.Playing {
			return m, nil
		}
		if m.isModalBlockingClock() {
			if !m.isActorDeceased() {
				m.ResumeAfterModal = true
			}
			m.Playing = false
			return m, nil
		}
		m.AdvanceTurn()
		if !m.Playing || m.isModalBlockingClock() {
			m.Playing = false
			return m, nil
		}
		return m, m.scheduleAutoTick()
	case previewDebounceMsg:
		if msg.seq == m.PreviewSeq && m.PendingCmd != nil {
			prev := m.client().Preview(m.Lang, *m.PendingCmd)
			m.ActivePreview = &prev
		}
		return m, nil
	case tea.MouseMsg:
		return m.handleMouse(msg)
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			m.Quitting = true
			return m, tea.Quit
		}
		if msg.Type == tea.KeyCtrlL {
			m.ToggleLang()
			if m.PendingCmd != nil && m.client() != nil {
				prev := m.client().Preview(m.Lang, *m.PendingCmd)
				m.ActivePreview = &prev
			}
			return m, nil
		}
		if top := m.topModal(); top != nil {
			act := top.HandleKey(msg, m.newModalContext())
			m.reconcileDerivedModals()
			switch act.Kind {
			case kit.ModalQuit:
				m.Quitting = true
				return m, tea.Quit
			case kit.ModalMinimize:
				m.MinimizeActiveModal()
				return m, act.Cmd
			case kit.ModalClose:
				resumeCmd := m.closeModal(top.ID())
				if act.Cmd != nil {
					return m, tea.Batch(act.Cmd, resumeCmd)
				}
				return m, resumeCmd
			default:
				return m, act.Cmd
			}
		}
		if m.NotePromptActive {
			return m.handleNotePromptKeyMsg(msg)
		}
		return m.handleKey(NormalizeKeyForLang(msg, m.Lang))
	}
	return m, nil
}

func (m *Model) isModalBlockingClock() bool {
	m.reconcileDerivedModals()
	if m.ensureStack().HasBlockingClock() || len(m.MinimizedModals) > 0 {
		return true
	}
	st := m.stateSummary()
	if st.HasState {
		if len(st.PendingInterrupts) > 0 && !m.isAutopilotRunningUnpaused() {
			return true
		}
		if st.ActiveActorID != 0 && !st.ActorAlive {
			return true
		}
	}
	return false
}

func (m *Model) scheduleAutoTick() tea.Cmd {
	m.AutoTickSeq++
	seq := m.AutoTickSeq
	idx := kit.ClampInt(m.SpeedIdx, 0, len(speedIntervals)-1)
	return tea.Tick(speedIntervals[idx], func(_ time.Time) tea.Msg {
		return autoTickMsg{seq: seq}
	})
}

// maybeResumeAutoPlay automatically resumes live time progression after a decision modal closes
// whenever playback was running prior to the interruption.
func (m *Model) maybeResumeAutoPlay() tea.Cmd {
	if !m.ResumeAfterModal || m.isModalBlockingClock() || m.isActorDeceased() {
		return nil
	}
	m.ResumeAfterModal = false
	m.Playing = true
	return m.scheduleAutoTick()
}

func (m *Model) isAutopilotRunningUnpaused() bool {
	if !m.activeActorExists() {
		return false
	}
	hud := m.cachedHUD()
	return hud.AutopilotEnabled && hud.AutopilotPausedReasonKey == ""
}

func (m *Model) applyPronounPolicyToActor(policy string) {
	norm := config.Config{PronounPolicy: policy}.Normalized().PronounPolicy
	m.PronounPolicy = norm
	if !m.activeActorExists() {
		return
	}
	ov := m.client().QueryIdentityOverview(m.Lang)
	if ov.PronounPolicy == norm {
		return
	}
	if raw, err := sim.MarshalPayload(sim.SetPronounPolicyPayload{Policy: norm}); err == nil {
		_, _ = m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdSetPronounPolicy, Payload: raw})
	}
}

func (m *Model) applyAutopilotDefaultsToActor() {
	if !m.activeActorExists() {
		return
	}
	if m.AutopilotDefault {
		on := true
		m.applyAutopilotToActor(&on, m.AutopilotPreset, m.AutopilotMilestones, false)
	} else if m.AutopilotPreset != "" || m.AutopilotMilestoneMode != "" {
		m.applyAutopilotToActor(nil, m.AutopilotPreset, m.AutopilotMilestones, false)
	}
}

// ToggleAutopilot arms/disarms Whole-Character Autopilot or resumes from a milestone pause.
func (m *Model) ToggleAutopilot() tea.Cmd {
	if !m.activeActorExists() {
		m.AutopilotDefault = !m.AutopilotDefault
		return nil
	}
	hud := m.cachedHUD()
	if hud.AutopilotEnabled && hud.AutopilotPausedReasonKey != "" {
		if len(m.stateSummary().PendingInterrupts) > 0 {
			m.Playing = false
			m.InterruptCursor = 0
			m.openModal("interrupt")
			return nil
		}
		return m.ResumeAutopilotFromPause()
	}
	next := !hud.AutopilotEnabled
	m.applyAutopilotToActor(&next, m.AutopilotPreset, m.AutopilotMilestones, next)
	ru := m.Lang == "ru"
	if next {
		m.StatusMsg = kit.PickLang(ru, "Autopilot enabled", "Автопилот включён")
		if !m.isActorDeceased() && !m.isModalBlockingClock() {
			m.Playing = true
			return m.scheduleAutoTick()
		}
	} else {
		m.StatusMsg = kit.PickLang(ru, "Autopilot disabled", "Автопилот выключен")
	}
	return nil
}

// ResumeAutopilotFromPause resumes Whole-Character Autopilot after reviewing a paused milestone.
func (m *Model) ResumeAutopilotFromPause() tea.Cmd {
	if !m.activeActorExists() {
		return nil
	}
	on := true
	m.applyAutopilotToActor(&on, m.AutopilotPreset, m.AutopilotMilestones, true)
	m.StatusMsg = ""
	if !m.isActorDeceased() && !m.isModalBlockingClock() {
		m.Playing = true
		return m.scheduleAutoTick()
	}
	return nil
}

// TogglePlay pauses or resumes live automatic time progression.
func (m *Model) TogglePlay() tea.Cmd {
	if len(m.MinimizedModals) > 0 {
		m.Playing = false
		m.ReopenMinimizedModal(0)
		return nil
	}
	m.ResumeAfterModal = false
	st := m.stateSummary()
	if st.HasState {
		hud := m.cachedHUD()
		if hud.AutopilotEnabled && hud.AutopilotPausedReasonKey != "" && len(st.PendingInterrupts) == 0 {
			return m.ResumeAutopilotFromPause()
		}
		if len(st.PendingInterrupts) > 0 && (!hud.AutopilotEnabled || hud.AutopilotPausedReasonKey != "") {
			m.Playing = false
			m.InterruptCursor = 0
			m.openModal("interrupt")
			return nil
		}
	}
	if st.ActiveActorID != 0 && !st.ActorAlive {
		m.Playing = false
		m.openModal("end_screen")
		return nil
	}
	m.Playing = !m.Playing
	if m.Playing {
		return m.scheduleAutoTick()
	}
	m.AutoTickSeq++
	return nil
}

// SetSpeed changes playback speed (0=1x, 1=2x, 2=4x) and reschedules timer if playing.
func (m *Model) SetSpeed(idx int) tea.Cmd {
	m.SpeedIdx = kit.ClampInt(idx, 0, len(speedIntervals)-1)
	if m.Playing {
		return m.scheduleAutoTick()
	}
	return nil
}

// ViewportTier returns the responsive layout tier for the current Width x Height.
func (m *Model) ViewportTier() ViewportTier {
	if m.Width < MinWidth || m.Height < MinHeight {
		return TierTooSmall
	}
	if m.Width < CompactBreakpointW || m.Height < CompactBreakpointH {
		return TierCompact
	}
	return TierWide
}

func (m *Model) normalizedView() topView {
	switch m.ActiveTab {
	case TabDesk:
		return viewLife
	case TabCareer:
		m.MoneySubTab = moneySubJobs
		return viewCareerMoney
	case TabBusiness:
		m.MoneySubTab = moneySubBusiness
		return viewCareerMoney
	case TabMarkets:
		m.MoneySubTab = moneySubMarkets
		return viewCareerMoney
	case TabItems:
		m.MoneySubTab = moneySubItems
		return viewCareerMoney
	case TabCashflow:
		m.MoneySubTab = moneySubCashflow
		return viewCareerMoney
	case TabSocial:
		m.WorldSubTab = worldSubPeople
		return viewPeopleWorld
	case TabWorld:
		m.WorldSubTab = worldSubWorld
		return viewPeopleWorld
	default:
		return viewLife
	}
}

func (m *Model) switchTopView(v topView) {
	m.FocusedPaneIdx = 0
	m.clearHits()
	switch v {
	case viewLife:
		m.ActiveTab = TabDesk
	case viewCareerMoney:
		switch m.MoneySubTab {
		case moneySubBusiness:
			m.ActiveTab = TabBusiness
		case moneySubMarkets:
			m.ActiveTab = TabMarkets
		case moneySubItems:
			m.ActiveTab = TabItems
		case moneySubCashflow:
			m.ActiveTab = TabCashflow
		default:
			m.ActiveTab = TabCareer
		}
	case viewPeopleWorld:
		if m.WorldSubTab == worldSubWorld {
			m.ActiveTab = TabWorld
		} else {
			m.ActiveTab = TabSocial
		}
	}
	m.markActiveTabPanelsSeen()
}

// IsSandboxMode returns true only when the active character was started in Sandbox (Custom Birth) mode.
func (m *Model) IsSandboxMode() bool {
	st := m.stateSummary()
	if !st.HasState {
		return false
	}
	if st.ActiveActorID == 0 {
		return m.LaunchMode == sim.LaunchModeCustomBirth
	}
	return st.IsSandboxMode
}

// handleKey implements the Input Dispatch Stack.
func (m *Model) handleKey(key string) (tea.Model, tea.Cmd) {
	if key == "ctrl+c" {
		m.Quitting = true
		return m, tea.Quit
	}
	if m.resetQuitConfirm(key) {
		return m, nil
	}

	if top := m.topModal(); top != nil {
		// Safety fallback when handleKey is invoked directly in unit tests.
		if top.ID() == "too_small" {
			if key == "q" {
				m.Quitting = true
				return m, tea.Quit
			}
			return m, nil
		}
	}

	// Global shortcuts.
	switch key {
	case "q":
		return m.handleQuitConfirm()
	case "?", "f1":
		m.openModal("help")
		return m, nil
	case "ctrl+l":
		m.ToggleLang()
		return m, nil
	case "f2":
		m.OpenSettingsModal()
		return m, nil
	case "f4":
		m.OpenHallOfFameModal()
		return m, nil
	case "ctrl+n":
		m.OpenNotificationLogModal()
		return m, nil
	case "ctrl+a", "alt+a":
		return m, m.ToggleAutopilot()
	case "/", "\\", "ctrl+p", "ctrl+k":
		m.OpenActionsHub()
		return m, nil
	case "ctrl+g":
		m.OpenGlobalSearch()
		return m, nil
	case "j":
		m.OpenJournalGraph()
		return m, nil
	case "e":
		m.OpenLifeReview()
		return m, nil
	case "i":
		m.ShowDrawer = !m.ShowDrawer
		m.clearHits()
		return m, nil
	case "w":
		m.OpenStatusModal(0)
		return m, nil
	case "pgup":
		m.scrollActiveTabPane(-6)
		return m, nil
	case "pgdown":
		m.scrollActiveTabPane(6)
		return m, nil
	case "home":
		m.scrollActiveTabPane(-9999)
		return m, nil
	case "end":
		m.scrollActiveTabPane(9999)
		return m, nil
	case "esc":
		if m.ShowDrawer {
			m.ShowDrawer = false
			m.clearHits()
			return m, nil
		}
	case "l":
		if m.normalizedView() == viewCareerMoney && m.ActiveTab == TabCareer && m.activeActorExists() && m.cachedHUD().AgeYears >= 18 {
			m.OpenCredentialsModal()
			return m, nil
		}
		m.ToggleLang()
		return m, nil
	case "v":
		if m.normalizedView() == viewCareerMoney && m.ActiveTab == TabBusiness {
			return m.handleBusinessKey("v")
		}
		if m.normalizedView() == viewPeopleWorld && m.ActiveTab == TabSocial {
			return m.handleSocialKey("v")
		}
		if m.ActiveTab == TabWorld {
			return m.handleWorldKey("v")
		}
		m.CycleIconMode()
		return m, nil
	case "!":
		if len(m.MinimizedModals) > 0 {
			m.ReopenMinimizedModal(0)
			return m, nil
		}
		if len(m.stateSummary().PendingInterrupts) > 0 {
			m.Playing = false
			m.InterruptCursor = 0
			m.openModal("interrupt")
		}
		return m, nil
	case "+", "=":
		return m, m.SetSpeed(m.SpeedIdx + 1)
	case "-", "_":
		return m, m.SetSpeed(m.SpeedIdx - 1)
	case ".":
		if len(m.MinimizedModals) > 0 {
			m.Playing = false
			m.ReopenMinimizedModal(0)
			return m, nil
		}
		m.Playing = false
		m.ResumeAfterModal = false
		m.AdvanceTurn()
		return m, nil
	}

	// Space: Play/Pause live clock (or open PendingInterrupt modal if blocked).
	hasIntr := len(m.stateSummary().PendingInterrupts) > 0
	if key == "space" {
		return m, m.TogglePlay()
	}

	// Top-level 3-view navigation (plus 4/5/6 compatibility shortcuts).
	switch key {
	case "1":
		m.ActiveTab = TabDesk
		m.FocusedPaneIdx = 0
		m.clearHits()
		m.markActiveTabPanelsSeen()
		return m, nil
	case "2":
		m.switchTopView(viewCareerMoney)
		return m, nil
	case "3":
		m.switchTopView(viewPeopleWorld)
		return m, nil
	case "4":
		m.ActiveTab = TabBusiness
		m.FocusedPaneIdx = 0
		m.clearHits()
		m.markActiveTabPanelsSeen()
		return m, nil
	case "5":
		m.ActiveTab = TabSocial
		m.FocusedPaneIdx = 0
		m.clearHits()
		m.markActiveTabPanelsSeen()
		return m, nil
	case "6":
		m.ActiveTab = TabWorld
		m.FocusedPaneIdx = 0
		m.clearHits()
		m.markActiveTabPanelsSeen()
		return m, nil
	case "c":
		if m.ActiveTab == TabCashflow || m.ActiveTab == TabItems || m.ActiveTab == TabWorld || m.ActiveTab == TabBusiness || m.ActiveTab == TabSocial {
			return m.handlePaneKey(key, hasIntr)
		}
		m.cycleCadence()
		return m, nil
	case "f":
		if m.ActiveTab == TabItems || m.ActiveTab == TabCashflow || m.ActiveTab == TabBusiness || m.ActiveTab == TabSocial || m.ActiveTab == TabWorld {
			return m.handlePaneKey(key, hasIntr)
		}
		m.cycleFocus()
		return m, nil
	}

	// Layer 5: Focused Pane actions.
	return m.handlePaneKey(key, hasIntr)
}

// CycleIconMode switches live between Unicode, Nerd Fonts, and ASCII visual modes.
func (m *Model) CycleIconMode() {
	switch m.IconMode {
	case IconUnicode:
		m.IconMode = IconNerd
	case IconNerd:
		m.IconMode = IconASCII
	default:
		m.IconMode = IconUnicode
	}
	m.Icons = IconsFor(m.IconMode)
	m.Theme = NewThemeWithOptions(ThemeOptions{
		ASCII:             m.IconMode == IconASCII,
		ForceColorUnicode: m.ForceColorUnicode,
		ColorMode:         m.ColorMode,
		Polarity:          m.ColorPolarity,
	})
	lbl := IconModeLabel(m.IconMode, m.Lang == "ru")
	if m.Lang == "ru" {
		m.SetToast("Стиль иконок: "+lbl, ToastInfo)
	} else {
		m.SetToast("Icon style: "+lbl, ToastInfo)
	}
}

func colorPolarityLabel(pol ColorPolarity, ru bool) string {
	switch pol {
	case PolarityDark:
		return kit.PickLang(ru, "Dark", "Тёмн.")
	case PolarityLight:
		return kit.PickLang(ru, "Light", "Светл.")
	default:
		return kit.PickLang(ru, "Auto", "Авто")
	}
}

// CycleColorPolarity cycles terminal polarity Auto -> Dark -> Light -> Auto and rebuilds the Theme.
func (m *Model) CycleColorPolarity() {
	switch m.ColorPolarity {
	case PolarityAuto:
		m.ColorPolarity = PolarityDark
	case PolarityDark:
		m.ColorPolarity = PolarityLight
	default:
		m.ColorPolarity = PolarityAuto
	}
	m.Theme = NewThemeWithOptions(ThemeOptions{
		ASCII:             m.IconMode == IconASCII,
		ForceColorUnicode: m.ForceColorUnicode,
		ColorMode:         m.ColorMode,
		Polarity:          m.ColorPolarity,
	})
	lbl := colorPolarityLabel(m.ColorPolarity, m.Lang == "ru")
	if m.Lang == "ru" {
		m.SetToast("Тема: "+lbl, ToastInfo)
	} else {
		m.SetToast("Theme: "+lbl, ToastInfo)
	}
}

func (m *Model) isActorDeceased() bool {
	st := m.stateSummary()
	return st.HasState && st.ActiveActorID != 0 && !st.ActorAlive
}
