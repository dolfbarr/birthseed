package chronicle

import (
	"encoding/json"
	"strings"
	"testing"

	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
)

func TestV450FallbackChapterTitlesAndArchetypes(t *testing.T) {
	allArchs := []struct {
		arch ChapterArchetype
		en   string
		ru   string
	}{
		{ArchPrologue, "Prologue", "Пролог"},
		{ArchChildhood, "Early Years", "Ранние годы"},
		{ArchYouthEducation, "Years of Study", "Годы учёбы"},
		{ArchEarlyCareer, "First Steps", "Начало пути"},
		{ArchCareerAscent, "Years of Ascent", "Годы подъёма"},
		{ArchLoveFamily, "Home & Kinship", "Очаг и близкие"},
		{ArchVentureWealth, "Ventures & Capital", "Дело и капитал"},
		{ArchMigration, "Distant Shores", "Далёкие берега"},
		{ArchCrisisTrial, "Trials & Reckoning", "Полоса испытаний"},
		{ArchCivicPower, "Public Arena", "Общественная арена"},
		{ArchAutumnWisdom, "Autumn Years", "Зрелые годы"},
		{ArchEpilogue, "Epilogue", "Эпилог"},
		{ChapterArchetype("custom"), "Chapter", "Глава"},
	}
	for _, tc := range allArchs {
		if got := fallbackChapterTitle("en", tc.arch); got != tc.en {
			t.Errorf("fallbackChapterTitle(en, %q) = %q, want %q", tc.arch, got, tc.en)
		}
		if got := fallbackChapterTitle("ru", tc.arch); got != tc.ru {
			t.Errorf("fallbackChapterTitle(ru, %q) = %q, want %q", tc.arch, got, tc.ru)
		}
	}

	if got := dominantArchetype(nil); got != ArchChildhood {
		t.Fatalf("dominantArchetype(nil) = %q, want %q", got, ArchChildhood)
	}
	ageCases := []struct {
		age  int
		want ChapterArchetype
	}{
		{8, ArchChildhood},
		{18, ArchYouthEducation},
		{27, ArchEarlyCareer},
		{42, ArchCareerAscent},
		{58, ArchLoveFamily},
		{72, ArchAutumnWisdom},
	}
	for _, tc := range ageCases {
		got := dominantArchetype([]narrativeUnit{{age: tc.age, arch: ArchPrologue}})
		if got != tc.want {
			t.Errorf("dominantArchetype(age=%d) = %q, want %q", tc.age, got, tc.want)
		}
	}

	if got := pickChapterArchetype([]narrativeUnit{{age: 10, slug: "relocated"}}, 0); got != ArchMigration {
		t.Fatalf("pickChapterArchetype childhood relocation = %q, want %q", got, ArchMigration)
	}

	if got := inferArchetypeByCategory("misc", 10); got != ArchChildhood {
		t.Fatalf("inferArchetypeByCategory(misc, 10) = %q", got)
	}
	if got := inferArchetypeByCategory("misc", 65); got != ArchAutumnWisdom {
		t.Fatalf("inferArchetypeByCategory(misc, 65) = %q", got)
	}
	if got := inferArchetypeByCategory("misc", 35); got != ArchEarlyCareer {
		t.Fatalf("inferArchetypeByCategory(misc, 35) = %q", got)
	}
}

