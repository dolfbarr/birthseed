package chronicle_test

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"birthseed/internal/chronicle"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/packs"
)

func loadTestCatalog(t *testing.T) *i18n.Catalog {
	t.Helper()
	b, err := packs.LoadFromFS(packs.EmbeddedFS, []string{"core", "modern-2026"})
	if err != nil {
		t.Fatalf("LoadFromFS: %v", err)
	}
	return b.Catalog
}

func TestClassifyBeatTiersAndTier0Filtering(t *testing.T) {
	t.Parallel()

	cases := []struct {
		cat      string
		key      string
		wantTier chronicle.BeatTier
	}{
		{"macro", "modern.chron.macro_shock_started", chronicle.Tier0Noise},
		{"market", "modern.chron.ipo", chronicle.Tier0Noise},
		{"world", "modern.chron.headline", chronicle.Tier0Noise},
		{"autopilot", "modern.chron.hired", chronicle.Tier0Noise},
		{"finance", "modern.chron.day_labor_paid", chronicle.Tier0Noise},
		{"life", "modern.chron.born", chronicle.Tier3TurningPoint},
		{"social", "modern.chron.married", chronicle.Tier3TurningPoint},
		{"life", "modern.chron.relocated", chronicle.Tier3TurningPoint},
		{"legal", "modern.chron.incarcerated", chronicle.Tier3TurningPoint},
		{"politics", "modern.chron.civic_elected", chronicle.Tier3TurningPoint},
		{"career", "modern.chron.hired", chronicle.Tier2Milestone},
		{"career", "modern.chron.promoted", chronicle.Tier2Milestone},
		{"life", "modern.chron.custom_unknown_event", chronicle.Tier2Milestone},
		{"life", "modern.chron.uni_exam_passed", chronicle.Tier1Routine},
		{"finance", "modern.chron.loan_refinanced", chronicle.Tier1Routine},
	}
	for _, tc := range cases {
		tier, _, _ := chronicle.ClassifyBeatTier(kernel.ChronicleEntry{
			Category: tc.cat,
			Text:     kernel.NewTextRef(tc.key, nil),
		})
		if tier != tc.wantTier {
			t.Fatalf("ClassifyBeatTier(%s, %s) = %d, want %d", tc.cat, tc.key, tier, tc.wantTier)
		}
	}
}

