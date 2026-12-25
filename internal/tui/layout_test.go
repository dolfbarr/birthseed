package tui_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func assertFrameGeometry(t *testing.T, label, frame string, width, height int) {
	t.Helper()
	if strings.Contains(frame, "{{") {
		t.Fatalf("%s contains unresolved template marker:\n%s", label, frame)
	}
	lines := strings.Split(frame, "\n")
	if len(lines) > height {
		t.Fatalf("%s height overflow: %d > %d", label, len(lines), height)
	}
	for i, ln := range lines {
		w := ansi.StringWidth(ln)
		if w > width {
			t.Fatalf("%s line %d width overflow: %d > %d (%q)", label, i+1, w, width, ansi.Strip(ln))
		}
	}
}

func keyRune(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func TestLayoutGeometryMatrixBilingualAndOverlays(t *testing.T) {
	t.Parallel()

	viewports := []struct {
		name string
		w, h int
	}{
		{"wide_120x36", 120, 36},
		{"mid_100x30", 100, 30},
		{"compact_80x24", 80, 24},
		{"too_small_70x20", 70, 20},
	}

	for _, lang := range []string{"en", "ru"} {
		for _, ascii := range []bool{false, true} {
			eng, err := sim.NewModernEngine(2026, kernel.CadenceQuarterly)
			if err != nil {
				t.Fatalf("NewModernEngine: %v", err)
			}
			m := tui.NewModel(eng, tui.Options{Lang: lang, ASCII: ascii, ForceColorUnicode: !ascii, Width: 120, Height: 36, StartOnFork: true})
			_ = m.Init()

			// 1. Coming-of-Age Launch Fork across all 3 viewport tiers + TooSmall guard.
			for _, vp := range viewports {
				m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
				frame := m.View()
				assertFrameGeometry(t, "launch/"+lang+"/"+vp.name, frame, vp.w, vp.h)
				if vp.w < 80 {
					plain := ansi.Strip(frame)
					if !strings.Contains(plain, "80x24") {
						t.Fatalf("expected 80x24 guard on %s, got:\n%s", vp.name, plain)
					}
				}
			}

			// Switch to Sandbox on Launch Screen, pick city #2, start character (starts at Age 0 with Playing=true!).
			m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
			m.Update(tea.KeyMsg{Type: tea.KeyTab})
			m.Update(tea.KeyMsg{Type: tea.KeyDown})
			m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if m.HasModal("launch_fork") || m.Engine.State.ActiveActorID == 0 || !m.Playing {
				t.Fatalf("expected Launch Enter to spawn character with auto-play active: show=%v actor=%d playing=%v", m.HasModal("launch_fork"), m.Engine.State.ActiveActorID, m.Playing)
			}

			// Step one month manually via '.' so LastDelta & Chronicle populate, and check Age-0 minor lock on View 2!
			m.Update(keyRune('.'))
			if !m.LastDelta.HasData {
				t.Fatal("expected LastDelta populated after '.' step")
			}
			m.Update(keyRune('2'))
			assertFrameGeometry(t, "minor_lock/"+lang, m.View(), 120, 36)

			// Advance character to Age 18 for full adult tabs verification.
			actor := m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID)
			pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, m.Engine.Components, modern.CompPerson)
			pc.AgeYears = 20
			pc.BirthTick = -240
			_ = kernel.SetComponent(actor, m.Engine.Components, modern.CompPerson, pc)
			m.StepOneMonth()
			m.ActiveOppID = ""
			m.CloseModal("interrupt")
			m.Engine.State.PendingInterrupts = nil

			// 2. Render all 8 logical views across Wide (120x36), Mid (100x30), and Compact (80x24) viewports!
			tabsToCheck := []tui.Tab{tui.TabDesk, tui.TabMarkets, tui.TabCareer, tui.TabBusiness, tui.TabItems, tui.TabCashflow, tui.TabSocial, tui.TabWorld}
			for _, vp := range viewports[:3] {
				m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
				for tabIdx, tab := range tabsToCheck {
					m.ActiveTab = tab
					if tabIdx == 1 {
						m.ProMarketsMode = false
						assertFrameGeometry(t, "tab/easy_markets/"+lang+"/"+vp.name, m.View(), vp.w, vp.h)
						m.ProMarketsMode = true
					}
					frame := m.View()
					assertFrameGeometry(t, "tab/"+lang+"/"+vp.name, frame, vp.w, vp.h)
					if tabIdx == 1 && !ascii {
						plain := ansi.Strip(frame)
						if !strings.ContainsAny(plain, "▁▂▃▄▅▆▇█") {
							t.Fatalf("expected sparkline bars on Pro Markets view (%s %s):\n%s", lang, vp.name, plain)
						}
					}
				}
			}
			// Toggle Inspect Drawer via Cyrillic 'ш' -> 'i' across all 6 views in Wide & Compact modes!
			m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
			m.Update(keyRune('ш'))
			if !m.ShowDrawer {
				t.Fatal("expected Cyrillic 'ш' to open Inspect Drawer")
			}
			for _, tab := range tabsToCheck {
				m.ActiveTab = tab
				assertFrameGeometry(t, "drawer_wide/"+lang, m.View(), 120, 36)
			}
			m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			assertFrameGeometry(t, "drawer_compact/"+lang, m.View(), 80, 24)
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			if m.ShowDrawer {
				t.Fatal("expected Esc to close Inspect Drawer")
			}
			m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

			// 3. Help overlay [?] -> [Esc].
			m.Update(keyRune('?'))
			assertFrameGeometry(t, "help/"+lang, m.View(), m.Width, m.Height)
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			if m.HasModal("help") {
				t.Fatal("expected Esc to close Help overlay")
			}

			// 4. Career tab stays clean without permanent Job Search Results; pressing [H] opens the
			// on-demand Job Search Modal, where Enter opens the Stochastic Action Preview modal -> Esc.
			m.ActiveTab = tui.TabCareer
			emptyCareerFrame := m.View()
			assertFrameGeometry(t, "career_clean_v010/"+lang, emptyCareerFrame, m.Width, m.Height)
			rawHunt, _ := sim.MarshalPayload(sim.RunCampaignPayload{Kind: "job_hunt"})
			if _, err := m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdRunCampaign, Payload: rawHunt}); err != nil {
				t.Fatalf("job_hunt apply: %v", err)
			}
			m.Update(keyRune('h'))
			if !m.HasModal("job_search") {
				t.Fatal("expected [H] on Career tab to open Job Search Modal")
			}
			m.Update(tea.KeyMsg{Type: tea.KeyDown})
			m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if m.ActivePreview == nil {
				t.Fatal("expected Action Preview modal on Job Search Modal Enter after job_hunt")
			}
			assertFrameGeometry(t, "preview/"+lang, m.View(), m.Width, m.Height)
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			m.CloseModal("job_search")

			// 5. PendingInterrupt Lock + Interrupt Modal resolution.
			m.ActiveTab = tui.TabDesk
			m.Engine.State.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         "test_intr",
				StoryletID: "burnout_warning",
				Tick:       m.Engine.State.Clock.Tick,
				Title:      kernel.NewTextRef("modern.story.burnout.title", nil),
				Body:       kernel.NewTextRef("modern.story.burnout.body", nil),
				Choices: []kernel.InterruptChoice{
					{ID: "rest_unpaid", Label: kernel.NewTextRef("modern.story.burnout.choice_rest", nil)},
					{ID: "clinic_retreat", Label: kernel.NewTextRef("modern.story.burnout.choice_clinic", nil)},
				},
			})
			// Life view must show locked banner when interrupt is pending.
			deskLocked := m.View()
			assertFrameGeometry(t, "desk_locked/"+lang, deskLocked, m.Width, m.Height)
			tickBefore := m.Engine.State.Clock.Tick
			// Pressing Space must open Interrupt modal rather than resuming play!
			m.Update(tea.KeyMsg{Type: tea.KeySpace})
			if m.Engine.State.Clock.Tick != tickBefore || !m.HasModal("interrupt") || m.Playing {
				t.Fatal("Space did not lock advance and open PendingInterrupt modal")
			}
			assertFrameGeometry(t, "interrupt_modal/"+lang, m.View(), m.Width, m.Height)
			m.Update(tea.KeyMsg{Type: tea.KeyDown})
			m.Update(tea.KeyMsg{Type: tea.KeyUp})
			m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if len(m.Engine.State.PendingInterrupts) != 0 {
				t.Fatal("expected Enter on Interrupt modal to resolve FIFO head")
			}
		}
	}
}