func TestV450BuildPlayerNotesHighlightsAndEpilogue(t *testing.T) {
	cal := kernel.DefaultMonthlyCalendar()
	cal.StartYear = 2000
	clk := kernel.NewClock(cal)
	gender := i18n.GenderFem
	input := BuildInput{
		Seed:  777,
		Lang:  "ru",
		Voice: VoiceThirdPerson,
		Clock: clk,
		Actor: ActorProfile{
			ID:             1,
			FullName:       "Анна Петрова",
			BirthTick:      0,
			CurrentTick:    120,
			CurrentAge:     10,
			BirthCity:      "Казань",
			BirthCountry:   "Россия",
			CurrentCity:    "Казань",
			CurrentCountry: "Россия",
			Alive:          true,
			GenderAtTick:   func(_ kernel.Tick) i18n.Gender { return gender },
		},
		Entries: []kernel.ChronicleEntry{
			{
				Tick:     12,
				ActorID:  1,
				Category: "career",
				Text:     kernel.NewTextRef("modern.chron.hired", nil),
			},
		},
		Journal: []JournalSnapshot{
			{Tick: 0, CashUSD: 50000, Health: 90, Education: 20, Stress: 10},
			{Tick: 120, CashUSD: 20000, Health: 80, Education: 35, Stress: 45},
		},
		PlayerNotes: []JournalNote{
			{Tick: 12, Seq: 1, Text: "   "},
			{Tick: 12, Seq: 2, Text: "Важная личная заметка"},
			{Tick: 150, Seq: 3, Text: "Поздняя заметка в последней главе"},
		},
		RenderFallback: func(ref kernel.TextRef, _ kernel.Tick) string {
			return "Событие " + ref.Key
		},
	}

	book := Build(input)
	if len(book.Chapters) == 0 {
		t.Fatal("expected at least one chapter")
	}
	foundNote1, foundNote2 := false, false
	for _, p := range book.Chapters[len(book.Chapters)-1].Paragraphs {
		if strings.Contains(p.Text, "✎ Важная личная заметка") && p.Tone == "note" {
			foundNote1 = true
		}
		if strings.Contains(p.Text, "✎ Поздняя заметка в последней главе") {
			foundNote2 = true
		}
	}
	if !foundNote1 || !foundNote2 {
		t.Fatalf("expected both player notes in chapter, got %+v", book.Chapters[len(book.Chapters)-1].Paragraphs)
	}
	if !strings.Contains(book.Epilogue, "подошла") {
		t.Fatalf("expected feminine RU epilogue fallback verb 'подошла', got %q", book.Epilogue)
	}

	// Plural actor epilogue fallback + empty journal window + zero-milestone highlights.
	gender = i18n.GenderPlural
	input.Actor.FullName = ""
	input.Actor.FirstName = ""
	input.Actor.Retired = true
	r := newProseRenderer(input)
	ep := renderEpilogueSentence(r, input, "Москва", "Россия", "")
	if !strings.Contains(ep, "подошли") {
		t.Fatalf("expected plural RU epilogue fallback verb 'подошли', got %q", ep)
	}

	if _, _, _, ok := chapterJournalWindow(nil, 0, 10); ok {
		t.Fatal("empty journal window must return ok=false")
	}
	first, last, peak, ok := chapterJournalWindow([]JournalSnapshot{
		{Tick: 100, Stress: 15},
		{Tick: 200, Stress: 30},
	}, 250, 50)
	if !ok || first.Tick != 200 || last.Tick != 200 || peak != 30 {
		t.Fatalf("inverted journal window mismatch: first=%+v last=%+v peak=%v ok=%v", first, last, peak, ok)
	}

	hl := buildChapterHighlights(input, "en", 0, 120, 4, 0)
	hasLiquid, hasPassages := false, false
	for _, s := range hl {
		if s.Label == "Liquid Δ" && s.Value == "-$300" {
			hasLiquid = true
		}
		if s.Label == "Passages" && s.Value == "4" {
			hasPassages = true
		}
	}
	if !hasLiquid || !hasPassages {
		t.Fatalf("expected negative Liquid Δ (-$300) and Passages=4, got %+v", hl)
	}

	if ensurePeriod("   ") != "" {
		t.Fatal("ensurePeriod blank must return empty")
	}
	if ensurePeriod("Done!") != "Done!" {
		t.Fatal("ensurePeriod punctuation must be preserved")
	}
}

