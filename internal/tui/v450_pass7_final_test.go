package tui

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// TestV450Pass7DeskDrawerAndEndscreen targets remaining uncovered branches in
// desk.go, drawer.go, and endscreen.go with real model states and hitboxes.
func TestV450Pass7DeskDrawerAndEndscreen(t *testing.T) {
	m, _ := v450NewRichModel(t, 45071)
	m.Width = 120
	m.Height = 34

	ws := m.Engine.State
	act := ws.Entities.Get(ws.ActiveActorID)

	// 1. Seed Desk & Drawer states: sabbatical, medical leave, childhood/retirement pursuit,
	// acquired mobility, civic campaign, active visas, active language course, foundation,
	// minimized opportunity, active opportunity, and 30+ chronicle entries for pagination.
	v450EditActivePerson(m, func(a *kernel.Entity, pc *modern.PersonComponent) {
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](a, m.Engine.Components, modern.CompHealth)
		hc.SabbaticalUntilTick = ws.Clock.Tick + 4
		hc.MedicalLeaveUntilTick = ws.Clock.Tick + 3
		hc.MedicalLeavePayRatio = 0.70
		hc.Injury = &modern.InjuryCondition{Kind: "sprain_minor", Severity: "minor", MonthsLeft: 3, PausesSports: true}
		hc.AcquiredMobilityImpaired = true
		hc.RehabUntilTick = ws.Clock.Tick + 4
		_ = kernel.SetComponent(a, m.Engine.Components, modern.CompHealth, hc)
		pc.RetirementPursuit = "mentoring"
		pc.ActiveLanguageCourse = "fr"
		pc.CivicOffice = &modern.CivicOfficeState{
			CountryID:      pc.ResidenceCountryID,
			CountryISO3:    "USA",
			Track:          "electoral",
			CampaignActive: true,
		}
		pc.Foundation = &modern.PrivateFoundationAccount{
			ID:              "found_1",
			Focus:           "education",
			Currency:        kernel.ReserveCurrency,
			InitialCorpus:   5_000_000_00,
			EstablishedTick: ws.Clock.Tick,
		}
		pc.ActiveVisas = append(pc.ActiveVisas, modern.VisaRecord{
			CountryISO3:   "DEU",
			Kind:          "work",
			ExpiresAtTick: ws.Clock.Tick + 24,
		})
	})

	// Add 35 chronicle entries so pagination > 1 page.
	for i := 0; i < 35; i++ {
		ws.Chronicle = append(ws.Chronicle, kernel.ChronicleEntry{
			Tick:     ws.Clock.Tick,
			Seq:      uint64(10000 + i),
			ActorID:  act.ID,
			Category: "life",
			Text:     kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Chronicle test entry"), "ru": kernel.StrParam("Запись хроники")}),
		})
	}
	// Seed an opportunity + a minimized modal so Desk dock shows both.
	ws.Opportunities = append(ws.Opportunities, kernel.Opportunity{
		ID:        "v450_desk_opp",
		Kind:      "deal",
		Category:  "career",
		Title:     kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Board Seat Offer"), "ru": kernel.StrParam("Совет директоров")}),
		Detail:    kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Advisory role"), "ru": kernel.StrParam("Роль советника")}),
		ExpiresAt: ws.Clock.Tick + 6,
		Pinned:    true,
	})
	m.MinimizedModals = []MinimizedModal{
		{Kind: MinimizedOpportunity, RefID: "other_opp", TitleEN: "Saved Offer", TitleRU: "Сохранённое"},
		{Kind: MinimizedCredit, TitleEN: "Credit", TitleRU: "Кредит"},
	}
	m.viewCache = nil

	// Render Desk tab in EN & RU, wide & narrow (rightW = 42 clamp), with out-of-range page offset clamp,
	// then click all Desk hits (StatusModal, AgencyRhythmModal, CrimeModal, BucketListModal, CivilCourtModal,
	// chronicle Prev/Next page, minimized modal reopen, opportunity click).
	m.ActiveTab = TabDesk
	m.ChroniclePageOffset = 999 // clamps to last page
	m.clearHits()
	deskOut := m.RenderLifeView(m.cachedHUD(), 110, 30, false)
	if deskOut == "" {
		t.Fatalf("expected non-empty Desk tab render")
	}
	v450ClickAllHits(t, m, "desk_rich_en", func() {
		m.ActiveTab = TabDesk
		m.ChroniclePageOffset = 25
		m.MinimizedModals = []MinimizedModal{
			{Kind: MinimizedOpportunity, RefID: "other_opp", TitleEN: "Saved Offer", TitleRU: "Сохранённое"},
		}
		m.clearHits()
		_ = m.RenderLifeView(m.cachedHUD(), 110, 30, false)
	})

	// Render Desk in RU and narrow width (88x26) to hit RU minimized title & rightW clamp.
	m.Lang = "ru"
	m.ChroniclePageOffset = 0
	m.MinimizedModals = []MinimizedModal{
		{Kind: MinimizedCredit, TitleEN: "Credit", TitleRU: "Кредит"},
	}
	m.clearHits()
	_ = m.RenderLifeView(m.cachedHUD(), 88, 26, false)
	m.Lang = "en"

	// Clear sabbatical check with medical-leave-only branch too.
	v450EditActivePerson(m, func(a *kernel.Entity, _ *modern.PersonComponent) {
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](a, m.Engine.Components, modern.CompHealth)
		hc.SabbaticalUntilTick = 0
		_ = kernel.SetComponent(a, m.Engine.Components, modern.CompHealth, hc)
	})
	_ = m.RenderLifeView(m.cachedHUD(), 110, 30, false)

	// 2. Drawer inspection across all tabs: TabWorld (InspectCity with disaster), TabSocial (rich partner + secrets),
	// TabBusiness (biz with board pressure, franchise, rival reaction), TabItems (property with reno/eviction/rezone/golden visa),
	// TabMarkets (equity with earnings surprise), TabDesk (compact drawer overlay).
	// Add a partner with LDR, Alimony, Pregnancy, RivalryScore, FavorBalance, PinLevel.
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](act, m.Engine.Components, modern.CompPerson)
	partner := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 85},
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Elena Vance"), "ru": kernel.StrParam("Елена Вэнс")}),
	})
	_ = kernel.SetComponent(partner, m.Engine.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Elena Vance", FullNameRU: "Елена Вэнс", AgeYears: 29,
		ResidenceCountryID: pc0.ResidenceCountryID,
		ResidenceCityID:    pc0.ResidenceCityID + 1, // different city -> LDR
	})
	relP := ws.Graph.Add(kernel.Relation{
		From: act.ID, To: partner.ID, Kind: kernel.RelPartner, Strength: 75,
		Meta: map[string]float64{
			modern.MetaRomance: 78,
			modern.MetaFavor:   12.5,
			modern.MetaRivalry: 35,
		},
		CreatedAt: 1,
	})
	modern.SetRelationStage(relP, modern.StageDating, 1)

	// Add a second dating partner so Wedding modal can cycle targets.
	partner2 := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 82},
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Samira Patel"), "ru": kernel.StrParam("Самира Патель")}),
	})
	_ = kernel.SetComponent(partner2, m.Engine.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Samira Patel", FullNameRU: "Самира Патель", AgeYears: 28,
		ResidenceCountryID: pc0.ResidenceCountryID, ResidenceCityID: pc0.ResidenceCityID,
	})
	relP2 := ws.Graph.Add(kernel.Relation{
		From: act.ID, To: partner2.ID, Kind: kernel.RelPartner, Strength: 80,
		Meta: map[string]float64{modern.MetaRomance: 82}, CreatedAt: 1,
	})
	modern.SetRelationStage(relP2, modern.StageDating, 1)

	// Add a minor child (ineligible heir) + an adult child (eligible heir) + deceased estranged kin.
	minorChild := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Leo Mercer"), "ru": kernel.StrParam("Лео Мерсер")}),
	})
	_ = kernel.SetComponent(minorChild, m.Engine.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Leo Mercer", FullNameRU: "Лео Мерсер", AgeYears: 9,
		BirthTick: ws.Clock.Tick - 108, ResidenceCountryID: pc0.ResidenceCountryID, ResidenceCityID: pc0.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: act.ID, To: minorChild.ID, Kind: kernel.RelChild, Strength: 85, CreatedAt: 1})

	adultChild := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Clara Mercer"), "ru": kernel.StrParam("Клара Мерсер")}),
	})
	_ = kernel.SetComponent(adultChild, m.Engine.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Clara Mercer", FullNameRU: "Клара Мерсер", AgeYears: 22,
		BirthTick: ws.Clock.Tick - 264, ResidenceCountryID: pc0.ResidenceCountryID, ResidenceCityID: pc0.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: act.ID, To: adultChild.ID, Kind: kernel.RelChild, Strength: 90, CreatedAt: 1})

	// Add secrets on partner (confirmed + suspected + hidden sandbox) for Drawer intel lines.
	storeEnt, store, okS := modern.FindSecretsStore(ws, m.Engine.Components)
	if !okS || storeEnt == nil {
		storeEnt = ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: modern.SecretsPoolDefID, Alive: true, CreatedAt: 1})
		store = modern.SecretsStoreComponent{}
	}
	store.Secrets = append(store.Secrets,
		modern.SecretRecord{ID: "sec_conf", SubjectID: partner.ID, Kind: modern.SecretKindUndeclaredOffshore, Severity: 75, HolderIDs: []kernel.EntityID{act.ID}},
		modern.SecretRecord{ID: "sec_susp", SubjectID: partner2.ID, Kind: modern.SecretKindHiddenAffair, Severity: 55, HolderIDs: []kernel.EntityID{act.ID}},
		modern.SecretRecord{ID: "sec_hid", SubjectID: partner.ID, Kind: modern.SecretKindAccountingFraud, Severity: 80},
	)
	store.IntelDossiers = append(store.IntelDossiers,
		modern.IntelKnowledgeRecord{ViewerID: act.ID, SecretID: "sec_conf", Tier: modern.IntelConfirmed, LastUpdatedTick: ws.Clock.Tick},
		modern.IntelKnowledgeRecord{ViewerID: act.ID, SecretID: "sec_susp", Tier: modern.IntelSuspected, LastUpdatedTick: ws.Clock.Tick},
	)
	_ = kernel.SetComponent(storeEnt, m.Engine.Components, modern.CompSecrets, store)

	m.ShowDrawer = true
	m.paneMaxOffsets = nil // triggers lazy init in drawer.go:750
	for _, tab := range []Tab{TabDesk, TabCareer, TabBusiness, TabMarkets, TabItems, TabSocial, TabWorld} {
		m.ActiveTab = tab
		m.viewCache = nil
		if out := m.RenderInspectDrawerDocked(42, 34); out == "" {
			t.Fatalf("empty drawer render on tab %v", tab)
		}
	}
	if ov := m.RenderInspectDrawerOverlay(90, 28); ov == "" {
		t.Fatalf("empty compact drawer overlay render")
	}

	// 3. Endscreen: retired + dead actor, ineligible minor heir in EN & RU,
	// EndPetCustodyIdx = 2 clamp on dead actor, clicking heir row & continue button, 'e' evolved world.
	m2, _ := v450NewRichModel(t, 45072)
	ws2 := m2.Engine.State
	act2 := ws2.Entities.Get(ws2.ActiveActorID)
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](act2, m2.Engine.Components, modern.CompPerson)
	// Add minor heir (index 0) and adult heir (index 1).
	minor2 := ws2.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Kid Heir"), "ru": kernel.StrParam("Ребёнок")}),
	})
	_ = kernel.SetComponent(minor2, m2.Engine.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Kid Heir", FullNameRU: "Ребёнок", AgeYears: 8,
		BirthTick: ws2.Clock.Tick - 96, ResidenceCountryID: pc2.ResidenceCountryID, ResidenceCityID: pc2.ResidenceCityID,
	})
	ws2.Graph.Add(kernel.Relation{From: act2.ID, To: minor2.ID, Kind: kernel.RelChild, Strength: 80, CreatedAt: 1})

	adult2 := ws2.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Adult Heir"), "ru": kernel.StrParam("Взрослый Наследник")}),
	})
	_ = kernel.SetComponent(adult2, m2.Engine.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Adult Heir", FullNameRU: "Взрослый Наследник", AgeYears: 24,
		BirthTick: ws2.Clock.Tick - 288, ResidenceCountryID: pc2.ResidenceCountryID, ResidenceCityID: pc2.ResidenceCityID,
	})
	ws2.Graph.Add(kernel.Relation{From: act2.ID, To: adult2.ID, Kind: kernel.RelChild, Strength: 95, CreatedAt: 1})

	// Render endscreen while deceased (alive=false) with narrow width (boxW = width-2), EndPetCustodyIdx = 2.
	v450EditActivePerson(m2, func(a *kernel.Entity, p *modern.PersonComponent) {
		a.Alive = false
		p.DeathCauseKey = modern.DeathCauseOldAge
		p.Foundation = &modern.PrivateFoundationAccount{ID: "f2", Focus: "arts", Currency: kernel.ReserveCurrency, InitialCorpus: 2_000_000_00}
	})
	m2.openModal("end_screen")
	m2.EndPetCustodyIdx = 2
	m2.clearHits()
	esOut := m2.RenderEndScreen(76, 26)
	if esOut == "" {
		t.Fatalf("empty narrow end screen render")
	}
	// Test ineligible heir message in EN and RU if any heir is ineligible.
	sum2 := m2.client().QueryLifeSummary(m2.Lang)
	for i, h := range sum2.Heirs {
		if !h.Eligible {
			m2.EndHeirCursor = i
			m2.Lang = "en"
			m2.continueWithSelectedHeir(sum2)
			m2.Lang = "ru"
			m2.continueWithSelectedHeir(sum2)
			m2.Lang = "en"
			break
		}
	}
	// Click heir row & continue button hits on end screen.
	m2.openModal("end_screen")
	m2.EndHeirCursor = 0
	m2.clearHits()
	_ = m2.RenderEndScreen(118, 34)
	v450ClickAllHits(t, m2, "endscreen_hits", func() {
		m2.openModal("end_screen")
		m2.EndHeirCursor = 0
		m2.clearHits()
		_ = m2.RenderEndScreen(118, 34)
	})
	// Press 'e' on end screen -> StartNewLifeInEvolvedWorld.
	m2.openModal("end_screen")
	_, _ = m2.handleEndScreenKey("e")
	// Quit confirm reset guard on handleEndScreenKey.
	m2.openModal("end_screen")
	m2.QuitConfirmPending = true
	_, _ = m2.handleEndScreenKey("esc")
}

