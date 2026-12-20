package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestScrollablePaneAndHitTranslation(t *testing.T) {
	t.Parallel()

	th := NewTheme(false, true)
	lines := []string{
		"line 0",
		"line 1 [btnA]",
		"line 2",
		"line 3 [btnB]",
		"line 4",
		"line 5 [btnC]",
	}
	clicked := ""
	pane := ScrollablePane{
		ID:       "test_pane",
		Width:    24,
		Height:   3,
		Lines:    lines,
		Offset:   2,
		ShowRail: true,
		Hits: []PaneHit{
			{LineIdx: 1, X1: 0, X2: 12, Target: func(_ *Model) tea.Cmd { clicked = "A"; return nil }},
			{LineIdx: 3, X1: 0, X2: 12, Target: func(_ *Model) tea.Cmd { clicked = "B"; return nil }},
			{LineIdx: 5, X1: 0, X2: 12, Target: func(_ *Model) tea.Cmd { clicked = "C"; return nil }},
		},
	}

	rendered, relHits, maxOff, actOff := RenderScrollablePane(pane, th)
	if maxOff != 3 || actOff != 2 {
		t.Fatalf("expected maxOff=3 actOff=2, got max=%d act=%d", maxOff, actOff)
	}
	renderedLines := strings.Split(rendered, "\n")
	if len(renderedLines) != 3 {
		t.Fatalf("expected 3 visible lines, got %d", len(renderedLines))
	}
	for _, ln := range renderedLines {
		if ansi.StringWidth(ln) != 24 {
			t.Fatalf("expected exact padded+rail width 24, got %d (%q)", ansi.StringWidth(ln), ansi.Strip(ln))
		}
	}
	if len(relHits) != 1 || relHits[0].Y1 != 1 {
		t.Fatalf("expected only line 3 translated to relY=1, got %+v", relHits)
	}
	relHits[0].Action(nil)
	if clicked != "B" {
		t.Fatalf("expected hit B invoked, got %q", clicked)
	}
}

func TestPointerWheelDispatchTargetsHoveredPane(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewModernEngine(2026, kernel.CadenceQuarterly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.registerPaneRect("left_pane", 0, 5, 40, 20, 10)
	m.registerPaneRect("right_pane", 45, 5, 90, 20, 12)

	_, _ = m.handleMouse(tea.MouseMsg{X: 50, Y: 10, Button: tea.MouseButtonWheelDown})
	if m.paneOffset("right_pane") != 3 || m.paneOffset("left_pane") != 0 {
		t.Fatalf("expected right_pane scrolled to 3 and left_pane untouched (0), got right=%d left=%d", m.paneOffset("right_pane"), m.paneOffset("left_pane"))
	}
	_, _ = m.handleMouse(tea.MouseMsg{X: 10, Y: 10, Button: tea.MouseButtonWheelDown})
	if m.paneOffset("left_pane") != 3 {
		t.Fatalf("expected left_pane scrolled to 3, got %d", m.paneOffset("left_pane"))
	}
}

func TestModalMinimizeAndButtonsExactHitBoxes(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(2026, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     22,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 2_500_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := NewModel(eng, Options{Lang: "ru", ForceColorUnicode: true, Width: 80, Height: 24})

	// Open Education modal and verify top-right Minimize button hit-box uses exact lipgloss.Width(box).
	m.OpenEducationModal()
	frame := m.RenderFrame()
	plainLines := strings.Split(ansi.Strip(frame), "\n")
	minBtn := m.tr("ui.dock.minimize_btn")
	foundX, foundY := -1, -1
	for y, ln := range plainLines {
		if idx := strings.Index(ln, minBtn); idx >= 0 {
			foundX = ansi.StringWidth(ln[:idx])
			foundY = y
			break
		}
	}
	if foundX < 0 {
		t.Fatalf("could not locate minimize pill %q in Education modal frame:\n%s", minBtn, ansi.Strip(frame))
	}
	_, _ = m.handleMouse(tea.MouseMsg{X: foundX + 1, Y: foundY, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if m.HasModal("education") || len(m.MinimizedModals) != 1 {
		t.Fatalf("expected click on exact Minimize cell (%d,%d) to minimize Education modal; show=%v min=%d", foundX+1, foundY, m.HasModal("education"), len(m.MinimizedModals))
	}
	if !strings.Contains(m.MinimizedModals[0].TitleRU, "1/4") {
		t.Fatalf("expected minimized Education title Step 1/4, got %q", m.MinimizedModals[0].TitleRU)
	}

	// Verify lipgloss.Width vs boxW alignment in EndScreen buttons on Cyrillic UI.
	m.MinimizedModals = nil
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if actor := m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID); actor != nil {
		actor.Alive = false
	}
	m.OpenModal("end_screen")
	endFrame := m.RenderFrame()
	endLines := strings.Split(ansi.Strip(endFrame), "\n")
	dosBtn := "[E: " + m.tr("ui.end.dossier") + "]"
	dx, dy := -1, -1
	for _, cand := range []string{dosBtn, "[E: Досье]"} {
		for y, ln := range endLines {
			if idx := strings.Index(ln, cand); idx >= 0 {
				dosBtn = cand
				dx = ansi.StringWidth(ln[:idx]) + ansi.StringWidth(cand) - 2
				dy = y
				break
			}
		}
		if dx >= 0 {
			break
		}
	}
	if dx < 0 {
		t.Fatalf("could not find %q in EndScreen:\n%s", dosBtn, ansi.Strip(endFrame))
	}
	// Trigger click near the right edge of the Cyrillic [E: ...] button where len([]rune) would have drifted.
	_, _ = m.handleMouse(tea.MouseMsg{X: dx, Y: dy, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if !m.HasModal("life_review") {
		t.Fatalf("expected right-edge click on Cyrillic button %q at (%d,%d) to open LifeReview; lipgloss.Width=%d", dosBtn, dx, dy, lipgloss.Width(endFrame))
	}
}
