package chronicle_test

import (
	"slices"
	"strings"
	"testing"

	"birthseed/internal/chronicle"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
)

func TestV0195WorldNewsExclusionAndPersonalRetention(t *testing.T) {
	t.Parallel()

	// 1. WorldNews-flag & ActorID-aware kernel.IsWorldNewsEntry classification.
	worldCases := []kernel.ChronicleEntry{
		{Category: "politics", WorldNews: true, Text: kernel.NewTextRef("modern.chron.election", nil)},
		{Category: "politics", WorldNews: true, Text: kernel.NewTextRef("modern.chron.capital_controls", nil)},
		{Category: "macro", WorldNews: true, Text: kernel.NewTextRef("modern.chron.policy_rate", nil)},
		{Category: "fx", WorldNews: true, Text: kernel.NewTextRef("modern.chron.redenom", nil)},
		{Category: "tech", WorldNews: true, Text: kernel.NewTextRef("modern.chron.tech_wave_phase", nil)},
		{Category: "macro", WorldNews: true, Text: kernel.NewTextRef("modern.chron.country_promoted", nil)},
		{Category: "macro", WorldNews: true, Text: kernel.NewTextRef("modern.chron.macro_shock_started", nil)},
		{Category: "market", WorldNews: true, Text: kernel.NewTextRef("modern.chron.firm_bankrupt", nil)},
		{Category: "world", WorldNews: true, Text: kernel.NewTextRef("modern.chron.world_disaster", nil)},
	}
	for _, e := range worldCases {
		if !kernel.IsWorldNewsEntry(e) {
			t.Fatalf("expected IsWorldNewsEntry(%s, %s) == true", e.Category, e.Text.Key)
		}
		if tier, _, _ := chronicle.ClassifyBeatTier(e); tier != chronicle.Tier0Noise {
			t.Fatalf("expected world news (%s, %s) -> Tier0Noise in Book, got %d", e.Category, e.Text.Key, tier)
		}
	}

	personalCases := []kernel.ChronicleEntry{
		{ActorID: 1, Category: "tech", Text: kernel.NewTextRef("modern.chron.biotech_therapy", nil)},
		{ActorID: 1, Category: "market", Text: kernel.NewTextRef("modern.chron.equity_trade", nil)},
		{ActorID: 1, Category: "market", Text: kernel.NewTextRef("modern.chron.bond_bought", nil)},
		{ActorID: 1, Category: "market", Text: kernel.NewTextRef("modern.chron.bond_sold", nil)},
		{ActorID: 1, Category: "market", Text: kernel.NewTextRef("modern.chron.bond_matured", nil)},
		{ActorID: 1, Category: "market", Text: kernel.NewTextRef("modern.chron.cd_matured", nil)},
		{ActorID: 1, Category: "market", Text: kernel.NewTextRef("modern.chron.cd_redeemed_early", nil)},
		{ActorID: 1, Category: "market", Text: kernel.NewTextRef("modern.chron.angel_invested", nil)},
		{ActorID: 1, Category: "market", Text: kernel.NewTextRef("modern.chron.angel_exit_win", nil)},
		{ActorID: 1, Category: "market", Text: kernel.NewTextRef("modern.chron.angel_writeoff", nil)},
		{ActorID: 1, Category: "market", Text: kernel.NewTextRef("modern.chron.lp_committed", nil)},
		{ActorID: 1, Category: "market", Text: kernel.NewTextRef("modern.chron.lp_call_paid", nil)},
		{ActorID: 1, Category: "market", Text: kernel.NewTextRef("modern.chron.lp_call_shortfall", nil)},
		{ActorID: 1, Category: "market", Text: kernel.NewTextRef("modern.chron.lp_matured", nil)},
		{ActorID: 1, Category: "health", Text: kernel.NewTextRef("modern.chron.psych_med_started", nil)},
		{ActorID: 1, Category: "health", Text: kernel.NewTextRef("modern.chron.psych_med_paused", nil)},
		{ActorID: 1, Category: "world", Text: kernel.NewTextRef("modern.chron.world_inflation_hit", nil)},
		{ActorID: 1, Category: "world", Text: kernel.NewTextRef("modern.chron.world_boom_hit", nil)},
		{ActorID: 1, Category: "world", Text: kernel.NewTextRef("modern.chron.world_recession_hit", nil)},
		{ActorID: 1, Category: "world", Text: kernel.NewTextRef("modern.chron.world_tech_tailwind", nil)},
		{ActorID: 1, Category: "world", Text: kernel.NewTextRef("modern.chron.world_tech_disrupt", nil)},
		{ActorID: 1, Category: "politics", Text: kernel.NewTextRef("modern.chron.lobby_success", nil)},
		{ActorID: 1, Category: "politics", Text: kernel.NewTextRef("modern.chron.lobby_failed", nil)},
		{ActorID: 1, Category: "politics", Text: kernel.NewTextRef("modern.chron.civic_elected", nil)},
		{ActorID: 1, Category: "politics", Text: kernel.NewTextRef("modern.chron.civic_policy_enacted", nil)},
		{ActorID: 1, Category: "politics", Text: kernel.NewTextRef("modern.chron.civic_vacated", nil)},
		{ActorID: 1, Category: "business", Text: kernel.NewTextRef("modern.chron.firm_bankrupt", nil)},
	}
	for _, e := range personalCases {
		if kernel.IsWorldNewsEntry(e) {
			t.Fatalf("expected IsWorldNewsEntry(%s, %s) == false", e.Category, e.Text.Key)
		}
		if tier, _, _ := chronicle.ClassifyBeatTier(e); tier == chronicle.Tier0Noise {
			t.Fatalf("expected personal entry (%s, %s) retained in Book, got Tier0Noise", e.Category, e.Text.Key)
		}
	}

	// 2. Book synthesis excludes foreign election/capital_controls even if stamped with ActorID == 0 or actor ID,
	// while retaining biotech_therapy, world_inflation_hit, bond_matured, and player firm_bankrupt.
	cat := loadTestCatalog(t)
	clock := kernel.NewClock(kernel.CalendarDef{TicksPerYear: 12, StartYear: 2026, DefaultCadence: 1})
	entries := []kernel.ChronicleEntry{
		{Tick: 10, Seq: 1, ActorID: 1, Category: "politics", Text: kernel.NewTextRef("modern.chron.election", map[string]kernel.ParamValue{"Country": kernel.StrParam("NowhereLand"), "Coalition": kernel.StrParam("Centrist")})},
		{Tick: 12, Seq: 2, ActorID: 0, Category: "politics", Text: kernel.NewTextRef("modern.chron.capital_controls", map[string]kernel.ParamValue{"Country": kernel.StrParam("FarAway"), "Rate": kernel.IntParam(15)})},
		{Tick: 24, Seq: 3, ActorID: 1, Category: "tech", Text: kernel.NewTextRef("modern.chron.biotech_therapy", map[string]kernel.ParamValue{"Years": kernel.IntParam(4)})},
		{Tick: 36, Seq: 4, ActorID: 1, Category: "world", Text: kernel.NewTextRef("modern.chron.world_inflation_hit", map[string]kernel.ParamValue{"Country": kernel.StrParam("Germany"), "Pct": kernel.IntParam(9), "City": kernel.StrParam("Berlin")})},
		{Tick: 48, Seq: 5, ActorID: 1, Category: "market", Text: kernel.NewTextRef("modern.chron.bond_matured", map[string]kernel.ParamValue{"Country": kernel.StrParam("Germany"), "Principal": kernel.StrParam("€10,000")})},
		{Tick: 60, Seq: 6, ActorID: 1, Category: "business", Text: kernel.NewTextRef("modern.chron.firm_bankrupt", map[string]kernel.ParamValue{"Firm": kernel.StrParam("NorthStar GmbH")})},
	}
	book := chronicle.Build(chronicle.BuildInput{
		Seed: 195, Lang: "en", Voice: chronicle.VoiceThirdPerson, Clock: clock, Catalog: cat,
		Actor: chronicle.ActorProfile{
			ID: 1, FullName: "Lukas Weber", FirstName: "Lukas", BirthCity: "Berlin", BirthCountry: "Germany",
			CurrentCity: "Berlin", CurrentCountry: "Germany", CurrentTick: 60, CurrentAge: 30, Alive: true,
			GenderAtTick: func(kernel.Tick) i18n.Gender { return i18n.GenderMasc },
		},
		Entries: entries,
		ResolveParams: func(ref kernel.TextRef, _ kernel.Tick) map[string]i18n.Param {
			return synthBookParams(cat, "en", ref)
		},
		RenderFallback: func(ref kernel.TextRef, _ kernel.Tick) string { return ref.Key },
	})
	if book.TotalEvents != 4 {
		t.Fatalf("expected 4 retained personal events (excluding foreign election & capital_controls), got %d", book.TotalEvents)
	}
	joined := string(chronicle.ExportMarkdown(book))
	if strings.Contains(joined, "NowhereLand") || strings.Contains(joined, "FarAway") {
		t.Fatalf("foreign election / capital_controls leaked into Book:\n%s", joined)
	}
	if !strings.Contains(joined, "NorthStar GmbH") || !strings.Contains(joined, "€10,000") || !strings.Contains(joined, "longevity therapy") {
		t.Fatalf("personal biotech/world/bond/business beats dropped from Book:\n%s", joined)
	}
}