func TestV450ProseRendererEdgeCases(t *testing.T) {
	clkQ := kernel.NewClock(kernel.CalendarDef{
		StartYear:       2000,
		TicksPerYear:    4,
		TicksPerQuarter: 1,
		UnitName:        "quarter",
		DefaultCadence:  1,
	})
	cat := i18n.NewCatalog()
	cat.Merge("en", map[string]i18n.Entry{
		"chron.book.season.spring":    {Text: "In spring {{.Year}}"},
		"chron.book.season.summer":    {Text: "In summer {{.Year}}"},
		"chron.book.season.autumn":    {Text: "In autumn {{.Year}}"},
		"chron.book.season.winter":    {Text: "In winter {{.Year}}"},
		"chron.book.agg.bad.v0":       {Text: "{{.Missing}}"},
		"chron.book.bridge.steady.v0": {Text: "{{.Count}} steady years passed in {{.City}}."},
		"chron.book.bridge.quiet.v0":  {Text: "{{.Count}} quiet years passed."},
		"chron.book.event.onlyone.v0": {Text: "Single variant."},
		"modern.death_cause.unknown":  {Text: "unknown causes"},
	})

	input := BuildInput{
		Seed:    42,
		Lang:    "en",
		Voice:   VoiceThirdPerson,
		Clock:   clkQ,
		Catalog: cat,
		Actor: ActorProfile{
			ID:       9,
			FullName: "Alex Mercer",
			NameAtTick: func(_ kernel.Tick) (string, string) {
				return "Alex Mercer", ""
			},
		},
	}
	r := newProseRenderer(input)
	r.voice = VoiceMode("invalid")

	full, first := r.actorNamesAt(0)
	if full != "Alex Mercer" || first != "Alex" {
		t.Fatalf("actorNamesAt = (%q, %q)", full, first)
	}

	subj, isPron := r.actorSubject(0, 1, 1)
	if subj != "Alex Mercer" || isPron {
		t.Fatalf("invalid-voice actorSubject = (%q, %v)", subj, isPron)
	}
	obj, isPron := r.actorObject(0, 1, 1)
	if obj != "Alex Mercer" || isPron {
		t.Fatalf("invalid-voice actorObject = (%q, %v)", obj, isPron)
	}
	r.input.Actor.NameAtTick = nil
	r.input.Actor.FullName = ""
	subj, isPron = r.actorSubject(0, 1, 1)
	if subj != "he" || !isPron {
		t.Fatalf("empty invalid-voice actorSubject = (%q, %v)", subj, isPron)
	}
	obj, isPron = r.actorObject(0, 1, 1)
	if obj != "him" || !isPron {
		t.Fatalf("empty invalid-voice actorObject = (%q, %v)", obj, isPron)
	}

	// seasonName on non-12 TicksPerYear (quarterly clock).
	if seasonName(clkQ, 0) != "spring" || seasonName(clkQ, 1) != "summer" || seasonName(clkQ, 2) != "autumn" || seasonName(clkQ, 3) != "winter" {
		t.Fatalf("quarterly seasons mismatch: %q %q %q %q", seasonName(clkQ, 0), seasonName(clkQ, 1), seasonName(clkQ, 2), seasonName(clkQ, 3))
	}

	if got := r.maybeWithSeasonLead("", 0, true, nil); got != "" {
		t.Fatalf("maybeWithSeasonLead empty = %q", got)
	}
	catNoSeason := i18n.NewCatalog()
	catNoSeason.Merge("en", map[string]i18n.Entry{
		"chron.book.season.spring": {Text: "{{.Unresolved}}"},
	})
	r.input.Catalog = catNoSeason
	if got := r.maybeWithSeasonLead("A quiet week.", 0, true, nil); got != "A quiet week." {
		t.Fatalf("maybeWithSeasonLead unresolved = %q", got)
	}
	if got := r.maybeWithSeasonLead("A quiet week.", 1, true, nil); got != "A quiet week." {
		t.Fatalf("maybeWithSeasonLead missing key = %q", got)
	}
	r.input.Catalog = cat

	if got := r.pickVariantKey("chron.book.event.onlyone", 0); got != "chron.book.event.onlyone.v0" {
		t.Fatalf("pickVariantKey single = %q", got)
	}
	rNil := newProseRenderer(BuildInput{Clock: clkQ, Lang: "en"})
	if got := rNil.pickVariantKey("any", 0); got != "" {
		t.Fatalf("pickVariantKey nil catalog = %q", got)
	}

	ref := kernel.NewTextRef("modern.chron.relative_died", map[string]kernel.ParamValue{
		"Count": kernel.IntParam(4),
	})
	merged, pluralN := r.resolveMergedParams(ref, 0, 0, 0, 20, "London", "UK", "Clerk")
	if merged["Cause"].Text != "unknown causes" || pluralN == nil || *pluralN != 4 {
		t.Fatalf("resolveMergedParams = (cause=%q, pluralN=%v)", merged["Cause"].Text, pluralN)
	}
	r.input.ResolveParams = func(_ kernel.TextRef, _ kernel.Tick) map[string]i18n.Param {
		return map[string]i18n.Param{"count": {Text: "7", IntVal: 7, HasInt: true}}
	}
	_, pluralN = r.resolveMergedParams(ref, 0, 0, 0, 20, "", "", "")
	if pluralN == nil || *pluralN != 7 {
		t.Fatalf("resolveMergedParams lowercase count = %v, want 7", pluralN)
	}

	if txt, _ := rNil.renderAggregated("travel", 3, 0, 25, 0, 0, "", "", ""); txt != "travel (3)" {
		t.Fatalf("renderAggregated nil catalog = %q", txt)
	}
	if txt, _ := r.renderAggregated("missing_group", 2, 0, 25, 0, 0, "", "", ""); txt != "missing_group (2)" {
		t.Fatalf("renderAggregated missing key = %q", txt)
	}
	if txt, _ := r.renderAggregated("bad", 5, 0, 25, 0, 0, "", "", ""); txt != "bad (5)" {
		t.Fatalf("renderAggregated unresolved = %q", txt)
	}

	bridge := r.renderBridge(0, 1, 25, "London")
	if !strings.Contains(bridge.Text, "3") {
		t.Fatalf("renderBridge min years clamp = %q", bridge.Text)
	}

	if !isAllUpperAcronym("U.S.") || isAllUpperAcronym("Ab") {
		t.Fatal("isAllUpperAcronym mismatch")
	}
	if got := lowercaseSentenceContinuation("A", nil); got != "A" {
		t.Fatalf("lowercaseSentenceContinuation 1-rune = %q", got)
	}
	if got := capitalizeFirstRune(""); got != "" {
		t.Fatalf("capitalizeFirstRune empty = %q", got)
	}

	zeroClk := kernel.Clock{}
	if ticksPerYear(zeroClk) != 12 {
		t.Fatalf("ticksPerYear(zero) = %d, want 12", ticksPerYear(zeroClk))
	}
	if age := ageAtTick(BuildInput{
		Clock: zeroClk,
		Actor: ActorProfile{BirthTick: 0, CurrentTick: 240, CurrentAge: 5},
	}, 0); age != 0 {
		t.Fatalf("ageAtTick negative clamped = %d, want 0", age)
	}
}

