package tui_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/config"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestV2232LaunchStudioEraPresetsAttributesAndChallengeCode(t *testing.T) {
	eng, err := sim.NewModernEngine(223201, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	m := tui.NewModel(eng, tui.Options{
		Lang:        "en",
		Width:       120,
		Height:      36,
		StartOnFork: true,
		ConfigPath:  cfgPath,
	})

	// 1. Birth Era selector on Random Birth ('e') and Sandbox ('F3').
	if sim.NormalizeBirthEra(m.LaunchBirthEra) != sim.BirthEra2026 {
		t.Fatalf("expected default BirthEra 2026, got %q", m.LaunchBirthEra)
	}
	m.Update(keyRune('e'))
	if m.LaunchBirthEra != sim.BirthEra2000 {
		t.Fatalf("expected BirthEra 2000 after 'e', got %q", m.LaunchBirthEra)
	}

	// Switch to Sandbox Custom Birth ('2').
	m.Update(keyRune('2'))
	if m.LaunchMode != sim.LaunchModeCustomBirth {
		t.Fatalf("expected LaunchMode custom_birth, got %q", m.LaunchMode)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyF3})
	if m.LaunchBirthEra != sim.BirthEra1980 {
		t.Fatalf("expected BirthEra 1980 after F3, got %q", m.LaunchBirthEra)
	}

	// 2. Innate Attribute Point-Buy (55) and Sandbox (1-20).
	m.Update(tea.KeyMsg{Type: tea.KeyF4})
	if m.LaunchStudioMode != "custom" {
		t.Fatalf("expected LaunchStudioMode custom (Point-Buy 55), got %q", m.LaunchStudioMode)
	}
	if m.LaunchInnateIntellect != 10 {
		t.Fatalf("expected default InnateIntellect=10, got %d", m.LaunchInnateIntellect)
	}
	// Raise INT by 6 -> capped at +5 (15) because total sum cannot exceed 55 (15+10+10+10+10=55).
	for i := 0; i < 6; i++ {
		m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	}
	if m.LaunchInnateIntellect != 15 {
		t.Fatalf("expected Point-Buy cap to stop INT at 15 (sum 55), got %d", m.LaunchInnateIntellect)
	}
	// Move cursor right to PHY and decrement to 9.
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	if m.LaunchInnatePhysique != 9 {
		t.Fatalf("expected PHY=9 after PgDown, got %d", m.LaunchInnatePhysique)
	}
	// Switch to Sandbox 1-20 mode where sum > 55 is allowed.
	m.Update(tea.KeyMsg{Type: tea.KeyF4})
	if m.LaunchStudioMode != "sandbox" {
		t.Fatalf("expected LaunchStudioMode sandbox, got %q", m.LaunchStudioMode)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyLeft}) // back to INT (15)
	for i := 0; i < 5; i++ {
		m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	}
	if m.LaunchInnateIntellect != 20 {
		t.Fatalf("expected Sandbox mode to allow INT=20, got %d", m.LaunchInnateIntellect)
	}

	// 3. Saved Character Presets: Save (F7), verify persisted in config.yaml, modify state, Cycle/Load (F6), Delete (F8).
	m.LaunchGender = sim.GenderWoman
	m.LaunchFamilyClass = sim.FamilyClassAffluent
	m.Update(tea.KeyMsg{Type: tea.KeyF7})
	if len(m.LaunchPresets) != 1 {
		t.Fatalf("expected 1 saved preset after F7, got %d", len(m.LaunchPresets))
	}
	loadedCfg, _, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if len(loadedCfg.CharacterPresets) != 1 || loadedCfg.CharacterPresets[0].BirthEra != sim.BirthEra1980 {
		t.Fatalf("expected persisted preset with BirthEra=1980, got %+v", loadedCfg.CharacterPresets)
	}

	// Mutate fields, then load preset back via F6.
	m.LaunchBirthEra = sim.BirthEra2026
	m.LaunchStudioMode = ""
	m.LaunchGender = ""
	m.Update(tea.KeyMsg{Type: tea.KeyF6})
	if m.LaunchBirthEra != sim.BirthEra1980 || m.LaunchStudioMode != "sandbox" || m.LaunchInnateIntellect != 20 {
		t.Fatalf("expected F6 to restore preset (era=%q mode=%q int=%d)", m.LaunchBirthEra, m.LaunchStudioMode, m.LaunchInnateIntellect)
	}

	// Layout check across viewports & languages with Sandbox attrs visible.
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Width, m.Height = vp[0], vp[1]
			frame := m.RenderLaunchFork(vp[0], vp[1])
			assertFrameGeometry(t, "launch_studio_attrs/"+lang, frame, vp[0], vp[1])
		}
	}
	m.Lang = "en"
	m.Width, m.Height = 120, 36

	// Delete preset via F8 and verify persistence.
	m.Update(tea.KeyMsg{Type: tea.KeyF8})
	if len(m.LaunchPresets) != 0 {
		t.Fatalf("expected 0 presets after F8 delete, got %d", len(m.LaunchPresets))
	}
	loadedCfg2, _, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("config.Load after delete: %v", err)
	}
	if len(loadedCfg2.CharacterPresets) != 0 {
		t.Fatalf("expected 0 persisted presets after delete, got %d", len(loadedCfg2.CharacterPresets))
	}

	// 4. Manual BS25-... Challenge Code input in Launch Sandbox (F5).
	spec := sim.ChallengeSpec{
		Version:     1,
		Seed:        99887766,
		BirthRegion: sim.BirthRegionEurope,
		Ironman:     true,
	}
	validCode := sim.EncodeChallengeCode(spec)
	m.Update(tea.KeyMsg{Type: tea.KeyF5})
	if !m.LaunchChallengeInputActive {
		t.Fatal("expected F5 to activate LaunchChallengeInputActive")
	}
	// Layout check while typing Challenge Code across viewports.
	for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
		frame := m.RenderLaunchFork(vp[0], vp[1])
		assertFrameGeometry(t, "launch_challenge_input", frame, vp[0], vp[1])
	}
	// Type invalid code first -> should fail cleanly.
	for _, r := range "BS25-BAD" {
		m.Update(keyRune(r))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.Seed == spec.Seed {
		t.Fatal("invalid BS25 code must not overwrite Seed")
	}
	// Clear via backspace and type valid code.
	for i := 0; i < 12; i++ {
		m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	}
	for _, r := range validCode {
		m.Update(keyRune(r))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.LaunchChallengeInputActive {
		t.Fatal("expected valid challenge code Enter to exit input mode")
	}
	if m.Seed != spec.Seed || !m.LaunchIronman || m.LaunchBirthRegion != sim.BirthRegionEurope {
		t.Fatalf("expected challenge spec applied (seed=%d im=%v reg=%q)", m.Seed, m.LaunchIronman, m.LaunchBirthRegion)
	}

	// Spawn character in 1980 era and verify calendar StartYear.
	m.LaunchMode = sim.LaunchModeCustomBirth
	m.LaunchBirthEra = sim.BirthEra1980
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.Engine.State.ActiveActorID == 0 {
		t.Fatal("expected spawned character after Launch Enter")
	}
	if m.Engine.State.Clock.Calendar.StartYear != 1980 {
		t.Fatalf("expected spawned world StartYear=1980, got %d", m.Engine.State.Clock.Calendar.StartYear)
	}
}

func TestV2232HallOfFameTrophyWallAndCompareLives(t *testing.T) {
	ctx := context.Background()
	archive, err := sim.OpenTimelineArchive(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = archive.Close() }()

	opts := sim.DefaultLaunchOptions()
	opts.QuickStartPreset = sim.QuickStartAge25
	eng, err := sim.NewPlayableModernEngine(223202, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.AttachTimelineArchive(archive, "life-1")

	recA := sim.HallOfFameRecord{
		ID:                "hof-a",
		TimelineID:        "tl-a",
		ActorEntityID:     101,
		FullNameEN:        "Elena Rostova",
		FullNameRU:        "Елена Ростова",
		BirthCountryISO3:  "DEU",
		FinalCountryISO3:  "CHE",
		BirthYear:         1990,
		EndYear:           2074,
		AgeYears:          84,
		PeakNetWorthUSD:   450_000_00,
		FinalNetWorthUSD:  390_000_00,
		DynastyGeneration: 2,
		ChildrenCount:     3,
		CountriesLived:    4,
		BusinessesFounded: 2,
		TotalCharityUSD:   25_000_00,
		Outcome:           "deceased",
	}
	recB := sim.HallOfFameRecord{
		ID:                "hof-b",
		TimelineID:        "tl-b",
		ActorEntityID:     102,
		FullNameEN:        "Kenji Sato",
		FullNameRU:        "Кэндзи Сато",
		BirthCountryISO3:  "JPN",
		FinalCountryISO3:  "JPN",
		BirthYear:         1985,
		EndYear:           2057,
		AgeYears:          72,
		PeakNetWorthUSD:   120_000_00,
		FinalNetWorthUSD:  95_000_00,
		DynastyGeneration: 1,
		ChildrenCount:     1,
		CountriesLived:    1,
		BusinessesFounded: 0,
		TotalCharityUSD:   5_000_00,
		Outcome:           "retired",
	}
	if err := archive.UpsertHallOfFame(ctx, recA); err != nil {
		t.Fatalf("UpsertHallOfFame(A): %v", err)
	}
	if err := archive.UpsertHallOfFame(ctx, recB); err != nil {
		t.Fatalf("UpsertHallOfFame(B): %v", err)
	}

	m := tui.NewModel(eng, tui.Options{
		Lang:          "en",
		Width:         120,
		Height:        36,
		TimelineStore: archive,
	})
	m.OpenHallOfFameModal()

	// Tab 0 -> Ledger
	if m.HOFTab != 0 || len(m.HOFEntries) != 2 {
		t.Fatalf("expected HOFTab=0 with 2 entries, got tab=%d entries=%d", m.HOFTab, len(m.HOFEntries))
	}

	// Tab 1 -> Cross-Life Trophy Wall
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HOFTab != 1 {
		t.Fatalf("expected Tab to switch to Trophy Wall (1), got %d", m.HOFTab)
	}
	twFrame := ansi.Strip(m.RenderHallOfFameModal(120, 36))
	if !strings.Contains(twFrame, "Trophy Wall") || !strings.Contains(twFrame, "Unlocked:") {
		t.Fatalf("expected Trophy Wall header and unlocked count in render:\n%s", twFrame)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})

	// Tab 2 -> Side-by-Side Life Comparison
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HOFTab != 2 {
		t.Fatalf("expected Tab to switch to Compare Lives (2), got %d", m.HOFTab)
	}
	cmpFrame := ansi.Strip(m.RenderHallOfFameModal(120, 36))
	if !strings.Contains(cmpFrame, "Elena Rostova") || !strings.Contains(cmpFrame, "Kenji Sato") || !strings.Contains(cmpFrame, "Peak Net Worth") {
		t.Fatalf("expected side-by-side comparison of Elena Rostova & Kenji Sato:\n%s", cmpFrame)
	}
	// Cycle Life A / B
	m.Update(keyRune('a'))
	m.Update(keyRune('b'))

	// Layout matrix across EN/RU and 120x36, 100x30, 80x24 for all 3 HOF tabs.
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for tab := 0; tab < 3; tab++ {
			m.HOFTab = tab
			for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
				frame := m.RenderHallOfFameModal(vp[0], vp[1])
				assertFrameGeometry(t, "hof_tab/"+lang, frame, vp[0], vp[1])
			}
		}
	}
}

