package tui

import (
	"context"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV450ClusterEMemoirHOFPlansDiffSettingsEndscreen(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450501)
	tmpDir := t.TempDir()
	m.BookSaveDir = tmpDir
	m.ConfigPath = filepath.Join(tmpDir, "config.toml")

	// Attach TimelineStore + fork so Diff, TimelineManager, and HallOfFame have live archive data.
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

	// 1. Memoir Reader + Note Prompt + Book Mode + SaveBiographyToDisk.
	m.OpenNotePrompt()
	for _, msg := range []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune("Hello")},
		{Type: tea.KeySpace},
		{Type: tea.KeyRunes, Runes: []rune("world!")},
		{Type: tea.KeyBackspace},
		{Type: tea.KeyEnter},
	} {
		_, _ = m.handleNotePromptKeyMsg(msg)
	}
	m.OpenNotePrompt()
	_, _ = m.handleNotePromptKeyMsg(tea.KeyMsg{Type: tea.KeyEsc})

	m.OpenMemoirReader()
	for _, k := range []string{"g", "f", "e", "up", "down", "pgdown", "pgup", "right", "left", "tab", "shift+tab", "v", "v", "v", "l", "l", "s"} {
		_, _ = m.handleMemoirReaderKey(k)
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderMemoirReaderModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderMemoirReaderModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleMemoirReaderKey("esc")
	_, _ = m.SaveBiographyToDisk()
	_ = m.ToggleStarSelectedChronicle()

	// 2. Hall of Fame modal: tabs 0 (Ledger), 1 (Trophy Wall), 2 (Compare Lives).
	m.OpenHallOfFameModal()
	for _, k := range []string{"1", "down", "up", "f", "s", "2", "down", "up", "pgdown", "pgup", "3", "a", "[", "b", "]", "down", "up", "right", "left", "tab", "shift+tab"} {
		_, _ = m.handleHallOfFameKey(k)
	}
	for tab := 0; tab < 3; tab++ {
		m.HOFTab = tab
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			if out := ansi.Strip(m.RenderHallOfFameModal(120, 36)); len(out) == 0 {
				t.Fatalf("empty RenderHallOfFameModal tab=%d %s", tab, lang)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleHallOfFameKey("esc")

	// 3. Plans & Insurance modal.
	m.OpenPlansModal()
	for _, k := range []string{"down", "up", "pgdown", "pgup", "end", "home", "enter"} {
		_, _ = m.handlePlansModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("plans") {
			m.OpenPlansModal()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderPlansModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderPlansModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handlePlansModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handlePlansModalKey("esc")

	// 4. Timeline Diff & Life Review modals.
	m.OpenTimelineDiff()
	for _, k := range []string{"m", "tab", "down", "up", "pgdown", "pgup", "end", "home", "l", "l"} {
		_, _ = m.handleDiffModalKey(k)
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		if out := ansi.Strip(m.RenderTimelineDiffModal(120, 36)); len(out) == 0 {
			t.Fatalf("empty RenderTimelineDiffModal %s", lang)
		}
	}
	m.Lang = "en"
	_, _ = m.handleDiffModalKey("esc")

	m.OpenLifeReview()
	for _, k := range []string{"down", "up", "pgdown", "pgup", "end", "home", "l", "l", "s"} {
		_, _ = m.handleLifeReviewModalKey(k)
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		if out := ansi.Strip(m.RenderLifeReviewModal(120, 36)); len(out) == 0 {
			t.Fatalf("empty RenderLifeReviewModal %s", lang)
		}
	}
	m.Lang = "en"
	_, _ = m.handleLifeReviewModalKey("esc")

	// 5. Settings modal: iterate ALL 25 rows (0..24), adjust right/left/save/reset, render EN/RU/ASCII.
	m.OpenSettingsModal()
	for row := 0; row < settingsRowCount; row++ {
		m.SettingsCursor = row
		_, _ = m.handleSettingsModalKey("right")
		_, _ = m.handleSettingsModalKey("left")
		m.CloseModal("autopilot")
		m.CloseModal("pack_manager")
		if !m.HasModal("settings") {
			m.OpenSettingsModal()
		}
	}
	_, _ = m.handleSettingsModalKey("up")
	_, _ = m.handleSettingsModalKey("down")
	_, _ = m.handleSettingsModalKey("s")
	_, _ = m.handleSettingsModalKey("r")
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderSettingsModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderSettingsModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleSettingsModalKey("esc")
	if cycleOptionIndex([]string{"a", "b"}, "a", 1) != "b" || cycleIntOptionIndex([]int{1, 2}, 2, 1) != 1 {
		t.Fatal("cycleOption helpers failed")
	}

	// 6. EndScreen: render while alive (retirement) AND deceased, exercise keys.
	m.openModal("end_screen")
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 38}, {84, 24}} {
			if out := ansi.Strip(m.RenderEndScreen(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderEndScreen(alive) %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	for _, k := range []string{"down", "up", "l", "l", "h", "e", "j", "y", "g", "p", "b", "esc"} {
		if !m.HasModal("end_screen") {
			m.openModal("end_screen")
		}
		_, _ = m.handleEndScreenKey(k)
		for _, mid := range []string{"hall_of_fame", "life_review", "journal_graph", "family_tree", "bucket_list", "memoir_reader"} {
			m.CloseModal(mid)
		}
	}
	// Mark actor deceased and render EndScreen death summary + RestartNewLife.
	if act := eng.State.Entities.Get(eng.State.ActiveActorID); act != nil {
		act.Alive = false
	}
	m.openModal("end_screen")
	_ = m.RenderEndScreen(120, 38)
	_ = m.RenderEndScreen(84, 24)
	m.RestartNewLife()
	if !m.HasModal("launch_fork") {
		t.Fatal("expected RestartNewLife to open launch_fork")
	}
}

func TestV450ClusterEActiveProcPackBucketSearchNotifGraphTimelineCompareModals(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450502)
	tmpDir := t.TempDir()
	store, err := sim.OpenTimelineArchive(context.Background(), filepath.Join(tmpDir, "timelines.db"))
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = store.Close() }()
	m.TimelineStore = store
	m.initRootTimelineBranch()

	// Start a passion project + queue a planned action so ActiveProcessesModal has cancellable & non-cancellable items.
	rawPass, _ := sim.MarshalPayload(sim.StartPassionProjectPayload{Kind: modern.PassionWoodenSailboat, Title: "V450 Boat"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartPassionProject, Payload: rawPass})
	rawLic, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	_, _ = m.QueuePlannedAction(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic})

	// 1. Active Processes modal.
	m.OpenActiveProcessesModal()
	for _, k := range []string{"down", "up", "x", "enter"} {
		_, _ = m.handleActiveProcessesModalKey(k)
		if !m.HasModal("active_processes") {
			m.OpenActiveProcessesModal()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		if out := ansi.Strip(m.RenderActiveProcessesModal(120, 36)); len(out) == 0 {
			t.Fatalf("empty RenderActiveProcessesModal %s", lang)
		}
	}
	m.Lang = "en"
	_, _ = m.handleActiveProcessesModalKey("esc")

	// 2. Pack Manager modal.
	m.OpenPackManagerModal()
	for _, k := range []string{"down", "up", "space", "v"} {
		_, _ = m.handlePackManagerKey(k)
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {72, 24}} {
			if out := ansi.Strip(m.RenderPackManagerModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderPackManagerModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handlePackManagerKey("esc")

	// 3. Bucket List modal.
	m.OpenBucketListModal(false)
	for _, k := range []string{"down", "up", "pgdown", "pgup", "l", "l", "y", "enter"} {
		_, _ = m.handleBucketListModalKey(k)
		if !m.HasModal("bucket_list") {
			m.OpenBucketListModal(false)
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderBucketListModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderBucketListModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleBucketListModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleBucketListModalKey("esc")

	// 4. Global Search modal.
	m.OpenGlobalSearch()
	for _, msg := range []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune("lon")},
		{Type: tea.KeySpace},
		{Type: tea.KeyBackspace},
		{Type: tea.KeyCtrlR},
		{Type: tea.KeyCtrlR},
		{Type: tea.KeyCtrlR},
		{Type: tea.KeyDown},
		{Type: tea.KeyUp},
		{Type: tea.KeyCtrlV},
	} {
		_, _ = m.handleGlobalSearchKey(msg)
		m.CloseModal("mobility")
		if !m.HasModal("global_search") {
			m.OpenGlobalSearch()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {68, 24}} {
			if out := ansi.Strip(m.RenderGlobalSearchModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderGlobalSearchModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleGlobalSearchKey(tea.KeyMsg{Type: tea.KeyEsc})

	// 5. Notification Log modal.
	m.recordNotification("Milestone achieved", ToastSuccess, "milestone")
	m.recordNotification("Low cash warning", ToastWarning, "warning")
	m.recordNotification("Panel unlocked", ToastInfo, "unlock")
	m.recordNotification("Critical alert", ToastError, "warning")
	m.OpenNotificationLogModal()
	for _, k := range []string{"1", "2", "3", "4", "right", "left", "tab", "down", "up", "pgdown", "pgup"} {
		_, _ = m.handleNotificationLogModalKey(k)
	}
	for f := 0; f < 4; f++ {
		m.NotifFilterIdx = f
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			if out := ansi.Strip(m.RenderNotificationLogModal(120, 36)); len(out) == 0 {
				t.Fatalf("empty RenderNotificationLogModal f=%d %s", f, lang)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleNotificationLogModalKey("c")
	_, _ = m.handleNotificationLogModalKey("esc")

	// 6. Journal Graph modal.
	m.OpenJournalGraph()
	for _, k := range []string{"right", "left", "down", "up", "l", "l"} {
		_, _ = m.handleJournalGraphKey(k)
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		if out := ansi.Strip(m.RenderJournalGraphModal(120, 36)); len(out) == 0 {
			t.Fatalf("empty RenderJournalGraphModal %s", lang)
		}
	}
	m.Lang = "en"
	_, _ = m.handleJournalGraphKey("esc")
	pts := make([]sim.JournalPoint, 30)
	if len(sampleJournalPoints(pts, 10)) != 10 {
		t.Fatal("sampleJournalPoints failed to downsample")
	}

	// 7. Timeline Manager modal.
	m.OpenTimelineManagerModal()
	for _, k := range []string{"down", "up", "enter"} {
		_, _ = m.handleTimelineManagerKey(k)
		if !m.HasModal("timeline_manager") {
			m.OpenTimelineManagerModal()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {72, 24}} {
			if out := ansi.Strip(m.RenderTimelineManagerModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderTimelineManagerModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleTimelineManagerKey("esc")

	// 8. City Compare modal.
	m.AddCityToComparison("modern:city:london")
	m.AddCityToComparison("modern:city:tokyo")
	m.OpenCityCompareModal()
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {72, 24}} {
			if out := ansi.Strip(m.RenderCityCompareModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderCityCompareModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	for _, k := range []string{"2", "3", "x", "tab"} {
		_, _ = m.handleCityCompareKey(k)
		if len(m.MinimizedModals) > 0 {
			m.ReopenMinimizedModal(0)
		}
	}
	_, _ = m.handleCityCompareKey("esc")
	if padRightCols("hi", 5) != "hi   " {
		t.Fatal("padRightCols failed")
	}

	// 9. modals.go: RenderTooSmallGate, RenderActionPreviewModal (deterministic, probabilistic, invalid, compact, wide, ASCII),
	// humanCommandTitle, costOfLivingWord.
	_ = m.RenderTooSmallGate(50, 14)
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		_ = m.RenderActionPreviewModal(wire.ActionPreviewDTO{
			Valid:          true,
			CommandType:    sim.CmdApplyJob,
			DurationMonths: 2,
			Odds: &wire.OddsBreakdownDTO{
				Deterministic: false,
				FinalOdds:     0.55,
				BaseRate:      0.50,
				Factors:       []wire.OddsFactorDTO{{Source: wire.LocalizedText{Text: "Education"}, Delta: 0.05}},
			},
			RiskOdds: &wire.OddsBreakdownDTO{
				Deterministic: false,
				FinalOdds:     0.20,
				BaseRate:      0.20,
			},
			OnSuccess: []wire.DeltaLineDTO{{Label: wire.LocalizedText{Text: "Hired"}, Delta: "+1"}},
			OnFailure: []wire.DeltaLineDTO{{Label: wire.LocalizedText{Text: "Rejected"}, Delta: "0"}},
		}, 120, 36)
		_ = m.RenderActionPreviewModal(wire.ActionPreviewDTO{
			Valid:       false,
			CommandType: sim.CmdBuyAsset,
			ErrorText:   "Insufficient funds",
		}, 84, 24)
		for _, col := range []float64{0.4, 0.8, 1.1, 1.5, 2.2} {
			_ = costOfLivingWord(col, lang == "ru")
		}
		for _, cmd := range []string{sim.CmdApplyJob, sim.CmdBuyAsset, sim.CmdStartBusiness, sim.CmdRelocate, "unknown_cmd"} {
			_ = humanCommandTitle(cmd, lang == "ru")
		}
	}
}
