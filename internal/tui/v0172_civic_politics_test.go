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

func TestV0172CivicModalWorldHUDDeskEndScreenAndLayoutBounds(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17290, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         38,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     35_000_000,
		StartingEducation:   90,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:reputation"] = 84

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{
		Tier:        modern.DegreeMasters,
		MajorID:     "public_policy_diplomacy",
		CountryISO3: "USA",
	})
	pc.CivicOffice = &modern.CivicOfficeState{
		CountryID:             pc.ResidenceCountryID,
		CountryISO3:           "USA",
		CityID:                pc.ResidenceCityID,
		Currency:              kernel.ReserveCurrency,
		Track:                 modern.CivicModeElectoral,
		Rung:                  2,
		TitleKey:              "modern.civic.title.mayor",
		TermEndTick:           ws.Clock.Tick + 30,
		ApprovalRating:        66,
		PeakRung:              4,
		CampaignActive:        true,
		CampaignTargetRung:    3,
		CampaignResolveTick:   ws.Clock.Tick + 5,
		CampaignWarChestLocal: 1_800_000,
		CampaignBoostLogOdds:  0.22,
		IllicitFundsTaken:     1,
		ScandalHeat:           38,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	cc.AntiCorruptionUntilTick = ws.Clock.Tick + 9
	_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, cc)

	checkFrame := func(lang, tag string, m *Model, w, h int) string {
		t.Helper()
		m.Lang = lang
		m.Update(tea.WindowSizeMsg{Width: w, Height: h})
		frame := m.RenderFrame()
		plain := ansi.Strip(frame)
		if strings.Contains(plain, "[missing:") {
			t.Fatalf("%s [%s %dx%d] contains [missing:]:\n%s", tag, lang, w, h, plain)
		}
		if strings.Contains(plain, "{{") || strings.Contains(plain, "}}") {
			t.Fatalf("%s [%s %dx%d] contains unresolved {{:\n%s", tag, lang, w, h, plain)
		}
		lines := strings.Split(plain, "\n")
		if len(lines) > h {
			t.Fatalf("%s [%s %dx%d] frame height overflow %d > %d:\n%s", tag, lang, w, h, len(lines), h, plain)
		}
		for i, ln := range lines {
			if gw := ansi.StringWidth(ln); gw > w {
				t.Fatalf("%s [%s %dx%d] line %d overflow width %d > %d: %q", tag, lang, w, h, i, gw, w, ln)
			}
		}
		if lang == "ru" {
			for _, enTok := range []string{"Civic Office", "Mayor", "Campaign", "Policy Levers", "Electoral Democracy"} {
				if strings.Contains(plain, enTok) {
					t.Fatalf("%s [ru %dx%d] leaks English token %q:\n%s", tag, w, h, enTok, plain)
				}
			}
		}
		return plain
	}

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	// 1. HUD Civic pill + Desk conditional Office row + EndScreen bio summary.
	deskEN := checkFrame("en", "civic_desk", m, 120, 36)
	deskRU := checkFrame("ru", "civic_desk", m, 120, 36)
	if !strings.Contains(deskEN, "Mayor") || !strings.Contains(deskRU, "Мэр") {
		t.Fatalf("expected Mayor / Мэр on Desk & HUD EN/RU")
	}

	m.OpenModal("end_screen")
	endEN := checkFrame("en", "civic_endscreen", m, 120, 36)
	endRU := checkFrame("ru", "civic_endscreen", m, 120, 36)
	if !strings.Contains(endEN, "Civic Office") || !strings.Contains(endRU, "Госслужба") {
		t.Fatalf("expected Civic Office / Госслужба on EndScreen EN/RU:\nEN:\n%s\nRU:\n%s", endEN, endRU)
	}
	m.CloseModal("end_screen")

	// 2. World tab hotkey 'o' opens CivicModal + button rendered cleanly.
	m.ActiveTab = TabWorld
	worldEN := checkFrame("en", "world_tab", m, 120, 36)
	worldRU := checkFrame("ru", "world_tab", m, 120, 36)
	if !strings.Contains(worldEN, "Civic Office") || !strings.Contains(worldRU, "Госслужба") {
		t.Fatalf("expected World tab Civic Office / Госслужба button EN/RU")
	}
	m.Lang = "en"
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	if !m.HasModal("civic") {
		t.Fatal("expected 'o' on TabWorld to open ShowCivicModal")
	}

	// 3. Subtab switching (1/2, Left/Right, h/l) & both 120x36 and 80x24 layout bounds.
	for _, tab := range []int{0, 1} {
		if tab == 1 {
			m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
			if m.CivicTab != 1 {
				t.Fatalf("expected '2' to switch CivicTab to 1, got %d", m.CivicTab)
			}
		} else {
			m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
			if m.CivicTab != 0 {
				t.Fatalf("expected '1' to switch CivicTab to 0, got %d", m.CivicTab)
			}
		}
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			_ = checkFrame("en", "civic_modal", m, vp[0], vp[1])
			_ = checkFrame("ru", "civic_modal", m, vp[0], vp[1])
		}
	}

	m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	if m.CivicTab != 0 {
		t.Fatalf("expected Left arrow to switch CivicTab to 0, got %d", m.CivicTab)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if m.CivicTab != 1 {
		t.Fatalf("expected Right arrow to switch CivicTab to 1, got %d", m.CivicTab)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	if m.CivicTab != 0 {
		t.Fatalf("expected 'h' to switch CivicTab to 0, got %d", m.CivicTab)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	if m.CivicTab != 1 {
		t.Fatalf("expected 'l' to switch CivicTab to 1, got %d", m.CivicTab)
	}

	// 4. [Tab] dock minimize & reopen preservation.
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("civic") || len(m.MinimizedModals) == 0 {
		t.Fatal("expected Tab inside CivicModal to minimize to dock")
	}
	dockEN := checkFrame("en", "dock_civic", m, 120, 36)
	dockRU := checkFrame("ru", "dock_civic", m, 120, 36)
	if !strings.Contains(dockEN, "Civic") || !strings.Contains(dockRU, "Госслужба") {
		t.Fatalf("expected minimized Civic modal pill on dock EN/RU")
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("civic") || m.CivicTab != 1 {
		t.Fatalf("expected reopen to restore ShowCivicModal=true and CivicTab=1, got show=%v tab=%d", m.HasModal("civic"), m.CivicTab)
	}

	// 5. Enter / [i] / [x] open ActionPreview cleanly across both subtabs.
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ActivePreview == nil {
		t.Fatal("expected Enter on CivicModal Ladder row to open ActionPreview")
	}
	_ = checkFrame("en", "civic_preview_ladder", m, 120, 36)
	_ = checkFrame("ru", "civic_preview_ladder", m, 120, 36)
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	for _, hot := range []rune{'i', 'x'} {
		m.OpenCivicModal()
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{hot}})
		if m.ActivePreview == nil {
			t.Fatalf("expected %q in CivicModal to open ActionPreview", string(hot))
		}
		_ = checkFrame("en", "civic_preview_"+string(hot), m, 120, 36)
		_ = checkFrame("ru", "civic_preview_"+string(hot), m, 120, 36)
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	}

	m.CivicTab = 1
	m.OpenCivicModal()
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ActivePreview == nil {
		t.Fatal("expected Enter on CivicModal Campaign/Policy row to open ActionPreview")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 6. Verify humanCommandTitle localization for all 6 v0.17.2 commands.
	for _, cmd := range []string{
		sim.CmdDeclareCandidacy,
		sim.CmdApplyCivicAppointment,
		sim.CmdCampaignAction,
		sim.CmdEnactCivicPolicy,
		sim.CmdAcceptIllicitCampaignFunds,
		sim.CmdResignCivicOffice,
	} {
		enT := humanCommandTitle(cmd, false)
		ruT := humanCommandTitle(cmd, true)
		if enT == "" || ruT == "" || enT == cmd || ruT == cmd || enT == ruT {
			t.Fatalf("invalid humanCommandTitle for %q: en=%q ru=%q", cmd, enT, ruT)
		}
	}

	// 7. Civilian actor shows zero office row in Desk and valid Out-of-Office view in CivicModal.
	pcClean, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcClean.CivicOffice = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcClean)
	m.CivicTab = 0
	m.CloseModal("civic")
	_ = checkFrame("en", "civilian_desk", m, 120, 36)
	m.OpenCivicModal()
	_ = checkFrame("en", "civilian_civic_modal", m, 120, 36)
	_ = checkFrame("ru", "civilian_civic_modal", m, 120, 36)
}
