package tui

import (
	"testing"

	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/config"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV450Pass5ViewsV01bAndItemsViewDirectDTOBranches(t *testing.T) {
	t.Parallel()

	m, _ := v450NewRichModel(t, 450901)

	// 1. views_v01b.go: RenderBusinessTab with rich synthetic BusinessRow DTOs covering EVERY rare badge/branch!
	richBiz := []sim.BusinessRow{
		{
			BusinessID:          101,
			Name:                "Grand Palace Casino",
			SectorID:            "consumer",
			Archetype:           modern.BizArchetypeCasino,
			Currency:            kernel.ReserveCurrency,
			MonthlyRevenue:      900_000,
			MonthlyPayroll:      200_000,
			BoardPressure:       72,
			LicenseText:         "Gaming Permit",
			FranchiseRoyaltyBps: 700,
			PricingLocked:       true,
			PremisesPropertyID:  201,
			PremisesName:        "Plaza Tower",
			UsingOwnCRE:         true,
			MonthlyPremisesCost: 120_000,
			IsCasino:            true,
			CasinoCompliance:    68,
			CasinoSuspended:     true,
			IsHospitality:       true,
			VenueCount:          3,
			RivalReactionText:   "Price war active",
			HasGM:               true,
		},
		{
			BusinessID:          102,
			Name:                "Corner Bistro",
			SectorID:            "consumer",
			Archetype:           modern.BizArchetypeHospitalityVenue,
			Currency:            kernel.ReserveCurrency,
			MonthlyRevenue:      150_000,
			MonthlyPayroll:      200_000,
			PremisesPropertyID:  0,
			MonthlyPremisesCost: 40_000,
			IsHospitality:       true,
			VenueCount:          1,
		},
	}
	m.BizFocusLaunch = false
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, compact := range []bool{false, true} {
			for idx := range richBiz {
				m.BizCursor = idx
				m.clearHits()
				out := ansi.Strip(m.RenderBusinessTab(richBiz, 124, 32, compact))
				if len(out) == 0 {
					t.Fatalf("RenderBusinessTab empty lang=%s compact=%v idx=%d", lang, compact, idx)
				}
			}
		}
	}
	m.Lang = "en"
	m.BizCursor = 0
	m.clearHits()
	_ = m.RenderBusinessTab(richBiz, 124, 32, false)
	v450ClickAllHits(t, m, "views_v01b_biz_dto", func() { m.ClearModals() })

	// 2. views_v01b.go: RenderSocialTab with rich SocialView covering dating paused, LDR, alimony, pins (ASCII/Unicode),
	// deceased memorial (DeathYear), CoParentName, OriginText, VideoVerified, ValuesCompatible, Pregnancy, AND Peers!
	richSoc := sim.SocialView{
		DatingProfile: sim.DatingProfileView{PausedForExclusive: true},
		CanAffordGift: true,
		ActiveDisputes: []modern.DisputeState{
			{ID: "d1", PartnerID: 301, Topic: modern.DisputeTopicFinances, Severity: 2},
		},
		Contacts: []sim.SocialContactRow{
			{
				PersonID:            301,
				Name:                "Alex Mercer",
				Relation:            "spouse",
				RelationText:        "Spouse",
				Alive:               true,
				AgeYears:            31,
				Strength:            85,
				IsLDR:               true,
				LDRTravelActive:     true,
				AlimonyActive:       true,
				PinLevel:            "pin_high",
				NetWorthUSD:         4_000_000,
				ExactFinancesKnown:  true,
				CoParentName:        "Alex Mercer",
				OriginText:          "Online",
				StatedIntentText:    "Long-term",
				VerifiedVideo:       true,
				ValuesChecked:       true,
				RelModeText:         "Exclusive",
				IsPregnant:          true,
				PregnancyMonthsLeft: 5,
				CompatUncertainty:   8,
				AvailableActions: []sim.ContactActionHint{
					{Title: "Date Night", Enabled: true, CommandType: sim.CmdSocialAction, Payload: []byte(`{"target_id":301,"kind":"deepen_bond"}`)},
				},
			},
			{
				PersonID:     302,
				Name:         "Casual Pal",
				Relation:     "friend",
				RelationText: "Friend",
				Alive:        true,
				AgeYears:     29,
				Strength:     50,
				PinLevel:     "pin_low",
			},
			{
				PersonID:     303,
				Name:         "Elder Kin",
				Relation:     "grandparent",
				RelationText: "Grandparent",
				Alive:        false,
				AgeYears:     80,
				DeathYear:    2024,
			},
		},
		Peers: []sim.SocialContactRow{
			{
				PersonID:    401,
				Name:        "Cohort Peer A",
				AgeYears:    30,
				CityName:    "New York",
				NetWorthUSD: 1_500_000,
				Nationality: "USA",
				TraitsText:  []string{"Ambitious", "Calm"},
				Alive:       true,
				IsPeer:      true,
			},
			{
				PersonID:    402,
				Name:        "Cohort Peer B",
				AgeYears:    30,
				CityName:    "London",
				NetWorthUSD: 2_500_000,
				Nationality: "GBR",
				Alive:       true,
				IsPeer:      true,
			},
		},
	}
	for _, ascii := range []bool{false, true} {
		m.Theme = NewThemeWithOptions(ThemeOptions{ASCII: ascii, ForceColorUnicode: !ascii})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			for _, showPeers := range []bool{false, true} {
				m.SocialShowPeers = showPeers
				for _, cur := range []int{0, 1, 2, 3} {
					m.SocialCursor = cur
					m.clearHits()
					_ = m.RenderSocialTab(richSoc, 124, 32, false)
					_ = m.RenderSocialTab(richSoc, 84, 24, true)
				}
			}
		}
	}
	// Click all rendered social hits (including dispute banner, action buttons, and peer rows!).
	m.Theme = NewThemeWithOptions(ThemeOptions{ForceColorUnicode: true})
	m.Lang = "en"
	m.SocialShowPeers = false
	m.SocialCursor = 0
	m.clearHits()
	_ = m.RenderSocialTab(richSoc, 124, 32, false)
	v450ClickAllHits(t, m, "social_dto_contacts", func() { m.ClearModals() })
	m.SocialShowPeers = true
	m.SocialCursor = 3
	m.clearHits()
	_ = m.RenderSocialTab(richSoc, 124, 32, false)
	v450ClickAllHits(t, m, "social_dto_peers", func() { m.ClearModals() })
	// Empty filter message branch.
	m.SocialFilterMode = 4
	_ = m.RenderSocialTab(sim.SocialView{}, 124, 32, false)
	m.SocialFilterMode = 0
	// socialContactBucket branches.
	for _, r := range []string{"spouse", "child", "friend", "coworker", "other"} {
		_ = socialContactBucket(sim.SocialContactRow{Relation: r, Alive: true})
	}

	// 3. items_view.go: RenderItemsTab with rich ItemsView covering AutoFinance, Lapsed upkeep, Eviction,
	// CRE Biz, Short-Stay, Private Retreat, Vacant, Foreign, Golden Visa, Rezoned, Fixer, and EasyMarkets bonds/debts!
	richItems := sim.ItemsView{
		CashLocal:    5_000_000,
		CashCurrency: kernel.ReserveCurrency,
		OwnedItems: []sim.OwnedItemRow{
			{EntityID: 501, DefID: "watch_lux", Name: "Chrono Watch", Slot: "luxury_watch", PriceText: "$5,000", UpkeepLapsed: true},
		},
		OwnedProperties: []sim.PropertyRow{
			{EntityID: 601, Name: "Evict Apt", CityName: "NYC", TenantEvictionActive: true, IsForeign: true, CountryISO3: "ESP", GoldenVisaAsset: true, RezonedBonusPct: 25, DistressedPurchase: true},
			{EntityID: 602, Name: "Office Floor", CityName: "NYC", OccupiedByBizName: "Acme Corp"},
			{EntityID: 603, Name: "Beach Villa", CountryISO3: "PRT", UseMode: sim.PropUseVacation, ManagedByAgency: true},
			{EntityID: 604, Name: "Lake Cabin", CityName: "Austin", UseMode: sim.PropUseVacation, ManagedByAgency: false},
			{EntityID: 605, Name: "Vacant Loft", CityName: "Miami", UseMode: sim.PropUseRental, VacantMonths: 3},
		},
		Catalog: []sim.CatalogItemRow{
			{DefID: "ev_sedan", Name: "EV Sedan", Slot: "transport", PriceLocal: 4_000_000, CanAutoFinance: true, BonusesText: "+5 Speed"},
			{DefID: "yacht_x", Name: "Mega Yacht", Slot: "marine_vessel", PriceLocal: 50_000_000, EligibilityBlocked: true, EligibilityReason: "Need captain license"},
		},
	}
	m.ItemFinanceAuto = true
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, focusCat := range []bool{true, false} {
			m.ItemsFocusCatalog = focusCat
			m.ItemCatalogCursor = 0
			m.ItemOwnedCursor = 0
			m.clearHits()
			_ = m.RenderItemsTab(richItems, 124, 34, false)
			_ = m.RenderItemsTab(richItems, 84, 24, true)
		}
	}
	m.Lang = "en"
	m.ItemsFocusCatalog = true
	m.ItemCatalogCursor = 0
	m.clearHits()
	_ = m.RenderItemsTab(richItems, 124, 34, false)
	v450ClickAllHits(t, m, "items_dto_cat", func() { m.ClearModals() })
	m.ItemsFocusCatalog = false
	m.ItemOwnedCursor = 0
	m.clearHits()
	_ = m.RenderItemsTab(richItems, 124, 34, false)
	v450ClickAllHits(t, m, "items_dto_owned", func() { m.ClearModals() })
	m.ItemFinanceAuto = false

	// renderEasyMarketsTab with owned bonds (PolicyRate fallback) & custom debt kind + edge computeAutoInvestOrderBudget.
	easyMkts := sim.MarketsView{
		Bonds: []sim.BondRow{
			{CountryID: 1, ISO3: "USA", Currency: kernel.ReserveCurrency, PolicyRate: 0.045, OwnedPrincipal: 250_000},
		},
		Debts: []sim.DebtRow{
			{Kind: "custom_note", MonthlyAmt: 50_000, Currency: kernel.ReserveCurrency},
		},
	}
	_ = m.renderEasyMarketsTab(easyMkts, 124, 34, false, 4, false)
	_ = m.renderEasyMarketsTab(easyMkts, 84, 24, true, 4, true)
	_, _ = m.easyInvestCommandWithBudget(0, sim.MarketsView{}, 0)
	_, _ = m.easyInvestCommandWithBudget(1, sim.MarketsView{}, 50_000)
	_, _ = m.easyInvestCommandWithBudget(2, sim.MarketsView{}, 50_000)
	_, _ = m.easyInvestCommandWithBudget(99, easyMkts, 50_000)
	m.AutoInvestPct = 0
	m.AutoInvestReserveMonths = 0
	m.AutoInvestBasis = config.AutoInvestBasisNetIncome
	_, _, _ = m.computeAutoInvestOrderBudget(m.cachedHUD())
	_ = m.autoInvestRuleSummary(false)
}

