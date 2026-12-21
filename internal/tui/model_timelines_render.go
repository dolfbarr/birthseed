package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

// OpenPreviewImmediate opens the 3-part Action Preview modal immediately (used in headless tests & screenshots).
func (m *Model) OpenPreviewImmediate(env kernel.CommandEnvelope) {
	m.pauseForModal()
	m.setPaneOffset("preview_body", 0)
	cp := env
	m.PendingCmd = &cp
	prev := m.client().Preview(m.Lang, cp)
	m.ActivePreview = &prev
}

func (m *Model) queuePreview(env kernel.CommandEnvelope) tea.Cmd {
	if m.Playing {
		m.ResumeAfterModal = true
	}
	m.Playing = false
	m.setPaneOffset("preview_body", 0)
	cp := env
	m.PendingCmd = &cp
	prev := m.client().Preview(m.Lang, cp)
	m.ActivePreview = &prev
	m.PreviewSeq++
	seq := m.PreviewSeq
	return tea.Tick(60*time.Millisecond, func(_ time.Time) tea.Msg {
		return previewDebounceMsg{seq: seq}
	})
}

// ToggleLang switches live display language between English ("en") and Russian ("ru") without touching sim state.
func (m *Model) ToggleLang() {
	if m.Lang == "en" {
		m.Lang = "ru"
	} else {
		m.Lang = "en"
	}
	m.StatusMsg = ""
}

// StepOneMonth advances the simulation by 1 atomic month and triggers automatic pauses on Life Events, Age 18, or Death.
func (m *Model) flushReadyDecision() {
	st := m.stateSummary()
	if len(m.DecisionQueue) == 0 || m.isActorDeceased() || len(st.PendingInterrupts) > 0 {
		return
	}
	if m.DecisionQueue[0].RemainingMonths > 0 {
		return
	}
	done := m.DecisionQueue[0]
	m.DecisionQueue = m.DecisionQueue[1:]
	if _, applyErr := m.client().Apply(done.Cmd); applyErr != nil {
		m.StatusMsg = fmt.Sprintf("%s: %s", pickLang(m.Lang == "ru", "Plan skipped", "План пропущен"), m.client().FormatCommandError(m.Lang, applyErr))
	} else {
		lbl := done.TitleEN
		if m.Lang == "ru" && done.TitleRU != "" {
			lbl = done.TitleRU
		}
		m.StatusMsg = fmt.Sprintf("%s: %s", pickLang(m.Lang == "ru", "Completed", "Выполнено"), lbl)
	}
}

func (m *Model) StepOneMonth() {
	m.advanceTicks(1)
}

// AdvanceTurn steps the simulation by active cadence and triggers automatic pauses on Life Events, Age 18, or Death.
func (m *Model) AdvanceTurn() {
	cad := int64(m.stateSummary().Cadence)
	if cad <= 0 {
		cad = 1
	}
	m.advanceTicks(cad)
}