func TestCyrillicJCUKENHotkeysAndTimelineForkSwitch(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(505, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     15_000_000,
		StartingEducation:   75,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := tui.NewModel(eng, tui.Options{Lang: "en", Width: 120, Height: 36})

	// Cyrillic 'д' -> 'l' toggles EN -> RU!
	m.Update(keyRune('д'))
	if m.Lang != "ru" {
		t.Fatalf("expected Cyrillic 'д' to toggle lang to ru, got %q", m.Lang)
	}
	// Cyrillic 'с' -> 'c' cycles cadence 3m -> 12m!
	m.Update(keyRune('с'))
	if m.Engine.State.Clock.Cadence != kernel.CadenceYearly {
		t.Fatalf("expected Cyrillic 'с' to cycle cadence to 12m, got %s", m.Engine.State.Clock.Cadence)
	}
	// Cyrillic 'а' -> 'f' cycles focus!
	prevFocus := m.Engine.State.Focus
	m.Update(keyRune('а'))
	if m.Engine.State.Focus == prevFocus {
		t.Fatal("expected Cyrillic 'а' to cycle focus")
	}

	// Markets view: Cyrillic 'и' -> 'b' opens Buy Asset preview, confirm with Enter!
	m.ActiveTab = tui.TabMarkets
	m.Update(keyRune('и'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdBuyAsset {
		t.Fatalf("expected Cyrillic 'и' to open buy_asset preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	// Advance 1 month so the scheduled equity purchase settles before testing Sell ('ы').
	m.StepOneMonth()
	m.ActiveOppID = ""
	for len(eng.State.PendingInterrupts) > 0 {
		m.OpenModal("interrupt")
		m.InterruptCursor = 0
		m.Update(keyRune('1'))
	}
	m.CloseModal("interrupt")

	// Markets view: Cyrillic 'ы' -> 's' opens LiquidationModal, Enter queues sell_asset preview, Enter confirms; 'щ' -> 'o' opens Buy Bond preview.
	m.Update(keyRune('ы'))
	if !m.HasModal("liquidation") {
		t.Fatal("expected Cyrillic 'ы' to open LiquidationModal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSellAsset {
		t.Fatalf("expected Enter in LiquidationModal to open sell_asset preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(keyRune('щ'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdBuyBond {
		t.Fatalf("expected Cyrillic 'щ' to open buy_bond preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	// Career view: Cyrillic 'ы' -> 's' opens LifestyleModal -> Down+Enter previews -> Enter confirms; 'и' -> 'b' opens on-demand Job Search Modal -> Esc closes cleanly.
	m.ActiveTab = tui.TabCareer
	m.Update(keyRune('ы'))
	if !m.HasModal("lifestyle") {
		t.Fatal("expected Cyrillic 'ы' ('s') on Career view to open LifestyleModal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSetLifestyle {
		t.Fatalf("expected LifestyleModal confirm to open set_lifestyle preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(keyRune('и'))
	if !m.HasModal("job_search") {
		t.Fatal("expected Cyrillic 'и' ('b') on Career view to open Job Search Modal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Business view: launch venture via Enter (fixed!), toggle GM [G], corp debt [T], exit [X] via Action Preview.
	m.Update(keyRune('4'))
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdStartBusiness {
		t.Fatalf("expected [Enter] on Business view to open start_business preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(keyRune('i'))
	assertFrameGeometry(t, "biz_drawer_owned", m.View(), 120, 36)
	m.Update(keyRune('i'))
	m.Update(keyRune('g'))
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(keyRune('t'))
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(keyRune('x'))
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// People view: deepen bond [G], gift [V], marry [M] blocked on Mother then valid on non-family adult, switch actor [W].
	m.Update(keyRune('5'))
	m.Update(keyRune('g'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSocialAction {
		t.Fatalf("expected [G] on People view to open social_action preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(keyRune('v'))
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	// Index 0 is Mother (blood relative): [M] must be blocked upfront without opening marry preview!
	m.Update(keyRune('m'))
	if m.ActivePreview != nil {
		t.Fatalf("expected [M] on blood relative blocked upfront, got preview %+v", m.ActivePreview)
	}
	// Advance cursor to a non-family adult friend and verify [M] is blocked until Engaged/Trust 75+,
	// then promote to Engaged partner and verify [M] opens marry preview.
	socList := eng.QuerySocial(m.Lang)
	friendIdx := -1
	var friendID kernel.EntityID
	for i, c := range socList.Contacts {
		if c.Alive && c.AgeYears >= 18 && c.Relation == kernel.RelFriend {
			friendIdx = i
			friendID = c.PersonID
			break
		}
	}
	if friendIdx < 0 {
		t.Fatalf("expected adult friend in starter contacts")
	}
	m.SocialCursor = friendIdx
	m.Update(keyRune('m'))
	if m.ActivePreview != nil {
		t.Fatalf("expected [M] on unengaged adult friend blocked upfront, got preview %+v", m.ActivePreview)
	}
	if relIDs := eng.State.Graph.FindBetween(eng.State.ActiveActorID, friendID, kernel.RelFriend); len(relIDs) > 0 {
		if rel := eng.State.Graph.Get(relIDs[0]); rel != nil {
			rel.Kind = kernel.RelPartner
			rel.Strength = 82
			if rel.Meta == nil {
				rel.Meta = make(map[string]float64)
			}
			rel.Meta[modern.MetaRomance] = 80
			modern.SetRelationStage(rel, modern.StageEngaged, eng.State.Clock.Tick)
			eng.State.Graph.RebuildIndexes()
		}
	}
	socAfter := eng.QuerySocial(m.Lang)
	for i, c := range socAfter.Contacts {
		if c.PersonID == friendID {
			m.SocialCursor = i
			break
		}
	}
	m.Update(keyRune('m'))
	if !m.HasModal("wedding") {
		t.Fatalf("expected [M] on engaged partner to open wedding modal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("wedding") {
		t.Fatalf("expected Esc to close wedding modal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}, Alt: true})
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// World view: Cyrillic 'л' -> 'k' forks timeline (Sandbox), 'и' -> 'b' switches branch, 'к' -> 'r' opens relocate preview.
	m.Update(keyRune('6'))
	m.Update(keyRune('л'))
	if len(m.Timelines) != 2 || m.ActiveTimelineID != "fork-1" {
		t.Fatalf("expected Cyrillic 'л' to fork timeline, got %+v active=%s", m.Timelines, m.ActiveTimelineID)
	}
	m.Update(keyRune('b'))
	if m.ActiveTimelineID != "main" {
		t.Fatalf("expected [B] to switch back to main, got %s", m.ActiveTimelineID)
	}
	// Pick a non-current city before testing Cyrillic 'к' -> 'r' relocate preview.
	for i, ci := range eng.QueryWorld("ru").Cities {
		if !ci.IsCurrent {
			m.CityCursor = i
			break
		}
	}
	m.Update(keyRune('к'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdRelocate {
		t.Fatalf("expected Cyrillic 'к' to open relocate preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Cyrillic 'й' -> 'q' triggers 2-step quit confirmation and confirms on second press.
	m.Update(keyRune('й'))
	if m.Quitting || !m.QuitConfirmPending {
		t.Fatalf("expected 1st Cyrillic 'й' to arm quit confirmation, quitting=%v pending=%v", m.Quitting, m.QuitConfirmPending)
	}
	m.Update(keyRune('й'))
	if !m.Quitting || m.View() != "" {
		t.Fatal("expected 2nd Cyrillic 'й' to quit cleanly")
	}
}

func TestSparklineGaugeAndNoColorHelpers(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	th := tui.NewTheme(true, false)
	if !th.NoColor || !th.ASCII {
		t.Fatalf("expected NoColor+ASCII theme, got %+v", th)
	}
	if s := tui.RenderSparkline(nil, 6, false); ansi.StringWidth(s) != 6 {
		t.Fatalf("empty sparkline width mismatch: %q", s)
	}
	if s := tui.RenderSparkline([]kernel.Amount{100, 120, 110, 150, 200}, 5, true); len(s) != 5 {
		t.Fatalf("ascii sparkline width mismatch: %q", s)
	}
	if g := tui.RenderGauge4(75, true); g != "###." {
		t.Fatalf("expected ###. gauge, got %q", g)
	}
	if tui.FormatDeltaPct(2.34) != "+2.3%" || tui.FormatDeltaPct(-1.5) != "-1.5%" || tui.FormatDeltaPct(0) != " 0.0%" {
		t.Fatal("FormatDeltaPct mismatch")
	}
}

func TestTimelineDiffAndLifeReviewModals(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(616, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     20_000_000,
		StartingEducation:   78,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	// Before forking, [D] on Tab 6 (World) must show helpful guard status without opening ShowDiff.
	m.Update(keyRune('6'))
	m.Update(keyRune('d'))
	if m.HasModal("diff") || m.StatusMsg == "" {
		t.Fatalf("expected [D] guard before fork, ShowDiff=%v Status=%q", m.HasModal("diff"), m.StatusMsg)
	}

	advanceTurnClean := func() {
		m.AdvanceTurn()
		for m.HasModal("interrupt") || len(m.Engine.State.PendingInterrupts) > 0 {
			m.OpenModal("interrupt")
			m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		}
		m.ActiveOppID = ""
	}

	// Advance main 1 quarter, fork fork-1, diverge with different actions & ticks!
	advanceTurnClean()
	m.Update(keyRune('6'))
	m.Update(keyRune('k')) // creates fork-1 at t=3
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 3_000_000})
	_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
	advanceTurnClean() // fork-1 -> t=6
	advanceTurnClean() // fork-1 -> t=9

	// Switch back to main via [B], buy laptop, advance to t=6 so main=t6 and fork-1=t9.
	m.Update(keyRune('6'))
	m.Update(keyRune('b'))
	rawItem, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_laptop"})
	_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawItem})
	advanceTurnClean() // main -> t=6

	// Open Diff with Cyrillic 'в' -> 'd', toggle Common/Latest with Cyrillic 'ь' -> 'm', cycle target [Tab], check EN/RU @ 120x36 & 100x30.
	m.Update(keyRune('6'))
	m.Update(keyRune('в'))
	if !m.HasModal("diff") || m.DiffLatestHeads {
		t.Fatalf("expected ShowDiff=true Common-Tick default, got ShowDiff=%v Latest=%v", m.HasModal("diff"), m.DiffLatestHeads)
	}
	for _, vp := range [][2]int{{120, 36}, {100, 30}} {
		m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			assertFrameGeometry(t, "diff_common/"+lang, m.View(), vp[0], vp[1])
			m.Update(keyRune('ь')) // toggle Latest Heads
			assertFrameGeometry(t, "diff_latest/"+lang, m.View(), vp[0], vp[1])
			m.Update(keyRune('ь')) // back to Common-Tick
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("diff") {
		t.Fatal("expected Esc to close Timeline Diff modal")
	}

	// Open Life Review / Dossier modal with Cyrillic 'у' -> 'e', scroll, check EN/RU geometry, close.
	m.Update(keyRune('у'))
	if !m.HasModal("life_review") {
		t.Fatal("expected Cyrillic 'у' to open Life Review modal")
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		assertFrameGeometry(t, "review/"+lang, m.View(), m.Width, m.Height)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("life_review") {
		t.Fatal("expected Esc to close Life Review modal")
	}
}

func TestCommandPaletteFuzzySearchCyrillicAndPreviewRouting(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(777, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     20_000_000,
		StartingEducation:   78,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if act := eng.State.Entities.Get(eng.State.ActiveActorID); act != nil {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson); okPC {
			modern.UpsertVisaRecord(&pc, modern.VisaRecord{
				CountryISO3:   "USA",
				Kind:          modern.VisaSkilledWork,
				GrantedAtTick: eng.State.Clock.Tick,
				ExpiresAtTick: eng.State.Clock.Tick + 1200,
				WorkRight:     modern.WorkRightFull,
			})
			_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
		}
	}
	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	// Open Actions Hub with '/'.
	m.Update(keyRune('/'))
	if !m.HasModal("actions_hub") {
		t.Fatal("expected '/' to open Actions Hub")
	}

	// Press '/' again (or start typing letters) to enter search mode; Layer-1 text trap must append to HubQuery and NEVER quit or toggle lang!
	m.Update(keyRune('/'))
	for _, r := range []rune{'q', 'l', '1'} {
		m.Update(keyRune(r))
	}
	if m.Quitting || m.Lang != "en" || m.HubQuery != "ql1" {
		t.Fatalf("Actions Hub text trap violated: quitting=%v lang=%q query=%q", m.Quitting, m.Lang, m.HubQuery)
	}
	// Backspace deletes runes cleanly.
	for i := 0; i < 3; i++ {
		m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	}
	if m.HubQuery != "" {
		t.Fatalf("expected empty query after 3 backspaces, got %q", m.HubQuery)
	}

	// English fuzzy search "reloc" matches "Relocate to City", and Enter routes strictly through Action Preview modal!
	for _, r := range "reloc" {
		m.Update(keyRune(r))
	}
	assertFrameGeometry(t, "actions_hub_en_120x36", m.View(), 120, 36)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	assertFrameGeometry(t, "actions_hub_en_80x24", m.View(), 80, 24)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("actions_hub") {
		t.Fatal("expected Enter on Ready action in Actions Hub to close Hub")
	}
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdRelocate {
		t.Fatalf("expected mutating hub action to route through Action Preview (relocate), got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Russian mode: open with Ctrl+P, type native Cyrillic "бизнес" (NOT translated to QWERTY!), verify fuzzy match!
	m.Lang = "ru"
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	if !m.HasModal("actions_hub") {
		t.Fatal("expected Ctrl+P to open Actions Hub")
	}
	for _, r := range "бизнес" {
		m.Update(keyRune(r))
	}
	if m.HubQuery != "бизнес" {
		t.Fatalf("expected raw Cyrillic query preserved in Actions Hub, got %q", m.HubQuery)
	}
	matches := m.FilterHubActions(m.HubQuery)
	if len(matches) == 0 {
		t.Fatal("expected Cyrillic query 'бизнес' to match Russian business commands")
	}
	assertFrameGeometry(t, "actions_hub_ru_120x36", m.View(), 120, 36)

	// Navigate down and up, then Esc clears search and second Esc closes cleanly.
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("actions_hub") {
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	}
	if m.HasModal("actions_hub") || m.HubQuery != "" {
		t.Fatal("expected Esc to close Actions Hub and reset query")
	}

	// Verify FuzzyMatchScore edge cases directly.
	if sc, ok := tui.FuzzyMatchScore("sbv", "Start Business Venture"); !ok || sc <= 0 {
		t.Fatalf("expected subsequence fuzzy match for 'sbv', got sc=%d ok=%v", sc, ok)
	}
	if _, ok := tui.FuzzyMatchScore("zzz_nope", "Start Business"); ok {
		t.Fatal("expected non-matching query to return false")
	}
}

func TestGlobalSimLODSearchAndV02Features(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(2020, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     50_000_000,
		StartingEducation:   80,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	// Step 1 turn so TechWaves pool initializes and exercise HUD legal pills + Drawer city/career telemetry.
	_, _ = eng.StepOneTick()
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LegalStatus = modern.LegalStatusUnderAudit
	pc.ComplianceRisk = 42
	pc.OffshoreBalanceUSD = 10_000_000
	pc.BioAgeOffsetYears = 4
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.ShowDrawer = true
	m.ActiveTab = tui.TabCareer
	assertFrameGeometry(t, "v02_career_drawer_en", m.View(), 120, 36)
	m.ActiveTab = tui.TabWorld
	assertFrameGeometry(t, "v02_world_drawer_en", m.View(), 120, 36)

	// Open Global SimLOD City Search via [G] on Tab 6 World, type "belg", verify 120x36 & 80x24 geometry, Enter -> Preview.
	m.ShowDrawer = false
	m.Update(keyRune('g'))
	if !m.HasModal("global_search") {
		t.Fatal("expected [G] on World tab to open Global SimLOD City Search")
	}
	for _, r := range "belg" {
		m.Update(keyRune(r))
	}
	if m.GlobalSearchQuery != "belg" {
		t.Fatalf("expected GlobalSearchQuery 'belg', got %q", m.GlobalSearchQuery)
	}
	assertFrameGeometry(t, "global_search_en_120x36", m.View(), 120, 36)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	assertFrameGeometry(t, "global_search_en_80x24", m.View(), 80, 24)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("global_search") {
		t.Fatal("expected Enter to close Global Search overlay")
	}
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdPromoteAndRelocate {
		t.Fatalf("expected Enter in Global Search to open promote_and_relocate Preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Russian Cyrillic query in Global Search ("белг") + Backspace + Space + Esc.
	m.Lang = "ru"
	m.OpenGlobalSearch()
	for _, r := range "белг" {
		m.Update(keyRune(r))
	}
	assertFrameGeometry(t, "global_search_ru_120x36", m.View(), 120, 36)
	m.Update(tea.KeyMsg{Type: tea.KeySpace})
	m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("global_search") || m.GlobalSearchQuery != "" {
		t.Fatal("expected Esc to close Global Search cleanly")
	}

	// Verify v0.2 bilingual Actions Hub entries ("офшор", "биотех", "лобби", "город").
	for _, q := range []string{"офшор", "биотех", "лобби", "город"} {
		if got := m.FilterHubActions(q); len(got) == 0 {
			t.Fatalf("expected v0.2 Actions Hub matches for %q", q)
		}
	}
}

func TestMouseAutoTickOpportunityModalJournalGraphSandboxOnlyAndEndScreen(t *testing.T) {
	t.Parallel()

	// 1. Sandbox-only timeline forking: Random Birth mode MUST reject ForkTimeline & OpenTimelineDiff cleanly.
	randEng, err := sim.NewPlayableModernEngine(303, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableModernEngine random: %v", err)
	}
	rm := tui.NewModel(randEng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	rm.ForkTimeline()
	if len(rm.Timelines) != 1 || !strings.Contains(strings.ToLower(rm.StatusMsg), "sandbox") {
		t.Fatalf("expected Random Birth mode to block ForkTimeline, timelines=%d msg=%q", len(rm.Timelines), rm.StatusMsg)
	}
	rm.OpenTimelineDiff()
	if rm.HasModal("diff") {
		t.Fatal("expected Random Birth mode to block OpenTimelineDiff")
	}

	// 2. Full adult Sandbox run: test Auto-Tick Play/Pause, Speed, Mouse Clicks/Wheel, Multi-Choice Opportunity Modal,
	// Visual Life Journal Progress Graph, Human-Readable Labels (no cryptic acronyms), and Death/Succession End Screen!
	eng, err := sim.NewPlayableModernEngine(404, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         22,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     20_000_000,
		StartingEducation:   72,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine sandbox: %v", err)
	}
	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	// Play / Pause [Space], Speed [+] / [-], and simulated auto-tick playback.
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeySpace})
	if !m.Playing || cmd == nil {
		t.Fatalf("expected Space to start live playback, playing=%v cmd=%v", m.Playing, cmd)
	}
	m.Update(keyRune('+'))
	if m.SpeedIdx != 1 {
		t.Fatalf("expected '+' to increase SpeedIdx to 1, got %d", m.SpeedIdx)
	}
	m.Update(keyRune('-'))
	if m.SpeedIdx != 0 {
		t.Fatalf("expected '-' to decrease SpeedIdx to 0, got %d", m.SpeedIdx)
	}
	m.Update(tea.KeyMsg{Type: tea.KeySpace})
	if m.Playing {
		t.Fatal("expected second Space to pause playback")
	}

	// Advance 12 months so JournalHistory & Opportunities populate cleanly.
	for i := 0; i < 12; i++ {
		m.StepOneMonth()
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
		}
		m.CloseModal("interrupt")
	}

	// Render Life View and click the Language toggle [EN] in top-right (X=118, Y=0) via mouse!
	lifeFrameEN := m.View()
	assertFrameGeometry(t, "life_en_120x36", lifeFrameEN, 120, 36)
	m.Update(tea.MouseMsg{X: 118, Y: 0, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if m.Lang != "ru" {
		t.Fatalf("expected mouse click on [EN] button to switch to ru, got %q", m.Lang)
	}
	// Click back to EN and test mouse wheel scroll.
	_ = m.View()
	m.Update(tea.MouseMsg{X: 118, Y: 0, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	m.Update(tea.MouseMsg{X: 80, Y: 10, Button: tea.MouseButtonWheelDown})
	m.Update(tea.MouseMsg{X: 80, Y: 10, Button: tea.MouseButtonWheelUp})

	// Multi-Choice Opportunity Modal: ensure an opportunity exists, open via Enter, test 120x36 & 80x24, choose option 2 ("light")!
	ws := eng.State
	actorPC, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(ws.ActiveActorID), eng.Components, modern.CompPerson)
	ws.Opportunities = []kernel.Opportunity{{
		ID:        "test_opp_modal",
		Kind:      "cultural_exchange",
		Title:     kernel.NewTextRef("modern.opp.cultural_exchange.title", map[string]kernel.ParamValue{"City": kernel.EntityParam(actorPC.ResidenceCityID)}),
		Detail:    kernel.NewTextRef("modern.opp.cultural_exchange.detail", map[string]kernel.ParamValue{"City": kernel.EntityParam(actorPC.ResidenceCityID)}),
		TargetID:  actorPC.ResidenceCityID,
		Resource:  "eur",
		Price:     100_000,
		ExpiresAt: ws.Clock.Tick + 4,
	}}
	m.ActiveTab = tui.TabDesk
	m.DeskCursor = 0
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ActiveOppID != "test_opp_modal" {
		t.Fatalf("expected Enter on opportunity to open multi-choice modal, got ActiveOppID=%q", m.ActiveOppID)
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		assertFrameGeometry(t, "opp_modal/"+lang, m.View(), 120, 36)
	}
	m.Lang = "en"
	m.Update(keyRune('2')) // choose option 2 ("light")
	if m.ActiveOppID != "" || len(ws.Opportunities) != 0 {
		t.Fatalf("expected option 2 to execute and close opportunity modal, active=%q rem=%d", m.ActiveOppID, len(ws.Opportunities))
	}

	// Visual Life Journal Progress Graph [J]: open, scrub periods, test EN/RU & 120x36/80x24, close!
	m.Update(keyRune('j'))
	if !m.HasModal("journal_graph") {
		t.Fatal("expected [J] to open Life Journal Progress Graph")
	}
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			assertFrameGeometry(t, "journal_graph/"+lang, m.View(), vp[0], vp[1])
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.Update(tea.MouseMsg{X: 40, Y: 14, Button: tea.MouseButtonWheelDown})
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("journal_graph") {
		t.Fatal("expected Esc to close Progress Graph")
	}

	// Human-readability gate: zero cryptic acronyms or untranslated raw IDs across rendered views!
	banned := []string{"BW ", "NetW", "Edu>=", "CapC", "direct_offer", "risk_taker", "Peer #", "Contact #", " T:"}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, tab := range []tui.Tab{tui.TabDesk, tui.TabCareer, tui.TabBusiness, tui.TabMarkets, tui.TabSocial, tui.TabWorld} {
			m.ActiveTab = tab
			plain := ansi.Strip(m.View())
			for _, bad := range banned {
				if strings.Contains(plain, bad) {
					t.Fatalf("cryptic acronym/raw ID %q leaked into %s tab %d:\n%s", bad, lang, tab, plain)
				}
			}
		}
	}

	// End-of-Life & Succession Screen: kill active actor -> automatic End Screen -> Enter continues as eligible adult heir!
	origID := ws.ActiveActorID
	ws.Entities.Get(origID).Alive = false
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			frame := m.View()
			assertFrameGeometry(t, "end_screen/"+lang, frame, vp[0], vp[1])
		}
	}
	if !m.HasModal("end_screen") || m.Playing {
		t.Fatalf("expected automatic End-of-Life screen on death, show=%v playing=%v", m.HasModal("end_screen"), m.Playing)
	}
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.Lang = "en"
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("end_screen") || ws.ActiveActorID == origID {
		t.Fatalf("expected Enter on End Screen to pass dynasty to eligible adult heir, show=%v actor=%d", m.HasModal("end_screen"), ws.ActiveActorID)
	}

	// Trigger End Screen again and press [N] to Start a New Life -> resets cleanly to Launch Screen!
	m.OpenModal("end_screen")
	m.Update(keyRune('n'))
	if !m.HasModal("launch_fork") || m.HasModal("end_screen") {
		t.Fatalf("expected [N] on End Screen to return to Launch Screen, launch=%v end=%v", m.HasModal("launch_fork"), m.HasModal("end_screen"))
	}
}

func TestAutoPlayResumesAfterInterruptAndSeparatesWorldNews(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1234, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		StartingAge: 4,
		CountryISO3: "DEU",
		CityDefID:   "modern:city:berlin",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	// Seed World News so separate panel renders cleanly.
	eng.State.Chronicle = append(eng.State.Chronicle, kernel.ChronicleEntry{
		Tick:     1,
		Category: "politics",
		Text: kernel.NewTextRef("modern.chron.capital_controls", map[string]kernel.ParamValue{
			"Country": kernel.StrParam("Nigeria"),
			"Rate":    kernel.IntParam(10),
		}),
	})

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	// Wide Life view must render separate World News panel cleanly and satisfy geometry.
	widePlain := ansi.Strip(m.View())
	assertFrameGeometry(t, "life_separate_news_wide", m.View(), 120, 36)
	if !strings.Contains(widePlain, "World News") || !strings.Contains(widePlain, "Life Story") {
		t.Fatalf("expected separate World News and Life Story panels on Wide Life view:\n%s", widePlain)
	}

	// Start live auto-play, then enqueue a Life Event and verify auto-pause -> auto-resume after decision!
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeySpace})
	if !m.Playing || cmd == nil {
		t.Fatalf("expected Space to start live auto-play, playing=%v cmd=%v", m.Playing, cmd != nil)
	}
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "intr_resume_test",
		StoryletID: "child_curiosity",
		Tick:       eng.State.Clock.Tick,
		Title:      kernel.NewTextRef("modern.story.child_curiosity.title", nil),
		Body:       kernel.NewTextRef("modern.story.child_curiosity.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "explore_books", Label: kernel.NewTextRef("modern.story.child_curiosity.choice_books", nil)},
			{ID: "outdoor_play", Label: kernel.NewTextRef("modern.story.child_curiosity.choice_play", nil)},
		},
	})
	// Stepping while Playing hits the pending interrupt -> pauses playback and marks ResumeAfterModal!
	m.StepOneMonth()
	if m.Playing || !m.HasModal("interrupt") || !m.ResumeAfterModal {
		t.Fatalf("expected Life Event to pause auto-play with auto-resume armed: playing=%v showIntr=%v resume=%v",
			m.Playing, m.HasModal("interrupt"), m.ResumeAfterModal)
	}

	// Verify Life Event modal wraps full narrative body (no truncation!) and displays exact pack effects.
	intrFrame := m.View()
	assertFrameGeometry(t, "interrupt_modal_wrapped", intrFrame, 120, 36)
	intrPlain := ansi.Strip(intrFrame)
	if !strings.Contains(intrPlain, "around you.") || strings.Contains(intrPlain, "wor...") || strings.Contains(intrPlain, "wor…") {
		t.Fatalf("expected full non-truncated body text in Life Event modal:\n%s", intrPlain)
	}
	if !strings.Contains(intrPlain, "Health +5") || !strings.Contains(intrPlain, "Education +3") {
		t.Fatalf("expected real stat effects beneath Life Event options:\n%s", intrPlain)
	}
	if strings.Contains(intrPlain, "cannot advance") {
		t.Fatalf("stale advance error leaked into Life Event modal:\n%s", intrPlain)
	}

	// Resolve Life Event via keyboard '2' -> MUST automatically resume live playback!
	_, resumeCmd := m.Update(keyRune('2'))
	if m.HasModal("interrupt") || !m.Playing || m.ResumeAfterModal || resumeCmd == nil {
		t.Fatalf("expected resolving Life Event to auto-resume playback: showIntr=%v playing=%v resume=%v cmd=%v",
			m.HasModal("interrupt"), m.Playing, m.ResumeAfterModal, resumeCmd != nil)
	}

	// Verify human-readable choice was recorded in Life Story without raw IDs.
	afterPlain := ansi.Strip(m.View())
	if strings.Contains(afterPlain, "child_curiosity") || strings.Contains(afterPlain, "Resolved event:") {
		t.Fatalf("raw event ID leaked into rendered Life Story:\n%s", afterPlain)
	}
	if !strings.Contains(afterPlain, "Early Curiosity") {
		t.Fatalf("expected human-readable 'Early Curiosity' entry in Life Story:\n%s", afterPlain)
	}
}

func TestEasyMarketsItemsTabDecisionQueueAndOpportunityAutoModal(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(4040, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         22,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     20_000_000,
		StartingEducation:   75,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	// 1. Easy Investing (default) + Pro Manual toggle [M] + Auto-Invest [A] + Easy Buy/Sell/Nav.
	m.ActiveTab = tui.TabMarkets
	easyPlain := ansi.Strip(m.View())
	assertFrameGeometry(t, "markets_easy_en", m.View(), 120, 36)
	if !strings.Contains(easyPlain, "Easy Investing") || !strings.Contains(easyPlain, "Pro Manual") {
		t.Fatalf("expected Easy Investing mode by default:\n%s", easyPlain)
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		assertFrameGeometry(t, "markets_easy_compact/"+lang, m.RenderFrame(), 120, 36)
	}
	m.Lang = "en"
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // opens Easy Index Fund preview
	if m.ActivePreview == nil {
		t.Fatal("expected Enter in Easy Investing to open preview")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // Tech Growth fund preview
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(keyRune('a'))
	if !m.HasModal("autoinvest") {
		t.Fatal("expected [A] on Easy Markets to open AutoInvestModal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // Bonds
	if m.AutoInvestMode != 1 {
		t.Fatalf("expected AutoInvestMode=1 after cycling row 0 in AutoInvestModal, got %d", m.AutoInvestMode)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // AutoInvestMode=2 (Index Fund)
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // AutoInvestBasis=cash_surplus for unconditional monthly sweep test
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.StepOneMonth() // triggers monthly Auto-Invest!
	m.ActiveOppID = ""
	for len(eng.State.PendingInterrupts) > 0 {
		intr := eng.State.PendingInterrupts[0]
		rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes})
	}
	m.CloseModal("interrupt")
	m.Update(keyRune('s')) // Easy Sell Holding opens LiquidationModal
	if !m.HasModal("liquidation") {
		t.Fatal("expected [S] on Easy Markets with holdings to open LiquidationModal")
	}
	m.Update(keyRune('1')) // Preset 1 preview
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(keyRune('m'))
	if !m.ProMarketsMode {
		t.Fatal("expected [M] to toggle Pro Manual markets mode")
	}
	assertFrameGeometry(t, "markets_pro_en", m.View(), 120, 36)

	// 2. Dedicated My Stuff & Shop tab (EN/RU, 120x36 & 80x24) + Buy/Sell/Property Rent keys + Decision Queue!
	rawItemBuy, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_laptop"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawItemBuy})
	m.ActiveTab = tui.TabItems
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			assertFrameGeometry(t, "items_tab/"+lang, m.View(), vp[0], vp[1])
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.Lang = "en"
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyDown}) // skip owned used_laptop (item 0 is youth_handheld_console, item 1 is used_laptop)
	m.Update(keyRune('b'))                  // buy catalog item preview
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdBuyItem {
		t.Fatalf("expected buy_item preview on Items tab, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m.Update(keyRune('s')) // sell owned item preview
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSellItem {
		t.Fatalf("expected sell_item preview on Items tab, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(tea.MouseMsg{X: 80, Y: 10, Button: tea.MouseButtonWheelDown})
	// Also test Launch Business with Manager [M] shortcut and Planned Queue cancel!
	m.ActiveTab = tui.TabBusiness
	m.Update(keyRune('m'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdStartBusiness {
		t.Fatalf("expected [M] on Business tab to open Start w/ Manager preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // queues it!
	if len(m.DecisionQueue) != 1 {
		t.Fatalf("expected queued start_business, got %d", len(m.DecisionQueue))
	}
	// Render Desk showing Planned Queue strip and cancel via RemoveQueuedDecision.
	m.ActiveTab = tui.TabDesk
	assertFrameGeometry(t, "desk_with_queue", m.View(), 120, 36)
	m.RemoveQueuedDecision(m.DecisionQueue[0].ID)
	if len(m.DecisionQueue) != 0 {
		t.Fatalf("expected empty queue after cancel, got %d", len(m.DecisionQueue))
	}

	// Schedule a relocation (takes 2 months — NOT instant!).
	m.ActiveTab = tui.TabWorld
	worldCities := eng.QueryWorld("en").Cities
	relocIdx := -1
	for i, ci := range worldCities {
		if !ci.IsCurrent && ci.EligibleNow {
			relocIdx = i
			break
		}
	}
	if relocIdx < 0 {
		for i, ci := range worldCities {
			if !ci.IsCurrent {
				relocIdx = i
				if act := eng.State.Entities.Get(eng.State.ActiveActorID); act != nil {
					if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson); okPC {
						modern.UpsertVisaRecord(&pc, modern.VisaRecord{
							CountryISO3:   ci.CountryISO3,
							Kind:          modern.VisaSkilledWork,
							GrantedAtTick: eng.State.Clock.Tick,
							ExpiresAtTick: eng.State.Clock.Tick + 1200,
							WorkRight:     modern.WorkRightFull,
						})
						_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
					}
				}
				break
			}
		}
	}
	if relocIdx >= 0 {
		m.CityCursor = relocIdx
	}
	m.Update(keyRune('r'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdRelocate {
		t.Fatalf("expected relocate preview, got %+v", m.ActivePreview)
	}
	origCity := eng.QueryHUD("en", "main").CityName
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.DecisionQueue) != 1 || m.DecisionQueue[0].RemainingMonths != 2 {
		t.Fatalf("expected relocate queued with 2 months implementation time, got %+v", m.DecisionQueue)
	}
	if eng.QueryHUD("en", "main").CityName != origCity {
		t.Fatal("expected relocation NOT to happen instantaneously before months elapse")
	}
	// Step 1 month -> still in queue (1 month left), still in original city.
	m.StepOneMonth()
	m.ActiveOppID = ""
	for len(eng.State.PendingInterrupts) > 0 {
		intr := eng.State.PendingInterrupts[0]
		rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes})
	}
	m.CloseModal("interrupt")
	if len(m.DecisionQueue) != 1 || m.DecisionQueue[0].RemainingMonths != 1 {
		t.Fatalf("expected 1 month remaining after 1 tick, got %+v", m.DecisionQueue)
	}
	// Step 2nd month -> resolve any interrupting storylet via UI so flushReadyDecision executes relocation!
	m.StepOneMonth()
	m.ActiveOppID = ""
	for len(eng.State.PendingInterrupts) > 0 {
		m.OpenModal("interrupt")
		m.InterruptCursor = 0
		m.Update(keyRune('1'))
	}
	m.CloseModal("interrupt")
	if len(m.DecisionQueue) != 0 || eng.QueryHUD("en", "main").CityName == origCity {
		t.Fatalf("expected relocation executed after 2 months, queue=%d city=%s", len(m.DecisionQueue), eng.QueryHUD("en", "main").CityName)
	}

	// 3. Brand-new Opportunity auto-opens as modal (pausing playback with auto-resume) and auto-resumes on choice!
	for id := range eng.Bundle.Storylets {
		eng.State.StoryletCooldowns[id] = eng.State.Clock.Tick + 100
	}
	m.Playing = true
	m.ActiveOppID = ""
	eng.State.Opportunities = append(eng.State.Opportunities, kernel.Opportunity{
		ID:        "fresh_auto_modal_opp",
		Kind:      "community_project",
		Title:     kernel.NewTextRef("modern.opp.community_project.title", map[string]kernel.ParamValue{"City": kernel.EntityParam(eng.State.Entities.ByKind(kernel.KindCity)[0])}),
		Detail:    kernel.NewTextRef("modern.opp.community_project.detail", map[string]kernel.ParamValue{"City": kernel.EntityParam(eng.State.Entities.ByKind(kernel.KindCity)[0])}),
		TargetID:  eng.State.Entities.ByKind(kernel.KindCity)[0],
		Resource:  "eur",
		Price:     0,
		ExpiresAt: eng.State.Clock.Tick + 6,
	})
	m.StepOneMonth()
	if m.ActiveOppID != "fresh_auto_modal_opp" || m.Playing || !m.ResumeAfterModal {
		t.Fatalf("expected brand-new opportunity to auto-open as modal and pause with auto-resume: opp=%q playing=%v resume=%v",
			m.ActiveOppID, m.Playing, m.ResumeAfterModal)
	}
	_, cmd := m.Update(keyRune('3')) // pass
	if m.ActiveOppID != "" || !m.Playing || cmd == nil {
		t.Fatalf("expected choosing opportunity option to close modal and auto-resume playback: opp=%q playing=%v cmd=%v",
			m.ActiveOppID, m.Playing, cmd != nil)
	}

	// 4. Minor Social view hides Marry / Have Child; non-Sandbox hides Switch!
	minorEng, _ := sim.NewPlayableModernEngine(5050, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeRandomBirth,
		StartingAge: 12,
	})
	mm := tui.NewModel(minorEng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	mm.ActiveTab = tui.TabSocial
	socPlain := ansi.Strip(mm.View())
	if strings.Contains(socPlain, "Marry") || strings.Contains(socPlain, "Have Child") || strings.Contains(socPlain, "Switch") {
		t.Fatalf("expected minor Random-Birth social bar to hide Marry/Have Child/Switch:\n%s", socPlain)
	}
}

func TestCauseOfDeathAndNerdFontIconModes(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(6060, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		StartingAge: 35,
		CountryISO3: "DEU",
		CityDefID:   "modern:city:berlin",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// 1. Cycle icon modes via [V]: Unicode -> Nerd Fonts -> ASCII -> Unicode with zero geometry overflow.
	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	if m.IconMode != tui.IconUnicode {
		t.Fatalf("expected default IconUnicode, got %v", m.IconMode)
	}
	assertFrameGeometry(t, "icons_unicode_120x36", m.View(), 120, 36)

	_, _ = m.Update(keyRune('v'))
	if m.IconMode != tui.IconNerd || !strings.Contains(m.StatusMsg, "Nerd Fonts") {
		t.Fatalf("expected IconNerd after first [V], got mode=%v msg=%q", m.IconMode, m.StatusMsg)
	}
	assertFrameGeometry(t, "icons_nerd_120x36", m.View(), 120, 36)
	m.Width, m.Height = 80, 24
	assertFrameGeometry(t, "icons_nerd_80x24", m.View(), 80, 24)
	m.Width, m.Height = 120, 36

	_, _ = m.Update(keyRune('v'))
	if m.IconMode != tui.IconASCII || !m.Theme.ASCII {
		t.Fatalf("expected IconASCII after second [V], got mode=%v ascii=%v", m.IconMode, m.Theme.ASCII)
	}
	assertFrameGeometry(t, "icons_ascii_120x36", m.View(), 120, 36)

	_, _ = m.Update(keyRune('v'))
	if m.IconMode != tui.IconUnicode || m.Theme.ASCII {
		t.Fatalf("expected wrap back to IconUnicode after third [V], got mode=%v ascii=%v", m.IconMode, m.Theme.ASCII)
	}

	// 2. Options{NerdFonts: true} initializes directly into Nerd Fonts mode & Cyrillic Russian labels work.
	mNF := tui.NewModel(eng, tui.Options{Lang: "ru", NerdFonts: true, ForceColorUnicode: true, Width: 120, Height: 36})
	if mNF.IconMode != tui.IconNerd || tui.IconModeLabel(tui.IconUnicode, true) != "Юникод" {
		t.Fatalf("expected NerdFonts init & RU label, got mode=%v", mNF.IconMode)
	}
	assertFrameGeometry(t, "icons_nerd_ru_120x36", mNF.View(), 120, 36)

	// 3. Explicit Cause of Death appears in QueryLifeSummary, Markdown Life Review, and End Screen (EN + RU).
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.DeathCauseKey = modern.DeathCauseChronicBurnout
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	actor.Alive = false

	sumEN := eng.QueryLifeSummary("en")
	if sumEN.DeathCauseKey != modern.DeathCauseChronicBurnout || !strings.Contains(sumEN.DeathCauseText, "stress") {
		t.Fatalf("unexpected EN death summary: %+v", sumEN)
	}
	mdEN, err := eng.ExportLifeReviewMarkdown("en")
	if err != nil || !strings.Contains(mdEN, "Cause of Death:") {
		t.Fatalf("expected Cause of Death in EN Life Review: err=%v md=%s", err, mdEN)
	}
	mdRU, err := eng.ExportLifeReviewMarkdown("ru")
	if err != nil || !strings.Contains(mdRU, "Причина смерти:") {
		t.Fatalf("expected Cause of Death in RU Life Review: err=%v md=%s", err, mdRU)
	}

	m.OpenModal("end_screen")
	endEN := ansi.Strip(m.RenderEndScreen(120, 36))
	if !strings.Contains(endEN, "Cause of death:") || !strings.Contains(endEN, "stress") {
		t.Fatalf("expected Cause of death on EN End Screen:\n%s", endEN)
	}
	m.Lang = "ru"
	endRU := ansi.Strip(m.RenderEndScreen(120, 36))
	if !strings.Contains(endRU, "Причина смерти:") || !strings.Contains(endRU, "стресс") {
		t.Fatalf("expected Cause of death on RU End Screen:\n%s", endRU)
	}
}

func TestV05HiddenRPGFogOfBirthVsSandboxDrawerAndTraits(t *testing.T) {
	t.Parallel()

	opts := sim.DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeRandomBirth
	opts.StartingAge = 24
	opts.StartingEducation = 85
	eng, err := sim.NewPlayableModernEngine(555, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Innate = modern.InnateAttributes{Intellect: 7, Physique: 11, Charisma: 12, Willpower: 10, Luck: 14}
	pc.CongenitalTraits = []string{modern.CongQuick, modern.CongLucky}
	pc.RevealedCongenital = []string{modern.CongQuick}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// 1. Normal mode: shows revealed natural trait + qualitative comfort-zone hint, NEVER leaks raw INT/PHY/CHA numbers.
	m := tui.NewModel(eng, tui.Options{Lang: "en", Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ShowDrawer = true
	m.ActiveTab = tui.TabCareer

	deskOut := ansi.Strip(m.View())
	assertFrameGeometry(t, "v05_normal_120x36", m.View(), 120, 36)
	if strings.Contains(deskOut, "INT 7") || strings.Contains(deskOut, "Soft Caps:") {
		t.Fatalf("Normal mode leaked hidden RPG numbers:\n%s", deskOut)
	}
	if !strings.Contains(deskOut, "Comfort zone passed") {
		t.Fatalf("expected Normal mode soft-cap qualitative cue in Inspect Drawer:\n%s", deskOut)
	}

	// 2. Life desk displays revealed Natural traits without overflowing 120x36 or 80x24.
	m.ActiveTab = tui.TabDesk
	m.ShowDrawer = false
	lifeOut := ansi.Strip(m.View())
	assertFrameGeometry(t, "v05_life_120x36", m.View(), 120, 36)
	if !strings.Contains(lifeOut, "Quick Learner") {
		t.Fatalf("expected revealed congenital trait 'Quick Learner' on Life Desk:\n%s", lifeOut)
	}
	m.Width = 80
	m.Height = 24
	assertFrameGeometry(t, "v05_life_80x24", m.View(), 80, 24)

	// 3. Sandbox mode: Inspect Drawer reveals full hidden RPG stats and exact Soft Caps.
	pc.Mode = modern.LaunchModeCustomBirth
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	m.Width = 120
	m.Height = 36
	m.ActiveTab = tui.TabCareer
	m.ShowDrawer = true
	sandboxOut := ansi.Strip(m.View())
	assertFrameGeometry(t, "v05_sandbox_120x36", m.View(), 120, 36)
	if !strings.Contains(sandboxOut, "INT 7") || !strings.Contains(sandboxOut, "Soft Caps:") {
		t.Fatalf("expected Sandbox Inspect Drawer to show full RPG attributes and Soft Caps:\n%s", sandboxOut)
	}
}

func TestV06EducationCampaignsAndMultiRungCareerUI(t *testing.T) {
	t.Parallel()

	opts := sim.DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeCustomBirth
	opts.CountryISO3 = "USA"
	opts.CityDefID = "modern:city:nyc"
	opts.StartingAge = 24
	opts.StartingEducation = 65
	opts.StartingCashUSD = 10_000_000
	eng, err := sim.NewPlayableModernEngine(620, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	m := tui.NewModel(eng, tui.Options{Lang: "en", Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabCareer

	// Verify Career tab shows clean profile + [U: Study Degree] + [H: Browse Jobs] without permanent Job Search Results box!
	careerOut := ansi.Strip(m.View())
	assertFrameGeometry(t, "v06_career_120x36", m.View(), 120, 36)
	if !strings.Contains(careerOut, "Study Degree") || !strings.Contains(careerOut, "Browse Jobs") {
		t.Fatalf("expected degree/browse-jobs buttons on clean Career tab:\n%s", careerOut)
	}
	if strings.Contains(careerOut, "Job Search Results") {
		t.Fatalf("permanent Job Search Results box must be removed from Career tab:\n%s", careerOut)
	}
	for _, rawTag := range []string{"[L1]", "[L2]", "[L3]", "[L4]", "[L5]"} {
		if strings.Contains(careerOut, rawTag) {
			t.Fatalf("raw rung tag %s leaked into Career tab:\n%s", rawTag, careerOut)
		}
	}

	// Pressing [H] on Career tab opens on-demand Job Search Modal; inside it, human-readable seniority grades appear,
	// [H] toggles Job Search Active live, and [K] cycles branch filter live!
	_, _ = m.Update(keyRune('h'))
	if !m.HasModal("job_search") {
		t.Fatal("expected [H] on Career tab to open Job Search Modal")
	}
	jobModalOut := ansi.Strip(m.View())
	assertFrameGeometry(t, "v010_job_search_modal_en_120x36", m.View(), 120, 36)
	if !strings.Contains(jobModalOut, "[Entry]") && !strings.Contains(jobModalOut, "[Middle]") {
		t.Fatalf("expected human-readable seniority badge inside Job Search Modal:\n%s", jobModalOut)
	}
	wasActive := eng.QueryCharacter("en").JobSearchActive
	_, _ = m.Update(keyRune('h'))
	if eng.QueryCharacter("en").JobSearchActive == wasActive && !eng.QueryCharacter("en").NotSeekingJob {
		t.Fatalf("expected [H] inside Job Search Modal to toggle job search mode")
	}
	_, _ = m.Update(keyRune('k'))
	if eng.QueryCharacter("en").JobSearchTargetBranch != modern.BranchIC {
		t.Fatalf("expected [K] inside Job Search Modal to cycle branch to IC, got %q", eng.QueryCharacter("en").JobSearchTargetBranch)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc}) // close Job Search Modal

	// Pressing [U] opens the 4-step Higher-Education Enrollment Modal; stepping through Tier -> Faculty -> Uni Tier & Seat -> Spec + Minor + Loan opens EnrollEducation preview.
	_, _ = m.Update(keyRune('u'))
	if !m.HasModal("education") {
		t.Fatal("expected [U] on Career tab to open interactive Education Modal")
	}
	assertFrameGeometry(t, "v08_edu_modal_step0_120x36", m.View(), 120, 36)
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // step 0 -> 1 (Faculty)
	assertFrameGeometry(t, "v08_edu_modal_step1_120x36", m.View(), 120, 36)
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // step 1 -> 2 (University Tier & Seat)
	assertFrameGeometry(t, "v0102_edu_modal_step2_120x36", m.View(), 120, 36)
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // step 2 -> 3 (Spec + Minor + Financing)
	_, _ = m.Update(keyRune('m'))                   // toggle optional Minor
	_, _ = m.Update(keyRune('f'))                   // toggle Deferred Student Loan
	assertFrameGeometry(t, "v08_edu_modal_step3_120x36", m.View(), 120, 36)
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // confirm -> ActionPreview
	if m.PendingCmd == nil || m.PendingCmd.Type != sim.CmdEnrollEducation {
		t.Fatalf("expected Education Modal confirm to open EnrollEducation preview, got %+v (status=%q)", m.PendingCmd, m.StatusMsg)
	}
	assertFrameGeometry(t, "v06_degree_preview_120x36", m.View(), 120, 36)

	// Verify Actions Hub contains v0.8/v0.10 Education, Job Search & Campaign entries.
	hub := m.Engine.QueryActionsHub("en", sim.ActionHubContext{})
	seen := map[string]bool{}
	for _, cat := range hub.Categories {
		for _, act := range cat.Actions {
			seen[act.ID] = true
		}
	}
	for _, wantID := range []string{"education:night_school", "education:open_university", "career:open_job_search", "career:toggle_job_search", "career:job_hunt_campaign", "biz:venture_pitch"} {
		if !seen[wantID] {
			t.Fatalf("missing Actions Hub entry %q", wantID)
		}
	}
}

func TestProactiveShopGatingAndWrappedLocalizedErrorModal(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(8801, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     22,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingCashUSD: 10_000, // $100 — cannot afford expensive shop items
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := tui.NewModel(eng, tui.Options{Lang: "ru", ForceColorUnicode: true, Width: 120, Height: 36})
	m.ActiveTab = tui.TabItems
	m.ItemsFocusCatalog = true

	// Select an unaffordable physical gear item and verify proactive UI gating blocks it upfront
	// AND verify Surface 2 credentials & Surface 3 subscriptions stay cleanly excluded from the Store catalog!
	items := eng.QueryItems("ru")
	targetIdx := -1
	for i, c := range items.Catalog {
		if c.Surface != "store" || c.Category == "credential" || c.Category == "subscription" {
			t.Fatalf("expected non-store item %q (%s/%s) excluded from Store catalog", c.DefID, c.Surface, c.Category)
		}
		if !c.EligibilityBlocked && c.PriceLocal > items.CashLocal && targetIdx < 0 {
			targetIdx = i
		}
	}
	if targetIdx < 0 {
		t.Fatal("expected at least one unaffordable gear item in Shop catalog")
	}
	m.ItemCatalogCursor = targetIdx
	shopPlain := ansi.Strip(m.View())
	if !strings.Contains(shopPlain, "[Нет средств]") {
		t.Fatalf("expected proactive [Нет средств] badge on unaffordable shop items:\n%s", shopPlain)
	}
	// Cycle [A] twice ("" -> tech_office -> mobility) so Commuter Car is pinned in viewport.
	m.Update(keyRune('a'))
	m.Update(keyRune('a'))
	mobPlain := ansi.Strip(m.View())
	if !strings.Contains(mobPlain, "Нужны водительские права") {
		t.Fatalf("expected Commuter Car driver's license gate in Store mobility aisle:\n%s", mobPlain)
	}
	m.ItemAisleFilter = ""
	m.ItemCatalogCursor = 0
	for _, ln := range strings.Split(shopPlain, "\n") {
		if strings.Contains(ln, "[Обучение]") && strings.Contains(ln, "[Недоступно]") {
			t.Fatalf("expected zero [Недоступно] locked credential clutter in Shop catalog line: %q", ln)
		}
	}

	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ActivePreview != nil {
		t.Fatalf("expected unaffordable shop item to be blocked upfront without opening Preview modal, got %+v", m.ActivePreview)
	}
	if !strings.Contains(m.StatusMsg, "Недостаточно средств") || strings.Contains(m.StatusMsg, "sim:") {
		t.Fatalf("expected localized Russian status message on blocked purchase, got %q", m.StatusMsg)
	}

	// Verify fallback RenderActionPreviewModal wraps localized RU error cleanly without raw English prefixes or truncation.
	rawBuy, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "workstation_pro"})
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBuy})
	errFrame := m.View()
	assertFrameGeometry(t, "ru_wrapped_error_preview_120x36", errFrame, 120, 36)
	errPlain := ansi.Strip(errFrame)
	if strings.Contains(errPlain, "sim: invalid command") || strings.Contains(errPlain, "workstation_pro") {
		t.Fatalf("raw untranslated error leaked into Action Preview modal:\n%s", errPlain)
	}
	if !strings.Contains(errPlain, "Недостаточно средств") {
		t.Fatalf("expected localized RU error inside Action Preview modal:\n%s", errPlain)
	}
}

func TestV07ProactivePaidStoryletDegreeTuitionGatingAndProfileUX(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(770, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       22,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   10_000, // $100 — cannot afford university tuition or $1,500 clinic_retreat
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.EarnedTraits = []string{modern.EarnedScholar, modern.EarnedSociable}
	pc.JobBoardDefIDs = []string{"lab_director"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	// 1. HUD Line 2 displays Education & full Reputation gauges + [Sandbox] pill across EN/RU viewports, and Desk About You shows Degrees: None,
	// Qualities (EarnedTraits), labeled Lifestyle, and active Focus effect hint!
	deskPlain := ansi.Strip(m.View())
	for _, want := range []string{"Education ", "Reputation ", "[Sandbox]", "Degrees: None", "Qualities:", "Lifestyle:", "(-stress, +health)"} {
		if !strings.Contains(deskPlain, want) {
			t.Fatalf("expected %q in Desk/HUD frame:\n%s", want, deskPlain)
		}
	}
	// Verify Education HUD gauge fits cleanly in RU across 120x36, 100x30, and 80x24 without clipping.
	m.Lang = "ru"
	for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
		m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
		ruFrame := m.View()
		assertFrameGeometry(t, "v08_hud_edu_ru", ruFrame, vp[0], vp[1])
		ruPlain := ansi.Strip(ruFrame)
		if vp[0] == 120 && !strings.Contains(ruPlain, "Образование ") {
			t.Fatalf("expected full Russian Образование HUD gauge at 120x36:\n%s", ruPlain)
		}
		if vp[0] <= 100 && !strings.Contains(ruPlain, "Обр.") {
			t.Fatalf("expected compact Russian Обр. HUD gauge at %dx%d:\n%s", vp[0], vp[1], ruPlain)
		}
	}
	m.Lang = "en"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// 2. Career tab removes [B: Laptop] & permanent job list, shows Degrees: None;
	// [U] opens the Education Modal where confirming cash enrollment with $100 blocks with localized "Not enough cash";
	// [H] opens Job Search Modal showing [No degree] on lab_director and blocking Enter on degree-gated role!
	m.ActiveTab = tui.TabCareer
	careerFrame := m.View()
	assertFrameGeometry(t, "v07_career_locked", careerFrame, 120, 36)
	careerPlain := ansi.Strip(careerFrame)
	if strings.Contains(careerPlain, "[B: Laptop]") {
		t.Fatalf("expected legacy [B: Laptop] button removed from Career toolbar:\n%s", careerPlain)
	}
	if !strings.Contains(careerPlain, "Degrees: None") {
		t.Fatalf("expected Degrees: None on Career tab:\n%s", careerPlain)
	}
	m.Update(keyRune('u'))
	if !m.HasModal("education") {
		t.Fatal("expected [U] to open Education Modal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // step 0 -> 1
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // step 1 -> 2 (University Tier & Seat)
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // step 2 -> 3 (Spec & Financing)
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // attempt cash enroll with $100 -> blocked with status message
	if m.ActivePreview != nil || !strings.Contains(m.StatusMsg, "Not enough cash") {
		t.Fatalf("expected unaffordable cash enroll blocked with status message instead of error modal, preview=%+v status=%q", m.ActivePreview, m.StatusMsg)
	}
	m.CloseModal("education")
	m.OpenJobSearchModal()
	jobModalPlain := ansi.Strip(m.View())
	if !strings.Contains(jobModalPlain, "[No degree]") {
		t.Fatalf("expected [No degree] lock on lab_director inside Job Search Modal:\n%s", jobModalPlain)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ActivePreview != nil || !strings.Contains(m.JobModalNotice, "Requires") {
		t.Fatalf("expected degree-blocked role rejected on Enter inside Job Search Modal, preview=%+v notice=%q", m.ActivePreview, m.JobModalNotice)
	}
	m.CloseModal("job_search")

	// 3. Interrupt modal dims unaffordable paid storylet choice with [Need cash] and blocks selecting it!
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "intr_v07_paid",
		StoryletID: "burnout_warning",
		Tick:       1,
		Title:      kernel.NewTextRef("modern.story.burnout.title", nil),
		Body:       kernel.NewTextRef("modern.story.burnout.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "rest_unpaid", Label: kernel.NewTextRef("modern.story.burnout.choice_rest", nil)},
			{ID: "clinic_retreat", Label: kernel.NewTextRef("modern.story.burnout.choice_clinic", nil)},
		},
	})
	m.OpenModal("interrupt")
	m.StatusMsg = ""
	intrPlain := ansi.Strip(m.View())
	if !strings.Contains(intrPlain, "[Need cash]") {
		t.Fatalf("expected [Need cash] badge on unaffordable clinic_retreat choice:\n%s", intrPlain)
	}
	// Attempting to select unaffordable choice '2' must stay open with localized status message!
	m.Update(keyRune('2'))
	if !m.HasModal("interrupt") || len(eng.State.PendingInterrupts) != 1 || !strings.Contains(m.StatusMsg, "Not enough cash") {
		t.Fatalf("expected unaffordable storylet choice blocked, showIntr=%v pending=%d status=%q",
			m.HasModal("interrupt"), len(eng.State.PendingInterrupts), m.StatusMsg)
	}
	// Selecting free fallback choice '1' resolves cleanly!
	m.Update(keyRune('1'))
	if m.HasModal("interrupt") || len(eng.State.PendingInterrupts) != 0 {
		t.Fatalf("expected free fallback choice to resolve interrupt cleanly")
	}

	// 4. Deceased Contacts Memorial section on [3] People & Family blocks Talk/Gift/Marry upfront in EN & RU.
	socBefore := eng.QuerySocial("en")
	if len(socBefore.Contacts) == 0 {
		t.Fatal("expected at least one social contact")
	}
	deadID := socBefore.Contacts[0].PersonID
	if deadEnt := eng.State.Entities.Get(deadID); deadEnt != nil {
		deadEnt.Alive = false
	}
	socAfter := eng.QuerySocial("en")
	if len(socAfter.Memorial) == 0 {
		t.Fatal("expected deceased contact to move into SocialView.Memorial")
	}
	m.ActiveTab = tui.TabSocial
	m.SocialCursor = len(socAfter.Contacts) + len(socAfter.Peers) // point at first Memorial contact
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		memFrame := m.View()
		assertFrameGeometry(t, "v08_social_memorial_"+lang, memFrame, 120, 36)
		memPlain := ansi.Strip(memFrame)
		wantHeading := "Memorial"
		if lang == "ru" {
			wantHeading = "Память"
		}
		if !strings.Contains(memPlain, wantHeading) {
			t.Fatalf("expected %q heading in Social view (%s):\n%s", wantHeading, lang, memPlain)
		}
	}
	m.Lang = "en"
	for _, k := range []rune{'g', 'v', 'm'} {
		m.StatusMsg = ""
		m.ActivePreview = nil
		m.Update(keyRune(k))
		if m.ActivePreview != nil || !strings.Contains(strings.ToLower(m.StatusMsg), "passed away") {
			t.Fatalf("expected deceased contact key %q blocked upfront, preview=%+v status=%q", string(k), m.ActivePreview, m.StatusMsg)
		}
	}

	// 5. Launch screen [V] cycles icon mode cleanly, and [R] draws a fresh entropy seed (not seed+1).
	m.OpenModal("launch_fork")
	m.LaunchMode = modern.LaunchModeRandomBirth
	prevIcons := m.IconMode
	m.Update(keyRune('v'))
	if m.IconMode == prevIcons {
		t.Fatal("expected [V] on Launch Screen to cycle icon mode")
	}
	prevSeed := m.Seed
	m.Update(keyRune('r'))
	if m.Seed == prevSeed || m.Seed == prevSeed+1 {
		t.Fatalf("expected [R] to roll a fresh entropy seed, got prev=%d next=%d", prevSeed, m.Seed)
	}
}

func TestV081LaunchScreenRegionFilterAnd186CountrySandboxPicker(t *testing.T) {
	t.Parallel()

	viewports := []struct {
		name string
		w, h int
	}{
		{"wide_120x36", 120, 36},
		{"mid_100x30", 100, 30},
		{"compact_80x24", 80, 24},
	}

	// 1. Verify Random Birth 7-region selector + Sandbox 186-country searchable picker geometry across all 3 viewports in EN & RU!
	for _, lang := range []string{"en", "ru"} {
		for _, ascii := range []bool{false, true} {
			eng, err := sim.NewModernEngine(8101, kernel.CadenceMonthly)
			if err != nil {
				t.Fatalf("NewModernEngine: %v", err)
			}
			m := tui.NewModel(eng, tui.Options{Lang: lang, ASCII: ascii, ForceColorUnicode: !ascii, Width: 120, Height: 36, StartOnFork: true})

			for _, vp := range viewports {
				m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
				m.LaunchMode = modern.LaunchModeRandomBirth
				randFrame := m.View()
				assertFrameGeometry(t, "v081_launch_random/"+lang+"/"+vp.name, randFrame, vp.w, vp.h)
				plainRand := ansi.Strip(randFrame)
				wantReg := "Whole World"
				if lang == "ru" {
					wantReg = "Весь мир"
				}
				if !strings.Contains(plainRand, wantReg) || !strings.Contains(plainRand, "v"+sim.SimVersion) {
					t.Fatalf("launch random (%s %s) missing region/version:\n%s", lang, vp.name, plainRand)
				}

				// Switch to Sandbox empty quick-select & live filtered query.
				m.LaunchMode = modern.LaunchModeCustomBirth
				m.LaunchSearchQuery = ""
				assertFrameGeometry(t, "v081_launch_sandbox_empty/"+lang+"/"+vp.name, m.View(), vp.w, vp.h)

				m.LaunchSearchQuery = "munich"
				if lang == "ru" {
					m.LaunchSearchQuery = "мюнх"
				}
				filtFrame := m.View()
				assertFrameGeometry(t, "v081_launch_sandbox_filter/"+lang+"/"+vp.name, filtFrame, vp.w, vp.h)
				plainFilt := ansi.Strip(filtFrame)
				wantCity := "Munich"
				if lang == "ru" {
					wantCity = "Мюнхен"
				}
				if !strings.Contains(plainFilt, wantCity) {
					t.Fatalf("launch sandbox filter (%s %s) missing %q:\n%s", lang, vp.name, wantCity, plainFilt)
				}
			}
		}
	}

	// 2. Keyboard region cycling via 'g', Cyrillic 'п', arrows, and mouse wheel; launching in Europe spawns strictly in Europe!
	engEU, err := sim.NewModernEngine(8110, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine EU: %v", err)
	}
	mEU := tui.NewModel(engEU, tui.Options{Lang: "en", Width: 120, Height: 36, StartOnFork: true})
	if mEU.LaunchBirthRegion != sim.BirthRegionWholeWorld {
		t.Fatalf("expected default BirthRegion whole_world, got %q", mEU.LaunchBirthRegion)
	}
	mEU.Update(keyRune('g')) // whole_world -> europe
	if mEU.LaunchBirthRegion != sim.BirthRegionEurope {
		t.Fatalf("expected 'g' to select europe, got %q", mEU.LaunchBirthRegion)
	}
	mEU.Update(keyRune('п')) // Cyrillic 'п' -> 'g': europe -> asia
	if mEU.LaunchBirthRegion != sim.BirthRegionAsia {
		t.Fatalf("expected Cyrillic 'п' to select asia, got %q", mEU.LaunchBirthRegion)
	}
	mEU.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp}) // asia -> europe
	if mEU.LaunchBirthRegion != sim.BirthRegionEurope {
		t.Fatalf("expected wheel up to return to europe, got %q", mEU.LaunchBirthRegion)
	}
	mEU.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if mEU.HasModal("launch_fork") || mEU.Engine.State.ActiveActorID == 0 {
		t.Fatalf("expected Launch Enter in Europe filter to spawn character")
	}

	// 3. Sandbox Launch Screen live typing in Cyrillic ("бангалор") + Backspace/Esc + Enter spawns directly in Bengaluru (IND) via Tick-0 SimLOD!
	engIND, err := sim.NewModernEngine(8120, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine IND: %v", err)
	}
	mIND := tui.NewModel(engIND, tui.Options{Lang: "ru", Width: 120, Height: 36, StartOnFork: true})
	mIND.Update(tea.KeyMsg{Type: tea.KeyTab})
	if mIND.LaunchMode != modern.LaunchModeCustomBirth {
		t.Fatal("expected Tab to switch Launch Screen into Sandbox mode")
	}
	for _, r := range "бангалор" {
		mIND.Update(keyRune(r))
	}
	if mIND.LaunchSearchQuery != "бангалор" {
		t.Fatalf("expected LaunchSearchQuery 'бангалор', got %q", mIND.LaunchSearchQuery)
	}
	// Backspace trims 1 rune, then re-type 'р', verify wheel and Enter launch directly into Bengaluru!
	mIND.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	mIND.Update(keyRune('р'))
	mIND.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	mIND.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if mIND.HasModal("launch_fork") || mIND.Engine.State.ActiveActorID == 0 {
		t.Fatalf("expected Sandbox Enter on Bengaluru to launch cleanly, status=%q", mIND.StatusMsg)
	}
	hudEN := mIND.Engine.QueryHUD("en", "main")
	hudRU := mIND.Engine.QueryHUD("ru", "main")
	if hudEN.CountryISO3 != "IND" || hudEN.CityName != "Bengaluru" || hudRU.CityName != "Бангалор" {
		t.Fatalf("expected Bengaluru / Бангалор (IND) launch, got en=%+v ru=%+v", hudEN, hudRU)
	}

	// 4. Sandbox Esc clears query first, second Esc returns to Random Birth; empty-match Enter shows notice cleanly.
	engEsc, _ := sim.NewModernEngine(8130, kernel.CadenceMonthly)
	mEsc := tui.NewModel(engEsc, tui.Options{Lang: "en", Width: 120, Height: 36, StartOnFork: true})
	mEsc.Update(tea.KeyMsg{Type: tea.KeyTab})
	for _, r := range "zzzznotacity" {
		mEsc.Update(keyRune(r))
	}
	mEsc.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !mEsc.HasModal("launch_fork") || mEsc.StatusMsg == "" {
		t.Fatal("expected Enter on empty search match to stay on Launch Screen with status notice")
	}
	mEsc.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if mEsc.LaunchSearchQuery != "" || mEsc.LaunchMode != modern.LaunchModeCustomBirth {
		t.Fatalf("expected first Esc to clear query while staying in Sandbox, query=%q mode=%q", mEsc.LaunchSearchQuery, mEsc.LaunchMode)
	}
	mEsc.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if mEsc.LaunchMode != modern.LaunchModeRandomBirth {
		t.Fatalf("expected second Esc to return to Random Birth, mode=%q", mEsc.LaunchMode)
	}
}

func TestV081EducationModalStep1StrictProgressionLocking(t *testing.T) {
	t.Parallel()

	// 1. USA Age-18 High School graduate: auto-focuses Bachelor's, renders locked tiers in EN & RU at 120x36 & 80x24,
	//    and hard-blocks advancing Step 1 on masters / mba / professional / phd.
	engUS, err := sim.NewPlayableModernEngine(8810, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       18,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   15_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("engUS: %v", err)
	}
	m := tui.NewModel(engUS, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.OpenEducationModal()
	if m.EduTierCursor != 1 || m.EduStep != 0 {
		t.Fatalf("expected OpenEducationModal to land on Bachelor's (idx 1) at Step 0, got cursor=%d step=%d", m.EduTierCursor, m.EduStep)
	}

	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v081_edu_step1_locked/"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			wantLock := "Locked"
			if lang == "ru" {
				wantLock = "Закрыто"
			}
			if !strings.Contains(plain, wantLock) {
				t.Fatalf("expected %q suffix on locked tiers (%s %dx%d):\n%s", wantLock, lang, vp[0], vp[1], plain)
			}
		}
	}
	m.Lang = "en"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// Try advancing Step 1 on Masters (idx 2), MBA (idx 3), Professional (idx 4), PhD (idx 5) -> MUST stay at EduStep == 0!
	for _, idx := range []int{2, 3, 4, 5} {
		m.EduTierCursor = idx
		m.EduStep = 0
		m.StatusMsg = ""
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if m.EduStep != 0 || !strings.Contains(m.StatusMsg, "Requires:") {
			t.Fatalf("tier idx %d must be hard-blocked at Step 1 on Enter, got step=%d status=%q", idx, m.EduStep, m.StatusMsg)
		}
		m.StatusMsg = ""
		m.Update(tea.KeyMsg{Type: tea.KeyRight})
		if m.EduStep != 0 || !strings.Contains(m.StatusMsg, "Requires:") {
			t.Fatalf("tier idx %d must be hard-blocked at Step 1 on Right, got step=%d status=%q", idx, m.EduStep, m.StatusMsg)
		}
	}

	// Grant Bachelor's -> Masters (idx 2) and MBA (idx 3) unlock to Step 2, while PhD (idx 5) stays blocked!
	actor := engUS.State.Entities.Get(engUS.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engUS.Components, modern.CompPerson)
	pc.Degrees = []string{modern.DegreeBachelors}
	pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA"}}
	_ = kernel.SetComponent(actor, engUS.Components, modern.CompPerson, pc)

	m.EduStep = 0
	m.EduTierCursor = 2 // Master's
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.EduStep != 1 {
		t.Fatalf("expected Master's unlocked after Bachelor's, got step=%d status=%q", m.EduStep, m.StatusMsg)
	}
	m.EduStep = 0
	m.EduTierCursor = 5 // PhD still locked
	m.StatusMsg = ""
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.EduStep != 0 || !strings.Contains(m.StatusMsg, "Master") {
		t.Fatalf("expected PhD still blocked with Bachelor's only, got step=%d status=%q", m.EduStep, m.StatusMsg)
	}

	// Grant Master's -> PhD (idx 5) unlocks cleanly!
	pc.Degrees = append(pc.Degrees, modern.DegreeMasters)
	pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{Tier: modern.DegreeMasters, MajorID: "cs_ict", CountryISO3: "USA"})
	_ = kernel.SetComponent(actor, engUS.Components, modern.CompPerson, pc)
	m.EduStep = 0
	m.EduTierCursor = 5
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.EduStep != 1 {
		t.Fatalf("expected PhD unlocked after earning Master's, got step=%d status=%q", m.EduStep, m.StatusMsg)
	}

	// 2. DEU Age-18 High School graduate: direct-entry Staatsexamen (idx 4) advances cleanly to Step 2!
	engDE, err := sim.NewPlayableModernEngine(8811, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       18,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   15_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("engDE: %v", err)
	}
	mDE := tui.NewModel(engDE, tui.Options{Lang: "ru", Width: 120, Height: 36})
	mDE.CloseModal("launch_fork")
	mDE.OpenEducationModal()
	mDE.EduTierCursor = 4 // Staatsexamen (direct-entry Professional)
	mDE.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if mDE.EduStep != 1 {
		t.Fatalf("expected DEU direct-entry Professional to advance Step 0 -> 1, got step=%d status=%q", mDE.EduStep, mDE.StatusMsg)
	}
}

func TestV082CareerResumeFieldFilterResignBusinessOwnerAndHomeStar(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(8282, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       28,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   30_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Degrees = []string{modern.DegreeBachelors}
	pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA", GradTick: 0}}
	pc.CareerHistory = []modern.TrackExperience{
		{TrackID: "tech", SectorID: "tech", TotalMonths: 62, PeakRung: 4, PeakBranch: modern.BranchIC, PeakRoleDefID: "senior_software_engineer", LastGradeKey: "senior", PeakRungTick: 0, LastWorkedTick: 0},
		{TrackID: "finance", SectorID: "finance", TotalMonths: 12, PeakRung: 1, PeakBranch: modern.BranchCore, PeakRoleDefID: "bank_teller", LastGradeKey: "entry", PeakRungTick: 0, LastWorkedTick: 0},
	}
	pc.JobSearchActive = true
	pc.JobSearchTargetTrack = "law"
	pc.JobBoardDefIDs = []string{"compliance_legal_analyst", "paralegal_specialist"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Seat active job so [R: Resign] renders & works!
	var firmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm)
		if ok && fc.CityID == pc.ResidenceCityID && fc.SectorID == "tech" {
			firmID = fid
			break
		}
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: firmID, EmployerCityID: pc.ResidenceCityID, EmployerCountryID: pc.ResidenceCountryID,
		CareerDefID: "senior_software_engineer", SectorID: "tech", TrackID: "tech",
		Branch: modern.BranchIC, GradeKey: "senior", Rung: 4, RemoteTier: modern.RemoteRegional,
		Currency: "usd", MonthlySalary: 1_500_000, BaseMonthlySalary: 1_500_000, BandwidthCost: 48, TenureMonths: 24,
	})

	for _, lang := range []string{"en", "ru"} {
		m := tui.NewModel(eng, tui.Options{Lang: lang, Width: 120, Height: 36})
		m.CloseModal("launch_fork")
		m.ActiveTab = tui.TabCareer

		wideFrame := m.View()
		assertFrameGeometry(t, "v082_career_wide_"+lang, wideFrame, 120, 36)
		plainWide := ansi.Strip(wideFrame)
		if lang == "en" {
			for _, want := range []string{"[R: Resign]", "Resume & Career History", "Browse Jobs"} {
				if !strings.Contains(plainWide, want) {
					t.Fatalf("wide EN career missing %q:\n%s", want, plainWide)
				}
			}
		} else {
			for _, want := range []string{"[R: Уволиться]", "Опыт работы и резюме", "Открыть вакансии"} {
				if !strings.Contains(plainWide, want) {
					t.Fatalf("wide RU career missing %q:\n%s", want, plainWide)
				}
			}
		}

		// Opening Job Search Modal shows [T: Field:], [K: Branch:], and Tip/Совет cleanly in 120x36 & 80x24!
		m.OpenJobSearchModal()
		jobModalFrame := m.View()
		assertFrameGeometry(t, "v082_job_modal_wide_"+lang, jobModalFrame, 120, 36)
		plainJobModal := ansi.Strip(jobModalFrame)
		if lang == "en" {
			for _, want := range []string{"[T: Field:", "[K: Branch:", "Tip:"} {
				if !strings.Contains(plainJobModal, want) {
					t.Fatalf("EN Job Search Modal missing %q:\n%s", want, plainJobModal)
				}
			}
		} else {
			for _, want := range []string{"[T: Сфера:", "[K: Ветка:", "Совет:"} {
				if !strings.Contains(plainJobModal, want) {
					t.Fatalf("RU Job Search Modal missing %q:\n%s", want, plainJobModal)
				}
			}
		}
		m.CloseModal("job_search")

		// Inspector drawer shows Resume section cleanly.
		m.ShowDrawer = true
		drawerFrame := m.View()
		assertFrameGeometry(t, "v082_career_drawer_"+lang, drawerFrame, 120, 36)
		m.ShowDrawer = false

		// Compact 80x24 reflow fits cleanly with zero overflow!
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		compactFrame := m.View()
		assertFrameGeometry(t, "v082_career_compact_"+lang, compactFrame, 80, 24)
	}

	// Test [R] / Cyrillic 'к' on Career tab opens CmdResignJob preview, and [T] / Cyrillic 'е' + [H] 3-state cycle inside Job Search Modal!
	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabCareer

	_, _ = m.Update(keyRune('к')) // Cyrillic ЙЦУКЕН for R (Resign)
	if m.PendingCmd == nil || m.PendingCmd.Type != sim.CmdResignJob {
		t.Fatalf("expected Cyrillic 'к' to queue CmdResignJob preview, got %+v", m.PendingCmd)
	}
	assertFrameGeometry(t, "v082_resign_preview_120x36", m.View(), 120, 36)
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // Confirm Resign -> executes immediately (0m)!
	if eng.QueryCharacter("en").Employed {
		t.Fatal("expected actor unemployed immediately after confirming Resign preview")
	}

	// Open Job Search Modal via [H] and verify [T], Cyrillic 'е', and [H] 3-state cycle!
	_, _ = m.Update(keyRune('h'))
	if !m.HasModal("job_search") {
		t.Fatal("expected [H] on Career tab to open Job Search Modal")
	}
	track0 := eng.QueryCharacter("en").JobSearchTargetTrack
	_, _ = m.Update(keyRune('t'))
	track1 := eng.QueryCharacter("en").JobSearchTargetTrack
	if track1 == track0 {
		t.Fatalf("expected [T] in Job Search Modal to cycle TargetTrack, stayed %q", track1)
	}
	_, _ = m.Update(keyRune('е')) // Cyrillic ЙЦУКЕН for T
	track2 := eng.QueryCharacter("en").JobSearchTargetTrack
	if track2 == track1 {
		t.Fatalf("expected Cyrillic 'е' in Job Search Modal to cycle TargetTrack, stayed %q", track2)
	}

	// Test [H] 3-state cycle inside Job Search Modal: Active -> Not Looking -> Off.
	_, _ = m.Update(keyRune('h'))
	if !eng.QueryCharacter("en").NotSeekingJob || eng.QueryCharacter("en").JobSearchActive {
		t.Fatalf("expected NotSeekingJob=true after [H] from Active, got %+v", eng.QueryCharacter("en"))
	}
	_, _ = m.Update(keyRune('h'))
	if eng.QueryCharacter("en").NotSeekingJob || eng.QueryCharacter("en").JobSearchActive {
		t.Fatalf("expected Off after [H] from Not Looking, got %+v", eng.QueryCharacter("en"))
	}
	m.CloseModal("job_search")

	// Test Business Owner display on Career tab + ★ Home / ★ Наш дом on Items tab!
	bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, NameRef: kernel.NewTextRef("modern.sector.tech", nil)})
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{CityID: pc.ResidenceCityID, SectorID: "tech", PlayerOwned: true, Currency: "usd"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns})
	propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true, NameRef: kernel.NewTextRef("modern.property.name", map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)})})
	_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{CityID: pc.ResidenceCityID, Currency: "usd", CurrentValue: 8_000_000, IsPrimary: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns})

	m.ActiveTab = tui.TabCareer
	m.Lang = "en"
	if out := ansi.Strip(m.View()); !strings.Contains(out, "Business Owner (1 firm)") {
		t.Fatalf("expected Business Owner (1 firm) on EN Career tab:\n%s", out)
	}
	m.Lang = "ru"
	if out := ansi.Strip(m.View()); !strings.Contains(out, "Предприниматель (1 бизнес)") {
		t.Fatalf("expected Предприниматель (1 бизнес) on RU Career tab:\n%s", out)
	}

	m.ActiveTab = tui.TabItems
	m.Lang = "en"
	if out := ansi.Strip(m.View()); !strings.Contains(out, "★ Home") {
		t.Fatalf("expected ★ Home on EN Items tab:\n%s", out)
	}
	m.Lang = "ru"
	if out := ansi.Strip(m.View()); !strings.Contains(out, "★ Наш дом") {
		t.Fatalf("expected ★ Наш дом on RU Items tab:\n%s", out)
	}
}

func TestV090EducationModal18FacultiesScrollingPaletteResearchAndSpouseGate(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(9501, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       26,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   30_000_000,
		StartingEducation: 90,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	// 1. Open [U] Education Modal -> Step 2 (all 18 faculties), scroll via keyboard (Down/PgDn/End/Home) & wheel at 120x36 and 80x24 in EN & RU!
	m.OpenEducationModal()
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // Step 0 -> Step 1 (Faculties)
	if m.EduStep != 1 {
		t.Fatalf("expected EduStep=1, got %d", m.EduStep)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	if m.EduFacultyCursor != 6 {
		t.Fatalf("expected PgDown to move EduFacultyCursor to 6, got %d", m.EduFacultyCursor)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	if m.EduFacultyCursor != 17 {
		t.Fatalf("expected End to reach faculty 18 (index 17), got %d", m.EduFacultyCursor)
	}
	_, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp})
	if m.EduFacultyCursor != 16 {
		t.Fatalf("expected WheelUp to move EduFacultyCursor to 16, got %d", m.EduFacultyCursor)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyHome})
	if m.EduFacultyCursor != 0 {
		t.Fatalf("expected Home to reset EduFacultyCursor to 0, got %d", m.EduFacultyCursor)
	}
	m.EduFacultyCursor = 12
	for _, vp := range []struct{ w, h int }{{120, 36}, {80, 24}} {
		m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			frame := m.View()
			assertFrameGeometry(t, "v090_edu_18fac_"+lang, frame, vp.w, vp.h)
			plain := ansi.Strip(frame)
			if !strings.Contains(plain, "13/18") {
				t.Fatalf("expected 13/18 faculty counter (%s %dx%d):\n%s", lang, vp.w, vp.h, plain)
			}
		}
	}
	m.CloseModal("education")
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// 2. Career tab & Inspect Drawer display Research & IP summary + enrolled Faculty & Specialization!
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.EnrolledDegree = modern.DegreePhD
	pc.EnrolledMajor = "cs_ict"
	pc.EnrolledSpecialization = "ai_data"
	pc.DegreeMonthsLeft = 36
	pc.PublicationsCount = 2
	pc.Patents = []modern.PatentRecord{{ID: "pat_1", TitleKey: "modern.patent.sector.tech", SectorID: "tech"}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	m.ActiveTab = tui.TabCareer
	m.ShowDrawer = true
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		frame := m.View()
		assertFrameGeometry(t, "v090_career_research_"+lang, frame, 120, 36)
		plain := ansi.Strip(frame)
		if lang == "en" && (!strings.Contains(plain, "Research: 2 papers · 1 patents") || !strings.Contains(plain, "AI & Data")) {
			t.Fatalf("expected EN Research & Specialization on Career tab:\n%s", plain)
		}
		if lang == "ru" && (!strings.Contains(plain, "Наука: 2 публ. · 1 пат.") || !strings.Contains(plain, "ИИ")) {
			t.Fatalf("expected RU Research & Specialization on Career tab:\n%s", plain)
		}
	}
	m.ShowDrawer = false

	// 3. Actions Hub [/] exposes publish_paper, file_patent, spinout_deep_tech in EN & RU!
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		hub := m.Engine.QueryActionsHub(lang, sim.ActionHubContext{})
		seen := map[string]bool{}
		for _, cat := range hub.Categories {
			for _, act := range cat.Actions {
				seen[act.ID] = true
			}
		}
		for _, want := range []string{"education:publish_paper", "education:file_patent", "biz:spinout_deep_tech"} {
			if !seen[want] {
				t.Fatalf("missing Actions Hub item %q (%s)", want, lang)
			}
		}
	}

	// 4. Playtest Fix 3 + v0.13.2: [3] People opens Family Planning Modal on [H], and Row 0 natural TTC rejects single actors!
	m.ActiveTab = tui.TabSocial
	m.Lang = "en"
	m.StatusMsg = ""
	m.ActivePreview = nil
	_, _ = m.Update(keyRune('h'))
	if !m.HasModal("family_plan") || m.ActivePreview != nil {
		t.Fatalf("expected [H] on TabSocial to open FamilyPlanModal, modal=%v preview=%+v", m.HasModal("family_plan"), m.ActivePreview)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ActivePreview != nil || !strings.Contains(m.FamilyPlanNotice, "spouse") {
		t.Fatalf("expected single actor natural TTC blocked inside FamilyPlanModal, preview=%+v notice=%q", m.ActivePreview, m.FamilyPlanNotice)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
}

func TestV010ActionsHubMortgageMinimizeDockCleanCareerDossierSettingsAndBundledFixes(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1099, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       26,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   30_000_000,
		StartingEducation: 78,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:credit_score"] = 760
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.EnrolledDegree = modern.DegreeBachelors
	pc.EnrolledMajor = "cs_ict"
	pc.EnrolledSpecialization = "ai_data"
	pc.DegreeMonthsLeft = 30
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 1, CareerDefID: "senior_software_engineer", Currency: "eur",
		MonthlySalary: 1_200_000, BaseMonthlySalary: 1_200_000, BandwidthCost: 48,
	})

	cfgPath := t.TempDir() + "/config.yaml"
	m := tui.NewModel(eng, tui.Options{
		Lang:              "en",
		ForceColorUnicode: true,
		NerdFonts:         true,
		Width:             120,
		Height:            36,
		ConfigPath:        cfgPath,
	})
	m.CloseModal("launch_fork")

	// 1. Strict Auto-Hide Empty Opportunities Panel + Bundled Fix #9 (Enrolled Faculty/Spec on [1] Life + [i] Drawer)
	//    + Bundled Fix #11 (Full Reputation / Репутация + Nerd Font icon in Wide HUD, Rep/Реп. at 80x24)
	//    + Bundled Fix #13 (/mo & /мес. clarity on Monthly Budget Rent & Food line)!
	ws.Opportunities = nil
	m.MinimizedModals = nil
	m.ActiveTab = tui.TabDesk
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		wide := m.View()
		assertFrameGeometry(t, "v010_life_autohide_wide_"+lang, wide, 120, 36)
		plain := ansi.Strip(wide)
		if lang == "en" {
			if strings.Contains(plain, "No active opportunities") {
				t.Fatalf("empty Opportunities placeholder must be hidden:\n%s", plain)
			}
			if !strings.Contains(plain, "Reputation") || !strings.Contains(plain, "󰓎 ") {
				t.Fatalf("expected full Reputation label + Nerd Font icon in 120x36 EN HUD:\n%s", plain)
			}
			if !strings.Contains(plain, "CS & ICT") || !strings.Contains(plain, "AI & Data") {
				t.Fatalf("expected enrolled Faculty/Specialization on [1] Life (EN):\n%s", plain)
			}
			if !strings.Contains(plain, "/mo (Rent:") {
				t.Fatalf("expected /mo unit on EN Rent & Food budget line:\n%s", plain)
			}
		} else {
			if strings.Contains(plain, "Активных возможностей нет") {
				t.Fatalf("empty Opportunities placeholder (RU) must be hidden:\n%s", plain)
			}
			if !strings.Contains(plain, "Репутация") || !strings.Contains(plain, "󰓎 ") {
				t.Fatalf("expected full Репутация label + Nerd Font icon in 120x36 RU HUD:\n%s", plain)
			}
			if !strings.Contains(plain, "ИИ") && !strings.Contains(plain, "Компьютер") && !strings.Contains(plain, "Информат") {
				t.Fatalf("expected enrolled Faculty/Specialization on [1] Life (RU):\n%s", plain)
			}
			if !strings.Contains(plain, "/мес. (Жильё:") {
				t.Fatalf("expected /мес. unit on RU Rent & Food budget line:\n%s", plain)
			}
		}
		// Inspector Drawer on [1] Life also renders Enrolled Faculty/Spec cleanly!
		m.ShowDrawer = true
		drawerPlain := ansi.Strip(m.View())
		assertFrameGeometry(t, "v010_drawer_enrolled_"+lang, m.View(), 120, 36)
		if lang == "en" && !strings.Contains(drawerPlain, "Studying:") {
			t.Fatalf("expected Studying line in [i] Inspector Drawer (EN):\n%s", drawerPlain)
		}
		m.ShowDrawer = false

		// Compact 80x24 falls back cleanly to Rep / Реп. without clipping.
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		compactPlain := ansi.Strip(m.View())
		assertFrameGeometry(t, "v010_life_compact_"+lang, m.View(), 80, 24)
		if lang == "en" && !strings.Contains(compactPlain, "Rep ") {
			t.Fatalf("expected compact Rep label at 80x24:\n%s", compactPlain)
		}
		if lang == "ru" && !strings.Contains(compactPlain, "Реп. ") {
			t.Fatalf("expected compact Реп. label at 80x24:\n%s", compactPlain)
		}
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	}

	// 2. Modal Minimize to Opportunities Dock + Pause Lock (blocks Space/., allows tab inspection, restores exact state)!
	m.Lang = "en"
	m.OpenEducationModal()
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // Step 0 -> Step 1
	if m.EduStep != 1 {
		t.Fatalf("expected EduStep=1 before minimize, got %d", m.EduStep)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab}) // Minimize!
	if m.HasModal("education") || len(m.MinimizedModals) != 1 || m.Playing {
		t.Fatalf("expected EducationModal minimized cleanly, show=%v dock=%d playing=%v", m.HasModal("education"), len(m.MinimizedModals), m.Playing)
	}
	dockPlain := ansi.Strip(m.View())
	assertFrameGeometry(t, "v010_minimized_dock_en_120x36", m.View(), 120, 36)
	if !strings.Contains(dockPlain, "[Paused: 1]") {
		t.Fatalf("expected [Paused: 1] HUD badge when modal is minimized:\n%s", dockPlain)
	}
	// Player can freely inspect [2] Career while modal is minimized!
	_, _ = m.Update(keyRune('2'))
	if m.ActiveTab != tui.TabCareer {
		t.Fatalf("expected free navigation to Career tab while modal minimized, got tab=%v", m.ActiveTab)
	}
	// Pressing Space or '.' while a modal is minimized MUST NOT advance tick — it reopens the minimized modal!
	tickBefore := ws.Clock.Tick
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace})
	if ws.Clock.Tick != tickBefore || !m.HasModal("education") || m.EduStep != 1 || len(m.MinimizedModals) != 0 {
		t.Fatalf("Pause Lock failed: tick=%d/%d showEdu=%v step=%d dock=%d", ws.Clock.Tick, tickBefore, m.HasModal("education"), m.EduStep, len(m.MinimizedModals))
	}
	m.CloseModal("education")

	// 3. On-Demand Home Mortgage Modal ([5] Items [M: Buy Home] -> 20%/30%/50% + Primary/Rental -> Preview)!
	m.ActiveTab = tui.TabItems
	itemsOut := ansi.Strip(m.View())
	assertFrameGeometry(t, "v010_items_homequote_en_120x36", m.View(), 120, 36)
	if !strings.Contains(itemsOut, "Buy Home") {
		t.Fatalf("expected [M: Buy Home] button on Items tab even with 0 properties:\n%s", itemsOut)
	}
	_, _ = m.Update(keyRune('m'))
	if !m.HasModal("mortgage") {
		t.Fatal("expected [M] on Items tab to open Mortgage Modal")
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		assertFrameGeometry(t, "v010_mortgage_modal_120x36_"+lang, m.View(), 120, 36)
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		assertFrameGeometry(t, "v010_mortgage_modal_80x24_"+lang, m.View(), 80, 24)
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	}
	m.Lang = "en"
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})  // 30% down preset
	_, _ = m.Update(keyRune('p'))                   // toggle Primary/Rental
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // confirm -> CmdTakeMortgage Preview!
	if m.HasModal("mortgage") || m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdTakeMortgage {
		t.Fatalf("expected Mortgage Modal Enter to route into CmdTakeMortgage Preview, show=%v prev=%+v status=%q", m.HasModal("mortgage"), m.ActivePreview, m.MortNotice)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 4. Styled Native TUI Final Life Dossier (RTM #52) — ZERO raw Markdown syntax in EN & RU across 120x36 & 80x24!
	m.OpenLifeReview()
	if !m.HasModal("life_review") {
		t.Fatal("expected OpenLifeReview to open Life Dossier modal")
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range []struct{ w, h int }{{120, 36}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
			frame := m.View()
			assertFrameGeometry(t, "v010_native_dossier_"+lang, frame, vp.w, vp.h)
			plain := ansi.Strip(frame)
			for _, rawMD := range []string{"## ", "**", "\n- "} {
				if strings.Contains(plain, rawMD) {
					t.Fatalf("raw Markdown %q leaked into native TUI Life Dossier (%s %dx%d):\n%s", rawMD, lang, vp.w, vp.h, plain)
				}
			}
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 5. [F2] Persistent Settings Modal (RTM #45) — live DisplayCurrency/Units switching + atomic config.yaml save!
	m.Lang = "en"
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyF2})
	if !m.HasModal("settings") {
		t.Fatal("expected [F2] to open Settings Modal")
	}
	// Move to row 1 (Display Currency) -> Right ('usd'), row 2 (Units) -> Right ('imperial'), press 's' to save!
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	assertFrameGeometry(t, "v010_settings_en_120x36", m.View(), 120, 36)
	m.Lang = "ru"
	assertFrameGeometry(t, "v010_settings_ru_120x36", m.View(), 120, 36)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	assertFrameGeometry(t, "v010_settings_ru_80x24", m.View(), 80, 24)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	_, _ = m.Update(keyRune('s')) // Save to disk!
	if m.SettingsDirty {
		t.Fatalf("expected SettingsDirty=false after Save, notice=%q", m.SettingsNotice)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 6. Proactive [V: Send Gift] gating in [3] People & Family when cash is too low!
	engPoor, err := sim.NewPlayableModernEngine(1098, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     22,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingCashUSD: 500, // $5 — cannot afford gift!
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine poor: %v", err)
	}
	mp := tui.NewModel(engPoor, tui.Options{Lang: "ru", ForceColorUnicode: true, Width: 120, Height: 36})
	mp.CloseModal("launch_fork")
	mp.ActiveTab = tui.TabSocial
	mp.StatusMsg = ""
	_, _ = mp.Update(keyRune('v'))
	if mp.ActivePreview != nil || mp.StatusMsg == "" {
		t.Fatalf("expected proactive [V: Подарок] gating when cash too low, preview=%+v status=%q", mp.ActivePreview, mp.StatusMsg)
	}

	// 7. Comprehensive keyboard + mouse wheel + Intent dispatch coverage across Actions Hub, Settings, Mortgage, Job Search & Dossier!
	m.Lang = "en"
	m.OpenActionsHub()
	for _, k := range []tea.KeyMsg{
		keyRune('2'), keyRune('5'), keyRune('8'),
		{Type: tea.KeyTab},
		{Type: tea.KeyShiftTab},
		{Type: tea.KeyRight},
		{Type: tea.KeyDown},
		{Type: tea.KeyUp},
		{Type: tea.KeyPgDown},
		{Type: tea.KeyPgUp},
		{Type: tea.KeyEnd},
		{Type: tea.KeyHome},
		{Type: tea.KeyLeft},
	} {
		_, _ = m.Update(k)
	}
	_, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	_, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp})
	// Selecting a blocked action (Voluntary Retirement at Age 26) shows block notice in Hub footer without closing Hub!
	_, _ = m.Update(keyRune('1'))
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.HasModal("actions_hub") || m.HubNotice == "" {
		t.Fatalf("expected Enter on blocked Hub action to stay open and set HubNotice, open=%v notice=%q", m.HasModal("actions_hub"), m.HubNotice)
	}
	// Trigger System & Tools intents via Hub fuzzy search (Settings, Graph, Dossier, Help, Inspector, Lang, Icons).
	for _, q := range []string{"settings", "journal", "dossier", "help", "inspector", "language", "icon"} {
		m.OpenActionsHub()
		m.HubQuery = q
		m.HubActionCursor = 0
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m.CloseModal("settings")
		m.CloseModal("journal_graph")
		m.CloseModal("life_review")
		m.CloseModal("help")
		m.ShowDrawer = false
		m.CloseModal("actions_hub")
	}
	m.Lang = "en"

	// Cycle ALL 10 rows of Settings Modal + wheel + Reset Defaults [R].
	m.OpenSettingsModal()
	for row := 0; row < 10; row++ {
		m.SettingsCursor = row
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	_, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	_, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp})
	_, _ = m.Update(keyRune('r')) // Reset defaults
	assertFrameGeometry(t, "v010_settings_reset_en", m.View(), 120, 36)
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Exercise Mortgage Modal wheel, Tab minimize, and Job Search Modal wheel/paging/Tab minimize!
	m.OpenMortgageModal()
	_, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	_, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp})
	_, _ = m.Update(keyRune('t'))
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab}) // minimize Mortgage Modal
	if m.HasModal("mortgage") || len(m.MinimizedModals) != 1 {
		t.Fatalf("expected MortgageModal minimized, show=%v dock=%d", m.HasModal("mortgage"), len(m.MinimizedModals))
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("mortgage") {
		t.Fatal("expected ReopenMinimizedModal to restore MortgageModal")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	m.OpenJobSearchModal()
	for _, k := range []tea.KeyMsg{{Type: tea.KeyPgDown}, {Type: tea.KeyPgUp}, {Type: tea.KeyEnd}, {Type: tea.KeyHome}} {
		_, _ = m.Update(k)
	}
	_, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	_, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab}) // minimize Job Search Modal
	if m.HasModal("job_search") || len(m.MinimizedModals) != 1 {
		t.Fatalf("expected JobSearchModal minimized, show=%v dock=%d", m.HasModal("job_search"), len(m.MinimizedModals))
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("job_search") {
		t.Fatal("expected ReopenMinimizedModal to restore JobSearchModal")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Exercise Life Dossier scroll keys (PgDn, PgUp, End, Home, L) with rich assets!
	m.OpenLifeReview()
	for _, k := range []tea.KeyMsg{{Type: tea.KeyPgDown}, {Type: tea.KeyPgUp}, {Type: tea.KeyEnd}, {Type: tea.KeyHome}, keyRune('l')} {
		_, _ = m.Update(k)
	}
	assertFrameGeometry(t, "v010_dossier_scrolled_ru", m.View(), 120, 36)
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
}

func TestV0101NonWorkingStatusesLicenseAndBlockedChoices(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(2026, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         26,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     1_500_000, // $15k — mid runway (~5m), neither hardship nor $500k/24m independence
		StartingEducation:   60,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabDesk

	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Helper to assert [1] Life renders expected occupation status in EN & RU across 120x36 and 80x24.
	assertStatus := func(tag, wantEN, wantRU string) {
		t.Helper()
		for _, tc := range []struct {
			lang string
			want string
		}{{"en", wantEN}, {"ru", wantRU}} {
			m.Lang = tc.lang
			for _, vp := range []struct{ w, h int }{{120, 36}, {80, 24}} {
				m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
				frame := m.View()
				assertFrameGeometry(t, tag+"_"+tc.lang, frame, vp.w, vp.h)
				if vp.w == 120 {
					plain := ansi.Strip(frame)
					if !strings.Contains(plain, tc.want) {
						t.Fatalf("%s (%s %dx%d) missing %q in:\n%s", tag, tc.lang, vp.w, vp.h, tc.want, plain)
					}
				}
			}
		}
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		m.Lang = "en"
	}

	// 1. Default unemployed adult not actively job hunting with moderate savings.
	assertStatus("between_jobs", "Between Jobs / Not Seeking Work", "Без работы / Не ищет работу")

	// 2. Actively Looking for Work.
	pc.JobSearchActive = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	assertStatus("looking_for_work", "Actively Looking for Work", "Активный поиск работы")
	pc.JobSearchActive = false

	// 3. Financial Hardship when insolvent / bankrupt.
	pc.BankruptUntilTick = eng.State.Clock.Tick + 12
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	assertStatus("financial_hardship", "Financial Hardship / Struggling", "Финансовые трудности")
	pc.BankruptUntilTick = 0

	// 4. Financially Independent when net worth >= $500k.
	_ = eng.State.Ledger.Transfer(eng.State.Clock.Tick, eng.CapPoolID, actor.ID, "eur", 60_000_000, "test:wealth_grant", true)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	assertStatus("financially_independent", "Financially Independent", "Финансово независим")

	// 5. Business Owner priority over passive wealth.
	biz := eng.State.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
		SectorID:    "consumer",
		Currency:    "eur",
		Headcount:   4,
		PlayerOwned: true,
	})
	ownsRel := eng.State.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})
	assertStatus("business_owner", "Business Owner", "Владелец бизнеса")
	eng.State.Graph.Remove(ownsRel.ID)

	// 6. Retired priority over savings / non-working.
	pc.Retired = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	assertStatus("retired", "Retired", "На пенсии")
	pc.Retired = false

	// 7. Incarcerated priority over degree / work.
	pc.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	assertStatus("incarcerated", "Incarcerated", "В заключении")
	pc.LegalStatus = modern.LegalStatusClean
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// 8. Surface 1 Store blocks Commuter Car without Drivers License, while Career [L] Credentials modal offers Driver's License.
	m.ActiveTab = tui.TabItems
	m.ItemsFocusCatalog = true
	m.ItemAisleFilter = "mobility"
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		frame := m.View()
		assertFrameGeometry(t, "v0105_store_mobility_"+lang, frame, 120, 36)
		plain := ansi.Strip(frame)
		wantCar := "Commuter Car"
		if lang == "ru" {
			wantCar = "Городской автомобиль"
		}
		if !strings.Contains(plain, wantCar) {
			t.Fatalf("expected %q in Store mobility aisle (%s):\n%s", wantCar, lang, plain)
		}
	}
	m.ItemAisleFilter = ""
	m.ActiveTab = tui.TabCareer
	m.Update(keyRune('l'))
	if !m.HasModal("credentials") {
		t.Fatalf("expected [L] on TabCareer to open Credentials modal")
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		frame := m.View()
		assertFrameGeometry(t, "v0105_credentials_license_"+lang, frame, 120, 36)
		plain := ansi.Strip(frame)
		wantLic := "Driver's License"
		if lang == "ru" {
			wantLic = "Водительские права"
		}
		if !strings.Contains(plain, wantLic) {
			t.Fatalf("expected %q in Credentials modal (%s):\n%s", wantLic, lang, plain)
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 9. Interrupt Modal dims congenital-blocked choice & refuses Enter resolution without trait spoilers!
	pc.CongenitalTraits = append(pc.CongenitalTraits, modern.CongLame)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	eng.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "intr_child_talent_lame",
		StoryletID: "child_talent",
		Title:      kernel.NewTextRef("modern.story.child_talent.title", nil),
		Body:       kernel.NewTextRef("modern.story.child_talent.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "science_club", Label: kernel.NewTextRef("modern.story.child_talent.choice_science", nil)},
			{ID: "sports_team", Label: kernel.NewTextRef("modern.story.child_talent.choice_sports", nil)},
			{ID: "skip_clubs", Label: kernel.NewTextRef("modern.story.child_talent.choice_skip", nil)},
		},
	}}
	m.OpenModal("interrupt")
	m.InterruptCursor = 1 // sports_team — blocked by CongLame!
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		modalFrame := m.RenderInterruptModal(eng.State.PendingInterrupts[0], 120, 36)
		assertFrameGeometry(t, "v0101_interrupt_blocked_"+lang, modalFrame, 120, 36)
		plainModal := ansi.Strip(modalFrame)
		if strings.Contains(plainModal, "Trait:") || strings.Contains(plainModal, "Черта:") {
			t.Fatalf("trait grant spoiler leaked into interrupt modal (%s):\n%s", lang, plainModal)
		}
		wantLock := "[Condition locked]"
		if lang == "ru" {
			wantLock = "[Недоступно по состоянию]"
		}
		if !strings.Contains(plainModal, wantLock) {
			t.Fatalf("expected %q lock badge in interrupt modal (%s):\n%s", wantLock, lang, plainModal)
		}
	}
	m.Lang = "en"
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.HasModal("interrupt") || len(eng.State.PendingInterrupts) != 1 || m.StatusMsg == "" {
		t.Fatalf("expected Enter on congenital-blocked choice to stay in interrupt modal with StatusMsg, show=%v pend=%d msg=%q", m.HasModal("interrupt"), len(eng.State.PendingInterrupts), m.StatusMsg)
	}
}

func TestV0101PlaytestHotfixTUI(t *testing.T) {
	t.Parallel()

	// 1. rerollLaunchSeed retains RunLog across engine replacement and logs [REROLL] + subsequent commands.
	eng0, err := sim.NewModernEngine(101, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	var logBuf bytes.Buffer
	rl := sim.NewWriterRunLogger(&logBuf)
	eng0.SetRunLogger(rl)
	m := tui.NewModel(eng0, tui.Options{
		Lang:              "en",
		StartOnFork:       true,
		RunLog:            rl,
		Seed:              101,
		ForceColorUnicode: true,
		Width:             120,
		Height:            36,
	})
	m.LaunchMode = modern.LaunchModeRandomBirth
	_, _ = m.Update(keyRune('r'))
	if m.Seed == 101 || m.Engine == eng0 {
		t.Fatalf("expected [R] on launch screen to reroll seed and replace engine, seed=%d sameEngine=%v", m.Seed, m.Engine == eng0)
	}
	if !strings.Contains(logBuf.String(), "[REROLL]") {
		t.Fatalf("expected [REROLL] entry in RunLog, got:\n%s", logBuf.String())
	}
	rawFocus, _ := sim.MarshalPayload(sim.SetFocusPayload{Focus: kernel.FocusUpskill})
	if _, err := m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdSetFocus, Payload: rawFocus}); err != nil {
		t.Fatalf("CmdSetFocus on rerolled engine: %v", err)
	}
	if !strings.Contains(logBuf.String(), "[CMD]") || !strings.Contains(logBuf.String(), sim.CmdSetFocus) {
		t.Fatalf("expected [CMD] logged by retained RunLog after reroll, got:\n%s", logBuf.String())
	}

	// 2. Berlin Education Modal formats zero cost in EUR (€0 / €0) rather than hardcoded USD ($0).
	eng, err := sim.NewPlayableModernEngine(2027, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       24,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   5_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine Berlin: %v", err)
	}
	m2 := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m2.CloseModal("launch_fork")
	m2.ActiveTab = tui.TabDesk
	m2.OpenEducationModal()
	eduFrame := m2.View()
	assertFrameGeometry(t, "v0101_edu_berlin_eur", eduFrame, 120, 36)
	if strings.Contains(ansi.Strip(eduFrame), "($0)") {
		t.Fatalf("expected Berlin Education Modal not to hardcode ($0):\n%s", ansi.Strip(eduFrame))
	}
	_, _ = m2.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 3. [T] / Cyrillic 'е' / [K] refresh JobBoardDefIDs even when JobSearchActive == false and when cycling back to Auto.
	pauseRaw, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{Active: false})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: pauseRaw}); err != nil {
		t.Fatalf("pause job search: %v", err)
	}
	m2.OpenJobSearchModal()
	_, _ = m2.Update(keyRune('t'))
	chT := eng.QueryCharacter("en")
	if chT.JobSearchTargetTrack == "" {
		t.Fatal("expected [T] from Auto to pick a non-empty target track")
	}
	for _, row := range chT.Careers {
		if row.TrackID != chT.JobSearchTargetTrack {
			t.Fatalf("expected strict track %q on board after [T], found %q", chT.JobSearchTargetTrack, row.TrackID)
		}
	}
	// Press 'k' to cycle branch and verify Actions Hub [H] preserves both track and branch across all 3 states.
	_, _ = m2.Update(keyRune('k'))
	chK := eng.QueryCharacter("en")
	if chK.JobSearchTargetBranch == "" {
		t.Fatal("expected [K] to select non-empty branch")
	}
	wantTrack, wantBranch := chK.JobSearchTargetTrack, chK.JobSearchTargetBranch
	_, _ = m2.Update(tea.KeyMsg{Type: tea.KeyEsc})

	for step := 0; step < 3; step++ {
		hub := eng.QueryActionsHub("en", sim.ActionHubContext{})
		var toggleSpec *sim.ActionRowView
		for _, cat := range hub.Categories {
			for i := range cat.Actions {
				if cat.Actions[i].ID == "career:toggle_job_search" {
					toggleSpec = &cat.Actions[i]
					break
				}
			}
		}
		if toggleSpec == nil || toggleSpec.Command == nil {
			t.Fatalf("missing career:toggle_job_search command at step %d", step)
		}
		if _, err := eng.Apply(*toggleSpec.Command); err != nil {
			t.Fatalf("apply Actions Hub [H] step %d: %v", step, err)
		}
		chStep := eng.QueryCharacter("en")
		if chStep.JobSearchTargetTrack != wantTrack || chStep.JobSearchTargetBranch != wantBranch {
			t.Fatalf("Actions Hub [H] step %d wiped filters: track=%q(want %q) branch=%q(want %q)",
				step, chStep.JobSearchTargetTrack, wantTrack, chStep.JobSearchTargetBranch, wantBranch)
		}
	}

	// Cycle [T] / Cyrillic 'е' all the way back to Auto ("") and verify board refreshes cleanly.
	m2.OpenJobSearchModal()
	returnedAuto := false
	for i := 0; i < len(eng.QueryCharacter("en").CandidateTracks)+2; i++ {
		if i%2 == 0 {
			_, _ = m2.Update(keyRune('е'))
		} else {
			_, _ = m2.Update(keyRune('t'))
		}
		if eng.QueryCharacter("en").JobSearchTargetTrack == "" {
			returnedAuto = true
			break
		}
	}
	if !returnedAuto || len(eng.QueryCharacter("en").Careers) == 0 {
		t.Fatalf("expected cycling back to Auto to restore open board roles, returnedAuto=%v careers=%d",
			returnedAuto, len(eng.QueryCharacter("en").Careers))
	}

	// 4. Empty strict-track Job Search Modal renders actionable JobSearchFilterHint cleanly in EN & RU.
	medFilterRaw, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{Active: true, TargetTrack: "medicine"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: medFilterRaw}); err != nil {
		t.Fatalf("set strict medicine filter: %v", err)
	}
	chMed := eng.QueryCharacter("en")
	if len(chMed.Careers) != 0 || chMed.JobSearchFilterHint == "" {
		t.Fatalf("expected 0 unlocked medicine roles with actionable hint, careers=%d hint=%q", len(chMed.Careers), chMed.JobSearchFilterHint)
	}
	for _, lang := range []string{"en", "ru"} {
		m2.Lang = lang
		modalFrame := m2.RenderJobSearchModal(120, 36)
		assertFrameGeometry(t, "v0101_job_search_empty_hint_"+lang, modalFrame, 120, 36)
		hint := eng.QueryCharacter(lang).JobSearchFilterHint
		plain := ansi.Strip(modalFrame)
		if hint == "" || !strings.Contains(plain, hint[:min(24, len(hint))]) {
			t.Fatalf("expected JobSearchFilterHint %q rendered in empty modal (%s):\n%s", hint, lang, plain)
		}
	}
}

func TestV0102EducationModalFourStepsAndParentFinancing(t *testing.T) {
	t.Parallel()

	// 1. Validate 4-step [U] Education Modal geometry (80x24 & 120x36, EN & RU) across DEU, RUS, USA, ITA.
	for _, tc := range []struct {
		iso3, cityID string
		wantStep3    string
	}{
		{"DEU", "modern:city:berlin", "Tier 1"},
		{"RUS", "world:city:rus_moscow", "T2 Flagship"},
		{"USA", "modern:city:nyc", "T2 Flagship"},
		{"ITA", "world:city:ita_milan", "T2 Flagship"},
	} {
		eng, err := sim.NewPlayableModernEngine(9060, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:              modern.LaunchModeCustomBirth,
			CountryISO3:       tc.iso3,
			CityDefID:         tc.cityID,
			StartingAge:       18,
			StartingEducation: 75,
			StartingCashUSD:   5_000_000,
			FamilyWealthClass: modern.FamilyClassMiddleClass,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine %s: %v", tc.iso3, err)
		}
		m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m.CloseModal("launch_fork")
		m.OpenEducationModal()
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // step 0 -> 1
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // step 1 -> 2 (University Tier & Seat)
		if m.EduStep != 2 {
			t.Fatalf("%s expected EduStep=2, got %d", tc.iso3, m.EduStep)
		}
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			for _, lang := range []string{"en", "ru"} {
				m.Lang = lang
				m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
				frame := m.View()
				assertFrameGeometry(t, "v0102_edu_step3_"+tc.iso3+"_"+lang, frame, vp[0], vp[1])
				if vp[0] == 120 && lang == "en" && !strings.Contains(ansi.Strip(frame), tc.wantStep3) {
					t.Fatalf("%s expected %q on Step 3:\n%s", tc.iso3, tc.wantStep3, ansi.Strip(frame))
				}
			}
		}
		// Advance to Step 3 (Spec + Minor + Financing) and verify 80x24 + 120x36 geometry!
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if m.EduStep != 3 {
			t.Fatalf("%s expected EduStep=3, got %d", tc.iso3, m.EduStep)
		}
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			for _, lang := range []string{"en", "ru"} {
				m.Lang = lang
				m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
				assertFrameGeometry(t, "v0102_edu_step4_"+tc.iso3+"_"+lang, m.View(), vp[0], vp[1])
			}
		}
	}

	// 2. Verify Step 4 [F] financing cycles cleanly through Pay via Parents (100%), Parents 50%, and Loan -> Preview!
	engUS, err := sim.NewPlayableModernEngine(9061, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       18,
		StartingEducation: 75,
		StartingCashUSD:   10_000_000,
		FamilyWealthClass: modern.FamilyClassAffluent,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine USA: %v", err)
	}
	ws := engUS.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:credit_score"] = 700
	ccEnt := ws.Entities.Get(func() kernel.EntityID {
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engUS.Components, modern.CompPerson)
		return pc.ResidenceCountryID
	}())
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, engUS.Components, modern.CompCountry)
	for _, pe := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
		pEnt := ws.Entities.Get(pe.To)
		_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, pEnt.ID, cc.Currency, 20_000_000, "test:affluent_parent", true)
	}

	mUS := tui.NewModel(engUS, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	mUS.CloseModal("launch_fork")
	mUS.OpenEducationModal()
	_, _ = mUS.Update(tea.KeyMsg{Type: tea.KeyEnter}) // -> step 1
	_, _ = mUS.Update(tea.KeyMsg{Type: tea.KeyEnter}) // -> step 2
	_, _ = mUS.Update(tea.KeyMsg{Type: tea.KeyEnter}) // -> step 3
	// Press [F] once -> should land on Pay via Parents (100%)!
	_, _ = mUS.Update(keyRune('f'))
	if !strings.Contains(ansi.Strip(mUS.View()), "Pay via Parents (100%") {
		t.Fatalf("expected [F] cycle to land on Pay via Parents (100%%):\n%s", ansi.Strip(mUS.View()))
	}
	_, _ = mUS.Update(tea.KeyMsg{Type: tea.KeyEnter}) // -> Preview!
	if mUS.PendingCmd == nil || mUS.PendingCmd.Type != sim.CmdEnrollEducation || mUS.ActivePreview == nil || !mUS.ActivePreview.Valid {
		t.Fatalf("expected valid CmdEnrollEducation preview for parents_full, got cmd=%+v prev=%+v status=%q",
			mUS.PendingCmd, mUS.ActivePreview, mUS.StatusMsg)
	}
}

