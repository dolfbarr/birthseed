package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/config"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

func newV102TestModel(t *testing.T, lang string, w, h int) *Model {
	t.Helper()

	eng, err := sim.NewPlayableModernEngine(10201, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     28,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.State.PendingInterrupts = nil
	return NewModel(eng, Options{
		Lang:              lang,
		ForceColorUnicode: true,
		Width:             w,
		Height:            h,
	})
}

func TestV102ModalZOrderStaleHitsAndWheelIsolation(t *testing.T) {
	t.Parallel()

	m := newV102TestModel(t, "en", 120, 36)
	m.Playing = true
	// Populate desk_story with long content to ensure it has maxOffset > 0.
	ws := m.Engine.State
	for i := 0; i < 30; i++ {
		ws.Chronicle = append(ws.Chronicle, kernel.ChronicleEntry{
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextChronicleSeq(),
			ActorID:  ws.ActiveActorID,
			Category: "life",
			Text: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(fmt.Sprintf("Milestone entry number %d for scrollable desk feed.", i)),
				"ru": kernel.StrParam(fmt.Sprintf("Событие номер %d для прокрутки ленты.", i)),
			}),
		})
	}
	_ = m.View()

	// Stack Settings above Estate modal and verify canonical topModal() priority (settings > estate).
	m.OpenEstateModal()
	m.OpenSettingsModal()
	if top := m.topModal(); top == nil || top.ID() != "settings" {
		t.Fatalf("expected canonical top modal 'settings', got %+v", top)
	}
	_ = m.View()
	if len(m.hits) == 0 {
		t.Fatal("expected hits populated for rendered settings modal")
	}

	// Mouse wheel over background desk pane must NOT scroll desk_story while settings modal is open.
	beforeStory := m.paneOffset("desk_story")
	_, _ = m.handleWheel(1, 90, 12)
	if m.paneOffset("desk_story") != beforeStory {
		t.Fatalf("expected desk_story scroll locked while modal open, before=%d after=%d", beforeStory, m.paneOffset("desk_story"))
	}

	// Help takes Z-order above Settings if opened; closing Help clears stale hits immediately and restores auto-play only once all modals close.
	m.openModal("help")
	if top := m.topModal(); top == nil || top.ID() != "help" {
		t.Fatalf("expected help on top of settings, got %+v", top)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("help") || len(m.hits) != 0 {
		t.Fatalf("expected help closed and stale hits cleared immediately, showHelp=%v hits=%d", m.HasModal("help"), len(m.hits))
	}
	// Closing Settings then Estate resumes auto-play that was paused when opening Estate.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("settings") {
		t.Fatal("expected Esc to close settings modal")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("estate") {
		t.Fatal("expected Esc to close estate modal")
	}
	if !m.Playing {
		t.Fatal("expected auto-play resumed after closing modal stack")
	}
}