// TestV450Pass7TabKeysAndCommands covers uncovered branches in
// model_keys_biz_social.go, model_keys_markets_items.go, model_keys_life_career.go, and model_commands.go.
func TestV450Pass7TabKeysAndCommands(t *testing.T) {
	m, _ := v450NewRichModel(t, 45073)
	m.Width = 120
	m.Height = 34

	ws := m.Engine.State
	act := ws.Entities.Get(ws.ActiveActorID)

	// 1. model_keys_biz_social.go:
	// Mint plenty of cash and start 2 self-managed businesses so pressing 's' triggers "Already self-managing 2 businesses".
	_ = ws.Ledger.Mint(ws.Clock.Tick, act.ID, kernel.ReserveCurrency, 50_000_000, "v450_biz_seed")
	rawB1, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "consumer", SeedCapital: 2_000_000})
	_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawB1})
	rawB2, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "consumer", SeedCapital: 2_000_000, Archetype: modern.BizArchetypeHospitalityVenue})
	_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawB2})
	m.viewCache = nil

	m.ActiveTab = TabBusiness
	m.BizCursor = 1
	_, _ = m.handleBusinessKey("up")
	_, _ = m.handleBusinessKey("down")
	_, _ = m.handleBusinessKey("n") // already self-managing 2 businesses!
	if !strings.Contains(m.StatusMsg, "2") {
		t.Fatalf("expected 2-business self-manage guard, got %q", m.StatusMsg)
	}
	_, _ = m.handleBusinessKey("u") // menu tier cycle on hospitality venue
	m.popModal("preview")
	_, _ = m.handleBusinessKey("t") // target rival / sector
	m.popModal("preview")

	// Test broke cash guards on business ('n', 'm') and social ('g').
	savedCash := ws.Ledger.Balance(act.ID, kernel.ReserveCurrency)
	if savedCash > 0 {
		_ = ws.Ledger.Burn(ws.Clock.Tick, act.ID, kernel.ReserveCurrency, savedCash, "v450_test", true)
	}
	m.viewCache = nil
	_, _ = m.handleBusinessKey("n")
	_, _ = m.handleBusinessKey("m")
	m.ActiveTab = TabSocial
	_, _ = m.handleSocialKey("g")
	if savedCash > 0 {
		_ = ws.Ledger.Mint(ws.Clock.Tick, act.ID, kernel.ReserveCurrency, savedCash, "v450_test")
	}
	m.viewCache = nil

	// Dead contact guards on TabSocial ('p', 'r', 'm', 'w') + pin cycling.
	dead := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: false,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Ghost Peer"), "ru": kernel.StrParam("Призрак")}),
	})
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](act, m.Engine.Components, modern.CompPerson)
	_ = kernel.SetComponent(dead, m.Engine.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Ghost Peer", FullNameRU: "Призрак", AgeYears: 40,
		ResidenceCountryID: pc0.ResidenceCountryID, ResidenceCityID: pc0.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: act.ID, To: dead.ID, Kind: kernel.RelFriend, Strength: 60, CreatedAt: 1})
	m.viewCache = nil
	soc := m.client().QuerySocial(m.Lang)
	for i, c := range soc.Contacts {
		if !c.Alive {
			m.SocialCursor = i
			_, _ = m.handleSocialKey("p")
			_, _ = m.handleSocialKey("r")
			_, _ = m.handleSocialKey("m")
			_, _ = m.handleSocialKey("w")
			break
		}
	}
	// Pin cycling on a living contact (pin_high -> pin_low -> pin_normal).
	for i, c := range soc.Contacts {
		if c.Alive {
			m.SocialCursor = i
			_, _ = m.handleSocialKey("p")
			m.popModal("preview")
			_, _ = m.handleSocialKey("p")
			m.popModal("preview")
			break
		}
	}

	// 2. model_keys_markets_items.go:
	m.ActiveTab = TabMarkets
	m.MarketsSortMode = 2
	_ = m.marketSortLabel(false)
	m.MarketsSortMode = 3
	_ = m.marketSortLabel(false)
	m.MarketsSectorFilter = "unknown_sector_v450"
	_ = m.marketSectorFilterLabel(false)
	m.MarketsSectorFilter = ""
	m.MarketsFocusBonds = false
	m.MarketCursor = 1
	_, _ = m.handleMarketsKey("up")
	_, _ = m.handleMarketsKey("down")
	// Bonds focus + private deals empty guards ('a', 'v', 'p').
	m.MarketsFocusBonds = true
	_, _ = m.handleMarketsKey("b")
	m.popModal("preview")
	_, _ = m.handleMarketsKey("s")
	m.popModal("preview")
	_, _ = m.handleMarketsKey("a")
	_, _ = m.handleMarketsKey("v")
	_, _ = m.handleMarketsKey("p")
	m.popModal("preview")

	// TabItems: auto-loan financing ('f'), sell with no owned item, property rental/use/agency toggles.
	m.ActiveTab = TabItems
	m.ItemsFocusCatalog = true
	m.ItemFinanceAuto = true
	_, _ = m.handleItemsKey("b")
	m.popModal("preview")
	m.ItemsFocusCatalog = false
	_, _ = m.handleItemsKey("down")
	_, _ = m.handleItemsKey("s")
	m.popModal("preview")
	// Add a residential property directly and cycle 'r' (rent mult) and 't' (use mode / agency).
	propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(propEnt, m.Engine.Components, modern.CompProperty, modern.PropertyComponent{
		PropertyClass: modern.PropClassResidential,
		PropertyTier:  modern.Tier1BR,
		CityID:        pc0.ResidenceCityID,
		Currency:      kernel.ReserveCurrency,
		PurchasePrice: 250_000_00,
		CurrentValue:  280_000_00,
		UseMode:       sim.PropUseRental,
	})
	ws.Graph.Add(kernel.Relation{From: act.ID, To: propEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	m.viewCache = nil
	m.ItemOwnedCursor = 0
	_, _ = m.handleItemsKey("r")
	m.popModal("preview")
	_, _ = m.handleItemsKey("t")
	m.popModal("preview")

	// 3. model_keys_life_career.go:
	m.ActiveTab = TabDesk
	m.MinimizedModals = []MinimizedModal{{Kind: MinimizedCredit, TitleEN: "Credit", TitleRU: "Кредит"}}
	ws.Opportunities = []kernel.Opportunity{
		{
			ID: "v450_pin_opp", Kind: "deal", Category: "career",
			Title:     kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Pin Test"), "ru": kernel.StrParam("Тест")}),
			Detail:    kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Detail"), "ru": kernel.StrParam("Деталь")}),
			ExpiresAt: ws.Clock.Tick + 5,
		},
	}
	m.DeskCursor = 0
	_, _ = m.handlePaneKey("down", false)
	_, _ = m.handlePaneKey("p", false) // pin opp
	_, _ = m.handlePaneKey("up", false)
	_, _ = m.handlePaneKey("enter", false) // reopen minimized modal
	m.closeModal("credit")
	_, _ = m.handlePaneKey("g", false) // opens global search
	m.closeModal("global_search")
	// cycleYouthAllowancePolicy on nil client and live model.
	(&Model{}).cycleYouthAllowancePolicy()
	m.cycleYouthAllowancePolicy()

	// TabCareer: mobility block, degree/license block, job search toggle.
	m.ActiveTab = TabCareer
	v450EditActivePerson(m, func(a *kernel.Entity, pc *modern.PersonComponent) {
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](a, m.Engine.Components, modern.CompHealth)
		hc.AcquiredMobilityImpaired = true
		_ = kernel.SetComponent(a, m.Engine.Components, modern.CompHealth, hc)
		pc.NotSeekingJob = true
	})
	_, _ = m.handleJobsKey("j") // toggles job search from NotSeekingJob
	_, _ = m.handleJobsKey("e") // education / night school

	// 4. model_commands.go: activeTabPanes, scrollActiveTabPane, opportunity & interrupt & preview modal keys.
	for _, tab := range []Tab{TabDesk, TabCareer, TabBusiness, TabMarkets, TabItems, TabSocial, TabWorld} {
		m.ActiveTab = tab
		_ = m.activeTabPanes()
		m.scrollActiveTabPane(1)
	}
	m.MarketsFocusBonds = true
	m.ActiveTab = TabMarkets
	_ = m.activeTabPanes()
	m.ShowDrawer = true
	m.scrollActiveTabPane(1)
	m.ShowDrawer = false

	// Preview modal minimize via 'tab'.
	rawF, _ := sim.MarshalPayload(sim.SetFocusPayload{Focus: kernel.FocusRecover})
	_ = m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetFocus, Payload: rawF})
	_, _ = m.handlePreviewModalKey("tab")
	if len(m.MinimizedModals) == 0 {
		t.Fatalf("expected minimized preview modal after tab")
	}

	// Interrupt modal keys: 'l', 'v', empty interrupts close.
	ws.PendingInterrupts = []kernel.PendingInterrupt{
		{
			ID:      "v450_int_k",
			Title:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Alert"), "ru": kernel.StrParam("Внимание")}),
			Body:    kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Body"), "ru": kernel.StrParam("Текст")}),
			Choices: []kernel.InterruptChoice{{ID: "c1", Label: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("OK"), "ru": kernel.StrParam("ОК")})}},
		},
	}
	m.openModal("interrupt")
	_, _ = m.handleInterruptModalKey("l")
	_, _ = m.handleInterruptModalKey("v")
	ws.PendingInterrupts = nil
	_, _ = m.handleInterruptModalKey("enter") // closes empty interrupt modal
	if m.ensureStack().Has("interrupt") {
		t.Fatalf("expected interrupt modal closed when no pending interrupts")
	}

	// Opportunity modal keys: missing ActiveOppID, 'd' dismiss, '1' / 'enter'.
	m.ActiveOppID = "nonexistent"
	m.openModal("opportunity")
	_, _ = m.handleOppModalKey("enter")
	m.ActiveOppID = "v450_pin_opp"
	m.openModal("opportunity")
	_, _ = m.handleOppModalKey("d")
}

