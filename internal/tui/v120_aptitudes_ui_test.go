package tui_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestV120AptitudesDrawerAndUniCrossroadsBridgeUI(t *testing.T) {
	t.Parallel()

	// 1. Play mode drawer shows qualitative Inclinations / Склонности (no raw ANA/VRB numbers)
	//    and resolving uni_crossroads_youth choice 0 ("open_uni_modal") opens EducationModal directly!
	eng, err := sim.NewPlayableModernEngine(1220, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       18,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   4_000_000,
		StartingEducation: 70,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Mode = modern.LaunchModeRandomBirth // Play mode to test Fog-of-Discovery display
	pc.LatentAptitudes = modern.LatentAptitudes{Analytical: 18, Verbal: 16, Aesthetic: 10, Kinesthetic: 10, Empathic: 10, Strategic: 10, Practical: 10}
	pc.AptitudeDiscovery = map[string]string{modern.AptAxisAnalytical: modern.AptDiscObserved}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.OpenModal("info")

	viewports := []struct{ w, h int }{{120, 36}, {100, 30}, {80, 24}}
	for _, vp := range viewports {
		m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			frame := m.RenderFrame()
			assertFrameGeometry(t, "v120_drawer_play_"+lang, frame, vp.w, vp.h)
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "ANA 18") {
				t.Fatalf("Play mode drawer leaked raw sandbox numbers (%s)", lang)
			}
		}
	}
	m.CloseModal("info")

	// 2. Enqueue StoryletUniCrossroadsYouth and press Enter on choice 0 ("open_uni_modal") -> EducationModal opens!
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "intr_uni_ui_test",
		StoryletID: modern.StoryletUniCrossroadsYouth,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhaseEvents),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.uni_crossroads_youth.title", nil),
		Body:       kernel.NewTextRef("modern.story.uni_crossroads_youth.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "open_uni_modal", Label: kernel.NewTextRef("modern.story.uni_crossroads.choice_apply", nil)},
			{ID: "enter_workforce", Label: kernel.NewTextRef("modern.story.uni_crossroads.choice_work", nil)},
		},
	})
	m.OpenModal("interrupt")
	m.InterruptCursor = 0
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.HasModal("education") {
		t.Fatalf("expected uni_crossroads_youth open_uni_modal to bridge straight into [U] EducationModal (active=%q)", m.ActiveModalID())
	}
}
