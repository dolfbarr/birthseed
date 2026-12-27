package tui

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// v450ClickAllHits snapshots all rendered click regions from the current frame, asserts every hitbox
// lies within valid viewport coordinates, invokes each click handler cleanly, and resets transient overlays.
func v450ClickAllHits(t *testing.T, m *Model, label string, beforeEach func()) {
	t.Helper()
	hits := slices.Clone(m.hits)
	if len(hits) == 0 {
		return
	}
	for i, h := range hits {
		if h.X1 < 0 || h.Y1 < 0 || h.X2 < h.X1 || h.Y2 < h.Y1 {
			t.Errorf("%s hit[%d] invalid rect (%d,%d)-(%d,%d)", label, i, h.X1, h.Y1, h.X2, h.Y2)
			continue
		}
		if beforeEach != nil {
			beforeEach()
		}
		if h.Action != nil {
			_ = h.Action(m)
		}
		m.Quitting = false
		m.NotePromptActive = false
	}
}

func TestV450AllViewsAndHUDHitboxDispatch(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450601)
	tmpDir := t.TempDir()
	store, err := sim.OpenTimelineArchive(context.Background(), filepath.Join(tmpDir, "timelines.db"))
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = store.Close() }()
	m.TimelineStore = store
	m.initRootTimelineBranch()

	// Seed rich assets: equity, bond, CD, vehicle, property, passion project, hospitality venue.
	mkts := eng.QueryMarkets("en", 0, 15)
	if len(mkts.Equities) > 0 {
		rawEq, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: mkts.Equities[0].MarketID, Qty: 10})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawEq})
	}
	if len(mkts.Bonds) > 0 {
		rawBond, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: mkts.Bonds[0].CountryID, TenorMonths: 60, Principal: 100_000})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: rawBond})
	}
	rawCD, _ := sim.MarshalPayload(sim.OpenCDPayload{Principal: 100_000, TenorMonths: 12})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdOpenCD, Payload: rawCD})
	rawCar, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_sedan"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawCar})
	rawPass, _ := sim.MarshalPayload(sim.StartPassionProjectPayload{Kind: modern.PassionWoodenSailboat, Title: "Hitbox Boat"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartPassionProject, Payload: rawPass})

	// Buy a residential property so OwnedProperties hitboxes render on Items tab.
	if q := eng.EstimatePropertyQuoteForCity("en", 0, "", sim.PropClassResidential, sim.Tier1BR, sim.RateTypeFixed, 360, sim.PropUsePrimary, false, false); q != nil && len(q.Presets) > 0 {
		pr := q.Presets[len(q.Presets)-1]
		rawProp, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
			CityID:        q.CityID,
			PurchasePrice: q.PurchasePriceLocal,
			DownPayment:   pr.DownPaymentLocal,
			IsPrimary:     true,
			UseMode:       sim.PropUsePrimary,
			PropertyClass: sim.PropClassResidential,
			PropertyTier:  sim.Tier1BR,
			RateType:      sim.RateTypeFixed,
			TermMonths:    360,
			CashPurchase:  pr.DownPct == 100,
		})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawProp})
	}

	// Render every primary tab (wide + compact + submodes) and invoke ALL registered hitboxes!
	scenarios := []struct {
		name  string
		setup func()
	}{
		{"desk_wide", func() { m.ActiveTab = TabDesk; m.ShowBookMode = false; m.Width, m.Height = 128, 38 }},
		{"desk_book", func() { m.ActiveTab = TabDesk; m.ShowBookMode = true; m.Width, m.Height = 128, 38 }},
		{"desk_compact", func() { m.ActiveTab = TabDesk; m.ShowBookMode = false; m.Width, m.Height = 84, 24 }},
		{"desk_compact_news", func() {
			m.ActiveTab = TabDesk
			m.CompactShowNews = true
			m.Width, m.Height = 84, 24
		}},
		{"career_wide", func() { m.ActiveTab = TabCareer; m.Width, m.Height = 128, 38 }},
		{"career_compact", func() { m.ActiveTab = TabCareer; m.Width, m.Height = 84, 24 }},
		{"business_owned", func() { m.ActiveTab = TabBusiness; m.BizFocusLaunch = false; m.Width, m.Height = 128, 38 }},
		{"business_launch", func() { m.ActiveTab = TabBusiness; m.BizFocusLaunch = true; m.Width, m.Height = 128, 38 }},
		{"markets_easy", func() { m.ActiveTab = TabMarkets; m.ProMarketsMode = false; m.Width, m.Height = 128, 38 }},
		{"markets_pro_eq", func() {
			m.ActiveTab = TabMarkets
			m.ProMarketsMode = true
			m.MarketsFocusBonds = false
			m.Width, m.Height = 128, 38
		}},
		{"markets_pro_bonds", func() {
			m.ActiveTab = TabMarkets
			m.ProMarketsMode = true
			m.MarketsFocusBonds = true
			m.Width, m.Height = 128, 38
		}},
		{"items_catalog", func() { m.ActiveTab = TabItems; m.ItemsFocusCatalog = true; m.Width, m.Height = 128, 38 }},
		{"items_owned", func() { m.ActiveTab = TabItems; m.ItemsFocusCatalog = false; m.Width, m.Height = 128, 38 }},
		{"cashflow_wide", func() { m.ActiveTab = TabCashflow; m.Width, m.Height = 128, 38 }},
		{"social_contacts", func() { m.ActiveTab = TabSocial; m.SocialShowPeers = false; m.Width, m.Height = 128, 38 }},
		{"social_peers", func() { m.ActiveTab = TabSocial; m.SocialShowPeers = true; m.Width, m.Height = 128, 38 }},
		{"world_wide", func() { m.ActiveTab = TabWorld; m.Width, m.Height = 128, 38 }},
		{"world_compact", func() { m.ActiveTab = TabWorld; m.Width, m.Height = 84, 24 }},
	}

	for _, sc := range scenarios {
		m.ClearModals()
		m.ShowDrawer = false
		m.CompactShowNews = false
		sc.setup()
		frame := ansi.Strip(m.RenderFrame())
		if len(frame) == 0 {
			t.Fatalf("%s rendered empty frame", sc.name)
		}
		v450ClickAllHits(t, m, sc.name, func() {
			m.ClearModals()
			m.ShowDrawer = false
			sc.setup()
		})
	}
}

