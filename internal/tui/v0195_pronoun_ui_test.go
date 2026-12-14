package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func assertV0195FrameGeometry(t *testing.T, label, frame string, width, height int) {
	t.Helper()
	plain := ansi.Strip(frame)
	if strings.Contains(plain, "{{") || strings.Contains(plain, "[missing:") {
		t.Fatalf("%s contains unresolved template or missing key:\n%s", label, plain)
	}
	lines := strings.Split(plain, "\n")
	if len(lines) > height {
		t.Fatalf("%s height overflow: %d > %d", label, len(lines), height)
	}
	for i, ln := range lines {
		if w := ansi.StringWidth(ln); w > width {
			t.Fatalf("%s line %d width overflow: %d > %d (%q)", label, i+1, w, width, ln)
		}
	}
}

func TestV0195PronounPolicyUIIdentityAndSettingsModals(t *testing.T) {
	t.Parallel()

	// 1. NewModel inherits Options.PronounPolicy ("historical") onto active actor & spawn.
	eng, err := sim.NewPlayableModernEngine(19511, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 2_000_000, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := NewModel(eng, Options{
		Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36, PronounPolicy: "historical",
	})
	if m.PronounPolicy != "historical" {
		t.Fatalf("expected Model.PronounPolicy 'historical', got %q", m.PronounPolicy)
	}
	if ov := m.Engine.QueryIdentityOverview("en"); ov.PronounPolicy != "historical" {
		t.Fatalf("expected active actor PronounPolicy 'historical' from Options, got %+v", ov)
	}

	// Launch screen spawn preserves configured PronounPolicy on fresh character.
	mLaunch := NewModel(eng, Options{
		Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36, StartOnFork: true, PronounPolicy: "historical",
	})
	mLaunch.LaunchMode = modern.LaunchModeRandomBirth
	mLaunch.launchCharacterFromFork()
	mLaunch.Playing = false
	if ovSpawn := mLaunch.Engine.QueryIdentityOverview("en"); ovSpawn.PronounPolicy != "historical" {
		t.Fatalf("expected spawned character to inherit PronounPolicy 'historical', got %+v", ovSpawn)
	}

	// 2. IdentityModal Row 10 Left/Right instant toggle + EN/RU rendering + Enter Preview flow.
	m.OpenIdentityModal()
	m.IdentityModalCursor = 10
	_, _ = m.handleIdentityModalKey("right")
	if m.PronounPolicy != "current" || m.Engine.QueryIdentityOverview("en").PronounPolicy != "current" {
		t.Fatalf("expected Right on IdentityModal row 10 to toggle to 'current', got model=%q ov=%q",
			m.PronounPolicy, m.Engine.QueryIdentityOverview("en").PronounPolicy)
	}
	if frameEN := ansi.Strip(m.RenderIdentityModal(120, 36)); !strings.Contains(frameEN, "< Current Identity >") {
		t.Fatalf("expected IdentityModal EN to show '< Current Identity >':\n%s", frameEN)
	}

	_, _ = m.handleIdentityModalKey("left")
	if m.PronounPolicy != "historical" || m.Engine.QueryIdentityOverview("en").PronounPolicy != "historical" {
		t.Fatalf("expected Left on IdentityModal row 10 to toggle to 'historical', got model=%q ov=%q",
			m.PronounPolicy, m.Engine.QueryIdentityOverview("en").PronounPolicy)
	}
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		m.Lang = "en"
		frameEN := m.RenderIdentityModal(vp[0], vp[1])
		assertV0195FrameGeometry(t, "IdentityModal_EN", frameEN, vp[0], vp[1])
		if !strings.Contains(ansi.Strip(frameEN), "< Historical Per-Tick >") {
			t.Fatalf("expected EN '< Historical Per-Tick >' at %dx%d:\n%s", vp[0], vp[1], ansi.Strip(frameEN))
		}
		m.Lang = "ru"
		frameRU := m.RenderIdentityModal(vp[0], vp[1])
		assertV0195FrameGeometry(t, "IdentityModal_RU", frameRU, vp[0], vp[1])
		if !strings.Contains(ansi.Strip(frameRU), "< По эпохам (истор.) >") {
			t.Fatalf("expected RU '< По эпохам (истор.) >' at %dx%d:\n%s", vp[0], vp[1], ansi.Strip(frameRU))
		}
	}
	m.Lang = "en"

	// Enter on Row 10 opens Preview for CmdSetPronounPolicy and confirm syncs state.
	if enT, ruT := humanCommandTitle(sim.CmdSetPronounPolicy, false), humanCommandTitle(sim.CmdSetPronounPolicy, true); enT == "" || ruT == "" || enT == sim.CmdSetPronounPolicy || ruT == enT {
		t.Fatalf("unexpected humanCommandTitle for CmdSetPronounPolicy: en=%q ru=%q", enT, ruT)
	}
	_, _ = m.handleIdentityModalKey("enter")
	if m.PendingCmd == nil || m.PendingCmd.Type != sim.CmdSetPronounPolicy {
		t.Fatalf("expected Enter on IdentityModal row 10 to queue CmdSetPronounPolicy, got %+v", m.PendingCmd)
	}
	m.confirmPendingPreview()
	if m.PronounPolicy != "current" || m.Engine.QueryIdentityOverview("en").PronounPolicy != "current" {
		t.Fatalf("expected confirmed CmdSetPronounPolicy to toggle to 'current', got model=%q ov=%q",
			m.PronounPolicy, m.Engine.QueryIdentityOverview("en").PronounPolicy)
	}
	m.ShowIdentityModal = false

	// 3. SettingsModal Row 13 Left/Right toggle, Config snapshot sync, and 80x24/120x36 EN/RU layout.
	m.OpenSettingsModal()
	m.SettingsCursor = 13
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if m.PronounPolicy != "historical" || m.buildConfigSnapshot().PronounPolicy != "historical" || m.Engine.QueryIdentityOverview("en").PronounPolicy != "historical" {
		t.Fatalf("expected SettingsModal Row 13 Right to set 'historical' across Model/Config/Engine, got m=%q cfg=%q ov=%q",
			m.PronounPolicy, m.buildConfigSnapshot().PronounPolicy, m.Engine.QueryIdentityOverview("en").PronounPolicy)
	}
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		m.Lang = "en"
		sEN := m.RenderSettingsModal(vp[0], vp[1])
		assertV0195FrameGeometry(t, "SettingsModal_EN", sEN, vp[0], vp[1])
		if !strings.Contains(ansi.Strip(sEN), "Chronicle Pronouns") {
			t.Fatalf("expected 'Chronicle Pronouns' visible at %dx%d:\n%s", vp[0], vp[1], ansi.Strip(sEN))
		}
		m.Lang = "ru"
		sRU := m.RenderSettingsModal(vp[0], vp[1])
		assertV0195FrameGeometry(t, "SettingsModal_RU", sRU, vp[0], vp[1])
		if !strings.Contains(ansi.Strip(sRU), "Местоимения в хронике") {
			t.Fatalf("expected 'Местоимения в хронике' visible at %dx%d:\n%s", vp[0], vp[1], ansi.Strip(sRU))
		}
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	if m.PronounPolicy != "current" {
		t.Fatalf("expected SettingsModal Row 13 Left to toggle back to 'current', got %q", m.PronounPolicy)
	}
}