func TestV102QuitConfirmAltQGuardAndNoBareQModalDismiss(t *testing.T) {
	t.Parallel()

	m := newV102TestModel(t, "en", 120, 36)

	// Alt+q (macOS Option-as-Meta / tmux Esc+q) must NEVER arm or quit.
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}, Alt: true})
	if cmd != nil || m.Quitting || m.QuitConfirmPending {
		t.Fatalf("expected Alt+q ignored, quitting=%v pending=%v cmd=%v", m.Quitting, m.QuitConfirmPending, cmd)
	}

	// First 'q' arms quit confirmation toast; Esc disarms without quitting.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if m.Quitting || !m.QuitConfirmPending {
		t.Fatalf("expected 1st 'q' to arm QuitConfirmPending, quitting=%v", m.Quitting)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.Quitting || m.QuitConfirmPending || m.StatusMsg != "" {
		t.Fatalf("expected Esc to cancel quit confirmation cleanly, pending=%v status=%q", m.QuitConfirmPending, m.StatusMsg)
	}

	// Single 'q' still quits cleanly in TierTooSmall (<80x24).
	_, _ = m.Update(tea.WindowSizeMsg{Width: 60, Height: 18})
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if !m.Quitting || cmd == nil {
		t.Fatalf("expected single 'q' in TierTooSmall to quit, quitting=%v cmd=%v", m.Quitting, cmd)
	}

	// Bare 'q' must not dismiss open modals; EndScreen uses 2-step quit.
	m = newV102TestModel(t, "en", 120, 36)
	modals := []struct {
		name   string
		open   func()
		isOpen func() bool
		close  func()
	}{
		{"estate", func() { m.OpenEstateModal() }, func() bool { return m.HasModal("estate") }, func() { m.CloseModal("estate") }},
		{"family_plan", func() { m.OpenFamilyPlanModal() }, func() bool { return m.HasModal("family_plan") }, func() { m.CloseModal("family_plan") }},
		{"identity", func() { m.OpenIdentityModal() }, func() bool { return m.HasModal("identity") }, func() { m.CloseModal("identity") }},
		{"retirement", func() { m.OpenRetirementModal() }, func() bool { return m.HasModal("retirement") }, func() { m.CloseModal("retirement") }},
		{"civic", func() { m.OpenCivicModal() }, func() bool { return m.HasModal("civic") }, func() { m.CloseModal("civic") }},
		{"crime", func() { m.OpenCrimeModal() }, func() bool { return m.HasModal("crime") }, func() { m.CloseModal("crime") }},
		{"mobility", func() { m.OpenMobilityModal("") }, func() bool { return m.HasModal("mobility") }, func() { m.CloseModal("mobility") }},
		{"travel", func() { m.OpenTravelModal("") }, func() bool { return m.HasModal("travel") }, func() { m.CloseModal("travel") }},
		{"wedding", func() { m.OpenWeddingModal(0) }, func() bool { return m.HasModal("wedding") }, func() { m.CloseModal("wedding") }},
		{"family_tree", func() { m.OpenFamilyTreeModal(false) }, func() bool { return m.HasModal("family_tree") }, func() { m.CloseModal("family_tree") }},
		{"bucket_list", func() { m.OpenBucketListModal(false) }, func() bool { return m.HasModal("bucket_list") }, func() { m.CloseModal("bucket_list") }},
		{"journal_graph", func() { m.OpenJournalGraph() }, func() bool { return m.HasModal("journal_graph") }, func() { m.CloseModal("journal_graph") }},
		{"life_review", func() { m.OpenLifeReview() }, func() bool { return m.HasModal("life_review") }, func() { m.CloseModal("life_review") }},
		{"memoir", func() { m.OpenMemoirReader() }, func() bool { return m.HasModal("memoir") }, func() { m.CloseModal("memoir") }},
	}
	for _, mc := range modals {
		mc.open()
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
		if !mc.isOpen() {
			t.Fatalf("expected bare 'q' NOT to dismiss modal %s", mc.name)
		}
		mc.close()
		m.reconcileDerivedModals()
	}

	m.OpenModal("end_screen")
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if m.Quitting || !m.QuitConfirmPending {
		t.Fatalf("expected 1st 'q' on EndScreen to arm quit confirm, quitting=%v pending=%v", m.Quitting, m.QuitConfirmPending)
	}
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if !m.Quitting || cmd == nil {
		t.Fatalf("expected 2nd 'q' on EndScreen to quit, quitting=%v", m.Quitting)
	}
}

