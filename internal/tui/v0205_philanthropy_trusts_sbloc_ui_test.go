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

func applyV0205UICmd(t *testing.T, eng *sim.Engine, cmdType string, payload any) {
	t.Helper()
	raw, err := sim.MarshalPayload(payload)
	if err != nil {
		t.Fatalf("marshal %s: %v", cmdType, err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw}); err != nil {
		t.Fatalf("apply %s: %v", cmdType, err)
	}
}

func assertV0205FrameBoundsAndRU(t *testing.T, lang, label, frame string, w, h int) {
	t.Helper()
	plain := ansi.Strip(frame)
	lines := strings.Split(plain, "\n")
	if len(lines) > h {
		t.Fatalf("[%s] %s height overflow: %d > %d\n%s", lang, label, len(lines), h, plain)
	}
	for i, ln := range lines {
		if lw := ansi.StringWidth(ln); lw > w {
			t.Fatalf("[%s] %s line %d width overflow: %d > %d (%q)", lang, label, i+1, lw, w, ln)
		}
	}
	if strings.Contains(plain, "[missing:") || strings.Contains(plain, "{{") {
		t.Fatalf("[%s] %s contains unresolved template marker:\n%s", lang, label, plain)
	}
	if lang == "ru" {
		for _, tok := range []string{"SBLOC", "Max LTV", "Call 70%", "VC/PE LP", "Accredited", "Qualified", "NAV:"} {
			if strings.Contains(plain, tok) {
				t.Fatalf("[ru] %s leaked English token %q:\n%s", label, tok, plain)
			}
		}
	}
}

