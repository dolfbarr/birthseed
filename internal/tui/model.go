package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/sim/wire"
)

// Tab enumerates the 6 primary TUI views.
type Tab int

const (
	TabDesk Tab = iota
	TabMarkets
	TabCareer
	TabBusiness
	TabSocial
	TabWorld
)

// ViewportTier classifies terminal geometry across the 3-tier responsive reflow spec:
// TierTooSmall (<80x24), TierCompact (80x24..99x29 single-column stacked), TierWide (>=100x30 2-col + side drawer).
type ViewportTier int

const (
	TierTooSmall ViewportTier = iota
	TierCompact
	TierWide
)

const (
	MinWidth           = 80
	MinHeight          = 24
	CompactBreakpointW = 100
	CompactBreakpointH = 30
)

// TimelineBranch stores in-memory branch metadata + snapshot history for instant TUI timeline forking/switching/diffing.
type TimelineBranch struct {
	ID       string
	Name     string
	ParentID string
	ForkTick kernel.Tick
	HeadTick kernel.Tick
	Snapshot []byte
	History  map[kernel.Tick][]byte
}

// Options configures TUI Model construction.
type Options struct {
	Lang              string
	ASCII             bool
	ForceColorUnicode bool
	Width             int
	Height            int
	StartOnFork       bool
	Seed              uint64
}

type previewDebounceMsg struct {
	seq uint64
}

// Model is the Bubble Tea TUI model adhering to the strict Input Dispatch Stack:
// Modal > Fullscreen Gate > PendingInterrupt Lock > Overlay > Focused Pane > Global Nav.
type Model struct {
	Engine *sim.Engine
	Theme  Theme
	Lang   string
	Seed   uint64
	Width  int
	Height int

	ShowLaunchFork   bool
	LaunchMode       string
	LaunchCityCursor int

	ActiveTab       Tab
	DeskCursor      int
	MarketCursor    int
	BondCursor      int
	CareerCursor    int
	BizCursor       int
	BizSectorCursor int
	SocialCursor    int
	CityCursor      int

	ShowHelp           bool
	ShowDrawer         bool
	ShowPalette        bool
	PaletteQuery       string
	PaletteCursor      int
	ShowGlobalSearch   bool
	GlobalSearchQuery  string
	GlobalSearchCursor int
	ShowInterrupt      bool
	InterruptCursor    int
	ShowDiff           bool
	DiffLatestHeads    bool
	DiffBranchA        string
	DiffBranchB        string
	ShowLifeReview     bool
	LifeReviewScroll   int

	PendingCmd    *kernel.CommandEnvelope
	ActivePreview *wire.ActionPreviewDTO
	PreviewSeq    uint64

	LastDelta        TurnDelta
	StatusMsg        string
	Quitting         bool
	Timelines        []TimelineBranch
	ActiveTimelineID string
}

// NewModel builds a TUI Model bound to an existing sim.Engine.
func NewModel(eng *sim.Engine, opts Options) *Model {
	lang := opts.Lang
	if lang != "ru" {
		lang = "en"
	}
	w, h := opts.Width, opts.Height
	if w <= 0 {
		w = 120
	}
	if h <= 0 {
		h = 36
	}
	seed := opts.Seed
	if seed == 0 && eng != nil {
		seed = eng.State.Seed
	}
	m := &Model{
		Engine:           eng,
		Theme:            NewTheme(opts.ASCII, opts.ForceColorUnicode),
		Lang:             lang,
		Seed:             seed,
		Width:            w,
		Height:           h,
		ShowLaunchFork:   opts.StartOnFork || (eng != nil && eng.State.ActiveActorID == 0),
		LaunchMode:       modern.LaunchModeTrueRandom Birth,
		ActiveTab:        TabDesk,
		ActiveTimelineID: "main",
	}
	if eng != nil {
		snap, _ := eng.EncodeSnapshot()
		m.Timelines = []TimelineBranch{{
			ID:       "main",
			Name:     "main",
			HeadTick: eng.State.Clock.Tick,
			Snapshot: snap,
			History:  map[kernel.Tick][]byte{eng.State.Clock.Tick: snap},
		}}
	}
	return m
}

func (m *Model) Init() tea.Cmd { return nil }

