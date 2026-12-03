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
		{"min_100x30", 100, 30},
		{"too_small_80x24", 80, 24},
	}

	for _, lang := range []string{"en", "ru"} {
		for _, ascii := range []bool{false, true} {
			eng, err := sim.NewModernEngine(2026, kernel.CadenceQuarterly)
			if err != nil {
				t.Fatalf("NewModernEngine: %v", err)
			}
			m := tui.NewModel(eng, tui.Options{Lang: lang, ASCII: ascii, ForceColorUnicode: !ascii, Width: 120, Height: 36, StartOnFork: true})
			_ = m.Init()

			// 1. Coming-of-Age Launch Fork across viewports.
			for _, vp := range viewports {
				m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
				frame := m.View()
				assertFrameGeometry(t, "launch/"+lang+"/"+vp.name, frame, vp.w, vp.h)
				if vp.w < 100 {
					plain := ansi.Strip(frame)
					if !strings.Contains(plain, "100x30") {
						t.Fatalf("expected 100x30 guard on %s, got:\n%s", vp.name, plain)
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

			// 2. Render all 4 tabs across wide (120x36) and min (100x30) viewports.
			for _, vp := range viewports[:2] {
				m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
				for tabIdx, tabKey := range []rune{'1', '2', '3', '4'} {
					m.Update(keyRune(tabKey))
					frame := m.View()
					assertFrameGeometry(t, "tab/"+lang+"/"+vp.name+"/"+string(tabKey), frame, vp.w, vp.h)
					if tabIdx == 1 && !ascii {
						// Verify Unicode sparkline block rune appears on Markets tab.
						plain := ansi.Strip(frame)
						if !strings.ContainsAny(plain, "▁▂▃▄▅▆▇█") {
							t.Fatalf("expected sparkline bars on Markets tab (%s):\n%s", lang, plain)
						}
					}
				}
			}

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
		Mode:                modern.LaunchModeCustomSandbox,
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

	// World tab: Cyrillic 'л' -> 'k' forks timeline, Tab switches branch, 'к' -> 'r' opens relocate preview.
	m.Update(keyRune('4'))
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