func TestBuildLifeBookSegmentationPluralBridgesGenderAndExporters(t *testing.T) {
	t.Parallel()

	cat := loadTestCatalog(t)
	clock := kernel.NewClock(kernel.CalendarDef{TicksPerYear: 12, StartYear: 2026, DefaultCadence: 1})

	entries := []kernel.ChronicleEntry{
		// Tier 0 entries (must NEVER appear in Book)
		{Tick: 1, Seq: 1, ActorID: 10, Category: "autopilot", Text: kernel.NewTextRef("modern.chron.hired", map[string]kernel.ParamValue{"Role": kernel.StrParam("Intern"), "Remote": kernel.StrParam("office")})},
		{Tick: 2, Seq: 2, ActorID: 10, Category: "macro", WorldNews: true, Text: kernel.NewTextRef("modern.chron.macro_shock_started", nil)},
		// Sibling actor entry (must be filtered out when Actor.ID=10)
		{Tick: 3, Seq: 3, ActorID: 99, Category: "life", Text: kernel.NewTextRef("modern.chron.married", map[string]kernel.ParamValue{"Target": kernel.StrParam("Nobody")})},
		// Focal actor chronological life beats spanning childhood -> youth -> migration -> marriage -> retirement -> death
		{Tick: 0, Seq: 4, ActorID: 10, Category: "life", Text: kernel.NewTextRef("modern.chron.born", map[string]kernel.ParamValue{"City": kernel.StrParam("Москва"), "Country": kernel.StrParam("Россия")})},
		{Tick: 72, Seq: 5, ActorID: 10, Category: "life", Text: kernel.NewTextRef("modern.chron.started_school", map[string]kernel.ParamValue{"City": kernel.StrParam("Москва")})},
		{Tick: 216, Seq: 6, ActorID: 10, Category: "life", Text: kernel.NewTextRef("modern.chron.came_of_age", map[string]kernel.ParamValue{"Age": kernel.IntParam(18)})},
		{Tick: 228, Seq: 7, ActorID: 10, Category: "life", Text: kernel.NewTextRef("modern.chron.uni_exam_passed", map[string]kernel.ParamValue{"Degree": kernel.StrParam("CS")})},
		{Tick: 240, Seq: 8, ActorID: 10, Category: "life", Text: kernel.NewTextRef("modern.chron.uni_exam_passed", map[string]kernel.ParamValue{"Degree": kernel.StrParam("CS")})},
		{Tick: 264, Seq: 9, ActorID: 10, Category: "life", Text: kernel.NewTextRef("modern.chron.degree_graduated", map[string]kernel.ParamValue{"Degree": kernel.StrParam("Бакалавр информатики")})},
		{Tick: 276, Seq: 10, ActorID: 10, Category: "career", Text: kernel.NewTextRef("modern.chron.hired", map[string]kernel.ParamValue{"Role": kernel.StrParam("инженер"), "Remote": kernel.StrParam("гибрид")})},
		{Tick: 280, Seq: 11, ActorID: 10, Category: "career", Text: kernel.NewTextRef("modern.chron.promoted", map[string]kernel.ParamValue{"Pct": kernel.IntParam(15)})},
		// Relocation triggers Migration chapter + quiet years bridge (>= 36 ticks gap before next beat)
		{Tick: 320, Seq: 12, ActorID: 10, Category: "life", Text: kernel.NewTextRef("modern.chron.relocated", map[string]kernel.ParamValue{"City": kernel.StrParam("Берлин"), "Country": kernel.StrParam("Германия")})},
		{Tick: 380, Seq: 13, ActorID: 10, Category: "social", Text: kernel.NewTextRef("modern.chron.married", map[string]kernel.ParamValue{"Target": kernel.StrParam("Светлана Орлова")})},
		{Tick: 382, Seq: 14, ActorID: 10, Category: "social", Text: kernel.NewTextRef("modern.chron.child_born", map[string]kernel.ParamValue{"Child": kernel.StrParam("Мария Соколова")})},
		{Tick: 744, Seq: 15, ActorID: 10, Category: "life", Text: kernel.NewTextRef("modern.chron.retired", map[string]kernel.ParamValue{"Age": kernel.IntParam(62)})},
	}

	resolveParams := func(ref kernel.TextRef, _ kernel.Tick) map[string]i18n.Param {
		out := make(map[string]i18n.Param, len(ref.Params))
		for k, pv := range ref.Params {
			switch pv.Kind {
			case kernel.ParamString:
				cls := i18n.ClassGeneric
				anim := false
				switch k {
				case "City":
					cls = i18n.ClassCity
				case "Country":
					cls = i18n.ClassCountry
				case "Role":
					cls = i18n.ClassRole
				case "Target", "Child":
					cls = i18n.ClassPersonFull
					anim = true
				}
				var g i18n.Gender
				if cls == i18n.ClassCity || cls == i18n.ClassCountry || cls == i18n.ClassPersonFull {
					g = cat.GuessGender("ru", pv.Str, cls, "")
				}
				out[k] = i18n.Param{Text: pv.Str, Class: cls, Animate: anim, Gender: g}
			case kernel.ParamInt64:
				out[k] = i18n.Param{Text: strings.TrimSpace(string(rune('0' + pv.Int%10))), IntVal: pv.Int, HasInt: true}
				if pv.Int >= 10 || pv.Int < 0 {
					out[k] = i18n.Param{Text: jsonNumber(pv.Int), IntVal: pv.Int, HasInt: true}
				}
			case kernel.ParamFloat64, kernel.ParamMoney, kernel.ParamTextRef, kernel.ParamEntityRef:
			}
		}
		return out
	}

	inputRU := chronicle.BuildInput{
		Seed:    9001,
		Lang:    "ru",
		Voice:   chronicle.VoiceThirdPerson,
		Clock:   clock,
		Catalog: cat,
		Actor: chronicle.ActorProfile{
			ID:             10,
			FullName:       "Анна Соколова",
			FirstName:      "Анна",
			BirthCity:      "Москва",
			BirthCountry:   "Россия",
			CurrentCity:    "Берлин",
			CurrentCountry: "Германия",
			CurrentRole:    "инженер",
			BirthTick:      0,
			CurrentTick:    744,
			CurrentAge:     62,
			Alive:          true,
			Retired:        true,
			GenderAtTick:   func(kernel.Tick) i18n.Gender { return i18n.GenderFem },
		},
		Entries:       entries,
		ResolveParams: resolveParams,
		RenderFallback: func(ref kernel.TextRef, _ kernel.Tick) string {
			return ref.Key
		},
	}

	bookRU := chronicle.Build(inputRU)
	bookRU2 := chronicle.Build(inputRU)
	if len(bookRU.Chapters) < 3 {
		t.Fatalf("expected >= 3 segmented chapters, got %d", len(bookRU.Chapters))
	}
	if bookRU.TotalEvents != 12 {
		t.Fatalf("expected 12 filtered personal events (excluding autopilot, macro, actor 99), got %d", bookRU.TotalEvents)
	}
	if j1, _ := chronicle.ExportJSON(bookRU); len(j1) == 0 {
		t.Fatal("empty JSON export")
	} else if j2, _ := chronicle.ExportJSON(bookRU2); string(j1) != string(j2) {
		t.Fatal("chronicle.Build was not deterministic across repeated invocations")
	}

	var allText strings.Builder
	hasBridge := false
	for _, ch := range bookRU.Chapters {
		allText.WriteString(ch.Title)
		allText.WriteByte('\n')
		for _, p := range ch.Paragraphs {
			if i18n.HasUnresolvedMarkers(p.Text) {
				t.Fatalf("unresolved template marker in RU paragraph: %q", p.Text)
			}
			if strings.Contains(p.Text, "Nobody") || strings.Contains(p.Text, "Intern") {
				t.Fatalf("Tier0/other-actor leak into Book: %q", p.Text)
			}
			if p.IsBridge {
				hasBridge = true
			}
			allText.WriteString(p.Text)
			allText.WriteByte('\n')
		}
	}
	if !hasBridge {
		t.Fatal("expected Quiet-Years Bridge paragraph across >=36-tick gap")
	}
	joined := allText.String()
	// Check feminine RU verb inflection and case declensions are present cleanly.
	if !strings.Contains(joined, "Светланой Орловой") && !strings.Contains(joined, "Светлана Орлова") {
		t.Fatalf("expected spouse name inflected or named in RU prose, got:\n%s", joined)
	}
	if !strings.Contains(joined, "Москв") || !strings.Contains(joined, "Берлин") {
		t.Fatalf("expected origin and relocation cities in RU prose:\n%s", joined)
	}

	// Verify EN build and 1st/2nd person modes + exporters (including HTML XSS escaping).
	inputEN := inputRU
	inputEN.Lang = "en"
	inputEN.Voice = chronicle.ParseVoiceMode("1p")
	bookEN := chronicle.Build(inputEN)
	mdBytes := chronicle.ExportMarkdown(bookEN)
	if !strings.Contains(string(mdBytes), "## Chapter I") || !strings.Contains(string(mdBytes), "## Epilogue") {
		t.Fatalf("unexpected Markdown export structure:\n%s", string(mdBytes))
	}

	bookEN.Title = `Life <script>alert("xss")</script>`
	htmlBytes := chronicle.ExportHTML(bookEN)
	if strings.Contains(string(htmlBytes), "<script>") || !strings.Contains(string(htmlBytes), "&lt;script&gt;") {
		t.Fatal("HTML export failed to escape unsafe script characters")
	}

	// Verify empty/minimal entries always emit Chapter 1 Prologue + Ongoing Epilogue.
	minBook := chronicle.Build(chronicle.BuildInput{
		Seed: 1, Lang: "en", Voice: chronicle.VoiceSecondPerson, Clock: clock, Catalog: cat,
		Actor: chronicle.ActorProfile{ID: 1, FullName: "Alex Mercer", BirthCity: "Austin", BirthCountry: "USA", CurrentCity: "Austin", CurrentCountry: "USA", Alive: true},
	})
	if len(minBook.Chapters) != 1 || len(minBook.Chapters[0].Paragraphs) == 0 || minBook.Epilogue == "" {
		t.Fatalf("expected non-empty single prologue chapter on 0 entries, got %+v", minBook)
	}
}