func TestV0195ProgressiveHistoryCityCountryRoleAndNameAtTick(t *testing.T) {
	t.Parallel()

	cat := loadTestCatalog(t)
	clock := kernel.NewClock(kernel.CalendarDef{TicksPerYear: 12, StartYear: 2026, DefaultCadence: 1})
	entries := []kernel.ChronicleEntry{
		{Tick: 0, Seq: 1, ActorID: 1, Category: "life", Text: kernel.NewTextRef("modern.chron.born", map[string]kernel.ParamValue{"City": kernel.StrParam("Москва"), "Country": kernel.StrParam("Россия")})},
		{Tick: 72, Seq: 2, ActorID: 1, Category: "life", Text: kernel.NewTextRef("modern.chron.started_school", nil)},
		{Tick: 120, Seq: 3, ActorID: 1, Category: "career", Text: kernel.NewTextRef("modern.chron.hired", map[string]kernel.ParamValue{"Role": kernel.StrParam("стажёр"), "Remote": kernel.StrParam("офис")})},
		{Tick: 150, Seq: 4, ActorID: 1, Category: "career", Text: kernel.NewTextRef("modern.chron.layoff_severance", map[string]kernel.ParamValue{"Months": kernel.IntParam(3)})},
		// Property purchase in another city must NOT overwrite active residence city.
		{Tick: 160, Seq: 5, ActorID: 1, Category: "finance", Text: kernel.NewTextRef("modern.chron.property_sold", map[string]kernel.ParamValue{"City": kernel.StrParam("Сочи")})},
		// Gap >= 36 ticks before relocation -> Bridge leading up to relocation must still cite Москва, not Берлин or Токио!
		{Tick: 240, Seq: 6, ActorID: 1, Category: "life", Text: kernel.NewTextRef("modern.chron.relocated", map[string]kernel.ParamValue{"City": kernel.StrParam("Берлин"), "Country": kernel.StrParam("Германия")})},
		{Tick: 260, Seq: 7, ActorID: 1, Category: "career", Text: kernel.NewTextRef("modern.chron.hired", map[string]kernel.ParamValue{"Role": kernel.StrParam("менеджер"), "Remote": kernel.StrParam("гибрид")})},
	}

	book := chronicle.Build(chronicle.BuildInput{
		Seed: 1952, Lang: "ru", Voice: chronicle.VoiceThirdPerson, Clock: clock, Catalog: cat,
		Actor: chronicle.ActorProfile{
			ID: 1, FullName: "Елена Мерсер", FirstName: "Елена",
			BirthCity: "Москва", BirthCountry: "Россия",
			CurrentCity: "Токио", CurrentCountry: "Япония", CurrentRole: "Директор",
			BirthTick: 0, CurrentTick: 400, CurrentAge: 33, Alive: true,
			GenderAtTick: func(tick kernel.Tick) i18n.Gender {
				if tick < 200 {
					return i18n.GenderMasc
				}
				return i18n.GenderFem
			},
			NameAtTick: func(tick kernel.Tick) (string, string) {
				if tick < 200 {
					return "Алексей Орлов", "Алексей"
				}
				return "Елена Мерсер", "Елена"
			},
		},
		Entries: entries,
		ResolveParams: func(ref kernel.TextRef, _ kernel.Tick) map[string]i18n.Param {
			return synthBookParams(cat, "ru", ref)
		},
		RenderFallback: func(ref kernel.TextRef, _ kernel.Tick) string { return ref.Key },
	})

	if len(book.Chapters) < 2 {
		t.Fatalf("expected >= 2 chapters, got %d", len(book.Chapters))
	}
	ch0Text := strings.Builder{}
	ch0Text.WriteString(book.Chapters[0].Title + "\n")
	for _, p := range book.Chapters[0].Paragraphs {
		ch0Text.WriteString(p.Text + "\n")
	}
	ch0 := ch0Text.String()
	if strings.Contains(ch0, "Токио") || strings.Contains(ch0, "Япония") || strings.Contains(ch0, "Директор") {
		t.Fatalf("Chapter 1 leaked end-of-life city/country/role into early life:\n%s", ch0)
	}
	if strings.Contains(ch0, "Елена") {
		t.Fatalf("Chapter 1 (pre-tick-200) leaked post-transition name Елена:\n%s", ch0)
	}
	if book.Chapters[0].City == "Сочи" || book.Chapters[0].City == "Токио" || book.Chapters[0].City == "Берлин" {
		t.Fatalf("Chapter 1 City leaked future/property city %q (expected Москва)", book.Chapters[0].City)
	}
	// Layoff at tick 150 (no Role param on entry) should inherit historical activeRole "стажёр", NOT "Директор".
	if !strings.Contains(ch0, "стажёр") {
		t.Fatalf("expected historical activeRole 'стажёр' inherited in pre-relocation layoff, got:\n%s", ch0)
	}
	// Quiet bridge leading up to relocation must NOT say Берлин or Токио before relocation occurred.
	fullMD := string(chronicle.ExportMarkdown(book))
	relocIdx := strings.Index(fullMD, "Берлин")
	tokyoIdx := strings.Index(fullMD, "Токио")
	if relocIdx < 0 || (tokyoIdx >= 0 && tokyoIdx < strings.Index(fullMD, "## Epilogue")) {
		t.Fatalf("unexpected end-of-life Токио placement outside epilogue or missing Берлин:\n%s", fullMD)
	}
}