func TestV0102Wave2SandboxFamilySelectorTrustAndSocialUI(t *testing.T) {
	t.Parallel()

	// 1. Verify [Ctrl+B] Sandbox Family Background selector cycles cleanly across 120x36, 100x30, and 80x24 in EN & RU,
	// and propagates selected LaunchFamilyClass into spawned custom characters.
	for _, lang := range []string{"en", "ru"} {
		eng, err := sim.NewModernEngine(9710, kernel.CadenceMonthly)
		if err != nil {
			t.Fatalf("NewModernEngine: %v", err)
		}
		m := tui.NewModel(eng, tui.Options{Lang: lang, ForceColorUnicode: true, Width: 120, Height: 36, StartOnFork: true})
		m.LaunchMode = modern.LaunchModeCustomBirth

		// Cycle via Ctrl+B: "" -> extreme_poverty -> working_class -> middle_class -> affluent -> ultra_wealthy -> "".
		expectedOrder := []string{
			modern.FamilyClassExtremePoverty,
			modern.FamilyClassWorkingClass,
			modern.FamilyClassMiddleClass,
			modern.FamilyClassAffluent,
			modern.FamilyClassUltraWealthy,
			"",
		}
		for _, want := range expectedOrder {
			m.Update(tea.KeyMsg{Type: tea.KeyCtrlB})
			if m.LaunchFamilyClass != want {
				t.Fatalf("expected LaunchFamilyClass %q, got %q", want, m.LaunchFamilyClass)
			}
			for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
				m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
				frame := m.View()
				assertFrameGeometry(t, "v0102_sandbox_family_"+lang, frame, vp[0], vp[1])
				if vp[0] == 120 && !strings.Contains(ansi.Strip(frame), "[Ctrl+B]") {
					t.Fatalf("expected [Ctrl+B] family selector rendered in %s:\n%s", lang, ansi.Strip(frame))
				}
			}
		}

		// Pick Ultra-Wealthy (5 steps) and launch Berlin character!
		for i := 0; i < 5; i++ {
			m.Update(tea.KeyMsg{Type: tea.KeyCtrlB})
		}
		m.LaunchSearchQuery = "berlin"
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if ch := m.Engine.QueryCharacter(lang); ch.FamilyWealthClass != modern.FamilyClassUltraWealthy {
			t.Fatalf("expected spawned character FamilyWealthClass=ultra_wealthy, got %q", ch.FamilyWealthClass)
		}
	}

	// 2. Verify Desk renders [Youth Work] badge + revealed Trust Fund line at Age 16 and Social renders parent OccupationText.
	engYouth, err := sim.NewPlayableModernEngine(9711, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       16,
		FamilyWealthClass: modern.FamilyClassUltraWealthy,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine youth: %v", err)
	}
	wsY := engYouth.State
	actorY := wsY.Entities.Get(wsY.ActiveActorID)
	pcY, _, _ := kernel.GetComponent[modern.PersonComponent](actorY, engYouth.Components, modern.CompPerson)
	pcY.ActiveSideHustle = modern.SideHustleTeenPartTime
	escrow := wsY.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = wsY.Ledger.Mint(wsY.Clock.Tick, escrow.ID, "usd", 12_000_000, "trust_ui")
	pcY.TrustFunds = []modern.TrustFundAccount{{
		ID: "tf_ui", Kind: "family", EscrowEntityID: escrow.ID, Currency: "usd",
		InitialPrincipal: 12_000_000, UnlockAge: 25, Status: modern.TrustStatusLocked,
	}}
	_ = kernel.SetComponent(actorY, engYouth.Components, modern.CompPerson, pcY)

	mY := tui.NewModel(engYouth, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	mY.CloseModal("launch_fork")
	for _, lang := range []string{"en", "ru"} {
		mY.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			mY.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			mY.ActiveTab = tui.TabDesk
			deskFrame := mY.View()
			assertFrameGeometry(t, "v0102_youth_desk_"+lang, deskFrame, vp[0], vp[1])
			if vp[0] == 120 {
				plain := ansi.Strip(deskFrame)
				wantWork := "[Youth Work]"
				wantTrust := "Trust Fund"
				if lang == "ru" {
					wantWork = "[Подработка]"
					wantTrust = "Траст-фонд"
				}
				if !strings.Contains(plain, wantWork) || !strings.Contains(plain, wantTrust) {
					t.Fatalf("expected %q and %q on Desk (%s):\n%s", wantWork, wantTrust, lang, plain)
				}
			}

			mY.ActiveTab = tui.TabSocial
			socFrame := mY.View()
			assertFrameGeometry(t, "v0102_social_occ_"+lang, socFrame, vp[0], vp[1])
			if vp[0] == 120 {
				soc := engYouth.QuerySocial(lang)
				parentOcc := ""
				for _, c := range soc.Contacts {
					if c.Relation == kernel.RelParent && c.OccupationText != "" {
						parentOcc = c.OccupationText
						break
					}
				}
				if parentOcc == "" || !strings.Contains(ansi.Strip(socFrame), parentOcc) {
					t.Fatalf("expected parent OccupationText %q visible on Social tab (%s)", parentOcc, lang)
				}
			}
		}
	}
}