func (m *Model) advanceTicks(n int64) {
	c := m.client()
	if c == nil {
		return
	}
	prevSt := m.stateSummary()
	if n <= 0 {
		n = 1
	}
	prevNW := c.NetWorthUSD(prevSt.ActiveActorID)
	prevHP := prevSt.ActiveHealth
	prevStress := prevSt.ActiveStress
	prevAge := -1
	if prevSt.ActiveActorID != 0 {
		prevAge = prevSt.ActiveAgeYears
	}

	prevTick := prevSt.Tick
	wasPlaying := m.Playing
	res, err := c.Advance(n)
	if err != nil {
		m.Playing = false
		curSt := m.stateSummary()
		if len(curSt.PendingInterrupts) > 0 {
			m.StatusMsg = ""
			if wasPlaying {
				m.ResumeAfterModal = true
			}
			m.InterruptCursor = 0
			m.openModal("interrupt")
		} else {
			m.StatusMsg = c.FormatCommandError(m.Lang, err)
		}
		return
	}
	if res.TicksExecuted > 0 && m.TimelineStore != nil {
		m.cmdSeq++
		advPayload, _ := json.Marshal(struct {
			TicksExecuted int64 `json:"ticks_executed"`
		}{TicksExecuted: res.TicksExecuted})
		m.pendingTurnCmds = append(m.pendingTurnCmds, kernel.CommandEnvelope{
			SeqNo:   m.cmdSeq,
			Tick:    prevTick,
			Type:    "advance",
			Payload: advPayload,
		})
	}

	// Implement scheduled decisions from Planned Queue as realistic months elapse.
	if res.TicksExecuted > 0 && len(m.DecisionQueue) > 0 && !m.isActorDeceased() {
		step := int(res.TicksExecuted)
		m.DecisionQueue[0].RemainingMonths -= step
		m.flushReadyDecision()
	}
	curSt := m.stateSummary()
	if res.TicksExecuted > 0 && !m.isActorDeceased() && len(curSt.PendingInterrupts) == 0 {
		m.runMonthlyAutoInvest()
		curSt = m.stateSummary()
	}

	nextNW := c.NetWorthUSD(curSt.ActiveActorID)
	nextHP := curSt.ActiveHealth
	nextStress := curSt.ActiveStress
	nextAge := prevAge
	alive := true
	if curSt.ActiveActorID != 0 {
		alive = curSt.ActorAlive
		nextAge = curSt.ActiveAgeYears
	}
	m.LastDelta = TurnDelta{
		HasData:      true,
		TicksStepped: res.TicksExecuted,
		NetWorthDiff: nextNW - prevNW,
		HealthDiff:   nextHP - prevHP,
		StressDiff:   nextStress - prevStress,
		NewEvents:    len(res.NewChronicle),
	}
	m.syncActiveTimelineHead()

	if !alive || res.PausedReason == "death" {
		m.Playing = false
		m.ResumeAfterModal = false
		m.MinimizedModals = nil
		m.EndHeirCursor = 0
		m.openModal("end_screen")
		return
	}
	hud := m.cachedHUD()
	if res.PausedByMilestone {
		m.Playing = false
		m.ResumeAfterModal = false
		if hud.AutopilotPausedNote != "" {
			m.StatusMsg = hud.AutopilotPausedNote
		} else if res.AutopilotPausedReasonKey != "" {
			if note := c.RenderAutopilotPausedNote(m.Lang, res.AutopilotPausedReasonKey); note != "" {
				m.StatusMsg = note
			} else {
				m.StatusMsg = res.AutopilotPausedNote
			}
		} else if res.AutopilotPausedNote != "" {
			m.StatusMsg = res.AutopilotPausedNote
		}
		if len(curSt.PendingInterrupts) > 0 {
			m.InterruptCursor = 0
			m.openModal("interrupt")
		}
		return
	}
	if res.PausedReason == "coming_of_age" || (prevAge >= 0 && prevAge < 18 && nextAge >= 18 && !hud.AutopilotEnabled) {
		m.Playing = false
		m.StatusMsg = pickLang(m.Lang == "ru", "Turned 18 — Career & Money unlocked!", "Исполнилось 18 лет — открыты Карьера и финансы!")
	}
	if (res.PausedByInterrupt || res.PausedReason == "interrupt") && len(curSt.PendingInterrupts) > 0 {
		if wasPlaying {
			m.ResumeAfterModal = true
		}
		m.Playing = false
		m.InterruptCursor = 0
		m.openModal("interrupt")
		return
	}
	// Present brand-new Opportunities automatically as decision modals (just like Life Events).
	if (res.PausedReason == "opportunity" || nextAge >= 18) && len(curSt.Opportunities) > 0 && m.ActiveOppID == "" && !m.HasModal("end_screen") && !hud.AutopilotEnabled {
		if m.SeenOppIDs == nil {
			m.SeenOppIDs = make(map[string]bool)
		}
		for _, o := range curSt.Opportunities {
			if !m.SeenOppIDs[o.ID] {
				m.SeenOppIDs[o.ID] = true
				m.OpenOpportunityModal(o.ID)
				if wasPlaying {
					m.ResumeAfterModal = true
				}
				break
			}
		}
	}
}

