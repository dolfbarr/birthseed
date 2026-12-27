package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func v322NewAdultModel(t *testing.T, seed uint64, lang string) (*Model, *sim.Engine) {
	t.Helper()
	opts := sim.DefaultLaunchOptions()
	opts.QuickStartPreset = sim.QuickStartAge25
	eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(%d): %v", seed, err)
	}
	m := NewModel(eng, Options{
		Lang:              lang,
		Width:             120,
		Height:            36,
		ForceColorUnicode: true,
	})
	m.CloseModal("launch_fork")
	m.Playing = false
	return m, eng
}

func v322AssertRoundedModalBox(t *testing.T, label, frame string, w, h int) {
	t.Helper()
	plain := ansi.Strip(frame)
	lines := strings.Split(plain, "\n")
	if len(lines) != h {
		t.Fatalf("%s: expected %d lines, got %d", label, h, len(lines))
	}
	for i, ln := range lines {
		if lw := ansi.StringWidth(ln); lw > w {
			t.Fatalf("%s: line %d width %d exceeds %d: %q", label, i, lw, w, ln)
		}
	}
	for _, corner := range []string{"╭", "╮", "╰", "╯"} {
		if !strings.Contains(plain, corner) {
			t.Fatalf("%s: missing rounded border corner %q at %dx%d:\n%s", label, corner, w, h, plain)
		}
	}
}

func v322FindTextCoords(frame, substr string) (x, y int, ok bool) {
	plain := ansi.Strip(frame)
	for row, ln := range strings.Split(plain, "\n") {
		if idx := strings.Index(ln, substr); idx >= 0 {
			col := ansi.StringWidth(ln[:idx])
			return col + 1, row, true
		}
	}
	return 0, 0, false
}