func TestV0103AutopilotHUDSettingsModalAndToggleUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(10301, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       22,
		StartingCashUSD:   1_500_000,
		StartingEducation: 72,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := tui.NewModel(eng, tui.Options{
		Lang:              "en",
		ForceColorUnicode: true,
		Width:             120,
		Height:            36,
	})
	m.CloseModal("launch_fork")

	// 1. Ctrl+A toggles HUD pill [Auto:Off] -> [Auto:Pers] -> [Auto:Off] across viewports, EN/RU, ASCII.
	for _, tc := range []struct {
		lang, offPill, onPill string
		ascii                 bool
	}{
		{"en", "[Auto:Off]", "[Auto:Pers]", false},
		{"ru", "[Авто:Выкл]", "[Авто:Хар]", false},
		{"en", "[Auto:Off]", "[Auto:Pers]", true},
	} {
		m.Lang = tc.lang
		m.Theme = tui.NewTheme(tc.ascii, !tc.ascii)
		if tc.ascii {
			m.IconMode = tui.IconASCII
		} else {
			m.IconMode = tui.IconUnicode
		}
		m.Icons = tui.IconsFor(m.IconMode)

		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			offFrame := m.View()
			assertFrameGeometry(t, "v0103_auto_off_"+tc.lang, offFrame, vp[0], vp[1])
			if vp[0] >= 100 && !strings.Contains(ansi.Strip(offFrame), tc.offPill) {
				t.Fatalf("expected %q in off HUD (%s %dx%d):\n%s", tc.offPill, tc.lang, vp[0], vp[1], ansi.Strip(offFrame))
			}

			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlA})
			m.Playing = false
			onFrame := m.View()
			assertFrameGeometry(t, "v0103_auto_on_"+tc.lang, onFrame, vp[0], vp[1])
			if vp[0] >= 100 && !strings.Contains(ansi.Strip(onFrame), tc.onPill) {
				t.Fatalf("expected %q in active HUD (%s %dx%d):\n%s", tc.onPill, tc.lang, vp[0], vp[1], ansi.Strip(onFrame))
			}
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlA})
			m.Playing = false
		}
	}

	// 2. [F2] Settings scrolls cleanly across all 13 rows at 80x24 and 120x36; Row 12 opens AutopilotModal.
	m.Lang = "en"
	m.Theme = tui.NewTheme(false, true)
	m.IconMode = tui.IconUnicode
	m.Icons = tui.IconsFor(tui.IconUnicode)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyF2})
	if !m.HasModal("settings") {
		t.Fatal("expected F2 to open Settings modal")
	}
	for step := 0; step < 12; step++ {
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		assertFrameGeometry(t, "v0103_settings_scroll_80x24", m.View(), 80, 24)
	}
	if m.SettingsCursor != 12 {
		t.Fatalf("expected SettingsCursor=12 after 12 downs, got %d", m.SettingsCursor)
	}
	setFrame80 := ansi.Strip(m.View())
	if !strings.Contains(setFrame80, "Milestone Guardrails") {
		t.Fatalf("expected Row 12 scrolled into view at 80x24:\n%s", setFrame80)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.HasModal("autopilot") {
		t.Fatal("expected Enter on Settings Row 12 to open AutopilotModal")
	}

	// 3. AutopilotModal toggles mode, preset, milestone checkboxes & quick modes [1-4] across viewports & EN/RU.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight}) // Row 0 ON
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight}) // Row 1 Cautious
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace}) // Toggle Marriage checkbox
	_, _ = m.Update(keyRune('1'))                   // Quick All
	_, _ = m.Update(keyRune('4'))                   // Quick Off
	_, _ = m.Update(keyRune('2'))                   // Quick Standard
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			assertFrameGeometry(t, "v0103_autopilot_modal_"+lang, m.View(), vp[0], vp[1])
		}
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("autopilot") || !m.HasModal("settings") {
		t.Fatalf("expected Esc to return from AutopilotModal to Settings, ap=%v set=%v", m.HasModal("autopilot"), m.HasModal("settings"))
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 4. Actions Hub sys:autopilot_config opens AutopilotModal & paused milestone renders [Auto:Pause] pill.
	m.Lang = "en"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.OpenActionsHub()
	m.HubQuery = "guardrails"
	m.HubActionCursor = 0
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.HasModal("autopilot") {
		t.Fatal("expected Actions Hub sys:autopilot_config to open AutopilotModal")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	on := true
	msAll := modern.MilestoneGuardrailsForMode(modern.MilestoneModeAll)
	rawOn, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{
		Enabled:    &on,
		Preset:     modern.AutopilotPresetCautious,
		Milestones: &msAll,
	})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: rawOn})
	eng.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "tui_pause_intr_1",
		StoryletID: "tax_audit_notice",
		Title:      kernel.NewTextRef("modern.story.tax_audit.title", nil),
		Choices:    []kernel.InterruptChoice{{ID: "settle", Label: kernel.NewTextRef("modern.story.tax_audit.title", nil)}},
	}}
	_, _ = eng.Advance(1)
	pauseFrame := ansi.Strip(m.View())
	if !strings.Contains(pauseFrame, "[Auto:Pause]") {
		t.Fatalf("expected [Auto:Pause] pill when Autopilot paused on milestone:\n%s", pauseFrame)
	}
}

