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

func TestV110RegulatedProfessionsEducationAndDeskUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1110, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       25,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   6_000_000,
		StartingEducation: 82,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "natural_sciences", CountryISO3: "DEU"}}
	pc.Degrees = []string{modern.DegreeBachelors}
	pc.ClinicalTraining = &modern.ClinicalTrainingProgress{
		Track: "surgery", CountryISO3: "DEU", CompletedMonths: 24, RequiredMonths: 60,
	}
	pc.SuspendedCredUntil = map[string]kernel.Tick{"licensed_md": ws.Clock.Tick + 6}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	var healthFirmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm)
		if okF && fc.SectorID == "healthcare" {
			healthFirmID = fid
			break
		}
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: healthFirmID, EmployerCountryID: pc.ResidenceCountryID, EmployerCityID: pc.ResidenceCityID,
		CareerDefID: "surgical_resident", SectorID: "healthcare", TrackID: "medicine", Rung: 2,
		MonthlySalary: 450_000, Currency: "eur", BandwidthCost: 58, Performance: 80,
	})

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabCareer

	viewports := []struct{ w, h int }{{120, 36}, {100, 30}, {80, 24}}
	for _, vp := range viewports {
		m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			// 1. Character tab displays Residency gauge and Suspended license banner cleanly.
			frame := m.RenderFrame()
			assertFrameGeometry(t, "v110_char_"+lang, frame, vp.w, vp.h)
			plain := ansi.Strip(frame)
			if vp.h >= 30 && !strings.Contains(plain, "24/60") {
				t.Fatalf("expected 24/60 residency progress in Character tab (%s %dx%d):\n%s", lang, vp.w, vp.h, plain)
			}

			// 2. Education Modal Step 1 displays GEM 48m badge and Professional disambiguation subtitle cleanly.
			m.OpenEducationModal()
			eduFrame := m.RenderFrame()
			assertFrameGeometry(t, "v110_edu_step1_"+lang, eduFrame, vp.w, vp.h)
			eduPlain := ansi.Strip(eduFrame)
			wantGEM := "[GEM 48m]"
			if lang == "ru" {
				wantGEM = "[Ускор. 48м]"
			}
			if !strings.Contains(eduPlain, wantGEM) {
				t.Fatalf("expected %q in EducationModal Step 1 (%s %dx%d):\n%s", wantGEM, lang, vp.w, vp.h, eduPlain)
			}
			m.CloseModal("education")
		}
	}
}
