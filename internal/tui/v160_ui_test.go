package tui_test

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestV160PlannersScenariosHallOfFameAndMinimizeDock(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	archive, err := sim.OpenTimelineArchive(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = archive.Close() }()

	opts := sim.DefaultLaunchOptions()
	opts.Mode = sim.LaunchModeCustomBirth
	opts.CountryISO3 = "USA"
	opts.CityDefID = "modern:city:nyc"
	opts.QuickStartPreset = sim.QuickStartAge35
	eng, err := sim.NewPlayableModernEngine(9191, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	client := sim.NewInProcessClient(eng)

	// Seed one Hall of Fame entry so HOF list renders populated rows in EN and RU.
	rec := eng.BuildHallOfFameRecord("main", "scenario_won")
	rec.ScenarioID = "refugee_to_founder"
	rec.ScenarioMedal = sim.ScenarioMedalGold
	rec.IsIronman = true
	rec.VerifiedIronman = true
	if err := archive.UpsertHallOfFame(ctx, rec); err != nil {
		t.Fatalf("UpsertHallOfFame: %v", err)
	}

	m := tui.NewModelWithClient(client, tui.Options{
		Lang:          "en",
		Width:         120,
		Height:        36,
		TimelineStore: archive,
	})

	viewports := [][2]int{{120, 36}, {100, 30}, {80, 24}}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range viewports {
			_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})

			// 1. Visa Matrix: open, cycle filter & sort, minimize via Tab, reopen, close.
			m.OpenVisaMatrixModal()
			if m.ActiveModalID() != "visa_matrix" {
				t.Fatalf("expected visa_matrix modal active, got %q", m.ActiveModalID())
			}
			for _, k := range []string{"f", "s", "down", "up", "2", "3", "1"} {
				_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
			}
			out := m.View()
			for _, line := range strings.Split(out, "\n") {
				if w := ansi.StringWidth(line); w > vp[0] {
					t.Fatalf("visa_matrix overflow (%s %dx%d): line width %d > %d", lang, vp[0], vp[1], w, vp[0])
				}
			}
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
			if m.ActiveModalID() != "" || len(m.MinimizedModals) == 0 {
				t.Fatalf("expected visa_matrix minimized to dock")
			}
			m.ReopenMinimizedModal(0)
			if m.ActiveModalID() != "visa_matrix" {
				t.Fatalf("expected visa_matrix reopened, got %q", m.ActiveModalID())
			}
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

			// 2. City Compare: open, cycle slots, minimize, reopen, close.
			m.AddCityToComparison("modern:city:berlin")
			m.OpenCityCompareModal()
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("2")})
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
			out = m.View()
			for _, line := range strings.Split(out, "\n") {
				if w := ansi.StringWidth(line); w > vp[0] {
					t.Fatalf("city_compare overflow (%s %dx%d): line width %d > %d", lang, vp[0], vp[1], w, vp[0])
				}
			}
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
			m.ReopenMinimizedModal(0)
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

			// 3. Tax & FIRE Simulator: open, tweak SWR/return/strategy/pension/expat/spend, minimize, reopen, close.
			m.OpenTaxFIRESimModal()
			for _, k := range []string{"1", "2", "3", "4", "w", "p", "e", "+", "-"} {
				_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
			}
			out = m.View()
			for _, line := range strings.Split(out, "\n") {
				if w := ansi.StringWidth(line); w > vp[0] {
					t.Fatalf("tax_fire_sim overflow (%s %dx%d): line width %d > %d", lang, vp[0], vp[1], w, vp[0])
				}
			}
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
			m.ReopenMinimizedModal(0)
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

			// 4. Hall of Fame: open, filter & sort, render, close.
			m.OpenHallOfFameModal()
			for _, k := range []string{"f", "s", "down", "up"} {
				_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
			}
			out = m.View()
			for _, line := range strings.Split(out, "\n") {
				if w := ansi.StringWidth(line); w > vp[0] {
					t.Fatalf("hall_of_fame overflow (%s %dx%d): line width %d > %d", lang, vp[0], vp[1], w, vp[0])
				}
			}
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
	}

	// 5. Launch Screen 3-tab cycling (Random -> Custom -> Scenario) + Quick-Start + Ironman toggle + Spawn!
	mLaunch := tui.NewModelWithClient(sim.NewInProcessClient(eng), tui.Options{
		Lang:        "en",
		Width:       120,
		Height:      36,
		StartOnFork: true,
	})
	_, _ = mLaunch.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")}) // QuickStart
	_, _ = mLaunch.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("i")}) // Ironman ON
	_, _ = mLaunch.Update(tea.KeyMsg{Type: tea.KeyTab})                       // -> Custom
	_, _ = mLaunch.Update(tea.KeyMsg{Type: tea.KeyTab})                       // -> Scenario
	if mLaunch.LaunchMode != sim.LaunchModeScenario {
		t.Fatalf("expected LaunchModeScenario after 2 Tabs, got %q", mLaunch.LaunchMode)
	}
	if view := mLaunch.View(); !strings.Contains(view, "Scenarios") {
		t.Fatal("expected Scenarios heading in LaunchFork view")
	}
}