func (m *Model) initRootTimelineBranch() {
	c := m.client()
	st := m.stateSummary()
	if c == nil || !st.HasState {
		return
	}
	if m.snapCache == nil {
		m.snapCache = newSnapshotCache(defaultSnapshotCacheMaxBytes)
	}
	m.snapCache.Clear()
	m.pendingTurnCmds = nil
	m.diffCache = nil
	m.cmdSeq = 0

	rootID := "main"
	curTick := st.Tick
	raw, err := c.EncodeSnapshot()
	var gz []byte
	if err == nil && len(raw) > 0 {
		gz, _ = sim.CompressSnapshot(raw)
	}
	if m.TimelineStore != nil && st.ActiveActorID != 0 {
		ctx := context.Background()
		if _, gErr := m.TimelineStore.GetTimeline(ctx, rootID); gErr == nil {
			rootID = fmt.Sprintf("main-%d-%d", m.Seed, time.Now().UTC().UnixNano())
		}
		if err := m.TimelineStore.CreateTimeline(ctx, sim.TimelineMeta{
			ID:           rootID,
			Name:         "main",
			HeadTick:     curTick,
			HeadChronSeq: st.ChronSeqCounter,
			Seed:         m.Seed,
			PackSimHash:  st.PackSimHash,
			Packs:        st.PackOrder,
		}, raw); err == nil {
			c.AttachTimelineArchive(m.TimelineStore, rootID)
		}
	}
	m.Timelines = []TimelineBranch{{
		ID:               rootID,
		Name:             "main",
		HeadTick:         curTick,
		HeadChronSeq:     st.ChronSeqCounter,
		LastKeyframeTick: curTick,
		SnapshotGZ:       gz,
	}}
	m.ActiveTimelineID = rootID
	if len(gz) > 0 {
		m.snapCache.Put(rootID, curTick, gz)
	}
}

// ForkTimeline creates an O(1) snapshot branch at the current tick (strictly restricted to Sandbox mode!).
func (m *Model) ForkTimeline() {
	if m.stateSummary().IronmanMode {
		m.SetToast(m.tr("ui.ironman.locked"), ToastWarning)
		return
	}
	if !m.IsSandboxMode() {
		m.StatusMsg = m.tr("ui.sandbox_only")
		return
	}
	m.syncActiveTimelineHeadWithSnapshot()
	var parent *TimelineBranch
	for i := range m.Timelines {
		if m.Timelines[i].ID == m.ActiveTimelineID {
			parent = &m.Timelines[i]
			break
		}
	}
	if parent == nil || len(parent.SnapshotGZ) == 0 {
		return
	}
	curTick := m.stateSummary().Tick
	nextNum := len(m.Timelines)
	id := fmt.Sprintf("fork-%d", nextNum)
	name := id
	if m.TimelineStore != nil {
		ctx := context.Background()
		if _, gErr := m.TimelineStore.GetTimeline(ctx, id); gErr == nil {
			id = fmt.Sprintf("%s-%s-%d", parent.ID, name, time.Now().UTC().UnixNano())
		}
		rawFork, err := sim.DecompressSnapshot(parent.SnapshotGZ)
		if err != nil {
			m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
			return
		}
		if _, err := m.TimelineStore.ForkTimeline(ctx, parent.ID, id, name, curTick, parent.HeadSeq, parent.HeadChronSeq, rawFork); err != nil {
			m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
			return
		}
		m.client().AttachTimelineArchive(m.TimelineStore, id)
	}
	m.Timelines = append(m.Timelines, TimelineBranch{
		ID:               id,
		Name:             name,
		ParentID:         parent.ID,
		ForkTick:         curTick,
		HeadTick:         curTick,
		HeadSeq:          parent.HeadSeq,
		HeadChronSeq:     parent.HeadChronSeq,
		LastKeyframeTick: curTick,
		SnapshotGZ:       parent.SnapshotGZ,
	})
	if m.snapCache != nil {
		m.snapCache.Put(id, curTick, parent.SnapshotGZ)
	}
	m.diffCache = nil
	m.ActiveTimelineID = id
	m.StatusMsg = pickLang(m.Lang == "ru", "Forked timeline: "+name, "Создана ветка: "+name)
}

