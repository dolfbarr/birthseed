package tui_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestV2170TUIEducationResearchAndMilitaryRendering(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21709, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingAge:       24,
		StartingCashUSD:   5_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("engine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.SecondaryTrackID = modern.SecTrackDACHGymnasium
	pc.MagnetSchool = modern.MagnetGiftedScience
	pc.NationalExamID = "national_exam"
	pc.NationalExamScore = 91
	pc.PublicationsCount = 3
	pc.HIndex = 2
	pc.MilitaryServiceMonths = 240
	pc.Military = &modern.MilitaryCareerState{
		OfficerGrade:  4,
		PensionVested: true,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	for _, lang := range []string{"en", "ru"} {
		m := tui.NewModel(eng, tui.Options{Lang: lang, DisplayCurrency: "local"})
		m.ActiveTab = tui.TabCareer
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v2170_career_"+lang, frame, vp[0], vp[1])
			if vp[0] == 120 && !strings.Contains(frame, "h=2") {
				t.Fatalf("expected h=2 research indicator in %s Career view", lang)
			}
			wantMil := "240m"
			if lang == "ru" {
				wantMil = "240м"
			}
			if vp[0] == 120 && !strings.Contains(frame, wantMil) {
				t.Fatalf("expected %s military service indicator in %s Career view", wantMil, lang)
			}
		}
	}
}