func TestV450ClassifyDynastyAndExportEdgeCases(t *testing.T) {
	if d, ok := NormalizeChronicleDomain("market", "", true); !ok || d != DomainWorld {
		t.Fatalf("market world = (%q, %v)", d, ok)
	}
	if d, ok := NormalizeChronicleDomain("fx", "", true); !ok || d != DomainWorld {
		t.Fatalf("fx world = (%q, %v)", d, ok)
	}
	if d, ok := NormalizeChronicleDomain("fx", "", false); !ok || d != DomainFinance {
		t.Fatalf("fx personal = (%q, %v)", d, ok)
	}
	if d, ok := NormalizeChronicleDomain("tech", "", true); !ok || d != DomainWorld {
		t.Fatalf("tech world = (%q, %v)", d, ok)
	}
	if d, ok := NormalizeChronicleDomain("tech", "", false); !ok || d != DomainCareer {
		t.Fatalf("tech personal = (%q, %v)", d, ok)
	}
	if d, ok := NormalizeChronicleDomain("weird_unmapped", "", false); ok || d != DomainLife {
		t.Fatalf("unknown domain = (%q, %v)", d, ok)
	}

	worldFirm := kernel.ChronicleEntry{
		ActorID:  0,
		Category: "world",
		Text:     kernel.NewTextRef("modern.chron.firm_bankrupt", map[string]kernel.ParamValue{"Other": kernel.StrParam("x")}),
	}
	cls := ClassifyChronicleEntry(worldFirm)
	if !cls.WorldNews || cls.CountryID != 0 {
		t.Fatalf("firm_bankrupt classification = %+v", cls)
	}
	if nonEmpty("  ", "fallback") != "fallback" {
		t.Fatal("nonEmpty fallback failed")
	}

	cal := kernel.DefaultMonthlyCalendar()
	cal.StartYear = 2000
	clk := kernel.NewClock(cal)
	members := []DynastyMemberInput{
		{
			Generation: 0,
			Actor: ActorProfile{
				ID:          2,
				FullName:    "Founder Two",
				BirthTick:   240,
				CurrentTick: 120,
				CurrentAge:  50,
			},
			DeathAge: 50,
		},
		{
			Generation: 2,
			Actor: ActorProfile{
				ID:          3,
				FullName:    "",
				BirthTick:   300,
				CurrentTick: 360,
				CurrentAge:  25,
				Alive:       true,
			},
			SuccessionTick: 240,
			PreSuccession: &HeirPreHistoryProfile{
				BirthYear:      0,
				BirthCity:      "Москва",
				SchoolPlan:     "лицей",
				SecondaryTrack: "физмат",
				EarnedDegrees:  []string{"МГУ"},
				InitialRole:    "Инженер",
				SpouseName:     "Иван",
				SpouseGender:   i18n.GenderMasc,
				ChildrenNames:  []string{"Оля"},
				SuccessionAge:  22,
			},
		},
	}
	saga := BuildDynastySaga(99, "ru", "", clk, nil, "", members, nil, nil, nil)
	if saga.Voice != VoiceThirdPerson || len(saga.Chapters) < 3 {
		t.Fatalf("BuildDynastySaga unexpected result: voice=%q chapters=%d", saga.Voice, len(saga.Chapters))
	}
	members[1].PreSuccession.SpouseGender = i18n.GenderUnknown
	preCh := synthesizeHeirPreHistoryChapter("ru", VoiceSecondPerson, clk, members[1], 1)
	joined := ""
	for _, p := range preCh.Paragraphs {
		joined += p.Text + "\n"
	}
	if !strings.Contains(joined, "близкий партнёр") || !strings.Contains(joined, "Вы") {
		t.Fatalf("expected GenderUnknown spouse + VoiceSecondPerson in RU pre-history, got %q", joined)
	}

	raw, err := ExportJSON(saga)
	if err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	var decoded LifeBook
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal ExportJSON: %v", err)
	}
	if decoded.Scope != ScopeDynastySaga {
		t.Fatalf("decoded Scope = %q", decoded.Scope)
	}
	if fn := SafeBiographyFilename("!!!", 1, "en", ""); !strings.HasPrefix(fn, "character_") || !strings.HasSuffix(fn, ".md") {
		t.Fatalf("SafeBiographyFilename punctuation/empty ext = %q", fn)
	}
	longExt := strings.Repeat("a", 120)
	if fn := SafeBiographyFilename("Тест", 1, "ru", longExt); !strings.Contains(fn, "_seed1_ru.") {
		t.Fatalf("SafeBiographyFilename tiny budget = %q", fn)
	}
	if toRoman(0) != "I" || toRoman(-5) != "I" {
		t.Fatalf("toRoman non-positive = %q / %q", toRoman(0), toRoman(-5))
	}
}
