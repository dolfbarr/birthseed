package tui_test

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestV2230LifeDeskAndHousingSanctuaryViewportMatrixENRU(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(223099, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		CityDefID:   "modern:city:nyc",
		StartingAge: 30,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	alloc := [6]uint8{10, 10, 6, 5, 5, 4}
	pc.RoutineAlloc = &alloc
	pc.Rituals = []string{"evening_journaling", "dawn_5k_run"}
	pc.LifeVows = []modern.ActiveVow{{ID: modern.VowZeroDebt, StartedTick: 0, SustainedMonths: 14}}
	pc.Moodlets = []modern.Moodlet{{ID: "m1", Kind: modern.MoodletCreativeFlow, Valence: 1, StressNudge: -1.5, CreatedTick: 0, ExpiresTick: 10}}
	pc.Whims = []modern.ActiveWhim{{ID: "w1", Kind: modern.WhimKindWish, TemplateID: "read_classic_novel", CreatedTick: 0, ExpiresTick: 10}}
	propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "prop:tui_sanc", NameRef: kernel.NewTextRef("core.literal_text", map[string]kernel.ParamValue{"Text": kernel.StrParam("Cedar Home")}), Alive: true})
	_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: "usd", PurchasePrice: 30_000_000, CurrentValue: 30_000_000,
		IsPrimary: true, PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierSuburban,
		Condition: 100, Rooms: []modern.RoomUpgrade{{Kind: modern.RoomHomeLibrary, CostUSD: 1_200_000}}, DecorStyle: modern.DecorWarmRustic,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: propEnt.ID, Kind: kernel.RelOwns, Strength: 100})
	pc.Homestead = &modern.HomesteadState{Kind: modern.HomesteadPermaculture, PropertyID: propEnt.ID, SoilHealth: 85}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	viewports := [][2]int{{120, 36}, {100, 30}, {80, 24}}
	for _, lang := range []string{"en", "ru"} {
		for _, vp := range viewports {
			m := tui.NewModelWithClient(sim.NewInProcessClient(eng), tui.Options{Lang: lang})
			m.Width = vp[0]
			m.Height = vp[1]
			m.ActiveTab = tui.TabDesk
			deskOut := m.View()
			lines := strings.Split(deskOut, "\n")
			if len(lines) > vp[1] {
				t.Fatalf("[%s %dx%d] Life Desk height %d exceeds viewport %d", lang, vp[0], vp[1], len(lines), vp[1])
			}
			for i, ln := range lines {
				if w := ansi.StringWidth(ln); w > vp[0] {
					t.Fatalf("[%s %dx%d] Life Desk line %d width %d > %d", lang, vp[0], vp[1], i, w, vp[0])
				}
			}

			m.OpenHousingModal()
			hsOut := m.View()
			hsLines := strings.Split(hsOut, "\n")
			if len(hsLines) > vp[1] {
				t.Fatalf("[%s %dx%d] HousingModal height %d exceeds viewport %d", lang, vp[0], vp[1], len(hsLines), vp[1])
			}
			for i, ln := range hsLines {
				if w := ansi.StringWidth(ln); w > vp[0] {
					t.Fatalf("[%s %dx%d] HousingModal line %d width %d > %d", lang, vp[0], vp[1], i, w, vp[0])
				}
			}
			m.CloseModal("housing")
		}
	}
}
