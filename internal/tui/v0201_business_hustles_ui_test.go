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

func TestV0201BusinessArchetypeFranchisorAndDrawerParity(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20262, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       31,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   500_000_000,
		StartingEducation: 90,
		BiologicalSex:     modern.BioSexMale,
		GenderIdentity:    modern.GenderMan,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ActiveSideHustle = modern.SideHustleAcademicTutoring
	pc.SideHustleMonths = 14
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	biz := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindBusiness,
		DefID:     "modern:business:tech",
		NameRef:   kernel.NewTextRef("modern.business.name", map[string]kernel.ParamValue{"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector.tech", nil)), "City": kernel.EntityParam(pc.ResidenceCityID)}),
		CreatedAt: 1,
		Alive:     true,
	})
	_ = ws.Ledger.Mint(0, biz.ID, "usd", 25_000_000, "seed")
	_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "usd",
		Headcount: 32, PlayerOwned: true, HasGM: true, Productivity: 1.65, MarketShare: 0.22,
		Archetype: modern.BizArchetypeSaaSDigital, TrailingEBITDA: []kernel.Amount{1_500_000, 1_600_000, 1_700_000},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

	// 1. Command title parity checks.
	for _, cmd := range []string{sim.CmdLaunchFranchiseNetwork, sim.CmdIncorporateSideHustle} {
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

	// 2. Verify Desk renders adult side-hustle tenure suffix cleanly.
	deskView := ansi.Strip(m.View())
	if !strings.Contains(deskView, "(14m)") {
		t.Fatalf("expected Desk view to display side hustle tenure (14m), got:\n%s", deskView)
	}

	// 3. Switch to Business tab and cycle [A] & Cyrillic 'ф'.
	m.ActiveTab = TabBusiness
	m.MoneySubTab = 1
	arch0 := m.selectedBusinessArchetype()
	m.Update(keyMsg('a'))
	arch1 := m.selectedBusinessArchetype()
	if arch1 == arch0 {
		t.Fatalf("expected [A] to advance archetype from %q", arch0)
	}
	m.Update(keyMsg('ф')) // Cyrillic position -> 'a'
	arch2 := m.selectedBusinessArchetype()
	if arch2 == arch1 {
		t.Fatalf("expected Cyrillic 'ф' -> 'a' to advance archetype from %q", arch1)
	}

	// 4. Test [R] / Cyrillic 'к' launches Franchise Network preview modal and executes on turn advance.
	m.BizFocusLaunch = false
	m.BizCursor = 0
	m.Update(keyMsg('к')) // Cyrillic -> 'r'
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdLaunchFranchiseNetwork {
		t.Fatalf("expected Cyrillic 'к' -> 'r' to open LaunchFranchiseNetwork preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ActivePreview != nil {
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	}
	if len(m.DecisionQueue) == 0 {
		t.Fatal("expected LaunchFranchiseNetwork queued after confirming preview")
	}
	m.AdvanceTurn()
	for len(m.Engine.State.PendingInterrupts) > 0 {
		m.OpenModal("interrupt")
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	if bRows := m.Engine.QueryBusinesses("en"); len(bRows) == 0 || !bRows[0].FranchiseNetworkActive {
		t.Fatalf("expected FranchiseNetworkActive=true after execution, got %+v", bRows)
	}

	// 5. Render Business Tab & Inspect Drawer in EN/RU across 120x36 and 80x24 with geometry & L10n checks.
	m.ShowDrawer = true
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			frame := m.View()
			lines := strings.Split(frame, "\n")
			if len(lines) > vp[1] {
				t.Fatalf("v0201_biz/%s height overflow %d > %d", fmt.Sprintf("%s_%dx%d", lang, vp[0], vp[1]), len(lines), vp[1])
			}
			for i, ln := range lines {
				if w := ansi.StringWidth(ln); w > vp[0] {
					t.Fatalf("v0201_biz/%s line %d width overflow %d > %d (%q)", lang, i+1, w, vp[0], ansi.Strip(ln))
				}
			}
			plain := ansi.Strip(frame)
			if strings.Contains(plain, "[missing:") || strings.Contains(plain, "{{") {
				t.Fatalf("[%s %dx%d] L10n leak detected in Business+Drawer frame:\n%s", lang, vp[0], vp[1], plain)
			}
		}
	}
}
