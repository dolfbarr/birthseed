package tui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

var tuiKeyPrefixLeakRe = regexp.MustCompile(`\b(?:modern|core|ui|tab|hud)\.[a-z0-9_]+`)

func TestGate3TUIL10nAndCommandTitleParityAudit(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(14451, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 32, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 8_000_000, StartingEducation: 85,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// 1. Registered command title parity: every command in Engine.RegisteredCommands() must have localized EN & RU titles.
	regCmds := eng.RegisteredCommands()
	if len(regCmds) == 0 {
		t.Fatal("expected non-empty Engine.RegisteredCommands()")
	}
	for _, cmdType := range regCmds {
		enTitle := humanCommandTitle(cmdType, false)
		ruTitle := humanCommandTitle(cmdType, true)
		if enTitle == "" || enTitle == cmdType {
			t.Fatalf("humanCommandTitle(%q, false) missing/raw fallback: %q", cmdType, enTitle)
		}
		if ruTitle == "" || ruTitle == cmdType || ruTitle == enTitle {
			t.Fatalf("humanCommandTitle(%q, true) missing/untranslated: en=%q ru=%q", cmdType, enTitle, ruTitle)
		}
	}

	var violations []string
	checkFrame := func(lang, screen string, frame string, vp [2]int) {
		plain := ansi.Strip(frame)
		lines := strings.Split(plain, "\n")
		if len(lines) > vp[1] {
			violations = append(violations, fmt.Sprintf("[%s] %s exceeds viewport height %d > %d", lang, screen, len(lines), vp[1]))
		}
		for li, ln := range lines {
			if w := ansi.StringWidth(ln); w > vp[0] {
				violations = append(violations, fmt.Sprintf("[%s] %s line %d exceeds width %d > %d", lang, screen, li+1, w, vp[0]))
				break
			}
		}
		if strings.Contains(plain, "[missing:") {
			violations = append(violations, fmt.Sprintf("[%s] %s contains [missing:]", lang, screen))
		}
		if strings.Contains(plain, "{{") || strings.Contains(plain, "}}") {
			violations = append(violations, fmt.Sprintf("[%s] %s contains unresolved template marker {{", lang, screen))
		}
		if tuiKeyPrefixLeakRe.MatchString(plain) {
			violations = append(violations, fmt.Sprintf("[%s] %s leaks raw locale key: %v", lang, screen, tuiKeyPrefixLeakRe.FindAllString(plain, 3)))
		}
		for _, badTok := range []string{
			"legal_complete", "clinical_care", "legal_marker", "legal_lgr",
			"peer_role", "screen_queued", "panel_queued", "tech_office",
			"luxury_watch", "health_plan", "property_ins", "life_ins",
			"micro_mobility", "art_collection", "fitness_gear", "arts_gear", "maker_gear", "hobby_fitness", "transit_pass",
			"martial_arts_gear", "camera_gear", "garden_gear", "sailing_craft",
			"ultra_luxury", "home_gym", "wine_cellar", "marine_vessel", "private_security", "wealth_manager",
			"owned_primary", "apartment_1br", "family_home", "suburban_house",
			"luxury_villa_estate", "private_compound_island", "residential_multifamily", "land_agri_timber",
			"mf_4plex", "mf_12unit", "mf_40unit", "land_small_plot", "land_cropland", "land_timberland",
			"credit_line", "sbloc", "commercial_office", "commercial_retail", "commercial_warehouse", "auto_loan",
			"child_trust", "charity_legacy", "philanthropist", "vc_growth", "pe_buyout", "sbloc_collateral_locked",
			"drought_heat", "natural_disaster", "asylum_article_1f_bar",
			"family_hands_on", "assisted_facility", "sibling_split", "therapy_cert", "enter_show", "civic_lifestyle",
			"wrongful_termination", "medical_malpractice", "landlord_tenant_breach", "ip_patent_infringement", "defamation_nda",
			"chronic_burnout", "ptsd_grief", "visit_5_countries", "bucket_list_full", "psych_med_requires_condition",
			"Cryo=true", "Cryo=false", "(а)", "(ась)", "UTF-free", "ВМФ",
		} {
			if strings.Contains(plain, badTok) {
				violations = append(violations, fmt.Sprintf("[%s] %s leaks raw/mistranslated token %q", lang, screen, badTok))
			}
		}
		if lang == "ru" {
			for _, enLeak := range []string{
				"Action Blocked", "Success Chance", "Monthly Net:", "Passive:",
				"Identity:", "Gender:", "Host Law:", "Co-parent:", "  Log: ",
				"Screen Scheduled", "Final Panel", "[Veteran]", "(Pending)",
				"Max DTI", "5/1 ARM",
				"SBLOC", "Max LTV", "Call 70%",
				"Climate TPS", "Active Disaster", "Tsunami Risk", "Building Code",
				"ACOG", "Крио=true", "Крио=false",
			} {
				if strings.Contains(plain, enLeak) {
					violations = append(violations, fmt.Sprintf("[%s] %s leaks English/mixed UI string %q", lang, screen, enLeak))
				}
			}
		}
	}

	viewports := [][2]int{{120, 36}, {80, 24}}
	for _, lang := range []string{"en", "ru"} {
		m := NewModel(eng, Options{Lang: lang, ForceColorUnicode: true, Width: 120, Height: 36})
		// Create a sandbox timeline fork so TimelineDiff renders live branch deltas.
		m.ForkTimeline()

		// Modals list (audited at BOTH 120x36 and 80x24)
		openers := []struct {
			name string
			open func()
			quit func()
		}{
			{"SettingsModal", func() { m.OpenSettingsModal() }, func() { m.CloseModal("settings") }},
			{"JobSearchModal", func() { m.OpenJobSearchModal() }, func() { m.CloseModal("job_search") }},
			{"IdentityModal", func() { m.OpenIdentityModal() }, func() { m.CloseModal("identity") }},
			{"FamilyPlanModal", func() { m.OpenFamilyPlanModal() }, func() { m.CloseModal("family_plan") }},
			{"ContraceptionModal", func() { m.OpenContraceptionModal() }, func() { m.CloseModal("contraception") }},
			{"EstateModal", func() { m.OpenEstateModal() }, func() { m.CloseModal("estate") }},
			{"MobilityModal", func() { m.OpenMobilityModal("USA") }, func() { m.CloseModal("mobility") }},
			{"WeddingModal", func() { m.OpenWeddingModal(0) }, func() { m.CloseModal("wedding") }},
			{"TravelModal", func() { m.OpenTravelModal("") }, func() { m.CloseModal("travel") }},
			{"FamilyTreeModal", func() { m.OpenFamilyTreeModal(false) }, func() { m.CloseModal("family_tree") }},
			{"BucketListModal", func() { m.OpenBucketListModal(false) }, func() { m.CloseModal("bucket_list") }},
			{"EducationModal", func() { m.OpenEducationModal() }, func() { m.CloseModal("education") }},
			{"CredentialsModal", func() { m.OpenCredentialsModal() }, func() { m.CloseModal("credentials") }},
			{"PlansModal", func() { m.OpenPlansModal() }, func() { m.CloseModal("plans") }},
			{"DatingModal", func() { m.OpenDatingModal() }, func() { m.CloseModal("dating") }},
			{"FinanceModal", func() { m.OpenFinanceModal() }, func() { m.CloseModal("finance") }},
			{"DisputeModal", func() { m.OpenDisputeModal() }, func() { m.CloseModal("dispute") }},
			{"SocialCirclesModal", func() { m.OpenSocialCirclesModal() }, func() { m.CloseModal("social_circles") }},
			{"MortgageModal", func() { m.OpenMortgageModal() }, func() { m.CloseModal("mortgage") }},
			{"HousingModal", func() { m.OpenHousingModal() }, func() { m.CloseModal("housing") }},
			{"CreditModal", func() { m.OpenCreditModal() }, func() { m.CloseModal("credit") }},
			{"GlobalSearchModal", func() { m.OpenGlobalSearch() }, func() { m.CloseModal("global_search") }},
			{"LifeReviewModal", func() { m.OpenLifeReview() }, func() { m.CloseModal("life_review") }},
			{"MemoirReaderModal", func() { m.OpenMemoirReader() }, func() { m.CloseModal("memoir") }},
			{"Desk/BookMode", func() { m.ActiveTab = TabDesk; m.ShowBookMode = true }, func() { m.ShowBookMode = false }},
			{"JournalGraph", func() { m.OpenJournalGraph() }, func() { m.CloseModal("journal_graph") }},
			{"AutopilotModal", func() { m.OpenAutopilotModal() }, func() { m.CloseModal("autopilot") }},
			{"RetirementModal", func() { m.OpenRetirementModal() }, func() { m.CloseModal("retirement") }},
			{"CrimeModal", func() { m.CrimeTab = 0; m.OpenCrimeModal() }, func() { m.CloseModal("crime") }},
			{"CrimeModal/Syndicate", func() { m.CrimeTab = 1; m.OpenCrimeModal() }, func() { m.CloseModal("crime"); m.CrimeTab = 0 }},
			{"CrimeModal/CivilCourt", func() { m.OpenCivilCourtModal() }, func() { m.CloseModal("crime"); m.CrimeTab = 0 }},
			{"CivicModal/Ladder", func() { m.CivicTab = 0; m.OpenCivicModal() }, func() { m.CloseModal("civic") }},
			{"CivicModal/Policy", func() { m.CivicTab = 1; m.OpenCivicModal() }, func() { m.CloseModal("civic"); m.CivicTab = 0 }},
			{"AutoInvestModal", func() { m.OpenAutoInvestModal() }, func() { m.CloseModal("autoinvest") }},
			{"LiquidationModal", func() {
				var targetID kernel.EntityID
				if mk := m.cachedMarkets(); len(mk.Equities) > 0 {
					targetID = mk.Equities[0].MarketID
				}
				m.OpenLiquidationModal(targetID)
			}, func() { m.CloseModal("liquidation") }},
			{"LifestyleModal", func() { m.OpenLifestyleModal() }, func() { m.CloseModal("lifestyle") }},
			{"StatusModal/All", func() { m.OpenStatusModal(0) }, func() { m.CloseModal("status_inspector") }},
			{"StatusModal/Health", func() { m.OpenStatusModal(1) }, func() { m.CloseModal("status_inspector") }},
			{"StatusModal/Stress", func() { m.OpenStatusModal(2) }, func() { m.CloseModal("status_inspector") }},
			{"StatusModal/BW", func() { m.OpenStatusModal(3) }, func() { m.CloseModal("status_inspector") }},
			{"StatusModal/Eff", func() { m.OpenStatusModal(4) }, func() { m.CloseModal("status_inspector") }},
			{"ParentingModal", func() { m.OpenParentingModal() }, func() { m.CloseModal("parenting") }},
			{"ElderCareModal/Parents", func() { m.OpenElderCareModal() }, func() { m.CloseModal("elder_care") }},
			{"ElderCareModal/Self", func() { m.OpenElderCareModal(); m.ElderCareTab = 1 }, func() { m.CloseModal("elder_care") }},
			{"FamilyOfficeModal", func() { m.OpenFamilyOfficeModal() }, func() { m.CloseModal("family_office") }},
			{"RemittanceModal", func() { m.OpenRemittanceModal() }, func() { m.CloseModal("remittance") }},
			{"SecretsModal/Own", func() { m.OpenSecretsModal(); m.SecretsTab = 0 }, func() { m.CloseModal("secrets") }},
			{"SecretsModal/Leverage", func() { m.OpenSecretsModal(); m.SecretsTab = 1 }, func() { m.CloseModal("secrets") }},
			{"SecretsModal/Ops", func() { m.OpenSecretsModal(); m.SecretsTab = 2 }, func() { m.CloseModal("secrets") }},
			{"VisaMatrixModal", func() { m.OpenVisaMatrixModal() }, func() { m.CloseModal("visa_matrix") }},
			{"CityCompareModal", func() { m.OpenCityCompareModal() }, func() { m.CloseModal("city_compare") }},
			{"TaxFIRESimModal", func() { m.OpenTaxFIRESimModal() }, func() { m.CloseModal("tax_fire_sim") }},
			{"HallOfFameModal", func() { m.OpenHallOfFameModal() }, func() { m.CloseModal("hall_of_fame") }},
			{"ActiveProcessesModal", func() { m.OpenActiveProcessesModal() }, func() { m.CloseModal("active_processes") }},
			{"NotificationLogModal", func() { m.OpenNotificationLogModal() }, func() { m.CloseModal("notifications") }},
			{"AgencyRhythmModal/Goals", func() { m.OpenAgencyRhythmModal(0) }, func() { m.CloseModal("agency_rhythm") }},
			{"AgencyRhythmModal/Vows", func() { m.OpenAgencyRhythmModal(1) }, func() { m.CloseModal("agency_rhythm") }},
			{"AgencyRhythmModal/Rhythm", func() { m.OpenAgencyRhythmModal(2) }, func() { m.CloseModal("agency_rhythm") }},
			{"AgencyRhythmModal/Rituals", func() { m.OpenAgencyRhythmModal(3) }, func() { m.CloseModal("agency_rhythm") }},
			{"SanctuaryModal/Passion", func() { m.OpenSanctuaryModal(0) }, func() { m.CloseModal("sanctuary") }},
			{"SanctuaryModal/Collections", func() { m.OpenSanctuaryModal(1) }, func() { m.CloseModal("sanctuary") }},
			{"SanctuaryModal/Home", func() { m.OpenSanctuaryModal(2) }, func() { m.CloseModal("sanctuary") }},
			{"TimelineDiffModal", func() { m.OpenTimelineDiff() }, func() { m.CloseModal("diff") }},
		}

		// Desktop tabs, Inspector Drawer, LaunchFork, HelpModal, ActionsHub & ALL 28+ Modals at BOTH 120x36 & 80x24
		for _, vp := range viewports {
			_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			tag := fmt.Sprintf("%dx%d", vp[0], vp[1])

			m.ShowDrawer = false
			m.ActiveTab = TabDesk
			checkFrame(lang, "TabDesk/"+tag, m.View(), vp)

			m.ShowDrawer = true
			checkFrame(lang, "TabDesk+Drawer/"+tag, m.View(), vp)
			m.ShowDrawer = false

			for subIdx, subTab := range []Tab{TabCareer, TabBusiness, TabMarkets, TabItems, TabCashflow} {
				m.ActiveTab = subTab
				m.MoneySubTab = subIdx
				checkFrame(lang, fmt.Sprintf("TabCareer.sub%d/%s", subIdx, tag), m.View(), vp)
			}

			m.ActiveTab = TabSocial
			for sub := 0; sub < 2; sub++ {
				m.WorldSubTab = sub
				checkFrame(lang, fmt.Sprintf("TabSocial.sub%d/%s", sub, tag), m.View(), vp)
			}

			// Launch Fork screen (Random & Custom)
			m.OpenModal("launch_fork")
			m.LaunchMode = modern.LaunchModeRandomBirth
			checkFrame(lang, "LaunchFork.Random/"+tag, m.View(), vp)
			m.LaunchMode = modern.LaunchModeCustomBirth
			checkFrame(lang, "LaunchFork.Custom/"+tag, m.View(), vp)
			m.CloseModal("launch_fork")

			// Help Modal
			m.OpenModal("help")
			checkFrame(lang, "HelpModal/"+tag, m.View(), vp)
			m.CloseModal("help")

			// Actions Hub across every category
			m.OpenActionsHub()
			hub := eng.QueryActionsHub(lang, sim.ActionHubContext{})
			for ci := range hub.Categories {
				m.HubCategoryIdx = ci
				checkFrame(lang, fmt.Sprintf("ActionsHub.cat%d/%s", ci, tag), m.View(), vp)
			}
			m.CloseModal("actions_hub")

			for _, op := range openers {
				op.open()
				checkFrame(lang, op.name+"/"+tag, m.View(), vp)
				op.quit()
			}

			// Transition Step Preview Modal
			trRaw, _ := sim.MarshalPayload(sim.TransitionStepPayload{Step: "clinical_care", TargetGender: modern.GenderNonBinary})
			trEnv := kernel.CommandEnvelope{Type: sim.CmdTransitionStep, Payload: trRaw}
			m.OpenPreviewImmediate(trEnv)
			checkFrame(lang, "Preview.TransitionStep/"+tag, m.View(), vp)
			m.ActivePreview = nil
			m.PendingCmd = nil
		}
	}

	if len(violations) > 0 {
		t.Fatalf("Gate 3 TUI L10n Audit failed (%d violation(s)):\n- %s", len(violations), strings.Join(violations, "\n- "))
	}
}
