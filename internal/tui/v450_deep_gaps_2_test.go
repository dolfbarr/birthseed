package tui

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/config"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV450DeepGaps2TycoonSyndicatePlansCredsDrawerHUDAndDiff(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(450801, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         32,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     10_000_000_000, // $100M USD (in minor cents) for Family Office & Casino
		StartingEducation:   90,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.State.PendingInterrupts = nil

	ws := eng.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)

	// Add living spouse, adult child (eligible heir), and deceased grandparent (for Memorial Dossier & Drawer).
	spouse := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 86, "core:stat:education": 80},
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Jordan Cole"), "ru": kernel.StrParam("Джордан Коул")}),
	})
	_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Jordan Cole", FullNameRU: "Джордан Коул", AgeYears: 31,
		BirthTick: pc.BirthTick + 12, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
	})
	relSp := ws.Graph.Add(kernel.Relation{From: act.ID, To: spouse.ID, Kind: kernel.RelPartner, Strength: 90, Meta: map[string]float64{modern.MetaRomance: 88}, CreatedAt: 1})
	modern.SetRelationStage(relSp, modern.StageMarried, 1)

	heir := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 92, "core:stat:education": 78},
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Maya Cole"), "ru": kernel.StrParam("Майя Коул")}),
	})
	_ = kernel.SetComponent(heir, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Maya Cole", FullNameRU: "Майя Коул", AgeYears: 20,
		BirthTick: ws.Clock.Tick - 240, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
	})
	ws.Graph.Add(kernel.Relation{From: act.ID, To: heir.ID, Kind: kernel.RelChild, Strength: 92, CreatedAt: 1})

	deadKin := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: false,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Victor Cole"), "ru": kernel.StrParam("Виктор Коул")}),
	})
	_ = kernel.SetComponent(deadKin, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Victor Cole", FullNameRU: "Виктор Коул", AgeYears: 81,
		BirthTick: pc.BirthTick - 50*12, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		DeathCauseKey: modern.DeathCauseCardiovascular, DeathTick: ws.Clock.Tick,
	})
	ws.Graph.Add(kernel.Relation{From: act.ID, To: deadKin.ID, Kind: kernel.RelGrandparent, Strength: 80, CreatedAt: 1})

	// Start Hospitality Venue + Casino businesses to exercise views_v01b.go hospitality & casino branches.
	rawHosp, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "consumer", SeedCapital: 5_000_000, Archetype: modern.BizArchetypeHospitalityVenue})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawHosp})
	rawCas, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "consumer", SeedCapital: 50_000_000, Archetype: modern.BizArchetypeCasino, HireManager: true})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawCas})

	// Buy 1 active subscription/plan + 1 credential + 1 vehicle + 1 property + establish Family Office + found Syndicate!
	if sv := eng.QuerySubscriptions("en"); len(sv.Catalog) > 0 {
		for _, cat := range sv.Catalog {
			if !cat.EligibilityBlocked {
				rawSub, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: cat.DefID})
				_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawSub})
				break
			}
		}
	}
	rawDL, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawDL})
	rawCar, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_sedan"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawCar})
	if q := eng.EstimatePropertyQuoteForCity("en", 0, "", sim.PropClassResidential, sim.Tier1BR, sim.RateTypeFixed, 360, sim.PropUsePrimary, false, false); q != nil && len(q.Presets) > 0 {
		pr := q.Presets[len(q.Presets)-1]
		rawProp, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
			CityID: q.CityID, PurchasePrice: q.PurchasePriceLocal, DownPayment: pr.DownPaymentLocal,
			IsPrimary: true, UseMode: sim.PropUsePrimary, PropertyClass: sim.PropClassResidential,
			PropertyTier: sim.Tier1BR, RateType: sim.RateTypeFixed, TermMonths: 360, CashPurchase: pr.DownPct == 100,
		})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawProp})
	}
	rawFO, _ := sim.MarshalPayload(sim.EstablishFamilyOfficePayload{})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEstablishFamilyOffice, Payload: rawFO})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdFoundSyndicateCrew, Payload: []byte("{}")})

	// Advance 28 ticks so Chronicle Pager (>25 entries) and diverged timelines work cleanly.
	for i := 0; i < 28; i++ {
		_, _ = eng.Advance(1)
		eng.State.PendingInterrupts = nil
	}

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 132, Height: 38})
	m.CloseModal("launch_fork")
	tmpDir := t.TempDir()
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
	m.StepOneMonth()

	// 1. Plans modal with ACTIVE subscription (covers active section, cancel preview, click hitboxes!).
	m.OpenPlansModal()
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			_ = m.RenderPlansModal(vp[0], vp[1])
		}
	}
	m.Lang = "en"
	_ = m.RenderPlansModal(120, 36)
	v450ClickAllHits(t, m, "plans_active", func() { m.OpenPlansModal() })
	m.PlansCursor = 0
	_, _ = m.handlePlansModalKey("enter")
	m.CloseModal("preview")
	m.CloseModal("plans")

	// 2. Credentials modal with EARNED credential (covers Tab 0 Earned + detail card + hitboxes!).
	m.OpenCredentialsModal()
	for tab := 0; tab < 3; tab++ {
		m.CredTab = tab
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			_ = m.RenderCredentialsModal(120, 36)
		}
	}
	m.Lang = "en"
	m.CredTab = 0
	_ = m.RenderCredentialsModal(120, 36)
	v450ClickAllHits(t, m, "creds_earned", func() { m.OpenCredentialsModal(); m.CredTab = 0 })
	m.CloseModal("credentials")

	// 3. Family Office modal ESTABLISHED (covers established KVs + Deposit/Withdraw/MFO!).
	m.OpenFamilyOfficeModal()
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		_ = m.RenderFamilyOfficeModal(120, 36)
	}
	m.Lang = "en"
	for _, k := range []string{"d", "w", "l", "down", "up"} {
		_, _ = m.handleFamilyOfficeModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("family_office") {
			m.OpenFamilyOfficeModal()
		}
	}
	m.CloseModal("family_office")

	// 4. Crime modal with ACTIVE SYNDICATE (Tab 1 Syndicate active rackets/crew/bribes/buyout!).
	m.OpenCrimeModal()
	m.CrimeTab = 1
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			_ = m.RenderCrimeModal(vp[0], vp[1])
		}
	}
	m.Lang = "en"
	_ = m.RenderCrimeModal(120, 36)
	v450ClickAllHits(t, m, "crime_syndicate_active", func() { m.OpenCrimeModal(); m.CrimeTab = 1 })
	m.CloseModal("crime")

	// 5. Business Tab with Hospitality + Casino (views_v01b.go + drawer.go InspectBusiness).
	m.ActiveTab = TabBusiness
	m.BizFocusLaunch = false
	for i := 0; i < len(m.cachedBusinesses()); i++ {
		m.BizCursor = i
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			_ = m.RenderFrame()
			_ = m.RenderInspectDrawerDocked(38, 32)
		}
	}
	m.Lang = "en"
	_ = m.RenderFrame()
	v450ClickAllHits(t, m, "biz_hosp_casino", func() { m.ActiveTab = TabBusiness; m.BizFocusLaunch = false })

	// 6. Social Tab selecting DECEASED relative (Memorial Dossier in views_v01b.go + drawer.go InspectPerson!).
	m.ActiveTab = TabSocial
	m.SocialShowPeers = false
	visSoc := m.visibleSocialContacts(m.cachedSocial())
	for idx, c := range visSoc {
		if !c.Alive {
			m.SocialCursor = idx
			break
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		_ = m.RenderFrame()
		_ = m.RenderInspectDrawerDocked(38, 32)
	}
	m.Lang = "en"
	v450ClickAllHits(t, m, "social_memorial", func() { m.ActiveTab = TabSocial })

	// 7. Desk with Chronicle Pager + Active Opportunity + Minimized Modal + Book Mode + Note Prompt + Inspect Drawer!
	m.ActiveTab = TabDesk
	eng.State.Opportunities = append(eng.State.Opportunities, kernel.Opportunity{
		ID: "v450_opp_desk", Kind: "micro_venture", Category: "business",
		Title:    kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Seed Pitch"), "ru": kernel.StrParam("Стартап")}),
		Detail:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Invest now"), "ru": kernel.StrParam("Вложить")}),
		Resource: kernel.ReserveCurrency, Price: 10_000, ExpiresAt: eng.State.Clock.Tick + 6,
	})
	m.OpenCreditModal()
	m.MinimizeActiveModal()
	m.ActiveTab = TabDesk
	m.ShowDrawer = true
	m.Width, m.Height = 134, 38
	_ = m.RenderFrame()
	_ = m.RenderInspectDrawerDocked(38, 32)
	v450ClickAllHits(t, m, "desk_rich_dock", func() { m.ClearModals(); m.ActiveTab = TabDesk; m.ShowDrawer = true })
	m.ShowDrawer = false
	m.MinimizedModals = nil

	// 8. HUD width sweep + Playing + Autopilot + Nerd/ASCII + LastDelta positive/negative!
	m.LastDelta = TurnDelta{HasData: true, TicksStepped: 1, NetWorthDiff: 500_000, HealthDiff: 2, StressDiff: -3}
	for _, mode := range []IconMode{IconUnicode, IconNerd, IconASCII} {
		m.IconMode = mode
		m.Icons = IconsFor(mode)
		m.Theme = NewThemeWithOptions(ThemeOptions{ASCII: mode == IconASCII, ForceColorUnicode: mode != IconASCII})
		for _, playing := range []bool{false, true} {
			m.Playing = playing
			for _, w := range []int{80, 92, 102, 114, 128, 144} {
				hud := m.cachedHUD()
				hud.AutopilotEnabled = playing
				if playing {
					hud.AutopilotPausedReasonKey = "milestone"
				}
				_ = m.RenderHUD(hud, w)
			}
		}
	}
	m.LastDelta = TurnDelta{HasData: true, TicksStepped: 1, NetWorthDiff: -500_000, HealthDiff: -4, StressDiff: 5}
	_ = m.RenderHUD(m.cachedHUD(), 120)
	m.Playing = false
	m.IconMode = IconUnicode
	m.Icons = IconsFor(IconUnicode)
	m.Theme = NewThemeWithOptions(ThemeOptions{ForceColorUnicode: true})

	// 9. Timeline Diff (LatestHeads true & false) + Life Review modal.
	m.OpenTimelineDiff()
	m.DiffLatestHeads = false
	_ = m.RenderTimelineDiffModal(120, 36)
	m.DiffLatestHeads = true
	_ = m.RenderTimelineDiffModal(120, 36)
	m.CloseModal("timeline_diff")

	m.OpenLifeReview()
	_ = m.RenderLifeReviewModal(120, 36)
	m.CloseModal("life_review")

	// 10. EndScreen continueWithSelectedHeir!
	act.Alive = false
	m.openModal("end_screen")
	_ = m.RenderEndScreen(128, 38)
	m.continueWithSelectedHeir(m.client().QueryLifeSummary(m.Lang))
}

