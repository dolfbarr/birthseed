package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV0210TUICityHazardsDisastersClimateTPSAndStorylets(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21077, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "PHL",
		CityDefID:         "modern:city:manila",
		StartingAge:       29,
		StartingCashUSD:   8_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ClimateTPSUntilTick = ws.Clock.Tick + 11
	pc.ClimateTPSOriginISO3 = "PHL"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	cEnt := ws.Entities.Get(pc.ResidenceCityID)
	ci, _, _ := kernel.GetComponent[modern.CityComponent](cEnt, eng.Components, modern.CompCity)
	ci.SeismicAnnualProb = 0.0394
	ci.CycloneAnnualProb = 0.180
	ci.FloodAnnualProb = 0.155
	ci.DroughtHeatAnnualProb = 0.060
	ci.CoastalTsunamiRisk = true
	ci.BuildingCodeResilience = 0.48
	ci.ActiveDisasterKind = modern.HazardSeismic
	ci.ActiveDisasterUntilTick = ws.Clock.Tick + 4
	_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCity, ci)

	for _, lang := range []string{"en", "ru"} {
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m := NewModel(eng, Options{Lang: lang, ForceColorUnicode: true, Width: vp[0], Height: vp[1]})
			_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})

			// 1. TabDesk renders HUD hazard/TPS pills & non-compact left column or 80x24 compact 2-line strip without overflow.
			m.ActiveTab = TabDesk
			m.ShowDrawer = false
			deskPlain := ansi.Strip(m.View())
			checkFrameBounds(t, lang, "Desk", deskPlain, vp)
			if vp[0] >= 100 && lang == "en" && (!strings.Contains(deskPlain, "Earthquake") || !strings.Contains(deskPlain, "Climate TPS")) {
				t.Fatalf("[%s %dx%d] expected Earthquake & Climate TPS on wide Desk:\n%s", lang, vp[0], vp[1], deskPlain)
			}

			// 2. TabWorld World Cities + City Inspector Drawer shows Schema v3 hazard profile.
			m.ActiveTab = TabWorld
			m.WorldSubTab = 1
			m.ShowDrawer = true
			worldPlain := ansi.Strip(m.View())
			checkFrameBounds(t, lang, "World+Drawer", worldPlain, vp)
			wantHazHdr := map[string]string{"en": "Building Code", "ru": "Сейсмостойкость"}[lang]
			if !strings.Contains(worldPlain, wantHazHdr) {
				t.Fatalf("[%s %dx%d] expected %q in World+Drawer city hazard panel:\n%s", lang, vp[0], vp[1], wantHazHdr, worldPlain)
			}
			m.ShowDrawer = false

			// 3. Mobility modal surfaces Climate TPS active banner cleanly.
			m.OpenMobilityModal("SGP")
			mobPlain := ansi.Strip(m.View())
			checkFrameBounds(t, lang, "MobilityModal+TPS", mobPlain, vp)
			wantTPS := map[string]string{"en": "Climate TPS Active", "ru": "Климат-защита активна"}[lang]
			if !strings.Contains(mobPlain, wantTPS) {
				t.Fatalf("[%s %dx%d] expected %q in MobilityModal:\n%s", lang, vp[0], vp[1], wantTPS, mobPlain)
			}
			m.CloseModal("mobility")

			// 4. Tsunami evac interrupt & v0.21.0 regional QBN storylet modal render cleanly.
			ws.PendingInterrupts = []kernel.PendingInterrupt{{
				ID:         "intr_tsunami_ui",
				StoryletID: modern.StoryletDisasterTsunamiEvac,
				Title:      kernel.NewTextRef("modern.story.disaster_tsunami_evac.title", nil),
				Body: kernel.NewTextRef("modern.story.disaster_tsunami_evac.body", map[string]kernel.ParamValue{
					"City": kernel.EntityParam(pc.ResidenceCityID),
				}),
				Choices: []kernel.InterruptChoice{
					{ID: "shelter_rebuild", Label: kernel.NewTextRef("modern.story.disaster.choice_foot_evac", nil)},
					{ID: "evacuate", Label: kernel.NewTextRef("modern.story.disaster.choice_evacuate_highground", nil)},
					{ID: "mutual_aid", Label: kernel.NewTextRef("modern.story.disaster.choice_aid_neighbors", nil)},
				},
			}}
			m.OpenModal("interrupt")
			intrPlain := ansi.Strip(m.View())
			checkFrameBounds(t, lang, "TsunamiInterrupt", intrPlain, vp)
			m.CloseModal("interrupt")
			ws.PendingInterrupts = nil
		}
	}
}

func checkFrameBounds(t *testing.T, lang, label, plain string, vp [2]int) {
	t.Helper()
	lines := strings.Split(plain, "\n")
	if len(lines) > vp[1] {
		t.Fatalf("[%s %dx%d] %s height overflow: %d > %d", lang, vp[0], vp[1], label, len(lines), vp[1])
	}
	for i, ln := range lines {
		if w := ansi.StringWidth(ln); w > vp[0] {
			t.Fatalf("[%s %dx%d] %s line %d width overflow: %d > %d (%q)", lang, vp[0], vp[1], label, i+1, w, vp[0], ln)
		}
	}
	if strings.Contains(plain, "[missing:") || strings.Contains(plain, "{{") || tuiKeyPrefixLeakRe.MatchString(plain) {
		t.Fatalf("[%s %dx%d] %s contains raw/missing locale key:\n%s", lang, vp[0], vp[1], label, plain)
	}
}
