package tui_test

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestV2160TUICustomBirthStudioHotkeysAndViewports(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewModernEngine(2160901, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	m := tui.NewModel(eng, tui.Options{Lang: "en", DisplayCurrency: "local"})
	m.LaunchMode = sim.LaunchModeCustomBirth

	m.Update(tea.KeyMsg{Type: tea.KeyCtrlF})
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlD})
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlA})
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	if m.LaunchFamilyStructure == "" || m.LaunchMultipleBirthMode == "" || m.LaunchBirthMonth == 0 || m.LaunchCustomGivenEN == "" {
		t.Fatalf("expected TUI studio hotkeys to populate overrides, got fam=%q mult=%q mo=%d given=%q",
			m.LaunchFamilyStructure, m.LaunchMultipleBirthMode, m.LaunchBirthMonth, m.LaunchCustomGivenEN)
	}

	m.Update(tea.KeyMsg{Type: tea.KeyCtrlW})
	if m.LaunchCustomGivenEN == "" || m.StatusMsg == "" {
		t.Fatalf("expected Ctrl+W wildcard roll to populate premise and rolled name, got given=%q status=%q",
			m.LaunchCustomGivenEN, m.StatusMsg)
	}

	for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v2160_studio_"+lang, frame, vp[0], vp[1])
		}
	}

	m.LaunchMultipleBirthMode = modern.MultipleModeMZTwin
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("launch_fork") {
		t.Fatal("expected Enter on Custom Birth Studio to spawn protagonist")
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !ok || pc.MultipleBirthGroupID == 0 || pc.Zygosity != modern.ZygosityMZ {
		t.Fatalf("expected MZ twin protagonist from TUI studio, got ok=%v group=%d zyg=%q", ok, pc.MultipleBirthGroupID, pc.Zygosity)
	}
}