// Update processes resize, debounced preview evaluation, and normalized keyboard input.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil
	case previewDebounceMsg:
		if msg.seq == m.PreviewSeq && m.PendingCmd != nil {
			prev := m.Engine.Preview(m.Lang, *m.PendingCmd)
			m.ActivePreview = &prev
		}
		return m, nil
	case tea.KeyMsg:
		// Layer 1 TextInput traps: Command Palette & Global City Search capture raw Unicode/Cyrillic runes first.
		if m.ShowPalette {
			return m.handlePaletteKey(msg)
		}
		if m.ShowGlobalSearch {
			return m.handleGlobalSearchKey(msg)
		}
		return m.handleKey(NormalizeKey(msg))
	}
	return m, nil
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

// handleKey implements the strict 6-layer Input Dispatch Stack.
func (m *Model) handleKey(key string) (tea.Model, tea.Cmd) {
	if key == "ctrl+c" {
		m.Quitting = true
		return m, tea.Quit
	}

	// Layer 1: Active Modals (Action Preview / Pending Interrupt choice dialog).
	if m.ActivePreview != nil || m.PendingCmd != nil {
		return m.handlePreviewModalKey(key)
	}
	if m.ShowInterrupt && len(m.Engine.State.PendingInterrupts) > 0 {
		return m.handleInterruptModalKey(key)
	}

	// Layer 2: Fullscreen Gates (TooSmall <80x24 guard / Coming-of-Age Launch Fork).
	if m.ViewportTier() == TierTooSmall {
		if key == "q" {
			m.Quitting = true
			return m, tea.Quit
		}
		return m, nil
	}
	if m.ShowLaunchFork {
		return m.handleLaunchForkKey(key)
	}

	// Layer 3: Overlays ([?] / F1 Help, [D] Timeline Diff, [E] Life Review, Compact [i] Drawer).
	if m.ShowHelp {
		if key == "?" || key == "f1" || key == "esc" || key == "enter" {
			m.ShowHelp = false
		}
		return m, nil
	}
	if m.ShowDiff {
		return m.handleDiffModalKey(key)
	}
	if m.ShowLifeReview {
		return m.handleLifeReviewModalKey(key)
	}
	if m.ShowDrawer && m.ViewportTier() == TierCompact {
		switch key {
		case "esc", "i":
			m.ShowDrawer = false
		case "l":
			m.ToggleLang()
		}
		return m, nil
	}

	// Global help / inspect / language / quit shortcuts.
	switch key {
	case "q":
		m.Quitting = true
		return m, tea.Quit
	case "?", "f1":
		m.ShowHelp = true
		return m, nil
	case "/", "ctrl+p", "ctrl+k":
		m.OpenPalette()
		return m, nil
	case "i":
		m.ShowDrawer = !m.ShowDrawer
		return m, nil
	case "esc":
		if m.ShowDrawer {
			m.ShowDrawer = false
			return m, nil
		}
	case "l":
		m.ToggleLang()
		return m, nil
	case "!":
		if len(m.Engine.State.PendingInterrupts) > 0 {
			m.ShowInterrupt = true
			m.InterruptCursor = 0
		}
		return m, nil
	}

	// Layer 4: PendingInterrupt Lock — Space opens the blocking FIFO interrupt instead of advancing,
	// and Desk Opportunities cannot be accepted until resolved!
	hasIntr := len(m.Engine.State.PendingInterrupts) > 0
	if key == "space" {
		if hasIntr {
			m.ShowInterrupt = true
			m.InterruptCursor = 0
			return m, nil
		}
		m.AdvanceTurn()
		return m, nil
	}

	// Global Navigation (Tabs 1-6, Cadence, Focus).
	switch key {
	case "1":
		m.ActiveTab = TabDesk
		return m, nil
	case "2":
		m.ActiveTab = TabMarkets
		return m, nil
	case "3":
		m.ActiveTab = TabCareer
		return m, nil
	case "4":
		m.ActiveTab = TabBusiness
		return m, nil
	case "5":
		m.ActiveTab = TabSocial
		return m, nil
	case "6":
		m.ActiveTab = TabWorld
		return m, nil
	case "c":
		m.cycleCadence()
		return m, nil
	case "f":
		m.cycleFocus()
		return m, nil
	}

	// Layer 5: Focused Pane actions.
	return m.handlePaneKey(key, hasIntr)
}