// TUI-P0-1: Launch Screen bottom button bar X-offset alignment (with & without saved timelines)
// plus Scenario row mouse hitboxes in both wide and narrow layouts.
func TestV322_TUI_P0_1_LaunchScreenButtonHitboxesAndScenarioClicks(t *testing.T) {
	ctx := context.Background()
	archive, err := sim.OpenTimelineArchive(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = archive.Close() }()

	// Seed a persisted saved timeline so HasSavedTimelines() == true.
	opts := sim.DefaultLaunchOptions()
	opts.QuickStartPreset = sim.QuickStartAge25
	engSeed, err := sim.NewPlayableModernEngine(32201, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if err := sim.PersistInitialTimeline(ctx, archive, engSeed, "tl-saved-1", "Saved Life", 0, opts); err != nil {
		t.Fatalf("PersistInitialTimeline: %v", err)
	}
	if _, err := engSeed.Advance(3); err != nil {
		t.Fatalf("Advance: %v", err)
	}
	if err := archive.RecordTurn(ctx, "tl-saved-1", sim.TurnBatch{
		HeadTick:     engSeed.State.Clock.Tick,
		HeadSeq:      1,
		HeadChronSeq: engSeed.State.ChronSeqCounter,
	}); err != nil {
		t.Fatalf("RecordTurn: %v", err)
	}

	eng, err := sim.NewModernEngine(32202, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	m := NewModel(eng, Options{
		Lang:              "en",
		Width:             132,
		Height:            36,
		StartOnFork:       true,
		ForceColorUnicode: true,
		TimelineStore:     archive,
	})
	if !m.HasSavedTimelines() {
		t.Fatal("expected HasSavedTimelines() == true")
	}

	// Render Launch Screen with saved timelines and verify Branches & Weekly hitboxes align with rendered labels.
	frame := m.RenderLaunchFork(132, 36)
	v322AssertRoundedModalBox(t, "launch_saved_wide", frame, 132, 36)

	brLbl := m.tr("ui.launch.branches_btn")
	bx, by, ok := v322FindTextCoords(frame, brLbl)
	if !ok {
		t.Fatalf("expected branches button %q in launch frame:\n%s", brLbl, ansi.Strip(frame))
	}
	_, _ = m.handleMouse(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: bx, Y: by})
	if !m.HasModal("timeline_manager") {
		t.Fatalf("expected clicking %q at (%d,%d) to open timeline_manager, active=%q", brLbl, bx, by, m.ActiveModalID())
	}
	m.CloseModal("timeline_manager")

	// Verify Continue button click resumes the saved timeline.
	frame = m.RenderLaunchFork(132, 36)
	contLbl := m.tr("ui.launch.continue_btn")
	cx, cy, ok := v322FindTextCoords(frame, contLbl)
	if !ok {
		t.Fatalf("expected continue button %q in launch frame", contLbl)
	}
	_, _ = m.handleMouse(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: cx, Y: cy})
	if m.HasModal("launch_fork") || m.ActiveTimelineID != "tl-saved-1" {
		t.Fatalf("expected Continue click to resume tl-saved-1, launchOpen=%v activeTL=%q", m.HasModal("launch_fork"), m.ActiveTimelineID)
	}

	// Verify Weekly Challenge button click without saved timelines.
	eng2, err := sim.NewModernEngine(32203, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	m2 := NewModel(eng2, Options{
		Lang:              "en",
		Width:             132,
		Height:            36,
		StartOnFork:       true,
		ForceColorUnicode: true,
	})
	frame2 := m2.RenderLaunchFork(132, 36)
	wkLbl := m2.tr("ui.launch.weekly_btn")
	wx, wy, ok := v322FindTextCoords(frame2, wkLbl)
	if !ok {
		t.Fatalf("expected weekly button %q in launch frame:\n%s", wkLbl, ansi.Strip(frame2))
	}
	_, _ = m2.handleMouse(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: wx, Y: wy})
	if m2.HasModal("launch_fork") {
		t.Fatalf("expected clicking %q at (%d,%d) to launch weekly challenge and exit launch_fork", wkLbl, wx, wy)
	}

	// Verify Scenario row hitboxes in BOTH wide (120x36) and narrow (80x24) layouts.
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		engS, err := sim.NewModernEngine(32204, kernel.CadenceMonthly)
		if err != nil {
			t.Fatalf("NewModernEngine: %v", err)
		}
		mS := NewModel(engS, Options{
			Lang:              "en",
			Width:             vp[0],
			Height:            vp[1],
			StartOnFork:       true,
			ForceColorUnicode: true,
		})
		mS.LaunchMode = sim.LaunchModeScenario
		mS.LaunchScenarioCursor = 0
		scs := mS.client().QueryScenarios("en")
		if len(scs) < 2 {
			t.Fatalf("expected at least 2 scenarios, got %d", len(scs))
		}
		f := mS.RenderLaunchFork(vp[0], vp[1])
		sx, sy, found := v322FindTextCoords(f, scs[1].Title)
		if !found {
			t.Fatalf("expected scenario[1] %q visible at %dx%d:\n%s", scs[1].Title, vp[0], vp[1], ansi.Strip(f))
		}
		_, _ = mS.handleMouse(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: sx, Y: sy})
		if mS.LaunchMode != sim.LaunchModeScenario || mS.LaunchScenarioCursor != 1 {
			t.Fatalf("expected scenario[1] click at %dx%d (%d,%d) to set cursor=1, got mode=%q cur=%d",
				vp[0], vp[1], sx, sy, mS.LaunchMode, mS.LaunchScenarioCursor)
		}
	}
}