func TestV0195VoicesGendersPunctuationAndTemplateParity(t *testing.T) {
	t.Parallel()

	cat := loadTestCatalog(t)
	clock := kernel.NewClock(kernel.CalendarDef{TicksPerYear: 12, StartYear: 2026, DefaultCadence: 1})
	sampleEntries := []kernel.ChronicleEntry{
		{Tick: 0, Seq: 1, ActorID: 1, Category: "life", Text: kernel.NewTextRef("modern.chron.born", map[string]kernel.ParamValue{"City": kernel.StrParam("Москва"), "Country": kernel.StrParam("Россия")})},
		{Tick: 18, Seq: 2, ActorID: 1, Category: "life", Text: kernel.NewTextRef("modern.chron.started_school", nil)},
		{Tick: 39, Seq: 3, ActorID: 1, Category: "life", Text: kernel.NewTextRef("modern.chron.came_of_age", map[string]kernel.ParamValue{"Age": kernel.IntParam(18)})},
		{Tick: 63, Seq: 4, ActorID: 1, Category: "career", Text: kernel.NewTextRef("modern.chron.hired", map[string]kernel.ParamValue{"Role": kernel.StrParam("аналитик"), "Remote": kernel.StrParam("удалённо")})},
		{Tick: 87, Seq: 5, ActorID: 1, Category: "career", Text: kernel.NewTextRef("modern.chron.layoff_severance", map[string]kernel.ParamValue{"Months": kernel.IntParam(2)})},
		{Tick: 111, Seq: 6, ActorID: 1, Category: "life", Text: kernel.NewTextRef("modern.chron.relocated", map[string]kernel.ParamValue{"City": kernel.StrParam("Берлин"), "Country": kernel.StrParam("Германия")})},
		{Tick: 135, Seq: 7, ActorID: 1, Category: "social", Text: kernel.NewTextRef("modern.chron.married", map[string]kernel.ParamValue{"Target": kernel.StrParam("Нина Громова")})},
		{Tick: 159, Seq: 8, ActorID: 1, Category: "social", Text: kernel.NewTextRef("modern.chron.child_born_v122", map[string]kernel.ParamValue{"Target": kernel.StrParam("Нина Громова"), "Count": kernel.IntParam(1)})},
		{Tick: 183, Seq: 9, ActorID: 1, Category: "legal", Text: kernel.NewTextRef("modern.chron.incarcerated", map[string]kernel.ParamValue{"Months": kernel.IntParam(6)})},
		{Tick: 207, Seq: 10, ActorID: 1, Category: "politics", Text: kernel.NewTextRef("modern.chron.civic_elected", map[string]kernel.ParamValue{"Title": kernel.StrParam("депутат"), "Country": kernel.StrParam("Германия")})},
		{Tick: 231, Seq: 11, ActorID: 1, Category: "life", Text: kernel.NewTextRef("modern.chron.relative_died", map[string]kernel.ParamValue{"Name": kernel.StrParam("Ольга Орлова"), "Age": kernel.IntParam(75)})},
		{Tick: 264, Seq: 12, ActorID: 1, Category: "life", Text: kernel.NewTextRef("modern.chron.retired", map[string]kernel.ParamValue{"Age": kernel.IntParam(65)})},
	}

	voices := []chronicle.VoiceMode{chronicle.VoiceThirdPerson, chronicle.VoiceFirstPerson, chronicle.VoiceSecondPerson}
	genders := []i18n.Gender{i18n.GenderMasc, i18n.GenderFem, i18n.GenderPlural}
	badSubs := []string{
		"Вы родился", "Вы родилась", "Вы пошёл", "Вы пошла", "Вы окончил", "Вы окончила", "Вы умер", "Вы умерла", "Вы подошёл", "Вы подошла",
		"I remains", "You remains", "You was", "they was", "carried I", "sweeping he", "sweeping she", "journey of I", "journey of he", "journey of she",
		"Весной 2026 года,", "Летом 2026 года,", "Осенью 2026 года,", "Зимой 2026 года,",
		" Я ", " Вы ", "самому",
	}

	for _, lang := range []string{"en", "ru"} {
		for _, v := range voices {
			for _, g := range genders {
				book := chronicle.Build(chronicle.BuildInput{
					Seed: 1953, Lang: lang, Voice: v, Clock: clock, Catalog: cat,
					Actor: chronicle.ActorProfile{
						ID: 1, FullName: "Даниил Воронцов", FirstName: "Даниил",
						BirthCity: "Москва", BirthCountry: "Россия",
						CurrentCity: "Берлин", CurrentCountry: "Германия", CurrentRole: "инженер",
						BirthTick: 0, CurrentTick: 270, CurrentAge: 65, Alive: true, Retired: false,
						GenderAtTick: func(kernel.Tick) i18n.Gender { return g },
					},
					Entries: sampleEntries,
					ResolveParams: func(ref kernel.TextRef, _ kernel.Tick) map[string]i18n.Param {
						return synthBookParams(cat, lang, ref)
					},
					RenderFallback: func(ref kernel.TextRef, _ kernel.Tick) string { return ref.Key },
				})
				full := string(chronicle.ExportMarkdown(book))
				if i18n.HasUnresolvedMarkers(full) {
					t.Fatalf("unresolved marker for lang=%s voice=%s gender=%v:\n%s", lang, v, g, full)
				}
				for _, bad := range badSubs {
					if strings.Contains(full, bad) {
						t.Fatalf("prohibited string %q found for lang=%s voice=%s gender=%v:\n%s", bad, lang, v, g, full)
					}
				}
			}
		}
	}

	// Verify EN/RU key parity for ALL chron.book.* keys and count live styled event slugs >= 75.
	enKeys := collectChronBookKeys(cat.Keys("en"))
	ruKeys := collectChronBookKeys(cat.Keys("ru"))
	if !slices.Equal(enKeys, ruKeys) {
		t.Fatalf("chron.book.* EN/RU key mismatch: en=%d ru=%d", len(enKeys), len(ruKeys))
	}

	deadSlugs := map[string]bool{"divorced": true, "child_born": true}
	liveSlugs := make(map[string]bool)
	synthAll := synthAllBookParams(cat)
	for _, k := range enKeys {
		rest := strings.TrimPrefix(k, "chron.book.")
		dot := strings.IndexByte(rest, '.')
		if dot > 0 {
			pref := rest[:dot]
			switch pref {
			case "season", "chap", "prologue", "epilogue", "bridge", "agg":
			default:
				if !deadSlugs[pref] {
					liveSlugs[pref] = true
				}
			}
		}
		for _, lang := range []string{"en", "ru"} {
			rendered := cat.RenderCtx(lang, k, i18n.RenderContext{
				ActorGender: i18n.GenderFem,
				Params:      synthAll[lang],
				PluralN:     int64Ptr(2),
			})
			if rendered == "" || i18n.HasUnresolvedMarkers(rendered) {
				t.Fatalf("template %q (%s) rendered poorly with synthetic params: %q", k, lang, rendered)
			}
		}
	}
	if len(liveSlugs) < 75 {
		t.Fatalf("expected >= 75 live styled chron.book.* event slugs, got %d", len(liveSlugs))
	}

	// v0.21.4 + v1.3.0 Book Chronicle parity: verify all 12 agg groups, milestone slugs, and 1p/2p/3p pronoun rendering.
	for _, grp := range []string{"study", "career", "finance", "social", "lifestyle", "migration", "legacy", "health", "crisis", "legal", "parenting", "elder"} {
		k := "chron.book.agg." + grp + ".v0"
		for _, lang := range []string{"en", "ru"} {
			if out := cat.RenderCtx(lang, k, i18n.RenderContext{ActorGender: i18n.GenderMasc, Params: synthAll[lang], PluralN: int64Ptr(3)}); out == "" || out == k || i18n.HasUnresolvedMarkers(out) {
				t.Fatalf("missing or broken agg template %s (%s): %q", k, lang, out)
			}
		}
	}
	v021ReqSlugs := []string{
		"milestone_birthday", "wedding_ceremony", "honeymoon", "parent_care_changed", "funeral_rites",
		"estate_dispute_resolved", "hobby_club_attended", "pet_trained", "pet_therapy_certified", "pet_show_win",
		"vacation_dest", "gap_year_started", "psych_med_started", "psych_med_paused",
		"bucket_goal_completed", "bucket_list_all_completed", "civil_lawsuit_filed", "civil_lawsuit_settled",
		"civil_lawsuit_won", "civil_lawsuit_lost", "mh_condition_onset", "mh_condition_remitted",
	}
	for _, sl := range v021ReqSlugs {
		if !liveSlugs[sl] {
			t.Fatalf("expected v0.21+ live styled template chron.book.%s.v0", sl)
		}
	}

	pronounVoices := []struct {
		lang   string
		actor  string
		obj    string
		gender i18n.Gender
	}{
		{"en", "I", "me", i18n.GenderMasc},
		{"en", "you", "you", i18n.GenderPlural},
		{"en", "he", "him", i18n.GenderMasc},
		{"en", "she", "her", i18n.GenderFem},
		{"ru", "я", "меня", i18n.GenderMasc},
		{"ru", "вы", "вас", i18n.GenderPlural},
		{"ru", "он", "него", i18n.GenderMasc},
		{"ru", "она", "неё", i18n.GenderFem},
	}
	pronounBadSubs := []string{
		"for I.", "for he.", "for she.", "to he.", "to she.", "on I's", "on he's", "on she's", "against I ", "against he ", "against she ", "reminding he ", "reminding she ", "reminding I ",
		"для я ", "для он ", "для она ", "для вы ", "у я ", "у он ", "у она ", "у вы ", "принёс он ", "выплатил он ", "выплатил она ", "компенсировала он ", "компенсировала она ",
	}
	for _, pv := range pronounVoices {
		pMap := make(map[string]i18n.Param, len(synthAll[pv.lang]))
		for pk, pval := range synthAll[pv.lang] {
			pMap[pk] = pval
		}
		pMap["Actor"] = i18n.Param{Text: pv.actor, Class: i18n.ClassPersonFull, Gender: pv.gender, Animate: true}
		pMap["ActorFirst"] = pMap["Actor"]
		pMap["ActorObj"] = i18n.Param{Text: pv.obj, Gender: pv.gender, Animate: true}
		for _, k := range enKeys {
			rendered := cat.RenderCtx(pv.lang, k, i18n.RenderContext{ActorGender: pv.gender, Params: pMap, PluralN: int64Ptr(2)})
			if rendered == "" || i18n.HasUnresolvedMarkers(rendered) {
				t.Fatalf("pronoun template failure lang=%s actor=%q key=%s: %q", pv.lang, pv.actor, k, rendered)
			}
			for _, bad := range pronounBadSubs {
				if strings.Contains(rendered, bad) {
					t.Fatalf("pronoun agreement defect %q in key=%s (%s actor=%q): %q", bad, k, pv.lang, pv.actor, rendered)
				}
			}
		}
	}
}