func (m *Model) handlePreviewModalKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		m.PendingCmd = nil
		m.ActivePreview = nil
		return m, nil
	case "enter":
		if m.PendingCmd != nil {
			// Ensure preview is materialized even if user hit Enter faster than debounce window.
			if m.ActivePreview == nil {
				prev := m.Engine.Preview(m.Lang, *m.PendingCmd)
				m.ActivePreview = &prev
			}
			if m.ActivePreview.Valid {
				if _, err := m.Engine.Apply(*m.PendingCmd); err != nil {
					m.StatusMsg = err.Error()
				} else {
					m.StatusMsg = "OK: " + m.PendingCmd.Type
					m.syncActiveTimelineHead()
				}
			}
		}
		m.PendingCmd = nil
		m.ActivePreview = nil
		return m, nil
	case "l":
		m.ToggleLang()
		if m.PendingCmd != nil {
			prev := m.Engine.Preview(m.Lang, *m.PendingCmd)
			m.ActivePreview = &prev
		}
	}
	return m, nil
}

func (m *Model) handleInterruptModalKey(key string) (tea.Model, tea.Cmd) {
	intr := m.Engine.State.PendingInterrupts[0]
	n := len(intr.Choices)
	switch key {
	case "esc":
		m.ShowInterrupt = false
		return m, nil
	case "up", "k":
		if m.InterruptCursor > 0 {
			m.InterruptCursor--
		}
	case "down", "j":
		if m.InterruptCursor+1 < n {
			m.InterruptCursor++
		}
	case "enter":
		choiceID := ""
		if n > 0 && m.InterruptCursor < n {
			choiceID = intr.Choices[m.InterruptCursor].ID
		}
		raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choiceID})
		if _, err := m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
			m.StatusMsg = err.Error()
		} else {
			m.ShowInterrupt = len(m.Engine.State.PendingInterrupts) > 0
			m.InterruptCursor = 0
			m.syncActiveTimelineHead()
		}
	case "l":
		m.ToggleLang()
	}
	return m, nil
}

func (m *Model) handleLaunchForkKey(key string) (tea.Model, tea.Cmd) {
	world := m.Engine.QueryWorld(m.Lang)
	switch key {
	case "q":
		m.Quitting = true
		return m, tea.Quit
	case "l":
		m.ToggleLang()
	case "tab", "shift+tab":
		if m.LaunchMode == modern.LaunchModeTrueRandom Birth {
			m.LaunchMode = modern.LaunchModeCustomSandbox
		} else {
			m.LaunchMode = modern.LaunchModeTrueRandom Birth
		}
	case "up", "k":
		if m.LaunchCityCursor > 0 {
			m.LaunchCityCursor--
		}
	case "down", "j":
		if m.LaunchCityCursor+1 < len(world.Cities) {
			m.LaunchCityCursor++
		}
	case "r":
		m.Seed++
		if nextEng, err := sim.NewModernEngine(m.Seed, m.Engine.State.Clock.Cadence); err == nil {
			m.Engine = nextEng
		}
	case "enter":
		opts := sim.DefaultLaunchOptions()
		opts.Mode = m.LaunchMode
		if m.LaunchMode == modern.LaunchModeCustomSandbox && m.LaunchCityCursor < len(world.Cities) {
			ci := world.Cities[m.LaunchCityCursor]
			opts.CityDefID = ci.DefID
			opts.CountryISO3 = ci.CountryISO3
			opts.StartingCashUSD = 5_000_000 // $50,000 custom starter capital
		}
		if _, err := m.Engine.SpawnCharacter(opts); err != nil {
			m.StatusMsg = err.Error()
		} else {
			m.ShowLaunchFork = false
			m.syncActiveTimelineHead()
		}
	}
	return m, nil
}

