package tui

import (
	"strings"
	"testing"

	"birthseed/internal/config"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"

	tea "github.com/charmbracelet/bubbletea"
)

// TestV450Pass9MortgageAndEducation covers remaining uncovered lines in
// mortgage_modal.go and education_modal.go.
func TestV450Pass9MortgageAndEducation(t *testing.T) {
	m, _ := v450NewRichModel(t, 45091)
	m.Width = 116
	m.Height = 30
	ws := m.Engine.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](act, m.Engine.Components, modern.CompPerson)

	// 1. mortgage_modal.go: Commercial & Multifamily default tiers, cycleMortClass back to residential (local & foreign),
	// cycleMortTier(-1) wrap, cycleMortCity(-1) wrap, nil client guards, ASCII <= symbol, existing primary replacement note,
	// joint spouse click hit ('j').
	nilM := &Model{}
	if !nilM.mortSelectedCityIsLocal() {
		t.Fatalf("expected true on nil client mortSelectedCityIsLocal")
	}
	nilM.cycleMortCity(-1)
	_, _ = nilM.mortgagePresetCommand(nil, 0)

	m.MortPropClass = sim.PropClassOffice
	m.MortPropTier = ""
	_, pt, _, _, _ := m.mortgageConfig()
	if pt != sim.CommGradeSmall {
		t.Fatalf("expected CommGradeSmall default, got %s", pt)
	}
	m.MortPropClass = sim.PropClassMultifamily
	m.MortPropTier = ""
	_, pt, _, _, _ = m.mortgageConfig()
	if pt != sim.MFGrade4Plex {
		t.Fatalf("expected MFGrade4Plex default, got %s", pt)
	}

	// Add an owned primary property + spouse so HasPrimary replacement note & JointSpouse button appear.
	pe := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(pe, m.Engine.Components, modern.CompProperty, modern.PropertyComponent{
		PropertyClass: modern.PropClassResidential,
		PropertyTier:  modern.Tier1BR,
		CityID:        pc0.ResidenceCityID,
		Currency:      kernel.ReserveCurrency,
		PurchasePrice: 250_000_00,
		CurrentValue:  260_000_00,
		IsPrimary:     true,
		UseMode:       sim.PropUsePrimary,
	})
	ws.Graph.Add(kernel.Relation{From: act.ID, To: pe.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	sp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(sp, m.Engine.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Spouse Mort", FullNameRU: "Супруг", AgeYears: 30,
		ResidenceCountryID: pc0.ResidenceCountryID, ResidenceCityID: pc0.ResidenceCityID,
	})
	rel := ws.Graph.Add(kernel.Relation{From: act.ID, To: sp.ID, Kind: kernel.RelSpouse, Strength: 90, CreatedAt: 1})
	modern.SetRelationStage(rel, modern.StageMarried, 1)
	m.viewCache = nil

	m.OpenMortgageModal()
	m.Theme.ASCII = true
	m.MortDistressed = true
	m.cycleMortTier(-1) // wraps negative index
	m.cycleMortCity(-1) // wraps to foreign city
	m.MortPropClass = sim.PropClassLandAgri
	m.cycleMortClass() // wraps back to residential while on foreign city -> PropUseVacation
	m.MortCityID = pc0.ResidenceCityID
	m.MortCityDefID = ""
	m.MortPropClass = sim.PropClassLandAgri
	m.cycleMortClass() // wraps back to residential while on local city -> PropUsePrimary
	m.clearHits()
	if out := m.RenderMortgageModal(112, 30); out == "" {
		t.Fatalf("empty mortgage modal render")
	}
	v450ClickAllHits(t, m, "mortgage_joint_hits", func() {
		m.OpenMortgageModal()
		m.clearHits()
		_ = m.RenderMortgageModal(112, 30)
	})
	// Also render on a foreign city (title with CityName + Golden Visa / foreign stamp duty branch).
	m.OpenMortgageModal()
	m.cycleMortCity(1)
	if out := m.RenderMortgageModal(112, 30); out == "" {
		t.Fatalf("empty foreign mortgage modal render")
	}
	m.Theme.ASCII = false
	m.closeModal("mortgage")

	// 2. education_modal.go: nil client guards, ScholarshipVoucher full grant + ICL loan pay mode,
	// low credit score loan block, eduTierVisualOrder with PhD/unknown, step renders.
	nilM.cycleEduDestination(1)
	if minor := eduSelectedMinorID(sim.EducationCatalogView{}, "bachelors", "cs", 0); minor != "" {
		t.Fatalf("expected empty minor on empty catalog")
	}
	catSyn := sim.EducationCatalogView{
		HasScholarshipVoucher: true,
		ScholarshipVoucherPct: 1.0,
		Degrees: []sim.DegreeOptionRow{
			{Tier: "bachelors", Eligible: true},
			{Tier: "professional", Eligible: true},
			{Tier: "phd", Eligible: true},
			{Tier: "custom_other_tier", Eligible: true},
		},
	}
	_ = eduTierVisualOrder(catSyn.Degrees)
	uniSyn := sim.UniOptionRow{
		TotalLocal:          20_000_00,
		MonthlyStipendLocal: 1_000_00,
		ICLEligible:         true,
	}
	modes := m.eligibleEduPayModes(catSyn, uniSyn, sim.ParentalTuitionSupportView{})
	if len(modes) < 2 {
		t.Fatalf("expected scholarship + ICL pay modes, got %d", len(modes))
	}

	// Render live EducationModal with ScholarshipVoucher & low credit score (<620) in narrow width.
	v450EditActivePerson(m, func(a *kernel.Entity, pc *modern.PersonComponent) {
		pc.ScholarshipVoucherPct = 1.0
		pc.ScholarshipVoucherExpires = ws.Clock.Tick + 12
		a.BaseStats["core:stat:credit_score"] = 550
	})
	m.OpenEducationModal()
	m.EduStep = 1
	if out := m.RenderEducationModal(84, 24); out == "" {
		t.Fatalf("empty education step 1 render")
	}
	m.EduStep = 2
	_ = m.RenderEducationModal(84, 24)
	m.EduStep = 3
	_, _ = m.handleEducationModalKey("f") // credit score <620 notice branch
	_ = m.RenderEducationModal(84, 24)
	m.closeModal("education")
}