func TestV0195CrimeBribeJournalGraphRUAndPronouns(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(19512, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 3_000_000, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if _, err := eng.Advance(1); err != nil {
		t.Fatalf("Advance(1): %v", err)
	}
	ws := eng.State
	retTick := ws.Clock.Tick
	ws.AppendChronicle(kernel.ChronicleEntry{
		Tick:     retTick,
		Seq:      ws.NextEventSeq(),
		ActorID:  ws.ActiveActorID,
		Category: "career",
		Text:     kernel.NewTextRef("modern.chron.retired", map[string]kernel.ParamValue{"Age": kernel.IntParam(65)}),
	})
	ws.PendingInterrupts = nil
	if _, err := eng.Advance(1); err != nil {
		t.Fatalf("Advance(1) second: %v", err)
	}
	rawTr, _ := sim.MarshalPayload(sim.TransitionStepPayload{Step: "social", TargetGender: modern.GenderWoman})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTransitionStep, Payload: rawTr}); err != nil {
		t.Fatalf("CmdTransitionStep: %v", err)
	}

	m := NewModel(eng, Options{Lang: "ru", ForceColorUnicode: true, Width: 120, Height: 36})

	// 1. CrimeModal Syndicate tab renders modern.bribe.* cleanly with zero modern.bribe_role leaks.
	m.OpenCrimeModal()
	m.CrimeTab = 1
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			frame := m.RenderCrimeModal(vp[0], vp[1])
			assertV0195FrameGeometry(t, "CrimeSyndicate_"+lang, frame, vp[0], vp[1])
			if strings.Contains(ansi.Strip(frame), "bribe_role") {
				t.Fatalf("CrimeModal leaked raw bribe_role key (%s):\n%s", lang, ansi.Strip(frame))
			}
		}
	}
	m.ShowCrimeModal = false

	// 2. JournalGraphModal in RU displays localized "(N кв.)" date and switches pronouns across current/historical.
	m.Lang = "ru"
	m.OpenJournalGraph()
	ch := eng.QueryCharacter("ru")
	var foundHist, foundCur, foundQuarter bool
	for cur := 0; cur < len(ch.JournalHistory); cur++ {
		m.GraphCursor = cur
		m.applyPronounPolicyToActor("historical")
		gHist := ansi.Strip(m.RenderJournalGraphModal(120, 36))
		assertV0195FrameGeometry(t, "JournalGraph_Hist", gHist, 120, 36)
		if strings.Contains(gHist, "кв.)") {
			foundQuarter = true
		}
		if strings.Contains(gHist, "Вышел на пенсию в 65 лет") {
			foundHist = true
			m.applyPronounPolicyToActor("current")
			gCur := ansi.Strip(m.RenderJournalGraphModal(120, 36))
			if strings.Contains(gCur, "Вышла на пенсию в 65 лет") {
				foundCur = true
			}
		}
	}
	if !foundQuarter || !foundHist || !foundCur {
		t.Fatalf("JournalGraphModal RU check failed: quarter=%v hist=%v cur=%v", foundQuarter, foundHist, foundCur)
	}
}