func TestV2232ChronicleStarAndPersonalMemoirNote(t *testing.T) {
	opts := sim.DefaultLaunchOptions()
	opts.QuickStartPreset = sim.QuickStartAge25
	eng, err := sim.NewPlayableModernEngine(223203, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.StepOneMonth()
	eng.State.PendingInterrupts = nil
	m.ClearModals()
	m.StepOneMonth()
	eng.State.PendingInterrupts = nil
	m.ClearModals()

	// 1. Star selected chronicle entry via '*' hotkey.
	m.Update(keyRune('*'))
	ov := eng.WireOverview("en", m.ActiveTimelineID)
	if len(ov.StarredChronicleSeqs) != 1 {
		t.Fatalf("expected 1 starred chronicle entry after '*', got %v", ov.StarredChronicleSeqs)
	}
	deskFrame := ansi.Strip(m.View())
	if !strings.Contains(deskFrame, "★") {
		t.Fatalf("expected starred icon '★' in Desk chronicle feed")
	}

	// Unstar via second '*'.
	m.Update(keyRune('*'))
	ov2 := eng.WireOverview("en", m.ActiveTimelineID)
	if len(ov2.StarredChronicleSeqs) != 0 {
		t.Fatalf("expected 0 starred chronicle entries after second '*', got %v", ov2.StarredChronicleSeqs)
	}

	// 2. Inline Personal Memoir Note prompt on Desk ('m' -> type -> Enter).
	m.Update(keyRune('m'))
	if !m.NotePromptActive {
		t.Fatal("expected 'm' to open inline NotePromptActive")
	}
	for _, r := range "First big turning point!" {
		if r == ' ' {
			m.Update(tea.KeyMsg{Type: tea.KeySpace})
		} else {
			m.Update(keyRune(r))
		}
	}
	// Verify layout safety with inline note prompt visible across viewports & EN/RU.
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Width, m.Height = vp[0], vp[1]
			assertFrameGeometry(t, "desk_note_prompt/"+lang, m.View(), vp[0], vp[1])
		}
	}
	m.Lang = "en"
	m.Width, m.Height = 120, 36

	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.NotePromptActive {
		t.Fatal("expected Enter to close NotePromptActive")
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !ok || len(pc.PlayerNotes) != 1 || pc.PlayerNotes[0].Text != "First big turning point!" {
		t.Fatalf("expected saved journal note in PersonComponent, got %+v", pc.PlayerNotes)
	}

	// 3. Inline Personal Memoir Note inside Memoir Reader modal.
	m.OpenMemoirReader()
	m.Update(keyRune('m'))
	if !m.NotePromptActive {
		t.Fatal("expected 'm' inside Memoir Reader to activate NotePromptActive")
	}
	for _, r := range "Заметка в мемуарах" {
		if r == ' ' {
			m.Update(tea.KeyMsg{Type: tea.KeySpace})
		} else {
			m.Update(keyRune(r))
		}
	}
	assertFrameGeometry(t, "memoir_note_prompt", m.RenderMemoirReaderModal(120, 36), 120, 36)
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pc2.PlayerNotes) != 2 || pc2.PlayerNotes[1].Text != "Заметка в мемуарах" {
		t.Fatalf("expected 2nd Russian note saved from Memoir Reader, got %+v", pc2.PlayerNotes)
	}
}