func TestV450DeepGaps2LaunchPresetsSettingsMortgageEducationAndBankruptcy(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450802)
	m.ConfigPath = filepath.Join(t.TempDir(), "config.toml")

	// 1. model_launch.go: studio modes, character presets (save, cycle, apply, delete), name roll, wildcard roll, challenge code!
	m.openModal("launch_fork")
	m.LaunchMode = sim.LaunchModeCustomBirth
	m.cycleLaunchStudioMode()
	m.cycleLaunchStudioMode()
	m.cycleLaunchStudioMode()
	matches := m.client().QueryLaunchSandboxCities(m.Lang, "", 20)
	m.rollLaunchCustomName(matches)
	m.applyLaunchWildcardRoll()
	m.Lang = "ru"
	m.applyLaunchWildcardRoll()
	m.Lang = "en"
	// Empty preset cycle/delete notices.
	m.LaunchPresets = nil
	m.CycleLaunchCharacterPreset()
	m.DeleteLaunchCharacterPreset()
	// Save 2 presets, cycle, delete.
	m.SaveLaunchCharacterPreset()
	m.LaunchGender = sim.GenderMan
	m.SaveLaunchCharacterPreset()
	m.CycleLaunchCharacterPreset()
	m.CycleLaunchCharacterPreset()
	m.DeleteLaunchCharacterPreset()
	// Valid + invalid challenge codes.
	_ = m.ApplyLaunchChallengeCode("INVALID-CODE")
	spec := sim.WeeklyChallengeForTime(time.Now().UTC(), m.stateSummary().PackSimHash)
	if code := sim.EncodeChallengeCode(spec); code != "" {
		_ = m.ApplyLaunchChallengeCode(code)
	}
	m.CloseModal("launch_fork")

	// 2. settings_modal.go: exercise ALL settingsDisplayValues switch branches in EN & RU!
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, ccy := range []string{"local", "usd", "eur", "gbp", "jpy", "cny", "rub"} {
			m.DisplayCurrency = ccy
			_ = m.settingsDisplayValues(m.buildConfigSnapshot())
		}
		for _, pb := range []string{"nominal", "real"} {
			m.DisplayPriceBasis = pb
			_ = m.settingsDisplayValues(m.buildConfigSnapshot())
		}
		for _, u := range []string{"metric", "imperial"} {
			m.MeasurementUnits = u
			_ = m.settingsDisplayValues(m.buildConfigSnapshot())
		}
		for _, cf := range []string{"standard", "minimal", "unfiltered"} {
			m.ContentFilter = cf
			_ = m.settingsDisplayValues(m.buildConfigSnapshot())
		}
		for _, st := range []string{"calm", "balanced", "intense"} {
			m.StorytellerPreset = st
			_ = m.settingsDisplayValues(m.buildConfigSnapshot())
		}
		for _, cm := range []ColorMode{ColorModeDefault, ColorModeHighContrast, ColorModeOkabeIto} {
			m.ColorMode = cm
			_ = m.settingsDisplayValues(m.buildConfigSnapshot())
		}
		for _, pol := range []ColorPolarity{PolarityAuto, PolarityDark, PolarityLight} {
			m.ColorPolarity = pol
			_ = m.settingsDisplayValues(m.buildConfigSnapshot())
		}
		for _, im := range []IconMode{IconUnicode, IconNerd, IconASCII} {
			m.IconMode = im
			_ = m.settingsDisplayValues(m.buildConfigSnapshot())
		}
		for _, aim := range []int{0, 1, 2, 3, 4} {
			m.AutoInvestMode = aim
			_ = m.settingsDisplayValues(m.buildConfigSnapshot())
		}
		for _, aib := range []string{config.AutoInvestBasisNetIncome, config.AutoInvestBasisCashSurplus} {
			m.AutoInvestBasis = aib
			_ = m.settingsDisplayValues(m.buildConfigSnapshot())
		}
		for _, lm := range []string{"standard", "verbose", "off"} {
			m.LogFileMode = lm
			_ = m.settingsDisplayValues(m.buildConfigSnapshot())
		}
		for _, pp := range []string{"current", "historical"} {
			m.PronounPolicy = pp
			_ = m.settingsDisplayValues(m.buildConfigSnapshot())
		}
		for _, mv := range []string{"third_person", "first_person", "second_person"} {
			m.MemoirVoice = mv
			_ = m.settingsDisplayValues(m.buildConfigSnapshot())
		}
		for _, ap := range []string{"cautious", "balanced", "ambitious", "underworld", "personality_driven"} {
			m.AutopilotPreset = ap
			_ = m.settingsDisplayValues(m.buildConfigSnapshot())
		}
	}
	m.Lang = "en"
	m.ColorMode = ColorModeDefault
	m.IconMode = IconUnicode

	// 3. mortgage_modal.go: render & click hitboxes across ALL 6 property classes + foreign city + joint spouse + distressed!
	m.OpenMortgageModal()
	m.MortJointSpouse = true
	m.MortDistressed = true
	m.MortNotice = "Check down payment"
	for _, cls := range sim.AllPropertyClasses() {
		m.MortPropClass = cls
		m.cycleMortTier(1)
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			_ = m.RenderMortgageModal(120, 36)
			_ = m.RenderMortgageModal(84, 24)
		}
	}
	// Cycle to foreign city for foreign buyer / stamp duty / Golden Visa RE banner.
	m.Lang = "en"
	m.cycleMortCity(1)
	_ = m.RenderMortgageModal(120, 36)
	v450ClickAllHits(t, m, "mortgage_foreign", func() { m.OpenMortgageModal(); m.cycleMortCity(1) })
	m.CloseModal("mortgage")

	// 4. education_modal.go: study abroad + resolveActiveEduPayMode + stepEduTierCursor + eduSelectedMinorID.
	m.OpenEducationModal()
	m.cycleEduDestination(1)
	for step := 0; step < 4; step++ {
		m.EduStep = step
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			_ = m.RenderEducationModal(120, 36)
			_ = m.RenderEducationModal(84, 24)
		}
	}
	m.Lang = "en"
	modes := []eduPayModeOption{
		{ChoiceID: "cash", Label: "Cash"},
		{ChoiceID: "loan", UseLoan: true, Label: "Loan"},
		{ChoiceID: "parents_full", Label: "Parent"},
	}
	_, _ = resolveActiveEduPayMode(modes, "parents_full", false)
	_, _ = resolveActiveEduPayMode(modes, "", true)
	_, _ = resolveActiveEduPayMode(modes, "missing", false)
	m.CloseModal("education")

	// 5. credit_modal.go: bankruptcy state + CreditNotice + SBLOC margin call + high LTV!
	ws := eng.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	pc.BankruptUntilTick = ws.Clock.Tick + 24
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	m.OpenCreditModal()
	m.CreditNotice = "Bankruptcy active"
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		if out := ansi.Strip(m.RenderCreditModal(120, 36)); len(out) == 0 {
			t.Fatalf("empty RenderCreditModal bankrupt %s", lang)
		}
		_ = m.RenderCreditModal(84, 24)
	}
	_, _ = m.handleCreditModalKey("d")
	_, _ = m.handleCreditModalKey("b")
	m.CloseModal("preview")
	m.CloseModal("credit")
}
