package tui

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/config"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV450DeepGapsActionsHubModalStackAndActiveProcesses(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450701)

	// 1. ALL exact executeHubIntent cases + hubBadgeStyle statuses.
	intents := []string{
		"open_job_search", "open_education_modal", "open_mortgage_modal", "open_housing_modal",
		"open_credit_modal", "retirement", "open_crime_modal", "open_civil_modal",
		"open_civic_modal", "open_items_shop", "open_credentials_modal", "open_items_licenses",
		"open_plans_modal", "dating_profile", "household_finance", "resolve_dispute",
		"contraception", "social_circles", "identity_beliefs", "change_name",
		"family_planning", "estate_wills", "open_mobility_modal", "open_wedding_modal",
		"open_family_tree", "open_bucket_modal", "open_travel_modal", "open_lifestyle_modal",
		"parenting", "elder_care", "open_global_search", "open_settings",
		"open_autopilot_modal", "open_journal_graph", "open_life_review", "open_memoir_reader",
		"open_family_office", "open_remittance", "open_secrets_modal", "open_visa_matrix",
		"open_city_compare", "open_tax_fire_sim", "open_hall_of_fame", "toggle_inspector",
		"toggle_lang", "cycle_icon_mode", "open_help", "cycle_focus",
		"toggle_play", "step_month", "fork_timeline", "compare_timelines", "unknown_intent",
	}
	for _, intent := range intents {
		m.ClearModals()
		m.Playing = false
		_ = m.executeHubIntent(intent)
	}
	m.ClearModals()
	m.Playing = false
	for _, st := range []wire.ActionAvailabilityStatus{
		wire.ActionStatusReady, wire.ActionStatusNeedCash, wire.ActionStatusCooldown,
		wire.ActionStatusInProgress, wire.ActionStatusCompleted, wire.ActionStatusAgeLocked,
	} {
		_ = m.hubBadgeStyle(st)
	}

	// 2. modal_stack.go: adapter Title, SetStickyToast, handleCompactDrawerKey, handleHelpModalKey,
	// handleEducationWheel (all 4 steps), CloseTopModal, HasModal (all derived IDs), quit confirm flow.
	if modalPriority("nonexistent_modal") != -1 {
		t.Fatal("unknown modalPriority should be -1")
	}
	if m.modalAdapter("nonexistent_modal") != nil {
		t.Fatal("unknown modalAdapter should be nil")
	}
	if ad := m.modalAdapter("help"); ad == nil || ad.Title("en") == "" || ad.Title("ru") == "" {
		t.Fatal("help modalAdapter Title empty")
	}
	m.openModal("nonexistent_modal")
	m.popModal("nonexistent_modal")
	m.openModal("drawer_compact")
	m.openModal("too_small")

	var nilModel *Model
	if nilModel.HasModal("help") || m.HasModal("") {
		t.Fatal("nil/empty HasModal should be false")
	}
	for _, id := range []string{"too_small", "drawer_compact", "end_screen", "interrupt", "opportunity", "preview", "help"} {
		_ = m.HasModal(id)
	}
	m.openModal("help")
	_ = m.CloseTopModal()
	_ = m.CloseTopModal() // when empty

	// Sticky toast & effectiveToast paths.
	m.SetStickyToast("Sticky alert", ToastWarning)
	m.StatusMsg = ""
	if got := m.effectiveToast(); got.Text != "Sticky alert" {
		t.Fatalf("effectiveToast sticky = %+v", got)
	}
	m.StatusMsg = "Ad-hoc status"
	if got := m.effectiveToast(); got.Text != "Ad-hoc status" {
		t.Fatalf("effectiveToast ad-hoc = %+v", got)
	}
	m.ClearToast()

	// Quit confirm: 1st q sets pending, esc cancels, 2nd q quits.
	_, _ = m.handleQuitConfirm()
	if !m.QuitConfirmPending {
		t.Fatal("expected QuitConfirmPending=true")
	}
	if !m.resetQuitConfirm("esc") || m.QuitConfirmPending {
		t.Fatal("expected esc to cancel QuitConfirmPending")
	}
	_, _ = m.handleQuitConfirm()
	_, _ = m.handleQuitConfirm()
	if !m.Quitting {
		t.Fatal("expected 2nd q to set Quitting=true")
	}
	m.Quitting = false

	// Compact drawer keys & Help modal keys.
	m.ShowDrawer = true
	for _, k := range []string{"down", "up", "pgdown", "pgup", "end", "home", "l", "l", "w", "i", "esc"} {
		_, _ = m.handleCompactDrawerKey(k)
		m.CloseModal("status_inspector")
	}
	m.openModal("help")
	for _, k := range []string{"down", "up", "pgdown", "pgup", "end", "home", "esc"} {
		_, _ = m.handleHelpModalKey(k)
	}

	// Education wheel across all 4 steps (0..3).
	m.OpenEducationModal()
	for step := 0; step < 4; step++ {
		m.EduStep = step
		m.handleEducationWheel(1)
		m.handleEducationWheel(-1)
	}
	m.CloseModal("education")

	// 3. active_processes_modal.go: routeToActiveProcessTab (all cases) + cancelActiveProcess (all cases).
	for _, rt := range []string{
		"life:career", "life:education", "life:housing", "life:sanctuary",
		"money:business", "money:businesses", "world:mobility", "world:atlas",
		"people:secrets", "people:kinship", "people:social", "other",
	} {
		m.routeToActiveProcessTab(wire.ActiveProcessDTO{RouteTab: rt})
		m.ClearModals()
	}
	_ = m.cancelActiveProcess(wire.ActiveProcessDTO{Cancellable: false})
	_ = m.cancelActiveProcess(wire.ActiveProcessDTO{
		Cancellable:   true,
		CancelCmd:     "unknown_cancel_cmd",
		CancelPayload: map[string]any{"id": "x"},
	})
	// Valid cancel on an active passion project or queued action.
	rawPass, _ := sim.MarshalPayload(sim.StartPassionProjectPayload{Kind: modern.PassionWoodenSailboat, Title: "Cancel Me"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartPassionProject, Payload: rawPass})
	for _, pr := range m.queryActiveProcesses() {
		if pr.Cancellable {
			_ = m.cancelActiveProcess(pr)
			m.CloseModal("preview")
			break
		}
	}
}

