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

func TestV0171SyndicateTabHUDBadgesEndScreenAndLayoutBounds(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17350, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         31,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     45_000_000,
		StartingEducation:   84,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Attach owned retail front firm + Capo syndicate + crew + bribed Police Chief + high wiretap.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.UnderworldRep = 72
	pc.IllicitHeat = 44
	pc.DirtyProceedsUSD = 3_500_000
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	bizEnt := ws.Entities.Add(kernel.Entity{
		Kind:    kernel.KindBusiness,
		Alive:   true,
		NameRef: kernel.NewTextRef("modern.sector.consumer", nil),
	})
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID:         pc.ResidenceCityID,
		SectorID:       "consumer",
		Currency:       kernel.ReserveCurrency,
		PlayerOwned:    true,
		SeedCapital:    6_000_000,
		MonthlyRevenue: 12_000_000,
		Headcount:      14,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})

	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Archetype:         modern.SyndicateMafiaCamorra,
		Rank:              modern.SyndRankCapo,
		IsIndependentCrew: true,
		BossTrust:         82,
		CrewLoyalty:       74,
		HeatSuspicion:     26,
		Rackets: []modern.ActiveRacket{
			{RacketID: modern.RacketProtectionExtortion, FrontFirmID: bizEnt.ID, Active: true, TurfBonusMult: 1.0},
		},
		Crew: []modern.CrewMemberRecord{
			{ID: "c1", NameEN: "Marco V.", NameRU: "Марко В.", Role: modern.CrewRoleEnforcer, Loyalty: 76, Competence: 1.08},
			{ID: "c2", NameEN: "Daria S.", NameRU: "Дарья С.", Role: modern.CrewRoleAccountant, Loyalty: 71, Competence: 1.12},
		},
		Bribes: []modern.BribeHook{
			{Role: modern.BribePoliceChief, CountryISO3: "USA", Currency: kernel.ReserveCurrency, MonthlyRetainer: 420_000},
		},
		Investigation: modern.InvestigationState{
			WiretapEvidence: 62,
			PredicateCount:  1,
			CaseStage:       modern.CaseStageWiretapWarrant,
		},
	})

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
		for i, ln := range strings.Split(plain, "\n") {
			if gw := ansi.StringWidth(ln); gw > w {
				t.Fatalf("%s [%s %dx%d] line %d overflow width %d > %d: %q", tag, lang, w, h, i, gw, w, ln)
			}
		}
		if lang == "ru" {
			for _, enTok := range []string{"Police Chief", "Traditional Crime", "Active Crew", "Bound Front", "Wiretap", "Wire "} {
				if strings.Contains(plain, enTok) {
					t.Fatalf("%s [ru %dx%d] leaks English string %q:\n%s", tag, w, h, enTok, plain)
				}
			}
		}
		return plain
	}

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	// 1. HUD Wiretap pill + Desk Syndicate line + EndScreen Syndicate bio line.
	deskEN := checkFrame("en", "desk_wiretap", m, 120, 36)
	deskRU := checkFrame("ru", "desk_wiretap", m, 120, 36)
	if !strings.Contains(deskEN, "Wire 62%") || !strings.Contains(deskEN, "Syndicate") {
		t.Fatalf("expected Wire 62%% HUD pill and Syndicate Desk line in EN:\n%s", deskEN)
	}
	if !strings.Contains(deskRU, "Прослушка 62%") || !strings.Contains(deskRU, "Синдикат") {
		t.Fatalf("expected RU Прослушка 62%% pill and Синдикат Desk line:\n%s", deskRU)
	}

	// EndScreen renders Syndicate summary.
	m.OpenModal("end_screen")
	endEN := checkFrame("en", "endscreen_syn", m, 120, 36)
	endRU := checkFrame("ru", "endscreen_syn", m, 120, 36)
	if !strings.Contains(endEN, "Syndicate") || !strings.Contains(endRU, "Синдикат") {
		t.Fatalf("expected Syndicate summary on EndScreen EN/RU")
	}
	m.CloseModal("end_screen")

	// 2. CrimeModal Tab toggling (S, Left, Right), Tab minimize preservation & both viewports.
	m.CrimeTab = 0
	m.OpenCrimeModal()
	if !m.HasModal("crime") {
		t.Fatal("expected ShowCrimeModal true")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	if m.CrimeTab != 1 {
		t.Fatalf("expected 's' to switch CrimeTab to 1, got %d", m.CrimeTab)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	if m.CrimeTab != 0 {
		t.Fatalf("expected Left arrow to switch CrimeTab to 0, got %d", m.CrimeTab)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if m.CrimeTab != 1 {
		t.Fatalf("expected Right arrow to switch CrimeTab to 1, got %d", m.CrimeTab)
	}

	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		fEN := checkFrame("en", "syndicate_tab", m, vp[0], vp[1])
		fRU := checkFrame("ru", "syndicate_tab", m, vp[0], vp[1])
		if !strings.Contains(fEN, "Capo") || !strings.Contains(fRU, "Капо") {
			t.Fatalf("expected localized Capo/Капо rank inside Syndicate tab at %dx%d", vp[0], vp[1])
		}
	}

	// Tab key still minimizes modal cleanly and restores CrimeTab == 1.
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("crime") || len(m.MinimizedModals) == 0 {
		t.Fatal("expected Tab on Syndicate subtab to minimize modal")
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("crime") || m.CrimeTab != 1 {
		t.Fatalf("expected reopen to restore ShowCrimeModal=true and CrimeTab=1, got show=%v tab=%d", m.HasModal("crime"), m.CrimeTab)
	}

	// Exercise Syndicate Tab hotkeys [P], [R], [C], [B], [O] & [J]/[F]/[W] unaffiliated path.
	for _, k := range []rune{'p', 'r', 'c', 'b', 'o'} {
		m.CrimeTab = 1
		m.OpenCrimeModal()
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m.Update(tea.KeyMsg{Type: tea.KeyUp})
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{k}})
		if m.ActivePreview != nil {
			_ = checkFrame("en", "preview_"+string(k), m, 120, 36)
			_ = checkFrame("ru", "preview_"+string(k), m, 120, 36)
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
	}

	// Verify humanCommandTitle localization for all 8 v0.17.1 commands.
	for _, cmd := range []string{
		sim.CmdJoinSyndicate, sim.CmdFoundSyndicateCrew, sim.CmdPromoteSyndicateRank, sim.CmdRecruitCrew,
		sim.CmdManageSyndicateRacket, sim.CmdBribeOfficial, sim.CmdSyndicateBuyoutClean, sim.CmdAcceptWitnessProtection,
	} {
		enT := humanCommandTitle(cmd, false)
		ruT := humanCommandTitle(cmd, true)
		if enT == "" || ruT == "" || enT == cmd || ruT == cmd || enT == ruT {
			t.Fatalf("invalid humanCommandTitle for %q: en=%q ru=%q", cmd, enT, ruT)
		}
	}

	// 3. Unaffiliated & WITSEC protected views (HUD pill + Desk + CrimeTab=1 + EndScreen).
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
		InWitnessProtection: true,
		MarkedTraitor:       false,
	})
	m.CrimeTab = 1
	m.OpenCrimeModal()
	wEN := checkFrame("en", "witsec_modal", m, 120, 36)
	wRU := checkFrame("ru", "witsec_modal", m, 120, 36)
	if !strings.Contains(wEN, "WITSEC") || !strings.Contains(wRU, "ЗАЩИТА СВИДЕТЕЛЕЙ") {
		t.Fatal("expected WITSEC / ЗАЩИТА СВИДЕТЕЛЕЙ banner inside CrimeModal on WITSEC actor")
	}
	m.CloseModal("crime")

	wDeskEN := checkFrame("en", "witsec_desk", m, 120, 36)
	wDeskRU := checkFrame("ru", "witsec_desk", m, 120, 36)
	if !strings.Contains(wDeskEN, "WITSEC") || !strings.Contains(wDeskEN, "Protected Alias Active") {
		t.Fatalf("expected WITSEC HUD pill & Desk status in EN:\n%s", wDeskEN)
	}
	if !strings.Contains(wDeskRU, "Защита") || !strings.Contains(wDeskRU, "Новое имя под защитой") {
		t.Fatalf("expected Защита HUD pill & Desk status in RU:\n%s", wDeskRU)
	}
	m.OpenModal("end_screen")
	_ = checkFrame("en", "witsec_endscreen", m, 120, 36)
	_ = checkFrame("ru", "witsec_endscreen", m, 120, 36)
	m.CloseModal("end_screen")

	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
		MarkedTraitor: true,
	})
	for _, k := range []rune{'j', 'f', 'w'} {
		m.CrimeTab = 1
		m.OpenCrimeModal()
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{k}})
		if m.ActivePreview != nil {
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
	}
}