func TestV0104CraftAntiTruncationAndReadability(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(2026, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     24,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	m := tui.NewModel(eng, tui.Options{Lang: "en", ASCII: false, ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")

	// 1. 80x24 EN & RU footer always preserves [?], [/], and [F2] action triggers without ellipsis clipping them.
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		frame := m.View()
		assertFrameGeometry(t, "v0104_footer_"+lang+"_80x24", frame, 80, 24)
		plain := ansi.Strip(frame)
		lines := strings.Split(plain, "\n")
		footer := lines[len(lines)-1]
		for _, tok := range []string{"[?]", "[/]", "[F2]"} {
			if !strings.Contains(footer, tok) {
				t.Fatalf("lang=%s 80x24 footer missing clickable token %s:\n%s", lang, tok, footer)
			}
		}
	}

	// 2. 100x30 RU HUD retains full city name on Line 1 and untruncated Cash/Net Worth under BURNOUT + Auto + Interrupts.
	m.Lang = "ru"
	hudStress := sim.HUDView{
		FullName:          "Алексей Волков",
		AgeYears:          29,
		Date:              "2031-04",
		CityName:          "Сан-Франциско",
		Health:            78,
		Stress:            92,
		Education:         74,
		Reputation:        35,
		CashLocal:         125_000_00,
		CashCurrency:      kernel.ReserveCurrency,
		NetWorthUSD:       245_000_00,
		PendingInterrupts: 1,
		ChronicBurnout:    true,
		AutopilotEnabled:  true,
		AutopilotPreset:   string(modern.AutopilotPresetCautious),
	}
	hud100RU := ansi.Strip(m.RenderHUD(hudStress, 100))
	if !strings.Contains(hud100RU, "Сан-Франциско") {
		t.Fatalf("expected 100x30 RU HUD to retain full city name:\n%s", hud100RU)
	}
	cashFormatted := eng.FormatDisplayMoney(hudStress.CashLocal, hudStress.CashCurrency)
	nwFormatted := eng.FormatDisplayMoney(hudStress.NetWorthUSD, kernel.ReserveCurrency)
	if !strings.Contains(hud100RU, cashFormatted) || !strings.Contains(hud100RU, nwFormatted) {
		t.Fatalf("expected 100x30 RU HUD to preserve untruncated Cash (%s) and Net Worth (%s):\n%s", cashFormatted, nwFormatted, hud100RU)
	}

	// 3. 80x24 Easy Markets auto-scrolls to EasyMarketCursor=2 so the 3rd fund is visible.
	m.ProMarketsMode = false
	m.ActiveTab = tui.TabMarkets
	m.EasyMarketCursor = 2
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		frame := m.View()
		assertFrameGeometry(t, "v0104_easy_markets_"+lang+"_80x24", frame, 80, 24)
		plain := ansi.Strip(frame)
		if !strings.Contains(plain, "> ") {
			t.Fatalf("expected Easy Markets selected cursor row in 80x24 %s:\n%s", lang, plain)
		}
	}

	// 4. Real Action Preview renders cleanly at 120x36, 100x30, and 80x24 without -0%/+0% noise.
	rawApply, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "junior_developer", RemoteTier: modern.RemoteRegional})
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawApply})
			frame := m.View()
			assertFrameGeometry(t, "v0104_preview_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "-0%") || strings.Contains(plain, "+0%") {
				t.Fatalf("lang=%s %dx%d preview leaked -0%%/+0%%:\n%s", lang, vp[0], vp[1], plain)
			}
			m.PendingCmd = nil
			m.ActivePreview = nil
		}
	}

	// 5. People tree, World table/news, and [i] Drawer stay strictly inside bounds at all viewports.
	for _, setTab := range []func(){
		func() { m.ActiveTab = tui.TabSocial },
		func() { m.ActiveTab = tui.TabWorld },
	} {
		setTab()
		for _, drawer := range []bool{false, true} {
			m.ShowDrawer = drawer
			for _, lang := range []string{"en", "ru"} {
				m.Lang = lang
				for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
					m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
					assertFrameGeometry(t, "v0104_tab_drawer_"+lang, m.View(), vp[0], vp[1])
				}
			}
		}
	}
}