// SwitchNextTimeline cycles to the next Sandbox timeline branch and loads its snapshot cleanly.
func (m *Model) SwitchNextTimeline() {
	if m.stateSummary().IronmanMode {
		m.SetToast(m.tr("ui.ironman.locked"), ToastWarning)
		return
	}
	if !m.IsSandboxMode() {
		m.StatusMsg = m.tr("ui.sandbox_only")
		return
	}
	if len(m.Timelines) <= 1 {
		return
	}
	m.syncActiveTimelineHeadWithSnapshot()
	idx := 0
	for i, tl := range m.Timelines {
		if tl.ID == m.ActiveTimelineID {
			idx = (i + 1) % len(m.Timelines)
			break
		}
	}
	target := m.Timelines[idx]
	raw, err := sim.DecompressSnapshot(target.SnapshotGZ)
	if err != nil {
		m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
		return
	}
	if _, err := m.client().LoadSnapshot(raw); err != nil {
		m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
		return
	}
	if m.TimelineStore != nil {
		m.client().AttachTimelineArchive(m.TimelineStore, target.ID)
	}
	m.diffCache = nil
	m.ActiveTimelineID = target.ID
	m.MinimizedModals = nil
	m.StatusMsg = pickLang(m.Lang == "ru", "Switched timeline: "+target.Name, "Активная ветка: "+target.Name)
}

func (m *Model) syncActiveTimelineHead() {
	m.syncActiveTimelineHeadInternal(false)
}

func (m *Model) syncActiveTimelineHeadWithSnapshot() {
	m.syncActiveTimelineHeadInternal(true)
}

func (m *Model) syncActiveTimelineHeadInternal(forceSnapshot bool) {
	c := m.client()
	st := m.stateSummary()
	if c == nil || !st.HasState {
		return
	}
	curTick := st.Tick
	for i := range m.Timelines {
		if m.Timelines[i].ID == m.ActiveTimelineID {
			tl := &m.Timelines[i]
			prevHeadTick := tl.HeadTick
			prevChronSeq := tl.HeadChronSeq
			tl.HeadTick = curTick
			tl.HeadSeq = m.cmdSeq
			tl.HeadChronSeq = st.ChronSeqCounter
			m.diffCache = nil

			needKeyframe := m.TimelineStore != nil && curTick-tl.LastKeyframeTick >= 60
			needMemorySnap := m.TimelineStore == nil && (len(tl.SnapshotGZ) == 0 || curTick-tl.LastKeyframeTick >= 12)
			var raw []byte
			if forceSnapshot || needKeyframe || needMemorySnap {
				var err error
				raw, err = c.EncodeSnapshot()
				if err == nil {
					if forceSnapshot || needMemorySnap {
						if gz, gErr := sim.CompressSnapshot(raw); gErr == nil {
							tl.SnapshotGZ = gz
							if m.snapCache == nil {
								m.snapCache = newSnapshotCache(defaultSnapshotCacheMaxBytes)
							}
							m.snapCache.Put(tl.ID, curTick, gz)
						}
					}
					if needMemorySnap {
						tl.LastKeyframeTick = curTick
					}
				}
			}

			if m.TimelineStore != nil {
				newChron := c.StateChronicleSince(prevChronSeq)
				var telemetry []sim.TelemetryPoint
				if curTick > prevHeadTick && st.ActiveActorID != 0 {
					nw := c.NetWorthUSD(st.ActiveActorID)
					telemetry = append(telemetry, sim.TelemetryPoint{
						Tick:     curTick,
						EntityID: st.ActiveActorID,
						Metric:   "net_worth_usd",
						Value:    float64(nw),
					})
				}
				cmds := m.pendingTurnCmds
				m.pendingTurnCmds = nil
				ctx := context.Background()
				if err := m.TimelineStore.RecordTurn(ctx, tl.ID, sim.TurnBatch{
					HeadTick:     curTick,
					HeadSeq:      tl.HeadSeq,
					HeadChronSeq: tl.HeadChronSeq,
					Commands:     cmds,
					NewChronicle: newChron,
					Telemetry:    telemetry,
				}); err == nil && st.MaxChronicle == 0 {
					c.PruneArchivedPersonalChronicle(200)
				}
				if needKeyframe && len(raw) > 0 {
					tl.LastKeyframeTick = curTick
					m.TimelineStore.SaveKeyframeAsync(tl.ID, curTick, tl.HeadSeq, raw)
				}
			}
			return
		}
	}
}

