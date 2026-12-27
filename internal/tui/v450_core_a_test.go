package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

func v450NewRichModel(t *testing.T, seed uint64) (*Model, *sim.Engine) {
	t.Helper()
	eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         30,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     100_000_000,
		StartingEducation:   85,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.State.PendingInterrupts = nil

	// Attach a living spouse + child + business + pet + loan so every modal/preview has live data.
	ws := eng.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)

	spouse := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":     85,
			"core:stat:stress":     20,
			"core:stat:education":  75,
			"core:stat:reputation": 30,
		},
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Alex Mercer"),
			"ru": kernel.StrParam("Алекс Мерсер"),
		}),
	})
	_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:         "Alex Mercer",
		FullNameRU:         "Алекс Мерсер",
		AgeYears:           30,
		BirthTick:          pc.BirthTick,
		BiologicalSex:      modern.BioSexMale,
		GenderIdentity:     modern.GenderMan,
		ResidenceCityID:    pc.ResidenceCityID,
		ResidenceCountryID: pc.ResidenceCountryID,
	})
	relSpouse := ws.Graph.Add(kernel.Relation{
		From: act.ID, To: spouse.ID, Kind: kernel.RelPartner, Strength: 88,
		Meta: map[string]float64{modern.MetaRomance: 85}, CreatedAt: 1,
	})
	modern.SetRelationStage(relSpouse, modern.StageMarried, 1)

	child := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health": 92,
			"core:stat:stress": 10,
		},
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Sam Mercer"),
			"ru": kernel.StrParam("Сэм Мерсер"),
		}),
	})
	_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:         "Sam Mercer",
		FullNameRU:         "Сэм Мерсер",
		AgeYears:           5,
		BirthTick:          ws.Clock.Tick - 60,
		BiologicalSex:      modern.BioSexFemale,
		GenderIdentity:     modern.GenderWoman,
		ResidenceCityID:    pc.ResidenceCityID,
		ResidenceCountryID: pc.ResidenceCountryID,
	})
	ws.Graph.Add(kernel.Relation{From: act.ID, To: child.ID, Kind: kernel.RelChild, Strength: 90, CreatedAt: 1})

	// Add friend for co-founder candidate list.
	for i := 0; i < 2; i++ {
		fr := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			Alive: true,
			BaseStats: map[kernel.StatID]float64{
				"core:stat:health":     85,
				"core:stat:education":  80,
				"core:stat:reputation": 40,
			},
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(fmt.Sprintf("Friend %d", i+1)),
				"ru": kernel.StrParam(fmt.Sprintf("Друг %d", i+1)),
			}),
		})
		_ = kernel.SetComponent(fr, eng.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN:         fmt.Sprintf("Friend %d", i+1),
			FullNameRU:         fmt.Sprintf("Друг %d", i+1),
			AgeYears:           29,
			BirthTick:          pc.BirthTick + 12,
			ResidenceCityID:    pc.ResidenceCityID,
			ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: act.ID, To: fr.ID, Kind: kernel.RelFriend, Strength: 75, CreatedAt: 1})
	}

	// Start a business and adopt a dog.
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		SectorID:    "tech",
		SeedCapital: 5_000_000,
	})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
	rawPet, _ := sim.MarshalPayload(sim.AdoptPetPayload{Species: modern.PetSpeciesDog, Origin: modern.PetOriginShelter})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAdoptPet, Payload: rawPet})

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = TabDesk
	return m, eng
}

