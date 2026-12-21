package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV240LaunchPackManagerModalAndCommandTitles(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(240301, kernel.CadenceMonthly, sim.LaunchOptions{})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := NewModel(eng, Options{Seed: 240301, StartOnFork: true, Width: 120, Height: 36})

	// Press 'p' on Launch Screen to open Pack Manager modal.
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	m = updated.(*Model)
	if !m.HasModal("pack_manager") {
		t.Fatal("expected pack_manager modal open after 'p' on Launch Screen")
	}

	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		frame := ansi.Strip(m.View())
		if strings.Contains(frame, "[missing:") || strings.Contains(frame, "{{") {
			t.Fatalf("PackManagerModal(%s) has unresolved markers:\n%s", lang, frame)
		}
		if !strings.Contains(frame, "modern-2026") {
			t.Fatalf("PackManagerModal(%s) expected modern-2026 listed:\n%s", lang, frame)
		}
	}

	// Test keyboard navigation, validation ('v'), and ESC close.
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(*Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	m = updated.(*Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(*Model)
	if m.HasModal("pack_manager") {
		t.Fatal("expected pack_manager modal closed after ESC")
	}

	// Verify humanCommandTitle EN/RU parity for all 4 v2.4.0 commands.
	for _, cmd := range []string{
		sim.CmdLaunchProxyFight, sim.CmdTakePrivateLBO,
		sim.CmdSetChildhoodActivity, sim.CmdSetRetirementPursuit,
	} {
		enT := humanCommandTitle(cmd, false)
		ruT := humanCommandTitle(cmd, true)
		if enT == "" || enT == cmd || ruT == "" || ruT == cmd || enT == ruT {
			t.Fatalf("humanCommandTitle(%s) parity failed: en=%q ru=%q", cmd, enT, ruT)
		}
	}
}