func (m *Model) cycleCadence() {
	var next string
	switch m.stateSummary().Cadence {
	case kernel.CadenceMonthly:
		next = "3m"
	case kernel.CadenceQuarterly:
		next = "12m"
	default:
		next = "1m"
	}
	raw, _ := sim.MarshalPayload(sim.SetCadencePayload{Cadence: next})
	if _, err := m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdSetCadence, Payload: raw}); err == nil {
		switch next {
		case "1m":
			m.StatusMsg = pickLang(m.Lang == "ru", "Turn cadence: 1m (Monthly)", "Темп хода: 1м (Ежемесячно)")
		case "3m":
			m.StatusMsg = pickLang(m.Lang == "ru", "Turn cadence: 3m (Quarterly)", "Темп хода: 3м (Поквартально)")
		case "12m":
			m.StatusMsg = pickLang(m.Lang == "ru", "Turn cadence: 12m (Annual)", "Темп хода: 12м (Ежегодно)")
		}
	}
}

func (m *Model) setFocusDirect(f kernel.FocusMode) {
	raw, _ := sim.MarshalPayload(sim.SetFocusPayload{Focus: f})
	_, _ = m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdSetFocus, Payload: raw})
}

func (m *Model) cycleFocus() {
	order := []kernel.FocusMode{
		kernel.FocusRecover,
		kernel.FocusUpskill,
		kernel.FocusNetwork,
		kernel.FocusGrindCareer,
		kernel.FocusScoutDeals,
	}
	next := order[0]
	curFocus := m.stateSummary().Focus
	for i, f := range order {
		if f == curFocus {
			next = order[(i+1)%len(order)]
			break
		}
	}
	m.setFocusDirect(next)
}

func (m *Model) marketBuyPresetLabel(ru bool) string {
	switch m.MarketBuyPresetIdx {
	case 1:
		return "5"
	case 2:
		return "10"
	case 3:
		return pickLang(ru, "25% Cash", "25% нал.")
	case 4:
		return pickLang(ru, "50% Cash", "50% нал.")
	default:
		return "1"
	}
}

func (m *Model) marketBuyQty(eq sim.EquityRow, hud sim.HUDView) int64 {
	switch m.MarketBuyPresetIdx {
	case 1:
		return 5
	case 2:
		return 10
	case 3, 4:
		if eq.Price <= 0 || hud.CashLocal <= 0 {
			return 1
		}
		pct := kernel.Amount(25)
		if m.MarketBuyPresetIdx == 4 {
			pct = 50
		}
		budgetLocal := (hud.CashLocal * pct) / 100
		budgetAsset := convertLocalMinorAmount(budgetLocal, hud.CashCurrency, eq.Currency, m.fxRatesMap())
		qty := int64(budgetAsset / eq.Price)
		if qty < 1 {
			return 1
		}
		return qty
	default:
		return 1
	}
}

func nextLifestyle(cur string) string {
	switch cur {
	case sim.LifestyleFrugal:
		return sim.LifestyleModest
	case sim.LifestyleModest:
		return sim.LifestyleComfortable
	case sim.LifestyleComfortable:
		return sim.LifestyleLuxury
	case sim.LifestyleLuxury:
		return sim.LifestyleUltra
	default:
		return sim.LifestyleFrugal
	}
}

// View renders the complete viewport strictly clamped to Width x Height cells.
func (m *Model) View() string {
	if m.Quitting {
		return ""
	}
	return m.RenderFrame()
}