func (m *Model) handlePaneKey(key string, hasIntr bool) (tea.Model, tea.Cmd) {
	switch m.ActiveTab {
	case TabDesk:
		opps := m.Engine.State.Opportunities
		switch key {
		case "up", "k":
			if m.DeskCursor > 0 {
				m.DeskCursor--
			}
		case "down", "j":
			if m.DeskCursor+1 < len(opps) {
				m.DeskCursor++
			}
		case "enter":
			if hasIntr {
				m.ShowInterrupt = true
				m.InterruptCursor = 0
				return m, nil
			}
			if m.DeskCursor < len(opps) {
				raw, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: opps[m.DeskCursor].ID})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: raw})
			}
		case "p":
			if !hasIntr && m.DeskCursor < len(opps) {
				raw, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: opps[m.DeskCursor].ID})
				if _, err := m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdPinOpportunity, Payload: raw}); err != nil {
					m.StatusMsg = err.Error()
				}
			}
		}

	case TabMarkets:
		mkts := m.Engine.QueryMarkets(m.Lang, 0, 36)
		switch key {
		case "up", "k":
			if m.MarketCursor > 0 {
				m.MarketCursor--
			}
		case "down", "j":
			if m.MarketCursor+1 < len(mkts.Equities) {
				m.MarketCursor++
			}
		case "b":
			if m.MarketCursor < len(mkts.Equities) {
				raw, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: mkts.Equities[m.MarketCursor].MarketID, Qty: 1})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: raw})
			}
		case "s":
			if m.MarketCursor < len(mkts.Equities) {
				raw, _ := sim.MarshalPayload(sim.SellAssetPayload{MarketID: mkts.Equities[m.MarketCursor].MarketID, Qty: 1})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSellAsset, Payload: raw})
			}
		case "o":
			if m.BondCursor < len(mkts.Bonds) {
				raw, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: mkts.Bonds[m.BondCursor].CountryID, Principal: 100_000})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: raw})
			}
		}

	case TabCareer:
		ch := m.Engine.QueryCharacter(m.Lang)
		switch key {
		case "up", "k":
			if m.CareerCursor > 0 {
				m.CareerCursor--
			}
		case "down", "j":
			if m.CareerCursor+1 < len(ch.Careers) {
				m.CareerCursor++
			}
		case "enter":
			if m.CareerCursor < len(ch.Careers) {
				role := ch.Careers[m.CareerCursor]
				raw, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: role.DefID, RemoteTier: role.RemoteTier})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: raw})
			}
		case "s":
			nextTier := nextLifestyle(ch.LifestyleTier)
			raw, _ := sim.MarshalPayload(sim.SetLifestylePayload{Tier: nextTier})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetLifestyle, Payload: raw})
		case "b":
			raw, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_laptop"})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: raw})
		case "x":
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRetire})
		}

	case TabBusiness:
		bizList := m.Engine.QueryBusinesses(m.Lang)
		sectors := m.Engine.Bundle.SectorList()
		switch key {
		case "up", "k":
			if len(bizList) > 0 && m.BizCursor > 0 {
				m.BizCursor--
			} else if len(bizList) == 0 && m.BizSectorCursor > 0 {
				m.BizSectorCursor--
			}
		case "down", "j":
			if len(bizList) > 0 && m.BizCursor+1 < len(bizList) {
				m.BizCursor++
			} else if len(bizList) == 0 && m.BizSectorCursor+1 < len(sectors) {
				m.BizSectorCursor++
			}
		case "left":
			if m.BizSectorCursor > 0 {
				m.BizSectorCursor--
			}
		case "right":
			if m.BizSectorCursor+1 < len(sectors) {
				m.BizSectorCursor++
			}
		case "n":
			if m.BizSectorCursor < len(sectors) {
				seedCap := kernel.Amount(3_000_000)
				if actor := m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID); actor != nil {
					if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, m.Engine.Components, modern.CompPerson); ok {
						if cityEnt := m.Engine.State.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
							if ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, m.Engine.Components, modern.CompCity); hasCi && ci.MedianFormalWage > 0 {
								seedCap = ci.MedianFormalWage * 6
							}
						}
					}
				}
				raw, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: sectors[m.BizSectorCursor].ID, SeedCapital: seedCap})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: raw})
			}
		case "g":
			if m.BizCursor < len(bizList) {
				bz := bizList[m.BizCursor]
				raw, _ := sim.MarshalPayload(sim.SetBusinessLeversPayload{
					BusinessID:     bz.BusinessID,
					Headcount:      bz.Headcount,
					PricingLever:   bz.PricingLever,
					MarketingLever: bz.MarketingLever,
					ReinvestLever:  bz.ReinvestLever,
					HasGM:          !bz.HasGM,
				})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: raw})
			}
		case "t":
			if m.BizCursor < len(bizList) {
				bz := bizList[m.BizCursor]
				raw, _ := sim.MarshalPayload(sim.TakeBusinessDebtPayload{BusinessID: bz.BusinessID, Amount: 500_000})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdTakeBusinessDebt, Payload: raw})
			}
		case "x":
			if m.BizCursor < len(bizList) {
				bz := bizList[m.BizCursor]
				raw, _ := sim.MarshalPayload(sim.ExitBusinessPayload{BusinessID: bz.BusinessID})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdExitBusiness, Payload: raw})
			}
		}

	case TabSocial:
		soc := m.Engine.QuerySocial(m.Lang)
		all := append(append([]sim.SocialContactRow(nil), soc.Contacts...), soc.Peers...)
		switch key {
		case "up", "k":
			if m.SocialCursor > 0 {
				m.SocialCursor--
			}
		case "down", "j":
			if m.SocialCursor+1 < len(all) {
				m.SocialCursor++
			}
		case "g":
			if m.SocialCursor < len(all) {
				raw, _ := sim.MarshalPayload(sim.SocialActionPayload{TargetID: all[m.SocialCursor].PersonID, Kind: "deepen_bond"})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSocialAction, Payload: raw})
			}
		case "v":
			if m.SocialCursor < len(all) {
				raw, _ := sim.MarshalPayload(sim.SocialActionPayload{TargetID: all[m.SocialCursor].PersonID, Kind: "gift_support"})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSocialAction, Payload: raw})
			}
		case "m":
			if m.SocialCursor < len(all) {
				raw, _ := sim.MarshalPayload(sim.MarryPayload{TargetID: all[m.SocialCursor].PersonID})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: raw})
			}
		case "h":
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdHaveChild})
		case "w":
			if m.SocialCursor < len(all) {
				raw, _ := sim.MarshalPayload(sim.SwitchActorPayload{TargetPersonID: all[m.SocialCursor].PersonID})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSwitchActor, Payload: raw})
			}
		case "p":
			if m.SocialCursor < len(all) {
				raw, _ := sim.MarshalPayload(sim.PassToHeirPayload{HeirID: all[m.SocialCursor].PersonID})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdPassToHeir, Payload: raw})
			}
		}

	case TabWorld:
		world := m.Engine.QueryWorld(m.Lang)
		switch key {
		case "up":
			if m.CityCursor > 0 {
				m.CityCursor--
			}
		case "down", "j":
			if m.CityCursor+1 < len(world.Cities) {
				m.CityCursor++
			}
		case "r":
			if m.CityCursor < len(world.Cities) {
				raw, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: world.Cities[m.CityCursor].CityID})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: raw})
			}
		case "g":
			m.OpenGlobalSearch()
		case "k":
			m.ForkTimeline()
		case "tab":
			m.SwitchNextTimeline()
		case "d":
			m.OpenTimelineDiff()
		case "e":
			m.ShowLifeReview = true
			m.LifeReviewScroll = 0
		}
	}
	return m, nil
}

