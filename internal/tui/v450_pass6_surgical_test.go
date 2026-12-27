package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"

	tea "github.com/charmbracelet/bubbletea"
)

func v450EditActivePerson(m *Model, fn func(act *kernel.Entity, pc *modern.PersonComponent)) {
	ws := m.Engine.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, m.Engine.Components, modern.CompPerson)
	fn(act, &pc)
	_ = kernel.SetComponent(act, m.Engine.Components, modern.CompPerson, pc)
	m.viewCache = nil
}

// TestV450Pass6HUDAndStatusModal exercises every HUD pill branch, clickable HUD pill callbacks,
// and every Status Inspector pillar / remediation / summary card hit path.
func TestV450Pass6HUDAndStatusModal(t *testing.T) {
	m, _ := v450NewRichModel(t, 45061)
	m.Width = 180
	m.Height = 40

	hudBase := sim.HUDView{
		FullName:                 "Alex Mercer",
		LifeStage:                "adult",
		LifeStageText:            "Adult",
		Date:                     "2030-05",
		Tick:                     120,
		AgeYears:                 30,
		CityName:                 "New York",
		CountryISO3:              "USA",
		Health:                   62,
		Stress:                   72,
		Education:                65,
		Reputation:               50,
		BandwidthUsed:            88,
		BandwidthCap:             100,
		Alive:                    true,
		CashLocal:                50_000_00,
		CashSymbol:               "$",
		AutopilotEnabled:         true,
		AutopilotPausedReasonKey: "milestone",
		IronmanMode:              true,
		PendingInterrupts:        1,
		ChronicBurnout:           true,
		EmergencyHousing:         true,
		WelfareActive:            true,
		Bankrupt:                 true,
		LegalStatus:              sim.LegalStatusIndicted,
		CivicCampaignActive:      true,
		OwnSecretsCount:          2,
		LeverageCount:            1,
		ExposureRiskBand:         "imminent",
		ActiveDisasterKind:       "earthquake",
		ActiveDisasterMonthsLeft: 4,
		ClimateTPSMonthsLeft:     12,
		BirthRegistered:          false,
		StatelessCohortID:        "cohort_a",
		ActiveWarKind:            "regional_war",
	}

	makeInterrupt := func() kernel.PendingInterrupt {
		return kernel.PendingInterrupt{
			ID:      "v450_intr",
			Title:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Test Interrupt"), "ru": kernel.StrParam("Тест")}),
			Body:    kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Choose"), "ru": kernel.StrParam("Выбор")}),
			Choices: []kernel.InterruptChoice{{ID: "a", Label: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("A"), "ru": kernel.StrParam("А")})}},
		}
	}

	m.Engine.State.PendingInterrupts = []kernel.PendingInterrupt{makeInterrupt()}
	m.clearHits()
	out := m.RenderHUD(hudBase, 240)
	if !strings.Contains(out, "2030-05") {
		t.Fatalf("expected date 2030-05 in HUD")
	}
	v450ClickAllHits(t, m, "hud_all_pills_interrupt", func() {
		m.Engine.State.PendingInterrupts = []kernel.PendingInterrupt{makeInterrupt()}
		m.clearHits()
		_ = m.RenderHUD(hudBase, 240)
	})

	// Autopilot paused WITHOUT pending interrupts -> ResumeAutopilotFromPause callback.
	m.Engine.State.PendingInterrupts = nil
	m.clearHits()
	_ = m.RenderHUD(hudBase, 240)
	v450ClickAllHits(t, m, "hud_autopilot_resume", func() {
		m.clearHits()
		_ = m.RenderHUD(hudBase, 240)
	})

	// Autopilot ambitious + balanced presets + heat exposure band.
	for _, preset := range []string{string(sim.AutopilotPresetAmbitious), string(sim.AutopilotPresetBalanced)} {
		h2 := hudBase
		h2.AutopilotPausedReasonKey = ""
		h2.AutopilotPreset = preset
		h2.ExposureRiskBand = "heat"
		m.clearHits()
		rendered := m.RenderHUD(h2, 220)
		if rendered == "" {
			t.Fatalf("empty HUD render for preset %s", preset)
		}
	}

	// Conscription pill click callback on HUD.
	v450EditActivePerson(m, func(_ *kernel.Entity, pc *modern.PersonComponent) {
		pc.Conscription.Status = modern.ConscriptionStatusActive
		pc.Conscription.MonthsLeft = 10
	})
	m.clearHits()
	_ = m.RenderHUD(hudBase, 240)
	v450ClickAllHits(t, m, "hud_conscription", func() {
		m.clearHits()
		_ = m.RenderHUD(hudBase, 240)
	})
	v450EditActivePerson(m, func(_ *kernel.Entity, pc *modern.PersonComponent) {
		pc.Conscription.Status = ""
		pc.Conscription.MonthsLeft = 0
	})

	// 2. Status Inspector direct pillar & remediation rendering + key handling.
	vs := sim.VitalStatusBreakdownView{
		HealthBase:             55,
		HealthEffective:        50,
		HealthNetMonthly:       -0.8,
		AgeYears:               32,
		EffectiveBioAge:        34.5,
		PhysiqueWearMult:       1.15,
		HasHomeMedicalMonitor:  true,
		HealthRegimeText:       "Private PPO",
		StressBase:             70,
		StressEffective:        82,
		StressEquilibrium:      76,
		PassiveAttenPct:        15,
		StressGainMult:         1.1,
		StressRecoverMult:      0.9,
		CrisisAdaptation:       0.25,
		CopingTraitsText:       []string{"Stoic", "Runner"},
		BandwidthUsed:          115,
		BandwidthCap:           100,
		BandwidthHeadroom:      -15,
		StrainLevel:            4,
		ChronicBurnout:         true,
		ErgonomicReliefApplied: true,
		OverloadStressMonthly:  3.5,
		EfficiencyMult:         0.65,
		Employed:               true,
		CareerRoleText:         "Senior Engineer",
		NextCareerText:         "Staff Engineer",
		CareerPerformance:      72,
		CareerTenureMonths:     18,
		PromotionOdds:          0.45,
		PromotionEligible:      true,
		PromotionStatusText:    "Ready",
		SocialIsolationMonths:  8,
		IsolationWarningText:   "Risk of depressive spiral",
		MentalHealthHints:      []string{"Take a sabbatical", "Call family"},
		ResilienceScore:        64,
		CopingSummaryText:      "Adaptive",
		HealthDrivers: []sim.VitalDriverView{
			{DriverKey: "hp_wear_mult", Label: "Physique Wear", Delta: 1.15, Unit: "mult", Severity: "negative"},
			{DriverKey: "hp_other_mult", Label: "Bonus Mult", Delta: 0.10, Unit: "mult", Severity: "positive"},
		},
		StressDrivers: []sim.VitalDriverView{
			{DriverKey: "overwork", Label: "Overwork", Delta: 12.0, Unit: "stress_eq", Severity: "negative"},
		},
		FloorDrivers: []sim.VitalDriverView{
			{DriverKey: "chronic_pain", Label: "Chronic Pain", Delta: 8.0, Unit: "stress_eq", Severity: "negative"},
		},
		BWDrivers: []sim.VitalDriverView{
			{DriverKey: "job_bw", Label: "Full-time Job", Delta: 55, Unit: "bw", Severity: "neutral"},
		},
		StressBreakTiers: []sim.VitalStressBreakTier{
			{Tier: 1, Threshold: 55, Title: "Mild Break", CooldownMonths: 3},
			{Tier: 2, Threshold: 78, Title: "Moderate Break", ActiveOrNear: true},
			{Tier: 3, Threshold: 95, Title: "Severe Break", ActiveOrNear: true},
		},
		ActiveTraumas: []sim.VitalTraumaRow{
			{Label: "Layoff Shock", RemainingLoad: 14.5, RemainingMonths: 6, BWPenalty: 5},
		},
		ActiveAfterglows: []sim.VitalAfterglowRow{
			{Label: "Promotion Joy", Delta: -6.0, RemainingMonths: 4},
		},
		Conditions: []sim.VitalConditionRow{
			{Label: "Hypertension", Detail: "Managed with meds", Managed: true},
			{Label: "Insomnia", Detail: "Unmanaged sleep deficit", Managed: false},
		},
		RecentShocks: []sim.VitalShockRow{
			{Date: "2030-04", Text: "Burnout warning triggered"},
		},
		ReliefHabituation: []sim.VitalHabituationRow{
			{Label: "Therapy", EffectPct: 85, Load: 1.2},
		},
		Remediations: []sim.VitalRemediationAction{
			{ActionID: "rem_ok", Label: "Rest Month", Subtitle: "Reduce strain", CommandType: sim.CmdSetFocus, PayloadJSON: `{"focus":"recover"}`, Available: true},
			{ActionID: "rem_locked", Label: "Private Clinic", Subtitle: "High cost", Available: false, Reason: "Low cash"},
			{ActionID: "rem_locked_noreason", Label: "Retreat", Available: false, Reason: ""},
		},
	}

	m.Lang = "en"
	var pHits []PaneHit
	allLines := m.renderAllPillarsOverview(80, &pHits, vs, hudBase)
	if len(allLines) == 0 || len(pHits) == 0 {
		t.Fatalf("expected all-pillars overview lines and remediation hits")
	}
	for _, h := range pHits {
		if h.Target != nil {
			_ = h.Target(m)
		}
	}
	if !strings.Contains(strings.Join(m.renderStressPillar(80, vs), "\n"), "Layoff Shock") {
		t.Fatalf("expected trauma in stress pillar")
	}
	if !strings.Contains(strings.Join(m.renderBandwidthPillar(80, vs), "\n"), "OVERLOAD") {
		t.Fatalf("expected overload warning in bandwidth pillar")
	}
	var effHits []PaneHit
	effLines := m.renderEfficiencyPillar(80, &effHits, vs)
	if !strings.Contains(strings.Join(effLines, "\n"), "Insomnia") {
		t.Fatalf("expected condition in efficiency pillar")
	}

	// RenderStatusModal in narrow (<92w, height>=26) with elevated stress / mid HP / burnout
	// so summary cards hit 2x2 layout, 3 rows, and click callbacks.
	v450EditActivePerson(m, func(act *kernel.Entity, pc *modern.PersonComponent) {
		act.BaseStats["core:stat:health"] = 52
		act.BaseStats["core:stat:stress"] = 80
		pc.ChronicBurnout = true
	})
	m.OpenStatusModal(0)
	m.clearHits()
	_ = m.RenderStatusModal(82, 30)
	v450ClickAllHits(t, m, "status_modal_narrow_cards", func() {
		m.OpenStatusModal(0)
		m.clearHits()
		_ = m.RenderStatusModal(82, 30)
	})

	// Key handlers: a..f, up, down, unknown, ctrl+c.
	m.OpenStatusModal(0)
	m.StatusModalCursor = 1
	_, _ = m.handleStatusModalKey("up")
	_, _ = m.handleStatusModalKey("down")
	_, _ = m.handleStatusModalKey("a")
	_, _ = m.handleStatusModalKey("z")
	_, cmdQuit := m.handleStatusModalKey("ctrl+c")
	if cmdQuit == nil || !m.Quitting {
		t.Fatalf("expected ctrl+c in status modal to set Quitting")
	}
	m.Quitting = false
	m.closeModal("status_inspector")
}