func TestV0105ShopCredentialsPlansUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(9805, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingAge:       24,
		StartingEducation: 82,
		StartingCashUSD:   3_500_000,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")

	// 1. Store catalog excludes credentials/subscriptions and cycles 4 aisles via [A] and Cyrillic 'ф'.
	storeItems := eng.QueryItems("en")
	for _, c := range storeItems.Catalog {
		if c.Surface != "store" {
			t.Fatalf("expected only store surface in Store catalog, got %q (%s)", c.DefID, c.Surface)
		}
	}
	m.ActiveTab = tui.TabItems
	m.ItemsFocusCatalog = true
	expectedAisles := []string{"tech_office", "mobility", "home_appliances", "personal_luxury", "hobby_fitness", "ultra_luxury", ""}
	for _, wantAisle := range expectedAisles {
		m.Update(keyRune('a'))
		if m.ItemAisleFilter != wantAisle {
			t.Fatalf("expected ItemAisleFilter=%q, got %q", wantAisle, m.ItemAisleFilter)
		}
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
				m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
				assertFrameGeometry(t, "v0105_store_"+wantAisle+"_"+lang, m.View(), vp[0], vp[1])
			}
		}
	}
	// Cyrillic 'ф' maps to 'a' and cycles into tech_office.
	m.Update(keyRune('ф'))
	if m.ItemAisleFilter != "tech_office" {
		t.Fatalf("expected Cyrillic 'ф' to cycle aisle to tech_office, got %q", m.ItemAisleFilter)
	}
	m.ItemAisleFilter = ""
	m.Lang = "en"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// 2. [i] Inspect Drawer targets InspectItem on TabItems cleanly across viewports.
	m.ShowDrawer = true
	if tgt := m.ActiveInspectTarget(); tgt.Kind != tui.InspectItem || tgt.RefID == "" {
		t.Fatalf("expected InspectItem target on TabItems, got %+v", tgt)
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			assertFrameGeometry(t, "v0105_store_drawer_"+lang, m.View(), vp[0], vp[1])
		}
	}
	m.ShowDrawer = false
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// 3. [L] on TabDesk switches language, whereas [L] on TabCareer opens Credentials Modal without flipping language.
	m.Lang = "en"
	m.ActiveTab = tui.TabDesk
	m.Update(keyRune('l'))
	if m.Lang != "ru" || m.HasModal("credentials") {
		t.Fatalf("expected [L] on TabDesk to toggle language to ru without opening modal (lang=%s modal=%v)", m.Lang, m.HasModal("credentials"))
	}
	m.Update(keyRune('l'))
	if m.Lang != "en" {
		t.Fatalf("expected second [L] on TabDesk to return lang to en, got %s", m.Lang)
	}

	m.ActiveTab = tui.TabCareer
	m.Update(keyRune('l'))
	if !m.HasModal("credentials") || m.Lang != "en" {
		t.Fatalf("expected [L] on TabCareer to open CredentialsModal while keeping lang=en (modal=%v lang=%s)", m.HasModal("credentials"), m.Lang)
	}
	// Toggle [A] ShowAll paths & inspect geometry across 120x36, 100x30, 80x24 in EN/RU.
	beforeRows := eng.QueryCredentials("en", false)
	m.Update(keyRune('a'))
	if !m.CredShowAll {
		t.Fatal("expected [A] inside CredentialsModal to toggle CredShowAll=true")
	}
	afterRows := eng.QueryCredentials("en", true)
	if len(afterRows.Licenses)+len(afterRows.Certifications) <= len(beforeRows.Licenses)+len(beforeRows.Certifications) {
		t.Fatalf("expected ShowAll=true to reveal hidden gated credentials (before=%d+%d after=%d+%d)",
			len(beforeRows.Licenses), len(beforeRows.Certifications), len(afterRows.Licenses), len(afterRows.Certifications))
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			assertFrameGeometry(t, "v0105_credentials_modal_"+lang, m.View(), vp[0], vp[1])
		}
	}
	m.Lang = "en"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// Minimize CredentialsModal with [Tab], verify dock & restore.
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("credentials") || len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != tui.MinimizedCredentials {
		t.Fatalf("expected Tab to minimize CredentialsModal into dock, got show=%v dock=%+v", m.HasModal("credentials"), m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("credentials") {
		t.Fatal("expected ReopenMinimizedModal(0) to reopen CredentialsModal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 4. [P] (and Cyrillic 'з') on TabItems opens Surface 3 Plans & Insurance Modal, supports enroll & cancel previews, and minimizes cleanly.
	m.ActiveTab = tui.TabItems
	m.Update(keyRune('з'))
	if !m.HasModal("plans") {
		t.Fatal("expected Cyrillic 'з' ('p') on TabItems to open PlansModal")
	}
	sv := eng.QuerySubscriptions("en")
	if len(sv.Catalog) == 0 || sv.HealthcareRegimeText == "" {
		t.Fatalf("expected non-empty Plans catalog and HealthcareRegimeText, got %+v", sv)
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0105_plans_modal_"+lang, frame, vp[0], vp[1])
		}
	}
	m.Lang = "en"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// Select first enrollable plan in PlansModal -> preview -> confirm -> verify ActivePlans -> open Cancel preview.
	enrollIdx := -1
	for i, c := range sv.Catalog {
		if !c.AlreadyOwned && !c.EligibilityBlocked {
			enrollIdx = i
			break
		}
	}
	if enrollIdx < 0 {
		t.Fatal("expected at least one eligible subscription plan in PlansModal")
	}
	m.PlansCursor = enrollIdx
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.PendingCmd == nil || m.PendingCmd.Type != sim.CmdBuyItem || m.ActivePreview == nil || !m.ActivePreview.Valid {
		t.Fatalf("expected valid CmdBuyItem preview from PlansModal, got cmd=%+v prev=%+v status=%q", m.PendingCmd, m.ActivePreview, m.StatusMsg)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // confirm enrollment (queues 1-month decision)
	if len(m.DecisionQueue) != 1 || m.DecisionQueue[0].Cmd.Type != sim.CmdBuyItem {
		t.Fatalf("expected CmdBuyItem queued in DecisionQueue, got %+v", m.DecisionQueue)
	}
	m.StepOneMonth()
	m.ActiveOppID = ""
	for len(eng.State.PendingInterrupts) > 0 {
		m.OpenModal("interrupt")
		m.InterruptCursor = 0
		m.Update(keyRune('1'))
	}
	m.CloseModal("interrupt")
	svAfter := eng.QuerySubscriptions("en")
	if len(svAfter.ActivePlans) != 1 {
		t.Fatalf("expected 1 active plan after 1-month PlansModal enroll, got %d", len(svAfter.ActivePlans))
	}

	m.OpenPlansModal()
	m.PlansCursor = 0 // active plan listed first
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.PendingCmd == nil || m.PendingCmd.Type != sim.CmdCancelSubscription || m.ActivePreview == nil {
		t.Fatalf("expected CmdCancelSubscription preview on active plan in PlansModal, got cmd=%+v prev=%+v", m.PendingCmd, m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.OpenPlansModal()
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != tui.MinimizedPlans {
		t.Fatalf("expected MinimizedPlans in dock, got %+v", m.MinimizedModals)
	}
}

func TestV0110HealthWellnessPetsUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(98110, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingAge:       29,
		StartingEducation: 82,
		StartingCashUSD:   2_500_000,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	rawPet, _ := sim.MarshalPayload(sim.AdoptPetPayload{Species: "dog"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAdoptPet, Payload: rawPet}); err != nil {
		t.Fatalf("CmdAdoptPet: %v", err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAttendTherapy}); err != nil {
		t.Fatalf("CmdAttendTherapy: %v", err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdPreventiveScreening}); err != nil {
		t.Fatalf("CmdPreventiveScreening: %v", err)
	}
	// Inject managed health component flags via SetComponent so Desk & Drawer render all clinical rows.
	if pcEnt := eng.State.Entities.Get(eng.State.ActiveActorID); pcEnt != nil {
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](pcEnt, eng.Components, modern.CompHealth)
		hc.Acute = &modern.AcuteEpisode{
			Kind:        "viral_uri",
			Vector:      "cmnn",
			Severity:    "moderate",
			MonthsLeft:  2,
			TreatedTier: "public",
		}
		hc.Chronics = []modern.ChronicCondition{{Kind: "hypertension", Stage: "managed", Severity: 0.5}}
		if err := kernel.SetComponent(pcEnt, eng.Components, modern.CompHealth, hc); err != nil {
			t.Fatalf("SetComponent CompHealth: %v", err)
		}
	}

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabDesk
	m.ShowDrawer = true

	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0110_desk_drawer_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.health.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0110_desk_drawer_%s leaked raw translation key:\n%s", lang, plain)
			}
		}
	}
	m.ShowDrawer = false

	// Verify Wellness & Life category inside Actions Hub (index 2).
	m.OpenActionsHub()
	m.HubCategoryIdx = 2
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0110_wellness_hub_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.cmd.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0110_wellness_hub_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}
	m.CloseModal("actions_hub")

	// Verify Action Preview uses localized humanCommandTitle (not raw snake_case command type).
	m.Lang = "en"
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdPreventiveScreening})
	previewPlain := ansi.Strip(m.View())
	if strings.Contains(previewPlain, sim.CmdPreventiveScreening) {
		t.Fatalf("expected friendly preview title for CmdPreventiveScreening, got raw %q", sim.CmdPreventiveScreening)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Verify Severe Acute Illness interrupt renders cleanly in EN & RU without key leaks.
	eng.State.PendingInterrupts = append(eng.State.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "test_intr_health_acute_severe",
		StoryletID: modern.StoryletHealthAcuteSevere,
		Tick:       eng.State.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   eng.State.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.health_acute_severe.title", nil),
		Body:       kernel.NewTextRef("modern.story.health_acute_severe.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "public_care", Label: kernel.NewTextRef("modern.story.health_acute_severe.choice_public", nil)},
			{ID: "private_care", Label: kernel.NewTextRef("modern.story.health_acute_severe.choice_private", nil)},
			{ID: "endure", Label: kernel.NewTextRef("modern.story.health_acute_severe.choice_endure", nil)},
		},
	})
	m.OpenModal("interrupt")
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0110_health_interrupt_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "modern.") || strings.Contains(plain, "ui.") {
				t.Fatalf("v0110_health_interrupt_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}
}

func TestV0111HabitsCravingAndYouthTruancyUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(98111, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       16,
		StartingEducation: 52,
		StartingCashUSD:   350_000,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, modern.HealthComponent{
		TherapyActive: true,
		Habits: []modern.HabitTrackState{
			{Kind: modern.HabitSmoking, Stage: modern.HabitStageDependent, ExposureMonths: 14},
			{Kind: modern.HabitAlcohol, Stage: modern.HabitStageRemission, MonthsSober: 3, WithdrawalLeft: 1, RehabBoostUntilTick: ws.Clock.Tick + 10},
		},
		YouthConduct: modern.YouthConductState{
			TruancyScore:        42,
			BadCompanyLevel:     1,
			DisciplinaryStrikes: 1,
		},
	})

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabDesk
	m.ShowDrawer = true

	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0111_habits_drawer_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.habits.") || strings.Contains(plain, "ui.cmd.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0111_habits_drawer_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}
	m.ShowDrawer = false

	// Verify Wellness Hub includes v0.11.1 quit/rehab/distance_peer entries cleanly across EN/RU.
	m.OpenActionsHub()
	m.HubCategoryIdx = 2
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0111_wellness_hub_"+lang, frame, vp[0], vp[1])
		}
	}
	m.CloseModal("actions_hub")

	// Verify friendly humanCommandTitle in Action Preview for CmdQuitHabit.
	rawQuit, _ := sim.MarshalPayload(sim.QuitHabitPayload{Kind: modern.HabitSmoking, Mode: "cold_turkey"})
	m.Lang = "en"
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdQuitHabit, Payload: rawQuit})
	prevPlain := ansi.Strip(m.View())
	if strings.Contains(prevPlain, sim.CmdQuitHabit) {
		t.Fatalf("expected friendly preview title for CmdQuitHabit, got raw %q", sim.CmdQuitHabit)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Verify H2 Craving Temptation modal renders live ComputeLogOdds percentages cleanly in EN & RU.
	ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "test_v0111_craving_alc",
		StoryletID: modern.StoryletHabitCravingAlcohol,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.habit_craving_alcohol.title", nil),
		Body:       kernel.NewTextRef("modern.story.habit_craving_alcohol.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "resist_craving", Label: kernel.NewTextRef("modern.story.habit_craving_alcohol.choice_resist", nil)},
			{ID: "lean_on_support", Label: kernel.NewTextRef("modern.story.habit_craving_alcohol.choice_support", nil)},
			{ID: "give_in_lapse", Label: kernel.NewTextRef("modern.story.habit_craving_alcohol.choice_lapse", nil)},
		},
	})
	m.OpenModal("interrupt")
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0111_craving_modal_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if !strings.Contains(plain, "%") {
				t.Fatalf("expected live %% craving odds inside Craving Temptation modal (%s):\n%s", lang, plain)
			}
			if strings.Contains(plain, "modern.") || strings.Contains(plain, "ui.") {
				t.Fatalf("v0111_craving_modal_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}
}

func TestV0112HobbiesAndProCareersUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(11200, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       24,
		StartingEducation: 82,
		StartingCashUSD:   1_500_000,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	var healthFirmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm); okF && fc.SectorID == "healthcare" {
			healthFirmID = fid
			break
		}
	}
	var hhPool kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cid), eng.Components, modern.CompCountry); okC && cc.ISO3 == "USA" {
			hhPool = cc.HouseholdPoolID
			break
		}
	}

	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{
				Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports,
				Tier: modern.HobbyTierCompetitive, PeakTier: modern.HobbyTierCompetitive,
				Skill: 82, Active: true, BandwidthCost: 12, ScholarshipFrac: 1.0,
			},
			{
				Discipline: modern.HobbyCoding, Domain: modern.HobbyDomainTech,
				Tier: modern.HobbyTierElite, PeakTier: modern.HobbyTierElite,
				Skill: 74, Active: true, BandwidthCost: 18, AwardsCount: 1,
			},
			{
				Discipline: modern.HobbyWriting, Domain: modern.HobbyDomainArts,
				Tier: modern.HobbyTierCasual, PeakTier: modern.HobbyTierCasual,
				Skill: 64, Active: false, BandwidthCost: 6,
			},
		},
		PublishedWorks:      2,
		CompetitionMedals:   1,
		STEMScholarshipFrac: 1.0,
		ProAthletePeakRung:  2,
	})
	ws.Contracts.Add(kernel.Contract{
		Kind: "creative_royalty", Direction: kernel.DirectionInflow, Priority: kernel.PriorityEssential,
		Payer: hhPool, Payee: actor.ID, Resource: "usd", Amount: 4_500,
		CreatedAt: ws.Clock.Tick, ExpiresAt: ws.Clock.Tick + 24, Active: true,
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: healthFirmID, CareerDefID: "pro_athlete_starter", SectorID: "healthcare",
		TrackID: "sports", Branch: modern.BranchCore, GradeKey: "junior",
		Rung: 2, MonthlySalary: 1_200_000, Currency: "usd", Performance: 82, TenureMonths: 14,
	})
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.JobBoardDefIDs = []string{"pro_athlete_allstar", "youth_coach", "chess_grandmaster", "indie_creator"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")

	// 1. Verify Desk + Drawer Hobbies & Pathways across EN/RU and all 3 canonical viewports.
	m.ActiveTab = tui.TabDesk
	m.ShowDrawer = true
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0112_hobbies_drawer_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.hobbies.") || strings.Contains(plain, "ui.cmd.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0112_hobbies_drawer_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}
	m.ShowDrawer = false

	// 2. Verify Career tab shows Pro Athlete role and Pathway roles cleanly in EN/RU.
	m.ActiveTab = tui.TabCareer
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0112_pro_career_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "modern.") || strings.Contains(plain, "ui.") {
				t.Fatalf("v0112_pro_career_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}

	// 3. Verify Wellness Hub renders hobby actions & Action Preview uses friendly titles for all 5 v0.11.2 commands.
	m.ActiveTab = tui.TabDesk
	m.OpenActionsHub()
	m.HubCategoryIdx = 2
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		frame := m.View()
		assertFrameGeometry(t, "v0112_wellness_hub_"+lang, frame, 120, 36)
	}
	m.CloseModal("actions_hub")

	rawStart, _ := sim.MarshalPayload(sim.StartHobbyPayload{Discipline: modern.HobbyChess})
	for _, tc := range []struct {
		cmdType string
		payload []byte
	}{
		{sim.CmdStartHobby, rawStart},
		{sim.CmdUpgradeHobbyTier, nil},
		{sim.CmdDropHobby, nil},
		{sim.CmdPublishWork, nil},
		{sim.CmdEnterCompetition, nil},
	} {
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: tc.cmdType, Payload: tc.payload})
			plain := ansi.Strip(m.View())
			if strings.Contains(plain, tc.cmdType) {
				t.Fatalf("[%s] expected friendly preview title for %s, got raw command ID", lang, tc.cmdType)
			}
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
	}
}