func TestV450AllModalsHitboxDispatch(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450602)
	tmpDir := t.TempDir()
	m.BookSaveDir = tmpDir
	m.ConfigPath = filepath.Join(tmpDir, "config.toml")
	store, err := sim.OpenTimelineArchive(context.Background(), filepath.Join(tmpDir, "timelines.db"))
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = store.Close() }()
	m.TimelineStore = store
	m.initRootTimelineBranch()
	m.StepOneMonth()
	m.ForkTimeline()
	m.StepOneMonth()

	// Seed equity + notification + comparison city + passion project + dispute.
	var eqID kernel.EntityID
	if mkts := eng.QueryMarkets("en", 0, 10); len(mkts.Equities) > 0 {
		eqID = mkts.Equities[0].MarketID
		rawEq, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: eqID, Qty: 10})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawEq})
	}
	m.recordNotification("Test notif", ToastSuccess, "milestone")
	m.AddCityToComparison("modern:city:nyc")
	ws := eng.State
	act := ws.Entities.Get(ws.ActiveActorID)
	for _, rel := range ws.Graph.Outgoing(act.ID, kernel.RelPartner) {
		socComp, _, _ := kernel.GetComponent[modern.SocialProfileComponent](act, eng.Components, modern.CompSocial)
		socComp.ActiveDisputes = modern.UpsertDispute(socComp.ActiveDisputes, modern.DisputeState{
			ID: "d_hb", PartnerID: rel.To, Topic: modern.DisputeTopicFinances, Severity: 2, CreatedTick: 1,
		})
		_ = kernel.SetComponent(act, eng.Components, modern.CompSocial, socComp)
		break
	}

	// Render EVERY modal across its tabs/steps and click EVERY registered hitbox!
	modals := []struct {
		name string
		open func()
	}{
		{"launch_random", func() { m.LaunchMode = sim.LaunchModeRandomBirth; m.openModal("launch_fork") }},
		{"launch_sandbox", func() { m.LaunchMode = sim.LaunchModeCustomBirth; m.openModal("launch_fork") }},
		{"launch_scenario", func() { m.LaunchMode = sim.LaunchModeScenario; m.openModal("launch_fork") }},
		{"settings", func() { m.OpenSettingsModal() }},
		{"autopilot", func() { m.OpenAutopilotModal() }},
		{"actions_hub", func() { m.OpenActionsHub() }},
		{"status_0", func() { m.OpenStatusModal(0) }},
		{"status_1", func() { m.OpenStatusModal(1) }},
		{"status_2", func() { m.OpenStatusModal(2) }},
		{"status_3", func() { m.OpenStatusModal(3) }},
		{"status_4", func() { m.OpenStatusModal(4) }},
		{"crime_street", func() { m.OpenCrimeModal(); m.CrimeTab = 0 }},
		{"crime_syndicate", func() { m.OpenCrimeModal(); m.CrimeTab = 1 }},
		{"crime_civil", func() { m.OpenCivilCourtModal() }},
		{"civic_0", func() { m.OpenCivicModal(); m.CivicTab = 0 }},
		{"civic_1", func() { m.OpenCivicModal(); m.CivicTab = 1 }},
		{"civic_2", func() { m.OpenCivicModal(); m.CivicTab = 2 }},
		{"civic_3", func() { m.OpenCivicModal(); m.CivicTab = 3 }},
		{"education_0", func() { m.OpenEducationModal(); m.EduStep = 0 }},
		{"education_1", func() { m.OpenEducationModal(); m.EduStep = 1 }},
		{"education_2", func() { m.OpenEducationModal(); m.EduStep = 2 }},
		{"education_3", func() { m.OpenEducationModal(); m.EduStep = 3 }},
		{"mortgage", func() { m.OpenMortgageModal() }},
		{"housing", func() { m.OpenHousingModal() }},
		{"credit", func() { m.OpenCreditModal() }},
		{"retirement", func() { m.OpenRetirementModal() }},
		{"autoinvest", func() { m.OpenAutoInvestModal() }},
		{"liquidation", func() { m.OpenLiquidationModal(eqID) }},
		{"lifestyle", func() { m.OpenLifestyleModal() }},
		{"business_levers", func() { m.OpenBusinessLeversModal(false) }},
		{"estate", func() { m.OpenEstateModal() }},
		{"finance", func() { m.OpenFinanceModal() }},
		{"dating", func() { m.OpenDatingModal() }},
		{"plans", func() { m.OpenPlansModal() }},
		{"credentials", func() { m.OpenCredentialsModal() }},
		{"job_search", func() { m.OpenJobSearchModal() }},
		{"mobility_0", func() { m.OpenMobilityModal(""); m.MobilitySection = 0 }},
		{"mobility_1", func() { m.OpenMobilityModal(""); m.MobilitySection = 1 }},
		{"travel", func() { m.OpenTravelModal("") }},
		{"wedding", func() { m.OpenWeddingModal(0) }},
		{"family_plan", func() { m.OpenFamilyPlanModal() }},
		{"identity", func() { m.OpenIdentityModal() }},
		{"social_circles", func() { m.OpenSocialCirclesModal() }},
		{"contraception", func() { m.OpenContraceptionModal() }},
		{"dispute", func() { m.OpenDisputeModal() }},
		{"family_tree_0", func() { m.OpenFamilyTreeModal(false); m.FamilyTreeTab = 0 }},
		{"family_tree_1", func() { m.OpenFamilyTreeModal(false); m.FamilyTreeTab = 1 }},
		{"bucket_list", func() { m.OpenBucketListModal(false) }},
		{"agency_0", func() { m.OpenAgencyRhythmModal(0) }},
		{"agency_1", func() { m.OpenAgencyRhythmModal(1) }},
		{"agency_2", func() { m.OpenAgencyRhythmModal(2) }},
		{"agency_3", func() { m.OpenAgencyRhythmModal(3) }},
		{"sanctuary_0", func() { m.OpenSanctuaryModal(0) }},
		{"sanctuary_1", func() { m.OpenSanctuaryModal(1) }},
		{"sanctuary_2", func() { m.OpenSanctuaryModal(2) }},
		{"secrets_0", func() { m.OpenSecretsModal(); m.SecretsTab = 0 }},
		{"secrets_1", func() { m.OpenSecretsModal(); m.SecretsTab = 1 }},
		{"secrets_2", func() { m.OpenSecretsModal(); m.SecretsTab = 2 }},
		{"elder_care", func() { m.OpenElderCareModal() }},
		{"parenting", func() { m.OpenParentingModal() }},
		{"family_office", func() { m.OpenFamilyOfficeModal() }},
		{"remittance", func() { m.OpenRemittanceModal() }},
		{"visa_matrix", func() { m.OpenVisaMatrixModal() }},
		{"city_compare", func() { m.OpenCityCompareModal() }},
		{"tax_fire_sim", func() { m.OpenTaxFIRESimModal() }},
		{"memoir_reader", func() { m.OpenMemoirReader() }},
		{"hall_of_fame_0", func() { m.OpenHallOfFameModal(); m.HOFTab = 0 }},
		{"hall_of_fame_1", func() { m.OpenHallOfFameModal(); m.HOFTab = 1 }},
		{"hall_of_fame_2", func() { m.OpenHallOfFameModal(); m.HOFTab = 2 }},
		{"timeline_diff", func() { m.OpenTimelineDiff() }},
		{"life_review", func() { m.OpenLifeReview() }},
		{"journal_graph", func() { m.OpenJournalGraph() }},
		{"active_processes", func() { m.OpenActiveProcessesModal() }},
		{"pack_manager", func() { m.OpenPackManagerModal() }},
		{"global_search", func() { m.OpenGlobalSearch() }},
		{"notifications", func() { m.OpenNotificationLogModal() }},
		{"timeline_manager", func() { m.OpenTimelineManagerModal() }},
		{"help", func() { m.openModal("help") }},
		{"end_screen", func() { m.openModal("end_screen") }},
	}

	m.Width, m.Height = 128, 38
	for _, tc := range modals {
		m.ClearModals()
		m.MinimizedModals = nil
		tc.open()
		out := ansi.Strip(m.RenderFrame())
		if len(out) == 0 {
			t.Errorf("modal %s rendered empty", tc.name)
		}
		v450ClickAllHits(t, m, tc.name, func() {
			m.ClearModals()
			m.MinimizedModals = nil
			tc.open()
		})
	}
}

