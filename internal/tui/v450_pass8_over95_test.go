package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/config"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"

	tea "github.com/charmbracelet/bubbletea"
)

// TestV450Pass8ViewsModalsCashflowSettings covers uncovered branches in
// views.go, modals.go, cashflow_view.go, and settings_modal.go.
func TestV450Pass8ViewsModalsCashflowSettings(t *testing.T) {
	m, _ := v450NewRichModel(t, 45081)
	m.Width = 120
	m.Height = 32

	// 1. views.go: synthetic MarketsView, CharacterView, WorldView + formatInterviewStageLabel.
	for _, st := range []string{"screen_scheduled", "screening", "final_scheduled", "other"} {
		_ = formatInterviewStageLabel(st, false)
		_ = formatInterviewStageLabel(st, true)
	}

	// MarketsView: empty sector filter message, narrow sparkW=8, FounderLockupLeft, bonds LiveYield1Y/PolicyRate,
	// sovereign moratorium & haircut, offshore min $500K, angel InvestorEdge, unknown debt kind.
	mkts := sim.MarketsView{
		OffshoreBalanceUSD: 0,
		Equities: []sim.EquityRow{
			{
				MarketID: 10, Ticker: "LOCK", Name: "Locked Tech", SectorID: "tech",
				Price: 100_00, OwnedMillis: 1000, FounderLockupLeft: 6,
				History: []kernel.Amount{90_00, 95_00, 100_00},
			},
		},
		Bonds: []sim.BondRow{
			{CountryID: 1, ISO3: "USA", Currency: "USD", PolicyRate: 0.045, LiveYield1Y: 0.052, OwnedPrincipal: 100_000_00, MoratoriumUntilTick: 999},
			{CountryID: 2, ISO3: "ARG", Currency: "USD", PolicyRate: 0.12, OwnedPrincipal: 50_000_00, HaircutCount: 2},
		},
		AngelOffers: []sim.AngelOfferDTO{
			{Slot: 1, DealName: "Neural Seed", InvestorEdge: 0.15, MinTicketUSD: 50_000_00},
		},
		Debts: []sim.DebtRow{
			{Kind: "custom_debt_kind", MonthlyAmt: 500_00, Currency: "USD"},
		},
	}
	m.ProMarketsMode = true
	m.MarketsSectorFilter = "nonexistent_sector_v450"
	if out := m.RenderMarketsTab(mkts, 92, 24, false); !strings.Contains(out, "No equities") {
		t.Fatalf("expected empty sector filter notice in MarketsTab")
	}
	m.MarketsSectorFilter = ""
	m.MarketCursor = 99 // clamps to 0
	m.BondCursor = 99   // clamps to 0
	m.MarketsFocusBonds = false
	_ = m.RenderMarketsTab(mkts, 76, 22, true)
	m.MarketsFocusBonds = true
	_ = m.RenderMarketsTab(mkts, 118, 30, false)

	// CharacterView: EnrolledStudyModeText, SemesterExchangeText, ScholarshipVoucher, ExamRetake, JudicialRestriction,
	// COLACooldown, NotSeekingJob, MonthlyRoyaltyText, MilitaryAcademyText, Severance, ActiveInterview.
	ch := sim.CharacterView{
		FullName:                "Dr. Lin",
		EnrolledDegree:          "phd",
		EnrolledDegreeText:      "PhD",
		DegreeMonthsLeft:        12,
		EnrolledStudyModeText:   "Part-Time",
		SemesterExchangeText:    "Erasmus DEU",
		HasScholarshipVoucher:   true,
		ExamRetakeMonthsLeft:    3,
		JudicialRestrictionNote: "Conflict recusal active",
		COLACooldownMonths:      6,
		NotSeekingJob:           true,
		PublicationsCount:       4,
		PatentsCount:            2,
		MonthlyRoyaltyText:      "$1,200",
		MilitaryAcademyText:     "West Point",
		SeveranceMonthsLeft:     4,
		SeveranceMonthlyText:    "$4,500",
		ActiveInterviewRole:     "Principal Architect",
		ActiveInterviewStage:    "final_scheduled",
	}
	_ = m.RenderCareerTab(ch, 118, 30, false)
	ch.EnrolledDegreeText = ""
	ch.DegreeMonthsLeft = 0
	_ = m.RenderCareerTab(ch, 80, 22, true)

	// WorldView: home city, need cash, active disaster banner, empty lang/rating.
	world := sim.WorldView{
		Countries: []sim.CountryRow{
			{CountryID: 1, ISO3: "USA", Name: "United States", Inflation: -0.01},
			{CountryID: 2, ISO3: "CHE", Name: "Switzerland", Inflation: 0.015},
		},
		Cities: []sim.CityRow{
			{
				CityID: 1, Name: "New York", CountryISO3: "USA", IsCurrent: true,
				ActiveDisasterKind: "hurricane", ActiveDisasterMonthsLeft: 3,
			},
			{
				CityID: 2, Name: "Zurich", CountryISO3: "CHE", IsCurrent: false,
				EligibleNow: true, CanAffordUpfront: false,
			},
		},
	}
	m.paneMaxOffsets = nil
	m.CityCursor = 0
	_ = m.RenderWorldTab(world, 140, 30, false)
	m.CityCursor = 1
	_ = m.RenderWorldTab(world, 110, 26, false)

	// 2. modals.go: LaunchFork quick-start ages (25/35/50) + empty search + BankingTier tag + StatusMsg,
	// OpportunityModal with unaffordable choice + Pin/Minimize/Close hit clicks,
	// ActionPreviewModal with invalid empty ErrorText, pos+neg OddsFactors, RiskOdds, OnFailure,
	// family stay home toggle & confirm clicks!
	m.LaunchMode = sim.LaunchModeCustomBirth
	m.LaunchBankingTier = sim.BankingTierFormalBank
	m.LaunchSearchQuery = "ZZZZ_NO_CITY_MATCH"
	m.StatusMsg = "Launch validation status"
	for _, qs := range []string{"adult_25", "mid_35", "senior_50"} {
		m.LaunchQuickStart = qs
		_ = m.RenderLaunchFork(86, 24)
	}
	m.LaunchSearchQuery = ""
	m.LaunchCityCursor = 20
	_ = m.RenderLaunchFork(118, 30)

	// ActionPreviewModal with rich synthetic wire.ActionPreviewDTO.
	prevRich := wire.ActionPreviewDTO{
		CommandType: sim.CmdRelocate,
		Valid:       true,
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:  0.40,
			FinalOdds: 0.65,
			Factors: []wire.OddsFactorDTO{
				{Source: wire.LocalizedText{Text: "High Reputation"}, Delta: 0.30},
				{Source: wire.LocalizedText{Text: "Elevated Stress"}, Delta: -0.05},
			},
		},
		RiskOdds: &wire.OddsBreakdownDTO{
			BaseRate:  0.10,
			FinalOdds: 0.72,
			Factors: []wire.OddsFactorDTO{
				{Source: wire.LocalizedText{Text: "Heat Exposure"}, Delta: 0.62},
			},
		},
		OnSuccess: []wire.DeltaLineDTO{
			{Label: wire.LocalizedText{Text: "Salary"}, Before: "$4,000", After: "$6,500", Delta: "+$2,500"},
		},
		OnFailure: []wire.DeltaLineDTO{
			{Label: wire.LocalizedText{Text: "Stress"}, Before: "40", After: "60", Delta: "+20"},
		},
	}
	rawRel, _ := sim.MarshalPayload(sim.RelocatePayload{AccompanyFamily: false})
	envRel := kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawRel}
	m.PendingCmd = &envRel
	m.ActivePreview = &prevRich
	m.clearHits()
	pOut := m.RenderActionPreviewModal(prevRich, 90, 22)
	if pOut == "" {
		t.Fatalf("empty preview modal render")
	}
	v450ClickAllHits(t, m, "preview_modal_hits", func() {
		m.PendingCmd = &envRel
		m.ActivePreview = &prevRich
		m.clearHits()
		_ = m.RenderActionPreviewModal(prevRich, 90, 22)
	})
	// Invalid preview with empty ErrorText fallback & narrow width.
	prevInvalid := wire.ActionPreviewDTO{CommandType: sim.CmdSetFocus, Valid: false, ErrorText: ""}
	_ = m.RenderActionPreviewModal(prevInvalid, 40, 18)

	// OpportunityModal hits (choice, minimize, pin, close) + unaffordable choice styling.
	ws := m.Engine.State
	ws.Opportunities = []kernel.Opportunity{
		{
			ID: "v450_opp_rich", Kind: "deal", Category: "finance",
			Title:     kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Angel Deal"), "ru": kernel.StrParam("Сделка")}),
			Detail:    kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Private allocation"), "ru": kernel.StrParam("Аллокация")}),
			Price:     999_999_999_99,
			ExpiresAt: ws.Clock.Tick + 6,
		},
	}
	m.ActiveOppID = "v450_opp_rich"
	m.StatusMsg = "Opp warning banner"
	m.viewCache = nil
	m.clearHits()
	_ = m.RenderOpportunityModal(96, 26)
	v450ClickAllHits(t, m, "opp_modal_hits", func() {
		m.ActiveOppID = "v450_opp_rich"
		m.clearHits()
		_ = m.RenderOpportunityModal(96, 26)
	})

	// 3. cashflow_view.go: horizons (5y, since_birth, inheritance), surplus=0, passive>=100%, DTI>40%,
	// runway warning, empty outflows, positive refund line in outflows.
	for _, pm := range []string{"monthly", "annual", "ytd", "5y", "since_birth", "inheritance"} {
		m.CashflowPeriodMode = pm
		cf := sim.CashflowBreakdownView{
			Currency:           kernel.ReserveCurrency,
			Symbol:             "$",
			TotalGrossInflow:   10_000_00,
			TotalPassiveInflow: 10_000_00,
			TotalOutflow:       10_000_00,
			NetMonthlySurplus:  0,
			PassiveCoveragePct: 100.0,
			DTIPct:             45.0,
			CashRunwayMonths:   4,
			ActiveIncome:       []sim.CashflowLine{{Label: "Salary", AmountLocal: 5_000_00}},
			PassiveIncome:      []sim.CashflowLine{{Label: "Dividends", AmountLocal: 5_000_00}},
			TaxAndStatutory:    []sim.CashflowLine{{Label: "Tax Rebate", AmountLocal: -500_00}},
			HousingAndLiving:   []sim.CashflowLine{{Label: "Rent Credit", AmountLocal: -200_00}},
		}
		if out := m.RenderCashflowTab(cf, 110, 28, false); out == "" {
			t.Fatalf("empty cashflow tab render for period %s", pm)
		}
	}
	// Empty outflows message branch.
	cfEmpty := sim.CashflowBreakdownView{Currency: kernel.ReserveCurrency, Symbol: "$"}
	if out := m.RenderCashflowTab(cfEmpty, 100, 26, false); !strings.Contains(out, "No monthly outflows") {
		t.Fatalf("expected empty outflows notice")
	}

	// 4. settings_modal.go: ConfigWarning notice, Imperial units, 12m RU cadence, Pro Manual markets,
	// AutoStart, Real2026 & PPP2026 price basis, Classroom filter, Frightening & Reflections toggles,
	// SettingsCursor==12 Enter -> OpenAutopilotModal, Mouse toggle, Ctrl+C quit!
	m.ConfigWarning = "Migrated legacy config"
	m.OpenSettingsModal()
	if m.SettingsNotice != "Migrated legacy config" {
		t.Fatalf("expected ConfigWarning copied to SettingsNotice")
	}
	cfg := config.Default()
	cfg.MeasurementUnits = "imperial"
	cfg.DefaultCadence = "annual"
	cfg.ProMarketsMode = true
	cfg.AutopilotDefault = true
	cfg.DisplayPriceBasis = sim.DisplayPriceBasisReal2026
	cfg.ContentFilter = "classroom"
	cfg.LeaveOutFrighteningScenes = true
	cfg.PauseAndReflect = true
	m.Lang = "ru"
	_ = m.settingsDisplayValues(cfg)
	cfg.DisplayPriceBasis = sim.DisplayPriceBasisPPP2026
	m.Lang = "en"
	_ = m.settingsDisplayValues(cfg)

	m.SettingsCursor = 12
	_, _ = m.handleSettingsModalKey("enter") // opens autopilot modal
	m.closeModal("autopilot")
	m.OpenSettingsModal()
	m.SettingsCursor = 10 // mouse row
	_, _ = m.handleSettingsModalKey("right")
	_, _ = m.handleSettingsModalKey("left")
	_, cmdQ := m.handleSettingsModalKey("ctrl+c")
	if cmdQ == nil || !m.Quitting {
		t.Fatalf("expected ctrl+c in settings modal to quit")
	}
	m.Quitting = false
	m.closeModal("settings")
}

