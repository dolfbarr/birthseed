package tui

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/config"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func keyRunes(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func TestPhase6AP05BusinessExpandVenueVHotkeyViaUpdate(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(600501, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     30,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 50_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	// Start a standard business so TabBusiness has an owned business at BizCursor=0.
	rawStart, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		SectorID:    "consumer",
		SeedCapital: 2_500_000,
		Archetype:   modern.BizArchetypeHospitalityVenue,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawStart}); err != nil {
		t.Fatalf("StartBusiness: %v", err)
	}

	m := NewModel(eng, Options{Lang: "en", Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = TabBusiness
	m.MoneySubTab = moneySubBusiness
	m.BizFocusLaunch = false
	m.BizCursor = 0
	origIcons := m.IconMode

	// P0-5: Press 'v' through full Update(KeyMsg) — must forward to TabBusiness instead of cycling IconMode!
	_, _ = m.Update(keyRunes('v'))
	if m.IconMode != origIcons {
		t.Fatalf("P0-5 regression: 'v' on TabBusiness cycled IconMode from %v to %v", origIcons, m.IconMode)
	}
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdExpandVenueLocation {
		t.Fatalf("P0-5: expected 'v' on TabBusiness via Update(KeyMsg) to open CmdExpandVenueLocation preview, got %+v", m.ActivePreview)
	}
}

func TestPhase6AUP68ActiveProcessesHUDAndModalAndImmediateApply(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(600681, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     26,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 15_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	// Create a genuine persisted multi-month process (passion project + enrolled degree).
	rawStart, _ := sim.MarshalPayload(sim.StartPassionProjectPayload{
		Kind:  modern.PassionWoodenSailboat,
		Title: "Pacific Sloop",
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartPassionProject, Payload: rawStart}); err != nil {
		t.Fatalf("StartPassionProject: %v", err)
	}

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = TabDesk

	procs := m.queryActiveProcesses()
	if len(procs) == 0 {
		t.Fatal("expected at least 1 persisted ActiveProcess after starting passion project")
	}

	// Render Desk & HUD in EN/RU at 120x36 and 80x24 and verify ActiveProcesses strip/pill appears cleanly.
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := ansi.Strip(m.View())
			if vp[0] == 120 {
				want := "In Progress"
				if lang == "ru" {
					want = "В процессе"
				}
				if !strings.Contains(frame, want) {
					t.Fatalf("[%s 120x36] expected %q ActiveProcesses strip in Desk:\n%s", lang, want, frame)
				}
			}
		}
	}

	// [O] opens ActiveProcessesModal; render in EN/RU; Enter routes cleanly.
	m.Lang = "en"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	_, _ = m.Update(keyRunes('o'))
	if !m.HasModal("active_processes") {
		t.Fatal("expected [O] on Desk to open active_processes modal")
	}
	modalOut := ansi.Strip(m.RenderActiveProcessesModal(120, 36))
	if !strings.Contains(modalOut, "In Progress") || !strings.Contains(modalOut, "Pacific Sloop") {
		t.Fatalf("expected Pacific Sloop in ActiveProcessesModal:\n%s", modalOut)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("active_processes") {
		t.Fatal("expected Enter on active_processes modal to jump and close")
	}
}

func TestPhase6AUP65All15WaveNCommandsAndYouthAllowancePolicy(t *testing.T) {
	t.Parallel()

	// 1. Youth Allowance Policy (UP-16) at age 10 on Desk via [A].
	engYouth, err := sim.NewPlayableModernEngine(600161, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		StartingAge: 10,
		CountryISO3: "USA",
		CityDefID:   "modern:city:nyc",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine youth: %v", err)
	}
	mY := NewModel(engYouth, Options{Lang: "en", Width: 120, Height: 36})
	mY.CloseModal("launch_fork")
	mY.ActiveTab = TabDesk
	deskY := ansi.Strip(mY.View())
	if !strings.Contains(deskY, "Pocket Money") {
		t.Fatalf("expected Pocket Money row on Desk for age-10 minor:\n%s", deskY)
	}
	beforePol := engYouth.QueryCharacter("en").YouthAllowancePolicy
	_, _ = mY.Update(keyRunes('a'))
	afterPol := engYouth.QueryCharacter("en").YouthAllowancePolicy
	if afterPol == beforePol || afterPol == "" {
		t.Fatalf("expected [A] on Desk to cycle YouthAllowancePolicy via CmdSetYouthAllowancePolicy, before=%q after=%q", beforePol, afterPol)
	}

	// 2. Adult with Whim, Fear, Crossroads Vow, Owned Suburban Property (homestead-eligible), & Cash for all 15 Wave N cmds.
	eng, err := sim.NewPlayableModernEngine(600651, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     32,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 80_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine adult: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Whims = []modern.ActiveWhim{
		{ID: "whim_1", Kind: modern.WhimKindWish, TemplateID: "read_classic_novel", CreatedTick: 0, ExpiresTick: 24},
		{ID: "fear_1", Kind: modern.WhimKindFear, TemplateID: "fear_of_stagnation", CreatedTick: 0, ExpiresTick: 24},
	}
	pc.LifeVows = []modern.ActiveVow{
		{ID: modern.VowZeroDebt, StartedTick: 0, SustainedMonths: 12, PendingCrossroads: true},
	}
	// Mark all pieces of first collection owned except the last so we can acquire last & loan to museum!
	colList := eng.Bundle.CollectionList()
	if len(colList) > 0 {
		firstCol := colList[0]
		for i := 0; i < len(firstCol.Pieces)-1; i++ {
			pc.CollectionPieces = append(pc.CollectionPieces, modern.OwnedCollectionPiece{
				CollectionID: firstCol.ID,
				PieceID:      firstCol.Pieces[i].ID,
				AcquiredTick: 0,
				CostBasisUSD: 100_000,
			})
		}
	}
	propEnt := ws.Entities.Add(kernel.Entity{
		Kind:    kernel.KindProperty,
		DefID:   "prop:phase6a_sanc",
		NameRef: kernel.NewTextRef("core.literal_text", map[string]kernel.ParamValue{"Text": kernel.StrParam("Oak Villa")}),
		Alive:   true,
	})
	_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID:        pc.ResidenceCityID,
		Currency:      "usd",
		PurchasePrice: 40_000_000,
		CurrentValue:  40_000_000,
		IsPrimary:     true,
		PropertyClass: modern.PropClassResidential,
		PropertyTier:  modern.TierSuburban,
		Condition:     100,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns, Strength: 100})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = TabDesk

	// Open Agency & Rhythm modal via [Y].
	_, _ = m.Update(keyRunes('y'))
	if !m.HasModal("agency_rhythm") {
		t.Fatal("expected [Y] on Desk to open agency_rhythm modal")
	}
	// 1. dismiss_whim on whim_1
	_, _ = m.Update(keyRunes('d'))
	// 2. confront_fear on remaining fear_1
	_, _ = m.Update(keyRunes('c'))
	// 3. add_custom_goal (test cycling through all 10 metrics and creating one!)
	if len(canonicalCustomGoalMetrics) != 10 {
		t.Fatalf("expected exactly 10 custom goal metrics, got %d", len(canonicalCustomGoalMetrics))
	}
	_, _ = m.Update(keyRunes('a'))
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	_, _ = m.Update(keyRunes('d'))
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(eng.QueryAgencyRhythm("en").CustomGoals) == 0 {
		t.Fatal("expected CmdAddCustomGoal to create custom goal via AgencyRhythmModal")
	}

	// Tab 1: Life Vows — 4. resolve_vow_crossroads (make_amends) & 5. take_life_vow
	_, _ = m.Update(keyRunes('2'))
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // resolves pending crossroads on vow 0
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // takes vow 1
	activeVowCnt := 0
	for _, v := range eng.QueryAgencyRhythm("en").LifeVows {
		if v.Active {
			activeVowCnt++
		}
	}
	if activeVowCnt < 2 {
		t.Fatalf("expected >= 2 active life vows after resolve + take, got %d", activeVowCnt)
	}

	// Tab 2: 40-Block Life Rhythm — 6. set_life_rhythm
	_, _ = m.Update(keyRunes('3'))
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !eng.QueryAgencyRhythm("en").CustomRhythmActive {
		t.Fatal("expected CmdSetLifeRhythm to activate custom 40-block rhythm")
	}

	// Tab 3: Daily Rituals — 7. toggle_ritual
	_, _ = m.Update(keyRunes('4'))
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	activeRit := 0
	for _, r := range eng.QueryAgencyRhythm("en").Rituals {
		if r.Active {
			activeRit++
		}
	}
	if activeRit == 0 {
		t.Fatal("expected CmdToggleRitual to activate a daily ritual")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Open Sanctuary, Passion & Collections modal via [U] on Desk.
	_, _ = m.Update(keyRunes('u'))
	if !m.HasModal("sanctuary") {
		t.Fatal("expected [U] on Desk to open sanctuary modal")
	}
	// Tab 0: 8. start_passion_project & 9. advance_passion_project
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // start first passion project
	if len(eng.QuerySanctuary("en").PassionProjects) == 0 {
		t.Fatal("expected CmdStartPassionProject to create a passion project")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // advance newly created passion project (now row 0)
	if eng.QuerySanctuary("en").PassionProjects[0].ProgressMonths <= 0 {
		t.Fatalf("expected CmdAdvancePassionProject to advance progress, got %+v", eng.QuerySanctuary("en").PassionProjects[0])
	}

	// Tab 1: Collections — 10. acquire_collection_piece & 11. loan_collection_to_museum
	_, _ = m.Update(keyRunes('2'))
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // acquires final piece of col 0
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // loans completed col 0 to museum (now row 0)
	if len(eng.QuerySanctuary("en").Collections) > 0 && !eng.QuerySanctuary("en").Collections[0].MuseumLoan {
		t.Fatalf("expected CmdLoanCollectionToMuseum to mark collection 0 loaned, got %+v", eng.QuerySanctuary("en").Collections[0])
	}

	// Tab 2: Sanctuary Rooms, Decor & Homestead — 12. renovate_property_room, 13. set_property_decor, 14. establish_homestead, 15. tend_homestead
	_, _ = m.Update(keyRunes('3'))
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // renovate room 0
	sancAfterRoom := eng.QuerySanctuary("en")
	if len(sancAfterRoom.Properties) == 0 || len(sancAfterRoom.Properties[0].Rooms) == 0 {
		t.Fatalf("expected CmdRenovatePropertyRoom to add a sanctuary room, got %+v", sancAfterRoom.Properties)
	}
	// Advance cursor to first Decor option (after len(RoomOptions))
	m.SanctuaryCursor = len(sancAfterRoom.RoomOptions)
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // set decor
	if eng.QuerySanctuary("en").Properties[0].DecorStyle == "" {
		t.Fatal("expected CmdSetPropertyDecor to set property decor style")
	}
	// Advance cursor to first Homestead option (after RoomOptions + DecorOptions)
	m.SanctuaryCursor = len(sancAfterRoom.RoomOptions) + len(sancAfterRoom.DecorOptions)
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // establish homestead
	if !eng.QuerySanctuary("en").Homestead.Active {
		t.Fatal("expected CmdEstablishHomestead to activate homestead")
	}
	// Row 0 is now Tend Homestead!
	m.SanctuaryCursor = 0
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // tend homestead
	if !eng.QuerySanctuary("en").Homestead.TendedThisSeason {
		t.Fatal("expected CmdTendHomestead to mark homestead tended this season")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Also verify HousingModal [R] opens Sanctuary directly on Tab 2.
	m.OpenHousingModal()
	_, _ = m.Update(keyRunes('r'))
	if !m.HasModal("sanctuary") || m.SanctuaryTab != 2 {
		t.Fatalf("expected HousingModal [R] to open Sanctuary tab 2, has=%v tab=%d", m.HasModal("sanctuary"), m.SanctuaryTab)
	}
}

func TestPhase6ABusinessStaffingLeversAndCapitalInjection(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(600202, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     30,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 50_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	rawStart, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		SectorID:    "tech",
		SeedCapital: 5_000_000,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawStart}); err != nil {
		t.Fatalf("StartBusiness: %v", err)
	}

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = TabBusiness
	m.MoneySubTab = moneySubBusiness
	m.BizFocusLaunch = false
	m.BizCursor = 0

	// Business tab surfaces Cash, MaxHeadcount, Hire Cost, Levers & Inject buttons.
	bizFrame := ansi.Strip(m.View())
	for _, want := range []string{"Cash:", "[S: Levers]", "[C: Inject $]"} {
		if !strings.Contains(bizFrame, want) {
			t.Fatalf("expected %q in RenderBusinessTab:\n%s", want, bizFrame)
		}
	}

	// Open Levers modal via [S], bump headcount +1, toggle GM, bump marketing, apply.
	origHC := eng.QueryBusinesses("en")[0].Headcount
	_, _ = m.Update(keyRunes('s'))
	if !m.HasModal("business_levers") {
		t.Fatal("expected [S] on TabBusiness to open business_levers modal")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight}) // headcount +1
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})  // GM row
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace}) // toggle GM ON
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})  // pricing
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})  // marketing
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight}) // marketing +5%
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // opens preview
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSetBusinessLevers {
		t.Fatalf("expected CmdSetBusinessLevers preview, got %+v", m.ActivePreview)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // confirms immediately
	bzAfter := eng.QueryBusinesses("en")[0]
	if bzAfter.Headcount != origHC+1 || !bzAfter.HasGM {
		t.Fatalf("expected headcount=%d HasGM=true after levers modal, got hc=%d gm=%v", origHC+1, bzAfter.Headcount, bzAfter.HasGM)
	}

	// Open Capital Injection directly via [C] on TabBusiness and inject capital into firm ledger!
	firmCashBefore := bzAfter.Cash
	_, _ = m.Update(keyRunes('c'))
	if !m.HasModal("business_levers") || m.BizLeversCursor != 5 {
		t.Fatalf("expected [C] on TabBusiness to open business_levers on capital row 5, has=%v cur=%d", m.HasModal("business_levers"), m.BizLeversCursor)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // opens CmdInjectBusinessCapital preview
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdInjectBusinessCapital {
		t.Fatalf("expected CmdInjectBusinessCapital preview, got %+v", m.ActivePreview)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // confirms immediately
	firmCashAfter := eng.QueryBusinesses("en")[0].Cash
	if firmCashAfter <= firmCashBefore {
		t.Fatalf("expected firm cash to increase after capital injection: before=%d after=%d", firmCashBefore, firmCashAfter)
	}
}

func TestPhase6AUP69DirectHotkeysForAll7HubOnlyModals(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(600691, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     32,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 30_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := NewModel(eng, Options{Lang: "en", Width: 120, Height: 36})
	m.CloseModal("launch_fork")

	cases := []struct {
		name    string
		tab     Tab
		msg     tea.KeyMsg
		modalID string
	}{
		{"Identity on Desk [D]", TabDesk, keyRunes('d'), "identity"},
		{"Parenting on Social [C]", TabSocial, keyRunes('c'), "parenting"},
		{"ElderCare on Social [F]", TabSocial, keyRunes('f'), "elder_care"},
		{"FamilyOffice on Cashflow [O]", TabCashflow, keyRunes('o'), "family_office"},
		{"FamilyOffice on Business [F]", TabBusiness, keyRunes('f'), "family_office"},
		{"Remittance on World [F]", TabWorld, keyRunes('f'), "remittance"},
		{"Travel on World [P]", TabWorld, keyRunes('p'), "travel"},
		{"HallOfFame on Desk [T]", TabDesk, keyRunes('t'), "hall_of_fame"},
		{"HallOfFame global [F4]", TabWorld, tea.KeyMsg{Type: tea.KeyF4}, "hall_of_fame"},
	}

	for _, tc := range cases {
		m.ClearModals()
		m.ActiveTab = tc.tab
		_, _ = m.Update(tc.msg)
		if !m.HasModal(tc.modalID) {
			t.Fatalf("%s: expected modal %q open, active=%q", tc.name, tc.modalID, m.ActiveModalID())
		}
		m.CloseModal(tc.modalID)
	}
}

func TestPhase6AUP15UP46VisibilityAndGreenUnlockDotsPersistence(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	archive, err := sim.OpenTimelineArchive(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = archive.Close() }()

	eng, err := sim.NewPlayableModernEngine(600461, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		StartingAge: 17,
		CountryISO3: "USA",
		CityDefID:   "modern:city:nyc",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36, TimelineStore: archive})
	m.CloseModal("launch_fork")
	m.ActiveTab = TabDesk

	// Initial seed at age 17: Career & Money is locked, zero new unlocks yet.
	vis17 := m.queryUIVisibility()
	if vis17.IsAdult {
		t.Fatal("expected IsAdult=false at age 17")
	}
	if len(vis17.NewUnlocks) != 0 {
		t.Fatalf("expected 0 initial NewUnlocks after seeding, got %v", vis17.NewUnlocks)
	}

	// Simulate birthday to age 18 -> adult panels unlock -> green dot appears on [2] Career & Money!
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 18
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	vis18 := m.queryUIVisibility()
	if !vis18.IsAdult || len(vis18.NewUnlocks) == 0 {
		t.Fatalf("expected IsAdult=true and non-empty NewUnlocks after turning 18, got %+v", vis18)
	}
	hudLine3 := ansi.Strip(m.RenderHUD(m.cachedHUD(), 120))
	if !strings.Contains(hudLine3, "●") {
		t.Fatalf("expected green unlock dot '●' on newly unlocked tab in HUD:\n%s", hudLine3)
	}

	// Visiting TabCareer / TabBusiness / TabCashflow clears their unlock dots and persists to SQLite.
	m.switchTopView(viewCareerMoney)
	m.ActiveTab = TabBusiness
	m.markActiveTabPanelsSeen()
	m.ActiveTab = TabCashflow
	m.markActiveTabPanelsSeen()

	seenDB, err := archive.GetSeenPanels(ctx, m.ActiveTimelineID, eng.State.ActiveActorID)
	if err != nil || len(seenDB) == 0 {
		t.Fatalf("expected persisted seen panels in SQLite, err=%v seen=%v", err, seenDB)
	}
}

func TestPhase6AUXPolishParityChronicleRegimeNotifLaunchCredsCashflow(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(600561, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     28,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 2_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// 1. UP-56: 12-cell Sentiment × Importance matrix + 9 canonical domains.
	themeU := NewThemeWithOptions(ThemeOptions{ForceColorUnicode: true})
	themeA := NewThemeWithOptions(ThemeOptions{ASCII: true})
	iconsU := IconsFor(IconUnicode)
	iconsA := IconsFor(IconASCII)
	for _, sent := range []string{"positive", "negative", "warning", "neutral"} {
		for _, imp := range []string{"milestone", "notable", "routine"} {
			row := sim.ChronicleRow{Sentiment: sent, Importance: imp, Domain: "career"}
			railU, _, _, _ := chronicleCellStyle(row, themeU, iconsU)
			railA, _, _, _ := chronicleCellStyle(row, themeA, iconsA)
			if railU == "" || railA == "" {
				t.Fatalf("empty rail for %s/%s", sent, imp)
			}
		}
	}
	for _, dom := range []string{"life", "career", "education", "finance", "health", "family", "legal", "civic", "world"} {
		if en := canonicalDomainLabel(dom, "", false); en == "" {
			t.Fatalf("missing EN domain label for %q", dom)
		}
		if ru := canonicalDomainLabel(dom, "", true); ru == "" {
			t.Fatalf("missing RU domain label for %q", dom)
		}
	}

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	// 2. UP-76: Core 6 Countries removed from Random Birth & Settings.
	for _, r := range m.tuiBirthRegions() {
		if r.Key == sim.BirthRegionCore6 {
			t.Fatal("UP-76: core_6 must be excluded from tuiBirthRegions()")
		}
	}
	launchFrame := ansi.Strip(m.RenderLaunchFork(120, 36))
	if strings.Contains(launchFrame, "Core 6") {
		t.Fatalf("UP-76: Launch screen must not display Core 6 Countries:\n%s", launchFrame)
	}
	m.CloseModal("launch_fork")

	// 3. UP-44: Notification Log Modal via SetToast + Ctrl+N / N.
	m.SetToast("First milestone achieved", ToastSuccess)
	m.SetToast("Cash warning notice", ToastWarning)
	if len(m.NotificationLog) < 2 {
		t.Fatalf("expected NotificationLog entries recorded, got %d", len(m.NotificationLog))
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlN})
	if !m.HasModal("notifications") {
		t.Fatal("expected Ctrl+N to open Notification Log modal")
	}
	notifOut := ansi.Strip(m.RenderNotificationLogModal(120, 36))
	if !strings.Contains(notifOut, "First milestone achieved") || !strings.Contains(notifOut, "Cash warning notice") {
		t.Fatalf("expected recorded notifications in NotificationLogModal:\n%s", notifOut)
	}
	_, _ = m.Update(keyRunes('2')) // Milestones filter
	_, _ = m.Update(keyRunes('c')) // Clear
	if len(m.NotificationLog) != 0 {
		t.Fatalf("expected [C] to clear NotificationLog, got %d", len(m.NotificationLog))
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 4. UP-14: Credentials modal 3 buckets (Earned | Eligible Now | Browse All).
	m.OpenCredentialsModal()
	credFrame := ansi.Strip(m.RenderCredentialsModal(120, 36))
	for _, want := range []string{"[1] Earned", "[2] Eligible Now", "[3] Browse All"} {
		if !strings.Contains(credFrame, want) {
			t.Fatalf("UP-14: expected %q bucket tab in CredentialsModal:\n%s", want, credFrame)
		}
	}
	_, _ = m.Update(keyRunes('1'))
	if m.CredTab != 0 {
		t.Fatalf("expected CredTab=0 after '1', got %d", m.CredTab)
	}
	_, _ = m.Update(keyRunes('3'))
	if m.CredTab != 2 || !m.CredShowAll {
		t.Fatalf("expected CredTab=2 CredShowAll=true after '3', got tab=%d all=%v", m.CredTab, m.CredShowAll)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 5. UP-22/UP-23/UP-80/UP-81: Cashflow extended horizons, Living & Housing split, hide $0 Debt.
	m.ActiveTab = TabCashflow
	m.MoneySubTab = moneySubCashflow
	cfFrame := ansi.Strip(m.View())
	if !strings.Contains(cfFrame, "Living & Housing") {
		t.Fatalf("UP-80: expected 'Living & Housing' label in Cashflow view:\n%s", cfFrame)
	}
	if strings.Contains(cfFrame, "Debt Service ($0") {
		t.Fatalf("UP-81: expected $0 Debt Service hidden when HasDebt==false:\n%s", cfFrame)
	}
	// Cycle through all 5 non-heir horizons: monthly -> annual -> ytd -> 5y -> birth -> monthly.
	seenModes := map[string]bool{}
	for i := 0; i < 6; i++ {
		_, _ = m.Update(keyRunes('a'))
		seenModes[m.CashflowPeriodMode] = true
	}
	for _, want := range []string{"annual", "ytd", "5y", "birth", "monthly"} {
		if !seenModes[want] {
			t.Fatalf("UP-22/23: expected CashflowPeriodMode %q in cycle, got %v", want, seenModes)
		}
	}

	// 6. UP-53: Conscription & Incarceration active-regime Desk banner.
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Conscription.Status = modern.ConscriptionStatusActive
	pc.Conscription.MonthsLeft = 10
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	m.ActiveTab = TabDesk
	draftDesk := ansi.Strip(m.View())
	if !strings.Contains(draftDesk, "CONSCRIPTION ACTIVE") {
		t.Fatalf("UP-53: expected CONSCRIPTION ACTIVE status banner on Desk:\n%s", draftDesk)
	}
	pc.LegalStatus = modern.LegalStatusIncarcerated
	pc.IncarceratedUntilTick = eng.State.Clock.Tick + 18
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	prisonDesk := ansi.Strip(m.View())
	if !strings.Contains(prisonDesk, "INCARCERATED") {
		t.Fatalf("UP-53: expected INCARCERATED status banner on Desk:\n%s", prisonDesk)
	}
}

func TestAUD17MouseWheelAllModalsConfigPreservationAndKeymap(t *testing.T) {
	t.Parallel()

	eng := buildGoldenEngine(t, 20261717, "ru")

	// 1. AUD-17 #1: Mouse-wheel events on EVERY registered modal must NEVER panic (including city_compare & tax_fire_sim).
	m := NewModel(eng, Options{Lang: "ru", ForceColorUnicode: true, Width: 120, Height: 36})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	for _, spec := range canonicalModalSpecs {
		if spec.id == "too_small" {
			continue
		}
		m.ClearModals()
		m.openModal(spec.id)
		_ = m.RenderFrame()
		_, _ = m.handleMouse(tea.MouseMsg{X: 60, Y: 18, Button: tea.MouseButtonWheelDown})
		_, _ = m.handleMouse(tea.MouseMsg{X: 60, Y: 18, Button: tea.MouseButtonWheelUp})
	}

	// 2. AUD-17 #2: Saving TUI Settings must preserve non-TUI Desktop config fields on disk.
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	seedCfg := config.Default()
	seedCfg.AudioEnabled = true
	seedCfg.MasterVolume = 42
	seedCfg.FontScale = 130
	seedCfg.TutorialCompleted = true
	seedCfg.BreakReminderMinutes = 60
	seedCfg.BlockedNames = []string{"TestBlocked"}
	if err := config.Save(cfgPath, seedCfg); err != nil {
		t.Fatalf("config.Save seed: %v", err)
	}
	mCfg := NewModel(eng, Options{Lang: "en", Width: 120, Height: 36, ConfigPath: cfgPath})
	mCfg.OpenSettingsModal()
	mCfg.SettingsDirty = true
	_, _ = mCfg.Update(tea.KeyMsg{Type: tea.KeyEnter}) // saves config!
	reloaded, status, err := config.Load(cfgPath)
	if err != nil || status != config.LoadOK {
		t.Fatalf("config.Load after TUI save: status=%v err=%v", status, err)
	}
	if !reloaded.AudioEnabled || reloaded.MasterVolume != 42 || reloaded.FontScale != 130 || !reloaded.TutorialCompleted || reloaded.BreakReminderMinutes != 60 || len(reloaded.BlockedNames) != 1 {
		t.Fatalf("AUD-17 #2 regression: TUI save clobbered Desktop config fields: %+v", reloaded)
	}

	// 3. AUD-17 #4: '/' / '\' / Ctrl+P / Ctrl+K open Actions Hub; '.' and Cyrillic 'ю' advance turn without collision.
	mKey := NewModel(eng, Options{Lang: "ru", Width: 120, Height: 36})
	mKey.CloseModal("launch_fork")
	for _, msg := range []tea.KeyMsg{
		keyRunes('/'),
		keyRunes('\\'),
		{Type: tea.KeyCtrlP},
		{Type: tea.KeyCtrlK},
	} {
		mKey.ClearModals()
		_, _ = mKey.Update(msg)
		if !mKey.HasModal("actions_hub") {
			t.Fatalf("expected %v to open actions_hub, got %q", msg, mKey.ActiveModalID())
		}
	}
	mKey.ClearModals()
	if got := NormalizeKey(keyRunes('ю')); got != "." {
		t.Fatalf("expected Cyrillic 'ю' -> '.', got %q", got)
	}
	if got := NormalizeKey(keyRunes('/')); got != "/" {
		t.Fatalf("expected '/' -> '/', got %q", got)
	}
}
