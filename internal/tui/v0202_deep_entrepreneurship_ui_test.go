package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func TestV0202DeepEntrepreneurshipUIControlsDrawerAndIPO(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(202629, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       34,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   8_000_000_000,
		StartingEducation: 94,
		BiologicalSex:     modern.BioSexFemale,
		GenderIdentity:    modern.GenderWoman,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Add eligible co-founder contact & rival target firm so all 4 hotkeys are live on TabBusiness.
	cof := ws.Entities.Add(kernel.Entity{
		Kind:    kernel.KindPerson,
		DefID:   "modern:person:npc",
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Alex Chen"), "ru": kernel.StrParam("Алекс Чен")}),
		Alive:   true,
	})
	_ = kernel.SetComponent(cof, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Alex Chen", FullNameRU: "Алекс Чен",
		AgeYears: 32, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: cof.ID, Kind: kernel.RelColleague, Strength: 75})

	rival := ws.Entities.Add(kernel.Entity{
		Kind:    kernel.KindFirm,
		DefID:   "modern:firm:rival",
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Beta Systems"), "ru": kernel.StrParam("Бета Системс")}),
		Alive:   true,
	})
	_ = ws.Ledger.Mint(0, rival.ID, "usd", 50_000_000, "cash")
	_ = kernel.SetComponent(rival, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "usd",
		Headcount: 14, PlayerOwned: false, Productivity: 1.2, MarketShare: 0.06,
		TrailingEBITDA: []kernel.Amount{2_000_000, 2_100_000, 2_200_000},
	})

	biz := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindBusiness,
		DefID:     "modern:business:tech",
		NameRef:   kernel.NewTextRef("modern.business.name", map[string]kernel.ParamValue{"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector.tech", nil)), "City": kernel.EntityParam(pc.ResidenceCityID)}),
		CreatedAt: 1,
		Alive:     true,
	})
	_ = ws.Ledger.Mint(0, biz.ID, "usd", 2_500_000_000, "seed")
	_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "usd",
		Headcount: 160, PlayerOwned: true, HasGM: true, Productivity: 2.0, MarketShare: 0.28,
		Archetype:            modern.BizArchetypeSaaSDigital,
		MonthlyRevenue:       1_200_000_000,
		TrailingEBITDA:       []kernel.Amount{650_000_000, 680_000_000, 700_000_000},
		PositiveEBITDAStreak: 24,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

	// 1. humanCommandTitle EN/RU parity for all 4 v0.20.2 commands.
	for _, cmd := range []string{
		sim.CmdRecruitCofounder,
		sim.CmdRaiseFundingRound,
		sim.CmdAcquireFirm,
		sim.CmdTakeCompanyPublic,
	} {
		enT := humanCommandTitle(cmd, false)
		ruT := humanCommandTitle(cmd, true)
		if enT == "" || ruT == "" || enT == cmd || ruT == cmd || enT == ruT {
			t.Fatalf("invalid localized command titles for %s: en=%q ru=%q", cmd, enT, ruT)
		}
	}

	keyMsg := func(r rune) tea.KeyMsg {
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
	}

	m := NewModel(eng, Options{Lang: "en", Width: 120, Height: 36})
	_ = m.Init()
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.ActiveTab = TabBusiness
	m.MoneySubTab = 1
	m.BizFocusLaunch = false
	m.BizCursor = 0

	// 2. Test k/u/b/o + Cyrillic л/г/и/щ hotkeys on TabBusiness open the exact preview modals.
	hotkeyChecks := []struct {
		enKey, ruKey rune
		wantCmd      string
	}{
		{'k', 'л', sim.CmdRecruitCofounder},
		{'u', 'г', sim.CmdRaiseFundingRound},
		{'b', 'и', sim.CmdAcquireFirm},
		{'o', 'щ', sim.CmdTakeCompanyPublic},
	}
	for _, hk := range hotkeyChecks {
		m.Update(keyMsg(hk.enKey))
		if m.ActivePreview == nil || m.ActivePreview.CommandType != hk.wantCmd {
			t.Fatalf("expected EN key %q -> %s preview, got %+v", hk.enKey, hk.wantCmd, m.ActivePreview)
		}
		m.ActivePreview = nil
		m.PendingCmd = nil

		m.Update(keyMsg(hk.ruKey))
		if m.ActivePreview == nil || m.ActivePreview.CommandType != hk.wantCmd {
			t.Fatalf("expected RU key %q -> %s preview, got %+v", hk.ruKey, hk.wantCmd, m.ActivePreview)
		}
		m.ActivePreview = nil
		m.PendingCmd = nil
	}

	// Recruit co-founder and raise Seed round while company remains private so Drawer renders multi-holder CapTable.
	cofRaw, _ := sim.MarshalPayload(sim.RecruitCofounderPayload{BusinessID: biz.ID, PersonID: cof.ID, EquityBps: 2000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRecruitCofounder, Payload: cofRaw}); err != nil {
		t.Fatalf("RecruitCofounder: %v", err)
	}
	seedRaw, _ := sim.MarshalPayload(sim.RaiseFundingRoundPayload{BusinessID: biz.ID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRaiseFundingRound, Payload: seedRaw}); err != nil {
		t.Fatalf("RaiseFundingRound: %v", err)
	}

	// 3. Inspect Drawer shows CapTable + Profit Streak without duplicate labels across 120x36 & 80x24 EN/RU while private.
	m.ActiveTab = TabBusiness
	m.MoneySubTab = 1
	m.BizFocusLaunch = false
	m.BizCursor = 0
	m.ShowDrawer = true

	viewports := [][2]int{{120, 36}, {80, 24}}
	for _, vp := range viewports {
		m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			frame := m.View()
			lines := strings.Split(frame, "\n")
			if len(lines) > vp[1] {
				t.Fatalf("v0202_biz/%s_%dx%d height overflow %d > %d", lang, vp[0], vp[1], len(lines), vp[1])
			}
			for i, ln := range lines {
				if w := ansi.StringWidth(ln); w > vp[0] {
					t.Fatalf("v0202_biz/%s_%dx%d line %d width overflow %d > %d (%q)", lang, vp[0], vp[1], i+1, w, vp[0], ansi.Strip(ln))
				}
			}
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "[missing:") || strings.Contains(plain, "{{") {
				t.Fatalf("[%s %dx%d] L10n leak detected in Business+Drawer:\n%s", lang, vp[0], vp[1], plain)
			}
			if vp[0] == 120 && !strings.Contains(plain, "%") {
				t.Fatalf("[%s %dx%d] expected CapTable equity %% in Business Drawer:\n%s", lang, vp[0], vp[1], plain)
			}
			if lang == "ru" && strings.Count(plain, "Прибыль подряд") > 1 {
				t.Fatalf("expected single Profit Streak row in RU drawer, found duplicate:\n%s", plain)
			}
		}
	}

	// Clear investor lockup on CapTable to test immediate IPO transition and Markets UI rendering.
	fcUnlock, _, _ := kernel.GetComponent[modern.FirmComponent](biz, eng.Components, modern.CompFirm)
	fcUnlock.InvestorLockUntil = 0
	for i := range fcUnlock.CapTable {
		fcUnlock.CapTable[i].LockupUntil = 0
	}
	_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, fcUnlock)

	ipoRaw, _ := sim.MarshalPayload(sim.TakeCompanyPublicPayload{BusinessID: biz.ID, SecondarySellPct: 10})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeCompanyPublic, Payload: ipoRaw}); err != nil {
		t.Fatalf("TakeCompanyPublic: %v", err)
	}

	// 4. TabMarkets shows player IPO listing at row 0 even with 48 sector indices, AND easyInvestCommandWithBudget skips IsCompanyListing!
	m.ActiveTab = TabMarkets
	m.MoneySubTab = 0
	m.MarketCursor = 0
	m.ShowDrawer = true

	mkts := eng.QueryMarkets("en", 0, 0)
	if len(mkts.Equities) <= 48 || !mkts.Equities[0].IsCompanyListing {
		t.Fatalf("expected player IPO market at Equities[0] beyond 48 indices, got len=%d first=%+v", len(mkts.Equities), mkts.Equities[0])
	}
	invCmd, ok := m.easyInvestCommandWithBudget(0, mkts, 0)
	if !ok {
		t.Fatal("expected easyInvestCommandWithBudget(0) to find a non-IPO equity index")
	}
	if strings.Contains(string(invCmd.Payload), fmt.Sprintf("%d", mkts.Equities[0].MarketID)) {
		t.Fatalf("expected easyInvestCommandWithBudget(0) to skip IsCompanyListing market %d, got payload %s", mkts.Equities[0].MarketID, string(invCmd.Payload))
	}

	for _, vp := range viewports {
		m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			frame := m.View()
			lines := strings.Split(frame, "\n")
			if len(lines) > vp[1] {
				t.Fatalf("v0202_mkt/%s_%dx%d height overflow %d > %d", lang, vp[0], vp[1], len(lines), vp[1])
			}
			for i, ln := range lines {
				if w := ansi.StringWidth(ln); w > vp[0] {
					t.Fatalf("v0202_mkt/%s_%dx%d line %d width overflow %d > %d (%q)", lang, vp[0], vp[1], i+1, w, vp[0], ansi.Strip(ln))
				}
			}
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "[missing:") || strings.Contains(plain, "{{") {
				t.Fatalf("[%s %dx%d] L10n leak detected in Markets+IPO Drawer:\n%s", lang, vp[0], vp[1], plain)
			}
			if vp[0] == 120 && !strings.Contains(plain, mkts.Equities[0].Ticker) {
				t.Fatalf("[%s %dx%d] expected IPO ticker %q in Markets view/drawer:\n%s", lang, vp[0], vp[1], mkts.Equities[0].Ticker, plain)
			}
		}
	}
}
