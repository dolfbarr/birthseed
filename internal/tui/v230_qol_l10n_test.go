package tui_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestV230TUIDynamicLocaleDEAndVisaSearchAndTimelineManager(t *testing.T) {
	deDir := filepath.Join("..", "..", "examples", "packs", "locale-de-starter")
	opts := sim.DefaultLaunchOptions()
	opts.QuickStartPreset = sim.QuickStartAge25
	eng, err := sim.NewPlayableEngineFromPackConfig(sim.PackLoadConfig{
		PackDirs: []string{deDir},
	}, 23020, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableEngineFromPackConfig(de): %v", err)
	}

	dir := t.TempDir()
	ctx := context.Background()
	archive, err := sim.OpenTimelineArchive(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = archive.Close() }()

	if err := sim.PersistInitialTimeline(ctx, archive, eng, "saved-1", "Saved Life", 0, opts); err != nil {
		t.Fatalf("PersistInitialTimeline: %v", err)
	}

	m := tui.NewModel(eng, tui.Options{
		Lang:          "en",
		TimelineStore: archive,
		StartOnFork:   true,
	})
	m.Width = 120
	m.Height = 36

	// 1. Dynamic language cycling EN -> RU -> DE -> EN (or bundle order).
	seenDE := false
	for i := 0; i < 4; i++ {
		m.ToggleLang()
		if m.Lang == "de" {
			seenDE = true
			break
		}
	}
	if !seenDE {
		t.Fatalf("expected ToggleLang to cycle into 'de'")
	}

	// 2. Launch screen 3-tab navigation (1 / 2 / 3 / Tab / Shift+Tab) + saved life presence.
	if !m.HasSavedTimelines() {
		t.Fatalf("expected HasSavedTimelines() == true")
	}
	viewLaunch := m.RenderLaunchFork(120, 36)
	if !strings.Contains(viewLaunch, "[1]") || !strings.Contains(viewLaunch, "[2]") || !strings.Contains(viewLaunch, "[3]") {
		t.Fatalf("expected 3-tab Launch Screen markers [1] [2] [3]")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	if m.LaunchMode != sim.LaunchModeScenario {
		t.Fatalf("expected key '3' to switch LaunchMode to scenario, got %q", m.LaunchMode)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.LaunchMode != sim.LaunchModeCustomBirth {
		t.Fatalf("expected Shift+Tab from scenario to switch to custom_birth, got %q", m.LaunchMode)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.LaunchMode != sim.LaunchModeRandomBirth {
		t.Fatalf("expected Shift+Tab from custom_birth to switch to random_birth, got %q", m.LaunchMode)
	}

	// 3. Timeline Manager modal open, render, and resume saved timeline.
	m.OpenTimelineManagerModal()
	tmView := m.RenderTimelineManagerModal(120, 36)
	if !strings.Contains(tmView, "Saved Life") {
		t.Fatalf("expected 'Saved Life' in TimelineManagerModal render")
	}
	for i, e := range m.TimelineManagerEntries {
		if e.ID == "saved-1" {
			m.TimelineManagerCursor = i
			break
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ActiveTimelineID != "saved-1" {
		t.Fatalf("expected ActiveTimelineID == 'saved-1' after resume, got %q (status=%q)", m.ActiveTimelineID, m.StatusMsg)
	}

	// 4. Visa matrix '/' raw-rune interactive search mode.
	m.Lang = "en"
	m.OpenVisaMatrixModal()
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	if !m.VisaMatrixSearchActive {
		t.Fatalf("expected VisaMatrixSearchActive == true after '/'")
	}
	for _, r := range "JPN" {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if m.VisaMatrixSearch != "JPN" {
		t.Fatalf("expected VisaMatrixSearch == 'JPN', got %q", m.VisaMatrixSearch)
	}
	vmView := m.RenderVisaMatrixModal(120, 36)
	if !strings.Contains(vmView, "JPN") {
		t.Fatalf("expected JPN in filtered VisaMatrixModal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.VisaMatrixSearchActive {
		t.Fatalf("expected VisaMatrixSearchActive == false after Enter")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.VisaMatrixSearch != "" {
		t.Fatalf("expected Esc to clear VisaMatrixSearch")
	}
}