// TestV450Pass9ItemsViewsV01bAndExtensions covers remaining uncovered lines in
// items_view.go, views_v01b.go, client_extensions.go, global_search.go,
// retirement_modal.go, housing_modal.go, and bucket_list_modal.go.
func TestV450Pass9ItemsViewsV01bAndExtensions(t *testing.T) {
	m, _ := v450NewRichModel(t, 45092)
	m.Width = 116
	m.Height = 30
	ws := m.Engine.State
	act := ws.Entities.Get(ws.ActiveActorID)

	// 1. items_view.go: localizedItemSlot(""), ActivePlansCount>0, property with empty CityName -> CountryISO3,
	// aisle pill click hits, runMonthlyAutoInvest with default pct/reserve & NetIncome basis & bonds fallback.
	if s := localizedItemSlot("", false); s != "" {
		t.Fatalf("expected empty string for empty slot, got %q", s)
	}
	iv := sim.ItemsView{
		ActivePlansCount: 2,
		OwnedProperties: []sim.PropertyRow{
			{EntityID: 55, Name: "Alpine Chalet", CityName: "", CountryISO3: "CHE"},
		},
		Catalog: []sim.CatalogItemRow{
			{DefID: "watch_1", Name: "Chrono", Slot: "accessory", EligibilityBlocked: true, EligibilityReason: "Requires Rep 70"},
		},
	}
	m.ItemsFocusCatalog = true
	m.ItemCatalogCursor = 0
	m.clearHits()
	if out := m.RenderItemsTab(iv, 116, 28, false); out == "" {
		t.Fatalf("empty items tab render")
	}
	v450ClickAllHits(t, m, "items_aisle_hits", func() {
		m.clearHits()
		_ = m.RenderItemsTab(iv, 116, 28, false)
	})
	m.AutoInvestMode = 1 // bonds
	m.AutoInvestBasis = config.AutoInvestBasisNetIncome
	m.AutoInvestPct = 0
	m.AutoInvestReserveMonths = 0
	m.runMonthlyAutoInvest()
	m.AutoInvestMode = 0

	// 2. views_v01b.go: BusinessRow with BoardPressure, CasinoCompliance+CasinoSuspended, VenueCount>1,
	// RivalReactionText; SocialView with empty filter, OriginText, StatedIntentText,
	// VideoVerified, ValuesCompatible, AlimonyActive, RelModeText, PregnancyMonthsLeft + row clicks!
	bizList := []sim.BusinessRow{
		{
			BusinessID: 77, Name: "Grand Mirage Casino", SectorID: "consumer",
			BoardPressure: 75, IsCasino: true, CasinoCompliance: 42, CasinoSuspended: true,
			VenueCount: 3, RivalReactionText: "Price war launched",
			Currency: kernel.ReserveCurrency,
		},
	}
	m.BizCursor = 0
	m.BizSectorCursor = 0
	m.clearHits()
	if out := m.RenderBusinessTab(bizList, 118, 28, false); out == "" {
		t.Fatalf("empty business tab render")
	}
	socEmpty := sim.SocialView{
		Contacts: []sim.SocialContactRow{{PersonID: 99, Name: "Co-worker", Alive: true, Relation: "colleague"}},
	}
	m.SocialFilterMode = 2 // Romance filter -> 0 matches
	if out := m.RenderSocialTab(socEmpty, 116, 26, false); !strings.Contains(out, "No contacts") {
		t.Fatalf("expected empty social filter notice")
	}
	m.SocialFilterMode = 0
	socRich := sim.SocialView{
		Contacts: []sim.SocialContactRow{
			{
				PersonID: 88, Name: "Nadia Volkov", Alive: true, RelationText: "Partner",
				OriginText: "Dating App", StatedIntentText: "Marriage", VerifiedVideo: true,
				ValuesChecked: true, AlimonyActive: true, RelMode: "open", RelModeText: "Open",
				IsPregnant: true, PregnancyMonthsLeft: 5,
			},
		},
	}
	m.SocialCursor = 0
	m.paneMaxOffsets = nil
	m.clearHits()
	if out := m.RenderSocialTab(socRich, 116, 26, false); out == "" {
		t.Fatalf("empty rich social tab render")
	}
	v450ClickAllHits(t, m, "social_rich_hits", func() {
		m.clearHits()
		_ = m.RenderSocialTab(socRich, 116, 26, false)
	})

	// 3. client_extensions.go: nil client guards, QueryCashflowForHorizon, markPanelsSeen,
	// canonicalDomainLabel fallback, chronicleCellStyle health/negative/neutral, activeRegimeBannerText conscription.
	nilM := &Model{}
	if _, err := nilM.QueuePlannedAction(kernel.CommandEnvelope{}); err == nil {
		t.Fatalf("expected error on nil client QueuePlannedAction")
	}
	if _, err := nilM.CancelPlannedAction("x"); err == nil {
		t.Fatalf("expected error on nil client CancelPlannedAction")
	}
	if acts := nilM.QueryPlannedActions(); acts != nil {
		t.Fatalf("expected nil QueryPlannedActions on nil client")
	}
	if regs := nilM.tuiBirthRegions(); regs != nil {
		t.Fatalf("expected nil tuiBirthRegions on nil client")
	}
	_ = m.queryCashflowForHorizon("5y")
	m.seenPanels = nil
	m.markPanelsSeen("test_panel_v450")
	m.markPanelsSeen() // empty guard
	if lbl := canonicalDomainLabel("unknown_domain_xyz", "", false); lbl != "Life" {
		t.Fatalf("expected fallback Life label, got %q", lbl)
	}
	_, _, _, _ = chronicleCellStyle(sim.ChronicleRow{Category: "health", Tone: ""}, m.Theme, m.Icons)
	_, _, _, _ = chronicleCellStyle(sim.ChronicleRow{Category: "career", Tone: "negative"}, m.Theme, m.Icons)
	_, _, _, _ = chronicleCellStyle(sim.ChronicleRow{Category: "career", Tone: ""}, m.Theme, m.Icons)
	if txt, crit := m.activeRegimeBannerText(sim.HUDView{}, sim.CharacterView{ConscriptionStatus: "active"}); txt == "" || crit {
		t.Fatalf("expected non-critical conscription regime banner, got %q crit=%v", txt, crit)
	}

	// 4. global_search.go: nil client, KeySpace, KeyCtrlC, empty match query, cursor past rows, World tier.
	m.OpenGlobalSearch()
	m.GlobalSearchRegionFilter = ""
	_, _ = m.handleGlobalSearchKey(tea.KeyMsg{Type: tea.KeySpace})
	m.GlobalSearchQuery = "ZZZZ_NO_CITY_V450"
	if out := m.RenderGlobalSearchModal(100, 24); out == "" {
		t.Fatalf("empty global search empty-match render")
	}
	m.GlobalSearchQuery = ""
	m.GlobalSearchCursor = 25
	_ = m.RenderGlobalSearchModal(100, 24)
	_, qCmd := m.handleGlobalSearchKey(tea.KeyMsg{Type: tea.KeyCtrlC})
	if qCmd == nil || !m.Quitting {
		t.Fatalf("expected ctrl+c in global search to quit")
	}
	m.Quitting = false
	m.closeModal("global_search")

	// 5. retirement_modal.go: zero cash contribute ('c', 'm') & zero balance withdraw ('w') notices, up/down + hits.
	savedCash := ws.Ledger.Balance(act.ID, kernel.ReserveCurrency)
	if savedCash > 0 {
		_ = ws.Ledger.Burn(ws.Clock.Tick, act.ID, kernel.ReserveCurrency, savedCash, "v450_ret", true)
	}
	m.viewCache = nil
	m.OpenRetirementModal()
	_, _ = m.handleRetirementModalKey("c")
	_, _ = m.handleRetirementModalKey("m")
	_, _ = m.handleRetirementModalKey("w")
	m.RetirementCursor = 1
	_, _ = m.handleRetirementModalKey("up")
	m.clearHits()
	_ = m.RenderRetirementModal(100, 24)
	v450ClickAllHits(t, m, "retirement_hits", func() {
		m.OpenRetirementModal()
		m.clearHits()
		_ = m.RenderRetirementModal(100, 24)
	})
	m.closeModal("retirement")
	if savedCash > 0 {
		_ = ws.Ledger.Mint(ws.Clock.Tick, act.ID, kernel.ReserveCurrency, savedCash, "v450_ret")
	}

	// 6. housing_modal.go: nil client guards, active lease lock & deposit display, enter queuing preview.
	_, _ = nilM.housingRowPreview(housingChoiceRow{})
	_, _ = nilM.handleHousingModalKey("esc")
	v450EditActivePerson(m, func(_ *kernel.Entity, pc *modern.PersonComponent) {
		pc.HousingMode = modern.HousingRent
		pc.HousingTier = modern.Tier1BR
		pc.LeaseLockUntilTick = ws.Clock.Tick + 8
		pc.LeaseDepositHeld = 200_000
	})
	m.OpenHousingModal()
	if out := m.RenderHousingModal(104, 26); out == "" {
		t.Fatalf("empty housing modal render")
	}
	_, _ = m.handleHousingModalKey("enter")
	m.popModal("preview")
	m.closeModal("housing")

	// 7. bucket_list_modal.go: narrow render + click goal row hits & Esc hit!
	m.OpenBucketListModal(false)
	m.clearHits()
	if out := m.RenderBucketListModal(86, 22); out == "" {
		t.Fatalf("empty bucket list render")
	}
	v450ClickAllHits(t, m, "bucket_list_hits", func() {
		m.OpenBucketListModal(false)
		m.clearHits()
		_ = m.RenderBucketListModal(86, 22)
	})
	m.closeModal("bucket_list")
}