func TestV102NoSpaceImmediateExecuteCtrlLInModalsAndMobilityTabs(t *testing.T) {
	t.Parallel()

	m := newV102TestModel(t, "en", 120, 36)

	// Space (both KeySpace and KeyRunes{' '}) must NOT immediate-execute in Estate, FamilyPlan, Identity, Dispute, JobSearch, Mobility.
	openers := []struct {
		name  string
		open  func()
		close func()
	}{
		{"estate", func() { m.OpenEstateModal() }, func() { m.CloseModal("estate") }},
		{"family_plan", func() { m.OpenFamilyPlanModal() }, func() { m.CloseModal("family_plan") }},
		{"identity", func() { m.OpenIdentityModal() }, func() { m.CloseModal("identity") }},
		{"dispute", func() { m.OpenModal("dispute") }, func() { m.CloseModal("dispute") }},
		{"job_search", func() { m.OpenJobSearchModal() }, func() { m.CloseModal("job_search") }},
		{"mobility", func() { m.OpenMobilityModal("") }, func() { m.CloseModal("mobility") }},
	}
	for _, op := range openers {
		m.ActivePreview = nil
		m.PendingCmd = nil
		op.open()
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace})
		if m.ActivePreview != nil || m.PendingCmd != nil {
			t.Fatalf("[%s] expected KeySpace NOT to trigger command preview", op.name)
		}
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
		if m.ActivePreview != nil || m.PendingCmd != nil {
			t.Fatalf("[%s] expected KeyRunes{' '} NOT to trigger command preview", op.name)
		}
		// Ctrl+L toggles EN <-> RU cleanly inside every modal!
		prevLang := m.Lang
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
		if m.Lang == prevLang {
			t.Fatalf("[%s] expected Ctrl+L to toggle language inside modal", op.name)
		}
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
		op.close()
		m.reconcileDerivedModals()
	}

	// Mobility '1' / '2' switch section cleanly.
	m.OpenMobilityModal("")
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	if m.MobilitySection != 1 {
		t.Fatalf("expected '2' in MobilityModal to select Languages section (1), got %d", m.MobilitySection)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	if m.MobilitySection != 0 {
		t.Fatalf("expected '1' in MobilityModal to select Visas section (0), got %d", m.MobilitySection)
	}
}

func TestV102GlobalSearchActionsHubJCUKENAndSecondaryPanes(t *testing.T) {
	t.Parallel()

	m := newV102TestModel(t, "en", 80, 24)
	m.Playing = true

	// Ctrl+G opens GlobalSearch; typing + Ctrl+H edits query; 0-match Enter resumes Playing.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlG})
	if !m.HasModal("global_search") || m.Playing {
		t.Fatalf("expected Ctrl+G to open GlobalSearch and pause clock, open=%v playing=%v", m.HasModal("global_search"), m.Playing)
	}
	_ = m.View()
	if len(m.hits) < 3 {
		t.Fatalf("expected 3 separate footer hits + rows in GlobalSearch, got %d", len(m.hits))
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("zzzzx")})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlH})
	if m.GlobalSearchQuery != "zzzz" {
		t.Fatalf("expected Ctrl+H to backspace one char, got %q", m.GlobalSearchQuery)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("global_search") || !m.Playing {
		t.Fatalf("expected 0-match Enter in GlobalSearch to close modal and resume auto-play, open=%v playing=%v", m.HasModal("global_search"), m.Playing)
	}

	// ActionsHub: Windows KeyRunes{' '} must not unexpectedly trigger search; Ctrl+H deletes in search; SGR mouse fragments are ignored; sys:fork_timeline has [K].
	m.Playing = true
	m.OpenActionsHub()
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	if m.HubSearchMode {
		t.Fatal("expected Windows KeyRunes{' '} in ActionsHub NOT to trigger search mode")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("abc")})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("[<64;45;12M")})
	if m.HubQuery != "abc" {
		t.Fatalf("expected SGR mouse escape fragment dropped, got %q", m.HubQuery)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlH})
	if m.HubQuery != "ab" {
		t.Fatalf("expected Ctrl+H in ActionsHub search to delete rune, got %q", m.HubQuery)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("actions_hub") {
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	}
	hubView := m.Engine.QueryActionsHub("en", m.buildActionHubContext())
	for _, cat := range hubView.Categories {
		for _, act := range cat.Actions {
			if act.ID == "sys:fork_timeline" && act.Shortcut != "[K]" {
				t.Fatalf("expected sys:fork_timeline Shortcut [K], got %q", act.Shortcut)
			}
		}
	}

	// ЙЦУКЕН parity for ж/э/ё + Alt+A Autopilot + [N] compact news + [ / ] pane focus + [X] queue cancel.
	if got := NormalizeKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'ж'}}); got != ";" {
		t.Fatalf("expected ж -> ';', got %q", got)
	}
	if got := NormalizeKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Ж'}}); got != ":" {
		t.Fatalf("expected Ж -> ':', got %q", got)
	}
	if got := NormalizeKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'э'}}); got != "'" {
		t.Fatalf("expected э -> single quote, got %q", got)
	}
	if got := NormalizeKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'ё'}}); got != "`" {
		t.Fatalf("expected ё -> '`', got %q", got)
	}
	m.Playing = false
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}, Alt: true})
	if !m.cachedHUD().AutopilotEnabled {
		t.Fatal("expected Alt+A to enable Autopilot cleanly")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}, Alt: true})
	if m.cachedHUD().AutopilotEnabled {
		t.Fatal("expected second Alt+A to disable Autopilot cleanly")
	}
	m.Playing = false

	// Compact [N] toggles world news & journal on 80x24 Desk.
	m.ActiveTab = TabDesk
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	if !m.CompactShowNews {
		t.Fatal("expected [N] to toggle CompactShowNews at 80x24")
	}
	// [ / ] cycles secondary pane focus across TabDesk, TabCashflow, TabWorld.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{']'}})
	if m.FocusedPaneIdx != 1 {
		t.Fatalf("expected ']' to cycle FocusedPaneIdx to 1, got %d", m.FocusedPaneIdx)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'['}})
	if m.FocusedPaneIdx != 0 {
		t.Fatalf("expected '[' to cycle FocusedPaneIdx back to 0, got %d", m.FocusedPaneIdx)
	}

	// [O] opens persisted ActiveProcesses viewer without requiring mouse (UP-68).
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	if !m.HasModal("active_processes") {
		t.Fatal("expected [O] to open active_processes modal")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("active_processes") {
		t.Fatal("expected [Esc] to close active_processes modal")
	}
}