// TestV450Pass6LaunchForkAndSandbox covers uncovered branches in model_launch.go.
func TestV450Pass6LaunchForkAndSandbox(t *testing.T) {
	m, _ := v450NewRichModel(t, 45062)
	m.ConfigPath = filepath.Join(t.TempDir(), "config.json")
	m.openModal("launch_fork")
	m.LaunchMode = sim.LaunchModeRandomBirth

	_, _ = m.handleLaunchForkKey("up") // cycleLaunchBirthRegion(-1)
	if m.LaunchBirthRegion == "" {
		t.Fatalf("expected LaunchBirthRegion set after cycling -1")
	}
	_, _ = m.handleLaunchForkKey("f2")
	if !m.ensureStack().Has("settings") {
		t.Fatalf("expected settings modal from launch f2")
	}
	m.closeModal("settings")

	_, _ = m.handleLaunchForkKey("h")
	if !m.ensureStack().Has("hall_of_fame") {
		t.Fatalf("expected hall_of_fame modal from launch h")
	}
	m.closeModal("hall_of_fame")

	_, _ = m.handleLaunchForkKey("c")
	_, _ = m.handleLaunchForkKey("b")
	if m.TimelineStore != nil && m.ensureStack().Has("timeline_manager") {
		m.closeModal("timeline_manager")
	}
	_, _ = m.handleLaunchForkKey("q")
	if !m.QuitConfirmPending {
		t.Fatalf("expected QuitConfirmPending on first q")
	}
	_, _ = m.handleLaunchForkKey("l")

	// Weekly challenge launch ('x')
	m.openModal("launch_fork")
	_ = m.launchWeeklyChallenge()

	// handleLaunchSandboxKey branches.
	m.openModal("launch_fork")
	m.LaunchMode = sim.LaunchModeCustomBirth
	m.LaunchSearchQuery = "New"
	_, _ = m.handleLaunchSandboxKey(tea.KeyMsg{Type: tea.KeySpace})
	if !strings.HasSuffix(m.LaunchSearchQuery, " ") {
		t.Fatalf("expected trailing space after KeySpace")
	}
	_, _ = m.handleLaunchSandboxKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	_, _ = m.handleLaunchSandboxKey(tea.KeyMsg{Type: tea.KeyCtrlR})
	_, _ = m.handleLaunchSandboxKey(tea.KeyMsg{Type: tea.KeyCtrlV})
	if m.LaunchBankingTier == "" {
		t.Fatalf("expected LaunchBankingTier to cycle on Ctrl+V")
	}
	_, _ = m.handleLaunchSandboxKey(tea.KeyMsg{Type: tea.KeyCtrlJ})
	if m.LaunchDisability == "" {
		t.Fatalf("expected LaunchDisability to cycle on Ctrl+J")
	}
	_, _ = m.handleLaunchSandboxKey(tea.KeyMsg{Type: tea.KeyF2})
	m.closeModal("settings")
	_, _ = m.handleLaunchSandboxKey(tea.KeyMsg{Type: tea.KeyHome})
	_, quitCmd := m.handleLaunchSandboxKey(tea.KeyMsg{Type: tea.KeyCtrlC})
	if quitCmd == nil || !m.Quitting {
		t.Fatalf("expected KeyCtrlC in sandbox to quit")
	}
	m.Quitting = false

	// Challenge input keys: Esc, empty enter, default key, CtrlC.
	m.LaunchChallengeInputActive = true
	m.LaunchChallengeCode = ""
	_, _ = m.handleLaunchChallengeInputKey(tea.KeyMsg{Type: tea.KeyEnter})
	_, _ = m.handleLaunchChallengeInputKey(tea.KeyMsg{Type: tea.KeyHome})
	_, _ = m.handleLaunchChallengeInputKey(tea.KeyMsg{Type: tea.KeyEsc})
	if m.LaunchChallengeInputActive {
		t.Fatalf("expected Esc to exit challenge input")
	}
	m.LaunchChallengeInputActive = true
	_, _ = m.handleLaunchChallengeInputKey(tea.KeyMsg{Type: tea.KeyCtrlC})
	m.Quitting = false
	m.LaunchChallengeInputActive = false

	// Presets: RU name, empty default name, apply foreign city fallback, delete last & missing.
	m.Lang = "ru"
	m.LaunchCustomGivenEN = ""
	m.LaunchCustomGivenRU = "Алексей"
	m.SaveLaunchCharacterPreset()
	m.LaunchCustomGivenRU = ""
	m.SaveLaunchCharacterPreset()
	m.Lang = "en"
	if len(m.LaunchPresets) < 2 {
		t.Fatalf("expected >= 2 presets saved")
	}
	m.LaunchSearchQuery = "ZZZZ_NONE"
	p := m.LaunchPresets[0]
	p.CountryISO3 = "JPN"
	p.CityDefID = "modern:city:tokyo"
	m.applyLaunchCharacterPreset(p)
	m.LaunchPresetIdx = len(m.LaunchPresets) - 1
	m.DeleteLaunchCharacterPreset()
	m.LaunchPresetIdx = 999
	if m.DeleteLaunchCharacterPreset() {
		t.Fatalf("expected false when deleting out-of-range preset")
	}

	// Launch character from fork with BankingTier & Disability overrides active.
	m.openModal("launch_fork")
	m.LaunchMode = sim.LaunchModeCustomBirth
	m.LaunchSearchQuery = "New York"
	m.LaunchCityCursor = 0
	m.LaunchBankingTier = sim.BankingTierFormalBank
	m.LaunchDisability = "dyslexia"
	_ = m.launchCharacterFromFork()

	if s := nextEntropySeed(12345); s == 0 || s == 12345 {
		t.Fatalf("unexpected entropy seed %d", s)
	}
	m.LaunchStudioMode = ""
	m.LaunchInnateIntellect = 20
	m.LaunchInnatePhysique = 20
	m.LaunchInnateCharisma = 20
	m.LaunchInnateWillpower = 20
	m.LaunchInnateLuck = 20
	m.cycleLaunchStudioMode() // "" -> "custom" -> clamps sum <= 55
	total := m.LaunchInnateIntellect + m.LaunchInnatePhysique + m.LaunchInnateCharisma + m.LaunchInnateWillpower + m.LaunchInnateLuck
	if total > 55 {
		t.Fatalf("expected studio innate sum <= 55 after clamp, got %d", total)
	}
}

