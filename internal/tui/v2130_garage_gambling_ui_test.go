package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV2130GarageAndCasinoTUIViewsAndHotkeys(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(213099, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            sim.LaunchModeCustomBirth,
		StartingAge:     28,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:new_york",
		StartingCashUSD: 60_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	rawDL, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	for i := 0; i < 6; i++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawDL}); err == nil {
			if len(eng.QueryCredentials("en", false).OwnedCredentials) > 0 {
				break
			}
		}
		for k := 0; k < 4; k++ {
			eng.State.PendingInterrupts = nil
			_, _ = eng.StepOneTick()
		}
	}
	rawCar, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "commuter_car"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawCar}); err != nil {
		t.Fatalf("buy commuter_car: %v", err)
	}
	rawCas, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		SectorID:    "consumer",
		Archetype:   sim.BizArchetypeCasino,
		SeedCapital: 20_000_000,
	})
	for i := 0; i < 6 && len(eng.QueryBusinesses("en")) == 0; i++ {
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawCas})
	}

	for _, lang := range []string{"en", "ru"} {
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m := NewModel(eng, Options{Lang: lang, ForceColorUnicode: true, Width: vp[0], Height: vp[1]})
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})

			// TabItems shows Garage summary, driving ages & handles t/g/k/w hotkeys cleanly.
			m.ActiveTab = TabItems
			frameItems := ansi.Strip(m.RenderFrame())
			for i, ln := range strings.Split(frameItems, "\n") {
				if ansi.StringWidth(ln) > vp[0] {
					t.Fatalf("[%s %dx%d] TabItems line %d exceeds width: %q", lang, vp[0], vp[1], i+1, ln)
				}
			}
			if strings.Contains(frameItems, "[missing:") {
				t.Fatalf("[%s %dx%d] TabItems leaked [missing:]", lang, vp[0], vp[1])
			}
			_, _ = m.handleItemsKey("t")
			_, _ = m.handleItemsKey("g")
			_, _ = m.handleItemsKey("e")
			_, _ = m.handleItemsKey("w")

			// TabBusiness renders casino compliance cleanly within viewport.
			m.ActiveTab = TabBusiness
			m.BizFocusLaunch = false
			frameBiz := ansi.Strip(m.RenderFrame())
			for i, ln := range strings.Split(frameBiz, "\n") {
				if ansi.StringWidth(ln) > vp[0] {
					t.Fatalf("[%s %dx%d] TabBusiness line %d exceeds width: %q", lang, vp[0], vp[1], i+1, ln)
				}
			}
			if strings.Contains(frameBiz, "[missing:") {
				t.Fatalf("[%s %dx%d] TabBusiness leaked [missing:]", lang, vp[0], vp[1])
			}
		}
	}
}
