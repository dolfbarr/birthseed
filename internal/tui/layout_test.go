package tui_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/tui"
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

			// Switch to Custom Sandbox on Launch Fork, pick city #2, start character.
			m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
			m.Update(tea.KeyMsg{Type: tea.KeyTab})
			m.Update(tea.KeyMsg{Type: tea.KeyDown})
			m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if m.ShowLaunchFork || m.Engine.State.ActiveActorID == 0 {
				t.Fatal("expected Launch Fork Enter to spawn character and enter Desk")
			}

			// Advance one turn so Opportunities, Chronicle, Sparklines, and Last-Turn Delta Strip populate.
			m.Update(tea.KeyMsg{Type: tea.KeySpace})
			if !m.LastDelta.HasData {
				t.Fatal("expected LastDelta populated after Space advance")
			}

			// 2. Render all 6 tabs across Wide (120x36), Mid (100x30), and Compact (80x24) viewports,
			// with and without the cross-tab [i] Inspect Drawer!
			for _, vp := range viewports[:3] {
				m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
				for tabIdx, tabKey := range []rune{'1', '2', '3', '4', '5', '6'} {
					m.Update(keyRune(tabKey))
					frame := m.View()
					assertFrameGeometry(t, "tab/"+lang+"/"+vp.name+"/"+string(tabKey), frame, vp.w, vp.h)
					if tabIdx == 1 && !ascii {
						plain := ansi.Strip(frame)
						if !strings.ContainsAny(plain, "▁▂▃▄▅▆▇█") {
							t.Fatalf("expected sparkline bars on Markets tab (%s %s):\n%s", lang, vp.name, plain)
						}
					}
				}
			}
			// Toggle Inspect Drawer via Cyrillic 'ш' -> 'i' across all 6 tabs in Wide & Compact modes!
			m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
			m.Update(keyRune('ш'))
			if !m.ShowDrawer {
				t.Fatal("expected Cyrillic 'ш' to open Inspect Drawer")
			}
			for _, tabKey := range []rune{'1', '2', '3', '4', '5', '6'} {
				m.Update(keyRune(tabKey))
				assertFrameGeometry(t, "drawer_wide/"+lang+"/"+string(tabKey), m.View(), 120, 36)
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
			if m.ShowHelp {
				t.Fatal("expected Esc to close Help overlay")
			}

			// 4. Stochastic Action Preview modal (Tab 3 Career -> Apply Job) -> Confirm [Enter].
			m.Update(keyRune('3'))
			m.Update(tea.KeyMsg{Type: tea.KeyDown})
			m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if m.ActivePreview == nil {
				t.Fatal("expected Action Preview modal on Career Enter")
			}
			assertFrameGeometry(t, "preview/"+lang, m.View(), m.Width, m.Height)
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})

			// 5. PendingInterrupt Lock + Interrupt Modal resolution.
			m.Update(keyRune('1'))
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
			// Desk must show locked banner when interrupt is pending.
			deskLocked := m.View()
			assertFrameGeometry(t, "desk_locked/"+lang, deskLocked, m.Width, m.Height)
			tickBefore := m.Engine.State.Clock.Tick
			// Pressing Space must open Interrupt modal rather than advancing tick!
			m.Update(tea.KeyMsg{Type: tea.KeySpace})
			if m.Engine.State.Clock.Tick != tickBefore || !m.ShowInterrupt {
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

	// Markets tab: Cyrillic 'и' -> 'b' opens Buy Asset preview, confirm with Enter!
	m.Update(keyRune('2'))
	m.Update(keyRune('и'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdBuyAsset {
		t.Fatalf("expected Cyrillic 'и' to open buy_asset preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	// Markets tab: Cyrillic 'ы' -> 's' opens Sell Asset preview, confirm with Enter; 'щ' -> 'o' opens Buy Bond preview.
	m.Update(keyRune('ы'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSellAsset {
		t.Fatalf("expected Cyrillic 'ы' to open sell_asset preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(keyRune('щ'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdBuyBond {
		t.Fatalf("expected Cyrillic 'щ' to open buy_bond preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	// Career tab: Cyrillic 'ы' -> 's' lifestyle, 'и' -> 'b' buy item.
	m.Update(keyRune('3'))
	m.Update(keyRune('ы'))
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(keyRune('и'))
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	// Tab 4 Business: launch venture [N], toggle GM [G], corp debt [T], exit [X] via Action Preview.
	m.Update(keyRune('4'))
	m.Update(keyRune('n'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdStartBusiness {
		t.Fatalf("expected [N] on Business tab to open start_business preview, got %+v", m.ActivePreview)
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

	// Tab 5 Social: deepen bond [G], gift [V], marry [M], switch actor [W] previews.
	m.Update(keyRune('5'))
	m.Update(keyRune('g'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSocialAction {
		t.Fatalf("expected [G] on Social tab to open social_action preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(keyRune('v'))
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(keyRune('m'))
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(keyRune('w'))
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Tab 6 World: Cyrillic 'л' -> 'k' forks timeline, Tab switches branch, 'к' -> 'r' opens relocate preview.
	m.Update(keyRune('6'))
	m.Update(keyRune('л'))
	if len(m.Timelines) != 2 || m.ActiveTimelineID != "fork-1" {
		t.Fatalf("expected Cyrillic 'л' to fork timeline, got %+v active=%s", m.Timelines, m.ActiveTimelineID)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.ActiveTimelineID != "main" {
		t.Fatalf("expected Tab to switch back to main, got %s", m.ActiveTimelineID)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(keyRune('к'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdRelocate {
		t.Fatalf("expected Cyrillic 'к' to open relocate preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Cyrillic 'й' -> 'q' quits cleanly.
	m.Update(keyRune('й'))
	if !m.Quitting || m.View() != "" {
		t.Fatal("expected Cyrillic 'й' to quit cleanly")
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
	if m.ShowDiff || m.StatusMsg == "" {
		t.Fatalf("expected [D] guard before fork, ShowDiff=%v Status=%q", m.ShowDiff, m.StatusMsg)
	}

	// Advance main 1 quarter, fork fork-1, diverge with different actions & ticks!
	m.Update(tea.KeyMsg{Type: tea.KeySpace})
	m.Update(keyRune('6'))
	m.Update(keyRune('k')) // creates fork-1 at t=3
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 3_000_000})
	_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
	m.AdvanceTurn() // fork-1 -> t=6
	m.AdvanceTurn() // fork-1 -> t=9

	// Switch back to main, buy laptop, advance to t=6 so main=t6 and fork-1=t9.
	m.Update(keyRune('6'))
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	rawItem, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_laptop"})
	_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawItem})
	m.AdvanceTurn() // main -> t=6

	// Open Diff with Cyrillic 'в' -> 'd', toggle Common/Latest with Cyrillic 'ь' -> 'm', cycle target [Tab], check EN/RU @ 120x36 & 100x30.
	m.Update(keyRune('6'))
	m.Update(keyRune('в'))
	if !m.ShowDiff || m.DiffLatestHeads {
		t.Fatalf("expected ShowDiff=true Common-Tick default, got ShowDiff=%v Latest=%v", m.ShowDiff, m.DiffLatestHeads)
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
	if m.ShowDiff {
		t.Fatal("expected Esc to close Timeline Diff modal")
	}

	// Open Life Review / Dossier modal with Cyrillic 'у' -> 'e', scroll, check EN/RU geometry, close.
	m.Update(keyRune('у'))
	if !m.ShowLifeReview {
		t.Fatal("expected Cyrillic 'у' to open Life Review modal")
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		assertFrameGeometry(t, "review/"+lang, m.View(), m.Width, m.Height)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.ShowLifeReview {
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
	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	// Open palette with '/'.
	m.Update(keyRune('/'))
	if !m.ShowPalette {
		t.Fatal("expected '/' to open Command Palette")
	}

	// Layer 1 TextInput trap: typing 'q', 'l', '1' must append to PaletteQuery and NEVER quit, toggle lang, or switch tab!
	for _, r := range []rune{'q', 'l', '1'} {
		m.Update(keyRune(r))
	}
	if m.Quitting || m.Lang != "en" || m.PaletteQuery != "ql1" {
		t.Fatalf("Palette text trap violated: quitting=%v lang=%q query=%q", m.Quitting, m.Lang, m.PaletteQuery)
	}
	// Backspace deletes runes cleanly.
	for i := 0; i < 3; i++ {
		m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	}
	if m.PaletteQuery != "" {
		t.Fatalf("expected empty query after 3 backspaces, got %q", m.PaletteQuery)
	}

	// English fuzzy search "reloc" matches "Relocate to City", and Enter routes strictly through Action Preview modal!
	for _, r := range "reloc" {
		m.Update(keyRune(r))
	}
	assertFrameGeometry(t, "palette_en_120x36", m.View(), 120, 36)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	assertFrameGeometry(t, "palette_en_80x24", m.View(), 80, 24)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ShowPalette {
		t.Fatal("expected Enter in Palette to close Palette")
	}
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdRelocate {
		t.Fatalf("expected mutating palette action to route through Action Preview (relocate), got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Russian mode: open with Ctrl+P, type native Cyrillic "бизнес" (NOT translated to QWERTY!), verify fuzzy match & StartBusiness preview!
	m.Lang = "ru"
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	if !m.ShowPalette {
		t.Fatal("expected Ctrl+P to open Command Palette")
	}
	for _, r := range "бизнес" {
		m.Update(keyRune(r))
	}
	if m.PaletteQuery != "бизнес" {
		t.Fatalf("expected raw Cyrillic query preserved in Palette, got %q", m.PaletteQuery)
	}
	matches := m.FilterPaletteItems(m.PaletteQuery)
	if len(matches) == 0 {
		t.Fatal("expected Cyrillic query 'бизнес' to match Russian business commands")
	}
	assertFrameGeometry(t, "palette_ru_120x36", m.View(), 120, 36)

	// Navigate down and up, then Esc closes cleanly.
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.ShowPalette || m.PaletteQuery != "" {
		t.Fatal("expected Esc to close Palette and reset query")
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
	if !m.ShowGlobalSearch {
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
	if m.ShowGlobalSearch {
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
	if m.ShowGlobalSearch || m.GlobalSearchQuery != "" {
		t.Fatal("expected Esc to close Global Search cleanly")
	}

	// Verify v0.2 bilingual Command Palette entries ("офшор", "биотех", "лобби", "1080").
	for _, q := range []string{"офшор", "биотех", "лобби", "1080"} {
		if got := m.FilterPaletteItems(q); len(got) == 0 {
			t.Fatalf("expected v0.2 palette matches for %q", q)
		}
	}
}
