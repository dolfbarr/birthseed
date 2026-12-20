package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV140FamilyOfficeRemittanceAndWorldGeopoliticsUI(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(1401, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        "custom_birth",
		CityDefID:   "modern:city:nyc",
		StartingAge: 25,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := NewModel(eng, Options{Lang: "en", Seed: 1401})
	m.Width = 120
	m.Height = 36

	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang

		// Family Office modal open, scroll, action keys, minimize, reopen, close.
		m.OpenFamilyOfficeModal()
		viewFO := m.RenderFamilyOfficeModal(120, 36)
		if strings.Contains(viewFO, "[missing:") || strings.TrimSpace(viewFO) == "" {
			t.Fatalf("FamilyOfficeModal (%s) invalid render", lang)
		}
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m.Update(tea.KeyMsg{Type: tea.KeyUp})
		m.Update(tea.KeyMsg{Type: tea.KeyTab})
		if len(m.MinimizedModals) == 0 {
			t.Fatalf("expected FamilyOfficeModal minimized on Tab (%s)", lang)
		}
		m.ReopenMinimizedModal(len(m.MinimizedModals) - 1)
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})

		// Remittance modal open, navigate, action keys, minimize, reopen, close.
		m.OpenRemittanceModal()
		viewRem := m.RenderRemittanceModal(120, 36)
		if strings.Contains(viewRem, "[missing:") || strings.TrimSpace(viewRem) == "" {
			t.Fatalf("RemittanceModal (%s) invalid render", lang)
		}
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m.Update(tea.KeyMsg{Type: tea.KeyUp})
		m.Update(tea.KeyMsg{Type: tea.KeyTab})
		m.ReopenMinimizedModal(len(m.MinimizedModals) - 1)
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})

		// World tab renders Debt/GDP, Rating, and Geopolitics summary cleanly.
		m.ActiveTab = TabWorld
		viewW := m.View()
		if strings.Contains(viewW, "[missing:") {
			t.Fatalf("TabWorld (%s) missing locale key", lang)
		}
	}
}