func collectChronBookKeys(all []string) []string {
	var out []string
	for _, k := range all {
		if strings.HasPrefix(k, "chron.book.") {
			out = append(out, k)
		}
	}
	return out
}

func int64Ptr(v int64) *int64 { return &v }

func synthBookParams(cat *i18n.Catalog, lang string, ref kernel.TextRef) map[string]i18n.Param {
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
			case "Target", "Child", "Name", "Partner", "Heir", "Parent", "Alias":
				cls = i18n.ClassPersonFull
				anim = true
			}
			var g i18n.Gender
			if lang == "ru" && (cls == i18n.ClassCity || cls == i18n.ClassCountry || cls == i18n.ClassPersonFull) {
				g = cat.GuessGender(lang, pv.Str, cls, "")
			}
			out[k] = i18n.Param{Text: pv.Str, Class: cls, Animate: anim, Gender: g}
		case kernel.ParamInt64:
			out[k] = i18n.Param{Text: formatIntStr(pv.Int), IntVal: pv.Int, HasInt: true}
		case kernel.ParamFloat64, kernel.ParamMoney, kernel.ParamTextRef, kernel.ParamEntityRef:
			out[k] = i18n.Param{Text: pv.Str}
		}
	}
	return out
}

func synthAllBookParams(cat *i18n.Catalog) map[string]map[string]i18n.Param {
	res := make(map[string]map[string]i18n.Param, 2)
	for _, lang := range []string{"en", "ru"} {
		m := map[string]i18n.Param{
			"Actor":      {Text: "Яна Волкова", Class: i18n.ClassPersonFull, Gender: i18n.GenderFem, Animate: true},
			"ActorFirst": {Text: "Яна", Class: i18n.ClassPersonFirst, Gender: i18n.GenderFem, Animate: true},
			"ActorObj":   {Text: "её", Gender: i18n.GenderFem, Animate: true},
			"Target":     {Text: "Ирина Орлова", Class: i18n.ClassPersonFull, Gender: i18n.GenderFem, Animate: true},
			"Child":      {Text: "Мария Орлова", Class: i18n.ClassPersonFull, Gender: i18n.GenderFem, Animate: true},
			"Name":       {Text: "Ольга Орлова", Class: i18n.ClassPersonFull, Gender: i18n.GenderFem, Animate: true},
			"Partner":    {Text: "Анна Громова", Class: i18n.ClassPersonFull, Gender: i18n.GenderFem, Animate: true},
			"Heir":       {Text: "Дарья Волкова", Class: i18n.ClassPersonFull, Gender: i18n.GenderFem, Animate: true},
			"Parent":     {Text: "Виктор Волков", Class: i18n.ClassPersonFull, Gender: i18n.GenderMasc, Animate: true},
			"Alias":      {Text: "Клара Мерсер", Class: i18n.ClassPersonFull, Gender: i18n.GenderFem, Animate: true},
			"City":       {Text: "Берлин", Class: i18n.ClassCity, Gender: cat.GuessGender(lang, "Берлин", i18n.ClassCity, "")},
			"Country":    {Text: "Германия", Class: i18n.ClassCountry, Gender: cat.GuessGender(lang, "Германия", i18n.ClassCountry, "")},
			"Role":       {Text: "аналитик", Class: i18n.ClassRole},
			"Remote":     {Text: "гибрид"},
			"Degree":     {Text: "Бакалавр"},
			"Faculty":    {Text: "Инженерия"},
			"Business":   {Text: "Северный Мост"},
			"Firm":       {Text: "Северный Мост"},
			"Hustle":     {Text: "подработка"},
			"Sector":     {Text: "Технологии"},
			"Market":     {Text: "Биржа"},
			"Kind":       {Text: "хроническая мигрень"},
			"Property":   {Text: "Квартира"},
			"Patent":     {Text: "ИИ-алгоритм"},
			"Goal":       {Text: "Посетить 5 стран"},
			"Wave":       {Text: "ИИ"},
			"Program":    {Text: "Пособие"},
			"Wrapper":    {Text: "Пенсионный счёт"},
			"Mode":       {Text: "Мирный развод"},
			"Visa":       {Text: "Рабочая виза"},
			"Op":         {Text: "контрабанда"},
			"Syndicate":  {Text: "Картель"},
			"Rank":       {Text: "Капитан"},
			"Title":      {Text: "Мэр"},
			"Policy":     {Text: "Закон о труде"},
			"Species":    {Text: "собака"},
			"Discipline": {Text: "Живопись"},
			"Tier":       {Text: "Финал"},
			"Style":      {Text: "Курорт"},
			"Cost":       {Text: "$2,400"},
			"Preset":     {Text: "Завещание"},
			"Qty":        {Text: "+10"},
			"Pct":        {Text: "10", IntVal: 10, HasInt: true},
			"RaisePct":   {Text: "4.5"},
			"ProbatePct": {Text: "5", IntVal: 5, HasInt: true},
			"Monthly":    {Text: "$1,500"},
			"Settlement": {Text: "$25,000"},
			"Amount":     {Text: "$15,000"},
			"Principal":  {Text: "$10,000"},
			"Discharged": {Text: "$50,000"},
			"Net":        {Text: "$5,000"},
			"Tax":        {Text: "$500"},
			"Fine":       {Text: "$2,000"},
			"Forfeit":    {Text: "$8,000"},
			"Prize":      {Text: "$3,000"},
			"Age":        {Text: "35", IntVal: 35, HasInt: true},
			"Year":       {Text: "2030", IntVal: 2030, HasInt: true},
			"Years":      {Text: "3", IntVal: 3, HasInt: true},
			"Months":     {Text: "6", IntVal: 6, HasInt: true},
			"Count":      {Text: "2", IntVal: 2, HasInt: true},
			"Streak":     {Text: "3", IntVal: 3, HasInt: true},
			"Cofounder":  {Text: "Кирилл Соколов", Class: i18n.ClassPersonFull, Gender: i18n.GenderMasc, Animate: true},
			"Round":      {Text: "Раунд А"},
			"Valuation":  {Text: "$5,000,000"},
			"Ticker":     {Text: "TCH07"},
			"Surprise":   {Text: "+4.2%"},
			"Price":      {Text: "$104.20"},
			"Rebate":     {Text: "$2,500"},
			"Focus":      {Text: "Образование"},
			"Deal":       {Text: "ГиперЛокал"},
			"Mult":       {Text: "4.0x"},
			"Fund":       {Text: "Фонд Апекс"},
			"Commitment": {Text: "$250,000"},
			"Called":     {Text: "$62,500"},
			"Balance":    {Text: "$45,000"},
			"Severity":   {Text: "Крупное"},
			"Relative":   {Text: "Кирилл Волков", Class: i18n.ClassPersonFull, Gender: i18n.GenderMasc, Animate: true},
			"Spouse":     {Text: "Марина Белова", Class: i18n.ClassPersonFull, Gender: i18n.GenderFem, Animate: true},
			"Ancestor":   {Text: "Андрей Волков", Class: i18n.ClassPersonFull, Gender: i18n.GenderMasc, Animate: true},
			"Item":       {Text: "Фамильные часы"},
			"Generation": {Text: "2", IntVal: 2, HasInt: true},
			"Heirlooms":  {Text: "2", IntVal: 2, HasInt: true},
			"Relation":   {Text: "Внук / Внучка"},
			"Cause":      {Text: "Сердечно-сосудистое заболевание"},
			"Choice":     {Text: "Подготовка к вузу"},
			"Extra":      {Text: "Кружок робототехники"},
			"Trait":      {Text: "Одарённость"},
			"From":       {Text: "Андрей Волков", Class: i18n.ClassPersonFull, Gender: i18n.GenderMasc, Animate: true},
		}
		if lang == "en" {
			m["Focus"] = i18n.Param{Text: "Education"}
			m["Style"] = i18n.Param{Text: "Resort"}
			m["Deal"] = i18n.Param{Text: "HyperLocal"}
			m["Fund"] = i18n.Param{Text: "Apex Frontier VC"}
			m["Severity"] = i18n.Param{Text: "Major"}
			m["Item"] = i18n.Param{Text: "Heritage Watch"}
			m["Relation"] = i18n.Param{Text: "Grandchild"}
			m["Cause"] = i18n.Param{Text: "Cardiovascular disease"}
			m["Choice"] = i18n.Param{Text: "University Preparation"}
			m["Extra"] = i18n.Param{Text: "Robotics & Coding Club"}
			m["Trait"] = i18n.Param{Text: "Prodigy"}
			m["From"] = i18n.Param{Text: "Andrew Vance", Class: i18n.ClassPersonFull, Gender: i18n.GenderMasc, Animate: true}
		}
		res[lang] = m
	}
	return res
}

func formatIntStr(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