// TestV450Pass8JobSearchFamilyTreePlansDisputeLiquidation covers
// job_search_modal.go, family_tree_modal.go, plans_modal.go, dispute_modal.go, and liquidation_modal.go.
func TestV450Pass8JobSearchFamilyTreePlansDisputeLiquidation(t *testing.T) {
	m, _ := v450NewRichModel(t, 45082)
	m.Width = 116
	m.Height = 30
	ws := m.Engine.State
	act := ws.Entities.Get(ws.ActiveActorID)

	// 1. job_search_modal.go: sort by eligibility (JobSearchSortMode=2), EligOnly toggle, branch cycling (Mgmt / ""),
	// NotSeekingJob button, scrolled cursor past maxRows, clicking all hits.
	v450EditActivePerson(m, func(_ *kernel.Entity, pc *modern.PersonComponent) {
		pc.NotSeekingJob = true
		pc.JobSearchTargetBranch = sim.BranchIC
	})
	m.OpenJobSearchModal()
	m.JobSearchSortMode = 2 // Elig. sort branch
	m.JobSearchEligOnly = true
	m.CareerCursor = 15
	m.clearHits()
	if out := m.RenderJobSearchModal(110, 26); out == "" {
		t.Fatalf("empty job search modal render")
	}
	_, _ = m.handleJobSearchModalKey("b") // IC -> Management
	_, _ = m.handleJobSearchModalKey("b") // Management -> ""
	v450ClickAllHits(t, m, "job_search_hits", func() {
		m.OpenJobSearchModal()
		m.JobSearchSortMode = 2
		m.JobSearchEligOnly = false
		m.clearHits()
		_ = m.RenderJobSearchModal(110, 26)
	})
	m.closeModal("job_search")

	// 2. family_tree_modal.go: 'l' toggle lang, Enter on self -> TabDesk, Enter on peer & memorial,
	// deceased kin badge, clicking member hits.
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](act, m.Engine.Components, modern.CompPerson)
	deadKin := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: false,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Grandpa Joe"), "ru": kernel.StrParam("Дедушка")}),
	})
	_ = kernel.SetComponent(deadKin, m.Engine.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Grandpa Joe", FullNameRU: "Дедушка", AgeYears: 78,
		ResidenceCountryID: pc0.ResidenceCountryID, ResidenceCityID: pc0.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: act.ID, To: deadKin.ID, Kind: kernel.RelGrandparent, Strength: 75, CreatedAt: 1})
	m.viewCache = nil

	m.OpenFamilyTreeModal(false)
	_, _ = m.handleFamilyTreeModalKey("l")
	_, _ = m.handleFamilyTreeModalKey("l")
	m.clearHits()
	if out := m.RenderFamilyTreeModal(110, 28); out == "" {
		t.Fatalf("empty family tree render")
	}
	v450ClickAllHits(t, m, "family_tree_hits", func() {
		m.OpenFamilyTreeModal(false)
		m.clearHits()
		_ = m.RenderFamilyTreeModal(110, 28)
	})
	m.closeModal("family_tree")

	// 3. plans_modal.go: insufficient cash in EN & RU, lapsed upkeep badge, PlansModalNotice.
	savedCash := ws.Ledger.Balance(act.ID, kernel.ReserveCurrency)
	if savedCash > 0 {
		_ = ws.Ledger.Burn(ws.Clock.Tick, act.ID, kernel.ReserveCurrency, savedCash, "v450_plans", true)
	}
	m.viewCache = nil
	m.OpenPlansModal()
	m.PlansModalNotice = "Upkeep payment lapsed"
	if out := m.RenderPlansModal(100, 26); out == "" {
		t.Fatalf("empty plans modal render")
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for i := 0; i < 6; i++ {
			m.PlansCursor = i
			_, _ = m.handlePlansModalKey("enter")
		}
	}
	m.Lang = "en"
	if savedCash > 0 {
		_ = ws.Ledger.Mint(ws.Clock.Tick, act.ID, kernel.ReserveCurrency, savedCash, "v450_plans")
	}
	m.closeModal("plans")

	// 4. dispute_modal.go: empty disputes notice, active dispute with rows + clicking all hits + DisputeModalNotice.
	m.OpenDisputeModal()
	_, _ = m.handleDisputeModalKey("enter") // no active disputes -> ui.dispute.none
	partner := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Morgan Lee"), "ru": kernel.StrParam("Морган")}),
	})
	_ = kernel.SetComponent(partner, m.Engine.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Morgan Lee", FullNameRU: "Морган", AgeYears: 31,
		ResidenceCountryID: pc0.ResidenceCountryID, ResidenceCityID: pc0.ResidenceCityID,
	})
	rel := ws.Graph.Add(kernel.Relation{From: act.ID, To: partner.ID, Kind: kernel.RelSpouse, Strength: 60, CreatedAt: 1})
	modern.SetRelationStage(rel, modern.StageMarried, 1)
	v450EditActivePerson(m, func(a *kernel.Entity, _ *modern.PersonComponent) {
		sp, _, _ := kernel.GetComponent[modern.SocialProfileComponent](a, m.Engine.Components, modern.CompSocial)
		sp.ActiveDisputes = []modern.DisputeState{
			{ID: "disp_1", PartnerID: partner.ID, Topic: "finances", Severity: 65, CreatedTick: ws.Clock.Tick},
		}
		_ = kernel.SetComponent(a, m.Engine.Components, modern.CompSocial, sp)
	})
	m.OpenDisputeModal()
	m.DisputeModalNotice = "Mediator advised"
	m.clearHits()
	if out := m.RenderDisputeModal(94, 24); out == "" {
		t.Fatalf("empty dispute modal render")
	}
	v450ClickAllHits(t, m, "dispute_hits", func() {
		m.OpenDisputeModal()
		m.clearHits()
		_ = m.RenderDisputeModal(94, 24)
	})
	m.closeModal("dispute")

	// 5. liquidation_modal.go: empty holdings toast, buy equity then open liquidation modal, click presets + Sell All + Ctrl+C.
	m.OpenLiquidationModal(0) // empty holdings warning toast
	mkts := m.client().QueryMarkets(m.Lang, 0, 50)
	if len(mkts.Equities) > 0 {
		rawBuy, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: mkts.Equities[0].MarketID, Qty: 10})
		_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawBuy})
		m.viewCache = nil
		m.OpenLiquidationModal(mkts.Equities[0].MarketID)
		m.clearHits()
		if out := m.RenderLiquidationModal(96, 26); out == "" {
			t.Fatalf("empty liquidation modal render")
		}
		v450ClickAllHits(t, m, "liquidation_hits", func() {
			m.OpenLiquidationModal(mkts.Equities[0].MarketID)
			m.clearHits()
			_ = m.RenderLiquidationModal(96, 26)
		})
		m.OpenLiquidationModal(mkts.Equities[0].MarketID)
		_, _ = m.handleLiquidationModalKey("z")
		_, qCmd := m.handleLiquidationModalKey("ctrl+c")
		if qCmd == nil || !m.Quitting {
			t.Fatalf("expected ctrl+c in liquidation modal to quit")
		}
		m.Quitting = false
		m.closeModal("liquidation")
	}
}