// TestV450Pass6MemoirAndActionsHub covers uncovered paths in memoir.go and actions_hub.go.
func TestV450Pass6MemoirAndActionsHub(t *testing.T) {
	m, _ := v450NewRichModel(t, 45063)
	m.Width = 120
	m.Height = 32

	t.Setenv("XDG_DATA_HOME", "")
	m.BookSaveDir = ""
	if dir := m.resolveBiographySaveDir(); dir == "" {
		t.Fatalf("expected non-empty biography save dir")
	}

	_ = m.chroniclePageSeqs("", -5, 0)
	nilM := &Model{}
	if seqs := nilM.chroniclePageSeqs("", 0, 10); seqs != nil {
		t.Fatalf("expected nil seqs on nil client")
	}
	if nilM.ToggleStarSelectedChronicle() {
		t.Fatalf("expected false toggling star on nil client")
	}
	if err := nilM.SubmitNotePrompt(); err != nil {
		t.Fatalf("expected nil on empty note prompt")
	}

	m.OpenNotePrompt()
	_, _ = m.handleNotePromptKeyMsg(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Hello note")})
	_, _ = m.handleNotePromptKeyMsg(tea.KeyMsg{Type: tea.KeyHome})
	_, _ = m.handleNotePromptKeyMsg(tea.KeyMsg{Type: tea.KeyCtrlC})
	if !m.Quitting {
		t.Fatalf("expected Quitting on ctrl+c in note prompt")
	}
	m.Quitting = false

	m.OpenMemoirReader()
	m.MemoirScope = "dynasty_saga"
	_, _ = m.handleMemoirReaderKey("g")
	if m.MemoirScope != "current_life" {
		t.Fatalf("expected scope toggle to current_life, got %s", m.MemoirScope)
	}
	_, _ = m.handleMemoirReaderKey("g")
	m.MemoirExportFormat = "html"
	_, _ = m.handleMemoirReaderKey("f")
	if m.MemoirExportFormat != "json" {
		t.Fatalf("expected format html->json, got %s", m.MemoirExportFormat)
	}
	_, _ = m.handleMemoirReaderKey("f")
	if m.MemoirExportFormat != "md" {
		t.Fatalf("expected format json->md, got %s", m.MemoirExportFormat)
	}
	m.MemoirVoice = "second_person"
	m.BookChapterIdx = 100
	m.clearHits()
	out := m.RenderMemoirReaderModal(120, 32)
	if out == "" {
		t.Fatalf("empty memoir modal render")
	}
	m.BookChapterIdx = 0
	_, _ = m.handleMemoirReaderKey("left")
	v450ClickAllHits(t, m, "memoir_reader_hits", func() {
		m.OpenMemoirReader()
		m.clearHits()
		_ = m.RenderMemoirReaderModal(120, 32)
	})
	m.closeModal("memoir")

	if sc, ok := FuzzyMatchScore("", "anything"); !ok || sc != 100 {
		t.Fatalf("expected empty query fuzzy score 100, got %d %v", sc, ok)
	}
	if _, ok := FuzzyMatchScore("abc", ""); ok {
		t.Fatalf("expected empty target fuzzy match false")
	}
	_ = nilM.buildActionHubContext()
	nilM.OpenActionsHubCategory("life")

	m.OpenActionsHub()
	m.HubSearchMode = true
	_, _ = m.handleActionsHubKey(tea.KeyMsg{Type: tea.KeySpace})
	_, _ = m.handleActionsHubKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("zzzzz_no_match_v450")})
	m.clearHits()
	if m.RenderActionsHubModal(84, 24) == "" {
		t.Fatalf("empty compact hub render")
	}
	m.clearHits()
	if m.RenderActionsHubModal(130, 32) == "" {
		t.Fatalf("empty wide hub render")
	}
	m.HubQuery = ""
	m.HubSearchMode = false
	m.HubActionCursor = 25
	m.HubScroll = 0
	m.clearHits()
	_ = m.RenderActionsHubModal(84, 24)
	v450ClickAllHits(t, m, "hub_compact_grid", func() {
		m.OpenActionsHub()
		m.HubActionCursor = 2
		m.clearHits()
		_ = m.RenderActionsHubModal(84, 24)
	})
	m.OpenActionsHub()
	m.HubActionCursor = 25
	m.HubScroll = 0
	_ = m.RenderActionsHubModal(130, 32)
	m.OpenActionsHub()
	_, _ = m.handleActionsHubKey(tea.KeyMsg{Type: tea.KeyF2})
	if !m.ensureStack().Has("settings") {
		t.Fatalf("expected settings modal after F2 in actions hub")
	}
	m.closeModal("settings")
	m.OpenActionsHub()
	_, _ = m.handleActionsHubKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	if m.ensureStack().Has("actions_hub") {
		t.Fatalf("expected Ctrl+P to close actions hub")
	}
	m.OpenActionsHub()
	_, _ = m.handleActionsHubKey(tea.KeyMsg{Type: tea.KeyCtrlC})
	if !m.Quitting {
		t.Fatalf("expected Ctrl+C in actions hub to set Quitting")
	}
	m.Quitting = false
	m.closeModal("actions_hub")
}

