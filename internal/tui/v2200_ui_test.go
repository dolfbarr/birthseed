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

func TestV2200FourTabCivicModalPartiesParliamentBudgetLegacyAndViewportMatrix(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(22090, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       44,
		CountryISO3:       "DEU",
		StartingCashUSD:   50_000_000,
		StartingEducation: 90,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:reputation"] = 82

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.CivicOffice = &modern.CivicOfficeState{
		CountryID: pc.ResidenceCountryID, CountryISO3: "DEU", CityID: pc.ResidenceCityID, Currency: "eur",
		Track: modern.CivicModeElectoral, Rung: 5, OfficeRole: modern.OfficeRoleHeadOfGov,
		TitleKey: "modern.civic.title.prime_minister", ApprovalRating: 64, PeakRung: 5, TermEndTick: ws.Clock.Tick + 36,
		PostOffice: &modern.PostOfficeState{
			Eligible: true, PeakOfficeRole: modern.OfficeRoleHeadOfGov,
			PensionActive: true, MonthlyPensionLocal: 400_000, SecurityDetailActive: true,
		},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	cc.Parties = modern.SeedCountryParties("DEU", modern.CivicTrackCPARM, false, 22090)
	cc.CoalitionDiameter = 0.65
	cc.ActiveBill = &modern.LegislativeBillState{
		ID: "bill_1", PolicyID: modern.CivicPolicyEduFunding, SponsorID: actor.ID,
		Stage: modern.BillStageFloorAmendment, SupportBps: 5600,
	}
	_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, cc)

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.OpenCivicModal()

	// Exercise all 4 tabs across EN & RU and all 3 mandatory viewports (120x36, 100x30, 80x24).
	for _, tabKey := range []rune{'1', '2', '3', '4'} {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{tabKey}})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
				m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
				frame := m.RenderFrame()
				plain := ansi.Strip(frame)
				if strings.Contains(plain, "[missing:") || strings.Contains(plain, "{{") {
					t.Fatalf("tab %c [%s %dx%d] unresolved i18n:\n%s", tabKey, lang, vp[0], vp[1], plain)
				}
				lines := strings.Split(plain, "\n")
				if len(lines) > vp[1] {
					t.Fatalf("tab %c [%s %dx%d] height overflow %d > %d", tabKey, lang, vp[0], vp[1], len(lines), vp[1])
				}
				for li, ln := range lines {
					if gw := ansi.StringWidth(ln); gw > vp[0] {
						t.Fatalf("tab %c [%s %dx%d] line %d width overflow %d > %d: %q", tabKey, lang, vp[0], vp[1], li, gw, vp[0], ln)
					}
				}
			}
		}
	}

	// Verify Enter on Tab 3 (Parties) and Tab 4 (Parliament & Legacy) + hotkeys 'e', 'f' open ActionPreview cleanly.
	for _, tabKey := range []rune{'3', '4'} {
		m.Lang = "en"
		m.OpenCivicModal()
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{tabKey}})
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if m.ActivePreview == nil {
			t.Fatalf("expected Enter on CivicModal tab %c to queue ActionPreview", tabKey)
		}
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	}
	for _, hk := range []rune{'e', 'f', 'r'} {
		m.OpenCivicModal()
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{hk}})
		if m.ActivePreview == nil {
			t.Fatalf("expected hotkey %q in CivicModal to queue ActionPreview", string(hk))
		}
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	}

	// Verify humanCommandTitle localization for all 12 v2.20.0 commands.
	for _, cmd := range []string{
		sim.CmdContestPrimary, sim.CmdFoundPoliticalParty, sim.CmdSetPartyPlatform, sim.CmdRecruitPartyCandidate,
		sim.CmdDraftLegislation, sim.CmdNegotiateAmendment, sim.CmdVetoLegislation, sim.CmdSetNationalBudget,
		sim.CmdCastElectionVote, sim.CmdPublishPoliticalMemoir, sim.CmdEstablishPresidentialFoundation, sim.CmdAcceptEnvoyMission,
	} {
		enT := humanCommandTitle(cmd, false)
		ruT := humanCommandTitle(cmd, true)
		if enT == "" || ruT == "" || enT == cmd || ruT == cmd || enT == ruT {
			t.Fatalf("invalid humanCommandTitle(%q): en=%q ru=%q", cmd, enT, ruT)
		}
	}
}
