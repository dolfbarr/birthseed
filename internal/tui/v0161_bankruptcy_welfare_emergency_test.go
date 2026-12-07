package tui_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/tui"
)

func TestV0161TUIEmergencyHousingWelfareAndBankruptcyModals(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(16120, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 29, CountryISO3: "SWE", CityDefID: "modern:city:stockholm",
		StartingCashUSD: 0, StartingEducation: 80,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ctyEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ctyEnt, eng.Components, modern.CompCountry)
	if bal := ws.Ledger.Balance(actor.ID, cc.Currency); bal > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test_drain", true)
	}
	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 58, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 40})

	// High debt -> eligible for [B] File Bankruptcy in CreditModal + HousingEmergency + recent layoff for UI.
	clLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	clCon := ws.Contracts.Add(kernel.Contract{
		Kind: "credit_line", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 200_000, ArrearsAmount: 5_000_000, Active: true,
	})
	_ = kernel.SetComponent(clLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindCreditLine, Currency: cc.Currency, ContractID: clCon.ID, RemainingPrincipal: 60_000_000, CreditLimit: 70_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: clLoan.ID, Kind: kernel.RelOwes})
	ws.Contracts.RebuildIndexes()

	pc.HousingMode = modern.HousingEmergency
	pc.EmergencyHousingMonths = 2
	pc.LastLayoffTick = ws.Clock.Tick
	pc.LastLayoffSalaryLocal = 450_000
	pc.LastLayoffInvoluntary = true
	pc.CitizenshipISO3s = []string{"SWE"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	uiRaw, _ := sim.MarshalPayload(sim.ApplyWelfarePayload{Program: modern.WelfareProgramUnemployment})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyWelfare, Payload: uiRaw}); err != nil {
		t.Fatalf("apply welfare UI: %v", err)
	}

	for _, lang := range []string{"en", "ru"} {
		m := tui.NewModel(eng, tui.Options{Lang: lang, ForceColorUnicode: true, Width: 120, Height: 36})

		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			deskFrame := ansi.Strip(m.View())
			normDesk := strings.Join(strings.Fields(deskFrame), " ")
			if strings.Contains(deskFrame, "[missing:") {
				t.Fatalf("[%s %dx%d] Desk leaked [missing:]", lang, vp[0], vp[1])
			}
			if lang == "en" && (!strings.Contains(normDesk, "EMERGENCY") || !strings.Contains(normDesk, "Welfare") || (vp[0] >= 120 && !strings.Contains(normDesk, "Unemployment Insurance"))) {
				t.Fatalf("[%s %dx%d] expected EMERGENCY badge & UI benefit on Desk:\n%s", lang, vp[0], vp[1], deskFrame)
			}
			if lang == "ru" && (!strings.Contains(normDesk, "ЧП ЖИЛЬЁ") || !strings.Contains(normDesk, "Соцзащита") || (vp[0] >= 120 && !strings.Contains(normDesk, "Пособие по безработице"))) {
				t.Fatalf("[%s %dx%d] expected RU emergency badge & welfare on Desk:\n%s", lang, vp[0], vp[1], deskFrame)
			}
			if strings.Contains(deskFrame, "1-BR Apartment") || strings.Contains(deskFrame, "1-комн. квартира") {
				t.Fatalf("[%s %dx%d] Emergency housing must not append apartment tier label", lang, vp[0], vp[1])
			}

			// Housing modal: emergency banner + [S] Family Shelter + [W] Social Aid + Cyrillic parity ('ы').
			m.OpenHousingModal()
			hmFrame := ansi.Strip(m.View())
			if !strings.Contains(hmFrame, "[S:") || !strings.Contains(hmFrame, "[W:") {
				t.Fatalf("[%s %dx%d] expected [S:] Family Shelter and [W:] Social Aid buttons in HousingModal:\n%s", lang, vp[0], vp[1], hmFrame)
			}
			if strings.Contains(hmFrame, "[missing:") {
				t.Fatalf("[%s %dx%d] HousingModal leaked [missing:]", lang, vp[0], vp[1])
			}
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'ы'}}) // Cyrillic 's' -> CmdRequestFamilyShelter
			if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdRequestFamilyShelter {
				t.Fatalf("[%s %dx%d] expected CmdRequestFamilyShelter preview on Cyrillic 'ы'", lang, vp[0], vp[1])
			}
			m.ActivePreview = nil
			m.PendingCmd = nil
			m.ShowHousingModal = false

			// Credit modal: [B] File Bankruptcy button + Cyrillic parity ('и').
			m.OpenCreditModal()
			cmFrame := ansi.Strip(m.View())
			if !strings.Contains(cmFrame, "[B:") {
				t.Fatalf("[%s %dx%d] expected [B:] Bankrupt button in CreditModal:\n%s", lang, vp[0], vp[1], cmFrame)
			}
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'и'}}) // Cyrillic 'b' -> CmdFileBankruptcy
			if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdFileBankruptcy {
				t.Fatalf("[%s %dx%d] expected CmdFileBankruptcy preview on Cyrillic 'и'", lang, vp[0], vp[1])
			}
			m.ActivePreview = nil
			m.PendingCmd = nil
			m.ShowCreditModal = false
		}
	}

	// File bankruptcy and verify bankruptcy banner + disabled [D] draw credit line notice in CreditModal.
	bkRaw, _ := sim.MarshalPayload(sim.FileBankruptcyPayload{})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdFileBankruptcy, Payload: bkRaw}); err != nil {
		t.Fatalf("file bankruptcy: %v", err)
	}
	for _, lang := range []string{"en", "ru"} {
		m := tui.NewModel(eng, tui.Options{Lang: lang, ForceColorUnicode: true, Width: 120, Height: 36})
		m.OpenCreditModal()
		cmBankr := ansi.Strip(m.View())
		if lang == "en" && !strings.Contains(cmBankr, "Bankruptcy Active") {
			t.Fatalf("expected Bankruptcy Active banner in EN CreditModal:\n%s", cmBankr)
		}
		if lang == "ru" && !strings.Contains(cmBankr, "Банкротство активно") {
			t.Fatalf("expected Банкротство активно banner in RU CreditModal:\n%s", cmBankr)
		}
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'в'}}) // Cyrillic 'd' -> blocked draw notice
		if m.CreditNotice == "" || strings.Contains(m.CreditNotice, "Действие сейчас недоступно:") {
			t.Fatalf("[%s] expected clean bankruptcy draw block notice, got %q", lang, m.CreditNotice)
		}
	}
}