func TestV0120CategorizedContactsDatingAndCourtshipUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(99120, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingAge:         27,
		StartingEducation:   82,
		StartingCashUSD:     2_000_000,
		FamilyWealthClass:   modern.FamilyClassMiddleClass,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actorPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	addSyntheticContact := func(nameEN, nameRU, natEN, natRU, relKind, stage, origin string, alive bool, strength, romance float64) kernel.EntityID {
		ent := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			DefID: "modern:test_npc",
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(nameEN),
				"ru": kernel.StrParam(nameRU),
			}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10, "core:stat:education": 80},
			CreatedAt: ws.Clock.Tick,
			Alive:     alive,
		})
		pc := modern.PersonComponent{
			FullNameEN:            nameEN,
			FullNameRU:            nameRU,
			NationalityEN:         natEN,
			NationalityRU:         natRU,
			BiologicalSex:         modern.BioSexFemale,
			GenderIdentity:        modern.GenderWoman,
			RomanticOrientation:   modern.OrientHetero,
			TransitionState:       modern.TransitionNone,
			AgeYears:              26,
			BirthCityID:           actorPC.ResidenceCityID,
			ResidenceCityID:       actorPC.ResidenceCityID,
			CitizenshipCountryID:  actorPC.CitizenshipCountryID,
			ResidenceCountryID:    actorPC.ResidenceCountryID,
			TaxResidencyCountryID: actorPC.ResidenceCountryID,
			Traits:                []string{"empathetic", "ambitious"},
		}
		if !alive {
			pc.AgeYears = 79
		}
		_ = kernel.SetComponent(ent, eng.Components, modern.CompPerson, pc)
		rel := kernel.Relation{
			Kind:      relKind,
			From:      actor.ID,
			To:        ent.ID,
			Symmetric: true,
			Strength:  strength,
			CreatedAt: maxInt64Tick(ws.Clock.Tick - 8),
			Meta: map[string]float64{
				modern.MetaRomance:           romance,
				modern.MetaCompatibility:     81,
				modern.MetaCompatUncertainty: 8,
				modern.MetaStageSince:        float64(ws.Clock.Tick - 7),
				modern.MetaRomanceSince:      float64(ws.Clock.Tick - 7),
			},
		}
		if origin != "" {
			modern.ReplaceTagPrefix(&rel, "origin:", "origin:"+origin)
		}
		if stage != "" {
			modern.SetRelationStage(&rel, stage, maxInt64Tick(ws.Clock.Tick-7))
		}
		ws.Graph.Add(rel)
		return ent.ID
	}

	partnerID := addSyntheticContact("Elena Lindner", "Елена Линднер", "German", "Немка", kernel.RelPartner, modern.StageDating, modern.OriginApp, true, 76, 82)
	addSyntheticContact("Katrin Schulz", "Катрин Шульц", "German", "Немка", kernel.RelAppMatch, modern.StageAppMatch, modern.OriginApp, true, 24, 18)
	addSyntheticContact("Jonas Weber", "Йонас Вебер", "German", "Немец", kernel.RelColleague, "", modern.OriginWorkplace, true, 54, 0)
	addSyntheticContact("Clara Neumann", "Клара Нойманн", "German", "Немка", kernel.RelAcquaintance, modern.StageAcquaintance, modern.OriginHobby, true, 48, 0)
	addSyntheticContact("Oma Helga", "Бабушка Хельга", "German", "Немка", kernel.RelGrandparent, "", "", false, 85, 0)
	ws.Entities.RebuildIndexes()
	ws.Graph.RebuildIndexes()

	cfgRaw, _ := sim.MarshalPayload(sim.ManageDatingProfilePayload{
		Action:          "configure",
		PlatformStyle:   modern.DatingPlatformSerious,
		Intent:          modern.DatingIntentLongTerm,
		MinAge:          23,
		MaxAge:          33,
		SearchRadius:    modern.DatingRadiusLocal,
		BioPresentation: modern.DatingBioAuthentic,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdManageDatingProfile, Payload: cfgRaw}); err != nil {
		t.Fatalf("CmdManageDatingProfile configure: %v", err)
	}

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabSocial

	// Select the exclusive partner for detail/compatibility verification.
	socView := eng.QuerySocial("en")
	partnerIdx := -1
	for i, c := range socView.Contacts {
		if c.PersonID == partnerID {
			partnerIdx = i
			break
		}
	}
	if partnerIdx < 0 {
		t.Fatalf("expected synthetic partner in QuerySocial Contacts")
	}
	m.SocialCursor = partnerIdx

	// 1. Verify TabSocial categorized contacts + compatibility right pane across EN/RU and all 3 viewports.
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0120_social_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0120_social_%s leaked raw key:\n%s", lang, plain)
			}
			if vp[0] == 120 && lang == "en" {
				if !strings.Contains(plain, "Partner & Dating") || !strings.Contains(plain, "Compatibility") {
					t.Fatalf("expected categorized contacts and compatibility detail at 120x36 en, got:\n%s", plain)
				}
			}
		}
	}

	// 2. Verify [T] toggles right pane between Contact Detail and Cohort Peers.
	m.Lang = "en"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.Update(keyRune('t'))
	if !m.SocialShowPeers {
		t.Fatalf("expected [T] to toggle SocialShowPeers=true")
	}
	assertFrameGeometry(t, "v0120_peers_toggle", m.View(), 120, 36)
	m.Update(keyRune('t'))
	if m.SocialShowPeers {
		t.Fatalf("expected second [T] to restore Contact Detail view")
	}

	// 3. Verify [A] and [X] dispatch primary progression and breakup previews cleanly.
	m.Update(keyRune('a'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdRomanceAction {
		t.Fatalf("expected [A] on partner to open CmdRomanceAction preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(keyRune('x'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdRomanceAction {
		t.Fatalf("expected [X] on partner to open breakup CmdRomanceAction preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 4. Verify [i] Drawer InspectPerson across EN/RU and all 3 viewports without leaking modern.* keys.
	m.ShowDrawer = true
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0120_drawer_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0120_drawer_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}
	m.ShowDrawer = false

	// 5. Verify Online Dating Modal ([D] and Cyrillic 'в'), navigation, [Tab] minimize/reopen, and [S] save preview.
	m.Update(keyRune('в'))
	if !m.HasModal("dating") {
		t.Fatalf("expected Cyrillic 'в' -> 'd' on TabSocial to open ShowDatingModal")
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0120_dating_modal_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0120_dating_modal_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("dating") || len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != tui.MinimizedDating {
		t.Fatalf("expected MinimizedDating in dock after [Tab], got %+v", m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("dating") || m.DatingModalCursor != 1 {
		t.Fatalf("expected ReopenMinimizedModal to restore DatingModalCursor=1, got cursor=%d show=%v", m.DatingModalCursor, m.HasModal("dating"))
	}
	m.Update(keyRune('s'))
	if m.HasModal("dating") || m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdManageDatingProfile {
		t.Fatalf("expected [S] in dating modal to open CmdManageDatingProfile preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 6. Verify localized humanCommandTitle across all v0.12.0 commands.
	rawDM, _ := sim.MarshalPayload(sim.DatingMessagePayload{TargetID: partnerID, Kind: "casual_chat"})
	rawRA, _ := sim.MarshalPayload(sim.RomanceActionPayload{TargetID: partnerID, Kind: "date_night"})
	for _, tc := range []struct {
		cmdType string
		payload []byte
	}{
		{sim.CmdManageDatingProfile, cfgRaw},
		{sim.CmdDatingMessage, rawDM},
		{sim.CmdRomanceAction, rawRA},
	} {
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: tc.cmdType, Payload: tc.payload})
			plain := ansi.Strip(m.View())
			if strings.Contains(plain, tc.cmdType) {
				t.Fatalf("[%s] expected friendly preview title for %s, got raw command ID", lang, tc.cmdType)
			}
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
	}
}

func TestV0121ConflictsFinancesPrenupsDivorceUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(99121, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingAge:         28,
		StartingEducation:   82,
		StartingCashUSD:     25_000_000,
		FamilyWealthClass:   modern.FamilyClassMiddleClass,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actorPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	sp := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:test_npc",
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Elena Lindner"), "ru": kernel.StrParam("Елена Линднер")}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10},
		CreatedAt: ws.Clock.Tick, Alive: true,
	})
	_ = kernel.SetComponent(sp, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Elena Lindner", FullNameRU: "Елена Линднер",
		NationalityEN: actorPC.NationalityEN, NationalityRU: actorPC.NationalityRU,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
		AgeYears: 27, BirthTick: actorPC.BirthTick,
		BirthCityID: actorPC.ResidenceCityID, ResidenceCityID: actorPC.ResidenceCityID,
		CitizenshipCountryID: actorPC.CitizenshipCountryID, ResidenceCountryID: actorPC.ResidenceCountryID, TaxResidencyCountryID: actorPC.ResidenceCountryID,
		Traits: []string{"empathetic", "loyal"},
	})
	_ = ws.Ledger.Mint(ws.Clock.Tick, sp.ID, "eur", 15_000_000, "test:spouse_solvency")
	ws.Graph.Add(kernel.Relation{
		Kind: kernel.RelSpouse, From: actor.ID, To: sp.ID, Symmetric: true, Strength: 72,
		CreatedAt: ws.Clock.Tick,
		Tags:      []string{modern.StageMarried, "prenup", "ldr"},
		Meta: map[string]float64{
			modern.MetaRomance:         70,
			modern.MetaStrain:          54,
			modern.MetaLDRTravelActive: 1,
			modern.MetaCounselingUntil: float64(ws.Clock.Tick + 3),
			modern.MetaStageSince:      float64(ws.Clock.Tick),
		},
	})
	socConf, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	socConf.HouseholdFinanceMode = modern.FinanceModeProportional
	socConf.ActiveDisputes = modern.UpsertDispute(socConf.ActiveDisputes, modern.DisputeState{
		ID: "ui_disp_1", PartnerID: sp.ID, Topic: modern.DisputeTopicFinances, Severity: 2, CreatedTick: ws.Clock.Tick,
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, socConf)
	ws.Entities.RebuildIndexes()
	ws.Graph.RebuildIndexes()

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabSocial
	socView := eng.QuerySocial("en")
	for i, c := range socView.Contacts {
		if c.PersonID == sp.ID {
			m.SocialCursor = i
			break
		}
	}

	// 1. Verify TabSocial badges & Drawer across EN/RU and 3 viewports without leaks or overflow.
	for _, drawerOn := range []bool{false, true} {
		m.ShowDrawer = drawerOn
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
				m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
				frame := m.View()
				assertFrameGeometry(t, fmt.Sprintf("v0121_social_d%v_%s", drawerOn, lang), frame, vp[0], vp[1])
				plain := ansi.Strip(frame)
				if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
					t.Fatalf("v0121_%s leaked raw key:\n%s", lang, plain)
				}
			}
		}
	}
	m.ShowDrawer = false

	// 2. Verify [U] / Cyrillic 'г' opens Household Finance Modal, navigation, [Tab] minimize/restore, [S] preview.
	m.Lang = "ru"
	m.Update(keyRune('г'))
	if !m.HasModal("finance") {
		t.Fatal("expected Cyrillic 'г' -> 'u' on TabSocial to open ShowFinanceModal")
	}
	m.FinanceEditMode = "partner_supported"
	m.FinanceModalCursor = 5
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0121_finance_modal_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0121_finance_modal_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("finance") || len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != tui.MinimizedFinance {
		t.Fatalf("expected MinimizedFinance in dock after [Tab], got %+v", m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("finance") || m.FinanceModalCursor != 5 {
		t.Fatalf("expected ReopenMinimizedModal to restore FinanceModalCursor=5, got cursor=%d show=%v", m.FinanceModalCursor, m.HasModal("finance"))
	}
	m.Update(keyRune('s'))
	if m.HasModal("finance") || m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSetHouseholdFinance {
		t.Fatalf("expected [S] in finance modal to open CmdSetHouseholdFinance preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 3. Verify [R] / Cyrillic 'к' opens Dispute & Reconciliation Modal, navigation, [Tab] minimize/restore, [Enter] preview.
	m.Update(keyRune('к'))
	if !m.HasModal("dispute") {
		t.Fatal("expected Cyrillic 'к' -> 'r' on TabSocial to open ShowDisputeModal")
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0121_dispute_modal_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0121_dispute_modal_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("dispute") || len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != tui.MinimizedDispute {
		t.Fatalf("expected MinimizedDispute in dock after [Tab], got %+v", m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("dispute") || m.DisputeModalCursor != 1 {
		t.Fatalf("expected ReopenMinimizedModal to restore DisputeModalCursor=1, got cursor=%d show=%v", m.DisputeModalCursor, m.HasModal("dispute"))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("dispute") || m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdResolveDispute {
		t.Fatalf("expected [Enter] in dispute modal to open CmdResolveDispute preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 4. Verify humanCommandTitle localization for all v0.12.1 commands.
	rawFin, _ := sim.MarshalPayload(sim.SetHouseholdFinancePayload{Mode: modern.FinanceModeSeparate})
	rawDisp, _ := sim.MarshalPayload(sim.ResolveDisputePayload{PartnerID: sp.ID, ActionKind: modern.DisputeActCompromise})
	rawPren, _ := sim.MarshalPayload(sim.DraftPrenupPayload{TargetID: sp.ID})
	rawSep, _ := sim.MarshalPayload(sim.SeparatePayload{SpouseID: sp.ID})
	for _, tc := range []struct {
		cmdType string
		payload []byte
	}{
		{sim.CmdSetHouseholdFinance, rawFin},
		{sim.CmdResolveDispute, rawDisp},
		{sim.CmdDraftPrenup, rawPren},
		{sim.CmdSeparate, rawSep},
	} {
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: tc.cmdType, Payload: tc.payload})
			plain := ansi.Strip(m.View())
			if strings.Contains(plain, tc.cmdType) {
				t.Fatalf("[%s] expected friendly preview title for %s, got raw command ID", lang, tc.cmdType)
			}
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
	}
}

func maxInt64Tick(t kernel.Tick) kernel.Tick {
	if t < 0 {
		return 0
	}
	return t
}

func TestV0122ExpandedRelationshipsUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(12288, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 26, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 3_000_000, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	apc.PregnancyMonthsLeft = 6
	apc.PregnancyFetusCount = 1
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, apc)

	addRelNPC := func(nameEN, nameRU, kind, stage, mode string, pregMo int) kernel.EntityID {
		ent := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true,
			NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam(nameEN), "ru": kernel.StrParam(nameRU)}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:stress": 14},
		})
		_ = kernel.SetComponent(ent, eng.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: nameEN, FullNameRU: nameRU, AgeYears: 27,
			BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
			ResidenceCountryID: apc.ResidenceCountryID, ResidenceCityID: apc.ResidenceCityID,
			PregnancyMonthsLeft: pregMo,
		})
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: ent.ID, Kind: kind, Symmetric: true, Strength: 75,
			Tags: []string{stage, "rel_mode:" + mode},
			Meta: map[string]float64{modern.MetaRomance: 72, modern.MetaStrain: 18, modern.MetaCompatibility: 80},
		})
		return ent.ID
	}

	primID := addRelNPC("Marcus Bell", "Маркус Белл", kernel.RelSpouse, modern.StageMarried, modern.RelModePolyPrimary, 0)
	_ = primID
	affID := addRelNPC("Rafael Ortiz", "Рафаэль Ортис", kernel.RelPartner, modern.StageSteadyNonMarital, modern.RelModeAffairSecret, 0)
	addRelNPC("Elena Vance", "Елена Вэнс", kernel.RelFling, modern.StageCasual, modern.RelModeOpen, 5)

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabSocial
	m.ShowDrawer = true

	// Select secret affair contact so Drawer + Contacts show v0.12.2 mode/affair/expecting badges.
	for i, c := range eng.QuerySocial("en").Contacts {
		if c.PersonID == affID {
			m.SocialCursor = i
			break
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0122_social_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0122_social_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}
	m.ShowDrawer = false

	// 1. Cyrillic 'л' -> 'k' opens Contraception modal, Tab minimizes to MinimizedContraception, Reopen restores, [S] previews CmdSetContraception.
	m.Lang = "ru"
	m.Update(keyRune('л'))
	if !m.HasModal("contraception") {
		t.Fatal("expected Cyrillic 'л' -> 'k' on TabSocial to open ShowContraceptionModal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0122_contraception_modal_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0122_contraception_modal_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("contraception") || len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != tui.MinimizedContraception {
		t.Fatalf("expected MinimizedContraception in dock after [Tab], got %+v", m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("contraception") || m.ContraceptionModalCursor != 1 {
		t.Fatalf("expected ReopenMinimizedModal to restore ContraceptionModalCursor=1, got cursor=%d show=%v", m.ContraceptionModalCursor, m.HasModal("contraception"))
	}
	m.Update(keyRune('s'))
	if m.HasModal("contraception") || m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSetContraception {
		t.Fatalf("expected [S] in contraception modal to open CmdSetContraception preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 2. Verify humanCommandTitle localization for all 6 v0.12.2 commands.
	rawAff, _ := sim.MarshalPayload(sim.StartAffairPayload{TargetID: affID})
	rawFl, _ := sim.MarshalPayload(sim.FlingEncounterPayload{TargetID: affID})
	rawOpen, _ := sim.MarshalPayload(sim.ProposeOpenRelPayload{TargetID: primID, TargetMode: modern.RelModeOpen})
	rawPoly, _ := sim.MarshalPayload(sim.AddPolyPartnerPayload{TargetID: affID})
	rawClose, _ := sim.MarshalPayload(sim.CloseRelationshipPayload{TargetID: primID})
	rawCon, _ := sim.MarshalPayload(sim.SetContraceptionPayload{Stance: modern.ContraceptionLARC})
	for _, tc := range []struct {
		cmdType string
		payload []byte
	}{
		{sim.CmdStartAffair, rawAff},
		{sim.CmdFlingEncounter, rawFl},
		{sim.CmdProposeOpenRelationship, rawOpen},
		{sim.CmdAddPolyPartner, rawPoly},
		{sim.CmdCloseRelationship, rawClose},
		{sim.CmdSetContraception, rawCon},
	} {
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: tc.cmdType, Payload: tc.payload})
			plain := ansi.Strip(m.View())
			if strings.Contains(plain, tc.cmdType) {
				t.Fatalf("[%s] expected friendly preview title for %s, got raw command ID", lang, tc.cmdType)
			}
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
	}
}

func TestV0130SocialCirclesNetworkingUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(77130, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         26,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     10_000_000,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	spawnNetNPC := func(name, kind string, inf, favor float64, tags []string) kernel.EntityID {
		e := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPerson,
			NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam(name), "ru": kernel.StrParam(name)}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:stress": 15, "core:stat:education": 80},
			Alive:     true,
		})
		_ = kernel.SetComponent(e, eng.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: name, FullNameRU: name, AgeYears: 40,
			CitizenshipCountryID: apc.ResidenceCountryID, ResidenceCountryID: apc.ResidenceCountryID, ResidenceCityID: apc.ResidenceCityID,
			LifestyleTier: modern.LifestyleComfortable,
		})
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: e.ID, Kind: kind, Strength: 72, Tags: tags,
			Meta: map[string]float64{modern.MetaInfluence: inf, modern.MetaFavor: favor},
		})
		return e.ID
	}
	bossID := spawnNetNPC("Director Lane", kernel.RelBoss, 0.85, 2.0, []string{"sector:tech"})
	invID := spawnNetNPC("Angel Varma", kernel.RelInvestor, 0.90, 1.5, []string{"tier:vc"})
	rivalID := spawnNetNPC("Rival Peer", kernel.RelRival, 0.55, 0, []string{"domain:workplace"})
	if ids := ws.Graph.FindBetween(actor.ID, rivalID, kernel.RelRival); len(ids) > 0 {
		ws.Graph.Get(ids[0]).Meta[modern.MetaRivalry] = 65
	}

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabSocial
	m.SocialCursor = 0
	m.ShowDrawer = true

	// 1. People tab + Drawer layout geometry check across EN/RU viewports with VIP/Reach/Finances labels.
	rawPin0, _ := sim.MarshalPayload(sim.SetContactPinPayload{TargetID: bossID, Pin: modern.PinHigh})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetContactPin, Payload: rawPin0})
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0130_people_networking_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0130_people_networking_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}
	m.ShowDrawer = false

	// 2. Cyrillic 'щ' -> 'o' opens Social Circles modal; Down + Right edits tier; Tab minimizes; Reopen restores; [S] previews.
	m.Lang = "ru"
	m.Update(keyRune('щ'))
	if !m.HasModal("social_circles") {
		t.Fatal("expected Cyrillic 'щ' -> 'o' on TabSocial to open ShowSocialCirclesModal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0130_social_circles_modal_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0130_social_circles_modal_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("social_circles") || len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != tui.MinimizedSocialCircles {
		t.Fatalf("expected MinimizedSocialCircles in dock after [Tab], got %+v", m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("social_circles") || m.SocialCirclesCursor != 1 {
		t.Fatalf("expected ReopenMinimizedModal to restore SocialCirclesCursor=1, got cursor=%d show=%v", m.SocialCirclesCursor, m.HasModal("social_circles"))
	}
	m.Update(keyRune('s'))
	if m.HasModal("social_circles") || m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSetSocialPriority {
		t.Fatalf("expected [S] in social circles modal to open CmdSetSocialPriority preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 3. Cyrillic 'т' -> 'n' cycles selected contact pin via CmdSetContactPin preview.
	m.Lang = "ru"
	m.SocialCursor = 0
	m.Update(keyRune('т'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSetContactPin {
		t.Fatalf("expected Cyrillic 'т' -> 'n' to queue CmdSetContactPin preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 4. Verify humanCommandTitle localization for all 7 v0.13.0 commands.
	rawPrio, _ := sim.MarshalPayload(sim.SetSocialPriorityPayload{Circle: modern.CircleWork, Priority: modern.PrioHigh})
	rawPin, _ := sim.MarshalPayload(sim.SetContactPinPayload{TargetID: invID, Pin: modern.PinHigh})
	rawGive, _ := sim.MarshalPayload(sim.NetworkGivePayload{TargetID: bossID, Kind: modern.GiveHelpProject})
	rawAsk, _ := sim.MarshalPayload(sim.AskRecommendationPayload{TargetID: bossID, Category: modern.LetterCareer})
	rawIntro, _ := sim.MarshalPayload(sim.RequestIntroPayload{BrokerID: bossID, TargetKind: kernel.RelMentor})
	rawPitch, _ := sim.MarshalPayload(sim.PitchInvestorPayload{InvestorID: invID})
	rawApp, _ := sim.MarshalPayload(sim.EnrollApprenticeshipPayload{TradeSpec: modern.TradeElecHVAC})
	for _, tc := range []struct {
		cmdType string
		payload []byte
	}{
		{sim.CmdSetSocialPriority, rawPrio},
		{sim.CmdSetContactPin, rawPin},
		{sim.CmdNetworkGive, rawGive},
		{sim.CmdAskRecommendation, rawAsk},
		{sim.CmdRequestIntro, rawIntro},
		{sim.CmdPitchInvestor, rawPitch},
		{sim.CmdEnrollApprenticeship, rawApp},
	} {
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: tc.cmdType, Payload: tc.payload})
			plain := ansi.Strip(m.View())
			if strings.Contains(plain, tc.cmdType) {
				t.Fatalf("[%s] expected friendly preview title for %s, got raw command ID", lang, tc.cmdType)
			}
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
	}
}

func TestV0131IdentityModalPeopleHeritageLawAndCommandsUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(91319, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         26,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     4_000_000,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHomo,
		ReligionOverride:    string(modern.ReligionCatholic),
		ReligiosityOverride: string(modern.ReligiosityObservant),
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Heritage = []modern.HeritageShare{
		{EthnicityID: "german_native", WeightBPS: 7500},
		{EthnicityID: "turkish_german", WeightBPS: 2500},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	partner := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Lukas Weber"), "ru": kernel.StrParam("Лукас Вебер")}),
	})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Lukas Weber", FullNameRU: "Лукас Вебер",
		NationalityEN: "German", NationalityRU: "Немец",
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHomo,
		Heritage:   []modern.HeritageShare{{EthnicityID: "german_native", WeightBPS: 10_000}},
		ReligionID: string(modern.ReligionProtestant), Religiosity: string(modern.ReligiosityCultural),
		AgeYears: 27, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 85,
		Tags: []string{modern.StageEngaged, "discreet_mode"},
	})

	m := tui.NewModel(eng, tui.Options{Lang: "en", ASCII: false, Width: 120, Height: 36})
	m.CloseModal("launch_fork")

	// 1. Open Identity & Beliefs modal via OpenIdentityModal, cycle Convert & Transition rows, check EN/RU layout across viewports.
	m.OpenIdentityModal()
	if !m.HasModal("identity") {
		t.Fatal("expected ShowIdentityModal = true after OpenIdentityModal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 40, Y: 14})
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0131_identity_modal_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "BW ") {
				t.Fatalf("v0131_identity_modal_%s leaked banned 'BW ' token:\n%s", lang, plain)
			}
			if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0131_identity_modal_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}

	// Minimize to dock and reopen cleanly.
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("identity") || len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != tui.MinimizedIdentity {
		t.Fatalf("expected MinimizedIdentity in dock, got %+v", m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("identity") {
		t.Fatal("expected ReopenMinimizedModal to reopen ShowIdentityModal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 2. Render People tab + Drawer for same-sex partner across EN/RU.
	m.ActiveTab = tui.TabSocial
	m.ShowDrawer = true
	for i, c := range eng.QuerySocial("en").Contacts {
		if c.PersonID == partner.ID {
			m.SocialCursor = i
			break
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		frame := m.View()
		assertFrameGeometry(t, "v0131_people_heritage_"+lang, frame, 120, 36)
		plain := ansi.Strip(frame)
		if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
			t.Fatalf("v0131_people_heritage_%s leaked raw key:\n%s", lang, plain)
		}
	}

	// 3. Verify friendly Preview command titles for all 6 v0.13.1 commands (zero raw IDs).
	rawCU, _ := sim.MarshalPayload(sim.EnterCivilUnionPayload{TargetID: partner.ID})
	rawDM, _ := sim.MarshalPayload(sim.ToggleDiscreetModePayload{TargetID: partner.ID})
	rawTR, _ := sim.MarshalPayload(sim.TransitionStepPayload{Step: "social", TargetGender: modern.GenderNonBinary})
	rawNM, _ := sim.MarshalPayload(sim.ChangeNamePayload{FullNameEN: "Max Weber", FullNameRU: "Макс Вебер"})
	rawBL, _ := sim.MarshalPayload(sim.ChangeBeliefPayload{Mode: "step_back"})
	rawCT, _ := sim.MarshalPayload(struct{}{})
	for _, tc := range []struct {
		cmdType string
		payload []byte
	}{
		{sim.CmdEnterCivilUnion, rawCU},
		{sim.CmdToggleDiscreetMode, rawDM},
		{sim.CmdTransitionStep, rawTR},
		{sim.CmdChangeName, rawNM},
		{sim.CmdChangeBelief, rawBL},
		{sim.CmdChurchTaxOptOut, rawCT},
	} {
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: tc.cmdType, Payload: tc.payload})
			plain := ansi.Strip(m.View())
			if strings.Contains(plain, tc.cmdType) {
				t.Fatalf("[%s] expected friendly preview title for %s, got raw command ID", lang, tc.cmdType)
			}
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
	}
}

func TestV0132FamilyPlanModalAndPregnancyParentalLeaveUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(91329, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         35,
		CountryISO3:         "SWE",
		CityDefID:           "world:city:swe_stockholm",
		StartingCashUSD:     25_000_000,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine SWE: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Heritage = []modern.HeritageShare{{EthnicityID: "nordic_majority", WeightBPS: 10_000}}
	pc.PregnancyMonthsLeft = 5
	pc.PregnancyFetusCount = 1
	pc.PregnancyConfirmed = true
	pc.PrenatalPrepTier = modern.PrenatalPrepStandard
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 99, EmployerCountryID: pc.ResidenceCountryID, EmployerCityID: pc.ResidenceCityID,
		CareerDefID: "software_engineer", SectorID: "tech", Rung: 4, RemoteTier: modern.RemoteOnsite,
		Currency: "sek", MonthlySalary: 550_000,
	})

	partner := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Erik Lindberg"), "ru": kernel.StrParam("Эрик Линдберг")}),
	})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Erik Lindberg", FullNameRU: "Эрик Линдберг",
		NationalityEN: "Swedish", NationalityRU: "Швед",
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
		Heritage: []modern.HeritageShare{{EthnicityID: "nordic_majority", WeightBPS: 10_000}},
		AgeYears: 36, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: partner.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 90,
		Tags: []string{modern.StageMarried},
	})

	m := tui.NewModel(eng, tui.Options{Lang: "en", ASCII: false, Width: 120, Height: 36})
	m.CloseModal("launch_fork")

	// 1. Open Family Planning modal via [H] on People tab, cycle options, check EN/RU across viewports.
	m.ActiveTab = tui.TabSocial
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	if !m.HasModal("family_plan") {
		t.Fatal("expected [H] on People tab to open ShowFamilyPlanModal")
	}
	for row := 0; row < 6; row++ {
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m.Update(tea.KeyMsg{Type: tea.KeyRight})
	}
	m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 40, Y: 14})
	m.FamilyPlanModalCursor = 1
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0132_family_plan_modal_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "BW ") {
				t.Fatalf("v0132_family_plan_modal_%s leaked banned 'BW ' token:\n%s", lang, plain)
			}
			if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0132_family_plan_modal_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}

	// Minimize & Reopen roundtrip.
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("family_plan") || len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != tui.MinimizedFamilyPlan {
		t.Fatalf("expected MinimizedFamilyPlan in dock, got %+v", m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("family_plan") {
		t.Fatal("expected ReopenMinimizedModal to reopen ShowFamilyPlanModal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 2. Active Parental Leave + Adoption Queue on Desk, Drawer, and People views.
	pc.PregnancyMonthsLeft = 0
	pc.ParentalLeaveUntilTick = ws.Clock.Tick + 6
	pc.ParentalLeavePayRatio = 0.80
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	soc.ActiveAdoption = &modern.AdoptionState{Bracket: modern.AdoptBracketYoung, MonthsLeft: 7, TotalMonths: 11}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, soc)

	m.ShowDrawer = true
	for _, tab := range []tui.Tab{tui.TabDesk, tui.TabSocial} {
		m.ActiveTab = tab
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
			frame := m.View()
			assertFrameGeometry(t, "v0132_status_"+lang, frame, 120, 36)
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "BW ") {
				t.Fatalf("v0132 tab %d (%s) leaked banned 'BW ' token:\n%s", tab, lang, plain)
			}
			if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0132 tab %d (%s) leaked raw key:\n%s", tab, lang, plain)
			}
		}
	}

	// 3. Friendly Preview command titles for all v0.13.2 commands.
	rawFP, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "preserve_fertility"})
	rawLeave, _ := sim.MarshalPayload(sim.EndParentalLeaveEarlyPayload{})
	for _, tc := range []struct {
		cmdType string
		payload []byte
	}{
		{sim.CmdHaveChild, nil},
		{sim.CmdFamilyPlan, rawFP},
		{sim.CmdEndParentalLeaveEarly, rawLeave},
	} {
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: tc.cmdType, Payload: tc.payload})
			plain := ansi.Strip(m.View())
			if strings.Contains(plain, tc.cmdType) {
				t.Fatalf("[%s] expected friendly preview title for %s, got raw command ID", lang, tc.cmdType)
			}
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
	}
}