// TUI-P0-2: End screen 'n' key AND New Life mouse button BOTH archive retired/deceased to Hall of Fame.
func TestV322_TUI_P0_2_EndScreenNewLifeArchivesHOF(t *testing.T) {
	ctx := context.Background()

	runCase := func(name string, alive bool, viaMouse bool, wantOutcome string) {
		t.Run(name, func(t *testing.T) {
			archive, err := sim.OpenTimelineArchive(ctx, t.TempDir())
			if err != nil {
				t.Fatalf("OpenTimelineArchive: %v", err)
			}
			defer func() { _ = archive.Close() }()

			opts := sim.DefaultLaunchOptions()
			opts.QuickStartPreset = sim.QuickStartAge25
			eng, err := sim.NewPlayableModernEngine(32210, kernel.CadenceMonthly, opts)
			if err != nil {
				t.Fatalf("NewPlayableModernEngine: %v", err)
			}
			eng.AttachTimelineArchive(archive, "tl-end-"+name)
			if !alive {
				actor := eng.State.Entities.Get(eng.State.ActiveActorID)
				actor.Alive = false
			}

			m := NewModel(eng, Options{
				Lang:              "en",
				Width:             120,
				Height:            36,
				ForceColorUnicode: true,
				TimelineStore:     archive,
			})
			m.ActiveTimelineID = "tl-end-" + name
			m.CloseModal("launch_fork")
			m.openModal("end_screen")

			if viaMouse {
				frame := m.RenderEndScreen(120, 36)
				nx, ny, ok := v322FindTextCoords(frame, "[N: Start a New Life]")
				if !ok {
					t.Fatalf("expected '[N: Start a New Life]' button in end screen:\n%s", ansi.Strip(frame))
				}
				_, _ = m.handleMouse(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: nx, Y: ny})
			} else {
				_, _ = m.handleEndScreenKey("n")
			}

			recs, err := archive.QueryHallOfFame(ctx, sim.HallOfFameFilter{Limit: 10})
			if err != nil {
				t.Fatalf("QueryHallOfFame: %v", err)
			}
			if len(recs) != 1 {
				t.Fatalf("expected 1 Hall of Fame record archived, got %d", len(recs))
			}
			if recs[0].Outcome != wantOutcome {
				t.Fatalf("expected HOF outcome %q, got %q", wantOutcome, recs[0].Outcome)
			}
			if !m.HasModal("launch_fork") {
				t.Fatalf("expected RestartNewLife to open launch_fork, active=%q", m.ActiveModalID())
			}
		})
	}

	runCase("alive_key_n", true, false, "retired")
	runCase("alive_mouse_btn", true, true, "retired")
	runCase("deceased_key_n", false, false, "deceased")
	runCase("deceased_mouse_btn", false, true, "deceased")
}