// TestV450Pass7ModalsWheelAgencyCredsEstate covers modal_stack.go wheel handlers,
// agency_rhythm_modal.go, credentials_modal.go, and estate_modal.go.
func TestV450Pass7ModalsWheelAgencyCredsEstate(t *testing.T) {
	m, _ := v450NewRichModel(t, 45074)
	m.Width = 120
	m.Height = 32
	ws := m.Engine.State
	act := ws.Entities.Get(ws.ActiveActorID)

	// 1. modal_stack.go: handleWheel across all active modals.
	ws.PendingInterrupts = []kernel.PendingInterrupt{
		{
			ID:    "wheel_intr",
			Title: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Wheel"), "ru": kernel.StrParam("Колесо")}),
			Body:  kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Body"), "ru": kernel.StrParam("Текст")}),
			Choices: []kernel.InterruptChoice{
				{ID: "c1", Label: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("1"), "ru": kernel.StrParam("1")})},
				{ID: "c2", Label: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("2"), "ru": kernel.StrParam("2")})},
			},
		},
	}
	m.openModal("interrupt")
	_, _ = m.handleWheel(1, 20, 10)
	m.closeModal("interrupt")
	ws.PendingInterrupts = nil

	// Crime wheel across tabs 0, 1, 2.
	m.OpenCrimeModal()
	for _, ct := range []int{0, 1, 2} {
		m.CrimeTab = ct
		_ = m.RenderCrimeModal(120, 32)
		_, _ = m.handleWheel(1, 20, 10)
	}
	m.closeModal("crime")

	// Preview, JournalGraph, LifeReview, Diff, ActionsHub, LaunchFork (scenario & sandbox), HOF (tabs 1, 2), Education.
	m.OpenJournalGraph()
	_ = m.RenderJournalGraphModal(120, 32)
	_, _ = m.handleWheel(1, 20, 10)
	m.closeModal("journal_graph")

	m.OpenLifeReview()
	_ = m.RenderLifeReviewModal(120, 32)
	_, _ = m.handleWheel(1, 20, 10)
	m.closeModal("life_review")

	m.ForkTimeline()
	m.OpenTimelineDiff()
	_ = m.RenderTimelineDiffModal(120, 32)
	_, _ = m.handleWheel(1, 20, 10)
	m.closeModal("diff")

	m.OpenActionsHub()
	_ = m.RenderActionsHubModal(120, 32)
	_, _ = m.handleWheel(1, 20, 10)
	_, _ = m.handleWheel(-1, 20, 10)
	m.closeModal("actions_hub")

	m.openModal("launch_fork")
	m.LaunchMode = sim.LaunchModeScenario
	_, _ = m.handleWheel(1, 20, 10)
	m.LaunchMode = sim.LaunchModeCustomBirth
	_, _ = m.handleWheel(1, 20, 10)
	m.closeModal("launch_fork")

	m.OpenHallOfFameModal()
	m.HOFTab = 1
	_, _ = m.handleWheel(1, 20, 10)
	m.HOFTab = 2
	_, _ = m.handleWheel(1, 20, 10)
	m.closeModal("hall_of_fame")

	// Nil hitRegistry / minimizedDock lazy init.
	m.hitRegistry = nil
	m.clearHits()
	m.minimizedDock = nil
	_ = m.ensureDock()

	// 2. agency_rhythm_modal.go: whims (wish & fear), vows (crossroads & breached), rhythm blocks, tab cycling.
	v450EditActivePerson(m, func(_ *kernel.Entity, pc *modern.PersonComponent) {
		pc.Whims = []modern.ActiveWhim{
			{ID: "w_fear", Kind: "fear", TemplateID: "fear_layoff", CreatedTick: ws.Clock.Tick, ExpiresTick: ws.Clock.Tick + 12},
			{ID: "w_wish", Kind: "wish", TemplateID: "wish_travel", CreatedTick: ws.Clock.Tick, ExpiresTick: ws.Clock.Tick + 12},
		}
		pc.LifeVows = []modern.ActiveVow{
			{ID: modern.VowMinimalist4Items, StartedTick: ws.Clock.Tick - 6, SustainedMonths: 6, PendingCrossroads: true},
			{ID: modern.VowZeroFlight, StartedTick: ws.Clock.Tick - 10, Breached: true, BreachCount: 1},
		}
	})
	m.OpenAgencyRhythmModal(0)
	// Cycle tabs via '1'..'4' and 'right', confront fear & dismiss wish, renounce vow crossroads, adjust rhythm blocks.
	_, _ = m.handleAgencyRhythmModalKey("right") // 0 -> 1
	_, _ = m.handleAgencyRhythmModalKey("right") // 1 -> 2 (loads draft blocks)
	_, _ = m.handleAgencyRhythmModalKey("right") // 2 -> 3
	_, _ = m.handleAgencyRhythmModalKey("1")     // back to tab 0
	m.AgencyCursor = 0
	_, _ = m.handleAgencyRhythmModalKey("x") // confront fear or dismiss whim
	m.AgencyCursor = 0
	_, _ = m.handleAgencyRhythmModalKey("x")
	m.AgencyTab = 1
	m.AgencyCursor = 0
	_, _ = m.handleAgencyRhythmModalKey("r") // renounce vow crossroads
	for _, tab := range []int{0, 1, 2, 3} {
		m.AgencyTab = tab
		if out := m.RenderAgencyRhythmModal(100, 26); out == "" {
			t.Fatalf("empty agency rhythm modal tab %d", tab)
		}
	}
	m.closeModal("agency_rhythm")
	// Nil client guard.
	_, _ = (&Model{}).handleAgencyRhythmModalKey("esc")

	// 3. credentials_modal.go: render all tabs, trigger ineligible/insufficient-cash notices in EN & RU, CredModalNotice.
	savedCash := ws.Ledger.Balance(act.ID, kernel.ReserveCurrency)
	if savedCash > 0 {
		_ = ws.Ledger.Burn(ws.Clock.Tick, act.ID, kernel.ReserveCurrency, savedCash, "v450_test", true)
	}
	m.viewCache = nil
	m.OpenCredentialsModal()
	m.CredTab = 9 // clamps
	m.CredShowAll = true
	m.CredModalNotice = "Prerequisite missing"
	if out := m.RenderCredentialsModal(110, 30); out == "" {
		t.Fatalf("empty credentials modal render")
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for i := 0; i < 6; i++ {
			m.CredCursor = i
			_, _ = m.handleCredentialsModalKey("enter")
		}
	}
	m.Lang = "en"
	if savedCash > 0 {
		_ = ws.Ledger.Mint(ws.Clock.Tick, act.ID, kernel.ReserveCurrency, savedCash, "v450_test")
	}
	m.viewCache = nil
	m.closeModal("credentials")

	// 4. estate_modal.go: business handover cycling, will presets, scaled amounts, nil client guard.
	rawB, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "consumer", SeedCapital: 5_000_000})
	_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawB})
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](act, m.Engine.Components, modern.CompPerson)
	heir := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Estate Heir"), "ru": kernel.StrParam("Наследник")}),
	})
	_ = kernel.SetComponent(heir, m.Engine.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Estate Heir", FullNameRU: "Наследник", AgeYears: 25,
		BirthTick: ws.Clock.Tick - 300, ResidenceCountryID: pc0.ResidenceCountryID, ResidenceCityID: pc0.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: act.ID, To: heir.ID, Kind: kernel.RelChild, Strength: 90, CreatedAt: 1})
	m.viewCache = nil

	m.OpenEstateModal()
	m.EstateBizIdx = 0
	m.EstateBizHeirIdx = 1
	m.EstateAmountTierIdx = 3
	if amt := m.estateScaledAmount(0); amt <= 0 {
		t.Fatalf("expected positive scaled amount for base=0, got %d", amt)
	}
	for _, key := range []string{"left", "right", "down", "left", "right", "down", "down", "down", "left", "right"} {
		_, _ = m.handleEstateModalKey(key)
	}
	if out := m.RenderEstateModal(110, 30); out == "" {
		t.Fatalf("empty estate modal render")
	}
	m.closeModal("estate")
	(&Model{}).OpenEstateModal()
}

