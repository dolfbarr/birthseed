package tui_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func buildRichBookTestModel(t *testing.T, lang string) (*tui.Model, []kernel.ChronicleEntry) {
	t.Helper()

	eng, err := sim.NewPlayableModernEngine(18186, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "RUS",
		CityDefID:         "modern:city:moscow",
		StartingAge:       62,
		BiologicalSex:     modern.BioSexFemale,
		GenderIdentity:    modern.GenderWoman,
		StartingCashUSD:   12_000_000,
		StartingEducation: 88,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.NameRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
		"en": kernel.StrParam("Anna Sokolova"),
		"ru": kernel.StrParam("Анна Соколова"),
	})
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.FullNameEN = "Anna Sokolova"
	pc.FullNameRU = "Анна Соколова"
	pc.CulturePoolID = "east_slavic"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	bi := func(enVal, ruVal string) kernel.ParamValue {
		return kernel.RefParam(kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(enVal),
			"ru": kernel.StrParam(ruVal),
		}))
	}
	entries := []kernel.ChronicleEntry{
		{Tick: 0, Seq: ws.NextChronicleSeq(), ActorID: actor.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.born", map[string]kernel.ParamValue{"City": bi("Moscow", "Москва"), "Country": bi("Russia", "Россия")})},
		{Tick: 72, Seq: ws.NextChronicleSeq(), ActorID: actor.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.started_school", map[string]kernel.ParamValue{"City": bi("Moscow", "Москва")})},
		{Tick: 216, Seq: ws.NextChronicleSeq(), ActorID: actor.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.came_of_age", map[string]kernel.ParamValue{"Age": kernel.IntParam(18)})},
		{Tick: 264, Seq: ws.NextChronicleSeq(), ActorID: actor.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.degree_graduated", map[string]kernel.ParamValue{"Degree": bi("MSc Computer Science", "магистра информатики")})},
		{Tick: 288, Seq: ws.NextChronicleSeq(), ActorID: actor.ID, Category: "career", Text: kernel.NewTextRef("modern.chron.hired", map[string]kernel.ParamValue{"Role": bi("Systems Architect", "системный архитектор"), "Remote": bi("hybrid", "гибрид")})},
		{Tick: 348, Seq: ws.NextChronicleSeq(), ActorID: actor.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.relocated", map[string]kernel.ParamValue{"City": bi("Frankfurt", "Франкфурт"), "Country": bi("Germany", "Германия")})},
		{Tick: 396, Seq: ws.NextChronicleSeq(), ActorID: actor.ID, Category: "social", Text: kernel.NewTextRef("modern.chron.married", map[string]kernel.ParamValue{"Target": bi("Svetlana Ivanova", "Светлана Иванова")})},
		{Tick: 420, Seq: ws.NextChronicleSeq(), ActorID: actor.ID, Category: "social", Text: kernel.NewTextRef("modern.chron.child_born", map[string]kernel.ParamValue{"Child": bi("Daria Sokolova", "Дарья Соколова")})},
		{Tick: 744, Seq: ws.NextChronicleSeq(), ActorID: actor.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.retired", map[string]kernel.ParamValue{"Age": kernel.IntParam(62)})},
	}
	ws.Chronicle = append(ws.Chronicle, entries...)
	ws.Clock.Tick = 744

	m := tui.NewModel(eng, tui.Options{Lang: lang, ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabDesk
	m.BookSaveDir = t.TempDir()
	return m, entries
}

func TestV0181BookToggleHeaderMouseAndDeskChapterNav(t *testing.T) {
	t.Parallel()

	m, _ := buildRichBookTestModel(t, "en")

	// 1. Toggle Book Mode with 'b' and Cyrillic 'и'.
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	if !m.ShowBookMode {
		t.Fatal("expected 'b' in Desk to toggle ShowBookMode on")
	}
	bookFrame := ansi.Strip(m.RenderFrame())
	if !strings.Contains(bookFrame, "Life Book") || !strings.Contains(bookFrame, "Chapter") {
		t.Fatalf("expected Life Book chapter view in Desk:\n%s", bookFrame)
	}

	// Chapter navigation via right/left arrows in Desk Book Mode.
	lastIdx := m.BookChapterIdx
	m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	if lastIdx > 0 && m.BookChapterIdx != lastIdx-1 {
		t.Fatalf("expected left arrow to move from chapter %d to %d, got %d", lastIdx, lastIdx-1, m.BookChapterIdx)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if m.BookChapterIdx != lastIdx {
		t.Fatalf("expected right arrow to return to chapter %d, got %d", lastIdx, m.BookChapterIdx)
	}

	// Toggle off via Cyrillic 'и' (ЙЦУКЕН 'b').
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'и'}})
	if m.ShowBookMode {
		t.Fatal("expected Cyrillic 'и' to toggle ShowBookMode off")
	}

	// 2. Verify non-overlapping Desk header hit rects at 120x36 (clicking Book button must NOT open Journal Graph!).
	lines := strings.Split(ansi.Strip(m.RenderFrame()), "\n")
	bookX, bookY := -1, -1
	graphX, graphY := -1, -1
	for y, ln := range lines {
		if idx := strings.Index(ln, "[Log | Book"); idx >= 0 {
			bookY = y
			bookX = ansi.StringWidth(ln[:idx]) + 2
		}
		if idx := strings.Index(ln, "[Progress Graph"); idx >= 0 {
			graphY = y
			graphX = ansi.StringWidth(ln[:idx]) + 2
		}
	}
	if bookX < 0 || graphX < 0 {
		t.Fatalf("could not locate Book/Graph header buttons in Desk frame:\n%s", strings.Join(lines, "\n"))
	}
	m.Update(tea.MouseMsg{X: bookX, Y: bookY, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if !m.ShowBookMode || m.HasModal("journal_graph") {
		t.Fatalf("clicking Book button failed isolation: ShowBookMode=%v ShowJournalGraph=%v", m.ShowBookMode, m.HasModal("journal_graph"))
	}
	m.Update(tea.MouseMsg{X: graphX, Y: graphY, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if !m.HasModal("journal_graph") {
		t.Fatalf("expected clicking Graph button at (%d,%d) to open Journal Graph", graphX, graphY)
	}
	m.CloseModal("journal_graph")
}

func TestV0181MemoirReaderViewportsSaveAndEndScreen(t *testing.T) {
	t.Parallel()

	m, _ := buildRichBookTestModel(t, "en")

	// Open Memoir Reader from Desk Book Mode using Tab.
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if !m.HasModal("memoir") {
		t.Fatal("expected Tab in Desk Book Mode to open Memoir Reader")
	}

	// Verify 120x36, 100x30, 80x24 across EN & RU adhere strictly to terminal dimensions & zero missing markers.
	sizes := [][2]int{{120, 36}, {100, 30}, {80, 24}}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, sz := range sizes {
			w, h := sz[0], sz[1]
			m.Update(tea.WindowSizeMsg{Width: w, Height: h})
			frame := m.RenderFrame()
			plain := ansi.Strip(frame)
			if i18n.HasUnresolvedMarkers(plain) {
				t.Fatalf("unresolved template marker in MemoirReader %s %dx%d:\n%s", lang, w, h, plain)
			}
			frameLines := strings.Split(plain, "\n")
			if len(frameLines) > h {
				t.Fatalf("MemoirReader %s %dx%d overflowed height: got %d", lang, w, h, len(frameLines))
			}
			for li, fl := range frameLines {
				if cw := ansi.StringWidth(fl); cw > w {
					t.Fatalf("MemoirReader %s %dx%d line %d width %d > %d: %q", lang, w, h, li, cw, w, fl)
				}
			}
			if !strings.Contains(plain, "BIRTHSEED") {
				t.Fatalf("expected BIRTHSEED modal header in %s %dx%d", lang, w, h)
			}
		}
	}

	// Exercise chapter switching, scrolling, and Save Biography [S] into BookSaveDir.
	m.Lang = "en"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}}) // switches RU
	if m.Lang != "ru" {
		t.Fatal("expected 'l' inside Memoir Reader to toggle RU")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	savedEntries, err := os.ReadDir(m.BookSaveDir)
	if err != nil || len(savedEntries) != 1 || !strings.HasSuffix(savedEntries[0].Name(), ".md") {
		t.Fatalf("expected atomic .md biography saved in %s, entries=%+v err=%v", m.BookSaveDir, savedEntries, err)
	}
	savedRaw, _ := os.ReadFile(filepath.Join(m.BookSaveDir, savedEntries[0].Name()))
	if !strings.Contains(string(savedRaw), "## Глава") {
		t.Fatalf("expected RU Markdown chapter headings in saved bio:\n%s", string(savedRaw))
	}

	// Close Memoir Reader with Esc, open EndScreen, verify [B] opens Memoir Reader.
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("memoir") {
		t.Fatal("expected Esc to close Memoir Reader")
	}
	m.OpenModal("end_screen")
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	if !m.HasModal("memoir") {
		t.Fatal("expected [B] on EndScreen to open Memoir Reader")
	}
}