func TestV450PreviewOptionsAllCommandsAndFamilyToggle(t *testing.T) {
	t.Parallel()

	m, _ := v450NewRichModel(t, 450101)

	// Guard checks on nil client / zero amount.
	if got := m.scaledUSDToLocal(0); got != 0 {
		t.Fatalf("scaledUSDToLocal(0) = %d, want 0", got)
	}
	bare := &Model{}
	if bare.scaledUSDToLocal(1000) != 1000 || bare.hasLivingPartner() {
		t.Fatal("bare model preview option helpers failed")
	}
	if _, ok := bare.previewPartnerRelocateOdds(0, ""); ok {
		t.Fatal("bare previewPartnerRelocateOdds should be false")
	}
	if b, opts := bare.buildPreviewOptions(); b != "" || opts != nil {
		t.Fatal("bare buildPreviewOptions should be empty")
	}

	// Pick live IDs from model queries (strictly foreign country so cross-border checks match).
	world := m.cachedWorld()
	var foreignCityID kernel.EntityID
	var foreignISO string
	for _, ci := range world.Cities {
		if !ci.IsCurrent && ci.CountryISO3 != "USA" {
			foreignCityID = ci.CityID
			foreignISO = ci.CountryISO3
			break
		}
	}
	var foreignGlobalCityID string
	for _, gci := range m.client().SearchGlobalCities("en", "", 200) {
		if gci.CountryISO3 != "USA" {
			foreignGlobalCityID = gci.CityID
			break
		}
	}
	var bizID kernel.EntityID
	if biz := m.cachedBusinesses(); len(biz) > 0 {
		bizID = biz[0].BusinessID
	}

	// Exercise EVERY switch branch in buildPreviewOptions + handlePreviewOptionKey + renderPreviewOptionLines in EN and RU.
	cases := []struct {
		name    string
		cmdType string
		payload any
		keys    []string
	}{
		{"relocate", sim.CmdRelocate, sim.RelocatePayload{TargetCityID: foreignCityID}, []string{"p", "p", "p", "right", "left"}},
		{"promote_relocate", sim.CmdPromoteAndRelocate, sim.PromoteAndRelocatePayload{GlobalCityID: foreignGlobalCityID}, []string{"p", "p"}},
		{"adopt_pet", sim.CmdAdoptPet, sim.AdoptPetPayload{Species: modern.PetSpeciesCat}, []string{"o", "o"}},
		{"train_pet", sim.CmdTrainPet, sim.TrainPetPayload{PetID: "pet_1"}, []string{"1", "2", "3"}},
		{"sabbatical", sim.CmdStartSabbatical, sim.SabbaticalPayload{Months: 0}, []string{"o", "o", "p", "p"}},
		{"rehab", sim.CmdRehabProgram, sim.RehabProgramPayload{}, []string{"o", "o"}},
		{"prepay_loan", sim.CmdPrepayLoan, sim.PrepayLoanPayload{LoanID: 1, Amount: 50_000}, []string{"1", "2", "3", "4"}},
		{"withdraw_ret", sim.CmdWithdrawRetirement, sim.WithdrawRetirementPayload{CountryISO3: "USA", Amount: 50_000}, []string{"1", "2", "3", "4"}},
		{"offshore", sim.CmdOffshoreTransfer, sim.OffshoreTransferPayload{Jurisdiction: "CHE", AmountUSD: 1_000_000}, []string{"o", "p", "p"}},
		{"charity", sim.CmdDonateCharity, sim.DonateCharityPayload{Amount: 50_000}, []string{"1", "2", "3", "4"}},
		{"foundation", sim.CmdCreateFoundation, sim.CreateFoundationPayload{Amount: 500_000}, []string{"1", "2", "3", "4"}},
		{"child_trust", sim.CmdCreateChildTrust, sim.CreateChildTrustPayload{Amount: 100_000}, []string{"1", "2", "3", "4"}},
		{"angel", sim.CmdInvestAngel, sim.InvestAngelPayload{OfferSlot: 0, TicketUSD: 1_000_000}, []string{"1", "2", "3", "4"}},
		{"lp_fund", sim.CmdCommitLPFund, sim.CommitLPFundPayload{OfferSlot: 0, CommitmentUSD: 5_000_000}, []string{"1", "2", "3", "4"}},
		{"cofounder", sim.CmdRecruitCofounder, sim.RecruitCofounderPayload{BusinessID: bizID, EquityBps: 1000}, []string{"o", "p", "p"}},
		{"acquire_firm", sim.CmdAcquireFirm, sim.AcquireFirmPayload{BuyerBusinessID: bizID, LeveragePct: 0}, []string{"o", "p", "p"}},
		{"funding_round", sim.CmdRaiseFundingRound, sim.RaiseFundingRoundPayload{BusinessID: bizID}, []string{"1", "2", "3", "4"}},
		{"ipo", sim.CmdTakeCompanyPublic, sim.TakeCompanyPublicPayload{BusinessID: bizID}, []string{"1", "2", "3", "4"}},
		{"biz_debt", sim.CmdTakeBusinessDebt, sim.TakeBusinessDebtPayload{BusinessID: bizID, Amount: 500_000}, []string{"1", "2", "3", "4"}},
		{"biz_levers", sim.CmdSetBusinessLevers, sim.SetBusinessLeversPayload{BusinessID: bizID}, []string{"1", "2", "3", "4", "1"}},
		{"foreign_sub", sim.CmdOpenForeignSubsidiary, sim.OpenForeignSubsidiaryPayload{BusinessID: bizID, TargetISO3: foreignISO}, []string{"o", "o"}},
		{"lobby", sim.CmdLobbyPolicy, sim.LobbyPolicyPayload{Target: sim.LobbyTargetTaxRelief}, []string{"o", "o", "o"}},
		{"research_ip", sim.CmdPublishPaper, sim.PublishPaperPayload{}, []string{"2", "3", "1"}},
	}

	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, tc := range cases {
			raw, err := sim.MarshalPayload(tc.payload)
			if err != nil {
				t.Fatalf("marshal %s: %v", tc.name, err)
			}
			m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: tc.cmdType, Payload: raw})
			banner, opts := m.buildPreviewOptions()
			if len(opts) == 0 {
				t.Errorf("[%s] %s returned 0 preview options", lang, tc.name)
				continue
			}
			if banner == "" {
				t.Errorf("[%s] %s returned empty banner", lang, tc.name)
			}
			// Render narrow to trigger multi-row wrap & click hitboxes.
			lines, hits := renderPreviewOptionLines(m, 34)
			if len(lines) == 0 || len(hits) == 0 {
				t.Errorf("[%s] %s renderPreviewOptionLines empty", lang, tc.name)
			}
			if hits[0].cb != nil {
				_ = hits[0].cb(m)
			}
			for _, k := range tc.keys {
				m.handlePreviewOptionKey(k)
			}
		}
	}

	// Preview modal keys (scroll, lang, icon, family toggle across all 5 cross-border cmds, minimize, esc).
	m.Lang = "en"
	crossBorder := []struct {
		cmdType string
		payload any
	}{
		{sim.CmdApplyVisa, sim.ApplyVisaPayload{TargetISO3: "GBR"}},
		{sim.CmdEnrollEducation, sim.EnrollEducationPayload{TargetCountryISO3: "GBR"}},
		{sim.CmdRelocate, sim.RelocatePayload{TargetCityID: foreignCityID}},
		{sim.CmdPromoteAndRelocate, sim.PromoteAndRelocatePayload{GlobalCityID: foreignGlobalCityID}},
		{sim.CmdRequestICT, sim.RequestICTPayload{GlobalCityID: foreignGlobalCityID}},
	}
	for _, cb := range crossBorder {
		raw, _ := sim.MarshalPayload(cb.payload)
		m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: cb.cmdType, Payload: raw})
		elig, acc1 := m.canTogglePreviewFamily()
		if !elig {
			t.Errorf("expected %s to be family-toggle eligible", cb.cmdType)
			continue
		}
		_, _ = m.handlePreviewModalKey("f")
		_, acc2 := m.canTogglePreviewFamily()
		if acc2 == acc1 {
			t.Errorf("expected %s 'f' key to toggle AccompanyFamily", cb.cmdType)
		}
	}
	for _, k := range []string{"down", "up", "pgdown", "pgup", "end", "home", "v", "l", "esc"} {
		_, _ = m.handlePreviewModalKey(k)
	}
	// buildScaleTierOpts with base < 10_000 and maxCap < base*10.
	tiers := buildScaleTierOpts(100, 50_000, func(kernel.Amount) {})
	if len(tiers) != 4 {
		t.Fatalf("buildScaleTierOpts len = %d, want 4", len(tiers))
	}
}