// TestV450Pass8DatingFinanceSanctuaryPackVisaTimelineUpdate covers
// dating_modal.go, finance_modal.go, sanctuary_modal.go, pack_manager_modal.go,
// visa_matrix_modal.go, timeline_manager_modal.go, and model_update.go.
func TestV450Pass8DatingFinanceSanctuaryPackVisaTimelineUpdate(t *testing.T) {
	m, _ := v450NewRichModel(t, 45083)
	m.Width = 116
	m.Height = 30
	ws := m.Engine.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](act, m.Engine.Components, modern.CompPerson)

	// 1. dating_modal.go: nil client guard, age clamping (min 18, max>=min), toggle & boost actions,
	// empty edit defaults, exaggerated bio warning, exclusive paused status.
	(&Model{}).OpenDatingModal()
	m.OpenDatingModal()
	m.DatingEditPlatform = ""
	m.DatingEditIntent = ""
	m.DatingEditRadius = ""
	m.DatingEditBio = ""
	_ = m.RenderDatingModal(90, 22)
	m.DatingEditMinAge = 18
	m.DatingModalCursor = 3
	_, _ = m.handleDatingModalKey("left") // clamps to 18
	m.DatingEditMaxAge = 18
	m.DatingModalCursor = 4
	_, _ = m.handleDatingModalKey("left") // clamps to MinAge
	m.DatingEditBio = sim.DatingBioExaggerated
	_ = m.RenderDatingModal(90, 22)
	_, _ = m.handleDatingModalKey("t") // toggle
	m.popModal("preview")
	m.OpenDatingModal()
	_, _ = m.handleDatingModalKey("b") // toggle_boost
	m.popModal("preview")
	m.closeModal("dating")

	// 2. finance_modal.go: nil client guard, with married partner cycle supporter & allowance & modes,
	// FinanceModalNotice, compact render.
	(&Model{}).OpenFinanceModal()
	spouse := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Taylor Spouse"), "ru": kernel.StrParam("Тейлор")}),
	})
	_ = kernel.SetComponent(spouse, m.Engine.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Taylor Spouse", FullNameRU: "Тейлор", AgeYears: 30,
		ResidenceCountryID: pc0.ResidenceCountryID, ResidenceCityID: pc0.ResidenceCityID,
	})
	relSp := ws.Graph.Add(kernel.Relation{From: act.ID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 85, CreatedAt: 1})
	modern.SetRelationStage(relSp, modern.StageMarried, 1)
	m.viewCache = nil

	m.OpenFinanceModal()
	m.FinanceEditMode = ""
	m.FinanceEditAllowancePct = 0
	m.FinanceModalNotice = "Finance policy note"
	_ = m.RenderFinanceModal(86, 22)
	m.FinanceModalCursor = 1
	_, _ = m.handleFinanceModalKey("right") // cycles supporter
	_, _ = m.handleFinanceModalKey("left")
	m.FinanceModalCursor = 2
	_, _ = m.handleFinanceModalKey("right")
	_, _ = m.handleFinanceModalKey("z")
	m.closeModal("finance")

	// 3. sanctuary_modal.go: own 2 properties so 'p' cycles SanctuaryPropIdx, SanctuaryNotice, nil client guard.
	for i := 0; i < 2; i++ {
		pe := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
		_ = kernel.SetComponent(pe, m.Engine.Components, modern.CompProperty, modern.PropertyComponent{
			PropertyClass: modern.PropClassResidential,
			PropertyTier:  modern.TierFamily,
			CityID:        pc0.ResidenceCityID,
			Currency:      kernel.ReserveCurrency,
			PurchasePrice: 300_000_00,
			CurrentValue:  320_000_00,
			IsPrimary:     i == 0,
			UseMode:       sim.PropUsePrimary,
		})
		ws.Graph.Add(kernel.Relation{From: act.ID, To: pe.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	}
	m.viewCache = nil
	m.OpenSanctuaryModal(0)
	m.SanctuaryNotice = "Upgrade queued"
	_, _ = m.handleSanctuaryModalKey("p") // cycles SanctuaryPropIdx
	if out := m.RenderSanctuaryModal(96, 26); out == "" {
		t.Fatalf("empty sanctuary modal render")
	}
	m.closeModal("sanctuary")
	_, _ = (&Model{}).handleSanctuaryModalKey("esc")

	// 4. pack_manager_modal.go: toggle pack, validate, PackManagerNotice, narrow render.
	m.ConfigPath = filepath.Join(t.TempDir(), "packs_cfg.json")
	m.OpenPackManagerModal()
	m.PackManagerItems = []sim.PackInfo{
		{ID: "modern-2026", Name: "Modern 2026", Version: "1.0.0", BuiltIn: true},
		{ID: "addon-test", Name: "Addon Test", Version: "0.1.0", BuiltIn: false},
	}
	m.PackManagerPending = map[string]bool{"modern-2026": true, "addon-test": false}
	m.PackManagerCursor = 1
	_, _ = m.handlePackManagerKey(" ") // toggles addon-test pending
	m.PackManagerNotice = "Validated load order"
	if out := m.RenderPackManagerModal(86, 20); out == "" {
		t.Fatalf("empty pack manager render")
	}
	m.closeModal("pack_manager")

	// 5. visa_matrix_modal.go: search active (Esc clears search then exits, Ctrl+C quits),
	// cycle all 6 VisaMatrixModeIdx filters, click row hits!
	m.OpenVisaMatrixModal()
	m.VisaMatrixSearchActive = true
	m.VisaMatrixSearch = "DEU"
	_, _ = m.handleVisaMatrixKeyMsg(tea.KeyMsg{Type: tea.KeyEsc}) // clears search
	if m.VisaMatrixSearch != "" {
		t.Fatalf("expected Esc to clear VisaMatrixSearch first")
	}
	_, _ = m.handleVisaMatrixKeyMsg(tea.KeyMsg{Type: tea.KeyEsc}) // exits search mode
	if m.VisaMatrixSearchActive {
		t.Fatalf("expected second Esc to exit VisaMatrixSearchActive")
	}
	m.VisaMatrixSearchActive = true
	_, _ = m.handleVisaMatrixKeyMsg(tea.KeyMsg{Type: tea.KeyCtrlC})
	m.Quitting = false
	m.VisaMatrixSearchActive = false

	for mode := 0; mode <= 6; mode++ {
		m.VisaMatrixModeIdx = mode
		m.clearHits()
		if out := m.RenderVisaMatrixModal(116, 28); out == "" {
			t.Fatalf("empty visa matrix render for mode %d", mode)
		}
	}
	v450ClickAllHits(t, m, "visa_matrix_hits", func() {
		m.OpenVisaMatrixModal()
		m.VisaMatrixModeIdx = 0
		m.clearHits()
		_ = m.RenderVisaMatrixModal(116, 28)
	})
	m.closeModal("visa_matrix")

	// 6. timeline_manager_modal.go: empty resume toast, multiple entries (up/down, Ironman & Scenario badges), compact render.
	m.TimelineManagerEntries = nil
	_ = m.ResumeSavedTimeline("")
	m.OpenTimelineManagerModal()
	m.TimelineManagerEntries = []sim.TimelineMeta{
		{ID: "tl1", Name: "Alpha", IsIronman: true, ScenarioID: "custom_scen_v450"},
		{ID: "tl2", Name: "Beta", IsIronman: false, ScenarioID: ""},
	}
	m.TimelineManagerCursor = 0
	_, _ = m.handleTimelineManagerKey("down")
	_, _ = m.handleTimelineManagerKey("up")
	if out := m.RenderTimelineManagerModal(90, 20); out == "" {
		t.Fatalf("empty timeline manager render")
	}
	m.closeModal("timeline_manager")

	// 7. model_update.go: autoTickMsg while modal blocks clock (sets ResumeAfterModal=true, Playing=false),
	// spacebar with pending interrupt opens interrupt modal, TogglePlay on live actor!
	m2, _ := v450NewRichModel(t, 45084)
	m2.Playing = true
	m2.AutoTickSeq = 7
	m2.OpenSettingsModal() // blocking modal
	_, _ = m2.Update(autoTickMsg{seq: 7})
	if m2.Playing || !m2.ResumeAfterModal {
		t.Fatalf("expected autoTickMsg while blocking modal open to pause and set ResumeAfterModal")
	}
	m2.closeModal("settings")
	m2.Playing = false
	m2.Engine.State.PendingInterrupts = []kernel.PendingInterrupt{
		{
			ID:      "upd_intr",
			Title:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Stop"), "ru": kernel.StrParam("Стоп")}),
			Body:    kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Decide"), "ru": kernel.StrParam("Решить")}),
			Choices: []kernel.InterruptChoice{{ID: "ok", Label: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("OK"), "ru": kernel.StrParam("ОК")})}},
		},
	}
	_, _ = m2.Update(tea.KeyMsg{Type: tea.KeySpace})
	if !m2.ensureStack().Has("interrupt") {
		t.Fatalf("expected spacebar with pending interrupt to open interrupt modal")
	}
	m2.closeModal("interrupt")
	m2.Engine.State.PendingInterrupts = nil
}