func TestV0205CreditSBLOCEstateTrustsAndPrivateMarketsUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20590, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 38, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 300_000_000, StartingEducation: 90,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Attach one living minor child for Child Trust row + estate overview.
	child := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:child", Alive: true, CreatedAt: ws.Clock.Tick,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Leo Mercer"),
			"ru": kernel.StrParam("Лео Мерсер"),
		}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 95, "core:stat:happiness": 80},
	})
	_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Leo Mercer", FullNameRU: "Лео Мерсер", AgeYears: 10,
		BirthTick: ws.Clock.Tick - 120, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 95})
	ws.Graph.Add(kernel.Relation{From: child.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 95})

	// Buy liquid equity + bond so SBLOC facility is unlocked, invest in Angel + LP, establish Foundation.
	mktID := ws.Entities.ByKind(kernel.KindMarket)[0]
	mc, _, _ := kernel.GetComponent[modern.MarketComponent](ws.Entities.Get(mktID), eng.Components, modern.CompMarket)
	qty := max(kernel.Amount(20_000_000)/max(mc.Price, 100), 10)
	applyV0205UICmd(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: int64(qty)})
	applyV0205UICmd(t, eng, sim.CmdBuyBond, sim.BuyBondPayload{CountryID: pc.ResidenceCountryID, Principal: 5_000_000, TenorMonths: 60})
	applyV0205UICmd(t, eng, sim.CmdDrawSBLOC, sim.DrawSBLOCPayload{Amount: 4_000_000})
	applyV0205UICmd(t, eng, sim.CmdInvestAngel, sim.InvestAngelPayload{OfferSlot: 0, TicketUSD: 5_000_000})
	applyV0205UICmd(t, eng, sim.CmdCommitLPFund, sim.CommitLPFundPayload{OfferSlot: 0, CommitmentUSD: 50_000_000})
	applyV0205UICmd(t, eng, sim.CmdCreateFoundation, sim.CreateFoundationPayload{Amount: 15_000_000, Focus: "climate"})

	viewports := [][2]int{{120, 36}, {100, 30}, {80, 24}}

	for _, lang := range []string{"en", "ru"} {
		m := NewModel(eng, Options{Lang: lang, ForceColorUnicode: true, ProMarketsMode: true, Width: 120, Height: 36})

		for _, vp := range viewports {
			_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})

			// 1. Credit Modal SBLOC meter + bounds.
			m.OpenCreditModal()
			assertV0205FrameBoundsAndRU(t, lang, "CreditModal", m.View(), vp[0], vp[1])
			m.CloseModal("credit")

			// 2. Estate Modal 10-row layout + bounds.
			m.OpenEstateModal()
			m.EstateModalCursor = 9
			assertV0205FrameBoundsAndRU(t, lang, "EstateModalRow9", m.View(), vp[0], vp[1])
			m.CloseModal("estate")

			// 3. Pro Markets Private Markets + Easy Markets Portfolio + Drawer.
			m.ActiveTab = TabMarkets
			m.ProMarketsMode = true
			m.setPaneOffset("markets_bonds", 99)
			assertV0205FrameBoundsAndRU(t, lang, "ProMarketsPrivate", m.View(), vp[0], vp[1])

			m.ProMarketsMode = false
			assertV0205FrameBoundsAndRU(t, lang, "EasyMarketsPortfolio", m.View(), vp[0], vp[1])
			m.ProMarketsMode = true

			m.ShowDrawer = true
			assertV0205FrameBoundsAndRU(t, lang, "InspectDrawer", m.View(), vp[0], vp[1])
			m.ShowDrawer = false
		}

		// 4. Test CreditModal SBLOC [S]/[W] + Cyrillic parity ('ы' -> 's', 'ц' -> 'w').
		_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		m.OpenCreditModal()
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'ы'}}) // Cyrillic 'ы' == 's' (Draw SBLOC)
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdDrawSBLOC {
			t.Fatalf("[%s] expected Cyrillic 'ы' to trigger CmdDrawSBLOC preview, got %+v (notice=%q)", lang, m.ActivePreview, m.CreditNotice)
		}
		m.ActivePreview = nil
		m.PendingCmd = nil

		m.OpenCreditModal()
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'ц'}}) // Cyrillic 'ц' == 'w' (Repay SBLOC)
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdRepaySBLOC {
			t.Fatalf("[%s] expected Cyrillic 'ц' to trigger CmdRepaySBLOC preview, got %+v (notice=%q)", lang, m.ActivePreview, m.CreditNotice)
		}
		m.ActivePreview = nil
		m.PendingCmd = nil

		// 5. Estate Modal 10-row controls + Minimize/Reopen persistence.
		m.OpenEstateModal()
		m.EstateModalCursor = 0
		for range len(estatePresetCycle) {
			_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
			if estatePresetCycle[m.EstatePresetIdx].id == modern.WillPresetCharityLegacy {
				break
			}
		}
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSetWill {
			t.Fatalf("[%s] expected charity_legacy will preview, got %+v", lang, m.ActivePreview)
		}
		m.ActivePreview = nil
		m.PendingCmd = nil

		m.OpenEstateModal()
		m.EstateModalCursor = 7
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
		savedTrustIdx := m.EstateChildTrustIdx
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown}) // Row 8: Charity
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
		savedCauseIdx := m.EstateCharityCauseIdx
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab}) // Minimize
		if m.HasModal("estate") || len(m.MinimizedModals) == 0 {
			t.Fatalf("[%s] expected EstateModal minimized on Tab", lang)
		}
		m.ReopenMinimizedModal(0)
		if !m.HasModal("estate") || m.EstateModalCursor != 8 || m.EstateChildTrustIdx != savedTrustIdx || m.EstateCharityCauseIdx != savedCauseIdx {
			t.Fatalf("[%s] minimized EstateModal state not restored accurately", lang)
		}

		// Trigger Row 7 Child Trust, Row 8 Charity, Row 9 Foundation Previews.
		m.EstateModalCursor = 7
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdCreateChildTrust {
			t.Fatalf("[%s] expected CmdCreateChildTrust preview on row 7, got %+v (notice=%q)", lang, m.ActivePreview, m.EstateNotice)
		}
		m.ActivePreview, m.PendingCmd = nil, nil

		m.OpenEstateModal()
		m.EstateModalCursor = 8
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdDonateCharity {
			t.Fatalf("[%s] expected CmdDonateCharity preview on row 8, got %+v", lang, m.ActivePreview)
		}
		m.ActivePreview, m.PendingCmd = nil, nil

		m.OpenEstateModal()
		m.EstateModalCursor = 9
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdCreateFoundation {
			t.Fatalf("[%s] expected CmdCreateFoundation preview on row 9, got %+v", lang, m.ActivePreview)
		}
		m.ActivePreview, m.PendingCmd = nil, nil

		// 6. Pro Markets [N]/[U]/[G] + Cyrillic 'т'/'г'/'п' parity.
		m.ActiveTab = TabMarkets
		m.ProMarketsMode = true
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'т'}}) // 'т' -> 'n'
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'г'}}) // 'г' -> 'u' (Invest Angel)
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdInvestAngel {
			t.Fatalf("[%s] expected Cyrillic 'г' ('u') to preview CmdInvestAngel, got %+v (status=%q)", lang, m.ActivePreview, m.StatusMsg)
		}
		m.ActivePreview, m.PendingCmd = nil, nil

		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'п'}}) // 'п' -> 'g' (Commit LP)
		if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdCommitLPFund {
			t.Fatalf("[%s] expected Cyrillic 'п' ('g') to preview CmdCommitLPFund, got %+v (status=%q)", lang, m.ActivePreview, m.StatusMsg)
		}
		m.ActivePreview, m.PendingCmd = nil, nil
	}
}