func TestV450ModalStackWheelMinimizeAndMouseDispatch(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450102)

	// Exercise EVERY modal spec in canonicalModalSpecs: title EN/RU, wheel up/down, clearNotice, onClose.
	for _, spec := range canonicalModalSpecs {
		if spec.title != nil {
			if spec.title(m, false) == "" || spec.title(m, true) == "" {
				t.Errorf("modal spec %s empty title", spec.id)
			}
		}
		if spec.clearNotice != nil {
			spec.clearNotice(m)
		}
		if spec.handleWheel != nil {
			spec.handleWheel(m, 1)
			spec.handleWheel(m, -1)
		}
		if spec.onClose != nil {
			spec.onClose(m)
		}
	}

	// Exercise minimizedModalID for every MinimizedModalKind (including unknown default).
	for kind := MinimizedModalKind(0); kind <= MinimizedBusinessLevers+1; kind++ {
		id := minimizedModalID(kind)
		if kind <= MinimizedBusinessLevers && id == "" {
			t.Errorf("minimizedModalID(%d) returned empty", kind)
		}
		if kind > MinimizedBusinessLevers && id != "" {
			t.Errorf("unknown kind returned %q", id)
		}
	}

	// Minimize and Reopen EVERY minimizable modal ID cleanly!
	minimizableIDs := []string{
		"mortgage", "housing", "credit", "retirement", "crime", "civic",
		"job_search", "credentials", "plans", "dating", "finance", "dispute",
		"contraception", "social_circles", "identity", "family_plan", "estate",
		"mobility", "wedding", "travel", "family_tree", "bucket_list",
		"autoinvest", "liquidation", "lifestyle", "status_inspector",
		"parenting", "elder_care", "family_office", "remittance", "secrets",
		"visa_matrix", "city_compare", "tax_fire_sim", "business_levers",
		"education",
	}
	for _, id := range minimizableIDs {
		m.openModal(id)
		m.MinimizeActiveModal()
		if len(m.MinimizedModals) == 0 {
			t.Errorf("MinimizeActiveModal(%s) did not park modal", id)
			continue
		}
		m.ReopenMinimizedModal(0)
		m.CloseModal(id)
	}
	// Also preview minimize/reopen.
	rawPet, _ := sim.MarshalPayload(sim.AdoptPetPayload{Species: modern.PetSpeciesDog})
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdAdoptPet, Payload: rawPet})
	m.MinimizeActiveModal()
	if len(m.MinimizedModals) == 0 {
		t.Fatal("expected minimized preview modal")
	}
	m.ReopenMinimizedModal(0)
	m.CloseModal("preview")

	// Mouse wheel scrolling across EVERY ActiveTab (and sub-modes).
	tabs := []Tab{TabDesk, TabCareer, TabBusiness, TabMarkets, TabItems, TabCashflow, TabSocial, TabWorld}
	for _, tab := range tabs {
		m.ActiveTab = tab
		m.clearHits()
		_, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown, X: 0, Y: 0})
		_, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp, X: 0, Y: 0})
	}
	// Sub-modes for Markets (Pro equities + Pro bonds), Business (launch), Items (owned).
	m.ActiveTab = TabMarkets
	m.ProMarketsMode = true
	m.MarketsFocusBonds = false
	_, _ = m.handleWheel(1, 0, 0)
	m.MarketsFocusBonds = true
	_, _ = m.handleWheel(1, 0, 0)
	m.ActiveTab = TabBusiness
	m.BizFocusLaunch = true
	_, _ = m.handleWheel(1, 0, 0)
	m.ActiveTab = TabItems
	m.ItemsFocusCatalog = false
	_, _ = m.handleWheel(1, 0, 0)

	// PaneRect wheel scrolling for special synced pane IDs.
	for _, pid := range []string{"desk_story", "journal_graph_events", "life_dossier", "memoir_body", "actions_hub_list"} {
		m.paneRects = []kit.PaneRect{{ID: pid, X1: 0, Y1: 0, X2: 40, Y2: 20, MaxOffset: 15}}
		_, _ = m.handleWheel(1, 5, 5)
		_, _ = m.handleWheel(-1, 5, 5)
	}
	m.paneRects = nil

	// Left-click dispatch against rendered Desk frame hitboxes + non-press mouse event ignored.
	m.ActiveTab = TabDesk
	m.clearHits()
	_, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease, X: 5, Y: 1})
	_ = m.RenderFrame()
	if len(m.hits) > 0 {
		h := m.hits[0]
		_, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: h.X1, Y: h.Y1})
	}
	_ = eng
}

