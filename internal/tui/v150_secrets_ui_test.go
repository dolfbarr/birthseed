package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV150SecretsModalLayoutTabsHotkeyMinimizeAndDrawer(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(15099, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            "custom_birth",
		CountryISO3:     "USA",
		StartingAge:     30,
		StartingCashUSD: 200_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := NewModel(eng, Options{Lang: "en", Seed: 15099})
	_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// Cyrillic 'я' -> 'z' hotkey opens SecretsModal on TabDesk.
	m.ActiveTab = TabDesk
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'я'}})
	if m.ActiveModalID() != "secrets" {
		t.Fatalf("expected Cyrillic 'я' (mapped to 'z') to open SecretsModal, got %q", m.ActiveModalID())
	}

	// Cycle Tabs 0, 1, 2 across 120x36, 100x30, 80x24 in EN and RU (incl. Sandbox toggle [O]).
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for tab := 0; tab < 3; tab++ {
				m.SecretsTab = tab
				out := m.RenderSecretsModal(vp[0], vp[1])
				if strings.Contains(out, "{{") || strings.Contains(out, "modern.") || strings.Contains(out, "[missing:") {
					t.Fatalf("raw key leak in SecretsModal tab=%d lang=%s %dx%d", tab, lang, vp[0], vp[1])
				}
			}
		}
	}

	// Exercise tab switching keys, cursor, sandbox toggle, sweep preview, minimize, reopen, and close.
	for _, k := range []string{"2", "3", "o", "o", "left", "right", "down", "up", "1"} {
		_, _ = m.handleSecretsModalKey(k)
	}
	_, _ = m.handleSecretsModalKey("tab")
	if m.ActiveModalID() == "secrets" || len(m.MinimizedModals) == 0 {
		t.Fatalf("expected SecretsModal minimized, top=%q min=%d", m.ActiveModalID(), len(m.MinimizedModals))
	}
	m.ReopenMinimizedModal(len(m.MinimizedModals) - 1)
	if m.ActiveModalID() != "secrets" {
		t.Fatalf("expected SecretsModal reopened from dock, got %q", m.ActiveModalID())
	}
	_, _ = m.handleSecretsModalKey("esc")
	if m.ActiveModalID() == "secrets" {
		t.Fatal("expected SecretsModal closed on esc")
	}

	// Verify [i] Drawer renders without leaks on TabDesk (InspectStats) & TabSocial (InspectPerson).
	m.ShowDrawer = true
	m.ActiveTab = TabDesk
	if v := m.View(); strings.Contains(v, "[missing:") {
		t.Fatal("missing locale key in InspectStats drawer")
	}
	m.ActiveTab = TabSocial
	if v := m.View(); strings.Contains(v, "[missing:") {
		t.Fatal("missing locale key in InspectPerson drawer")
	}
}