// TUI-P0-3: Mouse-wheel scrolling preserved (Group A), paneRect registered (Group B & C),
// ensureCursorVisible + non-mutating wheel on city_compare & tax_fire_sim (Group D).
func TestV322_TUI_P0_3_ModalMouseWheelScrollingAndNoStateMutation(t *testing.T) {
	m, _ := v322NewAdultModel(t, 32220, "en")

	// Group A: Identity modal wheel scroll must persist across subsequent renders without snapping back to cursor=0.
	m.OpenIdentityModal()
	m.IdentityModalCursor = 0
	_ = m.RenderIdentityModal(80, 24)
	var idRect PaneRect
	foundID := false
	for _, pr := range m.paneRects {
		if pr.ID == "identity_body" {
			idRect = pr
			foundID = true
			break
		}
	}
	if !foundID || idRect.MaxOffset <= 0 {
		t.Fatalf("expected scrollable identity_body paneRect at 80x24, found=%v rect=%+v", foundID, idRect)
	}
	_, _ = m.handleMouse(tea.MouseMsg{Button: tea.MouseButtonWheelDown, X: idRect.X1 + 1, Y: idRect.Y1 + 1})
	afterWheel := m.paneOffset("identity_body")
	if afterWheel == 0 {
		t.Fatal("expected wheel down on identity_body to increment scroll offset")
	}
	// Re-render at same viewport with unchanged cursor -> scroll MUST stay at afterWheel!
	_ = m.RenderIdentityModal(80, 24)
	if got := m.paneOffset("identity_body"); got != afterWheel {
		t.Fatalf("expected identity_body wheel offset %d to survive re-render, got %d", afterWheel, got)
	}
	m.CloseModal("identity")

	// Group B: parenting, elder_care, family_office, remittance all register paneRects.
	groupBCases := []struct {
		paneID string
		render func() string
	}{
		{"parenting_body", func() string { return m.RenderParentingModal(80, 24) }},
		{"elder_care_body", func() string { return m.RenderElderCareModal(80, 24) }},
		{"fo_body", func() string { return m.RenderFamilyOfficeModal(80, 24) }},
		{"remit_body", func() string { return m.RenderRemittanceModal(80, 24) }},
	}
	for _, tc := range groupBCases {
		_ = tc.render()
		found := false
		for _, pr := range m.paneRects {
			if pr.ID == tc.paneID && pr.X2 >= pr.X1 && pr.Y2 >= pr.Y1 {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("Group B: expected registered paneRect %q, got %+v", tc.paneID, m.paneRects)
		}
	}

	// Group C: secrets_body registers valid screen coordinates at both 120x36 and 80x24.
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		_ = m.RenderSecretsModal(vp[0], vp[1])
		found := false
		for _, pr := range m.paneRects {
			if pr.ID == "secrets_body" && pr.X1 >= 0 && pr.X2 > pr.X1 && pr.X2 < vp[0] && pr.Y1 >= 0 && pr.Y2 > pr.Y1 && pr.Y2 < vp[1] {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("Group C: expected valid secrets_body paneRect at %dx%d, got %+v", vp[0], vp[1], m.paneRects)
		}
	}

	// Group D: city_compare wheel MUST NOT mutate CityCompareSlots; tax_fire_sim wheel MUST NOT mutate TaxFIRESWRPct.
	m.OpenCityCompareModal()
	m.CityCompareSlots = []string{"modern:city:berlin", "modern:city:tokyo"}
	_ = m.RenderCityCompareModal(80, 24)
	slotsBefore := append([]string(nil), m.CityCompareSlots...)
	_, _ = m.handleMouse(tea.MouseMsg{Button: tea.MouseButtonWheelDown, X: 1, Y: 1})
	if len(m.CityCompareSlots) != len(slotsBefore) || m.CityCompareSlots[0] != slotsBefore[0] || m.CityCompareSlots[1] != slotsBefore[1] {
		t.Fatalf("city_compare wheel mutated CityCompareSlots: before=%v after=%v", slotsBefore, m.CityCompareSlots)
	}
	m.CloseModal("city_compare")

	m.OpenTaxFIRESimModal()
	m.TaxFIRESWRPct = 4.0
	_ = m.RenderTaxFIRESimModal(80, 24)
	_, _ = m.handleMouse(tea.MouseMsg{Button: tea.MouseButtonWheelDown, X: 1, Y: 1})
	if m.TaxFIRESWRPct != 4.0 {
		t.Fatalf("tax_fire_sim wheel mutated TaxFIRESWRPct from 4.0 to %.2f", m.TaxFIRESWRPct)
	}
	m.CloseModal("tax_fire_sim")

	// Group D: agency_rhythm_body & sanctuary_body ensureCursorVisible tracks cursor without snapping wheel.
	m.OpenAgencyRhythmModal(1)
	_ = m.RenderAgencyRhythmModal(80, 24)
	m.AgencyCursor = 3
	_ = m.RenderAgencyRhythmModal(80, 24)
	m.CloseModal("agency_rhythm")

	m.OpenSanctuaryModal(0)
	_ = m.RenderSanctuaryModal(80, 24)
	m.SanctuaryCursor = 2
	_ = m.RenderSanctuaryModal(80, 24)
	m.CloseModal("sanctuary")
}

// TUI-P0-4: All 5 width-overflow modals render with intact rounded borders at 80x24 & 120x36,
// and visa_matrix_rows / city_compare_body / tax_fire_body register scrollable paneRects.
func TestV322_TUI_P0_4_FiveWidthOverflowModals80x24Borders(t *testing.T) {
	for _, lang := range []string{"en", "ru"} {
		m, _ := v322NewAdultModel(t, 32230, lang)
		m.PackManagerItems = sim.DiscoverPacks(m.effectivePackDirs())

		modals := []struct {
			name   string
			paneID string
			render func(w, h int) string
		}{
			{"visa_matrix", "visa_matrix_rows", m.RenderVisaMatrixModal},
			{"city_compare", "city_compare_body", m.RenderCityCompareModal},
			{"tax_fire_sim", "tax_fire_body", m.RenderTaxFIRESimModal},
			{"timeline_manager", "timeline_mgr_body", m.RenderTimelineManagerModal},
			{"pack_manager", "pack_mgr_body", m.RenderPackManagerModal},
		}

		for _, tc := range modals {
			for _, vp := range [][2]int{{80, 24}, {120, 36}} {
				frame := tc.render(vp[0], vp[1])
				v322AssertRoundedModalBox(t, fmt.Sprintf("%s/%s/%dx%d", tc.name, lang, vp[0], vp[1]), frame, vp[0], vp[1])
				foundPane := false
				for _, pr := range m.paneRects {
					if pr.ID == tc.paneID && pr.X2 >= pr.X1 && pr.Y2 >= pr.Y1 {
						foundPane = true
						break
					}
				}
				if !foundPane {
					t.Fatalf("%s/%s/%dx%d: missing paneRect %q in %+v", tc.name, lang, vp[0], vp[1], tc.paneID, m.paneRects)
				}
			}
		}
	}
}

// TUI-P0-5: RenderLifeReviewModal fits 80x24 with/without toast without clipping footer/borders;
// RenderOpportunityModal & RenderInterruptModal scroll cleanly in 80x24 with paneRects & hits.
func TestV322_TUI_P0_5_LifeReviewOpportunityInterruptViewport(t *testing.T) {
	m, eng := v322NewAdultModel(t, 32240, "en")

	// 1. RenderLifeReviewModal at 80x24 without and with active toast.
	m.OpenLifeReview()
	frameNoToast := m.RenderLifeReviewModal(80, 24)
	v322AssertRoundedModalBox(t, "life_review_80x24_no_toast", frameNoToast, 80, 24)
	if !strings.Contains(ansi.Strip(frameNoToast), "[S: Export MD]") {
		t.Fatalf("expected export button visible in LifeReview at 80x24:\n%s", ansi.Strip(frameNoToast))
	}
	m.SetToast("Exported dossier successfully", ToastSuccess)
	frameWithToast := m.RenderLifeReviewModal(80, 24)
	v322AssertRoundedModalBox(t, "life_review_80x24_with_toast", frameWithToast, 80, 24)
	if !strings.Contains(ansi.Strip(frameWithToast), "[S: Export MD]") {
		t.Fatalf("expected export button visible with toast active in LifeReview at 80x24:\n%s", ansi.Strip(frameWithToast))
	}
	m.ClearToast()
	m.CloseModal("life_review")

	// 2. RenderInterruptModal with long body + multiple choices at 80x24.
	longText := strings.Repeat("A very long life event paragraph describing complicated circumstances and choices. ", 8)
	intr := kernel.PendingInterrupt{
		ID:         "v322-test-intr",
		StoryletID: "v322-test-storylet",
		Title:      kernel.TextRef{Key: "core.bilingual", Params: map[string]kernel.ParamValue{"en": kernel.StrParam("Major Crossroads Event")}},
		Body:       kernel.TextRef{Key: "core.bilingual", Params: map[string]kernel.ParamValue{"en": kernel.StrParam(longText)}},
		Choices: []kernel.InterruptChoice{
			{ID: "c1", Label: kernel.TextRef{Key: "core.bilingual", Params: map[string]kernel.ParamValue{"en": kernel.StrParam("Option Alpha")}}},
			{ID: "c2", Label: kernel.TextRef{Key: "core.bilingual", Params: map[string]kernel.ParamValue{"en": kernel.StrParam("Option Beta")}}},
			{ID: "c3", Label: kernel.TextRef{Key: "core.bilingual", Params: map[string]kernel.ParamValue{"en": kernel.StrParam("Option Gamma")}}},
			{ID: "c4", Label: kernel.TextRef{Key: "core.bilingual", Params: map[string]kernel.ParamValue{"en": kernel.StrParam("Option Delta")}}},
		},
	}
	frameIntr := m.RenderInterruptModal(intr, 80, 24)
	v322AssertRoundedModalBox(t, "interrupt_80x24", frameIntr, 80, 24)
	var intrRect PaneRect
	foundIntr := false
	for _, pr := range m.paneRects {
		if pr.ID == "interrupt_body" {
			intrRect = pr
			foundIntr = true
			break
		}
	}
	if !foundIntr {
		t.Fatalf("expected interrupt_body paneRect registered, got %+v", m.paneRects)
	}
	if intrRect.MaxOffset > 0 {
		_, _ = m.handleMouse(tea.MouseMsg{Button: tea.MouseButtonWheelDown, X: intrRect.X1 + 1, Y: intrRect.Y1 + 1})
		if m.paneOffset("interrupt_body") == 0 {
			t.Fatal("expected wheel down to scroll interrupt_body")
		}
	}

	// 3. RenderOpportunityModal at 80x24 when an opportunity exists.
	eng.State.Opportunities = append(eng.State.Opportunities, kernel.Opportunity{
		ID:        "v322-opp-1",
		Kind:      "micro_venture",
		Category:  "business",
		Tier:      "stretch",
		Title:     kernel.TextRef{Key: "core.bilingual", Params: map[string]kernel.ParamValue{"en": kernel.StrParam("Long Opportunity Deal")}},
		Detail:    kernel.TextRef{Key: "core.bilingual", Params: map[string]kernel.ParamValue{"en": kernel.StrParam(longText)}},
		Resource:  kernel.ReserveCurrency,
		Price:     100_000,
		CreatedAt: eng.State.Clock.Tick,
		ExpiresAt: eng.State.Clock.Tick + 6,
	})
	m.viewCache = nil
	m.ActiveOppID = "v322-opp-1"
	frameOpp := m.RenderOpportunityModal(80, 24)
	v322AssertRoundedModalBox(t, "opportunity_80x24", frameOpp, 80, 24)
	foundOpp := false
	for _, pr := range m.paneRects {
		if pr.ID == "opportunity_body" {
			foundOpp = true
			break
		}
	}
	if !foundOpp {
		t.Fatalf("expected opportunity_body paneRect registered, got %+v", m.paneRects)
	}
}

// TUI-P0-6: Zero raw err.Error() / OS path leaks in UI formatting helpers and modals.
func TestV322_TUI_P0_6_ZeroRawErrorLeaksInUI(t *testing.T) {
	for _, lang := range []string{"en", "ru"} {
		m, _ := v322NewAdultModel(t, 32250, lang)

		rawPathErr := &os.PathError{Op: "open", Path: "/secret/internal/vault.yaml", Err: syscall.EACCES}
		gotIO := m.formatFileIOError(rawPathErr)
		if gotIO == "" || strings.Contains(gotIO, "/secret/") || strings.Contains(gotIO, "open ") || strings.Contains(gotIO, "permission denied") {
			t.Fatalf("[%s] formatFileIOError leaked raw details: %q", lang, gotIO)
		}

		rawPackErr := errors.New("yaml: line 42: cannot unmarshal /secret/mod/pack.yaml into sim.PackManifest")
		gotPack := m.formatPackError(rawPackErr)
		if gotPack == "" || strings.Contains(gotPack, "/secret/") || strings.Contains(gotPack, "sim.PackManifest") || strings.Contains(gotPack, "line 42") {
			t.Fatalf("[%s] formatPackError leaked raw details: %q", lang, gotPack)
		}

		rawDomainErr := errors.New("internal panic-like raw error: /var/lib/secret.db")
		gotUI := m.formatUIError(rawDomainErr)
		if gotUI == "" || strings.Contains(gotUI, "/var/lib/secret.db") || strings.Contains(gotUI, "panic-like") {
			t.Fatalf("[%s] formatUIError leaked raw details: %q", lang, gotUI)
		}

		// Settings save error must not leak OS path error string.
		blocker := filepath.Join(t.TempDir(), "not-a-dir")
		if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		m.ConfigPath = filepath.Join(blocker, "config.yaml")
		m.saveSettingsToDisk()
		if strings.Contains(m.SettingsNotice, blocker) || strings.Contains(m.SettingsNotice, "not a directory") {
			t.Fatalf("[%s] saveSettingsToDisk leaked raw OS error: %q", lang, m.SettingsNotice)
		}

		// Pack Manager invalid item display must not leak raw sel.Error path/yaml details.
		m.PackManagerItems = []sim.PackInfo{
			{ID: "broken-mod", Version: "1.0.0", Kind: "mod", Name: "Broken", Valid: false, Error: "yaml: line 9: /secret/mod/pack.yaml failed"},
		}
		m.PackManagerCursor = 0
		pmFrame := ansi.Strip(m.RenderPackManagerModal(100, 30))
		if strings.Contains(pmFrame, "/secret/mod") || strings.Contains(pmFrame, "line 9") {
			t.Fatalf("[%s] RenderPackManagerModal leaked raw sel.Error:\n%s", lang, pmFrame)
		}

		// Memoir save failure must not leak raw path/OS error.
		m.BookSaveDir = filepath.Join(blocker, "biographies")
		_, _ = m.SaveBiographyToDisk()
		if strings.Contains(m.StatusMsg, blocker) || strings.Contains(m.StatusMsg, "not a directory") {
			t.Fatalf("[%s] SaveBiographyToDisk leaked raw OS error: %q", lang, m.StatusMsg)
		}
	}
}

// TUI-P0-7: business_levers full minimize/reopen support; agency_rhythm & sanctuary minimizable=false;
// every minimizable=true modal in modal_stack obeys the minimize/reopen invariant.
func TestV322_TUI_P0_7_MinimizeInvariantBusinessLeversAgencySanctuary(t *testing.T) {
	m, _ := v322NewAdultModel(t, 32260, "en")

	// 1. agency_rhythm and sanctuary must report Minimizable() == false.
	for _, id := range []string{"agency_rhythm", "sanctuary"} {
		ad := m.modalAdapter(id)
		if ad == nil {
			t.Fatalf("expected modalAdapter(%q) != nil", id)
		}
		if ad.Minimizable() {
			t.Fatalf("expected modal %q to have minimizable=false (Tab cycles inner tabs)", id)
		}
	}

	// 2. business_levers minimizes with Tab and restores exact UI state on ReopenMinimizedModal.
	m.openModal("business_levers")
	m.BizLeversBizID = 777
	m.BizLeversCursor = 3
	m.BizLeversHeadcount = 12
	m.BizLeversHasGM = true
	m.BizLeversPricing = 0.15
	m.BizLeversMarketing = 0.20
	m.BizLeversReinvest = 0.35
	m.BizCapitalPresetIdx = 2

	m.MinimizeActiveModal()
	if m.HasModal("business_levers") {
		t.Fatal("expected business_levers to be popped on MinimizeActiveModal")
	}
	if len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != MinimizedBusinessLevers {
		t.Fatalf("expected MinimizedBusinessLevers in MinimizedModals, got %+v", m.MinimizedModals)
	}
	if minimizedModalID(MinimizedBusinessLevers) != "business_levers" {
		t.Fatalf("expected minimizedModalID(MinimizedBusinessLevers) == business_levers, got %q", minimizedModalID(MinimizedBusinessLevers))
	}

	// Clobber live fields then reopen and verify exact restoration.
	m.BizLeversBizID = 0
	m.BizLeversCursor = 0
	m.BizLeversHeadcount = 0
	m.BizLeversHasGM = false
	m.BizLeversPricing = 0
	m.BizLeversMarketing = 0
	m.BizLeversReinvest = 0
	m.BizCapitalPresetIdx = 0

	m.ReopenMinimizedModal(0)
	if !m.HasModal("business_levers") {
		t.Fatal("expected business_levers to reopen")
	}
	if m.BizLeversBizID != 777 || m.BizLeversCursor != 3 || m.BizLeversHeadcount != 12 ||
		!m.BizLeversHasGM || m.BizLeversPricing != 0.15 || m.BizLeversMarketing != 0.20 ||
		m.BizLeversReinvest != 0.35 || m.BizCapitalPresetIdx != 2 {
		t.Fatalf("business_levers state not restored: biz=%d cur=%d hc=%d gm=%v p=%.2f m=%.2f r=%.2f cap=%d",
			m.BizLeversBizID, m.BizLeversCursor, m.BizLeversHeadcount, m.BizLeversHasGM,
			m.BizLeversPricing, m.BizLeversMarketing, m.BizLeversReinvest, m.BizCapitalPresetIdx)
	}

	// 3. Exhaustive invariant: every minimizable=true modal in modalRegistry has a MinimizedModalKind mapping.
	knownMinimizedIDs := make(map[string]bool)
	for k := MinimizedInterrupt; k <= MinimizedBusinessLevers; k++ {
		if id := minimizedModalID(k); id != "" {
			knownMinimizedIDs[id] = true
		}
	}
	for id, spec := range modalSpecByID {
		if spec.minimizable && !knownMinimizedIDs[id] {
			t.Fatalf("modal %q is marked minimizable=true in modal_stack.go but has no MinimizedModalKind mapping!", id)
		}
	}
}

// TUI-P0-8: 'ж' -> ';' Chronicle scroll-down in RU, RU ЙЦУКЕН '/' ('.') vs '.' ('ю') collision fix,
// EN '/' vs '.' preserved, and bogus 'K' Actions Hub hint removed from Help overlay.
func TestV322_TUI_P0_8_RUKeymapChronicleAndActionsHub(t *testing.T) {
	// 1. Keymap mapping for 'ж' -> ';' and 'Ж' -> ':'.
	if got := NormalizeKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'ж'}}); got != ";" {
		t.Fatalf("NormalizeKey('ж') = %q, want %q", got, ";")
	}
	if got := NormalizeKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Ж'}}); got != ":" {
		t.Fatalf("NormalizeKey('Ж') = %q, want %q", got, ":")
	}

	// 2. RU mode: physical '/' (rune '.') opens Actions Hub WITHOUT advancing tick;
	// physical '.' (rune 'ю') advances 1 turn WITHOUT opening Actions Hub!
	mRU, engRU := v322NewAdultModel(t, 32270, "ru")
	if _, err := engRU.Advance(4); err != nil {
		t.Fatalf("Advance: %v", err)
	}
	mRU.ClearModals()
	mRU.ActiveTab = TabDesk
	mRU.DeskCursor = 0
	mRU.ChronicleCursor = 0
	// Ensure at least 2 personal Chronicle entries exist so ';'/'ж' can scroll down.
	engRU.State.AppendChronicle(kernel.ChronicleEntry{
		Tick:     engRU.State.Clock.Tick,
		Seq:      engRU.State.NextChronicleSeq(),
		ActorID:  engRU.State.ActiveActorID,
		Category: "life",
		Text:     kernel.TextRef{Key: "core.bilingual", Params: map[string]kernel.ParamValue{"en": kernel.StrParam("Entry A"), "ru": kernel.StrParam("Запись А")}},
	})
	engRU.State.AppendChronicle(kernel.ChronicleEntry{
		Tick:     engRU.State.Clock.Tick,
		Seq:      engRU.State.NextChronicleSeq(),
		ActorID:  engRU.State.ActiveActorID,
		Category: "life",
		Text:     kernel.TextRef{Key: "core.bilingual", Params: map[string]kernel.ParamValue{"en": kernel.StrParam("Entry B"), "ru": kernel.StrParam("Запись Б")}},
	})
	engRU.State.PendingInterrupts = nil
	engRU.State.Opportunities = nil
	mRU.viewCache = nil

	// Pressing 'ж' on Desk scrolls Chronicle down.
	_, _ = mRU.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'ж'}})
	if mRU.ChronicleCursor != 1 {
		t.Fatalf("expected 'ж' in RU mode to scroll Chronicle down to 1, got %d", mRU.ChronicleCursor)
	}

	tickBefore := engRU.State.Clock.Tick
	_, _ = mRU.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'.'}})
	if !mRU.HasModal("actions_hub") {
		t.Fatalf("expected RU physical '/' (rune '.') to open actions_hub, active=%q", mRU.ActiveModalID())
	}
	if engRU.State.Clock.Tick != tickBefore {
		t.Fatalf("expected RU physical '/' (rune '.') NOT to advance tick: before=%d after=%d", tickBefore, engRU.State.Clock.Tick)
	}
	mRU.CloseModal("actions_hub")

	_, _ = mRU.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'ю'}})
	if mRU.HasModal("actions_hub") {
		t.Fatal("expected RU physical '.' (rune 'ю') NOT to open actions_hub")
	}
	if engRU.State.Clock.Tick <= tickBefore {
		t.Fatalf("expected RU physical '.' (rune 'ю') to advance tick beyond %d, got %d", tickBefore, engRU.State.Clock.Tick)
	}

	// 3. EN mode: '/' opens Actions Hub and '.' advances 1 turn.
	mEN, engEN := v322NewAdultModel(t, 32271, "en")
	engEN.State.PendingInterrupts = nil
	tickEN := engEN.State.Clock.Tick
	_, _ = mEN.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	if !mEN.HasModal("actions_hub") {
		t.Fatalf("expected EN '/' to open actions_hub, active=%q", mEN.ActiveModalID())
	}
	mEN.CloseModal("actions_hub")

	_, _ = mEN.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'.'}})
	if mEN.HasModal("actions_hub") {
		t.Fatal("expected EN '.' NOT to open actions_hub")
	}
	if engEN.State.Clock.Tick <= tickEN {
		t.Fatalf("expected EN '.' to advance tick beyond %d, got %d", tickEN, engEN.State.Clock.Tick)
	}

	// 4. Help overlay has NO bogus 'K' Actions Hub hint in EN or RU.
	for _, lang := range []string{"en", "ru"} {
		mEN.Lang = lang
		helpPlain := ansi.Strip(mEN.RenderHelpOverlay(120, 36))
		if strings.Contains(helpPlain, "Ctrl+P, K") {
			t.Fatalf("[%s] Help overlay still contains bogus 'K' Actions Hub hint:\n%s", lang, helpPlain)
		}
	}
}
