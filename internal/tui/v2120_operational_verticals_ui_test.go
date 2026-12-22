package tui

import (
	"encoding/json"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV2120OperationalVerticalsTUIViewsAndHotkeys(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(212055, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       26,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   40_000_000,
		StartingEducation: 84,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.State.PendingInterrupts = nil

	// Seed hospitality business, prototype, and active combat sports profile.
	for attempt := 0; attempt < 10 && len(eng.QueryBusinesses("en")) == 0; attempt++ {
		raw, _ := json.Marshal(sim.StartBusinessPayload{
			SectorID:    "consumer",
			SeedCapital: 5_000_000,
			Archetype:   sim.BizArchetypeHospitalityVenue,
		})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: raw})
	}
	rawProto, _ := json.Marshal(sim.StartPrototypePayload{Domain: sim.ProtoDomainSoftware, BudgetUSD: 300_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartPrototype, Payload: rawProto}); err != nil {
		t.Fatalf("start_prototype: %v", err)
	}
	rawBout, _ := json.Marshal(sim.ScheduleBoutOrSeasonPayload{DisciplineID: sim.SportDisciplineCombatMMA})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdScheduleBoutOrSeason, Payload: rawBout}); err != nil {
		t.Fatalf("schedule_bout_or_season: %v", err)
	}

	for _, lang := range []string{"en", "ru"} {
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m := NewModel(eng, Options{Lang: lang, ForceColorUnicode: true, Width: vp[0], Height: vp[1]})
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})

			// Career tab renders Inventor's Lab & Sports contextual summaries cleanly within viewport.
			m.ActiveTab = TabCareer
			frameCar := ansi.Strip(m.RenderFrame())
			for i, ln := range strings.Split(frameCar, "\n") {
				if ansi.StringWidth(ln) > vp[0] {
					t.Fatalf("[%s %dx%d] Career line %d exceeds width: %q", lang, vp[0], vp[1], i+1, ln)
				}
			}
			if strings.Contains(frameCar, "[missing:") {
				t.Fatalf("[%s %dx%d] Career tab leaked [missing:]", lang, vp[0], vp[1])
			}

			// Business tab renders hospitality ops & venue expansion buttons and handles 'h' and 'v' hotkeys.
			m.ActiveTab = TabBusiness
			m.BizFocusLaunch = false
			frameBiz := ansi.Strip(m.RenderFrame())
			for i, ln := range strings.Split(frameBiz, "\n") {
				if ansi.StringWidth(ln) > vp[0] {
					t.Fatalf("[%s %dx%d] Business line %d exceeds width: %q", lang, vp[0], vp[1], i+1, ln)
				}
			}
			if strings.Contains(frameBiz, "[missing:") {
				t.Fatalf("[%s %dx%d] Business tab leaked [missing:]", lang, vp[0], vp[1])
			}
			_, _ = m.handleBusinessKey("h")
			_, _ = m.handleBusinessKey("v")
		}
	}
}