func TestV2232EndScreenBirthCohortReflectionAndLayout(t *testing.T) {
	opts := sim.DefaultLaunchOptions()
	opts.QuickStartPreset = sim.QuickStartAge50
	eng, err := sim.NewPlayableModernEngine(223204, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	actor.Alive = false
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 78
	pc.ChildhoodDreamTrack = "medicine"
	pc.ChildhoodDreamFulfilled = false
	pc.CustomEpitaph = "Lived with quiet curiosity"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	rf := eng.QueryLifeReflection("en")
	if rf.BirthCountryISO3 == "" || len(rf.Metrics) == 0 {
		t.Fatalf("expected non-empty BirthCohortReflection metrics, got %+v", rf)
	}

	frameEN := ansi.Strip(m.RenderEndScreen(120, 36))
	if !strings.Contains(frameEN, rf.BirthCountryISO3) {
		t.Fatalf("expected BirthCountryISO3 %q on EndScreen:\n%s", rf.BirthCountryISO3, frameEN)
	}
	if !strings.Contains(frameEN, rf.Metrics[0].Label) {
		t.Fatalf("expected cohort reflection metric %q on EndScreen:\n%s", rf.Metrics[0].Label, frameEN)
	}
	if len(rf.UnachievedDreams) > 0 && !strings.Contains(frameEN, "Unachieved:") {
		t.Fatalf("expected Unachieved dreams label on EndScreen:\n%s", frameEN)
	}
	if len(rf.Farewells) > 0 && !strings.Contains(frameEN, "Farewells:") {
		t.Fatalf("expected Farewells label on EndScreen:\n%s", frameEN)
	}

	// Verify strict layout geometry across EN/RU and 120x36, 100x30, 80x24.
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			frame := m.RenderEndScreen(vp[0], vp[1])
			assertFrameGeometry(t, "endscreen_cohort/"+lang, frame, vp[0], vp[1])
		}
	}
}