// RenderFrame renders the active TUI screen deterministically for live terminals, layout tests, and tuishot PNG captures.
func (m *Model) RenderFrame() string {
	w, h := m.Width, m.Height
	finish := func(frame string) string {
		if m.Theme.ASCII {
			frame = kit.SanitizeASCIIFrame(frame)
		}
		return m.Theme.ClampFrame(frame, w, h)
	}
	if top := m.topModal(); top != nil {
		return finish(top.Render(w, h, &kit.RenderContext{
			Width:  w,
			Height: h,
			Lang:   m.Lang,
			Theme:  m.Theme,
			Icons:  m.Icons,
			Panes:  m.ensureTracker(),
			Toast:  m.effectiveToast(),
		}))
	}

	m.clearHits()
	tier := m.ViewportTier()
	compact := tier == TierCompact
	hud := m.cachedHUD()
	hudStr := m.RenderHUD(hud, w) // 3 lines (Y=0..2)
	bodyH := h - 4                // 3 HUD lines + 1 footer line
	if bodyH < 10 {
		bodyH = 10
	}

	mainW := w
	drawerW := 0
	if m.ShowDrawer && !compact {
		drawerW = 33
		if w < 116 {
			drawerW = 28
		}
		mainW = w - drawerW - 1
	}
	bodyCompact := compact || mainW < CompactBreakpointW
	deskCompact := compact || mainW < 80

	var body string
	switch m.normalizedView() {
	case viewLife:
		body = m.RenderLifeView(hud, mainW, bodyH, deskCompact)
	case viewCareerMoney:
		body = m.RenderCareerMoneyView(hud, mainW, bodyH, bodyCompact)
	case viewPeopleWorld:
		body = m.RenderPeopleWorldView(hud, mainW, bodyH, bodyCompact)
	}

	if drawerW > 0 {
		drawer := m.RenderInspectDrawerDocked(drawerW, bodyH)
		dInnerH := maxInt(bodyH-2, 6)
		dPaneH := maxInt(dInnerH-4, 2)
		m.registerPaneRect("inspect_drawer", mainW+3, 7, w-3, 6+dPaneH, m.maxOffsetForPane("inspect_drawer"))
		body = lipgloss.JoinHorizontal(lipgloss.Top, body, " ", drawer)
	}

	footerKey := "ui.footer.hints"
	if compact || m.Width < 112 {
		footerKey = "ui.footer.hints_compact"
	}
	footerHintsRaw := m.tr(footerKey)
	verRaw := "v" + sim.SimVersion
	verTag := m.Theme.Muted.Render(verRaw)
	footerRight := verTag
	availHintsW := maxInt(w-ansi.StringWidth(verRaw)-2, 0)

	if toast := m.effectiveToast(); !toast.IsEmpty() {
		maxToastW := maxInt(w/2-2, 24)
		if maxToastW > maxInt(w-ansi.StringWidth(verRaw)-4, 10) {
			maxToastW = maxInt(w-ansi.StringWidth(verRaw)-4, 10)
		}
		renderedToast := toast.Render(maxToastW, m.Theme)
		footerRight = renderedToast + "  " + verTag
		availHintsW = maxInt(w-ansi.StringWidth(footerRight)-2, 0)
	}
	if footerKey == "ui.footer.hints" && ansi.StringWidth(footerHintsRaw) > availHintsW {
		footerHintsRaw = m.tr("ui.footer.hints_compact")
	}
	if ansi.StringWidth(footerHintsRaw) > availHintsW {
		ultraHints := "[Space] · [.] · [/] · [F2] · [?]"
		if ansi.StringWidth(ultraHints) > availHintsW {
			ultraHints = "[.] [/] [F2] [?]"
		}
		footerHintsRaw = ultraHints
	}

	trimmedHints := TruncateTail(footerHintsRaw, availHintsW, m.Theme.ASCII)
	footerLeft := m.Theme.Footer.Render(trimmedHints)
	hintSegEnd := func(idx int, fallbackW int) int {
		if sep := strings.Index(footerHintsRaw[idx:], " ·"); sep > 0 {
			return ansi.StringWidth(footerHintsRaw[:idx+sep]) - 1
		}
		fx1 := ansi.StringWidth(footerHintsRaw[:idx])
		return minInt(fx1+fallbackW, w-1)
	}
	if actIdx := strings.Index(footerHintsRaw, "[/]"); actIdx >= 0 {
		fx1 := ansi.StringWidth(footerHintsRaw[:actIdx])
		fx2 := minInt(hintSegEnd(actIdx, 12), availHintsW-1)
		if fx1 < availHintsW && fx2 >= fx1 {
			m.addHit(fx1, h-1, fx2, h-1, func(mod *Model) tea.Cmd {
				mod.OpenActionsHub()
				return nil
			})
		}
	}
	if f2Idx := strings.Index(footerHintsRaw, "[F2]"); f2Idx >= 0 {
		fx1 := ansi.StringWidth(footerHintsRaw[:f2Idx])
		fx2 := minInt(hintSegEnd(f2Idx, 14), availHintsW-1)
		if fx1 < availHintsW && fx2 >= fx1 {
			m.addHit(fx1, h-1, fx2, h-1, func(mod *Model) tea.Cmd {
				mod.OpenSettingsModal()
				return nil
			})
		}
	}
	footer := m.Theme.PaintChromeLine(m.Theme.JoinLeftRight(footerLeft, footerRight, w), w)

	return finish(strings.Join([]string{hudStr, body, footer}, "\n"))
}
