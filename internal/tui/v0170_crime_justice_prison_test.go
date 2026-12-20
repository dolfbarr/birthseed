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

func TestV0170CrimeModalDualOddsPreviewHUDAndLayouts(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17301, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         29,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     25_000_000,
		StartingEducation:   80,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.IllicitHeat = 48
	pc.DirtyProceedsUSD = 4_500_000
	pc.UnderworldRep = 22
	pc.OffshoreBalanceUSD = 6_000_000
	pc.CriminalRecord = []modern.ConvictionRecord{
		{ID: "c_misd", OffenseID: modern.OffensePettyTheft, Class: modern.OffenseClassMisdemeanor, CountryISO3: "USA", SentenceMonths: 6, CompletedTick: 1},
	}
	pc.PendingCase = &modern.LegalCase{
		OffenseID: modern.OffenseBurglary, Class: modern.OffenseClassFelProperty, BailUSD: 800_000,
	}
	ws.Clock.Tick = 50
	pc.Autopilot = modern.AutopilotState{Enabled: true, Preset: modern.AutopilotPresetUnderworld}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	checkBounds := func(lang, tag string, m *tui.Model, w, h int) string {
		t.Helper()
		m.Lang = lang
		m.Update(tea.WindowSizeMsg{Width: w, Height: h})
		frame := m.RenderFrame()
		if strings.Contains(frame, "[missing:") {
			t.Fatalf("%s [%s %dx%d] contains missing locale placeholder:\n%s", tag, lang, w, h, frame)
		}
		for i, ln := range strings.Split(frame, "\n") {
			if gw := ansi.StringWidth(ln); gw > w {
				t.Fatalf("%s [%s %dx%d] line %d width %d > %d: %q", tag, lang, w, h, i, gw, w, ln)
			}
		}
		return frame
	}

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	// 1. Desk [K] hotkey opens CrimeModal + HUD underworld pill renders cleanly.
	fDeskEN := checkBounds("en", "desk", m, 120, 36)
	if !strings.Contains(fDeskEN, "Auto:Und") || !strings.Contains(fDeskEN, "Heat") {
		t.Fatalf("expected underworld/heat HUD pills in desk frame")
	}
	_ = checkBounds("ru", "desk", m, 120, 36)
	m.Lang = "en"
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	if !m.HasModal("crime") {
		t.Fatal("expected 'k' hotkey on Life Desk to open CrimeModal")
	}

	// 2. CrimeModal navigation, minimize/reopen, and bounds across 120x36 & 80x24 in EN/RU.
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	for _, dims := range [][2]int{{120, 36}, {80, 24}} {
		fEN := checkBounds("en", "crime_modal", m, dims[0], dims[1])
		fRU := checkBounds("ru", "crime_modal", m, dims[0], dims[1])
		if !strings.Contains(fEN, "Underworld") || !strings.Contains(fRU, "Теневые") {
			t.Fatalf("expected localized CrimeModal headers at %dx%d", dims[0], dims[1])
		}
		if strings.Contains(fEN, "T1 T1:") || strings.Contains(fRU, "T1 Ур. 1:") {
			t.Fatalf("duplicated tier prefix in CrimeModal at %dx%d", dims[0], dims[1])
		}
	}

	// Minimize & reopen restores CrimeModal.
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("crime") || len(m.MinimizedModals) == 0 {
		t.Fatal("expected Tab to minimize CrimeModal")
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("crime") {
		t.Fatal("expected ReopenMinimizedModal to restore CrimeModal")
	}

	// 3. Enter opens Action Preview with dual RiskOdds meter rendered!
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ActivePreview == nil || m.ActivePreview.RiskOdds == nil {
		t.Fatalf("expected Enter in CrimeModal to open Preview with RiskOdds: %+v", m.ActivePreview)
	}
	pEN := checkBounds("en", "dual_odds_preview", m, 120, 36)
	pRU := checkBounds("ru", "dual_odds_preview", m, 120, 36)
	if !strings.Contains(pEN, "Detection") || !strings.Contains(pRU, "Риск поимки") {
		t.Fatalf("expected dual RiskOdds meter in EN/RU preview frames")
	}
	if strings.Contains(pRU, "Arrested") || !strings.Contains(pRU, "Задержан") {
		t.Fatalf("expected localized RU failure delta Задержан instead of Arrested:\n%s", pRU)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 4. Test 'r', 'l', 'e' shortcuts & Prison mode routines ('1'..'4').
	for _, key := range []rune{'r', 'l', 'e'} {
		m.OpenCrimeModal()
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{key}})
		if m.ActivePreview != nil {
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
	}

	// Custody Prison mode & LegalStatus pills (Incarcerated, Arrested, Parole, Fugitive).
	for _, st := range []string{modern.LegalStatusArrested, modern.LegalStatusFugitive, modern.LegalStatusParole, modern.LegalStatusIncarcerated} {
		pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.LegalStatus = st
		pc.ParoleMonthsRemaining = 6
		if st == modern.LegalStatusIncarcerated {
			pc.IncarceratedUntilTick = ws.Clock.Tick + 18
			pc.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineYardPT, ServedMonths: 6, GoodBehavior: 72, StudyMonths: 5}
		} else {
			pc.PrisonState = nil
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		_ = checkBounds("en", "status_"+st, m, 120, 36)
		_ = checkBounds("ru", "status_"+st, m, 80, 24)
	}

	m.OpenCrimeModal()
	fPrisEN := checkBounds("en", "prison_modal", m, 120, 36)
	fPrisRU := checkBounds("ru", "prison_modal", m, 120, 36)
	if !strings.Contains(fPrisEN, "Custodial") || !strings.Contains(fPrisRU, "Исправительное") {
		t.Fatal("expected PrisonRoutine title inside CrimeModal when incarcerated")
	}
	for _, rk := range []rune{'1', '2', '3', '4'} {
		m.OpenCrimeModal()
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{rk}})
		if m.ActivePreview != nil {
			m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		}
	}
}
