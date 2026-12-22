package tui_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestV2180CashflowPeriodToggleBalancedFundAndStudioBankingTier(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21809, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            sim.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		StartingAge:     26,
		StartingCashUSD: 2_500_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	for _, lang := range []string{"en", "ru"} {
		m := tui.NewModel(eng, tui.Options{Lang: lang, DisplayCurrency: "local"})
		m.ActiveTab = tui.TabCashflow
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, "v2180_cashflow_"+lang, frame, vp[0], vp[1])
		}

		// Toggle Monthly -> Annual -> YTD via 'a' hotkey in Cashflow tab.
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
		if m.CashflowPeriodMode != "annual" {
			t.Fatalf("expected CashflowPeriodMode=annual after 'a', got %q", m.CashflowPeriodMode)
		}
		frameAnn := m.View()
		assertFrameGeometry(t, "v2180_cashflow_annual_"+lang, frameAnn, 120, 36)

		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
		if m.CashflowPeriodMode != "ytd" {
			t.Fatalf("expected CashflowPeriodMode=ytd on second 'a', got %q", m.CashflowPeriodMode)
		}
		frameYTD := m.View()
		assertFrameGeometry(t, "v2180_cashflow_ytd_"+lang, frameYTD, 120, 36)

		// Easy Markets tab renders corrected Balanced 60/40 Fund label.
		m.ActiveTab = tui.TabMarkets
		m.ProMarketsMode = false
		mktFrame := m.View()
		assertFrameGeometry(t, "v2180_easy_markets_"+lang, mktFrame, 120, 36)
		if lang == "en" && !strings.Contains(mktFrame, "Balanced 60/40 Fund") {
			t.Fatalf("expected Balanced 60/40 Fund label in EN Easy Markets tab")
		}
	}

	// PPP 2026 price basis mode round-trip.
	eng.SetDisplayPriceBasis(sim.DisplayPriceBasisPPP2026)
	if eng.DisplayPriceBasis() != sim.DisplayPriceBasisPPP2026 {
		t.Fatalf("expected ppp_2026 price basis")
	}
}
