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

func TestV0162TUIRetirementModalDeskTabsAndGeometry(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(16240, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 46, BiologicalSex: modern.BioSexFemale,
		GenderIdentity: modern.GenderWoman, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 6_000_000, StartingEducation: 82,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.PensionContribMonthsByISO = map[string]int{"USA": 160, "DEU": 24}
	pc.PensionAvgRealWageByISO = map[string]kernel.Amount{"USA": 700_000, "DEU": 500_000}
	capPool := modern.FindCapitalMarketsPoolID(ws)
	if capPool != 0 {
		_ = ws.Ledger.Mint(ws.Clock.Tick, capPool, "eur", 1_500_000, "tui_test_deu_seed")
	}
	pc.RetirementAccounts = []modern.RetirementAccount{
		{CountryISO3: "DEU", WrapperKey: "modern.ret.deu_riester", Currency: "eur", TaxTreatment: modern.RetirementTaxEET, Balance: 1_500_000, CostBasis: 1_200_000, UnlockAge: 62, EarlyPenaltyRate: 0.10},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	cRaw, _ := sim.MarshalPayload(sim.ContributeRetirementPayload{Amount: 500_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: cRaw}); err != nil {
		t.Fatalf("seed contribute: %v", err)
	}

	for _, lang := range []string{"en", "ru"} {
		m := tui.NewModel(eng, tui.Options{Lang: lang, ForceColorUnicode: true, Width: 120, Height: 36})

		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})

			m.OpenRetirementModal()
			frame := m.View()
			assertFrameGeometry(t, "retirement_modal/"+lang, frame, vp[0], vp[1])
			stripped := ansi.Strip(frame)
			if strings.Contains(stripped, "[missing:") {
				t.Fatalf("[%s %dx%d] RetirementModal leaked [missing:]:\n%s", lang, vp[0], vp[1], stripped)
			}
			if !strings.Contains(stripped, "USA") {
				t.Fatalf("[%s %dx%d] expected USA pension credit row in RetirementModal:\n%s", lang, vp[0], vp[1], stripped)
			}

			// Scroll down/up across accounts and mouse wheel scroll.
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
			if m.RetirementCursor != 1 {
				t.Fatalf("[%s %dx%d] expected RetirementCursor=1 after KeyDown, got %d", lang, vp[0], vp[1], m.RetirementCursor)
			}
			_, _ = m.Update(tea.MouseMsg{X: vp[0] / 2, Y: vp[1] / 2, Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp})
			if m.RetirementCursor != 0 {
				t.Fatalf("[%s %dx%d] expected RetirementCursor=0 after wheel up, got %d", lang, vp[0], vp[1], m.RetirementCursor)
			}

			// Minimize with Tab -> appears in MinimizedModals -> close/reopen.
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
			if m.HasModal("retirement") || len(m.MinimizedModals) == 0 {
				t.Fatalf("[%s %dx%d] expected RetirementModal minimized on Tab", lang, vp[0], vp[1])
			}
			m.MinimizedModals = nil

			// Test Contribute 10% ('1'), Fill Cap ('2'), Withdraw ('w' via Cyrillic 'ц').
			m.OpenRetirementModal()
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
			if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdContributeRetirement {
				t.Fatalf("[%s %dx%d] expected CmdContributeRetirement preview on '1', got %+v notice=%q", lang, vp[0], vp[1], m.ActivePreview, m.RetirementNotice)
			}
			pvFrame := ansi.Strip(m.View())
			if strings.Contains(pvFrame, "[missing:") || strings.Contains(pvFrame, sim.CmdContributeRetirement) {
				t.Fatalf("[%s %dx%d] expected localized command title in contribute preview:\n%s", lang, vp[0], vp[1], pvFrame)
			}
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

			m.OpenRetirementModal()
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
			if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdContributeRetirement {
				t.Fatalf("[%s %dx%d] expected CmdContributeRetirement preview on '2', got %+v", lang, vp[0], vp[1], m.ActivePreview)
			}
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

			m.OpenRetirementModal()
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'ц'}}) // Cyrillic 'w' -> withdraw 25%
			if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdWithdrawRetirement {
				t.Fatalf("[%s %dx%d] expected CmdWithdrawRetirement preview on Cyrillic 'ц', got %+v notice=%q", lang, vp[0], vp[1], m.ActivePreview, m.RetirementNotice)
			}
			pvW := ansi.Strip(m.View())
			if strings.Contains(pvW, "[missing:") || strings.Contains(pvW, sim.CmdWithdrawRetirement) {
				t.Fatalf("[%s %dx%d] expected localized withdraw command title:\n%s", lang, vp[0], vp[1], pvW)
			}
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}

		// TabCashflow [R] / TabCareer [P] / TabMarkets [P] open RetirementModal.
		m.ActiveTab = tui.TabCashflow
		assertFrameGeometry(t, "cashflow_tab_v0162/"+lang, m.View(), 80, 24)
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
		if !m.HasModal("retirement") {
			t.Fatalf("[%s] expected [R] on TabCashflow to open RetirementModal", lang)
		}
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

		m.ActiveTab = tui.TabCareer
		assertFrameGeometry(t, "career_tab_v0162/"+lang, m.View(), 80, 24)
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
		if !m.HasModal("retirement") {
			t.Fatalf("[%s] expected [P] on TabCareer to open RetirementModal", lang)
		}
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

		m.ActiveTab = tui.TabMarkets
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
		if !m.HasModal("retirement") {
			t.Fatalf("[%s] expected [P] on TabMarkets to open RetirementModal", lang)
		}
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	}
}

