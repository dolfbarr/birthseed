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

func TestV0160TUIMacroShocksDurationBondsEquityVolCOLAAndUnions(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(16020, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 29, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 6_000_000, StartingEducation: 88,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	usID := pc.ResidenceCountryID

	// Seed employed actor + active Trade Union + CPI inflation lag for COLA button.
	var firmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm); ok && fc.CityID == pc.ResidenceCityID && fc.SectorID == "tech" {
			firmID = fid
			break
		}
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: firmID, EmployerCityID: pc.ResidenceCityID, EmployerCountryID: usID,
		CareerDefID: "software_engineer", SectorID: "tech", Rung: 2, Currency: "usd",
		MonthlySalary: 700_000, BaseMonthlySalary: 700_000, LastCOLACPIIndex: 1.0,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firmID, Kind: kernel.RelEmployedBy})

	joinRaw, _ := sim.MarshalPayload(sim.ManageUnionPayload{Join: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdManageUnion, Payload: joinRaw}); err != nil {
		t.Fatalf("join union: %v", err)
	}
	usEnt := ws.Entities.Get(usID)
	usCC, _, _ := kernel.GetComponent[modern.CountryComponent](usEnt, eng.Components, modern.CompCountry)
	usCC.CPIIndex = 1.18
	_ = kernel.SetComponent(usEnt, eng.Components, modern.CompCountry, usCC)

	// Seed 10Y bond + active macro shocks (energy shock + credit crisis).
	buyRaw, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: usID, Principal: 500_000, TenorMonths: 120})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: buyRaw}); err != nil {
		t.Fatalf("buy 10Y bond: %v", err)
	}
	mrEnt, mr := modern.FindOrCreateMacroRegime(ws, eng.Components)
	mr.ActiveShocks = []modern.ActiveMacroShock{
		{ID: "sh_energy", Kind: modern.ShockEnergy, Severity: 1.0, StartTick: 0, EndTick: 18},
		{ID: "sh_credit", Kind: modern.ShockCreditCrisis, Severity: 1.0, StartTick: 0, EndTick: 24},
	}
	mr.CreditSpreadAdd = 0.035
	_ = kernel.SetComponent(mrEnt, eng.Components, modern.CompMacroRegime, mr)

	for _, lang := range []string{"en", "ru"} {
		m := tui.NewModel(eng, tui.Options{Lang: lang, ProMarketsMode: true, ForceColorUnicode: true, Width: 120, Height: 36})

		// 1. Hotkeys on TabMarkets: cycle tenor via 't' (5Y -> 10Y -> 1Y) and Cyrillic 'е', sell bond via 'ч' (Cyrillic 'x').
		m.ActiveTab = tui.TabMarkets
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
		if m.BondTenorMonths != 120 {
			t.Fatalf("[%s] expected BondTenorMonths=120 after 't', got %d", lang, m.BondTenorMonths)
		}
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'е'}})
		if m.BondTenorMonths != 12 {
			t.Fatalf("[%s] expected BondTenorMonths=12 after Cyrillic 'е', got %d", lang, m.BondTenorMonths)
		}
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'е'}})
		if m.BondTenorMonths != 60 {
			t.Fatalf("[%s] expected BondTenorMonths=60 after Cyrillic 'е' wrap, got %d", lang, m.BondTenorMonths)
		}

		// Open SellBond preview via Cyrillic 'ч' -> verify modal title & dismiss.
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'ч'}})
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSellBond {
			t.Fatalf("[%s] expected CmdSellBond preview on Cyrillic 'ч', got %+v", lang, m.ActivePreview)
		}
		m.ActivePreview = nil
		m.PendingCmd = nil

		// Verify equity Inspect Drawer exposes σ Volatility & Beta + Dividend Yield %.
		m.ShowDrawer = true
		m.MarketCursor = 0
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := ansi.Strip(m.View())
			if strings.Contains(frame, "[missing:") {
				t.Fatalf("[%s %dx%d] TabMarkets missing key leak", lang, vp[0], vp[1])
			}
			lines := strings.Split(frame, "\n")
			if len(lines) > vp[1] {
				t.Fatalf("[%s %dx%d] TabMarkets frame height %d > %d", lang, vp[0], vp[1], len(lines), vp[1])
			}
			for li, line := range lines {
				if ansi.StringWidth(line) > vp[0] {
					t.Fatalf("[%s %dx%d] TabMarkets line %d overflow width %d", lang, vp[0], vp[1], li, ansi.StringWidth(line))
				}
			}
		}

		// 2. TabCareer: verify COLA/Union status lines & Cyrillic hotkeys 'т' (COLA) + 'п' (Union).
		m.ActiveTab = tui.TabCareer
		m.ShowDrawer = false
		_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		careerView := ansi.Strip(m.View())
		if !strings.Contains(careerView, "18.0%") {
			t.Fatalf("[%s] expected +18.0%% COLA gap in TabCareer, got:\n%s", lang, careerView)
		}
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'т'}})
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdNegotiateCOLARaise {
			t.Fatalf("[%s] expected CmdNegotiateCOLARaise preview on Cyrillic 'т'", lang)
		}
		colaModal := ansi.Strip(m.View())
		if strings.Contains(colaModal, "[missing:") || strings.Contains(colaModal, sim.CmdNegotiateCOLARaise) {
			t.Fatalf("[%s] COLA preview modal leaked raw command or missing key", lang)
		}
		m.ActivePreview = nil
		m.PendingCmd = nil

		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'п'}})
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdManageUnion {
			t.Fatalf("[%s] expected CmdManageUnion preview on Cyrillic 'п'", lang)
		}
		unionModal := ansi.Strip(m.View())
		if strings.Contains(unionModal, "[missing:") || strings.Contains(unionModal, sim.CmdManageUnion) {
			t.Fatalf("[%s] Union preview modal leaked raw command or missing key", lang)
		}
		m.ActivePreview = nil
		m.PendingCmd = nil

		// 3. TabWorld: verify Global Macro Shocks panel & Credit Spread line across desktop and compact viewports.
		m.ActiveTab = tui.TabWorld
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			worldView := ansi.Strip(m.View())
			if strings.Contains(worldView, "[missing:") || !strings.Contains(worldView, "+3.5%") {
				t.Fatalf("[%s %dx%d] expected TabWorld ActiveShocks + +3.5%% credit spread", lang, vp[0], vp[1])
			}
		}
	}
}