// TestV450Pass6CrimeMobilityCredit covers crime_modal.go, mobility_modal.go, and credit_modal.go gaps.
func TestV450Pass6CrimeMobilityCredit(t *testing.T) {
	m, _ := v450NewRichModel(t, 45064)
	m.Width = 120
	m.Height = 32

	// 1. crime_modal.go: launder mode toggle, already-retained defense tier,
	// convictions (including expunged & >3 for scroll window), syndicate crew (>3 + dismiss),
	// civil active cases + clicking all hits on tabs 0, 1, 2.
	v450EditActivePerson(m, func(act *kernel.Entity, pc *modern.PersonComponent) {
		pc.LegalStatus = modern.LegalStatusIndicted
		pc.LegalDefenseTier = 1
		pc.DirtyProceedsUSD = 50_000_00
		pc.CriminalRecord = []modern.ConvictionRecord{
			{ID: "conv1", OffenseID: "fraud", Class: "felony_white_collar", CountryISO3: "USA", Expunged: true},
			{ID: "conv2", OffenseID: "theft", Class: "misdemeanor", CountryISO3: "USA"},
			{ID: "conv3", OffenseID: "assault", Class: "felony_violent", CountryISO3: "USA"},
			{ID: "conv4", OffenseID: "smuggling", Class: "felony_organized", CountryISO3: "USA"},
		}
		pc.ActiveCivilCases = []modern.CivilLawsuit{
			{CaseID: "civ1", Kind: "defamation", Role: "plaintiff", CountryISO3: "USA", ClaimUSD: 50_000_00, SettlementUSD: 15_000_00, ResolveTick: m.Engine.State.Clock.Tick + 4, WinOdds: 0.6},
		}
		_ = kernel.SetComponent(act, m.Engine.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
			Rank:      sim.SyndRankCapo,
			Archetype: "cartel",
			Crew: []modern.CrewMemberRecord{
				{ID: "c1", NameEN: "Vito", NameRU: "Вито", Role: "enforcer", Loyalty: 80, Competence: 1.0},
				{ID: "c2", NameEN: "Luca", NameRU: "Лука", Role: "accountant", Loyalty: 75, Competence: 1.0},
				{ID: "c3", NameEN: "Marco", NameRU: "Марко", Role: "hacker", Loyalty: 70, Competence: 1.0},
				{ID: "c4", NameEN: "Sasha", NameRU: "Саша", Role: "smuggler", Loyalty: 65, Competence: 1.0},
			},
			Bribes: []modern.BribeHook{
				{Role: sim.BribePoliceChief, CountryISO3: "USA", Currency: "USD", MonthlyRetainer: 500_000},
			},
		})
	})

	m.OpenCrimeModal()
	m.CrimeTab = 0
	m.CrimeNotice = "Custom crime notice"
	m.CrimeLaunderMode = sim.LaunderModeOffshore
	_, _ = m.handleCrimeModalKey("m")
	if m.CrimeLaunderMode != sim.LaunderModeBusinessFront {
		t.Fatalf("expected launder mode BusinessFront, got %s", m.CrimeLaunderMode)
	}
	_, _ = m.handleCrimeModalKey("1")
	if !strings.Contains(m.CrimeNotice, "1") {
		t.Fatalf("expected already-retained notice, got %q", m.CrimeNotice)
	}
	m.CrimeConvCursor = 3
	m.clearHits()
	_ = m.RenderCrimeModal(120, 32)
	v450ClickAllHits(t, m, "crime_tab0_hits", func() {
		m.OpenCrimeModal()
		m.CrimeTab = 0
		m.CrimeConvCursor = 3
		m.clearHits()
		_ = m.RenderCrimeModal(120, 32)
	})

	// Tab 1: Syndicate (v, d dismiss crew, click racket hits).
	m.OpenCrimeModal()
	m.CrimeTab = 1
	m.CrimeNotice = "Syndicate notice"
	_, _ = m.handleCrimeModalKey("v")
	_, _ = m.handleCrimeModalKey("d")
	m.popModal("preview")
	m.OpenCrimeModal()
	m.CrimeTab = 1
	m.clearHits()
	_ = m.RenderCrimeModal(120, 32)
	v450ClickAllHits(t, m, "crime_tab1_hits", func() {
		m.OpenCrimeModal()
		m.CrimeTab = 1
		m.clearHits()
		_ = m.RenderCrimeModal(120, 32)
	})

	// Tab 2: Civil Legal (v, active case & file option clicks).
	m.OpenCrimeModal()
	m.CrimeTab = 2
	m.CrimeNotice = "Civil notice"
	_, _ = m.handleCrimeModalKey("v")
	m.clearHits()
	if m.RenderCrimeModal(120, 32) == "" {
		t.Fatalf("empty civil legal tab render")
	}
	v450ClickAllHits(t, m, "crime_tab2_hits", func() {
		m.OpenCrimeModal()
		m.CrimeTab = 2
		m.clearHits()
		_ = m.RenderCrimeModal(120, 32)
	})
	m.closeModal("crime")

	// 2. mobility_modal.go: nil client guards, active language course ("Stop Course" row + [Studying] badge),
	// clicking hits in section 0 and section 1.
	nilM := &Model{}
	if nilM.mobilityAvailableISOs() != nil {
		t.Fatalf("expected nil mobilityAvailableISOs on nil client")
	}
	nilM.cycleMobilityTargetCountry(1)
	if nilM.mobilityRowCount() != 0 {
		t.Fatalf("expected 0 row count on nil client")
	}
	_, _ = nilM.handleMobilityModalKey("esc")
	_, _ = nilM.handleMobilityModalKey("down")

	v450EditActivePerson(m, func(_ *kernel.Entity, pc *modern.PersonComponent) {
		pc.ActiveLanguageCourse = "es"
		pc.LegalStatus = modern.LegalStatusClean
	})
	m.MobilityTargetISO = ""
	m.OpenMobilityModal("")
	m.MobilityNotice = "Visa review pending"
	m.MobilitySection = 0
	m.clearHits()
	_ = m.RenderMobilityModal(120, 32)
	v450ClickAllHits(t, m, "mobility_sec0_hits", func() {
		m.OpenMobilityModal(m.MobilityTargetISO)
		m.MobilitySection = 0
		m.clearHits()
		_ = m.RenderMobilityModal(120, 32)
	})

	m.OpenMobilityModal(m.MobilityTargetISO)
	m.MobilitySection = 1
	m.MobilityCursor = 0
	m.clearHits()
	mobSec1 := m.RenderMobilityModal(120, 32)
	if !strings.Contains(mobSec1, "Stop Course") && !strings.Contains(mobSec1, "Остановить курс") {
		t.Fatalf("expected Stop Course row in mobility section 1")
	}
	v450ClickAllHits(t, m, "mobility_sec1_hits", func() {
		m.OpenMobilityModal(m.MobilityTargetISO)
		m.MobilitySection = 1
		m.clearHits()
		_ = m.RenderMobilityModal(120, 32)
	})
	m.closeModal("mobility")

	// 3. credit_modal.go: nil client, multiple loans (credit line + SBLOC + mortgage),
	// up/down, v (fixed/var), l (180->240->360), r (refi), y (repay credit line), compact maxVisible=2,
	// loan row click hits, SBLOC margin call count.
	_, _ = nilM.handleCreditModalKey("esc")

	ws := m.Engine.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](act, m.Engine.Components, modern.CompPerson)
	addLoan := func(lc modern.LoanComponent) {
		le := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
		_ = kernel.SetComponent(le, m.Engine.Components, modern.CompLoan, lc)
		ws.Graph.Add(kernel.Relation{From: act.ID, To: le.ID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})
	}
	addLoan(modern.LoanComponent{
		LoanKind: modern.LoanKindMortgage, RateType: sim.RateTypeFixed,
		CountryID: pc0.ResidenceCountryID, Currency: "USD",
		OriginalPrincipal: 180_000_00, RemainingPrincipal: 150_000_00,
		AnnualRate: 0.06, TermMonths: 240, RemainingMonths: 220,
	})
	addLoan(modern.LoanComponent{
		LoanKind: modern.LoanKindCreditLine, RateType: sim.RateTypeVariable,
		CountryID: pc0.ResidenceCountryID, Currency: "USD",
		OriginalPrincipal: 25_000_00, RemainingPrincipal: 5_000, CreditLimit: 50_000_00,
		AnnualRate: 0.18, TermMonths: 12, RemainingMonths: 12,
	})
	addLoan(modern.LoanComponent{
		LoanKind: modern.LoanKindSBLOC, RateType: sim.RateTypeVariable,
		CountryID: pc0.ResidenceCountryID, Currency: "USD",
		OriginalPrincipal: 100_000_00, RemainingPrincipal: 90_000_00, CreditLimit: 100_000_00,
		AnnualRate: 0.07, TermMonths: 12, RemainingMonths: 12, MarginCallCount: 2,
	})
	m.viewCache = nil

	m.OpenCreditModal()
	m.CreditRefiRateType = sim.RateTypeVariable
	_, _ = m.handleCreditModalKey("v")
	if m.CreditRefiRateType != sim.RateTypeFixed {
		t.Fatalf("expected Fixed after v toggle")
	}
	m.CreditRefiTermMonths = 180
	_, _ = m.handleCreditModalKey("l")
	if m.CreditRefiTermMonths != 240 {
		t.Fatalf("expected 240 after l from 180")
	}
	_, _ = m.handleCreditModalKey("down")
	_, _ = m.handleCreditModalKey("up")
	_, _ = m.handleCreditModalKey("y")
	m.popModal("preview")
	m.OpenCreditModal()
	m.CreditRefiRateType = ""
	m.CreditRefiTermMonths = 0
	_, _ = m.handleCreditModalKey("r")
	m.popModal("preview")
	m.OpenCreditModal()
	m.CreditCursor = 1
	m.clearHits()
	_ = m.RenderCreditModal(80, 24)
	v450ClickAllHits(t, m, "credit_compact_hits", func() {
		m.OpenCreditModal()
		m.CreditCursor = 1
		m.clearHits()
		_ = m.RenderCreditModal(80, 24)
	})
	m.closeModal("credit")
}