func TestV0162TUIRetiredDeskAndEmptyBlockedNotices(t *testing.T) {
	t.Parallel()

	engRet, err := sim.NewPlayableModernEngine(16241, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 68, BiologicalSex: modern.BioSexMale,
		GenderIdentity: modern.GenderMan, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 3_000_000, StartingEducation: 78,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine DEU: %v", err)
	}
	wsR := engRet.State
	actR := wsR.Entities.Get(wsR.ActiveActorID)
	pcR, _, _ := kernel.GetComponent[modern.PersonComponent](actR, engRet.Components, modern.CompPerson)
	pcR.PensionContribMonthsByISO = map[string]int{"DEU": 360}
	pcR.PensionAvgRealWageByISO = map[string]kernel.Amount{"DEU": 620_000}
	capPoolR := modern.FindCapitalMarketsPoolID(wsR)
	if capPoolR != 0 {
		_ = wsR.Ledger.Mint(wsR.Clock.Tick, capPoolR, "eur", 4_000_000, "tui_retired_deu_seed")
	}
	pcR.RetirementAccounts = []modern.RetirementAccount{
		{CountryISO3: "DEU", WrapperKey: "modern.ret.deu_riester", Currency: "eur", TaxTreatment: modern.RetirementTaxEET, Balance: 4_000_000, CostBasis: 3_000_000, UnlockAge: 62, EarlyPenaltyRate: 0.10},
	}
	_ = kernel.SetComponent(actR, engRet.Components, modern.CompPerson, pcR)
	if _, err := engRet.Apply(kernel.CommandEnvelope{Type: sim.CmdRetire}); err != nil {
		t.Fatalf("CmdRetire: %v", err)
	}
	if _, err := engRet.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}
	wsR.PendingInterrupts = nil

	for _, lang := range []string{"en", "ru"} {
		m := tui.NewModel(engRet, tui.Options{Lang: lang, ForceColorUnicode: true, Width: 120, Height: 36})
		m.ActiveTab = tui.TabDesk
		frame := ansi.Strip(m.View())
		norm := strings.Join(strings.Fields(frame), " ")
		if lang == "en" && (!strings.Contains(norm, "State Pension") || !strings.Contains(norm, "Retirement")) {
			t.Fatalf("expected State Pension and Retirement rows on EN Desk:\n%s", frame)
		}
		if lang == "ru" && (!strings.Contains(norm, "Госпенсия") || !strings.Contains(norm, "Пенс. счёт")) {
			t.Fatalf("expected Госпенсия and Пенс. счёт rows on RU Desk:\n%s", frame)
		}
	}

	// Young actor (<18) with 0 retirement accounts tests clean blocked notices in RetirementModal.
	engYoung, err := sim.NewPlayableModernEngine(16242, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 16, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 100_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine young: %v", err)
	}
	mY := tui.NewModel(engYoung, tui.Options{Lang: "ru", ForceColorUnicode: true, Width: 100, Height: 30})
	mY.OpenRetirementModal()
	_, _ = mY.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	if mY.RetirementNotice == "" {
		t.Fatalf("expected underage blocked notice on key '1'")
	}
	_, _ = mY.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	if mY.RetirementNotice == "" {
		t.Fatalf("expected underage blocked notice on key '2'")
	}
	_, _ = mY.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	if mY.RetirementNotice == "" {
		t.Fatalf("expected empty-account withdraw notice on key 'w'")
	}
	_, _ = mY.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}}) // toggle lang inside modal
	if mY.Lang != "en" {
		t.Fatalf("expected 'l' to toggle lang in RetirementModal, got %q", mY.Lang)
	}
}
