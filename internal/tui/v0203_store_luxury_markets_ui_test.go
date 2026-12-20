package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV0203StoreLuxuryMarketsAndCDUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20310, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     34,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 6_000_000_000, // $60M
		BiologicalSex:   modern.BioSexMale,
		GenderIdentity:  modern.GenderMan,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Purchase appreciating collectible, age it 24m, add offshore balance + CD.
	rawWatch, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "tourbillon_watch"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawWatch}); err != nil {
		t.Fatalf("buy tourbillon_watch: %v", err)
	}
	for _, own := range eng.QueryItems("en").OwnedItems {
		if own.DefID == "tourbillon_watch" {
			ent := ws.Entities.Get(own.EntityID)
			ic, _, _ := kernel.GetComponent[modern.ItemComponent](ent, eng.Components, modern.CompItem)
			ic.AcquiredTick = ws.Clock.Tick - 36
			_ = kernel.SetComponent(ent, eng.Components, modern.CompItem, ic)
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.OffshoreBalanceUSD = 100_000_000 // $1M
	pc.OffshoreJurisdiction = "SGP"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	keyRune := func(r rune) tea.KeyMsg {
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
	}

	// 1. Ultra-luxury 6th store aisle + appreciation badges in store & drawer (EN & RU).
	m.ActiveTab = TabItems
	m.ItemsFocusCatalog = false
	m.ItemOwnedCursor = 0
	for i := 0; i < 6; i++ {
		m.Update(keyRune('a'))
	}
	if m.ItemAisleFilter != "ultra_luxury" {
		t.Fatalf("expected 6th aisle filter ultra_luxury, got %q", m.ItemAisleFilter)
	}
	ultraCat := m.filteredStoreCatalog(eng.QueryItems("en"))
	for i, c := range ultraCat {
		if c.AppreciationPerMonth > 0 {
			m.ItemCatalogCursor = i
			break
		}
	}
	m.ShowDrawer = true
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		plain := ansi.Strip(m.RenderFrame())
		if !strings.Contains(plain, "+") || !strings.Contains(plain, "%") {
			t.Fatalf("expected appreciation %% badge in [%s] ultra_luxury frame:\n%s", lang, plain)
		}
		for _, rawSlot := range []string{"wine_cellar", "collector_car", "marine_vessel", "luxury_watch", "home_gym"} {
			if strings.Contains(plain, rawSlot) {
				t.Fatalf("raw slot %q leaked in [%s] store frame", rawSlot, lang)
			}
		}
	}
	m.ItemsFocusCatalog = true
	m.Lang = "en"
	if catFrame := ansi.Strip(m.RenderFrame()); !strings.Contains(catFrame, "%/mo") {
		t.Fatalf("expected %%/mo in appreciating catalog drawer:\n%s", catFrame)
	}
	m.ShowDrawer = false

	// 2. Easy Investing: dynamic market count (no "36 indices"), diversified Index ETF buy, fractional [S] sell.
	m.ActiveTab = TabMarkets
	m.ProMarketsMode = false
	mktsInit := eng.QueryMarkets("en", 0, 0)
	easyEN := ansi.Strip(m.RenderFrame())
	wantCountBtn := fmt.Sprintf("(%d Markets)", len(mktsInit.Equities))
	wantAllPrefix := fmt.Sprintf("all %d", len(mktsInit.Equities))
	if strings.Contains(easyEN, "36 indices") || !strings.Contains(easyEN, wantCountBtn) || !strings.Contains(easyEN, wantAllPrefix) {
		t.Fatalf("expected dynamic count %q & %q in Easy Investing:\n%s", wantCountBtn, wantAllPrefix, easyEN)
	}
	m.Lang = "ru"
	easyRU := ansi.Strip(m.RenderFrame())
	wantRUAll := fmt.Sprintf("всем %d", len(mktsInit.Equities))
	if strings.Contains(easyRU, "36 индекс") || !strings.Contains(easyRU, wantRUAll) {
		t.Fatalf("expected dynamic count %q in RU Easy Investing:\n%s", wantRUAll, easyRU)
	}
	m.Lang = "en"

	// Fund 2 (Balanced Local Index Fund) picks World All-Cap Index ETF when available.
	m.EasyMarketCursor = 1
	envFund, okFund := m.easyInvestCommand(1, mktsInit)
	if !okFund || envFund.Type != sim.CmdBuyAsset {
		t.Fatalf("expected balanced index fund command, got ok=%v env=%+v", okFund, envFund)
	}
	// Verify fractional [S] sell queues Millis for < 1.000 share holdings.
	var wrldID kernel.EntityID
	for _, eq := range mktsInit.Equities {
		if eq.SectorID == "etf_world" {
			wrldID = eq.MarketID
			break
		}
	}
	rawFrac, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: wrldID, Millis: 250})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawFrac}); err != nil {
		t.Fatalf("buy 0.250 ETF: %v", err)
	}
	m.ActivePreview = nil
	m.PendingCmd = nil
	_, _ = m.handleMarketsKey("s")
	if !m.HasModal("liquidation") {
		t.Fatalf("expected [S] on 0.250 fractional ETF to open LiquidationModal, status=%q", m.StatusMsg)
	}
	_, _ = m.handleLiquidationModalKey("1")
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSellAsset {
		t.Fatalf("expected [1] in LiquidationModal on 0.250 fractional ETF to preview CmdSellAsset, got %+v (status=%q)", m.ActivePreview, m.StatusMsg)
	}
	m.ActivePreview = nil
	m.PendingCmd = nil

	// 3. Pro Markets: global non-yielding drawer, CD [K]/[D]/[R] hotkeys (EN + Cyrillic ЙЦУКЕН), Offshore yield display.
	m.ProMarketsMode = true
	// Cycle CD tenor with 'k' and Cyrillic 'л'.
	if m.selectedCDTenor() != 12 {
		t.Fatalf("expected default CD tenor 12m, got %d", m.selectedCDTenor())
	}
	m.Update(keyRune('k'))
	if m.selectedCDTenor() != 36 {
		t.Fatalf("expected 'k' to cycle CD tenor to 36m, got %d", m.selectedCDTenor())
	}
	m.Update(keyRune('л')) // Cyrillic ЙЦУКЕН for 'k'
	if m.selectedCDTenor() != 3 {
		t.Fatalf("expected Cyrillic 'л' to cycle CD tenor to 3m, got %d", m.selectedCDTenor())
	}
	// Open CD preview via 'd' & Cyrillic 'в', then confirm and verify panel rendering.
	m.Update(keyRune('в')) // Cyrillic 'd'
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdOpenCD {
		t.Fatalf("expected Cyrillic 'в' to preview CmdOpenCD, got %+v", m.ActivePreview)
	}
	if _, err := eng.Apply(*m.PendingCmd); err != nil {
		t.Fatalf("apply CmdOpenCD: %v", err)
	}
	m.ActivePreview = nil
	m.PendingCmd = nil

	// Focus global Gold/Crypto market and verify CD/Offshore in wide view (ShowDrawer=false),
	// then open Drawer (ShowDrawer=true) to verify Global + No dividend in RU/EN.
	mktsAfterCD := eng.QueryMarkets("en", 0, 0)
	for i, eq := range mktsAfterCD.Equities {
		if eq.SectorID == "gold" {
			m.MarketCursor = i
			break
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		m.ShowDrawer = false
		wideFrame := ansi.Strip(m.RenderFrame())
		wantCD := "Fixed-Term Deposits"
		wantOffshore := "Offshore Banking"
		if lang == "ru" {
			wantCD = "Срочные вклады"
			wantOffshore = "Офшорный банкинг"
		}
		if !strings.Contains(wideFrame, wantCD) || !strings.Contains(wideFrame, wantOffshore) {
			t.Fatalf("missing [%s] CD/Offshore text in wide Markets view:\n%s", lang, wideFrame)
		}

		m.ShowDrawer = true
		drawerFrame := ansi.Strip(m.RenderFrame())
		wantCountry := "Country: Global"
		wantNoDiv := "No dividend"
		if lang == "ru" {
			wantCountry = "Страна: Глобальный"
			wantNoDiv = "Без дивидендов"
		}
		if !strings.Contains(drawerFrame, wantCountry) || !strings.Contains(drawerFrame, wantNoDiv) {
			t.Fatalf("missing [%s] Global/No-dividend drawer text:\n%s", lang, drawerFrame)
		}
	}
	m.ShowDrawer = false
	m.Lang = "en"

	// Redeem CD via 'r' / Cyrillic 'к'.
	m.Update(keyRune('к'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdRedeemCD {
		t.Fatalf("expected Cyrillic 'к' to preview CmdRedeemCD, got %+v", m.ActivePreview)
	}
	m.ActivePreview = nil
	m.PendingCmd = nil

	// 4. nextLifestyle cycles through LifestyleUltra & humanCommandTitle maps CD commands in EN & RU.
	if nextLifestyle(modern.LifestyleLuxury) != modern.LifestyleUltra || nextLifestyle(modern.LifestyleUltra) != modern.LifestyleFrugal {
		t.Fatalf("unexpected nextLifestyle cycle: luxury->%q, ultra->%q", nextLifestyle(modern.LifestyleLuxury), nextLifestyle(modern.LifestyleUltra))
	}
	for _, cmd := range []string{sim.CmdOpenCD, sim.CmdRedeemCD} {
		enTitle := humanCommandTitle(cmd, false)
		ruTitle := humanCommandTitle(cmd, true)
		if enTitle == "" || ruTitle == "" || enTitle == ruTitle || enTitle == cmd || ruTitle == cmd {
			t.Fatalf("unexpected humanCommandTitle(%q): en=%q ru=%q", cmd, enTitle, ruTitle)
		}
	}
	// 5. Social scroll preservation when toggling language EN -> RU with selected Memorial row.
	socPre := eng.QuerySocial("en")
	if len(socPre.Contacts) > 0 {
		if deadEnt := eng.State.Entities.Get(socPre.Contacts[0].PersonID); deadEnt != nil {
			deadEnt.Alive = false
		}
		socMem := eng.QuerySocial("en")
		m.ActiveTab = TabSocial
		m.SocialCursor = len(socMem.Contacts) + len(socMem.Peers)
		m.Lang = "en"
		if enSoc := ansi.Strip(m.RenderFrame()); !strings.Contains(enSoc, "Memorial") {
			t.Fatalf("expected Memorial heading in EN social frame:\n%s", enSoc)
		}
		m.Lang = "ru"
		if ruSoc := ansi.Strip(m.RenderFrame()); !strings.Contains(ruSoc, "Память") {
			t.Fatalf("expected Память heading preserved on EN->RU toggle:\n%s", ruSoc)
		}
	}
}