func TestV450ModelUpdateLifecycleShortcutsErrorsAndClientExt(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450103)

	// Init, autoTickMsg, previewDebounceMsg, Ctrl+L, Ctrl+C.
	if m.Init() != nil {
		t.Fatal("Init when not playing should return nil")
	}
	m.Playing = true
	if m.Init() == nil {
		t.Fatal("Init when playing should return tick cmd")
	}
	// Stale seq ignored.
	_, _ = m.Update(autoTickMsg{seq: m.AutoTickSeq + 99})
	// Matching seq advances one tick.
	beforeTick := eng.State.Clock.Tick
	_, _ = m.Update(autoTickMsg{seq: m.AutoTickSeq})
	if eng.State.Clock.Tick < beforeTick {
		t.Fatal("autoTickMsg regressed tick")
	}
	m.Playing = false

	// queuePreview + previewDebounceMsg + Ctrl+L live re-preview.
	rawPet, _ := sim.MarshalPayload(sim.AdoptPetPayload{Species: modern.PetSpeciesDog})
	_ = m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdAdoptPet, Payload: rawPet})
	_, _ = m.Update(previewDebounceMsg{seq: m.PreviewSeq})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
	m.CloseModal("preview")

	// ViewportTier checks.
	m.Width, m.Height = 60, 18
	if m.ViewportTier() != TierTooSmall {
		t.Fatalf("expected TierTooSmall, got %v", m.ViewportTier())
	}
	m.Width, m.Height = 84, 24
	if m.ViewportTier() != TierCompact {
		t.Fatalf("expected TierCompact, got %v", m.ViewportTier())
	}
	m.Width, m.Height = 120, 36
	if m.ViewportTier() != TierWide {
		t.Fatalf("expected TierWide, got %v", m.ViewportTier())
	}

	// ToggleAutopilot (on -> off), ResumeAutopilotFromPause, TogglePlay, SetSpeed, CycleIconMode, CycleColorPolarity.
	_ = m.ToggleAutopilot()
	_ = m.ResumeAutopilotFromPause()
	_ = m.ToggleAutopilot()
	m.Playing = false
	_ = m.TogglePlay()
	_ = m.SetSpeed(2)
	_ = m.TogglePlay()
	m.CycleIconMode()
	m.CycleIconMode()
	m.CycleIconMode()
	m.CycleColorPolarity()
	m.CycleColorPolarity()
	m.CycleColorPolarity()
	m.Lang = "ru"
	m.CycleIconMode()
	m.CycleColorPolarity()
	m.Lang = "en"

	// Global shortcuts & pane focus cycling across all tabs.
	for _, tab := range []Tab{TabDesk, TabCareer, TabBusiness, TabMarkets, TabItems, TabCashflow, TabSocial, TabWorld} {
		m.ActiveTab = tab
		_ = m.activeTabPanes()
		m.cycleTabPaneFocus(1)
		m.cycleTabPaneFocus(-1)
		m.scrollActiveTabPane(3)
	}
	for _, k := range []string{"1", "2", "3", "4", "5", "6", "pgup", "pgdown", "home", "end", "+", "-", "i", "esc", "c", "c", "c", "f", "v", "l", "l"} {
		_, _ = m.handleKey(k)
	}
	for _, modalKey := range []struct {
		key string
		id  string
	}{
		{"?", "help"},
		{"f2", "settings"},
		{"f4", "hall_of_fame"},
		{"ctrl+n", "notifications"},
		{"/", "actions_hub"},
		{"ctrl+g", "global_search"},
		{"j", "journal_graph"},
		{"e", "life_review"},
		{"w", "status_inspector"},
	} {
		_, _ = m.handleKey(modalKey.key)
		if !m.HasModal(modalKey.id) {
			t.Errorf("key %q did not open modal %q", modalKey.key, modalKey.id)
		}
		m.CloseModal(modalKey.id)
	}

	// error_format.go: all OS errors + pack errors in EN & RU + nil guards.
	if m.formatUIError(nil) != "" || m.formatFileIOError(nil) != "" || m.formatPackError(nil) != "" || isOSFileError(nil) {
		t.Fatal("nil error formatters must return empty/false")
	}
	osErrs := []error{
		os.ErrPermission, os.ErrNotExist, os.ErrExist, os.ErrInvalid,
		syscall.ENOSPC, syscall.EROFS, syscall.ENOTDIR, syscall.ENAMETOOLONG,
		&os.PathError{Op: "open", Path: "/tmp/x", Err: errors.New("other")},
		&os.LinkError{Op: "link", Old: "a", New: "b", Err: errors.New("other")},
		&os.SyscallError{Syscall: "stat", Err: errors.New("other")},
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, e := range osErrs {
			if out := m.formatUIError(e); out == "" {
				t.Errorf("[%s] formatUIError(%v) empty", lang, e)
			}
			if out := m.formatPackError(e); out == "" {
				t.Errorf("[%s] formatPackError(%v) empty", lang, e)
			}
		}
		for _, txt := range []string{
			"", "circular dependency", "missing dep core", "duplicate pack",
			"yaml parse fail", "cannot override builtin", "i18n translation error",
			"no such file", "permission denied", "generic unknown error",
		} {
			if out := m.formatPackErrorText(txt); out == "" {
				t.Errorf("[%s] formatPackErrorText(%q) empty", lang, txt)
			}
		}
	}
	m.Lang = "en"

	// client_extensions.go: Queue/Cancel/QueryPlannedActions, NotificationLog cap & dedup,
	// normalizeCashflowHorizon, markActiveTabPanelsSeen, unlockDot/Plain, birth regions, domains, chronicleCellStyle.
	rawLic, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	plan, err := m.QueuePlannedAction(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic})
	if err != nil || plan.ID == "" {
		t.Fatalf("QueuePlannedAction failed: %+v err=%v", plan, err)
	}
	if len(m.QueryPlannedActions()) == 0 {
		t.Fatal("QueryPlannedActions expected >= 1 item")
	}
	if okC, err := m.CancelPlannedAction(plan.ID); err != nil || !okC {
		t.Fatalf("CancelPlannedAction failed: ok=%v err=%v", okC, err)
	}

	m.recordNotification("", ToastInfo, "")
	for i := 0; i < maxNotificationHistory+5; i++ {
		lvl := ToastLevel(i % 4)
		m.recordNotification(fmt.Sprintf("notif-%d", i), lvl, "")
	}
	if len(m.NotificationLog) != maxNotificationHistory {
		t.Fatalf("NotificationLog len = %d, want %d", len(m.NotificationLog), maxNotificationHistory)
	}
	m.recordNotification(m.NotificationLog[len(m.NotificationLog)-1].Text, ToastInfo, "")

	for _, h := range []string{"month", "ytd", "year", "5y", "birth", "inheritance", "other"} {
		_ = m.queryCashflowForHorizon(h)
	}
	for _, tab := range []Tab{TabDesk, TabCareer, TabBusiness, TabMarkets, TabItems, TabCashflow, TabSocial, TabWorld} {
		m.ActiveTab = tab
		m.seenPanels = map[string]bool{}
		m.markActiveTabPanelsSeen()
	}
	m.Theme.ASCII = true
	if m.unlockDot(true) == "" || m.unlockDotPlain(true) != " *" || m.unlockDot(false) != "" || m.unlockDotPlain(false) != "" {
		t.Fatal("unlockDot ASCII mismatch")
	}
	m.Theme.ASCII = false
	if m.unlockDot(true) == "" || m.unlockDotPlain(true) != " ●" {
		t.Fatal("unlockDot Unicode mismatch")
	}
	if len(tuiBirthRegionOrder()) == 0 || len(m.tuiBirthRegions()) == 0 {
		t.Fatal("birth regions empty")
	}
	if normalizeTUIBirthRegion(sim.BirthRegionCore6) != sim.BirthRegionWholeWorld {
		t.Fatal("core_6 should normalize to whole_world")
	}
	for _, dom := range []string{"life", "career", "education", "finance", "health", "family", "legal", "civic", "world", "autopilot", "unknown"} {
		if canonicalDomainLabel(dom, dom, false) == "" || canonicalDomainLabel(dom, dom, true) == "" {
			t.Errorf("canonicalDomainLabel(%q) empty", dom)
		}
	}
	for _, sent := range []string{"positive", "negative", "warning", "neutral", ""} {
		for _, imp := range []string{"milestone", "notable", "routine", ""} {
			for _, ascii := range []bool{false, true} {
				th := NewThemeWithOptions(ThemeOptions{ASCII: ascii, ForceColorUnicode: true})
				r, _, _, _ := chronicleCellStyle(sim.ChronicleRow{Sentiment: sent, Importance: imp, Tone: "good", Category: "health"}, th, IconsFor(IconUnicode))
				if r == "" {
					t.Errorf("chronicleCellStyle(%q,%q,%v) empty rail", sent, imp, ascii)
				}
			}
		}
	}
}

