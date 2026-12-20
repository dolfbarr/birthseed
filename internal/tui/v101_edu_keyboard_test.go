package tui_test

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestEducationModalStep0KeyboardNavigatesPhDInVisualTreeOrder(t *testing.T) {
	t.Parallel()

	type countryCase struct {
		iso3   string
		cityID string
		lang   string
	}
	cases := []countryCase{
		{iso3: "USA", cityID: "modern:city:nyc", lang: "en"},
		{iso3: "RUS", cityID: "modern:city:moscow", lang: "ru"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.iso3, func(t *testing.T) {
			t.Parallel()

			eng, err := sim.NewPlayableModernEngine(8891, kernel.CadenceMonthly, sim.LaunchOptions{
				Mode:              modern.LaunchModeCustomBirth,
				StartingAge:       24,
				CountryISO3:       tc.iso3,
				CityDefID:         tc.cityID,
				StartingCashUSD:   15_000_000,
				StartingEducation: 78,
			})
			if err != nil {
				t.Fatalf("NewPlayableModernEngine(%s): %v", tc.iso3, err)
			}

			ws := eng.State
			actor := ws.Entities.Get(ws.ActiveActorID)
			pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			pc.Degrees = []string{modern.DegreeBachelors, modern.DegreeMasters}
			pc.EarnedDegrees = []modern.EarnedDegree{
				{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: tc.iso3},
				{Tier: modern.DegreeMasters, MajorID: "cs_ict", CountryISO3: tc.iso3},
			}
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

			m := tui.NewModel(eng, tui.Options{Lang: tc.lang, ForceColorUnicode: true, Width: 120, Height: 36})
			m.CloseModal("launch_fork")
			m.OpenEducationModal()

			cat := eng.QueryEducationCatalog(tc.lang)
			if m.EduStep != 0 || m.EduTierCursor != 1 || cat.Degrees[m.EduTierCursor].Tier != modern.DegreeBachelors {
				t.Fatalf("expected OpenEducationModal start on %s (idx 1), got step=%d cursor=%d", modern.DegreeBachelors, m.EduStep, m.EduTierCursor)
			}

			wantDown := []struct {
				idx  int
				tier string
			}{
				{idx: 2, tier: modern.DegreeMasters},
				{idx: 5, tier: modern.DegreePhD},
				{idx: 3, tier: modern.DegreeMBA},
				{idx: 4, tier: modern.DegreeProfessional},
				{idx: 4, tier: modern.DegreeProfessional},
			}
			for step, want := range wantDown {
				_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
				if m.EduTierCursor != want.idx || cat.Degrees[m.EduTierCursor].Tier != want.tier {
					t.Fatalf("%s Down step %d: cursor=%d (%s), want %d (%s)",
						tc.iso3, step+1, m.EduTierCursor, cat.Degrees[m.EduTierCursor].Tier, want.idx, want.tier)
				}
			}

			wantUp := []struct {
				idx  int
				tier string
			}{
				{idx: 3, tier: modern.DegreeMBA},
				{idx: 5, tier: modern.DegreePhD},
				{idx: 2, tier: modern.DegreeMasters},
				{idx: 1, tier: modern.DegreeBachelors},
				{idx: 0, tier: modern.DegreeVocational},
				{idx: 0, tier: modern.DegreeVocational},
			}
			for step, want := range wantUp {
				_, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
				if m.EduTierCursor != want.idx || cat.Degrees[m.EduTierCursor].Tier != want.tier {
					t.Fatalf("%s Up step %d: cursor=%d (%s), want %d (%s)",
						tc.iso3, step+1, m.EduTierCursor, cat.Degrees[m.EduTierCursor].Tier, want.idx, want.tier)
				}
			}

			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnd})
			if m.EduTierCursor != 4 || cat.Degrees[m.EduTierCursor].Tier != modern.DegreeProfessional {
				t.Fatalf("%s End: cursor=%d (%s), want 4 (%s)",
					tc.iso3, m.EduTierCursor, cat.Degrees[m.EduTierCursor].Tier, modern.DegreeProfessional)
			}
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyHome})
			if m.EduTierCursor != 0 || cat.Degrees[m.EduTierCursor].Tier != modern.DegreeVocational {
				t.Fatalf("%s Home: cursor=%d (%s), want 0 (%s)",
					tc.iso3, m.EduTierCursor, cat.Degrees[m.EduTierCursor].Tier, modern.DegreeVocational)
			}

			// Navigate from Vocational (0) purely with Down x 3 -> Bachelors -> Masters -> PhD (5), inspect rendered View across EN/RU and 120x36 / 80x24, then press Enter.
			for i := 0; i < 3; i++ {
				_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
			}
			if m.EduTierCursor != 5 || cat.Degrees[m.EduTierCursor].Tier != modern.DegreePhD {
				t.Fatalf("%s Down x3 from Home: cursor=%d, want 5 (%s)", tc.iso3, m.EduTierCursor, modern.DegreePhD)
			}

			for _, lang := range []string{"en", "ru"} {
				m.Lang = lang
				catLang := eng.QueryEducationCatalog(lang)
				wantPhDName := catLang.Degrees[5].FullName
				for _, vp := range [][2]int{{120, 36}, {80, 24}} {
					_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
					frame := m.View()
					assertFrameGeometry(t, fmt.Sprintf("v101_edu_phd_%s_%s", tc.iso3, lang), frame, vp[0], vp[1])
					plain := ansi.Strip(frame)
					wantMarker := "> " + wantPhDName
					if !strings.Contains(plain, wantMarker) {
						t.Fatalf("expected active PhD row %q rendered in %s %dx%d viewport:\n%s", wantMarker, lang, vp[0], vp[1], plain)
					}
				}
			}

			m.Lang = tc.lang
			_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
			m.StatusMsg = ""
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if m.EduStep != 1 || m.EduTierCursor != 5 {
				t.Fatalf("%s Enter on PhD failed: step=%d cursor=%d status=%q", tc.iso3, m.EduStep, m.EduTierCursor, m.StatusMsg)
			}

			// Reopen on Step 0 and verify mouse wheel follows visual tree order and respects Study Abroad target country.
			m.OpenEducationModal()
			_, _ = m.Update(tea.MouseMsg{X: 60, Y: 16, Button: tea.MouseButtonWheelDown})
			if m.EduTierCursor != 2 {
				t.Fatalf("%s wheel down #1 cursor=%d, want 2 (masters)", tc.iso3, m.EduTierCursor)
			}
			_, _ = m.Update(tea.MouseMsg{X: 60, Y: 16, Button: tea.MouseButtonWheelDown})
			if m.EduTierCursor != 5 {
				t.Fatalf("%s wheel down #2 cursor=%d, want 5 (phd)", tc.iso3, m.EduTierCursor)
			}
			_, _ = m.Update(tea.MouseMsg{X: 60, Y: 16, Button: tea.MouseButtonWheelUp})
			if m.EduTierCursor != 2 {
				t.Fatalf("%s wheel up cursor=%d, want 2 (masters)", tc.iso3, m.EduTierCursor)
			}

			if tc.iso3 == "USA" {
				// Switch Study Abroad target to DEU and confirm wheel navigation honors EduTargetISO on Step 0 and Step 2.
				m.EduTargetISO = "DEU"
				catDE := eng.QueryEducationCatalogForCountry("en", "DEU")
				if len(catDE.Degrees) < 6 {
					t.Fatalf("expected DEU catalog degrees >= 6, got %d", len(catDE.Degrees))
				}
				m.EduTierCursor = 1
				_, _ = m.Update(tea.MouseMsg{X: 60, Y: 16, Button: tea.MouseButtonWheelDown})
				_, _ = m.Update(tea.MouseMsg{X: 60, Y: 16, Button: tea.MouseButtonWheelDown})
				if m.EduTierCursor != 5 {
					t.Fatalf("Study Abroad DEU wheel down x2 cursor=%d, want 5 (phd)", m.EduTierCursor)
				}
			}
		})
	}
}