func TestV450DeepGapsSecretsHOFMemoirStatusItemsAndCaches(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450702)
	tmpDir := t.TempDir()
	store, err := sim.OpenTimelineArchive(context.Background(), filepath.Join(tmpDir, "timelines.db"))
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = store.Close() }()
	m.TimelineStore = store
	m.initRootTimelineBranch()

	// 1. Seed SecretsStoreComponent with OwnSecrets (active + NDA + exposed), LeverageSecrets, InsiderTips, ActiveOps!
	ws := eng.State
	actorID := ws.ActiveActorID
	var otherID kernel.EntityID
	for _, rel := range ws.Graph.Outgoing(actorID, kernel.RelPartner) {
		otherID = rel.To
		break
	}
	var mktID kernel.EntityID
	if mkts := eng.QueryMarkets("en", 0, 5); len(mkts.Equities) > 0 {
		mktID = mkts.Equities[0].MarketID
	}
	secPool, sc, okSec := modern.FindSecretsStore(ws, eng.Components)
	if !okSec || secPool == nil {
		secPool = ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: modern.SecretsPoolDefID, Alive: true, CreatedAt: 1})
		sc = modern.SecretsStoreComponent{}
	}
	sc.CounterIntelActorID = actorID
	sc.CounterIntelUntilTick = ws.Clock.Tick + 6
	sc.Secrets = append(sc.Secrets,
		modern.SecretRecord{
			ID: "sec_own_1", SubjectID: actorID, Category: modern.SecretCatFinancial, Kind: modern.SecretKindUndeclaredOffshore,
			Severity: 80, EvidenceStrength: 75, HolderIDs: []kernel.EntityID{otherID},
			CreatedTick: 1, NDAExpiresTick: ws.Clock.Tick + 12,
		},
		modern.SecretRecord{
			ID: "sec_own_2", SubjectID: actorID, Category: modern.SecretCatPersonal, Kind: modern.SecretKindHiddenAffair,
			Severity: 55, EvidenceStrength: 45, HolderIDs: []kernel.EntityID{otherID},
			CreatedTick: 1, ExposedTick: ws.Clock.Tick,
		},
		modern.SecretRecord{
			ID: "sec_lev_1", SubjectID: otherID, Category: modern.SecretCatFinancial, Kind: modern.SecretKindAccountingFraud,
			Severity: 78, EvidenceStrength: 72, HolderIDs: []kernel.EntityID{actorID},
			CreatedTick: 1,
		},
	)
	sc.IntelDossiers = append(sc.IntelDossiers, modern.IntelKnowledgeRecord{
		ViewerID: actorID, SecretID: "sec_lev_1", Tier: modern.IntelConfirmed, LastUpdatedTick: 1,
	})
	sc.InsiderTips = append(sc.InsiderTips, modern.InsiderTipRecord{
		ID: "tip_1", HolderID: actorID, MarketID: mktID, PredictedDirection: 1, MagnitudeBps: 850, ExpiresTick: ws.Clock.Tick + 6,
	})
	sc.ActiveOps = append(sc.ActiveOps, modern.CovertOpRecord{
		ID: "op_1", OperatorID: actorID, TargetID: otherID, OpKind: modern.CovertOpPIBasic, StartedTick: 1, ResolveTick: ws.Clock.Tick + 3,
	})
	_ = kernel.SetComponent(secPool, eng.Components, modern.CompSecrets, sc)

	m.OpenSecretsModal()
	for tab := 0; tab < 3; tab++ {
		m.SecretsTab = tab
		m.SecretsCursor = 0
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.SecretsShowSandbox = true
			if out := ansi.Strip(m.RenderSecretsModal(120, 36)); len(out) == 0 {
				t.Fatalf("empty populated RenderSecretsModal tab=%d %s", tab, lang)
			}
			m.SecretsShowSandbox = false
			_ = m.RenderSecretsModal(84, 24)
		}
		m.Lang = "en"
		for _, k := range []string{"n", "d", "c", "b", "k", "s", "p", "e", "x", "o", "down", "up"} {
			_, _ = m.handleSecretsModalKey(k)
			m.CloseModal("preview")
			if !m.HasModal("secrets") {
				m.OpenSecretsModal()
				m.SecretsTab = tab
			}
		}
	}
	m.CloseModal("secrets")

	// 2. Hall of Fame: upsert 2 completed lives so Ledger, TrophyWall, CompareLives, and StartNewLifeInEvolvedWorld all run!
	rec1 := sim.HallOfFameRecord{
		ID: "hof_1", TimelineID: "tl_1", ActorEntityID: 1001, FullNameEN: "Ada First", FullNameRU: "Ада Первая",
		BirthCountryISO3: "USA", FinalCountryISO3: "USA", BirthYear: 2000, EndYear: 2082, AgeYears: 82,
		Outcome: "deceased", PeakNetWorthUSD: 50_000_000, FinalNetWorthUSD: 40_000_000,
		ChildrenCount: 2, CountriesLived: 2, VerifiedIronman: true, ScenarioMedal: "gold",
	}
	rec2 := sim.HallOfFameRecord{
		ID: "hof_2", TimelineID: "tl_2", ActorEntityID: 1002, FullNameEN: "Ben Second", FullNameRU: "Бен Второй",
		BirthCountryISO3: "GBR", FinalCountryISO3: "USA", BirthYear: 2005, EndYear: 2075, AgeYears: 70,
		Outcome: "retired", PeakNetWorthUSD: 12_000_000, FinalNetWorthUSD: 10_000_000,
		ChildrenCount: 1, CountriesLived: 3, TotalCharityUSD: 500_000,
	}
	_ = store.UpsertHallOfFame(context.Background(), rec1)
	_ = store.UpsertHallOfFame(context.Background(), rec2)
	m.OpenHallOfFameModal()
	for tab := 0; tab < 3; tab++ {
		m.HOFTab = tab
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			if out := ansi.Strip(m.RenderHallOfFameModal(120, 36)); len(out) == 0 {
				t.Fatalf("empty populated HOF tab=%d %s", tab, lang)
			}
		}
		m.Lang = "en"
		for _, k := range []string{"down", "up", "a", "[", "b", "]", "f", "s", "pgdown", "pgup"} {
			_, _ = m.handleHallOfFameKey(k)
		}
	}
	// Exercise fallback queryCompareLives without engine.
	bareHOF := &Model{HOFEntries: []sim.HallOfFameRecord{rec1, rec2}}
	if diff, ok := bareHOF.queryCompareLives("hof_1", "hof_2"); !ok || diff.AgeDelta != 12 {
		t.Fatalf("fallback queryCompareLives failed: %+v ok=%v", diff, ok)
	}
	if _, ok := bareHOF.queryCompareLives("hof_1", "missing"); ok {
		t.Fatal("expected missing compare life to return false")
	}
	_ = bareHOF.queryTrophyWall()
	m.CloseModal("hall_of_fame")

	// StartNewLifeInEvolvedWorld on a dedicated model so it doesn't disturb other state.
	mEv, _ := v450NewRichModel(t, 450703)
	mEv.TimelineStore = store
	_ = mEv.StartNewLifeInEvolvedWorld()
	mEv.Playing = false

	// 3. items_view.go: ALL localizedItemSlot values + runMonthlyAutoInvest modes 1..4 + cash surplus & net income.
	allSlots := []string{
		"computer", "furniture", "phone", "micro_mobility", "transport", "appliance", "utility", "climate",
		"wardrobe", "luxury_watch", "art_collection", "fitness_gear", "arts_gear", "maker_gear", "transit_pass",
		"health_plan", "coaching", "legal_retainer", "property_ins", "life_ins", "home_gym", "air_water_filter",
		"home_security", "sleep_system", "home_medical", "ev_charger", "wine_cellar", "collector_car",
		"marine_vessel", "aircraft", "gym_club", "personal_trainer", "domestic_staff", "concierge_medicine",
		"private_security", "wealth_manager", "martial_arts_gear", "camera_gear", "garden_gear", "sailing_craft", "other",
	}
	for _, sl := range allSlots {
		if localizedItemSlot(sl, false) == "" || localizedItemSlot(sl, true) == "" {
			t.Errorf("localizedItemSlot(%q) empty", sl)
		}
	}
	m.AutoInvestPct = 20
	m.AutoInvestReserveMonths = 3
	for _, basis := range []string{config.AutoInvestBasisCashSurplus, config.AutoInvestBasisNetIncome} {
		m.AutoInvestBasis = basis
		for mode := 1; mode <= 4; mode++ {
			m.AutoInvestMode = mode
			m.runMonthlyAutoInvest()
			_ = m.autoInvestRuleSummary(false)
			_ = m.autoInvestRuleSummary(true)
		}
	}
	m.AutoInvestMode = 0

	// 4. status_modal.go: renderVitalModifiersSection + renderWorkPromoSection (employed) + executeStatusRemediation.
	mods := []sim.VitalModRow{
		{SourceText: "Gym Habit", Value: 2.5, Op: kernel.ModAdd, ExpiresText: "6m"},
		{SourceText: "Burnout Penalty", Value: -0.15, Op: kernel.ModMul},
	}
	if len(m.renderVitalModifiersSection(70, "Modifiers", mods)) < 3 {
		t.Fatal("renderVitalModifiersSection too short")
	}
	if m.renderVitalModifiersSection(70, "Empty", nil) != nil {
		t.Fatal("empty renderVitalModifiersSection should be nil")
	}
	_ = m.renderWorkPromoSection(70, sim.VitalStatusBreakdownView{
		Employed:            true,
		CareerRoleText:      "Engineer",
		NextCareerText:      "Senior Engineer",
		PromotionEligible:   true,
		PromotionOdds:       0.55,
		PromotionStatusText: "Ready",
		CareerPerformance:   82,
		CareerTenureMonths:  24,
		EfficiencyMult:      1.05,
	})
	_ = m.renderWorkPromoSection(70, sim.VitalStatusBreakdownView{
		Employed:          true,
		CareerRoleText:    "Analyst",
		PromotionEligible: false,
		EfficiencyMult:    0.75,
	})
	for _, rem := range []sim.VitalRemediationAction{
		{Available: true, CommandType: sim.CmdSetFocus, PayloadJSON: `{"focus":"recover"}`},
		{Available: true, CommandType: "open_housing_modal"},
		{Available: false, Reason: "Locked"},
	} {
		_ = m.executeStatusRemediation(rem)
		m.CloseModal("preview")
	}

	// 5. memoir.go: resolveBiographySaveDir, matchesDeskChronicleCategory, SaveBiographyToDisk (md/html/json + error), renderCatalogStr.
	m.BookSaveDir = ""
	if m.resolveBiographySaveDir() == "" {
		t.Fatal("resolveBiographySaveDir empty")
	}
	m.BookSaveDir = tmpDir
	for _, fm := range []string{"md", "html", "json"} {
		m.MemoirExportFormat = fm
		m.MemoirVoice = "first_person"
		m.MemoirScope = "dynasty_saga"
		if _, err := m.SaveBiographyToDisk(); err != nil {
			t.Fatalf("SaveBiographyToDisk(%s) failed: %v", fm, err)
		}
	}
	// Error path: BookSaveDir points to a regular file.
	badDirFile := filepath.Join(tmpDir, "not-a-dir")
	_ = os.WriteFile(badDirFile, []byte("x"), 0o600)
	m.BookSaveDir = badDirFile
	if _, err := m.SaveBiographyToDisk(); err == nil {
		t.Fatal("expected SaveBiographyToDisk into file path to fail")
	}
	bareMem := &Model{}
	if _, err := bareMem.SaveBiographyToDisk(); err == nil {
		t.Fatal("expected nil-client SaveBiographyToDisk to fail")
	}
	if bareMem.renderCatalogStr("k", nil) != "k" {
		t.Fatal("bare renderCatalogStr mismatch")
	}
	for _, cat := range []string{"", "all", "everything", "career", "finance", "family", "health", "world", "custom"} {
		_ = matchesDeskChronicleCategory(kernel.ChronicleEntry{Category: "career"}, cat)
		_ = matchesDeskChronicleCategory(kernel.ChronicleEntry{Category: "world", WorldNews: true}, cat)
	}

	// 6. model_timelines_render.go helpers: marketBuyPresetLabel, marketBuyQty, nextLifestyle.
	hud := m.cachedHUD()
	eqSample := sim.EquityRow{Price: 10_000, Currency: hud.CashCurrency}
	for idx := 0; idx <= 4; idx++ {
		m.MarketBuyPresetIdx = idx
		_ = m.marketBuyPresetLabel(false)
		_ = m.marketBuyPresetLabel(true)
		_ = m.marketBuyQty(eqSample, hud)
	}
	_ = m.marketBuyQty(sim.EquityRow{Price: 0}, hud)
	for _, ls := range []string{sim.LifestyleFrugal, sim.LifestyleModest, sim.LifestyleComfortable, sim.LifestyleLuxury, sim.LifestyleUltra, "other"} {
		if nextLifestyle(ls) == "" {
			t.Errorf("nextLifestyle(%q) empty", ls)
		}
	}

	// 7. snapshot_cache.go, viewport_pane.go, model.go, estate/social/autopilot/pack helpers.
	var nilCache *snapshotCache
	nilCache.Put("a", 1, []byte("x"))
	nilCache.Clear()
	if nilCache.TotalBytes() != 0 || nilCache.Len() != 0 {
		t.Fatal("nil snapshotCache nonzero")
	}
	if _, _, ok := nilCache.NearestAtOrBefore("a", 1); ok {
		t.Fatal("nil NearestAtOrBefore true")
	}
	if _, _, ok := nilCache.NearestRawAtOrBefore("a", 1); ok {
		t.Fatal("nil NearestRawAtOrBefore true")
	}
	sc0 := newSnapshotCache(-1)
	sc0.Put("a", 1, []byte("x"))
	scSmall := newSnapshotCache(10)
	scSmall.Put("a", 1, make([]byte, 20)) // > maxBytes ignored
	scSmall.Put("a", 1, []byte("123456"))
	scSmall.Put("a", 1, []byte("12345"))  // overwrite existing key
	scSmall.Put("a", 2, []byte("123456")) // triggers LRU eviction
	if _, _, ok := scSmall.NearestRawAtOrBefore("a", 5); ok {
		t.Fatal("corrupt gzip should return ok=false")
	}
	scSmall.Clear()

	// viewport_pane.go nil maps & negative offsets.
	mVP := &Model{}
	if mVP.paneOffset("x") != 0 || mVP.maxOffsetForPane("x") != 0 {
		t.Fatal("empty model paneOffset/maxOffset nonzero")
	}
	mVP.setPaneOffset("", 5)
	mVP.setPaneOffset("p1", -5)
	mVP.registerPaneRect("", 0, 0, 5, 5, 5)
	mVP.registerPaneRect("p1", 0, 0, 10, 5, 8)
	mVP.paneMaxOffsets["__cur_bond"] = 1
	mVP.resetModalPaneScrolls()

	// model.go helpers.
	for _, mult := range []int{1, 2, 4, 8, 16, 99} {
		idx := speedIdxForMultiplier(mult)
		_ = speedMultiplierForIdx(idx)
	}
	_ = speedMultiplierForIdx(99)
	if bareMem.stateSummary().HasState || bareMem.formatMoney(100, "USD") == "" {
		t.Fatal("bare model stateSummary/formatMoney failed")
	}

	// Misc helpers: circleBWForPrio, autopilotModeLabel, estateScaledAmount, pack_manager_modal enter apply.
	for _, p := range []string{"close", "active", "casual", "distant", "other"} {
		_ = circleBWForPrio(p)
	}
	for _, am := range []string{sim.MilestoneModeAll, sim.MilestoneModeStandard, sim.MilestoneModeMinimal, sim.MilestoneModeOff, "custom"} {
		_ = m.autopilotModeLabel(am)
	}
	for tier := 0; tier < 4; tier++ {
		m.EstateAmountTierIdx = tier
		_ = m.estateScaledAmount(100_000)
	}
	mPack, _ := v450NewRichModel(t, 450704)
	mPack.PackDirs = []string{" ", tmpDir, tmpDir}
	mPack.OpenPackManagerModal()
	mPack.PackManagerItems = append(mPack.PackManagerItems, sim.PackInfo{
		ID: "bad.mod", Name: "Bad Mod", Valid: false, Error: "yaml parse failed",
	})
	mPack.PackManagerCursor = len(mPack.PackManagerItems) - 1
	_ = mPack.RenderPackManagerModal(120, 36)
	_, _ = mPack.handlePackManagerKey("enter")
	mPack.CloseModal("pack_manager")
}