// TestV450Pass9DeskTallHitsAndDrawerMargin renders tall Desk left-pane hits and
// deep Drawer branches (worldSubWorld, rich Property/Business/Equity inspection)
// for a solid >= 95.5% coverage margin on internal/tui.
func TestV450Pass9DeskTallHitsAndDrawerMargin(t *testing.T) {
	m, _ := v450NewRichModel(t, 45093)
	m.Width = 140
	m.Height = 76
	ws := m.Engine.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](act, m.Engine.Components, modern.CompPerson)

	// 1. Tall Desk view with whims, vows, crime heat, civil case, bucket list, youth/onboarding,
	// multiple chronicle pages (ChroniclePageOffset = 0 -> Next Page click), and opportunity + pending interrupt!
	v450EditActivePerson(m, func(_ *kernel.Entity, pc *modern.PersonComponent) {
		pc.IllicitHeat = 45
		pc.ActiveCivilCases = []modern.CivilLawsuit{
			{CaseID: "desk_civ", Kind: "defamation", Role: "plaintiff", CountryISO3: "USA", ClaimUSD: 25_000_00, ResolveTick: ws.Clock.Tick + 3},
		}
		pc.Whims = []modern.ActiveWhim{
			{ID: "dw1", Kind: "wish", TemplateID: "wish_travel", CreatedTick: ws.Clock.Tick, ExpiresTick: ws.Clock.Tick + 10},
		}
		pc.LifeVows = []modern.ActiveVow{
			{ID: modern.VowMinimalist4Items, StartedTick: ws.Clock.Tick - 3, SustainedMonths: 3},
		}
		pc.LegalStatus = modern.LegalStatusIndicted
	})
	for i := 0; i < 30; i++ {
		ws.Chronicle = append(ws.Chronicle, kernel.ChronicleEntry{
			Tick:     ws.Clock.Tick,
			Seq:      uint64(20000 + i),
			ActorID:  act.ID,
			Category: "life",
			Text:     kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Tall desk chronicle"), "ru": kernel.StrParam("Хроника")}),
		})
	}
	ws.Opportunities = []kernel.Opportunity{
		{
			ID: "v450_tall_opp", Kind: "deal", Category: "career",
			Title:     kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Executive Invite"), "ru": kernel.StrParam("Приглашение")}),
			Detail:    kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Details"), "ru": kernel.StrParam("Детали")}),
			ExpiresAt: ws.Clock.Tick + 5,
		},
	}
	m.ActiveTab = TabDesk
	m.ChroniclePageOffset = 0
	m.DismissedOnboardingStage = ""
	m.viewCache = nil
	m.clearHits()
	if out := m.RenderLifeView(m.cachedHUD(), 130, 74, false); out == "" {
		t.Fatalf("empty tall desk render")
	}
	v450ClickAllHits(t, m, "desk_tall_all_hits", func() {
		m.ActiveTab = TabDesk
		m.ChroniclePageOffset = 0
		m.DismissedOnboardingStage = ""
		m.ClearModals()
		m.clearHits()
		_ = m.RenderLifeView(m.cachedHUD(), 130, 74, false)
	})
	// Click Desk opportunity while a pending interrupt exists -> opens interrupt modal.
	ws.PendingInterrupts = []kernel.PendingInterrupt{
		{
			ID:      "desk_opp_intr",
			Title:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Urgent"), "ru": kernel.StrParam("Срочно")}),
			Body:    kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Act"), "ru": kernel.StrParam("Действие")}),
			Choices: []kernel.InterruptChoice{{ID: "ok", Label: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("OK"), "ru": kernel.StrParam("ОК")})}},
		},
	}
	m.clearHits()
	_ = m.RenderLifeView(m.cachedHUD(), 130, 74, false)
	v450ClickAllHits(t, m, "desk_opp_with_interrupt", func() {
		m.ClearModals()
		m.clearHits()
		_ = m.RenderLifeView(m.cachedHUD(), 130, 74, false)
	})
	ws.PendingInterrupts = nil

	// 2. Drawer deep branches: TabSocial+worldSubWorld, TabItems owned rich Property,
	// TabBusiness rich Business, TabMarkets equity with negative earnings surprise & positive delta.
	m.ActiveTab = TabSocial
	m.WorldSubTab = worldSubWorld
	m.CityCursor = 0
	m.viewCache = nil
	if out := m.RenderInspectDrawerDocked(46, 36); out == "" {
		t.Fatalf("empty drawer on TabSocial+worldSubWorld")
	}
	m.WorldSubTab = 0

	// Owned property with Multifamily occupancy, active renovation, joint mortgage, eviction, rezoning, golden visa.
	propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(propEnt, m.Engine.Components, modern.CompProperty, modern.PropertyComponent{
		PropertyClass:          modern.PropClassMultifamily,
		PropertyTier:           modern.MFGrade4Plex,
		CityID:                 pc0.ResidenceCityID,
		Currency:               kernel.ReserveCurrency,
		PurchasePrice:          600_000_00,
		CurrentValue:           720_000_00,
		TotalUnits:             4,
		OccupiedUnits:          3,
		JointMortgage:          true,
		PendingRenovationLevel: 2,
		RenovationLockUntil:    ws.Clock.Tick + 5,
		UseMode:                sim.PropUseRental,
	})
	ws.Graph.Add(kernel.Relation{From: act.ID, To: propEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	m.ActiveTab = TabItems
	m.ItemsFocusCatalog = false
	m.ItemOwnedCursor = 0
	m.viewCache = nil
	if out := m.RenderInspectDrawerDocked(46, 40); out == "" {
		t.Fatalf("empty drawer on rich Property")
	}

	// Equity with LastEarningsSurpriseBps < 0 and DeltaPct > 0.
	for _, id := range ws.Entities.ByKind(kernel.KindMarket) {
		ent := ws.Entities.Get(id)
		if ent == nil {
			continue
		}
		if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](ent, m.Engine.Components, modern.CompMarket); okM {
			mc.LastEarningsSurpriseBps = -320
			mc.PrevPrice = 100_00
			mc.Price = 108_00
			_ = kernel.SetComponent(ent, m.Engine.Components, modern.CompMarket, mc)
			break
		}
	}
	m.ActiveTab = TabMarkets
	m.MarketsFocusBonds = false
	m.MarketCursor = 0
	m.viewCache = nil
	if out := m.RenderInspectDrawerDocked(46, 40); out == "" {
		t.Fatalf("empty drawer on rich Equity")
	}
}
