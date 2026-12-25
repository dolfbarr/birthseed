package tui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

var (
	tuiKeyPrefixLeakRe = regexp.MustCompile(`\b(?:modern|core|ui|tab|hud)\.[a-z0-9_]+`)
	tuiURLRe           = regexp.MustCompile(`(?:https?://[^\s)\]]+|[a-zA-Z0-9.-]+\.(?:org|com|de|gov|net|io|uk|eu|ru)\b(?:/[^\s)\]]*)?|[0-9]{3}[a-z]{2,}…|--[a-z0-9-]+)`)
	tuiHotkeyPrefixRe  = regexp.MustCompile(`\[(?:Ctrl\+|Alt\+|Shift\+)?(?:Enter|Esc|Tab|Space|PgUp|PgDn|PgDown|Home|End|Up|Down|Left|Right|Del|Backspace|[A-Za-z0-9/+\-]{1,4}):`)
	tuiLatinTokenRe    = regexp.MustCompile(`[A-Za-z][A-Za-z0-9]*`)
)

var allowedTUIRULatinTokens = map[string]bool{
	// Brand, hotkeys, and UI navigation keys
	"birthseed": true, "enter": true, "esc": true, "tab": true, "space": true,
	"ctrl": true, "alt": true, "shift": true, "pgup": true, "pgdn": true, "pgdown": true,
	"home": true, "end": true, "up": true, "down": true, "left": true, "right": true,
	"del": true, "ins": true, "ok": true, "en": true, "ru": true,
	"f1": true, "f2": true, "f3": true, "f4": true, "f5": true, "f6": true,
	"f7": true, "f8": true, "f9": true, "f10": true, "f11": true, "f12": true,
	// Currencies, currency prefixes (CN¥, Rp), & ISO3 country codes (abbreviated codes in tables/tickers)
	"cn": true, "rp": true, "wrld": true,
	// Credit ratings, stress tiers, UI icon/pack/branch identifiers
	"aaa": true, "aa": true, "bbb": true, "bb": true, "ccc": true,
	"t1": true, "t2": true, "t3": true, "t4": true,
	"unicode": true, "nerd": true, "core": true, "modern": true,
	"main": true, "fork": true, "ta": true,
	"usd": true, "eur": true, "gbp": true, "jpy": true, "rub": true, "chf": true,
	"cad": true, "aud": true, "cny": true, "rmb": true, "inr": true, "pln": true,
	"krw": true, "brl": true, "mxn": true, "try": true, "ngn": true, "sgd": true,
	"hkd": true, "nzd": true, "sek": true, "nok": true, "aed": true, "zar": true,
	"kzt": true, "ron": true, "bgn": true, "huf": true, "clp": true, "myr": true,
	"usa": true, "deu": true, "gbr": true, "fra": true, "jpn": true, "chn": true,
	"ind": true, "rus": true, "bra": true, "can": true, "aus": true, "che": true,
	"sgp": true, "nld": true, "swe": true, "nor": true, "esp": true, "ita": true,
	"prt": true, "grc": true, "pol": true, "tur": true, "mex": true, "kor": true,
	"zaf": true, "nga": true, "are": true, "est": true, "hun": true, "bgr": true,
	"rou": true, "kaz": true, "nzl": true, "hkg": true, "chl": true, "mys": true,
	"irl": true, "aut": true, "bel": true, "dnk": true, "fin": true, "cze": true,
	"ukr": true, "isr": true, "sau": true, "egy": true, "arg": true, "col": true,
	"vnm": true, "tha": true, "idn": true, "phl": true, "twn": true,
	// Standard international acronyms & technical tokens used in Russian UI
	"it": true, "ai": true, "saas": true, "etf": true, "ipo": true, "reit": true,
	"vc": true, "pe": true, "ceo": true, "cto": true, "cfo": true, "vp": true, "gm": true,
	"mba": true, "phd": true, "md": true, "jd": true, "mbbs": true, "ba": true, "bs": true,
	"ma": true, "ms": true, "ll": true, "hnd": true, "cpa": true, "cfa": true, "atpl": true,
	"cefr": true, "stem": true, "ects": true, "kyc": true, "aml": true, "esg": true,
	"ngo": true, "vip": true, "fx": true, "cpi": true, "gdp": true, "ppp": true,
	"ebitda": true, "roi": true, "kpi": true, "rsu": true, "ux": true, "hr": true,
	"pr": true, "ip": true, "eu": true, "un": true, "us": true, "uk": true, "ie": true,
	"oecd": true, "wpp": true, "who": true, "imf": true, "iso": true, "iso3": true,
	"pdf": true, "json": true, "utf": true, "ascii": true, "yaml": true, "sql": true,
	"fire": true, "mnc": true, "ict": true, "whv": true, "dnv": true, "lgr": true,
	"nda": true, "llp": true, "llc": true, "ag": true, "gmbh": true, "iq": true,
	"sim": true, "nd": true, "bl": true, "okabe": true, "ito": true, "webaudio": true,
	// CEFR / quarter / rung / grade / typology axes codes
	"a1": true, "a2": true, "b1": true, "b2": true, "c1": true, "c2": true,
	"q1": true, "q2": true, "q3": true, "q4": true,
	"l1": true, "l2": true, "l3": true, "l4": true, "l5": true,
	"rskm": true, "rskc": true, "rsam": true, "rsac": true,
	"rbkm": true, "rbkc": true, "rbam": true, "rbac": true,
	"gskm": true, "gskc": true, "gsam": true, "gsac": true,
	"gbkm": true, "gbkc": true, "gbam": true, "gbac": true,
}