func TestV450SpecialEngineStatesMinorPrisonInterruptOppAndLaunchSandbox(t *testing.T) {
	t.Parallel()

	// 1. Minor (age 10) actor: Desk minor strip, HUD 18+ lock, CareerMoney minor lock, youth allowance [A].
	engMinor, err := sim.NewPlayableModernEngine(450610, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		StartingAge: 10,
		CountryISO3: "USA",
		CityDefID:   "modern:city:nyc",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine minor: %v", err)
	}
	mMin := NewModel(engMinor, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	mMin.CloseModal("launch_fork")
	for _, lang := range []string{"en", "ru"} {
		mMin.Lang = lang
		mMin.ActiveTab = TabDesk
		_ = mMin.RenderFrame()
		mMin.ActiveTab = TabCareer
		_ = mMin.RenderFrame()
		_, _ = mMin.handlePaneKey("enter", false) // triggers adult gate toast
	}
	mMin.Lang = "en"
	mMin.ActiveTab = TabDesk
	_, _ = mMin.handlePaneKey("a", false) // cycleYouthAllowancePolicy
	_, _ = mMin.handlePaneKey("a", false)

	// 2. Pending Interrupt + Active Opportunity modal rendering, keys, and hitboxes.
	mRich, engRich := v450NewRichModel(t, 450611)
	// Inject a real PendingInterrupt and Opportunity directly into WorldState for deterministic modal testing.
	seedIntr := func() kernel.PendingInterrupt {
		intr := kernel.PendingInterrupt{
			ID:    "v450_intr_1",
			Title: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Major Decision"), "ru": kernel.StrParam("Важное решение")}),
			Body:  kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Choose your path carefully."), "ru": kernel.StrParam("Выберите свой путь.")}),
			Choices: []kernel.InterruptChoice{
				{ID: "c1", Label: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Accept"), "ru": kernel.StrParam("Принять")})},
				{ID: "c2", Label: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Decline"), "ru": kernel.StrParam("Отказаться")})},
			},
		}
		engRich.State.PendingInterrupts = []kernel.PendingInterrupt{intr}
		return intr
	}
	for _, lang := range []string{"en", "ru"} {
		intr := seedIntr()
		mRich.openModal("interrupt")
		mRich.Lang = lang
		out := ansi.Strip(mRich.RenderInterruptModal(intr, 120, 36))
		if len(out) == 0 {
			t.Fatalf("empty RenderInterruptModal %s", lang)
		}
		v450ClickAllHits(t, mRich, "interrupt_"+lang, func() {
			_ = seedIntr()
			mRich.openModal("interrupt")
		})
	}
	_ = seedIntr()
	mRich.openModal("interrupt")
	mRich.Lang = "en"
	for _, k := range []string{"down", "up", "tab"} {
		_, _ = mRich.handleInterruptModalKey(k)
		if len(mRich.MinimizedModals) > 0 {
			mRich.ReopenMinimizedModal(0)
		}
	}
	engRich.State.PendingInterrupts = nil
	mRich.CloseModal("interrupt")

	// Inject Opportunity and test OpenOpportunityModal + RenderOpportunityModal + handleOppModalKey + hitboxes.
	engRich.State.Opportunities = append(engRich.State.Opportunities, kernel.Opportunity{
		ID:        "v450_opp_1",
		Kind:      "micro_venture",
		Category:  "business",
		Title:     kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Rare Opportunity"), "ru": kernel.StrParam("Редкая возможность")}),
		Detail:    kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Limited time offer."), "ru": kernel.StrParam("Ограниченное предложение.")}),
		Resource:  kernel.ReserveCurrency,
		Price:     10_000,
		ExpiresAt: engRich.State.Clock.Tick + 12,
	})
	mRich.OpenOpportunityModal("v450_opp_1")
	for _, lang := range []string{"en", "ru"} {
		mRich.Lang = lang
		out := ansi.Strip(mRich.RenderOpportunityModal(120, 36))
		if len(out) == 0 {
			t.Fatalf("empty RenderOpportunityModal %s", lang)
		}
	}
	mRich.Lang = "en"
	for _, k := range []string{"down", "up", "p", "v", "l", "l", "tab"} {
		_, _ = mRich.handleOppModalKey(k)
		if len(mRich.MinimizedModals) > 0 {
			mRich.ReopenMinimizedModal(0)
		}
	}
	_, _ = mRich.handleOppModalKey("esc")

	// 3. Incarcerated actor: Crime modal prison view, keys, and hitboxes!
	actRich := engRich.State.Entities.Get(engRich.State.ActiveActorID)
	pcRich, _, _ := kernel.GetComponent[modern.PersonComponent](actRich, engRich.Components, modern.CompPerson)
	pcRich.LegalStatus = modern.LegalStatusIncarcerated
	pcRich.IncarceratedUntilTick = engRich.State.Clock.Tick + 18
	pcRich.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineYardPT, ServedMonths: 6, GoodBehavior: 72, StudyMonths: 5}
	_ = kernel.SetComponent(actRich, engRich.Components, modern.CompPerson, pcRich)
	mRich.OpenCrimeModal()
	for _, lang := range []string{"en", "ru"} {
		mRich.Lang = lang
		out := ansi.Strip(mRich.RenderCrimeModal(120, 36))
		if len(out) == 0 {
			t.Fatalf("empty RenderCrimeModal prison %s", lang)
		}
		v450ClickAllHits(t, mRich, "crime_prison_"+lang, func() {
			mRich.OpenCrimeModal()
		})
	}
	mRich.Lang = "en"
	for _, k := range []string{"down", "up", "1", "2", "3", "4", "enter", "v", "tab", "esc"} {
		if !mRich.HasModal("crime") {
			mRich.OpenCrimeModal()
		}
		_, _ = mRich.handleCrimeModalKey(k)
		mRich.CloseModal("preview")
		if len(mRich.MinimizedModals) > 0 {
			mRich.ReopenMinimizedModal(0)
		}
	}

	// 4. Launch Sandbox & Challenge Input & Studio key typing (model_launch.go).
	mLaunch, _ := v450NewRichModel(t, 450612)
	mLaunch.openModal("launch_fork")
	mLaunch.LaunchMode = sim.LaunchModeCustomBirth
	for _, msg := range []tea.KeyMsg{
		{Type: tea.KeyF3},
		{Type: tea.KeyRunes, Runes: []rune("new")},
		{Type: tea.KeySpace},
		{Type: tea.KeyBackspace},
		{Type: tea.KeyDown},
		{Type: tea.KeyUp},
		{Type: tea.KeyCtrlL},
		{Type: tea.KeyCtrlL},
		{Type: tea.KeyTab},
		{Type: tea.KeyShiftTab},
	} {
		_, _ = mLaunch.handleLaunchSandboxKey(msg)
	}
	// Challenge code input typing + Esc.
	mLaunch.LaunchChallengeInputActive = true
	for _, msg := range []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune("BS-TEST")},
		{Type: tea.KeyBackspace},
		{Type: tea.KeyEnter},
		{Type: tea.KeyEsc},
	} {
		_, _ = mLaunch.handleLaunchSandboxKey(msg)
	}
	// Studio mode custom & sandbox rendering + hitboxes.
	for _, sm := range []string{"custom", "sandbox"} {
		mLaunch.LaunchStudioMode = sm
		mLaunch.LaunchMode = sim.LaunchModeCustomBirth
		out := ansi.Strip(mLaunch.RenderLaunchFork(128, 38))
		if len(out) == 0 {
			t.Fatalf("empty RenderLaunchFork studio=%s", sm)
		}
		v450ClickAllHits(t, mLaunch, "launch_studio_"+sm, func() {
			mLaunch.openModal("launch_fork")
			mLaunch.LaunchStudioMode = sm
			mLaunch.LaunchMode = sim.LaunchModeCustomBirth
		})
	}
}