// OpenPreviewImmediate opens the 3-part Action Preview modal immediately (used in headless tests & screenshots).
func (m *Model) OpenPreviewImmediate(env kernel.CommandEnvelope) {
	cp := env
	m.PendingCmd = &cp
	prev := m.Engine.Preview(m.Lang, cp)
	m.ActivePreview = &prev
}

func (m *Model) queuePreview(env kernel.CommandEnvelope) tea.Cmd {
	cp := env
	m.PendingCmd = &cp
	// Evaluate immediately so headless tests & fast keyboard presses see valid preview state,
	// while scheduling a 60ms debounce refresh tick for smooth interactive terminal redraws.
	prev := m.Engine.Preview(m.Lang, cp)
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

// AdvanceTurn steps the simulation by active cadence, captures Last-Turn Delta Strip metrics, and opens interrupts if triggered.
func (m *Model) AdvanceTurn() {
	ws := m.Engine.State
	prevNW := m.Engine.NetWorthUSD(ws.ActiveActorID)
	var prevHP, prevStress float64
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		prevHP = actor.BaseStats["core:stat:health"]
		prevStress = actor.BaseStats["core:stat:stress"]
	}

	res, err := m.Engine.Advance(int64(ws.Clock.Cadence))
	if err != nil {
		m.StatusMsg = err.Error()
		if len(ws.PendingInterrupts) > 0 {
			m.ShowInterrupt = true
			m.InterruptCursor = 0
		}
		return
	}
	nextNW := m.Engine.NetWorthUSD(ws.ActiveActorID)
	var nextHP, nextStress float64
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		nextHP = actor.BaseStats["core:stat:health"]
		nextStress = actor.BaseStats["core:stat:stress"]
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
	if res.PausedByInterrupt && len(ws.PendingInterrupts) > 0 {
		m.ShowInterrupt = true
		m.InterruptCursor = 0
	}
}