func TestV450LaunchForkAndTimelineForkSwitchPersistence(t *testing.T) {
	t.Parallel()

	m, _ := v450NewRichModel(t, 450104)
	archivePath := filepath.Join(t.TempDir(), "timelines.db")
	store, err := sim.OpenTimelineArchive(context.Background(), archivePath)
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = store.Close() }()
	m.TimelineStore = store
	m.initRootTimelineBranch()
	m.StepOneMonth()
	m.ForkTimeline()
	if len(m.Timelines) < 2 {
		t.Fatalf("expected >= 2 timelines after ForkTimeline, got %d", len(m.Timelines))
	}
	m.SwitchNextTimeline()

	// Exercise Launch Fork screen navigation & options cleanly.
	m.openModal("launch_fork")
	m.selectLaunchBirthRegion(1)
	m.cycleLaunchBirthRegion(-1)
	m.cycleLaunchBirthRegion(1)
	for _, k := range []string{"1", "2", "3", "tab", "tab", "tab", "shift+tab", "shift+tab", "shift+tab", "i", "e", "k", "w", "r", "up", "down", "left", "right", "g", "t", "v", "l", "l"} {
		_, _ = m.handleLaunchForkKey(k)
	}
	// Render launch screen in all 3 modes (Random, Custom/Sandbox, Scenario) in EN and RU.
	for _, mode := range []string{sim.LaunchModeRandomBirth, sim.LaunchModeCustomBirth, sim.LaunchModeScenario} {
		m.LaunchMode = mode
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			out := ansi.Strip(m.RenderLaunchFork(120, 36))
			if len(out) == 0 {
				t.Fatalf("empty RenderLaunchFork mode=%s lang=%s", mode, lang)
			}
		}
	}
	// Launch weekly challenge cleanly.
	_ = m.launchWeeklyChallenge()
}
