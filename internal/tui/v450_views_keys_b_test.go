package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV450ClusterBKeysMarketsItemsBizSocialLifeCareerCashflow(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450401)

	// Buy an equity, a bond, a CD, a vehicle, and a property so ALL Markets/Items/Cashflow/Drawer branches activate.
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

	// 1. Markets keys: Easy mode + Pro mode (equities & bonds & CD & private deals).
	m.ActiveTab = TabMarkets
	m.ProMarketsMode = false
	for _, k := range []string{"down", "up", "enter", "a", "p", "s", "k", "d", "r", "m"} {
		_, _ = m.handleMarketsKey(k)
		m.CloseModal("preview")
		m.CloseModal("autoinvest")
		m.CloseModal("retirement")
		m.CloseModal("liquidation")
	}
	m.ProMarketsMode = true
	for _, k := range []string{"h", "y", "z", "right", "]", "[", "up", "down", "t", "o", "x", "left", "down", "up", "b", "enter", "s", "n", "u", "g", "d", "r", "k"} {
		_, _ = m.handleMarketsKey(k)
		m.CloseModal("preview")
		m.CloseModal("liquidation")
	}
	for _, tenor := range []int{3, 12, 36, 60, 120} {
		_ = formatBondTenorLabel(tenor, false)
		_ = formatBondTenorLabel(tenor, true)
		_ = formatCDTenorLabel(tenor, false)
		_ = formatCDTenorLabel(tenor, true)
	}
	_ = m.marketSectorFilterLabel(false)
	_ = m.marketSectorFilterLabel(true)
	_ = m.marketSortLabel(false)
	_ = m.marketSortLabel(true)

	// 2. Items keys: Catalog + Owned + Garage + Property keys.
	m.ActiveTab = TabItems
	m.ItemsFocusCatalog = true
	for _, k := range []string{"a", "a", "f", "down", "up", "b", "enter", "h", "c", "m", "p", "left", "down", "up", "d", "s", "x", "u", "t", "g", "e", "w", "k", "r", "right"} {
		_, _ = m.handleItemsKey(k)
		m.CloseModal("preview")
		m.CloseModal("housing")
		m.CloseModal("credit")
		m.CloseModal("mortgage")
		m.CloseModal("plans")
	}

	// 3. Business keys: Launch + Owned + Levers + FO.
	m.ActiveTab = TabBusiness
	m.BizFocusLaunch = false
	for _, k := range []string{"right", "a", "down", "up", "n", "m", "left", "down", "up", "r", "k", "u", "b", "o", "g", "t", "y", "p", "x", "h", "v", "s", "c", "f"} {
		_, _ = m.handleBusinessKey(k)
		m.CloseModal("preview")
		m.CloseModal("business_levers")
		m.CloseModal("family_office")
	}

	// 4. Social keys: filters, sort, peers, actions, modals, sandbox switch.
	m.ActiveTab = TabSocial
	for _, k := range []string{"z", "z", "z", "z", "z", "s", "s", "s", "t", "t", "down", "up", "g", "enter", "v", "n", "a", "x", "m", "d", "u", "r", "k", "o", "h", "b", "y", "c", "f", "alt+w", "p"} {
		_, _ = m.handleSocialKey(k)
		for _, mid := range []string{"preview", "dating", "finance", "dispute", "contraception", "social_circles", "family_plan", "estate", "family_tree", "parenting", "elder_care", "wedding"} {
			m.CloseModal(mid)
		}
	}
	_ = m.socialFilterLabel(false)
	_ = m.socialFilterLabel(true)
	_ = m.socialSortLabel(false)
	_ = m.socialSortLabel(true)

	// 5. World keys: cursor, relocate, search, visa, compare, panes, mobility, ICT, fork, civic, lobby, switch, diff, mortgage, review, travel, remit.
	m.ActiveTab = TabWorld
	for _, k := range []string{"down", "up", "r", "g", "x", "c", "[", "]", "v", "t", "k", "o", "y", "b", "d", "m", "e", "p", "f"} {
		_, _ = m.handleWorldKey(k)
		for _, mid := range []string{"preview", "global_search", "visa_matrix", "city_compare", "mobility", "civic", "timeline_diff", "mortgage", "life_review", "travel", "remittance"} {
			m.CloseModal(mid)
		}
	}

	// 6. Cashflow keys.
	m.ActiveTab = TabCashflow
	for _, k := range []string{"h", "c", "m", "p", "r", "f", "o", "a", "a", "a", "a", "a", "a", "down", "up"} {
		_, _ = m.handleCashflowKey(k)
		for _, mid := range []string{"housing", "credit", "mortgage", "plans", "retirement", "tax_fire_sim", "family_office"} {
			m.CloseModal(mid)
		}
	}

	// 7. Jobs / Career keys.
	m.ActiveTab = TabCareer
	for _, k := range []string{"down", "up", "enter", "s", "u", "h", "l", "b", "t", "k", "r", "n", "g", "x", "p", "y", "o"} {
		_, _ = m.handleJobsKey(k)
		for _, mid := range []string{"preview", "lifestyle", "education", "job_search", "credentials", "retirement", "actions_hub"} {
			m.CloseModal(mid)
		}
	}

	// 8. Life / Desk pane keys + view tab cycling.
	m.ActiveTab = TabDesk
	for _, k := range []string{"down", "up", "shift+down", "shift+up", "*", "m", "left", "right", "h", "h", "b", "tab", "b", "k", "g", "d", "y", "u", "o", "t", "z", "s", "n", "[", "]"} {
		m.NotePromptActive = false
		_, _ = m.handlePaneKey(k, false)
		for _, mid := range []string{"memoir_reader", "crime", "bucket_list", "identity", "agency_rhythm", "sanctuary", "active_processes", "hall_of_fame", "secrets", "lifestyle", "notification_log"} {
			m.CloseModal(mid)
		}
	}
	m.NotePromptActive = false
	m.ActiveTab = TabCareer
	for i := 0; i < 6; i++ {
		_, _ = m.handlePaneKey("tab", false)
	}
	for i := 0; i < 6; i++ {
		_, _ = m.handlePaneKey("shift+tab", false)
	}
	m.ActiveTab = TabSocial
	_, _ = m.handlePaneKey("tab", false)
	_, _ = m.handlePaneKey("tab", false)
}

