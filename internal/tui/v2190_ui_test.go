package tui_test

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestV2190LaunchStudioDisabilityPickerAndViewportMatrix(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewModernEngine(219010, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}

	for _, lang := range []string{"en", "ru"} {
		m := tui.NewModel(eng, tui.Options{Lang: lang, DisplayCurrency: "local"})
		m.LaunchMode = sim.LaunchModeCustomBirth
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

		// Ctrl+J cycles Disability/Neurodivergence override preset in Custom Birth Studio.
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlJ})
		if m.LaunchDisability != "none" {
			t.Fatalf("expected first Ctrl+J cycle to select 'none', got %q", m.LaunchDisability)
		}
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlJ})
		if m.LaunchDisability != "autism" {
			t.Fatalf("expected second Ctrl+J cycle to select 'autism', got %q", m.LaunchDisability)
		}

		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v2190_studio_"+lang, frame, vp[0], vp[1])
		}
	}
}