func TestV0133EstateWillsModalMinorHeirAndHandoverUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(13310, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       36,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   80_000_000,
		StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	minorChild := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Mia Weber"), "ru": kernel.StrParam("Миа Вебер")}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 94, "core:stat:stress": 5},
	})
	_ = kernel.SetComponent(minorChild, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Mia Weber", FullNameRU: "Миа Вебер",
		BirthTick: ws.Clock.Tick - 8*12, AgeYears: 8,
		ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID, TaxResidencyCountryID: pc.TaxResidencyCountryID,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: minorChild.ID, Kind: kernel.RelChild, Strength: 95, CreatedAt: ws.Clock.Tick})
	ws.Graph.Add(kernel.Relation{From: minorChild.ID, To: actorID, Kind: kernel.RelParent, Strength: 95, CreatedAt: ws.Clock.Tick})

	adultSib := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Lukas Weber"), "ru": kernel.StrParam("Лукас Вебер")}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:stress": 10},
	})
	_ = kernel.SetComponent(adultSib, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Lukas Weber", FullNameRU: "Лукас Вебер",
		BirthTick: ws.Clock.Tick - 34*12, AgeYears: 34,
		ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID, TaxResidencyCountryID: pc.TaxResidencyCountryID,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: adultSib.ID, Kind: kernel.RelSibling, Symmetric: true, Strength: 82})

	for attempt := 0; attempt < 12 && len(eng.QueryBusinesses("en")) == 0; attempt++ {
		rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{CityID: pc.ResidenceCityID, SectorID: "tech", SeedCapital: 4_000_000})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
	}
	rawWill, _ := sim.MarshalPayload(sim.SetWillPayload{
		Preset: modern.WillPresetPrimaryHeir, PrimaryHeirID: minorChild.ID, GuardianID: adultSib.ID,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetWill, Payload: rawWill}); err != nil {
		t.Fatalf("CmdSetWill: %v", err)
	}
	rawTL, _ := sim.MarshalPayload(sim.ManageTermLifePayload{Action: "enroll", Tier: modern.TermLifeTier5x})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdManageTermLife, Payload: rawTL}); err != nil {
		t.Fatalf("CmdManageTermLife: %v", err)
	}

	m := tui.NewModel(eng, tui.Options{Lang: "en", ASCII: false, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabSocial

	// 1. Open Estate & Wills modal via [B] on People tab, cycle options, check EN/RU across viewports.
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	if !m.HasModal("estate") {
		t.Fatal("expected [B] on People tab to open ShowEstateModal")
	}
	for row := 0; row < 6; row++ {
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m.Update(tea.KeyMsg{Type: tea.KeyRight})
	}
	m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 40, Y: 14})
	m.EstateModalCursor = 0
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v0133_estate_modal_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "BW ") {
				t.Fatalf("v0133_estate_modal_%s leaked banned 'BW ' token:\n%s", lang, plain)
			}
			if strings.Contains(plain, "ui.") || strings.Contains(plain, "modern.") {
				t.Fatalf("v0133_estate_modal_%s leaked raw key:\n%s", lang, plain)
			}
		}
	}

	// Dock Minimize & Reopen roundtrip.
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("estate") || len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != tui.MinimizedEstateWills {
		t.Fatalf("expected MinimizedEstateWills in dock, got %+v", m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("estate") {
		t.Fatal("expected ReopenMinimizedModal to reopen ShowEstateModal")
	}
	for r := 0; r <= 6; r++ {
		m.EstateModalCursor = r
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if m.ActivePreview != nil {
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			m.OpenEstateModal()
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Drawer + People tab rendering with Estate & Wills status strip.
	m.ShowDrawer = true
	m.ActiveTab = tui.TabSocial
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	assertFrameGeometry(t, "v0133_social_drawer", m.View(), 120, 36)
	m.ShowDrawer = false

	// 2. Friendly Preview command titles for all v0.13.3 commands.
	rawAss, _ := sim.MarshalPayload(sim.AssignBusinessHeirPayload{HeirID: adultSib.ID})
	rawHov, _ := sim.MarshalPayload(sim.HandoverBusinessPayload{})
	for _, tc := range []struct {
		cmdType string
		payload []byte
	}{
		{sim.CmdSetWill, rawWill},
		{sim.CmdAssignBusinessHeir, rawAss},
		{sim.CmdHandoverBusiness, rawHov},
		{sim.CmdManageTermLife, rawTL},
	} {
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: tc.cmdType, Payload: tc.payload})
			plain := ansi.Strip(m.View())
			if strings.Contains(plain, tc.cmdType) {
				t.Fatalf("[%s] expected friendly preview title for %s, got raw command ID", lang, tc.cmdType)
			}
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
	}

	// 3. End-of-Life screen with Minor Heir [Trust <18] badge & playable Minor Trust continuation.
	actor.Alive = false
	pc.DeathCauseKey = modern.DeathCauseCardiovascular
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	m.OpenModal("end_screen")
	m.EndHeirCursor = 0
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		frame := m.View()
		assertFrameGeometry(t, "v0133_minor_heir_endscreen_"+lang, frame, 120, 36)
		plain := ansi.Strip(frame)
		wantBadge := "[Trust <18]"
		if lang == "ru" {
			wantBadge = "[Траст <18]"
		}
		if !strings.Contains(plain, wantBadge) {
			t.Fatalf("[%s] expected %q badge on minor heir end screen:\n%s", lang, wantBadge, plain)
		}
		if strings.Contains(plain, "missing:") {
			t.Fatalf("[%s] leaked missing locale key on end screen:\n%s", lang, plain)
		}
		if !strings.Contains(plain, "2%") {
			t.Fatalf("[%s] expected 2%% probate from formal will on deceased actor end screen:\n%s", lang, plain)
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("end_screen") || ws.ActiveActorID != minorChild.ID {
		t.Fatalf("expected minor heir succession from EndScreen, ShowEndScreen=%v ActiveActorID=%d", m.HasModal("end_screen"), ws.ActiveActorID)
	}
}

func TestV0140WorldMobilityPriceUIAndVisasModal(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(14020, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       26,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   90_000_000,
		StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	m := tui.NewModel(eng, tui.Options{Lang: "en", ASCII: false, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabWorld

	// Select non-current foreign city (NYC / USA) to inspect relocation price UI & footer.
	w := eng.QueryWorld("en")
	nycIdx := -1
	var nycID kernel.EntityID
	for i, ci := range w.Cities {
		if ci.CountryISO3 == "USA" {
			nycIdx = i
			nycID = ci.CityID
			break
		}
	}
	if nycIdx < 0 {
		t.Fatalf("expected USA city in active world")
	}
	m.CityCursor = nycIdx

	for _, vp := range []struct{ w, h int }{{120, 36}, {100, 30}, {80, 24}} {
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
			frame := m.View()
			assertFrameGeometry(t, fmt.Sprintf("v0140_world_prices_%s_%dx%d", lang, vp.w, vp.h), frame, vp.w, vp.h)
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "missing:") {
				t.Fatalf("[%s %dx%d] missing locale key on World tab:\n%s", lang, vp.w, vp.h, plain)
			}
			if vp.w == 120 {
				wantLbl := "Total:"
				wantBtn := "[V: Visas & Langs]"
				if lang == "ru" {
					wantLbl = "Итого:"
					wantBtn = "[V: Визы и языки]"
				}
				if !strings.Contains(plain, wantLbl) || !strings.Contains(plain, wantBtn) {
					t.Fatalf("[%s] expected %q and %q on World tab:\n%s", lang, wantLbl, wantBtn, plain)
				}
			}
		}
	}

	// Cyrillic 'м' -> 'v' parity opens Visas & Languages modal for selected city (USA).
	m.Lang = "ru"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'м'}})
	if !m.HasModal("mobility") || m.MobilityTargetISO != "USA" {
		t.Fatalf("expected Cyrillic 'м' on World tab to open ShowMobilityModal for USA, got show=%v iso=%q", m.HasModal("mobility"), m.MobilityTargetISO)
	}

	// Render Section 0 (Visas) and Section 1 (Languages) across EN/RU viewports + cycle country + minimize/reopen.
	for _, sec := range []int{0, 1} {
		m.MobilitySection = sec
		for _, vp := range []struct{ w, h int }{{120, 36}, {100, 30}, {80, 24}} {
			for _, lang := range []string{"en", "ru"} {
				m.Lang = lang
				m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
				frame := m.View()
				assertFrameGeometry(t, fmt.Sprintf("v0140_mobility_sec%d_%s_%dx%d", sec, lang, vp.w, vp.h), frame, vp.w, vp.h)
				if strings.Contains(ansi.Strip(frame), "missing:") {
					t.Fatalf("[%s %dx%d sec=%d] leaked missing locale key in mobility modal", lang, vp.w, vp.h, sec)
				}
			}
		}
	}

	m.Lang = "en"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.Update(keyRune('['))
	m.Update(keyRune(']'))
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp})
	// Selecting locked PR sets MobilityNotice without closing modal.
	m.MobilitySection = 0
	m.MobilityCursor = 2
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.HasModal("mobility") || m.MobilityNotice == "" {
		t.Fatalf("expected locked PR pathway to keep ShowMobilityModal open with MobilityNotice, got show=%v notice=%q", m.HasModal("mobility"), m.MobilityNotice)
	}
	// Selecting Skilled Work (Cursor 0) routes through Action Preview cleanly!
	m.MobilityCursor = 0
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("mobility") || m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdApplyVisa {
		t.Fatalf("expected Skilled Work Enter to open ApplyVisa preview, got show=%v prev=%+v", m.HasModal("mobility"), m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	// Re-open on Languages section (Section 1), start course via Enter -> CmdTakeLanguageCourse preview!
	m.OpenMobilityModal("USA")
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.MobilityCursor = 0
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("mobility") || m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdTakeLanguageCourse {
		t.Fatalf("expected Languages section Enter to open TakeLanguageCourse preview, got show=%v prev=%+v", m.HasModal("mobility"), m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.OpenMobilityModal("USA")
	m.Update(tea.KeyMsg{Type: tea.KeyLeft}) // back to section 0
	m.Update(tea.KeyMsg{Type: tea.KeyTab})  // minimize
	if m.HasModal("mobility") || len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != tui.MinimizedMobility {
		t.Fatalf("expected MinimizedMobility in dock, got show=%v dock=%+v", m.HasModal("mobility"), m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("mobility") {
		t.Fatal("expected ReopenMinimizedModal to reopen ShowMobilityModal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("mobility") {
		t.Fatal("expected Esc to close ShowMobilityModal")
	}

	// Global Search: typing "vienna" does NOT open mobility modal; Ctrl+V closes search & opens modal for chosen country!
	m.Update(keyRune('g'))
	for _, r := range "vienna" {
		m.Update(keyRune(r))
	}
	if m.HasModal("mobility") || m.GlobalSearchQuery != "vienna" {
		t.Fatalf("expected plain 'v' in Global Search to append to query, got showMob=%v q=%q", m.HasModal("mobility"), m.GlobalSearchQuery)
	}
	assertFrameGeometry(t, "v0140_global_search_vienna", m.View(), 120, 36)
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlV})
	if m.HasModal("global_search") || !m.HasModal("mobility") || m.MobilityTargetISO != "AUT" {
		t.Fatalf("expected Ctrl+V on Vienna to hand off to ShowMobilityModal(AUT), got search=%v mob=%v iso=%q",
			m.HasModal("global_search"), m.HasModal("mobility"), m.MobilityTargetISO)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// InspectCity / InspectStats drawer coverage + Actions Hub open_mobility_modal intent.
	m.ShowDrawer = true
	m.ActiveTab = tui.TabWorld
	m.CityCursor = nycIdx
	if tgt := m.ActiveInspectTarget(); tgt.Kind != tui.InspectCity || tgt.EntityID != nycID {
		t.Fatalf("expected InspectCity for NYC (%d), got %+v", nycID, tgt)
	}
	assertFrameGeometry(t, "v0140_drawer_city", m.View(), 120, 36)
	m.ActiveTab = tui.TabDesk
	m.DeskCursor = 99
	if tgt := m.ActiveInspectTarget(); tgt.Kind != tui.InspectStats {
		t.Fatalf("expected InspectStats when desk cursor past opps, got %+v", tgt)
	}
	assertFrameGeometry(t, "v0140_drawer_stats", m.View(), 120, 36)
	m.ShowDrawer = false

	m.ActiveTab = tui.TabWorld
	m.CityCursor = nycIdx
	m.OpenActionsHub()
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	for _, r := range "visas" {
		m.Update(keyRune(r))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("actions_hub") || !m.HasModal("mobility") {
		t.Fatalf("expected Actions Hub visas search + Enter to open ShowMobilityModal, got hub=%v mob=%v", m.HasModal("actions_hub"), m.HasModal("mobility"))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Friendly preview titles for all 3 v0.14.0 commands.
	rawVisa, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "USA", Kind: modern.VisaSkilledWork})
	rawLang, _ := sim.MarshalPayload(sim.TakeLanguageCoursePayload{LanguageID: modern.LangJapanese})
	rawNat, _ := sim.MarshalPayload(sim.ApplyNaturalizationPayload{TargetISO3: "USA"})
	for _, tc := range []struct {
		cmdType string
		payload []byte
	}{
		{sim.CmdApplyVisa, rawVisa},
		{sim.CmdTakeLanguageCourse, rawLang},
		{sim.CmdApplyNaturalization, rawNat},
	} {
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: tc.cmdType, Payload: tc.payload})
			plain := ansi.Strip(m.View())
			if strings.Contains(plain, tc.cmdType) {
				t.Fatalf("[%s] expected friendly preview title for %s, got raw command ID", lang, tc.cmdType)
			}
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
	}
}

func TestV0141StudyAbroadWHVAndFamilyToggleUI(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14199, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         24,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     95_000_000,
		StartingEducation:   88,
		AutoPilotGuardrails: false,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actID := eng.State.ActiveActorID
	act := eng.State.Entities.Get(actID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "DEU"}}
	pc.Degrees = []string{modern.DegreeBachelors}
	pc.LanguageFluencies[modern.LangEnglish] = 80.0
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	var deuID, usaID, deuCityID, usaCityID kernel.EntityID
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCountry) {
		if cEnt := eng.State.Entities.Get(cid); cEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); ok {
				switch cc.ISO3 {
				case "DEU":
					deuID = cid
				case "USA":
					usaID = cid
				}
			}
		}
	}
	for _, ci := range eng.QueryWorld("en").Cities {
		switch ci.CountryISO3 {
		case "DEU":
			if deuCityID == 0 {
				deuCityID = ci.CityID
			}
		case "USA":
			if usaCityID == 0 {
				usaCityID = ci.CityID
			}
		}
	}
	spEnt := eng.State.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Jordan Taylor"), "ru": kernel.StrParam("Джордан Тейлор")}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 85, "core:stat:education": 72},
	})
	_ = kernel.SetComponent(spEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 25, CitizenshipCountryID: usaID, ResidenceCountryID: deuID, ResidenceCityID: deuCityID,
	})
	spRel := kernel.Relation{From: actID, To: spEnt.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 88, CreatedAt: 0}
	modern.SetRelationStage(&spRel, modern.StageMarried, 0)
	eng.State.Graph.Add(spRel)

	childEnt := eng.State.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90},
	})
	_ = kernel.SetComponent(childEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 5, CitizenshipCountryID: deuID, ResidenceCountryID: deuID, ResidenceCityID: deuCityID,
	})
	eng.State.Graph.Add(kernel.Relation{From: actID, To: childEnt.ID, Kind: kernel.RelChild, Strength: 95})

	if !eng.HasAccompanyingEligibleFamily() {
		t.Fatal("expected HasAccompanyingEligibleFamily=true for married actor with minor child")
	}

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36})
	m.CloseModal("launch_fork")

	// 1. Education modal Study Abroad destination cycling + Step 4 confirm payload propagation.
	m.OpenEducationModal()
	if m.EduTargetISO != "" {
		t.Fatalf("expected initial EduTargetISO empty (home), got %q", m.EduTargetISO)
	}
	m.Update(keyRune(']'))
	if m.EduTargetISO == "" {
		t.Fatal("expected ']' in EducationModal to switch to abroad country")
	}
	firstAbroad := m.EduTargetISO
	m.Update(keyRune('['))
	if m.EduTargetISO != "" {
		t.Fatalf("expected '[' to cycle back to home, got %q", m.EduTargetISO)
	}
	m.Update(keyRune('c'))
	if m.EduTargetISO != firstAbroad {
		t.Fatalf("expected 'c' to cycle forward to %q, got %q", firstAbroad, m.EduTargetISO)
	}

	viewports := [][2]int{{120, 36}, {100, 30}, {80, 24}}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range viewports {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, fmt.Sprintf("v0141_study_abroad_%s_%dx%d", lang, vp[0], vp[1]), frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.edu.") {
				t.Fatalf("unresolved locale key in EducationModal (%s): %s", lang, plain)
			}
		}
	}

	// Test clicking [>] on Study Abroad destination bar cycles destination.
	m.Lang = "en"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	eduFrame := m.View()
	clickedDest := false
	for y, ln := range strings.Split(ansi.Strip(eduFrame), "\n") {
		if col := strings.Index(ln, "[>]"); col >= 0 {
			clickX := ansi.StringWidth(ln[:col])
			before := m.EduTargetISO
			m.Update(tea.MouseMsg{X: clickX, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
			if m.EduTargetISO != before {
				clickedDest = true
			}
			break
		}
	}
	if !clickedDest {
		t.Fatal("expected clicking [>] on Study Country bar to cycle destination")
	}
	for m.EduTargetISO != "USA" {
		m.Update(keyRune(']'))
		if m.EduTargetISO == firstAbroad {
			break
		}
	}

	// Walk through steps 0->1->2->3->confirm and verify TargetCountryISO3 propagates into preview + [F] toggles on Study Abroad preview.
	catUS := eng.QueryEducationCatalogForCountry("en", m.EduTargetISO)
	for i, d := range catUS.Degrees {
		if d.Tier == modern.DegreeMasters {
			m.EduTierCursor = i
			break
		}
	}
	for step := 0; step < 4; step++ {
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	if m.PendingCmd == nil || m.PendingCmd.Type != sim.CmdEnrollEducation {
		t.Fatalf("expected CmdEnrollEducation preview on step 4 confirm, got %+v", m.PendingCmd)
	}
	var enrollP sim.EnrollEducationPayload
	if err := json.Unmarshal(m.PendingCmd.Payload, &enrollP); err != nil {
		t.Fatalf("unmarshal EnrollEducationPayload: %v", err)
	}
	if enrollP.TargetCountryISO3 != m.EduTargetISO {
		t.Fatalf("expected TargetCountryISO3=%q, got %q", m.EduTargetISO, enrollP.TargetCountryISO3)
	}
	m.Update(keyRune('f'))
	_ = json.Unmarshal(m.PendingCmd.Payload, &enrollP)
	if !enrollP.AccompanyFamily {
		t.Fatal("expected 'f' in Study Abroad preview modal to toggle AccompanyFamily=true")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 2. [F] Family Preview toggle on cross-border CmdApplyVisa & CmdRelocate previews (EN & RU across all 3 viewports).
	rawVisaUS, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "USA", Kind: modern.VisaSkilledWork})
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawVisaUS})
	m.Update(keyRune('f'))
	var visaP sim.ApplyVisaPayload
	_ = json.Unmarshal(m.PendingCmd.Payload, &visaP)
	if !visaP.AccompanyFamily {
		t.Fatal("expected 'f' in ApplyVisa preview modal to toggle AccompanyFamily=true")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Grant active USA Spouse Visa so cross-border CmdRelocate to NYC previews valid move costs (+35% on Family=true).
	pcRel, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	modern.UpsertVisaRecord(&pcRel, modern.VisaRecord{
		CountryISO3: "USA", CountryID: usaID, Kind: modern.VisaSpouseFamily, SponsorSpouseID: spEnt.ID,
		GrantedAtTick: 0, ExpiresAtTick: 24, WorkRight: modern.WorkRightFull,
	})
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pcRel)

	rawReloc, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: usaCityID})
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawReloc})
	if m.ActivePreview == nil || !m.ActivePreview.Valid {
		t.Fatalf("expected valid CmdRelocate preview, got %+v", m.ActivePreview)
	}
	deltaAlone := m.ActivePreview.GuaranteedDeltas[0].Delta
	m.Update(keyRune('f'))
	var relP sim.RelocatePayload
	_ = json.Unmarshal(m.PendingCmd.Payload, &relP)
	if !relP.AccompanyFamily {
		t.Fatal("expected 'f' in Relocate Preview modal to toggle AccompanyFamily=true")
	}
	if m.ActivePreview.GuaranteedDeltas[0].Delta == deltaAlone {
		t.Fatalf("expected +35%% move cost update after toggling Family=true, still %q", deltaAlone)
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range viewports {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, fmt.Sprintf("v0141_family_preview_%s_%dx%d", lang, vp[0], vp[1]), frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.preview.") || !strings.Contains(plain, "[F]") {
				t.Fatalf("[%s %dx%d] expected [F] Family toggle in Preview modal, got:\n%s", lang, vp[0], vp[1], plain)
			}
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 3. [V] Mobility modal displays all 8 pathways including Working Holiday, Spouse/Family, and Digital Nomad Visa across all viewports.
	m.OpenMobilityModal("USA")
	ov := eng.QueryMobilityOverview("en", "USA")
	if len(ov.Pathways) != 8 {
		t.Fatalf("expected 8 mobility pathways in v0.14.2, got %d", len(ov.Pathways))
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range viewports {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, fmt.Sprintf("v0141_mobility_7paths_%s_%dx%d", lang, vp[0], vp[1]), frame, vp[0], vp[1])
		}
	}
}

func TestV0142MNCTransferAndDigitalNomadUI(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14240, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 60_000_000, StartingEducation: 88,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	pc.NomadBurnoutActive = true
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	// Employ actor at NYC Tech MNC (Citrus Devices) with >= 18m tenure, Rung 4, Perf 92.
	var techMNCID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fEnt := ws.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](fEnt, eng.Components, modern.CompFirm); ok && fc.CityID == pc.ResidenceCityID && fc.SectorID == "tech" && fc.MNCGroupID != "" {
			techMNCID = fid
			break
		}
	}
	if techMNCID == 0 {
		t.Fatal("expected NYC tech MNC firm at bootstrap")
	}
	ws.Graph.Add(kernel.Relation{From: act.ID, To: techMNCID, Kind: kernel.RelEmployedBy, CreatedAt: 0})
	_ = kernel.SetComponent(act, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: techMNCID, EmployerCityID: pc.ResidenceCityID, EmployerCountryID: pc.ResidenceCountryID,
		CareerDefID: "principal_architect", SectorID: "tech", TrackID: "tech", Rung: 4, RemoteTier: modern.RemoteGlobal,
		Currency: "usd", MonthlySalary: 1_400_000, BaseMonthlySalary: 1_400_000, TenureMonths: 24, Performance: 92,
	})

	// Add healthy spouse to exercise [F] Family toggle in CmdRequestICT preview.
	spouse := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 86},
	})
	_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 27, CitizenshipCountryID: pc.CitizenshipCountryID, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	spRel := kernel.Relation{From: act.ID, To: spouse.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 85}
	modern.SetRelationStage(&spRel, modern.StageMarried, 0)
	ws.Graph.Add(spRel)

	// Grant active PRT IFICI expat tax visa on TaxResidencyCountryID to exercise Expat Tax display.
	prtID, err := eng.PromoteCountryToActive("PRT")
	if err != nil {
		t.Fatalf("Promote PRT: %v", err)
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	pc.TaxResidencyCountryID = prtID
	modern.UpsertVisaRecord(&pc, modern.VisaRecord{
		CountryISO3: "PRT", CountryID: prtID, Kind: modern.VisaDigitalNomad,
		GrantedAtTick: 0, ExpiresAtTick: 24, WorkRight: modern.WorkRightRemoteOnly,
		ExpatFlatTaxRate: 0.20, ExpatTaxActiveUntil: ws.Clock.Tick + 120,
	})
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	m := tui.NewModel(eng, tui.Options{Lang: "en", ASCII: false, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabWorld

	// Select Berlin MNC hub in World Tab.
	world := eng.QueryWorld("en")
	for i, ci := range world.Cities {
		if ci.CountryISO3 == "DEU" && ci.IsMNCHub {
			m.CityCursor = i
			break
		}
	}

	viewports := [][2]int{{120, 36}, {100, 30}, {80, 24}}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range viewports {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, fmt.Sprintf("v0142_world_mnc_%s_%dx%d", lang, vp[0], vp[1]), frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.world.") || strings.Contains(plain, "BW ") {
				t.Fatalf("TabWorld leaked raw key or banned token (%s %dx%d):\n%s", lang, vp[0], vp[1], plain)
			}
			if vp[0] == 120 && !strings.Contains(plain, "[T:") {
				t.Fatalf("expected [T: MNC Transfer] button in %s 120x36 TabWorld:\n%s", lang, plain)
			}
		}
	}

	// Press 't' in TabWorld -> opens CmdRequestICT Preview with [F] Family toggle.
	m.Lang = "en"
	m.Update(keyRune('t'))
	if m.PendingCmd == nil || m.PendingCmd.Type != sim.CmdRequestICT || m.ActivePreview == nil || !m.ActivePreview.Valid {
		t.Fatalf("expected 't' on MNC hub to open valid CmdRequestICT preview, got cmd=%+v prev=%+v", m.PendingCmd, m.ActivePreview)
	}
	m.Update(keyRune('f'))
	var ictP sim.RequestICTPayload
	_ = json.Unmarshal(m.PendingCmd.Payload, &ictP)
	if !ictP.AccompanyFamily {
		t.Fatal("expected 'f' in CmdRequestICT preview modal to toggle AccompanyFamily=true")
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range viewports {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, fmt.Sprintf("v0142_ict_preview_%s_%dx%d", lang, vp[0], vp[1]), frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "[missing:") || strings.Contains(plain, "modern.") {
				t.Fatalf("ICT Preview leaked missing/raw key (%s %dx%d):\n%s", lang, vp[0], vp[1], plain)
			}
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Open [V] Mobility Modal targeting ESP: 8 pathways (DNV eligible), Expat Flat Regime & Nomad Burnout tag cleanly rendered.
	m.OpenMobilityModal("ESP")
	m.MobilitySection = 0
	m.MobilityCursor = 3
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range viewports {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, fmt.Sprintf("v0142_mobility_dnv_%s_%dx%d", lang, vp[0], vp[1]), frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ui.mob.") || strings.Contains(plain, "modern.") || strings.Contains(plain, "[missing:") || strings.Contains(plain, "BW ") {
				t.Fatalf("MobilityModal leaked raw key/token (%s %dx%d):\n%s", lang, vp[0], vp[1], plain)
			}
			wantBurn := "Nomad Burnout"
			if lang == "ru" {
				wantBurn = "Выгорание кочевника"
			}
			if vp[0] == 120 && !strings.Contains(plain, wantBurn) {
				t.Fatalf("expected %q visible in MobilityModal header (%s 120x36):\n%s", wantBurn, lang, plain)
			}
		}
	}
}

func TestV0143ConscriptionCallupAndStatusUI(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14340, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     19,
		BiologicalSex:   modern.BioSexMale,
		CountryISO3:     "TUR",
		CityDefID:       "modern:city:istanbul",
		StartingCashUSD: 20_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	act := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	pc.EnrolledDegree = modern.DegreeBachelors
	pc.EnrolledMajor = "computer_science"
	pc.DegreeMonthsLeft = 24
	pc.SecondaryCompleted = true
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	var gotCallup bool
	for step := 0; step < 30; step++ {
		if len(eng.State.PendingInterrupts) > 0 {
			h := eng.State.PendingInterrupts[0]
			if h.StoryletID == modern.StoryletConscriptionCallup {
				gotCallup = true
				break
			}
			cID := ""
			if len(h.Choices) > 0 {
				cID = h.Choices[0].ID
			}
			rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: h.ID, ChoiceID: cID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes}); err != nil {
				t.Fatalf("drain interrupt %s: %v", h.StoryletID, err)
			}
			continue
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", step, err)
		}
	}
	if !gotCallup {
		t.Fatal("expected TUR male call-up notice by age 20")
	}

	m := tui.NewModel(eng, tui.Options{Lang: "en", ASCII: false, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.OpenModal("interrupt")

	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, fmt.Sprintf("v0143_callup_%s_%dx%d", lang, vp[0], vp[1]), frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "[missing:") || strings.Contains(plain, "modern.") {
				t.Fatalf("conscription callup modal leaked key (%s %dx%d):\n%s", lang, vp[0], vp[1], plain)
			}
			if vp[0] == 120 {
				want := "Military Call-Up Notice"
				if lang == "ru" {
					want = "Повестка на срочную"
				}
				if !strings.Contains(plain, want) {
					t.Fatalf("expected %q in callup modal (%s 120x36):\n%s", want, lang, plain)
				}
			}
		}
	}

	// Resolve serve_active -> verify Desk active Service status, then complete 6m -> verify Veteran badge.
	rawServe, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
		InterruptID: eng.State.PendingInterrupts[0].ID,
		ChoiceID:    "serve_active",
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawServe}); err != nil {
		t.Fatalf("resolve serve_active: %v", err)
	}
	m.CloseModal("interrupt")
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		frame := m.View()
		assertFrameGeometry(t, fmt.Sprintf("v0143_desk_active_%s", lang), frame, 120, 36)
		plain := ansi.Strip(frame)
		if strings.Contains(plain, "[missing:") || strings.Contains(plain, "modern.") {
			t.Fatalf("desk active service leaked key (%s):\n%s", lang, plain)
		}
		wantSvc := "Active Military Service"
		if lang == "ru" {
			wantSvc = "Срочная служба"
		}
		if !strings.Contains(plain, wantSvc) {
			t.Fatalf("expected %q on Desk (%s):\n%s", wantSvc, lang, plain)
		}
	}

	for step := 0; step < 6; step++ {
		for len(eng.State.PendingInterrupts) > 0 {
			h := eng.State.PendingInterrupts[0]
			cID := ""
			for _, ch := range h.Choices {
				if !eng.IsInterruptChoiceBlocked(h.StoryletID, ch.ID) && eng.CanAffordInterruptChoice(h.StoryletID, ch.ID) {
					cID = ch.ID
					break
				}
			}
			if cID == "" && len(h.Choices) > 0 {
				cID = h.Choices[0].ID
			}
			rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: h.ID, ChoiceID: cID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("completion tick %d: %v", step, err)
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		frame := m.View()
		plain := ansi.Strip(frame)
		wantVet := "[Veteran]"
		if lang == "ru" {
			wantVet = "[Ветеран]"
		}
		if !strings.Contains(plain, wantVet) {
			t.Fatalf("expected %q badge on Desk after service completion (%s):\n%s", wantVet, lang, plain)
		}
	}
}