// ForkTimeline creates an O(1) snapshot branch at the current tick and activates it.
func (m *Model) ForkTimeline() {
	m.syncActiveTimelineHead()
	snap, err := m.Engine.EncodeSnapshot()
	if err != nil {
		m.StatusMsg = err.Error()
		return
	}
	curTick := m.Engine.State.Clock.Tick
	hist := make(map[kernel.Tick][]byte)
	for _, tl := range m.Timelines {
		if tl.ID == m.ActiveTimelineID {
			for t, s := range tl.History {
				if t <= curTick {
					hist[t] = s
				}
			}
			break
		}
	}
	hist[curTick] = snap
	nextNum := len(m.Timelines)
	id := fmt.Sprintf("fork-%d", nextNum)
	m.Timelines = append(m.Timelines, TimelineBranch{
		ID:       id,
		Name:     id,
		ParentID: m.ActiveTimelineID,
		ForkTick: curTick,
		HeadTick: curTick,
		Snapshot: snap,
		History:  hist,
	})
	m.ActiveTimelineID = id
	if m.Lang == "ru" {
		m.StatusMsg = "Создан форк: " + id
	} else {
		m.StatusMsg = "Forked timeline: " + id
	}
}

// SwitchNextTimeline cycles to the next timeline branch and loads its snapshot cleanly.
func (m *Model) SwitchNextTimeline() {
	if len(m.Timelines) <= 1 {
		return
	}
	m.syncActiveTimelineHead()
	idx := 0
	for i, tl := range m.Timelines {
		if tl.ID == m.ActiveTimelineID {
			idx = (i + 1) % len(m.Timelines)
			break
		}
	}
	target := m.Timelines[idx]
	if _, err := m.Engine.LoadSnapshot(target.Snapshot); err != nil {
		m.StatusMsg = err.Error()
		return
	}
	m.ActiveTimelineID = target.ID
	if m.Lang == "ru" {
		m.StatusMsg = "Ветка: " + target.Name
	} else {
		m.StatusMsg = "Switched timeline: " + target.Name
	}
}

func (m *Model) syncActiveTimelineHead() {
	snap, err := m.Engine.EncodeSnapshot()
	if err != nil {
		return
	}
	curTick := m.Engine.State.Clock.Tick
	for i := range m.Timelines {
		if m.Timelines[i].ID == m.ActiveTimelineID {
			m.Timelines[i].HeadTick = curTick
			m.Timelines[i].Snapshot = snap
			if m.Timelines[i].History == nil {
				m.Timelines[i].History = make(map[kernel.Tick][]byte)
			}
			m.Timelines[i].History[curTick] = snap
			return
		}
	}
}

func (m *Model) cycleCadence() {
	var next string
	switch m.Engine.State.Clock.Cadence {
	case kernel.CadenceMonthly:
		next = "3m"
	case kernel.CadenceQuarterly:
		next = "12m"
	default:
		next = "1m"
	}
	raw, _ := sim.MarshalPayload(sim.SetCadencePayload{Cadence: next})
	_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdSetCadence, Payload: raw})
}

func (m *Model) cycleFocus() {
	order := []kernel.FocusMode{
		kernel.FocusGrindCareer,
		kernel.FocusUpskill,
		kernel.FocusNetwork,
		kernel.FocusScoutDeals,
		kernel.FocusRecover,
	}
	next := order[0]
	for i, f := range order {
		if f == m.Engine.State.Focus {
			next = order[(i+1)%len(order)]
			break
		}
	}
	raw, _ := sim.MarshalPayload(sim.SetFocusPayload{Focus: next})
	_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdSetFocus, Payload: raw})
}