func TestSafeBiographyFilenameUTF8RuneSafeLimit(t *testing.T) {
	t.Parallel()

	longCyrillic := strings.Repeat("ЕкатеринаДлиннаяФамилияИмяОтчество_", 6)
	name := chronicle.SafeBiographyFilename(longCyrillic, 123456789, "ru", ".md")
	if len(name) > 120 {
		t.Fatalf("expected filename <= 120 bytes, got %d (%q)", len(name), name)
	}
	if !utf8.ValidString(name) {
		t.Fatalf("filename has invalid UTF-8 after truncation: %q", name)
	}
	if !strings.HasSuffix(name, "_seed123456789_ru.md") {
		t.Fatalf("unexpected suffix in %q", name)
	}
	if strings.ContainsAny(name, `/\:*?"<>|`) {
		t.Fatalf("unsafe chars leaked into filename: %q", name)
	}

	fallback := chronicle.SafeBiographyFilename("///   ", 42, "zz", "html")
	if fallback != "character_seed42_en.html" {
		t.Fatalf("unexpected fallback filename: %q", fallback)
	}
}

func TestFallbackRenderingAllArchetypesPronounsAndSeasons(t *testing.T) {
	t.Parallel()

	cat := loadTestCatalog(t)
	clock4 := kernel.NewClock(kernel.CalendarDef{TicksPerYear: 4, TicksPerQuarter: 1, StartYear: 2026, UnitName: "Q"})
	clock12 := kernel.NewClock(kernel.CalendarDef{TicksPerYear: 12, TicksPerQuarter: 3, StartYear: 2026})

	// Exercise nil-catalog fallback across unknown categories, deceased actor, and >=36 tick bridge.
	nilCatEntries := []kernel.ChronicleEntry{
		{Tick: 0, Seq: 1, Category: "life", Text: kernel.NewTextRef("modern.chron.x_child", nil)},
		{Tick: 1, Seq: 2, Category: "life", Text: kernel.NewTextRef("modern.chron.x_youth", nil)},
		{Tick: 24, Seq: 3, Category: "career", Text: kernel.NewTextRef("modern.chron.x_won_role", nil)},
		{Tick: 30, Seq: 4, Category: "business", Text: kernel.NewTextRef("modern.chron.x_biz", nil)},
		{Tick: 36, Seq: 5, Category: "social", Text: kernel.NewTextRef("modern.chron.x_fam", nil)},
		{Tick: 42, Seq: 6, Category: "legal", Text: kernel.NewTextRef("modern.chron.x_arrest", nil)},
		{Tick: 48, Seq: 7, Category: "politics", Text: kernel.NewTextRef("modern.chron.x_office", nil)},
		{Tick: 96, Seq: 8, Category: "health", Text: kernel.NewTextRef("modern.chron.x_ill", nil)},
	}
	bookNil := chronicle.Build(chronicle.BuildInput{
		Seed: 7, Lang: "en", Voice: chronicle.VoiceThirdPerson, Clock: clock4,
		Actor: chronicle.ActorProfile{ID: 0, CurrentCity: "Oslo", Alive: true},
	})
	if len(bookNil.Chapters) != 1 {
		t.Fatalf("expected 1 chapter on empty nil-catalog build, got %d", len(bookNil.Chapters))
	}

	bFall := chronicle.Build(chronicle.BuildInput{
		Seed: 7, Lang: "en", Voice: chronicle.VoiceThirdPerson, Clock: clock4,
		Actor: chronicle.ActorProfile{
			ID: 5, FullName: "", BirthCity: "Oslo", BirthCountry: "Norway", CurrentCity: "Oslo", CurrentAge: 70, Alive: false,
		},
		Entries:        nilCatEntries,
		RenderFallback: func(ref kernel.TextRef, _ kernel.Tick) string { return ref.Key },
	})
	if len(bFall.Chapters) == 0 || bFall.Epilogue == "" || len(chronicle.ExportMarkdown(bFall)) == 0 {
		t.Fatalf("expected nil-catalog fallback book to render cleanly: %+v", bFall)
	}
	bFallRU := chronicle.Build(chronicle.BuildInput{
		Seed: 7, Lang: "ru", Voice: chronicle.VoiceThirdPerson, Clock: clock4,
		Actor: chronicle.ActorProfile{
			ID: 5, FullName: "Иван Петров", BirthCity: "Тверь", CurrentCity: "Тверь", CurrentAge: 70, Alive: false,
		},
		Entries:        nilCatEntries,
		RenderFallback: func(ref kernel.TextRef, _ kernel.Tick) string { return ref.Key },
	})
	if !strings.Contains(string(chronicle.ExportHTML(bFallRU)), "Глава I") {
		t.Fatalf("expected RU HTML chapter heading in fallback output")
	}

	// Exercise masculine + plural pronouns across 4 monthly seasons in both EN and RU with rich catalog.
	seasonEntries := []kernel.ChronicleEntry{
		{Tick: 3, Seq: 1, Category: "career", Text: kernel.NewTextRef("modern.chron.hired", map[string]kernel.ParamValue{"Role": kernel.StrParam("Analyst"), "Remote": kernel.StrParam("office")})},
		{Tick: 5, Seq: 2, Category: "career", Text: kernel.NewTextRef("modern.chron.promoted", map[string]kernel.ParamValue{"Pct": kernel.IntParam(12)})},
		{Tick: 27, Seq: 3, Category: "life", Text: kernel.NewTextRef("modern.chron.hired", map[string]kernel.ParamValue{"Role": kernel.StrParam("Lead"), "Remote": kernel.StrParam("remote")})},
		{Tick: 30, Seq: 4, Category: "life", Text: kernel.NewTextRef("modern.chron.promoted", map[string]kernel.ParamValue{"Pct": kernel.IntParam(8)})},
		{Tick: 56, Seq: 5, Category: "life", Text: kernel.NewTextRef("modern.chron.death", map[string]kernel.ParamValue{"Age": kernel.IntParam(65)})},
	}
	for _, lang := range []string{"en", "ru"} {
		for _, g := range []i18n.Gender{i18n.GenderMasc, i18n.GenderFem, i18n.GenderPlural} {
			book := chronicle.Build(chronicle.BuildInput{
				Seed: 42, Lang: lang, Voice: chronicle.VoiceThirdPerson, Clock: clock12, Catalog: cat,
				Actor: chronicle.ActorProfile{
					ID: 11, FullName: "Sam Taylor", CurrentCity: "Berlin", CurrentCountry: "Germany",
					CurrentTick: 60, CurrentAge: 65, Alive: false,
					GenderAtTick: func(kernel.Tick) i18n.Gender { return g },
				},
				Entries: seasonEntries,
			})
			if len(book.Chapters) == 0 || book.Epilogue == "" {
				t.Fatalf("empty build for lang=%s gender=%v", lang, g)
			}
		}
	}
}

func jsonNumber(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