func isAllowedMarketTicker(tok string, dynamicAllowed map[string]bool) bool {
	if dynamicAllowed[tok] || dynamicAllowed[strings.ToLower(tok)] {
		return true
	}
	// Market tickers in parentheses/tables are all-uppercase ASCII with digits or 3-8 uppercase chars like US500, DE40, JPNREIT, US10Y.
	hasDigit := false
	allUpper := true
	for _, r := range tok {
		if r >= '0' && r <= '9' {
			hasDigit = true
		} else if r < 'A' || r > 'Z' {
			allUpper = false
			break
		}
	}
	if allUpper && hasDigit && len(tok) >= 3 && len(tok) <= 10 {
		return true
	}
	return false
}

func scanRULatinLeaks(plain string, dynamicAllowed map[string]bool) []string {
	cleaned := tuiURLRe.ReplaceAllString(plain, " ")
	cleaned = tuiHotkeyPrefixRe.ReplaceAllString(cleaned, "[")
	// Strip single-letter hotkey brackets like [A], [B/C], [1-3], [Ctrl+S].
	seen := make(map[string]bool)
	var leaks []string
	for _, tok := range tuiLatinTokenRe.FindAllString(cleaned, -1) {
		if len(tok) < 2 {
			continue
		}
		// Ignore truncated ASCII tokens ending right before ellipsis? No, check full tokens only!
		low := strings.ToLower(tok)
		if allowedTUIRULatinTokens[low] || isAllowedMarketTicker(tok, dynamicAllowed) {
			continue
		}
		// Ignore pure version strings like v3, v2232
		if tok[0] == 'v' && len(tok) >= 2 && tok[1] >= '0' && tok[1] <= '9' {
			continue
		}
		// Ignore compact 1-letter + digits like t0, t12, P50, L1, Q2, x0, x1, x2, Rp3, Rp4
		if len(tok) >= 2 && tok[0] == 'x' && tok[1] >= '0' && tok[1] <= '9' {
			continue
		}
		if len(tok) >= 3 && strings.HasPrefix(tok, "Rp") && tok[2] >= '0' && tok[2] <= '9' {
			continue
		}
		if len(tok) >= 2 && unicode.IsLetter(rune(tok[0])) && tok[1] >= '0' && tok[1] <= '9' {
			allDigitsAfter := true
			for _, r := range tok[1:] {
				if r < '0' || r > '9' {
					allDigitsAfter = false
					break
				}
			}
			if allDigitsAfter && (tok[0] == 't' || tok[0] == 'P' || tok[0] == 'L' || tok[0] == 'Q') {
				continue
			}
		}
		if !seen[tok] {
			seen[tok] = true
			leaks = append(leaks, tok)
		}
	}
	return leaks
}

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

	// Collect dynamic ticker symbols and ISO3/currency codes from the engine so the general Latin scanner
	// never false-positives on market symbols (e.g. JPNREIT, USHY, GLD) while catching real English UI leaks.
	dynamicAllowed := buildDynamicTUILatinAllowlist(eng)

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
			if latinLeaks := scanRULatinLeaks(plain, dynamicAllowed); len(latinLeaks) > 0 {
				violations = append(violations, fmt.Sprintf("[%s] %s non-allowlisted Latin token(s): %v", lang, screen, latinLeaks))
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
			{"CivicModal/Parties", func() { m.CivicTab = 2; m.OpenCivicModal() }, func() { m.CloseModal("civic"); m.CivicTab = 0 }},
			{"CivicModal/Parliament", func() { m.CivicTab = 3; m.OpenCivicModal() }, func() { m.CloseModal("civic"); m.CivicTab = 0 }},
			{"PackManagerModal", func() { m.OpenPackManagerModal() }, func() { m.CloseModal("pack_manager") }},
			{"TimelineManagerModal", func() { m.OpenTimelineManagerModal() }, func() { m.CloseModal("timeline_manager") }},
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

func buildDynamicTUILatinAllowlist(eng *sim.Engine) map[string]bool {
	allowed := make(map[string]bool)
	mkts := eng.QueryMarkets("ru", 1, 100)
	for _, eq := range mkts.Equities {
		allowed[eq.Ticker] = true
		for k := 2; k <= len(eq.Ticker); k++ {
			allowed[eq.Ticker[:k]] = true
		}
	}
	for _, res := range eng.Bundle.ResourceList() {
		allowed[string(res.ID)] = true
	}
	for _, c := range eng.Bundle.CountryList() {
		allowed[c.ISO3] = true
		allowed[string(c.Currency)] = true
	}
	if eng.Bundle.WorldEarth != nil {
		for _, r := range eng.Bundle.WorldEarth.Countries {
			allowed[r.ISO3] = true
		}
	}
	return allowed
}

// TestGate2TUIMultiStateLatinLeakAudit (UP-61 Gate 2) verifies zero non-allowlisted Latin leaks
// across rich multi-state RU TUI fixtures (EndScreen deceased, military/sports/research/debt/HUD pills)
// at BOTH 120x36 (wide) and 80x24 (compact) viewports.
func TestGate2TUIMultiStateLatinLeakAudit(t *testing.T) {
	t.Parallel()

	viewports := [][2]int{{120, 36}, {80, 24}}
	var violations []string

	checkRU := func(screen, frame string, vp [2]int, dynamicAllowed map[string]bool) {
		plain := ansi.Strip(frame)
		if strings.Contains(plain, "[missing:") {
			violations = append(violations, fmt.Sprintf("[ru] %s contains [missing:]", screen))
		}
		if strings.Contains(plain, "{{") || strings.Contains(plain, "}}") {
			violations = append(violations, fmt.Sprintf("[ru] %s contains unresolved template marker", screen))
		}
		if leaks := scanRULatinLeaks(plain, dynamicAllowed); len(leaks) > 0 {
			violations = append(violations, fmt.Sprintf("[ru] %s (%dx%d) non-allowlisted Latin token(s): %v", screen, vp[0], vp[1], leaks))
		}
	}

	// Fixture A: Rich Career + Military + Sports + Debt + Sandbox pills
	engA, err := sim.NewPlayableModernEngine(30071, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 34, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 250_000, StartingEducation: 82,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("Fixture A engine: %v", err)
	}
	if actor := engA.State.Entities.Get(engA.State.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, engA.Components, modern.CompPerson); ok {
			pc.MilitaryServiceMonths = 240
			pc.Military = &modern.MilitaryCareerState{OfficerGrade: 4, PensionVested: true}
			pc.PublicationsCount = 3
			pc.HIndex = 2
			_ = kernel.SetComponent(actor, engA.Components, modern.CompPerson, pc)
		}
	}
	allowA := buildDynamicTUILatinAllowlist(engA)
	mA := NewModel(engA, Options{Lang: "ru", ForceColorUnicode: true, Width: 120, Height: 36})
	for _, vp := range viewports {
		_, _ = mA.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
		tag := fmt.Sprintf("%dx%d", vp[0], vp[1])
		mA.ActiveTab = TabCareer
		mA.MoneySubTab = 0
		checkRU("FixtureA.Career/"+tag, mA.View(), vp, allowA)
		mA.ActiveTab = TabCashflow
		mA.MoneySubTab = 4
		checkRU("FixtureA.Cashflow/"+tag, mA.View(), vp, allowA)
		mA.ShowDrawer = true
		mA.ActiveTab = TabDesk
		checkRU("FixtureA.Desk+Drawer/"+tag, mA.View(), vp, allowA)
		mA.ShowDrawer = false
	}

	// Fixture B: Deceased EndScreen + LifeReview + HallOfFame
	engB, err := sim.NewPlayableModernEngine(30072, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 76, CountryISO3: "USA", CityDefID: "modern:city:new_york",
		StartingCashUSD: 500_000,
	})
	if err != nil {
		t.Fatalf("Fixture B engine: %v", err)
	}
	if actor := engB.State.Entities.Get(engB.State.ActiveActorID); actor != nil {
		actor.Alive = false
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, engB.Components, modern.CompPerson); ok {
			pc.AgeYears = 78
			_ = kernel.SetComponent(actor, engB.Components, modern.CompPerson, pc)
		}
	}
	allowB := buildDynamicTUILatinAllowlist(engB)
	mB := NewModel(engB, Options{Lang: "ru", ForceColorUnicode: true, Width: 120, Height: 36})
	for _, vp := range viewports {
		_, _ = mB.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
		tag := fmt.Sprintf("%dx%d", vp[0], vp[1])
		checkRU("FixtureB.EndScreen/"+tag, mB.View(), vp, allowB)
	}

	if len(violations) > 0 {
		t.Fatalf("Gate 2 Multi-State TUI RU Latin Audit failed (%d violation(s)):\n- %s", len(violations), strings.Join(violations, "\n- "))
	}
}