func nextLifestyle(cur string) string {
	switch cur {
	case modern.LifestyleFrugal:
		return modern.LifestyleModest
	case modern.LifestyleModest:
		return modern.LifestyleComfortable
	case modern.LifestyleComfortable:
		return modern.LifestyleLuxury
	default:
		return modern.LifestyleFrugal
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
	tier := m.ViewportTier()
	if tier == TierTooSmall {
		return m.RenderTooSmallGate(w, h)
	}
	if m.ShowLaunchFork {
		return m.RenderLaunchFork(w, h)
	}
	if m.ShowHelp {
		return m.RenderHelpOverlay(w, h)
	}
	if m.ShowPalette {
		return m.RenderCommandPaletteModal(w, h)
	}
	if m.ShowGlobalSearch {
		return m.RenderGlobalSearchModal(w, h)
	}
	if m.ShowDiff {
		return m.RenderTimelineDiffModal(w, h)
	}
	if m.ShowLifeReview {
		return m.RenderLifeReviewModal(w, h)
	}
	if m.ActivePreview != nil {
		return m.RenderActionPreviewModal(*m.ActivePreview, w, h)
	}
	if m.ShowInterrupt && len(m.Engine.State.PendingInterrupts) > 0 {
		return m.RenderInterruptModal(m.Engine.State.PendingInterrupts[0], w, h)
	}
	if m.ShowDrawer && tier == TierCompact {
		return m.RenderInspectDrawerOverlay(w, h)
	}

	compact := tier == TierCompact
	hud := m.Engine.QueryHUD(m.Lang, m.ActiveTimelineID)
	hudStr := m.RenderHUD(hud, w) // 3 lines
	bodyH := h - 4                // 3 HUD lines + 1 footer line
	if bodyH < 10 {
		bodyH = 10
	}

	mainW := w
	drawerW := 0
	if m.ShowDrawer && !compact {
		drawerW = 34
		if w < 116 {
			drawerW = 30
		}
		mainW = w - drawerW - 1
	}
	// Automatically reflow the main area to single-column stacked layout when a docked drawer
	// narrows mainW below CompactBreakpointW (eliminates horizontal clipping!).
	bodyCompact := compact || mainW < CompactBreakpointW

	var body string
	switch m.ActiveTab {
	case TabDesk:
		body = m.RenderDeskTab(m.Engine.QueryDesk(m.Lang, bodyH), mainW, bodyH, bodyCompact)
	case TabMarkets:
		body = m.RenderMarketsTab(m.Engine.QueryMarkets(m.Lang, 0, maxInt(bodyH-3, 8)), mainW, bodyH, bodyCompact)
	case TabCareer:
		body = m.RenderCareerTab(m.Engine.QueryCharacter(m.Lang), mainW, bodyH, bodyCompact)
	case TabBusiness:
		body = m.RenderBusinessTab(m.Engine.QueryBusinesses(m.Lang), mainW, bodyH, bodyCompact)
	case TabSocial:
		body = m.RenderSocialTab(m.Engine.QuerySocial(m.Lang), mainW, bodyH, bodyCompact)
	case TabWorld:
		body = m.RenderWorldTab(m.Engine.QueryWorld(m.Lang), mainW, bodyH, bodyCompact)
	}

	if drawerW > 0 {
		drawer := m.RenderInspectDrawerDocked(drawerW, bodyH)
		body = lipgloss.JoinHorizontal(lipgloss.Top, body, " ", drawer)
	}

	footerKey := "ui.footer.hints"
	if compact {
		footerKey = "ui.footer.hints_compact"
	}
	footerLeft := m.Theme.Footer.Render(m.tr(footerKey))
	footerRight := ""
	if m.StatusMsg != "" {
		footerRight = m.Theme.Badge.Render(m.StatusMsg)
	}
	footer := joinLeftRight(footerLeft, footerRight, w)

	return ClampFrame(strings.Join([]string{hudStr, body, footer}, "\n"), w, h)
}