// TestV450Pass7HOFBizLeversFamilyPlanTravelCivic covers hall_of_fame_modal.go,
// business_levers_modal.go, family_plan_modal.go, travel_wedding_modal.go, and civic_modal.go.
func TestV450Pass7HOFBizLeversFamilyPlanTravelCivic(t *testing.T) {
	m, _ := v450NewRichModel(t, 45075)
	m.Width = 120
	m.Height = 32
	ws := m.Engine.State
	act := ws.Entities.Get(ws.ActiveActorID)

	// 1. hall_of_fame_modal.go: 2+ entries, Compare tab cycling ('c', left/right), evolved spawn missing keyframe,
	// handed_off outcome badge, clicking entry row hits.
	hofRecs := []sim.HallOfFameRecord{
		{ID: "hof1", FullNameEN: "Alice One", FullNameRU: "Алиса", Outcome: "handed_off", PeakNetWorthUSD: 1_500_000_00, TimelineID: "missing_tl", WorldSnapshotTick: 10},
		{ID: "hof2", FullNameEN: "Bob Two", FullNameRU: "Боб", Outcome: "deceased", PeakNetWorthUSD: 500_000_00, TimelineID: "missing_tl2", WorldSnapshotTick: 20},
	}
	m.OpenHallOfFameModal()
	m.HOFEntries = hofRecs
	m.HOFCursor = 0
	m.HOFTab = 0
	m.clearHits()
	if out := m.RenderHallOfFameModal(116, 30); out == "" {
		t.Fatalf("empty HOF modal render")
	}
	v450ClickAllHits(t, m, "hof_entries_hits", func() {
		m.OpenHallOfFameModal()
		m.HOFEntries = hofRecs
		m.clearHits()
		_ = m.RenderHallOfFameModal(116, 30)
	})
	m.OpenHallOfFameModal()
	m.HOFEntries = hofRecs
	_, _ = m.handleHallOfFameKey("c") // jumps to tab 2 Compare
	_, _ = m.handleHallOfFameKey("left")
	_, _ = m.handleHallOfFameKey("right")
	_ = m.RenderHallOfFameModal(116, 30)
	m.HOFTab = 0
	_, _ = m.handleHallOfFameKey("e") // missing keyframe toast if TimelineStore != nil
	m.closeModal("hall_of_fame")

	// 2. business_levers_modal.go: bounds clamping (-0.20..0.25, 0..0.30, 0..0.50), hire & fire headcount,
	// BizLeversNotice, clicking all hits (row select + Esc).
	rawB, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "consumer", SeedCapital: 5_000_000, HireManager: true})
	_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawB})
	m.viewCache = nil
	m.OpenBusinessLeversModal(false)
	m.BizLeversCursor = 2
	m.BizLeversPricing = 0.24
	_, _ = m.handleBusinessLeversModalKey("right") // clamps to 0.25
	m.BizLeversPricing = -0.19
	_, _ = m.handleBusinessLeversModalKey("left") // clamps to -0.20
	m.BizLeversCursor = 3                         // marketing
	m.BizLeversMarketing = 0.29
	_, _ = m.handleBusinessLeversModalKey("right") // clamps to 0.30
	m.BizLeversMarketing = 0.01
	_, _ = m.handleBusinessLeversModalKey("left") // clamps to 0
	m.BizLeversCursor = 4                         // reinvest
	m.BizLeversReinvest = 0.49
	_, _ = m.handleBusinessLeversModalKey("right") // clamps to 0.50
	m.BizLeversReinvest = 0.01
	_, _ = m.handleBusinessLeversModalKey("left") // clamps to 0
	m.BizLeversHeadcount = 55                     // hire detail + maxStep=5
	m.BizLeversNotice = "Lever notice test"
	m.clearHits()
	if out := m.RenderBusinessLeversModal(100, 28); out == "" {
		t.Fatalf("empty business levers render")
	}
	v450ClickAllHits(t, m, "biz_levers_hits", func() {
		m.OpenBusinessLeversModal(false)
		m.BizLeversHeadcount = 1 // fire detail branch
		m.clearHits()
		_ = m.RenderBusinessLeversModal(100, 28)
	})
	m.closeModal("business_levers")

	// 3. family_plan_modal.go: seed TTC, ActiveIVF, ActiveSurrogacy, ActiveAdoption, ParentalLeave,
	// PostpartumCooldown, FertilityPreserved, FamilyPlanNotice; render wide & compact.
	v450EditActivePerson(m, func(a *kernel.Entity, pc *modern.PersonComponent) {
		pc.TryingToConceive = true
		pc.PostpartumCooldownUntilTick = ws.Clock.Tick + 3
		pc.ParentalLeaveUntilTick = ws.Clock.Tick + 4
		pc.ParentalLeavePayRatio = 0.80
		pc.FertilityPreserved = true
		sp, _, _ := kernel.GetComponent[modern.SocialProfileComponent](a, m.Engine.Components, modern.CompSocial)
		sp.ActiveIVF = &modern.IVFCycleState{MonthsLeft: 2, TotalMonths: 3, CountryISO3: "USA"}
		sp.ActiveSurrogacy = &modern.SurrogacyState{MonthsLeft: 10, TotalMonths: 14, CountryISO3: "USA"}
		sp.ActiveAdoption = &modern.AdoptionState{Bracket: "infant", MonthsLeft: 6, TotalMonths: 12, CountryISO3: "USA"}
		sp.IVFCyclesAttempted = 2
		_ = kernel.SetComponent(a, m.Engine.Components, modern.CompSocial, sp)
	})
	m.OpenFamilyPlanModal()
	m.FamilyPlanNotice = "Cycle already active"
	if out := m.RenderFamilyPlanModal(100, 26); out == "" {
		t.Fatalf("empty family plan modal render")
	}
	if out := m.RenderFamilyPlanModal(80, 20); out == "" {
		t.Fatalf("empty compact family plan render")
	}
	for i := 0; i < 6; i++ {
		m.FamilyPlanModalCursor = i
		_, _ = m.handleFamilyPlanModalKey("enter")
		m.popModal("preview")
	}
	m.closeModal("family_plan")

	// 4. travel_wedding_modal.go: 2 eligible dating contacts cycling WeddingTargetID, WeddingNotice,
	// VisitedISO3s stamps + Travel modal destination clicks + nil client guard.
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](act, m.Engine.Components, modern.CompPerson)
	for _, nm := range []string{"Partner A", "Partner B"} {
		pe := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam(nm), "ru": kernel.StrParam(nm)}),
		})
		_ = kernel.SetComponent(pe, m.Engine.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: nm, FullNameRU: nm, AgeYears: 27,
			ResidenceCountryID: pc0.ResidenceCountryID, ResidenceCityID: pc0.ResidenceCityID,
		})
		rel := ws.Graph.Add(kernel.Relation{From: act.ID, To: pe.ID, Kind: kernel.RelPartner, Strength: 85, Meta: map[string]float64{modern.MetaRomance: 85}, CreatedAt: 1})
		modern.SetRelationStage(rel, modern.StageDating, 1)
	}
	v450EditActivePerson(m, func(_ *kernel.Entity, pc *modern.PersonComponent) {
		pc.VisitedISO3s = []string{"USA", "JPN", "DEU", "FRA"}
	})
	m.OpenWeddingModal(0)
	m.WeddingNotice = "Venue notice"
	_, _ = m.handleWeddingModalKey("right") // cycles WeddingTargetID
	_, _ = m.handleWeddingModalKey("left")
	if out := m.RenderWeddingModal(84, 22); out == "" {
		t.Fatalf("empty wedding modal render")
	}
	m.closeModal("wedding")

	m.OpenTravelModal("")
	m.TravelNotice = "Passport ready"
	m.clearHits()
	if out := m.RenderTravelModal(90, 24); out == "" {
		t.Fatalf("empty travel modal render")
	}
	v450ClickAllHits(t, m, "travel_dest_hits", func() {
		m.OpenTravelModal("")
		m.clearHits()
		_ = m.RenderTravelModal(90, 24)
	})
	m.closeModal("travel")
	_, _ = (&Model{}).handleTravelModalKey("esc")
	_, _ = (&Model{}).handleTravelModalKey("down")

	// 5. civic_modal.go: ActiveBill (sign/veto/override), PostOfficeState (former leader),
	// parties (ruling/coalition/banned), CivicNotice, clicking all hits across civic tabs 0, 1, 2.
	countryEnt := ws.Entities.Get(pc0.ResidenceCountryID)
	if countryEnt != nil {
		if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, m.Engine.Components, modern.CompCountry); okC {
			cc.ActiveBill = &modern.LegislativeBillState{
				ID:           "bill_1",
				PolicyID:     "tax_reform",
				SponsorID:    act.ID,
				Stage:        "executive_desk",
				SupportBps:   6200,
				VetoedByExec: true,
			}
			_ = kernel.SetComponent(countryEnt, m.Engine.Components, modern.CompCountry, cc)
		}
	}
	v450EditActivePerson(m, func(_ *kernel.Entity, pc *modern.PersonComponent) {
		pc.CivicOffice = &modern.CivicOfficeState{
			CountryID:       pc.ResidenceCountryID,
			CountryISO3:     "USA",
			Track:           "electoral",
			Rung:            4,
			PeakRung:        4,
			ExecTermsServed: 1,
			ApprovalRating:  58,
			PostOffice: &modern.PostOfficeState{
				Eligible:               true,
				PeakOfficeRole:         "head_of_state",
				PensionActive:          true,
				MonthlyPensionLocal:    1_500_000,
				EnvoyMissionsCompleted: 2,
			},
		}
	})
	m.OpenCivicModal()
	m.CivicNotice = "Legislative alert"
	for _, tab := range []int{0, 1, 2} {
		m.CivicTab = tab
		m.CivicCursor = 0
		m.clearHits()
		if out := m.RenderCivicModal(116, 30); out == "" {
			t.Fatalf("empty civic modal tab %d", tab)
		}
		v450ClickAllHits(t, m, "civic_tab_hits", func() {
			m.OpenCivicModal()
			m.CivicTab = tab
			m.clearHits()
			_ = m.RenderCivicModal(116, 30)
		})
	}
	m.closeModal("civic")
}