func TestV450ClusterBActionsHubDrawerHUDAndAllTabViews(t *testing.T) {
	t.Parallel()

	m, _ := v450NewRichModel(t, 450402)

	// 1. Actions Hub: open, category switching (1..8, tab, shift+tab, left, right), search typing, backspace, space, enter, render wide/compact/EN/RU/ASCII.
	m.OpenActionsHub()
	for _, msg := range []tea.KeyMsg{
		{Type: tea.KeyTab},
		{Type: tea.KeyShiftTab},
		{Type: tea.KeyRight},
		{Type: tea.KeyLeft},
		{Type: tea.KeyRunes, Runes: []rune{'2'}},
		{Type: tea.KeyRunes, Runes: []rune{'5'}},
		{Type: tea.KeyDown},
		{Type: tea.KeyUp},
		{Type: tea.KeyPgDown},
		{Type: tea.KeyPgUp},
		{Type: tea.KeyEnd},
		{Type: tea.KeyHome},
		{Type: tea.KeyRunes, Runes: []rune{'/'}},
		{Type: tea.KeyRunes, Runes: []rune{'r', 'e', 's', 't'}},
		{Type: tea.KeySpace},
		{Type: tea.KeyBackspace},
		{Type: tea.KeyEsc}, // clears search
	} {
		_, _ = m.handleActionsHubKey(msg)
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderActionsHubModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderActionsHubModal %s %v", lang, vp)
			}
		}
	}
	m.Theme.ASCII = true
	_ = m.RenderActionsHubModal(120, 36)
	m.Theme.ASCII = false
	m.Lang = "en"
	if _, ok := FuzzyMatchScore("rest", "Rest & Recover"); !ok {
		t.Fatal("FuzzyMatchScore failed to match")
	}
	if !isMouseEscapeFragment([]rune("[<65;10;5M"), false) {
		t.Fatal("isMouseEscapeFragment failed to detect SGR mouse escape")
	}
	// Execute several hub intents directly to cover executeHubIntent switch.
	for _, intent := range []string{
		"open_education", "open_job_search", "open_credentials", "open_housing",
		"open_mortgage", "open_credit", "open_plans", "open_retirement",
		"open_lifestyle", "open_autoinvest", "open_dating", "open_finance",
		"open_dispute", "open_contraception", "open_social_circles", "open_identity",
		"open_family_plan", "open_estate", "open_mobility", "open_travel",
		"open_wedding", "open_family_tree", "open_bucket_list", "open_crime",
		"open_civic", "open_parenting", "open_elder_care", "open_family_office",
		"open_remittance", "open_secrets", "open_visa_matrix", "open_city_compare",
		"open_tax_fire", "open_agency_rhythm", "open_sanctuary", "open_status",
		"open_global_search", "open_memoir", "open_journal_graph", "open_life_review",
		"open_settings", "open_hall_of_fame",
	} {
		_ = m.executeHubIntent(intent)
		m.ClearModals()
	}

	// 2. Render EVERY primary tab + Inspect Drawer (docked & overlay) across EN/RU, Wide/Compact, Unicode/ASCII, Pro/Easy!
	tabs := []Tab{TabDesk, TabCareer, TabBusiness, TabMarkets, TabItems, TabCashflow, TabSocial, TabWorld}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, ascii := range []bool{false, true} {
			m.Theme = NewThemeWithOptions(ThemeOptions{ASCII: ascii, ForceColorUnicode: !ascii})
			for _, tab := range tabs {
				m.ActiveTab = tab
				if tab == TabMarkets {
					m.ProMarketsMode = false
					m.Width, m.Height = 120, 36
					_ = m.RenderFrame()
					m.Width, m.Height = 84, 24
					_ = m.RenderFrame()
					m.ProMarketsMode = true
				}
				m.ShowDrawer = true
				m.Width, m.Height = 130, 38
				_ = m.RenderFrame()
				_ = m.RenderInspectDrawerDocked(36, 30)
				_ = m.RenderInspectDrawerOverlay(84, 24)
				m.ShowDrawer = false
				m.Width, m.Height = 84, 24
				_ = m.RenderFrame()
			}
		}
	}
	m.Lang = "en"
	m.Theme = NewThemeWithOptions(ThemeOptions{ForceColorUnicode: true})

	// 3. Standalone helpers from views.go, views_v01b.go, desk.go, drawer.go, items_view.go, hud.go.
	for _, stg := range []string{"screening", "technical", "panel", "final", "offer", "other"} {
		_ = formatInterviewStageLabel(stg, false)
		_ = formatInterviewStageLabel(stg, true)
	}
	_ = disabledBtnLabel("[B] Buy")
	for _, rel := range []string{"spouse", "partner", "child", "parent", "sibling", "friend", "coworker", "rival", "other"} {
		_ = socialRelationBucket(rel)
		_ = isBloodRelativeRelation(rel)
	}
	for _, slot := range []string{"vehicle", "device", "jewelry", "art", "watch", "consumable", "other"} {
		_ = formatItemSlotLabel(slot, false)
		_ = formatItemSlotLabel(slot, true)
		_ = localizedItemSlot(slot, false)
		_ = localizedItemSlot(slot, true)
	}
	for _, g := range []string{modern.GenderWoman, modern.GenderMan, modern.GenderNonBinary} {
		_ = livingStatusRU(g, true)
		_ = livingStatusRU(g, false)
	}
	for _, cat := range []string{"life", "career", "finance", "health", "family", "world", "crime", "other"} {
		_ = humanCategoryLabel(cat, false)
		_ = humanCategoryLabel(cat, true)
	}
	for _, f := range []kernel.FocusMode{kernel.FocusGrindCareer, kernel.FocusUpskill, kernel.FocusNetwork, kernel.FocusScoutDeals, kernel.FocusRecover, ""} {
		_ = focusEffectHint(f, false)
		_ = focusEffectHint(f, true)
	}
	for _, st := range []string{"early_childhood", "school_age", "teen", "young_adult", "adult", "midlife", "senior", "other"} {
		_ = onboardingStageKey(st)
	}
	for mode := 0; mode < 5; mode++ {
		_ = autoInvestLabel(mode, false)
		_ = autoInvestLabel(mode, true)
	}
	_ = joinLeftRightOpt("Left", "Right", 40, false)
	_ = joinLeftRightOpt("Left", "Right", 40, true)
}