// TestV450Pass6DiffAndTimelinesRender covers diff.go and model_timelines_render.go gaps.
func TestV450Pass6DiffAndTimelinesRender(t *testing.T) {
	m, _ := v450NewRichModel(t, 45065)
	m.Width = 120
	m.Height = 32

	m.Engine.State.IronmanMode = true
	m.OpenTimelineDiff()
	if m.ActiveToast.IsEmpty() {
		t.Fatalf("expected toast warning for OpenTimelineDiff in Ironman")
	}
	m.Engine.State.IronmanMode = false

	m.Lang = "ru"
	m.OpenTimelineDiff()
	if !strings.Contains(m.StatusMsg, "форк") {
		t.Fatalf("expected RU fork hint when only 1 timeline, got %q", m.StatusMsg)
	}
	m.Lang = "en"

	m.ForkTimeline()
	m.OpenTimelineDiff()
	if !m.ensureStack().Has("diff") {
		t.Fatalf("expected diff modal open after fork")
	}
	_ = m.RenderTimelineDiffModal(90, 22)
	_ = m.RenderTimelineDiffModal(90, 22) // cached hit
	m.closeModal("diff")

	tmp := t.TempDir()
	m.BookSaveDir = ""
	m.ConfigPath = filepath.Join(tmp, "cfg.json")
	m.exportDossierFromModal()
	m.ConfigPath = ""
	m.exportDossierFromModal()
	badFile := filepath.Join(tmp, "blocker")
	_ = os.WriteFile(badFile, []byte("x"), 0o600)
	m.BookSaveDir = filepath.Join(badFile, "nested")
	m.exportDossierFromModal()
	if m.ActiveToast.Level != ToastError {
		t.Fatalf("expected ToastError when ExportLifeReview fails to write")
	}
	m.BookSaveDir = tmp

	v450EditActivePerson(m, func(act *kernel.Entity, pc *modern.PersonComponent) {
		act.Alive = false
		pc.DeathCauseKey = modern.DeathCauseOldAge
		pc.CivicOffice = &modern.CivicOfficeState{
			CountryID:       pc.ResidenceCountryID,
			CountryISO3:     "USA",
			Track:           "electoral",
			Rung:            3,
			PeakRung:        3,
			ExecTermsServed: 2,
		}
		pc.PublicationsCount = 5
		pc.Patents = []modern.PatentRecord{{ID: "pat1"}, {ID: "pat2"}}
		pc.Retired = true
		_ = kernel.SetComponent(act, m.Engine.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
			Rank:                5,
			Archetype:           "triad",
			InWitnessProtection: true,
		})
	})
	m.OpenLifeReview()
	revOut := m.RenderLifeReviewModal(120, 32)
	if !strings.Contains(revOut, "FINAL LIFE REVIEW") {
		t.Fatalf("expected FINAL LIFE REVIEW badge for deceased actor")
	}
	m.closeModal("life_review")

	m2, _ := v450NewRichModel(t, 45066)
	m2.Playing = true
	rawFocus, _ := sim.MarshalPayload(sim.SetFocusPayload{Focus: kernel.FocusRecover})
	_ = m2.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetFocus, Payload: rawFocus})
	if !m2.ResumeAfterModal {
		t.Fatalf("expected ResumeAfterModal=true when queuePreview called while Playing")
	}
	m2.Playing = false
	m2.ResumeAfterModal = false

	m2.Engine.State.IronmanMode = true
	m2.ForkTimeline()
	m2.SwitchNextTimeline()
	m2.Engine.State.IronmanMode = false
	m2.SwitchNextTimeline()

	nilM := &Model{}
	nilM.advanceTicks(1)
	m2.advanceTicks(0)

	v450EditActivePerson(m2, func(act *kernel.Entity, _ *modern.PersonComponent) {
		act.Alive = false
	})
	m2.advanceTicks(1)
	if !m2.ensureStack().Has("end_screen") {
		t.Fatalf("expected end_screen modal after advancing tick on deceased actor")
	}
	m2.closeModal("end_screen")

	m3, _ := v450NewRichModel(t, 45067)
	m3.Width = 62
	m3.Height = 16
	m3.SetToast("Short toast notification message for narrow footer", ToastInfo)
	if m3.RenderFrame() == "" {
		t.Fatalf("expected non-empty narrow RenderFrame")
	}
	m3.ClearToast()
	if m3.RenderFrame() == "" {
		t.Fatalf("expected non-empty narrow RenderFrame without toast")
	}
}