func TestV450Pass5KeysEdgeGuardsModelUpdateMortgageAndEducationHits(t *testing.T) {
	t.Parallel()

	// 1. model_keys_biz_social.go: Minor (age 10) social age gates + broke business + 2 self-managed businesses + current city world errors!
	engMin, err := sim.NewPlayableModernEngine(450902, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 10, CountryISO3: "USA", CityDefID: "modern:city:nyc",
	})
	if err != nil {
		t.Fatalf("minor engine: %v", err)
	}
	mMin := NewModel(engMin, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	mMin.CloseModal("launch_fork")
	mMin.ActiveTab = TabSocial
	for _, k := range []string{"v", "d", "u", "r", "k", "o", "n", "a", "m", "h", "b"} {
		_, _ = mMin.handleSocialKey(k)
	}

	// Broke adult on TabBusiness & TabMarkets (no shares/bonds/deposits) & TabWorld (current city).
	engBroke, err := sim.NewPlayableModernEngine(450903, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeRandomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingCashUSD: 0,
	})
	if err != nil {
		t.Fatalf("broke engine: %v", err)
	}
	mBroke := NewModel(engBroke, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	mBroke.CloseModal("launch_fork")
	// TabBusiness broke checks.
	mBroke.ActiveTab = TabBusiness
	mBroke.BizFocusLaunch = true
	_, _ = mBroke.handleBusinessKey("n")
	_, _ = mBroke.handleBusinessKey("m")
	// TabMarkets empty portfolio checks.
	mBroke.ActiveTab = TabMarkets
	mBroke.ProMarketsMode = true
	for _, k := range []string{"y", "y", "y", "y", "h", "k", "k", "k", "s", "r", "x", "n", "u", "g", "down", "up"} {
		_, _ = mBroke.handleMarketsKey(k)
		mBroke.CloseModal("preview")
	}
	mBroke.MarketsFocusBonds = true
	_, _ = mBroke.handleMarketsKey("down")
	_, _ = mBroke.handleMarketsKey("up")
	_, _ = mBroke.handleMarketsKey("enter")
	mBroke.CloseModal("preview")
	// TabWorld on current city (IsCurrent == true).
	mBroke.ActiveTab = TabWorld
	for idx, ci := range mBroke.cachedWorld().Cities {
		if ci.IsCurrent {
			mBroke.CityCursor = idx
			break
		}
	}
	_, _ = mBroke.handleWorldKey("r")
	_, _ = mBroke.handleWorldKey("t")
	// TabSocial non-Sandbox Alt+W check.
	mBroke.ActiveTab = TabSocial
	_, _ = mBroke.handleSocialKey("alt+w")

	// 2. Rich model with 2 self-managed businesses, owned property + items, senior age (60), and all archetypes!
	m, eng := v450NewRichModel(t, 450904)
	rawBiz2, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "consumer", SeedCapital: 2_000_000})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz2})
	m.ActiveTab = TabBusiness
	m.BizFocusLaunch = true
	_, _ = m.handleBusinessKey("n") // hits already self-managing 2 businesses!
	for i := 0; i < 12; i++ {
		_, _ = m.handleBusinessKey("a") // cycles every archetype & snaps sector
	}
	m.BizFocusLaunch = false
	_, _ = m.handleBusinessKey("down")
	_, _ = m.handleBusinessKey("up")
	_, _ = m.handleBusinessKey("h")
	_, _ = m.handleBusinessKey("p")
	m.CloseModal("preview")

	// ItemsTab with owned property & auto-finance toggle.
	if q := eng.EstimatePropertyQuoteForCity("en", 0, "", sim.PropClassResidential, sim.Tier1BR, sim.RateTypeFixed, 360, sim.PropUsePrimary, false, false); q != nil && len(q.Presets) > 0 {
		pr := q.Presets[len(q.Presets)-1]
		rawProp, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
			CityID: q.CityID, PurchasePrice: q.PurchasePriceLocal, DownPayment: pr.DownPaymentLocal,
			IsPrimary: true, UseMode: sim.PropUsePrimary, PropertyClass: sim.PropClassResidential,
			PropertyTier: sim.Tier1BR, RateType: sim.RateTypeFixed, TermMonths: 360, CashPurchase: pr.DownPct == 100,
		})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawProp})
	}
	rawCar, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_sedan"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawCar})
	m.ActiveTab = TabItems
	m.ItemsFocusCatalog = false
	m.ItemOwnedCursor = 1
	for _, k := range []string{"down", "up", "enter", "d", "s", "x", "u", "k", "r", "g"} {
		_, _ = m.handleItemsKey(k)
		m.CloseModal("preview")
		m.CloseModal("global_search")
	}
	m.ItemsFocusCatalog = true
	m.ItemFinanceAuto = true
	_, _ = m.handleItemsKey("b")
	m.CloseModal("preview")

	// CashflowTab keys [ ] g.
	m.ActiveTab = TabCashflow
	_, _ = m.handlePaneKey("[", false)
	_, _ = m.handlePaneKey("]", false)
	_, _ = m.handlePaneKey("g", false)
	m.CloseModal("global_search")

	// Senior age (60) Social [P] PassToHeir + Career [X] Retire!
	ws := eng.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	pc.AgeYears = 60
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	m.ActiveTab = TabSocial
	m.SocialCursor = 0
	_, _ = m.handleSocialKey("m") // already married
	_, _ = m.handleSocialKey("p") // CmdPassToHeir
	m.CloseModal("preview")
	m.ActiveTab = TabCareer
	_, _ = m.handleJobsKey("x") // CmdRetire
	_, _ = m.handleJobsKey("h")
	m.CloseModal("preview")
	m.CloseModal("job_search")

	// 3. model_update.go: autoTickMsg blocked/unblocked, isAutopilotRunningUnpaused, applyAutopilotDefaultsToActor,
	// ToggleAutopilot milestone pause, TogglePlay deceased/minimized, handleKey ctrl+c/ctrl+l/!/./too_small!
	mUpd, engUpd := v450NewRichModel(t, 450905)
	mUpd.Playing = true
	mUpd.openModal("help")
	_, _ = mUpd.Update(autoTickMsg{seq: mUpd.AutoTickSeq})
	if mUpd.Playing || !mUpd.ResumeAfterModal {
		t.Fatal("expected blocked autoTickMsg to pause and set ResumeAfterModal")
	}
	mUpd.CloseModal("help")
	engUpd.State.PendingInterrupts = nil
	engUpd.State.Opportunities = nil
	mUpd.Playing = true
	_, cmdTick := mUpd.Update(autoTickMsg{seq: mUpd.AutoTickSeq})
	if cmdTick == nil && !mUpd.isModalBlockingClock() {
		t.Fatal("expected unblocked autoTickMsg to schedule next tick or pause on modal")
	}
	mUpd.Playing = false
	mUpd.AutopilotDefault = true
	mUpd.applyAutopilotDefaultsToActor()
	_ = mUpd.isAutopilotRunningUnpaused()
	mUpd.AutopilotDefault = false
	mUpd.AutopilotPreset = "balanced"
	mUpd.applyAutopilotDefaultsToActor()
	// Bare model guards.
	bare := &Model{}
	if bare.isAutopilotRunningUnpaused() || bare.IsSandboxMode() {
		t.Fatal("bare model guards failed")
	}
	bare.applyAutopilotDefaultsToActor()
	_ = bare.ResumeAutopilotFromPause()

	// handleKey: !, ., ctrl+l, ctrl+c, too_small.
	mUpd.OpenCreditModal()
	mUpd.MinimizeActiveModal()
	_, _ = mUpd.handleKey("!") // reopens minimized
	mUpd.MinimizeActiveModal()
	_, _ = mUpd.handleKey(".") // reopens minimized
	mUpd.CloseModal("credit")
	_, _ = mUpd.handleKey("ctrl+l")
	_, _ = mUpd.handleKey("ctrl+l")
	mUpd.Width, mUpd.Height = 40, 10
	_, _ = mUpd.handleKey("x") // ignored in too_small
	_, _ = mUpd.handleKey("q") // quits in too_small
	mUpd.Quitting = false
	mUpd.Width, mUpd.Height = 120, 36
	_, _ = mUpd.handleKey("ctrl+c")
	mUpd.Quitting = false
	// TogglePlay on deceased actor opens end_screen.
	engUpd.State.Entities.Get(engUpd.State.ActiveActorID).Alive = false
	_ = mUpd.TogglePlay()
	if !mUpd.HasModal("end_screen") {
		t.Fatal("expected TogglePlay on deceased actor to open end_screen")
	}

	// 4. mortgage_modal.go: ALL real tier labels + key cycles + hitbox clicks!
	mMort, _ := v450NewRichModel(t, 450906)
	realTiers := []string{
		sim.CommGradeSmall, sim.CommGradeMid, sim.CommGradePrime,
		sim.MFGrade4Plex, sim.MFGrade12Unit, sim.MFGrade40Unit,
		sim.LandGradeSmallPlot, sim.LandGradeCropland, sim.LandGradeTimberland,
		sim.TierStudio, sim.Tier1BR, sim.TierFamily, sim.TierSuburban, sim.TierPenthouse, sim.TierLuxuryVilla, sim.TierPrivateIsland,
	}
	for _, cls := range sim.AllPropertyClasses() {
		for _, tier := range realTiers {
			for _, compact := range []bool{false, true} {
				for _, ru := range []bool{false, true} {
					_ = mortTierLabel(cls, tier, compact, ru)
				}
			}
		}
	}
	mMort.OpenMortgageModal()
	for _, k := range []string{"v", "v", "l", "l", "l", "j", "d", "o", "t", "t", "c"} {
		_, _ = mMort.handleMortgageModalKey(k)
	}
	mMort.MortPropClass = sim.PropClassResidential
	mMort.clearHits()
	_ = mMort.RenderMortgageModal(124, 36)
	v450ClickAllHits(t, mMort, "mortgage_res_hits", func() {
		mMort.OpenMortgageModal()
		mMort.MortPropClass = sim.PropClassResidential
	})
	mMort.MortPropClass = sim.PropClassLandAgri
	_ = mMort.RenderMortgageModal(124, 36)
	mMort.CloseModal("mortgage")

	// 5. education_modal.go: ALL 4 steps + hitbox clicks + keys + helpers!
	mEdu, _ := v450NewRichModel(t, 450907)
	mEdu.OpenEducationModal()
	for step := 0; step < 4; step++ {
		mEdu.EduStep = step
		for _, k := range []string{"down", "up", "pgdown", "pgup", "m", "f"} {
			_, _ = mEdu.handleEducationModalKey(k)
			if !mEdu.HasModal("education") {
				mEdu.OpenEducationModal()
				mEdu.EduStep = step
			}
		}
		mEdu.clearHits()
		_ = mEdu.RenderEducationModal(124, 36)
		stepCopy := step
		v450ClickAllHits(t, mEdu, "edu_step_hits", func() {
			mEdu.OpenEducationModal()
			mEdu.EduStep = stepCopy
		})
	}
	_, _ = resolveActiveEduPayMode(nil, "", false)
	_ = stepEduTierCursor(nil, 0, 1)
	_ = eduTierVisualOrder(nil)
	mEdu.CloseModal("education")
}
