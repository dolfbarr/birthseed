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

func TestV0150CashflowTabHousingModalCreditModalMortgageCREAndAutoLoanUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(15050, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       28,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   250_000_000,
		StartingEducation: 88,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:credit_score"] = 760
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 88, EmployerCityID: pc.ResidenceCityID, EmployerCountryID: pc.ResidenceCountryID,
		CareerDefID: "software_engineer", SectorID: "tech", Rung: 4, RemoteTier: modern.RemoteOnsite,
		Currency: "usd", MonthlySalary: 2_200_000, BaseMonthlySalary: 2_200_000,
	})

	// Seed financed vehicle, primary mortgage home, CRE office linked to business, and drawn credit line.
	buyLic, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: buyLic})
	buyCar, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "commuter_car", FinanceAutoLoan: true, DownPaymentPct: 0.20, TermMonths: 48})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: buyCar})
	drawCL, _ := sim.MarshalPayload(sim.DrawCreditLinePayload{Amount: 150_000})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDrawCreditLine, Payload: drawCL})

	homeQ := eng.EstimatePropertyQuote("en", modern.PropClassResidential, modern.TierFamily, modern.RateTypeVariable, 240, true)
	down10, _ := kernel.MulDiv(homeQ.PurchasePriceLocal, 10, 100)
	buyHome, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID: pc.ResidenceCityID, PurchasePrice: homeQ.PurchasePriceLocal, DownPayment: down10,
		IsPrimary: true, PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierFamily,
		RateType: modern.RateTypeVariable, TermMonths: 240,
	})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: buyHome})

	creQ := eng.EstimatePropertyQuote("en", modern.PropClassOffice, modern.CommGradeSmall, modern.RateTypeFixed, 240, false)
	buyCRE, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID: pc.ResidenceCityID, PurchasePrice: creQ.PurchasePriceLocal,
		IsPrimary: false, PropertyClass: modern.PropClassOffice, PropertyTier: modern.CommGradeSmall,
		CashPurchase: true,
	})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: buyCRE})
	startBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		CityID: pc.ResidenceCityID, SectorID: "tech", SeedCapital: 20_000_000, HireManager: false,
	})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: startBiz})

	// 1. Verify TabCashflow + 5-subtab bar fits inside 80x24 without clipping across EN and RU!
	vps := []struct {
		name string
		w, h int
	}{
		{"120x36", 120, 36},
		{"100x30", 100, 30},
		{"80x24", 80, 24},
	}
	for _, lang := range []string{"en", "ru"} {
		m := tui.NewModel(eng, tui.Options{Lang: lang, ForceColorUnicode: true, Width: 120, Height: 36})
		m.CloseModal("launch_fork")
		m.ActiveTab = tui.TabCashflow
		for _, vp := range vps {
			m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
			frame := m.View()
			assertFrameGeometry(t, fmt.Sprintf("cashflow/%s/%s", lang, vp.name), frame, vp.w, vp.h)
			plain := ansi.Strip(frame)
			subLine := strings.Split(plain, "\n")[3]
			if lang == "en" && !strings.Contains(subLine, "Cashflow") {
				t.Fatalf("expected 5th sub-tab 'Cashflow' unclipped at %s: %q", vp.name, subLine)
			}
			if lang == "ru" && !strings.Contains(subLine, "Поток") {
				t.Fatalf("expected 5th sub-tab 'Поток' unclipped at %s: %q", vp.name, subLine)
			}
		}

		// Tab / Shift+Tab cycling includes TabCashflow.
		m.ActiveTab = tui.TabItems
		m.Update(tea.KeyMsg{Type: tea.KeyTab})
		if m.ActiveTab != tui.TabCashflow {
			t.Fatalf("expected Tab from TabItems -> TabCashflow (%s), got %v", lang, m.ActiveTab)
		}
		m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
		if m.ActiveTab != tui.TabItems {
			t.Fatalf("expected Shift+Tab from TabCashflow -> TabItems (%s), got %v", lang, m.ActiveTab)
		}

		// Check TabCashflow [H] -> HousingModal, minimize/restore, selection -> CmdChangeHousing preview.
		m.ActiveTab = tui.TabCashflow
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
		if !m.HasModal("housing") {
			t.Fatalf("expected [H] on TabCashflow to open HousingModal (%s)", lang)
		}
		assertFrameGeometry(t, "housing_modal/"+lang, m.View(), 80, 24)
		m.Update(tea.KeyMsg{Type: tea.KeyTab})
		if m.HasModal("housing") || len(m.MinimizedModals) == 0 {
			t.Fatalf("expected HousingModal minimized on [Tab] (%s)", lang)
		}
		m.OpenHousingModal()
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdChangeHousing {
			t.Fatalf("expected HousingModal [Enter] to queue CmdChangeHousing preview (%s), got %+v notice=%q", lang, m.ActivePreview, m.HousingNotice)
		}
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})

		// Check TabCashflow [C] -> CreditModal, minimize/restore, prepay [P] & draw [D] previews.
		m.ActiveTab = tui.TabCashflow
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
		if !m.HasModal("credit") {
			t.Fatalf("expected [C] on TabCashflow to open CreditModal (%s)", lang)
		}
		assertFrameGeometry(t, "credit_modal/"+lang, m.View(), 80, 24)
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdPrepayLoan {
			t.Fatalf("expected CreditModal [P] to queue CmdPrepayLoan (%s), got %+v notice=%q", lang, m.ActivePreview, m.CreditNotice)
		}
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})

		m.OpenCreditModal()
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdDrawCreditLine {
			t.Fatalf("expected CreditModal [D] to queue CmdDrawCreditLine (%s), got %+v notice=%q", lang, m.ActivePreview, m.CreditNotice)
		}
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})

		// Upgraded MortgageModal: class [C], tier [G], rate [V], term [L], 100% Cash preset, and submit.
		m.OpenMortgageModal()
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
		assertFrameGeometry(t, "mortgage_cre/"+lang, m.View(), 120, 36)
		m.CloseModal("mortgage")

		// TabItems [F] auto-loan toggle + owned property [S]/[U] & Inspector Drawer.
		m.ActiveTab = tui.TabItems
		assertFrameGeometry(t, "items_v0150/"+lang, m.View(), 120, 36)
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
		if !m.ItemFinanceAuto {
			t.Fatalf("expected [F] on TabItems to enable auto loan financing (%s)", lang)
		}
		m.ItemsFocusCatalog = false
		items := eng.QueryItems(lang)
		m.ItemOwnedCursor = len(items.OwnedItems) // first property
		m.ShowDrawer = true
		assertFrameGeometry(t, "drawer_prop/"+lang, m.View(), 120, 36)
		m.ShowDrawer = false
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdRenovateProperty {
			t.Fatalf("expected [U] on owned property to queue CmdRenovateProperty (%s), got %+v", lang, m.ActivePreview)
		}
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})

		// TabBusiness [P] CRE premises assignment.
		m.ActiveTab = tui.TabBusiness
		assertFrameGeometry(t, "biz_v0150/"+lang, m.View(), 120, 36)
		m.BizFocusLaunch = false
		m.BizCursor = 0
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdAssignBusinessPremises {
			t.Fatalf("expected [P] on TabBusiness to queue CmdAssignBusinessPremises (%s), got %+v", lang, m.ActivePreview)
		}
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	}
}
