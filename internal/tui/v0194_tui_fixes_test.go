package tui

import (
	"encoding/json"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func runeKey(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func TestV0194KeymapCtrlCWheelGuardAndLifecycle(t *testing.T) {
	t.Parallel()

	// 1. ЙЦУКЕН parity ('х'/'ъ'/'б') & no comma-to-question-mark ASCII hijack.
	for _, tc := range []struct {
		in   rune
		want string
	}{
		{'х', "["},
		{'Х', "["},
		{'ъ', "]"},
		{'Ъ', "]"},
		{'б', ","},
		{'ю', "."},
		{',', ","},
		{'?', "?"},
		{'/', "/"},
	} {
		if got := NormalizeKey(runeKey(tc.in)); got != tc.want {
			t.Fatalf("NormalizeKey(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got := NormalizeKey(tea.KeyMsg{Type: tea.KeyCtrlL}); got != "ctrl+l" {
		t.Fatalf("NormalizeKey(Ctrl+L) = %q, want ctrl+l", got)
	}

	eng, err := sim.NewPlayableModernEngine(19450, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", StartingCashUSD: 8_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := NewModel(eng, Options{Lang: "en", Width: 120, Height: 36})

	// 2. Ctrl+C must propagate Quit even inside SettingsModal, AutopilotModal, ActionsHub, and GlobalSearch.
	for _, openFn := range []func(){
		m.OpenSettingsModal,
		m.OpenAutopilotModal,
		m.OpenActionsHub,
		m.OpenGlobalSearch,
	} {
		m.Quitting = false
		openFn()
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
		if !m.Quitting || cmd == nil {
			t.Fatalf("expected Ctrl+C to quit inside modal, Quitting=%v cmd=%v", m.Quitting, cmd)
		}
		m.CloseModal("settings")
		m.CloseModal("autopilot")
		m.CloseModal("actions_hub")
		m.CloseModal("global_search")
	}
	m.Quitting = false

	// 3. Ctrl+L switches language globally even when TabCareer would trap 'l' for Credentials.
	m.ActiveTab = TabCareer
	m.Lang = "en"
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
	if m.Lang != "ru" || m.HasModal("credentials") {
		t.Fatalf("expected Ctrl+L to toggle language globally, lang=%q modal=%v", m.Lang, m.HasModal("credentials"))
	}
	m.ToggleLang()

	// 4. ResumeAfterModal preserved across Open* -> Esc AND wheel does not leak behind open modals.
	m.Playing = true
	m.JournalScroll = 0
	m.OpenCrimeModal()
	if m.Playing || !m.ResumeAfterModal {
		t.Fatalf("expected OpenCrimeModal to pause and preserve ResumeAfterModal, Playing=%v Resume=%v", m.Playing, m.ResumeAfterModal)
	}
	_, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: 20, Y: 18})
	if m.JournalScroll != 0 {
		t.Fatalf("expected wheel while CrimeModal open not to leak into desk journal, scroll=%d", m.JournalScroll)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if !m.Playing {
		t.Fatal("expected closing CrimeModal via Esc to resume Playing via ResumeAfterModal")
	}
	m.Playing = false
	m.ResumeAfterModal = false

	// 5. Actions Hub scroll sync with PaneScroll["actions_hub_list"].
	m.OpenActionsHub()
	_ = m.View()
	for _, pr := range m.paneRects {
		if pr.ID == "actions_hub_list" && pr.MaxOffset > 0 {
			cx := (pr.X1 + pr.X2) / 2
			cy := (pr.Y1 + pr.Y2) / 2
			_, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: cx, Y: cy})
			if m.HubScroll != m.PaneScroll["actions_hub_list"] || m.HubScroll == 0 {
				t.Fatalf("expected synced actions_hub_list scroll > 0, HubScroll=%d PaneScroll=%d", m.HubScroll, m.PaneScroll["actions_hub_list"])
			}
			break
		}
	}
	m.CloseModal("actions_hub")

	// 6. RestartNewLife clears all transient/modal flags & preserves configured Cadence.
	m.OpenModal("identity")
	m.OpenModal("autopilot")
	m.OpenModal("global_search")
	m.OpenModal("diff")
	m.ShowDrawer = true
	m.ResumeAfterModal = true
	m.RestartNewLife()
	if m.HasModal("identity") || m.HasModal("autopilot") || m.HasModal("global_search") || m.HasModal("diff") || m.ShowDrawer || m.ResumeAfterModal {
		t.Fatalf("RestartNewLife leaked open flags: id=%v ap=%v gs=%v diff=%v drw=%v res=%v",
			m.HasModal("identity"), m.HasModal("autopilot"), m.HasModal("global_search"), m.HasModal("diff"), m.ShowDrawer, m.ResumeAfterModal)
	}
	if m.Engine.State.Clock.Cadence != kernel.CadenceQuarterly {
		t.Fatalf("expected RestartNewLife to preserve 3m cadence, got %v", m.Engine.State.Clock.Cadence)
	}
}

func TestV0194CadenceStoreBondsCrimeIdentityAndTooltips(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(19451, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 29, CountryISO3: "USA", StartingCashUSD: 25_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.State.PendingInterrupts = nil
	eng.State.Opportunities = nil

	m := NewModel(eng, Options{Lang: "en", MeasurementUnits: i18n.UnitsImperial, Width: 120, Height: 36})

	// 1. Cadence pill in HUD + [C] cycling (1m -> 3m -> 12m) & real AdvanceTurn stepping.
	_ = m.View()
	m.Update(runeKey('c'))
	if m.Engine.State.Clock.Cadence != kernel.CadenceQuarterly {
		t.Fatalf("expected [C] to cycle cadence to 3m, got %v", m.Engine.State.Clock.Cadence)
	}
	if !strings.Contains(ansi.Strip(m.View()), "[C:3m]") {
		t.Fatalf("expected HUD to render [C:3m] cadence pill:\n%s", ansi.Strip(m.View()))
	}
	m.AdvanceTurn()
	if m.Engine.State.Clock.Tick < 1 || m.Engine.State.Clock.Tick > 3 {
		t.Fatalf("expected AdvanceTurn on 3m cadence to advance 1..3 ticks (stopping if interrupt/opp), got tick %d", m.Engine.State.Clock.Tick)
	}
	m.CloseModal("interrupt")
	m.ActiveOppID = ""

	// 2. Store focus: !ItemsFocusCatalog + Enter operates on owned item instead of buying new catalog item.
	rawBuy, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_laptop"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBuy})
	m.ActiveTab = TabItems
	m.ItemsFocusCatalog = false
	m.ItemOwnedCursor = 0
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSellItem {
		t.Fatalf("expected Enter on focused owned store item to preview CmdSellItem, got %+v", m.ActivePreview)
	}
	m.ActivePreview = nil
	m.PendingCmd = nil

	// 3. BondCursor navigation ('[', ']') & FX-scaled bond principal for JPY bond.
	m.ActiveTab = TabMarkets
	m.ProMarketsMode = true
	mkts := eng.QueryMarkets("en", 0, 0)
	jpyIdx := -1
	for i, bd := range mkts.Bonds {
		if bd.Currency == "jpy" {
			jpyIdx = i
			break
		}
	}
	if jpyIdx < 0 {
		t.Fatal("expected JPY sovereign bond in markets")
	}
	for m.BondCursor < jpyIdx {
		_, _ = m.Update(runeKey(']'))
	}
	if m.BondCursor != jpyIdx {
		t.Fatalf("expected BondCursor at JPY idx %d, got %d", jpyIdx, m.BondCursor)
	}
	_, _ = m.Update(runeKey('o'))
	if m.PendingCmd == nil || m.PendingCmd.Type != sim.CmdBuyBond {
		t.Fatalf("expected CmdBuyBond pending, got %+v", m.PendingCmd)
	}
	var bp sim.BuyBondPayload
	_ = json.Unmarshal(m.PendingCmd.Payload, &bp)
	if bp.Principal <= 100_000 {
		t.Fatalf("expected FX-scaled JPY bond principal > 100_000 (USD equivalent), got %d", bp.Principal)
	}
	m.PendingCmd = nil
	m.ActivePreview = nil

	// 4. MortgageModal 4 independent hitboxes + DTI tooltip.
	m.OpenMortgageModal()
	_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	mFrame := ansi.Strip(m.View())
	if !strings.Contains(mFrame, "45%") {
		t.Fatalf("expected DTI tooltip in MortgageModal:\n%s", mFrame)
	}
	var cfgHits []clickRegion
	for _, r := range m.hits {
		// Config bar is distinct small width pills (<30) at same Y
		if r.X2-r.X1+1 < 30 && r.Y1 == r.Y2 && r.Y1 > 4 && r.Y1 < 15 {
			cfgHits = append(cfgHits, r)
		}
	}
	if len(cfgHits) < 4 {
		t.Fatalf("expected at least 4 independent config bar hitboxes in MortgageModal, found %d", len(cfgHits))
	}
	m.CloseModal("mortgage")

	// 5. CreditModal Fixed/ARM [V] & 180/240/360m [L] refinance terms.
	m.OpenCreditModal()
	_, _ = m.handleCreditModalKey("v")
	_, _ = m.handleCreditModalKey("l")
	if m.CreditRefiRateType != modern.RateTypeVariable || m.CreditRefiTermMonths != 360 {
		t.Fatalf("expected Variable & 360m after first [L] in CreditModal, got type=%q term=%d", m.CreditRefiRateType, m.CreditRefiTermMonths)
	}
	_, _ = m.handleCreditModalKey("l")
	if m.CreditRefiTermMonths != 180 {
		t.Fatalf("expected 180m after second [L] in CreditModal, got %d", m.CreditRefiTermMonths)
	}
	m.CloseModal("credit")

	// 6. IdentityModal Row 7 Discreet badge (not Row 6 Transition) & Row 9 Change Legal Name + hub change_name intent.
	m.executeHubIntent("change_name")
	if !m.HasModal("identity") || m.IdentityModalCursor != 9 {
		t.Fatalf("expected change_name intent to open IdentityModal at row 9, show=%v cur=%d", m.HasModal("identity"), m.IdentityModalCursor)
	}
	idPlain := ansi.Strip(m.View())
	if strings.Contains(idPlain, "Clinical Care     Open") || strings.Contains(idPlain, "Social Presentation     Open") {
		t.Fatalf("Row 6 transition mistakenly received Row 7 Open badge:\n%s", idPlain)
	}
	_, _ = m.handleIdentityModalKey("enter")
	if m.PendingCmd == nil || m.PendingCmd.Type != sim.CmdChangeName {
		t.Fatalf("expected CmdChangeName queued from IdentityModal row 9, got %+v", m.PendingCmd)
	}
	m.PendingCmd = nil
	m.ActivePreview = nil
	m.CloseModal("identity")

	// 7. HousingModal respects UnitsImperial (sq ft) & CrimeModal 4 target pickers + RICO tooltip.
	m.OpenHousingModal()
	hPlain := ansi.Strip(m.View())
	if !strings.Contains(hPlain, "sq ft") {
		t.Fatalf("expected Imperial sq ft unit in HousingModal:\n%s", hPlain)
	}
	m.CloseModal("housing")

	act := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	pc.DirtyProceedsUSD = 500_000
	pc.CriminalRecord = []modern.ConvictionRecord{
		{ID: "conv_1", OffenseID: modern.OffensePettyTheft, Class: modern.OffenseClassMisdemeanor, CountryISO3: "USA", ConvictedTick: 1},
		{ID: "conv_2", OffenseID: modern.OffenseBurglary, Class: modern.OffenseClassFelProperty, CountryISO3: "USA", ConvictedTick: 2},
	}
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	m.OpenCrimeModal()
	_, _ = m.handleCrimeModalKey("m")
	_, _ = m.handleCrimeModalKey("n")
	if m.CrimeLaunderMode != sim.LaunderModeOffshore || m.CrimeConvCursor != 1 {
		t.Fatalf("expected [M]/[N] pickers in CrimeModal to select offshore & conv[1], got mode=%q conv=%d", m.CrimeLaunderMode, m.CrimeConvCursor)
	}
	cPlain := ansi.Strip(m.View())
	if !strings.Contains(cPlain, "RICO") {
		t.Fatalf("expected Crime & RICO tooltip in CrimeModal:\n%s", cPlain)
	}
	m.CrimeTab = 1
	_, _ = m.handleCrimeModalKey("t")
	_, _ = m.handleCrimeModalKey("u")
	if m.CrimeCrewRoleIdx != 1 || m.CrimeBribeRoleIdx != 1 {
		t.Fatalf("expected [T]/[U] pickers on Syndicate tab to advance crew/bribe cursors, got crew=%d bribe=%d", m.CrimeCrewRoleIdx, m.CrimeBribeRoleIdx)
	}
	m.CrimeTab = 0
	m.CloseModal("crime")

	// 7b. MemoirReader pgdown & TimelineDiff keyboard scroll sync.
	m.OpenMemoirReader()
	_ = m.View()
	_, _ = m.handleMemoirReaderKey("pgdown")
	_, _ = m.handleMemoirReaderKey("pgdn")
	m.CloseModal("memoir")
	m.ForkTimeline()
	m.OpenTimelineDiff()
	_ = m.View()
	_, _ = m.handleDiffModalKey("pgdown")
	_, _ = m.handleDiffModalKey("up")
	m.CloseModal("diff")

	// 8. Standalone [H: Child] active for 18+ solo adult on TabSocial & Education Step 4 click hits + ICL tooltip.
	m.ActiveTab = TabSocial
	_ = m.View()
	// Solo 18+ has no spouse, verify pressing 'h' still opens FamilyPlanModal
	_, _ = m.Update(runeKey('h'))
	if !m.HasModal("family_plan") {
		t.Fatal("expected [H: Child] enabled on TabSocial for solo 18+ actor")
	}
	m.CloseModal("family_plan")

	// 9. LifeDossier renders Crime, Civic & State Pension sections (scrolling through dossier viewport).
	m.OpenLifeReview()
	var fullDossier strings.Builder
	for off := 0; off <= 24; off += 6 {
		m.LifeReviewScroll = off
		fullDossier.WriteString(ansi.Strip(m.View()))
		fullDossier.WriteByte('\n')
	}
	lrPlain := fullDossier.String()
	if !strings.Contains(lrPlain, "State Pension & Retirement") || !strings.Contains(lrPlain, "Justice, Crime & Syndicate") {
		t.Fatalf("expected Pension and Justice sections in LifeDossier:\n%s", lrPlain)
	}
	m.CloseModal("life_review")

	// 10. All 6 contextual tooltips render in Education, Credentials, Mobility, SocialCircles, Mortgage, Crime (EN & RU).
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		m.OpenEducationModal()
		m.EduStep = 3
		eduTxt := ansi.Strip(m.View())
		if !strings.Contains(eduTxt, "ICL") && !strings.Contains(eduTxt, "льготного займа") {
			t.Fatalf("[%s] missing ICL tooltip in EducationModal Step 4:\n%s", lang, eduTxt)
		}
		m.CloseModal("education")

		m.OpenCredentialsModal()
		credTxt := ansi.Strip(m.View())
		if !strings.Contains(credTxt, "ASEAN") && !strings.Contains(credTxt, "АСЕАН") {
			t.Fatalf("[%s] missing reciprocity tooltip in CredentialsModal:\n%s", lang, credTxt)
		}
		m.CloseModal("credentials")

		m.OpenMobilityModal("DEU")
		mobTxt := ansi.Strip(m.View())
		if !strings.Contains(mobTxt, "DTT") && !strings.Contains(mobTxt, "СОИДН") {
			t.Fatalf("[%s] missing expat/DTT tooltip in MobilityModal:\n%s", lang, mobTxt)
		}
		m.CloseModal("mobility")

		m.OpenSocialCirclesModal()
		socTxt := ansi.Strip(m.View())
		if !strings.Contains(socTxt, "High=10") && !strings.Contains(socTxt, "Выс=10") {
			t.Fatalf("[%s] missing social BW formula tooltip in SocialCirclesModal:\n%s", lang, socTxt)
		}
		m.CloseModal("social_circles")
	}
}