func TestV102MarketsStoreCashflowHelpToastAndSettingsA11y(t *testing.T) {
	t.Parallel()

	m := newV102TestModel(t, "en", 80, 24)
	m.LogPath = "/tmp/birthseed-test.log"

	// Help at 80x24 with LogPath renders cleanly inside <= 24 lines and registers scrollable help_body.
	m.openModal("help")
	helpFrame := m.View()
	if hLines := strings.Count(helpFrame, "\n") + 1; hLines > 24 {
		t.Fatalf("expected 80x24 Help height <= 24, got %d", hLines)
	}
	if m.maxOffsetForPane("help_body") < 0 {
		t.Fatal("expected help_body pane registered")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m.CloseModal("help")
	m.reconcileDerivedModals()

	// Non-destructive modal notice keeps footer close button clickable in hits AND renders [!] banner.
	m.OpenEstateModal()
	m.EstateNotice = "Test non-destructive estate notice"
	estFrame := ansi.Strip(m.View())
	if !strings.Contains(estFrame, "[!] Test non-destructive estate notice") || !strings.Contains(estFrame, "[Esc: Close]") {
		t.Fatalf("expected both [!] toast banner and [Esc: Close] button rendered together:\n%s", estFrame)
	}
	m.CloseModal("estate")
	m.EstateNotice = ""
	m.reconcileDerivedModals()

	// Bottom toast stays visible in main RenderFrame at both 80x24 and 120x36.
	m.SetToast("Visible toast check", ToastSuccess)
	for _, vp := range [][2]int{{80, 24}, {120, 36}} {
		_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
		fr := ansi.Strip(m.View())
		if !strings.Contains(fr, "[+] Visible toast check") {
			t.Fatalf("[%dx%d] expected bottom toast rendered in frame:\n%s", vp[0], vp[1], fr)
		}
	}

	// Cashflow compact Y1 hitbox starts at topY+2+topH+2 (not title line).
	_, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.ActiveTab = TabCashflow
	_ = m.View()
	foundOut := false
	for _, pr := range m.paneRects {
		if pr.ID == "cashflow_out" {
			foundOut = true
			if pr.Y1 < 13 {
				t.Fatalf("expected compact cashflow_out Y1 inside scrollable body (>=13), got %+v", pr)
			}
		}
	}
	if !foundOut {
		t.Fatal("expected cashflow_out paneRect registered")
	}

	// Store Catalog registers items_catalog paneRect for wheel scrolling.
	_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.ActiveTab = TabItems
	_ = m.View()
	foundCat := false
	for _, pr := range m.paneRects {
		if pr.ID == "items_catalog" {
			foundCat = true
		}
	}
	if !foundCat {
		t.Fatal("expected items_catalog paneRect registered")
	}

	// Settings rows 14..24 cover ColorMode, ColorPolarity, MouseEnabled, Auto-Invest, and v2.14.0 controls.
	m.OpenSettingsModal()
	if settingsRowCount != 25 {
		t.Fatalf("expected settingsRowCount == 25, got %d", settingsRowCount)
	}
	m.SettingsCursor = 14
	_ = m.cycleSettingRow(14, 1)
	if m.ColorMode != ColorModeOkabeIto {
		t.Fatalf("expected row 14 cycle to Okabe-Ito, got %q", m.ColorMode)
	}
	_ = m.cycleSettingRow(15, 1)
	if m.ColorPolarity != PolarityDark {
		t.Fatalf("expected row 15 cycle to dark, got %q", m.ColorPolarity)
	}
	cmd := m.cycleSettingRow(16, 1)
	if m.MouseEnabled {
		t.Fatal("expected row 16 cycle to toggle MouseEnabled off")
	}
	if cmd == nil {
		t.Fatal("expected row 16 toggle to return tea.DisableMouse cmd")
	}
	if gotType, wantType := fmt.Sprintf("%T", cmd()), fmt.Sprintf("%T", tea.DisableMouse()); gotType != wantType {
		t.Fatalf("expected %s, got %s", wantType, gotType)
	}
	cmdOn := m.cycleSettingRow(16, 1)
	if !m.MouseEnabled || cmdOn == nil {
		t.Fatal("expected second toggle to re-enable MouseEnabled")
	}
	if gotType, wantType := fmt.Sprintf("%T", cmdOn()), fmt.Sprintf("%T", tea.EnableMouseCellMotion()); gotType != wantType {
		t.Fatalf("expected %s, got %s", wantType, gotType)
	}

	// EndScreen.RestartNewLife clears modal stack, dock, notices, and toast.
	m.ActiveToast = Toast{Text: "stale toast", Level: ToastWarning, Sticky: true}
	m.EstateNotice = "stale estate"
	m.RestartNewLife()
	if m.modalStack.Len() != 1 || m.topModal().ID() != "launch_fork" || m.EstateNotice != "" || !m.ActiveToast.IsEmpty() {
		t.Fatalf("expected RestartNewLife to reset stack/notices/toast cleanly, top=%v estate=%q toast=%+v", m.topModal(), m.EstateNotice, m.ActiveToast)
	}
}

func TestV102ThemePalettesNoColorAndActionBarDisabledCues(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	noColTh := NewThemeWithOptions(ThemeOptions{
		ColorMode: ColorModeHighContrast,
		Polarity:  PolarityDark,
	})
	if !noColTh.NoColor {
		t.Fatal("expected NO_COLOR=1 to yield NoColor=true")
	}
	if bar := RenderMeter(0.60, 10, noColTh, "positive"); strings.Count(bar, "=") != 6 || strings.Count(bar, "-") != 4 {
		t.Fatalf("expected NO_COLOR positive meter '======----', got %q", bar)
	}
	if tag := kit.MeterBandTag("negative", false); tag != "[HIGH]" {
		t.Fatalf("expected MeterBandTag negative=[HIGH], got %q", tag)
	}
	if tagRU := kit.MeterBandTag("warning", true); tagRU != "[ВНИМ]" {
		t.Fatalf("expected MeterBandTag RU warning=[ВНИМ], got %q", tagRU)
	}

	okabe := NewThemeWithOptions(ThemeOptions{
		ForceColorUnicode: true,
		ColorMode:         ColorModeOkabeIto,
		Polarity:          PolarityLight,
	})
	if okabe.ColorMode != ColorModeOkabeIto || okabe.Polarity != PolarityLight || okabe.NoColor {
		t.Fatalf("unexpected okabe-ito theme metadata: %+v", okabe)
	}

	// Verify CreditModal RU never leaks "Call 70%" / "SBLOC" / "Max LTV" even with SBLOC active.
	m := newV102TestModel(t, "ru", 120, 36)
	m.ActiveTab = TabMarkets
	m.ProMarketsMode = true
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	m.OpenCreditModal()
	crFrame := ansi.Strip(m.View())
	for _, banned := range []string{"Call 70%", "SBLOC", "Max LTV"} {
		if strings.Contains(crFrame, banned) {
			t.Fatalf("expected RU CreditModal not to leak English token %q:\n%s", banned, crFrame)
		}
	}
	_ = config.Default()
}
